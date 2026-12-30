package p80

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p70"
	"math"
	"unsafe"
)

func Fn106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, fo, fp, fq, fr, fs, y, ft, fu, fv, fw, fx, fy, fz, q, cP int32
	var cQ, cR, O, P, Q, fA, fB, fC, fD, fE, fF, fG, d, fH, fI, bm int32
	var aq, w, c, fJ, cS, cT, fK, cU, cV, bn, R, S, fL, T, cW, bo int32
	var bp, bq, fM, cX, fN, fO, cY, z, fP, cZ, c0, fQ, c1, fR, r, br int32
	var fS, fT, fU, c2, fV, c3, c4, bs, H, A, I, fW, U, ar, fX, V int32
	var fY, fZ, f0, f1, f2, B, f3, f4, f5, f6, f7, f8, f9, bt, W, bu int32
	var c5, c6, as, at, ga, gb, gc, gd, ge, gf, gg, au, gh, gi, c7, av int32
	var aw, gj, gk, ax, gl, c8, c9, gm, gn, X, gp, da, ay, gq, db, gr int32
	var dc, gs, C, gt, dd, gu, de, bv, bw, gv, gw, gx, bx, gy, by, bz int32
	var bA, bB, bC, gz, gA, gB, gC, gD, gE, D, gF, gG, gH, df, dg, gI int32
	var bD, gJ, bE, bF, gK, bG, dh, di, dj, dk, Y, gL, dl, dm, dn, do int32
	var dp, az, bH, e, gM, bI, dq, gN, Z, aA, aB, gO, dr, gP, gQ, gR int32
	var bJ, gS, gT, ds, aa, bK, gU, dt, du, gV, dv, dw, dx, dy, dz, dA int32
	var gW, gX, dB, o, J, dC, dD, dE, gY, gZ, g0, dF, g1, g2, aC, E int32
	var ab, g3, dG, g4, g5, dH, dI, dJ, aD, ac, bL, bM, g6, bN, g7, g8 int32
	var g9, ha, hb, aE, hc, hd, he, hf, F, aF, dK, bO, hg, hh, hi, hj int32
	var hk, hl, hm, bP, hn, ho, aG, hp, dL, hq, hr, t, hs, bQ, ht, hu int32
	var dM, hv, hw, dN, hx, dO, dP, dQ, hy, hz, hA, hB, hC, hD, aH, hE int32
	var hF, hG, bR, hH, s, hI, dR, dS, dT, hJ, aI, bS, aJ, hK, hL, dU int32
	var hM, bT, bU, hN, hO, ad, hP, dV, aK, aL, hQ, aM, hR, dW, hS, hT int32
	var hU, hV, hW, aN, hX, hY, hZ, h0, aO, bV, bW, bX, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, dX, dY, h9, ia, dZ, ib, ic, id, ie, ig, ih, ii int32
	var aP, ij, ik, il, d0, im, bY, in, aQ, io, bZ, d1, ip, ae, b0, aR int32
	var iq, ir, aS, is, it, iu, b1, iv, iw, d2, af, b2, ix, d3, d4, iy int32
	var d5, b3, iz, d6, d7, b4, b5, b6, iA, d8, iB, d9, b7, K, u, iC int32
	var aT, iD, iE, iF, iG, iH, aU, iI, iJ, iK, iL, p, ea, b8, ag, iM int32
	var iN, iO, iP, iQ, iR, iS, aV, iT, aW, iU, iV, eb, aX, aY, iW, ec int32
	var iX, iY, v, iZ, aZ, i0, i1, ed, a0, a1, i2, i3, ee, i4, ef, i5 int32
	var i6, eg, eh, ei, ej, ek, i7, el, em, en, eo, i8, i9, b9, ja, jb int32
	var jc, ca, cb, cc, cd, ce, jd, je, jf, jg, jh, ji, a2, jj, jk, jl int32
	var ep, jm, n, jn, eq, jo, jp, L, jq, jr, js, er, jt, es, a3, ju int32
	var a4, jv, jw, jx, jy, jz, jA, a5, jB, jC, jD, jE, cf, cg, ch, ci int32
	var jF, jG, jH, jI, jJ, jK, jL, cj, jM, et, ck, jN, eu, jO, jP, cl int32
	var jQ, ev, jR, jS, ew, ex, jT, jU, jV, jW, jX, jY, a6, jZ, j0, j1 int32
	var j2, ey, j3, cm, ez, j4, cn, a7, a8, j5, j6, eA, j7, co, cp, j8 int32
	var j9, ah, ka, eB, a9, ba, kb, bb, kc, eC, kd, ke, kf, kg, kh, bc int32
	var ki, kj, kk, kl, bd, cq, cr, cs, km, kn, ko, kp, kq, kr, ks, kt int32
	var eD, eE, ku, kv, eF, kw, kx, ky, kz, kA, kB, kC, be, kD, kE, kF int32
	var eG, kG, ct, kH, bf, kI, cu, eH, kJ, cv, ai, bg, kK, kL, bh, kM int32
	var kN, kO, cw, kP, kQ, eI, cx, aj, kR, eJ, eK, kS, eL, cy, kT, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, kU, eV, cz, eW, cA, ak, kV, eX int32
	var eY, kW, bi, kX, cB, eZ, kY, e0, kZ, e1, e2, e3, cC, e4, e5, e6 int32
	var k0, N, al, am, an, ao, ap, k1, k2, k3, cD, bj, cE, cF, cG, cH int32
	var k4, e7, k5, k6, k7, k8, k9, e8, la, lb, cI, e9, lc, ld, le, lf int32
	var lg, lh, li, fa, lj, lk, bk, ll, cJ, cK, lm, fb, ln, lo, lp, lq int32
	var lr, ls, lt, lu, fc, lv, lw, lx, ly, lz, cL, fd, fe, ff, fg, fh int32
	var lA, fi, lB, lC, lD, lE, lF, fj, lG, lH, cM, fk, lI, lJ, lK, lL int32
	var lM, lN, lO, fl, lP, lQ, bl, lR, cN, cO, lS, fm, lT, lU, lV, lW int32
	var lX, lY, lZ, l1, fn, l2, l3, l4, l5, l6, f, g, h, i, j, k int32
	var l, l7, l8, l9, ma, mb, mc, G, md, me, mf int32
	x = 0
	fo = m.G1
	if fo == 2 {
		goto r
	}
	q = l0
	cP = x
	cQ = x
	cR = x
	O = x
	P = x
	Q = x
s:
	fA = m.G1
	if fA == 2 {
		goto t
	}
	d = x
u:
	fH = m.G1
	if fH == 0 {
		goto v
	}
	aq = cP
	w = cQ
	c = cR
w:
	fJ = m.G1
	if fJ == 0 {
		goto x
	}
	bn = aq
	R = O
	S = P
y:
	fL = m.G1
	if fL == 0 {
		goto z
	}
	bp = bn
	bq = Q
A:
	fM = m.G1
	cX = 0
	if base.B2i32(fM == cX)|base.B2i32(d == cX) != 0 {
		goto B
	}
C:
	fO = m.G1
	if fO == 0 {
		goto D
	}
	cY = bp
	z = bq
E:
	fP = m.G1
	if fP == 0 {
		goto F
	}
	r = q
	br = cY
G:
	fS = m.G1
	if fS == 0 {
		goto H
	}
	H = br
	A = R
	I = S
I:
	fW = m.G1
	if fW == 0 {
		goto J
	}
	U = H
	ar = w
K:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	bD = ar
M:
	gJ = m.G1
	if gJ == 0 {
		dk = U
		Y = bD
		goto N
	}
	bE = U
	bF = bD
O:
	gK = m.G1
	if gK == 0 {
		goto P
	}
	di = bE
	dj = bF
Q:
	dk = di
	Y = dj
N:
	gL = m.G1
	if gL == 0 {
		goto R
	}
	az = r
	bH = dk
	e = I
S:
	gM = m.G1
	if gM == 0 {
		goto T
	}
	Z = az
	aA = bH
	aB = Y
U:
	gO = m.G1
	if aA != 0 {
		goto V
	}
	dr = 1
W:
	if dr != 0 {
		goto X
	}
	aa = Z
	bK = aB
Y:
	gU = m.G1
	if gU == 0 {
		goto Z
	}
	dw = aA
	dx = bK
aa:
	dy = aa
	dz = dw
	dA = dx
ab:
	gW = m.G1
	if gW == 0 {
		goto ac
	}
	dB = dy
	o = z
ad:
	J = dB
	dC = dz
	dD = dA
	dE = A
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = m.G1
	if gY == 0 {
		goto af
	}
	aC = dC
	E = dD
	ab = dE
ag:
	g3 = m.G1
	if g3 == 0 {
		goto ah
	}
	aD = J
	ac = aC
	bL = E
	bM = ab
ai:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 3) != 0 {
		goto aj
	}
	s = bL
ak:
	hI = m.G1
	if hI == 0 {
		goto al
	}
	aI = aD
	bS = ac
	aJ = bM
am:
	hK = m.G1
	if hK == 0 {
		goto an
	}
	bU = aI
ao:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 4) != 0 {
		goto ap
	}
aq:
	ad = bU
b:
	hP = m.G1
	if hP == 0 {
		goto ar
	}
	aK = ad
	aL = bS
as:
	hQ = m.G1
	if hQ == 0 {
		goto at
	}
	aM = s
au:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 5) != 0 {
		goto av
	}
	bY = aM
aw:
	in = m.G1
	if in == 0 {
		goto ax
	}
ay:
	aQ = bY
az:
	io = m.G1
	if io == 0 {
		goto aA
	}
	ae = aK
	b0 = aL
	aR = aJ
aB:
	iq = m.G1
	if iq == 0 {
		goto aC
	}
	aS = b0
aD:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 6) != 0 {
		goto aE
	}
	b1 = ae
aF:
	iv = m.G1
	if iv == 0 {
		goto aG
	}
	d2 = aS
aH:
	af = b1
	b2 = d2
aI:
	ix = m.G1
	if ix == 0 {
		goto aJ
	}
	d7 = af
	b4 = b2
	b5 = aQ
	b6 = aR
aK:
	iA = m.G1
	if iA == 0 {
		goto aL
	}
	b7 = d7
	K = b4
	u = b5
aM:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(d == 7) != 0 {
		goto aN
	}
	n = b7
aO:
	jn = m.G1
	if jn == 0 {
		goto aP
	}
	L = b6
aQ:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(d == 8) != 0 {
		goto aR
	}
aS:
	js = m.G1
	if js == 0 {
		goto aT
	}
	a3 = K
aU:
	ju = m.G1
	if ju == 0 {
		goto aV
	}
	a4 = a3
aW:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 9) != 0 {
		goto aX
	}
aY:
	ey = a4
aZ:
	j3 = m.G1
	if j3 == 0 {
		goto a0
	}
	cn = ey
	a7 = u
	a8 = L
a1:
	j5 = m.G1
	if j5 == 0 {
		goto a2
	}
	cp = a7
a3:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 10) != 0 {
		goto a4
	}
a5:
	ah = cp
c:
	ka = m.G1
	if ka == 0 {
		goto a6
	}
	a9 = cn
	ba = ah
a7:
	kb = m.G1
	if kb == 0 {
		goto a8
	}
	bb = n
a9:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(d == 11) != 0 {
		goto ba
	}
	ct = bb
bb:
	kH = m.G1
	if kH == 0 {
		goto bc
	}
bd:
	bf = ct
be:
	kI = m.G1
	if kI == 0 {
		goto bf
	}
	cv = a9
	ai = ba
	bg = a8
bg:
	kK = m.G1
	if kK == 0 {
		goto bh
	}
	bh = cv
bi:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 12) != 0 {
		goto bj
	}
	cw = ai
bk:
	kP = m.G1
	if kP == 0 {
		goto bl
	}
	eI = bh
bm:
	cx = eI
	aj = cw
bn:
	kR = m.G1
	if kR == 0 {
		goto bo
	}
	eN = bf
	eO = cx
	eP = aj
	eQ = bg
bp:
	eR = eN
	eS = eO
	eT = eP
	eU = eQ
bq:
	kU = m.G1
	if kU != 0 {
		goto br
	}
	eV = 10
bs:
	cz = eR
	eW = eS
	cA = eU
	ak = eV
bt:
	kV = m.G1
	if kV == 0 {
		goto bu
	}
	eY = eW
bv:
	kW = m.G1
	if kW == 0 {
		goto bw
	}
	e1 = cz
bx:
	e2 = e1
	e3 = eY
	cC = ak
	e4 = cA
	e5 = e
	e6 = o
by:
	k0 = m.G1
	if k0 == 0 {
		goto bz
	}
	N = e2
	al = e3
	am = cC
	an = e4
	ao = e5
	ap = e6
d:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(d == 13) != 0 {
		goto bA
	}
bB:
	k3 = m.G1
	if k3 == 0 {
		goto bC
	}
	cD = N
	bj = al
	cE = am
	cF = an
	cG = ao
	cH = ap
bD:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(d == 14) != 0 {
		goto bE
	}
bF:
	lz = m.G1
	if lz == 0 {
		goto bG
	}
	cL = cD
	fd = bj
	fe = cE
	ff = cF
	fg = cG
	fh = cH
bH:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 15) != 0 {
		goto bI
	}
bJ:
	l6 = m.G1
	if l6 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 28
	fs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(y)))
	fu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = ft
	cP = fz
	cQ = fy
	cR = fu
	O = fv
	P = fw
	Q = fx
	goto s
a:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = l
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 28
	m.StepsLeft = b
	return 0
t:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	d = fG
	goto u
v:
	fI = m.G0
	bm = fI - 400
	m.G0 = bm
	aq = base.B2i32(q == 0)
	w = bm
	c = bm
	goto w
x:
	if aq != 0 {
		N = q
		al = aq
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cS = q & 3
	if cS != 0 {
		N = q
		al = cS
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	fK = base.B2i32(cT&31 != 12)
	if cT&31 != 12 {
		N = q
		al = fK
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cV = cU & -2
	bn = cV
	R = cU
	S = cV
	goto y
z:
	T = bn
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = base.B2i32(T == 25588176)
	if T == 25588176 {
		cY = T
		z = cW
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if bo != 0 {
		T = bo
		goto bL
	}
	bp = bo
	bq = cW
	goto A
B:
	m.StepsLeft = b - 1
	Fn5019(m, S, 25588176)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = q
		g = bp
		h = w
		i = R
		j = S
		k = bq
		l = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cZ = q + 20
	c0 = c + 12
	if R&1 != 0 {
		goto bM
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = fQ
bN:
	base.MemoryCopy(m, c0, c1, int32(384))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 340
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 356
	fR = *(*int32)(unsafe.Add(a, uint32(c)+348))
	r = fR
	br = c0
	goto G
bM:
	c1 = cZ
	goto bN
H:
	if r == 0 {
		goto bO
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+368))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+364))
	c2 = fT + fU<<4
	fV = *(*int32)(unsafe.Add(a, uint32(c2-16)))
	if fV == 2 {
		goto bP
	}
	c4 = 0
bQ:
	bs = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = bs
	H = bs
	A = c4
	I = base.B2i32(uint32(bs) < 256)
	goto I
bO:
	e2 = r
	e3 = br
	cC = 2
	e4 = R
	e5 = S
	e6 = z
	goto by
bP:
	c3 = *(*int32)(unsafe.Add(a, uint32(c2-12)))
	c4 = base.B2i32(c3 == 3) | base.B2i32(c3 == 5)
	goto bQ
J:
	if I != 0 {
		bE = H
		bF = w
		goto O
	}
	if 1073741824 <= uint32(H) {
		cD = r
		bj = H
		cE = w
		cF = A
		cG = I
		cH = z
		goto bD
	}
	U = H << 2
	ar = c + 8
	goto K
L:
	V = 0
	fY = m.G1
	if fY == 2 {
		goto bR
	}
	bt = ar
	W = U
	bu = 1
	c5 = V
	c6 = V
	as = V
	at = V
bS:
	ga = m.G1
	if ga == 2 {
		goto bT
	}
	au = V
bU:
	gh = m.G1
	if gh == 0 {
		goto bV
	}
	av = c5
	aw = c6
bW:
	gj = m.G1
	if gj == 0 {
		goto bX
	}
	ax = bt
bY:
	gl = m.G1
	c8 = 0
	if base.B2i32(gl == c8)|base.B2i32(au == c8) != 0 {
		goto bZ
	}
b0:
	gn = m.G1
	if gn == 0 {
		goto b1
	}
	X = ax
b2:
	gp = m.G1
	if gp == 0 {
		goto b3
	}
	ay = av
b4:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(au == 1) != 0 {
		goto b5
	}
	C = ay
b6:
	gt = m.G1
	if gt == 0 {
		goto b7
	}
	bv = as
	bw = at
b8:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(au == 2) != 0 {
		goto b9
	}
	bx = X
ca:
	gy = m.G1
	if gy == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = 1
	gI = m.G1
	if gI == dg {
		f = r
		g = U
		h = ar
		i = A
		j = I
		k = z
		l = dg
		goto a
	}
	bD = df
	goto M
bR:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 28
	f2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(B)))
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bt = f3
	W = f9
	bu = f4
	c5 = f5
	c6 = f6
	as = f7
	at = f8
	goto bS
e:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bC
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bB
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 28
	df = 0
	goto i
bT:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	au = gg
	goto bU
bV:
	gi = m.G0
	c7 = gi - 16
	m.G0 = c7
	av = base.B2i32(0 <= W)
	aw = c7
	goto bW
bX:
	if av != 0 {
		X = bt
		goto b2
	}
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = gk
	goto bY
bZ:
	c9 = 0
	m.StepsLeft = b - 1
	Fn4979(m, ax, 25356223, c9)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		by = ax
		bz = av
		bA = as
		bB = at
		bC = c9
		goto e
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	da = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = da
	ay = da
	goto b4
b5:
	db = 0
	m.StepsLeft = b - 1
	gr = Fn5538(m, ay, db, 32794, 1610612736, db, 16)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gs = m.G1
	if gs == dc {
		by = X
		bz = ay
		bA = as
		bB = at
		bC = dc
		goto e
	}
	C = gr
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5548(m, C)
	a = m.M
	b = m.StepsLeft
	dd = C + 12
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(gu)
	de = C + 4
	*(*int64)(unsafe.Add(a, uint32(de))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	bv = dd
	bw = de
	goto b8
b9:
	m.StepsLeft = b - 1
	gw = Fn5715(m, W)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		by = X
		bz = C
		bA = bv
		bB = bw
		bC = 2
		goto e
	}
	bx = gw
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = W
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(bu)
	m.G0 = aw + 16
	df = bx
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bG = bF - (bE<<2+15)&-16
	m.G0 = bG
	dh = base.B2i32(1073741824 <= uint32(r))
	if 1073741824 <= uint32(r) {
		cL = r
		fd = dh
		fe = bG
		ff = A
		fg = I
		fh = z
		goto bH
	}
	di = dh
	dj = bG
	goto Q
R:
	dl = r << 2
	dm = 0
	dn = base.B2i32(dl == dm)
	if dn == dm {
		goto cc
	}
	dp = dn
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = Y
	az = base.B2i32(A == 0)
	bH = dp
	e = c + 56
	goto S
cc:
	do = *(*int32)(unsafe.Add(a, uint32(c)+352))
	base.MemoryCopy(m, Y, do, dl)
	dp = do
	goto cd
T:
	if az != 0 {
		dy = az
		dz = bH
		dA = Y
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	Z = bI
	aA = base.B2i32(uint32(dq) < uint32(gN))
	aB = dq
	goto U
V:
	dr = gO
	goto W
X:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 2) != 0 {
		goto ce
	}
	bJ = Z
cf:
	gS = m.G1
	if gS != 0 {
		goto cg
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ds = gT
ch:
	aa = bJ
	bK = ds
	goto Y
ce:
	m.StepsLeft = b - 1
	gQ = Fn120(m, Z, 0, e)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		f = Z
		g = aA
		h = aB
		i = A
		j = e
		k = z
		l = 2
		goto a
	}
	bJ = gQ
	goto cf
cg:
	ds = aB
	goto ch
Z:
	dt = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	du = 2
	*(*int32)(unsafe.Add(a, uint32(dt+bK<<(uint(du)%32)))) = du
	gV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dv = gV + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dv
	dw = dt
	dx = dv
	goto aa
ac:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dB = gX
	o = c + 36
	goto ad
af:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dF = gZ + g0<<4
	g1 = *(*int32)(unsafe.Add(a, uint32(dF-16)))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = dF
	E = g2
	ab = g1
	goto ag
ah:
	switch ab - 1 {
	case 0:
		goto ci
	case 1:
		d7 = J
		b4 = aC
		b5 = E
		b6 = ab
		goto aK
	default:
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(dG+g4<<2-4)))
	cz = J
	eW = dG
	cA = ab
	ak = g5
	goto bt
ci:
	dH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(aC-8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aD = dJ + dI<<2
	ac = dH - dI
	bL = dJ
	bM = dH
	goto ai
aj:
	bN = 0
	g7 = m.G1
	if g7 == 2 {
		goto cj
	}
	F = ac
	aF = aD
	dK = bN
	bO = bN
ck:
	hg = m.G1
	if hg == 2 {
		goto cl
	}
	bP = bN
cm:
	hn = m.G1
	if hn == 0 {
		goto cn
	}
	aG = dK
co:
	hp = m.G1
	dL = 0
	if base.B2i32(hp == dL)|base.B2i32(bP == dL) != 0 {
		goto cp
	}
	t = aG
cq:
	hs = m.G1
	if hs != 0 {
		goto cr
	}
	bQ = base.B2i32(F <= 0)
cs:
	ht = m.G1
	if ht == 0 {
		goto ct
	}
cu:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bP == 1) != 0 {
		goto cv
	}
cw:
	hw = m.G1
	if hw == 0 {
		goto cx
	}
f:
	hx = m.G1
	if hx == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hH = m.G1
	if hH == 1 {
		f = aD
		g = ac
		h = bL
		i = bM
		j = e
		k = o
		l = 3
		goto a
	}
	s = bR
	goto ak
cj:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 16
	hb = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(aE)))
	hd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	he = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	F = hc
	aF = hf
	dK = hd
	bO = he
	goto ck
j:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dQ
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = F
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dP
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 16
	bR = 0
	goto g
cl:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bP = hm
	goto cm
cn:
	ho = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = ho
	goto co
cp:
	m.StepsLeft = b - 1
	hq = Fn3907(m, aG, F)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		dO = aG
		dP = bO
		dQ = 0
		goto j
	}
	t = hq
	goto cq
cr:
	bQ = bO
	goto cs
ct:
	if bQ != 0 {
		goto f
	}
	if aF == 0 {
		goto f
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3911(m, t, 0, F, aF, t)
	a = m.M
	b = m.StepsLeft
	dM = 1
	hv = m.G1
	if hv == dM {
		dO = t
		dP = bQ
		dQ = dM
		goto j
	}
	goto cw
cx:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if dN&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dN&-4161537 | F<<15
	bR = t
	goto g
cy:
	bR = t
	goto g
al:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	dT = dS - ac
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = dT
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	aI = base.B2i32(hJ != 1)
	bS = dT
	aJ = dS
	goto am
an:
	if aI != 0 {
		ad = aI
		goto b
	}
	hL = base.B2i32(s == 0)
	if s == 0 {
		ad = hL
		goto b
	}
	dU = s & 3
	if dU != 0 {
		ad = dU
		goto b
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bT = hM & 8
	if bT != 0 {
		ad = bT
		goto b
	}
	bU = bT
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn10498(m, s)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		f = bU
		g = bS
		h = s
		i = aJ
		j = e
		k = o
		l = 4
		goto a
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = s
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = dV
	aL = base.B2i32(dV == 0)
	goto as
at:
	if aL != 0 {
		aQ = s
		goto az
	}
	aM = c + 396
	goto au
av:
	dW = 2
	hS = m.G1
	if hS == dW {
		goto cz
	}
	aO = aK
	bV = 1
	bW = aM
	bX = dW
cA:
	h1 = m.G1
	h2 = m.G1
	if h2 == 2 {
		goto cB
	}
	dX = 0
cC:
	if base.B2i32(h1 == 0)|base.B2i32(dX == 0) != 0 {
		goto cD
	}
	dZ = aO
cE:
	ib = m.G1
	if ib == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	im = m.G1
	if im == 1 {
		f = aK
		g = aL
		h = aM
		i = aJ
		j = e
		k = o
		l = 5
		goto a
	}
	bY = d0
	goto aw
cz:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(aN)))
	hY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = hX
	bV = hY
	bW = hZ
	bX = h0
	goto cA
cG:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = dY
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bX
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 16
	d0 = 0
	goto k
cB:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dX = h8
	goto cC
cD:
	dY = 0
	m.StepsLeft = b - 1
	h9 = Fn7997(m, aO, bV, bW, bX, dY)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		goto cG
	}
	dZ = h9
	goto cE
cF:
	d0 = dZ
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = bY
	goto ay
aA:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ae = bZ
	b0 = d1
	aR = base.B2i32(uint32(d1) < uint32(ip))
	goto aB
aC:
	if aR != 0 {
		af = ae
		b2 = b0
		goto aI
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = ir
	goto aD
aE:
	m.StepsLeft = b - 1
	it = Fn120(m, ae, aS, e)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		f = ae
		g = aS
		h = aQ
		i = aR
		j = e
		k = o
		l = 6
		goto a
	}
	b1 = it
	goto aF
aG:
	iw = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	d2 = iw
	goto aH
aJ:
	d3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	d4 = d3 + b2<<2
	*(*int32)(unsafe.Add(a, uint32(d4))) = aQ
	iy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = iy + d5
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iz = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	d6 = iz - d5
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = d6
	eR = b3
	eS = d4
	eT = d6
	eU = d3
	goto bq
aL:
	d8 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(b4-8)))
	d9 = d8 - iB
	b7 = d8
	K = int32(uint32(d9) >> 1)
	u = d9
	goto aM
aN:
	aT = 0
	iD = m.G1
	if iD == 2 {
		goto cH
	}
	p = K
	ea = aT
	b8 = aT
	ag = aT
cI:
	iM = m.G1
	if iM == 2 {
		goto cJ
	}
	aV = aT
cK:
	iT = m.G1
	if iT != 0 {
		goto cL
	}
	aW = base.B2i32(p < 0)
cM:
	iU = m.G1
	if iU == 0 {
		goto cN
	}
	aX = aW
	aY = b8
cO:
	iW = m.G1
	ec = 0
	if base.B2i32(iW == ec)|base.B2i32(aV == ec) != 0 {
		goto cP
	}
	v = aX
cQ:
	iZ = m.G1
	if iZ == 0 {
		goto cR
	}
	aZ = aY
cS:
	i0 = m.G1
	if i0 == 0 {
		goto cT
	}
	a0 = aZ
	a1 = ag
cU:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(aV == 1) != 0 {
		goto cV
	}
	ef = p
cW:
	i5 = m.G1
	if i5 == 0 {
		goto cX
	}
	eh = ef
cY:
	ei = eh
	ej = a0
	ek = a1
cZ:
	i7 = m.G1
	if i7 == 0 {
		goto c0
	}
	el = ei
	em = v
	en = ej
	eo = ek
c1:
	i8 = m.G1
	if i8 == 0 {
		goto c2
	}
	b9 = el
c3:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(aV == 2) != 0 {
		goto c4
	}
c5:
	jc = m.G1
	if jc == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jm = m.G1
	if jm == 1 {
		f = b7
		g = K
		h = u
		i = b6
		j = e
		k = o
		l = 7
		goto a
	}
	n = ep
	goto aO
cH:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 16
	iH = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(aU)))
	iJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	p = iI
	ea = iL
	b8 = iJ
	ag = iK
	goto cI
h:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = ce
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ca
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cd
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 16
	ep = 0
	goto l
cJ:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	aV = iS
	goto cK
cL:
	aW = ea
	goto cM
cN:
	if aW != 0 {
		el = p
		em = aW
		en = b8
		eo = ag
		goto c1
	}
	iV = *(*int32)(unsafe.Add(a, _consts[2]))
	if 4 < uint32(p) {
		goto m
	}
	if uint32(p) <= 2 {
		goto m
	}
	eb = p<<3 + 20
c7:
	aX = iV
	aY = eb
	goto cO
m:
	eb = 40
	goto c7
cP:
	m.StepsLeft = b - 1
	iX = Fn5542(m, aX, 8, aY)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		ca = p
		cb = aX
		cc = aY
		cd = ag
		ce = 0
		goto h
	}
	v = iX
	goto cQ
cR:
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 2
	aZ = base.B2i32(uint32(p) < 5)
	goto cS
cT:
	if aZ != 0 {
		ei = p
		ej = aZ
		ek = ag
		goto cZ
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if i1&16777216 != 0 {
		goto c8
	}
	ed = 27749024
c9:
	a0 = v + 16
	a1 = ed
	goto cU
c8:
	ed = 27748912
	goto c9
cV:
	m.StepsLeft = b - 1
	i3 = Fn9306(m, a0, a1, p)
	a = m.M
	b = m.StepsLeft
	ee = 1
	i4 = m.G1
	if i4 == ee {
		ca = p
		cb = v
		cc = a0
		cd = a1
		ce = ee
		goto h
	}
	ef = i3
	goto cW
cX:
	i6 = *(*int32)(unsafe.Add(a, uint32(v)))
	eg = i6 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	eh = eg
	goto cY
c0:
	ep = v
	goto l
c2:
	i9 = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = i9
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn4979(m, b9, 25356262, 0)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		ca = b9
		cb = em
		cc = en
		cd = eo
		ce = 2
		goto h
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jo = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	L = (jo-u)<<2 + jp
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5958(m, u, L, n)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		f = n
		g = K
		h = u
		i = L
		j = e
		k = o
		l = 8
		goto a
	}
	goto aS
aT:
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if er&32768 == 0 {
		goto da
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n+28)))
	es = jt
db:
	a3 = base.B2i32(uint32(K) <= uint32(es))
	goto aU
da:
	es = int32(uint32(er)>>16) & 15
	goto db
aV:
	if a3 != 0 {
		ey = a3
		goto aZ
	}
	a4 = c + 12
	goto aW
aX:
	jw = m.G1
	if jw == 2 {
		goto dc
	}
	cf = o
	cg = a4
	ch = u
	ci = L
dd:
	jF = m.G1
	if jF == 2 {
		goto de
	}
	cj = 0
df:
	jM = m.G1
	if jM == 0 {
		goto dg
	}
	ck = cg
dh:
	jN = m.G1
	eu = 0
	if base.B2i32(jN == eu)|base.B2i32(cj == eu) != 0 {
		goto di
	}
	cl = ck
dj:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(cj == 1) != 0 {
		goto dk
	}
dl:
	jS = m.G1
	if jS == 0 {
		goto dm
	}
n:
	j2 = m.G1
	if j2 == 1 {
		f = n
		g = a4
		h = u
		i = L
		j = e
		k = o
		l = 9
		goto a
	}
	goto aY
dc:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 16
	jA = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(a5)))
	jC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	cf = jB
	cg = jC
	ch = jD
	ci = jE
	goto dd
o:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = ex
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ci
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 16
	goto n
de:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	cj = jL
	goto df
dg:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+17)))
	if et != 0 {
		goto n
	}
	ck = et
	goto dh
di:
	m.StepsLeft = b - 1
	jO = Fn137(m, ch, ci)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		ew = ck
		ex = 0
		goto o
	}
	cl = jO
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn138(m, cf, cl)
	a = m.M
	b = m.StepsLeft
	ev = 1
	jR = m.G1
	if jR == ev {
		ew = cl
		ex = ev
		goto o
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ez = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = ez - u
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	cn = cm
	a7 = base.B2i32(j4 != 1)
	a8 = ez
	goto a1
a2:
	if a7 != 0 {
		ah = a7
		goto c
	}
	j6 = base.B2i32(n == 0)
	if n == 0 {
		ah = j6
		goto c
	}
	eA = n & 3
	if eA != 0 {
		ah = eA
		goto c
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	co = j7 & 8
	if co != 0 {
		ah = co
		goto c
	}
	cp = co
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn10498(m, n)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		f = n
		g = cn
		h = cp
		i = a8
		j = e
		k = o
		l = 10
		goto a
	}
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = n
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = base.B2i32(eB == 0)
	ba = eB
	goto a7
a8:
	if a9 != 0 {
		bf = n
		goto be
	}
	bb = c + 396
	goto a9
ba:
	eC = 2
	kd = m.G1
	if kd == eC {
		goto dn
	}
	bd = ba
	cq = 1
	cr = bb
	cs = eC
do:
	km = m.G1
	kn = m.G1
	if kn == 2 {
		goto dp
	}
	eD = 0
dq:
	if base.B2i32(km == 0)|base.B2i32(eD == 0) != 0 {
		goto dr
	}
	eF = bd
ds:
	kw = m.G1
	if kw == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kG = m.G1
	if kG == 1 {
		f = bb
		g = a9
		h = ba
		i = a8
		j = e
		k = o
		l = 11
		goto a
	}
	ct = eG
	goto bb
dn:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 16
	kh = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(bc)))
	kj = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = ki
	cq = kj
	cr = kk
	cs = kl
	goto do
du:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = eE
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cs
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 16
	eG = 0
	goto p
dp:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	eD = kt
	goto dq
dr:
	eE = 0
	m.StepsLeft = b - 1
	ku = Fn7997(m, bd, cq, cr, cs, eE)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		goto du
	}
	eF = ku
	goto ds
dt:
	eG = eF
	goto p
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ct
	goto bd
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eH = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = eH
	ai = cu
	bg = base.B2i32(uint32(eH) < uint32(kJ))
	goto bg
bh:
	if bg != 0 {
		cx = cv
		aj = ai
		goto bn
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bh = kL
	goto bi
bj:
	m.StepsLeft = b - 1
	kN = Fn120(m, ai, bh, e)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		f = bf
		g = bh
		h = ai
		i = bg
		j = e
		k = o
		l = 12
		goto a
	}
	cw = kN
	goto bk
bl:
	kQ = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	eI = kQ
	goto bm
bo:
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eK = eJ + cx<<2
	*(*int32)(unsafe.Add(a, uint32(eK))) = bf
	kS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = kS + eL
	cy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kT = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	eM = kT - eL
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = eM
	eN = cy
	eO = eK
	eP = eM
	eQ = eJ
	goto bp
br:
	eV = eT
	goto bs
bu:
	eX = base.B2i32(ak == 10)
	if ak == 10 {
		J = cz
		dC = eX
		dD = ak
		dE = cA
		goto ae
	}
	eY = eX
	goto bv
bw:
	bi = c + 8
	kX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if kX == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bi)))
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = eZ
	if cB == eZ {
		goto q
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	e0 = cB + 4
	kZ = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(e0))) = 0
	m.StepsLeft = b - 1
	Fn5740(m, kZ, kY)
	a = m.M
	b = m.StepsLeft
q:
	e1 = bi
	goto bx
bz:
	m.G0 = c + 400
	m.StepsLeft = b
	return cC
bA:
	m.StepsLeft = b - 1
	Fn5020(m, N, 25217096)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		f = N
		g = al
		h = am
		i = an
		j = ao
		k = ap
		l = 13
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	e7 = 0
	k5 = m.G1
	if k5 == 2 {
		goto dv
	}
	cI = bj
	e9 = e7
dw:
	lc = m.G1
	if lc == 2 {
		goto dx
	}
	fa = e7
dy:
	lj = m.G1
	if lj == 0 {
		goto dz
	}
	cJ = cI
	cK = e9
dA:
	lm = m.G1
	fb = 0
	if base.B2i32(lm == fb)|base.B2i32(fa == fb) != 0 {
		goto dB
	}
dC:
	lo = m.G1
	if lo == 0 {
		goto dD
	}
dE:
	ly = m.G1
	if ly == 1 {
		f = cD
		g = bj
		h = cE
		i = cF
		j = cG
		k = cH
		l = 14
		goto a
	}
	goto bF
dv:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 8
	k9 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(e8)))
	lb = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	cI = la
	e9 = lb
	goto dw
dF:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = 0
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cJ
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = cK
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 8
	goto dE
dx:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	fa = li
	goto dy
dz:
	lk = m.G0
	bk = lk - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk))) = cI
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 4
	ll = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = ll
	cK = bk
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn4979(m, cJ, 25349411, cK)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		goto dF
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fi = 0
	lB = m.G1
	if lB == 2 {
		goto dG
	}
	cM = 4
	fk = fi
dH:
	lI = m.G1
	if lI == 2 {
		goto dI
	}
	fl = fi
dJ:
	lP = m.G1
	if lP == 0 {
		goto dK
	}
	cN = cM
	cO = fk
dL:
	lS = m.G1
	fm = 0
	if base.B2i32(lS == fm)|base.B2i32(fl == fm) != 0 {
		goto dM
	}
dN:
	lU = m.G1
	if lU == 0 {
		goto dO
	}
dP:
	l5 = m.G1
	if l5 == 1 {
		f = cL
		g = fd
		h = fe
		i = ff
		j = fg
		k = fh
		l = 15
		goto a
	}
	goto bJ
dG:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 8
	lF = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(fj)))
	lH = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	cM = lG
	fk = lH
	goto dH
dQ:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = 0
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l1 = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = cN
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = cO
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 8
	goto dP
dI:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	fl = lO
	goto dJ
dK:
	lQ = m.G0
	bl = lQ - 16
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cL
	lR = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = lR
	cO = bl
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn4979(m, cN, 25349411, cO)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		goto dQ
	}
	goto dN
dO:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cZ, c0, c1, c2, c3, z, c4, c5, c6, c7, c8, c9, da, e, c int32
	var D, bY, r, bZ, q, db, dc, dd, de, df, dg, dh, g, di, b0, b1 int32
	var aU, E, dj, b2, b3, dk, dl, dm, dn, do, aV, dp, dq, s, b4, dr int32
	var ds, dt, du, dv, dw, dx, N, dy, aW, dz, dA, b5, b6, aX, dB, b7 int32
	var dC, dD, b8, dE, dF, O, dG, dH, b9, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, ca, dR, dS, cb, dT, Z, aa, dU, dV, dW, dX, dY, dZ, aY int32
	var d0, d1, d2, d3, d4, av, d5, cc, cd, ce, aZ, a0, d6, ab, d7, d8 int32
	var d9, ea, eb, ac, ec, ed, ee, ef, eg, ad, P, cf, cg, a1, eh, ei int32
	var ej, ek, el, em, en, aw, eo, ep, ch, eq, er, a2, A, es, ax, et int32
	var ci, eu, ev, ay, ew, ex, az, ey, ez, cj, eA, a3, eB, eC, eD, a4 int32
	var a5, a6, eE, ck, eF, eG, eH, a7, a8, a9, ba, bb, eI, eJ, eK, eL int32
	var eM, eN, ae, eO, eP, eQ, cl, eR, eS, cm, f, bc, eT, aA, eU, eV int32
	var af, eW, cn, eX, co, eY, eZ, bd, e0, be, e1, e2, aB, e3, e4, e5 int32
	var bf, e6, aC, e7, e8, ag, e9, cp, fa, cq, fb, fc, bg, fd, bh, fe int32
	var ff, aD, fg, fh, fi, aE, fj, fk, fl, ah, fm, cr, fn, fo, fp, bi int32
	var fq, bj, fr, fs, aF, ft, fu, fv, aG, fw, fx, fy, ai, fz, cs, fA int32
	var fB, fC, bk, fD, bl, fE, fF, aH, fG, fH, fI, aI, fJ, fK, fL, aj int32
	var fM, ct, fN, fO, fP, bm, fQ, bn, fR, fS, aJ, fT, fU, fV, aK, fW int32
	var fX, fY, ak, fZ, cu, f0, f1, f2, bo, f3, bp, f4, f5, aL, f6, f7 int32
	var f8, v, f9, ga, al, gb, cv, gc, gd, ge, bq, gf, br, gg, gh, aM int32
	var gi, gj, gk, F, gl, gm, am, gn, cw, gp, gq, gr, bs, gs, bt, gt int32
	var gu, Q, gv, gw, gx, aN, gy, gz, gA, bu, gB, B, w, x, y, gC int32
	var gD, gE, aO, gF, gG, gH, aP, gI, gJ, gK, cx, R, bv, bw, G, gL int32
	var aQ, S, gM, gN, gO, gP, gQ, u, T, gR, cy, gS, gT, gU, gV, gW int32
	var bx, gX, gY, t, cz, gZ, g0, g1, g2, g3, g4, g5, U, g6, by, g7 int32
	var g8, cA, cB, bz, g9, cC, ha, hb, cD, hc, hd, V, he, hf, cE, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, cF, hp, hq, cG, hr, an, ao, hs int32
	var ht, hu, hv, hw, hx, bA, hy, hz, hA, hB, hC, bB, hD, hE, hF, hG int32
	var hH, ap, hI, hJ, hK, hL, hM, bC, bD, aR, cH, cI, hN, hO, hP, hQ int32
	var hR, hS, hT, cJ, hU, hV, bE, cK, hW, hX, hY, bF, bG, hZ, cL, h0 int32
	var h1, cM, h2, h3, h4, h5, h6, h7, h8, aq, h9, ia, ib, cN, ic, H int32
	var id, cO, ie, ig, bH, ih, ii, ij, I, ar, J, aS, ik, il, im, in int32
	var cP, bI, bJ, bK, bL, bM, io, ip, aT, iq, ir, is, cQ, cR, cS, cT int32
	var cU, cV, it, iu, bN, iv, iw, ix, h, i, j, k, l, n, o, iy int32
	var iz, iA, iB, iC, iD, C, iE, iF, iG int32
	var iH, bO, iI, K, iJ, iK, bP, bQ, iL, bR, bS, cW, iM, as, W, d float64
	var iN, L, iO, iP, bT, bU, iQ, bV, bW, cX, iR, at, X, au, bX, cY float64
	var p float64
	_ = eF
	Y = 0
	cZ = m.G1
	if cZ == 2 {
		goto o
	}
	e = l0
	c = l1
	D = l2
	bY = Y
	bO = float64(0)
	r = Y
	bZ = Y
	q = Y
p:
	db = m.G1
	if db == 2 {
		goto q
	}
	g = Y
r:
	di = m.G1
	if di == 0 {
		goto s
	}
	aU = bY
	E = bZ
t:
	dj = m.G1
	b2 = 0
	if base.B2i32(dj == b2)|base.B2i32(g == b2) != 0 {
		goto u
	}
	d = bO
v:
	d4 = m.G1
	if d4 != 0 {
		goto w
	}
	av = base.F64_ne(d, d)
x:
	d5 = m.G1
	if d5 == 0 {
		goto y
	}
	a0 = av
z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	eS = m.G1
	if eS != 0 {
		goto C
	}
	cm = 4598323
D:
	f = cm
	bc = a0
j:
	eT = m.G1
	if eT != 0 {
		goto E
	}
	aA = base.B2i32(c == 2)
F:
	eU = m.G1
	if eU == 0 {
		goto G
	}
	af = aA
H:
	eW = m.G1
	if af != 0 {
		goto I
	}
	cn = 1
J:
	if cn != 0 {
		goto K
	}
	be = af
L:
	e1 = m.G1
	if e1 == 0 {
		goto M
	}
	aB = be
N:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	bf = aB
P:
	e6 = m.G1
	if e6 != 0 {
		goto Q
	}
	aC = base.B2i32(bf != 2)
R:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	ag = aC
T:
	e9 = m.G1
	if ag != 0 {
		goto U
	}
	cp = 1
V:
	if cp != 0 {
		goto W
	}
	bh = ag
X:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	aD = bh
Z:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	aE = aD
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	ah = aE
ad:
	fm = m.G1
	if ah != 0 {
		goto ae
	}
	cr = 1
af:
	if cr != 0 {
		goto ag
	}
	bj = ah
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
	aF = bj
aj:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	aG = aF
al:
	fw = m.G1
	if fw == 0 {
		goto am
	}
	ai = aG
an:
	fz = m.G1
	if ai != 0 {
		goto ao
	}
	cs = 1
ap:
	if cs != 0 {
		goto aq
	}
	bl = ai
ar:
	fE = m.G1
	if fE == 0 {
		goto as
	}
	aH = bl
at:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
	aI = aH
av:
	fJ = m.G1
	if fJ == 0 {
		goto aw
	}
	aj = aI
ax:
	fM = m.G1
	if aj != 0 {
		goto ay
	}
	ct = 1
az:
	if ct != 0 {
		goto aA
	}
	bn = aj
aB:
	fR = m.G1
	if fR == 0 {
		goto aC
	}
	aJ = bn
aD:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 11) != 0 {
		goto aE
	}
	aK = aJ
aF:
	fW = m.G1
	if fW == 0 {
		goto aG
	}
	ak = aK
aH:
	fZ = m.G1
	if ak != 0 {
		goto aI
	}
	cu = 1
aJ:
	if cu != 0 {
		goto aK
	}
	bp = ak
aL:
	f4 = m.G1
	if f4 == 0 {
		goto aM
	}
	aL = bp
aN:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 13) != 0 {
		goto aO
	}
	v = r
aP:
	f9 = m.G1
	if f9 == 0 {
		goto aQ
	}
	al = aL
aR:
	gb = m.G1
	if al != 0 {
		goto aS
	}
	cv = 1
aT:
	if cv != 0 {
		goto aU
	}
	br = al
aV:
	gg = m.G1
	if gg == 0 {
		goto aW
	}
	aM = br
aX:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 15) != 0 {
		goto aY
	}
	F = q
aZ:
	gl = m.G1
	if gl == 0 {
		goto a0
	}
	am = aM
a1:
	gn = m.G1
	if am != 0 {
		goto a2
	}
	cw = 1
a3:
	if cw != 0 {
		goto a4
	}
	bt = am
a5:
	gt = m.G1
	if gt == 0 {
		goto a6
	}
	Q = bt
a7:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(g == 17) != 0 {
		goto a8
	}
	aN = c
a9:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(g == 18) != 0 {
		goto ba
	}
	bu = aN
bb:
	gB = m.G1
	if gB == 0 {
		R = bu
		bv = Q
		bw = v
		G = F
		goto bc
	}
	B = bu
	w = Q
	x = v
	y = F
d:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 19) != 0 {
		goto bd
	}
	aO = B
be:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(g == 20) != 0 {
		goto bf
	}
	aP = aO
bg:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(g == 21) != 0 {
		goto bh
	}
	cx = aP
bi:
	R = cx
	bv = w
	bw = x
	G = y
bc:
	gL = m.G1
	if gL == 0 {
		goto bj
	}
	aQ = bv
	S = bw
bk:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 22) != 0 {
		goto bl
	}
bm:
	gO = m.G1
	if gO == 0 {
		goto bn
	}
	u = R
	T = aQ
bo:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 23) != 0 {
		goto bp
	}
	au = d
bq:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(g == 24) != 0 {
		goto br
	}
	H = e
bs:
	id = m.G1
	if id == 0 {
		goto bt
	}
	ar = u
	J = f
	aS = S
bu:
	ik = m.G1
	if ik == 0 {
		goto bv
	}
bw:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(g == 25) != 0 {
		goto bx
	}
h:
	in = m.G1
	if in == 0 {
		goto by
	}
	cP = H
	bI = ar
	bJ = J
	bK = T
	bX = au
	bL = aS
	bM = G
bz:
	io = m.G1
	if io == 0 {
		goto bA
	}
	aT = cP
bB:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(g == 26) != 0 {
		goto bC
	}
bD:
	is = m.G1
	if is == 0 {
		goto bE
	}
	cQ = aT
	cR = bI
	cS = bJ
	cT = bK
	cY = bX
	cU = bL
	cV = bM
bF:
	it = m.G1
	if it == 0 {
		goto bG
	}
	bN = cQ
bH:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(g == 27) != 0 {
		goto bI
	}
bJ:
	ix = m.G1
	if ix == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 36
	c3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	iH = *(*float64)(unsafe.Add(a, uint32(z)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	da = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = c4
	c = da
	D = c5
	bY = c6
	bO = iH
	r = c7
	bZ = c8
	q = c9
	goto p
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = o
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = n
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 36
	m.StepsLeft = b
	return 0
q:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	g = dh
	goto r
s:
	b0 = m.G0
	b1 = b0 - 16
	m.G0 = b1
	aU = b0
	E = b1
	goto t
u:
	b3 = 0
	dk = m.G1
	if dk == 2 {
		goto bL
	}
	s = D
	b4 = b3
	K = float64(0)
bM:
	dr = m.G1
	if dr == 2 {
		goto bN
	}
	N = b3
bO:
	dy = m.G1
	if dy != 0 {
		goto bP
	}
	aW = base.B2i32(s == 0)
bQ:
	dz = m.G1
	if dz == 0 {
		goto bR
	}
	aX = aW
bS:
	dB = m.G1
	b7 = 0
	if base.B2i32(dB == b7)|base.B2i32(N == b7) != 0 {
		goto bT
	}
bU:
	dD = m.G1
	if dD == 0 {
		goto bV
	}
	b8 = aX
bW:
	dE = m.G1
	if dE == 0 {
		goto bX
	}
	O = b8
bY:
	dG = m.G1
	if dG == 0 {
		goto bZ
	}
b0:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(N == 1) != 0 {
		goto b1
	}
	bP = K
b2:
	dJ = m.G1
	if dJ == 0 {
		goto b3
	}
	bQ = bP
b4:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(N == 2) != 0 {
		goto b5
	}
	bR = bQ
b6:
	dM = m.G1
	if dM == 0 {
		goto b7
	}
	bS = bR
b8:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(N == 3) != 0 {
		goto b9
	}
ca:
	dP = m.G1
	if dP == 0 {
		goto cb
	}
	cW = bS
cc:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(N == 4) != 0 {
		goto cd
	}
	cb = s
ce:
	dT = m.G1
	if dT == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d3 = m.G1
	if d3 == 1 {
		h = e
		i = c
		j = D
		k = aU
		p = bO
		l = r
		n = q
		o = 0
		goto a
	}
	d = W
	goto v
bL:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aV)))
	iI = *(*float64)(unsafe.Add(a, uint32(aV)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	s = dp
	b4 = dq
	K = iI
	goto bM
e:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aa
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = s
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = Z
	*(*float64)(unsafe.Add(a, uint32(aY)+8)) = as
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	W = float64(0)
	goto b
bN:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	N = dx
	goto bO
bP:
	aW = b4
	goto bQ
bR:
	if aW == 0 {
		goto cg
	}
ch:
	b5 = 0
	b6 = base.B2i32(s&1 == b5)
	if b6 == b5 {
		goto ci
	}
	aX = b6
	goto bS
cg:
	dA = base.B2i32(s&3 == 0)
	if s&3 == 0 {
		b8 = dA
		goto bW
	}
	goto ch
ci:
	W = base.F64_convert_i32_s(s >> 1)
	goto b
bT:
	m.StepsLeft = b - 1
	Fn5041(m, s, 25187664)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		Z = aX
		as = K
		aa = 0
		goto e
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	O = dF&31 - 4
	goto bY
bZ:
	switch O {
	case 0:
		goto cj
	case 1:
		bS = K
		goto b8
	default:
		cW = K
		goto cc
	case 6:
	case 11:
		bQ = K
		goto b4
	}
	goto b0
cj:
	iJ = *(*float64)(unsafe.Add(a, uint32(s+12)))
	W = iJ
	goto b
b1:
	m.StepsLeft = b - 1
	iK = Fn4176(m, s)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dI = m.G1
	if dI == b9 {
		Z = O
		as = K
		aa = b9
		goto e
	}
	bP = iK
	goto b2
b3:
	W = bP
	goto b
b5:
	m.StepsLeft = b - 1
	iL = Fn7584(m, s)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		Z = O
		as = bQ
		aa = 2
		goto e
	}
	bR = iL
	goto b6
b7:
	W = bR
	goto b
b9:
	m.StepsLeft = b - 1
	Fn5041(m, s, 25187664)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		Z = O
		as = bS
		aa = 3
		goto e
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	ca = 4
	m.StepsLeft = b - 1
	dR = Fn7561(m, s, ca, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		Z = O
		as = cW
		aa = ca
		goto e
	}
	cb = dR
	goto ce
cf:
	iM = *(*float64)(unsafe.Add(a, uint32(cb+12)))
	W = iM
	goto b
w:
	av = aU
	goto x
y:
	if av != 0 {
		aZ = av
		goto k
	}
	cc = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cc != 0 {
		f = D
		bc = cc
		goto j
	}
	cd = base.F64_lt(d, float64(2.298874e+06))
	if cd != 0 {
		aZ = cd
		goto k
	}
	ce = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		f = D
		bc = ce
		goto j
	}
	aZ = ce
k:
	a0 = aZ
	goto z
A:
	ab = 0
	d7 = m.G1
	if d7 == 2 {
		goto ck
	}
	ad = 25288739
	P = ab
	cf = ab
	cg = ab
	a1 = ab
cl:
	eh = m.G1
	if eh == 2 {
		goto cm
	}
	aw = ab
cn:
	eo = m.G1
	if eo == 0 {
		goto co
	}
	a2 = cf
	A = cg
cp:
	es = m.G1
	if es == 0 {
		goto cq
	}
	ax = a2
cr:
	et = m.G1
	ci = 0
	if base.B2i32(et == ci)|base.B2i32(aw == ci) != 0 {
		goto cs
	}
	ay = ax
ct:
	ew = m.G1
	if ew == 0 {
		goto cu
	}
	az = a1
cv:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aw == 1) != 0 {
		goto cw
	}
	a3 = P
cx:
	eB = m.G1
	if eB == 0 {
		goto cy
	}
	a4 = ad
	a5 = a3
	a6 = ay
cz:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aw == 2) != 0 {
		goto cA
	}
l:
	eH = m.G1
	if eH == 0 {
		goto cB
	}
m:
	cl = 1
	eR = m.G1
	if eR == cl {
		h = e
		i = c
		j = D
		k = a0
		p = d
		l = r
		n = q
		o = cl
		goto a
	}
	goto B
ck:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 20
	eb = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)))
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ec
	P = eg
	cf = ed
	cg = ee
	a1 = ef
	goto cl
i:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bb
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ba
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	goto m
cm:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aw = en
	goto cn
co:
	ep = m.G0
	ch = ep - 16
	m.G0 = ch
	m.StepsLeft = b - 1
	eq = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	a2 = base.B2i32(er&-3 == 0)
	A = ch
	goto cp
cq:
	if a2 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	ax = A + 8
	goto cr
cs:
	m.StepsLeft = b - 1
	eu = Fn11036(m, ax)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		a7 = ad
		a8 = P
		a9 = ax
		ba = a1
		bb = 0
		goto i
	}
	ay = eu
	goto ct
cu:
	ex = *(*int32)(unsafe.Add(a, uint32(A)+8))
	az = ex
	goto cv
cw:
	m.StepsLeft = b - 1
	ez = Fn4987(m, 0, ay, az, ad, P)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eA = m.G1
	if eA == cj {
		a7 = ad
		a8 = P
		a9 = ay
		ba = az
		bb = cj
		goto i
	}
	a3 = ez
	goto cx
cy:
	eC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a3
	eD = *(*int32)(unsafe.Add(a, _consts[4]))
	a4 = eC
	a5 = eD
	a6 = A + 12
	goto cz
cA:
	ck = 1
	m.StepsLeft = b - 1
	eF = Fn10891(m, a4, a5, ck, a6)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == ck {
		a7 = a4
		a8 = a5
		a9 = a6
		ba = az
		bb = 2
		goto i
	}
	goto l
cB:
	m.G0 = A + 16
	goto m
C:
	cm = D
	goto D
E:
	aA = bc
	goto F
G:
	if aA != 0 {
		cP = e
		bI = c
		bJ = f
		bK = aA
		bX = d
		bL = r
		bM = q
		goto bz
	}
	eV = *(*int32)(unsafe.Add(a, _consts[5]))
	af = eV
	goto H
I:
	cn = eW
	goto J
K:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 2) != 0 {
		goto cC
	}
	bd = af
cD:
	e0 = m.G1
	if e0 == 0 {
		goto cE
	}
cF:
	be = bd
	goto L
cC:
	co = 2
	m.StepsLeft = b - 1
	eY = Fn9884(m, 25284408, co)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = e
		i = c
		j = f
		k = af
		p = d
		l = r
		n = q
		o = co
		goto a
	}
	bd = eY
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[5])) = bd
	goto cF
M:
	m.StepsLeft = b - 1
	e2 = Fn9892(m, be)
	a = m.M
	b = m.StepsLeft
	aB = e2
	goto N
O:
	m.StepsLeft = b - 1
	e4 = Fn5914(m, c, aB)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = e
		i = c
		j = f
		k = aB
		p = d
		l = r
		n = q
		o = 3
		goto a
	}
	bf = e4
	goto P
Q:
	aC = bf
	goto R
S:
	if aC != 0 {
		B = c
		w = aC
		x = r
		y = q
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = e8
	goto T
U:
	cp = e9
	goto V
W:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 4) != 0 {
		goto cG
	}
	bg = ag
cH:
	fd = m.G1
	if fd == 0 {
		goto cI
	}
cJ:
	bh = bg
	goto X
cG:
	cq = 4
	m.StepsLeft = b - 1
	fb = Fn9884(m, 25170075, cq)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		h = e
		i = c
		j = f
		k = ag
		p = d
		l = r
		n = q
		o = cq
		goto a
	}
	bg = fb
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[6])) = bg
	goto cJ
Y:
	m.StepsLeft = b - 1
	ff = Fn9892(m, bh)
	a = m.M
	b = m.StepsLeft
	aD = ff
	goto Z
aa:
	m.StepsLeft = b - 1
	fh = Fn5914(m, c, aD)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = e
		i = c
		j = f
		k = aD
		p = d
		l = r
		n = q
		o = 5
		goto a
	}
	aE = fh
	goto ab
ac:
	fk = base.B2i32(aE != 2)
	if aE != 2 {
		B = c
		w = fk
		x = r
		y = q
		goto d
	}
	fl = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = fl
	goto ad
ae:
	cr = fm
	goto af
ag:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(g == 6) != 0 {
		goto cK
	}
	bi = ah
cL:
	fq = m.G1
	if fq == 0 {
		goto cM
	}
cN:
	bj = bi
	goto ah
cK:
	m.StepsLeft = b - 1
	fo = Fn9884(m, 25220835, 4)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		h = e
		i = c
		j = f
		k = ah
		p = d
		l = r
		n = q
		o = 6
		goto a
	}
	bi = fo
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[7])) = bi
	goto cN
ai:
	m.StepsLeft = b - 1
	fs = Fn9892(m, bj)
	a = m.M
	b = m.StepsLeft
	aF = fs
	goto aj
ak:
	m.StepsLeft = b - 1
	fu = Fn5914(m, c, aF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		h = e
		i = c
		j = f
		k = aF
		p = d
		l = r
		n = q
		o = 7
		goto a
	}
	aG = fu
	goto al
am:
	fx = base.B2i32(aG == 2)
	if aG == 2 {
		B = c
		w = fx
		x = r
		y = q
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = fy
	goto an
ao:
	cs = fz
	goto ap
aq:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 8) != 0 {
		goto cO
	}
	bk = ai
cP:
	fD = m.G1
	if fD == 0 {
		goto cQ
	}
cR:
	bl = bk
	goto ar
cO:
	m.StepsLeft = b - 1
	fB = Fn9884(m, 25227578, 3)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = e
		i = c
		j = f
		k = ai
		p = d
		l = r
		n = q
		o = 8
		goto a
	}
	bk = fB
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[8])) = bk
	goto cR
as:
	m.StepsLeft = b - 1
	fF = Fn9892(m, bl)
	a = m.M
	b = m.StepsLeft
	aH = fF
	goto at
au:
	m.StepsLeft = b - 1
	fH = Fn5914(m, c, aH)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = e
		i = c
		j = f
		k = aH
		p = d
		l = r
		n = q
		o = 9
		goto a
	}
	aI = fH
	goto av
aw:
	fK = base.B2i32(aI == 2)
	if aI == 2 {
		B = c
		w = fK
		x = r
		y = q
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = fL
	goto ax
ay:
	ct = fM
	goto az
aA:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 10) != 0 {
		goto cS
	}
	bm = aj
cT:
	fQ = m.G1
	if fQ == 0 {
		goto cU
	}
cV:
	bn = bm
	goto aB
cS:
	m.StepsLeft = b - 1
	fO = Fn9884(m, 25170152, 4)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = e
		i = c
		j = f
		k = aj
		p = d
		l = r
		n = q
		o = 10
		goto a
	}
	bm = fO
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[9])) = bm
	goto cV
aC:
	m.StepsLeft = b - 1
	fS = Fn9892(m, bn)
	a = m.M
	b = m.StepsLeft
	aJ = fS
	goto aD
aE:
	m.StepsLeft = b - 1
	fU = Fn5914(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		h = e
		i = c
		j = f
		k = aJ
		p = d
		l = r
		n = q
		o = 11
		goto a
	}
	aK = fU
	goto aF
aG:
	fX = base.B2i32(aK == 2)
	if aK == 2 {
		B = c
		w = fX
		x = r
		y = q
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = fY
	goto aH
aI:
	cu = fZ
	goto aJ
aK:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 12) != 0 {
		goto cW
	}
	bo = ak
cX:
	f3 = m.G1
	if f3 == 0 {
		goto cY
	}
cZ:
	bp = bo
	goto aL
cW:
	m.StepsLeft = b - 1
	f1 = Fn9884(m, 25220835, 4)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = e
		i = c
		j = f
		k = ak
		p = d
		l = r
		n = q
		o = 12
		goto a
	}
	bo = f1
	goto cX
cY:
	*(*int32)(unsafe.Add(a, _consts[10])) = bo
	goto cZ
aM:
	m.StepsLeft = b - 1
	f5 = Fn9892(m, bp)
	a = m.M
	b = m.StepsLeft
	aL = f5
	goto aN
aO:
	m.StepsLeft = b - 1
	f7 = Fn5914(m, c, aL)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		h = e
		i = c
		j = f
		k = aL
		p = d
		l = r
		n = q
		o = 13
		goto a
	}
	v = f7
	goto aP
aQ:
	ga = *(*int32)(unsafe.Add(a, _consts[11]))
	al = ga
	goto aR
aS:
	cv = gb
	goto aT
aU:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 14) != 0 {
		goto c0
	}
	bq = al
c1:
	gf = m.G1
	if gf == 0 {
		goto c2
	}
c3:
	br = bq
	goto aV
c0:
	m.StepsLeft = b - 1
	gd = Fn9884(m, 25227578, 3)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = e
		i = c
		j = f
		k = al
		p = d
		l = v
		n = q
		o = 14
		goto a
	}
	bq = gd
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[11])) = bq
	goto c3
aW:
	m.StepsLeft = b - 1
	gh = Fn9892(m, br)
	a = m.M
	b = m.StepsLeft
	aM = gh
	goto aX
aY:
	m.StepsLeft = b - 1
	gj = Fn5914(m, c, aM)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		h = e
		i = c
		j = f
		k = aM
		p = d
		l = v
		n = q
		o = 15
		goto a
	}
	F = gj
	goto aZ
a0:
	gm = *(*int32)(unsafe.Add(a, _consts[12]))
	am = gm
	goto a1
a2:
	cw = gn
	goto a3
a4:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(g == 16) != 0 {
		goto c4
	}
	bs = am
c5:
	gs = m.G1
	if gs == 0 {
		goto c6
	}
c7:
	bt = bs
	goto a5
c4:
	m.StepsLeft = b - 1
	gq = Fn9884(m, 25170152, 4)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		h = e
		i = c
		j = f
		k = am
		p = d
		l = v
		n = F
		o = 16
		goto a
	}
	bs = gq
	goto c5
c6:
	*(*int32)(unsafe.Add(a, _consts[12])) = bs
	goto c7
a6:
	m.StepsLeft = b - 1
	gu = Fn9892(m, bt)
	a = m.M
	b = m.StepsLeft
	Q = gu
	goto a7
a8:
	m.StepsLeft = b - 1
	gw = Fn5914(m, c, Q)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		h = e
		i = c
		j = f
		k = Q
		p = d
		l = v
		n = F
		o = 17
		goto a
	}
	aN = gw
	goto a9
ba:
	m.StepsLeft = b - 1
	gz = Fn499(m, v, F, aN, f)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		h = e
		i = aN
		j = f
		k = Q
		p = d
		l = v
		n = F
		o = 18
		goto a
	}
	bu = gz
	goto bb
bd:
	m.StepsLeft = b - 1
	gD = Fn500(m, B)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = e
		i = B
		j = f
		k = w
		p = d
		l = x
		n = y
		o = 19
		goto a
	}
	aO = gD
	goto be
bf:
	m.StepsLeft = b - 1
	gG = Fn501(m, e, aO)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		h = e
		i = aO
		j = f
		k = w
		p = d
		l = x
		n = y
		o = 20
		goto a
	}
	aP = gG
	goto bg
bh:
	m.StepsLeft = b - 1
	gJ = Fn502(m, aP, f)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = e
		i = aP
		j = f
		k = w
		p = d
		l = x
		n = y
		o = 21
		goto a
	}
	cx = gJ
	goto bi
bj:
	if R == 2 {
		cQ = e
		cR = R
		cS = f
		cT = bv
		cY = d
		cU = bw
		cV = G
		goto bF
	}
	aQ = E + 12
	S = E + 8
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn457(m, R, aQ, S)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		h = e
		i = R
		j = f
		k = aQ
		p = d
		l = S
		n = G
		o = 22
		goto a
	}
	goto bm
bn:
	gP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = gQ
	T = gP
	goto bo
bp:
	cy = 0
	gS = m.G1
	if gS == 2 {
		goto c8
	}
	t = f
	cz = cy
	L = float64(0)
c9:
	gZ = m.G1
	if gZ == 2 {
		goto da
	}
	U = cy
db:
	g6 = m.G1
	if g6 != 0 {
		goto dc
	}
	by = base.B2i32(t == 0)
dd:
	g7 = m.G1
	if g7 == 0 {
		goto de
	}
	bz = by
df:
	g9 = m.G1
	cC = 0
	if base.B2i32(g9 == cC)|base.B2i32(U == cC) != 0 {
		goto dg
	}
dh:
	hb = m.G1
	if hb == 0 {
		goto di
	}
	cD = bz
dj:
	hc = m.G1
	if hc == 0 {
		goto dk
	}
	V = cD
dl:
	he = m.G1
	if he == 0 {
		goto dm
	}
dn:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(U == 1) != 0 {
		goto do
	}
	bT = L
dp:
	hh = m.G1
	if hh == 0 {
		goto dq
	}
	bU = bT
dr:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(U == 2) != 0 {
		goto ds
	}
	bV = bU
dt:
	hk = m.G1
	if hk == 0 {
		goto du
	}
	bW = bV
dv:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(U == 3) != 0 {
		goto dw
	}
dx:
	hn = m.G1
	if hn == 0 {
		goto dy
	}
	cX = bW
dz:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(U == 4) != 0 {
		goto dA
	}
	cG = t
dB:
	hr = m.G1
	if hr == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hB = m.G1
	if hB == 1 {
		h = e
		i = u
		j = f
		k = T
		p = d
		l = S
		n = G
		o = 23
		goto a
	}
	au = X
	goto bq
c8:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 16
	gW = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bx)))
	iN = *(*float64)(unsafe.Add(a, uint32(bx)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	t = gX
	cz = gY
	L = iN
	goto c9
f:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = ao
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = t
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = an
	*(*float64)(unsafe.Add(a, uint32(bA)+8)) = at
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 16
	X = float64(0)
	goto c
da:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	U = g5
	goto db
dc:
	by = cz
	goto dd
de:
	if by == 0 {
		goto dD
	}
dE:
	cA = 0
	cB = base.B2i32(t&1 == cA)
	if cB == cA {
		goto dF
	}
	bz = cB
	goto df
dD:
	g8 = base.B2i32(t&3 == 0)
	if t&3 == 0 {
		cD = g8
		goto dj
	}
	goto dE
dF:
	X = base.F64_convert_i32_s(t >> 1)
	goto c
dg:
	m.StepsLeft = b - 1
	Fn5041(m, t, 25187664)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		an = bz
		at = L
		ao = 0
		goto f
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	V = hd&31 - 4
	goto dl
dm:
	switch V {
	case 0:
		goto dG
	case 1:
		bW = L
		goto dv
	default:
		cX = L
		goto dz
	case 6:
	case 11:
		bU = L
		goto dr
	}
	goto dn
dG:
	iO = *(*float64)(unsafe.Add(a, uint32(t+12)))
	X = iO
	goto c
do:
	m.StepsLeft = b - 1
	iP = Fn4176(m, t)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hg = m.G1
	if hg == cE {
		an = V
		at = L
		ao = cE
		goto f
	}
	bT = iP
	goto dp
dq:
	X = bT
	goto c
ds:
	m.StepsLeft = b - 1
	iQ = Fn7584(m, t)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		an = V
		at = bU
		ao = 2
		goto f
	}
	bV = iQ
	goto dt
du:
	X = bV
	goto c
dw:
	m.StepsLeft = b - 1
	Fn5041(m, t, 25187664)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		an = V
		at = bW
		ao = 3
		goto f
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	cF = 4
	m.StepsLeft = b - 1
	hp = Fn7561(m, t, cF, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		an = V
		at = cX
		ao = cF
		goto f
	}
	cG = hp
	goto dB
dC:
	iR = *(*float64)(unsafe.Add(a, uint32(cG+12)))
	X = iR
	goto c
br:
	bB = 0
	hD = m.G1
	if hD == 2 {
		goto dH
	}
	bC = e
	bD = 36
	aR = 25599972
	cH = bB
	cI = bB
dI:
	hN = m.G1
	if hN == 2 {
		goto dJ
	}
	cJ = bB
dK:
	hU = m.G1
	if hU == 0 {
		goto dL
	}
	bF = cH
	bG = cI
dM:
	hZ = m.G1
	cL = 0
	if base.B2i32(hZ == cL)|base.B2i32(cJ == cL) != 0 {
		goto dN
	}
	cM = aR
dO:
	h2 = m.G1
	if h2 == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ic = m.G1
	if ic == 1 {
		h = e
		i = u
		j = f
		k = T
		p = au
		l = S
		n = G
		o = 24
		goto a
	}
	H = cN
	goto bs
dH:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 20
	hH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(ap)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bC = hI
	bD = hJ
	aR = hK
	cH = hM
	cI = hL
	goto dI
dQ:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = 0
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bF
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 20
	cN = 0
	goto n
dJ:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	cJ = hT
	goto dK
dL:
	hV = m.G0
	bE = hV - 16
	m.G0 = bE
	m.StepsLeft = b - 1
	cK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cK
	hW = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+12)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX+328)))
	bF = hY
	bG = bE
	goto dM
dN:
	m.StepsLeft = b - 1
	h0 = Fn5553(m, bF, bC, bD, aR)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto dQ
	}
	cM = h0
	goto dO
dP:
	m.G0 = bG + 16
	cN = cM
	goto n
bt:
	cO = H + 20
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ie&1 == 0 {
		goto dR
	}
	bH = cO
dS:
	if u == 0 {
		I = u
		goto g
	}
	if u&3 != 0 {
		I = u
		goto g
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if ih&31 != 15 {
		I = u
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if ii != 3 {
		I = u
		goto g
	}
	ij = *(*int32)(unsafe.Add(a, uint32(u+12)))
	I = ij
g:
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = I
	ar = I
	J = bH
	aS = base.B2i32(I == 0)
	goto bu
dR:
	ig = *(*int32)(unsafe.Add(a, uint32(cO)))
	bH = ig
	goto dS
bv:
	if aS != 0 {
		goto h
	}
	if ar&3 != 0 {
		goto h
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5546(m, H, ar)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		h = H
		i = ar
		j = J
		k = T
		p = au
		l = aS
		n = G
		o = 25
		goto a
	}
	goto h
by:
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float32)(unsafe.Add(a, uint32(J)+12)) = base.F32_demote_f64(au)
	m.G0 = E + 16
	m.StepsLeft = b
	return H
bA:
	ip = *(*int32)(unsafe.Add(a, _consts[13]))
	aT = ip
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4979(m, aT, 25260804, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		h = aT
		i = bI
		j = bJ
		k = bK
		p = bX
		l = bL
		n = bM
		o = 26
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	iu = *(*int32)(unsafe.Add(a, _consts[13]))
	bN = iu
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4979(m, bN, 25260804, 0)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		h = bN
		i = cR
		j = cS
		k = cT
		p = cY
		l = cU
		n = cV
		o = 27
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, b5, b6, b7, b8, b9, s, ca, cb, cc, cd, ce, cf, cg, ch, t int32
	var q, Z, D, n, aa, bk, aJ, ci, cj, ck, cl, cm, cn, co, d, cp int32
	var cq, bl, l, cr, bm, cs, ct, c, cu, cv, E, cw, bn, cx, cy, bo int32
	var cz, aK, cA, aL, cB, cC, ab, x, cD, cE, cF, aM, cG, aN, cH, o int32
	var cI, F, ac, cJ, bp, cK, cL, cM, cN, cO, ad, cP, cQ, cR, cS, ae int32
	var aO, aP, bq, cT, cU, cV, cW, cX, cY, cZ, br, c0, c1, aQ, c2, bs int32
	var c3, c4, bt, c5, c6, c7, c8, c9, da, db, af, dc, dd, de, bu, df int32
	var G, dg, dh, H, di, bv, dj, dk, dl, aR, dm, ag, dn, do, ah, dp int32
	var dq, dr, bw, aS, bx, I, ds, dt, J, du, by, dv, dw, dx, aT, dy int32
	var ai, dz, dA, aj, dB, aU, dC, dD, dE, dF, dG, ak, dH, dI, dJ, dK int32
	var aV, aW, bz, bA, dL, dM, dN, dO, dP, dQ, dR, bB, dS, dT, K, al int32
	var am, aX, dU, bC, dV, dW, bD, dX, dY, aY, bE, dZ, d0, d1, d2, d3 int32
	var d4, an, d5, d6, d7, bF, d8, k, d9, L, ea, eb, N, ec, bG, ed int32
	var ee, ef, aZ, eg, ao, eh, ei, ap, ej, ek, el, u, em, O, en, eo int32
	var P, ep, bH, eq, er, es, a0, et, a1, eu, ev, aq, y, ew, bI, ex int32
	var ey, a2, ez, ar, eA, bJ, eB, eC, as, eD, eE, eF, bK, a3, Q, eG int32
	var eH, R, eI, bL, eJ, eK, eL, a4, eM, at, eN, eO, au, eP, eQ, eR int32
	var p, eS, bM, eT, a5, S, eU, bN, eV, eW, eX, a6, eY, a7, eZ, e0 int32
	var av, z, e1, bO, e2, e3, a8, e4, aw, e5, bP, e6, e7, ax, e8, e9 int32
	var fa, bQ, ay, v, A, fb, fc, T, fd, bR, fe, ff, fg, a9, fh, az int32
	var fi, fj, aA, fk, ba, fl, fm, fn, fo, fp, aB, fq, fr, fs, ft, bb int32
	var bc, bS, bT, fu, fv, fw, fx, fy, fz, fA, bU, fB, fC, U, aC, aD int32
	var bd, fD, bV, fE, fF, bW, fG, fH, be, bX, fI, fJ, fK, fL, fM, fN int32
	var aE, fO, fP, fQ, bY, fR, r, fS, aF, fT, fU, V, fV, bZ, fW, fX int32
	var fY, bf, fZ, aG, f0, f1, aH, f2, f3, f4, B, f5, C, f6, b0, f7 int32
	var f8, W, f9, ga, X, gb, b1, gc, gd, ge, bg, gf, bh, gg, gh, Y int32
	var gi, b2, gj, gk, bi, gl, gm, gn, bj, gp, b3, b4, gq, e, f, g int32
	var h, i, j, gr, gs, gt, gu, gv, gw, w, gx, gy, gz int32
	_ = gm
	aI = 0
	b5 = m.G1
	if b5 == 2 {
		goto g
	}
	t = l0
	q = l1
	Z = l2
	D = l3
	n = l4
	aa = l5
	bk = aI
	aJ = aI
h:
	ci = m.G1
	if ci == 2 {
		goto i
	}
	d = aI
j:
	cp = m.G1
	if cp == 0 {
		goto k
	}
	l = bk
l:
	cr = m.G1
	bm = 0
	if base.B2i32(cr == bm)|base.B2i32(d == bm) != 0 {
		goto m
	}
	c = aJ
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	E = Z
p:
	cw = m.G1
	if E != 0 {
		goto q
	}
	bn = 1
r:
	if bn != 0 {
		goto s
	}
	aL = E
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	ab = aL
	x = D
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	aM = ab
x:
	cG = m.G1
	if cG != 0 {
		goto y
	}
	aN = base.B2i32(aM != 2)
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	o = aN
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	F = t
	ac = q
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	G = x
F:
	dg = m.G1
	if dg == 0 {
		goto G
	}
	H = ac
H:
	di = m.G1
	if H != 0 {
		goto I
	}
	bv = 1
J:
	if bv != 0 {
		goto K
	}
	ag = H
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	ah = F
N:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	bw = ah
P:
	aS = bw
	bx = ag
	I = G
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	J = bx
S:
	du = m.G1
	if J != 0 {
		goto T
	}
	by = 1
U:
	if by != 0 {
		goto V
	}
	ai = J
W:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	aj = aS
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	k = ai
aa:
	d9 = m.G1
	if d9 != 0 {
		goto ab
	}
	L = base.B2i32(k == 2)
ac:
	ea = m.G1
	if ea == 0 {
		goto ad
	}
	N = I
ae:
	ec = m.G1
	if N != 0 {
		goto af
	}
	bG = 1
ag:
	if bG != 0 {
		goto ah
	}
	ao = N
ai:
	eh = m.G1
	if eh == 0 {
		goto aj
	}
	ap = L
ak:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 9) != 0 {
		goto al
	}
	u = ao
am:
	em = m.G1
	if em != 0 {
		goto an
	}
	O = base.B2i32(u == 2)
ao:
	en = m.G1
	if en == 0 {
		goto ap
	}
	P = o
aq:
	ep = m.G1
	if P != 0 {
		goto ar
	}
	bH = 1
as:
	if bH != 0 {
		goto at
	}
	a1 = P
au:
	eu = m.G1
	if eu == 0 {
		goto av
	}
	aq = O
	y = a1
aw:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	a2 = aq
ay:
	ez = m.G1
	if ez == 0 {
		goto az
	}
	ar = a2
aA:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 12) != 0 {
		goto aB
	}
	as = ar
aC:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(d == 13) != 0 {
		goto aD
	}
	bK = as
aE:
	a3 = bK
	Q = y
aF:
	eG = m.G1
	if eG == 0 {
		goto aG
	}
	R = u
aH:
	eI = m.G1
	if R != 0 {
		goto aI
	}
	bL = 1
aJ:
	if bL != 0 {
		goto aK
	}
	at = R
aL:
	eN = m.G1
	if eN == 0 {
		goto aM
	}
	au = a3
aN:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 15) != 0 {
		goto aO
	}
	p = at
aP:
	eS = m.G1
	if eS == 0 {
		goto aQ
	}
	a5 = au
	S = Q
aR:
	eU = m.G1
	if S != 0 {
		goto aS
	}
	bN = 1
aT:
	if bN != 0 {
		goto aU
	}
	a7 = S
aV:
	eZ = m.G1
	if eZ == 0 {
		goto aW
	}
	av = a5
	z = a7
aX:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 17) != 0 {
		goto aY
	}
	a8 = av
aZ:
	e4 = m.G1
	if e4 == 0 {
		goto a0
	}
	aw = a8
a1:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 18) != 0 {
		goto a2
	}
	ax = aw
a3:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 19) != 0 {
		goto a4
	}
	bQ = ax
a5:
	ay = bQ
	v = z
	A = p
b:
	fb = m.G1
	if fb == 0 {
		goto a6
	}
	T = k
a7:
	fd = m.G1
	if T != 0 {
		goto a8
	}
	bR = 1
a9:
	if bR != 0 {
		goto ba
	}
	az = T
bb:
	fi = m.G1
	if fi == 0 {
		goto bc
	}
	aA = ay
bd:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 21) != 0 {
		goto be
	}
	r = az
bf:
	fS = m.G1
	if fS != 0 {
		goto bg
	}
	aF = base.B2i32(r == 2)
bh:
	fT = m.G1
	if fT == 0 {
		goto bi
	}
	V = A
bj:
	fV = m.G1
	if V != 0 {
		goto bk
	}
	bZ = 1
bl:
	if bZ != 0 {
		goto bm
	}
	aG = V
bn:
	f0 = m.G1
	if f0 == 0 {
		goto bo
	}
	aH = aF
bp:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 23) != 0 {
		goto bq
	}
	B = aG
br:
	f5 = m.G1
	if f5 == 0 {
		goto bs
	}
	C = aH
bt:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 24) != 0 {
		goto bu
	}
	W = v
bv:
	f9 = m.G1
	if f9 == 0 {
		goto bw
	}
	X = B
bx:
	gb = m.G1
	if X != 0 {
		goto by
	}
	b1 = 1
bz:
	if b1 != 0 {
		goto bA
	}
	bh = X
bB:
	gg = m.G1
	if gg == 0 {
		goto bC
	}
	Y = bh
bD:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 26) != 0 {
		goto bE
	}
	bi = C
bF:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 27) != 0 {
		goto bG
	}
bH:
	bj = Y
c:
	gp = m.G1
	if gp != 0 {
		goto bI
	}
	b3 = n
bJ:
	b4 = b3
bK:
	gq = m.G1
	if gq == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 32
	b9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ca
	q = ch
	Z = cb
	D = cc
	n = cd
	aa = ce
	bk = cf
	aJ = cg
	goto h
a:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = j
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = i
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 32
	m.StepsLeft = b
	return 0
i:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	d = co
	goto j
k:
	cq = m.G0
	bl = cq - 96
	m.G0 = bl
	l = bl
	goto l
m:
	m.StepsLeft = b - 1
	cs = Fn571(m, t, q, Z, D, n, aa)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		e = t
		f = q
		g = Z
		h = D
		i = aJ
		j = 0
		goto a
	}
	c = cs
	goto n
o:
	cv = *(*int32)(unsafe.Add(a, _consts[14]))
	E = cv
	goto p
q:
	bn = cw
	goto r
s:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 1) != 0 {
		goto bM
	}
	aK = E
bN:
	cA = m.G1
	if cA == 0 {
		goto bO
	}
bP:
	aL = aK
	goto t
bM:
	m.StepsLeft = b - 1
	cy = Fn9884(m, 25239898, 5)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cz = m.G1
	if cz == bo {
		e = t
		f = q
		g = E
		h = D
		i = c
		j = bo
		goto a
	}
	aK = cy
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[14])) = aK
	goto bP
u:
	m.StepsLeft = b - 1
	cC = Fn9892(m, aL)
	a = m.M
	b = m.StepsLeft
	ab = cC
	x = 2
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn5914(m, n, ab)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		e = t
		f = q
		g = ab
		h = x
		i = c
		j = 2
		goto a
	}
	aM = cE
	goto x
y:
	aN = aM
	goto z
A:
	if aN != 0 {
		b4 = x
		goto bK
	}
	o = base.B2i32(uint32(q) <= uint32(c))
	goto B
C:
	if o != 0 {
		aS = t
		bx = q
		I = x
		goto Q
	}
	F = t + c
	ac = q - c
	goto D
E:
	bp = 0
	cK = m.G1
	if cK == 2 {
		goto bQ
	}
	ae = F
	aO = ac
	aP = aa
	bq = bp
bR:
	cT = m.G1
	if cT == 2 {
		goto bS
	}
	br = bp
bT:
	c0 = m.G1
	if c0 == 0 {
		goto bU
	}
	aQ = bq
bV:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(br == bs) != 0 {
		goto bW
	}
	bt = ae
bX:
	c5 = m.G1
	if c5 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	df = m.G1
	if df == 1 {
		e = F
		f = ac
		g = o
		h = x
		i = c
		j = 3
		goto a
	}
	G = bu
	goto F
bQ:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = cP
	aO = cQ
	aP = cR
	bq = cS
	goto bR
bZ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aQ
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	bu = 0
	goto d
bS:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	br = cZ
	goto bT
bU:
	c1 = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = c1
	goto bV
bW:
	m.StepsLeft = b - 1
	c3 = Fn9412(m, aQ, ae, aO, aP)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto bZ
	}
	bt = c3
	goto bX
bY:
	bu = bt
	goto d
G:
	dh = *(*int32)(unsafe.Add(a, _consts[16]))
	H = dh
	goto H
I:
	bv = di
	goto J
K:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 4) != 0 {
		goto b0
	}
	aR = H
b1:
	dm = m.G1
	if dm == 0 {
		goto b2
	}
b3:
	ag = aR
	goto L
b0:
	m.StepsLeft = b - 1
	dk = Fn9884(m, 25214704, 8)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		e = F
		f = H
		g = o
		h = G
		i = c
		j = 4
		goto a
	}
	aR = dk
	goto b1
b2:
	*(*int32)(unsafe.Add(a, _consts[16])) = aR
	goto b3
M:
	m.StepsLeft = b - 1
	do = Fn9892(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = do
	goto N
O:
	m.StepsLeft = b - 1
	dq = Fn5930(m, n, ah, G)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		e = ah
		f = ag
		g = o
		h = G
		i = c
		j = 5
		goto a
	}
	bw = dq
	goto P
R:
	dt = *(*int32)(unsafe.Add(a, _consts[17]))
	J = dt
	goto S
T:
	by = du
	goto U
V:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 6) != 0 {
		goto b4
	}
	aT = J
b5:
	dy = m.G1
	if dy == 0 {
		goto b6
	}
b7:
	ai = aT
	goto W
b4:
	m.StepsLeft = b - 1
	dw = Fn9884(m, 25182113, 5)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		e = aS
		f = J
		g = o
		h = I
		i = c
		j = 6
		goto a
	}
	aT = dw
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[17])) = aT
	goto b7
X:
	m.StepsLeft = b - 1
	dA = Fn9892(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = dA
	goto Y
Z:
	aU = 0
	dC = m.G1
	if dC == 2 {
		goto b8
	}
	aV = n
	aW = aj
	bz = aU
	bA = aU
b9:
	dL = m.G1
	if dL == 2 {
		goto ca
	}
	bB = aU
cb:
	dS = m.G1
	if dS == 0 {
		goto cc
	}
	al = aW
	am = bz
	aX = bA
cd:
	dU = m.G1
	bC = 0
	if base.B2i32(dU == bC)|base.B2i32(bB == bC) != 0 {
		goto ce
	}
	bD = al
cf:
	dX = m.G1
	if dX == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d8 = m.G1
	if d8 == 1 {
		e = aj
		f = ai
		g = o
		h = I
		i = c
		j = 7
		goto a
	}
	k = bF
	goto aa
b8:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ak)))
	dI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aV = dH
	aW = dI
	bz = dJ
	bA = dK
	goto b9
ch:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aX
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bF = 0
	goto e
ca:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bB = dR
	goto cb
cc:
	dT = m.G0
	K = dT - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aW
	al = K + 12
	am = K
	aX = K + 8
	goto cd
ce:
	m.StepsLeft = b - 1
	dV = Fn5921(m, aV, al, aX)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto ch
	}
	bD = dV
	goto cf
cg:
	dY = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.G0 = am + 16
	if bD != 0 {
		goto ci
	}
	aY = 10
cj:
	if aY == 10 {
		goto ck
	}
	bE = aY
cl:
	bF = bE
	goto e
ci:
	aY = dY
	goto cj
ck:
	bE = 2
	goto cl
ab:
	L = aj
	goto ac
ad:
	if L != 0 {
		ay = L
		v = o
		A = I
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, _consts[18]))
	N = eb
	goto ae
af:
	bG = ec
	goto ag
ah:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 8) != 0 {
		goto cm
	}
	aZ = N
cn:
	eg = m.G1
	if eg == 0 {
		goto co
	}
cp:
	ao = aZ
	goto ai
cm:
	m.StepsLeft = b - 1
	ee = Fn9884(m, 25220813, 6)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		e = L
		f = k
		g = o
		h = N
		i = c
		j = 8
		goto a
	}
	aZ = ee
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[18])) = aZ
	goto cp
aj:
	m.StepsLeft = b - 1
	ei = Fn9892(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = ei
	goto ak
al:
	m.StepsLeft = b - 1
	ek = Fn5914(m, n, ap)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		e = ap
		f = k
		g = o
		h = ao
		i = c
		j = 9
		goto a
	}
	u = ek
	goto am
an:
	O = ap
	goto ao
ap:
	if O != 0 {
		a3 = O
		Q = o
		goto aF
	}
	eo = *(*int32)(unsafe.Add(a, _consts[19]))
	P = eo
	goto aq
ar:
	bH = ep
	goto as
at:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 10) != 0 {
		goto cq
	}
	a0 = P
cr:
	et = m.G1
	if et == 0 {
		goto cs
	}
ct:
	a1 = a0
	goto au
cq:
	m.StepsLeft = b - 1
	er = Fn9884(m, 25220813, 6)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		e = O
		f = k
		g = P
		h = u
		i = c
		j = 10
		goto a
	}
	a0 = er
	goto cr
cs:
	*(*int32)(unsafe.Add(a, _consts[19])) = a0
	goto ct
av:
	m.StepsLeft = b - 1
	ev = Fn9892(m, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = 201
	aq = l + 80
	y = ev
	goto aw
ax:
	bI = 1
	m.StepsLeft = b - 1
	ex = Fn10772(m, k, 42, bI, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bI {
		e = aq
		f = k
		g = y
		h = u
		i = c
		j = 11
		goto a
	}
	a2 = ex
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = a2
	ar = l - -64
	goto aA
aB:
	bJ = 1
	m.StepsLeft = b - 1
	eB = Fn10772(m, u, 43, bJ, ar)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bJ {
		e = ar
		f = k
		g = y
		h = u
		i = c
		j = 12
		goto a
	}
	as = eB
	goto aC
aD:
	m.StepsLeft = b - 1
	eE = Fn5930(m, n, y, as)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		e = as
		f = k
		g = y
		h = u
		i = c
		j = 13
		goto a
	}
	bK = eE
	goto aE
aG:
	eH = *(*int32)(unsafe.Add(a, _consts[20]))
	R = eH
	goto aH
aI:
	bL = eI
	goto aJ
aK:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 14) != 0 {
		goto cu
	}
	a4 = R
cv:
	eM = m.G1
	if eM == 0 {
		goto cw
	}
cx:
	at = a4
	goto aL
cu:
	m.StepsLeft = b - 1
	eK = Fn9884(m, 25220835, 4)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		e = a3
		f = k
		g = Q
		h = R
		i = c
		j = 14
		goto a
	}
	a4 = eK
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[20])) = a4
	goto cx
aM:
	m.StepsLeft = b - 1
	eO = Fn9892(m, at)
	a = m.M
	b = m.StepsLeft
	au = eO
	goto aN
aO:
	m.StepsLeft = b - 1
	eQ = Fn5914(m, n, au)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		e = au
		f = k
		g = Q
		h = at
		i = c
		j = 15
		goto a
	}
	p = eQ
	goto aP
aQ:
	bM = base.B2i32(p == 2)
	if p == 2 {
		ay = bM
		v = Q
		A = p
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, _consts[21]))
	a5 = bM
	S = eT
	goto aR
aS:
	bN = eU
	goto aT
aU:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 16) != 0 {
		goto cy
	}
	a6 = S
cz:
	eY = m.G1
	if eY == 0 {
		goto cA
	}
cB:
	a7 = a6
	goto aV
cy:
	m.StepsLeft = b - 1
	eW = Fn9884(m, 25220835, 4)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		e = a5
		f = k
		g = S
		h = p
		i = c
		j = 16
		goto a
	}
	a6 = eW
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[21])) = a6
	goto cB
aW:
	m.StepsLeft = b - 1
	e0 = Fn9892(m, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 201
	av = l + 48
	z = e0
	goto aX
aY:
	bO = 1
	m.StepsLeft = b - 1
	e2 = Fn10772(m, k, 42, bO, av)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == bO {
		e = av
		f = k
		g = z
		h = p
		i = c
		j = 17
		goto a
	}
	a8 = e2
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = a8
	aw = l + 32
	goto a1
a2:
	bP = 1
	m.StepsLeft = b - 1
	e6 = Fn10772(m, p, 43, bP, aw)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == bP {
		e = aw
		f = k
		g = z
		h = p
		i = c
		j = 18
		goto a
	}
	ax = e6
	goto a3
a4:
	m.StepsLeft = b - 1
	e9 = Fn5930(m, n, z, ax)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = ax
		f = k
		g = z
		h = p
		i = c
		j = 19
		goto a
	}
	bQ = e9
	goto a5
a6:
	fc = *(*int32)(unsafe.Add(a, _consts[22]))
	T = fc
	goto a7
a8:
	bR = fd
	goto a9
ba:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 20) != 0 {
		goto cC
	}
	a9 = T
cD:
	fh = m.G1
	if fh == 0 {
		goto cE
	}
cF:
	az = a9
	goto bb
cC:
	m.StepsLeft = b - 1
	ff = Fn9884(m, 25284653, 6)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		e = ay
		f = T
		g = v
		h = A
		i = c
		j = 20
		goto a
	}
	a9 = ff
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[22])) = a9
	goto cF
bc:
	m.StepsLeft = b - 1
	fj = Fn9892(m, az)
	a = m.M
	b = m.StepsLeft
	aA = fj
	goto bd
be:
	ba = 0
	fl = m.G1
	if fl == 2 {
		goto cG
	}
	bb = n
	bc = aA
	bS = ba
	bT = ba
cH:
	fu = m.G1
	if fu == 2 {
		goto cI
	}
	bU = ba
cJ:
	fB = m.G1
	if fB == 0 {
		goto cK
	}
	aC = bc
	aD = bS
	bd = bT
cL:
	fD = m.G1
	bV = 0
	if base.B2i32(fD == bV)|base.B2i32(bU == bV) != 0 {
		goto cM
	}
	bW = aC
cN:
	fG = m.G1
	if fG == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fR = m.G1
	if fR == 1 {
		e = aA
		f = az
		g = v
		h = A
		i = c
		j = 21
		goto a
	}
	r = bY
	goto bf
cG:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(aB)))
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bb = fq
	bc = fr
	bS = fs
	bT = ft
	goto cH
cP:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bd
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	bY = 0
	goto f
cI:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bU = fA
	goto cJ
cK:
	fC = m.G0
	U = fC - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bc
	aC = U + 12
	aD = U
	bd = U + 8
	goto cL
cM:
	m.StepsLeft = b - 1
	fE = Fn5921(m, bb, aC, bd)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto cP
	}
	bW = fE
	goto cN
cO:
	fH = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	m.G0 = aD + 16
	if bW != 0 {
		goto cQ
	}
	be = 10
cR:
	if be == 10 {
		goto cS
	}
	bX = be
cT:
	bY = bX
	goto f
cQ:
	be = fH
	goto cR
cS:
	bX = 2
	goto cT
bg:
	aF = aA
	goto bh
bi:
	if aF != 0 {
		bj = A
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, _consts[23]))
	V = fU
	goto bj
bk:
	bZ = fV
	goto bl
bm:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 22) != 0 {
		goto cU
	}
	bf = V
cV:
	fZ = m.G1
	if fZ == 0 {
		goto cW
	}
cX:
	aG = bf
	goto bn
cU:
	m.StepsLeft = b - 1
	fX = Fn9884(m, 25209151, 4)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = aF
		f = r
		g = v
		h = V
		i = c
		j = 22
		goto a
	}
	bf = fX
	goto cV
cW:
	*(*int32)(unsafe.Add(a, _consts[23])) = bf
	goto cX
bo:
	m.StepsLeft = b - 1
	f1 = Fn9892(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = f1
	goto bp
bq:
	m.StepsLeft = b - 1
	f3 = Fn5914(m, n, aH)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		e = aH
		f = r
		g = v
		h = aG
		i = c
		j = 23
		goto a
	}
	B = f3
	goto br
bs:
	if B == 2 {
		bj = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25
	C = l + 16
	goto bt
bu:
	b0 = 1
	m.StepsLeft = b - 1
	f7 = Fn10772(m, B, 37, b0, C)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == b0 {
		e = C
		f = r
		g = v
		h = B
		i = c
		j = 24
		goto a
	}
	W = f7
	goto bv
bw:
	ga = *(*int32)(unsafe.Add(a, _consts[24]))
	X = ga
	goto bx
by:
	b1 = gb
	goto bz
bA:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 25) != 0 {
		goto cY
	}
	bg = X
cZ:
	gf = m.G1
	if gf == 0 {
		goto c0
	}
c1:
	bh = bg
	goto bB
cY:
	m.StepsLeft = b - 1
	gd = Fn9884(m, 25209151, 4)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		e = C
		f = r
		g = W
		h = X
		i = c
		j = 25
		goto a
	}
	bg = gd
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[24])) = bg
	goto c1
bC:
	m.StepsLeft = b - 1
	gh = Fn9892(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	Y = gh
	goto bD
bE:
	b2 = 1
	m.StepsLeft = b - 1
	gj = Fn10772(m, W, 43, b2, l)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == b2 {
		e = C
		f = r
		g = W
		h = Y
		i = c
		j = 26
		goto a
	}
	bi = gj
	goto bF
bG:
	m.StepsLeft = b - 1
	gm = Fn5930(m, n, Y, bi)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		e = bi
		f = r
		g = W
		h = Y
		i = c
		j = 27
		goto a
	}
	goto bH
bI:
	b3 = bj
	goto bJ
bL:
	m.G0 = l + 96
	m.StepsLeft = b
	return b4
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, dP, dQ, dR, dS, dT, w, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d, g, b, cj, ck, aF, I, A, cl, d3, d4, d5, d6, d7, d8, d9 int32
	var f, ea, eb, cm, cn, J, aG, e, ec, ed, co, cp, bl, x, bm, ee int32
	var cq, ag, aH, ef, K, eg, cr, cs, eh, ei, ah, ej, bn, ct, cu, cv int32
	var ek, aI, cw, aJ, el, aK, aL, ai, aj, em, en, cx, eo, bo, ep, aM int32
	var cy, bp, ak, bq, eq, L, aN, cz, cA, cB, cC, N, al, O, am, an int32
	var er, cD, es, cE, et, cF, cG, D, br, bs, P, B, eu, ev, bt, t int32
	var ew, ex, cH, bu, bv, ey, cI, ao, aO, ez, Q, eA, cJ, eB, eC, ap int32
	var eD, aP, eE, cK, cL, eF, aQ, cM, aR, eG, aS, aT, aq, ar, eH, eI int32
	var eJ, bw, eK, aU, cN, bx, as, by, eL, R, aV, cO, cP, cQ, cR, S int32
	var T, at, U, u, eM, cS, aW, eN, aX, eO, aY, eP, cT, aZ, eQ, bz int32
	var V, cU, cV, cW, cX, bA, cY, cZ, c0, bB, c1, c2, eR, au, c3, bC int32
	var a0, s, eS, eT, eU, c4, c5, bD, bE, y, eV, c6, av, a1, eW, c7 int32
	var eX, c8, eY, eZ, aw, e0, bF, c9, da, e1, bG, db, bH, a2, a3, ax int32
	var e2, e3, e4, bI, e5, a4, bJ, dc, bK, e6, W, a5, dd, de, df, dg int32
	var X, Y, E, F, e7, bL, e8, e9, dh, bM, di, bN, fa, dj, a6, fb int32
	var bO, fc, ay, a7, az, fd, fe, ff, G, dk, dl, v, a8, H, fg, dm int32
	var bP, bQ, fh, dn, aA, a9, fi, Z, fj, do, fk, fl, aB, fm, ba, fn int32
	var dp, dq, fo, bR, dr, bS, bb, bc, aC, aD, fp, fq, fr, bT, fs, bd int32
	var ds, be, aE, bU, ft, aa, bV, dt, du, ab, ac, ad, ae, af, fu, fv int32
	var fw, dv, bW, dw, bX, fx, dx, bf, fy, bY, fz, bg, bZ, bh, fA, fB int32
	var dy, dz, dA, dB, dC, dD, fC, fD, fE, b0, b1, b2, b3, b4, b5, fF int32
	var fG, bi, fH, fI, fJ, dE, b6, b7, b8, b9, ca, cb, fK, fL, bj, fM int32
	var fN, fO, dF, cc, cd, ce, cf, cg, ch, fP, fQ, bk, fR, fS, fT, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, fU, fV, ci, fW, fX, fY, h, i int32
	var j, k, l, n, o, p, q, r, fZ, f0, f1, f2, f3, f4, z, f5 int32
	var f6, f7 int32
	var f8, f9, ga, gb, gc int64
	C = 0
	dP = m.G1
	if dP == 2 {
		goto i
	}
	d = l0
	g = l1
	b = l2
	cj = C
	ck = C
	aF = C
	I = C
	A = C
	cl = C
j:
	d3 = m.G1
	if d3 == 2 {
		goto k
	}
	f = C
l:
	ea = m.G1
	if ea == 0 {
		goto m
	}
	J = cj
	aG = ck
	e = cl
n:
	ec = m.G1
	if ec == 0 {
		goto o
	}
	bl = J
	x = aG
	bm = aF
p:
	ee = m.G1
	if ee == 0 {
		goto q
	}
	ag = bl
	aH = bm
r:
	ef = m.G1
	if ef == 0 {
		goto s
	}
	K = I
t:
	eg = m.G1
	cr = 0
	if base.B2i32(eg == cr)|base.B2i32(f == cr) != 0 {
		goto u
	}
	ah = ag
v:
	ej = m.G1
	if ej == 0 {
		goto w
	}
	cu = ah
	cv = K
x:
	ek = m.G1
	if ek == 0 {
		goto y
	}
	aK = cu
	aL = aH
	ai = cv
	aj = A
z:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	bo = x
B:
	ep = m.G1
	if ep == 0 {
		N = aK
		al = bo
		O = aL
		am = ai
		an = aj
		goto b
	}
	aM = aK
	cy = bo
	bp = aL
	ak = ai
	bq = aj
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	cA = aM
	cB = cy
	cC = bp
E:
	N = cA
	al = cB
	O = cC
	am = ak
	an = bq
b:
	er = m.G1
	if er == 0 {
		goto F
	}
	cF = N
	cG = al
G:
	D = cF
	br = cG
	bs = O
	P = am
	B = an
h:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	bt = br
	t = bs
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	bu = D
	bv = bt
K:
	ey = m.G1
	if ey == 0 {
		goto L
	}
	ao = bu
	aO = bv
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	Q = P
O:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	ap = ao
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	cK = ap
	cL = Q
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	aS = cK
	aT = aO
	aq = cL
	ar = B
U:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	bw = t
W:
	eK = m.G1
	if eK == 0 {
		S = aS
		T = aT
		at = bw
		U = aq
		u = ar
		goto c
	}
	aU = aS
	cN = aT
	bx = bw
	as = aq
	by = ar
X:
	eL = m.G1
	if eL == 0 {
		goto Y
	}
	cP = aU
	cQ = cN
	cR = bx
Z:
	S = cP
	T = cQ
	at = cR
	U = as
	u = by
c:
	eM = m.G1
	if eM == 0 {
		goto aa
	}
	bC = S
	a0 = T
	s = at
ab:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
ad:
	eU = m.G1
	if eU == 0 {
		goto ae
	}
	bD = bC
	bE = a0
	y = U
af:
	eV = m.G1
	if eV == 0 {
		goto ag
	}
	av = bD
	a1 = bE
ah:
	eW = m.G1
	if a1 != 0 {
		goto ai
	}
	c7 = 1
aj:
	if c7 != 0 {
		goto ak
	}
	da = av
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	a2 = da
	a3 = a1
	ax = u
an:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
	bI = y
ap:
	e5 = m.G1
	if e5 == 0 {
		X = a2
		Y = a3
		E = bI
		F = ax
		goto d
	}
	a4 = a2
	bJ = a3
	dc = bI
	bK = ax
aq:
	e6 = m.G1
	if e6 == 0 {
		goto ar
	}
	de = a4
	df = bJ
	dg = dc
as:
	X = de
	Y = df
	E = dg
	F = bK
d:
	e7 = m.G1
	if e7 == 0 {
		goto at
	}
	ay = g
	a7 = X
	az = Y
au:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
aw:
	ff = m.G1
	if ff == 0 {
		dy = ay
		dz = a7
		dA = az
		dB = s
		dC = E
		dD = F
		goto ax
	}
	G = ay
	dk = a7
	dl = az
	v = s
	a8 = E
	H = F
ay:
	fg = m.G1
	if fg == 0 {
		goto az
	}
	bP = dk
	bQ = dl
aA:
	fh = m.G1
	if fh == 0 {
		goto aB
	}
	aA = bP
	a9 = bQ
aC:
	fi = m.G1
	if fi == 0 {
		goto aD
	}
	Z = a8
aE:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 8) != 0 {
		goto aF
	}
	aB = aA
aG:
	fm = m.G1
	if fm == 0 {
		goto aH
	}
	dp = aB
	dq = Z
aI:
	fo = m.G1
	if fo == 0 {
		goto aJ
	}
	bb = dp
	bc = a9
	aC = dq
	aD = H
aK:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 9) != 0 {
		goto aL
	}
	bT = v
aM:
	fs = m.G1
	if fs == 0 {
		ab = bb
		ac = bc
		ad = bT
		ae = aC
		af = aD
		goto e
	}
	bd = bb
	ds = bc
	be = bT
	aE = aC
	bU = aD
aN:
	ft = m.G1
	if ft == 0 {
		goto aO
	}
	dt = bd
	du = ds
aP:
	ab = dt
	ac = du
	ad = be
	ae = aE
	af = bU
e:
	fu = m.G1
	if fu == 0 {
		goto aQ
	}
	bg = G
	bZ = ab
	bh = ac
aR:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(f == 10) != 0 {
		goto aS
	}
aT:
	dy = bg
	dz = bZ
	dA = bh
	dB = ad
	dC = ae
	dD = af
ax:
	fC = m.G1
	if fC == 0 {
		goto aU
	}
	b0 = dy
	b1 = dz
	b2 = dA
	b3 = dB
	b4 = dC
	b5 = dD
aV:
	fF = m.G1
	if fF == 0 {
		goto aW
	}
	bi = d
aX:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 11) != 0 {
		goto aY
	}
aZ:
	fJ = m.G1
	if fJ == 0 {
		goto a0
	}
	dE = bi
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = b4
	cb = b5
a1:
	fK = m.G1
	if fK == 0 {
		goto a2
	}
	bj = dE
a3:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
a5:
	fO = m.G1
	if fO == 0 {
		goto a6
	}
	dF = bj
	cc = b6
	cd = b7
	ce = b8
	cf = b9
	cg = ca
	ch = cb
a7:
	fP = m.G1
	if fP == 0 {
		goto a8
	}
	bk = dF
a9:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 13) != 0 {
		goto ba
	}
bb:
	fT = m.G1
	if fT == 0 {
		goto bc
	}
	dG = bk
	dH = cc
	dI = b
	dJ = cd
	dK = ce
	dL = cf
	dM = cg
	dN = ch
	dO = e
bd:
	fU = m.G1
	if fU == 0 {
		goto be
	}
	ci = dG
bf:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 14) != 0 {
		goto bg
	}
bh:
	fY = m.G1
	if fY == 0 {
		goto bi
	}
	m.StepsLeft = c
	return
i:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 36
	dT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(w)))
	dV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = dU
	g = d2
	b = dV
	cj = dX
	ck = dW
	aF = dY
	I = dZ
	A = d0
	cl = d1
	goto j
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = r
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 36
	m.StepsLeft = c
	return
k:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	f = d9
	goto l
m:
	eb = m.G0
	cm = eb - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = cn
	aG = base.B2i32(cn == 0)
	e = cm
	goto n
o:
	if aG != 0 {
		D = J
		br = aG
		bs = aF
		P = I
		B = A
		goto h
	}
	ed = base.B2i32(d == J)
	if d == J {
		D = J
		br = ed
		bs = aF
		P = I
		B = A
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cp = co + 3
	bl = cp
	x = co
	bm = base.B2i32(4096 <= uint32(cp))
	goto p
q:
	if bm != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ag = cq
		aH = base.B2i32(cq == 0)
		goto r
	}
	N = bl
	al = x
	O = x
	am = I
	an = A
	goto b
s:
	if aH != 0 {
		cu = ag
		cv = I
		goto x
	}
	K = b + 56
	goto t
u:
	cs = 1
	m.StepsLeft = c - 1
	eh = Fn12575(m, K, cs, x, ag)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == cs {
		h = d
		i = g
		j = b
		k = ag
		l = x
		n = aH
		o = K
		p = A
		q = e
		r = 0
		goto a
	}
	ah = eh
	goto v
w:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ct = base.B2i32(uint32(ah) < uint32(bn))
	if uint32(ah) < uint32(bn) {
		aM = ah
		cy = ct
		bp = bn
		ak = K
		bq = A
		goto C
	}
	N = 3
	al = ct
	O = 0
	am = K
	an = A
	goto b
y:
	aI = 0
	cw = 3
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	el = base.B2i32(aJ == aI)
	if aJ == aI {
		N = cw
		al = x
		O = aI
		am = aJ
		an = el
		goto b
	}
	aK = cw
	aL = aI
	ai = aJ
	aj = b + 56
	goto z
A:
	m.StepsLeft = c - 1
	en = Fn9457(m, ai, aj, x)
	a = m.M
	c = m.StepsLeft
	cx = 1
	eo = m.G1
	if eo == cx {
		h = d
		i = g
		j = b
		k = aK
		l = x
		n = aL
		o = ai
		p = aj
		q = e
		r = cx
		goto a
	}
	bo = en
	goto B
D:
	L = bp - aM
	if L != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aN = L + 3
	cz = base.B2i32(4096 <= uint32(aN))
	if 4096 <= uint32(aN) {
		b0 = g
		b1 = aN
		b2 = cz
		b3 = L
		b4 = ak
		b5 = bq
		goto aV
	}
	cA = aN
	cB = cz
	cC = L
	goto E
bj:
	base.MemoryCopy(m, ak, aM+ak, L)
	goto bk
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	cD = b + O
	es = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(cD)+58)) = uint8(es)
	cE = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(cD)+56)) = uint16(cE)
	et = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cF = et
	cG = cE
	goto G
H:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bt = base.B2i32(D == 0)
	t = ev
	goto I
J:
	if bt == 0 {
		goto bl
	}
bm:
	cH = t + 24
	bu = cH
	bv = base.B2i32(4096 <= uint32(cH))
	goto K
bl:
	ex = base.B2i32(d == D)
	if d == D {
		G = g
		dk = D
		dl = ex
		v = t
		a8 = P
		H = B
		goto ay
	}
	goto bm
L:
	if bv != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ao = cI
		aO = base.B2i32(cI == 0)
		goto M
	}
	S = bu
	T = t
	at = t
	U = P
	u = B
	goto c
N:
	if aO != 0 {
		cK = ao
		cL = P
		goto S
	}
	Q = b + 56
	goto O
P:
	cJ = 1
	m.StepsLeft = c - 1
	eB = Fn12575(m, Q, cJ, t, ao)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == cJ {
		h = d
		i = g
		j = b
		k = ao
		l = aO
		n = t
		o = Q
		p = B
		q = e
		r = 2
		goto a
	}
	ap = eB
	goto Q
R:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = base.B2i32(uint32(ap) < uint32(aP))
	if uint32(ap) < uint32(aP) {
		aU = ap
		cN = eE
		bx = aP
		as = Q
		by = B
		goto X
	}
	S = 24
	T = 0
	at = aP
	U = Q
	u = B
	goto c
T:
	aQ = 0
	cM = 24
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eG = base.B2i32(aR == aQ)
	if aR == aQ {
		S = cM
		T = aQ
		at = t
		U = aR
		u = eG
		goto c
	}
	aS = cM
	aT = aQ
	aq = aR
	ar = b + 56
	goto U
V:
	m.StepsLeft = c - 1
	eI = Fn9457(m, aq, ar, t)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		h = d
		i = g
		j = b
		k = aS
		l = aT
		n = t
		o = aq
		p = ar
		q = e
		r = 3
		goto a
	}
	bw = eI
	goto W
Y:
	R = bx - aU
	if R != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aV = R + 24
	cO = base.B2i32(4096 <= uint32(aV))
	if 4096 <= uint32(aV) {
		dE = d
		b6 = g
		b7 = aV
		b8 = R
		b9 = cO
		ca = as
		cb = by
		goto a1
	}
	cP = aV
	cQ = R
	cR = cO
	goto Z
bn:
	base.MemoryCopy(m, as, aU+as, R)
	goto bo
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	cS = b + 56
	aW = cS + T
	f8 = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(aW))) = ga
	if d&3 == 0 {
		V = d
		goto f
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eN == 0 {
		goto bp
	}
	aX = d + 1
	if aX&3 == 0 {
		V = aX
		goto f
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if eO == 0 {
		au = aX
		goto g
	}
	aY = d + 2
	if aY&3 == 0 {
		V = aY
		goto f
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if eP == 0 {
		au = aY
		goto g
	}
	cT = 3
	aZ = d + cT
	if aZ&cT == 0 {
		V = aZ
		goto f
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eQ == 0 {
		au = aZ
		goto g
	}
	bz = d + 4
	if bz&3 != 0 {
		au = bz
		goto g
	}
	V = bz
f:
	cU = V - 5
	cV = V - 4
bq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cW = 4
	cX = cU + cW
	bA = cV + cW
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	cZ = -2139062144
	if (16843008-cY|cY)&cZ == cZ {
		cU = cX
		cV = bA
		goto bq
	}
	c0 = cX
	bB = bA
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c1 = 1
	c2 = c0 + c1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eR != 0 {
		c0 = c2
		bB = bB + c1
		goto br
	}
	au = c2
g:
	c3 = au - d
bs:
	bC = aW
	a0 = c3
	s = cS
	goto ab
bp:
	c3 = 0
	goto bs
ac:
	m.StepsLeft = c - 1
	Fn991(m, b, d, a0)
	a = m.M
	c = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		h = d
		i = g
		j = b
		k = bC
		l = a0
		n = s
		o = U
		p = u
		q = e
		r = 4
		goto a
	}
	goto ad
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c5 = c4 + 17
	bD = c5
	bE = base.B2i32(4096 <= uint32(c5))
	y = c4
	goto af
ag:
	if bE != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		av = c6
		a1 = base.B2i32(c6 == 0)
		goto ah
	}
	X = bD
	Y = y
	E = y
	F = u
	goto d
ai:
	c7 = eW
	goto aj
ak:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 5) != 0 {
		goto bt
	}
	aw = av
bu:
	e0 = m.G1
	if e0 == 0 {
		goto bv
	}
	da = aw
	goto al
bt:
	c8 = 1
	m.StepsLeft = c - 1
	eY = Fn12575(m, s, c8, y, av)
	a = m.M
	c = m.StepsLeft
	eZ = m.G1
	if eZ == c8 {
		h = d
		i = g
		j = b
		k = av
		l = a1
		n = s
		o = y
		p = u
		q = e
		r = 5
		goto a
	}
	aw = eY
	goto bu
bv:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c9 = base.B2i32(uint32(aw) < uint32(bF))
	if uint32(aw) < uint32(bF) {
		a4 = aw
		bJ = bF
		dc = c9
		bK = u
		goto aq
	}
	X = 17
	Y = 0
	E = c9
	F = u
	goto d
am:
	bG = 0
	db = 17
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH == bG {
		X = db
		Y = bG
		E = y
		F = bH
		goto d
	}
	a2 = db
	a3 = bG
	ax = bH
	goto an
ao:
	m.StepsLeft = c - 1
	e3 = Fn9457(m, ax, s, y)
	a = m.M
	c = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		h = d
		i = g
		j = b
		k = a2
		l = a3
		n = s
		o = y
		p = ax
		q = e
		r = 6
		goto a
	}
	bI = e3
	goto ap
ar:
	W = bJ - a4
	if W != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	a5 = W + 17
	dd = base.B2i32(4096 <= uint32(a5))
	if 4096 <= uint32(a5) {
		dF = d
		cc = g
		cd = a5
		ce = W
		cf = s
		cg = dd
		ch = bK
		goto a7
	}
	de = a5
	df = W
	dg = dd
	goto as
bw:
	base.MemoryCopy(m, s, a4+s, W)
	goto bx
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bL = Y + s
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(e8)
	gb = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(bL))) = gc
	e9 = 34
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(e9)
	dh = e + 15
	if g != 0 {
		goto by
	}
	a6 = dh
bz:
	fb = 120
	*(*uint8)(unsafe.Add(a, uint32(a6-1))) = uint8(fb)
	bO = a6 - 3
	fc = 12322
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(fc)
	ay = bO
	a7 = a6
	az = e - bO + 16
	goto au
by:
	bM = g
	di = dh
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = di - 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bM&15)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(fa)
	dj = int32(uint32(bM) >> 4)
	if dj != 0 {
		bM = dj
		di = bN
		goto bA
	}
	a6 = bN
	goto bz
av:
	m.StepsLeft = c - 1
	Fn991(m, b, ay, az)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		h = d
		i = ay
		j = b
		k = a7
		l = az
		n = s
		o = E
		p = F
		q = e
		r = 7
		goto a
	}
	goto aw
az:
	dm = v + 2
	bP = dm
	bQ = base.B2i32(4096 <= uint32(dm))
	goto aA
aB:
	if bQ != 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aA = dn
		a9 = base.B2i32(dn == 0)
		goto aC
	}
	ab = bP
	ac = v
	ad = v
	ae = a8
	af = H
	goto e
aD:
	if a9 != 0 {
		dp = aA
		dq = a8
		goto aI
	}
	Z = b + 56
	goto aE
aF:
	do = 1
	m.StepsLeft = c - 1
	fk = Fn12575(m, Z, do, v, aA)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == do {
		h = d
		i = G
		j = b
		k = aA
		l = a9
		n = v
		o = Z
		p = H
		q = e
		r = 8
		goto a
	}
	aB = fk
	goto aG
aH:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fn = base.B2i32(uint32(aB) < uint32(ba))
	if uint32(aB) < uint32(ba) {
		bd = aB
		ds = fn
		be = ba
		aE = Z
		bU = H
		goto aN
	}
	ab = 2
	ac = 0
	ad = ba
	ae = Z
	af = H
	goto e
aJ:
	bR = 0
	dr = 2
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bS == bR {
		ab = dr
		ac = bR
		ad = v
		ae = bS
		af = H
		goto e
	}
	bb = dr
	bc = bR
	aC = bS
	aD = b + 56
	goto aK
aL:
	m.StepsLeft = c - 1
	fq = Fn9457(m, aC, aD, v)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		h = d
		i = G
		j = b
		k = bb
		l = bc
		n = v
		o = aC
		p = aD
		q = e
		r = 9
		goto a
	}
	bT = fq
	goto aM
aO:
	aa = be - bd
	if aa != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bV = aa + 2
	if 4096 <= uint32(bV) {
		dG = d
		dH = G
		dI = b
		dJ = bV
		dK = aa
		dL = be
		dM = aE
		dN = bU
		dO = e
		goto bd
	}
	dt = bV
	du = aa
	goto aP
bB:
	base.MemoryCopy(m, aE, bd+aE, aa)
	goto bC
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	fv = 8236
	*(*uint16)(unsafe.Add(a, uint32(b+ac)+56)) = uint16(fv)
	fw = 34
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(fw)
	dv = e + 15
	if G != 0 {
		goto bD
	}
	bf = dv
bE:
	fy = 120
	*(*uint8)(unsafe.Add(a, uint32(bf-1))) = uint8(fy)
	bY = bf - 3
	fz = 12322
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(fz)
	bg = bY
	bZ = bf
	bh = e - bY + 16
	goto aR
bD:
	bW = G
	dw = dv
bF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = dw - 1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bW&15)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(fx)
	dx = int32(uint32(bW) >> 4)
	if dx != 0 {
		bW = dx
		dw = bX
		goto bF
	}
	bf = bX
	goto bE
aS:
	m.StepsLeft = c - 1
	Fn991(m, b, bg, bh)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = d
		i = bg
		j = b
		k = bZ
		l = bh
		n = ad
		o = ae
		p = af
		q = e
		r = 10
		goto a
	}
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	fE = fD | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(fE)
	m.G0 = e + 16
	m.StepsLeft = c
	return
aW:
	fG = *(*int32)(unsafe.Add(a, _consts[26]))
	bi = fG
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn4979(m, bi, 25218696, 0)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = bi
		i = b0
		j = b
		k = b1
		l = b2
		n = b3
		o = b4
		p = b5
		q = e
		r = 11
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	fL = *(*int32)(unsafe.Add(a, _consts[26]))
	bj = fL
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn4979(m, bj, 25218696, 0)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		h = bj
		i = b6
		j = b
		k = b7
		l = b8
		n = b9
		o = ca
		p = cb
		q = e
		r = 12
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	fQ = *(*int32)(unsafe.Add(a, _consts[26]))
	bk = fQ
	goto a9
ba:
	m.StepsLeft = c - 1
	Fn4979(m, bk, 25218696, 0)
	a = m.M
	c = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		h = bk
		i = cc
		j = b
		k = cd
		l = ce
		n = cf
		o = cg
		p = ch
		q = e
		r = 13
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	fV = *(*int32)(unsafe.Add(a, _consts[26]))
	ci = fV
	goto bf
bg:
	m.StepsLeft = c - 1
	Fn4979(m, ci, 25218696, 0)
	a = m.M
	c = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = ci
		i = dH
		j = dI
		k = dJ
		l = dK
		n = dL
		o = dM
		p = dN
		q = dO
		r = 14
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ek, el, em, en, eo, E, ep, eq, er, es, et, eu, ev, c, d int32
	var f, g, cp, cq, cr, ew, ex, ey, ez, eA, eB, eC, j, eD, eE, cs int32
	var aq, w, y, eF, eG, ct, eH, cu, v, cv, B, eI, eJ, cw, cx, ar int32
	var eK, cy, eL, eM, as, eN, cz, O, cA, P, at, au, eO, cB, bg, eP int32
	var eQ, eR, eS, eT, Q, eU, eV, eW, eX, eY, av, aw, R, cC, bh, eZ int32
	var e0, e1, e2, e3, e4, e5, ax, e6, e7, bi, S, e8, cD, e9, fa, ay int32
	var fb, fc, fd, T, az, fe, cE, ff, fg, cF, fh, bj, fi, bk, fj, fk int32
	var cG, fl, fm, fn, bl, bm, bn, bo, fo, fp, fq, fr, fs, ft, U, fu int32
	var fv, fw, fx, fy, e, H, z, fz, aA, fA, fB, fC, fD, fE, bp, fF int32
	var fG, fH, bq, V, cH, fI, fJ, fK, fL, fM, fN, fO, cI, fP, fQ, cJ int32
	var cK, cL, cM, br, W, cN, cO, fR, fS, cP, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, bs, f1, f2, f3, cQ, cR, f4, aB, f5, cS, bt, cT, f6, bu int32
	var cU, f7, cV, bv, cW, f8, bw, cX, f9, cY, bx, aC, ga, cZ, by, gb int32
	var aD, X, c0, gc, bz, c1, gd, c2, c3, ge, bA, c4, gf, c5, bB, gg int32
	var c6, c7, gh, gi, bC, aE, bD, bE, gj, c8, c9, bF, bG, bH, aF, da int32
	var gk, db, gl, gm, Y, Z, dc, gn, bI, dd, gp, de, df, dg, gq, bJ int32
	var dh, gr, di, bK, I, bL, gs, gt, bM, gu, gv, aG, gw, gx, gy, k int32
	var gz, dj, gA, gB, A, bN, aa, gC, bO, bP, gD, dk, dl, bQ, bR, bS int32
	var aH, dm, gE, dn, gF, gG, ab, ac, do, gH, bT, dp, gI, dq, dr, ds int32
	var gJ, bU, dt, gK, du, bV, J, bW, gL, gM, ad, bX, aI, gN, gO, aJ int32
	var gP, gQ, gR, l, gS, dv, gT, gU, aK, dw, dx, gV, aL, gW, ae, aM int32
	var aN, gX, aO, gY, bY, af, gZ, bZ, dy, g0, g1, b0, dz, g2, g3, b1 int32
	var dA, g4, g5, dB, aP, g6, b2, b3, aQ, g7, b4, g8, g9, ha, hb, hc int32
	var ag, hd, he, hf, hg, hh, aR, aS, ah, dC, b5, hi, hj, hk, hl, hm int32
	var hn, ho, aT, hp, hq, b6, ai, hr, dD, hs, ht, aU, hu, hv, hw, aj int32
	var aV, hx, dE, hy, hz, dF, hA, b7, hB, b8, hC, hD, dG, hE, hF, hG int32
	var b9, ca, cb, cc, hH, hI, hJ, hK, hL, hM, ak, hN, hO, hP, hQ, hR int32
	var aW, dH, cd, hS, hT, aX, hU, hV, hW, n, hX, dI, hY, hZ, aY, dJ int32
	var ce, h0, h1, aZ, h2, h3, h4, o, h5, dK, h6, h7, a0, dL, a1, h8 int32
	var h9, a2, ia, ib, ic, i, id, dM, ie, ig, a3, dN, cf, ih, ii, a4 int32
	var ij, ik, il, p, im, dO, in, io, dP, dQ, dR, ip, dS, C, h, D int32
	var iq, ir, is, a5, it, a6, iu, dT, a7, iv, cg, K, dU, dV, dW, dX int32
	var ch, dY, dZ, d0, ci, d1, d2, iw, al, d3, ix, a8, a9, am, iy, d4 int32
	var iz, iA, iB, iC, iD, ba, iE, iF, iG, iH, bb, cj, ck, d5, iI, iJ int32
	var iK, iL, iM, iN, iO, d6, iP, iQ, cl, iR, d7, iS, iT, d8, iU, iV int32
	var iW, iX, iY, iZ, i0, bc, i1, i2, i3, d9, i4, cm, i5, i6, i7, bd int32
	var be, bf, i8, i9, ja, cn, jb, jc, ea, eb, an, ao, L, ap, jd, je int32
	var co, jf, jg, jh, x, ji, ec, jj, jk, F, jl, q, r, s, t, u int32
	var jm, jn, jo, jp, jq, jr, G, js, jt, ju int32
	var ed, jv, jw, ee, jx, jy, ef, jz, jA, eg, jB, jC, eh, jD, jE, ei int64
	var jF, jG, ej, jH, jI int64
	_, _ = fl, hE
	N = 0
	ek = m.G1
	if ek == 2 {
		goto I
	}
	c = l0
	d = l1
	f = l2
	g = l3
	cp = N
	cq = N
	cr = N
J:
	ew = m.G1
	if ew == 2 {
		goto K
	}
	j = N
L:
	eD = m.G1
	if eD == 0 {
		goto M
	}
	aq = cp
	w = cq
	y = cr
N:
	eF = m.G1
	if eF == 0 {
		goto O
	}
	v = aq
	cv = N
	B = w
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	cx = cv
	ar = B
R:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	as = ar
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	P = d
	at = v
	au = as
V:
	eO = m.G1
	cB = 0
	if base.B2i32(eO == cB)|base.B2i32(j == cB) != 0 {
		goto W
	}
X:
	fy = m.G1
	if fy == 0 {
		an = P
		ao = f
		L = at
		ap = au
		goto d
	}
	e = P
	H = at
	z = au
e:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(j == 1) != 0 {
		goto Y
	}
	aB = H
Z:
	f5 = m.G1
	if f5 == 0 {
		goto aa
	}
	aC = aB
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	bL = aC
ad:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(j == 2) != 0 {
		goto ae
	}
af:
	bM = bL
q:
	gu = m.G1
	if gu == 0 {
		goto ag
	}
	aG = bM
ah:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(j == 3) != 0 {
		goto ai
	}
	k = aG
aj:
	gz = m.G1
	if gz == 0 {
		goto ak
	}
	A = e
	bN = k
	aa = z
r:
	gC = m.G1
	if gC == 0 {
		goto al
	}
	bW = bN
am:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(j == 4) != 0 {
		goto an
	}
ao:
	ad = A
	bX = bW
	aI = aa
s:
	gN = m.G1
	if gN == 0 {
		goto ap
	}
	aJ = bX
aq:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(j == 5) != 0 {
		goto ar
	}
	l = aJ
as:
	gS = m.G1
	if gS == 0 {
		goto at
	}
	aK = ad
	dw = l
	dx = aI
au:
	gV = m.G1
	if gV == 0 {
		goto av
	}
	ae = aK
	aM = dw
	aN = dx
aw:
	gX = m.G1
	if gX == 0 {
		goto ax
	}
	aQ = ae
ay:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(j == 6) != 0 {
		goto az
	}
aA:
	hR = m.G1
	if hR == 0 {
		an = aQ
		ao = f
		L = aM
		ap = aN
		goto d
	}
	aW = aQ
	dH = aM
	cd = aN
aB:
	hS = m.G1
	if hS == 0 {
		goto aC
	}
	aX = dH
aD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(j == 7) != 0 {
		goto aE
	}
	n = aX
aF:
	hX = m.G1
	if hX == 0 {
		goto aG
	}
	aY = aW
	dJ = n
	ce = cd
aH:
	h0 = m.G1
	if h0 == 0 {
		goto aI
	}
	aZ = dJ
aJ:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(j == 8) != 0 {
		goto aK
	}
	o = aZ
aL:
	h5 = m.G1
	if h5 == 0 {
		goto aM
	}
	a0 = aY
	dL = o
	a1 = ce
aN:
	h8 = m.G1
	if h8 == 0 {
		goto aO
	}
	a2 = dL
aP:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(j == 9) != 0 {
		goto aQ
	}
	i = a2
aR:
	id = m.G1
	if id == 0 {
		goto aS
	}
	a3 = a0
	dN = i
	cf = a1
aT:
	ih = m.G1
	if ih == 0 {
		goto aU
	}
	a4 = dN
aV:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(j == 10) != 0 {
		goto aW
	}
	p = a4
aX:
	im = m.G1
	if im == 0 {
		goto aY
	}
	dP = a3
	dQ = p
	dR = cf
aZ:
	ip = m.G1
	if ip != 0 {
		goto a0
	}
	dS = 25239702
a1:
	C = dP
	h = dS
	D = dR
b:
	iq = m.G1
	if iq == 0 {
		goto a2
	}
	a8 = C
	a9 = f
	am = D
a3:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(j == 11) != 0 {
		goto a4
	}
	cm = h
a5:
	i5 = m.G1
	if i5 == 0 {
		goto a6
	}
	bd = a8
	be = a9
	bf = cm
a7:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(j == 12) != 0 {
		goto a8
	}
	cn = bd
a9:
	jb = m.G1
	if jb == 0 {
		goto ba
	}
	eb = cn
bb:
	an = eb
	ao = be
	L = bf
	ap = am
d:
	jd = m.G1
	if jd == 0 {
		goto bc
	}
	co = an
bd:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(j == 13) != 0 {
		goto be
	}
	x = L
bf:
	ji = m.G1
	if ji == 0 {
		goto bg
	}
bh:
	F = x
c:
	jl = m.G1
	if jl == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 28
	eo = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	eq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	er = *(*int32)(unsafe.Add(a, uint32(E)+8))
	es = *(*int32)(unsafe.Add(a, uint32(E)+12))
	et = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+24))
	c = ep
	d = eq
	f = er
	g = es
	cp = et
	cq = eu
	cr = ev
	goto J
a:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = u
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = y
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 28
	m.StepsLeft = b
	return 0
K:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	j = eC
	goto L
M:
	eE = m.G0
	cs = eE - 48
	m.G0 = cs
	aq = 25253026
	w = d - 288
	y = cs
	goto N
O:
	switch w {
	case 0:
		C = d
		h = aq
		D = w
		goto b
	case 1:
		dP = d
		dQ = aq
		dR = w
		goto aZ
	case 2:
		goto bj
	case 3:
		goto bk
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	case 18:
		goto bo
	default:
	}
	eG = base.B2i32(d == 0)
	if d == 0 {
		an = d
		ao = f
		L = eG
		ap = w
		goto d
	}
bl:
	ct = d & 14
	eH = base.B2i32(174 < uint32(d))
	if 174 < uint32(d) {
		goto bp
	}
	cu = -1
bq:
	v = ct
	cv = eH
	B = cu
	goto P
bo:
	C = d
	h = 25302453
	D = w
	goto b
bm:
	C = d
	h = 25302539
	D = w
	goto b
bn:
	C = d
	h = 25302628
	D = w
	goto b
bk:
	C = d
	h = 25262471
	D = w
	goto b
bj:
	C = d
	h = 25256179
	D = w
	goto b
bp:
	cu = int32(uint32(ct) >> 1)
	goto bq
Q:
	switch B {
	case 0:
	case 1:
		aY = d
		dJ = v
		ce = B
		goto aH
	default:
		ae = d
		aM = v
		aN = B
		goto aw
	case 3:
		aW = d
		dH = v
		cd = B
		goto aB
	case 5:
		aK = d
		dw = v
		dx = B
		goto au
	case 6:
		a3 = d
		dN = v
		cf = B
		goto aT
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cw = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	cx = base.B2i32(uint32(cw) < 2)
	ar = cw
	goto R
S:
	if cx != 0 {
		A = d
		bN = v
		aa = ar
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eL = base.B2i32(cy == 0)
	if cy == 0 {
		A = d
		bN = v
		aa = eL
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+216))
	as = base.B2i32(eM <= 0)
	goto T
U:
	if as != 0 {
		e = d
		H = v
		z = as
		goto e
	}
	cz = base.B2i32(uint32(d) < 3904)
	if uint32(d) < 3904 {
		e = d
		H = v
		z = cz
		goto e
	}
	if v != 0 {
		e = d
		H = v
		z = cz
		goto e
	}
	O = int32(uint32(d)>>4) - 243
	cA = base.B2i32(9 < uint32(O))
	if 9 < uint32(O) {
		e = d
		H = O
		z = cA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = O
	P = y + 16
	at = O
	au = cA
	goto V
W:
	bg = 0
	eP = m.G1
	if eP == 2 {
		goto br
	}
	av = c
	aw = 25293996
	R = P
	cC = bg
	bh = bg
bs:
	eZ = m.G1
	if eZ == 2 {
		goto bt
	}
	ax = bg
bu:
	e6 = m.G1
	if e6 == 0 {
		goto bv
	}
	S = cC
bw:
	e8 = m.G1
	cD = 0
	if base.B2i32(e8 == cD)|base.B2i32(ax == cD) != 0 {
		goto bx
	}
	ay = aw
by:
	fb = m.G1
	if fb == 0 {
		goto bz
	}
	T = R
	az = bh
bA:
	fe = m.G1
	if T != 0 {
		goto bB
	}
	cE = 1
bC:
	if cE != 0 {
		goto bD
	}
	bk = T
bE:
	fj = m.G1
	if fj == 0 {
		goto bF
	}
bG:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(ax == 2) != 0 {
		goto bH
	}
bI:
	fn = m.G1
	if fn == 0 {
		goto bJ
	}
t:
	fx = m.G1
	if fx == 1 {
		q = P
		r = f
		s = at
		t = au
		u = 0
		goto a
	}
	goto X
br:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	av = eU
	aw = eY
	R = eV
	cC = eW
	bh = eX
	goto bs
h:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bo
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bn
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	goto t
bt:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	ax = e5
	goto bu
bv:
	e7 = m.G0
	bi = e7 - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = R
	S = bi
	goto bw
bx:
	m.StepsLeft = b - 1
	e9 = Fn9304(m, aw, R)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bl = aw
		bm = R
		bn = bh
		bo = 0
		goto h
	}
	ay = e9
	goto by
bz:
	m.StepsLeft = b - 1
	fc = Fn1287(m, av)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, _consts[35]))
	T = fd
	az = fc
	goto bA
bB:
	cE = fe
	goto bC
bD:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ax == 1) != 0 {
		goto bK
	}
	bj = T
bL:
	fi = m.G1
	if fi == 0 {
		goto bM
	}
bN:
	bk = bj
	goto bE
bK:
	m.StepsLeft = b - 1
	fg = Fn9884(m, 25212951, 13)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fh = m.G1
	if fh == cF {
		bl = ay
		bm = T
		bn = az
		bo = cF
		goto h
	}
	bj = fg
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[35])) = bj
	goto bN
bF:
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	goto bG
bH:
	cG = 1
	m.StepsLeft = b - 1
	fl = Fn10772(m, az, bk, cG, S)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cG {
		bl = ay
		bm = bk
		bn = az
		bo = 2
		goto h
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1238(m, av)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + 16
	goto t
Y:
	aA = 0
	fA = m.G1
	if fA == 2 {
		goto bO
	}
	bq = c
	V = e
	cH = aA
bP:
	fI = m.G1
	if fI == 2 {
		goto bQ
	}
	cI = aA
bR:
	fP = m.G1
	if fP == 0 {
		goto bS
	}
	br = V
	W = cH
	cN = aA
	cO = aA
bT:
	fR = m.G1
	if fR == 0 {
		goto bU
	}
bV:
	fS = m.G1
	cP = 0
	if base.B2i32(fS == cP)|base.B2i32(cI == cP) != 0 {
		goto bW
	}
u:
	fU = m.G1
	if fU == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cR = 1
	f4 = m.G1
	if f4 == cR {
		q = e
		r = f
		s = H
		t = z
		u = cR
		goto a
	}
	aB = cQ
	goto Z
bO:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bp)))
	fG = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	bq = fF
	V = fG
	cH = fH
	goto bP
bY:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bq
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = W
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	cQ = 0
	goto v
bQ:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cI = fO
	goto bR
bS:
	fQ = m.G0
	cJ = fQ - 16
	m.G0 = cJ
	cK = 0
	cL = int32(uint32(V)>>4) - 243
	cM = base.B2i32(V&14 == cK) & base.B2i32(3903 < uint32(V)) & base.B2i32(uint32(cL) < 10)
	br = cM
	W = cJ
	cN = base.B2i32(cM == cK)
	cO = cL
	goto bT
bU:
	if cN != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn1339(m, bq, 25216384, W)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bY
	}
	goto u
bX:
	m.G0 = W + 16
	cQ = br
	goto v
aa:
	if aB != 0 {
		an = e
		ao = f
		L = aB
		ap = z
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(cS)))
	if uint32(bt) < 2 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cT <= 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = f6
	cU = cT
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if e == f7 {
		goto b0
	}
	cV = cU - 1
	if cV != 0 {
		bu = bu + 4
		cU = cV
		goto bZ
	}
w:
	bv = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if uint32(bv) < 2 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cW <= 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = f8
	cX = cW
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if e == f9 {
		goto b2
	}
	cY = cX - 1
	if cY != 0 {
		bw = bw + 4
		cX = cY
		goto b1
	}
x:
	bx = 0
y:
	aC = bx
	goto ab
b0:
	bx = 1
	goto y
b2:
	bx = 1
	goto y
ac:
	if aC != 0 {
		bM = aC
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+128)))
	by = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	if 2 <= uint32(by) {
		goto b3
	}
	c6 = by
b4:
	c7 = 0
	if c6 != 1 {
		bC = c7
		goto i
	}
	if uint32(e) < 3904 {
		goto z
	}
	if e&14 != 0 {
		goto z
	}
	if 4294967285 < uint32(int32(uint32(e)>>4)-253) {
		bC = c7
		goto i
	}
z:
	gh = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	gi = Fn6695(m, e, gh)
	a = m.M
	b = m.StepsLeft
	aE = gi
A:
	if aE != 0 {
		bM = aE
		goto q
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gj = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if c9 == bD {
		goto b5
	}
	bF = c8
	bG = gj
	bH = c9
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if 2 <= uint32(aF) {
		goto b7
	}
	if aF != 1 {
		Y = bF
		Z = bH
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	gm = Fn7903(m, c, e, gl)
	a = m.M
	b = m.StepsLeft
	I = gm
k:
	if I != 0 {
		ad = e
		bX = I
		aI = z
		goto s
	}
	bL = I
	goto ad
i:
	aE = bC
	goto A
b8:
	bC = 1
	goto i
b3:
	gb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aD = by
	X = gb
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) < 2 {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if c0 <= 0 {
		goto B
	}
	gc = *(*int32)(unsafe.Add(a, uint32(X)))
	bz = gc
	c1 = c0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if e == gd {
		goto cb
	}
	c2 = c1 - 1
	if c2 != 0 {
		bz = bz + 4
		c1 = c2
		goto ca
	}
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if 0 < c3 {
		goto cc
	}
cd:
	bB = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	gg = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if 1 < uint32(bB) {
		aD = bB
		X = gg
		goto b9
	}
	c6 = bB
	goto b4
cb:
	aE = 1
	goto A
cc:
	ge = *(*int32)(unsafe.Add(a, uint32(aD)))
	bA = 0
	c4 = c3
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bA+ge)))
	if gf == e {
		goto b8
	}
	c5 = c4 - 1
	if c5 != 0 {
		bA = bA + 4
		c4 = c5
		goto ce
	}
	goto cd
j:
	if uint32(Y) < 2 {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dc <= 0 {
		goto C
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = gn
	dd = dc
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if e == gp {
		goto cg
	}
	de = dd - 1
	if de != 0 {
		bI = bI + 4
		dd = de
		goto cf
	}
C:
	df = 0
	if uint32(Z) < 2 {
		bK = df
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if dg <= 0 {
		bK = df
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	bJ = 0
	dh = dg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bJ+gq)))
	if gr == e {
		goto ci
	}
	di = dh - 1
	if di != 0 {
		bJ = bJ + 4
		dh = di
		goto ch
	}
	I = 0
	goto k
b5:
	Y = c8
	Z = bD
	goto j
b7:
	da = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if bG != 0 {
		goto cj
	}
	db = 0
ck:
	if aF != 0 {
		bF = da
		bG = db
		bH = aF
		goto b6
	}
	Y = da
	Z = bD
	goto j
cj:
	gk = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	db = gk
	goto ck
cg:
	I = 1
	goto k
l:
	I = bK
	goto k
ci:
	bK = 1
	goto l
ae:
	m.StepsLeft = b - 1
	Fn1244(m, c, e)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		q = e
		r = f
		s = bL
		t = z
		u = 2
		goto a
	}
	goto af
ag:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aG = gv
	goto ah
ai:
	m.StepsLeft = b - 1
	gx = Fn7305(m, aG, 26, 32, 4)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		q = e
		r = f
		s = aG
		t = z
		u = 3
		goto a
	}
	k = gx
	goto aj
ak:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = ed
	*(*int64)(unsafe.Add(a, uint32(k+12))) = ed
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 6656
	jv = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = e
	dj = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dj + 1
	gA = *(*int32)(unsafe.Add(a, uint32(k)))
	gB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gA&32767 | gB<<15
	F = k
	goto c
al:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gD = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(bP)))
	dl = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if dl == bO {
		goto cl
	}
	bQ = dk
	bR = gD
	bS = dl
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if 2 <= uint32(aH) {
		goto cn
	}
	if aH != 1 {
		ab = bQ
		ac = bS
		goto m
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	gG = Fn7903(m, c, A, gF)
	a = m.M
	b = m.StepsLeft
	J = gG
n:
	if J != 0 {
		ad = A
		bX = J
		aI = aa
		goto s
	}
	bW = J
	goto am
m:
	if uint32(ab) < 2 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if do <= 0 {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = gH
	dp = do
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if A == gI {
		goto cp
	}
	dq = dp - 1
	if dq != 0 {
		bT = bT + 4
		dp = dq
		goto co
	}
D:
	dr = 0
	if uint32(ac) < 2 {
		bV = dr
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ds <= 0 {
		bV = dr
		goto o
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	bU = 0
	dt = ds
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bU+gJ)))
	if gK == A {
		goto cr
	}
	du = dt - 1
	if du != 0 {
		bU = bU + 4
		dt = du
		goto cq
	}
	J = 0
	goto n
cl:
	ab = dk
	ac = bO
	goto m
cn:
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if bR != 0 {
		goto cs
	}
	dn = 0
ct:
	if aH != 0 {
		bQ = dm
		bR = dn
		bS = aH
		goto cm
	}
	ab = dm
	ac = bO
	goto m
cs:
	gE = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	dn = gE
	goto ct
cp:
	J = 1
	goto n
o:
	J = bV
	goto n
cr:
	bV = 1
	goto o
an:
	m.StepsLeft = b - 1
	Fn1244(m, c, A)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		q = A
		r = f
		s = bW
		t = aa
		u = 4
		goto a
	}
	goto ao
ap:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aJ = gO
	goto aq
ar:
	m.StepsLeft = b - 1
	gQ = Fn7305(m, aJ, 25, 32, 4)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		q = ad
		r = f
		s = aJ
		t = aI
		u = 5
		goto a
	}
	l = gQ
	goto as
at:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(l+4))) = ee
	*(*int64)(unsafe.Add(a, uint32(l+12))) = ee
	*(*int32)(unsafe.Add(a, uint32(l+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = 6400
	jx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = jy
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ad
	dv = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dv + 1
	gT = *(*int32)(unsafe.Add(a, uint32(l)))
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l))) = gT&32767 | gU<<15
	F = l
	goto c
av:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+224))
	gW = base.B2i32(aL&8 == 0)
	if aL&8 == 0 {
		a0 = aK
		dL = gW
		a1 = aL
		goto aN
	}
	C = aK
	h = 25179979
	D = aL
	goto b
ax:
	aO = 0
	gY = m.G0
	bY = gY - 16
	if 174 < uint32(ae) {
		goto cu
	}
	af = ae
cv:
	if af == 0 {
		b2 = aO
		goto E
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(gZ) <= uint32(af) {
		b2 = aO
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	dy = bZ + 20
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+16))))
	if g0&1 == 0 {
		goto cw
	}
	b0 = dy
cx:
	dz = int32(uint32(af) >> 9)
	g2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(g2) <= uint32(dz) {
		aP = aO
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g3+dz<<2)))
	if b1 == 0 {
		aP = aO
		goto F
	}
	dA = b1 + 20
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+16))))
	if g4&1 == 0 {
		goto cy
	}
	dB = dA
cz:
	aP = dB + af&511<<3 + 8
F:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bY + 12
	if aP == 0 {
		goto cA
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	b2 = g6
E:
	b3 = b2
cB:
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	aQ = b3
	goto ay
cu:
	af = int32(uint32(ae) >> 4)
	goto cv
cw:
	g1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	b0 = g1
	goto cx
cy:
	g5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = g5
	goto cz
cA:
	b3 = 0
	goto cB
az:
	b4 = 0
	g8 = m.G1
	if g8 == 2 {
		goto cC
	}
	aR = c
	aS = 25185031
	ah = y
	dC = b4
	b5 = b4
cD:
	hi = m.G1
	if hi == 2 {
		goto cE
	}
	aT = b4
cF:
	hp = m.G1
	if hp == 0 {
		goto cG
	}
	ai = dC
cH:
	hr = m.G1
	dD = 0
	if base.B2i32(hr == dD)|base.B2i32(aT == dD) != 0 {
		goto cI
	}
	aU = aS
cJ:
	hu = m.G1
	if hu == 0 {
		goto cK
	}
	aj = ah
	aV = b5
cL:
	hx = m.G1
	if aj != 0 {
		goto cM
	}
	dE = 1
cN:
	if dE != 0 {
		goto cO
	}
	b8 = aj
cP:
	hC = m.G1
	if hC == 0 {
		goto cQ
	}
cR:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aT == 2) != 0 {
		goto cS
	}
cT:
	hG = m.G1
	if hG == 0 {
		goto cU
	}
G:
	hQ = m.G1
	if hQ == 1 {
		q = aQ
		r = f
		s = aM
		t = aN
		u = 6
		goto a
	}
	goto aA
cC:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 20
	hc = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ag)))
	he = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aR = hd
	aS = hh
	ah = he
	dC = hf
	b5 = hg
	goto cD
p:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = cc
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cb
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 20
	goto G
cE:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	aT = ho
	goto cF
cG:
	hq = m.G0
	b6 = hq - 16
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = ah
	ai = b6
	goto cH
cI:
	m.StepsLeft = b - 1
	hs = Fn9304(m, aS, ah)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		b9 = aS
		ca = ah
		cb = b5
		cc = 0
		goto p
	}
	aU = hs
	goto cJ
cK:
	m.StepsLeft = b - 1
	hv = Fn1287(m, aR)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, _consts[35]))
	aj = hw
	aV = hv
	goto cL
cM:
	dE = hx
	goto cN
cO:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(aT == 1) != 0 {
		goto cV
	}
	b7 = aj
cW:
	hB = m.G1
	if hB == 0 {
		goto cX
	}
cY:
	b8 = b7
	goto cP
cV:
	m.StepsLeft = b - 1
	hz = Fn9884(m, 25212951, 13)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hA = m.G1
	if hA == dF {
		b9 = aU
		ca = aj
		cb = aV
		cc = dF
		goto p
	}
	b7 = hz
	goto cW
cX:
	*(*int32)(unsafe.Add(a, _consts[35])) = b7
	goto cY
cQ:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	goto cR
cS:
	dG = 1
	m.StepsLeft = b - 1
	hE = Fn10772(m, aV, b8, dG, ai)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == dG {
		b9 = aU
		ca = b8
		cb = aV
		cc = 2
		goto p
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn1238(m, aR)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	goto G
aC:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aX = hT
	goto aD
aE:
	m.StepsLeft = b - 1
	hV = Fn7305(m, aX, 27, 32, 4)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		q = aW
		r = f
		s = aX
		t = cd
		u = 7
		goto a
	}
	n = hV
	goto aF
aG:
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = ef
	*(*int64)(unsafe.Add(a, uint32(n+12))) = ef
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = 6912
	jz = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = jA
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aW
	dI = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dI + 1
	hY = *(*int32)(unsafe.Add(a, uint32(n)))
	hZ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(n))) = hY&32767 | hZ<<15
	F = n
	goto c
aI:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aZ = h1
	goto aJ
aK:
	m.StepsLeft = b - 1
	h3 = Fn7305(m, aZ, 28, 32, 4)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		q = aY
		r = f
		s = aZ
		t = ce
		u = 8
		goto a
	}
	o = h3
	goto aL
aM:
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(o+4))) = eg
	*(*int64)(unsafe.Add(a, uint32(o+12))) = eg
	*(*int32)(unsafe.Add(a, uint32(o+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = 7168
	jB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aY
	dK = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dK + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(o)))
	h7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h6&32767 | h7<<15
	F = o
	goto c
aO:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a2 = h9
	goto aP
aQ:
	m.StepsLeft = b - 1
	ib = Fn7305(m, a2, 29, 40, 4)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		q = a0
		r = f
		s = a2
		t = a1
		u = 9
		goto a
	}
	i = ib
	goto aR
aS:
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = eh
	*(*int64)(unsafe.Add(a, uint32(i+12))) = eh
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 7424
	jD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = jE
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = int32(uint32(a1)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a0
	dM = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dM + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)))
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ie&32767 | ig<<15
	F = i
	goto c
aU:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a4 = ii
	goto aV
aW:
	m.StepsLeft = b - 1
	ik = Fn7305(m, a4, 30, 32, 4)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		q = a3
		r = f
		s = a4
		t = cf
		u = 10
		goto a
	}
	p = ik
	goto aX
aY:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(p+4))) = ei
	*(*int64)(unsafe.Add(a, uint32(p+12))) = ei
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 7680
	jF = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = jG
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a3
	dO = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dO
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dO + 1
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(p))) = in&32767 | io<<15
	F = p
	goto c
a0:
	dS = dQ
	goto a1
a2:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if h&3 == 0 {
		K = h
		goto f
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if is == 0 {
		goto cZ
	}
	a5 = h + 1
	if a5&3 == 0 {
		K = a5
		goto f
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if it == 0 {
		al = a5
		goto g
	}
	a6 = h + 2
	if a6&3 == 0 {
		K = a6
		goto f
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if iu == 0 {
		al = a6
		goto g
	}
	dT = 3
	a7 = h + dT
	if a7&dT == 0 {
		K = a7
		goto f
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if iv == 0 {
		al = a7
		goto g
	}
	cg = h + 4
	if cg&3 != 0 {
		al = cg
		goto g
	}
	K = cg
f:
	dU = K - 5
	dV = K - 4
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = 4
	dX = dU + dW
	ch = dV + dW
	dY = *(*int32)(unsafe.Add(a, uint32(ch)))
	dZ = -2139062144
	if (16843008-dY|dY)&dZ == dZ {
		dU = dX
		dV = ch
		goto c0
	}
	d0 = dX
	ci = ch
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 1
	d2 = d0 + d1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if iw != 0 {
		d0 = d2
		ci = ci + d1
		goto c1
	}
	al = d2
g:
	d3 = al - h
c2:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+156))
	a8 = ir
	a9 = d3
	am = ix
	goto a3
cZ:
	d3 = 0
	goto c2
a4:
	d4 = 0
	iz = m.G1
	if iz == 2 {
		goto c3
	}
	bb = h
	cj = a9
	ck = am
	d5 = d4
c4:
	iI = m.G1
	if iI == 2 {
		goto c5
	}
	d6 = d4
c6:
	iP = m.G1
	if iP == 0 {
		goto c7
	}
	cl = d5
c8:
	iR = m.G1
	d7 = 0
	if base.B2i32(iR == d7)|base.B2i32(d6 == d7) != 0 {
		goto c9
	}
	d8 = bb
da:
	iU = m.G1
	if iU == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	i4 = m.G1
	if i4 == 1 {
		q = a8
		r = a9
		s = h
		t = am
		u = 11
		goto a
	}
	cm = d9
	goto a5
c3:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 16
	iD = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(ba)))
	iF = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = iE
	cj = iF
	ck = iG
	d5 = iH
	goto c4
dc:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cl
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 16
	d9 = 0
	goto H
c5:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	d6 = iO
	goto c6
c7:
	iQ = *(*int32)(unsafe.Add(a, _consts[15]))
	cl = iQ
	goto c8
c9:
	m.StepsLeft = b - 1
	iS = Fn9412(m, cl, bb, cj, ck)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto dc
	}
	d8 = iS
	goto da
db:
	d9 = d8
	goto H
a6:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = cm
	i7 = *(*int32)(unsafe.Add(a, _consts[38]))
	bd = i7
	be = i6
	bf = y + 32
	goto a7
a8:
	m.StepsLeft = b - 1
	i9 = Fn10772(m, be, bd, 2, bf)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		q = bd
		r = be
		s = bf
		t = am
		u = 12
		goto a
	}
	cn = i9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cn
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	ea = jc | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(ea)
	eb = ea
	goto bb
bc:
	je = *(*int32)(unsafe.Add(a, uint32(c)+204))
	co = je
	goto bd
be:
	m.StepsLeft = b - 1
	jg = Fn7305(m, co, 108, 24, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		q = co
		r = ao
		s = L
		t = ap
		u = 13
		goto a
	}
	x = jg
	goto bf
bg:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(x+4))) = ej
	*(*int64)(unsafe.Add(a, uint32(x+12))) = ej
	*(*int32)(unsafe.Add(a, uint32(x+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = 27648
	jH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = jI
	ec = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ec + 1
	jj = *(*int32)(unsafe.Add(a, uint32(x)))
	jk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(x))) = jj&32767 | jk<<15
	goto bh
bi:
	m.G0 = y + 48
	m.StepsLeft = b
	return F
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d4, d5, d6, d7, d8, u, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, d, x, C, V, G, cd, be, bf, ce, bg, K int32
	var L, W, X, en, eo, ep, eq, er, es, et, f, eu, ev, cf, ew, ay int32
	var e, ex, cg, ey, ez, c, eA, ch, ci, eB, cj, eC, bh, Y, bi, eD int32
	var eE, bj, ck, Z, aa, az, eF, cl, eG, bk, eH, eI, eJ, eK, eL, eM int32
	var eN, bl, eO, eP, eQ, eR, eS, eT, eU, cm, eV, cn, co, eW, cp, cq int32
	var eX, cr, aA, eY, cs, eZ, e0, ct, e1, e2, e3, e4, e5, e6, cu, e7 int32
	var e8, e9, fa, fb, cv, cw, fc, h, fd, fe, bm, cx, ff, fg, fh, fi int32
	var bn, cy, N, aB, D, g, fj, aC, fk, fl, cz, fm, cA, ab, aD, fn int32
	var aE, fo, fp, fq, fr, bo, fs, cB, cC, bp, ft, fu, cD, cE, cF, cG int32
	var ac, S, cH, ad, cI, cJ, fv, cK, fw, cL, bq, aF, H, fx, cM, aG int32
	var fy, br, bs, fz, bt, fA, fB, fC, fD, fE, cN, fF, fG, cO, cP, fH int32
	var fI, fJ, fK, fL, fM, fN, cQ, fO, fP, cR, fQ, aH, ae, fR, fS, cS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, cT, f2, f3, f4, cU, f5, cV int32
	var aI, aJ, f6, aK, f7, bu, f8, f9, ga, gb, gc, af, gd, ge, gf, gg int32
	var gh, aL, aM, ag, cW, bv, gi, gj, gk, gl, gm, gn, gp, aN, gq, gr int32
	var bw, ah, gs, cX, gt, gu, aO, gv, gw, gx, ai, aP, gy, cY, gz, gA int32
	var cZ, gB, bx, gC, by, gD, gE, c0, gF, gG, gH, bz, bA, bB, bC, gI int32
	var gJ, gK, gL, gM, gN, aj, gO, gP, gQ, gR, gS, c1, bD, bE, gT, c2 int32
	var aQ, c3, bF, c4, c5, c6, c7, E, F, c8, c9, I, da, db, gU, dc int32
	var gV, dd, de, aR, bG, ak, O, gW, df, aS, gX, bH, bI, gY, bJ, gZ int32
	var g0, g1, g2, g3, dg, g4, g5, dh, di, g6, g7, g8, g9, ha, hb, hc int32
	var dj, hd, he, dk, hf, aT, al, hg, hh, dl, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, dm, hr, hs, ht, dn, hu, do, aU, aV, hv, aW, hw, bK int32
	var hx, hy, hz, hA, hB, am, hC, hD, hE, hF, hG, aX, aY, an, dp, bL int32
	var hH, hI, hJ, hK, hL, hM, hN, aZ, hO, hP, bM, ao, hQ, dq, hR, hS int32
	var a0, hT, hU, hV, ap, a1, hW, dr, hX, hY, ds, hZ, bN, h0, bO, h1 int32
	var h2, dt, h3, h4, h5, bP, bQ, bR, bS, h6, h7, h8, h9, ia, ib, aq int32
	var ic, id, ie, ig, ih, du, ii, dv, dw, dx, bT, bU, B, ij, dy, y int32
	var a2, ik, a3, T, il, im, bV, in, io, ip, iq, ir, dz, is, it, dA int32
	var dB, iu, iv, iw, ix, iy, iz, iA, dC, iB, iC, dD, iD, a4, ar, iE int32
	var iF, dE, iG, iH, iI, iJ, iK, iL, iM, iN, iO, dF, iP, iQ, iR, dG int32
	var iS, dH, U, iT, iU, bW, iV, iW, iX, iY, iZ, as, i0, i1, i2, i3 int32
	var i4, a5, a6, at, dI, bX, i5, i6, i7, i8, i9, ja, jb, a7, jc, jd int32
	var bY, au, je, dJ, jf, jg, a8, jh, ji, jj, av, a9, jk, dK, jl, jm int32
	var dL, jn, bZ, jo, b0, jp, jq, dM, jr, js, jt, b1, b2, b3, b4, ju int32
	var jv, jw, jx, jy, jz, aw, jA, jB, jC, jD, jE, b5, ba, jF, dN, jG int32
	var b6, b7, jH, dO, dP, P, J, Q, R, jI, b8, b9, jJ, jK, jL, jM int32
	var bb, dQ, jN, jO, jP, jQ, bc, dR, jR, jS, jT, jU, bd, jV, jW, jX int32
	var w, jY, dS, jZ, j0, dT, ca, dU, dV, cb, dW, dX, dY, dZ, j1, j2 int32
	var cc, j3, j4, j5, z, j6, d0, j7, j8, j9, i, j, k, l, n, o int32
	var p, q, r, s, t, ka, kb, kc, kd, ke, kf, v, kg, kh, ki int32
	var d1, kj, kk, ax, d2, kl, km, d3, kn, ko int64
	_, _, _ = gF, h3, jr
	A = 0
	d4 = m.G1
	if d4 == 2 {
		goto q
	}
	d = l0
	x = l1
	C = l2
	V = l3
	G = l4
	cd = A
	be = A
	bf = A
	ce = A
	bg = A
	K = A
	L = A
	W = A
	X = A
r:
	en = m.G1
	if en == 2 {
		goto s
	}
	f = A
t:
	eu = m.G1
	if eu == 0 {
		goto u
	}
	ay = cd
	e = ce
v:
	ex = m.G1
	cg = 0
	if base.B2i32(ex == cg)|base.B2i32(f == cg) != 0 {
		goto w
	}
	c = bf
x:
	eA = m.G1
	if eA == 0 {
		goto y
	}
	bh = ay
	Y = be
	bi = bg
z:
	eD = m.G1
	if eD == 0 {
		goto A
	}
	Z = V
	aa = bh
	az = bi
B:
	eF = m.G1
	if aa != 0 {
		goto C
	}
	cl = 1
D:
	if cl != 0 {
		goto E
	}
	dT = x
	ca = Z
	dU = aa
	dV = Y
	cb = az
	dW = K
	dX = L
	dY = W
	dZ = X
F:
	j1 = m.G1
	if j1 == 0 {
		goto G
	}
	cc = dT
H:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(f == 14) != 0 {
		goto I
	}
	z = ca
J:
	j6 = m.G1
	if j6 == 0 {
		goto K
	}
b:
	j9 = m.G1
	if j9 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 56
	d8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	ea = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(u)+48))
	el = *(*int32)(unsafe.Add(a, uint32(u)+52))
	em = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = d9
	x = em
	C = ea
	V = eb
	G = ec
	cd = ed
	be = ee
	bf = ef
	ce = eg
	bg = eh
	K = ei
	L = ej
	W = ek
	X = el
	goto r
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = t
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = s
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 56
	m.StepsLeft = b
	return 0
s:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	f = et
	goto t
u:
	ev = m.G0
	cf = ev - 80
	m.G0 = cf
	ew = *(*int32)(unsafe.Add(a, uint32(d)+204))
	ay = ew
	e = cf
	goto v
w:
	m.StepsLeft = b - 1
	ey = Fn7305(m, ay, 71, 68, 4)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = x
		j = V
		k = ay
		l = be
		n = bf
		o = bg
		p = K
		q = L
		r = W
		s = X
		t = 0
		goto a
	}
	c = ey
	goto x
y:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = d1
	*(*int64)(unsafe.Add(a, uint32(c+12))) = d1
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 18176
	kj = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = kj
	kk = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = kk
	ch = 1
	ci = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ci + ch
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = eB & 32767
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ci
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+241)))
	bh = eC & 16
	Y = cj
	bi = ch
	goto z
A:
	if bh != 0 {
		goto b
	}
	if V == 3777 {
		goto M
	}
	bj = V
	ck = bi
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bj
	Z = bj
	aa = base.B2i32(x == 0)
	az = ck
	goto B
M:
	eE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(eE)
	bj = 0
	ck = 3
	goto N
C:
	cl = eF
	goto D
E:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	h = X
P:
	fd = m.G1
	if fd == 0 {
		goto Q
	}
	N = Z
	aB = aa
	D = az
	g = W
R:
	fj = m.G1
	if fj == 0 {
		goto S
	}
	aC = aB
T:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 2) != 0 {
		goto U
	}
V:
	cz = aC
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	ab = cz
	aD = Y
Y:
	fn = m.G1
	if fn == 0 {
		goto Z
	}
	aE = N
aa:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	fq = m.G1
	if fq == 0 {
		goto ad
	}
	bo = aE
ae:
	fs = m.G1
	if fs == 0 {
		goto af
	}
	cC = bo
ag:
	bp = cC
ah:
	ft = m.G1
	if ft == 0 {
		goto ai
	}
	cE = bp
	cF = ab
	cG = D
aj:
	ac = cE
	S = cF
	cH = aD
	ad = cG
	cI = K
	cJ = L
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto al
	}
	bq = cH
	aF = cI
	H = cJ
am:
	fx = m.G1
	if fx == 0 {
		goto an
	}
	br = bq
	bs = aF
ao:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
	cV = br
aq:
	aI = cV
	aJ = bs
f:
	f6 = m.G1
	if f6 == 0 {
		goto ar
	}
	aK = aI
as:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
au:
	gS = m.G1
	if gS != 0 {
		goto av
	}
	c1 = 0
aw:
	bD = aJ
	bE = c1
ax:
	gT = m.G1
	if gT == 0 {
		goto ay
	}
	c4 = ac
	c5 = S
	c6 = bE
	c7 = ad
az:
	E = x
	F = c4
	c8 = c5
	c9 = c6
	I = c7
	da = bD
	db = H
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = m.G1
	if gU == 0 {
		goto aB
	}
	aR = c8
	bG = c9
	ak = da
	O = db
aC:
	gW = m.G1
	if gW == 0 {
		goto aD
	}
	bH = aR
	bI = bG
aE:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 6) != 0 {
		goto aF
	}
	do = bH
aG:
	aU = do
	aV = bI
g:
	hv = m.G1
	if hv == 0 {
		goto aH
	}
	aW = aU
aI:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(f == 7) != 0 {
		goto aJ
	}
aK:
	ih = m.G1
	if ih == 0 {
		goto aL
	}
	dv = aW
	dw = aV
	dx = O
aM:
	bT = dv
	bU = dw
	B = dx
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	y = bU
	a2 = ak
aP:
	ik = m.G1
	if ik == 0 {
		goto aQ
	}
	a3 = bT
	T = a2
aR:
	il = m.G1
	if il == 0 {
		goto aS
	}
aT:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 8) != 0 {
		goto aU
	}
	dH = a3
aV:
	U = dH
h:
	iT = m.G1
	if iT == 0 {
		goto aW
	}
aX:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 9) != 0 {
		goto aY
	}
aZ:
	jE = m.G1
	if jE == 0 {
		b6 = U
		b7 = T
		goto i
	}
	b5 = U
	ba = T
a0:
	jF = m.G1
	if jF == 0 {
		goto a1
	}
	b6 = b5
	b7 = ba
i:
	jH = m.G1
	if jH == 0 {
		goto a2
	}
	dO = F
	dP = b6
a3:
	P = dO
	J = dP
	Q = I
	R = b7
a4:
	jI = m.G1
	if jI == 0 {
		goto a5
	}
	b9 = E
a6:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(f == 10) != 0 {
		goto a7
	}
a8:
	jL = m.G1
	jM = m.G1
	if jM != 0 {
		goto a9
	}
	bb = base.B2i32(C == 0)
ba:
	if bb != 0 {
		goto bb
	}
	dQ = 1
bc:
	if dQ != 0 {
		goto bd
	}
be:
	jP = m.G1
	jQ = m.G1
	if jQ != 0 {
		goto bf
	}
	bc = base.B2i32(g == 0)
bg:
	if bc != 0 {
		goto bh
	}
	dR = 1
bi:
	if dR != 0 {
		goto bj
	}
bk:
	jT = m.G1
	if jT == 0 {
		goto bl
	}
	bd = bc
bm:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 13) != 0 {
		goto bn
	}
	w = P
bo:
	jY = m.G1
	if jY == 0 {
		goto bp
	}
	dT = bd
	ca = w
	dU = J
	dV = y
	cb = Q
	dW = R
	dX = B
	dY = g
	dZ = h
	goto F
O:
	bk = 0
	eH = m.G1
	if eH == 2 {
		goto bq
	}
	bl = d
br:
	eO = m.G1
	if eO == 2 {
		goto bs
	}
	cm = bk
bt:
	eV = m.G1
	if eV == 0 {
		goto bu
	}
	aA = bl
bv:
	eY = m.G1
	cs = 0
	if base.B2i32(eY == cs)|base.B2i32(cm == cs) != 0 {
		goto bw
	}
	ct = aA
bx:
	e1 = m.G1
	if e1 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = 1
	fc = m.G1
	if fc == cw {
		i = x
		j = Z
		k = aa
		l = Y
		n = c
		o = az
		p = K
		q = L
		r = W
		s = X
		t = cw
		goto a
	}
	h = cv
	goto P
bq:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bl = eN
	goto br
bz:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	cu = 4
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + cu
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aA
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + cu
	cv = 0
	goto j
bs:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cm = eU
	goto bt
bu:
	cn = *(*int32)(unsafe.Add(a, uint32(bl+128)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 2 <= uint32(co) {
		goto bA
	}
	cp = bk
bB:
	cq = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	if 2 <= uint32(cq) {
		goto bC
	}
	cr = bk
bD:
	aA = cp + cr
	goto bv
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = eW
	goto bB
bC:
	eX = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	cr = eX
	goto bD
bw:
	m.StepsLeft = b - 1
	eZ = Fn9896(m, aA)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bz
	}
	ct = eZ
	goto bx
by:
	cv = ct
	goto j
Q:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(fe)))
	cx = 0
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d)+241)))
	if Z != 0 {
		goto bE
	}
	bn = cx
bF:
	cy = 0
	N = base.B2i32(bn != cy) + base.B2i32(C != cy)
	aB = base.B2i32(ff&1 == cx)
	D = bm
	g = bn
	goto R
bE:
	fg = *(*int32)(unsafe.Add(a, uint32(bm)))
	fh = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fg+fh<<2-4)))
	bn = fi
	goto bF
S:
	if aB != 0 {
		cz = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 25196738
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 14964
	aC = e - -64
	goto T
U:
	m.StepsLeft = b - 1
	Fn7694(m, d, 25396046, aC)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = x
		j = N
		k = aC
		l = Y
		n = c
		o = D
		p = K
		q = L
		r = g
		s = h
		t = 2
		goto a
	}
	goto V
X:
	cA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ab = cA
	aD = base.B2i32(N <= cA)
	goto Y
Z:
	if aD != 0 {
		bo = N
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ab
	aE = e + 48
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn7881(m, d, 25359875, aE)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = x
		j = aE
		k = ab
		l = aD
		n = c
		o = D
		p = K
		q = L
		r = g
		s = h
		t = 3
		goto a
	}
	goto ac
ad:
	fr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bp = fr
	goto ah
af:
	cB = ab - bo
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cB
	cC = cB
	goto ag
ai:
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	cD = fu + bp<<2
	cE = cD
	cF = x
	cG = cD
	goto aj
al:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = int32(uint32(fw)>>8) & 127
	bq = cK
	aF = cL - 24
	H = cL
	goto am
an:
	switch aF {
	case 0, 1, 2, 3, 4, 5, 6:
		goto bG
	default:
	}
	cM = 25312442
	aG = H - 113
	switch aG {
	case 0:
		aI = cM
		aJ = aG
		goto f
	case 1:
		goto bH
	default:
	}
	br = cM
	bs = aG
	goto ao
bH:
	aI = 25307886
	aJ = aG
	goto f
bG:
	fy = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	bD = aF
	bE = fy
	goto ax
ap:
	bt = 0
	fA = m.G1
	if fA == 2 {
		goto bI
	}
	cO = bt
	cP = bt
bJ:
	fH = m.G1
	if fH == 2 {
		goto bK
	}
	cQ = bt
bL:
	fO = m.G1
	if fO == 0 {
		goto bM
	}
	aH = cO
	ae = cP
bN:
	fR = m.G1
	if fR == 0 {
		goto bO
	}
bP:
	fS = m.G1
	cS = 0
	if base.B2i32(fS == cS)|base.B2i32(cQ == cS) != 0 {
		goto bQ
	}
bR:
	fU = m.G1
	if fU == 0 {
		goto bS
	}
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f5 = m.G1
	if f5 == 1 {
		i = x
		j = ac
		k = S
		l = br
		n = c
		o = ad
		p = bs
		q = H
		r = g
		s = h
		t = 4
		goto a
	}
	cV = cU
	goto aq
bI:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cN)))
	fG = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cO = fG
	cP = fF
	goto bJ
bV:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ae
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aH
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	cU = 0
	goto k
bK:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cQ = fN
	goto bL
bM:
	fP = m.G0
	cR = fP - 16
	m.G0 = cR
	m.StepsLeft = b - 1
	fQ = Fn7303(m, H)
	a = m.M
	b = m.StepsLeft
	aH = fQ
	ae = cR
	goto bN
bO:
	if aH != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = H
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5009(m, 25296746, ae)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bV
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.G0 = ae + 16
	cU = aH
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aI
	aK = e + 32
	goto as
at:
	bu = 0
	f8 = m.G1
	if f8 == 2 {
		goto bW
	}
	aL = d
	aM = 25207047
	ag = aK
	cW = bu
	bv = bu
bX:
	gi = m.G1
	if gi == 2 {
		goto bY
	}
	aN = bu
bZ:
	gq = m.G1
	if gq == 0 {
		goto b0
	}
	ah = cW
b1:
	gs = m.G1
	cX = 0
	if base.B2i32(gs == cX)|base.B2i32(aN == cX) != 0 {
		goto b2
	}
	aO = aM
b3:
	gv = m.G1
	if gv == 0 {
		goto b4
	}
	ai = ag
	aP = bv
b5:
	gy = m.G1
	if ai != 0 {
		goto b6
	}
	cY = 1
b7:
	if cY != 0 {
		goto b8
	}
	by = ai
b9:
	gD = m.G1
	if gD == 0 {
		goto ca
	}
cb:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(aN == 2) != 0 {
		goto cc
	}
cd:
	gH = m.G1
	if gH == 0 {
		goto ce
	}
l:
	gR = m.G1
	if gR == 1 {
		i = x
		j = ac
		k = S
		l = aK
		n = c
		o = ad
		p = aJ
		q = H
		r = g
		s = h
		t = 5
		goto a
	}
	goto au
bW:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 20
	gc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(af)))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aL = gd
	aM = gh
	ag = ge
	cW = gf
	bv = gg
	goto bX
c:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = bC
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bB
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	goto l
bY:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	aN = gp
	goto bZ
b0:
	gr = m.G0
	bw = gr - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ag
	ah = bw
	goto b1
b2:
	m.StepsLeft = b - 1
	gt = Fn9304(m, aM, ag)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		bz = aM
		bA = ag
		bB = bv
		bC = 0
		goto c
	}
	aO = gt
	goto b3
b4:
	m.StepsLeft = b - 1
	gw = Fn1287(m, aL)
	a = m.M
	b = m.StepsLeft
	gx = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = gx
	aP = gw
	goto b5
b6:
	cY = gy
	goto b7
b8:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aN == 1) != 0 {
		goto cf
	}
	bx = ai
cg:
	gC = m.G1
	if gC == 0 {
		goto ch
	}
ci:
	by = bx
	goto b9
cf:
	m.StepsLeft = b - 1
	gA = Fn9884(m, 25212951, 13)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gB = m.G1
	if gB == cZ {
		bz = aO
		bA = ai
		bB = aP
		bC = cZ
		goto c
	}
	bx = gA
	goto cg
ch:
	*(*int32)(unsafe.Add(a, _consts[35])) = bx
	goto ci
ca:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO
	goto cb
cc:
	c0 = 1
	m.StepsLeft = b - 1
	gF = Fn10772(m, aP, by, c0, ah)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == c0 {
		bz = aO
		bA = by
		bB = aP
		bC = 2
		goto c
	}
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn1238(m, aL)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + 16
	goto l
av:
	c1 = aK
	goto aw
ay:
	c2 = ad - 4
	if bE != -1 {
		goto cj
	}
	aQ = 0
ck:
	c3 = aQ + ac
	bF = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if bF != 0 {
		ac = c3
		S = bF
		cH = aQ
		ad = c2
		cI = bD
		cJ = H
		goto ak
	}
	c4 = c3
	c5 = bF
	c6 = aQ
	c7 = c2
	goto az
cj:
	aQ = -4
	goto ck
aB:
	dc = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gV = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = int32(uint32(gV) >> 8)
	de = dd & 127
	aR = dc
	bG = dd
	ak = de - 25
	O = de
	goto aC
aD:
	switch ak {
	case 0, 1, 2, 3, 4, 5:
		goto cl
	default:
	}
	df = 25312442
	aS = O - 113
	switch aS {
	case 0:
		aU = df
		aV = aS
		goto g
	case 1:
		goto cm
	default:
	}
	bH = df
	bI = aS
	goto aE
cm:
	aU = 25307886
	aV = aS
	goto g
cl:
	gX = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	bT = aR
	bU = bG
	B = gX
	goto aN
aF:
	bJ = 0
	gZ = m.G1
	if gZ == 2 {
		goto cn
	}
	dh = bJ
	di = bJ
co:
	g6 = m.G1
	if g6 == 2 {
		goto cp
	}
	dj = bJ
cq:
	hd = m.G1
	if hd == 0 {
		goto cr
	}
	aT = dh
	al = di
cs:
	hg = m.G1
	if hg == 0 {
		goto ct
	}
cu:
	hh = m.G1
	dl = 0
	if base.B2i32(hh == dl)|base.B2i32(dj == dl) != 0 {
		goto cv
	}
cw:
	hj = m.G1
	if hj == 0 {
		goto cx
	}
cy:
	hk = m.G1
	if hk == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hu = m.G1
	if hu == 1 {
		i = E
		j = F
		k = bH
		l = bI
		n = c
		o = I
		p = ak
		q = O
		r = g
		s = h
		t = 6
		goto a
	}
	do = dn
	goto aG
cn:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 8
	g3 = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(dg)))
	g5 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = g5
	di = g4
	goto co
cA:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = al
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = aT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	dn = 0
	goto m
cp:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	dj = hc
	goto cq
cr:
	he = m.G0
	dk = he - 16
	m.G0 = dk
	m.StepsLeft = b - 1
	hf = Fn7303(m, O)
	a = m.M
	b = m.StepsLeft
	aT = hf
	al = dk
	goto cs
ct:
	if aT != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = O
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5009(m, 25296746, al)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto cA
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.G0 = al + 16
	dn = aT
	goto m
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU
	aW = e + 16
	goto aI
aJ:
	bK = 0
	hx = m.G1
	if hx == 2 {
		goto cB
	}
	aX = d
	aY = 25207081
	an = aW
	dp = bK
	bL = bK
cC:
	hH = m.G1
	if hH == 2 {
		goto cD
	}
	aZ = bK
cE:
	hO = m.G1
	if hO == 0 {
		goto cF
	}
	ao = dp
cG:
	hQ = m.G1
	dq = 0
	if base.B2i32(hQ == dq)|base.B2i32(aZ == dq) != 0 {
		goto cH
	}
	a0 = aY
cI:
	hT = m.G1
	if hT == 0 {
		goto cJ
	}
	ap = an
	a1 = bL
cK:
	hW = m.G1
	if ap != 0 {
		goto cL
	}
	dr = 1
cM:
	if dr != 0 {
		goto cN
	}
	bO = ap
cO:
	h1 = m.G1
	if h1 == 0 {
		goto cP
	}
cQ:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aZ == 2) != 0 {
		goto cR
	}
cS:
	h5 = m.G1
	if h5 == 0 {
		goto cT
	}
n:
	ig = m.G1
	if ig == 1 {
		i = E
		j = F
		k = aW
		l = aV
		n = c
		o = I
		p = ak
		q = O
		r = g
		s = h
		t = 7
		goto a
	}
	goto aK
cB:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 20
	hB = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(am)))
	hD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aX = hC
	aY = hG
	an = hD
	dp = hE
	bL = hF
	goto cC
d:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bS
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bR
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 20
	goto n
cD:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	aZ = hN
	goto cE
cF:
	hP = m.G0
	bM = hP - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = an
	ao = bM
	goto cG
cH:
	m.StepsLeft = b - 1
	hR = Fn9304(m, aY, an)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		bP = aY
		bQ = an
		bR = bL
		bS = 0
		goto d
	}
	a0 = hR
	goto cI
cJ:
	m.StepsLeft = b - 1
	hU = Fn1287(m, aX)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = hV
	a1 = hU
	goto cK
cL:
	dr = hW
	goto cM
cN:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(aZ == 1) != 0 {
		goto cU
	}
	bN = ap
cV:
	h0 = m.G1
	if h0 == 0 {
		goto cW
	}
cX:
	bO = bN
	goto cO
cU:
	m.StepsLeft = b - 1
	hY = Fn9884(m, 25212951, 13)
	a = m.M
	b = m.StepsLeft
	ds = 1
	hZ = m.G1
	if hZ == ds {
		bP = a0
		bQ = ap
		bR = a1
		bS = ds
		goto d
	}
	bN = hY
	goto cV
cW:
	*(*int32)(unsafe.Add(a, _consts[35])) = bN
	goto cX
cP:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0
	goto cQ
cR:
	dt = 1
	m.StepsLeft = b - 1
	h3 = Fn10772(m, a1, bO, dt, ao)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == dt {
		bP = a0
		bQ = bO
		bR = a1
		bS = 2
		goto d
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn1238(m, aX)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + 16
	goto n
aL:
	du = *(*int32)(unsafe.Add(a, uint32(E)+24))
	ii = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = du
	dw = int32(uint32(ii) >> 8)
	dx = 0
	goto aM
aO:
	dy = bU & 127
	y = dy
	a2 = base.B2i32(uint32(dy-24) < 7)
	goto aP
aQ:
	if a2 != 0 {
		b5 = bT
		ba = a2
		goto a0
	}
	a3 = 25312442
	T = y - 113
	goto aR
aS:
	switch T {
	case 0:
		U = a3
		goto h
	case 1:
		goto cY
	default:
	}
	goto aT
cY:
	U = 25307886
	goto h
aU:
	bV = 0
	in = m.G1
	if in == 2 {
		goto cZ
	}
	dA = bV
	dB = bV
c0:
	iu = m.G1
	if iu == 2 {
		goto c1
	}
	dC = bV
c2:
	iB = m.G1
	if iB == 0 {
		goto c3
	}
	a4 = dA
	ar = dB
c4:
	iE = m.G1
	if iE == 0 {
		goto c5
	}
c6:
	iF = m.G1
	dE = 0
	if base.B2i32(iF == dE)|base.B2i32(dC == dE) != 0 {
		goto c7
	}
c8:
	iH = m.G1
	if iH == 0 {
		goto c9
	}
da:
	iI = m.G1
	if iI == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iS = m.G1
	if iS == 1 {
		i = E
		j = F
		k = a3
		l = y
		n = c
		o = I
		p = T
		q = B
		r = g
		s = h
		t = 8
		goto a
	}
	dH = dG
	goto aV
cZ:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 8
	ir = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(dz)))
	it = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = it
	dB = is
	goto c0
dc:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = 0
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = ar
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = a4
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 8
	dG = 0
	goto o
c1:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dC = iA
	goto c2
c3:
	iC = m.G0
	dD = iC - 16
	m.G0 = dD
	m.StepsLeft = b - 1
	iD = Fn7303(m, y)
	a = m.M
	b = m.StepsLeft
	a4 = iD
	ar = dD
	goto c4
c5:
	if a4 != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = y
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn5009(m, 25296746, ar)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto dc
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	m.G0 = ar + 16
	dG = a4
	goto o
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	goto aX
aY:
	bW = 0
	iV = m.G1
	if iV == 2 {
		goto dd
	}
	a5 = d
	a6 = 25207047
	at = e
	dI = bW
	bX = bW
de:
	i5 = m.G1
	if i5 == 2 {
		goto df
	}
	a7 = bW
dg:
	jc = m.G1
	if jc == 0 {
		goto dh
	}
	au = dI
di:
	je = m.G1
	dJ = 0
	if base.B2i32(je == dJ)|base.B2i32(a7 == dJ) != 0 {
		goto dj
	}
	a8 = a6
dk:
	jh = m.G1
	if jh == 0 {
		goto dl
	}
	av = at
	a9 = bX
dm:
	jk = m.G1
	if av != 0 {
		goto dn
	}
	dK = 1
do:
	if dK != 0 {
		goto dp
	}
	b0 = av
dq:
	jp = m.G1
	if jp == 0 {
		goto dr
	}
ds:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(a7 == 2) != 0 {
		goto dt
	}
du:
	jt = m.G1
	if jt == 0 {
		goto dv
	}
p:
	jD = m.G1
	if jD == 1 {
		i = E
		j = F
		k = U
		l = y
		n = c
		o = I
		p = T
		q = B
		r = g
		s = h
		t = 9
		goto a
	}
	goto aZ
dd:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 20
	iZ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(as)))
	i1 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a5 = i0
	a6 = i4
	at = i1
	dI = i2
	bX = i3
	goto de
e:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = b4
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = b3
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 20
	goto p
df:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	a7 = jb
	goto dg
dh:
	jd = m.G0
	bY = jd - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = at
	au = bY
	goto di
dj:
	m.StepsLeft = b - 1
	jf = Fn9304(m, a6, at)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		b1 = a6
		b2 = at
		b3 = bX
		b4 = 0
		goto e
	}
	a8 = jf
	goto dk
dl:
	m.StepsLeft = b - 1
	ji = Fn1287(m, a5)
	a = m.M
	b = m.StepsLeft
	jj = *(*int32)(unsafe.Add(a, _consts[35]))
	av = jj
	a9 = ji
	goto dm
dn:
	dK = jk
	goto do
dp:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(a7 == 1) != 0 {
		goto dw
	}
	bZ = av
dx:
	jo = m.G1
	if jo == 0 {
		goto dy
	}
dz:
	b0 = bZ
	goto dq
dw:
	m.StepsLeft = b - 1
	jm = Fn9884(m, 25212951, 13)
	a = m.M
	b = m.StepsLeft
	dL = 1
	jn = m.G1
	if jn == dL {
		b1 = a8
		b2 = av
		b3 = a9
		b4 = dL
		goto e
	}
	bZ = jm
	goto dx
dy:
	*(*int32)(unsafe.Add(a, _consts[35])) = bZ
	goto dz
dr:
	*(*int32)(unsafe.Add(a, uint32(au))) = a8
	goto ds
dt:
	dM = 1
	m.StepsLeft = b - 1
	jr = Fn10772(m, a9, b0, dM, au)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == dM {
		b1 = a8
		b2 = b0
		b3 = a9
		b4 = 2
		goto e
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1238(m, a5)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + 16
	goto p
a1:
	dN = *(*int32)(unsafe.Add(a, uint32(b5)+28))
	jG = base.B2i32(dN != -1)
	if dN != -1 {
		b6 = jG
		b7 = ba
		goto i
	}
	P = F
	J = I
	Q = I + 4
	R = ba
	goto a4
a2:
	dO = F + 4
	dP = F
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(J))) = B
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if b8 != 0 {
		E = b8
		F = P
		c8 = J
		c9 = y
		I = Q
		da = R
		db = B
		goto aA
	}
	b9 = b8
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1231(m, d, h)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		i = b9
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 10
		goto a
	}
	goto a8
a9:
	bb = b9
	goto ba
bb:
	dQ = jL
	goto bc
bd:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 11) != 0 {
		goto dA
	}
dB:
	goto be
dA:
	m.StepsLeft = b - 1
	Fn1231(m, d, C)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		i = bb
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 11
		goto a
	}
	goto dB
bf:
	bc = bb
	goto bg
bh:
	dR = jP
	goto bi
bj:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 12) != 0 {
		goto dC
	}
dD:
	goto bk
dC:
	m.StepsLeft = b - 1
	Fn1231(m, d, g)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		i = bc
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 12
		goto a
	}
	goto dD
bl:
	jU = *(*int32)(unsafe.Add(a, uint32(d)+204))
	bd = jU
	goto bm
bn:
	m.StepsLeft = b - 1
	jW = Fn7305(m, bd, 49, 28, 4)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		i = bd
		j = P
		k = J
		l = y
		n = c
		o = Q
		p = R
		q = B
		r = g
		s = h
		t = 13
		goto a
	}
	w = jW
	goto bo
bp:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(w+4))) = d2
	*(*int64)(unsafe.Add(a, uint32(w+12))) = d2
	*(*int32)(unsafe.Add(a, uint32(w+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = 12544
	kl = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = km
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	dS = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = dS + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(w)))
	j0 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(w))) = jZ&32767 | j0<<15
	goto b
G:
	if C == 0 {
		goto b
	}
	if C != 3777 {
		j2 = *(*int32)(unsafe.Add(a, uint32(d)+204))
		cc = j2
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(cb)
	goto b
I:
	m.StepsLeft = b - 1
	j4 = Fn7305(m, cc, 49, 28, 4)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		i = cc
		j = ca
		k = dU
		l = dV
		n = c
		o = cb
		p = dW
		q = dX
		r = dY
		s = dZ
		t = 14
		goto a
	}
	z = j4
	goto J
K:
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(z+4))) = d3
	*(*int64)(unsafe.Add(a, uint32(z+12))) = d3
	*(*int32)(unsafe.Add(a, uint32(z+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = 12544
	kn = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d0
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = d0 + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(z)))
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j7&32767 | j8<<15
	goto b
L:
	m.G0 = e + 80
	m.StepsLeft = b
	return c
}
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, cg, ch, ci, cj, ck, D, cl, cm, cn, co, cp, cq, cr, e, j int32
	var d, t, bj, ai, bk, cs, ct, cu, cv, cw, cx, cy, k, cz, cA, bl int32
	var R, aL, cB, cC, S, cD, bm, bn, cE, cF, y, cG, aj, cH, cI, ak int32
	var cJ, aM, cK, al, am, cL, cM, cN, f, cO, bo, cP, cQ, cR, an, cS int32
	var cT, cU, g, cV, bp, cW, cX, u, J, E, cY, cZ, ao, c0, T, c1 int32
	var c2, ap, c3, bq, c4, c5, h, c6, br, aN, c7, bs, c8, bt, bu, bv int32
	var bw, aO, bx, by, bz, bA, aP, aQ, aq, aR, aS, c9, da, db, aT, dc int32
	var z, aU, U, c, F, v, dd, de, V, df, ar, as, dg, K, dh, L int32
	var di, bB, dj, aV, aW, dk, dl, at, au, aX, dm, dn, do, aY, dp, W int32
	var X, Y, dq, dr, ds, bC, dt, x, bD, aZ, a0, du, av, dv, dw, dx int32
	var aw, ax, dy, dz, dA, a1, dB, a2, dC, dD, bE, Z, dE, bF, G, ay int32
	var dF, a3, dG, N, dH, bG, bH, a4, bI, dI, az, a5, a6, dJ, dK, dL int32
	var a7, dM, a8, dN, O, B, aa, ab, dO, bJ, dP, dQ, dR, dS, dT, aA int32
	var dU, dV, dW, dX, ac, a9, ad, bK, dY, dZ, d0, d1, d2, d3, d4, bL int32
	var d5, d6, aB, d7, bM, d8, d9, A, ea, bN, eb, ec, ed, ee, ef, eg int32
	var eh, ei, aC, ej, ek, el, bO, em, aD, en, eo, ep, aE, aF, eq, bP int32
	var er, es, et, eu, ev, P, ew, ex, ey, ez, eA, eB, ae, ba, bb, bc int32
	var af, bQ, eC, eD, eE, eF, eG, eH, eI, bR, eJ, eK, aG, eL, bS, eM int32
	var eN, w, eO, bT, eP, eQ, eR, eS, eT, eU, eV, eW, Q, eX, eY, eZ int32
	var bU, e0, H, e1, bV, e2, bW, e3, e4, bX, e5, bY, e6, ag, bZ, aH int32
	var aI, aJ, e7, bd, e8, e9, aK, fa, fb, fc, i, fd, b0, be, b1, fe int32
	var b2, b3, b4, b5, ff, b6, b7, b8, bf, b9, bg, ca, fg, fh, fi, bh int32
	var fj, C, fk, fl, fm, bi, cb, fn, fo, fp, fq, fr, l, n, o, p int32
	var q, r, s, fs, ft, fu, fv, fw, fx, I, fy, fz, fA int32
	var cc, fB, fC, cd, fD, fE, fF, ce, fG, fH, fI, fJ, fK, fL, fM, cf int64
	var fN, fO int64
	_ = fh
	ah = 0
	cg = m.G1
	if cg == 2 {
		goto k
	}
	e = l0
	j = l1
	d = l2
	t = l3
	bj = ah
	ai = ah
	bk = ah
l:
	cs = m.G1
	if cs == 2 {
		goto m
	}
	k = ah
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	R = bj
	aL = bk
p:
	cB = m.G1
	if cB == 0 {
		goto q
	}
	S = aL
r:
	cD = m.G1
	bm = 0
	if base.B2i32(cD == bm)|base.B2i32(k == bm) != 0 {
		goto s
	}
	y = ai
t:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	ak = R
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	al = ak
	am = S
x:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	f = al
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	an = y
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
	g = an
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
F:
	u = f
	J = g
	E = am
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	ao = j
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	T = ao
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	ap = T
M:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 4) != 0 {
		goto N
	}
	h = ap
O:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	bx = t
	by = u
	bz = J
	bA = E
Q:
	aP = h
	aQ = bx
	aq = by
	aR = bz
	aS = bA
R:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 5) != 0 {
		goto S
	}
	aT = e
T:
	dc = m.G1
	if dc == 0 {
		goto U
	}
	z = aT
	aU = aP
	U = aQ
	c = aq
	F = aR
	v = aS
e:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	V = aU
W:
	df = m.G1
	if df == 0 {
		goto X
	}
	ar = V
	as = U
Y:
	dg = m.G1
	if dg == 0 {
		goto Z
	}
	at = ar
	au = as
	aX = F
aa:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 6) != 0 {
		goto ab
	}
	aY = at
ac:
	dp = m.G1
	if dp == 0 {
		goto ad
	}
	W = aY
	X = au
	Y = aX
b:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 7) != 0 {
		goto ae
	}
	bC = z
af:
	dt = m.G1
	if dt == 0 {
		goto ag
	}
	x = bC
	bD = W
	aZ = X
	a0 = Y
ah:
	du = m.G1
	if du != 0 {
		goto ai
	}
	av = base.B2i32(v != 63)
aj:
	dv = m.G1
	if dv == 0 {
		goto ak
	}
	aw = av
	ax = aZ
al:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 8) != 0 {
		goto am
	}
	a1 = aw
an:
	dB = m.G1
	if dB == 0 {
		goto ao
	}
	bE = a1
	Z = ax
ap:
	dE = m.G1
	if dE == 0 {
		goto aq
	}
	G = bE
	ay = a0
ar:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	az = Z
	a5 = ay
	a6 = v
at:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 9) != 0 {
		goto au
	}
	a7 = G
av:
	dM = m.G1
	if dM == 0 {
		goto aw
	}
	O = a7
	B = az
	aa = a5
	ab = a6
c:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(k == 10) != 0 {
		goto ax
	}
	aD = O
ay:
	en = m.G1
	if en == 0 {
		goto az
	}
	aE = aa
	aF = ab
aA:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(k == 11) != 0 {
		goto aB
	}
	H = x
aC:
	e1 = m.G1
	if e1 == 0 {
		goto aD
	}
	ag = H
	bZ = aD
	aH = B
	aI = aE
	aJ = aF
aE:
	e7 = m.G1
	if e7 != 0 {
		goto aF
	}
	bd = base.B2i32(aJ == 63)
aG:
	e8 = m.G1
	if e8 == 0 {
		goto aH
	}
	aK = bd
aI:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 12) != 0 {
		goto aJ
	}
	i = aK
aK:
	fd = m.G1
	if fd == 0 {
		goto aL
	}
	b6 = aH
	b7 = c
	b8 = aI
aM:
	bf = i
	b9 = b6
	bg = b7
	ca = b8
aN:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 13) != 0 {
		goto aO
	}
aP:
	bh = bg
aQ:
	fj = m.G1
	if fj == 0 {
		goto aR
	}
	C = bh
f:
	fk = m.G1
	if fk == 0 {
		goto aS
	}
d:
	fr = m.G1
	if fr == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	co = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = cl
	j = cr
	d = cm
	t = cn
	bj = co
	ai = cp
	bk = cq
	goto l
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = s
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = r
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 28
	m.StepsLeft = b
	return 0
m:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	k = cy
	goto n
o:
	if j == 0 {
		goto aU
	}
	if d == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = int32(uint32(cA)>>8) & 127
	R = base.B2i32(bl == 67)
	aL = bl
	goto p
aU:
	m.StepsLeft = b
	return d
aV:
	m.StepsLeft = b
	return j
q:
	if R != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(e)+156))
		S = cC
		goto r
	}
	u = j
	J = ai
	E = aL
	goto G
s:
	bn = 1
	m.StepsLeft = b - 1
	cE = Fn5554(m, bn, 16)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == bn {
		l = e
		n = j
		o = t
		p = R
		q = ai
		r = S
		s = 0
		goto a
	}
	y = cE
	goto t
u:
	aj = 1
	m.StepsLeft = b - 1
	cH = Fn5554(m, aj, aj)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aj {
		l = e
		n = j
		o = t
		p = R
		q = y
		r = S
		s = aj
		goto a
	}
	ak = cH
	goto v
w:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ak
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	cK = *(*int32)(unsafe.Add(a, uint32(e)+204))
	al = cK
	am = 64
	goto x
y:
	m.StepsLeft = b - 1
	cM = Fn7305(m, al, 64, 36, 4)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		l = e
		n = j
		o = t
		p = al
		q = y
		r = am
		s = 2
		goto a
	}
	f = cM
	goto z
A:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = cc
	*(*int64)(unsafe.Add(a, uint32(f+12))) = cc
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 16384
	fB = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = fC
	bo = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = bo + 1
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bo
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ&32767 | cP<<15
	cR = *(*int32)(unsafe.Add(a, uint32(e)+204))
	an = cR
	goto B
C:
	m.StepsLeft = b - 1
	cT = Fn7305(m, an, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = e
		n = j
		o = t
		p = f
		q = an
		r = am
		s = 3
		goto a
	}
	g = cT
	goto D
E:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = cd
	*(*int64)(unsafe.Add(a, uint32(g+12))) = cd
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	fD = *(*int64)(unsafe.Add(a, uint32(j)+4))
	fE = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = fE
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	bp = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bp
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = cW&32767 | cX<<15
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = g
	fF = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = fF
	goto F
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+116))
	ao = base.B2i32(cZ <= 0)
	goto I
J:
	if ao != 0 {
		z = e
		aU = ao
		U = t
		c = u
		F = J
		v = E
		goto e
	}
	T = E - 63
	goto K
L:
	switch T {
	case 0:
	case 1:
		aP = T
		aQ = t
		aq = u
		aR = J
		aS = E
		goto R
	default:
		z = e
		aU = T
		U = t
		c = u
		F = J
		v = E
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	ap = c2
	goto M
N:
	bq = 4
	m.StepsLeft = b - 1
	c4 = Fn7305(m, ap, 64, 36, bq)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		l = e
		n = ap
		o = t
		p = u
		q = J
		r = E
		s = bq
		goto a
	}
	h = c4
	goto O
P:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = ce
	*(*int64)(unsafe.Add(a, uint32(h+12))) = ce
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 16384
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	c7 = base.B2i32(aN&128 == 0)
	if aN&128 == 0 {
		goto aW
	}
	bs = br | 128
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	bt = bs
	bu = c8
aX:
	*(*int32)(unsafe.Add(a, uint32(h))) = bu&-32768 | bt&32767
	fG = *(*int64)(unsafe.Add(a, uint32(u)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = fH
	bv = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aO
	bx = bw
	by = h
	bz = bv
	bA = c7
	goto Q
aW:
	bt = br
	bu = aN
	goto aX
S:
	m.StepsLeft = b - 1
	da = Fn1133(m, e, aq, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		l = e
		n = aP
		o = aQ
		p = aq
		q = aR
		r = aS
		s = 5
		goto a
	}
	aT = da
	goto T
U:
	m.StepsLeft = b
	return aT
V:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(uint32(de)>>8)&127 - 63
	goto W
X:
	switch V {
	case 0:
	case 1:
		x = z
		bD = V
		aZ = U
		a0 = F
		goto ah
	default:
		bh = c
		goto aQ
	case 4:
		ag = z
		bZ = V
		aH = U
		aI = F
		aJ = v
		goto aE
	}
	ar = c
	as = v - 63
	goto Y
Z:
	switch as {
	case 0:
		aV = ar
		aW = F
	case 1:
		goto aY
	default:
		W = ar
		X = as
		Y = F
		goto b
	}
g:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	at = dl
	au = dk
	aX = aW
	goto aa
aY:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K == 0 {
		aV = c
		aW = K
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)+28))
	L = *(*int32)(unsafe.Add(a, uint32(dh)+24))
	di = base.B2i32(L == 0)
	if L == 0 {
		W = L
		X = di
		Y = K
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	dj = base.B2i32(bB&32512 != 16128)
	if bB&32512 != 16128 {
		W = L
		X = dj
		Y = K
		goto b
	}
	aV = L
	aW = K
	goto g
ab:
	m.StepsLeft = b - 1
	dn = Fn1256(m, z, at, au)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		l = z
		n = at
		o = au
		p = c
		q = aX
		r = v
		s = 6
		goto a
	}
	aY = dn
	goto ac
ad:
	if aY == 0 {
		goto d
	}
	m.StepsLeft = b
	return c
ae:
	m.StepsLeft = b - 1
	dr = Fn1133(m, z, c, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		l = z
		n = W
		o = X
		p = c
		q = Y
		r = v
		s = 7
		goto a
	}
	bC = dr
	goto af
ag:
	m.StepsLeft = b
	return c
ai:
	av = bD
	goto aj
ak:
	if av != 0 {
		bE = av
		Z = aZ
		goto ap
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = dx
	ax = dw
	goto al
am:
	m.StepsLeft = b - 1
	dz = Fn1256(m, x, aw, ax)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		l = x
		n = aw
		o = ax
		p = c
		q = a0
		r = v
		s = 8
		goto a
	}
	a1 = dz
	goto an
ao:
	if a1 == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a2 != 0 {
		goto aZ
	}
a0:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b
	return d
aZ:
	dC = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	m.StepsLeft = b - 1
	Fn5643(m, dC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5643(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a0
aq:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bF == 0 {
		C = c
		goto f
	}
	G = bF
	ay = base.B2i32(v != 64)
	goto ar
as:
	if ay != 0 {
		O = G
		B = Z
		aa = ay
		ab = v
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if a3 != 0 {
		goto a1
	}
	a4 = c
	bI = a3
a2:
	dI = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	az = dI
	a5 = a4
	a6 = bI
	goto at
a1:
	dG = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	N = *(*int32)(unsafe.Add(a, uint32(dG)+24))
	dH = base.B2i32(N == 0)
	if N == 0 {
		O = G
		B = Z
		aa = N
		ab = dH
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	bH = base.B2i32(bG&32512 != 16128)
	if bG&32512 != 16128 {
		O = G
		B = Z
		aa = N
		ab = bH
		goto c
	}
	a4 = N
	bI = bH
	goto a2
au:
	m.StepsLeft = b - 1
	dK = Fn1256(m, x, az, G)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		l = x
		n = G
		o = az
		p = c
		q = a5
		r = a6
		s = 9
		goto a
	}
	a7 = dK
	goto av
aw:
	if a7 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a8 != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	C = c
	goto f
a3:
	dN = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	m.StepsLeft = b - 1
	Fn5643(m, dN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5643(m, a8)
	a = m.M
	b = m.StepsLeft
	goto a4
ax:
	bJ = 0
	dP = m.G1
	if dP == 2 {
		goto a5
	}
	ac = x
	a9 = O
	ad = B
	bK = bJ
a6:
	dY = m.G1
	if dY == 2 {
		goto a7
	}
	bL = bJ
a8:
	d5 = m.G1
	if d5 == 0 {
		goto a9
	}
	aB = bK
ba:
	d7 = m.G1
	bM = 0
	if base.B2i32(d7 == bM)|base.B2i32(bL == bM) != 0 {
		goto bb
	}
	A = aB
bc:
	ea = m.G1
	if ea == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		l = x
		n = O
		o = B
		p = c
		q = aa
		r = ab
		s = 10
		goto a
	}
	aD = bO
	goto ay
a5:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aA)))
	dV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ac = dU
	a9 = dV
	ad = dW
	bK = dX
	goto a6
be:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aB
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	bO = 0
	goto h
a7:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bL = d4
	goto a8
a9:
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+204))
	aB = d6
	goto ba
bb:
	m.StepsLeft = b - 1
	d8 = Fn7305(m, aB, 63, 28, 4)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto be
	}
	A = d8
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn7302(m, A, 63)
	a = m.M
	b = m.StepsLeft
	fI = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = a9
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+208))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(ac)+208)) = bN + 1
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eb&32767 | ec<<15
	bO = A
	goto h
az:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aE = ep
	aF = eo
	goto aA
aB:
	bP = 0
	er = m.G1
	if er == 2 {
		goto bf
	}
	ae = x
	ba = aD
	bb = aE
	bc = aF
	af = B
	bQ = bP
bg:
	eC = m.G1
	if eC == 2 {
		goto bh
	}
	bR = bP
bi:
	eJ = m.G1
	if eJ == 0 {
		goto bj
	}
	aG = bQ
bk:
	eL = m.G1
	bS = 0
	if base.B2i32(eL == bS)|base.B2i32(bR == bS) != 0 {
		goto bl
	}
	w = aG
bm:
	eO = m.G1
	if eO == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		l = x
		n = aD
		o = B
		p = c
		q = aE
		r = aF
		s = 11
		goto a
	}
	H = bU
	goto aC
bf:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	ex = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(P)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ae = ew
	ba = ex
	bb = ey
	bc = ez
	af = eA
	bQ = eB
	goto bg
bo:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aG
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	bU = 0
	goto i
bh:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bR = eI
	goto bi
bj:
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+204))
	aG = eK
	goto bk
bl:
	m.StepsLeft = b - 1
	eM = Fn7305(m, aG, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bo
	}
	w = eM
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn7302(m, w, 43)
	a = m.M
	b = m.StepsLeft
	fK = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = fL
	bT = *(*int32)(unsafe.Add(a, uint32(ae)+208))
	*(*int32)(unsafe.Add(a, uint32(ae)+208)) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bT
	eP = *(*int32)(unsafe.Add(a, uint32(w)))
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(w))) = eP&32767 | eQ<<15
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = bb
	bU = w
	goto i
aD:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bV != 0 {
		goto bp
	}
	bW = c
bq:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e3 + e4
	*(*int32)(unsafe.Add(a, uint32(bW)+32)) = H
	bX = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if bX != 0 {
		goto br
	}
	bY = H
bs:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(e6)+28)) = bY
	fM = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	m.StepsLeft = b
	return c
bp:
	e2 = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	bW = e2
	goto bq
br:
	e5 = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	bY = e5
	goto bs
aF:
	bd = bZ
	goto aG
aH:
	if bd != 0 {
		e9 = *(*int32)(unsafe.Add(a, uint32(ag)+204))
		aK = e9
		goto aI
	}
	bf = c
	b9 = aH
	bg = c
	ca = aI
	goto aN
aJ:
	m.StepsLeft = b - 1
	fb = Fn7305(m, aK, 64, 36, 4)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = ag
		n = aK
		o = aH
		p = c
		q = aI
		r = aJ
		s = 12
		goto a
	}
	i = fb
	goto aK
aL:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = cf
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cf
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 16384
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&128 != 0 {
		goto bt
	}
	b2 = b0
	b3 = be
bu:
	*(*int32)(unsafe.Add(a, uint32(i))) = b3&-32768 | b2&32767
	fN = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = fO
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b5
	ff = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ff
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b4
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1
	b6 = be
	b7 = i
	b8 = b4
	goto aM
bt:
	b1 = b0 | 128
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = b1
	b3 = fe
	goto bu
aO:
	m.StepsLeft = b - 1
	fh = Fn1133(m, ag, bf, d)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		l = ag
		n = bf
		o = b9
		p = bg
		q = ca
		r = aJ
		s = 13
		goto a
	}
	goto aP
aR:
	m.StepsLeft = b
	return bh
aS:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fm = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = fl + fm - 1
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if cb == 0 {
		goto bv
	}
	if bi == 0 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	*(*int32)(unsafe.Add(a, uint32(fn)+32)) = bi
	fo = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+28))
	*(*int32)(unsafe.Add(a, uint32(fo)+28)) = fq
j:
	m.StepsLeft = b
	return C
bv:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = bi
	goto j
aT:
	m.StepsLeft = b
	return 0
}
func Fn1709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ca, cb, cc, S, ak, T, al, cd, ce, cf, C, am, an, cg, U int32
	var ao, ch, ap, ci, aq, cj, ck, ar, J, as, at, V, cl, au, cm, k int32
	var c, av, aw, ax, cn, co, ay, cp, cq, az, aA, cr, cs, ct, cu, aB int32
	var aC, aD, g, cv, cw, cx, cy, cz, cA, aE, cB, cC, cD, aF, cE, aG int32
	var W, cF, aH, cG, l, d, aI, aJ, aK, cH, cI, aL, cJ, cK, aM, aN int32
	var cL, cM, cN, cO, aO, aP, aQ, h, cP, cQ, cR, cS, cT, cU, aR, cV int32
	var cW, cX, K, aS, D, cY, L, cZ, aT, c0, c1, c2, c3, c4, c5, aU int32
	var aV, N, c6, c7, aW, X, c8, aX, Y, c9, aY, aZ, a0, O, a1, a2 int32
	var p, a3, da, db, dc, dd, P, q, a4, v, w, Q, a5, de, df, dg int32
	var dh, di, dj, E, r, a6, a7, dk, s, dl, a8, a9, dm, dn, ba, bb int32
	var do, dp, bc, bd, dq, dr, be, bf, ds, dt, bg, bh, du, dv, bi, bj int32
	var dw, dx, bk, bl, dy, dz, t, bm, F, dA, dB, u, y, z, bn, bo int32
	var R, A, dC, dD, dE, bp, B, dF, Z, G, bq, H, dG, dH, br, dI int32
	var aa, bs, dJ, dK, bt, dL, bu, dM, bv, dN, dO, ab, bw, dP, bx, by int32
	var dQ, ac, dR, ad, dS, bz, dT, dU, dV, ae, x, dW, dX, bA, dY, dZ int32
	var d0, d1, d2, d3, bB, bC, d4, bD, af, bE, bF, ag, d5, bG, d6, n int32
	var e, bH, bI, bJ, d7, d8, bK, d9, ea, bL, bM, eb, ec, ed, ee, bN int32
	var bO, bP, i, ef, eg, eh, ei, ej, ek, bQ, el, em, en, eo, ep, eq int32
	var I, bR, bS, er, bT, bU, es, bV, et, bW, eu, ev, ew, ex, bX, ah int32
	var ey, bY, ez, eA, o, f, bZ, b0, b1, eB, eC, b2, eD, eE, b3, b4 int32
	var eF, eG, eH, eI, b5, b6, b7, j, eJ, eK, eL, eM, eN, eO, b8, eP int32
	var eQ, b9, eR, eS, eT, ai, eU, eV int32
	aj = l0 + 148
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 262 <= uint32(ca) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1698(m, l0)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto g
	}
	if 262 <= uint32(S) {
		goto g
	}
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
e:
	if uint32(G) < 3 {
		goto h
	}
	if uint32(G) < uint32(Z) {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = bq + H
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = br + (dI ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bq+dH))) = uint8(aa)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = bs + H
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	dK = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bs+dJ))) = uint8(dK)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = bt + H
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	bu = G - 3
	*(*uint8)(unsafe.Add(a, uint32(bt+dL))) = uint8(bu)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bu&255)+uint32(_consts[43]))))
	bv = l0 + 1176 + dM<<2
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	dO = dN + H
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(dO)
	ab = (aa - H) & 65535
	if uint32(ab) < 256 {
		goto q
	}
	bw = int32(uint32(ab)>>7) + 27702304
r:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = 2
	by = l0 + 2440 + dP<<(uint(bx)%32)
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	ac = 1
	dR = dQ + ac
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(dR)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ad - bx
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dS - ad + ac
	bz = 3
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	ae = ad - bz
	x = dT + ac
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = x
	if uint32(x) <= uint32(dG+br-bz) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ae
	bD = 1
	af = x + bD
	bE = ae - bD
	if bE != -1 {
		ae = bE
		x = af
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	if dU != dV {
		goto d
	}
	bF = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bF <= ag {
		goto v
	}
	bG = bF
w:
	m.StepsLeft = b - 1
	Fn1727(m, l0, bG, af-ag, 0)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d6
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if bH == 16 {
		goto x
	}
	if bH < 8 {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bM + 1
	eb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(bM+eb))) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = uint16(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	bN = ee - 8
z:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = bN
y:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(bO) < uint32(bP) {
		goto A
	}
	i = bP
B:
	if i == 0 {
		goto i
	}
	if i != 0 {
		goto C
	}
D:
	eh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eh + i
	ei = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ei + i
	ej = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ej + i
	ek = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ek - i
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bQ - i
	if i != bQ {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = el
i:
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+16))
	if en != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
j:
	D = 2
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aT = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+L+D))))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = c1 & int32(int64(c3)^int64(c4<<(uint(c5)%32)))
	aV = c0 + aU<<(uint(aT)%32)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	*(*uint16)(unsafe.Add(a, uint32(cY+L&cZ<<(uint(aT)%32)))) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aU
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(L)
	if N == 0 {
		Z = D
		G = K
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(c6) <= uint32(K) {
		B = D
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c7-262) < uint32(L-N) {
		B = D
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(X) < uint32(c8) {
		goto E
	}
	aX = int32(uint32(aW) >> 2)
F:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aY = Y - c9 + 262
	if uint32(aY) <= uint32(Y) {
		goto G
	}
	aZ = 0
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(a0) < uint32(O) {
		goto I
	}
	a1 = O
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = a2 + Y
	a3 = X + p
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a3-1))))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = N
	q = X
	a4 = aX
	v = da
	w = db
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + a2
	a5 = Q + q
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if de != v {
		u = q
		y = v
		z = w
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a5-1))))
	if df != w {
		u = q
		y = v
		z = w
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dg != dh {
		u = q
		y = v
		z = w
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if di != dj {
		u = q
		y = v
		z = w
		goto c
	}
	E = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = p + E
	a6 = 3
	a7 = r + a6
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	s = E + Q
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(s+a6))))
	if dk != dl {
		t = a7
		goto a
	}
	a8 = 4
	a9 = r + a8
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(s+a8))))
	if dm != dn {
		t = a9
		goto a
	}
	ba = 5
	bb = r + ba
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(s+ba))))
	if do != dp {
		t = bb
		goto a
	}
	bc = 6
	bd = r + bc
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(s+bc))))
	if dq != dr {
		t = bd
		goto a
	}
	be = 7
	bf = r + be
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(s+be))))
	if ds != dt {
		t = bf
		goto a
	}
	bg = 8
	bh = r + bg
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(s+bg))))
	if du != dv {
		t = bh
		goto a
	}
	bi = 9
	bj = r + bi
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(s+bi))))
	if dw != dx {
		t = bj
		goto a
	}
	bk = E + 8
	bl = 10
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(r+bl))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(s+bl))))
	if dy == dz {
		goto M
	}
N:
	t = bk + p + 2
a:
	bm = t - (p + 258)
	F = bm + 258
	if F <= q {
		u = q
		y = v
		z = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = P
	if a1 <= F {
		goto O
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(F+p))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bm+p+257))))
	u = F
	y = dA
	z = dB
c:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(dd+P&dc<<1))))
	if uint32(bn) <= uint32(aZ) {
		R = u
		goto k
	}
	bo = a4 - 1
	if bo != 0 {
		P = bn
		q = u
		a4 = bo
		v = y
		w = z
		goto K
	}
	R = u
k:
	if uint32(R) < uint32(O) {
		goto P
	}
	A = O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = A
	if 5 < uint32(A) {
		B = A
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dC != 1 {
		goto R
	}
S:
	bp = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bp
	B = bp
b:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = B
	G = dF
	goto e
o:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	K = cc
	aS = cb
	goto j
g:
	if S != 0 {
		goto T
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cd != 0 {
		goto U
	}
V:
	ar = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(ar) <= uint32(J) {
		goto W
	}
	as = J
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = as
	if l1 == 4 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if cE == 0 {
		goto l
	}
	aG = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aG <= W {
		goto Z
	}
	aH = aG
aa:
	m.StepsLeft = b - 1
	Fn1727(m, l0, aH, J-W, 0)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cG
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if aI == 16 {
		goto ab
	}
	if aI < 8 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + 1
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(aN+cL))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	aO = cO - 8
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = aO
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(aP) < uint32(aQ) {
		goto ae
	}
	h = aQ
af:
	if h == 0 {
		goto m
	}
	if h != 0 {
		goto ag
	}
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cR + h
	cS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cS + h
	cT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cT + h
	cU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cU - h
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR - h
	if h != aR {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cV
m:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	if cX != 0 {
		goto l
	}
	m.StepsLeft = b
	return 0
T:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 2 < uint32(S) {
		K = T
		aS = ak
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = T
	al = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = al
	Z = al
	G = T
	goto e
U:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	C = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ce+cf-C))))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = an + C
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(an+cg))) = uint8(U)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = ao + C
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(ao+ch))) = uint8(U)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = ap + C
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(ap+ci))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = U
	aq = aj + am<<2
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	ck = cj + C
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(ck)
	goto V
W:
	as = ar
	goto X
Y:
	at = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if at <= V {
		goto ai
	}
	au = at
aj:
	m.StepsLeft = b - 1
	Fn1727(m, l0, au, J-V, 1)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cm
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if av == 16 {
		goto ak
	}
	if av < 8 {
		goto al
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(aA+cr))) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	aB = cu - 8
am:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aC) < uint32(aD) {
		goto an
	}
	g = aD
ao:
	if g == 0 {
		goto n
	}
	if g != 0 {
		goto ap
	}
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cx + g
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cy + g
	cz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cz + g
	cA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cA - g
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE - g
	if g != aE {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cB
n:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	if cD != 0 {
		goto ar
	}
	aF = 2
as:
	m.StepsLeft = b
	return aF
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = cl + V
	goto aj
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + ax
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+cn))) = uint8(co)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay + ax
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+cp))) = uint8(cq)
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint16(az)
	aB = az
	goto am
an:
	g = aC
	goto ao
ap:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, cv, cw, g)
	goto aq
ar:
	aF = 3
	goto as
l:
	m.StepsLeft = b
	return 1
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = cF + W
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ + aK
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+cH))) = uint8(cI)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + aK
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cJ))) = uint8(cK)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = uint16(aM)
	aO = aM
	goto ad
ae:
	h = aP
	goto af
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, cP, cQ, h)
	goto ah
E:
	aX = aW
	goto F
G:
	aZ = aY
	goto H
I:
	a1 = a0
	goto J
M:
	if uint32(E+2) < 250 {
		E = bk
		goto L
	}
	goto N
O:
	R = F
	goto k
P:
	A = R
	goto Q
R:
	if A != 3 {
		B = A
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(dD-dE) < 4097 {
		B = 3
		goto b
	}
	goto S
h:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if eo != 0 {
		goto at
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ai
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eU + ai
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eV - ai
	goto d
q:
	bw = ab + 27702048
	goto r
t:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bA = 1
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+x+2))))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bB = dZ & int32(int64(d1)^int64(d2<<(uint(d3)%32)))
	bC = dY + bB<<(uint(bA)%32)
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	*(*uint16)(unsafe.Add(a, uint32(dW+dX&x<<(uint(bA)%32)))) = uint16(d4)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bB
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(x)
	goto u
v:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = d5 + ag
	goto w
x:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bI + bJ
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(bI+d7))) = uint8(d8)
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bK + bJ
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(bK+d9))) = uint8(ea)
	bL = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = uint16(bL)
	bN = bL
	goto z
A:
	i = bO
	goto B
C:
	ef = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, ef, eg, i)
	goto D
at:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	I = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ep+eq-I))))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = bS + I
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(bS+er))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = bU + I
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(bU+es))) = uint8(bT)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = bV + I
	et = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(bV+et))) = uint8(bR)
	bW = aj + bR<<2
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	ev = eu + I
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if ew != ex {
		goto f
	}
	bX = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bX <= ah {
		goto au
	}
	bY = bX
av:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	Fn1727(m, l0, bY, ez-ah, 0)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = eA
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if bZ == 16 {
		goto aw
	}
	if bZ < 8 {
		goto ax
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b4 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(b4+eF))) = uint8(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = uint16(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	b5 = eI - 8
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))) = b5
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(b6) < uint32(b7) {
		goto az
	}
	j = b7
aA:
	if j == 0 {
		goto f
	}
	if j != 0 {
		goto aB
	}
aC:
	eL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eL + j
	eM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eM + j
	eN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eN + j
	eO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eO - j
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b8 - j
	if j != b8 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eP
f:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eQ + b9
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eR - b9
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	if eT != 0 {
		goto d
	}
	goto p
au:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bY = ey + ah
	goto av
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b0 + b1
	eB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(b0+eB))) = uint8(eC)
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b2 + b1
	eD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(b2+eD))) = uint8(eE)
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = uint16(b3)
	b5 = b3
	goto ay
az:
	j = b6
	goto aA
aB:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, eJ, eK, j)
	goto aC
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bT, bU, bV, bW, bX, s, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, c, L, d, a5, B, C, x, t, a6, a7, b8, b9, ca, cb, cc int32
	var cd, ce, e, cf, cg, a8, ch, ci, aH, r, D, cj, a9, ck, cl, cm int32
	var ba, cn, co, ab, cp, aI, ac, cq, cr, ad, ae, af, cs, bb, ct, cu int32
	var ag, cv, bc, aJ, ah, aK, cw, bd, cx, w, ai, cy, E, cz, cA, cB int32
	var be, aL, cC, cD, cE, F, bf, bg, bh, bi, aM, aN, cF, cG, bj, cH int32
	var G, cI, cJ, aj, cK, cL, cM, aO, cN, cO, aP, cP, cQ, H, bk, bl int32
	var bm, bn, bo, ak, al, f, I, cR, cS, bp, bq, br, aQ, bs, cT, am int32
	var aR, cU, cV, cW, bt, cX, g, an, cY, cZ, c0, c1, ao, N, O, c2 int32
	var c3, c4, A, c5, c6, aS, c7, c8, bu, ap, aq, c9, da, db, bv, ar int32
	var as, dc, dd, at, de, df, bw, dg, bx, P, Q, dh, by, h, R, di int32
	var dj, dk, dl, dm, dn, do, bz, dp, dq, bA, dr, bB, ds, au, dt, du int32
	var dv, aT, dw, dx, dy, dz, av, dA, dB, aw, dC, dD, dE, aU, dF, dG int32
	var dH, dI, dJ, bC, bD, bE, dK, dL, ax, dM, dN, aV, aW, dO, dP, dQ int32
	var bF, bG, S, T, U, V, W, dR, dS, bH, aX, ay, u, az, aA, dT int32
	var dU, dV, dW, dX, dY, dZ, bI, d0, d1, aY, d2, d3, aB, d4, d5, d6 int32
	var X, d7, d8, d9, ea, aC, eb, ec, aD, ed, ee, ef, aZ, eg, eh, ei int32
	var ej, ek, bJ, bK, bL, a0, el, em, a1, en, eo, a2, ep, bM, bN, eq int32
	var bO, er, i, j, k, l, n, o, p, es, et, eu, ev, ew, ex, v int32
	var ey, ez, eA int32
	var eB, a3, J, Y, K, y, a4, bP, bQ, bR, aE, Z, aF, eC, eD, bS int64
	var aa, eE, aG, eF, q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cD, cP, dl, dn, dp, dx, dG, dI, dW, dY, d0, d8, eh, ej
	z = 0
	bT = m.G1
	if bT == 2 {
		goto h
	}
	c = l0
	L = l1
	d = l2
	a5 = z
	B = z
	C = z
	x = z
	t = z
	a6 = z
	a3 = 0
	a7 = z
i:
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	e = z
k:
	cf = m.G1
	if cf == 0 {
		goto l
	}
	aH = a5
	r = a6
	D = a7
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	ab = aH
	Y = a3
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = ab
	ae = B
	af = C
q:
	cs = m.G1
	bb = 0
	if base.B2i32(cs == bb)|base.B2i32(e == bb) != 0 {
		goto r
	}
	ag = ad
s:
	cv = m.G1
	if ag != 0 {
		goto t
	}
	bc = 1
u:
	if bc == 0 {
		bN = ag
		goto v
	}
	aJ = ag
	ah = ae
	aK = af
d:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	w = aJ
	ai = aK
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	aM = ah
	aN = ai
	K = Y
z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	G = aN
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aj = aM
D:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aO = aj
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	bm = w
	bn = aO
	bo = x
H:
	ak = bm
	al = bn
	f = G
	I = bo
	y = K
c:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	am = ak
	aR = al
J:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	g = am
	an = aR
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	ao = an
	N = I
	O = t
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	A = ao
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	ap = N
	aq = O
	aE = y
T:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	db = m.G1
	if db == 0 {
		goto W
	}
	ar = ap
	as = aq
X:
	dc = m.G1
	if dc == 0 {
		goto Y
	}
	at = as
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	bw = at
ac:
	dg = m.G1
	if dg == 0 {
		goto ad
	}
ae:
	bx = A
	P = ar
	Q = bw
	Z = aE
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	h = g
	R = bx
ah:
	di = m.G1
	if di == 0 {
		goto ai
	}
	au = R
aj:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	aT = au
al:
	dw = m.G1
	if dw == 0 {
		goto am
	}
	av = aT
an:
	dA = m.G1
	if dA == 0 {
		goto ao
	}
	aw = av
ap:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	aU = aw
ar:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	bD = aU
at:
	bE = bD
au:
	dK = m.G1
	if dK == 0 {
		goto av
	}
	ax = bE
aw:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	aV = h
	aW = ax
e:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	bG = aV
	bS = Z
aA:
	S = bG
	T = aW
	U = f
	V = P
	W = Q
	aa = bS
b:
	dR = m.G1
	if dR == 0 {
		goto aB
	}
	aX = S
	ay = T
	u = U
	az = V
	aA = W
	aG = aa
aC:
	dT = m.G1
	if dT == 0 {
		goto aD
	}
	aB = d
aE:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
	X = aX
aG:
	d7 = m.G1
	if d7 == 0 {
		goto aH
	}
	aC = aB
aI:
	eb = m.G1
	if eb == 0 {
		goto aJ
	}
	aD = aC
aK:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
	aZ = X
aM:
	eg = m.G1
	if eg == 0 {
		goto aN
	}
	bK = aD
aO:
	bL = bK
	a0 = aZ
aP:
	el = m.G1
	if el == 0 {
		goto aQ
	}
	a1 = bL
aR:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
aT:
	a2 = a0
f:
	ep = m.G1
	if ep != 0 {
		goto aU
	}
	bM = 7
aV:
	bN = bM
v:
	eq = m.G1
	if eq == 0 {
		goto aW
	}
aX:
	bO = bN
aY:
	er = m.G1
	if er == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	eB = *(*int64)(unsafe.Add(a, uint32(s)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bY
	L = b7
	d = bZ
	a5 = b0
	B = b1
	C = b2
	x = b3
	t = b4
	a6 = b5
	a3 = eB
	a7 = b6
	goto i
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = p
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = D
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 48
	m.StepsLeft = b
	return 0
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	e = ce
	goto k
l:
	cg = m.G0
	a8 = cg - 16
	m.G0 = a8
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aH = base.B2i32(ci == 0)
	r = ch
	D = a8
	goto m
n:
	if aH == 0 {
		goto a0
	}
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+228))
	J = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	cl = base.B2i32(J != 0)
	if J != 0 {
		S = cl
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	cm = base.B2i32(r == 0)
	if r == 0 {
		S = cm
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cn = base.B2i32(r == ba)
	if r == ba {
		S = cn
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ab = base.B2i32(co == 0)
	Y = J
	goto o
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 != 0 {
		S = a9
		T = B
		U = C
		V = x
		W = t
		aa = a3
		goto b
	}
	goto a1
p:
	if ab != 0 {
		aJ = ab
		ah = B
		aK = C
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(aI)))
	cq = base.B2i32(ac == 0)
	if ac == 0 {
		aJ = aI
		ah = cq
		aK = ac
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	ad = aI
	ae = D + 8
	af = cr
	goto q
r:
	m.StepsLeft = b - 1
	ct = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = d
		j = ad
		k = ae
		l = af
		n = x
		o = t
		q = Y
		p = 0
		goto a
	}
	ag = ct
	goto s
t:
	bc = cv
	goto u
w:
	bd = r + 8
	cx = *(*int32)(unsafe.Add(a, _consts[54]))
	w = bd
	ai = base.B2i32(cx < bd)
	goto x
y:
	if ai != 0 {
		bh = ah
		bi = ai
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	cz = base.B2i32(E == 0)
	if E == 0 {
		bh = cz
		bi = E
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, _consts[55])) = cA
	cB = 28480060
	be = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = be - 1
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[58])) = base.B2i32(be <= aL)
	cC = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(cC) < uint32(w) {
		goto a2
	}
a3:
	cD = 28479692
	cE = *(*int32)(unsafe.Add(a, _consts[60]))
	F = cE + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = F
	bf = *(*int32)(unsafe.Add(a, _consts[61]))
	bg = base.B2i32(uint32(F) <= uint32(bf))
	if uint32(F) <= uint32(bf) {
		ak = F
		al = bg
		f = E
		I = aL
		y = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = F
	ak = F
	al = bg
	f = E
	I = aL
	y = Y
	goto c
g:
	aM = bh
	aN = bi
	K = base.I64_extend_i32_s(w)
	goto z
a2:
	*(*int32)(unsafe.Add(a, _consts[59])) = w
	goto a3
A:
	m.StepsLeft = b - 1
	cG = Fn2194(m, K)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cH = m.G1
	if cH == bj {
		i = d
		j = w
		k = aM
		l = aN
		n = x
		o = t
		q = K
		p = bj
		goto a
	}
	G = cG
	goto B
C:
	if G == 0 {
		a2 = w
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[50]))
	aj = cJ
	goto D
E:
	m.StepsLeft = b - 1
	cL = m.T0[aj].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = d
		j = w
		k = aj
		l = G
		n = x
		o = t
		q = K
		p = 2
		goto a
	}
	aO = cL
	goto F
G:
	cO = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = base.B2i32(uint32(w) <= uint32(cO))
	if aP == 0 {
		goto a4
	}
a5:
	cP = 28479696
	cQ = *(*int32)(unsafe.Add(a, _consts[51]))
	H = aO + cQ
	*(*int32)(unsafe.Add(a, _consts[51])) = H
	bk = *(*int32)(unsafe.Add(a, _consts[62]))
	bl = base.B2i32(uint32(H) <= uint32(bk))
	if uint32(H) <= uint32(bk) {
		ak = H
		al = bl
		f = G
		I = aP
		y = K
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = H
	bm = H
	bn = bl
	bo = aP
	goto H
a4:
	*(*int32)(unsafe.Add(a, _consts[59])) = w
	goto a5
I:
	*(*int64)(unsafe.Add(a, uint32(f+r))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cS + 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bq = 0
	br = base.B2i32(bp == bq)
	if br == bq {
		goto a6
	}
a7:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+228))
	am = cT
	aR = br
	goto J
a6:
	aQ = bp
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = 1
	bs = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if bs != 0 {
		aQ = bs
		goto a8
	}
	goto a7
K:
	m.StepsLeft = b - 1
	Fn2515(m, am, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = d
		j = am
		k = aR
		l = f
		n = I
		o = t
		q = y
		p = 3
		goto a
	}
	goto L
M:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	g = bt
	an = base.B2i32(cX == 0)
	goto N
O:
	if an != 0 {
		bx = an
		P = I
		Q = t
		Z = y
		goto af
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	c0 = *(*int32)(unsafe.Add(a, _consts[63]))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ao = c1 + 48
	N = cZ
	O = c0
	goto P
Q:
	m.StepsLeft = b - 1
	c3 = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, r, ao, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = g
		k = ao
		l = f
		n = N
		o = O
		q = y
		p = 4
		goto a
	}
	A = c3
	goto R
S:
	if A == 0 {
		aX = g
		ay = A
		u = f
		az = N
		aA = O
		aG = y
		goto aC
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[64]))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aS < 0 {
		goto a9
	}
	bR = y
	bu = aS
ba:
	ap = bu
	aq = c6
	aE = bR
	goto T
a9:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a4 = base.I64_div_s(0-base.I64_extend_i32_s(aS)<<10, base.I64_extend_i32_s(c7+c8))
	bP = 1000000000
	if a4 < bP {
		goto bb
	}
	bQ = bP
bc:
	bR = a4
	bu = base.I32_wrap_i64(bQ)
	goto ba
bb:
	bQ = a4
	goto bc
U:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, A, ap)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = d
		j = g
		k = A
		l = f
		n = ap
		o = aq
		q = aE
		p = 5
		goto a
	}
	goto V
W:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ar = bv
	as = base.B2i32(bv == 0)
	goto X
Y:
	if as != 0 {
		bw = as
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, _consts[65]))
	at = dd
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = d
		j = g
		k = A
		l = f
		n = ar
		o = at
		q = aE
		p = 6
		goto a
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = A
	goto ae
ag:
	by = *(*int32)(unsafe.Add(a, uint32(c)+224))
	h = by
	R = base.B2i32(by == 0)
	goto ah
ai:
	if R != 0 {
		aV = h
		aW = R
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(h) < uint32(dj) {
		goto bd
	}
	dk = *(*int32)(unsafe.Add(a, _consts[66]))
	if !(uint32(dk) <= uint32(h)) {
		dl = 28480056
		dm = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, uint32(h))) = dm
		*(*int32)(unsafe.Add(a, _consts[55])) = h
		dn = 28479692
		do = *(*int32)(unsafe.Add(a, _consts[60]))
		bz = 1
		*(*int32)(unsafe.Add(a, _consts[60])) = do - bz
		dp = 28480060
		dq = *(*int32)(unsafe.Add(a, _consts[56]))
		bA = dq + bz
		*(*int32)(unsafe.Add(a, _consts[56])) = bA
		dr = *(*int32)(unsafe.Add(a, _consts[57]))
		bB = base.B2i32(bA < dr)
		*(*int32)(unsafe.Add(a, _consts[58])) = bB
		aV = bB
		aW = R
		goto e
	}
bd:
	ds = *(*int32)(unsafe.Add(a, _consts[50]))
	au = ds
	goto aj
ak:
	m.StepsLeft = b - 1
	du = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = d
		j = h
		k = au
		l = f
		n = P
		o = Q
		q = Z
		p = 7
		goto a
	}
	aT = du
	goto al
am:
	dx = 28479696
	dy = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = dy - aT
	dz = *(*int32)(unsafe.Add(a, _consts[52]))
	av = base.B2i32(dz == 0)
	goto an
ao:
	if av != 0 {
		bE = av
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, _consts[50]))
	aw = dB
	goto ap
aq:
	m.StepsLeft = b - 1
	dD = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = d
		j = h
		k = aw
		l = f
		n = P
		o = Q
		q = Z
		p = 8
		goto a
	}
	aU = dD
	goto ar
as:
	dG = 28479688
	dH = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = dH - aU
	dI = 28479724
	dJ = *(*int32)(unsafe.Add(a, _consts[68]))
	bC = dJ - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = bC
	bD = bC
	goto at
av:
	dL = *(*int32)(unsafe.Add(a, _consts[53]))
	ax = dL
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = d
		j = h
		k = ax
		l = f
		n = P
		o = Q
		q = Z
		p = 9
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f
	aF = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aF
	dP = *(*int32)(unsafe.Add(a, _consts[69]))
	dQ = base.I32_div_u_s(dP, r)
	bF = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bF
	eC = *(*int64)(unsafe.Add(a, uint32(D)+8))
	eD = base.I64_div_s(eC+aF-1, aF)
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(eD)
	bG = bF
	bS = aF
	goto aA
aB:
	eE = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(eE)
	if d < 0 {
		goto be
	}
	bH = d
bf:
	*(*uint16)(unsafe.Add(a, uint32(c)+150)) = uint16(bH)
	bO = 0
	goto aY
be:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+150)))
	bH = dS
	goto bf
aD:
	dU = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(u) < uint32(dU) {
		goto bg
	}
	dV = *(*int32)(unsafe.Add(a, _consts[66]))
	if !(uint32(dV) <= uint32(u)) {
		dW = 28480056
		dX = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, uint32(u))) = dX
		*(*int32)(unsafe.Add(a, _consts[55])) = u
		dY = 28479692
		dZ = *(*int32)(unsafe.Add(a, _consts[60]))
		bI = 1
		*(*int32)(unsafe.Add(a, _consts[60])) = dZ - bI
		d0 = 28480060
		d1 = *(*int32)(unsafe.Add(a, _consts[56]))
		aY = d1 + bI
		*(*int32)(unsafe.Add(a, _consts[56])) = aY
		d2 = *(*int32)(unsafe.Add(a, _consts[57]))
		*(*int32)(unsafe.Add(a, _consts[58])) = base.B2i32(aY < d2)
		a2 = aY
		goto f
	}
bg:
	d3 = *(*int32)(unsafe.Add(a, _consts[50]))
	aB = d3
	goto aE
aF:
	m.StepsLeft = b - 1
	d5 = m.T0[aB].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = aB
		j = aX
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 10
		goto a
	}
	X = d5
	goto aG
aH:
	d8 = 28479696
	d9 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = d9 - X
	ea = *(*int32)(unsafe.Add(a, _consts[52]))
	aC = base.B2i32(ea == 0)
	goto aI
aJ:
	if aC != 0 {
		bL = aC
		a0 = X
		goto aP
	}
	ec = *(*int32)(unsafe.Add(a, _consts[50]))
	aD = ec
	goto aK
aL:
	m.StepsLeft = b - 1
	ee = m.T0[aD].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = aD
		j = X
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 11
		goto a
	}
	aZ = ee
	goto aM
aN:
	eh = 28479688
	ei = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ei - aZ
	ej = 28479724
	ek = *(*int32)(unsafe.Add(a, _consts[68]))
	bJ = ek - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = bJ
	bK = bJ
	goto aO
aQ:
	em = *(*int32)(unsafe.Add(a, _consts[53]))
	a1 = em
	goto aR
aS:
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = a1
		j = a0
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 12
		goto a
	}
	goto aT
aU:
	bM = a2
	goto aV
aW:
	eF = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(eF)
	goto aX
aZ:
	m.G0 = D + 16
	m.StepsLeft = b
	return bO
}
func Fn2657(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cd, ce, cf, cg, ch, w, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var c, d, a5, U, V, W, X, Y, Z, cr, cs, ct, cu, cv, cw, cx int32
	var f, cy, cz, aa, cA, a6, cB, cC, a7, cD, ab, cE, a8, s, a9, ba int32
	var x, bb, F, q, cF, bc, bd, ac, r, e, cG, ad, cH, cI, cJ, be int32
	var cK, bf, bg, bh, ae, cL, bi, cM, cN, aL, cO, cP, af, cQ, cR, ag int32
	var cS, cT, cU, aM, cV, cW, bj, cX, cY, bk, bl, bm, bn, aN, cZ, c0 int32
	var ah, c1, c2, N, G, c3, bo, ai, aO, c4, bp, bq, D, br, aj, c5 int32
	var c6, c7, B, ak, c8, c9, al, da, db, dc, aP, dd, de, df, dg, dh int32
	var bs, bt, bu, am, di, dj, O, dk, dl, dm, bv, bw, bx, aQ, y, dn int32
	var by, an, v, do, bz, ao, H, dp, dq, ap, dr, ds, dt, bA, du, bB int32
	var dv, dw, aq, dx, dy, ar, dz, dA, dB, aR, dC, dD, bC, dE, dF, bD int32
	var bE, bF, bG, aS, dG, dH, as, dI, dJ, bH, aT, dK, bI, at, u, dL int32
	var bJ, au, I, dM, dN, av, dO, dP, dQ, bK, dR, bL, dS, dT, aw, dU int32
	var dV, ax, dW, dX, dY, aU, dZ, d0, bM, d1, d2, bN, bO, bP, bQ, aV int32
	var d3, d4, ay, d5, d6, bR, aW, d7, az, bS, bT, bU, bV, bW, aX, aA int32
	var J, aB, K, L, d8, d9, aC, ea, aD, bX, bY, bZ, b0, E, b1, aE int32
	var eb, ec, ed, C, aF, ee, ef, aG, eg, eh, ei, aY, ej, ek, el, em int32
	var en, b2, b3, b4, aH, eo, ep, P, eq, er, es, b5, aZ, a0, Q, R int32
	var et, S, b6, a1, t, eu, aI, ev, ew, ex, ey, ez, eA, b7, b8, a2 int32
	var eB, eC, eD, T, eE, eF, aJ, eG, eH, aK, eI, eJ, eK, a3, eL, eM int32
	var eN, eO, eP, b9, ca, cb, cc, eQ, eR, a4, eS, eT, eU, g, h, i int32
	var j, k, l, n, o, p, eV, eW, eX, eY, eZ, e0, z, e1, e2, e3 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cW, cX, de, dg, dD, dE, d0, d1, ek, em, eM, eO
	A = 0
	cd = m.G1
	if cd == 2 {
		goto g
	}
	c = l0
	d = l1
	a5 = A
	U = A
	V = A
	W = A
	X = A
	Y = A
	Z = A
h:
	cr = m.G1
	if cr == 2 {
		goto i
	}
	f = A
j:
	cy = m.G1
	if cy == 0 {
		goto k
	}
	aa = a5
l:
	cA = m.G1
	a6 = 0
	if base.B2i32(cA == a6)|base.B2i32(f == a6) != 0 {
		goto m
	}
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	ab = aa
p:
	cE = m.G1
	if cE == 0 {
		goto q
	}
	a8 = Y
	s = Z
r:
	a9 = ab
	ba = U
	x = V
	bb = W
	F = X
	q = a8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto t
	}
	ac = a9
	r = ba
	e = bb
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	ad = ac
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	ae = ad
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	cN = m.G1
	if cN == 0 {
		N = ae
		G = x
		goto b
	}
	aL = ae
c:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	af = aL
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	ag = af
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	aM = ag
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	bl = aM
	bm = x
I:
	bn = bl
	aN = bm
J:
	cZ = m.G1
	if cZ == 0 {
		goto K
	}
	ah = bn
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	N = ah
	G = aN
b:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	ai = N
	aO = r
P:
	c4 = m.G1
	if ai != 0 {
		goto Q
	}
	bp = 1
R:
	if bp != 0 {
		goto S
	}
	bw = ai
	bx = aO
	aQ = G
	y = F
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	an = bw
	v = bx
V:
	do = m.G1
	if do == 0 {
		goto W
	}
	ao = an
	H = aQ
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	ap = ao
Z:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	bA = ap
ab:
	du = m.G1
	if du == 0 {
		goto ac
	}
ad:
	bB = bA
ae:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	aq = bB
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	ar = aq
ai:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	aR = ar
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	bE = aR
	bF = H
am:
	bG = bE
	aS = bF
an:
	dG = m.G1
	if dG == 0 {
		goto ao
	}
	as = bG
ap:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	bH = as
	aT = aS
as:
	dK = m.G1
	if dK == 0 {
		goto at
	}
	at = bH
	u = v
au:
	dL = m.G1
	if dL == 0 {
		goto av
	}
	au = at
	I = aT
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	av = au
ay:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
	bK = av
aA:
	dR = m.G1
	if dR == 0 {
		goto aB
	}
aC:
	bL = bK
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	aw = bL
aF:
	dU = m.G1
	if dU == 0 {
		goto aG
	}
	ax = aw
aH:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 10) != 0 {
		goto aI
	}
	aU = ax
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	bO = aU
	bP = I
aL:
	bQ = bO
	aV = bP
aM:
	d3 = m.G1
	if d3 == 0 {
		goto aN
	}
	ay = bQ
aO:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 11) != 0 {
		goto aP
	}
aQ:
	bR = ay
	aW = aV
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	bU = bR
	bV = q
aT:
	bW = bU
	aX = u
	aA = aW
	J = e
	aB = y
	K = bV
	L = s
aU:
	d8 = m.G1
	if d8 == 0 {
		goto aV
	}
	aC = bW
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	bY = aC
	bZ = aX
aY:
	b0 = bY
	E = bZ
	b1 = aA
	aE = aB
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto a0
	}
	C = b0
	aF = b1
a1:
	ee = m.G1
	if ee == 0 {
		goto a2
	}
	aG = aF
a3:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
	aY = aE
a5:
	ej = m.G1
	if ej == 0 {
		goto a6
	}
	b3 = aG
a7:
	b4 = b3
	aH = aY
a8:
	eo = m.G1
	if eo == 0 {
		goto a9
	}
	P = b4
ba:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 13) != 0 {
		goto bb
	}
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	b5 = E
be:
	aZ = C
	a0 = b5
	Q = P
	R = aH
d:
	et = m.G1
	if et == 0 {
		goto bf
	}
	a1 = aZ
	t = a0
bg:
	eu = m.G1
	if eu == 0 {
		goto bh
	}
	aI = a1
bi:
	ev = m.G1
	if ev == 0 {
		goto bj
	}
	a2 = aI
bk:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 14) != 0 {
		goto bl
	}
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
	T = a2
e:
	eE = m.G1
	if eE == 0 {
		goto bo
	}
	aJ = c
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	aK = aJ
br:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 15) != 0 {
		goto bs
	}
	a3 = T
bt:
	eL = m.G1
	if eL == 0 {
		goto bu
	}
	ca = aK
bv:
	cb = ca
	cc = a3
bw:
	eQ = m.G1
	if eQ == 0 {
		goto bx
	}
	a4 = cb
by:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 16) != 0 {
		goto bz
	}
f:
	eU = m.G1
	if eU == 0 {
		goto bA
	}
bB:
	m.StepsLeft = b
	return
g:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 36
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+24))
	co = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ci
	d = cq
	a5 = cj
	U = ck
	V = cl
	W = cm
	X = co
	Y = cn
	Z = cp
	goto h
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = p
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = o
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 36
	m.StepsLeft = b
	return
i:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	f = cx
	goto j
k:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = cz
	goto l
m:
	m.StepsLeft = b - 1
	Fn2658(m, aa)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = c
		h = aa
		i = U
		j = V
		k = W
		l = X
		n = Y
		o = Z
		p = 0
		goto a
	}
	goto n
o:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	ab = base.B2i32(cD == a7)
	goto p
q:
	if ab != 0 {
		bW = ab
		aX = U
		aA = V
		J = W
		aB = X
		K = Y
		L = Z
		goto aU
	}
	a8 = 0
	s = d + 72
	goto r
t:
	bc = s + q*88
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	ac = base.B2i32(bd == 0)
	r = bd
	e = bc
	goto u
v:
	if ac != 0 {
		N = ac
		G = x
		goto b
	}
	ad = base.B2i32(c == 0)
	goto w
x:
	if ad != 0 {
		aL = ad
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cI) <= uint32(r) {
		goto bC
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(cJ) <= uint32(r) {
		goto bD
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(r) < uint32(cK)) {
		bf = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(r))) = bf
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = r
		N = bf
		G = x
		goto b
	}
bC:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bh = base.B2i32(bg == 0)
	if bg == 0 {
		aL = bh
		goto c
	}
	ae = bh
	goto y
bD:
	be = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = r
	N = be
	G = x
	goto b
z:
	m.StepsLeft = b - 1
	Fn2185(m, c, r)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cM = m.G1
	if cM == bi {
		g = c
		h = ae
		i = r
		j = x
		k = e
		l = F
		n = q
		o = s
		p = bi
		goto a
	}
	goto A
B:
	cP = *(*int32)(unsafe.Add(a, _consts[52]))
	af = base.B2i32(cP == 0)
	goto C
D:
	if af != 0 {
		bn = af
		aN = x
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = cR
	goto E
F:
	m.StepsLeft = b - 1
	cT = m.T0[ag].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = c
		h = ag
		i = r
		j = x
		k = e
		l = F
		n = q
		o = s
		p = 2
		goto a
	}
	aM = cT
	goto G
H:
	cW = 28479688
	bj = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = bj - aM
	cX = 28479724
	cY = *(*int32)(unsafe.Add(a, _consts[68]))
	bk = cY - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = bk
	bl = bk
	bm = bj
	goto I
K:
	c0 = *(*int32)(unsafe.Add(a, _consts[53]))
	ah = c0
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = c
		h = ah
		i = r
		j = aN
		k = e
		l = F
		n = q
		o = s
		p = 3
		goto a
	}
	goto N
O:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ai = base.B2i32(bo == 0)
	aO = bo
	goto P
Q:
	bp = c4
	goto R
S:
	bq = ai
	D = aO
	br = G
	aj = F
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto bF
	}
	B = bq
	ak = br
bG:
	c8 = m.G1
	if c8 == 0 {
		goto bH
	}
	al = ak
bI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 4) != 0 {
		goto bJ
	}
	aP = aj
bK:
	dd = m.G1
	if dd == 0 {
		goto bL
	}
	bt = al
bM:
	bu = bt
	am = aP
bN:
	di = m.G1
	if di == 0 {
		goto bO
	}
	O = bu
bP:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 5) != 0 {
		goto bQ
	}
bR:
	dm = m.G1
	if dm == 0 {
		goto bS
	}
	bv = D
bT:
	bw = B
	bx = bv
	aQ = O
	y = am
	goto T
bF:
	c6 = *(*int32)(unsafe.Add(a, _consts[52]))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	B = c7
	ak = base.B2i32(c6 == 0)
	goto bG
bH:
	if ak != 0 {
		bu = ak
		am = aj
		goto bN
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[50]))
	al = c9
	goto bI
bJ:
	m.StepsLeft = b - 1
	db = m.T0[al].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = c
		h = B
		i = D
		j = al
		k = e
		l = aj
		n = q
		o = s
		p = 4
		goto a
	}
	aP = db
	goto bK
bL:
	de = 28479688
	df = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = df - aP
	dg = 28479724
	dh = *(*int32)(unsafe.Add(a, _consts[68]))
	bs = dh - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = bs
	bt = bs
	goto bM
bO:
	dj = *(*int32)(unsafe.Add(a, _consts[53]))
	O = dj
	goto bP
bQ:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = c
		h = B
		i = D
		j = O
		k = e
		l = am
		n = q
		o = s
		p = 5
		goto a
	}
	goto bR
bS:
	if B != 0 {
		bq = B
		D = B
		br = O
		aj = am
		goto bE
	}
	bv = B
	goto bT
U:
	by = *(*int32)(unsafe.Add(a, uint32(e)+48))
	an = base.B2i32(by == 0)
	v = by
	goto V
W:
	if an != 0 {
		bH = an
		aT = aQ
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = bz
	H = base.B2i32(bz == 0)
	goto X
Y:
	if H != 0 {
		bB = ao
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = dq
	goto Z
aa:
	m.StepsLeft = b - 1
	ds = m.T0[ap].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = ap
		i = v
		j = H
		k = e
		l = y
		n = q
		o = s
		p = 6
		goto a
	}
	bA = ds
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto ad
af:
	dw = *(*int32)(unsafe.Add(a, _consts[52]))
	aq = base.B2i32(dw == 0)
	goto ag
ah:
	if aq != 0 {
		bG = aq
		aS = H
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, _consts[50]))
	ar = dy
	goto ai
aj:
	m.StepsLeft = b - 1
	dA = m.T0[ar].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = c
		h = ar
		i = v
		j = H
		k = e
		l = y
		n = q
		o = s
		p = 7
		goto a
	}
	aR = dA
	goto ak
al:
	dD = 28479688
	bC = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = bC - aR
	dE = 28479724
	dF = *(*int32)(unsafe.Add(a, _consts[68]))
	bD = dF - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = bD
	bE = bD
	bF = bC
	goto am
ao:
	dH = *(*int32)(unsafe.Add(a, _consts[53]))
	as = dH
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = c
		h = as
		i = v
		j = aS
		k = e
		l = y
		n = q
		o = s
		p = 8
		goto a
	}
	goto ar
at:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+64))
	at = base.B2i32(bI == 0)
	u = bI
	goto au
av:
	if at != 0 {
		bR = at
		aW = aT
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	au = bJ
	I = base.B2i32(bJ == 0)
	goto aw
ax:
	if I != 0 {
		bL = au
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = dN
	goto ay
az:
	m.StepsLeft = b - 1
	dP = m.T0[av].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = c
		h = av
		i = u
		j = I
		k = e
		l = y
		n = q
		o = s
		p = 9
		goto a
	}
	bK = dP
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto aC
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[52]))
	aw = base.B2i32(dT == 0)
	goto aF
aG:
	if aw != 0 {
		bQ = aw
		aV = I
		goto aM
	}
	dV = *(*int32)(unsafe.Add(a, _consts[50]))
	ax = dV
	goto aH
aI:
	m.StepsLeft = b - 1
	dX = m.T0[ax].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = c
		h = ax
		i = u
		j = I
		k = e
		l = y
		n = q
		o = s
		p = 10
		goto a
	}
	aU = dX
	goto aJ
aK:
	d0 = 28479688
	bM = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = bM - aU
	d1 = 28479724
	d2 = *(*int32)(unsafe.Add(a, _consts[68]))
	bN = d2 - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = bN
	bO = bN
	bP = bM
	goto aL
aN:
	d4 = *(*int32)(unsafe.Add(a, _consts[53]))
	ay = d4
	goto aO
aP:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		g = c
		h = ay
		i = u
		j = aV
		k = e
		l = y
		n = q
		o = s
		p = 11
		goto a
	}
	goto aQ
aS:
	base.MemoryFill(m, e, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	az = q + 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	bT = base.B2i32(uint32(az) < uint32(bS))
	if uint32(az) < uint32(bS) {
		a9 = bT
		ba = u
		x = aW
		bb = e
		F = y
		q = az
		goto s
	}
	bU = bT
	bV = az
	goto aT
aV:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aC = d9
	goto aW
aX:
	if aC != 0 {
		aZ = aC
		a0 = aX
		Q = aA
		R = aB
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bX = base.B2i32(aD == 0)
	if aD == 0 {
		aZ = bX
		a0 = aD
		Q = aA
		R = aB
		goto d
	}
	bY = bX
	bZ = aD
	goto aY
a0:
	ec = *(*int32)(unsafe.Add(a, _consts[52]))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+4))
	C = ed
	aF = base.B2i32(ec == 0)
	goto a1
a2:
	if aF != 0 {
		b4 = aF
		aH = aE
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, _consts[50]))
	aG = ef
	goto a3
a4:
	m.StepsLeft = b - 1
	eh = m.T0[aG].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = c
		h = C
		i = E
		j = aG
		k = J
		l = aE
		n = K
		o = L
		p = 12
		goto a
	}
	aY = eh
	goto a5
a6:
	ek = 28479688
	el = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = el - aY
	em = 28479724
	en = *(*int32)(unsafe.Add(a, _consts[68]))
	b2 = en - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = b2
	b3 = b2
	goto a7
a9:
	ep = *(*int32)(unsafe.Add(a, _consts[53]))
	P = ep
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = c
		h = C
		i = E
		j = P
		k = J
		l = aH
		n = K
		o = L
		p = 13
		goto a
	}
	goto bc
bd:
	if C != 0 {
		b0 = C
		E = C
		b1 = P
		aE = aH
		goto aZ
	}
	b5 = C
	goto be
bf:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = base.B2i32(b6 == S)
	t = b6
	goto bg
bh:
	if a1 != 0 {
		goto f
	}
	aI = base.B2i32(c == 0)
	goto bi
bj:
	if aI != 0 {
		T = aI
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ew) <= uint32(t) {
		goto bU
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ex) <= uint32(t) {
		goto bV
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(t) < uint32(ez)) {
		eA = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(t))) = eA
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
		m.StepsLeft = b
		return
	}
bU:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	b8 = base.B2i32(b7 == 0)
	if b7 == 0 {
		T = b8
		goto e
	}
	a2 = b8
	goto bk
bV:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(t))) = ey
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b
	return
bl:
	m.StepsLeft = b - 1
	Fn2185(m, c, t)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = c
		h = a2
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 14
		goto a
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b
	return
bo:
	eF = *(*int32)(unsafe.Add(a, _consts[52]))
	aJ = base.B2i32(eF == 0)
	goto bp
bq:
	if aJ != 0 {
		cb = aJ
		cc = T
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, _consts[50]))
	aK = eH
	goto br
bs:
	m.StepsLeft = b - 1
	eJ = m.T0[aK].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		g = aK
		h = T
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 15
		goto a
	}
	a3 = eJ
	goto bt
bu:
	eM = 28479688
	eN = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = eN - a3
	eO = 28479724
	eP = *(*int32)(unsafe.Add(a, _consts[68]))
	b9 = eP - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = b9
	ca = b9
	goto bv
bx:
	eR = *(*int32)(unsafe.Add(a, _consts[53]))
	a4 = eR
	goto by
bz:
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = a4
		h = cc
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 16
		goto a
	}
	goto f
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto bB
}
func Fn2755(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, c2, c3, c4, c5, c6, e, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, G, a8, bN, bO, bP, bQ, bR, al, am int32
	var bS, bT, bU, bV, N, bW, o, dn, do, dp, dq, dr, ds, dt, p, du int32
	var dv, bX, bY, bZ, b0, dw, b1, dx, b2, b3, aw, b, a9, I, k, h int32
	var i, l, n, an, dy, dz, dA, b4, b5, ba, ax, J, dB, ay, az, dC int32
	var b6, dD, dE, aA, O, dF, dG, bb, dH, dI, b7, aB, d, K, dJ, aC int32
	var aD, dK, b8, dL, dM, ao, W, dN, bc, aE, b9, ca, cb, dO, cc, bd int32
	var aF, r, ap, dP, aG, aH, dQ, dR, dS, aI, aq, dT, dU, dV, cd, aJ int32
	var s, P, dW, aK, dX, aL, aM, dY, dZ, d0, be, bf, d1, ce, d2, d3 int32
	var cf, cg, X, aN, bg, d4, aO, aP, d5, d6, d7, bh, bi, d8, bj, ch int32
	var ci, bk, cj, ck, cl, bl, bm, cm, Y, aQ, d9, cn, co, aR, aS, bn int32
	var bo, ea, eb, ec, ar, Q, R, bp, bq, S, as, ed, br, bs, cp, at int32
	var ee, ef, aT, cq, bt, cr, eg, cs, bu, Z, aa, ab, ac, j, ad, ae int32
	var H, af, eh, ei, ct, ej, cu, cv, ag, cw, cx, ah, bv, au, av, cy int32
	var cz, cA, ai, aU, ek, cB, el, cC, bw, T, aV, em, aW, aX, en, eo int32
	var ep, aj, aY, eq, er, aZ, U, es, et, eu, L, ev, cD, V, a0, ew int32
	var a1, a2, ex, ey, ez, bx, a3, eA, cE, by, eB, cF, cG, cH, bz, cI int32
	var bA, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, eC int32
	var eD, a4, bB, bC, ak, bD, bE, bF, bG, bH, bI, bJ, bK, eE, cX, eF int32
	var cY, eG, bL, bM, a5, eH, a6, eI, eJ, eK, cZ, eL, a7, c0, eM, c1 int32
	var q, eN, t, u, v, w, x, y, z, A, B, C, D, E, F, eO int32
	var eP, eQ, eR, eS, eT, f, eU, eV, eW int32
	g = 0
	c2 = m.G1
	if c2 == 2 {
		goto f
	}
	G = l0
	a8 = l1
	bN = g
	bO = g
	bP = g
	bQ = g
	bR = g
	al = g
	am = g
	bS = g
	bT = g
	bU = g
	bV = g
	N = g
	bW = g
	o = g
g:
	dn = m.G1
	if dn == 2 {
		goto h
	}
	p = g
i:
	du = m.G1
	if du == 0 {
		goto j
	}
	aw = a8
	b = bN
	a9 = bO
	I = bP
	k = bQ
	h = bR
	i = bS
	l = bT
	n = bU
	an = bW
k:
	dy = m.G1
	if dy == 0 {
		goto l
	}
	ba = aw
	ax = a9
	J = bV
m:
	dB = m.G1
	if dB == 0 {
		goto n
	}
	ay = G
	az = ba
o:
	dC = m.G1
	b6 = 0
	if base.B2i32(dC == b6)|base.B2i32(p == b6) != 0 {
		goto p
	}
q:
	dE = m.G1
	if dE == 0 {
		q = az
		goto a
	}
	aA = ay
	O = az
r:
	dF = m.G1
	if dF == 0 {
		goto s
	}
	aB = ax
	d = al
	K = am
t:
	dJ = m.G1
	if dJ == 0 {
		goto u
	}
	aC = aA
	aD = O
v:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
x:
	dM = m.G1
	if dM == 0 {
		q = aD
		goto a
	}
	ao = aC
	W = aD
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
	bd = aB
	aF = I
	r = J
	ap = N
A:
	dP = m.G1
	if dP == 0 {
		goto B
	}
	aG = ao
	aH = W
C:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
E:
	dS = m.G1
	if dS == 0 {
		q = aH
		goto a
	}
	aI = aG
	aq = aH
F:
	dT = m.G1
	if dT == 0 {
		goto G
	}
	aJ = bd
	s = aF
	P = K
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	aK = aJ
J:
	dX = m.G1
	if dX == 0 {
		goto K
	}
	aL = aI
	aM = aq
L:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(p == 3) != 0 {
		goto M
	}
N:
	d0 = m.G1
	if d0 == 0 {
		q = aM
		goto a
	}
	be = aL
	bf = aM
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
	X = aK
	aN = h
	bg = ap
Q:
	d4 = m.G1
	if d4 == 0 {
		goto R
	}
	aO = be
	aP = bf
S:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(p == 4) != 0 {
		goto T
	}
U:
	d7 = m.G1
	if d7 == 0 {
		q = aP
		goto a
	}
	bh = aO
	bi = aP
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	bl = bh
	bm = bi
	cm = X
	Y = aN
	aQ = bg
X:
	d9 = m.G1
	if d9 == 0 {
		goto Y
	}
	aR = bl
	aS = bm
	bn = cm
	bo = s
Z:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(p == 5) != 0 {
		goto aa
	}
ab:
	ec = m.G1
	if ec == 0 {
		q = aS
		goto a
	}
	ar = aR
	Q = aS
	R = bn
	bp = bo
	bq = Y
	S = P
	as = aQ
d:
	ed = m.G1
	if ed == 0 {
		goto ac
	}
	Z = ar
	aa = Q
	ab = R
	ac = bp
	j = bq
	ad = d
	ae = S
	H = r
	af = as
c:
	eh = m.G1
	if eh == 0 {
		goto ad
	}
	cv = aa
	ag = ab
	cw = ac
	cx = ad
	ah = af
ae:
	bv = Z
	au = cv
	av = cw
	cy = k
	cz = cx
	cA = ae
	ai = n
	aU = o
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = m.G1
	if ek == 0 {
		goto ag
	}
	bw = cy
	T = cz
	aV = cA
ah:
	em = m.G1
	if em == 0 {
		goto ai
	}
	aW = bv
	aX = au
aj:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 6) != 0 {
		goto ak
	}
al:
	ep = m.G1
	if ep == 0 {
		q = aX
		goto a
	}
	aj = aW
	aY = aX
am:
	eq = m.G1
	if eq == 0 {
		goto an
	}
	aZ = bw
	U = aV
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(p == 7) != 0 {
		goto ap
	}
	L = aZ
aq:
	ev = m.G1
	if ev == 0 {
		goto ar
	}
	V = av
	a0 = aU
as:
	ew = m.G1
	if ew == 0 {
		goto at
	}
	a1 = aj
	a2 = aY
au:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(p == 8) != 0 {
		goto av
	}
aw:
	ez = m.G1
	if ez == 0 {
		q = a2
		goto a
	}
	bx = a1
	a3 = a2
ax:
	eA = m.G1
	if eA == 0 {
		goto ay
	}
	cJ = a3
	cK = T
	cL = ai
	cM = a0
az:
	cN = bx
	cO = cJ
	cP = ag
	cQ = V
	cR = L
	cS = cK
	cT = U
	cU = cL
	cV = ah
	cW = cM
aA:
	eC = m.G1
	if eC == 0 {
		goto aB
	}
aC:
	a4 = cN
	bB = cO
	bC = cP
	ak = cQ
	bD = cR
	bE = j
	bF = cS
	bG = cT
	bH = cU
	bI = H
	bJ = cV
	bK = cW
e:
	eE = m.G1
	if eE == 0 {
		goto aD
	}
	bL = a4
	bM = bB
	a5 = bD
aE:
	eH = m.G1
	if eH == 0 {
		goto aF
	}
	a6 = bM
aG:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(p == 9) != 0 {
		goto aH
	}
aI:
	eK = m.G1
	if eK == 0 {
		q = a6
		goto a
	}
	cZ = a6
aJ:
	eL = m.G1
	if eL == 0 {
		goto aK
	}
	c1 = cZ
aL:
	q = c1
a:
	eN = m.G1
	if eN == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + -64
	c6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	df = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	di = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = c7
	a8 = dm
	bN = c8
	bO = c9
	bP = da
	bQ = db
	bR = dc
	al = de
	am = dd
	bS = df
	bT = dg
	bU = dh
	bV = di
	N = dj
	bW = dk
	o = dl
	goto g
b:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = F
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = E
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - -64
	m.StepsLeft = c
	return 0
h:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	p = dt
	goto i
j:
	dv = m.G0
	bX = dv - 144
	m.G0 = bX
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(G)+18)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(G)+24)))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	b2 = b1 + dx
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+7)))
	aw = base.B2i32(b3 <= a8)
	b = bX
	a9 = b3
	I = b0
	k = bY
	h = dw
	i = b1
	l = b2
	n = bZ
	an = bY + bZ<<1
	goto k
l:
	if aw != 0 {
		dz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
		dA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
		b4 = dz | dA<<8
		b5 = h - 4
		ba = b4
		ax = base.B2i32(b4 <= b5)
		J = b5
		goto m
	}
	Z = G
	aa = aw
	ab = a9
	ac = I
	j = h
	ad = al
	ae = am
	H = h - 4
	af = N
	goto c
n:
	if ax != 0 {
		aA = G
		O = ba
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 75806
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25227700
	ay = b + 48
	az = 11
	goto o
p:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, ay)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		t = ay
		u = az
		v = ax
		w = I
		x = k
		y = h
		z = al
		A = am
		B = n
		C = J
		D = N
		E = o
		F = 0
		goto b
	}
	goto q
s:
	dG = base.B2i32(O == 0)
	if O == 0 {
		Z = aA
		aa = O
		ab = dG
		ac = I
		j = h
		ad = al
		ae = am
		H = J
		af = N
		goto c
	}
	bb = O + i
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	b7 = dH<<8 | dI
	aB = base.B2i32(uint32(b7) <= uint32(J))
	d = b7
	K = bb
	goto t
u:
	if aB != 0 {
		ao = aA
		W = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 75809
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25227700
	aC = b - -64
	aD = 11
	goto v
w:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aC)
	a = m.M
	c = m.StepsLeft
	b8 = 1
	dL = m.G1
	if dL == b8 {
		t = aC
		u = aD
		v = aB
		w = I
		x = k
		y = h
		z = d
		A = K
		B = n
		C = J
		D = N
		E = o
		F = b8
		goto b
	}
	goto x
z:
	if d != 0 {
		goto aN
	}
	ca = N
aO:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cc = cb | dO<<8
	bd = cb
	aF = base.B2i32(uint32(cc) < uint32(W))
	r = cc
	ap = ca
	goto A
aN:
	bc = d + i
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if aE != 0 {
		Z = ao
		aa = W
		ab = bc
		ac = I
		j = h
		ad = d
		ae = K
		H = J
		af = aE
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+1)))
	if b9 != 0 {
		Z = ao
		aa = W
		ab = b9
		ac = I
		j = h
		ad = d
		ae = K
		H = J
		af = aE
		goto c
	}
	ca = aE
	goto aO
B:
	if aF != 0 {
		aI = ao
		aq = W
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 75817
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25227700
	aG = b + 128
	aH = 11
	goto C
D:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aG)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		t = aG
		u = aH
		v = bd
		w = aF
		x = k
		y = h
		z = d
		A = K
		B = n
		C = r
		D = ap
		E = o
		F = 2
		goto b
	}
	goto E
G:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cd = dU | dV<<8
	aJ = base.B2i32(d == 0)
	s = cd + aq
	P = cd
	goto H
I:
	if aJ != 0 {
		bl = aI
		bm = aq
		cm = aJ
		Y = h
		aQ = ap
		goto X
	}
	aK = base.B2i32(uint32(s) <= uint32(d))
	goto J
K:
	if aK != 0 {
		be = aI
		bf = aq
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 75820
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25227700
	aL = b + 96
	aM = 11
	goto L
M:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aL)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		t = aL
		u = aM
		v = aK
		w = s
		x = k
		y = h
		z = d
		A = P
		B = n
		C = r
		D = ap
		E = o
		F = 3
		goto b
	}
	goto N
P:
	ce = d + i
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+2)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+3)))
	cf = d2<<8 | d3
	cg = d + cf
	X = cf
	aN = base.B2i32(cg <= h)
	bg = cg
	goto Q
R:
	if aN != 0 {
		bh = be
		bi = bf
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 75822
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25227700
	aO = b + 112
	aP = 11
	goto S
T:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aO)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		t = aO
		u = aP
		v = X
		w = s
		x = k
		y = aN
		z = d
		A = P
		B = n
		C = r
		D = bg
		E = o
		F = 4
		goto b
	}
	goto U
W:
	bj = d - s
	ch = 0
	ci = base.B2i32(bj == ch)
	if ci == ch {
		goto aP
	}
	ck = s
	cl = ci
aQ:
	ar = bh
	Q = bi
	R = X
	bp = ck
	bq = bj
	S = X + P
	as = cl
	goto d
aP:
	bk = s + i
	cj = X + bk
	base.MemoryCopy(m, cj, bk, bj)
	ck = bk
	cl = cj
	goto aQ
Y:
	cn = 0
	co = base.B2i32(s <= Y)
	if s <= Y {
		ar = bl
		Q = bm
		R = cn
		bp = co
		bq = Y
		S = P
		as = aQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 75826
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25227700
	aR = b + 80
	aS = 11
	bn = cn
	bo = co
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aR)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		t = aR
		u = aS
		v = bn
		w = bo
		x = k
		y = Y
		z = d
		A = P
		B = n
		C = r
		D = aQ
		E = o
		F = 5
		goto b
	}
	goto ab
ac:
	br = S + r
	bs = Q - r
	if bs != 0 {
		goto aR
	}
aS:
	if n == 0 {
		a4 = ar
		bB = Q
		bC = R
		ak = br
		bD = k
		bE = bs
		bF = d
		bG = S
		bH = n
		bI = r
		bJ = as
		bK = o
		goto e
	}
	cp = i + an
	at = k + i
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	aT = ee | ef<<8
	if uint32(Q) <= uint32(aT) {
		goto aU
	}
	cq = S
aV:
	bt = aT + cq
	cr = 8
	eg = bt<<(uint(cr)%32) | int32(uint32(bt&65280)>>(uint(cr)%32))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(eg)
	cs = bt
aW:
	bu = at + 2
	if uint32(bu) < uint32(cp) {
		at = bu
		goto aT
	}
	a4 = ar
	bB = Q
	bC = R
	ak = br
	bD = bu
	bE = aT
	bF = d
	bG = S
	bH = cs
	bI = cp
	bJ = as
	bK = o
	goto e
aR:
	base.MemoryCopy(m, br+i, i+r, bs)
	goto aS
aU:
	if uint32(d) <= uint32(aT) {
		cs = R
		goto aW
	}
	cq = R
	goto aV
ad:
	if n == 0 {
		goto aX
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	cu = *(*int32)(unsafe.Add(a, uint32(ej)+224))
	if j != 0 {
		goto aY
	}
aZ:
	cv = k + i
	ag = cu
	cw = j
	cx = ct
	ah = ei<<8 | ct
	goto ae
aX:
	cN = Z
	cO = aa
	cP = ab
	cQ = j
	cR = k
	cS = ad
	cT = ae
	cU = n
	cV = af
	cW = o
	goto aA
aY:
	base.MemoryCopy(m, cu, i, j)
	goto aZ
ag:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cC = cB | el<<8
	bw = cB
	T = cC
	aV = base.B2i32(cC <= H)
	goto ah
ai:
	if aV != 0 {
		aj = bv
		aY = au
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75859
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25227700
	aW = b + 16
	aX = 11
	goto aj
ak:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aW)
	a = m.M
	c = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		t = aW
		u = aX
		v = ag
		w = av
		x = bw
		y = j
		z = T
		A = aV
		B = ai
		C = H
		D = ah
		E = aU
		F = 6
		goto b
	}
	goto al
an:
	er = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	aZ = er
	U = ag + T
	goto ao
ap:
	m.StepsLeft = c - 1
	et = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, aj, U)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		t = aj
		u = aY
		v = ag
		w = av
		x = aZ
		y = j
		z = T
		A = U
		B = ai
		C = H
		D = ah
		E = aU
		F = 7
		goto b
	}
	L = et
	goto aq
ar:
	cD = av - L
	V = cD
	a0 = base.B2i32(cD < ah)
	goto as
at:
	if base.B2i32(a0 == 0)&base.B2i32(L+T <= j) != 0 {
		bx = aj
		a3 = aY
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75865
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25227700
	a1 = b + 32
	a2 = 11
	goto au
av:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, a1)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		t = a1
		u = a2
		v = ag
		w = V
		x = L
		y = j
		z = T
		A = U
		B = ai
		C = H
		D = ah
		E = a0
		F = 8
		goto b
	}
	goto aw
ay:
	cE = 8
	by = int32(uint32(V&65280) >> (uint(cE) % 32))
	eB = by | V<<(uint(cE)%32)
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(eB)
	cF = 0
	cG = base.B2i32(L == cF)
	if cG == cF {
		goto a0
	}
	bz = cG
a1:
	cI = a3 + 2
	bA = ai - 1
	if bA != 0 {
		bv = bx
		au = cI
		av = V
		cy = L
		cz = bz
		cA = U
		ai = bA
		aU = by
		goto af
	}
	cJ = cI
	cK = bz
	cL = bA
	cM = by
	goto az
a0:
	cH = V + i
	base.MemoryCopy(m, cH, U, L)
	bz = cH
	goto a1
aB:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(eD)
	goto aC
aD:
	cX = ak - an
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	cY = cX + eF
	eG = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	bL = base.B2i32(cY == eG)
	bM = cY
	a5 = cX
	goto aE
aF:
	if bL != 0 {
		cZ = bM
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75879
	*(*int32)(unsafe.Add(a, uint32(b))) = 25227700
	a6 = 11
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, b)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		t = bL
		u = a6
		v = bC
		w = ak
		x = a5
		y = bE
		z = bF
		A = bG
		B = bH
		C = bI
		D = bJ
		E = bK
		F = 9
		goto b
	}
	goto aI
aK:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+1)) = uint16(a7)
	c0 = 8
	eM = ak<<(uint(c0)%32) | int32(uint32(ak&65280)>>(uint(c0)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(eM)
	if a5 == a7 {
		q = a7
		goto a
	}
	base.MemoryFill(m, i+an, int32(0), a5)
	c1 = a7
	goto aL
aM:
	m.G0 = b + 144
	m.StepsLeft = c
	return q
}
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dB, dC, dD, dE, dF, v, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, d, y, b6, bd, be, q, b7, bf, aj, H, I, dR, dS, dT int32
	var dU, dV, dW, dX, e, dY, dZ, w, bg, d0, ak, c, d1, d2, b8, d3 int32
	var J, al, K, d4, b9, ca, d5, d6, d7, d8, d9, am, ea, eb, ec, ed int32
	var bh, bi, an, cb, ee, ef, eg, eh, ei, ej, ek, cc, el, em, bj, bk int32
	var en, cd, eo, ep, eq, er, es, et, eu, ev, ao, ew, ex, ey, ez, eA int32
	var ce, cf, cg, ch, ci, cj, L, ck, cl, ap, eB, eC, aq, G, eD, cm int32
	var eE, eF, eG, eH, eI, ar, eJ, eK, eL, eM, bl, bm, as, cn, eN, eO int32
	var eP, eQ, eR, eS, eT, co, eU, eV, bn, bo, eW, cp, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, at, e5, e6, e7, cq, e8, e9, cr, au, cs, ct, bp int32
	var bq, br, fa, cu, cv, bs, bt, fb, fc, av, aw, fd, cw, fe, ff, fg int32
	var fh, fi, ax, fj, fk, fl, fm, bu, bv, ay, cx, fn, fo, fp, fq, fr int32
	var fs, ft, cy, fu, fv, bw, bx, fw, cz, fx, fy, fz, fA, fB, fC, fD int32
	var fE, az, fF, fG, fH, fI, fJ, cA, by, bz, bA, f, fK, cB, fL, cC int32
	var fM, N, aA, aB, bB, r, fN, cD, O, aC, fO, P, fP, fQ, fR, fS int32
	var fT, fU, aD, fV, fW, fX, B, bC, aE, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, cE, f7, f8, Q, f9, cF, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, aF, gj, gk, gl, gm, gn, bD, gp, gq, bE, cG, cH, cI, cJ, cK int32
	var gr, gs, gt, gu, cL, cM, cN, cO, R, aG, bF, S, gv, aH, gw, cP int32
	var T, aI, gx, U, gy, gz, gA, gB, gC, gD, aJ, gE, gF, gG, C, bG int32
	var aK, gH, gI, gJ, gK, gL, gM, gN, gO, gP, cQ, gQ, gR, V, gS, cR int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, aL, g2, g3, g4, g5, g6, bH int32
	var g7, cS, bI, cT, cU, cV, cW, g8, g9, ha, cX, cY, cZ, aM, bJ, c0 int32
	var t, hb, c1, W, u, hc, X, hd, he, hf, hg, hh, hi, aN, hj, hk int32
	var hl, D, bK, aO, hm, hn, ho, hp, hq, hr, hs, ht, hu, c2, hv, hw int32
	var Y, hx, c3, hy, hz, hA, hB, hC, hD, hE, hF, hG, aP, hH, hI, hJ int32
	var hK, hL, bL, hM, c4, c5, hN, c6, c7, c8, c9, hO, da, aQ, aR, hP int32
	var aS, bM, db, hQ, hR, dc, aT, bN, hS, bO, hT, hU, hV, hW, hX, aU int32
	var hY, hZ, h0, s, dd, de, h1, h2, h3, h4, h5, h6, h7, aV, h8, df int32
	var Z, aW, h9, dg, ia, dh, ib, ic, bP, id, bQ, ie, ig, di, ih, dj int32
	var A, ii, ij, ik, dk, il, im, in, io, ip, dl, dm, iq, ir, is, bR int32
	var bS, it, iu, iv, iw, ix, iy, aX, iz, iA, iB, bT, iC, dn, aY, aa int32
	var iD, ab, iE, iF, iG, aZ, iH, iI, a0, ac, iJ, do, iK, iL, iM, a1 int32
	var iN, iO, ad, iP, iQ, a2, iR, iS, a3, iT, iU, iV, ae, iW, iX, iY int32
	var a4, af, iZ, i0, i1, E, i2, i3, a5, i4, i5, i6, bU, i7, i8, i9 int32
	var bV, ja, jb, jc, bW, jd, dp, a6, bX, je, jf, a7, jg, jh, ji, ag int32
	var jj, a8, a9, ba, jk, jl, jm, bb, jn, jo, jp, jq, bY, jr, dq, dr int32
	var bZ, js, b0, z, b1, jt, ds, ah, ai, ju, g, h, i, j, k, l int32
	var n, o, p, jv, jw, jx, jy, jz, jA, x, jB, jC, jD int32
	var jE, jF, jG, dt, b2, jH, jI, du, b3, jJ, jK, jL, dv, b4, jM, dw int64
	var jN, bc, dx, dy, dz, dA, b5 int64
	_, _ = i8, jb
	F = 0
	dB = m.G1
	if dB == 2 {
		goto p
	}
	d = l0
	y = l1
	b6 = l2
	bd = l3
	be = l4
	q = l5
	b7 = F
	bf = F
	aj = F
	H = F
	I = F
q:
	dR = m.G1
	if dR == 2 {
		goto r
	}
	e = F
s:
	dY = m.G1
	if dY == 0 {
		goto t
	}
	ak = b6
	c = b7
u:
	d1 = m.G1
	if d1 == 0 {
		goto v
	}
	J = ak
	al = bd
	K = bf
w:
	d4 = m.G1
	b9 = 0
	if base.B2i32(d4 == b9)|base.B2i32(e == b9) != 0 {
		goto x
	}
y:
	eA = m.G1
	if eA == 0 {
		goto z
	}
	ch = J
	ci = al
	cj = aj
A:
	L = ch
	ck = ci
	cl = K
	ap = cj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto C
	}
	aq = ck
	G = cl
D:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	bp = L
	bq = aq
	br = ap
H:
	fa = m.G1
	if fa == 0 {
		by = bp
		bz = bq
		bA = G
		f = br
		goto g
	}
	cu = bp
	cv = bq
	bs = G
	bt = br
I:
	fb = m.G1
	if fb == 0 {
		goto J
	}
	av = cu
	aw = cv
K:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
M:
	fJ = m.G1
	if fJ != 0 {
		goto N
	}
	cA = 1
O:
	by = av
	bz = aw
	bA = bs
	f = cA
g:
	fK = m.G1
	if fK == 0 {
		goto P
	}
	N = by
	aA = bz
	aB = bA
	bB = H
	r = I
Q:
	fN = m.G1
	if fN == 0 {
		goto R
	}
	O = aA
	aC = bB
S:
	fO = m.G1
	if fO == 0 {
		goto T
	}
	P = N
U:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	gn = m.G1
	if gn == 0 {
		cJ = P
		cK = O
		goto X
	}
	bD = P
Y:
	gp = m.G1
	if gp == 0 {
		goto Z
	}
	cH = bD
	cI = O
aa:
	cJ = cH
	cK = cI
X:
	gr = m.G1
	if gr == 0 {
		goto ab
	}
	cL = cJ
	cM = cK
	cN = aB
	cO = aC
ac:
	R = cL
	aG = cM
	bF = cN
	S = cO
ad:
	gv = m.G1
	if gv != 0 {
		goto ae
	}
	aH = base.B2i32(uint32(bF&255) < 64)
af:
	gw = m.G1
	if gw == 0 {
		goto ag
	}
	T = aG
	aI = aH
ah:
	gx = m.G1
	if gx == 0 {
		goto ai
	}
	U = R
aj:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 4) != 0 {
		goto ak
	}
al:
	g6 = m.G1
	if g6 == 0 {
		cV = U
		cW = T
		goto am
	}
	bH = U
an:
	g7 = m.G1
	if g7 == 0 {
		goto ao
	}
	cT = bH
	cU = T
ap:
	cV = cT
	cW = cU
am:
	g8 = m.G1
	if g8 == 0 {
		goto aq
	}
	cX = cV
	cY = cW
	cZ = S
ar:
	aM = cX
	bJ = cY
	c0 = aI
	t = cZ
as:
	hb = m.G1
	if hb == 0 {
		goto at
	}
	W = bJ
	u = c0
au:
	hc = m.G1
	if hc == 0 {
		goto av
	}
	X = aM
aw:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 5) != 0 {
		goto ax
	}
ay:
	hL = m.G1
	if hL == 0 {
		c8 = X
		c9 = W
		goto az
	}
	bL = X
aA:
	hM = m.G1
	if hM == 0 {
		goto aB
	}
	c6 = bL
	c7 = W
aC:
	c8 = c6
	c9 = c7
az:
	hO = m.G1
	if hO == 0 {
		goto aD
	}
	aQ = c8
	aR = c9
aE:
	hP = m.G1
	if hP == 0 {
		goto aF
	}
	aT = aQ
	bN = aR
aG:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 6) != 0 {
		goto aH
	}
	dn = aT
aI:
	aY = dn
	aa = bN
c:
	iD = m.G1
	if iD != 0 {
		goto aJ
	}
	ab = c - -64
aK:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 7) != 0 {
		goto aL
	}
	aZ = aa
aM:
	iH = m.G1
	if iH == 0 {
		goto aN
	}
	a0 = ab
	ac = aZ
aO:
	iJ = m.G1
	if ac != 0 {
		goto aP
	}
	do = 1
aQ:
	if do == 0 {
		ad = ac
		goto h
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 8) != 0 {
		goto aR
	}
	a1 = ac
aS:
	iN = m.G1
	if iN == 0 {
		goto aT
	}
	ad = a1
h:
	iP = m.G1
	if iP == 0 {
		goto aU
	}
	a2 = a0
aV:
	iR = m.G1
	if iR == 0 {
		goto aW
	}
	a3 = a2
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 9) != 0 {
		goto aY
	}
	ae = ad
aZ:
	iW = m.G1
	if iW == 0 {
		goto a0
	}
	a4 = a3
	af = q
a1:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 10) != 0 {
		goto a2
	}
	E = ae
a3:
	i2 = m.G1
	if i2 == 0 {
		goto a4
	}
	a5 = a4
a5:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 11) != 0 {
		goto a6
	}
	bU = a5
a7:
	i7 = m.G1
	if i7 == 0 {
		goto a8
	}
	dp = bU
	a6 = E
	bX = af
a9:
	je = m.G1
	if je == 0 {
		goto ba
	}
	a7 = dp
bb:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 12) != 0 {
		goto bc
	}
	ag = a7
bd:
	jj = m.G1
	if jj == 0 {
		goto be
	}
	a8 = ag
	a9 = a6
	ba = bX
bf:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 13) != 0 {
		goto bg
	}
	bb = d
bh:
	jn = m.G1
	if jn == 0 {
		goto bi
	}
bj:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 14) != 0 {
		goto bk
	}
	bY = bb
bl:
	jr = m.G1
	if jr == 0 {
		goto bm
	}
bn:
	dq = bY
	dr = a8
	bZ = a9
bo:
	js = m.G1
	if js == 0 {
		goto bp
	}
	b0 = dq
	z = dr
	b1 = bZ
i:
	jt = m.G1
	if jt == 0 {
		goto bq
	}
	ds = b1
br:
	ah = z
	ai = ds
b:
	ju = m.G1
	if ju == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 44
	dF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = dG
	y = dQ
	b6 = dH
	bd = dI
	be = dJ
	q = dK
	b7 = dL
	bf = dM
	aj = dN
	H = dO
	I = dP
	goto q
a:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = p
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 44
	m.StepsLeft = b
	return 0
r:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	e = dX
	goto s
t:
	dZ = m.G0
	w = dZ - 288
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+272)) = 200
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(w)+264)) = bg
	*(*uint16)(unsafe.Add(a, uint32(w)+284)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(w)+280)) = 14
	jE = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = jE
	jF = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(w)+70)) = jF
	*(*int32)(unsafe.Add(a, uint32(w)+268)) = w - -64
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	ak = base.B2i32(d0 == bg)
	c = w
	goto u
v:
	if ak != 0 {
		cu = ak
		cv = bd
		bs = bf
		bt = aj
		goto I
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 40
	b8 = d2 << 2
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d3
	J = b8
	al = c + 264
	K = c + 48
	goto w
x:
	ca = 0
	d5 = m.G1
	if d5 == 2 {
		goto bt
	}
	bh = al
	bi = 25371323
	an = K
	cb = ca
bu:
	ee = m.G1
	if ee == 2 {
		goto bv
	}
	cc = ca
bw:
	el = m.G1
	if el == 0 {
		goto bx
	}
	bk = cb
by:
	en = m.G1
	cd = 0
	if base.B2i32(en == cd)|base.B2i32(cc == cd) != 0 {
		goto bz
	}
bA:
	ep = m.G1
	if ep == 0 {
		goto bB
	}
j:
	ez = m.G1
	if ez == 1 {
		g = d
		h = J
		i = al
		j = q
		k = K
		l = aj
		n = H
		o = I
		p = 0
		goto a
	}
	goto y
bt:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	eb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bh = ea
	bi = eb
	an = ec
	cb = ed
	goto bu
bC:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bk
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto j
bv:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cc = ek
	goto bw
bx:
	em = m.G0
	bj = em - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = an
	bk = bj
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2199(m, bh, bi, an)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bC
	}
	goto bA
bB:
	m.G0 = bk + 16
	goto j
z:
	ce = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	cg = base.B2i32(uint32(cf) < 2)
	if uint32(cf) < 2 {
		by = J
		bz = cg
		bA = K
		f = ce
		goto g
	}
	ch = J + 27712116
	ci = cg
	cj = ce
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 44
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eC
	aq = c + 264
	G = c + 32
	goto D
E:
	cm = 0
	eE = m.G1
	if eE == 2 {
		goto bD
	}
	bl = aq
	bm = 25371323
	as = G
	cn = cm
bE:
	eN = m.G1
	if eN == 2 {
		goto bF
	}
	co = cm
bG:
	eU = m.G1
	if eU == 0 {
		goto bH
	}
	bo = cn
bI:
	eW = m.G1
	cp = 0
	if base.B2i32(eW == cp)|base.B2i32(co == cp) != 0 {
		goto bJ
	}
bK:
	eY = m.G1
	if eY == 0 {
		goto bL
	}
k:
	cq = 1
	e8 = m.G1
	if e8 == cq {
		g = d
		h = L
		i = aq
		j = q
		k = G
		l = ap
		n = H
		o = I
		p = cq
		goto a
	}
	goto F
bD:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bl = eJ
	bm = eK
	as = eL
	cn = eM
	goto bE
bM:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bl
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bo
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto k
bF:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	co = eT
	goto bG
bH:
	eV = m.G0
	bn = eV - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = as
	bo = bn
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2199(m, bl, bm, as)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bM
	}
	goto bK
bL:
	m.G0 = bo + 16
	goto k
G:
	cr = L + 4
	au = ap + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	ct = base.B2i32(uint32(au) < uint32(cs))
	if uint32(au) < uint32(cs) {
		L = cr
		ck = ct
		cl = G
		ap = au
		goto B
	}
	bp = cr
	bq = ct
	br = au
	goto H
J:
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fc
	av = c + 264
	aw = c + 16
	goto K
L:
	cw = 0
	fe = m.G1
	if fe == 2 {
		goto bN
	}
	bu = av
	bv = 25371330
	ay = aw
	cx = cw
bO:
	fn = m.G1
	if fn == 2 {
		goto bP
	}
	cy = cw
bQ:
	fu = m.G1
	if fu == 0 {
		goto bR
	}
	bx = cx
bS:
	fw = m.G1
	cz = 0
	if base.B2i32(fw == cz)|base.B2i32(cy == cz) != 0 {
		goto bT
	}
bU:
	fy = m.G1
	if fy == 0 {
		goto bV
	}
l:
	fI = m.G1
	if fI == 1 {
		g = d
		h = av
		i = aw
		j = q
		k = bs
		l = bt
		n = H
		o = I
		p = 2
		goto a
	}
	goto M
bN:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	fk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bu = fj
	bv = fk
	ay = fl
	cx = fm
	goto bO
bW:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bu
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bx
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	goto l
bP:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cy = ft
	goto bQ
bR:
	fv = m.G0
	bw = fv - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ay
	bx = bw
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2199(m, bu, bv, ay)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bW
	}
	goto bU
bV:
	m.G0 = bx + 16
	goto l
N:
	cA = bt
	goto O
P:
	cB = 0
	fL = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+280))
	N = fM
	aA = fL
	aB = cC
	bB = cB
	r = base.B2i32(cC&32 == cB)
	goto Q
R:
	if r != 0 {
		R = N
		aG = aA
		bF = aB
		S = bB
		goto ad
	}
	cD = N + 11
	O = base.B2i32(uint32(cD) < uint32(aA))
	aC = cD
	goto S
T:
	if O != 0 {
		bD = N
		goto Y
	}
	P = c + 264
	goto U
V:
	fQ = m.G1
	if fQ == 2 {
		goto bX
	}
	B = P
	bC = 25314913
	aE = 11
	dt = 0
bY:
	fY = m.G1
	if fY != 0 {
		goto bZ
	}
	b2 = base.I64_extend_i32_s(aE)
b0:
	fZ = m.G1
	f0 = m.G1
	if f0 == 2 {
		goto b1
	}
	cE = 0
b2:
	if base.B2i32(fZ == 0)|base.B2i32(cE == 0) != 0 {
		goto b3
	}
	Q = aE
b4:
	f9 = m.G1
	cF = 0
	if base.B2i32(f9 == cF)&base.B2i32(cF < Q) != 0 {
		goto b5
	}
m:
	gm = m.G1
	if gm == 1 {
		g = d
		h = P
		i = O
		j = q
		k = aB
		l = f
		n = aC
		o = r
		p = 3
		goto a
	}
	goto W
bX:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 20
	fU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aD)))
	fW = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jG = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	B = fV
	bC = fX
	aE = fW
	dt = jG
	goto bY
b6:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = b2
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto m
bZ:
	b2 = dt
	goto b0
b1:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cE = f6
	goto b2
b3:
	m.StepsLeft = b - 1
	f7 = Fn2204(m, B, b2)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto b6
	}
	Q = f7
	goto b4
b5:
	if Q != 0 {
		goto b7
	}
b8:
	gc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Q + gc
	goto m
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, ga+gb, bC, Q)
	goto b8
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aC
	gq = *(*int32)(unsafe.Add(a, uint32(c)+268))
	bE = gq + bD
	cG = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(bE)+7)) = cG
	jH = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(bE))) = jH
	cH = bE
	cI = cG
	goto aa
ab:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cL = gu
	cM = gt
	cN = gs
	cO = 1
	goto ac
ae:
	aH = bF
	goto af
ag:
	if aH != 0 {
		aM = R
		bJ = aG
		c0 = aH
		t = S
		goto as
	}
	cP = R + 14
	T = base.B2i32(uint32(cP) < uint32(aG))
	aI = cP
	goto ah
ai:
	if T != 0 {
		bH = R
		goto an
	}
	U = c + 264
	goto aj
ak:
	gz = m.G1
	if gz == 2 {
		goto b9
	}
	C = U
	bG = 25314925
	aK = 14
	du = 0
ca:
	gH = m.G1
	if gH != 0 {
		goto cb
	}
	b3 = base.I64_extend_i32_s(aK)
cc:
	gI = m.G1
	gJ = m.G1
	if gJ == 2 {
		goto cd
	}
	cQ = 0
ce:
	if base.B2i32(gI == 0)|base.B2i32(cQ == 0) != 0 {
		goto cf
	}
	V = aK
cg:
	gS = m.G1
	cR = 0
	if base.B2i32(gS == cR)&base.B2i32(cR < V) != 0 {
		goto ch
	}
n:
	g5 = m.G1
	if g5 == 1 {
		g = d
		h = U
		i = T
		j = q
		k = aI
		l = f
		n = S
		o = r
		p = 4
		goto a
	}
	goto al
b9:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 20
	gD = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	jI = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	C = gE
	bG = gG
	aK = gF
	du = jI
	goto ca
ci:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = C
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = b3
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 20
	goto n
cb:
	b3 = du
	goto cc
cd:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cQ = gP
	goto ce
cf:
	m.StepsLeft = b - 1
	gQ = Fn2204(m, C, b3)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto ci
	}
	V = gQ
	goto cg
ch:
	if V != 0 {
		goto cj
	}
ck:
	gV = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = V + gV
	goto n
cj:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, gT+gU, bG, V)
	goto ck
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aI
	cS = *(*int32)(unsafe.Add(a, uint32(c)+268))
	bI = cS + bH
	jJ = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(bI)+6)) = jJ
	jK = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(bI))) = jK
	cT = bI
	cU = cS
	goto ap
aq:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cX = ha
	cY = g9
	cZ = S + 1
	goto ar
at:
	c1 = aM + 1
	W = base.B2i32(uint32(c1) < uint32(bJ))
	u = c1
	goto au
av:
	if W != 0 {
		bL = aM
		goto aA
	}
	X = c + 264
	goto aw
ax:
	he = m.G1
	if he == 2 {
		goto cl
	}
	D = X
	bK = 25366528
	aO = 1
	dv = 0
cm:
	hm = m.G1
	if hm != 0 {
		goto cn
	}
	b4 = base.I64_extend_i32_s(aO)
co:
	hn = m.G1
	ho = m.G1
	if ho == 2 {
		goto cp
	}
	c2 = 0
cq:
	if base.B2i32(hn == 0)|base.B2i32(c2 == 0) != 0 {
		goto cr
	}
	Y = aO
cs:
	hx = m.G1
	c3 = 0
	if base.B2i32(hx == c3)&base.B2i32(c3 < Y) != 0 {
		goto ct
	}
o:
	hK = m.G1
	if hK == 1 {
		g = d
		h = X
		i = W
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 5
		goto a
	}
	goto ay
cl:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 20
	hi = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(aN)))
	hk = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jL = *(*int64)(unsafe.Add(a, uint32(aN)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	D = hj
	bK = hl
	aO = hk
	dv = jL
	goto cm
cu:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(aP)+12)) = b4
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 20
	goto o
cn:
	b4 = dv
	goto co
cp:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	c2 = hu
	goto cq
cr:
	m.StepsLeft = b - 1
	hv = Fn2204(m, D, b4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto cu
	}
	Y = hv
	goto cs
ct:
	if Y != 0 {
		goto cv
	}
cw:
	hA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = Y + hA
	goto o
cv:
	hy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, hy+hz, bK, Y)
	goto cw
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = u
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	c5 = c4 + bL
	hN = 41
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(hN)
	c6 = c5
	c7 = c4
	goto aC
aD:
	da = *(*int32)(unsafe.Add(a, uint32(c)+268))
	aQ = da
	aR = base.B2i32(da == 0)
	goto aE
aF:
	if aR != 0 {
		aY = aQ
		aa = aR
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+280))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aQ))) = uint8(bM)
	db = *(*int32)(unsafe.Add(a, uint32(c)+276))
	hQ = base.B2i32(db == bM)
	if db == bM {
		aY = hQ
		aa = aS
		goto c
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+285)))
	dc = hR & 4
	if dc != 0 {
		aY = dc
		aa = aS
		goto c
	}
	aT = c + 264
	bN = aS
	goto aG
aH:
	bO = 0
	hT = m.G1
	if hT == 2 {
		goto cx
	}
	s = aT
	dd = bO
	de = bO
	dw = 0
cy:
	h1 = m.G1
	if h1 == 2 {
		goto cz
	}
	aV = bO
cA:
	h8 = m.G1
	if h8 == 0 {
		goto cB
	}
	Z = dd
	aW = de
	bc = dw
cC:
	h9 = m.G1
	if aW != 0 {
		goto cD
	}
	dg = 1
cE:
	if dg != 0 {
		goto cF
	}
	bQ = Z
cG:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(aV == 1) != 0 {
		goto cH
	}
	dj = bQ
cI:
	A = dj
cJ:
	ii = m.G1
	ij = m.G1
	if ij != 0 {
		goto cK
	}
	if A != 0 {
		goto cL
	}
	io = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(io)
	ip = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dl = base.B2i32(ip == 0)
cM:
	if dl != 0 {
		goto cN
	}
	dm = 1
cO:
	if dm != 0 {
		goto cP
	}
cQ:
	is = m.G1
	if is == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iC = m.G1
	if iC == 1 {
		g = d
		h = aT
		i = bN
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 6
		goto a
	}
	dn = bT
	goto aI
cx:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 20
	hX = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(aU)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jM = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	s = hY
	dd = h0
	de = hZ
	dw = jM
	goto cy
e:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bS
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = s
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(aX)+12)) = bc
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	bT = 0
	goto d
cz:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aV = h7
	goto cA
cB:
	jN = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = df
	aW = base.B2i32(df == 0)
	bc = jN + 1
	goto cC
cD:
	dg = h9
	goto cE
cF:
	ia = m.G1
	dh = 0
	if base.B2i32(ia == dh)|base.B2i32(aV == dh) != 0 {
		goto cS
	}
	bP = Z
cT:
	id = m.G1
	if id == 0 {
		A = bP
		goto cJ
	}
	bQ = bP
	goto cG
cS:
	m.StepsLeft = b - 1
	ib = Fn2210(m, Z, bc)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		bR = Z
		bS = 0
		goto e
	}
	bP = ib
	goto cT
cH:
	m.StepsLeft = b - 1
	ig = Fn2194(m, bc)
	a = m.M
	b = m.StepsLeft
	di = 1
	ih = m.G1
	if ih == di {
		bR = bQ
		bS = di
		goto e
	}
	dj = ig
	goto cI
cK:
	dl = aW
	goto cM
cL:
	ik = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dk = ik + 1
	if dk != 0 {
		goto cU
	}
cV:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(s)+21)))
	in = im | 4
	*(*uint8)(unsafe.Add(a, uint32(s)+21)) = uint8(in)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	bT = A
	goto d
cU:
	il = *(*int32)(unsafe.Add(a, uint32(s)+4))
	base.MemoryCopy(m, A, il, dk)
	goto cV
cN:
	dm = ii
	goto cO
cP:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aV == 2) != 0 {
		goto cW
	}
cX:
	goto cQ
cW:
	m.StepsLeft = b - 1
	Fn2206(m, s)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bR = A
		bS = 2
		goto e
	}
	goto cX
cR:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	bT = A
	goto d
aJ:
	ab = aY
	goto aK
aL:
	m.StepsLeft = b - 1
	iF = Fn2448(m, d, ab)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		g = d
		h = ab
		i = aa
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 7
		goto a
	}
	aZ = iF
	goto aM
aN:
	if aZ != 0 {
		a8 = ab
		a9 = aZ
		ba = q
		goto bf
	}
	iI = *(*int32)(unsafe.Add(a, _consts[77]))
	a0 = 0
	ac = iI
	goto aO
aP:
	do = iJ
	goto aQ
aR:
	m.StepsLeft = b - 1
	iL = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		g = d
		h = a0
		i = ac
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 8
		goto a
	}
	a1 = iL
	goto aS
aT:
	iO = base.B2i32(a1 == 0)
	if a1 == 0 {
		ad = iO
		goto h
	}
	ah = a0
	ai = 7
	goto b
aU:
	iQ = *(*int32)(unsafe.Add(a, _consts[52]))
	a2 = base.B2i32(iQ == 0)
	goto aV
aW:
	if a2 != 0 {
		dp = a2
		a6 = ad
		bX = q
		goto a9
	}
	iS = *(*int32)(unsafe.Add(a, _consts[78]))
	a3 = iS
	goto aX
aY:
	m.StepsLeft = b - 1
	iU = m.T0[a3].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		g = d
		h = a3
		i = ad
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 9
		goto a
	}
	ae = iU
	goto aZ
a0:
	iX = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(iX) <= 23 {
		goto cY
	}
cZ:
	dx = *(*int64)(unsafe.Add(a, _consts[80]))
	if dx <= 0 {
		goto f
	}
	dy = base.I64_extend_i32_s(ae)
	dz = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if dx-dy <= dz {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
f:
	iY = *(*int32)(unsafe.Add(a, _consts[82]))
	a4 = 0
	af = iY
	goto a1
cY:
	*(*int32)(unsafe.Add(a, _consts[79])) = 24
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	dA = *(*int64)(unsafe.Add(a, _consts[83]))
	if dA == 0 {
		goto f
	}
	if dz < dA-dy {
		goto f
	}
	ah = 0
	ai = 7
	goto b
a2:
	m.StepsLeft = b - 1
	i0 = m.T0[af].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		g = d
		h = a4
		i = ae
		j = af
		k = u
		l = f
		n = t
		o = r
		p = 10
		goto a
	}
	E = i0
	goto a3
a4:
	if E != 0 {
		i3 = *(*int32)(unsafe.Add(a, _consts[50]))
		a5 = i3
		goto a5
	}
	ah = a4
	ai = 7
	goto b
a6:
	m.StepsLeft = b - 1
	i5 = m.T0[a5].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		g = d
		h = a5
		i = E
		j = af
		k = u
		l = f
		n = t
		o = r
		p = 11
		goto a
	}
	bU = i5
	goto a7
a8:
	i8 = 28479688
	i9 = *(*int32)(unsafe.Add(a, _consts[67]))
	bV = i9 + bU
	*(*int32)(unsafe.Add(a, _consts[67])) = bV
	ja = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(ja) < uint32(bV) {
		goto c1
	}
c2:
	jb = 28479724
	jc = *(*int32)(unsafe.Add(a, _consts[68]))
	bW = jc + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = bW
	jd = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(jd) < uint32(bW) {
		goto c3
	}
c4:
	b0 = d
	z = E
	b1 = E
	goto i
c1:
	*(*int32)(unsafe.Add(a, _consts[84])) = bV
	goto c2
c3:
	*(*int32)(unsafe.Add(a, _consts[85])) = bW
	goto c4
ba:
	jf = *(*int32)(unsafe.Add(a, _consts[82]))
	a7 = jf
	goto bb
bc:
	m.StepsLeft = b - 1
	jh = m.T0[a7].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		g = d
		h = a7
		i = a6
		j = bX
		k = u
		l = f
		n = t
		o = r
		p = 12
		goto a
	}
	ag = jh
	goto bd
be:
	if ag != 0 {
		b0 = d
		z = ag
		b1 = a6
		goto i
	}
	dq = d
	dr = ag
	bZ = 7
	goto bo
bg:
	m.StepsLeft = b - 1
	jl = Fn2265(m, d)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		g = d
		h = a8
		i = a9
		j = ba
		k = u
		l = f
		n = t
		o = r
		p = 13
		goto a
	}
	bb = jl
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	goto bj
bk:
	m.StepsLeft = b - 1
	jp = Fn2215(m, 25208518, c)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		g = bb
		h = a8
		i = a9
		j = ba
		k = u
		l = f
		n = t
		o = r
		p = 14
		goto a
	}
	bY = jp
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bY
	goto bn
bp:
	ah = 0
	ai = bZ
	goto b
bq:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(z))) = b5
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = y
	*(*uint8)(unsafe.Add(a, uint32(z)+21)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(t)
	ds = 0
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(be))) = ah
	m.G0 = c + 288
	m.StepsLeft = b
	return ai
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, df, dg, dh, di, dj, l, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, d, c, f, L, ce, cf, cg, ch, ci, ag, j, dv, dw, dx int32
	var dy, dz, dA, dB, k, dC, dD, cj, dE, ck, dF, R, E, ax, ay, e int32
	var dG, az, dH, cl, dI, cm, dJ, dK, dL, dM, cn, bb, dN, aA, ah, co int32
	var cp, dO, dP, S, ai, aj, dQ, cq, dR, dS, cr, dT, aB, dU, cs, bc int32
	var dV, dW, dX, N, dY, ct, bd, be, dZ, aC, aD, aE, d0, d1, d2, d3 int32
	var i, d4, d5, T, cu, cv, cw, d6, d7, ak, al, bf, aF, d8, bg, bh int32
	var d9, ea, cx, cy, U, bi, aG, cz, eb, cA, cB, ec, ed, ee, cC, aH int32
	var cD, cE, bj, bk, cF, ef, bl, cG, bm, F, eg, eh, ei, ej, ek, el int32
	var em, en, cH, bn, aI, cI, eo, ep, eq, y, aJ, aK, V, W, er, es int32
	var cJ, et, eu, ev, am, bo, cK, ew, bp, ex, bq, cL, br, bs, bt, bu int32
	var bv, g, G, C, ey, ez, eA, eB, bw, cM, cN, bx, aL, eC, eD, cO int32
	var eE, eF, an, X, eG, cP, eH, eI, eJ, aM, eK, cQ, by, eL, eM, eN int32
	var Y, eO, eP, eQ, cR, bz, aN, eR, cS, cT, eS, eT, eU, Z, cU, bA int32
	var bB, bC, eV, bD, ao, aO, cV, eW, bE, eX, aP, bF, bG, bH, aQ, bI int32
	var bJ, bK, bL, eY, eZ, ap, h, aa, ab, ac, e0, z, e1, e2, e3, e4 int32
	var cW, cX, cY, cZ, A, aR, O, H, I, e5, e6, c0, e7, e8, ad, aq int32
	var e9, c1, fa, fb, fc, aS, fd, c2, aT, fe, ff, fg, ar, fh, fi, c3 int32
	var aU, aV, bM, fj, fk, c4, aW, bN, bO, bP, bQ, bR, bS, bT, fl, fm int32
	var aX, bU, bV, bW, bX, bY, bZ, b0, fn, as, b1, b2, aY, aZ, a0, a1 int32
	var a2, fo, c5, b3, fp, c6, b4, a3, fq, fr, c7, fs, ft, at, au, fu int32
	var c8, fv, fw, fx, b5, fy, c9, b6, fz, fA, fB, a4, fC, fD, da, db int32
	var dc, fE, fF, fG, fH, fI, fJ, fK, fL, n, o, p, q, r, s, t int32
	var u, v, fM, fN, fO, fP, fQ, fR, w, fS, fT, fU int32
	var fV, av, a5, P, ae, B, b7, dd, b8, Q, a6, J, b9, de, a7, a8 int64
	var af, a9, K, ca, cb, cc, cd, ba, aw, x int64
	D = 0
	df = m.G1
	if df == 2 {
		goto n
	}
	d = l0
	c = l1
	f = l2
	L = l3
	ce = D
	cf = D
	cg = D
	av = 0
	ch = D
	ci = D
	ag = D
	j = D
o:
	dv = m.G1
	if dv == 2 {
		goto p
	}
	k = D
q:
	dC = m.G1
	if dC == 0 {
		goto r
	}
	R = ce
	E = cf
	ax = cg
	ay = ch
	e = ci
s:
	dG = m.G1
	if dG == 0 {
		goto t
	}
	az = ax
u:
	dH = m.G1
	if az != 0 {
		goto v
	}
	cl = 1
w:
	if cl != 0 {
		goto x
	}
	bb = R
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
	S = bb
	ai = az
	P = av
	aj = ay
A:
	dQ = m.G1
	if ai != 0 {
		goto B
	}
	cq = 1
C:
	if cq != 0 {
		goto D
	}
	bc = ai
E:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	N = S
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	bd = N
	be = bc
f:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
J:
	aC = bd
	aD = be
	ae = P
	aE = aj
c:
	d0 = m.G1
	if d0 == 0 {
		goto K
	}
	y = aC
	aJ = E
	aK = aD
	Q = ae
	V = aE
	W = ag
L:
	er = m.G1
	if er == 0 {
		goto M
	}
	bv = aJ
	g = aK
	G = V
	C = W
N:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
P:
	eA = m.G1
	if eA == 0 {
		goto Q
	}
	bx = y
	aL = bv
R:
	eC = m.G1
	if eC == 0 {
		goto S
	}
	an = bx
	X = aL
	J = Q
T:
	eG = m.G1
	if an != 0 {
		goto U
	}
	cP = 1
V:
	if cP != 0 {
		goto W
	}
	by = an
X:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(k == 5) != 0 {
		goto Y
	}
	Y = X
Z:
	eO = m.G1
	if eO != 0 {
		goto aa
	}
	eP = base.B2i32(Y == 0)
	if Y == 0 {
		aW = d
		bN = eP
		bO = Y
		bP = g
		cb = J
		bQ = G
		bR = e
		bS = C
		bT = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	*(*uint32)(unsafe.Add(a, uint32(c)+84)) = uint32(J)
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cR = eQ
ab:
	bz = Y
	b9 = J
	aN = cR
ac:
	eR = m.G1
	if eR == 0 {
		goto ad
	}
	Z = aN
	cU = bz
	bA = g
	de = b9
	bB = G
	bC = C
ae:
	eV = m.G1
	if eV == 0 {
		goto af
	}
	aQ = Z
	bI = cU
	bJ = bA
	a7 = de
	bK = bB
	bL = bC
ag:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 6) != 0 {
		goto ah
	}
ai:
	ap = aQ
	h = bI
	aa = bJ
	a8 = a7
	ab = bK
	ac = bL
d:
	e0 = m.G1
	if e0 == 0 {
		goto aj
	}
	z = d
	af = a8
ak:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(k == 7) != 0 {
		goto al
	}
am:
	e3 = m.G1
	if e3 == 0 {
		goto an
	}
	A = ap
	aR = aa
	O = ab
	H = ac
	I = j
ao:
	e5 = m.G1
	if e5 == 0 {
		goto ap
	}
	ad = aR
	K = af
	aq = e
aq:
	e9 = m.G1
	if aq != 0 {
		goto ar
	}
	c1 = 1
as:
	if c1 != 0 {
		goto at
	}
	aT = aq
au:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(k == 9) != 0 {
		goto av
	}
	ar = ad
aw:
	fh = m.G1
	if fh == 0 {
		goto ax
	}
	c3 = O
ay:
	aU = ar
	ca = K
	aV = c3
	bM = aT
az:
	fj = m.G1
	if fj == 0 {
		goto aA
	}
	aW = z
	bN = A
	bO = h
	bP = aU
	cb = ca
	bQ = aV
	bR = bM
	bS = H
	bT = I
g:
	fl = m.G1
	if fl == 0 {
		goto aB
	}
	aX = aW
	bU = bN
	bV = bO
	bW = bP
	cc = cb
	bX = bQ
	bY = bR
	bZ = bS
	b0 = bT
h:
	fn = m.G1
	if fn == 0 {
		goto aC
	}
aD:
	as = aX
	b1 = bU
	b2 = bV
	aY = bW
	cd = cc
	aZ = bX
	a0 = bY
	a1 = bZ
	a2 = b0
i:
	fo = m.G1
	if fo == 0 {
		goto aE
	}
	b3 = b2
aF:
	fp = m.G1
	if fp == 0 {
		goto aG
	}
	b4 = b1
	a3 = b3
aH:
	fq = m.G1
	if fq == 0 {
		goto aI
	}
	at = b4
	au = a3
	aw = cd
aJ:
	fu = m.G1
	if at != 0 {
		goto aK
	}
	c8 = 1
aL:
	if c8 != 0 {
		goto aM
	}
	b6 = at
aN:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(k == 11) != 0 {
		goto aO
	}
	a4 = au
aP:
	fC = m.G1
	if fC != 0 {
		goto aQ
	}
	if a4 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a4
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(aw)
	fD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	da = fD
aR:
	db = a4
	dc = da
aS:
	fE = m.G1
	if fE == 0 {
		goto aT
	}
j:
	fG = m.G1
	if fG == 0 {
		goto aU
	}
e:
	fH = m.G1
	if fH == 0 {
		goto aV
	}
b:
	m.StepsLeft = b
	return
n:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 52
	dj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	do = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fV = *(*int64)(unsafe.Add(a, uint32(l)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+48))
	du = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = dk
	c = du
	f = dl
	L = dm
	ce = dn
	cf = do
	cg = dp
	av = fV
	ch = dq
	ci = dr
	ag = ds
	j = dt
	goto o
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = v
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = u
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 52
	m.StepsLeft = b
	return
p:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	k = dB
	goto q
r:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = *(*int32)(unsafe.Add(a, uint32(dD)+124))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = ck
	E = dF
	ax = base.B2i32(dE+(ck+f)+2 < cj)
	ay = cj
	e = c + 12
	goto s
t:
	if ax != 0 {
		aC = R
		aD = ax
		ae = av
		aE = ay
		goto c
	}
	az = base.B2i32(R < 5)
	goto u
v:
	cl = dH
	goto w
x:
	dI = m.G1
	cm = 0
	if base.B2i32(dI == cm)|base.B2i32(k == cm) != 0 {
		goto aW
	}
aX:
	dK = m.G1
	if dK != 0 {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dL != 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = dM
aZ:
	bb = cn
	goto y
aW:
	m.StepsLeft = b - 1
	Fn3761(m, d, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		n = d
		o = R
		p = E
		q = az
		x = av
		r = ay
		s = e
		t = ag
		u = j
		v = 0
		goto a
	}
	goto aX
aY:
	cn = R
	goto aZ
z:
	aA = f + bb + 20
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	co = base.B2i32(uint32(aA) <= uint32(ah))
	if uint32(aA) <= uint32(ah) {
		aC = ah
		aD = aA
		ae = av
		aE = co
		goto c
	}
	if ah != 0 {
		goto a0
	}
	cp = 64
a1:
	a5 = base.I64_extend_i32_s(cp)
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(a5) < uint64(base.I64_extend_i32_u(aA)) {
		a5 = a5 << 1
		goto a2
	}
	dO = *(*int32)(unsafe.Add(a, _consts[77]))
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	S = dP
	ai = dO
	P = a5
	aj = co
	goto A
a0:
	cp = ah
	goto a1
B:
	cq = dQ
	goto C
D:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 1) != 0 {
		goto a3
	}
	aB = ai
a4:
	dU = m.G1
	if aB != 0 {
		goto a5
	}
	cs = 1
a6:
	if cs == 0 {
		bd = S
		be = aB
		goto f
	}
	bc = aB
	goto E
a3:
	m.StepsLeft = b - 1
	dS = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	cr = 1
	dT = m.G1
	if dT == cr {
		n = d
		o = S
		p = E
		q = ai
		x = P
		r = aj
		s = e
		t = ag
		u = j
		v = cr
		goto a
	}
	aB = dS
	goto a4
a5:
	cs = dU
	goto a6
F:
	m.StepsLeft = b - 1
	dW = Fn2197(m, S, P)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		n = d
		o = S
		p = E
		q = bc
		x = P
		r = aj
		s = e
		t = ag
		u = j
		v = 2
		goto a
	}
	N = dW
	goto G
H:
	ct = base.B2i32(N == 0)
	if N == 0 {
		bd = N
		be = ct
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(P)
	aC = N
	aD = ct
	ae = P
	aE = aj
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	goto J
K:
	d1 = base.B2i32(E < f)
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = d2 + d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = d4 - d5
	cu = base.B2i32(127 < uint32(T))
	if cu == 0 {
		goto a7
	}
	cv = base.B2i32(16383 < uint32(T))
	if cv == 0 {
		goto a8
	}
	B = base.I64_extend_i32_s(T)
	if uint64(B) <= 72057594037927935 {
		goto a9
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(B)
	bm = base.I32_wrap_i64(B)
	F = 128
	eg = int32(uint32(bm)>>8) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(eg)
	eh = int32(uint32(bm)>>15) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(eh)
	ei = int32(uint32(bm)>>22) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(ei)
	ej = base.I32_wrap_i64(int64(uint64(B)>>29)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(ej)
	ek = base.I32_wrap_i64(int64(uint64(B)>>36)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(ek)
	el = base.I32_wrap_i64(int64(uint64(B)>>43)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(el)
	em = base.I32_wrap_i64(int64(uint64(B)>>50)) | F
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(em)
	en = base.I32_wrap_i64(int64(uint64(B)>>57)) | F
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(en)
	cH = 9
ba:
	b8 = B
	bn = cv
	aI = cH
k:
	if E < f {
		goto bb
	}
	cI = f
bc:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI + ep
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	y = cI
	aJ = base.B2i32(eq == 0)
	aK = aI
	Q = b8
	V = d1
	W = bn
	goto L
a7:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	b8 = ae
	bn = cu
	aI = 1
	goto k
a8:
	cw = T & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(cw)
	d6 = int32(uint32(T)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(d6)
	b8 = ae
	bn = cw
	aI = 2
	goto k
a9:
	d7 = m.G0
	ak = d7 - 16
	b7 = B
	al = 1
	bf = ak + 3
	aF = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = base.I32_wrap_i64(b7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aF+(ak+6)))) = uint8(d8)
	bg = 1
	bh = aF + bg
	dd = int64(uint64(b7) >> 7)
	if dd != 0 {
		b7 = dd
		al = al + bg
		bf = bf + bg
		aF = bh
		goto bd
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+6)))
	ea = d9 & 127
	*(*uint8)(unsafe.Add(a, uint32(ak)+6)) = uint8(ea)
	cx = al & 3
	cy = 0
	if 4 <= uint32(al) {
		goto be
	}
	cD = aF
	cE = cy
bf:
	bj = i + cE
	bk = ak + 6 + cD
	cF = cx
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(ef)
	bl = 1
	cG = cF - bl
	if cG != 0 {
		bj = bj + bl
		bk = bk - bl
		cF = cG
		goto bg
	}
bh:
	cH = bh
	goto ba
be:
	U = bf
	bi = cy
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = i + bi
	cz = 3
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(U+cz))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(eb)
	cA = 1
	cB = 2
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(U+cB))))
	*(*uint8)(unsafe.Add(a, uint32(aG+cA))) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(U+cA))))
	*(*uint8)(unsafe.Add(a, uint32(aG+cB))) = uint8(ed)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(aG+cz))) = uint8(ee)
	cC = 4
	aH = bi + cC
	if al&-4 != aH {
		U = U - cC
		bi = aH
		goto bi
	}
	if cx == 0 {
		goto bh
	}
	cD = aH ^ -1 + bh
	cE = aH
	goto bf
bb:
	cI = E
	goto bc
M:
	if aJ != 0 {
		Z = y
		cU = aJ
		bA = aK
		de = Q
		bB = V
		bC = W
		goto ae
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if es == 1 {
		goto bj
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	et = base.B2i32(cJ == 0)
	if cJ == 0 {
		br = et
		bs = V
		bt = W
		bu = f
		goto l
	}
	eu = base.B2i32(y <= 0)
	if y <= 0 {
		br = eu
		bs = V
		bt = W
		bu = 1
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(L+am))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(am+ev))))
	ew = base.B2i32(bo != cK)
	if bo != cK {
		bq = am
		cL = ew
		goto bl
	}
	bp = am + 1
	ex = base.B2i32(y != bp)
	if y != bp {
		am = bp
		goto bk
	}
	bq = y
	cL = ex
bl:
	br = bq
	bs = cL
	bt = bo
	bu = bq + 1
l:
	bv = br
	g = bu
	G = bs
	C = bt
	goto N
bj:
	ap = y
	h = 0
	aa = aK
	a8 = Q
	ab = V
	ac = W
	goto d
O:
	m.StepsLeft = b - 1
	Fn3772(m, d, c)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		n = d
		o = y
		p = bv
		q = g
		x = Q
		r = G
		s = e
		t = C
		u = j
		v = 3
		goto a
	}
	goto P
Q:
	eB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eB != 0 {
		goto b
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bw
	if g != bw {
		cN = *(*int32)(unsafe.Add(a, uint32(c)+84))
		bx = base.B2i32(uint32(cN) < uint32(g))
		aL = cN
		goto R
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cM
	ap = cM
	h = bw
	aa = g
	a8 = Q
	ab = G
	ac = C
	goto d
S:
	if bx == 0 {
		goto bm
	}
	if aL != 0 {
		goto bn
	}
	cO = 64
bo:
	a6 = base.I64_extend_i32_s(cO)
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(a6) < uint64(base.I64_extend_i32_u(g)) {
		a6 = a6 << 1
		goto bp
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eF = *(*int32)(unsafe.Add(a, _consts[77]))
	an = eF
	X = eE
	J = a6
	goto T
bm:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bz = eD
	b9 = Q
	aN = 0
	goto ac
bn:
	cO = aL
	goto bo
U:
	cP = eG
	goto V
W:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(k == 4) != 0 {
		goto bq
	}
	aM = an
br:
	eK = m.G1
	if aM != 0 {
		goto bs
	}
	cQ = 1
bt:
	if cQ == 0 {
		aW = d
		bN = aM
		bO = X
		bP = g
		cb = J
		bQ = G
		bR = e
		bS = C
		bT = j
		goto g
	}
	by = aM
	goto X
bq:
	m.StepsLeft = b - 1
	eI = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		n = d
		o = an
		p = X
		q = g
		x = J
		r = G
		s = e
		t = C
		u = j
		v = 4
		goto a
	}
	aM = eI
	goto br
bs:
	cQ = eK
	goto bt
Y:
	m.StepsLeft = b - 1
	eM = Fn2197(m, X, J)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		n = d
		o = by
		p = X
		q = g
		x = J
		r = G
		s = e
		t = C
		u = j
		v = 5
		goto a
	}
	Y = eM
	goto Z
aa:
	cR = by
	goto ab
ad:
	cS = 0
	cT = base.B2i32(g == cS)
	if cT == cS {
		goto bu
	}
bv:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g + eT
	eU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eU != 0 {
		goto b
	}
	ap = aN
	h = 0
	aa = g
	a8 = b9
	ab = cT
	ac = C
	goto d
bu:
	base.MemoryCopy(m, aN+bz, L, g)
	goto bv
af:
	if Z <= 0 {
		goto bw
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ao = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(L+ao))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bD))))
	eW = base.B2i32(aO != cV)
	if aO != cV {
		aP = ao
		bF = bD
		bG = eW
		bH = aO
		goto m
	}
	bE = ao + 1
	eX = base.B2i32(Z != bE)
	if Z != bE {
		ao = bE
		goto bx
	}
	aP = Z
	bF = bD
	bG = eX
	bH = aO
m:
	aQ = d + 44
	bI = aP
	bJ = bF
	a7 = base.I64_extend_i32_u(aP)
	bK = bG
	bL = bH
	goto ag
bw:
	aP = 0
	bF = bA
	bG = bB
	bH = bC
	goto m
ah:
	m.StepsLeft = b - 1
	Fn3630(m, aQ, e, a7)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		n = d
		o = aQ
		p = bI
		q = bJ
		x = a7
		r = bK
		s = e
		t = bL
		u = j
		v = 6
		goto a
	}
	goto ai
aj:
	z = d + 44
	af = base.I64_extend_i32_s(f) - base.I64_extend_i32_s(h)
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3630(m, z, e, af)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = z
		o = ap
		p = h
		q = aa
		x = af
		r = ab
		s = e
		t = ac
		u = j
		v = 7
		goto a
	}
	goto am
an:
	e4 = base.B2i32(f == h)
	if f == h {
		as = z
		b1 = e4
		b2 = h
		aY = aa
		cd = af
		aZ = ab
		a0 = e
		a1 = ac
		a2 = j
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cX = f - h
	cY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = cX + cY
	A = cX
	aR = cW
	O = cY
	H = cZ
	I = base.B2i32(uint32(cW) < uint32(cZ))
	goto ao
ap:
	if I == 0 {
		goto by
	}
	if aR != 0 {
		goto bz
	}
	c0 = 64
bA:
	a9 = base.I64_extend_i32_s(c0)
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(a9) < uint64(base.I64_extend_i32_u(H)) {
		a9 = a9 << 1
		goto bB
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	e8 = *(*int32)(unsafe.Add(a, _consts[77]))
	ad = e7
	K = a9
	aq = e8
	goto aq
by:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = e6
	ca = af
	aV = O
	bM = e
	goto az
bz:
	c0 = aR
	goto bA
ar:
	c1 = e9
	goto as
at:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 8) != 0 {
		goto bC
	}
	aS = aq
bD:
	fd = m.G1
	if aS != 0 {
		goto bE
	}
	c2 = 1
bF:
	if c2 == 0 {
		aX = z
		bU = A
		bV = h
		bW = ad
		cc = K
		bX = O
		bY = aS
		bZ = H
		b0 = I
		goto h
	}
	aT = aS
	goto au
bC:
	m.StepsLeft = b - 1
	fb = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		n = z
		o = A
		p = h
		q = ad
		x = K
		r = O
		s = aq
		t = H
		u = I
		v = 8
		goto a
	}
	aS = fb
	goto bD
bE:
	c2 = fd
	goto bF
av:
	m.StepsLeft = b - 1
	ff = Fn2197(m, ad, K)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		n = z
		o = A
		p = h
		q = ad
		x = K
		r = O
		s = aT
		t = H
		u = I
		v = 9
		goto a
	}
	ar = ff
	goto aw
ax:
	if ar == 0 {
		aX = z
		bU = A
		bV = h
		bW = ar
		cc = K
		bX = O
		bY = aT
		bZ = H
		b0 = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(K)
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = fi
	goto ay
aA:
	if A != 0 {
		goto bG
	}
bH:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = A + fk
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c4
	as = z
	b1 = A
	b2 = c4
	aY = aU
	cd = ca
	aZ = aV
	a0 = bM
	a1 = H
	a2 = I
	goto i
bG:
	base.MemoryCopy(m, aU+aV, L+h, A)
	goto bH
aB:
	*(*int32)(unsafe.Add(a, uint32(aW)+44)) = 7
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fm
	m.StepsLeft = b
	return
aC:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 7
	goto aD
aE:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c5
	b3 = base.B2i32(f == c5)
	goto aF
aG:
	if b3 != 0 {
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b4 = base.B2i32(uint32(c6) < uint32(f))
	a3 = c6
	goto aH
aI:
	if b4 == 0 {
		goto bI
	}
	if a3 != 0 {
		goto bJ
	}
	c7 = 64
bK:
	ba = base.I64_extend_i32_s(c7)
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ba) < uint64(base.I64_extend_i32_u(f)) {
		ba = ba << 1
		goto bL
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ft = *(*int32)(unsafe.Add(a, _consts[77]))
	at = ft
	au = fs
	aw = ba
	goto aJ
bI:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	db = fr
	dc = 0
	goto aS
bJ:
	c7 = a3
	goto bK
aK:
	c8 = fu
	goto aL
aM:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(k == 10) != 0 {
		goto bM
	}
	b5 = at
bN:
	fy = m.G1
	if b5 != 0 {
		goto bO
	}
	c9 = 1
bP:
	if c9 == 0 {
		goto j
	}
	b6 = b5
	goto aN
bM:
	m.StepsLeft = b - 1
	fw = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		n = as
		o = at
		p = au
		q = aY
		x = aw
		r = aZ
		s = a0
		t = a1
		u = a2
		v = 10
		goto a
	}
	b5 = fw
	goto bN
bO:
	c9 = fy
	goto bP
aO:
	m.StepsLeft = b - 1
	fA = Fn2197(m, au, aw)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		n = as
		o = b6
		p = au
		q = aY
		x = aw
		r = aZ
		s = a0
		t = a1
		u = a2
		v = 11
		goto a
	}
	a4 = fA
	goto aP
aQ:
	da = b6
	goto aR
aT:
	if f != 0 {
		goto bQ
	}
bR:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + fF
	goto e
bQ:
	base.MemoryCopy(m, dc+db, L, f)
	goto bR
aU:
	*(*int32)(unsafe.Add(a, uint32(as))) = 7
	goto e
aV:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(fI)
	fJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(fJ)
	fK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	goto b
}
func Fn4215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dX, dY, dZ, d0, d1, e, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, ad, f, cz, cA, av, aw, ax, am, k, ay, az int32
	var aA, ae, s, eg, eh, ei, ej, ek, el, em, l, en, eo, aT, aU, c int32
	var ep, eq, cB, cC, cD, bH, bI, er, cE, aV, es, et, eu, ev, ew, an int32
	var ex, ey, ez, eA, eB, eC, aW, aX, bJ, cF, cG, bK, eD, eE, eF, eG int32
	var eH, eI, eJ, aY, eK, eL, af, aZ, ao, a0, eM, cH, cI, eN, eO, eP int32
	var eQ, a1, aB, a2, eR, eS, cJ, eT, a3, eU, eV, cK, cL, eW, eX, eY int32
	var eZ, bL, bM, bN, bO, e0, e1, e2, e3, e4, e5, ap, e6, e7, e8, cM int32
	var e9, bP, fa, cN, cO, fb, a4, S, fc, fd, cP, fe, n, ff, cQ, aq int32
	var cR, cS, cT, bQ, fg, fh, cU, cV, fi, a5, a6, ag, j, i, o, d int32
	var fj, fk, fl, p, fm, ah, fn, q, fo, fp, cW, cX, cY, cZ, c0, c1 int32
	var a7, c2, a8, bR, a9, bS, ar, fq, c3, fr, c4, fs, bT, ft, ba, fu int32
	var c5, c6, c7, c8, bU, bV, c9, fv, da, db, bW, dc, dd, de, df, dg int32
	var T, aC, aD, aE, fw, bb, dh, di, dj, bc, bX, bd, as, aF, aG, be int32
	var bf, fx, bg, bh, fy, fz, fA, U, fB, bi, bj, fC, fD, fE, bk, fF int32
	var dk, bY, bZ, dl, bl, b0, b1, b2, dm, fG, fH, dn, b3, fI, fJ, do int32
	var dp, fK, bm, J, aH, K, L, at, t, ai, fL, fM, fN, u, fO, dq int32
	var fP, aj, dr, b4, bn, bo, bp, ds, fQ, fR, b5, fS, fT, b6, b7, b8 int32
	var bq, dt, du, b9, dv, ca, fU, fV, cb, br, N, cc, cd, bs, dw, ce int32
	var dx, cf, fW, dy, dz, dA, cg, dB, dC, bt, dD, ch, dE, ci, cj, bu int32
	var aI, fX, ck, fY, dF, fZ, dG, dH, f0, dI, dJ, dK, cl, cm, cn, co int32
	var cp, cq, cr, cs, dL, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, f1 int32
	var dM, f2, f3, f4, dN, f5, ct, f6, f7, f8, cu, f9, cv, O, aJ, aK int32
	var aL, aM, aN, aO, aP, V, aQ, aR, au, ga, gb, bF, dO, dP, dQ, ak int32
	var al, W, X, Y, Z, r, aa, P, ab, Q, R, ac, gc, cw, dR, dS int32
	var dT, cx, bG, gd, dU, ge, gf, gg, dV, gh, cy, gi, gj, gk, dW, aS int32
	var gl, v, w, x, y, z, A, B, C, D, E, F, G, H, I, gm int32
	var gn, gp, gq, gr, gs, g, gt, gu, gv int32
	h = 0
	dX = m.G1
	if dX == 2 {
		goto j
	}
	ad = l0
	f = l1
	cz = h
	cA = h
	av = h
	aw = h
	ax = h
	am = h
	k = h
	ay = h
	az = h
	aA = h
	ae = h
	s = h
k:
	eg = m.G1
	if eg == 2 {
		goto l
	}
	l = h
m:
	en = m.G1
	if en == 0 {
		goto n
	}
	aU = cz
	c = cA
o:
	ep = m.G1
	if ep == 0 {
		goto p
	}
	bI = aU
q:
	er = m.G1
	cE = 0
	if base.B2i32(er == cE)|base.B2i32(l == cE) != 0 {
		goto r
	}
	bP = ad
s:
	fa = m.G1
	if fa == 0 {
		aS = bP
		goto c
	}
	cN = bP
	cO = bI
t:
	fb = m.G1
	if fb == 0 {
		goto u
	}
	a4 = cN
	S = cO
v:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	n = aA
x:
	ff = m.G1
	if ff == 0 {
		goto y
	}
	a5 = a4
	a6 = f
	ag = av
	j = aw
	i = ax
	o = ay
	d = az
z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	p = am
B:
	fm = m.G1
	if fm == 0 {
		goto C
	}
	di = a5
	dj = a6
	bc = S
	bX = ag
	bd = j
	as = i
	aF = p
	aG = o
	be = d
	bf = n
D:
	fx = m.G1
	if fx == 0 {
		goto E
	}
	bg = di
	bh = dj
F:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	U = bX
H:
	fB = m.G1
	if fB == 0 {
		goto I
	}
	bi = bg
	bj = bh
J:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
	bk = bj
L:
	fF = m.G1
	if fF == 0 {
		goto M
	}
	bm = bi
	J = bk
	aH = bc
	K = bd
	L = k
	at = be
	t = bf
	ai = ae
N:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	u = aF
P:
	fO = m.G1
	if fO == 0 {
		goto Q
	}
	bv = bm
	bw = J
	bx = aH
	by = U
	bz = K
	bA = as
	bB = L
	bC = aG
	bD = ai
	bE = s
R:
	f1 = m.G1
	if bv != 0 {
		goto S
	}
	dM = 1
T:
	if dM != 0 {
		goto U
	}
V:
	f4 = m.G1
	if f4 == 0 {
		goto W
	}
	ct = bv
X:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(l == 7) != 0 {
		goto Y
	}
	cu = ct
Z:
	f9 = m.G1
	if f9 == 0 {
		aS = cu
		goto c
	}
	cv = cu
	O = bw
	aJ = bx
	aK = by
	aL = bz
	aM = bA
	aN = u
	aO = bB
	aP = bC
	V = at
	aQ = t
	aR = bD
	au = bE
e:
	ga = m.G1
	if ga == 0 {
		goto aa
	}
	dP = cv
	dQ = O
ab:
	ak = dP
	al = dQ
	W = aJ
	X = aK
	Y = aL
	Z = aM
	r = aN
	aa = aO
	P = aP
	ab = V
	Q = aQ
	R = aR
	ac = au
b:
	gc = m.G1
	if gc == 0 {
		goto ac
	}
	cx = ak
	bG = al
ad:
	gd = m.G1
	if bG != 0 {
		goto ae
	}
	dU = 1
af:
	if dU != 0 {
		goto ag
	}
ah:
	gg = m.G1
	if gg == 0 {
		goto ai
	}
	cy = cx
aj:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(l == 9) != 0 {
		goto ak
	}
	dW = cy
al:
	aS = dW
c:
	gl = m.G1
	if gl == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 56
	d1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = d2
	f = ef
	cz = d3
	cA = d4
	av = d5
	aw = d6
	ax = d7
	am = d8
	k = d9
	ay = ea
	az = eb
	aA = ec
	ae = ed
	s = ee
	goto k
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = I
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = H
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 56
	m.StepsLeft = b
	return 0
l:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	l = em
	goto m
n:
	eo = m.G0
	aT = eo - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = ad
	aU = f & 1
	c = aT
	goto o
p:
	if aU != 0 {
		cN = ad
		cO = aU
		goto t
	}
	eq = base.B2i32(f == 0)
	if f == 0 {
		bH = eq
		goto f
	}
	cB = f & 2
	if cB != 0 {
		bH = cB
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = base.B2i32(cC&31 == 10)
	if cC&31 == 10 {
		di = ad
		dj = f
		bc = cD
		bX = av
		bd = aw
		as = ax
		aF = am
		aG = ay
		be = az
		bf = aA
		goto D
	}
	bH = cD
f:
	bI = bH
	goto q
r:
	aV = 0
	es = m.G1
	if es == 2 {
		goto an
	}
	aW = ad
	aX = f
	bJ = 124
	cF = aV
	cG = aV
	bK = aV
ao:
	eD = m.G1
	if eD == 2 {
		goto ap
	}
	aY = aV
aq:
	eK = m.G1
	if eK == 0 {
		goto ar
	}
	aZ = bJ
	ao = cF
	a0 = cG
as:
	eM = m.G1
	cH = 0
	if base.B2i32(eM == cH)|base.B2i32(aY == cH) != 0 {
		goto at
	}
au:
	eO = m.G1
	if eO == 0 {
		goto av
	}
	a1 = aZ
	aB = a0
	a2 = bK
aw:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(aY == 1) != 0 {
		goto ax
	}
	a3 = a1
ay:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto az
	}
	cK = base.B2i32(a3 != 10)
aA:
	if cK != 0 {
		goto aB
	}
	cL = 1
aC:
	if cL != 0 {
		goto aD
	}
aE:
	eZ = m.G1
	if eZ == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e9 = m.G1
	if e9 == 1 {
		v = ad
		w = f
		x = bI
		y = av
		z = aw
		A = ax
		B = am
		C = k
		D = ay
		E = az
		F = aA
		G = ae
		H = s
		I = 0
		goto a
	}
	bP = cM
	goto s
an:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 24
	ew = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	ey = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(an)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aW = ex
	aX = eC
	bJ = ey
	cF = ez
	cG = eA
	bK = eB
	goto ao
d:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bO
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bN
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 24
	cM = 0
	goto g
ap:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aY = eJ
	goto aq
ar:
	eL = m.G0
	af = eL - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bJ
	aZ = af + 8
	ao = af
	a0 = af + 12
	goto as
at:
	cI = 1
	m.StepsLeft = b - 1
	Fn7325(m, aZ, a0, cI)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cI {
		bL = aZ
		bM = a0
		bN = bK
		bO = 0
		goto d
	}
	goto au
av:
	eP = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	a1 = eQ
	aB = eP
	a2 = ao + 4
	goto aw
ax:
	m.StepsLeft = b - 1
	eS = Fn10147(m, 3512, a1, aB, a2)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	eT = m.G1
	if eT == cJ {
		bL = a1
		bM = aB
		bN = a2
		bO = cJ
		goto d
	}
	a3 = eS
	goto ay
az:
	cK = aB
	goto aA
aB:
	cL = eU
	goto aC
aD:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(aY == 2) != 0 {
		goto aG
	}
aH:
	eY = m.G1
	if eY == 0 {
		goto aI
	}
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn7326(m, aW, aX)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bL = a3
		bM = aB
		bN = a2
		bO = 2
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = ao + 16
	cM = a3
	goto g
u:
	a4 = c + 20
	S = c + 12
	goto v
w:
	m.StepsLeft = b - 1
	fd = Fn4214(m, a4, S)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fe = m.G1
	if fe == cP {
		v = a4
		w = f
		x = S
		y = av
		z = aw
		A = ax
		B = am
		C = k
		D = ay
		E = az
		F = aA
		G = ae
		H = s
		I = cP
		goto a
	}
	n = fd
	goto x
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq
	cR = -1
	cS = f >> 1
	if cS == cR {
		aS = cR
		goto c
	}
	if cQ == 0 {
		goto aJ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bQ&16384 == 0 {
		goto aK
	}
	cU = int32(uint32(bQ)>>15) & 511
	cV = aq + 12
aL:
	fi = *(*int32)(unsafe.Add(a, _consts[86]))
	a5 = fi
	a6 = bQ
	ag = aq
	j = cV
	i = cQ
	o = cS
	d = cU
	goto z
aJ:
	if n != 0 {
		goto aM
	}
	cT = f
aN:
	aS = cT
	goto c
aM:
	cT = -1
	goto aN
aK:
	fg = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	fh = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	cU = fg
	cV = fh
	goto aL
A:
	m.StepsLeft = b - 1
	fk = Fn4117(m, a5, d, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		v = a5
		w = a6
		x = S
		y = ag
		z = j
		A = i
		B = am
		C = k
		D = o
		E = d
		F = n
		G = ae
		H = s
		I = 2
		goto a
	}
	p = fk
	goto B
C:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if ah&16384 != 0 {
		goto aO
	}
	fn = *(*int32)(unsafe.Add(a, uint32(p+16)))
	q = fn
aP:
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o | fo
	fp = base.B2i32(d < 2)
	if d < 2 {
		ak = fp
		al = a6
		W = S
		X = ag
		Y = j
		Z = i
		r = p
		aa = k
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	cW = 0
	cX = base.B2i32(cW <= o)
	if cX == cW {
		goto aQ
	}
	cY = 1
	cZ = base.B2i32(i < 2)
	if cZ == 0 {
		goto aR
	}
	dg = cZ
	T = cY
	aC = S
	aD = ag
	aE = k
aS:
	if n != 0 {
		cv = dg
		O = T
		aJ = aC
		aK = aD
		aL = j
		aM = i
		aN = p
		aO = aE
		aP = o
		V = d
		aQ = n
		aR = ah
		au = q
		goto e
	}
	fw = base.B2i32(uint32(d) <= uint32(T))
	if uint32(d) <= uint32(T) {
		ak = fw
		al = T
		W = aC
		X = aD
		Y = j
		Z = i
		r = p
		aa = aE
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	bb = (d - T) << 2
	if bb == 0 {
		ak = bb
		al = T
		W = aC
		X = aD
		Y = j
		Z = i
		r = p
		aa = aE
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	dh = q + T<<2
	base.MemoryFill(m, dh, int32(0), bb)
	ak = bb
	al = dh
	W = aC
	X = aD
	Y = j
	Z = i
	r = p
	aa = aE
	P = o
	ab = d
	Q = n
	R = ah
	ac = q
	goto b
aO:
	q = p + 12
	goto aP
aQ:
	cv = cX
	O = 1
	aJ = S
	aK = ag
	aL = j
	aM = i
	aN = p
	aO = k
	aP = o
	V = d
	aQ = n
	aR = ah
	au = q
	goto e
aR:
	c0 = i - 1
	c1 = 3
	a7 = c0 & c1
	if uint32(c1) <= uint32(i-2) {
		goto aT
	}
	c5 = ag
	c6 = k
	c7 = cY
aU:
	c8 = c7 << 2
	bU = c8 + q
	bV = j + c8
	c9 = a7
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fv
	da = 4
	db = bU + da
	bW = c9 - 1
	if bW != 0 {
		bU = db
		bV = bV + da
		c9 = bW
		goto aV
	}
	dc = db
	dd = bW
	de = c5
	df = c6
aW:
	dg = dc
	T = i
	aC = dd
	aD = de
	aE = df
	goto aS
aT:
	c2 = 0
	a8 = c2
	bR = c2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 + q
	bS = 4
	ar = a8 + j
	fq = *(*int32)(unsafe.Add(a, uint32(ar+bS)))
	*(*int32)(unsafe.Add(a, uint32(a9+bS))) = fq
	c3 = 8
	fr = *(*int32)(unsafe.Add(a, uint32(ar+c3)))
	*(*int32)(unsafe.Add(a, uint32(a9+c3))) = fr
	c4 = 12
	fs = *(*int32)(unsafe.Add(a, uint32(ar+c4)))
	*(*int32)(unsafe.Add(a, uint32(a9+c4))) = fs
	bT = 16
	ft = *(*int32)(unsafe.Add(a, uint32(ar+bT)))
	*(*int32)(unsafe.Add(a, uint32(a9+bT))) = ft
	ba = bR + bS
	if c0&-4 != ba {
		a8 = a8 + bT
		bR = ba
		goto aX
	}
	fu = base.B2i32(a7 == 0)
	if a7 == 0 {
		dc = fu
		dd = a7
		de = ar
		df = ba
		goto aW
	}
	c5 = ar
	c6 = ba
	c7 = bR + 5
	goto aU
E:
	bg = c + 20
	bh = c + 12
	goto F
G:
	m.StepsLeft = b - 1
	fz = Fn4214(m, bg, bh)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		v = bg
		w = bh
		x = bc
		y = bX
		z = bd
		A = as
		B = aF
		C = k
		D = aG
		E = be
		F = bf
		G = ae
		H = s
		I = 3
		goto a
	}
	U = fz
	goto H
I:
	bi = c + 16
	bj = c + 28
	goto J
K:
	m.StepsLeft = b - 1
	fD = Fn4214(m, bi, bj)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		v = bi
		w = bj
		x = bc
		y = U
		z = bd
		A = as
		B = aF
		C = k
		D = aG
		E = be
		F = bf
		G = ae
		H = s
		I = 4
		goto a
	}
	bk = fD
	goto L
M:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ <= bY {
		goto aY
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dk
	bl = dl
	b0 = bk
	b1 = bZ
	b2 = bY
	dm = U
aZ:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if fG&64 != 0 {
		goto a0
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	dn = fH
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+1)))
	if fI&64 != 0 {
		goto a2
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	do = fJ
a3:
	if b0 != 0 {
		goto a4
	}
	dp = b1
a5:
	fK = *(*int32)(unsafe.Add(a, _consts[86]))
	bm = fK
	J = b0
	aH = b1
	K = b2
	L = do
	at = dm
	t = dp
	ai = dn
	goto N
aY:
	bl = dk
	b0 = U
	b1 = bY
	b2 = bZ
	dm = bk
	goto aZ
a0:
	dn = bl + 12
	goto a1
a2:
	do = b3 + 12
	goto a3
a4:
	dp = b2
	goto a5
O:
	m.StepsLeft = b - 1
	fM = Fn4117(m, bm, t, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		v = bm
		w = J
		x = aH
		y = U
		z = K
		A = as
		B = aF
		C = L
		D = aG
		E = at
		F = t
		G = ai
		H = s
		I = 5
		goto a
	}
	u = fM
	goto P
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if dq&16384 != 0 {
		goto a6
	}
	fP = *(*int32)(unsafe.Add(a, uint32(u+16)))
	aj = fP
a7:
	if K <= 0 {
		goto a8
	}
	dr = 0
	if K != 1 {
		goto a9
	}
	dt = aH
	du = U
	b9 = dr
	dv = s
ba:
	ca = b9 << 2
	fU = *(*int32)(unsafe.Add(a, uint32(ca+ai)))
	fV = *(*int32)(unsafe.Add(a, uint32(ca+L)))
	*(*int32)(unsafe.Add(a, uint32(aj+ca))) = fU | fV
	cb = dt
	br = du
	N = K
	cc = b9
	cd = dv
h:
	if t <= N {
		cm = cb
		cn = br
		co = cc
		cp = L
		cq = aj
		cr = ai
		goto i
	}
	bs = (t - N) & 3
	if bs != 0 {
		goto bb
	}
	dB = bs
	dC = br
	bt = N
	dD = ai
bc:
	if 4294967292 < uint32(N-t) {
		cm = dB
		cn = dC
		co = bt
		cp = L
		cq = aj
		cr = dD
		goto i
	}
	ch = bt << 2
	dE = t - bt
	ci = L
	cj = aj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = ch + cj
	aI = ch + ci
	fX = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = fX | J
	ck = 4
	fY = *(*int32)(unsafe.Add(a, uint32(aI+ck)))
	*(*int32)(unsafe.Add(a, uint32(bu+ck))) = fY | J
	dF = 8
	fZ = *(*int32)(unsafe.Add(a, uint32(aI+dF)))
	dG = fZ | J
	*(*int32)(unsafe.Add(a, uint32(bu+dF))) = dG
	dH = 12
	f0 = *(*int32)(unsafe.Add(a, uint32(aI+dH)))
	*(*int32)(unsafe.Add(a, uint32(bu+dH))) = f0 | J
	dI = 16
	dJ = ci + dI
	dK = cj + dI
	cl = dE - ck
	if cl != 0 {
		dE = cl
		ci = dJ
		cj = dK
		goto bd
	}
	cm = ch
	cn = aI
	co = cl
	cp = dJ
	cq = dK
	cr = dG
i:
	cs = J | at
	if cs != 0 {
		goto be
	}
	dL = 8192
bf:
	*(*int32)(unsafe.Add(a, uint32(u))) = dq&-8193 | dL
	bv = base.B2i32(cs == 0)
	bw = cs
	bx = cm
	by = cn
	bz = N
	bA = co
	bB = cp
	bC = cq
	bD = cr
	bE = cd
	goto R
a6:
	aj = u + 12
	goto a7
a8:
	cb = aH
	br = U
	N = 0
	cc = as
	cd = s
	goto h
a9:
	b4 = K & 2147483646
	bn = aj
	bo = ai
	bp = L
	ds = dr
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	fR = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = fQ | fR
	b5 = 4
	fS = *(*int32)(unsafe.Add(a, uint32(bp+b5)))
	fT = *(*int32)(unsafe.Add(a, uint32(bo+b5)))
	*(*int32)(unsafe.Add(a, uint32(bn+b5))) = fS | fT
	b6 = 8
	b7 = bp + b6
	b8 = bo + b6
	bq = ds + 2
	if b4 != bq {
		bn = bn + b6
		bo = b8
		bp = b7
		ds = bq
		goto bg
	}
	if K&1 == 0 {
		cb = b8
		br = b7
		N = K
		cc = bq
		cd = b4
		goto h
	}
	dt = b8
	du = b7
	b9 = bq
	dv = b4
	goto ba
bb:
	dw = N << 2
	ce = L + dw
	dx = bs
	cf = dw + aj
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ce)))
	dy = fW | J
	*(*int32)(unsafe.Add(a, uint32(cf))) = dy
	dz = 4
	dA = cf + dz
	cg = dx - 1
	if cg != 0 {
		ce = ce + dz
		dx = cg
		cf = dA
		goto bh
	}
	dB = cg
	dC = dA
	bt = bs + N
	dD = dy
	goto bc
be:
	dL = 0
	goto bf
S:
	dM = f1
	goto T
U:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(l == 6) != 0 {
		goto bi
	}
bj:
	goto V
bi:
	m.StepsLeft = b - 1
	Fn4134(m, u)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		v = bv
		w = bw
		x = bx
		y = by
		z = bz
		A = bA
		B = u
		C = bB
		D = bC
		E = at
		F = t
		G = bD
		H = bE
		I = 6
		goto a
	}
	goto bj
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 20
	dN = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dN
	f5 = *(*int32)(unsafe.Add(a, uint32(dN)))
	ct = f5
	goto X
Y:
	m.StepsLeft = b - 1
	f7 = Fn4136(m, u)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		v = ct
		w = bw
		x = bx
		y = by
		z = bz
		A = bA
		B = u
		C = bB
		D = bC
		E = at
		F = t
		G = bD
		H = bE
		I = 7
		goto a
	}
	cu = f7
	goto Z
aa:
	gb = base.B2i32(uint32(V) <= uint32(O))
	if uint32(V) <= uint32(O) {
		ak = gb
		al = O
		W = aJ
		X = aK
		Y = aL
		Z = aM
		r = aN
		aa = aO
		P = aP
		ab = V
		Q = aQ
		R = aR
		ac = au
		goto b
	}
	bF = (V - O) << 2
	if bF == 0 {
		ak = bF
		al = O
		W = aJ
		X = aK
		Y = aL
		Z = aM
		r = aN
		aa = aO
		P = aP
		ab = V
		Q = aQ
		R = aR
		ac = au
		goto b
	}
	dO = au + O<<2
	base.MemoryFill(m, dO, int32(255), bF)
	dP = bF
	dQ = dO
	goto ab
ac:
	cw = 0
	dR = base.B2i32(Q == cw) & base.B2i32(cw <= P)
	if dR != 0 {
		goto bk
	}
	dS = cw
bl:
	dT = R&-8193 | dS
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	cx = dT
	bG = dR
	goto ad
bk:
	dS = 8192
	goto bl
ae:
	dU = gd
	goto af
ag:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(l == 8) != 0 {
		goto bm
	}
bn:
	goto ah
bm:
	m.StepsLeft = b - 1
	Fn4134(m, r)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		v = cx
		w = bG
		x = W
		y = X
		z = Y
		A = Z
		B = r
		C = aa
		D = P
		E = ab
		F = Q
		G = R
		H = ac
		I = 8
		goto a
	}
	goto bn
ai:
	dV = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dV
	gh = *(*int32)(unsafe.Add(a, uint32(dV)))
	cy = gh
	goto aj
ak:
	m.StepsLeft = b - 1
	gj = Fn4136(m, r)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		v = cy
		w = bG
		x = W
		y = X
		z = Y
		A = Z
		B = r
		C = aa
		D = P
		E = ab
		F = Q
		G = R
		H = ac
		I = 9
		goto a
	}
	dW = gj
	goto al
am:
	m.G0 = c + 32
	m.StepsLeft = b
	return aS
}
func Fn4423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cU, cV, cW, cX, cY, D, cZ, c0, c1, c2, c3, c4, d, p, bF int32
	var K, L, bG, c5, c6, c7, c8, c9, da, db, c, dc, dd, bH, al, v int32
	var de, bI, bJ, df, bK, bL, dg, r, am, N, dh, bM, O, di, an, dj int32
	var bN, bO, dk, dl, dm, dn, do, a2, dp, dq, dr, P, a3, bP, ds, dt int32
	var du, dv, dw, dx, dy, bQ, dz, Q, dA, bR, bS, dB, dC, ao, dD, bT int32
	var dE, dF, ap, dG, dH, dI, dJ, dK, dL, a4, dM, dN, dO, a5, dP, aq int32
	var dQ, bU, a6, dR, ar, dS, a7, dT, dU, bV, n, bW, bX, dV, bY, dW int32
	var bZ, R, as, s, dX, b0, S, dY, at, dZ, b1, d0, d1, d2, d3, d4 int32
	var a8, d5, d6, d7, T, a9, b2, d8, d9, ea, eb, ec, ed, ee, b3, ef int32
	var U, eg, b4, b5, eh, ei, au, ej, b6, ek, el, av, em, en, eo, ep int32
	var eq, er, ba, es, et, eu, bb, ev, aw, ew, b7, bc, ex, ax, ey, b8 int32
	var ez, eA, b9, ca, B, t, eB, cb, cc, V, W, eC, bd, X, eD, cd int32
	var eE, eF, eG, be, eH, Y, eI, eJ, ay, ce, eK, eL, eM, bf, eN, Z int32
	var eO, eP, az, eQ, cf, eR, eS, eT, bg, eU, aa, eV, eW, eX, ab, aA int32
	var eY, eZ, e0, aB, e1, e2, e3, bh, e4, l, e, aC, y, z, e5, e6 int32
	var aD, e7, e8, e9, bi, fa, aE, fb, cg, aF, fc, ch, fd, aG, bj, fe int32
	var bk, ff, fg, fh, fi, fj, ci, fk, fl, bl, cj, fm, fn, fo, fp, fq int32
	var fr, fs, ck, ft, A, cl, fu, fv, fw, E, aH, cm, fx, F, cn, fy int32
	var fz, bm, bn, fA, co, cp, fB, fC, cq, fD, cr, bo, fE, fF, fG, fH int32
	var fI, fJ, fK, cs, fL, fM, fN, ac, fO, aI, fP, ct, aJ, fQ, fR, aK int32
	var fS, cu, fT, fU, aL, fV, cv, aM, fW, cw, fX, fY, fZ, f0, f1, aN int32
	var f2, f3, f4, f5, bp, bq, br, cx, f6, f7, f8, f9, ga, gb, gc, bs int32
	var gd, ge, G, aO, aP, C, gf, cy, cz, gg, gh, gi, gj, bt, gk, bu int32
	var gl, gm, cA, gn, cB, cC, gp, gq, gr, gs, gt, gu, aQ, gv, gw, gx int32
	var cD, gy, bv, gz, w, ad, gA, cE, ae, gB, gC, u, aR, q, gD, cF int32
	var af, gE, aS, gF, cG, gG, gH, gI, gJ, gK, bw, gL, gM, gN, ag, bx int32
	var cH, gO, gP, gQ, gR, gS, gT, gU, cI, gV, ah, gW, cJ, cK, gX, gY int32
	var aT, gZ, cL, g0, g1, aU, g2, g3, g4, g5, g6, g7, by, g8, g9, ha int32
	var bz, hb, aV, hc, cM, bA, hd, he, cN, hf, hg, cO, o, H, hh, cP int32
	var hi, bB, ai, hj, cQ, hk, hl, hm, bC, hn, aj, ho, hp, aW, cR, hq int32
	var hr, hs, bD, ht, ak, hu, hv, aX, hw, cS, hx, hy, hz, bE, hA, aY int32
	var hB, hC, hD, aZ, a0, hE, hF, hG, a1, hH, hI, hJ, cT, x, hK, f int32
	var g, h, i, j, k, hL, hM, hN, hO, hP, hQ, I, hR, hS, hT int32
	var hU float64
	J = 0
	cU = m.G1
	if cU == 2 {
		goto D
	}
	d = l0
	p = l1
	bF = J
	K = J
	L = J
	bG = J
E:
	c5 = m.G1
	if c5 == 2 {
		goto F
	}
	c = J
G:
	dc = m.G1
	if dc == 0 {
		goto H
	}
	al = bF
	v = bG
I:
	de = m.G1
	if de == 0 {
		goto J
	}
	r = al
	am = K
	N = L
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	an = am
M:
	dj = m.G1
	bN = 0
	if base.B2i32(dj == bN)|base.B2i32(c == bN) != 0 {
		goto N
	}
	aq = an
O:
	dQ = m.G1
	if aq != 0 {
		goto P
	}
	bU = 1
Q:
	if bU == 0 {
		n = r
		bW = aq
		bX = N
		goto R
	}
	a6 = aq
S:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	ar = N
U:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(c == 1) != 0 {
		goto V
	}
	bV = r
W:
	n = bV
	bW = a6
	bX = ar
R:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	R = p
	as = bW
	s = bX
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	at = as
aa:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(c == 2) != 0 {
		goto ab
	}
	aw = at
ac:
	ew = m.G1
	if aw != 0 {
		goto ad
	}
	b7 = 1
ae:
	if b7 == 0 {
		ca = R
		B = aw
		t = s
		goto af
	}
	bc = aw
ag:
	ex = m.G1
	if ex == 0 {
		goto ah
	}
	ax = R
ai:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(c == 3) != 0 {
		goto aj
	}
	b9 = s
ak:
	ca = ax
	B = bc
	t = b9
af:
	eB = m.G1
	if eB == 0 {
		goto al
	}
	bd = d
	X = ca
am:
	eD = m.G1
	if n != 0 {
		goto an
	}
	cd = 1
ao:
	if cd != 0 {
		goto ap
	}
	Y = X
aq:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto ar
	}
	ay = base.B2i32(n&3 == 0)
as:
	if ay != 0 {
		goto at
	}
	ce = 1
au:
	if ce != 0 {
		goto av
	}
	Z = Y
aw:
	eO = m.G1
	if eO == 0 {
		goto ax
	}
	az = ay
ay:
	eQ = m.G1
	if az != 0 {
		goto az
	}
	cf = 1
aA:
	if cf != 0 {
		goto aB
	}
	aa = Z
aC:
	eV = m.G1
	if eV == 0 {
		goto aD
	}
	ab = az
	aA = n
aE:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 7) != 0 {
		goto aF
	}
	aB = aA
aG:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 8) != 0 {
		goto aH
	}
	bh = aa
aI:
	e4 = m.G1
	if e4 == 0 {
		x = bh
		goto b
	}
	l = ab
	e = bh
	aC = aB
	y = B
	z = t
j:
	e5 = m.G1
	if e5 == 0 {
		goto aJ
	}
	aD = aC
aK:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
	bi = aD
aM:
	fa = m.G1
	if fa != 0 {
		goto aN
	}
	aE = base.B2i32(bi == 0)
aO:
	fb = m.G1
	if fb == 0 {
		goto aP
	}
	aF = aE
aQ:
	fc = m.G1
	if fc == 0 {
		goto aR
	}
	bj = aF
aS:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 10) != 0 {
		goto aT
	}
	aI = bj
aU:
	fP = m.G1
	if fP == 0 {
		goto aV
	}
	aJ = aI
k:
	fQ = m.G1
	if fQ == 0 {
		goto aW
	}
	aK = aJ
aX:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 11) != 0 {
		goto aY
	}
	aL = aK
aZ:
	fV = m.G1
	if aL != 0 {
		goto a0
	}
	cv = 1
a1:
	if cv == 0 {
		w = e
		ad = aL
		goto d
	}
	aM = aL
r:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(c == 12) != 0 {
		goto a2
	}
	bv = e
a3:
	gz = m.G1
	if gz == 0 {
		x = bv
		goto b
	}
	w = bv
	ad = aM
d:
	gA = m.G1
	if gA == 0 {
		goto a4
	}
	u = ad
	aR = y
	q = z
a5:
	gD = m.G1
	if gD == 0 {
		goto a6
	}
	aS = aR
a7:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 13) != 0 {
		goto a8
	}
	aV = aS
a9:
	hc = m.G1
	if aV != 0 {
		goto ba
	}
	cM = 1
bb:
	if cM == 0 {
		o = u
		H = aV
		goto bc
	}
	bA = aV
bd:
	hd = m.G1
	if hd == 0 {
		goto be
	}
bf:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 14) != 0 {
		goto bg
	}
	cO = u
bh:
	o = cO
	H = bA
bc:
	hh = m.G1
	if hh == 0 {
		goto bi
	}
	bB = l
	ai = w
bj:
	hj = m.G1
	if o != 0 {
		goto bk
	}
	cQ = 1
bl:
	if cQ != 0 {
		goto bm
	}
	aj = ai
bn:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto bo
	}
	aW = base.B2i32(o&3 == 0)
bp:
	if aW != 0 {
		goto bq
	}
	cR = 1
br:
	if cR != 0 {
		goto bs
	}
	ak = aj
bt:
	hu = m.G1
	if hu == 0 {
		goto bu
	}
	aX = aW
bv:
	hw = m.G1
	if aX != 0 {
		goto bw
	}
	cS = 1
bx:
	if cS != 0 {
		goto by
	}
	aY = ak
bz:
	hB = m.G1
	if hB == 0 {
		goto bA
	}
	aZ = aX
	a0 = o
bB:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(c == 18) != 0 {
		goto bC
	}
	a1 = aY
bD:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(c == 19) != 0 {
		goto bE
	}
	cT = a1
bF:
	x = cT
b:
	hK = m.G1
	if hK == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(D)))
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = cZ
	p = c4
	bF = c0
	K = c1
	L = c2
	bG = c3
	goto E
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = k
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = v
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 24
	m.StepsLeft = b
	return 0
F:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	c = db
	goto G
H:
	dd = m.G0
	bH = dd - 48
	m.G0 = bH
	al = base.B2i32(p == 0)
	v = bH
	goto I
J:
	if al != 0 {
		l = d
		e = p
		aC = al
		y = K
		z = L
		goto j
	}
	bI = p & 3
	if bI != 0 {
		l = d
		e = p
		aC = bI
		y = K
		z = L
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	df = base.B2i32(bJ&31 != 14)
	if bJ&31 != 14 {
		l = d
		e = p
		aC = df
		y = K
		z = L
		goto j
	}
	bK = 12
	bL = *(*int32)(unsafe.Add(a, uint32(p+bK)))
	dg = *(*int32)(unsafe.Add(a, uint32(d+bK)))
	r = dg
	am = base.B2i32(bL != 1)
	N = bL
	goto K
L:
	if am != 0 {
		a6 = am
		goto S
	}
	if r == 0 {
		goto s
	}
	if r&3 != 0 {
		goto s
	}
	O = r + 4
e:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	an = di
	goto M
s:
	switch r {
	case 0:
		O = 28505444
		goto e
	default:
	case 2:
		goto bH
	case 6:
		goto bI
	}
	if r&1 != 0 {
		goto bJ
	}
	bM = 28506972
bK:
	O = bM
	goto e
bI:
	O = 28505440
	goto e
bH:
	O = 28505436
	goto e
bJ:
	bM = 28505372
	goto bK
N:
	bO = 0
	dk = m.G1
	if dk == 2 {
		goto bL
	}
	P = an
	a3 = 45
	bP = bO
bM:
	ds = m.G1
	if ds == 2 {
		goto bN
	}
	bQ = bO
bO:
	dz = m.G1
	if dz == 0 {
		goto bP
	}
	Q = bP
bQ:
	dA = m.G1
	bR = 0
	if base.B2i32(dA == bR)|base.B2i32(bQ == bR) != 0 {
		goto bR
	}
	ao = P
bS:
	dD = m.G1
	if dD == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dP = m.G1
	if dP == 1 {
		f = d
		g = p
		h = r
		i = an
		j = N
		k = 0
		goto a
	}
	aq = a5
	goto O
bL:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(a2)))
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = dp
	a3 = dq
	bP = dr
	goto bM
bU:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bS
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = Q
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	a5 = 0
	goto l
bN:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bQ = dy
	goto bO
bP:
	if P != 0 {
		Q = 0
		goto bQ
	}
	a5 = 1
	goto l
bR:
	bS = 0
	m.StepsLeft = b - 1
	dB = Fn10763(m, P, a3, bS)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto bU
	}
	ao = dB
	goto bS
bT:
	if ao == 0 {
		ap = Q
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if bT == 0 {
		ap = Q
		goto m
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if dE&15 == 7 {
		ap = Q
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(uint32(dF)>>20) & 1
m:
	a5 = ap
	goto l
P:
	bU = dQ
	goto Q
T:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = N
	ar = v + 32
	goto U
V:
	a7 = 1
	m.StepsLeft = b - 1
	dT = Fn10772(m, r, 45, a7, ar)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == a7 {
		f = d
		g = p
		h = r
		i = a6
		j = ar
		k = a7
		goto a
	}
	bV = dT
	goto W
X:
	bY = 16
	dW = *(*int32)(unsafe.Add(a, uint32(d+bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p+bY)))
	R = bZ
	as = base.B2i32(bZ != 1)
	s = dW
	goto Y
Z:
	if as != 0 {
		bc = as
		goto ag
	}
	if s == 0 {
		goto t
	}
	if s&3 != 0 {
		goto t
	}
	S = s + 4
f:
	dY = *(*int32)(unsafe.Add(a, uint32(S)))
	at = dY
	goto aa
t:
	switch s {
	case 0:
		S = 28505444
		goto f
	default:
	case 2:
		goto bV
	case 6:
		goto bW
	}
	if s&1 != 0 {
		goto bX
	}
	b0 = 28506972
bY:
	S = b0
	goto f
bW:
	S = 28505440
	goto f
bV:
	S = 28505436
	goto f
bX:
	b0 = 28505372
	goto bY
ab:
	b1 = 0
	d0 = m.G1
	if d0 == 2 {
		goto bZ
	}
	T = at
	a9 = 45
	b2 = b1
b0:
	d8 = m.G1
	if d8 == 2 {
		goto b1
	}
	b3 = b1
b2:
	ef = m.G1
	if ef == 0 {
		goto b3
	}
	U = b2
b4:
	eg = m.G1
	b4 = 0
	if base.B2i32(eg == b4)|base.B2i32(b3 == b4) != 0 {
		goto b5
	}
	au = T
b6:
	ej = m.G1
	if ej == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ev = m.G1
	if ev == 1 {
		f = d
		g = R
		h = n
		i = at
		j = s
		k = 2
		goto a
	}
	aw = bb
	goto ac
bZ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	T = d5
	a9 = d6
	b2 = d7
	goto b0
b8:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = b5
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = T
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = U
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bb = 0
	goto n
b1:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b3 = ee
	goto b2
b3:
	if T != 0 {
		U = 0
		goto b4
	}
	bb = 1
	goto n
b5:
	b5 = 0
	m.StepsLeft = b - 1
	eh = Fn10763(m, T, a9, b5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto b8
	}
	au = eh
	goto b6
b7:
	if au == 0 {
		av = U
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(au+8)))
	if b6 == 0 {
		av = U
		goto o
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if ek&15 == 7 {
		av = U
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(uint32(el)>>20) & 1
o:
	bb = av
	goto n
ad:
	b7 = ew
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	ax = v + 16
	goto ai
aj:
	b8 = 1
	m.StepsLeft = b - 1
	ez = Fn10772(m, s, 45, b8, ax)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b8 {
		f = d
		g = ax
		h = n
		i = bc
		j = s
		k = 3
		goto a
	}
	b9 = ez
	goto ak
al:
	if d == 0 {
		goto u
	}
	if d&3 != 0 {
		goto u
	}
	V = d
	W = d + 4
g:
	eC = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = V
	X = eC
	goto am
u:
	switch d {
	case 0:
		V = d
		W = 28505444
		goto g
	default:
	case 2:
		goto b9
	case 6:
		goto ca
	}
	cb = d & 1
	if cb != 0 {
		goto cb
	}
	cc = 28506972
cc:
	V = cb
	W = cc
	goto g
ca:
	V = d
	W = 28505440
	goto g
b9:
	V = d
	W = 28505436
	goto g
cb:
	cc = 28505372
	goto cc
an:
	cd = eD
	goto ao
ap:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(c == 4) != 0 {
		goto cd
	}
	be = X
ce:
	eH = m.G1
	if eH == 0 {
		x = be
		goto b
	}
	Y = be
	goto aq
cd:
	m.StepsLeft = b - 1
	eF = Fn4412(m, X, n, t)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		f = bd
		g = X
		h = n
		i = B
		j = t
		k = 4
		goto a
	}
	be = eF
	goto ce
ar:
	ay = bd
	goto as
at:
	ce = eI
	goto au
av:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 5) != 0 {
		goto cf
	}
	bf = Y
cg:
	eN = m.G1
	if eN == 0 {
		x = bf
		goto b
	}
	Z = bf
	goto aw
cf:
	m.StepsLeft = b - 1
	eL = Fn4412(m, Y, n, t)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = ay
		g = Y
		h = n
		i = B
		j = t
		k = 5
		goto a
	}
	bf = eL
	goto cg
ax:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	az = base.B2i32(eP&31 == 14)
	goto ay
az:
	cf = eQ
	goto aA
aB:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 6) != 0 {
		goto ch
	}
	bg = Z
ci:
	eU = m.G1
	if eU == 0 {
		x = bg
		goto b
	}
	aa = bg
	goto aC
ch:
	m.StepsLeft = b - 1
	eS = Fn4412(m, Z, n, t)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		f = az
		g = Z
		h = n
		i = B
		j = t
		k = 6
		goto a
	}
	bg = eS
	goto ci
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	eX = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ab = eW
	aA = eX
	goto aE
aF:
	m.StepsLeft = b - 1
	eZ = Fn4418(m, aA, t)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		f = ab
		g = aa
		h = aA
		i = B
		j = t
		k = 7
		goto a
	}
	aB = eZ
	goto aG
aH:
	m.StepsLeft = b - 1
	e2 = Fn4412(m, aa, ab, aB)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = ab
		g = aa
		h = aB
		i = B
		j = t
		k = 8
		goto a
	}
	bh = e2
	goto aI
aJ:
	e6 = *(*int32)(unsafe.Add(a, _consts[87]))
	aD = e6
	goto aK
aL:
	m.StepsLeft = b - 1
	e8 = Fn7537(m, e, aD)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = l
		g = e
		h = aD
		i = y
		j = z
		k = 9
		goto a
	}
	bi = e8
	goto aM
aN:
	aE = bi
	goto aO
aP:
	if aE != 0 {
		aM = aE
		goto r
	}
	cg = e & 1
	if cg != 0 {
		w = e
		ad = cg
		goto d
	}
	aF = base.B2i32(e == 0)
	goto aQ
aR:
	if aF != 0 {
		aJ = aF
		goto k
	}
	ch = e & 2
	if ch != 0 {
		aJ = ch
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = fd&31 - 4
	switch aG {
	case 0, 6, 11:
		w = e
		ad = aG
		goto d
	default:
		aJ = aG
		goto k
	case 10:
	}
	bj = aG
	goto aS
aT:
	bk = 0
	ff = m.G1
	if ff == 2 {
		goto cj
	}
	bl = e
	cj = bk
ck:
	fm = m.G1
	if fm == 2 {
		goto cl
	}
	ck = bk
cm:
	ft = m.G1
	if ft == 0 {
		goto cn
	}
	E = bl
	aH = cj
	cm = bk
co:
	fx = m.G1
	if fx == 0 {
		goto cp
	}
	bn = aH
cq:
	fA = m.G1
	co = 0
	if base.B2i32(fA == co)|base.B2i32(ck == co) != 0 {
		goto cr
	}
	cq = E
cs:
	fD = m.G1
	if fD != 0 {
		goto ct
	}
	cr = base.B2i32(cq != 0)
cu:
	bo = cr
v:
	fE = m.G1
	if fE == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fO = m.G1
	if fO == 1 {
		f = l
		g = e
		h = bj
		i = y
		j = z
		k = 10
		goto a
	}
	aI = ac
	goto aU
cj:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(ci)))
	fl = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	bl = fk
	cj = fl
	goto ck
cw:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bn
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	ac = 0
	goto c
cl:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ck = fs
	goto cm
cn:
	A = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	if A&1 != 0 {
		goto w
	}
	cl = A & 2
	if A == 0 {
		goto x
	}
	if cl != 0 {
		goto x
	}
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	switch fu&31 - 4 {
	case 0:
		goto cx
	default:
	case 6:
		goto w
	case 11:
		goto cy
	}
x:
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	E = A
	aH = fw & 32
	cm = cl
	goto co
cy:
	fv = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ac = base.B2i32(fv == 1)
	goto c
cx:
	hU = *(*float64)(unsafe.Add(a, uint32(A+12)))
	ac = base.F64_eq(hU, float64(0))
	goto c
w:
	ac = base.B2i32(A == 1)
	goto c
cp:
	if aH != 0 {
		bm = aH
		goto y
	}
	F = 0
	if base.B2i32(cm == F) == base.B2i32(E == F) {
		bo = F
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E+4)))
	fy = *(*int32)(unsafe.Add(a, _consts[15]))
	if cn == fy {
		bm = F
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, _consts[89]))
	if fz == cn {
		bo = F
		goto v
	}
	bm = F
y:
	bn = bm
	goto cq
cr:
	cp = 1
	m.StepsLeft = b - 1
	fB = Fn10770(m, E, cp)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == cp {
		goto cw
	}
	cq = fB
	goto cs
ct:
	cr = bn
	goto cu
cv:
	ac = bo
	goto c
aV:
	ct = base.B2i32(aI == 0)
	if aI == 0 {
		aM = ct
		goto r
	}
	w = e
	ad = ct
	goto d
aW:
	fR = *(*int32)(unsafe.Add(a, _consts[90]))
	aK = fR
	goto aX
aY:
	cu = 0
	m.StepsLeft = b - 1
	fT = Fn10772(m, e, aK, cu, cu)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		f = l
		g = e
		h = aK
		i = y
		j = z
		k = 11
		goto a
	}
	aL = fT
	goto aZ
a0:
	cv = fV
	goto a1
a2:
	cw = 0
	fX = m.G1
	if fX == 2 {
		goto cz
	}
	bp = l
	bq = e
	br = 45
	cx = cw
cA:
	f6 = m.G1
	if f6 == 2 {
		goto cB
	}
	bs = cw
cC:
	gd = m.G1
	if gd == 0 {
		goto cD
	}
	aO = bp
	aP = bq
	C = cx
cE:
	gf = m.G1
	cy = 0
	if base.B2i32(gf == cy)|base.B2i32(bs == cy) != 0 {
		goto cF
	}
cG:
	gh = m.G1
	if gh == 0 {
		goto cH
	}
	bt = aO
cI:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(bs == 1) != 0 {
		goto cJ
	}
	cA = aP
cK:
	gn = m.G1
	if gn == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gy = m.G1
	if gy == 1 {
		f = l
		g = e
		h = aM
		i = y
		j = z
		k = 12
		goto a
	}
	bv = cD
	goto a3
cz:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 16
	f1 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bp = f2
	bq = f3
	br = f4
	cx = f5
	goto cA
A:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cC
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cB
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = C
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	cD = 0
	goto z
cB:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bs = gc
	goto cC
cD:
	ge = m.G0
	G = ge - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bp
	aO = G + 12
	aP = G + 8
	C = G
	goto cE
cF:
	cz = 1
	m.StepsLeft = b - 1
	Fn7325(m, aO, aP, cz)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == cz {
		cB = aO
		cC = 0
		goto A
	}
	goto cG
cH:
	gi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bt = gj
	goto cI
cJ:
	bu = 1
	m.StepsLeft = b - 1
	gl = Fn10772(m, bt, br, bu, C)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == bu {
		cB = bt
		cC = bu
		goto A
	}
	cA = gl
	goto cK
cL:
	m.G0 = C + 16
	cD = cA
	goto z
a4:
	if l == 0 {
		goto B
	}
	if l&3 != 0 {
		goto B
	}
	ae = l + 4
h:
	gB = *(*int32)(unsafe.Add(a, uint32(ae)))
	gC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	u = gC
	aR = base.B2i32(w != 1)
	q = gB
	goto a5
B:
	switch l {
	case 0:
		ae = 28505444
		goto h
	default:
	case 2:
		goto cM
	case 6:
		goto cN
	}
	if l&1 != 0 {
		goto cO
	}
	cE = 28506972
cP:
	ae = cE
	goto h
cN:
	ae = 28505440
	goto h
cM:
	ae = 28505436
	goto h
cO:
	cE = 28505372
	goto cP
a6:
	if aR != 0 {
		bA = aR
		goto bd
	}
	if u == 0 {
		goto C
	}
	if u&3 != 0 {
		goto C
	}
	af = u + 4
i:
	gE = *(*int32)(unsafe.Add(a, uint32(af)))
	aS = gE
	goto a7
C:
	switch u {
	case 0:
		af = 28505444
		goto i
	default:
	case 2:
		goto cQ
	case 6:
		goto cR
	}
	if u&1 != 0 {
		goto cS
	}
	cF = 28506972
cT:
	af = cF
	goto i
cR:
	af = 28505440
	goto i
cQ:
	af = 28505436
	goto i
cS:
	cF = 28505372
	goto cT
a8:
	cG = 0
	gG = m.G1
	if gG == 2 {
		goto cU
	}
	ag = aS
	bx = 45
	cH = cG
cV:
	gO = m.G1
	if gO == 2 {
		goto cW
	}
	cI = cG
cX:
	gV = m.G1
	if gV == 0 {
		goto cY
	}
	ah = cH
cZ:
	gW = m.G1
	cJ = 0
	if base.B2i32(gW == cJ)|base.B2i32(cI == cJ) != 0 {
		goto c0
	}
	aT = ag
c1:
	gZ = m.G1
	if gZ == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hb = m.G1
	if hb == 1 {
		f = l
		g = w
		h = u
		i = aS
		j = q
		k = 13
		goto a
	}
	aV = bz
	goto a9
cU:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bw)))
	gM = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ag = gL
	bx = gM
	cH = gN
	goto cV
c3:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cK
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ag
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = ah
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	bz = 0
	goto p
cW:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cI = gU
	goto cX
cY:
	if ag != 0 {
		ah = 0
		goto cZ
	}
	bz = 1
	goto p
c0:
	cK = 0
	m.StepsLeft = b - 1
	gX = Fn10763(m, ag, bx, cK)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto c3
	}
	aT = gX
	goto c1
c2:
	if aT == 0 {
		aU = ah
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if cL == 0 {
		aU = ah
		goto q
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if g0&15 == 7 {
		aU = ah
		goto q
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = int32(uint32(g1)>>20) & 1
q:
	bz = aU
	goto p
ba:
	cM = hc
	goto bb
be:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto bf
bg:
	cN = 1
	m.StepsLeft = b - 1
	hf = Fn10772(m, u, 45, cN, v)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == cN {
		f = l
		g = w
		h = u
		i = bA
		j = q
		k = 14
		goto a
	}
	cO = hf
	goto bh
bi:
	cP = l + 16
	hi = *(*int32)(unsafe.Add(a, uint32(cP)))
	bB = cP
	ai = hi
	goto bj
bk:
	cQ = hj
	goto bl
bm:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(c == 15) != 0 {
		goto c4
	}
	bC = ai
c5:
	hn = m.G1
	if hn == 0 {
		x = bC
		goto b
	}
	aj = bC
	goto bn
c4:
	m.StepsLeft = b - 1
	hl = Fn4412(m, q, o, ai)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		f = bB
		g = ai
		h = o
		i = H
		j = q
		k = 15
		goto a
	}
	bC = hl
	goto c5
bo:
	aW = bB
	goto bp
bq:
	cR = ho
	goto br
bs:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(c == 16) != 0 {
		goto c6
	}
	bD = aj
c7:
	ht = m.G1
	if ht == 0 {
		x = bD
		goto b
	}
	ak = bD
	goto bt
c6:
	m.StepsLeft = b - 1
	hr = Fn4412(m, q, o, aj)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		f = aW
		g = aj
		h = o
		i = H
		j = q
		k = 16
		goto a
	}
	bD = hr
	goto c7
bu:
	hv = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = base.B2i32(hv&31 == 14)
	goto bv
bw:
	cS = hw
	goto bx
by:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(c == 17) != 0 {
		goto c8
	}
	bE = ak
c9:
	hA = m.G1
	if hA == 0 {
		x = bE
		goto b
	}
	aY = bE
	goto bz
c8:
	m.StepsLeft = b - 1
	hy = Fn4412(m, q, o, ak)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		f = aX
		g = ak
		h = o
		i = H
		j = q
		k = 17
		goto a
	}
	bE = hy
	goto c9
bA:
	hC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	hD = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aZ = hC
	a0 = hD
	goto bB
bC:
	m.StepsLeft = b - 1
	hF = Fn4418(m, a0, aY)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		f = aZ
		g = aY
		h = a0
		i = H
		j = q
		k = 18
		goto a
	}
	a1 = hF
	goto bD
bE:
	m.StepsLeft = b - 1
	hI = Fn4412(m, q, aZ, a1)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		f = aZ
		g = a1
		h = a0
		i = H
		j = q
		k = 19
		goto a
	}
	cT = hI
	goto bF
bG:
	m.G0 = v + 48
	m.StepsLeft = b
	return x
}
func Fn4617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, gd, ge, gf, gg, gh, D, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, g, ar, h, dw, b0, dx, i, aB, f, c, d, gu, gv, gw int32
	var gx, gy, gz, gA, j, gB, gC, b1, dy, gD, b2, dz, gE, gF, a0, e int32
	var gG, a1, dA, gH, aC, dB, dC, dD, b3, aD, dE, dF, dG, dH, b4, b5 int32
	var b6, gI, dI, dJ, dK, gJ, gK, gL, gM, gN, b7, gO, gP, gQ, a2, b8 int32
	var b9, gR, gS, gT, gU, gV, gW, gX, ca, gY, dL, gZ, g0, cb, g1, dM int32
	var g2, g3, dN, dO, g4, g5, g6, g7, g8, g9, cc, ha, hb, hc, hd, he int32
	var aE, dP, dQ, hf, dR, hg, hh, cd, hi, a3, aF, dS, dT, dU, dV, dW int32
	var Z, as, x, w, hj, hk, dX, ce, dY, hl, hm, hn, a4, ho, hp, dZ int32
	var hq, aa, hr, d0, d1, d2, cf, d3, hs, ht, cg, ch, ci, d4, hu, hv int32
	var d5, cj, d6, hw, hx, a5, hy, d7, hz, aG, hA, hB, hC, hD, hE, aH int32
	var hF, hG, hH, hI, hJ, aI, at, d8, d9, ck, hK, hL, hM, hN, hO, hP int32
	var hQ, a6, hR, hS, ea, hT, hU, cl, ab, hV, a7, hW, eb, hX, hY, a8 int32
	var hZ, h0, a9, h1, h2, ec, h3, cm, h4, h5, h6, cn, co, cp, h7, ed int32
	var h8, h9, ia, cq, cr, cs, ct, cu, ib, ic, id, ie, ig, ih, aJ, ii int32
	var ij, ik, il, im, ba, in, io, ip, ai, iq, ir, ee, cv, ef, is, eg int32
	var eh, cw, cx, bb, it, ei, ej, y, iu, cy, iv, ek, el, iw, bc, ix int32
	var em, en, iy, iz, bd, be, iA, eo, iB, iC, iD, iE, iF, cz, iG, iH int32
	var iI, aK, cA, ep, iJ, iK, iL, iM, iN, iO, iP, eq, iQ, aL, iR, er int32
	var es, iS, iT, bf, iU, et, iV, iW, bg, iX, iY, iZ, i0, i1, i2, cB int32
	var i3, i4, i5, cC, i6, aM, i7, eu, i8, ev, cD, i9, aN, bh, ew, ex int32
	var ey, ja, ez, eA, jb, eB, eC, eD, k, cE, z, A, E, F, jc, jd int32
	var je, G, jf, bi, jg, jh, eE, eF, ji, jj, bj, jk, eG, jl, jm, jn int32
	var jo, jp, cF, jq, jr, js, aO, cG, eH, jt, ju, jv, jw, jx, jy, jz int32
	var eI, jA, aP, jB, eJ, eK, jC, jD, bk, jE, eL, jF, jG, bl, jH, jI int32
	var jJ, jK, jL, jM, cH, jN, jO, jP, cI, jQ, bm, jR, eM, cJ, jS, bn int32
	var jT, jU, jV, jW, jX, aQ, jY, jZ, j0, j1, j2, cK, cL, bo, eN, eO int32
	var j3, j4, j5, j6, j7, j8, j9, eP, ka, kb, cM, eQ, cN, cO, kc, eR int32
	var kd, ke, eS, kf, kg, kh, ki, kj, kk, kl, aR, km, kn, ko, eT, kp int32
	var bp, kq, kr, eU, eV, J, ac, aj, bq, eW, B, eX, ak, ks, eY, cP int32
	var au, kt, eZ, ku, kv, e0, e1, e2, e3, br, cQ, cR, kw, kx, ky, kz int32
	var kA, kB, e4, kC, kD, bs, cS, kE, kF, kG, kH, kI, kJ, kK, kL, e5 int32
	var kM, kN, e6, kO, kP, kQ, kR, kS, kT, kU, e7, kV, kW, kX, e8, kY int32
	var cT, kZ, K, al, bt, cU, k0, e9, bu, av, k1, bv, bw, bx, k2, cV int32
	var k3, k4, k5, k6, k7, cW, k8, k9, la, aS, fa, fb, lb, lc, ld, le int32
	var lf, lg, lh, fc, li, fd, lj, by, bz, lk, fe, cX, ll, lm, am, ln int32
	var cY, ff, lo, fg, fh, lp, lq, lr, ls, lt, lu, cZ, lv, lw, lx, fi int32
	var ly, c0, lz, T, aT, lA, lB, fj, fk, fl, fm, bA, c1, c2, lC, lD int32
	var lE, fn, c3, c4, c5, c6, lF, an, aw, ax, U, lG, lH, fo, bB, lI int32
	var lJ, lK, lL, lM, lN, fp, lO, lP, bC, c7, lQ, lR, lS, lT, lU, lV int32
	var lW, lX, fq, lY, lZ, fr, l3, l4, l5, l6, l7, l8, l9, fs, ma, mb int32
	var mc, ft, md, fu, ad, ae, af, V, ag, ah, W, X, me, fv, aU, bD int32
	var ay, fw, bE, aV, mf, fx, mg, mh, fy, mi, aW, bF, bG, mj, mk, ml int32
	var mm, mn, mo, bH, mp, mq, mr, ms, bI, c8, c9, da, mt, mu, mv, mw int32
	var mx, my, mz, mA, fz, fA, mB, mC, fB, mD, mE, mF, mG, mH, mI, mJ int32
	var bJ, mK, mL, mM, fC, mN, db, mO, aX, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, mP, fD, mQ, mR, mS, mT, mU, dc, mV, mW, mX, bS, dd, de, mY int32
	var mZ, m0, m1, m2, m3, m4, df, m5, fE, m6, m7, dg, m8, fF, m9, na int32
	var fG, fH, nb, nc, nd, ne, nf, ng, dh, nh, ni, nj, nk, nl, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, nm, fR, C, Y, H, L, N, O, P int32
	var Q, R, nn, no, bT, np, fS, fT, nq, nr, ns, nt, nu, bU, nv, nw int32
	var nx, ny, di, dj, dk, dl, nz, nA, nB, nC, nD, nE, nF, nG, fU, fV int32
	var nH, nI, ao, nJ, nK, nL, nM, nN, nO, nP, nQ, bV, nR, nS, nT, fW int32
	var nU, bW, nV, bX, nW, nX, nY, nZ, n0, az, n1, n2, n3, n4, n5, n6 int32
	var dm, bY, dn, aY, do, fX, n7, n8, n9, oa, ob, oc, od, dp, oe, of int32
	var ap, dq, bZ, dr, aZ, og, fY, ds, oh, fZ, f0, oi, oj, dt, ok, f1 int32
	var du, dv, ol, om, f2, on, f3, oo, f4, f5, f6, f7, op, oq, or, os int32
	var ot, ou, aA, ov, ow, ox, f8, oy, f9, oz, ga, gb, gc, aq, oA, l int32
	var n, o, p, q, r, s, t, u, v, oB, oC, oD, oE, oF, oG, I int32
	var oH, oI, oJ int32
	_ = h8
	S = 0
	gd = m.G1
	if gd == 2 {
		goto A
	}
	g = l0
	ar = l1
	h = l2
	dw = S
	b0 = S
	dx = S
	i = S
	aB = S
	f = S
	c = S
	d = S
B:
	gu = m.G1
	if gu == 2 {
		goto C
	}
	j = S
D:
	gB = m.G1
	if gB == 0 {
		goto E
	}
	a0 = dw
	e = dx
F:
	gG = m.G1
	if gG == 0 {
		goto G
	}
	b4 = ar
	b5 = a0
	b6 = b0
H:
	gI = m.G1
	dI = 0
	if base.B2i32(gI == dI)|base.B2i32(j == dI) != 0 {
		goto I
	}
J:
	he = m.G1
	if he == 0 {
		goto K
	}
	aE = b4
	dP = b5
	dQ = b6
L:
	hf = m.G1
	if hf == 0 {
		goto M
	}
	dT = aE
	dU = dP
	dV = dQ
	dW = aB
N:
	Z = dT
	as = dU
	x = dV
	w = dW
O:
	hj = m.G1
	if hj == 0 {
		goto P
	}
	a4 = g
Q:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(j == 1) != 0 {
		goto R
	}
	aa = a4
S:
	hr = m.G1
	if hr == 0 {
		goto T
	}
	d4 = aa
U:
	hu = m.G1
	if hu == 0 {
		goto V
	}
	a5 = d4
W:
	hy = m.G1
	if a5 != 0 {
		goto X
	}
	d7 = 1
Y:
	if d7 != 0 {
		goto Z
	}
aa:
	im = m.G1
	if im != 0 {
		goto ab
	}
	ba = e + 4
ac:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(j == 3) != 0 {
		goto ad
	}
	ai = ba
ae:
	iq = m.G1
	if iq == 0 {
		goto af
	}
	eg = Z
	eh = as
ag:
	cw = ai
	cx = eg
	bb = eh
k:
	it = m.G1
	if it == 0 {
		goto ah
	}
ai:
	ei = cw
	ej = cx
	y = bb
aj:
	iu = m.G1
	if iu == 0 {
		goto ak
	}
	bd = ei
	be = ej
al:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(j == 4) != 0 {
		goto am
	}
	aM = x
an:
	i7 = m.G1
	if i7 == 0 {
		goto ao
	}
	k = bd
	cE = be
	z = y
	A = aM
	E = i
	F = w
ap:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(j == 5) != 0 {
		goto aq
	}
	G = f
ar:
	jf = m.G1
	if jf != 0 {
		goto as
	}
	bi = base.B2i32(G != 43)
at:
	jg = m.G1
	if jg == 0 {
		goto au
	}
	bj = bi
av:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(j == 6) != 0 {
		goto aw
	}
	bm = bj
ax:
	jR = m.G1
	if jR == 0 {
		goto ay
	}
	cJ = bm
az:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(j == 7) != 0 {
		goto aA
	}
	bp = cJ
aB:
	kq = m.G1
	if kq == 0 {
		goto aC
	}
	eU = bp
	eV = F
	J = c
	ac = d
aD:
	aj = k
	bq = eU
	eW = z
	B = A
	eX = E
	ak = eV
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = m.G1
	if ks == 0 {
		goto aF
	}
	cP = eW
	au = eX
aG:
	kt = m.G1
	if kt == 0 {
		goto aH
	}
	br = bq
	cQ = cP
	cR = au
aI:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(j == 8) != 0 {
		goto aJ
	}
	cT = aj
aK:
	kZ = m.G1
	if kZ == 0 {
		aq = cT
		goto d
	}
	K = cT
	al = br
	bt = cQ
	cU = cR
l:
	k0 = m.G1
	if k0 == 0 {
		goto aL
	}
	bu = bt
	av = cU
aM:
	k1 = m.G1
	if k1 == 0 {
		goto aN
	}
	bw = bu
	bx = ak
aO:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(j == 9) != 0 {
		goto aP
	}
	c0 = bw
aQ:
	lz = m.G1
	if lz == 0 {
		bA = c0
		c1 = av
		c2 = bx
		goto aR
	}
	T = c0
	aT = bx
aS:
	lA = m.G1
	if lA == 0 {
		goto aT
	}
	fm = av
aU:
	bA = T
	c1 = fm
	c2 = aT
aR:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(j == 10) != 0 {
		goto aV
	}
	fn = K
aW:
	c3 = fn
	c4 = bA
	c5 = c1
	c6 = c2
aX:
	lF = m.G1
	if lF == 0 {
		goto aY
	}
	an = c3
	aw = c4
	ax = c5
	U = c6
e:
	lG = m.G1
	if lG == 0 {
		goto aZ
	}
	bB = al
a0:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(j == 11) != 0 {
		goto a1
	}
	fu = an
a2:
	ad = fu
	ae = bB
	af = aw
	V = B
	ag = ax
	ah = U
	W = J
	X = ac
c:
	me = m.G1
	if me == 0 {
		goto a3
	}
	fv = af
	aU = ag
	bD = ah
a4:
	ay = ad
	fw = ae
	bE = fv
	aV = V
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = m.G1
	if mf == 0 {
		goto a6
	}
	aW = fw
	bF = bE
	bG = aV
a7:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(j == 12) != 0 {
		goto a8
	}
	db = ay
a9:
	mO = m.G1
	if mO == 0 {
		ay = db
		fw = aW
		bE = bF
		aV = bG
		goto a5
	}
	aX = db
	bK = aW
	bL = bF
	bM = bG
	bN = aU
	bO = bD
	bP = G
	bQ = W
	bR = X
m:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
bb:
	nl = m.G1
	if nl == 0 {
		goto bc
	}
	fI = aX
	fJ = bK
	fK = bL
	fL = bM
	fM = bN
	fN = bO
	fO = bP
	fP = bQ
	fQ = bR
bd:
	nm = m.G1
	if nm == 0 {
		goto be
	}
	fR = fI
bf:
	C = fR
	Y = fJ
	H = fK
	L = fL
	N = fM
	O = fN
	P = fO
	Q = fP
	R = fQ
b:
	nn = m.G1
	if nn == 0 {
		goto bg
	}
	bT = Y
bh:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(j == 14) != 0 {
		goto bi
	}
	bW = H
bj:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(j == 15) != 0 {
		goto bk
	}
	f9 = C
bl:
	oz = m.G1
	if oz == 0 {
		goto bm
	}
	gc = f9
bn:
	aq = gc
d:
	oA = m.G1
	if oA == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 44
	gh = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gn = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gp = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gq = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gr = *(*int32)(unsafe.Add(a, uint32(D)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = gi
	ar = gt
	h = gj
	dw = gk
	b0 = gl
	dx = gm
	i = gn
	aB = gp
	f = gq
	c = gr
	d = gs
	goto B
a:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = v
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 4
	oG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = u
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 44
	m.StepsLeft = b
	return 0
C:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	j = gA
	goto D
E:
	gC = m.G0
	b1 = 16
	dy = gC - b1
	m.G0 = dy
	gD = m.G0
	b2 = gD - b1
	m.G0 = b2
	m.StepsLeft = b - 1
	dz = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dz
	gE = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	m.StepsLeft = b - 1
	gF = Fn10719(m, gE)
	a = m.M
	b = m.StepsLeft
	m.G0 = b2 + b1
	a0 = base.B2i32(base.B2i32(gF != 0) == 0)
	e = dy
	goto F
G:
	if a0 != 0 {
		aE = ar
		dP = a0
		dQ = b0
		goto L
	}
	a1 = 0
	dA = base.B2i32(g < a1)
	if dA == a1 {
		goto bp
	}
	dF = ar
	dG = dA
	dH = a1
bq:
	b4 = dF
	b5 = dG
	b6 = dH
	goto H
bp:
	if g != 0 {
		goto br
	}
	aC = a1
	dB = 2
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dB
	if uint32(g) <= uint32(aC) {
		goto bt
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC<<2+ar)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dD
	b3 = dD
	aD = aC + 1
bu:
	dE = base.B2i32(g == aD)
	if g == aD {
		Z = dE
		as = b3
		x = aD
		w = aB
		goto O
	}
	dF = dE
	dG = b3
	dH = aD
	goto bq
br:
	gH = *(*int32)(unsafe.Add(a, uint32(ar)))
	aC = 1
	dB = gH
	goto bs
bt:
	dC = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dC
	b3 = dC
	aD = aC
	goto bu
I:
	dJ = 0
	dK = 2
	gJ = m.G1
	if gJ == dK {
		goto bv
	}
	a2 = g
	b8 = dJ
	b9 = dK
bw:
	gR = m.G1
	if gR == 2 {
		goto bx
	}
	ca = dJ
by:
	gY = m.G1
	dL = 0
	if base.B2i32(gY == dL)|base.B2i32(ca == dL) != 0 {
		goto bz
	}
	cb = a2
bA:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(ca == 1) != 0 {
		goto bB
	}
bC:
	g3 = m.G1
	if g3 == 0 {
		goto bD
	}
bE:
	hd = m.G1
	if hd == 1 {
		l = g
		n = b4
		o = b5
		p = b6
		q = i
		r = aB
		s = f
		t = c
		u = d
		v = 0
		goto a
	}
	goto J
bv:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(b7)))
	gP = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	a2 = gO
	b8 = gP
	b9 = gQ
	goto bw
n:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = dO
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = dN
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = b9
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	goto bE
bx:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	ca = gX
	goto by
bz:
	m.StepsLeft = b - 1
	gZ = Fn10738(m, a2, b8, b9)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		dN = a2
		dO = 0
		goto n
	}
	cb = gZ
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5150(m, cb)
	a = m.M
	b = m.StepsLeft
	dM = 1
	g2 = m.G1
	if g2 == dM {
		dN = cb
		dO = dM
		goto n
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dR = 1
	hg = base.B2i32(g <= 0)
	if g <= 0 {
		aX = g
		bK = aE
		bL = hg
		bM = dR
		bN = i
		bO = aB
		bP = f
		bQ = c
		bR = d
		goto m
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hh
	cd = base.B2i32(g == 1)
	if cd == 0 {
		goto bF
	}
	a3 = 2
	aF = dR
bG:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	dS = base.B2i32(aF == 0)
	if aF == 0 {
		aX = g
		bK = dS
		bL = a3
		bM = aF
		bN = i
		bO = cd
		bP = f
		bQ = c
		bR = d
		goto m
	}
	dT = dS
	dU = a3
	dV = aF
	dW = cd
	goto N
bF:
	hi = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	a3 = hi
	aF = base.B2i32(g == 2)
	goto bG
P:
	switch g - 1 {
	case 0:
	case 1:
		d4 = g
		goto U
	default:
		fI = g
		fJ = Z
		fK = as
		fL = x
		fM = i
		fN = w
		fO = f
		fP = c
		fQ = d
		goto bd
	}
	hk = m.G0
	dX = 16
	ce = hk - dX
	m.G0 = ce
	m.StepsLeft = b - 1
	dY = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = dY
	hl = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	m.StepsLeft = b - 1
	hm = Fn10719(m, hl)
	a = m.M
	b = m.StepsLeft
	m.G0 = ce + dX
	if hm == 0 {
		a4 = e + 8
		goto Q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = 2218
	Y = Z
	H = hn
	L = x
	N = i
	O = w
	P = f
	Q = c
	R = d
	goto b
R:
	m.StepsLeft = b - 1
	hp = Fn9907(m, a4)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	hq = m.G1
	if hq == dZ {
		l = a4
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = dZ
		goto a
	}
	aa = hp
	goto S
T:
	d0 = 0
	d1 = base.B2i32(aa == d0)
	if d1 == d0 {
		goto bH
	}
	ht = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = aa
	ch = d1
	ci = ht
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	cw = cg
	cx = ch
	bb = ci
	goto k
bH:
	d2 = 0
	cf = base.B2i32(aa&1 == d2)
	if cf != d2 {
		m.StepsLeft = b - 1
		hs = Fn9892(m, aa)
		a = m.M
		b = m.StepsLeft
		cg = aa
		ch = cf
		ci = hs
		goto o
	}
	d3 = aa << 8
	cg = d3
	ch = cf
	ci = d3 | 14
	goto o
V:
	hv = m.G0
	d5 = 16
	cj = hv - d5
	m.G0 = cj
	m.StepsLeft = b - 1
	d6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = d6
	hw = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	m.StepsLeft = b - 1
	hx = Fn10719(m, hw)
	a = m.M
	b = m.StepsLeft
	m.G0 = cj + d5
	a5 = base.B2i32(base.B2i32(hx != 0) == 0)
	goto W
X:
	d7 = hy
	goto Y
Z:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 2) != 0 {
		goto bI
	}
bJ:
	goto aa
bI:
	aG = 0
	hA = m.G1
	if hA == 2 {
		goto bK
	}
	aI = 25288400
	at = aG
	d8 = aG
	d9 = aG
	ck = aG
bL:
	hK = m.G1
	if hK == 2 {
		goto bM
	}
	a6 = aG
bN:
	hR = m.G1
	if hR == 0 {
		goto bO
	}
	cl = d8
	ab = d9
bP:
	hV = m.G1
	if hV == 0 {
		goto bQ
	}
	a7 = cl
bR:
	hW = m.G1
	eb = 0
	if base.B2i32(hW == eb)|base.B2i32(a6 == eb) != 0 {
		goto bS
	}
	a8 = a7
bT:
	hZ = m.G1
	if hZ == 0 {
		goto bU
	}
	a9 = ck
bV:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(a6 == 1) != 0 {
		goto bW
	}
	cm = at
bX:
	h4 = m.G1
	if h4 == 0 {
		goto bY
	}
	cn = aI
	co = cm
	cp = a8
bZ:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(a6 == 2) != 0 {
		goto b0
	}
p:
	ia = m.G1
	if ia == 0 {
		goto b1
	}
q:
	il = m.G1
	if il == 1 {
		l = a5
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 2
		goto a
	}
	goto bJ
bK:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 20
	hE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(aH)))
	hG = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = hF
	at = hJ
	d8 = hG
	d9 = hH
	ck = hI
	goto bL
f:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = cu
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cq
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = ct
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 20
	goto q
bM:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	a6 = hQ
	goto bN
bO:
	hS = m.G0
	ea = hS - 16
	m.G0 = ea
	m.StepsLeft = b - 1
	hT = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	cl = base.B2i32(hU&-3 == 0)
	ab = ea
	goto bP
bQ:
	if cl != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = at
	a7 = ab + 8
	goto bR
bS:
	m.StepsLeft = b - 1
	hX = Fn11036(m, a7)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		cq = aI
		cr = at
		cs = a7
		ct = ck
		cu = 0
		goto f
	}
	a8 = hX
	goto bT
bU:
	h0 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	a9 = h0
	goto bV
bW:
	m.StepsLeft = b - 1
	h2 = Fn4987(m, 0, a8, a9, aI, at)
	a = m.M
	b = m.StepsLeft
	ec = 1
	h3 = m.G1
	if h3 == ec {
		cq = aI
		cr = at
		cs = a8
		ct = a9
		cu = ec
		goto f
	}
	cm = h2
	goto bX
bY:
	h5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cm
	h6 = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = h5
	co = h6
	cp = ab + 12
	goto bZ
b0:
	ed = 1
	m.StepsLeft = b - 1
	h8 = Fn10891(m, cn, co, ed, cp)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == ed {
		cq = cn
		cr = co
		cs = cp
		ct = a9
		cu = 2
		goto f
	}
	goto p
b1:
	m.G0 = ab + 16
	goto q
ab:
	ba = a5
	goto ac
ad:
	m.StepsLeft = b - 1
	io = Fn9907(m, ba)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		l = ba
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 3
		goto a
	}
	ai = io
	goto ae
af:
	if ai == 0 {
		goto b2
	}
	ee = 0
	cv = base.B2i32(ai&1 == ee)
	if cv == ee {
		goto b3
	}
	m.StepsLeft = b - 1
	is = Fn9892(m, ai)
	a = m.M
	b = m.StepsLeft
	eg = cv
	eh = is
	goto ag
b2:
	ir = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = ai
	ej = Z
	y = ir
	goto aj
b3:
	ef = ai << 8
	cw = ef
	cx = cv
	bb = ef | 14
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bb
	goto ai
ak:
	if y&255 != 14 {
		goto b4
	}
b5:
	bc = 2219
	ix = base.B2i32(h == 0)
	if h == 0 {
		C = bc
		Y = ix
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	em = h & 3
	if em != 0 {
		C = bc
		Y = em
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	iy = base.B2i32(en&31 != 7)
	if en&31 != 7 {
		C = bc
		Y = iy
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bd = bc
	be = iz
	goto al
b4:
	cy = 2219
	iv = base.B2i32(y == 0)
	if y == 0 {
		C = cy
		Y = iv
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	ek = y & 3
	if ek != 0 {
		C = cy
		Y = ek
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(y)))
	iw = base.B2i32(el&31 != 20)
	if el&31 != 20 {
		C = cy
		Y = iw
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	goto b5
am:
	eo = 0
	iB = m.G1
	if iB == 2 {
		goto b6
	}
	aK = be
	cA = 3169
	ep = eo
b7:
	iJ = m.G1
	if iJ == 2 {
		goto b8
	}
	eq = eo
b9:
	iQ = m.G1
	if iQ == 0 {
		goto ca
	}
	aL = ep
cb:
	iR = m.G1
	er = 0
	if base.B2i32(iR == er)|base.B2i32(eq == er) != 0 {
		goto cc
	}
	bf = aK
cd:
	iU = m.G1
	if iU == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i6 = m.G1
	if i6 == 1 {
		l = bd
		n = be
		o = y
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 4
		goto a
	}
	aM = cC
	goto an
b6:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 12
	iF = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(cz)))
	iH = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	aK = iG
	cA = iH
	ep = iI
	goto b7
cf:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = es
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aK
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = aL
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	cC = 0
	goto g
b8:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	eq = iP
	goto b9
ca:
	if aK != 0 {
		aL = 0
		goto cb
	}
	cC = 1
	goto g
cc:
	es = 0
	m.StepsLeft = b - 1
	iS = Fn10763(m, aK, cA, es)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto cf
	}
	bf = iS
	goto cd
ce:
	if bf == 0 {
		bg = aL
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	if et == 0 {
		bg = aL
		goto h
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if iV&15 == 7 {
		bg = aL
		goto h
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = int32(uint32(iW)>>20) & 1
h:
	cC = bg
	goto g
ao:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i8 = base.B2i32(aM == 0)
	if aM == 0 {
		C = bd
		Y = i8
		H = eu
		L = aM
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)))
	cD = ev & 8192
	if cD != 0 {
		goto cg
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aN = i9
ch:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN == 0 {
		goto ci
	}
	ex = 0
	ey = base.B2i32(bh != 10)
	if ey == ex {
		goto cj
	}
	eB = bh
	eC = aN
	eD = ex
ck:
	k = eB
	cE = eC
	z = eu
	A = eD
	E = cD
	F = ey
	goto ap
cg:
	aN = int32(uint32(ev)>>15) & 127
	goto ch
ci:
	if bh == 10 {
		goto cl
	}
	ew = bh
cm:
	aq = ew
	goto d
cl:
	ew = 2
	goto cm
cj:
	if cD != 0 {
		goto cn
	}
	ja = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ez = ja
co:
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	jb = base.B2i32(aN == 1)
	if aN == 1 {
		aq = eA
		goto d
	}
	eB = eA
	eC = jb
	eD = 1
	goto ck
cn:
	ez = h + 12
	goto co
aq:
	m.StepsLeft = b - 1
	jd = Fn9874(m, z)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		l = k
		n = cE
		o = z
		p = A
		q = E
		r = F
		s = f
		t = c
		u = d
		v = 5
		goto a
	}
	G = jd
	goto ar
as:
	bi = cE
	goto at
au:
	if bi != 0 {
		ad = k
		ae = bi
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	if k&1 == 0 {
		goto cp
	}
cq:
	jj = *(*int32)(unsafe.Add(a, _consts[86]))
	bj = jj
	goto av
cp:
	jh = base.B2i32(k == 0)
	if k == 0 {
		ad = k
		ae = jh
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	eE = k & 2
	if eE != 0 {
		ad = k
		ae = eE
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)))
	ji = base.B2i32(eF&31 != 10)
	if eF&31 != 10 {
		ad = k
		ae = ji
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	goto cq
aw:
	eG = 0
	jl = m.G1
	if jl == 2 {
		goto cr
	}
	aO = bj
	cG = 43
	eH = eG
cs:
	jt = m.G1
	if jt == 2 {
		goto ct
	}
	eI = eG
cu:
	jA = m.G1
	if jA == 0 {
		goto cv
	}
	aP = eH
cw:
	jB = m.G1
	eJ = 0
	if base.B2i32(jB == eJ)|base.B2i32(eI == eJ) != 0 {
		goto cx
	}
	bk = aO
cy:
	jE = m.G1
	if jE == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jQ = m.G1
	if jQ == 1 {
		l = k
		n = bj
		o = z
		p = A
		q = E
		r = F
		s = G
		t = c
		u = d
		v = 6
		goto a
	}
	bm = cI
	goto ax
cr:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 12
	jp = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(cF)))
	jr = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	js = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	aO = jq
	cG = jr
	eH = js
	goto cs
cA:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = eK
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aO
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = aP
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 12
	cI = 0
	goto i
ct:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	eI = jz
	goto cu
cv:
	if aO != 0 {
		aP = 0
		goto cw
	}
	cI = 1
	goto i
cx:
	eK = 0
	m.StepsLeft = b - 1
	jC = Fn10763(m, aO, cG, eK)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cA
	}
	bk = jC
	goto cy
cz:
	if bk == 0 {
		bl = aP
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if eL == 0 {
		bl = aP
		goto j
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if jF&15 == 7 {
		bl = aP
		goto j
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = int32(uint32(jG)>>20) & 1
j:
	cI = bl
	goto i
ay:
	eM = base.B2i32(bm == 0)
	if bm == 0 {
		ad = k
		ae = eM
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	cJ = eM
	goto az
aA:
	bn = 0
	jT = m.G1
	if jT == 2 {
		goto cB
	}
	cK = k
	cL = 43
	bo = bn
	eN = bn
	eO = bn
cC:
	j3 = m.G1
	if j3 == 2 {
		goto cD
	}
	eP = bn
cE:
	ka = m.G1
	if ka == 0 {
		goto cF
	}
	cN = eN
	cO = eO
cG:
	kc = m.G1
	eR = 0
	if base.B2i32(kc == eR)|base.B2i32(eP == eR) != 0 {
		goto cH
	}
	eS = bo
cI:
	kf = m.G1
	if kf == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kp = m.G1
	if kp == 1 {
		l = k
		n = cJ
		o = z
		p = A
		q = E
		r = F
		s = G
		t = c
		u = d
		v = 7
		goto a
	}
	bp = eT
	goto aB
cB:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 20
	jX = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	cK = jY
	cL = jZ
	bo = j0
	eN = j2
	eO = j1
	goto cC
cK:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = 0
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cK
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = cN
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 20
	eT = 0
	goto r
cD:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eP = j9
	goto cE
cF:
	kb = m.G0
	cM = kb - 16
	m.G0 = cM
	eQ = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eQ
	cN = eQ
	cO = cM
	goto cG
cH:
	m.StepsLeft = b - 1
	kd = Fn10785(m, cN, cK, cL, bo)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		goto cK
	}
	eS = kd
	goto cI
cJ:
	m.G0 = cO + 16
	eT = eS
	goto r
aC:
	kr = base.B2i32(bp == 0)
	if bp == 0 {
		ad = k
		ae = kr
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	eU = A << 2
	eV = 0
	J = h + 12
	ac = h + 20
	goto aD
aF:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	cP = eY & 8192
	au = eY
	goto aG
aH:
	if cP == 0 {
		goto cL
	}
	e0 = base.B2i32(B < int32(uint32(au)>>15)&127)
	if B < int32(uint32(au)>>15)&127 {
		K = aj
		al = bq
		bt = J
		cU = e0
		goto l
	}
	e1 = J
	e2 = e0
cM:
	if ak == 0 {
		aq = aj
		goto d
	}
	e3 = 1
	br = ak<<(uint(e3)%32) | e3
	cQ = e1
	cR = e2
	goto aI
cL:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	ku = base.B2i32(eZ <= B)
	if eZ <= B {
		e1 = ku
		e2 = au
		goto cM
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ac)))
	K = aj
	al = bq
	bt = kv
	cU = au
	goto l
aJ:
	kx = m.G1
	if kx == 2 {
		goto cN
	}
	bs = br
	cS = aj
cO:
	kE = m.G1
	kF = m.G1
	if kF == 2 {
		goto cP
	}
	e5 = 0
cQ:
	if base.B2i32(kE == 0)|base.B2i32(e5 == 0) != 0 {
		goto cR
	}
	e6 = bs
cS:
	kO = m.G1
	if kO == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kY = m.G1
	if kY == 1 {
		l = aj
		n = br
		o = cQ
		p = B
		q = cR
		r = ak
		s = G
		t = J
		u = ac
		v = 8
		goto a
	}
	cT = e8
	goto aK
cN:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 8
	kB = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(e4)))
	kD = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	bs = kC
	cS = kD
	goto cO
cU:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = 0
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bs
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = cS
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 8
	e8 = 0
	goto s
cP:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	e5 = kL
	goto cQ
cR:
	m.StepsLeft = b - 1
	kM = Fn7364(m, bs, cS)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		goto cU
	}
	e6 = kM
	goto cS
cT:
	e8 = e6
	goto s
aL:
	e9 = *(*int32)(unsafe.Add(a, uint32(al+bt)))
	bu = e9
	av = base.B2i32(e9&1 == 0)
	goto aM
aN:
	if av != 0 {
		T = bu
		aT = ak
		goto aS
	}
	bv = ak + bu>>1
	if !(0 <= bv+1073741824) {
		bw = bv
		bx = 0
		goto aO
	}
	c3 = K
	c4 = bv
	c5 = av
	c6 = bv
	goto aX
aP:
	cV = 0
	k3 = m.G1
	if k3 == 2 {
		goto cV
	}
	aS = bw
	fa = cV
	fb = cV
cW:
	lb = m.G1
	if lb == 2 {
		goto cX
	}
	fc = cV
cY:
	li = m.G1
	if li == 0 {
		goto cZ
	}
	by = fa
	bz = fb
c0:
	lk = m.G1
	fe = 0
	if base.B2i32(lk == fe)|base.B2i32(fc == fe) != 0 {
		goto c1
	}
	am = by
c2:
	ln = m.G1
	if ln == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ly = m.G1
	if ly == 1 {
		l = K
		n = al
		o = bw
		p = B
		q = av
		r = bx
		s = G
		t = J
		u = ac
		v = 9
		goto a
	}
	c0 = fi
	goto aQ
cV:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 12
	k7 = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(cW)))
	k9 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	la = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	aS = k8
	fa = k9
	fb = la
	goto cW
c4:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = 0
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aS
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = bz
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 12
	fi = 0
	goto t
cX:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	fc = lh
	goto cY
cZ:
	fd = aS >> 31
	lj = *(*int32)(unsafe.Add(a, _consts[86]))
	by = lj
	bz = fd ^ aS - fd
	goto c0
c1:
	cX = 1
	m.StepsLeft = b - 1
	ll = Fn4117(m, by, cX, cX)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == cX {
		goto c4
	}
	am = ll
	goto c2
c3:
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if cY&16384 != 0 {
		goto c5
	}
	lo = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = bz
	fg = cY
	fh = 1
c6:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = fh
	if aS < 0 {
		goto c7
	}
c8:
	fi = am
	goto t
c5:
	ff = cY&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(am))) = ff
	fg = ff
	fh = bz
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(am))) = fg & -8193
	goto c8
aT:
	lB = base.B2i32(T == 0)
	if T == 0 {
		an = K
		aw = T
		ax = lB
		U = aT
		goto e
	}
	fj = T & 2
	if fj != 0 {
		an = K
		aw = T
		ax = fj
		U = aT
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(T)))
	fl = base.B2i32(fk&31 != 10)
	if fk&31 != 10 {
		an = K
		aw = T
		ax = fl
		U = aT
		goto e
	}
	fm = fl
	goto aU
aV:
	m.StepsLeft = b - 1
	lD = Fn4191(m, bA, K)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		l = K
		n = al
		o = bA
		p = B
		q = c1
		r = c2
		s = G
		t = J
		u = ac
		v = 10
		goto a
	}
	fn = lD
	goto aW
aY:
	aj = c3
	bq = al + 4
	eW = c4
	B = B + 1
	eX = c5
	ak = c6
	goto aE
aZ:
	lH = base.B2i32(U == 0)
	if U == 0 {
		ad = an
		ae = lH
		af = aw
		V = B
		ag = ax
		ah = U
		W = J
		X = ac
		goto c
	}
	fo = 1
	bB = U<<(uint(fo)%32) | fo
	goto a0
a1:
	lJ = m.G1
	if lJ == 2 {
		goto c9
	}
	bC = bB
	c7 = an
da:
	lQ = m.G1
	lR = m.G1
	if lR == 2 {
		goto db
	}
	fq = 0
dc:
	if base.B2i32(lQ == 0)|base.B2i32(fq == 0) != 0 {
		goto dd
	}
	fr = bC
de:
	l3 = m.G1
	if l3 == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	md = m.G1
	if md == 1 {
		l = an
		n = bB
		o = aw
		p = B
		q = ax
		r = U
		s = G
		t = J
		u = ac
		v = 11
		goto a
	}
	fu = ft
	goto a2
c9:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 8
	lN = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(fp)))
	lP = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	bC = lO
	c7 = lP
	goto da
dg:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = bC
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = c7
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 8
	ft = 0
	goto u
db:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	fq = lX
	goto dc
dd:
	m.StepsLeft = b - 1
	lY = Fn7364(m, bC, c7)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		goto dg
	}
	fr = lY
	goto de
df:
	ft = fr
	goto u
a3:
	fv = V << 2
	aU = h + 12
	bD = h + 20
	goto a4
a6:
	fx = *(*int32)(unsafe.Add(a, uint32(h)))
	if fx&8192 == 0 {
		goto dh
	}
	if int32(uint32(fx)>>15)&127 <= aV {
		aq = ay
		goto d
	}
	fy = aU
di:
	mi = *(*int32)(unsafe.Add(a, uint32(fy+bE)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = mi
	aW = e + 12
	bF = bE + 4
	bG = aV + 1
	goto a7
dh:
	mg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if mg <= aV {
		aq = ay
		goto d
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bD)))
	fy = mh
	goto di
a8:
	mk = m.G1
	if mk == 2 {
		goto dj
	}
	bI = ay
	c8 = G
	c9 = 1
	da = aW
dk:
	mt = m.G1
	mu = m.G1
	if mu == 2 {
		goto dl
	}
	fz = 0
dm:
	if base.B2i32(mt == 0)|base.B2i32(fz == 0) != 0 {
		goto dn
	}
	fB = bI
do:
	mD = m.G1
	if mD == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mN = m.G1
	if mN == 1 {
		l = ay
		n = aW
		o = bF
		p = bG
		q = aU
		r = bD
		s = G
		t = W
		u = X
		v = 12
		goto a
	}
	db = fC
	goto a9
dj:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 16
	mo = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(bH)))
	mq = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = mp
	c8 = mq
	c9 = mr
	da = ms
	goto dk
dq:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = fA
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = da
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 16
	fC = 0
	goto v
dl:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	fz = mA
	goto dm
dn:
	fA = 0
	m.StepsLeft = b - 1
	mB = Fn10805(m, bI, c8, c9, da, fA)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		goto dq
	}
	fB = mB
	goto do
dp:
	fC = fB
	goto v
ba:
	fD = 2
	mQ = m.G1
	if mQ == fD {
		goto dr
	}
	bS = aX
	dd = 1
	de = fD
ds:
	mY = m.G1
	if mY == 2 {
		goto dt
	}
	df = 0
du:
	m5 = m.G1
	fE = 0
	if base.B2i32(m5 == fE)|base.B2i32(df == fE) != 0 {
		goto dv
	}
	dg = bS
dw:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(df == 1) != 0 {
		goto dx
	}
dy:
	na = m.G1
	if na == 0 {
		goto dz
	}
dA:
	nk = m.G1
	if nk == 1 {
		l = aX
		n = bK
		o = bL
		p = bM
		q = bN
		r = bO
		s = bP
		t = bQ
		u = bR
		v = 13
		goto a
	}
	goto bb
dr:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 12
	mU = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(dc)))
	mW = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	bS = mV
	dd = mW
	de = mX
	goto ds
w:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = fH
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = fG
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = de
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 12
	goto dA
dt:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	df = m4
	goto du
dv:
	m.StepsLeft = b - 1
	m6 = Fn10738(m, bS, dd, de)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		fG = bS
		fH = 0
		goto w
	}
	dg = m6
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn5150(m, dg)
	a = m.M
	b = m.StepsLeft
	fF = 1
	m9 = m.G1
	if m9 == fF {
		fG = dg
		fH = fF
		goto w
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	fR = 2218
	goto bf
bg:
	no = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bT = no
	goto bh
bi:
	fS = 2
	fT = 0
	nq = m.G1
	if nq == fS {
		goto dB
	}
	di = bT
	dj = fS
	dk = H
	dl = fT
dC:
	nz = m.G1
	nA = m.G1
	if nA == 2 {
		goto dD
	}
	fU = fT
dE:
	if base.B2i32(nz == 0)|base.B2i32(fU == 0) != 0 {
		goto dF
	}
	ao = dl
dG:
	nJ = m.G1
	if nJ == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	nU = m.G1
	if nU == 1 {
		l = C
		n = bT
		o = H
		p = L
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = 14
		goto a
	}
	bW = fW
	goto bj
dB:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 16
	nu = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = *(*int32)(unsafe.Add(a, uint32(bU)))
	nw = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	di = nv
	dj = nw
	dk = nx
	dl = ny
	goto dC
dI:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = fV
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = di
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dl
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 16
	fW = 0
	goto x
dD:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 4
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	fU = nG
	goto dE
dF:
	fV = 0
	m.StepsLeft = b - 1
	nH = Fn5542(m, fV, 20506, 16)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		goto dI
	}
	ao = nH
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = dk
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = dj
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = di
	nK = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = nK | 262144
	fW = ao
	goto x
bk:
	bX = 0
	nW = m.G1
	if nW == 2 {
		goto dJ
	}
	dm = h
	bY = 3169
	dn = bX
	aY = C
	do = bW
	fX = bX
dK:
	n7 = m.G1
	if n7 == 2 {
		goto dL
	}
	dp = bX
dM:
	oe = m.G1
	if oe == 0 {
		goto dN
	}
	bZ = dm
	dr = dn
	aZ = fX
dO:
	og = m.G1
	if bZ != 0 {
		goto dP
	}
	fY = 1
dQ:
	ds = 0
	oh = m.G1
	if base.B2i32(oh == ds)|base.B2i32(dp == ds) != 0 {
		goto dR
	}
	fZ = ds
dS:
	if fZ != 0 {
		goto dT
	}
	dt = dr
dU:
	ok = m.G1
	if ok == 0 {
		goto dV
	}
	du = bZ
	dv = bY
dW:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(dp == 1) != 0 {
		goto dX
	}
	f3 = aY
dY:
	oo = m.G1
	if oo == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oy = m.G1
	if oy == 1 {
		l = C
		n = bT
		o = bW
		p = L
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = 15
		goto a
	}
	f9 = f8
	goto bl
dJ:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 24
	n0 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(az)))
	n2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	n6 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	dm = n1
	bY = n2
	dn = n3
	aY = n4
	do = n5
	fX = n6
	goto dK
z:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = f7
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = f4
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = f6
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = aZ
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 24
	f8 = 0
	goto y
dL:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 4
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	dp = od
	goto dM
dN:
	of = m.G0
	ap = of - 32
	m.G0 = ap
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dq
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dm
	bZ = base.B2i32(aY == dq)
	dr = dq
	aZ = ap
	goto dO
dP:
	fY = og
	goto dQ
dR:
	fZ = fY
	goto dS
dT:
	f0 = 0
	m.StepsLeft = b - 1
	oi = Fn7989(m, aY, do, f0, -1)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		f4 = bZ
		f5 = bY
		f6 = dr
		f7 = f0
		goto z
	}
	dt = oi
	goto dU
dV:
	f1 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+28)) = f1
	du = aZ + 8
	dv = f1
	goto dW
dX:
	m.StepsLeft = b - 1
	om = Fn10979(m, 4974, du, dt, dv)
	a = m.M
	b = m.StepsLeft
	f2 = 1
	on = m.G1
	if on == f2 {
		f4 = du
		f5 = dv
		f6 = dt
		f7 = f2
		goto z
	}
	f3 = om
	goto dY
dZ:
	m.G0 = aZ + 32
	f8 = f3
	goto y
bm:
	ga = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if ga == 10 {
		goto d0
	}
	gb = ga
d1:
	gc = gb
	goto bn
d0:
	gb = 2
	goto d1
bo:
	m.G0 = e + 16
	m.StepsLeft = b
	return aq
}
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ei, ej, ek, el, em, d, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, aG, x, aH, bj, bk, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, eC, eD, eE, eF, eG, eH, eI, aI, eJ, cx, cy int32
	var cz, cA, bl, aJ, cB, e, B, F, eK, cC, bm, eL, cD, cE, cF, cG int32
	var aK, aL, aM, c, S, ah, cH, cI, ai, eM, bn, bo, t, aN, eN, bp int32
	var y, eO, j, aj, ak, cJ, eP, bq, cK, eQ, eR, br, eS, cL, aO, bs int32
	var cM, eT, cN, bt, bu, cO, al, am, cP, eU, eV, an, eW, eX, u, eY int32
	var z, k, T, eZ, e0, e1, bv, I, cQ, e2, ao, cR, cS, ap, bw, bx int32
	var by, aP, aq, ar, bz, C, J, U, e3, e4, cT, bA, V, as, e5, bB int32
	var bC, bD, cU, bE, aQ, e6, bF, aR, aS, aT, cV, aU, at, au, e7, cW int32
	var e8, cX, aV, e9, fa, fb, fc, fd, bG, fe, ff, fg, aW, cY, cZ, fh int32
	var fi, fj, fk, fl, fm, fn, c0, fo, fp, aX, bH, aY, fq, c1, c2, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, bI, fA, fB, fC, fD, fE, fF, aZ int32
	var av, fG, bJ, fH, fI, fJ, fK, fL, W, fM, fN, fO, fP, fQ, fR, K int32
	var a0, bK, a1, c3, c4, fS, fT, fU, fV, fW, fX, fY, c5, fZ, f0, c6 int32
	var a2, h, f1, c7, c8, f2, c9, bL, bM, bN, f3, da, f4, f5, bO, f6 int32
	var f7, f8, bP, f9, ga, gb, gc, gd, ge, gf, X, gg, gh, gi, db, dc int32
	var gj, dd, gk, gl, a3, gm, a4, gn, de, a5, gp, bQ, Y, df, dg, dh int32
	var di, bR, dj, dk, dl, bS, dm, dn, gq, aw, do, dp, dq, a6, a7, gr int32
	var bT, dr, ds, dt, bU, bV, gs, bW, gt, gu, gv, gw, gx, Z, gy, gz int32
	var gA, gB, gC, gD, L, a8, bX, a9, du, dv, gE, gF, gG, gH, gI, gJ int32
	var gK, dw, gL, gM, dx, ba, i, gN, dy, gO, dz, bY, bZ, dA, gP, dB int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, aa, g2, g3, g4 int32
	var g5, g6, g7, bb, g8, bc, g9, dC, bd, ha, b0, ab, dD, dE, dF, dG int32
	var b1, dH, dI, dJ, b2, dK, dL, hb, ax, dM, dN, dO, ac, hc, hd, ay int32
	var dP, he, hf, az, hg, hh, v, hi, A, l, ad, hj, hk, hl, b3, N int32
	var dQ, hm, aA, dR, dS, aB, b4, b5, b6, be, aC, aD, b7, D, O, ae int32
	var hn, ho, dT, dU, dV, dW, n, w, o, p, q, hp, af, dX, dY, dZ int32
	var d0, hq, d1, hr, hs, b8, d2, ht, hu, b9, hv, d3, bf, ca, d4, hw int32
	var d5, cb, cc, d6, aE, d7, d8, d9, ea, G, H, P, Q, E, hx, eb int32
	var bg, cd, ce, hy, hz, ec, cf, hA, cg, ch, ci, cj, ck, hB, hC, hD int32
	var hE, hF, hG, f, hH, hI, hJ int32
	var hK, ed, g, ee, bh, hL, ef, eg, cl, aF, bi, ag, r, eh, R, cm int64
	_, _ = fr, gQ
	s = 0
	ei = m.G1
	if ei == 2 {
		goto D
	}
	aG = l0
	x = l1
	aH = l2
	bj = l3
	bk = l4
	cn = s
	co = s
	cp = s
	cq = s
	cr = s
	cs = s
	ct = s
	ed = 0
	cu = s
	cv = s
	cw = s
E:
	eC = m.G1
	if eC == 2 {
		goto F
	}
	aI = s
G:
	eJ = m.G1
	if eJ == 0 {
		goto H
	}
	bl = bj
	aJ = cn
	cB = co
	e = cr
	B = cs
	F = ct
I:
	eK = m.G1
	if eK == 0 {
		goto J
	}
	cD = bl
	cE = aJ
	cF = cB
	cG = cq
	aK = cu
	aL = cv
	aM = cw
K:
	c = aH
	S = cD
	ah = cE
	cH = cF
	cI = cp
	ai = cG
	g = ed
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = m.G1
	if eM == 0 {
		goto M
	}
	bo = ah
	t = cH
	aN = cI
N:
	eN = m.G1
	if eN == 0 {
		goto O
	}
	bp = bo
	y = aN
P:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	aU = S
	at = bp
	au = ai
	bh = g
R:
	e7 = m.G1
	if aU != 0 {
		goto S
	}
	cW = 1
T:
	if cW != 0 {
		goto U
	}
	aF = bh
V:
	fF = m.G1
	if fF == 0 {
		goto W
	}
	aZ = aU
	av = t
X:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aI == 1) != 0 {
		goto Y
	}
	dd = aZ
Z:
	gk = m.G1
	if gk == 0 {
		goto aa
	}
	dp = dd
	dq = at
	a6 = av
	a7 = au
	bi = aF
ab:
	gr = m.G1
	if gr == 0 {
		goto ac
	}
	bU = dp
	bV = dq
ad:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(aI == 2) != 0 {
		goto ae
	}
af:
	g6 = m.G1
	if g6 == 0 {
		goto ag
	}
	dN = bV
	dO = a6
	ac = a7
	ag = bi
ah:
	hc = m.G1
	if hc == 0 {
		goto ai
	}
	dT = c
	dU = dN
	dV = dO
	dW = y
aj:
	n = dT
	w = dU
	o = dV
	p = dW
	q = ac
	r = ag
a:
	hp = m.G1
	if hp == 0 {
		goto ak
	}
	af = n
	dX = w
	dY = o
	dZ = p
	d0 = q
	eh = r
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	d7 = af
	d8 = dX
	d9 = dY
	ea = dZ
an:
	G = d7
	H = d8
	P = d9
	Q = ea
	E = d0
	R = eh
b:
	hx = m.G1
	if hx == 0 {
		goto ao
	}
ap:
	bg = G
	cd = H
	ce = E
k:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	ec = cd
ar:
	cf = ec
l:
	hA = m.G1
	if hA == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 68
	em = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	er = *(*int32)(unsafe.Add(a, uint32(d)+20))
	es = *(*int32)(unsafe.Add(a, uint32(d)+24))
	et = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hK = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+60))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = en
	x = eB
	aH = eo
	bj = ep
	bk = eq
	cn = er
	co = es
	cp = et
	cq = eu
	cr = ev
	cs = ew
	ct = ex
	ed = hK
	cu = ey
	cv = ez
	cw = eA
	goto E
i:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = ck
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cm
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aM
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 68
	m.StepsLeft = b
	return 0
F:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aI = eI
	goto G
H:
	cx = m.G0
	cy = cx - 32
	m.G0 = cy
	cz = aH + bj
	cA = cz - 1
	bl = base.B2i32(uint32(cA) <= uint32(aH))
	aJ = 0
	cB = cx
	e = cA
	B = cy
	F = cz
	goto I
J:
	if bl != 0 {
		cf = aJ
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aG)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	eL = base.B2i32(bm == 0)
	if bm == 0 {
		cf = aJ
		goto l
	}
	cD = bm
	cE = 1
	cF = eL
	cG = cC
	aK = x + 4
	aL = x + 8
	aM = x + 24
	goto K
M:
	bn = ai + 1
	if bk == 0 {
		goto at
	}
	if S&255 == 32 {
		goto au
	}
	if !(uint32(base.I32_extend8_s(S)-14) <= 4294967290) {
		bg = c
		cd = ah
		ce = bn
		goto k
	}
at:
	bo = 0
	t = bn
	aN = ah & 1
	goto N
au:
	bg = c
	cd = ah
	ce = bn
	goto k
O:
	if aN != 0 {
		bp = 1
		y = base.B2i32(S&255 == 37)
		goto P
	}
	G = c
	H = bo
	P = t
	Q = aN
	E = t
	R = g
	goto b
Q:
	if y == 0 {
		goto av
	}
	j = ai + 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	ak = aj - 69
	switch ak {
	case 0:
		goto aw
	case 1:
		dN = ak
		dO = t
		ac = j
		ag = g
		goto ah
	default:
	case 32:
		goto ax
	case 33:
		af = c
		dX = ak
		dY = t
		dZ = y
		d0 = j
		eh = g
		goto al
	case 43:
		dp = aj
		dq = ak
		a6 = t
		a7 = j
		bi = g
		goto ab
	case 47:
		goto ay
	}
	cT = base.B2i32(aj&248 != 48)
	if aj&248 != 48 {
		bF = aj
		aR = 1
		aS = cT
		aT = j
		goto m
	}
	bA = 3
	V = t
	as = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(e5)+uint32(_consts[92]))))
	if bB == -1 {
		bE = V
		aQ = as
		goto o
	}
	if 7 < bB {
		bE = V
		aQ = as
		goto o
	}
	bC = V + 1
	bD = as<<3 + bB
	if bA < 0 {
		V = bC
		as = bD
		goto n
	}
	cU = bA - 1
	if cU != 0 {
		bA = cU
		V = bC
		as = bD
		goto n
	}
	bE = bC
	aQ = bD
o:
	*(*int32)(unsafe.Add(a, uint32(B+28))) = bE - t
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bF = aQ
	aR = base.B2i32(aQ&255 != 0)
	aS = cT
	aT = j + e6 - 1
m:
	cV = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		G = c
		H = aR
		P = cV
		Q = aS
		E = aT
		R = g
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bF)
	G = c + 1
	H = aR
	P = cV
	Q = aS
	E = aT
	R = g
	goto b
ay:
	ee = *(*int64)(unsafe.Add(a, uint32(aM)))
	aU = base.B2i32(ee != 0)
	at = ak
	au = j
	bh = ee
	goto R
av:
	bF = S
	aR = bp
	aS = y
	aT = t
	goto m
aw:
	am = *(*int32)(unsafe.Add(a, _consts[93]))
	cP = am + 16
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if eU&32 != 0 {
		goto az
	}
	an = cP
aA:
	eW = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		n = c
		w = am
		o = eW
		p = y
		q = j
		r = g
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(am+12)))
	u = eX + an
	eY = base.B2i32(uint32(u) <= uint32(an))
	if uint32(u) <= uint32(an) {
		n = c
		w = am
		o = eY
		p = u
		q = j
		r = g
		goto a
	}
	z = c
	k = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch T - 46 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	eZ = base.B2i32(T == 0)
	if T == 0 {
		n = z
		w = T
		o = eZ
		p = u
		q = j
		r = g
		goto a
	}
aE:
	if uint32(e) <= uint32(z) {
		C = z
		J = k
		U = T
		goto c
	}
	if uint32(u) <= uint32(k) {
		C = z
		J = k
		U = T
		goto c
	}
	ao = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = k + ao
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if cS == 0 {
		goto p
	}
	if cS == 47 {
		goto p
	}
	ap = ao + 1
	bw = ap + k
	bx = z + ap
	if uint32(e) <= uint32(bx) {
		by = ap
		aP = bx
		aq = bw
		goto q
	}
	if uint32(bw) < uint32(u) {
		ao = ap
		goto aF
	}
	by = ap
	aP = bx
	aq = bw
q:
	if uint32(aq) <= uint32(k) {
		bz = by
		goto r
	}
	ar = aq - k
	if ar == 0 {
		bz = ar
		goto r
	}
	base.MemoryCopy(m, aP-ar, k, ar)
	bz = ar
r:
	C = aP
	J = aq
	U = bz
c:
	e3 = base.B2i32(uint32(e) <= uint32(C))
	if uint32(e) <= uint32(C) {
		n = C
		w = U
		o = e3
		p = u
		q = j
		r = g
		goto a
	}
	e4 = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		z = C
		k = J
		goto aB
	}
	n = C
	w = U
	o = e4
	p = u
	q = j
	r = g
	goto a
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if cJ != 0 {
		goto aG
	}
	bq = *(*int32)(unsafe.Add(a, _consts[93]))
	cK = bq + 16
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if eQ&32 != 0 {
		goto aH
	}
	br = cK
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	cL = br + eS
	aO = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = cL + aO
	if uint32(bs) <= uint32(br) {
		goto aK
	}
	cM = aO - 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cL))))
	if eT != 47 {
		aO = cM
		goto aJ
	}
aK:
	cN = 0 - aO
	*(*int32)(unsafe.Add(a, uint32(aK))) = cN
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	bt = cN
	bu = bs
aL:
	cO = F - c
	if uint32(F) < uint32(c+bt) {
		goto aM
	}
	al = bt
aN:
	if al == 0 {
		goto s
	}
	if al == 0 {
		goto s
	}
	base.MemoryCopy(m, c, bu, al)
s:
	G = c + al
	H = 1
	P = bu
	Q = cO
	E = j
	R = g
	goto b
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(aK)))
	bt = eP
	bu = cJ
	goto aL
aH:
	eR = *(*int32)(unsafe.Add(a, uint32(cK)))
	br = eR
	goto aI
aM:
	al = cO
	goto aN
az:
	eV = *(*int32)(unsafe.Add(a, uint32(cP)))
	an = eV
	goto aA
t:
	I = k + 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(I) {
		C = bv
		J = I
		U = I
		goto c
	}
	cQ = I + 1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if e2 == 47 {
		I = cQ
		goto aO
	}
	C = bv
	J = I
	U = cQ
	goto c
aD:
	e1 = 33
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e1)
	bv = z + 1
	goto t
aC:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if e0 != 47 {
		goto aE
	}
	bv = z
	goto t
p:
	by = ao
	aP = z + ao
	aq = cR
	goto q
S:
	cW = e7
	goto T
U:
	e8 = m.G1
	cX = 0
	if base.B2i32(e8 == cX)|base.B2i32(aI == cX) != 0 {
		goto aP
	}
	cl = bh
aQ:
	fE = m.G1
	if fE == 0 {
		goto aR
	}
aS:
	aF = cl
	goto V
aP:
	aV = 0
	e9 = m.G1
	if e9 == 2 {
		goto aT
	}
	aW = aV
	cY = aV
	cZ = aV
aU:
	fh = m.G1
	if fh == 2 {
		goto aV
	}
	c0 = aV
aW:
	fo = m.G1
	if fo == 0 {
		goto aX
	}
	bH = cY
	aY = cZ
aY:
	fq = m.G1
	c1 = 0
	if base.B2i32(fq == c1)|base.B2i32(c0 == c1) != 0 {
		goto aZ
	}
a0:
	ft = m.G1
	if ft == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fD = m.G1
	if fD == 1 {
		cg = aU
		ch = at
		ci = t
		cj = au
		cm = bh
		ck = 0
		goto i
	}
	cl = eg
	goto aQ
aT:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 12
	fd = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bG)))
	ff = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aW = fe
	cY = fg
	cZ = ff
	goto aU
a2:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = c2
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aW
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	eg = 0
	goto u
aV:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	c0 = fn
	goto aW
aX:
	fp = m.G0
	aX = fp - 16
	m.G0 = aX
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 0
	bH = aX + 8
	aY = aX
	goto aY
aZ:
	c2 = 0
	m.StepsLeft = b - 1
	fr = Fn12389(m, c2, 1000000000, bH)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto a2
	}
	goto a0
a1:
	hL = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	ef = base.I64_div_u_s(hL, int64(1000000000))
	if aW != 0 {
		goto a3
	}
a4:
	m.G0 = aY + 16
	eg = ef
	goto u
a3:
	*(*int64)(unsafe.Add(a, uint32(aW))) = ef
	goto a4
aR:
	*(*int64)(unsafe.Add(a, uint32(aM))) = cl
	goto aS
W:
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aF
	aZ = B + 16
	av = F - c
	goto X
Y:
	bJ = 0
	fH = m.G1
	if fH == 2 {
		goto a5
	}
	K = c
	a0 = av
	bK = 25283240
	a1 = aZ
	c3 = bJ
	c4 = bJ
a6:
	fS = m.G1
	if fS == 2 {
		goto a7
	}
	c5 = bJ
a8:
	fZ = m.G1
	if fZ == 0 {
		goto a9
	}
	a2 = c3
	h = c4
ba:
	f1 = m.G1
	if f1 == 0 {
		goto bb
	}
	bM = a0
	bN = a2
bc:
	f3 = m.G1
	da = 0
	if base.B2i32(f3 == da)|base.B2i32(c5 == da) != 0 {
		goto bd
	}
	bO = bN
be:
	f6 = m.G1
	if f6 == 0 {
		goto bf
	}
bg:
	bP = bO
v:
	f9 = m.G1
	if f9 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dc = 1
	gj = m.G1
	if gj == dc {
		cg = aZ
		ch = at
		ci = av
		cj = au
		cm = aF
		ck = dc
		goto i
	}
	dd = db
	goto Z
a5:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(W)))
	fN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(W)+20))
	K = fM
	a0 = fN
	bK = fO
	a1 = fP
	c3 = fR
	c4 = fQ
	goto a6
bi:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = K
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bN
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 24
	db = 0
	goto w
a7:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	c5 = fY
	goto a8
a9:
	f0 = m.G0
	c6 = f0 - 32
	m.G0 = c6
	a2 = base.B2i32(K == 0)
	h = c6
	goto ba
bb:
	if a2 == 0 {
		goto bj
	}
	c8 = a2
bk:
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	f2 = 520
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 4382
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c9
	if K != 0 {
		goto bl
	}
	bL = c9
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bL
	bM = h + 4
	bN = c8
	goto bc
bj:
	c7 = -1
	if a0 <= 0 {
		bP = c7
		goto v
	}
	c8 = c7
	goto bk
bl:
	bL = a0 - 1
	goto bm
bd:
	m.StepsLeft = b - 1
	f4 = Fn9299(m, bM, bK, a1)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bi
	}
	bO = f4
	goto be
bf:
	if K == 0 {
		bP = bO
		goto v
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(f8)
	goto bg
bh:
	m.G0 = h + 32
	db = bP
	goto w
aa:
	if c&3 == 0 {
		Y = c
		goto d
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gl == 0 {
		goto bn
	}
	a3 = c + 1
	if a3&3 == 0 {
		Y = a3
		goto d
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if gm == 0 {
		aw = a3
		goto e
	}
	a4 = c + 2
	if a4&3 == 0 {
		Y = a4
		goto d
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if gn == 0 {
		aw = a4
		goto e
	}
	de = 3
	a5 = c + de
	if a5&de == 0 {
		Y = a5
		goto d
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gp == 0 {
		aw = a5
		goto e
	}
	bQ = c + 4
	if bQ&3 != 0 {
		aw = bQ
		goto e
	}
	Y = bQ
d:
	df = Y - 5
	dg = Y - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = 4
	di = df + dh
	bR = dg + dh
	dj = *(*int32)(unsafe.Add(a, uint32(bR)))
	dk = -2139062144
	if (16843008-dj|dj)&dk == dk {
		df = di
		dg = bR
		goto bo
	}
	dl = di
	bS = bR
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 1
	dn = dl + dm
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if gq != 0 {
		dl = dn
		bS = bS + dm
		goto bp
	}
	aw = dn
e:
	do = aw - c
bq:
	n = do + c
	w = at
	o = av
	p = y
	q = au
	r = aF
	goto a
bn:
	do = 0
	goto bq
ac:
	bT = x + 16
	dr = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dr == 0 {
		goto br
	}
	dt = dr
bs:
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	bU = F - c
	bV = bT
	goto ad
br:
	ds = 42
	*(*int32)(unsafe.Add(a, uint32(bT))) = ds
	dt = ds
	goto bs
ae:
	bW = 0
	gt = m.G1
	if gt == 2 {
		goto bt
	}
	L = c
	a8 = bU
	bX = 25296824
	a9 = B
	du = bW
	dv = bW
bu:
	gE = m.G1
	if gE == 2 {
		goto bv
	}
	dw = bW
bw:
	gL = m.G1
	if gL == 0 {
		goto bx
	}
	ba = du
	i = dv
by:
	gN = m.G1
	if gN == 0 {
		goto bz
	}
	bZ = a8
	dA = ba
bA:
	gP = m.G1
	dB = 0
	if base.B2i32(gP == dB)|base.B2i32(dw == dB) != 0 {
		goto bB
	}
bC:
	gS = m.G1
	if gS == 0 {
		goto bD
	}
j:
	gV = m.G1
	if gV == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g5 = m.G1
	if g5 == 1 {
		cg = bU
		ch = bV
		ci = a6
		cj = a7
		cm = bi
		ck = 2
		goto i
	}
	goto af
bt:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 24
	gx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(Z)))
	gz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	L = gy
	a8 = gz
	bX = gA
	a9 = gB
	du = gD
	dv = gC
	goto bu
bF:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dA
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 24
	goto x
bv:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dw = gK
	goto bw
bx:
	gM = m.G0
	dx = gM - 32
	m.G0 = dx
	ba = base.B2i32(L == 0)
	i = dx
	goto by
bz:
	if ba == 0 {
		goto bG
	}
	dy = ba
bH:
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	gO = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(gO)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4382
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dz
	if L != 0 {
		goto bI
	}
	bY = dz
bJ:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bY
	bZ = i + 4
	dA = dy
	goto bA
bG:
	if a8 <= 0 {
		goto j
	}
	dy = -1
	goto bH
bI:
	bY = a8 - 1
	goto bJ
bB:
	m.StepsLeft = b - 1
	gQ = Fn9299(m, bZ, bX, a9)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bF
	}
	goto bC
bD:
	if L == 0 {
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(gU)
	goto j
bE:
	m.G0 = i + 32
	goto x
ag:
	if c&3 == 0 {
		ab = c
		goto f
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g7 == 0 {
		goto bK
	}
	bb = c + 1
	if bb&3 == 0 {
		ab = bb
		goto f
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if g8 == 0 {
		ax = bb
		goto g
	}
	bc = c + 2
	if bc&3 == 0 {
		ab = bc
		goto f
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if g9 == 0 {
		ax = bc
		goto g
	}
	dC = 3
	bd = c + dC
	if bd&dC == 0 {
		ab = bd
		goto f
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ha == 0 {
		ax = bd
		goto g
	}
	b0 = c + 4
	if b0&3 != 0 {
		ax = b0
		goto g
	}
	ab = b0
f:
	dD = ab - 5
	dE = ab - 4
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 4
	dG = dD + dF
	b1 = dE + dF
	dH = *(*int32)(unsafe.Add(a, uint32(b1)))
	dI = -2139062144
	if (16843008-dH|dH)&dI == dI {
		dD = dG
		dE = b1
		goto bL
	}
	dJ = dG
	b2 = b1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 1
	dL = dJ + dK
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if hb != 0 {
		dJ = dL
		b2 = b2 + dK
		goto bM
	}
	ax = dL
g:
	dM = ax - c
bN:
	G = dM + c
	H = 1
	P = a6
	Q = y
	E = a7
	R = bi
	goto b
bK:
	dM = 0
	goto bN
ai:
	hd = *(*int32)(unsafe.Add(a, _consts[94]))
	ay = *(*int32)(unsafe.Add(a, uint32(hd+552)))
	dP = ay + 16
	he = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if he&32 != 0 {
		goto bO
	}
	az = dP
bP:
	hg = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		n = c
		w = ay
		o = hg
		p = y
		q = ac
		r = ag
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	v = hh + az
	hi = base.B2i32(uint32(v) <= uint32(az))
	if uint32(v) <= uint32(az) {
		n = c
		w = ay
		o = hi
		p = v
		q = ac
		r = ag
		goto a
	}
	A = c
	l = az
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch ad - 46 {
	case 0:
		goto bR
	case 1:
		goto bS
	default:
	}
	hj = base.B2i32(ad == 0)
	if ad == 0 {
		n = A
		w = ad
		o = hj
		p = v
		q = ac
		r = ag
		goto a
	}
bT:
	if uint32(e) <= uint32(A) {
		D = A
		O = l
		ae = ad
		goto h
	}
	if uint32(v) <= uint32(l) {
		D = A
		O = l
		ae = ad
		goto h
	}
	aA = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = l + aA
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dS == 0 {
		goto y
	}
	if dS == 47 {
		goto y
	}
	aB = aA + 1
	b4 = aB + l
	b5 = A + aB
	if uint32(e) <= uint32(b5) {
		b6 = aB
		be = b5
		aC = b4
		goto z
	}
	if uint32(b4) < uint32(v) {
		aA = aB
		goto bU
	}
	b6 = aB
	be = b5
	aC = b4
z:
	if uint32(aC) <= uint32(l) {
		b7 = b6
		goto A
	}
	aD = aC - l
	if aD == 0 {
		b7 = aD
		goto A
	}
	base.MemoryCopy(m, be-aD, l, aD)
	b7 = aD
A:
	D = be
	O = aC
	ae = b7
h:
	hn = base.B2i32(uint32(e) <= uint32(D))
	if uint32(e) <= uint32(D) {
		n = D
		w = ae
		o = hn
		p = v
		q = ac
		r = ag
		goto a
	}
	ho = base.B2i32(uint32(O) < uint32(v))
	if uint32(O) < uint32(v) {
		A = D
		l = O
		goto bQ
	}
	dT = D
	dU = ae
	dV = ho
	dW = v
	goto aj
bO:
	hf = *(*int32)(unsafe.Add(a, uint32(dP)))
	az = hf
	goto bP
B:
	N = l + 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(N) {
		D = b3
		O = N
		ae = N
		goto h
	}
	dQ = N + 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if hm == 47 {
		N = dQ
		goto bV
	}
	D = b3
	O = N
	ae = dQ
	goto h
bS:
	hl = 33
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(hl)
	b3 = A + 1
	goto B
bR:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if hk != 47 {
		goto bT
	}
	b3 = A
	goto B
y:
	b6 = aA
	be = A + aA
	aC = dR
	goto z
ak:
	G = n
	H = 1
	P = o
	Q = p
	E = q
	R = r
	goto b
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d1 != 0 {
		goto bW
	}
	hs = *(*int32)(unsafe.Add(a, _consts[94]))
	b8 = *(*int32)(unsafe.Add(a, uint32(hs+552)))
	d2 = b8 + 16
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	if ht&32 != 0 {
		goto bX
	}
	b9 = d2
bY:
	hv = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	d3 = b9 + hv
	bf = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = d3 + bf
	if uint32(ca) <= uint32(b9) {
		goto b0
	}
	d4 = bf - 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(d4+d3))))
	if hw != 47 {
		bf = d4
		goto bZ
	}
b0:
	d5 = 0 - bf
	*(*int32)(unsafe.Add(a, uint32(x+12))) = d5
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	cb = d5
	cc = ca
b1:
	d6 = F - af
	if uint32(F) < uint32(af+cb) {
		goto b2
	}
	aE = cb
b3:
	if aE == 0 {
		goto C
	}
	if aE == 0 {
		goto C
	}
	base.MemoryCopy(m, af, cc, aE)
C:
	d7 = af + aE
	d8 = 1
	d9 = cc
	ea = d6
	goto an
bW:
	hr = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cb = hr
	cc = d1
	goto b1
bX:
	hu = *(*int32)(unsafe.Add(a, uint32(d2)))
	b9 = hu
	goto bY
b2:
	aE = d6
	goto b3
ao:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eb != 0 {
		c = G
		S = eb
		ah = H
		cH = P
		cI = Q
		ai = E
		g = R
		goto L
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(hz)
	ec = bg + 1
	goto ar
as:
	m.G0 = B + 32
	m.StepsLeft = b
	return cf
}
func Fn5377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, gi, gj, gk, gl, gm, E, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, H, y, cb, dz, O, cc, dA, cd, p, P, u, gz, gA, gB int32
	var gC, gD, gE, gF, c, gG, dB, dC, ce, q, gH, dD, ba, gI, gJ, gK int32
	var gL, gM, cf, gN, gO, gP, av, dE, dF, gQ, gR, gS, gT, gU, gV, gW int32
	var aw, gX, gY, dG, dH, Y, dI, ax, gZ, g0, g1, dJ, g2, g3, cg, g4 int32
	var bb, g5, ay, g6, g7, dK, g8, bc, g9, dL, ha, bd, hb, hc, hd, ch int32
	var he, ci, hf, hg, hh, be, bf, bg, hi, hj, hk, hl, hm, hn, cj, ho int32
	var hp, hq, dM, hr, S, hs, ht, ck, hu, dN, hv, z, az, I, hw, hx int32
	var hy, bh, hz, bi, hA, hB, hC, hD, hE, bj, hF, hG, hH, hI, bk, cl int32
	var dO, dP, hJ, hK, hL, hM, hN, hO, hP, dQ, hQ, hR, hS, cm, cn, hT int32
	var dR, hU, hV, dS, hW, hX, hY, hZ, h0, h1, h2, bl, h3, h4, h5, dT int32
	var dU, h6, aA, h7, dV, dW, h8, h9, bm, ia, aB, dX, ib, dY, ic, dZ int32
	var d0, d1, d2, bn, d3, id, ie, bo, ig, bp, ih, ii, ij, ik, il, bq int32
	var im, in, io, ip, br, co, d4, d5, iq, ir, is, it, iu, iv, iw, d6 int32
	var ix, iy, iz, cp, cq, iA, d7, iB, iC, d8, iD, iE, iF, iG, iH, iI int32
	var iJ, bs, iK, iL, iM, d9, iN, bt, iO, ea, iP, iQ, eb, A, ec, iR int32
	var ed, iS, ee, ef, T, eg, Z, cr, bu, U, V, iT, eh, iU, iV, iW int32
	var iX, iY, cs, iZ, i0, i1, ct, aC, cu, i2, i3, i4, i5, i6, i7, i8 int32
	var cv, i9, ja, bv, jb, ei, ej, jc, jd, bw, je, jf, cw, jg, jh, ek int32
	var ji, el, jj, em, en, eo, jk, jl, jm, jn, jo, jp, cx, jq, jr, js int32
	var ep, jt, eq, ju, er, jv, jw, es, cy, ah, jx, jy, jz, cz, jA, bx int32
	var jB, jC, by, jD, et, jE, jF, jG, jH, jI, cA, jJ, jK, jL, B, aa int32
	var cB, jM, jN, jO, jP, jQ, jR, jS, ai, jT, eu, jU, jV, cC, jW, jX int32
	var bz, jY, jZ, ev, j0, ew, j1, j2, bA, j3, j4, j5, ex, j6, cD, aD int32
	var bB, j7, j8, j9, ka, cE, kb, kc, kd, ke, kf, aE, aF, aG, kg, kh int32
	var ki, kj, kk, kl, cF, km, kn, ko, ey, kp, cG, kq, bC, kr, ks, kt int32
	var ez, cH, eA, eB, eC, eD, ku, J, bD, cI, W, aH, ab, aj, kv, bE int32
	var kw, cJ, kx, ky, kz, kA, kB, cK, kC, kD, kE, bF, cL, cM, kF, kG int32
	var kH, kI, kJ, kK, kL, cN, kM, eE, kN, kO, bG, kP, kQ, eF, kR, eG int32
	var kS, kT, eH, eI, kU, kV, kW, kX, kY, kZ, cO, k0, k1, k2, eJ, k3 int32
	var Q, k4, k5, bH, k6, eK, k7, k8, k9, la, lb, eL, lc, ld, aI, eM int32
	var le, lf, lg, lh, li, lj, lk, eN, ll, lm, cP, ln, eO, lo, lp, eP int32
	var lq, lr, ls, lt, lu, lv, lw, eQ, lx, ly, lz, eR, lA, o, lB, eS int32
	var lC, cQ, r, lD, lE, lF, t, lG, lH, aJ, lI, eT, lJ, lK, lL, lM int32
	var lN, eU, lO, lP, bI, eV, lQ, lR, lS, lT, lU, lV, lW, eW, lX, lY int32
	var cR, lZ, eX, cS, l2, l3, eY, l4, l5, l6, l7, l8, l9, ma, eZ, mb int32
	var mc, md, e0, me, ak, mf, mg, mh, mi, e1, mj, e2, cT, bJ, mk, e3 int32
	var cU, cV, bK, cW, cX, v, ml, e4, mm, mn, mo, mp, mq, cY, mr, ms int32
	var mt, cZ, aK, c0, mu, mv, mw, mx, my, mz, mA, c1, mB, mC, bL, mD int32
	var e5, e6, mE, mF, bM, mG, mH, c2, mI, mJ, e7, mK, e8, mL, e9, fa int32
	var fb, mM, mN, mO, mP, mQ, mR, c3, mS, mT, mU, fc, mV, fd, mW, fe int32
	var ff, fg, C, X, s, fh, w, mX, c4, fi, mY, mZ, m0, fj, fk, R int32
	var c5, m1, fl, m2, m3, aL, m4, fm, m5, m6, m7, c6, m8, aM, m9, c7 int32
	var na, nb, nc, nd, ne, aN, nf, ng, nh, ni, nj, bN, c8, c9, da, db int32
	var nk, nl, nm, nn, no, np, nq, nr, fn, fo, ns, nt, fp, nu, nv, nw int32
	var nx, ny, nz, nA, aO, nB, nC, nD, fq, nE, dc, nF, bO, nG, dd, nH int32
	var nI, nJ, nK, nL, fr, nM, nN, bP, fs, nO, nP, nQ, nR, nS, nT, nU int32
	var ft, nV, fu, ac, fv, nW, nX, nY, fw, nZ, n0, de, n1, fx, n2, n3 int32
	var n4, n5, n6, n7, n8, fy, n9, oa, ob, fz, oc, fA, od, oe, fB, bQ int32
	var df, of, bR, og, oh, oi, oj, ok, bS, ol, om, on, oo, x, fC, fD int32
	var aP, op, oq, or, os, ot, ou, ov, al, ow, ox, fE, fF, bT, dg, oy int32
	var fG, dh, oz, fH, oA, oB, K, oC, bU, oD, bV, fI, fJ, aQ, di, oE int32
	var oF, fK, oG, aR, oH, oI, oJ, bW, bX, oK, oL, oM, fL, ad, am, an int32
	var ao, oN, oO, oP, bY, oQ, oR, oS, fM, oT, aS, aT, aU, aV, aW, oU int32
	var oV, oW, oX, oY, oZ, bZ, o0, o1, o2, fN, o3, ap, o4, o5, b0, o6 int32
	var o7, L, o8, fO, o9, pa, pb, pc, pd, aX, pe, pf, pg, ph, pi, aY int32
	var N, ae, dj, fP, pj, pk, pl, pm, pn, po, pp, aq, pq, fQ, pr, ps int32
	var fR, b1, pt, fS, fT, dk, pu, fU, dl, pv, pw, fV, px, ar, fW, py int32
	var pz, as, pA, fX, pB, pC, pD, pE, b2, pF, pG, pH, fY, fZ, pI, f0 int32
	var pJ, pK, pL, pM, pN, aZ, a0, a1, a2, pO, pP, pQ, pR, pS, pT, a3 int32
	var pU, pV, pW, pX, pY, f1, pZ, p0, f2, b3, p1, p2, p3, b4, p4, f3 int32
	var p5, b5, dm, p6, f4, p7, p8, p9, qa, qb, dn, qc, qd, qe, D, af int32
	var do, qf, qg, qh, qi, qj, qk, ql, at, qm, f5, qn, qo, dp, qp, qq int32
	var b6, qr, qs, f6, qt, f7, qu, qv, b7, qw, qx, qy, f8, qz, dq, a4 int32
	var b8, qA, qB, qC, qD, dr, qE, qF, qG, qH, qI, a5, a6, a7, qJ, qK int32
	var qL, qM, qN, qO, ds, qP, qQ, qR, f9, qS, dt, qT, b9, du, ca, qU int32
	var qV, au, a8, a9, qW, qX, qY, dv, dw, ga, gb, qZ, q0, gc, gd, ge int32
	var gf, gg, dx, gh, q1, dy, q2, q3, q4, q5, ag, q6, d, e, f, g int32
	var h, i, j, k, l, n, q7, q8, q9, ra, rb, rc, F, rd, re, rf int32
	_, _, _ = pJ, pM, q3
	G = 0
	gi = m.G1
	if gi == 2 {
		goto J
	}
	H = l0
	y = l1
	cb = G
	dz = G
	O = G
	cc = G
	dA = G
	cd = G
	p = G
	P = G
	u = G
K:
	gz = m.G1
	if gz == 2 {
		goto L
	}
	c = G
M:
	gG = m.G1
	if gG == 0 {
		goto N
	}
	ce = dz
	q = dA
O:
	gH = m.G1
	dD = 0
	if base.B2i32(gH == dD)|base.B2i32(c == dD) != 0 {
		goto P
	}
	S = cb
Q:
	hs = m.G1
	if hs == 0 {
		goto R
	}
	ck = ce
S:
	hu = m.G1
	if hu == 0 {
		goto T
	}
	z = ck
	az = cc
	I = cd
U:
	hw = m.G1
	if hw == 0 {
		goto V
	}
	bh = az
W:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 1) != 0 {
		goto X
	}
	aA = bh
Y:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(c == 2) != 0 {
		goto Z
	}
	bm = S
aa:
	ia = m.G1
	if ia == 0 {
		goto ab
	}
	aB = bm
	dX = aA
ac:
	ib = m.G1
	if ib == 0 {
		goto ad
	}
	d2 = dX
ae:
	bn = aB
	d3 = d2
af:
	id = m.G1
	if id == 0 {
		goto ag
	}
	bo = d3
ah:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(c == 3) != 0 {
		goto ai
	}
	bt = bo
aj:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(c == 4) != 0 {
		goto ak
	}
	eb = bn
al:
	A = eb
	ec = bt
am:
	iR = m.G1
	if iR == 0 {
		goto an
	}
	ee = z
	ef = O
	T = ec
	eg = I
	Z = P
ao:
	cr = y
	bu = ee
	U = ef
	V = eg
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(c == 5) != 0 {
		goto aq
	}
	eq = cr
ar:
	ju = m.G1
	if ju == 0 {
		goto as
	}
	cy = eq
	ah = bu
at:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(c == 6) != 0 {
		goto au
	}
	cz = cy
av:
	jA = m.G1
	if jA != 0 {
		goto aw
	}
	bx = base.B2i32(cz == 0)
ax:
	jB = m.G1
	if jB == 0 {
		goto ay
	}
	by = bx
az:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 7) != 0 {
		goto aA
	}
	cG = by
aB:
	kq = m.G1
	if kq == 0 {
		goto aC
	}
	bC = cG
aD:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 8) != 0 {
		goto aE
	}
aF:
	kt = m.G1
	if kt == 0 {
		goto aG
	}
	eB = ah
	eC = U
	eD = V
aH:
	ku = m.G1
	if ku == 0 {
		goto aI
	}
	J = bC
	bD = A
	cI = eB
	W = eC
	aH = T
	ab = eD
	aj = Z
n:
	kv = m.G1
	if kv != 0 {
		goto aJ
	}
	bE = q + 8
aK:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
	Q = bD
aM:
	k4 = m.G1
	if k4 == 0 {
		goto aN
	}
	bH = bE
aO:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(c == 10) != 0 {
		goto aP
	}
	o = aH
aQ:
	lB = m.G1
	if lB == 0 {
		goto aR
	}
	cQ = bH
	r = u
aS:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(c == 11) != 0 {
		goto aT
	}
	t = aj
aU:
	lG = m.G1
	if lG == 0 {
		goto aV
	}
	aJ = cQ
aW:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(c == 12) != 0 {
		goto aX
	}
	ak = ab
aY:
	mf = m.G1
	if mf == 0 {
		goto aZ
	}
a0:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(c == 13) != 0 {
		goto a1
	}
	e1 = aJ
a2:
	mj = m.G1
	if mj == 0 {
		goto a3
	}
	cT = e1
	bJ = W
a4:
	mk = m.G1
	if mk == 0 {
		goto a5
	}
	e3 = p
a6:
	cU = J
	cV = Q
	bK = cT
	cW = bJ
	cX = ak
	v = e3
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(c == 14) != 0 {
		goto a8
	}
	fd = bK
a9:
	mW = m.G1
	if mW == 0 {
		goto ba
	}
	ff = fd
	fg = cX
bb:
	C = cU
	X = cV
	s = ff
	fh = cW
	w = fg
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = m.G1
	if mX == 0 {
		goto bd
	}
	R = X
	c5 = fh
be:
	m1 = m.G1
	if m1 == 0 {
		goto bf
	}
	aL = c5
bg:
	m4 = m.G1
	if aL != 0 {
		goto bh
	}
	fm = 1
bi:
	if fm != 0 {
		goto bj
	}
	aM = aL
bk:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(c == 16) != 0 {
		goto bl
	}
	dc = R
bm:
	nF = m.G1
	if nF == 0 {
		goto bn
	}
	bO = dc
bo:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(c == 17) != 0 {
		goto bp
	}
	fA = bO
bq:
	od = m.G1
	if od == 0 {
		goto br
	}
	fB = fA
bs:
	bQ = fB
	df = aM
bt:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(c == 18) != 0 {
		goto bu
	}
	ap = df
bv:
	o4 = m.G1
	if o4 == 0 {
		goto bw
	}
	b0 = bQ
bx:
	o6 = m.G1
	if o6 == 0 {
		goto by
	}
	L = b0
bz:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(c == 19) != 0 {
		goto bA
	}
bB:
	pY = m.G1
	if pY == 0 {
		goto bC
	}
	b3 = ap
bD:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(c == 20) != 0 {
		goto bE
	}
	b4 = b3
bF:
	p4 = m.G1
	if p4 == 0 {
		goto bG
	}
	b5 = C
	dm = b4
bH:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(c == 21) != 0 {
		goto bI
	}
	dt = b5
bJ:
	qT = m.G1
	if qT == 0 {
		goto bK
	}
	b9 = dt
	du = L
	ca = dm
o:
	qU = m.G1
	if qU == 0 {
		goto bL
	}
	au = b9
	a8 = du
	a9 = ca
p:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(c == 22) != 0 {
		goto bM
	}
bN:
	qY = m.G1
	if qY == 0 {
		goto bO
	}
	ga = s
	gb = v
bP:
	qZ = m.G1
	if qZ == 0 {
		goto bQ
	}
	gc = w
bR:
	gd = au
	ge = a8
	gf = ga
	gg = a9
	dx = gc
	gh = gb
bS:
	q1 = m.G1
	if q1 != 0 {
		goto bT
	}
	dy = 0
bU:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(c == 23) != 0 {
		goto bV
	}
bW:
	q5 = m.G1
	if q5 == 0 {
		goto bX
	}
bY:
	ag = dy
b:
	q6 = m.G1
	if q6 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 44
	gm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gt = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gu = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+32))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+36))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+40))
	gy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	H = gn
	y = gy
	cb = gp
	dz = gq
	O = gr
	cc = gs
	dA = gt
	cd = gu
	p = gv
	P = gw
	u = gx
	goto K
a:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = n
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 4
	rc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = l
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 44
	m.StepsLeft = b
	return 0
L:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	c = gF
	goto M
N:
	dB = m.G0
	dC = dB - 16
	m.G0 = dC
	ce = dB
	q = dC
	goto O
P:
	ba = 0
	gI = m.G1
	if gI == 2 {
		goto b0
	}
	av = H
	dE = ba
	dF = ba
b1:
	gQ = m.G1
	if gQ == 2 {
		goto b2
	}
	aw = ba
b3:
	gX = m.G1
	if gX == 0 {
		goto b4
	}
	Y = dE
	dI = ba
	ax = dF
b5:
	gZ = m.G1
	if gZ == 0 {
		goto b6
	}
b7:
	g1 = m.G1
	dJ = 0
	if base.B2i32(g1 == dJ)|base.B2i32(aw == dJ) != 0 {
		goto b8
	}
	cg = Y
b9:
	g4 = m.G1
	if g4 == 0 {
		goto ca
	}
cb:
	bb = cg
cc:
	g5 = m.G1
	if g5 != 0 {
		goto cd
	}
	ay = ax + 12
ce:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aw == 1) != 0 {
		goto cf
	}
	bc = bb
cg:
	g9 = m.G1
	if g9 == 0 {
		goto ch
	}
	bd = bc
ci:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aw == 2) != 0 {
		goto cj
	}
ck:
	hd = m.G1
	if hd == 0 {
		goto cl
	}
	ch = bd
cm:
	he = m.G1
	if he == 0 {
		goto cn
	}
	ci = ch
co:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(aw == 3) != 0 {
		goto cp
	}
cq:
	hh = m.G1
	if hh == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hr = m.G1
	if hr == 1 {
		d = y
		e = cb
		f = ce
		g = O
		h = cc
		i = cd
		j = p
		k = P
		l = u
		n = 0
		goto a
	}
	S = dM
	goto Q
b0:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 12
	gM = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(cf)))
	gO = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	av = gN
	dE = gO
	dF = gP
	goto b1
g:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = bg
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = be
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ax
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 12
	dM = 0
	goto q
b2:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	aw = gW
	goto b3
b4:
	gY = m.G0
	dG = gY - 16
	m.G0 = dG
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	Y = dH
	dI = base.B2i32(dH == 0)
	ax = dG
	goto b5
b6:
	if dI != 0 {
		goto r
	}
	if Y&3 != 0 {
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g0&31 == 5 {
		bb = Y
		goto cc
	}
r:
	goto b7
b8:
	m.StepsLeft = b - 1
	g2 = Fn7561(m, Y, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		be = av
		bf = Y
		bg = 0
		goto g
	}
	cg = g2
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(av))) = cg
	goto cb
cd:
	ay = av
	goto ce
cf:
	m.StepsLeft = b - 1
	g7 = Fn9516(m, bb, ay)
	a = m.M
	b = m.StepsLeft
	dK = 1
	g8 = m.G1
	if g8 == dK {
		be = ay
		bf = bb
		bg = dK
		goto g
	}
	bc = g7
	goto cg
ch:
	if bc != 0 {
		ch = bc
		goto cm
	}
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if ha != 0 {
		ci = dL
		goto co
	}
	bd = dL
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4979(m, bd, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		be = ay
		bf = bd
		bg = 2
		goto g
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	m.G0 = ax + 16
	dM = ch
	goto q
cp:
	m.StepsLeft = b - 1
	Fn4979(m, ci, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		be = ay
		bf = ci
		bg = 3
		goto g
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ht = *(*int32)(unsafe.Add(a, uint32(y)))
	ck = ht
	goto S
T:
	if ck != 0 {
		dN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
		hv = *(*int32)(unsafe.Add(a, uint32(H)))
		z = hv
		az = dN - 46
		I = dN
		goto U
	}
	ag = 0
	goto b
V:
	switch az {
	case 0:
		aB = S
		dX = az
		goto ac
	case 1:
		bn = S
		d3 = az
		goto af
	default:
	}
	hx = base.B2i32(I != 126)
	if I != 126 {
		J = y
		bD = S
		cI = z
		W = O
		aH = hx
		ab = I
		aj = P
		goto n
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bh = hy + 3
	goto W
X:
	bi = 0
	hA = m.G1
	if hA == 2 {
		goto cs
	}
	bk = bi
	cl = bh
	dO = bi
	dP = bi
ct:
	hJ = m.G1
	if hJ == 2 {
		goto cu
	}
	dQ = bi
cv:
	hQ = m.G1
	if hQ == 0 {
		goto cw
	}
	cm = dO
	cn = dP
cx:
	hT = m.G1
	dR = 0
	if base.B2i32(hT == dR)|base.B2i32(dQ == dR) != 0 {
		goto cy
	}
	dS = bk
cz:
	hW = m.G1
	if hW == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dU = 1
	h6 = m.G1
	if h6 == dU {
		d = y
		e = S
		f = z
		g = O
		h = bh
		i = I
		j = p
		k = P
		l = u
		n = dU
		goto a
	}
	aA = dT
	goto Y
cs:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 16
	hE = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(bj)))
	hG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = hF
	cl = hG
	dO = hI
	dP = hH
	goto ct
cB:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cm
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 16
	dT = 0
	goto s
cu:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dQ = hP
	goto cv
cw:
	hR = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	hS = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	cm = hR
	cn = hS
	goto cx
cy:
	m.StepsLeft = b - 1
	hU = Fn9412(m, cm, bk, cl, cn)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cB
	}
	dS = hU
	goto cz
cA:
	dT = dS
	goto s
Z:
	dV = 2
	dW = 0
	m.StepsLeft = b - 1
	h8 = Fn5358(m, z, dV, dW, dW, aA)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		d = y
		e = S
		f = z
		g = O
		h = aA
		i = I
		j = p
		k = P
		l = u
		n = dV
		goto a
	}
	bm = h8
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	A = bm
	ec = aA
	goto am
ad:
	dY = 1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(aB+dY))))
	if ic == 46 {
		goto cC
	}
	dZ = dY
cD:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+aB))))
	d1 = base.B2i32(d0 != 47)
	if d0 != 47 {
		J = y
		bD = aB
		cI = z
		W = O
		aH = d1
		ab = I
		aj = P
		goto n
	}
	d2 = d1
	goto ae
cC:
	dZ = 2
	goto cD
ag:
	ie = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bo = ie + 3
	goto ah
ai:
	bp = 0
	ih = m.G1
	if ih == 2 {
		goto cE
	}
	br = bp
	co = bo
	d4 = bp
	d5 = bp
cF:
	iq = m.G1
	if iq == 2 {
		goto cG
	}
	d6 = bp
cH:
	ix = m.G1
	if ix == 0 {
		goto cI
	}
	cp = d4
	cq = d5
cJ:
	iA = m.G1
	d7 = 0
	if base.B2i32(iA == d7)|base.B2i32(d6 == d7) != 0 {
		goto cK
	}
	d8 = br
cL:
	iD = m.G1
	if iD == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		d = y
		e = bn
		f = z
		g = O
		h = bo
		i = I
		j = p
		k = P
		l = u
		n = 3
		goto a
	}
	bt = d9
	goto aj
cE:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 16
	il = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bq)))
	in = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = im
	co = in
	d4 = ip
	d5 = io
	goto cF
cN:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cp
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	d9 = 0
	goto t
cG:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	d6 = iw
	goto cH
cI:
	iy = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	iz = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	cp = iy
	cq = iz
	goto cJ
cK:
	m.StepsLeft = b - 1
	iB = Fn9412(m, cp, br, co, cq)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cN
	}
	d8 = iB
	goto cL
cM:
	d9 = d8
	goto t
ak:
	ea = 0
	m.StepsLeft = b - 1
	iP = Fn5358(m, z, 2, ea, ea, bt)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		d = y
		e = bn
		f = z
		g = O
		h = bt
		i = I
		j = p
		k = P
		l = u
		n = 4
		goto a
	}
	eb = iP
	goto al
an:
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if ed != 0 {
		iS = *(*int32)(unsafe.Add(a, uint32(A+12)))
		ee = ed
		ef = 1
		T = A + 16
		eg = y + 4
		Z = iS
		goto ao
	}
	ag = 0
	goto b
aq:
	eh = 0
	iU = m.G1
	if iU == 2 {
		goto cO
	}
	ct = A
	aC = bu
	cu = eh
cP:
	i2 = m.G1
	if i2 == 2 {
		goto cQ
	}
	cv = eh
cR:
	i9 = m.G1
	if i9 == 0 {
		goto cS
	}
	bv = ct
cT:
	jb = m.G1
	ei = 0
	if base.B2i32(jb == ei)|base.B2i32(cv == ei) != 0 {
		goto cU
	}
cV:
	jd = m.G1
	if jd == 0 {
		goto cW
	}
	bw = bv
cX:
	je = m.G1
	if je == 0 {
		goto cY
	}
	cw = cu
cZ:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(cv == 1) != 0 {
		goto c0
	}
	el = bw
c1:
	jj = m.G1
	if jj == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jt = m.G1
	if jt == 1 {
		d = cr
		e = A
		f = bu
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 5
		goto a
	}
	eq = ep
	goto ar
cO:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	i0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ct = iZ
	aC = i0
	cu = i1
	goto cP
v:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = eo
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = em
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = en
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	ep = 0
	goto u
cQ:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cv = i8
	goto cR
cS:
	if aC != 0 {
		bw = ct
		goto cX
	}
	ja = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = ja
	goto cT
cU:
	ej = 0
	m.StepsLeft = b - 1
	Fn4979(m, bv, 25234939, ej)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		em = bv
		en = cu
		eo = ej
		goto v
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	jf = Fn12614(m, aC)
	a = m.M
	b = m.StepsLeft
	cw = jf
	goto cZ
c0:
	m.StepsLeft = b - 1
	jh = Fn9457(m, bw, aC, cw)
	a = m.M
	b = m.StepsLeft
	ek = 1
	ji = m.G1
	if ji == ek {
		em = bw
		en = cw
		eo = ek
		goto v
	}
	el = jh
	goto c1
c2:
	ep = el
	goto u
as:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	jv = base.B2i32(er&32 == 0)
	if er&32 == 0 {
		goto c3
	}
	jw = *(*int32)(unsafe.Add(a, uint32(T)))
	es = jw
c4:
	cy = jv
	ah = es
	goto at
c3:
	es = T
	goto c4
au:
	m.StepsLeft = b - 1
	jy = Fn5376(m, ah)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		d = cy
		e = A
		f = ah
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 6
		goto a
	}
	cz = jy
	goto av
aw:
	bx = cz
	goto ax
ay:
	if bx != 0 {
		bC = bx
		goto aD
	}
	jC = *(*int32)(unsafe.Add(a, uint32(H)))
	by = jC
	goto az
aA:
	et = 0
	jE = m.G1
	if jE == 2 {
		goto c5
	}
	B = A
	aa = by
	cB = et
c6:
	jM = m.G1
	if jM == 2 {
		goto c7
	}
	ai = et
c8:
	jT = m.G1
	eu = 0
	if base.B2i32(jT == eu)|base.B2i32(ai == eu) != 0 {
		goto c9
	}
	cC = cB
da:
	jW = m.G1
	if jW|cC&-3 == 0 {
		goto db
	}
	bz = cC
dc:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(ai == 1) != 0 {
		goto dd
	}
	ew = bz
de:
	j1 = m.G1
	if j1 == 0 {
		goto df
	}
	bA = ew
dg:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(ai == 2) != 0 {
		goto dh
	}
	ex = bA
di:
	j6 = m.G1
	if j6 == 0 {
		goto dj
	}
	aD = aa
	bB = ex
dk:
	j7 = m.G1
	if j7 == 0 {
		goto dl
	}
dm:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(ai == 3) != 0 {
		goto dn
	}
k:
	ka = m.G1
	if ka != 0 {
		goto do
	}
	cE = base.B2i32(B == 0)
dp:
	kb = m.G1
	if kb == 0 {
		goto dq
	}
dr:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(ai == 4) != 0 {
		goto ds
	}
h:
	kf = m.G1
	if kf == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kp = m.G1
	if kp == 1 {
		d = by
		e = A
		f = ah
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 7
		goto a
	}
	cG = ey
	goto aB
c5:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 12
	jI = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	jK = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	B = jJ
	aa = jL
	cB = jK
	goto c6
c:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = aG
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = B
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = aF
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 12
	ey = 0
	goto w
c7:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	ai = jS
	goto c8
c9:
	m.StepsLeft = b - 1
	jU = Fn4504(m, aa)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		aE = aa
		aF = cB
		aG = 0
		goto c
	}
	cC = jU
	goto da
db:
	m.StepsLeft = b - 1
	jX = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	bz = jX
	goto dc
dd:
	m.StepsLeft = b - 1
	jZ = Fn4536(m, B, bz)
	a = m.M
	b = m.StepsLeft
	ev = 1
	j0 = m.G1
	if j0 == ev {
		aE = aa
		aF = bz
		aG = ev
		goto c
	}
	ew = jZ
	goto de
df:
	j2 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	bA = j2
	goto dg
dh:
	m.StepsLeft = b - 1
	j4 = Fn9415(m, B, bA)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		aE = aa
		aF = bA
		aG = 2
		goto c
	}
	ex = j4
	goto di
dj:
	m.StepsLeft = b - 1
	cD = Fn7518(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B+4))) = cD
	aD = cD
	bB = base.B2i32(cD == 0)
	goto dk
dl:
	if bB != 0 {
		goto k
	}
	if aD&3 != 0 {
		goto k
	}
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn5546(m, B, aD)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		aE = aD
		aF = bB
		aG = 3
		goto c
	}
	goto k
do:
	cE = aD
	goto dp
dq:
	if cE != 0 {
		goto h
	}
	if B&3 != 0 {
		goto h
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if kc&8 != 0 {
		goto h
	}
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn10498(m, B)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		aE = cE
		aF = bB
		aG = 4
		goto c
	}
	goto h
dt:
	ey = B
	goto w
aC:
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	ag = U
	goto b
aE:
	m.StepsLeft = b - 1
	Fn9453(m, A, Z)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = bC
		e = A
		f = ah
		g = U
		h = T
		i = V
		j = p
		k = Z
		l = u
		n = 8
		goto a
	}
	goto aF
aG:
	ez = U + 1
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	eA = V + 4
	if cH != 0 {
		cr = bC
		bu = cH
		U = ez
		V = eA
		goto ap
	}
	eB = cH
	eC = ez
	eD = eA
	goto aH
aI:
	ag = 0
	goto b
aJ:
	bE = cI
	goto aK
aL:
	cJ = 0
	kx = m.G1
	if kx == 2 {
		goto du
	}
	bF = bE
	cL = cJ
	cM = cJ
dv:
	kF = m.G1
	if kF == 2 {
		goto dw
	}
	cN = cJ
dx:
	kM = m.G1
	eE = 0
	if base.B2i32(kM == eE)|base.B2i32(cN == eE) != 0 {
		goto dy
	}
	bG = cL
dz:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(cN == 1) != 0 {
		goto dA
	}
	eG = cM
dB:
	kS = m.G1
	if kS == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k3 = m.G1
	if k3 == 1 {
		d = J
		e = bD
		f = bE
		g = W
		h = aH
		i = ab
		j = p
		k = aj
		l = u
		n = 9
		goto a
	}
	Q = eJ
	goto aM
du:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 12
	kB = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(cK)))
	kD = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	bF = kC
	cL = kE
	cM = kD
	goto dv
y:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = eI
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bF
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cM
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 12
	eJ = 0
	goto x
dw:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	cN = kL
	goto dx
dy:
	m.StepsLeft = b - 1
	kN = Fn4245(m)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		eH = cL
		eI = 0
		goto y
	}
	bG = kN
	goto dz
dA:
	m.StepsLeft = b - 1
	kQ = Fn7131(m, bG)
	a = m.M
	b = m.StepsLeft
	eF = 1
	kR = m.G1
	if kR == eF {
		eH = bG
		eI = eF
		goto y
	}
	eG = kQ
	goto dB
dC:
	if bF != 0 {
		goto dD
	}
dE:
	eJ = eG
	goto x
dD:
	kT = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = kT
	goto dE
aN:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	if Q != 0 {
		k5 = *(*int32)(unsafe.Add(a, uint32(H)))
		bH = k5
		goto aO
	}
	ag = 0
	goto b
aP:
	eK = 0
	k7 = m.G1
	if k7 == 2 {
		goto dF
	}
	aI = bH
	eM = eK
dG:
	le = m.G1
	if le == 2 {
		goto dH
	}
	eN = eK
dI:
	ll = m.G1
	if ll == 0 {
		goto dJ
	}
	cP = eM
dK:
	ln = m.G1
	eO = 0
	if base.B2i32(ln == eO)|base.B2i32(eN == eO) != 0 {
		goto dL
	}
	eP = aI
dM:
	lq = m.G1
	if lq == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lA = m.G1
	if lA == 1 {
		d = J
		e = Q
		f = bH
		g = W
		h = aH
		i = ab
		j = p
		k = aj
		l = u
		n = 10
		goto a
	}
	o = eR
	goto aQ
dF:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 8
	lb = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(eL)))
	ld = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	aI = lc
	eM = ld
	goto dG
dO:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aI
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = cP
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 8
	eR = 0
	goto z
dH:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	eN = lk
	goto dI
dJ:
	m.StepsLeft = b - 1
	lm = Fn7518(m, aI)
	a = m.M
	b = m.StepsLeft
	cP = lm
	goto dK
dL:
	m.StepsLeft = b - 1
	lo = Fn9449(m, cP, aI)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto dO
	}
	eP = lo
	goto dM
dN:
	eR = eP
	goto z
aR:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	eS = o + 12
	lC = *(*int32)(unsafe.Add(a, uint32(eS)))
	cQ = eS
	r = lC
	goto aS
aT:
	m.StepsLeft = b - 1
	lE = Fn5379(m, o)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		d = J
		e = Q
		f = cQ
		g = W
		h = o
		i = ab
		j = p
		k = aj
		l = r
		n = 11
		goto a
	}
	t = lE
	goto aU
aV:
	lH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = r + lH + 2
	goto aW
aX:
	eT = 0
	lJ = m.G1
	if lJ == 2 {
		goto dP
	}
	bI = aJ
	eV = eT
dQ:
	lQ = m.G1
	if lQ == 2 {
		goto dR
	}
	eW = eT
dS:
	lX = m.G1
	if lX == 0 {
		goto dT
	}
	cR = eV
dU:
	lZ = m.G1
	eX = 0
	if base.B2i32(lZ == eX)|base.B2i32(eW == eX) != 0 {
		goto dV
	}
	eY = bI
dW:
	l4 = m.G1
	if l4 == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	me = m.G1
	if me == 1 {
		d = J
		e = Q
		f = aJ
		g = W
		h = o
		i = ab
		j = p
		k = t
		l = r
		n = 12
		goto a
	}
	ak = e0
	goto aY
dP:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 8
	lN = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(eU)))
	lP = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	bI = lO
	eV = lP
	goto dQ
dY:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cS
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bI
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = cR
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 8
	e0 = 0
	goto A
dR:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	eW = lW
	goto dS
dT:
	m.StepsLeft = b - 1
	lY = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	cR = lY
	goto dU
dV:
	cS = 0
	m.StepsLeft = b - 1
	l2 = Fn9412(m, cS, cS, bI, cR)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		goto dY
	}
	eY = l2
	goto dW
dX:
	e0 = eY
	goto A
aZ:
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	goto a0
a1:
	m.StepsLeft = b - 1
	mh = Fn4536(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		d = J
		e = Q
		f = aJ
		g = W
		h = o
		i = ak
		j = p
		k = t
		l = r
		n = 13
		goto a
	}
	e1 = mh
	goto a2
a3:
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	cT = e2
	bJ = base.B2i32(e2 == 0)
	goto a4
a5:
	if bJ != 0 {
		gd = J
		ge = Q
		gf = cT
		gg = bJ
		dx = ak
		gh = p
		goto bS
	}
	e3 = 0
	goto a6
a8:
	e4 = 0
	mm = m.G1
	if mm == 2 {
		goto dZ
	}
	cZ = o
	aK = bK
	c0 = e4
d0:
	mu = m.G1
	if mu == 2 {
		goto d1
	}
	c1 = e4
d2:
	mB = m.G1
	if mB == 0 {
		goto d3
	}
	bL = cZ
d4:
	mD = m.G1
	e5 = 0
	if base.B2i32(mD == e5)|base.B2i32(c1 == e5) != 0 {
		goto d5
	}
d6:
	mF = m.G1
	if mF == 0 {
		goto d7
	}
	bM = bL
d8:
	mG = m.G1
	if mG == 0 {
		goto d9
	}
	c2 = c0
ea:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(c1 == 1) != 0 {
		goto eb
	}
	e8 = bM
ec:
	mL = m.G1
	if mL == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mV = m.G1
	if mV == 1 {
		d = cU
		e = cV
		f = bK
		g = cW
		h = o
		i = cX
		j = v
		k = t
		l = r
		n = 14
		goto a
	}
	fd = fc
	goto a9
dZ:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 12
	mq = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = *(*int32)(unsafe.Add(a, uint32(cY)))
	ms = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = mr
	aK = ms
	c0 = mt
	goto d0
C:
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = fb
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 4
	mR = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = e9
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = fa
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 12
	fc = 0
	goto B
d1:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	c1 = mA
	goto d2
d3:
	if aK != 0 {
		bM = cZ
		goto d8
	}
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = mC
	goto d4
d5:
	e6 = 0
	m.StepsLeft = b - 1
	Fn4979(m, bL, 25234939, e6)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		e9 = bL
		fa = c0
		fb = e6
		goto C
	}
	goto d6
d7:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	m.StepsLeft = b - 1
	mH = Fn12614(m, aK)
	a = m.M
	b = m.StepsLeft
	c2 = mH
	goto ea
eb:
	m.StepsLeft = b - 1
	mJ = Fn9457(m, bM, aK, c2)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	mK = m.G1
	if mK == e7 {
		e9 = bM
		fa = c2
		fb = e7
		goto C
	}
	e8 = mJ
	goto ec
ed:
	fc = e8
	goto B
ba:
	fe = 0
	ff = fe
	fg = fe
	goto bb
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if c4&8192 == 0 {
		goto ee
	}
	m0 = base.B2i32(uint32(int32(uint32(c4)>>15)&127) <= uint32(s))
	if uint32(int32(uint32(c4)>>15)&127) <= uint32(s) {
		au = C
		a8 = X
		a9 = m0
		goto p
	}
	fj = X + 12
ef:
	fk = *(*int32)(unsafe.Add(a, uint32(fj+w)))
	R = fk
	c5 = base.B2i32(fk == 0)
	goto be
ee:
	fi = *(*int32)(unsafe.Add(a, uint32(X+12)))
	mY = base.B2i32(fi <= s)
	if fi <= s {
		au = C
		a8 = X
		a9 = mY
		goto p
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(X+20)))
	fj = mZ
	goto ef
bf:
	if c5 != 0 {
		goto D
	}
	if R&3 != 0 {
		goto D
	}
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	m2 = base.B2i32(fl&31 == 5)
	if fl&31 == 5 {
		bQ = R
		df = m2
		goto bt
	}
D:
	m3 = *(*int32)(unsafe.Add(a, _consts[95]))
	aL = m3
	goto bg
bh:
	fm = m4
	goto bi
bj:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(c == 15) != 0 {
		goto eg
	}
	c6 = aL
eh:
	m8 = m.G1
	if m8 == 0 {
		goto ei
	}
ej:
	aM = c6
	goto bk
eg:
	m.StepsLeft = b - 1
	m6 = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		d = C
		e = R
		f = s
		g = aL
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 15
		goto a
	}
	c6 = m6
	goto eh
ei:
	*(*int32)(unsafe.Add(a, _consts[95])) = c6
	goto ej
bl:
	c7 = 0
	na = m.G1
	if na == 2 {
		goto ek
	}
	bN = R
	c8 = aM
	c9 = c7
	da = c7
	db = R
el:
	nk = m.G1
	nl = m.G1
	if nl == 2 {
		goto em
	}
	fn = c7
en:
	if base.B2i32(nk == 0)|base.B2i32(fn == 0) != 0 {
		goto eo
	}
	fp = bN
ep:
	nu = m.G1
	if nu == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nE = m.G1
	if nE == 1 {
		d = C
		e = R
		f = s
		g = aM
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 16
		goto a
	}
	dc = fq
	goto bm
ek:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 20
	ne = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(aN)))
	ng = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	bN = nf
	c8 = ng
	c9 = nh
	da = ni
	db = nj
	goto el
er:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = fo
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = db
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 20
	fq = 0
	goto E
em:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 4
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	fn = nr
	goto en
eo:
	fo = 0
	m.StepsLeft = b - 1
	ns = Fn10787(m, bN, c8, c9, da, db, fo)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto er
	}
	fp = ns
	goto ep
eq:
	fq = fp
	goto E
bn:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dc
	bO = q + 12
	goto bo
bp:
	dd = 0
	nH = m.G1
	if nH == 2 {
		goto es
	}
	bP = bO
	fs = dd
et:
	nO = m.G1
	if nO == 2 {
		goto eu
	}
	ft = dd
ev:
	nV = m.G1
	if nV == 0 {
		goto ew
	}
	ac = fs
	fv = dd
ex:
	nW = m.G1
	if nW == 0 {
		goto ey
	}
ez:
	nY = m.G1
	fw = 0
	if base.B2i32(nY == fw)|base.B2i32(ft == fw) != 0 {
		goto eA
	}
	de = ac
eB:
	n1 = m.G1
	if n1 == 0 {
		goto eC
	}
eD:
	fx = de
eE:
	n2 = m.G1
	if n2 == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oc = m.G1
	if oc == 1 {
		d = C
		e = bO
		f = s
		g = aM
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 17
		goto a
	}
	fA = fz
	goto bq
es:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 8
	nL = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(nL)))
	nM = *(*int32)(unsafe.Add(a, uint32(fr)))
	nN = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	bP = nM
	fs = nN
	goto et
eG:
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = 0
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 4
	n8 = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bP
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = ac
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 8
	fz = 0
	goto F
eu:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	ft = nU
	goto ev
ew:
	fu = *(*int32)(unsafe.Add(a, uint32(bP)))
	ac = fu
	fv = base.B2i32(fu == 0)
	goto ex
ey:
	if fv != 0 {
		goto G
	}
	if ac&3 != 0 {
		goto G
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if nX&31 == 5 {
		fx = ac
		goto eE
	}
G:
	goto ez
eA:
	m.StepsLeft = b - 1
	nZ = Fn7561(m, ac, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		goto eG
	}
	de = nZ
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(bP))) = de
	goto eD
eF:
	fz = fx
	goto F
br:
	oe = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fB = oe
	goto bs
bu:
	bR = 0
	og = m.G1
	if og == 2 {
		goto eH
	}
	x = bQ
	fC = bR
	fD = bR
	aP = bR
eI:
	op = m.G1
	if op == 2 {
		goto eJ
	}
	al = bR
eK:
	ow = m.G1
	if ow == 0 {
		goto eL
	}
	bT = fC
	dg = fD
eM:
	oy = m.G1
	if bT != 0 {
		goto eN
	}
	fG = 1
eO:
	dh = 0
	oz = m.G1
	if base.B2i32(oz == dh)|base.B2i32(al == dh) != 0 {
		goto eP
	}
	fH = dh
eQ:
	if fH != 0 {
		goto eR
	}
	K = dg
eS:
	oC = m.G1
	if oC != 0 {
		goto eT
	}
	bU = base.B2i32(K&-3 == 0)
eU:
	oD = m.G1
	if oD == 0 {
		goto eV
	}
	aQ = bU
	di = aP
eW:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(al == 1) != 0 {
		goto eX
	}
	aR = di
eY:
	oH = m.G1
	if oH == 0 {
		goto eZ
	}
	bW = aQ
	bX = K
e0:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(al == 2) != 0 {
		goto e1
	}
	fL = x
e2:
	ad = fL
	am = bW
	an = bX
	ao = aR
i:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(al == 3) != 0 {
		goto e3
	}
	bY = ad
e4:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(al == 4) != 0 {
		goto e5
	}
	fM = bY
e6:
	oT = m.G1
	if oT == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	o3 = m.G1
	if o3 == 1 {
		d = C
		e = bQ
		f = s
		g = df
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 18
		goto a
	}
	ap = fN
	goto bv
eH:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 16
	ok = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(bS)))
	om = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	on = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	oo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	x = ol
	fC = oo
	fD = on
	aP = om
	goto eI
d:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = aW
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aS
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aV
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 16
	fN = 0
	goto H
eJ:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	al = ov
	goto eK
eL:
	ox = *(*int32)(unsafe.Add(a, uint32(x)))
	fE = 127
	fF = int32(uint32(ox)>>22) & fE
	bT = base.B2i32(fF != fE)
	dg = fF
	goto eM
eN:
	fG = oy
	goto eO
eP:
	fH = fG
	goto eQ
eR:
	m.StepsLeft = b - 1
	oA = Fn4504(m, x)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		aS = x
		aT = bT
		aU = dg
		aV = aP
		aW = 0
		goto d
	}
	K = oA
	goto eS
eT:
	bU = bT
	goto eU
eV:
	if bU != 0 {
		ad = x
		am = bU
		an = K
		ao = aP
		goto i
	}
	m.StepsLeft = b - 1
	bV = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if bV == K {
		ad = x
		am = bV
		an = K
		ao = aP
		goto i
	}
	m.StepsLeft = b - 1
	fI = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	fJ = base.B2i32(fI == 0)
	if fI == 0 {
		ad = x
		am = bV
		an = K
		ao = fJ
		goto i
	}
	aQ = bV
	di = fJ
	goto eW
eX:
	m.StepsLeft = b - 1
	oF = Fn9433(m, x)
	a = m.M
	b = m.StepsLeft
	fK = 1
	oG = m.G1
	if oG == fK {
		aS = x
		aT = aQ
		aU = K
		aV = di
		aW = fK
		goto d
	}
	aR = oF
	goto eY
eZ:
	if aR != 0 {
		ad = x
		am = aQ
		an = K
		ao = aR
		goto i
	}
	m.StepsLeft = b - 1
	oI = Fn4511(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oJ = Fn4511(m, aQ)
	a = m.M
	b = m.StepsLeft
	bW = oJ
	bX = oI
	goto e0
e1:
	m.StepsLeft = b - 1
	oL = Fn9458(m, x, bX, bW)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		aS = x
		aT = bW
		aU = bX
		aV = aR
		aW = 2
		goto d
	}
	fL = oL
	goto e2
e3:
	m.StepsLeft = b - 1
	oO = Fn5338(m, ad)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		aS = ad
		aT = am
		aU = an
		aV = ao
		aW = 3
		goto d
	}
	bY = oO
	goto e4
e5:
	m.StepsLeft = b - 1
	oR = Fn9465(m, bY)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		aS = bY
		aT = am
		aU = an
		aV = ao
		aW = 4
		goto d
	}
	fM = oR
	goto e6
e7:
	fN = fM
	goto H
bw:
	o5 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	b0 = base.B2i32(o5 == 0)
	goto bx
by:
	if b0 != 0 {
		b9 = C
		du = b0
		ca = ap
		goto o
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(q)))
	L = o7
	goto bz
bA:
	fO = 0
	o9 = m.G1
	if o9 == 2 {
		goto e8
	}
	aY = o
	N = ap
	ae = L
	dj = t
	fP = fO
e9:
	pj = m.G1
	if pj == 2 {
		goto fa
	}
	aq = fO
fb:
	pq = m.G1
	if pq == 0 {
		goto fc
	}
	b1 = fP
fd:
	pt = m.G1
	if pt|dj == 0 {
		goto fe
	}
	dk = dj
ff:
	pu = m.G1
	fU = 0
	if base.B2i32(pu == fU)|base.B2i32(aq == fU) != 0 {
		goto fg
	}
	fV = aY
fh:
	px = m.G1
	if px == 0 {
		goto l
	}
	ar = fV
	fW = dk
fi:
	py = m.G1
	if py == 0 {
		goto fj
	}
	as = fW
fk:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(aq == 1) != 0 {
		goto fl
	}
fm:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(aq == 2) != 0 {
		goto fn
	}
	b2 = N
fo:
	pF = m.G1
	pG = m.G1
	if pG != 0 {
		goto fp
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(as+b1-1))))
	fY = base.B2i32(pH == 47)
fq:
	if fY != 0 {
		goto fr
	}
	fZ = 1
fs:
	if fZ != 0 {
		goto ft
	}
fu:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(aq == 4) != 0 {
		goto fv
	}
l:
	pX = m.G1
	if pX == 1 {
		d = C
		e = L
		f = s
		g = ap
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 19
		goto a
	}
	goto bB
e8:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 20
	pd = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(pd)))
	pe = *(*int32)(unsafe.Add(a, uint32(aX)))
	pf = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ph = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	pi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = pe
	N = pi
	ae = pf
	dj = pg
	fP = ph
	goto e9
e:
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = a2
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 4
	pT = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = b1
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW + 20
	goto l
fa:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	aq = pp
	goto fb
fc:
	fQ = N + 16
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if pr&32 != 0 {
		goto fw
	}
	fR = fQ
fx:
	b1 = fR
	goto fd
fw:
	ps = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = ps
	goto fx
fe:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fT = base.B2i32(fS != 126)
	if fS != 126 {
		ar = aY
		fW = fT
		goto fi
	}
	dk = fT
	goto ff
fg:
	dl = 0
	m.StepsLeft = b - 1
	pv = Fn5358(m, aY, N, dl, dl, ae)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		aZ = aY
		a0 = N
		a1 = dk
		a2 = dl
		goto e
	}
	fV = pv
	goto fh
fj:
	pz = *(*int32)(unsafe.Add(a, uint32(N+12)))
	as = pz
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn9453(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	fX = 1
	pB = m.G1
	if pB == fX {
		aZ = ar
		a0 = N
		a1 = as
		a2 = fX
		goto e
	}
	goto fm
fn:
	m.StepsLeft = b - 1
	pD = Fn9547(m, ae, N)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		aZ = ar
		a0 = N
		a1 = as
		a2 = 2
		goto e
	}
	b2 = pD
	goto fo
fp:
	fY = b2
	goto fq
fr:
	fZ = pF
	goto fs
ft:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(aq == 3) != 0 {
		goto fy
	}
fz:
	goto fu
fy:
	f0 = 1
	m.StepsLeft = b - 1
	pJ = Fn9457(m, ae, 25342699, f0)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == f0 {
		aZ = ar
		a0 = b2
		a1 = as
		a2 = 3
		goto e
	}
	goto fz
fv:
	m.StepsLeft = b - 1
	pM = Fn9547(m, ae, ar)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		aZ = ar
		a0 = b2
		a1 = as
		a2 = 4
		goto e
	}
	goto l
bC:
	f1 = L + 16
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if pZ&32 != 0 {
		goto fA
	}
	f2 = f1
fB:
	b3 = f2
	goto bD
fA:
	p0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = p0
	goto fB
bE:
	m.StepsLeft = b - 1
	p2 = Fn5376(m, b3)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		d = C
		e = L
		f = s
		g = b3
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 20
		goto a
	}
	b4 = p2
	goto bF
bG:
	f3 = base.B2i32(b4 == 0)
	if b4 == 0 {
		b9 = C
		du = L
		ca = f3
		goto o
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(H)))
	b5 = p5
	dm = f3
	goto bH
bI:
	f4 = 0
	p7 = m.G1
	if p7 == 2 {
		goto fC
	}
	D = L
	af = b5
	do = f4
fD:
	qf = m.G1
	if qf == 2 {
		goto fE
	}
	at = f4
fF:
	qm = m.G1
	f5 = 0
	if base.B2i32(qm == f5)|base.B2i32(at == f5) != 0 {
		goto fG
	}
	dp = do
fH:
	qp = m.G1
	if qp|dp&-3 == 0 {
		goto fI
	}
	b6 = dp
fJ:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(at == 1) != 0 {
		goto fK
	}
	f7 = b6
fL:
	qu = m.G1
	if qu == 0 {
		goto fM
	}
	b7 = f7
fN:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(at == 2) != 0 {
		goto fO
	}
	f8 = b7
fP:
	qz = m.G1
	if qz == 0 {
		goto fQ
	}
	a4 = af
	b8 = f8
fR:
	qA = m.G1
	if qA == 0 {
		goto fS
	}
fT:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(at == 3) != 0 {
		goto fU
	}
m:
	qD = m.G1
	if qD != 0 {
		goto fV
	}
	dr = base.B2i32(D == 0)
fW:
	qE = m.G1
	if qE == 0 {
		goto fX
	}
fY:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(at == 4) != 0 {
		goto fZ
	}
j:
	qI = m.G1
	if qI == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qS = m.G1
	if qS == 1 {
		d = b5
		e = L
		f = s
		g = dm
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 21
		goto a
	}
	dt = f9
	goto bJ
fC:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 12
	qb = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = *(*int32)(unsafe.Add(a, uint32(dn)))
	qd = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	D = qc
	af = qe
	do = qd
	goto fD
f:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = a7
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = D
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = a6
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 12
	f9 = 0
	goto I
fE:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 4
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	at = ql
	goto fF
fG:
	m.StepsLeft = b - 1
	qn = Fn4504(m, af)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		a5 = af
		a6 = do
		a7 = 0
		goto f
	}
	dp = qn
	goto fH
fI:
	m.StepsLeft = b - 1
	qq = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	b6 = qq
	goto fJ
fK:
	m.StepsLeft = b - 1
	qs = Fn4536(m, D, b6)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	qt = m.G1
	if qt == f6 {
		a5 = af
		a6 = b6
		a7 = f6
		goto f
	}
	f7 = qs
	goto fL
fM:
	qv = *(*int32)(unsafe.Add(a, uint32(D+12)))
	b7 = qv
	goto fN
fO:
	m.StepsLeft = b - 1
	qx = Fn9415(m, D, b7)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		a5 = af
		a6 = b7
		a7 = 2
		goto f
	}
	f8 = qx
	goto fP
fQ:
	m.StepsLeft = b - 1
	dq = Fn7518(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D+4))) = dq
	a4 = dq
	b8 = base.B2i32(dq == 0)
	goto fR
fS:
	if b8 != 0 {
		goto m
	}
	if a4&3 != 0 {
		goto m
	}
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn5546(m, D, a4)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		a5 = a4
		a6 = b8
		a7 = 3
		goto f
	}
	goto m
fV:
	dr = a4
	goto fW
fX:
	if dr != 0 {
		goto j
	}
	if D&3 != 0 {
		goto j
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if qF&8 != 0 {
		goto j
	}
	goto fY
fZ:
	m.StepsLeft = b - 1
	Fn10498(m, D)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		a5 = dr
		a6 = b8
		a7 = 4
		goto f
	}
	goto j
f0:
	f9 = D
	goto I
bK:
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	ag = v + 1
	goto b
bL:
	qV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = b9
	X = qV
	s = s + 1
	fh = ca
	w = w + 4
	goto bc
bM:
	m.StepsLeft = b - 1
	Fn9453(m, o, r)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		d = au
		e = a8
		f = s
		g = a9
		h = o
		i = w
		j = v
		k = t
		l = r
		n = 22
		goto a
	}
	goto bN
bO:
	dv = v + 1
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2+au)))
	if dw != 0 {
		cU = au
		cV = a8
		bK = dw
		cW = a9
		cX = w
		v = dv
		goto a7
	}
	ga = dw
	gb = dv
	goto bP
bQ:
	q0 = *(*int32)(unsafe.Add(a, uint32(q)))
	gc = q0
	goto bR
bT:
	dy = gg
	goto bU
bV:
	m.StepsLeft = b - 1
	q3 = Fn9415(m, dx, 0)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		d = gd
		e = ge
		f = gf
		g = dy
		h = o
		i = dx
		j = gh
		k = t
		l = r
		n = 23
		goto a
	}
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q + 4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q
	goto bY
bZ:
	m.G0 = q + 16
	m.StepsLeft = b
	return ag
}
func Fn5764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, cT, cU, cV, cW, cX, s, cY, cZ, c0, c1, c2, c3, bh, t, n int32
	var V, bi, p, c4, c5, c6, c7, c8, c9, da, e, db, dc, bj, W, u int32
	var dd, bk, aK, de, bl, bm, df, dg, dh, di, dj, dk, dl, bn, dm, dn int32
	var do, dp, dq, dr, ds, bo, dt, du, X, dv, bp, dw, dx, aL, dy, dz int32
	var dA, dB, dC, dD, bq, dE, dF, dG, dH, dI, br, dJ, c, dK, Y, dL int32
	var bs, dM, dN, Z, dO, bt, dP, dQ, bu, dR, aa, dS, dT, bv, dU, bw int32
	var dV, dW, ab, dX, dY, dZ, bx, d0, d1, ac, d2, d3, d4, D, d5, aM int32
	var by, ad, d6, aN, bz, d7, ae, aO, d8, af, aP, d9, ea, bA, eb, ec int32
	var ed, ee, bB, ef, bC, eg, bD, bE, d, v, l, eh, ei, q, ej, bF int32
	var ek, el, E, em, en, bG, bH, eo, bI, ep, eq, er, es, et, eu, ev int32
	var bJ, ew, ex, ey, ez, eA, eB, eC, bK, eD, eE, ag, eF, bL, eG, eH int32
	var aQ, eI, eJ, eK, eL, eM, eN, bM, eO, eP, eQ, eR, eS, bN, eT, ah int32
	var eU, bO, eV, eW, F, eX, eY, eZ, aR, e0, e1, e2, G, e3, e4, w int32
	var bP, e5, bQ, e6, e7, e8, e9, fa, fb, fc, bR, fd, fe, ff, fg, fh int32
	var fi, fj, bS, fk, fl, ai, fm, bT, fn, fo, aS, fp, fq, fr, fs, ft int32
	var fu, bU, fv, fw, fx, fy, fz, bV, fA, aj, fB, fC, fD, bW, H, bX int32
	var fE, ak, fF, fG, fH, aT, fI, fJ, fK, I, fL, fM, x, bY, fN, bZ int32
	var fO, fP, fQ, fR, fS, fT, fU, b0, fV, fW, fX, fY, fZ, f0, f1, b1 int32
	var f2, f3, al, f4, b2, f5, f6, aU, f7, f8, f9, ga, gb, gc, b3, gd int32
	var ge, gf, gg, gh, b4, gi, am, gj, gk, gl, b5, J, b6, gm, an, gn int32
	var gp, gq, aV, gr, gs, gt, K, gu, gv, y, b7, gw, b8, gx, gy, gz int32
	var gA, gB, gC, gD, b9, gE, gF, gG, gH, gI, gJ, gK, ca, gL, gM, ao int32
	var gN, cb, gO, gP, aW, gQ, gR, gS, gT, gU, gV, cc, gW, gX, gY, gZ int32
	var g0, cd, g1, ap, g2, g3, g4, ce, L, cf, g5, aq, g6, g7, g8, aX int32
	var g9, ha, hb, N, hc, hd, z, cg, he, ch, hf, hg, hh, hi, hj, hk int32
	var hl, ci, hm, hn, ho, hp, hq, hr, hs, cj, ht, hu, ar, hv, ck, hw int32
	var hx, aY, hy, hz, hA, hB, hC, hD, cl, hE, hF, hG, hH, hI, cm, hJ int32
	var as, hK, hL, hM, cn, O, co, hN, P, hO, hP, hQ, cp, hR, o, cq int32
	var Q, hS, R, hT, at, hU, au, r, hV, hW, aZ, S, hX, hY, hZ, a0 int32
	var h0, av, aw, h1, cr, h2, h3, h4, h5, h6, cs, h7, h8, a1, ax, h9 int32
	var ia, ib, ic, id, ie, ig, ct, ih, ii, cu, ij, cv, ik, il, im, in int32
	var io, ip, iq, ir, cw, is, it, iu, iv, iw, a2, a3, a4, ix, cx, iy int32
	var iz, iA, iB, iC, cy, iD, iE, a5, ay, iF, iG, iH, iI, iJ, iK, iL int32
	var cz, iM, iN, cA, iO, cB, iP, iQ, iR, iS, iT, iU, iV, iW, cC, iX int32
	var iY, iZ, i0, i1, A, a6, T, i2, az, i3, i4, i5, cD, B, aA, aB int32
	var i6, aC, aD, aE, i7, cE, i8, i9, ja, jb, jc, cF, jd, je, a7, aF int32
	var jf, jg, jh, ji, jj, jk, jl, cG, jm, jn, cH, jo, cI, jp, jq, jr int32
	var js, jt, ju, jv, jw, cJ, jx, jy, jz, jA, jB, cK, a8, a9, jC, jD int32
	var aG, jE, jF, jG, cL, cM, cN, jH, jI, U, jJ, ba, jK, jL, cO, aH int32
	var jM, bb, cP, jN, jO, bc, cQ, jP, jQ, bd, cR, jR, jS, cS, aI, jT int32
	var be, bf, bg, jU, jV, jW, f, g, h, i, j, k, jX, jY, jZ, j0 int32
	var j1, j2, C, j3, j4, j5 int32
	_ = eV
	aJ = 0
	cT = m.G1
	if cT == 2 {
		goto t
	}
	bh = l0
	t = l1
	n = l2
	V = l3
	bi = aJ
	p = aJ
u:
	c4 = m.G1
	if c4 == 2 {
		goto v
	}
	e = aJ
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	W = bh
	u = bi
y:
	dd = m.G1
	if W != 0 {
		goto z
	}
	bk = 1
A:
	aK = 0
	de = m.G1
	if base.B2i32(de == aK)|base.B2i32(e == aK) != 0 {
		goto B
	}
	bl = aK
C:
	if bl != 0 {
		goto D
	}
	c = V
E:
	dK = m.G1
	if dK != 0 {
		goto F
	}
	Y = base.B2i32(n != 2)
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	Z = Y
I:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
K:
	dQ = m.G1
	if dQ == 0 {
		goto L
	}
	bu = Z
M:
	dR = m.G1
	if dR != 0 {
		goto N
	}
	aa = base.B2i32(n&1 == 0)
O:
	dS = m.G1
	if dS == 0 {
		goto P
	}
	ab = aa
Q:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
S:
	dZ = m.G1
	if dZ == 0 {
		goto T
	}
	bx = ab
U:
	d0 = m.G1
	if d0 == 0 {
		goto V
	}
	ac = bx
W:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	D = ac
b:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	d = D
	v = t
	l = p
ab:
	eh = m.G1
	if eh == 0 {
		goto ac
	}
	q = v
ad:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 4) != 0 {
		goto ae
	}
	E = n
af:
	em = m.G1
	en = m.G1
	if en != 0 {
		goto ag
	}
	bG = base.B2i32(E != 2)
ah:
	if bG != 0 {
		goto ai
	}
	bH = 1
aj:
	if bH != 0 {
		goto ak
	}
	F = E
al:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	aR = q
an:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	G = F
ap:
	e3 = m.G1
	e4 = m.G1
	if e4 != 0 {
		goto aq
	}
	w = base.B2i32(G != 2)
ar:
	if w != 0 {
		goto as
	}
	bP = 1
at:
	if bP != 0 {
		goto au
	}
	H = G
	bX = w
av:
	fE = m.G1
	if fE != 0 {
		goto aw
	}
	ak = d + 112
ax:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 11) != 0 {
		goto ay
	}
	aT = ak
az:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
	I = H
aB:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto aC
	}
	x = base.B2i32(I != 2)
aD:
	if x != 0 {
		goto aE
	}
	bY = 1
aF:
	if bY != 0 {
		goto aG
	}
	J = I
	b6 = x
aH:
	gm = m.G1
	if gm != 0 {
		goto aI
	}
	an = d + 200
aJ:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 15) != 0 {
		goto aK
	}
	aV = an
aL:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 16) != 0 {
		goto aM
	}
	K = J
aN:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto aO
	}
	y = base.B2i32(K != 2)
aP:
	if y != 0 {
		goto aQ
	}
	b7 = 1
aR:
	if b7 != 0 {
		goto aS
	}
	L = K
	cf = y
aT:
	g5 = m.G1
	if g5 != 0 {
		goto aU
	}
	aq = d + 288
aV:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 19) != 0 {
		goto aW
	}
	aX = aq
aX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 20) != 0 {
		goto aY
	}
	N = L
aZ:
	hc = m.G1
	hd = m.G1
	if hd != 0 {
		goto a0
	}
	z = base.B2i32(N != 2)
a1:
	if z != 0 {
		goto a2
	}
	cg = 1
a3:
	if cg != 0 {
		goto a4
	}
	O = N
	co = z
a5:
	hN = m.G1
	if hN != 0 {
		goto a6
	}
	P = d + 376
a7:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 23) != 0 {
		goto a8
	}
	cp = d
a9:
	hR = m.G1
	if hR == 0 {
		goto ba
	}
	o = cp
	cq = P
	Q = O
bb:
	hS = m.G1
	if hS != 0 {
		goto bc
	}
	R = base.B2i32(Q&1 == 0)
bd:
	hT = m.G1
	if hT == 0 {
		goto be
	}
	au = R
	r = Q
bf:
	hV = m.G1
	if hV == 0 {
		goto bg
	}
	S = au
bh:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 24) != 0 {
		goto bi
	}
	a0 = o
bj:
	h0 = m.G1
	if h0 == 0 {
		B = a0
		aA = S
		aB = r
		goto d
	}
	av = a0
	aw = S
e:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 25) != 0 {
		goto bk
	}
bl:
	iw = m.G1
	if iw == 0 {
		goto bm
	}
	a2 = av
	a3 = aw
	a4 = r
bn:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 26) != 0 {
		goto bo
	}
bp:
	i1 = m.G1
	if i1 == 0 {
		goto bq
	}
	A = a2
	a6 = a3
	T = a4
f:
	i2 = m.G1
	if i2 == 0 {
		goto br
	}
	az = a6
bs:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(e == 27) != 0 {
		goto bt
	}
	cD = A
bu:
	B = cD
	aA = az
	aB = T
d:
	i6 = m.G1
	if i6 == 0 {
		goto bv
	}
	aC = B
	aD = aA
	aE = aB
g:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(e == 28) != 0 {
		goto bw
	}
bx:
	jB = m.G1
	if jB == 0 {
		goto by
	}
	cK = aC
	a8 = aD
	a9 = aE
bz:
	jC = m.G1
	if jC == 0 {
		goto bA
	}
	aG = cK
bB:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 29) != 0 {
		goto bC
	}
bD:
	jG = m.G1
	if jG == 0 {
		goto bE
	}
	cL = aG
	cM = a8
	cN = a9
bF:
	jH = m.G1
	if jH == 0 {
		goto bG
	}
	bg = cL
bH:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 30) != 0 {
		goto bI
	}
bJ:
	jW = m.G1
	if jW == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bh = cY
	t = c3
	n = cZ
	V = c0
	bi = c1
	p = c2
	goto u
a:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = k
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 24
	m.StepsLeft = b
	return 0
v:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	e = da
	goto w
x:
	dc = m.G0
	bj = dc - 16
	m.G0 = bj
	W = base.B2i32(V != 2)
	u = bj
	goto y
z:
	bk = dd
	goto A
B:
	bl = bk
	goto C
D:
	bm = 0
	df = m.G1
	if df == 2 {
		goto bL
	}
	bn = bm
bM:
	dm = m.G1
	if dm == 2 {
		goto bN
	}
	bo = bm
bO:
	dt = m.G1
	if dt == 0 {
		goto bP
	}
	X = bn
bQ:
	dv = m.G1
	bp = 0
	if base.B2i32(dv == bp)|base.B2i32(bo == bp) != 0 {
		goto bR
	}
	aL = X
bS:
	dy = m.G1
	if dy == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dJ = m.G1
	if dJ == 1 {
		f = W
		g = t
		h = n
		i = V
		j = p
		k = 0
		goto a
	}
	c = br
	goto E
bL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bn = dl
	goto bM
bU:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + bq
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = X
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bq
	br = 0
	goto h
bN:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bo = ds
	goto bO
bP:
	du = *(*int32)(unsafe.Add(a, _consts[2]))
	X = du
	goto bQ
bR:
	m.StepsLeft = b - 1
	dw = Fn5542(m, X, 8, 40)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto bU
	}
	aL = dw
	goto bS
bT:
	*(*int64)(unsafe.Add(a, uint32(aL+12))) = 2
	br = aL
	goto h
F:
	Y = W
	goto G
H:
	if Y != 0 {
		bu = Y
		goto M
	}
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = base.B2i32(bs&31 == 8)
	if bs&31 == 8 {
		D = dM
		goto b
	}
i:
	dN = *(*int32)(unsafe.Add(a, _consts[96]))
	Z = dN
	goto I
J:
	m.StepsLeft = b - 1
	Fn4979(m, Z, 25235089, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dP = m.G1
	if dP == bt {
		f = Z
		g = t
		h = n
		i = c
		j = p
		k = bt
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aa = bu
	goto O
P:
	if aa != 0 {
		bx = aa
		goto U
	}
	dT = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		D = dT
		goto b
	}
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	dU = base.B2i32(bv&31 == 20)
	if bv&31 == 20 {
		D = dU
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = base.B2i32(bw&31 == 8)
	if bw&31 == 8 {
		D = dV
		goto b
	}
j:
	dW = *(*int32)(unsafe.Add(a, _consts[96]))
	ab = dW
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 25234991, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = ab
		g = t
		h = n
		i = c
		j = p
		k = 2
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	d1 = *(*int32)(unsafe.Add(a, _consts[96]))
	ac = d1
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, ac, 25218541, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		f = ac
		g = t
		h = n
		i = c
		j = p
		k = 3
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aM = 0
	by = *(*int32)(unsafe.Add(a, _consts[97]))
	if by == aM {
		goto bV
	}
	ae = by
	aO = p
bW:
	if ae != 0 {
		goto bX
	}
bY:
	af = ae
	aP = aO
k:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if d9 == 1 {
		goto bZ
	}
b0:
	if af == 0 {
		goto b1
	}
	bB = af + 328
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = ef
b3:
	bD = aP
	bE = bC
b4:
	d = bE
	v = base.B2i32(n != 2)
	l = bD
	goto ab
b5:
	eg = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	bD = aO
	bE = eg
	goto b4
bV:
	ad = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ad
	d6 = base.B2i32(ad == 0)
	if ad == 0 {
		af = aM
		aP = d6
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bz = base.B2i32(aN == 0)
	if aN == 0 {
		af = aM
		aP = bz
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	ae = d7
	aO = bz
	goto bW
bX:
	d8 = *(*int32)(unsafe.Add(a, _consts[99]))
	if d8 == 0 {
		goto b5
	}
	goto bY
bZ:
	ea = *(*int32)(unsafe.Add(a, _consts[94]))
	bA = ea + 616
	eb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if eb != 0 {
		bB = bA
		goto b2
	}
	goto b0
b1:
	ec = *(*int32)(unsafe.Add(a, _consts[94]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+32)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+328)))
	bC = ee
	goto b3
ac:
	if v != 0 {
		o = d
		cq = v
		Q = n
		goto bb
	}
	if c&3 != 0 {
		aC = d
		aD = v
		aE = n
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if ei&31 != 8 {
		aC = d
		aD = v
		aE = n
		goto g
	}
	q = d + 24
	goto ad
ae:
	bF = 1
	m.StepsLeft = b - 1
	ek = Fn5914(m, c, bF)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bF {
		f = d
		g = q
		h = n
		i = c
		j = l
		k = 4
		goto a
	}
	E = ek
	goto af
ag:
	bG = l
	goto ah
ai:
	bH = em
	goto aj
ak:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto b6
	}
	ah = E
b7:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 6) != 0 {
		goto b8
	}
b9:
	F = ah
	goto al
b6:
	bI = 0
	ep = m.G1
	if ep == 2 {
		goto ca
	}
	bJ = bI
cb:
	ew = m.G1
	if ew == 2 {
		goto cc
	}
	bK = bI
cd:
	eD = m.G1
	if eD == 0 {
		goto ce
	}
	ag = bJ
cf:
	eF = m.G1
	bL = 0
	if base.B2i32(eF == bL)|base.B2i32(bK == bL) != 0 {
		goto cg
	}
	aQ = ag
ch:
	eI = m.G1
	if eI == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eT = m.G1
	if eT == 1 {
		f = d
		g = q
		h = E
		i = c
		j = l
		k = 5
		goto a
	}
	ah = bN
	goto b7
ca:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bJ = ev
	goto cb
cj:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bM = 4
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bM
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ag
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + bM
	bN = 0
	goto l
cc:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bK = eC
	goto cd
ce:
	eE = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = eE
	goto cf
cg:
	m.StepsLeft = b - 1
	eG = Fn5542(m, ag, 8, 40)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto cj
	}
	aQ = eG
	goto ch
ci:
	*(*int64)(unsafe.Add(a, uint32(aQ+12))) = 2
	bN = aQ
	goto l
b8:
	bO = 1
	m.StepsLeft = b - 1
	eV = Fn5930(m, c, bO, ah)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == bO {
		f = d
		g = q
		h = ah
		i = c
		j = l
		k = 6
		goto a
	}
	goto b9
am:
	m.StepsLeft = b - 1
	eY = Fn5765(m, d, q, F, 2)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		f = d
		g = q
		h = F
		i = c
		j = l
		k = 7
		goto a
	}
	aR = eY
	goto an
ao:
	m.StepsLeft = b - 1
	e1 = Fn5914(m, c, 3)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		f = d
		g = aR
		h = F
		i = c
		j = l
		k = 8
		goto a
	}
	G = e1
	goto ap
aq:
	w = aR
	goto ar
as:
	bP = e3
	goto at
au:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 9) != 0 {
		goto ck
	}
	aj = G
cl:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 10) != 0 {
		goto cm
	}
	bW = w
cn:
	H = aj
	bX = bW
	goto av
ck:
	bQ = 0
	e6 = m.G1
	if e6 == 2 {
		goto co
	}
	bR = bQ
cp:
	fd = m.G1
	if fd == 2 {
		goto cq
	}
	bS = bQ
cr:
	fk = m.G1
	if fk == 0 {
		goto cs
	}
	ai = bR
ct:
	fm = m.G1
	bT = 0
	if base.B2i32(fm == bT)|base.B2i32(bS == bT) != 0 {
		goto cu
	}
	aS = ai
cv:
	fp = m.G1
	if fp == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fA = m.G1
	if fA == 1 {
		f = d
		g = w
		h = G
		i = c
		j = l
		k = 9
		goto a
	}
	aj = bV
	goto cl
co:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bR = fc
	goto cp
cx:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + bU
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = ai
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + bU
	bV = 0
	goto m
cq:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bS = fj
	goto cr
cs:
	fl = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = fl
	goto ct
cu:
	m.StepsLeft = b - 1
	fn = Fn5542(m, ai, 8, 40)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto cx
	}
	aS = fn
	goto cv
cw:
	*(*int64)(unsafe.Add(a, uint32(aS+12))) = 2
	bV = aS
	goto m
cm:
	m.StepsLeft = b - 1
	fC = Fn5930(m, c, 3, aj)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		f = d
		g = w
		h = aj
		i = c
		j = l
		k = 10
		goto a
	}
	bW = fC
	goto cn
aw:
	ak = bX
	goto ax
ay:
	m.StepsLeft = b - 1
	fG = Fn5765(m, d, ak, H, 2)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = d
		g = ak
		h = H
		i = c
		j = l
		k = 11
		goto a
	}
	aT = fG
	goto az
aA:
	m.StepsLeft = b - 1
	fJ = Fn5914(m, c, 5)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = d
		g = aT
		h = H
		i = c
		j = l
		k = 12
		goto a
	}
	I = fJ
	goto aB
aC:
	x = aT
	goto aD
aE:
	bY = fL
	goto aF
aG:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 13) != 0 {
		goto cy
	}
	am = I
cz:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 14) != 0 {
		goto cA
	}
	b5 = x
cB:
	J = am
	b6 = b5
	goto aH
cy:
	bZ = 0
	fO = m.G1
	if fO == 2 {
		goto cC
	}
	b0 = bZ
cD:
	fV = m.G1
	if fV == 2 {
		goto cE
	}
	b1 = bZ
cF:
	f2 = m.G1
	if f2 == 0 {
		goto cG
	}
	al = b0
cH:
	f4 = m.G1
	b2 = 0
	if base.B2i32(f4 == b2)|base.B2i32(b1 == b2) != 0 {
		goto cI
	}
	aU = al
cJ:
	f7 = m.G1
	if f7 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		f = d
		g = x
		h = I
		i = c
		j = l
		k = 13
		goto a
	}
	am = b4
	goto cz
cC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b0 = fU
	goto cD
cL:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + b3
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = al
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + b3
	b4 = 0
	goto n
cE:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	b1 = f1
	goto cF
cG:
	f3 = *(*int32)(unsafe.Add(a, _consts[2]))
	al = f3
	goto cH
cI:
	m.StepsLeft = b - 1
	f5 = Fn5542(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto cL
	}
	aU = f5
	goto cJ
cK:
	*(*int64)(unsafe.Add(a, uint32(aU+12))) = 2
	b4 = aU
	goto n
cA:
	m.StepsLeft = b - 1
	gk = Fn5930(m, c, 5, am)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = d
		g = x
		h = am
		i = c
		j = l
		k = 14
		goto a
	}
	b5 = gk
	goto cB
aI:
	an = b6
	goto aJ
aK:
	m.StepsLeft = b - 1
	gp = Fn5765(m, d, an, J, 2)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		f = d
		g = an
		h = J
		i = c
		j = l
		k = 15
		goto a
	}
	aV = gp
	goto aL
aM:
	m.StepsLeft = b - 1
	gs = Fn5914(m, c, 7)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		f = d
		g = aV
		h = J
		i = c
		j = l
		k = 16
		goto a
	}
	K = gs
	goto aN
aO:
	y = aV
	goto aP
aQ:
	b7 = gu
	goto aR
aS:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 17) != 0 {
		goto cM
	}
	ap = K
cN:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 18) != 0 {
		goto cO
	}
	ce = y
cP:
	L = ap
	cf = ce
	goto aT
cM:
	b8 = 0
	gx = m.G1
	if gx == 2 {
		goto cQ
	}
	b9 = b8
cR:
	gE = m.G1
	if gE == 2 {
		goto cS
	}
	ca = b8
cT:
	gL = m.G1
	if gL == 0 {
		goto cU
	}
	ao = b9
cV:
	gN = m.G1
	cb = 0
	if base.B2i32(gN == cb)|base.B2i32(ca == cb) != 0 {
		goto cW
	}
	aW = ao
cX:
	gQ = m.G1
	if gQ == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = m.G1
	if g1 == 1 {
		f = d
		g = y
		h = K
		i = c
		j = l
		k = 17
		goto a
	}
	ap = cd
	goto cN
cQ:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	b9 = gD
	goto cR
cZ:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cc
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = ao
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cc
	cd = 0
	goto o
cS:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ca = gK
	goto cT
cU:
	gM = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = gM
	goto cV
cW:
	m.StepsLeft = b - 1
	gO = Fn5542(m, ao, 8, 40)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto cZ
	}
	aW = gO
	goto cX
cY:
	*(*int64)(unsafe.Add(a, uint32(aW+12))) = 2
	cd = aW
	goto o
cO:
	m.StepsLeft = b - 1
	g3 = Fn5930(m, c, 7, ap)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		f = d
		g = y
		h = ap
		i = c
		j = l
		k = 18
		goto a
	}
	ce = g3
	goto cP
aU:
	aq = cf
	goto aV
aW:
	m.StepsLeft = b - 1
	g7 = Fn5765(m, d, aq, L, 2)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		f = d
		g = aq
		h = L
		i = c
		j = l
		k = 19
		goto a
	}
	aX = g7
	goto aX
aY:
	m.StepsLeft = b - 1
	ha = Fn5914(m, c, 9)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = d
		g = aX
		h = L
		i = c
		j = l
		k = 20
		goto a
	}
	N = ha
	goto aZ
a0:
	z = aX
	goto a1
a2:
	cg = hc
	goto a3
a4:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 21) != 0 {
		goto c0
	}
	as = N
c1:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 22) != 0 {
		goto c2
	}
	cn = z
c3:
	O = as
	co = cn
	goto a5
c0:
	ch = 0
	hf = m.G1
	if hf == 2 {
		goto c4
	}
	ci = ch
c5:
	hm = m.G1
	if hm == 2 {
		goto c6
	}
	cj = ch
c7:
	ht = m.G1
	if ht == 0 {
		goto c8
	}
	ar = ci
c9:
	hv = m.G1
	ck = 0
	if base.B2i32(hv == ck)|base.B2i32(cj == ck) != 0 {
		goto da
	}
	aY = ar
db:
	hy = m.G1
	if hy == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hJ = m.G1
	if hJ == 1 {
		f = d
		g = z
		h = N
		i = c
		j = l
		k = 21
		goto a
	}
	as = cm
	goto c1
c4:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	ci = hl
	goto c5
dd:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + cl
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = ar
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + cl
	cm = 0
	goto p
c6:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	cj = hs
	goto c7
c8:
	hu = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = hu
	goto c9
da:
	m.StepsLeft = b - 1
	hw = Fn5542(m, ar, 8, 40)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto dd
	}
	aY = hw
	goto db
dc:
	*(*int64)(unsafe.Add(a, uint32(aY+12))) = 2
	cm = aY
	goto p
c2:
	m.StepsLeft = b - 1
	hL = Fn5930(m, c, 9, as)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		f = d
		g = z
		h = as
		i = c
		j = l
		k = 22
		goto a
	}
	cn = hL
	goto c3
a6:
	P = co
	goto a7
a8:
	m.StepsLeft = b - 1
	hP = Fn5765(m, d, P, O, 2)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		f = d
		g = P
		h = O
		i = c
		j = l
		k = 23
		goto a
	}
	cp = hP
	goto a9
ba:
	B = c
	aA = P
	aB = O
	goto d
bc:
	R = cq
	goto bd
be:
	if R != 0 {
		a2 = o
		a3 = R
		a4 = Q
		goto bn
	}
	at = Q >> 1
	if 5 <= uint32(at) {
		cK = o
		a8 = R
		a9 = at
		goto bz
	}
	hU = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		A = o
		a6 = hU
		T = at
		goto f
	}
	au = c & 3
	r = at
	goto bf
bg:
	if au != 0 {
		av = o
		aw = au
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = hW&31 - 8
	switch aZ {
	case 0:
	default:
		av = o
		aw = aZ
		goto e
	case 12:
		A = o
		a6 = aZ
		T = r
		goto f
	}
	S = r*88 + o + 24
	goto bh
bi:
	m.StepsLeft = b - 1
	hY = Fn5765(m, o, S, c, 2)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		f = o
		g = S
		h = r
		i = c
		j = l
		k = 24
		goto a
	}
	a0 = hY
	goto bj
bk:
	cr = 0
	h2 = m.G1
	if h2 == 2 {
		goto de
	}
	a1 = 25234991
	ax = cr
df:
	h9 = m.G1
	if h9 == 2 {
		goto dg
	}
	ct = cr
dh:
	ih = m.G1
	if ih == 0 {
		goto di
	}
dj:
	ij = m.G1
	cv = 0
	if base.B2i32(ij == cv)|base.B2i32(ct == cv) != 0 {
		goto dk
	}
dl:
	il = m.G1
	if il == 0 {
		goto dm
	}
dn:
	iv = m.G1
	if iv == 1 {
		f = av
		g = aw
		h = r
		i = c
		j = l
		k = 25
		goto a
	}
	goto bl
de:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 8
	h6 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	h8 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	a1 = h7
	ax = h8
	goto df
do:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a1
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = ax
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 8
	goto dn
dg:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ct = ig
	goto dh
di:
	ii = m.G0
	cu = ii - 16
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = ax
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5007(m, a1, ax)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto do
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cx = 0
	iy = m.G1
	if iy == 2 {
		goto dp
	}
	a5 = 25218541
	ay = cx
dq:
	iF = m.G1
	if iF == 2 {
		goto dr
	}
	cz = cx
ds:
	iM = m.G1
	if iM == 0 {
		goto dt
	}
du:
	iO = m.G1
	cB = 0
	if base.B2i32(iO == cB)|base.B2i32(cz == cB) != 0 {
		goto dv
	}
dw:
	iQ = m.G1
	if iQ == 0 {
		goto dx
	}
dy:
	i0 = m.G1
	if i0 == 1 {
		f = a2
		g = a3
		h = a4
		i = c
		j = l
		k = 26
		goto a
	}
	goto bp
dp:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 8
	iC = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(cy)))
	iE = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	a5 = iD
	ay = iE
	goto dq
dz:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = a5
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = ay
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 8
	goto dy
dr:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	cz = iL
	goto ds
dt:
	iN = m.G0
	cA = iN - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = ay
	goto du
dv:
	m.StepsLeft = b - 1
	Fn5007(m, a5, ay)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto dz
	}
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	az = T*88 + A + 24
	goto bs
bt:
	m.StepsLeft = b - 1
	i4 = Fn5765(m, A, az, 2, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		f = A
		g = az
		h = T
		i = c
		j = l
		k = 27
		goto a
	}
	cD = i4
	goto bu
bv:
	if B == 10 {
		cL = B
		cM = aA
		cN = aB
		goto bF
	}
	m.G0 = u + 16
	m.StepsLeft = b
	return B
bw:
	cE = 0
	i8 = m.G1
	if i8 == 2 {
		goto dA
	}
	a7 = 25235089
	aF = cE
dB:
	jf = m.G1
	if jf == 2 {
		goto dC
	}
	cG = cE
dD:
	jm = m.G1
	if jm == 0 {
		goto dE
	}
dF:
	jo = m.G1
	cI = 0
	if base.B2i32(jo == cI)|base.B2i32(cG == cI) != 0 {
		goto dG
	}
dH:
	jq = m.G1
	if jq == 0 {
		goto dI
	}
dJ:
	jA = m.G1
	if jA == 1 {
		f = aC
		g = aD
		h = aE
		i = c
		j = l
		k = 28
		goto a
	}
	goto bx
dA:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 8
	jc = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(cF)))
	je = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	a7 = jd
	aF = je
	goto dB
dK:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = 0
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aF
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 8
	goto dJ
dC:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	cG = jl
	goto dD
dE:
	jn = m.G0
	cH = jn - 16
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aF
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn5007(m, a7, aF)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		goto dK
	}
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	jD = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = jD
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4979(m, aG, 25273632, 0)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		f = aG
		g = a8
		h = a9
		i = c
		j = l
		k = 29
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	jI = *(*int32)(unsafe.Add(a, _consts[0]))
	U = 0
	jJ = m.G0
	ba = jJ - 16
	if c == U {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	if jK&31 != 20 {
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = jL
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	bg = jI
	goto bH
c:
	if 44799 < uint32(c) {
		goto dL
	}
	cO = 8
dM:
	aH = int32(uint32(c) >> (uint(cO) % 32))
	if aH == 0 {
		be = U
		goto r
	}
	jM = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(jM) <= uint32(aH) {
		be = U
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	cP = bb + 20
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if jN&1 == 0 {
		goto dN
	}
	bc = cP
dO:
	cQ = int32(uint32(aH) >> 9)
	jP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(jP) <= uint32(cQ) {
		aI = U
		goto s
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(jQ+cQ<<2)))
	if bd == 0 {
		aI = U
		goto s
	}
	cR = bd + 20
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bd+16))))
	if jR&1 == 0 {
		goto dP
	}
	cS = cR
dQ:
	aI = cS + aH&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ba + 12
	if aI == 0 {
		goto dR
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	be = jT
r:
	bf = be
	goto q
dL:
	cO = 12
	goto dM
dN:
	jO = *(*int32)(unsafe.Add(a, uint32(cP)))
	bc = jO
	goto dO
dP:
	jS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = jS
	goto dQ
dR:
	bf = 0
	goto q
bI:
	m.StepsLeft = b - 1
	Fn4979(m, bg, 25386101, u)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		f = bg
		g = cM
		h = cN
		i = c
		j = l
		k = 30
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cj, ck, cl, cm, cn, p, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, e, u, s, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, cB, cC, cD, cE, cF, cG, cH, f, cI, a9, ba, bb, t, v, w int32
	var bc, bd, aA, aB, S, be, x, A, cJ, cK, cL, aC, T, aD, cM, bf int32
	var cN, cO, c, cP, cQ, bg, bh, bi, aE, bj, cR, cS, aF, bk, cT, cU int32
	var bl, U, aG, aH, cV, cW, bm, cX, d, cY, cZ, bn, bo, bp, c0, bq int32
	var br, bs, V, H, I, c1, J, c2, c3, c4, W, c5, aI, aJ, c6, bt int32
	var c7, c8, c9, da, db, X, Y, Z, dc, bu, dd, de, K, df, aK, bv int32
	var dg, dh, aa, y, ab, ac, di, bw, dj, dk, L, dl, bx, dm, dn, ad int32
	var ae, af, do, by, dp, dq, N, dr, bz, aL, aM, ds, bA, bB, bC, bD int32
	var bE, bF, bG, aN, aO, dt, du, dv, ag, ah, dw, bH, dx, dy, B, dz int32
	var bI, aP, bJ, bK, aQ, dA, bL, aR, bM, dB, dC, bN, ai, aS, g, aT int32
	var aj, dD, dE, dF, z, dG, bO, dH, bP, bQ, bR, O, C, ak, dI, bS int32
	var dJ, bT, dK, dL, al, dM, aU, dN, bU, bV, D, E, am, dO, an, aV int32
	var ao, aW, ap, dP, bW, dQ, dR, F, dS, bX, bY, G, aq, P, dT, ar int32
	var dU, dV, dW, as, dX, dY, bZ, b0, aX, at, dZ, d0, d1, d2, au, d3 int32
	var d4, d5, av, aw, d6, b1, d7, d8, Q, d9, b2, b3, b4, b5, b6, ea int32
	var eb, ec, ax, ay, ed, b7, ee, ef, R, eg, b8, b9, ca, cb, aY, cc int32
	var cd, ce, cf, eh, cg, az, ei, h, i, j, k, l, n, o, ej, ek int32
	var el, em, en, eo, q, ep, eq, er int32
	var ch, ci int64
	r = 0
	cj = m.G1
	if cj == 2 {
		goto e
	}
	e = l0
	u = l1
	s = l2
	aZ = r
	a0 = r
	a1 = r
	a2 = r
	a3 = r
	a4 = r
	a5 = r
	a6 = r
	a7 = r
	a8 = r
f:
	cB = m.G1
	if cB == 2 {
		goto g
	}
	f = r
h:
	cI = m.G1
	if cI == 0 {
		goto i
	}
	bb = aZ
	t = a5
	v = a6
	w = a7
	bc = a8
j:
	bd = bb
	aA = a0
	aB = a1
	S = a2
	be = a3
	x = a4
	A = bc
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ == 0 {
		goto l
	}
	T = bd
	aD = be
m:
	cM = m.G1
	bf = 0
	if base.B2i32(cM == bf)|base.B2i32(f == bf) != 0 {
		goto n
	}
	c = aD
o:
	cP = m.G1
	if cP == 0 {
		goto p
	}
	U = T
	aG = aA
	aH = aB
q:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	d = U
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
	V = aG
	H = aH
	I = S
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	J = V
w:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	W = H
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	aI = J
	aJ = W
A:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	c8 = m.G1
	if c8 == 0 {
		goto D
	}
	X = aI
	Y = aJ
	Z = I
E:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	K = X
G:
	df = m.G1
	if df == 0 {
		goto H
	}
	aa = K
	y = Y
	ab = Z
	ac = x
I:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	L = aa
K:
	dl = m.G1
	if dl == 0 {
		goto L
	}
	ad = L
	ae = ab
	af = ac
M:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	N = ad
O:
	dr = m.G1
	if dr == 0 {
		goto P
	}
	bB = N
	bC = y
	bD = ae
	bE = af
Q:
	bF = bB
	bG = bC
	aN = bD
	aO = bE
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	ag = bF
	ah = bG
T:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 7) != 0 {
		goto U
	}
	B = ag
V:
	dz = m.G1
	if dz == 0 {
		goto W
	}
	ai = d
	aS = B
	g = ah
	aT = aN
	aj = aO
X:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 8) != 0 {
		goto Y
	}
	z = ai
Z:
	dG = m.G1
	if dG == 0 {
		goto aa
	}
	O = z
	C = aS
	ak = aT
ab:
	dI = m.G1
	if ak != 0 {
		goto ac
	}
	bS = 1
ad:
	if bS == 0 {
		aU = O
		goto d
	}
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 9) != 0 {
		goto ae
	}
	al = O
af:
	dM = m.G1
	if dM == 0 {
		goto ag
	}
	aU = al
d:
	dN = m.G1
	if dN == 0 {
		goto ah
	}
	D = aU
	E = ak
	am = aj
ai:
	dO = m.G1
	if dO == 0 {
		goto aj
	}
	ao = D
	aW = C
	ap = am
ak:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 10) != 0 {
		goto al
	}
	F = ao
am:
	dS = m.G1
	if dS == 0 {
		goto an
	}
	G = F
	aq = aW
	P = ap
b:
	dT = m.G1
	if dT != 0 {
		goto ao
	}
	ar = 0
ap:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 11) != 0 {
		goto aq
	}
	as = G
ar:
	dX = m.G1
	if dX == 0 {
		goto as
	}
	bZ = as
at:
	b0 = bZ
	aX = ar
	at = P
au:
	dZ = m.G1
	if dZ == 0 {
		goto av
	}
	au = b0
aw:
	d3 = m.G1
	if d3 == 0 {
		goto ax
	}
	av = au
	aw = aX
ay:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 12) != 0 {
		goto az
	}
	Q = av
aA:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	b4 = aw
aC:
	b5 = Q
	b6 = b4
aD:
	ea = m.G1
	if ea == 0 {
		goto aE
	}
	ax = b5
	ay = b6
aF:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 13) != 0 {
		goto aG
	}
	R = ax
aH:
	eg = m.G1
	if eg == 0 {
		goto aI
	}
	cf = ay
aJ:
	eh = m.G1
	if eh != 0 {
		goto aK
	}
	cg = 1
aL:
	az = cg
c:
	ei = m.G1
	if ei == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 52
	cn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+40))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+44))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = co
	u = cA
	s = cp
	aZ = cq
	a0 = cr
	a1 = cs
	a2 = ct
	a3 = cu
	a4 = cv
	a5 = cw
	a6 = cx
	a7 = cy
	a8 = cz
	goto f
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = A
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 52
	m.StepsLeft = b
	return 0
g:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	f = cH
	goto h
i:
	a9 = m.G0
	ba = a9 + -64
	m.G0 = ba
	bb = a9
	t = ba
	v = e + 8
	w = s + 20
	bc = s
	goto j
l:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cK&16 != 0 {
		goto aN
	}
	aC = 0
aO:
	T = aC + 44
	aD = aC
	goto m
aN:
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = cL
	goto aO
n:
	m.StepsLeft = b - 1
	cN = Fn6676(m, T, 36)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = T
		i = aA
		j = aB
		k = S
		l = aD
		n = x
		o = 0
		goto a
	}
	c = cN
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = cQ + 68
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	ch = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = ch
	aE = 16
	*(*int64)(unsafe.Add(a, uint32(c+aE))) = ch
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bh
	bj = c + 32
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cS = cR & 192
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(cS)
	aF = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cT = base.B2i32(bk&aE == aF)
	if bk&aE == aF {
		goto aP
	}
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = cU
aQ:
	U = bl + 44
	aG = bi
	aH = cT
	goto q
aP:
	bl = aF
	goto aQ
r:
	m.StepsLeft = b - 1
	cW = Fn6676(m, U, 36)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cX = m.G1
	if cX == bm {
		h = U
		i = aG
		j = aH
		k = S
		l = c
		n = x
		o = bm
		goto a
	}
	d = cW
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = cZ + 68
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo + 1
	bp = d + 32
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = c0 & 192
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(bq)
	br = 24
	ci = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+br))) = ci
	*(*int64)(unsafe.Add(a, uint32(d+16))) = ci
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bo
	bs = *(*int32)(unsafe.Add(a, uint32(A+br)))
	V = base.B2i32(bs == 0)
	H = bs
	I = bq
	goto u
v:
	if V != 0 {
		aI = V
		aJ = H
		goto A
	}
	J = 0
	goto w
x:
	m.StepsLeft = b - 1
	c3 = Fn6874(m, e, u, H, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = d
		i = J
		j = H
		k = I
		l = c
		n = x
		o = 2
		goto a
	}
	W = c3
	goto y
z:
	if W != 0 {
		bF = J
		bG = W
		aN = I
		aO = x
		goto R
	}
	az = J
	goto c
B:
	bt = 1
	m.StepsLeft = b - 1
	Fn6684(m, e, u, s, bt, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bt {
		h = d
		i = aI
		j = aJ
		k = I
		l = c
		n = x
		o = 3
		goto a
	}
	goto C
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	db = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = db
	X = da >> 15
	Y = c9
	Z = t + 48
	goto E
F:
	bu = 1
	m.StepsLeft = b - 1
	dd = Fn6675(m, e, X, Y, 7, bu, Z)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == bu {
		h = d
		i = X
		j = Y
		k = Z
		l = c
		n = x
		o = 4
		goto a
	}
	K = dd
	goto G
H:
	aK = u + 12
	bv = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = bv
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	*(*int32)(unsafe.Add(a, uint32(bv+4))) = K
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 7
	aa = dg
	y = aK
	ab = dh >> 15
	ac = t + 32
	goto I
J:
	bw = 1
	m.StepsLeft = b - 1
	dj = Fn6675(m, e, ab, aa, 64, bw, ac)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == bw {
		h = d
		i = aa
		j = y
		k = ab
		l = c
		n = ac
		o = 5
		goto a
	}
	L = dj
	goto K
L:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bx
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(bx+4))) = L
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	ad = dm >> 15
	ae = dn
	af = t + 16
	goto M
N:
	by = 1
	m.StepsLeft = b - 1
	dp = Fn6675(m, e, ad, ae, 21, by, af)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == by {
		h = d
		i = ad
		j = y
		k = ae
		l = c
		n = af
		o = 6
		goto a
	}
	N = dp
	goto O
P:
	bz = N + 8
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aL
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = N
	aM = d + 28
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	bA = ds + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bA
	bB = bA
	bC = aM
	bD = aL
	bE = bz
	goto Q
S:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	ag = dv
	ah = du >> 15
	goto T
U:
	bH = 1
	m.StepsLeft = b - 1
	dx = Fn6675(m, e, ah, ag, 23, bH, t)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bH {
		h = d
		i = ag
		j = ah
		k = aN
		l = c
		n = aO
		o = 7
		goto a
	}
	B = dx
	goto V
W:
	bI = 8
	aP = u + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(B+bI))) = bJ
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(bJ+bK))) = B
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	*(*int32)(unsafe.Add(a, uint32(d+bI))) = B
	aQ = c + 28
	dA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bL = dA + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bL
	*(*int32)(unsafe.Add(a, uint32(B+bK))) = d
	aR = 0
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dB = base.B2i32(bM&16 == aR)
	if bM&16 == aR {
		goto aR
	}
	dC = *(*int32)(unsafe.Add(a, uint32(v)))
	bN = dC
aS:
	ai = bN + 44
	aS = dB
	g = aP
	aT = aQ
	aj = bL
	goto X
aR:
	bN = aR
	goto aS
Y:
	m.StepsLeft = b - 1
	dE = Fn6676(m, ai, 20)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		h = ai
		i = aS
		j = g
		k = aT
		l = c
		n = aj
		o = 8
		goto a
	}
	z = dE
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(z))) = 4
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(z+16))) = bO
	dH = 16384
	*(*uint16)(unsafe.Add(a, uint32(z+12))) = uint16(dH)
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(z+8))) = bP
	*(*int32)(unsafe.Add(a, uint32(bP+4))) = z
	bQ = A + 28
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	O = bR
	C = bQ
	ak = base.B2i32(bR == bO)
	goto ab
ac:
	bS = dI
	goto ad
ae:
	bT = 1
	m.StepsLeft = b - 1
	dK = Fn6682(m, e, u, O, bT)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bT {
		h = O
		i = C
		j = g
		k = ak
		l = c
		n = aj
		o = 9
		goto a
	}
	al = dK
	goto af
ag:
	if al != 0 {
		aU = al
		goto d
	}
	az = 0
	goto c
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(A+32)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	D = bU
	E = bV
	am = base.B2i32(bV&32512 != 4608)
	goto ai
aj:
	if am != 0 {
		G = D
		aq = C
		P = am
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(D+24)))
	if an != 0 {
		G = D
		aq = C
		P = an
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if aV != 0 {
		G = D
		aq = aV
		P = an
		goto b
	}
	ao = E >> 15
	aW = aV
	ap = an
	goto ak
al:
	bW = 0
	m.StepsLeft = b - 1
	dQ = Fn6672(m, e, ao, -1, 14, bW, bW)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = ao
		i = aW
		j = g
		k = E
		l = c
		n = ap
		o = 10
		goto a
	}
	F = dQ
	goto am
an:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bX
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	bY = bX + 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = F
	b0 = F
	aX = bY
	at = ap
	goto au
ao:
	ar = aq
	goto ap
aq:
	m.StepsLeft = b - 1
	dV = Fn6682(m, e, u, G, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		h = G
		i = ar
		j = g
		k = E
		l = c
		n = P
		o = 11
		goto a
	}
	as = dV
	goto ar
as:
	dY = base.B2i32(as == 0)
	if as == 0 {
		az = ar
		goto c
	}
	bZ = dY
	goto at
av:
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+100)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	au = base.B2i32(d2&4 == 0)
	goto aw
ax:
	if au != 0 {
		b5 = au
		b6 = aX
		goto aD
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	av = d5 >> 15
	aw = d4
	goto ay
az:
	b1 = 0
	m.StepsLeft = b - 1
	d7 = Fn6672(m, e, av, aw, 27, b1, b1)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = av
		i = aw
		j = g
		k = E
		l = c
		n = at
		o = 12
		goto a
	}
	Q = d7
	goto aA
aB:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = b2
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	b3 = b2 + 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q
	b4 = b3
	goto aC
aE:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = ec >> 15
	ay = eb
	goto aF
aG:
	b7 = 0
	m.StepsLeft = b - 1
	ee = Fn6672(m, e, ax, ay, 10, b7, b7)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ax
		i = ay
		j = g
		k = E
		l = c
		n = at
		o = 13
		goto a
	}
	R = ee
	goto aH
aI:
	b8 = 8
	b9 = R + b8
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 4
	aY = ca + cb
	*(*int32)(unsafe.Add(a, uint32(aY))) = R
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	cc = c + b8
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	*(*int32)(unsafe.Add(a, uint32(R+cb))) = c
	cd = A + 36
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce != 0 {
		bd = cd
		aA = aY
		aB = cc
		S = b9
		be = c
		x = at
		A = ce
		goto k
	}
	cf = aY
	goto aJ
aK:
	cg = cf
	goto aL
aM:
	m.G0 = t - -64
	m.StepsLeft = b
	return az
}
func Fn6848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cY, cZ, c0, c1, c2, t, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, c, d, e, am, by, bz, bA, bB, bC, bD, bE, de, df, dg int32
	var dh, di, dj, dk, h, dl, bF, bG, bH, T, dm, aS, U, aT, an, bI int32
	var ao, dn, bJ, bK, I, do, bL, V, bM, aU, dp, bN, W, X, Y, Z int32
	var dq, J, K, aV, ap, x, y, dr, aq, ds, bO, aW, dt, bP, aa, du int32
	var dv, dw, dx, dy, ab, dz, dA, dB, dC, dD, ac, L, bQ, bR, aX, dE int32
	var dF, dG, dH, dI, dJ, dK, ar, dL, dM, bS, dN, dO, aY, B, dP, as int32
	var dQ, bT, dR, dS, at, dT, dU, au, dV, dW, bU, dX, aZ, dY, dZ, d0 int32
	var a0, a1, a2, d1, bV, d2, d3, d4, a3, a4, a5, a6, a7, d5, d6, d7 int32
	var d8, d9, ea, ad, eb, ec, ed, ee, ef, av, a8, bW, eg, aw, bX, bY int32
	var bZ, b0, b1, b2, b3, eh, z, b4, ei, F, b5, ej, a9, ba, b6, bb int32
	var bc, bd, ax, be, bf, ek, el, b7, em, u, en, b8, b9, ca, eo, cb int32
	var cc, cd, ep, eq, ce, cf, bg, cg, er, es, et, ch, ay, ae, bh, az int32
	var eu, ev, ew, C, ex, bi, ci, cj, ck, G, H, f, v, g, ey, ez int32
	var cl, cm, eA, cn, eB, co, cp, aA, bj, eC, cq, eD, eE, N, eF, bk int32
	var cr, cs, ct, bl, eG, aB, eH, eI, eJ, aC, eK, eL, cu, aD, cv, af int32
	var eM, eN, ag, cw, eO, cx, eP, eQ, cy, eR, eS, bm, bn, ah, aE, eT int32
	var eU, eV, D, eW, cz, cA, bo, cB, eX, eY, aF, aG, O, eZ, cC, e0 int32
	var e1, P, e2, cD, cE, e3, e4, cF, aH, aI, e5, e6, e7, E, e8, cG int32
	var e9, cH, fa, fb, cI, bp, bq, cJ, fc, fd, aJ, aK, aL, br, ai, bs int32
	var fe, cK, ff, fg, aj, fh, cL, Q, aM, R, cM, cN, cO, cP, cQ, fi int32
	var cR, fj, cS, ak, aN, aO, aP, bt, fk, cT, fl, fm, al, fn, bu, bv int32
	var fo, fp, bw, bx, aQ, cU, fq, cV, fr, fs, aR, ft, cW, S, fu, i int32
	var j, k, l, n, o, p, q, r, s, fv, fw, fx, fy, fz, fA, w int32
	var fB, fC, fD int32
	var cX int64
	_ = d2
	A = 0
	cY = m.G1
	if cY == 2 {
		goto i
	}
	c = l0
	d = l1
	e = l2
	am = l3
	by = A
	bz = A
	bA = A
	bB = A
	bC = A
	bD = A
	bE = A
j:
	de = m.G1
	if de == 2 {
		goto k
	}
	h = A
l:
	dl = m.G1
	if dl == 0 {
		goto m
	}
	bH = bz
	T = bE
n:
	dm = m.G1
	if dm == 0 {
		goto o
	}
	J = by
	K = bH
	aV = bA
	ap = bB
	x = bC
	y = bD
p:
	dr = m.G1
	if dr == 0 {
		goto q
	}
	aq = ap
r:
	ds = m.G1
	if aq != 0 {
		goto s
	}
	bO = 1
t:
	aW = 0
	dt = m.G1
	if base.B2i32(dt == aW)|base.B2i32(h == aW) != 0 {
		goto u
	}
	bP = aW
v:
	if bP != 0 {
		goto w
	}
x:
	ef = m.G1
	if ef == 0 {
		goto y
	}
	bW = aq
z:
	eg = m.G1
	if eg == 0 {
		goto A
	}
	bY = K
	bZ = aV
	b0 = bW
B:
	b1 = bY
	b2 = bZ
	b3 = b0
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	bd = J
	ax = b1
	be = b2
	bf = b3
E:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	u = be
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	ay = bd
	ae = ax
	bh = bf
	az = y
I:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	C = ay
K:
	ex = m.G1
	if ex == 0 {
		goto L
	}
	cj = ae
	ck = az
M:
	G = C
	H = cj
	f = u
	v = bh
	g = ck
b:
	ey = m.G1
	if ey == 0 {
		goto N
	}
	aA = G
	bj = H
O:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	N = aA
Q:
	eF = m.G1
	if eF == 0 {
		goto R
	}
	ct = N
	bl = bj
S:
	eG = m.G1
	if eG != 0 {
		goto T
	}
	aB = 0
U:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
	aC = bl
W:
	eK = m.G1
	if eK == 0 {
		goto X
	}
	cu = aC
Y:
	aD = aB
	cv = cu
	af = x
Z:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto aa
	}
	ag = base.B2i32(v == 0)
ab:
	if ag != 0 {
		goto ac
	}
	cw = 1
ad:
	if cw != 0 {
		goto ae
	}
	Q = c
	aM = d
	R = e
	cM = aD
	cN = ag
	cO = f
	cP = v
	cQ = af
af:
	fi = m.G1
	if fi == 0 {
		goto ag
	}
	ak = cM
	aN = cN
	aO = cO
	aP = cP
	bt = cQ
ah:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 10) != 0 {
		goto ai
	}
	al = bt
aj:
	fn = m.G1
	if fn == 0 {
		goto ak
	}
	bw = aM
	bx = R
	aQ = aO
	cU = aP
al:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 11) != 0 {
		goto am
	}
	aR = Q
an:
	ft = m.G1
	if ft == 0 {
		goto ao
	}
ap:
	S = ak
c:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 44
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	da = *(*int32)(unsafe.Add(a, uint32(t)+32))
	db = *(*int32)(unsafe.Add(a, uint32(t)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = c3
	d = dd
	e = c4
	am = c5
	by = c6
	bz = c7
	bA = c8
	bB = c9
	bC = da
	bD = db
	bE = dc
	goto j
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = s
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = T
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 44
	m.StepsLeft = b
	return 0
k:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	h = dk
	goto l
m:
	bF = m.G0
	bG = bF - 16
	m.G0 = bG
	bH = bF
	T = bG
	goto n
o:
	if c == 0 {
		goto ar
	}
	aS = 4
	U = *(*int32)(unsafe.Add(a, uint32(c+aS)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U+84))))
	an = aT & 31
	bI = base.B2i32(aT&30 != aS)
	if aT&30 != aS {
		W = bI
		X = U
		Y = an
		Z = 1
		goto d
	}
	ao = 0
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(U+86))))
	if dn&32 == ao {
		goto as
	}
	bJ = U
	bK = an
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bJ+104)))
	do = base.B2i32(I == 0)
	if I == 0 {
		W = I
		X = do
		Y = bK
		Z = ao
		goto d
	}
	bL = 4
	V = *(*int32)(unsafe.Add(a, uint32(I+bL)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V+84))))
	aU = bM & 31
	if bM&30 == bL {
		goto au
	}
	W = I
	X = V
	Y = aU
	Z = base.B2i32(c == I)
d:
	dq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	J = W
	K = an
	aV = X
	ap = Y & 255
	x = dq
	y = Z
	goto p
ar:
	S = 1
	goto c
as:
	W = bI
	X = U
	Y = an
	Z = ao
	goto d
au:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(V+86))))
	bN = dp & 32
	if bN != 0 {
		bJ = V
		bK = aU
		goto at
	}
	W = bN
	X = V
	Y = aU
	Z = ao
	goto d
q:
	switch ap {
	case 0, 7:
	default:
		bW = ap
		goto z
	}
	aq = base.B2i32(x == 0)
	goto r
s:
	bO = ds
	goto t
u:
	bP = bO
	goto v
w:
	aa = 0
	du = m.G1
	if du == 2 {
		goto av
	}
	ac = 25288820
	L = aa
	bQ = aa
	bR = aa
	aX = aa
aw:
	dE = m.G1
	if dE == 2 {
		goto ax
	}
	ar = aa
ay:
	dL = m.G1
	if dL == 0 {
		goto az
	}
	aY = bQ
	B = bR
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	as = aY
aC:
	dQ = m.G1
	bT = 0
	if base.B2i32(dQ == bT)|base.B2i32(ar == bT) != 0 {
		goto aD
	}
	at = as
aE:
	dT = m.G1
	if dT == 0 {
		goto aF
	}
	au = aX
aG:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ar == 1) != 0 {
		goto aH
	}
	aZ = L
aI:
	dY = m.G1
	if dY == 0 {
		goto aJ
	}
	a0 = ac
	a1 = aZ
	a2 = at
aK:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ar == 2) != 0 {
		goto aL
	}
g:
	d4 = m.G1
	if d4 == 0 {
		goto aM
	}
h:
	ee = m.G1
	if ee == 1 {
		i = c
		j = d
		k = e
		l = J
		n = K
		o = aV
		p = aq
		q = x
		r = y
		s = 0
		goto a
	}
	goto x
av:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = dz
	L = dD
	bQ = dA
	bR = dB
	aX = dC
	goto aw
e:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = a7
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = a6
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 20
	goto h
ax:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ar = dK
	goto ay
az:
	dM = m.G0
	bS = dM - 16
	m.G0 = bS
	m.StepsLeft = b - 1
	dN = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aY = base.B2i32(dO == 2)
	B = bS
	goto aA
aB:
	if aY != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = L
	as = B + 8
	goto aC
aD:
	m.StepsLeft = b - 1
	dR = Fn11036(m, as)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a3 = ac
		a4 = L
		a5 = as
		a6 = aX
		a7 = 0
		goto e
	}
	at = dR
	goto aE
aF:
	dU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	au = dU
	goto aG
aH:
	m.StepsLeft = b - 1
	dW = Fn4987(m, 0, at, au, ac, L)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dX = m.G1
	if dX == bU {
		a3 = ac
		a4 = L
		a5 = at
		a6 = au
		a7 = bU
		goto e
	}
	aZ = dW
	goto aI
aJ:
	dZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aZ
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a0 = dZ
	a1 = d0
	a2 = B + 12
	goto aK
aL:
	bV = 1
	m.StepsLeft = b - 1
	d2 = Fn10891(m, a0, a1, bV, a2)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bV {
		a3 = a0
		a4 = a1
		a5 = a2
		a6 = au
		a7 = 2
		goto e
	}
	goto g
aM:
	m.G0 = B + 16
	goto h
y:
	av = 0
	a8 = y | base.B2i32(K == 1)
	if a8 != 0 {
		b1 = a8
		b2 = av
		b3 = av
		goto C
	}
	G = J
	H = a8
	f = av
	v = av
	g = y
	goto b
A:
	aw = 0
	bX = base.B2i32(K != 1)
	if K != 1 {
		G = J
		H = bX
		f = aw
		v = aw
		g = y
		goto b
	}
	bY = bX
	bZ = aw
	b0 = aw
	goto B
D:
	z = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ei = base.B2i32(b4&16 == z)
	if b4&16 == z {
		G = J
		H = ei
		f = z
		v = z
		g = y
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+56))))
	if b5 != 0 {
		G = F
		H = b5
		f = z
		v = z
		g = y
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(F+24)))
	if ej == 0 {
		bc = z
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F+36)))
	if a9 == 0 {
		bc = a9
		goto f
	}
	ba = a9
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if b6 == 0 {
		goto aO
	}
	G = F
	H = b6
	f = 0
	v = z
	g = y
	goto b
f:
	bd = F
	ax = F + 44
	be = bc
	bf = z
	goto E
aO:
	bb = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if bb != 0 {
		ba = bb
		goto aN
	}
	bc = bb
	goto f
F:
	m.StepsLeft = b - 1
	el = Fn6676(m, ax, 36)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	em = m.G1
	if em == b7 {
		i = c
		j = d
		k = e
		l = bd
		n = ax
		o = be
		p = bf
		q = x
		r = y
		s = b7
		goto a
	}
	u = el
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(u))) = 1
	b8 = 1
	b9 = 8
	ca = c + b9
	eo = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = eo + 68
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc + b8
	cd = u + 32
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	eq = ep & 192
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(eq)
	cX = 4294967295
	*(*int64)(unsafe.Add(a, uint32(u+24))) = cX
	ce = 16
	*(*int64)(unsafe.Add(a, uint32(u+ce))) = cX
	cf = 12
	*(*int32)(unsafe.Add(a, uint32(u+cf))) = cc
	bg = d + cf
	cg = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = u
	*(*int32)(unsafe.Add(a, uint32(u+b9))) = cg
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = u
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if es&ce != 0 {
		goto aP
	}
	ch = 0
aQ:
	ay = ch + 44
	ae = bg
	bh = b8
	az = er >> 15
	goto I
aP:
	et = *(*int32)(unsafe.Add(a, uint32(ca)))
	ch = et
	goto aQ
J:
	m.StepsLeft = b - 1
	ev = Fn6676(m, ay, 20)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		i = c
		j = d
		k = e
		l = ay
		n = ae
		o = u
		p = bh
		q = x
		r = az
		s = 2
		goto a
	}
	C = ev
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(C))) = 3
	*(*int32)(unsafe.Add(a, uint32(C+16))) = az
	*(*int32)(unsafe.Add(a, uint32(C+12))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	*(*int32)(unsafe.Add(a, uint32(C+8))) = bi
	ci = bi + 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = C
	cj = ci
	ck = bi
	goto M
N:
	if x != 0 {
		ct = G
		bl = H
		goto S
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cl = ez - -64
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm != 0 {
		goto aR
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cn = eA + 36
	eB = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = cn
	cp = eB
aS:
	aA = cp
	bj = co
	goto O
aR:
	co = cl
	cp = cm
	goto aS
P:
	cq = 0
	m.StepsLeft = b - 1
	eD = Fn6672(m, c, aA, -1, 14, cq, cq)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		i = c
		j = d
		k = e
		l = aA
		n = bj
		o = f
		p = v
		q = x
		r = g
		s = 3
		goto a
	}
	N = eD
	goto Q
R:
	bk = d + 12
	cr = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = cr
	*(*int32)(unsafe.Add(a, uint32(bk))) = N
	cs = cr + 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = N
	aD = N
	cv = cs
	af = bk
	goto Z
T:
	aB = ct
	goto U
V:
	m.StepsLeft = b - 1
	eI = Fn6682(m, c, d, x, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = c
		j = d
		k = e
		l = aB
		n = bl
		o = f
		p = v
		q = x
		r = g
		s = 4
		goto a
	}
	aC = eI
	goto W
X:
	eL = base.B2i32(aC == 0)
	if aC == 0 {
		S = aB
		goto c
	}
	cu = eL
	goto Y
aa:
	ag = cv
	goto ab
ac:
	cw = eM
	goto ad
ae:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 5) != 0 {
		goto aT
	}
aU:
	eQ = m.G1
	if eQ == 0 {
		goto aV
	}
	bn = aD
	ah = ag
	aE = v
aW:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 6) != 0 {
		goto aX
	}
	D = bn
aY:
	eW = m.G1
	if eW == 0 {
		goto aZ
	}
	aF = D
	aG = aE
	O = af
a0:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 7) != 0 {
		goto a1
	}
	P = aF
a2:
	e2 = m.G1
	if e2 == 0 {
		goto a3
	}
	aH = ah
	aI = aG
a4:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 8) != 0 {
		goto a5
	}
	E = P
a6:
	e8 = m.G1
	if e8 == 0 {
		goto a7
	}
	aJ = d
	aK = e
	aL = E
	br = aH
	ai = f
	bs = O
a8:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 9) != 0 {
		goto a9
	}
	aj = c
ba:
	fh = m.G1
	if fh == 0 {
		goto bb
	}
	Q = aj
	aM = aJ
	R = aK
	cM = aL
	cN = br
	cO = ai
	cP = aI
	cQ = bs
	goto af
aT:
	cx = 1
	m.StepsLeft = b - 1
	Fn6876(m, d, c, cx)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == cx {
		i = c
		j = d
		k = e
		l = aD
		n = ag
		o = f
		p = v
		q = af
		r = g
		s = 5
		goto a
	}
	goto aU
aV:
	cy = 0
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eR&16 != 0 {
		goto bc
	}
	bm = cy
bd:
	bn = bm
	ah = cy
	aE = bm + 44
	goto aW
bc:
	eS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bm = eS
	goto bd
aX:
	m.StepsLeft = b - 1
	eU = Fn6676(m, aE, 20)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = c
		j = d
		k = e
		l = bn
		n = ah
		o = f
		p = aE
		q = af
		r = g
		s = 6
		goto a
	}
	D = eU
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(D))) = 4
	cz = 16
	*(*int32)(unsafe.Add(a, uint32(D+cz))) = 0
	cA = 12
	*(*uint16)(unsafe.Add(a, uint32(D+cA))) = uint16(cz)
	bo = d + cA
	cB = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = D
	*(*int32)(unsafe.Add(a, uint32(D+8))) = cB
	*(*int32)(unsafe.Add(a, uint32(cB+4))) = D
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	eY = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aF = eY
	aG = eX >> 15
	O = bo
	goto a0
a1:
	cC = 0
	m.StepsLeft = b - 1
	e0 = Fn6672(m, c, aG, aF, 10, cC, cC)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		i = c
		j = d
		k = e
		l = aF
		n = ah
		o = f
		p = aG
		q = O
		r = g
		s = 7
		goto a
	}
	P = e0
	goto a2
a3:
	cD = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = cD
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = P
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e3 = base.B2i32(cE&16 == 0)
	if cE&16 == 0 {
		goto be
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cF = e4
bf:
	aH = cF + 44
	aI = e3
	goto a4
be:
	cF = ah
	goto bf
a5:
	m.StepsLeft = b - 1
	e6 = Fn6676(m, aH, 20)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		i = c
		j = d
		k = e
		l = P
		n = aH
		o = f
		p = aI
		q = O
		r = g
		s = 8
		goto a
	}
	E = e6
	goto a6
a7:
	*(*int64)(unsafe.Add(a, uint32(E))) = 3
	*(*int32)(unsafe.Add(a, uint32(E+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(E+12))) = f
	if f != 0 {
		goto bg
	}
bh:
	cI = E + 8
	bp = d + 12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = bq
	*(*int32)(unsafe.Add(a, uint32(bp))) = E
	*(*int32)(unsafe.Add(a, uint32(bq+4))) = E
	cJ = 1
	if am != 0 {
		S = cJ
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	fd = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aJ = fc >> 15
	aK = fd
	aL = cJ
	br = cI
	ai = bp
	bs = bq
	goto a8
bg:
	cG = f + 28
	e9 = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = e9 + 1
	cH = f + 32
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	fb = fa | 8
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(fb)
	goto bh
a9:
	cK = 0
	m.StepsLeft = b - 1
	ff = Fn6672(m, c, aJ, aK, 14, cK, cK)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = c
		j = aJ
		k = aK
		l = aL
		n = br
		o = ai
		p = aI
		q = bs
		r = g
		s = 9
		goto a
	}
	aj = ff
	goto ba
bb:
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = cL
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	*(*int32)(unsafe.Add(a, uint32(cL+4))) = aj
	S = aL
	goto c
ag:
	cR = R + 20
	fj = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 3
	ak = 1
	aN = cR
	aO = fj
	aP = cS >> 15
	bt = cS
	goto ah
ai:
	cT = 1
	m.StepsLeft = b - 1
	fl = Fn6675(m, Q, aP, aO, 81, cT, T)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cT {
		i = Q
		j = aM
		k = R
		l = ak
		n = aN
		o = aO
		p = aP
		q = bt
		r = g
		s = 10
		goto a
	}
	al = fl
	goto aj
ak:
	bu = aM + 12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = bv
	*(*int32)(unsafe.Add(a, uint32(bu))) = al
	*(*int32)(unsafe.Add(a, uint32(bv+4))) = al
	if am == 0 {
		S = ak
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(R)))
	fp = *(*int32)(unsafe.Add(a, uint32(aN)))
	bw = fo >> 15
	bx = fp
	aQ = bu
	cU = bv
	goto al
am:
	cV = 0
	m.StepsLeft = b - 1
	fr = Fn6672(m, Q, bw, bx, 9, cV, cV)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = Q
		j = bw
		k = bx
		l = ak
		n = aN
		o = aQ
		p = cU
		q = al
		r = g
		s = 11
		goto a
	}
	aR = fr
	goto an
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = cW
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	*(*int32)(unsafe.Add(a, uint32(cW+4))) = aR
	goto ap
aq:
	m.G0 = T + 16
	m.StepsLeft = b
	return S
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cv, cw, cx, cy, cz, j, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, g, k, e, a3, a4, a5, aG, aH, a6, aI, E, F int32
	var X, cN, cO, cP, cQ, cR, cS, cT, l, cU, cV, a7, a8, cW, cX, aJ int32
	var Y, aK, Z, f, cY, a9, cZ, c0, d, c1, aL, c2, ba, bb, bc, aM int32
	var bd, c3, be, bf, c4, c5, bg, aa, ab, aN, ac, aO, c6, c7, bh, c8 int32
	var c, c9, da, bi, bj, bk, db, dc, bl, dd, de, ad, ae, af, h, df int32
	var bm, dg, dh, N, di, bn, aP, bo, dj, dk, ag, ah, i, aQ, dl, bp int32
	var dm, dn, O, do, bq, dp, dq, ai, aj, ak, dr, br, ds, dt, P, du int32
	var bs, bt, bu, dv, bv, bw, bx, by, n, aR, Q, I, al, dw, dx, bz int32
	var dy, aS, D, dz, dA, dB, dC, am, an, dD, bA, dE, dF, R, dG, bB int32
	var bC, bD, bE, bF, ao, bG, bH, dH, bI, S, ap, dI, bJ, dJ, bK, dK int32
	var dL, bL, bM, dM, dN, dO, dP, aq, ar, as, dQ, bN, bO, dR, dS, C int32
	var dT, bP, bQ, bR, bS, bT, dU, bU, bV, at, aT, au, bW, aU, aV, dV int32
	var dW, dX, av, aw, ax, dY, bX, dZ, d0, J, d1, bY, T, U, bZ, b0 int32
	var b1, d2, b2, G, H, b3, b4, aW, ay, aX, d3, d4, b5, d5, az, aA int32
	var aB, d6, b6, d7, d8, K, d9, b7, aY, b8, b9, aZ, ea, ca, eb, ec int32
	var aC, aD, L, a0, a1, ed, cb, ee, ef, V, eg, cc, cd, ce, cf, cg int32
	var aE, ch, ci, cj, eh, ck, ei, a2, W, aF, ej, cl, ek, cm, el, em int32
	var cn, co, en, eo, cp, cq, ep, cr, cs, eq, p, q, r, s, t, u int32
	var v, w, x, y, z, A, er, es, et, eu, ev, ew, o, ex, ey, ez int32
	var ct, cu int64
	B = 0
	cv = m.G1
	if cv == 2 {
		goto d
	}
	g = l0
	k = l1
	e = l2
	a3 = B
	a4 = B
	a5 = B
	aG = B
	aH = B
	a6 = B
	aI = B
	E = B
	F = B
	X = B
e:
	cN = m.G1
	if cN == 2 {
		goto f
	}
	l = B
g:
	cU = m.G1
	if cU == 0 {
		goto h
	}
	Y = a3
	aK = a4
	Z = a5
	f = a6
i:
	cY = m.G1
	a9 = 0
	if base.B2i32(cY == a9)|base.B2i32(l == a9) != 0 {
		goto j
	}
	d = aI
k:
	c1 = m.G1
	if c1 == 0 {
		goto l
	}
	aa = Y
	ab = aK
	aN = Z
	ac = aG
	aO = aH
m:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	c = aO
o:
	c9 = m.G1
	if c9 == 0 {
		goto p
	}
	ad = aa
	ae = ab
	af = aN
	h = X
q:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
	N = ad
s:
	di = m.G1
	if di == 0 {
		goto t
	}
	ag = N
	ah = ae
	i = af
	aQ = ac
u:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 3) != 0 {
		goto v
	}
	O = ag
w:
	do = m.G1
	if do == 0 {
		goto x
	}
	ai = O
	aj = ah
	ak = aQ
y:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 4) != 0 {
		goto z
	}
	P = ai
A:
	du = m.G1
	if du == 0 {
		goto B
	}
	bw = P
	bx = aj
	by = ak
C:
	n = bw
	aR = bx
	Q = by
	I = E
	al = F
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = m.G1
	if dw == 0 {
		goto D
	}
	aS = aR
	D = al
E:
	dz = m.G1
	if dz == 0 {
		goto F
	}
	am = aS
	an = Q
G:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 5) != 0 {
		goto H
	}
	R = am
I:
	dG = m.G1
	if dG == 0 {
		goto J
	}
	bE = an
	bF = I
K:
	ao = R
	bG = bE
	bH = bF
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	S = bG
	ap = bH
N:
	dI = m.G1
	if ap != 0 {
		goto O
	}
	bJ = 1
P:
	if bJ != 0 {
		goto Q
	}
	bM = S
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	aq = ao
	ar = bM
	as = ap
T:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 7) != 0 {
		goto U
	}
	C = aq
V:
	dT = m.G1
	if dT == 0 {
		goto W
	}
	bW = n
	aU = ar
	aV = as
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	av = k
	aw = e
	ax = bW
Z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(l == 8) != 0 {
		goto aa
	}
	J = aw
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
	G = av
	H = J
	b3 = ax
	b4 = C
	aW = aU
	ay = aV
	aX = D
ad:
	d3 = m.G1
	if d3 == 0 {
		goto ae
	}
	az = b3
	aA = b4
	aB = i
af:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(l == 9) != 0 {
		goto ag
	}
	K = az
ah:
	d9 = m.G1
	if d9 == 0 {
		goto ai
	}
	aC = K
	aD = aA
	L = aB
	a0 = aW
	a1 = aX
aj:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(l == 10) != 0 {
		goto ak
	}
	V = aC
al:
	eg = m.G1
	if eg == 0 {
		goto am
	}
	cf = aD
	cg = a0
an:
	aE = H
	ch = V
	ci = cf
	cj = cg
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if eh == 0 {
		goto ap
	}
	a2 = ch
	W = ci
	aF = cj
aq:
	ej = m.G1
	if aF != 0 {
		goto ar
	}
	cl = 1
as:
	if cl != 0 {
		goto at
	}
	co = W
au:
	en = m.G1
	if en == 0 {
		goto av
	}
aw:
	ep = m.G1
	if ep == 0 {
		goto ax
	}
c:
	eq = m.G1
	if eq == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
d:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 52
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+48))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = cA
	k = cM
	e = cB
	a3 = cC
	a4 = cD
	a5 = cE
	aG = cF
	aH = cG
	a6 = cH
	aI = cI
	E = cJ
	F = cK
	X = cL
	goto e
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = A
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = z
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 52
	m.StepsLeft = b
	return
f:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	l = cT
	goto g
h:
	cV = m.G0
	a7 = cV - 80
	m.G0 = a7
	a8 = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cW&16 != 0 {
		goto aA
	}
	aJ = a8
aB:
	Y = a8
	aK = aJ
	Z = aJ + 44
	f = a7
	goto i
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aJ = cX
	goto aB
j:
	m.StepsLeft = b - 1
	cZ = Fn6676(m, Z, 36)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = k
		q = e
		r = Y
		s = aK
		t = Z
		u = aG
		v = aH
		w = aI
		x = E
		y = F
		z = X
		A = 0
		goto a
	}
	d = cZ
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	aL = g + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	ba = c2 + 68
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc
	ct = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ct
	aM = 16
	*(*int64)(unsafe.Add(a, uint32(d+aM))) = ct
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bb
	bd = d + 32
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = c3 & 192
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	c4 = base.B2i32(bf&aM == 0)
	if bf&aM == 0 {
		goto aC
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	bg = c5
aD:
	aa = bg + 44
	ab = aL
	aN = c4
	ac = bc
	aO = be
	goto m
aC:
	bg = Y
	goto aD
n:
	m.StepsLeft = b - 1
	c7 = Fn6676(m, aa, 36)
	a = m.M
	b = m.StepsLeft
	bh = 1
	c8 = m.G1
	if c8 == bh {
		p = k
		q = e
		r = aa
		s = ab
		t = aN
		u = ac
		v = aO
		w = d
		x = E
		y = F
		z = X
		A = bh
		goto a
	}
	c = c7
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = da + 68
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj + 1
	bk = c + 32
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dc = db & 192
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dc)
	cu = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = cu
	*(*int64)(unsafe.Add(a, uint32(c+16))) = cu
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bj
	bl = e + 20
	dd = *(*int32)(unsafe.Add(a, uint32(bl)))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 1050382
	ad = dd
	ae = f + 48
	af = de >> 15
	h = bl
	goto q
r:
	bm = 1
	m.StepsLeft = b - 1
	dg = Fn6675(m, g, af, ad, 39, bm, ae)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == bm {
		p = k
		q = e
		r = ad
		s = ae
		t = af
		u = ac
		v = c
		w = d
		x = E
		y = F
		z = h
		A = 2
		goto a
	}
	N = dg
	goto s
t:
	bn = N + 8
	aP = k + 12
	bo = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = N
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = dk >> 15
	ah = dj
	i = aP
	aQ = bn
	goto u
v:
	bp = 0
	m.StepsLeft = b - 1
	dm = Fn6672(m, g, ag, ah, 18, bp, bp)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		p = k
		q = e
		r = ag
		s = ah
		t = i
		u = aQ
		v = c
		w = d
		x = E
		y = F
		z = h
		A = 3
		goto a
	}
	O = dm
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = bq
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(bq+4))) = O
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	ai = dp >> 15
	aj = dq
	ak = f + 32
	goto y
z:
	br = 1
	m.StepsLeft = b - 1
	ds = Fn6675(m, g, ai, aj, 15, br, ak)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == br {
		p = k
		q = e
		r = ai
		s = aj
		t = i
		u = ak
		v = c
		w = d
		x = E
		y = F
		z = h
		A = 4
		goto a
	}
	P = ds
	goto A
B:
	bs = P + 8
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(bt+4))) = P
	bu = d + 28
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dv + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	bw = e
	bx = bv
	by = bs
	goto C
D:
	dx = base.B2i32(n == 0)
	if n == 0 {
		G = k
		H = e
		b3 = n
		b4 = dx
		aW = Q
		ay = I
		aX = al
		goto ad
	}
	bz = n + 32
	dy = *(*int32)(unsafe.Add(a, uint32(bz)))
	aS = dy
	D = bz
	goto E
F:
	if aS != 0 {
		dB = *(*int32)(unsafe.Add(a, uint32(h)))
		dC = *(*int32)(unsafe.Add(a, uint32(e)))
		am = dC >> 15
		an = dB
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = dA
	bG = Q
	bH = I
	goto L
H:
	bA = 0
	m.StepsLeft = b - 1
	dE = Fn6672(m, g, am, an, 18, bA, bA)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		p = k
		q = e
		r = n
		s = am
		t = i
		u = an
		v = c
		w = d
		x = I
		y = D
		z = h
		A = 5
		goto a
	}
	R = dE
	goto I
J:
	bB = R + 8
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	bD = bC + 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = R
	bE = bD
	bF = bB
	goto K
M:
	bI = *(*int32)(unsafe.Add(a, uint32(n+24)))
	S = bI
	ap = base.B2i32(bI == 0)
	goto N
O:
	bJ = dI
	goto P
Q:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 6) != 0 {
		goto aE
	}
	bL = S
aF:
	bM = bL
	goto R
aE:
	bK = 1
	m.StepsLeft = b - 1
	dK = Fn6682(m, g, k, S, bK)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bK {
		p = k
		q = e
		r = n
		s = ao
		t = i
		u = S
		v = c
		w = d
		x = ap
		y = D
		z = h
		A = 6
		goto a
	}
	bL = dK
	goto aF
S:
	dN = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = dP >> 15
	ar = dN
	as = dO
	goto T
U:
	bN = 0
	bO = 1
	m.StepsLeft = b - 1
	dR = Fn6739(m, g, aq, as, 145, 3, bN, bO, bN)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bO {
		p = k
		q = e
		r = n
		s = aq
		t = i
		u = ar
		v = c
		w = d
		x = as
		y = D
		z = h
		A = 7
		goto a
	}
	C = dR
	goto V
W:
	bP = 8
	bQ = C + bP
	bR = 4
	bS = *(*int32)(unsafe.Add(a, uint32(ar+bR)))
	bT = bS + bP
	dU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dU
	*(*int32)(unsafe.Add(a, uint32(bT))) = C
	*(*int32)(unsafe.Add(a, uint32(C+bR))) = bS
	bU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bV = 0
	at = base.B2i32(bU == bV)
	if at == bV {
		goto aG
	}
aH:
	aT = base.B2i32(e != n)
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if e != n {
		n = au
		aR = C
		Q = aT
		I = at
		al = D
		goto b
	}
	if au != 0 {
		n = au
		aR = C
		Q = aT
		I = at
		al = D
		goto b
	}
	bW = au
	aU = aT
	aV = at
	goto X
aG:
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = C
	goto aH
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(e+20)))
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = f - -64
	av = dX >> 15
	aw = f + 16
	ax = dW
	goto Z
aa:
	bX = 1
	m.StepsLeft = b - 1
	dZ = Fn6675(m, g, av, ax, 23, bX, aw)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == bX {
		p = av
		q = aw
		r = ax
		s = C
		t = i
		u = aU
		v = c
		w = d
		x = aV
		y = D
		z = h
		A = 8
		goto a
	}
	J = dZ
	goto ab
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+76))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bY+T))) = J
	U = 8
	*(*int32)(unsafe.Add(a, uint32(J+U))) = bY
	*(*int32)(unsafe.Add(a, uint32(J+T))) = d
	*(*int32)(unsafe.Add(a, uint32(d+U))) = J
	*(*int32)(unsafe.Add(a, uint32(d+T))) = c
	*(*int32)(unsafe.Add(a, uint32(c+U))) = d
	bZ = C + T
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(c+T))) = b0
	*(*int32)(unsafe.Add(a, uint32(b0+U))) = c
	b1 = c + 28
	d2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = d2 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b2
	*(*int32)(unsafe.Add(a, uint32(b2+U))) = C
	goto c
ae:
	d4 = *(*int32)(unsafe.Add(a, uint32(H)))
	b5 = H + 20
	d5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	az = d4 >> 15
	aA = b5
	aB = d5
	goto af
ag:
	b6 = 1
	m.StepsLeft = b - 1
	d7 = Fn6675(m, g, az, aB, 23, b6, f)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == b6 {
		p = G
		q = H
		r = az
		s = aA
		t = aB
		u = aW
		v = c
		w = d
		x = ay
		y = aX
		z = h
		A = 9
		goto a
	}
	K = d7
	goto ah
ai:
	b7 = 8
	aY = G + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(K+b7))) = b8
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(b8+b9))) = K
	*(*int32)(unsafe.Add(a, uint32(aY))) = d
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = K
	aZ = c + 28
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ca = ea + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ca
	*(*int32)(unsafe.Add(a, uint32(K+b9))) = d
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = ec >> 15
	aD = eb
	L = aY
	a0 = ca
	a1 = aZ
	goto aj
ak:
	cb = 0
	m.StepsLeft = b - 1
	ee = Fn6672(m, g, aC, aD, 9, cb, cb)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		p = G
		q = H
		r = aC
		s = aD
		t = L
		u = a0
		v = c
		w = d
		x = ay
		y = a1
		z = h
		A = 10
		goto a
	}
	V = ee
	goto al
am:
	cc = V + 8
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	*(*int32)(unsafe.Add(a, uint32(L))) = V
	ce = cd + 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = V
	cf = ce
	cg = cc
	goto an
ap:
	ck = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	a2 = ei
	W = ck
	aF = base.B2i32(ck == 0)
	goto aq
ar:
	cl = ej
	goto as
at:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 11) != 0 {
		goto aI
	}
	cn = W
aJ:
	co = cn
	goto au
aI:
	cm = 1
	m.StepsLeft = b - 1
	el = Fn6682(m, g, G, W, cm)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == cm {
		p = G
		q = aE
		r = a2
		s = W
		t = L
		u = aF
		v = c
		w = d
		x = ay
		y = a1
		z = h
		A = 11
		goto a
	}
	cn = el
	goto aJ
av:
	eo = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	cp = eo + 12
	*(*int64)(unsafe.Add(a, uint32(cp))) = 14
	cq = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	if cq != 0 {
		aE = cq
		ch = cp
		ci = co
		cj = aF
		goto ao
	}
	goto aw
ax:
	cr = G + 12
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = cs
	*(*int32)(unsafe.Add(a, uint32(cr))) = c
	*(*int32)(unsafe.Add(a, uint32(cs+4))) = c
	goto c
ay:
	m.G0 = f + 80
	goto az
}
func Fn6921(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cR, cS, cT, cU, cV, g, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, j, aU, bF, V, W, bG, X, Y, bH, bI, am, P, c8 int32
	var c9, da, db, dc, dd, de, k, df, bJ, aV, dg, bK, an, ao, b, Z int32
	var Q, dh, aa, aW, ap, di, bL, bM, bN, bO, ab, R, bP, bQ, ac, aX int32
	var bR, S, dj, bS, K, aq, ar, dk, dl, L, as, dm, bT, dn, do, aY int32
	var dp, aZ, dq, bU, dr, a0, at, ds, dt, bV, du, bW, a1, ad, ae, au int32
	var dv, bX, bY, av, aw, bZ, b0, a2, a3, ax, a4, dw, b1, a5, dx, dy int32
	var b2, b3, d, e, b4, n, o, b5, b6, b7, b8, f, l, dz, dA, p int32
	var b9, ca, cb, af, q, a6, dB, dC, dD, ay, az, a7, aA, dE, dF, dG int32
	var cc, dH, r, cd, ce, cf, ag, N, a8, dI, dJ, dK, aB, aC, aD, aE int32
	var dL, dM, dN, cg, dO, s, ch, ci, cj, ah, t, a9, dP, dQ, dR, aF int32
	var aG, ba, aH, dS, dT, dU, ck, dV, u, cl, cm, cn, ai, O, bb, dW int32
	var dX, dY, aI, aJ, aK, aL, dZ, d0, d1, co, d2, v, cp, cq, cr, aj int32
	var w, bc, d3, d4, d5, aM, aN, bd, aO, d6, d7, d8, cs, d9, x, ct int32
	var cu, cv, ak, y, be, ea, eb, ec, aP, T, al, U, ed, ee, ef, eg int32
	var cw, cx, aQ, cy, cz, bf, bg, bh, bi, eh, aR, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, ei, cA, ej, ek, el, cB, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, aS, em, cC, bB, cD, cE, cF, cG, cH, cI, cJ, cK, en int32
	var cL, eo, ep, eq, er, es, cM, et, eu, bC, cN, ev, ew, ex, ey, ez int32
	var eA, eB, cO, eC, eD, aT, eE, bD, bE, eF, cP, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, cQ, eO, eP, eQ, eR, eS, z, A, B, C, D, E, F int32
	var G, H, I, J, eT, eU, eV, eW, eX, eY, h, eZ, e0, e1 int32
	_ = ee
	i = 0
	cR = m.G1
	if cR == 2 {
		goto k
	}
	j = l0
	aU = l1
	bF = i
	V = i
	W = i
	bG = i
	X = i
	Y = i
	bH = i
	bI = i
	am = i
	P = i
l:
	c8 = m.G1
	if c8 == 2 {
		goto m
	}
	k = i
n:
	df = m.G1
	if df == 0 {
		goto o
	}
	an = aU
	ao = bF
	b = bG
	Z = bH
	Q = bI
p:
	dh = m.G1
	if dh == 0 {
		goto q
	}
	bL = an
	bM = ao
	bN = W
	bO = Z
	ab = am
r:
	R = bL
	bP = bM
	bQ = V
	ac = bN
	aX = X
	bR = Y
	S = bO
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dj = m.G1
	if dj == 0 {
		goto t
	}
	K = bP
	aq = bQ
	ar = bR
u:
	dk = m.G1
	if dk == 0 {
		goto v
	}
	L = aq
	as = aX
w:
	dm = m.G1
	bT = 0
	if base.B2i32(dm == bT)|base.B2i32(k == bT) != 0 {
		goto x
	}
	aY = as
y:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	a0 = aY
	at = ar
A:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	bW = K
C:
	a1 = bW
	ad = L
	ae = a0
	au = at
h:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	b0 = R
	a2 = a1
	a3 = ac
	ax = au
	a4 = S
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	b3 = j
	d = b0
	e = ax
	b4 = a4
	n = P
G:
	o = b3
	b5 = a2
	b6 = ad
	b7 = a3
	b8 = ae
	f = b4
	l = ab
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = m.G1
	if dz == 0 {
		goto I
	}
	ay = b5
	az = b6
	a7 = b7
	aA = b8
J:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
	cc = ay
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	aB = cc
	aC = az
	aD = a7
	aE = aA
N:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
	cg = aB
P:
	dO = m.G1
	if dO == 0 {
		goto Q
	}
	aF = cg
	aG = aC
	ba = aD
	aH = aE
R:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	ck = aF
T:
	dV = m.G1
	if dV == 0 {
		goto U
	}
	aI = ck
	aJ = aG
	aK = ba
	aL = aH
V:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(k == 5) != 0 {
		goto W
	}
	co = aI
X:
	d2 = m.G1
	if d2 == 0 {
		goto Y
	}
	aM = co
	aN = aJ
	bd = aK
	aO = aL
Z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(k == 6) != 0 {
		goto aa
	}
	cs = aM
ab:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	aP = cs
	T = aN
	al = bd
	U = aO
ad:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(k == 7) != 0 {
		goto ae
	}
af:
	eg = m.G1
	if eg == 0 {
		goto ag
	}
	bf = o
	bg = aP
	bh = f
	bi = l
ah:
	eh = m.G1
	if eh == 0 {
		bs = bf
		bt = d
		bu = bg
		bv = T
		bw = al
		bx = U
		by = e
		bz = bh
		bA = bi
		aS = n
		goto i
	}
	aR = bf
	bj = d
	bk = bg
	bl = T
	bm = al
	bn = U
	bo = e
	bp = bh
	bq = bi
	br = n
j:
	ei = m.G1
	if ei == 0 {
		goto ai
	}
	cB = br
aj:
	bs = aR
	bt = bj
	bu = bk
	bv = bl
	bw = bm
	bx = bn
	by = bo
	bz = bp
	bA = bq
	aS = cB
i:
	em = m.G1
	if em == 0 {
		goto ak
	}
	cC = bs
	bB = bt
	cD = bu
	cE = bv
	cF = bw
	cG = bx
	cH = by
	cI = bz
	cJ = bA
	cK = aS
al:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(k == 8) != 0 {
		goto am
	}
an:
	eS = m.G1
	if eS == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 48
	cV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = cW
	aU = c7
	bF = cX
	V = cY
	W = cZ
	bG = c0
	X = c1
	Y = c2
	bH = c3
	bI = c4
	am = c5
	P = c6
	goto l
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = J
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = I
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 48
	m.StepsLeft = c
	return 0
m:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	k = de
	goto n
o:
	bJ = m.G0
	aV = bJ - 16
	m.G0 = aV
	dg = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(dg+68)))
	an = base.B2i32(bK == 0)
	ao = bJ
	b = aV
	Z = aV
	Q = bK
	goto p
q:
	if an != 0 {
		aR = j
		bj = an
		bk = ao
		bl = V
		bm = W
		bn = X
		bo = Y
		bp = Z
		bq = am
		br = P
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= uint32(aa) {
		cC = j
		bB = aa
		cD = ao
		cE = V
		cF = W
		cG = X
		cH = Y
		cI = Z
		cJ = am
		cK = P
		goto al
	}
	aW = (aa<<2 + 15) & -16
	ap = b - aW
	m.G0 = ap
	di = base.B2i32(aa == 0)
	if aa == 0 {
		aR = j
		bj = di
		bk = aW
		bl = V
		bm = W
		bn = X
		bo = Y
		bp = Z
		bq = ap
		br = P
		goto j
	}
	bL = ap
	bM = aW
	bN = 0
	bO = Q + 8
	ab = ap
	goto r
t:
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	K = bS
	aq = base.B2i32(bS == 0)
	ar = -1
	goto u
v:
	if aq != 0 {
		a1 = K
		ad = aq
		ae = aX
		au = ar
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	L = dl
	as = b + 8
	goto w
x:
	m.StepsLeft = c - 1
	dn = Fn9322(m, L, K, as)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		z = j
		A = R
		B = K
		C = L
		D = ac
		E = as
		F = ar
		G = S
		H = ab
		I = P
		J = 0
		goto a
	}
	aY = dn
	goto y
z:
	if aY != 0 {
		goto ap
	}
aq:
	bU = L + 12
	dr = *(*int32)(unsafe.Add(a, uint32(bU)))
	a0 = bU
	at = dr
	goto A
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dq = base.B2i32(0 <= aZ)
	if 0 <= aZ {
		a1 = K
		ad = L
		ae = dq
		au = aZ
		goto h
	}
	goto aq
B:
	m.StepsLeft = c - 1
	dt = Fn9325(m, L, K, at)
	a = m.M
	c = m.StepsLeft
	bV = 1
	du = m.G1
	if du == bV {
		z = j
		A = R
		B = K
		C = L
		D = ac
		E = a0
		F = at
		G = S
		H = ab
		I = P
		J = bV
		goto a
	}
	bW = dt
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	bX = S + 24
	bY = R + 4
	av = ac + 1
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	bZ = base.B2i32(uint32(av) < uint32(aw))
	if uint32(av) < uint32(aw) {
		R = bY
		bP = bZ
		bQ = ad
		ac = av
		aX = ae
		bR = aw
		S = bX
		goto s
	}
	b0 = bY
	a2 = bZ
	a3 = av
	ax = aw
	a4 = bX
	goto E
F:
	b1 = 12
	a5 = j + b1
	dx = *(*int32)(unsafe.Add(a, uint32(a5)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dy+b1)))
	if ax == 0 {
		bs = j
		bt = a5
		bu = a2
		bv = ad
		bw = a3
		bx = ae
		by = ax
		bz = a4
		bA = ab
		aS = b2
		goto i
	}
	b3 = 0
	d = a5
	e = b + 13
	b4 = Q + 24
	n = b2
	goto G
I:
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	p = dA + 1
	if uint32(p) < 128 {
		goto ar
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	b9 = int32(uint32(p) >> 8)
	if uint32(p) < 16384 {
		af = b9
		q = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(b9)
	ca = int32(uint32(p) >> 16)
	if uint32(p) < 2097152 {
		af = ca
		q = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ca)
	cb = int32(uint32(p) >> 24)
	if uint32(p) < 268435456 {
		af = cb
		q = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cb)
	af = 0
	q = 4
b:
	a6 = 1
	dB = (af<<(uint(a6)%32) | a6) << (uint(q) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-q+12))) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ay = q + a6
	az = e + (q ^ -1)
	a7 = q
	aA = dD
	goto J
ar:
	af = p
	q = 0
	goto b
K:
	m.StepsLeft = c - 1
	dF = Fn9457(m, aA, az, ay)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		z = o
		A = d
		B = ay
		C = az
		D = a7
		E = aA
		F = e
		G = f
		H = l
		I = n
		J = 2
		goto a
	}
	cc = dF
	goto L
M:
	r = *(*int32)(unsafe.Add(a, uint32(f-20)))
	if uint32(r) < 128 {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	cd = int32(uint32(r) >> 8)
	if uint32(r) < 16384 {
		ag = cd
		N = 1
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(cd)
	ce = int32(uint32(r) >> 16)
	if uint32(r) < 2097152 {
		ag = ce
		N = 2
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ce)
	cf = int32(uint32(r) >> 24)
	if uint32(r) < 268435456 {
		ag = cf
		N = 3
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cf)
	ag = 0
	N = 4
c:
	a8 = 1
	dI = (ag<<(uint(a8)%32) | a8) << (uint(N) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-N+12))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aB = N + a8
	aC = e + (N ^ -1)
	aD = 0
	aE = dK
	goto N
as:
	ag = r
	N = 0
	goto c
O:
	m.StepsLeft = c - 1
	dM = Fn9457(m, aE, aC, aB)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		z = o
		A = d
		B = aB
		C = aC
		D = aD
		E = aE
		F = e
		G = f
		H = l
		I = n
		J = 3
		goto a
	}
	cg = dM
	goto P
Q:
	s = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if uint32(s) < 128 {
		goto at
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	ch = int32(uint32(s) >> 8)
	if uint32(s) < 16384 {
		goto au
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ch)
	ci = int32(uint32(s) >> 16)
	if uint32(s) < 2097152 {
		goto av
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ci)
	cj = int32(uint32(s) >> 24)
	if uint32(s) < 268435456 {
		goto aw
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cj)
	ah = 0
	t = 4
d:
	a9 = 1
	dP = (ah<<(uint(a9)%32) | a9) << (uint(t) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-t+12))) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aF = t + a9
	aG = e + (t ^ -1)
	ba = t
	aH = dR
	goto R
at:
	ah = s
	t = aD
	goto d
au:
	ah = ch
	t = 1
	goto d
av:
	ah = ci
	t = 2
	goto d
aw:
	ah = cj
	t = 3
	goto d
S:
	m.StepsLeft = c - 1
	dT = Fn9457(m, aH, aG, aF)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		z = o
		A = d
		B = aF
		C = aG
		D = ba
		E = aH
		F = e
		G = f
		H = l
		I = n
		J = 4
		goto a
	}
	ck = dT
	goto T
U:
	u = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if uint32(u) < 128 {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(u)
	cl = int32(uint32(u) >> 8)
	if uint32(u) < 16384 {
		ai = cl
		O = 1
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(cl)
	cm = int32(uint32(u) >> 16)
	if uint32(u) < 2097152 {
		ai = cm
		O = 2
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cm)
	cn = int32(uint32(u) >> 24)
	if uint32(u) < 268435456 {
		ai = cn
		O = 3
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cn)
	ai = 0
	O = 4
e:
	bb = 1
	dW = (ai<<(uint(bb)%32) | bb) << (uint(O) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-O+12))) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aI = O + bb
	aJ = e + (O ^ -1)
	aK = 0
	aL = dY
	goto V
ax:
	ai = u
	O = 0
	goto e
W:
	m.StepsLeft = c - 1
	d0 = Fn9457(m, aL, aJ, aI)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		z = o
		A = d
		B = aI
		C = aJ
		D = aK
		E = aL
		F = e
		G = f
		H = l
		I = n
		J = 5
		goto a
	}
	co = d0
	goto X
Y:
	v = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if uint32(v) < 128 {
		goto ay
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(v)
	cp = int32(uint32(v) >> 8)
	if uint32(v) < 16384 {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(cp)
	cq = int32(uint32(v) >> 16)
	if uint32(v) < 2097152 {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cq)
	cr = int32(uint32(v) >> 24)
	if uint32(v) < 268435456 {
		goto aB
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cr)
	aj = 0
	w = 4
f:
	bc = 1
	d3 = (aj<<(uint(bc)%32) | bc) << (uint(w) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-w+12))) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aM = w + bc
	aN = e + (w ^ -1)
	bd = w
	aO = d5
	goto Z
ay:
	aj = v
	w = aK
	goto f
az:
	aj = cp
	w = 1
	goto f
aA:
	aj = cq
	w = 2
	goto f
aB:
	aj = cr
	w = 3
	goto f
aa:
	m.StepsLeft = c - 1
	d7 = Fn9457(m, aO, aN, aM)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		z = o
		A = d
		B = aM
		C = aN
		D = bd
		E = aO
		F = e
		G = f
		H = l
		I = n
		J = 6
		goto a
	}
	cs = d7
	goto ab
ac:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(x) < 128 {
		ak = x
		y = 0
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	ct = int32(uint32(x) >> 8)
	if uint32(x) < 16384 {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ct)
	cu = int32(uint32(x) >> 16)
	if uint32(x) < 2097152 {
		goto aD
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cu)
	cv = int32(uint32(x) >> 24)
	if uint32(x) < 268435456 {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cv)
	ak = 0
	y = 4
g:
	be = 1
	ea = (ak<<(uint(be)%32) | be) << (uint(y) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-y+12))) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	aP = y + be
	T = e + (y ^ -1)
	al = y
	U = ec
	goto ad
aC:
	ak = ct
	y = 1
	goto g
aD:
	ak = cu
	y = 2
	goto g
aE:
	ak = cv
	y = 3
	goto g
ae:
	m.StepsLeft = c - 1
	ee = Fn9457(m, U, T, aP)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		z = o
		A = d
		B = aP
		C = T
		D = al
		E = U
		F = e
		G = f
		H = l
		I = n
		J = 7
		goto a
	}
	goto af
ag:
	cw = f + 24
	cx = l + 4
	aQ = o + 1
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	cz = base.B2i32(uint32(aQ) < uint32(cy))
	if uint32(aQ) < uint32(cy) {
		o = aQ
		b5 = cz
		b6 = T
		b7 = al
		b8 = U
		f = cw
		l = cx
		goto H
	}
	bf = aQ
	bg = cz
	bh = cw
	bi = cx
	goto ah
ai:
	cA = 12
	ej = *(*int32)(unsafe.Add(a, uint32(aR+cA)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek+cA)))
	cB = el
	goto aj
ak:
	m.G0 = b + 16
	m.StepsLeft = c
	return aS
am:
	cL = 0
	eo = m.G1
	if eo == 2 {
		goto aF
	}
	bC = 4
	cN = cL
aG:
	ev = m.G1
	if ev == 2 {
		goto aH
	}
	cO = cL
aI:
	eC = m.G1
	if eC == 0 {
		goto aJ
	}
	bD = bC
	bE = cN
aK:
	eF = m.G1
	cP = 0
	if base.B2i32(eF == cP)|base.B2i32(cO == cP) != 0 {
		goto aL
	}
aM:
	eH = m.G1
	if eH == 0 {
		goto aN
	}
aO:
	eR = m.G1
	if eR == 1 {
		z = cC
		A = bB
		B = cD
		C = cE
		D = cF
		E = cG
		F = cH
		G = cI
		H = cJ
		I = cK
		J = 8
		goto a
	}
	goto an
aF:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(cM)))
	eu = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	bC = et
	cN = eu
	goto aG
aP:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bD
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = bE
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	goto aO
aH:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cO = eB
	goto aI
aJ:
	eD = m.G0
	aT = eD - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = bC
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bB
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = eE
	bE = aT
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn4979(m, bD, 25349411, bE)
	a = m.M
	c = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e3, e4, e5, e6, e7, K, e8, e9, fa, fb, fc, fd, fe, c, d int32
	var G, e, cB, cC, cD, ff, fg, fh, fi, fj, fk, fl, h, fm, fn, cE int32
	var at, t, L, fo, fp, cF, fq, cG, o, cH, H, fr, fs, cI, cJ, au int32
	var ft, cK, fu, fv, av, fw, cL, Y, cM, Z, aw, ax, fx, cN, N, fy int32
	var fz, fA, fB, fC, z, fD, fE, fF, fG, fH, fI, fJ, fK, fL, u, aa int32
	var bq, ay, br, cO, cP, cQ, bs, fM, fN, fO, fP, fQ, fR, fS, bt, fT int32
	var fU, cR, fV, fW, fX, cS, cT, fY, fZ, az, aA, bu, bv, f0, cU, f1 int32
	var f2, cV, f3, cW, f4, f5, cX, f6, f7, f8, aB, bw, bx, by, f9, ga int32
	var cY, gb, cZ, gc, c0, c1, c2, c3, c4, gd, ge, gf, gg, gh, gi, A int32
	var gj, gk, gl, gm, gn, f, T, x, gp, aC, gq, gr, gs, gt, gu, bz int32
	var gv, gw, gx, bA, ab, c5, gy, gz, gA, gB, gC, gD, gE, c6, gF, gG int32
	var c7, c8, c9, da, bB, ac, db, dc, gH, gI, dd, de, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, bC, gR, gS, gT, df, dg, gU, aD, gV, dh, bD, di int32
	var gW, bE, dj, gX, dk, bF, dl, gY, bG, dm, gZ, dn, bH, aE, g0, do int32
	var bI, g1, aF, ad, dp, g2, bJ, dq, g3, dr, ds, g4, bK, dt, g5, du int32
	var bL, g6, dv, dw, g7, g8, bM, aG, dx, dy, dz, bN, bO, aH, dA, g9 int32
	var ha, dB, aI, aJ, dC, hb, dD, bP, hc, dE, dF, hd, bQ, dG, he, dH int32
	var U, bR, hf, aK, hg, hh, hi, hj, hk, ae, hl, hm, hn, ho, hp, O int32
	var I, dI, aL, dJ, hq, hr, hs, ht, hu, hv, hw, aM, hx, hy, dK, aN int32
	var af, hz, dL, ag, dM, bS, bT, hA, dN, dO, hB, aO, aP, hC, dP, hD int32
	var hE, aQ, aR, hF, dQ, hG, hH, hI, dR, bU, bV, hJ, hK, bW, hL, hM int32
	var hN, bX, bY, bZ, b0, hO, hP, hQ, hR, hS, hT, ah, hU, hV, hW, hX int32
	var b1, hY, hZ, aS, h0, h1, h2, i, h3, dS, dT, h4, h5, B, b2, ai int32
	var h6, dU, dV, dW, b3, b4, aT, dX, h7, h8, dY, aU, aV, dZ, h9, d0 int32
	var b5, ia, d1, d2, ib, b6, d3, ic, d4, V, b7, id, aW, ie, ig, ih int32
	var ii, ij, aj, ik, il, im, in, io, P, J, d5, aX, d6, ip, iq, ir int32
	var is, it, iu, iv, aY, iw, ix, d7, aZ, ak, iy, d8, al, d9, b8, b9 int32
	var iz, ea, eb, iA, a0, a1, iB, ec, iC, iD, a2, a3, iE, ed, iF, iG int32
	var iH, ee, ca, cb, iI, iJ, cc, iK, iL, iM, cd, ce, cf, cg, iN, iO int32
	var iP, iQ, iR, iS, am, iT, iU, iV, iW, an, ch, a4, iX, iY, a5, iZ int32
	var i0, i1, j, i2, ef, eg, i3, i4, a6, eh, ei, i5, a7, i6, ao, a8 int32
	var a9, i7, ba, i8, ci, ap, i9, cj, ej, ja, jb, ck, ek, jc, jd, cl int32
	var el, je, jf, em, bb, jg, cm, cn, bc, jh, Q, ji, jj, jk, jl, jm int32
	var C, jn, jo, jp, jq, jr, js, jt, ju, jv, v, aq, co, bd, cp, en int32
	var eo, ep, cq, jw, jx, jy, jz, jA, jB, jC, cr, jD, jE, eq, jF, jG int32
	var jH, er, es, jI, jJ, be, bf, cs, ct, jK, et, jL, jM, eu, jN, ev int32
	var jO, jP, ew, jQ, jR, jS, bg, cu, cv, cw, jT, jU, ex, jV, ey, jW int32
	var ez, eA, eB, eC, eD, jX, jY, jZ, j0, j1, j2, D, j3, j4, j5, j6 int32
	var j7, bh, eE, cx, j8, j9, bi, ka, kb, kc, k, kd, eF, eG, ke, kf int32
	var bj, eH, cy, kg, kh, bk, ki, kj, kk, l, kl, eI, eJ, km, kn, bl int32
	var eK, bm, ko, kp, bn, kq, kr, ks, g, kt, eL, eM, ku, kv, bo, eN int32
	var cz, kw, kx, bp, ky, kz, kA, n, kB, eO, eP, kC, kD, eQ, eR, eS int32
	var kE, eT, E, y, F, kF, kG, ar, W, as, kH, kI, cA, kJ, kK, kL int32
	var w, kM, eU, eV, kN, kO, R, kP, p, q, r, s, kQ, kR, kS, kT int32
	var kU, kV, S, kW, kX, kY int32
	var eW, kZ, k0, eX, k1, k2, eY, k3, k4, eZ, k5, k6, e0, k7, k8, e1 int64
	var k9, la, e2, lb, lc int64
	X = 0
	e3 = m.G1
	if e3 == 2 {
		goto P
	}
	c = l0
	d = l1
	G = l2
	e = l3
	cB = X
	cC = X
	cD = X
Q:
	ff = m.G1
	if ff == 2 {
		goto R
	}
	h = X
S:
	fm = m.G1
	if fm == 0 {
		goto T
	}
	at = cB
	t = cC
	L = cD
U:
	fo = m.G1
	if fo == 0 {
		goto V
	}
	o = at
	cH = X
	H = t
W:
	fr = m.G1
	if fr == 0 {
		goto X
	}
	cJ = cH
	au = H
Y:
	ft = m.G1
	if ft == 0 {
		goto Z
	}
	av = au
aa:
	fw = m.G1
	if fw == 0 {
		goto ab
	}
	Z = d
	aw = o
	ax = av
ac:
	fx = m.G1
	cN = 0
	if base.B2i32(fx == cN)|base.B2i32(h == cN) != 0 {
		goto ad
	}
ae:
	gn = m.G1
	if gn == 0 {
		ar = Z
		W = aw
		as = ax
		goto d
	}
	f = Z
	T = aw
	x = ax
e:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
	aD = T
ag:
	gV = m.G1
	if gV == 0 {
		goto ah
	}
	aE = aD
ai:
	g0 = m.G1
	if g0 == 0 {
		goto aj
	}
	bR = aE
ak:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(h == 2) != 0 {
		goto al
	}
am:
	b1 = bR
m:
	hY = m.G1
	if hY == 0 {
		goto an
	}
	aS = b1
ao:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(h == 3) != 0 {
		goto ap
	}
	i = aS
aq:
	h3 = m.G1
	if h3 == 0 {
		goto ar
	}
	B = f
	b2 = i
	ai = x
n:
	h6 = m.G1
	if h6 == 0 {
		goto as
	}
	b7 = b2
at:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(h == 4) != 0 {
		goto au
	}
av:
	an = B
	ch = b7
	a4 = ai
o:
	iX = m.G1
	if iX == 0 {
		goto aw
	}
	a5 = ch
ax:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
	j = a5
az:
	i2 = m.G1
	if i2 == 0 {
		goto aA
	}
	a6 = an
	eh = j
	ei = a4
aB:
	i5 = m.G1
	if i5 == 0 {
		goto aC
	}
	ao = a6
	a8 = eh
	a9 = ei
aD:
	i7 = m.G1
	if i7 == 0 {
		goto aE
	}
	bc = ao
aF:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(h == 6) != 0 {
		goto aG
	}
aH:
	j7 = m.G1
	if j7 == 0 {
		ar = bc
		W = a8
		as = a9
		goto d
	}
	bh = bc
	eE = a8
	cx = a9
aI:
	j8 = m.G1
	if j8 == 0 {
		goto aJ
	}
	bi = eE
aK:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(h == 7) != 0 {
		goto aL
	}
	k = bi
aM:
	kd = m.G1
	if kd == 0 {
		goto aN
	}
	bj = bh
	eH = k
	cy = cx
aO:
	kg = m.G1
	if kg == 0 {
		goto aP
	}
	bk = eH
aQ:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(h == 8) != 0 {
		goto aR
	}
	l = bk
aS:
	kl = m.G1
	if kl == 0 {
		goto aT
	}
	bl = bj
	eK = l
	bm = cy
aU:
	ko = m.G1
	if ko == 0 {
		goto aV
	}
	bn = eK
aW:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 9) != 0 {
		goto aX
	}
	g = bn
aY:
	kt = m.G1
	if kt == 0 {
		goto aZ
	}
	bo = bl
	eN = g
	cz = bm
a0:
	kw = m.G1
	if kw == 0 {
		goto a1
	}
	bp = eN
a2:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(h == 10) != 0 {
		goto a3
	}
	n = bp
a4:
	kB = m.G1
	if kB == 0 {
		goto a5
	}
	eQ = bo
	eR = n
	eS = cz
a6:
	kE = m.G1
	if kE != 0 {
		goto a7
	}
	eT = 25239702
a8:
	E = eQ
	y = eT
	F = eS
b:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(h == 11) != 0 {
		goto a9
	}
ba:
	ar = E
	W = y
	as = F
d:
	kH = m.G1
	if kH == 0 {
		goto bb
	}
	cA = ar
bc:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(h == 12) != 0 {
		goto bd
	}
	w = W
be:
	kM = m.G1
	if kM == 0 {
		goto bf
	}
bg:
	R = w
c:
	kP = m.G1
	if kP == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 28
	e7 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	e9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(K)+24))
	c = e8
	d = e9
	G = fa
	e = fb
	cB = fc
	cC = fd
	cD = fe
	goto Q
a:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = s
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = L
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 28
	m.StepsLeft = b
	return 0
R:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	h = fl
	goto S
T:
	fn = m.G0
	cE = fn - 32
	m.G0 = cE
	at = 25253026
	t = d - 288
	L = cE
	goto U
V:
	switch t {
	case 0:
		E = d
		y = at
		F = t
		goto b
	case 1:
		eQ = d
		eR = at
		eS = t
		goto a6
	case 2:
		goto bi
	case 3:
		goto bj
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bk
	case 16:
		goto bl
	case 17:
		goto bm
	case 18:
		goto bn
	default:
	}
	fp = base.B2i32(d == 0)
	if d == 0 {
		ar = d
		W = fp
		as = t
		goto d
	}
bk:
	cF = d & 14
	fq = base.B2i32(174 < uint32(d))
	if 174 < uint32(d) {
		goto bo
	}
	cG = -1
bp:
	o = cF
	cH = fq
	H = cG
	goto W
bn:
	E = d
	y = 25302453
	F = t
	goto b
bl:
	E = d
	y = 25302539
	F = t
	goto b
bm:
	E = d
	y = 25302628
	F = t
	goto b
bj:
	E = d
	y = 25262471
	F = t
	goto b
bi:
	E = d
	y = 25256179
	F = t
	goto b
bo:
	cG = int32(uint32(cF) >> 1)
	goto bp
X:
	switch H {
	case 0:
	case 1:
		bj = d
		eH = o
		cy = H
		goto aO
	default:
		ao = d
		a8 = o
		a9 = H
		goto aD
	case 3:
		bh = d
		eE = o
		cx = H
		goto aI
	case 5:
		a6 = d
		eh = o
		ei = H
		goto aB
	case 6:
		bo = d
		eN = o
		cz = H
		goto a0
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+128)))
	cI = *(*int32)(unsafe.Add(a, uint32(fs+4)))
	cJ = base.B2i32(uint32(cI) < 2)
	au = cI
	goto Y
Z:
	if cJ != 0 {
		B = d
		b2 = o
		ai = au
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(au+12)))
	fu = base.B2i32(cK == 0)
	if cK == 0 {
		B = d
		b2 = o
		ai = fu
		goto n
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+216)))
	av = base.B2i32(fv <= 0)
	goto aa
ab:
	if av != 0 {
		f = d
		T = o
		x = av
		goto e
	}
	cL = base.B2i32(uint32(d) < 3904)
	if uint32(d) < 3904 {
		f = d
		T = o
		x = cL
		goto e
	}
	if o != 0 {
		f = d
		T = o
		x = cL
		goto e
	}
	Y = int32(uint32(d)>>4) - 243
	cM = base.B2i32(9 < uint32(Y))
	if 9 < uint32(Y) {
		f = d
		T = Y
		x = cM
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = Y
	Z = L + 16
	aw = Y
	ax = cM
	goto ac
ad:
	N = 0
	fy = m.G1
	if fy == 2 {
		goto bq
	}
	u = c
	aa = N
	bq = 25293996
	ay = Z
	br = N
	cO = N
	cP = N
	cQ = N
	bs = N
br:
	fM = m.G1
	if fM == 2 {
		goto bs
	}
	bt = N
bt:
	fT = m.G1
	if fT == 0 {
		goto bu
	}
	az = aa
	aA = cO
	bu = cP
	bv = cQ
bv:
	f0 = m.G1
	cU = 0
	if base.B2i32(f0 == cU)|base.B2i32(bt == cU) != 0 {
		goto bw
	}
	cV = az
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	aB = u
	bw = cV
	bx = br
	by = bs
bz:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(bt == 1) != 0 {
		goto bA
	}
	cZ = aB
bB:
	gc = m.G1
	if gc == 0 {
		goto bC
	}
p:
	gm = m.G1
	if gm == 1 {
		p = Z
		q = aw
		r = ax
		s = 0
		goto a
	}
	goto ae
bq:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 36
	fC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(z)))
	fE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	u = fD
	aa = fL
	bq = fE
	ay = fF
	br = fG
	cO = fH
	cP = fI
	cQ = fJ
	bs = fK
	goto br
q:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = c4
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bu
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = c3
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 36
	goto p
bs:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bt = fS
	goto bt
bu:
	fU = m.G0
	cR = fU - 16
	m.G0 = cR
	if aa != 0 {
		goto bD
	}
	fW = *(*int32)(unsafe.Add(a, uint32(u+40)))
	fX = *(*int32)(unsafe.Add(a, uint32(u+36)))
	cS = fW - fX
	cT = u + 144
bE:
	fY = *(*int32)(unsafe.Add(a, uint32(cT)))
	fZ = *(*int32)(unsafe.Add(a, uint32(u+180)))
	az = fZ
	aA = cR
	bu = cS
	bv = fY
	goto bv
bD:
	fV = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	cS = fV
	cT = aa + 8
	goto bE
bw:
	m.StepsLeft = b - 1
	f1 = Fn6218(m, az)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		c0 = u
		c1 = az
		c2 = br
		c3 = bs
		c4 = 0
		goto q
	}
	cV = f1
	goto bx
by:
	cW = u + 240
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	f5 = f4 | 4096
	*(*uint16)(unsafe.Add(a, uint32(cW))) = uint16(f5)
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ay
	cX = u + 260
	f6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	f7 = *(*int32)(unsafe.Add(a, uint32(u+152)))
	f8 = *(*int32)(unsafe.Add(a, uint32(u+156)))
	aB = f8
	bw = cX
	bx = f6
	by = f7
	goto bz
bA:
	m.StepsLeft = b - 1
	ga = Fn4978(m, bx, by, bv, bu, aB, bq, ay)
	a = m.M
	b = m.StepsLeft
	cY = 1
	gb = m.G1
	if gb == cY {
		c0 = aB
		c1 = bw
		c2 = bx
		c3 = by
		c4 = cY
		goto q
	}
	cZ = ga
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cZ
	m.G0 = aA + 16
	goto p
af:
	aC = 0
	gq = m.G1
	if gq == 2 {
		goto bF
	}
	bA = c
	ab = f
	c5 = aC
bG:
	gy = m.G1
	if gy == 2 {
		goto bH
	}
	c6 = aC
bI:
	gF = m.G1
	if gF == 0 {
		goto bJ
	}
	bB = ab
	ac = c5
	db = aC
	dc = aC
bK:
	gH = m.G1
	if gH == 0 {
		goto bL
	}
bM:
	gI = m.G1
	dd = 0
	if base.B2i32(gI == dd)|base.B2i32(c6 == dd) != 0 {
		goto bN
	}
r:
	gK = m.G1
	if gK == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dg = 1
	gU = m.G1
	if gU == dg {
		p = f
		q = T
		r = x
		s = dg
		goto a
	}
	aD = df
	goto ag
bF:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bz)))
	gw = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = gv
	ab = gw
	c5 = gx
	goto bG
bP:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = de
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bA
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ac
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	df = 0
	goto s
bH:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	c6 = gE
	goto bI
bJ:
	gG = m.G0
	c7 = gG - 16
	m.G0 = c7
	c8 = 0
	c9 = int32(uint32(ab)>>4) - 243
	da = base.B2i32(ab&14 == c8) & base.B2i32(3903 < uint32(ab)) & base.B2i32(uint32(c9) < 10)
	bB = da
	ac = c7
	db = base.B2i32(da == c8)
	dc = c9
	goto bK
bL:
	if db != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dc
	goto bM
bN:
	de = 0
	m.StepsLeft = b - 1
	Fn7734(m, bA, de, 25216384, ac)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto bP
	}
	goto r
bO:
	m.G0 = ac + 16
	df = bB
	goto s
ah:
	if aD != 0 {
		ar = f
		W = aD
		as = x
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+128)))
	bD = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(bD) < 2 {
		goto t
	}
	di = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if di <= 0 {
		goto t
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = gW
	dj = di
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if f == gX {
		goto bR
	}
	dk = dj - 1
	if dk != 0 {
		bE = bE + 4
		dj = dk
		goto bQ
	}
t:
	bF = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	if uint32(bF) < 2 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if dl <= 0 {
		goto u
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = gY
	dm = dl
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if f == gZ {
		goto bT
	}
	dn = dm - 1
	if dn != 0 {
		bG = bG + 4
		dm = dn
		goto bS
	}
u:
	bH = 0
v:
	aE = bH
	goto ai
bR:
	bH = 1
	goto v
bT:
	bH = 1
	goto v
aj:
	if aE != 0 {
		b1 = aE
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+128)))
	bI = *(*int32)(unsafe.Add(a, uint32(do+4)))
	if 2 <= uint32(bI) {
		goto bU
	}
	dv = bI
bV:
	dw = 0
	if dv != 1 {
		bM = dw
		goto f
	}
	if uint32(f) < 3904 {
		goto w
	}
	if f&14 != 0 {
		goto w
	}
	if 4294967285 < uint32(int32(uint32(f)>>4)-253) {
		bM = dw
		goto f
	}
w:
	g7 = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	g8 = Fn6695(m, f, g7)
	a = m.M
	b = m.StepsLeft
	aG = g8
x:
	if aG != 0 {
		b1 = aG
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+128)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	if dz == 0 {
		dB = dy
		goto y
	}
	bN = dy
	bO = dz
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	if 2 <= uint32(aH) {
		goto bX
	}
	if aH != 1 {
		aI = bN
		aJ = bO
		goto z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	ha = Fn6696(m, f, g9)
	a = m.M
	b = m.StepsLeft
	U = ha
g:
	if U != 0 {
		an = f
		ch = U
		a4 = x
		goto o
	}
	bR = U
	goto ak
f:
	aG = bM
	goto x
bY:
	bM = 1
	goto f
bU:
	g1 = *(*int32)(unsafe.Add(a, uint32(do)))
	aF = bI
	ad = g1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) < 2 {
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if dp <= 0 {
		goto A
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	bJ = g2
	dq = dp
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if f == g3 {
		goto b1
	}
	dr = dq - 1
	if dr != 0 {
		bJ = bJ + 4
		dq = dr
		goto b0
	}
A:
	ds = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if 0 < ds {
		goto b2
	}
b3:
	bL = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if 1 < uint32(bL) {
		aF = bL
		ad = g6
		goto bZ
	}
	dv = bL
	goto bV
b1:
	aG = 1
	goto x
b2:
	g4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	bK = 0
	dt = ds
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bK+g4)))
	if g5 == f {
		goto bY
	}
	du = dt - 1
	if du != 0 {
		bK = bK + 4
		dt = du
		goto b4
	}
	goto b3
z:
	if uint32(aI) < 2 {
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if dC <= 0 {
		goto B
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aI)))
	dD = dC
	bP = hb
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if f == hc {
		goto b6
	}
	dE = dD - 1
	if dE != 0 {
		dD = dE
		bP = bP + 4
		goto b5
	}
B:
	if uint32(aJ) < 2 {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if dF <= 0 {
		goto C
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bQ = hd
	dG = dF
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if f == he {
		goto b8
	}
	dH = dG - 1
	if dH != 0 {
		bQ = bQ + 4
		dG = dH
		goto b7
	}
C:
	U = 0
	goto g
y:
	aI = dB
	aJ = 0
	goto z
bX:
	dA = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	if aH != 0 {
		bN = dA
		bO = aH
		goto bW
	}
	dB = dA
	goto y
b6:
	U = 1
	goto g
b8:
	U = 1
	goto g
al:
	aK = 0
	hg = m.G1
	if hg == 2 {
		goto b9
	}
	O = c
	I = f
	dI = aK
	aL = aK
	dJ = aK
ca:
	hq = m.G1
	if hq == 2 {
		goto cb
	}
	aM = aK
cc:
	hx = m.G1
	if hx == 0 {
		goto cd
	}
	aN = dI
	af = dJ
ce:
	hz = m.G1
	if hz == 0 {
		goto cf
	}
	bS = aN
	bT = aL
cg:
	hA = m.G1
	dN = 0
	if base.B2i32(hA == dN)|base.B2i32(aM == dN) != 0 {
		goto ch
	}
ci:
	aO = bS
	aP = bT
h:
	hC = m.G1
	if hC == 0 {
		goto cj
	}
	aQ = aO
	aR = aP
ck:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(aM == 1) != 0 {
		goto cl
	}
cm:
	hH = m.G1
	if hH == 0 {
		goto cn
	}
	bU = I
	bV = aQ
co:
	hJ = m.G1
	if hJ == 0 {
		goto cp
	}
	bW = bV
cq:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(aM == 2) != 0 {
		goto cr
	}
D:
	hN = m.G1
	if hN == 0 {
		goto cs
	}
E:
	hX = m.G1
	if hX == 1 {
		p = f
		q = bR
		r = x
		s = 2
		goto a
	}
	goto am
b9:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 20
	hk = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(ae)))
	hm = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	O = hl
	I = hm
	dI = hn
	aL = hp
	dJ = ho
	goto ca
i:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = b0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bZ
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 20
	goto E
cb:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	aM = hw
	goto cc
cd:
	hy = m.G0
	dK = hy - 16
	m.G0 = dK
	aN = base.B2i32(uint32(I) < 3904)
	af = dK
	goto ce
cf:
	if aN != 0 {
		aO = aN
		aP = aL
		goto h
	}
	dL = I & 14
	if dL != 0 {
		aO = dL
		aP = aL
		goto h
	}
	ag = int32(uint32(I)>>4) - 243
	dM = base.B2i32(9 < uint32(ag))
	if 9 < uint32(ag) {
		aO = ag
		aP = dM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	bS = ag
	bT = dM
	goto cg
ch:
	dO = 0
	m.StepsLeft = b - 1
	Fn7734(m, O, dO, 25216384, af)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		bX = I
		bY = bS
		bZ = bT
		b0 = dO
		goto i
	}
	goto ci
cj:
	dP = O + 128
	hD = *(*int32)(unsafe.Add(a, uint32(dP)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD+4)))
	aQ = dP
	aR = hE
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn7862(m, O, 15527, 25194218, aR, I)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	hG = m.G1
	if hG == dQ {
		bX = I
		bY = aQ
		bZ = aR
		b0 = dQ
		goto i
	}
	goto cm
cn:
	hI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(hI+8)))
	bU = dR
	bV = base.B2i32(dR == 0)
	goto co
cp:
	if bV != 0 {
		goto D
	}
	hK = *(*int32)(unsafe.Add(a, uint32(O+144)))
	bW = hK
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn7862(m, O, 15529, 25288261, bU, bW)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		bX = bU
		bY = bW
		bZ = aR
		b0 = 2
		goto i
	}
	goto D
cs:
	m.G0 = af + 16
	goto E
an:
	hZ = *(*int32)(unsafe.Add(a, uint32(c+204)))
	aS = hZ
	goto ao
ap:
	m.StepsLeft = b - 1
	h1 = Fn7305(m, aS, 26, 32, 4)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		p = f
		q = aS
		r = x
		s = 3
		goto a
	}
	i = h1
	goto aq
ar:
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = eW
	*(*int64)(unsafe.Add(a, uint32(i+12))) = eW
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 6656
	kZ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = k0
	*(*int32)(unsafe.Add(a, uint32(i+28))) = G
	*(*int32)(unsafe.Add(a, uint32(i+24))) = f
	dS = c + 208
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = dT
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(i)))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h4&32767 | h5<<15
	R = i
	goto c
as:
	dU = *(*int32)(unsafe.Add(a, uint32(c+128)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	if dW == 0 {
		dY = dV
		goto F
	}
	b3 = dV
	b4 = dW
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	if 2 <= uint32(aT) {
		goto cu
	}
	if aT != 1 {
		aU = b3
		aV = b4
		goto G
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	h8 = Fn6696(m, B, h7)
	a = m.M
	b = m.StepsLeft
	V = h8
j:
	if V != 0 {
		an = B
		ch = V
		a4 = ai
		goto o
	}
	b7 = V
	goto at
G:
	if uint32(aU) < 2 {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if dZ <= 0 {
		goto H
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	d0 = dZ
	b5 = h9
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b5)))
	if B == ia {
		goto cw
	}
	d1 = d0 - 1
	if d1 != 0 {
		d0 = d1
		b5 = b5 + 4
		goto cv
	}
H:
	if uint32(aV) < 2 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if d2 <= 0 {
		goto I
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aV)))
	b6 = ib
	d3 = d2
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b6)))
	if B == ic {
		goto cy
	}
	d4 = d3 - 1
	if d4 != 0 {
		b6 = b6 + 4
		d3 = d4
		goto cx
	}
I:
	V = 0
	goto j
F:
	aU = dY
	aV = 0
	goto G
cu:
	dX = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	if aT != 0 {
		b3 = dX
		b4 = aT
		goto ct
	}
	dY = dX
	goto F
cw:
	V = 1
	goto j
cy:
	V = 1
	goto j
au:
	aW = 0
	ie = m.G1
	if ie == 2 {
		goto cz
	}
	P = c
	J = B
	d5 = aW
	aX = aW
	d6 = aW
cA:
	ip = m.G1
	if ip == 2 {
		goto cB
	}
	aY = aW
cC:
	iw = m.G1
	if iw == 0 {
		goto cD
	}
	aZ = d5
	ak = d6
cE:
	iy = m.G1
	if iy == 0 {
		goto cF
	}
	b8 = aZ
	b9 = aX
cG:
	iz = m.G1
	ea = 0
	if base.B2i32(iz == ea)|base.B2i32(aY == ea) != 0 {
		goto cH
	}
cI:
	a0 = b8
	a1 = b9
k:
	iB = m.G1
	if iB == 0 {
		goto cJ
	}
	a2 = a0
	a3 = a1
cK:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(aY == 1) != 0 {
		goto cL
	}
cM:
	iG = m.G1
	if iG == 0 {
		goto cN
	}
	ca = J
	cb = a2
cO:
	iI = m.G1
	if iI == 0 {
		goto cP
	}
	cc = cb
cQ:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(aY == 2) != 0 {
		goto cR
	}
J:
	iM = m.G1
	if iM == 0 {
		goto cS
	}
K:
	iW = m.G1
	if iW == 1 {
		p = B
		q = b7
		r = ai
		s = 4
		goto a
	}
	goto av
cz:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 20
	ij = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(aj)))
	il = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	im = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	io = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	P = ik
	J = il
	d5 = im
	aX = io
	d6 = in
	goto cA
l:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = cg
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(am))) = P
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cf
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 20
	goto K
cB:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	aY = iv
	goto cC
cD:
	ix = m.G0
	d7 = ix - 16
	m.G0 = d7
	aZ = base.B2i32(uint32(J) < 3904)
	ak = d7
	goto cE
cF:
	if aZ != 0 {
		a0 = aZ
		a1 = aX
		goto k
	}
	d8 = J & 14
	if d8 != 0 {
		a0 = d8
		a1 = aX
		goto k
	}
	al = int32(uint32(J)>>4) - 243
	d9 = base.B2i32(9 < uint32(al))
	if 9 < uint32(al) {
		a0 = al
		a1 = d9
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	b8 = al
	b9 = d9
	goto cG
cH:
	eb = 0
	m.StepsLeft = b - 1
	Fn7734(m, P, eb, 25216384, ak)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		cd = J
		ce = b8
		cf = b9
		cg = eb
		goto l
	}
	goto cI
cJ:
	ec = P + 128
	iC = *(*int32)(unsafe.Add(a, uint32(ec)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+4)))
	a2 = ec
	a3 = iD
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn7862(m, P, 15527, 25194218, a3, J)
	a = m.M
	b = m.StepsLeft
	ed = 1
	iF = m.G1
	if iF == ed {
		cd = J
		ce = a2
		cf = a3
		cg = ed
		goto l
	}
	goto cM
cN:
	iH = *(*int32)(unsafe.Add(a, uint32(a2)))
	ee = *(*int32)(unsafe.Add(a, uint32(iH+8)))
	ca = ee
	cb = base.B2i32(ee == 0)
	goto cO
cP:
	if cb != 0 {
		goto J
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(P+144)))
	cc = iJ
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn7862(m, P, 15529, 25288261, ca, cc)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		cd = ca
		ce = cc
		cf = a3
		cg = 2
		goto l
	}
	goto J
cS:
	m.G0 = ak + 16
	goto K
aw:
	iY = *(*int32)(unsafe.Add(a, uint32(c+204)))
	a5 = iY
	goto ax
ay:
	m.StepsLeft = b - 1
	i0 = Fn7305(m, a5, 25, 32, 4)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		p = an
		q = a5
		r = a4
		s = 5
		goto a
	}
	j = i0
	goto az
aA:
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = eX
	*(*int64)(unsafe.Add(a, uint32(j+12))) = eX
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 6400
	k1 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = k2
	*(*int32)(unsafe.Add(a, uint32(j+28))) = G
	*(*int32)(unsafe.Add(a, uint32(j+24))) = an
	ef = c + 208
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = eg
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(j)))
	i4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i3&32767 | i4<<15
	R = j
	goto c
aC:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+224)))
	i6 = base.B2i32(a7&8 == 0)
	if a7&8 == 0 {
		bl = a6
		eK = i6
		bm = a7
		goto aU
	}
	E = a6
	y = 25179979
	F = a7
	goto b
aE:
	ba = 0
	i8 = m.G0
	ci = i8 - 16
	if 174 < uint32(ao) {
		goto cT
	}
	ap = ao
cU:
	if ap == 0 {
		cm = ba
		goto L
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(i9) <= uint32(ap) {
		cm = ba
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cj
	ej = cj + 20
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cj+16))))
	if ja&1 == 0 {
		goto cV
	}
	ck = ej
cW:
	ek = int32(uint32(ap) >> 9)
	jc = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(jc) <= uint32(ek) {
		bb = ba
		goto M
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(jd+ek<<2)))
	if cl == 0 {
		bb = ba
		goto M
	}
	el = cl + 20
	je = int32(*(*uint8)(unsafe.Add(a, uint32(cl+16))))
	if je&1 == 0 {
		goto cX
	}
	em = el
cY:
	bb = em + ap&511<<3 + 8
M:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ci + 12
	if bb == 0 {
		goto cZ
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	cm = jg
L:
	cn = cm
c0:
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	bc = cn
	goto aF
cT:
	ap = int32(uint32(ao) >> 4)
	goto cU
cV:
	jb = *(*int32)(unsafe.Add(a, uint32(ej)))
	ck = jb
	goto cW
cX:
	jf = *(*int32)(unsafe.Add(a, uint32(el)))
	em = jf
	goto cY
cZ:
	cn = 0
	goto c0
aG:
	Q = 0
	ji = m.G1
	if ji == 2 {
		goto c1
	}
	v = c
	aq = Q
	co = 25185031
	bd = L
	cp = Q
	en = Q
	eo = Q
	ep = Q
	cq = Q
c2:
	jw = m.G1
	if jw == 2 {
		goto c3
	}
	cr = Q
c4:
	jD = m.G1
	if jD == 0 {
		goto c5
	}
	be = aq
	bf = en
	cs = eo
	ct = ep
c6:
	jK = m.G1
	et = 0
	if base.B2i32(jK == et)|base.B2i32(cr == et) != 0 {
		goto c7
	}
	eu = be
c8:
	jN = m.G1
	if jN == 0 {
		goto c9
	}
	bg = v
	cu = eu
	cv = cp
	cw = cq
da:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(cr == 1) != 0 {
		goto db
	}
	ey = bg
dc:
	jW = m.G1
	if jW == 0 {
		goto dd
	}
N:
	j6 = m.G1
	if j6 == 1 {
		p = bc
		q = a8
		r = a9
		s = 6
		goto a
	}
	goto aH
c1:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 36
	jm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(C)))
	jo = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(C)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(C)+20))
	js = *(*int32)(unsafe.Add(a, uint32(C)+24))
	jt = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ju = *(*int32)(unsafe.Add(a, uint32(C)+32))
	jv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = jn
	aq = jv
	co = jo
	bd = jp
	cp = jq
	en = jr
	eo = js
	ep = jt
	cq = ju
	goto c2
O:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = eD
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ez
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = eB
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = ct
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = eC
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 36
	goto N
c3:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	cr = jC
	goto c4
c5:
	jE = m.G0
	eq = jE - 16
	m.G0 = eq
	if aq != 0 {
		goto de
	}
	jG = *(*int32)(unsafe.Add(a, uint32(v+40)))
	jH = *(*int32)(unsafe.Add(a, uint32(v+36)))
	er = jG - jH
	es = v + 144
df:
	jI = *(*int32)(unsafe.Add(a, uint32(es)))
	jJ = *(*int32)(unsafe.Add(a, uint32(v+180)))
	be = jJ
	bf = eq
	cs = er
	ct = jI
	goto c6
de:
	jF = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	er = jF
	es = aq + 8
	goto df
c7:
	m.StepsLeft = b - 1
	jL = Fn6218(m, be)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		ez = v
		eA = be
		eB = cp
		eC = cq
		eD = 0
		goto O
	}
	eu = jL
	goto c8
c9:
	ev = v + 240
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(ev))))
	jP = jO | 4096
	*(*uint16)(unsafe.Add(a, uint32(ev))) = uint16(jP)
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bd
	ew = v + 260
	jQ = *(*int32)(unsafe.Add(a, uint32(ew)))
	jR = *(*int32)(unsafe.Add(a, uint32(v+152)))
	jS = *(*int32)(unsafe.Add(a, uint32(v+156)))
	bg = jS
	cu = ew
	cv = jQ
	cw = jR
	goto da
db:
	m.StepsLeft = b - 1
	jU = Fn4978(m, cv, cw, ct, cs, bg, co, bd)
	a = m.M
	b = m.StepsLeft
	ex = 1
	jV = m.G1
	if jV == ex {
		ez = bg
		eA = cu
		eB = cv
		eC = cw
		eD = ex
		goto O
	}
	ey = jU
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(cu))) = ey
	m.G0 = bf + 16
	goto N
aJ:
	j9 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bi = j9
	goto aK
aL:
	m.StepsLeft = b - 1
	kb = Fn7305(m, bi, 27, 32, 4)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		p = bh
		q = bi
		r = cx
		s = 7
		goto a
	}
	k = kb
	goto aM
aN:
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = eY
	*(*int64)(unsafe.Add(a, uint32(k+12))) = eY
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 6912
	k3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k+12))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(k+4))) = k4
	*(*int32)(unsafe.Add(a, uint32(k+28))) = G
	*(*int32)(unsafe.Add(a, uint32(k+24))) = bh
	eF = c + 208
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = eG
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG + 1
	ke = *(*int32)(unsafe.Add(a, uint32(k)))
	kf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ke&32767 | kf<<15
	R = k
	goto c
aP:
	kh = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bk = kh
	goto aQ
aR:
	m.StepsLeft = b - 1
	kj = Fn7305(m, bk, 28, 32, 4)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		p = bj
		q = bk
		r = cy
		s = 8
		goto a
	}
	l = kj
	goto aS
aT:
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(l+4))) = eZ
	*(*int64)(unsafe.Add(a, uint32(l+12))) = eZ
	*(*int32)(unsafe.Add(a, uint32(l+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = 7168
	k5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l+12))) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l+4))) = k6
	*(*int32)(unsafe.Add(a, uint32(l+28))) = G
	*(*int32)(unsafe.Add(a, uint32(l+24))) = bj
	eI = c + 208
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ + 1
	km = *(*int32)(unsafe.Add(a, uint32(l)))
	kn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l))) = km&32767 | kn<<15
	R = l
	goto c
aV:
	kp = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bn = kp
	goto aW
aX:
	m.StepsLeft = b - 1
	kr = Fn7305(m, bn, 29, 40, 4)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		p = bl
		q = bn
		r = bm
		s = 9
		goto a
	}
	g = kr
	goto aY
aZ:
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = e0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = e0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 7424
	k7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = k8
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(bm)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+28))) = G
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bl
	eL = c + 208
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = eM
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM + 1
	ku = *(*int32)(unsafe.Add(a, uint32(g)))
	kv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ku&32767 | kv<<15
	R = g
	goto c
a1:
	kx = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bp = kx
	goto a2
a3:
	m.StepsLeft = b - 1
	kz = Fn7305(m, bp, 30, 32, 4)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		p = bo
		q = bp
		r = cz
		s = 10
		goto a
	}
	n = kz
	goto a4
a5:
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = e1
	*(*int64)(unsafe.Add(a, uint32(n+12))) = e1
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = 7680
	k9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n+12))) = k9
	la = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n+4))) = la
	*(*int32)(unsafe.Add(a, uint32(n+28))) = G
	*(*int32)(unsafe.Add(a, uint32(n+24))) = bo
	eO = c + 208
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = eP
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP + 1
	kC = *(*int32)(unsafe.Add(a, uint32(n)))
	kD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(n))) = kC&32767 | kD<<15
	R = n
	goto c
a7:
	eT = eR
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn7713(m, c, e, y)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		p = E
		q = y
		r = F
		s = 11
		goto a
	}
	goto ba
bb:
	kI = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cA = kI
	goto bc
bd:
	m.StepsLeft = b - 1
	kK = Fn7305(m, cA, 108, 24, 4)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		p = cA
		q = W
		r = as
		s = 12
		goto a
	}
	w = kK
	goto be
bf:
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(w+4))) = e2
	*(*int64)(unsafe.Add(a, uint32(w+12))) = e2
	*(*int32)(unsafe.Add(a, uint32(w+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = 27648
	lb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(w+12))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(w+4))) = lc
	eU = c + 208
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = eV
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV + 1
	kN = *(*int32)(unsafe.Add(a, uint32(w)))
	kO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(w))) = kN&32767 | kO<<15
	goto bg
bh:
	m.G0 = L + 32
	m.StepsLeft = b
	return R
}
func Fn9580(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d0, d1, d2, d3, d4, r, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, G, cq, bs, bt, aN, aO, bu, bv, bw, aP, cr, bx int32
	var aQ, ei, ej, ek, el, em, en, eo, z, ep, cs, ct, by, Z, eq, cu int32
	var er, es, i, et, cv, cw, eu, ev, ao, ew, ex, ab, ey, aR, ez, aS int32
	var eA, cx, aT, eB, bz, ap, cy, cz, cA, cB, bA, cC, cD, cE, bB, cF int32
	var cG, eC, aA, cH, cI, bC, eD, eE, aU, eF, cJ, bD, aV, ac, H, e int32
	var bE, eG, ag, n, cK, cL, cM, ah, cN, eH, cO, l, aB, aq, aa, eI int32
	var cP, ad, eJ, bF, cQ, ar, eK, bG, bH, cR, bI, aC, bJ, eL, eM, cS int32
	var eN, ai, eO, cT, eP, aW, bK, eQ, eR, eS, aX, eT, cU, cV, cW, cX int32
	var I, j, o, k, p, eU, cY, cZ, c0, bL, eV, eW, aY, eX, eY, eZ int32
	var as, bM, bN, aZ, a0, aj, aD, aE, e0, e1, e2, a1, aF, e3, e4, e5 int32
	var s, e6, c1, e7, e8, a2, e9, c2, fa, fb, bO, fc, c3, a3, bP, bQ int32
	var Y, t, fd, ak, c4, c, c5, d, c6, A, fe, c7, J, f, g, ff int32
	var fg, c8, fh, ae, fi, fj, c9, bR, fk, bS, a4, bT, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, bU, da, fu, h, aG, fv, db, fw, fx, fy, af int32
	var fz, fA, a5, fB, fC, fD, a6, fE, dc, a7, aH, aI, fF, bV, fG, fH int32
	var fI, fJ, fK, at, fL, fM, fN, fO, fP, fQ, al, a8, bW, a9, dd, de int32
	var fR, fS, fT, fU, fV, fW, fX, df, fY, fZ, dg, ba, u, f0, dh, di int32
	var f1, dj, bX, bY, bZ, f2, dk, f3, f4, b0, f5, f6, f7, b1, f8, f9 int32
	var ga, gb, gc, gd, ge, au, gf, gg, gh, dl, gi, dm, gj, gk, bb, gl int32
	var bc, gm, dn, bd, gn, b2, av, do, dp, dq, dr, b3, ds, dt, du, b4 int32
	var dv, dw, gp, aJ, dx, aK, be, bf, bg, gq, bh, bi, gr, b5, gs, gt int32
	var gu, gv, gw, aw, gx, gy, gz, gA, gB, gC, am, bj, b6, bk, dy, dz int32
	var gD, gE, gF, gG, gH, gI, gJ, dA, gK, gL, dB, bl, v, gM, dC, dD int32
	var gN, dE, b7, b8, b9, gO, dF, gP, gQ, ca, gR, gS, gT, cb, gU, gV int32
	var gW, gX, gY, gZ, g0, ax, g1, g2, g3, dG, g4, dH, g5, dI, B, C int32
	var D, w, E, F, g6, dJ, dK, cc, cd, ce, cf, aL, g7, dL, dM, dN int32
	var aM, cg, ch, ci, cj, ck, g8, g9, ha, bm, hb, hc, hd, dO, bn, bo int32
	var he, cl, hf, hg, hh, hi, hj, ay, hk, hl, hm, hn, ho, hp, an, bp int32
	var cm, bq, dP, dQ, hq, hr, hs, ht, hu, hv, hw, dR, hx, hy, dS, br int32
	var x, hz, dT, hA, dU, cn, co, dV, hB, dW, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, az, hO, hP, hQ, hR, hS, dX, dY, dZ, cp int32
	var hT, hU, hV, hW, hX, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, hY, hZ, h0, h1, h2, h3, y, h4, h5, h6 int32
	_, _ = hC, hU
	q = 0
	d0 = m.G1
	if d0 == 2 {
		goto t
	}
	G = l0
	cq = q
	bs = q
	bt = q
	aN = q
	aO = q
	bu = q
	bv = q
	bw = q
	aP = q
	cr = q
	bx = q
	aQ = q
u:
	ei = m.G1
	if ei == 2 {
		goto v
	}
	z = q
w:
	ep = m.G1
	if ep == 0 {
		goto x
	}
	by = cq
	Z = cr
y:
	eq = m.G1
	cu = 0
	if base.B2i32(eq == cu)|base.B2i32(z == cu) != 0 {
		goto z
	}
	i = bx
A:
	et = m.G1
	if et == 0 {
		goto B
	}
	bD = by
	aV = bs
	ac = bt
	H = bu
	e = bv
	bE = bw
C:
	eG = m.G1
	if eG == 0 {
		goto D
	}
	ag = aQ
E:
	n = bD
	cK = aV
	cL = aN
	cM = aO
	ah = bE
	cN = aP
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = m.G1
	if eH == 0 {
		goto G
	}
	l = cK
	aB = cL
	aq = cM
	aa = cN
H:
	eI = m.G1
	if eI == 0 {
		goto I
	}
	bI = aB
	aC = aq
	bJ = aa
J:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(z == 1) != 0 {
		goto K
	}
	ai = bI
L:
	eO = m.G1
	if eO == 0 {
		goto M
	}
	aW = l
	bK = bJ
N:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(z == 2) != 0 {
		goto O
	}
	aX = aW
P:
	eT = m.G1
	if eT == 0 {
		goto Q
	}
	cW = aX
	cX = aC
R:
	I = n
	j = cW
	o = ai
	k = cX
	p = bK
c:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	bL = I
T:
	eV = m.G1
	if eV == 0 {
		goto U
	}
	aY = G
V:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(z == 3) != 0 {
		goto W
	}
X:
	eZ = m.G1
	if eZ == 0 {
		goto Y
	}
	as = aY
	bM = bL
	bN = j
	aZ = o
	a0 = k
	aj = ah
	aD = p
	aE = ag
i:
	e0 = m.G1
	if e0 == 0 {
		goto Z
	}
	a1 = bM
	aF = bN
aa:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(z == 4) != 0 {
		goto ab
	}
	s = H
ac:
	e6 = m.G1
	if e6 == 0 {
		goto ad
	}
	a3 = as
	bP = a1
	bQ = ac
	Y = aZ
	t = a0
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	ak = aE
ag:
	c4 = a3
	c = bP
	c5 = aF
	d = bQ
	c6 = aj
	A = aD
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto ai
	}
	J = c4
	f = c5
	g = c6
aj:
	ff = m.G1
	if ff == 0 {
		goto ak
	}
	h = J
	aG = A
al:
	fv = m.G1
	if aG != 0 {
		goto am
	}
	db = 1
an:
	if db == 0 {
		aK = c
		be = f
		bf = g
		bg = aG
		goto j
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(z == 5) != 0 {
		goto ao
	}
	af = aG
ap:
	fz = m.G1
	if fz == 0 {
		goto aq
	}
	a5 = c
ar:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(z == 6) != 0 {
		goto as
	}
	a6 = a5
at:
	fE = m.G1
	if fE == 0 {
		goto au
	}
	a7 = a6
	aH = f
	aI = g
av:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(z == 7) != 0 {
		goto aw
	}
	dm = a7
ax:
	gj = m.G1
	if gj == 0 {
		goto ay
	}
	aK = dm
	be = aH
	bf = aI
	bg = af
j:
	gq = m.G1
	if gq == 0 {
		goto az
	}
	bh = be
	bi = d
aA:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(z == 8) != 0 {
		goto aB
	}
	dH = h
aC:
	g5 = m.G1
	if g5 != 0 {
		goto aD
	}
	dI = aK + 4
aE:
	B = dH
	C = bh
	D = bi
	w = bf
	E = bg
	F = dI
a:
	g6 = m.G1
	if g6 != 0 {
		goto aF
	}
	dJ = w
aG:
	dK = B
	cc = F
	cd = C
	ce = w
	cf = E
	aL = dJ
aH:
	g7 = m.G1
	if g7 == 0 {
		goto aI
	}
	dM = dK
aJ:
	dN = dM
	aM = cc
	cg = cd
	ch = aL
	ci = ce
	cj = cf
	ck = ak
aK:
	g8 = m.G1
	if g8 == 0 {
		goto aL
	}
	bm = dN
aM:
	hb = m.G1
	if hb == 0 {
		goto aN
	}
	bn = bm
	bo = ch
aO:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(z == 9) != 0 {
		goto aP
	}
aQ:
	hS = m.G1
	if hS != 0 {
		goto aR
	}
	dX = 0
aS:
	dY = bn
	dZ = bo
	cp = dX
aT:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(z == 10) != 0 {
		goto aU
	}
aV:
	hW = m.G1
	if hW == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 52
	d4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(r)))
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(r)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(r)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(r)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(r)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(r)+48))
	eh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = d5
	cq = eh
	bs = d6
	bt = d7
	aN = d9
	aO = d8
	bu = ec
	bv = ea
	bw = eb
	aP = ed
	cr = ee
	bx = ef
	aQ = eg
	goto u
b:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = X
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = W
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 52
	m.StepsLeft = b
	return 0
v:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	z = eo
	goto w
x:
	cs = m.G0
	ct = cs - 48
	m.G0 = ct
	by = cs
	Z = ct
	goto y
z:
	m.StepsLeft = b - 1
	er = Fn4504(m, G)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		K = G
		L = by
		N = bs
		O = bt
		P = aN
		Q = aO
		R = bu
		S = bv
		T = bw
		U = aP
		V = bx
		W = aQ
		X = 0
		goto b
	}
	i = er
	goto A
B:
	cv = 0
	if i < cv {
		ao = cv
		goto k
	}
	cw = i & 16777215
	eu = *(*int32)(unsafe.Add(a, _consts[101]))
	if eu <= cw {
		ao = 0
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cw<<4)+uint32(_consts[102])))
	ao = ev
k:
	ew = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if ew != 1 {
		goto l
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	if ex&1 != 0 {
		goto l
	}
	cI = 2
aX:
	bC = G + 16
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if eD&32 != 0 {
		goto aY
	}
	aU = bC
aZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G+12)))
	cJ = eF + aU
	bD = aU
	aV = base.B2i32(uint32(cJ) <= uint32(aU))
	ac = bC
	H = cJ
	e = ao
	bE = cI
	goto C
l:
	ab = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if ab&3 == 0 {
		ap = ab
		goto d
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ey == 0 {
		goto a0
	}
	aR = ab + 1
	if aR&3 == 0 {
		ap = aR
		goto d
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ez == 0 {
		aA = aR
		goto e
	}
	aS = ab + 2
	if aS&3 == 0 {
		ap = aS
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if eA == 0 {
		aA = aS
		goto e
	}
	cx = 3
	aT = ab + cx
	if aT&cx == 0 {
		ap = aT
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eB == 0 {
		aA = aT
		goto e
	}
	bz = ab + 4
	if bz&3 != 0 {
		aA = bz
		goto e
	}
	ap = bz
d:
	cy = ap - 5
	cz = ap - 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = 4
	cB = cy + cA
	bA = cz + cA
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	cD = -2139062144
	if (16843008-cC|cC)&cD == cD {
		cy = cB
		cz = bA
		goto a1
	}
	cE = cB
	bB = bA
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = cE + cF
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eC != 0 {
		cE = cG
		bB = bB + cF
		goto a2
	}
	aA = cG
e:
	cH = aA - ab
a3:
	cI = cH + 25
	goto aX
a0:
	cH = 0
	goto a3
aY:
	eE = *(*int32)(unsafe.Add(a, uint32(bC)))
	aU = eE
	goto aZ
D:
	if aV != 0 {
		as = G
		bM = bD
		bN = aV
		aZ = aN
		a0 = aO
		aj = bE
		aD = aP
		aE = aQ
		goto i
	}
	ag = e + 20
	goto E
G:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	l = n + 1
	aB = cO
	aq = 2
	aa = cO - 7
	goto H
I:
	switch aa {
	case 0, 1, 2, 3, 4, 5, 6, 20, 27, 85:
		I = n
		j = l
		o = aB
		k = aq
		p = aa
		goto c
	default:
	case 28:
		goto a4
	}
	ar = base.I32_extend8_s(aB)
	eK = base.B2i32(160 < uint32((ar-127)&255))
	if 160 < uint32((ar-127)&255) {
		I = n
		j = l
		o = ar
		k = 1
		p = eK
		goto c
	}
	bG = 4
	bH = base.B2i32(i != 1)
	if i != 1 {
		I = n
		j = l
		o = ar
		k = bG
		p = bH
		goto c
	}
	cR = base.B2i32(0 <= ar)
	if 0 <= ar {
		I = n
		j = l
		o = cR
		k = bG
		p = bH
		goto c
	}
	bI = cR
	aC = bG
	bJ = bH
	goto J
a4:
	cP = base.B2i32(uint32(l) < uint32(H))
	if cP == 0 {
		goto a5
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	eJ = base.B2i32(ad == 36)
	if ad == 36 {
		I = ad
		j = l
		o = eJ
		k = aq
		p = aa
		goto c
	}
	bF = base.B2i32(ad == 64)
	if ad == 64 {
		I = ad
		j = l
		o = bF
		k = aq
		p = aa
		goto c
	}
	cQ = base.B2i32(ad == 123)
	if ad == 123 {
		I = cQ
		j = l
		o = bF
		k = aq
		p = aa
		goto c
	}
	I = cQ
	j = l
	o = bF
	k = 1
	p = aa
	goto c
a5:
	I = cP
	j = l
	o = aB
	k = 1
	p = aa
	goto c
K:
	m.StepsLeft = b - 1
	eM = Fn4548(m, n, H, e)
	a = m.M
	b = m.StepsLeft
	cS = 1
	eN = m.G1
	if eN == cS {
		K = G
		L = n
		N = l
		O = ac
		P = bI
		Q = aC
		R = H
		S = e
		T = ah
		U = bJ
		V = i
		W = ag
		X = cS
		goto b
	}
	ai = eM
	goto L
M:
	cT = base.B2i32(ai <= 0)
	if ai <= 0 {
		I = n
		j = l
		o = ai
		k = aC
		p = cT
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ag)))
	aW = eP
	bK = cT
	goto N
O:
	m.StepsLeft = b - 1
	eR = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, n, H, e)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		K = G
		L = n
		N = aW
		O = ac
		P = ai
		Q = aC
		R = H
		S = e
		T = ah
		U = bK
		V = i
		W = ag
		X = 2
		goto b
	}
	aX = eR
	goto P
Q:
	if uint32(aX) < 1048576 {
		goto a6
	}
	cU = 10
a7:
	if uint32(aX) < 65536 {
		goto a8
	}
	cV = cU
a9:
	cW = n + ai
	cX = cV
	goto R
a6:
	cU = 9
	goto a7
a8:
	cV = 6
	goto a9
S:
	cY = base.B2i32(ah^2147483647 < k)
	if cY != 0 {
		bL = cY
		goto T
	}
	cZ = k + ah
	c0 = base.B2i32(uint32(H) <= uint32(j))
	if uint32(H) <= uint32(j) {
		as = G
		bM = j
		bN = c0
		aZ = o
		a0 = k
		aj = cZ
		aD = p
		aE = ag
		goto i
	}
	n = j
	cK = c0
	cL = o
	cM = k
	ah = cZ
	cN = p
	goto F
U:
	eW = *(*int32)(unsafe.Add(a, _consts[103]))
	aY = eW
	goto V
W:
	m.StepsLeft = b - 1
	Fn4979(m, aY, 25252259, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		K = aY
		L = bL
		N = j
		O = ac
		P = o
		Q = k
		R = H
		S = e
		T = ah
		U = p
		V = i
		W = ag
		X = 3
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	e1 = *(*int32)(unsafe.Add(a, _consts[15]))
	e2 = *(*int32)(unsafe.Add(a, _consts[104]))
	a1 = e1
	aF = e2
	goto aa
ab:
	m.StepsLeft = b - 1
	e4 = Fn9412(m, a1, 0, aj, aF)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		K = as
		L = a1
		N = aF
		O = ac
		P = aZ
		Q = a0
		R = H
		S = e
		T = aj
		U = aD
		V = i
		W = aE
		X = 4
		goto b
	}
	s = e4
	goto ac
ad:
	c1 = s + 16
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if e7&32 != 0 {
		goto ba
	}
	a2 = ac
bb:
	e9 = *(*int32)(unsafe.Add(a, uint32(as+12)))
	c2 = a2 + e9
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if fa&32 != 0 {
		goto bc
	}
	bO = c1
bd:
	fc = 34
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(fc)
	c3 = bO + 1
	a3 = base.B2i32(uint32(c2) <= uint32(a2))
	bP = c3
	bQ = a2
	Y = aj + c3
	t = c2
	goto ae
ba:
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = e8
	goto bb
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(c1)))
	bO = fb
	goto bd
af:
	if a3 != 0 {
		dN = a3
		aM = bP
		cg = aF
		ch = bQ
		ci = aj
		cj = aD
		ck = aE
		goto aK
	}
	ak = e + 20
	goto ag
ai:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	J = c7 - 7
	f = c7
	g = d + 1
	goto aj
ak:
	switch J {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	case 3:
		goto bh
	case 4:
		goto bi
	case 5:
		goto bj
	case 6:
		goto bk
	default:
	case 20:
		goto bl
	case 27, 85:
		goto bm
	case 28:
		goto bn
	}
	bU = c + 1
	da = base.B2i32(uint32((f-127)&255) < 161)
	if da == 0 {
		goto bo
	}
	fu = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fu)
	h = bU
	aG = base.B2i32(i != 1)
	goto al
bl:
	ft = 25948
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ft)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
be:
	fs = 24924
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fs)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bf:
	fr = 25180
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fr)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bi:
	fq = 30300
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fq)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bj:
	fp = 26204
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fp)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bg:
	fo = 29788
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fo)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bk:
	fn = 29276
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fn)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bh:
	fm = 28252
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(fm)
	B = J
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bn:
	fh = base.B2i32(uint32(t) <= uint32(g))
	if uint32(t) <= uint32(g) {
		bS = fh
		a4 = c
		bT = d
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fi = base.B2i32(ae == 36)
	if ae == 36 {
		bR = fi
		goto n
	}
	fj = base.B2i32(ae == 123)
	if ae == 123 {
		bR = fj
		goto n
	}
	c9 = base.B2i32(ae != 64)
	if ae != 64 {
		bS = c9
		a4 = c
		bT = ae
		goto m
	}
	bR = c9
n:
	fk = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fk)
	bS = bR
	a4 = c + 1
	bT = ae
m:
	fl = 35
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(fl)
	B = bS
	C = f
	D = bT
	w = g
	E = A
	F = a4 + 1
	goto a
bm:
	fg = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fg)
	c8 = c + 1
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(f)
	B = c8
	C = f
	D = d
	w = g
	E = A
	F = c + 2
	goto a
bo:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	B = bU
	C = f
	D = d
	w = g
	E = da
	F = bU
	goto a
am:
	db = fv
	goto an
ao:
	m.StepsLeft = b - 1
	fx = Fn4548(m, d, t, e)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		K = h
		L = c
		N = f
		O = d
		P = Y
		Q = t
		R = s
		S = e
		T = g
		U = aG
		V = i
		W = ak
		X = 5
		goto b
	}
	af = fx
	goto ap
aq:
	if af-1 <= 0 {
		aK = c
		be = f
		bf = g
		bg = af
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	a5 = fA
	goto ar
as:
	m.StepsLeft = b - 1
	fC = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, d, t, e)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		K = h
		L = a5
		N = f
		O = d
		P = Y
		Q = t
		R = s
		S = e
		T = g
		U = af
		V = i
		W = ak
		X = 6
		goto b
	}
	a6 = fC
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = a6
	if a6 < 65536 {
		goto bp
	}
	dc = 25165932
bq:
	a7 = dc
	aH = Y - h
	aI = Z + 32
	goto av
bp:
	dc = 25305313
	goto bq
aw:
	bV = 0
	fG = m.G1
	if fG == 2 {
		goto br
	}
	al = h
	a8 = aH
	bW = a7
	a9 = aI
	dd = bV
	de = bV
bs:
	fR = m.G1
	if fR == 2 {
		goto bt
	}
	df = bV
bu:
	fY = m.G1
	if fY == 0 {
		goto bv
	}
	ba = dd
	u = de
bw:
	f0 = m.G1
	if f0 == 0 {
		goto bx
	}
	bY = a8
	bZ = ba
by:
	f2 = m.G1
	dk = 0
	if base.B2i32(f2 == dk)|base.B2i32(df == dk) != 0 {
		goto bz
	}
	b0 = bZ
bA:
	f5 = m.G1
	if f5 == 0 {
		goto bB
	}
bC:
	b1 = b0
o:
	f8 = m.G1
	if f8 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gi = m.G1
	if gi == 1 {
		K = h
		L = a7
		N = aH
		O = d
		P = Y
		Q = t
		R = s
		S = e
		T = aI
		U = af
		V = i
		W = ak
		X = 7
		goto b
	}
	dm = dl
	goto ax
br:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 24
	fK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(at)))
	fM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(at)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(at)+20))
	al = fL
	a8 = fM
	bW = fN
	a9 = fO
	dd = fQ
	de = fP
	goto bs
bE:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(au))) = al
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = bZ
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 24
	dl = 0
	goto p
bt:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	df = fX
	goto bu
bv:
	fZ = m.G0
	dg = fZ - 32
	m.G0 = dg
	ba = base.B2i32(al == 0)
	u = dg
	goto bw
bx:
	if ba == 0 {
		goto bF
	}
	di = ba
bG:
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = al
	f1 = 520
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(f1)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4382
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = dj
	if al != 0 {
		goto bH
	}
	bX = dj
bI:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bX
	bY = u + 4
	bZ = di
	goto by
bF:
	dh = -1
	if a8 <= 0 {
		b1 = dh
		goto o
	}
	di = dh
	goto bG
bH:
	bX = a8 - 1
	goto bI
bz:
	m.StepsLeft = b - 1
	f3 = Fn9299(m, bY, bW, a9)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bE
	}
	b0 = f3
	goto bA
bB:
	if al == 0 {
		b1 = b0
		goto o
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(f6))) = uint8(f7)
	goto bC
bD:
	m.G0 = u + 32
	dl = b1
	goto p
ay:
	if h&3 == 0 {
		av = h
		goto f
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gk == 0 {
		goto bJ
	}
	bb = h + 1
	if bb&3 == 0 {
		av = bb
		goto f
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if gl == 0 {
		aJ = bb
		goto g
	}
	bc = h + 2
	if bc&3 == 0 {
		av = bc
		goto f
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if gm == 0 {
		aJ = bc
		goto g
	}
	dn = 3
	bd = h + dn
	if bd&dn == 0 {
		av = bd
		goto f
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if gn == 0 {
		aJ = bd
		goto g
	}
	b2 = h + 4
	if b2&3 != 0 {
		aJ = b2
		goto g
	}
	av = b2
f:
	do = av - 5
	dp = av - 4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = 4
	dr = do + dq
	b3 = dp + dq
	ds = *(*int32)(unsafe.Add(a, uint32(b3)))
	dt = -2139062144
	if (16843008-ds|ds)&dt == dt {
		do = dr
		dp = b3
		goto bK
	}
	du = dr
	b4 = b3
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 1
	dw = du + dv
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if gp != 0 {
		du = dw
		b4 = b4 + dv
		goto bL
	}
	aJ = dw
g:
	dx = aJ - h
bM:
	dK = h
	cc = dx + h
	cd = aH
	ce = aI
	cf = af
	aL = d + af
	goto aH
bJ:
	dx = 0
	goto bM
az:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = be
	bh = Z + 16
	bi = Y - h
	goto aA
aB:
	b5 = 0
	gs = m.G1
	if gs == 2 {
		goto bN
	}
	am = h
	bj = bi
	b6 = 25305327
	bk = bh
	dy = b5
	dz = b5
bO:
	gD = m.G1
	if gD == 2 {
		goto bP
	}
	dA = b5
bQ:
	gK = m.G1
	if gK == 0 {
		goto bR
	}
	bl = dy
	v = dz
bS:
	gM = m.G1
	if gM == 0 {
		goto bT
	}
	b8 = bj
	b9 = bl
bU:
	gO = m.G1
	dF = 0
	if base.B2i32(gO == dF)|base.B2i32(dA == dF) != 0 {
		goto bV
	}
	ca = b9
bW:
	gR = m.G1
	if gR == 0 {
		goto bX
	}
bY:
	cb = ca
q:
	gU = m.G1
	if gU == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g4 = m.G1
	if g4 == 1 {
		K = h
		L = aK
		N = bh
		O = bi
		P = Y
		Q = t
		R = s
		S = e
		T = bf
		U = bg
		V = i
		W = ak
		X = 8
		goto b
	}
	dH = dG
	goto aC
bN:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 24
	gw = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(aw)))
	gy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	am = gx
	bj = gy
	b6 = gz
	bk = gA
	dy = gC
	dz = gB
	goto bO
b0:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = am
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = b9
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 24
	dG = 0
	goto r
bP:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dA = gJ
	goto bQ
bR:
	gL = m.G0
	dB = gL - 32
	m.G0 = dB
	bl = base.B2i32(am == 0)
	v = dB
	goto bS
bT:
	if bl == 0 {
		goto b1
	}
	dD = bl
b2:
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = am
	gN = 520
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(gN)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 4382
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dE
	if am != 0 {
		goto b3
	}
	b7 = dE
b4:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b7
	b8 = v + 4
	b9 = dD
	goto bU
b1:
	dC = -1
	if bj <= 0 {
		cb = dC
		goto q
	}
	dD = dC
	goto b2
b3:
	b7 = bj - 1
	goto b4
bV:
	m.StepsLeft = b - 1
	gP = Fn9299(m, b8, b6, bk)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto b0
	}
	ca = gP
	goto bW
bX:
	if am == 0 {
		cb = ca
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(gT)
	goto bY
bZ:
	m.G0 = v + 32
	dG = cb
	goto r
aD:
	dI = aK
	goto aE
aF:
	dJ = D
	goto aG
aI:
	dL = base.B2i32(uint32(aL) < uint32(t))
	if uint32(aL) < uint32(t) {
		c4 = dL
		c = cc
		c5 = cd
		d = aL
		c6 = ce
		A = cf
		goto ah
	}
	dM = dL
	goto aJ
aL:
	g9 = 34
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(g9)
	ha = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bm = base.B2i32(ha != 1)
	goto aM
aN:
	if bm == 0 {
		goto b5
	}
b6:
	hd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = hd
	dO = aM + 1
	bn = Y - dO
	bo = dO
	goto aO
b5:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if hc&1 == 0 {
		dY = bm
		dZ = ch
		cp = i
		goto aT
	}
	goto b6
aP:
	cl = 0
	hf = m.G1
	if hf == 2 {
		goto b7
	}
	an = bo
	bp = bn
	cm = 27863392
	bq = Z
	dP = cl
	dQ = cl
b8:
	hq = m.G1
	if hq == 2 {
		goto b9
	}
	dR = cl
ca:
	hx = m.G1
	if hx == 0 {
		goto cb
	}
	br = dP
	x = dQ
cc:
	hz = m.G1
	if hz == 0 {
		goto cd
	}
	co = bp
	dV = br
ce:
	hB = m.G1
	dW = 0
	if base.B2i32(hB == dW)|base.B2i32(dR == dW) != 0 {
		goto cf
	}
cg:
	hE = m.G1
	if hE == 0 {
		goto ch
	}
h:
	hH = m.G1
	if hH == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hR = m.G1
	if hR == 1 {
		K = bn
		L = aM
		N = cg
		O = bo
		P = Y
		Q = t
		R = s
		S = e
		T = ci
		U = cj
		V = i
		W = ck
		X = 9
		goto b
	}
	goto aQ
b7:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 24
	hj = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(ay)))
	hl = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	an = hk
	bp = hl
	cm = hm
	bq = hn
	dP = hp
	dQ = ho
	goto b8
cj:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(az))) = an
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = dV
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 24
	goto s
b9:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	dR = hw
	goto ca
cb:
	hy = m.G0
	dS = hy - 32
	m.G0 = dS
	br = base.B2i32(an == 0)
	x = dS
	goto cc
cd:
	if br == 0 {
		goto ck
	}
	dT = br
cl:
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = an
	hA = 520
	*(*uint16)(unsafe.Add(a, uint32(x)+12)) = uint16(hA)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 4382
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = dU
	if an != 0 {
		goto cm
	}
	cn = dU
cn:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cn
	co = x + 4
	dV = dT
	goto ce
ck:
	if bp <= 0 {
		goto h
	}
	dT = -1
	goto cl
cm:
	cn = bp - 1
	goto cn
cf:
	m.StepsLeft = b - 1
	hC = Fn9299(m, co, cm, bq)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto cj
	}
	goto cg
ch:
	if an == 0 {
		goto h
	}
	hF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hG = 0
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(hG)
	goto h
ci:
	m.G0 = x + 32
	goto s
aR:
	dX = i
	goto aS
aU:
	m.StepsLeft = b - 1
	hU = Fn4536(m, s, cp)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		K = dY
		L = aM
		N = cg
		O = dZ
		P = Y
		Q = t
		R = s
		S = e
		T = ci
		U = cj
		V = cp
		W = ck
		X = 10
		goto b
	}
	goto aV
aW:
	hX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = hX&-3145729 | 1048576
	m.G0 = Z + 48
	m.StepsLeft = b
	return s
}
func Fn10922(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c2, c3, c4, c5, c6, aN, c7, c8, c9, bE, aO, h, da, db, dc int32
	var dd, de, df, dg, c, dh, di, o, dj, bF, dk, dl, p, dm, bG, dn int32
	var do, dp, q, dq, dr, ds, r, dt, du, dv, dw, s, dx, dy, dz, t int32
	var dA, dB, dC, dD, u, dE, dF, dG, v, dH, dI, dJ, dK, w, dL, dM int32
	var dN, j, dO, dP, dQ, dR, P, dS, dT, dU, dV, dW, dX, Q, dY, dZ int32
	var d0, d1, aP, R, aQ, aR, d2, d3, d4, d5, d6, d7, d8, aS, d9, bH int32
	var ea, eb, aT, ec, bI, ed, bJ, bK, ee, ef, eg, eh, ei, ej, S, ek int32
	var el, em, en, eo, ep, T, eq, er, es, et, eu, ev, U, ew, ex, ey int32
	var ez, aU, V, aV, aW, eA, eB, eC, eD, eE, eF, eG, aX, eH, bL, eI int32
	var eJ, aY, eK, bM, eL, bN, bO, eM, eN, eO, eP, eQ, eR, W, eS, eT int32
	var eU, eV, eW, eX, X, eY, eZ, e0, e1, e2, e3, Y, e4, e5, e6, e7 int32
	var aZ, Z, a0, a1, e8, e9, fa, fb, fc, fd, fe, a2, ff, bP, fg, fh int32
	var a3, fi, bQ, fj, bR, bS, fk, fl, fm, fn, fo, fp, aa, fq, fr, fs int32
	var ft, fu, fv, ab, fw, fx, fy, fz, fA, fB, ac, fC, fD, fE, fF, a4 int32
	var ad, a5, a6, fG, fH, fI, fJ, fK, fL, fM, a7, fN, bT, fO, fP, a8 int32
	var fQ, bU, fR, bV, bW, fS, fT, fU, fV, fW, fX, ae, fY, fZ, f0, f1 int32
	var f2, f3, af, f4, f5, f6, f7, f8, f9, ag, ga, gb, gc, gd, a9, ah int32
	var ba, bb, ge, gf, gg, gh, gi, gj, gk, bc, gl, bX, gm, gn, bd, gp int32
	var bY, gq, bZ, b0, gr, gs, gt, gu, gv, gw, ai, gx, gy, gz, gA, gB int32
	var gC, x, gD, b1, gE, gF, y, gG, gH, gI, gJ, z, gK, gL, gM, A int32
	var gN, gO, gP, gQ, B, gR, gS, gT, C, gU, gV, gW, gX, D, gY, gZ int32
	var g0, E, g1, g2, g3, g4, F, g5, g6, g7, G, g8, g9, ha, hb, k int32
	var hc, hd, he, i, hf, hg, hh, be, hi, hj, hk, hl, hm, b2, hn, ho int32
	var b3, b4, hp, hq, hr, hs, ht, hu, hv, b5, hw, hx, b6, hy, aj, ak int32
	var hz, hA, b7, al, hB, b8, hC, hD, b9, bf, hE, hF, hG, hH, hI, hJ int32
	var hK, ca, hL, hM, hN, cb, hO, bg, hP, hQ, am, hR, hS, hT, hU, hV int32
	var hW, hX, hY, an, hZ, h0, h1, h2, h3, h4, h5, h6, cc, cd, h7, h8 int32
	var ce, h9, ia, ib, ic, id, ie, cf, ig, ih, ii, ij, ik, cg, il, H int32
	var im, in, io, ip, iq, ir, ao, is, it, iu, iv, bh, ap, bi, bj, iw int32
	var ix, iy, iz, iA, iB, iC, bk, iD, ch, iE, iF, bl, iG, ci, iH, cj int32
	var ck, iI, iJ, iK, iL, iM, iN, aq, iO, iP, iQ, iR, iS, bm, iT, iU int32
	var iV, iW, iX, cl, iY, iZ, cm, cn, i0, i1, i2, i3, i4, i5, i6, co int32
	var i7, i8, cp, i9, ar, as, ja, jb, cq, at, jc, cr, jd, je, cs, bn int32
	var jf, jg, jh, ji, jj, jk, jl, ct, jm, jn, jo, cu, jp, bo, jq, jr int32
	var au, js, jt, ju, jv, jw, jx, jy, jz, av, jA, jB, jC, jD, jE, jF int32
	var jG, jH, cv, cw, jI, jJ, cx, jK, jL, jM, jN, jO, jP, cy, jQ, jR int32
	var jS, jT, jU, cz, jV, I, jW, jX, jY, jZ, j0, j1, aw, j2, j3, j4 int32
	var j5, bp, ax, bq, br, j6, j7, j8, j9, ka, kb, kc, bs, kd, cA, ke int32
	var kf, bt, kg, cB, kh, cC, cD, ki, kj, kk, kl, km, kn, ay, ko, kp int32
	var kq, kr, ks, bu, kt, ku, kv, kw, kx, cE, ky, kz, cF, cG, kA, kB int32
	var kC, kD, kE, kF, kG, cH, kH, kI, cI, kJ, az, aA, kK, kL, cJ, aB int32
	var kM, cK, kN, kO, cL, bv, kP, kQ, kR, kS, kT, kU, kV, cM, kW, kX int32
	var kY, cN, kZ, bw, k0, k1, aC, k2, k3, k4, k5, k6, k7, k8, k9, aD int32
	var la, lb, lc, ld, le, lf, lg, lh, cO, cP, li, lj, cQ, lk, ll, lm int32
	var ln, lo, lp, cR, lq, lr, ls, lt, lu, cS, lv, aE, lw, lx, ly, lz int32
	var lA, lB, aF, lC, lD, lE, lF, bx, aG, by, bz, lG, lH, lI, lJ, lK int32
	var lL, lM, bA, lN, cT, lO, lP, bB, lQ, cU, lR, cV, cW, lS, lT, lU int32
	var lV, lW, lX, aH, lY, lZ, l0, l1, l2, l3, aI, l4, cX, l5, l6, J int32
	var l7, l8, l9, l, K, ma, mb, mc, cY, md, me, aJ, mf, cZ, mg, mh int32
	var L, mi, mj, mk, n, N, ml, mm, mn, c0, mo, mp, aK, mq, c1, mr int32
	var ms, aL, mt, mu, mv, aM, bC, mw, mx, my, d, e, f, g, mz, mA int32
	var mB, mC, mD, mE, bD, mF, mG, mH int32
	_ = mx
	O = 0
	c2 = m.G1
	if c2 == 2 {
		goto B
	}
	bE = O
	aO = O
	h = O
C:
	da = m.G1
	if da == 2 {
		goto D
	}
	c = O
E:
	dh = m.G1
	if dh == 0 {
		goto F
	}
	o = bE
G:
	dj = m.G1
	bF = 0
	if base.B2i32(dj == bF)|base.B2i32(c == bF) != 0 {
		goto H
	}
	p = aO
I:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 1) != 0 {
		goto J
	}
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	q = o
M:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	r = p
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(c == 3) != 0 {
		goto P
	}
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	s = q
S:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 4) != 0 {
		goto T
	}
	t = r
U:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(c == 5) != 0 {
		goto V
	}
W:
	dC = m.G1
	if dC == 0 {
		goto X
	}
	u = s
Y:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(c == 6) != 0 {
		goto Z
	}
	v = t
aa:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(c == 7) != 0 {
		goto ab
	}
ac:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	w = u
ae:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(c == 8) != 0 {
		goto af
	}
	j = v
ag:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(c == 9) != 0 {
		goto ah
	}
ai:
	dQ = m.G1
	if dQ == 0 {
		goto aj
	}
	P = w
ak:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(c == 10) != 0 {
		goto al
	}
am:
	eo = m.G1
	if eo == 0 {
		goto an
	}
	T = P
ao:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(c == 11) != 0 {
		goto ap
	}
aq:
	eW = m.G1
	if eW == 0 {
		goto ar
	}
	X = T
as:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 12) != 0 {
		goto at
	}
au:
	fu = m.G1
	if fu == 0 {
		goto av
	}
	ab = X
aw:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 13) != 0 {
		goto ax
	}
ay:
	f2 = m.G1
	if f2 == 0 {
		goto az
	}
	af = ab
aA:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 14) != 0 {
		goto aB
	}
aC:
	gB = m.G1
	if gB == 0 {
		goto aD
	}
	x = af
aE:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 15) != 0 {
		goto aF
	}
	y = j
aG:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(c == 16) != 0 {
		goto aH
	}
aI:
	gI = m.G1
	if gI == 0 {
		goto aJ
	}
	z = x
aK:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(c == 17) != 0 {
		goto aL
	}
	A = y
aM:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(c == 18) != 0 {
		goto aN
	}
aO:
	gP = m.G1
	if gP == 0 {
		goto aP
	}
	B = z
aQ:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(c == 19) != 0 {
		goto aR
	}
	C = A
aS:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 20) != 0 {
		goto aT
	}
aU:
	gW = m.G1
	if gW == 0 {
		goto aV
	}
	D = B
aW:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(c == 21) != 0 {
		goto aX
	}
	E = C
aY:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(c == 22) != 0 {
		goto aZ
	}
a0:
	g3 = m.G1
	if g3 == 0 {
		goto a1
	}
	F = D
a2:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(c == 23) != 0 {
		goto a3
	}
	G = E
a4:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(c == 24) != 0 {
		goto a5
	}
a6:
	ha = m.G1
	if ha == 0 {
		goto a7
	}
	k = F
a8:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(c == 25) != 0 {
		goto a9
	}
	i = G
ba:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(c == 26) != 0 {
		goto bb
	}
bc:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 27) != 0 {
		goto bd
	}
	bg = k
be:
	hP = m.G1
	if hP == 0 {
		goto bf
	}
	am = bg
bg:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(c == 28) != 0 {
		goto bh
	}
	H = am
bi:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(c == 29) != 0 {
		goto bj
	}
bk:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(c == 30) != 0 {
		goto bl
	}
	bo = H
bm:
	jq = m.G1
	if jq == 0 {
		goto bn
	}
	au = bo
bo:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(c == 31) != 0 {
		goto bp
	}
	I = au
bq:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(c == 32) != 0 {
		goto br
	}
bs:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(c == 33) != 0 {
		goto bt
	}
	bw = I
bu:
	k0 = m.G1
	if k0 == 0 {
		goto bv
	}
	aC = bw
bw:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(c == 34) != 0 {
		goto bx
	}
	aE = aC
by:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(c == 35) != 0 {
		goto bz
	}
bA:
	l2 = m.G1
	if l2 == 0 {
		goto bB
	}
	aI = aE
bC:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(c == 36) != 0 {
		goto bD
	}
	J = aI
bE:
	l7 = m.G1
	if l7 == 0 {
		goto bF
	}
	l = i
	K = h
bG:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(c == 37) != 0 {
		goto bH
	}
	cY = J
bI:
	md = m.G1
	if md == 0 {
		goto bJ
	}
	aJ = cY
bK:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(c == 38) != 0 {
		goto bL
	}
	L = aJ
bM:
	mi = m.G1
	if mi == 0 {
		goto bN
	}
	n = l
	N = K
bO:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(c == 39) != 0 {
		goto bP
	}
	c0 = L
bQ:
	mo = m.G1
	if mo == 0 {
		goto bR
	}
	aK = c0
bS:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(c == 40) != 0 {
		goto bT
	}
	aL = aK
bU:
	mt = m.G1
	if mt == 0 {
		goto bV
	}
	aM = n
	bC = N
bW:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(c == 41) != 0 {
		goto bX
	}
b:
	m.StepsLeft = b
	return
B:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bE = c7
	aO = c9
	h = c8
	goto C
a:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = g
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = d
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = f
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 12
	m.StepsLeft = b
	return
D:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	c = dg
	goto E
F:
	di = *(*int32)(unsafe.Add(a, _consts[105]))
	o = di
	goto G
H:
	m.StepsLeft = b - 1
	dk = Fn9884(m, 25328686, 11)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		d = o
		e = aO
		f = h
		g = 0
		goto a
	}
	p = dk
	goto I
J:
	m.StepsLeft = b - 1
	Fn4381(m, o, p, 4953, -1)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dn = m.G1
	if dn == bG {
		d = o
		e = p
		f = h
		g = bG
		goto a
	}
	goto K
L:
	dp = *(*int32)(unsafe.Add(a, _consts[105]))
	q = dp
	goto M
N:
	m.StepsLeft = b - 1
	dr = Fn9884(m, 25329180, 19)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		d = q
		e = p
		f = h
		g = 2
		goto a
	}
	r = dr
	goto O
P:
	m.StepsLeft = b - 1
	Fn4381(m, q, r, 4954, 2)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		d = q
		e = r
		f = h
		g = 3
		goto a
	}
	goto Q
R:
	dw = *(*int32)(unsafe.Add(a, _consts[106]))
	s = dw
	goto S
T:
	m.StepsLeft = b - 1
	dy = Fn9884(m, 25281512, 13)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		d = s
		e = r
		f = h
		g = 4
		goto a
	}
	t = dy
	goto U
V:
	m.StepsLeft = b - 1
	Fn4381(m, s, t, 4955, -1)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		d = s
		e = t
		f = h
		g = 5
		goto a
	}
	goto W
X:
	dD = *(*int32)(unsafe.Add(a, _consts[106]))
	u = dD
	goto Y
Z:
	m.StepsLeft = b - 1
	dF = Fn9884(m, 25281499, 12)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		d = u
		e = t
		f = h
		g = 6
		goto a
	}
	v = dF
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4381(m, u, v, 4956, -1)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		d = u
		e = v
		f = h
		g = 7
		goto a
	}
	goto ac
ad:
	dK = *(*int32)(unsafe.Add(a, _consts[106]))
	w = dK
	goto ae
af:
	m.StepsLeft = b - 1
	dM = Fn9884(m, 25281369, 12)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		d = w
		e = v
		f = h
		g = 8
		goto a
	}
	j = dM
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4381(m, w, j, 4957, 2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		d = w
		e = j
		f = h
		g = 9
		goto a
	}
	goto ai
aj:
	dR = *(*int32)(unsafe.Add(a, _consts[106]))
	P = dR
	goto ak
al:
	dT = m.G1
	if dT == 2 {
		goto bY
	}
	aP = P
	R = 25297929
	aQ = 4958
	aR = -1
bZ:
	d2 = m.G1
	if d2 == 2 {
		goto b0
	}
	aS = 0
b1:
	d9 = m.G1
	bH = 0
	if base.B2i32(d9 == bH)|base.B2i32(aS == bH) != 0 {
		goto b2
	}
	aT = R
b3:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aS == 1) != 0 {
		goto b4
	}
c:
	en = m.G1
	if en == 1 {
		d = P
		e = j
		f = h
		g = 10
		goto a
	}
	goto am
bY:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 16
	dX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)))
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aP = dY
	R = dZ
	aQ = d0
	aR = d1
	goto bZ
d:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bK
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aR
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	goto c
b0:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aS = d8
	goto b1
b2:
	m.StepsLeft = b - 1
	ea = Fn9885(m, R)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bJ = R
		bK = 0
		goto d
	}
	aT = ea
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn10852(m, aP, aT, aQ, aR, 2)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ed = m.G1
	if ed == bI {
		bJ = aT
		bK = bI
		goto d
	}
	goto c
an:
	ep = *(*int32)(unsafe.Add(a, _consts[106]))
	T = ep
	goto ao
ap:
	er = m.G1
	if er == 2 {
		goto b5
	}
	aU = T
	V = 25287232
	aV = 4959
	aW = -1
b6:
	eA = m.G1
	if eA == 2 {
		goto b7
	}
	aX = 0
b8:
	eH = m.G1
	bL = 0
	if base.B2i32(eH == bL)|base.B2i32(aX == bL) != 0 {
		goto b9
	}
	aY = V
ca:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aX == 1) != 0 {
		goto cb
	}
e:
	eV = m.G1
	if eV == 1 {
		d = T
		e = j
		f = h
		g = 11
		goto a
	}
	goto aq
b5:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 16
	ev = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(U)))
	ex = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aU = ew
	V = ex
	aV = ey
	aW = ez
	goto b6
f:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bO
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aW
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	goto e
b7:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	aX = eG
	goto b8
b9:
	m.StepsLeft = b - 1
	eI = Fn9885(m, V)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		bN = V
		bO = 0
		goto f
	}
	aY = eI
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn10852(m, aU, aY, aV, aW, 2)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eL = m.G1
	if eL == bM {
		bN = aY
		bO = bM
		goto f
	}
	goto e
ar:
	eX = *(*int32)(unsafe.Add(a, _consts[106]))
	X = eX
	goto as
at:
	eZ = m.G1
	if eZ == 2 {
		goto cc
	}
	aZ = X
	Z = 25258280
	a0 = 4960
	a1 = -1
cd:
	e8 = m.G1
	if e8 == 2 {
		goto ce
	}
	a2 = 0
cf:
	ff = m.G1
	bP = 0
	if base.B2i32(ff == bP)|base.B2i32(a2 == bP) != 0 {
		goto cg
	}
	a3 = Z
ch:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a2 == 1) != 0 {
		goto ci
	}
g:
	ft = m.G1
	if ft == 1 {
		d = X
		e = j
		f = h
		g = 12
		goto a
	}
	goto au
cc:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aZ = e4
	Z = e5
	a0 = e6
	a1 = e7
	goto cd
h:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bS
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a1
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	goto g
ce:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	a2 = fe
	goto cf
cg:
	m.StepsLeft = b - 1
	fg = Fn9885(m, Z)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bR = Z
		bS = 0
		goto h
	}
	a3 = fg
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn10852(m, aZ, a3, a0, a1, 2)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fj = m.G1
	if fj == bQ {
		bR = a3
		bS = bQ
		goto h
	}
	goto g
av:
	fv = *(*int32)(unsafe.Add(a, _consts[106]))
	ab = fv
	goto aw
ax:
	fx = m.G1
	if fx == 2 {
		goto cj
	}
	a4 = ab
	ad = 25229863
	a5 = 4961
	a6 = -1
ck:
	fG = m.G1
	if fG == 2 {
		goto cl
	}
	a7 = 0
cm:
	fN = m.G1
	bT = 0
	if base.B2i32(fN == bT)|base.B2i32(a7 == bT) != 0 {
		goto cn
	}
	a8 = ad
co:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(a7 == 1) != 0 {
		goto cp
	}
i:
	f1 = m.G1
	if f1 == 1 {
		d = ab
		e = j
		f = h
		g = 13
		goto a
	}
	goto ay
cj:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(ac)))
	fD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a4 = fC
	ad = fD
	a5 = fE
	a6 = fF
	goto ck
j:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = bW
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a6
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 16
	goto i
cl:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	a7 = fM
	goto cm
cn:
	m.StepsLeft = b - 1
	fO = Fn9885(m, ad)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		bV = ad
		bW = 0
		goto j
	}
	a8 = fO
	goto co
cp:
	m.StepsLeft = b - 1
	Fn10852(m, a4, a8, a5, a6, 2)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fR = m.G1
	if fR == bU {
		bV = a8
		bW = bU
		goto j
	}
	goto i
az:
	f3 = *(*int32)(unsafe.Add(a, _consts[106]))
	af = f3
	goto aA
aB:
	f5 = m.G1
	if f5 == 2 {
		goto cq
	}
	a9 = af
	ah = 25199293
	ba = 4962
	bb = -1
cr:
	ge = m.G1
	if ge == 2 {
		goto cs
	}
	bc = 0
ct:
	gl = m.G1
	bX = 0
	if base.B2i32(gl == bX)|base.B2i32(bc == bX) != 0 {
		goto cu
	}
	bd = ah
cv:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(bc == 1) != 0 {
		goto cw
	}
k:
	gA = m.G1
	if gA == 1 {
		d = af
		e = j
		f = h
		g = 14
		goto a
	}
	goto aC
cq:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a9 = ga
	ah = gb
	ba = gc
	bb = gd
	goto cr
l:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = b0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a9
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bb
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 16
	goto k
cs:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bc = gk
	goto ct
cu:
	m.StepsLeft = b - 1
	gm = Fn9885(m, ah)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		bZ = ah
		b0 = 0
		goto l
	}
	bd = gm
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn10852(m, a9, bd, ba, bb, 2)
	a = m.M
	b = m.StepsLeft
	bY = 1
	gq = m.G1
	if gq == bY {
		bZ = bd
		b0 = bY
		goto l
	}
	goto k
aD:
	gC = *(*int32)(unsafe.Add(a, _consts[106]))
	x = gC
	goto aE
aF:
	b1 = 15
	m.StepsLeft = b - 1
	gE = Fn9884(m, 25330098, b1)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		d = x
		e = j
		f = h
		g = b1
		goto a
	}
	y = gE
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4381(m, x, y, 4963, -1)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		d = x
		e = y
		f = h
		g = 16
		goto a
	}
	goto aI
aJ:
	gJ = *(*int32)(unsafe.Add(a, _consts[106]))
	z = gJ
	goto aK
aL:
	m.StepsLeft = b - 1
	gL = Fn9884(m, 25330091, 22)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		d = z
		e = y
		f = h
		g = 17
		goto a
	}
	A = gL
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4381(m, z, A, 4964, -1)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		d = z
		e = A
		f = h
		g = 18
		goto a
	}
	goto aO
aP:
	gQ = *(*int32)(unsafe.Add(a, _consts[106]))
	B = gQ
	goto aQ
aR:
	m.StepsLeft = b - 1
	gS = Fn9884(m, 25330041, 23)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		d = B
		e = A
		f = h
		g = 19
		goto a
	}
	C = gS
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4381(m, B, C, 4965, -1)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		d = B
		e = C
		f = h
		g = 20
		goto a
	}
	goto aU
aV:
	gX = *(*int32)(unsafe.Add(a, _consts[106]))
	D = gX
	goto aW
aX:
	m.StepsLeft = b - 1
	gZ = Fn9884(m, 25330065, 25)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		d = D
		e = C
		f = h
		g = 21
		goto a
	}
	E = gZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4381(m, D, E, 4966, -1)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		d = D
		e = E
		f = h
		g = 22
		goto a
	}
	goto a0
a1:
	g4 = *(*int32)(unsafe.Add(a, _consts[106]))
	F = g4
	goto a2
a3:
	m.StepsLeft = b - 1
	g6 = Fn9884(m, 25281349, 19)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		d = F
		e = E
		f = h
		g = 23
		goto a
	}
	G = g6
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4381(m, F, G, 4967, -1)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		d = F
		e = G
		f = h
		g = 24
		goto a
	}
	goto a6
a7:
	hb = *(*int32)(unsafe.Add(a, _consts[106]))
	k = hb
	goto a8
a9:
	m.StepsLeft = b - 1
	hd = Fn9884(m, 25281328, 20)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		d = k
		e = G
		f = h
		g = 25
		goto a
	}
	i = hd
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4381(m, k, i, 4968, -1)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		d = k
		e = i
		f = h
		g = 26
		goto a
	}
	goto bc
bd:
	be = 0
	hi = m.G1
	if hi == 2 {
		goto cx
	}
	b3 = be
	b4 = be
cy:
	hp = m.G1
	if hp == 2 {
		goto cz
	}
	b5 = be
cA:
	hw = m.G1
	if hw == 0 {
		goto cB
	}
	aj = b3
	ak = b4
cC:
	hz = m.G1
	if hz == 0 {
		goto cD
	}
	al = aj
cE:
	hB = m.G1
	b8 = 0
	if base.B2i32(hB == b8)|base.B2i32(b5 == b8) != 0 {
		goto cF
	}
	b9 = al
cG:
	bf = b9
m:
	hE = m.G1
	if hE == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hO = m.G1
	if hO == 1 {
		d = k
		e = i
		f = h
		g = 27
		goto a
	}
	bg = cb
	goto be
cx:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(b2)))
	ho = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = hn
	b4 = ho
	goto cy
cI:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = 0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = al
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ak
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 8
	cb = 0
	goto n
cz:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	b5 = hv
	goto cA
cB:
	hx = m.G0
	b6 = hx - 16
	m.G0 = b6
	hy = *(*int32)(unsafe.Add(a, _consts[107]))
	aj = hy
	ak = b6
	goto cC
cD:
	if aj == 0 {
		goto cJ
	}
	hA = *(*int32)(unsafe.Add(a, _consts[108]))
	if hA == 0 {
		bf = aj
		goto m
	}
	m.StepsLeft = b - 1
	b7 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b7
	al = b7
	goto cE
cJ:
	bf = 28489568
	goto m
cF:
	m.StepsLeft = b - 1
	hC = Fn11085(m, al)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto cI
	}
	b9 = hC
	goto cG
cH:
	m.G0 = ak + 16
	cb = bf
	goto n
bf:
	hQ = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	am = hQ
	goto bg
bh:
	hS = m.G1
	if hS == 2 {
		goto cK
	}
	an = am
cL:
	hZ = m.G1
	h0 = m.G1
	if h0 == 2 {
		goto cM
	}
	cc = 0
cN:
	if base.B2i32(hZ == 0)|base.B2i32(cc == 0) != 0 {
		goto cO
	}
	ce = an
cP:
	h9 = m.G1
	if h9 == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	il = m.G1
	if il == 1 {
		d = am
		e = i
		f = h
		g = 28
		goto a
	}
	H = cg
	goto bi
cK:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	an = hY
	goto cL
cR:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = 0
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + cf
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = an
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + cf
	cg = 0
	goto o
cM:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	cc = h6
	goto cN
cO:
	cd = 1
	m.StepsLeft = b - 1
	h7 = Fn4345(m, an, cd, 10)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == cd {
		goto cR
	}
	ce = h7
	goto cP
cQ:
	cg = ce
	goto o
bj:
	in = m.G1
	if in == 2 {
		goto cS
	}
	bh = H
	ap = 25297929
	bi = 4969
	bj = -1
cT:
	iw = m.G1
	if iw == 2 {
		goto cU
	}
	bk = 0
cV:
	iD = m.G1
	ch = 0
	if base.B2i32(iD == ch)|base.B2i32(bk == ch) != 0 {
		goto cW
	}
	bl = ap
cX:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(bk == 1) != 0 {
		goto cY
	}
p:
	iR = m.G1
	if iR == 1 {
		d = H
		e = i
		f = h
		g = 29
		goto a
	}
	goto bk
cS:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 16
	ir = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(ao)))
	it = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bh = is
	ap = it
	bi = iu
	bj = iv
	goto cT
q:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = ck
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bh
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bj
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	goto p
cU:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	bk = iC
	goto cV
cW:
	m.StepsLeft = b - 1
	iE = Fn9885(m, ap)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		cj = ap
		ck = 0
		goto q
	}
	bl = iE
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn10852(m, bh, bl, bi, bj, 2)
	a = m.M
	b = m.StepsLeft
	ci = 1
	iH = m.G1
	if iH == ci {
		cj = bl
		ck = ci
		goto q
	}
	goto p
bl:
	bm = 0
	iT = m.G1
	if iT == 2 {
		goto cZ
	}
	cm = bm
	cn = bm
c0:
	i0 = m.G1
	if i0 == 2 {
		goto c1
	}
	co = bm
c2:
	i7 = m.G1
	if i7 == 0 {
		goto c3
	}
	ar = cm
	as = cn
c4:
	ja = m.G1
	if ja == 0 {
		goto c5
	}
	at = ar
c6:
	jc = m.G1
	cr = 0
	if base.B2i32(jc == cr)|base.B2i32(co == cr) != 0 {
		goto c7
	}
	cs = at
c8:
	bn = cs
r:
	jf = m.G1
	if jf == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jp = m.G1
	if jp == 1 {
		d = H
		e = i
		f = h
		g = 30
		goto a
	}
	bo = cu
	goto bm
cZ:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 8
	iX = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(cl)))
	iZ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = iY
	cn = iZ
	goto c0
da:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = at
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = as
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 8
	cu = 0
	goto s
c1:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	co = i6
	goto c2
c3:
	i8 = m.G0
	cp = i8 - 16
	m.G0 = cp
	i9 = *(*int32)(unsafe.Add(a, _consts[107]))
	ar = i9
	as = cp
	goto c4
c5:
	if ar == 0 {
		goto db
	}
	jb = *(*int32)(unsafe.Add(a, _consts[108]))
	if jb == 0 {
		bn = ar
		goto r
	}
	m.StepsLeft = b - 1
	cq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cq
	at = cq
	goto c6
db:
	bn = 28489568
	goto r
c7:
	m.StepsLeft = b - 1
	jd = Fn11085(m, at)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		goto da
	}
	cs = jd
	goto c8
c9:
	m.G0 = as + 16
	cu = bn
	goto s
bn:
	jr = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	au = jr
	goto bo
bp:
	jt = m.G1
	if jt == 2 {
		goto dc
	}
	av = au
dd:
	jA = m.G1
	jB = m.G1
	if jB == 2 {
		goto de
	}
	cv = 0
df:
	if base.B2i32(jA == 0)|base.B2i32(cv == 0) != 0 {
		goto dg
	}
	cx = av
dh:
	jK = m.G1
	if jK == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jV = m.G1
	if jV == 1 {
		d = au
		e = i
		f = h
		g = 31
		goto a
	}
	I = cz
	goto bq
dc:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	av = jz
	goto dd
dj:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = 0
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + cy
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = av
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + cy
	cz = 0
	goto t
de:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	cv = jH
	goto df
dg:
	cw = 1
	m.StepsLeft = b - 1
	jI = Fn4345(m, av, cw, 10)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == cw {
		goto dj
	}
	cx = jI
	goto dh
di:
	cz = cx
	goto t
br:
	jX = m.G1
	if jX == 2 {
		goto dk
	}
	bp = I
	ax = 25258280
	bq = 4970
	br = -1
dl:
	j6 = m.G1
	if j6 == 2 {
		goto dm
	}
	bs = 0
dn:
	kd = m.G1
	cA = 0
	if base.B2i32(kd == cA)|base.B2i32(bs == cA) != 0 {
		goto do
	}
	bt = ax
dp:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(bs == 1) != 0 {
		goto dq
	}
u:
	kr = m.G1
	if kr == 1 {
		d = I
		e = i
		f = h
		g = 32
		goto a
	}
	goto bs
dk:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 16
	j1 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	j3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bp = j2
	ax = j3
	bq = j4
	br = j5
	goto dl
v:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = cD
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = br
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 16
	goto u
dm:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	bs = kc
	goto dn
do:
	m.StepsLeft = b - 1
	ke = Fn9885(m, ax)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		cC = ax
		cD = 0
		goto v
	}
	bt = ke
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn10852(m, bp, bt, bq, br, 2)
	a = m.M
	b = m.StepsLeft
	cB = 1
	kh = m.G1
	if kh == cB {
		cC = bt
		cD = cB
		goto v
	}
	goto u
bt:
	bu = 0
	kt = m.G1
	if kt == 2 {
		goto dr
	}
	cF = bu
	cG = bu
ds:
	kA = m.G1
	if kA == 2 {
		goto dt
	}
	cH = bu
du:
	kH = m.G1
	if kH == 0 {
		goto dv
	}
	az = cF
	aA = cG
dw:
	kK = m.G1
	if kK == 0 {
		goto dx
	}
	aB = az
dy:
	kM = m.G1
	cK = 0
	if base.B2i32(kM == cK)|base.B2i32(cH == cK) != 0 {
		goto dz
	}
	cL = aB
dA:
	bv = cL
w:
	kP = m.G1
	if kP == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kZ = m.G1
	if kZ == 1 {
		d = I
		e = i
		f = h
		g = 33
		goto a
	}
	bw = cN
	goto bu
dr:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 8
	kx = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(cE)))
	kz = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = ky
	cG = kz
	goto ds
dC:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aB
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aA
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 8
	cN = 0
	goto x
dt:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	cH = kG
	goto du
dv:
	kI = m.G0
	cI = kI - 16
	m.G0 = cI
	kJ = *(*int32)(unsafe.Add(a, _consts[107]))
	az = kJ
	aA = cI
	goto dw
dx:
	if az == 0 {
		goto dD
	}
	kL = *(*int32)(unsafe.Add(a, _consts[108]))
	if kL == 0 {
		bv = az
		goto w
	}
	m.StepsLeft = b - 1
	cJ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cJ
	aB = cJ
	goto dy
dD:
	bv = 28489568
	goto w
dz:
	m.StepsLeft = b - 1
	kN = Fn11085(m, aB)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto dC
	}
	cL = kN
	goto dA
dB:
	m.G0 = aA + 16
	cN = bv
	goto x
bv:
	k1 = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	aC = k1
	goto bw
bx:
	k3 = m.G1
	if k3 == 2 {
		goto dE
	}
	aD = aC
dF:
	la = m.G1
	lb = m.G1
	if lb == 2 {
		goto dG
	}
	cO = 0
dH:
	if base.B2i32(la == 0)|base.B2i32(cO == 0) != 0 {
		goto dI
	}
	cQ = aD
dJ:
	lk = m.G1
	if lk == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lv = m.G1
	if lv == 1 {
		d = aC
		e = i
		f = h
		g = 34
		goto a
	}
	aE = cS
	goto by
dE:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	aD = k9
	goto dF
dL:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	cR = 4
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + cR
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = aD
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + cR
	cS = 0
	goto y
dG:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	cO = lh
	goto dH
dI:
	cP = 1
	m.StepsLeft = b - 1
	li = Fn4345(m, aD, cP, 10)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == cP {
		goto dL
	}
	cQ = li
	goto dJ
dK:
	cS = cQ
	goto y
bz:
	lx = m.G1
	if lx == 2 {
		goto dM
	}
	bx = aE
	aG = 25199293
	by = 4971
	bz = -1
dN:
	lG = m.G1
	if lG == 2 {
		goto dO
	}
	bA = 0
dP:
	lN = m.G1
	cT = 0
	if base.B2i32(lN == cT)|base.B2i32(bA == cT) != 0 {
		goto dQ
	}
	bB = aG
dR:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(bA == 1) != 0 {
		goto dS
	}
z:
	l1 = m.G1
	if l1 == 1 {
		d = aE
		e = i
		f = h
		g = 35
		goto a
	}
	goto bA
dM:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 16
	lB = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(aF)))
	lD = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bx = lC
	aG = lD
	by = lE
	bz = lF
	goto dN
A:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = cW
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bx
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bz
	lY = m.G2
	lZ = m.G2
	l0 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l0 + 16
	goto z
dO:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	bA = lM
	goto dP
dQ:
	m.StepsLeft = b - 1
	lO = Fn9885(m, aG)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		cV = aG
		cW = 0
		goto A
	}
	bB = lO
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn10852(m, bx, bB, by, bz, 2)
	a = m.M
	b = m.StepsLeft
	cU = 1
	lR = m.G1
	if lR == cU {
		cV = bB
		cW = cU
		goto A
	}
	goto z
bB:
	l3 = *(*int32)(unsafe.Add(a, _consts[109]))
	aI = l3
	goto bC
bD:
	cX = 0
	m.StepsLeft = b - 1
	l5 = Fn10835(m, aI, 2961, cX, cX)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		d = aI
		e = i
		f = h
		g = 36
		goto a
	}
	J = l5
	goto bE
bF:
	l8 = *(*int32)(unsafe.Add(a, uint32(J)))
	l9 = *(*int32)(unsafe.Add(a, _consts[109]))
	l = l9
	K = int32(uint32(l8)>>18) & 3
	goto bG
bH:
	m.StepsLeft = b - 1
	mb = Fn10884(m, l, 2961, J, K, l)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		d = J
		e = l
		f = K
		g = 37
		goto a
	}
	cY = mb
	goto bI
bJ:
	me = *(*int32)(unsafe.Add(a, _consts[109]))
	aJ = me
	goto bK
bL:
	cZ = 0
	m.StepsLeft = b - 1
	mg = Fn10835(m, aJ, 157, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		d = aJ
		e = l
		f = K
		g = 38
		goto a
	}
	L = mg
	goto bM
bN:
	mj = *(*int32)(unsafe.Add(a, uint32(L)))
	mk = *(*int32)(unsafe.Add(a, _consts[109]))
	n = mk
	N = int32(uint32(mj)>>18) & 3
	goto bO
bP:
	m.StepsLeft = b - 1
	mm = Fn10884(m, n, 157, L, N, n)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		d = L
		e = n
		f = N
		g = 39
		goto a
	}
	c0 = mm
	goto bQ
bR:
	mp = *(*int32)(unsafe.Add(a, _consts[109]))
	aK = mp
	goto bS
bT:
	c1 = 0
	m.StepsLeft = b - 1
	mr = Fn10835(m, aK, 158, c1, c1)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		d = aK
		e = n
		f = N
		g = 40
		goto a
	}
	aL = mr
	goto bU
bV:
	mu = *(*int32)(unsafe.Add(a, uint32(aL)))
	mv = *(*int32)(unsafe.Add(a, _consts[109]))
	aM = mv
	bC = int32(uint32(mu)>>18) & 3
	goto bW
bX:
	m.StepsLeft = b - 1
	mx = Fn10884(m, aM, 158, aL, bC, aM)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		d = aL
		e = aM
		f = bC
		g = 41
		goto a
	}
	goto b
	goto b
}
func Fn11112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dr, ds, dt, du, dv, y, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var V, W, b5, N, F, z, D, C, b6, dF, dG, dH, dI, dJ, dK, dL int32
	var e, dM, dN, b7, X, Y, dO, ak, dP, b8, u, dQ, b9, dR, ca, cb int32
	var cc, aO, aP, dS, al, aQ, aR, dT, cd, ce, dU, dV, aS, cf, aT, dW int32
	var aU, dX, cg, dY, dZ, d0, d1, d2, d3, d4, ch, d5, d6, d7, d8, d9 int32
	var ea, eb, ci, ec, ed, am, ee, cj, ef, eg, aV, eh, ei, ej, ek, el int32
	var em, ck, en, eo, ep, eq, er, cl, cm, es, cn, s, c, Z, et, eu int32
	var ev, O, ew, ex, ey, co, v, aW, ez, eA, eB, P, eC, cp, eD, cq int32
	var cr, aX, t, eE, eF, eG, Q, eH, cs, eI, ct, cu, aY, d, eJ, eK int32
	var eL, R, eM, cv, eN, cw, cx, aZ, f, eO, eP, eQ, aa, eR, eS, cy int32
	var g, an, eT, eU, cz, ao, eV, ap, cA, eW, eX, eY, eZ, cB, G, e0 int32
	var e1, e2, a0, e3, e4, cC, a1, H, e5, e6, e7, cD, a2, a3, e8, e9 int32
	var fa, cE, aq, ar, fb, fc, fd, cF, fe, cG, cH, a4, a5, ff, cI, cJ int32
	var a6, fg, fh, fi, a7, fj, S, cK, ab, fk, as, cL, fl, fm, fn, fo int32
	var cM, at, fp, fq, fr, cN, fs, cO, cP, cQ, a8, a9, ft, au, cR, cS int32
	var ba, bb, fu, fv, fw, bc, fx, T, I, cT, ac, fy, cU, ad, U, fz int32
	var cV, fA, fB, fC, cW, av, fD, fE, fF, cX, fG, cY, cZ, c0, c1, bd int32
	var be, bf, fH, fI, fJ, ae, c2, c3, bg, bh, fK, fL, fM, bi, fN, af int32
	var aw, c4, c5, ax, fO, fP, fQ, bj, ag, ah, fR, c6, fS, fT, fU, c7 int32
	var ay, fV, fW, fX, bk, A, bl, bm, bn, fY, fZ, ai, f0, bo, f1, f2 int32
	var c8, az, f3, bp, c9, f4, f5, bq, da, f6, f7, br, db, f8, f9, dc int32
	var aA, ga, bs, bt, aB, gb, gc, gd, bu, bv, bw, bx, by, ge, gf, gg int32
	var bz, gh, aC, bA, bB, bC, bD, bE, bF, bG, gi, dd, gj, gk, gl, gm int32
	var gn, bH, gp, gq, gr, aD, bI, bJ, gs, gt, gu, gv, gw, gx, gy, bK int32
	var gz, de, gA, gB, bL, gC, df, gD, gE, dg, dh, gF, gG, gH, gI, gJ int32
	var gK, bM, gL, gM, gN, gO, gP, bN, bO, bP, bQ, bR, bS, bT, bU, gQ int32
	var di, dj, bV, gR, gS, gT, dk, w, gU, h, i, j, k, l, n, o int32
	var p, q, gV, gW, gX, gY, gZ, g0, B, g1, g2, g3 int32
	var g4, x, aE, dl, J, aj, K, aF, aG, dm, bW, aH, dn, do, L, dp int64
	var aI, bX, aJ, aK, dq, aL, bY, aM, bZ, b0, aN, b1, b2, b3, b4, r int64
	_ = fW
	E = 0
	dr = m.G1
	if dr == 2 {
		goto l
	}
	V = l0
	W = l1
	b5 = l2
	x = 0
	N = E
	F = E
	z = E
	D = E
	C = E
	b6 = E
m:
	dF = m.G1
	if dF == 2 {
		goto n
	}
	e = E
o:
	dM = m.G1
	if dM == 0 {
		goto p
	}
	X = b5
	Y = b6
q:
	dO = m.G1
	if dO == 0 {
		goto r
	}
	ak = V
s:
	dP = m.G1
	if dP == 0 {
		goto t
	}
	al = ak
	aQ = W
	aR = X
u:
	dT = m.G1
	cd = 0
	if base.B2i32(dT == cd)|base.B2i32(e == cd) != 0 {
		goto v
	}
w:
	dV = m.G1
	if dV == 0 {
		goto x
	}
	aS = al
	cf = aQ
	aT = aR
y:
	dW = m.G1
	if dW != 0 {
		goto z
	}
	aU = 2
A:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	cn = aS
C:
	s = cn
	c = aU
	Z = aT
c:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	O = Z
E:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	v = O
	aW = N
G:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	P = aW
I:
	eC = m.G1
	if eC == 0 {
		goto J
	}
	aX = P
	t = F
K:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	Q = aX
M:
	eH = m.G1
	if eH == 0 {
		goto N
	}
	aY = Q
	d = D
O:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	R = aY
Q:
	eM = m.G1
	if eM == 0 {
		goto R
	}
	aZ = R
	f = C
S:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	aa = aZ
U:
	eR = m.G1
	if eR == 0 {
		goto V
	}
	g = aa
	an = z
W:
	eT = m.G1
	if eT == 0 {
		goto X
	}
	ao = an
Y:
	eV = m.G1
	if eV == 0 {
		goto Z
	}
	J = x
	ap = ao
aa:
	cA = 1
	eW = m.G1
	if eW|ap == 0 {
		G = base.I32_wrap_i64(J)<<(uint(cA)%32) | cA
		goto ab
	}
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
	cB = ap
ad:
	G = cB
ab:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
	a0 = v
af:
	e3 = m.G1
	if e3 == 0 {
		goto ag
	}
	a1 = a0
	K = J
	H = G
ah:
	e5 = m.G1
	if e5 == 0 {
		goto ai
	}
	a2 = a1
	aF = K
	a3 = H
aj:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
	cE = a2
al:
	aG = aF
	aq = a3
	ar = cE
am:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 10) != 0 {
		goto an
	}
	cF = ar
ao:
	fe = m.G1
	if fe == 0 {
		goto ap
	}
	cH = cF
aq:
	a4 = cH
	dm = aG
	a5 = aq
ar:
	ff = m.G1
	if ff == 0 {
		goto as
	}
	a6 = s
	aH = dm
at:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 11) != 0 {
		goto au
	}
	a7 = a6
av:
	fj = m.G1
	if fj == 0 {
		w = a7
		goto b
	}
	S = a7
	cK = a4
	dn = aH
	ab = a5
aw:
	fk = m.G1
	if fk == 0 {
		goto ax
	}
	as = cK
	L = dn
ay:
	cL = 1
	fl = m.G1
	if fl|as == 0 {
		at = base.I32_wrap_i64(L)<<(uint(cL)%32) | cL
		goto az
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
	cM = as
aB:
	at = cM
az:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 13) != 0 {
		goto aC
	}
	cN = at
aD:
	fs = m.G1
	if fs == 0 {
		goto aE
	}
	cP = cN
aF:
	cQ = S
	a8 = cP
	dp = L
	a9 = ab
aG:
	ft = m.G1
	if ft == 0 {
		goto aH
	}
	ba = cQ
	bb = c
	aI = dp
aI:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(e == 14) != 0 {
		goto aJ
	}
	bc = ba
aK:
	fx = m.G1
	if fx == 0 {
		w = bc
		goto b
	}
	T = bc
	I = bb
	cT = a8
	bX = aI
	ac = a9
aL:
	fy = m.G1
	if fy == 0 {
		goto aM
	}
	ad = cT
	U = t
aN:
	fz = m.G1
	if fz == 0 {
		goto aO
	}
	aJ = bX
aP:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 15) != 0 {
		goto aQ
	}
	cW = ad
aR:
	aK = aJ
	av = cW
aS:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 16) != 0 {
		goto aT
	}
	cX = av
aU:
	fG = m.G1
	if fG == 0 {
		goto aV
	}
	cZ = cX
aW:
	c0 = T
	c1 = I
	bd = cZ
	dq = aK
	be = U
	bf = ac
aX:
	fH = m.G1
	if fH == 0 {
		goto aY
	}
	bg = c0
	bh = c1
	aL = dq
aZ:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 17) != 0 {
		goto a0
	}
	bi = bg
a1:
	fN = m.G1
	if fN == 0 {
		w = bi
		goto b
	}
	af = bi
	aw = bh
	c4 = bd
	bY = aL
	c5 = be
	ax = bf
a2:
	fO = m.G1
	if fO == 0 {
		goto a3
	}
	ag = c4
	ah = c5
a4:
	fR = m.G1
	if fR == 0 {
		goto a5
	}
	aM = bY
a6:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 18) != 0 {
		goto a7
	}
	c7 = ag
a8:
	bZ = aM
	ay = c7
a9:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 19) != 0 {
		goto ba
	}
bb:
	bk = af
	A = aw
	bl = ay
	b0 = bZ
	bm = ah
	bn = ax
bc:
	fY = m.G1
	if fY == 0 {
		goto bd
	}
	aB = bk
be:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 20) != 0 {
		goto bf
	}
bg:
	gd = m.G1
	if gd == 0 {
		goto bh
	}
	bu = aB
	bv = A
	bw = bl
	aN = b0
	bx = bm
	by = bn
bi:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 21) != 0 {
		goto bj
	}
	bz = bu
bk:
	gh = m.G1
	if gh == 0 {
		w = bz
		goto b
	}
	aC = bz
	bA = bv
	bB = bw
	b1 = aN
	bC = g
	bD = bx
	bE = by
	bF = d
	bG = f
bl:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(e == 22) != 0 {
		goto bm
	}
bn:
	gP = m.G1
	if gP == 0 {
		goto bo
	}
	bN = aC
	bO = bA
	bP = bB
	b2 = b1
	bQ = bC
	bR = bD
	bS = bE
	bT = bF
	bU = bG
e:
	gQ = m.G1
	if gQ == 0 {
		goto bp
	}
	bV = bN
	b4 = b2
bq:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(e == 23) != 0 {
		goto br
	}
	dk = bV
bs:
	w = dk
b:
	gU = m.G1
	if gU == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 44
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(y)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = dw
	W = dE
	b5 = dx
	x = g4
	N = dy
	F = dz
	z = dA
	D = dB
	C = dC
	b6 = dD
	goto m
a:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = q
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = Y
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 44
	m.StepsLeft = b
	return 0
n:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	e = dL
	goto o
p:
	dN = m.G0
	b7 = dN - 16
	m.G0 = b7
	X = base.B2i32(2 <= uint32(V))
	Y = b7
	goto q
r:
	if X != 0 {
		aC = V
		bA = W
		bB = X
		b1 = x
		bC = N
		bD = F
		bE = z
		bF = D
		bG = C
		goto bl
	}
	ak = base.B2i32(V != 1)
	goto s
t:
	if ak != 0 {
		aS = ak
		cf = W
		aT = X
		goto y
	}
	b8 = 2
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	if u&255 == 14 {
		goto bu
	}
	dQ = base.B2i32(u == 0)
	if u == 0 {
		aO = dQ
		aP = u
		goto f
	}
	b9 = u & 3
	if b9 != 0 {
		aO = b9
		aP = u
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if dR&31 == 20 {
		goto bv
	}
	ca = 2
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	cc = base.B2i32(cb&31 == 8)
	if cb&31 == 8 {
		s = u
		c = ca
		Z = cc
		goto c
	}
	aO = ca
	aP = cc
f:
	dS = *(*int32)(unsafe.Add(a, _consts[96]))
	al = dS
	aQ = aO
	aR = aP
	goto u
bu:
	s = b8
	c = u
	Z = u
	goto c
bv:
	s = b8
	c = u
	Z = u
	goto c
v:
	ce = 0
	m.StepsLeft = b - 1
	Fn4979(m, al, 25234991, ce)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		h = al
		i = aQ
		j = aR
		r = x
		k = N
		l = F
		n = z
		o = D
		p = C
		q = ce
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aU = cf
	goto A
B:
	cg = 0
	dY = m.G1
	if dY == 2 {
		goto bw
	}
	ch = cg
bx:
	d5 = m.G1
	if d5 == 2 {
		goto by
	}
	ci = cg
bz:
	ec = m.G1
	if ec == 0 {
		goto bA
	}
	am = ch
bB:
	ee = m.G1
	cj = 0
	if base.B2i32(ee == cj)|base.B2i32(ci == cj) != 0 {
		goto bC
	}
	aV = am
bD:
	eh = m.G1
	if eh == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cm = 1
	es = m.G1
	if es == cm {
		h = aS
		i = aU
		j = aT
		r = x
		k = N
		l = F
		n = z
		o = D
		p = C
		q = cm
		goto a
	}
	cn = cl
	goto C
bw:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ch = d4
	goto bx
bF:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + ck
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = am
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + ck
	cl = 0
	goto g
by:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ci = eb
	goto bz
bA:
	ed = *(*int32)(unsafe.Add(a, _consts[2]))
	am = ed
	goto bB
bC:
	m.StepsLeft = b - 1
	ef = Fn5542(m, am, 8, 40)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bF
	}
	aV = ef
	goto bD
bE:
	*(*int64)(unsafe.Add(a, uint32(aV+12))) = 2
	cl = aV
	goto g
D:
	m.StepsLeft = b - 1
	eu = Fn9884(m, 25194953, 28)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = s
		i = c
		j = Z
		r = x
		k = N
		l = F
		n = z
		o = D
		p = C
		q = 2
		goto a
	}
	O = eu
	goto E
F:
	ex = base.B2i32(O&1 == 0)
	if O&1 == 0 {
		goto bG
	}
	co = O<<8 | 14
bH:
	v = co
	aW = ex
	goto G
bG:
	m.StepsLeft = b - 1
	ey = Fn9892(m, O)
	a = m.M
	b = m.StepsLeft
	co = ey
	goto bH
H:
	m.StepsLeft = b - 1
	eA = Fn9884(m, 25197600, 21)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		h = s
		i = c
		j = v
		r = x
		k = aW
		l = F
		n = z
		o = D
		p = C
		q = 3
		goto a
	}
	P = eA
	goto I
J:
	if P&1 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	eD = Fn9892(m, P)
	a = m.M
	b = m.StepsLeft
	cq = P
	cr = eD
bJ:
	aX = cq
	t = cr
	goto K
bI:
	cp = P << 8
	cq = cp
	cr = cp | 14
	goto bJ
L:
	m.StepsLeft = b - 1
	eF = Fn9884(m, 25258304, 17)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		h = s
		i = c
		j = v
		r = x
		k = aX
		l = t
		n = z
		o = D
		p = C
		q = 4
		goto a
	}
	Q = eF
	goto M
N:
	if Q&1 != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	eI = Fn9892(m, Q)
	a = m.M
	b = m.StepsLeft
	ct = Q
	cu = eI
bL:
	aY = ct
	d = cu
	goto O
bK:
	cs = Q << 8
	ct = cs
	cu = cs | 14
	goto bL
P:
	m.StepsLeft = b - 1
	eK = Fn9884(m, 25285073, 13)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = s
		i = c
		j = v
		r = x
		k = aY
		l = t
		n = z
		o = d
		p = C
		q = 5
		goto a
	}
	R = eK
	goto Q
R:
	if R&1 != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	eN = Fn9892(m, R)
	a = m.M
	b = m.StepsLeft
	cw = R
	cx = eN
bN:
	aZ = cw
	f = cx
	goto S
bM:
	cv = R << 8
	cw = cv
	cx = cv | 14
	goto bN
T:
	m.StepsLeft = b - 1
	eP = Fn9884(m, 25253810, 16)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		h = s
		i = c
		j = v
		r = x
		k = aZ
		l = t
		n = z
		o = d
		p = f
		q = 6
		goto a
	}
	aa = eP
	goto U
V:
	if aa&1 != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	eS = Fn9892(m, aa)
	a = m.M
	b = m.StepsLeft
	cy = eS
bP:
	g = cy
	an = base.B2i32(c != v)
	goto W
bO:
	cy = aa<<8 | 14
	goto bP
X:
	if an != 0 {
		ao = base.B2i32(s == 2)
		goto Y
	}
	aE = *(*int64)(unsafe.Add(a, _consts[111]))
	eU = base.B2i32(1073741823 < uint64(aE))
	if 1073741823 < uint64(aE) {
		bu = eU
		bv = c
		bw = v
		aN = aE
		bx = t
		by = an
		goto bi
	}
	cz = 1
	w = base.I32_wrap_i64(aE)<<(uint(cz)%32) | cz
	goto b
Z:
	if ao != 0 {
		a1 = v
		K = x
		H = ao
		goto ah
	}
	dl = *(*int64)(unsafe.Add(a, _consts[111]))
	J = dl
	ap = base.B2i32(1073741823 < uint64(dl))
	goto aa
ac:
	m.StepsLeft = b - 1
	eY = Fn4160(m, J)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = s
		i = c
		j = v
		r = J
		k = g
		l = t
		n = ap
		o = d
		p = f
		q = 7
		goto a
	}
	cB = eY
	goto ad
ae:
	m.StepsLeft = b - 1
	e1 = Fn5930(m, s, v, G)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		h = s
		i = c
		j = v
		r = J
		k = g
		l = t
		n = G
		o = d
		p = f
		q = 8
		goto a
	}
	a0 = e1
	goto af
ag:
	if c == t {
		bN = s
		bO = c
		bP = a0
		b2 = J
		bQ = g
		bR = t
		bS = G
		bT = d
		bU = f
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, _consts[110]))
	e4 = base.B2i32(1073741823 < uint64(aj))
	if 1073741823 < uint64(aj) {
		a2 = e4
		aF = aj
		a3 = G
		goto aj
	}
	cC = 1
	aG = aj
	aq = G
	ar = base.I32_wrap_i64(aj)<<(uint(cC)%32) | cC
	goto am
ai:
	if c == t {
		bN = s
		bO = c
		bP = a1
		b2 = K
		bQ = g
		bR = t
		bS = H
		bT = d
		bU = f
		goto e
	}
	e6 = base.B2i32(c == d)
	if c == d {
		a4 = e6
		dm = K
		a5 = H
		goto ar
	}
	e7 = base.B2i32(c == f)
	if c == f {
		cQ = s
		a8 = e7
		dp = K
		a9 = H
		goto aG
	}
	cD = base.B2i32(c == g)
	if c == g {
		c0 = s
		c1 = c
		bd = cD
		dq = K
		be = t
		bf = H
		goto aX
	}
	bk = s
	A = c
	bl = cD
	b0 = K
	bm = t
	bn = H
	goto bc
ak:
	m.StepsLeft = b - 1
	e9 = Fn4160(m, aF)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		h = s
		i = c
		j = a2
		r = aF
		k = g
		l = t
		n = a3
		o = d
		p = f
		q = 9
		goto a
	}
	cE = e9
	goto al
an:
	m.StepsLeft = b - 1
	fc = Fn5930(m, s, t, ar)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		h = s
		i = c
		j = ar
		r = aG
		k = g
		l = t
		n = aq
		o = d
		p = f
		q = 10
		goto a
	}
	cF = fc
	goto ao
ap:
	cG = base.B2i32(c != d)
	if c != d {
		S = s
		cK = cG
		dn = aG
		ab = aq
		goto aw
	}
	cH = cG
	goto aq
as:
	bW = *(*int64)(unsafe.Add(a, _consts[112]))
	cI = base.B2i32(1073741823 < uint64(bW))
	if cI != 0 {
		a6 = cI
		aH = bW
		goto at
	}
	cJ = 1
	w = base.I32_wrap_i64(bW)<<(uint(cJ)%32) | cJ
	goto b
au:
	m.StepsLeft = b - 1
	fh = Fn4160(m, aH)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = a6
		i = c
		j = a4
		r = aH
		k = g
		l = t
		n = a5
		o = d
		p = f
		q = 11
		goto a
	}
	a7 = fh
	goto av
ax:
	do = *(*int64)(unsafe.Add(a, _consts[112]))
	as = base.B2i32(1073741823 < uint64(do))
	L = do
	goto ay
aA:
	m.StepsLeft = b - 1
	fn = Fn4160(m, L)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = S
		i = c
		j = as
		r = L
		k = g
		l = t
		n = ab
		o = d
		p = f
		q = 12
		goto a
	}
	cM = fn
	goto aB
aC:
	m.StepsLeft = b - 1
	fq = Fn5930(m, S, d, at)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		h = S
		i = c
		j = at
		r = L
		k = g
		l = t
		n = ab
		o = d
		p = f
		q = 13
		goto a
	}
	cN = fq
	goto aD
aE:
	cO = base.B2i32(c != f)
	if c != f {
		T = S
		I = c
		cT = cO
		bX = L
		ac = ab
		goto aL
	}
	cP = cO
	goto aF
aH:
	au = *(*int32)(unsafe.Add(a, _consts[113]))
	cR = base.B2i32(1073741823 < uint32(au))
	if cR != 0 {
		ba = au
		bb = cR
		aI = base.I64_extend_i32_u(au)
		goto aI
	}
	cS = 1
	w = au<<(uint(cS)%32) | cS
	goto b
aJ:
	m.StepsLeft = b - 1
	fv = Fn4160(m, aI)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		h = ba
		i = bb
		j = a8
		r = aI
		k = g
		l = t
		n = a9
		o = d
		p = f
		q = 14
		goto a
	}
	bc = fv
	goto aK
aM:
	cU = *(*int32)(unsafe.Add(a, _consts[113]))
	ad = cU
	U = base.B2i32(1073741823 < uint32(cU))
	goto aN
aO:
	cV = 1
	if U == 0 {
		aK = bX
		av = ad<<(uint(cV)%32) | cV
		goto aS
	}
	aJ = base.I64_extend_i32_u(ad)
	goto aP
aQ:
	m.StepsLeft = b - 1
	fB = Fn4160(m, aJ)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = T
		i = I
		j = ad
		r = aJ
		k = g
		l = U
		n = ac
		o = d
		p = f
		q = 15
		goto a
	}
	cW = fB
	goto aR
aT:
	m.StepsLeft = b - 1
	fE = Fn5930(m, T, f, av)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = T
		i = I
		j = av
		r = aK
		k = g
		l = U
		n = ac
		o = d
		p = f
		q = 16
		goto a
	}
	cX = fE
	goto aU
aV:
	cY = base.B2i32(I != g)
	if I != g {
		af = T
		aw = I
		c4 = cY
		bY = aK
		c5 = U
		ax = ac
		goto a2
	}
	cZ = cY
	goto aW
aY:
	fI = *(*int32)(unsafe.Add(a, _consts[114]))
	fJ = *(*int32)(unsafe.Add(a, _consts[115]))
	if fJ != 0 {
		goto bQ
	}
	ae = 0
bR:
	c2 = base.B2i32(1073741823 < uint32(ae))
	if c2 == 0 {
		goto bS
	}
	bg = ae
	bh = c2
	aL = base.I64_extend_i32_u(ae)
	goto aZ
bQ:
	ae = fI
	goto bR
bS:
	c3 = 1
	w = ae<<(uint(c3)%32) | c3
	goto b
a0:
	m.StepsLeft = b - 1
	fL = Fn4160(m, aL)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = bg
		i = bh
		j = bd
		r = aL
		k = g
		l = be
		n = bf
		o = d
		p = f
		q = 17
		goto a
	}
	bi = fL
	goto a1
a3:
	fP = *(*int32)(unsafe.Add(a, _consts[114]))
	fQ = *(*int32)(unsafe.Add(a, _consts[115]))
	if fQ != 0 {
		goto bT
	}
	bj = 0
bU:
	ag = bj
	ah = base.B2i32(1073741823 < uint32(bj))
	goto a4
bT:
	bj = fP
	goto bU
a5:
	c6 = 1
	if ah == 0 {
		bZ = bY
		ay = ag<<(uint(c6)%32) | c6
		goto a9
	}
	aM = base.I64_extend_i32_u(ag)
	goto a6
a7:
	m.StepsLeft = b - 1
	fT = Fn4160(m, aM)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = af
		i = aw
		j = ag
		r = aM
		k = g
		l = ah
		n = ax
		o = d
		p = f
		q = 18
		goto a
	}
	c7 = fT
	goto a8
ba:
	m.StepsLeft = b - 1
	fW = Fn5930(m, af, g, ay)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = af
		i = aw
		j = ay
		r = bZ
		k = g
		l = ah
		n = ax
		o = d
		p = f
		q = 19
		goto a
	}
	goto bb
bd:
	if A == 2 {
		w = bk
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = 0
	f0 = m.G0
	bo = f0 - 16
	if A == ai {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f1&31 != 20 {
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bt = f2
h:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt
	aB = fZ
	goto be
d:
	if 44799 < uint32(A) {
		goto bV
	}
	c8 = 8
bW:
	az = int32(uint32(A) >> (uint(c8) % 32))
	if az == 0 {
		bs = ai
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(f3) <= uint32(az) {
		bs = ai
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bp
	c9 = bp + 20
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+16))))
	if f4&1 == 0 {
		goto bX
	}
	bq = c9
bY:
	da = int32(uint32(az) >> 9)
	f6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(f6) <= uint32(da) {
		aA = ai
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = *(*int32)(unsafe.Add(a, uint32(f7+da<<2)))
	if br == 0 {
		aA = ai
		goto j
	}
	db = br + 20
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(br+16))))
	if f8&1 == 0 {
		goto bZ
	}
	dc = db
b0:
	aA = dc + az&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bo + 12
	if aA == 0 {
		goto b1
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	bs = ga
i:
	bt = bs
	goto h
bV:
	c8 = 12
	goto bW
bX:
	f5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	bq = f5
	goto bY
bZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = f9
	goto b0
b1:
	bt = 0
	goto h
bf:
	m.StepsLeft = b - 1
	Fn4979(m, aB, 25386101, Y)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		h = aB
		i = A
		j = bl
		r = b0
		k = g
		l = bm
		n = bn
		o = d
		p = f
		q = 20
		goto a
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	gf = Fn4160(m, aN)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = bu
		i = bv
		j = bw
		r = aN
		k = g
		l = bx
		n = by
		o = d
		p = f
		q = 21
		goto a
	}
	bz = gf
	goto bk
bm:
	dd = 0
	gj = m.G1
	if gj == 2 {
		goto b2
	}
	aD = aC
	bI = dd
	bJ = 1
b3:
	gs = m.G1
	if gs == 2 {
		goto b4
	}
	bK = dd
b5:
	gz = m.G1
	de = 0
	if base.B2i32(gz == de)|base.B2i32(bK == de) != 0 {
		goto b6
	}
	bL = aD
b7:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bK == 1) != 0 {
		goto b8
	}
b9:
	gE = m.G1
	if gE == 0 {
		goto ca
	}
cb:
	gO = m.G1
	if gO == 1 {
		h = aC
		i = bA
		j = bB
		r = b1
		k = bC
		l = bD
		n = bE
		o = bF
		p = bG
		q = 22
		goto a
	}
	goto bn
b2:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bH)))
	gq = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aD = gp
	bI = gq
	bJ = gr
	goto b3
k:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = dh
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dg
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bJ
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 12
	goto cb
b4:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bK = gy
	goto b5
b6:
	m.StepsLeft = b - 1
	gA = Fn10738(m, aD, bI, bJ)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		dg = aD
		dh = 0
		goto k
	}
	bL = gA
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5150(m, bL)
	a = m.M
	b = m.StepsLeft
	df = 1
	gD = m.G1
	if gD == df {
		dg = bL
		dh = df
		goto k
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	b3 = *(*int64)(unsafe.Add(a, _consts[110]))
	di = base.B2i32(1073741823 < uint64(b3))
	if di != 0 {
		bV = di
		b4 = b3
		goto bq
	}
	dj = 1
	w = base.I32_wrap_i64(b3)<<(uint(dj)%32) | dj
	goto b
br:
	m.StepsLeft = b - 1
	gS = Fn4160(m, b4)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		h = bV
		i = bO
		j = bP
		r = b4
		k = bQ
		l = bR
		n = bS
		o = bT
		p = bU
		q = 23
		goto a
	}
	dk = gS
	goto bs
bt:
	m.G0 = Y + 16
	m.StepsLeft = b
	return w
}
func Fn11183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ik, il, im, in, io, c, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, ap, j int32
	var bz, g, e, h, aq, et, eu, ev, ew, cX, cY, bA, aw, ax, ay, az int32
	var ex, ey, bB, bC, aA, iM, iN, iO, iP, iQ, iR, iS, k, iT, ez, cZ int32
	var iU, eA, l, ar, P, c0, aU, iV, c1, eB, eC, eD, eE, bD, iW, iX int32
	var eF, iY, bE, eG, eH, eI, c2, eJ, iZ, eK, bF, i, bG, c3, Q, c4 int32
	var n, p, i0, i1, eL, i2, as, c5, i3, eM, i4, i5, i6, i7, i8, i9 int32
	var ja, eN, jb, c6, bH, bI, eO, eP, aB, eQ, eR, c7, eS, c8, eT, eU int32
	var jc, eV, jd, je, jf, jg, jh, ji, jj, jk, eW, R, jl, bJ, aC, jm int32
	var eX, c9, eY, eZ, e0, e1, e2, e3, e4, aD, aE, aF, e5, e6, e7, jn int32
	var e8, bK, e9, jo, fa, da, db, ab, at, au, jp, fb, bL, dc, dd, jq int32
	var fc, fd, fe, de, df, aV, aW, aX, jr, ff, js, jt, ju, jv, jw, jx int32
	var jy, jz, bM, jA, jB, jC, jD, jE, jF, jG, jH, fg, fh, jI, jJ, fi int32
	var jK, jL, jM, jN, jO, jP, fj, jQ, jR, jS, jT, jU, fk, fl, jV, fm int32
	var aY, jW, jX, fn, bN, jY, jZ, j0, dg, j1, fo, bO, fp, dh, fq, j2 int32
	var fr, fs, ft, fu, bP, bQ, bR, bS, aZ, j3, bT, fv, di, dj, j4, fw int32
	var fx, dk, dl, fy, dm, aG, dn, do, dp, dq, dr, j5, fz, fA, fB, fC int32
	var fD, fE, av, fF, fG, fH, fI, ac, S, ad, T, fJ, U, ds, fK, j6 int32
	var fL, bU, fM, fN, fO, j7, fP, fQ, dt, fR, du, V, ae, j8, bV, dv int32
	var dw, fS, fT, fU, dx, fV, fW, fX, dy, aH, aI, af, j9, fY, bW, ka int32
	var dz, dA, kb, dB, kc, kd, ke, kf, kg, fZ, kh, ki, f0, dC, kj, kk int32
	var kl, km, kn, ko, kp, dD, kq, kr, bX, ks, f1, kt, ku, a0, kv, f2 int32
	var kw, kx, f3, dE, ky, kz, f4, kA, kB, f5, f6, f7, kC, kD, kE, kF int32
	var kG, kH, f8, kI, kJ, kK, f9, kL, bY, a1, a2, ga, kM, gb, kN, a3 int32
	var gc, kO, bZ, kP, kQ, kR, kS, kT, a4, kU, kV, kW, kX, kY, W, aJ int32
	var a5, gd, a6, kZ, k0, k1, k2, k3, k4, k5, a7, k6, aK, k7, k8, ge int32
	var gf, dF, aL, aM, k9, b0, dG, dH, la, gg, lb, lc, gh, ld, gi, le int32
	var gj, b1, lf, lg, gk, lh, a8, li, lj, lk, ll, b2, b3, b4, lm, ln int32
	var lo, b5, b6, b7, b8, lp, lq, lr, ls, lt, lu, a9, lv, lw, lx, gl int32
	var ly, gm, gn, lz, gp, b9, gq, gr, gs, gt, gu, ca, cb, ba, gv, lA int32
	var cc, lB, cd, lC, lD, lE, lF, lG, bb, lH, lI, lJ, lK, lL, X, aN int32
	var bc, gw, bd, lM, lN, lO, lP, lQ, lR, lS, be, lT, aO, lU, lV, gx int32
	var gy, dI, aP, aQ, lW, ce, dJ, dK, lX, gz, lY, lZ, gA, l7, gB, l8 int32
	var gC, cf, l9, ma, gD, mb, bf, mc, md, me, mf, cg, ch, ci, mg, mh int32
	var mi, cj, ck, cl, cm, mj, mk, ml, mm, mn, mo, bg, mp, mq, mr, gE int32
	var ms, dL, mt, cn, dM, dN, dO, mu, gF, co, gG, gH, gI, mv, gJ, gK int32
	var gL, cp, bh, bi, bj, bk, aR, bl, mw, gM, gN, cq, gO, gP, gQ, gR int32
	var mx, gS, gT, gU, gV, cr, cs, ag, L, N, Y, ah, ai, aj, ak, al int32
	var Z, O, am, an, ao, my, gW, gX, gY, mz, aS, ct, mA, gZ, mB, cu int32
	var mC, mD, mE, mF, mG, cv, mH, mI, mJ, mK, o, g0, dP, bm, mL, mM int32
	var mN, mO, mP, mQ, mR, cw, mS, cx, mT, mU, g1, cy, cz, mV, g2, mW int32
	var mX, aa, mY, cA, mZ, m0, g3, cB, cC, m1, m2, g4, m3, g5, m4, m5 int32
	var g6, g7, g8, g9, ha, m6, hb, hc, hd, he, m7, m8, dQ, m9, na, nb int32
	var dR, dS, dT, dU, dV, nc, nd, ne, nf, ng, nh, cD, ni, nj, nk, hf int32
	var nl, aT, nm, nn, cE, hg, hh, bn, cF, bo, hi, no, hj, cG, bp, np int32
	var nq, cH, nr, ns, nt, hk, dW, nu, hl, hm, hn, dX, ho, hp, hq, hr int32
	var dY, dZ, d0, d1, nv, hs, d2, d3, cI, d4, d5, d6, nw, ht, hu, hv int32
	var hw, hx, hy, nx, hz, hA, ny, bq, cJ, br, bs, cK, cL, nz, d7, nA int32
	var nB, nC, nD, nE, bt, nF, nG, nH, nI, nJ, d8, cM, d9, ea, eb, nK int32
	var nL, nM, nN, nO, nP, nQ, ec, nR, hB, hC, nS, nT, cN, nU, nV, ed int32
	var hD, cO, ee, cP, hE, nW, nX, cQ, nY, nZ, cR, n0, n1, hF, n2, hG int32
	var hH, n3, hI, hJ, n4, hK, hL, hM, hN, hO, hP, n5, n6, n7, n8, n9 int32
	var oa, bu, ob, oc, od, hQ, oe, cS, of, og, oh, oi, oj, ok, bv, ol int32
	var om, on, oo, op, ef, eg, eh, cT, ei, oq, or, os, ot, ou, ov, ow int32
	var ej, ox, hR, oy, oz, ek, oA, hS, oB, oC, hT, hU, oD, oE, oF, oG int32
	var oH, oI, bw, oJ, oK, oL, oM, oN, el, hV, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, em, h6, h7, h8, h9, ia, ib, ic, oO, oP, oQ, oR int32
	var oS, oT, bx, oU, oV, oW, oX, oY, en, eo, ep, cU, eq, oZ, o0, o1 int32
	var o2, o3, o4, o5, er, o6, id, o7, o8, es, o9, ie, pa, pb, ig, ih int32
	var pc, pd, pe, pf, pg, ph, by, pi, pj, pk, pl, pm, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, pn, po, pp, pq, pr, ps, d, pt, pu, pv int32
	var ii, cV, cW, ij int64
	_ = kz
	f = 0
	ik = m.G1
	if ik == 2 {
		goto x
	}
	ap = l0
	j = l1
	bz = l2
	g = l3
	e = l4
	h = l5
	aq = l6
	et = f
	eu = f
	ev = f
	ew = f
	cX = f
	cY = f
	bA = f
	aw = f
	ax = f
	ay = f
	az = f
	ex = f
	ey = f
	bB = f
	bC = f
	aA = f
y:
	iM = m.G1
	if iM == 2 {
		goto z
	}
	k = f
A:
	iT = m.G1
	if iT == 0 {
		goto B
	}
	l = et
	ar = eu
	P = ev
	c0 = ew
	aU = ex
	cV = 0
C:
	iV = m.G1
	if iV == 0 {
		goto D
	}
	bF = l
	i = c0
	bG = cX
	c3 = cY
	Q = bA
	c4 = ey
	n = bB
	p = bC
E:
	i0 = m.G1
	if i0 == 0 {
		goto F
	}
	as = bF
	c5 = c4
G:
	i3 = m.G1
	eM = 0
	if base.B2i32(i3 == eM)|base.B2i32(k == eM) != 0 {
		goto H
	}
I:
	eW = as
	R = c5
J:
	jl = m.G1
	if jl == 0 {
		goto K
	}
	bJ = eW
	aC = aU
L:
	jm = m.G1
	if jm == 0 {
		goto M
	}
	eY = c3
	eZ = aw
	e0 = ax
N:
	e1 = bJ
	e2 = ar
	e3 = P
	e4 = bG
	aD = eY
	aE = eZ
	aF = e0
	e5 = ay
	e6 = az
	e7 = aA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = m.G1
	if jn == 0 {
		goto P
	}
	da = e1
	db = e2
	ab = e5
	at = e6
	au = e7
Q:
	jp = m.G1
	if jp|db == 0 {
		goto R
	}
	df = da
	aV = db
	aW = e3
	aX = e4
S:
	jr = m.G1
	if aF != 0 {
		goto T
	}
	ff = 1
U:
	if ff != 0 {
		goto V
	}
	aY = aF
W:
	jW = m.G1
	if jW == 0 {
		goto X
	}
	bN = df
Y:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(k == 2) != 0 {
		goto Z
	}
	dg = bN
aa:
	j1 = m.G1
	if j1 == 0 {
		fu = dg
		bP = aV
		bQ = aW
		bR = aX
		bS = aD
		aZ = aY
		goto ab
	}
	fo = dg
	bO = aV
	fp = aW
	dh = aX
	fq = aY
ac:
	j2 = m.G1
	if j2 == 0 {
		goto ad
	}
	fs = fo
	ft = aD
ae:
	fu = fs
	bP = bO
	bQ = fp
	bR = dh
	bS = ft
	aZ = fq
ab:
	j3 = m.G1
	if j3 == 0 {
		goto af
	}
	di = fu
	dj = aE
ag:
	j4 = m.G1
	if aZ != 0 {
		goto ah
	}
	fw = 1
ai:
	if fw == 0 {
		el = j
		hV = g
		hW = e
		hX = h
		hY = di
		hZ = bP
		h0 = bQ
		h1 = i
		h2 = bR
		h3 = bS
		h4 = Q
		h5 = dj
		em = aZ
		h6 = ab
		h7 = at
		h8 = aC
		h9 = R
		ia = n
		ib = p
		ic = au
		goto aj
	}
	fx = di
	dk = bP
	dl = bQ
	fy = bR
	dm = bS
	aG = Q
	dn = dj
	do = aZ
	dp = ab
	dq = at
	dr = au
ak:
	j5 = m.G1
	if j5 == 0 {
		goto al
	}
	fC = fx
	fD = fy
	fE = dn
	av = do
	fF = dq
am:
	fG = fC
	fH = dk
	fI = dl
	ac = fD
	S = dm
	ad = aG
	T = fE
	fJ = dp
	U = fF
	ds = aC
	fK = dr
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = m.G1
	if j6 == 0 {
		goto ao
	}
	dt = fG
	fR = fH
	du = fI
	V = fJ
	ae = fK
ap:
	j8 = m.G1
	if j8 == 0 {
		goto aq
	}
	dy = dt
	aH = fR
	aI = du
	af = ds
ar:
	j9 = m.G1
	if j9 == 0 {
		goto as
	}
	bW = dy
at:
	ka = m.G1
	if ka == 0 {
		goto au
	}
	dz = bW
	dA = aH
av:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(k == 3) != 0 {
		goto aw
	}
	bY = ac
ax:
	a1 = dz
	a2 = dA
	ga = aI
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = m.G1
	gb = 1
	kN = m.G1
	if kN != 0 {
		goto az
	}
	a3 = base.B2i32(int32(uint32(U)>>(uint(a1)%32))&gb == 0)
aA:
	if a3 != 0 {
		goto aB
	}
	gc = gb
aC:
	if gc != 0 {
		goto aD
	}
	gn = a3
aE:
	lz = m.G1
	if lz == 0 {
		goto aF
	}
	gr = a1
	gs = a2
	gt = gn
aG:
	gu = gr
	ca = gs
	cb = gt
	ba = bY
aH:
	gv = 1
	lA = m.G1
	if lA != 0 {
		goto aI
	}
	cc = T<<(uint(gv)%32) | gv
aJ:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(k == 5) != 0 {
		goto aK
	}
	dL = cc
aL:
	mt = m.G1
	if mt == 0 {
		cp = dL
		bh = ca
		bi = cb
		bj = ba
		bk = S
		aR = U
		bl = af
		goto f
	}
	cn = dL
	dM = ca
	dN = cb
	dO = ba
aM:
	mu = m.G1
	if mu == 0 {
		goto aN
	}
	gF = cn
	co = dM
	gG = dN
	gH = dO
	gI = af
aO:
	mv = m.G1
	if mv == 0 {
		goto aP
	}
	gK = gF
	gL = S
aQ:
	cp = gK
	bh = co
	bi = gG
	bj = gH
	bk = gL
	aR = U
	bl = gI
f:
	mw = m.G1
	if mw == 0 {
		goto aR
	}
	gP = cp
	gQ = ad
	gR = T
aS:
	mx = m.G1
	if mx == 0 {
		goto aT
	}
	gU = gP
	gV = bl
aU:
	cr = gU
	cs = bh
	ag = bi
	L = i
	N = bj
	Y = bk
	ah = gQ
	ai = gR
	aj = av
	ak = V
	al = aR
	Z = gV
	O = R
	am = n
	an = p
	ao = ae
g:
	my = m.G1
	if my == 0 {
		goto aV
	}
	aS = cr
	ct = cs
aW:
	mA = m.G1
	if aS != 0 {
		goto aX
	}
	gZ = 1
aY:
	if gZ != 0 {
		goto aZ
	}
	d2 = j
	d3 = g
	cI = e
	d4 = h
	d5 = aS
	d6 = ct
a0:
	nw = m.G1
	if base.B2i32(nw == 0)&base.B2i32(cI != Y) != 0 {
		bq = d2
		cJ = d3
		br = cI
		bs = d4
		cK = d5
		cL = d6
		goto a1
	}
	ht = d2
	hu = d3
	hv = cI
	hw = d4
	hx = d5
	hy = d6
a2:
	nx = m.G1
	if nx == 0 {
		goto a3
	}
	bq = ht
	cJ = hu
	br = hv
	bs = hw
	cK = hx
	cL = hy
a1:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(k == 8) != 0 {
		goto a4
	}
	cS = cJ
a5:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(k == 9) != 0 {
		goto a6
	}
a7:
	oN = m.G1
	if oN == 0 {
		goto a8
	}
	el = bq
	hV = cS
	hW = br
	hX = bs
	hY = cK
	hZ = cL
	h0 = ag
	h1 = L
	h2 = N
	h3 = Y
	h4 = ah
	h5 = ai
	em = aj
	h6 = ak
	h7 = al
	h8 = Z
	h9 = O
	ia = am
	ib = an
	ic = ao
aj:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(k == 10) != 0 {
		goto a9
	}
ba:
	pm = m.G1
	if pm == 0 {
		goto bb
	}
	m.StepsLeft = b
	return
x:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 92
	io = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+12))
	is = *(*int32)(unsafe.Add(a, uint32(c)+16))
	it = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = ip
	j = iL
	bz = iq
	g = ir
	e = is
	h = it
	aq = iu
	et = iv
	eu = iw
	ev = ix
	ew = iy
	cX = iz
	cY = iA
	bA = iB
	aw = iC
	ax = iE
	ay = iD
	az = iF
	ex = iG
	ey = iH
	bB = iI
	bC = iJ
	aA = iK
	goto y
a:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = K
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = J
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 92
	m.StepsLeft = b
	return
z:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	k = iS
	goto A
B:
	ez = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	iU = *(*int32)(unsafe.Add(a, uint32(cZ+24)))
	ii = *(*int64)(unsafe.Add(a, uint32(cZ+16)))
	eA = base.I32_wrap_i64(ii)
	l = eA
	ar = cZ
	P = iU
	c0 = eA & ez
	aU = ez
	cV = ii
	goto C
D:
	if c0 == 0 {
		goto bc
	}
	eD = 2
	eE = 255
	bE = base.I32_wrap_i64(int64(uint64(cV)>>48)) & eE
	eG = cX
	eH = cY
	eI = P + int32(uint32(l)>>22)&1020 + base.I32_wrap_i64(int64(uint64(cV)>>56))<<(uint(eD)%32) + base.I32_wrap_i64(int64(uint64(cV)>>32))&eE<<(uint(eD)%32) + int32(uint32(l)>>8)&4
	c2 = int32(uint32(l)>>1) & 127
bd:
	eJ = 0
	if bE != c2 {
		goto be
	}
	eK = eJ
bf:
	bF = base.B2i32(bE < 32)
	i = bE
	bG = eG
	c3 = eH
	Q = c2
	c4 = eJ
	n = eI
	p = eK
	goto E
bg:
	bD = 0
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if iW&48 == bD {
		cr = l
		cs = ar
		ag = P
		L = bD
		N = c1
		Y = bD
		ah = bA
		ai = aw
		aj = ax
		ak = ay
		al = az
		Z = aU
		O = eB
		am = bB
		an = bC
		ao = aA
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l+32)))
	eF = *(*int32)(unsafe.Add(a, uint32(l+24)))
	iY = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bE = eF
	eG = c1
	eH = bD
	eI = P + (iX-eF)<<2
	c2 = iY
	goto bd
bc:
	c1 = 2
	eB = 0
	if l != -24 {
		goto bg
	}
	eC = 0
	cr = l
	cs = ar
	ag = P
	L = eC
	N = c1
	Y = eC
	ah = bA
	ai = aw
	aj = ax
	ak = ay
	al = az
	Z = aU
	O = eB
	am = bB
	an = bC
	ao = aA
	goto g
be:
	iZ = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	eK = P + iZ<<2
	goto bf
F:
	if bF != 0 {
		eW = bF
		R = c4
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	eL = 4
	i2 = *(*int32)(unsafe.Add(a, uint32(i1+eL)))
	as = i<<2 + aq + eL
	c5 = i2
	goto G
H:
	i4 = m.G1
	if i4 == 2 {
		goto bh
	}
	eN = 0
bi:
	jb = m.G1
	if jb == 0 {
		goto bj
	}
bk:
	jc = m.G1
	eV = 0
	if base.B2i32(jc == eV)|base.B2i32(eN == eV) != 0 {
		goto bl
	}
bm:
	je = m.G1
	if je == 0 {
		goto bn
	}
k:
	jk = m.G1
	if jk == 1 {
		q = j
		r = g
		s = e
		t = h
		u = as
		v = ar
		w = P
		x = i
		y = bG
		z = c3
		A = Q
		B = aw
		C = ax
		D = ay
		E = az
		F = aU
		G = c5
		H = n
		I = p
		J = aA
		K = 0
		goto a
	}
	goto I
bo:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	goto k
bh:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	eN = ja
	goto bi
bj:
	c6 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	if uint32(bH) < uint32(as) {
		goto bp
	}
bq:
	goto k
bp:
	if uint32(c6) <= uint32(as+28) {
		goto bk
	}
	bI = (as - bH) >> 2
	if bI <= 0 {
		goto l
	}
	eO = bI & 7
	eP = 0
	if 8 <= uint32(bI) {
		goto br
	}
	eS = eP
bs:
	c8 = bH + eS<<2
	eT = eO
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = 2
	eU = eT - 1
	if eU != 0 {
		c8 = c8 + 4
		eT = eU
		goto bt
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c6+4))) = as
	goto bq
br:
	aB = bH
	eQ = eP
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aB))) = cW
	*(*int64)(unsafe.Add(a, uint32(aB+24))) = cW
	*(*int64)(unsafe.Add(a, uint32(aB+16))) = cW
	eR = 8
	*(*int64)(unsafe.Add(a, uint32(aB+eR))) = cW
	c7 = eQ + eR
	if bI&2147483640 != c7 {
		aB = aB + 32
		eQ = c7
		goto bu
	}
	if eO == 0 {
		goto l
	}
	eS = c7
	goto bs
bl:
	m.StepsLeft = b - 1
	Fn10735(m)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		goto bo
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bJ = base.B2i32(0 < Q)
	aC = 1
	goto L
M:
	if bJ != 0 {
		c9 = 0
		eY = c9
		eZ = c9
		e0 = c9
		goto N
	}
	eX = 0
	fx = bJ
	dk = ar
	dl = P
	fy = bG
	dm = eX
	aG = eX
	dn = aw
	do = ax
	dp = ay
	dq = az
	dr = aA
	goto ak
P:
	e8 = aE << 2
	bK = *(*int32)(unsafe.Add(a, uint32(n+e8)))
	e9 = bK & 1
	if e9 != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	jo = Fn9892(m, bK)
	a = m.M
	b = m.StepsLeft
	fa = jo
bw:
	da = e8
	db = base.B2i32(e <= 0)
	ab = bK
	at = e9
	au = fa
	goto Q
bv:
	fa = bK<<8 | 14
	goto bw
R:
	fb = aq + da
	bL = h
	dc = g
	dd = e
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if jq == au {
		fo = bL
		bO = dc
		fp = dd
		dh = fb
		fq = aF
		goto ac
	}
	fc = 4
	fd = bL + fc
	fe = dc + fc
	de = dd - 1
	if de != 0 {
		bL = fd
		dc = fe
		dd = de
		goto bx
	}
	df = fd
	aV = fe
	aW = de
	aX = fb
	goto S
T:
	ff = jr
	goto U
V:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(k == 1) != 0 {
		goto by
	}
	fm = aF
bz:
	aY = fm
	goto W
by:
	jt = m.G1
	if jt == 2 {
		goto bA
	}
	bM = 1
bB:
	jA = m.G1
	jB = m.G1
	if jB == 2 {
		goto bC
	}
	fg = 0
bD:
	if base.B2i32(jA == 0)|base.B2i32(fg == 0) != 0 {
		goto bE
	}
	fi = bM
bF:
	jK = m.G1
	if jK == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fl = 1
	jV = m.G1
	if jV == fl {
		q = j
		r = g
		s = e
		t = h
		u = df
		v = aV
		w = aW
		x = i
		y = aX
		z = aD
		A = Q
		B = aE
		C = aF
		D = ab
		E = at
		F = aC
		G = R
		H = n
		I = p
		J = au
		K = fl
		goto a
	}
	fm = fk
	goto bz
bA:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	bM = jz
	goto bB
bH:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = fh
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	fj = 4
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + fj
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = bM
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + fj
	fk = 0
	goto m
bC:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	fg = jH
	goto bD
bE:
	fh = 0
	m.StepsLeft = b - 1
	jI = Fn3907(m, fh, bM)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		goto bH
	}
	fi = jI
	goto bF
bG:
	fk = fi
	goto m
X:
	if at != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	jX = Fn9892(m, ab)
	a = m.M
	b = m.StepsLeft
	fn = jX
bJ:
	bN = fn
	goto Y
bI:
	fn = ab<<8 | 14
	goto bJ
Z:
	m.StepsLeft = b - 1
	jZ = Fn3927(m, aY, bN)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		q = j
		r = g
		s = e
		t = h
		u = bN
		v = aV
		w = aW
		x = i
		y = aX
		z = aD
		A = Q
		B = aE
		C = aY
		D = ab
		E = at
		F = aC
		G = R
		H = n
		I = p
		J = au
		K = 2
		goto a
	}
	dg = jZ
	goto aa
ad:
	fr = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = fr
	*(*int32)(unsafe.Add(a, uint32(bO))) = 10
	fs = fr
	ft = aD + 1
	goto ae
af:
	bT = aE + 1
	fv = base.B2i32(bT != Q)
	if bT != Q {
		e1 = fv
		e2 = bP
		e3 = bQ
		e4 = bR
		aD = bS
		aE = bT
		aF = aZ
		e5 = ab
		e6 = at
		e7 = au
		goto O
	}
	di = fv
	dj = bT
	goto ag
ah:
	fw = j4
	goto ai
al:
	fz = 2
	fA = base.B2i32(i <= aG)
	if i <= aG {
		cr = fA
		cs = dk
		ag = dl
		L = i
		N = fz
		Y = dm
		ah = aG
		ai = dn
		aj = do
		ak = dp
		al = dq
		Z = aC
		O = R
		am = n
		an = p
		ao = dr
		goto g
	}
	fB = 0
	fC = fA
	fD = fz
	fE = fB
	av = i - aG
	fF = fB
	goto am
ao:
	fL = ad << 2
	bU = *(*int32)(unsafe.Add(a, uint32(n+fL)))
	fM = 0
	fN = base.B2i32(bU&1 == fM)
	if fN == fM {
		goto bK
	}
	m.StepsLeft = b - 1
	j7 = Fn9892(m, bU)
	a = m.M
	b = m.StepsLeft
	fP = bU
	fQ = j7
bL:
	dt = base.B2i32(e <= 0)
	fR = fP
	du = fN
	V = aq + fL
	ae = fQ
	goto ap
bK:
	fO = bU << 8
	fP = fO
	fQ = fO | 14
	goto bL
aq:
	if dt == 0 {
		goto bM
	}
	fV = du
	fW = ds
bN:
	fX = *(*int32)(unsafe.Add(a, uint32(p+T<<2)))
	dy = fX
	aH = base.B2i32(fX != 10)
	aI = fV
	af = fW
	goto ar
bM:
	bV = h
	dv = g
	dw = e
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bV)))
	fT = base.B2i32(ae == fS)
	if ae == fS {
		gF = bV
		co = dv
		gG = dw
		gH = ac
		gI = fT
		goto aO
	}
	fU = 4
	dx = dw - 1
	if dx != 0 {
		bV = bV + fU
		dv = dv + fU
		dw = dx
		goto bO
	}
	fV = dx
	fW = fT
	goto bN
as:
	if aH != 0 {
		cn = dy
		dM = aH
		dN = aI
		dO = ac
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	if !(ad <= 30) {
		bW = base.B2i32(ac != 2)
		goto at
	}
	fY = int32(1) << (uint(T) % 32)
	cp = fY
	bh = aH
	bi = aI
	bj = ac
	bk = S
	aR = int32(int64(U) | int64(fY))
	bl = af
	goto f
au:
	if bW != 0 {
		gu = bW
		ca = aH
		cb = aI
		ba = ac
		goto aH
	}
	dz = 0
	dA = 1
	goto av
aw:
	dB = 0
	kc = m.G1
	if kc == 2 {
		goto bP
	}
	f0 = dB
	dC = dB
bQ:
	kj = m.G1
	if kj == 2 {
		goto bR
	}
	dD = dB
bS:
	kq = m.G1
	if kq == 0 {
		goto bT
	}
	bX = f0
bU:
	ks = m.G1
	f1 = 0
	if base.B2i32(ks == f1)|base.B2i32(dD == f1) != 0 {
		goto bV
	}
	a0 = bX
bW:
	kv = m.G1
	if kv == 0 {
		goto bX
	}
	dE = dC
bY:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(dD == 1) != 0 {
		goto bZ
	}
b0:
	kB = m.G1
	if kB == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kL = m.G1
	if kL == 1 {
		q = j
		r = g
		s = e
		t = h
		u = dz
		v = dA
		w = aI
		x = i
		y = ac
		z = S
		A = ad
		B = T
		C = av
		D = V
		E = U
		F = af
		G = R
		H = n
		I = p
		J = ae
		K = 3
		goto a
	}
	bY = f9
	goto ax
bP:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(fZ)))
	ki = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	f0 = kh
	dC = ki
	goto bQ
o:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = f7
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f5
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = f6
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	f9 = 0
	goto n
bR:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	dD = kp
	goto bS
bT:
	kr = *(*int32)(unsafe.Add(a, _consts[116]))
	bX = kr
	goto bU
bV:
	m.StepsLeft = b - 1
	kt = Fn5552(m, bX, 24, 27861500)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		f5 = bX
		f6 = dC
		f7 = 0
		goto o
	}
	a0 = kt
	goto bW
bX:
	f2 = a0 + 20
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(a0+16))))
	if kw&1 != 0 {
		goto b2
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = kx
b3:
	dE = f3
	goto bY
b2:
	f3 = f2
	goto b3
bZ:
	m.StepsLeft = b - 1
	kz = Fn9361(m, dE, 27861564, 0)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	kA = m.G1
	if kA == f4 {
		f5 = a0
		f6 = dE
		f7 = f4
		goto o
	}
	goto b0
b1:
	f9 = a0
	goto n
az:
	a3 = ga
	goto aA
aB:
	gc = kM
	goto aC
aD:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(k == 4) != 0 {
		goto b4
	}
	gm = a3
b5:
	gn = gm
	goto aE
b4:
	bZ = 0
	kP = m.G1
	if kP == 2 {
		goto b6
	}
	W = bY
	aJ = a2
	a5 = bZ
	gd = bZ
	a6 = bZ
b7:
	kZ = m.G1
	if kZ == 2 {
		goto b8
	}
	a7 = bZ
b9:
	k6 = m.G1
	if k6 != 0 {
		goto ca
	}
	aK = base.B2i32(W == 0)
cb:
	k7 = m.G1
	if k7 == 0 {
		goto cc
	}
	dF = a5
	aL = aK
	aM = a6
cd:
	k9 = m.G1
	if k9 == 0 {
		goto ce
	}
	dH = dF
cf:
	la = m.G1
	gg = 0
	if base.B2i32(la == gg)|base.B2i32(a7 == gg) != 0 {
		goto cg
	}
ch:
	lc = m.G1
	if lc == 0 {
		goto ci
	}
	gh = dH
cj:
	ld = m.G1
	if ld == 0 {
		goto ck
	}
	b1 = gh
cl:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(a7 == 1) != 0 {
		goto cm
	}
	a8 = b1
cn:
	li = m.G1
	if li == 0 {
		goto co
	}
cp:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(a7 == 2) != 0 {
		goto cq
	}
b:
	ll = m.G1
	if ll == 0 {
		goto cr
	}
	b2 = a8
	b3 = aL
	b4 = aM
h:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(a7 == 3) != 0 {
		goto cs
	}
ct:
	lo = m.G1
	if lo == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ly = m.G1
	if ly == 1 {
		q = j
		r = g
		s = e
		t = h
		u = a1
		v = a2
		w = a3
		x = i
		y = bY
		z = S
		A = ad
		B = T
		C = av
		D = V
		E = U
		F = af
		G = R
		H = n
		I = p
		J = ae
		K = 4
		goto a
	}
	gm = gl
	goto b5
b6:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 20
	kT = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(a4)))
	kV = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	kX = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	kY = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	W = kU
	aJ = kY
	a5 = kV
	gd = kW
	a6 = kX
	goto b7
c:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = b8
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = W
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = b7
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 20
	gl = 0
	goto p
b8:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	a7 = k5
	goto b9
ca:
	aK = gd
	goto cb
cc:
	if aK != 0 {
		b2 = a5
		b3 = aK
		b4 = a6
		goto h
	}
	if W&3 != 0 {
		b2 = a5
		b3 = aK
		b4 = a6
		goto h
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if k8&31 != 12 {
		b2 = a5
		b3 = aK
		b4 = a6
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(W+16)))
	gf = ge & -2
	dF = gf
	aL = gf
	aM = ge
	goto cd
ce:
	b0 = dF
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 27861500 {
		gh = b0
		goto cj
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b0+52)))
	if dG != 0 {
		b0 = dG
		goto cv
	}
	dH = dG
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5019(m, aL, 27861500)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		b5 = dH
		b6 = aL
		b7 = aM
		b8 = 0
		goto c
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	gi = W + 20
	if aM&1 != 0 {
		goto cw
	}
	le = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = le
cx:
	b1 = gj
	goto cl
cw:
	gj = gi
	goto cx
cm:
	m.StepsLeft = b - 1
	lg = Fn9371(m, b1, aJ)
	a = m.M
	b = m.StepsLeft
	gk = 1
	lh = m.G1
	if lh == gk {
		b5 = b1
		b6 = aL
		b7 = aM
		b8 = gk
		goto c
	}
	a8 = lg
	goto cn
co:
	if a8 != 0 {
		goto b
	}
	if aJ == 0 {
		goto b
	}
	if aJ&3 != 0 {
		goto b
	}
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5546(m, W, aJ)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		b5 = a8
		b6 = aL
		b7 = aM
		b8 = 2
		goto c
	}
	goto b
cr:
	gl = base.B2i32(a8 == 0)
	goto p
cs:
	m.StepsLeft = b - 1
	Fn5020(m, W, 25185173)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		b5 = b2
		b6 = b3
		b7 = b4
		b8 = 3
		goto c
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	gp = a1 + 1
	b9 = a2 + 2
	gq = base.B2i32(b9 != 63)
	if b9 != 63 {
		a1 = gp
		a2 = b9
		ga = gq
		goto ay
	}
	gr = gp
	gs = b9
	gt = gq
	goto aG
aI:
	cc = gu
	goto aJ
aK:
	cd = 0
	lC = m.G1
	if lC == 2 {
		goto cy
	}
	X = ba
	aN = cc
	bc = cd
	gw = cd
	bd = cd
cz:
	lM = m.G1
	if lM == 2 {
		goto cA
	}
	be = cd
cB:
	lT = m.G1
	if lT != 0 {
		goto cC
	}
	aO = base.B2i32(X == 0)
cD:
	lU = m.G1
	if lU == 0 {
		goto cE
	}
	dI = bc
	aP = aO
	aQ = bd
cF:
	lW = m.G1
	if lW == 0 {
		goto cG
	}
	dK = dI
cH:
	lX = m.G1
	gz = 0
	if base.B2i32(lX == gz)|base.B2i32(be == gz) != 0 {
		goto cI
	}
cJ:
	lZ = m.G1
	if lZ == 0 {
		goto cK
	}
	gA = dK
cL:
	l7 = m.G1
	if l7 == 0 {
		goto cM
	}
	cf = gA
cN:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(be == 1) != 0 {
		goto cO
	}
	bf = cf
cP:
	mc = m.G1
	if mc == 0 {
		goto cQ
	}
cR:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(be == 2) != 0 {
		goto cS
	}
d:
	mf = m.G1
	if mf == 0 {
		goto cT
	}
	cg = bf
	ch = aP
	ci = aQ
i:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(be == 3) != 0 {
		goto cU
	}
cV:
	mi = m.G1
	if mi == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ms = m.G1
	if ms == 1 {
		q = j
		r = g
		s = e
		t = h
		u = cc
		v = ca
		w = cb
		x = i
		y = ba
		z = S
		A = ad
		B = T
		C = av
		D = V
		E = U
		F = af
		G = R
		H = n
		I = p
		J = ae
		K = 5
		goto a
	}
	dL = gE
	goto aL
cy:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 20
	lG = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)))
	lI = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	lJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	lK = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	lL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	X = lH
	aN = lL
	bc = lI
	gw = lJ
	bd = lK
	goto cz
e:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = cm
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = cl
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 20
	gE = 0
	goto q
cA:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	be = lS
	goto cB
cC:
	aO = gw
	goto cD
cE:
	if aO != 0 {
		cg = bc
		ch = aO
		ci = bd
		goto i
	}
	if X&3 != 0 {
		cg = bc
		ch = aO
		ci = bd
		goto i
	}
	lV = *(*int32)(unsafe.Add(a, uint32(X)))
	if lV&31 != 12 {
		cg = bc
		ch = aO
		ci = bd
		goto i
	}
	gx = *(*int32)(unsafe.Add(a, uint32(X+16)))
	gy = gx & -2
	dI = gy
	aP = gy
	aQ = gx
	goto cF
cG:
	ce = dI
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 27861500 {
		gA = ce
		goto cL
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ce+52)))
	if dJ != 0 {
		ce = dJ
		goto cX
	}
	dK = dJ
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn5019(m, aP, 27861500)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		cj = dK
		ck = aP
		cl = aQ
		cm = 0
		goto e
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	gB = X + 20
	if aQ&1 != 0 {
		goto cY
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = l8
cZ:
	cf = gC
	goto cN
cY:
	gC = gB
	goto cZ
cO:
	m.StepsLeft = b - 1
	ma = Fn9371(m, cf, aN)
	a = m.M
	b = m.StepsLeft
	gD = 1
	mb = m.G1
	if mb == gD {
		cj = cf
		ck = aP
		cl = aQ
		cm = gD
		goto e
	}
	bf = ma
	goto cP
cQ:
	if bf != 0 {
		goto d
	}
	if aN == 0 {
		goto d
	}
	if aN&3 != 0 {
		goto d
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5546(m, X, aN)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		cj = bf
		ck = aP
		cl = aQ
		cm = 2
		goto e
	}
	goto d
cT:
	gE = base.B2i32(bf == 0)
	goto q
cU:
	m.StepsLeft = b - 1
	Fn5020(m, X, 25185173)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		cj = cg
		ck = ch
		cl = ci
		cm = 3
		goto e
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	cp = cn
	bh = dM
	bi = dN
	bj = dO
	bk = S
	aR = U
	bl = af
	goto f
aP:
	gJ = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(V))) = gJ
	*(*int32)(unsafe.Add(a, uint32(co))) = 10
	gK = gJ
	gL = S + 1
	goto aQ
aR:
	gM = 1
	gN = ad + gM
	cq = T + gM
	gO = base.B2i32(av != cq)
	if av != cq {
		fG = gO
		fH = bh
		fI = bi
		ac = bj
		S = bk
		ad = gN
		T = cq
		fJ = V
		U = aR
		ds = bl
		fK = ae
		goto an
	}
	gP = gO
	gQ = gN
	gR = cq
	goto aS
aT:
	gS = 1
	gT = aR << (uint(gS) % 32)
	gU = gT
	gV = gT | gS
	goto aU
aV:
	gW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ij = *(*int64)(unsafe.Add(a, uint32(gW+16)))
	gX = base.I32_wrap_i64(ij)
	if ij&1 == 0 {
		goto c0
	}
	gY = gW + 17
c1:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	aS = base.B2i32(mz&32 == 0)
	ct = gX
	goto aW
c0:
	gY = gX
	goto c1
aX:
	gZ = mA
	goto aY
aZ:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(k == 6) != 0 {
		goto c2
	}
	aT = ct
c3:
	nm = m.G1
	nn = m.G1
	if nn != 0 {
		goto c4
	}
	cE = base.B2i32(e <= 0)
c5:
	if cE != 0 {
		goto c6
	}
	hg = 1
c7:
	if hg != 0 {
		goto c8
	}
	hr = cE
	dY = g
	dZ = e
	d0 = h
	d1 = aS
c9:
	nv = m.G1
	if nv == 0 {
		goto da
	}
	d2 = hr
	d3 = dY
	cI = dZ
	d4 = d0
	d5 = d1
	d6 = aT
	goto a0
c2:
	cu = 0
	mC = m.G1
	if mC == 2 {
		goto db
	}
	o = e
	g0 = cu
	dP = cu
	bm = cu
dc:
	mL = m.G1
	if mL == 2 {
		goto dd
	}
	cw = cu
de:
	mS = m.G1
	if mS != 0 {
		goto df
	}
	cx = base.B2i32(o < 0)
dg:
	mT = m.G1
	if mT == 0 {
		goto dh
	}
	cy = cx
	cz = dP
di:
	mV = m.G1
	g2 = 0
	if base.B2i32(mV == g2)|base.B2i32(cw == g2) != 0 {
		goto dj
	}
	aa = cy
dk:
	mY = m.G1
	if mY == 0 {
		goto dl
	}
	cA = cz
dm:
	mZ = m.G1
	if mZ == 0 {
		goto dn
	}
	cB = cA
	cC = bm
do:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(cw == 1) != 0 {
		goto dp
	}
	g5 = o
dq:
	m4 = m.G1
	if m4 == 0 {
		goto dr
	}
	g7 = g5
ds:
	g8 = g7
	g9 = cB
	ha = cC
dt:
	m6 = m.G1
	if m6 == 0 {
		goto du
	}
	hb = g8
	hc = aa
	hd = g9
	he = ha
dv:
	m7 = m.G1
	if m7 == 0 {
		goto dw
	}
	dQ = hb
dx:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(cw == 2) != 0 {
		goto dy
	}
dz:
	nb = m.G1
	if nb == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	nl = m.G1
	if nl == 1 {
		q = j
		r = g
		s = e
		t = h
		u = aS
		v = ct
		w = ag
		x = L
		y = N
		z = Y
		A = ah
		B = ai
		C = aj
		D = ak
		E = al
		F = Z
		G = O
		H = am
		I = an
		J = ao
		K = 6
		goto a
	}
	aT = hf
	goto c3
db:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 16
	mG = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(cv)))
	mI = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	o = mH
	g0 = mK
	dP = mI
	bm = mJ
	goto dc
j:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = dV
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = dR
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = dU
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 16
	hf = 0
	goto r
dd:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	cw = mR
	goto de
df:
	cx = g0
	goto dg
dh:
	if cx != 0 {
		hb = o
		hc = cx
		hd = dP
		he = bm
		goto dv
	}
	mU = *(*int32)(unsafe.Add(a, _consts[2]))
	if 4 < uint32(o) {
		goto s
	}
	if uint32(o) <= 2 {
		goto s
	}
	g1 = o<<3 + 20
dB:
	cy = mU
	cz = g1
	goto di
s:
	g1 = 40
	goto dB
dj:
	m.StepsLeft = b - 1
	mW = Fn5542(m, cy, 8, cz)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		dR = o
		dS = cy
		dT = cz
		dU = bm
		dV = 0
		goto j
	}
	aa = mW
	goto dk
dl:
	*(*int64)(unsafe.Add(a, uint32(aa+12))) = 2
	cA = base.B2i32(uint32(o) < 5)
	goto dm
dn:
	if cA != 0 {
		g8 = o
		g9 = cA
		ha = bm
		goto dt
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if m0&16777216 != 0 {
		goto dC
	}
	g3 = 27749024
dD:
	cB = aa + 16
	cC = g3
	goto do
dC:
	g3 = 27748912
	goto dD
dp:
	m.StepsLeft = b - 1
	m2 = Fn9306(m, cB, cC, o)
	a = m.M
	b = m.StepsLeft
	g4 = 1
	m3 = m.G1
	if m3 == g4 {
		dR = o
		dS = aa
		dT = cB
		dU = cC
		dV = g4
		goto j
	}
	g5 = m2
	goto dq
dr:
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	g6 = m5 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = g6
	g7 = g6
	goto ds
du:
	hf = aa
	goto r
dw:
	m8 = *(*int32)(unsafe.Add(a, _consts[0]))
	dQ = m8
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn4979(m, dQ, 25356262, 0)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		dR = dQ
		dS = hc
		dT = hd
		dU = he
		dV = 2
		goto j
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	cE = j
	goto c5
c6:
	hg = nm
	goto c7
c8:
	hh = cE
	bn = g
	cF = e
	bo = h
	hi = aS
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = m.G1
	if no == 0 {
		goto dF
	}
	cG = hh
	bp = hi
dG:
	np = m.G1
	if np == 0 {
		goto dH
	}
	cH = cG
dI:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(k == 7) != 0 {
		goto dJ
	}
	hk = cH
dK:
	dW = hk
dL:
	nu = m.G1
	if nu == 0 {
		goto dM
	}
	ho = bn
	hp = cF
	hq = bo
dN:
	hr = dW
	dY = ho
	dZ = hp
	d0 = hq
	d1 = bp
	goto c9
dF:
	hj = *(*int32)(unsafe.Add(a, uint32(bn)))
	cG = base.B2i32(hj == 10)
	bp = hj
	goto dG
dH:
	if cG != 0 {
		dW = cG
		goto dL
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bo)))
	cH = nq
	goto dI
dJ:
	m.StepsLeft = b - 1
	ns = Fn5930(m, aT, cH, bp)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		q = cH
		r = bn
		s = cF
		t = bo
		u = bp
		v = aT
		w = ag
		x = L
		y = N
		z = Y
		A = ah
		B = ai
		C = aj
		D = ak
		E = al
		F = Z
		G = O
		H = am
		I = an
		J = ao
		K = 7
		goto a
	}
	hk = ns
	goto dK
dM:
	hl = 4
	hm = bn + hl
	hn = bo + hl
	dX = cF - 1
	if dX != 0 {
		hh = dW
		bn = hm
		cF = dX
		bo = hn
		hi = bp
		goto dE
	}
	ho = hm
	hp = dX
	hq = hn
	goto dN
da:
	hs = aq + L<<2 + 4
	*(*int32)(unsafe.Add(a, uint32(hs))) = aT
	ht = hs
	hu = dY
	hv = dZ
	hw = d0
	hx = d1
	hy = aT
	goto a2
a3:
	hz = 2
	if N == hz {
		goto dO
	}
	hA = N
dP:
	*(*int32)(unsafe.Add(a, uint32(aq+L<<(uint(hz)%32)))) = hA
	if O != 0 {
		goto dQ
	}
dR:
	m.StepsLeft = b
	return
dO:
	hA = Z
	goto dP
dQ:
	ny = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	*(*int32)(unsafe.Add(a, uint32(ny+4))) = O
	goto dR
a4:
	d7 = 0
	nA = m.G1
	if nA == 2 {
		goto dS
	}
	d8 = bs
	cM = br
	d9 = cJ
	ea = d7
	eb = d7
dT:
	nK = m.G1
	if nK == 2 {
		goto dU
	}
	ec = d7
dV:
	nR = m.G1
	hB = 0
	if base.B2i32(nR == hB)|base.B2i32(ec == hB) != 0 {
		goto dW
	}
	cN = eb
dX:
	nU = m.G1
	nV = m.G1
	if nV != 0 {
		goto dY
	}
	ed = base.B2i32(cM <= 0)
dZ:
	if ed != 0 {
		goto d0
	}
	hD = 1
d1:
	if hD != 0 {
		goto d2
	}
d3:
	n4 = m.G1
	if n4 == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oe = m.G1
	if oe == 1 {
		q = bq
		r = cJ
		s = br
		t = bs
		u = cK
		v = cL
		w = ag
		x = L
		y = N
		z = Y
		A = ah
		B = ai
		C = aj
		D = ak
		E = al
		F = Z
		G = O
		H = am
		I = an
		J = ao
		K = 8
		goto a
	}
	cS = hQ
	goto a5
dS:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 20
	nE = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(bt)))
	nG = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	nI = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	nJ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	d8 = nF
	cM = nJ
	d9 = nG
	ea = nH
	eb = nI
	goto dT
u:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = hP
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = hK
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = hL
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = hN
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = hO
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 20
	hQ = 0
	goto t
dU:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 4
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	ec = nQ
	goto dV
dW:
	hC = 1
	m.StepsLeft = b - 1
	nS = Fn3914(m, hC)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == hC {
		hK = d8
		hL = cM
		hM = d9
		hN = ea
		hO = eb
		hP = 0
		goto u
	}
	cN = nS
	goto dX
dY:
	ed = ea
	goto dZ
d0:
	hD = nU
	goto d1
d2:
	cO = d8
	ee = cM
	cP = d9
	hE = ed
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nW = m.G1
	if nW == 0 {
		goto d6
	}
	cQ = hE
d7:
	nY = m.G1
	if nY == 0 {
		goto d8
	}
	cR = cQ
d9:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(ec == 1) != 0 {
		goto ea
	}
	hG = cR
eb:
	hH = hG
ec:
	n3 = m.G1
	if n3 == 0 {
		goto ed
	}
ee:
	goto d3
d6:
	nX = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = base.B2i32(nX == 10)
	goto d7
d8:
	if cQ != 0 {
		hH = cQ
		goto ec
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	cR = nZ
	goto d9
ea:
	m.StepsLeft = b - 1
	n1 = Fn3927(m, cN, cR)
	a = m.M
	b = m.StepsLeft
	hF = 1
	n2 = m.G1
	if n2 == hF {
		hK = cO
		hL = ee
		hM = cP
		hN = cR
		hO = cN
		hP = hF
		goto u
	}
	hG = n1
	goto eb
ed:
	hI = 4
	hJ = ee - 1
	if hJ != 0 {
		cO = cO + hI
		ee = hJ
		cP = cP + hI
		hE = hH
		goto d5
	}
	goto ee
d4:
	hQ = cN
	goto t
a6:
	og = m.G1
	if og == 2 {
		goto ef
	}
	ef = ap
	eg = bq
	eh = bz
	cT = 25226663
	ei = cS
eg:
	oq = m.G1
	if oq == 2 {
		goto eh
	}
	ej = 0
ei:
	ox = m.G1
	hR = 0
	if base.B2i32(ox == hR)|base.B2i32(ej == hR) != 0 {
		goto ej
	}
	ek = cT
ek:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(ej == 1) != 0 {
		goto el
	}
em:
	oC = m.G1
	if oC == 0 {
		goto en
	}
eo:
	oM = m.G1
	if oM == 1 {
		q = bq
		r = cS
		s = br
		t = bs
		u = cK
		v = cL
		w = ag
		x = L
		y = N
		z = Y
		A = ah
		B = ai
		C = aj
		D = ak
		E = al
		F = Z
		G = O
		H = am
		I = an
		J = ao
		K = 9
		goto a
	}
	goto a7
ef:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 20
	ok = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(bv)))
	om = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	on = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	oo = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	op = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	ef = ol
	eg = om
	eh = on
	cT = oo
	ei = op
	goto eg
v:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = hU
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 4
	oI = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = hT
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = ei
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 20
	goto eo
eh:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 4
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ej = ow
	goto ei
ej:
	m.StepsLeft = b - 1
	oy = Fn4394(m, cT, ei)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		hT = cT
		hU = 0
		goto v
	}
	ek = oy
	goto ek
el:
	m.StepsLeft = b - 1
	Fn11193(m, ef, eg, eh, ek)
	a = m.M
	b = m.StepsLeft
	hS = 1
	oB = m.G1
	if oB == hS {
		hT = ek
		hU = hS
		goto v
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	oP = m.G1
	if oP == 2 {
		goto ep
	}
	en = ap
	eo = el
	ep = bz
	cU = 25248844
	eq = em
eq:
	oZ = m.G1
	if oZ == 2 {
		goto er
	}
	er = 0
es:
	o6 = m.G1
	id = 0
	if base.B2i32(o6 == id)|base.B2i32(er == id) != 0 {
		goto et
	}
	es = cU
eu:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(er == 1) != 0 {
		goto ev
	}
ew:
	pb = m.G1
	if pb == 0 {
		goto ex
	}
ey:
	pl = m.G1
	if pl == 1 {
		q = el
		r = hV
		s = hW
		t = hX
		u = hY
		v = hZ
		w = h0
		x = h1
		y = h2
		z = h3
		A = h4
		B = h5
		C = em
		D = h6
		E = h7
		F = h8
		G = h9
		H = ia
		I = ib
		J = ic
		K = 10
		goto a
	}
	goto ba
ep:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 20
	oT = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(bx)))
	oV = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	oY = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	en = oU
	eo = oV
	ep = oW
	cU = oX
	eq = oY
	goto eq
w:
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = ih
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 4
	ph = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(by))) = en
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ig
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = eq
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 20
	goto ey
er:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	er = o5
	goto es
et:
	m.StepsLeft = b - 1
	o7 = Fn4394(m, cU, eq)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		ig = cU
		ih = 0
		goto w
	}
	es = o7
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn11193(m, en, eo, ep, es)
	a = m.M
	b = m.StepsLeft
	ie = 1
	pa = m.G1
	if pa == ie {
		ig = es
		ih = ie
		goto w
	}
	goto ew
ex:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11459(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bk, bl, bm, bn, bo, ae, bp, bq, br, q, aA, af, bs, bt, bu int32
	var bv, bw, bx, by, c, bz, bA, o, bB, aB, bC, bD, Q, bE, bF, aC int32
	var bG, i, bH, bI, bJ, R, bK, bL, p, bM, bN, bO, bP, bQ, bR, ag int32
	var bS, bT, bU, ah, ai, S, bV, bW, bX, bY, bZ, b0, b1, aj, b2, aD int32
	var b3, b4, T, b5, aE, b6, b7, aF, aG, b8, b9, ca, cb, cc, cd, ak int32
	var ce, cf, cg, aH, ch, h, ci, aI, cj, ck, cl, cm, cn, aJ, co, cp int32
	var l, U, cq, cr, cs, ct, cu, cv, cw, V, cx, aK, cy, aL, aM, cz int32
	var r, aN, W, aO, cA, aP, cB, cC, cD, aQ, cE, cF, cG, cH, al, cI int32
	var cJ, cK, am, an, cL, cM, cN, cO, cP, cQ, aR, cR, cS, cT, cU, cV int32
	var cW, cX, s, cY, cZ, c0, c1, c2, t, c3, aS, c4, c5, c6, c7, u int32
	var c8, aT, c9, da, db, dc, v, dd, aU, de, df, dg, dh, w, di, aV int32
	var dj, dk, dl, dm, x, dn, aW, do, dp, dq, dr, y, ds, dt, du, dv int32
	var dw, z, dx, dy, dz, dA, dB, A, dC, dD, dE, dF, dG, B, dH, dI int32
	var dJ, dK, dL, C, dM, dN, dO, dP, dQ, D, dR, dS, dT, dU, dV, E int32
	var dW, dX, dY, dZ, d0, F, d1, d2, d3, d4, d5, X, d6, d7, d8, d9 int32
	var G, ea, eb, ec, ed, ee, ef, aX, eg, eh, ao, ap, ei, ej, ek, el int32
	var em, en, eo, ep, aY, aZ, eq, er, es, et, eu, ev, ew, a0, ex, ey int32
	var ez, eA, eB, eC, eD, Y, eE, eF, k, eG, eH, eI, eJ, eK, eL, aq int32
	var eM, eN, eO, ar, as, Z, eP, eQ, eR, eS, eT, eU, eV, at, eW, a1 int32
	var eX, eY, aa, eZ, a2, e0, e1, a3, a4, e2, e3, e4, e5, e6, e7, au int32
	var e8, e9, fa, a5, fb, j, fc, a6, fd, fe, ff, fg, fh, a7, fi, fj int32
	var n, ab, fk, fl, fm, fn, fo, fp, fq, ac, fr, a8, fs, a9, ba, ft int32
	var H, bb, ad, bc, fu, bd, fv, fw, fx, be, fy, fz, fA, fB, av, fC int32
	var fD, fE, aw, ax, fF, fG, fH, fI, fJ, fK, bf, fL, fM, fN, fO, fP int32
	var fQ, fR, I, fS, fT, fU, fV, fW, J, fX, bg, fY, fZ, f0, f1, K int32
	var f2, bh, f3, f4, f5, f6, L, f7, bi, f8, f9, ga, gb, N, gc, bj int32
	var gd, ge, gf, gg, O, gh, gi, gj, gk, gl, ay, gm, gn, d, e, f int32
	var g, gp, gq, gr, gs, gt, gu, az, gv, gw, gx int32
	P = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	q = P
	aA = P
	af = P
o:
	bs = m.G1
	if bs == 2 {
		goto p
	}
	c = P
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	o = aA
s:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(c == aB) != 0 {
		goto t
	}
	Q = af
u:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(c == 1) != 0 {
		goto v
	}
	i = Q
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 2) != 0 {
		goto x
	}
	R = o
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	p = q
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(c == 3) != 0 {
		goto B
	}
	h = R
C:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 4) != 0 {
		goto D
	}
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(c == 5) != 0 {
		goto F
	}
	s = p
G:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 6) != 0 {
		goto H
	}
I:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 7) != 0 {
		goto J
	}
	t = s
K:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(c == 8) != 0 {
		goto L
	}
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 9) != 0 {
		goto N
	}
	u = t
O:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(c == 10) != 0 {
		goto P
	}
Q:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(c == 11) != 0 {
		goto R
	}
	v = u
S:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(c == 12) != 0 {
		goto T
	}
U:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(c == 13) != 0 {
		goto V
	}
	w = v
W:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(c == 14) != 0 {
		goto X
	}
Y:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(c == 15) != 0 {
		goto Z
	}
	x = w
aa:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(c == 16) != 0 {
		goto ab
	}
ac:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(c == 17) != 0 {
		goto ad
	}
	y = x
ae:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(c == 18) != 0 {
		goto af
	}
ag:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(c == 19) != 0 {
		goto ah
	}
	z = y
ai:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 20) != 0 {
		goto aj
	}
ak:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(c == 21) != 0 {
		goto al
	}
	A = z
am:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(c == 22) != 0 {
		goto an
	}
ao:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(c == 23) != 0 {
		goto ap
	}
	B = A
aq:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(c == 24) != 0 {
		goto ar
	}
as:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(c == 25) != 0 {
		goto at
	}
	C = B
au:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(c == 26) != 0 {
		goto av
	}
aw:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(c == 27) != 0 {
		goto ax
	}
	D = C
ay:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 28) != 0 {
		goto az
	}
aA:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(c == 29) != 0 {
		goto aB
	}
	E = D
aC:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(c == 30) != 0 {
		goto aD
	}
aE:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(c == 31) != 0 {
		goto aF
	}
	F = E
aG:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(c == 32) != 0 {
		goto aH
	}
aI:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(c == 33) != 0 {
		goto aJ
	}
	X = F
aK:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 34) != 0 {
		goto aL
	}
aM:
	d8 = m.G1
	if d8 == 0 {
		goto aN
	}
	G = X
aO:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 35) != 0 {
		goto aP
	}
aQ:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(c == 36) != 0 {
		goto aR
	}
	Y = h
aS:
	eE = m.G1
	if eE == 0 {
		goto aT
	}
	k = G
aU:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 37) != 0 {
		goto aV
	}
	j = Y
aW:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(c == 38) != 0 {
		goto aX
	}
aY:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(c == 39) != 0 {
		goto aZ
	}
	I = i
a0:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 40) != 0 {
		goto a1
	}
a2:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(c == 41) != 0 {
		goto a3
	}
	J = I
a4:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 42) != 0 {
		goto a5
	}
a6:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(c == 43) != 0 {
		goto a7
	}
	K = J
a8:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(c == 44) != 0 {
		goto a9
	}
ba:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 45) != 0 {
		goto bb
	}
	L = K
bc:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 46) != 0 {
		goto bd
	}
be:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(c == 47) != 0 {
		goto bf
	}
	N = L
bg:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(c == 48) != 0 {
		goto bh
	}
bi:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 49) != 0 {
		goto bj
	}
	O = N
bk:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(c == 50) != 0 {
		goto bl
	}
bm:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 51) != 0 {
		goto bn
	}
	ay = O
bo:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 52) != 0 {
		goto bp
	}
f:
	m.StepsLeft = b
	return
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ae)))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	q = bp
	aA = br
	af = bq
	goto o
a:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = g
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = f
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	m.StepsLeft = b
	return
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	c = by
	goto q
r:
	bA = *(*int32)(unsafe.Add(a, _consts[117]))
	o = bA
	goto s
t:
	m.StepsLeft = b - 1
	bC = Fn9884(m, 25280596, 11)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		d = q
		e = o
		f = af
		g = 0
		goto a
	}
	Q = bC
	goto u
v:
	m.StepsLeft = b - 1
	bF = Fn4339(m, o, Q)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bG = m.G1
	if bG == aC {
		d = q
		e = o
		f = Q
		g = aC
		goto a
	}
	i = bF
	goto w
x:
	m.StepsLeft = b - 1
	bI = Fn9884(m, 25223326, 7)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		d = q
		e = o
		f = i
		g = 2
		goto a
	}
	R = bI
	goto y
z:
	bL = *(*int32)(unsafe.Add(a, _consts[117]))
	p = bL
	goto A
B:
	bN = m.G1
	if bN == 2 {
		goto bq
	}
	ah = i
	ai = R
	S = p
br:
	bV = m.G1
	if bV == 2 {
		goto bs
	}
	aj = 0
bt:
	b2 = m.G1
	aD = 0
	if base.B2i32(b2 == aD)|base.B2i32(aj == aD) != 0 {
		goto bu
	}
	T = S
bv:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(aj == 1) != 0 {
		goto bw
	}
bx:
	b7 = m.G1
	if b7 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		d = p
		e = R
		f = i
		g = 3
		goto a
	}
	h = aH
	goto C
bq:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ag)))
	bT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = bS
	ai = bT
	S = bU
	goto br
h:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aG
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aF
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	aH = 0
	goto g
bs:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aj = b1
	goto bt
bu:
	m.StepsLeft = b - 1
	b3 = Fn4334(m, ah, ai, S)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aF = S
		aG = 0
		goto h
	}
	T = b3
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn11009(m, T)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b6 = m.G1
	if b6 == aE {
		aF = T
		aG = aE
		goto h
	}
	goto bx
by:
	aH = T
	goto g
D:
	aI = 0
	cj = m.G1
	if cj == 2 {
		goto bz
	}
	l = h
	U = 5194
bA:
	cq = m.G1
	if cq == 2 {
		goto bB
	}
	V = aI
bC:
	cx = m.G1
	if cx != 0 {
		goto bD
	}
	aK = base.B2i32(l == 0)
bE:
	cy = m.G1
	if cy == 0 {
		goto bF
	}
bG:
	cA = m.G1
	aP = 0
	if base.B2i32(cA == aP)|base.B2i32(V == aP) != 0 {
		goto bH
	}
bI:
	cC = m.G1
	if cC == 0 {
		goto i
	}
b:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(V == 1) != 0 {
		goto bJ
	}
bK:
	cF = m.G1
	if cF == 0 {
		goto bL
	}
bM:
	cG = m.G1
	if cG == 0 {
		goto bN
	}
	al = l
bO:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(V == 2) != 0 {
		goto bP
	}
bQ:
	cK = m.G1
	if cK == 0 {
		goto bR
	}
i:
	cU = m.G1
	if cU == 1 {
		d = p
		e = h
		f = i
		g = 4
		goto a
	}
	goto E
bz:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	l = co
	U = cp
	goto bA
c:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = an
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = am
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = U
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto i
bB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	V = cw
	goto bC
bD:
	aK = aI
	goto bE
bF:
	if aK != 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if aL&31 != 2 {
		goto b
	}
	aM = 8194
	if aL&aM == aM {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l+68))) = U
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	r = cz
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = r | 131072
	if r != aN {
		goto bT
	}
bU:
	goto bG
bT:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if r == W {
		goto bV
	}
	aO = W
bW:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if W != r {
		r = W
		goto bS
	}
	goto bU
bV:
	aO = aN
	goto bW
bH:
	m.StepsLeft = b - 1
	Fn4303(m, l, 4952, U)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		am = l
		an = 0
		goto c
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4982(m, l, 2)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cE = m.G1
	if cE == aQ {
		am = l
		an = aQ
		goto c
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	cH = *(*int32)(unsafe.Add(a, _consts[96]))
	al = cH
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn4979(m, al, 25192651, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		am = al
		an = 2
		goto c
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	cW = Fn9884(m, 25332426, 3)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		d = p
		e = h
		f = i
		g = 5
		goto a
	}
	s = cW
	goto G
H:
	m.StepsLeft = b - 1
	Fn4381(m, h, s, 5195, 2)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		d = s
		e = h
		f = i
		g = 6
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	c1 = Fn9884(m, 25302881, 2)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		d = s
		e = h
		f = i
		g = 7
		goto a
	}
	t = c1
	goto K
L:
	aS = 1
	m.StepsLeft = b - 1
	Fn4381(m, h, t, 5196, aS)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == aS {
		d = t
		e = h
		f = i
		g = 8
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	c6 = Fn9884(m, 25258186, 6)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		d = t
		e = h
		f = i
		g = 9
		goto a
	}
	u = c6
	goto O
P:
	aT = 1
	m.StepsLeft = b - 1
	Fn4381(m, h, u, 5197, aT)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == aT {
		d = u
		e = h
		f = i
		g = 10
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	db = Fn9884(m, 25329687, 8)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		d = u
		e = h
		f = i
		g = 11
		goto a
	}
	v = db
	goto S
T:
	aU = 1
	m.StepsLeft = b - 1
	Fn4381(m, h, v, 5198, aU)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == aU {
		d = v
		e = h
		f = i
		g = 12
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	dg = Fn9884(m, 25328599, 7)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		d = v
		e = h
		f = i
		g = 13
		goto a
	}
	w = dg
	goto W
X:
	aV = 1
	m.StepsLeft = b - 1
	Fn4381(m, h, w, 5198, aV)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == aV {
		d = w
		e = h
		f = i
		g = 14
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	dl = Fn9884(m, 25327948, 4)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		d = w
		e = h
		f = i
		g = 15
		goto a
	}
	x = dl
	goto aa
ab:
	aW = 1
	m.StepsLeft = b - 1
	Fn4381(m, h, x, 5198, aW)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == aW {
		d = x
		e = h
		f = i
		g = 16
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	dq = Fn9884(m, 25186170, 7)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		d = x
		e = h
		f = i
		g = 17
		goto a
	}
	y = dq
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4381(m, h, y, 5199, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		d = y
		e = h
		f = i
		g = 18
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	dv = Fn9884(m, 25247734, 4)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		d = y
		e = h
		f = i
		g = 19
		goto a
	}
	z = dv
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4381(m, h, z, 5200, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = z
		e = h
		f = i
		g = 20
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	dA = Fn9884(m, 25214600, 9)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		d = z
		e = h
		f = i
		g = 21
		goto a
	}
	A = dA
	goto am
an:
	m.StepsLeft = b - 1
	Fn4381(m, h, A, 5200, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		d = A
		e = h
		f = i
		g = 22
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	dF = Fn9884(m, 25169088, 8)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		d = A
		e = h
		f = i
		g = 23
		goto a
	}
	B = dF
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4381(m, h, B, 5201, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		d = B
		e = h
		f = i
		g = 24
		goto a
	}
	goto as
at:
	m.StepsLeft = b - 1
	dK = Fn9884(m, 25256676, 10)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		d = B
		e = h
		f = i
		g = 25
		goto a
	}
	C = dK
	goto au
av:
	m.StepsLeft = b - 1
	Fn4381(m, h, C, 5202, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		d = C
		e = h
		f = i
		g = 26
		goto a
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	dP = Fn9884(m, 25188680, 4)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		d = C
		e = h
		f = i
		g = 27
		goto a
	}
	D = dP
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4381(m, h, D, 5203, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = D
		e = h
		f = i
		g = 28
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	dU = Fn9884(m, 25197378, 6)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		d = D
		e = h
		f = i
		g = 29
		goto a
	}
	E = dU
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4381(m, h, E, 5204, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		d = E
		e = h
		f = i
		g = 30
		goto a
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	dZ = Fn9884(m, 25254259, 4)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		d = E
		e = h
		f = i
		g = 31
		goto a
	}
	F = dZ
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4381(m, h, F, 5205, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = F
		e = h
		f = i
		g = 32
		goto a
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	d4 = Fn9884(m, 25245858, 6)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		d = F
		e = h
		f = i
		g = 33
		goto a
	}
	X = d4
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4381(m, h, X, 5205, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		d = X
		e = h
		f = i
		g = 34
		goto a
	}
	goto aM
aN:
	d9 = *(*int32)(unsafe.Add(a, _consts[118]))
	G = d9
	goto aO
aP:
	eb = m.G1
	if eb == 2 {
		goto bX
	}
	ao = h
	ap = G
bY:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto bZ
	}
	aY = 0
b0:
	if base.B2i32(ei == 0)|base.B2i32(aY == 0) != 0 {
		goto b1
	}
j:
	eA = m.G1
	if eA == 1 {
		d = G
		e = h
		f = i
		g = 35
		goto a
	}
	goto aQ
bX:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aX)))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ao = eg
	ap = eh
	goto bY
b2:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aZ
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ao
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ap
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	goto j
bZ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aY = ep
	goto b0
b1:
	aZ = 0
	m.StepsLeft = b - 1
	Fn4342(m, ao, ap, aZ)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto b2
	}
	goto j
aR:
	m.StepsLeft = b - 1
	eC = Fn9884(m, 25223315, 10)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		d = G
		e = h
		f = i
		g = 36
		goto a
	}
	Y = eC
	goto aS
aT:
	eF = *(*int32)(unsafe.Add(a, _consts[117]))
	k = eF
	goto aU
aV:
	eH = m.G1
	if eH == 2 {
		goto b3
	}
	ar = i
	as = Y
	Z = k
b4:
	eP = m.G1
	if eP == 2 {
		goto b5
	}
	at = 0
b6:
	eW = m.G1
	a1 = 0
	if base.B2i32(eW == a1)|base.B2i32(at == a1) != 0 {
		goto b7
	}
	aa = Z
b8:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(at == 1) != 0 {
		goto b9
	}
ca:
	e1 = m.G1
	if e1 == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		d = k
		e = Y
		f = i
		g = 37
		goto a
	}
	j = a5
	goto aW
b3:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(aq)))
	eN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = eM
	as = eN
	Z = eO
	goto b4
l:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = a4
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a3
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	a5 = 0
	goto k
b5:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	at = eV
	goto b6
b7:
	m.StepsLeft = b - 1
	eX = Fn4334(m, ar, as, Z)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		a3 = Z
		a4 = 0
		goto l
	}
	aa = eX
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn11009(m, aa)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	e0 = m.G1
	if e0 == a2 {
		a3 = aa
		a4 = a2
		goto l
	}
	goto ca
cb:
	a5 = aa
	goto k
aX:
	a6 = 0
	fd = m.G1
	if fd == 2 {
		goto cc
	}
	n = j
	ab = 5206
cd:
	fk = m.G1
	if fk == 2 {
		goto ce
	}
	ac = a6
cf:
	fr = m.G1
	if fr != 0 {
		goto cg
	}
	a8 = base.B2i32(n == 0)
ch:
	fs = m.G1
	if fs == 0 {
		goto ci
	}
cj:
	fu = m.G1
	bd = 0
	if base.B2i32(fu == bd)|base.B2i32(ac == bd) != 0 {
		goto ck
	}
cl:
	fw = m.G1
	if fw == 0 {
		goto m
	}
d:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(ac == 1) != 0 {
		goto cm
	}
cn:
	fz = m.G1
	if fz == 0 {
		goto co
	}
cp:
	fA = m.G1
	if fA == 0 {
		goto cq
	}
	av = n
cr:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(ac == 2) != 0 {
		goto cs
	}
ct:
	fE = m.G1
	if fE == 0 {
		goto cu
	}
m:
	fO = m.G1
	if fO == 1 {
		d = k
		e = j
		f = i
		g = 38
		goto a
	}
	goto aY
cc:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 8
	fh = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(a7)))
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	n = fi
	ab = fj
	goto cd
e:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ax
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aw
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ab
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	goto m
ce:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	ac = fq
	goto cf
cg:
	a8 = a6
	goto ch
ci:
	if a8 != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a9&31 != 2 {
		goto d
	}
	ba = 8194
	if a9&ba == ba {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(n+68))) = ab
	ft = *(*int32)(unsafe.Add(a, uint32(n)))
	H = ft
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = H | 131072
	if H != bb {
		goto cw
	}
cx:
	goto cj
cw:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == ad {
		goto cy
	}
	bc = ad
cz:
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if ad != H {
		H = ad
		goto cv
	}
	goto cx
cy:
	bc = bb
	goto cz
ck:
	m.StepsLeft = b - 1
	Fn4303(m, n, 4952, ab)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		aw = n
		ax = 0
		goto e
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn4982(m, n, 2)
	a = m.M
	b = m.StepsLeft
	be = 1
	fy = m.G1
	if fy == be {
		aw = n
		ax = be
		goto e
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	fB = *(*int32)(unsafe.Add(a, _consts[96]))
	av = fB
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4979(m, av, 25192651, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		aw = av
		ax = 2
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	fQ = Fn9884(m, 25332426, 3)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		d = k
		e = j
		f = i
		g = 39
		goto a
	}
	I = fQ
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4381(m, j, I, 5207, 2)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		d = k
		e = j
		f = I
		g = 40
		goto a
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	fV = Fn9884(m, 25302881, 2)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		d = k
		e = j
		f = I
		g = 41
		goto a
	}
	J = fV
	goto a4
a5:
	bg = 1
	m.StepsLeft = b - 1
	Fn4381(m, j, J, 5208, bg)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == bg {
		d = k
		e = j
		f = J
		g = 42
		goto a
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	f0 = Fn9884(m, 25258186, 6)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		d = k
		e = j
		f = J
		g = 43
		goto a
	}
	K = f0
	goto a8
a9:
	bh = 1
	m.StepsLeft = b - 1
	Fn4381(m, j, K, 5209, bh)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == bh {
		d = k
		e = j
		f = K
		g = 44
		goto a
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	f5 = Fn9884(m, 25169009, 6)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		d = k
		e = j
		f = K
		g = 45
		goto a
	}
	L = f5
	goto bc
bd:
	bi = 1
	m.StepsLeft = b - 1
	Fn4381(m, j, L, 5210, bi)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == bi {
		d = k
		e = j
		f = L
		g = 46
		goto a
	}
	goto be
bf:
	m.StepsLeft = b - 1
	ga = Fn9884(m, 25327948, 4)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		d = k
		e = j
		f = L
		g = 47
		goto a
	}
	N = ga
	goto bg
bh:
	bj = 1
	m.StepsLeft = b - 1
	Fn4381(m, j, N, 5211, bj)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == bj {
		d = k
		e = j
		f = N
		g = 48
		goto a
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	gf = Fn9884(m, 25220894, 5)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		d = k
		e = j
		f = N
		g = 49
		goto a
	}
	O = gf
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4381(m, j, O, 5212, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		d = k
		e = j
		f = O
		g = 50
		goto a
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	gk = Fn9884(m, 25186170, 7)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		d = k
		e = j
		f = O
		g = 51
		goto a
	}
	ay = gk
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4381(m, j, ay, 5213, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		d = k
		e = j
		f = ay
		g = 52
		goto a
	}
	goto f
	goto f
}
func Fn11906(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, dN, dO, dP, dQ, dR, q, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var b, f, bY, bZ, b0, b1, b2, ar, J, d1, d2, d3, d4, d5, d6, d7 int32
	var n, d8, d9, b3, b4, b5, E, ba, e, c, ea, b6, K, X, eb, as int32
	var b7, ec, bb, bc, b8, at, g, h, bd, ed, ee, ef, L, au, eg, b9 int32
	var eh, av, aw, ei, ca, ej, ek, be, el, Y, cb, em, cc, cd, Z, ax int32
	var en, eo, bf, bg, bh, ep, eq, er, es, et, eu, ev, ew, ce, ex, cf int32
	var cg, ey, ez, ch, eA, eB, ci, eC, eD, cj, ck, eE, eF, eG, bi, eH int32
	var cl, eI, eJ, eK, eL, eM, eN, eO, aa, cm, eP, cn, N, bj, ay, eQ int32
	var co, cp, bk, cq, bl, eR, eS, cr, eT, az, bm, eU, ab, eV, eW, eX int32
	var eY, eZ, aA, e0, e1, e2, e3, ac, F, cs, ct, e4, e5, e6, e7, e8 int32
	var e9, fa, cu, fb, cv, cw, aB, cx, cy, fc, fd, cz, O, fe, bn, cA int32
	var cB, aC, bo, bp, ff, cC, fg, fh, cD, B, fi, cE, cF, fj, fk, fl int32
	var fm, fn, fo, aD, fp, fq, fr, fs, ft, bq, br, bs, bt, fu, cG, i int32
	var ad, cH, cI, cJ, fv, ae, cK, cL, bu, cM, aE, o, j, bv, k, fw int32
	var fx, fy, P, aF, fz, cN, fA, aG, aH, fB, fC, fD, bw, fE, af, cO int32
	var fF, cP, cQ, ag, aI, fG, fH, bx, by, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, cR, fQ, cS, cT, fR, fS, cU, fT, fU, cV, fV, fW, cW, cX, fX int32
	var fY, fZ, bz, f0, cY, f1, f2, f3, f4, f5, f6, f7, ah, f8, cZ, ai int32
	var aJ, f9, ga, c0, c1, G, gb, aK, C, gc, c2, c3, c4, c5, aj, aL int32
	var ak, gd, ge, c6, gf, aM, bA, gg, al, gh, gi, gj, gk, gl, aN, gm int32
	var gn, gp, gq, am, H, c7, c8, gr, gs, gt, gu, gv, gw, gx, c9, gy int32
	var da, db, aO, dc, dd, gz, gA, de, Q, gB, bB, df, dg, aP, bC, bD int32
	var gC, dh, gD, gE, di, D, gF, dj, dk, gG, gH, gI, gJ, gK, gL, aQ int32
	var gM, gN, gO, gP, gQ, aR, aS, aT, aU, gR, dl, R, dm, dn, aV, aW int32
	var aX, gS, gT, do, gU, dp, dq, an, bE, aY, gV, dr, ds, S, gW, T int32
	var ao, ap, I, dt, bF, bG, bH, bI, bJ, aZ, bK, bL, bM, bN, gX, gY int32
	var gZ, du, bO, bP, p, a0, a1, a2, g0, dv, g1, dw, dx, dy, dz, U int32
	var a3, a4, V, g2, dA, a5, g3, g4, g5, dB, g6, dC, dD, bQ, a6, g7 int32
	var dE, dF, aq, bR, bS, W, g8, bT, g9, ha, hb, dG, hc, dH, dI, bU int32
	var a7, hd, bV, dJ, he, dK, dL, bW, hf, dM, l, hg, r, s, t, u int32
	var v, w, x, y, hh, hi, hj, hk, hl, hm, z, hn, ho, hp int32
	var a8, hq, hr, hs, ht, hu, hv, hw, hx, a9, hy, hz, hA, hB, hC, hD int64
	var hE, hF, bX, hG, hH int64
	A = 0
	dN = m.G1
	if dN == 2 {
		goto z
	}
	b = l0
	f = l1
	bY = A
	bZ = A
	b0 = A
	b1 = A
	b2 = A
	ar = A
	J = A
A:
	d1 = m.G1
	if d1 == 2 {
		goto B
	}
	n = A
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	E = bY
	ba = bZ
	e = b0
	c = b1
E:
	ea = m.G1
	if ea == 0 {
		goto F
	}
	K = ba
	X = b2
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	at = E
	g = K
	h = X
	bd = ar
I:
	ed = m.G1
	if ed == 0 {
		goto J
	}
	L = at
	au = bd
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	av = L
	aw = au
M:
	ei = m.G1
	ca = 0
	if base.B2i32(ei == ca)|base.B2i32(n == ca) != 0 {
		goto N
	}
	be = av
O:
	el = m.G1
	if el == 0 {
		N = be
		bj = g
		ay = aw
		goto l
	}
	Y = be
	cb = aw
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
	cd = cb
R:
	Z = Y
	ax = cd
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	bg = Z
	bh = ax
U:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(n == 1) != 0 {
		goto V
	}
	cn = bg
W:
	N = cn
	bj = g
	ay = bh
l:
	eQ = m.G1
	if eQ == 0 {
		goto X
	}
	cp = bj
Y:
	bk = N
	cq = cp
	bl = ay
Z:
	eR = m.G1
	if eR == 0 {
		goto aa
	}
	az = f
	bm = cq
ab:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(n == 2) != 0 {
		goto ac
	}
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	bq = az
	br = bk
	bs = bm
	bt = bl
m:
	fu = m.G1
	if fu == 0 {
		goto af
	}
	i = bq
	ad = br
	cH = bs
	cI = h
	cJ = bt
ag:
	fv = m.G1
	if fv == 0 {
		goto ah
	}
	aE = ad
	o = cH
	j = cI
	bv = cJ
	k = J
ai:
	fw = m.G1
	if fw == 0 {
		goto aj
	}
	P = aE
	aF = bv
ak:
	fz = m.G1
	if fz == 0 {
		goto al
	}
	aG = P
	aH = aF
am:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 3) != 0 {
		goto an
	}
	bw = aG
ao:
	fE = m.G1
	if fE == 0 {
		ai = bw
		aJ = aH
		goto n
	}
	af = bw
	cO = aH
ap:
	fF = m.G1
	if fF == 0 {
		goto aq
	}
	cQ = cO
ar:
	ag = af
	aI = cQ
as:
	fG = m.G1
	if fG == 0 {
		goto at
	}
	bx = ag
	by = aI
au:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(n == 4) != 0 {
		goto av
	}
	cZ = bx
aw:
	ai = cZ
	aJ = by
n:
	f9 = m.G1
	if f9 == 0 {
		goto ax
	}
	c0 = aJ
ay:
	c1 = ai
	G = c0
az:
	gb = m.G1
	if gb == 0 {
		goto aA
	}
	c4 = c1
	c5 = o
aB:
	aj = c4
	aL = c5
	ak = G
e:
	gd = m.G1
	if gd == 0 {
		goto aC
	}
	aM = i
	bA = aL
aD:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(n == 5) != 0 {
		goto aE
	}
aF:
	gQ = m.G1
	if gQ == 0 {
		goto aG
	}
	aR = aM
	aS = aj
	aT = bA
	aU = ak
f:
	gR = m.G1
	if gR == 0 {
		goto aH
	}
	R = aR
	dm = aS
	dn = aT
	aV = j
	aW = aU
	aX = k
aI:
	gS = m.G1
	if gS == 0 {
		goto aJ
	}
	an = dm
	bE = dn
	aY = e
aK:
	gV = m.G1
	if gV == 0 {
		goto aL
	}
	bJ = an
	aZ = bE
	bK = aY
	bL = aV
	bM = aW
	bN = aX
aM:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(n == 6) != 0 {
		goto aN
	}
	du = bK
aO:
	bO = bJ
	bP = aZ
	p = du
	a0 = bL
	a1 = bM
	a2 = bN
o:
	g0 = m.G1
	if g0 == 0 {
		goto aP
	}
	U = R
	a3 = bO
	a4 = bP
	V = p
aQ:
	g2 = m.G1
	if g2 == 0 {
		goto aR
	}
	a5 = a4
aS:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(n == 7) != 0 {
		goto aT
	}
aU:
	g5 = m.G1
	if g5 == 0 {
		goto aV
	}
	dC = a5
	dD = V
aW:
	bQ = dC
	a6 = dD
p:
	g7 = m.G1
	if g7 == 0 {
		goto aX
	}
	aq = U
	bR = a3
	bS = bQ
	W = a6
aY:
	g8 = m.G1
	if g8 == 0 {
		goto aZ
	}
	bT = bS
a0:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(n == 8) != 0 {
		goto a1
	}
a2:
	hb = m.G1
	if hb == 0 {
		goto a3
	}
	dH = b
	dI = W
a4:
	bU = dH
	a7 = dI
q:
	hd = m.G1
	if hd == 0 {
		goto a5
	}
	bV = bU
	dJ = a7
a6:
	he = m.G1
	if he == 0 {
		goto a7
	}
	dL = bV
a8:
	bW = dL
r:
	hf = m.G1
	if hf != 0 {
		goto a9
	}
	dM = 0
ba:
	l = dM
a:
	hg = m.G1
	if hg == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 36
	dR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	dT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = dS
	f = d0
	bY = dT
	bZ = dU
	b0 = dV
	b1 = dW
	b2 = dY
	ar = dX
	J = dZ
	goto A
b:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = y
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = x
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 36
	m.StepsLeft = d
	return 0
B:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	n = d7
	goto C
D:
	d9 = m.G0
	b3 = d9 - 160
	m.G0 = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b+176)))
	b5 = f + 1
	E = b4
	ba = base.B2i32(uint32(b5) < uint32(b4))
	e = b5
	c = b3
	goto E
F:
	if ba != 0 {
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		K = b6
		X = base.B2i32(b6 == 36)
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
H:
	if X != 0 {
		i = f
		ad = E
		cH = K
		cI = X
		cJ = ar
		goto ag
	}
	if K == 123 {
		R = f
		dm = E
		dn = K
		aV = X
		aW = ar
		aX = J
		goto aI
	}
	if K != 64 {
		bV = b
		dJ = e
		goto a6
	}
	as = f + 2
	if uint32(E) <= uint32(as) {
		goto bc
	}
	b7 = f + 3
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ec == 64 {
		goto bd
	}
	bb = as
be:
	if uint32(b7) < uint32(E) {
		goto bf
	}
	bc = as
bg:
	b8 = E - bc
	at = base.B2i32(b8 <= 0)
	g = bc
	h = b8
	bd = bb
	goto I
bc:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
bd:
	bb = b7
	goto be
bf:
	bc = bb
	goto bg
J:
	if at != 0 {
		bq = f
		br = at
		bs = g
		bt = bd
		goto m
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+486))))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	L = ef
	au = base.B2i32(ee != 1)
	goto K
L:
	if au != 0 {
		Y = L
		cb = au
		goto P
	}
	b9 = base.B2i32(0 <= L)
	if 0 <= L {
		Z = L
		ax = b9
		goto S
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+336)))
	av = eh
	aw = b9
	goto M
N:
	m.StepsLeft = d - 1
	ej = Fn11585(m, av, g, h)
	a = m.M
	d = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		r = f
		s = av
		t = g
		u = e
		v = h
		w = aw
		x = J
		y = 0
		goto b
	}
	be = ej
	goto O
Q:
	cc = base.B2i32(Y < 0)
	if Y < 0 {
		bg = Y
		bh = cc
		goto U
	}
	cd = cc
	goto R
T:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[119]))))
	bf = eo & 1
	if bf != 0 {
		bk = Z
		cq = bf
		bl = ax
		goto Z
	}
	N = base.B2i32(Z == 95)
	bj = bf
	ay = ax
	goto l
V:
	eq = m.G1
	if eq == 2 {
		goto bh
	}
	ce = 0
bi:
	ex = m.G1
	cf = 0
	if base.B2i32(ex == cf)&base.B2i32(cf <= h) != 0 {
		goto bj
	}
	eH = m.G1
	cl = 0
	if base.B2i32(eH == cl)|base.B2i32(ce == cl) != 0 {
		goto bk
	}
bl:
	eJ = m.G1
	if eJ == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cm = 1
	eP = m.G1
	if eP == cm {
		r = f
		s = bg
		t = g
		u = e
		v = h
		w = bh
		x = J
		y = cm
		goto b
	}
	cn = aa
	goto W
bn:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	aa = 0
	goto c
bh:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ce = ew
	goto bi
bj:
	cg = 0
	if h == cg {
		bi = cg
		goto s
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[120]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[121]))))
	if ch == 0 {
		goto bo
	}
	if h == 1 {
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[120]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eB+ch<<4)+uint32(_consts[121]))))
	if ci == 0 {
		goto bp
	}
	if h == 2 {
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[120]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(eD+ci<<4)+uint32(_consts[121]))))
	if cj == 0 {
		goto bq
	}
	if h == 3 {
		goto g
	}
	ck = 4
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[120]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+cj<<(uint(ck)%32))+uint32(_consts[121]))))
	if eG == 0 {
		bi = ck
		goto s
	}
g:
	bi = 0
s:
	aa = bi
	goto c
bo:
	aa = 1
	goto c
bp:
	aa = 2
	goto c
bq:
	aa = 3
	goto c
bk:
	m.StepsLeft = d - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	d = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bn
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	co = base.B2i32(N == 0)
	if N == 0 {
		bq = f
		br = N
		bs = co
		bt = ay
		goto m
	}
	cp = co
	goto Y
aa:
	eS = *(*int32)(unsafe.Add(a, uint32(b+200)))
	cr = base.B2i32(uint32(f) <= uint32(eS))
	if cr != 0 {
		a8 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = a8
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = 2
		*(*int64)(unsafe.Add(a, uint32(c)+136)) = a8
		*(*int64)(unsafe.Add(a, uint32(c)+144)) = a8
		*(*int64)(unsafe.Add(a, uint32(c)+152)) = a8
		hq = *(*int64)(unsafe.Add(a, uint32(c)+124))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(c)+132))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = hr
		hs = *(*int64)(unsafe.Add(a, uint32(c)+140))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(c)+148))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ht
		eT = *(*int32)(unsafe.Add(a, uint32(c)+156))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = eT
		az = c + 8
		bm = cr
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = f
	l = 154
	goto a
ac:
	ab = 0
	eV = m.G1
	if eV == 2 {
		goto br
	}
	ac = b
	F = az
	cs = ab
	ct = ab
bs:
	e4 = m.G1
	if e4 == 2 {
		goto bt
	}
	cu = ab
bu:
	fb = m.G1
	if fb == 0 {
		goto bv
	}
	aB = cs
	cx = ab
	cy = ab
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	bo = aB
	bp = ct
by:
	ff = m.G1
	cC = 0
	if base.B2i32(ff == cC)|base.B2i32(cu == cC) != 0 {
		goto bz
	}
	cD = bo
bA:
	B = cD
t:
	fi = m.G1
	if fi == 0 {
		goto bB
	}
u:
	fs = m.G1
	if fs == 1 {
		r = az
		s = bk
		t = bm
		u = e
		v = h
		w = bl
		x = J
		y = 2
		goto b
	}
	goto ad
br:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ac = e0
	F = e3
	cs = e1
	ct = e2
	goto bs
bC:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bp
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	goto u
bt:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cu = fa
	goto bu
bv:
	cv = ac + 152
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aB = cw
	cx = cv
	cy = base.B2i32(cw == 0)
	goto bw
bx:
	if cy == 0 {
		goto bD
	}
	cz = ac + 16
	O = *(*int32)(unsafe.Add(a, uint32(cz)))
	if O == 0 {
		goto h
	}
	fe = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(O+8)))
	cA = fe - bn
	cB = O + bn
	aC = (-12 - cB) & 3
	if uint32(cA) < uint32(aC) {
		goto h
	}
	if uint32(cA-aC) < 36 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aC + bn + 36
	B = aC + (cB + 12)
	goto t
bD:
	fd = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = fd
	B = aB
	goto t
h:
	bo = O
	bp = cz
	goto by
bz:
	m.StepsLeft = d - 1
	fg = Fn11503(m, bp, 36, 4)
	a = m.M
	d = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bC
	}
	cD = fg
	goto bA
bB:
	cE = ac + 112
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	hu = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(B))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = hx
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(cE))) = B
	goto u
ae:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 53
	goto a
af:
	cG = b + 204
	*(*int32)(unsafe.Add(a, uint32(cG))) = e
	bW = cG
	goto r
ah:
	ae = i + 2
	if uint32(ad) <= uint32(ae) {
		goto bE
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cK != 45 {
		bu = ae
		goto v
	}
	cL = i + 3
	if uint32(cL) < uint32(ad) {
		bu = cL
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = ae
	l = 154
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
v:
	cM = ad - bu
	aE = base.B2i32(cM <= 0)
	o = ae
	j = bu
	bv = cK
	k = cM
	goto ai
aj:
	if aE != 0 {
		c1 = aE
		G = bv
		goto az
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b+486))))
	fy = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	P = fy
	aF = base.B2i32(fx != 1)
	goto ak
al:
	if aF != 0 {
		af = P
		cO = aF
		goto ap
	}
	cN = base.B2i32(0 <= P)
	if 0 <= P {
		ag = P
		aI = cN
		goto as
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b+336)))
	aG = fA
	aH = cN
	goto am
an:
	m.StepsLeft = d - 1
	fC = Fn11585(m, aG, j, k)
	a = m.M
	d = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		r = i
		s = aG
		t = o
		u = e
		v = j
		w = aH
		x = k
		y = 3
		goto b
	}
	bw = fC
	goto ao
aq:
	cP = base.B2i32(af < 0)
	if af < 0 {
		bx = af
		by = cP
		goto au
	}
	cQ = cP
	goto ar
at:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[119]))))
	if fH&1 != 0 {
		aj = ag
		aL = o
		ak = aI
		goto e
	}
	ai = base.B2i32(ag == 95)
	aJ = aI
	goto n
av:
	fJ = m.G1
	if fJ == 2 {
		goto bF
	}
	cR = 0
bG:
	fQ = m.G1
	cS = 0
	if base.B2i32(fQ == cS)&base.B2i32(cS <= k) != 0 {
		goto bH
	}
	f0 = m.G1
	cY = 0
	if base.B2i32(f0 == cY)|base.B2i32(cR == cY) != 0 {
		goto bI
	}
bJ:
	f2 = m.G1
	if f2 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f8 = m.G1
	if f8 == 1 {
		r = i
		s = bx
		t = o
		u = e
		v = j
		w = by
		x = k
		y = 4
		goto b
	}
	cZ = ah
	goto aw
bL:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	ah = 0
	goto d
bF:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cR = fP
	goto bG
bH:
	cT = 0
	if k == cT {
		bz = cT
		goto w
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[120]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[121]))))
	if cU == 0 {
		goto bM
	}
	if k == 1 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[120]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+cU<<4)+uint32(_consts[121]))))
	if cV == 0 {
		goto bN
	}
	if k == 2 {
		goto i
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[120]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(fW+cV<<4)+uint32(_consts[121]))))
	if cW == 0 {
		goto bO
	}
	if k == 3 {
		goto i
	}
	cX = 4
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[120]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+cW<<(uint(cX)%32))+uint32(_consts[121]))))
	if fZ == 0 {
		bz = cX
		goto w
	}
i:
	bz = 0
w:
	ah = bz
	goto d
bM:
	ah = 1
	goto d
bN:
	ah = 2
	goto d
bO:
	ah = 3
	goto d
bI:
	m.StepsLeft = d - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	d = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bL
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if ai != 0 {
		aj = ai
		aL = o
		ak = aJ
		goto e
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c0 = ga
	goto ay
aA:
	aK = G & 255
	if aK == 45 {
		aR = i
		aS = aK
		aT = o
		aU = G
		goto f
	}
	if uint32((aK-48)&255) < 10 {
		aj = aK
		aL = o
		ak = G
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gc = base.B2i32(uint32((C-127)&255) < 162)
	if uint32((C-127)&255) < 162 {
		aR = i
		aS = C
		aT = gc
		aU = G
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C-32)>>3)&536870908)+uint32(_consts[122])))
	c3 = base.B2i32(int32(uint32(c2)>>(uint(C)%32))&1 == 0)
	if int32(uint32(c2)>>(uint(C)%32))&1 == 0 {
		aR = i
		aS = C
		aT = c3
		aU = G
		goto f
	}
	c4 = C
	c5 = c3
	goto aB
aC:
	ge = *(*int32)(unsafe.Add(a, uint32(b+200)))
	c6 = base.B2i32(uint32(i) <= uint32(ge))
	if c6 != 0 {
		a9 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+92)) = a9
		*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
		*(*int64)(unsafe.Add(a, uint32(c)+100)) = a9
		*(*int64)(unsafe.Add(a, uint32(c)+108)) = a9
		*(*int64)(unsafe.Add(a, uint32(c)+116)) = a9
		hy = *(*int64)(unsafe.Add(a, uint32(c)+88))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = hy
		hz = *(*int64)(unsafe.Add(a, uint32(c)+96))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = hz
		hA = *(*int64)(unsafe.Add(a, uint32(c)+104))
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = hA
		hB = *(*int64)(unsafe.Add(a, uint32(c)+112))
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = hB
		gf = *(*int32)(unsafe.Add(a, uint32(c)+120))
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = gf
		aM = c + 48
		bA = c6
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = i
	l = 154
	goto a
aE:
	al = 0
	gh = m.G1
	if gh == 2 {
		goto bP
	}
	am = b
	H = aM
	c7 = al
	c8 = al
bQ:
	gr = m.G1
	if gr == 2 {
		goto bR
	}
	c9 = al
bS:
	gy = m.G1
	if gy == 0 {
		goto bT
	}
	aO = c7
	dc = al
	dd = al
bU:
	gz = m.G1
	if gz == 0 {
		goto bV
	}
	bC = aO
	bD = c8
bW:
	gC = m.G1
	dh = 0
	if base.B2i32(gC == dh)|base.B2i32(c9 == dh) != 0 {
		goto bX
	}
	di = bC
bY:
	D = di
x:
	gF = m.G1
	if gF == 0 {
		goto bZ
	}
y:
	gP = m.G1
	if gP == 1 {
		r = aM
		s = aj
		t = bA
		u = e
		v = j
		w = ak
		x = k
		y = 5
		goto b
	}
	goto aF
bP:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aN)))
	gn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	am = gm
	H = gq
	c7 = gn
	c8 = gp
	goto bQ
b0:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = am
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bD
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	goto y
bR:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	c9 = gx
	goto bS
bT:
	da = am + 152
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aO = db
	dc = da
	dd = base.B2i32(db == 0)
	goto bU
bV:
	if dd == 0 {
		goto b1
	}
	de = am + 16
	Q = *(*int32)(unsafe.Add(a, uint32(de)))
	if Q == 0 {
		goto j
	}
	gB = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	df = gB - bB
	dg = Q + bB
	aP = (-12 - dg) & 3
	if uint32(df) < uint32(aP) {
		goto j
	}
	if uint32(df-aP) < 36 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = aP + bB + 36
	D = aP + (dg + 12)
	goto x
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(aO+32)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = gA
	D = aO
	goto x
j:
	bC = Q
	bD = de
	goto bW
bX:
	m.StepsLeft = d - 1
	gD = Fn11503(m, bD, 36, 4)
	a = m.M
	d = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto b0
	}
	di = gD
	goto bY
bZ:
	dj = am + 112
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	hC = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = hF
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dk
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dk
	*(*int32)(unsafe.Add(a, uint32(dj))) = D
	goto y
aG:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 53
	goto a
aH:
	dl = b + 204
	*(*int32)(unsafe.Add(a, uint32(dl))) = e
	bW = dl
	goto r
aJ:
	gT = *(*int32)(unsafe.Add(a, uint32(b+200)))
	if !(uint32(gT) < uint32(R)) {
		do = b + 48
		gU = *(*int32)(unsafe.Add(a, uint32(do)))
		*(*int32)(unsafe.Add(a, uint32(do))) = gU + 1
		dp = b + 152
		dq = *(*int32)(unsafe.Add(a, uint32(dp)))
		an = dp
		bE = base.B2i32(dq == 0)
		aY = dq
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = R
	l = 154
	goto a
aL:
	if bE == 0 {
		goto b2
	}
	ds = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(ds)))
	if S == 0 {
		bF = an
		bG = aV
		bH = aW
		bI = aX
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ao = gW - T
	ap = S + T
	I = (-12 - ap) & 3
	if uint32(ao) < uint32(I) {
		bF = I
		bG = T
		bH = ao
		bI = ap
		goto k
	}
	if uint32(ao-I) < 36 {
		bF = I
		bG = T
		bH = ao
		bI = ap
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S+8))) = I + T + 36
	dt = ap + 12
	bO = I
	bP = dt
	p = I + dt
	a0 = T
	a1 = ao
	a2 = ap
	goto o
b2:
	dr = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	bO = an
	bP = dr
	p = aY
	a0 = aV
	a1 = aW
	a2 = aX
	goto o
k:
	bJ = bF
	aZ = ds
	bK = S
	bL = bG
	bM = bH
	bN = bI
	goto aM
aN:
	m.StepsLeft = d - 1
	gY = Fn11503(m, aZ, 36, 4)
	a = m.M
	d = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		r = R
		s = bJ
		t = aZ
		u = bK
		v = bL
		w = bM
		x = bN
		y = 6
		goto b
	}
	du = gY
	goto aO
aP:
	dv = b + 112
	g1 = *(*int32)(unsafe.Add(a, uint32(dv)))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bX
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = bX
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = bX
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = dw
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g1
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(dv))) = p
	*(*int32)(unsafe.Add(a, uint32(b+204))) = R + 2
	dy = b + 72
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	U = b - -64
	a3 = dy
	a4 = base.B2i32(dz == dw)
	V = dz
	goto aQ
aR:
	if a4 != 0 {
		bQ = a4
		a6 = V
		goto p
	}
	dA = V & 63
	if dA != 0 {
		bQ = dA
		a6 = V
		goto p
	}
	a5 = b + 16
	goto aS
aT:
	m.StepsLeft = d - 1
	Fn11867(m, a5, U)
	a = m.M
	d = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		r = U
		s = a3
		t = a5
		u = V
		v = a0
		w = a1
		x = a2
		y = 7
		goto b
	}
	goto aU
aV:
	dB = b + 72
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = dB
	dD = g6
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6 + 1
	hG = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = hG << 1
	dE = b + 96
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aq = b + 88
	bR = dE
	bS = base.B2i32(dF == 0)
	W = dF
	goto aY
aZ:
	if bS != 0 {
		bU = b
		a7 = W
		goto q
	}
	if W&63 != 0 {
		bU = b
		a7 = W
		goto q
	}
	bT = b + 16
	goto a0
a1:
	m.StepsLeft = d - 1
	Fn11867(m, bT, aq)
	a = m.M
	d = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		r = aq
		s = bR
		t = bT
		u = W
		v = a0
		w = a1
		x = a2
		y = 8
		goto b
	}
	goto a2
a3:
	dG = b + 96
	hc = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = dG
	dI = hc
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bR))) = a7 + 1
	hH = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = hH << 1
	l = 52
	goto a
a7:
	dK = bV + 204
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ
	dL = dK
	goto a8
a9:
	dM = bW
	goto ba
bb:
	m.G0 = c + 160
	m.StepsLeft = d
	return l
}
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, cW, cX, cY, cZ, c0, g, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, N, c, x, f, B, bS, bT, aw, ax, ay int32
	var az, bU, C, D, E, dg, dh, di, dj, dk, dl, dm, i, dn, do, G int32
	var bV, b, aA, bl, dp, dq, aB, dr, ds, dt, du, dv, ac, aC, aD, aE int32
	var aF, dw, bW, bX, dx, dy, dz, dA, dB, bY, dC, dD, aG, aH, dE, dF int32
	var dG, dH, dI, dJ, dK, bZ, dL, dM, b0, b1, dN, b2, dO, dP, dQ, b3 int32
	var dR, b4, dS, dT, dU, dV, dW, dX, b5, dY, dZ, d0, d1, d2, aI, aJ int32
	var aK, aL, aM, d3, b6, d4, bm, ad, ae, af, ag, d5, d6, d7, ah, d8 int32
	var b7, d9, ea, eb, b8, ai, aj, S, T, ec, ak, ed, b9, ee, ef, ca int32
	var eg, eh, U, ei, cb, ej, ek, O, el, em, en, eo, aN, aO, aP, aQ int32
	var ep, eq, bn, F, bo, bp, bq, br, bs, er, es, cc, et, cd, eu, ce int32
	var cf, aR, aS, aT, aU, aV, H, I, J, K, ev, aW, ew, ex, e, ey int32
	var cg, ch, ci, ez, al, V, P, am, eA, eB, eC, eD, eE, bt, an, eF int32
	var cj, bu, ck, cl, cm, eG, cn, eH, co, cp, eI, bv, bw, bx, aX, eJ int32
	var cq, eK, ao, aY, aZ, eL, eM, eN, cr, eO, cs, eP, eQ, a0, a1, a2 int32
	var a3, a4, eR, by, eS, eT, eU, eV, eW, W, eX, eY, eZ, e0, e1, e2 int32
	var a5, bz, bA, bB, bC, ct, e3, e4, e5, e6, e7, e8, e9, cu, fa, cv int32
	var Q, cw, fb, fc, bD, cx, cy, a6, fd, cz, fe, ff, cA, R, fg, fh int32
	var fi, fj, fk, fl, fm, fn, X, fo, fp, fq, cB, fr, cC, cD, a7, a8 int32
	var a9, bE, fs, ft, fu, cE, fv, fw, Y, ba, bb, fx, fy, fz, fA, fB int32
	var fC, bc, fD, fE, fF, fG, bd, bF, bG, bH, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, cF, fP, fQ, cG, fR, fS, fT, fU, fV, fW, fX, be, fY, fZ int32
	var f0, cH, f1, bI, f2, f3, A, ap, f4, bf, f5, L, f6, f7, cI, f8 int32
	var f9, ga, bg, bh, bi, gb, gc, aq, ar, as, gd, bj, at, bk, ge, gf int32
	var bJ, cJ, cK, au, Z, av, gg, cL, cM, cN, gh, cO, cP, cQ, gi, bK int32
	var bL, bM, bN, bO, bP, bQ, gj, cR, gk, gl, gm, gn, gp, gq, gr, cS int32
	var gs, gt, gu, gv, gw, gx, gy, cT, gz, gA, aa, bR, gB, cU, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, cV, gK, gL, gM, gN, gO, gP, gQ, j, k int32
	var l, n, o, p, q, r, s, t, u, v, w, gR, gS, gT, gU, gV int32
	var gW, h, gX, gY, gZ int32
	var ab, g0, y, g1, g2, g3, g4, g5, g6 int64
	_ = gC
	z = 0
	cW = m.G1
	if cW == 2 {
		goto l
	}
	N = l0
	c = l1
	x = l2
	f = l3
	B = l4
	bS = z
	bT = z
	aw = z
	ax = z
	ay = z
	az = z
	bU = z
	C = z
	D = z
	E = z
m:
	dg = m.G1
	if dg == 2 {
		goto n
	}
	i = z
o:
	dn = m.G1
	if dn == 0 {
		goto p
	}
	b = bS
	aA = bT
	bl = bU
q:
	dp = m.G1
	if dp == 0 {
		goto r
	}
	aB = aA
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	ac = aB
	aC = aw
	aD = ax
	aE = ay
	aF = az
u:
	dw = m.G1
	bW = 0
	if base.B2i32(dw == bW)|base.B2i32(i == bW) != 0 {
		goto v
	}
w:
	d2 = m.G1
	if d2 == 0 {
		goto x
	}
	aI = ac
	aJ = aC
	aK = aD
	aL = aE
	aM = aF
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
A:
	bm = aI
	ad = aJ
	ae = aK
	af = aL
	ag = aM
B:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
D:
	d7 = m.G1
	if d7 != 0 {
		goto E
	}
	ah = b + 80
F:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	ea = m.G1
	if ea == 0 {
		goto I
	}
	b8 = ah
	ai = ad
	aj = ae
	S = af
	T = ag
J:
	ec = m.G1
	if ec != 0 {
		goto K
	}
	ak = b + 80
L:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
	ca = B
N:
	eg = m.G1
	if eg == 0 {
		goto O
	}
	U = ca
P:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
	O = x
R:
	el = m.G1
	if el == 0 {
		goto S
	}
	aN = O
	aO = ak
	aP = ai
	aQ = aj
T:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	bn = aN
	F = U
	bo = aO
	bp = aP
	bq = aQ
	br = S
	bs = T
e:
	er = m.G1
	if er == 0 {
		goto W
	}
	aR = bn
	aS = bo
	aT = bp
	aU = bq
	aV = br
	H = bs
	I = C
	J = D
	K = E
X:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
	e = aR
Z:
	ey = m.G1
	if ey == 0 {
		goto aa
	}
	al = aS
	V = aT
	P = aU
	am = aV
ab:
	eA = m.G1
	if eA == 0 {
		goto ac
	}
	bv = F
	bw = al
	bx = V
	aX = am
ad:
	eJ = m.G1
	if eJ == 0 {
		goto ae
	}
	ao = bv
	aY = bw
	aZ = bx
af:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(i == 8) != 0 {
		goto ag
	}
ah:
	eN = m.G1
	if eN == 0 {
		goto ai
	}
	a0 = ao
	a1 = aY
	a2 = aZ
	a3 = P
	a4 = aX
aj:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 9) != 0 {
		goto ak
	}
	cC = a0
al:
	cD = a1
	a7 = a2
	a8 = a3
	a9 = a4
	bE = cC
am:
	fs = m.G1
	if fs == 0 {
		goto an
	}
	Y = f
	ba = bE
	bb = cD
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 10) != 0 {
		goto ap
	}
	bI = bb
aq:
	f2 = m.G1
	if f2 == 0 {
		goto ar
	}
	A = ba
	ap = bI
as:
	f4 = m.G1
	if f4 == 0 {
		goto at
	}
	bf = ap
au:
	f5 = m.G1
	if f5 == 0 {
		goto av
	}
	bg = c
	bh = A
	bi = bf
aw:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(i == 11) != 0 {
		goto ax
	}
ay:
	aq = bg
	ar = bh
	as = bi
c:
	gd = m.G1
	if gd == 0 {
		goto az
	}
	bj = aq
	at = ar
	bk = as
aA:
	ge = m.G1
	if ge == 0 {
		goto aB
	}
	au = bj
	Z = at
	av = bk
b:
	gg = m.G1
	if gg == 0 {
		goto aC
	}
aD:
	cL = au
	cM = Z
	cN = av
aE:
	gh = m.G1
	if gh == 0 {
		goto aF
	}
aG:
	cO = cL
	cP = cM
	cQ = cN
aH:
	gi = m.G1
	if gi == 0 {
		goto aI
	}
	bK = cO
	bL = Y
	bM = cP
	bN = cQ
	bO = a7
	bP = a8
	bQ = a9
f:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(i == 12) != 0 {
		goto aJ
	}
aK:
	gQ = m.G1
	if gQ == 0 {
		goto aL
	}
	m.StepsLeft = d
	return
l:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 60
	c0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	da = *(*int32)(unsafe.Add(a, uint32(g)+40))
	db = *(*int32)(unsafe.Add(a, uint32(g)+44))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+52))
	de = *(*int32)(unsafe.Add(a, uint32(g)+56))
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = c1
	c = df
	x = c2
	f = c3
	B = c4
	bS = c5
	bT = c6
	aw = c7
	ax = c8
	ay = c9
	az = da
	bU = db
	C = dc
	D = dd
	E = de
	goto m
a:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = w
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bl
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = v
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 60
	m.StepsLeft = d
	return
n:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	i = dm
	goto o
p:
	do = m.G0
	G = do - 176
	m.G0 = G
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(G)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = ab
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = G
	aA = base.B2i32(bV != 4)
	bl = bV
	goto q
r:
	if aA != 0 {
		b8 = aA
		ai = aw
		aj = ax
		S = ay
		T = az
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+472)))
	aB = base.B2i32(2 < uint32(dq))
	goto s
t:
	if aB != 0 {
		bm = aB
		ad = aw
		ae = ax
		af = ay
		ag = az
		goto B
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+172)))
	dt = *(*int32)(unsafe.Add(a, uint32(c+204)))
	du = *(*int32)(unsafe.Add(a, uint32(c+196)))
	dv = *(*int32)(unsafe.Add(a, uint32(c+200)))
	ac = dv
	aC = ds
	aD = dt
	aE = b + 168
	aF = du
	goto u
v:
	bX = 0
	dx = m.G1
	if dx == 2 {
		goto aM
	}
	aG = aE
	aH = aF
aN:
	dE = m.G1
	if dE == 2 {
		goto aO
	}
	bZ = bX
aP:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto aQ
	}
	b0 = base.B2i32(4294967125 < uint32(aH-171))
aR:
	if b0 != 0 {
		goto aS
	}
	b1 = 1
aT:
	if b1 != 0 {
		goto aU
	}
aV:
	dQ = m.G1
	if dQ == 0 {
		goto aW
	}
g:
	d1 = m.G1
	if d1 == 1 {
		j = c
		k = x
		l = f
		n = B
		o = ac
		p = aC
		q = aD
		r = aE
		s = aF
		t = C
		u = D
		v = E
		w = 0
		goto a
	}
	goto w
aM:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bY)))
	dD = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aG = dC
	aH = dD
	goto aN
aX:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aG
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = aH
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	goto g
aO:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bZ = dK
	goto aP
aQ:
	b0 = bX
	goto aR
aS:
	b1 = dL
	goto aT
aU:
	dN = m.G1
	b2 = 0
	if base.B2i32(dN == b2)|base.B2i32(bZ == b2) != 0 {
		goto aY
	}
aZ:
	dP = m.G1
	if dP == 0 {
		goto a0
	}
	goto aV
aY:
	m.StepsLeft = d - 1
	Fn12479(m, 25372750, 25298290, 723, 25249020)
	a = m.M
	d = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aX
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	b3 = aH << 1
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[123]))))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[124]))))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dR - b4
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4 + 27887792
	goto g
x:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g0
	aI = aD - ac
	aJ = ac - aC
	aK = b + 72
	aL = c + 4
	aM = c + 276
	goto y
z:
	m.StepsLeft = d - 1
	Fn11575(m, aL, aM, aJ, aI, 108, aK)
	a = m.M
	d = m.StepsLeft
	b6 = 1
	d4 = m.G1
	if d4 == b6 {
		j = c
		k = x
		l = f
		n = B
		o = aI
		p = aJ
		q = aK
		r = aL
		s = aM
		t = C
		u = D
		v = E
		w = b6
		goto a
	}
	goto A
C:
	m.StepsLeft = d - 1
	Fn11874(m, c)
	a = m.M
	d = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		j = c
		k = x
		l = f
		n = B
		o = bm
		p = ad
		q = ae
		r = af
		s = ag
		t = C
		u = D
		v = E
		w = 2
		goto a
	}
	goto D
E:
	ah = bm
	goto F
G:
	b7 = 1
	m.StepsLeft = d - 1
	Fn12083(m, c, ah, b7, 0, B)
	a = m.M
	d = m.StepsLeft
	d9 = m.G1
	if d9 == b7 {
		j = c
		k = x
		l = f
		n = B
		o = ah
		p = ad
		q = ae
		r = af
		s = ag
		t = C
		u = D
		v = E
		w = 3
		goto a
	}
	goto H
I:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	bn = x
	F = eb
	bo = ah
	bp = ad
	bq = ae
	br = af
	bs = ag
	goto e
K:
	ak = b8
	goto L
M:
	b9 = 0
	m.StepsLeft = d - 1
	ee = Fn11946(m, c, ak, b9, b9, B)
	a = m.M
	d = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		j = c
		k = x
		l = f
		n = B
		o = ak
		p = ai
		q = aj
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 4
		goto a
	}
	ca = ee
	goto N
O:
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	U = eh
	goto P
Q:
	cb = 1
	m.StepsLeft = d - 1
	ej = Fn12016(m, c, U, cb)
	a = m.M
	d = m.StepsLeft
	ek = m.G1
	if ek == cb {
		j = c
		k = x
		l = f
		n = U
		o = ak
		p = ai
		q = aj
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 5
		goto a
	}
	O = ej
	goto R
S:
	em = base.B2i32(O == 0)
	if O == 0 {
		bn = O
		F = U
		bo = em
		bp = ai
		bq = aj
		br = S
		bs = T
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(O+8)))
	eo = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aN = eo
	aO = c + 4
	aP = c + 276
	aQ = en
	goto T
U:
	m.StepsLeft = d - 1
	Fn11569(m, aO, aP, aQ, aN, 295)
	a = m.M
	d = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = c
		k = aN
		l = f
		n = U
		o = aO
		p = aP
		q = aQ
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 6
		goto a
	}
	goto V
W:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	cc = c + 28
	et = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = et + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	ce = 32
	if es == 134 {
		goto a1
	}
	cf = 0
a2:
	aR = cf
	aS = cd
	aT = eu
	aU = b - -64
	aV = b + 56
	H = b + 48
	I = b + 40
	J = b + ce
	K = b + 24
	goto X
a1:
	cf = ce
	goto a2
Y:
	aW = 0
	m.StepsLeft = d - 1
	ew = Fn11635(m, aT, aS, aR, aU, aW, aV, aW, H, I, aW, J, K, aW)
	a = m.M
	d = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		j = c
		k = aR
		l = f
		n = F
		o = aS
		p = aT
		q = aU
		r = aV
		s = H
		t = I
		u = J
		v = K
		w = 7
		goto a
	}
	e = ew
	goto Z
aa:
	cg = 8
	ch = *(*int32)(unsafe.Add(a, uint32(F+cg)))
	*(*int32)(unsafe.Add(a, uint32(e+cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	al = ez
	V = ci
	P = ch
	am = base.B2i32(ci == 0)
	goto ab
ac:
	if am == 0 {
		goto a3
	}
	if al != 0 {
		goto a4
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eE == 0 {
		goto a5
	}
	an = b + 96
d:
	eF = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ck = an
	cl = eF
a6:
	cm = e + 16
	*(*int32)(unsafe.Add(a, uint32(cm))) = F
	eG = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = eG + (cl - P)
	cn = e + 20
	eH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	co = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int64)(unsafe.Add(a, uint32(cn))) = base.I64_extend_i32_u(eH-co)<<32 | base.I64_extend_i32_u(co-cp)
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = g1
	eI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bv = eI
	bw = cn
	bx = cp
	aX = cm
	goto ad
a5:
	cj = b + 80
	bu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bu == 0 {
		bK = c
		bL = f
		bM = F
		bN = cj
		bO = bu
		bP = P
		bQ = am
		goto f
	}
	ck = cj
	cl = bu
	goto a6
h:
	bt = V + 8
	if bt == 0 {
		bK = c
		bL = f
		bM = F
		bN = bt
		bO = V
		bP = P
		bQ = am
		goto f
	}
	an = bt
	goto d
a3:
	if al == 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eC = *(*int32)(unsafe.Add(a, uint32(V+12)))
	eD = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if uint32(eB+al) <= uint32(eC+eD) {
		goto h
	}
	an = b + 108
	goto d
a4:
	an = b + 108
	goto d
ae:
	cq = 0
	if bv == cq {
		cD = bw
		a7 = bx
		a8 = P
		a9 = aX
		bE = cq
		goto am
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = b + 88
	aY = c + 156
	aZ = eK
	goto af
ag:
	m.StepsLeft = d - 1
	Fn11612(m, aY, aZ, ao)
	a = m.M
	d = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = c
		k = e
		l = f
		n = ao
		o = aY
		p = aZ
		q = P
		r = aX
		s = H
		t = I
		u = J
		v = K
		w = 8
		goto a
	}
	goto ah
ai:
	cr = c + 28
	eO = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = eO + 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g3
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	a0 = eQ
	a1 = cs
	a2 = eP
	a3 = b + 16
	a4 = b + 8
	goto aj
ak:
	by = 0
	eS = m.G1
	if eS == 2 {
		goto a7
	}
	a5 = a2
	bz = a1
	bA = a0
	bB = a3
	bC = a4
	ct = by
a8:
	e3 = m.G1
	if e3 == 2 {
		goto a9
	}
	cu = by
ba:
	fa = m.G1
	if fa == 0 {
		goto bb
	}
	Q = ct
	cw = by
bc:
	fb = m.G1
	if fb == 0 {
		goto bd
	}
be:
	fd = m.G1
	cz = 0
	if base.B2i32(fd == cz)|base.B2i32(cu == cz) != 0 {
		goto bf
	}
	cA = Q
bg:
	R = cA
bh:
	fg = m.G1
	if fg == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fr = m.G1
	if fr == 1 {
		j = c
		k = e
		l = f
		n = a0
		o = a1
		p = a2
		q = a3
		r = a4
		s = H
		t = I
		u = J
		v = K
		w = 9
		goto a
	}
	cC = cB
	goto al
a7:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(W)))
	eY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a5 = eX
	bz = e2
	bA = eY
	bB = eZ
	bC = e0
	ct = e1
	goto a8
bj:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a5
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = Q
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	cB = 0
	goto i
a9:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	cu = e9
	goto ba
bb:
	cv = *(*int32)(unsafe.Add(a, uint32(a5)))
	Q = cv
	cw = base.B2i32(cv == 0)
	goto bc
bd:
	if cw != 0 {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cx = fc - bD
	cy = Q + bD
	a6 = (-12 - cy) & 3
	if uint32(cx) < uint32(a6) {
		goto j
	}
	if !(uint32(cx-a6) < 24) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = a6 + bD + 24
		R = a6 + (cy + 12)
		goto bh
	}
j:
	goto be
bf:
	m.StepsLeft = d - 1
	fe = Fn11503(m, a5, 24, 4)
	a = m.M
	d = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bj
	}
	cA = fe
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bz
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(bA)
	fh = 5
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(fh)
	g4 = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = g5
	cB = R
	goto i
an:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = bE
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(e+52))) = g6
	ft = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(e+68))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(f)))
	if fu == 23 {
		goto bk
	}
bl:
	Y = c + 4
	ba = e + 28
	bb = c + 364
	goto ao
bk:
	cE = e + 2
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	fw = fv | 4
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(fw)
	goto bl
ap:
	fy = m.G1
	if fy == 2 {
		goto bm
	}
	bd = Y
	bF = bb
	bG = 25239291
	bH = 4
bn:
	fH = m.G1
	fI = m.G1
	if fI == 2 {
		goto bo
	}
	cF = 0
bp:
	if base.B2i32(fH == 0)|base.B2i32(cF == 0) != 0 {
		goto bq
	}
	cG = bd
br:
	fR = m.G1
	if fR == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f1 = m.G1
	if f1 == 1 {
		j = c
		k = e
		l = Y
		n = ba
		o = bb
		p = a7
		q = a8
		r = a9
		s = H
		t = I
		u = J
		v = K
		w = 10
		goto a
	}
	bI = cH
	goto aq
bm:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 16
	fC = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bc)))
	fE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = fD
	bF = fE
	bG = fF
	bH = fG
	goto bn
bt:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bH
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 16
	cH = 0
	goto k
bo:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cF = fO
	goto bp
bq:
	m.StepsLeft = d - 1
	fP = Fn11557(m, bd, bF, bG, bH, 2)
	a = m.M
	d = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bt
	}
	cG = fP
	goto br
bs:
	cH = cG
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bI
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	A = f3
	ap = bl - 4
	goto as
at:
	switch ap {
	case 0:
	case 1:
		bj = c
		at = A
		bk = ap
		goto aA
	default:
		au = c
		Z = A
		av = ap
		goto b
	}
	bf = base.B2i32(A == 0)
	goto au
av:
	if bf != 0 {
		aq = c
		ar = A
		as = bf
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		au = c
		Z = A
		av = L
		goto b
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if f6 != 14 {
		au = c
		Z = A
		av = L
		goto b
	}
	f7 = base.B2i32(A != 3)
	if A != 3 {
		aq = c
		ar = f7
		as = L
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+472)))
	f8 = base.B2i32(3 < uint32(cI))
	if 3 < uint32(cI) {
		aq = c
		ar = f8
		as = L
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	ga = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bg = c + 276
	bh = f9
	bi = ga
	goto aw
ax:
	m.StepsLeft = d - 1
	Fn11569(m, Y, bg, bh, bi, 24)
	a = m.M
	d = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		j = bg
		k = e
		l = Y
		n = bh
		o = bi
		p = a7
		q = a8
		r = a9
		s = H
		t = I
		u = J
		v = K
		w = 11
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 4
	cL = aq
	cM = ar
	cN = as
	goto aE
aB:
	if at != 0 {
		au = bj
		Z = at
		av = bk
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	gf = *(*int32)(unsafe.Add(a, uint32(bj+196)))
	bJ = *(*int32)(unsafe.Add(a, uint32(gf*12)+uint32(_consts[125])))
	if 8 < uint32(bJ) {
		goto bu
	}
	cJ = 0
bv:
	if bJ == 50 {
		goto bw
	}
	cK = cJ
bx:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cK
	cO = bJ
	cP = at
	cQ = bk
	goto aH
bu:
	cJ = 2
	goto bv
bw:
	cK = 5
	goto bx
aC:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = Z
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	goto aG
aI:
	m.G0 = b + 176
	m.StepsLeft = d
	return
aJ:
	cR = 0
	gk = m.G1
	if gk == 2 {
		goto by
	}
	cS = cR
bz:
	gs = m.G1
	if gs == 2 {
		goto bA
	}
	cT = cR
bB:
	gz = m.G1
	if gz == 0 {
		goto bC
	}
	bR = cS
bD:
	gB = m.G1
	cU = 0
	if base.B2i32(gB == cU)|base.B2i32(cT == cU) != 0 {
		goto bE
	}
bF:
	gE = m.G1
	if gE == 0 {
		goto bG
	}
bH:
	gP = m.G1
	if gP == 1 {
		j = bK
		k = e
		l = bL
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = H
		t = I
		u = J
		v = K
		w = 12
		goto a
	}
	goto aK
by:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cS = gr
	goto bz
bI:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + cV
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bR
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + cV
	goto bH
bA:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cT = gy
	goto bB
bC:
	gA = m.G0
	aa = gA - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 3217
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 25260585
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 25298506
	*(*int32)(unsafe.Add(a, uint32(aa))) = 25372769
	bR = aa
	goto bD
bE:
	m.StepsLeft = d - 1
	gC = Fn12569(m, 28474384, 25401602, bR)
	a = m.M
	d = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bI
	}
	goto bF
bG:
	m.StepsLeft = d - 1
	Fn12422(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
