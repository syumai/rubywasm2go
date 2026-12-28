package p74

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p64"
	"math"
	"unsafe"
)

func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6954(m, S, ci, cj)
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
	Fn2388(m, e, 16795689)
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
	jC = Fn1650(m, e)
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
	jD = Fn4468(m, e)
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
	Fn2388(m, e, 16795689)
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
	et = Fn4447(m, e, cr, 16795689, 3505)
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
	af = 16878822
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
	e1 = Fn7081(m)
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
	e5 = Fn7181(m, ay)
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
	fa = Fn2352(m, 0, az, aA, af, X)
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
	fg = Fn7065(m, a6, a7, cD, a8)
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
	fO = Fn8059(m, cI, 1000000000, bg)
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
	Fn8105(m, c+48, c+52, cJ, c+56)
	a = m.M
	b = m.StepsLeft
	jI = int64(*(*int32)(unsafe.Add(a, uint32(bi)+36)))
	m.StepsLeft = b - 1
	f3 = Fn8104(m, dr+jI, bi)
	a = m.M
	b = m.StepsLeft
	if cJ <= f3 {
		bj = bi
		goto bM
	}
	goto bL
X:
	m.StepsLeft = b - 1
	Fn344(m, ah, float64(-1), aH, ai)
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
	aI = 17163796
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
	gC = Fn2826(m, bo, bl, bm, aI)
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
	Fn2819(m, d, O)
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
	if aJ == 17163796 {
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
	Fn2371(m, am, 17163796)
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
	Fn349(m, aK, g)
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
	aM = 16859712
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
	hG = 18818292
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
	bH = 16976656
cq:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	bI = bH
	goto ch
cp:
	bH = an
	goto cq
ci:
	m.StepsLeft = b - 1
	Fn2365(m, 16922360, ao)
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
	hN = Fn2444(m, ap, bJ)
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
	Fn2474(m, bL)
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
	aO = 16859545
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
	iN = 18818292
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
	bX = 16976656
cR:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bX
	bY = bX
	goto cI
cQ:
	bX = aq
	goto cR
cJ:
	m.StepsLeft = b - 1
	Fn2365(m, 16922360, ar)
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
	iU = Fn2444(m, as, bZ)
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
	Fn2474(m, b1)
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
	Fn2372(m, at, 16855314)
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
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	b1 = Fn6978(m, l, 60, aK, Z)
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
	au = 18623912
ac:
	c9 = *(*float64)(unsafe.Add(a, uint32(au)))
	aa = au
	C = c9
	goto d
ab:
	au = 18623904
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
	Fn367(m, c, g, ax, f, G, r)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn361(m, cj, f, s+4, q, x)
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
	Fn361(m, n+cf+1, f, s+4, q, x)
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
	ce = Fn382(m, c, g, aw^31, f, s+12, s+8, G, r)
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
	Fn348(m, ab, o, E)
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
	cw = Fn6978(m, h, I, a3, i)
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
	Fn344(m, l, ar, ah, p)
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
	Fn344(m, l, D, aj, p)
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
func Fn716(m *base.Module, l0 int32) int32 {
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
	v = 17181016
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
	by = Fn2826(m, O, K, L, v)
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
	e = Fn8209(m, 16384)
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
	d = Fn8209(m, 32770)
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
	f = Fn8209(m, 64)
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
	j = Fn8209(m, 896)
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
	y = Fn8209(m, 64)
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
	z = Fn8209(m, 128)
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
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16849704
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(k))) = 16816251
	T = k
	goto ae
af:
	m.StepsLeft = c - 1
	cs = Fn8169(m, 18622928, 16974679, T)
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
	Fn8210(m, B)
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
	Fn8210(m, Y)
	a = m.M
	c = m.StepsLeft
	goto c
ak:
	m.StepsLeft = c - 1
	Fn8210(m, s)
	a = m.M
	c = m.StepsLeft
	goto al
am:
	m.StepsLeft = c - 1
	Fn8210(m, r)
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
	Fn8210(m, az)
	a = m.M
	c = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn8210(m, aA)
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16866777
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(l))) = 16816251
	aa = l
	goto aK
aL:
	m.StepsLeft = c - 1
	dt = Fn8169(m, 18622928, 16974679, aa)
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
	Fn8100(m, 16816251, 16886452, 538, 16790941)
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
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4557(m, b, 16974542, U)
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
	dc = Fn5900(m, aO, aN, Y)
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
	Fn2893(m, dq)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn2893(m, Z)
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
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	if bN != 0 {
		aW = bN + 18626971
		goto g
	}
aM:
	bO = 18627172
	if x < 128 {
		aW = bO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	dK = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = dK
	aV = bO
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn2345(m, aU, 16883509, F)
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
	d3 = Fn6978(m, ab, aa, bR, e)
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
	d8 = Fn2827(m, bT, 16)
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
	eb = Fn2827(m, a0, a0)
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
	aj = 16847398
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
	eD = Fn5802(m, aj, N)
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
	eH = *(*int32)(unsafe.Add(a, _consts[10]))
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
	eK = Fn6292(m, 16814462, 13)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = a5
	goto bb
a3:
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	goto a4
a5:
	b4 = 1
	m.StepsLeft = c - 1
	eP = Fn6978(m, am, a6, b4, O)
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
	fo = Fn2965(m, ao, bf, bg, b7)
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
func Fn1295(m *base.Module, l0 int32) int32 {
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
	if ao == 17887312 {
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
	Fn2371(m, A, 17887312)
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
	Fn2372(m, e, 16861593)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[11]))
	V = cJ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16834585, 0)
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
	cO = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = cO
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, ar, 16798448, 0)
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
	dq = *(*int32)(unsafe.Add(a, _consts[13]))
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
		dH = *(*int32)(unsafe.Add(a, _consts[14]))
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
	dJ = Fn1604(m, ac, 2, bo)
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
	Fn6564(m, N, O, B)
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
	Fn6565(m, ad, ae, af)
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
	ag = 18008752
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
	eu = Fn2826(m, aI, aF, aG, ag)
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
	Fn2819(m, o, C)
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
	eU = *(*int32)(unsafe.Add(a, _consts[15]))
	ak = eU
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16865689, 0)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[15]))
	aS = eZ
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, aS, 16865689, 0)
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
func Fn1327(m *base.Module, l0 int32) int32 {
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
	if bL == 17887312 {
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
	Fn2371(m, aa, 17887312)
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
	Fn2372(m, w, 16861593)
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
	fH = *(*int32)(unsafe.Add(a, _consts[11]))
	aR = fH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2345(m, aR, 16834585, 0)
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
	fM = *(*int32)(unsafe.Add(a, _consts[12]))
	bO = fM
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, bO, 16798448, 0)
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
	Fn1361(m, c, 2)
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
	Fn1371(m, c, dh)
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
	gC = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	gD = Fn1915(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = gD
	b5 = gC
	goto bd
be:
	m.StepsLeft = b - 1
	gF = Fn5906(m, b5, a7, b2, b4)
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
	g0 = Fn6695(m, ae, P, bb, Q, R, 393216)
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
	hk = Fn6704(m, bd)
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
	Fn2474(m, be)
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
	hD = Fn1373(m, c, bf, 2)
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
	iX = *(*int32)(unsafe.Add(a, uint32((iW^bp)&255<<2)+uint32(_consts[17])))
	cj = iX ^ int32(uint32(bp)>>8)
	if L == 1 {
		N = cj
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ez = 2
	iZ = *(*int32)(unsafe.Add(a, uint32((iY^cj)&255<<(uint(ez)%32))+uint32(_consts[17])))
	ck = iZ ^ int32(uint32(cj)>>8)
	if L == ez {
		N = ck
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	i1 = *(*int32)(unsafe.Add(a, uint32((i0^ck)&255<<2)+uint32(_consts[17])))
	cl = i1 ^ int32(uint32(ck)>>8)
	if L == 3 {
		N = cl
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	i3 = *(*int32)(unsafe.Add(a, uint32((i2^cl)&255<<2)+uint32(_consts[17])))
	cm = i3 ^ int32(uint32(cl)>>8)
	if L == 4 {
		N = cm
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	i5 = *(*int32)(unsafe.Add(a, uint32((i4^cm)&255<<2)+uint32(_consts[17])))
	cn = i5 ^ int32(uint32(cm)>>8)
	if L == 5 {
		N = cn
		goto b
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	i7 = *(*int32)(unsafe.Add(a, uint32((i6^cn)&255<<2)+uint32(_consts[17])))
	co = i7 ^ int32(uint32(cn)>>8)
	if L == 6 {
		N = co
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	i9 = *(*int32)(unsafe.Add(a, uint32((i8^co)&255<<2)+uint32(_consts[17])))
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
	hK = *(*int32)(unsafe.Add(a, uint32((hJ^bi)&255<<2)+uint32(_consts[17])))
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
	hM = *(*int32)(unsafe.Add(a, uint32((hL^ca)&255<<(uint(cb)%32))+uint32(_consts[17])))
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
	hO = *(*int32)(unsafe.Add(a, uint32((hN^cc)&255<<2)+uint32(_consts[17])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32((hP^cd)&255<<2)+uint32(_consts[17])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(av)%32))&g)+uint32(_consts[18])))
	aw = 14
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	ax = 6
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	ay = 255
	az = 2
	hV = *(*int32)(unsafe.Add(a, uint32(bj&ay<<(uint(az)%32))+uint32(_consts[21])))
	dS = hS ^ (hT ^ (hU ^ hV))
	hW = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bk = hW ^ dQ
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(av)%32))&g)+uint32(_consts[18])))
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	hZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bk&ay<<(uint(az)%32))+uint32(_consts[21])))
	dT = hX ^ (hY ^ (hZ ^ h0))
	h1 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bl = h1 ^ dP
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(av)%32))&g)+uint32(_consts[18])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	h4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bl&ay<<(uint(az)%32))+uint32(_consts[21])))
	dU = h2 ^ (h3 ^ (h4 ^ h5))
	h6 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bm = h6 ^ dN
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(av)%32))&g)+uint32(_consts[18])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	ia = *(*int32)(unsafe.Add(a, uint32(bm&ay<<(uint(az)%32))+uint32(_consts[21])))
	dV = h7 ^ (h8 ^ (h9 ^ ia))
	ib = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bn = ib ^ dO
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(av)%32))&g)+uint32(_consts[18])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	ig = *(*int32)(unsafe.Add(a, uint32(bn&ay<<(uint(az)%32))+uint32(_consts[21])))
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
	im = *(*int32)(unsafe.Add(a, uint32(d4&e<<(uint(f)%32))+uint32(_consts[17])))
	d5 = int32(uint32(d4)>>(uint(d)%32)) ^ im
	in = *(*int32)(unsafe.Add(a, uint32(d5&e<<(uint(f)%32))+uint32(_consts[17])))
	d6 = int32(uint32(d5)>>(uint(d)%32)) ^ in
	io = *(*int32)(unsafe.Add(a, uint32(d6&e<<(uint(f)%32))+uint32(_consts[17])))
	d7 = int32(uint32(d6)>>(uint(d)%32)) ^ io
	ip = *(*int32)(unsafe.Add(a, uint32(d7&e<<(uint(f)%32))+uint32(_consts[17])))
	d8 = ik ^ (ip ^ d1) ^ int32(uint32(d7)>>(uint(d)%32))
	iq = *(*int32)(unsafe.Add(a, uint32(d8&e<<(uint(f)%32))+uint32(_consts[17])))
	d9 = int32(uint32(d8)>>(uint(d)%32)) ^ iq
	ir = *(*int32)(unsafe.Add(a, uint32(d9&e<<(uint(f)%32))+uint32(_consts[17])))
	ea = int32(uint32(d9)>>(uint(d)%32)) ^ ir
	is = *(*int32)(unsafe.Add(a, uint32(ea&e<<(uint(f)%32))+uint32(_consts[17])))
	eb = int32(uint32(ea)>>(uint(d)%32)) ^ is
	it = *(*int32)(unsafe.Add(a, uint32(eb&e<<(uint(f)%32))+uint32(_consts[17])))
	ec = ij ^ (it ^ d0) ^ int32(uint32(eb)>>(uint(d)%32))
	iu = *(*int32)(unsafe.Add(a, uint32(ec&e<<(uint(f)%32))+uint32(_consts[17])))
	ed = int32(uint32(ec)>>(uint(d)%32)) ^ iu
	iv = *(*int32)(unsafe.Add(a, uint32(ed&e<<(uint(f)%32))+uint32(_consts[17])))
	ee = int32(uint32(ed)>>(uint(d)%32)) ^ iv
	iw = *(*int32)(unsafe.Add(a, uint32(ee&e<<(uint(f)%32))+uint32(_consts[17])))
	ef = int32(uint32(ee)>>(uint(d)%32)) ^ iw
	ix = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[17])))
	eg = ii ^ (ix ^ d2) ^ int32(uint32(ef)>>(uint(d)%32))
	iy = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[17])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ iy
	iz = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[17])))
	ei = int32(uint32(eh)>>(uint(d)%32)) ^ iz
	iA = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[17])))
	ej = int32(uint32(ei)>>(uint(d)%32)) ^ iA
	iB = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[17])))
	ek = ih ^ (iB ^ d3) ^ int32(uint32(ej)>>(uint(d)%32))
	iC = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[17])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ iC
	iD = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[17])))
	em = int32(uint32(el)>>(uint(d)%32)) ^ iD
	iE = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[17])))
	en = int32(uint32(em)>>(uint(d)%32)) ^ iE
	iF = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[17])))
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
	iH = *(*int32)(unsafe.Add(a, uint32((iG^ch)&J<<(uint(E)%32))+uint32(_consts[17])))
	z = 8
	ep = iH ^ int32(uint32(ch)>>(uint(z)%32))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^ep)&J<<(uint(E)%32))+uint32(_consts[17])))
	eq = int32(uint32(ep)>>(uint(z)%32)) ^ iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y+E))))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^eq)&J<<(uint(E)%32))+uint32(_consts[17])))
	er = int32(uint32(eq)>>(uint(z)%32)) ^ iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^er)&J<<(uint(E)%32))+uint32(_consts[17])))
	es = int32(uint32(er)>>(uint(z)%32)) ^ iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	iP = *(*int32)(unsafe.Add(a, uint32((iO^es)&J<<(uint(E)%32))+uint32(_consts[17])))
	et = int32(uint32(es)>>(uint(z)%32)) ^ iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	iR = *(*int32)(unsafe.Add(a, uint32((iQ^et)&J<<(uint(E)%32))+uint32(_consts[17])))
	eu = int32(uint32(et)>>(uint(z)%32)) ^ iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	iT = *(*int32)(unsafe.Add(a, uint32((iS^eu)&J<<(uint(E)%32))+uint32(_consts[17])))
	ev = int32(uint32(eu)>>(uint(z)%32)) ^ iT
	ew = 7
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(y+ew))))
	iV = *(*int32)(unsafe.Add(a, uint32((iU^ev)&J<<(uint(E)%32))+uint32(_consts[17])))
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
	jc = Fn5882(m, x, bq)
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
	jm = Fn1959(m, aF, br, aE)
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
	jp = Fn1372(m, A, bs, 2)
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
	jP = Fn1949(m, F, bv)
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
	eL = Fn1916(m, aJ)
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
	jV = Fn6706(m, aK, F)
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
	j0 = Fn1949(m, aL, by)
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
	j8 = Fn5910(m, bz, aJ, cC, cB, bA)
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
func Fn1476(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aI, aJ, aK, aL, aM, t, aN, aO, aP, aQ, aR, aS, b, E, ad int32
	var A, h, i, aT, aU, aV, aW, aX, aY, aZ, g, a0, ap, a1, a2, d int32
	var a3, B, a4, ae, af, F, G, a5, aq, a6, ar, a7, a8, H, a9, u int32
	var ba, bb, I, bc, as, bd, be, J, K, at, au, bf, ag, av, aw, bg int32
	var bh, ah, ax, L, ai, r, f, bi, bj, bk, ay, az, N, O, bl, bm int32
	var bn, bo, aA, bp, aB, aC, aj, bq, P, br, j, C, bs, bt, bu, Q int32
	var bv, bw, bx, by, aD, R, bz, bA, bB, v, ak, al, w, bC, bD, bE int32
	var e, bF, bG, S, aE, bH, aF, bI, D, bJ, aG, bK, aH, bL, s, x int32
	var am, an, ao, bM, bN, T, U, V, W, X, bO, Y, Z, aa, ab, ac int32
	var bP, bQ, bR, k, l, n, o, p, q, bS, bT, bU, bV, bW, bX, y int32
	var bY, bZ, b0 int32
	z = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	b = l0
	E = l1
	ad = z
	A = z
	h = z
	i = z
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	g = z
k:
	a0 = m.G1
	ap = 0
	if base.B2i32(a0 == ap)|base.B2i32(g == ap) != 0 {
		goto l
	}
	d = E
m:
	a3 = m.G1
	if a3 != 0 {
		goto n
	}
	B = base.B2i32(b == 0)
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	F = B
	G = A
q:
	a5 = m.G1
	if F != 0 {
		goto r
	}
	aq = 1
s:
	if aq != 0 {
		goto t
	}
u:
	a8 = m.G1
	if a8 != 0 {
		goto v
	}
	H = base.B2i32(b == d)
w:
	a9 = m.G1
	if a9 == 0 {
		goto x
	}
	L = H
	ai = G
	r = h
	f = i
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	N = L
	O = ai
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	aC = N
	aj = O
E:
	bq = m.G1
	if bq != 0 {
		goto F
	}
	P = base.B2i32(f == 0)
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	j = P
	C = aj
I:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	Q = r
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	R = d
M:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	v = R
	ak = j
	al = C
	w = Q
Q:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	e = ak
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
	am = v
	an = al
	ao = w
U:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	T = am
	U = e
	V = an
	W = ao
	X = f
b:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	bR = m.G1
	if bR == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = aN
	E = aS
	ad = aO
	A = aP
	h = aQ
	i = aR
	goto i
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = c
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = aZ
	goto k
l:
	m.StepsLeft = c - 1
	a1 = Fn4447(m, E, 7, 16780924, 3361)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = E
		l = ad
		n = A
		o = h
		p = i
		q = 0
		goto a
	}
	d = a1
	goto m
n:
	B = ad
	goto o
p:
	if B != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	if b&3 != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = ae & 2048
	if af != 0 {
		Y = d
		Z = ae
		aa = af
		ab = h
		ac = i
		goto c
	}
	F = base.B2i32(ae&16415 != 16389)
	G = af
	goto q
r:
	aq = a5
	goto s
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
ac:
	goto u
ab:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	ar = 1
	a7 = m.G1
	if a7 == ar {
		k = d
		l = F
		n = G
		o = h
		p = i
		q = ar
		goto a
	}
	goto ac
v:
	H = F
	goto w
x:
	if H != 0 {
		T = d
		U = H
		V = G
		W = h
		X = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&12288 == 0 {
		goto ad
	}
	if u&4096 == 0 {
		K = u
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if I == 0 {
		J = u
		goto d
	}
	if I&3 != 0 {
		J = u
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if bc&8 != 0 {
		J = u
		goto d
	}
	as = I + 16
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bd - 1
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	J = be
d:
	K = J & -4097
f:
	at = 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-4169729 | at
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au&at != 0 {
		goto ae
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = bf
af:
	if K&31 == 26 {
		ah = 0
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aw = 66584576
	if av&aw != aw {
		goto ag
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+16))))
	ah = bh - 12
g:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	L = base.B2i32(int32(uint32(ah)>>2) < ag)
	ai = ag
	r = ax
	f = ax & 8192
	goto y
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(b+20)))
	m.StepsLeft = c - 1
	Fn2967(m, ba)
	a = m.M
	c = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	K = bb
	goto f
ae:
	ag = int32(uint32(au)>>15) & 127
	goto af
ag:
	ah = int32(uint32(av)>>17) & 508
	goto g
z:
	if L != 0 {
		aC = L
		aj = ai
		goto E
	}
	if f != 0 {
		goto ah
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ay = bj
	az = bk
ai:
	N = az
	O = ay
	goto A
ah:
	ay = int32(uint32(r)>>15) & 127
	az = d + 12
	goto ai
B:
	m.StepsLeft = c - 1
	Fn1418(m, b, 0, O, N, b)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		k = d
		l = N
		n = O
		o = r
		p = f
		q = 2
		goto a
	}
	goto C
D:
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&8192 != 0 {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aB = bp
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = bo&-4161537 | aB<<15
	m.StepsLeft = c
	return b
aj:
	aB = int32(uint32(aA)>>15) & 127
	goto ak
F:
	P = aC
	goto G
H:
	if P != 0 {
		v = d
		ak = P
		al = aj
		w = r
		goto Q
	}
	j = int32(uint32(r)>>15) & 127
	C = b + 20
	goto I
J:
	m.StepsLeft = c - 1
	bt = Fn2889(m, j, 4)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = d
		l = j
		n = C
		o = r
		p = f
		q = 3
		goto a
	}
	Q = bt
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw & -4169729
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bx&32 != 0 {
		goto al
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aD = by
am:
	R = aD
	goto M
al:
	aD = d + 12
	goto am
N:
	m.StepsLeft = c - 1
	Fn1418(m, b, 0, j, R, b)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = R
		l = j
		n = C
		o = Q
		p = f
		q = 4
		goto a
	}
	goto O
P:
	m.StepsLeft = c
	return b
R:
	m.StepsLeft = c - 1
	bD = Fn1434(m, v)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = v
		l = ak
		n = al
		o = w
		p = f
		q = 5
		goto a
	}
	e = bD
	goto S
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bG & -4169729
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aE = 20
	bH = *(*int32)(unsafe.Add(a, uint32(v+aE)))
	*(*int32)(unsafe.Add(a, uint32(b+aE))) = bH
	aF = 12
	bI = *(*int32)(unsafe.Add(a, uint32(v+aF)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = bI
	D = e & 3
	if e == 0 {
		s = S
		x = w
		goto e
	}
	if D != 0 {
		s = S
		x = w
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bJ&8 != 0 {
		s = S
		x = w
		goto e
	}
	aG = e + 16
	bK = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bK + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	s = bL
	x = aH
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 4096
	if e == 0 {
		T = D
		U = e
		V = s
		W = x
		X = f
		goto b
	}
	if D != 0 {
		T = D
		U = e
		V = s
		W = x
		X = f
		goto b
	}
	am = D
	an = s
	ao = x
	goto U
V:
	m.StepsLeft = c - 1
	Fn2819(m, b, e)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		k = am
		l = e
		n = an
		o = ao
		p = f
		q = 6
		goto a
	}
	goto W
X:
	m.StepsLeft = c
	return b
Y:
	m.StepsLeft = c - 1
	Fn2455(m, b)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c8, c9, da, db, dc, e, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, c, al, bg, bh, bi, bj, bk, bl, bm, bn, z, do, dp, dq int32
	var dr, ds, dt, du, p, dv, bW, dw, dx, d, dy, bo, bX, dz, bp, bY int32
	var bq, q, am, an, br, dA, bs, bZ, dB, ao, dC, ap, aq, ar, r, as int32
	var dD, b0, b1, b2, s, b3, A, at, b4, b5, au, b6, k, b7, dE, dF int32
	var dG, b8, b9, dH, ca, cb, cc, cd, B, j, ce, av, cf, dI, C, cg int32
	var dJ, dK, ch, ci, cj, dL, ck, cl, dM, aw, ax, ay, az, dN, dO, cm int32
	var dP, aA, dQ, cn, bt, dR, bu, bv, aB, aC, aD, D, aE, E, F, dS int32
	var dT, aF, dU, aG, dV, G, co, dW, cp, cq, l, bw, aH, bx, aI, by int32
	var dX, bz, dY, dZ, d0, d1, d2, bA, d3, d4, d5, bB, cr, bC, d6, d7 int32
	var d8, d9, ea, eb, ec, bD, ed, ee, aJ, ef, cs, eg, eh, H, ei, ct int32
	var ej, ek, cu, bE, el, em, cv, en, eo, cw, cx, cy, ep, eq, er, es int32
	var et, eu, bF, ev, ew, ex, cz, ey, t, ez, cA, aK, I, n, cB, aL int32
	var J, cC, o, eA, cD, bG, K, eB, cE, eC, eD, cF, cG, cH, cI, cJ int32
	var L, aM, N, cK, aN, cL, eE, bH, eF, eG, cM, eH, aO, aP, aQ, aR int32
	var eI, aS, eJ, eK, eL, eM, eN, aT, eO, eP, eQ, eR, f, bI, O, cN int32
	var eS, eT, eU, eV, eW, eX, eY, aU, eZ, u, e0, e1, cO, cP, cQ, P int32
	var Q, e2, bJ, cR, e3, cS, e4, e5, e6, cT, e7, cU, aV, e8, e9, cV int32
	var fa, bK, fb, R, aW, aX, fc, fd, fe, bL, bM, bN, bO, ff, fg, fh int32
	var fi, fj, fk, aY, fl, fm, fn, cW, fo, aZ, fp, cX, bP, fq, a0, a1 int32
	var S, a2, a3, a4, fr, fs, a5, ft, a6, fu, fv, fw, fx, fy, T, fz int32
	var fA, fB, fC, fD, i, v, U, cY, V, fE, fF, fG, fH, fI, fJ, fK int32
	var W, fL, w, fM, fN, cZ, c0, bQ, x, y, fO, a7, bR, bS, fP, c1 int32
	var fQ, fR, c2, fS, c3, fT, c4, a8, fU, fV, c5, fW, X, fX, fY, fZ int32
	var f0, a9, ba, bb, f1, f2, f3, bc, bd, be, bf, f4, f5, f6, f7, f8 int32
	var f9, Y, ga, gb, gc, c6, gd, bT, ge, bU, gf, c7, bV, gg, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, gh, gi, gj, gk, gl, gm int32
	var g, gn, gp, gq int32
	_ = em
	h = 0
	c8 = m.G1
	if c8 == 2 {
		goto s
	}
	c = l0
	al = l1
	bg = h
	bh = h
	bi = h
	bj = h
	bk = h
	bl = h
	bm = h
	bn = h
	z = h
t:
	do = m.G1
	if do == 2 {
		goto u
	}
	p = h
v:
	dv = m.G1
	bW = 0
	if base.B2i32(dv == bW)|base.B2i32(p == bW) != 0 {
		goto w
	}
	d = bj
x:
	dy = m.G1
	if dy == 0 {
		goto y
	}
	bq = al
	q = bg
	am = bh
	an = bi
	br = bk
z:
	dA = m.G1
	if dA == 0 {
		goto A
	}
	ap = bq
	aq = br
	ar = bl
	r = bm
	as = bn
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	b2 = ap
	s = an
	b3 = ar
	A = as
	at = z
D:
	b4 = b2
	b5 = q
	au = am
	b6 = aq
	k = b3
	b7 = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto F
	}
	cb = b4
	cc = b5
	cd = au
	B = b6
G:
	j = cb
	ce = cc
	av = cd
	cf = b7
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto I
	}
	aw = j
	ax = ce
	ay = av
	az = cf
J:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(p == 1) != 0 {
		goto K
	}
	aA = ax
L:
	dQ = m.G1
	if dQ == 0 {
		goto M
	}
	bt = aA
N:
	dR = m.G1
	if dR == 0 {
		bU = bt
		goto g
	}
	bu = aw
	bv = bt
	aB = ay
	aC = s
	aD = B
	D = k
	aE = az
	E = A
	F = at
h:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	l = c
	bw = bu
	aH = bv
	bx = aB
	aI = aC
	by = aD
P:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(p == 2) != 0 {
		goto Q
	}
	t = bw
R:
	ez = m.G1
	if ez == 0 {
		goto S
	}
	cA = t
	aK = D
	I = aE
T:
	n = cA
	cB = aH
	aL = bx
	J = aI
	cC = d
	o = by
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = m.G1
	if eA == 0 {
		goto V
	}
	bG = cB
	K = cC
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
	cH = n
	cI = bG
	cJ = aL
	L = J
	aM = o
Y:
	N = cH
	cK = cI
	aN = cJ
	cL = K
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto aa
	}
	aO = N
	aP = cK
	aQ = aN
	aR = cL
ab:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(p == 3) != 0 {
		goto ac
	}
	aZ = aP
ad:
	fp = m.G1
	if fp == 0 {
		goto ae
	}
	bP = aZ
af:
	fq = m.G1
	if fq == 0 {
		bU = bP
		goto g
	}
	a0 = aO
	a1 = bP
	S = aQ
	a2 = L
	a3 = aR
	a4 = aM
i:
	fr = m.G1
	if fr == 0 {
		goto ag
	}
	a5 = a1
ah:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(p == 4) != 0 {
		goto ai
	}
	bT = a5
aj:
	ge = m.G1
	if ge == 0 {
		goto ak
	}
	bU = bT
g:
	gf = m.G1
	if gf != 0 {
		goto al
	}
	c7 = 6
am:
	bV = c7
j:
	gg = m.G1
	if gg == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 44
	dc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = dd
	al = dn
	bg = de
	bh = df
	bi = dg
	bj = dh
	bk = di
	bl = dj
	bm = dk
	bn = dl
	z = dm
	goto t
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ak
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aj
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 44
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
	p = du
	goto v
w:
	m.StepsLeft = b - 1
	dw = Fn4447(m, al, 7, 16780924, 3361)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		Z = c
		aa = al
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		af = bk
		ag = bl
		ah = bm
		ai = bn
		aj = z
		ak = 0
		goto a
	}
	d = dw
	goto x
y:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = bo & 8192
	if bX != 0 {
		goto ao
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bp = dz
ap:
	bY = 0
	bq = bp
	q = bY
	am = bo
	an = bX
	br = base.B2i32(bp == bY)
	goto z
ao:
	bp = int32(uint32(bo)>>15) & 127
	goto ap
A:
	if br != 0 {
		bV = q
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = bs & 8192
	if bZ != 0 {
		goto aq
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ao = dB
ar:
	dC = base.B2i32(ao == 0)
	if ao == 0 {
		bV = q
		goto j
	}
	ap = base.B2i32(16 < bq)
	aq = bs
	ar = bZ
	r = ao
	as = dC
	goto B
aq:
	ao = int32(uint32(bs)>>15) & 127
	goto ar
C:
	if ap != 0 {
		bu = ap
		bv = q
		aB = am
		aC = an
		aD = aq
		D = ar
		aE = r
		E = as
		F = z
		goto h
	}
	b0 = base.B2i32(16 < r)
	if 16 < r {
		bu = b0
		bv = q
		aB = am
		aC = an
		aD = aq
		D = ar
		aE = r
		E = as
		F = z
		goto h
	}
	b1 = 12
	b2 = b0
	s = d + b1
	b3 = 0
	A = c + b1
	at = c + 20
	goto D
F:
	if au&8192 == 0 {
		goto as
	}
	if k < int32(uint32(au)>>15)&127 {
		b8 = A
		goto k
	}
	m.StepsLeft = b
	return 0
k:
	b9 = k << 2
	dH = *(*int32)(unsafe.Add(a, uint32(b8+b9)))
	ca = 0
	cb = ca
	cc = b9
	cd = ca
	B = dH
	goto G
at:
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	b8 = dG
	goto k
as:
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if k < dF {
		goto at
	}
	m.StepsLeft = b
	return 0
I:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 == 0 {
		goto au
	}
	ch = base.B2i32(uint32(j) < uint32(int32(uint32(C)>>15)&127))
	if uint32(j) < uint32(int32(uint32(C)>>15)&127) {
		ck = s
		cl = ch
		goto l
	}
	ci = s
	cj = ch
av:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = j
	b5 = ci
	au = dL
	b6 = B
	k = k + 1
	b7 = cj
	goto E
l:
	dM = *(*int32)(unsafe.Add(a, uint32(ck+av)))
	aw = j + 1
	ax = dM
	ay = av + 4
	az = cl
	goto J
au:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	dJ = base.B2i32(cg <= j)
	if cg <= j {
		ci = dJ
		cj = C
		goto av
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ck = dK
	cl = C
	goto l
K:
	m.StepsLeft = b - 1
	dO = Fn1489(m, B, ax)
	a = m.M
	b = m.StepsLeft
	cm = 1
	dP = m.G1
	if dP == cm {
		Z = c
		aa = aw
		ab = ax
		ac = ay
		ad = s
		ae = d
		af = B
		ag = k
		ah = az
		ai = A
		aj = at
		ak = cm
		goto a
	}
	aA = dO
	goto L
M:
	cn = base.B2i32(aA == 0)
	if aA == 0 {
		j = aw
		ce = cn
		av = ay
		cf = az
		goto H
	}
	bt = cn
	goto N
O:
	if aC != 0 {
		goto aw
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = dT
ax:
	if D != 0 {
		goto ay
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aG = dU
az:
	dV = base.B2i32(aG < aF)
	if aG < aF {
		goto aA
	}
	G = c
aB:
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if co&8192 != 0 {
		goto aC
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G+12)))
	cp = dW
aD:
	if aG < aF {
		goto aE
	}
	cq = d
aF:
	l = cq
	bw = dV
	aH = cp
	bx = 0
	aI = G
	by = G + 12
	goto P
aw:
	aF = int32(uint32(aB)>>15) & 127
	goto ax
ay:
	aG = int32(uint32(aD)>>15) & 127
	goto az
aA:
	G = d
	goto aB
aC:
	cp = int32(uint32(co)>>15) & 127
	goto aD
aE:
	cq = c
	goto aF
Q:
	bz = 0
	dY = m.G1
	if dY == 2 {
		goto aG
	}
	bB = aH
	cr = bz
	bC = bz
aH:
	d6 = m.G1
	if d6 == 2 {
		goto aI
	}
	bD = bz
aJ:
	ed = m.G1
	if ed == 0 {
		goto aK
	}
	aJ = cr
aL:
	ef = m.G1
	cs = 0
	if base.B2i32(ef == cs)|base.B2i32(bD == cs) != 0 {
		goto aM
	}
	H = aJ
aN:
	ei = m.G1
	if ei == 0 {
		goto aO
	}
	bE = bC
aP:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(bD == 1) != 0 {
		goto aQ
	}
aR:
	eo = m.G1
	if eo == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ey = m.G1
	if ey == 1 {
		Z = l
		aa = bw
		ab = aH
		ac = bx
		ad = aI
		ae = d
		af = by
		ag = D
		ah = aE
		ai = E
		aj = F
		ak = 2
		goto a
	}
	t = cz
	goto R
aG:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = d3
	cr = d5
	bC = d4
	goto aH
n:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cy
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cx
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	cz = 0
	goto m
aI:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bD = ec
	goto aJ
aK:
	ee = *(*int32)(unsafe.Add(a, _consts[22]))
	aJ = ee
	goto aL
aM:
	m.StepsLeft = b - 1
	eg = Fn2825(m, aJ, 24, 18004156)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		cw = aJ
		cx = bC
		cy = 0
		goto n
	}
	H = eg
	goto aN
aO:
	ct = H + 20
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if ej&1 != 0 {
		goto aT
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = ek
aU:
	bE = cu
	goto aP
aT:
	cu = ct
	goto aU
aQ:
	m.StepsLeft = b - 1
	em = Fn5846(m, bE, 18004228, bB)
	a = m.M
	b = m.StepsLeft
	cv = 1
	en = m.G1
	if en == cv {
		cw = H
		cx = bE
		cy = cv
		goto n
	}
	goto aR
aS:
	cz = H
	goto m
S:
	if t == 0 {
		goto o
	}
	if t&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 0
o:
	cA = 0
	aK = aI + 20
	I = t
	goto T
V:
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = cD & 8192
	K = cD
	goto W
X:
	if bG == 0 {
		goto aV
	}
	if uint32(n) < uint32(int32(uint32(K)>>15)&127) {
		a0 = n
		a1 = o
		S = aL
		a2 = J
		a3 = K
		a4 = o
		goto i
	}
	cF = o
aW:
	cG = 0
	cH = cG
	cI = cF
	cJ = cG
	L = l + 12
	aM = l + 20
	goto Y
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	eC = base.B2i32(cE <= n)
	if cE <= n {
		cF = eC
		goto aW
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aK)))
	a0 = n
	a1 = eD
	S = aL
	a2 = J
	a3 = K
	a4 = o
	goto i
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH&8192 == 0 {
		goto aX
	}
	if uint32(N) < uint32(int32(uint32(bH)>>15)&127) {
		cM = L
		goto p
	}
	m.StepsLeft = b
	return 0
p:
	eH = *(*int32)(unsafe.Add(a, uint32(cM+aN)))
	aO = N + 1
	aP = eH
	aQ = aN + 4
	aR = bH
	goto ab
aY:
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	cM = eG
	goto p
aX:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if N < eF {
		goto aY
	}
	m.StepsLeft = b
	return 0
ac:
	aS = 0
	eJ = m.G1
	if eJ == 2 {
		goto aZ
	}
	f = I
	bI = aP
	O = aS
	cN = aS
a0:
	eS = m.G1
	if eS == 2 {
		goto a1
	}
	aU = aS
a2:
	eZ = m.G1
	if eZ != 0 {
		goto a3
	}
	u = base.B2i32(f == 0)
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	cQ = aS
	P = O
	Q = u
a6:
	e2 = m.G1
	if e2 == 0 {
		goto a7
	}
a8:
	e3 = m.G1
	cS = 0
	if base.B2i32(e3 == cS)|base.B2i32(aU == cS) != 0 {
		goto a9
	}
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
bc:
	e6 = m.G1
	if e6 == 0 {
		goto bd
	}
	aV = f
be:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aU == 1) != 0 {
		goto bf
	}
	bK = aV
bg:
	fb = m.G1
	if fb == 0 {
		goto bh
	}
	R = bK
	aW = P
	aX = Q
d:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aU == 2) != 0 {
		goto bi
	}
bj:
	fe = m.G1
	if fe == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fo = m.G1
	if fo == 1 {
		Z = l
		aa = aO
		ab = aP
		ac = aQ
		ad = L
		ae = aR
		af = aM
		ag = aK
		ah = I
		ai = E
		aj = F
		ak = 3
		goto a
	}
	aZ = cW
	goto ad
aZ:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	eP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	f = eO
	bI = eP
	O = eR
	cN = eQ
	goto a0
e:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bO
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	cW = 0
	goto q
a1:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aU = eY
	goto a2
a3:
	u = cN
	goto a4
a5:
	if u != 0 {
		R = f
		aW = O
		aX = u
		goto d
	}
	if f&3 != 0 {
		R = f
		aW = O
		aX = u
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e1&31 != 12 {
		R = f
		aW = O
		aX = u
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cP = cO & -2
	cQ = cP
	P = cO
	Q = cP
	goto a6
a7:
	bJ = cQ
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == 18004156 {
		goto bc
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bJ+52)))
	if cR != 0 {
		bJ = cR
		goto bl
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2371(m, Q, 18004156)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bL = f
		bM = P
		bN = Q
		bO = 0
		goto e
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cT = f + 20
	if P&1 != 0 {
		goto bm
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = e7
bn:
	aV = cU
	goto be
bm:
	cU = cT
	goto bn
bf:
	m.StepsLeft = b - 1
	e9 = Fn5852(m, aV, bI)
	a = m.M
	b = m.StepsLeft
	cV = 1
	fa = m.G1
	if fa == cV {
		bL = aV
		bM = P
		bN = Q
		bO = cV
		goto e
	}
	bK = e9
	goto bg
bh:
	cW = base.B2i32(bK != 0)
	goto q
bi:
	m.StepsLeft = b - 1
	Fn2372(m, R, 16793575)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bL = R
		bM = aW
		bN = aX
		bO = 2
		goto e
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cX = base.B2i32(aZ == 0)
	if aZ == 0 {
		N = aO
		cK = cX
		aN = aQ
		cL = aR
		goto Z
	}
	bP = cX
	goto af
ag:
	fs = *(*int32)(unsafe.Add(a, uint32(a1+S)))
	a5 = fs
	goto ah
ai:
	a6 = 0
	fu = m.G1
	if fu == 2 {
		goto bo
	}
	i = I
	v = a5
	U = a6
	cY = a6
	V = a6
bp:
	fE = m.G1
	if fE == 2 {
		goto bq
	}
	W = a6
br:
	fL = m.G1
	if fL != 0 {
		goto bs
	}
	w = base.B2i32(i == 0)
bt:
	fM = m.G1
	if fM == 0 {
		goto bu
	}
	bQ = U
	x = w
	y = V
bv:
	fO = m.G1
	if fO == 0 {
		goto bw
	}
	bS = bQ
bx:
	fP = m.G1
	c1 = 0
	if base.B2i32(fP == c1)|base.B2i32(W == c1) != 0 {
		goto by
	}
bz:
	fR = m.G1
	if fR == 0 {
		goto bA
	}
	c2 = bS
bB:
	fS = m.G1
	if fS == 0 {
		goto bC
	}
	a8 = c2
bD:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(W == 1) != 0 {
		goto bE
	}
	X = a8
bF:
	fX = m.G1
	if fX == 0 {
		goto bG
	}
bH:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(W == 2) != 0 {
		goto bI
	}
b:
	f0 = m.G1
	if f0 == 0 {
		goto bJ
	}
	a9 = X
	ba = x
	bb = y
f:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(W == 3) != 0 {
		goto bK
	}
bL:
	f3 = m.G1
	if f3 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gd = m.G1
	if gd == 1 {
		Z = l
		aa = a0
		ab = a5
		ac = S
		ad = a2
		ae = a3
		af = a4
		ag = aK
		ah = I
		ai = E
		aj = F
		ak = 4
		goto a
	}
	bT = c6
	goto aj
bo:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 20
	fy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	fA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(T)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i = fz
	v = fD
	U = fA
	cY = fB
	V = fC
	goto bp
c:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bf
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = be
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	c6 = 0
	goto r
bq:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	W = fK
	goto br
bs:
	w = cY
	goto bt
bu:
	if w != 0 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	if i&3 != 0 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(i)))
	if fN&31 != 12 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	c0 = cZ & -2
	bQ = c0
	x = c0
	y = cZ
	goto bv
bw:
	a7 = bQ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 18004156 {
		c2 = a7
		goto bB
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a7+52)))
	if bR != 0 {
		a7 = bR
		goto bN
	}
	bS = bR
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2371(m, x, 18004156)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bc = bS
		bd = x
		be = y
		bf = 0
		goto c
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	c3 = i + 20
	if y&1 != 0 {
		goto bO
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = fT
bP:
	a8 = c4
	goto bD
bO:
	c4 = c3
	goto bP
bE:
	m.StepsLeft = b - 1
	fV = Fn5854(m, a8, v)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fW = m.G1
	if fW == c5 {
		bc = a8
		bd = x
		be = y
		bf = c5
		goto c
	}
	X = fV
	goto bF
bG:
	if X != 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	if v&3 != 0 {
		goto b
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2819(m, i, v)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		bc = X
		bd = x
		be = y
		bf = 2
		goto c
	}
	goto b
bJ:
	c6 = base.B2i32(X == 0)
	goto r
bK:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16793575)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		bc = a9
		bd = ba
		be = bb
		bf = 3
		goto c
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	n = a0 + 1
	cB = bT
	aL = S + 4
	J = a2
	cC = a3
	o = a4
	goto U
al:
	c7 = bU
	goto am
an:
	m.StepsLeft = b
	return bV
}
func Fn1530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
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
	cr = Fn1414(m, af, Z)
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
	cy = Fn5173(m, t, ah, S, aS, aV)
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
	cJ = Fn1429(m, c, v)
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
	Fn1418(m, c, T, v, U, am)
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
	Fn1426(m, c, ad, 2)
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
	cV = Fn4254(m, ao)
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
	c5 = Fn1428(m, c, au)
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
func Fn1539(m *base.Module, l0 int32, l1 int32) int32 {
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
	de = Fn4449(m, w, 5, 16845851, 3377)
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
	dv = Fn1458(m, v, L)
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
	dB = Fn4254(m, t)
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
	dE = *(*int32)(unsafe.Add(a, _consts[23]))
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
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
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
	d5 = Fn2812(m, ab, P, ai, by, aj, aP)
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
	Fn2813(m, x)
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
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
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
	eP = Fn2812(m, ar, ao, ap, bV, aq, aY)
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
	Fn2813(m, y)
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
	fa = Fn2889(m, 0, 4)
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
	ff = *(*int32)(unsafe.Add(a, _consts[23]))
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
	fh = Fn1414(m, aw, e)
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
	Fn1418(m, c, 0, W, az, c)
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
	Fn1418(m, c, Y, Y, aE, c)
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
	Fn1418(m, c, A, aI, aJ, c)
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
	fD = *(*int32)(unsafe.Add(a, _consts[25]))
	aK = fD
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16788640, 0)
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
	fI = *(*int32)(unsafe.Add(a, _consts[25]))
	ba = fI
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2345(m, ba, 16847337, 0)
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
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	f4 = *(*int32)(unsafe.Add(a, _consts[25]))
	aM = f4
	goto aA
aB:
	cX = 0
	m.StepsLeft = b - 1
	Fn2345(m, aM, 16936162, cX)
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
	ga = Fn2811(m, aN, cZ, 32794, 1610612736, cZ, 16)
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
	Fn2821(m)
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
	gf = Fn2944(m, aj)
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
	Fn2967(m, gT)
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
	hb = *(*int32)(unsafe.Add(a, _consts[25]))
	cq = hb
	cr = ba
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2345(m, cq, 16929902, cr)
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
	Fn2365(m, 16871813, o)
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
	hL = *(*int32)(unsafe.Add(a, _consts[25]))
	cG = hL
	cH = bc
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2345(m, cG, 16929902, cH)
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
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(P-aC*bL)<<1)+uint32(_consts[26]))))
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
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N-az*bK)<<1)+uint32(_consts[26]))))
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
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(x-aQ))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[26]))))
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
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(L-bJ*ay))+uint32(_consts[28]))))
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
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O-aB*aA))+uint32(_consts[28]))))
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(ad-aV))) = uint8(aX)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[26]))))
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
	cE = *(*int32)(unsafe.Add(a, _consts[29]))
	cF = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = cF
	aj = cE
	goto ah
ai:
	m.StepsLeft = b - 1
	cH = Fn5881(m, ai, F, ah, aj)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[25]))
	I = c1
	goto y
z:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16820102, 0)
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
func Fn1789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, _consts[30]))
	H = bI
	I = at
	goto X
Y:
	if H == 0 {
		goto ae
	}
	bK = *(*int32)(unsafe.Add(a, _consts[31]))
	if bK == 0 {
		Y = H
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = au
	J = au
	goto Z
ae:
	Y = 18637072
	goto f
aa:
	m.StepsLeft = b - 1
	bM = Fn7216(m, J)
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
	b2 = Fn1743(m, e, f)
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
	co = Fn7023(m, L, aG)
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
	Fn7032(m, e, g, D, w)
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
	Fn2369(m, 16886517, 1026, 16856420, 16922848)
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
	Fn2967(m, y)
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
	Fn7045(m, c)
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
	Fn2819(m, c, B)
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
	Fn2819(m, c, Q)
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
	Fn7032(m, e, g, D, j)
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
func Fn2457(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cR, cS, cT, cU, cV, x, cW, cX, cY, cZ, c0, l, y, be, bf int32
	var p, c1, c2, c3, c4, c5, c6, c7, d, c8, c9, bg, da, bh, bi, bj int32
	var bk, db, au, dc, z, e, dd, de, P, df, bl, r, dg, dh, di, dj int32
	var dk, Q, dl, dm, dn, do, s, bm, bn, bo, dp, dq, dr, ds, dt, du int32
	var dv, bp, dw, dx, av, R, dy, dz, bq, br, bs, bt, S, aw, ax, bu int32
	var dA, T, dB, dC, bv, A, U, dD, bw, dE, bx, dF, dG, ay, dH, by int32
	var dI, dJ, dK, bz, az, dL, dM, dN, dO, dP, dQ, dR, V, dS, dT, dU int32
	var bA, dV, B, dW, dX, t, bB, dY, W, dZ, d0, d1, d2, d3, aA, d4 int32
	var d5, d6, X, aB, bC, d7, d8, d9, ea, eb, ec, ed, bD, ee, ef, aC int32
	var eg, bE, bF, eh, ei, bG, ej, ek, el, em, en, eo, ep, aD, eq, er int32
	var es, bH, bI, et, aE, eu, Y, ev, bJ, ew, ex, ey, ez, eA, bK, eB int32
	var eC, C, bL, eD, eE, eF, eG, eH, eI, eJ, bM, eK, eL, aF, eM, bN int32
	var eN, eO, bO, eP, eQ, eR, eS, eT, eU, eV, bP, eW, eX, eY, bQ, eZ int32
	var u, e0, bR, Z, D, e1, aa, e2, bS, e3, e4, e5, e6, e7, ab, e8 int32
	var e9, fa, fb, aG, aH, E, bT, fc, fd, fe, ff, fg, fh, fi, bU, fj int32
	var fk, aI, aJ, fl, bV, fm, fn, bW, fo, fp, fq, fr, fs, ft, fu, ac int32
	var fv, fw, fx, bX, fy, bY, aK, fz, fA, fB, bZ, aL, c, k, fC, fD int32
	var fE, b0, fF, fG, b1, b2, fH, b3, ad, aM, fI, fJ, fK, fL, fM, fN int32
	var b4, fO, fP, ae, aN, fQ, fR, fS, fT, fU, fV, fW, fX, b5, fY, fZ int32
	var b6, f0, f1, f2, f3, f4, f5, f6, b7, f7, f8, f9, b8, ga, n, gb int32
	var af, gc, b9, gd, ge, ca, aO, cb, gf, F, gg, cc, gh, gi, cd, aP int32
	var ce, gj, ag, G, H, gk, gl, gm, gn, cf, aQ, gp, ah, gq, aR, gr int32
	var gs, gt, gu, gv, cg, gw, gx, ai, ch, gy, gz, gA, gB, gC, gD, gE int32
	var ci, gF, cj, q, ck, gG, gH, gI, cl, gJ, gK, aS, gL, cm, gM, gN int32
	var gO, gP, gQ, gR, gS, cn, gT, gU, gV, co, gW, I, gX, cp, cq, aj int32
	var J, gY, gZ, g0, aT, g1, K, aU, g2, cr, g3, g4, aV, g5, aW, g6 int32
	var g7, g8, g9, ha, aX, hb, hc, hd, aY, o, cs, he, hf, hg, hh, hi int32
	var hj, hk, aZ, hl, hm, a0, ct, ak, hn, ho, hp, cu, hq, hr, a1, hs int32
	var al, ht, hu, cv, hv, cw, hw, cx, cy, hx, hy, hz, hA, hB, hC, a2 int32
	var hD, hE, hF, cz, hG, cA, hH, cB, am, L, hI, an, hJ, cC, hK, hL int32
	var hM, hN, hO, ao, hP, hQ, hR, hS, a3, a4, N, cD, hT, hU, hV, hW int32
	var hX, hY, hZ, cE, h0, h1, a5, a6, h2, cF, h3, h4, cG, h5, h6, h7 int32
	var h8, h9, ia, ib, ap, ic, id, ie, cH, ig, cI, a7, ih, ii, ij, cJ int32
	var cK, cL, ik, il, aq, v, im, cM, in, io, ar, ip, iq, as, ir, a8 int32
	var at, is, it, a9, ba, bb, bc, iu, cN, cO, cP, cQ, iv, iw, bd, ix int32
	var iy, iz, f, g, h, i, j, iA, iB, iC, iD, iE, iF, O, iG, iH int32
	var iI int32
	w = 0
	cR = m.G1
	if cR == 2 {
		goto t
	}
	l = l0
	y = w
	be = w
	bf = w
	p = w
u:
	c1 = m.G1
	if c1 == 2 {
		goto v
	}
	d = w
w:
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	z = be
	e = bf
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	P = z
A:
	df = m.G1
	bl = 0
	if base.B2i32(df == bl)|base.B2i32(d == bl) != 0 {
		goto B
	}
	B = P
C:
	dW = m.G1
	dX = m.G1
	if dX != 0 {
		goto D
	}
	t = base.B2i32(B != 2)
E:
	if t != 0 {
		goto F
	}
	bB = 1
G:
	if bB != 0 {
		goto H
	}
	Y = B
I:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	u = Y
K:
	e0 = m.G1
	if e0 == 0 {
		goto L
	}
	Z = t
	D = p
M:
	e1 = m.G1
	if e1 == 0 {
		goto N
	}
	aa = Z
O:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	bY = aa
Q:
	aK = bY
R:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	bZ = aK
T:
	aL = bZ
	c = u
	k = D
U:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
	b0 = aL
W:
	fF = m.G1
	if fF == 0 {
		goto X
	}
	ad = l
	aM = b0
Y:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	n = ad
aa:
	gb = m.G1
	if gb != 0 {
		goto ab
	}
	af = base.B2i32(n == 2)
ac:
	gc = m.G1
	if gc == 0 {
		goto ad
	}
	G = n
	H = af
ae:
	gk = m.G1
	if gk|H == 0 {
		aQ = G >> 1
		goto af
	}
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 7) != 0 {
		goto ag
	}
	cf = G
ah:
	aQ = cf
af:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	ah = aQ
aj:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	I = ah
al:
	gX = m.G1
	if gX == 0 {
		goto am
	}
	cq = H
an:
	aj = I
	J = cq
b:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
	aT = aj
ap:
	g1 = m.G1
	if g1 == 0 {
		cK = aT
		cL = J
		goto aq
	}
	K = aT
	aU = J
ar:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	aV = aU
at:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 11) != 0 {
		goto au
	}
	cA = K
av:
	hH = m.G1
	if hH == 0 {
		goto aw
	}
	am = cA
	L = aV
ax:
	hI = m.G1
	if hI == 0 {
		goto ay
	}
	an = am
az:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
	cI = an
aB:
	a7 = cI
aC:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 13) != 0 {
		goto aD
	}
	cJ = a7
aE:
	cK = cJ
	cL = L
aq:
	ik = m.G1
	if ik == 0 {
		goto aF
	}
	aq = cK
	v = cL
aG:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(d == 14) != 0 {
		goto aH
	}
	ar = aq
aI:
	ip = m.G1
	if ip == 0 {
		goto aJ
	}
	at = ar
aK:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 15) != 0 {
		goto aL
	}
aM:
	a9 = at
	ba = v
	bb = c
	bc = k
c:
	iu = m.G1
	if iu == 0 {
		goto aN
	}
	cN = a9
	cO = ba
	cP = bb
	cQ = bc
aO:
	iv = m.G1
	if iv == 0 {
		goto aP
	}
	bd = cN
aQ:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(d == 16) != 0 {
		goto aR
	}
aS:
	iz = m.G1
	if iz == 0 {
		goto aT
	}
	m.StepsLeft = b
	return
t:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = cW
	y = c0
	be = cX
	bf = cY
	p = cZ
	goto u
a:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = j
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = i
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 20
	m.StepsLeft = b
	return
v:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	d = c7
	goto w
x:
	c9 = m.G0
	bg = c9 - 48
	m.G0 = bg
	da = m.G0
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	if bh != 0 {
		au = bh
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(da-16)+12)) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if bk == bj {
		au = bj
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	au = db
d:
	dc = *(*int32)(unsafe.Add(a, uint32(au+312)))
	z = base.B2i32(dc == 2)
	e = bg
	goto y
z:
	if z != 0 {
		a9 = l
		ba = y
		bb = z
		bc = p
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if de&2 != 0 {
		a9 = l
		ba = y
		bb = z
		bc = p
		goto c
	}
	P = e + 40
	goto A
B:
	r = 0
	dg = m.G1
	if dg == 2 {
		goto aU
	}
	s = P
	bm = r
	bn = r
	bo = r
aV:
	dp = m.G1
	if dp == 2 {
		goto aW
	}
	bp = r
aX:
	dw = m.G1
	if dw == 0 {
		goto aY
	}
	bt = r
	S = bm
	aw = bn
	ax = bo
	bu = r
aZ:
	dA = m.G1
	if dA == 0 {
		goto a0
	}
	A = S
	U = ax
a1:
	dD = m.G1
	if A != 0 {
		goto a2
	}
	bw = 1
a3:
	if bw != 0 {
		goto a4
	}
	by = A
a5:
	dI = m.G1
	if dI == 0 {
		goto a6
	}
	bz = by
a7:
	az = bz
e:
	dL = m.G1
	if dL == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		f = l
		g = y
		h = P
		i = p
		j = 0
		goto a
	}
	B = bA
	goto C
aU:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = dl
	bm = dn
	bn = do
	bo = dm
	goto aV
a9:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	bA = 0
	goto f
aW:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bp = dv
	goto aX
aY:
	dx = m.G0
	av = dx - 16
	m.G0 = av
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = R
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	dz = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bq = 2
	br = dy + dz<<(uint(bq)%32)
	bs = *(*int32)(unsafe.Add(a, uint32(R+8)))
	bt = br
	S = bq
	aw = av
	ax = bs
	bu = base.B2i32(uint32(br) <= uint32(bs))
	goto aZ
a0:
	if bu == 0 {
		goto ba
	}
bb:
	if s == 0 {
		az = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	az = S
	goto e
bc:
	A = base.B2i32(s == 0)
	U = T
	goto a1
ba:
	T = ax
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T+16)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if dC&128 == 0 {
		goto bc
	}
	bv = T + 28
	if uint32(bv) < uint32(bt) {
		T = bv
		goto bd
	}
	goto bb
a2:
	bw = dD
	goto a3
a4:
	dE = m.G1
	bx = 0
	if base.B2i32(dE == bx)|base.B2i32(bp == bx) != 0 {
		goto be
	}
	ay = A
bf:
	dH = m.G1
	if dH == 0 {
		goto bg
	}
bh:
	by = ay
	goto a5
be:
	m.StepsLeft = b - 1
	dF = Fn7396(m, U)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto a9
	}
	ay = dF
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	goto bh
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	dK = Fn4020(m, dJ)
	a = m.M
	b = m.StepsLeft
	bz = dK
	goto a7
a8:
	m.G0 = aw + 16
	bA = az
	goto f
D:
	t = y
	goto E
F:
	bB = dW
	goto G
H:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 1) != 0 {
		goto bi
	}
	aE = B
bj:
	eu = m.G1
	if eu == 0 {
		aL = t
		c = aE
		k = p
		goto U
	}
	Y = aE
	goto I
bi:
	W = 0
	dZ = m.G1
	if dZ == 2 {
		goto bk
	}
	X = W
	aB = W
	bC = W
bl:
	d7 = m.G1
	if d7 == 2 {
		goto bm
	}
	bD = W
bn:
	ee = m.G1
	if ee == 0 {
		goto bo
	}
	aC = bC
bp:
	eg = m.G1
	bE = 0
	if base.B2i32(eg == bE)|base.B2i32(bD == bE) != 0 {
		goto bq
	}
	bG = X
br:
	ej = m.G1
	if ej == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bI = 1
	et = m.G1
	if et == bI {
		f = l
		g = t
		h = B
		i = p
		j = bI
		goto a
	}
	aE = bH
	goto bj
bk:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	X = d4
	aB = d5
	bC = d6
	goto bl
bt:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bF
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = X
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bH = 0
	goto g
bm:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bD = ed
	goto bn
bo:
	ef = *(*int32)(unsafe.Add(a, _consts[16]))
	aC = ef
	goto bp
bq:
	bF = 0
	m.StepsLeft = b - 1
	eh = Fn5906(m, aC, X, aB, bF)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bt
	}
	bG = eh
	goto br
bs:
	bH = bG
	goto g
J:
	bJ = 0
	ew = m.G1
	if ew == 2 {
		goto bu
	}
	C = Y
	bL = bJ
bv:
	eD = m.G1
	if eD == 2 {
		goto bw
	}
	bM = bJ
bx:
	eK = m.G1
	if eK == 0 {
		goto by
	}
	aF = bL
bz:
	eM = m.G1
	bN = 0
	if base.B2i32(eM == bN)|base.B2i32(bM == bN) != 0 {
		goto bA
	}
	bO = C
bB:
	eP = m.G1
	if eP == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eZ = m.G1
	if eZ == 1 {
		f = l
		g = t
		h = Y
		i = p
		j = 2
		goto a
	}
	u = bQ
	goto K
bu:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bK)))
	eC = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	C = eB
	bL = eC
	goto bv
bD:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = C
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aF
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	bQ = 0
	goto h
bw:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bM = eJ
	goto bx
by:
	m.StepsLeft = b - 1
	eL = Fn4410(m, C)
	a = m.M
	b = m.StepsLeft
	aF = eL
	goto bz
bA:
	m.StepsLeft = b - 1
	eN = Fn5911(m, aF, C)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bD
	}
	bO = eN
	goto bB
bC:
	bQ = bO
	goto h
L:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Z = bR
	D = base.B2i32(bR == 0)
	goto M
N:
	if D != 0 {
		aK = Z
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	aa = e + 32
	goto O
P:
	bS = 0
	e3 = m.G1
	if e3 == 2 {
		goto bE
	}
	aG = u
	aH = 16883264
	E = aa
	bT = bS
bF:
	fc = m.G1
	if fc == 2 {
		goto bG
	}
	bU = bS
bH:
	fj = m.G1
	if fj == 0 {
		goto bI
	}
	aJ = bT
bJ:
	fl = m.G1
	bV = 0
	if base.B2i32(fl == bV)|base.B2i32(bU == bV) != 0 {
		goto bK
	}
	bW = E
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fy = m.G1
	if fy == 1 {
		f = l
		g = aa
		h = u
		i = D
		j = 3
		goto a
	}
	bY = bX
	goto Q
bE:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 16
	e7 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aG = e8
	aH = e9
	E = fa
	bT = fb
	goto bF
bN:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = 0
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aJ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	bX = 0
	goto i
bG:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bU = fi
	goto bH
bI:
	fk = m.G0
	aI = fk - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = E
	aJ = aI
	goto bJ
bK:
	m.StepsLeft = b - 1
	fm = Fn5794(m, aG, aH, E)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bN
	}
	bW = fm
	goto bL
bM:
	m.G0 = aJ + 16
	bX = bW
	goto i
S:
	m.StepsLeft = b - 1
	fA = Fn5919(m, u, 16956812, 2)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		f = l
		g = aK
		h = u
		i = D
		j = 4
		goto a
	}
	bZ = fA
	goto T
V:
	m.StepsLeft = b - 1
	fD = Fn5919(m, c, 16856602, 52)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = l
		g = aL
		h = c
		i = k
		j = 5
		goto a
	}
	b0 = fD
	goto W
X:
	fG = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = 12288
	b2 = base.B2i32(fG&b1 != b1)
	if b2 == 0 {
		goto bO
	}
	b3 = l
bP:
	ad = b3
	aM = b2
	goto Y
bO:
	fH = *(*int32)(unsafe.Add(a, uint32(l+20)))
	b3 = fH
	goto bP
Z:
	fJ = m.G1
	if fJ == 2 {
		goto bQ
	}
	ae = ad
	aN = 174
bR:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto bS
	}
	b5 = 0
bT:
	if base.B2i32(fQ == 0)|base.B2i32(b5 == 0) != 0 {
		goto bU
	}
	b6 = ae
bV:
	f0 = m.G1
	if f0 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ga = m.G1
	if ga == 1 {
		f = ad
		g = aM
		h = c
		i = k
		j = 6
		goto a
	}
	n = b8
	goto aa
bQ:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 8
	fN = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(b4)))
	fP = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ae = fO
	aN = fP
	goto bR
bX:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ae
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aN
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 8
	b8 = 0
	goto j
bS:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	b5 = fX
	goto bT
bU:
	m.StepsLeft = b - 1
	fY = Fn6838(m, ae, aN, 2)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bX
	}
	b6 = fY
	goto bV
bW:
	b8 = b6
	goto j
ab:
	af = aM
	goto ac
ad:
	if af != 0 {
		aj = n
		J = af
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b9&8192 != 0 {
		goto bY
	}
	gd = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ge = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ca = gd
	aO = ge
bZ:
	cb = 2
	if aO == 0 {
		F = cb
		goto k
	}
	if aO <= 0 {
		F = cb
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ca+0)))
	F = gf
k:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	gg = base.B2i32(F == 2)
	if F == 2 {
		aj = n
		J = gg
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if cc&8192 != 0 {
		goto b0
	}
	gh = *(*int32)(unsafe.Add(a, uint32(n+20)))
	gi = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cd = gh
	aP = gi
b1:
	ce = 2
	if aP == 0 {
		ag = ce
		goto l
	}
	if aP <= 1 {
		ag = ce
		goto l
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	ag = gj
l:
	G = ag
	H = base.B2i32(ag&1 == 0)
	goto ae
bY:
	ca = n + 12
	aO = int32(uint32(b9)>>15) & 127
	goto bZ
b0:
	cd = n + 12
	aP = int32(uint32(cc)>>15) & 127
	goto b1
ag:
	m.StepsLeft = b - 1
	gm = Fn4254(m, G)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		f = G
		g = H
		h = c
		i = k
		j = 7
		goto a
	}
	cf = gm
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aQ
	ah = e + 44
	goto aj
ak:
	aR = 0
	gr = m.G1
	if gr == 2 {
		goto b2
	}
	ai = ah
	ch = aR
b3:
	gy = m.G1
	if gy == 2 {
		goto b4
	}
	ci = aR
b5:
	gF = m.G1
	if gF == 0 {
		goto b6
	}
	q = ch
	ck = aR
b7:
	gG = m.G1
	if gG == 0 {
		goto b8
	}
b9:
	gI = m.G1
	cl = 0
	if base.B2i32(gI == cl)|base.B2i32(ci == cl) != 0 {
		goto ca
	}
	aS = q
cb:
	gL = m.G1
	if gL == 0 {
		goto cc
	}
cd:
	cm = aS
ce:
	gM = m.G1
	if gM == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gW = m.G1
	if gW == 1 {
		f = ah
		g = H
		h = c
		i = k
		j = 8
		goto a
	}
	I = co
	goto al
b2:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cg)))
	gx = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ai = gw
	ch = gx
	goto b3
cg:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ai
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = q
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 8
	co = 0
	goto m
b4:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ci = gE
	goto b5
b6:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = cj
	ck = base.B2i32(cj == 0)
	goto b7
b8:
	if ck != 0 {
		goto n
	}
	if q&3 != 0 {
		goto n
	}
	gH = *(*int32)(unsafe.Add(a, uint32(q)))
	if gH&31 == 5 {
		cm = q
		goto ce
	}
n:
	goto b9
ca:
	m.StepsLeft = b - 1
	gJ = Fn4447(m, q, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto cg
	}
	aS = gJ
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS
	goto cd
cf:
	co = cm
	goto m
am:
	cp = base.B2i32(I != 2)
	if I != 2 {
		K = I
		aU = cp
		goto ar
	}
	cq = cp
	goto an
ao:
	m.StepsLeft = b - 1
	gZ = Fn5919(m, c, 16974202, 63)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		f = aj
		g = J
		h = c
		i = k
		j = 9
		goto a
	}
	aT = gZ
	goto ap
as:
	cr = 1
	m.StepsLeft = b - 1
	g3 = Fn5919(m, c, 16976653, cr)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == cr {
		f = K
		g = aU
		h = c
		i = k
		j = 10
		goto a
	}
	aV = g3
	goto at
au:
	aW = 0
	g6 = m.G1
	if g6 == 2 {
		goto ch
	}
	aY = c
	o = K
	cs = aW
ci:
	he = m.G1
	if he == 2 {
		goto cj
	}
	aZ = aW
ck:
	hl = m.G1
	if hl == 0 {
		goto cl
	}
	ct = aW
	ak = cs
cm:
	hn = m.G1
	if hn == 0 {
		goto cn
	}
co:
	hp = m.G1
	cu = 0
	if base.B2i32(hp == cu)|base.B2i32(aZ == cu) != 0 {
		goto cp
	}
	a1 = o
cq:
	hs = m.G1
	if hs == 0 {
		goto cr
	}
cs:
	al = a1
ct:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aZ == 1) != 0 {
		goto cu
	}
	cw = al
cv:
	hw = m.G1
	if hw == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hG = m.G1
	if hG == 1 {
		f = K
		g = aV
		h = c
		i = k
		j = 11
		goto a
	}
	cA = cz
	goto av
ch:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(aX)))
	hc = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = hb
	o = hc
	cs = hd
	goto ci
p:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cy
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ak
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 12
	cz = 0
	goto o
cj:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	aZ = hk
	goto ck
cl:
	hm = m.G0
	a0 = hm - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = o
	ct = base.B2i32(o == 0)
	ak = a0
	goto cm
cn:
	if ct != 0 {
		goto q
	}
	if o&3 != 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	if ho&31 == 5 {
		al = o
		goto ct
	}
q:
	goto co
cp:
	m.StepsLeft = b - 1
	hq = Fn4447(m, o, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		cx = o
		cy = 0
		goto p
	}
	a1 = hq
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a1
	goto cs
cu:
	m.StepsLeft = b - 1
	hu = Fn5987(m, aY, al)
	a = m.M
	b = m.StepsLeft
	cv = 1
	hv = m.G1
	if hv == cv {
		cx = al
		cy = cv
		goto p
	}
	cw = hu
	goto cv
cw:
	m.G0 = ak + 16
	cz = cw
	goto o
aw:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	am = cB
	L = base.B2i32(cB == 0)
	goto ax
ay:
	if L != 0 {
		a7 = am
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	an = e + 16
	goto az
aA:
	cC = 0
	hK = m.G1
	if hK == 2 {
		goto cx
	}
	a3 = c
	a4 = 16883264
	N = an
	cD = cC
cy:
	hT = m.G1
	if hT == 2 {
		goto cz
	}
	cE = cC
cA:
	h0 = m.G1
	if h0 == 0 {
		goto cB
	}
	a6 = cD
cC:
	h2 = m.G1
	cF = 0
	if base.B2i32(h2 == cF)|base.B2i32(cE == cF) != 0 {
		goto cD
	}
	cG = N
cE:
	h5 = m.G1
	if h5 == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ig = m.G1
	if ig == 1 {
		f = an
		g = L
		h = c
		i = k
		j = 12
		goto a
	}
	cI = cH
	goto aB
cx:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(ao)))
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	a3 = hP
	a4 = hQ
	N = hR
	cD = hS
	goto cy
cG:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a6
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 16
	cH = 0
	goto r
cz:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	cE = hZ
	goto cA
cB:
	h1 = m.G0
	a5 = h1 - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = N
	a6 = a5
	goto cC
cD:
	m.StepsLeft = b - 1
	h3 = Fn5794(m, a3, a4, N)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto cG
	}
	cG = h3
	goto cE
cF:
	m.G0 = a6 + 16
	cH = cG
	goto r
aD:
	m.StepsLeft = b - 1
	ii = Fn5919(m, c, 16966221, 36)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		f = a7
		g = L
		h = c
		i = k
		j = 13
		goto a
	}
	cJ = ii
	goto aE
aF:
	il = *(*int32)(unsafe.Add(a, _consts[34]))
	aq = il
	v = e + 44
	goto aG
aH:
	cM = 1
	m.StepsLeft = b - 1
	in = Fn5818(m, aq, cM, v)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == cM {
		f = aq
		g = v
		h = c
		i = k
		j = 14
		goto a
	}
	ar = in
	goto aI
aJ:
	iq = base.B2i32(ar == 0)
	if ar == 0 {
		cN = iq
		cO = v
		cP = c
		cQ = k
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if as == 0 {
		a8 = 2
		goto s
	}
	if as&1 != 0 {
		a8 = as<<8 | 14
		goto s
	}
	m.StepsLeft = b - 1
	ir = Fn6298(m, as)
	a = m.M
	b = m.StepsLeft
	a8 = ir
s:
	at = a8
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2354(m, c, at)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		f = at
		g = v
		h = c
		i = k
		j = 15
		goto a
	}
	goto aM
aN:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	iw = *(*int32)(unsafe.Add(a, _consts[25]))
	bd = iw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2345(m, bd, 16884097, e)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = bd
		g = cO
		h = cP
		i = cQ
		j = 16
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dS = *(*int32)(unsafe.Add(a, _consts[30]))
	al = dS
	am = ca
	goto a1
a2:
	if al == 0 {
		goto a8
	}
	dU = *(*int32)(unsafe.Add(a, _consts[31]))
	if dU == 0 {
		bl = al
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cb
	an = cb
	goto a3
a8:
	bl = 18637072
	goto h
a4:
	m.StepsLeft = b - 1
	dW = Fn7216(m, an)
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
	eg = Fn5818(m, aq, S, T)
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
	eJ = Fn6783(m, aA, aC, 3956)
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
	eO = Fn5914(m, aD)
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
	V = 16804659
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
	fm = Fn7081(m)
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
	fq = Fn7181(m, aI)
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
	fv = Fn2352(m, 0, aJ, aK, V, N)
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
	fB = Fn7065(m, bs, bt, cF, bu)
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
	fQ = Fn7202(m)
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
	gd = *(*int32)(unsafe.Add(a, _consts[30]))
	aO = gd
	aP = cP
	goto bQ
bR:
	if aO == 0 {
		goto bX
	}
	gf = *(*int32)(unsafe.Add(a, _consts[31]))
	if gf == 0 {
		bK = aO
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cQ
	aQ = cQ
	goto bS
bX:
	bK = 18637072
	goto o
bT:
	m.StepsLeft = b - 1
	gh = Fn7216(m, aQ)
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
	gC = Fn5818(m, Y, aT, Z)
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
	Fn6331(m, ad, 1632, a0)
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
	Fn6954(m, a1, c8, -1)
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
	Fn2348(m, ae, 3)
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
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cL, cM, cN, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, e, f int32
	var h, j, bf, q, bg, cX, cY, cZ, c0, c1, c2, c3, r, c4, c5, bh int32
	var bi, c6, R, A, c7, bj, c8, ax, bk, c9, B, ay, S, da, bl, db int32
	var bm, dc, dd, az, de, T, df, bn, dg, dh, bo, di, U, dj, bp, k int32
	var V, dk, bq, br, bs, bt, bu, s, l, dl, bv, dm, W, dn, do, dp int32
	var dq, dr, aA, ds, dt, du, C, bw, bx, dv, dw, dx, dy, dz, dA, dB int32
	var X, dC, dD, by, dE, t, aB, dF, dG, dH, dI, dJ, dK, dL, bz, bA int32
	var dM, Y, bB, dN, Z, dO, bC, dP, dQ, bD, dR, D, dS, bE, dT, dU int32
	var dV, dW, aC, aD, dX, dY, dZ, d0, d1, d2, aE, d3, d4, d5, d6, d7 int32
	var aF, aa, d8, ab, d9, ea, eb, ec, ed, ac, ee, ef, eg, eh, E, bF int32
	var bG, ad, ei, ej, ek, el, em, en, eo, ae, ep, eq, bH, er, es, aG int32
	var u, v, et, eu, ev, ew, bI, ex, af, ey, bJ, ez, eA, aH, eB, F int32
	var eC, bK, eD, eE, eF, G, eG, aI, aJ, eH, eI, eJ, eK, eL, eM, ag int32
	var eN, eO, eP, bL, eQ, aK, eR, bM, bN, eS, aL, aM, bO, aN, aO, eT int32
	var aP, eU, bP, aQ, aR, eV, eW, eX, d, ah, bQ, aS, bR, eY, ai, w int32
	var x, bS, eZ, bT, e0, bU, aj, bV, bW, aT, bX, aU, ak, bY, bZ, aV int32
	var e1, b0, b1, e2, b2, e3, b3, al, b4, b5, aW, b6, aX, am, b7, b8 int32
	var aY, b9, an, ca, cb, aZ, cc, a0, ao, cd, ce, a1, cf, ap, a2, a3 int32
	var a4, aq, e4, cg, c, g, n, e5, ch, ci, cj, ck, y, cl, z, H int32
	var cm, cn, ar, co, cp, a5, cq, a6, as, cr, cs, a7, e6, ct, cu, e7 int32
	var cv, e8, cw, at, cx, cy, a8, cz, a9, au, cA, cB, ba, cC, cD, av int32
	var cE, cF, bb, cG, bc, aw, cH, cI, bd, e9, cJ, be, fa, cK, fb, i int32
	var fc, I, J, K, L, N, O, P, fd, fe, ff, fg, fh, fi, p, fj int32
	var fk, fl int32
	Q = 0
	cL = m.G1
	if cL == 2 {
		goto s
	}
	e = l0
	f = l1
	h = l2
	j = l3
	bf = Q
	q = Q
	bg = Q
t:
	cX = m.G1
	if cX == 2 {
		goto u
	}
	r = Q
v:
	c4 = m.G1
	if c4 == 0 {
		goto w
	}
	R = bf
	A = bg
x:
	c7 = m.G1
	if c7 == 0 {
		goto y
	}
	S = R
z:
	da = m.G1
	if f != 0 {
		goto A
	}
	bl = 1
B:
	if bl != 0 {
		goto C
	}
	T = S
D:
	df = m.G1
	if h != 0 {
		goto E
	}
	bn = 1
F:
	if bn != 0 {
		goto G
	}
	k = h
	V = T
H:
	dk = m.G1
	if dk == 0 {
		goto I
	}
	s = j
	l = q
J:
	dl = m.G1
	if s != 0 {
		goto K
	}
	bv = 1
L:
	if bv != 0 {
		goto M
	}
	bM = s
	bN = V
N:
	eS = m.G1
	if eS == 0 {
		goto O
	}
	aM = k
	bO = bM
	aN = bN
	aO = l
P:
	eT = m.G1
	if eT == 0 {
		goto Q
	}
	aQ = e
	aR = f
R:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(r == 4) != 0 {
		goto S
	}
T:
	eX = m.G1
	if eX == 0 {
		goto U
	}
	d = aQ
	ah = aR
	bQ = aM
	aS = aN
	bR = aO
V:
	eY = m.G1
	if eY == 0 {
		goto W
	}
	ap = d
	a2 = ah
	a3 = bQ
	a4 = aS
	aq = bR
j:
	e4 = m.G1
	if e4 == 0 {
		goto X
	}
	c = ap
	g = a4
	n = aq
e:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
Z:
	i = g
a:
	fc = m.G1
	if fc == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	cR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = cQ
	f = cW
	h = cR
	j = cS
	bf = cT
	q = cU
	bg = cV
	goto t
c:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = P
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = A
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 28
	m.StepsLeft = b
	return 0
u:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	r = c3
	goto v
w:
	c5 = m.G0
	bh = 16
	bi = c5 - bh
	m.G0 = bi
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(e+bh))))
	R = base.B2i32(c6&72 != 64)
	A = bi
	goto x
y:
	if R != 0 {
		ay = R
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
	c8 = base.B2i32(bj == 0)
	if bj == 0 {
		ay = c8
		goto k
	}
	ax = 0
	bk = *(*int32)(unsafe.Add(a, _consts[35]))
	if bk == ax {
		B = ax
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bk+168)))
	if c9 != 0 {
		B = ax
		goto l
	}
	B = 1
l:
	if B != 0 {
		aM = h
		bO = j
		aN = B
		aO = q
		goto P
	}
	ay = B
k:
	S = ay
	goto z
A:
	bl = da
	goto B
C:
	db = m.G1
	bm = 0
	if base.B2i32(db == bm)|base.B2i32(r == bm) != 0 {
		goto ab
	}
	az = S
ac:
	de = m.G1
	if de == 0 {
		i = az
		goto a
	}
	T = az
	goto D
ab:
	m.StepsLeft = b - 1
	dc = Fn2891(m, e, h, j)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		I = e
		J = f
		K = h
		L = j
		N = S
		O = q
		P = 0
		goto c
	}
	az = dc
	goto ac
E:
	bn = df
	goto F
G:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	U = T
ae:
	dj = m.G1
	if dj != 0 {
		goto af
	}
	if U != 0 {
		d = e
		ah = f
		bQ = h
		aS = U
		bR = q
		goto V
	}
	bp = 1
ag:
	k = bp
	V = U
	goto H
ad:
	m.StepsLeft = b - 1
	dh = Fn2891(m, e, 0, j)
	a = m.M
	b = m.StepsLeft
	bo = 1
	di = m.G1
	if di == bo {
		I = e
		J = f
		K = h
		L = j
		N = T
		O = q
		P = bo
		goto c
	}
	U = dh
	goto ae
af:
	bp = h
	goto ag
I:
	if f == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f-4)))
	br = bq & 3
	if br == 1 {
		goto m
	}
	bs = -8
	if br != 0 {
		goto ah
	}
	bt = bs
ai:
	bu = bq&bs + bt
aj:
	s = base.B2i32(j == 0)
	l = bu
	goto J
m:
	bu = 0
	goto aj
ah:
	bt = -4
	goto ai
K:
	bv = dl
	goto L
M:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 2) != 0 {
		goto ak
	}
al:
	d7 = m.G1
	if d7 == 0 {
		goto am
	}
	aa = V
an:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(r == 3) != 0 {
		goto ao
	}
	aK = s
ap:
	eR = m.G1
	if eR == 0 {
		goto aq
	}
	bM = aK
	bN = aa
	goto N
ak:
	W = 0
	dn = m.G1
	if dn == 2 {
		goto ar
	}
	C = e
	bw = W
	bx = W
as:
	dv = m.G1
	if dv == 2 {
		goto at
	}
	X = W
au:
	dC = m.G1
	if dC == 0 {
		goto av
	}
	t = bw
	aB = bx
aw:
	dF = m.G1
	if dF == 0 {
		goto ax
	}
	Y = aB
	bB = W
ay:
	dN = m.G1
	if dN == 0 {
		goto az
	}
	Z = C
aA:
	dO = m.G1
	bC = 0
	if base.B2i32(dO == bC)|base.B2i32(X == bC) != 0 {
		goto aB
	}
	bD = Z
aC:
	dR = m.G1
	if dR == 0 {
		goto b
	}
	D = bD
aD:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(X == 2) != 0 {
		goto aG
	}
b:
	dW = m.G1
	if dW == 0 {
		goto aH
	}
n:
	d6 = m.G1
	if d6 == 1 {
		I = e
		J = f
		K = k
		L = s
		N = V
		O = l
		P = 2
		goto c
	}
	goto al
ar:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	du = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = ds
	bw = du
	bx = dt
	goto as
f:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aD
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = t
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto n
at:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	X = dB
	goto au
av:
	dD = m.G0
	by = dD - 16
	m.G0 = by
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	t = by
	aB = base.B2i32(dE != 1)
	goto aw
ax:
	if aB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dG = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, _consts[37]))
	dI = *(*int32)(unsafe.Add(a, _consts[38]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+608)))
	if dJ != 0 {
		goto b
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if dK&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dL = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		goto b
	}
	bz = 9
	if dH&bz == bz {
		goto aI
	}
	bA = 45568
aJ:
	m.StepsLeft = b - 1
	dM = Fn6459(m)
	a = m.M
	b = m.StepsLeft
	Y = bA
	bB = dM
	goto ay
aI:
	bA = 111104
	goto aJ
az:
	if bB != 0 {
		D = C
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	Z = t + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	dP = Fn6458(m, 1871, Z)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		aC = Z
		aD = 0
		goto f
	}
	bD = dP
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn2849(m, D)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dT = m.G1
	if dT == bE {
		aC = D
		aD = bE
		goto f
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2910(m, D, Y)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aC = D
		aD = 2
		goto f
	}
	goto b
aH:
	m.G0 = t + 16
	goto n
am:
	m.StepsLeft = b - 1
	aF = Fn8212(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		c = e
		g = aF
		n = l
		goto e
	}
	aa = aF
	goto an
ao:
	ab = 0
	d9 = m.G1
	if d9 == 2 {
		goto aK
	}
	E = e
	bF = ab
	bG = ab
	ad = 107008
aL:
	ei = m.G1
	if ei == 2 {
		goto aM
	}
	ae = ab
aN:
	ep = m.G1
	if ep == 0 {
		goto aO
	}
	aG = ab
	u = bF
	v = bG
aP:
	et = m.G1
	if et == 0 {
		goto aQ
	}
	bI = aG
aR:
	ex = m.G1
	if ex == 0 {
		goto aS
	}
	af = E
aT:
	ey = m.G1
	bJ = 0
	if base.B2i32(ey == bJ)|base.B2i32(ae == bJ) != 0 {
		goto aU
	}
	aH = af
aV:
	eB = m.G1
	if eB == 0 {
		goto aW
	}
	F = aH
aX:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ae == 1) != 0 {
		goto aY
	}
aZ:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ae == 2) != 0 {
		goto a0
	}
a1:
	G = u
d:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eQ = m.G1
	if eQ == 1 {
		I = e
		J = f
		K = k
		L = s
		N = aa
		O = l
		P = 3
		goto c
	}
	aK = bL
	goto ap
aK:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ac)))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = ee
	bF = eh
	bG = eg
	ad = ef
	goto aL
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aJ
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = u
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bL = 0
	goto o
aM:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ae = eo
	goto aN
aO:
	eq = m.G0
	bH = eq - 16
	m.G0 = bH
	er = *(*int32)(unsafe.Add(a, _consts[38]))
	es = *(*int32)(unsafe.Add(a, uint32(er+608)))
	aG = es
	u = 1
	v = bH
	goto aP
aQ:
	if aG != 0 {
		G = u
		goto d
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if eu&8 != 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	ev = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	ew = Fn6459(m)
	a = m.M
	b = m.StepsLeft
	bI = ew
	goto aR
aS:
	if bI != 0 {
		F = E
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	af = v + 8
	goto aT
aU:
	m.StepsLeft = b - 1
	ez = Fn6458(m, 1871, af)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		aI = af
		aJ = 0
		goto g
	}
	aH = ez
	goto aV
aW:
	G = base.B2i32(aH != 0)
	goto d
aY:
	m.StepsLeft = b - 1
	Fn2849(m, F)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eD = m.G1
	if eD == bK {
		aI = F
		aJ = bK
		goto g
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2910(m, F, ad)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aI = F
		aJ = 2
		goto g
	}
	goto a1
a2:
	m.G0 = v + 16
	bL = G
	goto o
aq:
	if aK != 0 {
		ap = e
		a2 = f
		a3 = k
		a4 = aa
		aq = l
		goto j
	}
	i = 0
	goto a
O:
	m.StepsLeft = b - 1
	aL = Fn8212(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		ap = e
		a2 = f
		a3 = k
		a4 = aL
		aq = l
		goto j
	}
	c = e
	g = aL
	n = l
	goto e
Q:
	aP = e + 16
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	bP = eU&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(A))) = 16885528
	aQ = aP
	aR = bP
	goto R
S:
	m.StepsLeft = b - 1
	Fn2365(m, 16910904, A)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		I = aQ
		J = aR
		K = aM
		L = bO
		N = aN
		O = aO
		P = 4
		goto c
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	ai = Fn8214(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, ah)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(ai) <= 8191 {
		goto a3
	}
	if w == 0 {
		goto h
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = b1
	if b1 < w {
		goto a4
	}
	b3 = 0 - w
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = al - b3
	if uint32(b4) <= uint32(al) {
		goto a6
	}
	b5 = 0
a7:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if al == aW {
		goto a8
	}
	b6 = aW
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if al != aW {
		goto a5
	}
	aX = d + 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(aX)))
	b7 = am - b3
	if uint32(b7) <= uint32(am) {
		goto bb
	}
	b8 = 0
bc:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if am == aY {
		goto bd
	}
	b9 = aY
be:
	*(*int32)(unsafe.Add(a, uint32(aX))) = b9
	if am != aY {
		goto ba
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = an - ai
	if uint32(ca) <= uint32(an) {
		goto bf
	}
	cb = 0
bg:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == aZ {
		goto bh
	}
	cc = aZ
bi:
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if an != aZ {
		goto h
	}
	a0 = d + 4
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(a0)))
	cd = ao - ai
	if uint32(cd) <= uint32(ao) {
		goto bk
	}
	ce = 0
bl:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ao == a1 {
		goto bm
	}
	cf = a1
bn:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf
	if ao != a1 {
		goto bj
	}
i:
	i = aS
	goto a
a3:
	x = w - ai
	*(*int32)(unsafe.Add(a, _consts[39])) = x
	if 4294950912 < uint32(x+-8192) {
		goto i
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = bS
	if bS < x {
		goto bo
	}
	bU = 0 - x
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = aj - bU
	if uint32(bV) <= uint32(aj) {
		goto bq
	}
	bW = 0
br:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == aT {
		goto bs
	}
	bX = aT
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if aj != aT {
		goto bp
	}
	aU = d + 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aU)))
	bY = ak - bU
	if uint32(bY) <= uint32(ak) {
		goto bv
	}
	bZ = 0
bw:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e1 = base.B2i32(ak == aV)
	if ak == aV {
		goto bx
	}
	b0 = aV
by:
	*(*int32)(unsafe.Add(a, uint32(aU))) = b0
	if e1 == 0 {
		goto bu
	}
	goto i
bo:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ + x
	bT = d + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = e0 + x
	goto i
bq:
	bW = bV
	goto br
bs:
	bX = bW
	goto bt
bv:
	bZ = bY
	goto bw
bx:
	b0 = bZ
	goto by
a4:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e2 + w
	b2 = d + 4
	e3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = e3 + w
	goto h
a6:
	b5 = b4
	goto a7
a8:
	b6 = b5
	goto a9
bb:
	b8 = b7
	goto bc
bd:
	b9 = b8
	goto be
bf:
	cb = ca
	goto bg
bh:
	cc = cb
	goto bi
bk:
	ce = cd
	goto bl
bm:
	cf = ce
	goto bn
X:
	m.StepsLeft = b - 1
	cg = Fn8212(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		c = ap
		g = cg
		n = aq
		goto e
	}
	i = 0
	goto a
Y:
	if g == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g-4)))
	ci = ch & 3
	if ci == 1 {
		goto p
	}
	cj = -8
	if ci != 0 {
		goto bz
	}
	ck = cj
bA:
	y = ch&cj + ck
bB:
	cl = y - n
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(n|y) <= 8191 {
		goto bC
	}
	if z == 0 {
		goto q
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = cu
	if cu < z {
		goto bD
	}
	cw = 0 - z
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = at - cw
	if uint32(cx) <= uint32(at) {
		goto bF
	}
	cy = 0
bG:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 == at {
		goto bH
	}
	cz = a8
bI:
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if at != a8 {
		goto bE
	}
	a9 = c + 4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(a9)))
	cA = au - cw
	if uint32(cA) <= uint32(au) {
		goto bK
	}
	cB = 0
bL:
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if au == ba {
		goto bM
	}
	cC = ba
bN:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cC
	if au != ba {
		goto bJ
	}
q:
	if uint32(n) < uint32(y) {
		be = cl
		goto r
	}
	if n == y {
		i = g
		goto a
	}
	cD = n - y
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = av - cD
	if uint32(cE) <= uint32(av) {
		goto bP
	}
	cF = 0
bQ:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb == av {
		goto bR
	}
	cG = bb
bS:
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if av != bb {
		goto bO
	}
	bc = c + 4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bc)))
	cH = aw - cD
	if uint32(cH) <= uint32(aw) {
		goto bU
	}
	cI = 0
bV:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e9 = base.B2i32(bd == aw)
	if bd == aw {
		goto bW
	}
	cJ = bd
bX:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ
	if e9 == 0 {
		goto bT
	}
	i = g
	goto a
p:
	y = 0
	goto bB
bz:
	ck = -4
	goto bA
r:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = be + fa
	cK = c + 4
	fb = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = be + fb
	goto Z
bC:
	H = z + cl
	*(*int32)(unsafe.Add(a, _consts[39])) = H
	if 4294950912 < uint32(H+-8192) {
		i = g
		goto a
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = cm
	if cm < H {
		be = H
		goto r
	}
	cn = 0 - H
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	co = ar - cn
	if uint32(co) <= uint32(ar) {
		goto bZ
	}
	cp = 0
b0:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 == ar {
		goto b1
	}
	cq = a5
b2:
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if ar != a5 {
		goto bY
	}
	a6 = c + 4
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(a6)))
	cr = as - cn
	if uint32(cr) <= uint32(as) {
		goto b4
	}
	cs = 0
b5:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	e6 = base.B2i32(a7 == as)
	if a7 == as {
		goto b6
	}
	ct = a7
b7:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ct
	if e6 == 0 {
		goto b3
	}
	i = g
	goto a
bZ:
	cp = co
	goto b0
b1:
	cq = cp
	goto b2
b4:
	cs = cr
	goto b5
b6:
	ct = cs
	goto b7
bD:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + z
	cv = c + 4
	e8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = e8 + z
	goto q
bF:
	cy = cx
	goto bG
bH:
	cz = cy
	goto bI
bK:
	cB = cA
	goto bL
bM:
	cC = cB
	goto bN
bP:
	cF = cE
	goto bQ
bR:
	cG = cF
	goto bS
bU:
	cI = cH
	goto bV
bW:
	cJ = cI
	goto bX
aa:
	m.G0 = A + 16
	m.StepsLeft = b
	return i
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cJ, cK, cL, cM, cN, f, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, A, ah, B, n, bn, aA, bo, bp, aB, bq int32
	var aC, R, br, aD, aE, c3, c4, c5, c6, c7, c8, c9, ai, da, db, bs int32
	var bt, bu, aF, l, s, C, aj, dc, bv, bw, aG, dd, bx, aH, de, df int32
	var dg, dh, di, ak, dj, dk, dl, dm, c, h, by, bz, dn, do, dp, dq int32
	var dr, ds, dt, aI, du, aJ, aK, dv, bA, bB, aL, al, dw, bC, dx, D int32
	var dy, dz, bD, bE, aM, dA, bF, dB, dC, aN, dD, j, t, dE, bG, bH int32
	var bI, dF, X, dG, Y, aO, dH, dI, bJ, dJ, bK, dK, bL, S, dL, bM int32
	var bN, bO, dM, dN, dO, dP, dQ, dR, am, dS, dT, dU, aP, dV, aQ, dW int32
	var dX, bP, bQ, E, p, dY, aR, T, dZ, bR, bS, bT, bU, U, aS, Z int32
	var d0, bV, bW, an, d1, bX, bY, bZ, b0, b1, F, u, v, b2, q, aT int32
	var aU, aV, ao, d2, d3, ap, d4, b3, b4, w, x, r, d5, d6, aW, d7 int32
	var d8, d9, ea, eb, aq, ec, ed, ee, ef, d, i, b5, b6, eg, eh, ei int32
	var ej, ek, el, em, aX, en, aY, aZ, eo, b7, b8, a0, ar, ep, b9, eq int32
	var G, er, es, ca, cb, a1, et, cc, eu, ev, a2, ew, k, y, ex, cd int32
	var ce, cf, ey, aa, ez, ab, a3, eA, eB, cg, eC, ch, eD, ci, V, eE int32
	var cj, ck, cl, eF, eG, eH, eI, eJ, eK, as, eL, eM, eN, a4, cm, eO int32
	var a5, eP, eQ, cn, co, o, z, eR, ac, eS, at, a6, W, au, av, aw int32
	var eT, cp, ax, cq, cr, cs, ct, eU, H, I, J, K, L, N, O, P int32
	var Q, eV, cu, eW, eX, eY, eZ, e0, ad, e1, e2, e3, e4, e5, cv, cw int32
	var ae, ay, az, e6, e7, e8, e9, fa, fb, fc, cx, fd, cy, fe, cz, cA int32
	var cB, ff, a7, cC, af, cD, fg, fh, cE, a8, fi, cF, fj, fk, cG, cH int32
	var fl, fm, fn, fo, fp, fq, fr, ag, fs, ft, fu, a9, fv, cI, ba, fw int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, fx, fy, fz, fA int32
	var fB, fC, g, fD, fE, fF int32
	e = 0
	cJ = m.G1
	if cJ == 2 {
		goto r
	}
	A = l0
	ah = l1
	B = l2
	n = l3
	bn = e
	aA = e
	bo = e
	bp = e
	aB = e
	bq = e
	aC = e
	R = e
	br = e
	aD = e
	aE = e
s:
	c3 = m.G1
	if c3 == 2 {
		goto t
	}
	ai = e
u:
	da = m.G1
	if da == 0 {
		goto v
	}
	aF = bn
	l = bo
	s = bp
	C = bq
	aj = br
w:
	dc = m.G1
	if dc == 0 {
		goto x
	}
	aG = aF
y:
	dd = m.G1
	bx = 0
	if base.B2i32(dd == bx)|base.B2i32(ai == bx) != 0 {
		goto z
	}
	aQ = aG
A:
	dW = m.G1
	if dW != 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = base.B2i32(aQ == 0)
	bQ = dX
C:
	E = bP
	p = bQ
l:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	aR = aA
	T = aC
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	U = aR
	aS = aD
	Z = aE
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	bZ = n
	b0 = U
	b1 = l
	F = aS
I:
	u = bZ
	v = p
	b2 = b0
	q = b1
	aT = s
	aU = E
	aV = C
	ao = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto K
	}
	ap = b2
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	w = ap
	x = aU
	r = aV
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ai == 1) != 0 {
		goto Q
	}
	a5 = v
R:
	eP = m.G1
	if eP == 0 {
		goto S
	}
	cn = a5
	co = ao
T:
	o = cn
	z = co
m:
	eR = m.G1
	if eR == 0 {
		goto U
	}
	at = o
	a6 = w
	W = aT
	au = x
	av = r
	aw = z
n:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	cr = u
	cs = a6
	ct = q
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	H = cr
	I = at
	J = cs
	K = ct
	L = W
	N = au
	O = av
	P = aw
	Q = F
c:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ai == 2) != 0 {
		goto Y
	}
	cI = T
Z:
	ba = cI
o:
	fw = m.G1
	if fw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 60
	cN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = cO
	ah = c2
	B = cP
	n = cQ
	bn = cR
	aA = cS
	bo = cT
	bp = cU
	aB = cV
	bq = cW
	aC = cZ
	R = cX
	br = cY
	aD = c0
	aE = c1
	goto s
h:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bm
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bl
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 60
	m.StepsLeft = b
	return 0
t:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ai = c9
	goto u
v:
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	bs = A + 16
	bt = bs + n<<3 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aF = base.B2i32(bu != B)
	l = db
	s = bu
	C = bt
	aj = bs
	goto w
x:
	if aF == 0 {
		goto ab
	}
	bv = 0
	bw = base.B2i32(l&16777216 == bv)
	if bw == bv {
		goto ac
	}
	aG = bw
	goto y
ab:
	E = 1
	p = l
	goto l
ac:
	E = 0
	p = l
	goto l
z:
	aH = 0
	de = m.G1
	if de == 2 {
		goto ad
	}
	c = B
	h = s
	by = aH
	bz = aH
ae:
	dn = m.G1
	if dn == 2 {
		goto af
	}
	aI = aH
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aJ = by
	aK = bz
ai:
	dv = m.G1
	if dv == 0 {
		goto aj
	}
	aL = aJ
	al = aK
ak:
	dw = m.G1
	if dw == 0 {
		goto al
	}
	aM = aL
am:
	dA = m.G1
	bF = 0
	if base.B2i32(dA == bF)|base.B2i32(aI == bF) != 0 {
		goto an
	}
	aN = c
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
	j = aN
	t = aM
a:
	dE = m.G1
	if dE == 0 {
		goto aq
	}
	aO = t
ar:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aI == 1) != 0 {
		goto as
	}
	bK = j
at:
	dK = m.G1
	if dK != 0 {
		goto au
	}
	bL = bK ^ 1
av:
	S = bL
d:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dV = m.G1
	if dV == 1 {
		bb = n
		bc = aG
		bd = aA
		be = l
		bf = s
		bg = aB
		bh = C
		bi = aC
		bj = R
		bk = aD
		bl = aE
		bm = 0
		goto h
	}
	aQ = aP
	goto A
ad:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c = dj
	h = dm
	by = dk
	bz = dl
	goto ae
p:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bO
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bM
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = al
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	aP = 0
	goto i
af:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aI = dt
	goto ag
ah:
	aJ = 0
	aK = base.B2i32(c == h)
	goto ai
aj:
	if aK != 0 {
		S = aJ
		goto d
	}
	bA = 0
	bB = base.B2i32(c == bA)
	aL = bB
	al = bB | base.B2i32(c&3 != bA)
	goto ak
al:
	if al != 0 {
		j = c
		t = aL
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(bC&31 != 5)
	if bC&31 != 5 {
		j = c
		t = dx
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dy = *(*int32)(unsafe.Add(a, _consts[16]))
	if D != dy {
		j = c
		t = D
		goto a
	}
	if h == 0 {
		j = c
		t = D
		goto a
	}
	if h&3 != 0 {
		j = c
		t = D
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if dz&31 != 5 {
		j = c
		t = D
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bE = base.B2i32(bD != D)
	if bD != D {
		j = c
		t = bE
		goto a
	}
	aM = bE
	goto am
an:
	m.StepsLeft = b - 1
	dB = Fn5992(m, c, h)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bM = c
		bN = aM
		bO = 0
		goto p
	}
	aN = dB
	goto ao
ap:
	aP = aN
	goto i
aq:
	bG = -1
	if j == 10 {
		S = bG
		goto d
	}
	if h == 10 {
		S = bG
		goto d
	}
	bH = base.B2i32(j&255 == 14)
	if bH == 0 {
		goto ax
	}
ay:
	X = 1
	if h&255 == 14 {
		S = X
		goto d
	}
	if h == 0 {
		Y = X
		goto f
	}
	if h&3 != 0 {
		Y = X
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	if dG&31 == 20 {
		S = X
		goto d
	}
	Y = X
f:
	aO = Y
	goto ar
ax:
	if al != 0 {
		Y = bH
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	dF = base.B2i32(bI&31 != 20)
	if bI&31 != 20 {
		Y = dF
		goto f
	}
	goto ay
as:
	m.StepsLeft = b - 1
	dI = Fn1489(m, j, h)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dJ = m.G1
	if dJ == bJ {
		bM = j
		bN = aO
		bO = bJ
		goto p
	}
	bK = dI
	goto at
au:
	bL = aO
	goto av
aw:
	aP = S
	goto i
B:
	bP = aB
	bQ = aQ
	goto C
D:
	aR = p & 32768
	T = 5
	goto E
F:
	if aR != 0 {
		ba = T
		goto o
	}
	bR = 20
	bS = 15
	bT = int32(uint32(p)>>(uint(bR)%32)) & bS
	bU = int32(uint32(l)>>(uint(bR)%32)) & bS
	U = base.B2i32(bT != bU)
	aS = bT
	Z = bU
	goto G
H:
	if U != 0 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = aS
		goto c
	}
	bV = 16
	bW = 15
	an = int32(uint32(l)>>(uint(bV)%32)) & bW
	if an != int32(uint32(p)>>(uint(bV)%32))&bW {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = an
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if s != d1 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = an
		goto c
	}
	if E != 0 {
		goto az
	}
	bX = n + 1
	bY = base.B2i32(uint32(bX) < uint32(Z))
	if bY == 0 {
		goto aA
	}
	bZ = n<<3 + 12
	b0 = bY
	b1 = bX
	F = an
	goto I
az:
	m.StepsLeft = b
	return n
aA:
	m.StepsLeft = b
	return 4
K:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+aj))))
	ap = base.B2i32(d3 == ah)
	goto L
M:
	if ap != 0 {
		b3 = u + aj
		b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
		w = base.B2i32(b4 != B)
		x = b3
		r = b4
		goto N
	}
	at = v
	a6 = ap
	W = int32(uint32(v)>>20) & 15
	au = aU
	av = aV
	aw = ao
	goto n
O:
	if w == 0 {
		goto aB
	}
	if v&16777216 != 0 {
		goto aC
	}
	goto P
aB:
	o = v
	z = 1
	goto m
aC:
	o = v
	z = 0
	goto m
Q:
	aW = 0
	d7 = m.G1
	if d7 == 2 {
		goto aD
	}
	d = B
	i = r
	b5 = aW
	b6 = aW
aE:
	eg = m.G1
	if eg == 2 {
		goto aF
	}
	aX = aW
aG:
	en = m.G1
	if en == 0 {
		goto aH
	}
	aY = b5
	aZ = b6
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	a0 = aY
	ar = aZ
aK:
	ep = m.G1
	if ep == 0 {
		goto aL
	}
	a1 = a0
aM:
	et = m.G1
	cc = 0
	if base.B2i32(et == cc)|base.B2i32(aX == cc) != 0 {
		goto aN
	}
	a2 = d
aO:
	ew = m.G1
	if ew == 0 {
		goto aP
	}
	k = a2
	y = a1
b:
	ex = m.G1
	if ex == 0 {
		goto aQ
	}
	a3 = y
aR:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aX == 1) != 0 {
		goto aS
	}
	ch = k
aT:
	eD = m.G1
	if eD != 0 {
		goto aU
	}
	ci = ch ^ 1
aV:
	V = ci
e:
	eE = m.G1
	if eE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = 1
	eO = m.G1
	if eO == cm {
		bb = u
		bc = v
		bd = w
		be = q
		bf = aT
		bg = x
		bh = r
		bi = T
		bj = ao
		bk = F
		bl = Z
		bm = cm
		goto h
	}
	a5 = a4
	goto R
aD:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d = ec
	i = ef
	b5 = ed
	b6 = ee
	goto aE
q:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cl
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cj
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ar
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	a4 = 0
	goto j
aF:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aX = em
	goto aG
aH:
	aY = 0
	aZ = base.B2i32(d == i)
	goto aI
aJ:
	if aZ != 0 {
		V = aY
		goto e
	}
	b7 = 0
	b8 = base.B2i32(d == b7)
	a0 = b8
	ar = b8 | base.B2i32(d&3 != b7)
	goto aK
aL:
	if ar != 0 {
		k = d
		y = a0
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = base.B2i32(b9&31 != 5)
	if b9&31 != 5 {
		k = d
		y = eq
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	er = *(*int32)(unsafe.Add(a, _consts[16]))
	if G != er {
		k = d
		y = G
		goto b
	}
	if i == 0 {
		k = d
		y = G
		goto b
	}
	if i&3 != 0 {
		k = d
		y = G
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if es&31 != 5 {
		k = d
		y = G
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cb = base.B2i32(ca != G)
	if ca != G {
		k = d
		y = cb
		goto b
	}
	a1 = cb
	goto aM
aN:
	m.StepsLeft = b - 1
	eu = Fn5992(m, d, i)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		cj = d
		ck = a1
		cl = 0
		goto q
	}
	a2 = eu
	goto aO
aP:
	a4 = a2
	goto j
aQ:
	cd = -1
	if k == 10 {
		V = cd
		goto e
	}
	if i == 10 {
		V = cd
		goto e
	}
	ce = base.B2i32(k&255 == 14)
	if ce == 0 {
		goto aX
	}
aY:
	aa = 1
	if i&255 == 14 {
		V = aa
		goto e
	}
	if i == 0 {
		ab = aa
		goto g
	}
	if i&3 != 0 {
		ab = aa
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if ez&31 == 20 {
		V = aa
		goto e
	}
	ab = aa
g:
	a3 = ab
	goto aR
aX:
	if ar != 0 {
		ab = ce
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	ey = base.B2i32(cf&31 != 20)
	if cf&31 != 20 {
		ab = ey
		goto g
	}
	goto aY
aS:
	m.StepsLeft = b - 1
	eB = Fn1489(m, k, i)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eC = m.G1
	if eC == cg {
		cj = k
		ck = a3
		cl = cg
		goto q
	}
	ch = eB
	goto aT
aU:
	ci = a3
	goto aV
aW:
	a4 = V
	goto j
S:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)))
	cn = eQ
	co = base.B2i32(a5 == 0)
	goto T
U:
	if o&32768 != 0 {
		ba = T
		goto o
	}
	ac = int32(uint32(o)>>20) & 15
	if Z != ac {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if F != int32(uint32(o)>>16)&15 {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	if r != eS {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if z == 0 {
		at = o
		a6 = w
		W = ac
		au = x
		av = r
		aw = z
		goto n
	}
	m.StepsLeft = b
	return q
V:
	cp = u + 8
	ax = q + 1
	cq = base.B2i32(uint32(ax) < uint32(W))
	if uint32(ax) < uint32(W) {
		u = cp
		v = at
		b2 = cq
		q = ax
		aT = W
		aU = au
		aV = av
		ao = aw
		goto J
	}
	cr = cp
	cs = cq
	ct = ax
	goto W
X:
	m.StepsLeft = b
	return 4
Y:
	cu = 0
	eW = m.G1
	if eW == 2 {
		goto aZ
	}
	cv = cu
	cw = e
	ae = A
	ay = ah
	az = B
a0:
	e6 = m.G1
	if e6 == 2 {
		goto a1
	}
	cx = e
a2:
	fd = m.G1
	if fd == 0 {
		goto a3
	}
	a7 = cv
	cC = cu
	af = cw
	cD = e
a4:
	fg = m.G1
	if fg == 0 {
		goto a5
	}
	a8 = a7
a6:
	fi = m.G1
	cF = 0
	if base.B2i32(fi == cF)|base.B2i32(cx == cF) != 0 {
		goto a7
	}
	cG = a8
a8:
	cH = cG
a9:
	fl = m.G1
	if fl == 0 {
		a9 = cH
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fv = m.G1
	if fv == 1 {
		bb = H
		bc = I
		bd = J
		be = K
		bf = L
		bg = N
		bh = O
		bi = T
		bj = P
		bk = Q
		bl = Z
		bm = 2
		goto h
	}
	cI = a9
	goto Z
aZ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cv = e5
	cw = e4
	ae = e1
	ay = e2
	az = e3
	goto a0
ba:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = a8
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	a9 = 0
	goto k
a1:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cx = fc
	goto a2
a3:
	cy = ae + 16
	fe = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fe ^ ay*16843009
	cA = 2139062143
	cB = int32(uint32(base.I32_ctz((cz&cA+cA|cz^-1)&-2139062144)) >> 3)
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	a7 = 4
	cC = base.B2i32(uint32(int32(uint32(ff)>>20)&15) <= uint32(cB))
	af = cB
	cD = cy
	goto a4
a5:
	if cC != 0 {
		cH = a7
		goto a9
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cD+af<<3+4)))
	cE = base.B2i32(fh != az)
	if cE == 0 {
		a9 = af
		goto k
	}
	a8 = cE
	goto a6
a7:
	m.StepsLeft = b - 1
	fj = Fn3089(m, ae, ay, az, af)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto ba
	}
	cG = fj
	goto a8
aa:
	m.StepsLeft = b
	return ba
}
func Fn3287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bm, bn, bo, bp, bq, v, br, bs, bt, bu, bv, au, c, d, f int32
	var av, bw, bx, by, bz, bA, bB, bC, h, bD, bE, aw, G, w, bF, ax int32
	var W, H, bG, ay, X, bH, az, bI, bJ, I, bK, J, bL, bM, bN, aA int32
	var bO, aB, g, bP, bQ, Y, aC, aD, bR, bS, Z, aE, aF, aa, bT, aG int32
	var aH, ab, bU, bV, bW, bX, bY, bZ, K, b0, b1, b2, b3, q, aI, aJ int32
	var ac, b4, b5, b6, b7, b8, b9, ca, aK, cb, cc, aL, ad, ae, cd, aM int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, L, co, cp, cq, cr, r int32
	var i, cs, ct, aN, af, aO, cu, cv, N, cw, aP, aQ, ag, cx, aR, cy int32
	var cz, cA, cB, cC, cD, cE, aS, cF, cG, cH, cI, cJ, cK, cL, aT, cM int32
	var cN, O, cO, aU, aV, cP, cQ, aW, cR, cS, cT, cU, cV, cW, aX, cX int32
	var cY, cZ, c0, c1, aY, c2, e, c3, aZ, c4, c5, a0, c6, x, c7, a1 int32
	var c8, ah, c9, da, db, dc, dd, ai, de, df, dg, P, a2, a3, dh, di int32
	var dj, dk, dl, dm, dn, a4, do, dp, a5, aj, a6, dq, dr, a7, Q, R int32
	var S, ds, a8, dt, du, y, dv, a9, dw, ak, dx, dy, dz, dA, dB, dC int32
	var al, dD, dE, dF, ba, dG, o, dH, T, dI, bb, bc, am, s, dJ, dK int32
	var dL, bd, be, t, bf, dM, dN, dO, p, dP, an, bg, bh, ao, ap, U int32
	var dQ, dR, z, A, B, dS, C, D, E, dT, dU, dV, aq, ar, as, dW int32
	var bi, bj, dX, dY, bk, V, bl, dZ, d0, at, d1, d2, d3, j, k, l int32
	var n, d4, d5, d6, d7, d8, d9, F, ea, eb, ec int32
	_ = ce
	u = 0
	bm = m.G1
	if bm == 2 {
		goto k
	}
	au = l0
	c = l1
	d = l2
	f = l3
	av = u
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	h = u
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	G = au
	w = av
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	H = G
r:
	bG = m.G1
	if H != 0 {
		goto s
	}
	ay = 1
t:
	X = 0
	bH = m.G1
	if base.B2i32(bH == X)|base.B2i32(h == X) != 0 {
		goto u
	}
	az = X
v:
	if az != 0 {
		goto w
	}
x:
	bJ = m.G1
	if bJ != 0 {
		goto y
	}
	I = base.B2i32(f == 1)
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	J = I
B:
	bL = m.G1
	if bL|J != 0 {
		goto C
	}
	g = f >> 1
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	ab = J
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	r = ab
	i = g
b:
	cs = m.G1
	if cs == 0 {
		goto I
	}
	N = r
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	ag = N
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	e = i
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	x = ag
P:
	c7 = m.G1
	if x != 0 {
		goto Q
	}
	a1 = 1
R:
	if a1 == 0 {
		am = x
		s = d
		goto e
	}
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	o = d
T:
	dH = m.G1
	if dH == 0 {
		goto U
	}
	bc = x
V:
	am = bc
	s = o
e:
	dJ = m.G1
	if dJ == 0 {
		goto W
	}
	be = am
	t = s
	bf = e
X:
	dM = m.G1
	if dM == 0 {
		goto Y
	}
	bg = be
	bh = bf
Z:
	ao = bg
	ap = t
	U = bh
aa:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	z = ao
	A = ap
	B = U
c:
	dS = m.G1
	if dS == 0 {
		goto ad
	}
	C = z
	D = A
	E = B
d:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	dV = m.G1
	if dV == 0 {
		goto ag
	}
	aq = C
	ar = D
	as = E
ah:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	dY = m.G1
	if dY == 0 {
		goto ak
	}
	bk = aq
	V = ar
	bl = as
al:
	dZ = m.G1
	if dZ == 0 {
		goto am
	}
	at = bk
an:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	d3 = m.G1
	if d3 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	au = br
	c = bv
	d = bs
	f = bt
	av = bu
	goto l
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = n
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = w
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	m.StepsLeft = b
	return 0
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	h = bC
	goto n
o:
	bE = m.G0
	aw = bE - 16
	m.G0 = aw
	G = base.B2i32(c == 0)
	w = aw
	goto p
q:
	if G != 0 {
		C = G
		D = d
		E = f
		goto d
	}
	ax = c & 3
	if ax != 0 {
		C = ax
		D = d
		E = f
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		C = W
		D = d
		E = f
		goto d
	}
	H = base.B2i32(W&16415 != 16389)
	goto r
s:
	ay = bG
	goto t
u:
	az = ay
	goto v
w:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = H
		k = d
		l = f
		n = 0
		goto a
	}
	goto x
y:
	I = H
	goto z
A:
	if I != 0 {
		r = I
		i = f
		goto b
	}
	J = base.B2i32(f&1 == 0)
	goto B
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto ar
	}
	aB = f
as:
	g = aB
	goto D
ar:
	m.StepsLeft = b - 1
	bN = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bO = m.G1
	if bO == aA {
		j = J
		k = d
		l = f
		n = aA
		goto a
	}
	aB = bN
	goto as
E:
	bQ = base.B2i32(g <= 0)
	if g <= 0 {
		r = bQ
		i = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&1015808 != 0 {
		r = Y
		i = g
		goto b
	}
	if Y&31 == 26 {
		Z = 12
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aD = 66584576
	if aC&aD != aD {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR+16))))
	Z = bS
f:
	aE = Z - 20
	aF = 39
	if uint32(aE) < uint32(aF) {
		goto au
	}
	aa = aF
av:
	bT = base.B2i32(uint32(g) <= uint32(int32(uint32(aa)>>3)))
	if uint32(g) <= uint32(int32(uint32(aa)>>3)) {
		r = bT
		i = g
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(33554431 < uint32(aG))
	if 33554431 < uint32(aG) {
		r = aH
		i = g
		goto b
	}
	ab = aH
	goto F
at:
	Z = int32(uint32(aC)>>17)&508 + 12
	goto f
au:
	aa = aE
	goto av
G:
	bV = m.G1
	if bV == 2 {
		goto aw
	}
	q = c
	aI = u
	aJ = u
	ac = g
ax:
	b4 = m.G1
	if b4 == 2 {
		goto ay
	}
	aK = u
az:
	cb = m.G1
	if cb == 0 {
		goto aA
	}
	ad = aI
	ae = aJ
aB:
	cd = m.G1
	aM = 0
	if base.B2i32(cd == aM)|base.B2i32(aK == aM) != 0 {
		goto aC
	}
aD:
	cg = m.G1
	if cg == 0 {
		goto aE
	}
g:
	cr = m.G1
	if cr == 1 {
		j = ab
		k = d
		l = g
		n = 2
		goto a
	}
	goto H
aw:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = b0
	aI = b3
	aJ = b2
	ac = b1
	goto ax
aF:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ad
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	goto g
ay:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aK = ca
	goto az
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if cc&16777216 != 0 {
		goto aG
	}
	aL = 17891680
aH:
	ad = q + 16
	ae = aL
	goto aB
aG:
	aL = 17891568
	goto aH
aC:
	m.StepsLeft = b - 1
	ce = Fn5804(m, ad, ae, ac)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aF
	}
	goto aD
aE:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ch | 32768
	goto g
I:
	ct = m.G0
	aN = 16
	af = ct - aN
	m.G0 = af
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aO
	cu = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	cv = Fn6941(m, cu)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + aN
	N = base.B2i32(base.B2i32(cv != 0) == 0)
	goto J
K:
	if N != 0 {
		be = N
		t = d
		bf = i
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	aQ = base.B2i32(d != aP)
	if d != aP {
		aq = aQ
		ar = d
		as = i
		goto ah
	}
	ag = aQ
	goto L
M:
	aR = 0
	cy = m.G1
	if cy == 2 {
		goto aI
	}
	aS = aR
aJ:
	cF = m.G1
	if cF == 2 {
		goto aK
	}
	aT = aR
aL:
	cM = m.G1
	if cM == 0 {
		goto aM
	}
	O = aS
aN:
	cO = m.G1
	aU = 0
	if base.B2i32(cO == aU)|base.B2i32(aT == aU) != 0 {
		goto aO
	}
	aW = O
aP:
	cR = m.G1
	if cR == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		j = ag
		k = d
		l = i
		n = 3
		goto a
	}
	e = aY
	goto N
aI:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aS = cE
	goto aJ
aR:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aV
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aX
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = O
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aX
	aY = 0
	goto h
aK:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aT = cL
	goto aL
aM:
	cN = *(*int32)(unsafe.Add(a, _consts[41]))
	O = cN
	goto aN
aO:
	aV = 0
	m.StepsLeft = b - 1
	cP = Fn4769(m, O, aV)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aR
	}
	aW = cP
	goto aP
aQ:
	aY = aW
	goto h
O:
	aZ = e + 20
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if c4&1 != 0 {
		goto aS
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = c5
aT:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	x = base.B2i32(c6<<30>>31&6 == 0)
	goto P
aS:
	a0 = aZ
	goto aT
Q:
	a1 = c7
	goto R
S:
	ah = 0
	c9 = m.G1
	if c9 == 2 {
		goto aU
	}
	P = e
	a2 = ah
	a3 = ah
aV:
	dh = m.G1
	if dh == 2 {
		goto aW
	}
	a4 = ah
aX:
	do = m.G1
	if do == 0 {
		goto aY
	}
	Q = P
	R = a2
	S = a3
aZ:
	ds = m.G1
	a8 = 0
	if base.B2i32(ds == a8)|base.B2i32(a4 == a8) != 0 {
		goto a0
	}
	y = Q
a1:
	dv = m.G1
	if dv == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		j = x
		k = d
		l = e
		n = 4
		goto a
	}
	o = ba
	goto T
aU:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	df = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	P = de
	a2 = dg
	a3 = df
	goto aV
a3:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = R
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	ba = 0
	goto i
aW:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a4 = dn
	goto aX
aY:
	dp = m.G0
	a5 = 16
	aj = dp - a5
	m.G0 = aj
	a6 = P + 20
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(P+a5))))
	if dq&1 == 0 {
		goto a4
	}
	a7 = a6
a5:
	Q = aj + 12
	R = aj
	S = a7
	goto aZ
a4:
	dr = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dr
	goto a5
a0:
	m.StepsLeft = b - 1
	dt = Fn4777(m, S, Q)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a3
	}
	y = dt
	goto a1
a2:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dw&2 != 0 {
		goto a6
	}
	if a9 != -1 {
		ak = y
		goto j
	}
a7:
	ak = y ^ -1
j:
	m.G0 = R + 16
	ba = ak
	goto i
a6:
	if y != a9 {
		goto a7
	}
	ak = y
	goto j
U:
	T = 3
	dI = base.B2i32(uint32(o+T) < uint32(T))
	if uint32(o+T) < uint32(T) {
		am = dI
		s = o
		goto e
	}
	bb = base.B2i32(o != 2)
	if o != 2 {
		bk = bb
		V = o
		bl = e
		goto al
	}
	bc = bb
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dK | 16384
	dL = base.B2i32(e == 0)
	if e == 0 {
		z = dL
		A = s
		B = e
		goto c
	}
	bd = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		ao = bd
		ap = s
		U = e
		goto aa
	}
	z = bd
	A = s
	B = e
	goto c
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dN & -16385
	dO = *(*int32)(unsafe.Add(a, _consts[40]))
	if dO == t {
		goto a8
	}
	p = t
a9:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	dP = base.B2i32(p == 0)
	if p == 0 {
		z = dP
		A = t
		B = p
		goto c
	}
	an = p & 3
	if an != 0 {
		z = an
		A = t
		B = p
		goto c
	}
	bg = an
	bh = p
	goto Z
a8:
	p = 2
	goto a9
ab:
	m.StepsLeft = b - 1
	Fn2819(m, c, U)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		j = ao
		k = ap
		l = U
		n = 5
		goto a
	}
	goto ac
ad:
	m.G0 = w + 16
	m.StepsLeft = b
	return c
ae:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = C
		k = D
		l = E
		n = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bi = 1
	bj = 0
	m.StepsLeft = b - 1
	Fn6954(m, bi, bj, bj)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bi {
		j = aq
		k = ar
		l = as
		n = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(w))) = V ^ V>>31
	d0 = *(*int32)(unsafe.Add(a, _consts[42]))
	at = d0
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16939330, w)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = at
		k = V
		l = bl
		n = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cA, cB, cC, cD, cE, s, cF, cG, cH, cI, cJ, cK, cL, cM, p int32
	var d, T, be, bf, ay, az, aA, cN, cO, cP, cQ, cR, cS, cT, f, cU int32
	var cV, bg, U, c, cW, bh, cX, cY, bi, aB, bj, cZ, c0, V, H, I int32
	var W, c1, bk, c2, bl, aC, c3, c4, c5, c6, c7, bm, c8, c9, C, bn int32
	var da, db, dc, dd, de, df, dg, aD, dh, bo, X, bp, di, Y, dj, bq int32
	var dk, dl, aE, dm, J, br, dn, do, aF, dp, dq, bs, dr, bt, ds, bu int32
	var bv, bw, dt, du, dv, dw, dx, dy, bx, dz, dA, dB, aG, dC, Z, dD int32
	var aH, q, aa, dE, by, ab, ac, bz, bA, bB, bC, K, ad, ae, af, ag int32
	var dF, aI, dG, dH, ah, aJ, bD, aK, e, dI, dJ, bE, aL, bF, dK, dL int32
	var ai, dM, dN, aM, bG, dO, bH, dP, dQ, aj, bI, bJ, dR, bK, ak, aN int32
	var dS, aO, dT, dU, dV, dW, dX, D, dY, dZ, d0, d1, d2, d3, al, aP int32
	var aQ, aR, aS, bL, d4, d5, d6, d7, d8, d9, ea, bM, eb, ec, aT, ed int32
	var bN, ee, ef, bO, eg, eh, ei, ej, ek, el, em, E, en, eo, ep, bP int32
	var eq, aU, er, r, bQ, es, bR, bS, L, t, am, et, aV, N, eu, bT int32
	var ev, ew, ex, ey, ez, eA, eB, u, eC, eD, eE, eF, eG, eH, eI, bU int32
	var eJ, bV, eK, eL, eM, bW, eN, eO, bX, bY, eP, eQ, eR, eS, eT, eU int32
	var bZ, eV, eW, eX, eY, eZ, b0, e0, an, e1, b1, e2, b2, aW, e3, aX int32
	var ao, b3, e4, ap, aY, aZ, e5, a0, e6, e7, e8, e9, fa, b4, fb, fc int32
	var aq, b5, fd, fe, ff, fg, fh, fi, fj, b6, fk, b7, A, b8, fl, fm int32
	var fn, b9, fo, fp, a1, fq, ca, fr, fs, ft, fu, fv, fw, fx, cb, fy int32
	var fz, fA, cc, fB, cd, fC, fD, ce, a2, v, g, fE, cf, cg, a3, fF int32
	var fG, fH, a4, fI, O, ar, as, fJ, ch, P, w, x, fK, at, fL, fM int32
	var fN, ci, cj, y, au, Q, fO, fP, R, fQ, ck, fR, fS, fT, a5, fU int32
	var cl, fV, av, fW, fX, fY, cm, fZ, cn, co, cp, cq, cr, S, f0, aw int32
	var f1, f2, f3, a6, f4, f5, f6, f7, f8, F, f9, ga, gb, gc, gd, ge int32
	var a7, a8, a9, ax, cs, ct, gf, gg, gh, gi, gj, gk, gl, cu, gm, gn int32
	var ba, cv, bb, bc, gp, cw, gq, gr, cx, gs, gt, gu, gv, gw, gx, gy int32
	var G, gz, gA, gB, cy, gC, cz, bd, gD, h, i, j, k, l, n, o int32
	var gE, gF, gG, gH, gI, gJ, z, gK, gL, gM int32
	B = 0
	cA = m.G1
	if cA == 2 {
		goto p
	}
	p = l0
	d = l1
	T = l2
	be = B
	bf = B
	ay = B
	az = B
	aA = B
q:
	cN = m.G1
	if cN == 2 {
		goto r
	}
	f = B
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	U = be
	c = bf
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	V = U
	H = ay
	I = az
	W = aA
w:
	c1 = m.G1
	if I != 0 {
		goto x
	}
	bk = 1
y:
	if bk == 0 {
		q = V
		aa = W
		goto e
	}
	c2 = m.G1
	bl = 0
	if base.B2i32(c2 == bl)|base.B2i32(f == bl) != 0 {
		goto z
	}
	Z = W
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
	q = V
	aa = Z
e:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	bA = p
	bB = H
	bC = I
D:
	K = bA
	ad = q
	ae = bB
	af = bC
	ag = aa
f:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	dH = m.G1
	if dH == 0 {
		goto G
	}
	ah = K
	aJ = ad
	bD = ae
	aK = af
	e = ag
H:
	dI = m.G1
	if dI == 0 {
		goto I
	}
	ai = bD
J:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	ak = aJ
	aN = ai
L:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	aU = ak
N:
	er = m.G1
	if er == 0 {
		bd = aU
		goto g
	}
	r = aU
	bQ = aN
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	L = ah
	t = bQ
	am = aK
Q:
	et = m.G1
	if et == 0 {
		goto R
	}
	N = am
S:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	an = L
U:
	e1 = m.G1
	if e1 == 0 {
		goto V
	}
	b2 = an
	aW = N
W:
	e3 = m.G1
	if e3 == 0 {
		goto X
	}
	ap = b2
	aY = t
	aZ = aW
Y:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 4) != 0 {
		goto Z
	}
	cd = ap
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	ce = aY
ac:
	a2 = cd
	v = ce
	g = aZ
h:
	fE = m.G1
	if fE == 0 {
		goto ad
	}
	a3 = a2
ae:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	a4 = a3
ag:
	fI = m.G1
	if fI == 0 {
		P = a4
		w = v
		x = g
		goto b
	}
	O = a4
	ar = v
	as = g
c:
	fJ = m.G1
	if fJ == 0 {
		goto ah
	}
	ch = O
ai:
	P = ch
	w = ar
	x = as
b:
	fK = m.G1
	if fK == 0 {
		goto aj
	}
	at = P
ak:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
am:
	fN = m.G1
	if fN == 0 {
		goto an
	}
	y = at
	au = d
	Q = r
ao:
	fO = m.G1
	if fO == 0 {
		goto ap
	}
	R = au
aq:
	fQ = m.G1
	if R != 0 {
		goto ar
	}
	ck = 1
as:
	if ck != 0 {
		goto at
	}
	cl = R
au:
	fV = m.G1
	if fV != 0 {
		goto av
	}
	av = c + 28
aw:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 8) != 0 {
		goto ax
	}
	cm = av
ay:
	fZ = m.G1
	if fZ == 0 {
		goto az
	}
	cp = cm
	cq = Q
aA:
	cr = cp
	S = cq
aB:
	f0 = m.G1
	if f0 == 0 {
		goto aC
	}
	aw = cr
aD:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
aF:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 10) != 0 {
		goto aG
	}
	cz = S
aH:
	bd = cz
g:
	gD = m.G1
	if gD == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = cF
	d = cM
	T = cG
	be = cH
	bf = cI
	ay = cJ
	az = cK
	aA = cL
	goto q
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = o
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 32
	m.StepsLeft = b
	return 0
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	f = cT
	goto s
t:
	cV = m.G0
	bg = cV - 32
	m.G0 = bg
	U = base.B2i32(p <= 0)
	c = bg
	goto u
v:
	if U != 0 {
		K = p
		ad = U
		ae = ay
		af = az
		ag = aA
		goto f
	}
	bh = 2
	cX = *(*int32)(unsafe.Add(a, uint32(p<<(uint(bh)%32)+d-4)))
	cY = m.G0
	bi = 16
	aB = cY - bi
	m.G0 = aB
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bj
	cZ = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	c0 = Fn6940(m, cZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bi
	V = p
	H = cX
	I = base.B2i32(c0 == 0)
	W = bh
	goto w
x:
	bk = c1
	goto y
z:
	aC = 0
	c3 = m.G1
	if c3 == 2 {
		goto aJ
	}
	C = H
	bn = aC
aK:
	da = m.G1
	if da == 2 {
		goto aL
	}
	aD = aC
aM:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
	X = bn
	bp = aC
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
	Y = X
aQ:
	dj = m.G1
	bq = 0
	if base.B2i32(dj == bq)|base.B2i32(aD == bq) != 0 {
		goto aR
	}
	aE = C
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	J = aE
	br = Y
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
	aF = br
aW:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aD == 1) != 0 {
		goto aX
	}
	bt = J
aY:
	ds = m.G1
	if ds == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dC = m.G1
	if dC == 1 {
		h = p
		i = d
		j = V
		k = H
		l = I
		n = W
		o = 0
		goto a
	}
	Z = aG
	goto A
aJ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	C = c8
	bn = c9
	goto aK
i:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bw
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	aG = 0
	goto d
aL:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aD = dg
	goto aM
aN:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	X = bo
	bp = bo & 32768
	goto aO
aP:
	if bp != 0 {
		J = C
		br = X
		goto aU
	}
	Y = int32(uint32(X)>>16) & 15
	goto aQ
aR:
	m.StepsLeft = b - 1
	dk = Fn3097(m, C, Y)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		bu = C
		bv = Y
		bw = 0
		goto i
	}
	aE = dk
	goto aS
aT:
	aG = aE
	goto d
aV:
	do = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aF = do
	goto aW
aX:
	m.StepsLeft = b - 1
	dq = Fn3097(m, J, aF)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dr = m.G1
	if dr == bs {
		bu = J
		bv = aF
		bw = bs
		goto i
	}
	bt = dq
	goto aY
aZ:
	aG = bt
	goto d
B:
	aH = p - 1
	if aH != 0 {
		q = aH
		aa = Z
		goto e
	}
	K = 0
	ad = aH
	ae = H
	af = I
	ag = Z
	goto f
C:
	by = 1
	if uint32(by) < uint32(q) {
		goto a0
	}
	ab = by
a1:
	ac = base.B2i32(uint32(ab) < uint32(q))
	bz = base.B2i32(ab+ac == q)
	if ab+ac == q {
		ah = p
		aJ = q
		bD = bz
		aK = ac
		e = aa
		goto H
	}
	bA = q
	bB = bz
	bC = ac
	goto D
a0:
	ab = 2
	goto a1
E:
	aI = 1
	m.StepsLeft = b - 1
	Fn6954(m, K, aI, 3)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == aI {
		h = K
		i = d
		j = ad
		k = ae
		l = af
		n = ag
		o = aI
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dJ = m.G0
	bE = 16
	aL = dJ - bE
	m.G0 = aL
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bF
	dK = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	m.StepsLeft = b - 1
	dL = Fn6941(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + bE
	ai = base.B2i32(dL != 0)
	goto J
K:
	if ai != 0 {
		r = aJ
		bQ = ai
		goto O
	}
	dN = m.G0
	aM = dN - 16
	m.G0 = aM
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bG
	dO = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	m.StepsLeft = b - 1
	bH = Fn6958(m, dO)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto a2
	}
	aj = 0
a3:
	m.G0 = aM + 16
	bI = 0
	bJ = base.B2i32(aj&1 == bI)
	if bJ == bI {
		goto a4
	}
	m.StepsLeft = b - 1
	dR = Fn6298(m, aj)
	a = m.M
	b = m.StepsLeft
	bK = dR
a5:
	ak = bK
	aN = bJ
	goto L
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+32)))
	aj = dQ
	goto a3
a4:
	bK = aj<<8 | 14
	goto a5
M:
	aO = 0
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	al = T
	aP = ak
	aQ = ah
	aR = d
	aS = aO
	bL = aO
a7:
	d4 = m.G1
	if d4 == 2 {
		goto a8
	}
	bM = aO
a9:
	eb = m.G1
	if eb == 0 {
		goto ba
	}
	aT = bL
bb:
	ed = m.G1
	bN = 0
	if base.B2i32(ed == bN)|base.B2i32(bM == bN) != 0 {
		goto bc
	}
	bO = al
bd:
	eg = m.G1
	if eg == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eq = m.G1
	if eq == 1 {
		h = ah
		i = d
		j = ak
		k = aN
		l = aK
		n = e
		o = 2
		goto a
	}
	aU = bP
	goto N
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	al = dY
	aP = dZ
	aQ = d0
	aR = d1
	aS = d2
	bL = d3
	goto a7
bf:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(E))) = al
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aT
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	bP = 0
	goto j
a8:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bM = ea
	goto a9
ba:
	m.StepsLeft = b - 1
	ec = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	aT = ec
	goto bb
bc:
	m.StepsLeft = b - 1
	ee = Fn2194(m, al, aP, aQ, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bf
	}
	bO = ee
	goto bd
be:
	bP = bO
	goto j
P:
	bR = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	bS = 2
	L = bS
	t = bR
	am = base.B2i32(r != bS)
	goto Q
R:
	if am != 0 {
		b2 = L
		aW = am
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aV == 2 {
		O = L
		ar = t
		as = aV
		goto c
	}
	N = aV
	goto S
T:
	bT = 0
	ev = m.G1
	if ev == 2 {
		goto bg
	}
	u = N
bh:
	eC = m.G1
	if eC == 2 {
		goto bi
	}
	bU = bT
bj:
	eJ = m.G1
	if eJ != 0 {
		goto bk
	}
	bV = base.B2i32(u == 0)
bl:
	eK = m.G1
	if eK == 0 {
		goto bm
	}
bn:
	eM = m.G1
	bW = 0
	if base.B2i32(eM == bW)|base.B2i32(bU == bW) != 0 {
		goto bo
	}
	bX = u
bp:
	bY = bX
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		h = L
		i = d
		j = r
		k = t
		l = N
		n = e
		o = 3
		goto a
	}
	an = b0
	goto U
bg:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	u = eB
	goto bh
bs:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + bZ
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = u
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bZ
	b0 = 0
	goto k
bi:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bU = eI
	goto bj
bk:
	bV = bT
	goto bl
bm:
	if bV != 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if eL&31 == 5 {
		bY = u
		goto bq
	}
l:
	goto bn
bo:
	m.StepsLeft = b - 1
	eN = Fn4449(m, u, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bs
	}
	bX = eN
	goto bp
br:
	b0 = bY
	goto k
V:
	if an != 2 {
		O = an
		ar = t
		as = N
		goto c
	}
	b1 = d + 4
	e2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	a2 = b1
	v = t
	g = e2
	goto h
X:
	if uint32(r) < 3 {
		O = t
		ar = t
		as = aW
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	ao = 2
	b3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	e4 = base.B2i32(aX == ao)
	if aX == ao {
		a2 = e4
		v = ao
		g = b3
		goto h
	}
	ap = c + 16
	aY = ao
	aZ = b3
	goto Y
Z:
	a0 = 0
	e6 = m.G1
	if e6 == 2 {
		goto bt
	}
	aq = ap
	b5 = a0
bu:
	fd = m.G1
	if fd == 2 {
		goto bv
	}
	b6 = a0
bw:
	fk = m.G1
	if fk == 0 {
		goto bx
	}
	A = b5
	b8 = a0
by:
	fl = m.G1
	if fl == 0 {
		goto bz
	}
bA:
	fn = m.G1
	b9 = 0
	if base.B2i32(fn == b9)|base.B2i32(b6 == b9) != 0 {
		goto bB
	}
	a1 = A
bC:
	fq = m.G1
	if fq == 0 {
		goto bD
	}
bE:
	ca = a1
bF:
	fr = m.G1
	if fr == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fB = m.G1
	if fB == 1 {
		h = ap
		i = d
		j = r
		k = aY
		l = aZ
		n = e
		o = 4
		goto a
	}
	cd = cc
	goto aa
bt:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(b4)))
	fc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aq = fb
	b5 = fc
	goto bu
bH:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aq
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = A
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	cc = 0
	goto m
bv:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	b6 = fj
	goto bw
bx:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = b7
	b8 = base.B2i32(b7 == 0)
	goto by
bz:
	if b8 != 0 {
		goto n
	}
	if A&3 != 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if fm&31 == 5 {
		ca = A
		goto bF
	}
n:
	goto bA
bB:
	m.StepsLeft = b - 1
	fo = Fn4447(m, A, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bH
	}
	a1 = fo
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	goto bE
bG:
	cc = ca
	goto m
ab:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = fD
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if g == 2 {
		P = -1
		w = v
		x = g
		goto b
	}
	cf = 0
	cg = base.B2i32(g&1 == cf)
	if cg != cf {
		a3 = cg
		goto ae
	}
	P = g >> 1
	w = v
	x = g
	goto b
af:
	m.StepsLeft = b - 1
	fG = Fn4254(m, g)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = a3
		i = d
		j = r
		k = v
		l = g
		n = e
		o = 5
		goto a
	}
	a4 = fG
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	ch = -1
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = c + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3595(m, T, r, d, e, at)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = at
		i = d
		j = r
		k = w
		l = x
		n = e
		o = 6
		goto a
	}
	goto am
an:
	ci = 2
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cj == ci {
		bd = ci
		goto g
	}
	y = cj
	au = base.B2i32(e == 2)
	Q = 0
	goto ao
ap:
	if au != 0 {
		cr = au
		S = Q
		goto aB
	}
	fP = *(*int32)(unsafe.Add(a, _consts[44]))
	R = fP
	goto aq
ar:
	ck = fQ
	goto as
at:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 7) != 0 {
		goto bI
	}
	a5 = R
bJ:
	fU = m.G1
	if fU == 0 {
		goto bK
	}
bL:
	cl = a5
	goto au
bI:
	m.StepsLeft = b - 1
	fS = Fn6292(m, 16822804, 5)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = y
		i = R
		j = Q
		k = w
		l = x
		n = e
		o = 7
		goto a
	}
	a5 = fS
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, _consts[44])) = a5
	goto bL
av:
	av = cl
	goto aw
ax:
	m.StepsLeft = b - 1
	fX = Fn1828(m, e, 18649632, -2, av)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		h = y
		i = av
		j = Q
		k = w
		l = x
		n = e
		o = 8
		goto a
	}
	cm = fX
	goto ay
az:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = base.B2i32(cn != 10)
	cp = co
	cq = co & base.B2i32(cn&-3 != 0)
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	aw = c + 4
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3596(m, aw, y)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = y
		i = aw
		j = S
		k = w
		l = x
		n = e
		o = 9
		goto a
	}
	goto aF
aG:
	a6 = 0
	f4 = m.G1
	if f4 == 2 {
		goto bM
	}
	a7 = 2303
	a8 = c
	a9 = 2304
	ax = y
	cs = a6
	ct = a6
bN:
	gf = m.G1
	if gf == 2 {
		goto bO
	}
	cu = a6
bP:
	gm = m.G1
	if gm == 0 {
		goto bQ
	}
	bb = cs
	bc = ct
bR:
	gp = m.G1
	cw = 0
	if base.B2i32(gp == cw)|base.B2i32(cu == cw) != 0 {
		goto bS
	}
	cx = ax
bT:
	gs = m.G1
	if gs == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gC = m.G1
	if gC == 1 {
		h = y
		i = aw
		j = S
		k = w
		l = x
		n = e
		o = 10
		goto a
	}
	cz = cy
	goto aH
bM:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 24
	f8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	ga = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a7 = f9
	a8 = ga
	a9 = gb
	ax = gc
	cs = ge
	ct = gd
	goto bN
bV:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bb
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 24
	cy = 0
	goto o
bO:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cu = gl
	goto bP
bQ:
	gn = m.G0
	ba = gn - 16
	m.G0 = ba
	cv = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cv
	bb = cv
	bc = ba
	goto bR
bS:
	m.StepsLeft = b - 1
	gq = Fn2501(m, bb, a7, a8, a9, ax)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bV
	}
	cx = gq
	goto bT
bU:
	m.G0 = bc + 16
	cy = cx
	goto o
aI:
	m.G0 = c + 32
	m.StepsLeft = b
	return bd
}
func Fn3554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cr, cs, ct, cu, cv, g, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, t, u, K, aa, bj, bk, x, aG, bl, ab, y, cH, cI, cJ int32
	var cK, cL, cM, cN, f, cO, cP, bm, bn, ac, h, ad, cQ, cR, N, ae int32
	var bo, bp, af, aH, ag, aI, A, c, ah, cS, ai, bq, aJ, aK, aj, cT int32
	var br, cU, cV, bs, ak, C, d, cW, al, cX, aL, cY, cZ, c0, c1, c2 int32
	var bt, c3, c4, am, bu, c5, c6, c7, c8, c9, da, db, bv, dc, bw, D int32
	var bx, dd, de, df, by, dg, dh, aM, di, bz, dj, dk, dl, dm, dn, do int32
	var dp, bA, dq, dr, ds, bB, bC, dt, bD, du, dv, an, dw, dx, dy, bE int32
	var dz, bF, bG, aN, dA, dB, dC, aO, dD, ao, dE, bH, e, bI, bJ, v int32
	var ap, dF, dG, bK, aP, E, dH, bL, dI, dJ, aQ, bM, dK, bN, dL, dM int32
	var bO, O, dN, dO, dP, dQ, dR, dS, aq, dT, dU, dV, dW, ar, aR, aS int32
	var aT, dX, dY, dZ, d0, d1, d2, d3, d4, bP, bQ, d5, d6, bR, d7, d8 int32
	var d9, ea, eb, ec, ed, as, ee, ef, eg, bS, eh, aU, ei, aV, at, ej int32
	var ek, el, bT, bU, i, em, bV, au, L, en, bW, eo, bX, av, ep, aW int32
	var eq, er, es, et, eu, aX, ev, ew, ex, aY, z, bY, ey, ez, eA, eB int32
	var eC, eD, eE, aZ, eF, eG, a0, bZ, aw, eH, eI, eJ, b0, eK, eL, a1 int32
	var eM, ax, eN, eO, b1, eP, b2, eQ, b3, b4, eR, eS, eT, eU, eV, eW int32
	var a2, eX, eY, eZ, b5, e0, b6, e1, ay, b7, b8, b9, az, a3, F, G int32
	var e2, e3, a4, aA, ca, cb, cc, cd, a5, P, e4, a6, e5, e6, e7, e8 int32
	var e9, a7, fa, fb, fc, Q, ce, cf, fd, fe, ff, fg, fh, fi, fj, cg int32
	var fk, ch, fl, aB, aC, fm, ci, a8, fn, fo, H, fp, a9, cj, fq, ck int32
	var cl, fr, fs, ft, fu, fv, fw, ba, fx, fy, fz, cm, fA, aD, fB, B int32
	var I, R, J, fC, fD, cn, co, bb, fE, fF, fG, fH, fI, cp, aE, S int32
	var T, U, fJ, fK, fL, aF, fM, cq, V, W, X, Y, Z, fN, fO, bc int32
	var bd, be, bf, bg, bh, bi, fP, fQ, fR, j, k, l, n, o, p, q int32
	var r, fS, fT, fU, fV, fW, fX, s, fY, fZ, f0 int32
	w = 0
	cr = m.G1
	if cr == 2 {
		goto o
	}
	t = l0
	u = l1
	K = l2
	aa = w
	bj = w
	bk = w
	x = w
	aG = w
	bl = w
	ab = w
	y = w
p:
	cH = m.G1
	if cH == 2 {
		goto q
	}
	f = w
r:
	cO = m.G1
	if cO == 0 {
		goto s
	}
	ac = bj
	h = bk
	ad = bl
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	ag = aa
	aI = ac
	A = aG
	c = ad
	ah = ab
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	aK = ag
	aj = aI
x:
	cT = m.G1
	br = 0
	if base.B2i32(cT == br)|base.B2i32(f == br) != 0 {
		goto y
	}
	bs = ah
z:
	ak = aK
	C = aj
	d = bs
d:
	cW = m.G1
	if cW == 0 {
		goto A
	}
	al = ak
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	bD = al
D:
	du = m.G1
	if du == 0 {
		goto E
	}
	an = bD
F:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bE = an
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	bG = bE
J:
	aN = bG
K:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	aO = aN
M:
	dD = m.G1
	if dD != 0 {
		goto N
	}
	ao = base.B2i32(aO == 0)
O:
	dE = m.G1
	if dE == 0 {
		goto P
	}
	bH = x
	e = A
Q:
	bI = ao
	bJ = C
	v = bH
	ap = y
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto S
	}
	aP = bI
	E = bJ
T:
	dH = m.G1
	if dH == 0 {
		goto U
	}
	O = aP
V:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	aU = E
X:
	ei = m.G1
	if ei == 0 {
		bU = O
		i = aU
		goto Y
	}
	aV = O
	at = aU
Z:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	bT = at
ab:
	bU = aV
	i = bT
Y:
	em = m.G1
	if em == 0 {
		goto ac
	}
	au = bU
	L = ap
ad:
	en = m.G1
	if en == 0 {
		goto ae
	}
	av = L
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	b6 = au
ah:
	e1 = m.G1
	if e1 == 0 {
		goto ai
	}
	b8 = b6
	b9 = i
aj:
	az = b8
	a3 = b9
	F = v
	G = av
ak:
	e2 = m.G1
	if e2 == 0 {
		goto al
	}
	a5 = az
	P = a3
am:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aD = a5
ao:
	fB = m.G1
	if fB == 0 {
		goto ap
	}
	B = aD
	I = P
	R = F
	J = G
b:
	fC = m.G1
	if fC == 0 {
		goto aq
	}
	bb = R
ar:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	fG = m.G1
	if fG == 0 {
		goto au
	}
	cp = bb
av:
	aE = B
	S = I
	T = cp
	U = J
e:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	aF = aE
ax:
	fM = m.G1
	if aF != 0 {
		goto ay
	}
	cq = 1
az:
	if cq == 0 {
		bI = aF
		bJ = S
		v = T
		ap = U
		goto R
	}
	V = aF
	W = S
	X = T
	Y = e
	Z = U
c:
	fN = m.G1
	if fN == 0 {
		goto aA
	}
	bc = V
	bd = W
	be = X
	bf = Y
	bg = c
	bh = d
	bi = Z
f:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 10) != 0 {
		goto aB
	}
aC:
	fR = m.G1
	if fR == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 44
	cv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = cw
	u = cG
	K = cx
	aa = cy
	bj = cz
	bk = cA
	x = cB
	aG = cC
	bl = cD
	ab = cE
	y = cF
	goto p
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = r
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 44
	m.StepsLeft = b
	return 0
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	f = cN
	goto r
s:
	cP = m.G0
	bm = cP - 16
	m.G0 = bm
	bn = 0
	ac = bn
	h = bm
	ad = base.B2i32(t < bn)
	goto t
u:
	if ad != 0 {
		bc = aa
		bd = ac
		be = x
		bf = aG
		bg = ad
		bh = ab
		bi = y
		goto f
	}
	if t <= 0 {
		goto aE
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	N = 1
	ae = cR
aF:
	if uint32(t) <= uint32(N) {
		goto aG
	}
	bo = 2
	bp = *(*int32)(unsafe.Add(a, uint32(N<<(uint(bo)%32)+u)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bp
	af = N + 1
	aH = base.B2i32(bp == bo)
aH:
	if t != af {
		bc = aa
		bd = af
		be = x
		bf = aH
		bg = ae
		bh = ab
		bi = y
		goto f
	}
	ag = base.B2i32(ae == 2)
	aI = af
	A = aH
	c = ae
	ah = 0
	goto v
aE:
	N = ac
	ae = 2
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	af = N
	aH = 1
	goto aH
w:
	if ag != 0 {
		ak = ag
		C = aI
		d = ah
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = 0
	aJ = base.B2i32(ai&1 == bq)
	if aJ != bq {
		aK = aJ
		aj = ai
		goto x
	}
	ak = aJ
	C = ai
	d = ai >> 1
	goto d
y:
	m.StepsLeft = b - 1
	cU = Fn4254(m, aj)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = aK
		k = aj
		l = x
		n = A
		o = c
		p = ah
		q = y
		r = 0
		goto a
	}
	bs = cU
	goto z
A:
	if A != 0 {
		aN = ak
		goto K
	}
	al = h + 12
	goto B
C:
	aL = 0
	cY = m.G1
	if cY == 2 {
		goto aI
	}
	am = al
	bu = aL
aJ:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	bv = aL
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	D = bu
	bx = aL
aN:
	dd = m.G1
	if dd == 0 {
		goto aO
	}
aP:
	df = m.G1
	by = 0
	if base.B2i32(df == by)|base.B2i32(bv == by) != 0 {
		goto aQ
	}
	aM = D
aR:
	di = m.G1
	if di == 0 {
		goto aS
	}
aT:
	bz = aM
aU:
	dj = m.G1
	if dj == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = 1
	dt = m.G1
	if dt == bC {
		j = al
		k = C
		l = x
		n = A
		o = c
		p = d
		q = y
		r = bC
		goto a
	}
	bD = bB
	goto D
aI:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	am = c3
	bu = c4
	goto aJ
aW:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = am
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = D
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bB = 0
	goto g
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bv = db
	goto aL
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bw
	bx = base.B2i32(bw == 0)
	goto aN
aO:
	if bx != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if de&31 == 5 {
		bz = D
		goto aU
	}
h:
	goto aP
aQ:
	m.StepsLeft = b - 1
	dg = Fn4447(m, D, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aW
	}
	aM = dg
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(am))) = aM
	goto aT
aV:
	bB = bz
	goto g
E:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = dv
	goto F
G:
	m.StepsLeft = b - 1
	dx = Fn5882(m, an, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = an
		k = C
		l = x
		n = A
		o = c
		p = d
		q = y
		r = 2
		goto a
	}
	bE = dx
	goto H
I:
	bF = u + 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = 2
	bG = bF
	goto J
L:
	m.StepsLeft = b - 1
	dB = Fn3446(m, K)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = aN
		k = C
		l = x
		n = A
		o = c
		p = d
		q = y
		r = 3
		goto a
	}
	aO = dB
	goto M
N:
	ao = aO
	goto O
P:
	if ao != 0 {
		V = ao
		W = C
		X = x
		Y = A
		Z = y
		goto c
	}
	bH = c
	e = K + 20
	goto Q
S:
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	aP = base.B2i32(bK == 0)
	E = bK
	goto T
U:
	if aP != 0 {
		goto i
	}
	if E&3 != 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	dI = base.B2i32(bL&31 == 11)
	if bL&31 == 11 {
		aV = dI
		at = E
		goto Z
	}
i:
	dJ = m.G0
	aQ = dJ - 16
	m.G0 = aQ
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bM
	dK = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	m.StepsLeft = b - 1
	bN = Fn6958(m, dK)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto aX
	}
	bO = 0
aY:
	m.G0 = aQ + 16
	O = bO
	goto V
aX:
	dL = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+32)))
	bO = dM
	goto aY
W:
	dO = m.G1
	if dO == 2 {
		goto aZ
	}
	ar = E
	aR = O
	aS = t
	aT = u
a0:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto a1
	}
	bP = 0
a2:
	if base.B2i32(dX == 0)|base.B2i32(bP == 0) != 0 {
		goto a3
	}
	bR = ar
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		j = O
		k = E
		l = v
		n = e
		o = c
		p = d
		q = ap
		r = 4
		goto a
	}
	aU = bS
	goto X
aZ:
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
	ar = dT
	aR = dU
	aS = dV
	aT = dW
	goto a0
a6:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bQ
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aT
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bS = 0
	goto j
a1:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bP = d4
	goto a2
a3:
	bQ = 0
	m.StepsLeft = b - 1
	d5 = Fn7002(m, ar, aR, aS, aT, bQ)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a6
	}
	bR = d5
	goto a4
a5:
	bS = bR
	goto j
aa:
	m.StepsLeft = b - 1
	ek = Fn3503(m, t, u, at)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		j = aV
		k = at
		l = v
		n = e
		o = c
		p = d
		q = ap
		r = 5
		goto a
	}
	bT = ek
	goto ab
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = bV
	L = base.B2i32(bV == 2)
	goto ad
ae:
	if L == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	eo = base.B2i32(i == 2)
	if i == 2 {
		B = c
		I = i
		R = eo
		J = L
		goto b
	}
	bX = base.B2i32(c != 2)
	if c != 2 {
		az = c
		a3 = bX
		F = c
		G = L
		goto ak
	}
	B = c
	I = bX
	R = c
	J = L
	goto b
a8:
	av = bW
	goto af
a7:
	bW = base.B2i32(i != 2)
	if i != 2 {
		goto a8
	}
	B = v
	I = i
	R = v
	J = bW
	goto b
ag:
	aW = 0
	eq = m.G1
	if eq == 2 {
		goto a9
	}
	aY = au
	z = i
	bY = aW
ba:
	ey = m.G1
	if ey == 2 {
		goto bb
	}
	aZ = aW
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	bZ = aW
	aw = bY
be:
	eH = m.G1
	if eH == 0 {
		goto bf
	}
bg:
	eJ = m.G1
	b0 = 0
	if base.B2i32(eJ == b0)|base.B2i32(aZ == b0) != 0 {
		goto bh
	}
	a1 = z
bi:
	eM = m.G1
	if eM == 0 {
		goto bj
	}
bk:
	ax = a1
bl:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aZ == 1) != 0 {
		goto bm
	}
	b2 = ax
bn:
	eQ = m.G1
	if eQ == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		j = au
		k = i
		l = v
		n = e
		o = c
		p = d
		q = av
		r = 6
		goto a
	}
	b6 = b5
	goto ah
a9:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	ew = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = ev
	z = ew
	bY = ex
	goto ba
l:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = b4
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aw
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	b5 = 0
	goto k
bb:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	aZ = eE
	goto bc
bd:
	eG = m.G0
	a0 = eG - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = z
	bZ = base.B2i32(z == 0)
	aw = a0
	goto be
bf:
	if bZ != 0 {
		goto m
	}
	if z&3 != 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	if eI&31 == 5 {
		ax = z
		goto bl
	}
m:
	goto bg
bh:
	m.StepsLeft = b - 1
	eK = Fn4447(m, z, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		b3 = z
		b4 = 0
		goto l
	}
	a1 = eK
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a1
	goto bk
bm:
	m.StepsLeft = b - 1
	eO = Fn5987(m, aY, ax)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eP = m.G1
	if eP == b1 {
		b3 = ax
		b4 = b1
		goto l
	}
	b2 = eO
	goto bn
bo:
	m.G0 = aw + 16
	b5 = b2
	goto k
ai:
	ay = 2
	b7 = base.B2i32(v == ay)
	if v == ay {
		B = ay
		I = b7
		R = v
		J = av
		goto b
	}
	b8 = ay
	b9 = b7
	goto aj
al:
	if t <= 0 {
		V = az
		W = a3
		X = F
		Y = e
		Z = G
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e3+12)))
	if d <= a4 {
		V = az
		W = a4
		X = F
		Y = e
		Z = G
		goto c
	}
	aA = d - a4
	ca = 0
	cb = base.B2i32(aA+1073741824 < ca)
	if cb != ca {
		a5 = cb
		P = aA
		goto am
	}
	cc = 1
	cd = aA<<(uint(cc)%32) | cc
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	aE = cd
	S = aA
	T = F
	U = G
	goto e
an:
	a6 = 0
	e5 = m.G1
	if e5 == 2 {
		goto bp
	}
	Q = P
	ce = a6
	cf = a6
bq:
	fd = m.G1
	if fd == 2 {
		goto br
	}
	cg = a6
bs:
	fk = m.G1
	if fk == 0 {
		goto bt
	}
	aB = ce
	aC = cf
bu:
	fm = m.G1
	ci = 0
	if base.B2i32(fm == ci)|base.B2i32(cg == ci) != 0 {
		goto bv
	}
	H = aB
bw:
	fp = m.G1
	if fp == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fA = m.G1
	if fA == 1 {
		j = a5
		k = P
		l = F
		n = e
		o = c
		p = d
		q = G
		r = 7
		goto a
	}
	aD = cm
	goto ao
bp:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 12
	e9 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(a7)))
	fb = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	Q = fa
	ce = fb
	cf = fc
	goto bq
by:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = aC
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	cm = 0
	goto n
br:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cg = fj
	goto bs
bt:
	ch = Q >> 31
	fl = *(*int32)(unsafe.Add(a, _consts[14]))
	aB = fl
	aC = ch ^ Q - ch
	goto bu
bv:
	a8 = 1
	m.StepsLeft = b - 1
	fn = Fn1604(m, aB, a8, a8)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == a8 {
		goto by
	}
	H = fn
	goto bw
bx:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9&16384 != 0 {
		goto bz
	}
	fq = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aC
	ck = a9
	cl = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cl
	if Q < 0 {
		goto bB
	}
bC:
	cm = H
	goto n
bz:
	cj = a9&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	ck = cj
	cl = aC
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(H))) = ck & -8193
	goto bC
ap:
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	aE = aD
	S = P
	T = F
	U = G
	goto e
aq:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fD+41))))
	co = base.B2i32(cn == 255)
	if cn == 255 {
		V = B
		W = I
		X = co
		Y = e
		Z = J
		goto c
	}
	bb = co
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3449(m, K)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		j = B
		k = I
		l = bb
		n = e
		o = c
		p = d
		q = J
		r = 8
		goto a
	}
	goto at
au:
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(fH+41))) = uint8(fI)
	cp = B
	goto av
aw:
	m.StepsLeft = b - 1
	fK = Fn3446(m, K)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		j = aE
		k = S
		l = T
		n = e
		o = c
		p = d
		q = U
		r = 9
		goto a
	}
	aF = fK
	goto ax
ay:
	cq = fM
	goto az
aA:
	fO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	m.StepsLeft = b
	return fO
aB:
	m.StepsLeft = b - 1
	Fn6954(m, t, 0, 2)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = bc
		k = bd
		l = be
		n = bf
		o = bg
		p = bh
		q = bi
		r = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3633(m *base.Module, l0 int32) int32 {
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
	dr = Fn2373(m, ar, 18012304)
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
	dJ = Fn6458(m, 2334, as)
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
	eb = Fn8041(m, aw, ax, ay, az, z)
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
	ef = Fn8041(m, aw, ax, ay, az, 0)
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
	eV = Fn8064(m, a3, a4, aj, aG)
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
	fy = Fn2373(m, aH, 18012304)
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
	f5 = Fn2373(m, aI, 18012304)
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
	gn = Fn6458(m, 2334, aJ)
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
	gQ = Fn8041(m, aM, aN, aO, aP, F)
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
	gU = Fn8041(m, aM, aN, aO, aP, 0)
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
func Fn3636(m *base.Module, l0 int32) int32 {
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
	dq = Fn2373(m, ao, 18012304)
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
	dI = Fn6458(m, 2334, ap)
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
	ea = Fn8041(m, at, au, av, aw, z)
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
	ee = Fn8041(m, at, au, av, aw, 0)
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
	eS = Fn8062(m, a3, a6, b3, aD)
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
	fu = Fn2373(m, aH, 18012304)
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
	f1 = Fn2373(m, aI, 18012304)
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
	gj = Fn6458(m, 2334, aJ)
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
	gM = Fn8041(m, aM, aN, aO, aP, F)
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
	gQ = Fn8041(m, aM, aN, aO, aP, 0)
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
func Fn3651(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, du, dv, dw, dx, dy, i, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, J, bS, al, bT, a3, a4, X, a5, a6, am, an, ao, dL int32
	var dM, dN, dO, dP, dQ, dR, o, dS, bU, bV, a7, j, dT, bW, Y, dU int32
	var dV, dW, dX, dY, Z, dZ, d0, d1, d2, d3, ap, bX, bY, bZ, b0, d4 int32
	var d5, d6, d7, d8, d9, ea, aq, eb, ec, b1, b2, b3, a8, ed, ee, aa int32
	var ab, ac, ar, ef, b4, as, eg, b5, eh, ei, ad, ej, b6, P, b7, ek int32
	var b8, at, el, em, b9, en, Q, eo, a9, ep, ca, eq, er, ba, es, et int32
	var cb, eu, bb, bc, bd, be, ev, ew, ex, ey, ez, eA, ae, eB, eC, eD int32
	var cc, eE, c, eF, cd, eG, ce, eH, au, R, p, q, eI, eJ, av, eK int32
	var bf, eL, eM, eN, eO, eP, aw, eQ, eR, eS, eT, bg, ax, cf, cg, eU int32
	var eV, eW, eX, eY, eZ, e0, ch, e1, e2, bh, ci, bi, bj, e3, cj, ck int32
	var e4, e5, cl, e6, e7, e8, e9, fa, fb, fc, ay, fd, fe, ff, cm, cn int32
	var fg, bk, fh, co, cp, cq, cr, cs, f, ct, fi, r, s, t, L, az int32
	var S, l, fj, af, fk, fl, fm, fn, fo, aA, fp, fq, fr, fs, K, cu int32
	var cv, cw, ft, fu, fv, fw, fx, fy, fz, bl, fA, aB, fB, cx, aC, bm int32
	var bn, fC, cy, cz, bo, aD, fD, cA, bp, fE, cB, fF, fG, bq, fH, fI int32
	var fJ, cC, cD, br, fK, cE, fL, cF, cG, cH, fM, fN, fO, fP, fQ, fR int32
	var aE, fS, fT, fU, fV, fW, bs, fX, ag, fY, cI, fZ, f0, f1, bt, f2 int32
	var cJ, f3, cK, g, aF, f4, f5, aG, f6, f7, cL, cM, bu, aH, f8, f9 int32
	var ga, ah, gb, cN, bv, cO, aI, bw, gc, gd, ge, bx, gf, aJ, gg, by int32
	var gh, gi, gj, gk, gl, aK, gm, gn, gp, gq, h, bz, bA, cP, gr, gs int32
	var gt, gu, gv, gw, gx, ai, gy, aj, gz, gA, aL, aM, cQ, cR, gB, cS int32
	var gC, gD, gE, cT, T, gF, gG, gH, cU, gI, bB, gJ, U, ak, gK, gL int32
	var gM, cV, cW, gN, gO, bC, gP, gQ, gR, aN, aO, aP, gS, gT, gU, gV int32
	var gW, gX, aQ, gY, gZ, g0, cX, g1, u, cY, cZ, g2, aR, g3, g4, g5 int32
	var bD, g6, c0, g7, c1, c2, bE, bF, g8, g9, ha, aS, aT, N, hb, hc int32
	var hd, he, hf, hg, aU, hh, hi, hj, hk, aV, bG, bH, bI, hl, hm, hn int32
	var ho, hp, hq, hr, hs, c3, c4, ht, hu, c5, hv, hw, hx, hy, hz, hA int32
	var hB, aW, hC, hD, hE, c6, hF, V, c7, hG, W, hH, hI, hJ, hK, c8 int32
	var bJ, hL, c9, hM, bK, da, aX, aY, aZ, a0, hN, db, dc, dd, de, hO int32
	var df, hP, hQ, hR, hS, hT, hU, hV, dg, hW, hX, hY, hZ, h0, h1, h2 int32
	var dh, h3, h4, bL, h5, di, dj, h6, h7, h8, h9, ia, ib, ic, dk, id int32
	var ie, ig, ih, ii, ij, ik, v, w, x, y, z, A, B, C, D, E int32
	var F, G, il, im, in, io, ip, iq, k, ir, is, it int32
	var dl, iu, iv, bM, bN, iw, ix, bO, bP, d, e, iy, dm, dn, bQ, do int64
	var dp, O, dq, iz, bR, dr, a1, a2, ds, dt, H, I int64
	n = 0
	dl = 0
	du = m.G1
	if du == 2 {
		goto n
	}
	J = l0
	bS = n
	al = n
	bT = n
	a3 = n
	a4 = n
	X = n
	a5 = n
	a6 = n
	am = n
	an = n
	ao = n
	bM = dl
	bN = dl
o:
	dL = m.G1
	if dL == 2 {
		goto p
	}
	o = n
q:
	dS = m.G1
	if dS == 0 {
		goto r
	}
	a7 = bS
	j = bT
s:
	dT = m.G1
	bW = 0
	if base.B2i32(dT == bW)|base.B2i32(o == bW) != 0 {
		goto t
	}
	c = a3
u:
	eF = m.G1
	if eF == 0 {
		goto v
	}
	au = a7
	R = a4
	p = a5
	q = a6
	bO = bM
	bP = bN
w:
	eI = m.G1
	if eI == 0 {
		goto x
	}
	av = au
y:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	bk = av
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	cq = R
	cr = X
C:
	cs = bk
	f = cq
	ct = cr
D:
	fi = m.G1
	if fi == 0 {
		goto E
	}
	r = ct
	s = am
	t = an
F:
	L = J
	az = cs
	S = al
	l = ao
	d = bO
	e = bP
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
H:
	fW = m.G1
	if fW == 0 {
		goto I
	}
	bs = az
J:
	fX = m.G1
	if fX == 0 {
		goto K
	}
	ag = bs
L:
	fY = m.G1
	if ag != 0 {
		goto M
	}
	cI = 1
N:
	if cI != 0 {
		goto O
	}
	cJ = L
P:
	f3 = m.G1
	if f3 != 0 {
		goto Q
	}
	dm = 16384
	if dm <= e {
		goto R
	}
	dn = e
S:
	cK = base.I32_wrap_i64(dn)
T:
	g = cJ
	aF = cK
U:
	f4 = m.G1
	if f4 == 0 {
		goto V
	}
	aG = S
W:
	f6 = m.G1
	if f6 == 0 {
		goto X
	}
	bu = aF
	aH = aG
Y:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ah = bu
aa:
	gb = m.G1
	if gb == 0 {
		goto ab
	}
	aI = ah
	bw = aH
ac:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(o == 5) != 0 {
		goto ad
	}
	bx = bw
ae:
	gf = m.G1
	if gf == 0 {
		goto af
	}
	aJ = aI
ag:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(o == 6) != 0 {
		goto ah
	}
	u = aJ
ai:
	cY = 0
	if cY < u {
		goto aj
	}
	cZ = cY
ak:
	g2 = m.G1
	if g2 != 0 {
		goto al
	}
	aR = cZ
am:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bD = aR
ao:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	c1 = u
	c2 = bD
	dp = d
aq:
	bE = c1
	bF = c2
	O = dp
h:
	g8 = m.G1
	if g8 == 0 {
		goto ar
	}
	aS = bE
	aT = bF
	N = l
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(o == 8) != 0 {
		goto at
	}
	V = aS
au:
	c7 = 1
	hG = m.G1
	if hG != 0 {
		goto av
	}
	W = base.B2i32(V&c7 == 0)
aw:
	hH = m.G1
	if W|hH == 0 {
		bJ = V >> (uint(c7) % 32)
		goto ax
	}
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(o == 9) != 0 {
		goto ay
	}
	c8 = V
az:
	bJ = c8
ax:
	hL = m.G1
	if hL == 0 {
		goto aA
	}
	da = bJ
	dr = e
aB:
	aX = g
	aY = da
	aZ = W
	a0 = N
	a1 = O
	a2 = dr
d:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	db = aX
	dc = aY
	dd = aZ
	de = a0
	ds = a1
	dt = a2
aD:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(o == 10) != 0 {
		goto aE
	}
aF:
	ik = m.G1
	if ik == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + -64
	dy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	iu = *(*int64)(unsafe.Add(a, uint32(i)+24))
	iv = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	dG = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = dz
	bS = dK
	al = dA
	bT = dB
	a3 = dC
	a4 = dD
	X = dE
	a5 = dF
	a6 = dG
	am = dH
	an = dI
	ao = dJ
	bM = iu
	bN = iv
	goto o
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = G
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = F
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - -64
	m.StepsLeft = b
	return 0
p:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	o = dR
	goto q
r:
	bU = m.G0
	bV = bU - 32
	m.G0 = bV
	a7 = bU
	j = bV
	goto s
t:
	Y = 0
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	ap = 16384
	bX = Y
	bY = Y
	bZ = Y
	b0 = Y
aI:
	d4 = m.G1
	if d4 == 2 {
		goto aJ
	}
	aq = Y
aK:
	eb = m.G1
	if eb == 0 {
		goto aL
	}
	aa = bX
	ab = bY
	ac = bZ
	ar = b0
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
	as = ap
aO:
	eg = m.G1
	b5 = 0
	if base.B2i32(eg == b5)|base.B2i32(aq == b5) != 0 {
		goto aP
	}
	ad = aa
aQ:
	ej = m.G1
	if ej == 0 {
		goto aR
	}
	P = as
	b7 = ad
aS:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	at = b7
aU:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aq == 1) != 0 {
		goto aV
	}
	Q = at
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	a9 = ab
aY:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aq == 2) != 0 {
		goto aZ
	}
	ba = P
a0:
	es = m.G1
	if es == 0 {
		goto a1
	}
a2:
	cb = Q
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		v = J
		w = a7
		x = al
		y = a3
		z = a4
		A = X
		B = a5
		C = a6
		D = am
		E = an
		F = ao
		H = bM
		I = bN
		G = 0
		goto a
	}
	c = cc
	goto u
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ap = dZ
	bX = d3
	bY = d0
	bZ = d1
	b0 = d2
	goto aI
e:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = be
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ar
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	cc = 0
	goto i
aJ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aq = ea
	goto aK
aL:
	ec = m.G0
	b1 = ec - 16
	m.G0 = b1
	b2 = ap + 17
	b3 = 24
	if uint32(b3) < uint32(b2) {
		goto a5
	}
	a8 = b3
a6:
	m.StepsLeft = b - 1
	ed = Fn2931(m, a8)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[16]))
	aa = base.B2i32(ed == 0)
	ab = a8
	ac = b1
	ar = ee
	goto aM
a5:
	a8 = b2
	goto a6
aN:
	if aa != 0 {
		P = ap
		b7 = aa
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b4
	as = b4
	goto aO
aP:
	m.StepsLeft = b - 1
	eh = Fn2814(m, as, ar, 5, ab)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bb = as
		bc = aa
		bd = ab
		be = 0
		goto e
	}
	ad = eh
	goto aQ
aR:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+16))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b6
	cb = ad
	goto a3
aT:
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b8
	at = b8
	goto aU
aV:
	m.StepsLeft = b - 1
	em = Fn2814(m, at, ar, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	en = m.G1
	if en == b9 {
		bb = P
		bc = at
		bd = ab
		be = b9
		goto e
	}
	Q = em
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = P
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	a9 = Q + 16
	goto aY
aZ:
	ca = 1
	m.StepsLeft = b - 1
	eq = Fn2969(m, P, ca)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == ca {
		bb = P
		bc = Q
		bd = a9
		be = 2
		goto e
	}
	ba = eq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(et)
	goto a2
a4:
	m.G0 = ac + 16
	cc = cb
	goto i
v:
	iw = *(*int64)(unsafe.Add(a, uint32(J+24)))
	cd = J + 16
	ix = *(*int64)(unsafe.Add(a, uint32(cd)))
	eG = *(*int32)(unsafe.Add(a, _consts[45]))
	ce = J + 32
	eH = *(*int32)(unsafe.Add(a, uint32(ce)))
	au = eH
	R = eG
	p = cd
	q = ce
	bO = iw
	bP = ix
	goto w
x:
	if au != 0 {
		cs = au
		f = R
		ct = X
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	av = eJ
	goto y
z:
	bf = 0
	eL = m.G1
	if eL == 2 {
		goto a7
	}
	bg = av
	ax = R
	cf = bf
	cg = bf
a8:
	eU = m.G1
	if eU == 2 {
		goto a9
	}
	ch = bf
ba:
	e1 = m.G1
	if e1 == 0 {
		goto bb
	}
	bi = cf
	bj = cg
bc:
	e3 = m.G1
	cj = 0
	if base.B2i32(e3 == cj)|base.B2i32(ch == cj) != 0 {
		goto bd
	}
	cl = ax
be:
	e6 = m.G1
	if e6 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cn = 1
	fg = m.G1
	if fg == cn {
		v = J
		w = av
		x = al
		y = c
		z = R
		A = X
		B = p
		C = q
		D = am
		E = an
		F = ao
		H = bO
		I = bP
		G = cn
		goto a
	}
	bk = cm
	goto A
a7:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	eR = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bg = eQ
	ax = eR
	cf = eT
	cg = eS
	goto a8
bg:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ck
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bi
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	cm = 0
	goto j
a9:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ch = e0
	goto ba
bb:
	e2 = m.G0
	bh = e2 - 16
	m.G0 = bh
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ci
	bi = ci
	bj = bh
	goto bc
bd:
	ck = 0
	m.StepsLeft = b - 1
	e4 = Fn6988(m, bi, bg, ax, ck)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bg
	}
	cl = e4
	goto be
bf:
	m.G0 = bj + 16
	cm = cl
	goto j
B:
	co = *(*int32)(unsafe.Add(a, _consts[46]))
	if bk != 0 {
		goto bh
	}
	cp = co
bi:
	cq = cp
	cr = co
	goto C
bh:
	cp = R
	goto bi
E:
	r = J + 48
	s = J + 4
	t = c + 12
	goto F
G:
	af = 0
	fk = m.G1
	if fk == 2 {
		goto bj
	}
	K = c
	cu = af
	cv = af
	cw = af
bk:
	ft = m.G1
	if ft == 2 {
		goto bl
	}
	bl = af
bm:
	fA = m.G1
	if fA == 0 {
		goto bn
	}
	cx = af
	aC = cu
	bm = cv
	bn = cw
bo:
	fC = m.G1
	if fC == 0 {
		goto bp
	}
	bo = aC
	aD = bn
bq:
	fD = m.G1
	if aD != 0 {
		goto br
	}
	cA = 1
bs:
	bp = 0
	fE = m.G1
	if base.B2i32(fE == bp)|base.B2i32(bl == bp) != 0 {
		goto bt
	}
	cB = bp
bu:
	if cB != 0 {
		goto bv
	}
	bq = bo
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	cC = aD
by:
	cD = bq
	br = cC
bz:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(bl == 1) != 0 {
		goto bA
	}
b:
	fV = m.G1
	if fV == 1 {
		v = L
		w = az
		x = S
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 2
		goto a
	}
	goto H
bj:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aA)))
	fq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	K = fp
	cu = fq
	cv = fs
	cw = fr
	goto bk
k:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = cH
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = K
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bm
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	goto b
bl:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bl = fz
	goto bm
bn:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if aB&8192 == 0 {
		goto b
	}
	if K == 0 {
		goto b
	}
	if K&3 != 0 {
		goto b
	}
	if aB&1073745920 == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cx = base.B2i32(uint32(aB&532676608) < 12582912)
	aC = aB
	bm = fB
	bn = 1
	goto bo
bp:
	if cx != 0 {
		cD = aC
		br = bn
		goto bz
	}
	cy = 127
	cz = int32(uint32(aC)>>22) & cy
	bo = cz
	aD = base.B2i32(cz != cy)
	goto bq
br:
	cA = fD
	goto bs
bt:
	cB = cA
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn1919(m, K)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cF = bo
		cG = aD
		cH = 0
		goto k
	}
	bq = fF
	goto bw
bx:
	m.StepsLeft = b - 1
	fI = Fn1926(m, bq)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+12)))
	cC = fJ
	goto by
bA:
	m.StepsLeft = b - 1
	Fn5875(m, K, bm, 0, br)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fL = m.G1
	if fL == cE {
		cF = cD
		cG = br
		cH = cE
		goto k
	}
	goto b
I:
	iy = *(*int64)(unsafe.Add(a, uint32(p)))
	bs = base.B2i32(0 <= iy)
	goto J
K:
	if bs == 0 {
		g = L
		aF = 16384
		goto U
	}
	ag = base.B2i32(e != 0)
	goto L
M:
	cI = fY
	goto N
O:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(o == 3) != 0 {
		goto bB
	}
	bt = L
bC:
	f2 = m.G1
	if f2 == 0 {
		aX = bt
		aY = ag
		aZ = S
		a0 = l
		a1 = d
		a2 = e
		goto d
	}
	cJ = bt
	goto P
bB:
	m.StepsLeft = b - 1
	f0 = Fn5882(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		v = L
		w = ag
		x = S
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 3
		goto a
	}
	bt = f0
	goto bC
Q:
	cK = ag
	goto T
R:
	dn = dm
	goto S
V:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = f5
	goto W
X:
	if aG != 0 {
		aI = aF
		bw = aG
		goto ac
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	cL = 1
	cM = aF<<(uint(cL)%32) | cL
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	bu = cM
	aH = f7
	goto Y
Z:
	m.StepsLeft = b - 1
	f9 = Fn6978(m, aH, f, 2, j)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		v = g
		w = bu
		x = aH
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 4
		goto a
	}
	ah = f9
	goto aa
ab:
	cN = *(*int32)(unsafe.Add(a, _consts[46]))
	bv = base.B2i32(f != cN)
	if f != cN {
		bE = ah
		bF = bv
		O = d
		goto h
	}
	cO = base.B2i32(ah != 2)
	if ah != 2 {
		bE = cO
		bF = bv
		O = d
		goto h
	}
	aX = g
	aY = cO
	aZ = bv
	a0 = l
	a1 = d
	a2 = e
	goto d
ad:
	m.StepsLeft = b - 1
	gd = Fn5882(m, c, 16384)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		v = g
		w = aI
		x = bw
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 5
		goto a
	}
	bx = gd
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	aJ = j + 8
	goto ag
ah:
	by = 0
	gh = m.G1
	if gh == 2 {
		goto bD
	}
	h = c
	bz = 2338
	bA = aJ
	cP = by
bE:
	gr = m.G1
	if gr == 2 {
		goto bF
	}
	ai = by
bG:
	gy = m.G1
	if gy != 0 {
		goto bH
	}
	aj = base.B2i32(h == 0)
bI:
	gz = m.G1
	gA = m.G1
	if gA != 0 {
		goto bJ
	}
	if aj != 0 {
		U = h
		ak = aj
		goto f
	}
	if h&3 != 0 {
		U = h
		ak = aj
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if aL&2048 != 0 {
		U = h
		ak = aL
		goto f
	}
	aM = aL
	cQ = base.B2i32(aL&16415 != 16389)
bK:
	if cQ != 0 {
		goto bL
	}
	cR = 1
bM:
	if cR != 0 {
		goto bN
	}
	T = aM
bO:
	gF = m.G1
	if gF == 0 {
		goto bP
	}
bQ:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ai == 1) != 0 {
		goto bR
	}
	bB = h
bS:
	gJ = m.G1
	if gJ == 0 {
		goto bT
	}
	U = bB
	ak = T
f:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(ai == 2) != 0 {
		goto bU
	}
bV:
	gM = m.G1
	if gM == 0 {
		goto bW
	}
	cV = U
	cW = ak
bX:
	gN = m.G1
	if gN == 0 {
		goto bY
	}
	bC = cV
bZ:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(ai == 3) != 0 {
		goto b0
	}
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g1 = m.G1
	if g1 == 1 {
		v = g
		w = aJ
		x = bx
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 6
		goto a
	}
	u = cX
	goto ai
bD:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aK)))
	gn = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	h = gm
	bz = gn
	bA = gp
	cP = gq
	goto bE
c:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aP
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	cX = 0
	goto l
bF:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	ai = gx
	goto bG
bH:
	aj = cP
	goto bI
bJ:
	aM = aj
	cQ = by
	goto bK
bL:
	cR = gz
	goto bM
bN:
	gB = m.G1
	cS = 0
	if base.B2i32(gB == cS)|base.B2i32(ai == cS) != 0 {
		goto b3
	}
b4:
	gD = m.G1
	if gD != 0 {
		goto b5
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = gE
b6:
	T = cT
	goto bO
b3:
	m.StepsLeft = b - 1
	Fn5918(m, h)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		aN = h
		aO = aM
		aP = 0
		goto c
	}
	goto b4
b5:
	cT = aM
	goto b6
bP:
	if T&524288 != 0 {
		cV = h
		cW = T
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T | 524288
	goto bQ
bR:
	m.StepsLeft = b - 1
	gH = Fn2502(m, bz, bA, 2315, h)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gI = m.G1
	if gI == cU {
		aN = h
		aO = T
		aP = cU
		goto c
	}
	bB = gH
	goto bS
bT:
	cX = bB
	goto l
bU:
	m.StepsLeft = b - 1
	Fn2455(m, U)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aN = U
		aO = ak
		aP = 2
		goto c
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	gO = *(*int32)(unsafe.Add(a, _consts[9]))
	bC = gO
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2345(m, bC, 16845755, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		aN = bC
		aO = cW
		aP = 3
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cZ = u
	goto ak
al:
	aR = bx
	goto am
an:
	m.StepsLeft = b - 1
	g4 = Fn5882(m, c, aR)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		v = g
		w = u
		x = aR
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 7
		goto a
	}
	bD = g4
	goto ao
ap:
	if u < 0 {
		aX = g
		aY = u
		aZ = bD
		a0 = l
		a1 = d
		a2 = e
		goto d
	}
	c0 = base.B2i32(u == 0)
	if u == 0 {
		db = g
		dc = u
		dd = c0
		de = l
		ds = d
		dt = e
		goto aD
	}
	bQ = 0
	g7 = base.B2i32(d < bQ)
	if d < bQ {
		goto b7
	}
	do = base.I64_extend_i32_u(u)
b8:
	c1 = g7
	c2 = c0
	dp = d + do
	goto aq
b7:
	do = bQ
	goto b8
ar:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	ha = *(*int32)(unsafe.Add(a, _consts[47]))
	aS = g9
	aT = ha
	N = j + 8
	goto as
at:
	hc = m.G1
	if hc == 2 {
		goto b9
	}
	aV = aS
	bG = aT
	bH = 1
	bI = N
ca:
	hl = m.G1
	hm = m.G1
	if hm == 2 {
		goto cb
	}
	c3 = 0
cc:
	if base.B2i32(hl == 0)|base.B2i32(c3 == 0) != 0 {
		goto cd
	}
	c5 = aV
ce:
	hv = m.G1
	if hv == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hF = m.G1
	if hF == 1 {
		v = g
		w = aS
		x = aT
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
		H = O
		I = e
		G = 8
		goto a
	}
	V = c6
	goto au
b9:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aU)))
	hi = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = hh
	bG = hi
	bH = hj
	bI = hk
	goto ca
cg:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bI
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	c6 = 0
	goto m
cb:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	c3 = hs
	goto cc
cd:
	c4 = 1
	m.StepsLeft = b - 1
	ht = Fn7002(m, aV, bG, bH, bI, c4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == c4 {
		goto cg
	}
	c5 = ht
	goto ce
cf:
	c6 = c5
	goto m
av:
	W = aT
	goto aw
ay:
	m.StepsLeft = b - 1
	hJ = Fn4254(m, V)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		v = g
		w = V
		x = W
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
		H = O
		I = e
		G = 9
		goto a
	}
	c8 = hJ
	goto az
aA:
	dq = base.I64_extend_i32_s(bJ)
	iz = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = dq + iz
	bR = e - dq
	c9 = *(*int32)(unsafe.Add(a, _consts[46]))
	hM = base.B2i32(f != c9)
	if f != c9 {
		L = g
		az = hM
		S = W
		l = N
		d = O
		e = bR
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if bK != 0 {
		L = g
		az = bK
		S = W
		l = N
		d = O
		e = bR
		goto g
	}
	da = bK
	dr = bR
	goto aB
aC:
	m.G0 = j + 32
	m.StepsLeft = b
	return 2
aE:
	df = 0
	hP = m.G1
	if hP == 2 {
		goto ch
	}
	dg = df
ci:
	hW = m.G1
	if hW == 2 {
		goto cj
	}
	dh = df
ck:
	h3 = m.G1
	if h3 == 0 {
		goto cl
	}
	bL = dg
cm:
	h5 = m.G1
	di = 0
	if base.B2i32(h5 == di)|base.B2i32(dh == di) != 0 {
		goto cn
	}
co:
	h7 = m.G1
	if h7 == 0 {
		goto cp
	}
cq:
	ij = m.G1
	if ij == 1 {
		v = db
		w = dc
		x = dd
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = de
		H = ds
		I = dt
		G = 10
		goto a
	}
	goto aF
ch:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	dg = hV
	goto ci
cr:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = dj
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dk = 4
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + dk
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = bL
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + dk
	goto cq
cj:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dh = h2
	goto ck
cl:
	h4 = *(*int32)(unsafe.Add(a, _consts[48]))
	bL = h4
	goto cm
cn:
	dj = 0
	m.StepsLeft = b - 1
	Fn2345(m, bL, 16881461, dj)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto cr
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3706(m *base.Module, l0 int32) int32 {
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
	Fn5918(m, c)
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
	aW = base.B2i32(I == 17892528)
	if I == 17892528 {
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
	Fn2371(m, H, 17892528)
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
	ae = 17892528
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
	cC = Fn2826(m, av, as, at, ae)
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
	if af == 17892528 {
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
	Fn2371(m, Q, 17892528)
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
	Fn2372(m, B, 16819401)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[49]))
	ag = c4
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16949004, 0)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[50]))
	ah = c9
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16948702, 0)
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
	Fn2372(m, C, 16819401)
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
	dh = *(*int32)(unsafe.Add(a, _consts[49]))
	aL = dh
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16949004, 0)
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
	Fn2455(m, ac)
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
func Fn3919(m *base.Module, l0 int32, l1 int32) {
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
	b8 = *(*int32)(unsafe.Add(a, _consts[51]))
	a3 = 1
	a4 = base.B2i32(b8 == e)
	B = a2
	goto x
y:
	if a4 != 0 {
		r = a3
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, _consts[23]))
	if e == ca {
		goto L
	}
	cb = *(*int32)(unsafe.Add(a, _consts[52]))
	if e == cb {
		goto M
	}
	cc = *(*int32)(unsafe.Add(a, _consts[53]))
	if e == cc {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, _consts[42]))
	if e == cd {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, _consts[54]))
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
	ci = Fn5919(m, O, P, a6)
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
	cE = Fn2955(m, as, 256, R)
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
	cH = *(*int32)(unsafe.Add(a, _consts[55]))
	au = cH
	goto Y
Z:
	ba = 0
	cJ = m.G1
	if cJ == 2 {
		goto ac
	}
	av = au
	aw = 16963473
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
	c2 = Fn8028(m, av, aw, T)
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
	d0 = Fn7065(m, X, 2865, aD, aD)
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
	d3 = Fn5940(m, Z)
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
	d6 = Fn1972(m)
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
	d9 = Fn1968(m)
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
	bp = Fn1916(m, t)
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
	ef = Fn5896(m, c)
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
	ej = Fn1921(m, c)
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
	eo = Fn5896(m, c)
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
	es = Fn6013(m, c)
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
	eZ = Fn6978(m, f, 3473, aP, aP)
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
	e5 = Fn4425(m, f)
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
	bH = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bH
	aU = bH
	goto ax
ay:
	m.StepsLeft = b - 1
	fk = Fn5001(m)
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
	fp = *(*int32)(unsafe.Add(a, _consts[47]))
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
	fJ = Fn6971(m, I, aW, bO)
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
	f1 = Fn3434(m, 2, aj, d)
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
	f6 = Fn3433(m, v, 2, aZ)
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
	Fn2365(m, 16799572, 0)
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
func Fn3960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, ae, c, g, h, q, bC, bD, af, aq, bE, bF, bG, c1 int32
	var c2, c3, c4, c5, c6, c7, r, c8, c9, bH, bI, bJ, da, bK, db, a1 int32
	var a2, d, v, s, dc, bL, dd, de, j, df, dg, ar, dh, di, as, bM int32
	var bN, bO, N, bP, bQ, w, dj, dk, a3, dl, at, dm, dn, bR, do, au int32
	var dp, dq, dr, bS, ds, dt, av, bT, bU, bV, bW, O, P, aw, du, ax int32
	var dv, dw, ag, bX, dx, bY, bZ, b0, a4, a5, a6, b1, Q, R, dy, dz int32
	var b2, b3, dA, a7, ay, dB, dC, dD, dE, dF, dG, b4, dH, dI, ah, ai int32
	var dJ, dK, dL, dM, dN, dO, dP, a8, dQ, b5, dR, b6, b7, dS, dT, a9 int32
	var dU, az, dV, dW, ba, dX, dY, b8, dZ, b9, d0, ca, cb, cc, d1, d2 int32
	var d3, d4, d5, d6, cd, d7, d8, d9, bb, ea, ce, aA, aj, eb, cf, ec int32
	var ed, ee, i, ef, eg, l, cg, k, t, S, u, eh, ak, aB, ei, T int32
	var aC, aD, al, am, an, ch, ci, cj, ck, bc, aE, aF, aG, aH, ej, ao int32
	var U, ap, bd, aI, aJ, ek, be, aK, aL, aM, cl, bf, bg, cm, cn, n int32
	var aN, x, aO, aP, aQ, aR, aS, V, el, co, aT, em, cp, aU, bh, aV int32
	var aW, en, aX, bi, cq, eo, cr, cs, ct, cu, W, X, y, Y, Z, aa int32
	var ab, z, ac, ad, ep, bj, eq, er, es, et, eu, bk, ev, ew, ex, o int32
	var cv, bl, ey, ez, eA, eB, eC, eD, eE, bm, eF, eG, cw, cx, eH, bn int32
	var bo, eI, cy, bp, eJ, eK, A, eL, bq, eM, eN, eO, eP, cz, eQ, cA int32
	var cB, eR, cC, cD, cE, eS, eT, eU, eV, eW, eX, br, eY, eZ, e0, bs int32
	var e1, bt, e2, e3, e4, e5, e6, e7, e8, aY, e9, fa, fb, fc, bu, bv int32
	var bw, bx, fd, fe, ff, fg, fh, fi, fj, by, fk, fl, bz, fm, fn, aZ int32
	var bA, fo, cF, cG, fp, fq, bB, fr, cH, fs, ft, cI, cJ, fu, fv, fw int32
	var fx, fy, fz, a0, fA, fB, fC, fD, fE, B, C, D, E, F, G, H int32
	var I, J, K, L, fF, fG, fH, fI, fJ, fK, f, fL, fM, fN int32
	_ = en
	p = 0
	cK = m.G1
	if cK == 2 {
		goto n
	}
	ae = l0
	c = l1
	g = l2
	h = l3
	q = l4
	bC = p
	bD = p
	af = p
	aq = p
	bE = p
	bF = p
	bG = p
o:
	c1 = m.G1
	if c1 == 2 {
		goto p
	}
	r = p
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	a1 = bC
	a2 = bD
	d = bE
	v = bF
	s = bG
s:
	dc = m.G1
	bL = 0
	if base.B2i32(dc == bL)|base.B2i32(r == bL) != 0 {
		goto t
	}
	j = a2
u:
	df = m.G1
	if df == 0 {
		goto v
	}
	ar = a1
w:
	dh = m.G1
	if dh == 0 {
		goto x
	}
	bO = ar
	N = af
	bP = aq
y:
	bQ = bO
	w = bP
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto A
	}
	at = bQ
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
	au = at
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	bS = au
F:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	bV = bS
	bW = w
H:
	O = bV
	P = N
	aw = bW
c:
	du = m.G1
	if du != 0 {
		goto I
	}
	ax = 0
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	b1 = g
	Q = h
	R = ax
L:
	dy = m.G1
	if dy|q == 0 {
		goto M
	}
	a7 = b1
	ay = q
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
	ce = a7
P:
	aA = ce
	aj = ay
Q:
	eb = m.G1
	if R != 0 {
		goto R
	}
	cf = 1
S:
	if cf == 0 {
		aE = aA
		aF = Q
		aG = aj
		aH = R
		goto d
	}
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(r == 4) != 0 {
		goto T
	}
	i = R
U:
	ef = m.G1
	if ef == 0 {
		goto V
	}
	aE = aA
	aF = Q
	aG = aj
	aH = i
d:
	ej = m.G1
	if ej == 0 {
		goto W
	}
	ao = aE
	U = aF
	ap = aG
	bd = O
	aI = aH
	aJ = s
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	n = ao
	aN = U
	x = ap
	aO = bd
	aP = j
	aQ = P
	aR = aI
	aS = d
	V = aJ
e:
	el = m.G1
	if el == 0 {
		goto Z
	}
	ct = c
	cu = aN
aa:
	W = ct
	X = n
	y = cu
	Y = x
	Z = aO
	aa = aP
	ab = aQ
	z = aR
	ac = aS
	ad = V
b:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(r == 5) != 0 {
		goto ab
	}
	bt = W
ac:
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
ae:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(r == 6) != 0 {
		goto af
	}
ag:
	fE = m.G1
	if fE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 48
	cO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = cP
	c = c0
	g = cQ
	h = cR
	q = cS
	bC = cT
	bD = cU
	af = cV
	aq = cW
	bE = cX
	bF = cY
	bG = cZ
	goto o
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = L
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = K
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 48
	m.StepsLeft = b
	return 0
p:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	r = c7
	goto q
r:
	c9 = m.G0
	bH = c9 - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = bI << 2
	da = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bK = bJ + da
	db = *(*int32)(unsafe.Add(a, uint32(bK)))
	a1 = bJ
	a2 = bK
	d = db
	v = bH
	s = bI
	goto s
t:
	m.StepsLeft = b - 1
	dd = Fn3965(m, ae, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		B = c
		C = g
		D = h
		E = q
		F = a1
		G = a2
		H = af
		I = aq
		J = d
		K = s
		L = 0
		goto a
	}
	j = dd
	goto u
v:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ar = base.B2i32(dg != 142)
	goto w
x:
	if ar != 0 {
		O = ar
		P = af
		aw = aq
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	as = di + 1
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = base.B2i32(uint32(bM) <= uint32(as))
	if uint32(bM) <= uint32(as) {
		O = bN
		P = af
		aw = as
		goto c
	}
	bO = bN
	N = g + 4
	bP = as
	goto y
A:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	a3 = *(*int32)(unsafe.Add(a, uint32(dk+w<<2)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if dl != 142 {
		O = a3
		P = N
		aw = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	at = a3
	goto B
C:
	m.StepsLeft = b - 1
	dn = Fn3965(m, ae, at, c)
	a = m.M
	b = m.StepsLeft
	bR = 1
	do = m.G1
	if do == bR {
		B = c
		C = g
		D = h
		E = q
		F = at
		G = j
		H = N
		I = w
		J = d
		K = s
		L = bR
		goto a
	}
	au = dn
	goto D
E:
	m.StepsLeft = b - 1
	dq = Fn5990(m, j, au)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		B = c
		C = g
		D = h
		E = q
		F = au
		G = j
		H = N
		I = w
		J = d
		K = s
		L = 2
		goto a
	}
	bS = dq
	goto F
G:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	av = dt + 1
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = base.B2i32(uint32(av) < uint32(bT))
	if uint32(av) < uint32(bT) {
		bQ = bU
		w = av
		goto z
	}
	bV = bU
	bW = av
	goto H
I:
	ax = aw
	goto J
K:
	if s != 0 {
		a4 = g
		a5 = h
		a6 = ax
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = dw + 1
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = base.B2i32(ag != bX)
	if ag != bX {
		a4 = dx
		a5 = ag
		a6 = ax
		goto i
	}
	bY = 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	b0 = base.B2i32(bZ == 48)
	if bZ == 48 {
		aE = b0
		aF = ag
		aG = q
		aH = bY
		goto d
	}
	a4 = b0
	a5 = ag
	a6 = bY
i:
	b1 = a4
	Q = a5
	R = a6
	goto L
M:
	dz = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dz+336)))
	b3 = base.B2i32(base.B2i32(b2 == 18021532) == 0)
	if base.B2i32(b2 == 18021532) == 0 {
		aA = b3
		aj = q
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, _consts[57]))
	a7 = b3
	ay = dA
	goto N
O:
	dC = m.G1
	if dC == 2 {
		goto ai
	}
	ah = j
	ai = ay
aj:
	dJ = m.G1
	if dJ == 2 {
		goto ak
	}
	a8 = 0
al:
	dQ = m.G1
	if ai != 0 {
		goto am
	}
	b5 = 1
an:
	if b5 != 0 {
		goto ao
	}
	az = ah
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	ba = ai
ar:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(a8 == 1) != 0 {
		goto as
	}
	b9 = az
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ea = m.G1
	if ea == 1 {
		B = c
		C = a7
		D = Q
		E = ay
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 3
		goto a
	}
	ce = bb
	goto P
ai:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(b4)))
	dI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ah = dH
	ai = dI
	goto aj
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = cc
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ca
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bb = 0
	goto f
ak:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a8 = dP
	goto al
am:
	b5 = dQ
	goto an
ao:
	dR = m.G1
	b6 = 0
	if base.B2i32(dR == b6)|base.B2i32(a8 == b6) != 0 {
		goto av
	}
	a9 = ah
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	az = a9
	goto ap
av:
	b7 = 0
	m.StepsLeft = b - 1
	dS = Fn1948(m, ah, b7)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ca = ah
		cb = ai
		cc = b7
		goto j
	}
	a9 = dS
	goto aw
ax:
	bb = a9
	goto f
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(ai+68)))
	ba = dW & 16777215
	goto ar
as:
	m.StepsLeft = b - 1
	dY = Fn1948(m, az, ba)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dZ = m.G1
	if dZ == b8 {
		ca = az
		cb = ba
		cc = b8
		goto j
	}
	b9 = dY
	goto at
au:
	bb = b9
	goto f
R:
	cf = eb
	goto S
T:
	m.StepsLeft = b - 1
	ed = Fn5319(m, j)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		B = c
		C = aA
		D = Q
		E = aj
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 4
		goto a
	}
	i = ed
	goto U
V:
	eg = base.B2i32(i == 2)
	if i == 2 {
		aE = eg
		aF = Q
		aG = aj
		aH = i
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	cg = 8
	k = *(*int32)(unsafe.Add(a, uint32(d+cg)))
	t = *(*int32)(unsafe.Add(a, uint32(c+60)))
	S = *(*int32)(unsafe.Add(a, uint32(t+cg)))
	u = *(*int32)(unsafe.Add(a, uint32(c+112)))
	eh = *(*int32)(unsafe.Add(a, uint32(S+u<<2)))
	if uint32(k) < uint32(eh) {
		ao = k
		U = u
		ap = l
		bd = S
		aI = i
		aJ = t
		goto X
	}
	ak = u + 1
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ak) < uint32(aB) {
		goto ay
	}
az:
	W = c
	X = k
	y = u + l
	Y = l
	Z = S
	aa = ak
	ab = aB
	z = i
	ac = d
	ad = t
	goto b
aA:
	T = u + 9
	if uint32(T) < uint32(aB) {
		goto aB
	}
	aC = aB
aC:
	if uint32(aC) <= uint32(ak) {
		n = k
		aN = u
		x = l
		aO = S
		aP = ak
		aQ = aC
		aR = i
		aS = T
		V = t
		goto e
	}
	aD = aC - 1
	al = u
	am = S + u<<2 + 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(k) < uint32(an) {
		goto aE
	}
	if k == an {
		goto aF
	}
	ck = am + 4
	bc = al + 1
	if aD != bc {
		al = bc
		am = ck
		goto aD
	}
	n = k
	aN = bc
	x = l
	aO = ck
	aP = an
	aQ = aD
	aR = i
	aS = T
	V = t
	goto e
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(ak<<2+S)))
	if uint32(ei) <= uint32(k) {
		goto aA
	}
	goto az
aB:
	aC = T
	goto aC
aE:
	ch = c + 112
	*(*int32)(unsafe.Add(a, uint32(ch))) = al
	W = ch
	X = k
	y = al + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
aF:
	ci = c + 112
	cj = al + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	W = ci
	X = k
	y = cj + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
W:
	m.G0 = v + 16
	m.StepsLeft = b
	return j
Y:
	be = U - 8
	if uint32(U) < uint32(be) {
		goto aG
	}
	aK = be
aH:
	aL = U
	aM = bd + U<<2 - 4
	cl = be
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aL) <= uint32(aK) {
		n = ao
		aN = aL
		x = ap
		aO = aM
		aP = cl
		aQ = aK
		aR = aI
		aS = d
		V = aJ
		goto e
	}
	bf = aL - 1
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	cm = aM - 4
	if uint32(ao) < uint32(bg) {
		aL = bf
		aM = cm
		cl = bg
		goto aI
	}
	cn = c + 112
	*(*int32)(unsafe.Add(a, uint32(cn))) = bf
	W = cn
	X = ao
	y = bf + ap
	Y = ap
	Z = cm
	aa = bg
	ab = aK
	z = aI
	ac = d
	ad = aJ
	goto b
aG:
	aK = 0
	goto aH
Z:
	co = 8
	aT = v + co
	em = *(*int32)(unsafe.Add(a, uint32(V)))
	cp = *(*int32)(unsafe.Add(a, uint32(V+co)))
	aU = 0
	bh = em - 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(uint32(bh-aU)>>1) + aU
	aW = *(*int32)(unsafe.Add(a, uint32(cp+aV<<2)))
	if n == aW {
		goto aK
	}
	en = base.B2i32(uint32(aW) < uint32(n))
	if uint32(aW) < uint32(n) {
		goto aL
	}
	aX = aU
aM:
	if uint32(aW) < uint32(n) {
		goto aN
	}
	bi = aV - 1
aO:
	if uint32(aX) <= uint32(bi) {
		aU = aX
		bh = bi
		goto aJ
	}
	cq = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cq + x
	eo = *(*int32)(unsafe.Add(a, uint32(cp+cq<<2)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = n - eo
aP:
	cr = c + 112
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs - x
	ct = cr
	cu = cs
	goto aa
aK:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = x + aV
	goto aP
aL:
	aX = aV + 1
	goto aM
aN:
	bi = bh
	goto aO
ab:
	bj = 0
	eq = m.G1
	if eq == 2 {
		goto aQ
	}
	o = z
	cv = bj
	bl = bj
aR:
	ey = m.G1
	if ey == 2 {
		goto aS
	}
	bm = bj
aT:
	eF = m.G1
	if eF == 0 {
		goto aU
	}
	bo = cv
aV:
	eI = m.G1
	cy = 0
	if base.B2i32(eI == cy)|base.B2i32(bm == cy) != 0 {
		goto aW
	}
	A = bo
aX:
	eL = m.G1
	if eL != 0 {
		goto aY
	}
	bq = base.B2i32(A == 0)
aZ:
	eM = m.G1
	if eM == 0 {
		goto a0
	}
a1:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(bm == 1) != 0 {
		goto a2
	}
	cA = A
a3:
	cB = cA
a4:
	eR = m.G1
	if eR == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e1 = m.G1
	if e1 == 1 {
		B = W
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 5
		goto a
	}
	bt = bs
	goto ac
aQ:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bk)))
	ew = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	o = ev
	cv = ex
	bl = ew
	goto aR
k:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cE
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(br))) = o
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cD
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bs = 0
	goto g
aS:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bm = eE
	goto aT
aU:
	eG = base.B2i32(o == 0)
	if o == 0 {
		bn = eG
		goto h
	}
	cw = o & 3
	if cw != 0 {
		bn = cw
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	eH = base.B2i32(cx&31 != 5)
	if cx&31 != 5 {
		bn = eH
		goto h
	}
	bs = o
	goto g
h:
	bo = bn
	goto aV
aW:
	bp = 0
	m.StepsLeft = b - 1
	eJ = Fn6978(m, o, 3473, bp, bp)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cC = bo
		cD = bl
		cE = bp
		goto k
	}
	A = eJ
	goto aX
aY:
	bq = bl
	goto aZ
a0:
	if bq != 0 {
		goto l
	}
	if A&3 != 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if eN&31 == 5 {
		cB = A
		goto a4
	}
l:
	goto a1
a2:
	m.StepsLeft = b - 1
	eP = Fn4425(m, o)
	a = m.M
	b = m.StepsLeft
	cz = 1
	eQ = m.G1
	if eQ == cz {
		cC = A
		cD = bq
		cE = cz
		goto k
	}
	cA = eP
	goto a3
a5:
	bs = cB
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	goto ae
af:
	e4 = m.G1
	if e4 == 2 {
		goto a6
	}
	bu = ae
	bv = y
	bw = 16960550
	bx = v
a7:
	fd = m.G1
	if fd == 2 {
		goto a8
	}
	by = 0
a9:
	fk = m.G1
	if fk == 0 {
		goto ba
	}
	aZ = bu
	bA = bx
bb:
	fo = m.G1
	cF = 0
	if base.B2i32(fo == cF)|base.B2i32(by == cF) != 0 {
		goto bc
	}
	bB = aZ
bd:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(by == 1) != 0 {
		goto be
	}
bf:
	ft = m.G1
	if ft == 0 {
		goto bg
	}
bh:
	fD = m.G1
	if fD == 1 {
		B = bt
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 6
		goto a
	}
	goto ag
a6:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bu = e9
	bv = fa
	bw = fb
	bx = fc
	goto a7
m:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cI
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bA
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	goto bh
a8:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	by = fj
	goto a9
ba:
	fl = m.G0
	bz = fl - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bx
	m.StepsLeft = b - 1
	fm = Fn4020(m, bu)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aZ = fm
	bA = fn
	goto bb
bc:
	cG = 0
	m.StepsLeft = b - 1
	fp = Fn2344(m, 2, aZ, bv, -1, cG, bw, bA)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		cI = aZ
		cJ = cG
		goto m
	}
	bB = fp
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2474(m, bB)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fs = m.G1
	if fs == cH {
		cI = bB
		cJ = cH
		goto m
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ct = Fn3822(m, s, c, z)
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
	cz = Fn3829(m, Y, c, z)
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
	cU = *(*int32)(unsafe.Add(a, _consts[23]))
	aC = cU
	goto aF
aG:
	m.StepsLeft = b - 1
	cW = Fn1414(m, aC, ab)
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
	dg = Fn3980(m, D, ad, z)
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
	dl = Fn1428(m, E, F)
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
	dp = Fn5012(m, E)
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
	du = *(*int32)(unsafe.Add(a, _consts[58]))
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
	dP = Fn2815(m, al, 8, am)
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
	bF = 17891680
a3:
	aO = bF
	aP = y + 16
	goto aV
a2:
	bF = 17891568
	goto a3
aW:
	m.StepsLeft = b - 1
	dV = Fn5804(m, aP, aO, O)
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
	ei = Fn3980(m, w, as, z)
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
	en = Fn3980(m, w, at, z)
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
	er = Fn3127(m, G, I, X)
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
	ev = Fn5012(m, G)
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
func Fn3996(m *base.Module, l0 int32) int32 {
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
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	Z = cn
	aa = x
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16929902, aa)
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
	cT = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = cT
	af = z
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16929902, af)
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
	dp = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = dp
	aj = C
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16929858, aj)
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
	Fn2443(m, 16884827, i)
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
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	eC = Fn1414(m, cm, aw)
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
	fj = Fn2965(m, aC, ac, 4, aB)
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
	fn = Fn4430(m, i)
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
	fE = Fn1476(m, aG, aH)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	f7 = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[59])) = bP
	goto bk
a7:
	cZ = 0
	m.StepsLeft = b - 1
	gb = Fn7116(m, r, aL, cZ, cZ, r)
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
	gf = Fn5960(m, aM)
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
	gZ = Fn5882(m, h, bY)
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
	g2 = Fn4430(m, aO)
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
	hA = Fn1919(m, j)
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
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	if aV == u {
		L = j
		U = aV
		V = u
		W = ah
		goto c
	}
	m.StepsLeft = b - 1
	dv = Fn1972(m)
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
	hF = Fn5896(m, j)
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
	hI = Fn1926(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hJ = Fn1926(m, ai)
	a = m.M
	b = m.StepsLeft
	aW = hJ
	aX = hI
	goto bZ
b0:
	m.StepsLeft = b - 1
	hL = Fn5920(m, j, aX, aW)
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
	hO = Fn2636(m, L)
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
	hR = Fn5926(m, aY)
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
	im = Fn2659(m, a0, b3, b4, dD)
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
	iC = Fn5880(m, a3)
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
	iK = Fn1428(m, k, bb)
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
func Fn4122(m *base.Module, l0 int32) int32 {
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
	cS = Fn3840(m, U, V, a6)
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
	cX = Fn3843(m, U, V, au)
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
	W = 16914421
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
	bi = 16976656
	if z == 0 {
		Y = bi
		goto f
	}
	aA = bi
	goto as
at:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	dz = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dz
	dA = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(dA)
	Z = f + 4
	goto ax
ay:
	m.StepsLeft = b - 1
	dC = Fn5883(m, Z)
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
	dG = Fn5867(m, 18654384, aa, aC)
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
	dW = Fn3112(m, k, y)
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
	ei = Fn1921(m, ac)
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
	em = Fn2659(m, ae, ac, aK, aL)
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
	eA = Fn5880(m, y)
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
	eD = Fn5880(m, D)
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
	eG = Fn3127(m, k, N, ag)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	fc = *(*int32)(unsafe.Add(a, _consts[38]))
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
	ff = Fn6546(m, ap)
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
	fi = Fn3127(m, ao, am, aq)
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
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 18620168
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
	fm = Fn2500(m, 2477, aQ, al)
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
	Fn2365(m, 16883477, R)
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
	fZ = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	aY = fZ
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2494(m, aY, Q)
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
func Fn4887(m *base.Module, l0 int32, l1 int32) int32 {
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
	var bO, Y, eV, eW, eX, eY, eZ, e0, Z, e1, e2, e3, e4, aN, aO, aa int32
	var aP, e5, e6, e7, e8, e9, fa, fb, fc, bP, bQ, fd, fe, bR, ff, fg int32
	var fh, fi, fj, fk, fl, ab, fm, fn, fo, bS, bT, fp, bU, fq, bV, ac int32
	var aQ, fr, bW, bX, aR, aS, fs, bY, ft, aT, fu, bZ, fv, ad, F, p int32
	var fw, fx, ae, fy, fz, fA, b0, b1, fB, af, fC, fD, fE, fF, fG, fH int32
	var ag, fI, fJ, fK, fL, aU, aV, ah, aW, fM, fN, fO, fP, fQ, fR, fS int32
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
	dl = *(*int32)(unsafe.Add(a, _consts[14]))
	N = dl
	O = bm ^ B - bm
	goto aH
aI:
	av = 1
	m.StepsLeft = b - 1
	dn = Fn1604(m, N, av, av)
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
	dU = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = dU
	R = bx ^ C - bx
	goto aX
aY:
	aB = 1
	m.StepsLeft = b - 1
	dW = Fn1604(m, Q, aB, aB)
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
	eb = *(*int32)(unsafe.Add(a, _consts[61]))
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
	eu = Fn6990(m, U, aG, aH, aI, 10, bI)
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
	aN = Y
	aO = 0
	aa = 2943
	aP = -1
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
	aN = e2
	aO = e4
	aa = e1
	aP = e3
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
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aO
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
	fd = Fn6445(m, aa, aN, aP, aO, bQ)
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
	fz = Fn6366(m, ae, 0)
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
	aU = af
	aV = 0
	ah = 2943
	aW = -1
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
	aU = fJ
	aV = fL
	ah = fI
	aW = fK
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
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aV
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
	fU = Fn6445(m, ah, aU, aW, aV, b3)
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
		gf = *(*int32)(unsafe.Add(a, _consts[62]))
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
	ao = 17997804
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
	gF = Fn2826(m, a5, a2, a3, ao)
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
	gW = Fn4430(m, q)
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
func Fn4983(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = 17998848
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
	cA = Fn2826(m, ai, af, ag, U)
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
	Fn2819(m, d, K)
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
	cV = Fn2944(m, 12)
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
	dp = Fn5821(m, L, av, aw)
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
	bo = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[63])))
	bp = bo
	bq = bo << 2
	goto aZ
aT:
	m.StepsLeft = b - 1
	d5 = Fn2944(m, D)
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
	d8 = Fn2944(m, 24)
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
	er = Fn5821(m, k, j, e)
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
	Fn2967(m, ev)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, k)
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
	Fn2967(m, eE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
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
	eH = Fn4430(m, d)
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
	eL = *(*int32)(unsafe.Add(a, _consts[64]))
	aO = eL
	goto s
t:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16877997, 0)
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
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	H = bx
	goto n
o:
	m.StepsLeft = b - 1
	bz = Fn4983(m, H, d)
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
	bE = *(*int32)(unsafe.Add(a, _consts[65]))
	K = bE
	goto v
w:
	m.StepsLeft = b - 1
	bG = Fn4983(m, K, d)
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
	Fn2819(m, c, z)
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
	bS = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cf = Fn2944(m, 20)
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
	al = 3044
	am = Q
	an = 3045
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
	cV = Fn2501(m, ap, al, am, an, S)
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
	da = *(*int32)(unsafe.Add(a, _consts[64]))
	at = da
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16877997, 0)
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
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dp = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = dp
	goto aC
aD:
	m.StepsLeft = b - 1
	dr = Fn1414(m, aP, an)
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
	d9 = Fn5976(m, av, aW, aw)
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
	Fn5962(m, ax, av)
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
	ep = Fn1428(m, e, G)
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
	et = Fn5403(m, c, ay)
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
	eX = Fn5976(m, aF, a6, aG)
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
	Fn5962(m, aH, aF)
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
	fd = Fn1428(m, e, J)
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
	fj = Fn5404(m, c, aI, e)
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
	fo = *(*int32)(unsafe.Add(a, _consts[42]))
	aN = fo
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16887532, 0)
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
	ft = *(*int32)(unsafe.Add(a, _consts[42]))
	aO = ft
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16887532, 0)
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
	fy = *(*int32)(unsafe.Add(a, _consts[42]))
	bC = fy
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, bC, 16887532, 0)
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
func Fn5415(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn8209(m, w)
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
	y = Fn8209(m, L)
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
	z = Fn8209(m, P)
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
	b6 = Fn5806(m, 18002648, B)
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
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3308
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
	aa = 3309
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
	cv = Fn5833(m, Z, 3470, ae, ac, ae)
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
	Fn2967(m, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, g)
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
	ah = Fn8209(m, 400)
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
	c3 = Fn5415(m, q, r)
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
	Fn8210(m, q)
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
	do = Fn5834(m, al, 3307, bd)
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
	Fn5815(m, be)
	a = m.M
	b = m.StepsLeft
	goto c
a8:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto m
M:
	dD = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn8210(m, dD)
	a = m.M
	b = m.StepsLeft
	goto e
N:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn8210(m, dF)
	a = m.M
	b = m.StepsLeft
	goto f
O:
	dH = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn8210(m, dH)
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
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5822(m, e)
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
	cL = Fn5823(m, e, aZ, x, aa)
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
func Fn6058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dk = Fn4254(m, X)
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
	Fn7006(m, aX, aW, bL, aS)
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
	ee = Fn5956(m, c)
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
	eB = Fn1919(m, aw)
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
	eE = *(*int32)(unsafe.Add(a, _consts[66]))
	if eE <= bY {
		a4 = 0
		goto k
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bY<<4)+uint32(_consts[67])))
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
	eS = Fn5463(m, ac, C, H, ax)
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
	fg = Fn5310(m, aB, a5, a6, a7, b9, ca)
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
	f5 = *(*int32)(unsafe.Add(a, _consts[14]))
	aF = f5
	aG = ct ^ ae - ct
	goto bD
bE:
	bf = 1
	m.StepsLeft = b - 1
	f7 = Fn1604(m, aF, bf, bf)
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
	gr = Fn4447(m, O, 5, 16845851, 3377)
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
	gv = Fn6177(m, N, P, L)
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
	gP = *(*int32)(unsafe.Add(a, _consts[14]))
	aI = gP
	aJ = cI ^ af - cI
	goto bT
bU:
	bn = 1
	m.StepsLeft = b - 1
	gR = Fn1604(m, aI, bn, bn)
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
	Fn6954(m, ag, cP, 2)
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
	ha = *(*int32)(unsafe.Add(a, _consts[68]))
	br = ha
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, br, 16779224, B)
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
func Fn6087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bE = Fn6184(m, N, O, 8192)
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
	bK = Fn1919(m, c)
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
	bN = *(*int32)(unsafe.Add(a, _consts[66]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[67])))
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
	aH = *(*int32)(unsafe.Add(a, _consts[57]))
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
	bZ = *(*int32)(unsafe.Add(a, _consts[57]))
	b0 = *(*int32)(unsafe.Add(a, _consts[16]))
	U = b0
	V = aJ
	W = bY
	w = bZ
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[69]))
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
	b2 = Fn5881(m, U, V, W, w)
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
	b8 = Fn1919(m, c)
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
	Fn5918(m, q)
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
	cv = Fn1941(m, X)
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
	Fn1947(m, q, X)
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
	Fn2455(m, q)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[57]))
	c5 = *(*int32)(unsafe.Add(a, _consts[16]))
	af = c5
	ag = c3
	y = c4
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn5881(m, af, 0, ag, y)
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
	Fn6185(m, c, F, G, h)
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
	df = Fn6186(m, c, ah, h)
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
	dk = *(*int32)(unsafe.Add(a, _consts[70]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16807987, p)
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
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bE = Fn6184(m, N, O, 16384)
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
	bK = Fn1919(m, c)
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
	bN = *(*int32)(unsafe.Add(a, _consts[66]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[67])))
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
	aH = *(*int32)(unsafe.Add(a, _consts[57]))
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
	bZ = *(*int32)(unsafe.Add(a, _consts[57]))
	b0 = *(*int32)(unsafe.Add(a, _consts[16]))
	U = b0
	V = aJ
	W = bY
	w = bZ
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[69]))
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
	b2 = Fn5881(m, U, V, W, w)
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
	b8 = Fn1919(m, c)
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
	Fn5918(m, q)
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
	cv = Fn1941(m, X)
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
	Fn1947(m, q, X)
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
	Fn2455(m, q)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[57]))
	c5 = *(*int32)(unsafe.Add(a, _consts[16]))
	af = c5
	ag = c3
	y = c4
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn5881(m, af, 0, ag, y)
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
	Fn6185(m, c, F, G, h)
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
	df = Fn6186(m, c, ah, h)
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
	dk = *(*int32)(unsafe.Add(a, _consts[70]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16807987, p)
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
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cG = Fn1919(m, c)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[66]))
	if cJ <= bv {
		aY = 0
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[67])))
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
	cR = Fn4447(m, C, 5, 16845851, 3377)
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
	cW = Fn1953(m, c, H)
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
	Fn6198(m, H, D, E, y, v, x)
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
	c5 = Fn1919(m, c)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[66]))
	if c8 <= bN {
		bc = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[67])))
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
	df = Fn6199(m, V, F, I, as, at, au)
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
	dl = Fn6200(m, c, Y, F, I, X, Z, aa)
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
	dM = Fn5956(m, aC)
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
	dR = Fn1962(m, P, z, aD, bg)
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
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[71]))))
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
	ed = Fn6202(m, c, aI, L, K)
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
	eh = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = eh
	goto at
au:
	m.StepsLeft = b - 1
	ej = Fn5911(m, aQ, c)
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
	eo = Fn5976(m, c, T, aS)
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
	Fn5962(m, aT, c)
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
func Fn6193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bL, bM, bN, bO, bP, y, bQ, bR, bS, bT, bU, f, d, z, A int32
	var B, bV, bW, bX, bY, bZ, b0, b1, n, b2, b3, b4, aW, aX, b5, aY int32
	var aZ, b6, b7, e, b8, O, b9, aj, ca, cb, cc, a0, C, P, cd, a1 int32
	var ak, ce, a2, a3, al, a4, Q, cf, am, cg, ch, a5, R, an, ci, cj int32
	var S, ck, cl, cm, cn, co, cp, o, cq, cr, cs, ct, cu, cv, a6, h int32
	var a7, p, ao, ap, cw, cx, cy, cz, cA, cB, cC, D, cD, cE, a8, a9 int32
	var cF, q, cG, i, cH, cI, cJ, cK, ba, cL, cM, aq, cN, bb, cO, ar int32
	var cP, cQ, bc, r, cR, cS, bd, cT, cU, be, bf, as, cV, cW, at, T int32
	var j, cX, bg, bh, cY, cZ, c, c0, E, c1, c2, bi, c3, c4, s, t int32
	var c5, au, c6, c7, c8, c9, da, db, dc, bj, dd, de, g, df, dg, bk int32
	var dh, di, dj, bl, dk, bm, dl, dm, dn, do, bn, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, U, dy, dz, dA, dB, dC, V, dD, dE, dF, dG, av int32
	var bo, bp, bq, dH, dI, dJ, dK, dL, dM, dN, br, dO, dP, aw, F, dQ int32
	var k, dR, dS, dT, dU, dV, dW, bs, dX, dY, ax, dZ, bt, d0, ay, d1 int32
	var W, az, aA, aB, d2, bu, bv, d3, d4, d5, d6, d7, d8, d9, ea, X int32
	var eb, ec, ed, ee, ef, Y, Z, aa, ab, ac, eg, eh, ei, ej, ek, el int32
	var u, em, en, eo, bw, ep, aC, eq, aD, aE, aF, er, bx, ad, es, et int32
	var eu, ev, ew, ae, ex, ey, ez, eA, aG, by, bz, bA, eB, eC, eD, eE int32
	var eF, eG, eH, bB, eI, eJ, aH, G, eK, l, eL, eM, eN, eO, eP, eQ int32
	var bC, eR, eS, aI, eT, bD, eU, aJ, eV, af, aK, aL, aM, eW, bE, bF int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, ag, e5, e6, e7, e8, e9, aN, aO int32
	var ah, aP, fa, fb, fc, fd, fe, ff, v, fg, fh, fi, fj, fk, fl, ai int32
	var aQ, aR, aS, aT, aU, fm, fn, fo, fp, fq, fr, fs, ft, bG, fu, fv int32
	var bH, fw, fx, fy, fz, fA, fB, fC, w, fD, fE, fF, bI, fG, bJ, aV int32
	var fH, H, I, J, K, L, fI, fJ, fK, fL, fM, fN, N, fO, fP, fQ int32
	var bK, fR, fS int64
	x = 0
	bL = m.G1
	if bL == 2 {
		goto u
	}
	f = l0
	d = l1
	z = l2
	A = l3
	B = l4
v:
	bV = m.G1
	if bV == 2 {
		goto w
	}
	n = x
x:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = base.B2i32(b4&31 != 5)
z:
	if aW != 0 {
		goto A
	}
	aX = 1
B:
	if aX != 0 {
		goto C
	}
	aN = f
	aO = d
	ah = z
	aP = A
D:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(n == 4) != 0 {
		goto E
	}
	bJ = ah
F:
	aV = bJ
j:
	fH = m.G1
	if fH == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f = bQ
	d = bR
	z = bS
	A = bT
	B = bU
	goto v
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = L
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(N))) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = B
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	m.StepsLeft = b
	return 0
w:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto x
y:
	aW = 0
	goto z
A:
	aX = b2
	goto B
C:
	b5 = m.G1
	aY = 0
	if base.B2i32(b5 == aY)|base.B2i32(n == aY) != 0 {
		goto H
	}
	e = z
I:
	b8 = m.G1
	if b8 == 0 {
		goto J
	}
	O = A
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	aj = O
M:
	ca = m.G1
	if ca == 0 {
		goto N
	}
	Q = aj
O:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
	a5 = d
Q:
	R = a5
	an = Q
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
	S = f
T:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 2) != 0 {
		goto U
	}
	aC = S
V:
	eq = m.G1
	if eq == 0 {
		goto W
	}
	aD = aC
	aE = R
	aF = an
X:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(n == 3) != 0 {
		goto Y
	}
Z:
	e9 = m.G1
	if e9 == 0 {
		goto aa
	}
	aN = aD
	aO = aE
	ah = e
	aP = aF
	goto D
H:
	aZ = 1
	m.StepsLeft = b - 1
	b6 = Fn6012(m, d, f, z, aZ)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aZ {
		H = f
		I = d
		J = z
		K = A
		L = 0
		goto a
	}
	e = b6
	goto I
J:
	if A == 0 {
		aV = e
		goto j
	}
	O = base.B2i32(e < 0)
	goto K
L:
	if O != 0 {
		aD = f
		aE = d
		aF = O
		goto X
	}
	aj = base.B2i32(d == 0)
	goto M
N:
	if aj != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cb&8 != 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, _consts[16]))
	a4 = cc
ab:
	Q = a4
	goto O
d:
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	C = d + 4
b:
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if P == 0 {
		goto ac
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if cd&8220 != 0 {
		goto ad
	}
	a2 = P
ae:
	a3 = a2
af:
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	if a3 == al {
		R = d
		an = al
		goto R
	}
	a4 = al
	goto ab
k:
	switch d {
	case 0:
		C = 18652948
		goto b
	default:
	case 2:
		goto ag
	case 6:
		goto ah
	}
	if d&1 != 0 {
		goto ai
	}
	a0 = 18654428
aj:
	C = a0
	goto b
ah:
	C = 18652944
	goto b
ag:
	C = 18652940
	goto b
ai:
	a0 = 18652876
	goto aj
ac:
	a3 = 0
	goto af
ad:
	a1 = P
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if ce&8220 != 0 {
		a1 = ak
		goto ak
	}
	a2 = ak
	goto ae
P:
	am = 1
	m.StepsLeft = b - 1
	cg = Fn5886(m, Q, d, am)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == am {
		H = f
		I = d
		J = e
		K = Q
		L = am
		goto a
	}
	a5 = cg
	goto Q
S:
	cj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	S = cj
	goto T
U:
	cl = m.G1
	if cl == 2 {
		goto al
	}
	a6 = x
	h = R
	a7 = x
	p = e
	ao = S
	ap = x
am:
	cw = m.G1
	if cw == 2 {
		goto an
	}
	D = x
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	T = a6
	j = a7
aq:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(D == bg) != 0 {
		goto ar
	}
	c = T
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	E = ap
au:
	c1 = m.G1
	if c1 == 0 {
		goto av
	}
aw:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(D == 1) != 0 {
		goto ax
	}
e:
	c4 = m.G1
	if c4 == 0 {
		goto ay
	}
	s = h
	t = p
az:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(D == 2) != 0 {
		goto aA
	}
aB:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(D == 3) != 0 {
		goto aC
	}
aD:
	ef = m.G1
	if ef == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ep = m.G1
	if ep == 1 {
		H = S
		I = R
		J = e
		K = an
		L = 2
		goto a
	}
	aC = bw
	goto V
al:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = cv
	h = cq
	a7 = cs
	p = cu
	ao = cr
	ap = ct
	goto am
c:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ac
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ab
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bw = 0
	goto l
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	D = cC
	goto ao
ap:
	cE = m.G0
	a8 = 16
	a9 = cE - a8
	m.G0 = a9
	cF = m.G0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cF-a8)+12)) = q
	cG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	i = cG
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if cH != 0 {
		goto aG
	}
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK&2147418113 == 1717960705 {
		goto aI
	}
	ba = i + 28
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	cM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(ba) < uint32(cL+cM<<2) {
		i = ba
		goto aF
	}
f:
	be = q + 68
aJ:
	bf = 2
	as = *(*int32)(unsafe.Add(a, uint32(be)))
	if as == 0 {
		at = bf
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if cV&126976 != 8192 {
		at = bf
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as+12)))
	at = cW
m:
	T = at
	j = a9
	goto aq
n:
	be = r - 8
	goto aJ
g:
	cR = *(*int32)(unsafe.Add(a, uint32(q - -64)))
	if cR == r {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = 5
	if cS&bd != bd {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1)))
	if cU&1 == 0 {
		goto n
	}
	goto f
aI:
	cQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if bc == 0 {
		goto f
	}
	r = bc
	goto g
aK:
	aq = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cN&2 != 0 {
		r = aq
		goto g
	}
	bb = aq
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	ar = cO & -4
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cP&2 == 0 {
		bb = ar
		goto aL
	}
	r = ar
	goto g
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cI != 0 {
		goto aK
	}
	goto aH
ar:
	bh = 1
	m.StepsLeft = b - 1
	cY = Fn5302(m, T, bh)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bh {
		Y = T
		Z = h
		aa = p
		ab = ap
		ac = 0
		goto c
	}
	c = cY
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	E = base.B2i32(h == 0)
	goto au
av:
	if E != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2819(m, c, h)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c3 = m.G1
	if c3 == bi {
		Y = c
		Z = h
		aa = p
		ab = E
		ac = bi
		goto c
	}
	goto e
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p + ao
	s = j + 12
	t = j + 8
	goto az
aA:
	au = 1
	c6 = m.G1
	if c6 == 2 {
		goto aM
	}
	bj = 0
aN:
	dd = m.G1
	if dd == 0 {
		goto aO
	}
aP:
	do = m.G1
	bn = 0
	if base.B2i32(do == bn)|base.B2i32(bj == bn) != 0 {
		goto aQ
	}
aR:
	dq = m.G1
	if dq == 0 {
		goto aS
	}
o:
	dw = m.G1
	if dw == 1 {
		Y = c
		Z = s
		aa = t
		ab = E
		ac = 2
		goto c
	}
	goto aB
aT:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	goto o
aM:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bj = dc
	goto aN
aO:
	de = m.G0
	g = de - 16
	m.G0 = g
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if df&32 != 0 {
		goto aU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if 2 <= dj {
		goto aV
	}
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(g))) = bK
	m.StepsLeft = b - 1
	dk = Fn5486(m, g, au)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		goto p
	}
	bm = 4
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	base.MemoryCopy(m, dl, s, bm)
	dm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, dm, t, bm)
	fR = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = fS
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dn | 8192
q:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = au
	m.G0 = g + 16
	goto o
p:
	goto aP
aU:
	m.StepsLeft = b - 1
	dg = Fn5486(m, c+36, au)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		goto p
	}
	bk = 4
	dh = *(*int32)(unsafe.Add(a, uint32(c+44)))
	base.MemoryCopy(m, dh, s, bk)
	di = *(*int32)(unsafe.Add(a, uint32(c+48)))
	base.MemoryCopy(m, di, t, bk)
	goto q
aV:
	bl = 4
	base.MemoryCopy(m, c+36, s, bl)
	base.MemoryCopy(m, c+40, t, bl)
	goto q
aQ:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aT
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	U = 0
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	av = c
	bo = U
	bp = U
	bq = U
aX:
	dH = m.G1
	if dH == 2 {
		goto aY
	}
	br = U
aZ:
	dO = m.G1
	if dO == 0 {
		goto a0
	}
	az = bo
	aA = bp
	aB = bq
a1:
	d2 = m.G1
	bu = 0
	if base.B2i32(d2 == bu)|base.B2i32(br == bu) != 0 {
		goto a2
	}
a3:
	d4 = m.G1
	if d4 == 0 {
		goto a4
	}
r:
	ee = m.G1
	if ee == 1 {
		Y = c
		Z = s
		aa = t
		ab = E
		ac = 3
		goto c
	}
	goto aD
aW:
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
	av = dD
	bo = dE
	bp = dG
	bq = dF
	goto aX
a5:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aA
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	goto r
aY:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	br = dN
	goto aZ
a0:
	dP = m.G0
	aw = dP - 16
	m.G0 = aw
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = F
	dQ = *(*int32)(unsafe.Add(a, uint32(F+8)))
	k = dQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if dR != 0 {
		goto a7
	}
a8:
	dT = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU&2147418113 == 1717960705 {
		goto a9
	}
	bs = k + 28
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	dY = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if uint32(bs) < uint32(dX+dY<<2) {
		k = bs
		goto a6
	}
	W = 0
h:
	az = W
	aA = F
	aB = aw
	goto a1
ba:
	ax = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dZ&2 != 0 {
		W = ax
		goto h
	}
	bt = ax
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bt-4)))
	ay = d0 & -4
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if d1&2 == 0 {
		bt = ay
		goto bb
	}
	W = ay
	goto h
a7:
	dS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if dS != 0 {
		goto ba
	}
	goto a8
a9:
	dV = *(*int32)(unsafe.Add(a, uint32(k+8)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	W = dW
	goto h
a2:
	bv = 1
	m.StepsLeft = b - 1
	Fn7006(m, aA, az, bv, av)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bv {
		goto a5
	}
	goto a3
a4:
	m.G0 = aB + 16
	goto r
aE:
	m.G0 = j + 16
	bw = c
	goto l
W:
	if B == 0 {
		aV = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	m.StepsLeft = b
	return e
Y:
	bx = 2
	ad = 0
	es = m.G1
	if es == bx {
		goto bc
	}
	aG = bx
	by = ad
	bz = ad
	bA = ad
bd:
	eB = m.G1
	if eB == 2 {
		goto be
	}
	bB = ad
bf:
	eI = m.G1
	if eI == 0 {
		goto bg
	}
	aK = by
	aL = bz
	aM = bA
bh:
	eW = m.G1
	bE = 0
	if base.B2i32(eW == bE)|base.B2i32(bB == bE) != 0 {
		goto bi
	}
bj:
	eY = m.G1
	if eY == 0 {
		goto bk
	}
s:
	e8 = m.G1
	if e8 == 1 {
		H = aD
		I = aE
		J = e
		K = aF
		L = 3
		goto a
	}
	goto Z
bc:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 16
	ew = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(ae)))
	ey = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aG = ex
	by = ey
	bz = eA
	bA = ez
	goto bd
bl:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto s
be:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bB = eH
	goto bf
bg:
	eJ = m.G0
	aH = eJ - 16
	m.G0 = aH
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = G
	eK = *(*int32)(unsafe.Add(a, uint32(G+8)))
	l = eK
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if eL != 0 {
		goto bn
	}
bo:
	eN = *(*int32)(unsafe.Add(a, uint32(l+16)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO&2147418113 == 1717960705 {
		goto bp
	}
	bC = l + 28
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	eS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if uint32(bC) < uint32(eR+eS<<2) {
		l = bC
		goto bm
	}
	af = 0
i:
	aK = af
	aL = G
	aM = aH
	goto bh
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(l+16)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eT&2 != 0 {
		af = aI
		goto i
	}
	bD = aI
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bD-4)))
	aJ = eU & -4
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eV&2 == 0 {
		bD = aJ
		goto br
	}
	af = aJ
	goto i
bn:
	eM = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if eM != 0 {
		goto bq
	}
	goto bo
bp:
	eP = *(*int32)(unsafe.Add(a, uint32(l+8)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	af = eQ
	goto i
bi:
	bF = 1
	m.StepsLeft = b - 1
	Fn7006(m, aL, aK, bF, aG)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == bF {
		goto bl
	}
	goto bj
bk:
	m.G0 = aM + 16
	goto s
aa:
	m.StepsLeft = b
	return e
E:
	fb = m.G1
	if fb == 2 {
		goto bs
	}
	ai = aN
	aQ = B
	aR = aP
	aS = 0
	aT = aO
	aU = ah
bt:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto bu
	}
	bG = 0
bv:
	if base.B2i32(fm == 0)|base.B2i32(bG == 0) != 0 {
		goto bw
	}
	bH = ai
bx:
	fw = m.G1
	if fw == 0 {
		bI = bH
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fG = m.G1
	if fG == 1 {
		H = aN
		I = aO
		J = ah
		K = aP
		L = 4
		goto a
	}
	bJ = bI
	goto F
bs:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 24
	ff = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	fh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ai = fg
	aQ = fl
	aR = fk
	aS = fj
	aT = fh
	aU = fi
	goto bt
by:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aQ
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 24
	bI = 0
	goto t
bu:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	bG = ft
	goto bv
bw:
	m.StepsLeft = b - 1
	fu = Fn5310(m, ai, aT, aU, aS, aR, aQ)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto by
	}
	bH = fu
	goto bx
G:
	m.StepsLeft = b
	return aV
}
func Fn6198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cb = Fn1961(m, y, z, Y, K)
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
	ck = Fn6221(m, ad, K)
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
	cH = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = cH
	goto aC
aD:
	ax = 1
	m.StepsLeft = b - 1
	cJ = Fn1604(m, ah, ax, ax)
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
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	aj = dg
	goto aQ
aR:
	m.StepsLeft = b - 1
	di = Fn2815(m, aj, 8, 40)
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
	dN = *(*int32)(unsafe.Add(a, _consts[58]))
	al = dN
	goto a0
a1:
	m.StepsLeft = b - 1
	dP = Fn2815(m, al, 8, 40)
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
	d9 = Fn3112(m, o, h)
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
	ed = Fn3127(m, C, h, bx)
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
	eh = Fn6221(m, ap, K)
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
func Fn6200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, co, cp, cq, cr, cs, e, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, f, c, y, t, aJ, S, u, aK, be, I, bf, q, cF int32
	var cG, cH, cI, cJ, cK, cL, g, cM, cN, bg, cO, T, z, cP, bh, U int32
	var V, cQ, bi, bj, W, aL, cR, bk, aM, cS, bl, cT, cU, X, cV, bm int32
	var bn, bo, cW, cX, aN, cY, cZ, c0, bp, Y, Z, aa, c1, c2, bq, c3 int32
	var aO, c4, c5, br, bs, v, aP, A, c6, c7, bt, J, K, c8, B, c9 int32
	var da, db, ab, dc, ac, dd, bu, aQ, L, bv, aR, C, de, d, r, df int32
	var dg, dh, w, di, ad, dj, ae, dk, bw, bx, dl, by, dm, dn, do, dp int32
	var dq, bz, dr, ds, af, bA, dt, du, dv, dw, dx, dy, dz, bB, dA, dB int32
	var ag, dC, bC, aS, dD, dE, E, dF, bD, dG, bE, dH, dI, dJ, dK, dL int32
	var dM, bF, dN, dO, dP, bG, dQ, bH, bI, s, dR, ah, dS, x, dT, aT int32
	var dU, dV, dW, dX, dY, ai, dZ, d0, d1, d2, aU, aj, bJ, bK, d3, d4 int32
	var d5, d6, d7, d8, d9, bL, ea, eb, aV, aW, ak, ec, bM, ed, ee, bN int32
	var ef, eg, bO, eh, ei, ej, ek, el, em, al, en, eo, ep, bP, eq, am int32
	var er, es, bQ, N, et, aX, eu, ev, ew, ex, ey, an, ez, eA, eB, eC int32
	var aY, ao, bR, bS, eD, eE, eF, eG, eH, eI, eJ, bT, eK, eL, aZ, a0 int32
	var ap, eM, bU, eN, eO, bV, eP, eQ, bW, eR, eS, eT, eU, eV, eW, aq int32
	var eX, eY, eZ, bX, e0, ar, e1, bY, bZ, O, b0, e2, b1, b2, as, at int32
	var e3, a1, e4, e5, e6, e7, e8, au, e9, fa, fb, fc, a2, av, b3, b4 int32
	var fd, fe, ff, fg, fh, fi, fj, b5, fk, fl, a3, a4, aw, fm, b6, fn int32
	var fo, b7, fp, fq, b8, fr, fs, ft, fu, fv, fw, ax, fx, fy, fz, b9 int32
	var fA, ay, fB, ca, cb, F, G, H, fC, cc, cd, ce, az, P, Q, fD int32
	var aA, fE, fF, fG, aB, fH, cf, aC, aD, R, aE, aF, fI, cg, aG, a5 int32
	var a6, a7, a8, fJ, ch, a9, ba, bb, bc, fK, fL, fM, aH, aI, fN, fO int32
	var fP, ci, cj, ck, cl, cm, cn, fQ, fR, fS, bd, fT, fU, fV, i, j int32
	var k, l, n, o, p, fW, fX, fY, fZ, f0, f1, h, f2, f3, f4 int32
	D = 0
	co = m.G1
	if co == 2 {
		goto k
	}
	f = l0
	c = l1
	y = l2
	t = l3
	aJ = l4
	S = l5
	u = l6
	aK = D
	be = D
	I = D
	bf = D
	q = D
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	g = D
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	T = be
	z = bf
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	U = aK
	V = T
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	W = U
	aL = V
t:
	cR = m.G1
	if W != 0 {
		goto u
	}
	bk = 1
v:
	aM = 0
	cS = m.G1
	if base.B2i32(cS == aM)|base.B2i32(g == aM) != 0 {
		goto w
	}
	bl = aM
x:
	if bl != 0 {
		goto y
	}
	X = aL
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	Y = W
	Z = X
	aa = I
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aO = Y
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	bs = Z
F:
	v = aO
	aP = bs
	A = aa
G:
	c6 = m.G1
	if c6 == 0 {
		goto H
	}
	J = f
	K = aP
I:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	B = K
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	ab = v
M:
	dc = m.G1
	if dc != 0 {
		goto N
	}
	ac = base.B2i32(ab == 0)
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	bu = ac
Q:
	aQ = bu
	L = ab
	bv = B
	aR = A
	C = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto S
	}
	d = aQ
	r = bv
T:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	w = L
V:
	di = m.G1
	if di != 0 {
		goto W
	}
	ad = base.B2i32(uint32(w) < 256)
X:
	dj = m.G1
	if dj == 0 {
		goto Y
	}
	ae = ad
Z:
	dk = m.G1
	if dk|ae == 0 {
		goto aa
	}
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	bH = ae
ac:
	bI = w
	s = bH
ad:
	dR = m.G1
	if dR != 0 {
		goto ae
	}
	ah = base.B2i32(S == 0)
af:
	dS = m.G1
	if dS == 0 {
		goto ag
	}
	x = ah
ah:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
	am = C
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	N = am
al:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
	ar = s
an:
	e1 = m.G1
	if e1 == 0 {
		goto ao
	}
	bZ = x
	O = ar
	b0 = N
ap:
	e2 = m.G1
	if e2 == 0 {
		goto aq
	}
	as = bZ
	at = b0
ar:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	ay = O
at:
	fB = m.G1
	if fB == 0 {
		goto au
	}
	cb = ay
av:
	F = as
	G = cb
	H = at
b:
	fC = m.G1
	if fC == 0 {
		goto aw
	}
	ce = F
ax:
	az = ce
	P = G
	Q = H
d:
	fD = m.G1
	if fD != 0 {
		goto ay
	}
	aA = d
az:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
	aB = az
aB:
	fH = m.G1
	if aB != 0 {
		goto aC
	}
	cf = 1
aD:
	if cf == 0 {
		aQ = d
		L = aB
		bv = aA
		aR = P
		C = Q
		goto R
	}
	aC = d
	aD = aB
	R = aA
	aE = P
	aF = Q
c:
	fI = m.G1
	if fI != 0 {
		goto aE
	}
	cg = y - R
aF:
	aG = cg
	a5 = aD
	a6 = R
	a7 = aE
	a8 = aF
e:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	ch = aG
	a9 = a5
	ba = a6
	bb = a7
	bc = a8
aH:
	fK = m.G1
	if fK == 0 {
		goto aI
	}
	aH = ch
	aI = c
aJ:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 9) != 0 {
		goto aK
	}
aL:
	fP = m.G1
	if fP == 0 {
		goto aM
	}
	ci = aH
	cj = aI
	ck = a9
	cl = ba
	cm = bb
	cn = bc
aN:
	fQ = m.G1
	if fQ == 0 {
		goto aO
	}
	bd = ci
aP:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 10) != 0 {
		goto aQ
	}
aR:
	fV = m.G1
	if fV == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 48
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ct
	c = cE
	y = cu
	t = cv
	aJ = cw
	S = cx
	u = cy
	aK = cz
	be = cA
	I = cB
	bf = cC
	q = cD
	goto l
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = p
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 48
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
	g = cL
	goto n
o:
	cN = m.G0
	bg = cN - 32
	m.G0 = bg
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(t+71))))
	T = cO & 1
	z = bg
	goto p
q:
	if T != 0 {
		ch = f
		a9 = aK
		ba = T
		bb = I
		bc = q
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	U = bh & 3145728
	V = bh
	goto r
s:
	if U != 0 {
		v = U
		aP = V
		A = I
		goto G
	}
	bi = 127
	bj = int32(uint32(V)>>22) & bi
	W = base.B2i32(bj != bi)
	aL = bj
	goto t
u:
	bk = cR
	goto v
w:
	bl = bk
	goto x
y:
	m.StepsLeft = b - 1
	cT = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		i = f
		j = c
		k = W
		l = aL
		n = I
		o = q
		p = 0
		goto a
	}
	X = cT
	goto z
A:
	bm = f + 16
	bn = 0
	if X < bn {
		aN = bn
		goto f
	}
	bo = X & 16777215
	cW = *(*int32)(unsafe.Add(a, _consts[66]))
	if cW <= bo {
		aN = 0
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[67])))
	aN = cX
f:
	cY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cZ&32 != 0 {
		goto aT
	}
	bp = bm
aU:
	Y = bp
	Z = aN
	aa = cY
	goto B
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = c0
	goto aU
C:
	m.StepsLeft = b - 1
	c2 = Fn5894(m, Y, aa, Z)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c3 = m.G1
	if c3 == bq {
		i = f
		j = c
		k = Y
		l = Z
		n = aa
		o = q
		p = bq
		goto a
	}
	aO = c2
	goto D
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	br = c5&-3145729 | aO
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	bs = br
	goto F
H:
	c7 = base.B2i32(v == 3145728)
	if v == 3145728 {
		ci = c7
		cj = c
		ck = v
		cl = aP
		cm = A
		cn = q
		goto aN
	}
	bt = 0
	J = bt
	K = base.B2i32(c == bt)
	goto I
J:
	if K != 0 {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	if uint32(y) <= uint32(c) {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	B = y
	goto K
L:
	m.StepsLeft = b - 1
	da = Fn5459(m, t, c, B, B)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = J
		j = c
		k = v
		l = B
		n = A
		o = q
		p = 2
		goto a
	}
	ab = da
	goto M
N:
	ac = J
	goto O
P:
	if ac != 0 {
		aC = ac
		aD = ab
		R = B
		aE = A
		aF = q
		goto c
	}
	bu = B
	goto Q
S:
	d = L
	r = aQ
	goto T
U:
	m.StepsLeft = b - 1
	dg = Fn1962(m, L, y, 0, t)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = d
		j = c
		k = L
		l = r
		n = aR
		o = C
		p = 3
		goto a
	}
	w = dg
	goto V
W:
	ad = aR
	goto X
Y:
	if ad != 0 {
		F = w
		G = ad
		H = C
		goto b
	}
	ae = base.B2i32(1073741823 < uint32(w))
	goto Z
aa:
	bw = 1
	bx = w << (uint(bw) % 32)
	bI = bx
	s = bx | bw
	goto ad
ab:
	by = 0
	dm = m.G1
	if dm == 2 {
		goto aV
	}
	af = w
	bA = by
aW:
	dt = m.G1
	if dt == 2 {
		goto aX
	}
	bB = by
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	ag = bA
a0:
	dC = m.G1
	bC = 0
	if base.B2i32(dC == bC)|base.B2i32(bB == bC) != 0 {
		goto a1
	}
	E = ag
a2:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		i = d
		j = c
		k = w
		l = r
		n = ae
		o = C
		p = 4
		goto a
	}
	bH = bG
	goto ac
aV:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bz)))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	af = dr
	bA = ds
	goto aW
a4:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ag
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bG = 0
	goto g
aX:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bB = dz
	goto aY
aZ:
	dB = *(*int32)(unsafe.Add(a, _consts[14]))
	ag = dB
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	dD = Fn1604(m, ag, aS, aS)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aS {
		goto a4
	}
	E = dD
	goto a2
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if bD&16384 != 0 {
		goto a5
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = af
	bE = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bE
	bG = E
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(E))) = bD&-16744449 | 32768
	bE = af
	goto a6
ae:
	ah = bI
	goto af
ag:
	if ah != 0 {
		bZ = ah
		O = s
		b0 = C
		goto ap
	}
	x = 256
	goto ah
ai:
	aT = 0
	dU = m.G1
	if dU == 2 {
		goto a7
	}
	aU = S
	aj = s
	bJ = aT
	bK = aT
a8:
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	bL = aT
ba:
	ea = m.G1
	if ea == 0 {
		goto bb
	}
	aW = bJ
	ak = bK
bc:
	ec = m.G1
	bM = 0
	if base.B2i32(ec == bM)|base.B2i32(bL == bM) != 0 {
		goto bd
	}
	bN = aj
be:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = C
		p = 5
		goto a
	}
	am = bP
	goto aj
a7:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aU = dZ
	aj = d0
	bJ = d2
	bK = d1
	goto a8
bg:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aU
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aW
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bP = 0
	goto h
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bL = d9
	goto ba
bb:
	eb = m.G0
	aV = eb - 16
	m.G0 = aV
	aW = aV + 12
	ak = aV
	goto bc
bd:
	m.StepsLeft = b - 1
	ed = Fn3111(m, aU, aj, aW)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bg
	}
	bN = ed
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.G0 = ak + 16
	if bN != 0 {
		goto bh
	}
	bO = 2
bi:
	bP = bO
	goto h
bh:
	bO = eg
	goto bi
ak:
	es = base.B2i32(am == 2)
	if am == 2 {
		F = x
		G = s
		H = es
		goto b
	}
	bQ = base.B2i32(u == 0)
	if u == 0 {
		az = x
		P = s
		Q = bQ
		goto d
	}
	N = bQ
	goto al
am:
	aX = 0
	eu = m.G1
	if eu == 2 {
		goto bj
	}
	aY = u
	ao = s
	bR = aX
	bS = aX
bk:
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	bT = aX
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	a0 = bR
	ap = bS
bo:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bp
	}
	bV = ao
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = N
		p = 6
		goto a
	}
	ar = bX
	goto an
bj:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(an)))
	eA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aY = ez
	ao = eA
	bR = eC
	bS = eB
	goto bk
bs:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	bX = 0
	goto i
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bm
bn:
	eL = m.G0
	aZ = eL - 16
	m.G0 = aZ
	a0 = aZ + 12
	ap = aZ
	goto bo
bp:
	m.StepsLeft = b - 1
	eN = Fn3111(m, aY, ao, a0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bs
	}
	bV = eN
	goto bq
br:
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.G0 = ap + 16
	if bV != 0 {
		goto bt
	}
	bW = 2
bu:
	bX = bW
	goto i
bt:
	bW = eQ
	goto bu
ao:
	bY = base.B2i32(ar != 2)
	if ar != 2 {
		F = x
		G = bY
		H = N
		goto b
	}
	az = x
	P = bY
	Q = N
	goto d
aq:
	b1 = 256
	b2 = base.B2i32(u == 0)
	if u == 0 {
		F = b1
		G = O
		H = b2
		goto b
	}
	as = b1
	at = b2
	goto ar
as:
	a1 = 0
	e4 = m.G1
	if e4 == 2 {
		goto bv
	}
	a2 = u
	av = O
	b3 = a1
	b4 = a1
bw:
	fd = m.G1
	if fd == 2 {
		goto bx
	}
	b5 = a1
by:
	fk = m.G1
	if fk == 0 {
		goto bz
	}
	a4 = b3
	aw = b4
bA:
	fm = m.G1
	b6 = 0
	if base.B2i32(fm == b6)|base.B2i32(b5 == b6) != 0 {
		goto bB
	}
	b7 = av
bC:
	fp = m.G1
	if fp == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		i = d
		j = c
		k = as
		l = r
		n = O
		o = at
		p = 7
		goto a
	}
	ay = b9
	goto at
bv:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	fa = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a2 = e9
	av = fa
	b3 = fc
	b4 = fb
	goto bw
bE:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a4
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	b9 = 0
	goto j
bx:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	b5 = fj
	goto by
bz:
	fl = m.G0
	a3 = fl - 16
	m.G0 = a3
	a4 = a3 + 12
	aw = a3
	goto bA
bB:
	m.StepsLeft = b - 1
	fn = Fn3111(m, a2, av, a4)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bE
	}
	b7 = fn
	goto bC
bD:
	fq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.G0 = aw + 16
	if b7 != 0 {
		goto bF
	}
	b8 = 2
bG:
	b9 = b8
	goto j
bF:
	b8 = fq
	goto bG
au:
	ca = base.B2i32(ay != 2)
	if ay != 2 {
		aC = d
		aD = as
		R = r
		aE = ca
		aF = at
		goto c
	}
	cb = ca
	goto av
aw:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		aC = d
		aD = cd
		R = r
		aE = G
		aF = H
		goto c
	}
	ce = cd
	goto ax
ay:
	aA = r
	goto az
aA:
	m.StepsLeft = b - 1
	fF = Fn5459(m, t, c, d, y)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = d
		j = c
		k = az
		l = aA
		n = P
		o = Q
		p = 8
		goto a
	}
	aB = fF
	goto aB
aC:
	cf = fH
	goto aD
aE:
	cg = aC
	goto aF
aG:
	m.G0 = z + 32
	m.StepsLeft = b
	return aG
aI:
	fL = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fL
	fM = *(*int32)(unsafe.Add(a, _consts[70]))
	aH = fM
	aI = z + 16
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2345(m, aH, 16807987, aI)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = aH
		j = aI
		k = a9
		l = ba
		n = bb
		o = bc
		p = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fR
	fS = *(*int32)(unsafe.Add(a, _consts[70]))
	bd = fS
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2345(m, bd, 16806805, z)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		i = bd
		j = cj
		k = ck
		l = cl
		n = cm
		o = cn
		p = 10
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cM, cN, cO, cP, cQ, v, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c, d, e, bG, w, ao, C, f, bH, c0, c1, c2, c3, c4, c5, c6 int32
	var j, c7, c8, a3, bI, c9, a4, bJ, da, db, av, ap, dc, dd, aq, aw int32
	var bK, bL, a5, ax, de, bM, df, dg, a6, dh, bN, a7, di, dj, R, dk int32
	var dl, bO, a8, dm, bP, ay, dn, a9, bQ, do, bR, S, bS, dp, dq, ba int32
	var dr, T, D, bT, ds, G, bU, bV, bW, ar, x, az, y, dt, bX, du int32
	var bY, dv, dw, dx, dy, dz, bb, dA, dB, dC, bc, aA, bZ, dD, aB, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, b0, b1, dM, dN, aC, dO, b2, dP, b3 int32
	var bd, dQ, dR, dS, dT, dU, dV, be, dW, dX, dY, b4, b5, dZ, U, d0 int32
	var d1, bf, b6, bg, b7, b8, bh, aD, d2, d3, d4, g, d5, aE, d6, b9 int32
	var aF, aG, aH, ca, V, cb, d7, bi, d8, d9, cc, aI, W, ea, bj, bk int32
	var eb, ec, aJ, ed, cd, bl, ce, cf, cg, H, I, J, K, L, ee, ef int32
	var ch, eg, bm, aK, eh, ei, ej, k, z, X, Y, N, h, O, ek, aL int32
	var el, em, en, eo, ep, aM, eq, er, es, et, i, ci, bn, as, eu, ev int32
	var ew, ex, ey, ez, eA, aN, eB, aO, eC, eD, cj, aP, aQ, eE, ck, eF int32
	var eG, A, eH, aR, eI, eJ, cl, aS, aT, eK, eL, cm, eM, cn, eN, eO int32
	var co, cp, cq, cr, cs, eP, ct, cu, cv, cw, eQ, eR, bo, eS, eT, eU int32
	var bp, bq, br, bs, bt, eV, eW, eX, eY, eZ, e0, aU, e1, e2, e3, cx int32
	var e4, Z, e5, aV, e6, cy, at, E, cz, cA, e7, cB, e8, e9, cC, aW int32
	var bu, cD, cE, fa, aX, fb, aY, au, fc, fd, fe, ff, cF, aZ, cG, cH int32
	var cI, cJ, bv, bw, bx, by, fg, a0, fh, bz, fi, fj, cK, aa, ab, ac int32
	var P, ad, ae, af, ag, fk, Q, ah, ai, aj, ak, al, am, an, fl, cL int32
	var fm, fn, a1, bA, bB, a2, bC, bD, bE, bF, fo, fp, fq, l, n, o int32
	var p, q, r, s, t, u, fr, fs, ft, fu, fv, fw, B, fx, fy, fz int32
	_ = fd
	F = 0
	cM = m.G1
	if cM == 2 {
		goto n
	}
	c = l0
	d = l1
	e = l2
	bG = F
	w = F
	ao = F
	C = F
	f = F
	bH = F
o:
	c0 = m.G1
	if c0 == 2 {
		goto p
	}
	j = F
q:
	c7 = m.G1
	if c7 == 0 {
		goto r
	}
	av = bG
	ap = bH
s:
	dc = m.G1
	if dc == 0 {
		goto t
	}
	a5 = av
	ax = ao
u:
	de = m.G1
	bM = 0
	if base.B2i32(de == bM)|base.B2i32(j == bM) != 0 {
		goto v
	}
	a6 = a5
w:
	dh = m.G1
	if dh == 0 {
		aa = c
		ab = d
		ac = e
		P = a6
		ad = w
		ae = ax
		af = C
		ag = f
		goto b
	}
	bN = a6
	a7 = ax
x:
	di = m.G1
	if di == 0 {
		goto y
	}
	ar = bN
	x = w
	az = a7
	y = C
z:
	dt = m.G1
	if ar != 0 {
		goto A
	}
	bX = 1
B:
	if bX == 0 {
		k = c
		z = e
		X = ar
		Y = x
		N = az
		h = y
		O = f
		goto c
	}
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	U = ar
D:
	d0 = m.G1
	if d0 == 0 {
		goto E
	}
	bh = U
	aD = az
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	g = bh
H:
	d5 = m.G1
	if d5 != 0 {
		goto I
	}
	aE = base.B2i32(c == 0)
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	b9 = x
	aF = aD
	aG = f
L:
	aH = c
	ca = aE
	V = b9
	cb = y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto N
	}
	aI = ca
	W = cb
O:
	ea = m.G1
	if ea == 0 {
		goto P
	}
	bk = aI
Q:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
S:
	aJ = bk
h:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	ce = aH
	cf = V
U:
	cg = ce
	H = aJ
	I = cf
	J = aF
	K = W
	L = aG
V:
	ee = m.G1
	if ee == 0 {
		goto W
	}
	aK = cg
X:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 4) != 0 {
		goto Y
	}
Z:
	ej = m.G1
	if ej == 0 {
		aa = aK
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	k = aK
	z = H
	X = g
	Y = I
	N = J
	h = K
	O = L
c:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
	Z = Y
ab:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
	aV = X
ad:
	e6 = m.G1
	if e6 == 0 {
		goto ae
	}
	cy = aV
af:
	at = d
	E = cy
	cz = N
	cA = O
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = m.G1
	if e7 == 0 {
		goto ah
	}
	aY = cz
	au = cA
ai:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
ak:
	ff = m.G1
	if ff == 0 {
		goto al
	}
	cH = at
	cI = E
	cJ = aY
am:
	bv = cH
	bw = cI
	bx = cJ
	by = au
an:
	fg = m.G1
	if fg != 0 {
		goto ao
	}
	a0 = ap + 12
ap:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(j == 7) != 0 {
		goto aq
	}
	cK = bw
ar:
	aa = a0
	ab = bv
	ac = z
	P = cK
	ad = Z
	ae = bx
	af = h
	ag = by
b:
	fk = m.G1
	if fk == 0 {
		goto as
	}
	Q = aa
	ah = ab
	ai = ac
	aj = P
	ak = ad
	al = ae
	am = af
	an = ag
d:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 8) != 0 {
		goto at
	}
au:
	fn = m.G1
	if fn == 0 {
		goto av
	}
	a1 = Q
	bA = ah
	bB = ai
	a2 = aj
	bC = ak
	bD = al
	bE = am
	bF = an
i:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 9) != 0 {
		goto aw
	}
ax:
	fq = m.G1
	if fq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 36
	cQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cR
	d = cZ
	e = cS
	bG = cT
	w = cW
	ao = cU
	C = cV
	f = cX
	bH = cY
	goto o
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = u
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ap
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 36
	m.StepsLeft = b
	return 0
p:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	j = c6
	goto q
r:
	c8 = m.G0
	a3 = 16
	bI = c8 - a3
	m.G0 = bI
	c9 = m.G0
	a4 = c9 - a3
	m.G0 = a4
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bJ
	da = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	m.StepsLeft = b - 1
	db = Fn6940(m, da)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + a3
	av = base.B2i32(db == 0)
	ap = bI
	goto s
t:
	if av != 0 {
		bN = av
		a7 = ao
		goto x
	}
	dd = base.B2i32(1 < c)
	if 1 < c {
		Q = c
		ah = d
		ai = e
		aj = dd
		ak = w
		al = ao
		am = C
		an = f
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		Q = c
		ah = d
		ai = e
		aj = aq
		ak = w
		al = ao
		am = C
		an = f
		goto d
	}
	aw = aq & 3
	if aw != 0 {
		Q = c
		ah = d
		ai = e
		aj = aq
		ak = w
		al = aw
		am = C
		an = f
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	bL = base.B2i32(bK&31 != 8)
	if bK&31 != 8 {
		Q = c
		ah = d
		ai = e
		aj = bL
		ak = w
		al = aw
		am = C
		an = f
		goto d
	}
	a5 = bL
	ax = aw
	goto u
v:
	m.StepsLeft = b - 1
	df = Fn4438(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = c
		n = d
		o = e
		p = a5
		q = w
		r = ax
		s = C
		t = f
		u = 0
		goto a
	}
	a6 = df
	goto w
y:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if dj&32 == 0 {
		goto az
	}
	a9 = e
aA:
	bQ = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+2)))
	if do&1 != 0 {
		goto aB
	}
	bR = 96
aC:
	S = *(*int32)(unsafe.Add(a, uint32(bR+a9)))
	if S == 2 {
		T = S
		D = bQ
		goto e
	}
	bS = S + 20
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if dp&1 == 0 {
		goto aD
	}
	ba = bS
aE:
	if ba == 0 {
		T = S
		D = bQ
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ba)))
	T = S
	D = dr
e:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if bT&8192 != 0 {
		goto aF
	}
	ds = *(*int32)(unsafe.Add(a, uint32(D+12)))
	G = ds
aG:
	if c < 0 {
		a1 = c
		bA = d
		bB = e
		a2 = G
		bC = T
		bD = a7
		bE = D
		bF = f
		goto i
	}
	bU = base.B2i32(G == -1)
	if bU == 0 {
		goto aH
	}
	bW = bU
aI:
	ar = base.B2i32(c != G)
	x = T
	az = bW
	y = D
	goto z
az:
	R = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if dk&8223 != 8194 {
		goto aK
	}
	if R == 0 {
		goto aL
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if dl&8220 != 0 {
		goto aM
	}
	bP = R
aN:
	ay = bP
aO:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ay+94))))
	if dn&32 == 0 {
		R = ay
		goto aJ
	}
	a9 = ay
	goto aA
aK:
	T = w
	D = 2
	goto e
aL:
	ay = 0
	goto aO
aM:
	bO = R
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(bO+20)))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if dm&8220 != 0 {
		bO = a8
		goto aP
	}
	bP = a8
	goto aN
aB:
	bR = 104
	goto aC
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(bS)))
	ba = dq
	goto aE
aF:
	G = int32(uint32(bT)>>15) & 127
	goto aG
aH:
	bV = base.B2i32(G < c)
	if G < c {
		a1 = c
		bA = d
		bB = e
		a2 = G
		bC = T
		bD = bV
		bE = D
		bF = f
		goto i
	}
	bW = bV
	goto aI
A:
	bX = dt
	goto B
C:
	bY = 0
	dv = m.G1
	if dv == 2 {
		goto aQ
	}
	bc = e
	aA = 3281
	bZ = bY
aR:
	dD = m.G1
	if dD != 0 {
		goto aS
	}
	aB = 0
aT:
	dE = m.G1
	dF = m.G1
	if dF == 2 {
		goto aU
	}
	b0 = bY
aV:
	if base.B2i32(dE == 0)|base.B2i32(b0 == 0) != 0 {
		goto aW
	}
	aC = aA
aX:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = 1
	dZ = m.G1
	if dZ == b5 {
		l = c
		n = d
		o = e
		p = ar
		q = x
		r = az
		s = y
		t = f
		u = b5
		goto a
	}
	U = b4
	goto D
aZ:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = b1
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aB
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	b4 = 0
	goto j
aQ:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)))
	dB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = dA
	aA = dB
	bZ = dC
	goto aR
aS:
	aB = bZ
	goto aT
aU:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	b0 = dL
	goto aV
aW:
	b1 = 0
	m.StepsLeft = b - 1
	dM = Fn6971(m, bc, aA, b1)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aZ
	}
	aC = dM
	goto aX
aY:
	if aC == 0 {
		bd = aB
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if b2 == 0 {
		bd = aB
		goto k
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if dP&15 != 7 {
		goto a0
	}
	b3 = 0
a1:
	bd = b3
k:
	b4 = bd
	goto j
a0:
	b3 = aC
	goto a1
E:
	d1 = base.B2i32(U == 0)
	if U == 0 {
		k = c
		z = e
		X = U
		Y = x
		N = d1
		h = y
		O = f
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U+8)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = base.B2i32(b6&15 != 1)
	if b6&15 != 1 {
		k = c
		z = e
		X = bf
		Y = x
		N = bg
		h = y
		O = f
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	b8 = base.B2i32(b7 != 3660)
	if b7 != 3660 {
		k = c
		z = e
		X = b8
		Y = x
		N = bg
		h = y
		O = f
		goto c
	}
	bh = b8
	aD = bg
	goto F
G:
	m.StepsLeft = b - 1
	d3 = Fn4421(m, e)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		l = c
		n = d
		o = e
		p = bh
		q = x
		r = aD
		s = y
		t = f
		u = 2
		goto a
	}
	g = d3
	goto H
I:
	aE = e
	goto J
K:
	if aE != 0 {
		cg = c
		H = aE
		I = x
		J = aD
		K = y
		L = f
		goto V
	}
	b9 = 0
	aF = g + 16
	aG = g + 20
	goto L
N:
	bi = *(*int32)(unsafe.Add(a, uint32(d+V)))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	if d8&4064 != 0 {
		goto a2
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	cc = d9
a3:
	*(*int32)(unsafe.Add(a, uint32(cc+V))) = bi
	aI = base.B2i32(bi == 0)
	W = bi
	goto O
a2:
	cc = aF
	goto a3
P:
	if aI != 0 {
		aJ = aI
		goto h
	}
	bj = W & 3
	if bj != 0 {
		aJ = bj
		goto h
	}
	bk = bj
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2819(m, g, W)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		l = aH
		n = d
		o = bk
		p = g
		q = V
		r = aF
		s = W
		t = aG
		u = 3
		goto a
	}
	goto S
T:
	cd = V + 4
	bl = aH - 1
	if bl != 0 {
		aH = bl
		ca = aJ
		V = cd
		cb = W
		goto M
	}
	ce = bl
	cf = cd
	goto U
W:
	ef = base.B2i32(g == 0)
	if g == 0 {
		aa = ef
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	ch = g & 3
	if ch != 0 {
		aa = ch
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bm = eg & 8
	if bm != 0 {
		aa = bm
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	aK = bm
	goto X
Y:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		l = aK
		n = d
		o = H
		p = g
		q = I
		r = J
		s = K
		t = L
		u = 4
		goto a
	}
	goto Z
aa:
	aL = 0
	el = m.G1
	if el == 2 {
		goto a4
	}
	i = k
	ci = aL
	bn = aL
	as = aL
a5:
	eu = m.G1
	if eu == 2 {
		goto a6
	}
	aN = aL
a7:
	eB = m.G1
	if eB != 0 {
		goto a8
	}
	aO = base.B2i32(i < 0)
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	aP = aO
	aQ = bn
bb:
	eE = m.G1
	ck = 0
	if base.B2i32(eE == ck)|base.B2i32(aN == ck) != 0 {
		goto bc
	}
	A = aP
bd:
	eH = m.G1
	if eH == 0 {
		goto be
	}
	aR = aQ
bf:
	eI = m.G1
	if eI == 0 {
		goto bg
	}
	aS = aR
	aT = as
bh:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aN == 1) != 0 {
		goto bi
	}
	cn = i
bj:
	eN = m.G1
	if eN == 0 {
		goto bk
	}
	cp = cn
bl:
	cq = cp
	cr = aS
	cs = aT
bm:
	eP = m.G1
	if eP == 0 {
		goto bn
	}
	ct = cq
	cu = A
	cv = cr
	cw = cs
bo:
	eQ = m.G1
	if eQ == 0 {
		goto bp
	}
	bo = ct
bq:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aN == 2) != 0 {
		goto br
	}
bs:
	eU = m.G1
	if eU == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e4 = m.G1
	if e4 == 1 {
		l = k
		n = d
		o = z
		p = X
		q = Y
		r = N
		s = h
		t = O
		u = 5
		goto a
	}
	Z = cx
	goto ab
a4:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	er = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	es = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	i = eq
	ci = et
	bn = er
	as = es
	goto a5
f:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bt
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bs
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	cx = 0
	goto l
a6:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aN = eA
	goto a7
a8:
	aO = ci
	goto a9
ba:
	if aO != 0 {
		ct = i
		cu = aO
		cv = bn
		cw = as
		goto bo
	}
	eD = *(*int32)(unsafe.Add(a, _consts[58]))
	if 4 < uint32(i) {
		goto m
	}
	if uint32(i) <= 2 {
		goto m
	}
	cj = i<<3 + 20
bu:
	aP = eD
	aQ = cj
	goto bb
m:
	cj = 40
	goto bu
bc:
	m.StepsLeft = b - 1
	eF = Fn2815(m, aP, 8, aQ)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bp = i
		bq = aP
		br = aQ
		bs = as
		bt = 0
		goto f
	}
	A = eF
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 2
	aR = base.B2i32(uint32(i) < 5)
	goto bf
bg:
	if aR != 0 {
		cq = i
		cr = aR
		cs = as
		goto bm
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if eJ&16777216 != 0 {
		goto bv
	}
	cl = 17891680
bw:
	aS = A + 16
	aT = cl
	goto bh
bv:
	cl = 17891568
	goto bw
bi:
	m.StepsLeft = b - 1
	eL = Fn5804(m, aS, aT, i)
	a = m.M
	b = m.StepsLeft
	cm = 1
	eM = m.G1
	if eM == cm {
		bp = i
		bq = A
		br = aS
		bs = aT
		bt = cm
		goto f
	}
	cn = eL
	goto bj
bk:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	co = eO | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	cp = co
	goto bl
bn:
	cx = A
	goto l
bp:
	eR = *(*int32)(unsafe.Add(a, _consts[25]))
	bo = eR
	goto bq
br:
	m.StepsLeft = b - 1
	Fn2345(m, bo, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bp = bo
		bq = cu
		br = cv
		bs = cw
		bt = 2
		goto f
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = Z
	aV = base.B2i32(k == 0)
	goto ad
ae:
	if aV != 0 {
		bv = d
		bw = aV
		bx = N
		by = O
		goto an
	}
	cy = 0
	goto af
ah:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if cB&8192 != 0 {
		goto bx
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	e9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cC = e8
	aW = e9
by:
	bu = 2
	if aW == 0 {
		aX = bu
		goto g
	}
	if E < 0 {
		goto bz
	}
	if aW <= E {
		aX = bu
		goto g
	}
	cE = E
bA:
	fa = *(*int32)(unsafe.Add(a, uint32(cC+cE<<2)))
	aX = fa
g:
	fb = *(*int32)(unsafe.Add(a, uint32(at)))
	aY = aX
	au = fb
	goto ai
bx:
	cC = h + 12
	aW = int32(uint32(cB)>>15) & 127
	goto by
bz:
	cD = aW + E
	if 0 <= cD {
		cE = cD
		goto bA
	}
	aX = bu
	goto g
aj:
	m.StepsLeft = b - 1
	fd = Fn3127(m, Z, aY, au)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		l = k
		n = at
		o = z
		p = E
		q = Z
		r = aY
		s = h
		t = au
		u = 6
		goto a
	}
	goto ak
al:
	cF = at + 4
	aZ = E + 1
	cG = base.B2i32(aZ != k)
	if aZ != k {
		at = cF
		E = aZ
		cz = cG
		cA = au
		goto ag
	}
	cH = cF
	cI = aZ
	cJ = cG
	goto am
ao:
	a0 = k
	goto ap
aq:
	bz = 1
	m.StepsLeft = b - 1
	fi = Fn4439(m, bz, a0, z, bz)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == bz {
		l = a0
		n = bv
		o = z
		p = bw
		q = Z
		r = bx
		s = h
		t = by
		u = 7
		goto a
	}
	cK = fi
	goto ar
as:
	m.G0 = ap + 16
	m.StepsLeft = b
	return P
at:
	cL = 0
	m.StepsLeft = b - 1
	Fn6954(m, Q, cL, cL)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		l = Q
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = am
		t = an
		u = 8
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn6954(m, a1, 0, a2)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		l = a1
		n = bA
		o = bB
		p = a2
		q = bC
		r = bD
		s = bE
		t = bF
		u = 9
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6439(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ci, cj, ck, cl, cm, c, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, l, y, bb, bc, ao, ap, bd, aq, be, H, cx, cy, cz, cA, cB int32
	var cC, cD, i, cE, bf, bg, bh, cF, ar, I, z, as, cG, bi, cH, cI int32
	var cJ, cK, bj, bk, bl, at, bm, bn, cL, bo, au, g, bp, j, R, cM int32
	var av, cN, aw, bq, cO, cP, ax, cQ, br, bs, bt, ay, A, cR, az, cS int32
	var cT, aA, cU, bu, aB, cV, cW, cX, J, bv, aC, S, cY, T, cZ, c0 int32
	var c1, c2, c3, U, c4, c5, c6, c7, V, bw, bx, aD, c8, c9, da, db int32
	var dc, dd, de, aE, df, dg, by, dh, W, K, di, bz, aF, dj, dk, X int32
	var dl, aG, dm, dn, Y, do, aH, dp, dq, bA, bB, dr, bC, bD, bE, ds int32
	var dt, du, dv, dw, dx, Z, dy, dz, dA, bF, dB, bG, aa, ab, ac, dC int32
	var bH, bI, bJ, aI, aJ, n, aK, dD, dE, bK, B, C, aL, aM, aN, aO int32
	var dF, dG, dH, dI, bL, dJ, bM, bN, bO, bP, bQ, bR, dK, bS, bT, bU int32
	var aP, e, h, dL, dM, aQ, dN, aR, bV, dO, dP, aS, dQ, bW, bX, bY int32
	var ad, aT, dR, bZ, dS, dT, L, dU, dV, aU, aV, b0, b1, aW, b2, aX int32
	var dW, aY, k, aZ, dX, dY, dZ, a0, D, E, d0, b3, d1, ae, d2, d3 int32
	var d4, d5, d6, af, d7, d8, d9, ea, ag, b4, b5, a1, eb, ec, ed, ee int32
	var ef, eg, eh, a2, ei, ej, b6, ek, ah, N, el, b7, a3, em, en, a4 int32
	var eo, a5, ep, eq, a6, er, a7, es, et, eu, b8, b9, ca, ev, ew, ex int32
	var ey, ez, eA, ai, eB, eC, eD, eE, eF, eG, aj, F, O, eH, eI, eJ int32
	var P, ak, eK, cb, cc, al, am, eL, eM, o, p, q, r, s, t, u int32
	var v, eN, eO, eP, eQ, eR, eS, d, eT, eU, eV int32
	var eW, eX, w, a8, eY, Q, a9, cd, ce, an, cf, cg, ch, G, eZ, ba int64
	var x int64
	_ = es
	f = 0
	ci = m.G1
	if ci == 2 {
		goto k
	}
	l = l0
	w = l1
	y = l2
	bb = f
	bc = f
	ao = f
	ap = f
	bd = f
	aq = f
	be = f
	H = f
	a8 = 0
l:
	cx = m.G1
	if cx == 2 {
		goto m
	}
	i = f
n:
	cE = m.G1
	if cE == 0 {
		goto o
	}
	ar = bb
	I = bc
	z = bd
	as = be
p:
	cG = m.G1
	bi = 0
	if base.B2i32(cG == bi)|base.B2i32(i == bi) != 0 {
		goto q
	}
	Q = a8
r:
	cI = m.G1
	if cI == 0 {
		goto s
	}
	au = ar
	g = I
	bp = ao
	j = ap
	R = aq
t:
	cM = m.G1
	if cM == 0 {
		goto u
	}
	ay = au
	A = bp
v:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	aA = ay
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	aC = aA
	S = g
z:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	bG = aC
B:
	aa = bG
	ab = S
	ac = A
b:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	aI = aa
	aJ = ab
	n = ac
	aK = j
D:
	dD = m.G1
	if dD == 0 {
		goto E
	}
	bK = aI
	B = aK
	C = H
	ce = Q
F:
	aL = y
	aM = bK
	aN = aJ
	aO = R
	an = ce
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto H
	}
	G = an
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	bL = aL
K:
	dJ = m.G1
	if dJ == 0 {
		goto L
	}
	bU = bL
	aP = aM
	e = aN
	h = aO
M:
	dL = m.G1
	if dL == 0 {
		goto N
	}
	ad = bU
	aT = aP
O:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	L = aT
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	b0 = ad
	b1 = e
S:
	aW = b0
	b2 = L
	aX = b1
T:
	dW = m.G1
	if dW == 0 {
		goto U
	}
	aY = aW
	k = b2
	aZ = aX
e:
	dX = m.G1
	if dX == 0 {
		goto V
	}
	D = aY
	E = aZ
W:
	d0 = m.G1
	if D != 0 {
		goto X
	}
	b3 = 1
Y:
	if b3 != 0 {
		goto Z
	}
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	aj = D
	F = k
	O = E
c:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
	ba = G
ad:
	eJ = m.G1
	if eJ == 0 {
		goto ae
	}
	cb = F
	cc = O
af:
	al = cb
	am = cc
d:
	eL = m.G1
	if eL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 56
	cm = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eX = *(*int64)(unsafe.Add(a, uint32(c)+4))
	l = cn
	w = eX
	y = co
	bb = cp
	bc = cq
	ao = cr
	ap = cs
	bd = ct
	aq = cu
	be = cv
	H = cw
	a8 = eW
	goto l
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = v
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 56
	m.StepsLeft = b
	return 0
m:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	i = cD
	goto n
o:
	bf = m.G0
	bg = bf - 16
	m.G0 = bg
	bh = l + 160
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ar = bf
	I = bh
	z = bg
	as = cF
	goto p
q:
	m.StepsLeft = b - 1
	eY = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		o = y
		p = ar
		q = I
		r = ao
		s = ap
		t = aq
		u = H
		x = a8
		v = 0
		goto a
	}
	Q = eY
	goto r
s:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cK = cJ&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cK)
	bj = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+180)))
	at = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 0
	bn = base.B2i32(at&8192 == bm)
	if bn == bm {
		goto ah
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	bo = cL
ai:
	au = bo
	g = bj
	bp = at
	j = bk
	R = bn
	goto t
ah:
	bo = int32(uint32(at)>>15) & 127
	goto ai
u:
	if au == 0 {
		goto aj
	}
	bq = j + 160
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cP = cO & 127
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cP)
	ax = g + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	br = cQ | 2
	*(*int32)(unsafe.Add(a, uint32(ax))) = br
	bs = ax
	bt = br
ak:
	ay = bs
	A = bt
	goto v
aj:
	av = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cN = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aw = av & (cN ^ -1)
	if aw != 0 {
		bs = aw
		bt = av
		goto ak
	}
	aa = aw
	ab = g
	ac = av
	goto b
w:
	az = 1
	m.StepsLeft = b - 1
	cS = Fn6366(m, j, az)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == az {
		o = y
		p = ay
		q = g
		r = A
		s = j
		t = R
		u = H
		x = Q
		v = az
		goto a
	}
	aA = cS
	goto x
y:
	if aA == 0 {
		goto al
	}
am:
	cW = *(*int32)(unsafe.Add(a, uint32(j+248)))
	if cW != 0 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j+244)))
	J = cX
ao:
	bv = base.B2i32(J == 2)
	if J == 2 {
		aa = bv
		ab = J
		ac = A
		goto b
	}
	aC = bv
	S = J
	goto z
al:
	bu = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cV = base.B2i32((bu^-1)&aB&10 == 0)
	if (bu^-1)&aB&10 == 0 {
		aa = cV
		ab = aB
		ac = A
		goto b
	}
	goto am
an:
	J = 2
	goto ao
A:
	T = 0
	cZ = m.G1
	if cZ == 2 {
		goto ap
	}
	V = S
	bw = T
	bx = T
	aD = T
aq:
	c8 = m.G1
	if c8 == 2 {
		goto ar
	}
	aE = T
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	W = bw
	K = bx
au:
	di = m.G1
	bz = 0
	if base.B2i32(di == bz)|base.B2i32(aE == bz) != 0 {
		goto av
	}
	X = W
aw:
	dl = m.G1
	if dl != 0 {
		goto ax
	}
	aG = base.B2i32(X != 10)
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	Y = X
aA:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
	bA = Y
aC:
	bB = bA
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dB = m.G1
	if dB == 1 {
		o = y
		p = aC
		q = S
		r = A
		s = j
		t = R
		u = H
		x = Q
		v = 2
		goto a
	}
	bG = bF
	goto B
ap:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = c4
	bw = c7
	bx = c5
	aD = c6
	goto aq
g:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bE
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bD
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bF = 0
	goto f
ar:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aE = de
	goto as
at:
	dg = m.G0
	by = dg - 16
	m.G0 = by
	dh = *(*int32)(unsafe.Add(a, _consts[72]))
	W = dh
	K = by
	goto au
av:
	aF = 0
	m.StepsLeft = b - 1
	dj = Fn7115(m, V, W, aF, aF)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bC = W
		bD = aD
		bE = aF
		goto g
	}
	X = dj
	goto aw
ax:
	aG = aD
	goto ay
az:
	if aG != 0 {
		bB = X
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	dn = *(*int32)(unsafe.Add(a, _consts[73]))
	Y = dn
	goto aA
aB:
	aH = 1
	m.StepsLeft = b - 1
	dp = Fn6978(m, V, Y, aH, K)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == aH {
		bC = Y
		bD = aG
		bE = aH
		goto g
	}
	bA = dp
	goto aC
aE:
	m.G0 = K + 16
	bF = bB
	goto f
C:
	bH = l + 160
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bJ = 1
	aI = bJ
	aJ = bI
	n = bH
	aK = base.B2i32(bI&3 != bJ)
	goto D
E:
	if aK != 0 {
		al = aI
		am = aJ
		goto d
	}
	a9 = w - Q
	dE = base.B2i32(uint64(w) < uint64(a9))
	if uint64(w) < uint64(a9) {
		goto aF
	}
	cd = a9
aG:
	bK = dE
	B = l + 24
	C = base.B2i32(1 < uint32(y))
	ce = cd
	goto F
aF:
	cd = 0
	goto aG
H:
	cf = 1000000000
	cg = base.I64_div_u_s(an, cf)
	*(*int64)(unsafe.Add(a, uint32(z))) = cg
	ch = an - cg*cf
	*(*uint32)(unsafe.Add(a, uint32(z)+8)) = uint32(ch)
	G = ch
	goto I
J:
	m.StepsLeft = b - 1
	dH = Fn8046(m, z, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		o = aL
		p = aM
		q = aN
		r = n
		s = B
		t = aO
		u = C
		x = G
		v = 3
		goto a
	}
	bL = dH
	goto K
L:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+180)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP&8192 != 0 {
		goto aH
	}
	bR = bO + 12
	dK = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = bR
	bT = dK
aI:
	bU = bS
	aP = bT
	e = bM
	h = bN
	goto M
aH:
	bQ = int32(uint32(bP) >> 15)
	bS = bQ
	bT = bQ & 127
	goto aI
N:
	if aP == 0 {
		goto aJ
	}
	bV = h + 160
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	dP = dO & 127
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dP)
	aS = e + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	bW = dQ | 2
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW
	bX = bW
	bY = aS
aK:
	ad = bX
	aT = bY
	goto O
aJ:
	dM = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aQ = dM ^ -1
	dN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aR = aQ & dN
	if aR != 0 {
		bX = aR
		bY = aQ
		goto aK
	}
	aW = aR
	b2 = aQ
	aX = e
	goto T
P:
	bZ = 1
	m.StepsLeft = b - 1
	dS = Fn6366(m, h, bZ)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bZ {
		o = ad
		p = aT
		q = e
		r = n
		s = B
		t = h
		u = C
		x = G
		v = 4
		goto a
	}
	L = dS
	goto Q
R:
	if L != 0 {
		aY = ad
		k = L
		aZ = e
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aV = (dV ^ -1) & aU & 10
	if aV != 0 {
		aY = aV
		k = L
		aZ = aU
		goto e
	}
	b0 = aV
	b1 = aU
	goto S
U:
	aj = aW
	F = 0
	O = aX
	goto c
V:
	dY = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if dY != 0 {
		goto aL
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+244)))
	a0 = dZ
aM:
	D = base.B2i32(a0 == 2)
	E = a0
	goto W
aL:
	a0 = 2
	goto aM
X:
	b3 = d0
	goto Y
Z:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 5) != 0 {
		goto aN
	}
aO:
	goto aa
aN:
	ae = 0
	d2 = m.G1
	if d2 == 2 {
		goto aP
	}
	ag = E
	b4 = ae
	b5 = ae
	a1 = ae
aQ:
	eb = m.G1
	if eb == 2 {
		goto aR
	}
	a2 = ae
aS:
	ei = m.G1
	if ei == 0 {
		goto aT
	}
	ah = b4
	N = b5
aU:
	el = m.G1
	b7 = 0
	if base.B2i32(el == b7)|base.B2i32(a2 == b7) != 0 {
		goto aV
	}
	a4 = ah
aW:
	eo = m.G1
	if eo != 0 {
		goto aX
	}
	a5 = base.B2i32(a4 != 10)
aY:
	ep = m.G1
	if ep == 0 {
		goto aZ
	}
	a6 = a4
a0:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(a2 == 1) != 0 {
		goto a1
	}
h:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		o = D
		p = k
		q = E
		r = n
		s = B
		t = h
		u = C
		x = G
		v = 5
		goto a
	}
	goto aO
aP:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(af)))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = d7
	b4 = ea
	b5 = d8
	a1 = d9
	goto aQ
j:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ca
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b9
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	goto i
aR:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	a2 = eh
	goto aS
aT:
	ej = m.G0
	b6 = ej - 16
	m.G0 = b6
	ek = *(*int32)(unsafe.Add(a, _consts[72]))
	ah = ek
	N = b6
	goto aU
aV:
	a3 = 0
	m.StepsLeft = b - 1
	em = Fn7115(m, ag, ah, a3, a3)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		b8 = ah
		b9 = a1
		ca = a3
		goto j
	}
	a4 = em
	goto aW
aX:
	a5 = a1
	goto aY
aZ:
	if a5 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	eq = *(*int32)(unsafe.Add(a, _consts[73]))
	a6 = eq
	goto a0
a1:
	a7 = 1
	m.StepsLeft = b - 1
	es = Fn6978(m, ag, a6, a7, N)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == a7 {
		b8 = a6
		b9 = a5
		ca = a7
		goto j
	}
	goto h
a2:
	m.G0 = N + 16
	goto i
ab:
	if k == 0 {
		aj = D
		F = k
		O = E
		goto c
	}
	if C != 0 {
		aj = D
		F = k
		O = E
		goto c
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l+160))))
	al = k
	am = eG
	goto d
ac:
	m.StepsLeft = b - 1
	eZ = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = aj
		p = F
		q = O
		r = n
		s = B
		t = h
		u = C
		x = G
		v = 6
		goto a
	}
	ba = eZ
	goto ad
ae:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint64(w) < uint64(ba) {
		al = F
		am = P
		goto d
	}
	ak = 1
	eK = base.B2i32(P&3 == ak)
	if P&3 == ak {
		aL = eK
		aM = ak
		aN = P
		aO = h
		an = w - ba
		goto G
	}
	cb = ak
	cc = P
	goto af
ag:
	eM = am&252 | as&3
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eM)
	m.G0 = z + 16
	m.StepsLeft = b
	return al
}
func Fn7185(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bI, bJ, bK, bL, bM, l, bN, bO, bP, bQ, bR, bS, c, aI, aJ int32
	var L, aK, N, bT, bU, bV, bW, bX, bY, bZ, q, b0, b1, aL, ai, aM int32
	var b2, b3, aj, b4, r, g, s, b5, aN, b6, aO, b7, b8, b9, ca, cb int32
	var t, cc, cd, ce, cf, cg, h, aP, aQ, ak, al, ch, ci, cj, ck, cl int32
	var cm, cn, n, co, aR, cp, aS, cq, aT, aU, u, O, cr, aV, am, cs int32
	var aW, aX, P, an, i, ct, aY, ao, cu, cv, cw, cx, cy, v, cz, cA int32
	var cB, cC, cD, ap, aq, Q, aZ, a0, cE, cF, cG, cH, cI, cJ, cK, a1 int32
	var cL, cM, ar, a2, cN, cO, cP, as, at, cQ, a3, cR, cS, a4, cT, cU int32
	var cV, cW, cX, cY, cZ, w, c0, c1, c2, a5, c3, d, c4, a6, c5, c6 int32
	var x, a7, f, y, R, c7, au, av, c8, a8, c9, aw, da, a9, z, A int32
	var db, dc, dd, de, ba, j, S, df, bb, ax, dg, dh, bc, di, T, bd int32
	var U, ay, az, dj, dk, dl, V, aA, be, dm, dn, do, dp, dq, dr, bf int32
	var ds, dt, aB, W, du, dv, dw, dx, dy, dz, dA, bg, dB, bh, bi, X int32
	var dC, dD, bj, dE, dF, dG, dH, dI, dJ, dK, bk, dL, dM, dN, dO, dP int32
	var B, C, D, E, F, G, dQ, dR, dS, dT, dU, dV, H, dW, dX, dY int32
	var aC, dZ, aD, d0, bl, d1, bm, I, Y, d2, bn, aE, d3, bo, bp, bq int32
	var Z, aa, J, d4, d5, d6, d7, d8, d9, br, ea, eb, ab, aF, ec, ed int32
	var ee, ef, eg, eh, ei, bs, ej, bt, aG, ek, bu, el, em, bv, en, eo int32
	var ep, eq, er, es, et, bw, eu, ev, ew, bx, by, ex, K, ey, ez, k int32
	var eA, eB, eC, eD, eE, eF, o, bz, bA, eG, eH, eI, bB, eJ, eK, ac int32
	var eL, eM, bC, eN, bD, bE, bF, eO, eP, eQ, eR, eS, eT, eU, eV, aH int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, bG, e4, e5, e6, e7, e8, e9, fa int32
	var bH, fb, fc, fd, fe, ff, fg, fh, ad, ae, af, ag, ah, fi, fj, fk int32
	var fl, fm, fn, p, fo, fp, fq int32
	var fr, fs int64
	e = 0
	bI = m.G1
	if bI == 2 {
		goto o
	}
	c = l0
	aI = e
	aJ = e
	L = e
	aK = e
	N = e
p:
	bT = m.G1
	if bT == 2 {
		goto q
	}
	q = e
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	r = aI
	g = aJ
	s = aK
t:
	b5 = m.G1
	if r != 0 {
		goto u
	}
	aN = 1
v:
	if aN != 0 {
		goto w
	}
	bl = r
x:
	d1 = m.G1
	if d1 == 0 {
		goto y
	}
	Z = bl
	aa = L
	J = N
z:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	K = Z
B:
	ey = m.G1
	if ey == 0 {
		goto C
	}
	k = aa
D:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
H:
	o = K
	bz = k
	bA = J
I:
	eG = m.G1
	eH = m.G1
	if eH != 0 {
		goto J
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eI&8 != 0 {
		goto K
	}
	bC = g
L:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bD = bC
	bE = base.B2i32(eN&1 == 0)
M:
	if bE != 0 {
		goto N
	}
	bF = 1
O:
	if bF != 0 {
		goto P
	}
Q:
	fh = m.G1
	if fh == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = bN
	aI = bS
	aJ = bO
	L = bP
	aK = bQ
	N = bR
	goto p
b:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ah
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ag
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	q = bZ
	goto r
s:
	b1 = m.G0
	aL = 16
	ai = b1 - aL
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	aM = c + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aL))))
	if b2&1 == 0 {
		goto S
	}
	aj = aM
T:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	r = base.B2i32(b4 != 1)
	g = aj
	s = ai
	goto t
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aj = b3
	goto T
u:
	aN = b5
	goto v
w:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(q == aO) != 0 {
		goto U
	}
	aD = r
V:
	d0 = m.G1
	if d0 == 0 {
		o = aD
		bz = L
		bA = N
		goto I
	}
	bl = aD
	goto x
U:
	b7 = m.G1
	if b7 == 2 {
		goto W
	}
	h = c
	aP = e
	aQ = e
	ak = e
	al = e
X:
	ch = m.G1
	if ch == 2 {
		goto Y
	}
	n = e
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	P = h
	an = aP
	i = aQ
ab:
	ct = m.G1
	aY = 0
	if base.B2i32(ct == aY)|base.B2i32(n == aY) != 0 {
		goto ac
	}
	d = ak
ad:
	c4 = m.G1
	if c4 == 0 {
		goto ae
	}
	f = P
	y = an
	R = al
af:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	av = R
ah:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(n == 1) != 0 {
		goto ai
	}
aj:
	aw = av
i:
	da = m.G1
	if da == 0 {
		goto ak
	}
	z = y
	A = aw
al:
	db = m.G1
	if db == 0 {
		goto am
	}
an:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(n == 2) != 0 {
		goto ao
	}
f:
	de = m.G1
	if de == 0 {
		goto ap
	}
	j = z
	S = i
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
	U = f
	ay = j
	az = S
as:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(n == 3) != 0 {
		goto at
	}
au:
	dl = m.G1
	if dl == 0 {
		aC = d
		goto g
	}
	V = U
	aA = ay
	be = az
av:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(n == 4) != 0 {
		goto aw
	}
h:
	dP = m.G1
	if dP == 0 {
		aC = d
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		ad = r
		ae = g
		af = L
		ag = N
		ah = 0
		goto b
	}
	aD = aC
	goto V
W:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = cc
	aP = cd
	aQ = ce
	ak = cg
	al = cf
	goto X
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = G
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(H))) = B
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = F
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	aC = 0
	goto g
Y:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto Z
aa:
	aR = h + 20
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	aS = cp & 1
	if aS == 0 {
		goto ax
	}
	aT = aR
ay:
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	u = h + 4
c:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O == 0 {
		goto az
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if cr&8220 != 0 {
		goto aA
	}
	aW = O
aB:
	aX = aW
aC:
	P = aX
	an = aS
	i = aT
	goto ab
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = cq
	goto ay
j:
	switch h {
	case 0:
		u = 18652948
		goto c
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if h&1 != 0 {
		goto aF
	}
	aU = 18654428
aG:
	u = aU
	goto c
aE:
	u = 18652944
	goto c
aD:
	u = 18652940
	goto c
aF:
	aU = 18652876
	goto aG
az:
	aX = 0
	goto aC
aA:
	aV = O
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if cs&8220 != 0 {
		aV = am
		goto aH
	}
	aW = am
	goto aB
ac:
	ao = 0
	cu = m.G1
	if cu == 2 {
		goto aI
	}
	ap = P
	aq = 32
	Q = 17997472
	aZ = ao
	a0 = ao
aJ:
	cE = m.G1
	if cE == 2 {
		goto aK
	}
	a1 = ao
aL:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
	as = aZ
	at = a0
aN:
	cQ = m.G1
	a3 = 0
	if base.B2i32(cQ == a3)|base.B2i32(a1 == a3) != 0 {
		goto aO
	}
	a4 = Q
aP:
	cT = m.G1
	if cT == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = m.G1
	if c3 == 1 {
		B = P
		C = an
		D = i
		E = ak
		F = al
		G = 0
		goto a
	}
	d = a5
	goto ad
aI:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ap = cz
	aq = cA
	Q = cB
	aZ = cD
	a0 = cC
	goto aJ
aR:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = as
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	a5 = 0
	goto k
aK:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a1 = cK
	goto aL
aM:
	cM = m.G0
	ar = cM - 16
	m.G0 = ar
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a2
	cN = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+328)))
	as = cP
	at = ar
	goto aN
aO:
	m.StepsLeft = b - 1
	cR = Fn2826(m, as, ap, aq, Q)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aR
	}
	a4 = cR
	goto aP
aQ:
	m.G0 = at + 16
	a5 = a4
	goto k
ae:
	a6 = d + 20
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if c5&1 == 0 {
		goto aS
	}
	x = a6
aT:
	fr = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fs
	a7 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	f = x
	y = a7
	R = base.B2i32(a7 == 0)
	goto af
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	x = c6
	goto aT
ag:
	if R != 0 {
		aw = R
		goto i
	}
	au = y & 3
	if au != 0 {
		aw = au
		goto i
	}
	av = au
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2819(m, d, y)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	c9 = m.G1
	if c9 == a8 {
		B = f
		C = y
		D = i
		E = d
		F = av
		G = a8
		goto a
	}
	goto aj
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = a9
	A = base.B2i32(a9 == 0)
	goto al
am:
	if A != 0 {
		goto f
	}
	if z&3 != 0 {
		goto f
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2819(m, d, z)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		B = f
		C = z
		D = i
		E = d
		F = A
		G = 2
		goto a
	}
	goto f
ap:
	ba = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = ba
	S = base.B2i32(ba != i+24)
	goto aq
ar:
	if S != 0 {
		V = f
		aA = j
		be = S
		goto av
	}
	bb = 8
	ax = f + 24
	*(*int32)(unsafe.Add(a, uint32(f+bb))) = ax
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(j-bb)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = dh
	bc = 4
	di = *(*int32)(unsafe.Add(a, uint32(j-bc)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = di
	T = *(*int32)(unsafe.Add(a, uint32(j+bc)))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = T
	if T == 0 {
		goto h
	}
	bd = T & 3
	if bd != 0 {
		goto h
	}
	U = T
	ay = bd
	az = ax
	goto as
at:
	m.StepsLeft = b - 1
	Fn2819(m, d, U)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		B = U
		C = ay
		D = az
		E = d
		F = A
		G = 3
		goto a
	}
	goto au
aw:
	dn = m.G1
	if dn == 2 {
		goto aU
	}
	aB = d
	W = aA
aV:
	du = m.G1
	if du == 2 {
		goto aW
	}
	bg = 0
aX:
	dB = m.G1
	if dB == 0 {
		goto aY
	}
	bi = V
	X = W
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
a1:
	dD = m.G1
	bj = 0
	if base.B2i32(dD == bj)|base.B2i32(bg == bj) != 0 {
		goto a2
	}
d:
	dO = m.G1
	if dO == 1 {
		B = V
		C = aA
		D = be
		E = d
		F = A
		G = 4
		goto a
	}
	goto h
aU:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bf)))
	dt = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aB = ds
	W = dt
	goto aV
a3:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aB
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = X
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	goto d
aW:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bg = dA
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(V+8))) = W
	bh = *(*int32)(unsafe.Add(a, uint32(W+4)))
	bi = base.B2i32(bh == 0)
	X = bh
	goto aZ
a0:
	if bi != 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2819(m, aB, X)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a3
	}
	goto d
y:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	I = c + 4
e:
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if Y == 0 {
		goto a4
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if d2&8220 != 0 {
		goto a5
	}
	bo = Y
a6:
	bp = bo
a7:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	Z = bp
	aa = bq & 255
	J = bq
	goto z
l:
	switch c {
	case 0:
		I = 18652948
		goto e
	default:
	case 2:
		goto a8
	case 6:
		goto a9
	}
	if c&1 != 0 {
		goto ba
	}
	bm = 18654428
bb:
	I = bm
	goto e
a9:
	I = 18652944
	goto e
a8:
	I = 18652940
	goto e
ba:
	bm = 18652876
	goto bb
a4:
	bp = 0
	goto a7
a5:
	bn = Y
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if d3&8220 != 0 {
		bn = aE
		goto bc
	}
	bo = aE
	goto a6
A:
	d5 = m.G1
	if d5 == 2 {
		goto bd
	}
	ab = Z
	aF = aa
be:
	ec = m.G1
	if ec == 2 {
		goto bf
	}
	bs = 0
bg:
	ej = m.G1
	if ej == 0 {
		goto bh
	}
	aG = aF
bi:
	ek = m.G1
	bu = 0
	if base.B2i32(ek == bu)|base.B2i32(bs == bu) != 0 {
		goto bj
	}
	bv = ab
bk:
	en = m.G1
	if en == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	by = 1
	ex = m.G1
	if ex == by {
		ad = Z
		ae = g
		af = aa
		ag = J
		ah = by
		goto b
	}
	K = bx
	goto B
bd:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(br)))
	eb = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ab = ea
	aF = eb
	goto be
bm:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aG
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	bx = 0
	goto m
bf:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bs = ei
	goto bg
bh:
	if aF&-2 == 2 {
		goto bn
	}
	bt = 16
bo:
	aG = bt
	goto bi
bn:
	bt = 8
	goto bo
bj:
	m.StepsLeft = b - 1
	el = Fn2825(m, ab, aG, 17997472)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto bm
	}
	bv = el
	goto bk
bl:
	bx = bv
	goto m
C:
	ez = *(*int32)(unsafe.Add(a, uint32(K+20)))
	k = ez
	goto D
E:
	m.StepsLeft = b - 1
	Fn7184(m, K, k, g)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ad = K
		ae = g
		af = k
		ag = J
		ah = 2
		goto b
	}
	goto F
G:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eD)
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	eF = J&768 | eE&64767
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(eF)
	goto H
J:
	bD = g
	bE = c
	goto M
K:
	bB = o + 20
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if eJ&1 == 0 {
		goto bp
	}
	ac = bB
bq:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	eM = eL | 2048
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(eM)
	bC = ac
	goto L
bp:
	eK = *(*int32)(unsafe.Add(a, uint32(bB)))
	ac = eK
	goto bq
N:
	bF = eG
	goto O
P:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(q == 3) != 0 {
		goto br
	}
bs:
	goto Q
br:
	eP = m.G1
	if eP == 2 {
		goto bt
	}
	aH = o
bu:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bv
	}
	bG = 0
bw:
	if base.B2i32(eW == 0)|base.B2i32(bG == 0) != 0 {
		goto bx
	}
by:
	e5 = m.G1
	if e5 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fg = m.G1
	if fg == 1 {
		ad = o
		ae = bD
		af = bz
		ag = bA
		ah = 3
		goto b
	}
	goto bs
bt:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	aH = eV
	goto bu
bz:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + bH
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = aH
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + bH
	goto n
bv:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bG = e3
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4984(m, aH)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bz
	}
	goto by
R:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	m.G0 = s + 16
	m.StepsLeft = b
	return o
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cY = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dp = *(*int32)(unsafe.Add(a, _consts[30]))
	P = dp
	Q = bb
	goto am
an:
	if P == 0 {
		goto at
	}
	dr = *(*int32)(unsafe.Add(a, _consts[31]))
	if dr == 0 {
		at = P
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bc
	R = bc
	goto ao
at:
	at = 18637072
	goto l
ap:
	m.StepsLeft = b - 1
	dt = Fn7216(m, R)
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
	dJ = Fn1743(m, c, l)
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
	d3 = Fn6831(m, V)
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
	eo = Fn5818(m, z, j, Y)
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
	i = *(*int32)(unsafe.Add(a, _consts[74]))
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
	bT = *(*int32)(unsafe.Add(a, _consts[75]))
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
	B = *(*int32)(unsafe.Add(a, _consts[74]))
	ab = B + o&524287*20
	bz = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bz == 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if uint32(et) < 10 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, _consts[75]))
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
	eD = *(*int32)(unsafe.Add(a, _consts[74]))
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
	fd = Fn6838(m, ak, aP, 2)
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
func Fn7551(m *base.Module, l0 int32, l1 int32) int32 {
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
	cu = Fn2962(m, ac, I, q)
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
	cE = Fn2962(m, ah, K, r)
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
	cQ = Fn2962(m, ao, N, t)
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
	c2 = Fn2962(m, aw, P, v)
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
	ds = *(*int32)(unsafe.Add(a, _consts[55]))
	a6 = ds
	goto aJ
aK:
	b2 = 1
	m.StepsLeft = b - 1
	du = Fn8174(m, 16965872, 33, b2, a6)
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
func Fn7806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b3 = Fn7618(m, L, O, 32, N, P, Q, R, ai, aj)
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
	Fn7608(m, T, U, B)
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
	cM = Fn7533(m, Z, 24, 4)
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
	dp = Fn7572(m, ag, ay, az, aA, bp)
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
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16853017
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(A))) = 16946772
	aK = A
	goto av
aw:
	m.StepsLeft = e - 1
	dW = Fn8169(m, 18622928, 16974679, aK)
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
func Fn7967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7983(m, w, x, y)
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
	bf = Fn7946(m, e, v, U, V, T, A)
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
	bz = *(*int32)(unsafe.Add(a, _consts[25]))
	E = bz
	goto v
w:
	m.StepsLeft = c - 1
	Fn2345(m, E, 16959663, d)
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
	bE = *(*int32)(unsafe.Add(a, _consts[25]))
	ab = bE
	goto B
C:
	m.StepsLeft = c - 1
	Fn2345(m, ab, 16846971, 0)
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
func Fn8099(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, _consts[76]))
	if c != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[76])) = 18818372
	}
	if uint32(l0) <= 76 {
		b = l0
	} else {
		b = 0
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[77]))))
	return d + 18587856
}
func Fn8150(m *base.Module, l0 float64, l1 float64) float64 {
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
	aq = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	D = base.F64_add(base.F64_mul(ap, aq), float64(-1))
	ar = *(*float64)(unsafe.Add(a, _consts[79]))
	as = base.F64_mul(D, ar)
	at = base.F64_mul(D, as)
	ah = 52
	au = base.F64_convert_i64_s(x >> (uint(ah) % 64))
	aO = *(*float64)(unsafe.Add(a, _consts[80]))
	aP = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	av = base.F64_add(base.F64_mul(au, aO), aP)
	aw = base.F64_mul(aq, base.F64_sub(base.F64_reinterpret_i64(ag), ap))
	e = base.F64_add(D, aw)
	E = base.F64_add(av, e)
	F = base.F64_add(at, E)
	ax = base.F64_mul(ar, e)
	aQ = *(*float64)(unsafe.Add(a, _consts[82]))
	aR = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	G = base.F64_mul(e, ax)
	aS = *(*float64)(unsafe.Add(a, _consts[84]))
	aT = *(*float64)(unsafe.Add(a, _consts[85]))
	aU = *(*float64)(unsafe.Add(a, _consts[86]))
	aV = *(*float64)(unsafe.Add(a, _consts[87]))
	aW = *(*float64)(unsafe.Add(a, _consts[88]))
	aX = *(*float64)(unsafe.Add(a, _consts[89]))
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
	aZ = Fn8134(m, g, float64(3.105036184601418e+231))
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
		aN = Fn8134(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aN
	}
	m.StepsLeft = b - 1
	aM = Fn8134(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aM
e:
	a0 = *(*float64)(unsafe.Add(a, _consts[90]))
	aA = *(*float64)(unsafe.Add(a, _consts[91]))
	aB = base.F64_add(base.F64_mul(J, a0), aA)
	aC = base.F64_sub(aB, aA)
	a1 = *(*float64)(unsafe.Add(a, _consts[92]))
	a2 = *(*float64)(unsafe.Add(a, _consts[93]))
	j = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ao), I), base.F64_mul(l1, base.F64_add(base.F64_add(ay, base.F64_sub(F, H)), base.F64_sub(H, I)))), base.F64_add(base.F64_mul(aC, a1), base.F64_add(base.F64_mul(aC, a2), J)))
	K = base.F64_mul(j, j)
	a3 = *(*float64)(unsafe.Add(a, _consts[94]))
	a4 = *(*float64)(unsafe.Add(a, _consts[95]))
	a5 = *(*float64)(unsafe.Add(a, _consts[96]))
	a6 = *(*float64)(unsafe.Add(a, _consts[97]))
	y = base.I64_reinterpret_f64(aB)
	X = base.I32_wrap_i64(y) << 4 & 2032
	a7 = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	L = base.F64_add(base.F64_mul(base.F64_mul(K, K), base.F64_add(base.F64_mul(j, a3), a4)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(j, a5), a6)), base.F64_add(a7, j)))
	aL = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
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
	aY = Fn8134(m, g, float64(1.2882297539194267e-231))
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
func Fn8215(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if l3|h != 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if i == h {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	av = n
	K = l
	s = aW
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	w = be
	j = bb | base.I64_extend_i32_u(base.B2i32(bc|bd != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	av = a8
	K = a7
	s = 16 - aY
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
