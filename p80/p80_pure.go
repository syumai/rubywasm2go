package p80

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p70"
	"math"
	"unsafe"
)

func Fn129(m *base.Module, l0 int32) int32 {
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
	cW = base.B2i32(T == 25589584)
	if T == 25589584 {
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
	Fn5139(m, S, 25589584)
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
	Fn5099(m, ax, 25357498, c9)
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
	da = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = da
	ay = da
	goto b4
b5:
	db = 0
	m.StepsLeft = b - 1
	gr = Fn5661(m, ay, db, 32794, 1610612736, db, 16)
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
	Fn5671(m, C)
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
	gw = Fn5838(m, W)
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
	gQ = Fn143(m, Z, 0, e)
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
	hq = Fn4026(m, aG, F)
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
	Fn4030(m, t, 0, F, aF, t)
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
	Fn10641(m, s)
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
	h9 = Fn8135(m, aO, bV, bW, bX, dY)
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
	it = Fn143(m, ae, aS, e)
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
	iX = Fn5665(m, aX, 8, aY)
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
	ed = 27761744
c9:
	a0 = v + 16
	a1 = ed
	goto cU
c8:
	ed = 27761632
	goto c9
cV:
	m.StepsLeft = b - 1
	i3 = Fn9448(m, a0, a1, p)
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
	Fn5099(m, b9, 25357537, 0)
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
	Fn6095(m, u, L, n)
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
	jO = Fn160(m, ch, ci)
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
	Fn161(m, cf, cl)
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
	Fn10641(m, n)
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
	ku = Fn8135(m, bd, cq, cr, cs, eE)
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
	kN = Fn143(m, ai, bh, e)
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
	Fn5863(m, kZ, kY)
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
	Fn5140(m, N, 25217607)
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
	Fn5099(m, cJ, 25350671, cK)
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
	Fn5099(m, cN, 25350671, cO)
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
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fK, fL, fM, fN, fO, y, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, aM, ab, bB, c6, ac, I, c7, z, aN, A, B, C, f1 int32
	var f2, f3, f4, f5, f6, f7, d, f8, f9, c8, ga, aO, D, gb, c9, gc int32
	var gd, da, ge, as, at, gf, db, bC, gg, gh, gi, gj, gk, bD, gl, gm int32
	var gn, T, dc, dd, gp, gq, gr, gs, gt, gu, gv, bE, gw, de, gx, df int32
	var gy, aP, ad, gz, dg, gA, gB, J, gC, gD, gE, dh, bF, gF, di, gG int32
	var gH, dj, dk, dl, dm, gI, gJ, gK, gL, gM, gN, bG, gO, gP, gQ, bH int32
	var gR, au, gS, ae, gT, gU, gV, gW, gX, af, gY, gZ, g0, g1, g2, g3 int32
	var w, dn, do, aQ, bI, aR, g4, g5, g6, g7, g8, g9, ha, bJ, hb, bK int32
	var hc, dp, dq, aS, bL, hd, bM, bN, bO, dr, he, av, aT, aU, aV, aW int32
	var hf, ds, hg, hh, bP, hi, bQ, bR, bS, bT, bU, hj, hk, dt, hl, du int32
	var aX, hm, dv, dw, dx, dy, dz, dA, hn, ho, hp, hq, hr, hs, ag, ht int32
	var hu, hv, dB, dC, hw, bV, hx, v, bW, bX, hy, dD, hz, hA, hB, hC int32
	var hD, hE, hF, dE, hG, hH, hI, hJ, hK, hL, hM, dF, hN, hO, aY, hP int32
	var dG, hQ, hR, bY, hS, hT, hU, hV, hW, hX, dH, hY, hZ, h0, h1, h2 int32
	var dI, h3, c, h4, dJ, ah, aZ, h5, h6, h7, dK, h8, a0, h9, bZ, ia int32
	var ib, ic, id, ie, b0, ig, ih, ii, U, dL, dM, ij, ik, il, im, in int32
	var io, ip, b1, iq, dN, ir, dO, is, a1, ai, it, dP, iu, iv, K, iw int32
	var ix, iy, dQ, b2, iz, dR, iA, iB, dS, dT, dU, dV, iC, iD, iE, iF int32
	var iG, iH, b3, iI, iJ, iK, b4, iL, Y, iM, aj, iN, iO, iP, iQ, iR int32
	var ak, iS, iT, iU, iV, iW, iX, x, dW, dX, a2, b5, a3, iY, iZ, i0 int32
	var i1, i2, i3, i4, b6, i5, b7, i6, dY, dZ, a4, b8, i7, b9, ca, cb int32
	var d0, i8, aw, a5, a6, a7, a8, i9, d1, ja, jb, cc, jc, cd, ce, cf int32
	var cg, ch, jd, je, d2, jf, d3, a9, jg, d4, d5, d6, d7, d8, d9, jh int32
	var ji, jj, jk, jl, jm, al, jn, jo, jp, ea, jq, ba, jr, eb, bb, js int32
	var ci, jt, ju, jv, jw, jx, cj, jy, jz, jA, ax, ec, ed, jB, jC, jD int32
	var jE, jF, jG, jH, ee, jI, jJ, jK, ck, cl, jL, ef, eg, jM, jN, eh int32
	var jO, jP, jQ, jR, jS, jT, jU, cm, jV, jW, jX, ei, jY, cn, jZ, j0 int32
	var bc, j1, j2, j3, ej, j4, j5, ek, bd, el, be, j6, ay, j7, j8, j9 int32
	var ka, em, kb, p, az, kc, en, kd, ke, kf, co, kg, cp, kh, ki, eo int32
	var ep, kj, cq, eq, cr, er, kk, es, cs, kl, et, Z, r, ct, V, q int32
	var s, t, km, eu, kn, ko, kp, ev, L, kq, cu, kr, ks, ew, ex, N int32
	var aA, ey, kt, ku, kv, kw, ez, am, kx, ky, kz, kA, kB, W, u, kC int32
	var kD, eA, kE, kF, kG, kH, kI, kJ, kK, eB, kL, kM, kN, kO, kP, kQ int32
	var kR, eC, kS, kT, bf, kU, eD, kV, kW, cv, kX, kY, kZ, k0, k1, k2 int32
	var eE, k3, k4, k5, k6, k7, eF, k8, cw, k9, aB, la, lb, lc, ld, le int32
	var lf, lg, lh, li, lj, bg, lk, ll, lm, ln, lo, lp, lq, lr, eG, eH int32
	var ls, lt, eI, lu, lv, lw, lx, ly, lz, eJ, lA, lB, lC, lD, lE, eK int32
	var lF, F, lG, lH, bh, lI, lJ, lK, eL, eM, lL, bi, lM, lN, lO, an int32
	var lP, lQ, eN, lR, cx, lS, lT, lU, lV, lW, cy, lX, lY, lZ, aC, eO int32
	var eP, l3, l4, l5, l6, l7, l8, l9, eQ, ma, eR, mb, bj, bk, mc, eS int32
	var cz, md, me, aa, mf, cA, eT, mg, eU, eV, mh, mi, mj, mk, ml, mm int32
	var cB, mn, mo, mp, eW, mq, eX, eY, bl, mr, ms, mt, cC, mu, mv, mw int32
	var mx, eZ, cD, ao, ap, aD, my, e0, mz, mA, e1, e2, cE, aE, mB, cF int32
	var mC, mD, mE, mF, mG, e3, mH, mI, aq, e4, mJ, mK, mL, mM, mN, mO int32
	var mP, cG, mQ, e5, bm, e6, mR, bn, mS, e7, mT, mU, cH, mV, aF, e8 int32
	var mW, mX, cI, mY, mZ, e9, m0, fa, m1, fb, fc, fd, m2, m3, m4, m5 int32
	var m6, m7, fe, m8, m9, na, cJ, nb, aG, nc, aH, nd, ne, nf, ff, ng int32
	var nh, bo, ni, nj, nk, fg, nl, nm, fh, cK, aI, H, O, P, Q, R int32
	var S, nn, no, aJ, np, fi, nq, nr, ns, cL, nt, cM, nu, nv, nw, X int32
	var bp, nx, cN, ny, nz, nA, nB, nC, bq, nD, nE, nF, nG, cO, br, fj int32
	var fk, nH, nI, nJ, nK, nL, nM, nN, fl, nO, nP, cP, cQ, bs, nQ, fm int32
	var nR, nS, fn, nT, nU, fo, nV, nW, nX, nY, nZ, n0, bt, n1, n2, n3 int32
	var fp, n4, aK, n5, n6, fq, fr, n7, fs, n8, n9, oa, ob, oc, od, oe int32
	var ft, of, og, oh, oi, oj, ok, ol, fu, om, on, bu, oo, fv, op, oq int32
	var cR, or, os, ot, ou, ov, ow, fw, ox, oy, oz, oA, oB, fx, oC, cS int32
	var oD, bv, oE, cT, oF, oG, oH, oI, oJ, fy, oK, oL, ar, fz, oM, oN int32
	var oO, oP, oQ, oR, oS, cU, oT, fA, bw, fB, oU, bx, oV, fC, oW, oX int32
	var cV, oY, aL, fD, oZ, o0, cW, o1, o2, fE, o3, fF, o4, fG, fH, fI int32
	var o5, o6, o7, o8, o9, pa, fJ, pb, pc, pd, cX, pe, by, pf, pg, ph int32
	var bz, pi, pj, pk, cY, cZ, c0, c1, c2, bA, c3, c4, c5, pl, pm, pn int32
	var po, e, f, g, h, i, j, k, l, n, o, pp, pq, pr, ps, pt int32
	var pu, E, pv, pw, px int32
	_, _, _ = pg, pj, pm
	G = 0
	fK = m.G1
	if fK == 2 {
		goto B
	}
	aM = l0
	ab = l1
	bB = l2
	c6 = G
	ac = G
	I = G
	c7 = G
	z = G
	aN = G
	A = G
	B = G
	C = G
C:
	f1 = m.G1
	if f1 == 2 {
		goto D
	}
	d = G
E:
	f8 = m.G1
	if f8 == 0 {
		goto F
	}
	aO = c6
	D = c7
G:
	gb = m.G1
	if gb == 0 {
		goto H
	}
	as = ab
	at = aO
I:
	gf = m.G1
	db = 0
	if base.B2i32(gf == db)|base.B2i32(d == db) != 0 {
		goto J
	}
	au = aN
K:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	bV = as
M:
	hx = m.G1
	if hx == 0 {
		cY = bV
		cZ = at
		c0 = ac
		c1 = I
		c2 = z
		bA = au
		c3 = A
		c4 = B
		c5 = C
		goto i
	}
	v = bV
	bW = at
	bX = au
N:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	c = bX
P:
	h4 = m.G1
	if h4 == 0 {
		goto Q
	}
	ah = bW
	aZ = ac
R:
	h5 = m.G1
	if h5 == 0 {
		goto S
	}
	a0 = aZ
T:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
	Y = a0
V:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
	ba = I
X:
	jr = m.G1
	if jr == 0 {
		goto Y
	}
	bb = ah
Z:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	cn = bb
ab:
	jZ = m.G1
	if jZ == 0 {
		goto ac
	}
	bc = cn
ad:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	ej = bc
af:
	j4 = m.G1
	if j4 == 0 {
		goto ag
	}
	ek = ej
ah:
	bd = ek
	el = Y
	be = ba
ai:
	j6 = m.G1
	if j6 != 0 {
		goto aj
	}
	ay = base.B2i32(bd&2 == 0)
ak:
	j7 = m.G1
	if j7 == 0 {
		goto al
	}
	p = v
	az = bd
am:
	kc = m.G1
	if az != 0 {
		goto an
	}
	en = 1
ao:
	if en != 0 {
		goto ap
	}
	cp = az
aq:
	kh = m.G1
	if kh == 0 {
		goto ar
	}
	Z = cp
	r = ay
	ct = be
	V = z
	q = A
	s = B
	t = C
as:
	km = m.G1
	if km != 0 {
		goto at
	}
	if ct == 0 {
		goto au
	}
	kp = base.B2i32(uint32(V&4161536) < 65537)
	if uint32(V&4161536) < 65537 {
		W = kp
		u = V
		goto b
	}
	ev = p + 12
av:
	L = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if L == 2 {
		W = L
		u = V
		goto b
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if kq&32 == 0 {
		goto aw
	}
	ks = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if q != ks>>1 {
		W = L
		u = V
		goto b
	}
	ew = L + 12
ax:
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	N = L
	aA = ex
	ey = base.B2i32(ex&1 == 0)
ay:
	kt = m.G1
	if ey|kt == 0 {
		goto az
	}
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	ez = aA
aB:
	am = ez
aC:
	kx = m.G1
	if kx == 0 {
		goto aD
	}
	W = N
	u = am
b:
	kC = m.G1
	if kC == 0 {
		goto aE
	}
aF:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	cw = W
aH:
	k9 = m.G1
	if k9 == 0 {
		goto aI
	}
	aB = cw
aJ:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
aL:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(d == 11) != 0 {
		goto aM
	}
	F = Z
aN:
	lG = m.G1
	if lG == 0 {
		goto aO
	}
	bh = aB
aP:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	eL = bh
aR:
	eM = 1
	lL = m.G1
	if lL != 0 {
		goto aS
	}
	bi = q<<(uint(eM)%32) | eM
aT:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(d == 13) != 0 {
		goto aU
	}
	an = bi
aV:
	lP = m.G1
	lQ = m.G1
	if lQ != 0 {
		goto aW
	}
	eN = base.B2i32(r+1073741824 < 0)
aX:
	if lP|eN != 0 {
		goto aY
	}
	eY = 1
	bl = r<<(uint(eY)%32) | eY
aZ:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(d == 15) != 0 {
		goto a0
	}
	cC = bl
a1:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(d == 16) != 0 {
		goto a2
	}
a3:
	mw = m.G1
	if mw != 0 {
		goto a4
	}
	mx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eZ = mx
a5:
	cD = cC
	ao = an
	ap = u
	aD = eZ
j:
	my = m.G1
	if my == 0 {
		goto a6
	}
	cE = p
	aE = cD
a7:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 17) != 0 {
		goto a8
	}
	aG = cE
a9:
	nc = m.G1
	if nc == 0 {
		goto ba
	}
	aH = aD
bb:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(d == 18) != 0 {
		goto bc
	}
	ff = aG
bd:
	ng = m.G1
	if ng == 0 {
		goto be
	}
	bo = ff
bf:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(d == 19) != 0 {
		goto bg
	}
	fg = bo
bh:
	nl = m.G1
	if nl == 0 {
		goto bi
	}
	fh = aH
bj:
	cK = fg
	aI = fh
	H = aE
	O = ao
	P = ap
	Q = q
	R = s
	S = t
bk:
	nn = m.G1
	if nn == 0 {
		goto bl
	}
	aJ = cK
bm:
	np = m.G1
	if aJ != 0 {
		goto bn
	}
	fi = 1
bo:
	if fi != 0 {
		goto bp
	}
	cM = aJ
bq:
	nu = m.G1
	if nu == 0 {
		goto br
	}
	X = cM
	bp = aI
bs:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(d == 21) != 0 {
		goto bt
	}
	aK = bp
bu:
	n5 = m.G1
	n6 = m.G1
	if n6 != 0 {
		goto bv
	}
	fq = base.B2i32(aK != 2)
bw:
	if fq != 0 {
		goto bx
	}
	fr = 1
by:
	if fr != 0 {
		goto bz
	}
	bv = aK
bA:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(d == 23) != 0 {
		goto bB
	}
	by = bv
bC:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(d == 24) != 0 {
		goto bD
	}
bE:
	bz = by
bF:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(d == 25) != 0 {
		goto bG
	}
bH:
	cY = X
	cZ = bz
	c0 = H
	c1 = O
	c2 = P
	bA = c
	c3 = Q
	c4 = R
	c5 = S
i:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(d == 26) != 0 {
		goto bI
	}
bJ:
	po = m.G1
	if po == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 48
	fO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fU = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fV = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fW = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fX = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fY = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+44))
	f0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aM = fP
	ab = f0
	bB = fQ
	c6 = fR
	ac = fS
	I = fT
	c7 = fU
	z = fV
	aN = fW
	A = fX
	B = fY
	C = fZ
	goto C
a:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = o
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = n
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 48
	m.StepsLeft = b
	return 0
D:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	d = f7
	goto E
F:
	f9 = m.G0
	c8 = f9 - 16
	m.G0 = c8
	ga = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = ga
	D = c8
	goto G
H:
	if aO != 0 {
		v = ab
		bW = aO
		bX = aN
		goto N
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	gc = base.B2i32(c9&32 == 0)
	if c9&32 == 0 {
		goto bL
	}
	da = ab + 12
bM:
	ge = *(*int32)(unsafe.Add(a, uint32(da)))
	as = ge
	at = gc
	goto I
bL:
	gd = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	da = gd
	goto bM
J:
	bC = 0
	gg = m.G1
	if gg == 2 {
		goto bN
	}
	T = as
	dc = bC
	dd = bC
bO:
	gp = m.G1
	if gp == 2 {
		goto bP
	}
	bE = bC
bQ:
	gw = m.G1
	if gw == 0 {
		goto bR
	}
	aP = dc
	ad = dd
bS:
	gz = m.G1
	dg = 0
	if base.B2i32(gz == dg)|base.B2i32(bE == dg) != 0 {
		goto bT
	}
	J = aP
bU:
	gC = m.G1
	if gC == 0 {
		goto bV
	}
	bF = T
bW:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bE == 1) != 0 {
		goto bX
	}
bY:
	gH = m.G1
	if gH == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gR = m.G1
	if gR == 1 {
		e = as
		f = at
		g = ac
		h = I
		i = z
		j = aN
		k = A
		l = B
		n = C
		o = 0
		goto a
	}
	au = bH
	goto K
bN:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 12
	gk = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(bD)))
	gm = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	T = gl
	dc = gn
	dd = gm
	goto bO
k:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dm
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = ad
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 12
	bH = 0
	goto c
bP:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	bE = gv
	goto bQ
bR:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if de&8192 != 0 {
		goto b0
	}
	gx = *(*int32)(unsafe.Add(a, uint32(T+12)))
	df = gx
b1:
	gy = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = gy
	ad = df
	goto bS
b0:
	df = int32(uint32(de)>>15) & 127
	goto b1
bT:
	m.StepsLeft = b - 1
	gA = Fn4026(m, aP, ad)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		dk = T
		dl = aP
		dm = 0
		goto k
	}
	J = gA
	goto bU
bV:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if gD&32 != 0 {
		goto b2
	}
	gE = *(*int32)(unsafe.Add(a, uint32(T+20)))
	dh = gE
b3:
	bF = dh
	goto bW
b2:
	dh = T + 12
	goto b3
bX:
	m.StepsLeft = b - 1
	Fn4030(m, J, 0, ad, bF, J)
	a = m.M
	b = m.StepsLeft
	di = 1
	gG = m.G1
	if gG == di {
		dk = bF
		dl = J
		dm = di
		goto k
	}
	goto bY
bZ:
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if dj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(J+12))) = ad
		bH = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dj&-4161537 | ad<<15
	bH = J
	goto c
L:
	ae = 0
	gT = m.G1
	if gT == 2 {
		goto b4
	}
	w = au
	dn = ae
	do = ae
	aQ = ae
	bI = ae
	aR = ae
b5:
	g4 = m.G1
	if g4 == 2 {
		goto b6
	}
	bJ = ae
b7:
	hb = m.G1
	if hb != 0 {
		goto b8
	}
	bK = base.B2i32(w == 0)
b9:
	hc = m.G1
	if hc == 0 {
		goto ca
	}
	aS = bK
	bL = do
cb:
	hd = m.G1
	if hd == 0 {
		goto cc
	}
	av = aS
	aT = bL
	aU = aQ
	aV = bI
	aW = aR
cd:
	hf = m.G1
	ds = 0
	if base.B2i32(hf == ds)|base.B2i32(bJ == ds) != 0 {
		goto ce
	}
	bP = aT
cf:
	hi = m.G1
	if hi == 0 {
		goto cg
	}
ch:
	bQ = av
	bR = bP
	bS = aU
	bT = aV
	bU = aW
l:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bJ == 1) != 0 {
		goto ci
	}
	du = w
cj:
	aX = du
d:
	hm = m.G1
	if hm == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dC = 1
	hw = m.G1
	if hw == dC {
		e = as
		f = at
		g = ac
		h = I
		i = z
		j = au
		k = A
		l = B
		n = C
		o = dC
		goto a
	}
	bV = dB
	goto M
b4:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 24
	gX = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(af)))
	gZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	w = gY
	dn = g3
	do = g2
	aQ = gZ
	bI = g0
	aR = g1
	goto b5
n:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dA
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = dy
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = dz
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 24
	dB = 0
	goto m
b6:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	bJ = ha
	goto b7
b8:
	bK = dn
	goto b9
ca:
	if bK != 0 {
		aX = w
		goto d
	}
	if w&3 != 0 {
		aX = w
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	dq = dp & 2048
	if dq != 0 {
		aX = w
		goto d
	}
	aS = dp & 16789504
	bL = dq
	goto cb
cc:
	if aS != 0 {
		bQ = aS
		bR = bL
		bS = aQ
		bT = bI
		bU = aR
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w+12)))
	bN = w + 16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO <= bM {
		bQ = bM
		bR = bO
		bS = aQ
		bT = bN
		bU = aR
		goto l
	}
	dr = w + 20
	he = *(*int32)(unsafe.Add(a, uint32(dr)))
	av = bM
	aT = bO
	aU = he
	aV = bN
	aW = dr
	goto cd
ce:
	m.StepsLeft = b - 1
	hg = Fn5861(m, aU, av, 4, aT)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		dv = av
		dw = aT
		dx = aU
		dy = aV
		dz = aW
		dA = 0
		goto n
	}
	bP = hg
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(aV))) = av
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP
	goto ch
ci:
	m.StepsLeft = b - 1
	hk = Fn7679(m, w)
	a = m.M
	b = m.StepsLeft
	dt = 1
	hl = m.G1
	if hl == dt {
		dv = bQ
		dw = bR
		dx = bS
		dy = bT
		dz = bU
		dA = dt
		goto n
	}
	du = hk
	goto cj
ck:
	dB = aX
	goto m
O:
	dD = 0
	hz = m.G1
	if hz == 2 {
		goto cl
	}
	dE = dD
cm:
	hG = m.G1
	if hG == 2 {
		goto cn
	}
	dF = dD
co:
	hN = m.G1
	if hN == 0 {
		goto cp
	}
	aY = dE
cq:
	hP = m.G1
	dG = 0
	if base.B2i32(hP == dG)|base.B2i32(dF == dG) != 0 {
		goto cr
	}
	bY = aY
cs:
	hS = m.G1
	if hS == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h3 = m.G1
	if h3 == 1 {
		e = v
		f = bW
		g = ac
		h = I
		i = z
		j = bX
		k = A
		l = B
		n = C
		o = 2
		goto a
	}
	c = dI
	goto P
cl:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	dE = hF
	goto cm
cu:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + dH
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aY
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + dH
	dI = 0
	goto o
cn:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dF = hM
	goto co
cp:
	hO = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = hO
	goto cq
cr:
	m.StepsLeft = b - 1
	hQ = Fn5665(m, aY, 8, 40)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cu
	}
	bY = hQ
	goto cs
ct:
	*(*int64)(unsafe.Add(a, uint32(bY+12))) = 2
	dI = bY
	goto o
Q:
	dJ = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = dJ
	aZ = base.B2i32(dJ&1 == 0)
	goto R
S:
	if aZ != 0 {
		bd = ah
		el = aZ
		be = I
		goto ai
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if h6&32 != 0 {
		goto cv
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dK = h7
cw:
	h8 = *(*int32)(unsafe.Add(a, uint32(dK)))
	a0 = h8
	goto T
cv:
	dK = v + 12
	goto cw
U:
	bZ = 0
	ia = m.G1
	if ia == 2 {
		goto cx
	}
	U = a0
	dL = bZ
	dM = bZ
cy:
	ij = m.G1
	if ij == 2 {
		goto cz
	}
	b1 = bZ
cA:
	iq = m.G1
	if iq == 0 {
		goto cB
	}
	a1 = dL
	ai = dM
cC:
	it = m.G1
	dP = 0
	if base.B2i32(it == dP)|base.B2i32(b1 == dP) != 0 {
		goto cD
	}
	K = a1
cE:
	iw = m.G1
	if iw == 0 {
		goto cF
	}
	b2 = U
cG:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(b1 == 1) != 0 {
		goto cH
	}
cI:
	iB = m.G1
	if iB == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	iL = m.G1
	if iL == 1 {
		e = v
		f = ah
		g = a0
		h = I
		i = z
		j = c
		k = A
		l = B
		n = C
		o = 3
		goto a
	}
	Y = b4
	goto V
cx:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(b0)))
	ih = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	U = ig
	dL = ii
	dM = ih
	goto cy
p:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = dV
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dT
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = ai
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	b4 = 0
	goto e
cz:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	b1 = ip
	goto cA
cB:
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if dN&8192 != 0 {
		goto cK
	}
	ir = *(*int32)(unsafe.Add(a, uint32(U+12)))
	dO = ir
cL:
	is = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = is
	ai = dO
	goto cC
cK:
	dO = int32(uint32(dN)>>15) & 127
	goto cL
cD:
	m.StepsLeft = b - 1
	iu = Fn4026(m, a1, ai)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		dT = U
		dU = a1
		dV = 0
		goto p
	}
	K = iu
	goto cE
cF:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if ix&32 != 0 {
		goto cM
	}
	iy = *(*int32)(unsafe.Add(a, uint32(U+20)))
	dQ = iy
cN:
	b2 = dQ
	goto cG
cM:
	dQ = U + 12
	goto cN
cH:
	m.StepsLeft = b - 1
	Fn4030(m, K, 0, ai, b2, K)
	a = m.M
	b = m.StepsLeft
	dR = 1
	iA = m.G1
	if iA == dR {
		dT = b2
		dU = K
		dV = dR
		goto p
	}
	goto cI
cJ:
	dS = *(*int32)(unsafe.Add(a, uint32(K)))
	if dS&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(K+12))) = ai
		b4 = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dS&-4161537 | ai<<15
	b4 = K
	goto e
W:
	aj = 0
	iN = m.G1
	if iN == 2 {
		goto cO
	}
	x = Y
	dW = aj
	dX = aj
	a2 = aj
	b5 = aj
	a3 = aj
cP:
	iY = m.G1
	if iY == 2 {
		goto cQ
	}
	b6 = aj
cR:
	i5 = m.G1
	if i5 != 0 {
		goto cS
	}
	b7 = base.B2i32(x == 0)
cT:
	i6 = m.G1
	if i6 == 0 {
		goto cU
	}
	a4 = b7
	b8 = dX
cV:
	i7 = m.G1
	if i7 == 0 {
		goto cW
	}
	aw = a4
	a5 = b8
	a6 = a2
	a7 = b5
	a8 = a3
cX:
	i9 = m.G1
	d1 = 0
	if base.B2i32(i9 == d1)|base.B2i32(b6 == d1) != 0 {
		goto cY
	}
	cc = a5
cZ:
	jc = m.G1
	if jc == 0 {
		goto c0
	}
c1:
	cd = aw
	ce = cc
	cf = a6
	cg = a7
	ch = a8
q:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(b6 == 1) != 0 {
		goto c2
	}
	d3 = x
c3:
	a9 = d3
f:
	jg = m.G1
	if jg == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jq = m.G1
	if jq == 1 {
		e = v
		f = ah
		g = Y
		h = I
		i = z
		j = c
		k = A
		l = B
		n = C
		o = 4
		goto a
	}
	ba = ea
	goto X
cO:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 24
	iR = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(ak)))
	iT = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	iW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	x = iS
	dW = iX
	dX = iW
	a2 = iT
	b5 = iU
	a3 = iV
	goto cP
s:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = d9
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = d8
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 24
	ea = 0
	goto r
cQ:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	b6 = i4
	goto cR
cS:
	b7 = dW
	goto cT
cU:
	if b7 != 0 {
		a9 = x
		goto f
	}
	if x&3 != 0 {
		a9 = x
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	dZ = dY & 2048
	if dZ != 0 {
		a9 = x
		goto f
	}
	a4 = dY & 16789504
	b8 = dZ
	goto cV
cW:
	if a4 != 0 {
		cd = a4
		ce = b8
		cf = a2
		cg = b5
		ch = a3
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ca = x + 16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb <= b9 {
		cd = b9
		ce = cb
		cf = a2
		cg = ca
		ch = a3
		goto q
	}
	d0 = x + 20
	i8 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aw = b9
	a5 = cb
	a6 = i8
	a7 = ca
	a8 = d0
	goto cX
cY:
	m.StepsLeft = b - 1
	ja = Fn5861(m, a6, aw, 4, a5)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		d4 = aw
		d5 = a5
		d6 = a6
		d7 = a7
		d8 = a8
		d9 = 0
		goto s
	}
	cc = ja
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(a7))) = aw
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc
	goto c1
c2:
	m.StepsLeft = b - 1
	je = Fn7679(m, x)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jf = m.G1
	if jf == d2 {
		d4 = cd
		d5 = ce
		d6 = cf
		d7 = cg
		d8 = ch
		d9 = d2
		goto s
	}
	d3 = je
	goto c3
c4:
	ea = a9
	goto r
Y:
	if ah&8 != 0 {
		goto c5
	}
	eb = 25198364
c6:
	bb = eb
	goto Z
c5:
	eb = 25198299
	goto c6
aa:
	ci = 0
	jt = m.G1
	if jt == 2 {
		goto c7
	}
	ax = bb
	ec = ci
	ed = ci
c8:
	jB = m.G1
	if jB == 2 {
		goto c9
	}
	ee = ci
da:
	jI = m.G1
	if jI == 0 {
		goto db
	}
	ck = ec
	cl = ed
dc:
	jL = m.G1
	ef = 0
	if base.B2i32(jL == ef)|base.B2i32(ee == ef) != 0 {
		goto dd
	}
	eh = ax
de:
	jO = m.G1
	if jO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jY = m.G1
	if jY == 1 {
		e = v
		f = bb
		g = Y
		h = ba
		i = z
		j = c
		k = A
		l = B
		n = C
		o = 5
		goto a
	}
	cn = ei
	goto ab
c7:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 12
	jx = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(cj)))
	jz = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ax = jy
	ec = jA
	ed = jz
	goto c8
dg:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = eg
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ax
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = ck
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	ei = 0
	goto t
c9:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ee = jH
	goto da
db:
	m.StepsLeft = b - 1
	jJ = Fn12754(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jK = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	ck = jJ
	cl = jK
	goto dc
dd:
	eg = 0
	m.StepsLeft = b - 1
	jM = Fn10026(m, ax, ck, cl, eg)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		goto dg
	}
	eh = jM
	goto de
df:
	ei = eh
	goto t
ac:
	m.StepsLeft = b - 1
	j0 = Fn10035(m, cn)
	a = m.M
	b = m.StepsLeft
	bc = j0
	goto ad
ae:
	m.StepsLeft = b - 1
	j2 = Fn6067(m, c, bc, Y)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		e = v
		f = bc
		g = Y
		h = ba
		i = z
		j = c
		k = A
		l = B
		n = C
		o = 6
		goto a
	}
	ej = j2
	goto af
ag:
	j5 = *(*int32)(unsafe.Add(a, _consts[3]))
	ek = j5
	goto ah
aj:
	ay = el
	goto ak
al:
	if ay != 0 {
		cK = v
		aI = bd
		H = ay
		O = be
		P = z
		Q = A
		R = B
		S = C
		goto bk
	}
	j8 = *(*int32)(unsafe.Add(a, _consts[4]))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if j9&32 != 0 {
		goto dh
	}
	ka = *(*int32)(unsafe.Add(a, uint32(v)+20))
	em = ka
di:
	kb = *(*int32)(unsafe.Add(a, uint32(em)+4))
	p = kb
	az = j8
	goto am
dh:
	em = v + 12
	goto di
an:
	en = kc
	goto ao
ap:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(d == 7) != 0 {
		goto dj
	}
	co = az
dk:
	kg = m.G1
	if kg == 0 {
		goto dl
	}
dm:
	cp = co
	goto aq
dj:
	m.StepsLeft = b - 1
	ke = Fn10027(m, 25199237, 8)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		e = p
		f = az
		g = ay
		h = be
		i = z
		j = c
		k = A
		l = B
		n = C
		o = 7
		goto a
	}
	co = ke
	goto dk
dl:
	*(*int32)(unsafe.Add(a, _consts[4])) = co
	goto dm
ar:
	m.StepsLeft = b - 1
	ki = Fn10035(m, cp)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	ep = eo & 8192
	if ep != 0 {
		goto dn
	}
	kj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cq = kj
do:
	eq = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	er = *(*int32)(unsafe.Add(a, uint32(cr)))
	if er&32768 == 0 {
		goto dp
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	es = kk
dq:
	cs = *(*int32)(unsafe.Add(a, uint32(eq)))
	if cs&8192 != 0 {
		goto dr
	}
	kl = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	et = kl
ds:
	Z = cr
	r = et
	ct = ep
	V = eo
	q = es
	s = cs
	t = ki
	goto as
dn:
	cq = p + 12
	goto do
dp:
	es = int32(uint32(er)>>16) & 15
	goto dq
dr:
	et = int32(uint32(cs)>>15) & 127
	goto ds
at:
	N = ct
	aA = V
	ey = s
	goto ay
au:
	eu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	kn = base.B2i32(eu <= 2)
	if eu <= 2 {
		W = kn
		u = V
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ev = ko
	goto av
aw:
	cu = *(*int32)(unsafe.Add(a, uint32(L)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if q == kr>>1 {
		ew = cu
		goto ax
	}
	W = L
	u = cu
	goto b
az:
	am = aA >> 1
	goto aC
aA:
	m.StepsLeft = b - 1
	kv = Fn7484(m, aA)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		e = p
		f = Z
		g = r
		h = N
		i = aA
		j = c
		k = q
		l = s
		n = t
		o = 8
		goto a
	}
	ez = kv
	goto aB
aD:
	if r != am {
		W = N
		u = am
		goto b
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if ky&32 == 0 {
		kA = *(*int32)(unsafe.Add(a, uint32(N)+20))
		kB = *(*int32)(unsafe.Add(a, uint32(kA)))
		cD = r
		ao = N
		ap = am
		aD = kB
		goto j
	}
	kz = *(*int32)(unsafe.Add(a, uint32(N+12)))
	cD = r
	ao = N
	ap = am
	aD = kz
	goto j
aE:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	goto aF
aG:
	eA = 0
	kE = m.G1
	if kE == 2 {
		goto dt
	}
	eB = eA
du:
	kL = m.G1
	if kL == 2 {
		goto dv
	}
	eC = eA
dw:
	kS = m.G1
	if kS == 0 {
		goto dx
	}
	bf = eB
dy:
	kU = m.G1
	eD = 0
	if base.B2i32(kU == eD)|base.B2i32(eC == eD) != 0 {
		goto dz
	}
	cv = bf
dA:
	kX = m.G1
	if kX == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k8 = m.G1
	if k8 == 1 {
		e = p
		f = Z
		g = r
		h = W
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 9
		goto a
	}
	cw = eF
	goto aH
dt:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 4
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	eB = kK
	goto du
dC:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = 0
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + eE
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = bf
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + eE
	eF = 0
	goto u
dv:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	eC = kR
	goto dw
dx:
	kT = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = kT
	goto dy
dz:
	m.StepsLeft = b - 1
	kV = Fn5665(m, bf, 8, 40)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		goto dC
	}
	cv = kV
	goto dA
dB:
	*(*int64)(unsafe.Add(a, uint32(cv+12))) = 2
	eF = cv
	goto u
aI:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cw
	aB = D + 4
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn6021(m, Z, 258, aB)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		e = p
		f = Z
		g = r
		h = aB
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 10
		goto a
	}
	goto aL
aM:
	ld = m.G1
	if ld == 2 {
		goto dD
	}
	bg = 3
dE:
	lk = m.G1
	ll = m.G1
	if ll == 2 {
		goto dF
	}
	eG = 0
dG:
	if base.B2i32(lk == 0)|base.B2i32(eG == 0) != 0 {
		goto dH
	}
	eI = bg
dI:
	lu = m.G1
	if lu == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lF = m.G1
	if lF == 1 {
		e = p
		f = Z
		g = r
		h = aB
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 11
		goto a
	}
	F = eK
	goto aN
dD:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	bg = lj
	goto dE
dK:
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = eH
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	eJ = 4
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + eJ
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = bg
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + eJ
	eK = 0
	goto v
dF:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	eG = lr
	goto dG
dH:
	eH = 0
	m.StepsLeft = b - 1
	ls = Fn4026(m, eH, bg)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		goto dK
	}
	eI = ls
	goto dI
dJ:
	eK = eI
	goto v
aO:
	lH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bh = lH
	goto aP
aQ:
	m.StepsLeft = b - 1
	lJ = Fn4046(m, F, bh)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		e = p
		f = F
		g = r
		h = bh
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 12
		goto a
	}
	eL = lJ
	goto aR
aS:
	bi = eL
	goto aT
aU:
	m.StepsLeft = b - 1
	lN = Fn4046(m, F, bi)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		e = p
		f = F
		g = r
		h = bi
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 13
		goto a
	}
	an = lN
	goto aV
aW:
	eN = an
	goto aX
aY:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(d == 14) != 0 {
		goto dL
	}
	eX = r
dM:
	bl = eX
	goto aZ
dL:
	cx = 0
	lS = m.G1
	if lS == 2 {
		goto dN
	}
	aC = r
	eO = cx
	eP = cx
dO:
	l3 = m.G1
	if l3 == 2 {
		goto dP
	}
	eQ = cx
dQ:
	ma = m.G1
	if ma == 0 {
		goto dR
	}
	bj = eO
	bk = eP
dS:
	mc = m.G1
	eS = 0
	if base.B2i32(mc == eS)|base.B2i32(eQ == eS) != 0 {
		goto dT
	}
	aa = bj
dU:
	mf = m.G1
	if mf == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mq = m.G1
	if mq == 1 {
		e = p
		f = F
		g = r
		h = an
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 14
		goto a
	}
	eX = eW
	goto dM
dN:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 12
	lW = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(cy)))
	lY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	aC = lX
	eO = lY
	eP = lZ
	goto dO
dW:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = 0
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aC
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = bk
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 12
	eW = 0
	goto w
dP:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	eQ = l9
	goto dQ
dR:
	eR = aC >> 31
	mb = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = mb
	bk = eR ^ aC - eR
	goto dS
dT:
	cz = 1
	m.StepsLeft = b - 1
	md = Fn4236(m, bj, cz, cz)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == cz {
		goto dW
	}
	aa = md
	goto dU
dV:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cA&16384 != 0 {
		goto dX
	}
	mg = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = bk
	eU = cA
	eV = 1
dY:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = eV
	if aC < 0 {
		goto dZ
	}
d0:
	eW = aa
	goto w
dX:
	eT = cA&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	eU = eT
	eV = bk
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(aa))) = eU & -8193
	goto d0
a0:
	m.StepsLeft = b - 1
	ms = Fn4046(m, F, bl)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		e = p
		f = F
		g = bl
		h = an
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 15
		goto a
	}
	cC = ms
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4043(m, p, 2, F)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		e = p
		f = F
		g = cC
		h = an
		i = u
		j = c
		k = q
		l = s
		n = t
		o = 16
		goto a
	}
	goto a3
a4:
	eZ = F
	goto a5
a6:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	mz = base.B2i32(e0&32 == 0)
	if e0&32 == 0 {
		goto d1
	}
	e1 = p + 12
d2:
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e2
	cE = e2
	aE = mz
	goto a7
d1:
	mA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	e1 = mA
	goto d2
a8:
	cF = 0
	mC = m.G1
	if mC == 2 {
		goto d3
	}
	aq = aD
	e4 = cF
d4:
	mJ = m.G1
	if mJ == 2 {
		goto d5
	}
	cG = cF
d6:
	mQ = m.G1
	if mQ == 0 {
		goto d7
	}
	bm = e4
	e6 = cF
d8:
	mR = m.G1
	if mR == 0 {
		goto d9
	}
	bn = bm
ea:
	mS = m.G1
	e7 = 0
	if base.B2i32(mS == e7)|base.B2i32(cG == e7) != 0 {
		goto eb
	}
	cH = aq
ec:
	mV = m.G1
	if mV == 0 {
		goto ed
	}
	aF = cH
	e8 = bn
ee:
	mW = m.G1
	if mW == 0 {
		goto ef
	}
	cI = e8
eg:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(cG == 1) != 0 {
		goto eh
	}
	fa = aF
ei:
	m1 = m.G1
	if m1 == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	nb = m.G1
	if nb == 1 {
		e = cE
		f = aD
		g = aE
		h = ao
		i = ap
		j = c
		k = q
		l = s
		n = t
		o = 17
		goto a
	}
	aG = cJ
	goto a9
d3:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 8
	mG = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(e3)))
	mI = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	aq = mH
	e4 = mI
	goto d4
x:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = fd
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fb
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = fc
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 8
	cJ = 0
	goto g
d5:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	cG = mP
	goto d6
d7:
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	bm = e5
	e6 = e5 & 32768
	goto d8
d9:
	if e6 != 0 {
		aF = aq
		e8 = bm
		goto ee
	}
	bn = int32(uint32(bm)>>16) & 15
	goto ea
eb:
	m.StepsLeft = b - 1
	mT = Fn6033(m, aq, bn)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		fb = aq
		fc = bn
		fd = 0
		goto x
	}
	cH = mT
	goto ec
ed:
	cJ = cH
	goto g
ef:
	mX = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	cI = mX
	goto eg
eh:
	m.StepsLeft = b - 1
	mZ = Fn6033(m, aF, cI)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	m0 = m.G1
	if m0 == e9 {
		fb = aF
		fc = cI
		fd = e9
		goto x
	}
	fa = mZ
	goto ei
ej:
	cJ = fa
	goto g
ba:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aG
	aH = D + 4
	goto bb
bc:
	m.StepsLeft = b - 1
	ne = Fn6020(m, aG, 259, 260, aH)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		e = aG
		f = aH
		g = aE
		h = ao
		i = ap
		j = c
		k = q
		l = s
		n = t
		o = 18
		goto a
	}
	ff = ne
	goto bd
be:
	nh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bo = nh
	goto bf
bg:
	m.StepsLeft = b - 1
	nj = Fn6067(m, c, t, bo)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		e = bo
		f = aH
		g = aE
		h = ao
		i = ap
		j = c
		k = q
		l = s
		n = t
		o = 19
		goto a
	}
	fg = nj
	goto bh
bi:
	nm = *(*int32)(unsafe.Add(a, _consts[3]))
	fh = nm
	goto bj
bl:
	if aI&4 == 0 {
		cY = cK
		cZ = aI
		c0 = H
		c1 = O
		c2 = P
		bA = c
		c3 = Q
		c4 = R
		c5 = S
		goto i
	}
	no = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = no
	goto bm
bn:
	fi = np
	goto bo
bp:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(d == 20) != 0 {
		goto ek
	}
	cL = aJ
el:
	nt = m.G1
	if nt == 0 {
		goto em
	}
en:
	cM = cL
	goto bq
ek:
	m.StepsLeft = b - 1
	nr = Fn10027(m, 25200126, 7)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		e = aJ
		f = aI
		g = H
		h = O
		i = P
		j = c
		k = Q
		l = R
		n = S
		o = 20
		goto a
	}
	cL = nr
	goto el
em:
	*(*int32)(unsafe.Add(a, _consts[6])) = cL
	goto en
br:
	m.StepsLeft = b - 1
	nv = Fn10035(m, cM)
	a = m.M
	b = m.StepsLeft
	nw = *(*int32)(unsafe.Add(a, _consts[7]))
	X = nv
	bp = nw
	goto bs
bt:
	cN = 0
	ny = m.G1
	if ny == 2 {
		goto eo
	}
	cO = bp
	br = aM
	fj = cN
	fk = cN
ep:
	nH = m.G1
	if nH == 2 {
		goto eq
	}
	fl = cN
er:
	nO = m.G1
	if nO == 0 {
		goto es
	}
	cQ = fj
	bs = fk
et:
	nQ = m.G1
	fm = 0
	if base.B2i32(nQ == fm)|base.B2i32(fl == fm) != 0 {
		goto eu
	}
	fn = br
ev:
	nT = m.G1
	if nT == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n4 = m.G1
	if n4 == 1 {
		e = X
		f = bp
		g = H
		h = O
		i = P
		j = c
		k = Q
		l = R
		n = S
		o = 21
		goto a
	}
	aK = fp
	goto bu
eo:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 16
	nC = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = *(*int32)(unsafe.Add(a, uint32(bq)))
	nE = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	cO = nD
	br = nE
	fj = nG
	fk = nF
	goto ep
ex:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = 0
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 4
	n0 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cO
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cQ
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 16
	fp = 0
	goto y
eq:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	fl = nN
	goto er
es:
	nP = m.G0
	cP = nP - 16
	m.G0 = cP
	cQ = cP + 12
	bs = cP
	goto et
eu:
	m.StepsLeft = b - 1
	nR = Fn6050(m, cO, br, cQ)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		goto ex
	}
	fn = nR
	goto ev
ew:
	nU = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	m.G0 = bs + 16
	if fn != 0 {
		goto ey
	}
	fo = 2
ez:
	fp = fo
	goto y
ey:
	fo = nU
	goto ez
bv:
	fq = H
	goto bw
bx:
	fr = n5
	goto by
bz:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(d == 22) != 0 {
		goto eA
	}
	cS = aK
eB:
	oD = m.G1
	if oD == 0 {
		bz = cS
		goto bF
	}
	bv = cS
	goto bA
eA:
	fs = 0
	n8 = m.G1
	if n8 == 2 {
		goto eC
	}
	ft = fs
eD:
	of = m.G1
	if of == 2 {
		goto eE
	}
	fu = fs
eF:
	om = m.G1
	if om == 0 {
		goto eG
	}
	bu = ft
eH:
	oo = m.G1
	fv = 0
	if base.B2i32(oo == fv)|base.B2i32(fu == fv) != 0 {
		goto eI
	}
	cR = bu
eJ:
	or = m.G1
	if or == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oC = m.G1
	if oC == 1 {
		e = X
		f = aK
		g = H
		h = O
		i = P
		j = c
		k = Q
		l = R
		n = S
		o = 22
		goto a
	}
	cS = fx
	goto eB
eC:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	ft = oe
	goto eD
eL:
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = 0
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	fw = 4
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + fw
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = bu
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + fw
	fx = 0
	goto z
eE:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	fu = ol
	goto eF
eG:
	on = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = on
	goto eH
eI:
	m.StepsLeft = b - 1
	op = Fn5665(m, bu, 8, 40)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		goto eL
	}
	cR = op
	goto eJ
eK:
	*(*int64)(unsafe.Add(a, uint32(cR+12))) = 2
	fx = cR
	goto z
bB:
	cT = 0
	oF = m.G1
	if oF == 2 {
		goto eM
	}
	ar = bv
	fz = cT
eN:
	oM = m.G1
	if oM == 2 {
		goto eO
	}
	cU = cT
eP:
	oT = m.G1
	if oT == 0 {
		goto eQ
	}
	bw = fz
	fB = cT
eR:
	oU = m.G1
	if oU == 0 {
		goto eS
	}
	bx = bw
eT:
	oV = m.G1
	fC = 0
	if base.B2i32(oV == fC)|base.B2i32(cU == fC) != 0 {
		goto eU
	}
	cV = ar
eV:
	oY = m.G1
	if oY == 0 {
		goto eW
	}
	aL = cV
	fD = bx
eX:
	oZ = m.G1
	if oZ == 0 {
		goto eY
	}
	cW = fD
eZ:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(cU == 1) != 0 {
		goto e0
	}
	fF = aL
e1:
	o4 = m.G1
	if o4 == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	pe = m.G1
	if pe == 1 {
		e = X
		f = bv
		g = H
		h = O
		i = P
		j = c
		k = Q
		l = R
		n = S
		o = 23
		goto a
	}
	by = cX
	goto bC
eM:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 8
	oJ = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(fy)))
	oL = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	ar = oK
	fz = oL
	goto eN
A:
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = fI
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 4
	pa = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fG
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = fH
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 8
	cX = 0
	goto h
eO:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 4
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	cU = oS
	goto eP
eQ:
	fA = *(*int32)(unsafe.Add(a, uint32(ar)))
	bw = fA
	fB = fA & 32768
	goto eR
eS:
	if fB != 0 {
		aL = ar
		fD = bw
		goto eX
	}
	bx = int32(uint32(bw)>>16) & 15
	goto eT
eU:
	m.StepsLeft = b - 1
	oW = Fn6033(m, ar, bx)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		fG = ar
		fH = bx
		fI = 0
		goto A
	}
	cV = oW
	goto eV
eW:
	cX = cV
	goto h
eY:
	o0 = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	cW = o0
	goto eZ
e0:
	m.StepsLeft = b - 1
	o2 = Fn6033(m, aL, cW)
	a = m.M
	b = m.StepsLeft
	fE = 1
	o3 = m.G1
	if o3 == fE {
		fG = aL
		fH = cW
		fI = fE
		goto A
	}
	fF = o2
	goto e1
e2:
	cX = fF
	goto h
bD:
	m.StepsLeft = b - 1
	pg = Fn6020(m, by, 261, 262, 0)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		e = X
		f = by
		g = H
		h = O
		i = P
		j = c
		k = Q
		l = R
		n = S
		o = 24
		goto a
	}
	goto bE
bG:
	m.StepsLeft = b - 1
	pj = Fn6067(m, c, X, bz)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		e = X
		f = bz
		g = H
		h = O
		i = P
		j = c
		k = Q
		l = R
		n = S
		o = 25
		goto a
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	pm = Fn6067(m, bB, aM, bA)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == 1 {
		e = cY
		f = cZ
		g = c0
		h = c1
		i = c2
		j = bA
		k = c3
		l = c4
		n = c5
		o = 26
		goto a
	}
	goto bJ
bK:
	m.G0 = D + 16
	m.StepsLeft = b
	return 0
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	eh = Fn12712(m, K, cs, x, ag)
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
	en = Fn9599(m, ai, aj, x)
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
	es = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(cD)+58)) = uint8(es)
	cE = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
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
	eB = Fn12712(m, Q, cJ, t, ao)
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
	eI = Fn9599(m, aq, ar, t)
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
	f8 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, _consts[14]))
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
	Fn1082(m, b, d, a0)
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
	eY = Fn12712(m, s, c8, y, av)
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
	e3 = Fn9599(m, ax, s, y)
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
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(e8)
	gb = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, _consts[17]))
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bM&15)+uint32(_consts[8]))))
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
	Fn1082(m, b, ay, az)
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
	fk = Fn12712(m, Z, do, v, aA)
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
	fq = Fn9599(m, aC, aD, v)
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
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bW&15)+uint32(_consts[8]))))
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
	Fn1082(m, b, bg, bh)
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
	fG = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = fG
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn5099(m, bi, 25219207, 0)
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
	fL = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = fL
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn5099(m, bj, 25219207, 0)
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
	fQ = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = fQ
	goto a9
ba:
	m.StepsLeft = c - 1
	Fn5099(m, bk, 25219207, 0)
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
	fV = *(*int32)(unsafe.Add(a, _consts[9]))
	ci = fV
	goto bf
bg:
	m.StepsLeft = c - 1
	Fn5099(m, ci, 25219207, 0)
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
func Fn1813(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1802(m, l0)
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
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = bq + H
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = br + (dI ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bq+dH))) = uint8(aa)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = bs + H
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	dK = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bs+dJ))) = uint8(dK)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = bt + H
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	bu = G - 3
	*(*uint8)(unsafe.Add(a, uint32(bt+dL))) = uint8(bu)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bu&255)+uint32(_consts[20]))))
	bv = l0 + 1176 + dM<<2
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	dO = dN + H
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(dO)
	ab = (aa - H) & 65535
	if uint32(ab) < 256 {
		goto q
	}
	bw = int32(uint32(ab)>>7) + 27715024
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
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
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
	Fn1831(m, l0, bG, af-ag, 0)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d6
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if bH == 16 {
		goto x
	}
	if bH < 8 {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bM + 1
	eb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(bM+eb))) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = uint16(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	bN = ee - 8
z:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = bN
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = as
	if l1 == 4 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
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
	Fn1831(m, l0, aH, J-W, 0)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cG
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if aI == 16 {
		goto ab
	}
	if aI < 8 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + 1
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(aN+cL))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	aO = cO - 8
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = aO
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
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = an + C
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(an+cg))) = uint8(U)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = ao + C
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(ao+ch))) = uint8(U)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = ap + C
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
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
	Fn1831(m, l0, au, J-V, 1)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cm
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if av == 16 {
		goto ak
	}
	if av < 8 {
		goto al
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(aA+cr))) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	aB = cu - 8
am:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = aB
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
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+cn))) = uint8(co)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay + ax
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+cp))) = uint8(cq)
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint16(az)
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
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+cH))) = uint8(cI)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + aK
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cJ))) = uint8(cK)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = uint16(aM)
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
	bw = ab + 27714768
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
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(bI+d7))) = uint8(d8)
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bK + bJ
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(bK+d9))) = uint8(ea)
	bL = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = uint16(bL)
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
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = bS + I
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(bS+er))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = bU + I
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(bU+es))) = uint8(bT)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = bV + I
	et = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(bV+et))) = uint8(bR)
	bW = aj + bR<<2
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	ev = eu + I
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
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
	Fn1831(m, l0, bY, ez-ah, 0)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = eA
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if bZ == 16 {
		goto aw
	}
	if bZ < 8 {
		goto ax
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b4 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(b4+eF))) = uint8(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = uint16(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	b5 = eI - 8
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = b5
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
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(b0+eB))) = uint8(eC)
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b2 + b1
	eD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(b2+eD))) = uint8(eE)
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = uint16(b3)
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
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ax, q, b, ay, r, az, A, cb, n, aA, cc, cd, ce, aB, cf, cg int32
	var aC, ch, aD, ci, cj, ck, aE, cl, cm, R, aF, S, aG, cn, T, aH int32
	var co, cp, aI, aJ, aK, cq, h, i, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, U, V, aL, aM, aN, W, g, e, j, X int32
	var Y, Z, cF, aO, B, aP, u, aa, aQ, k, aR, f, C, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, D, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, cG, E, F, bx, ab, by, bz, cH, bA int32
	var G, bB, bC, cI, cJ, ac, ad, bD, ae, bE, bF, cK, v, bG, bH, bI int32
	var bJ, bK, s, H, I, J, K, bL, bM, cL, af, bN, bO, bP, w, bQ int32
	var L, ag, bR, ah, x, o, N, bS, O, bT, cM, cN, ai, aj, ak, al int32
	var am, y, bU, bV, bW, t, an, bX, cO, bY, p, P, bZ, cP, cQ, l int32
	var ao, z, b0, b1, ap, b2, aq, cR, b3, b4, b5, ar, b6, as, b7, at int32
	var b8, au, av, b9, cS, aw, cT, cU, cV, ca, d int32
	var Q int64
	ax = 0
	q = m.G0
	b = q + -64
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	if l2 != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = cq
i:
	i = 0
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	if cr != 0 {
		goto j
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	if cs != 0 {
		goto k
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if ct != 0 {
		goto l
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	if cu != 0 {
		goto m
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if cv != 0 {
		goto n
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	if cw != 0 {
		goto o
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if cx != 0 {
		goto p
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if cy != 0 {
		goto q
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if cz != 0 {
		goto r
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	if cA != 0 {
		goto s
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if cB != 0 {
		goto t
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	if cC != 0 {
		goto u
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if cD != 0 {
		goto v
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if cE != 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = V + aL
	aM = 320
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aM)
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(aN)
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = W + aL
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aM)
	ca = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ca
	d = 0
a:
	m.StepsLeft = c
	return d
e:
	f = -1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if 2 < uint32(C) {
		d = f
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aT = (4-C<<1)&65534 - aS
	if aT < 0 {
		d = f
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	aV = aT<<1 - aU
	if aV < 0 {
		d = f
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	aX = aV<<1 - aW
	if aX < 0 {
		d = f
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	aZ = aX<<1 - aY
	if aZ < 0 {
		d = f
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	a1 = aZ<<1 - a0
	if a1 < 0 {
		d = f
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	a3 = a1<<1 - a2
	if a3 < 0 {
		d = f
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	a5 = a3<<1 - a4
	if a5 < 0 {
		d = f
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	a7 = a5<<1 - a6
	if a7 < 0 {
		d = f
		goto a
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	a9 = a7<<1 - a8
	if a9 < 0 {
		d = f
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	bb = a9<<1 - ba
	if bb < 0 {
		d = f
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	bd = bb<<1 - bc
	if bd < 0 {
		d = f
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	bf = bd<<1 - be
	if bf < 0 {
		d = f
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	bh = bf<<1 - bg
	if bh < 0 {
		d = f
		goto a
	}
	bi = bh << 1
	if uint32(bi) < uint32(aa) {
		d = f
		goto a
	}
	bj = 0
	if base.B2i32(l0 == bj)|aR != 0 {
		goto y
	}
	bk = bj
z:
	if bk != 0 {
		d = f
		goto a
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	bl = C + aS
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bl)
	bm = bl + aU
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bm)
	bn = bm + aW
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bn)
	bo = bn + aY
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bo)
	bp = bo + a0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bp)
	bq = bp + a2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bq)
	br = bq + a4
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(br)
	bs = br + a6
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bs)
	bt = bs + a8
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(bt)
	bu = bt + ba
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bu)
	bv = bu + bc
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bv)
	bw = bv + be
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bw)
	cG = bw + bg
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(cG)
	if l2 == D {
		goto c
	}
	if l2 != 1 {
		goto A
	}
	ad = D
B:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ad<<1))))
	if bD == 0 {
		goto c
	}
	ae = 1
	bE = b + bD<<(uint(ae)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	cK = bF + ae
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(cK)
	*(*uint16)(unsafe.Add(a, uint32(l5+bF<<(uint(ae)%32)))) = uint16(ad)
c:
	v = 0
	switch l0 {
	case 0:
		s = 20
		H = v
		I = l5
		J = l5
		K = v
		goto d
	case 1:
		goto C
	default:
	}
	bG = 2
	bH = base.B2i32(l0 == bG)
	bI = 0
	bJ = 27714704
	bK = 27714640
	if l0 != bG {
		goto D
	}
	if 9 < uint32(k) {
		d = 1
		goto a
	}
	s = bI
	H = v
	I = bK
	J = bJ
	K = bH
d:
	bL = 1
	bM = bL << (uint(k) % 32)
	cL = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = 0
	bN = af
	bO = aQ
	bP = k
	w = af
	bQ = af
	L = cL
	ag = bM
	bR = -1
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ah = int32(1) << (uint(bP) % 32)
	x = bN
	o = bO
	N = bQ
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5+N<<(uint(bS)%32)))))
	if uint32(O+bS) < uint32(s) {
		ai = O
		aj = 0
		goto g
	}
	if uint32(O) < uint32(s) {
		goto F
	}
	bT = (O - s) << 1
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(I+bT))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bT+J))))
	ai = cM
	aj = cN
g:
	ak = 2
	al = o - w
	am = int32(-1) << (uint(al) % 32)
	y = L + (int32(uint32(x)>>(uint(w)%32))<<(uint(ak)%32) + int32(int64(ah)+int64(am))<<(uint(ak)%32))
	bU = ah
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aj)
	*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(ai)
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(al)
	bV = int32(int64(am) + int64(bU))
	if bV != 0 {
		y = y + am<<(uint(ak)%32)
		bU = bV
		goto G
	}
	bW = 1
	t = bW << (uint(o-bW) % 32)
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t&x != 0 {
		t = int32(uint32(t) >> 1)
		goto H
	}
	an = 1
	bX = q + -32 + o<<(uint(an)%32)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = cO - an
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	if t != 0 {
		goto I
	}
	p = 0
J:
	P = N + 1
	if bY&65535 == 0 {
		goto K
	}
	l = o
L:
	if uint32(l) <= uint32(k) {
		x = p
		o = l
		N = P
		goto f
	}
	ao = p & (bM - bL)
	if ao == bR {
		x = p
		o = l
		N = P
		goto f
	}
	if w != 0 {
		goto M
	}
	z = k
N:
	b0 = l - z
	b1 = int32(1) << (uint(b0) % 32)
	if uint32(l) < uint32(u) {
		goto O
	}
	b6 = b1
	as = b0
P:
	b7 = 1
	at = b6 + ag
	if H&base.B2i32(852 < uint32(at)) != 0 {
		d = b7
		goto a
	}
	if K&base.B2i32(592 < uint32(at)) != 0 {
		d = b7
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	au = 2
	av = b8 + ao<<(uint(au)%32)
	*(*uint8)(unsafe.Add(a, uint32(av)+1)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(as)
	b9 = L + ah<<(uint(au)%32)
	cS = int32(uint32(b9-b8) >> (uint(au) % 32))
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(cS)
	bN = p
	bO = l
	bP = as
	w = z
	bQ = P
	L = b9
	ag = at
	bR = ao
	goto E
b:
	if uint32(g) < uint32(e) {
		goto Q
	}
	X = e
R:
	Y = q + -32 | 2
	Z = 1
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if cF != 0 {
		B = Z
		goto T
	}
	aO = Z + 1
	if e != aO {
		Y = Y + 2
		Z = aO
		goto S
	}
	B = e
T:
	if uint32(B) < uint32(X) {
		goto U
	}
	aP = B
V:
	u = e
	aa = j
	aQ = B
	k = aP
	aR = 1
	goto e
h:
	ay = l2 & 3
	if 4 <= uint32(l2) {
		goto W
	}
	aF = ax
X:
	S = l1 + aF<<1
	aG = ay
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = 1
	aH = q + -32 + cn<<(uint(T)%32)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cp = co + T
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(cp)
	aI = aG - T
	if aI != 0 {
		S = S + 2
		aG = aI
		goto Y
	}
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	if aK == 0 {
		h = aJ
		goto i
	}
	g = aJ
	e = 15
	j = aK
	goto b
W:
	r = l1
	az = ax
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = q + -32
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	n = 1
	aA = A + cb<<(uint(n)%32)
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	cd = cc + n
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	aB = A + ce<<(uint(n)%32)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cg = cf + n
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cg)
	aC = 4
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(r+aC))))
	aD = A + ch<<(uint(n)%32)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	cj = ci + n
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(r+6))))
	aE = A + ck<<(uint(n)%32)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cm = cl + n
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cm)
	R = az + aC
	if l2&-4 != R {
		r = r + 8
		az = R
		goto aa
	}
	if ay == 0 {
		goto Z
	}
	aF = R
	goto X
j:
	g = h
	e = 14
	j = i
	goto b
k:
	g = h
	e = 13
	j = i
	goto b
l:
	g = h
	e = 12
	j = i
	goto b
m:
	g = h
	e = 11
	j = i
	goto b
n:
	g = h
	e = 10
	j = i
	goto b
o:
	g = h
	e = 9
	j = i
	goto b
p:
	g = h
	e = 8
	j = i
	goto b
q:
	g = h
	e = 7
	j = i
	goto b
r:
	g = h
	e = 6
	j = i
	goto b
s:
	g = h
	e = 5
	j = i
	goto b
t:
	g = h
	e = 4
	j = i
	goto b
u:
	g = h
	e = 3
	j = i
	goto b
v:
	g = h
	e = 2
	j = i
	goto b
w:
	U = 1
	u = U
	aa = i
	aQ = U
	k = U
	aR = 0
	goto e
Q:
	X = g
	goto R
U:
	aP = X
	goto V
y:
	bk = base.B2i32(bi != aa)
	goto z
A:
	E = l1
	F = D
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bx != 0 {
		goto ac
	}
ad:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	if bA != 0 {
		goto ae
	}
af:
	ac = F + 2
	if l2&-2 != ac {
		E = E + 4
		F = ac
		goto ab
	}
	if l2&1 == 0 {
		goto c
	}
	ad = ac
	goto B
ac:
	ab = 1
	by = b + bx<<(uint(ab)%32)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	cH = bz + ab
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(cH)
	*(*uint16)(unsafe.Add(a, uint32(l5+bz<<(uint(ab)%32)))) = uint16(F)
	goto ad
ae:
	G = 1
	bB = b + bA<<(uint(G)%32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	cI = bC + G
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(cI)
	cJ = F + G
	*(*uint16)(unsafe.Add(a, uint32(l5+bC<<(uint(G)%32)))) = uint16(cJ)
	goto af
C:
	if 9 < uint32(k) {
		d = 1
		goto a
	}
	s = 257
	H = 1
	I = 27714512
	J = 27714576
	K = v
	goto d
D:
	s = bI
	H = v
	I = bK
	J = bJ
	K = bH
	goto d
ag:
	if p != 0 {
		goto ah
	}
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cV + ag<<2
	ca = k
	goto x
F:
	ai = 0
	aj = 96
	goto g
I:
	p = (t-an)&x + t
	goto J
K:
	if u == o {
		goto ag
	}
	bZ = 1
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l5+P<<(uint(bZ)%32)))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cP<<(uint(bZ)%32)))))
	l = cQ
	goto L
M:
	z = w
	goto N
O:
	ap = l
	b2 = b1
	aq = q + -32 + l<<1
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	b3 = b2 - cR
	if 0 < b3 {
		goto ak
	}
	ar = ap - z
al:
	b6 = int32(1) << (uint(ar) % 32)
	as = ar
	goto P
ak:
	b4 = 1
	b5 = ap + b4
	if uint32(b5) < uint32(u) {
		ap = b5
		b2 = b3 << (uint(b4) % 32)
		aq = aq + 2
		goto aj
	}
	ar = u - z
	goto al
ah:
	aw = L + p<<2
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(aw)+2)) = uint16(cT)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(al)
	cU = 64
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(cU)
	goto ai
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, aX, aY, aZ, a0, a1, y, a2, a3, a4, a5, f, T, c, l, a6 int32
	var a7, a8, a9, ba, bb, bc, e, bd, o, be, bf, am, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, q, bp, an, bq, ao, br, bs, bt, bu, z, bv int32
	var bw, A, bx, by, bz, U, bA, bB, ap, bC, bD, aq, ar, as, at, V int32
	var bE, bF, B, bG, bH, bI, W, au, bJ, bK, bL, av, p, bM, bN, bO int32
	var bP, bQ, bR, C, r, bS, aw, bT, bU, bV, bW, bX, D, bY, bZ, E int32
	var b0, b1, b2, X, b3, b4, ax, b5, b6, ay, az, aA, aB, Y, b7, b8 int32
	var F, b9, ca, cb, n, aC, cc, cd, ce, cf, cg, ch, ci, cj, s, ck int32
	var aD, cl, cm, cn, co, cp, G, cq, cr, H, cs, ct, cu, Z, cv, cw int32
	var aE, cx, cy, aF, aG, aH, aI, aa, cz, cA, I, cB, cC, cD, t, aJ int32
	var cE, cF, w, cG, aK, cH, cI, cJ, cK, cL, cM, ab, ac, cN, aL, ad int32
	var cO, cP, cQ, x, aM, cR, cS, cT, ae, af, cU, cV, cW, d, aN, cX int32
	var aO, k, J, cY, u, cZ, c0, c1, c2, c3, c4, aP, aQ, K, c5, c6 int32
	var c7, ag, c8, c9, L, da, db, N, dc, dd, de, ah, df, dg, dh, di int32
	var dj, aR, aS, aT, dk, dl, O, dm, dn, ai, do, v, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, P, dz, dA, Q, dB, dC, R, dD, dE, dF int32
	var aj, dG, dH, dI, dJ, dK, aU, aV, aW, dL, dM, ak, dN, dO, g, h int32
	var i, j, dP, dQ, dR, dS, dT, dU, S, dV, dW, dX int32
	_, _, _, _, _, _, _, _, _, _ = bB, bC, b4, b5, cw, cx, dg, di, dH, dJ
	al = 0
	aX = m.G1
	if aX == 2 {
		goto f
	}
	f = l0
	T = l1
	c = l2
	l = al
g:
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	e = al
i:
	bd = m.G1
	if bd != 0 {
		goto j
	}
	o = T + 16
k:
	be = m.G1
	if be == 0 {
		goto l
	}
m:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(e == am) != 0 {
		goto n
	}
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	q = o
s:
	bp = m.G1
	if q != 0 {
		goto t
	}
	an = 1
u:
	if an != 0 {
		goto v
	}
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	z = f
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	A = z
A:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	U = A
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	ar = U
	as = q
E:
	at = ar
	V = as
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	B = at
H:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	bI = m.G1
	if bI == 0 {
		goto K
	}
	W = B
	au = V
L:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	C = W
	r = au
N:
	bS = m.G1
	if r != 0 {
		goto O
	}
	aw = 1
P:
	if aw != 0 {
		goto Q
	}
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	D = C
T:
	bY = m.G1
	if bY == 0 {
		goto U
	}
	E = D
V:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	X = E
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	az = X
	aA = r
Z:
	aB = az
	Y = aA
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	F = aB
ac:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
ae:
	cb = m.G1
	if cb == 0 {
		goto af
	}
	n = F
	aC = Y
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	s = aC
ai:
	ck = m.G1
	if s != 0 {
		goto aj
	}
	aD = 1
ak:
	if aD != 0 {
		goto al
	}
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	G = n
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	H = G
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	Z = H
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	aG = Z
	aH = s
au:
	aI = aG
	aa = aH
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	I = aI
ax:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 9) != 0 {
		goto ay
	}
az:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	t = I
	aJ = aa
aB:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
	w = aJ
aD:
	cG = m.G1
	if w != 0 {
		goto aE
	}
	aK = 1
aF:
	if aK != 0 {
		goto aG
	}
aH:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
aJ:
	cM = m.G1
	if cM == 0 {
		goto aK
	}
	ab = t
	ac = w
aL:
	cN = m.G1
	if cN == 0 {
		goto aM
	}
	ad = ab
aN:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 12) != 0 {
		goto aO
	}
aP:
	cQ = m.G1
	if cQ == 0 {
		goto aQ
	}
	x = ad
	aM = ac
aR:
	cR = m.G1
	if cR == 0 {
		goto aS
	}
	af = aM
aT:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 13) != 0 {
		goto aU
	}
aV:
	cW = m.G1
	if cW == 0 {
		goto aW
	}
	d = x
	aN = af
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	k = aN
	J = l
aZ:
	cY = m.G1
	if cY == 0 {
		goto a0
	}
	u = J
a1:
	cZ = m.G1
	if cZ == 0 {
		goto a2
	}
	K = u
a3:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 14) != 0 {
		goto a4
	}
a5:
	c7 = m.G1
	if c7 == 0 {
		v = K
		goto c
	}
	ag = K
d:
	c8 = m.G1
	if c8 == 0 {
		goto a6
	}
	L = ag
a7:
	da = m.G1
	if da == 0 {
		goto a8
	}
	N = L
a9:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 15) != 0 {
		goto ba
	}
	ah = N
bb:
	df = m.G1
	if df == 0 {
		goto bc
	}
	aS = ah
bd:
	aT = aS
be:
	dk = m.G1
	if dk == 0 {
		goto bf
	}
	O = aT
bg:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 16) != 0 {
		goto bh
	}
bi:
	ai = O
bj:
	do = m.G1
	if do|d == 0 {
		P = ai
		goto e
	}
	v = ai
c:
	dp = m.G1
	if dp == 0 {
		goto bk
	}
bl:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 17) != 0 {
		goto bm
	}
bn:
	dy = m.G1
	if dy == 0 {
		goto bo
	}
	P = v
e:
	dz = m.G1
	if dz == 0 {
		goto bp
	}
	Q = d
bq:
	dB = m.G1
	if dB == 0 {
		goto br
	}
	R = Q
bs:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 18) != 0 {
		goto bt
	}
	aj = R
bu:
	dG = m.G1
	if dG == 0 {
		goto bv
	}
	aV = aj
bw:
	aW = aV
bx:
	dL = m.G1
	if dL == 0 {
		goto by
	}
	ak = aW
bz:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 19) != 0 {
		goto bA
	}
b:
	m.StepsLeft = b
	return
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = a2
	T = a5
	c = a3
	l = a4
	goto g
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = j
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	m.StepsLeft = b
	return
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = bc
	goto i
j:
	o = T
	goto k
l:
	switch o {
	case 0:
		d = f
		aN = o
		goto aX
	case 1:
		x = f
		aM = o
		goto aR
	case 2:
	case 3, 9:
		goto q
	case 4:
		ab = f
		ac = o
		goto aL
	case 5:
		t = f
		aJ = o
		goto aB
	default:
		goto b
	case 7:
		W = f
		au = o
		goto L
	case 8:
		n = f
		aC = o
		goto ag
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2753(m, f, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = f
		h = o
		i = l
		j = 0
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return
r:
	if c == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(bj) <= uint32(c) {
		goto bB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(bk) <= uint32(c) {
		goto bC
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(bm)) {
		bn = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bn
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		m.StepsLeft = b
		return
	}
bB:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+552))
	q = base.B2i32(bo == 0)
	goto s
bC:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	m.StepsLeft = b
	return
t:
	an = bp
	goto u
v:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto bD
	}
bE:
	bs = m.G1
	if bs == 0 {
		goto bF
	}
	goto w
bD:
	m.StepsLeft = b - 1
	Fn2290(m, f, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	br = m.G1
	if br == ao {
		g = f
		h = q
		i = l
		j = ao
		goto a
	}
	goto bE
bF:
	m.StepsLeft = b
	return
x:
	bu = *(*int32)(unsafe.Add(a, _consts[26]))
	z = base.B2i32(bu == 0)
	goto y
z:
	if z != 0 {
		at = z
		V = q
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, _consts[28]))
	A = bw
	goto A
B:
	m.StepsLeft = b - 1
	by = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = A
		h = q
		i = l
		j = 2
		goto a
	}
	U = by
	goto C
D:
	bB = 28492568
	ap = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ap - U
	bC = 28492604
	bD = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = bD - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aq
	ar = aq
	as = ap
	goto E
G:
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	B = bF
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		g = B
		h = V
		i = l
		j = 3
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return
M:
	if c == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)+552))
	if bK != 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+380))
	if uint32(bM) <= uint32(c) {
		goto bG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)+372))
	if uint32(bN) <= uint32(c) {
		goto bH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)+376))
	if !(uint32(c) < uint32(bP)) {
		bQ = *(*int32)(unsafe.Add(a, uint32(p)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bQ
		*(*int32)(unsafe.Add(a, uint32(p)+360)) = c
		m.StepsLeft = b
		return
	}
bG:
	bR = *(*int32)(unsafe.Add(a, uint32(p)+552))
	C = p
	r = base.B2i32(bR == 0)
	goto N
bH:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	*(*int32)(unsafe.Add(a, uint32(p)+368)) = c
	m.StepsLeft = b
	return
O:
	aw = bS
	goto P
Q:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 4) != 0 {
		goto bI
	}
bJ:
	bV = m.G1
	if bV == 0 {
		goto bK
	}
	goto R
bI:
	m.StepsLeft = b - 1
	Fn2290(m, C, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = C
		h = r
		i = l
		j = 4
		goto a
	}
	goto bJ
bK:
	m.StepsLeft = b
	return
S:
	bX = *(*int32)(unsafe.Add(a, _consts[26]))
	D = base.B2i32(bX == 0)
	goto T
U:
	if D != 0 {
		aB = D
		Y = r
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	E = bZ
	goto V
W:
	m.StepsLeft = b - 1
	b1 = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = E
		h = r
		i = l
		j = 5
		goto a
	}
	X = b1
	goto X
Y:
	b4 = 28492568
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ax - X
	b5 = 28492604
	b6 = *(*int32)(unsafe.Add(a, _consts[30]))
	ay = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = ay
	az = ay
	aA = ax
	goto Z
ab:
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
	F = b8
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = F
		h = Y
		i = l
		j = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b
	return
ah:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cd&16 == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)+380))
	if uint32(ce) <= uint32(c) {
		goto bL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+372))
	if uint32(cf) <= uint32(c) {
		goto bM
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+376))
	if !(uint32(c) < uint32(ch)) {
		ci = *(*int32)(unsafe.Add(a, uint32(n)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = ci
		*(*int32)(unsafe.Add(a, uint32(n)+360)) = c
		m.StepsLeft = b
		return
	}
bL:
	cj = *(*int32)(unsafe.Add(a, uint32(n)+552))
	s = base.B2i32(cj == 0)
	goto ai
bM:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	*(*int32)(unsafe.Add(a, uint32(n)+368)) = c
	m.StepsLeft = b
	return
aj:
	aD = ck
	goto ak
al:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 7) != 0 {
		goto bN
	}
bO:
	cn = m.G1
	if cn == 0 {
		goto bP
	}
	goto am
bN:
	m.StepsLeft = b - 1
	Fn2290(m, n, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = n
		h = s
		i = l
		j = 7
		goto a
	}
	goto bO
bP:
	m.StepsLeft = b
	return
an:
	cp = *(*int32)(unsafe.Add(a, _consts[26]))
	G = base.B2i32(cp == 0)
	goto ao
ap:
	if G != 0 {
		aI = G
		aa = s
		goto av
	}
	cr = *(*int32)(unsafe.Add(a, _consts[28]))
	H = cr
	goto aq
ar:
	m.StepsLeft = b - 1
	ct = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = H
		h = s
		i = l
		j = 8
		goto a
	}
	Z = ct
	goto as
at:
	cw = 28492568
	aE = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = aE - Z
	cx = 28492604
	cy = *(*int32)(unsafe.Add(a, _consts[30]))
	aF = cy - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aF
	aG = aF
	aH = aE
	goto au
aw:
	cA = *(*int32)(unsafe.Add(a, _consts[27]))
	I = cA
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = I
		h = aa
		i = l
		j = 9
		goto a
	}
	goto az
aA:
	m.StepsLeft = b
	return
aC:
	cF = *(*int32)(unsafe.Add(a, uint32(t)+552))
	w = cF
	goto aD
aE:
	aK = cG
	goto aF
aG:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 10) != 0 {
		goto bQ
	}
bR:
	cJ = m.G1
	if cJ == 0 {
		goto bS
	}
	goto aH
bQ:
	m.StepsLeft = b - 1
	Fn2430(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = t
		h = w
		i = l
		j = 10
		goto a
	}
	goto bR
bS:
	m.StepsLeft = b
	return
aI:
	m.StepsLeft = b - 1
	Fn2754(m, t, c)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = t
		h = w
		i = l
		j = 11
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b
	return
aM:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+552))
	if aL != 0 {
		goto b
	}
	ad = aL
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2402(m, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = ad
		h = ac
		i = l
		j = 12
		goto a
	}
	goto aP
aQ:
	m.StepsLeft = b
	return
aS:
	if c == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)+552))
	if cS != 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = cT - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	if ae != 0 {
		goto b
	}
	af = ae
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2287(m, x, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = x
		h = af
		i = l
		j = 13
		goto a
	}
	goto aV
aW:
	m.StepsLeft = b
	return
aY:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = aO
	J = base.B2i32(aO == 0)
	goto aZ
a0:
	if J != 0 {
		ai = J
		goto bj
	}
	u = base.B2i32(d == 0)
	goto a1
a2:
	if u != 0 {
		ag = u
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(c0) <= uint32(k) {
		goto bT
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(c1) <= uint32(k) {
		goto bU
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(k) < uint32(c3)) {
		c4 = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(k))) = c4
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = k
		v = u
		goto c
	}
bT:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aQ = base.B2i32(aP == 0)
	if aP == 0 {
		ag = aQ
		goto d
	}
	K = aQ
	goto a3
bU:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = k
	v = u
	goto c
a4:
	m.StepsLeft = b - 1
	Fn2290(m, d, k)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = d
		h = k
		i = K
		j = 14
		goto a
	}
	goto a5
a6:
	c9 = *(*int32)(unsafe.Add(a, _consts[26]))
	L = base.B2i32(c9 == 0)
	goto a7
a8:
	if L != 0 {
		aT = L
		goto be
	}
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	N = db
	goto a9
ba:
	m.StepsLeft = b - 1
	dd = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = d
		h = k
		i = N
		j = 15
		goto a
	}
	ah = dd
	goto bb
bc:
	dg = 28492568
	dh = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dh - ah
	di = 28492604
	dj = *(*int32)(unsafe.Add(a, _consts[30]))
	aR = dj - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aR
	aS = aR
	goto bd
bf:
	dl = *(*int32)(unsafe.Add(a, _consts[27]))
	O = dl
	goto bg
bh:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		g = d
		h = k
		i = O
		j = 16
		goto a
	}
	goto bi
bk:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(dq) <= uint32(c) {
		goto bV
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(dr) <= uint32(c) {
		goto bW
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(dt)) {
		du = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = du
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
bV:
	dv = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if dv == 0 {
		P = v
		goto e
	}
	goto bl
bW:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
bm:
	m.StepsLeft = b - 1
	Fn2290(m, d, c)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = d
		h = k
		i = v
		j = 17
		goto a
	}
	goto bn
bo:
	m.StepsLeft = b
	return
bp:
	dA = *(*int32)(unsafe.Add(a, _consts[26]))
	Q = base.B2i32(dA == 0)
	goto bq
br:
	if Q != 0 {
		aW = Q
		goto bx
	}
	dC = *(*int32)(unsafe.Add(a, _consts[28]))
	R = dC
	goto bs
bt:
	m.StepsLeft = b - 1
	dE = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		g = R
		h = k
		i = P
		j = 18
		goto a
	}
	aj = dE
	goto bu
bv:
	dH = 28492568
	dI = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dI - aj
	dJ = 28492604
	dK = *(*int32)(unsafe.Add(a, _consts[30]))
	aU = dK - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aU
	aV = aU
	goto bw
by:
	dM = *(*int32)(unsafe.Add(a, _consts[27]))
	ak = dM
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = ak
		h = k
		i = P
		j = 19
		goto a
	}
	goto b
	goto b
}
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cx = *(*int32)(unsafe.Add(a, _consts[33]))
	w = bd
	ai = base.B2i32(cx < bd)
	goto x
y:
	if ai != 0 {
		bh = ah
		bi = ai
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	cz = base.B2i32(E == 0)
	if E == 0 {
		bh = cz
		bi = E
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, _consts[34])) = cA
	cB = 28492940
	be = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = be - 1
	aL = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[37])) = base.B2i32(be <= aL)
	cC = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(cC) < uint32(w) {
		goto a2
	}
a3:
	cD = 28492572
	cE = *(*int32)(unsafe.Add(a, _consts[39]))
	F = cE + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = F
	bf = *(*int32)(unsafe.Add(a, _consts[40]))
	bg = base.B2i32(uint32(F) <= uint32(bf))
	if uint32(F) <= uint32(bf) {
		ak = F
		al = bg
		f = E
		I = aL
		y = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = F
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
	*(*int32)(unsafe.Add(a, _consts[38])) = w
	goto a3
A:
	m.StepsLeft = b - 1
	cG = Fn2302(m, K)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[28]))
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
	cO = *(*int32)(unsafe.Add(a, _consts[38]))
	aP = base.B2i32(uint32(w) <= uint32(cO))
	if aP == 0 {
		goto a4
	}
a5:
	cP = 28492576
	cQ = *(*int32)(unsafe.Add(a, _consts[32]))
	H = aO + cQ
	*(*int32)(unsafe.Add(a, _consts[32])) = H
	bk = *(*int32)(unsafe.Add(a, _consts[41]))
	bl = base.B2i32(uint32(H) <= uint32(bk))
	if uint32(H) <= uint32(bk) {
		ak = H
		al = bl
		f = G
		I = aP
		y = K
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = H
	bm = H
	bn = bl
	bo = aP
	goto H
a4:
	*(*int32)(unsafe.Add(a, _consts[38])) = w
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
	Fn2623(m, am, 0)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	dd = *(*int32)(unsafe.Add(a, _consts[44]))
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
	dj = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(h) < uint32(dj) {
		goto bd
	}
	dk = *(*int32)(unsafe.Add(a, _consts[45]))
	if !(uint32(dk) <= uint32(h)) {
		dl = 28492936
		dm = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, uint32(h))) = dm
		*(*int32)(unsafe.Add(a, _consts[34])) = h
		dn = 28492572
		do = *(*int32)(unsafe.Add(a, _consts[39]))
		bz = 1
		*(*int32)(unsafe.Add(a, _consts[39])) = do - bz
		dp = 28492940
		dq = *(*int32)(unsafe.Add(a, _consts[35]))
		bA = dq + bz
		*(*int32)(unsafe.Add(a, _consts[35])) = bA
		dr = *(*int32)(unsafe.Add(a, _consts[36]))
		bB = base.B2i32(bA < dr)
		*(*int32)(unsafe.Add(a, _consts[37])) = bB
		aV = bB
		aW = R
		goto e
	}
bd:
	ds = *(*int32)(unsafe.Add(a, _consts[28]))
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
	dx = 28492576
	dy = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = dy - aT
	dz = *(*int32)(unsafe.Add(a, _consts[26]))
	av = base.B2i32(dz == 0)
	goto an
ao:
	if av != 0 {
		bE = av
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, _consts[28]))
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
	dG = 28492568
	dH = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dH - aU
	dI = 28492604
	dJ = *(*int32)(unsafe.Add(a, _consts[30]))
	bC = dJ - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bC
	bD = bC
	goto at
av:
	dL = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dP = *(*int32)(unsafe.Add(a, _consts[46]))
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
	dU = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(u) < uint32(dU) {
		goto bg
	}
	dV = *(*int32)(unsafe.Add(a, _consts[45]))
	if !(uint32(dV) <= uint32(u)) {
		dW = 28492936
		dX = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, uint32(u))) = dX
		*(*int32)(unsafe.Add(a, _consts[34])) = u
		dY = 28492572
		dZ = *(*int32)(unsafe.Add(a, _consts[39]))
		bI = 1
		*(*int32)(unsafe.Add(a, _consts[39])) = dZ - bI
		d0 = 28492940
		d1 = *(*int32)(unsafe.Add(a, _consts[35]))
		aY = d1 + bI
		*(*int32)(unsafe.Add(a, _consts[35])) = aY
		d2 = *(*int32)(unsafe.Add(a, _consts[36]))
		*(*int32)(unsafe.Add(a, _consts[37])) = base.B2i32(aY < d2)
		a2 = aY
		goto f
	}
bg:
	d3 = *(*int32)(unsafe.Add(a, _consts[28]))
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
	d8 = 28492576
	d9 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = d9 - X
	ea = *(*int32)(unsafe.Add(a, _consts[26]))
	aC = base.B2i32(ea == 0)
	goto aI
aJ:
	if aC != 0 {
		bL = aC
		a0 = X
		goto aP
	}
	ec = *(*int32)(unsafe.Add(a, _consts[28]))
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
	eh = 28492568
	ei = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ei - aZ
	ej = 28492604
	ek = *(*int32)(unsafe.Add(a, _consts[30]))
	bJ = ek - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bJ
	bK = bJ
	goto aO
aQ:
	em = *(*int32)(unsafe.Add(a, _consts[27]))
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
func Fn2765(m *base.Module, l0 int32, l1 int32) {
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
	Fn2766(m, aa)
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
	Fn2290(m, c, r)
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
	cP = *(*int32)(unsafe.Add(a, _consts[26]))
	af = base.B2i32(cP == 0)
	goto C
D:
	if af != 0 {
		bn = af
		aN = x
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, _consts[28]))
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
	cW = 28492568
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bj - aM
	cX = 28492604
	cY = *(*int32)(unsafe.Add(a, _consts[30]))
	bk = cY - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bk
	bl = bk
	bm = bj
	goto I
K:
	c0 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	c9 = *(*int32)(unsafe.Add(a, _consts[28]))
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
	de = 28492568
	df = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = df - aP
	dg = 28492604
	dh = *(*int32)(unsafe.Add(a, _consts[30]))
	bs = dh - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bs
	bt = bs
	goto bM
bO:
	dj = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dw = *(*int32)(unsafe.Add(a, _consts[26]))
	aq = base.B2i32(dw == 0)
	goto ag
ah:
	if aq != 0 {
		bG = aq
		aS = H
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, _consts[28]))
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
	dD = 28492568
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bC - aR
	dE = 28492604
	dF = *(*int32)(unsafe.Add(a, _consts[30]))
	bD = dF - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bD
	bE = bD
	bF = bC
	goto am
ao:
	dH = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dT = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = base.B2i32(dT == 0)
	goto aF
aG:
	if aw != 0 {
		bQ = aw
		aV = I
		goto aM
	}
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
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
	d0 = 28492568
	bM = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bM - aU
	d1 = 28492604
	d2 = *(*int32)(unsafe.Add(a, _consts[30]))
	bN = d2 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bN
	bO = bN
	bP = bM
	goto aL
aN:
	d4 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	ec = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ef = *(*int32)(unsafe.Add(a, _consts[28]))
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
	ek = 28492568
	el = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = el - aY
	em = 28492604
	en = *(*int32)(unsafe.Add(a, _consts[30]))
	b2 = en - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = b2
	b3 = b2
	goto a7
a9:
	ep = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn2290(m, c, t)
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
	eF = *(*int32)(unsafe.Add(a, _consts[26]))
	aJ = base.B2i32(eF == 0)
	goto bp
bq:
	if aJ != 0 {
		cb = aJ
		cc = T
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, _consts[28]))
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
	eM = 28492568
	eN = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = eN - a3
	eO = 28492604
	eP = *(*int32)(unsafe.Add(a, _consts[30]))
	b9 = eP - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = b9
	ca = b9
	goto bv
bx:
	eR = *(*int32)(unsafe.Add(a, _consts[27]))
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
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	jE = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = jE
	jF = *(*int64)(unsafe.Add(a, _consts[48]))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[49])))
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
	bi = 25372598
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
	Fn2307(m, bh, bi, an)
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
	ch = J + 27724836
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
	bm = 25372598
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
	Fn2307(m, bl, bm, as)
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
	bv = 25372605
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
	Fn2307(m, bu, bv, ay)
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
	bC = 25315957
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
	f7 = Fn2312(m, B, b2)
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
	cG = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(bE)+7)) = cG
	jH = *(*int64)(unsafe.Add(a, _consts[51]))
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
	bG = 25315969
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
	gQ = Fn2312(m, C, b3)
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
	jJ = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(bI)+6)) = jJ
	jK = *(*int64)(unsafe.Add(a, _consts[53]))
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
	bK = 25367803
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
	hv = Fn2312(m, D, b4)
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
	ib = Fn2318(m, Z, bc)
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
	ig = Fn2302(m, bc)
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
	Fn2314(m, s)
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
	iF = Fn2556(m, d, ab)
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
	iI = *(*int32)(unsafe.Add(a, _consts[54]))
	a0 = 0
	ac = iI
	goto aO
aP:
	do = iJ
	goto aQ
aR:
	m.StepsLeft = b - 1
	iL = Fn2296(m)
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
	iQ = *(*int32)(unsafe.Add(a, _consts[26]))
	a2 = base.B2i32(iQ == 0)
	goto aV
aW:
	if a2 != 0 {
		dp = a2
		a6 = ad
		bX = q
		goto a9
	}
	iS = *(*int32)(unsafe.Add(a, _consts[55]))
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
	iX = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(iX) <= 23 {
		goto cY
	}
cZ:
	dx = *(*int64)(unsafe.Add(a, _consts[57]))
	if dx <= 0 {
		goto f
	}
	dy = base.I64_extend_i32_s(ae)
	dz = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if dx-dy <= dz {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
f:
	iY = *(*int32)(unsafe.Add(a, _consts[59]))
	a4 = 0
	af = iY
	goto a1
cY:
	*(*int32)(unsafe.Add(a, _consts[56])) = 24
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
	dA = *(*int64)(unsafe.Add(a, _consts[60]))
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
		i3 = *(*int32)(unsafe.Add(a, _consts[28]))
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
	i8 = 28492568
	i9 = *(*int32)(unsafe.Add(a, _consts[29]))
	bV = i9 + bU
	*(*int32)(unsafe.Add(a, _consts[29])) = bV
	ja = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(ja) < uint32(bV) {
		goto c1
	}
c2:
	jb = 28492604
	jc = *(*int32)(unsafe.Add(a, _consts[30]))
	bW = jc + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bW
	jd = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(jd) < uint32(bW) {
		goto c3
	}
c4:
	b0 = d
	z = E
	b1 = E
	goto i
c1:
	*(*int32)(unsafe.Add(a, _consts[61])) = bV
	goto c2
c3:
	*(*int32)(unsafe.Add(a, _consts[62])) = bW
	goto c4
ba:
	jf = *(*int32)(unsafe.Add(a, _consts[59]))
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
	jl = Fn2373(m, d)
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
	jp = Fn2323(m, 25209015, c)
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
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bS = base.B2i32(w != 27740633)
	if bS == 0 {
		B = bS
		h = A
		g = 27740704
		goto b
	}
	bT = base.B2i32(w != 27743160)
	if bT == 0 {
		B = bT
		h = A
		g = 27740720
		goto b
	}
	bU = base.B2i32(w != 27740644)
	if bU == 0 {
		B = bU
		h = A
		g = 27740736
		goto b
	}
	bV = base.B2i32(w != 27740657)
	if bV == 0 {
		B = bV
		h = A
		g = 27740752
		goto b
	}
	bW = base.B2i32(w != 27740667)
	if bW == 0 {
		B = bW
		h = A
		g = 27740768
		goto b
	}
	bX = base.B2i32(w != 27740673)
	if bX == 0 {
		B = bX
		h = A
		g = 27740784
		goto b
	}
	dq = base.B2i32(w != 27740678)
	if w != 27740678 {
		goto c
	}
	bY = dq
	bZ = 27740800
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
	cF = Fn3147(m, ab, ac, bo)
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
	cL = Fn3147(m, ad, ae, 0)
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
	cR = Fn3121(m, ag, F, bs, bs)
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
	cX = Fn3121(m, aj, ah, bv, bv)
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[63]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[63]))))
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
	Fn2362(m, d, 25204557, S)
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
	Fn3091(m, d, c, V)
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
	Fn2362(m, d, 25233669, 0)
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
	bQ = base.B2i32(a2 != 27740622)
	if a2 != 27740622 {
		bR = bQ
		w = a2
		A = bP
		goto M
	}
	B = bQ
	h = bP
	g = 27740688
	goto b
K:
	m.StepsLeft = b - 1
	Fn2362(m, d, 25195137, 0)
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
	Fn2291(m, h, aw)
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
	Fn2291(m, h, ax)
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
	dE = Fn2318(m, h, 52)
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
func Fn3555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, eY, eZ, e0, e1, e2, d, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, k, cs, I, aw, ct, bm, ax, bn, cu, ag, ah, J int32
	var cv, fg, fh, fi, fj, fk, fl, fm, j, fn, bo, fo, fp, cw, cx, bp int32
	var a3, ay, bq, fq, cy, fr, fs, cz, br, ft, cA, cB, fu, fv, cC, cD int32
	var g, fw, cE, cF, bs, ai, al, fx, cG, fy, fz, cH, fA, cI, cJ, bt int32
	var bu, bv, fB, fC, fD, fE, fF, fG, cK, fH, fI, a4, a5, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, cL, fR, fS, cM, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, cN, f1, f2, f3, bw, cO, f4, cP, aJ, c, f5, bx, cQ, cR, by int32
	var az, aK, f6, cS, f7, f8, cT, bz, f9, cU, ga, gb, cV, cW, h, gc int32
	var gd, a6, ge, cX, gf, cY, gg, gh, gi, cZ, c0, V, am, bA, gj, c1 int32
	var gk, gl, c2, aL, c3, c4, c5, c6, bB, bC, bD, bE, gm, gn, gp, gq int32
	var gr, gs, c7, gt, gu, a7, a8, gv, gw, gx, gy, gz, gA, gB, gC, c8 int32
	var gD, gE, c9, gF, gG, gH, gI, gJ, gK, gL, gM, da, gN, gO, gP, bF int32
	var gQ, db, aM, aN, aO, f, gR, bG, dc, dd, aA, a9, ba, gS, de, df int32
	var gT, dg, dh, bH, bI, gU, di, gV, gW, dj, dk, aB, R, gX, dl, dm int32
	var W, an, bJ, gY, dn, gZ, g0, do, aP, dp, dq, dr, ds, bK, bL, bM int32
	var bN, g1, g2, g3, g4, g5, g6, dt, g7, g8, bb, bc, g9, ha, hb, hc int32
	var hd, he, hf, hg, du, hh, hi, dv, hj, hk, hl, hm, hn, ho, hp, hq int32
	var dw, hr, hs, ht, bO, hu, dx, aQ, aR, ao, i, hv, dy, hw, hx, bd int32
	var aC, hy, hz, dz, hA, hB, dA, hC, aD, hD, dB, be, hE, hF, hG, aS int32
	var hH, dC, hI, dD, hJ, hK, hL, hM, hN, dE, hO, hP, aE, bP, hQ, hR int32
	var hS, hT, hU, hV, hW, bQ, hX, hY, dF, hZ, aT, dG, dH, h0, dI, h1 int32
	var h2, h3, h4, h5, bR, h6, dJ, h7, X, bS, h8, h9, ia, ib, dK, ic int32
	var dL, bT, id, dM, ie, ig, dN, dO, aU, ih, dP, dQ, dR, dS, ii, ij int32
	var ik, il, im, in, dT, io, ip, iq, ir, is, it, dU, dV, bf, bg, bU int32
	var iu, dW, dX, ap, dY, dZ, Y, aa, d0, iv, d1, d2, iw, bh, aq, aj int32
	var ix, bV, bW, d3, iy, iz, d4, bX, d5, d6, bY, iA, aV, iB, iC, bi int32
	var iD, d7, iE, iF, bZ, iG, ar, iH, b0, b1, aW, b2, iI, iJ, iK, aX int32
	var iL, d8, iM, d9, iN, iO, iP, iQ, iR, ea, iS, iT, aF, b3, iU, iV int32
	var iW, iX, iY, iZ, i0, b4, i1, i2, eb, i3, aY, ec, ed, i4, ee, i5 int32
	var i6, i7, i8, i9, b5, ja, ef, jb, Z, b6, jc, jd, je, jf, eg, jg int32
	var eh, b7, jh, ei, ji, jj, ej, ek, aZ, jk, el, em, en, eo, jl, jm int32
	var jn, jo, jp, jq, ep, jr, js, jt, ju, b8, b9, ca, jv, jw, jx, cb int32
	var cc, cd, jy, eq, er, ce, bj, jz, es, et, cf, eu, cg, ch, ci, jA int32
	var ev, ew, cj, ex, ey, a0, ez, eA, jB, eB, eC, jC, ck, jD, eD, jE int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, jF, jG, jH int32
	var jI, jJ, jK, e, jL, jM, jN int32
	var ae, jO, jP, jQ, jR, jS, jT, jU, jV, jW, S, K, T, ab, L, N int64
	var O, P, Q, aG, eE, eF, eG, eH, ak, as, at, au, av, ac, cl, af int64
	var a1, eI, eJ, jX, a2, ad, aH, cm, cn, co, eK, eL, eM, eN, cp, aI int64
	var cq, eO, eP, bk, eQ, bl, eR, eS, eT, eU, eV, eW, cr, eX, z, A int64
	var B, C, D, E, F, G, H int64
	U = 0
	ae = 0
	eY = m.G1
	if eY == 2 {
		goto o
	}
	k = l0
	cs = l1
	I = l2
	aw = U
	ct = U
	bm = U
	ax = U
	bn = U
	cu = U
	S = ae
	ag = U
	K = ae
	T = ae
	ab = ae
	ah = U
	J = U
	cv = U
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
p:
	fg = m.G1
	if fg == 2 {
		goto q
	}
	j = U
r:
	fn = m.G1
	if fn == 0 {
		goto s
	}
	bp = cs
	a3 = ct
	ay = cu
	bq = cv
t:
	fq = m.G1
	if fq == 0 {
		goto u
	}
	br = bp
v:
	ft = m.G1
	cA = 0
	if base.B2i32(ft == cA)|base.B2i32(j == cA) != 0 {
		goto w
	}
	cC = ay
x:
	cD = br
	g = cC
y:
	fw = m.G1
	if fw == 0 {
		goto z
	}
	bs = cD
	ai = a3
	al = bm
A:
	fx = m.G1
	if fx == 0 {
		goto B
	}
	bu = bs
	bv = bn
C:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	cP = bv
E:
	aJ = bu
	c = cP
e:
	f5 = m.G1
	if f5 == 0 {
		goto F
	}
	by = aJ
	az = ai
	aK = al
G:
	f6 = m.G1
	if f6 == 0 {
		goto H
	}
	bz = by
I:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	cV = az
K:
	cW = bz
	h = cV
L:
	gc = m.G1
	if gc == 0 {
		goto M
	}
	a6 = cW
N:
	ge = m.G1
	if a6 != 0 {
		goto O
	}
	cX = 1
P:
	if cX != 0 {
		goto Q
	}
R:
	gi = m.G1
	if gi == 0 {
		goto S
	}
	V = a6
	am = aw
	bA = ax
T:
	gj = m.G1
	if gj == 0 {
		goto U
	}
	bC = am
	bD = aK
	bE = bA
V:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
	db = bD
X:
	aM = V
	aN = bC
	aO = bE
	f = db
f:
	gR = m.G1
	if gR == 0 {
		goto Y
	}
	aA = aM
	a9 = aN
	ba = aO
Z:
	gS = m.G1
	if gS == 0 {
		goto aa
	}
	bH = a9
	bI = ba
ab:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
	dj = ah
ad:
	dk = bH
	aB = bI
	R = dj
ae:
	gX = m.G1
	if gX == 0 {
		goto af
	}
	W = aA
	an = I
	bJ = dk
ag:
	gY = m.G1
	if gY == 0 {
		goto ah
	}
	bL = an
	bM = bJ
	bN = ag
ai:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
	dx = bN
ak:
	aQ = W
	aR = bL
	ao = bM
	i = dx
g:
	hv = m.G1
	if hv == 0 {
		goto al
	}
	bd = aQ
	aC = aR
am:
	hy = m.G1
	if hy == 0 {
		goto an
	}
ao:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 7) != 0 {
		goto ap
	}
	dA = k
aq:
	hC = m.G1
	if hC == 0 {
		goto ar
	}
	aD = dA
as:
	hD = m.G1
	if hD == 0 {
		goto at
	}
	be = bd
	aG = ab
au:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(j == 8) != 0 {
		goto av
	}
	aS = ao
aw:
	hH = m.G1
	if aS != 0 {
		goto ax
	}
	dC = 1
ay:
	if dC != 0 {
		goto az
	}
aA:
	it = m.G1
	if it == 0 {
		goto aB
	}
	bf = be
	bg = aC
	bU = aB
aC:
	iu = m.G1
	if iu == 0 {
		goto aD
	}
	dX = bf
	eG = S
	eH = T
	ak = L
	as = N
	at = O
	au = P
	av = Q
aE:
	ap = aD
	dY = dX
	dZ = bg
	Y = aS
	aa = bU
	ac = eG
	cl = K
	af = eH
	a1 = aG
	d0 = J
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = m.G1
	if iv == 0 {
		goto aG
	}
	bh = dY
	aq = dZ
	aj = d0
aH:
	ix = m.G1
	if ix == 0 {
		goto aI
	}
	bY = bh
aJ:
	iA = m.G1
	if iA == 0 {
		goto aK
	}
	aV = bY
	a2 = cl
	ad = a1
aL:
	iB = m.G1
	if iB == 0 {
		goto aM
	}
	bi = ap
aN:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(j == 10) != 0 {
		goto aO
	}
	bZ = bi
aP:
	iG = m.G1
	if iG == 0 {
		b8 = bZ
		b9 = aV
		ca = aq
		cm = a2
		goto aQ
	}
	ar = bZ
aR:
	iH = m.G1
	if iH == 0 {
		goto aS
	}
	aW = aV
	b2 = aq
	aH = a2
aT:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(j == 11) != 0 {
		goto aU
	}
	aX = b2
aV:
	iL = m.G1
	if aX != 0 {
		goto aW
	}
	d8 = 1
aX:
	if d8 == 0 {
		er = ar
		ce = aW
		bj = aX
		eK = aH
		eL = ad
		goto aY
	}
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(j == 12) != 0 {
		goto aZ
	}
a0:
	b8 = ar
	b9 = aW
	ca = aX
	cm = aH
aQ:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(j == 13) != 0 {
		goto a1
	}
a2:
	jx = m.G1
	if jx == 0 {
		goto b
	}
	cb = b8
	cc = b9
	cd = ca
	cn = cm
	co = ad
k:
	jy = m.G1
	if jy != 0 {
		goto a3
	}
	eq = Y
a4:
	er = cb
	ce = cc
	bj = eq
	eK = cn
	eL = co
aY:
	jz = m.G1
	if jz == 0 {
		goto a5
	}
	es = Y
	et = aa
	eM = ac
	eN = eK
a6:
	cf = er
	eu = ce
	cg = bj
	ch = es
	ci = et
	cp = eM
	aI = eN
	cq = eL
a7:
	jA = m.G1
	if jA == 0 {
		goto a8
	}
	ew = eu
	eP = af
a9:
	cj = cf
	ex = ew
	ey = cg
	a0 = ch
	ez = ci
	bk = cp
	eQ = aI
	bl = eP
	eR = cq
	eA = aj
	eS = ak
	eT = as
	eU = at
	eV = au
	eW = av
ba:
	jB = m.G1
	if jB == 0 {
		goto bb
	}
	ck = ey
	eX = eQ
bc:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(j == 14) != 0 {
		goto bd
	}
b:
	m.StepsLeft = b
	return
o:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 124
	e2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	jP = *(*int64)(unsafe.Add(a, uint32(d)+48))
	jQ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	jR = *(*int64)(unsafe.Add(a, uint32(d)+64))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+72))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+76))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+80))
	jS = *(*int64)(unsafe.Add(a, uint32(d)+84))
	jT = *(*int64)(unsafe.Add(a, uint32(d)+92))
	jU = *(*int64)(unsafe.Add(a, uint32(d)+100))
	jV = *(*int64)(unsafe.Add(a, uint32(d)+108))
	jW = *(*int64)(unsafe.Add(a, uint32(d)+116))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = e3
	cs = ff
	I = e4
	aw = e5
	ct = e6
	bm = e7
	ax = e8
	bn = e9
	cu = fa
	S = jO
	ag = fb
	K = jP
	T = jQ
	ab = jR
	ah = fc
	J = fd
	cv = fe
	L = jS
	N = jT
	O = jU
	P = jV
	Q = jW
	goto p
a:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = y
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = H
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 124
	m.StepsLeft = b
	return
q:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	j = fm
	goto r
s:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if bo == 0 {
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+16)))
	cx = 514
	bp = base.B2i32(cw&cx != cx)
	a3 = cw
	ay = bo
	bq = fp
	goto t
u:
	if bp != 0 {
		goto be
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+18)))
	fr = base.B2i32(cy != 1)
	if cy == 1 {
		fs = *(*int32)(unsafe.Add(a, uint32(ay)+8))
		cD = fr
		g = fs
		goto y
	}
be:
	cz = a3 & 1
	if cz != 0 {
		goto b
	}
	br = cz
	goto v
w:
	cB = 1
	m.StepsLeft = b - 1
	fu = Fn2311(m, ay, cB)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == cB {
		l = k
		n = br
		o = I
		p = aw
		q = a3
		r = bm
		s = ax
		t = bn
		u = ay
		z = S
		v = ag
		A = K
		B = T
		C = ab
		w = ah
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 0
		goto a
	}
	cC = fu
	goto x
z:
	if g == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+16)))
	bs = base.B2i32(cF&2 == 0)
	ai = cE
	al = cF
	goto A
B:
	if bs != 0 {
		goto bf
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	fy = base.B2i32(cG != 1)
	if cG == 1 {
		fz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		aJ = fy
		c = fz
		goto e
	}
bf:
	if al&16 != 0 {
		goto bg
	}
	cJ = 0
	bt = al & 1
	if bt != 0 {
		aJ = bt
		c = cJ
		goto e
	}
	bu = bt
	bv = cJ
	goto C
bg:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fA = base.B2i32(al&1024 == 0)
	if al&1024 == 0 {
		aJ = fA
		c = cH
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = cI
	c = cH + cI
	goto e
D:
	fC = m.G1
	if fC == 2 {
		goto bh
	}
	a4 = ai
	a5 = 1
bi:
	fJ = m.G1
	fK = m.G1
	if fK == 2 {
		goto bj
	}
	cL = 0
bk:
	if base.B2i32(fJ == 0)|base.B2i32(cL == 0) != 0 {
		goto bl
	}
	cM = a5
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cO = 1
	f4 = m.G1
	if f4 == cO {
		l = k
		n = bu
		o = I
		p = aw
		q = ai
		r = al
		s = ax
		t = bv
		u = g
		z = S
		v = ag
		A = K
		B = T
		C = ab
		w = ah
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = cO
		goto a
	}
	cP = bw
	goto E
bh:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(cK)))
	fI = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	a4 = fH
	a5 = fI
	goto bi
bo:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = a4
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = a5
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	bw = 0
	goto h
bj:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cL = fQ
	goto bk
bl:
	m.StepsLeft = b - 1
	fR = Fn2311(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bo
	}
	cM = fR
	goto bm
bn:
	if cM != 0 {
		fU = *(*int32)(unsafe.Add(a, uint32(a4)+12))
		bw = fU
		goto h
	}
	bw = 0
	goto h
F:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bx == 0 {
		goto b
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	cR = 514
	by = base.B2i32(cQ&cR != cR)
	az = bx
	aK = cQ
	goto G
H:
	if by != 0 {
		goto bp
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(az)+18)))
	f7 = base.B2i32(cS != 1)
	if cS == 1 {
		f8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
		cW = f7
		h = f8
		goto L
	}
bp:
	cT = aK & 1
	if cT != 0 {
		goto b
	}
	bz = cT
	goto I
J:
	cU = 1
	m.StepsLeft = b - 1
	ga = Fn2311(m, az, cU)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cU {
		l = k
		n = bz
		o = I
		p = aw
		q = az
		r = aK
		s = ax
		t = c
		u = g
		z = S
		v = ag
		A = K
		B = T
		C = ab
		w = ah
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 2
		goto a
	}
	cV = ga
	goto K
M:
	if h == 0 {
		goto b
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = gd
	goto N
O:
	cX = ge
	goto P
Q:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 3) != 0 {
		goto bq
	}
br:
	gh = m.G1
	if gh == 0 {
		goto bs
	}
	goto R
bq:
	cY = 1
	m.StepsLeft = b - 1
	Fn2451(m, k, g, c, cY, -1)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == cY {
		l = k
		n = a6
		o = I
		p = aw
		q = h
		r = aK
		s = ax
		t = c
		u = g
		z = S
		v = ag
		A = K
		B = T
		C = ab
		w = ah
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 3
		goto a
	}
	goto br
bs:
	m.StepsLeft = b
	return
S:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+16)))
	V = cZ
	am = c0
	bA = base.B2i32(c0&2 == 0)
	goto T
U:
	if bA != 0 {
		goto bt
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	gk = base.B2i32(c1 != 1)
	if c1 == 1 {
		gl = *(*int32)(unsafe.Add(a, uint32(V)+12))
		aM = V
		aN = am
		aO = gk
		f = gl
		goto f
	}
bt:
	c2 = 0
	aL = base.B2i32(am&16 == c2)
	if aL == c2 {
		goto bu
	}
	c6 = 0
	bB = am & 1
	if bB != 0 {
		aM = V
		aN = bB
		aO = aL
		f = c6
		goto f
	}
	bC = bB
	bD = c6
	bE = aL
	goto V
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c4 = base.B2i32(am&1024 == 0)
	if am&1024 == 0 {
		aM = V
		aN = c4
		aO = aL
		f = c3
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	aM = c5
	aN = c4
	aO = aL
	f = c3 + c5
	goto f
W:
	gn = m.G1
	if gn == 2 {
		goto bv
	}
	a7 = V
	a8 = 1
bw:
	gv = m.G1
	gw = m.G1
	if gw == 2 {
		goto bx
	}
	c8 = 0
by:
	if base.B2i32(gv == 0)|base.B2i32(c8 == 0) != 0 {
		goto bz
	}
	c9 = a8
bA:
	gF = m.G1
	if gF == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gQ = m.G1
	if gQ == 1 {
		l = k
		n = V
		o = I
		p = bC
		q = h
		r = bD
		s = bE
		t = c
		u = g
		z = S
		v = ag
		A = K
		B = T
		C = ab
		w = ah
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 4
		goto a
	}
	db = bF
	goto X
bv:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(c7)))
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	a7 = gt
	a8 = gu
	goto bw
bC:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a7
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = a8
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 8
	bF = 0
	goto i
bx:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	c8 = gC
	goto by
bz:
	m.StepsLeft = b - 1
	gD = Fn2311(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bC
	}
	c9 = gD
	goto bA
bB:
	if c9 != 0 {
		gG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
		bF = gG
		goto i
	}
	bF = 0
	goto i
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bG == 0 {
		goto b
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+16)))
	dd = 514
	aA = bG
	a9 = dc
	ba = base.B2i32(dc&dd != dd)
	goto Z
aa:
	if ba != 0 {
		dg = ba
		goto l
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+18)))
	df = base.B2i32(de != 1)
	if de != 1 {
		dg = df
		goto l
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dk = a9
	aB = df
	R = gT
	goto ae
l:
	dh = a9 & 1
	if dh != 0 {
		goto b
	}
	bH = dh
	bI = dg
	goto ab
ac:
	di = 1
	m.StepsLeft = b - 1
	gV = Fn2311(m, aA, di)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == di {
		l = k
		n = aA
		o = I
		p = bH
		q = h
		r = f
		s = bI
		t = c
		u = g
		z = S
		v = ag
		A = K
		B = T
		C = ab
		w = ah
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 5
		goto a
	}
	dj = gV
	goto ad
af:
	if R == 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+16)))
	W = dl
	an = dm
	bJ = base.B2i32(dm&2 == 0)
	goto ag
ah:
	if bJ != 0 {
		goto bD
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	gZ = base.B2i32(dn != 1)
	if dn == 1 {
		g0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
		aQ = W
		aR = an
		ao = gZ
		i = g0
		goto g
	}
bD:
	do = 0
	aP = base.B2i32(an&16 == do)
	if aP == do {
		goto bE
	}
	ds = 0
	bK = an & 1
	if bK != 0 {
		aQ = W
		aR = bK
		ao = aP
		i = ds
		goto g
	}
	bL = bK
	bM = aP
	bN = ds
	goto ai
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dq = base.B2i32(an&1024 == 0)
	if an&1024 == 0 {
		aQ = W
		aR = dq
		ao = aP
		i = dp
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = dr
	aR = dq
	ao = aP
	i = dp + dr
	goto g
aj:
	g2 = m.G1
	if g2 == 2 {
		goto bF
	}
	bb = W
	bc = 1
bG:
	g9 = m.G1
	ha = m.G1
	if ha == 2 {
		goto bH
	}
	du = 0
bI:
	if base.B2i32(g9 == 0)|base.B2i32(du == 0) != 0 {
		goto bJ
	}
	dv = bc
bK:
	hj = m.G1
	if hj == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hu = m.G1
	if hu == 1 {
		l = k
		n = W
		o = bL
		p = bM
		q = h
		r = f
		s = aB
		t = c
		u = g
		z = S
		v = bN
		A = K
		B = T
		C = ab
		w = R
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 6
		goto a
	}
	dx = bO
	goto ak
bF:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 8
	g6 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	bb = g7
	bc = g8
	goto bG
bM:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bc
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	bO = 0
	goto j
bH:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	du = hg
	goto bI
bJ:
	m.StepsLeft = b - 1
	hh = Fn2311(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bM
	}
	dv = hh
	goto bK
bL:
	if dv != 0 {
		hk = *(*int32)(unsafe.Add(a, uint32(bb)+12))
		bO = hk
		goto j
	}
	bO = 0
	goto j
al:
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	hw = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+128))
	bd = base.B2i32(c < hx)
	aC = dy
	goto am
an:
	if bd != 0 {
		aD = k
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 18
	goto ao
ap:
	dz = 1
	m.StepsLeft = b - 1
	hA = Fn2366(m, aC, 25253090, -1, dz, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == dz {
		l = k
		n = bd
		o = aC
		p = ao
		q = h
		r = f
		s = aB
		t = c
		u = g
		z = S
		v = i
		A = K
		B = T
		C = ab
		w = R
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 7
		goto a
	}
	dA = hA
	goto aq
ar:
	m.StepsLeft = b
	return
at:
	dB = c + 1
	be = dB
	aG = base.I64_extend_i32_s(dB)
	goto au
av:
	m.StepsLeft = b - 1
	hF = Fn2302(m, aG)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		l = aD
		n = be
		o = aC
		p = ao
		q = h
		r = f
		s = aB
		t = c
		u = g
		z = S
		v = i
		A = K
		B = T
		C = aG
		w = R
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 8
		goto a
	}
	aS = hF
	goto aw
ax:
	dC = hH
	goto ay
az:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(j == 9) != 0 {
		goto bN
	}
bO:
	is = m.G1
	if is == 0 {
		goto bP
	}
	goto aA
bN:
	dD = 0
	hJ = m.G1
	if hJ == 2 {
		goto bQ
	}
	aE = aD
	bP = dD
bR:
	hQ = m.G1
	if hQ == 2 {
		goto bS
	}
	bQ = dD
bT:
	hX = m.G1
	hY = m.G1
	if hY != 0 {
		goto bU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+17)))
	aT = dF
	dG = base.B2i32(hZ&144 == 0)
bV:
	if dG != 0 {
		goto bW
	}
	dH = 1
bX:
	if dH != 0 {
		goto bY
	}
bZ:
	h4 = m.G1
	if h4 == 0 {
		goto b0
	}
b1:
	bR = aT
b2:
	h6 = m.G1
	if h6 == 0 {
		goto b3
	}
	X = aE
	bS = bR
b4:
	h8 = m.G1
	if h8 == 0 {
		goto b5
	}
	bT = bS
b6:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bQ == 1) != 0 {
		goto b7
	}
b8:
	ig = m.G1
	if ig == 0 {
		goto b9
	}
c:
	ir = m.G1
	if ir == 1 {
		l = aD
		n = be
		o = aC
		p = aS
		q = h
		r = f
		s = aB
		t = c
		u = g
		z = S
		v = i
		A = K
		B = T
		C = aG
		w = R
		x = J
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 9
		goto a
	}
	goto bO
bQ:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 8
	hN = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(dE)))
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	aE = hO
	bP = hP
	goto bR
m:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dS
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dR
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 8
	goto c
bS:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bQ = hW
	goto bT
bU:
	aT = bP
	dG = bP
	goto bV
bW:
	dH = hX
	goto bX
bY:
	h0 = m.G1
	dI = 0
	if base.B2i32(h0 == dI)|base.B2i32(bQ == dI) != 0 {
		goto ca
	}
cb:
	h2 = m.G1
	if h2 == 0 {
		goto cc
	}
	goto bZ
ca:
	m.StepsLeft = b - 1
	Fn2367(m, aT)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dQ = aE
		dR = aT
		dS = 0
		goto m
	}
	goto cb
cc:
	h3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	bR = h3
	goto b2
b0:
	h5 = 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+16)) = uint16(h5)
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = 7
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+83)))
	X = dJ
	bS = h7
	goto b4
b5:
	if bS != 0 {
		goto c
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+84)))
	if h9 != 0 {
		goto c
	}
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+83)) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(X)+220))
	if 0 < ib {
		goto cd
	}
ce:
	dK = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+332)) = uint16(dK)
	ic = *(*int32)(unsafe.Add(a, uint32(X)+328))
	*(*int32)(unsafe.Add(a, uint32(X)+328)) = ic + 1
	dL = *(*int32)(unsafe.Add(a, uint32(X)+288))
	if dL == dK {
		goto c
	}
	bT = dL
	goto b6
cd:
	*(*int32)(unsafe.Add(a, uint32(X)+320)) = 1
	goto ce
b7:
	m.StepsLeft = b - 1
	Fn2362(m, bT, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	dM = 1
	ie = m.G1
	if ie == dM {
		dQ = X
		dR = bT
		dS = dM
		goto m
	}
	goto b8
b9:
	dN = *(*int32)(unsafe.Add(a, uint32(X)+288))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = 7
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+164))
	if dO == 0 {
		goto c
	}
	aU = dO
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 7
	ih = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	*(*int32)(unsafe.Add(a, uint32(aU)+40)) = ih + 1
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+164))
	if dP != 0 {
		aU = dP
		goto cf
	}
	goto c
bP:
	m.StepsLeft = b
	return
aB:
	dU = 0
	dV = c - f
	bf = base.B2i32(dU <= dV)
	bg = dV
	bU = dU
	goto aC
aD:
	if bf != 0 {
		dW = i - f
		eF = 0
		dX = dW
		eG = eF
		eH = eF
		ak = base.I64_extend_i32_s(bg)
		as = base.I64_extend_i32_s(f - 1)
		at = base.I64_extend_i32_s(c ^ -1)
		au = base.I64_extend_i32_u(dW)
		av = base.I64_extend_i32_u(i)
		goto aE
	}
	eE = 0
	cj = aD
	ex = bf
	ey = bg
	a0 = aS
	ez = bU
	bk = eE
	eQ = K
	bl = eE
	eR = aG
	eA = J
	eS = L
	eT = N
	eU = O
	eV = P
	eW = Q
	goto ba
aG:
	d1 = g + base.I32_wrap_i64(af)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bh = d1
	aq = d2
	aj = base.B2i32(d2 != iw)
	goto aH
aI:
	if aj == 0 {
		goto cg
	}
ch:
	*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_wrap_i64(ac)))) = uint8(aq)
	cf = ap
	eu = bh
	cg = aq
	ch = Y
	ci = aa
	cp = ac + 1
	aI = af
	cq = a1
	goto a7
ci:
	bY = base.B2i32(f < i)
	goto aJ
cg:
	if f != 0 {
		goto cj
	}
ck:
	d6 = 0
cl:
	if d6 == 0 {
		goto ci
	}
	goto ch
cj:
	bV = bh
	bW = h
	d3 = f
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	d4 = iy - iz
	if d4 != 0 {
		d6 = d4
		goto cl
	}
	bX = 1
	d5 = d3 - bX
	if d5 != 0 {
		bV = bV + bX
		bW = bW + bX
		d3 = d5
		goto cm
	}
	goto ck
aK:
	if bY != 0 {
		eI = a1 + au
		eJ = eI - 1
		jX = int64(*(*int32)(unsafe.Add(a, uint32(bq)+128)))
		aV = base.B2i32(eJ <= jX)
		a2 = eJ
		ad = eI
		goto aL
	}
	cb = ap
	cc = aa
	cd = aq
	cn = cl
	co = a1
	goto k
aM:
	if aV != 0 {
		ar = ap
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = 18
	iC = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = iC
	goto aN
aO:
	d7 = 1
	m.StepsLeft = b - 1
	iE = Fn2366(m, bi, 25253090, -1, d7, 0)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == d7 {
		l = bi
		n = aV
		o = aq
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		z = ac
		v = i
		A = a2
		B = af
		C = ad
		w = R
		x = aj
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 10
		goto a
	}
	bZ = iE
	goto aP
aS:
	b0 = aa + 1
	b1 = aa & b0
	if b1 != 0 {
		cb = ar
		cc = b0
		cd = b1
		cn = a2
		co = ad
		goto k
	}
	aW = b0
	b2 = b1
	aH = base.I64_extend32_s(ad) + (ad + at)
	goto aT
aU:
	m.StepsLeft = b - 1
	iJ = Fn2305(m, Y, aH)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		l = ar
		n = aW
		o = b2
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		z = ac
		v = i
		A = aH
		B = af
		C = ad
		w = R
		x = aj
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 11
		goto a
	}
	aX = iJ
	goto aV
aW:
	d8 = iL
	goto aX
aZ:
	d9 = 0
	iN = m.G1
	if iN == 2 {
		goto cn
	}
	aF = ar
	b3 = d9
co:
	iU = m.G1
	if iU == 2 {
		goto cp
	}
	b4 = d9
cq:
	i1 = m.G1
	i2 = m.G1
	if i2 != 0 {
		goto cr
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+17)))
	aY = eb
	ec = base.B2i32(i3&144 == 0)
cs:
	if ec != 0 {
		goto ct
	}
	ed = 1
cu:
	if ed != 0 {
		goto cv
	}
cw:
	i8 = m.G1
	if i8 == 0 {
		goto cx
	}
cy:
	b5 = aY
cz:
	ja = m.G1
	if ja == 0 {
		goto cA
	}
	Z = aF
	b6 = b5
cB:
	jc = m.G1
	if jc == 0 {
		goto cC
	}
	b7 = b6
cD:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(b4 == 1) != 0 {
		goto cE
	}
cF:
	jj = m.G1
	if jj == 0 {
		goto cG
	}
d:
	ju = m.G1
	if ju == 1 {
		l = ar
		n = aW
		o = aX
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		z = ac
		v = i
		A = aH
		B = af
		C = ad
		w = R
		x = aj
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 12
		goto a
	}
	goto a0
cn:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 8
	iR = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(ea)))
	iT = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	aF = iS
	b3 = iT
	goto co
n:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = eo
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = em
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	goto d
cp:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	b4 = i0
	goto cq
cr:
	aY = b3
	ec = b3
	goto cs
ct:
	ed = i1
	goto cu
cv:
	i4 = m.G1
	ee = 0
	if base.B2i32(i4 == ee)|base.B2i32(b4 == ee) != 0 {
		goto cH
	}
cI:
	i6 = m.G1
	if i6 == 0 {
		goto cJ
	}
	goto cw
cH:
	m.StepsLeft = b - 1
	Fn2367(m, aY)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		em = aF
		en = aY
		eo = 0
		goto n
	}
	goto cI
cJ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b5 = i7
	goto cz
cx:
	i9 = 1
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(i9)
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 7
	ef = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+83)))
	Z = ef
	b6 = jb
	goto cB
cC:
	if b6 != 0 {
		goto d
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+84)))
	if jd != 0 {
		goto d
	}
	je = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+83)) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(Z)+220))
	if 0 < jf {
		goto cK
	}
cL:
	eg = 0
	*(*uint16)(unsafe.Add(a, uint32(Z)+332)) = uint16(eg)
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+328))
	*(*int32)(unsafe.Add(a, uint32(Z)+328)) = jg + 1
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	if eh == eg {
		goto d
	}
	b7 = eh
	goto cD
cK:
	*(*int32)(unsafe.Add(a, uint32(Z)+320)) = 1
	goto cL
cE:
	m.StepsLeft = b - 1
	Fn2362(m, b7, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	ei = 1
	ji = m.G1
	if ji == ei {
		em = Z
		en = b7
		eo = ei
		goto n
	}
	goto cF
cG:
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = 7
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+164))
	if ek == 0 {
		goto d
	}
	aZ = ek
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 7
	jk = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	*(*int32)(unsafe.Add(a, uint32(aZ)+40)) = jk + 1
	el = *(*int32)(unsafe.Add(a, uint32(aZ)+164))
	if el != 0 {
		aZ = el
		goto cM
	}
	goto d
a1:
	m.StepsLeft = b - 1
	Fn2304(m, Y)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		l = b8
		n = b9
		o = ca
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		z = ac
		v = i
		A = cm
		B = af
		C = ad
		w = R
		x = aj
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 13
		goto a
	}
	goto a2
a3:
	eq = cd
	goto a4
a5:
	if i != 0 {
		goto cN
	}
cO:
	es = bj
	et = ce
	eM = ac + av
	eN = af + as
	goto a6
cN:
	base.MemoryCopy(m, base.I32_wrap_i64(ac)+bj, R, i)
	goto cO
a8:
	eO = aI + 1
	ev = base.B2i32(aI < ak)
	if aI < ak {
		ap = cf
		dY = ev
		dZ = cg
		Y = ch
		aa = ci
		ac = cp
		cl = aI
		af = eO
		a1 = cq
		d0 = aj
		goto aF
	}
	ew = ev
	eP = eO
	goto a9
bb:
	cr = base.I64_extend_i32_u(c) - bl
	eB = base.I32_wrap_i64(cr)
	if eB != 0 {
		goto cP
	}
cQ:
	eC = base.I32_wrap_i64(bk + cr)
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+eC))) = uint8(jC)
	ck = eC
	eX = cr
	goto bc
cP:
	base.MemoryCopy(m, a0+base.I32_wrap_i64(bk), g+base.I32_wrap_i64(bl), eB)
	goto cQ
bd:
	eD = 1
	m.StepsLeft = b - 1
	Fn2451(m, cj, a0, ck, eD, 1448)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == eD {
		l = cj
		n = ex
		o = ck
		p = a0
		q = h
		r = f
		s = ez
		t = c
		u = g
		z = bk
		v = i
		A = eX
		B = bl
		C = eR
		w = R
		x = eA
		D = eS
		E = eT
		F = eU
		G = eV
		H = eW
		y = 14
		goto a
	}
	goto b
	goto b
}
func Fn4284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, eY, eZ, e0, e1, e2, j, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, J, e, cP, cQ, cR, cS, S, aw, D, cT, ai, E, ff int32
	var fg, fh, fi, fj, fk, fl, h, fm, fn, bj, cU, cV, fo, cW, fp, cX int32
	var cY, bk, bl, ax, c, cZ, f, fq, bm, ay, bn, c0, c1, bo, az, fr int32
	var bp, aA, aB, aC, fs, c2, c3, ft, fu, fv, fw, fx, bq, fy, fz, fA int32
	var aD, br, c4, fB, fC, fD, fE, fF, fG, fH, c5, fI, fJ, bs, fK, c6 int32
	var fL, fM, c7, fN, fO, fP, fQ, fR, fS, fT, bt, fU, fV, fW, c8, fX int32
	var bu, fY, F, k, T, aE, fZ, aj, bv, c9, f0, aF, U, g, i, f1 int32
	var f2, aG, f3, bw, f4, f5, d, f6, f7, f8, f9, da, ak, aH, bx, by int32
	var ga, gb, gc, gd, ge, gf, gg, gh, db, gi, gj, V, dc, gk, al, dd int32
	var aI, de, df, dg, gl, gm, G, aJ, gn, gp, dh, gq, bz, bA, gr, bB int32
	var di, gs, dj, dk, gt, gu, gv, gw, gx, gy, gz, gA, gB, dl, bC, bD int32
	var bE, gC, dm, am, aK, W, dn, do, gD, aL, gE, bF, dp, K, bG, aM int32
	var gF, gG, gH, aN, gI, dq, dr, gJ, gK, ds, dt, bH, X, du, B, gL int32
	var dv, gM, dw, gN, gO, gP, dx, Y, L, C, gQ, dy, gR, Z, dz, bI int32
	var gS, gT, dA, bJ, gU, bK, dB, dC, gV, gW, dD, bL, dE, aO, bM, aP int32
	var aQ, aR, bN, H, an, gX, aS, gY, gZ, g0, g1, g2, aT, g3, g4, g5 int32
	var g6, aU, bO, dF, dG, g7, g8, g9, ha, hb, hc, hd, dH, he, hf, hg int32
	var bP, bQ, hh, dI, hi, hj, dJ, hk, hl, hm, hn, ho, hp, hq, aV, hr int32
	var hs, ht, dK, hu, ao, hv, dL, hw, hx, aa, bR, dM, hy, aW, dN, dO int32
	var hz, dP, dQ, dR, ab, dS, bS, I, bT, ac, hA, dT, hB, dU, dV, dW int32
	var aX, ad, N, hC, dX, dY, aY, aZ, hD, ap, hE, hF, hG, hH, hI, O int32
	var hJ, hK, hL, hM, hN, hO, hP, bU, aq, bV, dZ, d0, a0, a1, hQ, hR int32
	var hS, hT, hU, hV, hW, a2, hX, hY, d1, a3, a4, hZ, h0, a5, h1, d2 int32
	var d3, h2, h3, ar, h4, d4, a6, h5, d5, h6, d6, h7, P, h8, d7, h9 int32
	var d8, bW, bX, ia, ib, ic, bY, id, bZ, b0, b1, b2, b3, ie, ig, ih int32
	var ii, ij, ik, Q, il, im, in, d9, io, ea, eb, ae, ip, ec, ed, a7 int32
	var a8, iq, ir, is, ee, it, a9, iu, b4, ef, iv, eg, iw, eh, as, at int32
	var au, af, ag, ah, ix, iy, b5, b6, ei, iz, ej, iA, iB, ek, ba, b7 int32
	var bb, iC, iD, iE, el, iF, iG, em, b8, en, eo, ep, eq, er, es, et int32
	var eu, ev, iH, b9, bc, ca, cb, cc, cd, ce, cf, cg, ch, iI, ew, iJ int32
	var iK, iL, iM, iN, ex, iO, iP, ci, ey, iQ, iR, iS, iT, iU, iV, iW int32
	var ez, iX, iY, cj, iZ, ck, cl, i0, eA, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, eB, i9, ja, jb, jc, jd, eC, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, je, jf, bd, jg, jh, ji, eD, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, jj, jk, be, jl, jm, jn, eE, eF, cK int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, jo, eQ, jp, jq, jr, js int32
	var jt, eR, ju, jv, cL, eS, jw, jx, jy, jz, jA, jB, jC, eT, jD, jE int32
	var bf, jF, cM, cN, jG, eU, jH, jI, jJ, jK, jL, jM, jN, jO, eV, jP int32
	var jQ, jR, jS, jT, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, jU, jV, jW, jX, jY, jZ, z, j0, j1, j2 int32
	var j3, j4, j5, j6, R, bg, av, eW, bh, eX, cO, bi int64
	A = 0
	eY = m.G1
	if eY == 2 {
		goto n
	}
	J = l0
	e = l1
	cP = A
	cQ = A
	cR = A
	cS = A
	S = A
	aw = A
	D = A
	cT = A
	ai = A
	E = A
o:
	ff = m.G1
	if ff == 2 {
		goto p
	}
	h = A
q:
	fm = m.G1
	if fm == 0 {
		goto r
	}
	bl = J
	ax = cP
	c = cR
	cZ = cS
	f = cT
s:
	fq = m.G1
	if fq|bl == 0 {
		goto t
	}
	bp = bl
	aA = ax
	aB = cQ
	aC = cZ
u:
	fs = m.G1
	c2 = 0
	if base.B2i32(fs == c2)|base.B2i32(h == c2) != 0 {
		goto v
	}
	bu = bp
w:
	fY = m.G1
	if fY == 0 {
		b8 = bu
		en = e
		eo = aA
		ep = aB
		eq = aC
		er = S
		es = aw
		et = D
		eu = ai
		ev = E
		goto x
	}
	F = bu
	k = aA
	T = aB
	aE = aC
y:
	fZ = m.G1
	if fZ == 0 {
		goto z
	}
	aF = aE
	U = S
	g = aw
	i = ai
A:
	f1 = m.G1
	if f1 == 0 {
		goto B
	}
	aG = aF
C:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	d = T
E:
	f6 = m.G1
	if f6 == 0 {
		goto F
	}
	bx = aG
	by = D
G:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
I:
	gB = m.G1
	if gB != 0 {
		goto J
	}
	dl = d
K:
	bC = d
	bD = dl
	bE = by
e:
	gC = m.G1
	if gC == 0 {
		goto L
	}
	dm = bC
	am = E
M:
	aK = dm
	W = bD
	dn = U
	do = bE
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto O
	}
	K = aK
	bG = dn
	aM = do
P:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	aN = W
R:
	gI = m.G1
	if gI == 0 {
		goto S
	}
	dr = bG
T:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	ds = K
	dt = aM
V:
	bH = ds
	X = aN
	du = dr
	B = dt
W:
	gL = m.G1
	if gL == 0 {
		goto X
	}
	Y = bH
	L = du
	C = am
Y:
	gQ = m.G1
	if gQ == 0 {
		goto Z
	}
	aQ = F
	aR = e
	bN = k
	H = Y
	an = X
aa:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	ao = L
ac:
	hv = m.G1
	if hv == 0 {
		goto ad
	}
	ab = aQ
	dS = aR
	bS = bN
	I = H
	bT = an
	ac = ao
ae:
	hA = m.G1
	if hA == 0 {
		goto af
	}
	aX = dS
	ad = bS
	N = bT
ag:
	hC = m.G1
	if hC == 0 {
		goto ah
	}
	aY = aX
	aZ = ad
ai:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
	ea = aZ
ak:
	eb = aY
	ae = ea
al:
	ip = m.G1
	if ip == 0 {
		goto am
	}
	a7 = ab
	a8 = eb
an:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 6) != 0 {
		goto ao
	}
ap:
	is = m.G1
	if is == 0 {
		goto aq
	}
	eh = a7
ar:
	as = eh
	at = a8
	au = ae
	af = I
	ag = N
	ah = ac
b:
	ix = m.G1
	if ix == 0 {
		goto as
	}
	ba = as
	b7 = at
	bb = au
at:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(h == 7) != 0 {
		goto au
	}
	el = ba
av:
	iF = m.G1
	if iF == 0 {
		goto aw
	}
	em = el
ax:
	b8 = em
	en = b7
	eo = bb
	ep = af
	eq = ag
	er = ah
	es = g
	et = B
	eu = i
	ev = C
x:
	iH = m.G1
	if iH == 0 {
		goto ay
	}
	b9 = b8
	bc = en
	ca = eo
	cb = ep
	cc = eq
	cd = er
	ce = es
	cf = et
	cg = eu
	ch = ev
az:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(h == 8) != 0 {
		goto aA
	}
aB:
	jd = m.G1
	if jd == 0 {
		goto aC
	}
	eC = b9
	cm = bc
	cn = ca
	co = cb
	cp = c
	cq = cc
	cr = cd
	cs = h
	ct = ce
	cu = cf
	cv = f
	cw = cg
	cx = ch
aD:
	je = m.G1
	if je == 0 {
		goto aE
	}
	bd = eC
aF:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(cs == 9) != 0 {
		goto aG
	}
aH:
	ji = m.G1
	if ji == 0 {
		goto aI
	}
	eD = bd
	cy = cm
	cz = cn
	cA = co
	cB = cp
	cC = cq
	cD = cr
	cE = cs
	cF = ct
	cG = cu
	cH = cv
	cI = cw
	cJ = cx
aJ:
	jj = m.G1
	if jj == 0 {
		goto aK
	}
	be = eD
aL:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(cE == 10) != 0 {
		goto aM
	}
aN:
	jn = m.G1
	if jn == 0 {
		goto aO
	}
	eE = be
	eF = cy
	cK = cz
	eG = cA
	eH = cB
	eI = cC
	eJ = cD
	eK = cE
	eL = cF
	eM = cG
	eN = cH
	eO = cI
	eP = cJ
aP:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(eK == 11) != 0 {
		goto aQ
	}
aR:
	jT = m.G1
	if jT == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 48
	e2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(j)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(j)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = e3
	e = fe
	cP = e4
	cQ = e5
	cR = e6
	cS = e7
	S = e8
	aw = e9
	D = fa
	cT = fb
	ai = fc
	E = fd
	goto o
a:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = y
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = x
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 48
	m.StepsLeft = b
	return 0
p:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	h = fl
	goto q
r:
	fn = m.G0
	bj = fn - 112
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+44)) = J
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	cV = cU & 16384
	if cV == 0 {
		goto aT
	}
	cX = cV
	cY = J + 12
	bk = int32(uint32(cU)>>15) & 511
aU:
	bl = base.B2i32(bk == 0)
	ax = bk
	c = bj
	cZ = cX
	f = cY
	goto s
aT:
	fo = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cW = J + 12
	fp = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = cW
	cY = fo
	bk = fp
	goto aU
t:
	bm = f - 4
	ay = ax << 2
	bn = ax + 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ay+bm)))
	if c0 != 0 {
		F = ay
		k = bn
		T = bm
		aE = c0
		goto y
	}
	c1 = ay - 4
	bo = 1
	az = bn - bo
	fr = base.B2i32(az != bo)
	if az != bo {
		ay = c1
		bn = az
		goto aV
	}
	bp = c1
	aA = az
	aB = bm
	aC = fr
	goto u
v:
	c3 = 0
	ft = m.G1
	if ft == 2 {
		goto aW
	}
	aD = 25343632
	br = 1
	c4 = c3
aX:
	fB = m.G1
	if fB == 2 {
		goto aY
	}
	c5 = c3
aZ:
	fI = m.G1
	if fI == 0 {
		goto a0
	}
	bs = c4
a1:
	fK = m.G1
	c6 = 0
	if base.B2i32(fK == c6)|base.B2i32(c5 == c6) != 0 {
		goto a2
	}
	c7 = aD
a3:
	fN = m.G1
	if fN == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fX = m.G1
	if fX == 1 {
		l = bp
		n = e
		o = aA
		p = aB
		q = c
		r = aC
		s = S
		t = aw
		u = D
		v = f
		w = ai
		x = E
		y = 0
		goto a
	}
	bu = c8
	goto w
aW:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bq)))
	fz = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	aD = fy
	br = fz
	c4 = fA
	goto aX
a5:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bs
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	c8 = 0
	goto f
aY:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	c5 = fH
	goto aZ
a0:
	fJ = *(*int32)(unsafe.Add(a, _consts[64]))
	bs = fJ
	goto a1
a2:
	m.StepsLeft = b - 1
	fL = Fn9585(m, bs, aD, br, 2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto a5
	}
	c7 = fL
	goto a3
a4:
	c8 = c7
	goto f
z:
	aj = e - 2
	if 35 <= uint32(aj) {
		b9 = F
		bc = e
		ca = k
		cb = T
		cc = aE
		cd = S
		ce = aj
		cf = D
		cg = ai
		ch = E
		goto az
	}
	bv = k - 1
	if 67108863 <= uint32(bv) {
		eC = F
		cm = e
		cn = k
		co = T
		cp = c
		cq = aE
		cr = S
		cs = h
		ct = aj
		cu = D
		cv = f
		cw = bv
		cx = E
		goto aD
	}
	c9 = aj * 132
	f0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[65])))
	aF = f0
	U = c9 + 28493280
	g = aj
	i = bv
	goto A
B:
	if aF != 0 {
		bC = T
		bD = aF
		bE = D
		goto e
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = f2
	goto C
D:
	bw = 1
	m.StepsLeft = b - 1
	f4 = Fn4236(m, aG, 2, bw)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == bw {
		l = F
		n = e
		o = k
		p = T
		q = c
		r = aG
		s = U
		t = g
		u = D
		v = f
		w = i
		x = E
		y = bw
		goto a
	}
	d = f4
	goto E
F:
	f7 = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[66])))
	j3 = *(*int64)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[67])))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if f8&64 != 0 {
		goto a6
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	da = f9
a7:
	*(*int64)(unsafe.Add(a, uint32(da))) = j3
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(g*132)+uint32(_consts[68]))) = f7
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if ak != 0 {
		goto a8
	}
	aH = d
a9:
	*(*int32)(unsafe.Add(a, uint32(U))) = aH
	if ak != 0 {
		bC = d
		bD = ak
		bE = aH
		goto e
	}
	bx = ak
	by = aH
	goto G
a6:
	da = d + 12
	goto a7
a8:
	aH = ak
	goto a9
H:
	gb = m.G1
	if gb == 2 {
		goto ba
	}
	db = 0
bb:
	gi = m.G1
	if gi == 0 {
		goto bc
	}
bd:
	gs = m.G1
	dj = 0
	if base.B2i32(gs == dj)|base.B2i32(db == dj) != 0 {
		goto be
	}
bf:
	gu = m.G1
	if gu == 0 {
		goto bg
	}
h:
	gA = m.G1
	if gA == 1 {
		l = F
		n = e
		o = k
		p = d
		q = c
		r = bx
		s = U
		t = g
		u = by
		v = f
		w = i
		x = E
		y = 2
		goto a
	}
	goto I
bh:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = dk
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	goto h
ba:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	db = gh
	goto bb
bc:
	gj = m.G0
	V = gj - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = d
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if dc&30 != 2 {
		goto i
	}
	if dc&4096 != 0 {
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	al = gk
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = al | 4096
	if dd == al {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if al == aI {
		goto bj
	}
	de = aI
bk:
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if al != aI {
		al = aI
		goto bi
	}
i:
	df = *(*int32)(unsafe.Add(a, _consts[69]))
	if df == 0 {
		goto bl
	}
	G = df
bm:
	aJ = *(*int32)(unsafe.Add(a, uint32(G+132)))
	gn = *(*int32)(unsafe.Add(a, uint32(G+136)))
	if aJ != gn {
		goto bn
	}
	dh = G + 128
	gq = *(*int32)(unsafe.Add(a, uint32(dh)))
	if aJ != 0 {
		goto bo
	}
	bz = 64
bp:
	m.StepsLeft = b - 1
	bA = Fn12773(m, gq, bz<<2)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(G+136))) = bz
	*(*int32)(unsafe.Add(a, uint32(dh))) = bA
	gr = *(*int32)(unsafe.Add(a, uint32(G+132)))
	bB = gr
	di = bA
bq:
	*(*int32)(unsafe.Add(a, uint32(G+132))) = bB + 1
	*(*int32)(unsafe.Add(a, uint32(di+bB<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = V + 8
c:
	m.G0 = V + 16
	goto h
bj:
	de = dd
	goto bk
bl:
	dg = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dg
	gl = *(*int32)(unsafe.Add(a, uint32(dg+28)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl+12)))
	G = gm
	goto bm
bn:
	gp = *(*int32)(unsafe.Add(a, uint32(G+128)))
	bB = aJ
	di = gp
	goto bq
bo:
	bz = aJ << 1
	goto bp
be:
	dk = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25167500, dk)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bh
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dl = bx
	goto K
L:
	dm = 0
	am = int32(uint32(k) >> 1)
	goto M
O:
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if aL&16384 == 0 {
		goto br
	}
	bF = int32(uint32(aL)>>15) & 511
bs:
	dp = base.B2i32(uint32(am) < uint32(bF))
	if uint32(am) < uint32(bF) {
		bH = aK
		X = W
		du = dp
		B = aL
		goto W
	}
	K = aK + 1
	bG = dp
	aM = aL
	goto P
br:
	gE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	bF = gE
	goto bs
Q:
	m.StepsLeft = b - 1
	gG = Fn4275(m, e, K, 0)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		l = F
		n = e
		o = k
		p = K
		q = c
		r = W
		s = bG
		t = g
		u = aM
		v = f
		w = i
		x = am
		y = 3
		goto a
	}
	aN = gG
	goto R
S:
	dq = base.B2i32(K != 33)
	if K != 33 {
		aK = K
		W = aN
		dn = dq
		do = aM
		goto N
	}
	dr = dq
	goto T
U:
	gK = *(*int32)(unsafe.Add(a, uint32(aN)))
	ds = 33
	dt = gK
	goto V
X:
	dv = B & 16384
	if dv == 0 {
		goto bt
	}
	dw = int32(uint32(B)>>15) & 511
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 2
	gN = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gN
	j4 = *(*int64)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j4
	gO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32(gP^-1)>>13) & 1
	dx = base.B2i32(uint32(dw) <= uint32(i))
	Y = dx + bH
	L = dx
	C = dv
	goto Y
bt:
	gM = *(*int32)(unsafe.Add(a, uint32(X+12)))
	dw = gM
	goto bu
Z:
	if Y != 0 {
		ab = F
		dS = e
		bS = k
		I = Y
		bT = X
		ac = L
		goto ae
	}
	dy = i - 1
	switch dy {
	case 0:
		goto bv
	case 1:
		goto bw
	default:
		as = dy
		at = e
		au = k
		af = Y
		ag = X
		ah = L
		goto b
	}
j:
	gR = base.B2i32(R == 0)
	if R == 0 {
		as = gR
		at = e
		au = k
		af = Y
		ag = X
		ah = L
		goto b
	}
	Z = c + 112
	if e != 10 {
		goto bx
	}
	if uint64(R) < 100 {
		goto by
	}
	dA = Z
	bh = R
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = dA - 2
	eX = 100
	cO = base.I64_div_u_s(bh, eX)
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bh-cO*eX)<<1)+uint32(_consts[71]))))
	*(*uint16)(unsafe.Add(a, uint32(bJ))) = uint16(gU)
	if 9999 < uint64(bh) {
		dA = bJ
		bh = cO
		goto bz
	}
	bK = bJ
	bi = cO
bA:
	if 10 <= uint64(bi) {
		goto bB
	}
	dD = -1
	bL = base.I32_wrap_i64(bi) | 48
bC:
	dE = bK + dD
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(bL)
	aO = dE
	bM = bL
bD:
	aP = Z - aO
	if 2147483647 <= uint32(aP) {
		eD = aO
		cy = e
		cz = bM
		cA = aP
		cB = c
		cC = Z
		cD = L
		cE = h
		cF = g
		cG = B
		cH = f
		cI = i
		cJ = C
		goto aJ
	}
	aQ = aO
	aR = aP + 1
	bN = bM
	H = aP
	an = Z
	goto aa
bw:
	j6 = *(*int64)(unsafe.Add(a, uint32(f)))
	R = j6
	goto j
bv:
	j5 = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	R = j5
	goto j
bx:
	bg = base.I64_extend_i32_u(e)
	dz = Z
	av = R
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = dz - 1
	eW = base.I64_div_u_s(av, bg)
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(av-eW*bg))+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(gS)
	gT = base.B2i32(uint64(bg) <= uint64(av))
	if uint64(bg) <= uint64(av) {
		dz = bI
		av = eW
		goto bE
	}
	aO = bI
	bM = gT
	goto bD
by:
	bK = Z
	bi = R
	goto bA
bB:
	dB = 1
	dC = base.I32_wrap_i64(bi) << (uint(dB) % 32)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(bK-dB))) = uint8(gV)
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[71]))))
	dD = -2
	bL = gW
	goto bC
ab:
	aS = 0
	gY = m.G1
	if gY == 2 {
		goto bF
	}
	aU = aS
	bO = aR
	dF = aS
	dG = aS
bG:
	g7 = m.G1
	if g7 == 2 {
		goto bH
	}
	dH = aS
bI:
	he = m.G1
	if he == 0 {
		goto bJ
	}
	bP = dF
	bQ = dG
bK:
	hh = m.G1
	dI = 0
	if base.B2i32(hh == dI)|base.B2i32(dH == dI) != 0 {
		goto bL
	}
	dJ = aU
bM:
	hk = m.G1
	if hk == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hu = m.G1
	if hu == 1 {
		l = aQ
		n = aR
		o = bN
		p = H
		q = c
		r = an
		s = L
		t = g
		u = B
		v = f
		w = i
		x = C
		y = 4
		goto a
	}
	ao = dK
	goto ac
bF:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 16
	g2 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = g3
	bO = g4
	dF = g6
	dG = g5
	goto bG
bO:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bP
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 16
	dK = 0
	goto k
bH:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dH = hd
	goto bI
bJ:
	hf = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	hg = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	bP = hf
	bQ = hg
	goto bK
bL:
	m.StepsLeft = b - 1
	hi = Fn9554(m, bP, aU, bO, bQ)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto bO
	}
	dJ = hi
	goto bM
bN:
	dK = dJ
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	dL = ao + 16
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if hw&32 != 0 {
		goto bP
	}
	aa = dL
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bR == 0 {
		goto bR
	}
	dM = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dM
	hy = 45
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(hy)
	aW = dM
bS:
	if aQ != an {
		goto bT
	}
	dP = bR
	dQ = aW
bU:
	dR = dQ + H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dR
	as = dR
	at = dP
	au = aa
	af = H
	ag = an
	ah = aW
	goto b
bP:
	hx = *(*int32)(unsafe.Add(a, uint32(dL)))
	aa = hx
	goto bQ
bR:
	aW = aa
	goto bS
bT:
	if H != 0 {
		goto bV
	}
	dO = bR
bW:
	hz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dP = dO
	dQ = hz
	goto bU
bV:
	dN = 64 - H
	base.MemoryCopy(m, aW, dN+(c+48), H)
	dO = dN
	goto bW
af:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dT
	if C == dT {
		goto bX
	}
	dU = int32(uint32(B)>>15) & 511
bY:
	dV = dU + I
	dW = bS + dV - 1
	aX = base.B2i32(255 < uint32(dW))
	ad = dW
	N = dV
	goto ag
bX:
	hB = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	dU = hB
	goto bY
ah:
	if aX == 0 {
		goto bZ
	}
	if 1073741824 <= uint32(ad) {
		eE = ab
		eF = aX
		cK = ad
		eG = I
		eH = c
		eI = N
		eJ = ac
		eK = h
		eL = g
		eM = B
		eN = f
		eO = i
		eP = C
		goto aP
	}
	aY = c + 48
	aZ = ad << 2
	goto ai
bZ:
	dX = (ad<<2 + 15) & -16
	dY = c - dX
	m.G0 = dY
	eb = dX
	ae = dY
	goto al
aj:
	ap = 0
	hE = m.G1
	if hE == 2 {
		goto b0
	}
	bU = aY
	aq = aZ
	bV = 1
	dZ = ap
	d0 = ap
	a0 = ap
	a1 = ap
b1:
	hQ = m.G1
	if hQ == 2 {
		goto b2
	}
	a2 = ap
b3:
	hX = m.G1
	if hX == 0 {
		goto b4
	}
	a3 = dZ
	a4 = d0
b5:
	hZ = m.G1
	if hZ == 0 {
		goto b6
	}
	a5 = bU
b7:
	h1 = m.G1
	d2 = 0
	if base.B2i32(h1 == d2)|base.B2i32(a2 == d2) != 0 {
		goto b8
	}
b9:
	h3 = m.G1
	if h3 == 0 {
		goto ca
	}
	ar = a5
cb:
	h4 = m.G1
	if h4 == 0 {
		goto cc
	}
	a6 = a3
cd:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(a2 == 1) != 0 {
		goto ce
	}
	P = a6
cf:
	h8 = m.G1
	if h8 == 0 {
		goto cg
	}
	bW = a0
	bX = a1
ch:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(a2 == 2) != 0 {
		goto ci
	}
	bY = ar
cj:
	id = m.G1
	if id == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	io = m.G1
	if io == 1 {
		l = ab
		n = aY
		o = aZ
		p = I
		q = c
		r = N
		s = ac
		t = g
		u = B
		v = f
		w = i
		x = C
		y = 5
		goto a
	}
	ea = d9
	goto ak
b0:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 28
	hI = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(O)))
	hK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(O)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(O)+24))
	hP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bU = hJ
	aq = hP
	bV = hK
	dZ = hL
	d0 = hM
	a0 = hN
	a1 = hO
	goto b1
d:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = b3
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = b2
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 28
	d9 = 0
	goto l
b2:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	a2 = hW
	goto b3
b4:
	hY = m.G0
	d1 = hY - 16
	m.G0 = d1
	a3 = base.B2i32(0 <= aq)
	a4 = d1
	goto b5
b6:
	if a3 != 0 {
		ar = bU
		goto cb
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = h0
	goto b7
b8:
	d3 = 0
	m.StepsLeft = b - 1
	Fn5099(m, a5, 25357498, d3)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		bZ = a5
		b0 = a3
		b1 = a0
		b2 = a1
		b3 = d3
		goto d
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	d4 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = d4
	a6 = d4
	goto cd
ce:
	d5 = 0
	m.StepsLeft = b - 1
	h6 = Fn5661(m, a6, d5, 32794, 1610612736, d5, 16)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	h7 = m.G1
	if h7 == d6 {
		bZ = ar
		b0 = a6
		b1 = a0
		b2 = a1
		b3 = d6
		goto d
	}
	P = h6
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5671(m, P)
	a = m.M
	b = m.StepsLeft
	d7 = P + 12
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(h9)
	d8 = P + 4
	*(*int64)(unsafe.Add(a, uint32(d8))) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = P
	bW = d7
	bX = d8
	goto ch
ci:
	m.StepsLeft = b - 1
	ib = Fn5838(m, aq)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		bZ = ar
		b0 = P
		b1 = bW
		b2 = bX
		b3 = 2
		goto d
	}
	bY = ib
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(bV)
	m.G0 = a4 + 16
	d9 = bY
	goto l
am:
	ec = 0
	ed = base.B2i32(ab == ec)
	if ed == ec {
		goto cl
	}
cm:
	a7 = c + 8
	a8 = ed
	goto an
cl:
	base.MemoryCopy(m, ae, f, ab)
	goto cm
ao:
	m.StepsLeft = b - 1
	Fn4285(m, a7, ae, i, N, I, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		l = a7
		n = a8
		o = ae
		p = I
		q = c
		r = N
		s = ac
		t = g
		u = B
		v = f
		w = i
		x = C
		y = 6
		goto a
	}
	goto ap
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+48))
	it = base.B2i32(ee == 0)
	if ee == 0 {
		as = it
		at = a8
		au = ae
		af = I
		ag = N
		ah = ac
		goto b
	}
	a9 = c + 48
	iu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if iu == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = ef
	if b4 == ef {
		goto m
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	eg = b4 + 4
	iw = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(eg))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, iw, iv)
	a = m.M
	b = m.StepsLeft
m:
	eh = a9
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	iy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(iy))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ei = b6 + 16
	iz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+1)))
	iA = base.B2i32(ej&32 == b5)
	if ej&32 == b5 {
		goto cn
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = iB
co:
	ba = iz - ek
	b7 = iA
	bb = b6
	goto at
cn:
	ek = ei
	goto co
au:
	m.StepsLeft = b - 1
	iD = Fn9557(m, bb, ba)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		l = ba
		n = b7
		o = bb
		p = af
		q = c
		r = ag
		s = ah
		t = g
		u = B
		v = f
		w = i
		x = C
		y = 7
		goto a
	}
	el = iD
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	iG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	em = iG
	goto ax
ay:
	m.G0 = c + 112
	m.StepsLeft = b
	return b8
aA:
	ew = 0
	iJ = m.G1
	if iJ == 2 {
		goto cp
	}
	ci = bc
	ey = ew
cq:
	iQ = m.G1
	if iQ == 2 {
		goto cr
	}
	ez = ew
cs:
	iX = m.G1
	if iX == 0 {
		goto ct
	}
	ck = ci
	cl = ey
cu:
	i0 = m.G1
	eA = 0
	if base.B2i32(i0 == eA)|base.B2i32(ez == eA) != 0 {
		goto cv
	}
cw:
	i2 = m.G1
	if i2 == 0 {
		goto cx
	}
cy:
	jc = m.G1
	if jc == 1 {
		l = b9
		n = bc
		o = ca
		p = cb
		q = c
		r = cc
		s = cd
		t = ce
		u = cf
		v = f
		w = cg
		x = ch
		y = 8
		goto a
	}
	goto aB
cp:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 8
	iN = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(ex)))
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ci = iO
	ey = iP
	goto cq
cz:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ck
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cl
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 8
	goto cy
cr:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	ez = iW
	goto cs
ct:
	iY = m.G0
	cj = iY - 16
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci
	iZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = iZ
	cl = cj
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5099(m, ck, 25295794, cl)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto cz
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	jf = *(*int32)(unsafe.Add(a, _consts[74]))
	bd = jf
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5099(m, bd, 25369629, 0)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		l = bd
		n = cm
		o = cn
		p = co
		q = cp
		r = cq
		s = cr
		t = ct
		u = cu
		v = cv
		w = cw
		x = cx
		y = 9
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	jk = *(*int32)(unsafe.Add(a, _consts[0]))
	be = jk
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5099(m, be, 25220052, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		l = be
		n = cy
		o = cz
		p = cA
		q = cB
		r = cC
		s = cD
		t = cF
		u = cG
		v = cH
		w = cI
		x = cJ
		y = 10
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	eQ = 0
	jp = m.G1
	if jp == 2 {
		goto cA
	}
	cL = cK
	eS = eQ
cB:
	jw = m.G1
	if jw == 2 {
		goto cC
	}
	eT = eQ
cD:
	jD = m.G1
	if jD == 0 {
		goto cE
	}
	cM = cL
	cN = eS
cF:
	jG = m.G1
	eU = 0
	if base.B2i32(jG == eU)|base.B2i32(eT == eU) != 0 {
		goto cG
	}
cH:
	jI = m.G1
	if jI == 0 {
		goto cI
	}
cJ:
	jS = m.G1
	if jS == 1 {
		l = eE
		n = eF
		o = cK
		p = eG
		q = eH
		r = eI
		s = eJ
		t = eL
		u = eM
		v = eN
		w = eO
		x = eP
		y = 11
		goto a
	}
	goto aR
cA:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(eR)))
	jv = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	cL = ju
	eS = jv
	goto cB
cK:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = cM
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = cN
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 8
	goto cJ
cC:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	eT = jC
	goto cD
cE:
	jE = m.G0
	bf = jE - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf))) = cL
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 4
	jF = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = jF
	cN = bf
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5099(m, cM, 25350671, cN)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		goto cK
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4334(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7463(m, aZ, a0, cI)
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
	eS = Fn10290(m, 3608, a1, aB, a2)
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
	Fn7464(m, aW, aX)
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
	fd = Fn4333(m, a4, S)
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
	fi = *(*int32)(unsafe.Add(a, _consts[5]))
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
	fk = Fn4236(m, a5, d, 0)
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
	fz = Fn4333(m, bg, bh)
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
	fD = Fn4333(m, bi, bj)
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
	fK = *(*int32)(unsafe.Add(a, _consts[5]))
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
	fM = Fn4236(m, bm, t, 0)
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
	Fn4253(m, u)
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
	f7 = Fn4255(m, u)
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
	Fn4253(m, r)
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
	gj = Fn4255(m, r)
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
func Fn4335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, db, dc, dd, de, df, d, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, R, e, bO, bP, Z, N, S, aa, ab, ac, ad, H, ds int32
	var dt, du, dv, dw, dx, dy, h, dz, dA, ao, ap, c, dB, dC, bQ, bR int32
	var bS, a2, a3, dD, bT, aq, dE, dF, dG, dH, dI, T, dJ, dK, dL, dM int32
	var dN, dO, ar, as, a4, bU, bV, a5, dP, dQ, dR, dS, dT, dU, dV, at int32
	var dW, dX, O, au, U, av, dY, bW, bX, dZ, d0, d1, d2, aw, ae, ax int32
	var d3, d4, bY, d5, ay, d6, d7, bZ, b0, d8, d9, ea, eb, a6, a7, a8 int32
	var a9, ec, ed, ee, ef, eg, eh, V, ei, ej, ek, b1, el, ba, em, W int32
	var b2, en, az, aA, eo, ep, b3, eq, I, er, es, af, b4, b5, et, eu int32
	var b6, b7, ev, aB, aC, bb, i, y, J, ew, ex, ey, j, ez, z, b8 int32
	var eA, X, eB, b9, ca, cb, cc, cd, ce, aD, bc, aE, bd, aF, eC, cf int32
	var eD, cg, be, eE, bf, eF, ch, ci, cj, ck, bg, bh, cl, eG, cm, cn int32
	var co, cp, cq, A, cr, cs, B, bi, bj, ct, cu, bk, k, cv, cw, cx int32
	var cy, bl, eH, cz, cA, bm, ag, aG, aH, aI, aJ, eI, cB, eJ, eK, eL int32
	var cC, eM, bn, eN, eO, eP, bo, eQ, cD, cE, aK, aL, aM, ah, aN, bp int32
	var aO, P, aP, eR, aQ, aR, eS, eT, eU, K, eV, aS, aT, eW, eX, eY int32
	var Q, eZ, cF, aU, bq, cG, aV, cH, cI, cJ, e0, e1, cK, br, e2, e3 int32
	var cL, e4, ai, L, aj, C, D, E, Y, e5, e6, e7, F, e8, cM, e9 int32
	var ak, cN, bs, aW, aX, aY, cO, fa, fb, bt, fc, fd, bu, cP, bv, bw int32
	var cQ, cR, cS, aZ, fe, ff, a0, a1, G, bx, by, cT, bz, bA, cU, fg int32
	var cV, cW, cX, cY, cZ, c0, bB, c1, bC, bD, c2, al, am, fh, bE, fi int32
	var c3, fj, c4, fk, c5, c6, c7, bF, bG, bH, fl, c8, bI, an, bJ, bK int32
	var bL, bM, fm, c9, fn, fo, fp, fq, fr, fs, da, bN, ft, l, n, o int32
	var p, q, r, s, t, u, v, w, x, fu, fv, fw, fx, fy, fz, f int32
	var fA, fB, fC int32
	g = 0
	db = m.G1
	if db == 2 {
		goto i
	}
	R = l0
	e = l1
	bO = g
	bP = g
	Z = g
	N = g
	S = g
	aa = g
	ab = g
	ac = g
	ad = g
	H = g
j:
	ds = m.G1
	if ds == 2 {
		goto k
	}
	h = g
l:
	dz = m.G1
	if dz == 0 {
		goto m
	}
	ap = bO
	c = bP
n:
	dB = m.G1
	if dB == 0 {
		goto o
	}
	a3 = ap
p:
	dD = m.G1
	bT = 0
	if base.B2i32(dD == bT)|base.B2i32(h == bT) != 0 {
		goto q
	}
	ba = e
r:
	em = m.G1
	if em == 0 {
		bN = ba
		goto c
	}
	W = ba
	b2 = a3
s:
	en = m.G1
	if en == 0 {
		goto t
	}
	az = R
	aA = b2
u:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	I = ac
w:
	er = m.G1
	if er == 0 {
		goto x
	}
	aB = az
	aC = aA
	bb = Z
	i = aa
	y = ab
	J = ad
y:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	j = S
A:
	ez = m.G1
	if ez == 0 {
		goto B
	}
	bm = aB
	ag = W
	aG = aC
	aH = bb
	aI = N
	aJ = H
C:
	eI = m.G1
	if ag != 0 {
		goto D
	}
	cB = 1
E:
	if cB != 0 {
		goto F
	}
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	bn = bm
I:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	bo = ag
K:
	eQ = m.G1
	if eQ == 0 {
		bN = bo
		goto c
	}
	cD = bn
	cE = bo
	aK = aG
	aL = aH
	aM = aI
	ah = j
	aN = i
	bp = y
	aO = I
	P = J
	aP = aJ
L:
	eR = m.G1
	if eR == 0 {
		goto M
	}
	aQ = cD
	aR = cE
N:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	K = bp
P:
	eV = m.G1
	if eV == 0 {
		goto Q
	}
	aS = aQ
	aT = aR
R:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	Q = aO
T:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	ai = aS
	L = aT
	aj = aK
	C = aL
	D = aM
	E = aN
	Y = aP
V:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
	F = ah
X:
	e8 = m.G1
	if e8 == 0 {
		goto Y
	}
	bI = ai
	an = L
	bJ = aj
	bK = C
	bL = D
	bM = P
Z:
	fm = m.G1
	if an != 0 {
		goto aa
	}
	c9 = 1
ab:
	if c9 != 0 {
		goto ac
	}
ad:
	fp = m.G1
	if fp == 0 {
		goto ae
	}
af:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 9) != 0 {
		goto ag
	}
	da = an
ah:
	bN = da
c:
	ft = m.G1
	if ft == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 48
	df = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	do = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = dg
	e = dr
	bO = dh
	bP = di
	Z = dj
	N = dk
	S = dl
	aa = dm
	ab = dn
	ac = dp
	ad = do
	H = dq
	goto j
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = x
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = w
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 48
	m.StepsLeft = b
	return 0
k:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	h = dy
	goto l
m:
	dA = m.G0
	ao = dA - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = R
	ap = e & 1
	c = ao
	goto n
o:
	if ap != 0 {
		W = e
		b2 = ap
		goto s
	}
	dC = base.B2i32(e == 0)
	if e == 0 {
		a2 = dC
		goto d
	}
	bQ = e & 2
	if bQ != 0 {
		a2 = bQ
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = base.B2i32(bR&31 == 10)
	if bR&31 == 10 {
		cD = R
		cE = e
		aK = bS
		aL = Z
		aM = N
		ah = S
		aN = aa
		bp = ab
		aO = ac
		P = ad
		aP = H
		goto L
	}
	a2 = bS
d:
	a3 = a2
	goto p
q:
	aq = 0
	dE = m.G1
	if dE == 2 {
		goto aj
	}
	ar = R
	as = e
	a4 = 94
	bU = aq
	bV = aq
	a5 = aq
ak:
	dP = m.G1
	if dP == 2 {
		goto al
	}
	at = aq
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	au = a4
	U = bU
	av = bV
ao:
	dY = m.G1
	bW = 0
	if base.B2i32(dY == bW)|base.B2i32(at == bW) != 0 {
		goto ap
	}
aq:
	d0 = m.G1
	if d0 == 0 {
		goto ar
	}
	aw = au
	ae = av
	ax = a5
as:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(at == 1) != 0 {
		goto at
	}
	ay = aw
au:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto av
	}
	bZ = base.B2i32(ay != 10)
aw:
	if bZ != 0 {
		goto ax
	}
	b0 = 1
ay:
	if b0 != 0 {
		goto az
	}
aA:
	eb = m.G1
	if eb == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	el = m.G1
	if el == 1 {
		l = R
		n = e
		o = a3
		p = Z
		q = N
		r = S
		s = aa
		t = ab
		u = ac
		v = ad
		w = H
		x = 0
		goto a
	}
	ba = b1
	goto r
aj:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 24
	dI = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	dK = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ar = dJ
	as = dO
	a4 = dK
	bU = dL
	bV = dM
	a5 = dN
	goto ak
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = a9
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = a8
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 24
	b1 = 0
	goto e
al:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	at = dV
	goto am
an:
	dX = m.G0
	O = dX - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	au = O + 8
	U = O
	av = O + 12
	goto ao
ap:
	bX = 1
	m.StepsLeft = b - 1
	Fn7463(m, au, av, bX)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == bX {
		a6 = au
		a7 = av
		a8 = a5
		a9 = 0
		goto b
	}
	goto aq
ar:
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aw = d2
	ae = d1
	ax = U + 4
	goto as
at:
	m.StepsLeft = b - 1
	d4 = Fn10290(m, 3608, aw, ae, ax)
	a = m.M
	b = m.StepsLeft
	bY = 1
	d5 = m.G1
	if d5 == bY {
		a6 = aw
		a7 = ae
		a8 = ax
		a9 = bY
		goto b
	}
	ay = d4
	goto au
av:
	bZ = ae
	goto aw
ax:
	b0 = d6
	goto ay
az:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(at == 2) != 0 {
		goto aC
	}
aD:
	ea = m.G1
	if ea == 0 {
		goto aE
	}
	goto aA
aC:
	m.StepsLeft = b - 1
	Fn7464(m, ar, as)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		a6 = ay
		a7 = ae
		a8 = ax
		a9 = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.G0 = U + 16
	b1 = ay
	goto e
t:
	az = c + 20
	aA = c + 12
	goto u
v:
	m.StepsLeft = b - 1
	ep = Fn4333(m, az, aA)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eq = m.G1
	if eq == b3 {
		l = az
		n = W
		o = aA
		p = Z
		q = N
		r = S
		s = aa
		t = ab
		u = ac
		v = ad
		w = H
		x = b3
		goto a
	}
	I = ep
	goto w
x:
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	b5 = b4 & 16384
	if b5 == 0 {
		goto aF
	}
	b6 = af + 12
	b7 = int32(uint32(b4)>>15) & 511
aG:
	ev = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = W >> 1
	aC = ev
	bb = b5
	i = b7
	y = es
	J = b6
	goto y
aF:
	et = *(*int32)(unsafe.Add(a, uint32(af+16)))
	eu = *(*int32)(unsafe.Add(a, uint32(af+12)))
	b6 = et
	b7 = eu
	goto aG
z:
	m.StepsLeft = b - 1
	ex = Fn4236(m, aC, i, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		l = aB
		n = W
		o = aC
		p = bb
		q = N
		r = S
		s = i
		t = y
		u = I
		v = J
		w = H
		x = 2
		goto a
	}
	j = ex
	goto A
B:
	z = W >> 31
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b8&16384 != 0 {
		goto aH
	}
	eA = *(*int32)(unsafe.Add(a, uint32(j+16)))
	X = eA
aI:
	eB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eB ^ aB
	if 2 <= y {
		goto aJ
	}
	A = 1
	cr = N
	cs = H
aK:
	if i <= A {
		bl = A
		goto f
	}
	B = z ^ I
	bi = (i - A) & 7
	if bi != 0 {
		goto aL
	}
	bk = A
aM:
	if 4294967288 < uint32(A-i) {
		bl = A
		goto f
	}
	k = X + bk<<2
	cv = i - bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k+28))) = B
	*(*int32)(unsafe.Add(a, uint32(k+24))) = B
	*(*int32)(unsafe.Add(a, uint32(k+20))) = B
	*(*int32)(unsafe.Add(a, uint32(k+16))) = B
	*(*int32)(unsafe.Add(a, uint32(k+12))) = B
	cw = 8
	*(*int32)(unsafe.Add(a, uint32(k+cw))) = B
	cx = k + 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = B
	cy = cv - cw
	if cy != 0 {
		k = k + 32
		cv = cy
		goto aN
	}
	bl = cx
f:
	eH = base.B2i32(z == I)
	if z == I {
		goto aO
	}
	cz = 0
aP:
	cA = b8&-8193 | cz
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	bm = cA
	ag = eH
	aG = z
	aH = bl
	aI = cr
	aJ = cs
	goto C
aH:
	X = j + 12
	goto aI
aJ:
	b9 = 1
	ca = y - b9
	cb = 3
	cc = ca & cb
	if uint32(cb) <= uint32(y-2) {
		goto aQ
	}
	ci = H
	cj = b9
aR:
	ck = cj << 2
	bg = ck + X
	bh = J + ck
	cl = cc
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bh)))
	cm = eG ^ z
	*(*int32)(unsafe.Add(a, uint32(bg))) = cm
	cn = 4
	co = cl - 1
	if co != 0 {
		bg = bg + cn
		bh = bh + cn
		cl = co
		goto aS
	}
	cp = cm
	cq = ci
aT:
	A = y
	cr = cp
	cs = cq
	goto aK
aQ:
	cd = ca & -4
	ce = 0
	aD = ce
	bc = ce
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aD + X
	bd = 4
	aF = aD + J
	eC = *(*int32)(unsafe.Add(a, uint32(aF+bd)))
	*(*int32)(unsafe.Add(a, uint32(aE+bd))) = eC ^ z
	cf = 8
	eD = *(*int32)(unsafe.Add(a, uint32(aF+cf)))
	*(*int32)(unsafe.Add(a, uint32(aE+cf))) = eD ^ z
	cg = 12
	be = aE + cg
	eE = *(*int32)(unsafe.Add(a, uint32(aF+cg)))
	*(*int32)(unsafe.Add(a, uint32(be))) = eE ^ z
	bf = 16
	eF = *(*int32)(unsafe.Add(a, uint32(aF+bf)))
	*(*int32)(unsafe.Add(a, uint32(aE+bf))) = eF ^ z
	ch = bc + bd
	if ch != cd {
		aD = aD + bf
		bc = ch
		goto aU
	}
	if cc == 0 {
		cp = cd
		cq = be
		goto aT
	}
	ci = be
	cj = bc + 5
	goto aR
aL:
	bj = X + A<<2
	ct = bi
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	cu = ct - 1
	if cu != 0 {
		bj = bj + 4
		ct = cu
		goto aV
	}
	bk = A + bi
	goto aM
aO:
	cz = 8192
	goto aP
D:
	cB = eI
	goto E
F:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 3) != 0 {
		goto aW
	}
aX:
	goto G
aW:
	m.StepsLeft = b - 1
	Fn4253(m, j)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		l = bm
		n = ag
		o = aG
		p = aH
		q = aI
		r = j
		s = i
		t = y
		u = I
		v = J
		w = aJ
		x = 3
		goto a
	}
	goto aX
H:
	cC = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cC
	eM = *(*int32)(unsafe.Add(a, uint32(cC)))
	bn = eM
	goto I
J:
	m.StepsLeft = b - 1
	eO = Fn4255(m, j)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		l = bn
		n = ag
		o = aG
		p = aH
		q = aI
		r = j
		s = i
		t = y
		u = I
		v = J
		w = aJ
		x = 4
		goto a
	}
	bo = eO
	goto K
M:
	aQ = c + 20
	aR = c + 12
	goto N
O:
	m.StepsLeft = b - 1
	eT = Fn4333(m, aQ, aR)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		l = aQ
		n = aR
		o = aK
		p = aL
		q = aM
		r = ah
		s = aN
		t = bp
		u = aO
		v = P
		w = aP
		x = 5
		goto a
	}
	K = eT
	goto P
Q:
	aS = c + 16
	aT = c + 28
	goto R
S:
	m.StepsLeft = b - 1
	eX = Fn4333(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		l = aS
		n = aT
		o = aK
		p = aL
		q = aM
		r = ah
		s = aN
		t = K
		u = aO
		v = P
		w = aP
		x = 6
		goto a
	}
	Q = eX
	goto T
U:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aU <= bq {
		goto aY
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cF
	aV = cG
	cH = bq
	cI = aU
	cJ = Q
aZ:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if e0&64 != 0 {
		goto a0
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	cK = e1
a1:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	if e2&64 != 0 {
		goto a2
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(br+16)))
	cL = e3
a3:
	e4 = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = e4
	L = cJ
	aj = aU
	C = cL
	D = cH
	E = cI
	Y = cK
	goto V
aY:
	aV = cF
	cH = aU
	cI = bq
	cJ = K
	goto aZ
a0:
	cK = aV + 12
	goto a1
a2:
	cL = br + 12
	goto a3
W:
	m.StepsLeft = b - 1
	e6 = Fn4236(m, ai, E, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		l = ai
		n = L
		o = aj
		p = C
		q = D
		r = ah
		s = E
		t = K
		u = Q
		v = P
		w = Y
		x = 7
		goto a
	}
	F = e6
	goto X
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if cM&16384 != 0 {
		goto a4
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ak = e9
a5:
	if D <= 0 {
		goto a6
	}
	cN = 0
	if D != 1 {
		goto a7
	}
	cQ = aj
	cR = cN
	cS = P
a8:
	aZ = cR << 2
	fe = *(*int32)(unsafe.Add(a, uint32(aZ+Y)))
	ff = *(*int32)(unsafe.Add(a, uint32(aZ+C)))
	*(*int32)(unsafe.Add(a, uint32(ak+aZ))) = fe ^ ff
	a0 = aZ
	a1 = cQ
	G = D
	bx = cS
g:
	if E <= G {
		bF = a0
		bG = a1
		bH = C
		goto h
	}
	by = (E - G) & 3
	if by != 0 {
		goto a9
	}
	cZ = a0
	c0 = a1
	bB = G
ba:
	if 4294967292 < uint32(G-E) {
		bF = cZ
		bG = c0
		bH = C
		goto h
	}
	c1 = bB << 2
	bC = ak
	bD = C
	c2 = E - bB
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bC + c1
	am = c1 + bD
	fh = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fh ^ L
	bE = 4
	fi = *(*int32)(unsafe.Add(a, uint32(am+bE)))
	*(*int32)(unsafe.Add(a, uint32(al+bE))) = fi ^ L
	c3 = 8
	fj = *(*int32)(unsafe.Add(a, uint32(am+c3)))
	*(*int32)(unsafe.Add(a, uint32(al+c3))) = fj ^ L
	c4 = 12
	fk = *(*int32)(unsafe.Add(a, uint32(am+c4)))
	*(*int32)(unsafe.Add(a, uint32(al+c4))) = fk ^ L
	c5 = 16
	c6 = bD + c5
	c7 = c2 - bE
	if c7 != 0 {
		bC = bC + c5
		bD = c6
		c2 = c7
		goto bb
	}
	bF = al
	bG = am
	bH = c6
h:
	fl = base.B2i32(K == Q)
	if K == Q {
		goto bc
	}
	c8 = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = cM&-8193 | c8
	bI = bF
	an = fl
	bJ = bG
	bK = bH
	bL = G
	bM = bx
	goto Z
a4:
	ak = F + 12
	goto a5
a6:
	a0 = ai
	a1 = aj
	G = 0
	bx = P
	goto g
a7:
	bs = D & 2147483646
	aW = ak
	aX = C
	aY = Y
	cO = cN
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aX)))
	fb = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa ^ fb
	bt = 4
	fc = *(*int32)(unsafe.Add(a, uint32(aX+bt)))
	fd = *(*int32)(unsafe.Add(a, uint32(aY+bt)))
	*(*int32)(unsafe.Add(a, uint32(aW+bt))) = fc ^ fd
	bu = 8
	cP = aW + bu
	bv = aX + bu
	bw = cO + 2
	if bs != bw {
		aW = cP
		aX = bv
		aY = aY + bu
		cO = bw
		goto be
	}
	if D&1 == 0 {
		a0 = cP
		a1 = bv
		G = D
		bx = bs
		goto g
	}
	cQ = bv
	cR = bw
	cS = bs
	goto a8
a9:
	cT = G << 2
	bz = C + cT
	bA = ak + cT
	cU = by
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = fg ^ L
	cV = 4
	cW = bz + cV
	cX = bA + cV
	cY = cU - 1
	if cY != 0 {
		bz = cW
		bA = cX
		cU = cY
		goto bf
	}
	cZ = cW
	c0 = cX
	bB = by + G
	goto ba
bc:
	c8 = 8192
	goto bd
aa:
	c9 = fm
	goto ab
ac:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 8) != 0 {
		goto bg
	}
bh:
	goto ad
bg:
	m.StepsLeft = b - 1
	Fn4253(m, F)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		l = bI
		n = an
		o = bJ
		p = bK
		q = bL
		r = F
		s = E
		t = K
		u = Q
		v = bM
		w = Y
		x = 8
		goto a
	}
	goto bh
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	goto af
ag:
	m.StepsLeft = b - 1
	fr = Fn4255(m, F)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		l = bI
		n = an
		o = bJ
		p = bK
		q = bL
		r = F
		s = E
		t = K
		u = Q
		v = bM
		w = Y
		x = 9
		goto a
	}
	da = fr
	goto ah
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return bN
}
func Fn4737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dz = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dz
	gE = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	m.StepsLeft = b - 1
	gF = Fn10862(m, gE)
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
	gZ = Fn10881(m, a2, b8, b9)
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
	Fn5273(m, cb)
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
	dY = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = dY
	hl = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	m.StepsLeft = b - 1
	hm = Fn10862(m, hl)
	a = m.M
	b = m.StepsLeft
	m.G0 = ce + dX
	if hm == 0 {
		a4 = e + 8
		goto Q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = 2303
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
	hp = Fn10050(m, a4)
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
		hs = Fn10035(m, aa)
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
	d6 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = d6
	hw = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	m.StepsLeft = b - 1
	hx = Fn10862(m, hw)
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
	aI = 25289323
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
	hT = Fn11057(m)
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
	hX = Fn11179(m, a7)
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
	h2 = Fn5107(m, 0, a8, a9, aI, at)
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
	h5 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cm
	h6 = *(*int32)(unsafe.Add(a, _consts[76]))
	cn = h5
	co = h6
	cp = ab + 12
	goto bZ
b0:
	ed = 1
	m.StepsLeft = b - 1
	h8 = Fn11034(m, cn, co, ed, cp)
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
	io = Fn10050(m, ba)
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
	is = Fn10035(m, ai)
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
	bc = 2304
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
	cy = 2304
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
	iS = Fn10906(m, aK, cA, es)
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
	jd = Fn10017(m, z)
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
	jj = *(*int32)(unsafe.Add(a, _consts[5]))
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
	jC = Fn10906(m, aO, cG, eK)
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
	eQ = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eQ
	cN = eQ
	cO = cM
	goto cG
cH:
	m.StepsLeft = b - 1
	kd = Fn10928(m, cN, cK, cL, bo)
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
	kM = Fn7502(m, bs, cS)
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
	lj = *(*int32)(unsafe.Add(a, _consts[5]))
	by = lj
	bz = fd ^ aS - fd
	goto c0
c1:
	cX = 1
	m.StepsLeft = b - 1
	ll = Fn4236(m, by, cX, cX)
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
	lD = Fn4310(m, bA, K)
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
	lY = Fn7502(m, bC, c7)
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
	mB = Fn10948(m, bI, c8, c9, da, fA)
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
	m6 = Fn10881(m, bS, dd, de)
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
	Fn5273(m, dg)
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
	fR = 2303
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
	nH = Fn5665(m, fV, 20506, 16)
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
	oi = Fn8127(m, aY, do, f0, -1)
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
	f1 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+28)) = f1
	du = aZ + 8
	dv = f1
	goto dW
dX:
	m.StepsLeft = b - 1
	om = Fn11122(m, 5071, du, dt, dv)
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
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, hY, hZ, h0, h1, h2, C, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, w, eO, F, aw, eP, ax, ay, ad, t, u, v, ie, ig, ih int32
	var ii, ij, ik, il, f, im, in, eQ, bo, c, io, eR, eS, ip, eT, eU int32
	var dh, bp, y, iq, az, eV, di, dj, dk, ir, eW, is, it, eX, eY, iu int32
	var eZ, iv, dl, e0, aA, bq, iw, e1, dm, ix, e2, e3, dn, d, e, iy int32
	var br, e4, aB, aC, iz, bs, iA, iB, iC, iD, iE, bt, iF, iG, iH, iI int32
	var bu, e5, e6, e7, iJ, iK, iL, iM, iN, iO, iP, do, iQ, iR, dp, bv int32
	var bw, dq, iS, e8, iT, iU, bx, iV, iW, e9, fa, iX, iY, fb, iZ, fc int32
	var fd, i0, fe, ff, i1, i2, i3, i4, i5, i6, by, i7, i8, i9, fg, fh int32
	var ja, bz, jb, jc, bA, jd, je, jf, jg, jh, aD, ji, jj, jk, jl, jm int32
	var dr, bB, fi, ds, fj, jn, jo, jp, jq, jr, js, jt, dt, ju, fk, du int32
	var dv, dw, jv, fl, jw, jx, ae, jy, fm, jz, jA, fn, dx, jB, fo, jC int32
	var jD, fp, fq, fr, jE, jF, jG, jH, jI, jJ, aE, jK, jL, jM, fs, jN int32
	var dy, jO, bC, x, L, jP, jQ, af, ft, jR, bD, jS, jT, jU, jV, jW int32
	var bE, jX, jY, jZ, j0, bF, fu, fv, fw, j1, j2, j3, j4, j5, j6, j7 int32
	var dz, j8, j9, dA, bG, bH, dB, ka, fx, kb, kc, bI, kd, ke, fy, fz int32
	var kf, kg, fA, kh, fB, fC, ki, fD, fE, kj, kk, kl, km, kn, ko, bJ int32
	var kp, kq, kr, fF, ks, dC, kt, bK, ku, bL, kv, kw, kx, ky, kz, aF int32
	var kA, kB, kC, kD, kE, dD, bM, fG, dE, fH, kF, kG, kH, kI, kJ, kK int32
	var kL, dF, kM, fI, dG, dH, dI, kN, fJ, kO, kP, ag, kQ, fK, kR, kS int32
	var fL, dJ, kT, fM, kU, kV, fN, fO, fP, kW, kX, kY, kZ, k0, k1, aG int32
	var k2, k3, k4, fQ, k5, dK, k6, dL, k7, k8, V, k9, la, fR, fS, lb int32
	var fT, fU, dM, N, O, lc, aH, fV, dN, dO, dP, ld, le, lf, fW, W int32
	var lg, fX, lh, ah, li, ai, fY, aI, bN, lj, fZ, dQ, lk, f0, f1, aJ int32
	var aj, ll, f2, lm, dR, ln, lo, lp, lq, lr, dS, ls, lt, lu, bO, bP int32
	var aK, lv, lw, lx, ly, lz, lA, lB, S, lC, f3, dT, lD, lE, bQ, lF int32
	var lG, f4, lH, z, lI, lJ, aL, lK, f5, lL, lM, lN, f6, ak, lO, lP int32
	var dU, lQ, f7, f8, bR, lR, lS, lT, bS, lU, aM, dV, lV, lW, lX, aN int32
	var lY, lZ, dW, l3, l4, l5, dX, l6, f9, ga, gb, l7, l8, l9, gc, bT int32
	var ma, X, Y, Z, aa, mb, mc, md, me, mf, mg, dY, mh, mi, mj, gd int32
	var mk, dZ, ml, bU, mm, bV, mn, mo, mp, mq, mr, bW, ms, mt, mu, mv int32
	var bX, ge, gf, gg, mw, mx, my, mz, mA, mB, mC, d0, mD, mE, d1, bY int32
	var bZ, d2, mF, gh, mG, mH, b0, mI, mJ, gi, gj, mK, mL, gk, mM, gl int32
	var gm, mN, gn, gp, mO, mP, mQ, mR, mS, mT, b1, mU, mV, mW, gq, mX int32
	var b2, mY, b3, mZ, b4, m0, m1, m2, m3, m4, aO, m5, m6, m7, m8, m9 int32
	var d3, b5, gr, d4, gs, na, nb, nc, nd, ne, nf, ng, d5, nh, gt, d6 int32
	var d7, d8, ni, gu, nj, nk, al, nl, gv, nm, nn, gw, d9, no, gx, np int32
	var nq, gy, gz, gA, nr, ns, nt, nu, nv, nw, aP, nx, ny, nz, gB, nA int32
	var gC, gD, gE, nB, gF, B, D, b6, A, gG, gH, gI, ab, nC, gJ, b7 int32
	var gK, ea, nD, eb, gL, b8, am, an, ec, nE, b9, nF, nG, nH, nI, nJ int32
	var aQ, nK, nL, nM, nN, nO, ed, ca, gM, ee, gN, nP, nQ, nR, nS, nT int32
	var nU, nV, ef, nW, gO, eg, eh, ei, nX, gP, nY, nZ, ao, n0, gQ, n1 int32
	var n2, gR, ej, n3, gS, n4, n5, gT, gU, gV, n6, n7, n8, n9, oa, ob int32
	var aR, oc, od, oe, gW, of, G, og, ek, oh, oi, gX, T, oj, gY, gZ int32
	var cb, el, cc, cd, ok, ce, em, en, ol, om, on, g0, oo, g1, op, eo int32
	var ep, oq, g2, or, g3, os, ot, cf, aS, ap, aq, ou, ov, ow, ox, oy int32
	var oz, cg, oA, oB, oC, oD, H, eq, aT, er, oE, oF, oG, oH, oI, oJ int32
	var oK, aU, oL, oM, oN, oO, g4, aV, oP, g5, g6, oQ, oR, oS, oT, g7 int32
	var oU, g8, es, oV, oW, oX, et, oY, ch, oZ, o0, o1, ci, cj, o2, o3 int32
	var o4, o5, o6, o7, ck, o8, o9, pa, g9, pb, aW, pc, ha, pd, pe, eu int32
	var pf, I, hb, ev, ar, cl, P, Q, R, pg, ph, cm, pi, pj, pk, pl int32
	var pm, pn, hc, po, pp, cn, ew, pq, pr, ps, pt, pu, pv, pw, px, hd int32
	var py, pz, he, pA, pB, pC, pD, pE, pF, pG, hf, pH, pI, pJ, hg, pK int32
	var co, pL, hh, pM, hi, cp, cq, pN, cr, pO, pP, pQ, pR, pS, cs, pT int32
	var pU, pV, pW, ct, hj, hk, hl, pX, pY, pZ, p0, p1, p2, p3, ex, p4 int32
	var p5, ey, cu, cv, ez, p6, hm, p7, p8, cw, p9, qa, hn, ho, qb, qc int32
	var hp, qd, hq, hr, qe, hs, ht, qf, qg, qh, qi, qj, qk, cx, ql, qm int32
	var qn, hu, qo, U, qp, cy, qq, cz, qr, qs, qt, qu, qv, aX, qw, qx int32
	var qy, qz, qA, eA, cA, hv, eB, hw, qB, qC, qD, qE, qF, qG, qH, eC int32
	var qI, hx, eD, eE, eF, qJ, hy, qK, qL, as, qM, hz, qN, qO, hA, eG int32
	var qP, hB, qQ, qR, hC, hD, hE, qS, qT, qU, qV, qW, qX, aY, qY, qZ int32
	var q0, hF, q1, ac, q2, q3, cB, q4, q5, q6, q7, q8, q9, hG, ra, rb int32
	var cC, eH, rc, rd, re, rf, rg, rh, ri, rj, hH, rk, rl, hI, rm, rn int32
	var ro, rp, rq, rr, rs, hJ, rt, ru, rv, hK, rw, at, rx, ry, cD, rz int32
	var rA, rB, rC, rD, rE, hL, rF, rG, cE, eI, rH, rI, rJ, rK, rL, rM int32
	var rN, rO, hM, rP, rQ, hN, rR, rS, rT, rU, rV, rW, rX, hO, rY, rZ int32
	var r0, hP, r1, cF, r2, r3, r4, aZ, a0, r5, r6, r7, r8, r9, sa, cG int32
	var sb, sc, sd, se, J, eJ, a1, eK, sf, sg, sh, si, sj, sk, sl, a2 int32
	var sm, sn, so, sp, hQ, a3, sq, hR, hS, sr, ss, st, su, hT, sv, hU int32
	var eL, sw, sx, sy, eM, sz, cH, sA, sB, sC, cI, cJ, sD, sE, sF, sG int32
	var sH, sI, cK, sJ, sK, sL, hV, sM, cL, sN, hW, sO, sP, hX, a4, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, sQ, au, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, sR, sS, sT, be, av, bf, bg, bh, bi, bj, bk, bl, bm, sU int32
	var sV, sW, eN, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, sX, sY int32
	var c5, sZ, s0, s1, bn, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var s2, s3, s4, g, h, i, j, k, l, n, o, p, q, r, s, s5 int32
	var s6, s7, s8, s9, ta, E, tb, tc, td int32
	_, _ = oQ, sr
	K = 0
	hY = m.G1
	if hY == 2 {
		goto O
	}
	w = l0
	eO = l1
	F = l2
	aw = K
	eP = K
	ax = K
	ay = K
	ad = K
	t = K
	u = K
	v = K
P:
	ie = m.G1
	if ie == 2 {
		goto Q
	}
	f = K
R:
	im = m.G1
	if im == 0 {
		goto S
	}
	bo = eO
	c = eP
T:
	io = m.G1
	if io == 0 {
		goto U
	}
	dh = bo
	bp = aw
	y = ay
V:
	iq = m.G1
	if iq == 0 {
		goto W
	}
	dj = dh
	dk = ax
X:
	ir = m.G1
	eW = 0
	if base.B2i32(ir == eW)|base.B2i32(f == eW) != 0 {
		goto Y
	}
Z:
	it = m.G1
	if it == 0 {
		goto aa
	}
	eX = dj
	eY = dk
ab:
	iu = m.G1
	if iu == 0 {
		goto ac
	}
	dn = eX
	d = bp
	e = ad
ad:
	iy = m.G1
	if iy|dn == 0 {
		goto ae
	}
	aB = dn
	aC = eY
af:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	bz = w
ah:
	jb = m.G1
	if jb == 0 {
		goto ai
	}
aj:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 2) != 0 {
		goto ak
	}
	dy = bz
al:
	jO = m.G1
	if jO == 0 {
		a4 = dy
		cM = aB
		cN = F
		cO = d
		cP = aC
		cQ = y
		cR = t
		cS = u
		cT = v
		goto g
	}
	bC = dy
	x = aB
	L = aC
am:
	jP = m.G1
	jQ = m.G1
	if jQ != 0 {
		goto an
	}
	af = base.B2i32(F == 0)
ao:
	if af != 0 {
		goto ap
	}
	ft = 1
aq:
	if ft != 0 {
		goto ar
	}
	dL = bC
as:
	k7 = m.G1
	if k7 == 0 {
		goto at
	}
	V = af
au:
	k9 = m.G1
	if k9 == 0 {
		goto av
	}
	dM = dL
	N = V
	O = y
aw:
	lc = m.G1
	if lc == 0 {
		goto ax
	}
	dO = dM
	dP = L
ay:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
aA:
	lf = m.G1
	if lf == 0 {
		goto aB
	}
	fW = dO
	W = dP
aC:
	lg = m.G1
	if lg == 0 {
		goto aD
	}
	aJ = fW
	aj = x
aE:
	ll = m.G1
	if aj != 0 {
		goto aF
	}
	f2 = 1
aG:
	if f2 != 0 {
		goto aH
	}
	bU = aJ
aI:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(f == 7) != 0 {
		goto aJ
	}
	b2 = aj
aK:
	mY = m.G1
	if mY == 0 {
		goto aL
	}
	b3 = bU
aM:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(f == 8) != 0 {
		goto aN
	}
	gC = b3
aO:
	gD = gC
	gE = b2
aP:
	nB = m.G1
	if nB == 0 {
		goto aQ
	}
	gF = gE
	B = O
	D = v
aR:
	b6 = gD
	A = gF
	gG = N
	gH = W
	gI = t
	ab = u
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = m.G1
	if nC == 0 {
		goto aT
	}
	b8 = b6
	am = gG
	an = gH
	ec = gI
aU:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(f == 9) != 0 {
		goto aV
	}
	G = ec
aW:
	og = m.G1
	if og == 0 {
		goto aX
	}
	cb = b8
	el = am
	cc = an
	cd = ab
aY:
	ok = m.G1
	if ok == 0 {
		goto aZ
	}
	en = el
a0:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(f == 10) != 0 {
		goto a1
	}
a2:
	on = m.G1
	if on == 0 {
		goto a3
	}
	g0 = en
a4:
	oo = m.G1
	if oo == 0 {
		goto a5
	}
	cf = cb
	aS = g0
	ap = cc
	aq = cd
a6:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(f == 11) != 0 {
		goto a7
	}
	aW = cf
a8:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(f == 12) != 0 {
		goto a9
	}
	eu = aS
ba:
	pf = m.G1
	if pf == 0 {
		goto bb
	}
	I = aW
	hb = A
	ev = eu
	ar = ap
	cl = B
	P = G
	Q = aq
	R = D
bc:
	pg = m.G1
	if pg == 0 {
		goto bd
	}
	cm = hb
be:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(f == 13) != 0 {
		goto bf
	}
	co = cm
bg:
	pL = m.G1
	if pL == 0 {
		goto bh
	}
	cp = co
	cq = ev
bi:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(f == 14) != 0 {
		goto bj
	}
	U = cl
bk:
	qp = m.G1
	if qp == 0 {
		goto bl
	}
	cy = cp
bm:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(f == 15) != 0 {
		goto bn
	}
	ac = cy
bo:
	q2 = m.G1
	if q2 == 0 {
		goto bp
	}
	cB = cq
bq:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(f == 16) != 0 {
		goto br
	}
	at = cB
bs:
	rx = m.G1
	if rx == 0 {
		goto bt
	}
	cD = ar
bu:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(f == 17) != 0 {
		goto bv
	}
	cF = I
bw:
	r2 = m.G1
	if r2 == 0 {
		goto bx
	}
	aZ = d
	a0 = cD
by:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(f == 18) != 0 {
		goto bz
	}
	cL = cF
bA:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(f == 19) != 0 {
		goto bB
	}
	hX = ac
bC:
	a4 = cL
	cM = hX
	cN = at
	cO = aZ
	cP = a0
	cQ = U
	cR = P
	cS = Q
	cT = R
g:
	sQ = m.G1
	if sQ == 0 {
		goto bD
	}
	au = a4
	a5 = cM
	a6 = cN
	a7 = cO
	a8 = cP
	a9 = cQ
	ba = e
	bb = cR
	bc = cS
	bd = cT
h:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(f == 20) != 0 {
		goto bE
	}
bF:
	sT = m.G1
	if sT == 0 {
		goto bG
	}
	be = au
	av = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
i:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(f == 21) != 0 {
		goto bH
	}
bI:
	sW = m.G1
	if sW == 0 {
		goto bJ
	}
	eN = be
	cU = av
	cV = bf
	cW = f
	cX = bg
	cY = c
	cZ = bh
	c0 = bi
	c1 = bj
	c2 = bk
	c3 = bl
	c4 = bm
l:
	sX = m.G1
	if sX == 0 {
		goto bK
	}
	c5 = eN
bL:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(cW == 22) != 0 {
		goto bM
	}
bN:
	s1 = m.G1
	if s1 == 0 {
		goto bO
	}
	bn = c5
	c6 = cU
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	dg = c4
j:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(c8 == 23) != 0 {
		goto bP
	}
bQ:
	s4 = m.G1
	if s4 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 44
	h2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(C)))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(C)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(C)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(C)+40))
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	w = h3
	eO = id
	F = h4
	aw = h5
	eP = h6
	ax = h7
	ay = h8
	ad = h9
	t = ia
	u = ib
	v = ic
	goto P
a:
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 4
	ta = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = r
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 44
	m.StepsLeft = b
	return 0
Q:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	f = il
	goto R
S:
	in = m.G0
	eQ = in - 80
	m.G0 = eQ
	bo = base.B2i32(w == 0)
	c = eQ
	goto T
U:
	if bo != 0 {
		au = w
		a5 = bo
		a6 = F
		a7 = aw
		a8 = ax
		a9 = ay
		ba = ad
		bb = t
		bc = u
		bd = v
		goto h
	}
	eR = w & 3
	if eR != 0 {
		au = w
		a5 = eR
		a6 = F
		a7 = aw
		a8 = ax
		a9 = ay
		ba = ad
		bb = t
		bc = u
		bd = v
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w)))
	ip = base.B2i32(eS&31 != 12)
	if eS&31 != 12 {
		au = w
		a5 = ip
		a6 = F
		a7 = aw
		a8 = ax
		a9 = ay
		ba = ad
		bb = t
		bc = u
		bd = v
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(w+16)))
	eU = eT & -2
	dh = eU
	bp = eU
	y = eT
	goto V
W:
	az = dh
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = base.B2i32(az == 27759072)
	if az == 27759072 {
		eX = az
		eY = eV
		goto ab
	}
	di = *(*int32)(unsafe.Add(a, uint32(az+52)))
	if di != 0 {
		az = di
		goto bS
	}
	dj = di
	dk = eV
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5139(m, bp, 27759072)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		g = w
		h = dj
		i = F
		j = bp
		k = c
		l = dk
		n = y
		o = ad
		p = t
		q = u
		r = v
		s = 0
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eZ = w + 20
	if y&1 == 0 {
		goto bT
	}
	dl = eZ
bU:
	if w == 0 {
		goto m
	}
	if w&3 != 0 {
		goto m
	}
	aA = w + 4
c:
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bq == 0 {
		goto bV
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if iw&8220 != 0 {
		goto bW
	}
	e2 = bq
bX:
	e3 = e2
bY:
	dn = base.B2i32(dl == 0)
	d = dl
	e = e3
	goto ad
bT:
	iv = *(*int32)(unsafe.Add(a, uint32(eZ)))
	dl = iv
	goto bU
m:
	switch w {
	case 0:
		aA = 28518452
		goto c
	default:
	case 2:
		goto bZ
	case 6:
		goto b0
	}
	if w&1 != 0 {
		goto b1
	}
	e0 = 28520028
b2:
	aA = e0
	goto c
b0:
	aA = 28518448
	goto c
bZ:
	aA = 28518444
	goto c
b1:
	e0 = 28518380
	goto b2
bV:
	e3 = 0
	goto bY
bW:
	e1 = bq
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e1+20)))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	if ix&8220 != 0 {
		e1 = dm
		goto b3
	}
	e2 = dm
	goto bX
ae:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	e4 = base.B2i32(br != 10)
	if br != 10 {
		bC = w
		x = br
		L = e4
		goto am
	}
	aB = br
	aC = e4
	goto af
ag:
	bs = 0
	iA = m.G1
	if iA == 2 {
		goto b4
	}
	bu = e
	e5 = bs
	e6 = bs
	e7 = bs
b5:
	iJ = m.G1
	if iJ == 2 {
		goto b6
	}
	do = bs
b7:
	iQ = m.G1
	if iQ == 0 {
		goto b8
	}
	bv = e5
	bw = e6
	dq = e7
b9:
	iS = m.G1
	e8 = 0
	if base.B2i32(iS == e8)|base.B2i32(do == e8) != 0 {
		goto ca
	}
	bx = bu
cb:
	iV = m.G1
	iW = m.G1
	if iW != 0 {
		goto cc
	}
	e9 = base.B2i32(bx == 2)
cd:
	if e9 != 0 {
		goto ce
	}
	fa = 1
cf:
	if fa != 0 {
		goto cg
	}
	fd = bv
ch:
	i0 = m.G1
	if i0 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fh = 1
	ja = m.G1
	if ja == fh {
		g = w
		h = aB
		i = F
		j = d
		k = c
		l = aC
		n = y
		o = e
		p = t
		q = u
		r = v
		s = fh
		goto a
	}
	bz = fg
	goto ah
b4:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 16
	iE = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bt)))
	iG = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = iF
	e5 = iH
	e6 = iI
	e7 = iG
	goto b5
o:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = ff
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(by))) = fe
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = bv
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 16
	fg = 0
	goto n
b6:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	do = iP
	goto b7
b8:
	iR = m.G0
	dp = iR - 16
	m.G0 = dp
	bv = 2
	bw = dp + 15
	dq = dp
	goto b9
ca:
	m.StepsLeft = b - 1
	iT = Fn10640(m, bu, bw, 4972)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		fe = bu
		ff = 0
		goto o
	}
	bx = iT
	goto cb
cc:
	e9 = bw
	goto cd
ce:
	fa = iV
	goto cf
cg:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(do == 1) != 0 {
		goto cj
	}
	fc = bv
ck:
	fd = fc
	goto ch
cj:
	m.StepsLeft = b - 1
	iY = Fn9594(m, bx)
	a = m.M
	b = m.StepsLeft
	fb = 1
	iZ = m.G1
	if iZ == fb {
		fe = bx
		ff = fb
		goto o
	}
	fc = iY
	goto ck
ci:
	m.G0 = dq + 16
	fg = fd
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	goto aj
ak:
	bA = 0
	jd = m.G1
	if jd == 2 {
		goto cl
	}
	dr = 25332185
	bB = c
	fi = bA
	ds = bA
	fj = bA
cm:
	jn = m.G1
	if jn == 2 {
		goto cn
	}
	dt = bA
co:
	ju = m.G1
	if ju == 0 {
		goto cp
	}
	dv = fi
	dw = fj
cq:
	jv = m.G1
	fl = 0
	if base.B2i32(jv == fl)|base.B2i32(dt == fl) != 0 {
		goto cr
	}
	ae = dv
cs:
	jy = m.G1
	if jy == 0 {
		goto ct
	}
	dx = ds
cu:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(dt == 1) != 0 {
		goto cv
	}
cw:
	jD = m.G1
	if jD == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jN = m.G1
	if jN == 1 {
		g = bz
		h = aB
		i = F
		j = d
		k = c
		l = aC
		n = y
		o = e
		p = t
		q = u
		r = v
		s = 2
		goto a
	}
	dy = fs
	goto al
cl:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 20
	jh = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(aD)))
	jj = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dr = ji
	bB = jm
	fi = jj
	ds = jk
	fj = jl
	goto cm
q:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = fr
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dr
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dw
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 20
	fs = 0
	goto p
cn:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	dt = jt
	goto co
cp:
	fk = m.G0
	du = fk - 16
	m.G0 = du
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = bB
	dv = fk
	dw = du
	goto cq
cr:
	m.StepsLeft = b - 1
	jw = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		fp = dv
		fq = ds
		fr = 0
		goto q
	}
	ae = jw
	goto cs
ct:
	fm = ae + 16
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if jz&32 != 0 {
		goto cy
	}
	fn = fm
cz:
	dx = fn
	goto cu
cy:
	jA = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = jA
	goto cz
cv:
	m.StepsLeft = b - 1
	Fn9443(m, ae, dx, dr, bB)
	a = m.M
	b = m.StepsLeft
	fo = 1
	jC = m.G1
	if jC == fo {
		fp = ae
		fq = dx
		fr = fo
		goto q
	}
	goto cw
cx:
	m.G0 = dw + 16
	fs = ae
	goto p
an:
	af = F
	goto ao
ap:
	ft = jP
	goto aq
ar:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 3) != 0 {
		goto cA
	}
	dC = bC
cB:
	kt = m.G1
	if kt == 0 {
		goto cC
	}
	bK = dC
cD:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(f == 4) != 0 {
		goto cE
	}
	dK = bK
cF:
	k6 = m.G1
	if k6 == 0 {
		a4 = dK
		cM = x
		cN = af
		cO = d
		cP = L
		cQ = y
		cR = t
		cS = u
		cT = v
		goto g
	}
	dL = dK
	goto as
cA:
	bD = 0
	jS = m.G1
	if jS == 2 {
		goto cG
	}
	bF = e
	fu = bD
	fv = bD
	fw = bD
cH:
	j1 = m.G1
	if j1 == 2 {
		goto cI
	}
	dz = bD
cJ:
	j8 = m.G1
	if j8 == 0 {
		goto cK
	}
	bG = fu
	bH = fv
	dB = fw
cL:
	ka = m.G1
	fx = 0
	if base.B2i32(ka == fx)|base.B2i32(dz == fx) != 0 {
		goto cM
	}
	bI = bF
cN:
	kd = m.G1
	ke = m.G1
	if ke != 0 {
		goto cO
	}
	fy = base.B2i32(bI == 2)
cP:
	if fy != 0 {
		goto cQ
	}
	fz = 1
cR:
	if fz != 0 {
		goto cS
	}
	fC = bG
cT:
	ki = m.G1
	if ki == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ks = m.G1
	if ks == 1 {
		g = bC
		h = x
		i = af
		j = d
		k = c
		l = L
		n = y
		o = e
		p = t
		q = u
		r = v
		s = 3
		goto a
	}
	dC = fF
	goto cB
cG:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 16
	jW = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(bE)))
	jY = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = jX
	fu = jZ
	fv = j0
	fw = jY
	goto cH
s:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = fE
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fD
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bG
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 16
	fF = 0
	goto r
cI:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	dz = j7
	goto cJ
cK:
	j9 = m.G0
	dA = j9 - 16
	m.G0 = dA
	bG = 2
	bH = dA + 15
	dB = dA
	goto cL
cM:
	m.StepsLeft = b - 1
	kb = Fn10640(m, bF, bH, 4972)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		fD = bF
		fE = 0
		goto s
	}
	bI = kb
	goto cN
cO:
	fy = bH
	goto cP
cQ:
	fz = kd
	goto cR
cS:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(dz == 1) != 0 {
		goto cV
	}
	fB = bG
cW:
	fC = fB
	goto cT
cV:
	m.StepsLeft = b - 1
	kg = Fn9594(m, bI)
	a = m.M
	b = m.StepsLeft
	fA = 1
	kh = m.G1
	if kh == fA {
		fD = bI
		fE = fA
		goto s
	}
	fB = kg
	goto cW
cU:
	m.G0 = dB + 16
	fF = fC
	goto r
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dC
	bK = c - -64
	goto cD
cE:
	bL = 0
	kv = m.G1
	if kv == 2 {
		goto cX
	}
	dD = 25332482
	bM = bK
	fG = bL
	dE = bL
	fH = bL
cY:
	kF = m.G1
	if kF == 2 {
		goto cZ
	}
	dF = bL
c0:
	kM = m.G1
	if kM == 0 {
		goto c1
	}
	dH = fG
	dI = fH
c2:
	kN = m.G1
	fJ = 0
	if base.B2i32(kN == fJ)|base.B2i32(dF == fJ) != 0 {
		goto c3
	}
	ag = dH
c4:
	kQ = m.G1
	if kQ == 0 {
		goto c5
	}
	dJ = dE
c6:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(dF == 1) != 0 {
		goto c7
	}
c8:
	kV = m.G1
	if kV == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k5 = m.G1
	if k5 == 1 {
		g = bK
		h = x
		i = af
		j = d
		k = c
		l = L
		n = y
		o = e
		p = t
		q = u
		r = v
		s = 4
		goto a
	}
	dK = fQ
	goto cF
cX:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 20
	kz = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(aF)))
	kB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dD = kA
	bM = kE
	fG = kB
	dE = kC
	fH = kD
	goto cY
u:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = fP
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = dD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = dI
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 20
	fQ = 0
	goto t
cZ:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	dF = kL
	goto c0
c1:
	fI = m.G0
	dG = fI - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = bM
	dH = fI
	dI = dG
	goto c2
c3:
	m.StepsLeft = b - 1
	kO = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		fN = dH
		fO = dE
		fP = 0
		goto u
	}
	ag = kO
	goto c4
c5:
	fK = ag + 16
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if kR&32 != 0 {
		goto da
	}
	fL = fK
db:
	dJ = fL
	goto c6
da:
	kS = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = kS
	goto db
c7:
	m.StepsLeft = b - 1
	Fn9443(m, ag, dJ, dD, bM)
	a = m.M
	b = m.StepsLeft
	fM = 1
	kU = m.G1
	if kU == fM {
		fN = ag
		fO = dJ
		fP = fM
		goto u
	}
	goto c8
c9:
	m.G0 = dI + 16
	fQ = ag
	goto t
at:
	k8 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	V = base.B2i32(k8 == 0)
	goto au
av:
	if V != 0 {
		I = dL
		hb = x
		ev = V
		ar = L
		cl = y
		P = t
		Q = u
		R = v
		goto bc
	}
	la = base.B2i32(x == 0)
	if x == 0 {
		be = la
		av = x
		bf = V
		bg = d
		bh = L
		bi = y
		bj = e
		bk = t
		bl = u
		bm = v
		goto i
	}
	fR = x & 3
	if fR != 0 {
		be = fR
		av = x
		bf = V
		bg = d
		bh = L
		bi = y
		bj = e
		bk = t
		bl = u
		bm = v
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(x)))
	lb = base.B2i32(fS&31 != 12)
	if fS&31 != 12 {
		be = lb
		av = x
		bf = V
		bg = d
		bh = L
		bi = y
		bj = e
		bk = t
		bl = u
		bm = v
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(x+16)))
	fU = fT & -2
	dM = fU
	N = fU
	O = fT
	goto aw
ax:
	aH = dM
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = base.B2i32(aH == 27759304)
	if aH == 27759304 {
		fW = aH
		W = fV
		goto aC
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aH+52)))
	if dN != 0 {
		aH = dN
		goto dc
	}
	dO = dN
	dP = fV
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5139(m, N, 27759304)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		g = dO
		h = x
		i = N
		j = d
		k = c
		l = dP
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 5
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fX = x + 20
	if O&1 == 0 {
		goto dd
	}
	ah = fX
de:
	if ah == 0 {
		eN = ah
		cU = x
		cV = N
		cW = f
		cX = d
		cY = c
		cZ = W
		c0 = O
		c1 = e
		c2 = t
		c3 = u
		c4 = v
		goto l
	}
	li = *(*int32)(unsafe.Add(a, uint32(ah)))
	if li == 10 {
		eN = ah
		cU = x
		cV = N
		cW = f
		cX = d
		cY = c
		cZ = W
		c0 = O
		c1 = e
		c2 = t
		c3 = u
		c4 = v
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ai == 0 {
		goto v
	}
	if ai&3 != 0 {
		goto v
	}
	aI = ai + 4
d:
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bN == 0 {
		goto df
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if lj&8220 != 0 {
		goto dg
	}
	f0 = bN
dh:
	f1 = f0
di:
	aJ = ai
	aj = base.B2i32(f1 != e)
	goto aE
dd:
	lh = *(*int32)(unsafe.Add(a, uint32(fX)))
	ah = lh
	goto de
v:
	switch ai {
	case 0:
		aI = 28518452
		goto d
	default:
	case 2:
		goto dj
	case 6:
		goto dk
	}
	if ai&1 != 0 {
		goto dl
	}
	fY = 28520028
dm:
	aI = fY
	goto d
dk:
	aI = 28518448
	goto d
dj:
	aI = 28518444
	goto d
dl:
	fY = 28518380
	goto dm
df:
	f1 = 0
	goto di
dg:
	fZ = bN
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(fZ+20)))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	if lk&8220 != 0 {
		fZ = dQ
		goto dn
	}
	f0 = dQ
	goto dh
aF:
	f2 = ll
	goto aG
aH:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(f == 6) != 0 {
		goto do
	}
	dZ = aJ
dp:
	ml = m.G1
	if ml == 0 {
		gD = dZ
		gE = aj
		goto aP
	}
	bU = dZ
	goto aI
do:
	dR = 0
	ln = m.G1
	if ln == 2 {
		goto dq
	}
	bO = aJ
	bP = dR
	aK = dR
dr:
	lv = m.G1
	if lv == 2 {
		goto ds
	}
	S = dR
dt:
	lC = m.G1
	f3 = 0
	if base.B2i32(lC == f3)|base.B2i32(S == f3) != 0 {
		goto du
	}
	bQ = bO
dv:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(S == 1) != 0 {
		goto dw
	}
	z = bQ
dx:
	lI = m.G1
	if lI == 0 {
		goto dy
	}
	aL = bP
dz:
	lK = m.G1
	if aL != 0 {
		goto dA
	}
	f5 = 1
dB:
	if f5 != 0 {
		goto dC
	}
	ak = aL
dD:
	lO = m.G1
	if lO == 0 {
		goto dE
	}
	dU = aK
dF:
	lQ = m.G1
	if lQ|dU == 0 {
		goto dG
	}
	bR = dU
dH:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(S == 3) != 0 {
		goto dI
	}
	bS = ak
dJ:
	lU = m.G1
	if lU == 0 {
		goto dK
	}
	aM = bS
	dV = bR
dL:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(S == 4) != 0 {
		goto dM
	}
	aN = dV
dN:
	lY = m.G1
	if lY == 0 {
		goto dO
	}
	dW = aM
dP:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(S == 5) != 0 {
		goto dQ
	}
	dX = dW
dR:
	l6 = m.G1
	if dX != 0 {
		goto dS
	}
	f9 = 1
dT:
	if f9 == 0 {
		bT = z
		goto k
	}
	ga = dX
	gb = aN
dU:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(S == 6) != 0 {
		goto dV
	}
	gc = z
dW:
	bT = gc
k:
	ma = m.G1
	if ma == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mk = m.G1
	if mk == 1 {
		g = aJ
		h = aj
		i = N
		j = d
		k = c
		l = W
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 6
		goto a
	}
	dZ = gd
	goto dp
dq:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 12
	lr = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(dS)))
	lt = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	bO = ls
	bP = lu
	aK = lt
	goto dr
b:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = aa
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = X
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = Z
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 12
	gd = 0
	goto w
ds:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	S = lB
	goto dt
du:
	dT = 0
	m.StepsLeft = b - 1
	lD = Fn11034(m, bO, 2865, dT, dT)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		X = bO
		Y = bP
		Z = aK
		aa = dT
		goto b
	}
	bQ = lD
	goto dv
dw:
	m.StepsLeft = b - 1
	lG = Fn9627(m, bQ)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	lH = m.G1
	if lH == f4 {
		X = bQ
		Y = bP
		Z = aK
		aa = f4
		goto b
	}
	z = lG
	goto dx
dy:
	m.StepsLeft = b - 1
	lJ = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	aL = lJ
	goto dz
dA:
	f5 = lK
	goto dB
dC:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(S == 2) != 0 {
		goto dY
	}
	f6 = aL
dZ:
	ak = f6
	goto dD
dY:
	m.StepsLeft = b - 1
	lM = Fn4682(m)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		X = z
		Y = aL
		Z = aK
		aa = 2
		goto b
	}
	f6 = lM
	goto dZ
dE:
	lP = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	dU = base.B2i32(lP != 1)
	goto dF
dG:
	m.StepsLeft = b - 1
	f7 = Fn4620(m, ak)
	a = m.M
	b = m.StepsLeft
	f8 = base.B2i32(f7 == 0)
	if f7 == 0 {
		aM = ak
		dV = f8
		goto dL
	}
	bR = f8
	goto dH
dI:
	m.StepsLeft = b - 1
	lS = Fn9575(m, z)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		X = z
		Y = ak
		Z = bR
		aa = 3
		goto b
	}
	bS = lS
	goto dJ
dK:
	if bS == 0 {
		ga = bS
		gb = bR
		goto dU
	}
	bT = z
	goto k
dM:
	m.StepsLeft = b - 1
	lW = Fn4625(m, z)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		X = z
		Y = aM
		Z = dV
		aa = 4
		goto b
	}
	aN = lW
	goto dN
dO:
	lZ = base.B2i32(aM == aN)
	if aM == aN {
		bT = z
		goto k
	}
	dW = lZ
	goto dP
dQ:
	m.StepsLeft = b - 1
	l4 = Fn9575(m, z)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		X = z
		Y = dW
		Z = aN
		aa = 5
		goto b
	}
	dX = l4
	goto dR
dS:
	f9 = l6
	goto dT
dV:
	m.StepsLeft = b - 1
	l8 = Fn9721(m, z)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		X = z
		Y = ga
		Z = gb
		aa = 6
		goto b
	}
	gc = l8
	goto dW
dX:
	gd = bT
	goto w
aJ:
	bV = 0
	mn = m.G1
	if mn == 2 {
		goto d0
	}
	bX = e
	ge = bV
	gf = bV
	gg = bV
d1:
	mw = m.G1
	if mw == 2 {
		goto d2
	}
	d0 = bV
d3:
	mD = m.G1
	if mD == 0 {
		goto d4
	}
	bY = ge
	bZ = gf
	d2 = gg
d5:
	mF = m.G1
	gh = 0
	if base.B2i32(mF == gh)|base.B2i32(d0 == gh) != 0 {
		goto d6
	}
	b0 = bX
d7:
	mI = m.G1
	mJ = m.G1
	if mJ != 0 {
		goto d8
	}
	gi = base.B2i32(b0 == 2)
d9:
	if gi != 0 {
		goto ea
	}
	gj = 1
eb:
	if gj != 0 {
		goto ec
	}
	gm = bY
ed:
	mN = m.G1
	if mN == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mX = m.G1
	if mX == 1 {
		g = bU
		h = aj
		i = N
		j = d
		k = c
		l = W
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 7
		goto a
	}
	b2 = gq
	goto aK
d0:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 16
	mr = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = *(*int32)(unsafe.Add(a, uint32(bW)))
	mt = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = ms
	ge = mu
	gf = mv
	gg = mt
	goto d1
y:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = gp
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = gn
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = bY
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 16
	gq = 0
	goto x
d2:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	d0 = mC
	goto d3
d4:
	mE = m.G0
	d1 = mE - 16
	m.G0 = d1
	bY = 2
	bZ = d1 + 15
	d2 = d1
	goto d5
d6:
	m.StepsLeft = b - 1
	mG = Fn10640(m, bX, bZ, 4972)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		gn = bX
		gp = 0
		goto y
	}
	b0 = mG
	goto d7
d8:
	gi = bZ
	goto d9
ea:
	gj = mI
	goto eb
ec:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(d0 == 1) != 0 {
		goto ef
	}
	gl = bY
eg:
	gm = gl
	goto ed
ef:
	m.StepsLeft = b - 1
	mL = Fn9594(m, b0)
	a = m.M
	b = m.StepsLeft
	gk = 1
	mM = m.G1
	if mM == gk {
		gn = b0
		gp = gk
		goto y
	}
	gl = mL
	goto eg
ee:
	m.G0 = d2 + 16
	gq = gm
	goto x
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	b3 = c + 48
	goto aM
aN:
	b4 = 0
	m0 = m.G1
	if m0 == 2 {
		goto eh
	}
	d3 = 25332695
	b5 = b3
	gr = b4
	d4 = b4
	gs = b4
ei:
	na = m.G1
	if na == 2 {
		goto ej
	}
	d5 = b4
ek:
	nh = m.G1
	if nh == 0 {
		goto el
	}
	d7 = gr
	d8 = gs
em:
	ni = m.G1
	gu = 0
	if base.B2i32(ni == gu)|base.B2i32(d5 == gu) != 0 {
		goto en
	}
	al = d7
eo:
	nl = m.G1
	if nl == 0 {
		goto ep
	}
	d9 = d4
eq:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d5 == 1) != 0 {
		goto er
	}
es:
	nq = m.G1
	if nq == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nA = m.G1
	if nA == 1 {
		g = b3
		h = b2
		i = N
		j = d
		k = c
		l = W
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 8
		goto a
	}
	gC = gB
	goto aO
eh:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 20
	m4 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	m6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	m9 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d3 = m5
	b5 = m9
	gr = m6
	d4 = m7
	gs = m8
	goto ei
A:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = gA
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = d8
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 20
	gB = 0
	goto z
ej:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 4
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	d5 = ng
	goto ek
el:
	gt = m.G0
	d6 = gt - 16
	m.G0 = d6
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = b5
	d7 = gt
	d8 = d6
	goto em
en:
	m.StepsLeft = b - 1
	nj = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		gy = d7
		gz = d4
		gA = 0
		goto A
	}
	al = nj
	goto eo
ep:
	gv = al + 16
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if nm&32 != 0 {
		goto eu
	}
	gw = gv
ev:
	d9 = gw
	goto eq
eu:
	nn = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = nn
	goto ev
er:
	m.StepsLeft = b - 1
	Fn9443(m, al, d9, d3, b5)
	a = m.M
	b = m.StepsLeft
	gx = 1
	np = m.G1
	if np == gx {
		gy = al
		gz = d9
		gA = gx
		goto A
	}
	goto es
et:
	m.G0 = d8 + 16
	gB = al
	goto z
aQ:
	gF = 0
	B = d + 36
	D = d + 4
	goto aR
aT:
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	b7 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = 0
	ea = base.B2i32(b7&8192 == gK)
	if ea == gK {
		goto ew
	}
	nD = *(*int32)(unsafe.Add(a, uint32(gJ+12)))
	eb = nD
ex:
	gL = base.B2i32(eb <= A)
	if eb <= A {
		a4 = b6
		cM = A
		cN = gL
		cO = d
		cP = ea
		cQ = B
		cR = b7
		cS = ab
		cT = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	b8 = c + 32
	am = gL
	an = ea
	ec = b7
	goto aU
ew:
	eb = int32(uint32(b7)>>15) & 127
	goto ex
aV:
	b9 = 0
	nF = m.G1
	if nF == 2 {
		goto ey
	}
	ed = 25388499
	ca = b8
	gM = b9
	ee = b9
	gN = b9
ez:
	nP = m.G1
	if nP == 2 {
		goto eA
	}
	ef = b9
eB:
	nW = m.G1
	if nW == 0 {
		goto eC
	}
	eh = gM
	ei = gN
eD:
	nX = m.G1
	gP = 0
	if base.B2i32(nX == gP)|base.B2i32(ef == gP) != 0 {
		goto eE
	}
	ao = eh
eF:
	n0 = m.G1
	if n0 == 0 {
		goto eG
	}
	ej = ee
eH:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(ef == 1) != 0 {
		goto eI
	}
eJ:
	n5 = m.G1
	if n5 == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	of = m.G1
	if of == 1 {
		g = b8
		h = A
		i = am
		j = d
		k = c
		l = an
		n = B
		o = e
		p = ec
		q = ab
		r = D
		s = 9
		goto a
	}
	G = gW
	goto aW
ey:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 20
	nJ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ed = nK
	ca = nO
	gM = nL
	ee = nM
	gN = nN
	goto ez
C:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = gV
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ed
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gU
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = ei
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 20
	gW = 0
	goto B
eA:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	ef = nV
	goto eB
eC:
	gO = m.G0
	eg = gO - 16
	m.G0 = eg
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = ca
	eh = gO
	ei = eg
	goto eD
eE:
	m.StepsLeft = b - 1
	nY = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		gT = eh
		gU = ee
		gV = 0
		goto C
	}
	ao = nY
	goto eF
eG:
	gQ = ao + 16
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if n1&32 != 0 {
		goto eL
	}
	gR = gQ
eM:
	ej = gR
	goto eH
eL:
	n2 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = n2
	goto eM
eI:
	m.StepsLeft = b - 1
	Fn9443(m, ao, ej, ed, ca)
	a = m.M
	b = m.StepsLeft
	gS = 1
	n4 = m.G1
	if n4 == gS {
		gT = ao
		gU = ej
		gV = gS
		goto C
	}
	goto eJ
eK:
	m.G0 = ei + 16
	gW = ao
	goto B
aX:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+1)))
	if oh&32 != 0 {
		goto eN
	}
	oi = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	gX = oi
eO:
	T = *(*int32)(unsafe.Add(a, uint32(gX+A<<2)))
	if T == 0 {
		bn = T
		c6 = A
		c7 = am
		c8 = f
		c9 = d
		da = c
		db = an
		dc = B
		dd = e
		de = G
		df = ab
		dg = D
		goto j
	}
	if T&3 != 0 {
		bn = T
		c6 = A
		c7 = am
		c8 = f
		c9 = d
		da = c
		db = an
		dc = B
		dd = e
		de = G
		df = ab
		dg = D
		goto j
	}
	oj = *(*int32)(unsafe.Add(a, uint32(T)))
	if oj&31 != 12 {
		bn = T
		c6 = A
		c7 = am
		c8 = f
		c9 = d
		da = c
		db = an
		dc = B
		dd = e
		de = G
		df = ab
		dg = D
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(T+16)))
	gZ = gY & -2
	cb = T
	el = gZ
	cc = gZ
	cd = gY
	goto aY
eN:
	gX = ek + 12
	goto eO
aZ:
	ce = el
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 27759368 {
		g0 = ce
		goto a4
	}
	em = *(*int32)(unsafe.Add(a, uint32(ce+52)))
	if em != 0 {
		ce = em
		goto eP
	}
	en = em
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5139(m, cc, 27759368)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		g = cb
		h = A
		i = en
		j = d
		k = c
		l = cc
		n = B
		o = e
		p = G
		q = cd
		r = D
		s = 10
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	g1 = cb + 20
	if cd&1 == 0 {
		goto eQ
	}
	eo = g1
eR:
	ep = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	if ep&1 != 0 {
		goto eS
	}
	m.StepsLeft = b - 1
	oq = Fn10035(m, ep)
	a = m.M
	b = m.StepsLeft
	g2 = oq
eT:
	or = *(*int32)(unsafe.Add(a, uint32(D)))
	g3 = 8
	os = *(*int32)(unsafe.Add(a, uint32(d+g3)))
	ot = *(*int32)(unsafe.Add(a, uint32(eo+g3)))
	cf = ot
	aS = g2
	ap = or
	aq = os
	goto a6
eQ:
	op = *(*int32)(unsafe.Add(a, uint32(g1)))
	eo = op
	goto eR
eS:
	g2 = ep<<8 | 14
	goto eT
a7:
	ov = m.G1
	if ov == 2 {
		goto eU
	}
	H = aS
	eq = cf
	aT = G
	er = aq
eV:
	oE = m.G1
	if oE == 2 {
		goto eW
	}
	aU = 0
eX:
	oL = m.G1
	if oL == 0 {
		goto eY
	}
	aV = H
eZ:
	oP = m.G1
	g5 = 0
	if base.B2i32(oP == g5)|base.B2i32(aU == g5) != 0 {
		goto e0
	}
e1:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(aU == 1) != 0 {
		goto e2
	}
	g8 = aV
e3:
	es = g8
e4:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(aU == 2) != 0 {
		goto e5
	}
	et = es
e6:
	oY = m.G1
	if oY == 0 {
		goto e7
	}
	ch = et
D:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(aU == 3) != 0 {
		goto e8
	}
e9:
	o1 = m.G1
	if o1 == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pb = m.G1
	if pb == 1 {
		g = cf
		h = A
		i = aS
		j = d
		k = c
		l = ap
		n = B
		o = e
		p = G
		q = aq
		r = D
		s = 11
		goto a
	}
	aW = g9
	goto a8
eU:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 16
	oz = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(oz)))
	oA = *(*int32)(unsafe.Add(a, uint32(cg)))
	oB = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	H = oA
	eq = oB
	aT = oC
	er = oD
	goto eV
e:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = cj
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ci
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = er
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 16
	g9 = 0
	goto E
eW:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	aU = oK
	goto eX
eY:
	switch H {
	case 0:
		es = H
		goto e4
	default:
	case 2:
		goto fb
	}
	if H&255 != 14 {
		goto fc
	}
fd:
	m.StepsLeft = b - 1
	oN = Fn10036(m, H)
	a = m.M
	b = m.StepsLeft
	g4 = oN
fe:
	aV = g4
	goto eZ
fb:
	m.StepsLeft = b - 1
	oO = Fn10014(m, ap)
	a = m.M
	b = m.StepsLeft
	g4 = oO
	goto fe
fc:
	if H&3 != 0 {
		ch = H
		goto D
	}
	oM = *(*int32)(unsafe.Add(a, uint32(H)))
	if oM&31 != 20 {
		ch = H
		goto D
	}
	goto fd
e0:
	g6 = 1
	m.StepsLeft = b - 1
	oQ = Fn9599(m, aT, 25336704, g6)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == g6 {
		ci = aV
		cj = 0
		goto e
	}
	goto e1
e2:
	m.StepsLeft = b - 1
	oT = Fn9688(m, aT, aV)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	oU = m.G1
	if oU == g7 {
		ci = aV
		cj = g7
		goto e
	}
	g8 = oT
	goto e3
e5:
	m.StepsLeft = b - 1
	oW = Fn5046(m, eq, aT, er)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		ci = es
		cj = 2
		goto e
	}
	et = oW
	goto e6
e7:
	g9 = et
	goto E
e8:
	m.StepsLeft = b - 1
	Fn5102(m, ch, 20)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		ci = ch
		cj = 3
		goto e
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	ha = 1
	m.StepsLeft = b - 1
	pd = Fn9599(m, aW, 25332889, ha)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == ha {
		g = aW
		h = A
		i = aS
		j = d
		k = c
		l = ap
		n = B
		o = e
		p = G
		q = aq
		r = D
		s = 12
		goto a
	}
	eu = pd
	goto ba
bb:
	b6 = aW
	A = A + 1
	gG = eu
	gH = ap
	gI = G
	ab = aq
	goto aS
bd:
	ph = *(*int32)(unsafe.Add(a, _consts[77]))
	cm = ph
	goto be
bf:
	pj = m.G1
	if pj == 2 {
		goto ff
	}
	cn = I
	ew = cm
fg:
	pq = m.G1
	pr = m.G1
	if pr == 2 {
		goto fh
	}
	hd = 0
fi:
	if base.B2i32(pq == 0)|base.B2i32(hd == 0) != 0 {
		goto fj
	}
	he = cn
fk:
	pA = m.G1
	if pA == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pK = m.G1
	if pK == 1 {
		g = I
		h = cm
		i = ev
		j = d
		k = c
		l = ar
		n = cl
		o = e
		p = P
		q = Q
		r = R
		s = 13
		goto a
	}
	co = hg
	goto bg
ff:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 8
	pn = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(hc)))
	pp = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	cn = po
	ew = pp
	goto fg
fm:
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = 0
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 4
	pG = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = cn
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = ew
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 8
	hg = 0
	goto F
fh:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	hd = px
	goto fi
fj:
	m.StepsLeft = b - 1
	py = Fn10723(m, cn, ew, 2)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		goto fm
	}
	he = py
	goto fk
fl:
	hg = he
	goto F
bh:
	hh = base.B2i32(co != 2)
	if hh == 0 {
		goto fn
	}
	hi = co
fo:
	cp = hi
	cq = hh
	goto bi
fn:
	pM = *(*int32)(unsafe.Add(a, uint32(d)))
	hi = pM
	goto fo
bj:
	cr = 0
	pO = m.G1
	if pO == 2 {
		goto fp
	}
	ct = e
	hj = cr
	hk = cr
	hl = cr
fq:
	pX = m.G1
	if pX == 2 {
		goto fr
	}
	ex = cr
fs:
	p4 = m.G1
	if p4 == 0 {
		goto ft
	}
	cu = hj
	cv = hk
	ez = hl
fu:
	p6 = m.G1
	hm = 0
	if base.B2i32(p6 == hm)|base.B2i32(ex == hm) != 0 {
		goto fv
	}
	cw = ct
fw:
	p9 = m.G1
	qa = m.G1
	if qa != 0 {
		goto fx
	}
	hn = base.B2i32(cw == 2)
fy:
	if hn != 0 {
		goto fz
	}
	ho = 1
fA:
	if ho != 0 {
		goto fB
	}
	hr = cu
fC:
	qe = m.G1
	if qe == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	qo = m.G1
	if qo == 1 {
		g = I
		h = cp
		i = cq
		j = d
		k = c
		l = ar
		n = cl
		o = e
		p = P
		q = Q
		r = R
		s = 14
		goto a
	}
	U = hu
	goto bk
fp:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 16
	pS = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(cs)))
	pU = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	pW = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = pT
	hj = pV
	hk = pW
	hl = pU
	goto fq
H:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = ht
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = hs
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = cu
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 16
	hu = 0
	goto G
fr:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 4
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	ex = p3
	goto fs
ft:
	p5 = m.G0
	ey = p5 - 16
	m.G0 = ey
	cu = 2
	cv = ey + 15
	ez = ey
	goto fu
fv:
	m.StepsLeft = b - 1
	p7 = Fn10640(m, ct, cv, 4972)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		hs = ct
		ht = 0
		goto H
	}
	cw = p7
	goto fw
fx:
	hn = cv
	goto fy
fz:
	ho = p9
	goto fA
fB:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(ex == 1) != 0 {
		goto fE
	}
	hq = cu
fF:
	hr = hq
	goto fC
fE:
	m.StepsLeft = b - 1
	qc = Fn9594(m, cw)
	a = m.M
	b = m.StepsLeft
	hp = 1
	qd = m.G1
	if qd == hp {
		hs = cw
		ht = hp
		goto H
	}
	hq = qc
	goto fF
fD:
	m.G0 = ez + 16
	hu = hr
	goto G
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	cy = c + 16
	goto bm
bn:
	cz = 0
	qr = m.G1
	if qr == 2 {
		goto fG
	}
	eA = 25385751
	cA = cy
	hv = cz
	eB = cz
	hw = cz
fH:
	qB = m.G1
	if qB == 2 {
		goto fI
	}
	eC = cz
fJ:
	qI = m.G1
	if qI == 0 {
		goto fK
	}
	eE = hv
	eF = hw
fL:
	qJ = m.G1
	hy = 0
	if base.B2i32(qJ == hy)|base.B2i32(eC == hy) != 0 {
		goto fM
	}
	as = eE
fN:
	qM = m.G1
	if qM == 0 {
		goto fO
	}
	eG = eB
fP:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(eC == 1) != 0 {
		goto fQ
	}
fR:
	qR = m.G1
	if qR == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	q1 = m.G1
	if q1 == 1 {
		g = I
		h = cy
		i = cq
		j = d
		k = c
		l = ar
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 15
		goto a
	}
	ac = hF
	goto bo
fG:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 20
	qv = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(qv)))
	qw = *(*int32)(unsafe.Add(a, uint32(aX)))
	qx = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	qz = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	qA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	eA = qw
	cA = qA
	hv = qx
	eB = qy
	hw = qz
	goto fH
J:
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = hE
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 4
	qX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = eF
	qY = m.G2
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = q0 + 20
	hF = 0
	goto I
fI:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	eC = qH
	goto fJ
fK:
	hx = m.G0
	eD = hx - 16
	m.G0 = eD
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = cA
	eE = hx
	eF = eD
	goto fL
fM:
	m.StepsLeft = b - 1
	qK = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		hC = eE
		hD = eB
		hE = 0
		goto J
	}
	as = qK
	goto fN
fO:
	hz = as + 16
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if qN&32 != 0 {
		goto fT
	}
	hA = hz
fU:
	eG = hA
	goto fP
fT:
	qO = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = qO
	goto fU
fQ:
	m.StepsLeft = b - 1
	Fn9443(m, as, eG, eA, cA)
	a = m.M
	b = m.StepsLeft
	hB = 1
	qQ = m.G1
	if qQ == hB {
		hC = as
		hD = eG
		hE = hB
		goto J
	}
	goto fR
fS:
	m.G0 = eF + 16
	hF = as
	goto I
bp:
	q3 = *(*int32)(unsafe.Add(a, _consts[78]))
	cB = q3
	goto bq
br:
	q5 = m.G1
	if q5 == 2 {
		goto fV
	}
	cC = I
	eH = cB
fW:
	rc = m.G1
	rd = m.G1
	if rd == 2 {
		goto fX
	}
	hH = 0
fY:
	if base.B2i32(rc == 0)|base.B2i32(hH == 0) != 0 {
		goto fZ
	}
	hI = cC
f0:
	rm = m.G1
	if rm == 0 {
		goto f1
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rw = m.G1
	if rw == 1 {
		g = I
		h = ac
		i = cB
		j = d
		k = c
		l = ar
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 16
		goto a
	}
	at = hK
	goto bs
fV:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 8
	q9 = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(hG)))
	rb = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	cC = ra
	eH = rb
	goto fW
f2:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 4
	rs = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = cC
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = eH
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 8
	hK = 0
	goto K
fX:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	hH = rj
	goto fY
fZ:
	m.StepsLeft = b - 1
	rk = Fn10723(m, cC, eH, 2)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		goto f2
	}
	hI = rk
	goto f0
f1:
	hK = hI
	goto K
bt:
	ry = *(*int32)(unsafe.Add(a, _consts[79]))
	cD = ry
	goto bu
bv:
	rA = m.G1
	if rA == 2 {
		goto f3
	}
	cE = I
	eI = cD
f4:
	rH = m.G1
	rI = m.G1
	if rI == 2 {
		goto f5
	}
	hM = 0
f6:
	if base.B2i32(rH == 0)|base.B2i32(hM == 0) != 0 {
		goto f7
	}
	hN = cE
f8:
	rR = m.G1
	if rR == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r1 = m.G1
	if r1 == 1 {
		g = I
		h = ac
		i = at
		j = d
		k = c
		l = cD
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 17
		goto a
	}
	cF = hP
	goto bw
f3:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 8
	rE = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(rE)))
	rF = *(*int32)(unsafe.Add(a, uint32(hL)))
	rG = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	cE = rF
	eI = rG
	goto f4
ga:
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = 0
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 4
	rX = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = cE
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = eI
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 8
	hP = 0
	goto L
f5:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 4
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	hM = rO
	goto f6
f7:
	m.StepsLeft = b - 1
	rP = Fn10723(m, cE, eI, 2)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		goto ga
	}
	hN = rP
	goto f8
f9:
	hP = hN
	goto L
bx:
	r3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aZ = r4
	a0 = r3
	goto by
bz:
	r6 = m.G1
	if r6 == 2 {
		goto gb
	}
	J = at
	eJ = cF
	a1 = ac
	eK = aZ
gc:
	sf = m.G1
	if sf == 2 {
		goto gd
	}
	a2 = 0
ge:
	sm = m.G1
	if sm == 0 {
		goto gf
	}
	a3 = J
gg:
	sq = m.G1
	hR = 0
	if base.B2i32(sq == hR)|base.B2i32(a2 == hR) != 0 {
		goto gh
	}
gi:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(a2 == 1) != 0 {
		goto gj
	}
	hU = a3
gk:
	eL = hU
gl:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(a2 == 2) != 0 {
		goto gm
	}
	eM = eL
gn:
	sz = m.G1
	if sz == 0 {
		goto gp
	}
	cH = eM
M:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(a2 == 3) != 0 {
		goto gq
	}
gr:
	sC = m.G1
	if sC == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sM = m.G1
	if sM == 1 {
		g = cF
		h = ac
		i = at
		j = aZ
		k = c
		l = a0
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 18
		goto a
	}
	cL = hV
	goto bA
gb:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 16
	sa = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(cG)))
	sc = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	se = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	J = sb
	eJ = sc
	a1 = sd
	eK = se
	goto gc
f:
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = cJ
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 4
	sI = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = eK
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 16
	hV = 0
	goto N
gd:
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si - 4
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	a2 = sl
	goto ge
gf:
	switch J {
	case 0:
		eL = J
		goto gl
	default:
	case 2:
		goto gt
	}
	if J&255 != 14 {
		goto gu
	}
gv:
	m.StepsLeft = b - 1
	so = Fn10036(m, J)
	a = m.M
	b = m.StepsLeft
	hQ = so
gw:
	a3 = hQ
	goto gg
gt:
	m.StepsLeft = b - 1
	sp = Fn10014(m, a0)
	a = m.M
	b = m.StepsLeft
	hQ = sp
	goto gw
gu:
	if J&3 != 0 {
		cH = J
		goto M
	}
	sn = *(*int32)(unsafe.Add(a, uint32(J)))
	if sn&31 != 20 {
		cH = J
		goto M
	}
	goto gv
gh:
	hS = 1
	m.StepsLeft = b - 1
	sr = Fn9599(m, a1, 25336704, hS)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == hS {
		cI = a3
		cJ = 0
		goto f
	}
	goto gi
gj:
	m.StepsLeft = b - 1
	su = Fn9688(m, a1, a3)
	a = m.M
	b = m.StepsLeft
	hT = 1
	sv = m.G1
	if sv == hT {
		cI = a3
		cJ = hT
		goto f
	}
	hU = su
	goto gk
gm:
	m.StepsLeft = b - 1
	sx = Fn5046(m, eJ, a1, eK)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		cI = eL
		cJ = 2
		goto f
	}
	eM = sx
	goto gn
gp:
	hV = eM
	goto N
gq:
	m.StepsLeft = b - 1
	Fn5102(m, cH, 20)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		cI = cH
		cJ = 3
		goto f
	}
	goto gr
gs:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	hW = 1
	m.StepsLeft = b - 1
	sO = Fn9599(m, cL, 25332889, hW)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == hW {
		g = cL
		h = ac
		i = at
		j = aZ
		k = c
		l = a0
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 19
		goto a
	}
	hX = sO
	goto bC
bD:
	m.G0 = c + 80
	m.StepsLeft = b
	return a4
bE:
	m.StepsLeft = b - 1
	Fn5140(m, au, 25212954)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		g = au
		h = a5
		i = a6
		j = a7
		k = c
		l = a8
		n = a9
		o = ba
		p = bb
		q = bc
		r = bd
		s = 20
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn5140(m, av, 25212897)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		g = be
		h = av
		i = bf
		j = bg
		k = c
		l = bh
		n = bi
		o = bj
		p = bk
		q = bl
		r = bm
		s = 21
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	sY = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = sY
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5099(m, c5, 25212861, 0)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		g = c5
		h = cU
		i = cV
		j = cX
		k = cY
		l = cZ
		n = c0
		o = c1
		p = c2
		q = c3
		r = c4
		s = 22
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	Fn5140(m, bn, 25167007)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		g = bn
		h = c6
		i = c7
		j = c9
		k = da
		l = db
		n = dc
		o = dd
		p = de
		q = df
		r = dg
		s = 23
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bB = int32(*(*int8)(unsafe.Add(a, uint32(e5)+uint32(_consts[80]))))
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
	am = *(*int32)(unsafe.Add(a, _consts[81]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[81]))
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
	fr = Fn12526(m, c2, 1000000000, bH)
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
	bK = 25284100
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
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 4479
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
	f4 = Fn9441(m, bM, bK, a1)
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
	bX = 25297804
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4479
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
	gQ = Fn9441(m, bZ, bX, a9)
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
	hd = *(*int32)(unsafe.Add(a, _consts[82]))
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
	hs = *(*int32)(unsafe.Add(a, _consts[82]))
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
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, dr, ds, dt, du, dv, t, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, c, aa, d, e, av, s, bU, bV, bW, H, bX, dH, dI, dJ int32
	var dK, dL, dM, dN, g, dO, dP, bY, bZ, dQ, I, b0, aw, J, dR, b1 int32
	var dS, ax, dT, a8, b2, a9, b3, b4, b5, b6, K, b7, D, ba, dU, b8 int32
	var dV, ay, b9, dW, ca, dX, az, L, N, dY, dZ, aA, d0, cb, O, d1 int32
	var d2, d3, d4, d5, x, d6, d7, d8, d9, ea, eb, ec, ed, ee, ab, aB int32
	var bb, ac, cc, cd, ce, cf, cg, ef, eg, eh, ei, ej, ek, el, aC, em int32
	var en, bc, ch, eo, bd, ep, ci, be, bf, aD, bg, bh, eq, cj, ck, er int32
	var es, E, et, eu, aE, ev, ew, cl, ex, ey, ez, eA, eB, eC, eD, bi int32
	var bj, bk, eE, eF, eG, eH, eI, eJ, y, eK, eL, eM, eN, eO, aF, eP int32
	var cm, bl, bm, cn, co, aG, ad, ae, af, eQ, eR, aH, eS, P, eT, eU int32
	var eV, eW, eX, z, eY, eZ, e0, e1, e2, e3, e4, e5, e6, ag, aI, bn int32
	var ah, cp, cq, cr, cs, ct, e7, e8, e9, fa, fb, fc, fd, aJ, fe, ff int32
	var bo, cu, fg, bp, fh, cv, bq, br, aK, bs, bt, fi, cw, cx, fj, fk int32
	var F, fl, fm, aL, fn, fo, cy, fp, fq, fr, fs, ft, fu, fv, bu, bv int32
	var bw, fw, fx, fy, fz, fA, fB, A, fC, fD, fE, cz, fF, fG, Q, U int32
	var aM, ai, fH, aN, fI, fJ, fK, f, fL, cA, cB, fM, cC, cD, cE, fN int32
	var fO, cF, cG, cH, cI, cJ, fP, cK, cL, cM, fQ, fR, aO, R, aP, fS int32
	var fT, fU, G, fV, cN, fW, cO, fX, fY, bx, cP, cQ, cR, aj, ak, V int32
	var al, fZ, cS, f0, f1, f2, f3, f4, f5, aQ, aR, f6, cT, f7, f8, am int32
	var f9, cU, cV, cW, cX, cY, by, bz, bA, ga, an, gb, gc, gd, ge, gf int32
	var cZ, gg, gh, ao, aS, aT, aU, gi, c0, gj, gk, ap, gl, c1, bB, gm int32
	var c2, gn, bC, gp, gq, gr, bD, gs, c3, gt, c4, c5, bE, aV, aW, bF int32
	var bG, aX, gu, gv, gw, B, gx, c6, bH, gy, c7, gz, c8, gA, bI, bJ int32
	var gB, gC, aY, aZ, bK, aq, bL, gD, c9, gE, gF, ar, gG, da, u, a0 int32
	var v, C, W, S, bM, X, Y, gH, db, as, Z, gI, dc, gJ, gK, gL int32
	var gM, gN, gO, a1, a2, gP, dd, gQ, gR, at, gS, bN, bO, de, df, dg int32
	var dh, bP, di, dj, dk, gT, dl, gU, gV, a3, a4, a5, gW, dm, gX, gY int32
	var au, gZ, bQ, bR, g0, g1, bS, bT, dn, a6, g2, do, g3, g4, a7, g5 int32
	var dp, g6, h, i, j, k, l, n, o, p, q, r, g7, g8, g9, ha int32
	var hb, hc, w, hd, he, hf int32
	var dq int64
	T = 0
	dr = m.G1
	if dr == 2 {
		goto n
	}
	c = l0
	aa = l1
	d = l2
	e = l3
	av = l4
	s = l5
	bU = T
	bV = T
	bW = T
	H = T
	bX = T
o:
	dH = m.G1
	if dH == 2 {
		goto p
	}
	g = T
q:
	dO = m.G1
	if dO == 0 {
		goto r
	}
	I = bU
	b0 = bV
	aw = bW
	J = bX
s:
	dR = m.G1
	if dR|aw == 0 {
		goto t
	}
	b5 = b0
	b6 = aw
u:
	K = aa
	b7 = I
	D = b5
	ba = b6
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	if dU == 0 {
		goto w
	}
	az = b7
	L = D
	N = ba
x:
	dY = m.G1
	if dY == 0 {
		goto y
	}
	aA = K
z:
	d0 = m.G1
	cb = 0
	if base.B2i32(d0 == cb)|base.B2i32(g == cb) != 0 {
		goto A
	}
B:
	eO = m.G1
	if eO == 0 {
		goto b
	}
	aF = aA
C:
	eP = m.G1
	if eP == 0 {
		goto D
	}
	cn = az
	co = L
E:
	aG = aF
	ad = cn
	ae = co
	af = N
c:
	eQ = m.G1
	if eQ == 0 {
		goto F
	}
	aH = aG
G:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
I:
	fG = m.G1
	if fG == 0 {
		goto b
	}
	Q = aH
	U = ad
	aM = ae
	ai = af
d:
	fH = m.G1
	if fH != 0 {
		goto J
	}
	aN = U + 44
K:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	f = aN
M:
	fL = m.G1
	if fL == 0 {
		goto N
	}
	aO = U
	R = ai
	aP = H
O:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
	G = aO
Q:
	fV = m.G1
	if fV == 0 {
		goto R
	}
	aj = Q
	ak = G
	V = R
	al = aP
S:
	fZ = m.G1
	if aj != 0 {
		goto T
	}
	cS = 1
U:
	if cS != 0 {
		goto V
	}
W:
	f3 = m.G1
	if f3 == 0 {
		goto X
	}
	aQ = aj
	aR = ak
Y:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	am = aR
aa:
	f9 = m.G1
	if f9 == 0 {
		goto ab
	}
	cX = aQ
	cY = al
ac:
	by = cX
	bz = am
	bA = cY
ad:
	ga = m.G1
	if ga != 0 {
		goto ae
	}
	an = 0
af:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
ah:
	gd = m.G1
	if gd == 0 {
		goto ai
	}
	ao = by
	aS = s
	aT = bz
	aU = bA
aj:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	ap = aT
al:
	gl = m.G1
	if gl == 0 {
		goto am
	}
	aV = ao
	aW = aS
	bF = ap
	bG = an
	aX = aU
an:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
	B = bF
ap:
	gx = m.G1
	if gx == 0 {
		goto aq
	}
	aY = aV
	aZ = d
	bK = e
	aq = f
	bL = bG
ar:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 9) != 0 {
		goto as
	}
	ar = c
at:
	gG = m.G1
	if gG == 0 {
		goto au
	}
	u = ar
	a0 = aY
	v = aZ
	C = bK
	W = aW
	S = B
	bM = aq
	X = bL
	Y = aX
k:
	gH = m.G1
	if gH == 0 {
		goto av
	}
	as = a0
	Z = bM
aw:
	gI = m.G1
	if as != 0 {
		goto ax
	}
	dc = 1
ay:
	if dc != 0 {
		goto az
	}
aA:
	gM = m.G1
	if gM == 0 {
		goto aB
	}
	a1 = as
	a2 = W
aC:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 11) != 0 {
		goto aD
	}
	at = Z
aE:
	gS = m.G1
	if gS == 0 {
		goto aF
	}
	df = a1
	dg = a2
	dh = X
aG:
	bP = df
	di = dg
	dj = at
	dk = dh
aH:
	gT = m.G1
	if gT == 0 {
		goto aI
	}
	a3 = di
	a4 = dj
	a5 = dk
aJ:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(g == 12) != 0 {
		goto aK
	}
	au = S
aL:
	gZ = m.G1
	if gZ == 0 {
		goto aM
	}
	bS = bP
	bT = v
	dn = C
	a6 = a4
aN:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 13) != 0 {
		goto aO
	}
	a7 = u
aP:
	g5 = m.G1
	if g5 == 0 {
		goto aQ
	}
b:
	g6 = m.G1
	if g6 == 0 {
		goto aR
	}
aS:
	m.StepsLeft = b
	return
n:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 44
	dv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = dw
	aa = dG
	d = dx
	e = dy
	av = dz
	s = dA
	bU = dB
	bV = dC
	bW = dD
	H = dE
	bX = dF
	goto o
a:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = r
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = J
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 44
	m.StepsLeft = b
	return
p:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	g = dN
	goto q
r:
	dP = m.G0
	bY = dP - 32
	m.G0 = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bZ+24)))
	I = bZ
	b0 = c
	aw = base.B2i32(dQ == 0)
	J = bY
	goto s
t:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(I+56))))
	dS = base.B2i32(b1 != 1)
	if b1 != 1 {
		Q = aa
		U = I
		aM = dS
		ai = aw
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I+36)))
	dT = base.B2i32(ax == 0)
	if ax == 0 {
		Q = aa
		U = I
		aM = ax
		ai = dT
		goto d
	}
	a8 = ax
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if b2 != 0 {
		b5 = c
		b6 = b2
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	b3 = 0
	b4 = base.B2i32(a9 == b3)
	if b4 == b3 {
		a8 = a9
		goto aT
	}
	Q = aa
	U = I
	aM = a9
	ai = b4
	goto d
w:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	dV = base.B2i32(b8&16 == 0)
	if b8&16 == 0 {
		aG = K
		ad = dV
		ae = D
		af = ba
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D+8)))
	b9 = base.B2i32(ay == 0)
	if ay == 0 {
		aG = K
		ad = ay
		ae = D
		af = b9
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	if dW == 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(D+4)))
		dX = int32(*(*uint8)(unsafe.Add(a, uint32(ca+84))))
		az = 5
		L = ca
		N = dX&31 - 2
		goto x
	}
	u = c
	a0 = K
	v = d
	C = e
	W = s
	S = 65541
	bM = D
	X = b9
	Y = H
	goto k
y:
	switch N {
	case 0:
		u = c
		a0 = K
		v = d
		C = e
		W = s
		S = az
		bM = L
		X = N
		Y = H
		goto k
	default:
		aF = K
		goto C
	case 4:
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = dZ
	goto z
A:
	O = 0
	d1 = m.G1
	if d1 == 2 {
		goto aU
	}
	ab = c
	aB = aA
	bb = 25245826
	ac = O
	cc = O
	cd = O
	ce = O
	cf = O
	cg = O
aV:
	ef = m.G1
	if ef == 2 {
		goto aW
	}
	aC = O
aX:
	em = m.G1
	if em == 0 {
		goto aY
	}
	be = cc
	bf = cd
	aD = ce
	bg = cf
	bh = cg
aZ:
	eq = m.G1
	cj = 0
	if base.B2i32(eq == cj)|base.B2i32(aC == cj) != 0 {
		goto a0
	}
	E = ac
a1:
	et = m.G1
	if et == 0 {
		goto a2
	}
	aE = aB
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
a5:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aC == 1) != 0 {
		goto a6
	}
e:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aC == 2) != 0 {
		goto a7
	}
a8:
	eA = m.G1
	if eA == 0 {
		goto f
	}
a9:
	eB = m.G1
	if eB == 0 {
		goto ba
	}
f:
	eD = m.G1
	if eD == 0 {
		goto bb
	}
l:
	eN = m.G1
	if eN == 1 {
		h = c
		i = aA
		j = d
		k = e
		l = s
		n = az
		o = L
		p = N
		q = H
		r = 0
		goto a
	}
	goto B
aU:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 36
	d5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = d6
	aB = ee
	bb = d7
	ac = d8
	cc = d9
	cd = ea
	ce = eb
	cf = ec
	cg = ed
	goto aV
g:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bk
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = bh
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 36
	goto l
aW:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aC = el
	goto aX
aY:
	en = m.G0
	bc = en - 16
	m.G0 = bc
	ch = ab + 8
	eo = *(*int32)(unsafe.Add(a, uint32(ch)))
	bd = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.StepsLeft = b - 1
	ep = Fn7186(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ac
	if bd != 6 {
		goto bc
	}
	ci = 0
bd:
	be = bd
	bf = bc
	aD = ch
	bg = ci
	bh = ep
	goto aZ
bc:
	ci = bd
	goto bd
a0:
	ck = 0
	m.StepsLeft = b - 1
	er = Fn5098(m, bg, bh, aB, -1, ck, bb, ac)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bi = aB
		bj = ac
		bk = ck
		goto g
	}
	E = er
	goto a1
a2:
	switch be {
	case 0:
		goto a9
	default:
		goto f
	case 2:
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = E
	aE = base.B2i32(E == 0)
	goto a3
a4:
	if aE != 0 {
		goto e
	}
	if E&3 != 0 {
		goto e
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5669(m, ab, E)
	a = m.M
	b = m.StepsLeft
	cl = 1
	ex = m.G1
	if ex == cl {
		bi = aE
		bj = E
		bk = cl
		goto g
	}
	goto e
a7:
	m.StepsLeft = b - 1
	Fn5331(m, E)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bi = aE
		bj = E
		bk = 2
		goto g
	}
	goto a8
ba:
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 6
	goto f
bb:
	m.G0 = bf + 16
	goto l
D:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(L+86))))
	bl = base.B2i32(cm&32 == 0)
	if cm&32 == 0 {
		aG = aF
		ad = bl
		ae = L
		af = N
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L+104)))
	if bm != 0 {
		K = aF
		b7 = bl
		D = bm
		ba = N
		goto v
	}
	cn = bl
	co = bm
	goto E
F:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = eR
	goto G
H:
	P = 0
	eT = m.G1
	if eT == 2 {
		goto be
	}
	ag = c
	aI = aH
	bn = 25245826
	ah = P
	cp = P
	cq = P
	cr = P
	cs = P
	ct = P
bf:
	e7 = m.G1
	if e7 == 2 {
		goto bg
	}
	aJ = P
bh:
	fe = m.G1
	if fe == 0 {
		goto bi
	}
	bq = cp
	br = cq
	aK = cr
	bs = cs
	bt = ct
bj:
	fi = m.G1
	cw = 0
	if base.B2i32(fi == cw)|base.B2i32(aJ == cw) != 0 {
		goto bk
	}
	F = ah
bl:
	fl = m.G1
	if fl == 0 {
		goto bm
	}
	aL = aI
bn:
	fn = m.G1
	if fn == 0 {
		goto bo
	}
bp:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aJ == 1) != 0 {
		goto bq
	}
h:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aJ == 2) != 0 {
		goto br
	}
bs:
	fs = m.G1
	if fs == 0 {
		goto i
	}
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
i:
	fv = m.G1
	if fv == 0 {
		goto bv
	}
m:
	cz = 1
	fF = m.G1
	if fF == cz {
		h = c
		i = aH
		j = d
		k = e
		l = s
		n = ad
		o = ae
		p = af
		q = H
		r = cz
		goto a
	}
	goto I
be:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 36
	eX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ag = eY
	aI = e6
	bn = eZ
	ah = e0
	cp = e1
	cq = e2
	cr = e3
	cs = e4
	ct = e5
	goto bf
j:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bw
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = bt
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 36
	goto m
bg:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	aJ = fd
	goto bh
bi:
	ff = m.G0
	bo = ff - 16
	m.G0 = bo
	cu = ag + 8
	fg = *(*int32)(unsafe.Add(a, uint32(cu)))
	bp = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.StepsLeft = b - 1
	fh = Fn7186(m, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ah
	if bp != 6 {
		goto bw
	}
	cv = 0
bx:
	bq = bp
	br = bo
	aK = cu
	bs = cv
	bt = fh
	goto bj
bw:
	cv = bp
	goto bx
bk:
	cx = 0
	m.StepsLeft = b - 1
	fj = Fn5098(m, bs, bt, aI, -1, cx, bn, ah)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		bu = aI
		bv = ah
		bw = cx
		goto j
	}
	F = fj
	goto bl
bm:
	switch bq {
	case 0:
		goto bt
	default:
		goto i
	case 2:
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = F
	aL = base.B2i32(F == 0)
	goto bn
bo:
	if aL != 0 {
		goto h
	}
	if F&3 != 0 {
		goto h
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5669(m, ag, F)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fp = m.G1
	if fp == cy {
		bu = aL
		bv = F
		bw = cy
		goto j
	}
	goto h
br:
	m.StepsLeft = b - 1
	Fn5331(m, F)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bu = aL
		bv = F
		bw = 2
		goto j
	}
	goto bs
bu:
	fu = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 6
	goto i
bv:
	m.G0 = br + 16
	goto m
J:
	aN = aM
	goto K
L:
	m.StepsLeft = b - 1
	fJ = Fn6814(m, aN, 36)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = c
		i = Q
		j = d
		k = e
		l = s
		n = U
		o = aN
		p = ai
		q = H
		r = 2
		goto a
	}
	f = fJ
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	cA = 8
	cB = c + cA
	fM = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = fM + 68
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD + 1
	cE = f + 32
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	fO = fN & 192
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(fO)
	cF = 24
	dq = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+cF))) = dq
	cG = 16
	*(*int64)(unsafe.Add(a, uint32(f+cG))) = dq
	cH = 12
	*(*int32)(unsafe.Add(a, uint32(f+cH))) = cD
	cI = e + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = f
	*(*int32)(unsafe.Add(a, uint32(f+cA))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ+4))) = f
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if fP&cG != 0 {
		goto by
	}
	cL = 0
	cM = cF
bz:
	fQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = cL + 44
	R = fQ
	aP = fR
	goto O
by:
	cK = *(*int32)(unsafe.Add(a, uint32(cB)))
	cL = cK
	cM = cK + 24
	goto bz
P:
	m.StepsLeft = b - 1
	fT = Fn6814(m, aO, 20)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = c
		i = Q
		j = d
		k = e
		l = s
		n = aO
		o = f
		p = R
		q = aP
		r = 3
		goto a
	}
	G = fT
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(G))) = 3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(G+12))) = R
	if R != 0 {
		goto bA
	}
bB:
	bx = e + 12
	cP = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = cP
	*(*int32)(unsafe.Add(a, uint32(bx))) = G
	cQ = cP + 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = G
	cR = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	aj = base.B2i32(cR == 0)
	ak = cR
	V = bx
	al = cQ
	goto S
bA:
	cN = R + 28
	fW = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = fW + 1
	cO = R + 32
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	fY = fX | 8
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(fY)
	goto bB
T:
	cS = fZ
	goto U
V:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 4) != 0 {
		goto bC
	}
bD:
	f2 = m.G1
	if f2 == 0 {
		by = aj
		bz = ak
		bA = al
		goto ad
	}
	goto W
bC:
	m.StepsLeft = b - 1
	Fn6858(m, c, ak, e, 0, s)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		h = c
		i = aj
		j = d
		k = e
		l = s
		n = ak
		o = f
		p = V
		q = al
		r = 4
		goto a
	}
	goto bD
X:
	f4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = f5
	aR = f4
	goto Y
Z:
	cT = 0
	m.StepsLeft = b - 1
	f7 = Fn6810(m, c, aQ, aR, 14, cT, cT)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		h = c
		i = aQ
		j = d
		k = e
		l = s
		n = aR
		o = f
		p = V
		q = al
		r = 5
		goto a
	}
	am = f7
	goto aa
ab:
	cU = am + 8
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	*(*int32)(unsafe.Add(a, uint32(V))) = am
	cW = cV + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = am
	cX = cW
	cY = cU
	goto ac
ae:
	an = V
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7094(m, e, c, 0, s)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		h = c
		i = by
		j = d
		k = e
		l = s
		n = bz
		o = f
		p = an
		q = bA
		r = 6
		goto a
	}
	goto ah
ai:
	ge = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	cZ = c + 8
	gg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+20)))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = gh
	ao = cZ
	aS = gf
	aT = ge
	aU = J + 16
	goto aj
ak:
	c0 = 1
	m.StepsLeft = b - 1
	gj = Fn6813(m, c, aS, aT, 23, c0, aU)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == c0 {
		h = c
		i = ao
		j = d
		k = e
		l = aS
		n = aT
		o = f
		p = an
		q = aU
		r = 7
		goto a
	}
	ap = gj
	goto al
am:
	c1 = e + 12
	bB = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = bB
	*(*int32)(unsafe.Add(a, uint32(c1))) = ap
	*(*int32)(unsafe.Add(a, uint32(bB+4))) = ap
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c2 = gm & 16
	if c2 == 0 {
		goto bE
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ao)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+20)))
	bD = gr + 28
	gs = *(*int32)(unsafe.Add(a, uint32(bD)))
	c3 = gs + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c3
	gt = *(*int32)(unsafe.Add(a, uint32(ao)))
	c4 = c3
	c5 = bD
	bE = gt
bF:
	aV = bE + 44
	aW = c4
	bF = c5
	bG = bE
	aX = bB
	goto an
bE:
	gn = *(*int32)(unsafe.Add(a, 20))
	bC = gn + 28
	gp = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = gp + 1
	c4 = c2
	c5 = bC
	bE = an
	goto bF
ao:
	m.StepsLeft = b - 1
	gv = Fn6814(m, aV, 20)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		h = c
		i = aV
		j = d
		k = e
		l = aW
		n = bF
		o = f
		p = bG
		q = aX
		r = 8
		goto a
	}
	B = gv
	goto ap
aq:
	*(*int64)(unsafe.Add(a, uint32(B))) = 3
	*(*int32)(unsafe.Add(a, uint32(B+16))) = -1
	c6 = 12
	*(*int32)(unsafe.Add(a, uint32(B+c6))) = f
	bH = f + 32
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	c7 = 8
	gz = gy | c7
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(gz)
	c8 = f + 28
	gA = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = gA + 1
	bI = e + c6
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(B+c7))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bI))) = B
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = B
	if av != 0 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	gC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aY = gB
	aZ = gC
	bK = bJ
	aq = bI
	bL = bH
	goto ar
as:
	c9 = 0
	m.StepsLeft = b - 1
	gE = Fn6810(m, c, aY, aZ, 14, c9, c9)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		h = c
		i = aY
		j = aZ
		k = bK
		l = aW
		n = B
		o = aq
		p = bL
		q = aX
		r = 9
		goto a
	}
	ar = gE
	goto at
au:
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = da
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	*(*int32)(unsafe.Add(a, uint32(da+4))) = ar
	goto b
av:
	db = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	as = base.B2i32(db == 0)
	Z = db
	goto aw
ax:
	dc = gI
	goto ay
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(g == 10) != 0 {
		goto bG
	}
bH:
	gL = m.G1
	if gL == 0 {
		bP = as
		di = W
		dj = Z
		dk = X
		goto aH
	}
	goto aA
bG:
	m.StepsLeft = b - 1
	Fn6858(m, u, Z, C, 0, W)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = u
		i = as
		j = v
		k = C
		l = W
		n = S
		o = Z
		p = X
		q = Y
		r = 10
		goto a
	}
	goto bH
aB:
	gN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = gO
	a2 = gN
	goto aC
aD:
	dd = 0
	m.StepsLeft = b - 1
	gQ = Fn6810(m, u, a1, a2, 14, dd, dd)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		h = u
		i = a1
		j = v
		k = C
		l = a2
		n = S
		o = Z
		p = X
		q = Y
		r = 11
		goto a
	}
	at = gQ
	goto aE
aF:
	bN = C + 12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = bO
	*(*int32)(unsafe.Add(a, uint32(bN))) = at
	de = bO + 4
	*(*int32)(unsafe.Add(a, uint32(de))) = at
	df = de
	dg = bO
	dh = bN
	goto aG
aI:
	dl = v + 4
	gU = *(*int32)(unsafe.Add(a, uint32(dl)))
	gV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(J))) = S
	a3 = dl
	a4 = gU
	a5 = gV
	goto aJ
aK:
	dm = 1
	m.StepsLeft = b - 1
	gX = Fn6813(m, u, a5, a4, 81, dm, J)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == dm {
		h = u
		i = bP
		j = v
		k = C
		l = a3
		n = S
		o = a4
		p = a5
		q = Y
		r = 12
		goto a
	}
	au = gX
	goto aL
aM:
	bQ = C + 12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = bR
	*(*int32)(unsafe.Add(a, uint32(bQ))) = au
	*(*int32)(unsafe.Add(a, uint32(bR+4))) = au
	if av == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)))
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	bS = g0
	bT = g1
	dn = bR
	a6 = bQ
	goto aN
aO:
	do = 0
	m.StepsLeft = b - 1
	g3 = Fn6810(m, u, bS, bT, 9, do, do)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		h = u
		i = bS
		j = bT
		k = dn
		l = a3
		n = au
		o = a6
		p = a5
		q = Y
		r = 13
		goto a
	}
	a7 = g3
	goto aP
aQ:
	dp = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = dp
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	*(*int32)(unsafe.Add(a, uint32(dp+4))) = a7
	goto b
aR:
	m.G0 = J + 32
	goto aS
}
func Fn6968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cN = Fn6814(m, T, 36)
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
	cW = Fn6814(m, U, 36)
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
	c3 = Fn7012(m, e, u, H, d, 3, 0)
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
	Fn6822(m, e, u, s, bt, 0)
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
	db = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = db
	X = da >> 15
	Y = c9
	Z = t + 48
	goto E
F:
	bu = 1
	m.StepsLeft = b - 1
	dd = Fn6813(m, e, X, Y, 7, bu, Z)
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
	dj = Fn6813(m, e, ab, aa, 64, bw, ac)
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
	dp = Fn6813(m, e, ad, ae, 21, by, af)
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
	dx = Fn6813(m, e, ah, ag, 23, bH, t)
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
	dE = Fn6814(m, ai, 20)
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
	dK = Fn6820(m, e, u, O, bT)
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
	dQ = Fn6810(m, e, ao, -1, 14, bW, bW)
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
	dV = Fn6820(m, e, u, G, 0)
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
	d7 = Fn6810(m, e, av, aw, 27, b1, b1)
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
	ee = Fn6810(m, e, ax, ay, 10, b7, b7)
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
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cZ = Fn6814(m, Z, 36)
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
	c7 = Fn6814(m, aa, 36)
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
	dg = Fn6813(m, g, af, ad, 39, bm, ae)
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
	dm = Fn6810(m, g, ag, ah, 18, bp, bp)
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
	ds = Fn6813(m, g, ai, aj, 15, br, ak)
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
	dE = Fn6810(m, g, am, an, 18, bA, bA)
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
	dK = Fn6820(m, g, k, S, bK)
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
	dR = Fn6877(m, g, aq, as, 145, 3, bN, bO, bN)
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
	dZ = Fn6813(m, g, av, ax, 23, bX, aw)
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
	d7 = Fn6813(m, g, az, aB, 23, b6, f)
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
	ee = Fn6810(m, g, aC, aD, 9, cb, cb)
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
	el = Fn6820(m, g, G, W, cm)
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
func Fn7059(m *base.Module, l0 int32, l1 int32) int32 {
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
	dn = Fn9464(m, L, K, as)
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
	dt = Fn9467(m, L, K, at)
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
	dF = Fn9599(m, aA, az, ay)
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
	dM = Fn9599(m, aE, aC, aB)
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
	dT = Fn9599(m, aH, aG, aF)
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
	d0 = Fn9599(m, aL, aJ, aI)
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
	d7 = Fn9599(m, aO, aN, aM)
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
	ee = Fn9599(m, U, T, aP)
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
	Fn5099(m, bD, 25350671, bE)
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
func Fn7563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, gh, gi, gj, gk, gl, L, gm, gn, gp, gq, gr, N, w, dx, az int32
	var dy, gs, gt, gu, gv, gw, gx, gy, f, gz, gA, aA, gB, aB, e, gC int32
	var dz, gD, gE, aC, gF, aD, aE, gG, bZ, gH, gI, gJ, gK, dA, dB, O int32
	var c, gL, aF, aG, gM, dC, gN, gO, gP, gQ, gR, P, gS, gT, gU, gV int32
	var gW, aH, b0, aI, b1, b2, gX, gY, gZ, g0, g1, g2, g3, b3, g4, dD int32
	var g5, g6, b4, g7, g8, b5, g9, ha, dE, hb, dF, hc, dG, dH, dI, hd int32
	var he, hf, hg, hh, hi, Q, hj, hk, hl, dJ, hm, d, hn, x, ho, hp int32
	var aJ, hq, hr, dK, R, dL, hs, aK, dM, b6, b7, b8, aL, ht, aM, hu int32
	var hv, hw, hx, hy, S, hz, hA, hB, hC, hD, y, aN, dN, dO, dP, hE int32
	var hF, hG, hH, hI, hJ, hK, b9, hL, hM, s, dQ, T, aO, aP, hN, dR int32
	var hO, hP, U, hQ, ca, hR, cb, aQ, hS, hT, dS, aR, dT, hU, cc, hV int32
	var hW, cd, hX, dU, dV, dW, hY, dX, dY, dZ, hZ, h0, h1, h2, h3, h4 int32
	var V, h5, h6, h7, d0, h8, aS, h9, ia, W, X, ib, d1, l, aT, ic int32
	var id, aU, ie, d2, ig, ih, ii, ij, ik, ce, il, im, in, Y, cf, d3 int32
	var io, ip, iq, ir, is, it, iu, d4, iv, Z, iw, d5, d6, ix, iy, aV int32
	var iz, d7, iA, iB, aW, iC, iD, iE, iF, iG, iH, cg, iI, iJ, iK, ch int32
	var iL, aX, iM, ci, d8, d9, iN, iO, ea, eb, iP, iQ, aY, iR, ec, iS int32
	var iT, iU, iV, iW, cj, iX, iY, iZ, aa, ck, ed, i0, i1, i2, i3, i4 int32
	var i5, i6, ee, i7, ab, i8, ef, eg, i9, ja, aZ, jb, eh, jc, jd, a0 int32
	var je, jf, jg, jh, ji, jj, cl, jk, jl, jm, cm, jn, a1, jo, cn, ei int32
	var ej, z, jp, a2, jq, jr, js, jt, ju, jv, a3, jw, jx, jy, jz, a4 int32
	var co, cp, cq, jA, jB, jC, jD, jE, jF, jG, jH, ek, el, jI, jJ, em int32
	var jK, jL, jM, jN, jO, jP, jQ, a5, jR, jS, jT, en, jU, t, jV, eo int32
	var ep, cr, p, jW, a6, jX, jY, a7, jZ, eq, j0, j1, j2, j3, j4, cs int32
	var j5, j6, j7, ac, ct, er, j8, j9, ka, kb, kc, kd, ke, es, kf, ad int32
	var kg, et, eu, kh, ki, a8, kj, ev, kk, kl, a9, km, kn, ko, kp, kq int32
	var kr, cu, ks, kt, ku, cv, kv, ba, kw, kx, ew, ex, ky, kz, ey, ez int32
	var kA, kB, bb, kC, eA, kD, kE, kF, kG, kH, cw, kI, kJ, kK, ae, cx int32
	var eB, kL, kM, kN, kO, kP, kQ, kR, eC, kS, af, kT, eD, eE, kU, kV int32
	var bc, kW, eF, kX, kY, bd, kZ, k0, k1, k2, k3, k4, cy, k5, k6, k7 int32
	var cz, k8, be, k9, la, lb, cA, A, lc, bf, ld, le, lf, lg, lh, li int32
	var bg, lj, lk, ll, lm, bh, cB, cC, cD, ln, lo, lp, lq, lr, ls, lt int32
	var lu, eG, eH, lv, lw, eI, lx, ly, lz, lA, lB, lC, lD, bi, lE, lF int32
	var lG, eJ, lH, B, lI, cE, cF, eK, eL, C, D, lJ, eM, n, bj, lK int32
	var lL, bk, lM, eN, lN, lO, lP, lQ, lR, cG, lS, lT, lU, ag, cH, eO int32
	var lV, lW, lX, lY, lZ, l2, l3, eP, l4, ah, l5, eQ, eR, l6, l7, bl int32
	var l8, eS, l9, ma, bm, mb, mc, md, me, mf, mg, cI, mh, mi, mj, cJ int32
	var mk, bn, ml, eT, mm, eU, mn, mo, eV, eW, mp, mq, bo, mr, eX, ms int32
	var mt, mu, mv, mw, cK, mx, my, mz, ai, cL, eY, mA, mB, mC, mD, mE int32
	var mF, mG, eZ, mH, aj, mI, e0, e1, mJ, mK, bp, mL, e2, mM, mN, bq int32
	var mO, mP, mQ, mR, mS, mT, cM, mU, mV, mW, cN, mX, br, mY, e3, mZ int32
	var e4, E, m0, bs, m1, m2, m3, m4, m5, m6, bt, m7, m8, m9, na, bu int32
	var cO, cP, cQ, nb, nc, nd, ne, nf, ng, nh, ni, e5, e6, nj, nk, e7 int32
	var nl, nm, nn, no, np, nq, nr, bv, ns, nt, nu, e8, nv, F, nw, e9 int32
	var bw, o, nx, bx, ny, nz, by, nA, fa, nB, nC, nD, nE, nF, cR, nG int32
	var nH, nI, ak, cS, fb, nJ, nK, nL, nM, nN, nO, nP, fc, nQ, al, nR int32
	var fd, fe, nS, nT, bz, nU, ff, nV, nW, bA, nX, nY, nZ, n0, n1, n2 int32
	var cT, n3, n4, n5, cU, n6, bB, n7, n8, n9, fg, oa, ob, fh, fi, oc int32
	var od, bC, oe, fj, of, og, oh, oi, oj, cV, ok, ol, om, am, cW, fk int32
	var on, oo, op, oq, or, os, ot, fl, ou, an, ov, fm, fn, ow, ox, bD int32
	var oy, fo, oz, oA, bE, oB, oC, oD, oE, oF, oG, cX, oH, oI, oJ, cY int32
	var oK, bF, oL, oM, fp, oN, G, oO, bG, oP, oQ, oR, oS, oT, oU, bH int32
	var oV, oW, oX, oY, bI, cZ, c0, c1, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var fq, fr, o7, o8, fs, o9, pa, pb, pc, pd, pe, pf, bJ, pg, ph, pi int32
	var ft, pj, ao, pk, fu, bK, c2, pl, pm, bL, pn, c3, po, pp, pq, pr int32
	var ps, ap, pt, pu, pv, pw, px, bM, bN, c4, fv, c5, py, pz, pA, pB int32
	var pC, pD, pE, c6, pF, pG, fw, H, pH, fx, pI, pJ, c7, pK, pL, fy int32
	var fz, c8, pM, fA, pN, pO, fB, fC, fD, fE, pP, pQ, pR, pS, pT, pU int32
	var aq, pV, pW, pX, pY, pZ, fF, c9, da, p0, p1, bO, p2, db, p3, p4 int32
	var p5, p6, p7, ar, p8, p9, qa, qb, qc, bP, bQ, dc, fG, dd, qd, qe int32
	var qf, qg, qh, qi, qj, de, qk, ql, fH, I, qm, fI, qn, qo, df, qp int32
	var qq, fJ, fK, dg, qr, fL, qs, qt, fM, fN, fO, fP, qu, qv, qw, qx int32
	var qy, qz, as, qA, qB, qC, qD, qE, fQ, bR, dh, qF, qG, bS, qH, di int32
	var qI, qJ, qK, qL, qM, at, qN, qO, qP, qQ, qR, bT, bU, dj, fR, dk int32
	var qS, qT, qU, qV, qW, qX, qY, dl, qZ, q0, fS, J, q1, fT, q2, q3 int32
	var dm, q4, q5, fU, fV, dn, q6, fW, q7, q8, fX, fY, fZ, f0, q9, ra int32
	var rb, rc, rd, re, au, rf, rg, rh, ri, rj, f1, do, dp, rk, rl, bV int32
	var rm, dq, rn, ro, rp, rq, rr, av, rs, rt, ru, rv, rw, bW, bX, dr int32
	var f2, ds, rx, ry, rz, rA, rB, rC, rD, dt, rE, rF, f3, K, rG, f4 int32
	var rH, rI, du, rJ, rK, f5, f6, dv, rL, f7, rM, rN, f8, f9, ga, gb int32
	var rO, rP, rQ, rR, rS, rT, aw, rU, rV, rW, rX, rY, r, u, v, rZ int32
	var r0, gc, gd, r1, ge, r2, bY, dw, r3, gf, r4, r5, gg, q, r6, g int32
	var h, i, j, k, r7, r8, r9, sa, sb, sc, ax, sd, se, sf int32
	var sg float64
	ay = 0
	gh = m.G1
	if gh == 2 {
		goto Q
	}
	N = l0
	w = l1
	dx = ay
	az = ay
	dy = ay
R:
	gs = m.G1
	if gs == 2 {
		goto S
	}
	f = ay
T:
	gz = m.G1
	if gz == 0 {
		goto U
	}
	aB = dx
	e = dy
V:
	gC = m.G1
	dz = 0
	if base.B2i32(gC == dz)|base.B2i32(f == dz) != 0 {
		goto W
	}
	aC = aB
X:
	gF = m.G1
	if gF == 0 {
		goto Y
	}
	aD = N
	aE = w
Z:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 1) != 0 {
		goto aa
	}
ab:
	gI = m.G1
	if gI == 0 {
		goto ac
	}
	dA = aD
	dB = aE
ad:
	O = dA
	c = dB
ae:
	gL = m.G1
	if gL == 0 {
		goto af
	}
	aF = aC
	aG = az
ag:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 2) != 0 {
		goto ah
	}
	d = O
ai:
	hn = m.G1
	if hn != 0 {
		goto aj
	}
	x = base.B2i32(d == 1)
ak:
	ho = m.G1
	if ho == 0 {
		goto al
	}
	aJ = aF
am:
	hq = m.G1
	if hq == 0 {
		goto an
	}
	b8 = aJ
	aL = x
ao:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(f == 3) != 0 {
		goto ap
	}
	aS = b8
aq:
	h9 = m.G1
	if h9 == 0 {
		goto ar
	}
	W = aS
	X = aL
i:
	ib = m.G1
	if ib == 0 {
		goto as
	}
	l = W
	aT = X
at:
	ic = m.G1
	if ic == 0 {
		goto au
	}
	aU = aT
av:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(f == 4) != 0 {
		goto aw
	}
	aX = aU
ax:
	iM = m.G1
	if iM == 0 {
		goto ay
	}
	d9 = aX
az:
	iN = m.G1
	if iN == 0 {
		goto aA
	}
	aY = d9
aB:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 5) != 0 {
		goto aC
	}
	a1 = aY
aD:
	jo = m.G1
	if jo == 0 {
		goto aE
	}
	z = a1
d:
	jp = m.G1
	if jp == 0 {
		goto aF
	}
	a2 = z
aG:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
	t = a2
aI:
	jV = m.G1
	if jV == 0 {
		goto aJ
	}
	ep = l
aK:
	cr = ep
	p = t
C:
	jW = m.G1
	if jW != 0 {
		goto aL
	}
	a6 = base.B2i32(c&1 == 0)
aM:
	jX = m.G1
	if jX == 0 {
		goto aN
	}
	a7 = a6
aO:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(f == 7) != 0 {
		goto aP
	}
	ba = a7
aQ:
	kw = m.G1
	if kw == 0 {
		goto aR
	}
	ex = ba
aS:
	ky = m.G1
	if ky == 0 {
		goto aT
	}
	bb = ex
aU:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
	be = bb
aW:
	k9 = m.G1
	if k9 == 0 {
		goto aX
	}
	A = be
e:
	lc = m.G1
	if lc == 0 {
		goto aY
	}
	bf = A
aZ:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(f == 9) != 0 {
		goto a0
	}
	B = bf
a1:
	lI = m.G1
	if lI == 0 {
		goto a2
	}
	eK = B
	eL = p
a3:
	C = eK
	D = eL
f:
	lJ = m.G1
	if lJ == 0 {
		goto a4
	}
	n = C
	bj = D
a5:
	lK = m.G1
	if lK == 0 {
		goto a6
	}
	bk = bj
a7:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 10) != 0 {
		goto a8
	}
	bn = bk
a9:
	ml = m.G1
	if ml == 0 {
		goto ba
	}
	eU = bn
bb:
	mn = m.G1
	if mn == 0 {
		goto bc
	}
	bo = eU
bd:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(f == 11) != 0 {
		goto be
	}
	br = bo
bf:
	mY = m.G1
	if mY == 0 {
		goto bg
	}
	E = br
g:
	m0 = m.G1
	if m0 == 0 {
		goto bh
	}
	bs = E
bi:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(f == 12) != 0 {
		goto bj
	}
	F = bs
bk:
	nw = m.G1
	if nw == 0 {
		goto bl
	}
	bw = n
	o = F
l:
	nx = m.G1
	if nx != 0 {
		goto bm
	}
	bx = base.B2i32(c&1 == 0)
bn:
	ny = m.G1
	if ny == 0 {
		goto bo
	}
	by = bx
bp:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 13) != 0 {
		goto bq
	}
	bB = by
br:
	n7 = m.G1
	if n7 == 0 {
		goto bs
	}
	fg = bB
bt:
	oa = m.G1
	if oa == 0 {
		goto bu
	}
	bC = fg
bv:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(f == 14) != 0 {
		goto bw
	}
	bF = bC
bx:
	oL = m.G1
	if oL == 0 {
		goto by
	}
	G = bF
h:
	oO = m.G1
	if oO == 0 {
		goto bz
	}
	bG = G
bA:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(f == 15) != 0 {
		goto bB
	}
	ao = bG
bC:
	pk = m.G1
	if pk == 0 {
		goto bD
	}
	bK = ao
	c2 = o
bE:
	pl = m.G1
	if pl == 0 {
		goto bF
	}
	bL = d
bG:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(f == 16) != 0 {
		goto bH
	}
bI:
	pZ = m.G1
	if pZ == 0 {
		goto bJ
	}
	fF = bL
	c9 = bK
	da = c2
bK:
	p0 = m.G1
	if p0 == 0 {
		goto bL
	}
	bO = fF
bM:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(f == 17) != 0 {
		goto bN
	}
bO:
	qE = m.G1
	if qE == 0 {
		goto bP
	}
	fQ = bO
	bR = c9
	dh = da
bQ:
	qF = m.G1
	if qF == 0 {
		goto bR
	}
	bS = fQ
bS:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(f == 18) != 0 {
		goto bT
	}
bU:
	rj = m.G1
	if rj == 0 {
		goto bV
	}
	f1 = bS
	do = bR
	dp = dh
bW:
	rk = m.G1
	if rk == 0 {
		goto bX
	}
	bV = f1
bY:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(f == 19) != 0 {
		goto bZ
	}
b0:
	rY = m.G1
	if rY == 0 {
		goto b1
	}
	r = bV
	u = do
	v = dp
c:
	rZ = m.G1
	if rZ == 0 {
		goto b2
	}
	dw = u
b3:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(f == 20) != 0 {
		goto b4
	}
	gg = dw
b5:
	q = gg
b:
	r6 = m.G1
	if r6 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 20
	gl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(L)))
	gn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = gm
	w = gr
	dx = gn
	az = gp
	dy = gq
	goto R
a:
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = k
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb + 4
	sc = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = e
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 20
	m.StepsLeft = b
	return 0
S:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	f = gy
	goto T
U:
	gA = m.G0
	aA = gA - 32
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = N
	gB = *(*int32)(unsafe.Add(a, _consts[84]))
	aB = gB
	e = aA
	goto V
W:
	m.StepsLeft = b - 1
	gD = Fn7675(m, w, aB)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		g = N
		h = w
		i = aB
		j = az
		k = 0
		goto a
	}
	aC = gD
	goto X
Y:
	if aC != 0 {
		O = N
		c = w
		goto ae
	}
	aD = e + 20
	aE = e + 16
	goto Z
aa:
	bZ = 1
	m.StepsLeft = b - 1
	Fn7463(m, aD, aE, bZ)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == bZ {
		g = aD
		h = aE
		i = aC
		j = az
		k = bZ
		goto a
	}
	goto ab
ac:
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dA = gK
	dB = gJ
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 37
	aF = 1
	aG = e + 24
	goto ag
ah:
	dC = 0
	gN = m.G1
	if gN == 2 {
		goto b7
	}
	aH = 3607
	b0 = c
	aI = O
	b1 = aG
	b2 = dC
b8:
	gX = m.G1
	if gX == 2 {
		goto b9
	}
	b3 = dC
ca:
	g4 = m.G1
	dD = 0
	if base.B2i32(g4 == dD)|base.B2i32(b3 == dD) != 0 {
		goto cb
	}
	b4 = aI
cc:
	g7 = m.G1
	if g7 == 0 {
		goto cd
	}
	b5 = b2
ce:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(b3 == 1) != 0 {
		goto cf
	}
	dF = aH
cg:
	hc = m.G1
	if hc == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hm = m.G1
	if hm == 1 {
		g = O
		h = c
		i = aF
		j = aG
		k = 2
		goto a
	}
	d = dJ
	goto ai
b7:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 20
	gR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(P)))
	gT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aH = gS
	b0 = gW
	aI = gT
	b1 = gU
	b2 = gV
	goto b8
E:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = dI
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dH
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 20
	dJ = 0
	goto D
b9:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	b3 = g3
	goto ca
cb:
	m.StepsLeft = b - 1
	g5 = Fn5714(m, aI)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		dG = aI
		dH = b2
		dI = 0
		goto E
	}
	b4 = g5
	goto cc
cd:
	m.StepsLeft = b - 1
	g8 = Fn5320(m)
	a = m.M
	b = m.StepsLeft
	b5 = g8
	goto ce
cf:
	m.StepsLeft = b - 1
	ha = Fn10287(m, aH, b0, b4, b1, 0, b5)
	a = m.M
	b = m.StepsLeft
	dE = 1
	hb = m.G1
	if hb == dE {
		dG = b4
		dH = b5
		dI = dE
		goto E
	}
	dF = ha
	goto cg
ch:
	dJ = dF
	goto D
aj:
	x = aG
	goto ak
al:
	if x != 0 {
		q = aF
		goto b
	}
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	aJ = hp & 32
	goto am
an:
	if aJ != 0 {
		b6 = aJ
		b7 = x
		goto F
	}
	hr = base.B2i32(d == 0)
	if d == 0 {
		W = hr
		X = x
		goto i
	}
	dK = d & 3
	if dK != 0 {
		W = dK
		X = x
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dL = *(*int32)(unsafe.Add(a, _consts[64]))
	hs = base.B2i32(R == dL)
	if R == dL {
		b6 = R
		b7 = hs
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, _consts[86]))
	dM = base.B2i32(aK == R)
	if aK == R {
		W = dM
		X = aK
		goto i
	}
	b6 = dM
	b7 = aK
F:
	b8 = b6
	aL = b7
	goto ao
ap:
	aM = 0
	hu = m.G1
	if hu == 2 {
		goto ci
	}
	y = d
	aN = 1
	dN = aM
	dO = aM
	dP = aM
cj:
	hE = m.G1
	if hE == 2 {
		goto ck
	}
	b9 = aM
cl:
	hL = m.G1
	if hL == 0 {
		goto cm
	}
	T = dN
	aO = dO
	aP = dP
cn:
	hN = m.G1
	dR = 0
	if base.B2i32(hN == dR)|base.B2i32(b9 == dR) != 0 {
		goto co
	}
	U = aO
cp:
	hQ = m.G1
	if hQ != 0 {
		goto cq
	}
	ca = base.B2i32(U == 0)
cr:
	hR = m.G1
	if hR == 0 {
		goto cs
	}
	dT = U
ct:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(b9 == 1) != 0 {
		goto cu
	}
	cd = y
cv:
	hX = m.G1
	if hX != 0 {
		goto cw
	}
	if cd&-3 != 0 {
		goto cx
	}
	dU = 0
cy:
	dV = dU
cz:
	dW = dV
cA:
	hY = m.G1
	if hY == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	h8 = m.G1
	if h8 == 1 {
		g = d
		h = c
		i = b8
		j = aL
		k = 3
		goto a
	}
	aS = d0
	goto aq
ci:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 20
	hy = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(S)))
	hA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	y = hz
	aN = hD
	dN = hA
	dO = hB
	dP = hC
	goto cj
H:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = dZ
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(V))) = y
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dY
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 20
	d0 = 0
	goto G
ck:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	b9 = hK
	goto cl
cm:
	hM = m.G0
	s = hM - 32
	m.G0 = s
	dQ = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = dQ
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 303130
	T = s
	aO = dQ
	aP = s + 8
	goto cn
co:
	m.StepsLeft = b - 1
	hO = Fn10914(m, aO, y, 140, aP)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		dX = aO
		dY = aP
		dZ = 0
		goto H
	}
	U = hO
	goto cp
cq:
	ca = aP
	goto cr
cs:
	if ca != 0 {
		aR = U
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if cb == 0 {
		aR = cb
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if hS&15 != 1 {
		aR = aQ
		goto j
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if hT != 3729 {
		aR = aQ
		goto j
	}
	if y == aN {
		goto cC
	}
	dS = 0
cD:
	dW = dS
	goto cA
j:
	*(*int32)(unsafe.Add(a, uint32(T))) = aN
	dT = aR
	goto ct
cC:
	dS = 6
	goto cD
cu:
	cc = 1
	m.StepsLeft = b - 1
	hV = Fn10915(m, y, 140, cc, T)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == cc {
		dX = dT
		dY = ca
		dZ = cc
		goto H
	}
	cd = hV
	goto cv
cw:
	dV = cd
	goto cz
cx:
	dU = 6
	goto cy
cB:
	m.G0 = T + 32
	d0 = dW
	goto G
ar:
	ia = base.B2i32(aS == 0)
	if aS == 0 {
		W = ia
		X = aL
		goto i
	}
	q = d
	goto b
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = d1
	aT = base.B2i32(d1&1 == 0)
	goto at
au:
	if aT != 0 {
		d9 = aT
		goto az
	}
	id = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = id
	goto av
aw:
	d2 = 0
	ig = m.G1
	if ig == 2 {
		goto cE
	}
	Y = aU
	cf = 60
	d3 = d2
cF:
	io = m.G1
	if io == 2 {
		goto cG
	}
	d4 = d2
cH:
	iv = m.G1
	if iv == 0 {
		goto cI
	}
	Z = d3
cJ:
	iw = m.G1
	d5 = 0
	if base.B2i32(iw == d5)|base.B2i32(d4 == d5) != 0 {
		goto cK
	}
	aV = Y
cL:
	iz = m.G1
	if iz == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iL = m.G1
	if iL == 1 {
		g = d
		h = c
		i = l
		j = aU
		k = 4
		goto a
	}
	aX = ch
	goto ax
cE:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(ce)))
	im = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	in = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	Y = il
	cf = im
	d3 = in
	goto cF
cN:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = d6
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = Y
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = Z
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	ch = 0
	goto m
cG:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	d4 = iu
	goto cH
cI:
	if Y != 0 {
		Z = 0
		goto cJ
	}
	ch = 1
	goto m
cK:
	d6 = 0
	m.StepsLeft = b - 1
	ix = Fn10906(m, Y, cf, d6)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cN
	}
	aV = ix
	goto cL
cM:
	if aV == 0 {
		aW = Z
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if d7 == 0 {
		aW = Z
		goto n
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if iA&15 == 7 {
		aW = Z
		goto n
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = int32(uint32(iB)>>20) & 1
n:
	ch = aW
	goto m
ay:
	ci = base.B2i32(aX == 0)
	if aX == 0 {
		z = ci
		goto d
	}
	d8 = base.B2i32(l < 0)
	if l < 0 {
		cr = d8
		p = ci
		goto C
	}
	C = d8
	D = ci
	goto f
aA:
	iO = base.B2i32(l == 0)
	if l == 0 {
		z = iO
		goto d
	}
	ea = l & 2
	if ea != 0 {
		z = ea
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	iP = base.B2i32(eb&31 != 10)
	if eb&31 != 10 {
		z = iP
		goto d
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = iQ
	goto aB
aC:
	ec = 0
	iS = m.G1
	if iS == 2 {
		goto cO
	}
	aa = aY
	ck = 60
	ed = ec
cP:
	i0 = m.G1
	if i0 == 2 {
		goto cQ
	}
	ee = ec
cR:
	i7 = m.G1
	if i7 == 0 {
		goto cS
	}
	ab = ed
cT:
	i8 = m.G1
	ef = 0
	if base.B2i32(i8 == ef)|base.B2i32(ee == ef) != 0 {
		goto cU
	}
	aZ = aa
cV:
	jb = m.G1
	if jb == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jn = m.G1
	if jn == 1 {
		g = d
		h = c
		i = l
		j = aY
		k = 5
		goto a
	}
	a1 = cm
	goto aD
cO:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 12
	iW = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(cj)))
	iY = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	aa = iX
	ck = iY
	ed = iZ
	goto cP
cX:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = eg
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aa
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = ab
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 12
	cm = 0
	goto o
cQ:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	ee = i6
	goto cR
cS:
	if aa != 0 {
		ab = 0
		goto cT
	}
	cm = 1
	goto o
cU:
	eg = 0
	m.StepsLeft = b - 1
	i9 = Fn10906(m, aa, ck, eg)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cX
	}
	aZ = i9
	goto cV
cW:
	if aZ == 0 {
		a0 = ab
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	if eh == 0 {
		a0 = ab
		goto p
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if jc&15 == 7 {
		a0 = ab
		goto p
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = int32(uint32(jd)>>20) & 1
p:
	cm = a0
	goto o
aE:
	cn = base.B2i32(a1 == 0)
	if a1 == 0 {
		z = cn
		goto d
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	ej = base.B2i32(ei&32 == 0)
	if ei&32 == 0 {
		cr = ej
		p = cn
		goto C
	}
	C = ej
	D = cn
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	a2 = e + 24
	goto aG
aH:
	jr = m.G1
	if jr == 2 {
		goto cY
	}
	a4 = l
	co = 60
	cp = 1
	cq = a2
cZ:
	jA = m.G1
	jB = m.G1
	if jB == 2 {
		goto c0
	}
	ek = 0
c1:
	if base.B2i32(jA == 0)|base.B2i32(ek == 0) != 0 {
		goto c2
	}
	em = a4
c3:
	jK = m.G1
	if jK == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	jU = m.G1
	if jU == 1 {
		g = d
		h = c
		i = l
		j = a2
		k = 6
		goto a
	}
	t = en
	goto aI
cY:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 16
	jv = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(a3)))
	jx = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = jw
	co = jx
	cp = jy
	cq = jz
	goto cZ
c5:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = el
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cq
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 16
	en = 0
	goto I
c0:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ek = jH
	goto c1
c2:
	el = 0
	m.StepsLeft = b - 1
	jI = Fn10930(m, a4, co, cp, cq, 10, el)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		goto c5
	}
	em = jI
	goto c3
c4:
	en = em
	goto I
aJ:
	if t == 10 {
		bK = l
		c2 = t
		goto bE
	}
	eo = base.B2i32(t&-3 == 0)
	if t&-3 == 0 {
		C = eo
		D = t
		goto f
	}
	ep = eo
	goto aK
aL:
	a6 = cr
	goto aM
aN:
	if a6 != 0 {
		ex = a6
		goto aS
	}
	jY = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = jY
	goto aO
aP:
	eq = 0
	j0 = m.G1
	if j0 == 2 {
		goto c6
	}
	ac = a7
	ct = 62
	er = eq
c7:
	j8 = m.G1
	if j8 == 2 {
		goto c8
	}
	es = eq
c9:
	kf = m.G1
	if kf == 0 {
		goto da
	}
	ad = er
db:
	kg = m.G1
	et = 0
	if base.B2i32(kg == et)|base.B2i32(es == et) != 0 {
		goto dc
	}
	a8 = ac
dd:
	kj = m.G1
	if kj == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kv = m.G1
	if kv == 1 {
		g = d
		h = c
		i = a7
		j = p
		k = 7
		goto a
	}
	ba = cv
	goto aQ
c6:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 12
	j4 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	j6 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ac = j5
	ct = j6
	er = j7
	goto c7
df:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = eu
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ac
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = ad
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 12
	cv = 0
	goto q
c8:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	es = ke
	goto c9
da:
	if ac != 0 {
		ad = 0
		goto db
	}
	cv = 1
	goto q
dc:
	eu = 0
	m.StepsLeft = b - 1
	kh = Fn10906(m, ac, ct, eu)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		goto df
	}
	a8 = kh
	goto dd
de:
	if a8 == 0 {
		a9 = ad
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if ev == 0 {
		a9 = ad
		goto r
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if kk&15 == 7 {
		a9 = ad
		goto r
	}
	kl = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = int32(uint32(kl)>>20) & 1
r:
	cv = a9
	goto q
aR:
	kx = base.B2i32(ba == 0)
	if ba == 0 {
		A = kx
		goto e
	}
	ew = base.B2i32(c <= 1)
	if c <= 1 {
		C = ew
		D = p
		goto f
	}
	r = d
	u = ew
	v = p
	goto c
aT:
	kz = base.B2i32(c == 0)
	if c == 0 {
		A = kz
		goto e
	}
	ey = c & 2
	if ey != 0 {
		A = ey
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	kA = base.B2i32(ez&31 != 10)
	if ez&31 != 10 {
		A = kA
		goto e
	}
	kB = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = kB
	goto aU
aV:
	eA = 0
	kD = m.G1
	if kD == 2 {
		goto dg
	}
	ae = bb
	cx = 62
	eB = eA
dh:
	kL = m.G1
	if kL == 2 {
		goto di
	}
	eC = eA
dj:
	kS = m.G1
	if kS == 0 {
		goto dk
	}
	af = eB
dl:
	kT = m.G1
	eD = 0
	if base.B2i32(kT == eD)|base.B2i32(eC == eD) != 0 {
		goto dm
	}
	bc = ae
dn:
	kW = m.G1
	if kW == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	k8 = m.G1
	if k8 == 1 {
		g = d
		h = c
		i = bb
		j = p
		k = 8
		goto a
	}
	be = cz
	goto aW
dg:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 12
	kH = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(cw)))
	kJ = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ae = kI
	cx = kJ
	eB = kK
	goto dh
dp:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = eE
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ae
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = af
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 12
	cz = 0
	goto s
di:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	eC = kR
	goto dj
dk:
	if ae != 0 {
		af = 0
		goto dl
	}
	cz = 1
	goto s
dm:
	eE = 0
	m.StepsLeft = b - 1
	kU = Fn10906(m, ae, cx, eE)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		goto dp
	}
	bc = kU
	goto dn
do:
	if bc == 0 {
		bd = af
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	if eF == 0 {
		bd = af
		goto t
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if kX&15 == 7 {
		bd = af
		goto t
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = int32(uint32(kY)>>20) & 1
t:
	cz = bd
	goto s
aX:
	la = base.B2i32(be == 0)
	if be == 0 {
		A = la
		goto e
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cA = lb & 32
	if cA != 0 {
		r = d
		u = cA
		v = p
		goto c
	}
	C = cA
	D = p
	goto f
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	bf = e + 24
	goto aZ
a0:
	le = m.G1
	if le == 2 {
		goto dq
	}
	bh = c
	cB = 62
	cC = 1
	cD = bf
dr:
	ln = m.G1
	lo = m.G1
	if lo == 2 {
		goto ds
	}
	eG = 0
dt:
	if base.B2i32(ln == 0)|base.B2i32(eG == 0) != 0 {
		goto du
	}
	eI = bh
dv:
	lx = m.G1
	if lx == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lH = m.G1
	if lH == 1 {
		g = d
		h = c
		i = bf
		j = p
		k = 9
		goto a
	}
	B = eJ
	goto a1
dq:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 16
	li = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(bg)))
	lk = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = lj
	cB = lk
	cC = ll
	cD = lm
	goto dr
dx:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = eH
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cD
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	eJ = 0
	goto J
ds:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 4
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	eG = lu
	goto dt
du:
	eH = 0
	m.StepsLeft = b - 1
	lv = Fn10930(m, bh, cB, cC, cD, 10, eH)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		goto dx
	}
	eI = lv
	goto dv
dw:
	eJ = eI
	goto J
a2:
	cE = base.B2i32(B == 10)
	if B == 10 {
		fF = d
		c9 = B
		da = cE
		goto bK
	}
	cF = B & -3
	if cF != 0 {
		r = d
		u = cF
		v = cE
		goto c
	}
	eK = cF
	eL = cE
	goto a3
a4:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = eM
	bj = base.B2i32(eM&1 == 0)
	goto a5
a6:
	if bj != 0 {
		eU = bj
		goto bb
	}
	lL = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = lL
	goto a7
a8:
	eN = 0
	lN = m.G1
	if lN == 2 {
		goto dy
	}
	ag = bk
	cH = 62
	eO = eN
dz:
	lV = m.G1
	if lV == 2 {
		goto dA
	}
	eP = eN
dB:
	l4 = m.G1
	if l4 == 0 {
		goto dC
	}
	ah = eO
dD:
	l5 = m.G1
	eQ = 0
	if base.B2i32(l5 == eQ)|base.B2i32(eP == eQ) != 0 {
		goto dE
	}
	bl = ag
dF:
	l8 = m.G1
	if l8 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mk = m.G1
	if mk == 1 {
		g = d
		h = c
		i = n
		j = bk
		k = 10
		goto a
	}
	bn = cJ
	goto a9
dy:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 12
	lR = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(cG)))
	lT = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	ag = lS
	cH = lT
	eO = lU
	goto dz
dH:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = eR
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ag
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = ah
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 12
	cJ = 0
	goto u
dA:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	eP = l3
	goto dB
dC:
	if ag != 0 {
		ah = 0
		goto dD
	}
	cJ = 1
	goto u
dE:
	eR = 0
	m.StepsLeft = b - 1
	l6 = Fn10906(m, ag, cH, eR)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		goto dH
	}
	bl = l6
	goto dF
dG:
	if bl == 0 {
		bm = ah
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if eS == 0 {
		bm = ah
		goto v
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if l9&15 == 7 {
		bm = ah
		goto v
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = int32(uint32(ma)>>20) & 1
v:
	cJ = bm
	goto u
ba:
	eT = base.B2i32(bn == 0)
	if bn == 0 {
		E = eT
		goto g
	}
	mm = base.B2i32(1 < n)
	if 1 < n {
		bw = mm
		o = eT
		goto l
	}
	q = d
	goto b
bc:
	mo = base.B2i32(n == 0)
	if n == 0 {
		E = mo
		goto g
	}
	eV = n & 2
	if eV != 0 {
		E = eV
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	mp = base.B2i32(eW&31 != 10)
	if eW&31 != 10 {
		E = mp
		goto g
	}
	mq = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = mq
	goto bd
be:
	eX = 0
	ms = m.G1
	if ms == 2 {
		goto dI
	}
	ai = bo
	cL = 62
	eY = eX
dJ:
	mA = m.G1
	if mA == 2 {
		goto dK
	}
	eZ = eX
dL:
	mH = m.G1
	if mH == 0 {
		goto dM
	}
	aj = eY
dN:
	mI = m.G1
	e0 = 0
	if base.B2i32(mI == e0)|base.B2i32(eZ == e0) != 0 {
		goto dO
	}
	bp = ai
dP:
	mL = m.G1
	if mL == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mX = m.G1
	if mX == 1 {
		g = d
		h = c
		i = n
		j = bo
		k = 11
		goto a
	}
	br = cN
	goto bf
dI:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 12
	mw = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(cK)))
	my = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	ai = mx
	cL = my
	eY = mz
	goto dJ
dR:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = e1
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ai
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = aj
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 12
	cN = 0
	goto w
dK:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	eZ = mG
	goto dL
dM:
	if ai != 0 {
		aj = 0
		goto dN
	}
	cN = 1
	goto w
dO:
	e1 = 0
	m.StepsLeft = b - 1
	mJ = Fn10906(m, ai, cL, e1)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		goto dR
	}
	bp = mJ
	goto dP
dQ:
	if bp == 0 {
		bq = aj
		goto x
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	if e2 == 0 {
		bq = aj
		goto x
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if mM&15 == 7 {
		bq = aj
		goto x
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = int32(uint32(mN)>>20) & 1
x:
	cN = bq
	goto w
bg:
	e3 = base.B2i32(br == 0)
	if br == 0 {
		E = e3
		goto g
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	e4 = mZ & 32
	if e4 != 0 {
		bw = e4
		o = e3
		goto l
	}
	q = d
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	bs = e + 24
	goto bi
bj:
	m2 = m.G1
	if m2 == 2 {
		goto dS
	}
	bu = n
	cO = 62
	cP = 1
	cQ = bs
dT:
	nb = m.G1
	nc = m.G1
	if nc == 2 {
		goto dU
	}
	e5 = 0
dV:
	if base.B2i32(nb == 0)|base.B2i32(e5 == 0) != 0 {
		goto dW
	}
	e7 = bu
dX:
	nl = m.G1
	if nl == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nv = m.G1
	if nv == 1 {
		g = d
		h = c
		i = n
		j = bs
		k = 12
		goto a
	}
	F = e8
	goto bk
dS:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 16
	m6 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	m8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	na = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = m7
	cO = m8
	cP = m9
	cQ = na
	goto dT
dZ:
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = e6
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq + 4
	nr = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cQ
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 16
	e8 = 0
	goto K
dU:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 4
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	e5 = ni
	goto dV
dW:
	e6 = 0
	m.StepsLeft = b - 1
	nj = Fn10930(m, bu, cO, cP, cQ, 10, e6)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		goto dZ
	}
	e7 = nj
	goto dX
dY:
	e8 = e7
	goto K
bl:
	if F == 10 {
		fQ = d
		bR = n
		dh = F
		goto bQ
	}
	e9 = F & -3
	if e9 != 0 {
		bw = e9
		o = F
		goto l
	}
	q = d
	goto b
bm:
	bx = bw
	goto bn
bo:
	if bx != 0 {
		fg = bx
		goto bt
	}
	nz = *(*int32)(unsafe.Add(a, _consts[5]))
	by = nz
	goto bp
bq:
	fa = 0
	nB = m.G1
	if nB == 2 {
		goto d0
	}
	ak = by
	cS = 60
	fb = fa
d1:
	nJ = m.G1
	if nJ == 2 {
		goto d2
	}
	fc = fa
d3:
	nQ = m.G1
	if nQ == 0 {
		goto d4
	}
	al = fb
d5:
	nR = m.G1
	fd = 0
	if base.B2i32(nR == fd)|base.B2i32(fc == fd) != 0 {
		goto d6
	}
	bz = ak
d7:
	nU = m.G1
	if nU == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n6 = m.G1
	if n6 == 1 {
		g = d
		h = c
		i = by
		j = o
		k = 13
		goto a
	}
	bB = cU
	goto br
d0:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 12
	nF = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(cR)))
	nH = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	ak = nG
	cS = nH
	fb = nI
	goto d1
d9:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = fe
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ak
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = al
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 12
	cU = 0
	goto y
d2:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	fc = nP
	goto d3
d4:
	if ak != 0 {
		al = 0
		goto d5
	}
	cU = 1
	goto y
d6:
	fe = 0
	m.StepsLeft = b - 1
	nS = Fn10906(m, ak, cS, fe)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		goto d9
	}
	bz = nS
	goto d7
d8:
	if bz == 0 {
		bA = al
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if ff == 0 {
		bA = al
		goto z
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if nV&15 == 7 {
		bA = al
		goto z
	}
	nW = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = int32(uint32(nW)>>20) & 1
z:
	cU = bA
	goto y
bs:
	n8 = base.B2i32(bB == 0)
	if bB == 0 {
		G = n8
		goto h
	}
	n9 = base.B2i32(c < 0)
	if c < 0 {
		r = d
		u = n9
		v = o
		goto c
	}
	q = d
	goto b
bu:
	ob = base.B2i32(c == 0)
	if c == 0 {
		G = ob
		goto h
	}
	fh = c & 2
	if fh != 0 {
		G = fh
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	oc = base.B2i32(fi&31 != 10)
	if fi&31 != 10 {
		G = oc
		goto h
	}
	od = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = od
	goto bv
bw:
	fj = 0
	of = m.G1
	if of == 2 {
		goto ea
	}
	am = bC
	cW = 60
	fk = fj
eb:
	on = m.G1
	if on == 2 {
		goto ec
	}
	fl = fj
ed:
	ou = m.G1
	if ou == 0 {
		goto ee
	}
	an = fk
ef:
	ov = m.G1
	fm = 0
	if base.B2i32(ov == fm)|base.B2i32(fl == fm) != 0 {
		goto eg
	}
	bD = am
eh:
	oy = m.G1
	if oy == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oK = m.G1
	if oK == 1 {
		g = d
		h = c
		i = bC
		j = o
		k = 14
		goto a
	}
	bF = cY
	goto bx
ea:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 12
	oj = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(cV)))
	ol = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	om = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	am = ok
	cW = ol
	fk = om
	goto eb
ej:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = fn
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 4
	oG = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = am
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = an
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 12
	cY = 0
	goto A
ec:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	fl = ot
	goto ed
ee:
	if am != 0 {
		an = 0
		goto ef
	}
	cY = 1
	goto A
eg:
	fn = 0
	m.StepsLeft = b - 1
	ow = Fn10906(m, am, cW, fn)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		goto ej
	}
	bD = ow
	goto eh
ei:
	if bD == 0 {
		bE = an
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	if fo == 0 {
		bE = an
		goto B
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if oz&15 == 7 {
		bE = an
		goto B
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = int32(uint32(oA)>>20) & 1
B:
	cY = bE
	goto A
by:
	oM = base.B2i32(bF == 0)
	if bF == 0 {
		G = oM
		goto h
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	oN = base.B2i32(fp&32 == 0)
	if fp&32 == 0 {
		r = d
		u = oN
		v = o
		goto c
	}
	q = d
	goto b
bz:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	bG = e + 24
	goto bA
bB:
	oQ = m.G1
	if oQ == 2 {
		goto ek
	}
	bI = c
	cZ = 60
	c0 = 1
	c1 = bG
el:
	oZ = m.G1
	o0 = m.G1
	if o0 == 2 {
		goto em
	}
	fq = 0
en:
	if base.B2i32(oZ == 0)|base.B2i32(fq == 0) != 0 {
		goto eo
	}
	fs = bI
ep:
	o9 = m.G1
	if o9 == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	pj = m.G1
	if pj == 1 {
		g = d
		h = c
		i = bG
		j = o
		k = 15
		goto a
	}
	ao = ft
	goto bC
ek:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 16
	oU = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(bH)))
	oW = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = oV
	cZ = oW
	c0 = oX
	c1 = oY
	goto el
er:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = fr
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 4
	pf = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = c1
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 16
	ft = 0
	goto L
em:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	fq = o6
	goto en
eo:
	fr = 0
	m.StepsLeft = b - 1
	o7 = Fn10930(m, bI, cZ, c0, c1, 10, fr)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		goto er
	}
	fs = o7
	goto ep
eq:
	ft = fs
	goto L
bD:
	if ao == 10 {
		f1 = d
		do = ao
		dp = o
		goto bW
	}
	fu = ao & -3
	if fu != 0 {
		r = d
		u = fu
		v = o
		goto c
	}
	q = d
	goto b
bF:
	pm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bL = pm
	goto bG
bH:
	c3 = 0
	po = m.G1
	if po == 2 {
		goto es
	}
	bM = bK
	bN = bL
	c4 = 25226624
	fv = c3
	c5 = c3
et:
	py = m.G1
	if py == 2 {
		goto eu
	}
	c6 = c3
ev:
	pF = m.G1
	if pF == 0 {
		goto ew
	}
	H = fv
ex:
	pH = m.G1
	fx = 0
	if base.B2i32(pH == fx)|base.B2i32(c6 == fx) != 0 {
		goto ey
	}
	c7 = bN
ez:
	pK = m.G1
	if pK == 0 {
		goto eA
	}
	fz = bM
	c8 = c5
eB:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(c6 == 1) != 0 {
		goto eC
	}
eD:
	pO = m.G1
	if pO == 0 {
		goto eE
	}
eF:
	pY = m.G1
	if pY == 1 {
		g = bL
		h = c
		i = bK
		j = c2
		k = 16
		goto a
	}
	goto bI
es:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 20
	ps = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(ap)))
	pu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	px = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bM = pt
	bN = px
	c4 = pu
	fv = pv
	c5 = pw
	goto et
M:
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = fE
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 4
	pU = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fB
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = fD
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 20
	goto eF
eu:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 4
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	c6 = pE
	goto ev
ew:
	pG = m.G0
	fw = pG - 16
	m.G0 = fw
	H = fw
	goto ex
ey:
	m.StepsLeft = b - 1
	pI = Fn4517(m, bN)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		fB = bM
		fC = bN
		fD = c5
		fE = 0
		goto M
	}
	c7 = pI
	goto ez
eA:
	pL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	fy = Fn7656(m, bM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(H))) = fy
	fz = fy
	c8 = pL
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn5099(m, c8, 25208123, H)
	a = m.M
	b = m.StepsLeft
	fA = 1
	pN = m.G1
	if pN == fA {
		fB = fz
		fC = c7
		fD = c8
		fE = fA
		goto M
	}
	goto eD
eE:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	p1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = p1
	goto bM
bN:
	db = 0
	p3 = m.G1
	if p3 == 2 {
		goto eG
	}
	bP = c
	bQ = bO
	dc = 25226624
	fG = db
	dd = db
eH:
	qd = m.G1
	if qd == 2 {
		goto eI
	}
	de = db
eJ:
	qk = m.G1
	if qk == 0 {
		goto eK
	}
	I = fG
eL:
	qm = m.G1
	fI = 0
	if base.B2i32(qm == fI)|base.B2i32(de == fI) != 0 {
		goto eM
	}
	df = bQ
eN:
	qp = m.G1
	if qp == 0 {
		goto eO
	}
	fK = bP
	dg = dd
eP:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(de == 1) != 0 {
		goto eQ
	}
eR:
	qt = m.G1
	if qt == 0 {
		goto eS
	}
eT:
	qD = m.G1
	if qD == 1 {
		g = bO
		h = c
		i = c9
		j = da
		k = 17
		goto a
	}
	goto bO
eG:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 20
	p7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(p7)))
	p8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	p9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	qb = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	qc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bP = p8
	bQ = qc
	dc = p9
	fG = qa
	dd = qb
	goto eH
N:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = fP
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(as))) = fM
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = fO
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 20
	goto eT
eI:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	de = qj
	goto eJ
eK:
	ql = m.G0
	fH = ql - 16
	m.G0 = fH
	I = fH
	goto eL
eM:
	m.StepsLeft = b - 1
	qn = Fn4517(m, bQ)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		fM = bP
		fN = bQ
		fO = dd
		fP = 0
		goto N
	}
	df = qn
	goto eN
eO:
	qq = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	fJ = Fn7656(m, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(I))) = fJ
	fK = fJ
	dg = qq
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn5099(m, dg, 25208123, I)
	a = m.M
	b = m.StepsLeft
	fL = 1
	qs = m.G1
	if qs == fL {
		fM = fK
		fN = df
		fO = dg
		fP = fL
		goto N
	}
	goto eR
eS:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	qG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bS = qG
	goto bS
bT:
	di = 0
	qI = m.G1
	if qI == 2 {
		goto eU
	}
	bT = bR
	bU = bS
	dj = 25226624
	fR = di
	dk = di
eV:
	qS = m.G1
	if qS == 2 {
		goto eW
	}
	dl = di
eX:
	qZ = m.G1
	if qZ == 0 {
		goto eY
	}
	J = fR
eZ:
	q1 = m.G1
	fT = 0
	if base.B2i32(q1 == fT)|base.B2i32(dl == fT) != 0 {
		goto e0
	}
	dm = bU
e1:
	q4 = m.G1
	if q4 == 0 {
		goto e2
	}
	fV = bT
	dn = dk
e3:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(dl == 1) != 0 {
		goto e4
	}
e5:
	q8 = m.G1
	if q8 == 0 {
		goto e6
	}
e7:
	ri = m.G1
	if ri == 1 {
		g = bS
		h = c
		i = bR
		j = dh
		k = 18
		goto a
	}
	goto bU
eU:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 20
	qM = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(at)))
	qO = *(*int32)(unsafe.Add(a, uint32(at)+8))
	qP = *(*int32)(unsafe.Add(a, uint32(at)+12))
	qQ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	qR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bT = qN
	bU = qR
	dj = qO
	fR = qP
	dk = qQ
	goto eV
O:
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = f0
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 4
	re = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(au))) = fX
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = fZ
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 20
	goto e7
eW:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 4
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	dl = qY
	goto eX
eY:
	q0 = m.G0
	fS = q0 - 16
	m.G0 = fS
	J = fS
	goto eZ
e0:
	m.StepsLeft = b - 1
	q2 = Fn4517(m, bU)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		fX = bT
		fY = bU
		fZ = dk
		f0 = 0
		goto O
	}
	dm = q2
	goto e1
e2:
	q5 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	fU = Fn7656(m, bT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(J))) = fU
	fV = fU
	dn = q5
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn5099(m, dn, 25208123, J)
	a = m.M
	b = m.StepsLeft
	fW = 1
	q7 = m.G1
	if q7 == fW {
		fX = fV
		fY = dm
		fZ = dn
		f0 = fW
		goto O
	}
	goto e5
e6:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	rl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bV = rl
	goto bY
bZ:
	dq = 0
	rn = m.G1
	if rn == 2 {
		goto e8
	}
	bW = c
	bX = bV
	dr = 25226624
	f2 = dq
	ds = dq
e9:
	rx = m.G1
	if rx == 2 {
		goto fa
	}
	dt = dq
fb:
	rE = m.G1
	if rE == 0 {
		goto fc
	}
	K = f2
fd:
	rG = m.G1
	f4 = 0
	if base.B2i32(rG == f4)|base.B2i32(dt == f4) != 0 {
		goto fe
	}
	du = bX
ff:
	rJ = m.G1
	if rJ == 0 {
		goto fg
	}
	f6 = bW
	dv = ds
fh:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(dt == 1) != 0 {
		goto fi
	}
fj:
	rN = m.G1
	if rN == 0 {
		goto fk
	}
fl:
	rX = m.G1
	if rX == 1 {
		g = bV
		h = c
		i = do
		j = dp
		k = 19
		goto a
	}
	goto b0
e8:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 20
	rr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(rr)))
	rs = *(*int32)(unsafe.Add(a, uint32(av)))
	rt = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ru = *(*int32)(unsafe.Add(a, uint32(av)+12))
	rv = *(*int32)(unsafe.Add(a, uint32(av)+16))
	rw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bW = rs
	bX = rw
	dr = rt
	f2 = ru
	ds = rv
	goto e9
P:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = gb
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = f8
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = f9
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = ga
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 20
	goto fl
fa:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	dt = rD
	goto fb
fc:
	rF = m.G0
	f3 = rF - 16
	m.G0 = f3
	K = f3
	goto fd
fe:
	m.StepsLeft = b - 1
	rH = Fn4517(m, bX)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		f8 = bW
		f9 = bX
		ga = ds
		gb = 0
		goto P
	}
	du = rH
	goto ff
fg:
	rK = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	f5 = Fn7656(m, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(K))) = f5
	f6 = f5
	dv = rK
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn5099(m, dv, 25208123, K)
	a = m.M
	b = m.StepsLeft
	f7 = 1
	rM = m.G1
	if rM == f7 {
		f8 = f6
		f9 = du
		ga = dv
		gb = f7
		goto P
	}
	goto fj
fk:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	r0 = base.B2i32(c == 0)
	if c == 0 {
		bY = r0
		goto k
	}
	gc = c & 3
	if gc != 0 {
		bY = gc
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	r1 = base.B2i32(gd&31 != 4)
	if gd&31 != 4 {
		bY = r1
		goto k
	}
	sg = *(*float64)(unsafe.Add(a, uint32(c+12)))
	ge = base.F64_ne(base.F64_abs(sg), math.Float64frombits(uint64(0x7ff0000000000000)))
	if ge != 0 {
		bY = ge
		goto k
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = r2
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	dw = bY
	goto b3
b4:
	gf = 1
	m.StepsLeft = b - 1
	r4 = Fn10915(m, r, 45, gf, e)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == gf {
		g = r
		h = c
		i = dw
		j = v
		k = 20
		goto a
	}
	gg = r4
	goto b5
b6:
	m.G0 = e + 32
	m.StepsLeft = b
	return q
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eT = 25240420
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
	at = 25253768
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
	y = 25303439
	F = t
	goto b
bl:
	E = d
	y = 25303525
	F = t
	goto b
bm:
	E = d
	y = 25303614
	F = t
	goto b
bj:
	E = d
	y = 25263213
	F = t
	goto b
bi:
	E = d
	y = 25256921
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
	bq = 25294965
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
	f1 = Fn6355(m, az)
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
	ga = Fn5098(m, bx, by, bv, bu, aB, bq, ay)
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
	Fn7872(m, bA, de, 25216895, ac)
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
	g8 = Fn6833(m, f, g7)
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
	ha = Fn6834(m, f, g9)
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
	Fn7872(m, O, dO, 25216895, af)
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
	Fn8000(m, O, 15527, 25194606, aR, I)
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
	Fn8000(m, O, 15529, 25289184, bU, bW)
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
	h1 = Fn7443(m, aS, 26, 32, 4)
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
	h8 = Fn6834(m, B, h7)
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
	Fn7872(m, P, eb, 25216895, ak)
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
	Fn8000(m, P, 15527, 25194606, a3, J)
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
	Fn8000(m, P, 15529, 25289184, ca, cc)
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
	i0 = Fn7443(m, a5, 25, 32, 4)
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
	y = 25180175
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
	i9 = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(i9) <= uint32(ap) {
		cm = ba
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, _consts[88]))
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
	co = 25185287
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
	jL = Fn6355(m, be)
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
	jU = Fn5098(m, cv, cw, ct, cs, bg, co, bd)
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
	kb = Fn7443(m, bi, 27, 32, 4)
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
	kj = Fn7443(m, bk, 28, 32, 4)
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
	kr = Fn7443(m, bn, 29, 40, 4)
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
	kz = Fn7443(m, bp, 30, 32, 4)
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
	Fn7851(m, c, e, y)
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
	kK = Fn7443(m, cA, 108, 24, 4)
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
func Fn10532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, eM, eN, eO, eP, eQ, d, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, S, L, B, aH, cR, ac, aI int32
	var ad, ae, cS, af, ag, ah, T, cT, H, aJ, aK, e9, fa, fb, fc, fd int32
	var fe, ff, f, fg, fh, U, bM, am, cU, a7, a8, a9, ba, bb, bc, an int32
	var bN, ai, g, fi, fj, bd, fk, cV, bO, fl, cW, fm, fn, cX, fo, fp int32
	var aL, fq, cY, fr, fs, cZ, ft, c0, c1, fu, fv, bP, fw, fx, c2, bQ int32
	var c3, aM, be, fy, fz, fA, C, fB, ao, c4, fC, c5, c6, c7, c8, c9 int32
	var da, db, X, ap, aq, dc, aj, R, dd, bf, de, bR, bS, bT, fD, df int32
	var dg, fE, bg, aN, Y, fF, N, fG, fH, bh, fI, bi, fJ, dh, bj, fK int32
	var bU, ar, di, dj, dk, dl, bV, dm, dn, do, bW, dp, dq, fL, aO, bX int32
	var bY, ak, Z, O, fM, bk, fN, fO, fP, fQ, fR, bl, fS, fT, fU, fV int32
	var bm, bZ, dr, ds, fW, fX, fY, fZ, f0, f1, f2, dt, f3, f4, f5, b0 int32
	var b1, f6, du, f7, f8, dv, f9, ga, gb, gc, gd, ge, gf, bn, gg, gh int32
	var gi, dw, gj, D, gk, dx, gl, gm, as, gn, gp, dy, dz, b2, b3, b4 int32
	var aP, gq, gr, gs, bo, gt, dA, gu, b5, b6, gv, gw, aQ, gx, gy, gz int32
	var dB, gA, dC, gB, dD, b7, b8, b9, ca, cb, cc, gC, dE, cd, dF, dG int32
	var gD, dH, bp, bq, E, at, A, au, av, aw, ax, ay, I, J, az, gE int32
	var F, gF, gG, gH, c, gI, dI, dJ, dK, ce, br, gJ, gK, gL, bs, gM int32
	var bt, gN, dL, dM, V, dN, aa, aR, dO, bu, cf, dP, bv, gO, dQ, dR int32
	var gP, bw, aA, W, gQ, dS, P, gR, bx, gS, by, gT, dT, bz, gU, cg int32
	var aB, dU, dV, dW, dX, ch, dY, dZ, d0, ci, d1, d2, gV, aS, cj, ck int32
	var Q, al, ab, gW, bA, gX, gY, gZ, g0, g1, bB, g2, g3, g4, g5, bC int32
	var cl, d3, d4, g6, g7, g8, g9, ha, hb, hc, d5, hd, he, hf, cm, cn int32
	var hg, d6, hh, hi, d7, hj, hk, hl, hm, hn, ho, hp, bD, hq, hr, hs int32
	var d8, ht, G, hu, d9, hv, hw, aT, hx, hy, hz, ea, co, cp, aU, hA int32
	var hB, hC, bE, hD, eb, hE, cq, cr, hF, hG, aV, hH, hI, hJ, ec, hK int32
	var hL, ed, aC, cs, aW, aX, aY, aZ, hM, hN, a0, hO, hP, hQ, ee, ct int32
	var ef, eg, eh, ei, ej, cu, ek, cv, cw, cx, cy, hR, cz, hS, el, a1 int32
	var em, en, eo, cA, cB, bF, hT, bG, cC, ep, hU, bH, hV, hW, hX, cD int32
	var cE, cF, hY, bI, aD, bJ, a2, bK, hZ, h0, h1, cG, h2, cH, h3, h4 int32
	var aE, h5, h6, h7, h8, h9, aF, ia, ib, ic, id, ie, ig, K, eq, cI int32
	var er, es, et, ih, ii, ij, ik, il, im, in, eu, io, ip, iq, ev, ew int32
	var ex, ir, cJ, ey, cK, is, ez, eA, bL, a3, cL, eB, it, iu, iv, cM int32
	var iw, eC, ix, iy, iz, eD, eE, iA, cN, eF, iB, iC, iD, eG, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, aG, iM, iN, iO, iP, iQ, iR, iS, eH, eI int32
	var eJ, eK, iT, cO, cP, cQ, iU, eL, a4, iV, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, iW, iX, iY, iZ, i0 int32
	var i1, e, i2, i3, i4 int32
	var i5, a5, a6, i6 int64
	h = 0
	eM = m.G1
	if eM == 2 {
		goto u
	}
	S = l0
	L = l1
	B = l2
	aH = h
	cR = h
	ac = h
	aI = h
	ad = h
	ae = h
	cS = h
	af = h
	ag = h
	ah = h
	T = h
	cT = h
	H = h
	aJ = h
	aK = h
v:
	e9 = m.G1
	if e9 == 2 {
		goto w
	}
	f = h
x:
	fg = m.G1
	if fg == 0 {
		goto y
	}
	bN = cR
	ai = cS
	g = cT
z:
	fi = m.G1
	if fi == 0 {
		goto A
	}
	bd = bN
B:
	fk = m.G1
	if bd != 0 {
		goto C
	}
	cV = 1
D:
	bO = 0
	fl = m.G1
	if base.B2i32(fl == bO)|base.B2i32(f == bO) != 0 {
		goto E
	}
	cW = bO
F:
	if cW != 0 {
		goto G
	}
	cX = bd
H:
	fo = m.G1
	if fo == 0 {
		goto I
	}
	aL = cX
J:
	fq = m.G1
	if aL != 0 {
		goto K
	}
	cY = 1
L:
	if cY != 0 {
		goto M
	}
	c1 = aL
N:
	fu = m.G1
	if fu == 0 {
		goto O
	}
	bP = c1
P:
	fw = m.G1
	if fw == 0 {
		goto Q
	}
	aM = aH
	be = bP
R:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 2) != 0 {
		goto S
	}
	C = aI
T:
	fB = m.G1
	if fB == 0 {
		goto U
	}
	c9 = S
	da = L
	db = aM
	X = be
	ap = aJ
	aq = aK
V:
	dc = c9
	aj = da
	R = db
	dd = ac
	bf = ad
	de = ae
	bR = af
	bS = ag
	bT = ah
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto X
	}
	bg = dc
	aN = dd
	Y = de
Y:
	fF = m.G1
	if fF == 0 {
		goto Z
	}
	bY = bg
	ak = bR
	Z = bS
	O = bT
aa:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
	D = bY
ac:
	gk = m.G1
	if gk == 0 {
		goto ad
	}
	b4 = aN
	aP = bf
ae:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	gs = m.G1
	if gs != 0 {
		goto ah
	}
	bo = base.B2i32(D == 0)
ai:
	gt = m.G1
	if gt == 0 {
		goto aj
	}
	b6 = bo
ak:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(f == 5) != 0 {
		goto al
	}
am:
	aQ = b6
i:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
	dB = D
ao:
	gA = m.G1
	if gA == 0 {
		goto ap
	}
	dD = dB
aq:
	b7 = dD
	b8 = aQ
	b9 = aP
	ca = ak
	cb = Z
	cc = O
ar:
	gC = m.G1
	if gC == 0 {
		goto as
	}
	dF = aj
	dG = R
at:
	gD = m.G1
	if gD != 0 {
		goto au
	}
	dH = 1
av:
	bp = dF
	bq = dG
	E = X
	at = b8
	A = C
	au = b9
	av = Y
	aw = ca
	ax = cb
	ay = cc
	I = ap
	J = aq
	az = dH
k:
	gE = m.G1
	if gE != 0 {
		goto aw
	}
	F = B & 255
ax:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 7) != 0 {
		goto ay
	}
	c = bq
az:
	gI = m.G1
	if gI == 0 {
		goto aA
	}
	br = bp
aB:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 8) != 0 {
		goto aC
	}
	bs = br
aD:
	gM = m.G1
	if gM == 0 {
		goto aE
	}
	bt = az
aF:
	gN = m.G1
	if gN == 0 {
		goto aG
	}
	dL = bt
	dM = at
aH:
	V = dL
	dN = bs
	aa = dM
	aR = au
	dO = av
	bu = aw
	cf = ax
	dP = ay
	bv = H
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = m.G1
	if gO == 0 {
		goto aJ
	}
	bw = dN
	aA = dO
	W = dP
aK:
	gQ = m.G1
	if gQ == 0 {
		goto aL
	}
	ck = bw
	Q = bu
	al = cf
	ab = bv
aM:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 9) != 0 {
		goto aN
	}
	G = ck
aO:
	hu = m.G1
	if hu == 0 {
		goto aP
	}
	cp = aR
	aU = aA
aQ:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 10) != 0 {
		goto aR
	}
aS:
	hC = m.G1
	if hC != 0 {
		goto aT
	}
	bE = base.B2i32(G == 0)
aU:
	hD = m.G1
	if hD == 0 {
		goto aV
	}
	cr = bE
aW:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 11) != 0 {
		goto aX
	}
aY:
	aV = cr
j:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
	ec = G
a0:
	hK = m.G1
	if hK == 0 {
		goto a1
	}
	ed = ec
a2:
	aC = ed
	cs = aV
	aW = aU
	aX = Q
	aY = al
	aZ = ab
l:
	hM = m.G1
	if hM == 0 {
		goto a3
	}
	a0 = cs
a4:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 13) != 0 {
		goto a5
	}
a6:
	hQ = m.G1
	if hQ == 0 {
		goto a7
	}
	ef = V
	eg = aa
a8:
	eh = ef
	ei = aC
	ej = eg
	cu = a0
	ek = aW
	cv = aX
	cw = aY
	cx = W
	cy = aZ
a9:
	hR = m.G1
	if hR == 0 {
		goto ba
	}
	cz = eh
bb:
	hS = m.G1
	if hS == 0 {
		goto bc
	}
	el = cz
bd:
	a1 = el
	em = ei
	en = E
	eo = ej
	cA = A
	cB = ek
	bF = g
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = m.G1
	if hT == 0 {
		goto bf
	}
	bI = em
	aD = en
	bJ = eo
	a2 = cA
	bK = cB
bg:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 14) != 0 {
		goto bh
	}
	cG = bI
bi:
	h2 = m.G1
	if base.B2i32(h2 == 0)&base.B2i32(cG != -1) != 0 {
		goto bj
	}
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(f == 15) != 0 {
		goto bk
	}
bl:
	iQ = m.G1
	if iQ == 0 {
		goto bm
	}
bn:
	iR = m.G1
	if iR == 0 {
		goto bo
	}
	eH = F
bp:
	eI = aD
	eJ = a2
	eK = eH
bq:
	iT = m.G1
	if iT == 0 {
		goto br
	}
	cO = c
	cP = eI
	cQ = eJ
m:
	iU = m.G1
	if iU == 0 {
		goto bs
	}
	eL = cO
bt:
	a4 = eL
b:
	iV = m.G1
	if iV == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 72
	eQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = eR
	L = e8
	B = eS
	aH = eT
	cR = eU
	ac = eV
	aI = eW
	ad = eX
	ae = eY
	cS = eZ
	af = e0
	ag = e1
	ah = e2
	T = e3
	cT = e4
	H = e5
	aJ = e6
	aK = e7
	goto v
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = z
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = y
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 72
	m.StepsLeft = b
	return 0
w:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	f = ff
	goto x
y:
	fh = m.G0
	U = fh - 144
	m.G0 = U
	bM = -1
	am = B & 32512
	if uint32(am) <= 4095 {
		goto bv
	}
	if am == 4096 {
		goto c
	}
	if am == 16384 {
		goto c
	}
	if am != 8192 {
		an = bM
		goto d
	}
c:
	cU = 98304
	if B&cU == cU {
		an = bM
		goto d
	}
	if B&32768 != 0 {
		goto bw
	}
	a7 = 0
bx:
	if B&65536 != 0 {
		goto by
	}
	a8 = a7
bz:
	if B&1048576 != 0 {
		goto bA
	}
	a9 = a8
bB:
	if B&4096 != 0 {
		goto bC
	}
	ba = a9
bD:
	if B&8192 != 0 {
		goto bE
	}
	bb = ba
bF:
	if B&16384 != 0 {
		goto bG
	}
	bc = bb
bH:
	if B&256 == 0 {
		an = bc
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U+bc<<2))) = 25266706
	an = bc + 1
d:
	bN = base.B2i32(an != -1)
	ai = U
	g = an
	goto z
bv:
	if am == 0 {
		goto c
	}
	if am == 256 {
		goto c
	}
	an = bM
	goto d
bw:
	*(*int32)(unsafe.Add(a, uint32(U))) = 25265884
	a7 = 1
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(U+a7<<2))) = 25265900
	a8 = a7 + 1
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(U+a8<<2))) = 25258538
	a9 = a8 + 1
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(U+a9<<2))) = 25266724
	ba = a9 + 1
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(U+ba<<2))) = 25266695
	bb = ba + 1
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(U+bb<<2))) = 25266726
	bc = bb + 1
	goto bH
A:
	if bN != 0 {
		fj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
		bd = base.B2i32(fj == 0)
		goto B
	}
	a4 = 0
	goto b
C:
	cV = fk
	goto D
E:
	cW = cV
	goto F
G:
	m.StepsLeft = b - 1
	fm = Fn4624(m, S)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = S
		j = L
		k = aH
		l = bd
		n = ac
		o = aI
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = T
		v = g
		w = H
		x = aJ
		y = aK
		z = 0
		goto a
	}
	cX = fm
	goto H
I:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aL = base.B2i32(fp == 0)
	goto J
K:
	cY = fq
	goto L
M:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 1) != 0 {
		goto bI
	}
	c0 = aL
bJ:
	c1 = c0
	goto N
bI:
	m.StepsLeft = b - 1
	fs = Fn4624(m, L)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	ft = m.G1
	if ft == cZ {
		i = S
		j = L
		k = aH
		l = aL
		n = ac
		o = aI
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = T
		v = g
		w = H
		x = aJ
		y = aK
		z = cZ
		goto a
	}
	c0 = fs
	goto bJ
O:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bP = fv
	goto P
Q:
	if bP != 0 {
		goto bK
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fx == 0 {
		c2 = 25404899
		bQ = 0
		bp = L
		bq = aH
		E = bQ
		at = ac
		A = bQ
		au = ad
		av = ae
		aw = af
		ax = ag
		ay = ah
		I = c2
		J = c2
		az = bQ
		goto k
	}
bK:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+140)) = c3
	aM = c3
	be = ai + 140
	goto R
S:
	m.StepsLeft = b - 1
	fz = Fn10535(m, S, L, 4932, be)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = S
		j = L
		k = aM
		l = be
		n = ac
		o = aI
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = T
		v = g
		w = H
		x = aJ
		y = aK
		z = 2
		goto a
	}
	C = fz
	goto T
U:
	ao = *(*int32)(unsafe.Add(a, uint32(ai)+140))
	if C < 0 {
		goto bL
	}
	c4 = 4
	fC = *(*int32)(unsafe.Add(a, uint32(ao+C<<2-c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(fC+c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if C == 0 {
		goto bM
	}
	c9 = c6
	da = C
	db = ao
	X = ao
	ap = c7
	aq = c5
	goto V
bL:
	m.StepsLeft = b - 1
	Fn5863(m, ao, C<<2)
	a = m.M
	b = m.StepsLeft
	a4 = aM
	goto b
bM:
	c8 = 0
	bp = L
	bq = aM
	E = ao
	at = ac
	A = c8
	au = ad
	av = ae
	aw = af
	ax = ag
	ay = ah
	I = c7
	J = c5
	az = c8
	goto k
X:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	dg = df + 12
	fE = *(*int32)(unsafe.Add(a, uint32(dg)))
	bg = df
	aN = fE
	Y = dg
	goto Y
Z:
	if aN != 0 {
		b7 = bg
		b8 = aN
		b9 = bf
		ca = bR
		cb = bS
		cc = bT
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	fG = base.B2i32(N == 0)
	if N == 0 {
		cO = R
		cP = X
		cQ = C
		goto m
	}
	if N&3 == 0 {
		ar = N
		goto e
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if fH == 0 {
		goto bN
	}
	bh = N + 1
	if bh&3 == 0 {
		ar = bh
		goto e
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if fI == 0 {
		aO = bh
		goto f
	}
	bi = N + 2
	if bi&3 == 0 {
		ar = bi
		goto e
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if fJ == 0 {
		aO = bi
		goto f
	}
	dh = 3
	bj = N + dh
	if bj&dh == 0 {
		ar = bj
		goto e
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if fK == 0 {
		aO = bj
		goto f
	}
	bU = N + 4
	if bU&3 != 0 {
		aO = bU
		goto f
	}
	ar = bU
e:
	di = ar - 5
	dj = ar - 4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = 4
	dl = di + dk
	bV = dj + dk
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	dn = -2139062144
	if (16843008-dm|dm)&dn == dn {
		di = dl
		dj = bV
		goto bO
	}
	do = dl
	bW = bV
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 1
	dq = do + dp
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fL != 0 {
		do = dq
		bW = bW + dp
		goto bP
	}
	aO = dq
f:
	bX = aO - N
bQ:
	bY = fG
	ak = N
	Z = bX + 10
	O = bX
	goto aa
bN:
	bX = 0
	goto bQ
ab:
	bk = 0
	fN = m.G1
	if fN == 2 {
		goto bR
	}
	bm = bk
	bZ = Z
	dr = bk
	ds = bk
bS:
	fW = m.G1
	if fW == 2 {
		goto bT
	}
	dt = bk
bU:
	f3 = m.G1
	if f3 == 0 {
		goto bV
	}
	b0 = dr
	b1 = ds
bW:
	f6 = m.G1
	du = 0
	if base.B2i32(f6 == du)|base.B2i32(dt == du) != 0 {
		goto bX
	}
	dv = bm
bY:
	f9 = m.G1
	if f9 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gj = m.G1
	if gj == 1 {
		i = bY
		j = aj
		k = R
		l = X
		n = aN
		o = C
		p = bf
		q = Y
		r = ak
		s = Z
		t = O
		u = T
		v = g
		w = H
		x = ap
		y = aq
		z = 3
		goto a
	}
	D = dw
	goto ac
bR:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 16
	fR = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bl)))
	fT = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = fS
	bZ = fT
	dr = fV
	ds = fU
	goto bS
b0:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	dw = 0
	goto n
bT:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	dt = f2
	goto bU
bV:
	f4 = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	f5 = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	b0 = f4
	b1 = f5
	goto bW
bX:
	m.StepsLeft = b - 1
	f7 = Fn9554(m, b0, bm, bZ, b1)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto b0
	}
	dv = f7
	goto bY
bZ:
	dw = dv
	goto n
ad:
	dx = D + 16
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if gl&32 != 0 {
		goto b1
	}
	as = dx
b2:
	gn = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(as)+8)) = uint16(gn)
	i5 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(as))) = i5
	gp = base.B2i32(O == 0)
	if O == 0 {
		b2 = as
		b3 = gp
		goto o
	}
	dy = base.B2i32(O == 0)
	if O == 0 {
		b2 = as
		b3 = dy
		goto o
	}
	dz = as + 10
	base.MemoryCopy(m, dz, ak, O)
	b2 = dz
	b3 = dy
o:
	b4 = b2
	aP = b3
	goto ae
b1:
	gm = *(*int32)(unsafe.Add(a, uint32(dx)))
	as = gm
	goto b2
af:
	m.StepsLeft = b - 1
	Fn9595(m, D, Z)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		i = D
		j = aj
		k = R
		l = X
		n = b4
		o = C
		p = aP
		q = Y
		r = ak
		s = Z
		t = O
		u = T
		v = g
		w = H
		x = ap
		y = aq
		z = 4
		goto a
	}
	goto ag
ah:
	bo = b4
	goto ai
aj:
	if bo != 0 {
		aQ = bo
		goto i
	}
	dA = D & 3
	if dA != 0 {
		aQ = dA
		goto i
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	b5 = gu & 8
	if b5 != 0 {
		aQ = b5
		goto i
	}
	b6 = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn10641(m, D)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		i = D
		j = aj
		k = R
		l = X
		n = b6
		o = C
		p = aP
		q = Y
		r = ak
		s = Z
		t = O
		u = T
		v = g
		w = H
		x = ap
		y = aq
		z = 5
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	gy = Fn7299(m, D)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		i = D
		j = aj
		k = R
		l = X
		n = aQ
		o = C
		p = aP
		q = Y
		r = ak
		s = Z
		t = O
		u = T
		v = g
		w = H
		x = ap
		y = aq
		z = 6
		goto a
	}
	dB = gy
	goto ao
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	gB = base.B2i32(dC == 0)
	if dC == 0 {
		cO = R
		cP = X
		cQ = C
		goto m
	}
	dD = gB
	goto aq
as:
	dE = R + 4
	cd = aj - 1
	if cd != 0 {
		dc = b7
		aj = cd
		R = dE
		dd = b8
		bf = b9
		de = Y
		bR = ca
		bS = cb
		bT = cc
		goto W
	}
	dF = cd
	dG = dE
	goto at
au:
	dH = b7
	goto av
aw:
	F = T
	goto ax
ay:
	m.StepsLeft = b - 1
	gG = Fn5838(m, 108)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		i = az
		j = bp
		k = bq
		l = E
		n = at
		o = A
		p = au
		q = av
		r = aw
		s = ax
		t = ay
		u = F
		v = g
		w = H
		x = I
		y = J
		z = 7
		goto a
	}
	c = gG
	goto az
aA:
	dI = 25404899
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dI
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dJ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dJ
	dK = 1
	if A <= dK {
		goto b3
	}
	ce = A
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ce
	br = ce
	goto aB
b3:
	ce = dK
	goto b4
aC:
	m.StepsLeft = b - 1
	gK = Fn5762(m, br, 24)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		i = az
		j = br
		k = c
		l = E
		n = at
		o = A
		p = au
		q = av
		r = aw
		s = ax
		t = ay
		u = F
		v = g
		w = H
		x = I
		y = J
		z = 8
		goto a
	}
	bs = gK
	goto aD
aE:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bs
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = a6
	bt = base.B2i32(az == 0)
	goto aF
aG:
	if bt != 0 {
		eh = bt
		ei = bs
		ej = at
		cu = au
		ek = av
		cv = aw
		cw = ax
		cx = ay
		cy = H
		goto a9
	}
	dL = E
	dM = A
	goto aH
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	dR = dQ + 12
	gP = *(*int32)(unsafe.Add(a, uint32(dR)))
	bw = gP
	aA = dQ
	W = dR
	goto aK
aL:
	if bw != 0 {
		aC = bw
		cs = aR
		aW = aA
		aX = bu
		aY = cf
		aZ = bv
		goto l
	}
	dS = aA + 8
	P = *(*int32)(unsafe.Add(a, uint32(dS)))
	if P == 0 {
		goto b5
	}
	if P&3 == 0 {
		aB = P
		goto g
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if gR == 0 {
		goto b6
	}
	bx = P + 1
	if bx&3 == 0 {
		aB = bx
		goto g
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gS == 0 {
		aS = bx
		goto h
	}
	by = P + 2
	if by&3 == 0 {
		aB = by
		goto g
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gT == 0 {
		aS = by
		goto h
	}
	dT = 3
	bz = P + dT
	if bz&dT == 0 {
		aB = bz
		goto g
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if gU == 0 {
		aS = bz
		goto h
	}
	cg = P + 4
	if cg&3 != 0 {
		aS = cg
		goto h
	}
	aB = cg
g:
	dU = aB - 5
	dV = aB - 4
b7:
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
		goto b7
	}
	d0 = dX
	ci = ch
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 1
	d2 = d0 + d1
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gV != 0 {
		d0 = d2
		ci = ci + d1
		goto b8
	}
	aS = d2
h:
	cj = aS - P
b9:
	ck = dS
	Q = cj
	al = P
	ab = cj + 10
	goto aM
b5:
	aC = 0
	cs = aR
	aW = aA
	aX = bu
	aY = P
	aZ = bv
	goto l
b6:
	cj = 0
	goto b9
aN:
	bA = 0
	gX = m.G1
	if gX == 2 {
		goto ca
	}
	bC = bA
	cl = ab
	d3 = bA
	d4 = bA
cb:
	g6 = m.G1
	if g6 == 2 {
		goto cc
	}
	d5 = bA
cd:
	hd = m.G1
	if hd == 0 {
		goto ce
	}
	cm = d3
	cn = d4
cf:
	hg = m.G1
	d6 = 0
	if base.B2i32(hg == d6)|base.B2i32(d5 == d6) != 0 {
		goto cg
	}
	d7 = bC
ch:
	hj = m.G1
	if hj == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ht = m.G1
	if ht == 1 {
		i = V
		j = ck
		k = c
		l = E
		n = aa
		o = A
		p = aR
		q = aA
		r = Q
		s = al
		t = W
		u = F
		v = g
		w = ab
		x = I
		y = J
		z = 9
		goto a
	}
	G = d8
	goto aO
ca:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = g2
	cl = g3
	d3 = g5
	d4 = g4
	goto cb
cj:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cm
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	d8 = 0
	goto p
cc:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	d5 = hc
	goto cd
ce:
	he = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	hf = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	cm = he
	cn = hf
	goto cf
cg:
	m.StepsLeft = b - 1
	hh = Fn9554(m, cm, bC, cl, cn)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto cj
	}
	d7 = hh
	goto ch
ci:
	d8 = d7
	goto p
aP:
	d9 = G + 16
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if hv&32 != 0 {
		goto ck
	}
	aT = d9
cl:
	hx = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(aT)+8)) = uint16(hx)
	i6 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(aT))) = i6
	hy = base.B2i32(Q == 0)
	if Q == 0 {
		co = hy
		goto q
	}
	hz = base.B2i32(Q == 0)
	if Q == 0 {
		co = hz
		goto q
	}
	ea = aT + 10
	base.MemoryCopy(m, ea, al, Q)
	co = ea
q:
	cp = co
	aU = aT
	goto aQ
ck:
	hw = *(*int32)(unsafe.Add(a, uint32(d9)))
	aT = hw
	goto cl
aR:
	m.StepsLeft = b - 1
	Fn9595(m, G, ab)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		i = V
		j = G
		k = c
		l = E
		n = aa
		o = A
		p = cp
		q = aU
		r = Q
		s = al
		t = W
		u = F
		v = g
		w = ab
		x = I
		y = J
		z = 10
		goto a
	}
	goto aS
aT:
	bE = cp
	goto aU
aV:
	if bE != 0 {
		aV = bE
		goto j
	}
	eb = G & 3
	if eb != 0 {
		aV = eb
		goto j
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cq = hE & 8
	if cq != 0 {
		aV = cq
		goto j
	}
	cr = cq
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10641(m, G)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		i = V
		j = G
		k = c
		l = E
		n = aa
		o = A
		p = cr
		q = aU
		r = Q
		s = al
		t = W
		u = F
		v = g
		w = ab
		x = I
		y = J
		z = 11
		goto a
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	hI = Fn7299(m, G)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		i = V
		j = G
		k = c
		l = E
		n = aa
		o = A
		p = aV
		q = aU
		r = Q
		s = al
		t = W
		u = F
		v = g
		w = ab
		x = I
		y = J
		z = 12
		goto a
	}
	ec = hI
	goto a0
a1:
	hL = *(*int32)(unsafe.Add(a, uint32(W)))
	ed = hL
	goto a2
a3:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a0 = hN
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn10536(m, c, aC, a0)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		i = V
		j = aC
		k = c
		l = E
		n = aa
		o = A
		p = a0
		q = aW
		r = aX
		s = aY
		t = W
		u = F
		v = g
		w = aZ
		x = I
		y = J
		z = 13
		goto a
	}
	goto a6
a7:
	ee = V + 4
	ct = aa - 1
	if ct != 0 {
		V = ee
		dN = aC
		aa = ct
		aR = a0
		dO = aW
		bu = aX
		cf = aY
		dP = W
		bv = aZ
		goto aI
	}
	ef = ee
	eg = ct
	goto a8
ba:
	m.StepsLeft = b - 1
	Fn5863(m, E, A<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	cz = base.B2i32(g <= 0)
	goto bb
bc:
	if cz != 0 {
		eI = E
		eJ = A
		eK = F
		goto bq
	}
	el = ai
	goto bd
bf:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bG == 0 {
		goto cm
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ep = bG - 1
	hU = *(*int32)(unsafe.Add(a, uint32(cC+ep*24)))
	bH = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(bH)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	if hW != 0 {
		goto cn
	}
co:
	cD = bG
	cE = cC
	cF = bH
r:
	hY = *(*int32)(unsafe.Add(a, uint32(a1)))
	bI = cD
	aD = hY
	bJ = bG
	a2 = cE
	bK = cF
	goto bg
cm:
	cD = 0
	cE = cA
	cF = cB
	goto r
cn:
	hX = *(*int32)(unsafe.Add(a, uint32(bH+44)))
	if hX == 2 {
		cD = ep
		cE = cC
		cF = bH
		goto r
	}
	goto co
bh:
	m.StepsLeft = b - 1
	h0 = Fn10537(m, c, 25404899, aD, bI)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		i = a1
		j = bI
		k = c
		l = aD
		n = bJ
		o = a2
		p = cu
		q = bK
		r = cv
		s = cw
		t = cx
		u = F
		v = bF
		w = cy
		x = I
		y = J
		z = 14
		goto a
	}
	cG = h0
	goto bi
bj:
	cH = bF - 1
	h3 = base.B2i32(cH == 0)
	if cH == 0 {
		goto bn
	}
	a1 = a1 + 4
	em = h3
	en = aD
	eo = bJ
	cA = a2
	cB = bK
	bF = cH
	goto be
bk:
	aE = 0
	h5 = m.G1
	if h5 == 2 {
		goto cp
	}
	K = c
	eq = aE
	cI = aE
	er = aE
	es = aE
	et = aE
cq:
	ih = m.G1
	if ih == 2 {
		goto cr
	}
	eu = aE
cs:
	io = m.G1
	if io == 0 {
		goto ct
	}
	cJ = eq
	ey = cI
	cK = et
cu:
	is = m.G1
	if is == 0 {
		goto cv
	}
	ez = cJ
	eA = ey
	bL = es
cw:
	a3 = ez
	cL = eA
	eB = er
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = m.G1
	if it == 0 {
		goto cy
	}
	cM = eB
cz:
	iw = m.G1
	eC = 0
	if base.B2i32(iw == eC)|base.B2i32(eu == eC) != 0 {
		goto cA
	}
cB:
	iy = m.G1
	if iy == 0 {
		goto cC
	}
s:
	iC = m.G1
	if iC == 0 {
		goto cD
	}
t:
	iP = m.G1
	if iP == 1 {
		i = a1
		j = cG
		k = c
		l = aD
		n = bJ
		o = a2
		p = cu
		q = bK
		r = cv
		s = cw
		t = cx
		u = F
		v = bF
		w = cy
		x = I
		y = J
		z = 15
		goto a
	}
	goto bl
cp:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 24
	h9 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(aF)))
	ib = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	id = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	ie = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	ig = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	K = ia
	eq = ig
	cI = ib
	er = ic
	es = id
	et = ie
	goto cq
cE:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = K
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = cK
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 24
	goto t
cr:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	eu = in
	goto cs
ct:
	ip = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ip != 0 {
		goto cF
	}
	ew = cI
cG:
	ex = K + 60
	ir = *(*int32)(unsafe.Add(a, uint32(ex)))
	cJ = base.B2i32(ir <= 0)
	ey = ew
	cK = ex
	goto cu
cF:
	iq = *(*int32)(unsafe.Add(a, uint32(K+16)))
	ev = *(*int32)(unsafe.Add(a, uint32(K+24)))
	m.StepsLeft = b - 1
	Fn5863(m, iq, ev)
	a = m.M
	b = m.StepsLeft
	ew = ev
	goto cG
cv:
	if cJ != 0 {
		goto s
	}
	ez = 16
	eA = 0
	bL = K + 48
	goto cw
cy:
	iu = *(*int32)(unsafe.Add(a, uint32(bL)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu+a3-16)))
	cM = iv
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn10539(m, cM)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		goto cE
	}
	goto cB
cC:
	iz = *(*int32)(unsafe.Add(a, uint32(bL)))
	eD = iz + a3
	eE = *(*int32)(unsafe.Add(a, uint32(eD-12)))
	iA = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.StepsLeft = b - 1
	Fn5863(m, eE, iA-eE)
	a = m.M
	b = m.StepsLeft
	cN = cL + 1
	eF = *(*int32)(unsafe.Add(a, uint32(cK)))
	iB = base.B2i32(cN < eF)
	if cN < eF {
		a3 = a3 + 24
		cL = cN
		eB = iB
		goto cx
	}
	goto s
cD:
	iD = *(*int32)(unsafe.Add(a, uint32(K+44)))
	eG = *(*int32)(unsafe.Add(a, uint32(K+32)))
	m.StepsLeft = b - 1
	Fn5863(m, eG, iD-eG)
	a = m.M
	b = m.StepsLeft
	iE = *(*int32)(unsafe.Add(a, uint32(K+48)))
	iF = *(*int32)(unsafe.Add(a, uint32(K+56)))
	m.StepsLeft = b - 1
	Fn5863(m, iE, iF*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, K, 108)
	a = m.M
	b = m.StepsLeft
	goto t
bm:
	a4 = 0
	goto b
bo:
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = iS
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = eK | B&-256
	a4 = c
	goto b
bs:
	m.StepsLeft = b - 1
	Fn5863(m, cP, cQ<<2)
	a = m.M
	b = m.StepsLeft
	eL = 0
	goto bt
bu:
	m.G0 = ai + 144
	m.StepsLeft = b
	return a4
}
func Fn11065(m *base.Module) {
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
	di = *(*int32)(unsafe.Add(a, _consts[91]))
	o = di
	goto G
H:
	m.StepsLeft = b - 1
	dk = Fn10027(m, 25329853, 11)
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
	Fn4500(m, o, p, 5050, -1)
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
	dp = *(*int32)(unsafe.Add(a, _consts[91]))
	q = dp
	goto M
N:
	m.StepsLeft = b - 1
	dr = Fn10027(m, 25330357, 19)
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
	Fn4500(m, q, r, 5051, 2)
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
	dw = *(*int32)(unsafe.Add(a, _consts[92]))
	s = dw
	goto S
T:
	m.StepsLeft = b - 1
	dy = Fn10027(m, 25282358, 13)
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
	Fn4500(m, s, t, 5052, -1)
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
	dD = *(*int32)(unsafe.Add(a, _consts[92]))
	u = dD
	goto Y
Z:
	m.StepsLeft = b - 1
	dF = Fn10027(m, 25282345, 12)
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
	Fn4500(m, u, v, 5053, -1)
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
	dK = *(*int32)(unsafe.Add(a, _consts[92]))
	w = dK
	goto ae
af:
	m.StepsLeft = b - 1
	dM = Fn10027(m, 25282215, 12)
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
	Fn4500(m, w, j, 5054, 2)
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
	dR = *(*int32)(unsafe.Add(a, _consts[92]))
	P = dR
	goto ak
al:
	dT = m.G1
	if dT == 2 {
		goto bY
	}
	aP = P
	R = 25298909
	aQ = 5055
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
	ea = Fn10028(m, R)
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
	Fn10995(m, aP, aT, aQ, aR, 2)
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
	ep = *(*int32)(unsafe.Add(a, _consts[92]))
	T = ep
	goto ao
ap:
	er = m.G1
	if er == 2 {
		goto b5
	}
	aU = T
	V = 25288155
	aV = 5056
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
	eI = Fn10028(m, V)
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
	Fn10995(m, aU, aY, aV, aW, 2)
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
	eX = *(*int32)(unsafe.Add(a, _consts[92]))
	X = eX
	goto as
at:
	eZ = m.G1
	if eZ == 2 {
		goto cc
	}
	aZ = X
	Z = 25259022
	a0 = 5057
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
	fg = Fn10028(m, Z)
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
	Fn10995(m, aZ, a3, a0, a1, 2)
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
	fv = *(*int32)(unsafe.Add(a, _consts[92]))
	ab = fv
	goto aw
ax:
	fx = m.G1
	if fx == 2 {
		goto cj
	}
	a4 = ab
	ad = 25230539
	a5 = 5058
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
	fO = Fn10028(m, ad)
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
	Fn10995(m, a4, a8, a5, a6, 2)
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
	f3 = *(*int32)(unsafe.Add(a, _consts[92]))
	af = f3
	goto aA
aB:
	f5 = m.G1
	if f5 == 2 {
		goto cq
	}
	a9 = af
	ah = 25199681
	ba = 5059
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
	gm = Fn10028(m, ah)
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
	Fn10995(m, a9, bd, ba, bb, 2)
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
	gC = *(*int32)(unsafe.Add(a, _consts[92]))
	x = gC
	goto aE
aF:
	b1 = 15
	m.StepsLeft = b - 1
	gE = Fn10027(m, 25331275, b1)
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
	Fn4500(m, x, y, 5060, -1)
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
	gJ = *(*int32)(unsafe.Add(a, _consts[92]))
	z = gJ
	goto aK
aL:
	m.StepsLeft = b - 1
	gL = Fn10027(m, 25331268, 22)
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
	Fn4500(m, z, A, 5061, -1)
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
	gQ = *(*int32)(unsafe.Add(a, _consts[92]))
	B = gQ
	goto aQ
aR:
	m.StepsLeft = b - 1
	gS = Fn10027(m, 25331218, 23)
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
	Fn4500(m, B, C, 5062, -1)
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
	gX = *(*int32)(unsafe.Add(a, _consts[92]))
	D = gX
	goto aW
aX:
	m.StepsLeft = b - 1
	gZ = Fn10027(m, 25331242, 25)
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
	Fn4500(m, D, E, 5063, -1)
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
	g4 = *(*int32)(unsafe.Add(a, _consts[92]))
	F = g4
	goto a2
a3:
	m.StepsLeft = b - 1
	g6 = Fn10027(m, 25282195, 19)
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
	Fn4500(m, F, G, 5064, -1)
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
	hb = *(*int32)(unsafe.Add(a, _consts[92]))
	k = hb
	goto a8
a9:
	m.StepsLeft = b - 1
	hd = Fn10027(m, 25282174, 20)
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
	Fn4500(m, k, i, 5065, -1)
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
	hy = *(*int32)(unsafe.Add(a, _consts[93]))
	aj = hy
	ak = b6
	goto cC
cD:
	if aj == 0 {
		goto cJ
	}
	hA = *(*int32)(unsafe.Add(a, _consts[94]))
	if hA == 0 {
		bf = aj
		goto m
	}
	m.StepsLeft = b - 1
	b7 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b7
	al = b7
	goto cE
cJ:
	bf = 28502544
	goto m
cF:
	m.StepsLeft = b - 1
	hC = Fn11228(m, al)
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
	h7 = Fn4464(m, an, cd, 10)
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
	ap = 25298909
	bi = 5066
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
	iE = Fn10028(m, ap)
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
	Fn10995(m, bh, bl, bi, bj, 2)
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
	i9 = *(*int32)(unsafe.Add(a, _consts[93]))
	ar = i9
	as = cp
	goto c4
c5:
	if ar == 0 {
		goto db
	}
	jb = *(*int32)(unsafe.Add(a, _consts[94]))
	if jb == 0 {
		bn = ar
		goto r
	}
	m.StepsLeft = b - 1
	cq = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cq
	at = cq
	goto c6
db:
	bn = 28502544
	goto r
c7:
	m.StepsLeft = b - 1
	jd = Fn11228(m, at)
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
	jI = Fn4464(m, av, cw, 10)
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
	ax = 25259022
	bq = 5067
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
	ke = Fn10028(m, ax)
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
	Fn10995(m, bp, bt, bq, br, 2)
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
	kJ = *(*int32)(unsafe.Add(a, _consts[93]))
	az = kJ
	aA = cI
	goto dw
dx:
	if az == 0 {
		goto dD
	}
	kL = *(*int32)(unsafe.Add(a, _consts[94]))
	if kL == 0 {
		bv = az
		goto w
	}
	m.StepsLeft = b - 1
	cJ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cJ
	aB = cJ
	goto dy
dD:
	bv = 28502544
	goto w
dz:
	m.StepsLeft = b - 1
	kN = Fn11228(m, aB)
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
	li = Fn4464(m, aD, cP, 10)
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
	aG = 25199681
	by = 5068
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
	lO = Fn10028(m, aG)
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
	Fn10995(m, bx, bB, by, bz, 2)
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
	l3 = *(*int32)(unsafe.Add(a, _consts[95]))
	aI = l3
	goto bC
bD:
	cX = 0
	m.StepsLeft = b - 1
	l5 = Fn10978(m, aI, 2961, cX, cX)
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
	l9 = *(*int32)(unsafe.Add(a, _consts[95]))
	l = l9
	K = int32(uint32(l8)>>18) & 3
	goto bG
bH:
	m.StepsLeft = b - 1
	mb = Fn11027(m, l, 2961, J, K, l)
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
	me = *(*int32)(unsafe.Add(a, _consts[95]))
	aJ = me
	goto bK
bL:
	cZ = 0
	m.StepsLeft = b - 1
	mg = Fn10978(m, aJ, 157, cZ, cZ)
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
	mk = *(*int32)(unsafe.Add(a, _consts[95]))
	n = mk
	N = int32(uint32(mj)>>18) & 3
	goto bO
bP:
	m.StepsLeft = b - 1
	mm = Fn11027(m, n, 157, L, N, n)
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
	mp = *(*int32)(unsafe.Add(a, _consts[95]))
	aK = mp
	goto bS
bT:
	c1 = 0
	m.StepsLeft = b - 1
	mr = Fn10978(m, aK, 158, c1, c1)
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
	mv = *(*int32)(unsafe.Add(a, _consts[95]))
	aM = mv
	bC = int32(uint32(mu)>>18) & 3
	goto bW
bX:
	m.StepsLeft = b - 1
	mx = Fn11027(m, aM, 158, aL, bC, aM)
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
func Fn11255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dS = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn5099(m, al, 25235667, ce)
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
	ef = Fn5665(m, am, 8, 40)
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
	eu = Fn10027(m, 25195341, 28)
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
	ey = Fn10035(m, O)
	a = m.M
	b = m.StepsLeft
	co = ey
	goto bH
H:
	m.StepsLeft = b - 1
	eA = Fn10027(m, 25197988, 21)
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
	eD = Fn10035(m, P)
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
	eF = Fn10027(m, 25259046, 17)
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
	eI = Fn10035(m, Q)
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
	eK = Fn10027(m, 25285969, 13)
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
	eN = Fn10035(m, R)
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
	eP = Fn10027(m, 25254552, 16)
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
	eS = Fn10035(m, aa)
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
	aE = *(*int64)(unsafe.Add(a, _consts[98]))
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
	dl = *(*int64)(unsafe.Add(a, _consts[98]))
	J = dl
	ap = base.B2i32(1073741823 < uint64(dl))
	goto aa
ac:
	m.StepsLeft = b - 1
	eY = Fn4279(m, J)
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
	e1 = Fn6067(m, s, v, G)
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
	aj = *(*int64)(unsafe.Add(a, _consts[96]))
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
	e9 = Fn4279(m, aF)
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
	fc = Fn6067(m, s, t, ar)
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
	bW = *(*int64)(unsafe.Add(a, _consts[99]))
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
	fh = Fn4279(m, aH)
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
	do = *(*int64)(unsafe.Add(a, _consts[99]))
	as = base.B2i32(1073741823 < uint64(do))
	L = do
	goto ay
aA:
	m.StepsLeft = b - 1
	fn = Fn4279(m, L)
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
	fq = Fn6067(m, S, d, at)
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
	au = *(*int32)(unsafe.Add(a, _consts[100]))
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
	fv = Fn4279(m, aI)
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
	cU = *(*int32)(unsafe.Add(a, _consts[100]))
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
	fB = Fn4279(m, aJ)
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
	fE = Fn6067(m, T, f, av)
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
	fI = *(*int32)(unsafe.Add(a, _consts[101]))
	fJ = *(*int32)(unsafe.Add(a, _consts[102]))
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
	fL = Fn4279(m, aL)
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
	fP = *(*int32)(unsafe.Add(a, _consts[101]))
	fQ = *(*int32)(unsafe.Add(a, _consts[102]))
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
	fT = Fn4279(m, aM)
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
	fW = Fn6067(m, af, g, ay)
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
	f3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(f3) <= uint32(az) {
		bs = ai
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, _consts[88]))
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
	Fn5099(m, aB, 25387376, Y)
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
	gf = Fn4279(m, aN)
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
	gA = Fn10881(m, aD, bI, bJ)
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
	Fn5273(m, bL)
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
	b3 = *(*int64)(unsafe.Add(a, _consts[96]))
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
	gS = Fn4279(m, b4)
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
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn10878(m)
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
	jo = Fn10035(m, bK)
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
	jI = Fn4026(m, fh, bM)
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
	jX = Fn10035(m, ab)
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
	jZ = Fn4046(m, aY, bN)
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
	j7 = Fn10035(m, bU)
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
	kr = *(*int32)(unsafe.Add(a, _consts[103]))
	bX = kr
	goto bU
bV:
	m.StepsLeft = b - 1
	kt = Fn5675(m, bX, 24, 27874220)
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
	kz = Fn9503(m, dE, 27874284, 0)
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
	if b0 == 27874220 {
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
	Fn5139(m, aL, 27874220)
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
	lg = Fn9513(m, b1, aJ)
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
	Fn5669(m, W, aJ)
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
	Fn5140(m, W, 25185429)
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
	if ce == 27874220 {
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
	Fn5139(m, aP, 27874220)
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
	ma = Fn9513(m, cf, aN)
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
	Fn5669(m, X, aN)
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
	Fn5140(m, X, 25185429)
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
	mW = Fn5665(m, cy, 8, cz)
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
	g3 = 27761744
dD:
	cB = aa + 16
	cC = g3
	goto do
dC:
	g3 = 27761632
	goto dD
dp:
	m.StepsLeft = b - 1
	m2 = Fn9448(m, cB, cC, o)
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
	Fn5099(m, dQ, 25357537, 0)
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
	ns = Fn6067(m, aT, cH, bp)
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
	nS = Fn4033(m, hC)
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
	n1 = Fn4046(m, cN, cR)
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
	cT = 25227328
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
	oy = Fn4513(m, cT, ei)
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
	Fn11336(m, ef, eg, eh, ek)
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
	cU = 25249581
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
	o7 = Fn4513(m, cU, eq)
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
	Fn11336(m, en, eo, ep, es)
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
func Fn11602(m *base.Module) {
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
	bA = *(*int32)(unsafe.Add(a, _consts[104]))
	o = bA
	goto s
t:
	m.StepsLeft = b - 1
	bC = Fn10027(m, 25281422, 11)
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
	bF = Fn4458(m, o, Q)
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
	bI = Fn10027(m, 25223886, 7)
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
	bL = *(*int32)(unsafe.Add(a, _consts[104]))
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
	b3 = Fn4453(m, ah, ai, S)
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
	Fn11152(m, T)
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
	U = 5291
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
	Fn4422(m, l, 5049, U)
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
	Fn5102(m, l, 2)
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
	cH = *(*int32)(unsafe.Add(a, _consts[97]))
	al = cH
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25193039, 0)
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
	cW = Fn10027(m, 25333613, 3)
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
	Fn4500(m, h, s, 5292, 2)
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
	c1 = Fn10027(m, 25303893, 2)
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
	Fn4500(m, h, t, 5293, aS)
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
	c6 = Fn10027(m, 25258928, 6)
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
	Fn4500(m, h, u, 5294, aT)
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
	db = Fn10027(m, 25330864, 8)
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
	Fn4500(m, h, v, 5295, aU)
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
	dg = Fn10027(m, 25329766, 7)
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
	Fn4500(m, h, w, 5295, aV)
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
	dl = Fn10027(m, 25329115, 4)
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
	Fn4500(m, h, x, 5295, aW)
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
	dq = Fn10027(m, 25186426, 7)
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
	Fn4500(m, h, y, 5296, 0)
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
	dv = Fn10027(m, 25248471, 4)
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
	Fn4500(m, h, z, 5297, 0)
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
	dA = Fn10027(m, 25215111, 9)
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
	Fn4500(m, h, A, 5297, 0)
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
	dF = Fn10027(m, 25169180, 8)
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
	Fn4500(m, h, B, 5298, 0)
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
	dK = Fn10027(m, 25257418, 10)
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
	Fn4500(m, h, C, 5299, 0)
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
	dP = Fn10027(m, 25188936, 4)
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
	Fn4500(m, h, D, 5300, 0)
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
	dU = Fn10027(m, 25197766, 6)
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
	Fn4500(m, h, E, 5301, 0)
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
	dZ = Fn10027(m, 25255001, 4)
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
	Fn4500(m, h, F, 5302, 0)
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
	d4 = Fn10027(m, 25246595, 6)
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
	Fn4500(m, h, X, 5302, 0)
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
	d9 = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn4461(m, ao, ap, aZ)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto b2
	}
	goto j
aR:
	m.StepsLeft = b - 1
	eC = Fn10027(m, 25223875, 10)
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
	eF = *(*int32)(unsafe.Add(a, _consts[104]))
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
	eX = Fn4453(m, ar, as, Z)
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
	Fn11152(m, aa)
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
	ab = 5303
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
	Fn4422(m, n, 5049, ab)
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
	Fn5102(m, n, 2)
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
	fB = *(*int32)(unsafe.Add(a, _consts[97]))
	av = fB
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5099(m, av, 25193039, 0)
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
	fQ = Fn10027(m, 25333613, 3)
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
	Fn4500(m, j, I, 5304, 2)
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
	fV = Fn10027(m, 25303893, 2)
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
	Fn4500(m, j, J, 5305, bg)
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
	f0 = Fn10027(m, 25258928, 6)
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
	Fn4500(m, j, K, 5306, bh)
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
	f5 = Fn10027(m, 25169101, 6)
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
	Fn4500(m, j, L, 5307, bi)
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
	ga = Fn10027(m, 25329115, 4)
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
	Fn4500(m, j, N, 5308, bj)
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
	gf = Fn10027(m, 25221421, 5)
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
	Fn4500(m, j, O, 5309, 0)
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
	gk = Fn10027(m, 25186426, 7)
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
	Fn4500(m, j, ay, 5310, 0)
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
func Fn12049(m *base.Module, l0 int32, l1 int32) int32 {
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
	ej = Fn11728(m, av, g, h)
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
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[106]))))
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
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[107]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[108]))))
	if ch == 0 {
		goto bo
	}
	if h == 1 {
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[107]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eB+ch<<4)+uint32(_consts[108]))))
	if ci == 0 {
		goto bp
	}
	if h == 2 {
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[107]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(eD+ci<<4)+uint32(_consts[108]))))
	if cj == 0 {
		goto bq
	}
	if h == 3 {
		goto g
	}
	ck = 4
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[107]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+cj<<(uint(ck)%32))+uint32(_consts[108]))))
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
	Fn12616(m, 25342912, 25299567, 365, 25246653)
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
	fg = Fn11646(m, bp, 36, 4)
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
	fC = Fn11728(m, aG, j, k)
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
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[106]))))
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
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[107]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[108]))))
	if cU == 0 {
		goto bM
	}
	if k == 1 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[107]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+cU<<4)+uint32(_consts[108]))))
	if cV == 0 {
		goto bN
	}
	if k == 2 {
		goto i
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[107]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(fW+cV<<4)+uint32(_consts[108]))))
	if cW == 0 {
		goto bO
	}
	if k == 3 {
		goto i
	}
	cX = 4
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[107]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+cW<<(uint(cX)%32))+uint32(_consts[108]))))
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
	Fn12616(m, 25342912, 25299567, 365, 25246653)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C-32)>>3)&536870908)+uint32(_consts[109])))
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
	gD = Fn11646(m, bD, 36, 4)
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
	gY = Fn11646(m, aZ, 36, 4)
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
	Fn12010(m, a5, U)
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
	Fn12010(m, bT, aq)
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
func Fn12178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn12616(m, 25374025, 25299270, 723, 25249757)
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
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[110]))))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[111]))))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dR - b4
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4 + 27900512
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
	Fn11718(m, aL, aM, aJ, aI, 108, aK)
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
	Fn12017(m, c)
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
	Fn12226(m, c, ah, b7, 0, B)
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
	ee = Fn12089(m, c, ak, b9, b9, B)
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
	ej = Fn12159(m, c, U, cb)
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
	Fn11712(m, aO, aP, aQ, aN, 295)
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
	ew = Fn11778(m, aT, aS, aR, aU, aW, aV, aW, H, I, aW, J, K, aW)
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
	Fn11755(m, aY, aZ, ao)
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
	fe = Fn11646(m, a5, 24, 4)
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
	bG = 25239977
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
	fP = Fn11700(m, bd, bF, bG, bH, 2)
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
	Fn11712(m, Y, bg, bh, bi, 24)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(gf*12)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 25261327
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(aa))) = 25374044
	bR = aa
	goto bD
bE:
	m.StepsLeft = d - 1
	gC = Fn12706(m, 28487104, 25402922, bR)
	a = m.M
	d = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bI
	}
	goto bF
bG:
	m.StepsLeft = d - 1
	Fn12559(m)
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
func Fn12317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, cl, cm, cn, co, cp, K, cq, cr, cs, ct, cu, c, q, l, bH int32
	var n, cv, cw, cx, cy, cz, cA, cB, k, cC, cD, o, cE, bI, aU, cF int32
	var bJ, cG, cH, C, cI, bK, cJ, aV, t, cK, bL, cL, cM, aW, cN, D int32
	var x, aX, bM, bN, bO, cO, aY, aZ, cP, bP, cQ, cR, cS, cT, cU, cV int32
	var cW, bQ, cX, cY, cZ, c0, c1, c2, c3, bR, c4, c5, L, a0, c6, bS int32
	var c7, c8, c9, da, db, dc, dd, de, bT, df, dg, dh, di, dj, dk, dl int32
	var a1, a2, dm, a3, bU, aw, ax, dn, do, Q, E, dp, dq, dr, bV, ds int32
	var dt, R, ay, du, bW, dv, dw, dx, dy, dz, bX, az, a4, a5, dA, aA int32
	var dB, dC, dD, a6, a7, a8, a9, dE, dF, dG, ba, u, F, G, dH, dI int32
	var dJ, S, dK, dL, dM, dN, dO, T, dP, dQ, dR, dS, dT, p, bb, s int32
	var v, bc, U, dU, dV, dW, dX, dY, V, W, dZ, d0, d1, d2, d3, bY int32
	var bZ, aB, aC, H, d4, b0, d5, d6, d7, d8, b1, X, d9, ea, I, b2 int32
	var eb, ec, ed, ee, b3, Y, ef, eg, b4, b5, eh, ei, ej, ek, b6, aD int32
	var el, em, bd, en, eo, ep, y, aE, be, Z, aa, ab, eq, er, es, b7 int32
	var et, eu, ac, ad, ev, ew, ex, ey, ez, z, bf, ae, af, ag, ah, eA int32
	var eB, eC, eD, eE, ai, aj, eF, eG, eH, eI, eJ, aF, ak, bg, bh, bi int32
	var bj, eK, al, eL, eM, eN, aG, bk, aH, aI, eO, aJ, bl, b8, aK, bm int32
	var eP, eQ, eR, A, bn, am, an, ao, ap, eS, eT, eU, eV, eW, aq, ar int32
	var eX, eY, eZ, e0, e1, N, bo, as, aL, aM, aN, e2, e3, e4, e5, e6 int32
	var aO, aP, e7, e8, e9, aQ, bp, bq, br, bs, bt, fa, fb, fc, bu, bv int32
	var bw, bx, by, bz, fd, b9, fe, ff, fg, fh, fi, fj, fk, ca, fl, fm int32
	var fn, fo, fp, fq, fr, cb, fs, ft, O, bA, fu, cc, fv, fw, fx, fy int32
	var fz, fA, fB, fC, cd, fD, fE, fF, fG, fH, fI, fJ, bB, ce, cf, cg int32
	var ch, ci, fK, fL, d, e, f, g, h, i, fM, fN, fO, fP, fQ, fR int32
	var P, fS, fT, fU int32
	var fV, r, fW, aR, B, cj, bC, bD, J, w, at, au, bE, av, aS, bF float64
	var bG, ck, j float64
	_, _, _ = c7, eO, fv
	aT = 0
	cl = m.G1
	if cl == 2 {
		goto e
	}
	c = l0
	q = l1
	l = l2
	bH = aT
	n = aT
	r = float64(0)
f:
	cv = m.G1
	if cv == 2 {
		goto g
	}
	k = aT
h:
	cC = m.G1
	if cC == 0 {
		goto i
	}
	o = bH
j:
	cE = m.G1
	if cE == 0 {
		goto k
	}
	aU = q
	aR = r
l:
	cF = m.G1
	bJ = 0
	if base.B2i32(cF == bJ)|base.B2i32(k == bJ) != 0 {
		goto m
	}
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	C = aU
	B = aR
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	aV = l
	t = o
r:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	cM = m.G1
	if cM != 0 {
		goto u
	}
	aW = t
v:
	cN = m.G1
	if cN == 0 {
		goto w
	}
	aY = aW
	aZ = n
x:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	a1 = aY
	a2 = aZ
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	bU = a1
D:
	aw = bU
	ax = a2
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	Q = aw
	E = ax
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	R = C
	ay = Q
J:
	du = m.G1
	if R != 0 {
		goto K
	}
	bW = 1
L:
	if bW != 0 {
		goto M
	}
N:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 6) != 0 {
		goto O
	}
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	bX = R
	az = ay
	a4 = t
	a5 = E
	bC = B
R:
	dA = m.G1
	if dA != 0 {
		goto S
	}
	aA = az + 16
T:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(k == 7) != 0 {
		goto U
	}
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	a6 = aA
	a7 = az
	a8 = a4
	a9 = a5
	bD = bC
X:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 8) != 0 {
		goto Y
	}
Z:
	dG = m.G1
	if dG == 0 {
		goto aa
	}
	ba = a6
	u = a7
	F = a8
	G = a9
	J = bD
ab:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 9) != 0 {
		goto ac
	}
ad:
	dJ = m.G1
	if dJ != 0 {
		goto ae
	}
	S = u + 16
af:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(k == 10) != 0 {
		goto ag
	}
ah:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 11) != 0 {
		goto ai
	}
aj:
	dO = m.G1
	if dO != 0 {
		goto ak
	}
	T = u + 32
al:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(k == 12) != 0 {
		goto am
	}
an:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 13) != 0 {
		goto ao
	}
ap:
	dT = m.G1
	if dT == 0 {
		goto aq
	}
	p = c
	bb = T
	s = u
	v = k
	bc = F
	U = G
	w = J
ar:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(v == 14) != 0 {
		goto as
	}
at:
	dW = m.G1
	if dW == 0 {
		goto au
	}
	V = bb
	W = bc
av:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(v == 15) != 0 {
		goto aw
	}
ax:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(v == 16) != 0 {
		goto ay
	}
az:
	d3 = m.G1
	if d3 == 0 {
		goto aA
	}
	aB = V
	aC = W
	H = U
aB:
	d4 = m.G1
	if aC != 0 {
		goto aC
	}
	b0 = 1
aD:
	if b0 != 0 {
		goto aE
	}
	X = aB
aF:
	d9 = m.G1
	ea = m.G1
	if ea != 0 {
		goto aG
	}
	I = base.B2i32(X&4 == 0)
aH:
	if I != 0 {
		goto aI
	}
	b2 = 1
aJ:
	if b2 != 0 {
		goto aK
	}
	Y = X
aL:
	ef = m.G1
	eg = m.G1
	if eg != 0 {
		goto aM
	}
	b4 = base.B2i32(Y&8 == 0)
aN:
	if b4 != 0 {
		goto aO
	}
	b5 = 1
aP:
	if b5 != 0 {
		goto aQ
	}
	aD = Y
aR:
	el = m.G1
	if el == 0 {
		goto aS
	}
	bd = aD
aT:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(v == 20) != 0 {
		goto aU
	}
aV:
	ep = m.G1
	if ep == 0 {
		goto aW
	}
	y = p
	aE = bd
	be = s
	Z = v
	aa = I
	ab = H
	at = w
aX:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(Z == 21) != 0 {
		goto aY
	}
aZ:
	es = m.G1
	if es == 0 {
		goto a0
	}
	ac = aE
	ad = be
a1:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(Z == 22) != 0 {
		goto a2
	}
a3:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(Z == 23) != 0 {
		goto a4
	}
a5:
	ez = m.G1
	if ez == 0 {
		goto a6
	}
	z = y
	bf = ac
	ae = ad
	af = Z
	ag = aa
	ah = ab
	au = at
a7:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(af == 24) != 0 {
		goto a8
	}
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	ai = bf
	aj = ae
bb:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(af == 25) != 0 {
		goto bc
	}
bd:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(af == 26) != 0 {
		goto be
	}
bf:
	eJ = m.G1
	if eJ == 0 {
		goto bg
	}
	aF = z
	ak = ai
	bg = aj
	bh = af
	bi = ag
	bj = ah
	bE = au
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
	aK = ak
	bm = bg
bj:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(bh == 27) != 0 {
		goto bk
	}
bl:
	eR = m.G1
	if eR == 0 {
		goto bm
	}
	A = aF
	bn = aK
	am = bm
	an = bh
	ao = bi
	ap = bj
	av = bE
bn:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(an == 28) != 0 {
		goto bo
	}
bp:
	eU = m.G1
	if eU == 0 {
		goto bq
	}
	aq = bn
	ar = am
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(an == 29) != 0 {
		goto bs
	}
bt:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(an == 30) != 0 {
		goto bu
	}
bv:
	e1 = m.G1
	if e1 == 0 {
		goto bw
	}
	N = A
	bo = aq
	as = ar
	aL = an
	aM = ao
	aN = ap
	aS = av
bx:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aL == 31) != 0 {
		goto by
	}
bz:
	e4 = m.G1
	if e4 == 0 {
		goto bA
	}
	aO = bo
	aP = as
bB:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aL == 32) != 0 {
		goto bC
	}
bD:
	e9 = m.G1
	if e9 == 0 {
		goto bE
	}
	aQ = N
	bp = aO
	bq = aP
	br = aL
	bs = aM
	bt = aN
	bF = aS
bF:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(br == 33) != 0 {
		goto bG
	}
bH:
	fc = m.G1
	if fc == 0 {
		goto bI
	}
	bu = aQ
	bv = bp
	bw = bq
	bx = br
	by = bs
	bz = bt
	bG = bF
bJ:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(bx == 34) != 0 {
		goto bK
	}
bL:
	fJ = m.G1
	if fJ == 0 {
		goto bM
	}
	bB = bu
	ce = bv
	cf = bw
	cg = bx
	ch = by
	ci = bz
	ck = bG
bN:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(cg == 35) != 0 {
		goto bO
	}
c:
	m.StepsLeft = b
	return
e:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fV = *(*float64)(unsafe.Add(a, uint32(K)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = cq
	q = cu
	l = cr
	bH = cs
	n = ct
	r = fV
	goto f
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = i
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(P)+20)) = j
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 28
	m.StepsLeft = b
	return
g:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	k = cB
	goto h
i:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	o = cD - 52
	goto j
k:
	switch o {
	case 0:
		bB = c
		ce = q
		cf = l
		cg = k
		ch = o
		ci = n
		ck = r
		goto bN
	default:
		bu = c
		bv = q
		bw = l
		bx = k
		by = o
		bz = n
		bG = r
		goto bJ
	case 3:
	case 17:
		C = q
		B = r
		goto p
	case 31:
		bX = q
		az = l
		a4 = o
		a5 = n
		bC = r
		goto R
	case 56:
		a6 = q
		a7 = l
		a8 = o
		a9 = n
		bD = r
		goto X
	case 72:
		ba = q
		u = l
		F = o
		G = n
		J = r
		goto ab
	case 74:
		p = c
		bb = q
		s = l
		v = k
		bc = o
		U = n
		w = r
		goto ar
	case 85:
		y = c
		aE = q
		be = l
		Z = k
		aa = o
		ab = n
		at = r
		goto aX
	case 86:
		z = c
		bf = q
		ae = l
		af = k
		ag = o
		ah = n
		au = r
		goto a7
	case 87:
		aF = c
		ak = q
		bg = l
		bh = k
		bi = o
		bj = n
		bE = r
		goto bh
	case 90:
		A = c
		bn = q
		am = l
		an = k
		ao = o
		ap = n
		av = r
		goto bn
	case 92:
		N = c
		bo = q
		as = l
		aL = k
		aM = o
		aN = n
		aS = r
		goto bx
	case 93:
		aQ = c
		bp = q
		bq = l
		br = k
		bs = o
		bt = n
		bF = r
		goto bF
	}
	bI = l + 16
	fW = *(*float64)(unsafe.Add(a, uint32(bI)))
	aU = bI
	aR = fW
	goto l
m:
	m.StepsLeft = b - 1
	Fn11978(m, c, aR)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		d = c
		e = aU
		f = l
		g = o
		h = n
		j = aR
		i = 0
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return
q:
	bK = l + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	aV = bK
	t = cJ
	goto r
s:
	m.StepsLeft = b - 1
	Fn11658(m, c, 25342597, 2)
	a = m.M
	b = m.StepsLeft
	bL = 1
	cL = m.G1
	if cL == bL {
		d = c
		e = C
		f = aV
		g = t
		h = n
		j = B
		i = bL
		goto a
	}
	goto t
u:
	aW = aV
	goto v
w:
	D = aW
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if x != 69 {
		goto bQ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(D+16)))
	D = cO
	goto bP
bR:
	aY = D
	aZ = aX
	goto x
bQ:
	if x != 124 {
		goto bS
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D+20))))
	bO = base.B2i32(bN == 0)
	if bN == 0 {
		aw = bO
		ax = x
		goto d
	}
	Q = bO
	E = x
	goto b
bS:
	if x == 83 {
		a1 = D
		a2 = x
		goto B
	}
	aX = base.B2i32(x != 55)
	if x != 55 {
		goto bR
	}
	cj = *(*float64)(unsafe.Add(a, uint32(D+16)))
	bM = base.B2i32(base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(cj))>>63)) == 0)
	if base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(cj))>>63)) == 0 {
		aw = bM
		ax = aX
		goto d
	}
	Q = bM
	E = aX
	goto b
y:
	bP = 0
	cQ = m.G1
	if cQ == 2 {
		goto bT
	}
	bQ = bP
bU:
	cX = m.G1
	if cX == 2 {
		goto bV
	}
	bR = bP
bW:
	c4 = m.G1
	if c4 == 0 {
		goto bX
	}
	a0 = bQ
bY:
	c6 = m.G1
	bS = 0
	if base.B2i32(c6 == bS)|base.B2i32(bR == bS) != 0 {
		goto bZ
	}
b0:
	c9 = m.G1
	if c9 == 0 {
		goto b1
	}
b2:
	dk = m.G1
	if dk == 1 {
		d = c
		e = C
		f = aY
		g = t
		h = aZ
		j = B
		i = 2
		goto a
	}
	goto z
bT:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bQ = cW
	goto bU
b3:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bT
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = a0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bT
	goto b2
bV:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bR = c3
	goto bW
bX:
	c5 = m.G0
	L = c5 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 412
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 25224045
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 25299285
	*(*int32)(unsafe.Add(a, uint32(L))) = 25374025
	a0 = L
	goto bY
bZ:
	m.StepsLeft = b - 1
	c7 = Fn12706(m, 28487104, 25402922, a0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto b3
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+20))))
	if a3 != 0 {
		Q = a3
		E = a2
		goto b
	}
	bU = a3
	goto D
E:
	m.StepsLeft = b - 1
	Fn11666(m, c, 43)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		d = c
		e = C
		f = aw
		g = t
		h = ax
		j = B
		i = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn12317(m, c, C, t)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		d = c
		e = C
		f = Q
		g = t
		h = E
		j = B
		i = 4
		goto a
	}
	goto H
I:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	ds = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ds-1))))
	R = base.B2i32(uint32((dt-48)&255) < 10)
	ay = bV
	goto J
K:
	bW = du
	goto L
M:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(k == 5) != 0 {
		goto b4
	}
b5:
	goto N
b4:
	m.StepsLeft = b - 1
	Fn11666(m, c, 42)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		d = c
		e = R
		f = ay
		g = t
		h = E
		j = B
		i = 5
		goto a
	}
	goto b5
O:
	m.StepsLeft = b - 1
	Fn11658(m, c, 25356796, 2)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = c
		e = R
		f = ay
		g = t
		h = E
		j = B
		i = 6
		goto a
	}
	goto P
Q:
	m.StepsLeft = b
	return
S:
	aA = bX
	goto T
U:
	m.StepsLeft = b - 1
	Fn11993(m, c, aA)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		d = c
		e = aA
		f = az
		g = a4
		h = a5
		j = bC
		i = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b
	return
Y:
	m.StepsLeft = b - 1
	Fn11658(m, c, 25240492, 3)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		d = c
		e = a6
		f = a7
		g = a8
		h = a9
		j = bD
		i = 8
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return
ac:
	m.StepsLeft = b - 1
	Fn11666(m, c, 40)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		d = c
		e = ba
		f = u
		g = F
		h = G
		j = J
		i = 9
		goto a
	}
	goto ad
ae:
	S = ba
	goto af
ag:
	m.StepsLeft = b - 1
	Fn11993(m, c, S)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		d = c
		e = S
		f = u
		g = F
		h = G
		j = J
		i = 10
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn11666(m, c, 47)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		d = c
		e = S
		f = u
		g = F
		h = G
		j = J
		i = 11
		goto a
	}
	goto aj
ak:
	T = S
	goto al
am:
	m.StepsLeft = b - 1
	Fn11993(m, c, T)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		d = c
		e = T
		f = u
		g = F
		h = G
		j = J
		i = 12
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn11666(m, c, 41)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = c
		e = T
		f = u
		g = F
		h = G
		j = J
		i = 13
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b
	return
as:
	m.StepsLeft = b - 1
	Fn11666(m, p, 47)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		d = p
		e = bb
		f = s
		g = bc
		h = U
		j = w
		i = 14
		goto a
	}
	goto at
au:
	dX = *(*int32)(unsafe.Add(a, uint32(s+40)))
	dY = *(*int32)(unsafe.Add(a, uint32(s+44)))
	V = dY
	W = dX
	goto av
aw:
	m.StepsLeft = b - 1
	Fn11672(m, p, W, V, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		d = p
		e = V
		f = s
		g = W
		h = U
		j = w
		i = 15
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn11666(m, p, 47)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = p
		e = V
		f = s
		g = W
		h = U
		j = w
		i = 16
		goto a
	}
	goto az
aA:
	bY = s + 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	aB = bZ
	aC = base.B2i32(bZ&16 == 0)
	H = bY
	goto aB
aC:
	b0 = d4
	goto aD
aE:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(v == 17) != 0 {
		goto b6
	}
b7:
	d7 = m.G1
	if d7 != 0 {
		goto b8
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	b1 = d8
b9:
	X = b1
	goto aF
b6:
	m.StepsLeft = b - 1
	Fn11666(m, p, 109)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		d = p
		e = aB
		f = s
		g = aC
		h = H
		j = w
		i = 17
		goto a
	}
	goto b7
b8:
	b1 = aB
	goto b9
aG:
	I = aC
	goto aH
aI:
	b2 = d9
	goto aJ
aK:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(v == 18) != 0 {
		goto ca
	}
cb:
	ed = m.G1
	if ed != 0 {
		goto cc
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	b3 = ee
cd:
	Y = b3
	goto aL
ca:
	m.StepsLeft = b - 1
	Fn11666(m, p, 105)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		d = p
		e = X
		f = s
		g = I
		h = H
		j = w
		i = 18
		goto a
	}
	goto cb
cc:
	b3 = X
	goto cd
aM:
	b4 = I
	goto aN
aO:
	b5 = ef
	goto aP
aQ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(v == 19) != 0 {
		goto ce
	}
cf:
	ej = m.G1
	if ej != 0 {
		goto cg
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	b6 = ek
ch:
	aD = b6
	goto aR
ce:
	m.StepsLeft = b - 1
	Fn11666(m, p, 120)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		d = p
		e = Y
		f = s
		g = I
		h = H
		j = w
		i = 19
		goto a
	}
	goto cf
cg:
	b6 = Y
	goto ch
aS:
	em = base.B2i32(aD&128 == 0)
	if aD&128 == 0 {
		goto c
	}
	bd = em
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn11666(m, p, 110)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		d = p
		e = bd
		f = s
		g = I
		h = H
		j = w
		i = 20
		goto a
	}
	goto aV
aW:
	m.StepsLeft = b
	return
aY:
	m.StepsLeft = b - 1
	Fn11658(m, y, 25335396, 11)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		d = y
		e = aE
		f = be
		g = aa
		h = ab
		j = at
		i = 21
		goto a
	}
	goto aZ
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE+336)))
	et = *(*int32)(unsafe.Add(a, uint32(b7)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b7+9))))
	ac = et
	ad = eu
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn11658(m, y, ac, ad)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		d = y
		e = ac
		f = ad
		g = aa
		h = ab
		j = at
		i = 22
		goto a
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn11666(m, y, 62)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		d = y
		e = ac
		f = ad
		g = aa
		h = ab
		j = at
		i = 23
		goto a
	}
	goto a5
a6:
	m.StepsLeft = b
	return
a8:
	m.StepsLeft = b - 1
	Fn11666(m, z, 34)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		d = z
		e = bf
		f = ae
		g = ag
		h = ah
		j = au
		i = 24
		goto a
	}
	goto a9
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	eE = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	ai = eD
	aj = eE
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn11672(m, z, ai, aj, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		d = z
		e = ai
		f = aj
		g = ag
		h = ah
		j = au
		i = 25
		goto a
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn11666(m, z, 34)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = z
		e = ai
		f = aj
		g = ag
		h = ah
		j = au
		i = 26
		goto a
	}
	goto bf
bg:
	m.StepsLeft = b
	return
bi:
	al = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	eL = *(*int32)(unsafe.Add(a, uint32(ak+452)))
	eM = *(*int32)(unsafe.Add(a, uint32(ak+380)))
	eN = *(*int32)(unsafe.Add(a, uint32(ak+388)))
	aG = 0
	bk = eM - 1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(uint32(bk-aG)>>1) + aG
	aI = *(*int32)(unsafe.Add(a, uint32(eN+aH<<2)))
	if aI == al {
		b8 = aH
		goto cj
	}
	eO = base.B2i32(uint32(aI) < uint32(al))
	if uint32(aI) < uint32(al) {
		goto ck
	}
	aJ = aG
cl:
	if uint32(aI) < uint32(al) {
		goto cm
	}
	bl = aH - 1
cn:
	if uint32(aJ) <= uint32(bl) {
		aG = aJ
		bk = bl
		goto ci
	}
	b8 = aJ - 1
cj:
	aK = eL + b8
	bm = al
	goto bj
ck:
	aJ = aH + 1
	goto cl
cm:
	bl = bk
	goto cn
bk:
	m.StepsLeft = b - 1
	Fn11664(m, aF, aK, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		d = aF
		e = aK
		f = bm
		g = bi
		h = bj
		j = bE
		i = 27
		goto a
	}
	goto bl
bm:
	m.StepsLeft = b
	return
bo:
	m.StepsLeft = b - 1
	Fn11666(m, A, 34)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		d = A
		e = bn
		f = am
		g = ao
		h = ap
		j = av
		i = 28
		goto a
	}
	goto bp
bq:
	eV = *(*int32)(unsafe.Add(a, uint32(am+40)))
	eW = *(*int32)(unsafe.Add(a, uint32(am+44)))
	aq = eV
	ar = eW
	goto br
bs:
	m.StepsLeft = b - 1
	Fn11672(m, A, aq, ar, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		d = A
		e = aq
		f = ar
		g = ao
		h = ap
		j = av
		i = 29
		goto a
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn11666(m, A, 34)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = A
		e = aq
		f = ar
		g = ao
		h = ap
		j = av
		i = 30
		goto a
	}
	goto bv
bw:
	m.StepsLeft = b
	return
by:
	m.StepsLeft = b - 1
	Fn11666(m, N, 58)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		d = N
		e = bo
		f = as
		g = aM
		h = aN
		j = aS
		i = 31
		goto a
	}
	goto bz
bA:
	e5 = *(*int32)(unsafe.Add(a, uint32(as+40)))
	e6 = *(*int32)(unsafe.Add(a, uint32(as+44)))
	aO = e5
	aP = e6
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn11672(m, N, aO, aP, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		d = N
		e = aO
		f = aP
		g = aM
		h = aN
		j = aS
		i = 32
		goto a
	}
	goto bD
bE:
	m.StepsLeft = b
	return
bG:
	m.StepsLeft = b - 1
	Fn11658(m, aQ, 25257037, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		d = aQ
		e = bp
		f = bq
		g = bs
		h = bt
		j = bF
		i = 33
		goto a
	}
	goto bH
bI:
	m.StepsLeft = b
	return
bK:
	b9 = 0
	fe = m.G1
	if fe == 2 {
		goto co
	}
	ca = b9
cp:
	fl = m.G1
	if fl == 2 {
		goto cq
	}
	cb = b9
cr:
	fs = m.G1
	if fs == 0 {
		goto cs
	}
	bA = ca
ct:
	fu = m.G1
	cc = 0
	if base.B2i32(fu == cc)|base.B2i32(cb == cc) != 0 {
		goto cu
	}
cv:
	fx = m.G1
	if fx == 0 {
		goto cw
	}
cx:
	fI = m.G1
	if fI == 1 {
		d = bu
		e = bv
		f = bw
		g = by
		h = bz
		j = bG
		i = 34
		goto a
	}
	goto bL
co:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	ca = fk
	goto cp
cy:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cd
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bA
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + cd
	goto cx
cq:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cb = fr
	goto cr
cs:
	ft = m.G0
	O = ft - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 501
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 25186391
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 25299285
	*(*int32)(unsafe.Add(a, uint32(O))) = 25374025
	bA = O
	goto ct
cu:
	m.StepsLeft = b - 1
	fv = Fn12706(m, 28487104, 25402922, bA)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto cy
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn11658(m, bB, 25263229, 5)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = bB
		e = ce
		f = cf
		g = ch
		h = ci
		j = ck
		i = 35
		goto a
	}
	goto c
	goto c
}
