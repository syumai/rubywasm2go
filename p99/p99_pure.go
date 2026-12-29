package p99

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p89"
	"math"
	"unsafe"
)

func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, ds, dt, du, dv, dw, h, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var S, F, x, ce, K, cf, A, L, G, dG, dH, dI, dJ, dK, dL, dM int32
	var f, dN, dO, cg, c, H, dP, dQ, ch, ci, cj, dR, dS, dT, dU, aw int32
	var dV, ck, dW, dX, dY, dZ, d0, aX, d1, d2, e, cl, d3, d4, d5, d6 int32
	var d7, d8, d9, V, ea, aY, eb, ec, cm, cn, aZ, ed, co, ee, ef, cp int32
	var eg, eh, W, ei, ej, cq, ek, el, em, en, eo, ep, eq, er, es, cr int32
	var et, eu, cs, ev, ab, ac, ew, ex, ey, ez, eA, eB, a0, eC, eD, eE int32
	var ct, eF, eG, cu, cv, cw, cx, a1, a2, eH, ad, eI, eJ, eK, eL, eM int32
	var ae, eN, eO, eP, eQ, eR, af, X, cy, cz, a3, eS, eT, eU, eV, eW int32
	var eX, eY, ax, eZ, e0, cA, e1, e2, a4, N, e3, ay, e4, cB, e5, e6 int32
	var az, e7, e8, aA, e9, fa, cC, fb, a5, fc, fd, fe, a6, a7, a8, ff int32
	var cD, fg, fh, fi, a9, ba, bb, bc, bd, fj, fk, fl, fm, fn, fo, ag int32
	var fp, fq, fr, fs, ft, aB, fu, aC, fv, be, fw, fx, fy, fz, fA, bf int32
	var fB, fC, fD, aD, cE, cF, fE, fF, fG, fH, fI, fJ, fK, cG, fL, fM int32
	var aE, bg, aF, fN, cH, cI, fO, fP, fQ, fR, fS, fT, fU, fV, fW, bh int32
	var fX, fY, fZ, f0, f1, aG, f2, bi, cJ, f3, bj, f4, f5, f6, f7, ah int32
	var aH, ai, I, y, f8, f9, ga, gb, gc, i, B, gd, bk, ge, gf, gg int32
	var gh, gi, aj, gj, gk, gl, gm, gn, bl, bm, aI, cK, cL, gp, gq, gr int32
	var gs, gt, gu, gv, cM, gw, gx, bn, cN, gy, gz, gA, bo, bp, gB, cO int32
	var gC, gD, cP, gE, gF, gG, gH, gI, gJ, gK, ak, gL, gM, gN, cQ, gO int32
	var d, gP, bq, gQ, gR, br, gS, gT, gU, T, O, C, P, J, gV, gW int32
	var gX, gY, gZ, cR, cS, bs, al, am, g0, aJ, bt, bu, g1, g2, g3, bv int32
	var g4, g5, aK, g6, g7, g8, bw, bx, by, bz, bA, bB, bC, bD, g9, aL int32
	var ha, hb, hc, hd, he, hf, hg, aM, hh, hi, hj, hk, hl, hm, hn, bE int32
	var ho, cT, hp, hq, hr, hs, ht, bF, hu, hv, hw, an, cU, cV, hx, hy int32
	var hz, hA, hB, hC, hD, bG, hE, hF, cW, hG, hH, ao, ap, hI, bH, bI int32
	var hJ, cX, hK, hL, bJ, hM, hN, cY, hO, cZ, hP, c0, c1, hQ, hR, hS int32
	var hT, hU, hV, bK, hW, hX, hY, c2, hZ, bL, h0, c3, h1, h2, c4, c5 int32
	var h3, h4, h5, h6, h7, c6, h8, h9, ia, ib, ic, id, ie, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, ig, aN, ih, ii, ij, ik, il, im, in, aO, io int32
	var ip, iq, ir, is, it, iu, bU, iv, c7, iw, ix, iy, iz, iA, bV, iB int32
	var iC, iD, aq, c8, c9, iE, iF, iG, iH, iI, iJ, iK, bW, iL, iM, da int32
	var iN, iO, ar, as, iP, bX, bY, iQ, db, iR, iS, bZ, iT, iU, dc, iV int32
	var dd, iW, de, df, iX, iY, iZ, i0, i1, i2, b0, i3, i4, i5, dg, i6 int32
	var b1, i7, dh, i8, i9, di, dj, ja, jb, jc, jd, je, dk, jf, jg, jh int32
	var ji, jj, jk, jl, at, aP, aQ, aR, aS, aT, aU, aV, jm, jn, jo, j int32
	var k, l, n, o, p, q, r, s, jp, jq, jr, js, jt, ju, t, jv int32
	var jw, jx int32
	var dl, jy, jz, b2, Y, b3, dm, b4, b5, jA, U, jB, jC, b6, b7, jD float64
	var b8, b9, dn, jE, au, Z, z, av, ca, cb, do, g, Q, jF, D, cc float64
	var cd, aW, u, v float64
	var jG, aa, jH, dp, dq, E, dr, jI, w int64
	_, _, _, _ = fg, fO, hG, iN
	R = 0
	dl = float64(0)
	ds = m.G1
	if ds == 2 {
		goto t
	}
	S = l0
	F = l1
	x = l2
	ce = R
	K = R
	cf = R
	A = R
	L = R
	G = R
	b2 = dl
	Y = dl
	aa = 0
u:
	dG = m.G1
	if dG == 2 {
		goto v
	}
	f = R
w:
	dN = m.G1
	if dN == 0 {
		goto x
	}
	c = ce
	H = cf
y:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	b4 = b2
A:
	dQ = m.G1
	ch = 0
	if base.B2i32(dQ == ch)|base.B2i32(f == ch) != 0 {
		goto B
	}
C:
	dS = m.G1
	if dS == 0 {
		goto D
	}
	b5 = b4
E:
	dT = m.G1
	if dT == 0 {
		goto F
	}
	aw = S
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	z = b5
I:
	eG = m.G1
	if eG == 0 {
		goto J
	}
	a2 = aw
	cb = Y
K:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
M:
	ft = m.G1
	if ft != 0 {
		goto N
	}
	do = float64(2.299161e+06)
O:
	aB = a2
	g = do
	Q = cb
e:
	fu = m.G1
	if fu != 0 {
		goto P
	}
	aC = c - -64
Q:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	E = aa
S:
	f1 = m.G1
	if f1 != 0 {
		goto T
	}
	aG = base.B2i32(E == -1)
U:
	f2 = m.G1
	if f2 == 0 {
		goto V
	}
	ah = aG
	aH = F
	ai = K
	I = H
	y = L
W:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	ga = m.G1
	if ga == 0 {
		goto Z
	}
	i = aH
	B = G
	D = Q
aa:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	d = ah
ac:
	gP = m.G1
	if gP == 0 {
		goto ad
	}
	O = i
	C = x
	P = ai
	J = A
ae:
	gV = m.G1
	if gV == 0 {
		goto af
	}
ag:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
f:
	gY = m.G1
	if gY == 0 {
		goto ai
	}
	bs = O
	al = C
	am = I
aj:
	g0 = m.G1
	if g0 == 0 {
		goto ak
	}
	bu = bs
al:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	g3 = m.G1
	if g3 == 0 {
		goto ao
	}
	bv = bu
ap:
	g4 = m.G1
	if g4|al&1 == 0 {
		goto aq
	}
	aK = P
ar:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	g8 = m.G1
	if g8 == 0 {
		goto au
	}
	bw = d
	bx = bv
	by = al
	bz = aK
	bA = am
	bB = J
	bC = y
	bD = B
	cc = D
av:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
ax:
	ie = m.G1
	if ie == 0 {
		goto ay
	}
	bM = bw
	bN = bx
	bO = by
	bP = bz
	bQ = bA
	bR = bB
	bS = bC
	bT = bD
	cd = cc
az:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
aB:
	jl = m.G1
	if jl == 0 {
		goto aC
	}
	at = bM
	aP = bN
	aQ = bO
	aR = bP
	aS = bQ
	aT = bR
	aU = bS
	aV = bT
	aW = cd
g:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	jo = m.G1
	if jo == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 60
	dw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	dy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jy = *(*float64)(unsafe.Add(a, uint32(h)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jz = *(*float64)(unsafe.Add(a, uint32(h)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+40))
	jG = *(*int64)(unsafe.Add(a, uint32(h)+44))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = dx
	F = dF
	x = dy
	ce = dz
	K = dA
	cf = dB
	A = dC
	L = dD
	G = dE
	b2 = jy
	Y = jz
	aa = jG
	goto u
a:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = s
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ju)))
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
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 60
	m.StepsLeft = b
	return 0
v:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	f = dM
	goto w
x:
	dO = m.G0
	cg = dO - 80
	m.G0 = cg
	c = cg
	H = base.B2i32(S < 0)
	goto y
z:
	if H != 0 {
		dm = b2
		goto aG
	}
	b3 = float64(2.299161e+06)
	switch S {
	case 0:
		aB = S
		g = b3
		Q = Y
		goto e
	case 1:
		b5 = b3
		goto E
	default:
		dm = b3
	}
aG:
	b4 = dm
	goto A
B:
	ci = 0
	cj = 1
	m.StepsLeft = b - 1
	Fn8595(m, S, ci, cj)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == cj {
		j = S
		k = F
		l = x
		n = K
		o = H
		p = A
		q = L
		r = G
		u = b4
		v = Y
		w = aa
		s = ci
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dU = *(*int32)(unsafe.Add(a, uint32(F)))
	aw = dU
	goto G
H:
	ck = 0
	dW = m.G1
	if dW == 2 {
		goto aH
	}
	e = aw
	cl = ck
	U = float64(0)
aI:
	d3 = m.G1
	if d3 == 2 {
		goto aJ
	}
	V = ck
aK:
	ea = m.G1
	if ea != 0 {
		goto aL
	}
	aY = base.B2i32(e == 0)
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	aZ = aY
aO:
	ed = m.G1
	co = 0
	if base.B2i32(ed == co)|base.B2i32(V == co) != 0 {
		goto aP
	}
aQ:
	ef = m.G1
	if ef == 0 {
		goto aR
	}
	cp = aZ
aS:
	eg = m.G1
	if eg == 0 {
		goto aT
	}
	W = cp
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
aW:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(V == 1) != 0 {
		goto aX
	}
	b6 = U
aY:
	el = m.G1
	if el == 0 {
		goto aZ
	}
	b7 = b6
a0:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(V == 2) != 0 {
		goto a1
	}
	b8 = b7
a2:
	eo = m.G1
	if eo == 0 {
		goto a3
	}
	b9 = b8
a4:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(V == 3) != 0 {
		goto a5
	}
a6:
	er = m.G1
	if er == 0 {
		goto a7
	}
	dn = b9
a8:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(V == 4) != 0 {
		goto a9
	}
	cs = e
ba:
	ev = m.G1
	if ev == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ct = 1
	eF = m.G1
	if eF == ct {
		j = aw
		k = F
		l = x
		n = K
		o = H
		p = A
		q = L
		r = G
		u = b5
		v = Y
		w = aa
		s = ct
		goto a
	}
	z = Z
	goto I
aH:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	jA = *(*float64)(unsafe.Add(a, uint32(aX)+8))
	e = d1
	cl = d2
	U = jA
	goto aI
c:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ac
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = e
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ab
	*(*float64)(unsafe.Add(a, uint32(a0)+8)) = au
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	Z = float64(0)
	goto b
aJ:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	V = d9
	goto aK
aL:
	aY = cl
	goto aM
aN:
	if aY == 0 {
		goto bc
	}
bd:
	cm = 0
	cn = base.B2i32(e&1 == cm)
	if cn == cm {
		goto be
	}
	aZ = cn
	goto aO
bc:
	ec = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cp = ec
		goto aS
	}
	goto bd
be:
	Z = base.F64_convert_i32_s(e >> 1)
	goto b
aP:
	m.StepsLeft = b - 1
	Fn4030(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		ab = aZ
		au = U
		ac = 0
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	W = eh&31 - 4
	goto aU
aV:
	switch W {
	case 0:
		goto bf
	case 1:
		b9 = U
		goto a4
	default:
		dn = U
		goto a8
	case 6:
	case 11:
		b7 = U
		goto a0
	}
	goto aW
bf:
	jB = *(*float64)(unsafe.Add(a, uint32(e+12)))
	Z = jB
	goto b
aX:
	m.StepsLeft = b - 1
	jC = Fn3294(m, e)
	a = m.M
	b = m.StepsLeft
	cq = 1
	ek = m.G1
	if ek == cq {
		ab = W
		au = U
		ac = cq
		goto c
	}
	b6 = jC
	goto aY
aZ:
	Z = b6
	goto b
a1:
	m.StepsLeft = b - 1
	jD = Fn6109(m, e)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		ab = W
		au = b7
		ac = 2
		goto c
	}
	b8 = jD
	goto a2
a3:
	Z = b8
	goto b
a5:
	m.StepsLeft = b - 1
	Fn4030(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		ab = W
		au = b9
		ac = 3
		goto c
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	cr = 4
	m.StepsLeft = b - 1
	et = Fn6088(m, e, cr, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		ab = W
		au = dn
		ac = cr
		goto c
	}
	cs = et
	goto ba
bb:
	jE = *(*float64)(unsafe.Add(a, uint32(cs+12)))
	Z = jE
	goto b
J:
	cu = base.F64_ne(z, z)
	if cu != 0 {
		a1 = cu
		ca = Y
		goto i
	}
	av = base.F64_abs(z)
	cv = base.F64_eq(av, math.Float64frombits(uint64(0x7ff0000000000000)))
	if cv != 0 {
		aB = cv
		g = z
		Q = av
		goto e
	}
	cw = base.F64_lt(z, float64(2.298874e+06))
	if cw != 0 {
		a1 = cw
		ca = av
		goto i
	}
	cx = base.B2i32(base.F64_gt(z, float64(2.426355e+06)) == 0)
	if base.F64_gt(z, float64(2.426355e+06)) == 0 {
		aB = cx
		g = z
		Q = av
		goto e
	}
	a1 = cx
	ca = av
i:
	a2 = a1
	cb = ca
	goto K
L:
	ad = 0
	eI = m.G1
	if eI == 2 {
		goto bg
	}
	af = 16898828
	X = ad
	cy = ad
	cz = ad
	a3 = ad
bh:
	eS = m.G1
	if eS == 2 {
		goto bi
	}
	ax = ad
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
	a4 = cy
	N = cz
bl:
	e3 = m.G1
	if e3 == 0 {
		goto bm
	}
	ay = a4
bn:
	e4 = m.G1
	cB = 0
	if base.B2i32(e4 == cB)|base.B2i32(ax == cB) != 0 {
		goto bo
	}
	az = ay
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	aA = a3
br:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(ax == 1) != 0 {
		goto bs
	}
	a5 = X
bt:
	fc = m.G1
	if fc == 0 {
		goto bu
	}
	a6 = af
	a7 = a5
	a8 = az
bv:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ax == 2) != 0 {
		goto bw
	}
j:
	fi = m.G1
	if fi == 0 {
		goto bx
	}
k:
	fs = m.G1
	if fs == 1 {
		j = a2
		k = F
		l = x
		n = K
		o = H
		p = A
		q = L
		r = G
		u = z
		v = cb
		w = aa
		s = 2
		goto a
	}
	goto M
bg:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ae)))
	eO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = eN
	X = eR
	cy = eO
	cz = eP
	a3 = eQ
	goto bh
h:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bd
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a9
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bc
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
	goto k
bi:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	ax = eY
	goto bj
bk:
	e0 = m.G0
	cA = e0 - 16
	m.G0 = cA
	m.StepsLeft = b - 1
	e1 = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	a4 = base.B2i32(e2&-3 == 0)
	N = cA
	goto bl
bm:
	if a4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	ay = N + 8
	goto bn
bo:
	m.StepsLeft = b - 1
	e5 = Fn8824(m, ay)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		a9 = af
		ba = X
		bb = ay
		bc = a3
		bd = 0
		goto h
	}
	az = e5
	goto bp
bq:
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aA = e8
	goto br
bs:
	m.StepsLeft = b - 1
	fa = Fn3994(m, 0, az, aA, af, X)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fb = m.G1
	if fb == cC {
		a9 = af
		ba = X
		bb = az
		bc = aA
		bd = cC
		goto h
	}
	a5 = fa
	goto bt
bu:
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = fd
	a7 = fe
	a8 = N + 12
	goto bv
bw:
	cD = 1
	m.StepsLeft = b - 1
	fg = Fn8706(m, a6, a7, cD, a8)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == cD {
		a9 = a6
		ba = a7
		bb = a8
		bc = aA
		bd = 2
		goto h
	}
	goto j
bx:
	m.G0 = N + 16
	goto k
N:
	do = z
	goto O
P:
	aC = aB
	goto Q
R:
	be = 0
	fw = m.G1
	if fw == 2 {
		goto by
	}
	aD = aC
	cE = be
	cF = be
bz:
	fE = m.G1
	if fE == 2 {
		goto bA
	}
	cG = be
bB:
	fL = m.G1
	if fL == 0 {
		goto bC
	}
	bg = cE
	aF = cF
bD:
	fN = m.G1
	cH = 0
	if base.B2i32(fN == cH)|base.B2i32(cG == cH) != 0 {
		goto bE
	}
bF:
	fQ = m.G1
	if fQ == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f0 = m.G1
	if f0 == 1 {
		j = aC
		k = F
		l = x
		n = K
		o = H
		p = A
		q = L
		r = G
		u = g
		v = Q
		w = aa
		s = 3
		goto a
	}
	E = dq
	goto S
by:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(bf)))
	fC = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	aD = fB
	cE = fD
	cF = fC
	goto bz
bH:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = cI
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aD
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 12
	dq = 0
	goto l
bA:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cG = fK
	goto bB
bC:
	fM = m.G0
	aE = fM - 16
	m.G0 = aE
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 0
	bg = aE + 8
	aF = aE
	goto bD
bE:
	cI = 0
	m.StepsLeft = b - 1
	fO = Fn9704(m, cI, 1000000000, bg)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bH
	}
	goto bF
bG:
	jH = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	dp = base.I64_div_u_s(jH, int64(1000000000))
	if aD != 0 {
		goto bI
	}
bJ:
	m.G0 = aF + 16
	dq = dp
	goto l
bI:
	*(*int64)(unsafe.Add(a, uint32(aD))) = dp
	goto bJ
T:
	aG = aC
	goto U
V:
	if aG != 0 {
		bw = aG
		bx = F
		by = x
		bz = K
		bA = H
		bB = A
		bC = L
		bD = G
		cc = Q
		goto av
	}
	bi = c + 16
	dr = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	if 18310926899920143615 <= uint64(dr-67908586878892801) {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, _consts[2])) = 61
	bj = 0
bM:
	f4 = base.B2i32(bj == 0)
	if bj == 0 {
		bM = f4
		bN = F
		bO = x
		bP = K
		bQ = H
		bR = A
		bS = L
		bT = G
		cd = Q
		goto az
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = f7<<1 + 3801
	aH = c + 76
	ai = c + 12
	I = f5
	y = f6
	goto W
bK:
	cJ = 0
	m.StepsLeft = b - 1
	Fn9754(m, c+48, c+52, cJ, c+56)
	a = m.M
	b = m.StepsLeft
	jI = int64(*(*int32)(unsafe.Add(a, uint32(bi)+36)))
	m.StepsLeft = b - 1
	f3 = Fn9753(m, dr+jI, bi)
	a = m.M
	b = m.StepsLeft
	if cJ <= f3 {
		bj = bi
		goto bM
	}
	goto bL
X:
	m.StepsLeft = b - 1
	Fn345(m, ah, float64(-1), aH, ai)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		j = ah
		k = aH
		l = x
		n = ai
		o = I
		p = A
		q = y
		r = G
		u = g
		v = Q
		w = E
		s = 4
		goto a
	}
	goto Y
Z:
	jF = *(*float64)(unsafe.Add(a, _consts[3]))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = gc
	B = gb
	D = jF
	goto aa
ab:
	bk = 0
	ge = m.G1
	if ge == 2 {
		goto bN
	}
	bl = x
	bm = 36
	aI = 17199860
	cK = bk
	cL = bk
bO:
	gp = m.G1
	if gp == 2 {
		goto bP
	}
	cM = bk
bQ:
	gw = m.G1
	if gw == 0 {
		goto bR
	}
	bo = cK
	bp = cL
bS:
	gB = m.G1
	cO = 0
	if base.B2i32(gB == cO)|base.B2i32(cM == cO) != 0 {
		goto bT
	}
	cP = aI
bU:
	gE = m.G1
	if gE == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gO = m.G1
	if gO == 1 {
		j = ah
		k = i
		l = x
		n = ai
		o = I
		p = A
		q = y
		r = B
		u = g
		v = D
		w = E
		s = 5
		goto a
	}
	d = cQ
	goto ac
bN:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 20
	gi = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bl = gj
	bm = gk
	aI = gl
	cK = gn
	cL = gm
	goto bO
bW:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bo
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 20
	cQ = 0
	goto m
bP:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cM = gv
	goto bQ
bR:
	gx = m.G0
	bn = gx - 16
	m.G0 = bn
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cN
	gy = *(*int32)(unsafe.Add(a, uint32(cN+28)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy+12)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+328)))
	bo = gA
	bp = bn
	goto bS
bT:
	m.StepsLeft = b - 1
	gC = Fn4468(m, bo, bl, bm, aI)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bW
	}
	cP = gC
	goto bU
bV:
	m.G0 = bp + 16
	cQ = cP
	goto m
ad:
	bq = d + 20
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if gQ&1 == 0 {
		goto bX
	}
	br = bq
bY:
	if i == 0 {
		T = i
		goto d
	}
	if i&3 != 0 {
		T = i
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if gS&31 != 15 {
		T = i
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if gT != 3 {
		T = i
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = gU
d:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = T
	O = T
	C = br
	P = bq
	J = base.B2i32(T == 0)
	goto ae
bX:
	gR = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = gR
	goto bY
af:
	if J != 0 {
		goto f
	}
	if O&3 != 0 {
		goto f
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4461(m, d, O)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		j = d
		k = O
		l = C
		n = P
		o = I
		p = J
		q = y
		r = B
		u = g
		v = D
		w = E
		s = 6
		goto a
	}
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(C))) = 4
	*(*float32)(unsafe.Add(a, uint32(C)+12)) = base.F32_demote_f64(D)
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = y<<22 + 4194304 | I<<17
	if d == 0 {
		at = d
		aP = O
		aQ = C
		aR = P
		aS = I
		aT = J
		aU = y
		aV = B
		aW = D
		goto g
	}
	if d&3 != 0 {
		at = d
		aP = O
		aQ = C
		aR = P
		aS = I
		aT = J
		aU = y
		aV = B
		aW = D
		goto g
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if gZ&31 != 12 {
		at = d
		aP = O
		aQ = C
		aR = P
		aS = I
		aT = J
		aU = y
		aV = B
		aW = D
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cS = cR & -2
	bs = cS
	al = cR
	am = cS
	goto aj
ak:
	aJ = bs
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 17199860 {
		bv = aJ
		goto ap
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)+52))
	if bt != 0 {
		aJ = bt
		goto bZ
	}
	bu = bt
	goto al
am:
	m.StepsLeft = b - 1
	Fn4013(m, am, 17199860)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		j = d
		k = bu
		l = al
		n = P
		o = am
		p = J
		q = y
		r = B
		u = g
		v = D
		w = E
		s = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	g5 = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = g5
	goto ar
as:
	m.StepsLeft = b - 1
	Fn350(m, aK, g)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		j = d
		k = bv
		l = al
		n = aK
		o = am
		p = J
		q = y
		r = B
		u = g
		v = D
		w = E
		s = 8
		goto a
	}
	goto at
au:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
aw:
	aL = 0
	ha = m.G1
	if ha == 2 {
		goto b0
	}
	aM = 16877069
b1:
	hh = m.G1
	if hh == 2 {
		goto b2
	}
	bE = aL
b3:
	ho = m.G1
	cT = 0
	if base.B2i32(ho == cT)|base.B2i32(bE == cT) != 0 {
		goto b4
	}
	bL = aM
b5:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(bE == 1) != 0 {
		goto b6
	}
b7:
	h2 = m.G1
	if h2 == 0 {
		goto b8
	}
b9:
	id = m.G1
	if id == 1 {
		j = bw
		k = bx
		l = by
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		u = g
		v = cc
		w = E
		s = 9
		goto a
	}
	goto ax
b0:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	aM = hg
	goto b1
n:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = c5
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	c6 = 4
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + c6
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = c4
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + c6
	goto b9
b2:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	bE = hn
	goto b3
b4:
	hp = m.G1
	if hp == 2 {
		goto ca
	}
	an = aM
	cU = aL
	cV = aL
cb:
	hx = m.G1
	if hx == 2 {
		goto cc
	}
	bG = aL
cd:
	hE = m.G1
	if hE == 0 {
		goto ce
	}
	ao = cU
	ap = cV
cf:
	hI = m.G1
	if hI == 0 {
		goto cg
	}
	bI = an
ch:
	hJ = m.G1
	cX = 0
	if base.B2i32(hJ == cX)|base.B2i32(bG == cX) != 0 {
		goto ci
	}
cj:
	hL = m.G1
	if hL == 0 {
		goto ck
	}
	bJ = bI
cl:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bG == 1) != 0 {
		goto cm
	}
	cZ = ap
cn:
	hP = m.G1
	if hP == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hZ = m.G1
	if hZ == 1 {
		c4 = aM
		c5 = 0
		goto n
	}
	bL = c2
	goto b5
ca:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(bF)))
	hv = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	an = hu
	cU = hw
	cV = hv
	goto cb
p:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = c1
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = c0
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = ao
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 12
	c2 = 0
	goto o
cc:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bG = hD
	goto cd
ce:
	hF = m.G0
	cW = hF - 16
	m.G0 = cW
	hG = 18889204
	hH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	ao = cW
	ap = hH
	goto cf
cg:
	if ap != 0 {
		bJ = an
		goto cl
	}
	if an != 0 {
		goto cp
	}
	bH = 17012733
cq:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	bI = bH
	goto ch
cp:
	bH = an
	goto cq
ci:
	m.StepsLeft = b - 1
	Fn4007(m, 16950919, ao)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		c0 = bI
		c1 = 0
		goto p
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	hN = Fn4086(m, ap, bJ)
	a = m.M
	b = m.StepsLeft
	cY = 1
	hO = m.G1
	if hO == cY {
		c0 = bJ
		c1 = cY
		goto p
	}
	cZ = hN
	goto cn
co:
	m.G0 = ao + 16
	c2 = cZ
	goto o
b6:
	m.StepsLeft = b - 1
	Fn4116(m, bL)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	h1 = m.G1
	if h1 == c3 {
		c4 = bL
		c5 = c3
		goto n
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aN = 0
	ih = m.G1
	if ih == 2 {
		goto cr
	}
	aO = 16876889
cs:
	io = m.G1
	if io == 2 {
		goto ct
	}
	bU = aN
cu:
	iv = m.G1
	c7 = 0
	if base.B2i32(iv == c7)|base.B2i32(bU == c7) != 0 {
		goto cv
	}
	b1 = aO
cw:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(bU == 1) != 0 {
		goto cx
	}
cy:
	i9 = m.G1
	if i9 == 0 {
		goto cz
	}
cA:
	jk = m.G1
	if jk == 1 {
		j = bM
		k = bN
		l = bO
		n = bP
		o = bQ
		p = bR
		q = bS
		r = bT
		u = g
		v = cd
		w = E
		s = 10
		goto a
	}
	goto aB
cr:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	aO = in
	goto cs
q:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = dj
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dk = 4
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + dk
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = di
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + dk
	goto cA
ct:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bU = iu
	goto cu
cv:
	iw = m.G1
	if iw == 2 {
		goto cB
	}
	aq = aO
	c8 = aN
	c9 = aN
cC:
	iE = m.G1
	if iE == 2 {
		goto cD
	}
	bW = aN
cE:
	iL = m.G1
	if iL == 0 {
		goto cF
	}
	ar = c8
	as = c9
cG:
	iP = m.G1
	if iP == 0 {
		goto cH
	}
	bY = aq
cI:
	iQ = m.G1
	db = 0
	if base.B2i32(iQ == db)|base.B2i32(bW == db) != 0 {
		goto cJ
	}
cK:
	iS = m.G1
	if iS == 0 {
		goto cL
	}
	bZ = bY
cM:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(bW == 1) != 0 {
		goto cN
	}
	dd = as
cO:
	iW = m.G1
	if iW == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i6 = m.G1
	if i6 == 1 {
		di = aO
		dj = 0
		goto q
	}
	b1 = dg
	goto cw
cB:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 12
	iA = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(bV)))
	iC = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aq = iB
	c8 = iD
	c9 = iC
	goto cC
s:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = df
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = de
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ar
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	dg = 0
	goto r
cD:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	bW = iK
	goto cE
cF:
	iM = m.G0
	da = iM - 16
	m.G0 = da
	iN = 18889204
	iO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	ar = da
	as = iO
	goto cG
cH:
	if as != 0 {
		bZ = aq
		goto cM
	}
	if aq != 0 {
		goto cQ
	}
	bX = 17012733
cR:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bX
	bY = bX
	goto cI
cQ:
	bX = aq
	goto cR
cJ:
	m.StepsLeft = b - 1
	Fn4007(m, 16950919, ar)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		de = bY
		df = 0
		goto s
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	iU = Fn4086(m, as, bZ)
	a = m.M
	b = m.StepsLeft
	dc = 1
	iV = m.G1
	if iV == dc {
		de = bZ
		df = dc
		goto s
	}
	dd = iU
	goto cO
cP:
	m.G0 = ar + 16
	dg = dd
	goto r
cx:
	m.StepsLeft = b - 1
	Fn4116(m, b1)
	a = m.M
	b = m.StepsLeft
	dh = 1
	i8 = m.G1
	if i8 == dh {
		di = b1
		dj = dh
		goto q
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn4014(m, at, 16871284)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = at
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = aU
		r = aV
		u = g
		v = aW
		w = E
		s = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bz, bA, bB, bC, bD, d, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, l, w, n, o, p, q, x, E, r, aG, aH, bP, bQ, bR int32
	var bS, bT, bU, bV, B, bW, bX, aI, X, i, bY, Y, bZ, Z, b0, aJ int32
	var aK, b1, b2, at, b3, au, aL, b4, F, aM, aa, b5, aN, aO, c, b6 int32
	var G, y, b7, s, g, b8, b9, ca, aP, aQ, cb, H, aR, cc, cd, av int32
	var aS, aT, aU, aV, aw, ce, aW, cf, cg, ch, ci, ax, cj, ck, cl, cm int32
	var z, cn, aX, ab, co, aY, cp, cq, aZ, h, ay, cr, cs, az, a0, A int32
	var ac, a1, ct, a2, cu, I, J, cv, a3, cw, cx, ad, cy, cz, ae, a4 int32
	var aA, cA, cB, a5, af, K, ag, cC, cD, ah, ai, cE, cF, cG, t, u int32
	var aj, aB, cH, cI, cJ, a6, ak, L, cK, cL, cM, a7, a8, aC, a9, al int32
	var am, an, cN, ba, bb, ao, bc, N, bd, v, cO, j, be, cP, bf, bg int32
	var bh, bi, cQ, cR, aD, aE, cS, bj, bk, bl, bm, cT, cU, aF, bn, bo int32
	var bp, bq, br, bs, bt, cV, ap, aq, cW, bu, k, cX, O, P, Q, R int32
	var S, cY, cZ, c0, c1, c2, c3, e, c4, c5, c6 int32
	var c7, c8, f, bv, T, c9, da, db, bw, C, U, bx, ar, by, D, V float64
	var W float64
	as = 0
	bz = m.G1
	if bz == 2 {
		goto h
	}
	l = l0
	w = l1
	n = l2
	f = l3
	o = l4
	p = l5
	q = l6
	x = l7
	E = l8
	r = l9
	aG = as
	aH = as
	bv = float64(0)
i:
	bP = m.G1
	if bP == 2 {
		goto j
	}
	B = as
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	X = aG
	i = aH
	T = bv
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	Y = X
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	Z = Y
q:
	b0 = m.G1
	aJ = 0
	if base.B2i32(b0 == aJ)|base.B2i32(B == aJ) != 0 {
		goto r
	}
	at = Z
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	aL = at
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	aM = aL
	bw = T
w:
	aa = aM
	C = bw
d:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aO = aa
y:
	c = aO
	U = C
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	ab = w
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	h = ab
	ay = n
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	I = ay
	J = o
H:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(B == 2) != 0 {
		goto I
	}
	ad = h
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	ae = ad
	a4 = I
	aA = J
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	a5 = ae
N:
	af = a5
	K = a4
	ag = aA
e:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	ah = af
	ar = f
	ai = ag
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(B == 3) != 0 {
		goto Q
	}
R:
	cG = m.G1
	if cG == 0 {
		k = ai
		goto a
	}
	t = ah
	u = K
	by = ar
	aj = ai
	aB = c
	D = U
S:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(B == 4) != 0 {
		goto T
	}
U:
	cJ = m.G1
	if cJ == 0 {
		goto V
	}
	bs = aj
	bt = aB
W:
	cV = m.G1
	if cV == 0 {
		goto X
	}
	ap = bs
	aq = bt
f:
	cW = m.G1
	if cW == 0 {
		goto Y
	}
	bu = ap
Z:
	k = bu
a:
	cX = m.G1
	if cX == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 60
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c7 = *(*float64)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c8 = *(*float64)(unsafe.Add(a, uint32(d)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bE
	w = bO
	n = bF
	f = c7
	o = bG
	p = bH
	q = bI
	x = bJ
	E = bK
	r = bL
	aG = bM
	aH = bN
	bv = c8
	goto i
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = S
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(e)+52)) = W
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 60
	m.StepsLeft = b
	return 0
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	B = bV
	goto k
l:
	bX = m.G0
	aI = bX - 32
	m.G0 = aI
	X = base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	i = aI
	T = f
	goto m
n:
	if X != 0 {
		aa = X
		C = T
		goto d
	}
	Y = l & 1
	goto o
p:
	if Y != 0 {
		aL = Y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	Z = i + 16
	goto q
r:
	aK = 1
	m.StepsLeft = b - 1
	b1 = Fn8619(m, l, 60, aK, Z)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aK {
		O = w
		P = n
		V = f
		Q = o
		R = Z
		W = T
		S = 0
		goto c
	}
	at = b1
	goto s
t:
	if at != 0 {
		goto ab
	}
	au = 18693800
ac:
	c9 = *(*float64)(unsafe.Add(a, uint32(au)))
	aa = au
	C = c9
	goto d
ab:
	au = 18693792
	goto ac
v:
	F = l >> 1
	if F <= 1581 {
		goto ad
	}
	if uint32(F) < 1931 {
		c = F
		U = T
		goto z
	}
	db = *(*float64)(unsafe.Add(a, _consts[3]))
	aM = F
	bw = db
	goto w
ad:
	da = *(*float64)(unsafe.Add(a, _consts[5]))
	aa = F
	C = da
	goto d
x:
	aN = base.F64_ne(C, float64(0))
	if aN != 0 {
		t = w
		u = n
		by = f
		aj = o
		aB = aN
		D = C
		goto S
	}
	aO = l >> 1
	goto y
A:
	G = i + 28
	y = 0
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	if w < y {
		goto ae
	}
	g = w
af:
	if uint32(g-13) < 4294967284 {
		z = y
		goto b
	}
	if n < 0 {
		goto ag
	}
	ax = n
ah:
	m.StepsLeft = b - 1
	Fn368(m, c, g, ax, f, G, r)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn362(m, cj, f, s+4, q, x)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ck != c {
		z = y
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl != g {
		z = y
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	z = base.B2i32(cm == ax)
b:
	m.G0 = s + 16
	if z == 0 {
		bs = o
		bt = c
		goto W
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aX = 1
	ab = cn<<(uint(aX)%32) | aX
	goto B
ae:
	g = w + 13
	goto af
ai:
	z = y
	goto b
ag:
	if base.F64_ne(f, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aj
	}
	b8 = base.I32_rem_s(c, int32(100))
	if c&3 == 0 {
		goto ak
	}
al:
	if c < 0 {
		goto am
	}
	ca = base.I32_rem_u_s(c, int32(400))
	aP = ca
an:
	aQ = base.B2i32(aP == 0)
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(aQ*52+g<<2)+uint32(_consts[6])))
	H = c - base.B2i32(uint32(g) < 3)
	if H < 0 {
		goto ap
	}
	cd = base.I32_div_u_s(H, int32(100))
	av = cd
aq:
	if uint32(g) < 3 {
		goto ar
	}
	aS = g
as:
	aT = H * 1461
	aU = 2
	if H < 0 {
		goto at
	}
	aV = int32(uint32(aT) >> (uint(aU) % 32))
au:
	*(*int32)(unsafe.Add(a, uint32(G))) = cb + (int32(uint32(aS*979+62617)>>5)&2047 + aV) - av + av>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
av:
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn362(m, n+cf+1, f, s+4, q, x)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cg != c {
		z = y
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if ch != g {
		z = y
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = ci
	goto ah
aj:
	aw = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ce = Fn383(m, c, g, aw^31, f, s+12, s+8, G, r)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto av
	}
	aW = aw + 1
	if aW != 30 {
		aw = aW
		goto aw
	}
	goto ai
ak:
	if b8 != 0 {
		aQ = 1
		goto ao
	}
	goto al
am:
	b9 = base.I32_rem_u_s(c^-1, int32(400))
	aP = 399 - b9
	goto an
ap:
	aR = -1
	cc = base.I32_div_u_s(H^aR, int32(100))
	av = cc ^ aR
	goto aq
ar:
	aS = g + 12
	goto as
at:
	aV = aT >> (uint(aU) % 32)
	goto au
C:
	m.StepsLeft = b - 1
	Fn349(m, ab, o, E)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cp = m.G1
	if cp == aY {
		O = ab
		P = n
		V = f
		Q = o
		R = c
		W = U
		S = aY
		goto c
	}
	goto D
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	h = aZ
	ay = base.B2i32(aZ == 0)
	goto F
G:
	if ay != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	A = cs & 31
ax:
	ac = A - 10
	switch ac {
	case 0:
		af = h
		K = ac
		ag = A
		goto e
	default:
		a2 = A
	case 5:
		goto ay
	case 11:
		ae = h
		a4 = ac
		aA = A
		goto L
	}
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	I = cu
	J = a2
	goto H
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ct = base.B2i32(a1 == 1)
	if a1 == 1 {
		ap = A
		aq = c
		goto f
	}
	af = ct
	K = ac
	ag = A
	goto e
g:
	az = base.I32_rotl(h, int32(31))
	if int32(1)<<(uint(az)%32)&43 != 0 {
		goto aA
	}
	a0 = 0
aB:
	if a0 != 0 {
		a2 = az
		goto az
	}
	A = h&1 | 20
	goto ax
aA:
	a0 = base.B2i32(uint32(az) <= 5)
	goto aB
I:
	a3 = 1
	m.StepsLeft = b - 1
	cw = Fn8619(m, h, I, a3, i)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == a3 {
		O = h
		P = I
		V = f
		Q = J
		R = c
		W = U
		S = 2
		goto c
	}
	ad = cw
	goto J
K:
	cz = base.B2i32(ad == 0)
	if ad == 0 {
		af = cz
		K = I
		ag = J
		goto e
	}
	ap = J
	aq = c
	goto f
M:
	cB = base.B2i32(uint32(ae) < 2)
	if uint32(ae) < 2 {
		ap = aA
		aq = c
		goto f
	}
	a5 = cB
	goto N
O:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if cD != 0 {
		goto aC
	}
	bx = float64(1)
aD:
	ah = i + 24
	ar = bx
	ai = 1
	goto P
aC:
	bx = float64(-1)
	goto aD
Q:
	m.StepsLeft = b - 1
	Fn345(m, l, ar, ah, p)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		O = ah
		P = K
		V = ar
		Q = ai
		R = c
		W = U
		S = 3
		goto c
	}
	goto R
T:
	m.StepsLeft = b - 1
	Fn345(m, l, D, aj, p)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		O = t
		P = u
		V = by
		Q = aj
		R = aB
		W = D
		S = 4
		goto c
	}
	goto U
V:
	if base.F64_lt(D, float64(0)) != 0 {
		goto aE
	}
	am = 0
	if t < am {
		goto aF
	}
	an = t
aG:
	if uint32(an-13) < 4294967284 {
		k = am
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ba = 0
	bb = *(*int32)(unsafe.Add(a, uint32(base.B2i32(cN&3 == ba)*52+an<<2)+uint32(_consts[6])))
	if u < ba {
		goto aH
	}
	ao = u
aI:
	if ao <= 0 {
		k = am
		goto a
	}
	if bb < ao {
		k = am
		goto a
	}
	bc = an
	N = ao
aJ:
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	cO = base.B2i32(v < 3)
	j = bd - cO
	if base.F64_eq(D, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aK
	}
	if v < 3 {
		goto aL
	}
	aE = v
aM:
	cS = base.I32_div_s(aE*979-2919, int32(32))
	bj = j * 1461
	bk = 2
	if j < 0 {
		goto aN
	}
	bl = int32(uint32(bj) >> (uint(bk) % 32))
aO:
	if j < 0 {
		goto aP
	}
	cU = base.I32_div_u_s(j, int32(100))
	aF = cU
aQ:
	bn = N + cS + bl - aF + aF>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(bn), D) != 0 {
		goto aR
	}
	bq = bn
	br = 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
aT:
	k = 1
	goto a
aE:
	a6 = 0
	if t < a6 {
		goto aU
	}
	ak = t
aV:
	if uint32(ak-13) < 4294967284 {
		k = a6
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	cK = base.I32_rem_s(L, int32(100))
	if L&3 == 0 {
		goto aW
	}
aX:
	if L < 0 {
		goto aY
	}
	cM = base.I32_rem_u_s(L, int32(400))
	a7 = cM
aZ:
	a8 = base.B2i32(a7 == 0)
a0:
	aC = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(a8*52+ak<<2)+uint32(_consts[6])))
	if u < aC {
		goto a1
	}
	al = u
a2:
	if al <= 0 {
		k = aC
		goto a
	}
	if al <= a9 {
		bc = ak
		N = al
		goto aJ
	}
	k = aC
	goto a
aU:
	ak = t + 13
	goto aV
aW:
	if cK != 0 {
		a8 = 1
		goto a0
	}
	goto aX
aY:
	cL = base.I32_rem_u_s(L^-1, int32(400))
	a7 = 399 - cL
	goto aZ
a1:
	al = a9 + u + 1
	goto a2
aF:
	an = t + 13
	goto aG
aH:
	ao = bb + u + 1
	goto aI
aK:
	if v < 3 {
		goto a3
	}
	be = v
a4:
	cP = base.I32_div_s(be*979-2919, int32(32))
	bf = j * 1461
	bg = 2
	if j < 0 {
		goto a5
	}
	bh = int32(uint32(bf) >> (uint(bg) % 32))
a6:
	if j < 0 {
		goto a7
	}
	cR = base.I32_div_u_s(j, int32(100))
	aD = cR
a8:
	*(*int32)(unsafe.Add(a, uint32(E))) = N + cP + bh - aD + aD>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto aT
a3:
	be = v + 12
	goto a4
a5:
	bh = bf >> (uint(bg) % 32)
	goto a6
a7:
	bi = -1
	cQ = base.I32_div_u_s(j^bi, int32(100))
	aD = cQ ^ bi
	goto a8
aL:
	aE = v + 12
	goto aM
aN:
	bl = bj >> (uint(bk) % 32)
	goto aO
aP:
	bm = -1
	cT = base.I32_div_u_s(j^bm, int32(100))
	aF = cT ^ bm
	goto aQ
aR:
	bo = 0
	if v < 3 {
		goto a9
	}
	bp = bo
ba:
	bq = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(bd+bp+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aE+1), float64(30.6001)))), base.F64_convert_i32_s(N)), float64(-1524)))
	br = bo
	goto aS
a9:
	bp = -1
	goto ba
X:
	k = 0
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	bu = 1
	goto Z
aa:
	m.G0 = i + 32
	m.StepsLeft = b
	return k
}
func Fn703(m *base.Module, l0 int32, l1 int32) {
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
	cm = Fn9808(m, B, a4, g, ad)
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
	ct = Fn7559(m, N, O, L)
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
	dn = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(bg)+64)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[10]))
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
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC&15)+uint32(_consts[11]))))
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
	Fn695(m, c, R, S)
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
	cJ = Fn9808(m, F, bo, k, ao)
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
	cP = Fn7559(m, U, V, T)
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
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aO&15)+uint32(_consts[11]))))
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
	Fn695(m, c, as, at)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	au = c5
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3987(m, au, 16829708, 0)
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
	da = *(*int32)(unsafe.Add(a, _consts[8]))
	aX = da
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3987(m, aX, 16829708, 0)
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
func Fn717(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aW, aX, aY, aZ, a0, ac, a1, a2, u, I, a3, a4, a5, a6, a7 int32
	var a8, a9, n, ba, ad, J, bb, bc, bd, be, bf, o, bg, bh, bi, bj int32
	var bk, K, L, v, ae, af, bl, bm, bn, bo, bp, bq, br, ag, bs, bt int32
	var N, ah, bu, bv, bw, O, P, bx, ai, by, bz, aj, bA, bB, bC, bD int32
	var bE, bF, bG, p, bH, bI, bJ, ak, bK, h, bL, al, bM, bN, am, i int32
	var bO, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX, bY, b, w, Q, an int32
	var R, bZ, b0, b1, b2, b3, b4, b5, ao, b6, x, b7, e, d, b8, f int32
	var b9, j, y, z, S, ca, ap, aq, cb, cc, cd, ce, cf, cg, ch, ar int32
	var ci, cj, ck, cl, cm, cn, co, as, cp, cq, k, T, cr, at, cs, ct int32
	var cu, cv, cw, cx, cy, cz, au, cA, cB, cC, cD, cE, cF, cG, U, V int32
	var W, X, cH, av, aw, ax, r, A, B, s, cI, cJ, Y, ay, cK, az int32
	var aA, cL, cM, cN, cO, cP, cQ, t, cR, cS, cT, aB, cU, cV, cW, cX int32
	var cY, cZ, c0, aC, c1, c2, C, Z, c3, c4, c5, c6, c7, c8, c9, aD int32
	var da, aE, db, aF, aG, dc, dd, de, df, dg, dh, di, aH, dj, dk, dl int32
	var dm, dn, do, dp, aI, dq, dr, l, aa, ds, aJ, dt, du, dv, dw, dx int32
	var dy, dz, dA, aK, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, aL, dP, dQ, dR, dS, dT, aM, dU, dV, dW, dX, dY, aN, dZ int32
	var d0, D, E, d1, d2, d3, d4, d5, d6, d7, aO, d8, aP, d9, aQ, ea int32
	var eb, ec, aR, aS, ed, ee, ef, eg, eh, ei, aT, ej, ek, el, em, en int32
	var F, G, H, eo, ep, eq, er, es, et, aU, eu, ev, ew int32
	var ab, aV int64
	_, _ = cs, dt
	g = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	u = l0
	I = g
j:
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	n = g
l:
	ba = m.G1
	ad = 0
	if base.B2i32(ba == ad)|base.B2i32(n == ad) != 0 {
		goto m
	}
	h = I
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	i = u
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
t:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(n == 3) != 0 {
		goto u
	}
v:
	en = m.G1
	if en == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	u = a1
	I = a2
	goto j
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = H
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = F
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = G
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	m.StepsLeft = c
	return 0
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	n = a9
	goto l
m:
	J = 0
	bb = m.G1
	if bb == 2 {
		goto x
	}
	K = u
	L = 264
	v = 17217080
	ae = J
	af = J
y:
	bl = m.G1
	if bl == 2 {
		goto z
	}
	ag = J
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	O = ae
	P = af
C:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(ag == ai) != 0 {
		goto D
	}
	aj = v
E:
	bA = m.G1
	if bA == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bK = m.G1
	if bK == 1 {
		F = u
		G = I
		H = 0
		goto a
	}
	h = ak
	goto n
x:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	K = bg
	L = bh
	v = bi
	ae = bk
	af = bj
	goto y
G:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ak = 0
	goto e
z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ag = br
	goto A
B:
	bt = m.G0
	N = bt - 16
	m.G0 = N
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	bu = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	O = bw
	P = N
	goto C
D:
	m.StepsLeft = c - 1
	by = Fn4468(m, O, K, L, v)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto G
	}
	aj = by
	goto E
F:
	m.G0 = P + 16
	ak = aj
	goto e
o:
	al = h + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bM&1 != 0 {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bN
I:
	i = am
	goto p
H:
	am = al
	goto I
q:
	bP = m.G1
	if bP == 2 {
		goto J
	}
	b = i
	w = g
	Q = g
	an = g
	R = g
K:
	bZ = m.G1
	if bZ == 2 {
		goto L
	}
	ao = g
M:
	b6 = m.G1
	if b6 != 0 {
		goto N
	}
	x = base.B2i32(b == 0)
O:
	b7 = m.G1
	if x|b7 == 0 {
		goto P
	}
	ca = m.G1
	ap = 0
	if base.B2i32(ca == ap)|base.B2i32(ao == ap) != 0 {
		goto Q
	}
R:
	cG = m.G1
	if cG == 0 {
		goto S
	}
	U = w
	V = Q
	W = x
	X = R
f:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	aw = U
	ax = V
U:
	r = aw
	A = ax
	B = W
	s = X
b:
	cI = m.G1
	if cI == 0 {
		goto V
	}
c:
	cK = m.G1
	if cK == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b = bU
	w = bY
	Q = bV
	an = bW
	R = bX
	goto K
d:
	aB = 1
	cU = m.G1
	if cU == aB {
		F = i
		G = h
		H = aB
		goto a
	}
	goto r
X:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = w
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	goto d
L:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ao = b5
	goto M
N:
	x = an
	goto O
P:
	base.MemoryFill(m, b, int32(0), int32(264))
	m.StepsLeft = c - 1
	e = Fn9842(m, 16384)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		S = 0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = ab
		*(*int64)(unsafe.Add(a, uint32(b)+84)) = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 16384
	m.StepsLeft = c - 1
	d = Fn9842(m, 32770)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	b8 = base.B2i32(d == 0)
	if d == 0 {
		U = w
		V = b8
		W = e
		X = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 32770
	m.StepsLeft = c - 1
	f = Fn9842(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b9 = base.B2i32(f == 0)
	if f == 0 {
		U = f
		V = b9
		W = e
		X = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f - -64
	m.StepsLeft = c - 1
	j = Fn9842(m, 896)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	if j == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j + 896
	m.StepsLeft = c - 1
	y = Fn9842(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	if y == 0 {
		r = f
		A = j
		B = e
		s = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y - -64
	m.StepsLeft = c - 1
	z = Fn9842(m, 128)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	if z == 0 {
		r = f
		A = j
		B = e
		s = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z + 128
	goto d
Y:
	r = f
	A = 0
	B = e
	s = d
	goto b
Q:
	aq = 0
	cb = m.G1
	if cb == 2 {
		goto Z
	}
	ar = aq
aa:
	ci = m.G1
	if ci == 2 {
		goto ab
	}
	as = aq
ac:
	cp = m.G1
	if cp == 0 {
		goto ad
	}
	T = ar
ae:
	cr = m.G1
	at = 0
	if base.B2i32(cr == at)|base.B2i32(as == at) != 0 {
		goto af
	}
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
ai:
	cF = m.G1
	if cF == 1 {
		goto X
	}
	goto R
Z:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ar = ch
	goto aa
aj:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + au
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = T
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + au
	goto ai
ab:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	as = co
	goto ac
ad:
	cq = m.G0
	k = cq - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 357
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16864942
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16908607
	*(*int32)(unsafe.Add(a, uint32(k))) = 16825942
	T = k
	goto ae
af:
	m.StepsLeft = c - 1
	cs = Fn9803(m, 18692832, 17010756, T)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	av = 0
	aw = av
	ax = av
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c - 1
	Fn9843(m, B)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	if s != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	if r != 0 {
		goto am
	}
	Y = A
an:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	if Y == ay {
		goto c
	}
	m.StepsLeft = c - 1
	Fn9843(m, Y)
	a = m.M
	c = m.StepsLeft
	goto c
ak:
	m.StepsLeft = c - 1
	Fn9843(m, s)
	a = m.M
	c = m.StepsLeft
	goto al
am:
	m.StepsLeft = c - 1
	Fn9843(m, r)
	a = m.M
	c = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Y = cJ
	goto an
W:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aV
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if az != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aA != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	goto d
ao:
	m.StepsLeft = c - 1
	Fn9843(m, az)
	a = m.M
	c = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn9843(m, aA)
	a = m.M
	c = m.StepsLeft
	goto ar
s:
	cW = m.G1
	if cW == 2 {
		goto as
	}
	C = i
	Z = 1
at:
	c3 = m.G1
	if c3 == 2 {
		goto au
	}
	aD = g
av:
	da = m.G1
	if C != 0 {
		goto aw
	}
	aE = 1
ax:
	if aE != 0 {
		goto ay
	}
az:
	dI = m.G1
	if dI == 0 {
		goto aA
	}
g:
	dS = m.G1
	if dS == 1 {
		F = i
		G = h
		H = 2
		goto a
	}
	goto t
as:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	C = c1
	Z = c2
	goto at
aB:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = C
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Z
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	goto g
au:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aD = c9
	goto av
aw:
	aE = da
	goto ax
ay:
	db = m.G1
	aF = 0
	if base.B2i32(db == aF)|base.B2i32(aD == aF) != 0 {
		goto aC
	}
aD:
	dH = m.G1
	if dH == 0 {
		goto aE
	}
	goto az
aC:
	aG = 0
	dc = m.G1
	if dc == 2 {
		goto aF
	}
	aH = aG
aG:
	dj = m.G1
	if dj == 2 {
		goto aH
	}
	aI = aG
aI:
	dq = m.G1
	if dq == 0 {
		goto aJ
	}
	aa = aH
aK:
	ds = m.G1
	aJ = 0
	if base.B2i32(ds == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aL
	}
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
aO:
	dG = m.G1
	if dG == 1 {
		goto aB
	}
	goto aD
aF:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aH = di
	goto aG
aP:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + aK
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aa
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + aK
	goto aO
aH:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aI = dp
	goto aI
aJ:
	dr = m.G0
	l = dr - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 562
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16885525
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16908607
	*(*int32)(unsafe.Add(a, uint32(l))) = 16825942
	aa = l
	goto aK
aL:
	m.StepsLeft = c - 1
	dt = Fn9803(m, 18692832, 17010756, aa)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = base.B2i32(Z != 0)
	goto g
u:
	aM = 2
	dU = m.G1
	if dU == aM {
		goto aQ
	}
	D = i
	E = aM
aR:
	d1 = m.G1
	if d1 == 2 {
		goto aS
	}
	aO = 0
aT:
	d8 = m.G1
	if D != 0 {
		goto aU
	}
	aP = 1
aV:
	if aP != 0 {
		goto aW
	}
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
h:
	em = m.G1
	if em == 1 {
		F = i
		G = h
		H = 3
		goto a
	}
	goto v
aQ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	D = dZ
	E = d0
	goto aR
aZ:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = E
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	goto h
aS:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aO = d7
	goto aT
aU:
	aP = d8
	goto aV
aW:
	d9 = m.G1
	aQ = 0
	if base.B2i32(d9 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto a0
	}
a1:
	eb = m.G1
	if eb == 0 {
		goto a2
	}
	goto aX
a0:
	m.StepsLeft = c - 1
	Fn9747(m, 16825942, 16908607, 538, 16793310)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto aZ
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aR = 2
	if 8 <= uint32(E-aR) {
		goto a3
	}
	aS = E
a4:
	*(*int32)(unsafe.Add(a, uint32(D)+68)) = aS
	goto h
a3:
	aS = aR
	goto a4
w:
	m.StepsLeft = c
	return h
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, cd, ce, cf, cg, ch, f, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, b, d, u, S, bj, aq, ar, as, bk, at, cs, ct, cu, cv, cw int32
	var cx, cy, i, cz, cA, bl, cB, T, e, cC, bm, au, bn, bo, cD, av int32
	var U, aw, ax, ay, az, aA, cE, bp, cF, bq, br, aB, aC, aD, aE, cG int32
	var aF, cH, bs, j, V, cI, bt, aG, cJ, cK, bu, cL, cM, bv, bw, cN int32
	var bx, aH, aI, aJ, by, W, cO, bz, cP, cQ, bA, bB, aK, v, C, X int32
	var w, cR, aL, cS, cT, cU, cV, cW, aM, cX, cY, cZ, D, bC, bD, c0 int32
	var c1, c2, c3, c4, c5, c6, bE, c7, c8, c9, da, Y, aN, aO, db, bF int32
	var dc, dd, bG, de, df, dg, dh, di, dj, dk, aP, dl, dm, dn, bH, bI int32
	var do, E, dp, Z, dq, aQ, dr, aR, ds, dt, du, dv, dw, aS, dx, dy int32
	var dz, x, bJ, bK, dA, dB, dC, dD, dE, dF, dG, bL, dH, dI, bM, F int32
	var aT, dJ, bN, bO, dK, aU, aV, dL, bP, dM, dN, aW, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, aX, dW, dX, dY, bQ, dZ, aa, d0, d1, ab, d2, bR int32
	var d3, d4, aY, d5, aZ, ac, bS, G, ad, H, d6, I, d7, bT, d8, d9 int32
	var g, ea, a0, eb, ec, ae, ed, bU, bV, ee, ef, eg, bW, J, bX, y int32
	var af, bY, ag, eh, ah, bZ, a1, a2, ei, ai, ej, ek, el, em, en, K int32
	var eo, ep, eq, er, es, L, aj, N, b0, a3, et, eu, ev, ew, ex, ey int32
	var ez, ak, eA, eB, a4, O, eC, b1, eD, eE, al, eF, eG, eH, P, am int32
	var eI, b2, eJ, eK, b3, eL, a5, eM, a6, eN, eO, b4, eP, eQ, eR, eS int32
	var eT, a7, a8, a9, ba, eU, eV, eW, eX, eY, eZ, Q, e0, e1, e2, e3 int32
	var e4, k, bb, z, bc, A, bd, e5, e6, b5, R, an, B, e7, e8, e9 int32
	var fa, fb, fc, be, fd, fe, ff, ao, bf, bg, fg, fh, fi, fj, fk, fl int32
	var fm, fn, b6, b7, fo, fp, b8, fq, fr, fs, ft, fu, fv, fw, bh, fx int32
	var fy, fz, b9, fA, ap, fB, ca, cb, bi, cc, fC, fD, fE, fF, fG, fH int32
	var l, n, o, p, q, r, s, fI, fJ, fK, fL, fM, fN, h, fO, fP int32
	var fQ int32
	_ = eP
	t = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	b = l0
	d = l1
	u = l2
	S = l3
	bj = t
	aq = t
	ar = t
	as = t
	bk = t
	at = t
l:
	cs = m.G1
	if cs == 2 {
		goto m
	}
	i = t
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	T = bj
	e = bk
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	U = S
	aw = T
	ax = aq
	ay = ar
	az = as
	aA = at
r:
	cE = m.G1
	bp = 0
	if base.B2i32(cE == bp)|base.B2i32(i == bp) != 0 {
		goto s
	}
t:
	bq = U
	br = aw
	aB = ax
	aC = ay
	aD = az
	aE = aA
u:
	cG = m.G1
	if cG != 0 {
		goto v
	}
	aF = base.B2i32(uint32(u) <= uint32(d))
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	j = aF
	V = br
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	aK = V
	v = aB
	C = aC
	X = aD
	w = aE
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	E = j
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	aQ = aK
E:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	aa = aQ
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	ab = X
I:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	aY = E
K:
	d5 = m.G1
	if d5 == 0 {
		goto L
	}
M:
	aZ = aY
	ac = aa
	bS = v
	G = C
	ad = ab
	H = w
N:
	d6 = m.G1
	if d6 != 0 {
		goto O
	}
	I = 0
P:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
	g = aZ
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	ae = ac
T:
	ed = m.G1
	if ed == 0 {
		goto U
	}
	J = g
	bX = ae
	y = I
	af = G
	bY = ad
	ag = H
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	a1 = bX
	a2 = bY
X:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	e4 = m.G1
	if e4 == 0 {
		goto c
	}
	k = J
	bb = a1
	z = y
	bc = af
	A = a2
	bd = ag
d:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	R = bb
	an = bc
	B = bd
ab:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
	ap = an
ad:
	fB = m.G1
	if fB == 0 {
		goto ae
	}
c:
	fE = m.G1
	if fE == 0 {
		goto af
	}
e:
	fH = m.G1
	if fH == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 40
	ch = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ci
	d = cr
	u = cj
	S = ck
	bj = cl
	aq = cm
	ar = co
	as = cn
	bk = cp
	at = cq
	goto l
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = s
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 40
	m.StepsLeft = c
	return
m:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	i = cy
	goto n
o:
	cA = m.G0
	bl = cA - 48
	m.G0 = bl
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	T = base.B2i32(cB&1 == 0)
	e = bl
	goto p
q:
	if T != 0 {
		bq = S
		br = T
		aB = aq
		aC = ar
		aD = as
		aE = at
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bo = e + 32
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cD - av
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av - au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au - bm
	U = e + 16
	aw = bm
	ax = au
	ay = av
	az = bn
	aA = bo
	goto r
s:
	m.StepsLeft = c - 1
	Fn6198(m, b, 17010619, U)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = U
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		s = 0
		goto a
	}
	goto t
v:
	aF = bq
	goto w
x:
	if aF != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j = bs
	V = base.B2i32(bs == 0)
	goto y
z:
	if V != 0 {
		aZ = j
		ac = V
		bS = aB
		G = aC
		ad = aD
		H = aE
		goto N
	}
	bt = 0
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aG <= bt {
		goto ai
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aG+cK-1))))
	cL = base.B2i32(bu == 10)
	cM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bv = cL + cM
	if bu == 10 {
		bx = bv
		aH = bt
		goto aj
	}
	bw = bv
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bx = bw
	aH = cN
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	by = base.B2i32(aJ != bx)
	if by == 0 {
		goto al
	}
	bz = by
am:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bB = bA + aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	aK = bB
	v = cQ
	C = bz
	X = bA
	w = aJ
	goto A
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bw = cJ
	goto ak
al:
	W = d - aI
	cO = base.B2i32(W == aH)
	if W == aH {
		J = j
		bX = aI
		y = aG
		af = W
		bY = cO
		ag = aJ
		goto V
	}
	bz = W
	goto am
B:
	aL = 0
	cS = m.G1
	if cS == 2 {
		goto an
	}
	D = j
	bC = aL
	bD = aL
ao:
	c0 = m.G1
	if c0 == 2 {
		goto ap
	}
	bE = aL
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	Y = D
	aN = bC
	aO = bD
as:
	db = m.G1
	bF = 0
	if base.B2i32(db == bF)|base.B2i32(bE == bF) != 0 {
		goto at
	}
	bG = Y
au:
	de = m.G1
	if de == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = 1
	do = m.G1
	if do == bI {
		l = j
		n = aK
		o = v
		p = C
		q = X
		r = w
		s = bI
		goto a
	}
	E = bH
	goto C
an:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aM)))
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	D = cX
	bC = cZ
	bD = cY
	goto ao
aw:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Y
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aN
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	bH = 0
	goto f
ap:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bE = c6
	goto aq
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	da = *(*int32)(unsafe.Add(a, uint32(D+4)))
	Y = da
	aN = c9
	aO = c8
	goto as
at:
	m.StepsLeft = c - 1
	dc = Fn7540(m, aO, aN, Y)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aw
	}
	bG = dc
	goto au
av:
	bH = bG
	goto f
D:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Z != 0 {
		goto ax
	}
ay:
	aQ = Z
	goto E
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	m.StepsLeft = c - 1
	Fn4535(m, dq)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4535(m, Z)
	a = m.M
	c = m.StepsLeft
	goto ay
F:
	aR = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	x = 321
	bJ = aR
	bK = aR
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	bL = aR
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	F = bJ
	aT = bK
aE:
	dJ = m.G1
	if dJ == 0 {
		goto aF
	}
	aU = x
	aV = aT
aG:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(bL == bP) != 0 {
		goto aH
	}
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
	aW = aV
g:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		l = E
		n = aQ
		o = v
		p = C
		q = X
		r = w
		s = 2
		goto a
	}
	aa = bQ
	goto G
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aS)))
	dy = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	x = dx
	bJ = dz
	bK = dy
	goto aA
aL:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = F
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bQ = 0
	goto h
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bL = dG
	goto aC
aD:
	dI = m.G0
	bM = dI - 16
	m.G0 = bM
	F = bM
	aT = base.B2i32(360 < uint32(x))
	goto aE
aF:
	if aT != 0 {
		goto aM
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[12]))))
	if bN != 0 {
		aW = bN + 18696859
		goto g
	}
aM:
	bO = 18697060
	if x < 128 {
		aW = bO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	dK = *(*int32)(unsafe.Add(a, _consts[13]))
	aU = dK
	aV = bO
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn3987(m, aU, 16905222, F)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dP = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.G0 = F + 16
	bQ = dP
	goto h
H:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	ab = d1
	goto I
J:
	bR = 1
	m.StepsLeft = c - 1
	d3 = Fn8619(m, ab, aa, bR, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == bR {
		l = E
		n = aa
		o = v
		p = C
		q = ab
		r = w
		s = 3
		goto a
	}
	aY = d3
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	goto M
O:
	I = bS
	goto P
Q:
	bT = 1
	m.StepsLeft = c - 1
	d8 = Fn4469(m, bT, 16)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == bT {
		l = aZ
		n = ac
		o = I
		p = G
		q = ad
		r = H
		s = 4
		goto a
	}
	g = d8
	goto R
S:
	a0 = 1
	m.StepsLeft = c - 1
	eb = Fn4469(m, a0, a0)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == a0 {
		l = g
		n = ac
		o = I
		p = G
		q = ad
		r = H
		s = 5
		goto a
	}
	ae = eb
	goto T
U:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bV != ee {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bW = d - eg
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bW
	k = g
	bb = bW
	z = I
	bc = G
	A = u - d
	bd = H
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bV
	goto aO
W:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	ah = u - d
	bZ = base.B2i32(y <= ah^2147483647)
	if y <= ah^2147483647 {
		k = J
		bb = bZ
		z = y
		bc = af
		A = ah
		bd = ag
		goto d
	}
	a1 = bZ
	a2 = ah
	goto X
Y:
	ai = 0
	ej = m.G1
	if ej == 2 {
		goto aP
	}
	L = b
	aj = 16862314
	N = ai
	b0 = ai
	a3 = ai
aQ:
	et = m.G1
	if et == 2 {
		goto aR
	}
	ak = ai
aS:
	eA = m.G1
	if eA == 0 {
		goto aT
	}
	O = b0
aU:
	eC = m.G1
	b1 = 0
	if base.B2i32(eC == b1)|base.B2i32(ak == b1) != 0 {
		goto aV
	}
	al = aj
aW:
	eF = m.G1
	if eF == 0 {
		goto aX
	}
	P = N
	am = a3
aY:
	eI = m.G1
	if P != 0 {
		goto aZ
	}
	b2 = 1
a0:
	if b2 != 0 {
		goto a1
	}
	a6 = P
a2:
	eN = m.G1
	if eN == 0 {
		goto a3
	}
a4:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(ak == 2) != 0 {
		goto a5
	}
a6:
	eR = m.G1
	if eR == 0 {
		goto a7
	}
i:
	e3 = m.G1
	if e3 == 1 {
		l = J
		n = a1
		o = y
		p = af
		q = a2
		r = ag
		s = 6
		goto a
	}
	goto Z
aP:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	ep = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(K)+16))
	es = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = eo
	aj = es
	N = ep
	b0 = eq
	a3 = er
	goto aQ
b:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ba
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a9
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 20
	goto i
aR:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ak = ez
	goto aS
aT:
	eB = m.G0
	a4 = eB - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = N
	O = a4
	goto aU
aV:
	m.StepsLeft = c - 1
	eD = Fn7442(m, aj, N)
	a = m.M
	c = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		a7 = aj
		a8 = N
		a9 = a3
		ba = 0
		goto b
	}
	al = eD
	goto aW
aX:
	eG = *(*int32)(unsafe.Add(a, uint32(L)+256))
	eH = *(*int32)(unsafe.Add(a, _consts[14]))
	P = eH
	am = eG
	goto aY
aZ:
	b2 = eI
	goto a0
a1:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ak == 1) != 0 {
		goto a8
	}
	a5 = P
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
bb:
	a6 = a5
	goto a2
a8:
	m.StepsLeft = c - 1
	eK = Fn7933(m, 16823963, 13)
	a = m.M
	c = m.StepsLeft
	b3 = 1
	eL = m.G1
	if eL == b3 {
		a7 = al
		a8 = P
		a9 = am
		ba = b3
		goto b
	}
	a5 = eK
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[14])) = a5
	goto bb
a3:
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	goto a4
a5:
	b4 = 1
	m.StepsLeft = c - 1
	eP = Fn8619(m, am, a6, b4, O)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == b4 {
		a7 = al
		a8 = a6
		a9 = am
		ba = 2
		goto b
	}
	goto a6
a7:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(L)+240)))
	eT = eS | 4096
	*(*uint16)(unsafe.Add(a, uint32(L)+240)) = uint16(eT)
	m.G0 = O + 16
	goto i
aa:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = z + A
	R = b5
	an = b5 + 1
	B = e6
	goto ab
ac:
	e8 = m.G1
	if e8 == 2 {
		goto bc
	}
	ao = B
	bf = an
	bg = 1
bd:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto be
	}
	b6 = 0
bf:
	if base.B2i32(fg == 0)|base.B2i32(b6 == 0) != 0 {
		goto bg
	}
	b8 = ao
bh:
	fq = m.G1
	if fq == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		l = k
		n = R
		o = z
		p = an
		q = A
		r = B
		s = 7
		goto a
	}
	ap = b9
	goto ad
bc:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ao = fd
	bf = fe
	bg = ff
	goto bd
bj:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = b7
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	b9 = 0
	goto j
be:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	b6 = fn
	goto bf
bg:
	b7 = 0
	m.StepsLeft = c - 1
	fo = Fn4607(m, ao, bf, bg, b7)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bj
	}
	b8 = fo
	goto bh
bi:
	b9 = b8
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ap
	if A != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	fC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(R+fC))) = uint8(fD)
	goto c
bk:
	ca = -1
	if uint32(z+B) < uint32(d) {
		goto bm
	}
	cb = d - B
bn:
	if uint32(d) < uint32(B) {
		goto bo
	}
	bi = cb
bp:
	if bi == -1 {
		goto bq
	}
	cc = ap + bi
br:
	base.MemoryCopy(m, z+ap, cc, A)
	goto bl
bm:
	cb = ca
	goto bn
bo:
	bi = ca
	goto bp
bq:
	cc = d
	goto br
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	fF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u - fG
	goto e
ag:
	m.G0 = e + 48
	goto ah
}
func Fn1296(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, b3, b4, b5, b6, b7, aY, b8, T, b9, ca, cb, cc, cd, ce, cf int32
	var am, cg, aZ, U, ch, ci, cj, ck, cl, an, cm, cn, co, e, E, a0 int32
	var cp, cq, cr, cs, ct, cu, cv, F, cw, y, cx, cy, a1, a2, a3, z int32
	var A, cz, ao, a4, cA, a5, cB, cC, cD, a6, cE, G, a7, H, I, cF int32
	var a8, cG, cH, a9, ap, aq, cI, cJ, V, cK, cL, cM, ba, bb, bc, cN int32
	var cO, ar, cP, cQ, cR, W, X, Y, Z, cS, cT, cU, cV, cW, cX, as int32
	var cY, cZ, c0, bd, c1, aa, c2, c3, c4, c5, c6, c7, c8, k, c9, da int32
	var db, dc, dd, de, d, ab, be, bf, J, K, df, dg, dh, di, dj, dk int32
	var dl, h, dm, dn, bg, at, c, do, au, bh, dp, av, aw, dq, l, L int32
	var n, dr, ds, bi, bj, dt, du, dv, dw, dx, ax, dy, bk, dz, dA, dB int32
	var dC, dD, dE, dF, bl, dG, bm, dH, ac, dI, bn, bo, dJ, dK, f, dL int32
	var bp, bq, br, dM, bs, dN, dO, dP, dQ, dR, dS, dT, ay, dU, dV, dW int32
	var az, dX, aA, dY, bt, dZ, N, O, B, d0, bu, d1, d2, ad, ae, af int32
	var d3, d4, d5, aB, aC, aD, d6, aE, d7, d8, d9, ea, eb, P, ec, ed int32
	var ee, ef, eg, aF, aG, ag, bv, bw, eh, ei, ej, ek, el, em, en, bx int32
	var eo, ep, aH, by, eq, er, es, aI, aJ, et, bz, eu, ev, bA, ew, ex int32
	var ey, ez, eA, eB, eC, Q, eD, eE, eF, bB, eG, o, eH, ah, aK, eI int32
	var eJ, ai, bC, eK, bD, eL, eM, aL, bE, eN, eO, bF, C, aj, aM, aN int32
	var eP, eQ, eR, eS, bG, aO, aP, aQ, aR, eT, eU, ak, eV, eW, eX, bH int32
	var bI, bJ, bK, bL, eY, eZ, aS, e0, e1, e2, p, q, r, s, t, u int32
	var e3, e4, e5, e6, e7, e8, v, e9, fa, fb, bM, bN, fc, bO, fd, bP int32
	var bQ, fe, ff, fg, fh, fi, fj, bR, fk, fl, fm int32
	var fn, aT, fo, aU, fp, g, bS, bT, al, R, fq, fr, w, bU, bV, i int64
	var bW, bX, S, bY, fs, ft, bZ, aV, aW, fu, b0, D, aX, b1, x, b2 int64
	j = 0
	b3 = m.G1
	if b3 == 2 {
		goto k
	}
	T = l0
	aT = 0
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	am = j
n:
	cg = m.G1
	aZ = 0
	if base.B2i32(cg == aZ)|base.B2i32(am == aZ) != 0 {
		goto o
	}
	aa = T
p:
	c2 = m.G1
	if c2 == 0 {
		goto q
	}
	aU = aT
r:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(am == 1) != 0 {
		goto s
	}
	bO = aa
t:
	fd = m.G1
	if fd == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	fn = *(*int64)(unsafe.Add(a, uint32(aY)+4))
	T = b8
	aT = fn
	goto l
f:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bQ
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bP
	*(*int64)(unsafe.Add(a, uint32(bR)+4)) = b2
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	m.StepsLeft = b
	return 0
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	am = cf
	goto n
o:
	U = 0
	ch = m.G1
	if ch == 2 {
		goto v
	}
	e = T
	E = U
	a0 = U
w:
	cp = m.G1
	if cp == 2 {
		goto x
	}
	F = U
y:
	cw = m.G1
	if cw != 0 {
		goto z
	}
	y = base.B2i32(e == 0)
A:
	cx = m.G1
	if cx == 0 {
		goto B
	}
	a3 = U
	z = E
	A = y
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
E:
	cA = m.G1
	a5 = 0
	if base.B2i32(cA == a5)|base.B2i32(F == a5) != 0 {
		goto F
	}
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
I:
	cD = m.G1
	if cD == 0 {
		goto J
	}
	H = z
	I = A
d:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	a9 = e
	ap = H
	aq = I
N:
	cI = m.G1
	if cI == 0 {
		goto O
	}
	V = a9
P:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(F == 2) != 0 {
		goto Q
	}
R:
	cM = m.G1
	if cM == 0 {
		goto S
	}
	ba = V
	bb = ap
	bc = aq
T:
	cN = m.G1
	if cN == 0 {
		goto U
	}
	ar = ba
V:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(F == 3) != 0 {
		goto W
	}
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c1 = m.G1
	if c1 == 1 {
		bP = T
		b2 = aT
		bQ = 0
		goto f
	}
	aa = bd
	goto p
v:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(an)))
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	co = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e = cm
	E = co
	a0 = cn
	goto w
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = Z
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(as))) = W
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = X
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bd = 0
	goto g
x:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	F = cv
	goto y
z:
	y = a0
	goto A
B:
	if y != 0 {
		H = E
		I = y
		goto d
	}
	if e&3 != 0 {
		H = E
		I = y
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if cy&31 != 12 {
		H = E
		I = y
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = a1 & -2
	a3 = a2
	z = a1
	A = a2
	goto C
D:
	ao = a3
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 17923376 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	if a4 != 0 {
		ao = a4
		goto Z
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4013(m, A, 17923376)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		W = e
		X = z
		Y = A
		Z = 0
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a6 = e + 20
	if z&1 == 0 {
		goto aa
	}
	G = a6
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a7&1 == 0 {
		a9 = G
		ap = z
		aq = A
		goto N
	}
	if a7&64 != 0 {
		ba = G
		bb = z
		bc = A
		goto T
	}
	bd = G
	goto g
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(a6)))
	G = cE
	goto ab
K:
	m.StepsLeft = b - 1
	Fn4014(m, e, 16879086)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cG = m.G1
	if cG == a8 {
		W = e
		X = H
		Y = I
		Z = a8
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	V = cJ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3987(m, V, 16848237, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		W = V
		X = ap
		Y = aq
		Z = 2
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cO = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = cO
	goto V
W:
	m.StepsLeft = b - 1
	Fn3987(m, ar, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		W = ar
		X = bb
		Y = bc
		Z = 3
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fo = *(*int64)(unsafe.Add(a, uint32(aa)+96))
	aU = fo
	goto r
s:
	c4 = m.G1
	if c4 == 2 {
		goto ac
	}
	d = j
	ab = 0
	be = j
	bf = j
	J = j
	K = j
	g = aU
ad:
	df = m.G1
	if df == 2 {
		goto ae
	}
	h = j
af:
	dm = m.G1
	if dm == 0 {
		goto ag
	}
	at = be
	c = bf
ah:
	do = m.G1
	if do == 0 {
		goto ai
	}
	l = d
	L = ab
	n = at
	R = g
aj:
	dr = m.G1
	if dr|L != 0 {
		goto ak
	}
	bX = 1
	bt = L
	S = R<<(uint(bX)%64) | bX
al:
	dZ = m.G1
	if dZ == 0 {
		goto am
	}
	N = bt
	O = J
	B = K
an:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 1) != 0 {
		goto ao
	}
ap:
	d2 = m.G1
	if d2 == 0 {
		goto aq
	}
	ad = l
	ae = N
	af = O
	aW = S
ar:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 2) != 0 {
		goto as
	}
at:
	d5 = m.G1
	if d5 != 0 {
		goto au
	}
	fu = *(*int64)(unsafe.Add(a, uint32(c)+56))
	b0 = fu
av:
	aB = ad
	aC = ae
	aD = af
	D = b0
aw:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 3) != 0 {
		goto ax
	}
	o = aC
ay:
	eH = m.G1
	if eH == 0 {
		goto az
	}
	C = aB
	aj = n
	aM = aD
	aN = B
aA:
	eP = m.G1
	if eP == 0 {
		goto aB
	}
aC:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(h == 4) != 0 {
		goto aD
	}
c:
	eS = m.G1
	if eS == 0 {
		goto aE
	}
	bG = C
	aO = o
	aP = aj
	aQ = aM
	aR = aN
	aX = D
aF:
	eT = m.G1
	if eT == 0 {
		goto aG
	}
	ak = bG
aH:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 5) != 0 {
		goto aI
	}
aJ:
	eX = m.G1
	if eX == 0 {
		goto aK
	}
	bH = ak
	bI = aO
	bJ = aP
	bK = aQ
	bL = aR
	b1 = aX
aL:
	eY = m.G1
	if eY == 0 {
		goto aM
	}
	aS = bH
aN:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 6) != 0 {
		goto aO
	}
aP:
	e2 = m.G1
	if e2 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bN = 1
	fc = m.G1
	if fc == bN {
		bP = aa
		b2 = aU
		bQ = bN
		goto f
	}
	bO = bM
	goto t
ac:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 32
	c8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c8)))
	fp = *(*int64)(unsafe.Add(a, uint32(k)))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	da = *(*int32)(unsafe.Add(a, uint32(k)+16))
	db = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	de = *(*int32)(unsafe.Add(a, uint32(k)+20))
	d = dd
	ab = de
	be = c9
	bf = da
	J = db
	K = dc
	g = fp
	goto ad
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = u
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = t
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 32
	bM = 0
	goto h
ae:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	h = dl
	goto af
ag:
	dn = m.G0
	bg = dn + -64
	m.G0 = bg
	at = base.B2i32(d < 1000000)
	c = bg
	goto ah
ai:
	if at == 0 {
		goto aR
	}
	if 0 <= d {
		aw = d
		al = g
		goto i
	}
	bh = -1
	dp = base.I32_div_u_s(d^bh, int32(1000000))
	av = dp ^ bh
	bT = base.I64_extend_i32_s(av)
	if g < int64(-9223372036854775807-1)-bT {
		bH = d
		bI = ab
		bJ = av
		bK = J
		bL = K
		b1 = g
		goto aL
	}
	aw = av*-1000000 + d
	al = g + bT
i:
	dq = *(*int32)(unsafe.Add(a, _consts[17]))
	l = aw * 1000
	L = base.B2i32(al - -4611686018427387904 < 0)
	n = dq
	R = al
	goto aj
aR:
	au = base.I32_div_u_s(d, int32(1000000))
	bS = base.I64_extend_i32_u(au)
	if bS^9223372036854775807 < g {
		bG = d
		aO = ab
		aP = au
		aQ = J
		aR = K
		aX = g
		goto aF
	}
	aw = au*-1000000 + d
	al = g + bS
	goto i
ak:
	ds = m.G1
	bi = 0
	if base.B2i32(ds == bi)|base.B2i32(h == bi) != 0 {
		goto aS
	}
	aA = L
aT:
	dY = m.G1
	if dY != 0 {
		goto aU
	}
	bW = base.I64_extend_i32_u(aA)
aV:
	bt = aA
	S = bW
	goto al
aS:
	bj = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	w = R
	bk = bj
	bU = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bl = bj
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	ac = bk
	i = bU
a1:
	dI = m.G1
	bn = 0
	if base.B2i32(dI == bn)|base.B2i32(bl == bn) != 0 {
		goto a2
	}
	f = ac
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dX = m.G1
	if dX == 1 {
		p = l
		q = L
		r = n
		s = J
		t = K
		x = R
		u = 0
		goto a
	}
	aA = az
	goto aT
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dx)))
	fq = *(*int64)(unsafe.Add(a, uint32(ax)))
	fr = *(*int64)(unsafe.Add(a, uint32(ax)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	w = fq
	bk = dy
	bU = fr
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = w
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(ay)+12)) = i
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	az = 0
	goto e
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bl = dF
	goto aZ
a0:
	if !(uint64(w+1073741824) <= 2147483647) {
		bV = w >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[18]))
		ac = dH
		i = bV ^ w - bV
		goto a1
	}
	bm = 1
	az = base.I32_wrap_i64(w)<<(uint(bm)%32) | bm
	goto e
a2:
	bo = 1
	m.StepsLeft = b - 1
	dJ = Fn3246(m, ac, 2, bo)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bo {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = i
	if 4294967296 <= uint64(i) {
		goto a7
	}
	bs = base.B2i32(base.I32_wrap_i64(i) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bs
a9:
	if w < 0 {
		goto ba
	}
bb:
	az = f
	goto e
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto bc
	}
	bq = 0
bd:
	if 4294967296 <= uint64(i) {
		goto be
	}
	br = bq
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bp&-16744449 | br
	goto a9
bc:
	bq = 32768
	goto bd
be:
	br = 65536
	goto bf
a7:
	bs = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
aU:
	bW = R
	goto aV
am:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
	bY = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bY
	N = c + 40
	O = c + 32
	B = c + 24
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8205(m, N, O, B)
	a = m.M
	b = m.StepsLeft
	bu = 1
	d1 = m.G1
	if d1 == bu {
		p = l
		q = N
		r = n
		s = O
		t = B
		x = S
		u = bu
		goto a
	}
	goto ap
aq:
	if l != 0 {
		ft = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ft
		bZ = 1
		aV = base.I64_extend_i32_s(l)<<(uint(bZ)%64) | bZ
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = aV
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aV
		ad = c + 56
		ae = c + 16
		af = c + 8
		aW = aV
		goto ar
	}
	fs = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aB = l
	aC = N
	aD = O
	D = fs
	goto aw
as:
	m.StepsLeft = b - 1
	Fn8206(m, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		p = ad
		q = ae
		r = n
		s = af
		t = B
		x = aW
		u = 2
		goto a
	}
	goto at
au:
	b0 = aW
	goto av
ax:
	aE = 0
	d7 = m.G1
	if d7 == 2 {
		goto bg
	}
	aF = n
	aG = 32
	ag = 18084560
	bv = aE
	bw = aE
bh:
	eh = m.G1
	if eh == 2 {
		goto bi
	}
	bx = aE
bj:
	eo = m.G1
	if eo == 0 {
		goto bk
	}
	aI = bv
	aJ = bw
bl:
	et = m.G1
	bz = 0
	if base.B2i32(et == bz)|base.B2i32(bx == bz) != 0 {
		goto bm
	}
	bA = ag
bn:
	ew = m.G1
	if ew == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eG = m.G1
	if eG == 1 {
		p = aB
		q = aC
		r = n
		s = aD
		t = B
		x = D
		u = 3
		goto a
	}
	o = bB
	goto ay
bg:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 20
	eb = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(P)))
	ed = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aF = ec
	aG = ed
	ag = ee
	bv = eg
	bw = ef
	goto bh
bp:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aI
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
	bB = 0
	goto j
bi:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bx = en
	goto bj
bk:
	ep = m.G0
	aH = ep - 16
	m.G0 = aH
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = by
	eq = *(*int32)(unsafe.Add(a, uint32(by+28)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+12)))
	es = *(*int32)(unsafe.Add(a, uint32(er+328)))
	aI = es
	aJ = aH
	goto bl
bm:
	m.StepsLeft = b - 1
	eu = Fn4468(m, aI, aF, aG, ag)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bp
	}
	bA = eu
	goto bn
bo:
	m.G0 = aJ + 16
	bB = bA
	goto j
az:
	ah = o + 20
	aK = o + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eI&1 == 0 {
		goto bq
	}
	ai = ah
br:
	*(*int64)(unsafe.Add(a, uint32(ai))) = 1
	*(*int32)(unsafe.Add(a, uint32(ai+20))) = 2
	bC = ai + 28
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	bD = eK&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(bD)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eL&1 == 0 {
		goto bs
	}
	aL = ah
bt:
	*(*int64)(unsafe.Add(a, uint32(aL))) = D
	bE = aL + 28
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	eO = eN & 51199
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(eO)
	bF = base.I32_wrap_i64(D)
	C = bF
	aj = bF & 1
	aM = aK
	aN = bD
	goto aA
bq:
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = eJ
	goto br
bs:
	eM = *(*int32)(unsafe.Add(a, uint32(ah)))
	aL = eM
	goto bt
aB:
	if aj != 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	if C&2 != 0 {
		goto c
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4461(m, o, C)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		p = C
		q = o
		r = aj
		s = aM
		t = aN
		x = D
		u = 4
		goto a
	}
	goto c
aE:
	m.G0 = c - -64
	bM = o
	goto h
aG:
	eU = *(*int32)(unsafe.Add(a, _consts[19]))
	ak = eU
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3987(m, ak, 16884153, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		p = ak
		q = aO
		r = aP
		s = aQ
		t = aR
		x = aX
		u = 5
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	eZ = *(*int32)(unsafe.Add(a, _consts[19]))
	aS = eZ
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3987(m, aS, 16884153, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		p = aS
		q = bI
		r = bJ
		s = bK
		t = bL
		x = b1
		u = 6
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return bO
}
func Fn1328(m *base.Module, l0 int32) int32 {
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
	eX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+36))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = eW
	cD = eX
	bH = eY
	aP = e5
	bI = eZ
	X = e0
	cE = e1
	G = e2
	H = e3
	I = e4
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
	if bL == 17923376 {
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
	Fn4013(m, aa, 17923376)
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
	Fn4014(m, w, 16879086)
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
	Fn3987(m, aR, 16848237, 0)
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
	Fn3987(m, bO, 16802556, 0)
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
	Fn1362(m, c, 2)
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
	Fn1372(m, c, dh)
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
	gC = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	gD = Fn3558(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = gD
	b5 = gC
	goto bd
be:
	m.StepsLeft = b - 1
	gF = Fn7546(m, b5, a7, b2, b4)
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
	g0 = Fn8336(m, ae, P, bb, Q, R, 393216)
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
	hk = Fn8345(m, bd)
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
	Fn4116(m, be)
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
	hD = Fn1374(m, c, bf, 2)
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
	iX = *(*int32)(unsafe.Add(a, uint32((iW^bp)&255<<2)+uint32(_consts[21])))
	cj = iX ^ int32(uint32(bp)>>8)
	if L == 1 {
		N = cj
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ez = 2
	iZ = *(*int32)(unsafe.Add(a, uint32((iY^cj)&255<<(uint(ez)%32))+uint32(_consts[21])))
	ck = iZ ^ int32(uint32(cj)>>8)
	if L == ez {
		N = ck
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	i1 = *(*int32)(unsafe.Add(a, uint32((i0^ck)&255<<2)+uint32(_consts[21])))
	cl = i1 ^ int32(uint32(ck)>>8)
	if L == 3 {
		N = cl
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	i3 = *(*int32)(unsafe.Add(a, uint32((i2^cl)&255<<2)+uint32(_consts[21])))
	cm = i3 ^ int32(uint32(cl)>>8)
	if L == 4 {
		N = cm
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	i5 = *(*int32)(unsafe.Add(a, uint32((i4^cm)&255<<2)+uint32(_consts[21])))
	cn = i5 ^ int32(uint32(cm)>>8)
	if L == 5 {
		N = cn
		goto b
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	i7 = *(*int32)(unsafe.Add(a, uint32((i6^cn)&255<<2)+uint32(_consts[21])))
	co = i7 ^ int32(uint32(cn)>>8)
	if L == 6 {
		N = co
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	i9 = *(*int32)(unsafe.Add(a, uint32((i8^co)&255<<2)+uint32(_consts[21])))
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
	hK = *(*int32)(unsafe.Add(a, uint32((hJ^bi)&255<<2)+uint32(_consts[21])))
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
	hM = *(*int32)(unsafe.Add(a, uint32((hL^ca)&255<<(uint(cb)%32))+uint32(_consts[21])))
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
	hO = *(*int32)(unsafe.Add(a, uint32((hN^cc)&255<<2)+uint32(_consts[21])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32((hP^cd)&255<<2)+uint32(_consts[21])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(av)%32))&g)+uint32(_consts[22])))
	aw = 14
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aw)%32))&g)+uint32(_consts[23])))
	ax = 6
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(ax)%32))&g)+uint32(_consts[24])))
	ay = 255
	az = 2
	hV = *(*int32)(unsafe.Add(a, uint32(bj&ay<<(uint(az)%32))+uint32(_consts[25])))
	dS = hS ^ (hT ^ (hU ^ hV))
	hW = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bk = hW ^ dQ
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(av)%32))&g)+uint32(_consts[22])))
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aw)%32))&g)+uint32(_consts[23])))
	hZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(ax)%32))&g)+uint32(_consts[24])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bk&ay<<(uint(az)%32))+uint32(_consts[25])))
	dT = hX ^ (hY ^ (hZ ^ h0))
	h1 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bl = h1 ^ dP
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(av)%32))&g)+uint32(_consts[22])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aw)%32))&g)+uint32(_consts[23])))
	h4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(ax)%32))&g)+uint32(_consts[24])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bl&ay<<(uint(az)%32))+uint32(_consts[25])))
	dU = h2 ^ (h3 ^ (h4 ^ h5))
	h6 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bm = h6 ^ dN
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(av)%32))&g)+uint32(_consts[22])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aw)%32))&g)+uint32(_consts[23])))
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(ax)%32))&g)+uint32(_consts[24])))
	ia = *(*int32)(unsafe.Add(a, uint32(bm&ay<<(uint(az)%32))+uint32(_consts[25])))
	dV = h7 ^ (h8 ^ (h9 ^ ia))
	ib = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bn = ib ^ dO
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(av)%32))&g)+uint32(_consts[22])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aw)%32))&g)+uint32(_consts[23])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(ax)%32))&g)+uint32(_consts[24])))
	ig = *(*int32)(unsafe.Add(a, uint32(bn&ay<<(uint(az)%32))+uint32(_consts[25])))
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
	im = *(*int32)(unsafe.Add(a, uint32(d4&e<<(uint(f)%32))+uint32(_consts[21])))
	d5 = int32(uint32(d4)>>(uint(d)%32)) ^ im
	in = *(*int32)(unsafe.Add(a, uint32(d5&e<<(uint(f)%32))+uint32(_consts[21])))
	d6 = int32(uint32(d5)>>(uint(d)%32)) ^ in
	io = *(*int32)(unsafe.Add(a, uint32(d6&e<<(uint(f)%32))+uint32(_consts[21])))
	d7 = int32(uint32(d6)>>(uint(d)%32)) ^ io
	ip = *(*int32)(unsafe.Add(a, uint32(d7&e<<(uint(f)%32))+uint32(_consts[21])))
	d8 = ik ^ (ip ^ d1) ^ int32(uint32(d7)>>(uint(d)%32))
	iq = *(*int32)(unsafe.Add(a, uint32(d8&e<<(uint(f)%32))+uint32(_consts[21])))
	d9 = int32(uint32(d8)>>(uint(d)%32)) ^ iq
	ir = *(*int32)(unsafe.Add(a, uint32(d9&e<<(uint(f)%32))+uint32(_consts[21])))
	ea = int32(uint32(d9)>>(uint(d)%32)) ^ ir
	is = *(*int32)(unsafe.Add(a, uint32(ea&e<<(uint(f)%32))+uint32(_consts[21])))
	eb = int32(uint32(ea)>>(uint(d)%32)) ^ is
	it = *(*int32)(unsafe.Add(a, uint32(eb&e<<(uint(f)%32))+uint32(_consts[21])))
	ec = ij ^ (it ^ d0) ^ int32(uint32(eb)>>(uint(d)%32))
	iu = *(*int32)(unsafe.Add(a, uint32(ec&e<<(uint(f)%32))+uint32(_consts[21])))
	ed = int32(uint32(ec)>>(uint(d)%32)) ^ iu
	iv = *(*int32)(unsafe.Add(a, uint32(ed&e<<(uint(f)%32))+uint32(_consts[21])))
	ee = int32(uint32(ed)>>(uint(d)%32)) ^ iv
	iw = *(*int32)(unsafe.Add(a, uint32(ee&e<<(uint(f)%32))+uint32(_consts[21])))
	ef = int32(uint32(ee)>>(uint(d)%32)) ^ iw
	ix = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[21])))
	eg = ii ^ (ix ^ d2) ^ int32(uint32(ef)>>(uint(d)%32))
	iy = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[21])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ iy
	iz = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[21])))
	ei = int32(uint32(eh)>>(uint(d)%32)) ^ iz
	iA = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[21])))
	ej = int32(uint32(ei)>>(uint(d)%32)) ^ iA
	iB = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[21])))
	ek = ih ^ (iB ^ d3) ^ int32(uint32(ej)>>(uint(d)%32))
	iC = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[21])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ iC
	iD = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[21])))
	em = int32(uint32(el)>>(uint(d)%32)) ^ iD
	iE = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[21])))
	en = int32(uint32(em)>>(uint(d)%32)) ^ iE
	iF = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[21])))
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
	iH = *(*int32)(unsafe.Add(a, uint32((iG^ch)&J<<(uint(E)%32))+uint32(_consts[21])))
	z = 8
	ep = iH ^ int32(uint32(ch)>>(uint(z)%32))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^ep)&J<<(uint(E)%32))+uint32(_consts[21])))
	eq = int32(uint32(ep)>>(uint(z)%32)) ^ iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y+E))))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^eq)&J<<(uint(E)%32))+uint32(_consts[21])))
	er = int32(uint32(eq)>>(uint(z)%32)) ^ iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^er)&J<<(uint(E)%32))+uint32(_consts[21])))
	es = int32(uint32(er)>>(uint(z)%32)) ^ iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	iP = *(*int32)(unsafe.Add(a, uint32((iO^es)&J<<(uint(E)%32))+uint32(_consts[21])))
	et = int32(uint32(es)>>(uint(z)%32)) ^ iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	iR = *(*int32)(unsafe.Add(a, uint32((iQ^et)&J<<(uint(E)%32))+uint32(_consts[21])))
	eu = int32(uint32(et)>>(uint(z)%32)) ^ iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	iT = *(*int32)(unsafe.Add(a, uint32((iS^eu)&J<<(uint(E)%32))+uint32(_consts[21])))
	ev = int32(uint32(eu)>>(uint(z)%32)) ^ iT
	ew = 7
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(y+ew))))
	iV = *(*int32)(unsafe.Add(a, uint32((iU^ev)&J<<(uint(E)%32))+uint32(_consts[21])))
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
	jc = Fn7522(m, x, bq)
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
	jm = Fn3602(m, aF, br, aE)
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
	jp = Fn1373(m, A, bs, 2)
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
	jP = Fn3592(m, F, bv)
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
	eL = Fn3559(m, aJ)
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
	jV = Fn8347(m, aK, F)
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
	j0 = Fn3592(m, aL, by)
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
	j8 = Fn7550(m, bz, aJ, cC, cB, bA)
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
func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eq, er, es, et, eu, n, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, c, R, S, ce, cf, E, cg, ch, ci, cj, eF, eG, eH, eI, eJ int32
	var eK, eL, d, eM, eN, ck, cl, cm, cn, T, U, bf, bg, p, eO, co int32
	var v, w, x, eP, cp, at, au, eQ, cq, bh, eR, eS, eT, eU, eV, V int32
	var eW, eX, eY, eZ, e0, y, av, bi, cr, bj, e1, e2, e3, e4, e5, e6 int32
	var e7, aw, e8, e9, ax, ay, az, fa, cs, fb, fc, aA, fd, ct, fe, ff int32
	var fg, bk, aB, bl, aC, fh, fi, cu, fj, aD, fk, fl, cv, fm, bm, bn int32
	var bo, bp, fn, fo, fp, fq, fr, fs, W, ft, fu, fv, cw, fw, bq, fx int32
	var aE, br, fy, bs, fz, fA, fB, fC, fD, aF, fE, fF, fG, fH, aG, bt int32
	var cx, cy, fI, fJ, fK, fL, fM, fN, fO, cz, fP, fQ, fR, bu, bv, fS int32
	var cA, fT, fU, cB, fV, fW, fX, fY, fZ, f0, f1, aH, f2, f3, f4, cC int32
	var cD, f5, cE, F, cF, f6, aI, f7, cG, f8, f9, bw, ga, gb, aJ, bx int32
	var gc, t, cH, cI, cJ, q, by, gd, cK, cL, ge, cM, aK, bz, bA, gf int32
	var bB, gg, gh, gi, gj, gk, cN, gl, gm, G, cO, gn, gp, gq, gr, gs int32
	var gt, gu, cP, gv, cQ, bC, X, gw, gx, cR, gy, gz, cS, gA, gB, cT int32
	var gC, aL, Y, gD, cU, gE, cV, gF, cW, cX, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, cY, gQ, gR, gS, gT, gU, aM, aN, gV, bD, cZ, aO int32
	var r, z, Z, gW, c0, gX, H, gY, gZ, g0, g1, g2, aa, g3, g4, g5 int32
	var g6, g7, aP, c1, c2, c3, c4, g8, g9, ha, hb, hc, hd, he, aQ, hf int32
	var hg, c5, c6, c7, bE, hh, hi, ab, ac, ad, aR, hj, c8, aS, hk, c9 int32
	var hl, hm, ae, hn, da, I, db, ho, dc, aT, hp, hq, dd, hr, J, hs int32
	var bF, ht, de, hu, hv, bG, hw, hx, df, hy, bH, bI, bJ, bK, hz, hA int32
	var hB, hC, hD, hE, af, hF, hG, hH, dg, hI, bL, hJ, bM, hK, dh, ag int32
	var K, hL, di, hM, dj, hN, hO, hP, hQ, hR, dk, hS, hT, ah, dl, hU int32
	var hV, hW, hX, hY, hZ, h0, dm, h1, h2, bN, h3, dn, h4, h5, do, h6 int32
	var h7, h8, h9, ia, ib, ic, dp, id, ie, ig, dq, ih, bO, ii, bP, ij int32
	var aU, ik, bQ, il, im, in, io, ip, aV, iq, ir, is, it, aW, bR, dr int32
	var ds, iu, iv, iw, ix, iy, iz, iA, dt, iB, iC, iD, bS, bT, iE, du int32
	var iF, iG, dv, iH, iI, iJ, iK, iL, iM, iN, aX, iO, iP, iQ, dw, iR int32
	var dx, A, aY, ai, iS, iT, dy, iU, iV, dz, iW, dA, dB, dC, dD, bU int32
	var dE, dF, iX, bV, bW, iY, dG, dH, B, dI, bX, dJ, C, dK, aZ, iZ int32
	var bY, dL, dM, a0, s, D, aj, i0, dN, i1, L, i2, i3, i4, i5, i6 int32
	var ak, i7, i8, i9, ja, jb, a1, dO, dP, dQ, dR, jc, jd, je, jf, jg int32
	var jh, ji, a2, jj, jk, dS, dT, dU, bZ, jl, jm, al, am, an, a3, jn int32
	var dV, a4, jo, dW, jp, jq, ao, jr, dX, N, dY, js, dZ, a5, jt, ju int32
	var d0, jv, O, jw, b0, jx, d1, jy, jz, b1, jA, jB, d2, jC, b2, b3 int32
	var b4, b5, jD, jE, jF, jG, jH, jI, ap, jJ, jK, jL, d3, jM, b6, jN int32
	var a6, jO, d4, P, Q, jP, d5, jQ, d6, jR, jS, jT, jU, jV, d7, jW int32
	var jX, aq, d8, jY, jZ, j0, j1, j2, j3, j4, d9, j5, j6, b7, j7, ea int32
	var j8, j9, eb, ka, kb, kc, kd, ke, kf, kg, ec, kh, ki, kj, ed, kk int32
	var b8, kl, ar, km, a7, kn, b9, ko, kp, kq, kr, ks, a8, kt, ku, kv int32
	var kw, a9, ca, ee, ef, kx, ky, kz, kA, kB, kC, kD, eg, kE, kF, kG int32
	var cb, cc, kH, eh, kI, kJ, ei, kK, kL, kM, kN, kO, kP, kQ, ba, kR int32
	var kS, kT, ej, kU, ek, as, cd, bb, bc, kV, bd, kW, el, kX, kY, em int32
	var kZ, k0, en, k1, eo, be, k2, e, f, g, h, i, j, k, l, k3 int32
	var k4, k5, k6, k7, k8, o, k9, la, lb int32
	var ep int64
	_ = gA
	u = 0
	eq = m.G1
	if eq == 2 {
		goto r
	}
	c = l0
	R = l1
	S = l2
	ce = u
	cf = u
	E = 1
	cg = u
	ch = u
	ci = u
	cj = u
s:
	eF = m.G1
	if eF == 2 {
		goto t
	}
	d = u
u:
	eM = m.G1
	if eM == 0 {
		goto v
	}
	T = ce
	U = cf
	bf = cg
	bg = ch
	p = ci
w:
	eO = m.G1
	if eO == 0 {
		goto x
	}
	v = bf
	w = bg
	x = cj
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	at = T
	au = U
A:
	eQ = m.G1
	cq = 0
	if base.B2i32(eQ == cq)|base.B2i32(d == cq) != 0 {
		goto B
	}
	bq = at
C:
	fx = m.G1
	if fx == 0 {
		F = bq
		cF = au
		goto D
	}
	aE = bq
	br = au
E:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	cE = aE
G:
	F = cE
	cF = br
D:
	f6 = m.G1
	if f6 == 0 {
		goto H
	}
	aI = cF
I:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	bw = aI
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	aJ = E
	bx = v
M:
	gc = m.G1
	if gc == 0 {
		goto N
	}
	t = w
O:
	cH = F
	cI = bw
	cJ = aJ
	q = bx
	by = x
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = m.G1
	if gd == 0 {
		goto Q
	}
	aK = cH
	bz = cI
	bA = cJ
R:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	gU = m.G1
	if gU == 0 {
		goto U
	}
	aO = aK
	r = bz
	z = bA
	Z = by
V:
	gW = m.G1
	c0 = 0
	if Z&base.B2i32(gW == c0) == c0 {
		goto W
	}
	bM = aO
X:
	hK = m.G1
	if hK == 0 {
		goto Y
	}
	ag = bM
	K = Z
Z:
	hL = m.G1
	di = 0
	if K&base.B2i32(hL == di) == di {
		goto aa
	}
	bP = ag
ab:
	ij = m.G1
	if ij != 0 {
		goto ac
	}
	aU = z - r
ad:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	dx = bP
af:
	A = dx
	aY = aU
	ai = K
g:
	iS = m.G1
	if iS == 0 {
		goto ag
	}
ah:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	dz = aY
aj:
	iW = m.G1
	if iW == 0 {
		goto ak
	}
	dB = A
	dC = r
	dD = dz
	bU = q
	dE = t
	dF = ai
al:
	iX = m.G1
	if iX == 0 {
		goto am
	}
	dG = c
	dH = dB
	B = dD
an:
	dI = dG
	bX = dH
	dJ = dC
	C = bU
	dK = dE
	aZ = dF
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = m.G1
	if iZ == 0 {
		goto ap
	}
	a0 = dI
	s = bX
	D = dJ
	aj = dK
aq:
	i0 = m.G1
	if aj != 0 {
		goto ar
	}
	dN = 1
as:
	if dN != 0 {
		goto at
	}
	a6 = a0
au:
	jO = m.G1
	if jO == 0 {
		goto av
	}
	P = aj
	Q = aZ
aw:
	jP = m.G1
	d5 = 0
	if Q&base.B2i32(jP == d5) == d5 {
		goto ax
	}
	ar = a6
ay:
	km = m.G1
	if km != 0 {
		goto az
	}
	a7 = D - ar
aA:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	ek = ar
aC:
	as = ek
	cd = a7
	bb = P
	bc = Q
h:
	kV = m.G1
	if kV == 0 {
		goto aD
	}
	bd = cd
aE:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	em = bd
aG:
	kZ = m.G1
	if kZ == 0 {
		goto aH
	}
	eo = C
aI:
	be = eo
c:
	k2 = m.G1
	if k2 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 40
	eu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	ew = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(n)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(n)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ev
	R = eE
	S = ew
	ce = ey
	cf = ez
	E = ex
	cg = eA
	ch = eB
	ci = eC
	cj = eD
	goto s
a:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = l
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = k
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 40
	m.StepsLeft = b
	return 0
t:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	d = eL
	goto u
v:
	eN = m.G0
	ck = eN - 48
	m.G0 = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	T = cl
	U = cm
	bf = cn
	bg = base.B2i32(cl != cn)
	p = ck
	goto w
x:
	if bg != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(U)+16))
		v = bf - T
		w = co
		x = base.B2i32(co == 0)
		goto y
	}
	be = 0
	goto c
z:
	if x != 0 {
		aE = T
		br = U
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	at = T - cp
	au = cp
	goto A
B:
	bh = 0
	eR = m.G1
	if eR == 2 {
		goto aK
	}
	y = w
	av = at
	bi = v
	cr = bh
	bj = bh
aL:
	e1 = m.G1
	if e1 == 2 {
		goto aM
	}
	aw = bh
aN:
	e8 = m.G1
	if e8 == 0 {
		goto aO
	}
	ay = bi
	az = cr
aP:
	fa = m.G1
	cs = 0
	if base.B2i32(fa == cs)|base.B2i32(aw == cs) != 0 {
		goto aQ
	}
	aA = av
aR:
	fd = m.G1
	if fd == 0 {
		goto aS
	}
	aB = aA
	bl = ay
	aC = bj
aT:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aw == 1) != 0 {
		goto aU
	}
	aD = bl
aV:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aw == 2) != 0 {
		goto aW
	}
aX:
	cv = aD
aY:
	fm = m.G1
	if fm == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fw = m.G1
	if fw == 1 {
		e = c
		f = at
		g = au
		h = E
		i = v
		j = w
		k = x
		l = 0
		goto a
	}
	bq = cw
	goto C
aK:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 20
	eV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(V)))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	y = eW
	av = e0
	bi = eX
	cr = eY
	bj = eZ
	goto aL
d:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bp
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bo
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	cw = 0
	goto i
aM:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aw = e7
	goto aN
aO:
	e9 = m.G0
	ax = e9 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bi
	ay = ax + 12
	az = ax
	goto aP
aQ:
	m.StepsLeft = b - 1
	fb = Fn7617(m, y, av, ay)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		bm = av
		bn = ay
		bo = bj
		bp = 0
		goto d
	}
	aA = fb
	goto aR
aS:
	if aA == 0 {
		goto a0
	}
	ct = y + 16
	fe = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ff&32 != 0 {
		goto a1
	}
	bk = ct
a2:
	aB = aA - bk
	bl = bk
	aC = fe
	goto aT
a0:
	cv = 2
	goto aY
a1:
	fg = *(*int32)(unsafe.Add(a, uint32(ct)))
	bk = fg
	goto a2
aU:
	m.StepsLeft = b - 1
	fi = Fn7616(m, y, aB, aC)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fj = m.G1
	if fj == cu {
		bm = aB
		bn = bl
		bo = aC
		bp = cu
		goto d
	}
	aD = fi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn7602(m, aD, y)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bm = aB
		bn = aD
		bo = aC
		bp = 2
		goto d
	}
	goto aX
aZ:
	m.G0 = az + 16
	cw = cv
	goto i
F:
	bs = 0
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	aG = aE
	bt = v
	cx = bs
	cy = bs
a4:
	fI = m.G1
	if fI == 2 {
		goto a5
	}
	cz = bs
a6:
	fP = m.G1
	if fP == 0 {
		goto a7
	}
	bu = cx
	bv = cy
a8:
	fS = m.G1
	cA = 0
	if base.B2i32(fS == cA)|base.B2i32(cz == cA) != 0 {
		goto a9
	}
	cB = aG
ba:
	fV = m.G1
	if fV == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cD = 1
	f5 = m.G1
	if f5 == cD {
		e = c
		f = aE
		g = br
		h = E
		i = v
		j = w
		k = x
		l = cD
		goto a
	}
	cE = cC
	goto G
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	fF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = fE
	bt = fF
	cx = fH
	cy = fG
	goto a4
bc:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bu
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 16
	cC = 0
	goto j
a5:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cz = fO
	goto a6
a7:
	fQ = *(*int32)(unsafe.Add(a, _consts[26]))
	fR = *(*int32)(unsafe.Add(a, _consts[20]))
	bu = fR
	bv = fQ
	goto a8
a9:
	m.StepsLeft = b - 1
	fT = Fn7521(m, bu, aG, bt, bv)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bc
	}
	cB = fT
	goto ba
bb:
	cC = cB
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = F
	aI = p + 32
	goto I
J:
	cG = 1
	m.StepsLeft = b - 1
	f8 = Fn8619(m, R, S, cG, aI)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cG {
		e = c
		f = F
		g = aI
		h = E
		i = v
		j = w
		k = x
		l = 2
		goto a
	}
	bw = f8
	goto K
L:
	gb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aJ = base.B2i32(E == 0)
	bx = gb
	goto M
N:
	if aJ != 0 {
		dB = F
		dC = bw
		dD = aJ
		bU = bx
		dE = w
		dF = x
		goto al
	}
	t = c + 8
	goto O
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cL = cK + 8
	ge = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cM = base.B2i32(cL != ge)
	if cM == 0 {
		goto bd
	}
be:
	aK = cK
	bz = cL
	bA = cM
	goto R
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto be
S:
	bB = 0
	gg = m.G1
	if gg == 2 {
		goto bf
	}
	G = aK
	cO = bB
bg:
	gn = m.G1
	if gn == 2 {
		goto bh
	}
	cP = bB
bi:
	gv = m.G1
	if gv == 0 {
		goto bj
	}
	bC = bB
	X = cO
bk:
	gw = m.G1
	if gw == 0 {
		goto bl
	}
	cR = bC
bm:
	gy = m.G1
	if gy == 0 {
		goto bn
	}
bo:
	gF = m.G1
	cW = 0
	if base.B2i32(gF == cW)|base.B2i32(cP == cW) != 0 {
		goto bp
	}
bq:
	gH = m.G1
	if gH == 0 {
		goto br
	}
bs:
	gI = m.G1
	if gI == 0 {
		goto bt
	}
b:
	gJ = m.G1
	if gJ == 0 {
		goto bu
	}
k:
	gT = m.G1
	if gT == 1 {
		e = c
		f = aK
		g = bz
		h = bA
		i = q
		j = t
		k = by
		l = 3
		goto a
	}
	goto T
bf:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 8
	gk = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(cN)))
	gm = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	G = gl
	cO = gm
	goto bg
bv:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cX
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = G
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = X
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	goto k
bh:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cP = gu
	goto bi
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bC = base.B2i32(cQ == 0)
	X = cQ
	goto bk
bl:
	if bC != 0 {
		goto b
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	cR = base.B2i32(gx != 1)
	goto bm
bn:
	if cR != 0 {
		goto bs
	}
	gz = *(*int32)(unsafe.Add(a, _consts[27]))
	cS = X - gz
	if uint32(cS) <= 131071 {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, _consts[28]))
	gC = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = gC
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == cT {
		goto bo
	}
	Y = aL - 8
	gD = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	cU = X - gD
	if 131071 < uint32(cU) {
		aL = Y
		goto bx
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	cV = int32(int64(gE) | int64(int32(1)<<(uint(int32(uint32(cU)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV
	if Y == cT {
		goto b
	}
	if cV != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1516(m, 18697680, Y)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	gA = 18697680
	gB = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = int32(int64(gB) | int64(int32(1)<<(uint(int32(uint32(cS)>>12))%32)))
	goto b
bp:
	cX = 0
	m.StepsLeft = b - 1
	Fn4007(m, 16938257, cX)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bv
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.StepsLeft = b - 1
	Fn4535(m, X)
	a = m.M
	b = m.StepsLeft
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	goto k
U:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aM != t {
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
		gV = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(aM)+12)) = gV
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
		bD = *(*int32)(unsafe.Add(a, uint32(aN)))
		*(*int32)(unsafe.Add(a, uint32(c))) = bD
		cZ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
		aO = aN
		r = bD
		z = cZ
		Z = base.B2i32(bD != cZ)
		goto V
	}
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ep
	be = q
	goto c
W:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bL = aO
bz:
	hJ = m.G1
	if hJ == 0 {
		A = bL
		aY = z
		ai = Z
		goto g
	}
	bM = bL
	goto X
by:
	H = 0
	gY = m.G1
	if gY == 2 {
		goto bA
	}
	aP = H
	c1 = H
	c2 = H
	c3 = H
	c4 = H
bB:
	g8 = m.G1
	if g8 == 2 {
		goto bC
	}
	aQ = H
bD:
	hf = m.G1
	if hf == 0 {
		goto bE
	}
	ab = c1
	ac = c2
	ad = c3
	aR = c4
bF:
	hj = m.G1
	if hj == 0 {
		goto bG
	}
	aS = aP
bH:
	hk = m.G1
	c9 = 0
	if base.B2i32(hk == c9)|base.B2i32(aQ == c9) != 0 {
		goto bI
	}
	ae = ab
bJ:
	hn = m.G1
	if hn == 0 {
		goto bK
	}
	I = aS
	db = ae
bL:
	ho = m.G1
	if ho == 0 {
		goto bM
	}
	aT = db
bN:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(aQ == 1) != 0 {
		goto bO
	}
	J = aT
bP:
	hs = m.G1
	if hs == 0 {
		goto bQ
	}
	bF = ac
bR:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aQ == 2) != 0 {
		goto bS
	}
	bG = I
bT:
	hw = m.G1
	if hw == 0 {
		goto bU
	}
bV:
	df = J
bW:
	hy = m.G1
	if hy == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hI = m.G1
	if hI == 1 {
		e = c
		f = aO
		g = r
		h = z
		i = q
		j = t
		k = Z
		l = 4
		goto a
	}
	bL = dg
	goto bz
bA:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 20
	g2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aP = g3
	c1 = g7
	c2 = g4
	c3 = g5
	c4 = g6
	goto bB
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bK
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bH
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aR
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 20
	dg = 0
	goto l
bC:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	aQ = he
	goto bD
bE:
	hg = m.G0
	c5 = hg - 16
	m.G0 = c5
	c6 = aP + 17
	c7 = 24
	if uint32(c7) < uint32(c6) {
		goto bY
	}
	bE = c7
bZ:
	m.StepsLeft = b - 1
	hh = Fn4573(m, bE)
	a = m.M
	b = m.StepsLeft
	hi = *(*int32)(unsafe.Add(a, _consts[20]))
	ab = base.B2i32(hh == 0)
	ac = bE
	ad = c5
	aR = hi
	goto bF
bY:
	bE = c6
	goto bZ
bG:
	if ab != 0 {
		I = aP
		db = ab
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c8
	aS = c8
	goto bH
bI:
	m.StepsLeft = b - 1
	hl = Fn4456(m, aS, aR, 5, ac)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bH = aS
		bI = ab
		bJ = ac
		bK = 0
		goto e
	}
	ae = hl
	goto bJ
bK:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+16))) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = da
	df = ae
	goto bW
bM:
	dc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = dc
	aT = dc
	goto bN
bO:
	m.StepsLeft = b - 1
	hq = Fn4456(m, aT, aR, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dd = 1
	hr = m.G1
	if hr == dd {
		bH = I
		bI = aT
		bJ = ac
		bK = dd
		goto e
	}
	J = hq
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	bF = J + 16
	goto bR
bS:
	de = 1
	m.StepsLeft = b - 1
	hu = Fn4611(m, I, de)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == de {
		bH = I
		bI = J
		bJ = bF
		bK = 2
		goto e
	}
	bG = hu
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(hx)
	goto bV
bX:
	m.G0 = ad + 16
	dg = df
	goto l
Y:
	dh = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	ag = dh
	K = base.B2i32(dh == 0)
	goto Z
aa:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 5) != 0 {
		goto b0
	}
	bO = ag
b1:
	ii = m.G1
	if ii == 0 {
		A = bO
		aY = z
		ai = K
		goto g
	}
	bP = bO
	goto ab
b0:
	dj = 0
	hN = m.G1
	if hN == 2 {
		goto b2
	}
	ah = ag
	dl = dj
b3:
	hU = m.G1
	if hU == 2 {
		goto b4
	}
	dm = dj
b5:
	h1 = m.G1
	if h1 == 0 {
		goto b6
	}
	bN = dl
b7:
	h3 = m.G1
	dn = 0
	if base.B2i32(h3 == dn)|base.B2i32(dm == dn) != 0 {
		goto b8
	}
	do = ah
b9:
	h6 = m.G1
	if h6 == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ih = m.G1
	if ih == 1 {
		e = c
		f = ag
		g = r
		h = z
		i = q
		j = t
		k = K
		l = 5
		goto a
	}
	bO = dq
	goto b1
b2:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(dk)))
	hT = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	ah = hS
	dl = hT
	goto b3
cb:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = ah
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = bN
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 8
	dq = 0
	goto m
b4:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dm = h0
	goto b5
b6:
	m.StepsLeft = b - 1
	h2 = Fn6051(m, ah)
	a = m.M
	b = m.StepsLeft
	bN = h2
	goto b7
b8:
	m.StepsLeft = b - 1
	h4 = Fn7551(m, bN, ah)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cb
	}
	do = h4
	goto b9
ca:
	dq = do
	goto m
ac:
	aU = z
	goto ad
ae:
	bQ = 0
	il = m.G1
	if il == 2 {
		goto cc
	}
	aW = r
	bR = aU
	dr = bQ
	ds = bQ
cd:
	iu = m.G1
	if iu == 2 {
		goto ce
	}
	dt = bQ
cf:
	iB = m.G1
	if iB == 0 {
		goto cg
	}
	bS = dr
	bT = ds
ch:
	iE = m.G1
	du = 0
	if base.B2i32(iE == du)|base.B2i32(dt == du) != 0 {
		goto ci
	}
	dv = aW
cj:
	iH = m.G1
	if iH == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iR = m.G1
	if iR == 1 {
		e = c
		f = bP
		g = r
		h = aU
		i = q
		j = t
		k = K
		l = 6
		goto a
	}
	dx = dw
	goto af
cc:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(aV)))
	ir = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	is = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	it = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = iq
	bR = ir
	dr = it
	ds = is
	goto cd
cl:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bS
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	dw = 0
	goto n
ce:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dt = iA
	goto cf
cg:
	iC = *(*int32)(unsafe.Add(a, _consts[26]))
	iD = *(*int32)(unsafe.Add(a, _consts[20]))
	bS = iD
	bT = iC
	goto ch
ci:
	m.StepsLeft = b - 1
	iF = Fn7521(m, bS, aW, bR, bT)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto cl
	}
	dv = iF
	goto cj
ck:
	dw = dv
	goto n
ag:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto ah
ai:
	dy = 1
	m.StepsLeft = b - 1
	iU = Fn8619(m, R, S, dy, p)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == dy {
		e = c
		f = A
		g = r
		h = aY
		i = q
		j = t
		k = ai
		l = 7
		goto a
	}
	dz = iU
	goto aj
ak:
	dA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cH = A
	cI = r
	cJ = dA
	q = q + dA
	by = ai
	goto P
am:
	bV = c + 8
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iY = base.B2i32(bV == bW)
	if bV == bW {
		be = bU
		goto c
	}
	dG = iY
	dH = bW
	B = bV
	goto an
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bY)))
	a0 = dM
	s = bY
	D = dL
	aj = base.B2i32(dL != dM)
	goto aq
ar:
	dN = i0
	goto as
at:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 8) != 0 {
		goto cm
	}
	b6 = a0
cn:
	jN = m.G1
	if jN == 0 {
		as = b6
		cd = D
		bb = aj
		bc = aZ
		goto h
	}
	a6 = b6
	goto au
cm:
	L = 0
	i2 = m.G1
	if i2 == 2 {
		goto co
	}
	a1 = L
	dO = L
	dP = L
	dQ = L
	dR = L
cp:
	jc = m.G1
	if jc == 2 {
		goto cq
	}
	a2 = L
cr:
	jj = m.G1
	if jj == 0 {
		goto cs
	}
	al = dO
	am = dP
	an = dQ
	a3 = dR
ct:
	jn = m.G1
	if jn == 0 {
		goto cu
	}
	a4 = a1
cv:
	jo = m.G1
	dW = 0
	if base.B2i32(jo == dW)|base.B2i32(a2 == dW) != 0 {
		goto cw
	}
	ao = al
cx:
	jr = m.G1
	if jr == 0 {
		goto cy
	}
	N = a4
	dY = ao
cz:
	js = m.G1
	if js == 0 {
		goto cA
	}
	a5 = dY
cB:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(a2 == 1) != 0 {
		goto cC
	}
	O = a5
cD:
	jw = m.G1
	if jw == 0 {
		goto cE
	}
	b0 = am
cF:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(a2 == 2) != 0 {
		goto cG
	}
	b1 = N
cH:
	jA = m.G1
	if jA == 0 {
		goto cI
	}
cJ:
	d2 = O
cK:
	jC = m.G1
	if jC == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jM = m.G1
	if jM == 1 {
		e = a0
		f = s
		g = D
		h = B
		i = C
		j = aj
		k = aZ
		l = 8
		goto a
	}
	b6 = d3
	goto cn
co:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 20
	i6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a1 = i7
	dO = jb
	dP = i8
	dQ = i9
	dR = ja
	goto cp
f:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = b5
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a3
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 20
	d3 = 0
	goto o
cq:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	a2 = ji
	goto cr
cs:
	jk = m.G0
	dS = jk - 16
	m.G0 = dS
	dT = a1 + 17
	dU = 24
	if uint32(dU) < uint32(dT) {
		goto cM
	}
	bZ = dU
cN:
	m.StepsLeft = b - 1
	jl = Fn4573(m, bZ)
	a = m.M
	b = m.StepsLeft
	jm = *(*int32)(unsafe.Add(a, _consts[20]))
	al = base.B2i32(jl == 0)
	am = bZ
	an = dS
	a3 = jm
	goto ct
cM:
	bZ = dT
	goto cN
cu:
	if al != 0 {
		N = a1
		dY = al
		goto cz
	}
	dV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = dV
	a4 = dV
	goto cv
cw:
	m.StepsLeft = b - 1
	jp = Fn4456(m, a4, a3, 5, am)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		b2 = a4
		b3 = al
		b4 = am
		b5 = 0
		goto f
	}
	ao = jp
	goto cx
cy:
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+16))) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = dX
	d2 = ao
	goto cK
cA:
	dZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = dZ
	a5 = dZ
	goto cB
cC:
	m.StepsLeft = b - 1
	ju = Fn4456(m, a5, a3, 8197, 24)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	jv = m.G1
	if jv == d0 {
		b2 = N
		b3 = a5
		b4 = am
		b5 = d0
		goto f
	}
	O = ju
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(O+20))) = N
	*(*int64)(unsafe.Add(a, uint32(O+12))) = 0
	b0 = O + 16
	goto cF
cG:
	d1 = 1
	m.StepsLeft = b - 1
	jy = Fn4611(m, N, d1)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == d1 {
		b2 = N
		b3 = O
		b4 = b0
		b5 = 2
		goto f
	}
	b1 = jy
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(jB)
	goto cJ
cL:
	m.G0 = an + 16
	d3 = d2
	goto o
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = d4
	Q = base.B2i32(d4 == 0)
	goto aw
ax:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 9) != 0 {
		goto cO
	}
	b8 = a6
cP:
	kl = m.G1
	if kl == 0 {
		as = b8
		cd = D
		bb = P
		bc = Q
		goto h
	}
	ar = b8
	goto ay
cO:
	d6 = 0
	jR = m.G1
	if jR == 2 {
		goto cQ
	}
	aq = P
	d8 = d6
cR:
	jY = m.G1
	if jY == 2 {
		goto cS
	}
	d9 = d6
cT:
	j5 = m.G1
	if j5 == 0 {
		goto cU
	}
	b7 = d8
cV:
	j7 = m.G1
	ea = 0
	if base.B2i32(j7 == ea)|base.B2i32(d9 == ea) != 0 {
		goto cW
	}
	eb = aq
cX:
	ka = m.G1
	if ka == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kk = m.G1
	if kk == 1 {
		e = a6
		f = s
		g = D
		h = B
		i = C
		j = P
		k = Q
		l = 9
		goto a
	}
	b8 = ed
	goto cP
cQ:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(d7)))
	jX = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	aq = jW
	d8 = jX
	goto cR
cZ:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aq
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = b7
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 8
	ed = 0
	goto p
cS:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	d9 = j4
	goto cT
cU:
	m.StepsLeft = b - 1
	j6 = Fn6051(m, aq)
	a = m.M
	b = m.StepsLeft
	b7 = j6
	goto cV
cW:
	m.StepsLeft = b - 1
	j8 = Fn7551(m, b7, aq)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto cZ
	}
	eb = j8
	goto cX
cY:
	ed = eb
	goto p
az:
	a7 = D
	goto aA
aB:
	b9 = 0
	ko = m.G1
	if ko == 2 {
		goto c0
	}
	a9 = ar
	ca = a7
	ee = b9
	ef = b9
c1:
	kx = m.G1
	if kx == 2 {
		goto c2
	}
	eg = b9
c3:
	kE = m.G1
	if kE == 0 {
		goto c4
	}
	cb = ee
	cc = ef
c5:
	kH = m.G1
	eh = 0
	if base.B2i32(kH == eh)|base.B2i32(eg == eh) != 0 {
		goto c6
	}
	ei = a9
c7:
	kK = m.G1
	if kK == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kU = m.G1
	if kU == 1 {
		e = ar
		f = s
		g = a7
		h = B
		i = C
		j = P
		k = Q
		l = 10
		goto a
	}
	ek = ej
	goto aC
c0:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 16
	ks = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(a8)))
	ku = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = kt
	ca = ku
	ee = kw
	ef = kv
	goto c1
c9:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cb
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 16
	ej = 0
	goto q
c2:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	eg = kD
	goto c3
c4:
	kF = *(*int32)(unsafe.Add(a, _consts[26]))
	kG = *(*int32)(unsafe.Add(a, _consts[20]))
	cb = kG
	cc = kF
	goto c5
c6:
	m.StepsLeft = b - 1
	kI = Fn7521(m, cb, a9, ca, cc)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto c9
	}
	ei = kI
	goto c7
c8:
	ej = ei
	goto q
aD:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = as
	bd = p + 16
	goto aE
aF:
	el = 1
	m.StepsLeft = b - 1
	kX = Fn8619(m, R, S, el, bd)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == el {
		e = as
		f = s
		g = bd
		h = B
		i = C
		j = bb
		k = bc
		l = 11
		goto a
	}
	em = kX
	goto aG
aH:
	k0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	en = C + k0
	k1 = base.B2i32(s != B)
	if s != B {
		dI = k1
		bX = s
		dJ = em
		C = en
		dK = bb
		aZ = bc
		goto ao
	}
	eo = en
	goto aI
aJ:
	m.G0 = p + 48
	m.StepsLeft = b
	return be
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, b2, b3, b4, z, A int32
	var c, aY, f, aZ, g, b5, b6, b7, b8, b9, ca, cb, e, cc, cd, a0 int32
	var W, d, ce, v, an, cf, ao, cg, a1, a2, a3, ch, x, q, ci, a4 int32
	var a5, cj, ck, a6, a7, cl, a8, a9, ap, B, s, X, w, cm, Y, aq int32
	var ar, cn, ba, co, cp, bb, cq, bc, Z, cr, as, bd, t, at, cs, be int32
	var ct, cu, cv, cw, cx, au, cy, cz, cA, aa, av, bf, cB, cC, cD, cE int32
	var cF, cG, cH, aw, cI, cJ, ab, cK, bg, cL, cM, ac, cN, cO, ax, cP int32
	var cQ, bh, cR, cS, bi, bj, bk, cT, cU, cV, cW, cX, cY, ay, cZ, c0 int32
	var c1, bl, bm, c2, F, c3, c4, c5, c6, c7, ad, c8, c9, da, ae, db int32
	var az, aA, aB, aC, aD, dc, dd, af, de, df, dg, K, L, G, N, O int32
	var dh, di, dj, P, Q, R, S, T, dk, dl, dm, bn, aE, aF, aG, aH int32
	var dn, do, ag, dp, dq, dr, U, H, r, I, u, ds, ah, dt, bo, bp int32
	var bq, aI, aJ, du, dv, dw, br, dx, bs, bt, aK, V, C, dy, ai, aL int32
	var aM, dz, dA, dB, bu, dC, bv, aN, aO, bw, D, aP, dD, bx, dE, dF int32
	var dG, dH, dI, aQ, dJ, dK, dL, aj, aR, by, dM, dN, dO, dP, dQ, dR int32
	var dS, aS, dT, dU, ak, dV, bz, dW, dX, al, dY, dZ, aT, d0, d1, bA int32
	var d2, d3, bB, bC, bD, d4, d5, d6, d7, d8, d9, aU, ea, eb, ec, bE int32
	var ed, am, ee, ef, eg, bF, bG, aV, bH, bI, bJ, aW, bK, eh, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, ei, ej, aX, ek, el, em, h, i, j, k int32
	var l, n, o, p, en, eo, ep, eq, er, es, E, et, eu, ev int32
	_, _ = cQ, d1
	J = 0
	bT = m.G1
	if bT == 2 {
		goto k
	}
	z = l0
	A = l1
	c = l2
	aY = J
	f = J
	aZ = J
	g = J
l:
	b5 = m.G1
	if b5 == 2 {
		goto m
	}
	e = J
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	W = aY
	d = aZ
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	ap = z
	B = A
	s = W
	X = f
	w = g
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	ar = ap
t:
	cn = m.G1
	ba = 0
	if base.B2i32(cn == ba)|base.B2i32(e == ba) != 0 {
		goto u
	}
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
	bb = ar
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	t = bb
	at = X
z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	F = at
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	ad = B
H:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	ae = ad
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	az = t
	aA = ae
	aB = s
	aC = F
	aD = w
L:
	dc = m.G1
	if dc == 0 {
		goto M
	}
	af = az
N:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	dg = m.G1
	if dg == 0 {
		goto Q
	}
	K = af
	L = aA
	G = aB
	N = aC
	O = aD
c:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	P = K
	Q = L
	R = G
	S = N
	T = O
d:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	dm = m.G1
	if dm == 0 {
		goto W
	}
	bn = P
	aE = Q
	aF = R
	aG = S
	aH = T
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	ag = bn
Z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	U = ag
	H = aE
	r = aF
	I = aG
	u = aH
b:
	ds = m.G1
	if ds != 0 {
		goto ad
	}
	ah = base.B2i32(c == 0)
ae:
	dt = m.G1
	if dt == 0 {
		goto af
	}
	aJ = ah
ag:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dw = m.G1
	if dw == 0 {
		goto aj
	}
	br = aJ
ak:
	dx = m.G1
	if dx == 0 {
		goto al
	}
	aK = br
	V = H
	C = I
am:
	dy = m.G1
	if dy == 0 {
		goto an
	}
	aM = aK
ao:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	dB = m.G1
	if dB == 0 {
		goto ar
	}
	bu = aM
as:
	dC = m.G1
	if dC == 0 {
		goto at
	}
	D = bu
	aP = V
au:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
	am = aP
aw:
	ee = m.G1
	if ee == 0 {
		goto ax
	}
ay:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 11) != 0 {
		goto az
	}
aA:
	bF = D
	bG = am
	aV = c
	bH = r
	bI = e
	bJ = C
	aW = d
	bK = u
aB:
	eh = m.G1
	if eh == 0 {
		goto aC
	}
	bL = bF
	bM = bG
	bN = aV
	bO = bH
	bP = bI
	bQ = bJ
	bR = aW
	bS = bK
aD:
	ei = m.G1
	if ei == 0 {
		goto aE
	}
	aX = bL
aF:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(bP == 12) != 0 {
		goto aG
	}
aH:
	em = m.G1
	if em == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 28
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = bY
	A = b4
	c = bZ
	aY = b0
	f = b1
	aZ = b2
	g = b3
	goto l
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = p
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 28
	m.StepsLeft = b
	return 0
m:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	e = cb
	goto n
o:
	cd = m.G0
	a0 = cd - 16
	m.G0 = a0
	W = base.B2i32(3 <= z)
	d = a0
	goto p
q:
	if W != 0 {
		az = z
		aA = A
		aB = W
		aC = f
		aD = g
		goto L
	}
	if z <= 0 {
		goto aJ
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	if z != 2 {
		ao = A
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cf = base.B2i32(an == 2)
	if an == 2 {
		ao = cf
		goto e
	}
	x = v
	q = an
aK:
	ci = base.B2i32(q == 0)
	if q == 0 {
		K = ci
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	a4 = q & 3
	if a4 != 0 {
		K = a4
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = base.B2i32(a5&31 != 8)
	if a5&31 != 8 {
		K = cj
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	ck = base.B2i32(c == 0)
	if c == 0 {
		P = ck
		Q = x
		R = q
		S = f
		T = g
		goto d
	}
	a6 = c & 3
	if a6 != 0 {
		P = a6
		Q = x
		R = q
		S = f
		T = g
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = base.B2i32(a7&31 != 12)
	if a7&31 != 12 {
		P = cl
		Q = x
		R = q
		S = f
		T = g
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = a8 & -2
	ap = a9
	B = x
	s = q
	X = a8
	w = a9
	goto r
aJ:
	U = z
	H = A
	r = 2
	I = f
	u = g
	goto b
e:
	cg = base.B2i32(v == 0)
	if v == 0 {
		U = cg
		H = ao
		r = v
		I = f
		u = g
		goto b
	}
	a1 = v & 3
	if a1 != 0 {
		U = a1
		H = ao
		r = v
		I = f
		u = g
		goto b
	}
	a2 = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	ch = base.B2i32(a3&31 != 8)
	if a3&31 != 8 {
		U = ch
		H = a2
		r = v
		I = f
		u = g
		goto b
	}
	x = a2
	q = v
	goto aK
s:
	Y = ap
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 17923636 {
		bb = Y
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if aq != 0 {
		Y = aq
		goto aL
	}
	ar = aq
	goto t
u:
	m.StepsLeft = b - 1
	Fn4013(m, w, 17923636)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		h = ar
		i = B
		j = c
		k = s
		l = X
		n = d
		o = w
		p = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bc = c + 20
	if X&1 == 0 {
		goto aM
	}
	as = bc
aN:
	bd = as + 96
	*(*int64)(unsafe.Add(a, uint32(bd))) = 8589934594
	t = as
	at = bd
	goto z
aM:
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	cr = base.B2i32(Z == 0)
	if Z == 0 {
		bn = Z
		aE = B
		aF = s
		aG = cr
		aH = w
		goto X
	}
	as = Z
	goto aN
A:
	be = 0
	ct = m.G1
	if ct == 2 {
		goto aO
	}
	aa = t
	av = c
	bf = be
aP:
	cB = m.G1
	if cB == 2 {
		goto aQ
	}
	aw = be
aR:
	cI = m.G1
	if cI == 0 {
		goto aS
	}
	ab = bf
aT:
	cK = m.G1
	bg = 0
	if base.B2i32(cK == bg)|base.B2i32(aw == bg) != 0 {
		goto aU
	}
	ac = aa
aV:
	cN = m.G1
	if cN == 0 {
		goto aW
	}
	ax = ab
aX:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(aw == 1) != 0 {
		goto aY
	}
aZ:
	cS = m.G1
	if cS == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bm = 1
	c2 = m.G1
	if c2 == bm {
		h = t
		i = B
		j = c
		k = s
		l = at
		n = d
		o = w
		p = bm
		goto a
	}
	F = bl
	goto B
aO:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	cz = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aa = cy
	av = cA
	bf = cz
	goto aP
g:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bk
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bj
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	bl = 0
	goto f
aQ:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aw = cH
	goto aR
aS:
	cJ = *(*int32)(unsafe.Add(a, _consts[31]))
	ab = cJ
	goto aT
aU:
	m.StepsLeft = b - 1
	cL = Fn4464(m, ab, aa, 17923508)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		bi = aa
		bj = ab
		bk = 0
		goto g
	}
	ac = cL
	goto aV
aW:
	cO = *(*int32)(unsafe.Add(a, _consts[32]))
	ax = cO
	goto aX
aY:
	m.StepsLeft = b - 1
	cQ = Fn8494(m, ac, ax, av)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cR = m.G1
	if cR == bh {
		bi = ac
		bj = ax
		bk = bh
		goto g
	}
	goto aZ
a0:
	bl = ac
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	goto D
E:
	m.StepsLeft = b - 1
	Fn1427(m, t, B, s)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		h = t
		i = B
		j = c
		k = s
		l = F
		n = d
		o = w
		p = 2
		goto a
	}
	goto F
G:
	c7 = *(*int32)(unsafe.Add(a, _consts[33]))
	ad = c7
	goto H
I:
	m.StepsLeft = b - 1
	c9 = Fn4754(m, s, ad)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		h = t
		i = ad
		j = c
		k = s
		l = F
		n = d
		o = w
		p = 3
		goto a
	}
	ae = c9
	goto J
K:
	*(*uint8)(unsafe.Add(a, uint32(t)+92)) = uint8(base.B2i32(ae&-3 != 0))
	bF = t
	bG = ae
	aV = c
	bH = s
	bI = e
	bJ = F
	aW = d
	bK = w
	goto aB
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	dd = *(*int32)(unsafe.Add(a, _consts[34]))
	af = dd
	goto N
O:
	m.StepsLeft = b - 1
	Fn3987(m, af, 16970748, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		h = af
		i = aA
		j = c
		k = aB
		l = aC
		n = d
		o = aD
		p = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn3990(m, G, 8)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		h = K
		i = L
		j = c
		k = G
		l = N
		n = d
		o = O
		p = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn4014(m, c, 16828654)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = P
		i = Q
		j = c
		k = R
		l = S
		n = d
		o = T
		p = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	do = *(*int32)(unsafe.Add(a, _consts[34]))
	ag = do
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3987(m, ag, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		h = ag
		i = aE
		j = c
		k = aF
		l = aG
		n = d
		o = aH
		p = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ah = U
	goto ae
af:
	if ah != 0 {
		aI = ah
		goto h
	}
	bo = c & 3
	if bo != 0 {
		aI = bo
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = base.B2i32(bp&31 == 12)
	if bp&31 == 12 {
		br = bq
		goto ak
	}
	aI = bq
h:
	aJ = aI
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4014(m, c, 16828654)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = aJ
		i = H
		j = c
		k = r
		l = I
		n = d
		o = u
		p = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = bs & -2
	aK = bt
	V = bs
	C = bt
	goto am
an:
	ai = aK
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 17923636 {
		bu = ai
		goto as
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aL != 0 {
		ai = aL
		goto a1
	}
	aM = aL
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4013(m, C, 17923636)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		h = aM
		i = V
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bv = c + 20
	if V&1 == 0 {
		goto a2
	}
	aO = bv
a3:
	bw = aO + 96
	*(*int64)(unsafe.Add(a, uint32(bw))) = 8589934594
	D = aO
	aP = bw
	goto au
a2:
	aN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aN == 0 {
		bL = aN
		bM = V
		bN = c
		bO = r
		bP = e
		bQ = C
		bR = d
		bS = u
		goto aD
	}
	aO = aN
	goto a3
av:
	bx = 0
	dE = m.G1
	if dE == 2 {
		goto a4
	}
	aj = D
	aR = c
	by = bx
a5:
	dM = m.G1
	if dM == 2 {
		goto a6
	}
	aS = bx
a7:
	dT = m.G1
	if dT == 0 {
		goto a8
	}
	ak = by
a9:
	dV = m.G1
	bz = 0
	if base.B2i32(dV == bz)|base.B2i32(aS == bz) != 0 {
		goto ba
	}
	al = aj
bb:
	dY = m.G1
	if dY == 0 {
		goto bc
	}
	aT = ak
bd:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(aS == 1) != 0 {
		goto be
	}
bf:
	d3 = m.G1
	if d3 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = m.G1
	if ed == 1 {
		h = D
		i = aP
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 10
		goto a
	}
	am = bE
	goto aw
a4:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aj = dJ
	aR = dL
	by = dK
	goto a5
j:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bD
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bC
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	bE = 0
	goto i
a6:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aS = dS
	goto a7
a8:
	dU = *(*int32)(unsafe.Add(a, _consts[31]))
	ak = dU
	goto a9
ba:
	m.StepsLeft = b - 1
	dW = Fn4464(m, ak, aj, 17923508)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bB = aj
		bC = ak
		bD = 0
		goto j
	}
	al = dW
	goto bb
bc:
	dZ = *(*int32)(unsafe.Add(a, _consts[32]))
	aT = dZ
	goto bd
be:
	m.StepsLeft = b - 1
	d1 = Fn8494(m, al, aT, aR)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d2 = m.G1
	if d2 == bA {
		bB = al
		bC = aT
		bD = bA
		goto j
	}
	goto bf
bg:
	bE = al
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = am
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1427(m, D, r, 2)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		h = D
		i = am
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 11
		goto a
	}
	goto aA
aC:
	m.G0 = aW + 16
	m.StepsLeft = b
	return aV
aE:
	ej = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = ej
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3987(m, aX, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		h = aX
		i = bM
		j = bN
		k = bO
		l = bQ
		n = bR
		o = bS
		p = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1507(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bR, bS, bT, bU, bV, D, bW, bX, bY, bZ, b0, c, t, ar, aY int32
	var u, b1, b2, b3, b4, b5, b6, b7, f, b8, aZ, E, Y, b9, a0, as int32
	var ca, a1, a2, Z, cb, a3, at, cc, cd, ce, cf, cg, F, ch, ci, cj int32
	var ck, cl, au, av, aa, a4, a5, cm, cn, co, cp, cq, cr, cs, a6, ct int32
	var cu, aw, a7, cv, cw, cx, ax, ay, cy, a8, cz, cA, a9, cB, cC, cD int32
	var cE, cF, cG, cH, G, cI, cJ, cK, ba, cL, d, cM, v, cN, cO, bb int32
	var bc, az, i, j, cP, ab, aA, aB, cQ, bd, cR, cS, w, cT, be, aC int32
	var H, cU, bf, bg, e, aD, x, I, cV, ac, aE, aF, cW, cX, cY, bh int32
	var cZ, bi, aG, s, c0, c1, c2, J, c3, ad, aH, c4, c5, c6, c7, c8 int32
	var c9, ae, da, db, dc, dd, y, aI, g, af, de, df, dg, dh, di, dj int32
	var dk, K, dl, bj, L, bk, dm, dn, bl, aJ, do, dp, dq, dr, ds, bm int32
	var dt, du, z, bn, dv, dw, dx, dy, dz, dA, dB, aK, dC, bo, ag, bp int32
	var dD, ah, dE, bq, dF, dG, aL, dH, N, br, dI, dJ, aM, dK, dL, bs int32
	var dM, bt, dN, bu, bv, bw, dO, dP, dQ, dR, dS, dT, bx, dU, dV, dW int32
	var aN, dX, h, dY, dZ, by, d0, O, d1, bz, ai, d2, aO, d3, d4, d5 int32
	var d6, d7, bA, d8, d9, A, bB, ea, eb, ec, ed, ee, ef, eg, aP, eh int32
	var bC, aj, bD, ei, ak, ej, bE, ek, el, aQ, em, P, bF, en, eo, aR int32
	var ep, eq, bG, er, bH, es, bI, bJ, bK, et, eu, ev, ew, ex, ey, bL int32
	var ez, eA, eB, aS, eC, B, eD, aT, eE, eF, eG, al, am, an, ao, eH int32
	var eI, eJ, eK, eL, eM, ap, eN, eO, eP, eQ, eR, C, Q, R, S, eS int32
	var eT, eU, bM, aU, aV, aW, eV, eW, aq, eX, eY, eZ, T, U, V, W int32
	var e0, e1, e2, bN, bO, bP, bQ, e3, e4, aX, e5, e6, e7, k, l, n int32
	var o, p, q, e8, e9, fa, fb, fc, fd, X, fe, ff, fg int32
	var fh int64
	r = 0
	bR = m.G1
	if bR == 2 {
		goto n
	}
	c = l0
	t = r
	ar = r
	aY = r
	u = r
o:
	b1 = m.G1
	if b1 == 2 {
		goto p
	}
	f = r
q:
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	Z = aY
s:
	cb = m.G1
	a3 = 0
	if base.B2i32(cb == a3)|base.B2i32(f == a3) != 0 {
		goto t
	}
	d = ar
u:
	cM = m.G1
	if cM != 0 {
		goto v
	}
	v = base.B2i32(c == 0)
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	az = t
	i = v
	j = u
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	aB = az
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	w = aB
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	e = c
	aD = w
	x = i
	I = j
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	aF = aD
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	cY = m.G1
	if cY == 0 {
		goto L
	}
	bh = aF
M:
	cZ = m.G1
	if cZ == 0 {
		goto N
	}
	ad = bh
	aH = I
O:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
Q:
	eR = m.G1
	if eR == 0 {
		goto R
	}
	C = e
	Q = ad
	R = x
	S = aH
e:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	eU = m.G1
	if eU == 0 {
		goto U
	}
	bM = C
	aU = Q
	aV = R
	aW = S
V:
	eV = m.G1
	if eV == 0 {
		goto W
	}
	aq = bM
X:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	eZ = m.G1
	if eZ == 0 {
		goto aa
	}
	T = aq
	U = aU
	V = aV
	W = aW
f:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
ac:
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
	bN = T
	bO = U
	bP = V
	bQ = W
ae:
	e3 = m.G1
	if e3 == 0 {
		goto af
	}
	aX = bN
ag:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
ai:
	e7 = m.G1
	if e7 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c = bW
	t = bX
	ar = b0
	aY = bY
	u = bZ
	goto o
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = p
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	m.StepsLeft = b
	return 0
p:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	f = b7
	goto q
r:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	E = c + 4
c:
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y == 0 {
		goto ak
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if b9&8220 != 0 {
		goto al
	}
	a1 = Y
am:
	a2 = a1
an:
	Z = a2
	goto s
j:
	switch c {
	case 0:
		E = 18723844
		goto c
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if c&1 != 0 {
		goto aq
	}
	aZ = 18725340
ar:
	E = aZ
	goto c
ap:
	E = 18723840
	goto c
ao:
	E = 18723836
	goto c
aq:
	aZ = 18723772
	goto ar
ak:
	a2 = 0
	goto an
al:
	a0 = Y
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if ca&8220 != 0 {
		a0 = as
		goto as
	}
	a1 = as
	goto am
t:
	at = 0
	cc = m.G1
	if cc == 2 {
		goto at
	}
	au = Z
	av = 20
	aa = 17923700
	a4 = at
	a5 = at
au:
	cm = m.G1
	if cm == 2 {
		goto av
	}
	a6 = at
aw:
	ct = m.G1
	if ct == 0 {
		goto ax
	}
	ax = a4
	ay = a5
ay:
	cy = m.G1
	a8 = 0
	if base.B2i32(cy == a8)|base.B2i32(a6 == a8) != 0 {
		goto az
	}
	a9 = aa
aA:
	cB = m.G1
	if cB == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cL = m.G1
	if cL == 1 {
		k = c
		l = t
		n = ar
		o = Z
		p = u
		q = 0
		goto a
	}
	d = ba
	goto u
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+16))
	au = ch
	av = ci
	aa = cj
	a4 = cl
	a5 = ck
	goto au
aC:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ax
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	ba = 0
	goto k
av:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a6 = cs
	goto aw
ax:
	cu = m.G0
	aw = cu - 16
	m.G0 = aw
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a7
	cv = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+328)))
	ax = cx
	ay = aw
	goto ay
az:
	m.StepsLeft = b - 1
	cz = Fn4468(m, ax, au, av, aa)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aC
	}
	a9 = cz
	goto aA
aB:
	m.G0 = ay + 16
	ba = a9
	goto k
v:
	v = Z
	goto w
x:
	if v != 0 {
		C = c
		Q = t
		R = v
		S = u
		goto e
	}
	if c&3 != 0 {
		C = c
		Q = t
		R = v
		S = u
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO&31 != 12 {
		C = c
		Q = t
		R = v
		S = u
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = bb & -2
	az = bc
	i = bc
	j = bb
	goto y
z:
	ab = az
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17923700 {
		w = ab
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if aA != 0 {
		ab = aA
		goto aD
	}
	aB = aA
	goto A
B:
	m.StepsLeft = b - 1
	Fn4013(m, i, 17923700)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cR = m.G1
	if cR == bd {
		k = c
		l = aB
		n = d
		o = i
		p = j
		q = bd
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	be = c + 20
	if j&1 == 0 {
		goto aE
	}
	H = be
aF:
	if d == 0 {
		T = H
		U = w
		V = i
		W = j
		goto f
	}
	if d&3 != 0 {
		T = H
		U = w
		V = i
		W = j
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if cU&31 != 12 {
		T = H
		U = w
		V = i
		W = j
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = bf & -2
	e = H
	aD = bg
	x = bg
	I = bf
	goto G
aE:
	aC = *(*int32)(unsafe.Add(a, uint32(be)))
	if aC == 0 {
		bM = aC
		aU = w
		aV = i
		aW = j
		goto V
	}
	H = aC
	goto aF
H:
	ac = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 17923700 {
		bh = ac
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if aE != 0 {
		ac = aE
		goto aG
	}
	aF = aE
	goto I
J:
	m.StepsLeft = b - 1
	Fn4013(m, x, 17923700)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = e
		l = aF
		n = d
		o = x
		p = I
		q = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bi = d + 20
	if I&1 == 0 {
		goto aH
	}
	s = bi
aI:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint8)(unsafe.Add(a, uint32(s)+14)) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c2
	fh = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fh
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J != 0 {
		goto aJ
	}
aK:
	ad = s
	aH = J
	goto O
aH:
	aG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if aG == 0 {
		bN = e
		bO = aG
		bP = x
		bQ = I
		goto ae
	}
	s = aG
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c3 + 1
	goto aK
P:
	c5 = m.G1
	if c5 == 2 {
		goto aL
	}
	y = e
	aI = r
	g = ad
	af = d
aM:
	de = m.G1
	if de == 2 {
		goto aN
	}
	K = r
aO:
	dl = m.G1
	if dl != 0 {
		goto aP
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	L = bj
	bk = base.B2i32(bj != 2)
aQ:
	dm = m.G1
	if bk|dm == 0 {
		goto aR
	}
	dn = m.G1
	bl = 0
	if base.B2i32(dn == bl)|base.B2i32(K == bl) != 0 {
		goto aS
	}
	h = L
aT:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
aV:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(K == 1) != 0 {
		goto aW
	}
aX:
	O = h
g:
	d1 = m.G1
	if d1 == 0 {
		goto aY
	}
	ai = y
aZ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 2) != 0 {
		goto a0
	}
	B = ai
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	aT = g
a3:
	eE = m.G1
	if eE == 0 {
		goto a4
	}
a5:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(K == 3) != 0 {
		goto a6
	}
b:
	eQ = m.G1
	if eQ == 1 {
		k = e
		l = ad
		n = d
		o = x
		p = aH
		q = 3
		goto a
	}
	goto Q
aL:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ae)))
	db = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = dd
	aI = dc
	g = db
	af = da
	goto aM
d:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = ao
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = af
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = am
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	goto b
aN:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	K = dk
	goto aO
aP:
	L = aI
	bk = aI
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	O = L
	goto g
aS:
	aJ = 0
	do = m.G1
	if do == 2 {
		goto a7
	}
	z = L
	bn = aJ
a8:
	dv = m.G1
	if dv == 2 {
		goto a9
	}
	aK = aJ
ba:
	dC = m.G1
	if dC == 0 {
		goto bb
	}
	ag = bn
	bp = aJ
bc:
	dD = m.G1
	if dD == 0 {
		goto bd
	}
	ah = ag
be:
	dE = m.G1
	bq = 0
	if base.B2i32(dE == bq)|base.B2i32(aK == bq) != 0 {
		goto bf
	}
	aL = z
bg:
	dH = m.G1
	if dH == 0 {
		goto bh
	}
	N = aL
	br = ah
bi:
	dI = m.G1
	if dI == 0 {
		goto bj
	}
	aM = br
bk:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(aK == 1) != 0 {
		goto bl
	}
	bt = N
bm:
	dN = m.G1
	if dN == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dX = m.G1
	if dX == 1 {
		al = y
		am = L
		an = g
		ao = 0
		goto d
	}
	h = aN
	goto aT
a7:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bm)))
	du = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	z = dt
	bn = du
	goto a8
l:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bw
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	aN = 0
	goto h
a9:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aK = dB
	goto ba
bb:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = bo
	bp = bo & 32768
	goto bc
bd:
	if bp != 0 {
		N = z
		br = ag
		goto bi
	}
	ah = int32(uint32(ag)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	dF = Fn4739(m, z, ah)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bu = z
		bv = ah
		bw = 0
		goto l
	}
	aL = dF
	goto bg
bh:
	aN = aL
	goto h
bj:
	dJ = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aM = dJ
	goto bk
bl:
	m.StepsLeft = b - 1
	dL = Fn4739(m, N, aM)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dM = m.G1
	if dM == bs {
		bu = N
		bv = aM
		bw = bs
		goto l
	}
	bt = dL
	goto bm
bn:
	aN = bt
	goto h
aU:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		O = h
		goto g
	}
	if h&3 != 0 {
		O = h
		goto g
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4461(m, af, h)
	a = m.M
	b = m.StepsLeft
	by = 1
	d0 = m.G1
	if d0 == by {
		al = y
		am = h
		an = g
		ao = by
		goto d
	}
	goto aX
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bz != 2 {
		ai = bz
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	goto b
a0:
	aO = 0
	d3 = m.G1
	if d3 == 2 {
		goto bo
	}
	A = ai
	bB = aO
bp:
	ea = m.G1
	if ea == 2 {
		goto bq
	}
	aP = aO
br:
	eh = m.G1
	if eh == 0 {
		goto bs
	}
	aj = bB
	bD = aO
bt:
	ei = m.G1
	if ei == 0 {
		goto bu
	}
	ak = aj
bv:
	ej = m.G1
	bE = 0
	if base.B2i32(ej == bE)|base.B2i32(aP == bE) != 0 {
		goto bw
	}
	aQ = A
bx:
	em = m.G1
	if em == 0 {
		goto by
	}
	P = aQ
	bF = ak
bz:
	en = m.G1
	if en == 0 {
		goto bA
	}
	aR = bF
bB:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aP == 1) != 0 {
		goto bC
	}
	bH = P
bD:
	es = m.G1
	if es == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		al = ai
		am = O
		an = g
		ao = 2
		goto d
	}
	B = aS
	goto a1
bo:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	A = d8
	bB = d9
	goto bp
m:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bK
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	aS = 0
	goto i
bq:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aP = eg
	goto br
bs:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = bC
	bD = bC & 32768
	goto bt
bu:
	if bD != 0 {
		P = A
		bF = aj
		goto bz
	}
	ak = int32(uint32(aj)>>16) & 15
	goto bv
bw:
	m.StepsLeft = b - 1
	ek = Fn4739(m, A, ak)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bI = A
		bJ = ak
		bK = 0
		goto m
	}
	aQ = ek
	goto bx
by:
	aS = aQ
	goto i
bA:
	eo = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aR = eo
	goto bB
bC:
	m.StepsLeft = b - 1
	eq = Fn4739(m, P, aR)
	a = m.M
	b = m.StepsLeft
	bG = 1
	er = m.G1
	if er == bG {
		bI = P
		bJ = aR
		bK = bG
		goto m
	}
	bH = eq
	goto bD
bE:
	aS = bH
	goto i
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	aT = base.B2i32(B == 0)
	goto a3
a4:
	if aT != 0 {
		goto b
	}
	if B&3 != 0 {
		goto b
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4461(m, af, B)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		al = B
		am = O
		an = aT
		ao = 3
		goto d
	}
	goto b
R:
	m.StepsLeft = b
	return d
S:
	m.StepsLeft = b - 1
	Fn4014(m, C, 16778620)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		k = C
		l = Q
		n = d
		o = R
		p = S
		q = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eW = *(*int32)(unsafe.Add(a, _consts[34]))
	aq = eW
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3987(m, aq, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = aq
		l = aU
		n = d
		o = aV
		p = aW
		q = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn4014(m, d, 16778620)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		k = T
		l = U
		n = d
		o = V
		p = W
		q = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	e4 = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = e4
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3987(m, aX, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = aX
		l = bO
		n = d
		o = bP
		p = bQ
		q = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cO, cP, cQ, cR, cS, j, cT, cU, cV, cW, cX, cY, cZ, c0, c int32
	var A, k, bB, I, bC, bD, e, c1, c2, c3, c4, c5, c6, c7, f, c8 int32
	var c9, bE, bF, ad, d, g, da, bG, bH, ae, af, db, dc, ag, ah, dd int32
	var bI, bJ, de, df, dg, dh, di, aL, dj, dk, dl, ai, aM, aN, dm, dn int32
	var do, dp, dq, dr, ds, dt, bK, bL, du, dv, bM, dw, dx, dy, dz, dA int32
	var dB, dC, aO, dD, dE, dF, bN, dG, aP, dH, dI, aQ, aj, dJ, aR, dK int32
	var dL, dM, dN, dO, aS, dP, dQ, dR, aT, bO, aU, dS, dT, dU, dV, dW int32
	var dX, dY, ak, dZ, d0, J, al, aV, d1, bP, bQ, d2, d3, K, d4, am int32
	var d5, aW, aX, d6, bR, d7, d8, v, d9, ea, eb, ec, ed, aY, ee, aZ int32
	var a0, a1, ef, eg, eh, ei, ej, ek, a2, el, em, en, bS, bT, eo, a3 int32
	var ep, w, h, a4, a5, eq, bU, an, ao, er, a6, ap, es, aq, et, bV int32
	var L, ar, N, eu, bW, ev, B, ew, ex, ey, ez, eA, O, eB, eC, eD int32
	var eE, eF, as, bX, bY, bZ, b0, eG, eH, eI, eJ, eK, eL, eM, at, eN int32
	var eO, b1, b2, b3, a7, eP, eQ, P, Q, R, au, eR, b4, av, eS, b5 int32
	var eT, eU, S, eV, b6, C, b7, eW, b8, aw, eX, eY, b9, eZ, D, e0 int32
	var a8, e1, ca, e2, e3, a9, e4, e5, cb, e6, ba, bb, bc, bd, e7, e8 int32
	var e9, fa, fb, fc, T, fd, fe, ff, cc, fg, cd, be, fh, ax, ay, fi int32
	var fj, fk, U, fl, ce, bf, bg, fm, cf, fn, bh, V, bi, bj, bk, fo int32
	var cg, fp, fq, fr, ch, ci, fs, cj, bl, bm, bn, bo, bp, ft, l, x int32
	var y, az, z, E, fu, fv, ck, W, cl, cm, fw, F, fx, fy, fz, fA int32
	var fB, X, fC, fD, fE, fF, fG, aA, cn, co, cp, cq, fH, fI, fJ, fK int32
	var fL, fM, fN, aB, fO, fP, cr, cs, ct, bq, fQ, fR, Y, Z, aa, aC int32
	var fS, cu, aD, fT, cv, fU, fV, ab, fW, cw, G, cx, fX, cy, aE, fY int32
	var fZ, cz, f0, H, f1, br, f2, cA, f3, f4, bs, f5, f6, cB, f7, bt int32
	var bu, bv, bw, f8, f9, ga, gb, gc, gd, ac, ge, gf, gg, cC, gh, cD int32
	var aF, gi, gj, gk, gl, gm, gn, bx, gp, gq, gr, aG, cE, by, gs, gt int32
	var gu, gv, gw, gx, gy, cF, gz, gA, aH, cG, gB, aI, bz, gC, cH, gD int32
	var gE, cI, gF, gG, gH, gI, gJ, gK, gL, bA, gM, gN, gO, cJ, gP, aJ int32
	var gQ, gR, gS, cK, cL, gT, gU, gV, gW, cM, gX, cN, aK, gY, n, o int32
	var p, q, r, s, t, gZ, g0, g1, g2, g3, g4, u, g5, g6, g7 int32
	_ = gU
	i = 0
	cO = m.G1
	if cO == 2 {
		goto o
	}
	c = l0
	A = l1
	k = l2
	bB = i
	I = i
	bC = i
	bD = i
	e = i
p:
	c1 = m.G1
	if c1 == 2 {
		goto q
	}
	f = i
r:
	c8 = m.G1
	if c8 == 0 {
		goto s
	}
	ad = bB
	d = bC
	g = bD
t:
	da = m.G1
	if da == 0 {
		goto u
	}
	ae = A
	af = ad
v:
	db = m.G1
	if db == 0 {
		goto w
	}
	ag = ae
	ah = I
x:
	dd = m.G1
	bI = 0
	if base.B2i32(dd == bI)|base.B2i32(f == bI) != 0 {
		goto y
	}
	aP = ag
z:
	dH = m.G1
	if dH == 0 {
		goto A
	}
	aQ = aP
	aj = ah
B:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	a3 = k
D:
	ep = m.G1
	if ep == 0 {
		goto E
	}
	w = aQ
	h = a3
	a4 = af
	a5 = aj
g:
	eq = m.G1
	if eq == 0 {
		goto F
	}
	an = a4
	ao = a5
G:
	er = m.G1
	if er == 0 {
		goto H
	}
	L = w
	ar = an
	N = ao
I:
	eu = m.G1
	if ar != 0 {
		goto J
	}
	bW = 1
K:
	if bW != 0 {
		goto L
	}
	be = h
M:
	fh = m.G1
	if fh == 0 {
		goto N
	}
	ax = be
	ay = ar
O:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	U = ay
Q:
	fl = m.G1
	if fl == 0 {
		goto R
	}
	bf = ax
	bg = N
S:
	fm = m.G1
	if fm == 0 {
		goto T
	}
	bh = L
	V = bf
	bi = bg
	bj = g
	bk = e
U:
	fo = m.G1
	if V != 0 {
		goto V
	}
	cg = 1
W:
	if cg != 0 {
		goto X
	}
	ci = V
Y:
	fs = m.G1
	if fs != 0 {
		goto Z
	}
	cj = U
aa:
	bl = bh
	bm = cj
	bn = bi
	bo = bj
	bp = bk
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
	l = bl
	x = bm
	y = U
	az = bn
	z = bo
	E = bp
b:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto ad
	}
	ck = -5
	if z&8 == 0 {
		aK = ck
		goto c
	}
	W = ck
	cl = base.B2i32(x != 2)
ae:
	if cl != 0 {
		goto af
	}
	cm = 1
ag:
	if cm != 0 {
		goto ah
	}
	aF = x
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	aJ = aF
ak:
	gQ = m.G1
	gR = m.G1
	if gR != 0 {
		goto al
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	cK = base.B2i32(gS&4 == 0)
am:
	if cK != 0 {
		goto an
	}
	cL = 1
ao:
	if cL != 0 {
		goto ap
	}
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
as:
	cM = W
at:
	gX = m.G1
	if gX != 0 {
		goto au
	}
	cN = 0
av:
	aK = cN
c:
	gY = m.G1
	if gY == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 32
	cS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cT
	A = c0
	k = cU
	bB = cV
	I = cW
	bC = cX
	bD = cY
	e = cZ
	goto p
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = t
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 32
	m.StepsLeft = b
	return 0
q:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	f = c7
	goto r
s:
	c9 = m.G0
	bE = c9 - 32
	m.G0 = bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	ad = base.B2i32(bF&16 == 0)
	d = bE
	g = bF
	goto t
u:
	if ad != 0 {
		w = A
		h = k
		a4 = ad
		a5 = I
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+388))
	bH = base.B2i32(bG != A)
	if bG != A {
		w = A
		h = k
		a4 = bH
		a5 = I
		goto g
	}
	ae = base.B2i32(k != 2)
	af = bH
	goto v
w:
	if ae != 0 {
		aQ = ae
		aj = I
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, _consts[36]))
	ag = dc
	ah = 0
	goto x
y:
	bJ = 0
	de = m.G1
	if de == 2 {
		goto ax
	}
	ai = 17012733
	aM = bJ
	aN = ag
ay:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto az
	}
	bK = bJ
aA:
	if base.B2i32(dm == 0)|base.B2i32(bK == 0) != 0 {
		goto aB
	}
	bM = ai
aC:
	dw = m.G1
	if dw == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G1
	if dG == 1 {
		n = ag
		o = k
		p = af
		q = ah
		r = g
		s = e
		t = 0
		goto a
	}
	aP = bN
	goto z
ax:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(aL)))
	dk = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ai = dj
	aM = dk
	aN = dl
	goto ay
aE:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bL
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ai
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	bN = 0
	goto h
az:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bK = dt
	goto aA
aB:
	bL = 0
	m.StepsLeft = b - 1
	du = Fn7932(m, ai, aM, aN, bL)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aE
	}
	bM = du
	goto aC
aD:
	bN = bM
	goto h
A:
	m.StepsLeft = b - 1
	dI = Fn7939(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = dI
	aK = ah
	goto c
C:
	aR = 0
	dK = m.G1
	if dK == 2 {
		goto aF
	}
	aT = k
	bO = aR
	aU = aR
aG:
	dS = m.G1
	if dS == 2 {
		goto aH
	}
	ak = aR
aI:
	dZ = m.G1
	if dZ == 0 {
		goto aJ
	}
	al = aT
	aV = bO
aK:
	d1 = m.G1
	bP = 0
	if base.B2i32(d1 == bP)|base.B2i32(ak == bP) != 0 {
		goto aL
	}
	K = al
aM:
	d4 = m.G1
	if d4 != 0 {
		goto aN
	}
	am = base.B2i32(K&1 == 0)
aO:
	d5 = m.G1
	if d5 == 0 {
		goto aP
	}
	aX = K
aQ:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ak == 1) != 0 {
		goto aR
	}
aS:
	d8 = m.G1
	if d8 == 0 {
		goto aT
	}
	v = aX
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
aW:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(ak == 2) != 0 {
		goto aX
	}
aY:
	ed = m.G1
	if ed == 0 {
		goto aZ
	}
	aY = v
i:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bT = 1
	eo = m.G1
	if eo == bT {
		n = aQ
		o = k
		p = af
		q = aj
		r = g
		s = e
		t = bT
		goto a
	}
	a3 = bS
	goto D
aF:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(aS)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = dP
	bO = dR
	aU = dQ
	goto aG
d:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = a1
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	bS = 0
	goto j
aH:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ak = dY
	goto aI
aJ:
	d0 = m.G0
	J = d0 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	al = J + 8 | 1
	aV = J
	goto aK
aL:
	bQ = 1
	m.StepsLeft = b - 1
	d2 = Fn7507(m, 18690472, al, bQ)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bQ {
		aZ = al
		a0 = aU
		a1 = 0
		goto d
	}
	K = d2
	goto aM
aN:
	am = aU
	goto aO
aP:
	if am != 0 {
		v = K
		goto aU
	}
	aW = *(*int32)(unsafe.Add(a, uint32(K&-2)))
	if aW&255 == 14 {
		aY = aW
		goto i
	}
	aX = aW
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	bR = 1
	d7 = m.G1
	if d7 == bR {
		aZ = aX
		a0 = am
		a1 = bR
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if v == 0 {
		goto k
	}
	if v&2 != 0 {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if ea&31 == 20 {
		aY = v
		goto i
	}
k:
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		aZ = v
		a0 = am
		a1 = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = aV + 16
	bS = aY
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = a3
	cM = aj
	goto at
F:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+372))
	an = base.B2i32(bU == 0)
	ao = bU
	goto G
H:
	if an != 0 {
		l = w
		x = h
		y = an
		az = ao
		z = g
		E = e
		goto b
	}
	a6 = 2
	ap = *(*int32)(unsafe.Add(a, uint32(ao+w<<(uint(a6)%32)+516)))
	es = base.B2i32(ap == a6)
	if ap == a6 {
		l = w
		x = h
		y = es
		az = ap
		z = g
		E = e
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn3081(m, ap, 1)
	a = m.M
	b = m.StepsLeft
	et = base.B2i32(aq == 2)
	if aq == 2 {
		l = w
		x = h
		y = et
		az = aq
		z = g
		E = e
		goto b
	}
	bV = 2
	L = bV
	ar = base.B2i32(h != bV)
	N = aq
	goto I
J:
	bW = eu
	goto K
L:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 2) != 0 {
		goto a1
	}
	cd = h
a2:
	be = cd
	goto M
a1:
	B = 0
	ew = m.G1
	if ew == 2 {
		goto a3
	}
	as = B
	bX = B
	bY = B
	bZ = B
	b0 = B
a4:
	eG = m.G1
	if eG == 2 {
		goto a5
	}
	at = B
a6:
	eN = m.G1
	if eN == 0 {
		goto a7
	}
	P = bX
	Q = bY
	R = bZ
	au = b0
a8:
	eR = m.G1
	if eR == 0 {
		goto a9
	}
	av = as
ba:
	eS = m.G1
	b5 = 0
	if base.B2i32(eS == b5)|base.B2i32(at == b5) != 0 {
		goto bb
	}
	S = P
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	C = av
	b7 = S
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	aw = b7
bg:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(at == 1) != 0 {
		goto bh
	}
	D = aw
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	a8 = Q
bk:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(at == 2) != 0 {
		goto bl
	}
	a9 = C
bm:
	e4 = m.G1
	if e4 == 0 {
		goto bn
	}
bo:
	cb = D
bp:
	e6 = m.G1
	if e6 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fg = m.G1
	if fg == 1 {
		n = L
		o = h
		p = ar
		q = N
		r = g
		s = e
		t = 2
		goto a
	}
	cd = cc
	goto a2
a3:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(O)))
	eC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = eB
	bX = eF
	bY = eC
	bZ = eD
	b0 = eE
	goto a4
e:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bd
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = au
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	cc = 0
	goto l
a5:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	at = eM
	goto a6
a7:
	eO = m.G0
	b1 = eO - 16
	m.G0 = b1
	b2 = as + 17
	b3 = 24
	if uint32(b3) < uint32(b2) {
		goto br
	}
	a7 = b3
bs:
	m.StepsLeft = b - 1
	eP = Fn4573(m, a7)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, _consts[20]))
	P = base.B2i32(eP == 0)
	Q = a7
	R = b1
	au = eQ
	goto a8
br:
	a7 = b2
	goto bs
a9:
	if P != 0 {
		C = as
		b7 = P
		goto be
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b4
	av = b4
	goto ba
bb:
	m.StepsLeft = b - 1
	eT = Fn4456(m, av, au, 5, Q)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		ba = av
		bb = P
		bc = Q
		bd = 0
		goto e
	}
	S = eT
	goto bc
bd:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(S+16))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(S+12))) = b6
	cb = S
	goto bp
bf:
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b8
	aw = b8
	goto bg
bh:
	m.StepsLeft = b - 1
	eY = Fn4456(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eZ = m.G1
	if eZ == b9 {
		ba = C
		bb = aw
		bc = Q
		bd = b9
		goto e
	}
	D = eY
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(D+20))) = C
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 0
	a8 = D + 16
	goto bk
bl:
	ca = 1
	m.StepsLeft = b - 1
	e2 = Fn4611(m, C, ca)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == ca {
		ba = C
		bb = D
		bc = a8
		bd = 2
		goto e
	}
	a9 = e2
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(e5)
	goto bo
bq:
	m.G0 = R + 16
	cc = cb
	goto l
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	ax = d + 20
	ay = d + 12
	goto O
P:
	m.StepsLeft = b - 1
	fj = Fn4142(m, 1026, ax, ay)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		n = L
		o = ax
		p = ay
		q = N
		r = g
		s = e
		t = 3
		goto a
	}
	U = fj
	goto Q
R:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = ce
	bg = base.B2i32(ce == 0)
	goto S
T:
	if bg != 0 {
		cf = 0
		fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
		bh = 256
		V = base.B2i32(fn&4 == cf)
		bi = cf
		bj = 380
		bk = 356
		goto U
	}
	bl = L
	bm = bf
	bn = -6
	bo = 356
	bp = 384
	goto ab
V:
	cg = fo
	goto W
X:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 4) != 0 {
		goto bt
	}
	ch = V
bu:
	ci = ch
	goto Y
bt:
	m.StepsLeft = b - 1
	fq = Fn6071(m, U)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		n = bh
		o = V
		p = U
		q = bi
		r = bj
		s = bk
		t = 4
		goto a
	}
	ch = fq
	goto bu
Z:
	cj = ci
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(c+bp))) = bm
	*(*int32)(unsafe.Add(a, uint32(c+bo))) = bl
	aK = bn
	goto c
ad:
	W = az
	cl = y
	goto ae
af:
	cm = fu
	goto ag
ah:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 5) != 0 {
		goto bv
	}
	cD = x
bw:
	aF = cD
	goto ai
bv:
	F = 0
	fx = m.G1
	if fx == 2 {
		goto bx
	}
	aA = F
	cn = F
	co = F
	cp = F
	cq = F
by:
	fH = m.G1
	if fH == 2 {
		goto bz
	}
	aB = F
bA:
	fO = m.G1
	if fO == 0 {
		goto bB
	}
	Y = cn
	Z = co
	aa = cp
	aC = cq
bC:
	fS = m.G1
	if fS == 0 {
		goto bD
	}
	aD = aA
bE:
	fT = m.G1
	cv = 0
	if base.B2i32(fT == cv)|base.B2i32(aB == cv) != 0 {
		goto bF
	}
	ab = Y
bG:
	fW = m.G1
	if fW == 0 {
		goto bH
	}
	G = aD
	cx = ab
bI:
	fX = m.G1
	if fX == 0 {
		goto bJ
	}
	aE = cx
bK:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(aB == 1) != 0 {
		goto bL
	}
	H = aE
bM:
	f1 = m.G1
	if f1 == 0 {
		goto bN
	}
	br = Z
bO:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aB == 2) != 0 {
		goto bP
	}
	bs = G
bQ:
	f5 = m.G1
	if f5 == 0 {
		goto bR
	}
bS:
	cB = H
bT:
	f7 = m.G1
	if f7 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gh = m.G1
	if gh == 1 {
		n = l
		o = x
		p = y
		q = W
		r = z
		s = E
		t = 5
		goto a
	}
	cD = cC
	goto bw
bx:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 20
	fB = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(X)))
	fD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(X)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aA = fC
	cn = fG
	co = fD
	cp = fE
	cq = fF
	goto by
f:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = bw
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bt
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aC
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 20
	cC = 0
	goto m
bz:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aB = fN
	goto bA
bB:
	fP = m.G0
	cr = fP - 16
	m.G0 = cr
	cs = aA + 17
	ct = 24
	if uint32(ct) < uint32(cs) {
		goto bV
	}
	bq = ct
bW:
	m.StepsLeft = b - 1
	fQ = Fn4573(m, bq)
	a = m.M
	b = m.StepsLeft
	fR = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = base.B2i32(fQ == 0)
	Z = bq
	aa = cr
	aC = fR
	goto bC
bV:
	bq = cs
	goto bW
bD:
	if Y != 0 {
		G = aA
		cx = Y
		goto bI
	}
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cu
	aD = cu
	goto bE
bF:
	m.StepsLeft = b - 1
	fU = Fn4456(m, aD, aC, 5, Z)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		bt = aD
		bu = Y
		bv = Z
		bw = 0
		goto f
	}
	ab = fU
	goto bG
bH:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+16))) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = cw
	cB = ab
	goto bT
bJ:
	cy = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cy
	aE = cy
	goto bK
bL:
	m.StepsLeft = b - 1
	fZ = Fn4456(m, aE, aC, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cz = 1
	f0 = m.G1
	if f0 == cz {
		bt = G
		bu = aE
		bv = Z
		bw = cz
		goto f
	}
	H = fZ
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(H+20))) = G
	*(*int64)(unsafe.Add(a, uint32(H+12))) = 0
	br = H + 16
	goto bO
bP:
	cA = 1
	m.StepsLeft = b - 1
	f3 = Fn4611(m, G, cA)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == cA {
		bt = G
		bu = H
		bv = br
		bw = 2
		goto f
	}
	bs = f3
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(f6)
	goto bS
bU:
	m.G0 = aa + 16
	cC = cB
	goto m
aj:
	gj = m.G1
	if gj == 2 {
		goto bX
	}
	aG = aF
	cE = i
	by = l
bY:
	gs = m.G1
	if gs == 2 {
		goto bZ
	}
	cF = i
b0:
	gz = m.G1
	if gz == 0 {
		goto b1
	}
	aI = cE
	bz = by
b2:
	gC = m.G1
	cH = 0
	if base.B2i32(gC == cH)|base.B2i32(cF == cH) != 0 {
		goto b3
	}
	cI = aG
b4:
	gF = m.G1
	if gF == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gP = m.G1
	if gP == 1 {
		n = l
		o = aF
		p = y
		q = W
		r = z
		s = E
		t = 6
		goto a
	}
	aJ = cJ
	goto ak
bX:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bx)))
	gq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	aG = gq
	cE = gr
	by = gp
	goto bY
b6:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = aI
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 12
	cJ = 0
	goto n
bZ:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cF = gy
	goto b0
b1:
	gA = m.G0
	aH = gA - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	cG = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = by<<(uint(cG)%32) | cG
	gB = *(*int32)(unsafe.Add(a, _consts[35]))
	aI = aH
	bz = gB
	goto b2
b3:
	m.StepsLeft = b - 1
	gD = Fn7883(m, bz, aI)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto b6
	}
	cI = gD
	goto b4
b5:
	m.G0 = aI + 16
	cJ = cI
	goto n
al:
	cK = l
	goto am
an:
	cL = gQ
	goto ao
ap:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 7) != 0 {
		goto b7
	}
b8:
	goto aq
b7:
	m.StepsLeft = b - 1
	gU = Fn6071(m, aJ)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		n = l
		o = aJ
		p = y
		q = W
		r = z
		s = E
		t = 7
		goto a
	}
	goto b8
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = aJ
	goto as
au:
	cN = cM
	goto av
aw:
	m.G0 = d + 32
	m.StepsLeft = b
	return aK
}
func Fn2055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bh, bi, bj, bk, bl, l, bm, bn, bo, bp, bq, br, bs, c, E int32
	var ao, ap, aq, ar, as, bt, bu, bv, bw, bx, by, bz, n, bA, bB, F int32
	var at, U, au, V, av, bC, aw, ax, W, ay, bD, bE, az, bF, aA, X int32
	var aB, aC, G, r, e, f, s, t, bG, Y, H, bH, aD, aE, bI, bJ int32
	var bK, bL, bM, I, bN, bO, bP, bQ, Z, aa, A, aF, bR, bS, bT, bU int32
	var bV, bW, bX, aG, bY, bZ, ab, ac, b0, aH, b1, b2, aI, b3, b4, b5 int32
	var b6, b7, b8, b9, J, ca, cb, cc, aJ, cd, d, ce, K, cf, cg, aK int32
	var ch, i, ci, cj, ck, aL, cl, aM, cm, B, cn, aN, co, cp, cq, cr int32
	var cs, L, ct, cu, N, cv, cw, cx, ad, cy, cz, cA, cB, cC, aO, aP int32
	var aQ, ae, cD, cE, O, cF, cG, o, j, g, h, cH, aR, af, aS, aT int32
	var k, cI, aU, aV, aW, C, P, aX, aY, aZ, ag, cJ, a0, Q, a1, ah int32
	var a2, cK, a3, ai, a4, aj, ak, R, cL, cM, al, S, T, a5, a6, a7 int32
	var a8, am, a9, ba, bb, cN, cO, cP, cQ, cR, bc, cS, bd, an, cT, cU int32
	var cV, be, bf, D, cW, bg, cX, u, v, w, x, y, z, cY, cZ, c0 int32
	var c1, c2, c3, p, c4, c5, c6 int32
	_, _ = cz, cB
	q = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	c = l0
	E = l1
	ao = q
	ap = q
	aq = q
	ar = q
	as = q
g:
	bt = m.G1
	if bt == 2 {
		goto h
	}
	n = q
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	G = E
	r = ao
	e = ap
	f = aq
	s = ar
	t = as
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	H = G
m:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(n == aD) != 0 {
		goto n
	}
	d = r
o:
	ce = m.G1
	if ce == 0 {
		goto p
	}
	K = H
q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	i = s
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	B = K
u:
	cn = m.G1
	if B != 0 {
		goto v
	}
	aN = 1
w:
	if aN != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	L = B
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	N = L
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	ad = e
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	aP = N
G:
	aQ = aP
	ae = ad
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	O = aQ
J:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
L:
	o = O
	j = d
	g = ae
	h = i
a:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	am = o
	a9 = j
	ba = g
	bb = f
N:
	cN = m.G1
	if cN == 0 {
		goto O
	}
	an = a9
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(n == 5) != 0 {
		goto Q
	}
R:
	cV = m.G1
	if cV == 0 {
		goto S
	}
b:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 28
	bl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	br = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = bm
	E = bs
	ao = bn
	ap = bo
	aq = bp
	ar = br
	as = bq
	goto g
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 28
	m.StepsLeft = b
	return 0
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = bz
	goto i
j:
	bB = m.G0
	F = bB - 16
	m.G0 = F
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(at+E<<4)+12))
	au = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if au != 0 {
		goto U
	}
V:
	ax = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if ax != 0 {
		goto W
	}
	aA = at
X:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	X = *(*int32)(unsafe.Add(a, uint32(aA+E<<4)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	aB = 0
	m.StepsLeft = b - 1
	aC = Fn1846(m, c, 16948394, X)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(aC == aB)
	r = X
	e = aC
	f = U
	s = aB
	t = F
	goto k
U:
	V = au
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+28))
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = bC & -17
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if aw != 0 {
		V = aw
		goto Y
	}
	goto V
W:
	W = ax
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+55)))
	bE = bD & 65407
	*(*uint16)(unsafe.Add(a, uint32(ay)+55)) = uint16(bE)
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if az != 0 {
		W = az
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = bF
	goto X
l:
	if G != 0 {
		o = G
		j = r
		g = e
		h = s
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if Y != 0 {
		o = Y
		j = r
		g = e
		h = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	H = Y
	goto m
n:
	aE = 0
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	Z = c
	aa = 16948366
	A = t
	aF = aE
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	aG = aE
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	ac = aF
af:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(aG == aH) != 0 {
		goto ag
	}
	aI = A
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		u = H
		v = r
		w = e
		x = f
		y = s
		z = 0
		goto c
	}
	d = aJ
	goto o
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Z = bN
	aa = bO
	A = bP
	aF = bQ
	goto ab
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ac
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aJ = 0
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aG = bX
	goto ad
ae:
	bZ = m.G0
	ab = bZ - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	ac = ab
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn1734(m, Z, aa, A)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aj
	}
	aI = b1
	goto ah
ai:
	m.G0 = ac + 16
	aJ = aI
	goto d
p:
	if d != 0 {
		K = t + 8
		goto q
	}
	o = H
	j = d
	g = e
	h = 7
	goto a
r:
	m.StepsLeft = b - 1
	cg = Fn1711(m, c, d, 1170, K, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ch = m.G1
	if ch == aK {
		u = K
		v = d
		w = e
		x = f
		y = s
		z = aK
		goto c
	}
	i = cg
	goto s
t:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cj) <= uint32(d) {
		goto ak
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ck) <= uint32(d) {
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(cl)) {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		o = aM
		j = d
		g = e
		h = i
		goto a
	}
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+552))
	B = base.B2i32(cm == 0)
	goto u
al:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	o = aL
	j = d
	g = e
	h = i
	goto a
v:
	aN = cn
	goto w
x:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto am
	}
an:
	cq = m.G1
	if cq == 0 {
		o = B
		j = d
		g = e
		h = i
		goto a
	}
	goto y
am:
	m.StepsLeft = b - 1
	Fn1657(m, c, d)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = B
		v = d
		w = e
		x = f
		y = i
		z = 2
		goto c
	}
	goto an
z:
	cs = *(*int32)(unsafe.Add(a, _consts[37]))
	L = base.B2i32(cs == 0)
	goto A
B:
	if L != 0 {
		aQ = L
		ae = e
		goto H
	}
	cu = *(*int32)(unsafe.Add(a, _consts[38]))
	N = cu
	goto C
D:
	m.StepsLeft = b - 1
	cw = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		u = N
		v = d
		w = e
		x = f
		y = i
		z = 3
		goto c
	}
	ad = cw
	goto E
F:
	cz = 18698088
	cA = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = cA - ad
	cB = 18698124
	cC = *(*int32)(unsafe.Add(a, _consts[40]))
	aO = cC - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = aO
	aP = aO
	goto G
I:
	cE = *(*int32)(unsafe.Add(a, _consts[41]))
	O = cE
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		u = O
		v = d
		w = ae
		x = f
		y = i
		z = 4
		goto c
	}
	goto L
M:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aR != 0 {
		goto ao
	}
	a6 = j
	a7 = g
	a8 = f
ap:
	am = base.B2i32(h != 7)
	a9 = a6
	ba = a7
	bb = a8
	goto N
ao:
	af = aR
	aS = g
	aT = f
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+55)))
	aU = cI & 128
	if aU != 0 {
		al = aU
		S = aS
		T = aT
		goto e
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	aW = 5
	if uint32(aV) < uint32(aW) {
		goto ar
	}
	C = aW
as:
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(aX)+38)))
	if aY <= 98 {
		goto at
	}
	ag = aY
au:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cJ != 0 {
		goto av
	}
	a0 = ag
aw:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(a0)
	Q = C << 1
	if Q != 0 {
		goto ax
	}
ay:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(C) < uint32(a1) {
		goto az
	}
	aj = Q
	ak = C
	R = a1
aA:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+54)))
	if cL == 0 {
		al = aj
		S = ak
		T = R
		goto e
	}
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(P+R<<1))) = uint16(cM)
	al = aj
	S = ak
	T = R
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a5 != 0 {
		af = a5
		aS = S
		aT = T
		goto aq
	}
	a6 = al
	a7 = S
	a8 = T
	goto ap
ar:
	C = aV
	goto as
at:
	aZ = 99
	*(*uint16)(unsafe.Add(a, uint32(aX)+38)) = uint16(aZ)
	ag = aZ
	goto au
av:
	a0 = ag - 10
	goto aw
ax:
	base.MemoryCopy(m, P+2, int32(17928912), Q)
	goto ay
az:
	ah = Q + P + 2
	a2 = C
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 23
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(cK)
	a3 = ah + 2
	ai = a2 + 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(ai) < uint32(a4) {
		ah = a3
		a2 = ai
		goto aB
	}
	aj = a3
	ak = ai
	R = a4
	goto aA
O:
	if am != 0 {
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if cO != 0 {
		goto b
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cP != 0 {
		goto b
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < cR {
		goto aC
	}
aD:
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(bc)
	cS = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = cS + 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if bd == bc {
		goto b
	}
	an = bd
	goto P
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aD
Q:
	m.StepsLeft = b - 1
	Fn1719(m, an, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = am
		v = an
		w = ba
		x = bb
		y = h
		z = 5
		goto c
	}
	goto R
S:
	be = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 7
	bf = *(*int32)(unsafe.Add(a, uint32(be)+164))
	if bf == 0 {
		goto b
	}
	D = bf
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 7
	cW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cW + 1
	bg = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if bg != 0 {
		D = bg
		goto aE
	}
	goto b
T:
	m.G0 = t + 16
	m.StepsLeft = b
	return h
}
func Fn2092(m *base.Module, l0 int32) int32 {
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
	var az, a4, C, aA, aB, W, b1, X, b2, Y, Z, b3, a5, b4, b5, J int32
	var D, b6, aa, b7, b8, b9, ca, a6, ab, E, i, j, cb, a7, K, F int32
	var cc, a8, cd, ce, a9, cf, ac, cg, ba, aC, ch, ad, ae, ci, cj, ck int32
	var L, af, aD, l, cl, bb, ag, ah, bc, aE, n, N, O, cm, ai, cn int32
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
	a3 = I
	h = Q
l:
	ay = g
	V = A
	az = H
	a4 = a3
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
	ab = az
	E = X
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
	n = aD
	N = E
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
	an = n
	ao = N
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
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = bt
	aL = bu
	aM = bv
	aN = bH
	aO = bw
	aP = bx
	aQ = by
	Q = bz
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	R = bE
	S = bF
	T = bG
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
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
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
	H = base.B2i32(a1 == 0)
	I = a0
	U = a0 + bV + aZ
	B = bX
	au = bR
	av = bS
	aw = aW
	ax = aX
	goto j
k:
	if H != 0 {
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
	a2 = base.B2i32(uint32(A) <= uint32(I))
	if uint32(A) <= uint32(I) {
		bf = g
		bg = A
		bh = H
		bi = a2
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16946163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76294
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16837980
	Y = b + 16
	Z = 11
	goto q
r:
	m.StepsLeft = c - 1
	Fn1652(m, 11, 16912782, Y)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = Y
		r = Z
		s = az
		t = X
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
	ab = base.B2i32(3 < uint32(a6))
	E = a6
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
	a7 = *(*int32)(unsafe.Add(a, _consts[42]))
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
		s = K
		t = E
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 16946163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76303
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16837980
	ad = b + 32
	ae = 11
	goto B
C:
	m.StepsLeft = c - 1
	Fn1652(m, 11, 16912782, ad)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		q = ad
		r = ae
		s = aC
		t = E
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
		az = ag
		a4 = bc
		C = bb
		aA = i
		aB = j
		W = l
		goto m
	}
	aE = ah
	n = ag
	N = bc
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 16946163
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 76311
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16837980
	aj = b - -64
	ak = 11
	goto J
K:
	m.StepsLeft = c - 1
	Fn1652(m, 11, 16912782, aj)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		q = aj
		r = ak
		s = n
		t = N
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
		an = n
		ao = N
		o = O
		ap = h
		aq = i
		ar = j
		as = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16946163
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 76315
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16837980
	al = b + 48
	am = 11
	goto O
P:
	m.StepsLeft = c - 1
	Fn1652(m, 11, 16912782, al)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		q = al
		r = am
		s = n
		t = N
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16946163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 76327
	*(*int32)(unsafe.Add(a, uint32(b))) = 16837980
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
	Fn1652(m, 11, 16912782, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 16946163
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 76289
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16837980
	aJ = b + 80
	aK = 11
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn1652(m, 11, 16912782, aJ)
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
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = L
	N = L
	s = 0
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
	aK = bC
	N = bD
	s = cI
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
	bQ = Fn1678(m, p, 56)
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
		G = N
		K = s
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
	bW = Fn2376(m, n, i, as, t)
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
		G = N
		K = s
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
	Fn2113(m, p, i)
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
		G = N
		K = s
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
	b8 = Fn1678(m, p, J)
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
		G = l
		K = J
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
	cc = int32(*(*int8)(unsafe.Add(a, uint32(av)+uint32(_consts[43]))))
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
	ci = Fn1678(m, p, T)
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
		G = l
		K = T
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
	cl = int32(*(*int8)(unsafe.Add(a, uint32(az)+uint32(_consts[43]))))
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
	cs = Fn1678(m, p, aJ)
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
		G = l
		K = aJ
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
	cv = int32(*(*int8)(unsafe.Add(a, uint32(aH)+uint32(_consts[43]))))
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
func Fn2826(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = k
	D = 0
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
	aM = bz
	D = cQ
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
	bN = *(*int32)(unsafe.Add(a, _consts[44]))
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
	bQ = Fn1662(m)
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
	bV = Fn1663(m, O)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	cb = Fn1662(m)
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
	cg = Fn1663(m, af)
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
	cl = *(*int32)(unsafe.Add(a, _consts[37]))
	ab = base.B2i32(cl == bd)
	goto Z
aa:
	if ab != 0 {
		bg = ab
		ax = K
		goto ag
	}
	cn = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cs = 18698088
	ct = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ct - aw
	cu = 18698124
	cv = *(*int32)(unsafe.Add(a, _consts[40]))
	be = cv - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = be
	bf = be
	goto af
ah:
	cx = *(*int32)(unsafe.Add(a, _consts[41]))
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
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cp = *(*int32)(unsafe.Add(a, _consts[45]))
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
	cr = Fn3057(m, af, Z)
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
	cy = Fn6813(m, t, ah, S, aS, aV)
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
	cJ = Fn3072(m, c, v)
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
	Fn3061(m, c, T, v, U, am)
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
	Fn3069(m, c, ad, 2)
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
	cV = Fn5895(m, ao)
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
	c5 = Fn3071(m, c, au)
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
func Fn3182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cA, cB, cC, cD, cE, u, cF, cG, cH, cI, cJ, cK, cL, cM, v int32
	var t, aL, bb, r, f, bc, d, cN, cO, cP, cQ, cR, cS, cT, g, cU int32
	var bd, be, aM, af, cV, bf, bg, cW, cX, cY, cZ, c0, c1, c2, w, c3 int32
	var c4, c5, c6, c7, c8, c9, bh, da, bi, db, dc, dd, bj, de, df, bk int32
	var bl, dg, dh, di, dj, dk, dl, bm, dm, dn, do, dp, dq, bn, dr, L int32
	var ds, dt, Z, bo, du, dv, bp, dw, aN, dx, N, dy, s, dz, dA, dB int32
	var dC, bq, ag, dD, dE, aa, E, dF, br, dG, ah, dH, dI, dJ, dK, dL int32
	var O, dM, dN, dO, dP, dQ, dR, P, ai, aj, bs, bt, bu, dS, dT, dU int32
	var dV, dW, dX, dY, aO, dZ, d0, ak, bv, bw, d1, d2, d3, al, ab, aP int32
	var d4, bx, by, d5, d6, x, d7, d8, bz, Q, aQ, am, aR, d9, bA, bB int32
	var bC, bD, ea, bE, bF, bG, bH, bI, eb, bJ, ec, ed, bK, bL, bM, bN int32
	var bO, ee, ef, eg, eh, ei, ej, R, ek, el, em, bP, en, aS, eo, aT int32
	var ep, bQ, an, eq, aU, er, es, et, eu, ev, S, ew, ex, ey, ez, eA int32
	var eB, aV, ao, ap, aq, bR, bS, eC, eD, eE, eF, eG, eH, eI, aW, eJ int32
	var eK, aX, bT, eL, eM, eN, ar, as, aY, eO, bU, bV, eP, eQ, y, eR int32
	var eS, bW, at, au, aZ, eT, bX, bY, bZ, eU, b0, b1, b2, b3, eV, b4 int32
	var eW, eX, b5, b6, b7, b8, eY, eZ, e0, e1, e2, e3, T, e4, e5, e6 int32
	var b9, e7, U, e8, ca, cb, ac, ad, e9, fa, fb, av, fc, h, z, a0 int32
	var a1, fd, a2, cc, fe, ae, ff, a3, aw, V, e, fg, fh, fi, c, fj int32
	var cd, ce, ax, cf, fk, ay, cg, ch, ci, cj, az, W, aA, fl, fm, fn int32
	var ck, aB, X, fo, aC, aD, cl, Y, fp, fq, fr, cm, aE, fs, ft, fu int32
	var aF, cn, co, cp, cq, A, aG, aH, fv, fw, fx, fy, cr, aI, aJ, fz int32
	var fA, F, G, B, H, I, J, K, fB, cs, a4, a5, a6, a7, a8, a9 int32
	var fC, fD, aK, fE, fF, fG, ct, cu, cv, cw, cx, cy, cz, fH, fI, ba int32
	var fJ, fK, fL, i, j, k, l, n, o, p, q, fM, fN, fO, fP, fQ int32
	var fR, C, fS, fT, fU int32
	D = 0
	cA = m.G1
	if cA == 2 {
		goto k
	}
	v = l0
	t = l1
	aL = D
	bb = D
	r = D
	f = D
	bc = D
	d = D
l:
	cN = m.G1
	if cN == 2 {
		goto m
	}
	g = D
n:
	cU = m.G1
	if cU == 0 {
		goto o
	}
	aM = bb
	af = bc
p:
	cV = m.G1
	bf = 0
	if base.B2i32(cV == bf)|base.B2i32(g == bf) != 0 {
		goto q
	}
	L = aL
r:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto s
	}
	Z = base.B2i32(L == 2)
t:
	if Z != 0 {
		goto u
	}
	bo = 1
v:
	if bo != 0 {
		goto w
	}
	N = L
x:
	dy = m.G1
	if dy != 0 {
		goto y
	}
	s = base.B2i32(t&1 == 0)
z:
	dz = m.G1
	if s|dz != 0 {
		goto A
	}
	ag = t >> 1
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	aa = v
	E = ag
D:
	dF = m.G1
	if aa != 0 {
		goto E
	}
	br = 1
F:
	if br != 0 {
		goto G
	}
	aT = N
H:
	ep = m.G1
	if ep == 0 {
		goto I
	}
	an = aa
J:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	U = aT
L:
	e8 = m.G1
	if e8 == 0 {
		goto M
	}
	ac = an
	ad = E
N:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	av = r
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	h = ac
	z = ad
	a0 = U
	a1 = av
R:
	fd = m.G1
	if fd == 0 {
		goto S
	}
	a3 = a0
	aw = s
	V = a1
	e = f
T:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
	c = a3
V:
	fj = m.G1
	if fj == 0 {
		goto W
	}
	az = h
	W = z
	aA = aw
X:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	fn = m.G1
	if fn == 0 {
		goto aa
	}
	aB = az
	X = V
ab:
	fo = m.G1
	if fo == 0 {
		goto ac
	}
	aC = aA
	aD = d
ad:
	cl = aB
	Y = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = m.G1
	if fp == 0 {
		goto af
	}
	aE = cl
ag:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	fu = m.G1
	if fu == 0 {
		goto aj
	}
	co = aE
	cp = Y
ak:
	cq = co
	A = cp
	aG = aC
	aH = aD
al:
	fv = m.G1
	if fv == 0 {
		goto am
	}
	aI = cq
	aJ = X
an:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	F = aI
	G = A
	B = c
	H = aG
	I = aJ
	J = e
	K = aH
b:
	fB = m.G1
	if fB == 0 {
		goto aq
	}
	cs = F
	a4 = G
	a5 = B
	a6 = H
	a7 = I
	a8 = J
	a9 = K
ar:
	fC = m.G1
	if fC == 0 {
		goto as
	}
	aK = cs
at:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 10) != 0 {
		goto au
	}
av:
	fG = m.G1
	if fG == 0 {
		goto aw
	}
	ct = aK
	cu = a4
	cv = a5
	cw = a6
	cx = a7
	cy = a8
	cz = a9
ax:
	fH = m.G1
	if fH == 0 {
		goto ay
	}
	ba = ct
az:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(g == 11) != 0 {
		goto aA
	}
aB:
	fL = m.G1
	if fL == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = cF
	t = cM
	aL = cG
	bb = cH
	r = cI
	f = cJ
	bc = cK
	d = cL
	goto l
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = q
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 32
	m.StepsLeft = b
	return 0
m:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	g = cT
	goto n
o:
	bd = m.G0
	be = bd - 16
	m.G0 = be
	aM = bd
	af = be
	goto p
q:
	bg = 0
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	w = t
aE:
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	bh = bg
aG:
	da = m.G1
	if da != 0 {
		goto aH
	}
	bi = base.B2i32(w == 0)
aI:
	db = m.G1
	if db == 0 {
		goto aJ
	}
aK:
	dd = m.G1
	bj = 0
	if base.B2i32(dd == bj)|base.B2i32(bh == bj) != 0 {
		goto aL
	}
	bk = w
aM:
	bl = bk
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dr = m.G1
	if dr == 1 {
		i = v
		j = t
		k = aL
		l = aM
		n = r
		o = f
		p = d
		q = 0
		goto a
	}
	L = bn
	goto r
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	w = c2
	goto aE
aP:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bm
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = w
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bm
	bn = 0
	goto e
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bh = c9
	goto aG
aH:
	bi = bg
	goto aI
aJ:
	if bi != 0 {
		goto f
	}
	if w&3 != 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if dc&31 == 5 {
		bl = w
		goto aN
	}
f:
	goto aK
aL:
	m.StepsLeft = b - 1
	de = Fn6090(m, w, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aP
	}
	bk = de
	goto aM
aO:
	bn = bl
	goto e
s:
	Z = aM
	goto t
u:
	bo = ds
	goto v
w:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 1) != 0 {
		goto aQ
	}
	aN = L
aR:
	dx = m.G1
	if dx == 0 {
		F = v
		G = t
		B = aN
		H = Z
		I = r
		J = f
		K = d
		goto b
	}
	N = aN
	goto x
aQ:
	m.StepsLeft = b - 1
	dv = Fn3101(m, v, L)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dw = m.G1
	if dw == bp {
		i = v
		j = t
		k = L
		l = Z
		n = r
		o = f
		p = d
		q = bp
		goto a
	}
	aN = dv
	goto aR
y:
	s = Z
	goto z
A:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto aS
	}
	bq = t
aT:
	ag = bq
	goto B
aS:
	m.StepsLeft = b - 1
	dB = Fn5895(m, t)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = v
		j = t
		k = N
		l = s
		n = r
		o = f
		p = d
		q = 2
		goto a
	}
	bq = dB
	goto aT
C:
	if ag != 0 {
		h = v
		z = ag
		a0 = N
		a1 = r
		goto R
	}
	dE = *(*int32)(unsafe.Add(a, _consts[45]))
	aa = 0
	E = dE
	goto D
E:
	br = dF
	goto F
G:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 3) != 0 {
		goto aU
	}
	aS = N
aV:
	eo = m.G1
	if eo == 0 {
		F = aa
		G = E
		B = aS
		H = s
		I = r
		J = f
		K = d
		goto b
	}
	aT = aS
	goto H
aU:
	ah = 0
	dH = m.G1
	if dH == 2 {
		goto aW
	}
	P = E
	ai = 8199
	aj = 24
	bs = ah
	bt = ah
	bu = ah
aX:
	dS = m.G1
	if dS == 2 {
		goto aY
	}
	aO = ah
aZ:
	dZ = m.G1
	if dZ == 0 {
		goto a0
	}
	al = bs
	ab = bt
	aP = bu
a1:
	d4 = m.G1
	bx = 0
	if base.B2i32(d4 == bx)|base.B2i32(aO == bx) != 0 {
		goto a2
	}
	x = aj
a3:
	d7 = m.G1
	d8 = m.G1
	if d8 != 0 {
		goto a4
	}
	bz = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if x&3 != 0 {
		aQ = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q&31 != 26 {
		aQ = Q
		goto c
	}
	if Q&127002 == 53274 {
		aQ = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q & -131078
	bB = Q
	bC = bz
	bD = ab
a5:
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	bE = bB
	bF = bC
	bG = bD
	bH = base.B2i32(ea&64 == 0)
a6:
	if bH != 0 {
		goto a7
	}
	bI = 1
a8:
	if bI != 0 {
		goto a9
	}
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	en = m.G1
	if en == 1 {
		i = aa
		j = E
		k = N
		l = s
		n = r
		o = f
		p = d
		q = 3
		goto a
	}
	aS = bP
	goto aV
aW:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 24
	dL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(O)))
	dN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = dM
	ai = dR
	aj = dN
	bs = dO
	bt = dP
	bu = dQ
	goto aX
h:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bO
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aP
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 24
	bP = 0
	goto g
aY:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aO = dY
	goto aZ
a0:
	d0 = m.G0
	ak = d0 - 16
	m.G0 = ak
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bv
	bw = 12
	d1 = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+bw)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+328)))
	al = ak
	ab = d3
	aP = ak + bw
	goto a1
a2:
	by = 1
	m.StepsLeft = b - 1
	d5 = Fn4454(m, ab, P, ai, by, aj, aP)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == by {
		bK = P
		bL = ai
		bM = aj
		bN = ab
		bO = 0
		goto h
	}
	x = d5
	goto a3
a4:
	bE = P
	bF = ai
	bG = ab
	bH = P
	goto a6
c:
	am = int32(uint32(bz-12) >> 2)
	aR = 127
	d9 = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto bc
	}
	bA = aR
bd:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = bA<<19 | 1610612736
	bB = aQ
	bC = am
	bD = d9
	goto a5
bc:
	bA = am
	goto bd
a7:
	bI = d7
	goto a8
a9:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aO == 1) != 0 {
		goto be
	}
bf:
	goto ba
be:
	m.StepsLeft = b - 1
	Fn4455(m, x)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	ec = m.G1
	if ec == bJ {
		bK = bE
		bL = bF
		bM = x
		bN = bG
		bO = bJ
		goto h
	}
	goto bf
bb:
	m.G0 = al + 16
	bP = x
	goto g
I:
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bQ
	an = bQ
	goto J
K:
	aU = 0
	er = m.G1
	if er == 2 {
		goto bg
	}
	aV = an
	ao = E
	ap = 7
	aq = 24
	bR = aU
	bS = aU
bh:
	eC = m.G1
	if eC == 2 {
		goto bi
	}
	aW = aU
bj:
	eJ = m.G1
	if eJ == 0 {
		goto bk
	}
	ar = aV
	as = bR
	aY = bS
bl:
	eO = m.G1
	bU = 0
	if base.B2i32(eO == bU)|base.B2i32(aW == bU) != 0 {
		goto bm
	}
	y = ar
bn:
	eR = m.G1
	eS = m.G1
	if eS != 0 {
		goto bo
	}
	bW = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if y&3 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at&31 != 26 {
		goto d
	}
	if at&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at & -131078
	bY = at
	bZ = bW
bp:
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	b0 = bY
	b1 = bZ
	b2 = base.B2i32(eU&64 == 0)
bq:
	if b2 != 0 {
		goto br
	}
	b3 = 1
bs:
	if b3 != 0 {
		goto bt
	}
bu:
	eX = m.G1
	if eX == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e7 = m.G1
	if e7 == 1 {
		i = an
		j = E
		k = aT
		l = s
		n = r
		o = f
		p = d
		q = 4
		goto a
	}
	U = b9
	goto L
bg:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	ex = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(S)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aV = ew
	ao = eB
	ap = ex
	aq = ey
	bR = ez
	bS = eA
	goto bh
j:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b8
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aY
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 24
	b9 = 0
	goto i
bi:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aW = eI
	goto bj
bk:
	eK = m.G0
	aX = eK - 16
	m.G0 = aX
	bT = 12
	eL = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+bT)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+328)))
	ar = eN
	as = aX
	aY = aX + bT
	goto bl
bm:
	bV = 1
	m.StepsLeft = b - 1
	eP = Fn4454(m, ar, ao, ap, bV, aq, aY)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == bV {
		b5 = ar
		b6 = ap
		b7 = aq
		b8 = 0
		goto j
	}
	y = eP
	goto bn
bo:
	b0 = ap
	b1 = aq
	b2 = ao
	goto bq
d:
	au = int32(uint32(bW-12) >> 2)
	aZ = 127
	eT = base.B2i32(uint32(au) < uint32(aZ))
	if uint32(au) < uint32(aZ) {
		goto bw
	}
	bX = aZ
bx:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = bX<<19 | 1610612736
	bY = eT
	bZ = au
	goto bp
bw:
	bX = au
	goto bx
br:
	b3 = eR
	goto bs
bt:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aW == 1) != 0 {
		goto by
	}
bz:
	goto bu
by:
	m.StepsLeft = b - 1
	Fn4455(m, y)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	eW = m.G1
	if eW == b4 {
		b5 = y
		b6 = b0
		b7 = b1
		b8 = b4
		goto j
	}
	goto bz
bv:
	m.G0 = as + 16
	b9 = y
	goto i
M:
	ca = U + 20
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = U + 12
	*(*int64)(unsafe.Add(a, uint32(cb))) = 0
	ac = cb
	ad = ca
	goto N
O:
	m.StepsLeft = b - 1
	fa = Fn4531(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = ac
		j = ad
		k = U
		l = s
		n = r
		o = f
		p = d
		q = 5
		goto a
	}
	av = fa
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = av
	F = ac
	G = ad
	B = U
	H = s
	I = av
	J = f
	K = d
	goto b
S:
	if z < 0 {
		cs = h
		a4 = z
		a5 = a0
		a6 = s
		a7 = a1
		a8 = f
		a9 = d
		goto ar
	}
	a2 = base.I32_div_u_s(int32(536870911), z)
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc&8192 != 0 {
		goto bA
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ae = fe
bB:
	if a2 < ae {
		ct = h
		cu = z
		cv = ae
		cw = s
		cx = a2
		cy = f
		cz = d
		goto ax
	}
	ff = *(*int32)(unsafe.Add(a, _consts[45]))
	a3 = ae
	aw = ff
	V = a2
	e = z * ae
	goto T
bA:
	ae = int32(uint32(cc)>>15) & 127
	goto bB
U:
	m.StepsLeft = b - 1
	fh = Fn3057(m, aw, e)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = h
		j = z
		k = a3
		l = aw
		n = V
		o = e
		p = d
		q = 6
		goto a
	}
	c = fh
	goto V
W:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd&8192 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
bD:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce&8192 == 0 {
		goto bE
	}
	ay = int32(uint32(ce)>>15) & 127
	cg = base.B2i32(ay == 0)
	if ay == 0 {
		F = h
		G = ay
		B = c
		H = cg
		I = V
		J = e
		K = d
		goto b
	}
	ch = ay
	ci = cg
	cj = h + 12
bF:
	az = cj
	W = ch
	aA = ci
	goto X
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = cd&-4161537 | e<<15
	goto bD
bE:
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cf = base.B2i32(ax <= 0)
	if ax <= 0 {
		F = h
		G = ax
		B = c
		H = cf
		I = V
		J = e
		K = d
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ch = ax
	ci = cf
	cj = fk
	goto bF
Y:
	m.StepsLeft = b - 1
	Fn3061(m, c, 0, W, az, c)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = az
		j = W
		k = c
		l = aA
		n = V
		o = e
		p = d
		q = 7
		goto a
	}
	goto Z
aa:
	ck = base.I32_div_s(e, int32(2))
	aB = base.B2i32(ck < W)
	X = ck
	goto ab
ac:
	if aB != 0 {
		cq = aB
		A = W
		aG = aA
		aH = d
		goto al
	}
	aC = c + 12
	aD = c + 20
	goto ad
af:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fq&32 != 0 {
		goto bG
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aD)))
	cm = fr
bH:
	aE = cm
	goto ag
bG:
	cm = aC
	goto bH
ah:
	m.StepsLeft = b - 1
	Fn3061(m, c, Y, Y, aE, c)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		i = aE
		j = Y
		k = c
		l = aC
		n = X
		o = e
		p = aD
		q = 8
		goto a
	}
	goto ai
aj:
	aF = Y << 1
	cn = base.B2i32(aF <= X)
	if aF <= X {
		cl = cn
		Y = aF
		goto ae
	}
	co = cn
	cp = aF
	goto ak
am:
	fw = base.B2i32(e <= A)
	if e <= A {
		F = fw
		G = A
		B = c
		H = aG
		I = X
		J = e
		K = aH
		goto b
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fx&32 != 0 {
		goto bI
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cr = fy
bJ:
	aI = e - A
	aJ = cr
	goto an
bI:
	cr = c + 12
	goto bJ
ao:
	m.StepsLeft = b - 1
	Fn3061(m, c, A, aI, aJ, c)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = aI
		j = A
		k = c
		l = aG
		n = aJ
		o = e
		p = aH
		q = 9
		goto a
	}
	goto ap
aq:
	m.G0 = af + 16
	m.StepsLeft = b
	return B
as:
	fD = *(*int32)(unsafe.Add(a, _consts[34]))
	aK = fD
	goto at
au:
	m.StepsLeft = b - 1
	Fn3987(m, aK, 16790824, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		i = aK
		j = a4
		k = a5
		l = a6
		n = a7
		o = a8
		p = a9
		q = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fI = *(*int32)(unsafe.Add(a, _consts[34]))
	ba = fI
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3987(m, ba, 16862253, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		i = ba
		j = cu
		k = cv
		l = cw
		n = cx
		o = cy
		p = cz
		q = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e5, e6, e7, e8, e9, e, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, G, v, ar int32
	var d, as, n, at, w, au, cM, cN, bf, cO, bg, Z, bh, aa, ab, ac int32
	var ad, ae, af, fw, fx, fy, fz, fA, fB, fC, x, fD, fE, av, cP, aw int32
	var bi, ax, ag, bj, o, fF, ay, ah, az, bk, cQ, aA, aB, aC, aD, aE int32
	var fG, cR, aF, aG, fH, cS, ai, fI, fJ, fK, fL, fM, y, fN, fO, fP int32
	var fQ, fR, fS, fT, bl, aj, bm, cT, cU, aH, aI, fU, fV, fW, fX, fY int32
	var fZ, f0, aJ, f1, f2, cV, aK, aL, f3, f4, aM, f5, cW, cX, f6, f7 int32
	var ak, f8, cY, aN, f9, cZ, ga, c0, gb, H, gc, c1, gd, c2, bn, bo int32
	var ge, gf, gg, bp, gh, bq, br, bs, bt, bu, gi, gj, gk, gl, gm, gn int32
	var z, gp, gq, gr, c3, gs, c4, c5, c6, gt, c7, j, p, aO, aP, aQ int32
	var aR, gu, aS, gv, c8, c9, r, A, B, C, da, l, db, dc, bv, dd int32
	var bw, bx, gw, de, by, df, dg, aT, c, k, bz, gx, dh, di, dj, dk int32
	var dl, al, h, D, I, am, gy, dm, gz, gA, bA, bB, E, aU, aV, aW int32
	var dn, bC, bD, bE, do, bF, dp, bG, bH, bI, dq, dr, ds, dt, s, bJ int32
	var du, dv, bK, bL, gB, dw, dx, bM, dy, bN, dz, bO, aX, aY, gC, bP int32
	var gD, dA, gE, dB, gF, dC, dD, aZ, dE, a0, a1, an, ao, ap, gG, dF int32
	var dG, a2, i, gH, gI, gJ, bQ, q, bR, t, F, a3, a4, a5, dH, bS int32
	var bT, bU, dI, bV, dJ, bW, bX, bY, dK, dL, aq, dM, dN, u, bZ, dO int32
	var dP, b0, b1, gK, dQ, dR, b2, dS, b3, dT, b4, a6, a7, gL, b5, gM int32
	var dU, gN, dV, gO, dW, dX, a8, dY, dZ, b6, b7, b8, b9, gP, a9, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, gQ, ef int32
	var eg, eh, gR, ca, gS, ei, ej, ek, gT, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, gU, el, gV, gW, gX, gY, gZ, em, g0 int32
	var g1, cp, en, g2, g3, g4, g5, g6, g7, g8, eo, g9, ha, ba, hb, cq int32
	var cr, hc, ep, hd, he, hf, hg, hh, hi, hj, hk, eq, hl, hm, hn, ho int32
	var hp, cs, bb, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, hq int32
	var hr, hs, ht, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, hu, eF, hv, hw, hx, hy, hz, eG, hA, hB, cF, eH, hC, hD, hE int32
	var hF, hG, hH, hI, eI, hJ, hK, bc, hL, cG, cH, hM, eJ, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, eK, hV, hW, hX, hY, hZ, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, h0, h1, h2, h3, h4, h5 int32
	var f, h6, h7, h8 int32
	var cI, eL, h9, ia, eM, ib, ic, eN, eO, cJ, eP, id, ie, eQ, bd, eR int64
	var ig, eS, eT, eU, cK, eV, ih, ii, eW, ij, ik, eX, eY, cL, eZ, il int64
	var im, e0, be, e1, in, e2, e3, e4 int64
	g = 0
	e5 = m.G1
	if e5 == 2 {
		goto p
	}
	G = l0
	v = l1
	ar = l2
	d = l3
	as = l4
	n = l5
	at = l6
	w = l7
	au = l8
	cM = g
	cN = g
	bf = g
	cO = g
	bg = g
	Z = g
	bh = g
	aa = g
	ab = g
	ac = g
	ad = g
	ae = g
	af = g
q:
	fw = m.G1
	if fw == 2 {
		goto r
	}
	x = g
s:
	fD = m.G1
	if fD == 0 {
		goto t
	}
	ax = cM
	ag = cN
	bj = bf
	o = cO
u:
	fF = m.G1
	if fF == 0 {
		goto v
	}
	aA = at
	aB = ax
	aC = bj
	aD = bg
	aE = bh
w:
	fG = m.G1
	if fG == 0 {
		goto x
	}
	aF = aA
	aG = w
y:
	fH = m.G1
	cS = 0
	if base.B2i32(fH == cS)|base.B2i32(x == cS) != 0 {
		goto z
	}
	c4 = aF
A:
	c5 = c4
	c6 = aG
B:
	gt = m.G1
	if gt != 0 {
		goto C
	}
	c7 = d
D:
	j = c5
	p = c7
	aO = aB
	aP = aC
	aQ = aD
	aR = aE
g:
	gu = m.G1
	if gu != 0 {
		goto E
	}
	aS = base.B2i32(n == 0)
F:
	gv = m.G1
	if gv == 0 {
		goto G
	}
	c9 = aS
	r = aa
	A = ac
	B = ad
	C = ae
H:
	da = aO
	l = c9
	db = aP
	dc = aQ
	bv = Z
	dd = aR
	bw = ab
	bx = af
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto J
	}
	aT = da
	c = db
	k = dc
	bz = dd
K:
	gx = m.G1
	if gx == 0 {
		goto L
	}
	al = aT
	h = bv
	D = bz
	I = bw
	am = bx
M:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(x == 1) != 0 {
		goto N
	}
O:
	gA = m.G1
	if gA == 0 {
		goto P
	}
	a0 = al
	a1 = h
	an = D
	ao = I
	ap = am
Q:
	gG = m.G1
	if gG == 0 {
		goto R
	}
	a2 = a0
	i = a1
S:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(x == 2) != 0 {
		goto T
	}
U:
	gJ = m.G1
	if gJ == 0 {
		goto V
	}
W:
	dZ = a2
	b6 = i
	b7 = an
	b8 = ao
	b9 = ap
X:
	gP = m.G1
	if gP == 0 {
		goto Y
	}
	d1 = dZ
	d2 = l
Z:
	d3 = d1
	d4 = d2
	d5 = c
	d6 = k
	d7 = b6
	d8 = b7
	d9 = r
	ea = b8
	eb = A
	ec = B
	ed = C
	ee = b9
aa:
	gQ = m.G1
	if gQ == 0 {
		goto ab
	}
	cb = j
	cc = p
	cd = d3
	ce = d4
	cf = d5
	cg = d6
	ch = d7
	ci = d8
	cj = d9
	ck = ea
	cl = eb
	cm = ec
	cn = ed
	co = ee
ac:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
ae:
	hp = m.G1
	if hp == 0 {
		goto af
	}
	cs = cb
	bb = cc
	ct = cd
	cu = ce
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
ag:
	hq = m.G1
	if hq == 0 {
		goto ah
	}
ai:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(x == 4) != 0 {
		goto aj
	}
ak:
	ht = m.G1
	if ht == 0 {
		goto al
	}
	er = cs
	es = bb
	et = ct
	eu = cu
	ev = cv
	ew = cw
	ex = cx
	ey = cy
	ez = cz
	eA = cA
	eB = cB
	eC = cC
	eD = cD
	eE = cE
am:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(x == 5) != 0 {
		goto an
	}
ao:
	hZ = m.G1
	if hZ == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
p:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 88
	e9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	fb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+80))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = fa
	v = fv
	ar = fb
	d = fc
	as = fd
	n = fe
	at = ff
	w = fg
	au = fh
	cM = fi
	cN = fj
	bf = fk
	cO = fl
	bg = fm
	Z = fn
	bh = fo
	aa = fp
	ab = fq
	ac = fr
	ad = fs
	ae = ft
	af = fu
	goto q
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = Y
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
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
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 88
	m.StepsLeft = b
	return
r:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	x = fC
	goto s
t:
	fE = m.G0
	av = fE - 16
	m.G0 = av
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cP
	if d == cP {
		bi = bf
		goto h
	}
	aw = d << 2
	if aw == 0 {
		bi = aw
		goto h
	}
	base.MemoryFill(m, G, int32(0), aw)
	bi = aw
h:
	ax = base.B2i32(uint32(d) <= uint32(w))
	ag = av
	bj = bi
	o = av
	goto u
v:
	if ax != 0 {
		j = at
		p = w
		aO = ax
		aP = bj
		aQ = bg
		aR = bh
		goto g
	}
	ay = d<<1 + n
	ah = base.I32_rem_u_s(n, d)
	az = d - ah
	if uint32(ah) < uint32(az) {
		goto aq
	}
	bk = ah
ar:
	cQ = base.B2i32(uint32(ay+bk) <= uint32(v))
	if uint32(ay+bk) <= uint32(v) {
		j = at
		p = w
		aO = cQ
		aP = ah
		aQ = az
		aR = ay
		goto g
	}
	aA = base.B2i32(255 < uint32(d))
	aB = cQ
	aC = ah
	aD = az
	aE = ay
	goto w
aq:
	bk = az
	goto ar
x:
	if aA == 0 {
		goto as
	}
	if 1073741824 <= uint32(d) {
		cb = aA
		cc = w
		cd = aB
		ce = ag
		cf = aC
		cg = aD
		ch = Z
		ci = aE
		cj = aa
		ck = ab
		cl = ac
		cm = ad
		cn = ae
		co = af
		goto ac
	}
	aF = d << 2
	aG = o + 12
	goto y
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cR = ag - (d<<2+15)&-16
	m.G0 = cR
	c5 = cR
	c6 = w
	goto B
z:
	ai = 0
	fI = m.G1
	if fI == 2 {
		goto at
	}
	bl = aG
	aj = aF
	bm = 1
	cT = ai
	cU = ai
	aH = ai
	aI = ai
au:
	fU = m.G1
	if fU == 2 {
		goto av
	}
	aJ = ai
aw:
	f1 = m.G1
	if f1 == 0 {
		goto ax
	}
	aK = cT
	aL = cU
ay:
	f3 = m.G1
	if f3 == 0 {
		goto az
	}
	aM = bl
aA:
	f5 = m.G1
	cW = 0
	if base.B2i32(f5 == cW)|base.B2i32(aJ == cW) != 0 {
		goto aB
	}
aC:
	f7 = m.G1
	if f7 == 0 {
		goto aD
	}
	ak = aM
aE:
	f8 = m.G1
	if f8 == 0 {
		goto aF
	}
	aN = aK
aG:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aJ == 1) != 0 {
		goto aH
	}
	H = aN
aI:
	gc = m.G1
	if gc == 0 {
		goto aJ
	}
	bn = aH
	bo = aI
aK:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aJ == 2) != 0 {
		goto aL
	}
	bp = ak
aM:
	gh = m.G1
	if gh == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gs = m.G1
	if gs == 1 {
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
	c4 = c3
	goto A
at:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 28
	fM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bl = fN
	aj = fT
	bm = fO
	cT = fP
	cU = fQ
	aH = fR
	aI = fS
	goto au
d:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = bu
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bt
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 28
	c3 = 0
	goto i
av:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aJ = f0
	goto aw
ax:
	f2 = m.G0
	cV = f2 - 16
	m.G0 = cV
	aK = base.B2i32(0 <= aj)
	aL = cV
	goto ay
az:
	if aK != 0 {
		ak = bl
		goto aE
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[34]))
	aM = f4
	goto aA
aB:
	cX = 0
	m.StepsLeft = b - 1
	Fn3987(m, aM, 16965377, cX)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		bq = aM
		br = aK
		bs = aH
		bt = aI
		bu = cX
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cY
	aN = cY
	goto aG
aH:
	cZ = 0
	m.StepsLeft = b - 1
	ga = Fn4453(m, aN, cZ, 32794, 1610612736, cZ, 16)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gb = m.G1
	if gb == c0 {
		bq = ak
		br = aN
		bs = aH
		bt = aI
		bu = c0
		goto d
	}
	H = ga
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4463(m)
	a = m.M
	b = m.StepsLeft
	c1 = H + 12
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(gd)
	c2 = H + 4
	*(*int64)(unsafe.Add(a, uint32(c2))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	bn = c1
	bo = c2
	goto aK
aL:
	m.StepsLeft = b - 1
	gf = Fn4586(m, aj)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		bq = ak
		br = H
		bs = bn
		bt = bo
		bu = 2
		goto d
	}
	bp = gf
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(bm)
	m.G0 = aL + 16
	c3 = bp
	goto i
C:
	c7 = c6
	goto D
E:
	aS = ag
	goto F
G:
	if aS != 0 {
		d3 = aO
		d4 = aS
		d5 = aP
		d6 = aQ
		d7 = Z
		d8 = aR
		d9 = aa
		ea = ab
		eb = ac
		ec = ad
		ed = ae
		ee = af
		goto aa
	}
	c8 = d << 2
	c9 = 0
	r = c8
	A = p - d
	B = c8 + j
	C = base.B2i32(uint32(d) < 1073741824)
	goto H
J:
	de = n - l
	if uint32(d) < uint32(de) {
		goto aO
	}
	by = de
aP:
	df = by + d
	dg = df << 1
	aT = base.B2i32(uint32(v-l) < uint32(dg))
	c = df
	k = by
	bz = dg
	goto K
aO:
	by = d
	goto aP
L:
	if aT != 0 {
		a0 = aT
		a1 = bv
		an = bz
		ao = bw
		ap = bx
		goto Q
	}
	dh = 2
	di = k << (uint(dh) % 32)
	dj = l << (uint(dh) % 32)
	dk = dj + G
	dl = r + dk
	al = as + dj
	h = dk
	D = di + dl
	I = di
	am = dl
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, D, c, ar, d, al, k, j, p)
	a = m.M
	b = m.StepsLeft
	dm = 1
	gz = m.G1
	if gz == dm {
		J = j
		K = p
		L = al
		N = l
		O = c
		P = k
		Q = h
		R = D
		S = r
		T = I
		U = A
		V = B
		W = C
		X = am
		Y = dm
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
	bA = 0
	if uint32(c) <= uint32(c) {
		goto aQ
	}
	bB = D
	E = h
aR:
	cI = base.I64_extend_i32_u(bA)
	if c == 0 {
		bd = cI
		goto k
	}
	if c != 1 {
		goto aS
	}
	do = bA
	eP = cI
aT:
	bF = do << 2
	id = int64(*(*uint32)(unsafe.Add(a, uint32(bF+E))))
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(bB+bF))))
	eQ = id + (eP + ie)
	*(*uint32)(unsafe.Add(a, uint32(h+bF))) = uint32(eQ)
	bd = int64(uint64(eQ) >> 32)
k:
	if uint32(c) < uint32(c) {
		goto aU
	}
	eU = bd
aV:
	if uint32(c) < uint32(c) {
		goto aW
	}
b:
	dZ = al
	b6 = h
	b7 = D
	b8 = I
	b9 = am
	goto X
aQ:
	bB = h
	E = D
	goto aR
aS:
	aU = bB
	aV = h
	aW = E
	dn = bA
	eL = cI
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	ia = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	eM = h9 + (eL + ia)
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(eM)
	bC = 4
	ib = int64(*(*uint32)(unsafe.Add(a, uint32(aW+bC))))
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(aU+bC))))
	eN = 32
	eO = ib + (ic + int64(uint64(eM)>>(uint(eN)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+bC))) = uint32(eO)
	cJ = int64(uint64(eO) >> (uint(eN) % 64))
	bD = 8
	bE = dn + 2
	if c&-2 != bE {
		aU = aU + bD
		aV = aV + bD
		aW = aW + bD
		dn = bE
		eL = cJ
		goto aX
	}
	if c&1 == 0 {
		bd = cJ
		goto k
	}
	do = bE
	eP = cJ
	goto aT
e:
	if base.B2i32(h == E)&base.B2i32(c == c) != 0 {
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
	dE = (c - aZ) << 2
	if dE == 0 {
		goto b
	}
	base.MemoryFill(m, h+aZ<<2, int32(0), dE)
	goto b
aU:
	dp = c << 2
	bG = E + dp
	bH = h + dp
	bI = c
	eR = bd
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eR == 0 {
		s = bI
		goto e
	}
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(bG))))
	eS = ig + 1
	*(*uint32)(unsafe.Add(a, uint32(bH))) = uint32(eS)
	dq = 4
	eT = int64(uint64(eS) >> 32)
	dr = bI + 1
	if c != dr {
		bG = bG + dq
		bH = bH + dq
		bI = dr
		eR = eT
		goto a0
	}
	eU = eT
	goto aV
aW:
	if eU == 0 {
		s = c
		goto e
	}
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = ds
	dt = c + ds
	if dt != c {
		s = dt
		goto e
	}
	goto b
aY:
	bJ = (c - s) & 3
	if bJ != 0 {
		goto a1
	}
	bM = s
a2:
	if uint32(s-c) <= 4294967292 {
		goto a3
	}
a4:
	aZ = c
	goto aZ
a1:
	du = s << 2
	dv = bJ
	bK = E + du
	bL = h + du
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = gB
	dw = 4
	dx = dv - 1
	if dx != 0 {
		dv = dx
		bK = bK + dw
		bL = bL + dw
		goto a5
	}
	bM = bJ + s
	goto a2
a3:
	dy = bM << 2
	bN = h
	dz = c - bM
	bO = E
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = bN + dy
	aY = dy + bO
	gC = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = gC
	bP = 4
	gD = *(*int32)(unsafe.Add(a, uint32(aY+bP)))
	*(*int32)(unsafe.Add(a, uint32(aX+bP))) = gD
	dA = 8
	gE = *(*int32)(unsafe.Add(a, uint32(aY+dA)))
	*(*int32)(unsafe.Add(a, uint32(aX+dA))) = gE
	dB = 12
	gF = *(*int32)(unsafe.Add(a, uint32(aY+dB)))
	*(*int32)(unsafe.Add(a, uint32(aX+dB))) = gF
	dC = 16
	dD = dz - bP
	if dD != 0 {
		bN = bN + dC
		dz = dD
		bO = bO + dC
		goto a6
	}
	goto a4
R:
	if uint32(p) < uint32(d) {
		cs = j
		bb = p
		ct = a0
		cu = l
		cv = c
		cw = k
		cx = a1
		cy = an
		cz = r
		cA = ao
		cB = A
		cC = B
		cD = C
		cE = ap
		goto ag
	}
	if C == 0 {
		er = j
		es = p
		et = a0
		eu = l
		ev = c
		ew = k
		ex = a1
		ey = an
		ez = r
		eA = ao
		eB = A
		eC = B
		eD = C
		eE = ap
		goto am
	}
	dF = l << 2
	dG = dF + G
	if d == 0 {
		goto l
	}
	if r == 0 {
		goto l
	}
	base.MemoryCopy(m, j, dG, r)
l:
	a2 = as + dF
	i = dG
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, i, c, ar, d, a2, k, B, A)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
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
		U = A
		V = B
		W = C
		X = ap
		Y = 2
		goto a
	}
	goto U
V:
	bQ = 0
	if uint32(c) <= uint32(d) {
		goto a7
	}
	q = c
	bR = j
	t = d
	F = i
a8:
	cK = base.I64_extend_i32_u(bQ)
	if t == 0 {
		be = cK
		goto m
	}
	if t != 1 {
		goto a9
	}
	dI = bQ
	eZ = cK
ba:
	bV = dI << 2
	il = int64(*(*uint32)(unsafe.Add(a, uint32(bV+F))))
	im = int64(*(*uint32)(unsafe.Add(a, uint32(bR+bV))))
	e0 = il + (eZ + im)
	*(*uint32)(unsafe.Add(a, uint32(i+bV))) = uint32(e0)
	be = int64(uint64(e0) >> 32)
m:
	if uint32(t) < uint32(q) {
		goto bb
	}
	aq = t
	e4 = be
bc:
	if uint32(aq) < uint32(c) {
		goto bd
	}
c:
	goto W
a7:
	q = d
	bR = i
	t = c
	F = j
	goto a8
a9:
	a3 = bR
	a4 = i
	a5 = F
	dH = bQ
	eV = cK
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(a3))))
	eW = ih + (eV + ii)
	*(*uint32)(unsafe.Add(a, uint32(a4))) = uint32(eW)
	bS = 4
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(a5+bS))))
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(a3+bS))))
	eX = 32
	eY = ij + (ik + int64(uint64(eW)>>(uint(eX)%64)))
	*(*uint32)(unsafe.Add(a, uint32(a4+bS))) = uint32(eY)
	cL = int64(uint64(eY) >> (uint(eX) % 64))
	bT = 8
	bU = dH + 2
	if t&-2 != bU {
		a3 = a3 + bT
		a4 = a4 + bT
		a5 = a5 + bT
		dH = bU
		eV = cL
		goto be
	}
	if t&1 == 0 {
		be = cL
		goto m
	}
	dI = bU
	eZ = cL
	goto ba
f:
	if base.B2i32(i == F)&base.B2i32(c == q) != 0 {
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
	dY = (c - a8) << 2
	if dY == 0 {
		goto c
	}
	base.MemoryFill(m, i+a8<<2, int32(0), dY)
	goto c
bb:
	dJ = t << 2
	bW = F + dJ
	bX = i + dJ
	bY = t
	e1 = be
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 0 {
		u = bY
		goto f
	}
	in = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	e2 = in + 1
	*(*uint32)(unsafe.Add(a, uint32(bX))) = uint32(e2)
	dK = 4
	e3 = int64(uint64(e2) >> 32)
	dL = bY + 1
	if q != dL {
		bW = bW + dK
		bX = bX + dK
		bY = dL
		e1 = e3
		goto bh
	}
	aq = q
	e4 = e3
	goto bc
bd:
	if e4 == 0 {
		u = aq
		goto f
	}
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(i+aq<<2))) = dM
	dN = aq + dM
	if dN != c {
		u = dN
		goto f
	}
	goto c
bf:
	bZ = (q - u) & 3
	if bZ != 0 {
		goto bi
	}
	b2 = u
bj:
	if uint32(u-q) <= 4294967292 {
		goto bk
	}
bl:
	a8 = q
	goto bg
bi:
	dO = u << 2
	dP = bZ
	b0 = F + dO
	b1 = i + dO
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = gK
	dQ = 4
	dR = dP - 1
	if dR != 0 {
		dP = dR
		b0 = b0 + dQ
		b1 = b1 + dQ
		goto bm
	}
	b2 = bZ + u
	goto bj
bk:
	dS = b2 << 2
	b3 = i
	dT = q - b2
	b4 = F
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = b3 + dS
	a7 = dS + b4
	gL = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = gL
	b5 = 4
	gM = *(*int32)(unsafe.Add(a, uint32(a7+b5)))
	*(*int32)(unsafe.Add(a, uint32(a6+b5))) = gM
	dU = 8
	gN = *(*int32)(unsafe.Add(a, uint32(a7+dU)))
	*(*int32)(unsafe.Add(a, uint32(a6+dU))) = gN
	dV = 12
	gO = *(*int32)(unsafe.Add(a, uint32(a7+dV)))
	*(*int32)(unsafe.Add(a, uint32(a6+dV))) = gO
	dW = 16
	dX = dT - b5
	if dX != 0 {
		b3 = b3 + dW
		dT = dX
		b4 = b4 + dW
		goto bn
	}
	goto bl
Y:
	a9 = l + k
	d0 = base.B2i32(uint32(a9) < uint32(n))
	if uint32(a9) < uint32(n) {
		da = d0
		l = a9
		db = c
		dc = k
		bv = b6
		dd = b7
		bw = b8
		bx = b9
		goto I
	}
	d1 = d0
	d2 = a9
	goto Z
ab:
	ef = d + n
	if ef == v {
		goto n
	}
	eg = (v - ef) << 2
	if eg == 0 {
		goto n
	}
	eh = 2
	base.MemoryFill(m, d<<(uint(eh)%32)+G+n<<(uint(eh)%32), int32(0), eg)
n:
	gR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gR != 0 {
		goto bo
	}
bp:
	m.G0 = o + 16
	m.StepsLeft = b
	return
bo:
	ca = o + 12
	gS = *(*int32)(unsafe.Add(a, uint32(ca)))
	if gS == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ca)))
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(ca))) = ej
	if ei == ej {
		goto o
	}
	ek = ei + 4
	gT = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(ek))) = 0
	m.StepsLeft = b - 1
	Fn4609(m, gT)
	a = m.M
	b = m.StepsLeft
o:
	goto bp
ad:
	el = 0
	gV = m.G1
	if gV == 2 {
		goto bq
	}
	cp = d
	en = el
br:
	g2 = m.G1
	if g2 == 2 {
		goto bs
	}
	eo = el
bt:
	g9 = m.G1
	if g9 == 0 {
		goto bu
	}
	cq = cp
	cr = en
bv:
	hc = m.G1
	ep = 0
	if base.B2i32(hc == ep)|base.B2i32(eo == ep) != 0 {
		goto bw
	}
bx:
	he = m.G1
	if he == 0 {
		goto by
	}
bz:
	ho = m.G1
	if ho == 1 {
		J = cb
		K = cc
		L = cd
		N = ce
		O = cf
		P = cg
		Q = ch
		R = ci
		S = cj
		T = ck
		U = cl
		V = cm
		W = cn
		X = co
		Y = 3
		goto a
	}
	goto ae
bq:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(em)))
	g1 = *(*int32)(unsafe.Add(a, uint32(em)+4))
	cp = g0
	en = g1
	goto br
bA:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cq
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = cr
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 8
	goto bz
bs:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	eo = g8
	goto bt
bu:
	ha = m.G0
	ba = ha - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = cp
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 4
	hb = *(*int32)(unsafe.Add(a, _consts[34]))
	cq = hb
	cr = ba
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3987(m, cq, 16958565, cr)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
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
	m.StepsLeft = b - 1
	Fn4007(m, 16890838, o)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		J = cs
		K = bb
		L = ct
		N = cu
		O = cv
		P = cw
		Q = cx
		R = cy
		S = cz
		T = cA
		U = cB
		V = cC
		W = cD
		X = cE
		Y = 4
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eF = 0
	hv = m.G1
	if hv == 2 {
		goto bB
	}
	cF = 4
	eH = eF
bC:
	hC = m.G1
	if hC == 2 {
		goto bD
	}
	eI = eF
bE:
	hJ = m.G1
	if hJ == 0 {
		goto bF
	}
	cG = cF
	cH = eH
bG:
	hM = m.G1
	eJ = 0
	if base.B2i32(hM == eJ)|base.B2i32(eI == eJ) != 0 {
		goto bH
	}
bI:
	hO = m.G1
	if hO == 0 {
		goto bJ
	}
bK:
	hY = m.G1
	if hY == 1 {
		J = er
		K = es
		L = et
		N = eu
		O = ev
		P = ew
		Q = ex
		R = ey
		S = ez
		T = eA
		U = eB
		V = eC
		W = eD
		X = eE
		Y = 5
		goto a
	}
	goto ao
bB:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 8
	hz = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(eG)))
	hB = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	cF = hA
	eH = hB
	goto bC
bL:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cG
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = cH
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 8
	goto bK
bD:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	eI = hI
	goto bE
bF:
	hK = m.G0
	bc = hK - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = cF
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = d
	hL = *(*int32)(unsafe.Add(a, _consts[34]))
	cG = hL
	cH = bc
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3987(m, cG, 16958565, cH)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto bL
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bN, bO, bP, bQ, bR, e, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var c, r, Q, R, aF, aG, aH, s, t, b1, b2, b3, b4, b5, b6, b7 int32
	var S, b8, b9, aI, aJ, ca, T, d, U, j, cb, V, W, X, u, cc int32
	var v, k, w, aK, aL, aM, Y, aN, aO, Z, cd, aa, ce, aP, x, cf int32
	var aQ, aR, cg, ch, l, aS, aT, ab, ci, aU, ac, cj, ad, aV, aW, aX int32
	var ck, ae, aY, aZ, a0, a1, a2, a3, a4, a5, y, f, z, A, af, ag int32
	var cl, B, C, cm, a6, D, cn, co, cp, cq, cr, E, cs, ct, cu, cv int32
	var F, ah, a7, a8, cw, cx, cy, cz, cA, cB, cC, a9, cD, cE, cF, ai int32
	var aj, cG, ba, cH, cI, bb, cJ, cK, cL, cM, cN, cO, cP, G, cQ, cR int32
	var cS, bc, cT, n, cU, bd, cV, cW, H, be, cX, cY, cZ, ak, al, am int32
	var c0, c1, I, c2, bf, c3, c4, an, ao, ap, aq, ar, as, at, au, c5 int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, av, c6, bp, bq, br, bs, aw int32
	var ax, bt, bu, c7, bv, bw, c8, bx, J, K, c9, by, da, db, bz, bA int32
	var bB, bC, bD, dc, dd, de, df, dg, dh, g, di, dj, dk int32
	var dl, bE, bF, bG, bH, o, bI, ay, L, bJ, N, bK, az, p, i, aA int64
	var O, aB, P, bL, aC, q, bM, aD, aE int64
	h = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	c = l0
	r = l1
	Q = l2
	R = l3
	bE = 0
	aF = h
	aG = h
	aH = h
	s = h
	t = h
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	S = h
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	T = Q
	d = aF
	U = aG
	j = aH
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	y = r
	f = T
	z = R
	aD = bE
	A = d
	af = U
	ag = s
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	B = y
	C = z
s:
	cm = m.G1
	a6 = 0
	if base.B2i32(cm == a6)|base.B2i32(S == a6) != 0 {
		goto t
	}
	n = A
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
	ak = B
	al = C
	am = n
w:
	c0 = m.G1
	if c0 == 0 {
		goto x
	}
	I = c
y:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(S == 1) != 0 {
		goto z
	}
A:
	c4 = m.G1
	if c4 == 0 {
		goto B
	}
	an = I
	ao = ak
	ap = f
	aq = al
	aE = aD
	ar = am
	as = af
	at = ag
	au = t
c:
	c5 = m.G1
	if c5 != 0 {
		goto C
	}
	bg = base.I32_wrap_i64(aE) | 48
	bh = -1
D:
	bi = an
	bj = ao
	bk = aq
	bl = ar
	bm = as
	bn = at
	bo = bg
	av = bh
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	bq = av
G:
	br = bi
	bs = bj
	aw = bq
	ax = bk
	bt = bl
	bu = bn
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	bx = aw
J:
	J = br
	K = bx
a:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
b:
	db = m.G1
	if db == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 44
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bS
	r = b0
	Q = bT
	R = bU
	bE = dl
	aF = bV
	aG = bW
	aH = bX
	s = bY
	t = bZ
	goto k
d:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bD
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bB
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = t
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 44
	m.StepsLeft = b
	return
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	S = b7
	goto m
n:
	b9 = m.G0
	aI = b9 + -64
	m.G0 = aI
	aJ = c + 24
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	T = Q - 1
	d = ca
	U = aJ
	j = aI
	goto o
p:
	switch T {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	if d == 0 {
		goto b
	}
	bF = 0
	V = c + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = d + W
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cc = base.B2i32(u != 10)
	if u != 10 {
		aL = u
		aM = W
		bI = bF
		Y = X
		aN = V
		goto e
	}
	an = c
	ao = X
	ap = u
	aq = W
	aE = bF
	ar = d
	as = X
	at = V
	au = cc
	goto c
f:
	if i == 0 {
		goto b
	}
	l = j - -64
	aS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aS != 10 {
		goto P
	}
	if uint64(i) < 100 {
		goto Q
	}
	aU = l
	P = i
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = aU - 2
	bL = 100
	aC = base.I64_div_u_s(P, bL)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(P-aC*bL)<<1)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(cj)
	if 9999 < uint64(P) {
		aU = ac
		P = aC
		goto R
	}
	ad = ac
	q = aC
S:
	if 10 <= uint64(q) {
		goto T
	}
	ae = -1
	aY = s
	aZ = base.I32_wrap_i64(q) | 48
U:
	a0 = ad + ae
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(aZ)
	a1 = a0
	bM = q
	a2 = ae
	a3 = aY
V:
	a4 = l - a1
	a5 = R + a4
	y = a5
	f = a4
	z = base.B2i32(2147483647 <= uint32(a5))
	aD = bM
	A = l
	af = a2
	ag = a3
	goto q
W:
	if uint64(o) < 100 {
		goto X
	}
	aa = k + d - 2
	N = o
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 100
	az = base.I64_div_u_s(N, bK)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N-az*bK)<<1)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(ce)
	aP = aa - 2
	if 9999 < uint64(N) {
		aa = aP
		N = az
		goto Y
	}
	p = az
	x = aP + 2
Z:
	cf = base.B2i32(uint64(p) < 10)
	if uint64(p) < 10 {
		an = c
		ao = w
		ap = cf
		aq = k
		aE = p
		ar = d
		as = x
		at = v
		au = t
		goto c
	}
	aQ = 1
	aR = base.I32_wrap_i64(p) << (uint(aQ) % 32)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(x-aQ))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[47]))))
	bi = c
	bj = w
	bk = k
	bl = d
	bm = x
	bn = v
	bo = ch
	av = -2
	goto E
e:
	ay = base.I64_extend_i32_u(aL)
	aO = Y
	L = bI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aO - 1
	bJ = base.I64_div_u_s(L, ay)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(L-bJ*ay))+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cd)
	if uint64(ay) <= uint64(L) {
		aO = Z
		L = bJ
		goto aa
	}
	br = c
	bs = Y
	aw = Z
	ax = aM
	bt = d
	bu = aN
	goto H
g:
	v = c + 16
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	w = d + k
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aK == 10 {
		goto W
	}
	aL = aK
	aM = k
	bI = o
	Y = w
	aN = v
	goto e
O:
	bH = *(*int64)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		i = bH
		goto f
	}
	o = bH
	goto g
N:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	if d != 0 {
		o = bG
		goto g
	}
	i = bG
	goto f
X:
	p = o
	x = w
	goto Z
P:
	aA = base.I64_extend_i32_u(aS)
	aT = l
	O = i
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aT - 1
	aB = base.I64_div_u_s(O, aA)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O-aB*aA))+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ci)
	if uint64(aA) <= uint64(O) {
		aT = ab
		O = aB
		goto ab
	}
	a1 = ab
	bM = aB
	a2 = U
	a3 = s
	goto V
Q:
	ad = l
	q = i
	goto S
T:
	aV = 1
	aW = base.I32_wrap_i64(q) << (uint(aV) % 32)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(ad-aV))) = uint8(aX)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[47]))))
	ae = -2
	aY = aX
	aZ = ck
	goto U
r:
	if z != 0 {
		ak = y
		al = z
		am = A
		goto w
	}
	B = y + 1
	C = c + 20
	goto s
t:
	D = 0
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	F = D
	ah = B
	a7 = D
	a8 = D
ad:
	cw = m.G1
	if cw == 2 {
		goto ae
	}
	a9 = D
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	ai = a7
	aj = a8
ah:
	cG = m.G1
	ba = 0
	if base.B2i32(cG == ba)|base.B2i32(a9 == ba) != 0 {
		goto ai
	}
	bb = F
aj:
	cJ = m.G1
	if cJ == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		bz = c
		bA = B
		bB = C
		bC = A
		bD = 0
		goto d
	}
	n = bc
	goto u
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = cs
	ah = ct
	a7 = cv
	a8 = cu
	goto ad
al:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ai
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	bc = 0
	goto h
ae:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a9 = cC
	goto af
ag:
	cE = *(*int32)(unsafe.Add(a, _consts[50]))
	cF = *(*int32)(unsafe.Add(a, _consts[20]))
	ai = cF
	aj = cE
	goto ah
ai:
	m.StepsLeft = b - 1
	cH = Fn7521(m, ai, F, ah, aj)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto al
	}
	bb = cH
	goto aj
ak:
	bc = bb
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	bd = n + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cV&32 != 0 {
		goto am
	}
	H = bd
an:
	be = c + 24
	*(*int32)(unsafe.Add(a, uint32(be))) = H
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if cX != 0 {
		goto ao
	}
ap:
	if f == 0 {
		J = c
		K = f
		goto a
	}
	if f == 0 {
		J = c
		K = f
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	base.MemoryCopy(m, cZ, j+(64-f), f)
	J = c
	K = f
	goto a
am:
	cW = *(*int32)(unsafe.Add(a, uint32(bd)))
	H = cW
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(be))) = H + 1
	cY = 45
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cY)
	goto ap
x:
	c1 = *(*int32)(unsafe.Add(a, _consts[34]))
	I = c1
	goto y
z:
	m.StepsLeft = b - 1
	Fn3987(m, I, 16830553, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	c3 = m.G1
	if c3 == bf {
		bz = I
		bA = ak
		bB = al
		bC = am
		bD = bf
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bg = au
	bh = ap
	goto D
F:
	bp = av + bm
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(bo)
	bq = bp
	goto G
I:
	bv = bs - aw
	if ax == bv {
		goto i
	}
	bw = ax - bv
	if bw == 0 {
		goto i
	}
	base.MemoryFill(m, bt, int32(48), bw)
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	bx = c8
	goto J
K:
	by = J + 24
	da = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = K + da
	goto b
L:
	m.G0 = j - -64
	goto M
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a2, a3, a4, a5, a6, i, a7, a8, a9, ba, bb, bc, bd, D, j int32
	var e, am, an, E, F, be, bf, bg, bh, bi, bj, bk, k, bl, bm, bn int32
	var W, u, bo, bp, G, bq, br, ao, X, bs, bt, bu, bv, bw, ap, bx int32
	var by, aq, ar, bz, bA, bB, bC, bD, bE, bF, as, bG, bH, at, bI, H int32
	var I, bJ, bK, au, J, bL, av, bM, bN, aw, Y, bO, bP, bQ, bR, bS int32
	var bT, bU, ax, bV, bW, bX, ay, bY, f, bZ, b0, az, Z, aa, ab, b1 int32
	var b2, aA, b3, aB, ac, K, b4, aC, b5, aD, aE, b6, g, v, n, o int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, L, cg, ch, ci, cj, ck, cl int32
	var cm, cn, aF, aG, co, cp, aH, cq, cr, cs, ct, cu, cv, aI, cw, cx int32
	var cy, cz, cA, aJ, cB, w, cC, cD, cE, cF, cG, cH, cI, cJ, N, cK int32
	var cL, cM, cN, h, aK, aL, c, cO, cP, cQ, cR, cS, cT, cU, x, cV int32
	var aM, y, O, cW, aN, aO, z, cX, cY, aP, cZ, c0, c1, ad, c2, c3 int32
	var A, aQ, aR, c4, c5, aS, ae, af, c6, aT, c7, c8, aU, c9, aV, ag int32
	var B, P, da, ah, ai, db, dc, aj, dd, aW, ak, Q, al, de, df, dg int32
	var dh, di, dj, C, aX, R, aY, S, T, U, dk, dl, dm, dn, do, dp int32
	var V, dq, dr, ds, dt, du, aZ, dv, dw, dx, a0, a1, dy, p, q, r int32
	var s, t, dz, dA, dB, dC, dD, dE, l, dF, dG, dH int32
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto m
	}
	D = l0
	j = l1
	e = l2
	am = d
	an = d
	E = d
	F = d
n:
	be = m.G1
	if be == 2 {
		goto o
	}
	k = d
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	W = am
	u = an
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	G = W
t:
	bq = m.G1
	if bq|G == 0 {
		ac = u
		K = e + 16
		goto e
	}
	br = m.G1
	ao = 0
	if base.B2i32(br == ao)|base.B2i32(k == ao) != 0 {
		goto u
	}
	f = G
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	ab = u
x:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	aB = f
z:
	ac = ab
	K = aB
e:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
	g = K
	v = ac
	n = E
	o = F
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	w = v
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
J:
	du = m.G1
	if du == 0 {
		goto K
	}
	aZ = w
L:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(k == 5) != 0 {
		goto M
	}
N:
	dx = m.G1
	if dx != 0 {
		goto O
	}
	a0 = 2
P:
	a1 = a0
Q:
	dy = m.G1
	if dy == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = a7
	j = bd
	e = a8
	am = a9
	an = ba
	E = bb
	F = bc
	goto n
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = t
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = s
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 28
	m.StepsLeft = b
	return 0
o:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	k = bk
	goto p
q:
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	W = 0
	u = base.B2i32(bn&15 != 11)
	goto r
s:
	if u != 0 {
		a1 = W
		goto Q
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	G = base.B2i32(bp&64 == 0)
	goto t
u:
	X = 0
	bs = m.G1
	if bs == 2 {
		goto S
	}
	aq = X
	ar = X
T:
	bz = m.G1
	if bz == 2 {
		goto U
	}
	as = X
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	H = aq
	I = ar
X:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	J = H
Z:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(as == av) != 0 {
		goto aa
	}
	aw = J
ab:
	Y = aw
f:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bY = m.G1
	if bY == 1 {
		p = G
		q = u
		r = E
		s = F
		t = 0
		goto a
	}
	f = ay
	goto v
S:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	by = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = bx
	ar = by
	goto T
ad:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = J
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = I
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	ay = 0
	goto g
U:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	as = bF
	goto V
W:
	bH = m.G0
	at = bH - 16
	m.G0 = at
	bI = *(*int32)(unsafe.Add(a, _consts[51]))
	H = bI
	I = at
	goto X
Y:
	if H == 0 {
		goto ae
	}
	bK = *(*int32)(unsafe.Add(a, _consts[52]))
	if bK == 0 {
		Y = H
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = au
	J = au
	goto Z
ae:
	Y = 18707968
	goto f
aa:
	m.StepsLeft = b - 1
	bM = Fn8859(m, J)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ad
	}
	aw = bM
	goto ab
ac:
	m.G0 = I + 16
	ay = Y
	goto g
w:
	b0 = base.B2i32(f == 0)
	if f == 0 {
		aa = b0
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if az != 0 {
		aa = az
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if Z != 0 {
		aa = Z
		goto c
	}
	ac = Z
	K = e + 16
	goto e
c:
	ab = aa
	goto x
y:
	m.StepsLeft = b - 1
	b2 = Fn3386(m, e, f)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b3 = m.G1
	if b3 == aA {
		p = f
		q = ab
		r = E
		s = F
		t = aA
		goto a
	}
	aB = b2
	goto z
A:
	aC = 8
	b5 = *(*int32)(unsafe.Add(a, uint32(j+aC)))
	aD = b5 + aC
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	b6 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	g = b6
	v = aD
	n = aE
	o = base.B2i32(aE == 0)
	goto B
C:
	if o != 0 {
		aZ = v
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto D
E:
	b9 = m.G1
	if b9 == 2 {
		goto af
	}
	L = j
ag:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ah
	}
	aF = 0
ai:
	if base.B2i32(cg == 0)|base.B2i32(aF == 0) != 0 {
		goto aj
	}
	aH = L
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cB = m.G1
	if cB == 1 {
		p = g
		q = v
		r = n
		s = o
		t = 2
		goto a
	}
	w = aJ
	goto F
af:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	L = cf
	goto ag
am:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aI
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = L
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aI
	aJ = 0
	goto h
ah:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aF = cn
	goto ai
aj:
	aG = 0
	m.StepsLeft = b - 1
	co = Fn8664(m, L, aG)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto am
	}
	aH = co
	goto ak
al:
	aJ = aH
	goto h
G:
	m.StepsLeft = b - 1
	Fn8673(m, e, g, D, w)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = g
		q = w
		r = n
		s = o
		t = 3
		goto a
	}
	goto H
I:
	cF = m.G1
	if cF == 2 {
		goto an
	}
	h = n
	aK = d
	aL = d
	c = j
ao:
	cO = m.G1
	if cO == 2 {
		goto ap
	}
	x = d
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	y = aK
	O = aL
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	z = O
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
aw:
	cY = m.G1
	aP = 0
	if base.B2i32(cY == aP)|base.B2i32(x == aP) != 0 {
		goto ax
	}
ay:
	c0 = m.G1
	if c0 == 0 {
		goto az
	}
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
aC:
	ad = z
i:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	ae = y
	af = ad
aE:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(x == 1) != 0 {
		goto aF
	}
aG:
	c8 = m.G1
	if c8 == 0 {
		goto aH
	}
	B = ae
	P = af
aI:
	da = m.G1
	if da == 0 {
		goto aJ
	}
	ai = P
aK:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(x == 2) != 0 {
		goto aL
	}
aM:
	aj = ai
j:
	dd = m.G1
	if dd == 0 {
		goto aN
	}
	Q = B
	al = aj
aO:
	de = m.G1
	if de == 0 {
		goto aP
	}
aQ:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(x == 3) != 0 {
		goto aR
	}
d:
	dh = m.G1
	if dh == 0 {
		goto aS
	}
k:
	dt = m.G1
	if dt == 1 {
		p = g
		q = w
		r = n
		s = o
		t = 4
		goto a
	}
	goto J
an:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 16
	cJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h = cL
	aK = cN
	aL = cM
	c = cK
	goto ao
b:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = U
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = S
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto k
ap:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	x = cU
	goto aq
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = aM
	O = base.B2i32(aM == 0)
	goto as
at:
	if O != 0 {
		ad = O
		goto i
	}
	aN = y + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO - 1
	z = aO
	goto au
av:
	switch z {
	case 0:
	case 1:
		goto aA
	default:
		ad = z
		goto i
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4011(m, 16908672, 1026, 16872750, 16951407)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		S = y
		T = z
		U = 0
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn4609(m, y)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aQ = A + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + 1
	if c3&2097152 != 0 {
		goto l
	}
	if aR == 0 {
		goto l
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	c5 = c4 | 64
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(c5)
l:
	aS = c + 8
	*(*int32)(unsafe.Add(a, uint32(aS))) = A
	ae = A
	af = aS
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn8686(m, c)
	a = m.M
	b = m.StepsLeft
	aT = 1
	c7 = m.G1
	if c7 == aT {
		S = ae
		T = af
		U = aT
		goto b
	}
	goto aG
aH:
	aU = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(h+aU)))
	*(*int32)(unsafe.Add(a, uint32(c+aU))) = c9
	aV = 16
	ag = *(*int32)(unsafe.Add(a, uint32(h+aV)))
	*(*int32)(unsafe.Add(a, uint32(c+aV))) = ag
	B = ag
	P = base.B2i32(ag == 0)
	goto aI
aJ:
	if P != 0 {
		aj = P
		goto j
	}
	ah = B & 3
	if ah != 0 {
		aj = ah
		goto j
	}
	ai = ah
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4461(m, c, B)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		S = B
		T = ai
		U = 2
		goto b
	}
	goto aM
aN:
	aW = 4
	ak = *(*int32)(unsafe.Add(a, uint32(h+aW)))
	*(*int32)(unsafe.Add(a, uint32(c+aW))) = ak
	Q = ak
	al = base.B2i32(ak == 0)
	goto aO
aP:
	if al != 0 {
		goto d
	}
	if Q&3 != 0 {
		goto d
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4461(m, c, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		S = Q
		T = al
		U = 3
		goto b
	}
	goto d
aS:
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	C = dj
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = di&3932160 | C&-3932161
	if C != aX {
		goto aU
	}
aV:
	goto k
aU:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == C {
		goto aW
	}
	aY = R
aX:
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if C != R {
		C = R
		goto aT
	}
	goto aV
aW:
	aY = aX
	goto aX
K:
	m.StepsLeft = b
	return 0
M:
	m.StepsLeft = b - 1
	Fn8673(m, e, g, D, j)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		p = g
		q = aZ
		r = n
		s = o
		t = 5
		goto a
	}
	goto N
O:
	a0 = g
	goto P
R:
	m.StepsLeft = b
	return a1
}
func Fn4099(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cK, cL, cM, cN, cO, x, cP, cQ, cR, cS, cT, l, y, bb, bc int32
	var o, cU, cV, cW, cX, cY, cZ, c0, d, c1, c2, bd, c3, be, bf, bg int32
	var bh, c4, as, c5, z, e, c6, c7, O, c8, bi, r, c9, da, db, dc int32
	var dd, P, de, df, dg, dh, s, bj, bk, bl, di, dj, dk, dl, dm, dn int32
	var do, bm, dp, dq, at, Q, dr, ds, bn, bo, bp, bq, R, au, av, br int32
	var dt, S, du, dv, bs, A, T, dw, bt, dx, bu, dy, dz, aw, dA, bv int32
	var dB, dC, dD, bw, ax, dE, dF, dG, dH, dI, dJ, dK, U, dL, dM, dN int32
	var bx, dO, B, dP, dQ, t, by, dR, V, dS, dT, dU, dV, dW, ay, dX int32
	var dY, dZ, W, az, bz, d0, d1, d2, d3, d4, d5, d6, bA, d7, d8, aA int32
	var d9, bB, bC, ea, eb, bD, ec, ed, ee, ef, eg, eh, ei, aB, ej, ek int32
	var el, bE, bF, em, aC, en, X, eo, bG, ep, eq, er, es, et, bH, eu int32
	var ev, C, bI, ew, ex, ey, ez, eA, eB, eC, bJ, eD, eE, aD, eF, bK int32
	var eG, eH, bL, eI, eJ, eK, eL, eM, eN, eO, bM, eP, eQ, eR, bN, eS int32
	var u, eT, bO, Y, D, eU, Z, eV, bP, eW, eX, eY, eZ, e0, aa, e1 int32
	var e2, e3, e4, aE, aF, E, bQ, e5, e6, e7, e8, e9, fa, fb, bR, fc int32
	var fd, aG, aH, fe, bS, ff, fg, bT, fh, fi, fj, fk, fl, fm, fn, ab int32
	var fo, fp, fq, bU, fr, bV, aI, fs, ft, fu, bW, aJ, c, k, fv, fw int32
	var fx, bX, fy, fz, bY, bZ, fA, b0, ac, aK, fB, fC, fD, fE, fF, fG int32
	var b1, fH, fI, ad, aL, fJ, fK, fL, fM, fN, fO, fP, fQ, b2, fR, fS int32
	var b3, fT, fU, fV, fW, fX, fY, fZ, b4, f0, f1, f2, b5, f3, p, f4 int32
	var ae, f5, aM, f6, b6, b7, F, G, f7, f8, f9, ga, b8, aN, gb, af int32
	var gc, aO, gd, ge, gf, gg, gh, b9, gi, gj, ag, ca, gk, gl, gm, gn int32
	var gp, gq, gr, cb, gs, cc, q, cd, gt, gu, gv, ce, gw, gx, aP, gy int32
	var cf, gz, gA, gB, gC, gD, gE, gF, cg, gG, gH, gI, ch, gJ, H, gK int32
	var ci, cj, ah, I, gL, gM, gN, aQ, gO, J, aR, gP, ck, gQ, gR, aS int32
	var gS, aT, gT, gU, gV, gW, gX, aU, gY, gZ, g0, aV, n, cl, g1, g2 int32
	var g3, g4, g5, g6, g7, aW, g8, g9, aX, cm, ai, ha, hb, hc, cn, hd int32
	var he, aY, hf, aj, hg, hh, co, hi, cp, hj, cq, cr, hk, hl, hm, hn int32
	var ho, hp, aZ, hq, hr, hs, cs, ht, ct, hu, cu, ak, K, hv, al, hw int32
	var cv, hx, hy, hz, hA, hB, am, hC, hD, hE, hF, a0, a1, L, cw, hG int32
	var hH, hI, hJ, hK, hL, hM, cx, hN, hO, a2, a3, hP, cy, hQ, hR, cz int32
	var hS, hT, hU, hV, hW, hX, hY, an, hZ, h0, h1, cA, h2, cB, a4, h3 int32
	var h4, h5, cC, cD, cE, h6, h7, ao, v, h8, cF, h9, ia, ap, ib, ic int32
	var aq, id, a5, ar, ie, ig, a6, a7, a8, a9, ih, cG, cH, cI, cJ, ii int32
	var ij, ba, ik, il, im, f, g, h, i, j, in, io, ip, iq, ir, is int32
	var N, it, iu, iv int32
	w = 0
	cK = m.G1
	if cK == 2 {
		goto r
	}
	l = l0
	y = w
	bb = w
	bc = w
	o = w
s:
	cU = m.G1
	if cU == 2 {
		goto t
	}
	d = w
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	z = bb
	e = bc
w:
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	O = z
y:
	c8 = m.G1
	bi = 0
	if base.B2i32(c8 == bi)|base.B2i32(d == bi) != 0 {
		goto z
	}
	B = O
A:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto B
	}
	t = base.B2i32(B != 2)
C:
	if t != 0 {
		goto D
	}
	by = 1
E:
	if by != 0 {
		goto F
	}
	X = B
G:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	u = X
I:
	eT = m.G1
	if eT == 0 {
		goto J
	}
	Y = t
	D = o
K:
	eU = m.G1
	if eU == 0 {
		goto L
	}
	Z = Y
M:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	bV = Z
O:
	aI = bV
P:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	bW = aI
R:
	aJ = bW
	c = u
	k = D
S:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	bX = aJ
U:
	fy = m.G1
	if fy == 0 {
		goto V
	}
	ac = l
	aK = bX
W:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	p = ac
Y:
	f4 = m.G1
	if f4 != 0 {
		goto Z
	}
	ae = base.B2i32(p == 2)
aa:
	f5 = m.G1
	if f5 == 0 {
		goto ab
	}
	F = p
	G = ae
ac:
	f7 = m.G1
	if f7|G == 0 {
		aN = F >> 1
		goto ad
	}
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	b8 = F
af:
	aN = b8
ad:
	gb = m.G1
	if gb == 0 {
		goto ag
	}
	af = aN
ah:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	H = af
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	cj = G
al:
	ah = H
	I = cj
b:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
	aQ = ah
an:
	gO = m.G1
	if gO == 0 {
		cD = aQ
		cE = I
		goto ao
	}
	J = aQ
	aR = I
ap:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
	aS = aR
ar:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
	ct = J
at:
	hu = m.G1
	if hu == 0 {
		goto au
	}
	ak = ct
	K = aS
av:
	hv = m.G1
	if hv == 0 {
		goto aw
	}
	al = ak
ax:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
	cB = al
az:
	a4 = cB
aA:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(d == 13) != 0 {
		goto aB
	}
	cC = a4
aC:
	cD = cC
	cE = K
ao:
	h6 = m.G1
	if h6 == 0 {
		goto aD
	}
	ao = cD
	v = cE
aE:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 14) != 0 {
		goto aF
	}
	ap = ao
aG:
	ib = m.G1
	if ib == 0 {
		goto aH
	}
	ar = ap
aI:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 15) != 0 {
		goto aJ
	}
aK:
	a6 = ar
	a7 = v
	a8 = c
	a9 = k
c:
	ih = m.G1
	if ih == 0 {
		goto aL
	}
	cG = a6
	cH = a7
	cI = a8
	cJ = a9
aM:
	ii = m.G1
	if ii == 0 {
		goto aN
	}
	ba = cG
aO:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 16) != 0 {
		goto aP
	}
aQ:
	im = m.G1
	if im == 0 {
		goto aR
	}
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = cP
	y = cT
	bb = cQ
	bc = cR
	o = cS
	goto s
a:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = j
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = i
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 20
	m.StepsLeft = b
	return
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	d = c0
	goto u
v:
	c2 = m.G0
	bd = c2 - 48
	m.G0 = bd
	c3 = m.G0
	be = *(*int32)(unsafe.Add(a, _consts[53]))
	if be != 0 {
		as = be
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c3-16)+12)) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if bh == bg {
		as = bg
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	as = c4
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(as+312)))
	z = base.B2i32(c5 == 2)
	e = bd
	goto w
x:
	if z != 0 {
		a6 = l
		a7 = y
		a8 = z
		a9 = o
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if c7&2 != 0 {
		a6 = l
		a7 = y
		a8 = z
		a9 = o
		goto c
	}
	O = e + 40
	goto y
z:
	r = 0
	c9 = m.G1
	if c9 == 2 {
		goto aS
	}
	s = O
	bj = r
	bk = r
	bl = r
aT:
	di = m.G1
	if di == 2 {
		goto aU
	}
	bm = r
aV:
	dp = m.G1
	if dp == 0 {
		goto aW
	}
	bq = r
	R = bj
	au = bk
	av = bl
	br = r
aX:
	dt = m.G1
	if dt == 0 {
		goto aY
	}
	A = R
	T = av
aZ:
	dw = m.G1
	if A != 0 {
		goto a0
	}
	bt = 1
a1:
	if bt != 0 {
		goto a2
	}
	bv = A
a3:
	dB = m.G1
	if dB == 0 {
		goto a4
	}
	bw = bv
a5:
	ax = bw
e:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dO = m.G1
	if dO == 1 {
		f = l
		g = y
		h = O
		i = o
		j = 0
		goto a
	}
	B = bx
	goto A
aS:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(P)))
	df = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+12))
	s = de
	bj = dg
	bk = dh
	bl = df
	goto aT
a7:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = au
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bx = 0
	goto f
aU:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bm = do
	goto aV
aW:
	dq = m.G0
	at = dq - 16
	m.G0 = at
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = Q
	dr = *(*int32)(unsafe.Add(a, uint32(Q)))
	ds = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bn = 2
	bo = dr + ds<<(uint(bn)%32)
	bp = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bq = bo
	R = bn
	au = at
	av = bp
	br = base.B2i32(uint32(bo) <= uint32(bp))
	goto aX
aY:
	if br == 0 {
		goto a8
	}
a9:
	if s == 0 {
		ax = R
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	ax = R
	goto e
ba:
	A = base.B2i32(s == 0)
	T = S
	goto aZ
a8:
	S = av
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(S+16)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if dv&128 == 0 {
		goto ba
	}
	bs = S + 28
	if uint32(bs) < uint32(bq) {
		S = bs
		goto bb
	}
	goto a9
a0:
	bt = dw
	goto a1
a2:
	dx = m.G1
	bu = 0
	if base.B2i32(dx == bu)|base.B2i32(bm == bu) != 0 {
		goto bc
	}
	aw = A
bd:
	dA = m.G1
	if dA == 0 {
		goto be
	}
bf:
	bv = aw
	goto a3
bc:
	m.StepsLeft = b - 1
	dy = Fn9039(m, T)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a7
	}
	aw = dy
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	goto bf
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	dD = Fn5661(m, dC)
	a = m.M
	b = m.StepsLeft
	bw = dD
	goto a5
a6:
	m.G0 = au + 16
	bx = ax
	goto f
B:
	t = y
	goto C
D:
	by = dP
	goto E
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 1) != 0 {
		goto bg
	}
	aC = B
bh:
	en = m.G1
	if en == 0 {
		aJ = t
		c = aC
		k = o
		goto S
	}
	X = aC
	goto G
bg:
	V = 0
	dS = m.G1
	if dS == 2 {
		goto bi
	}
	W = V
	az = V
	bz = V
bj:
	d0 = m.G1
	if d0 == 2 {
		goto bk
	}
	bA = V
bl:
	d7 = m.G1
	if d7 == 0 {
		goto bm
	}
	aA = bz
bn:
	d9 = m.G1
	bB = 0
	if base.B2i32(d9 == bB)|base.B2i32(bA == bB) != 0 {
		goto bo
	}
	bD = W
bp:
	ec = m.G1
	if ec == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bF = 1
	em = m.G1
	if em == bF {
		f = l
		g = t
		h = B
		i = o
		j = bF
		goto a
	}
	aC = bE
	goto bh
bi:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ay)))
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	W = dX
	az = dY
	bz = dZ
	goto bj
br:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bC
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = W
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bE = 0
	goto g
bk:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bA = d6
	goto bl
bm:
	d8 = *(*int32)(unsafe.Add(a, _consts[20]))
	aA = d8
	goto bn
bo:
	bC = 0
	m.StepsLeft = b - 1
	ea = Fn7546(m, aA, W, az, bC)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto br
	}
	bD = ea
	goto bp
bq:
	bE = bD
	goto g
H:
	bG = 0
	ep = m.G1
	if ep == 2 {
		goto bs
	}
	C = X
	bI = bG
bt:
	ew = m.G1
	if ew == 2 {
		goto bu
	}
	bJ = bG
bv:
	eD = m.G1
	if eD == 0 {
		goto bw
	}
	aD = bI
bx:
	eF = m.G1
	bK = 0
	if base.B2i32(eF == bK)|base.B2i32(bJ == bK) != 0 {
		goto by
	}
	bL = C
bz:
	eI = m.G1
	if eI == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eS = m.G1
	if eS == 1 {
		f = l
		g = t
		h = X
		i = o
		j = 2
		goto a
	}
	u = bN
	goto I
bs:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bH)))
	ev = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	C = eu
	bI = ev
	goto bt
bB:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = C
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aD
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	bN = 0
	goto h
bu:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bJ = eC
	goto bv
bw:
	m.StepsLeft = b - 1
	eE = Fn6051(m, C)
	a = m.M
	b = m.StepsLeft
	aD = eE
	goto bx
by:
	m.StepsLeft = b - 1
	eG = Fn7551(m, aD, C)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bB
	}
	bL = eG
	goto bz
bA:
	bN = bL
	goto h
J:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Y = bO
	D = base.B2i32(bO == 0)
	goto K
L:
	if D != 0 {
		aI = Y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	Z = e + 32
	goto M
N:
	bP = 0
	eW = m.G1
	if eW == 2 {
		goto bC
	}
	aE = u
	aF = 16904502
	E = Z
	bQ = bP
bD:
	e5 = m.G1
	if e5 == 2 {
		goto bE
	}
	bR = bP
bF:
	fc = m.G1
	if fc == 0 {
		goto bG
	}
	aH = bQ
bH:
	fe = m.G1
	bS = 0
	if base.B2i32(fe == bS)|base.B2i32(bR == bS) != 0 {
		goto bI
	}
	bT = E
bJ:
	fh = m.G1
	if fh == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fr = m.G1
	if fr == 1 {
		f = l
		g = Z
		h = u
		i = D
		j = 3
		goto a
	}
	bV = bU
	goto O
bC:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aE = e1
	aF = e2
	E = e3
	bQ = e4
	goto bD
bL:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aH
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	bU = 0
	goto i
bE:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bR = fb
	goto bF
bG:
	fd = m.G0
	aG = fd - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = E
	aH = aG
	goto bH
bI:
	m.StepsLeft = b - 1
	ff = Fn7434(m, aE, aF, E)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bL
	}
	bT = ff
	goto bJ
bK:
	m.G0 = aH + 16
	bU = bT
	goto i
Q:
	m.StepsLeft = b - 1
	ft = Fn7559(m, u, 16992822, 2)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = l
		g = aI
		h = u
		i = D
		j = 4
		goto a
	}
	bW = ft
	goto R
T:
	m.StepsLeft = b - 1
	fw = Fn7559(m, c, 16873648, 52)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = l
		g = aJ
		h = c
		i = k
		j = 5
		goto a
	}
	bX = fw
	goto U
V:
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = 12288
	bZ = base.B2i32(fz&bY != bY)
	if bZ == 0 {
		goto bM
	}
	b0 = l
bN:
	ac = b0
	aK = bZ
	goto W
bM:
	fA = *(*int32)(unsafe.Add(a, uint32(l+20)))
	b0 = fA
	goto bN
X:
	fC = m.G1
	if fC == 2 {
		goto bO
	}
	ad = ac
	aL = 174
bP:
	fJ = m.G1
	fK = m.G1
	if fK == 2 {
		goto bQ
	}
	b2 = 0
bR:
	if base.B2i32(fJ == 0)|base.B2i32(b2 == 0) != 0 {
		goto bS
	}
	b3 = ad
bT:
	fT = m.G1
	if fT == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f3 = m.G1
	if f3 == 1 {
		f = ac
		g = aK
		h = c
		i = k
		j = 6
		goto a
	}
	p = b5
	goto Y
bO:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(b1)))
	fI = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ad = fH
	aL = fI
	goto bP
bV:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ad
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aL
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	b5 = 0
	goto j
bQ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	b2 = fQ
	goto bR
bS:
	m.StepsLeft = b - 1
	fR = Fn8479(m, ad, aL, 2)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bV
	}
	b3 = fR
	goto bT
bU:
	b5 = b3
	goto j
Z:
	ae = aK
	goto aa
ab:
	if ae != 0 {
		ah = p
		I = ae
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn3081(m, p, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aM
	f6 = base.B2i32(aM == 2)
	if aM == 2 {
		ah = p
		I = f6
		goto b
	}
	b6 = 1
	m.StepsLeft = b - 1
	b7 = Fn3081(m, p, b6)
	a = m.M
	b = m.StepsLeft
	F = b7
	G = base.B2i32(b7&b6 == 0)
	goto ac
ae:
	m.StepsLeft = b - 1
	f9 = Fn5895(m, F)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		f = F
		g = G
		h = c
		i = k
		j = 7
		goto a
	}
	b8 = f9
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aN
	af = e + 44
	goto ah
ai:
	aO = 0
	gd = m.G1
	if gd == 2 {
		goto bW
	}
	ag = af
	ca = aO
bX:
	gk = m.G1
	if gk == 2 {
		goto bY
	}
	cb = aO
bZ:
	gs = m.G1
	if gs == 0 {
		goto b0
	}
	q = ca
	cd = aO
b1:
	gt = m.G1
	if gt == 0 {
		goto b2
	}
b3:
	gv = m.G1
	ce = 0
	if base.B2i32(gv == ce)|base.B2i32(cb == ce) != 0 {
		goto b4
	}
	aP = q
b5:
	gy = m.G1
	if gy == 0 {
		goto b6
	}
b7:
	cf = aP
b8:
	gz = m.G1
	if gz == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gJ = m.G1
	if gJ == 1 {
		f = af
		g = G
		h = c
		i = k
		j = 8
		goto a
	}
	H = ch
	goto aj
bW:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(b9)))
	gj = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ag = gi
	ca = gj
	goto bX
ca:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ag
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = q
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 8
	ch = 0
	goto k
bY:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cb = gr
	goto bZ
b0:
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = cc
	cd = base.B2i32(cc == 0)
	goto b1
b2:
	if cd != 0 {
		goto l
	}
	if q&3 != 0 {
		goto l
	}
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if gu&31 == 5 {
		cf = q
		goto b8
	}
l:
	goto b3
b4:
	m.StepsLeft = b - 1
	gw = Fn6088(m, q, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto ca
	}
	aP = gw
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	goto b7
b9:
	ch = cf
	goto k
ak:
	ci = base.B2i32(H != 2)
	if H != 2 {
		J = H
		aR = ci
		goto ap
	}
	cj = ci
	goto al
am:
	m.StepsLeft = b - 1
	gM = Fn7559(m, c, 17010279, 63)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = ah
		g = I
		h = c
		i = k
		j = 9
		goto a
	}
	aQ = gM
	goto an
aq:
	ck = 1
	m.StepsLeft = b - 1
	gQ = Fn7559(m, c, 17012730, ck)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == ck {
		f = J
		g = aR
		h = c
		i = k
		j = 10
		goto a
	}
	aS = gQ
	goto ar
as:
	aT = 0
	gT = m.G1
	if gT == 2 {
		goto cb
	}
	aV = c
	n = J
	cl = aT
cc:
	g1 = m.G1
	if g1 == 2 {
		goto cd
	}
	aW = aT
ce:
	g8 = m.G1
	if g8 == 0 {
		goto cf
	}
	cm = aT
	ai = cl
cg:
	ha = m.G1
	if ha == 0 {
		goto ch
	}
ci:
	hc = m.G1
	cn = 0
	if base.B2i32(hc == cn)|base.B2i32(aW == cn) != 0 {
		goto cj
	}
	aY = n
ck:
	hf = m.G1
	if hf == 0 {
		goto cl
	}
cm:
	aj = aY
cn:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(aW == 1) != 0 {
		goto co
	}
	cp = aj
cp:
	hj = m.G1
	if hj == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ht = m.G1
	if ht == 1 {
		f = J
		g = aS
		h = c
		i = k
		j = 11
		goto a
	}
	ct = cs
	goto at
cb:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(aU)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = gY
	n = gZ
	cl = g0
	goto cc
n:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = cr
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ai
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	cs = 0
	goto m
cd:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	aW = g7
	goto ce
cf:
	g9 = m.G0
	aX = g9 - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = n
	cm = base.B2i32(n == 0)
	ai = aX
	goto cg
ch:
	if cm != 0 {
		goto o
	}
	if n&3 != 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	if hb&31 == 5 {
		aj = n
		goto cn
	}
o:
	goto ci
cj:
	m.StepsLeft = b - 1
	hd = Fn6088(m, n, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		cq = n
		cr = 0
		goto n
	}
	aY = hd
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aY
	goto cm
co:
	m.StepsLeft = b - 1
	hh = Fn7627(m, aV, aj)
	a = m.M
	b = m.StepsLeft
	co = 1
	hi = m.G1
	if hi == co {
		cq = aj
		cr = co
		goto n
	}
	cp = hh
	goto cp
cq:
	m.G0 = ai + 16
	cs = cp
	goto m
au:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ak = cu
	K = base.B2i32(cu == 0)
	goto av
aw:
	if K != 0 {
		a4 = ak
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = e + 16
	goto ax
ay:
	cv = 0
	hx = m.G1
	if hx == 2 {
		goto cr
	}
	a0 = c
	a1 = 16904502
	L = al
	cw = cv
cs:
	hG = m.G1
	if hG == 2 {
		goto ct
	}
	cx = cv
cu:
	hN = m.G1
	if hN == 0 {
		goto cv
	}
	a3 = cw
cw:
	hP = m.G1
	cy = 0
	if base.B2i32(hP == cy)|base.B2i32(cx == cy) != 0 {
		goto cx
	}
	cz = L
cy:
	hS = m.G1
	if hS == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h2 = m.G1
	if h2 == 1 {
		f = al
		g = K
		h = c
		i = k
		j = 12
		goto a
	}
	cB = cA
	goto az
cr:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 16
	hB = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(am)))
	hD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a0 = hC
	a1 = hD
	L = hE
	cw = hF
	goto cs
cA:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a3
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	cA = 0
	goto p
ct:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	cx = hM
	goto cu
cv:
	hO = m.G0
	a2 = hO - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = L
	a3 = a2
	goto cw
cx:
	m.StepsLeft = b - 1
	hQ = Fn7434(m, a0, a1, L)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cA
	}
	cz = hQ
	goto cy
cz:
	m.G0 = a3 + 16
	cA = cz
	goto p
aB:
	m.StepsLeft = b - 1
	h4 = Fn7559(m, c, 17002271, 36)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		f = a4
		g = K
		h = c
		i = k
		j = 13
		goto a
	}
	cC = h4
	goto aC
aD:
	h7 = *(*int32)(unsafe.Add(a, _consts[55]))
	ao = h7
	v = e + 44
	goto aE
aF:
	cF = 1
	m.StepsLeft = b - 1
	h9 = Fn7458(m, ao, cF, v)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == cF {
		f = ao
		g = v
		h = c
		i = k
		j = 14
		goto a
	}
	ap = h9
	goto aG
aH:
	ic = base.B2i32(ap == 0)
	if ap == 0 {
		cG = ic
		cH = v
		cI = c
		cJ = k
		goto aM
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aq == 0 {
		a5 = 2
		goto q
	}
	if aq&1 != 0 {
		a5 = aq<<8 | 14
		goto q
	}
	m.StepsLeft = b - 1
	id = Fn7939(m, aq)
	a = m.M
	b = m.StepsLeft
	a5 = id
q:
	ar = a5
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3996(m, c, ar)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		f = ar
		g = v
		h = c
		i = k
		j = 15
		goto a
	}
	goto aK
aL:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	ij = *(*int32)(unsafe.Add(a, _consts[34]))
	ba = ij
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3987(m, ba, 16906082, e)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		f = ba
		g = cH
		h = cI
		i = cJ
		j = 16
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c9, da, db, dc, dd, g, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, c, e, af, ba, bW, bb, bc, bd, bX, be, bf, dp, dq, dr int32
	var ds, dt, du, dv, h, dw, dx, bY, ag, d, dy, bZ, b0, b1, f, j int32
	var ah, ai, E, C, dz, F, aj, b2, y, ak, bg, dA, bh, bi, b3, b4 int32
	var bj, J, dB, b5, bk, dC, dD, dE, dF, dG, b6, dH, dI, b7, b8, dJ int32
	var dK, dL, dM, dN, dO, dP, b9, dQ, dR, ca, dS, al, am, dT, dU, cb int32
	var an, dV, cc, dW, dX, cd, bl, dY, dZ, d0, d1, d2, d3, d4, ce, d5 int32
	var d6, d7, cf, d8, z, d9, ea, cg, eb, ch, K, ao, ec, ap, ed, ee int32
	var aq, S, T, ef, eg, ci, eh, ar, ei, cj, ej, ck, cl, L, as, at int32
	var au, cm, ek, cn, G, H, k, l, av, el, em, aw, en, eo, ax, ep int32
	var ay, eq, er, es, et, eu, az, ev, ew, ex, ey, aA, co, cp, cq, ez int32
	var eA, eB, eC, eD, eE, eF, bm, eG, eH, bn, aB, aC, bo, eI, cr, eJ int32
	var eK, aD, eL, eM, cs, ct, eN, eO, cu, eP, cv, cw, eQ, cx, cy, eR int32
	var eS, eT, eU, eV, eW, aE, eX, eY, eZ, cz, e0, aF, e1, e2, aG, e3 int32
	var e4, e5, e6, e7, U, e8, e9, fa, fb, fc, V, N, cA, cB, bp, fd int32
	var fe, ff, fg, fh, fi, fj, aH, fk, fl, cC, fm, fn, bq, D, fo, aI int32
	var fp, cD, fq, fr, aJ, fs, ft, aK, fu, fv, cE, fw, br, fx, fy, fz int32
	var bs, bt, bu, fA, cF, fB, fC, fD, bv, bw, bx, by, bz, fE, fF, fG int32
	var fH, fI, fJ, W, fK, fL, fM, fN, aL, fO, cG, bA, bB, bC, fP, fQ int32
	var fR, bD, fS, O, I, cH, cI, aM, bE, X, fT, bF, fU, A, aN, fV int32
	var bG, bH, cJ, cK, bI, P, fW, bJ, fX, fY, fZ, f0, f1, cL, f2, f3 int32
	var cM, cN, f4, f5, f6, f7, f8, f9, ga, cO, gb, gc, cP, gd, aO, aP int32
	var ge, gf, cQ, aQ, gg, cR, gh, gi, cS, bK, gj, gk, gl, gm, gn, gp int32
	var gq, cT, gr, gs, gt, cU, gu, B, gv, gw, cV, gx, cW, Q, aR, gy int32
	var aS, gz, gA, aT, Y, Z, gB, gC, gD, aU, gE, cX, gF, cY, cZ, R int32
	var aV, aW, aX, gG, c0, c1, c2, c3, bL, aa, ab, ac, aY, gH, c4, ad int32
	var aZ, gI, a0, gJ, gK, bM, gL, c5, bN, c6, c7, gM, a1, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, gN, c8, gO, gP, a2, a3, ae, a4, a5, a6, a7 int32
	var a8, a9, gQ, gR, gS, n, o, p, q, r, s, t, u, v, w, gT int32
	var gU, gV, gW, gX, gY, i, gZ, g0, g1 int32
	_ = fB
	x = 0
	c9 = m.G1
	if c9 == 2 {
		goto r
	}
	c = l0
	e = l1
	af = l2
	ba = x
	bW = x
	bb = x
	bc = x
	bd = x
	bX = x
	be = x
	bf = x
s:
	dp = m.G1
	if dp == 2 {
		goto t
	}
	h = x
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	ag = bW
	d = bX
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	bZ = ag
	b0 = bb
y:
	b1 = ba
	f = bZ
	j = b0
	ah = bc
	ai = bd
	E = be
	C = bf
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = m.G1
	if dz == 0 {
		goto A
	}
	y = b1
	ak = ah
	bg = ai
B:
	dA = m.G1
	if dA == 0 {
		goto C
	}
	bj = ak
	J = bg
D:
	dB = m.G1
	b5 = 0
	if base.B2i32(dB == b5)|base.B2i32(h == b5) != 0 {
		goto E
	}
	z = E
F:
	d9 = m.G1
	if d9 == 0 {
		goto G
	}
	K = bj
	ao = C
H:
	ec = m.G1
	if ec == 0 {
		goto I
	}
	aq = J
	S = z
	T = ao
J:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
	ar = aq
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
	ck = K
	cl = ar
N:
	L = ck
	as = cl
	at = S
	au = T
b:
	if L != 0 {
		goto O
	}
	cm = y + 16
P:
	ek = m.G1
	if ek != 0 {
		goto Q
	}
	cn = cm
R:
	G = L
	H = as
	k = at
	l = au
	av = cn
f:
	el = m.G1
	if el == 0 {
		goto S
	}
	aw = av
T:
	en = m.G1
	if en == 0 {
		goto U
	}
	ax = aw
V:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	aF = ax
X:
	e1 = m.G1
	if e1 == 0 {
		goto Y
	}
Z:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
ab:
	aL = aF
ac:
	fO = m.G1
	if fO == 0 {
		goto ad
	}
	bB = f
	bC = j
ae:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	bD = aL
ag:
	fS = m.G1
	if fS == 0 {
		goto ah
	}
ai:
	O = c
	I = e
	cH = bD
	cI = bB
	aM = bC
	bE = G
	X = H
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = m.G1
	if fT == 0 {
		goto ak
	}
	A = cH
	aN = cI
al:
	fV = m.G1
	if fV == 0 {
		goto am
	}
	bI = aN
	P = bE
an:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 5) != 0 {
		goto ao
	}
	B = aM
ap:
	gv = m.G1
	if gv == 0 {
		goto aq
	}
	Q = bI
	aR = X
ar:
	gy = m.G1
	if gy == 0 {
		goto as
	}
	aT = B
	Y = P
	Z = aR
at:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 6) != 0 {
		goto au
	}
	aU = aT
av:
	gE = m.G1
	if gE == 0 {
		goto aw
	}
	cY = Q
	cZ = aU
ax:
	R = cY
	aV = cZ
	aW = Y
	aX = Z
c:
	gG = m.G1
	if gG != 0 {
		goto ay
	}
	c0 = A + 16
	if R != 0 {
		goto az
	}
	c1 = c0
aA:
	c2 = c0
	c3 = c1
aB:
	bL = R
	aa = c2
	ab = aW
	ac = aX
	aY = c3
g:
	gH = m.G1
	if gH == 0 {
		goto aC
	}
	ad = aY
	aZ = bL
aD:
	gI = m.G1
	if gI == 0 {
		goto aE
	}
	a0 = aZ
aF:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 7) != 0 {
		goto aG
	}
aH:
	bM = a0
aI:
	gL = m.G1
	if gL == 0 {
		goto aJ
	}
	c6 = O
	c7 = I
aK:
	gM = m.G1
	if gM == 0 {
		goto aL
	}
	a1 = c6
	bO = c7
	bP = ad
	bQ = bM
	bR = aa
	bS = ab
	bT = ac
	bU = k
	bV = l
aM:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 8) != 0 {
		goto aN
	}
aO:
	gP = m.G1
	if gP == 0 {
		goto aP
	}
	a2 = a1
	a3 = bO
	ae = bP
	a4 = bQ
	a5 = bR
	a6 = bS
	a7 = bT
	a8 = bU
	a9 = bV
d:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 9) != 0 {
		goto aQ
	}
aR:
	gS = m.G1
	if gS == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 44
	dd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	di = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+40))
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = de
	e = do
	af = df
	ba = dg
	bW = dh
	bb = dj
	bc = di
	bd = dk
	bX = dl
	be = dm
	bf = dn
	goto s
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = w
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 44
	m.StepsLeft = b
	return 0
t:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	h = dv
	goto u
v:
	dx = m.G0
	bY = dx - 32
	m.G0 = bY
	ag = base.B2i32(c <= 0)
	d = bY
	goto w
x:
	if ag != 0 {
		a1 = c
		bO = e
		bP = ba
		bQ = ag
		bR = bb
		bS = bc
		bT = bd
		bU = be
		bV = bf
		goto aM
	}
	bZ = e
	b0 = c
	goto y
A:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == 0 {
		a2 = c
		a3 = e
		ae = F
		a4 = f
		a5 = j
		a6 = ah
		a7 = ai
		a8 = E
		a9 = C
		goto d
	}
	if F&3 != 0 {
		a2 = c
		a3 = e
		ae = F
		a4 = f
		a5 = j
		a6 = ah
		a7 = ai
		a8 = E
		a9 = C
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	b2 = base.B2i32(aj&31 != 3)
	if aj&31 != 3 {
		a2 = c
		a3 = e
		ae = F
		a4 = f
		a5 = j
		a6 = aj
		a7 = b2
		a8 = E
		a9 = C
		goto d
	}
	y = F
	ak = base.B2i32(aj&65536 == 0)
	bg = b2
	goto B
C:
	if ak == 0 {
		goto aT
	}
	b3 = ak
	b4 = bg
aU:
	G = b3
	H = b4
	k = E
	l = C
	av = y + 16
	goto f
aV:
	bj = bi
	J = bh
	goto D
aT:
	bh = y + 96
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 0 {
		goto aV
	}
	b3 = bi
	b4 = bh
	goto aU
E:
	bk = 0
	dC = m.G1
	if dC == 2 {
		goto aW
	}
	b7 = bk
	b8 = bk
aX:
	dJ = m.G1
	if dJ == 2 {
		goto aY
	}
	b9 = bk
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	al = b7
	am = b8
a1:
	dT = m.G1
	if dT == 0 {
		goto a2
	}
	an = al
a3:
	dV = m.G1
	cc = 0
	if base.B2i32(dV == cc)|base.B2i32(b9 == cc) != 0 {
		goto a4
	}
	cd = an
a5:
	bl = cd
h:
	dY = m.G1
	if dY == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		n = c
		o = e
		p = y
		q = f
		r = j
		s = bj
		t = J
		u = E
		v = C
		w = 0
		goto a
	}
	z = cf
	goto F
aW:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(b6)))
	dI = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = dH
	b8 = dI
	goto aX
a7:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = am
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	cf = 0
	goto i
aY:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	b9 = dP
	goto aZ
a0:
	dR = m.G0
	ca = dR - 16
	m.G0 = ca
	dS = *(*int32)(unsafe.Add(a, _consts[51]))
	al = dS
	am = ca
	goto a1
a2:
	if al == 0 {
		goto a8
	}
	dU = *(*int32)(unsafe.Add(a, _consts[52]))
	if dU == 0 {
		bl = al
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cb
	an = cb
	goto a3
a8:
	bl = 18707968
	goto h
a4:
	m.StepsLeft = b - 1
	dW = Fn8859(m, an)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto a7
	}
	cd = dW
	goto a5
a6:
	m.G0 = am + 16
	cf = bl
	goto i
G:
	if z == 0 {
		goto j
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if ea != 0 {
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if cg == 0 {
		G = cg
		H = J
		k = z
		l = C
		av = y + 16
		goto f
	}
j:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	ch = 0
	K = ch
	ao = base.B2i32(eb&1 == ch)
	goto H
I:
	if ao != 0 {
		L = K
		as = J
		at = z
		au = ao
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	ed = base.B2i32(ap == 0)
	if ap == 0 {
		L = K
		as = ap
		at = z
		au = ed
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = ap
	S = ee
	T = d + 16
	goto J
K:
	m.StepsLeft = b - 1
	eg = Fn7458(m, aq, S, T)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eh = m.G1
	if eh == ci {
		n = c
		o = e
		p = y
		q = f
		r = j
		s = K
		t = aq
		u = S
		v = T
		w = ci
		goto a
	}
	ar = eg
	goto L
M:
	cj = base.B2i32(ar == 0)
	if ar == 0 {
		L = K
		as = cj
		at = S
		au = T
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = ej
	cl = cj
	goto N
O:
	cm = L
	goto P
Q:
	cn = y
	goto R
S:
	em = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = base.B2i32(em == 0)
	goto T
U:
	if aw != 0 {
		aL = aw
		goto ac
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = eo
	goto V
W:
	ay = 0
	eq = m.G1
	if eq == 2 {
		goto a9
	}
	aA = ax
	co = ay
	cp = ay
	cq = ay
ba:
	ez = m.G1
	if ez == 2 {
		goto bb
	}
	bm = ay
bc:
	eG = m.G1
	if eG == 0 {
		goto bd
	}
	aB = co
	aC = cp
	bo = cq
be:
	eI = m.G1
	cr = 0
	if base.B2i32(eI == cr)|base.B2i32(bm == cr) != 0 {
		goto bf
	}
	aD = aA
bg:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto bh
	}
	cs = base.B2i32(aD == 2)
bi:
	if cs != 0 {
		goto bj
	}
	ct = 1
bk:
	if ct != 0 {
		goto bl
	}
	cw = aB
bm:
	eQ = m.G1
	if eQ == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		n = c
		o = e
		p = ax
		q = f
		r = j
		s = G
		t = H
		u = k
		v = l
		w = 2
		goto a
	}
	aF = cz
	goto X
a9:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(az)))
	ew = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = ev
	co = ey
	cp = ew
	cq = ex
	goto ba
l:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cy
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cx
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aB
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	cz = 0
	goto k
bb:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bm = eF
	goto bc
bd:
	eH = m.G0
	bn = eH - 16
	m.G0 = bn
	aB = 2
	aC = bn + 15
	bo = bn
	goto be
bf:
	m.StepsLeft = b - 1
	eJ = Fn8424(m, aA, aC, 4638)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cx = aA
		cy = 0
		goto l
	}
	aD = eJ
	goto bg
bh:
	cs = aC
	goto bi
bj:
	ct = eL
	goto bk
bl:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(bm == 1) != 0 {
		goto bo
	}
	cv = aB
bp:
	cw = cv
	goto bm
bo:
	m.StepsLeft = b - 1
	eO = Fn7554(m, aD)
	a = m.M
	b = m.StepsLeft
	cu = 1
	eP = m.G1
	if eP == cu {
		cx = aD
		cy = cu
		goto l
	}
	cv = eO
	goto bp
bn:
	m.G0 = bo + 16
	cz = cw
	goto k
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	goto Z
aa:
	aG = 0
	e3 = m.G1
	if e3 == 2 {
		goto bq
	}
	V = 16810638
	N = d
	cA = aG
	cB = aG
	bp = aG
br:
	fd = m.G1
	if fd == 2 {
		goto bs
	}
	aH = aG
bt:
	fk = m.G1
	if fk == 0 {
		goto bu
	}
	bq = cA
	D = cB
bv:
	fo = m.G1
	if fo == 0 {
		goto bw
	}
	aI = bq
bx:
	fp = m.G1
	cD = 0
	if base.B2i32(fp == cD)|base.B2i32(aH == cD) != 0 {
		goto by
	}
	aJ = aI
bz:
	fs = m.G1
	if fs == 0 {
		goto bA
	}
	aK = bp
bB:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aH == 1) != 0 {
		goto bC
	}
	br = N
bD:
	fx = m.G1
	if fx == 0 {
		goto bE
	}
	bs = V
	bt = br
	bu = aJ
bF:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(aH == 2) != 0 {
		goto bG
	}
m:
	fD = m.G1
	if fD == 0 {
		goto bH
	}
n:
	fN = m.G1
	if fN == 1 {
		n = c
		o = e
		p = aF
		q = f
		r = j
		s = G
		t = H
		u = k
		v = l
		w = 3
		goto a
	}
	goto ab
bq:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 20
	e7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(U)))
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = e8
	N = fc
	cA = e9
	cB = fa
	bp = fb
	goto br
e:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = bz
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bv
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = by
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 20
	goto n
bs:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aH = fj
	goto bt
bu:
	fl = m.G0
	cC = fl - 16
	m.G0 = cC
	m.StepsLeft = b - 1
	fm = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bq = base.B2i32(fn == 2)
	D = cC
	goto bv
bw:
	if bq != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	aI = D + 8
	goto bx
by:
	m.StepsLeft = b - 1
	fq = Fn8824(m, aI)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bv = V
		bw = N
		bx = aI
		by = bp
		bz = 0
		goto e
	}
	aJ = fq
	goto bz
bA:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aK = ft
	goto bB
bC:
	m.StepsLeft = b - 1
	fv = Fn3994(m, 0, aJ, aK, V, N)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fw = m.G1
	if fw == cE {
		bv = V
		bw = N
		bx = aJ
		by = aK
		bz = cE
		goto e
	}
	br = fv
	goto bD
bE:
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = br
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = fy
	bt = fz
	bu = D + 12
	goto bF
bG:
	cF = 1
	m.StepsLeft = b - 1
	fB = Fn8706(m, bs, bt, cF, bu)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == cF {
		bv = bs
		bw = bt
		bx = bu
		by = aK
		bz = 2
		goto e
	}
	goto m
bH:
	m.G0 = D + 16
	goto n
ad:
	cG = f + 4
	bA = j - 1
	if bA != 0 {
		b1 = aL
		f = cG
		j = bA
		ah = G
		ai = H
		E = k
		C = l
		goto z
	}
	bB = cG
	bC = bA
	goto ae
af:
	m.StepsLeft = b - 1
	fQ = Fn8845(m)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		n = c
		o = e
		p = aL
		q = bB
		r = bC
		s = G
		t = H
		u = k
		v = l
		w = 4
		goto a
	}
	bD = fQ
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bD
	goto ai
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bF
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
	A = bF
	aN = base.B2i32(fU&1 == 0)
	goto al
am:
	if aN == 0 {
		goto bI
	}
	cJ = aN
	cK = bE
bJ:
	bL = cJ
	aa = aM
	ab = cK
	ac = X
	aY = A + 16
	goto g
bK:
	bI = bH
	P = bG
	goto an
bI:
	bG = A + 96
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != 0 {
		goto bK
	}
	cJ = bH
	cK = bG
	goto bJ
ao:
	bJ = 0
	fX = m.G1
	if fX == 2 {
		goto bL
	}
	cM = bJ
	cN = bJ
bM:
	f4 = m.G1
	if f4 == 2 {
		goto bN
	}
	cO = bJ
bO:
	gb = m.G1
	if gb == 0 {
		goto bP
	}
	aO = cM
	aP = cN
bQ:
	ge = m.G1
	if ge == 0 {
		goto bR
	}
	aQ = aO
bS:
	gg = m.G1
	cR = 0
	if base.B2i32(gg == cR)|base.B2i32(cO == cR) != 0 {
		goto bT
	}
	cS = aQ
bU:
	bK = cS
o:
	gj = m.G1
	if gj == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gu = m.G1
	if gu == 1 {
		n = O
		o = I
		p = A
		q = bI
		r = aM
		s = P
		t = X
		u = k
		v = l
		w = 5
		goto a
	}
	B = cU
	goto ap
bL:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = f2
	cN = f3
	goto bM
bW:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aP
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	cU = 0
	goto p
bN:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cO = ga
	goto bO
bP:
	gc = m.G0
	cP = gc - 16
	m.G0 = cP
	gd = *(*int32)(unsafe.Add(a, _consts[51]))
	aO = gd
	aP = cP
	goto bQ
bR:
	if aO == 0 {
		goto bX
	}
	gf = *(*int32)(unsafe.Add(a, _consts[52]))
	if gf == 0 {
		bK = aO
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cQ
	aQ = cQ
	goto bS
bX:
	bK = 18707968
	goto o
bT:
	m.StepsLeft = b - 1
	gh = Fn8859(m, aQ)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bW
	}
	cS = gh
	goto bU
bV:
	m.G0 = aP + 16
	cU = bK
	goto p
aq:
	if B == 0 {
		goto q
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if gw != 0 {
		goto q
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if cV == 0 {
		bL = cV
		aa = B
		ab = P
		ac = X
		aY = A + 16
		goto g
	}
q:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	cW = 0
	Q = cW
	aR = base.B2i32(gx&1 == cW)
	goto ar
as:
	if aR != 0 {
		R = Q
		aV = B
		aW = P
		aX = aR
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	gz = base.B2i32(aS == 0)
	if aS == 0 {
		R = Q
		aV = B
		aW = aS
		aX = gz
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = gA
	Y = aS
	Z = d + 28
	goto at
au:
	m.StepsLeft = b - 1
	gC = Fn7458(m, Y, aT, Z)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		n = O
		o = I
		p = A
		q = Q
		r = aT
		s = Y
		t = Z
		u = k
		v = l
		w = 6
		goto a
	}
	aU = gC
	goto av
aw:
	cX = base.B2i32(aU == 0)
	if aU == 0 {
		R = Q
		aV = cX
		aW = Y
		aX = Z
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cY = gF
	cZ = cX
	goto ax
ay:
	c2 = aV
	c3 = A
	goto aB
az:
	c1 = R
	goto aA
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	ad = c4
	aZ = base.B2i32(c4 == 0)
	goto aD
aE:
	if aZ != 0 {
		bM = aZ
		goto aI
	}
	a0 = d + 16
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7972(m, ad, 2314, a0)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		n = O
		o = I
		p = ad
		q = a0
		r = aa
		s = ab
		t = ac
		u = k
		v = l
		w = 7
		goto a
	}
	goto aH
aJ:
	c5 = I + 4
	bN = O - 1
	if bN != 0 {
		O = bN
		I = c5
		cH = ad
		cI = bM
		aM = aa
		bE = ab
		X = ac
		goto aj
	}
	c6 = bN
	c7 = c5
	goto aK
aL:
	m.G0 = d + 32
	m.StepsLeft = b
	return af
aN:
	c8 = 1
	m.StepsLeft = b - 1
	Fn8595(m, a1, c8, -1)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == c8 {
		n = a1
		o = bO
		p = bP
		q = bQ
		r = bR
		s = bS
		t = bT
		u = bU
		v = bV
		w = 8
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn3990(m, ae, 3)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		n = a2
		o = a3
		p = ae
		q = a4
		r = a5
		s = a6
		t = a7
		u = a8
		v = a9
		w = 9
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, x, l, an int32
	var ao, ap, aq, bh, bi, bj, bk, bl, bm, bn, T, bo, bp, ar, bq, as int32
	var d, g, e, n, br, bs, bt, o, bu, at, bv, bw, bx, by, bz, y int32
	var bA, bB, bC, bD, p, z, q, A, bE, bF, bG, bH, bI, bJ, bK, U int32
	var bL, bM, au, bN, bO, av, bP, bQ, bR, bS, bT, h, bU, bV, bW, bX int32
	var bY, bZ, r, aw, ax, B, V, W, b0, b1, b2, b3, b4, b5, b6, C int32
	var b7, b8, ay, D, s, b9, t, ca, az, aA, cb, cc, X, cd, E, aB int32
	var ce, cf, F, G, cg, aC, ch, ci, cj, ck, cl, u, cm, cn, co, cp int32
	var cq, H, I, J, Y, aD, cr, cs, ct, cu, cv, cw, cx, Z, cy, cz int32
	var aa, K, L, cA, N, cB, aE, aF, cC, cD, ab, cE, ac, cF, cG, aG int32
	var cH, aH, aI, cI, aJ, aK, cJ, cK, cL, cM, cN, cO, v, cP, cQ, cR int32
	var aL, aM, cS, aN, O, aO, aP, cT, aQ, ad, ae, cU, cV, P, cW, cX int32
	var cY, aR, aS, cZ, af, ag, ah, ai, c0, c1, c2, c3, c4, c5, i, c6 int32
	var c7, c8, aT, c9, aj, da, Q, db, dc, aU, dd, aV, de, aW, aX, df int32
	var dg, dh, di, dj, dk, R, dl, dm, dn, ak, do, j, dp, dq, dr, ds int32
	var dt, w, S, du, dv, aY, dw, dx, dy, aZ, al, dz, dA, a0, dB, a1 int32
	var am, dC, a2, a3, a4, a5, dD, dE, dF, dG, dH, dI, k, dJ, dK, dL int32
	var dM, dN int64
	c = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	x = l0
	l = l1
	an = c
	ao = c
	ap = c
	aq = c
k:
	bh = m.G1
	if bh == 2 {
		goto l
	}
	T = c
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	d = an
	g = ao
	e = ap
	n = aq
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	o = n
q:
	bu = m.G1
	at = 0
	if base.B2i32(bu == at)|base.B2i32(T == at) != 0 {
		goto r
	}
	j = g
s:
	dp = m.G1
	if dp == 0 {
		goto t
	}
u:
	w = j
	S = o
a:
	du = m.G1
	if du == 0 {
		goto v
	}
	al = d
w:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(T == 1) != 0 {
		goto x
	}
	a1 = w
y:
	am = a1
d:
	dC = m.G1
	if dC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = bb
	l = bg
	an = bc
	ao = be
	ap = bd
	aq = bf
	goto k
e:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a5
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a4
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	m.StepsLeft = b
	return 0
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	T = bn
	goto m
n:
	bp = m.G0
	ar = bp - 32
	m.G0 = ar
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = bq
	g = as
	e = ar
	n = base.B2i32(as == 0)
	goto o
p:
	if n == 0 {
		goto A
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if bt != 0 {
		w = g
		S = n
		goto a
	}
B:
	o = base.B2i32(g != 0)
	goto q
A:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bs == 0 {
		goto B
	}
	w = g
	S = n
	goto a
r:
	bv = m.G1
	if bv == 2 {
		goto C
	}
	p = -2
	z = o
	q = x
	A = d
D:
	bE = m.G1
	if bE == 2 {
		goto E
	}
	U = c
F:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto G
	}
	au = base.B2i32(p == -2)
H:
	if bL|au == 0 {
		goto I
	}
J:
	bO = m.G1
	av = 0
	if base.B2i32(bO == av)|base.B2i32(U == av) != 0 {
		goto K
	}
	aj = p
L:
	da = m.G1
	if da == 0 {
		ak = aj
		goto b
	}
	Q = aj
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(U == 1) != 0 {
		goto N
	}
	aV = Q
O:
	de = m.G1
	if de == 0 {
		ak = aV
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	do = m.G1
	if do == 1 {
		a2 = d
		a3 = g
		a4 = o
		a5 = 0
		goto e
	}
	j = ak
	goto s
C:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = bA
	z = bD
	q = bB
	A = bC
	goto D
f:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aX
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = z
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	ak = 0
	goto b
E:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	U = bK
	goto F
G:
	au = 0
	goto H
I:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bN != 47 {
		Q = p
		goto M
	}
	goto J
K:
	bP = m.G1
	if bP == 2 {
		goto P
	}
	r = q
	aw = c
	ax = c
	B = c
	V = z
	W = A
Q:
	b0 = m.G1
	if b0 == 2 {
		goto R
	}
	C = c
S:
	b7 = m.G1
	if b7 == 0 {
		goto T
	}
	D = aw
	s = ax
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	t = D
W:
	ca = m.G1
	az = 0
	if base.B2i32(ca == az)|base.B2i32(C == az) != 0 {
		goto X
	}
	X = r
Y:
	cd = m.G1
	if cd == 0 {
		O = X
		aO = t
		aP = B
		goto Z
	}
	E = X
	aB = t
aa:
	ce = m.G1
	if ce == 0 {
		goto ab
	}
	F = aB
	G = B
ac:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(C == 1) != 0 {
		goto ad
	}
	aN = E
ae:
	O = aN
	aO = F
	aP = G
Z:
	cT = m.G1
	if cT == 0 {
		goto af
	}
	ad = aO
	ae = aP
ag:
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	P = ad
ai:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
	aR = P
ak:
	aS = aR
al:
	cZ = m.G1
	if cZ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		aW = p
		aX = 0
		goto f
	}
	aj = aT
	goto L
P:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = bU
	aw = bV
	ax = bW
	B = bX
	V = bZ
	W = bY
	goto Q
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ai
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	aT = 0
	goto g
R:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	C = b6
	goto S
T:
	b8 = m.G0
	ay = b8 - 16
	m.G0 = ay
	D = 0
	s = ay
	goto U
V:
	if D != 0 {
		E = r
		aB = D
		goto aa
	}
	t = s + 12
	goto W
X:
	aA = 1
	m.StepsLeft = b - 1
	cb = Fn9723(m, r, t, 18889236, 18889240, aA)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aA {
		af = r
		ag = t
		ah = B
		ai = 0
		goto c
	}
	X = cb
	goto Y
ab:
	cf = *(*int32)(unsafe.Add(a, _consts[58]))
	F = s + 12
	G = cf
	goto ac
ad:
	aC = 0
	ch = m.G1
	if ch == 2 {
		goto an
	}
	H = E
	I = F
	J = 18889236
	Y = G
	aD = aC
ao:
	cr = m.G1
	if cr == 2 {
		goto ap
	}
	Z = aC
aq:
	cy = m.G1
	if cy == 0 {
		goto ar
	}
	K = Y
	L = aD
as:
	cA = m.G1
	if cA == 0 {
		goto at
	}
	N = K
au:
	cB = m.G1
	aE = 0
	if base.B2i32(cB == aE)|base.B2i32(Z == aE) != 0 {
		goto av
	}
	ab = N
aw:
	cE = m.G1
	if cE == 0 {
		aI = ab
		goto ax
	}
	ac = ab
ay:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
	aH = ac
aA:
	aI = aH
ax:
	cI = m.G1
	if cI == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = 1
	cS = m.G1
	if cS == aM {
		af = E
		ag = F
		ah = G
		ai = aM
		goto c
	}
	aN = aL
	goto ae
an:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = cm
	I = cq
	J = cn
	Y = co
	aD = cp
	goto ao
i:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aL = 0
	goto h
ap:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	Z = cx
	goto aq
ar:
	cz = m.G0
	aa = cz - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	K = 0
	L = aa
	goto as
at:
	if K != 0 {
		ac = K
		goto ay
	}
	N = L + 12
	goto au
av:
	aF = 0
	m.StepsLeft = b - 1
	cC = Fn9723(m, H, I, J, N, aF)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aJ = N
		aK = aF
		goto i
	}
	ab = cC
	goto aw
az:
	m.StepsLeft = b - 1
	cG = Fn9743(m, H, I, J)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cH = m.G1
	if cH == aG {
		aJ = ac
		aK = aG
		goto i
	}
	aH = cG
	goto aA
aB:
	m.G0 = L + 16
	aL = aI
	goto h
af:
	aQ = -1
	ad = aQ
	ae = base.B2i32(O != aQ)
	goto ag
ah:
	if ae != 0 {
		cV = *(*int32)(unsafe.Add(a, _consts[59]))
		P = cV
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 44
	aS = ad
	goto al
aj:
	m.StepsLeft = b - 1
	cX = Fn9716(m, O, P, W, V)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		af = O
		ag = P
		ah = ae
		ai = 2
		goto c
	}
	aR = cX
	goto ak
am:
	m.G0 = s + 16
	aT = aS
	goto g
N:
	m.StepsLeft = b - 1
	dc = Fn9716(m, Q, q, A, z)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dd = m.G1
	if dd == aU {
		aW = Q
		aX = aU
		goto f
	}
	aV = dc
	goto O
t:
	if 0 <= j {
		am = j
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, _consts[2]))
	if dq != 52 {
		am = j
		goto d
	}
	dr = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ds != 0 {
		w = j
		S = o
		goto a
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(dt)
	goto u
v:
	if d != 0 {
		goto aC
	}
	aZ = 0
aD:
	al = aZ
	goto w
aC:
	dM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dN
	dv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aY = 1000
	dw = base.I32_div_s(dv, aY)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_s(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	dy = base.I32_div_s(dx, aY)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_s(dy)
	aZ = e
	goto aD
x:
	m.StepsLeft = b - 1
	dA = Fn9734(m, x, al)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dB = m.G1
	if dB == a0 {
		a2 = al
		a3 = w
		a4 = S
		a5 = a0
		goto e
	}
	a1 = dA
	goto y
z:
	m.G0 = e + 32
	m.StepsLeft = b
	return am
}
func Fn5274(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cG, cH, cI, cJ, cK, e, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, g, bo, bp, bq, ao, T, U, V, br, W, X, Y int32
	var Z, cY, cZ, c0, c1, c2, c3, c4, h, c5, c6, bs, bt, bu, I, ap int32
	var c, aS, c7, bv, c8, c9, aq, y, da, bw, bx, db, dc, dd, de, df int32
	var by, dg, dh, ar, bz, di, aT, dj, dk, dl, dm, dn, do, dp, dq, bA int32
	var dr, ds, aU, dt, du, dv, bB, dw, dx, dy, dz, dA, dB, bC, dC, dD int32
	var dE, bD, dF, aa, dG, ab, dH, as, dI, dJ, bE, dK, bF, dL, dM, bG int32
	var at, dN, bH, aV, bI, bJ, au, av, aW, dO, ac, dP, dQ, dR, dS, dT int32
	var J, dU, dV, dW, dX, dY, dZ, aw, ax, ay, az, K, bK, d0, d1, d2 int32
	var d3, d4, d5, d6, aX, d7, d8, bL, z, bM, d9, bN, aY, ea, bO, eb int32
	var ec, aZ, ed, a0, ee, ef, bP, eg, bQ, a1, eh, bR, bS, ei, ej, ek int32
	var el, em, en, L, eo, ep, eq, bT, er, bU, bV, aA, aB, i, es, et int32
	var bW, ad, ae, af, ag, eu, A, B, C, D, E, bX, bY, bZ, a2, ah int32
	var ev, ew, ex, ey, aC, aD, aE, ez, aF, eA, eB, eC, eD, eE, ai, eF int32
	var eG, eH, eI, eJ, a3, a4, aj, b0, b1, eK, eL, eM, eN, eO, eP, eQ int32
	var b2, eR, eS, b3, N, b4, a5, eT, aG, eU, b5, eV, eW, a6, eX, eY int32
	var b6, a7, eZ, e0, e1, e2, e3, e4, e5, ak, e6, e7, e8, b7, e9, O int32
	var fa, fb, fc, fd, fe, ff, fg, P, j, k, l, fh, b8, fi, fj, fk int32
	var fl, fm, fn, fo, fp, aH, fq, fr, fs, ft, fu, fv, fw, fx, b9, fy int32
	var fz, ca, fA, fB, fC, fD, fE, fF, fG, cb, fH, fI, fJ, fK, fL, cc int32
	var fM, a8, fN, cd, a9, fO, ce, fP, fQ, fR, fS, fT, cf, fU, fV, aI int32
	var cg, fW, ba, fX, fY, fZ, f0, f1, f2, f3, f4, ch, f5, f6, bb, f7 int32
	var f8, f9, ci, ga, gb, gc, gd, ge, gf, cj, gg, gh, gi, ck, gj, al int32
	var gk, am, gl, aJ, gm, gn, gp, cl, gq, gr, cm, gs, bc, cn, co, aK int32
	var aL, gt, an, gu, gv, gw, gx, gy, Q, gz, gA, gB, gC, gD, gE, aM int32
	var aN, aO, aP, R, cp, gF, gG, gH, gI, gJ, gK, gL, bd, gM, gN, cq int32
	var F, cr, gO, cs, be, gP, ct, gQ, gR, bf, gS, bg, gT, gU, cu, gV int32
	var cv, bh, gW, cw, cx, gX, gY, gZ, g0, g1, g2, S, g3, g4, g5, cy int32
	var g6, cz, cA, G, g7, bi, bj, aQ, g8, cB, bk, cC, g9, aR, ha, bl int32
	var bm, hb, bn, hc, cD, H, hd, n, o, p, q, r, s, t, u, v int32
	var w, x, he, hf, hg, hh, hi, hj, f, hk, hl, hm int32
	var cE, hn, cF, ho int64
	d = 0
	cG = m.G1
	if cG == 2 {
		goto r
	}
	g = l0
	bo = d
	bp = d
	bq = d
	ao = d
	T = d
	U = d
	V = d
	br = d
	W = d
	X = d
	Y = d
	Z = d
s:
	cY = m.G1
	if cY == 2 {
		goto t
	}
	h = d
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	I = bo
	ap = bp
	c = bq
	aS = br
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	aq = ap
	y = ao
y:
	da = m.G1
	bw = 0
	if base.B2i32(da == bw)|base.B2i32(h == bw) != 0 {
		goto z
	}
	aa = aq
A:
	dG = m.G1
	if dG != 0 {
		goto B
	}
	ab = base.B2i32(aa == 2)
C:
	dH = m.G1
	if dH == 0 {
		goto D
	}
	as = I
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	bF = as
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	at = bF
I:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	au = aa
	av = y
	aW = ab
K:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	bU = au
M:
	bV = at
	aA = av
	aB = aW
	i = bU
N:
	es = m.G1
	if es == 0 {
		goto O
	}
	ad = bV
	ae = i
	af = aA
	ag = aB
c:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
Q:
	bX = ad
	bY = ae
	bZ = af
	a2 = ag
	ah = U
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = m.G1
	if ev == 0 {
		goto S
	}
	aC = bX
	aD = bY
	aE = bZ
T:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	O = aD
V:
	fa = m.G1
	if fa == 0 {
		goto W
	}
	P = aC
	j = O
	k = aE
	l = a2
X:
	fh = m.G1
	if l != 0 {
		goto Y
	}
	b8 = 1
Z:
	if b8 != 0 {
		goto aa
	}
	a9 = ah
ab:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	al = P
ad:
	gk = m.G1
	if gk != 0 {
		goto ae
	}
	am = base.B2i32(al == 2)
af:
	gl = m.G1
	if gl == 0 {
		goto ag
	}
	aJ = al
ah:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	cl = aJ
aj:
	gq = m.G1
	if gq == 0 {
		goto ak
	}
	cm = cl
al:
	gs = m.G1
	if gs == 0 {
		goto am
	}
	aK = cm
	aL = j
an:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	cz = aK
ap:
	cA = aL
	G = cz
aq:
	g7 = m.G1
	if g7 == 0 {
		goto ar
	}
	bj = G
	aQ = cA
d:
	g8 = m.G1
	if k != 0 {
		goto as
	}
	cB = 1
at:
	if cB == 0 {
		bl = aQ
		bm = k
		goto e
	}
	bk = bj
	cC = aQ
au:
	g9 = m.G1
	if g9 == 0 {
		goto av
	}
	bl = cC
	bm = k
e:
	hb = m.G1
	if hb == 0 {
		goto aw
	}
ax:
	bn = bl
f:
	hc = m.G1
	if hc != 0 {
		goto ay
	}
	cD = -1
az:
	H = cD
b:
	hd = m.G1
	if hd == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 52
	cK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cL
	bo = cX
	bp = cM
	bq = cN
	ao = cO
	T = cP
	U = cQ
	V = cR
	br = cS
	W = cT
	X = cU
	Y = cV
	Z = cW
	goto s
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = x
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 52
	m.StepsLeft = b
	return 0
t:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	h = c4
	goto u
v:
	c6 = m.G0
	bs = c6 - 4112
	m.G0 = bs
	bt = g + 24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	I = bu
	ap = base.B2i32(bu == 0)
	c = bs
	aS = bt
	goto w
x:
	if ap != 0 {
		ad = I
		ae = ap
		af = ao
		ag = T
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bv != 0 {
		ad = I
		ae = bv
		af = ao
		ag = T
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = c9
	y = c8
	goto y
z:
	bx = 0
	db = m.G1
	if db == 2 {
		goto aB
	}
	ar = aq
	bz = bx
aC:
	di = m.G1
	if di != 0 {
		goto aD
	}
	aT = 2
aE:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aF
	}
	bA = bx
aG:
	if base.B2i32(dj == 0)|base.B2i32(bA == 0) != 0 {
		goto aH
	}
	aU = ar
aI:
	dt = m.G1
	if dt == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dF = m.G1
	if dF == 1 {
		n = I
		o = aq
		p = y
		q = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 0
		goto a
	}
	aa = bD
	goto A
aK:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aT
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	bD = 0
	goto g
aB:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	dh = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ar = dg
	bz = dh
	goto aC
aD:
	aT = bz
	goto aE
aF:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bA = dq
	goto aG
aH:
	m.StepsLeft = b - 1
	dr = Fn4015(m, ar, 18088112)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aK
	}
	aU = dr
	goto aI
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if du != 0 {
		goto aL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bB = dv
aM:
	bD = bB
	goto g
aL:
	bB = aT
	goto aM
B:
	ab = T
	goto C
D:
	if ab != 0 {
		at = I
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	as = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	dJ = Fn8099(m, 3016, as)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dK = m.G1
	if dK == bE {
		n = as
		o = aa
		p = y
		q = ab
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = bE
		goto a
	}
	bF = dJ
	goto G
H:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = dM & -3
	bV = bG
	aA = y
	aB = ab
	i = base.B2i32(bG != 0)
	goto N
J:
	bH = -1
	aV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bI = base.B2i32(aV != bH)
	if bI != 0 {
		bJ = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
		au = aV + bJ
		av = c + 12
		aW = bI
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	H = bH
	goto b
L:
	ac = 0
	dP = m.G1
	if dP == 2 {
		goto aN
	}
	aw = au
	ax = ac
	ay = av
	az = ac
	K = at
	bK = ac
aO:
	d0 = m.G1
	if d0 == 2 {
		goto aP
	}
	aX = ac
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	z = bK
	bM = ac
aS:
	d9 = m.G1
	if d9 == 0 {
		goto aT
	}
	aY = K
aU:
	ea = m.G1
	bO = 0
	if base.B2i32(ea == bO)|base.B2i32(aX == bO) != 0 {
		goto aV
	}
	aZ = aY
aW:
	ed = m.G1
	if ed == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aX:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aX == 1) != 0 {
		goto aY
	}
	bQ = a0
aZ:
	a1 = bQ
h:
	eh = m.G1
	if eh == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	er = m.G1
	if er == 1 {
		n = at
		o = au
		p = av
		q = aW
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 2
		goto a
	}
	bU = bT
	goto M
aN:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 24
	dT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(J)))
	dV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aw = dU
	ax = dV
	ay = dW
	az = dX
	K = dY
	bK = dZ
	goto aO
j:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bS
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 24
	bT = 0
	goto i
aP:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aX = d6
	goto aQ
aR:
	d8 = m.G0
	bL = d8 - 16
	m.G0 = bL
	z = bL
	bM = base.B2i32(K == 0)
	goto aS
aT:
	if bM != 0 {
		a0 = K
		goto aX
	}
	cE = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cE)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hn = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hn
		bN = base.I32_wrap_i64(cE) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bN
		aY = bN
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	a1 = -1
	goto h
aV:
	m.StepsLeft = b - 1
	eb = Fn9684(m, aw, ax, ay, az, z)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bR = aY
		bS = 0
		goto j
	}
	aZ = eb
	goto aW
aY:
	m.StepsLeft = b - 1
	ef = Fn9684(m, aw, ax, ay, az, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eg = m.G1
	if eg == bP {
		bR = a0
		bS = bP
		goto j
	}
	bQ = ef
	goto aZ
a0:
	m.G0 = z + 16
	bT = a1
	goto i
O:
	et = base.B2i32(0 < i)
	if 0 < i {
		ad = et
		ae = i
		af = aA
		ag = aB
		goto c
	}
	bW = i + 1
	switch bW {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bW
		ae = i
		af = aA
		ag = aB
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 73
	bn = i
	goto f
P:
	A = g + 16
	B = g + 20
	C = g + 12
	D = g + 8
	E = g + 4
	goto Q
S:
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = ey
	aD = ew
	aE = ex
	goto T
U:
	aF = 0
	eA = m.G1
	if eA == 2 {
		goto a1
	}
	a3 = aC
	a4 = aD
	aj = aE
	b0 = aF
	b1 = aF
a2:
	eK = m.G1
	if eK == 2 {
		goto a3
	}
	b2 = aF
a4:
	eR = m.G1
	if eR == 0 {
		goto a5
	}
	N = b0
	b4 = aF
	a5 = b1
a6:
	eT = m.G1
	if eT == 0 {
		goto a7
	}
	aG = a5
a8:
	eU = m.G1
	b5 = 0
	if base.B2i32(eU == b5)|base.B2i32(b2 == b5) != 0 {
		goto a9
	}
	a6 = aj
ba:
	eX = m.G1
	if eX == 0 {
		goto bb
	}
	b6 = aG
bc:
	a7 = b6
k:
	eZ = m.G1
	if eZ == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e9 = m.G1
	if e9 == 1 {
		n = aC
		o = aD
		p = aE
		q = a2
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 3
		goto a
	}
	O = b7
	goto V
a1:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 20
	eE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	a3 = eF
	a4 = eG
	aj = eH
	b0 = eJ
	b1 = eI
	goto a2
be:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = N
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 20
	b7 = 0
	goto l
a3:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	b2 = eQ
	goto a4
a5:
	eS = m.G0
	b3 = eS - 16
	m.G0 = b3
	N = b3
	b4 = base.B2i32(0 <= aj)
	a5 = -1
	goto a6
a7:
	if b4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
		aG = N + 12
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	a7 = a5
	goto k
a9:
	m.StepsLeft = b - 1
	eV = Fn9709(m, a3, a4, aj, aG)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto be
	}
	a6 = eV
	goto ba
bb:
	if a6 == 0 {
		eY = *(*int32)(unsafe.Add(a, uint32(N)+12))
		b6 = eY
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = a6
	a7 = -1
	goto k
bd:
	m.G0 = N + 16
	b7 = a7
	goto l
W:
	if 0 <= O {
		H = O
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if fb != 0 {
		H = O
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	if fc != 6 {
		H = O
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	fe = *(*int32)(unsafe.Add(a, _consts[2]))
	ff = *(*int32)(unsafe.Add(a, uint32(aS)))
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	P = fg
	j = fd
	k = fe
	l = ff
	goto X
Y:
	b8 = fh
	goto Z
aa:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 4) != 0 {
		goto bf
	}
	a8 = ah
bg:
	fN = m.G1
	if a8 != 0 {
		goto bh
	}
	cd = 1
bi:
	if cd == 0 {
		bn = j
		goto f
	}
	a9 = a8
	goto ab
bf:
	fj = m.G1
	if fj == 2 {
		goto bj
	}
	aH = P
bk:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bl
	}
	b9 = 0
bm:
	if base.B2i32(fq == 0)|base.B2i32(b9 == 0) != 0 {
		goto bn
	}
	ca = aH
bo:
	fA = m.G1
	if fA == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fM = m.G1
	if fM == 1 {
		n = P
		o = j
		p = k
		q = l
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 4
		goto a
	}
	a8 = cc
	goto bg
bj:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aH = fp
	goto bk
bq:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cb = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + cb
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aH
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cb
	cc = 0
	goto m
bl:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	b9 = fx
	goto bm
bn:
	m.StepsLeft = b - 1
	fy = Fn4015(m, aH, 18088112)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bq
	}
	ca = fy
	goto bo
bp:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ca+136))))
	cc = fB
	goto m
bh:
	cd = fN
	goto bi
ac:
	ce = 0
	fP = m.G1
	if fP == 2 {
		goto br
	}
	aI = P
	cg = ce
bs:
	fW = m.G1
	if fW != 0 {
		goto bt
	}
	ba = 2
bu:
	fX = m.G1
	fY = m.G1
	if fY == 2 {
		goto bv
	}
	ch = ce
bw:
	if base.B2i32(fX == 0)|base.B2i32(ch == 0) != 0 {
		goto bx
	}
	bb = aI
by:
	f7 = m.G1
	if f7 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gj = m.G1
	if gj == 1 {
		n = P
		o = j
		p = k
		q = l
		r = a9
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 5
		goto a
	}
	al = ck
	goto ad
bA:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aI
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ba
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	ck = 0
	goto n
br:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cf)))
	fV = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aI = fU
	cg = fV
	goto bs
bt:
	ba = cg
	goto bu
bv:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ch = f4
	goto bw
bx:
	m.StepsLeft = b - 1
	f5 = Fn4015(m, aI, 18088112)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bA
	}
	bb = f5
	goto by
bz:
	f8 = *(*int32)(unsafe.Add(a, uint32(bb+248)))
	if f8 != 0 {
		goto bB
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bb+244)))
	ci = f9
bC:
	ck = ci
	goto n
bB:
	ci = ba
	goto bC
ae:
	am = a9
	goto af
ag:
	if am != 0 {
		cm = al
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	aJ = c + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	gn = Fn8099(m, 3016, aJ)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		n = aJ
		o = j
		p = k
		q = l
		r = am
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 6
		goto a
	}
	cl = gn
	goto aj
ak:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cA = j
	G = base.B2i32(gr&-3 != 0)
	goto aq
am:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cn = base.B2i32(bc != -1)
	if cn != 0 {
		co = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = co
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
		aK = bc + co
		aL = c + 12
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	bj = -1
	aQ = cn
	goto d
ao:
	an = 0
	gu = m.G1
	if gu == 2 {
		goto bD
	}
	aM = aK
	aN = an
	aO = aL
	aP = an
	R = l
	cp = an
bE:
	gF = m.G1
	if gF == 2 {
		goto bF
	}
	bd = an
bG:
	gM = m.G1
	if gM == 0 {
		goto bH
	}
	F = cp
	cr = an
bI:
	gO = m.G1
	if gO == 0 {
		goto bJ
	}
	be = R
bK:
	gP = m.G1
	ct = 0
	if base.B2i32(gP == ct)|base.B2i32(bd == ct) != 0 {
		goto bL
	}
	bf = be
bM:
	gS = m.G1
	if gS == 0 {
		bh = bf
		goto o
	}
	bg = bf
bN:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(bd == 1) != 0 {
		goto bO
	}
	cv = bg
bP:
	bh = cv
o:
	gW = m.G1
	if gW == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g6 = m.G1
	if g6 == 1 {
		n = aK
		o = aL
		p = k
		q = l
		r = am
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 7
		goto a
	}
	cz = cy
	goto ap
bD:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 24
	gy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	gA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aM = gz
	aN = gA
	aO = gB
	aP = gC
	R = gD
	cp = gE
	goto bE
q:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = cx
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	cy = 0
	goto p
bF:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bd = gL
	goto bG
bH:
	gN = m.G0
	cq = gN - 16
	m.G0 = cq
	F = cq
	cr = base.B2i32(R == 0)
	goto bI
bJ:
	if cr != 0 {
		bg = R
		goto bN
	}
	cF = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cF)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		ho = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = ho
		cs = base.I32_wrap_i64(cF) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = cs
		be = cs
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	bh = -1
	goto o
bL:
	m.StepsLeft = b - 1
	gQ = Fn9684(m, aM, aN, aO, aP, F)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cw = be
		cx = 0
		goto q
	}
	bf = gQ
	goto bM
bO:
	m.StepsLeft = b - 1
	gU = Fn9684(m, aM, aN, aO, aP, 0)
	a = m.M
	b = m.StepsLeft
	cu = 1
	gV = m.G1
	if gV == cu {
		cw = bg
		cx = cu
		goto q
	}
	cv = gU
	goto bP
bQ:
	m.G0 = F + 16
	cy = bh
	goto p
ar:
	bi = base.B2i32(0 < G)
	if 0 < G {
		bk = G
		cC = bi
		goto au
	}
	if G != 0 {
		bj = G
		aQ = bi
		goto d
	}
	bl = bi
	bm = 73
	goto e
as:
	cB = g8
	goto at
av:
	aR = -1
	ha = base.B2i32(bk != aR)
	if bk != aR {
		bX = ha
		bY = aR
		bZ = k
		a2 = l
		ah = am
		goto R
	}
	H = aR
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[2])) = bm
	goto ax
ay:
	cD = bn
	goto az
aA:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn5277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, g, bn, bo, bp, al, T, U, V, bq, W, X, Y int32
	var Z, cX, cY, cZ, c0, c1, c2, c3, h, c4, c5, br, bs, bt, I, am int32
	var c, aS, c6, bu, c7, c8, an, y, c9, bv, bw, da, db, dc, dd, de int32
	var bx, df, dg, ao, by, dh, aT, di, dj, dk, dl, dm, dn, do, dp, bz int32
	var dq, dr, aU, ds, dt, du, bA, dv, dw, dx, dy, dz, dA, bB, dB, dC int32
	var dD, bC, dE, aa, dF, ab, dG, ap, dH, dI, bD, dJ, bE, dK, dL, bF int32
	var aq, dM, bG, aV, bH, bI, ar, as, aW, dN, ac, dO, dP, dQ, dR, dS int32
	var J, dT, dU, dV, dW, dX, dY, at, au, av, aw, K, bJ, dZ, d0, d1 int32
	var d2, d3, d4, d5, aX, d6, d7, bK, z, bL, d8, bM, aY, d9, bN, ea int32
	var eb, aZ, ec, a0, ed, ee, bO, ef, bP, a1, eg, bQ, bR, eh, ei, ej int32
	var ek, el, em, L, en, eo, ep, bS, eq, bT, bU, ax, ay, i, er, es int32
	var bV, ad, ae, af, ag, et, A, B, C, D, E, bW, bX, bY, a2, ah int32
	var eu, ev, ew, ex, az, aA, aB, ey, bZ, ez, eA, eB, eC, eD, aC, eE int32
	var eF, eG, eH, a3, a4, a5, b0, eI, eJ, eK, eL, eM, eN, eO, b1, eP int32
	var eQ, N, a6, aD, aE, eR, b2, b3, eS, eT, aF, eU, b4, eV, b5, eW int32
	var eX, eY, eZ, e0, e1, aG, e2, e3, e4, b6, e5, O, e6, e7, e8, e9 int32
	var fa, fb, fc, P, j, k, l, fd, b7, fe, ff, fg, fh, fi, fj, fk int32
	var fl, aH, fm, fn, fo, fp, fq, fr, fs, ft, b8, fu, fv, b9, fw, fx int32
	var fy, fz, fA, fB, fC, ca, fD, fE, fF, fG, fH, cb, fI, a7, fJ, cc int32
	var a8, fK, cd, fL, fM, fN, fO, fP, ce, fQ, fR, aI, cf, fS, a9, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, cg, f1, f2, ba, f3, f4, f5, ch, f6 int32
	var f7, f8, f9, ga, gb, ci, gc, gd, ge, cj, gf, ai, gg, aj, gh, aJ int32
	var gi, gj, gk, ck, gl, gm, cl, gn, bb, cm, cn, aK, aL, gp, ak, gq int32
	var gr, gs, gt, gu, Q, gv, gw, gx, gy, gz, gA, aM, aN, aO, aP, R int32
	var co, gB, gC, gD, gE, gF, gG, gH, bc, gI, gJ, cp, F, cq, gK, cr int32
	var bd, gL, cs, gM, gN, be, gO, bf, gP, gQ, ct, gR, cu, bg, gS, cv int32
	var cw, gT, gU, gV, gW, gX, gY, S, gZ, g0, g1, cx, g2, cy, cz, G int32
	var g3, bh, bi, aQ, g4, cA, bj, cB, g5, aR, g6, bk, bl, g7, bm, g8 int32
	var cC, H, g9, n, o, p, q, r, s, t, u, v, w, x, ha, hb int32
	var hc, hd, he, hf, f, hg, hh, hi int32
	var cD, hj, cE, hk int64
	d = 0
	cF = m.G1
	if cF == 2 {
		goto q
	}
	g = l0
	bn = d
	bo = d
	bp = d
	al = d
	T = d
	U = d
	V = d
	bq = d
	W = d
	X = d
	Y = d
	Z = d
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	h = d
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	I = bn
	am = bo
	c = bp
	aS = bq
v:
	c6 = m.G1
	if c6 == 0 {
		goto w
	}
	an = am
	y = al
x:
	c9 = m.G1
	bv = 0
	if base.B2i32(c9 == bv)|base.B2i32(h == bv) != 0 {
		goto y
	}
	aa = an
z:
	dF = m.G1
	if dF != 0 {
		goto A
	}
	ab = base.B2i32(aa == 2)
B:
	dG = m.G1
	if dG == 0 {
		goto C
	}
	ap = I
D:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bE = ap
F:
	dK = m.G1
	if dK == 0 {
		goto G
	}
	aq = bE
H:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	ar = aa
	as = y
	aW = ab
J:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	bT = ar
L:
	bU = aq
	ax = as
	ay = aW
	i = bT
M:
	er = m.G1
	if er == 0 {
		goto N
	}
	ad = bU
	ae = i
	af = ax
	ag = ay
c:
	et = m.G1
	if et == 0 {
		goto O
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
P:
	bW = ad
	bX = ae
	bY = af
	a2 = ag
	ah = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = m.G1
	if eu == 0 {
		goto R
	}
	az = bW
	aA = bX
	aB = bY
S:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	O = aA
U:
	e6 = m.G1
	if e6 == 0 {
		goto V
	}
	P = az
	j = O
	k = aB
	l = a2
W:
	fd = m.G1
	if l != 0 {
		goto X
	}
	b7 = 1
Y:
	if b7 != 0 {
		goto Z
	}
	a8 = ah
aa:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
	ai = P
ac:
	gg = m.G1
	if gg != 0 {
		goto ad
	}
	aj = base.B2i32(ai == 2)
ae:
	gh = m.G1
	if gh == 0 {
		goto af
	}
	aJ = ai
ag:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	ck = aJ
ai:
	gl = m.G1
	if gl == 0 {
		goto aj
	}
	cl = ck
ak:
	gn = m.G1
	if gn == 0 {
		goto al
	}
	aK = cl
	aL = j
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	cy = aK
ao:
	cz = aL
	G = cy
ap:
	g3 = m.G1
	if g3 == 0 {
		goto aq
	}
	bi = G
	aQ = cz
d:
	g4 = m.G1
	if k != 0 {
		goto ar
	}
	cA = 1
as:
	if cA == 0 {
		bk = aQ
		bl = k
		goto e
	}
	bj = bi
	cB = aQ
at:
	g5 = m.G1
	if g5 == 0 {
		goto au
	}
	bk = cB
	bl = k
e:
	g7 = m.G1
	if g7 == 0 {
		goto av
	}
aw:
	bm = bk
f:
	g8 = m.G1
	if g8 != 0 {
		goto ax
	}
	cC = -1
ay:
	H = cC
b:
	g9 = m.G1
	if g9 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 52
	cJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cK
	bn = cW
	bo = cL
	bp = cM
	al = cN
	T = cO
	U = cP
	V = cQ
	bq = cR
	W = cS
	X = cT
	Y = cU
	Z = cV
	goto r
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = x
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 52
	m.StepsLeft = b
	return 0
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	h = c3
	goto t
u:
	c5 = m.G0
	br = c5 - 4112
	m.G0 = br
	bs = g + 24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	am = base.B2i32(bt == 0)
	c = br
	aS = bs
	goto v
w:
	if am != 0 {
		ad = I
		ae = am
		af = al
		ag = T
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu != 0 {
		ad = I
		ae = bu
		af = al
		ag = T
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	an = c8
	y = c7
	goto x
y:
	bw = 0
	da = m.G1
	if da == 2 {
		goto aA
	}
	ao = an
	by = bw
aB:
	dh = m.G1
	if dh != 0 {
		goto aC
	}
	aT = 2
aD:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aE
	}
	bz = bw
aF:
	if base.B2i32(di == 0)|base.B2i32(bz == 0) != 0 {
		goto aG
	}
	aU = ao
aH:
	ds = m.G1
	if ds == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		n = I
		o = an
		p = y
		q = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 0
		goto a
	}
	aa = bC
	goto z
aJ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bC = 0
	goto g
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	dg = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ao = df
	by = dg
	goto aB
aC:
	aT = by
	goto aD
aE:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bz = dp
	goto aF
aG:
	m.StepsLeft = b - 1
	dq = Fn4015(m, ao, 18088112)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aJ
	}
	aU = dq
	goto aH
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if dt != 0 {
		goto aK
	}
	du = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bA = du
aL:
	bC = bA
	goto g
aK:
	bA = aT
	goto aL
A:
	ab = T
	goto B
C:
	if ab != 0 {
		aq = I
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	ap = c + 12
	goto D
E:
	m.StepsLeft = b - 1
	dI = Fn8099(m, 3016, ap)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dJ = m.G1
	if dJ == bD {
		n = ap
		o = aa
		p = y
		q = ab
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = bD
		goto a
	}
	bE = dI
	goto F
G:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = dL & -3
	bU = bF
	ax = y
	ay = ab
	i = base.B2i32(bF != 0)
	goto M
I:
	bG = -1
	aV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bH = base.B2i32(aV != bG)
	if bH != 0 {
		bI = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = bI
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
		ar = aV + bI
		as = c + 12
		aW = bH
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	H = bG
	goto b
K:
	ac = 0
	dO = m.G1
	if dO == 2 {
		goto aM
	}
	at = ar
	au = as
	av = ac
	aw = ac
	K = aq
	bJ = ac
aN:
	dZ = m.G1
	if dZ == 2 {
		goto aO
	}
	aX = ac
aP:
	d6 = m.G1
	if d6 == 0 {
		goto aQ
	}
	z = bJ
	bL = ac
aR:
	d8 = m.G1
	if d8 == 0 {
		goto aS
	}
	aY = K
aT:
	d9 = m.G1
	bN = 0
	if base.B2i32(d9 == bN)|base.B2i32(aX == bN) != 0 {
		goto aU
	}
	aZ = aY
aV:
	ec = m.G1
	if ec == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aW:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aX == 1) != 0 {
		goto aX
	}
	bP = a0
aY:
	a1 = bP
h:
	eg = m.G1
	if eg == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		n = aq
		o = ar
		p = as
		q = aW
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 2
		goto a
	}
	bT = bS
	goto L
aM:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	dU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(J)+20))
	at = dT
	au = dU
	av = dV
	aw = dW
	K = dX
	bJ = dY
	goto aN
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	bS = 0
	goto i
aO:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aX = d5
	goto aP
aQ:
	d7 = m.G0
	bK = d7 - 16
	m.G0 = bK
	z = bK
	bL = base.B2i32(K == 0)
	goto aR
aS:
	if bL != 0 {
		a0 = K
		goto aW
	}
	cD = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cD)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hj = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hj
		bM = base.I32_wrap_i64(cD) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bM
		aY = bM
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	a1 = -1
	goto h
aU:
	m.StepsLeft = b - 1
	ea = Fn9684(m, at, au, av, aw, z)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bQ = aY
		bR = 0
		goto j
	}
	aZ = ea
	goto aV
aX:
	m.StepsLeft = b - 1
	ee = Fn9684(m, at, au, av, aw, 0)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ef = m.G1
	if ef == bO {
		bQ = a0
		bR = bO
		goto j
	}
	bP = ee
	goto aY
aZ:
	m.G0 = z + 16
	bS = a1
	goto i
N:
	es = base.B2i32(0 < i)
	if 0 < i {
		ad = es
		ae = i
		af = ax
		ag = ay
		goto c
	}
	bV = i + 1
	switch bV {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bV
		ae = i
		af = ax
		ag = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 73
	bm = i
	goto f
O:
	A = g + 20
	B = g + 16
	C = g + 12
	D = g + 8
	E = g + 4
	goto P
R:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	ew = *(*int32)(unsafe.Add(a, uint32(A)))
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	az = ex
	aA = ev
	aB = ew
	goto S
T:
	bZ = 0
	ez = m.G1
	if ez == 2 {
		goto a0
	}
	a3 = az
	a4 = aA
	a5 = aB
	b0 = bZ
a1:
	eI = m.G1
	if eI == 2 {
		goto a2
	}
	b1 = bZ
a3:
	eP = m.G1
	if eP == 0 {
		goto a4
	}
	a6 = a4
	aD = a5
	aE = b0
a5:
	eR = m.G1
	b2 = 0
	if base.B2i32(eR == b2)|base.B2i32(b1 == b2) != 0 {
		goto a6
	}
	aF = aD
a7:
	eU = m.G1
	if eU == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		n = az
		o = aA
		p = aB
		q = a2
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 3
		goto a
	}
	O = b6
	goto U
a0:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 16
	eD = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(aC)))
	eF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	a3 = eE
	a4 = eF
	a5 = eG
	b0 = eH
	goto a1
a9:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = a3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aE
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	b6 = 0
	goto k
a2:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	b1 = eO
	goto a3
a4:
	eQ = m.G0
	N = eQ - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a4
	a6 = N + 8
	aD = N + 4
	aE = N
	goto a5
a6:
	b3 = 1
	m.StepsLeft = b - 1
	eS = Fn9707(m, a3, a6, b3, aD)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == b3 {
		goto a9
	}
	aF = eS
	goto a7
a8:
	if aF != 0 {
		goto ba
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b5 = eV
bb:
	m.G0 = aE + 16
	b6 = b5
	goto k
ba:
	if aF == 76 {
		goto bc
	}
	b4 = aF
bd:
	*(*int32)(unsafe.Add(a, _consts[2])) = b4
	b5 = -1
	goto bb
bc:
	b4 = 8
	goto bd
V:
	if 0 <= O {
		H = O
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e7 != 0 {
		H = O
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if e8 != 6 {
		H = O
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E)))
	fa = *(*int32)(unsafe.Add(a, _consts[2]))
	fb = *(*int32)(unsafe.Add(a, uint32(aS)))
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	P = fc
	j = e9
	k = fa
	l = fb
	goto W
X:
	b7 = fd
	goto Y
Z:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 4) != 0 {
		goto be
	}
	a7 = ah
bf:
	fJ = m.G1
	if a7 != 0 {
		goto bg
	}
	cc = 1
bh:
	if cc == 0 {
		bm = j
		goto f
	}
	a8 = a7
	goto aa
be:
	ff = m.G1
	if ff == 2 {
		goto bi
	}
	aH = P
bj:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto bk
	}
	b8 = 0
bl:
	if base.B2i32(fm == 0)|base.B2i32(b8 == 0) != 0 {
		goto bm
	}
	b9 = aH
bn:
	fw = m.G1
	if fw == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fI = m.G1
	if fI == 1 {
		n = P
		o = j
		p = k
		q = l
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 4
		goto a
	}
	a7 = cb
	goto bf
bi:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aH = fl
	goto bj
bp:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + ca
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aH
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + ca
	cb = 0
	goto l
bk:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	b8 = ft
	goto bl
bm:
	m.StepsLeft = b - 1
	fu = Fn4015(m, aH, 18088112)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bp
	}
	b9 = fu
	goto bn
bo:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b9+136))))
	cb = fx
	goto l
bg:
	cc = fJ
	goto bh
ab:
	cd = 0
	fL = m.G1
	if fL == 2 {
		goto bq
	}
	aI = P
	cf = cd
br:
	fS = m.G1
	if fS != 0 {
		goto bs
	}
	a9 = 2
bt:
	fT = m.G1
	fU = m.G1
	if fU == 2 {
		goto bu
	}
	cg = cd
bv:
	if base.B2i32(fT == 0)|base.B2i32(cg == 0) != 0 {
		goto bw
	}
	ba = aI
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gf = m.G1
	if gf == 1 {
		n = P
		o = j
		p = k
		q = l
		r = a8
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 5
		goto a
	}
	ai = cj
	goto ac
bz:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aI
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = a9
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 8
	cj = 0
	goto m
bq:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aI = fQ
	cf = fR
	goto br
bs:
	a9 = cf
	goto bt
bu:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cg = f0
	goto bv
bw:
	m.StepsLeft = b - 1
	f1 = Fn4015(m, aI, 18088112)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bz
	}
	ba = f1
	goto bx
by:
	f4 = *(*int32)(unsafe.Add(a, uint32(ba+248)))
	if f4 != 0 {
		goto bA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba+244)))
	ch = f5
bB:
	cj = ch
	goto m
bA:
	ch = a9
	goto bB
ad:
	aj = a8
	goto ae
af:
	if aj != 0 {
		cl = ai
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	aJ = c + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	gj = Fn8099(m, 3016, aJ)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		n = aJ
		o = j
		p = k
		q = l
		r = aj
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 6
		goto a
	}
	ck = gj
	goto ai
aj:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cz = j
	G = base.B2i32(gm&-3 != 0)
	goto ap
al:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cm = base.B2i32(bb != -1)
	if cm != 0 {
		cn = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
		aK = bb + cn
		aL = c + 12
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	bi = -1
	aQ = cm
	goto d
an:
	ak = 0
	gq = m.G1
	if gq == 2 {
		goto bC
	}
	aM = aK
	aN = aL
	aO = ak
	aP = ak
	R = l
	co = ak
bD:
	gB = m.G1
	if gB == 2 {
		goto bE
	}
	bc = ak
bF:
	gI = m.G1
	if gI == 0 {
		goto bG
	}
	F = co
	cq = ak
bH:
	gK = m.G1
	if gK == 0 {
		goto bI
	}
	bd = R
bJ:
	gL = m.G1
	cs = 0
	if base.B2i32(gL == cs)|base.B2i32(bc == cs) != 0 {
		goto bK
	}
	be = bd
bL:
	gO = m.G1
	if gO == 0 {
		bg = be
		goto n
	}
	bf = be
bM:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bc == 1) != 0 {
		goto bN
	}
	cu = bf
bO:
	bg = cu
n:
	gS = m.G1
	if gS == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g2 = m.G1
	if g2 == 1 {
		n = aK
		o = aL
		p = k
		q = l
		r = aj
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 7
		goto a
	}
	cy = cx
	goto ao
bC:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 24
	gu = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	gw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aM = gv
	aN = gw
	aO = gx
	aP = gy
	R = gz
	co = gA
	goto bD
p:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cw
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 24
	cx = 0
	goto o
bE:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	bc = gH
	goto bF
bG:
	gJ = m.G0
	cp = gJ - 16
	m.G0 = cp
	F = cp
	cq = base.B2i32(R == 0)
	goto bH
bI:
	if cq != 0 {
		bf = R
		goto bM
	}
	cE = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cE)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		hk = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = hk
		cr = base.I32_wrap_i64(cE) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = cr
		bd = cr
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	bg = -1
	goto n
bK:
	m.StepsLeft = b - 1
	gM = Fn9684(m, aM, aN, aO, aP, F)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		cv = bd
		cw = 0
		goto p
	}
	be = gM
	goto bL
bN:
	m.StepsLeft = b - 1
	gQ = Fn9684(m, aM, aN, aO, aP, 0)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gR = m.G1
	if gR == ct {
		cv = bf
		cw = ct
		goto p
	}
	cu = gQ
	goto bO
bP:
	m.G0 = F + 16
	cx = bg
	goto o
aq:
	bh = base.B2i32(0 < G)
	if 0 < G {
		bj = G
		cB = bh
		goto at
	}
	if G != 0 {
		bi = G
		aQ = bh
		goto d
	}
	bk = bh
	bl = 73
	goto e
ar:
	cA = g4
	goto as
au:
	aR = -1
	g6 = base.B2i32(bj != aR)
	if bj != aR {
		bW = g6
		bX = aR
		bY = k
		a2 = l
		ah = aj
		goto Q
	}
	H = aR
	goto b
av:
	*(*int32)(unsafe.Add(a, _consts[2])) = bl
	goto aw
ax:
	cC = bm
	goto ay
az:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn5347(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bq, br, bs, bt, bu, bv, bw, c, bx, by, bz, bA, bB, bC, bD int32
	var d, bE, aj, bF, bG, bH, aP, aQ, aR, ak, bI, aS, bJ, bK, bL, bM int32
	var bN, bO, bP, w, bQ, bR, bS, bT, bU, bV, e, aT, E, F, G, h int32
	var bW, bX, bY, bZ, b0, b1, b2, i, b3, x, b4, b5, aU, aV, H, al int32
	var u, b6, I, aW, am, an, ao, b7, aX, b8, b9, aY, J, ca, aZ, cb int32
	var y, cc, ap, cd, ad, aq, g, ce, ar, cf, cg, ch, ci, cj, K, ck int32
	var cl, cm, cn, co, as, at, ae, a0, a1, cp, cq, cr, cs, ct, cu, cv int32
	var a2, cw, cx, au, a3, cy, cz, cA, av, aw, cB, a4, cC, cD, a5, cE int32
	var cF, cG, cH, cI, cJ, cK, L, cL, cM, cN, a6, a7, cO, f, cP, z int32
	var N, O, cQ, v, a8, cR, a9, P, ax, Q, R, cS, af, ay, az, cT int32
	var cU, cV, aA, cW, cX, A, cY, ba, cZ, bb, B, S, T, U, V, W int32
	var c0, c1, c2, bc, aB, aC, aD, aE, aF, c3, c4, ag, c5, c6, c7, bd int32
	var aG, aH, aI, aJ, aK, c8, c9, ah, da, db, dc, X, Y, Z, C, aa int32
	var ab, dd, de, df, be, bf, bg, bh, bi, bj, dg, dh, aL, di, dj, dk int32
	var j, k, l, n, o, p, q, r, s, dl, dm, dn, do, dp, dq, D int32
	var dr, ds, dt, bk, bl, bm, bn, du, aM, bo, dv, ac, ai, dw, dx, dy int32
	var aN, aO, dz, dA, dB, dC, dD, bp, dE, dF, dG, dH, dI int32
	var dJ, dK int64
	t = 0
	bq = m.G1
	if bq == 2 {
		goto h
	}
	c = l0
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	d = t
k:
	bE = m.G1
	if bE != 0 {
		goto l
	}
	aj = c
m:
	bF = base.B2i32(aj == 0)
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto n
	}
	if aj == 0 {
		ac = c
		ai = d
		goto b
	}
	if c&3 != 0 {
		ac = c
		ai = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&2048 != 0 {
		ac = c
		ai = d
		goto b
	}
	aQ = base.B2i32(aP&16415 != 16389)
o:
	if aQ != 0 {
		goto p
	}
	aR = 1
q:
	ak = 0
	bI = m.G1
	if base.B2i32(bI == ak)|base.B2i32(d == ak) != 0 {
		goto r
	}
	aS = ak
s:
	if aS != 0 {
		goto t
	}
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	aM = c
	bo = d
w:
	dv = m.G1
	if dv == 0 {
		goto x
	}
	ac = aM
	ai = bo
b:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(ai == 2) != 0 {
		goto y
	}
z:
	dy = m.G1
	if dy == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	c = bw
	goto i
c:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aO
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + bp
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aN
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bp
	m.StepsLeft = b
	return 0
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	d = bD
	goto k
l:
	aj = 1
	goto m
n:
	aQ = bF
	goto o
p:
	aR = bG
	goto q
r:
	aS = aR
	goto s
t:
	m.StepsLeft = b - 1
	Fn7558(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aN = c
		aO = 0
		goto c
	}
	goto u
v:
	bL = m.G1
	if bL == 2 {
		goto B
	}
	e = c
	aT = t
	E = t
	F = t
	G = t
	h = t
C:
	bW = m.G1
	if bW == 2 {
		goto D
	}
	i = t
E:
	b3 = m.G1
	if b3 != 0 {
		goto F
	}
	x = base.B2i32(e == 0)
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	H = x
	al = E
	u = F
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	an = al
	ao = G
K:
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(i == aX) != 0 {
		goto L
	}
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	aY = an
	J = ao
O:
	ca = m.G1
	if ca == 0 {
		goto P
	}
	ad = e
	aq = H
	g = aY
Q:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 1) != 0 {
		goto R
	}
	f = u
S:
	cP = m.G1
	if cP == 0 {
		goto T
	}
	P = ad
	ax = aq
	Q = J
	R = h
U:
	cS = m.G1
	if cS == 0 {
		goto V
	}
	az = ax
W:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
Y:
	cV = m.G1
	if cV == 0 {
		goto Z
	}
	aA = az
aa:
	cW = m.G1
	if cW == 0 {
		goto ab
	}
	B = P
	S = aA
	T = g
	U = f
	V = Q
	W = R
d:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 3) != 0 {
		goto ac
	}
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	bc = B
	aB = S
	aC = T
	aD = U
	aE = V
	aF = W
af:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
	ag = bc
ah:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 4) != 0 {
		goto ai
	}
aj:
	c7 = m.G1
	if c7 == 0 {
		goto ak
	}
	bd = ag
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
al:
	c8 = m.G1
	if c8 == 0 {
		goto am
	}
	ah = bd
an:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 5) != 0 {
		goto ao
	}
ap:
	dc = m.G1
	if dc == 0 {
		goto aq
	}
	X = ah
	Y = aG
	Z = aH
	C = aI
	aa = aJ
	ab = aK
e:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 6) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	be = X
	bf = Y
	bg = Z
	bh = C
	bi = aa
	bj = ab
au:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	aL = be
aw:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 7) != 0 {
		goto ax
	}
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = 1
	du = m.G1
	if du == bn {
		aN = bk
		aO = bn
		goto c
	}
	aM = bm
	bo = bl
	goto w
B:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 24
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = bQ
	aT = bR
	E = bS
	F = bV
	G = bT
	h = bU
	goto C
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = s
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = r
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	bk = j
	bl = q
	bm = 0
	goto f
D:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	i = b2
	goto E
F:
	x = aT
	goto G
H:
	if x != 0 {
		B = e
		S = x
		T = E
		U = F
		V = G
		W = h
		goto d
	}
	if e&3 != 0 {
		B = e
		S = x
		T = E
		U = F
		V = G
		W = h
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5&31 != 12 {
		B = e
		S = x
		T = E
		U = F
		V = G
		W = h
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aV = aU & -2
	H = aV
	al = aV
	u = aU
	goto I
J:
	I = al
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = base.B2i32(I == 17968336)
	if I == 17968336 {
		aY = I
		J = aW
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if am != 0 {
		I = am
		goto aA
	}
	an = am
	ao = aW
	goto K
L:
	m.StepsLeft = b - 1
	Fn4013(m, H, 17968336)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = c
		k = e
		l = H
		n = an
		o = u
		p = ao
		q = d
		r = h
		s = 0
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aZ = e + 20
	if u&1 == 0 {
		goto aB
	}
	y = aZ
aC:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(y+9))))
	if cc&2 != 0 {
		bc = e
		aB = H
		aC = y
		aD = u
		aE = J
		aF = h
		goto af
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if ap != 0 {
		bd = e
		aG = ap
		aH = y
		aI = u
		aJ = J
		aK = h
		goto al
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ad = cd
	aq = ap
	g = y
	goto Q
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = cb
	goto aC
R:
	ar = 0
	cf = m.G1
	if cf == 2 {
		goto aD
	}
	as = ad
	at = 20
	ae = 17968336
	a0 = ar
	a1 = ar
aE:
	cp = m.G1
	if cp == 2 {
		goto aF
	}
	a2 = ar
aG:
	cw = m.G1
	if cw == 0 {
		goto aH
	}
	av = a0
	aw = a1
aI:
	cB = m.G1
	a4 = 0
	if base.B2i32(cB == a4)|base.B2i32(a2 == a4) != 0 {
		goto aJ
	}
	a5 = ae
aK:
	cE = m.G1
	if cE == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = 1
	cO = m.G1
	if cO == a7 {
		j = c
		k = ad
		l = aq
		n = g
		o = u
		p = J
		q = d
		r = h
		s = a7
		goto a
	}
	f = a6
	goto S
aD:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	co = *(*int32)(unsafe.Add(a, uint32(K)+16))
	as = ck
	at = cl
	ae = cm
	a0 = co
	a1 = cn
	goto aE
aM:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = av
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	a6 = 0
	goto g
aF:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a2 = cv
	goto aG
aH:
	cx = m.G0
	au = cx - 16
	m.G0 = au
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a3
	cy = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+328)))
	av = cA
	aw = au
	goto aI
aJ:
	m.StepsLeft = b - 1
	cC = Fn4468(m, av, as, at, ae)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aM
	}
	a5 = cC
	goto aK
aL:
	m.G0 = aw + 16
	a6 = a5
	goto g
T:
	z = f + 20
	N = *(*int32)(unsafe.Add(a, uint32(f+16)))
	O = N & 1
	if O == 0 {
		goto aN
	}
	v = z
aO:
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(v+16))) = a8
	*(*int64)(unsafe.Add(a, uint32(v+8))) = 8589934592
	if f == a8 {
		X = z
		Y = v
		Z = g
		C = f
		aa = N
		ab = O
		goto e
	}
	if f&3 != 0 {
		X = z
		Y = v
		Z = g
		C = f
		aa = N
		ab = O
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR&31 != 12 {
		X = z
		Y = v
		Z = g
		C = f
		aa = N
		ab = O
		goto e
	}
	a9 = N & -2
	P = z
	ax = a9
	Q = a9
	R = O
	goto U
aN:
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	v = cQ
	goto aO
V:
	af = ax
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 17968336 {
		aA = af
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if ay != 0 {
		af = ay
		goto aP
	}
	az = ay
	goto W
X:
	m.StepsLeft = b - 1
	Fn4013(m, Q, 17968336)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = c
		k = P
		l = az
		n = g
		o = f
		p = Q
		q = d
		r = R
		s = 2
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if R == 0 {
		goto aQ
	}
	A = P
aR:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	if cY&2 != 0 {
		be = A
		bf = aA
		bg = g
		bh = f
		bi = Q
		bj = R
		goto au
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(A))) = dJ
	ba = g + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cZ
	bb = g + 8
	dK = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	bk = c
	bl = d
	bm = f
	goto f
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	A = cX
	goto aR
ac:
	m.StepsLeft = b - 1
	Fn4014(m, B, 16829731)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		j = c
		k = B
		l = S
		n = T
		o = U
		p = V
		q = d
		r = W
		s = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c4 = *(*int32)(unsafe.Add(a, _consts[60]))
	ag = c4
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3987(m, ag, 16984224, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		j = c
		k = ag
		l = aB
		n = aC
		o = aD
		p = aE
		q = d
		r = aF
		s = 4
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	c9 = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = c9
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3987(m, ah, 16983922, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = c
		k = ah
		l = aG
		n = aH
		o = aI
		p = aJ
		q = d
		r = aK
		s = 5
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn4014(m, C, 16829731)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = c
		k = X
		l = Y
		n = Z
		o = C
		p = aa
		q = d
		r = ab
		s = 6
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dh = *(*int32)(unsafe.Add(a, _consts[60]))
	aL = dh
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3987(m, aL, 16984224, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = c
		k = aL
		l = bf
		n = bg
		o = bh
		p = bi
		q = d
		r = bj
		s = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return aM
y:
	m.StepsLeft = b - 1
	Fn4097(m, ac)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aN = ac
		aO = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bR, bS, bT, bU, bV, ao, bW, bX, bY, N, e, a1, bZ, b0, b1 int32
	var b2, b3, b4, b5, A, b6, b7, a2, b8, a3, a4, B, b9, ca, cb, cc int32
	var cd, ce, r, cf, cg, O, P, ch, a5, a6, ci, cj, ck, Q, s, cl int32
	var cm, cn, co, cp, cq, ap, cr, cs, ct, R, a7, a8, cu, cv, cw, cx int32
	var cy, cz, cA, aq, cB, cC, ar, C, as, cD, a9, cE, cF, at, cG, cH int32
	var au, cI, ba, cJ, cK, cL, cM, cN, S, cO, cP, cQ, cR, av, aw, T int32
	var bb, cS, cT, cU, cV, cW, cX, cY, bc, cZ, c0, ax, ay, c1, bd, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, U, db, dc, dd, be, de, df, bf int32
	var bg, dg, dh, di, dj, dk, dl, az, dm, dn, do, bh, dp, dq, aA, dr int32
	var ds, dt, du, dv, V, dw, dx, dy, dz, W, D, h, bi, dA, dB, dC int32
	var dD, dE, dF, dG, j, dH, dI, bj, k, dJ, bk, aB, dK, dL, dM, dN int32
	var dO, aC, dP, dQ, dR, X, Y, E, dS, dT, dU, dV, dW, dX, dY, i int32
	var dZ, bl, aD, d0, d1, Z, d2, d3, bm, d4, c, d5, d6, F, d7, bn int32
	var d8, d9, ea, bo, t, eb, ec, aE, ed, bp, bq, aa, ee, ef, eg, ab int32
	var eh, G, aF, ei, ej, ek, H, el, em, aG, en, eo, ep, aH, eq, br int32
	var bs, bt, er, es, et, bu, ac, eu, l, n, o, p, ev, ew, ex, ey int32
	var ez, eA, aI, eB, eC, eD, bv, eE, ad, eF, aJ, eG, eH, eI, eJ, eK int32
	var aK, eL, eM, eN, f, bw, aL, eO, eP, eQ, eR, eS, eT, eU, aM, eV int32
	var eW, bx, by, eX, aN, aO, eY, bz, aP, eZ, e0, q, e1, aQ, e2, e3 int32
	var e4, e5, bA, e6, bB, bC, e7, bD, bE, bF, e8, e9, fa, fb, fc, fd int32
	var aR, fe, ff, fg, aS, bG, fh, aT, fi, bH, aU, fj, fk, fl, d, fm int32
	var ae, fn, bI, bJ, fo, fp, fq, af, u, fr, bK, fs, ft, fu, fv, fw int32
	var aV, fx, fy, fz, I, aW, bL, fA, fB, fC, fD, fE, fF, fG, bM, fH int32
	var J, fI, bN, bO, fJ, fK, ag, fL, bP, fM, fN, ah, fO, fP, fQ, fR int32
	var fS, fT, aX, fU, fV, fW, aY, fX, ai, fY, fZ, aj, f0, f1, f2, bQ int32
	var f3, v, K, L, f4, aZ, f5, f6, f7, f8, w, x, y, z, f9, ga int32
	var gb, gc, gd, ge, ak, gf, gg, gh, gi, gj, gk, gl, al, am, an, gm int32
	var gn, gp, gq, gr, gs, a0, gt, gu, gv int32
	_, _, _ = ci, c2, f6
	g = 0
	bR = m.G1
	if bR == 2 {
		goto s
	}
	N = l0
	e = l1
	a1 = g
t:
	bZ = m.G1
	if bZ == 2 {
		goto u
	}
	A = g
v:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
	a3 = g
	a4 = g
	B = a1
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	O = N
	P = e
z:
	ch = m.G1
	a5 = 0
	if base.B2i32(ch == a5)|base.B2i32(A == a5) != 0 {
		goto A
	}
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	Q = O
	s = P
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
F:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(A == 2) != 0 {
		goto G
	}
H:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(A == 3) != 0 {
		goto I
	}
J:
	gl = m.G1
	if gl == 0 {
		goto K
	}
	m.StepsLeft = b
	return
s:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	bX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	N = bW
	e = bX
	a1 = bY
	goto t
d:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = an
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = al
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = B
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	m.StepsLeft = b
	return
u:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	A = b5
	goto v
w:
	b7 = m.G0
	a2 = b7 - 16
	m.G0 = a2
	b8 = *(*int32)(unsafe.Add(a, _consts[62]))
	a3 = 1
	a4 = base.B2i32(b8 == e)
	B = a2
	goto x
y:
	if a4 != 0 {
		r = a3
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, _consts[45]))
	if e == ca {
		goto L
	}
	cb = *(*int32)(unsafe.Add(a, _consts[63]))
	if e == cb {
		goto M
	}
	cc = *(*int32)(unsafe.Add(a, _consts[64]))
	if e == cc {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, _consts[65]))
	if e == cd {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, _consts[66]))
	if ce != e {
		Q = N
		s = e
		goto D
	}
	r = 11
c:
	*(*uint8)(unsafe.Add(a, uint32(B)+15)) = uint8(r)
	cf = *(*int32)(unsafe.Add(a, uint32(N+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	O = cg
	P = B + 15
	goto z
L:
	r = 3
	goto c
M:
	r = 5
	goto c
N:
	r = 7
	goto c
O:
	r = 9
	goto c
A:
	a6 = 1
	m.StepsLeft = b - 1
	ci = Fn7559(m, O, P, a6)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == a6 {
		al = O
		am = P
		an = 0
		goto d
	}
	goto B
C:
	m.G0 = B + 16
	m.StepsLeft = b
	return
E:
	cm = m.G1
	if cm == 2 {
		goto P
	}
	R = s
	a7 = g
	a8 = g
Q:
	cu = m.G1
	if cu == 2 {
		goto R
	}
	aq = g
S:
	cB = m.G1
	if cB == 0 {
		goto T
	}
	C = a7
	as = a8
U:
	cD = m.G1
	a9 = 0
	if base.B2i32(cD == a9)|base.B2i32(aq == a9) != 0 {
		goto V
	}
	at = R
W:
	cG = m.G1
	if cG == 0 {
		goto X
	}
	au = at
Y:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aq == 1) != 0 {
		goto Z
	}
aa:
	df = m.G1
	if df == 0 {
		goto ab
	}
k:
	bh = 1
	dp = m.G1
	if dp == bh {
		al = Q
		am = s
		an = bh
		goto d
	}
	goto F
P:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 12
	cq = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ap)))
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	R = cr
	a7 = cs
	a8 = ct
	goto Q
l:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bg
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bf
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = as
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	goto k
R:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aq = cA
	goto S
T:
	cC = m.G0
	ar = cC - 272
	m.G0 = ar
	C = ar
	as = ar + 16
	goto U
V:
	m.StepsLeft = b - 1
	cE = Fn4597(m, as, 256, R)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		bf = R
		bg = 0
		goto l
	}
	at = cE
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	cH = *(*int32)(unsafe.Add(a, _consts[67]))
	au = cH
	goto Y
Z:
	ba = 0
	cJ = m.G1
	if cJ == 2 {
		goto ac
	}
	av = au
	aw = 16999523
	T = C
	bb = ba
ad:
	cS = m.G1
	if cS == 2 {
		goto ae
	}
	bc = ba
af:
	cZ = m.G1
	if cZ == 0 {
		goto ag
	}
	ay = bb
ah:
	c1 = m.G1
	bd = 0
	if base.B2i32(c1 == bd)|base.B2i32(bc == bd) != 0 {
		goto ai
	}
aj:
	c4 = m.G1
	if c4 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = 1
	de = m.G1
	if de == be {
		bf = au
		bg = be
		goto l
	}
	goto aa
ac:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	cP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = cO
	aw = cP
	T = cQ
	bb = cR
	goto ad
al:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ay
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	goto m
ae:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bc = cY
	goto af
ag:
	c0 = m.G0
	ax = c0 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = T
	ay = ax
	goto ah
ai:
	m.StepsLeft = b - 1
	c2 = Fn9671(m, av, aw, T)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto al
	}
	goto aj
ak:
	m.G0 = ay + 16
	goto m
ab:
	m.G0 = C + 272
	goto k
G:
	aA = 0
	dr = m.G1
	if dr == 2 {
		goto am
	}
	W = s
	D = aA
	h = aA
	bi = g
an:
	dA = m.G1
	if dA == 2 {
		goto ao
	}
	j = aA
ap:
	dH = m.G1
	if dH == 0 {
		goto aq
	}
	k = bi
ar:
	dJ = m.G1
	bk = 0
	if base.B2i32(dJ == bk)|base.B2i32(j == bk) != 0 {
		goto as
	}
	ad = W
at:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(j == 1) != 0 {
		goto au
	}
	aT = ad
av:
	fi = m.G1
	if fi == 0 {
		goto aw
	}
	aU = aT
ax:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(j == 2) != 0 {
		goto ay
	}
	d = aU
az:
	fm = m.G1
	if fm != 0 {
		goto aA
	}
	ae = base.B2i32(d == 0)
aB:
	fn = m.G1
	if fn == 0 {
		goto aC
	}
	af = ae
	u = h
aD:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(j == 3) != 0 {
		goto aE
	}
	ai = af
aF:
	fY = m.G1
	if fY == 0 {
		goto aG
	}
	aj = ai
aH:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(j == 4) != 0 {
		goto aI
	}
	bQ = d
aJ:
	f3 = m.G1
	if f3 == 0 {
		goto n
	}
	v = bQ
	K = aj
	L = u
e:
	f4 = m.G1
	if f4 != 0 {
		goto aK
	}
	aZ = k + 8
aL:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(j == 5) != 0 {
		goto aM
	}
n:
	f8 = m.G1
	if f8 == 0 {
		goto aN
	}
o:
	gi = m.G1
	if gi == 1 {
		al = Q
		am = s
		an = 2
		goto d
	}
	goto H
am:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(V)))
	dx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = dw
	D = dz
	h = dy
	bi = dx
	goto an
b:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = z
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = y
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	goto o
ao:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	j = dG
	goto ap
aq:
	dI = m.G0
	bj = dI - 16
	m.G0 = bj
	k = bj
	goto ar
as:
	aB = 0
	dK = m.G1
	if dK == 2 {
		goto aO
	}
	X = W
	Y = aB
	E = aB
aP:
	dS = m.G1
	if dS == 2 {
		goto aQ
	}
	i = aB
aR:
	dZ = m.G1
	bl = 0
	if base.B2i32(dZ == bl)|base.B2i32(i == bl) != 0 {
		goto aS
	}
	Z = X
aT:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 1) != 0 {
		goto aU
	}
	c = Z
aV:
	d5 = m.G1
	if d5 == 0 {
		goto aW
	}
	F = Y
aX:
	d7 = m.G1
	if F != 0 {
		goto aY
	}
	bn = 1
aZ:
	if bn != 0 {
		goto a0
	}
	t = F
a1:
	eb = m.G1
	if eb == 0 {
		goto a2
	}
	aE = E
a3:
	ed = m.G1
	if ed|aE == 0 {
		goto a4
	}
	aa = aE
a5:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 3) != 0 {
		goto a6
	}
	ab = t
a7:
	eh = m.G1
	if eh == 0 {
		goto a8
	}
	G = ab
	aF = aa
a9:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 4) != 0 {
		goto ba
	}
	H = aF
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
	aG = G
bd:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 5) != 0 {
		goto be
	}
	aH = aG
bf:
	eq = m.G1
	if aH != 0 {
		goto bg
	}
	br = 1
bh:
	if br == 0 {
		ac = c
		goto f
	}
	bs = aH
	bt = H
bi:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 6) != 0 {
		goto bj
	}
	bu = c
bk:
	ac = bu
f:
	eu = m.G1
	if eu == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eE = m.G1
	if eE == 1 {
		w = W
		x = D
		y = h
		z = 0
		goto b
	}
	ad = bv
	goto at
aO:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	X = dP
	Y = dR
	E = dQ
	goto aP
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = p
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = o
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	bv = 0
	goto p
aQ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	i = dY
	goto aR
aS:
	aD = 0
	m.StepsLeft = b - 1
	d0 = Fn8706(m, X, 2865, aD, aD)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		l = X
		n = Y
		o = E
		p = aD
		goto a
	}
	Z = d0
	goto aT
aU:
	m.StepsLeft = b - 1
	d3 = Fn7580(m, Z)
	a = m.M
	b = m.StepsLeft
	bm = 1
	d4 = m.G1
	if d4 == bm {
		l = Z
		n = Y
		o = E
		p = bm
		goto a
	}
	c = d3
	goto aV
aW:
	m.StepsLeft = b - 1
	d6 = Fn3615(m)
	a = m.M
	b = m.StepsLeft
	F = d6
	goto aX
aY:
	bn = d7
	goto aZ
a0:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 2) != 0 {
		goto bm
	}
	bo = F
bn:
	t = bo
	goto a1
bm:
	m.StepsLeft = b - 1
	d9 = Fn3611(m)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		l = c
		n = F
		o = E
		p = 2
		goto a
	}
	bo = d9
	goto bn
a2:
	ec = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aE = base.B2i32(ec != 1)
	goto a3
a4:
	m.StepsLeft = b - 1
	bp = Fn3559(m, t)
	a = m.M
	b = m.StepsLeft
	bq = base.B2i32(bp == 0)
	if bp == 0 {
		G = t
		aF = bq
		goto a9
	}
	aa = bq
	goto a5
a6:
	m.StepsLeft = b - 1
	ef = Fn7536(m, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		l = c
		n = t
		o = aa
		p = 3
		goto a
	}
	ab = ef
	goto a7
a8:
	if ab == 0 {
		bs = ab
		bt = aa
		goto bi
	}
	ac = c
	goto f
ba:
	m.StepsLeft = b - 1
	ej = Fn3564(m, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		l = c
		n = G
		o = aF
		p = 4
		goto a
	}
	H = ej
	goto bb
bc:
	em = base.B2i32(G == H)
	if G == H {
		ac = c
		goto f
	}
	aG = em
	goto bd
be:
	m.StepsLeft = b - 1
	eo = Fn7536(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		l = c
		n = aG
		o = H
		p = 5
		goto a
	}
	aH = eo
	goto bf
bg:
	br = eq
	goto bh
bj:
	m.StepsLeft = b - 1
	es = Fn7653(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		l = c
		n = bs
		o = bt
		p = 6
		goto a
	}
	bu = es
	goto bk
bl:
	bv = ac
	goto p
au:
	aJ = 0
	eG = m.G1
	if eG == 2 {
		goto bo
	}
	f = ad
	bw = aJ
	aL = aJ
bp:
	eO = m.G1
	if eO == 2 {
		goto bq
	}
	aM = aJ
br:
	eV = m.G1
	if eV == 0 {
		goto bs
	}
	aO = bw
bt:
	eY = m.G1
	bz = 0
	if base.B2i32(eY == bz)|base.B2i32(aM == bz) != 0 {
		goto bu
	}
	q = aO
bv:
	e1 = m.G1
	if e1 != 0 {
		goto bw
	}
	aQ = base.B2i32(q == 0)
bx:
	e2 = m.G1
	if e2 == 0 {
		goto by
	}
bz:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aM == 1) != 0 {
		goto bA
	}
	bB = q
bB:
	bC = bB
bC:
	e7 = m.G1
	if e7 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bG = 1
	fh = m.G1
	if fh == bG {
		w = ad
		x = D
		y = h
		z = bG
		goto b
	}
	aT = aS
	goto av
bo:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(aK)))
	eM = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	f = eL
	bw = eN
	aL = eM
	goto bp
q:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bF
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = f
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bE
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	aS = 0
	goto g
bq:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aM = eU
	goto br
bs:
	eW = base.B2i32(f == 0)
	if f == 0 {
		aN = eW
		goto h
	}
	bx = f & 3
	if bx != 0 {
		aN = bx
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	eX = base.B2i32(by&31 != 5)
	if by&31 != 5 {
		aN = eX
		goto h
	}
	aS = f
	goto g
h:
	aO = aN
	goto bt
bu:
	aP = 0
	m.StepsLeft = b - 1
	eZ = Fn8619(m, f, 3473, aP, aP)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bD = aO
		bE = aL
		bF = aP
		goto q
	}
	q = eZ
	goto bv
bw:
	aQ = aL
	goto bx
by:
	if aQ != 0 {
		goto r
	}
	if q&3 != 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e3&31 == 5 {
		bC = q
		goto bC
	}
r:
	goto bz
bA:
	m.StepsLeft = b - 1
	e5 = Fn6066(m, f)
	a = m.M
	b = m.StepsLeft
	bA = 1
	e6 = m.G1
	if e6 == bA {
		bD = q
		bE = aQ
		bF = bA
		goto q
	}
	bB = e5
	goto bB
bD:
	aS = bC
	goto g
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aT
	bH = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bH
	aU = bH
	goto ax
ay:
	m.StepsLeft = b - 1
	fk = Fn6641(m)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		w = aU
		x = D
		y = h
		z = 2
		goto b
	}
	d = fk
	goto az
aA:
	ae = D
	goto aB
aC:
	if ae != 0 {
		v = d
		K = ae
		L = h
		goto e
	}
	bI = d & 3
	if bI != 0 {
		v = d
		K = bI
		L = h
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	fo = base.B2i32(bJ&31 != 11)
	if bJ&31 != 11 {
		v = d
		K = fo
		L = h
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, _consts[69]))
	fq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	af = fq
	u = fp
	goto aD
aE:
	bK = 0
	fs = m.G1
	if fs == 2 {
		goto bE
	}
	I = af
	aW = u
	bL = bK
bF:
	fA = m.G1
	if fA == 2 {
		goto bG
	}
	bM = bK
bH:
	fH = m.G1
	if fH == 0 {
		goto bI
	}
	J = bL
bJ:
	fI = m.G1
	bN = 0
	if base.B2i32(fI == bN)|base.B2i32(bM == bN) != 0 {
		goto bK
	}
	ag = I
bL:
	fL = m.G1
	if fL == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fX = m.G1
	if fX == 1 {
		w = d
		x = af
		y = u
		z = 3
		goto b
	}
	ai = aY
	goto aF
bE:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 12
	fw = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(aV)))
	fy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	I = fx
	aW = fy
	bL = fz
	goto bF
bN:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bO
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = I
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = J
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	aY = 0
	goto i
bG:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bM = fG
	goto bH
bI:
	if I != 0 {
		J = 0
		goto bJ
	}
	aY = 1
	goto i
bK:
	bO = 0
	m.StepsLeft = b - 1
	fJ = Fn8612(m, I, aW, bO)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto bN
	}
	ag = fJ
	goto bL
bM:
	if ag == 0 {
		ah = J
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if bP == 0 {
		ah = J
		goto j
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if fM&15 == 7 {
		ah = J
		goto j
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(uint32(fN)>>20) & 1
j:
	aY = ah
	goto i
aG:
	fZ = base.B2i32(ai == 0)
	if ai == 0 {
		v = d
		K = fZ
		L = u
		goto e
	}
	aj = k + 8
	goto aH
aI:
	m.StepsLeft = b - 1
	f1 = Fn5075(m, 2, aj, d)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		w = d
		x = aj
		y = u
		z = 4
		goto b
	}
	bQ = f1
	goto aJ
aK:
	aZ = K
	goto aL
aM:
	m.StepsLeft = b - 1
	f6 = Fn5074(m, v, 2, aZ)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		w = v
		x = aZ
		y = L
		z = 5
		goto b
	}
	goto n
aN:
	m.G0 = k + 16
	goto o
I:
	m.StepsLeft = b - 1
	Fn4007(m, 16803762, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		al = Q
		am = s
		an = 3
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bs = Fn5408(m, i, o, p, 18, ah, ah)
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
	Fn5438(m, i, x, y, 0, c)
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
	bA = Fn5411(m, i, o, p, 56, aI, P)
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
	bE = Fn5411(m, i, o, p, 64, aK, Q)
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
	Fn5613(m, i, c, x, y, E)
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
	bM = Fn5411(m, i, o, p, 64, aM, R)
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
	bR = Fn5411(m, i, o, p, 15, aR, h)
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
func Fn5621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b2, b3, b4, b5, b6, p, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, s, c, z, aS, aT, S, A, K, B, C, ch, ci, cj, ck, cl int32
	var cm, cn, d, co, cp, t, u, cq, aU, aV, av, aW, cr, aX, aY, aw int32
	var ax, cs, aZ, ct, cu, ay, cv, a0, a1, a2, cw, a3, a4, cx, a5, a6 int32
	var Y, az, aA, cy, cz, a7, cA, aB, cB, D, a8, Z, cC, a9, cD, aa int32
	var v, cE, ba, cF, cG, cH, cI, cJ, bb, cK, cL, ab, bc, cM, cN, cO int32
	var cP, cQ, cR, cS, bd, cT, cU, aC, cV, be, cW, cX, bf, cY, cZ, c0 int32
	var c1, c2, c3, c4, bg, c5, c6, c7, bh, c8, E, c9, da, ac, db, bi int32
	var bj, bk, T, U, L, bl, bm, aD, dc, dd, de, V, ad, df, dg, dh int32
	var F, di, dj, ae, dk, dl, dm, bn, dn, bo, af, bp, bq, br, bs, bt int32
	var aE, aF, aG, aH, aI, aJ, do, dp, dq, aK, dr, w, N, bu, bv, bw int32
	var ag, bx, aL, ah, ds, by, dt, du, ai, aj, W, x, dv, aM, dw, dx int32
	var dy, dz, dA, ak, dB, dC, dD, dE, al, O, bz, bA, dF, dG, dH, dI int32
	var dJ, dK, dL, aN, dM, dN, bB, am, an, dO, bC, dP, dQ, y, dR, bD int32
	var bE, dS, dT, bF, aO, aP, dU, dV, bG, dW, dX, dY, dZ, bH, bI, bJ int32
	var bK, d0, d1, d2, d3, d4, d5, ao, d6, d7, d8, bL, d9, G, ea, eb int32
	var ap, ec, bM, P, bN, H, bO, bP, Q, ed, ee, aQ, ef, eg, aq, ar int32
	var as, eh, ei, ej, I, ek, el, at, R, em, en, eo, X, ep, eq, er int32
	var es, et, bQ, au, bR, bS, bT, bU, bV, bW, bX, aR, bY, bZ, b0, eu int32
	var ev, ew, b1, J, ex, e, f, g, h, i, j, k, l, n, o, ey int32
	var ez, eA, eB, eC, eD, q, eE, eF, eG int32
	_, _ = dV, er
	r = 0
	b2 = m.G1
	if b2 == 2 {
		goto h
	}
	s = l0
	c = l1
	z = l2
	aS = r
	aT = r
	S = r
	A = r
	K = r
	B = r
	C = r
i:
	ch = m.G1
	if ch == 2 {
		goto j
	}
	d = r
k:
	co = m.G1
	if co == 0 {
		goto l
	}
	t = aS
	u = aT
m:
	cq = m.G1
	if cq == 0 {
		goto n
	}
	aw = t
	ax = u
o:
	cs = m.G1
	aZ = 0
	if base.B2i32(cs == aZ)|base.B2i32(d == aZ) != 0 {
		goto p
	}
	ay = s
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	a0 = ay
	a1 = aw
	a2 = ax
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	a5 = a1
	a6 = a2
u:
	Y = a0
	az = a5
	aA = a6
v:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	aB = Y
x:
	cB = m.G1
	if cB == 0 {
		goto y
	}
	D = aB
	a8 = az
	Z = aA
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	aa = a8
	v = S
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	E = K
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	ac = aa
F:
	db = m.G1
	if db == 0 {
		goto G
	}
	bj = c
	bk = ac
	T = B
H:
	U = bj
	L = bk
	bl = Z
	bm = A
	aD = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto J
	}
	V = bl
	ad = bm
K:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	F = ad
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	ae = aD
O:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	bn = V
Q:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	br = U
	bs = L
	bt = bn
S:
	aE = br
	aF = bs
	aG = bt
	aH = F
	aI = T
	aJ = ae
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aK = D
V:
	dr = m.G1
	if dr == 0 {
		goto W
	}
	w = aK
	N = aE
	bu = aF
	bv = aG
	bw = v
	ag = aH
	bx = E
	aL = aI
	ah = aJ
X:
	ds = m.G1
	if ds == 0 {
		goto Y
	}
	ai = bu
	aj = bv
	W = bw
	x = bx
Z:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	G = aL
ab:
	ea = m.G1
	if ea == 0 {
		goto ac
	}
	ap = aj
ad:
	ec = m.G1
	if ec == 0 {
		goto ae
	}
	bM = ag
	P = ah
af:
	bN = N
	H = ai
	bO = ap
	bP = W
	Q = bM
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	aq = bN
	ar = bO
	as = bP
ai:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	I = as
ak:
	ek = m.G1
	if ek == 0 {
		goto al
	}
	at = aq
	R = ar
am:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	X = at
ao:
	ep = m.G1
	if base.B2i32(ep == 0)&base.B2i32(X == 10) != 0 {
		J = R
		goto b
	}
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
aq:
	et = m.G1
	if et == 0 {
		goto ar
	}
	bT = X
	bU = H
	bV = Q
as:
	bW = bT
	bX = bU
	aR = R
	bY = I
	bZ = bV
	b0 = P
at:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 10) != 0 {
		goto au
	}
	b1 = aR
av:
	J = b1
b:
	ex = m.G1
	if ex == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 40
	b6 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s = b7
	c = cg
	z = b8
	aS = b9
	aT = ca
	S = cb
	A = cc
	K = cd
	B = ce
	C = cf
	goto i
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = o
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = n
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 40
	m.StepsLeft = b
	return 0
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	d = cn
	goto k
l:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t = cp - 6
	u = 10
	goto m
n:
	switch t {
	case 0:
		D = s
		a8 = t
		Z = u
		goto z
	default:
		J = u
		goto b
	case 46, 49, 63, 77, 102, 118, 120, 131, 133, 138, 139:
		aX = t
		aY = u
	case 60:
		w = s
		N = c
		bu = t
		bv = u
		bw = S
		ag = A
		bx = K
		aL = B
		ah = C
		goto X
	case 79:
		goto ax
	case 80:
		a0 = s
		a1 = t
		a2 = u
		goto s
	case 81:
		goto ay
	case 136:
		Y = s
		az = t
		aA = u
		goto v
	}
az:
	aw = aX
	ax = aY
	goto o
c:
	aW = 10
	cr = base.B2i32(av&2 == 0)
	if av&2 == 0 {
		J = aW
		goto b
	}
	aX = cr
	aY = aW
	goto az
ax:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if aV&8192 == 0 {
		av = aV
		goto c
	}
	m.StepsLeft = b
	return 10
ay:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if aU&4 == 0 {
		av = aU
		goto c
	}
	m.StepsLeft = b
	return 10
p:
	m.StepsLeft = b - 1
	ct = Fn5463(m, s, c, z)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		e = s
		f = c
		g = aw
		h = ax
		i = S
		j = A
		k = K
		l = B
		n = C
		o = 0
		goto a
	}
	ay = ct
	goto q
r:
	m.StepsLeft = b
	return ay
t:
	a3 = 10
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cx = base.B2i32(a4&16 == 0)
	if a4&16 == 0 {
		J = a3
		goto b
	}
	a5 = cx
	a6 = a3
	goto u
w:
	m.StepsLeft = b - 1
	cz = Fn5470(m, Y, c, z)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cA = m.G1
	if cA == a7 {
		e = Y
		f = c
		g = az
		h = aA
		i = S
		j = A
		k = K
		l = B
		n = C
		o = a7
		goto a
	}
	aB = cz
	goto x
y:
	m.StepsLeft = b
	return aB
A:
	a9 = c + 16
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	aa = cD
	v = a9
	goto B
C:
	ba = 0
	cF = m.G1
	if cF == 2 {
		goto aA
	}
	ab = aa
	bc = ba
aB:
	cM = m.G1
	if cM == 2 {
		goto aC
	}
	bd = ba
aD:
	cT = m.G1
	if cT == 0 {
		goto aE
	}
	aC = bc
aF:
	cV = m.G1
	be = 0
	if base.B2i32(cV == be)|base.B2i32(bd == be) != 0 {
		goto aG
	}
	bf = ab
aH:
	cY = m.G1
	if cY == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c8 = m.G1
	if c8 == 1 {
		e = D
		f = c
		g = aa
		h = Z
		i = v
		j = A
		k = K
		l = B
		n = C
		o = 2
		goto a
	}
	E = bh
	goto D
aA:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	cL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ab = cK
	bc = cL
	goto aB
aJ:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ab
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aC
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	bh = 0
	goto d
aC:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bd = cS
	goto aD
aE:
	cU = *(*int32)(unsafe.Add(a, _consts[45]))
	aC = cU
	goto aF
aG:
	m.StepsLeft = b - 1
	cW = Fn3057(m, aC, ab)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aJ
	}
	bf = cW
	goto aH
aI:
	bh = bf
	goto d
E:
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = base.B2i32(da == 0)
	goto F
G:
	if ac != 0 {
		aE = c
		aF = ac
		aG = Z
		aH = A
		aI = B
		aJ = C
		goto T
	}
	bi = 0
	bj = bi
	bk = bi
	T = c + 20
	goto H
J:
	dd = *(*int32)(unsafe.Add(a, uint32(T)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+L)))
	V = 10
	ad = de
	goto K
L:
	m.StepsLeft = b - 1
	dg = Fn5621(m, D, ad, z)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		e = D
		f = U
		g = L
		h = V
		i = v
		j = ad
		k = E
		l = T
		n = aD
		o = 3
		goto a
	}
	F = dg
	goto M
N:
	dj = base.B2i32(F == 10)
	if F == 10 {
		J = V
		goto b
	}
	ae = dj
	goto O
P:
	m.StepsLeft = b - 1
	dl = Fn3071(m, E, F)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		e = D
		f = U
		g = L
		h = V
		i = v
		j = F
		k = E
		l = T
		n = ae
		o = 4
		goto a
	}
	bn = dl
	goto Q
R:
	bo = L + 4
	af = U + 1
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = base.B2i32(uint32(af) < uint32(bp))
	if uint32(af) < uint32(bp) {
		U = af
		L = bo
		bl = bq
		bm = F
		aD = ae
		goto I
	}
	br = af
	bs = bo
	bt = bq
	goto S
U:
	m.StepsLeft = b - 1
	dp = Fn6652(m, E)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		e = D
		f = aE
		g = aF
		h = aG
		i = v
		j = aH
		k = E
		l = aI
		n = aJ
		o = 5
		goto a
	}
	aK = dp
	goto V
W:
	m.StepsLeft = b
	return aK
Y:
	by = N + 24
	dt = *(*int32)(unsafe.Add(a, uint32(by)))
	du = *(*int32)(unsafe.Add(a, _consts[70]))
	ai = 0
	aj = du
	W = dt
	x = by
	goto Z
aa:
	aM = 0
	dw = m.G1
	if dw == 2 {
		goto aK
	}
	al = aj
	O = W
	bz = aM
	bA = aM
aL:
	dF = m.G1
	if dF == 2 {
		goto aM
	}
	aN = aM
aN:
	dM = m.G1
	if dM == 0 {
		goto aO
	}
	am = bz
	an = bA
aP:
	dO = m.G1
	bC = 0
	if base.B2i32(dO == bC)|base.B2i32(aN == bC) != 0 {
		goto aQ
	}
	y = al
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	bE = am
aT:
	dS = m.G1
	if dS == 0 {
		goto aU
	}
	aO = bE
	aP = an
aV:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aN == 1) != 0 {
		goto aW
	}
aX:
	dX = m.G1
	if dX == 0 {
		goto aY
	}
e:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d9 = m.G1
	if d9 == 1 {
		e = w
		f = N
		g = ai
		h = aj
		i = W
		j = ag
		k = x
		l = aL
		n = ah
		o = 6
		goto a
	}
	G = bL
	goto ab
aK:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	dC = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = dB
	O = dE
	bz = dC
	bA = dD
	goto aL
g:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bJ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bL = 0
	goto f
aM:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aN = dL
	goto aN
aO:
	dN = base.B2i32(uint32(O) < 5)
	if uint32(O) < 5 {
		goto a0
	}
	bB = 40
a1:
	am = bB
	an = dN
	goto aP
a0:
	bB = O<<3 + 20
	goto a1
aQ:
	m.StepsLeft = b - 1
	dP = Fn4457(m, al, 8, am)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bH = al
		bI = am
		bJ = an
		bK = 0
		goto g
	}
	y = dP
	goto aR
aS:
	bD = y + 12
	*(*int64)(unsafe.Add(a, uint32(bD))) = 2
	bE = bD
	goto aT
aU:
	if an != 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if dT&16777216 != 0 {
		goto a2
	}
	bF = 17967488
a3:
	aO = bF
	aP = y + 16
	goto aV
a2:
	bF = 17967376
	goto a3
aW:
	m.StepsLeft = b - 1
	dV = Fn7444(m, aP, aO, O)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dW = m.G1
	if dW == bG {
		bH = y
		bI = aO
		bJ = aP
		bK = bG
		goto g
	}
	goto aX
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dY | 32768
	goto e
aZ:
	bL = y
	goto f
ac:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = base.B2i32(eb == 0)
	goto ad
ae:
	if ap != 0 {
		bW = N
		bX = ai
		aR = ap
		bY = W
		bZ = ag
		b0 = ah
		goto at
	}
	bM = 0
	P = N + 28
	goto af
ah:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(H+ee)))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if ef == 8 {
		eg = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
		aq = aQ
		ar = 10
		as = eg
		goto ai
	}
	m.StepsLeft = b
	return 10
aj:
	m.StepsLeft = b - 1
	ei = Fn5621(m, w, as, z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		e = w
		f = aq
		g = H
		h = ar
		i = as
		j = Q
		k = x
		l = G
		n = P
		o = 7
		goto a
	}
	I = ei
	goto ak
al:
	if I == 10 {
		J = ar
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	at = el
	R = 10
	goto am
an:
	m.StepsLeft = b - 1
	en = Fn5621(m, w, at, z)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		e = w
		f = at
		g = H
		h = R
		i = I
		j = Q
		k = x
		l = G
		n = P
		o = 8
		goto a
	}
	X = en
	goto ao
ap:
	m.StepsLeft = b - 1
	er = Fn4769(m, G, I, X)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		e = w
		f = X
		g = H
		h = R
		i = I
		j = Q
		k = x
		l = G
		n = P
		o = 9
		goto a
	}
	goto aq
ar:
	bQ = H + 4
	au = Q + 1
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	bS = base.B2i32(uint32(au) < uint32(bR))
	if uint32(au) < uint32(bR) {
		bN = bS
		H = bQ
		bO = R
		bP = I
		Q = au
		goto ag
	}
	bT = bS
	bU = bQ
	bV = au
	goto as
au:
	m.StepsLeft = b - 1
	ev = Fn6652(m, G)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = w
		f = bW
		g = bX
		h = aR
		i = bY
		j = bZ
		k = x
		l = G
		n = b0
		o = 10
		goto a
	}
	b1 = ev
	goto av
aw:
	m.StepsLeft = b
	return J
}
func Fn5637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, br, bs, bt, bu, bv, p, bw, bx, by, bz, al, am, an, ao, bA int32
	var bB, bC, bD, bE, bF, bG, h, bH, bI, ap, aq, J, q, i, ar, bJ int32
	var c, j, r, K, as, at, bK, au, bL, g, av, L, d, bM, N, bN int32
	var aw, bO, ax, O, P, ay, az, aA, aB, aC, k, bP, bQ, e, bR, bS int32
	var l, bT, Q, bU, bV, aD, R, aE, S, s, aF, aG, aH, aI, aJ, aK int32
	var aL, bW, bX, bY, t, n, aM, aN, bZ, aO, u, aP, T, aQ, aR, b0 int32
	var aS, aT, aU, U, aV, b1, b2, b3, b4, aW, aX, o, aY, aZ, a0, V int32
	var a1, b5, a2, a3, v, W, X, w, b6, a4, a5, b7, b8, b9, ca, cb int32
	var a6, cc, cd, Y, a7, ce, cf, cg, ch, ci, cj, ck, a8, cl, cm, x int32
	var cn, Z, aa, co, a9, cp, cq, cr, cs, ct, cu, cv, cw, ba, cx, cy int32
	var cz, cA, cB, y, ab, ac, cC, bb, cD, cE, cF, cG, cH, bc, cI, cJ int32
	var ad, bd, cK, cL, cM, cN, cO, cP, cQ, be, cR, cS, z, cT, ae, af int32
	var cU, bf, cV, cW, cX, cY, cZ, c0, c1, c2, bg, c3, c4, c5, bh, c6 int32
	var c7, ag, A, B, c8, bi, c9, da, db, dc, dd, bj, de, df, ah, bk int32
	var dg, dh, di, dj, dk, dl, dm, bl, dn, do, C, dp, ai, aj, dq, bm int32
	var dr, ds, dt, du, dv, dw, dx, dy, bn, dz, dA, dB, dC, dD, bo, ak int32
	var bp, dE, dF, dG, dH, D, E, F, G, dI, dJ, dK, dL, dM, dN, H int32
	var dO, dP, dQ int32
	var I, bq int64
	_ = bS
	f = 0
	br = m.G1
	if br == 2 {
		goto f
	}
	al = f
	am = f
	an = f
	ao = f
g:
	bA = m.G1
	if bA == 2 {
		goto h
	}
	h = f
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	J = al
	q = am
	i = ao
	ar = f
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	W = J
	X = q
	w = an
m:
	b6 = m.G1
	a4 = 0
	if base.B2i32(b6 == a4)|base.B2i32(h == a4) != 0 {
		goto n
	}
o:
	cB = m.G1
	if cB == 0 {
		goto p
	}
	y = W
	ab = X
	ac = w
q:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	c7 = m.G1
	if c7 == 0 {
		goto t
	}
	ag = y
	A = ab
	B = ac
u:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	dD = m.G1
	if dD == 0 {
		goto x
	}
	bo = ag
	ak = A
	bp = B
y:
	dE = m.G1
	if dE == 0 {
		goto z
	}
A:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	dH = m.G1
	if dH == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = bw
	am = bz
	an = bx
	ao = by
	goto g
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = G
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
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
	h = bG
	goto i
j:
	bI = m.G0
	ap = bI - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aq & 1572864
	q = 0
	i = ap
	ar = aq
	goto k
l:
	if J != 0 {
		o = q
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
		o = q
		goto e
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c+86))))
	if j&32 != 0 {
		goto E
	}
	r = 104
F:
	K = j & 128
	if K == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+80)))
	bL = *(*int32)(unsafe.Add(a, uint32(au+24)))
	g = au
	av = r + 44
	L = bL
H:
	I = *(*int64)(unsafe.Add(a, uint32(c+16)))
	d = base.I32_wrap_i64(I)
	if d&1 == 0 {
		goto I
	}
	N = base.I32_wrap_i64(int64(uint64(I) >> 56))
J:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(c+84))))
	if bN < 0 {
		goto K
	}
	aC = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if k == aC {
		s = aC
		goto b
	}
	if K == 0 {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	e = bQ
M:
	bR = base.I32_div_s(e+8, int32(9))
	bS = base.B2i32(e < 54)
	if e < 54 {
		goto N
	}
	l = 6
O:
	if 536870912 <= uint32(l) {
		goto P
	}
	bT = base.I32_div_s(e+457, int32(512))
	if e < 54 {
		goto Q
	}
	Q = bT
R:
	bq = base.I64_extend_i32_u(Q) * 80
	if base.I32_wrap_i64(int64(uint64(bq)>>32)) != 0 {
		y = Q
		ab = k
		ac = l
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = 3
	R = (bU + bV<<(uint(aD)%32) + 15) & -8
	aE = base.I32_wrap_i64(bq) + l<<(uint(aD)%32)
	S = R + aE
	if uint32(S) < uint32(R) {
		ag = S
		A = R
		B = aE
		goto u
	}
	s = S
b:
	if j&64 != 0 {
		goto S
	}
	aF = 0
T:
	aG = 0
	if aG < N {
		goto U
	}
	aH = aG
V:
	aI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aJ = base.I32_wrap_i64(I & 1)
	if aJ == 0 {
		goto W
	}
	t = base.I32_wrap_i64(int64(uint64(I)>>48)) & 255
	n = int32(uint32(d)>>1) & 127
c:
	aM = av + (L+aF+aH)<<2 + s + (t+aI-n)<<2
	aN = aI + 3
	if 20 <= uint32(aN) {
		goto X
	}
	u = aM
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if aP != 0 {
		goto Z
	}
	aQ = u
aa:
	if aJ != 0 {
		goto ab
	}
	aR = 24
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b0&48 != 0 {
		goto ac
	}
	aS = aR
ad:
	if d == -24 {
		goto ae
	}
	aT = aS
af:
	aU = aT
ag:
	if K == 0 {
		goto ah
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g+36)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	aW = b1<<2 + (b2+b3)<<3
	aX = b4
ai:
	o = aX<<3 + (aW + (aU + aQ))
e:
	if ar&1048576 == 0 {
		v = o
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aY == 0 {
		v = o
		goto d
	}
	aZ = o + 120
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+40)))
	if a0 == 0 {
		v = aZ
		goto d
	}
	V = a0
	a1 = aZ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	a2 = a1 + b5 + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a3 != 0 {
		V = a3
		a1 = a2
		goto aj
	}
	v = a2
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return v
P:
	W = e
	X = k
	w = l
	goto m
E:
	r = 112
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if as != 0 {
		goto ak
	}
	at = r
al:
	bK = *(*int32)(unsafe.Add(a, uint32(c+88)))
	g = as
	av = at
	L = bK & 8191
	goto H
ak:
	at = r + 24
	goto al
I:
	bM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	N = bM
	goto J
K:
	aw = 0
	if j&30 != 0 {
		s = aw
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ax = 0
	O = aw
	P = ax
	ay = ax
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(O+bO))))
	aA = int32(int64(az&127<<(uint(P)%32)) | int64(ay))
	aB = O + 1
	if az < 0 {
		O = aB
		P = P + 7
		ay = aA
		goto am
	}
	s = aB + aA
	goto b
L:
	bP = *(*int32)(unsafe.Add(a, uint32(c+88)))
	e = bP & 8191
	goto M
N:
	l = bR
	goto O
Q:
	Q = 0
	goto R
S:
	aF = int32(uint32(L+31) >> 5)
	goto T
U:
	aH = N + 1
	goto V
an:
	aL = 0
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bW&48 == aL {
		t = aK
		n = aL
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	t = bX
	n = bY
	goto c
W:
	aK = 0
	if d != -24 {
		goto an
	}
	t = aK
	n = 0
	goto c
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if bZ != 0 {
		goto ao
	}
	aO = 0
ap:
	u = aO + aM
	goto Y
ao:
	aO = int32(uint32(aN) >> 2)
	goto ap
Z:
	T = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 89478486 <= T {
		bo = u
		ak = T
		bp = n
		goto y
	}
	aQ = T*24 + u + 4
	goto aa
ab:
	aU = 0
	goto ag
ac:
	aS = 40
	goto ad
ae:
	aT = aR
	goto af
ah:
	U = *(*int32)(unsafe.Add(a, uint32(c+88)))
	aV = 127
	aW = (int32(uint32(U)>>13)&aV+int32(uint32(j)>>8)&aV)<<3 + int32(uint32(U)>>18)&28
	aX = int32(uint32(U) >> 23)
	goto ai
n:
	a5 = 0
	b7 = m.G1
	if b7 == 2 {
		goto aq
	}
	Y = w
	a7 = a5
ar:
	ce = m.G1
	if ce == 2 {
		goto as
	}
	a8 = a5
at:
	cl = m.G1
	if cl == 0 {
		goto au
	}
	Z = Y
	aa = a7
av:
	co = m.G1
	a9 = 0
	if base.B2i32(co == a9)|base.B2i32(a8 == a9) != 0 {
		goto aw
	}
ax:
	cq = m.G1
	if cq == 0 {
		goto ay
	}
az:
	cA = m.G1
	if cA == 1 {
		D = W
		E = X
		F = w
		G = 0
		goto a
	}
	goto o
aq:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	Y = cc
	a7 = cd
	goto ar
aA:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aa
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	goto az
as:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a8 = ck
	goto at
au:
	cm = m.G0
	x = cm - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 8
	cn = *(*int32)(unsafe.Add(a, _consts[34]))
	Z = cn
	aa = x
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3987(m, Z, 16958565, aa)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aA
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bb = 0
	cD = m.G1
	if cD == 2 {
		goto aB
	}
	ad = y
	bd = bb
aC:
	cK = m.G1
	if cK == 2 {
		goto aD
	}
	be = bb
aE:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	ae = ad
	af = bd
aG:
	cU = m.G1
	bf = 0
	if base.B2i32(cU == bf)|base.B2i32(be == bf) != 0 {
		goto aH
	}
aI:
	cW = m.G1
	if cW == 0 {
		goto aJ
	}
aK:
	bh = 1
	c6 = m.G1
	if c6 == bh {
		D = y
		E = ab
		F = ac
		G = bh
		goto a
	}
	goto s
aB:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(bc)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ad = cI
	bd = cJ
	goto aC
aL:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ae
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = af
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 8
	goto aK
aD:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	be = cQ
	goto aE
aF:
	cS = m.G0
	z = cS - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 80
	cT = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = cT
	af = z
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3987(m, ae, 16958565, af)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bi = 0
	c9 = m.G1
	if c9 == 2 {
		goto aM
	}
	ah = A
	bk = bi
aN:
	dg = m.G1
	if dg == 2 {
		goto aO
	}
	bl = bi
aP:
	dn = m.G1
	if dn == 0 {
		goto aQ
	}
	ai = ah
	aj = bk
aR:
	dq = m.G1
	bm = 0
	if base.B2i32(dq == bm)|base.B2i32(bl == bm) != 0 {
		goto aS
	}
aT:
	ds = m.G1
	if ds == 0 {
		goto aU
	}
aV:
	dC = m.G1
	if dC == 1 {
		D = ag
		E = A
		F = B
		G = 2
		goto a
	}
	goto w
aM:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bj)))
	df = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ah = de
	bk = df
	goto aN
aW:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aj
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	goto aV
aO:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bl = dm
	goto aP
aQ:
	do = m.G0
	C = do - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	dp = *(*int32)(unsafe.Add(a, _consts[34]))
	ai = dp
	aj = C
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3987(m, ai, 16958521, aj)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aW
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	goto A
B:
	m.StepsLeft = b - 1
	Fn4085(m, 16906848, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		D = bo
		E = ak
		F = bp
		G = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dP, dQ, dR, dS, dT, c, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, X, bc, aq, ar, bd, cb int32
	var be, bf, bg, bh, cc, bi, bj, bk, bl, cd, ce, bm, cf, ed, ee, ef int32
	var eg, eh, ei, ej, n, ek, cg, as, ch, el, ci, cj, at, au, av, Y int32
	var bn, em, ck, en, eo, ep, eq, er, es, et, aw, eu, ev, ew, ex, ey int32
	var ez, eA, eB, cl, cm, eC, eD, cn, eE, eF, eG, eH, eI, eJ, co, eK int32
	var eL, eM, eN, eO, cp, eP, k, eQ, bo, cq, cr, cs, o, K, Z, ct int32
	var cu, ax, f, aa, l, g, ab, eR, cv, O, bp, eS, cw, eT, eU, cx int32
	var cy, cz, bq, br, eV, P, eW, eX, eY, eZ, e0, Q, e1, e2, e3, e4 int32
	var e5, e6, i, cA, cB, ay, bs, az, e7, e8, e9, fa, fb, fc, fd, bt int32
	var fe, bu, ff, cC, cD, aA, bv, fg, bw, bx, by, cE, fh, ac, aB, aC int32
	var aD, aE, fi, cF, fj, fk, bz, fl, bA, bB, bC, bD, bE, fm, fn, cG int32
	var fo, cH, aF, fp, cI, cJ, cK, cL, cM, cN, fq, fr, fs, ft, fu, fv int32
	var R, fw, fx, fy, cO, cP, fz, cQ, fA, cR, fB, cS, fC, bF, bG, aG int32
	var aH, fD, fE, fF, cT, fG, v, p, bH, aI, fH, aJ, ad, fI, bI, fJ int32
	var bJ, bK, w, q, bL, fK, bM, fL, fM, fN, fO, fP, bN, fQ, fR, fS int32
	var r, cU, cV, fT, fU, fV, fW, fX, fY, fZ, aK, f0, f1, cW, bO, S int32
	var f2, f3, f4, ae, f5, cX, f6, cY, f7, f8, bP, f9, aL, ga, cZ, gb int32
	var c0, gc, bQ, gd, aM, ge, gf, gg, c1, gh, gi, c2, c3, gj, bR, bS int32
	var bT, gk, gl, gm, gn, gp, gq, bU, gr, gs, gt, c4, gu, s, gv, c5 int32
	var gw, gx, c6, aN, t, gy, c7, gz, c8, gA, gB, gC, gD, c9, da, af int32
	var ag, gE, db, gF, bV, gG, gH, gI, gJ, gK, dc, gL, gM, h, dd, gN int32
	var gO, gP, gQ, gR, gS, gT, bW, gU, de, df, dg, bX, gV, gW, gX, bY int32
	var gY, dh, gZ, g0, aO, g1, g2, di, g3, dj, aP, g4, dk, dl, g5, g6 int32
	var g7, g8, g9, ha, dm, hb, hc, hd, dn, he, do, aQ, hf, aR, hg, hh int32
	var hi, hj, hk, aS, hl, hm, hn, ho, j, dp, dq, ah, hp, hq, hr, hs int32
	var ht, hu, hv, T, hw, hx, dr, ds, aT, bZ, hy, dt, b0, hz, du, hA int32
	var hB, u, hC, aU, hD, aV, dv, dw, ai, b1, hE, hF, dx, hG, aj, hH int32
	var hI, hJ, aW, aX, hK, hL, hM, dy, L, U, V, W, hN, hO, hP, aY int32
	var hQ, hR, hS, dz, hT, ak, al, am, an, ao, hU, hV, hW, hX, hY, hZ int32
	var aZ, h0, h1, h2, dA, h3, ap, h4, dB, h5, h6, h7, h8, h9, b2, ia int32
	var ib, ic, b3, b4, a0, id, ie, ig, ih, ii, ij, ik, il, dC, dD, im int32
	var in, dE, io, ip, iq, ir, is, it, iu, b5, iv, iw, ix, dF, iy, a1 int32
	var iz, b6, a2, iA, dG, a3, a4, a5, a6, iB, iC, iD, b7, iE, a7, a8 int32
	var a9, N, iF, iG, iH, dH, dI, ba, iI, dJ, dK, dL, dM, dN, bb, b8 int32
	var b9, ca, iJ, iK, iL, dO, iM, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, iN, iO, iP, iQ, iR, iS, d, iT, iU, iV int32
	e = 0
	dP = m.G1
	if dP == 2 {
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
	ed = m.G1
	if ed == 2 {
		goto y
	}
	n = e
z:
	ek = m.G1
	if ek == 0 {
		goto A
	}
	at = cb
	au = cc
	av = cd
	Y = ce
	bn = cf
B:
	em = m.G1
	ck = 0
	if base.B2i32(em == ck)|base.B2i32(n == ck) != 0 {
		goto C
	}
	k = bk
D:
	eQ = m.G1
	if eQ == 0 {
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
	eR = m.G1
	if eR == 0 {
		goto H
	}
	O = ct
	bp = cu
I:
	eS = m.G1
	if eS == 0 {
		goto J
	}
	bq = O
	br = bp
K:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	cQ = Z
M:
	fA = m.G1
	if fA == 0 {
		goto N
	}
	bF = K
	bG = cQ
	aG = bq
	aH = br
O:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
	cT = bF
Q:
	fG = m.G1
	if fG == 0 {
		goto R
	}
	v = cT
	p = bG
	bH = aG
	aI = aH
j:
	fH = m.G1
	if fH == 0 {
		goto S
	}
	w = bH
	q = aI
	bL = ax
T:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
	s = ab
V:
	gv = m.G1
	if gv == 0 {
		goto W
	}
	aN = bL
	t = aa
X:
	gy = m.G1
	if gy == 0 {
		goto Y
	}
	af = w
	ag = aN
Z:
	gE = m.G1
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
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	ap = af
af:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
	a1 = aQ
ah:
	iz = m.G1
	if iz == 0 {
		goto ai
	}
	a3 = ap
	a4 = a1
	a5 = ag
	a6 = f
aj:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(n == 7) != 0 {
		goto ak
	}
	b7 = a3
al:
	iE = m.G1
	if iE == 0 {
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
	iF = m.G1
	if iF == 0 {
		goto an
	}
	dK = a7
	dL = a8
	dM = a9
	dN = N
ao:
	bb = dK
	b8 = dL
	b9 = dM
	ca = dN
am:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(n == 8) != 0 {
		goto ap
	}
	dO = b8
aq:
	iM = m.G1
	if iM == 0 {
		goto ar
	}
	m.StepsLeft = b
	return
w:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 76
	dT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dU
	bc = ec
	aq = dV
	ar = dW
	bd = dX
	cb = dY
	be = dZ
	bf = d0
	bg = d1
	bh = d2
	cc = d3
	bi = d4
	bj = d5
	bk = d8
	bl = d9
	cd = d6
	ce = d7
	bm = ea
	cf = eb
	goto x
a:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = J
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(iS)))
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
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 76
	m.StepsLeft = b
	return
y:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	n = ej
	goto z
A:
	cg = *(*int32)(unsafe.Add(a, uint32(X+24)))
	as = *(*int32)(unsafe.Add(a, uint32(X+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	if ch&8192 != 0 {
		goto as
	}
	el = *(*int32)(unsafe.Add(a, uint32(as+12)))
	ci = el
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
	en = m.G1
	if en == 2 {
		goto au
	}
	aw = at
av:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto aw
	}
	cl = 0
ax:
	if base.B2i32(eu == 0)|base.B2i32(cl == 0) != 0 {
		goto ay
	}
	cn = aw
az:
	eE = m.G1
	if eE == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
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
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aw = et
	goto av
aB:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cm
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + co
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aw
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + co
	cp = 0
	goto k
aw:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cl = eB
	goto ax
ay:
	cm = 0
	m.StepsLeft = b - 1
	eC = Fn3057(m, cm, aw)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aB
	}
	cn = eC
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
	eT = base.B2i32(cw <= g)
	if cw <= g {
		cy = O
		cz = eT
		goto aD
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	v = K
	p = Z
	bH = O
	aI = eU
	goto j
L:
	P = 0
	eW = m.G1
	if eW == 2 {
		goto aE
	}
	i = k
	cA = P
	cB = P
	ay = P
	bs = P
	az = P
aF:
	e7 = m.G1
	if e7 == 2 {
		goto aG
	}
	bt = P
aH:
	fe = m.G1
	if fe != 0 {
		goto aI
	}
	bu = base.B2i32(i == 0)
aJ:
	ff = m.G1
	if ff == 0 {
		goto aK
	}
	aA = bu
	bv = cB
aL:
	fg = m.G1
	if fg == 0 {
		goto aM
	}
	ac = aA
	aB = bv
	aC = ay
	aD = bs
	aE = az
aN:
	fi = m.G1
	cF = 0
	if base.B2i32(fi == cF)|base.B2i32(bt == cF) != 0 {
		goto aO
	}
	bz = aB
aP:
	fl = m.G1
	if fl == 0 {
		goto aQ
	}
aR:
	bA = ac
	bB = bz
	bC = aC
	bD = aD
	bE = aE
l:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bt == 1) != 0 {
		goto aS
	}
	cH = i
aT:
	aF = cH
e:
	fp = m.G1
	if fp == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cP = 1
	fz = m.G1
	if fz == cP {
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
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 24
	e0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	i = e1
	cA = e2
	cB = e6
	ay = e3
	bs = e4
	az = e5
	goto aF
n:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cN
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cM
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 24
	cO = 0
	goto m
aG:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bt = fd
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
	fh = *(*int32)(unsafe.Add(a, uint32(cE)))
	ac = bw
	aB = by
	aC = fh
	aD = bx
	aE = cE
	goto aN
aO:
	m.StepsLeft = b - 1
	fj = Fn4607(m, aC, ac, 4, aB)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		cI = ac
		cJ = aB
		cK = aC
		cL = aD
		cM = aE
		cN = 0
		goto n
	}
	bz = fj
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	goto aR
aS:
	m.StepsLeft = b - 1
	fn = Fn6071(m, i)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fo = m.G1
	if fo == cG {
		cI = bA
		cJ = bB
		cK = bC
		cL = bD
		cM = bE
		cN = cG
		goto n
	}
	cH = fn
	goto aT
aU:
	cO = aF
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(K+24))) = k
	cR = K + 16
	fB = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = K + 12
	fC = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	bF = cS
	bG = cR
	aG = fB
	aH = fC
	goto O
P:
	m.StepsLeft = b - 1
	fE = Fn3119(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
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
	cT = fE
	goto Q
R:
	m.StepsLeft = b
	return
S:
	aJ = 0
	ad = *(*int32)(unsafe.Add(a, uint32(aI+l)))
	fI = base.B2i32(ad == aJ)
	if ad == aJ {
		bJ = aJ
		bK = fI
		goto o
	}
	bI = ad & 3
	if bI != 0 {
		bJ = aJ
		bK = bI
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	bJ = base.B2i32(fJ&31 == 5)
	bK = bI
o:
	w = bJ
	q = ad
	bL = bK
	goto T
U:
	bM = 0
	fL = m.G1
	if fL == 2 {
		goto aV
	}
	r = q
	cU = bM
	cV = bM
aW:
	fT = m.G1
	if fT == 2 {
		goto aX
	}
	aK = bM
aY:
	f0 = m.G1
	if f0 == 0 {
		goto aZ
	}
	bO = cU
	S = cV
a0:
	f2 = m.G1
	if f2 == 0 {
		goto a1
	}
	ae = bO
a2:
	f5 = m.G1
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
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aK == 1) != 0 {
		goto a7
	}
	bQ = r
a8:
	gd = m.G1
	if gd == 0 {
		goto a9
	}
	aM = bQ
ba:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aK == 2) != 0 {
		goto bb
	}
	c1 = aM
bc:
	gh = m.G1
	if gh == 0 {
		goto bd
	}
	c2 = c1
be:
	c3 = c2
bf:
	gj = m.G1
	if gj == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gu = m.G1
	if gu == 1 {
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
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 12
	fP = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	fR = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	r = fQ
	cU = fS
	cV = fR
	goto aW
f:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bT
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = S
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	c4 = 0
	goto p
aX:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aK = fZ
	goto aY
aZ:
	f1 = m.G0
	cW = f1 - 16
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
	f3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if f3&31 == 5 {
		c3 = r
		goto bf
	}
q:
	f4 = *(*int32)(unsafe.Add(a, _consts[71]))
	ae = f4
	goto a2
a3:
	cX = f5
	goto a4
a5:
	f6 = m.G1
	cY = 0
	if base.B2i32(f6 == cY)|base.B2i32(aK == cY) != 0 {
		goto bh
	}
	bP = ae
bi:
	f9 = m.G1
	if f9 == 0 {
		goto bj
	}
bk:
	aL = bP
	goto a6
bh:
	m.StepsLeft = b - 1
	f7 = Fn7933(m, 16856430, 7)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bR = r
		bS = ae
		bT = 0
		goto f
	}
	bP = f7
	goto bi
bj:
	*(*int32)(unsafe.Add(a, _consts[71])) = bP
	goto bk
a7:
	cZ = 0
	m.StepsLeft = b - 1
	gb = Fn8757(m, r, aL, cZ, cZ, r)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gc = m.G1
	if gc == c0 {
		bR = r
		bS = aL
		bT = c0
		goto f
	}
	bQ = gb
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bQ
	aM = S + 12
	goto ba
bb:
	m.StepsLeft = b - 1
	gf = Fn7600(m, aM)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		bR = aM
		bS = aL
		bT = 2
		goto f
	}
	c1 = gf
	goto bc
bd:
	gi = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c2 = gi
	goto be
bg:
	m.G0 = S + 16
	c4 = c3
	goto p
W:
	c5 = s + 16
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gw&32 != 0 {
		goto bl
	}
	c6 = c5
bm:
	aN = base.B2i32(w == 0)
	t = c6
	goto X
bl:
	gx = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gx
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
	gB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gB != 0 {
		goto r
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if gC == 47 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
r:
	gD = *(*int32)(unsafe.Add(a, uint32(ar)))
	c9 = 0
	da = (base.B2i32(gD != c9) | w) & 1
	if da == c9 {
		goto bp
	}
bq:
	af = base.B2i32(w == 0)
	ag = da
	goto Z
bn:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gA = base.B2i32(c8 == 47)
	if c8 == 47 {
		a7 = w
		a8 = q
		a9 = gA
		N = f
		goto d
	}
	goto g
bo:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gz = base.B2i32(c7 == 126)
	if c7 == 126 {
		goto g
	}
	a7 = w
	a8 = q
	a9 = gz
	N = f
	goto d
bp:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	goto bq
aa:
	db = gE
	goto ab
ac:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(n == 4) != 0 {
		goto br
	}
	do = q
bs:
	aQ = do
	goto ad
br:
	bV = 0
	gG = m.G1
	if gG == 2 {
		goto bt
	}
	h = q
	dd = bV
bu:
	gN = m.G1
	if gN == 2 {
		goto bv
	}
	bW = bV
bw:
	gU = m.G1
	if gU == 0 {
		goto bx
	}
	dg = bV
	bX = dd
by:
	gV = m.G1
	if gV == 0 {
		goto bz
	}
	bY = bX
bA:
	gY = m.G1
	dh = 0
	if base.B2i32(gY == dh)|base.B2i32(bW == dh) != 0 {
		goto bB
	}
	aO = h
bC:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bW == 1) != 0 {
		goto bD
	}
	dj = aO
bE:
	aP = dj
h:
	g4 = m.G1
	if g4 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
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
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(dc)))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	h = gL
	dd = gM
	goto bu
t:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = dl
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dk
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bY
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	dn = 0
	goto s
bv:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bW = gT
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
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gW&8 != 0 {
		aP = h
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bY = gX
	goto bA
bB:
	m.StepsLeft = b - 1
	gZ = Fn7522(m, h, bY)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		dk = h
		dl = 0
		goto t
	}
	aO = gZ
	goto bC
bD:
	m.StepsLeft = b - 1
	g2 = Fn6071(m, aO)
	a = m.M
	b = m.StepsLeft
	di = 1
	g3 = m.G1
	if g3 == di {
		dk = aO
		dl = di
		goto t
	}
	dj = g2
	goto bE
bF:
	dn = aP
	goto s
ae:
	aR = 0
	hg = m.G1
	if hg == 2 {
		goto bG
	}
	j = s
	dp = aR
	dq = aR
	ah = aR
bH:
	hp = m.G1
	if hp == 2 {
		goto bI
	}
	T = aR
bJ:
	hw = m.G1
	if hw == 0 {
		goto bK
	}
	aT = dp
	bZ = dq
bL:
	hy = m.G1
	if aT != 0 {
		goto bM
	}
	dt = 1
bN:
	b0 = 0
	hz = m.G1
	if base.B2i32(hz == b0)|base.B2i32(T == b0) != 0 {
		goto bO
	}
	du = b0
bP:
	if du != 0 {
		goto bQ
	}
	u = bZ
bR:
	hC = m.G1
	if hC != 0 {
		goto bS
	}
	aU = base.B2i32(u&-3 == 0)
bT:
	hD = m.G1
	if hD == 0 {
		goto bU
	}
	ai = aU
	b1 = ah
bV:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(T == 1) != 0 {
		goto bW
	}
	aj = b1
bX:
	hH = m.G1
	if hH == 0 {
		goto bY
	}
	aW = ai
	aX = u
bZ:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(T == 2) != 0 {
		goto b0
	}
	dy = j
b1:
	L = dy
	U = aW
	V = aX
	W = aj
c:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(T == 3) != 0 {
		goto b2
	}
	aY = L
b3:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(T == 4) != 0 {
		goto b4
	}
	dz = aY
b5:
	hT = m.G1
	if hT == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h3 = m.G1
	if h3 == 1 {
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
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 16
	hk = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	hm = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	j = hl
	dp = hm
	dq = ho
	ah = hn
	goto bH
b:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = ao
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = an
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 16
	dA = 0
	goto u
bI:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	T = hv
	goto bJ
bK:
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	dr = 127
	ds = int32(uint32(hx)>>22) & dr
	aT = base.B2i32(ds != dr)
	bZ = ds
	goto bL
bM:
	dt = hy
	goto bN
bO:
	du = dt
	goto bP
bQ:
	m.StepsLeft = b - 1
	hA = Fn3562(m, j)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		ak = j
		al = aT
		am = bZ
		an = ah
		ao = 0
		goto b
	}
	u = hA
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
	aV = *(*int32)(unsafe.Add(a, _consts[72]))
	if aV == u {
		L = j
		U = aV
		V = u
		W = ah
		goto c
	}
	m.StepsLeft = b - 1
	dv = Fn3615(m)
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
	hF = Fn7536(m, j)
	a = m.M
	b = m.StepsLeft
	dx = 1
	hG = m.G1
	if hG == dx {
		ak = j
		al = ai
		am = u
		an = b1
		ao = dx
		goto b
	}
	aj = hF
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
	hI = Fn3569(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hJ = Fn3569(m, ai)
	a = m.M
	b = m.StepsLeft
	aW = hJ
	aX = hI
	goto bZ
b0:
	m.StepsLeft = b - 1
	hL = Fn7560(m, j, aX, aW)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		ak = j
		al = aW
		am = aX
		an = aj
		ao = 2
		goto b
	}
	dy = hL
	goto b1
b2:
	m.StepsLeft = b - 1
	hO = Fn4278(m, L)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		ak = L
		al = U
		am = V
		an = W
		ao = 3
		goto b
	}
	aY = hO
	goto b3
b4:
	m.StepsLeft = b - 1
	hR = Fn7566(m, aY)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		ak = aY
		al = U
		am = V
		an = W
		ao = 4
		goto b
	}
	dz = hR
	goto b5
b6:
	dA = dz
	goto u
ag:
	dB = 2
	h5 = m.G1
	if h5 == dB {
		goto b7
	}
	b3 = ap
	b4 = 0
	a0 = dB
b8:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto b9
	}
	dC = 0
ca:
	if base.B2i32(id == 0)|base.B2i32(dC == 0) != 0 {
		goto cb
	}
	dE = a0
cc:
	io = m.G1
	if io == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iy = m.G1
	if iy == 1 {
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
	a1 = dF
	goto ah
b7:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 12
	h9 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(b2)))
	ib = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b3 = ib
	b4 = ic
	a0 = ia
	goto b8
ce:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = dD
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a0
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	dF = 0
	goto v
b9:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dC = il
	goto ca
cb:
	dD = 0
	m.StepsLeft = b - 1
	im = Fn4301(m, a0, b3, b4, dD)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto ce
	}
	dE = im
	goto cc
cd:
	dF = dE
	goto v
ai:
	if a1 == 2 {
		goto cf
	}
	b6 = a1
cg:
	a2 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	iA = base.B2i32(f < a2)
	if f < a2 {
		goto ch
	}
	dG = f
ci:
	a3 = b6
	a4 = a2
	a5 = iA
	a6 = dG
	goto aj
cf:
	b6 = ap
	goto cg
ch:
	dG = a2
	goto ci
ak:
	m.StepsLeft = b - 1
	iC = Fn7520(m, a3)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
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
	b7 = iC
	goto al
an:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if iG&32 != 0 {
		goto cj
	}
	iH = *(*int32)(unsafe.Add(a, uint32(av+20)))
	dH = iH
ck:
	dI = *(*int32)(unsafe.Add(a, uint32(dH+l)))
	ba = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	iI = base.B2i32(N < ba)
	if N < ba {
		goto cl
	}
	dJ = N
cm:
	dK = dI
	dL = ba
	dM = iI
	dN = dJ
	goto ao
cj:
	dH = bn
	goto ck
cl:
	dJ = ba
	goto cm
ap:
	m.StepsLeft = b - 1
	iK = Fn3071(m, k, bb)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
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
	dO = iK
	goto aq
ar:
	K = v
	Z = p
	ct = bb
	cu = dO
	ax = b9
	f = ca
	aa = t
	l = l + 4
	g = g + 1
	ab = s
	goto G
}
func Fn5763(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cb, cc, cd, ce, cf, l, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var d, aZ, as, a0, A, a1, S, F, h, cp, cq, cr, cs, ct, cu, cv int32
	var i, cw, cx, a2, a3, cy, at, y, G, cz, a4, T, cA, cB, cC, cD int32
	var cE, H, cF, cG, cH, cI, cJ, U, V, au, av, aw, cK, cL, cM, cN int32
	var cO, cP, cQ, ax, cR, a5, a6, cS, cT, I, cU, cV, a7, a8, cW, cX int32
	var a9, cY, ba, bb, cZ, bc, bd, c0, c1, c2, c3, c4, c5, J, c6, c7 int32
	var c8, be, c9, B, da, K, db, bf, g, dc, bg, dd, de, df, dg, dh int32
	var ay, di, dj, dk, W, z, bh, dl, dm, dn, do, dp, dq, dr, X, ds int32
	var dt, az, f, du, bi, aA, dv, bj, dw, dx, Y, dy, dz, dA, Z, dB int32
	var dC, bk, dD, aB, dE, aa, aC, dF, dG, dH, bl, dI, aD, aE, aF, dJ int32
	var dK, dL, dM, dN, dO, aG, dP, dQ, dR, bm, bn, dS, j, dT, bo, dU int32
	var aH, k, dV, dW, dX, L, dY, dZ, C, bp, d0, bq, br, d1, d2, d3 int32
	var d4, d5, ab, d6, d7, d8, d9, ac, ad, ae, aI, ea, eb, ec, ed, ee int32
	var ef, eg, aJ, eh, bs, ei, ej, aK, bt, ek, aL, el, em, bu, en, bv int32
	var eo, bw, bx, by, ep, eq, er, es, et, eu, af, ev, ew, ex, bz, ey int32
	var D, ez, eA, eB, N, eC, eD, eE, ag, eF, eG, eH, bA, ah, bB, ai int32
	var aj, eI, ak, O, eJ, eK, eL, eM, eN, eO, n, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, bC, bD, E, al, bE, am, aM, aN, aO, eY, eZ, e0 int32
	var e1, e2, e3, e4, an, e5, e6, bF, e7, e8, bG, e9, fa, e, P, ao int32
	var bH, fb, fc, fd, bI, ap, fe, bJ, ff, fg, aq, fh, fi, bK, fj, aP int32
	var fk, bL, aQ, fl, fm, fn, fo, fp, fq, bM, aR, aS, aT, fr, fs, ft int32
	var fu, fv, fw, o, fx, fy, fz, bN, fA, ar, fB, aU, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, fC, aV, bW, bX, bY, bZ, b0, b1, fD, aW, fE, fF int32
	var fG, fH, fI, b2, fJ, fK, Q, b3, fL, fM, fN, fO, fP, fQ, fR, aX int32
	var fS, fT, b4, R, b5, fU, fV, b6, fW, fX, fY, fZ, aY, f0, b7, f1 int32
	var f2, b8, b9, f3, f4, f5, f6, f7, f8, ca, f9, ga, gb, gc, gd, p int32
	var q, r, s, t, u, v, w, ge, gf, gg, gh, gi, gj, x, gk, gl int32
	var gm int32
	_, _ = fi, fm
	c = 0
	cb = m.G1
	if cb == 2 {
		goto m
	}
	d = l0
	aZ = c
	as = c
	a0 = c
	A = c
	a1 = c
	S = c
	F = c
	h = c
n:
	cp = m.G1
	if cp == 2 {
		goto o
	}
	i = c
p:
	cw = m.G1
	if cw == 0 {
		goto q
	}
	at = aZ
	y = a0
	G = a1
r:
	cz = m.G1
	a4 = 0
	if base.B2i32(cz == a4)|base.B2i32(i == a4) != 0 {
		goto s
	}
	B = at
t:
	da = m.G1
	if da != 0 {
		goto u
	}
	K = base.B2i32(B == 2)
v:
	db = m.G1
	if db == 0 {
		goto w
	}
	g = S
x:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	j = F
z:
	dT = m.G1
	if dT == 0 {
		goto A
	}
	aH = B
	k = K
B:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	L = aH
D:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto E
	}
	C = L & -3
F:
	if C != 0 {
		goto G
	}
	bp = 1
H:
	if bp != 0 {
		goto I
	}
	ah = L
	bB = k
	ai = C
	aj = h
J:
	eI = m.G1
	if eI == 0 {
		goto K
	}
	ak = d
	O = bB
L:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 7) != 0 {
		goto M
	}
	ar = ah
N:
	fB = m.G1
	if fB == 0 {
		goto O
	}
	bO = ak
P:
	bP = bO
	bQ = ar
	bR = O
	bS = ai
	bT = g
	bU = j
	bV = aj
Q:
	fC = m.G1
	if fC == 0 {
		goto R
	}
	aV = bP
	bW = bQ
	bX = bR
	bY = bS
	bZ = bT
	b0 = bU
	b1 = bV
S:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(i == 8) != 0 {
		goto T
	}
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 36
	cf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+32))
	co = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = cg
	aZ = co
	as = ch
	a0 = ci
	A = ck
	a1 = cj
	S = cl
	F = cm
	h = cn
	goto n
a:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = w
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = v
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 36
	m.StepsLeft = b
	return 0
o:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	i = cv
	goto p
q:
	cx = m.G0
	a2 = cx - 16
	m.G0 = a2
	a3 = d + 160
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	at = a3
	y = cy
	G = a2
	goto r
s:
	T = 0
	cA = m.G1
	if cA == 2 {
		goto W
	}
	U = d
	V = y
	au = T
	av = T
	aw = T
X:
	cK = m.G1
	if cK == 2 {
		goto Y
	}
	ax = T
Z:
	cR = m.G1
	a5 = 0
	if base.B2i32(cR == a5)|base.B2i32(ax == a5) != 0 {
		goto aa
	}
	I = av
ab:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto ac
	}
	a7 = base.B2i32(I != 2)
ad:
	if a7 != 0 {
		goto ae
	}
	a8 = 1
af:
	if a8 != 0 {
		goto ag
	}
	bb = I
ah:
	cZ = m.G1
	if cZ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = m.G1
	if c9 == 1 {
		p = d
		q = at
		r = as
		s = A
		t = S
		u = F
		v = h
		w = 0
		goto a
	}
	B = be
	goto t
W:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	cG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	U = cF
	V = cJ
	au = cG
	av = cH
	aw = cI
	goto X
e:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bd
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(J))) = U
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aw
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	be = 0
	goto d
Y:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ax = cQ
	goto Z
aa:
	a6 = 0
	m.StepsLeft = b - 1
	cS = Fn5481(m, U, V, a6)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		bc = av
		bd = a6
		goto e
	}
	I = cS
	goto ab
ac:
	a7 = aw
	goto ad
ae:
	a8 = cU
	goto af
ag:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ax == 1) != 0 {
		goto aj
	}
	ba = I
ak:
	bb = ba
	goto ah
aj:
	m.StepsLeft = b - 1
	cX = Fn5484(m, U, V, au)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cY = m.G1
	if cY == a9 {
		bc = I
		bd = a9
		goto e
	}
	ba = cX
	goto ak
ai:
	be = bb
	goto d
u:
	K = as
	goto v
w:
	if K != 0 {
		g = d + 32
		goto x
	}
	bf = d + 172
	*(*int32)(unsafe.Add(a, uint32(bf))) = B
	bP = bf
	bQ = B
	bR = K
	bS = A
	bT = S
	bU = F
	bV = h
	goto Q
y:
	bg = 0
	dd = m.G1
	if dd == 2 {
		goto al
	}
	W = 16940561
	z = 16
	bh = bg
am:
	dl = m.G1
	if dl == 2 {
		goto an
	}
	X = bg
ao:
	ds = m.G1
	if ds == 0 {
		goto ap
	}
	f = bh
aq:
	du = m.G1
	if du == 0 {
		goto ar
	}
	aA = W
as:
	dv = m.G1
	bj = 0
	if base.B2i32(dv == bj)|base.B2i32(X == bj) != 0 {
		goto at
	}
au:
	dx = m.G1
	if dx == 0 {
		goto av
	}
	Y = aA
f:
	dy = m.G1
	if dy == 0 {
		goto aw
	}
	Z = Y
ax:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(X == 1) != 0 {
		goto ay
	}
	aB = Z
az:
	dE = m.G1
	if dE == 0 {
		goto aA
	}
	aa = aB
	aC = z
aB:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(X == 2) != 0 {
		goto aC
	}
	bl = aa
aD:
	dI = m.G1
	if dI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	dS = m.G1
	if dS == bn {
		p = d
		q = B
		r = K
		s = A
		t = g
		u = F
		v = h
		w = bn
		goto a
	}
	j = bm
	goto z
al:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	dj = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	W = di
	z = dk
	bh = dj
	goto am
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aF
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = f
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bm = 0
	goto g
an:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	X = dr
	goto ao
ap:
	dt = m.G0
	az = dt - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 1610612736
	f = az
	goto aq
ar:
	if W != 0 {
		Y = W
		goto f
	}
	bi = 17012733
	if z == 0 {
		Y = bi
		goto f
	}
	aA = bi
	goto as
at:
	m.StepsLeft = b - 1
	Fn4011(m, 16908631, 755, 16820208, 16950989)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aD = aA
		aE = z
		aF = 0
		goto b
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	dz = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dz
	dA = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(dA)
	Z = f + 4
	goto ax
ay:
	m.StepsLeft = b - 1
	dC = Fn7523(m, Z)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dD = m.G1
	if dD == bk {
		aD = Z
		aE = z
		aF = bk
		goto b
	}
	aB = dC
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aB
	aa = f + 4
	aC = f + 30
	goto aB
aC:
	m.StepsLeft = b - 1
	dG = Fn7507(m, 18725296, aa, aC)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aD = aa
		aE = aC
		aF = 2
		goto b
	}
	bl = dG
	goto aD
aE:
	m.G0 = f + 32
	bm = bl
	goto g
A:
	bo = d + 164
	dU = *(*int32)(unsafe.Add(a, uint32(bo)))
	aH = bo
	k = dU
	goto B
C:
	m.StepsLeft = b - 1
	dW = Fn4754(m, k, y)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = d
		q = aH
		r = k
		s = A
		t = g
		u = j
		v = h
		w = 2
		goto a
	}
	L = dW
	goto D
E:
	C = A
	goto F
G:
	bp = dY
	goto H
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(i == 3) != 0 {
		goto aF
	}
	D = L
aG:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(i == 4) != 0 {
		goto aH
	}
	N = C
aI:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 5) != 0 {
		goto aJ
	}
	ag = h
aK:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(i == 6) != 0 {
		goto aL
	}
	bA = k
aM:
	ah = D
	bB = bA
	ai = N
	aj = ag
	goto J
aF:
	bq = 0
	br = 2
	d1 = m.G1
	if d1 == br {
		goto aN
	}
	ac = y
	ad = 1
	ae = br
	aI = bq
aO:
	ea = m.G1
	if ea == 2 {
		goto aP
	}
	aJ = bq
aQ:
	eh = m.G1
	bs = 0
	if base.B2i32(eh == bs)|base.B2i32(aJ == bs) != 0 {
		goto aR
	}
	aK = aI
aS:
	if ad != 0 {
		goto aT
	}
	bt = 1
aU:
	ek = m.G1
	if ek != 0 {
		goto aV
	}
	aL = bt
aW:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aJ == 1) != 0 {
		goto aX
	}
	bv = ae
aY:
	eo = m.G1
	if eo == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		p = d
		q = L
		r = k
		s = C
		t = g
		u = j
		v = h
		w = 3
		goto a
	}
	D = bz
	goto aG
aN:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = d9
	ad = d7
	ae = d6
	aI = d8
	goto aO
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = by
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bx
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	bz = 0
	goto h
aP:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aJ = eg
	goto aQ
aR:
	m.StepsLeft = b - 1
	ei = Fn3564(m, ac)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bw = ad
		bx = aI
		by = 0
		goto i
	}
	aK = ei
	goto aS
aT:
	bt = 2
	goto aU
aV:
	aL = ad
	goto aW
aX:
	m.StepsLeft = b - 1
	em = Fn4301(m, ae, ac, aK, aL)
	a = m.M
	b = m.StepsLeft
	bu = 1
	en = m.G1
	if en == bu {
		bw = aL
		bx = aK
		by = bu
		goto i
	}
	bv = em
	goto aY
aZ:
	bz = bv
	goto h
aH:
	m.StepsLeft = b - 1
	eA = Fn7520(m, y)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		p = d
		q = D
		r = k
		s = C
		t = g
		u = j
		v = h
		w = 4
		goto a
	}
	N = eA
	goto aI
aJ:
	m.StepsLeft = b - 1
	eD = Fn7520(m, D)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		p = d
		q = D
		r = k
		s = N
		t = g
		u = j
		v = h
		w = 5
		goto a
	}
	ag = eD
	goto aK
aL:
	m.StepsLeft = b - 1
	eG = Fn4769(m, k, N, ag)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		p = d
		q = D
		r = k
		s = N
		t = g
		u = j
		v = ag
		w = 6
		goto a
	}
	bA = eG
	goto aM
K:
	ak = d + 168
	O = G + 12
	goto L
M:
	eK = m.G1
	if eK == 2 {
		goto a0
	}
	bC = c
	bD = c
	E = g
	al = O
	bE = c
	am = y
	aM = j
	aN = ah
	aO = c
a1:
	eY = m.G1
	if eY == 2 {
		goto a2
	}
	an = c
a3:
	e5 = m.G1
	if e5 == 0 {
		goto a4
	}
	e = bC
	P = bD
	ao = bE
	bH = c
a5:
	fb = m.G1
	if fb == 0 {
		goto a6
	}
	ap = P
a7:
	fe = m.G1
	bJ = 0
	if base.B2i32(fe == bJ)|base.B2i32(an == bJ) != 0 {
		goto a8
	}
	aq = ap
a9:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(an == 1) != 0 {
		goto ba
	}
bb:
	aP = aq
j:
	fk = m.G1
	if fk == 0 {
		goto bc
	}
	aQ = E
bd:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(an == 2) != 0 {
		goto be
	}
bf:
	fo = m.G1
	if fo == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fA = m.G1
	if fA == 1 {
		p = ak
		q = ah
		r = O
		s = ai
		t = g
		u = j
		v = aj
		w = 7
		goto a
	}
	ar = bN
	goto N
a0:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 36
	eO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bC = eU
	bD = eX
	E = eP
	al = eT
	bE = eV
	am = eQ
	aM = eW
	aN = eR
	aO = eS
	goto a1
c:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = aT
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ao
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 36
	bN = 0
	goto k
a2:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	an = e4
	goto a3
a4:
	e6 = m.G0
	bF = e6 - 48
	m.G0 = bF
	e7 = *(*int32)(unsafe.Add(a, uint32(E+40)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+380)))
	bG = e8 - 1
	e9 = *(*int32)(unsafe.Add(a, _consts[73]))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+560)))
	e = bF
	P = bG
	ao = fa
	bH = base.B2i32(bG < 0)
	goto a5
a6:
	if bH != 0 {
		aP = P
		goto j
	}
	if ao&-3 == 0 {
		aP = P
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, _consts[73]))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+572)))
	if fd&8 != 0 {
		goto bh
	}
	bI = P
bi:
	ap = bI
	goto a7
bh:
	bI = 0
	goto bi
a8:
	m.StepsLeft = b - 1
	ff = Fn8187(m, ap)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		aR = ap
		aS = E
		aT = 0
		goto c
	}
	aq = ff
	goto a9
ba:
	m.StepsLeft = b - 1
	fi = Fn4769(m, ao, am, aq)
	a = m.M
	b = m.StepsLeft
	bK = 1
	fj = m.G1
	if fj == bK {
		aR = aq
		aS = E
		aT = bK
		goto c
	}
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 18690080
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aO
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL
	aQ = e + 8
	goto bd
be:
	m.StepsLeft = b - 1
	fm = Fn4142(m, 3159, aQ, al)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		aR = aP
		aS = aQ
		aT = 2
		goto c
	}
	goto bf
bg:
	fp = *(*int32)(unsafe.Add(a, uint32(al)))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 48
	if fp != 0 {
		goto bj
	}
	bM = fq
bk:
	bN = bM
	goto k
bj:
	bM = 0
	goto bk
O:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ar
	aU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aU != 0 {
		aV = aU
		bW = ar
		bX = O
		bY = ai
		bZ = g
		b0 = j
		b1 = aj
		goto S
	}
	bO = aU
	goto P
R:
	m.G0 = G + 16
	m.StepsLeft = b
	return 2
T:
	aW = 0
	fE = m.G1
	if fE == 2 {
		goto bl
	}
	Q = aV
	b3 = aW
bm:
	fL = m.G1
	if fL == 2 {
		goto bn
	}
	aX = aW
bo:
	fS = m.G1
	if fS == 0 {
		goto bp
	}
	R = b3
	b5 = aW
bq:
	fU = m.G1
	if fU == 0 {
		goto br
	}
bs:
	fV = m.G1
	b6 = 0
	if base.B2i32(fV == b6)|base.B2i32(aX == b6) != 0 {
		goto bt
	}
bu:
	fX = m.G1
	if fX == 0 {
		goto bv
	}
bw:
	fY = m.G1
	if fY == 0 {
		goto bx
	}
	aY = R
by:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(aX == 1) != 0 {
		goto bz
	}
bA:
	f2 = m.G1
	if f2 == 0 {
		goto bB
	}
bC:
	gc = m.G1
	if gc == 1 {
		p = aV
		q = bW
		r = bX
		s = bY
		t = bZ
		u = b0
		v = b1
		w = 8
		goto a
	}
	goto U
bl:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 8
	fI = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	fK = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	Q = fJ
	b3 = fK
	goto bm
l:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = b9
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = Q
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	goto bC
bn:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	aX = fR
	goto bo
bp:
	fT = m.G0
	b4 = fT - 16
	m.G0 = b4
	R = b4
	b5 = base.B2i32(4294967287 < uint32(Q-9))
	goto bq
br:
	if b5 != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4007(m, 16905097, R)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		b8 = R
		b9 = 0
		goto l
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	m.StepsLeft = b - 1
	fZ = Fn4121(m)
	a = m.M
	b = m.StepsLeft
	aY = fZ
	goto by
bz:
	m.StepsLeft = b - 1
	Fn4136(m, aY, Q)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	f1 = m.G1
	if f1 == b7 {
		b8 = aY
		b9 = b7
		goto l
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	be = Fn6331(m, e, g)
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
	Fn6213(m, e, B, 16843089)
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
	bs = Fn5862(m, I, y, 48)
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
	bC = Fn5862(m, N, L, 48)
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
func Fn6411(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, am, o, an int32
	var p, bd, be, bf, bg, bh, bi, bj, e, bk, bl, ao, bm, O, f, bn int32
	var bo, P, Q, ap, aq, ar, bp, as, bq, br, u, bs, at, bt, au, bu int32
	var bv, bw, bx, by, bz, bA, E, bB, bC, bD, bE, bF, bG, bH, bI, av int32
	var aw, bJ, bK, ax, bL, bM, bN, bO, bP, bQ, ay, bR, bS, bT, bU, bV int32
	var az, bW, v, bX, bY, aA, bZ, R, b0, b1, b2, S, b3, aB, T, b4 int32
	var b5, aC, F, aD, aE, aF, b6, b7, aG, aH, b8, aI, b9, G, U, q int32
	var ca, V, cb, cc, cd, ce, cf, w, cg, ch, ci, cj, ck, W, X, H int32
	var aJ, aK, cl, cm, cn, co, cp, cq, cr, aL, cs, ct, Y, aM, cu, cv int32
	var cw, Z, aa, cx, aN, cy, cz, aO, cA, cB, cC, cD, cE, cF, cG, x int32
	var cH, cI, cJ, aP, cK, d, cL, aQ, cM, cN, y, cO, cP, cQ, I, cR int32
	var ab, ac, cS, cT, ad, cU, z, cV, cW, aR, J, K, cX, cY, cZ, c0 int32
	var aS, c1, n, aT, ae, af, c2, c3, L, c4, ag, c5, c6, c7, c8, c9 int32
	var A, da, db, dc, dd, de, ah, ai, N, aU, aV, df, dg, dh, di, dj int32
	var dk, dl, aW, dm, dn, aj, aX, do, dp, dq, ak, al, dr, aY, ds, dt int32
	var aZ, du, dv, dw, dx, dy, dz, dA, B, dB, dC, dD, a0, dE, g, dF int32
	var a1, dG, dH, r, dI, dJ, dK, a2, dL, dM, C, dN, h, i, j, k int32
	var l, dO, dP, dQ, dR, dS, dT, D, dU, dV, dW int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	c = l0
	am = s
	o = s
	an = s
	p = s
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	e = s
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	O = am
	f = an
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	u = O
o:
	bs = m.G1
	if u != 0 {
		goto p
	}
	at = 1
q:
	if at != 0 {
		goto r
	}
	R = u
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	S = R
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	G = S
	U = o
	q = p
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	d = G
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	I = U
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	ac = I
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	ad = ac
d:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	J = c
	K = ad
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
c:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	n = J
	aT = d
	ae = K
	af = q
L:
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	L = aT
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
	g = L
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	a2 = ae
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
T:
	C = g
b:
	dN = m.G1
	if dN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	am = bc
	o = a9
	an = ba
	p = bb
	goto i
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = l
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	e = bj
	goto k
l:
	bl = m.G0
	ao = bl - 16
	m.G0 = ao
	bm = *(*int32)(unsafe.Add(a, _consts[53]))
	O = bm
	f = ao
	goto m
n:
	if O == 0 {
		goto V
	}
W:
	br = *(*int32)(unsafe.Add(a, _consts[75]))
	u = br
	goto o
V:
	bo = m.G0
	P = 16
	Q = bo - P
	m.G0 = Q
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq+P)))
	as = *(*int32)(unsafe.Add(a, uint32(bp+32)))
	m.G0 = Q + P
	bq = base.B2i32(base.B2i32(as == ar) == 0)
	if base.B2i32(as == ar) == 0 {
		n = c
		aT = bq
		ae = o
		af = p
		goto L
	}
	goto W
p:
	at = bs
	goto q
r:
	bt = m.G1
	au = 0
	if base.B2i32(bt == au)|base.B2i32(e == au) != 0 {
		goto X
	}
	v = u
Y:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
aa:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 1) != 0 {
		goto ab
	}
ac:
	R = v
	goto s
X:
	bu = m.G1
	if bu == 2 {
		goto ad
	}
	E = 67
ae:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto af
	}
	av = 0
ag:
	if base.B2i32(bB == 0)|base.B2i32(av == 0) != 0 {
		goto ah
	}
	ax = E
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = m.G1
	if bW == 1 {
		h = c
		i = u
		j = o
		k = p
		l = 0
		goto a
	}
	v = az
	goto Y
ad:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	E = bA
	goto ae
ak:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ay
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = E
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ay
	az = 0
	goto e
af:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	av = bI
	goto ag
ah:
	aw = 0
	m.StepsLeft = b - 1
	bJ = Fn3057(m, aw, E)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ak
	}
	ax = bJ
	goto ai
aj:
	az = ax
	goto e
Z:
	*(*int32)(unsafe.Add(a, _consts[75])) = v
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3069(m, v, 66, 2)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		h = c
		i = v
		j = o
		k = p
		l = aA
		goto a
	}
	goto ac
t:
	m.StepsLeft = b - 1
	b1 = Fn7926(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = c
		i = R
		j = o
		k = p
		l = 2
		goto a
	}
	S = b1
	goto u
v:
	aB = base.I32_rem_u_s(S, int32(67))
	T = *(*int32)(unsafe.Add(a, _consts[75]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if b4&32 != 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T+20)))
	aC = b5
am:
	F = *(*int32)(unsafe.Add(a, uint32(aB<<2+aC)))
	aD = 0
	aE = base.B2i32(F&-3 == aD)
	if aE == aD {
		goto an
	}
	aI = aE
ao:
	b9 = *(*int32)(unsafe.Add(a, _consts[74]))
	G = b9
	U = aI
	q = aB
	goto w
al:
	aC = T + 12
	goto am
an:
	aF = F + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if b6&1 != 0 {
		goto ap
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b7
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	b8 = base.B2i32(aH == c)
	if aH == c {
		C = F
		goto b
	}
	aI = b8
	goto ao
ap:
	aG = aF
	goto aq
x:
	V = 0
	cb = m.G1
	if cb == 2 {
		goto ar
	}
	W = G
	X = 8
	H = 18073280
	aJ = V
	aK = V
as:
	cl = m.G1
	if cl == 2 {
		goto at
	}
	aL = V
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	Z = aJ
	aa = aK
aw:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)|base.B2i32(aL == aN) != 0 {
		goto ax
	}
	aO = H
ay:
	cA = m.G1
	if cA == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		h = c
		i = G
		j = U
		k = q
		l = 3
		goto a
	}
	d = aP
	goto y
ar:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+16))
	W = cg
	X = ch
	H = ci
	aJ = ck
	aK = cj
	goto as
aA:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	aP = 0
	goto f
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aL = cr
	goto au
av:
	ct = m.G0
	Y = ct - 16
	m.G0 = Y
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aM
	cu = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	Z = cw
	aa = Y
	goto aw
ax:
	m.StepsLeft = b - 1
	cy = Fn4468(m, Z, W, X, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aA
	}
	aO = cy
	goto ay
az:
	m.G0 = aa + 16
	aP = aO
	goto f
z:
	aQ = d + 20
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cM&1 == 0 {
		goto aB
	}
	y = aQ
aC:
	cO = 2
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(y+4))) = c
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cQ = cP | 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cQ)
	I = base.B2i32(c == 0)
	goto A
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = cN
	goto aC
B:
	if I != 0 {
		ad = I
		goto d
	}
	ab = c & 3
	if ab != 0 {
		ad = ab
		goto d
	}
	ac = ab
	goto C
D:
	m.StepsLeft = b - 1
	Fn4461(m, d, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		h = c
		i = d
		j = ac
		k = q
		l = 4
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if cV&32 != 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aR = cW
aE:
	*(*int32)(unsafe.Add(a, uint32(aR+q<<2))) = d
	J = z
	K = base.B2i32(d == 0)
	goto G
aD:
	aR = z + 12
	goto aE
H:
	if K != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4461(m, J, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = J
		i = d
		j = K
		k = q
		l = 5
		goto a
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	aS = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aS
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	C = c1
	goto b
M:
	c3 = *(*int32)(unsafe.Add(a, _consts[74]))
	L = c3
	goto N
O:
	ag = 0
	c5 = m.G1
	if c5 == 2 {
		goto aF
	}
	ah = L
	ai = 8
	N = 18073280
	aU = ag
	aV = ag
aG:
	df = m.G1
	if df == 2 {
		goto aH
	}
	aW = ag
aI:
	dm = m.G1
	if dm == 0 {
		goto aJ
	}
	ak = aU
	al = aV
aK:
	dr = m.G1
	aY = 0
	if base.B2i32(dr == aY)|base.B2i32(aW == aY) != 0 {
		goto aL
	}
	aZ = N
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		h = n
		i = L
		j = ae
		k = af
		l = 6
		goto a
	}
	g = a0
	goto P
aF:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	db = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	de = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = da
	ai = db
	N = dc
	aU = de
	aV = dd
	goto aG
aO:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	a0 = 0
	goto g
aH:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aW = dl
	goto aI
aJ:
	dn = m.G0
	aj = dn - 16
	m.G0 = aj
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	do = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+328)))
	ak = dq
	al = aj
	goto aK
aL:
	m.StepsLeft = b - 1
	ds = Fn4468(m, ak, ah, ai, N)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aO
	}
	aZ = ds
	goto aM
aN:
	m.G0 = al + 16
	a0 = aZ
	goto g
Q:
	a1 = g + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if dG&1 == 0 {
		goto aP
	}
	r = a1
aQ:
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(r+4))) = n
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	dK = dJ | 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dK)
	if n == 0 {
		C = g
		goto b
	}
	if n&3 != 0 {
		C = g
		goto b
	}
	a2 = r
	goto R
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	r = dH
	goto aQ
S:
	m.StepsLeft = b - 1
	Fn4461(m, g, n)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = n
		i = g
		j = a2
		k = af
		l = 7
		goto a
	}
	goto T
U:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
}
func Fn6528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cm, cn, co, cp, cq, j, cr, cs, ct, cu, cv, cw, y, k, a8 int32
	var a9, ba, l, cx, cy, cz, cA, cB, cC, cD, e, cE, cF, bb, cG, ap int32
	var bc, bd, cH, cI, aq, c, z, A, cJ, be, cK, bf, cL, cM, cN, cO int32
	var cP, K, cQ, cR, cS, cT, n, ar, f, as, cU, cV, cW, cX, cY, cZ int32
	var c0, L, c1, c2, bg, o, bh, c3, c4, bi, at, c5, c6, c7, c8, c9 int32
	var au, da, db, dc, B, bj, bk, dd, de, df, dg, dh, di, dj, bl, dk int32
	var bm, dl, N, O, dm, bn, av, dn, do, g, dp, aw, bo, dq, bp, bq int32
	var dr, ds, dt, du, dv, dw, ax, dx, dy, dz, br, dA, bs, bt, ay, dB int32
	var P, dC, dD, az, dE, dF, dG, dH, dI, aA, dJ, dK, dL, C, bu, bv int32
	var dM, dN, dO, dP, dQ, dR, dS, bw, dT, bx, dU, Q, R, dV, by, aB int32
	var dW, dX, h, dY, aC, bz, dZ, bA, bB, d0, d1, d2, d3, d4, d5, aD int32
	var d6, d7, d8, bC, bD, d9, bE, bF, aE, ea, eb, S, aF, ec, bG, ed int32
	var ee, ef, eg, eh, T, ei, ej, ek, el, U, aG, aH, aI, em, en, eo int32
	var ep, eq, er, es, et, bH, bI, eu, ev, bJ, ew, ex, ey, ez, eA, eB int32
	var eC, V, eD, eE, eF, bK, eG, bL, eH, aJ, aK, aL, eI, eJ, eK, eL int32
	var eM, eN, W, eO, eP, eQ, bM, eR, D, eS, eT, bN, X, E, eU, aM int32
	var bO, Y, eV, eW, eX, eY, eZ, e0, Z, e1, e2, e3, e4, aa, aN, aO int32
	var aP, e5, e6, e7, e8, e9, fa, fb, fc, bP, bQ, fd, fe, bR, ff, fg int32
	var fh, fi, fj, fk, fl, ab, fm, fn, fo, bS, bT, fp, bU, fq, bV, ac int32
	var aQ, fr, bW, bX, aR, aS, fs, bY, ft, aT, fu, bZ, fv, ad, F, p int32
	var fw, fx, ae, fy, fz, fA, b0, b1, fB, af, fC, fD, fE, fF, fG, fH int32
	var ag, fI, fJ, fK, fL, ah, aU, aV, aW, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, b2, b3, fU, fV, b4, fW, fX, fY, fZ, f0, f1, f2, ai, f3, f4 int32
	var f5, b5, f6, b6, f7, aj, b7, aX, aY, f8, b8, b9, aZ, f9, a0, ga int32
	var ca, gb, cb, cc, ak, i, G, gc, gd, ge, gf, al, am, an, gg, a1 int32
	var gh, gi, gj, gk, gl, H, gm, gn, gp, gq, gr, a2, a3, ao, cd, ce int32
	var gs, gt, gu, gv, gw, gx, gy, cf, gz, gA, a4, cg, gB, gC, gD, a5 int32
	var a6, gE, ch, gF, gG, ci, gH, gI, gJ, gK, gL, gM, gN, I, gO, gP int32
	var gQ, cj, gR, q, gS, ck, gT, gU, J, cl, gV, gW, gX, a7, gY, r int32
	var s, t, u, v, w, gZ, g0, g1, g2, g3, g4, x, g5, g6, g7 int32
	_ = gW
	d = 0
	cm = m.G1
	if cm == 2 {
		goto l
	}
	y = l0
	k = l1
	a8 = d
	a9 = d
	ba = d
	l = d
m:
	cx = m.G1
	if cx == 2 {
		goto n
	}
	e = d
o:
	cE = m.G1
	if cE == 0 {
		goto p
	}
	c = a8
	z = a9
	A = ba
q:
	cJ = m.G1
	if A != 0 {
		goto r
	}
	be = 1
s:
	if be != 0 {
		goto t
	}
	X = z
	E = A
u:
	eU = m.G1
	if eU == 0 {
		goto v
	}
	Y = y
w:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	bU = Y
y:
	fq = m.G1
	if fq == 0 {
		goto z
	}
	ac = bU
	aQ = k
A:
	fr = m.G1
	if ac != 0 {
		goto B
	}
	bW = 1
C:
	if bW == 0 {
		ak = ac
		i = aQ
		G = X
		goto b
	}
	bX = ac
	aR = aQ
	aS = X
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = m.G1
	if fs == 0 {
		goto E
	}
	ad = bX
	F = aR
	p = aS
F:
	fw = m.G1
	if fw == 0 {
		goto G
	}
	ae = ad
H:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	b0 = ae
J:
	b1 = b0
K:
	fB = m.G1
	if fB != 0 {
		goto L
	}
	af = c + 8
M:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b6 = af
O:
	f7 = m.G1
	if f7 == 0 {
		goto P
	}
	aX = b6
	aY = F
Q:
	f8 = m.G1
	if f8 == 0 {
		ak = aX
		i = aY
		G = p
		goto b
	}
	b8 = aX
	b9 = aY
	aZ = p
R:
	f9 = m.G1
	if f9 == 0 {
		goto S
	}
	cb = b8
	cc = b9
T:
	ak = cb
	i = cc
	G = aZ
b:
	gc = m.G1
	if gc == 0 {
		goto U
	}
	al = ak
	am = E
	an = l
V:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	q = G
X:
	gS = m.G1
	if gS == 0 {
		goto Y
	}
	cl = al
Z:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
ab:
	a7 = q
d:
	gY = m.G1
	if gY == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = cr
	k = cw
	a8 = cs
	a9 = ct
	ba = cu
	l = cv
	goto m
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = w
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
	m.StepsLeft = b
	return 0
n:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e = cD
	goto o
p:
	cF = m.G0
	bb = cF - 48
	m.G0 = bb
	cG = m.G0
	ap = cG - 16
	m.G0 = ap
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	cH = *(*int32)(unsafe.Add(a, uint32(bd+248)))
	if cH == 0 {
		goto ad
	}
	aq = 2
ae:
	m.G0 = ap + 16
	c = bb
	z = aq
	A = base.B2i32(aq == 2)
	goto q
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(bd+244)))
	aq = cI
	goto ae
r:
	be = cJ
	goto s
t:
	cK = m.G1
	bf = 0
	if base.B2i32(cK == bf)|base.B2i32(e == bf) != 0 {
		goto af
	}
	D = z
ag:
	eS = m.G1
	if eS == 0 {
		goto ah
	}
	bN = A
ai:
	X = D
	E = bN
	goto u
af:
	cL = m.G1
	if cL == 2 {
		goto aj
	}
	n = y
	ar = d
	f = k
	as = z
ak:
	cU = m.G1
	if cU == 2 {
		goto al
	}
	L = d
am:
	c1 = m.G1
	if c1 != 0 {
		goto an
	}
	c2 = m.G0
	bg = c2 - 16
	m.G0 = bg
	o = bg
	bh = base.B2i32(n+1073741824 < 0)
ao:
	c3 = m.G1
	if bh|c3 != 0 {
		goto ap
	}
	bt = 1
	ay = n<<(uint(bt)%32) | bt
aq:
	dB = m.G1
	if dB == 0 {
		goto ar
	}
	P = ay
as:
	dC = m.G1
	if dC|P != 0 {
		goto at
	}
	bF = 1
	aE = f<<(uint(bF)%32) | bF
au:
	ea = m.G1
	if ea == 0 {
		goto av
	}
	S = aE
	aF = f
aw:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(L == 2) != 0 {
		goto ax
	}
	bL = S
ay:
	eH = m.G1
	if eH == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eR = m.G1
	if eR == 1 {
		r = y
		s = k
		t = z
		u = A
		v = l
		w = 0
		goto a
	}
	D = bM
	goto ag
aj:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = cT
	ar = cS
	f = cR
	as = cQ
	goto ak
c:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aL
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = o
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	bM = 0
	goto e
al:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	L = c0
	goto am
an:
	o = ar
	bh = ar
	goto ao
ap:
	c4 = m.G1
	bi = 0
	if base.B2i32(c4 == bi)|base.B2i32(L == bi) != 0 {
		goto aA
	}
	bs = n
aB:
	ay = bs
	goto aq
aA:
	at = 0
	c5 = m.G1
	if c5 == 2 {
		goto aC
	}
	B = n
	bj = at
	bk = at
aD:
	dd = m.G1
	if dd == 2 {
		goto aE
	}
	bl = at
aF:
	dk = m.G1
	if dk == 0 {
		goto aG
	}
	N = bj
	O = bk
aH:
	dm = m.G1
	bn = 0
	if base.B2i32(dm == bn)|base.B2i32(bl == bn) != 0 {
		goto aI
	}
	g = N
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dA = m.G1
	if dA == 1 {
		aJ = n
		aK = f
		aL = 0
		goto c
	}
	bs = br
	goto aB
aC:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	db = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	B = da
	bj = db
	bk = dc
	goto aD
aL:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = B
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = O
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	br = 0
	goto f
aE:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bl = dj
	goto aF
aG:
	bm = B >> 31
	dl = *(*int32)(unsafe.Add(a, _consts[18]))
	N = dl
	O = bm ^ B - bm
	goto aH
aI:
	av = 1
	m.StepsLeft = b - 1
	dn = Fn3246(m, N, av, av)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == av {
		goto aL
	}
	g = dn
	goto aJ
aK:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw&16384 != 0 {
		goto aM
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = O
	bp = aw
	bq = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bq
	if B < 0 {
		goto aO
	}
aP:
	br = g
	goto f
aM:
	bo = aw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = bo
	bq = O
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(g))) = bp & -8193
	goto aP
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	P = base.B2i32(f+1073741824 < 0)
	goto as
at:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(L == 1) != 0 {
		goto aQ
	}
	bE = P
aR:
	aE = bE
	goto au
aQ:
	az = 0
	dE = m.G1
	if dE == 2 {
		goto aS
	}
	C = f
	bu = az
	bv = az
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	bw = az
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
	Q = bu
	R = bv
aX:
	dV = m.G1
	by = 0
	if base.B2i32(dV == by)|base.B2i32(bw == by) != 0 {
		goto aY
	}
	h = Q
aZ:
	dY = m.G1
	if dY == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = 1
	d9 = m.G1
	if d9 == bD {
		aJ = P
		aK = f
		aL = bD
		goto c
	}
	bE = bC
	goto aR
aS:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = dJ
	bu = dK
	bv = dL
	goto aT
a1:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = R
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	bC = 0
	goto g
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bw = dS
	goto aV
aW:
	bx = C >> 31
	dU = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = dU
	R = bx ^ C - bx
	goto aX
aY:
	aB = 1
	m.StepsLeft = b - 1
	dW = Fn3246(m, Q, aB, aB)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == aB {
		goto a1
	}
	h = dW
	goto aZ
a0:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC&16384 != 0 {
		goto a2
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = R
	bA = aC
	bB = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bB
	if C < 0 {
		goto a4
	}
a5:
	bC = h
	goto g
a2:
	bz = aC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	bA = bz
	bB = R
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(h))) = bA & -8193
	goto a5
av:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aE
	eb = *(*int32)(unsafe.Add(a, _consts[76]))
	S = eb
	aF = o + 8
	goto aw
ax:
	bG = 2
	ed = m.G1
	if ed == bG {
		goto a6
	}
	U = as
	aG = S
	aH = bG
	aI = aF
a7:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto a8
	}
	bH = 0
a9:
	if base.B2i32(em == 0)|base.B2i32(bH == 0) != 0 {
		goto ba
	}
	bJ = U
bb:
	ew = m.G1
	if ew == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eG = m.G1
	if eG == 1 {
		aJ = S
		aK = aF
		aL = 2
		goto c
	}
	bL = bK
	goto ay
a6:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+8))
	el = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = ei
	aG = ej
	aH = ek
	aI = el
	goto a7
bd:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bI
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aI
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bK = 0
	goto h
a8:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bH = et
	goto a9
ba:
	bI = 0
	m.StepsLeft = b - 1
	eu = Fn8631(m, U, aG, aH, aI, 10, bI)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bd
	}
	bJ = eu
	goto bb
bc:
	bK = bJ
	goto h
az:
	m.G0 = o + 16
	bM = bL
	goto e
ah:
	eT = base.B2i32(D != 10)
	if D != 10 {
		a7 = D
		goto d
	}
	bN = eT
	goto ai
v:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aM
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	Y = c + 8
	goto w
x:
	eW = m.G1
	if eW == 2 {
		goto be
	}
	aa = 3625
	aN = Y
	aO = -1
	aP = 0
bf:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bg
	}
	bP = 0
bh:
	if base.B2i32(e5 == 0)|base.B2i32(bP == 0) != 0 {
		goto bi
	}
	bR = aa
bj:
	ff = m.G1
	if ff == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = 1
	fp = m.G1
	if fp == bT {
		r = Y
		s = k
		t = X
		u = E
		v = l
		w = bT
		goto a
	}
	bU = bS
	goto y
be:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = e1
	aN = e2
	aO = e3
	aP = e4
	goto bf
bl:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aP
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	bS = 0
	goto i
bg:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bP = fc
	goto bh
bi:
	bQ = 0
	m.StepsLeft = b - 1
	fd = Fn8086(m, aa, aN, aO, aP, bQ)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bl
	}
	bR = fd
	goto bj
bk:
	bS = bR
	goto i
z:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = base.B2i32(0 <= bV)
	aQ = bV
	goto A
B:
	bW = fr
	goto C
E:
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	ft = base.B2i32(bY != 27)
	if bY != 27 {
		b8 = ft
		b9 = aR
		aZ = aS
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	bZ = fu ^ -1
	fv = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	ad = base.B2i32(bZ&fv == 0)
	F = aT
	p = bZ
	goto F
G:
	if ad != 0 {
		b1 = ad
		goto K
	}
	fx = *(*int32)(unsafe.Add(a, uint32(F+28)))
	ae = fx
	goto H
I:
	m.StepsLeft = b - 1
	fz = Fn8007(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		r = ae
		s = F
		t = p
		u = E
		v = l
		w = 2
		goto a
	}
	b0 = fz
	goto J
L:
	af = b1
	goto M
N:
	fD = m.G1
	if fD == 2 {
		goto bm
	}
	ah = 3625
	aU = af
	aV = -1
	aW = 0
bn:
	fM = m.G1
	fN = m.G1
	if fN == 2 {
		goto bo
	}
	b2 = 0
bp:
	if base.B2i32(fM == 0)|base.B2i32(b2 == 0) != 0 {
		goto bq
	}
	b4 = ah
br:
	fW = m.G1
	if fW == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f6 = m.G1
	if f6 == 1 {
		r = af
		s = F
		t = p
		u = E
		v = l
		w = 3
		goto a
	}
	b6 = b5
	goto O
bm:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(ag)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = fI
	aU = fJ
	aV = fK
	aW = fL
	goto bn
bt:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = b3
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aW
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	b5 = 0
	goto j
bo:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	b2 = fT
	goto bp
bq:
	b3 = 0
	m.StepsLeft = b - 1
	fU = Fn8086(m, ah, aU, aV, aW, b3)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bt
	}
	b4 = fU
	goto br
bs:
	b5 = b4
	goto j
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = base.B2i32(aj < 0)
	if aj < 0 {
		bX = b7
		aR = aj
		aS = p
		goto D
	}
	aX = b7
	aY = aj
	goto Q
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ga = base.B2i32(a0 != -1)
	if a0 != -1 {
		ak = ga
		i = a0
		G = aZ
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ca
	gb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cb = ca
	cc = gb
	goto T
U:
	if i != 0 {
		gd = *(*int32)(unsafe.Add(a, uint32(c)+40))
		ge = *(*int32)(unsafe.Add(a, uint32(c)+32))
		gf = *(*int32)(unsafe.Add(a, _consts[77]))
		al = gf
		am = gd
		an = ge
		goto V
	}
	a7 = 2
	goto d
W:
	a1 = 0
	gh = m.G1
	if gh == 2 {
		goto bu
	}
	a2 = al
	a3 = 12
	ao = 18073612
	cd = a1
	ce = a1
bv:
	gs = m.G1
	if gs == 2 {
		goto bw
	}
	cf = a1
bx:
	gz = m.G1
	if gz == 0 {
		goto by
	}
	a5 = cd
	a6 = ce
bz:
	gE = m.G1
	ch = 0
	if base.B2i32(gE == ch)|base.B2i32(cf == ch) != 0 {
		goto bA
	}
	ci = ao
bB:
	gH = m.G1
	if gH == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gR = m.G1
	if gR == 1 {
		r = al
		s = i
		t = G
		u = am
		v = an
		w = 4
		goto a
	}
	q = cj
	goto X
bu:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 20
	gl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(H)))
	gn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	a2 = gm
	a3 = gn
	ao = gp
	cd = gr
	ce = gq
	goto bv
bD:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	cj = 0
	goto k
bw:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cf = gy
	goto bx
by:
	gA = m.G0
	a4 = gA - 16
	m.G0 = a4
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cg
	gB = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+328)))
	a5 = gD
	a6 = a4
	goto bz
bA:
	m.StepsLeft = b - 1
	gF = Fn4468(m, a5, a2, a3, ao)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bD
	}
	ci = gF
	goto bB
bC:
	m.G0 = a6 + 16
	cj = ci
	goto k
Y:
	ck = q + 20
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if gT&1 == 0 {
		goto bE
	}
	J = ck
bF:
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J+8))) = am
	*(*int32)(unsafe.Add(a, uint32(J+4))) = an
	cl = J
	goto Z
bE:
	gU = *(*int32)(unsafe.Add(a, uint32(ck)))
	J = gU
	goto bF
aa:
	m.StepsLeft = b - 1
	gW = Fn6071(m, q)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		r = cl
		s = i
		t = q
		u = am
		v = an
		w = 5
		goto a
	}
	goto ab
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return a7
}
func Fn6623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bO, bP, bQ, bR, bS, g, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var F, h, aP, S, z, T, x, G, A, b2, b3, b4, b5, b6, b7, b8 int32
	var i, b9, ca, H, cb, aQ, cc, aR, ae, cd, ce, cf, cg, ch, I, ci int32
	var cj, ck, cl, cm, af, ag, U, aS, aT, cn, co, cp, cq, cr, cs, ct int32
	var aU, cu, cv, ah, aV, cw, cx, cy, ai, aj, cz, aW, cA, cB, aX, cC int32
	var cD, cE, cF, cG, cH, cI, J, cJ, cK, cL, aY, cM, d, cN, aZ, cO int32
	var cP, ak, a0, V, K, W, cQ, al, am, cR, a1, cS, X, cT, an, ao int32
	var a2, ap, aq, j, cU, cV, cW, e, cX, cY, cZ, ar, a3, a4, c0, c1 int32
	var a5, c2, a6, c, as, at, B, c3, c4, c5, c6, c7, c8, Y, c9, da int32
	var db, dc, au, L, av, aw, dd, de, df, dg, dh, di, dj, a7, dk, dl int32
	var dm, dn, ax, a8, a9, ay, do, ba, dp, dq, bb, dr, ds, dt, du, dv int32
	var dw, dx, Z, dy, dz, dA, bc, dB, az, dC, aA, bd, be, dD, dE, bf int32
	var dF, bg, aa, aB, aC, dG, bh, bi, aD, aE, dH, dI, n, dJ, N, dK int32
	var dL, dM, dN, dO, O, dP, dQ, dR, dS, dT, y, bj, bk, bl, bm, dU int32
	var dV, dW, dX, dY, dZ, d0, aF, d1, d2, P, d3, ab, bn, bo, bp, bq int32
	var aG, C, D, aH, d4, br, d5, d6, ac, d7, d8, bs, d9, E, ea, eb int32
	var ec, bt, bu, ed, ee, ef, eg, eh, ei, Q, ej, ek, el, bv, em, k int32
	var en, eo, R, ep, bw, eq, er, es, bx, et, ad, by, bz, bA, aI, aJ int32
	var eu, ev, ew, bB, bC, ex, bD, ey, ez, eA, aK, eB, eC, eD, eE, eF int32
	var bE, aL, aM, aN, eG, eH, eI, bF, eJ, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, eK, eL, aO, eM, eN, eO, o, p, q, r, s, t, u, v, w int32
	var eP, eQ, eR, eS, eT, eU, l, eV, eW, eX int32
	var eY, eZ, e0, e1 int64
	f = 0
	bO = m.G1
	if bO == 2 {
		goto h
	}
	F = l0
	h = l1
	aP = f
	S = f
	z = f
	T = f
	x = f
	G = f
	A = f
i:
	b2 = m.G1
	if b2 == 2 {
		goto j
	}
	i = f
k:
	b9 = m.G1
	if b9 == 0 {
		goto l
	}
	H = aP
m:
	cb = m.G1
	if H != 0 {
		goto n
	}
	aQ = 1
o:
	if aQ != 0 {
		goto p
	}
	bG = F
	bH = H
	bI = S
	bJ = z
	bK = T
	bL = x
	bM = G
	bN = A
q:
	eK = m.G1
	if eK == 0 {
		goto r
	}
	aO = bG
s:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 7) != 0 {
		goto t
	}
u:
	eO = m.G1
	if eO == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 36
	bS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = bT
	h = b1
	aP = bU
	S = bV
	z = bW
	T = bX
	x = bY
	G = bZ
	A = b0
	goto i
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = w
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = v
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 36
	m.StepsLeft = b
	return 0
j:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	i = b8
	goto k
l:
	ca = *(*int32)(unsafe.Add(a, uint32(h+84)))
	H = base.B2i32(ca == 0)
	goto m
n:
	aQ = cb
	goto o
p:
	cc = m.G1
	aR = 0
	if base.B2i32(cc == aR)|base.B2i32(i == aR) != 0 {
		goto w
	}
	d = T
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	V = F
	K = H
	W = S
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	am = W
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	X = am
b:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	ap = V
	aq = K
	j = G
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	e = X
H:
	cX = m.G1
	if cX == 0 {
		goto I
	}
	c = ap
	as = aq
	at = z
	B = A
J:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	az = as
L:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	aa = az
	aB = at
	aC = x
N:
	dG = m.G1
	if aa != 0 {
		goto O
	}
	bh = 1
P:
	if bh != 0 {
		goto Q
	}
	aL = aa
	aM = aB
	aN = aC
R:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
	bF = c
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	bG = bF
	bH = aL
	bI = e
	bJ = aM
	bK = d
	bL = aN
	bM = j
	bN = B
	goto q
w:
	ae = 0
	cd = m.G1
	if cd == 2 {
		goto V
	}
	af = F
	ag = 8
	U = 18074656
	aS = ae
	aT = ae
W:
	cn = m.G1
	if cn == 2 {
		goto X
	}
	aU = ae
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	ai = aS
	aj = aT
aa:
	cz = m.G1
	aW = 0
	if base.B2i32(cz == aW)|base.B2i32(aU == aW) != 0 {
		goto ab
	}
	aX = U
ac:
	cC = m.G1
	if cC == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cM = m.G1
	if cM == 1 {
		o = F
		p = H
		q = S
		r = z
		s = T
		t = x
		u = G
		v = A
		w = 0
		goto a
	}
	d = aY
	goto x
V:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	af = ci
	ag = cj
	U = ck
	aS = cm
	aT = cl
	goto W
ae:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ai
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	aY = 0
	goto c
X:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aU = ct
	goto Y
Z:
	cv = m.G0
	ah = cv - 16
	m.G0 = ah
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aV
	cw = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+328)))
	ai = cy
	aj = ah
	goto aa
ab:
	m.StepsLeft = b - 1
	cA = Fn4468(m, ai, af, ag, U)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ae
	}
	aX = cA
	goto ac
ad:
	m.G0 = aj + 16
	aY = aX
	goto c
y:
	aZ = d + 20
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cO&1 == 0 {
		goto af
	}
	ak = aZ
ag:
	*(*int32)(unsafe.Add(a, uint32(ak))) = h
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	V = ak
	K = a0
	W = base.B2i32(a0 == 0)
	goto z
af:
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = cP
	goto ag
A:
	if W != 0 {
		X = W
		goto b
	}
	al = K & 3
	if al != 0 {
		X = al
		goto b
	}
	am = al
	goto B
C:
	m.StepsLeft = b - 1
	Fn4461(m, d, K)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cS = m.G1
	if cS == a1 {
		o = V
		p = K
		q = am
		r = z
		s = d
		t = x
		u = G
		v = A
		w = a1
		goto a
	}
	goto D
E:
	an = h + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(V+4))) = ao
	a2 = ao + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = a2
	ap = an
	aq = a2
	j = ao
	goto F
G:
	m.StepsLeft = b - 1
	cV = Fn4586(m, 12)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		o = ap
		p = aq
		q = X
		r = z
		s = d
		t = x
		u = j
		v = A
		w = 2
		goto a
	}
	e = cV
	goto H
I:
	cY = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e
	cZ = *(*int32)(unsafe.Add(a, uint32(h+84)))
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = 0
	a4 = base.B2i32(ar == a3)
	if a4 == a3 {
		goto ah
	}
	a6 = ar
ai:
	c = cZ
	as = a6
	at = a4
	B = h - -64
	goto J
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	a5 = c1 + 320
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(c2)
	a6 = a5
	goto ai
K:
	c4 = m.G1
	if c4 == 2 {
		goto aj
	}
	au = 0
	L = c
	av = j
	aw = e
ak:
	dd = m.G1
	if dd == 2 {
		goto al
	}
	a7 = f
am:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto an
	}
	dm = *(*int32)(unsafe.Add(a, uint32(L+16)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = -1
	a8 = base.B2i32(dm == int32(1)<<(uint(dn)%32))
ao:
	if a8 != 0 {
		goto ap
	}
	a9 = 1
aq:
	ay = 0
	do = m.G1
	if base.B2i32(do == ay)|base.B2i32(a7 == ay) != 0 {
		goto ar
	}
	ba = ay
as:
	if ba != 0 {
		goto at
	}
	bb = ax
au:
	dr = m.G1
	if dr == 0 {
		bc = bb
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dB = m.G1
	if dB == 1 {
		o = c
		p = as
		q = e
		r = at
		s = d
		t = x
		u = j
		v = B
		w = 3
		goto a
	}
	az = bc
	goto L
aj:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	da = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	db = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	au = dc
	L = c9
	av = da
	aw = db
	goto ak
av:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bc = 0
	goto d
al:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	a7 = dj
	goto am
an:
	ax = au
	a8 = au
	goto ao
ap:
	a9 = dk
	goto aq
ar:
	ba = a9
	goto as
at:
	m.StepsLeft = b - 1
	dp = Fn7461(m, L, av, aw)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto av
	}
	bb = dp
	goto au
M:
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = 0
	be = base.B2i32(aA == bd)
	if be == bd {
		goto aw
	}
	bg = aA
ax:
	aa = base.B2i32(0 <= az)
	aB = bg
	aC = be
	goto N
aw:
	dD = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	bf = dE + 320
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(dF)
	bg = bf
	goto ax
O:
	bh = dG
	goto P
Q:
	bi = aa
	aD = aB
	aE = aC
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto az
	}
	n = bi
aA:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 4) != 0 {
		goto aB
	}
	k = aD
aC:
	en = m.G1
	if en == 0 {
		goto aD
	}
	R = aE
aE:
	ep = m.G1
	if R != 0 {
		goto aF
	}
	bw = 1
aG:
	if bw != 0 {
		goto aH
	}
	aI = n
	aJ = R
aI:
	eu = m.G1
	if eu == 0 {
		goto aJ
	}
	bB = aI
	bC = aJ
aK:
	ex = m.G1
	if ex == 0 {
		goto aL
	}
	bE = bB
aM:
	aL = bE
	aM = k
	aN = bC
	goto R
az:
	dI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = dI
	goto aA
aB:
	N = 0
	dK = m.G1
	if dK == 2 {
		goto aN
	}
	y = c
	bj = N
	bk = N
	bl = N
	bm = N
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aF = N
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	aG = bj
	C = bk
	D = bl
	aH = bm
aS:
	d4 = m.G1
	br = 0
	if base.B2i32(d4 == br)|base.B2i32(aF == br) != 0 {
		goto aT
	}
	ac = aH
aU:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aF == 1) != 0 {
		goto aV
	}
	E = aG
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	em = m.G1
	if em == 1 {
		o = c
		p = n
		q = e
		r = aD
		s = d
		t = aE
		u = j
		v = B
		w = 4
		goto a
	}
	k = bv
	goto aC
aN:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(O)))
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	y = dP
	bj = dT
	bk = dQ
	bl = dR
	bm = dS
	goto aO
f:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bu
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bt
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	bv = 0
	goto e
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aF = d0
	goto aQ
aR:
	d2 = m.G0
	P = d2 - 32
	m.G0 = P
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = d3
	eY = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = eZ
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bn = int32(12) << (uint(ab) % 32)
	if 5 <= uint32(ab) {
		goto aY
	}
	bp = ab
	bq = 0
aZ:
	aG = bp
	C = P
	D = int32(int64(bq) + int64(bn))
	aH = bn
	goto aS
aY:
	bo = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[78])))
	bp = bo
	bq = bo << 2
	goto aZ
aT:
	m.StepsLeft = b - 1
	d5 = Fn4586(m, D)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bt = aH
		bu = 0
		goto f
	}
	ac = d5
	goto aU
aV:
	m.StepsLeft = b - 1
	d8 = Fn4586(m, 24)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d9 = m.G1
	if d9 == bs {
		bt = ac
		bu = bs
		goto f
	}
	E = d8
	goto aW
aX:
	if D == 0 {
		goto g
	}
	if D == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y+20)))
	base.MemoryCopy(m, ac, eb, D)
g:
	ec = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ec
	e0 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = e1
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ac
	m.G0 = C + 32
	bv = E
	goto e
aD:
	eo = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = base.B2i32(eo != n)
	goto aE
aF:
	bw = ep
	goto aG
aH:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(i == 5) != 0 {
		goto a0
	}
	bx = R
a1:
	et = m.G1
	if et == 0 {
		goto a2
	}
	bz = n
	bA = bx
a3:
	aI = bz
	aJ = bA
	goto aI
a0:
	m.StepsLeft = b - 1
	er = Fn7461(m, k, j, e)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		o = c
		p = n
		q = e
		r = k
		s = d
		t = R
		u = j
		v = B
		w = 5
		goto a
	}
	bx = er
	goto a1
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	by = base.B2i32(ad == n)
	if ad == n {
		bB = by
		bC = ad
		goto aK
	}
	bz = by
	bA = ad
	goto a3
aJ:
	ev = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if !(5 <= uint32(ew)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, ev)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, k)
	a = m.M
	b = m.StepsLeft
	bi = aI
	aD = k
	aE = aJ
	goto ay
aL:
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	if bD != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(h+84))) = k
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	if aK != 0 {
		goto a6
	}
a7:
	eE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if !(5 <= uint32(eF)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, eE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, c)
	a = m.M
	b = m.StepsLeft
	bE = aK
	goto aM
a4:
	ey = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(ez+320))) = uint8(eA)
	goto a5
a6:
	eB = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+12)))
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(eC+320))) = uint8(eD)
	goto a7
S:
	m.StepsLeft = b - 1
	eH = Fn6071(m, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = c
		p = aL
		q = e
		r = aM
		s = d
		t = aN
		u = j
		v = B
		w = 6
		goto a
	}
	bF = eH
	goto T
U:
	m.StepsLeft = b
	return d
r:
	eL = *(*int32)(unsafe.Add(a, _consts[79]))
	aO = eL
	goto s
t:
	m.StepsLeft = b - 1
	Fn3987(m, aO, 16897848, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		o = aO
		p = bH
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 7
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a8, a9, ba, bb, bc, h, bd, be, bf, bg, bh, bi, bj, bk, c int32
	var k, T, au, av, aw, U, C, bl, bm, bn, bo, bp, bq, br, l, bs int32
	var bt, D, ax, ay, V, W, az, bu, E, X, bv, F, d, e, G, bw int32
	var bx, H, by, aA, bz, bA, Y, bB, aB, bC, aC, aD, Z, I, J, bD int32
	var bE, K, bF, bG, aE, bH, aa, bI, aF, bJ, aG, bK, aH, i, aI, y int32
	var bL, ab, z, o, bM, bN, bO, bP, aJ, bQ, bR, aK, aL, bS, bT, L int32
	var N, bU, bV, bW, bX, bY, bZ, A, b0, b1, b2, b3, b4, ac, O, aM int32
	var P, ad, b5, b6, b7, b8, b9, ca, cb, ae, cc, aN, cd, af, n, ce int32
	var aO, cf, cg, f, ch, ag, aP, ci, aQ, cj, aR, ah, ai, aS, ck, cl int32
	var aj, cm, aT, cn, aU, aV, aW, aX, co, cp, cq, cr, cs, ct, B, cu int32
	var cv, cw, cx, cy, aY, Q, R, cz, ak, cA, cB, cC, cD, cE, p, cF int32
	var cG, cH, cI, cJ, cK, al, am, an, S, aZ, a0, cL, cM, cN, cO, cP int32
	var cQ, cR, a1, cS, cT, ao, a2, ap, aq, cU, a3, cV, cW, a4, cX, cY int32
	var cZ, c0, c1, c2, c3, q, c4, c5, c6, a5, c7, a6, c8, a7, ar, as int32
	var c9, da, at, db, dc, dd, de, r, s, t, u, v, w, x, df, dg int32
	var dh, di, dj, dk, j, dl, dm, dn int32
	g = 0
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	c = l0
	k = l1
	T = l2
	au = g
	av = g
	aw = g
	U = g
	C = g
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	l = g
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	F = au
	d = av
	e = aw
	G = U
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	H = F
n:
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(l == aA) != 0 {
		goto o
	}
	Y = H
p:
	bB = m.G1
	if bB == 0 {
		i = Y
		aI = G
		y = C
		goto q
	}
	aB = Y
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	Z = aB
	I = G
	J = C
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	K = Z
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	aa = K
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
z:
	aF = aa
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	aH = I
C:
	i = aF
	aI = aH
	y = J
q:
	bL = m.G1
	if bL == 0 {
		goto D
	}
	z = d
	o = aI
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
G:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
b:
	bP = m.G1
	if bP == 0 {
		goto I
	}
	L = k
	N = z
J:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	cy = m.G1
	if cy == 0 {
		goto M
	}
	Q = c
	R = L
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
	a6 = Q
P:
	c8 = m.G1
	if c8 == 0 {
		goto Q
	}
	ar = a6
	as = N
R:
	c9 = m.G1
	if c9 == 0 {
		goto S
	}
	at = ar
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	dd = m.G1
	if dd == 0 {
		goto W
	}
X:
	de = m.G1
	if de == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bd
	k = bk
	T = be
	au = bg
	av = bf
	aw = bh
	U = bi
	C = bj
	goto h
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = x
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = w
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 32
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	l = br
	goto j
k:
	bt = m.G0
	D = bt - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	ax = *(*int32)(unsafe.Add(a, _consts[53]))
	if ax != 0 {
		E = ax
		X = U
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ay
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	az = base.B2i32(W == V)
	if W == V {
		E = V
		X = az
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W+12)))
	E = bu
	X = az
d:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(E+96))))
	F = base.B2i32(bv != 1)
	d = E
	e = D
	G = X
	goto l
m:
	if F != 0 {
		aB = F
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, _consts[80]))
	H = bx
	goto n
o:
	m.StepsLeft = b - 1
	bz = Fn6623(m, H, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		r = c
		s = k
		t = H
		u = d
		v = G
		w = C
		x = 0
		goto a
	}
	Y = bz
	goto p
s:
	aC = d + 92
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Z = aD
	I = aC
	J = aD & -3
	goto t
u:
	if J != 0 {
		aF = Z
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, _consts[80]))
	K = bE
	goto v
w:
	m.StepsLeft = b - 1
	bG = Fn6623(m, K, d)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bH = m.G1
	if bH == aE {
		r = c
		s = k
		t = K
		u = d
		v = I
		w = J
		x = aE
		goto a
	}
	aa = bG
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	goto z
B:
	aG = d + 96
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bK)
	aH = aG
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	z = ab
	o = base.B2i32(ab == 0)
	goto E
F:
	if o != 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4461(m, c, z)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		r = c
		s = k
		t = i
		u = z
		v = o
		w = y
		x = 2
		goto a
	}
	goto b
I:
	aJ = i + 20
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if bQ&1 != 0 {
		goto Z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bR
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aL
	bS = *(*int32)(unsafe.Add(a, _consts[73]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+32)))
	L = bT
	N = aL
	goto J
Z:
	aK = aJ
	goto aa
K:
	bV = m.G1
	if bV == 2 {
		goto ab
	}
	ac = L
	O = T
	aM = g
	P = c
	ad = 1
ac:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	ae = g
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	af = ac
	n = aM
ag:
	ce = m.G1
	aO = 0
	if base.B2i32(ce == aO)|base.B2i32(ae == aO) != 0 {
		goto ah
	}
	f = af
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	ah = f
	ai = O
	aS = P
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	aj = ai
am:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ae == 1) != 0 {
		goto an
	}
c:
	cx = m.G1
	if cx == 1 {
		r = c
		s = L
		t = i
		u = N
		v = o
		w = y
		x = 3
		goto a
	}
	goto L
ab:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ac = b0
	O = b4
	aM = b3
	P = b1
	ad = b2
	goto ac
e:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aX
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	goto c
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ae = cb
	goto ae
af:
	aN = ac + 232
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	af = aN
	n = cd
	goto ag
ah:
	m.StepsLeft = b - 1
	cf = Fn4586(m, 20)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aU = af
		aV = O
		aW = P
		aX = 0
		goto e
	}
	f = cf
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 212
	ag = n + 216
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad | 2
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	*(*int32)(unsafe.Add(a, uint32(ag))) = f
	ci = *(*int32)(unsafe.Add(a, uint32(n+24)))
	aQ = ci + 16
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj | 8
	aR = *(*int32)(unsafe.Add(a, uint32(n+192)))
	ah = aR
	ai = base.B2i32(aR == 0)
	aS = ag
	goto ak
al:
	if ai != 0 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n+196)))
	aj = cl
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cn = m.G1
	if cn == aT {
		aU = ah
		aV = aj
		aW = aS
		aX = aT
		goto e
	}
	goto c
M:
	aY = e + 4
	Q = aY
	R = aY
	goto N
O:
	ak = 0
	cA = m.G1
	if cA == 2 {
		goto ao
	}
	al = 3726
	am = Q
	an = 3727
	S = R
	aZ = ak
	a0 = ak
ap:
	cL = m.G1
	if cL == 2 {
		goto aq
	}
	a1 = ak
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	ap = aZ
	aq = a0
at:
	cU = m.G1
	a3 = 0
	if base.B2i32(cU == a3)|base.B2i32(a1 == a3) != 0 {
		goto au
	}
	a4 = S
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c7 = m.G1
	if c7 == 1 {
		r = Q
		s = R
		t = i
		u = N
		v = o
		w = y
		x = 4
		goto a
	}
	a6 = a5
	goto P
ao:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	al = cF
	am = cG
	an = cH
	S = cI
	aZ = cK
	a0 = cJ
	goto ap
ax:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ap
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 24
	a5 = 0
	goto f
aq:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a1 = cR
	goto ar
as:
	cT = m.G0
	ao = cT - 16
	m.G0 = ao
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a2
	ap = a2
	aq = ao
	goto at
au:
	m.StepsLeft = b - 1
	cV = Fn4143(m, ap, al, am, an, S)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto ax
	}
	a4 = cV
	goto av
aw:
	m.G0 = aq + 16
	a5 = a4
	goto f
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = base.B2i32(a7 != 10)
	as = a7
	goto R
S:
	if ar != 0 {
		goto X
	}
	da = *(*int32)(unsafe.Add(a, _consts[79]))
	at = da
	goto T
U:
	m.StepsLeft = b - 1
	Fn3987(m, at, 16897848, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		r = at
		s = R
		t = i
		u = as
		v = o
		w = y
		x = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return as
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dp = *(*int32)(unsafe.Add(a, _consts[45]))
	aP = dp
	goto aC
aD:
	m.StepsLeft = b - 1
	dr = Fn3057(m, aP, an)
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
	d9 = Fn7616(m, av, aW, aw)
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
	Fn7602(m, ax, av)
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
	ep = Fn3071(m, e, G)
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
	et = Fn7043(m, c, ay)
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
	eX = Fn7616(m, aF, a6, aG)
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
	Fn7602(m, aH, aF)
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
	fd = Fn3071(m, e, J)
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
	fj = Fn7044(m, c, aI, e)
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
	fo = *(*int32)(unsafe.Add(a, _consts[65]))
	aN = fo
	goto u
v:
	m.StepsLeft = b - 1
	Fn3987(m, aN, 16909798, 0)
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
	ft = *(*int32)(unsafe.Add(a, _consts[65]))
	aO = ft
	goto A
B:
	m.StepsLeft = b - 1
	Fn3987(m, aO, 16909798, 0)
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
	fy = *(*int32)(unsafe.Add(a, _consts[65]))
	bC = fy
	goto G
H:
	m.StepsLeft = b - 1
	Fn3987(m, bC, 16909798, 0)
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
func Fn7055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bh, bi, bj, bk, bl, l, bm, bn, bo, bp, bq, c, d, aq, ar int32
	var as, br, bs, bt, bu, bv, bw, bx, t, by, at, H, k, bz, au, u int32
	var v, bA, bB, w, x, av, aw, ax, I, J, K, bC, L, y, ay, az int32
	var N, O, aA, bD, bE, P, z, aB, bF, n, Q, bG, aC, bH, aD, bI int32
	var bJ, bK, bL, bM, h, bN, bO, bP, bQ, bR, bS, bT, R, i, aE, aF int32
	var aG, S, T, bU, bV, bW, bX, bY, bZ, b0, U, b1, b2, aH, aI, V int32
	var f, A, b3, b4, B, o, b5, aJ, b6, b7, g, b8, aK, aL, W, X int32
	var b9, ca, Y, cb, aM, cc, cd, ce, cf, cg, C, ch, ci, cj, ck, Z int32
	var aa, ab, aN, cl, cm, cn, co, cp, cq, cr, aO, cs, ct, p, ac, ad int32
	var cu, aP, ae, cv, cw, cx, cy, cz, cA, cB, cC, cD, D, cE, cF, cG int32
	var aQ, cH, cI, cJ, cK, cL, cM, aR, cN, aS, af, cO, aT, aU, aV, aW int32
	var aX, cP, cQ, cR, cS, cT, cU, j, cV, cW, cX, aY, cY, ag, cZ, aZ int32
	var a0, c0, a1, ah, q, r, E, c1, a2, c2, c3, a3, c4, ai, c5, a4 int32
	var c6, a5, c7, c8, c9, da, db, a6, dc, dd, aj, ak, de, df, dg, dh int32
	var di, dj, dk, a7, dl, dm, a8, a9, F, al, ba, bb, dn, bc, bd, do int32
	var dp, dq, be, dr, ds, dt, du, dv, dw, dx, bf, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, bg, G, dK, am, an, ao, ap, dL, dM int32
	var dN, dO, dP, dQ, s, dR, dS, dT int32
	_, _ = cv, do
	e = 0
	bh = m.G1
	if bh == 2 {
		goto n
	}
	c = l0
	d = l1
	aq = e
	ar = e
	as = e
o:
	br = m.G1
	if br == 2 {
		goto p
	}
	t = e
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	H = aq
	k = as
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	u = H
	v = ar
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	I = u
	J = v
	K = e
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	N = I
	O = J
	aA = K
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	n = N
	Q = O
A:
	bG = m.G1
	if n != 0 {
		goto B
	}
	aC = 1
C:
	if aC != 0 {
		goto D
	}
	a0 = n
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	q = d
	r = a0
	E = Q
G:
	c1 = m.G1
	if E != 0 {
		goto H
	}
	a2 = 1
I:
	if a2 != 0 {
		goto J
	}
	a4 = r
K:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(t == 2) != 0 {
		goto L
	}
d:
	dC = m.G1
	if dC == 0 {
		goto M
	}
e:
	dE = m.G1
	if dE == 0 {
		goto N
	}
f:
	dG = m.G1
	if dG == 0 {
		goto O
	}
P:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
g:
	dJ = m.G1
	if dJ != 0 {
		goto R
	}
	bg = -5
S:
	G = bg
a:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = bm
	d = bq
	aq = bn
	ar = bo
	as = bp
	goto o
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ap
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return 0
p:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	t = bx
	goto q
r:
	at = 0
	H = base.B2i32(d == at)
	k = at
	goto s
t:
	if H != 0 {
		G = k
		goto a
	}
	base.MemoryCopy(m, c, d, int32(400))
	au = *(*int32)(unsafe.Add(a, uint32(d+100)))
	u = au
	v = base.B2i32(au == 0)
	goto u
v:
	if v == 0 {
		goto U
	}
	aw = v
V:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	I = base.B2i32(ax == 0)
	J = aw
	K = ax
	goto w
U:
	bB = *(*int32)(unsafe.Add(a, uint32(d+104)))
	w = bB - u
	m.StepsLeft = b - 1
	x = Fn9842(m, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto P
	}
	if w != 0 {
		goto W
	}
X:
	av = w + x
	*(*int32)(unsafe.Add(a, uint32(c+104))) = av
	*(*int32)(unsafe.Add(a, uint32(c+100))) = x
	aw = av
	goto V
W:
	base.MemoryCopy(m, x, u, w)
	goto X
x:
	if I == 0 {
		goto Y
	}
	ay = J
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d+56)))
	N = base.B2i32(az == 0)
	O = ay
	aA = az
	goto y
Y:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	y = Fn9842(m, L)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto aa
	}
	if L != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	ay = y
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto f
ab:
	base.MemoryCopy(m, y, K, L)
	goto ac
z:
	if N == 0 {
		goto ad
	}
	aB = O
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(d+68)))
	n = base.B2i32(bF == 0)
	Q = aB
	goto A
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	P = bE << 3
	m.StepsLeft = b - 1
	z = Fn9842(m, P)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto af
	}
	if P != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = z
	aB = z
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	goto e
ag:
	base.MemoryCopy(m, z, aA, P)
	goto ah
B:
	aC = bG
	goto C
D:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(t == aD) != 0 {
		goto ai
	}
	ag = n
aj:
	cZ = m.G1
	if ag != 0 {
		goto ak
	}
	aZ = 1
al:
	if aZ == 0 {
		goto d
	}
	a0 = ag
	goto E
ai:
	bI = m.G1
	if bI == 2 {
		goto am
	}
	R = c
	i = d
	aE = e
	aF = e
	aG = e
	S = e
	T = e
an:
	bU = m.G1
	if bU == 2 {
		goto ao
	}
	U = e
ap:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
	V = aE
	f = aF
	A = aG
ar:
	b3 = m.G1
	if b3 == 0 {
		goto as
	}
	B = V
	o = A
at:
	b5 = m.G1
	aJ = 0
	if base.B2i32(b5 == aJ)|base.B2i32(U == aJ) != 0 {
		goto au
	}
	g = B
av:
	b8 = m.G1
	if b8 == 0 {
		goto aw
	}
	W = S
	X = T
ax:
	b9 = m.G1
	if b9 == 0 {
		goto ay
	}
	Y = i
az:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(U == 1) != 0 {
		goto aA
	}
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
h:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
aE:
	aR = o
aF:
	cN = m.G1
	if cN != 0 {
		goto aG
	}
	aS = 0
aH:
	af = aS
i:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cY = m.G1
	if cY == 1 {
		am = d
		an = n
		ao = Q
		ap = 0
		goto b
	}
	ag = aY
	goto aj
am:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 28
	bM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = bN
	i = bT
	aE = bO
	aF = bP
	aG = bQ
	S = bR
	T = bS
	goto an
k:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aX
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aW
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 28
	aY = 0
	goto j
ao:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	U = b0
	goto ap
aq:
	b2 = m.G0
	aH = b2 - 32
	m.G0 = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i+68)))
	V = aI
	f = aH
	A = base.B2i32(aI == 0)
	goto ar
as:
	if A != 0 {
		aR = A
		goto aF
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	B = b4
	o = -5
	goto at
au:
	m.StepsLeft = b - 1
	b6 = Fn7446(m, 18078456, B)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aT = i
		aU = B
		aV = S
		aW = T
		aX = 0
		goto k
	}
	g = b6
	goto av
aw:
	if g == 0 {
		af = o
		goto i
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i+68)))
	W = base.B2i32(aL == aK)
	X = aL
	goto ax
ay:
	if W != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3990
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	ca = *(*int32)(unsafe.Add(a, uint32(i+60)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ca
	Y = f + 12
	goto az
aA:
	aM = 0
	cc = m.G1
	if cc == 2 {
		goto aJ
	}
	Z = X
	aa = 3991
	ab = Y
	aN = aM
aK:
	cl = m.G1
	if cl == 2 {
		goto aL
	}
	aO = aM
aM:
	cs = m.G1
	if cs == 0 {
		goto aN
	}
	ac = aa
	ad = aN
aO:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(aO == aP) != 0 {
		goto aP
	}
aQ:
	cx = m.G1
	if cx == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = 1
	cH = m.G1
	if cH == aQ {
		aT = Y
		aU = g
		aV = W
		aW = X
		aX = aQ
		goto k
	}
	goto aB
aJ:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Z = ch
	aa = ci
	ab = cj
	aN = ck
	goto aK
aS:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ae
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ad
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	goto l
aL:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aO = cr
	goto aM
aN:
	ct = m.G0
	p = ct - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	ac = p + 8
	ad = p
	goto aO
aP:
	ae = 0
	m.StepsLeft = b - 1
	cv = Fn7473(m, Z, 4152, ae, ac, ae)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = ad + 16
	goto l
aC:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cJ == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if !(5 <= uint32(cL)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, g)
	a = m.M
	b = m.StepsLeft
	af = o
	goto i
aD:
	*(*int32)(unsafe.Add(a, uint32(R+68))) = g
	goto aE
aG:
	aS = aR
	goto aH
aI:
	m.G0 = f + 32
	aY = af
	goto j
ak:
	aZ = cZ
	goto al
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+392)))
	if a1 == 0 {
		G = k
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn9842(m, 400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+392))) = ah
	q = ah
	r = a1
	E = base.B2i32(ah == 0)
	goto G
H:
	a2 = c1
	goto I
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(t == 1) != 0 {
		goto aT
	}
	ai = r
aU:
	c5 = m.G1
	if c5 == 0 {
		goto aV
	}
aW:
	a4 = ai
	goto K
aT:
	m.StepsLeft = b - 1
	c3 = Fn7055(m, q, r)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	c4 = m.G1
	if c4 == a3 {
		am = q
		an = r
		ao = E
		ap = a3
		goto b
	}
	ai = c3
	goto aU
aV:
	if ai == 0 {
		G = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn9843(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+392))) = 0
	goto aW
L:
	a5 = 0
	c7 = m.G1
	if c7 == 2 {
		goto aX
	}
	aj = c
	ak = a5
aY:
	de = m.G1
	if de == 2 {
		goto aZ
	}
	a7 = a5
a0:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto a1
	}
	a8 = aj + 68
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	F = a8
	al = a9
	ba = base.B2i32(a9 == 0)
a2:
	if ba != 0 {
		goto a3
	}
	bb = 1
a4:
	if bb == 0 {
		goto c
	}
	dn = m.G1
	bc = 0
	if base.B2i32(dn == bc)|base.B2i32(a7 == bc) != 0 {
		goto a5
	}
a6:
	dq = m.G1
	if dq == 0 {
		goto a7
	}
c:
	dr = m.G1
	if dr == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dB = m.G1
	if dB == 1 {
		am = q
		an = a4
		ao = E
		ap = 2
		goto b
	}
	goto d
aX:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	dd = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aj = dc
	ak = dd
	goto aY
a9:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bd
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = F
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = al
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto m
aZ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a7 = dk
	goto a0
a1:
	F = aj
	al = ak
	ba = ak
	goto a2
a3:
	bb = dl
	goto a4
a5:
	bd = 0
	m.StepsLeft = b - 1
	do = Fn7474(m, al, 3989, bd)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto a9
	}
	goto a6
a7:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if be == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7455(m, be)
	a = m.M
	b = m.StepsLeft
	goto c
a8:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto m
M:
	dD = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn9843(m, dD)
	a = m.M
	b = m.StepsLeft
	goto e
N:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn9843(m, dF)
	a = m.M
	b = m.StepsLeft
	goto f
O:
	dH = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn9843(m, dH)
	a = m.M
	b = m.StepsLeft
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	goto g
R:
	bg = k
	goto S
T:
	m.StepsLeft = b
	return G
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bH, bI, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, e, x, O, a3, as, at int32
	var au, av, a4, aw, ax, ay, az, aA, aB, aC, aD, a5, aE, b5, b6, b7 int32
	var b8, b9, ca, cb, H, cc, cd, a6, a7, ce, cf, P, y, aF, cg, a8 int32
	var ch, ci, I, cj, ck, aG, a9, z, A, B, C, D, v, n, o, s int32
	var t, p, u, q, r, cl, ba, cm, cn, co, Q, cp, bb, bc, cq, aH int32
	var R, h, i, cr, cs, bd, be, bf, g, j, aI, k, bg, l, bh, ct int32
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
	a4 = f
	aw = f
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
	z = aw
	A = ay
	B = az
	C = aA
	D = aB
o:
	v = a9
	n = I
	o = at
	s = au
	t = av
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
	av = bS
	a4 = bT
	aw = bU
	ax = bV
	ay = bZ
	az = bW
	aA = bX
	aB = bY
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
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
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
	A = e + 12
	B = e + 3
	C = aG
	D = e + 16
	goto o
af:
	aG = 0
	goto ag
p:
	m.StepsLeft = b - 1
	Fn7462(m, e)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cm = m.G1
	if cm == ba {
		ad = v
		ae = n
		af = o
		ag = s
		ah = t
		ai = z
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
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	aH = base.B2i32(uint32(bb) < uint32(bc))
	R = bb
	h = cq
	i = bc
	goto u
v:
	if aH != 0 {
		cs = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		bd = *(*int32)(unsafe.Add(a, uint32(z)))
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
	w = base.B2i32(C != cu)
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
		ah = h
		ai = z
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
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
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
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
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
	V = *(*int32)(unsafe.Add(a, uint32(A)))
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
	cL = Fn7463(m, e, aZ, x, aa)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ad = aZ
		ae = aT
		af = aU
		ag = L
		ah = aa
		ai = z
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
	*(*int32)(unsafe.Add(a, uint32(a2))) = C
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
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cV, cW, cX, cY, cZ, E, c0, c1, c2, c3, c4, c5, c6, z, F int32
	var A, bs, aP, bt, e, c7, c8, c9, da, db, dc, dd, f, de, df, bu int32
	var ah, B, dg, bv, d, ai, dh, bw, bx, X, aj, aQ, di, dj, by, dk int32
	var dl, bz, Y, dm, dn, g, ak, do, aR, Z, al, dp, bA, bB, bC, am int32
	var an, ao, dq, bD, ap, dr, ds, dt, du, dv, aq, dw, dx, dy, dz, aS int32
	var bE, bF, bG, dA, dB, dC, dD, dE, dF, dG, bH, dH, dI, aT, aa, dJ int32
	var G, dK, dL, dM, dN, dO, dP, bI, dQ, dR, aU, dS, bJ, dT, aV, dU int32
	var ar, aW, aX, aY, dV, bK, bL, dW, dX, dY, dZ, d0, d1, d2, d3, as int32
	var d4, d5, d6, bM, d7, d8, T, at, aZ, d9, ea, bN, bO, bP, a0, bQ int32
	var eb, ec, bR, a1, c, ab, h, ed, ee, ef, au, eg, bS, eh, ei, bT int32
	var ej, av, C, ek, bU, el, em, en, eo, ep, bV, eq, er, aw, bW, es int32
	var a2, et, eu, ev, ew, ex, ey, ez, eA, bX, eB, eC, a3, eD, bY, eE int32
	var eF, a4, eG, eH, eI, eJ, eK, eL, bZ, eM, eN, eO, b0, eP, ac, eQ int32
	var ax, H, eR, eS, eT, ay, eU, b1, eV, b2, b3, b4, s, i, j, eW int32
	var az, eX, b5, b6, b7, I, eY, eZ, e0, e1, e2, e3, aA, e4, e5, e6 int32
	var e7, aB, a5, a6, a7, e8, e9, fa, fb, fc, fd, fe, ff, b8, b9, ca int32
	var fg, fh, cb, fi, fj, fk, fl, fm, fn, fo, aC, fp, fq, fr, cc, fs int32
	var a8, ft, cd, ce, fu, U, fv, J, fw, fx, fy, fz, cf, fA, fB, a9 int32
	var fC, cg, fD, ba, fE, fF, ch, V, fG, fH, ci, fI, fJ, cj, ck, bb int32
	var fK, fL, ad, fM, fN, cl, bc, cm, cn, co, cp, aD, aE, fO, bd, fP int32
	var fQ, fR, fS, fT, be, fU, fV, fW, ae, cq, cr, fX, fY, fZ, f0, f1 int32
	var f2, f3, cs, f4, ct, f5, aF, aG, f6, cu, bf, f7, f8, K, f9, bg int32
	var cv, ga, cw, cx, gb, gc, gd, ge, gf, gg, bh, gh, gi, gj, cy, gk int32
	var bi, gl, L, aH, N, gm, cz, D, O, gn, gp, gq, gr, gs, bj, gt int32
	var P, gu, gv, gw, Q, gx, cA, cB, cC, cD, cE, bk, gy, bl, gz, gA int32
	var gB, gC, gD, bm, gE, gF, gG, af, cF, cG, gH, gI, gJ, gK, gL, gM int32
	var gN, cH, gO, cI, gP, aI, aJ, gQ, cJ, bn, gR, gS, R, gT, bo, cK int32
	var gU, cL, cM, gV, gW, gX, gY, gZ, g0, bp, g1, g2, g3, cN, g4, cO int32
	var u, v, t, w, x, y, g5, ag, aK, aL, aM, aN, aO, g6, cP, g7 int32
	var g8, bq, cQ, cR, cS, cT, cU, g9, ha, br, hb, hc, hd, k, l, n int32
	var o, p, q, r, he, hf, hg, hh, hi, hj, S, hk, hl, hm int32
	W = 0
	cV = m.G1
	if cV == 2 {
		goto r
	}
	z = l0
	F = l1
	A = l2
	bs = W
	aP = W
	bt = W
	e = W
s:
	c7 = m.G1
	if c7 == 2 {
		goto t
	}
	f = W
u:
	de = m.G1
	if de == 0 {
		goto v
	}
	ah = bs
	B = bt
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	d = ah
	ai = aP
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	X = z
	aj = F
	aQ = ai
A:
	di = m.G1
	if di|aj == 0 {
		Y = X >> 1
		goto B
	}
	dj = m.G1
	by = 0
	if base.B2i32(dj == by)|base.B2i32(f == by) != 0 {
		goto C
	}
	bz = X
D:
	Y = bz
B:
	dm = m.G1
	if dm == 0 {
		goto E
	}
	g = aj
	ak = aQ
F:
	do = m.G1
	if do == 0 {
		goto G
	}
	am = Y
	an = A
	ao = ak
H:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
J:
	d8 = m.G1
	if d8 == 0 {
		u = am
		v = g
		t = an
		w = d
		x = ao
		y = e
		goto b
	}
	T = am
	at = an
	aZ = ao
g:
	d9 = m.G1
	if d9 == 0 {
		goto K
	}
	bO = T
	bP = g
	a0 = at
	bQ = aZ
L:
	eb = m.G1
	if eb != 0 {
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	bR = ec
N:
	a1 = bP
	c = a0
	ab = bQ
	h = bR
O:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	au = a1
Q:
	eg = m.G1
	if eg == 0 {
		goto R
	}
	av = au
	C = d
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	ac = e
U:
	eQ = m.G1
	if eQ == 0 {
		goto V
	}
	ax = av
	H = ab
W:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	ay = ax
Y:
	eU = m.G1
	if eU == 0 {
		goto Z
	}
	b2 = ay
	b3 = C
aa:
	b4 = b2
	s = b3
	i = H
	j = ac
ab:
	eW = m.G1
	if eW != 0 {
		goto ac
	}
	az = base.B2i32(s == 0)
ad:
	eX = m.G1
	if eX == 0 {
		goto ae
	}
	I = az
af:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
	a8 = h
ah:
	ft = m.G1
	if ft == 0 {
		goto ai
	}
	aD = a8
	aE = c
aj:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 6) != 0 {
		goto ak
	}
	bi = aE
al:
	gl = m.G1
	if gl == 0 {
		u = aD
		v = I
		t = bi
		w = s
		x = i
		y = j
		goto b
	}
	L = aD
	aH = I
	N = bi
c:
	gm = m.G1
	if gm == 0 {
		goto am
	}
	D = aH
	O = s
an:
	gn = m.G1
	if gn == 0 {
		goto ao
	}
ap:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 7) != 0 {
		goto aq
	}
	bj = O
ar:
	gt = m.G1
	if gt == 0 {
		goto as
	}
at:
	P = bj
au:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
	Q = N
aw:
	gx = m.G1
	if gx == 0 {
		goto ax
	}
	bk = L
ay:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
	cO = Q
aA:
	u = bk
	v = D
	t = cO
	w = P
	x = i
	y = j
b:
	g5 = m.G1
	if g5 == 0 {
		goto aB
	}
	ag = u
	aK = v
	aL = t
	aM = w
	aN = x
	aO = y
h:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
aD:
	g8 = m.G1
	if g8 == 0 {
		goto aE
	}
	bq = ag
	cQ = aK
	cR = aL
	cS = aM
	cT = aN
	cU = aO
aF:
	g9 = m.G1
	if g9 == 0 {
		goto aG
	}
	br = bq
aH:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(f == 11) != 0 {
		goto aI
	}
aJ:
	hd = m.G1
	if hd == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	z = c0
	F = c6
	A = c1
	bs = c2
	aP = c3
	bt = c4
	e = c5
	goto s
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = r
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = q
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 28
	m.StepsLeft = b
	return 0
t:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	f = dd
	goto u
v:
	df = m.G0
	bu = df - 16
	m.G0 = bu
	ah = base.B2i32(z <= 0)
	B = bu
	goto w
x:
	if ah != 0 {
		ag = z
		aK = F
		aL = A
		aM = ah
		aN = aP
		aO = e
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bv
	d = bv
	ai = base.B2i32(z == 1)
	goto y
z:
	if ai != 0 {
		bO = z
		bP = F
		a0 = A
		bQ = ai
		goto L
	}
	bw = base.B2i32(z != 2)
	if z != 2 {
		ag = z
		aK = F
		aL = A
		aM = d
		aN = bw
		aO = e
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F+4)))
	X = bx
	aj = base.B2i32(bx&1 == 0)
	aQ = bw
	goto A
C:
	m.StepsLeft = b - 1
	dk = Fn5895(m, X)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		k = X
		l = aj
		n = A
		o = d
		p = aQ
		q = e
		r = 0
		goto a
	}
	bz = dk
	goto D
E:
	dn = *(*int32)(unsafe.Add(a, uint32(A+12)))
	g = dn
	ak = base.B2i32(0 <= Y)
	goto F
G:
	if ak != 0 {
		T = Y
		at = A
		aZ = ak
		goto g
	}
	aR = Y + g
	Z = base.B2i32(0 <= aR)
	if 0 <= aR {
		T = aR
		at = A
		aZ = Z
		goto g
	}
	al = 2
	dp = base.B2i32(d == 0)
	if d == 0 {
		u = dp
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	bA = d & 3
	if bA != 0 {
		u = bA
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = base.B2i32(bB&31 != 6)
	if bB&31 != 6 {
		u = bC
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	am = bC
	an = al
	ao = Z
	goto H
I:
	bD = 2
	ap = 0
	dr = m.G1
	if dr == bD {
		goto aL
	}
	aS = bD
	bE = ap
	bF = ap
	bG = ap
aM:
	dA = m.G1
	if dA == 2 {
		goto aN
	}
	bH = ap
aO:
	dH = m.G1
	if dH == 0 {
		goto aP
	}
	aW = bE
	aX = bF
	aY = bG
aQ:
	dV = m.G1
	bK = 0
	if base.B2i32(dV == bK)|base.B2i32(bH == bK) != 0 {
		goto aR
	}
aS:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
i:
	bM = 1
	d7 = m.G1
	if d7 == bM {
		k = am
		l = g
		n = an
		o = d
		p = ao
		q = e
		r = bM
		goto a
	}
	goto J
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	dx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aS = dw
	bE = dx
	bF = dz
	bG = dy
	goto aM
aU:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aS
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aX
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	goto i
aN:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bH = dG
	goto aO
aP:
	dI = m.G0
	aT = dI - 16
	m.G0 = aT
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aa
	dJ = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	G = dJ
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if dK != 0 {
		goto aW
	}
aX:
	dM = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if dN&2147418113 == 1717960705 {
		goto aY
	}
	bI = G + 28
	dQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	dR = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if uint32(bI) < uint32(dQ+dR<<2) {
		G = bI
		goto aV
	}
	ar = 0
d:
	aW = ar
	aX = aa
	aY = aT
	goto aQ
aZ:
	aU = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dS&2 != 0 {
		ar = aU
		goto d
	}
	bJ = aU
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bJ-4)))
	aV = dT & -4
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dU&2 == 0 {
		bJ = aV
		goto a0
	}
	ar = aV
	goto d
aW:
	dL = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dL != 0 {
		goto aZ
	}
	goto aX
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(G+8)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	ar = dP
	goto d
aR:
	bL = 1
	m.StepsLeft = b - 1
	Fn8647(m, aX, aW, bL, aS)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bL {
		goto aU
	}
	goto aS
aT:
	m.G0 = aY + 16
	goto i
K:
	ea = base.B2i32(T < g)
	if T < g {
		goto a1
	}
	bN = g
a2:
	a1 = g
	c = at
	ab = ea
	h = bN
	goto O
a1:
	bN = T
	goto a2
M:
	bR = bO
	goto N
P:
	m.StepsLeft = b - 1
	ee = Fn7596(m, c)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		k = h
		l = a1
		n = c
		o = d
		p = ab
		q = e
		r = 2
		goto a
	}
	au = ee
	goto Q
R:
	if au != 0 {
		b4 = au
		s = d
		i = ab
		j = e
		goto ab
	}
	bS = c + 16
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eh&32 != 0 {
		goto a3
	}
	bT = bS
a4:
	ej = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = ej
	C = bT
	goto S
a3:
	ei = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = ei
	goto a4
T:
	bU = 0
	el = m.G1
	if el == 2 {
		goto a5
	}
	aw = c
	bW = bU
a6:
	es = m.G1
	if es != 0 {
		goto a7
	}
	a2 = 0
a8:
	et = m.G1
	eu = m.G1
	if eu == 2 {
		goto a9
	}
	bX = bU
ba:
	if base.B2i32(et == 0)|base.B2i32(bX == 0) != 0 {
		goto bb
	}
	a3 = aw
bc:
	eD = m.G1
	if eD == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		k = h
		l = av
		n = c
		o = C
		p = ab
		q = e
		r = 3
		goto a
	}
	ac = b0
	goto U
be:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = a2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	b0 = 0
	goto j
a5:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bV)))
	er = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aw = eq
	bW = er
	goto a6
a7:
	a2 = bW
	goto a8
a9:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bX = eA
	goto ba
bb:
	m.StepsLeft = b - 1
	eB = Fn3562(m, aw)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto be
	}
	a3 = eB
	goto bc
bd:
	if a3 < 0 {
		a4 = a2
		goto k
	}
	bY = a3 & 16777215
	eE = *(*int32)(unsafe.Add(a, _consts[81]))
	if eE <= bY {
		a4 = 0
		goto k
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bY<<4)+uint32(_consts[82])))
	a4 = eF
k:
	b0 = a4
	goto j
V:
	ax = av + C
	H = h + C
	goto W
X:
	m.StepsLeft = b - 1
	eS = Fn7103(m, ac, C, H, ax)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		k = h
		l = ax
		n = c
		o = C
		p = H
		q = ac
		r = 4
		goto a
	}
	ay = eS
	goto Y
Z:
	b1 = base.B2i32(ay != H)
	if ay != H {
		bq = h
		cQ = b1
		cR = c
		cS = C
		cT = H
		cU = ac
		goto aF
	}
	eV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b2 = b1
	b3 = eV
	goto aa
ac:
	az = b4
	goto ad
ae:
	if az != 0 {
		L = h
		aH = az
		N = c
		goto c
	}
	b5 = s & 3
	if b5 != 0 {
		L = h
		aH = b5
		N = c
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	b7 = base.B2i32(b6&31 != 6)
	if b6&31 != 6 {
		L = h
		aH = b7
		N = c
		goto c
	}
	I = b7
	goto af
ag:
	eZ = m.G1
	if eZ == 2 {
		goto bf
	}
	aB = s
	a5 = c
	a6 = h
	a7 = 1
bg:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bh
	}
	b8 = 0
bi:
	if base.B2i32(e8 == 0)|base.B2i32(b8 == 0) != 0 {
		goto bj
	}
	cb = aB
bk:
	fi = m.G1
	if fi == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fs = m.G1
	if fs == 1 {
		k = h
		l = I
		n = c
		o = s
		p = i
		q = j
		r = 5
		goto a
	}
	a8 = cc
	goto ah
bf:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = e4
	a5 = e5
	a6 = e6
	a7 = e7
	goto bg
bm:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = ca
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a7
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	cc = 0
	goto l
bh:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	b8 = ff
	goto bi
bj:
	b9 = 1
	ca = 0
	m.StepsLeft = b - 1
	fg = Fn6950(m, aB, a5, a6, a7, b9, ca)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b9 {
		goto bm
	}
	cb = fg
	goto bk
bl:
	cc = cb
	goto l
ai:
	cd = 0
	ce = base.B2i32(cd <= a8)
	if ce == cd {
		goto bn
	}
	fu = m.G0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(fu-16)+12)) = U
	fv = *(*int32)(unsafe.Add(a, uint32(U+8)))
	J = fv
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(J)))
	if fw != 0 {
		goto bp
	}
bq:
	fy = *(*int32)(unsafe.Add(a, uint32(J+16)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if fz&2147418113 == 1717960705 {
		goto br
	}
	cf = J + 28
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	fB = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(cf) < uint32(fA+fB<<2) {
		J = cf
		goto bo
	}
e:
	cj = U + 68
bs:
	ck = 2
	bb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if bb == 0 {
		ad = ck
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fK&126976 != 8192 {
		ad = ck
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ad = fL
m:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if fM&32 != 0 {
		goto bt
	}
	cl = ad + 36
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 0
	cn = base.B2i32(bc+1073741824 < cm)
	if cn == cm {
		goto bv
	}
	aD = cn
	aE = bc
	goto aj
bn:
	u = ce
	v = I
	t = 2
	w = s
	x = i
	y = j
	goto b
n:
	cj = V - 8
	goto bs
f:
	fG = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	if fG == V {
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(V)))
	ci = 5
	if fH&ci != ci {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V+4)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+1)))
	if fJ&1 == 0 {
		goto n
	}
	goto e
br:
	fF = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(fF+4)))
	if ch == 0 {
		goto e
	}
	V = ch
	goto f
bw:
	a9 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if fC&2 != 0 {
		V = a9
		goto f
	}
	cg = a9
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cg-4)))
	ba = fD & -4
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if fE&2 == 0 {
		cg = ba
		goto bx
	}
	V = ba
	goto f
bp:
	fx = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if fx != 0 {
		goto bw
	}
	goto bq
bt:
	fN = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	cl = fN
	goto bu
bv:
	co = 1
	cp = bc << (uint(co) % 32)
	u = cp
	v = I
	t = cp | co
	w = s
	x = i
	y = j
	goto b
ak:
	bd = 0
	fP = m.G1
	if fP == 2 {
		goto by
	}
	ae = aE
	cq = bd
	cr = bd
bz:
	fX = m.G1
	if fX == 2 {
		goto bA
	}
	cs = bd
bB:
	f4 = m.G1
	if f4 == 0 {
		goto bC
	}
	aF = cq
	aG = cr
bD:
	f6 = m.G1
	cu = 0
	if base.B2i32(f6 == cu)|base.B2i32(cs == cu) != 0 {
		goto bE
	}
	K = aF
bF:
	f9 = m.G1
	if f9 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gk = m.G1
	if gk == 1 {
		k = aD
		l = I
		n = aE
		o = s
		p = i
		q = j
		r = 6
		goto a
	}
	bi = cy
	goto al
by:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(be)))
	fV = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ae = fU
	cq = fV
	cr = fW
	goto bz
bH:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = aG
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	cy = 0
	goto o
bA:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cs = f3
	goto bB
bC:
	ct = ae >> 31
	f5 = *(*int32)(unsafe.Add(a, _consts[18]))
	aF = f5
	aG = ct ^ ae - ct
	goto bD
bE:
	bf = 1
	m.StepsLeft = b - 1
	f7 = Fn3246(m, aF, bf, bf)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == bf {
		goto bH
	}
	K = f7
	goto bF
bG:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if bg&16384 != 0 {
		goto bI
	}
	ga = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aG
	cw = bg
	cx = 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = cx
	if ae < 0 {
		goto bK
	}
bL:
	cy = K
	goto o
bI:
	cv = bg&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = cv
	cw = cv
	cx = aG
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(K))) = cw & -8193
	goto bL
am:
	cz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = base.B2i32(cz == 0)
	O = cz
	goto an
ao:
	if D != 0 {
		goto p
	}
	if O&3 != 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	if gp&31 == 5 {
		P = O
		goto au
	}
p:
	goto ap
aq:
	m.StepsLeft = b - 1
	gr = Fn6088(m, O, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		k = L
		l = D
		n = N
		o = O
		p = i
		q = j
		r = 7
		goto a
	}
	bj = gr
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bj
	goto at
av:
	m.StepsLeft = b - 1
	gv = Fn7817(m, N, P, L)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		k = L
		l = D
		n = N
		o = P
		p = i
		q = j
		r = 8
		goto a
	}
	Q = gv
	goto aw
ax:
	cA = 0
	cB = base.B2i32(cA <= Q)
	if cB == cA {
		goto bM
	}
	cC = base.B2i32(1073741823 < uint32(Q))
	if cC == 0 {
		goto bN
	}
	bk = cC
	goto ay
bM:
	u = cB
	v = D
	t = 2
	w = P
	x = i
	y = j
	goto b
bN:
	cD = 1
	cE = Q << (uint(cD) % 32)
	u = cE
	v = D
	t = cE | cD
	w = P
	x = i
	y = j
	goto b
az:
	bl = 0
	gz = m.G1
	if gz == 2 {
		goto bO
	}
	af = Q
	cF = bl
	cG = bl
bP:
	gH = m.G1
	if gH == 2 {
		goto bQ
	}
	cH = bl
bR:
	gO = m.G1
	if gO == 0 {
		goto bS
	}
	aI = cF
	aJ = cG
bT:
	gQ = m.G1
	cJ = 0
	if base.B2i32(gQ == cJ)|base.B2i32(cH == cJ) != 0 {
		goto bU
	}
	R = aI
bV:
	gT = m.G1
	if gT == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g4 = m.G1
	if g4 == 1 {
		k = bk
		l = D
		n = Q
		o = P
		p = i
		q = j
		r = 9
		goto a
	}
	cO = cN
	goto aA
bO:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bm)))
	gF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	af = gE
	cF = gF
	cG = gG
	goto bP
bX:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = af
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aJ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	cN = 0
	goto q
bQ:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cH = gN
	goto bR
bS:
	cI = af >> 31
	gP = *(*int32)(unsafe.Add(a, _consts[18]))
	aI = gP
	aJ = cI ^ af - cI
	goto bT
bU:
	bn = 1
	m.StepsLeft = b - 1
	gR = Fn3246(m, aI, bn, bn)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == bn {
		goto bX
	}
	R = gR
	goto bV
bW:
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if bo&16384 != 0 {
		goto bY
	}
	gU = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = aJ
	cL = bo
	cM = 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cM
	if af < 0 {
		goto b0
	}
b1:
	cN = R
	goto q
bY:
	cK = bo&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cK
	cL = cK
	cM = aJ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(R))) = cL & -8193
	goto b1
aB:
	m.G0 = B + 16
	m.StepsLeft = b
	return t
aC:
	cP = 1
	m.StepsLeft = b - 1
	Fn8595(m, ag, cP, 2)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == cP {
		k = ag
		l = aK
		n = aL
		o = aM
		p = aN
		q = aO
		r = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	ha = *(*int32)(unsafe.Add(a, _consts[83]))
	br = ha
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3987(m, br, 16779521, B)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		k = br
		l = cQ
		n = cR
		o = cS
		p = cT
		q = cU
		r = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, av, r, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	av = L
	r = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	av = bt
	r = bs
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn7824(m, N, O, 8192)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[82])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	bV = base.B2i32(g != aH)
	if g != aH {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bZ = *(*int32)(unsafe.Add(a, _consts[26]))
	b0 = *(*int32)(unsafe.Add(a, _consts[20]))
	U = b0
	V = aJ
	W = bY
	w = bZ
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
	if g == bS {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn7521(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7558(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn3584(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3590(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4097(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-97)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-97)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-97)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-97)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-97)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 - 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 - 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba - 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc - 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd - 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = *(*int32)(unsafe.Add(a, _consts[26]))
	c5 = *(*int32)(unsafe.Add(a, _consts[20]))
	af = c5
	ag = c3
	y = c4
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn7521(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn7825(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn7826(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[84]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3987(m, at, 16816166, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, av, r, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	av = L
	r = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	av = bt
	r = bs
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn7824(m, N, O, 16384)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[82])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	bV = base.B2i32(g != aH)
	if g != aH {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bZ = *(*int32)(unsafe.Add(a, _consts[26]))
	b0 = *(*int32)(unsafe.Add(a, _consts[20]))
	U = b0
	V = aJ
	W = bY
	w = bZ
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
	if g == bS {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn7521(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7558(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn3584(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3590(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4097(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-65)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-65)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-65)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-65)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-65)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc | 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd | 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = *(*int32)(unsafe.Add(a, _consts[26]))
	c5 = *(*int32)(unsafe.Add(a, _consts[20]))
	af = c5
	ag = c3
	y = c4
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn7521(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn7825(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn7826(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[84]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3987(m, at, 16816166, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cd, ce, cf, cg, ch, f, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, u, ae, c, bm, bn, bo, aU, aV, af, ag, ah, ai, cu int32
	var cv, cw, cx, cy, cz, cA, e, cB, cC, bp, cD, bq, br, aW, aj, d int32
	var cE, bs, aX, cF, bt, cG, cH, ak, cI, bu, bv, cJ, cK, aY, aZ, cL int32
	var cM, bw, al, a0, a1, w, cN, a2, bx, A, by, B, bz, a3, a4, am int32
	var a5, cO, a6, C, an, cP, bA, bB, bC, a7, a8, cQ, cR, bD, cS, a9 int32
	var cT, H, bE, cU, D, E, y, v, cV, cW, cX, x, cY, cZ, c0, bF int32
	var ao, bG, ba, bH, bb, c1, c2, bI, bJ, ap, aq, c3, bK, c4, c5, c6 int32
	var bL, ar, c7, bM, bN, c8, c9, bc, da, db, bd, bO, dc, dd, U, I int32
	var as, F, at, V, au, de, df, dg, W, dh, di, dj, X, Y, Z, aa int32
	var dk, dl, dm, be, dn, bP, bQ, bf, J, K, av, aw, ax, ay, az, do int32
	var bR, aA, L, dp, aB, dq, dr, ds, dt, du, N, dv, dw, dx, dy, dz int32
	var dA, aC, G, z, bg, bS, bT, dB, dC, dD, dE, dF, dG, dH, bh, dI int32
	var dJ, bU, bV, O, bW, ab, dK, dL, bX, dM, dN, bi, dO, bY, bZ, P int32
	var dP, aD, dQ, dR, b0, dS, aE, dT, dU, aF, dV, bj, dW, b1, dX, aG int32
	var b2, dY, b3, b4, ac, dZ, b5, bk, d0, b6, b7, b8, d1, d2, d3, d4 int32
	var d5, d6, Q, d7, d8, d9, b9, ea, aH, eb, aI, ec, ed, ee, ca, aJ int32
	var R, S, cb, aK, aL, aM, aN, aO, aP, ef, ad, eg, eh, aQ, ei, ej int32
	var ek, bl, el, aR, T, em, aS, en, eo, ep, aT, eq, er, cc, es, g int32
	var h, i, j, k, l, n, o, p, q, r, et, eu, ev, ew, ex, ey int32
	var s, ez, eA, eB int32
	t = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	u = l0
	ae = l1
	c = l2
	bm = t
	bn = t
	bo = t
	aU = t
	aV = t
	af = t
	ag = t
	ah = t
	ai = t
l:
	cu = m.G1
	if cu == 2 {
		goto m
	}
	e = t
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	aW = bm
	aj = bn
	d = bo
p:
	cE = m.G1
	if aj != 0 {
		goto q
	}
	bs = 1
r:
	aX = 0
	cF = m.G1
	if base.B2i32(cF == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
	bt = aX
t:
	if bt != 0 {
		goto u
	}
	ak = aW
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	al = ak
	a0 = aj
	a1 = aU
	w = aV
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	bx = a0
z:
	A = ae
	by = al
	B = bx
	bz = a1
	a3 = af
	a4 = ag
	am = ah
	a5 = ai
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if cO == 0 {
		goto B
	}
	C = by
	an = bz
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	a8 = an
E:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	a9 = C
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
I:
	H = a9
	bE = a8
J:
	cU = m.G1
	if cU == 0 {
		goto K
	}
	D = bE
	E = a3
	y = a4
	v = a5
L:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	x = am
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	ba = A
	bH = H
	bb = B
R:
	c1 = m.G1
	if c1 == 0 {
		goto S
	}
	ap = u
	aq = bH
T:
	c3 = m.G1
	if ap != 0 {
		goto U
	}
	bK = 1
V:
	if bK != 0 {
		goto W
	}
	ar = aq
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	U = ap
	I = ba
	as = ar
	F = bb
	at = D
	V = w
	au = E
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	W = as
ab:
	dh = m.G1
	if dh == 0 {
		goto ac
	}
	X = at
	Y = V
	Z = au
	aa = y
ad:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	be = I
af:
	dn = m.G1
	if dn == 0 {
		aJ = U
		R = be
		S = W
		cb = F
		aK = X
		aL = Y
		aM = Z
		aN = aa
		aO = x
		aP = v
		goto ag
	}
	bP = U
	bQ = be
	bf = W
	J = F
	K = X
	av = Y
	aw = Z
	ax = aa
	ay = x
	az = v
ah:
	do = m.G1
	if do == 0 {
		goto ai
	}
	aA = bP
	L = bQ
aj:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	aH = bf
al:
	eb = m.G1
	if eb != 0 {
		goto am
	}
	aI = aH + J
an:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	ca = L
ap:
	aJ = aA
	R = ca
	S = aH
	cb = aI
	aK = K
	aL = av
	aM = aw
	aN = ax
	aO = ay
	aP = az
ag:
	ef = m.G1
	if ef != 0 {
		goto aq
	}
	ad = base.B2i32(0 < S)
ar:
	eg = m.G1
	if eg == 0 {
		goto as
	}
	aQ = aJ
at:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	bl = S
av:
	el = m.G1
	if el == 0 {
		cc = bl
		goto aw
	}
	aR = aQ
	T = bl
c:
	em = m.G1
	if em != 0 {
		goto ax
	}
	aS = aR - (R + T)
ay:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	aT = T
aA:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	cc = aT
aw:
	es = m.G1
	if es == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 48
	ch = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = ci
	ae = ct
	c = cj
	bm = ck
	bn = cl
	bo = cm
	aU = cn
	aV = co
	af = cp
	ag = cq
	ah = cs
	ai = cr
	goto l
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = r
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 48
	m.StepsLeft = b
	return 0
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	e = cA
	goto n
o:
	cC = m.G0
	bp = cC - 288
	m.G0 = bp
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = 127
	br = int32(uint32(cD)>>22) & bq
	aW = br
	aj = base.B2i32(br != bq)
	d = bp
	goto p
q:
	bs = cE
	goto r
s:
	bt = bs
	goto t
u:
	m.StepsLeft = b - 1
	cG = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		g = u
		h = ae
		i = aW
		j = aj
		k = aU
		l = aV
		n = af
		o = ag
		p = ah
		q = ai
		r = 0
		goto a
	}
	ak = cG
	goto v
w:
	bu = 0
	if ak < bu {
		aY = bu
		goto d
	}
	bv = ak & 16777215
	cJ = *(*int32)(unsafe.Add(a, _consts[81]))
	if cJ <= bv {
		aY = 0
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[82])))
	aY = cK
d:
	aZ = c + 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cL&32 != 0 {
		goto aE
	}
	bw = aZ
aF:
	al = base.B2i32(u <= 0)
	a0 = bw
	a1 = aY
	w = aZ
	goto x
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bw = cM
	goto aF
y:
	if al != 0 {
		bP = u
		bQ = ae
		bf = al
		J = a0
		K = a1
		av = w
		aw = af
		ax = ag
		ay = ah
		az = ai
		goto ah
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	bx = a2
	goto z
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a6
	C = a6
	an = base.B2i32(a6 == 0)
	goto C
D:
	if an != 0 {
		a7 = an
		goto e
	}
	bA = C & 3
	if bA != 0 {
		a7 = bA
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	bC = base.B2i32(bB&31 == 5)
	if bB&31 == 5 {
		H = C
		bE = bC
		goto J
	}
	a7 = bC
e:
	a8 = a7
	goto E
F:
	m.StepsLeft = b - 1
	cR = Fn6088(m, C, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	bD = 1
	cS = m.G1
	if cS == bD {
		g = u
		h = A
		i = C
		j = B
		k = a8
		l = w
		n = a3
		o = a4
		p = am
		q = a5
		r = bD
		goto a
	}
	a9 = cR
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a9
	goto I
K:
	D = d + 16
	E = base.B2i32(B == 0)
	y = d + 12
	v = d + 8
	goto L
M:
	m.StepsLeft = b - 1
	cW = Fn3596(m, c, H)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = u
		h = A
		i = H
		j = B
		k = D
		l = w
		n = E
		o = y
		p = am
		q = v
		r = 2
		goto a
	}
	x = cW
	goto N
O:
	m.StepsLeft = b - 1
	Fn7838(m, H, D, E, y, v, x)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = u
		h = A
		i = H
		j = B
		k = D
		l = w
		n = E
		o = y
		p = x
		q = v
		r = 3
		goto a
	}
	goto P
Q:
	bF = A + 4
	ao = B + 1
	bG = base.B2i32(ao != u)
	if ao != u {
		A = bF
		by = bG
		B = ao
		bz = D
		a3 = E
		a4 = y
		am = x
		a5 = v
		goto A
	}
	ba = bF
	bH = bG
	bb = ao
	goto R
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = 127
	bJ = int32(uint32(c2)>>22) & bI
	ap = base.B2i32(bJ != bI)
	aq = bJ
	goto T
U:
	bK = c3
	goto V
W:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto aG
	}
	bL = aq
aH:
	ar = bL
	goto X
aG:
	m.StepsLeft = b - 1
	c5 = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = ap
		h = ba
		i = aq
		j = bb
		k = D
		l = w
		n = E
		o = y
		p = x
		q = v
		r = 4
		goto a
	}
	bL = c5
	goto aH
Y:
	bM = 0
	if ar < bM {
		bc = bM
		goto f
	}
	bN = ar & 16777215
	c8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if c8 <= bN {
		bc = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[82])))
	bc = c9
f:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aI
	}
	bd = w
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = bO
	I = bc
	as = d + 16
	F = bd + bO
	at = dc
	V = bd
	au = dd
	goto Z
aI:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = db
	goto aJ
aa:
	m.StepsLeft = b - 1
	df = Fn7839(m, V, F, I, as, at, au)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = U
		h = I
		i = as
		j = F
		k = at
		l = V
		n = au
		o = y
		p = x
		q = v
		r = 5
		goto a
	}
	W = df
	goto ab
ac:
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = d + 16
	Y = W + V
	Z = di
	aa = dj
	goto ad
ae:
	m.StepsLeft = b - 1
	dl = Fn7840(m, c, Y, F, I, X, Z, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = U
		h = I
		i = W
		j = F
		k = X
		l = Y
		n = Z
		o = aa
		p = x
		q = v
		r = 6
		goto a
	}
	be = dl
	goto af
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = bR
	L = J + bR
	goto aj
ak:
	aB = 0
	dq = m.G1
	if dq == 2 {
		goto aK
	}
	aC = c
	G = J
	z = L
	bg = K
	bS = aB
	bT = aB
aL:
	dB = m.G1
	if dB == 2 {
		goto aM
	}
	bh = aB
aN:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	O = bS
	bW = aB
	ab = bT
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
aR:
	dL = m.G1
	bX = 0
	if base.B2i32(dL == bX)|base.B2i32(bh == bX) != 0 {
		goto aS
	}
	bi = aC
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	bY = O
aV:
	bZ = bi
	P = bY
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP != 0 {
		goto aX
	}
	aD = ab + 12
aY:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(bh == 1) != 0 {
		goto aZ
	}
	aE = aD
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	bj = P
a2:
	dW = m.G1
	if dW == 0 {
		ac = bj
		goto b
	}
	b1 = bj
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	b4 = b1
a5:
	ac = b4
b:
	dZ = m.G1
	if dZ != 0 {
		goto a6
	}
	b5 = ac - G
a7:
	bk = b5
g:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		g = aA
		h = L
		i = bf
		j = J
		k = K
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = 7
		goto a
	}
	aH = b9
	goto al
aK:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 24
	du = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(N)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aC = dv
	G = dw
	z = dx
	bg = dy
	bS = dz
	bT = dA
	goto aL
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = b8
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = ab
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	b9 = 0
	goto h
aM:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bh = dH
	goto aN
aO:
	dJ = m.G0
	bU = dJ - 16
	m.G0 = bU
	bV = 0
	O = bV
	bW = base.B2i32(G == bV)
	ab = bU
	goto aP
aQ:
	if bW != 0 {
		bk = O
		goto g
	}
	if uint32(z) <= uint32(G) {
		bk = O
		goto g
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn7596(m, aC)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		b6 = aC
		b7 = O
		b8 = 0
		goto i
	}
	bi = dM
	goto aT
aU:
	if bi != 0 {
		b1 = O
		goto a3
	}
	bY = G
	goto aV
aX:
	aD = bZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	dR = Fn3605(m, P, z, aD, bg)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	dS = m.G1
	if dS == b0 {
		b6 = aD
		b7 = P
		b8 = b0
		goto i
	}
	aE = dR
	goto a0
a1:
	if uint32(aE-9) < 5 {
		goto j
	}
	if aE == 0 {
		goto j
	}
	if aE != 32 {
		ac = P
		goto b
	}
j:
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aF = P + dU
	dV = base.B2i32(uint32(aF) < uint32(z))
	if uint32(aF) < uint32(z) {
		bZ = dV
		P = aF
		goto aW
	}
	bj = aF
	goto a2
a4:
	aG = G
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b2 != 0 {
		goto ba
	}
bb:
	b3 = aG + 1
	if b3 != z {
		aG = b3
		goto a9
	}
	b4 = z
	goto a5
ba:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[85]))))
	if dY == 0 {
		ac = aG
		goto b
	}
	goto bb
a6:
	b5 = ac
	goto a7
a8:
	m.G0 = ab + 16
	b9 = bk
	goto h
am:
	aI = J
	goto an
ao:
	m.StepsLeft = b - 1
	ed = Fn7842(m, c, aI, L, K)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = aA
		h = L
		i = aH
		j = aI
		k = K
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = 8
		goto a
	}
	ca = ed
	goto ap
aq:
	ad = cb
	goto ar
as:
	if ad != 0 {
		aR = aJ
		T = S
		goto c
	}
	if 0 < R {
		aR = aJ
		T = S
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, _consts[20]))
	aQ = eh
	goto at
au:
	m.StepsLeft = b - 1
	ej = Fn7551(m, aQ, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		g = aQ
		h = R
		i = S
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 9
		goto a
	}
	bl = ej
	goto av
ax:
	aS = aR
	goto ay
az:
	m.StepsLeft = b - 1
	eo = Fn7616(m, c, T, aS)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = aS
		h = R
		i = T
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	aT = eo
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn7602(m, aT, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = aS
		h = R
		i = aT
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 11
		goto a
	}
	goto aC
aD:
	m.G0 = d + 288
	m.StepsLeft = b
	return cc
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cb = Fn3604(m, y, z, Y, K)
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
	ck = Fn7861(m, ad, K)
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
	cH = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = cH
	goto aC
aD:
	ax = 1
	m.StepsLeft = b - 1
	cJ = Fn3246(m, ah, ax, ax)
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
	di = Fn4457(m, aj, 8, 40)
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
	dP = Fn4457(m, al, 8, 40)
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
	d9 = Fn4754(m, o, h)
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
	ed = Fn4769(m, C, h, bx)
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
	eh = Fn7861(m, ap, K)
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
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cF = Fn4586(m, 8)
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
	cY = Fn4586(m, 48)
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
	c1 = Fn4586(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 18081536
	*(*int64)(unsafe.Add(a, uint32(z))) = 770
	bm = z
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	goto x
y:
	m.StepsLeft = b - 1
	Fn7465(m, A, s, 0)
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
	di = *(*int32)(unsafe.Add(a, _consts[53]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[73]))
	bt = *(*int32)(unsafe.Add(a, _consts[53]))
	if bt != 0 {
		V = bt
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[53]))
	if bB != 0 {
		aF = bB
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn9080(m, aG, X, U)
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
	dY = *(*int32)(unsafe.Add(a, _consts[86]))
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
	d0 = Fn7458(m, Z, H, p)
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
	d6 = Fn7458(m, I, d, ab)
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
	Fn7465(m, ac, d, J)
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
	Fn4609(m, f)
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
	aL = 4599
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
	eB = Fn7473(m, aK, 4152, aO, aM, aO)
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
	Fn4609(m, f)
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
	eS = *(*int32)(unsafe.Add(a, _consts[53]))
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
	ai = *(*int32)(unsafe.Add(a, _consts[73]))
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
	Fn4609(m, aW)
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
	e2 = Fn7458(m, N, aj, D)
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
	e8 = Fn7458(m, am, d, an)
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
	fi = Fn7458(m, a3, ar, as)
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
	Fn4609(m, fm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, a5)
	a = m.M
	b = m.StepsLeft
	goto aP
aR:
	m.G0 = c + 32
	m.StepsLeft = b
	return ce
}
func Fn8905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ct, cu, cv, cw, cx, n, cy, cz, cA, cB, cC, cD, cE, cF, aQ int32
	var am, O, k, aR, aS, aT, r, cG, cH, cI, cJ, cK, cL, cM, t, cN int32
	var cO, aU, aV, aW, cP, aX, an, c, e, h, cQ, aY, ao, cR, cS, cT int32
	var cU, u, d, j, cV, aZ, cW, a0, cX, cY, cZ, ap, aq, a1, a2, c0 int32
	var c1, c2, c3, ar, a3, a4, c4, c5, a5, c6, x, c7, c8, a6, as, c9 int32
	var da, db, dc, dd, a7, de, df, a8, a9, dg, dh, di, dj, dk, dl, dm int32
	var ba, dn, do, bb, dp, P, Q, dq, dr, bc, R, ds, bd, dt, du, be int32
	var at, dv, dw, dx, dy, dz, dA, dB, bf, dC, dD, dE, bg, dF, l, dG int32
	var dH, bh, au, av, aw, dI, dJ, bi, dK, bj, ax, S, T, dL, bk, dM int32
	var ay, U, az, dN, dO, dP, dQ, dR, dS, dT, dU, V, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, bl, d3, d4, bm, d5, d6, d7, d8, d9, ea, bn, eb int32
	var ec, ed, ee, ef, bo, eg, bp, aA, aB, y, eh, ei, bq, br, v, bs int32
	var ej, aC, bt, ek, aD, aE, bu, bv, el, W, z, X, o, em, Y, en int32
	var eo, ep, aF, eq, er, bw, bx, aG, es, Z, A, w, by, aa, B, ab int32
	var bz, et, bA, bB, C, bC, bD, bE, eu, bF, bG, ev, bH, bI, i, ac int32
	var bJ, ew, bK, bL, D, ad, p, aH, ae, ex, bM, ey, aI, ez, aJ, eA int32
	var eB, eC, eD, eE, eF, bN, bO, af, eG, bP, bQ, bR, eH, ag, bS, eI int32
	var E, bT, bU, F, bV, bW, bX, eJ, bY, bZ, b0, b1, b2, aK, eK, b3 int32
	var b4, b5, b6, b7, eL, eM, eN, b8, b9, aL, eO, ca, cb, cc, cd, ce int32
	var eP, eQ, eR, f, cf, eS, eT, G, cg, ah, ch, ci, eU, eV, eW, H int32
	var cj, ai, ck, aM, aj, aN, aO, eX, eY, eZ, e0, e1, e2, cl, e3, e4 int32
	var ak, aP, e5, e6, e7, e8, e9, fa, fb, fc, cm, fd, fe, cn, ff, fg int32
	var fh, fi, fj, fk, fl, co, fm, fn, fo, cp, fp, cq, g, fq, I, J int32
	var K, L, N, fr, fs, ft, fu, fv, fw, q, fx, fy, fz int32
	var cr, fA, al, cs, fB int64
	s = 0
	ct = m.G1
	if ct == 2 {
		goto u
	}
	aQ = l0
	am = l1
	O = l2
	k = s
	aR = s
	aS = s
	aT = s
	r = s
v:
	cG = m.G1
	if cG == 2 {
		goto w
	}
	t = s
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	an = aQ
	c = am
	e = aR
	h = aT
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	u = an
	d = O
	j = aS
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
	x = u
D:
	c7 = m.G1
	if c7|x == 0 {
		ax = x
		S = k
		T = c + 16
		goto h
	}
	c8 = m.G1
	a6 = 0
	if base.B2i32(c8 == a6)|base.B2i32(t == a6) != 0 {
		goto E
	}
	l = x
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	aw = k
H:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
	bj = c
J:
	ax = l
	S = aw
	T = bj
h:
	dL = m.G1
	if dL == 0 {
		goto K
	}
	ay = ax
	U = T
	az = S
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
	bp = U
N:
	aA = ay
	aB = az
	y = bp
i:
	eh = m.G1
	if eh == 0 {
		goto O
	}
	bq = aA
P:
	br = bq
	v = y
	bs = aB
Q:
	ej = m.G1
	if ej == 0 {
		goto R
	}
	W = br
	z = v
	X = bs
	o = r
S:
	em = m.G1
	if em == 0 {
		goto T
	}
	Y = W
U:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(t == 3) != 0 {
		goto V
	}
	aF = z
W:
	eq = m.G1
	if eq == 0 {
		goto X
	}
	bx = Y
	aG = aF
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	aM = bx
	aj = aG
	aN = X
	aO = o
j:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(t == 4) != 0 {
		goto aa
	}
	cq = h
ab:
	g = cq
b:
	fq = m.G1
	if fq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = cy
	am = cF
	O = cz
	k = cA
	aR = cB
	aS = cC
	aT = cD
	r = cE
	goto v
c:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = N
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = L
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 32
	m.StepsLeft = b
	return 0
w:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	t = cM
	goto x
y:
	cO = m.G0
	aU = cO - 16
	m.G0 = aU
	aV = 4
	aW = am + aV
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP - aV
	aX = *(*int32)(unsafe.Add(a, uint32(O+12)))
	an = base.B2i32(aX == 0)
	c = aX
	e = aU
	h = 2
	goto z
A:
	if an != 0 {
		g = h
		goto b
	}
	if c&3 != 0 {
		g = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ao = 8
	cR = *(*int32)(unsafe.Add(a, uint32(aY+ao)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+ao)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+ao)))
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	u = cU&31 - 1
	d = aY
	j = cT
	goto B
C:
	switch u {
	case 0:
		goto ad
	case 1, 2:
	default:
		ay = u
		U = c
		az = k
		goto L
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if cr == 0 {
		goto ae
	}
	c3 = m.G0
	ar = c3 - 16
	m.G0 = ar
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a3 != 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a4
	c4 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+12)))
	a5 = c5
ag:
	fA = *(*int64)(unsafe.Add(a, uint32(a5+8)))
	m.G0 = ar + 16
	if base.B2i32(cr == fA) == 0 {
		aM = u
		aj = c
		aN = k
		aO = r
		goto j
	}
k:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	x = base.B2i32(c6&64 == 0)
	goto D
ad:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cW = base.B2i32(aZ&96 == 0)
	if aZ&96 == 0 {
		br = cW
		v = c
		bs = k
		goto Q
	}
	a0 = c + 12
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	aA = a0
	aB = k
	y = cX
	goto i
ae:
	cY = *(*int32)(unsafe.Add(a, _consts[53]))
	if cY != 0 {
		goto k
	}
	cZ = m.G0
	ap = 16
	aq = cZ - ap
	m.G0 = aq
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a2+ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+32)))
	m.G0 = aq + ap
	if c2 == c0 {
		goto k
	}
	aM = u
	aj = c
	aN = k
	aO = r
	goto j
af:
	a5 = a3
	goto ag
E:
	as = 0
	c9 = m.G1
	if c9 == 2 {
		goto ah
	}
	a8 = as
	a9 = as
ai:
	dg = m.G1
	if dg == 2 {
		goto aj
	}
	ba = as
ak:
	dn = m.G1
	if dn == 0 {
		goto al
	}
	P = a8
	Q = a9
am:
	dq = m.G1
	if dq == 0 {
		goto an
	}
	R = P
ao:
	ds = m.G1
	bd = 0
	if base.B2i32(ds == bd)|base.B2i32(ba == bd) != 0 {
		goto ap
	}
	be = R
aq:
	at = be
l:
	dv = m.G1
	if dv == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dF = m.G1
	if dF == 1 {
		I = x
		J = c
		K = k
		L = r
		N = 0
		goto c
	}
	l = bg
	goto F
ah:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	df = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = de
	a9 = df
	goto ai
as:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = R
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Q
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	bg = 0
	goto m
aj:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ba = dm
	goto ak
al:
	do = m.G0
	bb = do - 16
	m.G0 = bb
	dp = *(*int32)(unsafe.Add(a, _consts[51]))
	P = dp
	Q = bb
	goto am
an:
	if P == 0 {
		goto at
	}
	dr = *(*int32)(unsafe.Add(a, _consts[52]))
	if dr == 0 {
		at = P
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bc
	R = bc
	goto ao
at:
	at = 18707968
	goto l
ap:
	m.StepsLeft = b - 1
	dt = Fn8859(m, R)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto as
	}
	be = dt
	goto aq
ar:
	m.G0 = Q + 16
	bg = at
	goto m
G:
	dH = base.B2i32(l == 0)
	if l == 0 {
		av = dH
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if bh != 0 {
		av = bh
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if au != 0 {
		av = au
		goto d
	}
	ax = l
	S = au
	T = c + 16
	goto h
d:
	aw = av
	goto H
I:
	m.StepsLeft = b - 1
	dJ = Fn3386(m, c, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dK = m.G1
	if dK == bi {
		I = l
		J = c
		K = aw
		L = r
		N = bi
		goto c
	}
	bj = dJ
	goto J
K:
	bk = T + 8
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	aA = bk
	aB = S
	y = dM
	goto i
M:
	dO = m.G1
	if dO == 2 {
		goto au
	}
	V = U
av:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aw
	}
	bl = 0
ax:
	if base.B2i32(dV == 0)|base.B2i32(bl == 0) != 0 {
		goto ay
	}
	bm = V
az:
	d5 = m.G1
	if d5 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eg = m.G1
	if eg == 1 {
		I = ay
		J = U
		K = az
		L = r
		N = 2
		goto c
	}
	bp = bo
	goto N
au:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	V = dU
	goto av
aB:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bn
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = V
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bn
	bo = 0
	goto n
aw:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bl = d2
	goto ax
ay:
	m.StepsLeft = b - 1
	d3 = Fn8472(m, V)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aB
	}
	bm = d3
	goto az
aA:
	bo = bm
	goto n
O:
	ei = base.B2i32(y == 0)
	if y == 0 {
		g = h
		goto b
	}
	bq = ei
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 10
	if v&3 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC&31 != 26 {
		goto e
	}
	if aC&127002 == 53274 {
		goto e
	}
	if aC&131072 != 0 {
		goto aC
	}
	bt = 1610612736
aD:
	aD = bt
aE:
	al = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(al)
	aE = base.I32_wrap_i64(int64(uint64(al)>>32)) & 524287
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	bu = v + 12
	bv = aD & -2079850497
	if aE == bv {
		goto aF
	}
	W = base.B2i32(aD&67108864 == 0)
	z = bu
	X = aE
	o = bv
	goto S
e:
	ek = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aD = ek
	goto aE
aC:
	bt = 1879048193
	goto aD
aF:
	cs = 255
	if al&cs == cs {
		g = h
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(bu+base.I32_wrap_i64(al)&255<<2)))
	g = el
	goto b
T:
	if W != 0 {
		bx = W
		aG = z
		goto Y
	}
	Y = e + 12
	goto U
V:
	m.StepsLeft = b - 1
	eo = Fn7458(m, z, j, Y)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		I = Y
		J = z
		K = X
		L = o
		N = 3
		goto c
	}
	aF = eo
	goto W
X:
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF != 0 {
		goto aG
	}
	bw = 2
aH:
	g = bw
	goto b
aG:
	bw = er
	goto aH
Z:
	Z = e + 4
	A = e + 8
	w = 0
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if by == 524287 {
		goto aI
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bH = 524287
	bI = 20
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	ac = i + o&bH*bI
	bJ = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if bJ != 0 {
		goto aJ
	}
	bL = 2147483647
aK:
	if 174 < uint32(j) {
		goto aL
	}
	D = j
aM:
	ad = by&bH*bI + i
	p = ac
	aH = bL
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if uint32(ev&255) < uint32(ae) {
		goto aO
	}
	af = p
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(af+8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	if bJ != 0 {
		goto aQ
	}
	bP = af
aR:
	if eG != 0 {
		goto aS
	}
	bQ = bP
aT:
	bR = 20
	eH = base.I32_div_s(bQ-i, bR)
	ag = i + eH&524287*bR
	bS = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if bS == 0 {
		goto o
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if uint32(eI) < 10 {
		goto o
	}
	E = 0
	bT = *(*int32)(unsafe.Add(a, _consts[88]))
	bU = bT + bS<<4 - 16
	if bU == E {
		f = E
		goto a
	}
	F = bU
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if D != bV {
		goto aV
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	b6 = i + eJ&524287*20
aW:
	b7 = 20
	eL = base.I32_div_s(b6-i, b7)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(i+eL&524287*b7+16))))
	eN = eM - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eN)
f:
	f = 1
a:
	if f != 0 {
		goto aX
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eV&64 != 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_extend_i32_u(o)<<32 | 255
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	H = eW
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = H | 262144
	if cj == H {
		g = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if H == ai {
		goto a0
	}
	ck = ai
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ai != H {
		H = ai
		goto aZ
	}
	g = h
	goto b
p:
	ce = 20
	eP = base.I32_div_s(cd-B, ce)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+eP&524287*ce+16))))
	eR = eQ - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eR)
	goto f
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if b8 == 524287 {
		f = w
		goto a
	}
	b9 = b8
	aL = ab
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if eO == aa {
		cd = aL
		goto p
	}
	ca = 524287
	cb = B + b9&ca*20
	cc = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	if cc != ca {
		b9 = cc
		aL = cb
		goto a2
	}
	f = w
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	if 174 < uint32(j) {
		goto a3
	}
	aa = j
a4:
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	ab = B + o&524287*20
	bz = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bz == 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if uint32(et) < 10 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, _consts[88]))
	bB = bA + bz<<4 - 16
	if bB == 0 {
		f = w
		goto a
	}
	C = bB
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aa != bC {
		goto a6
	}
	eu = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cd = B + eu&524287*20
	goto p
a3:
	aa = int32(uint32(j) >> 4)
	goto a4
a7:
	f = w
	goto a
r:
	bG = bA + bF<<4 - 16
	if bG != 0 {
		C = bG
		goto a5
	}
	goto a7
a6:
	if uint32(aa) < uint32(bC) {
		goto a8
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if bE != 0 {
		bF = bE
		goto r
	}
	f = w
	goto a
a8:
	bD = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if bD == 0 {
		f = w
		goto a
	}
	bF = bD
	goto r
aJ:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if 9 < uint32(ew) {
		goto a9
	}
	bK = 2147483647
ba:
	bL = bK
	goto aK
a9:
	bK = 2
	goto ba
aL:
	D = int32(uint32(j) >> 4)
	goto aM
aO:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if uint32(ae) < uint32(ex) {
		goto bb
	}
	aJ = ad
bc:
	if aJ == p {
		goto bd
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if D == eB {
		goto be
	}
	eF = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bN = i + eF&524287*20
	bO = 1
	if bO < aH {
		ad = aJ
		p = bN
		aH = aH - bO
		goto aN
	}
	af = bN
	goto aP
bb:
	bM = ad
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	aI = i + ey&524287*20
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	if uint32(ae) < uint32(ez) {
		bM = aI
		goto bf
	}
	aJ = aI
	goto bc
bd:
	eA = base.I32_div_s(p-i, int32(20))
	*(*int32)(unsafe.Add(a, uint32(A))) = eA
	goto f
be:
	eC = ae - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, _consts[87]))
	eE = base.I32_div_s(p-eD, int32(20))
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	goto f
o:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if b1 == 524287 {
		f = b0
		goto a
	}
	b2 = b1
	aK = ag
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if eK == D {
		b6 = aK
		goto aW
	}
	b3 = 524287
	b4 = i + b2&b3*20
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	if b5 != b3 {
		b2 = b5
		aK = b4
		goto bg
	}
	f = b0
	goto a
aQ:
	bP = ac
	goto aR
aS:
	bQ = af
	goto aT
bh:
	f = E
	goto a
s:
	bZ = bT + bY<<4 - 16
	if bZ != 0 {
		F = bZ
		goto aU
	}
	goto bh
aV:
	if uint32(D) < uint32(bV) {
		goto bi
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if bX != 0 {
		bY = bX
		goto s
	}
	f = E
	goto a
bi:
	bW = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if bW == 0 {
		f = E
		goto a
	}
	bY = bW
	goto s
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == cf {
		goto g
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eS&64 != 0 {
		goto bj
	}
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = fB | base.I64_extend_i32_u(cf)<<32
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	G = eT
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = G | 262144
	if cg == G {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == G {
		goto bl
	}
	ch = ah
bm:
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if G != ah {
		G = ah
		goto bk
	}
g:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci == 255 {
		g = h
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aG+ci<<2)))
	g = eU
	goto b
bj:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = -1
	goto g
bl:
	ch = cg
	goto bm
aY:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = -1
	g = h
	goto b
a0:
	ck = cj
	goto a1
aa:
	eY = m.G1
	if eY == 2 {
		goto bn
	}
	ak = aj
	aP = j
bo:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bp
	}
	cm = 0
bq:
	if base.B2i32(e5 == 0)|base.B2i32(cm == 0) != 0 {
		goto br
	}
	cn = ak
bs:
	ff = m.G1
	if ff == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fp = m.G1
	if fp == 1 {
		I = aM
		J = aj
		K = aN
		L = aO
		N = 4
		goto c
	}
	cq = cp
	goto ab
bn:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ak = e3
	aP = e4
	goto bo
bu:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ak
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = aP
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	cp = 0
	goto t
bp:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cm = fc
	goto bq
br:
	m.StepsLeft = b - 1
	fd = Fn8479(m, ak, aP, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bu
	}
	cn = fd
	goto bs
bt:
	cp = cn
	goto t
ac:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, _consts[51]))
	aa = cL
	ab = a6
	goto aG
aH:
	if aa == 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, _consts[52]))
	if cN == 0 {
		aC = aa
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a7
	ac = a7
	goto aI
aN:
	aC = 18707968
	goto g
aJ:
	m.StepsLeft = b - 1
	cP = Fn8859(m, ac)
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
	c8 = Fn7458(m, P, ae, Q)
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
	dg = Fn8612(m, R, j, 0)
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
	dp = Fn8007(m, al, 0)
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
	dP = *(*int32)(unsafe.Add(a, _consts[89]))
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
	dS = Fn7933(m, 16912271, 17)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = aL
	goto a6
a0:
	m.StepsLeft = b - 1
	dW = Fn8481(m, ap, aM)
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
	ec = Fn6069(m, r, e)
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
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 4689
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
	eh = Fn8694(m, D, c, X)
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
	eq = Fn8692(m, D, av, J, aw, X, I, au)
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
	eK = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	eL = Fn6051(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ax))) = eL
	aT = eK
	aU = ax
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3987(m, aT, 16975577, aU)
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
func Fn9194(m *base.Module, l0 int32, l1 int32) int32 {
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
	cu = Fn4604(m, ac, I, q)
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
	cE = Fn4604(m, ah, K, r)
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
	cQ = Fn4604(m, ao, N, t)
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
	c2 = Fn4604(m, aw, P, v)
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
	ds = *(*int32)(unsafe.Add(a, _consts[67]))
	a6 = ds
	goto aJ
aK:
	b2 = 1
	m.StepsLeft = b - 1
	du = Fn9808(m, 17001922, 33, b2, a6)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == b2 {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, bA, bB, bC, bD, bE, g, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, d, k, b, aL, aM, aN, aO, aP, aQ, aR, aS, aT, bR int32
	var bS, bT, bU, bV, bW, bX, s, bY, bZ, c, aU, b0, aV, b1, l, L int32
	var N, O, P, Q, R, ai, aj, b2, aW, b3, b4, f, b5, aX, b6, aY int32
	var b7, aZ, ak, t, n, u, o, b8, a0, b9, ca, cb, cc, p, cd, al int32
	var a1, a2, ce, a3, a4, cf, a5, a6, cg, B, S, am, v, ch, a7, ci int32
	var T, U, cj, a8, ck, cl, a9, cm, ba, cn, co, V, W, X, Y, cp int32
	var an, cq, cr, cs, ct, cu, w, cv, cw, cx, cy, cz, cA, Z, ao, ap int32
	var aq, ar, bb, cB, cC, cD, cE, cF, cG, cH, bc, cI, bd, q, be, cJ int32
	var cK, as, bf, bg, aa, cL, bh, cM, cN, bi, r, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, x, cW, cX, cY, bj, cZ, bk, bl, at, au, av, c0, bm int32
	var c1, c2, bn, c3, aw, y, z, ax, c4, c5, c6, ab, ac, ad, ae, c7 int32
	var c8, c9, da, db, dc, af, dd, de, df, dg, ag, ay, az, aA, dh, di int32
	var dj, dk, dl, dm, dn, do, bo, bp, dp, dq, bq, dr, ds, dt, du, dv int32
	var dw, dx, ah, dy, dz, dA, br, dB, aB, dC, aC, bs, bt, bu, dD, aD int32
	var aE, aF, aG, aH, aI, aJ, dE, bv, dF, dG, dH, dI, dJ, dK, dL, bw int32
	var dM, dN, dO, dP, dQ, dR, dS, bx, dT, dU, A, aK, dV, by, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, bz, d4, d5, d6, d7, d8, d9, ea, C, D int32
	var E, F, G, H, I, J, K, eb, ec, ed, ee, ef, eg, h, eh, ei int32
	var ej int32
	var i, ek, el, em, en, eo, ep int64
	_ = dW
	j = 0
	bA = m.G1
	if bA == 2 {
		goto g
	}
	d = l0
	k = l1
	b = l2
	aL = j
	aM = j
	aN = j
	aO = j
	aP = j
	aQ = j
	aR = j
	aS = j
	aT = j
h:
	bR = m.G1
	if bR == 2 {
		goto i
	}
	s = j
j:
	bY = m.G1
	if bY == 0 {
		goto k
	}
	l = aL
	L = aM
	N = aN
	O = aO
	P = aP
	Q = aQ
	R = aR
	ai = aS
	aj = aT
l:
	b2 = m.G1
	aW = 0
	if base.B2i32(b2 == aW)|base.B2i32(s == aW) != 0 {
		goto m
	}
	f = O
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	ak = L
	t = N
	n = P
	u = Q
	o = R
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	B = ak
	S = t
	am = n
	v = u
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	T = S
	U = am
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	V = B
	W = T
	X = U
	Y = o
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
	bk = V
z:
	bl = W
	at = X
	au = Y
	av = bk
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	aw = k
	y = b
	z = av
	ax = bl
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	ab = aw
	ac = ax
	ad = at
	ae = v
E:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aB = ab
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
I:
	aC = aB
	bs = ac
	bt = ad
	bu = ae
J:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	aD = aC
	aE = y
	aF = z
	aG = bs
	aH = bt
	aI = bu
	aJ = au
c:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(s == 4) != 0 {
		goto L
	}
M:
	ea = m.G1
	if ea == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 48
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
	bP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bF
	k = bQ
	b = bG
	aL = bH
	aM = bI
	aN = bJ
	aO = bK
	aP = bL
	aQ = bM
	aR = bN
	aS = bO
	aT = bP
	goto h
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = K
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = aj
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 48
	m.StepsLeft = e
	return 0
i:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	s = bX
	goto j
k:
	bZ = m.G0
	c = bZ - 112
	m.G0 = c
	aU = d + 28
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	l = c
	L = b1
	N = c + 56
	O = aV
	P = c + 48
	Q = c + 40
	R = c + 32
	ai = c + 24
	aj = c + 16
	goto l
m:
	m.StepsLeft = e - 1
	b3 = Fn9261(m, L, O, 32, N, P, Q, R, ai, aj)
	a = m.M
	e = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		C = k
		D = b
		E = L
		F = N
		G = O
		H = P
		I = Q
		J = R
		K = 0
		goto a
	}
	f = b3
	goto n
o:
	aX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aY = aX - b6
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aY
	b7 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ak = base.B2i32(aZ == 0)
	t = aY
	n = aZ
	u = b7
	o = aX
	goto p
q:
	if ak == 0 {
		goto O
	}
	if u != 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cc == 0 {
		goto Q
	}
	p = b + 16
b:
	if p == 0 {
		aD = k
		aE = b
		aF = p
		aG = t
		aH = n
		aI = u
		aJ = o
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a1 = p
	a2 = cd
R:
	ce = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = a2 + (ce - t)
	a3 = 8
	a4 = k + a3
	cf = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cf - o
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(t) | base.I64_extend_i32_u(a5)<<32
	ek = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = ek
	a6 = b + a3
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	B = a6
	S = cg
	am = a5
	v = a4
	goto r
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if al == 0 {
		aD = k
		aE = b
		aF = b
		aG = t
		aH = n
		aI = al
		aJ = o
		goto c
	}
	a1 = b
	a2 = al
	goto R
O:
	if u != 0 {
		goto S
	}
T:
	p = n + 8
	goto b
S:
	a0 = b + 28
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ca = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if uint32(ca+cb) < uint32(b9+u) {
		p = a0
		goto b
	}
	goto T
P:
	p = b + 28
	goto b
s:
	a7 = 0
	if S == a7 {
		bl = S
		at = am
		au = o
		av = a7
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	T = d + 156
	U = ci
	goto t
u:
	m.StepsLeft = e - 1
	Fn9251(m, T, U, B)
	a = m.M
	e = m.StepsLeft
	a8 = 1
	ck = m.G1
	if ck == a8 {
		C = k
		D = b
		E = B
		F = T
		G = f
		H = U
		I = v
		J = o
		K = a8
		goto a
	}
	goto v
w:
	a9 = d + 28
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cm + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	el = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l))) = em
	V = l + 8
	W = ba
	X = cn
	Y = co
	goto x
y:
	an = 0
	cq = m.G1
	if cq == 2 {
		goto U
	}
	Z = Y
	ao = W
	ap = X
	aq = V
	ar = l
	bb = an
V:
	cB = m.G1
	if cB == 2 {
		goto W
	}
	bc = an
X:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	q = bb
	be = an
Z:
	cJ = m.G1
	if cJ == 0 {
		goto aa
	}
ab:
	cL = m.G1
	bh = 0
	if base.B2i32(cL == bh)|base.B2i32(bc == bh) != 0 {
		goto ac
	}
	bi = q
ad:
	r = bi
ae:
	cO = m.G1
	if cO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cZ = m.G1
	if cZ == 1 {
		C = k
		D = b
		E = V
		F = W
		G = f
		H = X
		I = v
		J = Y
		K = 2
		goto a
	}
	bk = bj
	goto z
U:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 24
	cu = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Z = cv
	ao = cA
	ap = cw
	aq = cx
	ar = cy
	bb = cz
	goto V
ag:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	bj = 0
	goto d
W:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bc = cH
	goto X
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = bd
	be = base.B2i32(bd == 0)
	goto Z
aa:
	if be != 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q+4)))
	as = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bf = cK - as
	bg = q + as
	aa = (-12 - bg) & 3
	if uint32(bf) < uint32(aa) {
		goto e
	}
	if !(uint32(bf-aa) < 24) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = aa + as + 24
		r = aa + (bg + 12)
		goto ae
	}
e:
	goto ab
ac:
	m.StepsLeft = e - 1
	cM = Fn9176(m, Z, 24, 4)
	a = m.M
	e = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ag
	}
	bi = cM
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ao
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(ap)
	cP = 5
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cP)
	en = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eo
	bj = r
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = av
	bm = b + 28
	ep = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(f+52))) = ep
	c1 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = *(*int32)(unsafe.Add(a, uint32(k+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aw = base.B2i32(bn != c3)
	y = bn
	z = c2
	ax = bm
	goto C
D:
	if aw != 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if z == c5 {
		c6 = *(*int32)(unsafe.Add(a, uint32(d+40)))
		aC = c6
		bs = ax
		bt = at
		bu = v
		goto J
	}
ah:
	ab = d + 4
	ac = d + 40
	ad = d + 364
	ae = z - y
	goto E
F:
	c8 = m.G1
	if c8 == 2 {
		goto ai
	}
	ag = ab
	ay = ad
	az = y
	aA = ae
aj:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto ak
	}
	bo = 0
al:
	if base.B2i32(dh == 0)|base.B2i32(bo == 0) != 0 {
		goto am
	}
	bq = ag
an:
	dr = m.G1
	if dr == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dB = m.G1
	if dB == 1 {
		C = ab
		D = y
		E = z
		F = ac
		G = f
		H = ad
		I = ae
		J = au
		K = 3
		goto a
	}
	aB = br
	goto G
ai:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(af)))
	de = *(*int32)(unsafe.Add(a, uint32(af)+4))
	df = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = dd
	ay = de
	az = df
	aA = dg
	goto aj
ap:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bp
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aA
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	br = 0
	goto f
ak:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bo = do
	goto al
am:
	bp = 0
	m.StepsLeft = e - 1
	dp = Fn9215(m, ag, ay, az, aA, bp)
	a = m.M
	e = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto ap
	}
	bq = dp
	goto an
ao:
	br = bq
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB
	*(*int32)(unsafe.Add(a, uint32(d+36))) = z
	*(*int32)(unsafe.Add(a, uint32(d+32))) = y
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aC
	m.G0 = l + 112
	m.StepsLeft = e
	return f
L:
	bv = 0
	dF = m.G1
	if dF == 2 {
		goto aq
	}
	bw = bv
ar:
	dM = m.G1
	if dM == 2 {
		goto as
	}
	bx = bv
at:
	dT = m.G1
	if dT == 0 {
		goto au
	}
	aK = bw
av:
	dV = m.G1
	by = 0
	if base.B2i32(dV == by)|base.B2i32(bx == by) != 0 {
		goto aw
	}
ax:
	dY = m.G1
	if dY == 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 1 {
		C = aD
		D = aE
		E = aF
		F = aG
		G = f
		H = aH
		I = aI
		J = aJ
		K = 4
		goto a
	}
	goto M
aq:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bw = dL
	goto ar
aA:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bz
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aK
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bz
	goto az
as:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bx = dS
	goto at
au:
	dU = m.G0
	A = dU - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 3149
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16868944
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(A))) = 16981923
	aK = A
	goto av
aw:
	m.StepsLeft = e - 1
	dW = Fn9803(m, 18692832, 17010756, aK)
	a = m.M
	e = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aA
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aq, ar, as, at, au, g, av, aw, ax, ay, az, aA, aB, aC, w int32
	var x, ac, ad, O, P, Q, R, aD, aE, aF, aG, aH, aI, aJ, p, aK int32
	var aL, S, d, y, aM, ae, aN, aO, aP, aQ, aR, aS, aT, aU, z, j int32
	var q, r, s, t, u, aV, aW, aX, aY, aZ, a0, k, a1, a2, a3, a4 int32
	var a5, a6, A, v, e, T, U, V, a7, a8, a9, ba, bb, bc, bd, be int32
	var af, bf, bg, W, bh, X, bi, ag, ah, l, Y, f, ai, Z, aj, ak int32
	var bj, al, bk, bl, B, C, b, bm, bn, bo, bp, bq, br, n, bs, bt int32
	var bu, o, am, bv, aa, bw, D, bx, by, bz, E, bA, bB, bC, an, bD int32
	var bE, ab, bF, bG, bH, bI, ao, ap, bJ, F, G, H, I, J, K, L int32
	var N, bK, bL, bM, bN, bO, bP, h, bQ, bR, bS int32
	i = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	w = l0
	x = l1
	ac = l2
	ad = i
	O = i
	P = i
	Q = i
	R = i
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	p = i
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	d = ac
	y = ad
l:
	aM = m.G1
	ae = 0
	if base.B2i32(aM == ae)|base.B2i32(p == ae) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	z = w
	j = x
	q = y
	r = O
	s = P
	t = Q
	u = R
p:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	aa = z
r:
	bw = m.G1
	if bw != 0 {
		goto s
	}
	D = aa + 2
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	E = D
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	an = E
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	ab = an
B:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
F:
	bI = m.G1
	if bI != 0 {
		goto G
	}
	ao = 0
H:
	ap = ao
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 32
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = av
	x = aC
	ac = aw
	ad = ax
	O = ay
	P = az
	Q = aA
	R = aB
	goto h
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = N
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
	m.StepsLeft = c
	return 0
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	p = aJ
	goto j
k:
	aL = m.G0
	S = aL - 32
	m.G0 = S
	d = S
	y = S + 4
	goto l
m:
	m.StepsLeft = c - 1
	Fn9626(m, w, x, y)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		F = w
		G = x
		H = y
		I = O
		J = P
		K = Q
		L = R
		N = 0
		goto c
	}
	goto n
o:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = aU
	j = 6
	q = aP
	r = aQ
	s = aR
	t = aS
	u = aT
	goto p
q:
	aW = m.G1
	if aW == 2 {
		goto K
	}
	A = u
	v = q
	e = z
	T = t
	U = r
	V = s
L:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	af = 0
N:
	if base.B2i32(a7 == 0)|base.B2i32(af == 0) != 0 {
		goto O
	}
	W = A
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = 1
	bv = m.G1
	if bv == am {
		F = z
		G = j
		H = q
		I = r
		J = s
		K = t
		L = u
		N = am
		goto c
	}
	aa = o
	goto r
K:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	A = a6
	v = a2
	e = a1
	T = a5
	U = a3
	V = a4
	goto L
R:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = A
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	o = 0
	goto b
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	af = be
	goto N
O:
	m.StepsLeft = c - 1
	bf = Fn9589(m, e, v, U, V, T, A)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto R
	}
	W = bf
	goto P
Q:
	switch W + 2 {
	case 0, 1:
		b = W
		goto a
	default:
	case 3:
		goto S
	case 4, 5:
		goto T
	}
	switch v - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
		b = 0
	}
a:
	o = b
	goto b
T:
	o = 1
	goto b
S:
	X = 1
	if v != 2 {
		b = X
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bi != 95 {
		b = X
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if ag == 48 {
		b = X
		goto a
	}
	o = base.B2i32(uint32((ag-48)&255) < 10) ^ 1
	goto b
d:
	o = C
	goto b
f:
	if f != 10794 {
		goto X
	}
	C = 1
	goto d
W:
	Z = 0
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch aj - 15676 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	if aj != 23899 {
		B = Z
		goto e
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(e+1))))
	B = base.B2i32(bl == 15709)
e:
	b = B
	goto a
V:
	l = 1
	Y = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(f) <= 15933 {
		goto aa
	}
	if f <= 32288 {
		goto ab
	}
	if f == 32289 {
		b = l
		goto a
	}
	if f != 32317 {
		C = Y
		goto d
	}
	b = l
	goto a
U:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ah - 33 {
	case 0, 4, 5, 9, 10, 12, 14, 27, 29, 61, 63, 91:
		b = 1
		goto a
	default:
	}
	o = base.B2i32(ah == 126)
	goto b
aa:
	ai = f - 15649
	if 29 < uint32(ai) {
		goto f
	}
	if int32(1)<<(uint(ai)%32)&939524097 == 0 {
		goto f
	}
	b = l
	goto a
ab:
	if f == 15934 {
		b = l
		goto a
	}
	if f != 23899 {
		C = Y
		goto d
	}
	b = l
	goto a
Y:
	al = 1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(e+al))))
	if bk != 15933 {
		B = Z
		goto e
	}
	b = al
	goto a
Z:
	ak = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e+ak))))
	if bj != 15677 {
		B = Z
		goto e
	}
	b = ak
	goto a
X:
	if f != 15420 {
		C = Y
		goto d
	}
	b = l
	goto a
s:
	D = aa
	goto t
u:
	switch D {
	case 0:
	case 1:
		an = D
		goto z
	default:
		goto F
	case 3:
		ap = j
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	E = bz
	goto v
w:
	m.StepsLeft = c - 1
	Fn3987(m, E, 16995713, d)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		F = E
		G = j
		H = q
		I = r
		J = s
		K = t
		L = u
		N = 2
		goto c
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bE = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = bE
	goto B
C:
	m.StepsLeft = c - 1
	Fn3987(m, ab, 16861792, 0)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		F = ab
		G = j
		H = q
		I = r
		J = s
		K = t
		L = u
		N = 3
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ao = j
	goto H
J:
	m.G0 = d + 32
	m.StepsLeft = c
	return ap
}
func Fn9784(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, q, r, S, k, s, T, i, U, V, t, g, u int32
	var l, W, X int32
	var c, Y, d, Z, v, w, aa, ab, ac, ad, ae, n, o, af, x, ag int64
	var ah, ai, y, aL, z, aj int64
	var A, ak, B, al, C, am, an, aM, aN, ao, ap, aq, D, ar, as, at float64
	var au, aO, aP, av, aw, e, E, F, ax, aQ, aR, G, aS, aT, aU, aV float64
	var aW, aX, ay, H, I, J, az, aY, aZ, a0, aA, aB, aC, a1, a2, j float64
	var K, a3, a4, a5, a6, a7, L, aD, N, aE, h, p, aF, aG, aH, aI float64
	var aJ, aK, f float64
	O = 0
	c = base.I64_reinterpret_f64(l1)
	Y = 52
	P = 2047
	Q = base.I32_wrap_i64(int64(uint64(c)>>(uint(Y)%64))) & P
	R = Q - 1086
	d = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(d) >> (uint(Y) % 64)))
	if base.B2i32(4294967167 < uint32(R))&base.B2i32(4294965250 <= uint32(q-P)) != 0 {
		o = d
		g = O
		goto d
	}
	Z = 1
	v = c << (uint(Z) % 64)
	if 18437736874454810623 <= uint64(v-Z) {
		goto f
	}
	aa = 1
	if 18437736874454810623 <= uint64(d<<(uint(aa)%64)-aa) {
		goto g
	}
	if d < 0 {
		goto h
	}
	n = d
	V = q
	t = O
i:
	if uint32(R) <= 4294967167 {
		goto j
	}
	if V != 0 {
		o = n
		g = t
		goto d
	}
	o = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 - 234187180623265792
	g = t
d:
	af = -134217728
	ao = base.F64_reinterpret_i64(c & af)
	x = o - 4604531861337669632
	ag = o - x&-4503599627370496
	ap = base.F64_reinterpret_i64((ag + 2147483648) & -4294967296)
	u = base.I32_wrap_i64(int64(uint64(x)>>45)) & 127 << 5
	aq = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	D = base.F64_add(base.F64_mul(ap, aq), float64(-1))
	ar = *(*float64)(unsafe.Add(a, _consts[91]))
	as = base.F64_mul(D, ar)
	at = base.F64_mul(D, as)
	ah = 52
	au = base.F64_convert_i64_s(x >> (uint(ah) % 64))
	aO = *(*float64)(unsafe.Add(a, _consts[92]))
	aP = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	av = base.F64_add(base.F64_mul(au, aO), aP)
	aw = base.F64_mul(aq, base.F64_sub(base.F64_reinterpret_i64(ag), ap))
	e = base.F64_add(D, aw)
	E = base.F64_add(av, e)
	F = base.F64_add(at, E)
	ax = base.F64_mul(ar, e)
	aQ = *(*float64)(unsafe.Add(a, _consts[94]))
	aR = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[95])))
	G = base.F64_mul(e, ax)
	aS = *(*float64)(unsafe.Add(a, _consts[96]))
	aT = *(*float64)(unsafe.Add(a, _consts[97]))
	aU = *(*float64)(unsafe.Add(a, _consts[98]))
	aV = *(*float64)(unsafe.Add(a, _consts[99]))
	aW = *(*float64)(unsafe.Add(a, _consts[100]))
	aX = *(*float64)(unsafe.Add(a, _consts[101]))
	ay = base.F64_add(base.F64_add(base.F64_add(at, base.F64_sub(E, F)), base.F64_add(base.F64_mul(aw, base.F64_add(as, ax)), base.F64_add(base.F64_add(base.F64_mul(au, aQ), aR), base.F64_add(e, base.F64_sub(av, E))))), base.F64_mul(base.F64_mul(e, G), base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(e, aS), aT)), base.F64_add(base.F64_mul(e, aU), aV))), base.F64_add(base.F64_mul(e, aW), aX))))
	H = base.F64_add(F, ay)
	I = base.F64_reinterpret_i64(base.I64_reinterpret_f64(H) & af)
	J = base.F64_mul(ao, I)
	ai = base.I64_reinterpret_f64(J)
	l = base.I32_wrap_i64(int64(uint64(ai)>>(uint(ah)%64))) & 2047
	if uint32(l-969) < 63 {
		W = l
		goto e
	}
	if uint32(l) <= 968 {
		goto k
	}
	if uint32(l) < 1033 {
		W = 0
		goto e
	}
	if ai < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aZ = Fn9768(m, g, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aZ
a:
	m.StepsLeft = b
	return f
f:
	A = float64(1)
	if d == 4607182418800017408 {
		f = A
		goto a
	}
	if v == 0 {
		f = A
		goto a
	}
	w = d << 1
	if base.B2i32(uint64(v) < 18437736874454810625)&base.B2i32(uint64(w) <= 18437736874454810624) == 0 {
		goto m
	}
	if w == 9214364837600034816 {
		f = A
		goto a
	}
	if base.B2i32(c < 0)^base.B2i32(uint64(w) < 9214364837600034816) != 0 {
		goto n
	}
	ak = base.F64_mul(l1, l1)
o:
	m.StepsLeft = b
	return ak
m:
	m.StepsLeft = b
	return base.F64_add(l0, l1)
n:
	ak = float64(0)
	goto o
g:
	B = base.F64_mul(l0, l0)
	if d < 0 {
		goto p
	}
	C = B
q:
	if 0 <= c {
		f = C
		goto a
	}
	m.StepsLeft = b
	return base.F64_div(float64(1), C)
p:
	r = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(r) < 1023 {
		k = 0
		goto b
	}
	if 1075 < uint32(r) {
		k = 2
		goto b
	}
	ab = 1
	ac = ab << (uint(base.I64_extend_i32_u(1075-r)) % 64)
	if (ac-ab)&c != 0 {
		k = 0
		goto b
	}
	if c&ac == 0 {
		goto r
	}
	S = 1
s:
	k = S
b:
	if k == 1 {
		goto t
	}
	al = B
u:
	C = al
	goto q
r:
	S = 2
	goto s
t:
	al = base.F64_neg(B)
	goto u
h:
	s = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(s) < 1023 {
		i = 0
		goto c
	}
	if 1075 < uint32(s) {
		i = 2
		goto c
	}
	ad = 1
	ae = ad << (uint(base.I64_extend_i32_u(1075-s)) % 64)
	if (ae-ad)&c != 0 {
		i = 0
		goto c
	}
	if c&ae == 0 {
		goto v
	}
	T = 1
w:
	i = T
c:
	if i == 0 {
		goto x
	}
	if i == 1 {
		goto y
	}
	U = 0
z:
	n = base.I64_reinterpret_f64(l0) & 9223372036854775807
	V = q & 2047
	t = U
	goto i
v:
	T = 2
	goto w
x:
	am = base.F64_sub(l0, l0)
	m.StepsLeft = b
	return base.F64_div(am, am)
y:
	U = 262144
	goto z
j:
	an = float64(1)
	if n == 4607182418800017408 {
		f = an
		goto a
	}
	if uint32(Q) < 958 {
		f = an
		goto a
	}
	if base.B2i32(c < 0) == base.B2i32(4607182418800017408 < uint64(n)) {
		m.StepsLeft = b - 1
		aN = Fn9768(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aN
	}
	m.StepsLeft = b - 1
	aM = Fn9768(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aM
e:
	a0 = *(*float64)(unsafe.Add(a, _consts[102]))
	aA = *(*float64)(unsafe.Add(a, _consts[103]))
	aB = base.F64_add(base.F64_mul(J, a0), aA)
	aC = base.F64_sub(aB, aA)
	a1 = *(*float64)(unsafe.Add(a, _consts[104]))
	a2 = *(*float64)(unsafe.Add(a, _consts[105]))
	j = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ao), I), base.F64_mul(l1, base.F64_add(base.F64_add(ay, base.F64_sub(F, H)), base.F64_sub(H, I)))), base.F64_add(base.F64_mul(aC, a1), base.F64_add(base.F64_mul(aC, a2), J)))
	K = base.F64_mul(j, j)
	a3 = *(*float64)(unsafe.Add(a, _consts[106]))
	a4 = *(*float64)(unsafe.Add(a, _consts[107]))
	a5 = *(*float64)(unsafe.Add(a, _consts[108]))
	a6 = *(*float64)(unsafe.Add(a, _consts[109]))
	y = base.I64_reinterpret_f64(aB)
	X = base.I32_wrap_i64(y) << 4 & 2032
	a7 = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[110])))
	L = base.F64_add(base.F64_mul(base.F64_mul(K, K), base.F64_add(base.F64_mul(j, a3), a4)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(j, a5), a6)), base.F64_add(a7, j)))
	aL = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[111])))
	z = aL + (y+base.I64_extend_i32_u(g))<<45
	if W == 0 {
		goto A
	}
	aK = base.F64_reinterpret_i64(z)
	f = base.F64_add(base.F64_mul(aK, L), aK)
	goto a
k:
	if g != 0 {
		goto B
	}
	az = float64(1)
C:
	m.StepsLeft = b
	return az
B:
	az = float64(-1)
	goto C
l:
	m.StepsLeft = b - 1
	aY = Fn9768(m, g, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aY
A:
	if y&2147483648 == 0 {
		goto D
	}
	aj = z + 4602678819172646912
	N = base.F64_reinterpret_i64(aj)
	aE = base.F64_mul(N, L)
	h = base.F64_add(aE, N)
	if base.F64_lt(base.F64_abs(h), float64(1)) != 0 {
		goto E
	}
	aI = h
F:
	aJ = base.F64_mul(aI, float64(2.2250738585072014e-308))
G:
	m.StepsLeft = b
	return aJ
D:
	aD = base.F64_reinterpret_i64(z - 4544132024016830464)
	aJ = base.F64_mul(base.F64_add(base.F64_mul(aD, L), aD), float64(5.486124068793689e+303))
	goto G
E:
	if base.F64_lt(h, float64(0)) != 0 {
		goto H
	}
	p = float64(1)
I:
	aF = base.F64_add(h, p)
	aG = base.F64_sub(base.F64_add(aF, base.F64_add(base.F64_add(aE, base.F64_sub(N, h)), base.F64_add(h, base.F64_sub(p, aF)))), p)
	if base.F64_eq(aG, float64(0)) != 0 {
		goto J
	}
	aH = aG
K:
	aI = aH
	goto F
H:
	p = float64(-1)
	goto I
J:
	aH = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto K
}
