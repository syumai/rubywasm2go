package p100

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p90"
	"math"
	"unsafe"
)

func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c0, c1, c2, c3, c4, h, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var S, F, x, b3, K, b4, A, L, G, de, df, dg, dh, di, dj, dk int32
	var f, dl, dm, b5, c, H, dn, do, b6, b7, dp, dq, dr, ds, dt, aQ int32
	var du, dv, dw, aq, aR, aS, dx, dy, dz, dA, dB, dC, dD, aT, dE, b8 int32
	var dF, dG, aU, dH, b9, dI, dJ, ca, cb, dK, dL, dM, dN, dO, dP, aV int32
	var dQ, dR, dS, dT, dU, dV, dW, ar, dX, cc, dY, dZ, d0, d1, d2, aW int32
	var d3, d4, e, cd, d5, d6, d7, d8, d9, ea, eb, V, ec, aX, ed, ee int32
	var ce, cf, aY, ef, cg, eg, eh, ch, ei, ej, W, ek, el, ci, em, en int32
	var eo, ep, eq, er, es, et, eu, cj, ev, ew, ck, ex, ab, ac, ey, ez int32
	var eA, eB, eC, eD, aZ, eE, eF, eG, cl, eH, eI, cm, cn, co, cp, a0 int32
	var a1, eJ, ad, eK, eL, eM, eN, eO, ae, eP, eQ, eR, eS, eT, af, X int32
	var cq, cr, a2, eU, eV, eW, eX, eY, eZ, e0, as, e1, e2, cs, e3, e4 int32
	var a3, N, e5, at, e6, ct, e7, e8, au, e9, fa, av, fb, fc, cu, fd int32
	var a4, fe, ff, fg, a5, a6, a7, fh, cv, fi, fj, fk, a8, a9, ba, bb int32
	var bc, fl, fm, fn, fo, fp, fq, ag, fr, fs, ft, fu, fv, aw, fw, ax int32
	var fx, bd, fy, fz, fA, fB, fC, be, fD, fE, fF, ay, cw, cx, fG, fH int32
	var fI, fJ, fK, fL, fM, cy, fN, fO, az, bf, aA, fP, cz, cA, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, bg, fZ, f0, f1, f2, f3, aB, f4, bh int32
	var bi, f5, bj, f6, f7, f8, f9, ah, aC, ai, I, y, ga, gb, gc, gd int32
	var ge, i, B, gf, bk, gg, gh, gi, gj, gk, aj, gl, gm, gn, gp, gq int32
	var bl, bm, aD, cB, cC, gr, gs, gt, gu, gv, gw, gx, cD, gy, gz, bn int32
	var cE, gA, gB, gC, bo, bp, gD, cF, gE, gF, cG, gG, gH, gI, gJ, gK int32
	var gL, gM, ak, gN, gO, gP, cH, gQ, d, gR, bq, gS, gT, br, gU, gV int32
	var gW, T, O, C, P, J, gX, gY, gZ, g0, g1, cI, cJ, bs, al, am int32
	var g2, aE, bt, bu, g3, g4, g5, bv, g6, g7, aF, g8, g9, ha, bw, bx int32
	var by, bz, bA, bB, bC, bD, hb, hc, hd, he, hf, hg, hh, hi, aG, hj int32
	var hk, hl, hm, hn, ho, hp, bE, hq, cK, hr, hs, bF, ht, cL, hu, hv int32
	var cM, cN, hw, hx, hy, hz, hA, cO, hB, hC, hD, hE, hF, hG, hH, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, hI, hJ, hK, hL, hM, hN, hO, hP, aH int32
	var hQ, hR, hS, hT, hU, hV, hW, bO, hX, cP, hY, hZ, bP, h0, cQ, h1 int32
	var h2, cR, cS, h3, h4, h5, h6, h7, cT, h8, h9, ia, ib, ic, id, ie int32
	var an, aI, aJ, aK, aL, aM, aN, aO, ig, ih, ii, j, k, l, n, o int32
	var p, q, r, s, ij, ik, il, im, in, io, t, ip, iq, ir int32
	var cU, is, it, bQ, Y, bR, cV, bS, bT, iu, U, iv, iw, bU, bV, ix float64
	var bW, bX, cW, iy, ao, Z, z, ap, bY, bZ, cX, g, Q, iz, D, b0 float64
	var b1, aP, u, v float64
	var iA, aa, iB, cY, cZ, E, b2, iC, w int64
	_, _ = fi, fQ
	R = 0
	cU = float64(0)
	c0 = m.G1
	if c0 == 2 {
		goto q
	}
	S = l0
	F = l1
	x = l2
	b3 = R
	bQ = cU
	K = R
	b4 = R
	Y = cU
	A = R
	aa = 0
	L = R
	G = R
r:
	de = m.G1
	if de == 2 {
		goto s
	}
	f = R
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	c = b3
	H = b4
v:
	dn = m.G1
	if dn == 0 {
		goto w
	}
	bS = bQ
x:
	do = m.G1
	b6 = 0
	if base.B2i32(do == b6)|base.B2i32(f == b6) != 0 {
		goto y
	}
z:
	dU = m.G1
	if dU == 0 {
		goto A
	}
	bT = bS
B:
	dV = m.G1
	if dV == 0 {
		goto C
	}
	ar = S
D:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	z = bT
F:
	eI = m.G1
	if eI == 0 {
		goto G
	}
	a1 = ar
	bZ = Y
H:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	fv = m.G1
	if fv != 0 {
		goto K
	}
	cX = float64(2.299161e+06)
L:
	aw = a1
	g = cX
	Q = bZ
e:
	fw = m.G1
	if fw != 0 {
		goto M
	}
	ax = c - -64
N:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	E = aa
P:
	f3 = m.G1
	if f3 != 0 {
		goto Q
	}
	aB = base.B2i32(E == -1)
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	ah = aB
	aC = F
	ai = K
	I = H
	y = L
T:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	gc = m.G1
	if gc == 0 {
		goto W
	}
	i = aC
	D = Q
	B = G
X:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	d = ah
Z:
	gR = m.G1
	if gR == 0 {
		goto aa
	}
	O = i
	C = x
	P = ai
	J = A
ab:
	gX = m.G1
	if gX == 0 {
		goto ac
	}
ad:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
f:
	g0 = m.G1
	if g0 == 0 {
		goto af
	}
	bs = O
	al = C
	am = I
ag:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
	bu = bs
ai:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
ak:
	g5 = m.G1
	if g5 == 0 {
		goto al
	}
	bv = bu
am:
	g6 = m.G1
	if g6|al&1 == 0 {
		goto an
	}
	aF = P
ao:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
aq:
	ha = m.G1
	if ha == 0 {
		goto ar
	}
	bw = d
	bx = bv
	by = al
	bz = aF
	bA = am
	b0 = D
	bB = J
	bC = y
	bD = B
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	hH = m.G1
	if hH == 0 {
		goto av
	}
	bG = bw
	bH = bx
	bI = by
	bJ = bz
	bK = bA
	b1 = b0
	bL = bB
	bM = bC
	bN = bD
aw:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	ie = m.G1
	if ie == 0 {
		goto az
	}
	an = bG
	aI = bH
	aJ = bI
	aK = bJ
	aL = bK
	aP = b1
	aM = bL
	aN = bM
	aO = bN
g:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
aB:
	ii = m.G1
	if ii == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 60
	c4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	is = *(*float64)(unsafe.Add(a, uint32(h)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	it = *(*float64)(unsafe.Add(a, uint32(h)+32))
	da = *(*int32)(unsafe.Add(a, uint32(h)+40))
	iA = *(*int64)(unsafe.Add(a, uint32(h)+44))
	db = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = c5
	F = dd
	x = c6
	b3 = c7
	bQ = is
	K = c8
	b4 = c9
	Y = it
	A = da
	aa = iA
	L = db
	G = dc
	goto r
a:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = s
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(io)))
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
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 60
	m.StepsLeft = b
	return 0
s:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	f = dk
	goto t
u:
	dm = m.G0
	b5 = dm - 80
	m.G0 = b5
	c = b5
	H = base.B2i32(S < 0)
	goto v
w:
	if H != 0 {
		cV = bQ
		goto aD
	}
	bR = float64(2.299161e+06)
	switch S {
	case 0:
		aw = S
		g = bR
		Q = Y
		goto e
	case 1:
		bT = bR
		goto B
	default:
		cV = bR
	}
aD:
	bS = cV
	goto x
y:
	b7 = 0
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	aq = S
	aR = b7
	aS = 1
aF:
	dx = m.G1
	if dx == 2 {
		goto aG
	}
	aT = b7
aH:
	dE = m.G1
	b8 = 0
	if base.B2i32(dE == b8)|base.B2i32(aT == b8) != 0 {
		goto aI
	}
	aU = aq
aJ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aT == 1) != 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
aN:
	dT = m.G1
	if dT == 1 {
		j = S
		k = F
		l = x
		u = bS
		n = K
		o = H
		v = Y
		p = A
		w = aa
		q = L
		r = G
		s = 0
		goto a
	}
	goto z
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aq = du
	aR = dv
	aS = dw
	goto aF
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = cb
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	goto aN
aG:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aT = dD
	goto aH
aI:
	m.StepsLeft = b - 1
	dF = Fn10738(m, aq, aR, aS)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ca = aq
		cb = 0
		goto i
	}
	aU = dF
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5150(m, aU)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dI = m.G1
	if dI == b9 {
		ca = aU
		cb = b9
		goto i
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = dW
	goto D
E:
	cc = 0
	dY = m.G1
	if dY == 2 {
		goto aO
	}
	e = ar
	cd = cc
	U = float64(0)
aP:
	d5 = m.G1
	if d5 == 2 {
		goto aQ
	}
	V = cc
aR:
	ec = m.G1
	if ec != 0 {
		goto aS
	}
	aX = base.B2i32(e == 0)
aT:
	ed = m.G1
	if ed == 0 {
		goto aU
	}
	aY = aX
aV:
	ef = m.G1
	cg = 0
	if base.B2i32(ef == cg)|base.B2i32(V == cg) != 0 {
		goto aW
	}
aX:
	eh = m.G1
	if eh == 0 {
		goto aY
	}
	ch = aY
aZ:
	ei = m.G1
	if ei == 0 {
		goto a0
	}
	W = ch
a1:
	ek = m.G1
	if ek == 0 {
		goto a2
	}
a3:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(V == 1) != 0 {
		goto a4
	}
	bU = U
a5:
	en = m.G1
	if en == 0 {
		goto a6
	}
	bV = bU
a7:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(V == 2) != 0 {
		goto a8
	}
	bW = bV
a9:
	eq = m.G1
	if eq == 0 {
		goto ba
	}
	bX = bW
bb:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(V == 3) != 0 {
		goto bc
	}
bd:
	et = m.G1
	if et == 0 {
		goto be
	}
	cW = bX
bf:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(V == 4) != 0 {
		goto bg
	}
	ck = e
bh:
	ex = m.G1
	if ex == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cl = 1
	eH = m.G1
	if eH == cl {
		j = ar
		k = F
		l = x
		u = bT
		n = K
		o = H
		v = Y
		p = A
		w = aa
		q = L
		r = G
		s = cl
		goto a
	}
	z = Z
	goto F
aO:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	iu = *(*float64)(unsafe.Add(a, uint32(aW)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	e = d3
	cd = d4
	U = iu
	goto aP
c:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ab
	*(*float64)(unsafe.Add(a, uint32(aZ)+8)) = ao
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	Z = float64(0)
	goto b
aQ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	V = eb
	goto aR
aS:
	aX = cd
	goto aT
aU:
	if aX == 0 {
		goto bj
	}
bk:
	ce = 0
	cf = base.B2i32(e&1 == ce)
	if cf == ce {
		goto bl
	}
	aY = cf
	goto aV
bj:
	ee = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		ch = ee
		goto aZ
	}
	goto bk
bl:
	Z = base.F64_convert_i32_s(e >> 1)
	goto b
aW:
	m.StepsLeft = b - 1
	Fn5041(m, e, 25187664)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ab = aY
		ao = U
		ac = 0
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	W = ej&31 - 4
	goto a1
a2:
	switch W {
	case 0:
		goto bm
	case 1:
		bX = U
		goto bb
	default:
		cW = U
		goto bf
	case 6:
	case 11:
		bV = U
		goto a7
	}
	goto a3
bm:
	iv = *(*float64)(unsafe.Add(a, uint32(e+12)))
	Z = iv
	goto b
a4:
	m.StepsLeft = b - 1
	iw = Fn4176(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	em = m.G1
	if em == ci {
		ab = W
		ao = U
		ac = ci
		goto c
	}
	bU = iw
	goto a5
a6:
	Z = bU
	goto b
a8:
	m.StepsLeft = b - 1
	ix = Fn7584(m, e)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ab = W
		ao = bV
		ac = 2
		goto c
	}
	bW = ix
	goto a9
ba:
	Z = bW
	goto b
bc:
	m.StepsLeft = b - 1
	Fn5041(m, e, 25187664)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ab = W
		ao = bX
		ac = 3
		goto c
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cj = 4
	m.StepsLeft = b - 1
	ev = Fn7561(m, e, cj, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		ab = W
		ao = cW
		ac = cj
		goto c
	}
	ck = ev
	goto bh
bi:
	iy = *(*float64)(unsafe.Add(a, uint32(ck+12)))
	Z = iy
	goto b
G:
	cm = base.F64_ne(z, z)
	if cm != 0 {
		a0 = cm
		bY = Y
		goto j
	}
	ap = base.F64_abs(z)
	cn = base.F64_eq(ap, math.Float64frombits(uint64(0x7ff0000000000000)))
	if cn != 0 {
		aw = cn
		g = z
		Q = ap
		goto e
	}
	co = base.F64_lt(z, float64(2.298874e+06))
	if co != 0 {
		a0 = co
		bY = ap
		goto j
	}
	cp = base.B2i32(base.F64_gt(z, float64(2.426355e+06)) == 0)
	if base.F64_gt(z, float64(2.426355e+06)) == 0 {
		aw = cp
		g = z
		Q = ap
		goto e
	}
	a0 = cp
	bY = ap
j:
	a1 = a0
	bZ = bY
	goto H
I:
	ad = 0
	eK = m.G1
	if eK == 2 {
		goto bn
	}
	af = 25288739
	X = ad
	cq = ad
	cr = ad
	a2 = ad
bo:
	eU = m.G1
	if eU == 2 {
		goto bp
	}
	as = ad
bq:
	e1 = m.G1
	if e1 == 0 {
		goto br
	}
	a3 = cq
	N = cr
bs:
	e5 = m.G1
	if e5 == 0 {
		goto bt
	}
	at = a3
bu:
	e6 = m.G1
	ct = 0
	if base.B2i32(e6 == ct)|base.B2i32(as == ct) != 0 {
		goto bv
	}
	au = at
bw:
	e9 = m.G1
	if e9 == 0 {
		goto bx
	}
	av = a2
by:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(as == 1) != 0 {
		goto bz
	}
	a4 = X
bA:
	fe = m.G1
	if fe == 0 {
		goto bB
	}
	a5 = af
	a6 = a4
	a7 = au
bC:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(as == 2) != 0 {
		goto bD
	}
k:
	fk = m.G1
	if fk == 0 {
		goto bE
	}
l:
	fu = m.G1
	if fu == 1 {
		j = a1
		k = F
		l = x
		u = z
		n = K
		o = H
		v = bZ
		p = A
		w = aa
		q = L
		r = G
		s = 2
		goto a
	}
	goto J
bn:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = eP
	X = eT
	cq = eQ
	cr = eR
	a2 = eS
	goto bo
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bc
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bb
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	goto l
bp:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	as = e0
	goto bq
br:
	e2 = m.G0
	cs = e2 - 16
	m.G0 = cs
	m.StepsLeft = b - 1
	e3 = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	a3 = base.B2i32(e4&-3 == 0)
	N = cs
	goto bs
bt:
	if a3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	at = N + 8
	goto bu
bv:
	m.StepsLeft = b - 1
	e7 = Fn11036(m, at)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		a8 = af
		a9 = X
		ba = at
		bb = a2
		bc = 0
		goto h
	}
	au = e7
	goto bw
bx:
	fa = *(*int32)(unsafe.Add(a, uint32(N)+8))
	av = fa
	goto by
bz:
	m.StepsLeft = b - 1
	fc = Fn4987(m, 0, au, av, af, X)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fd = m.G1
	if fd == cu {
		a8 = af
		a9 = X
		ba = au
		bb = av
		bc = cu
		goto h
	}
	a4 = fc
	goto bA
bB:
	ff = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a4
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = ff
	a6 = fg
	a7 = N + 12
	goto bC
bD:
	cv = 1
	m.StepsLeft = b - 1
	fi = Fn10891(m, a5, a6, cv, a7)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cv {
		a8 = a5
		a9 = a6
		ba = a7
		bb = av
		bc = 2
		goto h
	}
	goto k
bE:
	m.G0 = N + 16
	goto l
K:
	cX = z
	goto L
M:
	ax = aw
	goto N
O:
	bd = 0
	fy = m.G1
	if fy == 2 {
		goto bF
	}
	ay = ax
	cw = bd
	cx = bd
bG:
	fG = m.G1
	if fG == 2 {
		goto bH
	}
	cy = bd
bI:
	fN = m.G1
	if fN == 0 {
		goto bJ
	}
	bf = cw
	aA = cx
bK:
	fP = m.G1
	cz = 0
	if base.B2i32(fP == cz)|base.B2i32(cy == cz) != 0 {
		goto bL
	}
bM:
	fS = m.G1
	if fS == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		j = ax
		k = F
		l = x
		u = g
		n = K
		o = H
		v = Q
		p = A
		w = aa
		q = L
		r = G
		s = 3
		goto a
	}
	E = cZ
	goto P
bF:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	fE = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ay = fD
	cw = fF
	cx = fE
	goto bG
bO:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ay
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	cZ = 0
	goto m
bH:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cy = fM
	goto bI
bJ:
	fO = m.G0
	az = fO - 16
	m.G0 = az
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	bf = az + 8
	aA = az
	goto bK
bL:
	cA = 0
	m.StepsLeft = b - 1
	fQ = Fn12389(m, cA, 1000000000, bf)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bO
	}
	goto bM
bN:
	iB = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	cY = base.I64_div_u_s(iB, int64(1000000000))
	if ay != 0 {
		goto bP
	}
bQ:
	m.G0 = aA + 16
	cZ = cY
	goto m
bP:
	*(*int64)(unsafe.Add(a, uint32(ay))) = cY
	goto bQ
Q:
	aB = ax
	goto R
S:
	if aB != 0 {
		bw = aB
		bx = F
		by = x
		bz = K
		bA = H
		b0 = Q
		bB = A
		bC = L
		bD = G
		goto as
	}
	bh = c + 16
	b2 = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	if 18310926899920143615 <= uint64(b2-67908586878892801) {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[2])) = 61
	bj = 0
bT:
	f6 = base.B2i32(bj == 0)
	if bj == 0 {
		bG = f6
		bH = F
		bI = x
		bJ = K
		bK = H
		b1 = Q
		bL = A
		bM = L
		bN = G
		goto aw
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = f9<<1 + 3801
	aC = c + 76
	ai = c + 12
	I = f7
	y = f8
	goto T
bR:
	bi = 0
	m.StepsLeft = b - 1
	Fn12488(m, b2, bi, c+48, c+52, bi, c+56)
	a = m.M
	b = m.StepsLeft
	iC = int64(*(*int32)(unsafe.Add(a, uint32(bh)+36)))
	m.StepsLeft = b - 1
	f5 = Fn12487(m, b2+iC, bh)
	a = m.M
	b = m.StepsLeft
	if bi <= f5 {
		bj = bh
		goto bT
	}
	goto bS
U:
	m.StepsLeft = b - 1
	Fn453(m, ah, float64(-1), aC, ai)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = ah
		k = aC
		l = x
		u = g
		n = ai
		o = I
		v = Q
		p = A
		w = E
		q = y
		r = G
		s = 4
		goto a
	}
	goto V
W:
	iz = *(*float64)(unsafe.Add(a, _consts[3]))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = ge
	D = iz
	B = gd
	goto X
Y:
	bk = 0
	gg = m.G1
	if gg == 2 {
		goto bU
	}
	bl = x
	bm = 36
	aD = 25599972
	cB = bk
	cC = bk
bV:
	gr = m.G1
	if gr == 2 {
		goto bW
	}
	cD = bk
bX:
	gy = m.G1
	if gy == 0 {
		goto bY
	}
	bo = cB
	bp = cC
bZ:
	gD = m.G1
	cF = 0
	if base.B2i32(gD == cF)|base.B2i32(cD == cF) != 0 {
		goto b0
	}
	cG = aD
b1:
	gG = m.G1
	if gG == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gQ = m.G1
	if gQ == 1 {
		j = ah
		k = i
		l = x
		u = g
		n = ai
		o = I
		v = D
		p = A
		w = E
		q = y
		r = B
		s = 5
		goto a
	}
	d = cH
	goto Z
bU:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bl = gl
	bm = gm
	aD = gn
	cB = gq
	cC = gp
	goto bV
b3:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bo
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 20
	cH = 0
	goto n
bW:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cD = gx
	goto bX
bY:
	gz = m.G0
	bn = gz - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	cE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cE
	gA = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+12)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+328)))
	bo = gC
	bp = bn
	goto bZ
b0:
	m.StepsLeft = b - 1
	gE = Fn5553(m, bo, bl, bm, aD)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b3
	}
	cG = gE
	goto b1
b2:
	m.G0 = bp + 16
	cH = cG
	goto n
aa:
	bq = d + 20
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if gS&1 == 0 {
		goto b4
	}
	br = bq
b5:
	if i == 0 {
		T = i
		goto d
	}
	if i&3 != 0 {
		T = i
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(i)))
	if gU&31 != 15 {
		T = i
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if gV != 3 {
		T = i
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = gW
d:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = T
	O = T
	C = br
	P = bq
	J = base.B2i32(T == 0)
	goto ab
b4:
	gT = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = gT
	goto b5
ac:
	if J != 0 {
		goto f
	}
	if O&3 != 0 {
		goto f
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5546(m, d, O)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = d
		k = O
		l = C
		u = g
		n = P
		o = I
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 6
		goto a
	}
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(C))) = 4
	*(*float32)(unsafe.Add(a, uint32(C)+12)) = base.F32_demote_f64(D)
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = y<<22 + 4194304 | I<<17
	if d == 0 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	if d&3 != 0 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g1&31 != 12 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = cI & -2
	bs = cJ
	al = cI
	am = cJ
	goto ag
ah:
	aE = bs
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 25599972 {
		bv = aE
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if bt != 0 {
		aE = bt
		goto b6
	}
	bu = bt
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5019(m, am, 25599972)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		j = d
		k = bu
		l = al
		u = g
		n = P
		o = am
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	g7 = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = g7
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn458(m, aF, g)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		j = d
		k = bv
		l = al
		u = g
		n = aF
		o = am
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 8
		goto a
	}
	goto aq
ar:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
at:
	hc = m.G1
	if hc == 2 {
		goto b7
	}
	aG = 25266916
b8:
	hj = m.G1
	if hj == 2 {
		goto b9
	}
	bE = 0
ca:
	hq = m.G1
	cK = 0
	if base.B2i32(hq == cK)|base.B2i32(bE == cK) != 0 {
		goto cb
	}
	bF = aG
cc:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(bE == 1) != 0 {
		goto cd
	}
ce:
	hv = m.G1
	if hv == 0 {
		goto cf
	}
cg:
	hG = m.G1
	if hG == 1 {
		j = bw
		k = bx
		l = by
		u = g
		n = bz
		o = bA
		v = b0
		p = bB
		w = E
		q = bC
		r = bD
		s = 9
		goto a
	}
	goto au
b7:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aG = hi
	goto b8
o:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = cN
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + cO
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cM
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + cO
	goto cg
b9:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bE = hp
	goto ca
cb:
	m.StepsLeft = b - 1
	hr = Fn5111(m, aG)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		cM = aG
		cN = 0
		goto o
	}
	bF = hr
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5150(m, bF)
	a = m.M
	b = m.StepsLeft
	cL = 1
	hu = m.G1
	if hu == cL {
		cM = bF
		cN = cL
		goto o
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	hJ = m.G1
	if hJ == 2 {
		goto ch
	}
	aH = 25266736
ci:
	hQ = m.G1
	if hQ == 2 {
		goto cj
	}
	bO = 0
ck:
	hX = m.G1
	cP = 0
	if base.B2i32(hX == cP)|base.B2i32(bO == cP) != 0 {
		goto cl
	}
	bP = aH
cm:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(bO == 1) != 0 {
		goto cn
	}
co:
	h2 = m.G1
	if h2 == 0 {
		goto cp
	}
cq:
	id = m.G1
	if id == 1 {
		j = bG
		k = bH
		l = bI
		u = g
		n = bJ
		o = bK
		v = b1
		p = bL
		w = E
		q = bM
		r = bN
		s = 10
		goto a
	}
	goto ay
ch:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	aH = hP
	goto ci
p:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = cS
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + cT
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = cR
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + cT
	goto cq
cj:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bO = hW
	goto ck
cl:
	m.StepsLeft = b - 1
	hY = Fn5111(m, aH)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		cR = aH
		cS = 0
		goto p
	}
	bP = hY
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn5150(m, bP)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	h1 = m.G1
	if h1 == cQ {
		cR = bP
		cS = cQ
		goto p
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn5020(m, an, 25261108)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		j = an
		k = aI
		l = aJ
		u = g
		n = aK
		o = aL
		v = aP
		p = aM
		w = E
		q = aN
		r = aO
		s = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dn, do, dp, dq, dr, f, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, R, K, d, cg, S, ch, T, U, V, W, X, L, dE int32
	var dF, dG, dH, dI, dJ, dK, h, dL, dM, ci, c, N, dN, dO, cj, ck int32
	var dP, dQ, dR, dS, dT, a1, dU, dV, dW, as, a2, a3, dX, dY, dZ, d0 int32
	var d1, d2, d3, a4, d4, cl, d5, d6, a5, d7, cm, d8, d9, cn, co, ea int32
	var eb, ec, ed, ee, ef, a6, eg, eh, ei, ej, ek, el, em, at, en, cp int32
	var eo, ep, eq, er, es, a7, et, eu, e, cq, ev, ew, ex, ey, ez, eA int32
	var eB, aa, eC, a8, eD, eE, cr, cs, a9, eF, ct, eG, eH, cu, eI, eJ int32
	var ab, eK, eL, cv, eM, eN, eO, eP, eQ, eR, eS, eT, eU, cw, eV, eW int32
	var cx, eX, af, ag, eY, eZ, e0, e1, e2, e3, ba, e4, e5, e6, cy, e7 int32
	var cz, e8, au, e9, bb, fa, fb, fc, fd, fe, av, ff, fg, fh, fi, bc int32
	var ah, cA, cB, fj, fk, fl, fm, fn, fo, fp, cC, fq, fr, bd, fs, aw int32
	var be, ax, ft, cD, fu, fv, bf, fw, cE, cF, fx, fy, fz, fA, fB, fC int32
	var ay, fD, fE, fF, cG, fG, bg, fH, az, fI, bh, bi, fJ, bj, fK, fL int32
	var fM, fN, fO, fP, fQ, cH, fR, O, ac, aA, bk, aB, ai, j, k, l int32
	var fS, bl, fT, aj, fU, fV, fW, fX, fY, ak, fZ, f0, f1, f2, f3, al int32
	var ad, cI, cJ, bm, f4, f5, f6, f7, f8, f9, ga, aC, gb, gc, cK, gd int32
	var ge, bn, P, gf, aD, gg, cL, gh, gi, aE, gj, gk, aF, gl, gm, cM int32
	var gn, bo, gp, gq, gr, bp, bq, br, gs, cN, gt, gu, gv, bs, bt, bu int32
	var bv, bw, gw, gx, gy, gz, gA, gB, am, gC, gD, gE, gF, H, gG, aG int32
	var aH, C, gH, gI, gJ, gK, cO, Q, aI, E, F, gL, gM, bx, gN, gO int32
	var gP, gQ, gR, by, gS, gT, gU, an, cP, cQ, gV, gW, gX, gY, gZ, g0 int32
	var g1, cR, g2, cS, g3, aJ, aK, g4, cT, bz, g5, g6, Y, g7, bA, cU int32
	var g8, cV, cW, g9, ha, hb, hc, hd, he, bB, hf, hg, hh, cX, hi, cY int32
	var cZ, aL, hj, hk, I, hl, c0, hm, hn, i, ho, hp, c1, c2, bC, ao int32
	var ap, hq, aM, bD, bE, hr, hs, ht, c3, hu, c4, hv, c5, aN, hw, hx int32
	var hy, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, hz, hA, hB, hC int32
	var hD, hE, hF, hG, aO, hH, hI, hJ, hK, hL, hM, hN, bQ, hO, c6, hP int32
	var hQ, bR, hR, c7, hS, hT, c8, c9, hU, hV, hW, hX, hY, da, hZ, h0 int32
	var h1, h2, h3, h4, h5, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var h6, h7, h8, h9, ia, ib, ic, id, aP, ie, ig, ih, ii, ij, ik, il int32
	var b3, im, db, in, io, b4, ip, dc, iq, ir, dd, de, is, it, iu, iv int32
	var iw, df, ix, iy, iz, iA, iB, iC, iD, aq, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, iE, iF, iG, n, o, p, q, r, s, t, u, v int32
	var w, x, y, iH, iI, iJ, iK, iL, iM, g, iN, iO, iP int32
	var dg, iQ, iR, b5, G, b6, dh, b7, b8, iS, Z, iT, iU, b9, ca, iV float64
	var cb, cc, di, iW, ar, ae, dj, z, iX, J, cd, ce, a0, A, B float64
	var dk, dl, dm, iY, iZ, cf, i0 int64
	_ = gt
	D = 0
	dg = float64(0)
	dn = m.G1
	if dn == 2 {
		goto m
	}
	R = l0
	K = l1
	d = l2
	cg = D
	S = D
	ch = D
	T = D
	U = D
	b5 = dg
	V = D
	W = D
	X = D
	L = D
	G = dg
n:
	dE = m.G1
	if dE == 2 {
		goto o
	}
	h = D
p:
	dL = m.G1
	if dL == 0 {
		goto q
	}
	c = cg
	N = ch
r:
	dN = m.G1
	if dN == 0 {
		goto s
	}
	b7 = b5
t:
	dO = m.G1
	cj = 0
	if base.B2i32(dO == cj)|base.B2i32(h == cj) != 0 {
		goto u
	}
v:
	ek = m.G1
	if ek == 0 {
		goto w
	}
	b8 = b7
x:
	el = m.G1
	if el == 0 {
		goto y
	}
	at = R
z:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	dj = b8
B:
	cz = at
	z = dj
C:
	e8 = m.G1
	if e8 != 0 {
		goto D
	}
	au = c + 72
E:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	bg = au
G:
	fH = m.G1
	if fH != 0 {
		goto H
	}
	az = base.B2i32(bg == -1)
I:
	fI = m.G1
	if fI == 0 {
		goto J
	}
	O = az
	ac = K
	aA = S
	bk = N
	aB = T
	ai = U
	j = V
	k = W
	l = X
K:
	fS = m.G1
	if fS == 0 {
		goto L
	}
	bl = bk
M:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	H = bl
P:
	gG = m.G1
	if gG == 0 {
		goto Q
	}
	aG = aA
	aH = aB
	C = L
R:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	Q = ac
	aI = aG
	E = aH
	F = ai
V:
	gL = m.G1
	if gL|aI != 0 {
		goto W
	}
	cZ = 1
	aL = O<<(uint(cZ)%32) | cZ
X:
	hj = m.G1
	if hj == 0 {
		goto Y
	}
	I = aI
	J = G
Z:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	i = aL
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	bC = Q
	ao = d
	ap = H
ad:
	hq = m.G1
	if hq == 0 {
		goto ae
	}
	bE = bC
af:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	ht = m.G1
	if ht == 0 {
		goto ai
	}
	c3 = bE
aj:
	hu = m.G1
	if hu == 0 {
		goto ak
	}
	aN = c3
al:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(h == 8) != 0 {
		goto am
	}
an:
	hy = m.G1
	if hy == 0 {
		goto ao
	}
	bF = i
	bG = aN
	bH = ao
	bI = I
	bJ = ap
	bK = E
	bL = F
	bM = j
	bN = k
	bO = l
	bP = C
	cd = J
ap:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 9) != 0 {
		goto aq
	}
ar:
	h5 = m.G1
	if h5 == 0 {
		goto as
	}
	bS = bF
	bT = bG
	bU = bH
	bV = bI
	bW = bJ
	bX = bK
	bY = bL
	bZ = bM
	b0 = bN
	b1 = bO
	b2 = bP
	ce = cd
at:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(h == 10) != 0 {
		goto au
	}
av:
	iD = m.G1
	if iD == 0 {
		goto aw
	}
	aq = bS
	aQ = bT
	aR = bU
	aS = bV
	aT = bW
	aU = bX
	aV = bY
	aW = bZ
	aX = b0
	aY = b1
	aZ = b2
	a0 = ce
d:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(h == 11) != 0 {
		goto ax
	}
ay:
	iG = m.G1
	if iG == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + -64
	dr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	du = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	iQ = *(*float64)(unsafe.Add(a, uint32(f)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+52))
	iR = *(*float64)(unsafe.Add(a, uint32(f)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = ds
	K = dD
	d = dt
	cg = du
	S = dv
	ch = dw
	T = dx
	U = dy
	b5 = iQ
	V = dz
	W = dA
	X = dB
	L = dC
	G = iR
	goto n
a:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = y
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = x
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = B
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - -64
	m.StepsLeft = b
	return 0
o:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	h = dK
	goto p
q:
	dM = m.G0
	ci = dM - 96
	m.G0 = ci
	c = ci
	N = base.B2i32(R < 0)
	goto r
s:
	if N != 0 {
		dh = b5
		goto aA
	}
	b6 = float64(2.299161e+06)
	switch R {
	case 0:
		cz = R
		z = b6
		goto C
	case 1:
		b8 = b6
		goto x
	default:
		dh = b6
	}
aA:
	b7 = dh
	goto t
u:
	ck = 0
	dP = m.G1
	if dP == 2 {
		goto aB
	}
	as = R
	a2 = ck
	a3 = 1
aC:
	dX = m.G1
	if dX == 2 {
		goto aD
	}
	a4 = ck
aE:
	d4 = m.G1
	cl = 0
	if base.B2i32(d4 == cl)|base.B2i32(a4 == cl) != 0 {
		goto aF
	}
	a5 = as
aG:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(a4 == 1) != 0 {
		goto aH
	}
aI:
	d9 = m.G1
	if d9 == 0 {
		goto aJ
	}
aK:
	ej = m.G1
	if ej == 1 {
		n = R
		o = K
		p = d
		q = S
		r = N
		s = T
		t = U
		A = b7
		u = V
		v = W
		w = X
		x = L
		B = G
		y = 0
		goto a
	}
	goto v
aB:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(a1)))
	dV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	as = dU
	a2 = dV
	a3 = dW
	goto aC
f:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = co
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cn
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a3
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	goto aK
aD:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	a4 = d3
	goto aE
aF:
	m.StepsLeft = b - 1
	d5 = Fn10738(m, as, a2, a3)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		cn = as
		co = 0
		goto f
	}
	a5 = d5
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5150(m, a5)
	a = m.M
	b = m.StepsLeft
	cm = 1
	d8 = m.G1
	if d8 == cm {
		cn = a5
		co = cm
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	em = *(*int32)(unsafe.Add(a, uint32(K)))
	at = em
	goto z
A:
	cp = 0
	eo = m.G1
	if eo == 2 {
		goto aL
	}
	e = at
	cq = cp
	Z = float64(0)
aM:
	ev = m.G1
	if ev == 2 {
		goto aN
	}
	aa = cp
aO:
	eC = m.G1
	if eC != 0 {
		goto aP
	}
	a8 = base.B2i32(e == 0)
aQ:
	eD = m.G1
	if eD == 0 {
		goto aR
	}
	a9 = a8
aS:
	eF = m.G1
	ct = 0
	if base.B2i32(eF == ct)|base.B2i32(aa == ct) != 0 {
		goto aT
	}
aU:
	eH = m.G1
	if eH == 0 {
		goto aV
	}
	cu = a9
aW:
	eI = m.G1
	if eI == 0 {
		goto aX
	}
	ab = cu
aY:
	eK = m.G1
	if eK == 0 {
		goto aZ
	}
a0:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aa == 1) != 0 {
		goto a1
	}
	b9 = Z
a2:
	eN = m.G1
	if eN == 0 {
		goto a3
	}
	ca = b9
a4:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aa == 2) != 0 {
		goto a5
	}
	cb = ca
a6:
	eQ = m.G1
	if eQ == 0 {
		goto a7
	}
	cc = cb
a8:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(aa == 3) != 0 {
		goto a9
	}
ba:
	eT = m.G1
	if eT == 0 {
		goto bb
	}
	di = cc
bc:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aa == 4) != 0 {
		goto bd
	}
	cx = e
be:
	eX = m.G1
	if eX == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cy = 1
	e7 = m.G1
	if e7 == cy {
		n = at
		o = K
		p = d
		q = S
		r = N
		s = T
		t = U
		A = b8
		u = V
		v = W
		w = X
		x = L
		B = G
		y = cy
		goto a
	}
	dj = ae
	goto B
aL:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(a7)))
	iS = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	e = et
	cq = eu
	Z = iS
	goto aM
c:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ag
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = e
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = af
	*(*float64)(unsafe.Add(a, uint32(ba)+8)) = ar
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	ae = float64(0)
	goto b
aN:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aa = eB
	goto aO
aP:
	a8 = cq
	goto aQ
aR:
	if a8 == 0 {
		goto bg
	}
bh:
	cr = 0
	cs = base.B2i32(e&1 == cr)
	if cs == cr {
		goto bi
	}
	a9 = cs
	goto aS
bg:
	eE = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cu = eE
		goto aW
	}
	goto bh
bi:
	ae = base.F64_convert_i32_s(e >> 1)
	goto b
aT:
	m.StepsLeft = b - 1
	Fn5041(m, e, 25187664)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		af = a9
		ar = Z
		ag = 0
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = eJ&31 - 4
	goto aY
aZ:
	switch ab {
	case 0:
		goto bj
	case 1:
		cc = Z
		goto a8
	default:
		di = Z
		goto bc
	case 6:
	case 11:
		ca = Z
		goto a4
	}
	goto a0
bj:
	iT = *(*float64)(unsafe.Add(a, uint32(e+12)))
	ae = iT
	goto b
a1:
	m.StepsLeft = b - 1
	iU = Fn4176(m, e)
	a = m.M
	b = m.StepsLeft
	cv = 1
	eM = m.G1
	if eM == cv {
		af = ab
		ar = Z
		ag = cv
		goto c
	}
	b9 = iU
	goto a2
a3:
	ae = b9
	goto b
a5:
	m.StepsLeft = b - 1
	iV = Fn7584(m, e)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		af = ab
		ar = ca
		ag = 2
		goto c
	}
	cb = iV
	goto a6
a7:
	ae = cb
	goto b
a9:
	m.StepsLeft = b - 1
	Fn5041(m, e, 25187664)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		af = ab
		ar = cc
		ag = 3
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cw = 4
	m.StepsLeft = b - 1
	eV = Fn7561(m, e, cw, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		af = ab
		ar = di
		ag = cw
		goto c
	}
	cx = eV
	goto be
bf:
	iW = *(*float64)(unsafe.Add(a, uint32(cx+12)))
	ae = iW
	goto b
D:
	au = cz
	goto E
F:
	bb = 0
	fa = m.G1
	if fa == 2 {
		goto bk
	}
	bc = 28445124
	ah = au
	cA = bb
	cB = bb
bl:
	fj = m.G1
	if fj == 2 {
		goto bm
	}
	cC = bb
bn:
	fq = m.G1
	if fq == 0 {
		goto bo
	}
	aw = bc
	be = cA
	ax = cB
bp:
	ft = m.G1
	cD = 0
	if base.B2i32(ft == cD)|base.B2i32(cC == cD) != 0 {
		goto bq
	}
	bf = aw
br:
	fw = m.G1
	if fw == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fG = m.G1
	if fG == 1 {
		n = au
		o = K
		p = d
		q = S
		r = N
		s = T
		t = U
		A = z
		u = V
		v = W
		w = X
		x = L
		B = G
		y = 2
		goto a
	}
	bg = cG
	goto G
bk:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(av)))
	fg = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bc = ff
	ah = fg
	cA = fi
	cB = fh
	goto bl
bt:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = be
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	cG = 0
	goto g
bm:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cC = fp
	goto bn
bo:
	fr = m.G0
	bd = fr - 16
	m.G0 = bd
	fs = *(*int32)(unsafe.Add(a, uint32(bc)))
	aw = fs
	be = bd + 8
	ax = bd
	goto bp
bq:
	m.StepsLeft = b - 1
	fu = Fn12389(m, aw, 1, be)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bt
	}
	bf = fu
	goto br
bs:
	if bf != 0 {
		goto bu
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cE
	dk = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	dl = 1000000000
	dm = base.I64_div_u_s(dk, dl)
	*(*int64)(unsafe.Add(a, uint32(ah))) = dm
	iY = dk - dm*dl
	*(*uint32)(unsafe.Add(a, uint32(ah)+8)) = uint32(iY)
	cF = cE
bv:
	m.G0 = ax + 16
	cG = cF
	goto g
bu:
	*(*int32)(unsafe.Add(a, _consts[2])) = bf
	cF = -1
	goto bv
H:
	az = bg
	goto I
J:
	if az != 0 {
		bF = az
		bG = K
		bH = d
		bI = S
		bJ = N
		bK = T
		bL = U
		bM = V
		bN = W
		bO = X
		bP = L
		cd = G
		goto ap
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = iZ
	bh = c + 16
	cf = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	if 18310926899920143615 <= uint64(cf-67908586878892801) {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, _consts[2])) = 61
	bj = 0
by:
	fK = base.B2i32(bj == 0)
	if bj == 0 {
		bS = fK
		bT = K
		bU = d
		bV = S
		bW = N
		bX = T
		bY = U
		bZ = V
		b0 = W
		b1 = X
		b2 = L
		ce = G
		goto at
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	O = fR
	ac = fL
	aA = base.B2i32(4294794494 < uint32(cH-86401))
	bk = cH
	aB = fQ
	ai = fP
	j = fM
	k = fN
	l = fO
	goto K
bw:
	bi = 0
	m.StepsLeft = b - 1
	Fn12488(m, cf, bi, c+48, c+52, bi, c+56)
	a = m.M
	b = m.StepsLeft
	i0 = int64(*(*int32)(unsafe.Add(a, uint32(bh)+36)))
	m.StepsLeft = b - 1
	fJ = Fn12487(m, cf+i0, bh)
	a = m.M
	b = m.StepsLeft
	if bi <= fJ {
		bj = bh
		goto by
	}
	goto bx
L:
	if aA != 0 {
		H = bk
		goto P
	}
	bl = 0
	goto M
N:
	aj = 0
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	al = 25288794
	ad = aj
	cI = aj
	cJ = aj
	bm = aj
bA:
	f4 = m.G1
	if f4 == 2 {
		goto bB
	}
	aC = aj
bC:
	gb = m.G1
	if gb == 0 {
		goto bD
	}
	bn = cI
	P = cJ
bE:
	gf = m.G1
	if gf == 0 {
		goto bF
	}
	aD = bn
bG:
	gg = m.G1
	cL = 0
	if base.B2i32(gg == cL)|base.B2i32(aC == cL) != 0 {
		goto bH
	}
	aE = aD
bI:
	gj = m.G1
	if gj == 0 {
		goto bJ
	}
	aF = bm
bK:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(aC == 1) != 0 {
		goto bL
	}
	bo = ad
bM:
	gp = m.G1
	if gp == 0 {
		goto bN
	}
	bp = al
	bq = bo
	br = aE
bO:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(aC == 2) != 0 {
		goto bP
	}
h:
	gv = m.G1
	if gv == 0 {
		goto bQ
	}
i:
	gF = m.G1
	if gF == 1 {
		n = O
		o = ac
		p = d
		q = aA
		r = bl
		s = aB
		t = ai
		A = z
		u = j
		v = k
		w = l
		x = L
		B = G
		y = 3
		goto a
	}
	goto O
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = fZ
	ad = f3
	cI = f0
	cJ = f1
	bm = f2
	goto bA
e:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bw
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bs
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bv
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 20
	goto i
bB:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	aC = ga
	goto bC
bD:
	gc = m.G0
	cK = gc - 16
	m.G0 = cK
	m.StepsLeft = b - 1
	gd = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bn = base.B2i32(ge&-3 == 0)
	P = cK
	goto bE
bF:
	if bn != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ad
	aD = P + 8
	goto bG
bH:
	m.StepsLeft = b - 1
	gh = Fn11036(m, aD)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		bs = al
		bt = ad
		bu = aD
		bv = bm
		bw = 0
		goto e
	}
	aE = gh
	goto bI
bJ:
	gk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aF = gk
	goto bK
bL:
	m.StepsLeft = b - 1
	gm = Fn4987(m, 0, aE, aF, al, ad)
	a = m.M
	b = m.StepsLeft
	cM = 1
	gn = m.G1
	if gn == cM {
		bs = al
		bt = ad
		bu = aE
		bv = aF
		bw = cM
		goto e
	}
	bo = gm
	goto bM
bN:
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bo
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = gq
	bq = gr
	br = P + 12
	goto bO
bP:
	cN = 1
	m.StepsLeft = b - 1
	gt = Fn10891(m, bp, bq, cN, br)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cN {
		bs = bp
		bt = bq
		bu = br
		bv = aF
		bw = 2
		goto e
	}
	goto h
bQ:
	m.G0 = P + 16
	goto i
Q:
	aG = c + 92
	aH = aB<<1 + 3801
	C = c + 12
	goto R
S:
	m.StepsLeft = b - 1
	Fn453(m, aH, float64(-1), aG, C)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		n = O
		o = ac
		p = d
		q = aG
		r = H
		s = aH
		t = ai
		A = z
		u = j
		v = k
		w = l
		x = C
		B = G
		y = 4
		goto a
	}
	goto T
U:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ac == 60 {
		goto bR
	}
	cO = ac
bS:
	Q = cO
	aI = base.B2i32(O+1073741824 < 0)
	E = gK
	F = ai + 1
	goto V
bR:
	cO = 59
	goto bS
W:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 5) != 0 {
		goto bT
	}
	cY = O
bU:
	aL = cY
	goto X
bT:
	bx = 0
	gN = m.G1
	if gN == 2 {
		goto bV
	}
	an = O
	cP = bx
	cQ = bx
bW:
	gV = m.G1
	if gV == 2 {
		goto bX
	}
	cR = bx
bY:
	g2 = m.G1
	if g2 == 0 {
		goto bZ
	}
	aJ = cP
	aK = cQ
b0:
	g4 = m.G1
	cT = 0
	if base.B2i32(g4 == cT)|base.B2i32(cR == cT) != 0 {
		goto b1
	}
	Y = aJ
b2:
	g7 = m.G1
	if g7 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hi = m.G1
	if hi == 1 {
		n = O
		o = Q
		p = d
		q = aI
		r = H
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = G
		y = 5
		goto a
	}
	cY = cX
	goto bU
bV:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(by)))
	gT = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(by)+8))
	an = gS
	cP = gT
	cQ = gU
	goto bW
b4:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aK
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cX = 0
	goto j
bX:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cR = g1
	goto bY
bZ:
	cS = an >> 31
	g3 = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = g3
	aK = cS ^ an - cS
	goto b0
b1:
	bz = 1
	m.StepsLeft = b - 1
	g5 = Fn4117(m, aJ, bz, bz)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == bz {
		goto b4
	}
	Y = g5
	goto b2
b3:
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bA&16384 != 0 {
		goto b5
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = aK
	cV = bA
	cW = 1
b6:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = cW
	if an < 0 {
		goto b7
	}
b8:
	cX = Y
	goto j
b5:
	cU = bA&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU
	cV = cU
	cW = aK
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV & -8193
	goto b8
Y:
	iX = *(*float64)(unsafe.Add(a, _consts[3]))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = hk
	J = iX
	goto Z
aa:
	c0 = 0
	m.StepsLeft = b - 1
	hm = Fn478(m, d, E, c0, c0, aL, H, J, I, F, l, k, j, Q, 12)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		n = aL
		o = Q
		p = d
		q = I
		r = H
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = J
		y = 6
		goto a
	}
	i = hm
	goto ab
ac:
	if i == 0 {
		aq = i
		aQ = Q
		aR = d
		aS = I
		aT = H
		aU = E
		aV = F
		aW = j
		aX = k
		aY = l
		aZ = C
		a0 = J
		goto d
	}
	if i&3 != 0 {
		aq = i
		aQ = Q
		aR = d
		aS = I
		aT = H
		aU = E
		aV = F
		aW = j
		aX = k
		aY = l
		aZ = C
		a0 = J
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if hp&31 != 12 {
		aq = i
		aQ = Q
		aR = d
		aS = I
		aT = H
		aU = E
		aV = F
		aW = j
		aX = k
		aY = l
		aZ = C
		a0 = J
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c2 = c1 & -2
	bC = c2
	ao = c2
	ap = c1
	goto ad
ae:
	aM = bC
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 25599972 {
		c3 = aM
		goto aj
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aM)+52))
	if bD != 0 {
		aM = bD
		goto b9
	}
	bE = bD
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5019(m, ao, 25599972)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		n = i
		o = bE
		p = ao
		q = I
		r = ap
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = J
		y = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	c4 = i + 20
	if ap&1 != 0 {
		goto ca
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = hv
cb:
	aN = c5
	goto al
ca:
	c5 = c4
	goto cb
am:
	m.StepsLeft = b - 1
	Fn458(m, aN, z)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		n = i
		o = aN
		p = ao
		q = I
		r = ap
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = J
		y = 8
		goto a
	}
	goto an
ao:
	m.G0 = c + 96
	m.StepsLeft = b
	return i
aq:
	hA = m.G1
	if hA == 2 {
		goto cc
	}
	aO = 25266668
cd:
	hH = m.G1
	if hH == 2 {
		goto ce
	}
	bQ = 0
cf:
	hO = m.G1
	c6 = 0
	if base.B2i32(hO == c6)|base.B2i32(bQ == c6) != 0 {
		goto cg
	}
	bR = aO
ch:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(bQ == 1) != 0 {
		goto ci
	}
cj:
	hT = m.G1
	if hT == 0 {
		goto ck
	}
cl:
	h4 = m.G1
	if h4 == 1 {
		n = bF
		o = bG
		p = bH
		q = bI
		r = bJ
		s = bK
		t = bL
		A = z
		u = bM
		v = bN
		w = bO
		x = bP
		B = cd
		y = 9
		goto a
	}
	goto ar
cc:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	aO = hG
	goto cd
k:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = c9
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + da
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = c8
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + da
	goto cl
ce:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	bQ = hN
	goto cf
cg:
	m.StepsLeft = b - 1
	hP = Fn5111(m, aO)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		c8 = aO
		c9 = 0
		goto k
	}
	bR = hP
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn5150(m, bR)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hS = m.G1
	if hS == c7 {
		c8 = bR
		c9 = c7
		goto k
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	h7 = m.G1
	if h7 == 2 {
		goto cm
	}
	aP = 25266736
cn:
	ie = m.G1
	if ie == 2 {
		goto co
	}
	b3 = 0
cp:
	im = m.G1
	db = 0
	if base.B2i32(im == db)|base.B2i32(b3 == db) != 0 {
		goto cq
	}
	b4 = aP
cr:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(b3 == 1) != 0 {
		goto cs
	}
ct:
	ir = m.G1
	if ir == 0 {
		goto cu
	}
cv:
	iC = m.G1
	if iC == 1 {
		n = bS
		o = bT
		p = bU
		q = bV
		r = bW
		s = bX
		t = bY
		A = z
		u = bZ
		v = b0
		w = b1
		x = b2
		B = ce
		y = 10
		goto a
	}
	goto av
cm:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aP = id
	goto cn
l:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = de
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	df = 4
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + df
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = dd
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + df
	goto cv
co:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	b3 = il
	goto cp
cq:
	m.StepsLeft = b - 1
	in = Fn5111(m, aP)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		dd = aP
		de = 0
		goto l
	}
	b4 = in
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5150(m, b4)
	a = m.M
	b = m.StepsLeft
	dc = 1
	iq = m.G1
	if iq == dc {
		dd = b4
		de = dc
		goto l
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5020(m, aq, 25261108)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		n = aq
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		A = z
		u = aW
		v = aX
		w = aY
		x = aZ
		B = a0
		y = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	b1 = Fn10772(m, l, 60, aK, Z)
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
	au = 28475400
ac:
	c9 = *(*float64)(unsafe.Add(a, uint32(au)))
	aa = au
	C = c9
	goto d
ab:
	au = 28475392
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
	Fn477(m, c, g, ax, f, G, r)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn470(m, cj, f, s+4, q, x)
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
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(uint32(aS*979+62617)>>5)&2047 + aV + cb - av + av>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
av:
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn470(m, n+cf+1, f, s+4, q, x)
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
	ce = Fn494(m, c, g, aw^31, f, s+12, s+8, G, r)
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
	Fn457(m, ab, o, E)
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
	cw = Fn10772(m, h, I, a3, i)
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
	Fn453(m, l, ar, ah, p)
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
	Fn453(m, l, D, aj, p)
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
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, cd, ce, cf, cg, ch, f, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, b, d, u, R, bj, aq, ar, as, bk, at, cs, ct, cu, cv, cw int32
	var cx, cy, i, cz, cA, bl, cB, S, e, cC, bm, au, bn, bo, cD, av int32
	var T, aw, ax, ay, az, aA, cE, bp, cF, bq, br, aB, aC, aD, aE, cG int32
	var aF, cH, bs, j, U, cI, bt, aG, cJ, cK, bu, cL, cM, bv, bw, cN int32
	var bx, aH, aI, aJ, by, V, cO, bz, cP, cQ, bA, bB, aK, v, C, W int32
	var w, cR, aL, cS, cT, cU, cV, cW, aM, cX, cY, cZ, D, bC, bD, c0 int32
	var c1, c2, c3, c4, c5, c6, bE, c7, c8, c9, da, X, aN, aO, db, bF int32
	var dc, dd, bG, de, df, dg, dh, di, dj, dk, aP, dl, dm, dn, bH, bI int32
	var do, E, dp, Y, dq, aQ, dr, aR, ds, dt, du, dv, dw, aS, dx, dy int32
	var dz, x, bJ, bK, dA, dB, dC, dD, dE, dF, dG, bL, dH, dI, bM, F int32
	var aT, dJ, bN, bO, dK, aU, aV, dL, bP, dM, dN, aW, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, aX, dW, dX, dY, bQ, dZ, Z, d0, d1, aa, d2, bR int32
	var d3, d4, aY, d5, aZ, ab, bS, G, ac, H, d6, I, d7, bT, d8, d9 int32
	var g, ea, a0, eb, ec, ad, ed, bU, bV, ee, ef, eg, bW, J, bX, y int32
	var ae, bY, af, eh, ag, bZ, a1, a2, ei, ah, ej, ek, el, em, en, K int32
	var eo, ep, eq, er, es, ai, aj, L, b0, a3, et, eu, ev, ew, ex, ey int32
	var ez, ak, eA, eB, a4, N, eC, b1, eD, eE, al, eF, eG, eH, O, am int32
	var eI, b2, eJ, eK, b3, eL, a5, eM, a6, eN, eO, b4, eP, eQ, eR, a7 int32
	var a8, a9, ba, eS, eT, eU, eV, eW, eX, P, eY, eZ, e0, e1, e2, k int32
	var bb, z, bc, A, bd, e3, e4, b5, Q, an, B, e5, e6, e7, e8, e9 int32
	var fa, be, fb, fc, fd, ao, bf, bg, fe, ff, fg, fh, fi, fj, fk, fl int32
	var b6, b7, fm, fn, b8, fo, fp, fq, fr, fs, ft, fu, bh, fv, fw, fx int32
	var b9, fy, ap, fz, ca, cb, bi, cc, fA, fB, fC, fD, fE, fF, l, n int32
	var o, p, q, r, s, fG, fH, fI, fJ, fK, fL, h, fM, fN, fO int32
	_ = eP
	t = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	b = l0
	d = l1
	u = l2
	R = l3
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
	S = bj
	e = bk
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	T = R
	aw = S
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
	bq = T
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
	U = br
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	aK = U
	v = aB
	C = aC
	W = aD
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
	Z = aQ
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	aa = W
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
	ab = Z
	bS = v
	G = C
	ac = aa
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
	ad = ab
T:
	ed = m.G1
	if ed == 0 {
		goto U
	}
	J = g
	bX = ad
	y = I
	ae = G
	bY = ac
	af = H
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
	e2 = m.G1
	if e2 == 0 {
		goto c
	}
	k = J
	bb = a1
	z = y
	bc = ae
	A = a2
	bd = af
d:
	e3 = m.G1
	if e3 == 0 {
		goto aa
	}
	Q = bb
	an = bc
	B = bd
ab:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
	ap = an
ad:
	fz = m.G1
	if fz == 0 {
		goto ae
	}
c:
	fC = m.G1
	if fC == 0 {
		goto af
	}
e:
	fF = m.G1
	if fF == 0 {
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
	R = ck
	bj = cl
	aq = cm
	ar = co
	as = cn
	bk = cp
	at = cq
	goto l
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = s
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fL)))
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
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 40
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
	S = base.B2i32(cB&1 == 0)
	e = bl
	goto p
q:
	if S != 0 {
		bq = R
		br = S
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av - au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au - bm
	T = e + 16
	aw = bm
	ax = au
	ay = av
	az = bn
	aA = bo
	goto r
s:
	m.StepsLeft = c - 1
	Fn7694(m, b, 25401465, T)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = T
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
	U = base.B2i32(bs == 0)
	goto y
z:
	if U != 0 {
		aZ = j
		ab = U
		bS = aB
		G = aC
		ac = aD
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
	W = bA
	w = aJ
	goto A
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bw = cJ
	goto ak
al:
	V = d - aI
	cO = base.B2i32(V == aH)
	if V == aH {
		J = j
		bX = aI
		y = aG
		ae = V
		bY = cO
		af = aJ
		goto V
	}
	bz = V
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
	X = D
	aN = bC
	aO = bD
as:
	db = m.G1
	bF = 0
	if base.B2i32(db == bF)|base.B2i32(bE == bF) != 0 {
		goto at
	}
	bG = X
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
		q = W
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
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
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
	X = da
	aN = c9
	aO = c8
	goto as
at:
	m.StepsLeft = c - 1
	dc = Fn9437(m, aO, aN, X)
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
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Y != 0 {
		goto ax
	}
ay:
	aQ = Y
	goto E
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	m.StepsLeft = c - 1
	Fn5643(m, dq)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5643(m, Y)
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
		q = W
		r = w
		s = 2
		goto a
	}
	Z = bQ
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
		aW = bN + 28478459
		goto g
	}
aM:
	bO = 28478660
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
	Fn4979(m, aU, 25295169, F)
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
	aa = d1
	goto I
J:
	bR = 1
	m.StepsLeft = c - 1
	d3 = Fn10772(m, aa, Z, bR, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == bR {
		l = E
		n = Z
		o = v
		p = C
		q = aa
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
	d8 = Fn5554(m, bT, 16)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == bT {
		l = aZ
		n = ab
		o = I
		p = G
		q = ac
		r = H
		s = 4
		goto a
	}
	g = d8
	goto R
S:
	a0 = 1
	m.StepsLeft = c - 1
	eb = Fn5554(m, a0, a0)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == a0 {
		l = g
		n = ab
		o = I
		p = G
		q = ac
		r = H
		s = 5
		goto a
	}
	ad = eb
	goto T
U:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bU)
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
	ag = u - d
	bZ = base.B2i32(y <= ag^2147483647)
	if y <= ag^2147483647 {
		k = J
		bb = bZ
		z = y
		bc = ae
		A = ag
		bd = af
		goto d
	}
	a1 = bZ
	a2 = ag
	goto X
Y:
	ah = 0
	ej = m.G1
	if ej == 2 {
		goto aP
	}
	ai = b
	aj = 25252119
	L = ah
	b0 = ah
	a3 = ah
aQ:
	et = m.G1
	if et == 2 {
		goto aR
	}
	ak = ah
aS:
	eA = m.G1
	if eA == 0 {
		goto aT
	}
	N = b0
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
	O = L
	am = a3
aY:
	eI = m.G1
	if O != 0 {
		goto aZ
	}
	b2 = 1
a0:
	if b2 != 0 {
		goto a1
	}
	a6 = O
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
	e1 = m.G1
	if e1 == 1 {
		l = J
		n = a1
		o = y
		p = ae
		q = a2
		r = af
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
	ai = eo
	aj = es
	L = ep
	b0 = eq
	a3 = er
	goto aQ
b:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ba
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = a9
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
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
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = L
	N = a4
	goto aU
aV:
	m.StepsLeft = c - 1
	eD = Fn9304(m, aj, L)
	a = m.M
	c = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		a7 = aj
		a8 = L
		a9 = a3
		ba = 0
		goto b
	}
	al = eD
	goto aW
aX:
	m.StepsLeft = c - 1
	eG = Fn1287(m, ai)
	a = m.M
	c = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, _consts[10]))
	O = eH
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
	a5 = O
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
	eK = Fn9884(m, 25212951, 13)
	a = m.M
	c = m.StepsLeft
	b3 = 1
	eL = m.G1
	if eL == b3 {
		a7 = al
		a8 = O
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
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	goto a4
a5:
	b4 = 1
	m.StepsLeft = c - 1
	eP = Fn10772(m, am, a6, b4, N)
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
	m.StepsLeft = c - 1
	Fn1238(m, ai)
	a = m.M
	c = m.StepsLeft
	m.G0 = N + 16
	goto i
aa:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = z + A
	Q = b5
	an = b5 + 1
	B = e4
	goto ab
ac:
	e6 = m.G1
	if e6 == 2 {
		goto bc
	}
	ao = B
	bf = an
	bg = 1
bd:
	fe = m.G1
	ff = m.G1
	if ff == 2 {
		goto be
	}
	b6 = 0
bf:
	if base.B2i32(fe == 0)|base.B2i32(b6 == 0) != 0 {
		goto bg
	}
	b8 = ao
bh:
	fo = m.G1
	if fo == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fy = m.G1
	if fy == 1 {
		l = k
		n = Q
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
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 12
	fa = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(be)))
	fc = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ao = fb
	bf = fc
	bg = fd
	goto bd
bj:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	b9 = 0
	goto j
be:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	b6 = fl
	goto bf
bg:
	b7 = 0
	m.StepsLeft = c - 1
	fm = Fn5738(m, ao, bf, bg, b7)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bj
	}
	b8 = fm
	goto bh
bi:
	b9 = b8
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ap
	if A != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	fA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+fA))) = uint8(fB)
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
	fD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u - fE
	goto e
ag:
	m.G0 = e + 48
	goto ah
}
func Fn1684(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM, b, aw, A int32
	var r, V, i, bN, bO, bP, bQ, bR, bS, bT, g, bU, B, bV, ax, C int32
	var j, bW, ay, D, e, bX, W, X, k, az, E, bY, bZ, F, G, b0 int32
	var aA, b1, b2, Y, b3, aB, Z, aC, aD, b4, H, aE, aF, aG, aH, l int32
	var aI, d, I, b5, aJ, aK, b6, J, K, aL, aM, L, s, aN, aO, aP int32
	var aQ, aR, N, aS, O, b7, P, aT, b8, b9, aU, aV, ca, aa, aW, aX int32
	var aY, aZ, ab, a0, a1, cb, a2, a3, a4, Q, ac, ad, cc, a5, cd, ce int32
	var cf, a6, a7, a8, ae, a9, cg, ch, ci, ba, bb, cj, ck, bc, cl, R int32
	var S, T, af, U, cm, cn, bd, co, ag, cp, be, bf, ah, ai, aj, ak int32
	var al, cq, bg, cr, cs, ct, cu, cv, cw, cx, bh, cy, cz, cA, cB, cC int32
	var cD, cE, bi, cF, cG, n, am, cH, bj, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, bk, cQ, cR, cS, cT, cU, cV, cW, an, ao, ap, aq, ar, as, at int32
	var cX, bl, cY, cZ, c0, c1, c2, c3, c4, bm, c5, c6, c7, c8, c9, da int32
	var db, bn, dc, dd, o, au, de, bo, df, dg, dh, di, dj, dk, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, bq, br, bs, bt, bu, bv, bw, du int32
	var bx, dv, dw, dx, dy, dz, dA, dB, by, dC, dD, dE, dF, dG, dH, dI int32
	var bz, dJ, dK, p, av, dL, bA, dM, dN, dO, dP, dQ, dR, dS, dT, bB int32
	var dU, dV, dW, dX, dY, dZ, d0, t, u, v, w, x, y, z, d1, d2 int32
	var d3, d4, d5, d6, q, d7, d8, d9 int32
	_, _, _, _, _ = b5, b6, cI, df, dM
	f = 0
	bC = m.G1
	if bC == 2 {
		goto d
	}
	b = l0
	aw = f
	A = f
	r = f
	V = f
	i = f
e:
	bN = m.G1
	if bN == 2 {
		goto f
	}
	g = f
g:
	bU = m.G1
	if bU != 0 {
		goto h
	}
	B = base.B2i32(b == 0)
i:
	bV = m.G1
	if bV == 0 {
		goto j
	}
	C = B
	j = V
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	D = C
	e = A
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	k = D
	az = f
	E = r
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	F = E
	G = i
q:
	b0 = m.G1
	aA = 0
	if base.B2i32(b0 == aA)|base.B2i32(g == aA) != 0 {
		goto r
	}
	Y = k
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	Z = Y
	aC = F
	aD = G
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	R = Z
	S = e
	T = aC
	af = j
	U = aD
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	ag = R
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	ah = ag
	ai = S
	aj = T
	ak = af
	al = U
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	an = b
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = g
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(at == 3) != 0 {
		goto F
	}
G:
	dt = m.G1
	if dt == 0 {
		goto H
	}
	bq = an
	br = ao
	bs = ap
	bt = aq
	bu = ar
	bv = as
	bw = at
I:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(bw == 4) != 0 {
		goto J
	}
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = bH
	aw = bL
	A = bM
	r = bI
	V = bJ
	i = bK
	goto e
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = z
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = y
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	m.StepsLeft = c
	return 0
f:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	g = bT
	goto g
h:
	B = aw
	goto i
j:
	if B != 0 {
		bq = b
		br = B
		bs = A
		bt = r
		bu = V
		bv = i
		bw = g
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = base.B2i32(ax == 0)
	j = ax
	goto k
l:
	if C != 0 {
		an = b
		ao = C
		ap = A
		aq = r
		ar = j
		as = i
		at = g
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = base.B2i32(ay == 0)
	e = ay
	goto m
n:
	if D != 0 {
		ah = D
		ai = e
		aj = r
		ak = j
		al = i
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if X != W {
		k = X
		az = W
		E = base.B2i32(e != 1)
		goto o
	}
	m.StepsLeft = c
	return 1
p:
	if E != 0 {
		Z = k
		aC = E
		aD = i
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = bZ
	G = az - k
	goto q
r:
	m.StepsLeft = c - 1
	b1 = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, F, k, G)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		t = b
		u = k
		v = e
		w = F
		x = j
		y = G
		z = 0
		goto a
	}
	Y = b1
	goto s
t:
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213179
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	m.StepsLeft = c
	return 1
v:
	H = 2
	aE = base.B2i32(e != H)
	if e != H {
		goto M
	}
	aF = H
N:
	if e != H {
		goto O
	}
	aG = 3
P:
	aH = base.B2i32(e == 2)
	l = Z
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	d = aI & 255
	if 0 <= aI {
		aL = d
		aM = 1
		goto b
	}
	if d&224 != 192 {
		goto R
	}
	L = d & 31
	s = 2
c:
	aN = 1
	aO = s - aN
	aP = 3
	aQ = aO & aP
	if uint32(aP) <= uint32(s-2) {
		goto S
	}
	aX = L
	aY = aN
T:
	aZ = aX
	ab = aY + l
	a0 = aQ
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = aZ << 6
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a2 = a1 | cb&63
	a3 = 1
	a4 = a0 - a3
	if a4 != 0 {
		aZ = a2
		ab = ab + a3
		a0 = a4
		goto U
	}
	Q = a2
	ac = a1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + s
	if 65535 < uint32(ac) {
		goto W
	}
	ad = Q
X:
	a6 = aE
	a7 = ad
	a8 = int32(uint32(ad) >> 8)
	ae = 2
	a9 = aH
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(a9+cg))) = uint8(a8)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(ch+a6))) = uint8(a7)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = ae + ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb != cj {
		l = bb
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = cl
	S = bc
	T = ba - bc
	af = ae
	U = ck
	goto w
M:
	aF = 3
	goto N
O:
	aG = 2
	goto P
W:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = Q - 65536
	cd = int32(uint32(a5)>>18) - 40
	*(*uint8)(unsafe.Add(a, uint32(aH+cc))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cf = int32(uint32(a5) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(aE+ce))) = uint8(cf)
	a6 = aF
	a7 = Q
	a8 = int32(uint32(ac)>>8) - 36
	ae = 4
	a9 = aG
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + aM
	ad = aL
	goto X
R:
	I = d & 248
	b5 = base.B2i32(I == 240)
	if I == 240 {
		goto Z
	}
	aJ = 0
aa:
	if I == 240 {
		goto ab
	}
	aK = 0
ac:
	b6 = base.B2i32(d&240 == 224)
	if d&240 == 224 {
		goto ad
	}
	J = aK
ae:
	if d&240 == 224 {
		goto af
	}
	K = aJ
ag:
	if d&240 == 224 {
		L = J
		s = K
		goto c
	}
	if I != 240 {
		aL = J
		aM = K
		goto b
	}
	L = J
	s = K
	goto c
Z:
	aJ = 4
	goto aa
ab:
	aK = d & 7
	goto ac
ad:
	J = d & 15
	goto ae
af:
	K = 3
	goto ag
S:
	aR = L
	N = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = 12
	O = l + N
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	P = 63
	aT = 6
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	aU = (aR<<(uint(aS)%32)|b7&P<<(uint(aT)%32)|b8&P)<<(uint(aS)%32) | b9&P<<(uint(aT)%32)
	aV = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aV))))
	aa = aU | ca&P
	aW = N + aV
	if aO&-4 != aW {
		aR = aa
		N = aW
		goto ah
	}
	if aQ == 0 {
		Q = aa
		ac = aU
		goto V
	}
	aX = aa
	aY = N + 5
	goto T
x:
	m.StepsLeft = c - 1
	cn = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, R, S, T)
	a = m.M
	c = m.StepsLeft
	bd = 1
	co = m.G1
	if co == bd {
		t = b
		u = R
		v = S
		w = T
		x = af
		y = U
		z = bd
		goto a
	}
	ag = cn
	goto y
z:
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213179
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	m.StepsLeft = c
	return 1
B:
	bg = 0
	cr = m.G1
	if cr == 2 {
		goto ai
	}
	bh = bg
aj:
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	bi = bg
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	am = bh
an:
	cH = m.G1
	bj = 0
	if base.B2i32(cH == bj)|base.B2i32(bi == bj) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
ar:
	cV = m.G1
	if cV == 1 {
		t = b
		u = ah
		v = ai
		w = aj
		x = ak
		y = al
		z = 2
		goto a
	}
	goto C
ai:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bh = cx
	goto aj
as:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + bk
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = am
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bk
	goto ar
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bi = cE
	goto al
am:
	cG = m.G0
	n = cG - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 38
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25246444
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298338
	*(*int32)(unsafe.Add(a, uint32(n))) = 25251296
	am = n
	goto an
ao:
	m.StepsLeft = c - 1
	cI = Fn12569(m, 28474384, 25401602, am)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bl = 0
	cY = m.G1
	if cY == 2 {
		goto at
	}
	bm = bl
au:
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	bn = bl
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	au = bm
ay:
	de = m.G1
	bo = 0
	if base.B2i32(de == bo)|base.B2i32(bn == bo) != 0 {
		goto az
	}
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
aC:
	ds = m.G1
	if ds == 1 {
		t = an
		u = ao
		v = ap
		w = aq
		x = ar
		y = as
		z = 3
		goto a
	}
	goto G
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bm = c4
	goto au
aD:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bp
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bp
	goto aC
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bn = db
	goto aw
ax:
	dd = m.G0
	o = dd - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 37
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25246444
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298338
	*(*int32)(unsafe.Add(a, uint32(o))) = 25217493
	au = o
	goto ay
az:
	m.StepsLeft = c - 1
	df = Fn12569(m, 28474384, 25401602, au)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = 0
	dv = m.G1
	if dv == 2 {
		goto aE
	}
	by = bx
aF:
	dC = m.G1
	if dC == 2 {
		goto aG
	}
	bz = bx
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	av = by
aJ:
	dL = m.G1
	bA = 0
	if base.B2i32(dL == bA)|base.B2i32(bz == bA) != 0 {
		goto aK
	}
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
aN:
	dZ = m.G1
	if dZ == 1 {
		t = bq
		u = br
		v = bs
		w = bt
		x = bu
		y = bv
		z = 4
		goto a
	}
	goto K
aE:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	by = dB
	goto aF
aO:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bB
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = av
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bB
	goto aN
aG:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bz = dI
	goto aH
aI:
	dK = m.G0
	p = dK - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25246444
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298338
	*(*int32)(unsafe.Add(a, uint32(p))) = 25214930
	av = p
	goto aJ
aK:
	m.StepsLeft = c - 1
	dM = Fn12569(m, 28474384, 25401602, av)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eq, er, es, et, eu, n, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, c, R, S, E, cg, ch, ci, cj, ck, cl, eF, eG, eH, eI, eJ int32
	var eK, eL, d, eM, eN, cm, cn, co, cp, T, U, bh, bi, p, eO, cq int32
	var v, w, x, eP, cr, at, au, eQ, cs, bj, eR, eS, eT, eU, eV, V int32
	var eW, eX, eY, eZ, e0, y, av, bk, ct, bl, e1, e2, e3, e4, e5, e6 int32
	var e7, aw, e8, e9, ax, ay, az, fa, cu, fb, fc, aA, fd, cv, fe, ff int32
	var fg, bm, aB, bn, aC, fh, fi, cw, fj, aD, fk, fl, cx, fm, bo, bp int32
	var bq, br, fn, fo, fp, fq, fr, fs, W, ft, fu, fv, cy, fw, bs, fx int32
	var aE, bt, fy, bu, fz, fA, fB, fC, fD, aF, fE, fF, fG, fH, aG, bv int32
	var cz, cA, fI, fJ, fK, fL, fM, fN, fO, cB, fP, fQ, fR, bw, bx, fS int32
	var cC, fT, fU, cD, fV, fW, fX, fY, fZ, f0, f1, aH, f2, f3, f4, cE int32
	var cF, f5, cG, F, cH, f6, aI, f7, cI, f8, f9, by, ga, gb, aJ, bz int32
	var gc, t, cJ, cK, cL, q, bA, gd, cM, cN, ge, cO, bB, aK, bC, gf int32
	var bD, gg, gh, gi, gj, gk, cP, gl, gm, G, cQ, gn, gp, gq, gr, gs int32
	var gt, gu, cR, gv, cS, bE, X, gw, gx, cT, gy, gz, cU, gA, gB, cV int32
	var gC, aL, Y, gD, cW, gE, cX, gF, cY, cZ, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, c0, gQ, gR, gS, gT, gU, aM, aN, gV, bF, c1, z int32
	var aO, r, Z, gW, c2, gX, H, gY, gZ, g0, g1, g2, aa, g3, g4, g5 int32
	var g6, g7, aP, c3, c4, c5, c6, g8, g9, ha, hb, hc, hd, he, aQ, hf int32
	var hg, c7, c8, c9, bG, hh, hi, ab, ac, ad, aR, hj, da, aS, hk, db int32
	var hl, hm, ae, hn, dc, I, dd, ho, de, aT, hp, hq, df, hr, J, hs int32
	var bH, ht, aU, hu, hv, bI, hw, hx, dg, hy, bJ, bK, bL, bM, hz, hA int32
	var hB, hC, hD, hE, af, hF, hG, hH, dh, hI, bN, hJ, bO, hK, di, ag int32
	var K, hL, dj, hM, dk, hN, hO, hP, hQ, hR, dl, hS, hT, ah, dm, hU int32
	var hV, hW, hX, hY, hZ, h0, dn, h1, h2, bP, h3, do, h4, h5, dp, h6 int32
	var h7, h8, h9, ia, ib, ic, dq, id, ie, ig, dr, ih, bQ, ii, bR, ij int32
	var aV, ik, bS, il, im, in, io, ip, aW, iq, ir, is, it, aX, bT, ds int32
	var dt, iu, iv, iw, ix, iy, iz, iA, du, iB, iC, iD, bU, bV, iE, dv int32
	var iF, iG, dw, iH, iI, iJ, iK, iL, iM, iN, aY, iO, iP, iQ, dx, iR int32
	var dy, aZ, A, ai, iS, iT, dz, iU, iV, dA, iW, dB, dC, dD, dE, bW int32
	var dF, dG, iX, bX, bY, iY, dH, B, dI, dJ, bZ, dK, C, dL, a0, iZ int32
	var b0, dM, dN, a1, s, D, aj, i0, dO, i1, L, i2, i3, i4, i5, i6 int32
	var ak, i7, i8, i9, ja, jb, a2, dP, dQ, dR, dS, jc, jd, je, jf, jg int32
	var jh, ji, a3, jj, jk, dT, dU, dV, b1, jl, jm, al, am, an, a4, jn int32
	var dW, a5, jo, dX, jp, jq, ao, jr, dY, N, dZ, js, d0, a6, jt, ju int32
	var d1, jv, O, jw, b2, jx, a7, jy, jz, b3, jA, jB, d2, jC, b4, b5 int32
	var b6, b7, jD, jE, jF, jG, jH, jI, ap, jJ, jK, jL, d3, jM, b8, jN int32
	var a8, jO, d4, P, Q, jP, d5, jQ, d6, jR, jS, jT, jU, jV, d7, jW int32
	var jX, aq, d8, jY, jZ, j0, j1, j2, j3, j4, d9, j5, j6, b9, j7, ea int32
	var j8, j9, eb, ka, kb, kc, kd, ke, kf, kg, ec, kh, ki, kj, ed, kk int32
	var ca, kl, ar, km, a9, kn, cb, ko, kp, kq, kr, ks, ba, kt, ku, kv int32
	var kw, bb, cc, ee, ef, kx, ky, kz, kA, kB, kC, kD, eg, kE, kF, kG int32
	var cd, ce, kH, eh, kI, kJ, ei, kK, kL, kM, kN, kO, kP, kQ, bc, kR int32
	var kS, kT, ej, kU, ek, as, cf, bd, be, kV, bf, kW, el, kX, kY, em int32
	var kZ, k0, en, k1, eo, bg, k2, e, f, g, h, i, j, k, l, k3 int32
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
	E = l3
	cg = u
	ch = u
	ci = u
	cj = u
	ck = u
	cl = u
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
	T = cg
	U = ch
	bh = ci
	bi = cj
	p = ck
w:
	eO = m.G1
	if eO == 0 {
		goto x
	}
	v = bh
	w = bi
	x = cl
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	at = T
	au = U
A:
	eQ = m.G1
	cs = 0
	if base.B2i32(eQ == cs)|base.B2i32(d == cs) != 0 {
		goto B
	}
	bs = at
C:
	fx = m.G1
	if fx == 0 {
		F = bs
		cH = au
		goto D
	}
	aE = bs
	bt = au
E:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	cG = aE
G:
	F = cG
	cH = bt
D:
	f6 = m.G1
	if f6 == 0 {
		goto H
	}
	aI = cH
I:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	by = aI
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	aJ = E
	bz = v
M:
	gc = m.G1
	if gc == 0 {
		goto N
	}
	t = w
O:
	cJ = aJ
	cK = F
	cL = by
	q = bz
	bA = x
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = m.G1
	if gd == 0 {
		goto Q
	}
	bB = cJ
	aK = cK
	bC = cL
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
	z = bB
	aO = aK
	r = bC
	Z = bA
V:
	gW = m.G1
	c2 = 0
	if Z&base.B2i32(gW == c2) == c2 {
		goto W
	}
	bO = aO
X:
	hK = m.G1
	if hK == 0 {
		goto Y
	}
	ag = bO
	K = Z
Z:
	hL = m.G1
	dj = 0
	if K&base.B2i32(hL == dj) == dj {
		goto aa
	}
	bR = ag
ab:
	ij = m.G1
	if ij != 0 {
		goto ac
	}
	aV = z - r
ad:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	dy = bR
af:
	aZ = aV
	A = dy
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
	dA = aZ
aj:
	iW = m.G1
	if iW == 0 {
		goto ak
	}
	dC = dA
	dD = A
	dE = r
	bW = q
	dF = t
	dG = ai
al:
	iX = m.G1
	if iX == 0 {
		goto am
	}
	dH = c
	B = dC
	dI = dD
an:
	dJ = dH
	bZ = dI
	dK = dE
	C = bW
	dL = dF
	a0 = dG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = m.G1
	if iZ == 0 {
		goto ap
	}
	a1 = dJ
	s = bZ
	D = dK
	aj = dL
aq:
	i0 = m.G1
	if aj != 0 {
		goto ar
	}
	dO = 1
as:
	if dO != 0 {
		goto at
	}
	a8 = a1
au:
	jO = m.G1
	if jO == 0 {
		goto av
	}
	P = aj
	Q = a0
aw:
	jP = m.G1
	d5 = 0
	if Q&base.B2i32(jP == d5) == d5 {
		goto ax
	}
	ar = a8
ay:
	km = m.G1
	if km != 0 {
		goto az
	}
	a9 = D - ar
aA:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	ek = ar
aC:
	as = ek
	cf = a9
	bd = P
	be = Q
h:
	kV = m.G1
	if kV == 0 {
		goto aD
	}
	bf = cf
aE:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	em = bf
aG:
	kZ = m.G1
	if kZ == 0 {
		goto aH
	}
	eo = C
aI:
	bg = eo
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
	E = ex
	cg = ey
	ch = ez
	ci = eA
	cj = eB
	ck = eC
	cl = eD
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
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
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
	cm = eN - 48
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	T = cn
	U = co
	bh = cp
	bi = base.B2i32(cn != cp)
	p = cm
	goto w
x:
	if bi != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(U)+16))
		v = bh - T
		w = cq
		x = base.B2i32(cq == 0)
		goto y
	}
	bg = 0
	goto c
z:
	if x != 0 {
		aE = T
		bt = U
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	at = T - cr
	au = cr
	goto A
B:
	bj = 0
	eR = m.G1
	if eR == 2 {
		goto aK
	}
	y = w
	av = at
	bk = v
	ct = bj
	bl = bj
aL:
	e1 = m.G1
	if e1 == 2 {
		goto aM
	}
	aw = bj
aN:
	e8 = m.G1
	if e8 == 0 {
		goto aO
	}
	ay = bk
	az = ct
aP:
	fa = m.G1
	cu = 0
	if base.B2i32(fa == cu)|base.B2i32(aw == cu) != 0 {
		goto aQ
	}
	aA = av
aR:
	fd = m.G1
	if fd == 0 {
		goto aS
	}
	aB = aA
	bn = ay
	aC = bl
aT:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aw == 1) != 0 {
		goto aU
	}
	aD = bn
aV:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aw == 2) != 0 {
		goto aW
	}
aX:
	cx = aD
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
		f = E
		g = at
		h = au
		i = v
		j = w
		k = x
		l = 0
		goto a
	}
	bs = cy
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
	bk = eX
	ct = eY
	bl = eZ
	goto aL
d:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = br
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bq
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	cy = 0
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
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bk
	ay = ax + 12
	az = ax
	goto aP
aQ:
	m.StepsLeft = b - 1
	fb = Fn9530(m, y, av, ay)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		bo = av
		bp = ay
		bq = bl
		br = 0
		goto d
	}
	aA = fb
	goto aR
aS:
	if aA == 0 {
		goto a0
	}
	cv = y + 16
	fe = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ff&32 != 0 {
		goto a1
	}
	bm = cv
a2:
	aB = aA - bm
	bn = bm
	aC = fe
	goto aT
a0:
	cx = 2
	goto aY
a1:
	fg = *(*int32)(unsafe.Add(a, uint32(cv)))
	bm = fg
	goto a2
aU:
	m.StepsLeft = b - 1
	fi = Fn9529(m, y, aB, aC)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fj = m.G1
	if fj == cw {
		bo = aB
		bp = bn
		bq = aC
		br = cw
		goto d
	}
	aD = fi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9509(m, aD, y)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bo = aB
		bp = aD
		bq = aC
		br = 2
		goto d
	}
	goto aX
aZ:
	m.G0 = az + 16
	cy = cx
	goto i
F:
	bu = 0
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	aG = aE
	bv = v
	cz = bu
	cA = bu
a4:
	fI = m.G1
	if fI == 2 {
		goto a5
	}
	cB = bu
a6:
	fP = m.G1
	if fP == 0 {
		goto a7
	}
	bw = cz
	bx = cA
a8:
	fS = m.G1
	cC = 0
	if base.B2i32(fS == cC)|base.B2i32(cB == cC) != 0 {
		goto a9
	}
	cD = aG
ba:
	fV = m.G1
	if fV == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cF = 1
	f5 = m.G1
	if f5 == cF {
		e = c
		f = E
		g = aE
		h = bt
		i = v
		j = w
		k = x
		l = cF
		goto a
	}
	cG = cE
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
	bv = fF
	cz = fH
	cA = fG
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
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bw
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 16
	cE = 0
	goto j
a5:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cB = fO
	goto a6
a7:
	fQ = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	fR = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	bw = fQ
	bx = fR
	goto a8
a9:
	m.StepsLeft = b - 1
	fT = Fn9412(m, bw, aG, bv, bx)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bc
	}
	cD = fT
	goto ba
bb:
	cE = cD
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = F
	aI = p + 32
	goto I
J:
	cI = 1
	m.StepsLeft = b - 1
	f8 = Fn10772(m, R, S, cI, aI)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cI {
		e = c
		f = E
		g = F
		h = aI
		i = v
		j = w
		k = x
		l = 2
		goto a
	}
	by = f8
	goto K
L:
	gb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aJ = base.B2i32(E == 0)
	bz = gb
	goto M
N:
	if aJ != 0 {
		dC = aJ
		dD = F
		dE = by
		bW = bz
		dF = w
		dG = x
		goto al
	}
	t = c + 8
	goto O
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cN = cM + 8
	ge = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cO = base.B2i32(cN != ge)
	if cO == 0 {
		goto bd
	}
be:
	bB = cO
	aK = cM
	bC = cN
	goto R
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto be
S:
	bD = 0
	gg = m.G1
	if gg == 2 {
		goto bf
	}
	G = aK
	cQ = bD
bg:
	gn = m.G1
	if gn == 2 {
		goto bh
	}
	cR = bD
bi:
	gv = m.G1
	if gv == 0 {
		goto bj
	}
	bE = bD
	X = cQ
bk:
	gw = m.G1
	if gw == 0 {
		goto bl
	}
	cT = bE
bm:
	gy = m.G1
	if gy == 0 {
		goto bn
	}
bo:
	gF = m.G1
	cY = 0
	if base.B2i32(gF == cY)|base.B2i32(cR == cY) != 0 {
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
		f = bB
		g = aK
		h = bC
		i = q
		j = t
		k = bA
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
	cP = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(cP)))
	gm = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	G = gl
	cQ = gm
	goto bg
bv:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cZ
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = G
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = X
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
	cR = gu
	goto bi
bj:
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bE = base.B2i32(cS == 0)
	X = cS
	goto bk
bl:
	if bE != 0 {
		goto b
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	cT = base.B2i32(gx != 1)
	goto bm
bn:
	if cT != 0 {
		goto bs
	}
	gz = *(*int32)(unsafe.Add(a, _consts[12]))
	cU = X - gz
	if uint32(cU) <= 131071 {
		goto bw
	}
	cV = *(*int32)(unsafe.Add(a, _consts[13]))
	gC = *(*int32)(unsafe.Add(a, _consts[14]))
	aL = gC
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == cV {
		goto bo
	}
	Y = aL - 8
	gD = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	cW = X - gD
	if 131071 < uint32(cW) {
		aL = Y
		goto bx
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	cX = int32(int64(gE) | int64(int32(1)<<(uint(int32(uint32(cW)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cX
	if Y == cV {
		goto b
	}
	if cX != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2015(m, 28479280, Y)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	gA = 28479280
	gB = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = int32(int64(gB) | int64(int32(1)<<(uint(int32(uint32(cU)>>12))%32)))
	goto b
bp:
	cZ = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25329068, cZ)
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
	Fn5643(m, X)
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
		bF = *(*int32)(unsafe.Add(a, uint32(aN)))
		*(*int32)(unsafe.Add(a, uint32(c))) = bF
		c1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
		z = c1
		aO = aN
		r = bF
		Z = base.B2i32(bF != c1)
		goto V
	}
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ep
	bg = q
	goto c
W:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bN = aO
bz:
	hJ = m.G1
	if hJ == 0 {
		aZ = z
		A = bN
		ai = Z
		goto g
	}
	bO = bN
	goto X
by:
	H = 0
	gY = m.G1
	if gY == 2 {
		goto bA
	}
	aP = H
	c3 = H
	c4 = H
	c5 = H
	c6 = H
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
	ab = c3
	ac = c4
	ad = c5
	aR = c6
bF:
	hj = m.G1
	if hj == 0 {
		goto bG
	}
	aS = aP
bH:
	hk = m.G1
	db = 0
	if base.B2i32(hk == db)|base.B2i32(aQ == db) != 0 {
		goto bI
	}
	ae = ab
bJ:
	hn = m.G1
	if hn == 0 {
		goto bK
	}
	I = aS
	dd = ae
bL:
	ho = m.G1
	if ho == 0 {
		goto bM
	}
	aT = dd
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
	bH = ac
bR:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aQ == 2) != 0 {
		goto bS
	}
	bI = I
bT:
	hw = m.G1
	if hw == 0 {
		goto bU
	}
bV:
	dg = J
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
		f = z
		g = aO
		h = r
		i = q
		j = t
		k = Z
		l = 4
		goto a
	}
	bN = dh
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
	c3 = g7
	c4 = g4
	c5 = g5
	c6 = g6
	goto bB
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bM
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aR
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 20
	dh = 0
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
	c7 = hg - 16
	m.G0 = c7
	c8 = aP + 17
	c9 = 24
	if uint32(c9) < uint32(c8) {
		goto bY
	}
	bG = c9
bZ:
	m.StepsLeft = b - 1
	hh = Fn5695(m, bG)
	a = m.M
	b = m.StepsLeft
	hi = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = base.B2i32(hh == 0)
	ac = bG
	ad = c7
	aR = hi
	goto bF
bY:
	bG = c8
	goto bZ
bG:
	if ab != 0 {
		I = aP
		dd = ab
		goto bL
	}
	m.StepsLeft = b - 1
	da = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = da
	aS = da
	goto bH
bI:
	m.StepsLeft = b - 1
	hl = Fn5541(m, aS, aR, 5, ac)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bJ = aS
		bK = ab
		bL = ac
		bM = 0
		goto e
	}
	ae = hl
	goto bJ
bK:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+16))) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = dc
	dg = ae
	goto bW
bM:
	m.StepsLeft = b - 1
	de = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = de
	aT = de
	goto bN
bO:
	m.StepsLeft = b - 1
	hq = Fn5541(m, aT, aR, 8197, 24)
	a = m.M
	b = m.StepsLeft
	df = 1
	hr = m.G1
	if hr == df {
		bJ = I
		bK = aT
		bL = ac
		bM = df
		goto e
	}
	J = hq
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	bH = J + 16
	goto bR
bS:
	aU = 1
	m.StepsLeft = b - 1
	hu = Fn5743(m, aU, I, aU, aU)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == aU {
		bJ = I
		bK = J
		bL = bH
		bM = 2
		goto e
	}
	bI = hu
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(hx)
	goto bV
bX:
	m.G0 = ad + 16
	dh = dg
	goto l
Y:
	di = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	ag = di
	K = base.B2i32(di == 0)
	goto Z
aa:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 5) != 0 {
		goto b0
	}
	bQ = ag
b1:
	ii = m.G1
	if ii == 0 {
		aZ = z
		A = bQ
		ai = K
		goto g
	}
	bR = bQ
	goto ab
b0:
	dk = 0
	hN = m.G1
	if hN == 2 {
		goto b2
	}
	ah = ag
	dm = dk
b3:
	hU = m.G1
	if hU == 2 {
		goto b4
	}
	dn = dk
b5:
	h1 = m.G1
	if h1 == 0 {
		goto b6
	}
	bP = dm
b7:
	h3 = m.G1
	do = 0
	if base.B2i32(h3 == do)|base.B2i32(dn == do) != 0 {
		goto b8
	}
	dp = ah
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
		f = z
		g = ag
		h = r
		i = q
		j = t
		k = K
		l = 5
		goto a
	}
	bQ = dr
	goto b1
b2:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(dl)))
	hT = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ah = hS
	dm = hT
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
	dq = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ah
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = bP
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 8
	dr = 0
	goto m
b4:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dn = h0
	goto b5
b6:
	m.StepsLeft = b - 1
	h2 = Fn7518(m, ah)
	a = m.M
	b = m.StepsLeft
	bP = h2
	goto b7
b8:
	m.StepsLeft = b - 1
	h4 = Fn9449(m, bP, ah)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cb
	}
	dp = h4
	goto b9
ca:
	dr = dp
	goto m
ac:
	aV = z
	goto ad
ae:
	bS = 0
	il = m.G1
	if il == 2 {
		goto cc
	}
	aX = r
	bT = aV
	ds = bS
	dt = bS
cd:
	iu = m.G1
	if iu == 2 {
		goto ce
	}
	du = bS
cf:
	iB = m.G1
	if iB == 0 {
		goto cg
	}
	bU = ds
	bV = dt
ch:
	iE = m.G1
	dv = 0
	if base.B2i32(iE == dv)|base.B2i32(du == dv) != 0 {
		goto ci
	}
	dw = aX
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
		f = aV
		g = bR
		h = r
		i = q
		j = t
		k = K
		l = 6
		goto a
	}
	dy = dx
	goto af
cc:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(aW)))
	ir = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	is = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	it = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = iq
	bT = ir
	ds = it
	dt = is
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
	aY = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bU
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	dx = 0
	goto n
ce:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	du = iA
	goto cf
cg:
	iC = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	iD = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	bU = iC
	bV = iD
	goto ch
ci:
	m.StepsLeft = b - 1
	iF = Fn9412(m, bU, aX, bT, bV)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto cl
	}
	dw = iF
	goto cj
ck:
	dx = dw
	goto n
ag:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto ah
ai:
	dz = 1
	m.StepsLeft = b - 1
	iU = Fn10772(m, R, S, dz, p)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == dz {
		e = c
		f = aZ
		g = A
		h = r
		i = q
		j = t
		k = ai
		l = 7
		goto a
	}
	dA = iU
	goto aj
ak:
	dB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cJ = dB
	cK = A
	cL = r
	q = q + dB
	bA = ai
	goto P
am:
	bX = c + 8
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iY = base.B2i32(bX == bY)
	if bX == bY {
		bg = bW
		goto c
	}
	dH = iY
	B = bX
	dI = bY
	goto an
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(b0)))
	a1 = dN
	s = b0
	D = dM
	aj = base.B2i32(dM != dN)
	goto aq
ar:
	dO = i0
	goto as
at:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 8) != 0 {
		goto cm
	}
	b8 = a1
cn:
	jN = m.G1
	if jN == 0 {
		as = b8
		cf = D
		bd = aj
		be = a0
		goto h
	}
	a8 = b8
	goto au
cm:
	L = 0
	i2 = m.G1
	if i2 == 2 {
		goto co
	}
	a2 = L
	dP = L
	dQ = L
	dR = L
	dS = L
cp:
	jc = m.G1
	if jc == 2 {
		goto cq
	}
	a3 = L
cr:
	jj = m.G1
	if jj == 0 {
		goto cs
	}
	al = dP
	am = dQ
	an = dR
	a4 = dS
ct:
	jn = m.G1
	if jn == 0 {
		goto cu
	}
	a5 = a2
cv:
	jo = m.G1
	dX = 0
	if base.B2i32(jo == dX)|base.B2i32(a3 == dX) != 0 {
		goto cw
	}
	ao = al
cx:
	jr = m.G1
	if jr == 0 {
		goto cy
	}
	N = a5
	dZ = ao
cz:
	js = m.G1
	if js == 0 {
		goto cA
	}
	a6 = dZ
cB:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(a3 == 1) != 0 {
		goto cC
	}
	O = a6
cD:
	jw = m.G1
	if jw == 0 {
		goto cE
	}
	b2 = am
cF:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(a3 == 2) != 0 {
		goto cG
	}
	b3 = N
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
		e = a1
		f = B
		g = s
		h = D
		i = C
		j = aj
		k = a0
		l = 8
		goto a
	}
	b8 = d3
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
	a2 = i7
	dP = jb
	dQ = i8
	dR = i9
	dS = ja
	goto cp
f:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = b7
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b4
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a4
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
	a3 = ji
	goto cr
cs:
	jk = m.G0
	dT = jk - 16
	m.G0 = dT
	dU = a2 + 17
	dV = 24
	if uint32(dV) < uint32(dU) {
		goto cM
	}
	b1 = dV
cN:
	m.StepsLeft = b - 1
	jl = Fn5695(m, b1)
	a = m.M
	b = m.StepsLeft
	jm = *(*int32)(unsafe.Add(a, _consts[11]))
	al = base.B2i32(jl == 0)
	am = b1
	an = dT
	a4 = jm
	goto ct
cM:
	b1 = dU
	goto cN
cu:
	if al != 0 {
		N = a2
		dZ = al
		goto cz
	}
	m.StepsLeft = b - 1
	dW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = dW
	a5 = dW
	goto cv
cw:
	m.StepsLeft = b - 1
	jp = Fn5541(m, a5, a4, 5, am)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		b4 = a5
		b5 = al
		b6 = am
		b7 = 0
		goto f
	}
	ao = jp
	goto cx
cy:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+16))) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = dY
	d2 = ao
	goto cK
cA:
	m.StepsLeft = b - 1
	d0 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = d0
	a6 = d0
	goto cB
cC:
	m.StepsLeft = b - 1
	ju = Fn5541(m, a6, a4, 8197, 24)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	jv = m.G1
	if jv == d1 {
		b4 = N
		b5 = a6
		b6 = am
		b7 = d1
		goto f
	}
	O = ju
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(O+20))) = N
	*(*int64)(unsafe.Add(a, uint32(O+12))) = 0
	b2 = O + 16
	goto cF
cG:
	a7 = 1
	m.StepsLeft = b - 1
	jy = Fn5743(m, a7, N, a7, a7)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == a7 {
		b4 = N
		b5 = O
		b6 = b2
		b7 = 2
		goto f
	}
	b3 = jy
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(jB)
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
	ca = a8
cP:
	kl = m.G1
	if kl == 0 {
		as = ca
		cf = D
		bd = P
		be = Q
		goto h
	}
	ar = ca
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
	b9 = d8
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
		e = a8
		f = B
		g = s
		h = D
		i = C
		j = P
		k = Q
		l = 9
		goto a
	}
	ca = ed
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
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = b9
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
	j6 = Fn7518(m, aq)
	a = m.M
	b = m.StepsLeft
	b9 = j6
	goto cV
cW:
	m.StepsLeft = b - 1
	j8 = Fn9449(m, b9, aq)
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
	a9 = D
	goto aA
aB:
	cb = 0
	ko = m.G1
	if ko == 2 {
		goto c0
	}
	bb = ar
	cc = a9
	ee = cb
	ef = cb
c1:
	kx = m.G1
	if kx == 2 {
		goto c2
	}
	eg = cb
c3:
	kE = m.G1
	if kE == 0 {
		goto c4
	}
	cd = ee
	ce = ef
c5:
	kH = m.G1
	eh = 0
	if base.B2i32(kH == eh)|base.B2i32(eg == eh) != 0 {
		goto c6
	}
	ei = bb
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
		f = B
		g = s
		h = a9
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
	ba = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ba)))
	ku = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = kt
	cc = ku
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
	bc = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cd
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
	kF = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	kG = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	cd = kF
	ce = kG
	goto c5
c6:
	m.StepsLeft = b - 1
	kI = Fn9412(m, cd, bb, cc, ce)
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
	bf = p + 16
	goto aE
aF:
	el = 1
	m.StepsLeft = b - 1
	kX = Fn10772(m, R, S, el, bf)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == el {
		e = as
		f = B
		g = s
		h = bf
		i = C
		j = bd
		k = be
		l = 11
		goto a
	}
	em = kX
	goto aG
aH:
	k0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	en = C + k0
	k1 = base.B2i32(B != s)
	if B != s {
		dJ = k1
		bZ = s
		dK = em
		C = en
		dL = bd
		a0 = be
		goto ao
	}
	eo = en
	goto aI
aJ:
	m.G0 = p + 48
	m.StepsLeft = b
	return bg
}
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, b8, b9, ca, cb, cc, y, cd, ce, cf, cg, ch, ci, cj, z, A int32
	var c, a5, f, a6, g, ck, cl, cm, cn, co, cp, cq, e, cr, cs, a7 int32
	var X, d, ct, v, ap, cu, aq, cv, a8, a9, ba, cw, x, q, cx, bb int32
	var bc, cy, cz, bd, be, cA, bf, bg, ar, B, s, Y, w, cB, Z, as int32
	var at, cC, bh, cD, cE, bi, cF, bj, aa, cG, au, bk, t, av, cH, bl int32
	var cI, cJ, cK, cL, cM, aw, cN, cO, cP, ab, ax, bm, cQ, cR, cS, cT int32
	var cU, cV, cW, ay, cX, cY, ac, cZ, bn, c0, c1, ad, c2, c3, az, c4 int32
	var c5, bo, c6, c7, bp, bq, br, c8, c9, da, db, dc, dd, aA, de, df int32
	var dg, bs, bt, dh, F, di, dj, dk, dl, dm, ae, dn, do, dp, af, dq int32
	var aB, aC, aD, aE, aF, dr, ds, ag, dt, du, dv, K, L, G, N, O int32
	var dw, bu, dx, dy, dz, dA, dB, aG, dC, dD, dE, P, aH, bv, dF, dG int32
	var dH, dI, dJ, dK, dL, aI, dM, dN, ah, bw, dO, bx, by, dP, dQ, dR int32
	var dS, aJ, dT, bz, dU, dV, bA, bB, dW, dX, dY, dZ, d0, d1, aK, d2 int32
	var d3, d4, d5, d6, Q, R, S, T, U, d7, d8, d9, bC, aL, aM, aN int32
	var aO, ea, eb, ai, ec, ed, ee, V, H, r, I, u, ef, aj, eg, bD int32
	var bE, bF, aP, aQ, eh, ei, ej, bG, ek, bH, bI, aR, W, C, el, ak int32
	var aS, aT, em, en, eo, bJ, ep, bK, aU, aV, bL, D, aW, eq, bM, er int32
	var es, et, eu, ev, aX, ew, ex, ey, al, aY, bN, ez, eA, eB, eC, eD int32
	var eE, eF, aZ, eG, eH, am, eI, bO, eJ, eK, an, eL, eM, a0, eN, eO int32
	var bP, eP, eQ, bQ, bR, bS, eR, eS, eT, eU, eV, eW, a1, eX, eY, eZ int32
	var bT, e0, ao, e1, e2, e3, bU, bV, a2, bW, bX, bY, a3, bZ, e4, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, e5, e6, a4, e7, e8, e9, h, i, j int32
	var k, l, n, o, p, fa, fb, fc, fd, fe, ff, E, fg, fh, fi int32
	_, _ = c5, eO
	J = 0
	b8 = m.G1
	if b8 == 2 {
		goto l
	}
	z = l0
	A = l1
	c = l2
	a5 = J
	f = J
	a6 = J
	g = J
m:
	ck = m.G1
	if ck == 2 {
		goto n
	}
	e = J
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	X = a5
	d = a6
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	ar = z
	B = A
	s = X
	Y = f
	w = g
s:
	cB = m.G1
	if cB == 0 {
		goto t
	}
	at = ar
u:
	cC = m.G1
	bh = 0
	if base.B2i32(cC == bh)|base.B2i32(e == bh) != 0 {
		goto v
	}
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	bi = at
y:
	cF = m.G1
	if cF == 0 {
		goto z
	}
	t = bi
	av = Y
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	F = av
C:
	di = m.G1
	if di == 0 {
		goto D
	}
E:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	ae = B
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	af = ae
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	aB = t
	aC = af
	aD = s
	aE = F
	aF = w
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	ag = aB
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	K = ag
	L = aC
	G = aD
	N = aE
	O = aF
c:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	d6 = m.G1
	if d6 == 0 {
		goto U
	}
	Q = K
	R = L
	S = G
	T = N
	U = O
d:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	d9 = m.G1
	if d9 == 0 {
		goto X
	}
	bC = Q
	aL = R
	aM = S
	aN = T
	aO = U
Y:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
	ai = bC
aa:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	ee = m.G1
	if ee == 0 {
		goto ad
	}
	V = ai
	H = aL
	r = aM
	I = aN
	u = aO
b:
	ef = m.G1
	if ef != 0 {
		goto ae
	}
	aj = base.B2i32(c == 0)
af:
	eg = m.G1
	if eg == 0 {
		goto ag
	}
	aQ = aj
ah:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	ej = m.G1
	if ej == 0 {
		goto ak
	}
	bG = aQ
al:
	ek = m.G1
	if ek == 0 {
		goto am
	}
	aR = bG
	W = H
	C = I
an:
	el = m.G1
	if el == 0 {
		goto ao
	}
	aT = aR
ap:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
	bJ = aT
at:
	ep = m.G1
	if ep == 0 {
		goto au
	}
	D = bJ
	aW = W
av:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 10) != 0 {
		goto aw
	}
	ao = aW
ax:
	e1 = m.G1
	if e1 == 0 {
		goto ay
	}
az:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	bU = D
	bV = ao
	a2 = c
	bW = r
	bX = e
	bY = C
	a3 = d
	bZ = u
aC:
	e4 = m.G1
	if e4 == 0 {
		goto aD
	}
	b0 = bU
	b1 = bV
	b2 = a2
	b3 = bW
	b4 = bX
	b5 = bY
	b6 = a3
	b7 = bZ
aE:
	e5 = m.G1
	if e5 == 0 {
		goto aF
	}
	a4 = b0
aG:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(b4 == 12) != 0 {
		goto aH
	}
aI:
	e9 = m.G1
	if e9 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 28
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = cd
	A = cj
	c = ce
	a5 = cf
	f = cg
	a6 = ch
	g = ci
	goto m
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = p
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 28
	m.StepsLeft = b
	return 0
n:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	e = cq
	goto o
p:
	cs = m.G0
	a7 = cs - 16
	m.G0 = a7
	X = base.B2i32(3 <= z)
	d = a7
	goto q
r:
	if X != 0 {
		aB = z
		aC = A
		aD = X
		aE = f
		aF = g
		goto M
	}
	if z <= 0 {
		goto aK
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	if z != 2 {
		aq = A
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cu = base.B2i32(ap == 2)
	if ap == 2 {
		aq = cu
		goto e
	}
	x = v
	q = ap
aL:
	cx = base.B2i32(q == 0)
	if q == 0 {
		K = cx
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	bb = q & 3
	if bb != 0 {
		K = bb
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	cy = base.B2i32(bc&31 != 8)
	if bc&31 != 8 {
		K = cy
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	cz = base.B2i32(c == 0)
	if c == 0 {
		Q = cz
		R = x
		S = q
		T = f
		U = g
		goto d
	}
	bd = c & 3
	if bd != 0 {
		Q = bd
		R = x
		S = q
		T = f
		U = g
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = base.B2i32(be&31 != 12)
	if be&31 != 12 {
		Q = cA
		R = x
		S = q
		T = f
		U = g
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = bf & -2
	ar = bg
	B = x
	s = q
	Y = bf
	w = bg
	goto s
aK:
	V = z
	H = A
	r = 2
	I = f
	u = g
	goto b
e:
	cv = base.B2i32(v == 0)
	if v == 0 {
		V = cv
		H = aq
		r = v
		I = f
		u = g
		goto b
	}
	a8 = v & 3
	if a8 != 0 {
		V = a8
		H = aq
		r = v
		I = f
		u = g
		goto b
	}
	a9 = 2
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = base.B2i32(ba&31 != 8)
	if ba&31 != 8 {
		V = cw
		H = a9
		r = v
		I = f
		u = g
		goto b
	}
	x = a9
	q = v
	goto aL
t:
	Z = ar
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27705172 {
		bi = Z
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if as != 0 {
		Z = as
		goto aM
	}
	at = as
	goto u
v:
	m.StepsLeft = b - 1
	Fn5019(m, w, 27705172)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = at
		i = B
		j = c
		k = s
		l = Y
		n = d
		o = w
		p = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bj = c + 20
	if Y&1 == 0 {
		goto aN
	}
	au = bj
aO:
	bk = au + 96
	*(*int64)(unsafe.Add(a, uint32(bk))) = 8589934594
	t = au
	av = bk
	goto A
aN:
	aa = *(*int32)(unsafe.Add(a, uint32(bj)))
	cG = base.B2i32(aa == 0)
	if aa == 0 {
		bC = aa
		aL = B
		aM = s
		aN = cG
		aO = w
		goto Y
	}
	au = aa
	goto aO
B:
	bl = 0
	cI = m.G1
	if cI == 2 {
		goto aP
	}
	ab = t
	ax = c
	bm = bl
aQ:
	cQ = m.G1
	if cQ == 2 {
		goto aR
	}
	ay = bl
aS:
	cX = m.G1
	if cX == 0 {
		goto aT
	}
	ac = bm
aU:
	cZ = m.G1
	bn = 0
	if base.B2i32(cZ == bn)|base.B2i32(ay == bn) != 0 {
		goto aV
	}
	ad = ab
aW:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
	az = ac
aY:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ay == 1) != 0 {
		goto aZ
	}
a0:
	c7 = m.G1
	if c7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = 1
	dh = m.G1
	if dh == bt {
		h = t
		i = B
		j = c
		k = s
		l = av
		n = d
		o = w
		p = bt
		goto a
	}
	F = bs
	goto C
aP:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cO = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = cN
	ax = cP
	bm = cO
	goto aQ
g:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = br
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	bs = 0
	goto f
aR:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ay = cW
	goto aS
aT:
	cY = *(*int32)(unsafe.Add(a, _consts[16]))
	ac = cY
	goto aU
aV:
	m.StepsLeft = b - 1
	c0 = Fn5549(m, ac, ab, 27705044)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bp = ab
		bq = ac
		br = 0
		goto g
	}
	ad = c0
	goto aW
aX:
	c3 = *(*int32)(unsafe.Add(a, _consts[17]))
	az = c3
	goto aY
aZ:
	m.StepsLeft = b - 1
	c5 = Fn10599(m, ad, az, ax)
	a = m.M
	b = m.StepsLeft
	bo = 1
	c6 = m.G1
	if c6 == bo {
		bp = ad
		bq = az
		br = bo
		goto g
	}
	goto a0
a1:
	bs = ad
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	goto E
F:
	m.StepsLeft = b - 1
	Fn1911(m, t, B, s)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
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
	goto G
H:
	dm = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = dm
	goto I
J:
	m.StepsLeft = b - 1
	do = Fn5914(m, s, ae)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = t
		i = ae
		j = c
		k = s
		l = F
		n = d
		o = w
		p = 3
		goto a
	}
	af = do
	goto K
L:
	*(*uint8)(unsafe.Add(a, uint32(t)+92)) = uint8(base.B2i32(af&-3 != 0))
	bU = t
	bV = af
	a2 = c
	bW = s
	bX = e
	bY = F
	a3 = d
	bZ = w
	goto aC
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	ds = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = ds
	goto O
P:
	m.StepsLeft = b - 1
	Fn4979(m, ag, 25361594, d)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = ag
		i = aC
		j = c
		k = aD
		l = aE
		n = d
		o = aF
		p = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bu = 0
	dx = m.G1
	if dx == 2 {
		goto a2
	}
	P = G
	aH = 8
	bv = bu
a3:
	dF = m.G1
	if dF == 2 {
		goto a4
	}
	aI = bu
a5:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto a6
	}
	ah = base.B2i32(P != 10)
a7:
	if ah != 0 {
		goto a8
	}
	bw = 1
a9:
	if bw != 0 {
		goto ba
	}
bb:
	dR = m.G1
	if dR == 0 {
		goto bc
	}
	aJ = ah
bd:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aI == 1) != 0 {
		goto be
	}
bf:
	dV = m.G1
	if dV == 0 {
		goto bg
	}
bh:
	d5 = m.G1
	if d5 == 1 {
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
	goto T
a2:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	P = dC
	aH = dD
	bv = dE
	goto a3
h:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bB
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bA
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto bh
a4:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aI = dL
	goto a5
a6:
	ah = bv
	goto a7
a8:
	bw = dM
	goto a9
ba:
	dO = m.G1
	bx = 0
	if base.B2i32(dO == bx)|base.B2i32(aI == bx) != 0 {
		goto bi
	}
bj:
	dQ = m.G1
	if dQ == 0 {
		goto bk
	}
	goto bb
bi:
	by = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, by)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bA = ah
		bB = by
		goto h
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	dS = Fn5023(m, P)
	a = m.M
	b = m.StepsLeft
	aJ = dS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5022(m, P, aJ, aH)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dU = m.G1
	if dU == bz {
		bA = aJ
		bB = bz
		goto h
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25217642)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = Q
		i = R
		j = c
		k = S
		l = T
		n = d
		o = U
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eb = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = eb
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4979(m, ai, 25186616, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = ai
		i = aL
		j = c
		k = aM
		l = aN
		n = d
		o = aO
		p = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aj = V
	goto af
ag:
	if aj != 0 {
		aP = aj
		goto i
	}
	bD = c & 3
	if bD != 0 {
		aP = bD
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = base.B2i32(bE&31 == 12)
	if bE&31 == 12 {
		bG = bF
		goto al
	}
	aP = bF
i:
	aQ = aP
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25217642)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		h = aQ
		i = H
		j = c
		k = r
		l = I
		n = d
		o = u
		p = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = bH & -2
	aR = bI
	W = bH
	C = bI
	goto an
ao:
	ak = aR
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 27705172 {
		bJ = ak
		goto at
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if aS != 0 {
		ak = aS
		goto bl
	}
	aT = aS
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5019(m, C, 27705172)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = aT
		i = W
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bK = c + 20
	if W&1 == 0 {
		goto bm
	}
	aV = bK
bn:
	bL = aV + 96
	*(*int64)(unsafe.Add(a, uint32(bL))) = 8589934594
	D = aV
	aW = bL
	goto av
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aU == 0 {
		b0 = aU
		b1 = W
		b2 = c
		b3 = r
		b4 = e
		b5 = C
		b6 = d
		b7 = u
		goto aE
	}
	aV = aU
	goto bn
aw:
	bM = 0
	er = m.G1
	if er == 2 {
		goto bo
	}
	al = D
	aY = c
	bN = bM
bp:
	ez = m.G1
	if ez == 2 {
		goto bq
	}
	aZ = bM
br:
	eG = m.G1
	if eG == 0 {
		goto bs
	}
	am = bN
bt:
	eI = m.G1
	bO = 0
	if base.B2i32(eI == bO)|base.B2i32(aZ == bO) != 0 {
		goto bu
	}
	an = al
bv:
	eL = m.G1
	if eL == 0 {
		goto bw
	}
	a0 = am
bx:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aZ == 1) != 0 {
		goto by
	}
bz:
	eQ = m.G1
	if eQ == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e0 = m.G1
	if e0 == 1 {
		h = D
		i = aW
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 10
		goto a
	}
	ao = bT
	goto ax
bo:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	al = ew
	aY = ey
	bN = ex
	goto bp
k:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = bS
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bQ
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bR
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	bT = 0
	goto j
bq:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	aZ = eF
	goto br
bs:
	eH = *(*int32)(unsafe.Add(a, _consts[16]))
	am = eH
	goto bt
bu:
	m.StepsLeft = b - 1
	eJ = Fn5549(m, am, al, 27705044)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bQ = al
		bR = am
		bS = 0
		goto k
	}
	an = eJ
	goto bv
bw:
	eM = *(*int32)(unsafe.Add(a, _consts[17]))
	a0 = eM
	goto bx
by:
	m.StepsLeft = b - 1
	eO = Fn10599(m, an, a0, aY)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eP = m.G1
	if eP == bP {
		bQ = an
		bR = a0
		bS = bP
		goto k
	}
	goto bz
bA:
	bT = an
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ao
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1911(m, D, r, 2)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		h = D
		i = ao
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 11
		goto a
	}
	goto aB
aD:
	m.G0 = a3 + 16
	m.StepsLeft = b
	return a2
aF:
	e6 = *(*int32)(unsafe.Add(a, _consts[19]))
	a4 = e6
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4979(m, a4, 25186616, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		h = a4
		i = b1
		j = b2
		k = b3
		l = b5
		n = b6
		o = b7
		p = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2697(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = Fn2417(m, c, 25339234, X)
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
	aa = 25339206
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
	b1 = Fn2272(m, Z, aa, A)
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
	cg = Fn2245(m, c, d, 1402, K, 0)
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
	Fn2185(m, c, d)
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
	cs = *(*int32)(unsafe.Add(a, _consts[20]))
	L = base.B2i32(cs == 0)
	goto A
B:
	if L != 0 {
		aQ = L
		ae = e
		goto H
	}
	cu = *(*int32)(unsafe.Add(a, _consts[21]))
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
	cz = 28479688
	cA = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = cA - ad
	cB = 28479724
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	aO = cC - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aO
	aP = aO
	goto G
I:
	cE = *(*int32)(unsafe.Add(a, _consts[24]))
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
	base.MemoryCopy(m, P+2, int32(27710448), Q)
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
	Fn2254(m, an, 25167726, 0)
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
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var i, y, e, c, ae, J, az, aA, w, bc, bd, be, bf, bg, bh, bi int32
	var j, bj, aB, G, d, bk, aC, bl, aD, bm, bn, af, bo, K, bp, bq int32
	var L, br, bs, N, bt, bu, aE, bv, z, bw, bx, by, O, P, bz, bA int32
	var bB, k, bC, aF, bD, Q, ag, bE, bF, bG, R, bH, bI, bJ, ah, bK int32
	var bL, bM, ai, bN, aj, aG, ak, bO, bP, S, bQ, bR, bS, aH, T, U int32
	var V, bT, A, al, am, bU, f, W, B, bV, bW, H, bX, X, bY, aI int32
	var bZ, b0, b1, b2, an, b3, aJ, b4, b5, ao, b6, aK, ap, C, b7, aL int32
	var aM, b8, aq, ar, I, b9, ca, cb, l, cc, aN, as, cd, Y, Z, aa int32
	var aO, aP, ce, aQ, aR, aS, cf, aT, ab, cg, ch, n, o, p, q, r int32
	var s, t, u, ci, cj, ck, cl, cm, cn, h, co, cp, cq int32
	var cr, x, aU, aV, aW, aX, at, au, ac, D, av, ad, aw, ax, E, ay int64
	var v int64
	_, _ = bI, bL
	F = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	i = l0
	y = l1
	e = l2
	c = l3
	ae = l4
	J = F
	az = F
	aA = F
	x = 0
	w = F
h:
	bc = m.G1
	if bc == 2 {
		goto i
	}
	j = F
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	G = az
	d = aA
l:
	bk = m.G1
	if G != 0 {
		goto m
	}
	aC = 1
n:
	if aC != 0 {
		goto o
	}
	K = J
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	L = G
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	N = L
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	z = N
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	O = K
	D = x
	P = w
x:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	k = z
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	Q = O
	ag = P
B:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	R = ag
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	aj = Q
	aG = k
	av = D
	ak = R
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	S = aG
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	aH = aj
J:
	T = aH
	U = S
	ad = av
	V = ak
K:
	bT = m.G1
	if bT == 0 {
		goto L
	}
	A = T
	al = U
	aw = ad
	am = V
e:
	bU = m.G1
	if bU == 0 {
		goto M
	}
N:
	f = A
	W = al
	E = aw
	B = am
b:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	H = W
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
	X = i
R:
	bY = m.G1
	if X != 0 {
		goto S
	}
	aI = 1
T:
	if aI != 0 {
		goto U
	}
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	an = X
X:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	ao = an
ab:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	ap = e
	C = d
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	aq = ao
	ar = ap
	I = c
	ay = E
af:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
	l = y
ah:
	cc = m.G1
	if cc == 0 {
		goto ai
	}
	aT = C
aj:
	ab = aT
c:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
f:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 44
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cr = *(*int64)(unsafe.Add(a, uint32(g)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = a3
	y = bb
	e = a4
	c = a5
	ae = a6
	J = a7
	az = a8
	aA = a9
	x = cr
	w = ba
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = u
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = t
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 44
	m.StepsLeft = b
	return 0
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	j = bi
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	G = base.B2i32(aB == 0)
	d = aB
	goto l
m:
	aC = bk
	goto n
o:
	bl = m.G1
	aD = 0
	if base.B2i32(bl == aD)|base.B2i32(j == aD) != 0 {
		goto am
	}
	af = J
an:
	bo = m.G1
	if bo == 0 {
		T = af
		U = G
		ad = x
		V = w
		goto K
	}
	K = af
	goto p
am:
	m.StepsLeft = b - 1
	bm = Fn2210(m, d, 24)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		n = i
		o = e
		p = c
		q = J
		r = G
		s = d
		v = x
		t = w
		u = 0
		goto a
	}
	af = bm
	goto an
q:
	bq = *(*int32)(unsafe.Add(a, _consts[20]))
	L = base.B2i32(bq == 0)
	goto r
s:
	if L != 0 {
		aj = K
		aG = L
		av = x
		ak = w
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, _consts[25]))
	N = bs
	goto t
u:
	m.StepsLeft = b - 1
	bu = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bv = m.G1
	if bv == aE {
		n = i
		o = e
		p = c
		q = K
		r = N
		s = d
		v = x
		t = w
		u = aE
		goto a
	}
	z = bu
	goto v
w:
	bx = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(bx) <= 23 {
		goto ao
	}
ap:
	aU = *(*int64)(unsafe.Add(a, _consts[27]))
	if aU <= 0 {
		ac = x
		goto d
	}
	aV = base.I64_extend_i32_s(z)
	aW = aU - aV
	aX = int64(*(*uint32)(unsafe.Add(a, _consts[22])))
	if aW <= aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	ac = aW
d:
	by = *(*int32)(unsafe.Add(a, _consts[29]))
	O = 0
	D = ac
	P = by
	goto x
ao:
	*(*int32)(unsafe.Add(a, _consts[26])) = 24
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[28])) = 1
	at = *(*int64)(unsafe.Add(a, _consts[30]))
	if at == 0 {
		ac = at
		goto d
	}
	au = at - aV
	if aX < au {
		ac = au
		goto d
	}
	f = 0
	W = z
	E = au
	B = w
	goto b
y:
	m.StepsLeft = b - 1
	bA = m.T0[P].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = i
		o = e
		p = c
		q = O
		r = z
		s = d
		v = D
		t = P
		u = 2
		goto a
	}
	k = bA
	goto z
A:
	aF = base.B2i32(k == 0)
	if k == 0 {
		f = O
		W = k
		E = D
		B = aF
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = bD
	ag = aF
	goto B
C:
	m.StepsLeft = b - 1
	bF = m.T0[Q].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = i
		o = e
		p = c
		q = Q
		r = k
		s = d
		v = D
		t = ag
		u = 3
		goto a
	}
	R = bF
	goto D
E:
	bI = 28479688
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = R + bJ
	*(*int32)(unsafe.Add(a, _consts[22])) = ah
	bK = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(bK) < uint32(ah) {
		goto ar
	}
as:
	bL = 28479724
	bM = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = bM + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = ai
	bN = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bN) < uint32(ai) {
		goto at
	}
au:
	A = k
	al = k
	aw = D
	am = R
	goto e
ar:
	*(*int32)(unsafe.Add(a, _consts[31])) = ah
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[32])) = ai
	goto au
G:
	bP = *(*int32)(unsafe.Add(a, _consts[29]))
	S = bP
	goto H
I:
	m.StepsLeft = b - 1
	bR = m.T0[S].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		n = i
		o = e
		p = c
		q = aj
		r = S
		s = d
		v = av
		t = ak
		u = 4
		goto a
	}
	aH = bR
	goto J
L:
	if T != 0 {
		A = T
		al = U
		aw = ad
		am = V
		goto e
	}
	f = 0
	W = U
	E = ad
	B = V
	goto b
M:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(A))) = ax
	goto N
O:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	H = base.B2i32(bW == 0)
	goto P
Q:
	if H != 0 {
		ao = i
		goto ab
	}
	X = base.B2i32(e == 0)
	goto R
S:
	aI = bY
	goto T
U:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 5) != 0 {
		goto av
	}
aw:
	goto V
av:
	m.StepsLeft = b - 1
	Fn2431(m, d, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = X
		o = e
		p = c
		q = f
		r = H
		s = d
		v = E
		t = B
		u = 5
		goto a
	}
	goto aw
W:
	b2 = base.B2i32(c == 0)
	if c == 0 {
		goto f
	}
	an = b2
	goto X
Y:
	aJ = 1
	m.StepsLeft = b - 1
	Fn2775(m, d, c, aJ)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aJ {
		n = an
		o = e
		p = c
		q = f
		r = H
		s = d
		v = E
		t = B
		u = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return f
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	aK = 0
	ap = base.B2i32(y == aK)
	C = aK
	goto ad
ae:
	if ap != 0 {
		ab = C
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if aL == 0 {
		ab = C
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = b8
	ar = aL
	I = aM
	ay = base.I64_extend_i32_u(aM) + 1
	goto af
ag:
	m.StepsLeft = b - 1
	ca = Fn2210(m, aq, ay)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = aq
		o = ar
		p = I
		q = f
		r = H
		s = C
		v = ay
		t = B
		u = 7
		goto a
	}
	l = ca
	goto ah
ai:
	if l == 0 {
		ab = C
		goto c
	}
	if I != 0 {
		goto ax
	}
ay:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l+I))) = uint8(aN)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[33]))))
	if cd < aN {
		goto az
	}
aA:
	aT = l
	goto aj
ax:
	base.MemoryCopy(m, l, ar, I)
	goto ay
az:
	if as == 91 {
		goto aB
	}
	Y = as
aC:
	Z = l
	aa = 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l+aa))))
	if Y == aO {
		goto aE
	}
	aQ = aO
	aR = aa
aF:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aQ)
	aS = 1
	Z = Z + aS
	aa = aR + aS
	goto aD
aB:
	Y = 93
	goto aC
aG:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cf)
	goto aA
aE:
	aP = aa + 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aP+l))))
	if ce != Y {
		goto aG
	}
	aQ = Y
	aR = aP
	goto aF
ak:
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	goto f
al:
	m.StepsLeft = b
	return f
}
func Fn3054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bV, bW, bX, bY, bZ, g, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var y, c, aW, aX, aY, aZ, a0, S, ap, b9, ca, cb, cc, cd, ce, cf int32
	var p, cg, ch, ci, a1, cj, aq, q, e, l, ck, z, T, a2, U, cl int32
	var a3, ar, as, cm, a4, a5, a6, V, at, cn, a7, co, au, a8, cp, cq int32
	var W, a9, ba, cr, bb, X, Y, A, r, Z, cs, bc, ct, bd, be, s int32
	var B, av, aa, cu, cv, ab, cw, bf, bg, cx, cy, ac, cz, cA, bh, ad int32
	var aw, bi, bj, bk, bl, bm, bn, cB, cC, bo, C, ae, t, u, cD, bp int32
	var cE, bq, cF, f, cG, cH, cI, cJ, af, cK, cL, ag, cM, br, cN, cO int32
	var cP, cQ, cR, ax, cS, cT, cU, ah, D, ay, cV, cW, cX, cY, cZ, c0 int32
	var c1, az, c2, bs, c3, c4, h, c5, c6, bt, c7, c8, c9, da, bu, bv int32
	var db, dc, dd, de, df, dg, aA, dh, di, dj, aB, dk, aC, dl, o, dm int32
	var bw, dn, aD, E, do, dp, F, dq, aE, dr, ds, dt, du, dv, G, dw int32
	var dx, dy, dz, i, d, H, bx, dA, dB, dC, dD, dE, dF, dG, ai, dH int32
	var by, dI, n, bz, dJ, dK, dL, dM, dN, bA, dO, dP, v, dQ, bB, dR int32
	var bC, dS, dT, dU, aj, bD, dV, dW, dX, aF, aG, dY, bE, I, dZ, bF int32
	var aH, aI, aJ, aK, d0, d1, d2, d3, d4, d5, J, d6, d7, d8, aL, d9 int32
	var aM, ea, ak, al, eb, aN, bG, bH, bI, bJ, K, aO, am, ec, bK, bL int32
	var bM, bN, ed, ee, bO, bP, aP, aQ, aR, bQ, ef, aS, eg, bR, eh, ei int32
	var an, aT, aU, ej, ek, el, em, en, eo, bS, ep, eq, er, es, et, eu int32
	var ao, ev, bT, w, ew, L, N, O, P, Q, R, ex, ey, ez, eA, eB int32
	var eC, j, eD, eE, eF int32
	var eG, bU, aV, x int64
	k = 0
	bV = m.G1
	if bV == 2 {
		goto q
	}
	y = l0
	c = l1
	aW = k
	aX = k
	aY = k
	aZ = k
	a0 = k
	S = k
	ap = k
r:
	b9 = m.G1
	if b9 == 2 {
		goto s
	}
	p = k
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	aq = aW
	q = aY
	e = aZ
	l = a0
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	X = y
	Y = aq
	A = aX
	r = S
	Z = ap
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	bd = X
	be = Y
z:
	s = bd
	B = be
	av = A
	aa = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto B
	}
	ab = av
C:
	cw = m.G1
	bf = 0
	if base.B2i32(cw == bf)|base.B2i32(p == bf) != 0 {
		goto D
	}
	ac = ab
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	bk = s
	bl = B
	bm = ac
	bn = aa
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	bo = bk
I:
	C = bo
	ae = bl
	t = bm
	u = bn
j:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
	f = ae
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	af = C
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	ag = af
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	aC = ag
Q:
	dl = m.G1
	if dl == 0 {
		K = aC
		aO = t
		am = u
		goto k
	}
	o = aC
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	aD = t
	E = u
T:
	do = m.G1
	if do == 0 {
		goto U
	}
	F = aD
V:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(p == 3) != 0 {
		goto W
	}
	aM = o
X:
	ea = m.G1
	if ea == 0 {
		K = aM
		aO = F
		am = E
		goto k
	}
	ak = aM
	al = F
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	bI = al
	bJ = E
aa:
	K = ak
	aO = bI
	am = bJ
k:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
	bK = K
	bL = f
	bM = aO
	bN = am
ac:
	ed = m.G1
	if ed == 0 {
		goto ad
	}
	bO = bK
	bP = bM
ae:
	aP = bO
	aQ = bL
	aR = bP
	bQ = bN
af:
	ef = m.G1
	if ef != 0 {
		goto ag
	}
	aS = base.B2i32(aP == 0)
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	an = aS
	aT = bQ
	aU = r
aj:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 4) != 0 {
		goto ak
	}
al:
	el = m.G1
	if el == 0 {
		goto am
	}
c:
	es = m.G1
	if es == 0 {
		goto an
	}
ao:
	ao = Z
d:
	ev = m.G1
	if ev != 0 {
		goto ap
	}
	bT = 0
aq:
	w = bT
a:
	ew = m.G1
	if ew == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = b0
	c = b8
	aW = b1
	aX = b2
	aY = b3
	aZ = b4
	a0 = b5
	S = b6
	ap = b7
	goto r
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = R
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 36
	m.StepsLeft = b
	return 0
s:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	p = cf
	goto t
u:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aq = base.B2i32(cj == 0)
	q = ch
	e = a1
	l = ci
	goto v
w:
	if aq == 0 {
		goto as
	}
	V = S
	at = ap
at:
	switch q - 168 {
	case 0, 1, 11:
		W = V
	default:
		ao = at
		goto d
	case 4:
		goto au
	}
e:
	a9 = 2
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+83)))
	if cr != 0 {
		w = a9
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = ba
	Y = base.B2i32(bb == 0)
	A = bb
	r = W
	Z = a9
	goto x
av:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cp != cq {
		w = z
		goto a
	}
	W = S
	goto e
as:
	z = 0
	switch q - 168 {
	case 0:
	case 1:
		goto av
	default:
		w = z
		goto a
	}
	T = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	cl = base.B2i32(U <= T)
	if U <= T {
		a5 = T
		a6 = cl
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = a2 + 24
	as = T
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm == a3 {
		a5 = as
		a6 = a3
		goto l
	}
	a4 = as + 1
	if U != a4 {
		ar = ar + 48
		as = a4
		goto aw
	}
	ao = z
	goto d
l:
	if a5 == U {
		w = z
		goto a
	}
	V = a6
	at = z
	goto at
au:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if cn&1 == 0 {
		ao = at
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 == 0 {
		W = V
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	au = a7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == co {
		m.StepsLeft = b
		return 1
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if a8 != 0 {
		au = a8
		goto ax
	}
	W = V
	goto e
y:
	if Y != 0 {
		C = X
		ae = Y
		t = A
		u = q
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = base.B2i32(bc <= 0)
	if bc <= 0 {
		C = X
		ae = ct
		t = A
		u = q
		goto j
	}
	bd = 8
	be = 0
	goto z
B:
	cv = *(*int32)(unsafe.Add(a, uint32(s+av)))
	ab = cv
	goto C
D:
	bg = 0
	m.StepsLeft = b - 1
	cx = Fn3226(m, bg, ab, c, -1)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		L = s
		N = B
		O = ab
		P = aa
		Q = r
		R = bg
		goto b
	}
	ac = cx
	goto E
F:
	cA = base.B2i32(ac == 0)
	if ac == 0 {
		bK = s
		bL = B
		bM = cA
		bN = aa
		goto ac
	}
	bh = s + 16
	ad = B + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	bj = base.B2i32(ad < bi)
	if ad < bi {
		s = bh
		B = ad
		av = aw
		aa = bj
		goto A
	}
	bk = bh
	bl = ad
	bm = aw
	bn = bj
	goto G
H:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = cC
	goto I
J:
	bp = 0
	m.StepsLeft = b - 1
	cE = Fn3013(m, C, c, bp, bp)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cF = m.G1
	if cF == bq {
		L = C
		N = ae
		O = t
		P = u
		Q = r
		R = bq
		goto b
	}
	f = cE
	goto K
L:
	if f == 0 {
		goto m
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cH != 169 {
		goto m
	}
	cI = 172
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cI)
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = cJ
	goto M
N:
	if af != 0 {
		o = af
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = cL
	goto O
P:
	br = 0
	cN = m.G1
	if cN == 2 {
		goto ay
	}
	ah = ag
	D = f
	ay = br
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	az = br
aB:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(az == bs) != 0 {
		goto aC
	}
	h = ay
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(az == 1) != 0 {
		goto aG
	}
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
aJ:
	c9 = m.G1
	if c9 == 0 {
		goto aK
	}
n:
	da = m.G1
	if da == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		L = ag
		N = f
		O = t
		P = u
		Q = r
		R = 2
		goto b
	}
	aC = aB
	goto Q
ay:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ah = cS
	D = cU
	ay = cT
	goto az
o:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bv
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ah
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bu
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	aB = 0
	goto f
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	az = c1
	goto aB
aC:
	m.StepsLeft = b - 1
	c3 = Fn2210(m, ah, 72)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bu = ay
		bv = 0
		goto o
	}
	h = c3
	goto aD
aE:
	if h != 0 {
		goto aJ
	}
	if D == 0 {
		goto n
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2186(m, ah, D)
	a = m.M
	b = m.StepsLeft
	bt = 1
	c7 = m.G1
	if c7 == bt {
		bu = h
		bv = bt
		goto o
	}
	goto aH
aI:
	aB = h
	goto f
aK:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	goto n
aL:
	aB = h
	goto f
S:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = bw
	E = base.B2i32(bw < dn)
	goto T
U:
	if E != 0 {
		ak = o
		al = aD
		goto Y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	F = dp
	goto V
W:
	aE = 0
	dr = m.G1
	if dr == 2 {
		goto aM
	}
	i = F
	d = o
	H = f
	bx = aE
	bU = 0
aN:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	ai = aE
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	n = bx
	bz = aE
aR:
	dJ = m.G1
	if dJ == 0 {
		goto aS
	}
	aV = bU
aT:
	dN = m.G1
	bA = 0
	if base.B2i32(dN == bA)|base.B2i32(ai == bA) != 0 {
		goto aU
	}
	v = n
aV:
	dQ = m.G1
	if v != 0 {
		goto aW
	}
	bB = 1
aX:
	if bB == 0 {
		I = v
		goto aY
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ai == 1) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	aj = base.B2i32(H == 0)
a2:
	if aj != 0 {
		goto a3
	}
	bD = 1
a4:
	if bD != 0 {
		goto a5
	}
a6:
	dX = m.G1
	if dX == 0 {
		goto a7
	}
	aF = aj
	aG = v
p:
	dY = m.G1
	if dY != 0 {
		goto a8
	}
	bE = aF
a9:
	I = bE
aY:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		L = o
		N = f
		O = F
		P = E
		Q = r
		R = 3
		goto b
	}
	aM = aL
	goto X
aM:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eG = *(*int64)(unsafe.Add(a, uint32(G)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = dw
	d = dz
	H = dx
	bx = dy
	bU = eG
	goto aN
h:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aV
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	aL = 0
	goto g
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ai = dG
	goto aP
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by << 1
	dI = *(*int32)(unsafe.Add(a, uint32(i)+380))
	n = by<<5 | 8
	bz = base.B2i32(uint32(dI) <= uint32(d))
	goto aR
aS:
	if bz != 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+372))
	if uint32(dK) <= uint32(d) {
		goto bb
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+376))
	if uint32(d) < uint32(dL) {
		goto i
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+334)))
	if uint32(n) <= uint32(dM) {
		aF = d
		aG = n
		goto p
	}
i:
	aV = base.I64_extend_i32_u(n)
	goto aT
bb:
	if 129 <= uint32(n) {
		goto i
	}
	aF = d
	aG = n
	goto p
aU:
	m.StepsLeft = b - 1
	dO = Fn2211(m, i, d, aV)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aI = d
		aJ = n
		aK = 0
		goto h
	}
	v = dO
	goto aV
aW:
	bB = dQ
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn2431(m, i, d)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dS = m.G1
	if dS == bC {
		aI = d
		aJ = v
		aK = bC
		goto h
	}
	goto a0
a1:
	aj = d
	goto a2
a3:
	bD = dT
	goto a4
a5:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ai == 2) != 0 {
		goto bc
	}
bd:
	goto a6
bc:
	m.StepsLeft = b - 1
	Fn2186(m, i, H)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		aI = aj
		aJ = v
		aK = 2
		goto h
	}
	goto bd
a7:
	aL = 0
	goto g
a8:
	bE = aG
	goto a9
ba:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	aH = I + bF<<4
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aH+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = H
	aL = I
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	aN = al<<4 + ak
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 0
	bG = aN + 12
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	bH = aN + 8
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	bI = bH
	bJ = bG
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	aP = K
	aQ = -1
	aR = 1
	bQ = am
	goto af
ad:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = ee
	bP = 0
	goto ae
ag:
	aS = aP
	goto ah
ai:
	if aS != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 134217728
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = bR
	aT = ei
	aU = eh
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2186(m, aU, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		L = an
		N = aQ
		O = aR
		P = aT
		Q = aU
		R = 4
		goto b
	}
	goto al
am:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	em = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(em)
	if aR != 0 {
		goto be
	}
	bS = aQ
bf:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an & 515
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+48))
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	if an&3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT
	goto c
be:
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bS = eo - 1
	goto bf
an:
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+83)))
	if eu != 0 {
		w = Z
		goto a
	}
	goto ao
ap:
	bT = ao
	goto aq
ar:
	m.StepsLeft = b
	return w
}
func Fn3065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bV, bW, bX, bY, bZ, r, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var h, d, aR, aS, aT, aU, aV, aW, aX, b9, ca, cb, cc, cd, ce, cf int32
	var g, cg, aY, aZ, am, i, a0, ch, a1, ci, cj, ck, cl, a2, an, cm int32
	var ao, cn, a3, a4, a5, a6, I, a7, E, J, a8, K, a9, co, ba, bb int32
	var L, S, s, cp, cq, ap, bc, cr, e, cs, T, ct, cu, cv, cw, aq int32
	var cx, cy, z, cz, cA, cB, cC, cD, cE, bd, ar, cF, U, F, as, N int32
	var C, cG, be, cH, cI, G, cJ, cK, V, cL, bf, cM, cN, cO, W, cP int32
	var bg, cQ, cR, cS, cT, cU, bh, cV, H, cW, cX, cY, cZ, c0, c1, c2 int32
	var at, c3, c4, bi, bj, c5, bk, c6, c7, au, c8, av, c9, da, bl, db int32
	var bm, X, dc, bn, bo, bp, dd, de, df, dg, dh, di, bq, dj, dk, dl int32
	var br, dm, Y, dn, do, bs, bt, bu, t, j, aw, dp, dq, dr, ds, dt int32
	var Z, u, f, du, dv, dw, bv, dx, O, aa, dy, bw, dz, bx, dA, dB int32
	var by, ab, dC, dD, v, dE, bz, dF, dG, dH, dI, dJ, ax, dK, dL, dM int32
	var ac, P, ay, dN, dO, dP, dQ, dR, dS, dT, az, dU, bA, dV, dW, w int32
	var dX, dY, bB, dZ, d0, d1, d2, bC, bD, d3, d4, d5, d6, d7, d8, aA int32
	var d9, ea, eb, aB, ec, ad, ed, ee, bE, ef, eg, D, eh, bF, ei, ej int32
	var ek, el, em, aC, en, eo, ep, Q, A, ae, eq, er, es, et, eu, ev int32
	var ew, aD, ex, bG, ey, ez, bH, aE, eA, bI, eB, eC, af, eD, aF, eE int32
	var eF, aG, eG, aH, eH, bJ, bK, bL, bM, eI, eJ, eK, eL, eM, eN, aI int32
	var eO, eP, eQ, eR, eS, eT, ag, bN, eU, eV, eW, bO, B, eX, eY, ah int32
	var eZ, ai, bP, aJ, aK, e0, e1, aj, ak, e2, bQ, bR, bS, bT, aL, bU int32
	var e3, e4, e5, aM, al, aN, aO, aP, aQ, e6, c, e7, k, l, n, o int32
	var p, q, e8, e9, fa, fb, fc, fd, x, fe, ff, fg int32
	var fh, R int64
	y = 0
	bV = m.G1
	if bV == 2 {
		goto m
	}
	h = l0
	d = l1
	aR = y
	aS = y
	aT = y
	aU = y
	aV = y
	aW = y
	aX = y
n:
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	g = y
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	am = aR
	i = aS
	a0 = aT
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	a3 = am
	a4 = i
	a5 = aU
	a6 = aV
	I = aX
t:
	a7 = a3
	E = a4
	J = a0
	a8 = a5
	K = a6
	a9 = aW
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto v
	}
	L = a7
	S = a8
	s = a9
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	U = L
	F = E
	as = J
	N = S
	C = K
y:
	cG = m.G1
	be = 0
	if base.B2i32(cG == be)|base.B2i32(g == be) != 0 {
		goto z
	}
	G = as
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	V = U
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	W = V
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	Y = W
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	bs = N
M:
	bt = Y
	bu = F
	t = G
	j = bs
	aw = s
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp == 0 {
		goto O
	}
	Z = bt
	u = bu
	f = t
P:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bv = Z
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	O = bv
	aa = aw
T:
	dy = m.G1
	if aa != 0 {
		goto U
	}
	bw = 1
V:
	if bw != 0 {
		goto W
	}
	ab = O
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
	v = aa
Z:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	ad = ab
ab:
	ed = m.G1
	if ed == 0 {
		goto ac
	}
ad:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
	D = ad
af:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto ai
	}
	ag = base.B2i32(j == 0)
aj:
	if ag != 0 {
		goto ak
	}
	bN = 1
al:
	if bN != 0 {
		goto am
	}
	B = D
an:
	eX = m.G1
	if eX == 0 {
		goto ao
	}
	ah = ag
ap:
	eZ = m.G1
	if eZ == 0 {
		goto aq
	}
	aJ = ah
	aK = j
ar:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 9) != 0 {
		goto as
	}
at:
	aj = aJ
	ak = aK
e:
	e2 = m.G1
	if f != 0 {
		goto au
	}
	bQ = 1
av:
	if bQ == 0 {
		bt = B
		bu = aj
		t = f
		j = ak
		aw = v
		goto N
	}
	bR = B
	bS = aj
	bT = f
	aL = ak
	bU = v
aw:
	e3 = m.G1
	if e3 == 0 {
		goto ax
	}
	aM = bR
	al = bS
	aN = bT
	aO = aL
	aP = C
	aQ = bU
f:
	e6 = m.G1
	if e6 == 0 {
		goto ay
	}
	c = al
a:
	e7 = m.G1
	if e7 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = b0
	d = b8
	aR = b1
	aS = b2
	aT = b3
	aU = b4
	aV = b5
	aW = b6
	aX = b7
	goto n
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = I
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 36
	m.StepsLeft = b
	return 0
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto p
q:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = base.B2i32(aZ&8 == aY)
	i = aY
	a0 = aZ
	goto r
s:
	if am != 0 {
		c = i
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ci != 1 {
		c = i
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cj != 0 {
		c = i
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ck != 0 {
		c = i
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cl != 0 {
		c = i
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a2 != 0 {
		c = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cm != 169 {
		c = i
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cn = base.B2i32(ao == 0)
	if ao == 0 {
		c = i
		goto a
	}
	a3 = cn
	a4 = 0
	a5 = a2
	a6 = ao
	I = an
	goto t
v:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E+K))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[34]))))
	L = ba
	S = bb
	s = base.B2i32(ba != bb)
	goto w
x:
	if s == 0 {
		goto aA
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[35]))))
	cr = base.B2i32(ap == bc)
	if ap == bc {
		aM = cr
		al = E
		aN = J
		aO = ap
		aP = K
		aQ = s
		goto f
	}
	m.StepsLeft = b
	return 0
aB:
	e = 0
	cs = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if cs != 0 {
		c = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if ct != 1 {
		c = e
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	if cu&1 != 0 {
		c = e
		goto a
	}
	if J&536870912 != 0 {
		c = e
		goto a
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(T)+21)))
	if cv&4 == 0 {
		c = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	if cx == 0 {
		c = e
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+7)))
	if cy&4 != 0 {
		c = e
		goto a
	}
	z = aq
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cz != 136 {
		goto aD
	}
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if cB != 0 {
		c = e
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if cC != 0 {
		c = e
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if cD != 0 {
		c = e
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	bd = cE & 9
	if bd != 0 {
		c = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if ar != 0 {
		z = ar
		goto aC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	U = T + 8
	F = e
	as = ar
	N = bd
	C = cF
	goto y
aA:
	cq = base.B2i32(L == 0)
	if L == 0 {
		goto aB
	}
	aM = cq
	al = E
	aN = J
	aO = S
	aP = K
	aQ = s
	goto f
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if cA != 0 {
		c = e
		goto a
	}
	goto aE
z:
	m.StepsLeft = b - 1
	cH = Fn3108(m, C, U)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = U
		l = F
		n = as
		o = N
		p = s
		q = 0
		goto b
	}
	G = cH
	goto A
B:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = cK
	goto C
D:
	m.StepsLeft = b - 1
	Fn2774(m, C, V)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cM = m.G1
	if cM == bf {
		k = V
		l = F
		n = G
		o = N
		p = s
		q = bf
		goto b
	}
	goto E
F:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	W = cO
	goto G
H:
	bg = 0
	cQ = m.G1
	if cQ == 2 {
		goto aF
	}
	H = W
	R = 56
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	at = bg
aI:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto aJ
	}
	bi = base.B2i32(H == 0)
aK:
	if bi != 0 {
		goto aL
	}
	bj = 1
aM:
	if bj != 0 {
		goto aN
	}
	av = H
aO:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
	bm = av
aQ:
	X = bm
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		k = W
		l = F
		n = G
		o = N
		p = s
		q = 2
		goto b
	}
	Y = br
	goto I
aF:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	fh = *(*int64)(unsafe.Add(a, uint32(bh)+4))
	H = cV
	R = fh
	goto aG
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bp
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bo
	*(*int64)(unsafe.Add(a, uint32(bq)+4)) = R
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	br = 0
	goto g
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	at = c2
	goto aI
aJ:
	bi = bg
	goto aK
aL:
	bj = c3
	goto aM
aN:
	c5 = m.G1
	bk = 0
	if base.B2i32(c5 == bk)|base.B2i32(at == bk) != 0 {
		goto aT
	}
	au = H
aU:
	c8 = m.G1
	if c8 == 0 {
		X = au
		goto aR
	}
	av = au
	goto aO
aT:
	m.StepsLeft = b - 1
	c6 = Fn2210(m, H, R)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bo = H
		bp = 0
		goto h
	}
	au = c6
	goto aU
aP:
	m.StepsLeft = b - 1
	da = Fn2194(m, R)
	a = m.M
	b = m.StepsLeft
	bl = 1
	db = m.G1
	if db == bl {
		bo = av
		bp = bl
		goto h
	}
	bm = da
	goto aQ
aS:
	if X == 0 {
		goto i
	}
	bn = base.I32_wrap_i64(R)
	if bn == 0 {
		goto i
	}
	base.MemoryFill(m, X, int32(0), bn)
i:
	br = X
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	goto K
L:
	if G != 0 {
		bs = 0
		goto M
	}
	bR = Y
	bS = F
	bT = G
	aL = 0
	bU = s
	goto aw
O:
	dq = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(t)+44))
	*(*int64)(unsafe.Add(a, uint32(t)+44)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ds&-265 | 8
	dt = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Z = dt
	u = t
	f = dr
	goto P
Q:
	m.StepsLeft = b - 1
	dv = Fn3042(m, h, 1419, Z)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = Z
		l = u
		n = f
		o = j
		p = aw
		q = 3
		goto b
	}
	bv = dv
	goto R
S:
	O = I
	aa = base.B2i32(f == 0)
	goto T
U:
	bw = dy
	goto V
W:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 4) != 0 {
		goto aV
	}
	by = O
aW:
	ab = by
	goto X
aV:
	bx = 0
	m.StepsLeft = b - 1
	dA = Fn3013(m, C, O, bx, bx)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		k = O
		l = u
		n = f
		o = j
		p = aa
		q = 4
		goto b
	}
	by = dA
	goto aW
Y:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	v = dD
	goto Z
aa:
	bz = 0
	dF = m.G1
	if dF == 2 {
		goto aX
	}
	ac = v
	P = ab
	ay = bz
aY:
	dN = m.G1
	if dN == 2 {
		goto aZ
	}
	az = bz
a0:
	dU = m.G1
	bA = 0
	if base.B2i32(dU == bA)|base.B2i32(az == bA) != 0 {
		goto a1
	}
	w = ay
a2:
	dX = m.G1
	if dX == 0 {
		goto a3
	}
a4:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(az == 1) != 0 {
		goto a5
	}
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
a8:
	d1 = m.G1
	if d1 == 0 {
		goto a9
	}
j:
	d2 = m.G1
	if d2 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ec = m.G1
	if ec == 1 {
		k = ab
		l = u
		n = f
		o = j
		p = v
		q = 5
		goto b
	}
	ad = aB
	goto ab
aX:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ac = dK
	P = dM
	ay = dL
	goto aY
k:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bD
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ac
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bC
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	aB = 0
	goto d
aZ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	az = dT
	goto a0
a1:
	m.StepsLeft = b - 1
	dV = Fn2210(m, ac, 72)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bC = ay
		bD = 0
		goto k
	}
	w = dV
	goto a2
a3:
	if w != 0 {
		goto a8
	}
	if P == 0 {
		goto j
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2186(m, ac, P)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dZ = m.G1
	if dZ == bB {
		bC = w
		bD = bB
		goto k
	}
	goto a6
a7:
	aB = w
	goto d
a9:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	goto j
ba:
	aB = w
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ad
	goto ad
ae:
	bE = 0
	m.StepsLeft = b - 1
	ef = Fn2900(m, h, 139, bE, bE)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = ad
		l = u
		n = f
		o = j
		p = v
		q = 6
		goto b
	}
	D = ef
	goto af
ag:
	bF = 0
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	Q = h
	A = D
	ae = u
bc:
	eq = m.G1
	if eq == 2 {
		goto bd
	}
	aD = bF
be:
	ex = m.G1
	if ex != 0 {
		goto bf
	}
	bG = base.B2i32(A == 0)
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	aE = ae
bi:
	eA = m.G1
	bI = 0
	if base.B2i32(eA == bI)|base.B2i32(aD == bI) != 0 {
		goto bj
	}
bk:
	eC = m.G1
	if eC == 0 {
		goto c
	}
	af = aE
bl:
	eD = m.G1
	if eD != 0 {
		goto bm
	}
	aF = base.B2i32(af == 0)
bn:
	eE = m.G1
	if eE == 0 {
		goto bo
	}
	aG = Q
bp:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aD == 1) != 0 {
		goto bq
	}
c:
	eR = m.G1
	if eR == 1 {
		k = D
		l = u
		n = f
		o = j
		p = v
		q = 7
		goto b
	}
	goto ah
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aC)))
	eo = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = en
	A = eo
	ae = ep
	goto bc
l:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bM
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bL
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	goto c
bd:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aD = ew
	goto be
bf:
	bG = bF
	goto bg
bh:
	if bG != 0 {
		af = ae
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ae
	ez = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bH = ez | 4198400
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bH
	aE = bH
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2949(m, Q, A)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bJ = Q
		bK = A
		bL = aE
		bM = 0
		goto l
	}
	goto bk
bm:
	aF = A
	goto bn
bo:
	if aF != 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	aG = eF
	goto bp
bq:
	aH = 1
	m.StepsLeft = b - 1
	Fn2775(m, aG, af, aH)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == aH {
		bJ = aG
		bK = aF
		bL = af
		bM = aH
		goto l
	}
	goto c
ai:
	ag = u
	goto aj
ak:
	bN = eS
	goto al
am:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 8) != 0 {
		goto br
	}
	bO = D
bs:
	B = bO
	goto an
br:
	m.StepsLeft = b - 1
	eV = Fn2900(m, h, 107, D, j)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = D
		l = ag
		n = f
		o = j
		p = v
		q = 8
		goto b
	}
	bO = eV
	goto bs
ao:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+40))
	ah = eY
	goto ap
aq:
	if ah == 0 {
		goto bt
	}
	ai = 0
	bP = base.B2i32(B == ai)
	if B == ai {
		aj = bP
		ak = ai
		goto e
	}
	aJ = bP
	aK = ai
	goto ar
bt:
	aj = ah
	ak = B
	goto e
as:
	m.StepsLeft = b - 1
	Fn2186(m, C, B)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		k = B
		l = aJ
		n = f
		o = aK
		p = v
		q = 9
		goto b
	}
	goto at
au:
	bQ = e2
	goto av
ax:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = aL
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e5 & -9
	c = 1
	goto a
ay:
	a7 = aM
	E = al + 1
	J = aN
	a8 = aO
	K = aP
	a9 = aQ
	goto u
az:
	m.StepsLeft = b
	return c
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, t, R, C, ae, D, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, bv, bw, bx, by, bz, bA, bB int32
	var A, bC, bD, aC, aD, af, n, aE, bE, aF, bF, aG, bG, aH, S, aI int32
	var aJ, aK, e, aL, B, ag, ah, ai, aj, ak, g, aM, E, aN, al, F int32
	var i, bH, bI, T, U, bJ, G, aO, aP, aQ, bK, V, u, v, H, bL int32
	var aR, bM, aS, aT, bN, bO, aU, bP, W, bQ, aV, w, X, j, am, x int32
	var o, bR, Y, bS, bT, Z, bU, aa, bV, bW, aW, bX, aX, bY, aY, aZ int32
	var a0, a1, bZ, I, b0, b1, b2, a2, b3, J, an, b4, h, b5, b6, b7 int32
	var k, b8, b9, ca, cb, cc, a3, y, cd, ce, ab, cf, cg, ch, a4, ci int32
	var ac, K, cj, a5, ck, cl, cm, a6, cn, ao, co, a7, z, ad, a8, p int32
	var q, r, s, l, cp, ap, cq, cr, L, N, O, P, Q, cs, ct, cu int32
	var cv, cw, cx, d, cy, cz, cA int32
	f = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	t = l0
	R = l1
	C = l2
	ae = l3
	D = l4
	aq = f
	ar = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	A = f
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	af = ar
	n = au
	aE = aw
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	aI = R
	aJ = D
	aK = aq
	e = af
	aL = as
	B = av
	ag = ax
	ah = ay
	ai = az
	aj = aA
	ak = aB
n:
	g = aI
	aM = ae
	E = aJ
	aN = aK
	al = aL
	F = at
	i = aE
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto p
	}
	T = aM
	U = aN
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	V = T
	u = U
	v = al
	H = F
s:
	bL = m.G1
	if H != 0 {
		goto t
	}
	aR = 1
u:
	if aR != 0 {
		goto v
	}
	W = V
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	j = W
	am = u
	x = v
	o = H
d:
	bR = m.G1
	if bR != 0 {
		goto y
	}
	Y = base.B2i32(ah == 0)
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	Z = Y
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	aa = Z
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	aX = aa
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	a0 = aX
H:
	a1 = a0
I:
	bZ = m.G1
	if bZ != 0 {
		goto J
	}
	I = g + C
K:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto L
	}
	a2 = j
M:
	b3 = m.G1
	if b3 == 0 {
		p = g
		q = I
		r = x
		s = o
		l = i
		goto a
	}
	J = a2
	an = I
e:
	b4 = m.G1
	if b4 != 0 {
		goto N
	}
	h = g + C
O:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(A == 3) != 0 {
		goto P
	}
	k = x
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ac = J
	K = o
S:
	cj = m.G1
	if K != 0 {
		goto T
	}
	a5 = 1
U:
	if a5 != 0 {
		goto V
	}
	ao = ac
W:
	co = m.G1
	if co == 0 {
		goto X
	}
	a8 = K
Y:
	p = g
	q = h
	r = k
	s = a8
	l = i
a:
	cp = m.G1
	if cp == 0 {
		goto Z
	}
f:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 68
	bd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = be
	R = bu
	C = bf
	ae = bg
	D = bh
	aq = bi
	ar = bj
	as = bk
	at = bl
	au = bm
	av = bn
	aw = bo
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	goto h
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ak
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 68
	m.StepsLeft = b
	return
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	A = bB
	goto j
k:
	bD = m.G0
	aC = bD - 32
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	af = base.B2i32(aD <= 0)
	n = aC
	aE = aD
	goto l
m:
	if af != 0 {
		goto f
	}
	aF = D & 1
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = D & 253
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+27)))
	aH = bG & 128
	if aH != 0 {
		goto ac
	}
	S = aG
ad:
	aI = 0
	aJ = R + 20
	aK = aG
	e = bF
	aL = aH
	B = 82 - aF
	ag = aF
	ah = S & 2
	ai = S & 8
	aj = S & 4
	ak = ae - 1
	goto n
ac:
	S = D
	goto ad
p:
	bI = *(*int32)(unsafe.Add(a, uint32(E-12)))
	T = bI
	U = base.B2i32(aj == 0)
	goto q
r:
	if U != 0 {
		j = T
		am = U
		x = al
		o = F
		goto d
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aO = base.B2i32(G == 0)
	if G == 0 {
		j = T
		am = G
		x = aO
		o = F
		goto d
	}
	if ai == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)+108))
		bK = *(*int32)(unsafe.Add(a, uint32(e)+112))
		V = aQ
		u = G + ak
		v = g + C
		H = base.B2i32(aQ < bK)
		goto s
	}
	aP = 1
	p = g - aP
	q = G
	r = aO
	s = F
	l = i - aP
	goto a
t:
	aR = bL
	goto u
v:
	bM = m.G1
	aS = 0
	if base.B2i32(bM == aS)|base.B2i32(A == aS) != 0 {
		goto ae
	}
	aU = V
af:
	bP = m.G1
	if bP == 0 {
		p = g
		q = u
		r = v
		s = H
		l = i
		goto a
	}
	W = aU
	goto w
ae:
	aT = 0
	m.StepsLeft = b - 1
	bN = Fn2425(m, e, B, u, v, aT)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		L = V
		N = u
		O = v
		P = H
		Q = aT
		goto b
	}
	aU = bN
	goto af
x:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = W + 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+104))
	w = aV + W*20
	X = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(X)
	p = g
	q = u
	r = v
	s = aV
	l = i
	goto a
y:
	Y = am
	goto z
A:
	if Y != 0 {
		J = j
		an = Y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1387
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1388
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(bT)
	Z = base.B2i32(j == 0)
	goto B
C:
	if Z != 0 {
		a1 = Z
		goto I
	}
	aa = n + 4
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn2409(m, aa, j)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		L = j
		N = aa
		O = x
		P = o
		Q = aW
		goto b
	}
	aX = bW
	goto F
G:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(n)+24)))
	aZ = base.B2i32(aY == 0)
	if aY == 0 {
		J = j
		an = aZ
		goto e
	}
	a0 = aZ
	goto H
J:
	I = a1
	goto K
L:
	m.StepsLeft = b - 1
	b1 = Fn3217(m, t, j, I)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		L = j
		N = I
		O = x
		P = o
		Q = 2
		goto b
	}
	a2 = b1
	goto M
N:
	h = an
	goto O
P:
	m.StepsLeft = b - 1
	b6 = Fn3159(m, t, J, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		L = J
		N = h
		O = x
		P = o
		Q = 3
		goto b
	}
	k = b6
	goto Q
R:
	if h == k {
		p = g
		q = h
		r = k
		s = o
		l = i
		goto a
	}
	if ag == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+83)))
	if ca == 0 {
		goto ag
	}
	y = 28480104
ah:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cd != 81 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ab+cf != k {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cg+ab != h {
		goto c
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if ch == 0 {
		*(*int32)(unsafe.Add(a, uint32(y)+12)) = ab
		p = g
		q = h
		r = k
		s = ab
		l = i
		goto a
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+112))
	ac = a4
	K = base.B2i32(a4 < ci)
	goto S
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	a3 = 20
	y = cb + cc*a3 - a3
	goto ah
T:
	a5 = cj
	goto U
V:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(A == 4) != 0 {
		goto ai
	}
	a6 = ac
aj:
	cn = m.G1
	if cn == 0 {
		p = g
		q = h
		r = k
		s = K
		l = i
		goto a
	}
	ao = a6
	goto W
ai:
	m.StepsLeft = b - 1
	cl = Fn2425(m, e, B, k, h, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		L = ac
		N = h
		O = k
		P = K
		Q = 4
		goto b
	}
	a6 = cl
	goto aj
X:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ao + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	z = a7 + ao*20
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(ad)
	a8 = a7
	goto Y
Z:
	ap = p + 1
	cq = base.B2i32(ap < l)
	if ap < l {
		g = ap
		aM = cq
		E = E + 16
		aN = q
		al = r
		F = s
		i = l
		goto o
	}
	goto f
aa:
	m.G0 = n + 32
	goto ab
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, aP, aQ, r, e int32
	var f, g, J, K, L, aR, aS, aT, aU, aV, aW, aX, y, aY, aZ, N int32
	var O, P, a0, Q, z, n, s, a1, u, a2, a3, R, a4, a5, a6, S int32
	var a7, o, A, a8, a9, ba, bb, bc, T, bd, v, be, bf, U, w, B int32
	var bg, i, l, bh, C, V, j, W, p, X, D, Y, b, Z, c, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, bi, at, au, E, av, aw, x, bj, ax, ay, az, bk, bl, bm int32
	var bn, bo, bp, k, bq, br, bs int32
	var aA, bt, bu, F, G, aB, aC, H, t, I, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aD, aE int64
	q = 0
	aA = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	r = l0
	e = l1
	f = l2
	g = l3
	J = q
	K = q
	F = aA
	L = q
	G = aA
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	y = q
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	Q = q
	z = J
	n = K
	s = L
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	u = z
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
n:
	a3 = m.G1
	R = 0
	if base.B2i32(a3 == R)|base.B2i32(y == R) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	o = r
	A = u
	t = F
	I = G
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(y == 1) != 0 {
		goto w
	}
	v = e
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	U = n
z:
	w = v
	B = U
c:
	bg = m.G1
	if bg == 0 {
		goto A
	}
B:
	i = w
	l = B
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
E:
	x = i
a:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bu = *(*int64)(unsafe.Add(a, uint32(h)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = aK
	e = aQ
	f = aL
	g = aM
	J = aN
	K = aO
	F = bt
	L = aP
	G = bu
	goto f
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = az
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = aE
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 44
	m.StepsLeft = d
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	y = aX
	goto h
i:
	aZ = m.G0
	N = aZ - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O + f
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = P
	z = base.B2i32(uint32(P) <= uint32(a0))
	n = O
	s = N
	goto j
k:
	if z != 0 {
		i = e
		l = n
		goto C
	}
	u = base.B2i32(Q < 200)
	goto l
m:
	if u != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 200
	goto n
o:
	m.StepsLeft = d - 1
	Fn2254(m, r, 25296072, s)
	a = m.M
	d = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		ax = r
		ay = u
		aD = F
		aE = G
		az = 0
		goto d
	}
	goto p
q:
	x = 0
	goto a
s:
	aB = base.I64_extend_i32_s(f) + base.I64_extend_i32_s(n)<<1
	aC = 200
	if aB < aC {
		goto G
	}
	H = aC
H:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+380))
	o = S
	A = base.B2i32(uint32(a7) <= uint32(e))
	t = H*48 | 8
	I = H
	goto t
G:
	H = aB
	goto H
u:
	if A != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(a9) <= uint32(e) {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+376))
	if uint32(e) < uint32(ba) {
		goto b
	}
	bv = int64(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	if uint64(t) <= uint64(bv) {
		w = e
		B = n
		goto c
	}
b:
	goto v
I:
	if 129 <= uint64(t) {
		goto b
	}
	w = e
	B = n
	goto c
w:
	m.StepsLeft = d - 1
	bc = Fn2211(m, o, e, t)
	a = m.M
	d = m.StepsLeft
	T = 1
	bd = m.G1
	if bd == T {
		ax = o
		ay = A
		aD = t
		aE = I
		az = T
		goto d
	}
	v = bc
	goto x
y:
	if v != 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(v)))
		U = bf
		goto z
	}
	x = 0
	goto a
A:
	*(*uint32)(unsafe.Add(a, uint32(w)+4)) = uint32(I)
	goto B
D:
	if g < l {
		goto J
	}
	at = l
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + f
	au = f * 48
	if au != 0 {
		goto L
	}
M:
	if f <= 0 {
		x = i
		goto a
	}
	E = i + g*48 + 24
	av = g
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = -1
	aw = av + 1
	if aw < f+g {
		E = E + 48
		av = aw
		goto N
	}
	goto E
J:
	C = (l - g) & 3
	if C != 0 {
		goto O
	}
	D = l
P:
	if uint32(g-l) <= 4294967292 {
		goto Q
	}
R:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	at = bi
	goto K
O:
	V = 48
	j = i + l*V - 40
	W = C
S:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = j + f*V
	bw = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bB
	X = W - 1
	if X != 0 {
		j = j - 48
		W = X
		goto S
	}
	D = l - C
	goto P
Q:
	Y = 48
	b = i + D*Y - 184
	Z = D
T:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = b + f*Y
	aa = 184
	bC = *(*int64)(unsafe.Add(a, uint32(b+aa)))
	*(*int64)(unsafe.Add(a, uint32(c+aa))) = bC
	ab = 176
	bD = *(*int64)(unsafe.Add(a, uint32(b+ab)))
	*(*int64)(unsafe.Add(a, uint32(c+ab))) = bD
	ac = 168
	bE = *(*int64)(unsafe.Add(a, uint32(b+ac)))
	*(*int64)(unsafe.Add(a, uint32(c+ac))) = bE
	ad = 160
	bF = *(*int64)(unsafe.Add(a, uint32(b+ad)))
	*(*int64)(unsafe.Add(a, uint32(c+ad))) = bF
	ae = 152
	bG = *(*int64)(unsafe.Add(a, uint32(b+ae)))
	*(*int64)(unsafe.Add(a, uint32(c+ae))) = bG
	af = 144
	bH = *(*int64)(unsafe.Add(a, uint32(b+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = bH
	ag = 96
	bI = *(*int64)(unsafe.Add(a, uint32(b+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bI
	ah = 104
	bJ = *(*int64)(unsafe.Add(a, uint32(b+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bJ
	ai = 112
	bK = *(*int64)(unsafe.Add(a, uint32(b+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bK
	aj = 120
	bL = *(*int64)(unsafe.Add(a, uint32(b+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bL
	ak = 128
	bM = *(*int64)(unsafe.Add(a, uint32(b+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bM
	al = 136
	bN = *(*int64)(unsafe.Add(a, uint32(b+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bN
	am = 88
	bO = *(*int64)(unsafe.Add(a, uint32(b+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bO
	an = 80
	bP = *(*int64)(unsafe.Add(a, uint32(b+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bP
	ao = 72
	bQ = *(*int64)(unsafe.Add(a, uint32(b+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bQ
	ap = -64
	bR = *(*int64)(unsafe.Add(a, uint32(b-ap)))
	*(*int64)(unsafe.Add(a, uint32(c-ap))) = bR
	aq = 56
	bS = *(*int64)(unsafe.Add(a, uint32(b+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = bS
	ar = 48
	bT = *(*int64)(unsafe.Add(a, uint32(b+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	as = Z - 4
	if g < as {
		b = b - 192
		Z = as
		goto T
	}
	goto R
L:
	base.MemoryFill(m, g*48+i+8, int32(0), au)
	goto M
F:
	m.G0 = s + 16
	m.StepsLeft = d
	return x
}
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, d, e, f, n, as, ac, J, at, B, ad, bl, bm, bn, bo, bp int32
	var bq, br, j, bs, au, bt, bu, K, L, bv, av, bw, aw, ax, bx, by int32
	var bz, bA, bB, bC, ay, N, b, ae, k, bD, az, bE, G, C, O, bF int32
	var aA, bG, bH, aB, bI, af, bJ, P, bK, aC, aD, bL, D, aE, aF, aG int32
	var ag, ah, h, H, bM, aH, Q, ai, bN, bO, A, bP, R, bQ, aI, aJ int32
	var aK, S, T, aj, bR, aL, bS, bT, aM, l, ak, o, bU, bV, p, bW int32
	var aN, bX, bY, bZ, b0, aO, aP, b1, b2, b3, b4, U, b5, aQ, b6, aR int32
	var aS, V, b7, aT, aU, b8, W, al, am, an, b9, aV, ca, cb, aW, cc int32
	var ao, E, F, X, Y, cd, ce, cf, aX, cg, Z, aY, aZ, ch, a0, ci int32
	var cj, ap, ck, aa, cl, cm, I, a1, ab, a2, cn, co, cp, cq, cr, a3 int32
	var aq, ar, cs, a4, ct, cu, cv, cw, cx, cy, a5, cz, cA, cB, q, r int32
	var s, t, u, v, w, x, y, cC, cD, cE, cF, cG, cH, i, cI, cJ int32
	var cK int32
	z = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	d = l0
	e = l1
	f = l2
	n = l3
	as = z
	ac = z
	J = z
	at = z
	B = z
	ad = z
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	j = z
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	K = as
	L = at
l:
	bv = m.G1
	if K != 0 {
		goto m
	}
	av = 1
n:
	if av != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	N = K
	b = ac
	ae = L
	k = ad
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	G = N
	C = J
	O = ae
t:
	bF = m.G1
	if G != 0 {
		goto u
	}
	aA = 1
v:
	if aA != 0 {
		goto w
	}
	P = O
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	aF = G
	aG = B
z:
	ag = aF
	ah = C
	h = P
	H = aG
d:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	Q = ag
	ai = ah
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	S = Q
	T = ai
	aj = H
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aM = S
F:
	l = T
	ak = aj
	o = aM
e:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	p = ak
H:
	bW = m.G1
	if p != 0 {
		goto I
	}
	aN = 1
J:
	if aN != 0 {
		goto K
	}
L:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto M
	}
	aO = base.B2i32(o == 0)
N:
	if aO != 0 {
		goto O
	}
	aP = 1
P:
	if aP != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	U = o
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	W = f
	al = U
	am = l
	an = p
V:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	aW = e
X:
	cc = m.G1
	if cc == 0 {
		goto b
	}
	ao = aW
	E = W
	F = al
	X = am
	Y = an
f:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto Y
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(E)+5)))
	if cf < 66 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Z = aX
	aY = base.B2i32(aX < cg)
Z:
	if aY != 0 {
		goto aa
	}
	aZ = 1
ab:
	if aZ != 0 {
		goto ac
	}
	aa = Z
ad:
	cl = m.G1
	if cl == 0 {
		goto ae
	}
	a1 = F
af:
	ab = aa
	a2 = a1
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	aq = ab
	ar = E
ai:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 7) != 0 {
		goto aj
	}
b:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
al:
	m.StepsLeft = c
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 40
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bb
	e = bk
	f = bc
	n = bd
	as = be
	ac = bf
	J = bg
	at = bh
	B = bi
	ad = bj
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = c
	return
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+140))
	K = base.B2i32(au < bu)
	L = au
	goto l
m:
	av = bv
	goto n
o:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(j == aw) != 0 {
		goto am
	}
an:
	by = m.G1
	if by == 0 {
		goto ao
	}
	goto p
am:
	ax = 0
	m.StepsLeft = c - 1
	Fn2254(m, d, 25223025, ax)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = e
		r = f
		s = K
		t = ac
		u = J
		v = L
		w = B
		x = ad
		y = ax
		goto a
	}
	goto an
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bz)+68)) = -1
	m.StepsLeft = c
	return
q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+56))
	N = base.B2i32(0 < ay)
	b = bC
	ae = ay
	k = bB
	goto r
s:
	if N != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+108))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
		G = base.B2i32(az < bE)
		C = ae - 1
		O = az
		goto t
	}
	ag = N
	ah = J
	h = 0
	H = B
	goto d
u:
	aA = bF
	goto v
w:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 1) != 0 {
		goto ap
	}
	af = O
aq:
	bJ = m.G1
	if bJ == 0 {
		ag = G
		ah = C
		h = af
		H = B
		goto d
	}
	P = af
	goto x
ap:
	m.StepsLeft = c - 1
	bH = Fn2425(m, b, 20, C, 0, n)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		q = e
		r = f
		s = G
		t = b
		u = C
		v = O
		w = B
		x = k
		y = aB
		goto a
	}
	af = bH
	goto aq
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
	aC = 20
	aD = P * aC
	bL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = aD + bL
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	aF = D
	aG = aD
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	Q = aH
	ai = base.B2i32(aH == 0)
	goto B
C:
	if ai != 0 {
		R = H
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if bO != 0 {
		R = H
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if A == 0 {
		R = A
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q <= bP {
		goto ar
	}
	R = A
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = bQ
	ak = R
	o = 0
	goto e
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A+Q<<4-8)))
	if aK == aJ {
		l = aI
		ak = A
		o = aJ
		goto e
	}
	S = aK
	T = aI
	aj = A
	goto D
E:
	aL = 0
	m.StepsLeft = c - 1
	bS = Fn3013(m, T, S, aL, aL)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = e
		r = f
		s = S
		t = b
		u = T
		v = h
		w = aj
		x = k
		y = 2
		goto a
	}
	aM = bS
	goto F
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	p = bV
	goto H
I:
	aN = bW
	goto J
K:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 3) != 0 {
		goto as
	}
at:
	goto L
as:
	m.StepsLeft = c - 1
	Fn2990(m, d, o, n)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 3
		goto a
	}
	goto at
M:
	aO = p
	goto N
O:
	aP = bZ
	goto P
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 4) != 0 {
		goto au
	}
av:
	goto R
au:
	m.StepsLeft = c - 1
	Fn2186(m, l, o)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 4
		goto a
	}
	goto av
S:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	U = base.B2i32(b4&32 == 0)
	goto T
U:
	if U != 0 {
		ao = e
		E = f
		F = U
		X = l
		Y = p
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	b6 = base.B2i32(aQ&1 == 0)
	if aQ&1 == 0 {
		ao = e
		E = f
		F = b6
		X = l
		Y = p
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aS != 0 {
		goto aw
	}
	V = d
ax:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+27)))
	aT = 2
	aU = b7 | aT
	*(*uint16)(unsafe.Add(a, uint32(V)+27)) = uint16(aU)
	b8 = base.I32_div_s(f-aR, int32(12))
	W = b8 + aT
	al = aR
	am = V
	an = aU
	goto V
aw:
	V = aS
	goto ax
W:
	aV = 1
	m.StepsLeft = c - 1
	ca = Fn2988(m, b, 96, n, aV, W, e, -5)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == aV {
		q = e
		r = W
		s = al
		t = b
		u = am
		v = h
		w = an
		x = k
		y = 5
		goto a
	}
	aW = ca
	goto X
Y:
	Z = ao
	aY = F
	goto Z
aa:
	aZ = cd
	goto ab
ac:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 6) != 0 {
		goto ay
	}
	ap = Z
az:
	ck = m.G1
	if ck == 0 {
		ab = ap
		a2 = F
		goto ag
	}
	aa = ap
	goto ad
ay:
	a0 = 1
	m.StepsLeft = c - 1
	ci = Fn2425(m, b, 97, n, a0, 0)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == a0 {
		q = Z
		r = E
		s = F
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 6
		goto a
	}
	ap = ci
	goto az
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = cm + aa*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I))) = 97
	a1 = I
	goto af
ah:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab < 0 {
		goto aA
	}
	a3 = ab
aB:
	aq = cq + a3*20
	ar = E + 5
	goto ai
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = cr - 1
	goto aB
aj:
	a4 = 1
	m.StepsLeft = c - 1
	Fn2413(m, b, aq, ar, a4)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == a4 {
		q = aq
		r = ar
		s = a2
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 7
		goto a
	}
	goto b
ak:
	if h != 0 {
		goto aC
	}
aD:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if k < cz {
		goto aE
	}
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cB - 1
	goto al
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if cx != 0 {
		goto aG
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = cy + h*20
aH:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cv
	goto aD
aG:
	a5 = 28480104
	goto aH
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(cA)+68)) = -1
	goto aF
}
func Fn3474(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aX, aY, aZ, a0, a1, t, a2, a3, a4, a5, a6, a7, n, ai, aj int32
	var ak, f, o, a8, a9, ba, bb, bc, bd, be, g, bf, bg, al, C, q int32
	var c, bh, bi, D, bj, am, W, bk, an, bl, bm, X, bn, ao, bo, ap int32
	var bp, aq, E, u, bq, ar, br, F, as, Y, bs, bt, Z, at, au, bu int32
	var x, bv, av, G, y, bw, bx, by, aw, aa, bz, bA, H, bB, bC, bD int32
	var ax, I, e, bE, J, bF, bG, bH, ay, bI, az, aA, aB, K, bJ, bK int32
	var bL, ab, bM, bN, L, bO, bP, N, bQ, bR, bS, ac, bT, bU, aC, bV int32
	var bW, aD, aE, aF, aG, ad, bX, bY, O, bZ, b0, z, v, b1, aH, ae int32
	var P, b2, aI, Q, aJ, aK, p, b3, b4, r, d, R, b5, b6, b7, aL int32
	var b8, aM, aN, aO, S, b9, ca, cb, af, cc, cd, T, ce, cf, U, cg int32
	var ch, ci, ag, cj, ck, cl, cm, cn, aP, aQ, aR, ah, co, cp, V, cq int32
	var cr, A, B, cs, aS, aT, aU, aV, aW, ct, cu, h, i, j, k, l int32
	var cv, cw, cx, cy, cz, cA, w, cB, cC, cD int32
	_, _, _, _ = bU, bV, ck, cm
	s = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	n = l0
	ai = s
	aj = s
	ak = s
	f = s
	o = s
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	g = s
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	C = ai
	q = aj
	c = ak
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	D = C
o:
	bj = m.G1
	if D != 0 {
		goto p
	}
	am = 1
q:
	W = 0
	bk = m.G1
	if base.B2i32(bk == W)|base.B2i32(g == W) != 0 {
		goto r
	}
	an = W
s:
	if an != 0 {
		goto t
	}
	X = D
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	ap = X
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	E = ap
	u = q
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	Y = E
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	Z = Y
d:
	at = Z
	au = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if bu == 0 {
		goto F
	}
	G = at
	y = au
G:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	by = m.G1
	if by == 0 {
		at = G
		au = y
		goto E
	}
	aw = G
	aa = y
J:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	H = aw
L:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	I = H
	e = aa
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	J = I
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	K = J
T:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	bL = m.G1
	if bL == 0 {
		z = K
		v = f
		goto b
	}
	ab = K
e:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	L = ab
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	N = L
Z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	ac = N
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	aE = ac
	aF = f
ad:
	aG = aE
	ad = aF
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	O = aG
ag:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
ai:
	z = O
	v = ad
b:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	ae = z
	P = e
ak:
	b2 = m.G1
	if P != 0 {
		goto al
	}
	aI = 1
am:
	if aI != 0 {
		goto an
	}
	aT = ae
	aU = P
	aV = v
	aW = o
ao:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 11) != 0 {
		goto ap
	}
f:
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	n = a2
	ai = a6
	aj = a7
	ak = a3
	f = a4
	o = a5
	goto i
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = l
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	g = be
	goto k
l:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	C = base.B2i32(al == 0)
	q = al
	c = bg
	goto m
n:
	if C != 0 {
		ap = C
		goto x
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+151)))
	D = base.B2i32(bi == 0)
	goto o
p:
	am = bj
	goto q
r:
	an = am
	goto s
t:
	m.StepsLeft = b - 1
	bl = Fn2252(m, q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		h = D
		i = q
		j = f
		k = o
		l = 0
		goto a
	}
	X = bl
	goto u
v:
	m.StepsLeft = b - 1
	Fn2183(m, q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bo = m.G1
	if bo == ao {
		h = X
		i = q
		j = f
		k = o
		l = ao
		goto a
	}
	goto w
y:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+268))
	E = base.B2i32(aq == 0)
	u = aq
	goto z
A:
	if E != 0 {
		Z = E
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if ar == 0 {
		goto aq
	}
	as = ar
ar:
	Y = as
	goto B
aq:
	br = *(*int32)(unsafe.Add(a, uint32(u)+24))
	F = br - 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = F
	if F != 0 {
		Z = F
		goto d
	}
	as = F
	goto ar
C:
	m.StepsLeft = b - 1
	Fn2182(m, c, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = Y
		i = u
		j = f
		k = o
		l = 2
		goto a
	}
	goto D
F:
	x = *(*int32)(unsafe.Add(a, uint32(n)+272))
	bv = base.B2i32(x == 0)
	if x == 0 {
		aw = bv
		aa = x
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+272)) = av
	G = av
	y = x
	goto G
H:
	m.StepsLeft = b - 1
	Fn2695(m, c, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = G
		i = y
		j = f
		k = o
		l = 3
		goto a
	}
	goto I
K:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+276))
	H = bA
	goto L
M:
	m.StepsLeft = b - 1
	Fn2181(m, c, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = H
		i = aa
		j = f
		k = o
		l = 4
		goto a
	}
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = base.B2i32(ax == 0)
	e = ax
	goto P
Q:
	if I != 0 {
		z = I
		v = f
		goto b
	}
	J = base.B2i32(c == 0)
	goto R
S:
	if J != 0 {
		ab = J
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bG) <= uint32(e) {
		goto as
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bH) <= uint32(e) {
		goto at
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bI)) {
		az = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = az
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		z = az
		v = f
		goto b
	}
as:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aB = base.B2i32(aA == 0)
	if aA == 0 {
		ab = aB
		goto e
	}
	K = aB
	goto T
at:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	z = ay
	v = f
	goto b
U:
	m.StepsLeft = b - 1
	Fn2185(m, c, e)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = K
		i = e
		j = f
		k = o
		l = 5
		goto a
	}
	goto V
W:
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	L = base.B2i32(bN == 0)
	goto X
Y:
	if L != 0 {
		aG = L
		ad = f
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	N = bP
	goto Z
aa:
	m.StepsLeft = b - 1
	bR = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = N
		i = e
		j = f
		k = o
		l = 6
		goto a
	}
	ac = bR
	goto ab
ac:
	bU = 28479688
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = aC - ac
	bV = 28479724
	bW = *(*int32)(unsafe.Add(a, _consts[23]))
	aD = bW - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aD
	aE = aD
	aF = aC
	goto ad
af:
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	O = bY
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		h = O
		i = e
		j = ad
		k = o
		l = 7
		goto a
	}
	goto ai
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+300))
	ae = aH
	P = base.B2i32(aH == 0)
	goto ak
al:
	aI = b2
	goto am
an:
	Q = ae
	aJ = P
	aK = v
	p = o
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
	r = Q
	d = aJ
	R = aK
aw:
	b5 = m.G1
	if b5 == 0 {
		goto ax
	}
	S = R
ay:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 8) != 0 {
		goto az
	}
aA:
	cb = m.G1
	if cb == 0 {
		A = S
		B = p
		goto c
	}
	af = S
g:
	cc = m.G1
	if cc == 0 {
		goto aB
	}
	T = af
aC:
	ce = m.G1
	if ce == 0 {
		goto aD
	}
	U = T
aE:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 9) != 0 {
		goto aF
	}
	ag = p
aG:
	cj = m.G1
	if cj == 0 {
		goto aH
	}
	aQ = U
aI:
	aR = aQ
	ah = ag
aJ:
	co = m.G1
	if co == 0 {
		goto aK
	}
	V = aR
aL:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 10) != 0 {
		goto aM
	}
aN:
	A = V
	B = ah
c:
	cs = m.G1
	if r != 0 {
		goto aO
	}
	aS = 1
aP:
	if aS == 0 {
		Q = r
		aJ = d
		aK = A
		p = B
		goto au
	}
	aT = r
	aU = d
	aV = A
	aW = B
	goto ao
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = b4
	d = Q
	R = base.B2i32(c == 0)
	goto aw
ax:
	if R != 0 {
		af = R
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(b6) <= uint32(d) {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(b7) <= uint32(d) {
		goto aR
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(b8)) {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		A = aM
		B = p
		goto c
	}
aQ:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aO = base.B2i32(aN == 0)
	if aN == 0 {
		af = aO
		goto g
	}
	S = aO
	goto ay
aR:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	A = aL
	B = p
	goto c
az:
	m.StepsLeft = b - 1
	Fn2185(m, c, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = r
		i = d
		j = S
		k = p
		l = 8
		goto a
	}
	goto aA
aB:
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	T = base.B2i32(cd == 0)
	goto aC
aD:
	if T != 0 {
		aR = T
		ah = p
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
	U = cf
	goto aE
aF:
	m.StepsLeft = b - 1
	ch = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = r
		i = d
		j = U
		k = p
		l = 9
		goto a
	}
	ag = ch
	goto aG
aH:
	ck = 28479688
	cl = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = cl - ag
	cm = 28479724
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = cn - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aP
	aQ = aP
	goto aI
aK:
	cp = *(*int32)(unsafe.Add(a, _consts[24]))
	V = cp
	goto aL
aM:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = r
		i = d
		j = V
		k = ah
		l = 10
		goto a
	}
	goto aN
aO:
	aS = cs
	goto aP
ap:
	m.StepsLeft = b - 1
	Fn2275(m, n)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = aT
		i = aU
		j = aV
		k = aW
		l = 11
		goto a
	}
	goto f
	goto f
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, q, l, aj, ak, al, am, an, ao, ap, aq, ar, bU int32
	var bV, bW, bX, bY, bZ, b0, J, b1, b2, as, K, at, au, b3, av, b4 int32
	var b5, r, L, N, aw, ax, ay, s, z, az, aA, O, n, aB, b6, b7 int32
	var aC, P, b8, b9, aD, A, Q, R, aE, aF, ca, cb, aG, aH, o, cc int32
	var aI, aJ, t, S, cd, B, aK, ce, T, U, cf, aL, aM, aN, aO, h int32
	var aP, aQ, aR, V, aS, W, aT, aU, X, aV, Y, Z, C, cg, aa, ch int32
	var aW, ab, u, i, ci, aX, aY, aZ, a0, a1, ac, a2, a3, p, a4, cj int32
	var ck, a5, cl, cm, cn, co, cp, cq, v, D, w, cr, a6, cs, a7, ct int32
	var cu, E, cv, a8, F, cw, a9, ba, ad, cx, cy, bb, cz, G, cA, bc int32
	var bd, be, cB, c, bf, cC, cD, bg, bh, bi, bj, ae, cE, cF, g, cG int32
	var x, cH, bk, af, bl, bm, bn, bo, bp, cI, cJ, bq, br, bs, H, bt int32
	var cK, ag, cL, bu, bv, bw, cM, cN, cO, cP, cQ, cR, e, cS, cT, cU int32
	var cV, bx, ah, I, y, by, bz, j, cW, cX, cY, cZ, c0, c1, ai, bA int64
	var bB, bC int64
	_ = cc
	f = 0
	bD = m.G1
	if bD == 2 {
		goto d
	}
	k = l0
	q = l1
	l = l2
	aj = f
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	aq = f
	bx = 0
	ar = f
e:
	bU = m.G1
	if bU == 2 {
		goto f
	}
	J = f
g:
	b1 = m.G1
	if b1 == 0 {
		goto h
	}
	aM = q
	aN = aj
	aO = ak
	h = al
	aP = am
	aQ = an
	aR = ao
	V = ap
	aS = aq
	W = ar
i:
	aT = aM
	aU = aN
	X = aO
	aV = aP
	Y = aQ
	Z = aR
	C = aS
	ah = bx
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto k
	}
	ab = aT
	u = aU
	i = aV
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	aZ = ab
	a0 = u
	a1 = Y
n:
	ac = aZ
	a2 = a0
	a3 = X
	p = a1
	a4 = Z
	I = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto p
	}
	v = a2
	D = a3
	w = a4
q:
	cr = m.G1
	if w != 0 {
		goto r
	}
	a6 = 1
s:
	if a6 != 0 {
		goto t
	}
	F = w
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	ad = v
	y = I
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 1) != 0 {
		goto x
	}
	G = ad
y:
	cA = m.G1
	if G != 0 {
		goto z
	}
	bc = 1
A:
	if bc == 0 {
		c = G
		bf = F
		bz = y
		goto B
	}
	bd = G
	be = F
	by = y
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	c = bd
	bf = be
	bz = by
B:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	bm = c
	bn = D
	bo = p
	bp = bf
	bA = bz
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	bq = bo
H:
	br = bm
	bs = bn
	H = bq
	bt = bp
	bB = bA
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
d:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 56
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
	cV = *(*int64)(unsafe.Add(a, uint32(d)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bI
	q = bT
	l = bJ
	aj = bK
	ak = bL
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	bx = cV
	ar = bS
	goto e
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bw
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = W
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 56
	m.StepsLeft = b
	return
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	J = b0
	goto g
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if b2 != 0 {
		goto a
	}
	as = q * 12
	K = l + 32
	at = as + K
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = b3 + au*56
	b4 = *(*int32)(unsafe.Add(a, uint32(av-48)))
	b5 = *(*int32)(unsafe.Add(a, uint32(av-52)))
	r = b4 - b5 + 1
	L = q
	N = l + as + 40
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 0
	if L <= aw {
		t = -1
		S = aw
		goto L
	}
	ax = L - 1
	ay = N - 12
	s = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if s == 0 {
		L = ax
		N = ay
		goto K
	}
	z = 0
	if s <= z {
		o = z
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	if s != 1 {
		goto M
	}
	R = z
	aE = aA
N:
	aF = az + aE*56
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = ca - cb + 1
	if aG < R {
		goto O
	}
	aH = aG
P:
	o = aH
c:
	cc = base.B2i32(o < r)
	if o < r {
		goto Q
	}
	aI = ax
R:
	if o < r {
		goto S
	}
	aJ = o
T:
	t = aI
	S = aJ
L:
	cd = base.B2i32(t < 0)
	if t < 0 {
		goto U
	}
	B = t
V:
	aK = K + B*12
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+28))
	U = B + 1
	cf = base.B2i32(T <= U)
	if T <= U {
		goto a
	}
	if t < 0 {
		goto W
	}
	aL = S
X:
	aM = cf
	aN = B
	aO = S
	h = aK
	aP = cd
	aQ = T
	aR = r
	V = aL
	aS = U
	W = K
	goto i
M:
	O = z
	n = az + 60
	aB = aA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n-52)))
	b7 = *(*int32)(unsafe.Add(a, uint32(n-56)))
	aC = b6 - b7 + 1
	if aC < O {
		goto Z
	}
	P = aC
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = b8 - b9 + 1
	if aD < P {
		goto ab
	}
	A = aD
ac:
	Q = aB + 2
	if s&2147483646 != Q {
		O = A
		n = n + 112
		aB = Q
		goto Y
	}
	if s&1 == 0 {
		o = A
		goto c
	}
	R = A
	aE = Q
	goto N
Z:
	P = O
	goto aa
ab:
	A = P
	goto ac
O:
	aH = R
	goto P
Q:
	aI = -1
	goto R
S:
	aJ = 0
	goto T
U:
	B = q
	goto V
W:
	aL = r
	goto X
k:
	aa = W + C*12
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ch != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = base.B2i32(aW <= 0)
	u = aW
	i = aa
	goto l
m:
	if ab != 0 {
		br = u
		bs = X
		H = Y
		bt = Z
		bB = ah
		goto I
	}
	aX = 56
	aY = u * aX
	aZ = u + 1
	a0 = aY
	a1 = aY - aX
	goto n
p:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = p + ck
	cl = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if V < cl-cm+1 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cp = *(*int32)(unsafe.Add(a, _consts[36]))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = cq
	D = co
	w = cp
	goto q
r:
	a6 = cr
	goto s
t:
	cs = m.G1
	a7 = 0
	if base.B2i32(cs == a7)|base.B2i32(J == a7) != 0 {
		goto ad
	}
	E = w
ae:
	cv = m.G1
	if E != 0 {
		goto af
	}
	a8 = 1
ag:
	if a8 == 0 {
		bd = v
		be = E
		by = I
		goto C
	}
	F = E
	goto u
ad:
	m.StepsLeft = b - 1
	ct = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		bu = v
		bv = w
		bC = I
		bw = 0
		goto b
	}
	E = ct
	goto ae
af:
	a8 = cv
	goto ag
v:
	a9 = 56
	ba = v*a9 + a9
	ad = ba
	y = base.I64_extend_i32_u(ba)
	goto w
x:
	m.StepsLeft = b - 1
	cy = Fn2197(m, D, y)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cz = m.G1
	if cz == bb {
		bu = ad
		bv = F
		bC = y
		bw = bb
		goto b
	}
	G = cy
	goto y
z:
	bc = cA
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 7
	goto a
E:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = cD * 56
	bh = 0
	bi = base.B2i32(bg == bh)
	if bi == bh {
		goto ah
	}
	ae = bi
ai:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = p + cF
	cW = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c1
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cG + x
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cH - x
	bk = p - 56
	af = ac - x
	bl = base.B2i32(uint32(x) < uint32(af))
	if uint32(x) < uint32(af) {
		ac = af
		a2 = bl
		a3 = g
		p = bk
		a4 = ae
		I = ai
		goto o
	}
	bm = bl
	bn = g
	bo = bk
	bp = ae
	bA = ai
	goto F
ah:
	bj = c + 56
	base.MemoryCopy(m, bj, c, bg)
	ae = bj
	goto ai
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bq = cJ
	goto H
J:
	ag = C + 1
	cL = base.B2i32(ag < H)
	if ag < H {
		aT = cL
		aU = br
		X = bs
		aV = i
		Y = H
		Z = bt
		C = ag
		ah = bB
		goto j
	}
	goto a
	goto a
}
func Fn3934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, J, aj, b, be, ao, q, K, bf, L, bg, r, s int32
	var t, cl, cm, cn, co, cp, cq, cr, u, cs, ct, bh, bi, g, f, ak int32
	var cu, cv, bj, cw, al, cx, ap, bk, bl, aq, ar, as, cy, bm, cz, cA int32
	var bn, bo, bp, cB, bq, br, bs, d, j, aP, e, cC, bt, am, h, cD int32
	var bu, cE, cF, bv, cG, aQ, cH, at, cI, au, aR, bw, cJ, bx, av, v int32
	var o, l, p, cK, by, bz, bA, aS, aw, cL, cM, cN, aT, cO, ax, w int32
	var cP, cQ, bB, bC, cR, cS, cT, aU, cU, P, cV, cW, ay, cX, az, an int32
	var Q, N, cY, bD, cZ, c0, c1, bE, aV, aW, aX, aA, aY, aZ, a0, c2 int32
	var bF, bG, bH, O, R, S, T, U, V, W, X, c3, c4, c5, bI, bJ int32
	var bK, bL, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, c6, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, c7, c8, c9, bM, a1, a2, a3 int32
	var a4, a5, a6, aM, a7, a8, a9, da, db, aN, dc, dd, de, bN, bO, bP int32
	var bQ, bR, ba, bS, bT, bU, bV, bW, df, bX, dg, dh, di, dj, dk, bY int32
	var dl, dm, bb, bZ, dn, do, dp, dq, dr, ds, dt, b0, du, dv, aO, dw int32
	var bc, bd, dx, b1, dy, dz, dA, dB, dC, dD, dE, dF, b2, dG, dH, dI int32
	var dJ, dK, x, y, z, A, B, C, D, E, F, G, H, I, dL, dM int32
	var dN, dO, dP, dQ, k, dR, dS, dT int32
	n = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	J = l0
	aj = l1
	b = l2
	be = n
	ao = n
	q = n
	K = n
	bf = n
	L = n
	bg = n
	r = n
	s = n
	t = n
h:
	cl = m.G1
	if cl == 2 {
		goto i
	}
	u = n
j:
	cs = m.G1
	if cs == 0 {
		goto k
	}
	g = be
	f = bf
	ak = bg
l:
	cu = m.G1
	if cu == 0 {
		goto m
	}
	aq = J
	ar = aj
	as = ao
n:
	cy = m.G1
	bm = 0
	if base.B2i32(cy == bm)|base.B2i32(u == bm) != 0 {
		goto o
	}
p:
	cA = m.G1
	if cA == 0 {
		aB = aq
		aC = ar
		aD = g
		aE = as
		aF = q
		aG = K
		aH = f
		aI = L
		aJ = r
		aK = s
		aL = t
		goto c
	}
	bn = aq
	bo = ar
	bp = as
q:
	cB = m.G1
	if cB != 0 {
		goto r
	}
	bq = int32(uint32(g) >> 15)
	br = bq
	bs = bq & 127
s:
	d = bn
	j = bo
	aP = br
	e = bs
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	am = aP
	h = L
v:
	cD = m.G1
	if am != 0 {
		goto w
	}
	bu = 1
x:
	if bu != 0 {
		goto y
	}
	at = g
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	av = am
	v = q
	o = r
	l = s
	p = t
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	aw = av
D:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 2) != 0 {
		goto E
	}
	aT = at
F:
	cO = m.G1
	if cO == 0 {
		O = aT
		R = aw
		S = v
		T = e
		U = f
		V = o
		W = l
		X = p
		goto d
	}
	ax = aT
	w = aw
G:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto H
	}
	bB = base.B2i32(h <= l)
I:
	if bB != 0 {
		goto J
	}
	bC = 1
K:
	if bC != 0 {
		goto L
	}
	P = ax
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	an = P
	Q = v
	N = f
O:
	cY = m.G1
	if an != 0 {
		goto P
	}
	bD = 1
Q:
	if bD != 0 {
		goto R
	}
S:
	c1 = m.G1
	if c1 == 0 {
		goto T
	}
	bF = an
	bG = w
	bH = e
U:
	O = bF
	R = bG
	S = Q
	T = bH
	U = N
	V = o
	W = l
	X = p
d:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(u == 5) != 0 {
		goto V
	}
W:
	c5 = m.G1
	if c5 == 0 {
		goto X
	}
	bL = d
Y:
	aB = bL
	aC = j
	aD = O
	aE = R
	aF = S
	aG = T
	aH = U
	aI = h
	aJ = V
	aK = W
	aL = X
c:
	c6 = m.G1
	if c6 == 0 {
		goto Z
	}
	Y = aB
	Z = aC
	aa = aD
	ab = aE
	ac = aF
	ad = aG
	ae = aH
	af = aI
	ag = aJ
	ah = aK
	ai = aL
b:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(u == 6) != 0 {
		goto aa
	}
ab:
	c9 = m.G1
	if c9 == 0 {
		goto ac
	}
	bM = Y
	a1 = Z
	a2 = aa
	a3 = ab
	a4 = ac
	a5 = ad
	a6 = ae
	aM = af
	a7 = ag
	a8 = ah
	a9 = ai
ad:
	da = m.G1
	if da == 0 {
		goto ae
	}
	aN = bM
af:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(u == 7) != 0 {
		goto ag
	}
ah:
	de = m.G1
	if de == 0 {
		goto ai
	}
	bN = aN
	bO = a1
	bP = a2
	bQ = a3
	bR = a4
	ba = a5
	bS = a6
	bT = aM
	bU = a7
	bV = a8
	bW = a9
aj:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(u == 8) != 0 {
		goto ak
	}
al:
	dK = m.G1
	if dK == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 52
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = b8
	aj = ck
	b = b9
	be = ca
	ao = cb
	q = cc
	K = cd
	bf = ce
	L = cf
	bg = cg
	r = ch
	s = ci
	t = cj
	goto h
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = H
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 52
	m.StepsLeft = c
	return 0
i:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	u = cr
	goto j
k:
	ct = m.G0
	bh = ct - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	g = bi
	f = bi & 8192
	ak = bh
	goto l
m:
	if f == 0 {
		goto an
	}
	if J != 0 {
		bn = J
		bo = aj
		bp = ao
		goto q
	}
	al = ao
ao:
	cx = base.B2i32(b == 0)
	if b == 0 {
		Y = cx
		Z = aj
		aa = g
		ab = al
		ac = q
		ad = K
		ae = f
		af = L
		ag = r
		ah = s
		ai = t
		goto b
	}
	ap = g & 2048
	bk = ap | b&3
	if bk != 0 {
		Y = bk
		Z = ap
		aa = g
		ab = al
		ac = q
		ad = K
		ae = f
		af = L
		ag = r
		ah = s
		ai = t
		goto b
	}
	bl = base.B2i32(g&16415 != 16389)
	if g&16415 != 16389 {
		aB = bl
		aC = ap
		aD = g
		aE = al
		aF = q
		aG = K
		aH = f
		aI = L
		aJ = r
		aK = s
		aL = t
		goto c
	}
	aq = bl
	ar = ap
	as = al
	goto n
an:
	cv = base.B2i32(J == 0)
	if J == 0 {
		al = cv
		goto ao
	}
	bj = b + 12
	cw = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = J
	j = aj
	aP = bj
	e = cw
	goto t
o:
	m.StepsLeft = c - 1
	Fn9456(m, b)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		x = aq
		y = ar
		z = g
		A = as
		B = q
		C = K
		D = f
		E = L
		F = r
		G = s
		H = t
		I = 0
		goto a
	}
	goto p
r:
	br = bp
	bs = K
	goto s
u:
	bt = d + e
	if 536870911-d < e {
		bM = d
		a1 = j
		a2 = g
		a3 = aP
		a4 = q
		a5 = e
		a6 = f
		aM = bt
		a7 = r
		a8 = s
		a9 = t
		goto ad
	}
	am = g & 4096
	h = bt
	goto v
w:
	bu = cD
	goto x
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(u == 1) != 0 {
		goto ap
	}
	aQ = g
aq:
	cH = m.G1
	if cH == 0 {
		O = aQ
		R = am
		S = q
		T = e
		U = f
		V = r
		W = s
		X = t
		goto d
	}
	at = aQ
	goto z
ap:
	m.StepsLeft = c - 1
	cF = Fn3935(m, b, d)
	a = m.M
	c = m.StepsLeft
	bv = 1
	cG = m.G1
	if cG == bv {
		x = d
		y = j
		z = g
		A = am
		B = q
		C = e
		D = f
		E = h
		F = r
		G = s
		H = t
		I = bv
		goto a
	}
	aQ = cF
	goto aq
A:
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	bw = aR & 8192
	if bw != 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(au+12)))
	bx = cJ
as:
	av = base.B2i32(au == 0)
	v = au
	o = aR
	l = bx
	p = bw
	goto B
ar:
	bx = int32(uint32(aR)>>15) & 127
	goto as
C:
	if av != 0 {
		aS = av
		goto e
	}
	by = v&3 | o&2048
	if by != 0 {
		aS = by
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bA = base.B2i32(bz == 1)
	if bz == 1 {
		ax = at
		w = bA
		goto G
	}
	aS = bA
e:
	aw = aS
	goto D
E:
	m.StepsLeft = c - 1
	cM = Fn3935(m, b, d)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		x = d
		y = j
		z = at
		A = aw
		B = v
		C = e
		D = f
		E = h
		F = o
		G = l
		H = p
		I = 2
		goto a
	}
	aT = cM
	goto F
H:
	bB = w
	goto I
J:
	bC = cP
	goto K
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(u == 3) != 0 {
		goto at
	}
	aU = ax
au:
	cU = m.G1
	if cU == 0 {
		O = aU
		R = w
		S = v
		T = e
		U = f
		V = o
		W = l
		X = p
		goto d
	}
	P = aU
	goto M
at:
	m.StepsLeft = c - 1
	cS = Fn3935(m, b, d)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		x = d
		y = j
		z = ax
		A = w
		B = v
		C = e
		D = f
		E = h
		F = o
		G = l
		H = p
		I = 3
		goto a
	}
	aU = cS
	goto au
N:
	if f != 0 {
		goto av
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ay = cW
aw:
	if p != 0 {
		goto ax
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v+20)))
	az = cX
ay:
	if b == 0 {
		Y = d
		Z = j
		aa = P
		ab = w
		ac = az
		ad = e
		ae = ay
		af = h
		ag = o
		ah = l
		ai = p
		goto b
	}
	if b&3|P&2048 != 0 {
		Y = d
		Z = j
		aa = P
		ab = w
		ac = az
		ad = e
		ae = ay
		af = h
		ag = o
		ah = l
		ai = p
		goto b
	}
	an = base.B2i32(P&16415 != 16389)
	Q = az
	N = ay
	goto O
av:
	ay = b + 12
	goto aw
ax:
	az = v + 12
	goto ay
P:
	bD = cY
	goto Q
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(u == 4) != 0 {
		goto az
	}
aA:
	goto S
az:
	m.StepsLeft = c - 1
	Fn9456(m, b)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		x = d
		y = j
		z = an
		A = w
		B = Q
		C = e
		D = N
		E = h
		F = o
		G = l
		H = p
		I = 4
		goto a
	}
	goto aA
T:
	if d <= (N-Q)>>2 {
		goto aB
	}
	if 1073741824 <= uint32(e) {
		bN = d
		bO = j
		bP = an
		bQ = w
		bR = Q
		ba = e
		bS = N
		bT = h
		bU = o
		bV = l
		bW = p
		goto aj
	}
	bE = l - h
	aV = bE >> 4
	aW = 2
	aX = Q + d<<(uint(aW)%32) + (bE-aV)<<(uint(aW)%32)
	aA = e << (uint(aW) % 32)
	if aA == 0 {
		aY = aX
		aZ = aV
		a0 = aA
		goto f
	}
	base.MemoryCopy(m, aX, N, aA)
	aY = aX
	aZ = aV
	a0 = aA
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aY - d<<2
	c2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bF = c2
	bG = aZ
	bH = a0
	goto U
aB:
	aY = N
	aZ = w
	a0 = e
	goto f
V:
	m.StepsLeft = c - 1
	Fn3911(m, b, 0, d, j, O)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		x = d
		y = j
		z = O
		A = R
		B = S
		C = T
		D = U
		E = h
		F = V
		G = W
		H = X
		I = 5
		goto a
	}
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if bI&8192 == 0 {
		bK = b + 12
		*(*int32)(unsafe.Add(a, uint32(bK))) = h
		bL = bK
		goto Y
	}
	bJ = bI&-4161537 | h<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	aB = bJ
	aC = j
	aD = O
	aE = R
	aF = S
	aG = T
	aH = U
	aI = h
	aJ = V
	aK = W
	aL = X
	goto c
Z:
	m.G0 = ak + 16
	m.StepsLeft = c
	return b
aa:
	m.StepsLeft = c - 1
	Fn5120(m, b)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		x = Y
		y = Z
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = af
		F = ag
		G = ah
		H = ai
		I = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	db = *(*int32)(unsafe.Add(a, _consts[37]))
	aN = db
	goto af
ag:
	m.StepsLeft = c - 1
	Fn4979(m, aN, 25252322, ak)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = aN
		y = a1
		z = a2
		A = a3
		B = a4
		C = a5
		D = a6
		E = aM
		F = a7
		G = a8
		H = a9
		I = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bX = 0
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	bb = 4
	bZ = bX
aD:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	b0 = bX
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	bc = bb
	bd = bZ
aH:
	dx = m.G1
	b1 = 0
	if base.B2i32(dx == b1)|base.B2i32(b0 == b1) != 0 {
		goto aI
	}
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 1 {
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = ba
		D = bS
		E = bT
		F = bU
		G = bV
		H = bW
		I = 8
		goto a
	}
	goto al
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bY)))
	dm = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bb = dl
	bZ = dm
	goto aD
aM:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bc
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bd
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	goto aL
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	b0 = dt
	goto aF
aG:
	dv = m.G0
	aO = dv - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO))) = bb
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ba
	dw = *(*int32)(unsafe.Add(a, _consts[19]))
	bc = dw
	bd = aO
	goto aH
aI:
	m.StepsLeft = c - 1
	Fn4979(m, bc, 25349411, bd)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3976(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, aS, aT, b, E, ad int32
	var A, h, i, aU, aV, aW, aX, aY, aZ, a0, g, a1, ap, a2, a3, d int32
	var a4, B, a5, ae, af, F, G, a6, aq, a7, ar, a8, a9, H, ba, r int32
	var bb, as, bc, bd, I, be, at, bf, bg, J, K, au, av, bh, ag, aw int32
	var ax, bi, bj, ah, ay, L, ai, s, f, bk, bl, bm, az, aA, N, O int32
	var bn, bo, bp, bq, aB, br, aC, aD, aj, bs, P, bt, j, C, bu, bv int32
	var bw, Q, bx, by, bz, bA, aE, R, bB, bC, bD, v, ak, al, w, bE int32
	var bF, bG, e, bH, bI, S, aF, bJ, aG, bK, D, bL, aH, bM, aI, bN int32
	var t, x, am, an, ao, bO, bP, T, U, V, W, X, bQ, Y, Z, aa int32
	var ab, ac, bR, bS, bT, k, l, n, o, p, q, bU, bV, bW, bX, bY int32
	var bZ, y, b0, b1, b2 int32
	z = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	b = l0
	E = l1
	ad = z
	A = z
	h = z
	i = z
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	g = z
k:
	a1 = m.G1
	ap = 0
	if base.B2i32(a1 == ap)|base.B2i32(g == ap) != 0 {
		goto l
	}
	d = E
m:
	a4 = m.G1
	if a4 != 0 {
		goto n
	}
	B = base.B2i32(b == 0)
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	F = B
	G = A
q:
	a6 = m.G1
	if F != 0 {
		goto r
	}
	aq = 1
s:
	if aq != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 != 0 {
		goto v
	}
	H = base.B2i32(b == d)
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	L = H
	ai = G
	s = h
	f = i
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	N = L
	O = ai
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	aD = N
	aj = O
E:
	bs = m.G1
	if bs != 0 {
		goto F
	}
	P = base.B2i32(f == 0)
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	j = P
	C = aj
I:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	Q = s
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	R = d
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	v = R
	ak = j
	al = C
	w = Q
Q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	e = ak
S:
	bH = m.G1
	if bH == 0 {
		goto T
	}
	am = v
	an = al
	ao = w
U:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	T = am
	U = e
	V = an
	W = ao
	X = f
b:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
c:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = aO
	E = aT
	ad = aP
	A = aQ
	h = aR
	i = aS
	goto i
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = c
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto k
l:
	m.StepsLeft = c - 1
	a2 = Fn7561(m, E, 7, 25170061, 3361)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = E
		l = ad
		n = A
		o = h
		p = i
		q = 0
		goto a
	}
	d = a2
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
	aq = a6
	goto s
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
ac:
	goto u
ab:
	m.StepsLeft = c - 1
	Fn9456(m, b)
	a = m.M
	c = m.StepsLeft
	ar = 1
	a8 = m.G1
	if a8 == ar {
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
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&12288 == 0 {
		goto ad
	}
	if r&4096 == 0 {
		K = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if I == 0 {
		J = r
		goto d
	}
	if I&3 != 0 {
		J = r
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if be&8 != 0 {
		J = r
		goto d
	}
	at = I + 16
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bf - 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	J = bg
d:
	K = J & -4097
f:
	au = 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-4169729 | au
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&au != 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = bh
af:
	if K&31 == 26 {
		ah = 0
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ax = 66584576
	if aw&ax != ax {
		goto ag
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi+16))))
	ah = bj - 12
g:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	L = base.B2i32(int32(uint32(ah)>>2) < ag)
	ai = ag
	s = ay
	f = ay & 8192
	goto y
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if r&16777216 != 0 {
		goto ah
	}
	as = 16
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(as+b)))
	m.StepsLeft = c - 1
	Fn5740(m, bb, bc<<2)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	K = bd
	goto f
ah:
	as = 12
	goto ai
ae:
	ag = int32(uint32(av)>>15) & 127
	goto af
ag:
	ah = int32(uint32(aw)>>17) & 508
	goto g
z:
	if L != 0 {
		aD = L
		aj = ai
		goto E
	}
	if f != 0 {
		goto aj
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	az = bl
	aA = bm
ak:
	N = aA
	O = az
	goto A
aj:
	az = int32(uint32(s)>>15) & 127
	aA = d + 12
	goto ak
B:
	m.StepsLeft = c - 1
	Fn3911(m, b, 0, O, N, b)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		k = d
		l = N
		n = O
		o = s
		p = f
		q = 2
		goto a
	}
	goto C
D:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&8192 != 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aC = br
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = bq&-4161537 | aC<<15
	m.StepsLeft = c
	return b
al:
	aC = int32(uint32(aB)>>15) & 127
	goto am
F:
	P = aD
	goto G
H:
	if P != 0 {
		v = d
		ak = P
		al = aj
		w = s
		goto Q
	}
	j = int32(uint32(s)>>15) & 127
	C = b + 20
	goto I
J:
	m.StepsLeft = c - 1
	bv = Fn5639(m, j, 4)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		k = d
		l = j
		n = C
		o = s
		p = f
		q = 3
		goto a
	}
	Q = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = by & -4169729
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bz&32 != 0 {
		goto an
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aE = bA
ao:
	R = aE
	goto M
an:
	aE = d + 12
	goto ao
N:
	m.StepsLeft = c - 1
	Fn3911(m, b, 0, j, R, b)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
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
	bF = Fn3933(m, v)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		k = v
		l = ak
		n = al
		o = w
		p = f
		q = 5
		goto a
	}
	e = bF
	goto S
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bI & -4169729
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aF = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(v+aF)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = bJ
	aG = 12
	bK = *(*int32)(unsafe.Add(a, uint32(v+aG)))
	*(*int32)(unsafe.Add(a, uint32(b+aG))) = bK
	D = e & 3
	if e == 0 {
		t = S
		x = w
		goto e
	}
	if D != 0 {
		t = S
		x = w
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bL&8 != 0 {
		t = S
		x = w
		goto e
	}
	aH = e + 16
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	t = bN
	x = aI
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = t | 4096
	if e == 0 {
		T = D
		U = e
		V = t
		W = x
		X = f
		goto b
	}
	if D != 0 {
		T = D
		U = e
		V = t
		W = x
		X = f
		goto b
	}
	am = D
	an = t
	ao = x
	goto U
V:
	m.StepsLeft = c - 1
	Fn5546(m, b, e)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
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
	Fn5120(m, b)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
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
func Fn4009(m *base.Module, l0 int32, l1 int32) int32 {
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
	dw = Fn7561(m, al, 7, 25170061, 3361)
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
	dO = Fn3989(m, B, ax)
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
	ee = *(*int32)(unsafe.Add(a, _consts[38]))
	aJ = ee
	goto aL
aM:
	m.StepsLeft = b - 1
	eg = Fn5552(m, aJ, 24, 27861500)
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
	em = Fn9361(m, bE, 27861572, bB)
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
	if bJ == 27861500 {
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
	Fn5019(m, Q, 27861500)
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
	e9 = Fn9369(m, aV, bI)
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
	Fn5020(m, R, 25185173)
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
	if a7 == 27861500 {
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
	Fn5019(m, x, 27861500)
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
	fV = Fn9371(m, a8, v)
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
	Fn5546(m, i, v)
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
	Fn5020(m, i, 25185173)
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
func Fn4041(m *base.Module, l0 int32, l1 int32) int32 {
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
	de = Fn7564(m, w, 5, 25250284, 3377)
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
	dv = Fn3957(m, v, L)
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
	dB = Fn7346(m, t)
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
	dE = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	m.StepsLeft = b - 1
	bv = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	d5 = Fn5539(m, ab, P, ai, by, aj, aP)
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
	Fn5540(m, x)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[41]))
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
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	eP = Fn5539(m, ar, ao, ap, bV, aq, aY)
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
	Fn5540(m, y)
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
	fa = Fn5639(m, 0, 4)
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
	ff = *(*int32)(unsafe.Add(a, _consts[39]))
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
	fh = Fn3907(m, aw, e)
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
	Fn3911(m, c, 0, W, az, c)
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
	Fn3911(m, c, Y, Y, aE, c)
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
	Fn3911(m, c, A, aI, aJ, c)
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
	fD = *(*int32)(unsafe.Add(a, _consts[19]))
	aK = fD
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, aK, 25179485, 0)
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
	fI = *(*int32)(unsafe.Add(a, _consts[19]))
	ba = fI
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4979(m, ba, 25252058, 0)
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
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(P-aC*bL)<<1)+uint32(_consts[42]))))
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
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N-az*bK)<<1)+uint32(_consts[42]))))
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
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(x-aQ))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[42]))))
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
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(L-bJ*ay))+uint32(_consts[44]))))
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
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O-aB*aA))+uint32(_consts[44]))))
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(ad-aV))) = uint8(aX)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[42]))))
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
	cE = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	cF = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ai = cE
	aj = cF
	goto ah
ai:
	m.StepsLeft = b - 1
	cH = Fn9412(m, ai, F, ah, aj)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[19]))
	I = c1
	goto y
z:
	m.StepsLeft = b - 1
	Fn4979(m, I, 25219541, 0)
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
func Fn4593(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, A, B, C, D, E, F, G, n, H, I, J, K, L, N, O int32
	var c, P, Q, g, R, o, S, p, T, U, V, W, X, Y, Z, h int32
	var aa, ab, ac, ad, ae, af, ag, ah, q, ai, aj, r, ak, al, am, an int32
	var ao, ap, s, aq, ar, as, at, au, t, av, k, aw, u, ax, ay, i int32
	var az, aA, v, aB, w, aC, aD, j, aE, x, aF, aG, y, aH, aI, f int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, d, e, bi, bj, bk, bl, bm, z, bn, bo, bp, bq, br int32
	_, _, _, _, _, _, _, _, _, _ = aK, aR, aU, aX, a0, a3, a6, a9, bc, bf
	l = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	n = l
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	c = l
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	g = n
h:
	R = m.G1
	if g != 0 {
		goto i
	}
	o = 1
j:
	if o != 0 {
		goto k
	}
	u = g
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	i = u
n:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(c == 1) != 0 {
		goto o
	}
	w = i
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	j = w
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(c == 2) != 0 {
		goto s
	}
	y = j
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	f = y
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(c == 4) != 0 {
		goto A
	}
B:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(c == 5) != 0 {
		goto C
	}
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(c == 6) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(c == 7) != 0 {
		goto G
	}
H:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(c == 8) != 0 {
		goto I
	}
J:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(c == 9) != 0 {
		goto K
	}
L:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(c == 10) != 0 {
		goto M
	}
N:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(c == 11) != 0 {
		goto O
	}
P:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(c == 12) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = e
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + z
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + z
	m.StepsLeft = b
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	c = O
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, _consts[45]))
	g = Q
	goto h
i:
	o = R
	goto j
k:
	S = m.G1
	p = 0
	if base.B2i32(S == p)|base.B2i32(c == p) != 0 {
		goto U
	}
	k = g
V:
	aw = m.G1
	if aw == 0 {
		goto W
	}
X:
	u = k
	goto l
U:
	T = m.G1
	if T == 2 {
		goto Y
	}
	h = 256
Z:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto aa
	}
	q = 0
ab:
	if base.B2i32(aa == 0)|base.B2i32(q == 0) != 0 {
		goto ac
	}
	r = h
ad:
	ak = m.G1
	if ak == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G1
	if av == 1 {
		d = g
		e = 0
		goto a
	}
	k = t
	goto V
Y:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = Z
	goto Z
af:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = h
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + s
	t = 0
	goto b
aa:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = ah
	goto ab
ac:
	m.StepsLeft = b - 1
	ai = Fn9308(m, 27863072, h)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto af
	}
	r = ai
	goto ad
ae:
	t = r
	goto b
W:
	*(*int32)(unsafe.Add(a, _consts[45])) = k
	goto X
m:
	ay = *(*int32)(unsafe.Add(a, _consts[46]))
	i = ay
	goto n
o:
	m.StepsLeft = b - 1
	aA = Fn4513(m, 28493852, 0, i, 27889168)
	a = m.M
	b = m.StepsLeft
	v = 1
	aB = m.G1
	if aB == v {
		d = i
		e = v
		goto a
	}
	w = aA
	goto p
q:
	aD = *(*int32)(unsafe.Add(a, _consts[47]))
	j = aD
	goto r
s:
	x = 1
	m.StepsLeft = b - 1
	aF = Fn4513(m, 28493852, x, j, 28358592)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == x {
		d = j
		e = 2
		goto a
	}
	y = aF
	goto t
u:
	aI = *(*int32)(unsafe.Add(a, _consts[48]))
	f = aI
	goto v
w:
	m.StepsLeft = b - 1
	aK = Fn4513(m, 28493852, 2, f, 27889244)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		d = f
		e = 3
		goto a
	}
	goto x
y:
	aN = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[52])) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aP
	goto z
A:
	m.StepsLeft = b - 1
	aR = Fn4513(m, 28493852, 3, 25325028, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		d = f
		e = 4
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	aU = Fn4513(m, 28493852, 4, 25320532, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		d = f
		e = 5
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	aX = Fn4513(m, 28493852, 5, 25325045, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		d = f
		e = 6
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	a0 = Fn4513(m, 28493852, 6, 25320549, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		d = f
		e = 7
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	a3 = Fn4513(m, 28493852, 7, 25336864, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		d = f
		e = 8
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	a6 = Fn4513(m, 28493852, 8, 25338922, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		d = f
		e = 9
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	a9 = Fn4513(m, 28493852, 9, 25327463, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		d = f
		e = 10
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	bc = Fn4513(m, 28493852, 10, 25312467, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		d = f
		e = 11
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	bf = Fn4513(m, 28493852, 11, 25316875, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		d = f
		e = 12
		goto a
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[55])) = 12
	goto T
}
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, dy, dz, dA, dB, dC, g, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, c, e, ag, bd, ca, be, bf, bg, cb, bh, bi, dO, dP, dQ int32
	var dR, dS, dT, dU, h, dV, dW, cc, ah, d, dX, cd, ce, cf, f, ai int32
	var j, aj, E, C, dY, F, ak, cg, y, al, bj, dZ, bk, bl, ch, ci int32
	var bm, J, d0, cj, bn, d1, d2, d3, d4, d5, ck, d6, d7, cl, cm, d8 int32
	var d9, ea, eb, ec, ed, ee, cn, ef, eg, co, eh, am, an, ei, ej, cp int32
	var ao, ek, cq, el, em, cr, bo, en, eo, ep, eq, er, es, et, cs, eu int32
	var ev, ew, ct, ex, z, ey, ez, cu, eA, cv, K, ap, eB, aq, eC, eD int32
	var ar, S, T, eE, eF, cw, eG, as, eH, cx, eI, cy, cz, L, at, au int32
	var av, cA, eJ, cB, G, H, k, l, aw, eK, eL, ax, eM, eN, ay, eO int32
	var az, eP, eQ, eR, eS, eT, aA, eU, eV, eW, eX, aB, cC, cD, cE, eY int32
	var eZ, e0, e1, e2, e3, e4, bp, e5, e6, bq, aC, aD, br, e7, cF, e8 int32
	var e9, aE, fa, fb, cG, cH, fc, fd, cI, fe, cJ, cK, ff, cL, cM, fg int32
	var fh, fi, fj, fk, fl, aF, fm, fn, fo, cN, fp, aG, fq, fr, aH, fs int32
	var ft, fu, fv, fw, U, fx, fy, fz, fA, fB, V, N, cO, cP, bs, fC int32
	var fD, fE, fF, fG, fH, fI, aI, fJ, fK, cQ, fL, fM, bt, D, fN, aJ int32
	var fO, cR, fP, fQ, aK, fR, fS, aL, fT, fU, cS, fV, bu, fW, fX, fY int32
	var bv, bw, bx, fZ, cT, f0, f1, f2, by, bz, bA, bB, bC, f3, f4, f5 int32
	var f6, f7, f8, W, f9, ga, gb, gc, aM, gd, cU, bD, bE, bF, ge, gf int32
	var gg, bG, gh, O, I, cV, cW, bH, aN, X, gi, bI, gj, A, aO, gk int32
	var bJ, bK, cX, cY, bL, P, gl, bM, gm, gn, gp, gq, gr, cZ, gs, gt int32
	var c0, c1, gu, gv, gw, gx, gy, gz, gA, c2, gB, gC, c3, gD, aP, aQ int32
	var gE, gF, c4, aR, gG, c5, gH, gI, c6, bN, gJ, gK, gL, gM, gN, gO int32
	var gP, c7, gQ, gR, gS, c8, gT, B, gU, gV, c9, gW, da, Q, aS, gX int32
	var aT, gY, gZ, Y, aU, Z, g0, g1, g2, aV, g3, db, g4, dc, dd, R int32
	var aW, aX, aY, g5, de, df, dg, dh, bO, aa, ab, ac, aZ, g6, di, ad int32
	var a0, g7, a1, g8, g9, bP, ha, dj, bQ, dk, dl, hb, a2, bR, bS, bT int32
	var bU, bV, bW, bX, bY, hc, hd, he, hf, hg, hh, bZ, hi, hj, hk, a3 int32
	var b0, b1, hl, hm, hn, ho, hp, hq, hr, b2, hs, dm, ht, hu, b3, hv int32
	var dn, hw, hx, do, dp, hy, hz, hA, hB, hC, hD, b4, hE, hF, hG, hH int32
	var hI, a4, a5, ae, a6, a7, a8, a9, ba, bb, hJ, dq, hK, hL, hM, hN int32
	var hO, b5, hP, hQ, hR, af, b6, dr, hS, hT, hU, hV, hW, hX, hY, b7 int32
	var hZ, h0, bc, ds, h1, dt, du, h2, h3, h4, h5, b8, h6, dv, h7, h8 int32
	var dw, dx, h9, ia, ib, ic, id, ie, b9, ig, ih, ii, ij, ik, n, o int32
	var p, q, r, s, t, u, v, w, il, im, in, io, ip, iq, i, ir int32
	var is, it int32
	_ = f0
	x = 0
	dy = m.G1
	if dy == 2 {
		goto t
	}
	c = l0
	e = l1
	ag = l2
	bd = x
	ca = x
	be = x
	bf = x
	bg = x
	cb = x
	bh = x
	bi = x
u:
	dO = m.G1
	if dO == 2 {
		goto v
	}
	h = x
w:
	dV = m.G1
	if dV == 0 {
		goto x
	}
	ah = ca
	d = cb
y:
	dX = m.G1
	if dX == 0 {
		goto z
	}
	cd = ah
	ce = bf
A:
	cf = bd
	f = cd
	ai = be
	j = ce
	aj = bg
	E = bh
	C = bi
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = m.G1
	if dY == 0 {
		goto C
	}
	y = cf
	al = ai
	bj = aj
D:
	dZ = m.G1
	if dZ == 0 {
		goto E
	}
	bm = al
	J = bj
F:
	d0 = m.G1
	cj = 0
	if base.B2i32(d0 == cj)|base.B2i32(h == cj) != 0 {
		goto G
	}
	z = E
H:
	ey = m.G1
	if ey == 0 {
		goto I
	}
	K = bm
	ap = C
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	ar = J
	S = z
	T = ap
L:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	as = ar
N:
	eH = m.G1
	if eH == 0 {
		goto O
	}
	cy = K
	cz = as
P:
	L = cy
	at = cz
	au = S
	av = T
b:
	if L != 0 {
		goto Q
	}
	cA = y + 16
R:
	eJ = m.G1
	if eJ != 0 {
		goto S
	}
	cB = cA
T:
	G = L
	H = at
	k = au
	l = av
	aw = cB
f:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	ax = aw
V:
	eM = m.G1
	if eM == 0 {
		goto W
	}
	ay = ax
X:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
	aG = ay
Z:
	fq = m.G1
	if fq == 0 {
		goto aa
	}
ab:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	aM = aG
ae:
	gd = m.G1
	if gd == 0 {
		goto af
	}
	bE = f
	bF = j
ag:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 4) != 0 {
		goto ah
	}
	bG = aM
ai:
	gh = m.G1
	if gh == 0 {
		goto aj
	}
ak:
	O = c
	I = e
	cV = bG
	cW = bE
	bH = G
	aN = bF
	X = H
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi == 0 {
		goto am
	}
	A = cV
	aO = cW
an:
	gk = m.G1
	if gk == 0 {
		goto ao
	}
	bL = aO
	P = bH
ap:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 5) != 0 {
		goto aq
	}
	B = aN
ar:
	gU = m.G1
	if gU == 0 {
		goto as
	}
	Q = bL
	aS = X
at:
	gX = m.G1
	if gX == 0 {
		goto au
	}
	Y = P
	aU = B
	Z = aS
av:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	aV = aU
ax:
	g3 = m.G1
	if g3 == 0 {
		goto ay
	}
	dc = Q
	dd = aV
az:
	R = dc
	aW = Y
	aX = dd
	aY = Z
c:
	g5 = m.G1
	if g5 != 0 {
		goto aA
	}
	de = A + 16
	if R != 0 {
		goto aB
	}
	df = de
aC:
	dg = de
	dh = df
aD:
	bO = R
	aa = aW
	ab = dg
	ac = aY
	aZ = dh
g:
	g6 = m.G1
	if g6 == 0 {
		goto aE
	}
	ad = aZ
	a0 = bO
aF:
	g7 = m.G1
	if g7 == 0 {
		goto aG
	}
	a1 = a0
aH:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(h == 7) != 0 {
		goto aI
	}
aJ:
	bP = a1
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
	dk = O
	dl = I
aM:
	hb = m.G1
	if hb == 0 {
		goto aN
	}
	a2 = dk
	bR = dl
	bS = ad
	bT = bP
	bU = aa
	bV = ab
	bW = ac
	bX = k
	bY = l
aO:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 8) != 0 {
		goto aP
	}
aQ:
	hI = m.G1
	if hI == 0 {
		goto aR
	}
	a4 = a2
	a5 = bR
	ae = bS
	a6 = bT
	a7 = bU
	a8 = bV
	a9 = bW
	ba = bX
	bb = bY
d:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 9) != 0 {
		goto aS
	}
aT:
	ik = m.G1
	if ik == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 44
	dC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = dD
	e = dN
	ag = dE
	bd = dF
	ca = dG
	be = dH
	bf = dI
	bg = dJ
	cb = dK
	bh = dL
	bi = dM
	goto u
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = w
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 44
	m.StepsLeft = b
	return 0
v:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto w
x:
	dW = m.G0
	cc = dW - 32
	m.G0 = cc
	ah = base.B2i32(c <= 0)
	d = cc
	goto y
z:
	if ah != 0 {
		a2 = c
		bR = e
		bS = bd
		bT = ah
		bU = be
		bV = bf
		bW = bg
		bX = bh
		bY = bi
		goto aO
	}
	cd = e
	ce = c
	goto A
C:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == 0 {
		a4 = c
		a5 = e
		ae = F
		a6 = f
		a7 = ai
		a8 = j
		a9 = aj
		ba = E
		bb = C
		goto d
	}
	if F&3 != 0 {
		a4 = c
		a5 = e
		ae = F
		a6 = f
		a7 = ai
		a8 = j
		a9 = aj
		ba = E
		bb = C
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	cg = base.B2i32(ak&31 != 3)
	if ak&31 != 3 {
		a4 = c
		a5 = e
		ae = F
		a6 = f
		a7 = ak
		a8 = j
		a9 = cg
		ba = E
		bb = C
		goto d
	}
	y = F
	al = base.B2i32(ak&65536 == 0)
	bj = cg
	goto D
E:
	if al == 0 {
		goto aV
	}
	ch = al
	ci = bj
aW:
	G = ch
	H = ci
	k = E
	l = C
	aw = y + 16
	goto f
aX:
	bm = bl
	J = bk
	goto F
aV:
	bk = y + 96
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		goto aX
	}
	ch = bl
	ci = bk
	goto aW
G:
	bn = 0
	d1 = m.G1
	if d1 == 2 {
		goto aY
	}
	cl = bn
	cm = bn
aZ:
	d8 = m.G1
	if d8 == 2 {
		goto a0
	}
	cn = bn
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	am = cl
	an = cm
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	ao = am
a5:
	ek = m.G1
	cq = 0
	if base.B2i32(ek == cq)|base.B2i32(cn == cq) != 0 {
		goto a6
	}
	cr = ao
a7:
	bo = cr
h:
	en = m.G1
	if en == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ex = m.G1
	if ex == 1 {
		n = c
		o = e
		p = y
		q = f
		r = bm
		s = j
		t = J
		u = E
		v = C
		w = 0
		goto a
	}
	z = ct
	goto H
aY:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = d6
	cm = d7
	goto aZ
a9:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ao
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = an
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	ct = 0
	goto i
a0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	cn = ee
	goto a1
a2:
	eg = m.G0
	co = eg - 16
	m.G0 = co
	eh = *(*int32)(unsafe.Add(a, _consts[56]))
	am = eh
	an = co
	goto a3
a4:
	if am == 0 {
		goto ba
	}
	ej = *(*int32)(unsafe.Add(a, _consts[57]))
	if ej == 0 {
		bo = am
		goto h
	}
	m.StepsLeft = b - 1
	cp = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cp
	ao = cp
	goto a5
ba:
	bo = 28489568
	goto h
a6:
	m.StepsLeft = b - 1
	el = Fn11085(m, ao)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto a9
	}
	cr = el
	goto a7
a8:
	m.G0 = an + 16
	ct = bo
	goto i
I:
	if z == 0 {
		goto j
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if ez != 0 {
		goto j
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if cu == 0 {
		G = cu
		H = J
		k = z
		l = C
		aw = y + 16
		goto f
	}
j:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	cv = 0
	K = cv
	ap = base.B2i32(eA&1 == cv)
	goto J
K:
	if ap != 0 {
		L = K
		at = J
		au = z
		av = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	eC = base.B2i32(aq == 0)
	if aq == 0 {
		L = K
		at = aq
		au = z
		av = eC
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)))
	ar = aq
	S = eD
	T = d + 16
	goto L
M:
	m.StepsLeft = b - 1
	eF = Fn9322(m, ar, S, T)
	a = m.M
	b = m.StepsLeft
	cw = 1
	eG = m.G1
	if eG == cw {
		n = c
		o = e
		p = y
		q = f
		r = K
		s = j
		t = ar
		u = S
		v = T
		w = cw
		goto a
	}
	as = eF
	goto N
O:
	cx = base.B2i32(as == 0)
	if as == 0 {
		L = K
		at = cx
		au = S
		av = T
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = eI
	cz = cx
	goto P
Q:
	cA = L
	goto R
S:
	cB = y
	goto T
U:
	eL = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = base.B2i32(eL == 0)
	goto V
W:
	if ax != 0 {
		aM = ax
		goto ae
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = eN
	goto X
Y:
	az = 0
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	aB = ay
	cC = az
	cD = az
	cE = az
bc:
	eY = m.G1
	if eY == 2 {
		goto bd
	}
	bp = az
be:
	e5 = m.G1
	if e5 == 0 {
		goto bf
	}
	aC = cC
	aD = cD
	br = cE
bg:
	e7 = m.G1
	cF = 0
	if base.B2i32(e7 == cF)|base.B2i32(bp == cF) != 0 {
		goto bh
	}
	aE = aB
bi:
	fa = m.G1
	fb = m.G1
	if fb != 0 {
		goto bj
	}
	cG = base.B2i32(aE == 2)
bk:
	if cG != 0 {
		goto bl
	}
	cH = 1
bm:
	if cH != 0 {
		goto bn
	}
	cK = aC
bo:
	ff = m.G1
	if ff == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fp = m.G1
	if fp == 1 {
		n = c
		o = e
		p = ay
		q = f
		r = G
		s = j
		t = H
		u = k
		v = l
		w = 2
		goto a
	}
	aG = cN
	goto Z
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 16
	eT = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(aA)))
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = eU
	cC = eW
	cD = eX
	cE = eV
	goto bc
l:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cM
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cL
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aC
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	cN = 0
	goto k
bd:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bp = e4
	goto be
bf:
	e6 = m.G0
	bq = e6 - 16
	m.G0 = bq
	aC = 2
	aD = bq + 15
	br = bq
	goto bg
bh:
	m.StepsLeft = b - 1
	e8 = Fn10497(m, aB, aD, 4875)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		cL = aB
		cM = 0
		goto l
	}
	aE = e8
	goto bi
bj:
	cG = aD
	goto bk
bl:
	cH = fa
	goto bm
bn:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(bp == 1) != 0 {
		goto bq
	}
	cJ = aC
br:
	cK = cJ
	goto bo
bq:
	m.StepsLeft = b - 1
	fd = Fn9452(m, aE)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fe = m.G1
	if fe == cI {
		cL = aE
		cM = cI
		goto l
	}
	cJ = fd
	goto br
bp:
	m.G0 = br + 16
	cN = cK
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto ab
ac:
	aH = 0
	fs = m.G1
	if fs == 2 {
		goto bs
	}
	V = 25199626
	N = d
	cO = aH
	cP = aH
	bs = aH
bt:
	fC = m.G1
	if fC == 2 {
		goto bu
	}
	aI = aH
bv:
	fJ = m.G1
	if fJ == 0 {
		goto bw
	}
	bt = cO
	D = cP
bx:
	fN = m.G1
	if fN == 0 {
		goto by
	}
	aJ = bt
bz:
	fO = m.G1
	cR = 0
	if base.B2i32(fO == cR)|base.B2i32(aI == cR) != 0 {
		goto bA
	}
	aK = aJ
bB:
	fR = m.G1
	if fR == 0 {
		goto bC
	}
	aL = bs
bD:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aI == 1) != 0 {
		goto bE
	}
	bu = N
bF:
	fW = m.G1
	if fW == 0 {
		goto bG
	}
	bv = V
	bw = bu
	bx = aK
bH:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aI == 2) != 0 {
		goto bI
	}
m:
	f2 = m.G1
	if f2 == 0 {
		goto bJ
	}
n:
	gc = m.G1
	if gc == 1 {
		n = c
		o = e
		p = aG
		q = f
		r = G
		s = j
		t = H
		u = k
		v = l
		w = 3
		goto a
	}
	goto ad
bs:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 20
	fw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(U)))
	fy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(U)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = fx
	N = fB
	cO = fy
	cP = fz
	bs = fA
	goto bt
e:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = bC
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bB
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 20
	goto n
bu:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aI = fI
	goto bv
bw:
	fK = m.G0
	cQ = fK - 16
	m.G0 = cQ
	m.StepsLeft = b - 1
	fL = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bt = base.B2i32(fM == 2)
	D = cQ
	goto bx
by:
	if bt != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	aJ = D + 8
	goto bz
bA:
	m.StepsLeft = b - 1
	fP = Fn11036(m, aJ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		by = V
		bz = N
		bA = aJ
		bB = bs
		bC = 0
		goto e
	}
	aK = fP
	goto bB
bC:
	fS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aL = fS
	goto bD
bE:
	m.StepsLeft = b - 1
	fU = Fn4987(m, 0, aK, aL, V, N)
	a = m.M
	b = m.StepsLeft
	cS = 1
	fV = m.G1
	if fV == cS {
		by = V
		bz = N
		bA = aK
		bB = aL
		bC = cS
		goto e
	}
	bu = fU
	goto bF
bG:
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bu
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = fX
	bw = fY
	bx = D + 12
	goto bH
bI:
	cT = 1
	m.StepsLeft = b - 1
	f0 = Fn10891(m, bv, bw, cT, bx)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == cT {
		by = bv
		bz = bw
		bA = bx
		bB = aL
		bC = 2
		goto e
	}
	goto m
bJ:
	m.G0 = D + 16
	goto n
af:
	cU = f + 4
	bD = j - 1
	if bD != 0 {
		cf = aM
		f = cU
		ai = G
		j = bD
		aj = H
		E = k
		C = l
		goto B
	}
	bE = cU
	bF = bD
	goto ag
ah:
	m.StepsLeft = b - 1
	gf = Fn11067(m)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = c
		o = e
		p = aM
		q = bE
		r = G
		s = bF
		t = H
		u = k
		v = l
		w = 4
		goto a
	}
	bG = gf
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bG
	goto ak
am:
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bI
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	A = bI
	aO = base.B2i32(gj&1 == 0)
	goto an
ao:
	if aO == 0 {
		goto bK
	}
	cX = aO
	cY = bH
bL:
	bO = cX
	aa = cY
	ab = aN
	ac = X
	aZ = A + 16
	goto g
bM:
	bL = bK
	P = bJ
	goto ap
bK:
	bJ = A + 96
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != 0 {
		goto bM
	}
	cX = bK
	cY = bJ
	goto bL
aq:
	bM = 0
	gm = m.G1
	if gm == 2 {
		goto bN
	}
	c0 = bM
	c1 = bM
bO:
	gu = m.G1
	if gu == 2 {
		goto bP
	}
	c2 = bM
bQ:
	gB = m.G1
	if gB == 0 {
		goto bR
	}
	aP = c0
	aQ = c1
bS:
	gE = m.G1
	if gE == 0 {
		goto bT
	}
	aR = aP
bU:
	gG = m.G1
	c5 = 0
	if base.B2i32(gG == c5)|base.B2i32(c2 == c5) != 0 {
		goto bV
	}
	c6 = aR
bW:
	bN = c6
o:
	gJ = m.G1
	if gJ == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gT = m.G1
	if gT == 1 {
		n = O
		o = I
		p = A
		q = bL
		r = P
		s = aN
		t = X
		u = k
		v = l
		w = 5
		goto a
	}
	B = c8
	goto ar
bN:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	gt = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = gs
	c1 = gt
	goto bO
bY:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aR
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = aQ
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	c8 = 0
	goto p
bP:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	c2 = gA
	goto bQ
bR:
	gC = m.G0
	c3 = gC - 16
	m.G0 = c3
	gD = *(*int32)(unsafe.Add(a, _consts[56]))
	aP = gD
	aQ = c3
	goto bS
bT:
	if aP == 0 {
		goto bZ
	}
	gF = *(*int32)(unsafe.Add(a, _consts[57]))
	if gF == 0 {
		bN = aP
		goto o
	}
	m.StepsLeft = b - 1
	c4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c4
	aR = c4
	goto bU
bZ:
	bN = 28489568
	goto o
bV:
	m.StepsLeft = b - 1
	gH = Fn11085(m, aR)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto bY
	}
	c6 = gH
	goto bW
bX:
	m.G0 = aQ + 16
	c8 = bN
	goto p
as:
	if B == 0 {
		goto q
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if gV != 0 {
		goto q
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if c9 == 0 {
		bO = c9
		aa = P
		ab = B
		ac = X
		aZ = A + 16
		goto g
	}
q:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	da = 0
	Q = da
	aS = base.B2i32(gW&1 == da)
	goto at
au:
	if aS != 0 {
		R = Q
		aW = P
		aX = B
		aY = aS
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	gY = base.B2i32(aT == 0)
	if aT == 0 {
		R = Q
		aW = aT
		aX = B
		aY = gY
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = aT
	aU = gZ
	Z = d + 28
	goto av
aw:
	m.StepsLeft = b - 1
	g1 = Fn9322(m, Y, aU, Z)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		n = O
		o = I
		p = A
		q = Q
		r = Y
		s = aU
		t = Z
		u = k
		v = l
		w = 6
		goto a
	}
	aV = g1
	goto ax
ay:
	db = base.B2i32(aV == 0)
	if aV == 0 {
		R = Q
		aW = Y
		aX = db
		aY = Z
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dc = g4
	dd = db
	goto az
aA:
	dg = aX
	dh = A
	goto aD
aB:
	df = R
	goto aC
aE:
	di = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	ad = di
	a0 = base.B2i32(di == 0)
	goto aF
aG:
	if a0 != 0 {
		bP = a0
		goto aK
	}
	a1 = d + 16
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn9930(m, ad, 2546, a1)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		n = O
		o = I
		p = ad
		q = a1
		r = aa
		s = ab
		t = ac
		u = k
		v = l
		w = 7
		goto a
	}
	goto aJ
aL:
	dj = I + 4
	bQ = O - 1
	if bQ != 0 {
		O = bQ
		I = dj
		cV = ad
		cW = bP
		bH = aa
		aN = ab
		X = ac
		goto al
	}
	dk = bQ
	dl = dj
	goto aM
aN:
	m.G0 = d + 32
	m.StepsLeft = b
	return ag
aP:
	hd = m.G1
	if hd == 2 {
		goto b0
	}
	a3 = a2
	b0 = 1
	b1 = -1
b1:
	hl = m.G1
	if hl == 2 {
		goto b2
	}
	b2 = 0
b3:
	hs = m.G1
	dm = 0
	if base.B2i32(hs == dm)|base.B2i32(b2 == dm) != 0 {
		goto b4
	}
	b3 = a3
b5:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(b2 == 1) != 0 {
		goto b6
	}
b7:
	hx = m.G1
	if hx == 0 {
		goto b8
	}
b9:
	hH = m.G1
	if hH == 1 {
		n = a2
		o = bR
		p = bS
		q = bT
		r = bU
		s = bV
		t = bW
		u = bX
		v = bY
		w = 8
		goto a
	}
	goto aQ
b0:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bZ)))
	hj = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	a3 = hi
	b0 = hj
	b1 = hk
	goto b1
r:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dp
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = do
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b1
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	goto b9
b2:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	b2 = hr
	goto b3
b4:
	m.StepsLeft = b - 1
	ht = Fn10738(m, a3, b0, b1)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		do = a3
		dp = 0
		goto r
	}
	b3 = ht
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5150(m, b3)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hw = m.G1
	if hw == dn {
		do = b3
		dp = dn
		goto r
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dq = 0
	hK = m.G1
	if hK == 2 {
		goto ca
	}
	af = ae
	b6 = 3
	dr = dq
cb:
	hS = m.G1
	if hS == 2 {
		goto cc
	}
	b7 = dq
cd:
	hZ = m.G1
	h0 = m.G1
	if h0 != 0 {
		goto ce
	}
	bc = base.B2i32(af != 10)
cf:
	if bc != 0 {
		goto cg
	}
	ds = 1
ch:
	if ds != 0 {
		goto ci
	}
cj:
	h4 = m.G1
	if h4 == 0 {
		goto ck
	}
	b8 = bc
cl:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(b7 == 1) != 0 {
		goto cm
	}
cn:
	h8 = m.G1
	if h8 == 0 {
		goto co
	}
cp:
	ij = m.G1
	if ij == 1 {
		n = a4
		o = a5
		p = ae
		q = a6
		r = a7
		s = a8
		t = a9
		u = ba
		v = bb
		w = 9
		goto a
	}
	goto aT
ca:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 12
	hO = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(b5)))
	hQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	af = hP
	b6 = hQ
	dr = hR
	goto cb
s:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = dx
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = af
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = dw
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 12
	goto cp
cc:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	b7 = hY
	goto cd
ce:
	bc = dr
	goto cf
cg:
	ds = hZ
	goto ch
ci:
	h1 = m.G1
	dt = 0
	if base.B2i32(h1 == dt)|base.B2i32(b7 == dt) != 0 {
		goto cq
	}
cr:
	h3 = m.G1
	if h3 == 0 {
		goto cs
	}
	goto cj
cq:
	du = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, du)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		dw = bc
		dx = du
		goto s
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	h5 = Fn5023(m, af)
	a = m.M
	b = m.StepsLeft
	b8 = h5
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5022(m, af, b8, b6)
	a = m.M
	b = m.StepsLeft
	dv = 1
	h7 = m.G1
	if h7 == dv {
		dw = b8
		dx = dv
		goto s
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cS, cT, cU, cV, cW, o, cX, cY, cZ, c0, c1, c2, c3, e, f int32
	var h, j, bh, q, bi, c4, c5, c6, c7, c8, c9, da, r, db, dc, bj int32
	var bk, dd, R, A, de, bl, df, ay, bm, dg, B, az, S, dh, bn, di int32
	var bo, dj, dk, aA, dl, T, dm, bp, dn, do, bq, dp, U, dq, br, k int32
	var V, dr, bs, bt, bu, bv, bw, s, l, ds, bx, dt, W, du, dv, dw int32
	var dx, dy, aB, dz, dA, dB, C, by, bz, dC, dD, dE, dF, dG, dH, dI int32
	var X, dJ, dK, bA, dL, t, aC, dM, dN, dO, dP, dQ, dR, dS, dT, bB int32
	var bC, Y, bD, dU, Z, dV, bE, dW, dX, bF, dY, D, dZ, bG, d0, d1 int32
	var d2, d3, aD, aE, d4, d5, d6, d7, d8, d9, aF, ea, eb, ec, ed, ee int32
	var aG, aa, ef, ab, eg, eh, ei, ej, ek, ac, el, em, en, eo, E, ad int32
	var bH, bI, ep, eq, er, es, et, eu, ev, ae, ew, ex, bJ, ey, ez, aH int32
	var u, v, eA, eB, eC, eD, bK, eE, af, eF, bL, eG, eH, aI, eI, F int32
	var eJ, bM, eK, eL, eM, G, eN, aJ, aK, eO, eP, eQ, eR, eS, eT, ag int32
	var eU, eV, eW, bN, eX, aL, eY, bO, bP, eZ, aM, aN, bQ, aO, aP, e0 int32
	var aQ, e1, bR, aR, aS, e2, e3, e4, e5, e6, e7, bS, e8, e9, aT, ah int32
	var fa, fb, fc, fd, fe, ff, fg, bT, fh, fi, bU, fj, bV, fk, fl, fm int32
	var fn, fo, fp, fq, fr, bW, fs, ft, fu, fv, fw, d, ai, bX, aU, bY int32
	var fx, aj, w, x, bZ, fy, b0, fz, b1, ak, b2, b3, aV, b4, aW, al int32
	var b5, b6, aX, fA, b7, b8, fB, b9, fC, ca, am, cb, cc, aY, cd, aZ int32
	var an, ce, cf, a0, cg, ao, ch, ci, a1, cj, a2, ap, ck, cl, a3, cm int32
	var aq, a4, a5, a6, ar, fD, cn, c, g, n, fE, co, cp, cq, cr, y int32
	var cs, z, H, ct, cu, as, cv, cw, a7, cx, a8, at, cy, cz, a9, fF int32
	var cA, cB, fG, cC, fH, cD, au, cE, cF, ba, cG, bb, av, cH, cI, bc int32
	var cJ, cK, aw, cL, cM, bd, cN, be, ax, cO, cP, bf, fI, cQ, bg, fJ int32
	var cR, fK, i, fL, I, J, K, L, N, O, P, fM, fN, fO, fP, fQ int32
	var fR, p, fS, fT, fU int32
	Q = 0
	cS = m.G1
	if cS == 2 {
		goto s
	}
	e = l0
	f = l1
	h = l2
	j = l3
	bh = Q
	q = Q
	bi = Q
t:
	c4 = m.G1
	if c4 == 2 {
		goto u
	}
	r = Q
v:
	db = m.G1
	if db == 0 {
		goto w
	}
	R = bh
	A = bi
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	S = R
z:
	dh = m.G1
	if f != 0 {
		goto A
	}
	bn = 1
B:
	if bn != 0 {
		goto C
	}
	T = S
D:
	dm = m.G1
	if h != 0 {
		goto E
	}
	bp = 1
F:
	if bp != 0 {
		goto G
	}
	k = h
	V = T
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	s = j
	l = q
J:
	ds = m.G1
	if s != 0 {
		goto K
	}
	bx = 1
L:
	if bx != 0 {
		goto M
	}
	bO = s
	bP = V
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aN = k
	bQ = bO
	aO = bP
	aP = l
P:
	e0 = m.G1
	if e0 == 0 {
		goto Q
	}
	aR = e
	aS = f
R:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(r == 4) != 0 {
		goto S
	}
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	d = aR
	ai = aS
	bX = aN
	aU = aO
	bY = aP
V:
	fx = m.G1
	if fx == 0 {
		goto W
	}
	aq = d
	a4 = ai
	a5 = bX
	a6 = aU
	ar = bY
j:
	fD = m.G1
	if fD == 0 {
		goto X
	}
	c = aq
	g = a6
	n = ar
e:
	fE = m.G1
	if fE == 0 {
		goto Y
	}
Z:
	i = g
a:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 28
	cW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = cX
	f = c3
	h = cY
	j = cZ
	bh = c0
	q = c1
	bi = c2
	goto t
c:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = P
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = A
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 28
	m.StepsLeft = b
	return 0
u:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	r = da
	goto v
w:
	dc = m.G0
	bj = 16
	bk = dc - bj
	m.G0 = bk
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(e+bj))))
	R = base.B2i32(dd&72 != 64)
	A = bk
	goto x
y:
	if R != 0 {
		az = R
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, _consts[58]))
	df = base.B2i32(bl == 0)
	if bl == 0 {
		az = df
		goto k
	}
	ay = 0
	bm = *(*int32)(unsafe.Add(a, _consts[59]))
	if bm == ay {
		B = ay
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bm+168)))
	if dg != 0 {
		B = ay
		goto l
	}
	B = 1
l:
	if B != 0 {
		aN = h
		bQ = j
		aO = B
		aP = q
		goto P
	}
	az = B
k:
	S = az
	goto z
A:
	bn = dh
	goto B
C:
	di = m.G1
	bo = 0
	if base.B2i32(di == bo)|base.B2i32(r == bo) != 0 {
		goto ab
	}
	aA = S
ac:
	dl = m.G1
	if dl == 0 {
		i = aA
		goto a
	}
	T = aA
	goto D
ab:
	m.StepsLeft = b - 1
	dj = Fn5641(m, e, h, j)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		I = e
		J = f
		K = h
		L = j
		N = S
		O = q
		P = 0
		goto c
	}
	aA = dj
	goto ac
E:
	bp = dm
	goto F
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	U = T
ae:
	dq = m.G1
	if dq != 0 {
		goto af
	}
	if U != 0 {
		d = e
		ai = f
		bX = h
		aU = U
		bY = q
		goto V
	}
	br = 1
ag:
	k = br
	V = U
	goto H
ad:
	m.StepsLeft = b - 1
	do = Fn5641(m, e, 0, j)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dp = m.G1
	if dp == bq {
		I = e
		J = f
		K = h
		L = j
		N = T
		O = q
		P = bq
		goto c
	}
	U = do
	goto ae
af:
	br = h
	goto ag
I:
	if f == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f-4)))
	bt = bs & 3
	if bt == 1 {
		goto m
	}
	bu = -8
	if bt != 0 {
		goto ah
	}
	bv = bu
ai:
	bw = bs&bu + bv
aj:
	s = base.B2i32(j == 0)
	l = bw
	goto J
m:
	bw = 0
	goto aj
ah:
	bv = -4
	goto ai
K:
	bx = ds
	goto L
M:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(r == 2) != 0 {
		goto ak
	}
al:
	ee = m.G1
	if ee == 0 {
		goto am
	}
	aa = V
an:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(r == 3) != 0 {
		goto ao
	}
	aL = s
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
	bO = aL
	bP = aa
	goto N
ak:
	W = 0
	du = m.G1
	if du == 2 {
		goto ar
	}
	C = e
	by = W
	bz = W
as:
	dC = m.G1
	if dC == 2 {
		goto at
	}
	X = W
au:
	dJ = m.G1
	if dJ == 0 {
		goto av
	}
	t = by
	aC = bz
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	Y = aC
	bD = W
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	Z = C
aA:
	dV = m.G1
	bE = 0
	if base.B2i32(dV == bE)|base.B2i32(X == bE) != 0 {
		goto aB
	}
	bF = Z
aC:
	dY = m.G1
	if dY == 0 {
		goto b
	}
	D = bF
aD:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
aF:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(X == 2) != 0 {
		goto aG
	}
b:
	d3 = m.G1
	if d3 == 0 {
		goto aH
	}
n:
	ed = m.G1
	if ed == 1 {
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
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	dA = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	C = dz
	by = dB
	bz = dA
	goto as
f:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aE
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = t
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto n
at:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	X = dI
	goto au
av:
	dK = m.G0
	bA = dK - 16
	m.G0 = bA
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	t = bA
	aC = base.B2i32(dL != 1)
	goto aw
ax:
	if aC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dN = Fn10212(m)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, _consts[61]))
	dP = *(*int32)(unsafe.Add(a, _consts[62]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+608)))
	if dQ != 0 {
		goto b
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if dR&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dS = Fn10212(m)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dT = Fn10104(m)
	a = m.M
	b = m.StepsLeft
	bB = 9
	if dO&bB == bB {
		goto aI
	}
	bC = 45568
aJ:
	Y = bC
	bD = dT
	goto ay
aI:
	bC = 111104
	goto aJ
az:
	if bD != 0 {
		D = C
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	Z = t + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	dW = Fn10103(m, 2785, Z)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aD = Z
		aE = 0
		goto f
	}
	bF = dW
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn5588(m, D)
	a = m.M
	b = m.StepsLeft
	bG = 1
	d0 = m.G1
	if d0 == bG {
		aD = D
		aE = bG
		goto f
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5667(m, D, Y)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aD = D
		aE = 2
		goto f
	}
	goto b
aH:
	m.G0 = t + 16
	goto n
am:
	m.StepsLeft = b - 1
	aG = Fn12633(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		c = e
		g = aG
		n = l
		goto e
	}
	aa = aG
	goto an
ao:
	ab = 0
	eg = m.G1
	if eg == 2 {
		goto aK
	}
	E = e
	ad = 107008
	bH = ab
	bI = ab
aL:
	ep = m.G1
	if ep == 2 {
		goto aM
	}
	ae = ab
aN:
	ew = m.G1
	if ew == 0 {
		goto aO
	}
	aH = ab
	u = bH
	v = bI
aP:
	eA = m.G1
	if eA == 0 {
		goto aQ
	}
	bK = aH
aR:
	eE = m.G1
	if eE == 0 {
		goto aS
	}
	af = E
aT:
	eF = m.G1
	bL = 0
	if base.B2i32(eF == bL)|base.B2i32(ae == bL) != 0 {
		goto aU
	}
	aI = af
aV:
	eI = m.G1
	if eI == 0 {
		goto aW
	}
	F = aI
aX:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ae == 1) != 0 {
		goto aY
	}
aZ:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ae == 2) != 0 {
		goto a0
	}
a1:
	G = u
d:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eX = m.G1
	if eX == 1 {
		I = e
		J = f
		K = k
		L = s
		N = aa
		O = l
		P = 3
		goto c
	}
	aL = bN
	goto ap
aK:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ac)))
	em = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = el
	ad = em
	bH = eo
	bI = en
	goto aL
g:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aK
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = u
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	bN = 0
	goto o
aM:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ae = ev
	goto aN
aO:
	ex = m.G0
	bJ = ex - 16
	m.G0 = bJ
	ey = *(*int32)(unsafe.Add(a, _consts[62]))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+608)))
	aH = ez
	u = 1
	v = bJ
	goto aP
aQ:
	if aH != 0 {
		G = u
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if eB&8 != 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	eC = Fn10212(m)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	eD = Fn10104(m)
	a = m.M
	b = m.StepsLeft
	bK = eD
	goto aR
aS:
	if bK != 0 {
		F = E
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	af = v + 8
	goto aT
aU:
	m.StepsLeft = b - 1
	eG = Fn10103(m, 2785, af)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aJ = af
		aK = 0
		goto g
	}
	aI = eG
	goto aV
aW:
	G = base.B2i32(aI != 0)
	goto d
aY:
	m.StepsLeft = b - 1
	Fn5588(m, F)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eK = m.G1
	if eK == bM {
		aJ = F
		aK = bM
		goto g
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5667(m, F, ad)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aJ = F
		aK = 2
		goto g
	}
	goto a1
a2:
	m.G0 = v + 16
	bN = G
	goto o
aq:
	if aL != 0 {
		aq = e
		a4 = f
		a5 = k
		a6 = aa
		ar = l
		goto j
	}
	i = 0
	goto a
O:
	m.StepsLeft = b - 1
	aM = Fn12633(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		aq = e
		a4 = f
		a5 = k
		a6 = aM
		ar = l
		goto j
	}
	c = e
	g = aM
	n = l
	goto e
Q:
	aQ = e + 16
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	bR = e1&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(A))) = 25297505
	aR = aQ
	aS = bR
	goto R
S:
	e3 = m.G1
	if e3 == 2 {
		goto a3
	}
	aT = 25327249
	ah = A
a4:
	fa = m.G1
	if fa == 2 {
		goto a5
	}
	bT = 0
a6:
	fh = m.G1
	if fh == 0 {
		goto a7
	}
a8:
	fj = m.G1
	bV = 0
	if base.B2i32(fj == bV)|base.B2i32(bT == bV) != 0 {
		goto a9
	}
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
bc:
	fv = m.G1
	if fv == 1 {
		I = aR
		J = aS
		K = aN
		L = bQ
		N = aO
		O = aP
		P = 4
		goto c
	}
	goto T
a3:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aT = e8
	ah = e9
	goto a4
bd:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aT
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ah
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	goto bc
a5:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bT = fg
	goto a6
a7:
	fi = m.G0
	bU = fi - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ah
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5007(m, aT, ah)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bd
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	aj = Fn12637(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12630(m, ai)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(aj) <= 8191 {
		goto be
	}
	if w == 0 {
		goto h
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = b8
	if b8 < w {
		goto bf
	}
	ca = 0 - w
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = am - ca
	if uint32(cb) <= uint32(am) {
		goto bh
	}
	cc = 0
bi:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if am == aY {
		goto bj
	}
	cd = aY
bk:
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if am != aY {
		goto bg
	}
	aZ = d + 4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ce = an - ca
	if uint32(ce) <= uint32(an) {
		goto bm
	}
	cf = 0
bn:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if an == a0 {
		goto bo
	}
	cg = a0
bp:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cg
	if an != a0 {
		goto bl
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = ao - aj
	if uint32(ch) <= uint32(ao) {
		goto bq
	}
	ci = 0
br:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == a1 {
		goto bs
	}
	cj = a1
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if ao != a1 {
		goto h
	}
	a2 = d + 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(a2)))
	ck = ap - aj
	if uint32(ck) <= uint32(ap) {
		goto bv
	}
	cl = 0
bw:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ap == a3 {
		goto bx
	}
	cm = a3
by:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cm
	if ap != a3 {
		goto bu
	}
i:
	i = aU
	goto a
be:
	x = w - aj
	*(*int32)(unsafe.Add(a, _consts[63])) = x
	if 4294950912 < uint32(x+-8192) {
		goto i
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = bZ
	if bZ < x {
		goto bz
	}
	b1 = 0 - x
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = ak - b1
	if uint32(b2) <= uint32(ak) {
		goto bB
	}
	b3 = 0
bC:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == aV {
		goto bD
	}
	b4 = aV
bE:
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if ak != aV {
		goto bA
	}
	aW = d + 4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(aW)))
	b5 = al - b1
	if uint32(b5) <= uint32(al) {
		goto bG
	}
	b6 = 0
bH:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	fA = base.B2i32(al == aX)
	if al == aX {
		goto bI
	}
	b7 = aX
bJ:
	*(*int32)(unsafe.Add(a, uint32(aW))) = b7
	if fA == 0 {
		goto bF
	}
	goto i
bz:
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fy + x
	b0 = d + 4
	fz = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = fz + x
	goto i
bB:
	b3 = b2
	goto bC
bD:
	b4 = b3
	goto bE
bG:
	b6 = b5
	goto bH
bI:
	b7 = b6
	goto bJ
bf:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + w
	b9 = d + 4
	fC = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = fC + w
	goto h
bh:
	cc = cb
	goto bi
bj:
	cd = cc
	goto bk
bm:
	cf = ce
	goto bn
bo:
	cg = cf
	goto bp
bq:
	ci = ch
	goto br
bs:
	cj = ci
	goto bt
bv:
	cl = ck
	goto bw
bx:
	cm = cl
	goto by
X:
	m.StepsLeft = b - 1
	cn = Fn12633(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		c = aq
		g = cn
		n = ar
		goto e
	}
	i = 0
	goto a
Y:
	if g == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(g-4)))
	cp = co & 3
	if cp == 1 {
		goto p
	}
	cq = -8
	if cp != 0 {
		goto bK
	}
	cr = cq
bL:
	y = co&cq + cr
bM:
	cs = y - n
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(n|y) <= 8191 {
		goto bN
	}
	if z == 0 {
		goto q
	}
	cB = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = cB
	if cB < z {
		goto bO
	}
	cD = 0 - z
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = au - cD
	if uint32(cE) <= uint32(au) {
		goto bQ
	}
	cF = 0
bR:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba == au {
		goto bS
	}
	cG = ba
bT:
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if au != ba {
		goto bP
	}
	bb = c + 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bb)))
	cH = av - cD
	if uint32(cH) <= uint32(av) {
		goto bV
	}
	cI = 0
bW:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if av == bc {
		goto bX
	}
	cJ = bc
bY:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cJ
	if av != bc {
		goto bU
	}
q:
	if uint32(n) < uint32(y) {
		bg = cs
		goto r
	}
	if n == y {
		i = g
		goto a
	}
	cK = n - y
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = aw - cK
	if uint32(cL) <= uint32(aw) {
		goto b0
	}
	cM = 0
b1:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd == aw {
		goto b2
	}
	cN = bd
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if aw != bd {
		goto bZ
	}
	be = c + 4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(be)))
	cO = ax - cK
	if uint32(cO) <= uint32(ax) {
		goto b5
	}
	cP = 0
b6:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	fI = base.B2i32(bf == ax)
	if bf == ax {
		goto b7
	}
	cQ = bf
b8:
	*(*int32)(unsafe.Add(a, uint32(be))) = cQ
	if fI == 0 {
		goto b4
	}
	i = g
	goto a
p:
	y = 0
	goto bM
bK:
	cr = -4
	goto bL
r:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + fJ
	cR = c + 4
	fK = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bg + fK
	goto Z
bN:
	H = z + cs
	*(*int32)(unsafe.Add(a, _consts[63])) = H
	if 4294950912 < uint32(H+-8192) {
		i = g
		goto a
	}
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = ct
	if ct < H {
		bg = H
		goto r
	}
	cu = 0 - H
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = as - cu
	if uint32(cv) <= uint32(as) {
		goto ca
	}
	cw = 0
cb:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 == as {
		goto cc
	}
	cx = a7
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if as != a7 {
		goto b9
	}
	a8 = c + 4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(a8)))
	cy = at - cu
	if uint32(cy) <= uint32(at) {
		goto cf
	}
	cz = 0
cg:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	fF = base.B2i32(a9 == at)
	if a9 == at {
		goto ch
	}
	cA = a9
ci:
	*(*int32)(unsafe.Add(a, uint32(a8))) = cA
	if fF == 0 {
		goto ce
	}
	i = g
	goto a
ca:
	cw = cv
	goto cb
cc:
	cx = cw
	goto cd
cf:
	cz = cy
	goto cg
ch:
	cA = cz
	goto ci
bO:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fG + z
	cC = c + 4
	fH = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = fH + z
	goto q
bQ:
	cF = cE
	goto bR
bS:
	cG = cF
	goto bT
bV:
	cI = cH
	goto bW
bX:
	cJ = cI
	goto bY
b0:
	cM = cL
	goto b1
b2:
	cN = cM
	goto b3
b5:
	cP = cO
	goto b6
b7:
	cQ = cP
	goto b8
aa:
	m.G0 = A + 16
	m.StepsLeft = b
	return i
}
func Fn5834(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ca, cb, cc, cd, ce, t, cf, cg, ch, ci, cj, ck, cl, h, aW int32
	var aX, i, d, e, f, cm, cn, co, cp, cq, cr, cs, g, ct, cu, u int32
	var cv, j, c, cw, D, E, cx, aY, cy, cz, cA, cB, cC, F, cD, cE int32
	var cF, cG, G, ai, aj, ak, cH, cI, cJ, cK, cL, cM, cN, cO, aZ, a0 int32
	var cP, cQ, a1, cR, cS, cT, cU, cV, cW, cX, H, cY, cZ, c0, a2, c1 int32
	var a3, c2, a4, al, c3, I, c4, J, c5, c6, c7, c8, c9, am, da, db int32
	var dc, an, a5, a6, dd, de, df, dg, dh, di, dj, a7, dk, dl, a8, a9 int32
	var ao, w, ba, dm, ap, dn, bb, do, dp, dq, dr, ds, dt, du, dv, aq int32
	var dw, dx, dy, bc, dz, dA, bd, be, dB, bf, y, K, dC, L, bg, dD int32
	var x, N, dE, ar, dF, z, O, P, dG, dH, bh, dI, dJ, dK, dL, bi int32
	var dM, bj, bk, bl, bm, dN, Q, R, A, dO, B, dP, dQ, dR, bn, dS int32
	var S, dT, dU, bo, dV, dW, as, bp, T, dX, at, bq, dY, U, au, br int32
	var dZ, C, av, d0, d1, bs, d2, d3, d4, d5, bt, d6, bu, bv, aw, ax int32
	var d7, V, d8, bw, d9, ea, eb, ec, ed, ay, ee, ef, eg, az, aA, bx int32
	var eh, ei, ej, ek, el, em, en, by, eo, bz, aB, ep, bA, eq, er, es int32
	var et, eu, ev, ew, aC, ex, ey, ez, eA, eB, W, aD, aE, eC, eD, eE int32
	var eF, eG, eH, eI, bB, eJ, eK, aF, X, eL, eM, eN, eO, eP, eQ, eR int32
	var bC, eS, eT, bD, eU, bE, eV, eW, eX, eY, eZ, e0, e1, e2, bF, e3 int32
	var e4, e5, e6, e7, bG, aG, aH, e8, Y, Z, e9, fa, fb, fc, fd, fe int32
	var aa, ff, fg, fh, fi, ab, aI, aJ, aK, fj, fk, fl, fm, fn, fo, fp int32
	var fq, bH, bI, fr, fs, bJ, ft, fu, fv, fw, fx, fy, fz, ac, fA, fB int32
	var fC, bK, fD, bL, fE, aL, bM, bN, fF, fG, bO, bP, bQ, aM, fH, aN int32
	var bR, bS, bT, fI, aO, bU, bV, aP, fJ, bW, bX, ad, aQ, bY, bZ, b0 int32
	var fK, fL, fM, b1, fN, fO, aR, ae, af, fP, fQ, fR, fS, aS, b2, fT int32
	var fU, aT, b3, aU, b4, fV, ag, fW, ah, fX, fY, b5, fZ, f0, f1, f2 int32
	var b6, f3, b7, f4, b8, b9, f5, f6, f7, f8, k, l, n, o, p, q int32
	var r, f9, ga, gb, gc, gd, ge, v, gf, gg, gh int32
	var aV int64
	_ = fQ
	s = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	h = l0
	aW = s
	aX = s
	i = s
	d = s
	e = s
	f = s
m:
	cm = m.G1
	if cm == 2 {
		goto n
	}
	g = s
o:
	ct = m.G1
	if ct == 0 {
		goto p
	}
	j = aW
	c = aX
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	D = h
	E = j
s:
	cx = m.G1
	aY = 0
	if base.B2i32(cx == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	a3 = D
u:
	c2 = m.G1
	if c2 == 0 {
		goto b
	}
	a4 = a3
	al = E
v:
	c3 = m.G1
	if c3 != 0 {
		goto w
	}
	I = c + 12
x:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	dA = m.G1
	if dA == 0 {
		goto b
	}
	bd = I
	be = al
A:
	dB = m.G1
	if dB == 0 {
		goto B
	}
	Q = bd
	R = be
	A = i
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	B = Q
E:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	dR = m.G1
	if dR == 0 {
		bo = B
		goto H
	}
	bn = B
I:
	dS = m.G1
	if dS != 0 {
		goto J
	}
	S = c + 12
K:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bo = S
H:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	bv = bo
	aw = R
	ax = A
O:
	d7 = m.G1
	if d7 != 0 {
		goto P
	}
	V = c + 12
Q:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	eB = m.G1
	if eB == 0 {
		goto b
	}
	W = V
	aD = aw
	aE = ax
T:
	eC = m.G1
	if eC == 0 {
		goto U
	}
V:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	e7 = m.G1
	if e7 == 0 {
		goto Y
	}
	bG = W
	aG = aD
	aH = aE
Z:
	e8 = m.G1
	if e8 == 0 {
		goto aa
	}
	Y = bG
	Z = aG
ab:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	bL = Y
ad:
	fE = m.G1
	if fE == 0 {
		goto b
	}
	aL = bL
	bM = Z
	bN = aH
ae:
	fF = m.G1
	if fF != 0 {
		goto af
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL+328)))
	bO = fG
ag:
	bP = bM
	bQ = bN
	aM = bO
ah:
	fH = m.G1
	if fH == 0 {
		goto ai
	}
	aO = aM
	bU = bP
	bV = bQ
	aP = d
aj:
	fJ = m.G1
	if fJ == 0 {
		goto ak
	}
	bW = aO
	bX = bU
al:
	ad = bW
	aQ = bX
	bY = bV
	bZ = e
	b0 = f
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto an
	}
	aR = bY
	ae = bZ
	af = b0
ao:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	fS = m.G1
	if fS == 0 {
		goto ar
	}
e:
	fU = m.G1
	if fU == 0 {
		goto as
	}
b:
	f8 = m.G1
	if f8 == 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 28
	ce = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h = cf
	aW = ck
	aX = cl
	i = cg
	d = ch
	e = ci
	f = cj
	goto m
a:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = r
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 28
	m.StepsLeft = b
	return
n:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	g = cs
	goto o
p:
	cu = m.G0
	u = cu - 48
	m.G0 = u
	cv = *(*int32)(unsafe.Add(a, _consts[62]))
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 2775
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 2776
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = aV
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = aV
	j = cv
	c = u
	goto q
r:
	switch h {
	case 0:
		bG = h
		aG = j
		aH = i
		goto Z
	case 1:
	case 2:
		a4 = h
		al = j
		goto v
	case 3:
		bd = h
		be = j
		goto A
	case 4:
		bv = h
		aw = j
		ax = i
		goto O
	default:
		W = h
		aD = j
		aE = i
		goto T
	}
	D = j + 668
	E = c + 12
	goto s
t:
	cy = m.G1
	if cy == 2 {
		goto av
	}
	G = D
	ai = 2777
	aj = 2778
	ak = E
aw:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto ax
	}
	aZ = 0
ay:
	if base.B2i32(cH == 0)|base.B2i32(aZ == 0) != 0 {
		goto az
	}
	a1 = G
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		k = D
		l = E
		n = i
		o = d
		p = e
		q = f
		r = 0
		goto a
	}
	a3 = a2
	goto u
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cD
	ai = cE
	aj = cF
	ak = cG
	goto aw
aC:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	a2 = 0
	goto f
ax:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aZ = cO
	goto ay
az:
	a0 = 1
	m.StepsLeft = b - 1
	cP = Fn9342(m, G, ai, aj, ak, a0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a0 {
		goto aC
	}
	a1 = cP
	goto aA
aB:
	a2 = a1
	goto f
w:
	I = a4
	goto x
y:
	J = 0
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	an = 2779
	a5 = J
	a6 = J
aE:
	dd = m.G1
	if dd == 2 {
		goto aF
	}
	a7 = J
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	ao = a5
	w = a6
	ba = J
aI:
	dm = m.G1
	if dm == 0 {
		goto aJ
	}
	ap = an
aK:
	dn = m.G1
	bb = 0
	if base.B2i32(dn == bb)|base.B2i32(a7 == bb) != 0 {
		goto aL
	}
g:
	dp = m.G1
	if dp == 0 {
		goto aM
	}
h:
	bc = 1
	dz = m.G1
	if dz == bc {
		k = I
		l = al
		n = i
		o = d
		p = e
		q = f
		r = bc
		goto a
	}
	goto z
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	db = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = da
	a5 = dc
	a6 = db
	goto aE
aN:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	goto h
aF:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	a7 = dj
	goto aG
aH:
	dl = m.G0
	a8 = dl - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[64]))
	ao = a9
	w = a8
	ba = base.B2i32(a9 == 0)
	goto aI
aJ:
	if ba != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	ap = w + 8
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn9393(m, ao, 4607, ap)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aN
	}
	goto g
aM:
	m.G0 = w + 16
	goto h
B:
	bf = *(*int32)(unsafe.Add(a, _consts[58]))
	if bf == 0 {
		goto aO
	}
	x = bf
	N = i
aP:
	dE = base.B2i32(x == 0)
	if x == 0 {
		z = x
		O = dE
		P = N
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	if ar != 0 {
		z = x
		O = ar
		P = N
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x+328)))
	bk = ar
	bl = N
	bm = dF
aQ:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	Q = base.B2i32(dN&128 == 0)
	R = bk
	A = bl
	goto C
c:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if dG == 1 {
		goto aR
	}
aS:
	if z == 0 {
		goto aT
	}
	bi = z + 328
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = dM
aV:
	bk = O
	bl = P
	bm = bj
	goto aQ
aO:
	y = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	K = 0
	dC = base.B2i32(y == K)
	if y == K {
		z = K
		O = y
		P = dC
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bg = base.B2i32(L == 0)
	if L == 0 {
		z = K
		O = L
		P = bg
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(L+12)))
	x = dD
	N = bg
	goto aP
aR:
	dH = *(*int32)(unsafe.Add(a, _consts[62]))
	bh = dH + 616
	dI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dI != 0 {
		bi = bh
		goto aU
	}
	goto aS
aT:
	dJ = *(*int32)(unsafe.Add(a, _consts[62]))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+32)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+328)))
	bj = dL
	goto aV
D:
	if Q != 0 {
		bn = Q
		goto I
	}
	B = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	Fn10616(m, 2813, B)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		k = B
		l = R
		n = A
		o = d
		p = e
		q = f
		r = 2
		goto a
	}
	goto G
J:
	S = bn
	goto K
L:
	m.StepsLeft = b - 1
	Fn10615(m, 2813, S)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		k = S
		l = R
		n = A
		o = d
		p = e
		q = f
		r = 3
		goto a
	}
	goto M
N:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dW == 0 {
		goto b
	}
	as = 0
	bp = *(*int32)(unsafe.Add(a, _consts[58]))
	if bp == as {
		goto aW
	}
	U = bp
	au = A
aX:
	if U != 0 {
		goto aY
	}
aZ:
	C = U
	av = au
i:
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if d0 == 1 {
		goto a0
	}
a1:
	if C == 0 {
		goto a2
	}
	bt = C + 328
a3:
	d6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = d6
a4:
	bP = C
	bQ = av
	aM = bu
	goto ah
aW:
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	dX = base.B2i32(T == 0)
	if T == 0 {
		C = as
		av = dX
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(T+28)))
	bq = base.B2i32(at == 0)
	if at == 0 {
		C = as
		av = bq
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(at+12)))
	U = dY
	au = bq
	goto aX
aY:
	br = *(*int32)(unsafe.Add(a, _consts[65]))
	dZ = base.B2i32(br == 0)
	if br == 0 {
		aL = U
		bM = dZ
		bN = au
		goto ae
	}
	goto aZ
a0:
	d1 = *(*int32)(unsafe.Add(a, _consts[62]))
	bs = d1 + 616
	d2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if d2 != 0 {
		bt = bs
		goto a3
	}
	goto a1
a2:
	d3 = *(*int32)(unsafe.Add(a, _consts[62]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+32)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+328)))
	bu = d5
	goto a4
P:
	V = bv
	goto Q
R:
	bw = 0
	d9 = m.G1
	if d9 == 2 {
		goto a5
	}
	az = 2780
	aA = V
	bx = bw
a6:
	eh = m.G1
	if eh == 2 {
		goto a7
	}
	by = bw
a8:
	eo = m.G1
	if eo == 0 {
		goto a9
	}
	aB = bx
ba:
	ep = m.G1
	bA = 0
	if base.B2i32(ep == bA)|base.B2i32(by == bA) != 0 {
		goto bb
	}
d:
	eA = m.G1
	if eA == 1 {
		k = V
		l = aw
		n = ax
		o = d
		p = e
		q = f
		r = 4
		goto a
	}
	goto S
a5:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ay)))
	ef = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = ee
	aA = ef
	bx = eg
	goto a6
bc:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 12
	goto d
a7:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	by = en
	goto a8
a9:
	bz = *(*int32)(unsafe.Add(a, _consts[67]))
	if bz == 0 {
		goto d
	}
	aB = bz
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn9393(m, aB, az, aA)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bc
	}
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	goto V
W:
	eE = m.G1
	if eE == 2 {
		goto bd
	}
	aF = 25295446
	X = c
be:
	eL = m.G1
	if eL == 2 {
		goto bf
	}
	bC = 0
bg:
	eS = m.G1
	if eS == 0 {
		goto bh
	}
bi:
	eU = m.G1
	bE = 0
	if base.B2i32(eU == bE)|base.B2i32(bC == bE) != 0 {
		goto bj
	}
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
bm:
	e6 = m.G1
	if e6 == 1 {
		k = W
		l = aD
		n = aE
		o = d
		p = e
		q = f
		r = 5
		goto a
	}
	goto X
bd:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aF = eJ
	X = eK
	goto be
bn:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aF
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = X
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	goto bm
bf:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bC = eR
	goto bg
bh:
	eT = m.G0
	bD = eT - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = X
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5007(m, aF, X)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bn
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Y = aG + 628
	Z = c + 12
	goto ab
ac:
	fa = m.G1
	if fa == 2 {
		goto bo
	}
	ab = Y
	aI = 2777
	aJ = 2778
	aK = Z
bp:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bq
	}
	bH = 0
br:
	if base.B2i32(fj == 0)|base.B2i32(bH == 0) != 0 {
		goto bs
	}
	bJ = ab
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fD = m.G1
	if fD == 1 {
		k = Y
		l = Z
		n = aH
		o = d
		p = e
		q = f
		r = 6
		goto a
	}
	bL = bK
	goto ad
bo:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aa)))
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ff
	aI = fg
	aJ = fh
	aK = fi
	goto bp
bv:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aK
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	bK = 0
	goto j
bq:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bH = fq
	goto br
bs:
	bI = 1
	m.StepsLeft = b - 1
	fr = Fn9342(m, ab, aI, aJ, aK, bI)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == bI {
		goto bv
	}
	bJ = fr
	goto bt
bu:
	bK = bJ
	goto j
af:
	bO = aL
	goto ag
ai:
	aN = aM + 16
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	bS = 8
	bT = bR | bS
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(bT)
	fI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = base.B2i32(fI == 0)
	bU = aN
	bV = bT
	aP = bR & bS
	goto aj
ak:
	if aO != 0 {
		goto e
	}
	bW = 4
	bX = 0
	goto al
an:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b1 = fM + ad
	fN = *(*int32)(unsafe.Add(a, uint32(b1-4)))
	fO = *(*int32)(unsafe.Add(a, uint32(b1)))
	aR = fO
	ae = fL
	af = fN
	goto ao
ap:
	m.StepsLeft = b - 1
	fQ = Fn9325(m, ae, af, aR)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		k = ad
		l = aQ
		n = aR
		o = aP
		p = ae
		q = af
		r = 7
		goto a
	}
	goto aq
ar:
	aS = aQ + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fT = base.B2i32(uint32(aS) < uint32(b2))
	if uint32(aS) < uint32(b2) {
		ad = ad + 8
		aQ = aS
		bY = fT
		bZ = ae
		b0 = af
		goto am
	}
	goto e
as:
	if aP == 0 {
		goto bw
	}
bx:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn12631(m, f7)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	aT = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b3 == aT {
		goto by
	}
	ag = b3
bz:
	if ag != 0 {
		goto bA
	}
bB:
	ah = ag
k:
	fX = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if fX == 1 {
		goto bC
	}
bD:
	if ah == 0 {
		goto bE
	}
	b6 = ah + 328
bF:
	f3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = f3
bG:
	b8 = b7
bH:
	b9 = b8 + 16
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	f6 = f5 & 65527
	*(*uint16)(unsafe.Add(a, uint32(b9))) = uint16(f6)
	goto bx
bI:
	f4 = *(*int32)(unsafe.Add(a, uint32(ag+328)))
	b8 = f4
	goto bH
by:
	aU = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aU
	if aU == 0 {
		ah = aT
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if b4 == 0 {
		ah = aT
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	ag = fV
	goto bz
bA:
	fW = *(*int32)(unsafe.Add(a, _consts[65]))
	if fW == 0 {
		goto bI
	}
	goto bB
bC:
	fY = *(*int32)(unsafe.Add(a, _consts[62]))
	b5 = fY + 616
	fZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if fZ != 0 {
		b6 = b5
		goto bF
	}
	goto bD
bE:
	f0 = *(*int32)(unsafe.Add(a, _consts[62]))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+32)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+328)))
	b7 = f2
	goto bG
at:
	m.G0 = c + 48
	goto au
}
func Fn6321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cL, cM, cN, cO, cP, s, cQ, cR, cS, cT, cU, cV, cW, cX, p int32
	var d, T, bk, bl, az, aA, aB, cY, cZ, c0, c1, c2, c3, c4, f, c5 int32
	var c6, bm, U, c, c7, bn, c8, c9, bo, aC, bp, da, db, V, H, I int32
	var W, dc, bq, dd, br, aD, de, df, dg, dh, di, bs, dj, dk, C, bt int32
	var dl, dm, dn, do, dp, dq, dr, aE, ds, bu, X, bv, dt, Y, du, bw int32
	var dv, dw, aF, dx, J, bx, dy, dz, aG, dA, dB, by, dC, bz, dD, bA int32
	var bB, bC, dE, dF, dG, dH, dI, dJ, bD, dK, dL, dM, aH, dN, Z, dO int32
	var aI, q, aa, dP, bE, ab, ac, bF, bG, bH, bI, K, ad, ae, af, ag int32
	var dQ, dR, dS, dT, dU, dV, aJ, dW, dX, dY, ah, aK, aL, dZ, d0, d1 int32
	var d2, d3, d4, d5, aM, d6, bJ, d7, d8, aN, d9, bK, ea, eb, bL, bM int32
	var ec, ed, ee, ef, eg, eh, aO, ei, ej, ek, bN, el, em, ai, aP, bO int32
	var aQ, e, en, eo, bP, aR, bQ, ep, eq, aj, er, es, aS, bR, et, bS int32
	var eu, ev, ak, bT, bU, ew, bV, al, aT, ex, aU, ey, ez, eA, eB, eC int32
	var D, eD, eE, eF, eG, eH, eI, am, aV, aW, aX, aY, bW, eJ, eK, eL int32
	var eM, eN, eO, eP, bX, eQ, eR, aZ, eS, bY, eT, eU, bZ, eV, eW, eX int32
	var eY, eZ, e0, e1, E, e2, e3, e4, b0, e5, a0, e6, r, b1, e7, b2 int32
	var b3, L, t, an, e8, a1, N, e9, b4, fa, fb, fc, fd, fe, ff, fg int32
	var u, fh, fi, fj, fk, fl, fm, fn, b5, fo, b6, fp, fq, fr, b7, fs int32
	var ft, b8, b9, fu, fv, fw, fx, fy, fz, ca, fA, fB, fC, fD, fE, cb int32
	var fF, ao, fG, cc, fH, cd, a2, fI, a3, ap, ce, fJ, aq, a4, a5, fK int32
	var a6, fL, fM, fN, fO, fP, cf, fQ, fR, ar, cg, fS, fT, fU, fV, fW int32
	var fX, fY, ch, fZ, ci, A, cj, f0, f1, f2, ck, f3, f4, a7, f5, cl int32
	var f6, f7, f8, f9, ga, gb, gc, cm, gd, ge, gf, cn, gg, co, gh, gi int32
	var cp, a8, v, g, gj, cq, cr, a9, gk, gl, gm, ba, gn, O, as, at int32
	var gp, cs, P, w, x, gq, au, gr, gs, gt, ct, cu, y, av, Q, gu int32
	var gv, R, gw, cv, gx, gy, gz, bb, gA, cw, gB, aw, gC, gD, gE, cx int32
	var gF, cy, cz, cA, cB, cC, S, gG, ax, gH, gI, gJ, bc, gK, gL, gM int32
	var gN, gO, F, gP, gQ, gR, gS, gT, gU, bd, be, bf, ay, cD, cE, gV int32
	var gW, gX, gY, gZ, g0, g1, cF, g2, g3, bg, cG, bh, bi, g4, cH, g5 int32
	var g6, cI, g7, g8, g9, ha, hb, hc, hd, G, he, hf, hg, cJ, hh, cK int32
	var bj, hi, h, i, j, k, l, n, o, hj, hk, hl, hm, hn, ho, z int32
	var hp, hq, hr int32
	B = 0
	cL = m.G1
	if cL == 2 {
		goto q
	}
	p = l0
	d = l1
	T = l2
	bk = B
	bl = B
	az = B
	aA = B
	aB = B
r:
	cY = m.G1
	if cY == 2 {
		goto s
	}
	f = B
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	U = bk
	c = bl
v:
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	V = U
	H = az
	I = aA
	W = aB
x:
	dc = m.G1
	if I != 0 {
		goto y
	}
	bq = 1
z:
	if bq == 0 {
		q = V
		aa = W
		goto e
	}
	dd = m.G1
	br = 0
	if base.B2i32(dd == br)|base.B2i32(f == br) != 0 {
		goto A
	}
	Z = W
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	q = V
	aa = Z
e:
	dP = m.G1
	if dP == 0 {
		goto D
	}
	bG = p
	bH = H
	bI = I
E:
	K = bG
	ad = q
	ae = bH
	af = bI
	ag = aa
f:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	ai = K
	aP = ad
	bO = ae
	aQ = af
	e = ag
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	aj = bO
K:
	er = m.G1
	if er == 0 {
		goto L
	}
	al = aP
	aT = aj
M:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
	a0 = al
O:
	e6 = m.G1
	if e6 == 0 {
		bj = a0
		goto g
	}
	r = a0
	b1 = aT
P:
	e7 = m.G1
	if e7 == 0 {
		goto Q
	}
	L = ai
	t = b1
	an = aQ
R:
	e8 = m.G1
	if e8 == 0 {
		goto S
	}
	N = an
T:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
	ao = L
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	cd = ao
	a2 = N
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	aq = cd
	a4 = t
	a5 = a2
Z:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	co = aq
ab:
	gh = m.G1
	if gh == 0 {
		goto ac
	}
	cp = a4
ad:
	a8 = co
	v = cp
	g = a5
h:
	gj = m.G1
	if gj == 0 {
		goto ae
	}
	a9 = a8
af:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
	ba = a9
ah:
	gn = m.G1
	if gn == 0 {
		P = ba
		w = v
		x = g
		goto b
	}
	O = ba
	as = v
	at = g
c:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	cs = O
aj:
	P = cs
	w = as
	x = at
b:
	gq = m.G1
	if gq == 0 {
		goto ak
	}
	au = P
al:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
an:
	gt = m.G1
	if gt == 0 {
		goto ao
	}
	y = au
	av = d
	Q = r
ap:
	gu = m.G1
	if gu == 0 {
		goto aq
	}
	R = av
ar:
	gw = m.G1
	if R != 0 {
		goto as
	}
	cv = 1
at:
	if cv != 0 {
		goto au
	}
	cw = R
av:
	gB = m.G1
	if gB != 0 {
		goto aw
	}
	aw = c + 28
ax:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
	cx = aw
az:
	gF = m.G1
	if gF == 0 {
		goto aA
	}
	cA = cx
	cB = Q
aB:
	cC = cA
	S = cB
aC:
	gG = m.G1
	if gG == 0 {
		goto aD
	}
	ax = cC
aE:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 9) != 0 {
		goto aF
	}
aG:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 10) != 0 {
		goto aH
	}
	cK = S
aI:
	bj = cK
g:
	hi = m.G1
	if hi == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 32
	cP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = cQ
	d = cX
	T = cR
	bk = cS
	bl = cT
	az = cU
	aA = cV
	aB = cW
	goto r
a:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = o
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 32
	m.StepsLeft = b
	return 0
s:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto t
u:
	c6 = m.G0
	bm = c6 - 32
	m.G0 = bm
	U = base.B2i32(p <= 0)
	c = bm
	goto v
w:
	if U != 0 {
		K = p
		ad = U
		ae = az
		af = aA
		ag = aB
		goto f
	}
	bn = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(p<<(uint(bn)%32)+d-4)))
	c9 = m.G0
	bo = 16
	aC = c9 - bo
	m.G0 = aC
	m.StepsLeft = b - 1
	bp = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bp
	da = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	db = Fn10718(m, da)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + bo
	V = p
	H = c8
	I = base.B2i32(db == 0)
	W = bn
	goto x
y:
	bq = dc
	goto z
A:
	aD = 0
	de = m.G1
	if de == 2 {
		goto aK
	}
	C = H
	bt = aD
aL:
	dl = m.G1
	if dl == 2 {
		goto aM
	}
	aE = aD
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	X = bt
	bv = aD
aP:
	dt = m.G1
	if dt == 0 {
		goto aQ
	}
	Y = X
aR:
	du = m.G1
	bw = 0
	if base.B2i32(du == bw)|base.B2i32(aE == bw) != 0 {
		goto aS
	}
	aF = C
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	J = aF
	bx = Y
aV:
	dy = m.G1
	if dy == 0 {
		goto aW
	}
	aG = bx
aX:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aE == 1) != 0 {
		goto aY
	}
	bz = J
aZ:
	dD = m.G1
	if dD == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		h = p
		i = d
		j = V
		k = H
		l = I
		n = W
		o = 0
		goto a
	}
	Z = aH
	goto B
aK:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	C = dj
	bt = dk
	goto aL
i:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bC
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	aH = 0
	goto d
aM:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aE = dr
	goto aN
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	X = bu
	bv = bu & 32768
	goto aP
aQ:
	if bv != 0 {
		J = C
		bx = X
		goto aV
	}
	Y = int32(uint32(X)>>16) & 15
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn5896(m, C, Y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bA = C
		bB = Y
		bC = 0
		goto i
	}
	aF = dv
	goto aT
aU:
	aH = aF
	goto d
aW:
	dz = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aG = dz
	goto aX
aY:
	m.StepsLeft = b - 1
	dB = Fn5896(m, J, aG)
	a = m.M
	b = m.StepsLeft
	by = 1
	dC = m.G1
	if dC == by {
		bA = J
		bB = aG
		bC = by
		goto i
	}
	bz = dB
	goto aZ
a0:
	aH = bz
	goto d
C:
	aI = p - 1
	if aI != 0 {
		q = aI
		aa = Z
		goto e
	}
	K = 0
	ad = aI
	ae = H
	af = I
	ag = Z
	goto f
D:
	bE = 1
	if uint32(bE) < uint32(q) {
		goto a1
	}
	ab = bE
a2:
	ac = base.B2i32(uint32(ab) < uint32(q))
	bF = base.B2i32(ab+ac == q)
	if ab+ac == q {
		ai = p
		aP = q
		bO = bF
		aQ = ac
		e = aa
		goto I
	}
	bG = q
	bH = bF
	bI = ac
	goto E
a1:
	ab = 2
	goto a2
F:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	ah = K
	aK = 1
	aL = 3
a4:
	dZ = m.G1
	if dZ == 2 {
		goto a5
	}
	aM = 0
a6:
	d6 = m.G1
	bJ = 0
	if base.B2i32(d6 == bJ)|base.B2i32(aM == bJ) != 0 {
		goto a7
	}
	aN = ah
a8:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aM == 1) != 0 {
		goto a9
	}
ba:
	eb = m.G1
	if eb == 0 {
		goto bb
	}
bc:
	bN = 1
	el = m.G1
	if el == bN {
		h = K
		i = d
		j = ad
		k = ae
		l = af
		n = ag
		o = bN
		goto a
	}
	goto G
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ah = dW
	aK = dX
	aL = dY
	goto a4
j:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bM
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	goto bc
a5:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aM = d5
	goto a6
a7:
	m.StepsLeft = b - 1
	d7 = Fn10738(m, ah, aK, aL)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bL = ah
		bM = 0
		goto j
	}
	aN = d7
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5150(m, aN)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ea = m.G1
	if ea == bK {
		bL = aN
		bM = bK
		goto j
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eo = m.G0
	bP = 16
	aR = eo - bP
	m.G0 = aR
	m.StepsLeft = b - 1
	bQ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bQ
	ep = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	m.StepsLeft = b - 1
	eq = Fn10719(m, ep)
	a = m.M
	b = m.StepsLeft
	m.G0 = aR + bP
	aj = base.B2i32(eq != 0)
	goto K
L:
	if aj != 0 {
		r = aP
		b1 = aj
		goto P
	}
	es = m.G0
	aS = es - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	bR = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bR
	et = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	m.StepsLeft = b - 1
	bS = Fn10743(m, et)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto bd
	}
	ak = 0
be:
	m.G0 = aS + 16
	bT = 0
	bU = base.B2i32(ak&1 == bT)
	if bU == bT {
		goto bf
	}
	m.StepsLeft = b - 1
	ew = Fn9892(m, ak)
	a = m.M
	b = m.StepsLeft
	bV = ew
bg:
	al = bV
	aT = bU
	goto M
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+32)))
	ak = ev
	goto be
bf:
	bV = ak<<8 | 14
	goto bg
N:
	aU = 0
	ey = m.G1
	if ey == 2 {
		goto bh
	}
	am = T
	aV = al
	aW = ai
	aX = d
	aY = aU
	bW = aU
bi:
	eJ = m.G1
	if eJ == 2 {
		goto bj
	}
	bX = aU
bk:
	eQ = m.G1
	if eQ == 0 {
		goto bl
	}
	aZ = bW
bm:
	eS = m.G1
	bY = 0
	if base.B2i32(eS == bY)|base.B2i32(bX == bY) != 0 {
		goto bn
	}
	bZ = am
bo:
	eV = m.G1
	if eV == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		h = ai
		i = d
		j = al
		k = aT
		l = aQ
		n = e
		o = 2
		goto a
	}
	a0 = b0
	goto O
bh:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 24
	eC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	eE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	am = eD
	aV = eE
	aW = eF
	aX = eG
	aY = eH
	bW = eI
	goto bi
bq:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aZ
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	b0 = 0
	goto k
bj:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bX = eP
	goto bk
bl:
	m.StepsLeft = b - 1
	eR = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	aZ = eR
	goto bm
bn:
	m.StepsLeft = b - 1
	eT = Fn4813(m, am, aV, aW, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bq
	}
	bZ = eT
	goto bo
bp:
	b0 = bZ
	goto k
Q:
	b2 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = 2
	L = b3
	t = b2
	an = base.B2i32(r != b3)
	goto R
S:
	if an != 0 {
		cd = L
		a2 = an
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a1 == 2 {
		O = L
		as = t
		at = a1
		goto c
	}
	N = a1
	goto T
U:
	b4 = 0
	fa = m.G1
	if fa == 2 {
		goto br
	}
	u = N
bs:
	fh = m.G1
	if fh == 2 {
		goto bt
	}
	b5 = b4
bu:
	fo = m.G1
	if fo != 0 {
		goto bv
	}
	b6 = base.B2i32(u == 0)
bw:
	fp = m.G1
	if fp == 0 {
		goto bx
	}
by:
	fr = m.G1
	b7 = 0
	if base.B2i32(fr == b7)|base.B2i32(b5 == b7) != 0 {
		goto bz
	}
	b8 = u
bA:
	b9 = b8
bB:
	fu = m.G1
	if fu == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fF = m.G1
	if fF == 1 {
		h = L
		i = d
		j = r
		k = t
		l = N
		n = e
		o = 3
		goto a
	}
	ao = cb
	goto V
br:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	u = fg
	goto bs
bD:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + ca
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = u
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + ca
	cb = 0
	goto l
bt:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	b5 = fn
	goto bu
bv:
	b6 = b4
	goto bw
bx:
	if b6 != 0 {
		goto m
	}
	if u&3 != 0 {
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if fq&31 == 5 {
		b9 = u
		goto bB
	}
m:
	goto by
bz:
	m.StepsLeft = b - 1
	fs = Fn7564(m, u, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bD
	}
	b8 = fs
	goto bA
bC:
	cb = b9
	goto l
W:
	if ao != 2 {
		O = ao
		as = t
		at = N
		goto c
	}
	cc = d + 4
	fH = *(*int32)(unsafe.Add(a, uint32(cc)))
	a8 = cc
	v = t
	g = fH
	goto h
Y:
	if uint32(r) < 3 {
		O = t
		as = t
		at = a2
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	ap = 2
	ce = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fJ = base.B2i32(a3 == ap)
	if a3 == ap {
		a8 = fJ
		v = ap
		g = ce
		goto h
	}
	aq = c + 16
	a4 = ap
	a5 = ce
	goto Z
aa:
	a6 = 0
	fL = m.G1
	if fL == 2 {
		goto bE
	}
	ar = aq
	cg = a6
bF:
	fS = m.G1
	if fS == 2 {
		goto bG
	}
	ch = a6
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	A = cg
	cj = a6
bJ:
	f0 = m.G1
	if f0 == 0 {
		goto bK
	}
bL:
	f2 = m.G1
	ck = 0
	if base.B2i32(f2 == ck)|base.B2i32(ch == ck) != 0 {
		goto bM
	}
	a7 = A
bN:
	f5 = m.G1
	if f5 == 0 {
		goto bO
	}
bP:
	cl = a7
bQ:
	f6 = m.G1
	if f6 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gg = m.G1
	if gg == 1 {
		h = aq
		i = d
		j = r
		k = a4
		l = a5
		n = e
		o = 4
		goto a
	}
	co = cn
	goto ab
bE:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	fR = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ar = fQ
	cg = fR
	goto bF
bS:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = A
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	cn = 0
	goto n
bG:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	ch = fY
	goto bH
bI:
	ci = *(*int32)(unsafe.Add(a, uint32(ar)))
	A = ci
	cj = base.B2i32(ci == 0)
	goto bJ
bK:
	if cj != 0 {
		goto o
	}
	if A&3 != 0 {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f1&31 == 5 {
		cl = A
		goto bQ
	}
o:
	goto bL
bM:
	m.StepsLeft = b - 1
	f3 = Fn7561(m, A, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bS
	}
	a7 = f3
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	goto bP
bR:
	cn = cl
	goto n
ac:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = gi
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if g == 2 {
		P = -1
		w = v
		x = g
		goto b
	}
	cq = 0
	cr = base.B2i32(g&1 == cq)
	if cr != cq {
		a9 = cr
		goto af
	}
	P = g >> 1
	w = v
	x = g
	goto b
ag:
	m.StepsLeft = b - 1
	gl = Fn7346(m, g)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = a9
		i = d
		j = r
		k = v
		l = g
		n = e
		o = 5
		goto a
	}
	ba = gl
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	cs = -1
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	au = c + 16
	goto al
am:
	m.StepsLeft = b - 1
	Fn6448(m, T, r, d, e, au)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = au
		i = d
		j = r
		k = w
		l = x
		n = e
		o = 6
		goto a
	}
	goto an
ao:
	ct = 2
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cu == ct {
		bj = ct
		goto g
	}
	y = cu
	av = base.B2i32(e == 2)
	Q = 0
	goto ap
aq:
	if av != 0 {
		cC = av
		S = Q
		goto aC
	}
	gv = *(*int32)(unsafe.Add(a, _consts[69]))
	R = gv
	goto ar
as:
	cv = gw
	goto at
au:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 7) != 0 {
		goto bT
	}
	bb = R
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cw = bb
	goto av
bT:
	m.StepsLeft = b - 1
	gy = Fn9884(m, 25222534, 5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		h = y
		i = R
		j = Q
		k = w
		l = x
		n = e
		o = 7
		goto a
	}
	bb = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[69])) = bb
	goto bW
aw:
	aw = cw
	goto ax
ay:
	m.StepsLeft = b - 1
	gD = Fn4395(m, e, 28502128, 0, -2, aw)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = y
		i = aw
		j = Q
		k = w
		l = x
		n = e
		o = 8
		goto a
	}
	cx = gD
	goto az
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cz = base.B2i32(cy != 10)
	cA = cz
	cB = cz & base.B2i32(cy&-3 != 0)
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	ax = c + 4
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn6449(m, ax, y)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		h = y
		i = ax
		j = S
		k = w
		l = x
		n = e
		o = 9
		goto a
	}
	goto aG
aH:
	bc = 0
	gK = m.G1
	if gK == 2 {
		goto bX
	}
	bd = 3217
	be = c
	bf = 3218
	ay = y
	cD = bc
	cE = bc
bY:
	gV = m.G1
	if gV == 2 {
		goto bZ
	}
	cF = bc
b0:
	g2 = m.G1
	if g2 == 0 {
		goto b1
	}
	bh = cD
	bi = cE
b2:
	g4 = m.G1
	cH = 0
	if base.B2i32(g4 == cH)|base.B2i32(cF == cH) != 0 {
		goto b3
	}
	cI = ay
b4:
	g7 = m.G1
	if g7 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		h = y
		i = ax
		j = S
		k = w
		l = x
		n = e
		o = 10
		goto a
	}
	cK = cJ
	goto aI
bX:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(F)))
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bd = gP
	be = gQ
	bf = gR
	ay = gS
	cD = gU
	cE = gT
	goto bY
b6:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bh
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	cJ = 0
	goto p
bZ:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cF = g1
	goto b0
b1:
	g3 = m.G0
	bg = g3 - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	cG = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cG
	bh = cG
	bi = bg
	goto b2
b3:
	m.StepsLeft = b - 1
	g5 = Fn5193(m, bh, bd, be, bf, ay)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto b6
	}
	cI = g5
	goto b4
b5:
	m.G0 = bi + 16
	cJ = cI
	goto p
aJ:
	m.G0 = c + 32
	m.StepsLeft = b
	return bj
}
func Fn6406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cE, cF, cG, cH, cI, g, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, t, u, K, aa, bq, br, aH, x, bs, ab, y, cU, cV, cW int32
	var cX, cY, cZ, c0, f, c1, c2, bt, bu, ac, h, ad, c3, c4, N, ae int32
	var bv, bw, af, aI, ag, aJ, A, c, ah, c5, ai, bx, aK, aL, aj, c6 int32
	var by, c7, c8, bz, ak, C, d, c9, al, da, aM, db, dc, dd, de, df int32
	var bA, dg, dh, am, bB, di, dj, dk, dl, dm, dn, do, bC, dp, bD, D int32
	var bE, dq, dr, ds, bF, dt, du, aN, dv, bG, dw, dx, dy, dz, dA, dB int32
	var dC, bH, dD, dE, dF, bI, bJ, dG, bK, dH, dI, an, dJ, dK, dL, bL int32
	var dM, bM, bN, aO, dN, dO, dP, aP, dQ, ao, dR, e, bO, bP, bQ, v int32
	var ap, dS, dT, bR, aQ, E, dU, bS, dV, dW, aR, bT, dX, bU, dY, dZ int32
	var bV, O, d0, d1, d2, d3, d4, d5, aq, d6, d7, d8, d9, ar, aS, aT int32
	var aU, ea, eb, ec, ed, ee, ef, eg, eh, bW, bX, ei, ej, bY, ek, el int32
	var em, en, eo, ep, eq, as, er, es, et, bZ, eu, aV, ev, aW, at, ew int32
	var ex, ey, b0, b1, i, ez, b2, au, L, eA, b3, eB, b4, av, eC, aX int32
	var eD, eE, eF, eG, eH, aY, eI, eJ, eK, aZ, z, b5, eL, eM, eN, eO int32
	var eP, eQ, eR, a0, eS, eT, a1, b6, aw, eU, eV, eW, b7, eX, eY, a2 int32
	var eZ, ax, e0, e1, b8, e2, b9, e3, ca, cb, e4, e5, e6, e7, e8, e9 int32
	var a3, fa, fb, fc, cc, fd, cd, fe, ay, ce, cf, cg, az, a4, F, G int32
	var ff, fg, a5, aA, ch, ci, cj, ck, a6, P, fh, a7, fi, fj, fk, fl int32
	var fm, a8, fn, fo, fp, Q, cl, cm, fq, fr, fs, ft, fu, fv, fw, cn int32
	var fx, co, fy, aB, aC, fz, cp, a9, fA, fB, H, fC, ba, cq, fD, cr int32
	var cs, fE, fF, fG, fH, fI, fJ, bb, fK, fL, fM, ct, fN, aD, fO, B int32
	var I, R, J, fP, fQ, cu, cv, bc, fR, fS, fT, fU, fV, cw, aE, S int32
	var T, U, fW, fX, fY, aF, fZ, cx, V, W, X, Y, Z, f0, f1, bd int32
	var be, bf, bg, bh, bi, bj, f2, cy, cz, f3, f4, f5, f6, f7, bk, f8 int32
	var f9, ga, aG, bl, bm, gb, gc, gd, ge, gf, gg, gh, bn, gi, cA, gj int32
	var gk, bo, gl, cB, gm, gn, cC, cD, gp, gq, gr, gs, gt, gu, bp, gv int32
	var gw, gx, gy, gz, j, k, l, n, o, p, q, r, gA, gB, gC, gD int32
	var gE, gF, s, gG, gH, gI int32
	w = 0
	cE = m.G1
	if cE == 2 {
		goto p
	}
	t = l0
	u = l1
	K = l2
	aa = w
	bq = w
	br = w
	aH = w
	x = w
	bs = w
	ab = w
	y = w
q:
	cU = m.G1
	if cU == 2 {
		goto r
	}
	f = w
s:
	c1 = m.G1
	if c1 == 0 {
		goto t
	}
	ac = bq
	h = br
	ad = bs
u:
	c3 = m.G1
	if c3 == 0 {
		goto v
	}
	ag = aa
	aJ = ac
	A = aH
	c = ad
	ah = ab
w:
	c5 = m.G1
	if c5 == 0 {
		goto x
	}
	aL = ag
	aj = aJ
y:
	c6 = m.G1
	by = 0
	if base.B2i32(c6 == by)|base.B2i32(f == by) != 0 {
		goto z
	}
	bz = ah
A:
	ak = aL
	C = aj
	d = bz
d:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	al = ak
C:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	bK = al
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	an = bK
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bL = an
I:
	dM = m.G1
	if dM == 0 {
		goto J
	}
	bN = bL
K:
	aO = bN
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	aP = aO
N:
	dQ = m.G1
	if dQ != 0 {
		goto O
	}
	ao = base.B2i32(aP == 0)
P:
	dR = m.G1
	if dR == 0 {
		goto Q
	}
	e = A
	bO = x
R:
	bP = ao
	bQ = C
	v = bO
	ap = y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if dS == 0 {
		goto T
	}
	aQ = bP
	E = bQ
U:
	dU = m.G1
	if dU == 0 {
		goto V
	}
	O = aQ
W:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	aV = E
Y:
	ev = m.G1
	if ev == 0 {
		b1 = O
		i = aV
		goto Z
	}
	aW = O
	at = aV
aa:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	b0 = at
ac:
	b1 = aW
	i = b0
Z:
	ez = m.G1
	if ez == 0 {
		goto ad
	}
	au = b1
	L = ap
ae:
	eA = m.G1
	if eA == 0 {
		goto af
	}
	av = L
ag:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	cd = au
ai:
	fe = m.G1
	if fe == 0 {
		goto aj
	}
	cf = cd
	cg = i
ak:
	az = cf
	a4 = cg
	F = v
	G = av
al:
	ff = m.G1
	if ff == 0 {
		goto am
	}
	a6 = az
	P = a4
an:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	aD = a6
ap:
	fO = m.G1
	if fO == 0 {
		goto aq
	}
	B = aD
	I = P
	R = F
	J = G
b:
	fP = m.G1
	if fP == 0 {
		goto ar
	}
	bc = R
as:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
au:
	fT = m.G1
	if fT == 0 {
		goto av
	}
	cw = bc
aw:
	aE = B
	S = I
	T = cw
	U = J
e:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
	aF = aE
ay:
	fZ = m.G1
	if aF != 0 {
		goto az
	}
	cx = 1
aA:
	if cx == 0 {
		bP = aF
		bQ = S
		v = T
		ap = U
		goto S
	}
	V = aF
	W = S
	X = e
	Y = T
	Z = U
c:
	f0 = m.G1
	if f0 == 0 {
		goto aB
	}
	bd = V
	be = W
	bf = X
	bg = Y
	bh = c
	bi = d
	bj = Z
f:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
aD:
	gz = m.G1
	if gz == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = cJ
	u = cT
	K = cK
	aa = cL
	bq = cM
	br = cN
	aH = cP
	x = cO
	bs = cQ
	ab = cR
	y = cS
	goto q
a:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = r
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 44
	m.StepsLeft = b
	return 0
r:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f = c0
	goto s
t:
	c2 = m.G0
	bt = c2 - 16
	m.G0 = bt
	bu = 0
	ac = bu
	h = bt
	ad = base.B2i32(t < bu)
	goto u
v:
	if ad != 0 {
		bd = aa
		be = ac
		bf = aH
		bg = x
		bh = ad
		bi = ab
		bj = y
		goto f
	}
	if t <= 0 {
		goto aF
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	N = 1
	ae = c4
aG:
	if uint32(t) <= uint32(N) {
		goto aH
	}
	bv = 2
	bw = *(*int32)(unsafe.Add(a, uint32(N<<(uint(bv)%32)+u)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bw
	af = N + 1
	aI = base.B2i32(bw == bv)
aI:
	if t != af {
		bd = aa
		be = af
		bf = aI
		bg = x
		bh = ae
		bi = ab
		bj = y
		goto f
	}
	ag = base.B2i32(ae == 2)
	aJ = af
	A = aI
	c = ae
	ah = 0
	goto w
aF:
	N = ac
	ae = 2
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	af = N
	aI = 1
	goto aI
x:
	if ag != 0 {
		ak = ag
		C = aJ
		d = ah
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = 0
	aK = base.B2i32(ai&1 == bx)
	if aK != bx {
		aL = aK
		aj = ai
		goto y
	}
	ak = aK
	C = ai
	d = ai >> 1
	goto d
z:
	m.StepsLeft = b - 1
	c7 = Fn7346(m, aj)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		j = aL
		k = aj
		l = A
		n = x
		o = c
		p = ah
		q = y
		r = 0
		goto a
	}
	bz = c7
	goto A
B:
	if A != 0 {
		aO = ak
		goto L
	}
	al = h + 12
	goto C
D:
	aM = 0
	db = m.G1
	if db == 2 {
		goto aJ
	}
	am = al
	bB = aM
aK:
	di = m.G1
	if di == 2 {
		goto aL
	}
	bC = aM
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	D = bB
	bE = aM
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
aQ:
	ds = m.G1
	bF = 0
	if base.B2i32(ds == bF)|base.B2i32(bC == bF) != 0 {
		goto aR
	}
	aN = D
aS:
	dv = m.G1
	if dv == 0 {
		goto aT
	}
aU:
	bG = aN
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bJ = 1
	dG = m.G1
	if dG == bJ {
		j = al
		k = C
		l = A
		n = x
		o = c
		p = d
		q = y
		r = bJ
		goto a
	}
	bK = bI
	goto E
aJ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bA)))
	dh = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	am = dg
	bB = dh
	goto aK
aX:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = am
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = D
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bI = 0
	goto g
aL:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bC = do
	goto aM
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bD
	bE = base.B2i32(bD == 0)
	goto aO
aP:
	if bE != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if dr&31 == 5 {
		bG = D
		goto aV
	}
h:
	goto aQ
aR:
	m.StepsLeft = b - 1
	dt = Fn7561(m, D, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aX
	}
	aN = dt
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(am))) = aN
	goto aU
aW:
	bI = bG
	goto g
F:
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = dI
	goto G
H:
	m.StepsLeft = b - 1
	dK = Fn9415(m, an, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		j = an
		k = C
		l = A
		n = x
		o = c
		p = d
		q = y
		r = 2
		goto a
	}
	bL = dK
	goto I
J:
	bM = u + 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = 2
	bN = bM
	goto K
M:
	m.StepsLeft = b - 1
	dO = Fn6293(m, K)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = aO
		k = C
		l = A
		n = x
		o = c
		p = d
		q = y
		r = 3
		goto a
	}
	aP = dO
	goto N
O:
	ao = aP
	goto P
Q:
	if ao != 0 {
		V = ao
		W = C
		X = A
		Y = x
		Z = y
		goto c
	}
	e = K + 20
	bO = c
	goto R
T:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	aQ = base.B2i32(bR == 0)
	E = bR
	goto U
V:
	if aQ != 0 {
		goto i
	}
	if E&3 != 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	dV = base.B2i32(bS&31 == 11)
	if bS&31 == 11 {
		aW = dV
		at = E
		goto aa
	}
i:
	dW = m.G0
	aR = dW - 16
	m.G0 = aR
	m.StepsLeft = b - 1
	bT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bT
	dX = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	bU = Fn10743(m, dX)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto aY
	}
	bV = 0
aZ:
	m.G0 = aR + 16
	O = bV
	goto W
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+32)))
	bV = dZ
	goto aZ
X:
	d1 = m.G1
	if d1 == 2 {
		goto a0
	}
	ar = E
	aS = O
	aT = t
	aU = u
a1:
	ea = m.G1
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	bW = 0
a3:
	if base.B2i32(ea == 0)|base.B2i32(bW == 0) != 0 {
		goto a4
	}
	bY = ar
a5:
	ek = m.G1
	if ek == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eu = m.G1
	if eu == 1 {
		j = O
		k = E
		l = e
		n = v
		o = c
		p = d
		q = ap
		r = 4
		goto a
	}
	aV = bZ
	goto Y
a0:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = d6
	aS = d7
	aT = d8
	aU = d9
	goto a1
a7:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bX
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aU
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	bZ = 0
	goto j
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bW = eh
	goto a3
a4:
	bX = 0
	m.StepsLeft = b - 1
	ei = Fn10805(m, ar, aS, aT, aU, bX)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a7
	}
	bY = ei
	goto a5
a6:
	bZ = bY
	goto j
ab:
	m.StepsLeft = b - 1
	ex = Fn6355(m, t, u, at)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		j = aW
		k = at
		l = e
		n = v
		o = c
		p = d
		q = ap
		r = 5
		goto a
	}
	b0 = ex
	goto ac
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = b2
	L = base.B2i32(b2 == 2)
	goto ae
af:
	if L == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	eB = base.B2i32(i == 2)
	if i == 2 {
		B = c
		I = i
		R = eB
		J = L
		goto b
	}
	b4 = base.B2i32(c != 2)
	if c != 2 {
		az = c
		a4 = b4
		F = c
		G = L
		goto al
	}
	B = c
	I = b4
	R = c
	J = L
	goto b
a9:
	av = b3
	goto ag
a8:
	b3 = base.B2i32(i != 2)
	if i != 2 {
		goto a9
	}
	B = v
	I = i
	R = v
	J = b3
	goto b
ah:
	aX = 0
	eD = m.G1
	if eD == 2 {
		goto ba
	}
	aZ = au
	z = i
	b5 = aX
bb:
	eL = m.G1
	if eL == 2 {
		goto bc
	}
	a0 = aX
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
	b6 = aX
	aw = b5
bf:
	eU = m.G1
	if eU == 0 {
		goto bg
	}
bh:
	eW = m.G1
	b7 = 0
	if base.B2i32(eW == b7)|base.B2i32(a0 == b7) != 0 {
		goto bi
	}
	a2 = z
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
bl:
	ax = a2
bm:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(a0 == 1) != 0 {
		goto bn
	}
	b9 = ax
bo:
	e3 = m.G1
	if e3 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fd = m.G1
	if fd == 1 {
		j = au
		k = i
		l = e
		n = v
		o = c
		p = d
		q = av
		r = 6
		goto a
	}
	cd = cc
	goto ai
ba:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aY)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = eI
	z = eJ
	b5 = eK
	goto bb
l:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = cb
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = aw
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	cc = 0
	goto k
bc:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	a0 = eR
	goto bd
be:
	eT = m.G0
	a1 = eT - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = z
	b6 = base.B2i32(z == 0)
	aw = a1
	goto bf
bg:
	if b6 != 0 {
		goto m
	}
	if z&3 != 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if eV&31 == 5 {
		ax = z
		goto bm
	}
m:
	goto bh
bi:
	m.StepsLeft = b - 1
	eX = Fn7561(m, z, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		ca = z
		cb = 0
		goto l
	}
	a2 = eX
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a2
	goto bl
bn:
	m.StepsLeft = b - 1
	e1 = Fn9545(m, aZ, ax)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e2 = m.G1
	if e2 == b8 {
		ca = ax
		cb = b8
		goto l
	}
	b9 = e1
	goto bo
bp:
	m.G0 = aw + 16
	cc = b9
	goto k
aj:
	ay = 2
	ce = base.B2i32(v == ay)
	if v == ay {
		B = ay
		I = ce
		R = v
		J = av
		goto b
	}
	cf = ay
	cg = ce
	goto ak
am:
	if t <= 0 {
		V = az
		W = a4
		X = e
		Y = F
		Z = G
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(fg+12)))
	if d <= a5 {
		V = az
		W = a5
		X = e
		Y = F
		Z = G
		goto c
	}
	aA = d - a5
	ch = 0
	ci = base.B2i32(aA+1073741824 < ch)
	if ci != ch {
		a6 = ci
		P = aA
		goto an
	}
	cj = 1
	ck = aA<<(uint(cj)%32) | cj
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	aE = ck
	S = aA
	T = F
	U = G
	goto e
ao:
	a7 = 0
	fi = m.G1
	if fi == 2 {
		goto bq
	}
	Q = P
	cl = a7
	cm = a7
br:
	fq = m.G1
	if fq == 2 {
		goto bs
	}
	cn = a7
bt:
	fx = m.G1
	if fx == 0 {
		goto bu
	}
	aB = cl
	aC = cm
bv:
	fz = m.G1
	cp = 0
	if base.B2i32(fz == cp)|base.B2i32(cn == cp) != 0 {
		goto bw
	}
	H = aB
bx:
	fC = m.G1
	if fC == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fN = m.G1
	if fN == 1 {
		j = a6
		k = P
		l = e
		n = F
		o = c
		p = d
		q = G
		r = 7
		goto a
	}
	aD = ct
	goto ap
bq:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(a8)))
	fo = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Q = fn
	cl = fo
	cm = fp
	goto br
bz:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = Q
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aC
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 12
	ct = 0
	goto n
bs:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cn = fw
	goto bt
bu:
	co = Q >> 31
	fy = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = fy
	aC = co ^ Q - co
	goto bv
bw:
	a9 = 1
	m.StepsLeft = b - 1
	fA = Fn4117(m, aB, a9, a9)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == a9 {
		goto bz
	}
	H = fA
	goto bx
by:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba&16384 != 0 {
		goto bA
	}
	fD = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aC
	cr = ba
	cs = 1
bB:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cs
	if Q < 0 {
		goto bC
	}
bD:
	ct = H
	goto n
bA:
	cq = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	cr = cq
	cs = aC
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(H))) = cr & -8193
	goto bD
aq:
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	aE = aD
	S = P
	T = F
	U = G
	goto e
ar:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+41))))
	cv = base.B2i32(cu == 255)
	if cu == 255 {
		V = B
		W = I
		X = e
		Y = cv
		Z = J
		goto c
	}
	bc = cv
	goto as
at:
	m.StepsLeft = b - 1
	Fn6296(m, K)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		j = B
		k = I
		l = e
		n = bc
		o = c
		p = d
		q = J
		r = 8
		goto a
	}
	goto au
av:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(fU+41))) = uint8(fV)
	cw = B
	goto aw
ax:
	m.StepsLeft = b - 1
	fX = Fn6293(m, K)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = aE
		k = S
		l = e
		n = T
		o = c
		p = d
		q = U
		r = 9
		goto a
	}
	aF = fX
	goto ay
az:
	cx = fZ
	goto aA
aB:
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	m.StepsLeft = b
	return f1
aC:
	cy = 0
	cz = 2
	f3 = m.G1
	if f3 == cz {
		goto bE
	}
	aG = t
	bl = cy
	bm = cz
bF:
	gb = m.G1
	if gb == 2 {
		goto bG
	}
	bn = cy
bH:
	gi = m.G1
	cA = 0
	if base.B2i32(gi == cA)|base.B2i32(bn == cA) != 0 {
		goto bI
	}
	bo = aG
bJ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bn == 1) != 0 {
		goto bK
	}
bL:
	gn = m.G1
	if gn == 0 {
		goto bM
	}
bN:
	gy = m.G1
	if gy == 1 {
		j = bd
		k = be
		l = bf
		n = bg
		o = bh
		p = bi
		q = bj
		r = 10
		goto a
	}
	goto aD
bE:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 12
	f7 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aG = f8
	bl = f9
	bm = ga
	goto bF
o:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cD
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cC
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bm
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	goto bN
bG:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	bn = gh
	goto bH
bI:
	m.StepsLeft = b - 1
	gj = Fn10738(m, aG, bl, bm)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		cC = aG
		cD = 0
		goto o
	}
	bo = gj
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5150(m, bo)
	a = m.M
	b = m.StepsLeft
	cB = 1
	gm = m.G1
	if gm == cB {
		cC = bo
		cD = cB
		goto o
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6487(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, g, bo, bp, bq, ao, T, U, V, br, W, X, Y int32
	var Z, c2, c3, c4, c5, c6, c7, c8, h, c9, da, bs, bt, bu, I, ap int32
	var c, aS, db, bv, dc, dd, aq, y, de, bw, bx, df, dg, dh, di, dj int32
	var by, dk, dl, ar, bz, dm, aT, dn, do, dp, dq, dr, ds, dt, du, bA int32
	var dv, dw, aU, dx, dy, dz, bB, dA, dB, dC, dD, dE, dF, bC, dG, dH int32
	var dI, bD, dJ, aa, dK, ab, dL, as, dM, dN, bE, dO, bF, dP, dQ, bG int32
	var at, dR, bH, aV, bI, bJ, au, av, aW, dS, ac, dT, dU, dV, dW, dX int32
	var J, dY, dZ, d0, d1, d2, d3, aw, ax, ay, az, K, bK, d4, d5, d6 int32
	var d7, d8, d9, ea, aX, eb, ec, bL, z, bM, ed, bN, aY, ee, bO, bP int32
	var ef, eg, aZ, eh, a0, ei, bQ, ej, bR, ek, bS, a1, el, bT, bU, em int32
	var en, eo, ep, eq, er, L, es, et, eu, bV, ev, bW, bX, aA, aB, i int32
	var ew, ex, bY, ad, ae, af, ag, ey, A, B, C, D, E, bZ, b0, b1 int32
	var a2, ah, ez, eA, eB, eC, aC, aD, aE, eD, aF, eE, eF, eG, eH, eI int32
	var ai, eJ, eK, eL, eM, eN, a3, a4, aj, b2, b3, eO, eP, eQ, eR, eS int32
	var eT, eU, b4, eV, eW, b5, N, b6, a5, eX, aG, eY, b7, eZ, e0, a6 int32
	var e1, e2, b8, a7, e3, e4, e5, e6, e7, e8, e9, ak, fa, fb, fc, b9 int32
	var fd, O, fe, ff, fg, fh, fi, fj, fk, P, j, k, l, fl, ca, fm int32
	var fn, fo, fp, fq, fr, fs, ft, aH, fu, fv, fw, fx, fy, fz, fA, fB int32
	var cb, fC, fD, cc, fE, fF, fG, fH, fI, fJ, fK, cd, fL, fM, fN, fO int32
	var fP, ce, fQ, a8, fR, cf, a9, fS, cg, fT, fU, fV, fW, fX, ch, fY int32
	var fZ, aI, ci, f0, ba, f1, f2, f3, f4, f5, f6, f7, f8, cj, f9, ga int32
	var bb, gb, gc, gd, ck, ge, gf, gg, gh, gi, gj, cl, gk, gl, gm, cm int32
	var gn, al, gp, am, gq, aJ, gr, gs, gt, cn, gu, gv, co, gw, bc, cp int32
	var cq, aK, aL, gx, an, gy, gz, gA, gB, gC, Q, gD, gE, gF, gG, gH int32
	var gI, aM, aN, aO, aP, R, cr, gJ, gK, gL, gM, gN, gO, gP, bd, gQ int32
	var gR, cs, F, ct, gS, cu, be, gT, cv, cw, gU, gV, bf, gW, bg, gX int32
	var cx, gY, cy, gZ, cz, bh, g0, cA, cB, g1, g2, g3, g4, g5, g6, S int32
	var g7, g8, g9, cC, ha, cD, cE, G, hb, bi, bj, aQ, hc, cF, bk, cG int32
	var hd, aR, he, bl, bm, hf, bn, hg, cH, H, hh, n, o, p, q, r int32
	var s, t, u, v, w, x, hi, hj, hk, hl, hm, hn, f, ho, hp, hq int32
	var cI, hr, cJ, hs int64
	d = 0
	cK = m.G1
	if cK == 2 {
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
	c2 = m.G1
	if c2 == 2 {
		goto t
	}
	h = d
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	I = bo
	ap = bp
	c = bq
	aS = br
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	aq = ap
	y = ao
y:
	de = m.G1
	bw = 0
	if base.B2i32(de == bw)|base.B2i32(h == bw) != 0 {
		goto z
	}
	aa = aq
A:
	dK = m.G1
	if dK != 0 {
		goto B
	}
	ab = base.B2i32(aa == 2)
C:
	dL = m.G1
	if dL == 0 {
		goto D
	}
	as = I
E:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	bF = as
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	at = bF
I:
	dR = m.G1
	if dR == 0 {
		goto J
	}
	au = aa
	av = y
	aW = ab
K:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	bW = au
M:
	bX = at
	aA = av
	aB = aW
	i = bW
N:
	ew = m.G1
	if ew == 0 {
		goto O
	}
	ad = bX
	ae = i
	af = aA
	ag = aB
c:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
Q:
	bZ = ad
	b0 = ae
	b1 = af
	a2 = ag
	ah = U
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = m.G1
	if ez == 0 {
		goto S
	}
	aC = bZ
	aD = b0
	aE = b1
T:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	O = aD
V:
	fe = m.G1
	if fe == 0 {
		goto W
	}
	P = aC
	j = O
	k = aE
	l = a2
X:
	fl = m.G1
	if l != 0 {
		goto Y
	}
	ca = 1
Z:
	if ca != 0 {
		goto aa
	}
	a9 = ah
ab:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	al = P
ad:
	gp = m.G1
	if gp != 0 {
		goto ae
	}
	am = base.B2i32(al == 2)
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	aJ = al
ah:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	cn = aJ
aj:
	gu = m.G1
	if gu == 0 {
		goto ak
	}
	co = cn
al:
	gw = m.G1
	if gw == 0 {
		goto am
	}
	aK = co
	aL = j
an:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	cD = aK
ap:
	cE = aL
	G = cD
aq:
	hb = m.G1
	if hb == 0 {
		goto ar
	}
	bj = G
	aQ = cE
d:
	hc = m.G1
	if k != 0 {
		goto as
	}
	cF = 1
at:
	if cF == 0 {
		bl = aQ
		bm = k
		goto e
	}
	bk = bj
	cG = aQ
au:
	hd = m.G1
	if hd == 0 {
		goto av
	}
	bl = cG
	bm = k
e:
	hf = m.G1
	if hf == 0 {
		goto aw
	}
ax:
	bn = bl
f:
	hg = m.G1
	if hg != 0 {
		goto ay
	}
	cH = -1
az:
	H = cH
b:
	hh = m.G1
	if hh == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 52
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
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cP
	bo = c1
	bp = cQ
	bq = cR
	ao = cS
	T = cT
	U = cU
	V = cV
	br = cW
	W = cX
	X = cY
	Y = cZ
	Z = c0
	goto s
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = x
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hn)))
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
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 52
	m.StepsLeft = b
	return 0
t:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	h = c8
	goto u
v:
	da = m.G0
	bs = da - 4112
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
	dc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = dd
	y = dc
	goto y
z:
	bx = 0
	df = m.G1
	if df == 2 {
		goto aB
	}
	ar = aq
	bz = bx
aC:
	dm = m.G1
	if dm != 0 {
		goto aD
	}
	aT = 2
aE:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aF
	}
	bA = bx
aG:
	if base.B2i32(dn == 0)|base.B2i32(bA == 0) != 0 {
		goto aH
	}
	aU = ar
aI:
	dx = m.G1
	if dx == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dJ = m.G1
	if dJ == 1 {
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
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aT
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	bD = 0
	goto g
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	dl = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ar = dk
	bz = dl
	goto aC
aD:
	aT = bz
	goto aE
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bA = du
	goto aG
aH:
	m.StepsLeft = b - 1
	dv = Fn5024(m, ar, 27869648)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aK
	}
	aU = dv
	goto aI
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if dy != 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bB = dz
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
	dN = Fn10103(m, 3248, as)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dO = m.G1
	if dO == bE {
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
	bF = dN
	goto G
H:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = dQ & -3
	bX = bG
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
	dT = m.G1
	if dT == 2 {
		goto aN
	}
	aw = au
	ax = ac
	ay = av
	az = ac
	K = at
	bK = ac
aO:
	d4 = m.G1
	if d4 == 2 {
		goto aP
	}
	aX = ac
aQ:
	eb = m.G1
	if eb == 0 {
		goto aR
	}
	z = bK
	bM = ac
aS:
	ed = m.G1
	if ed == 0 {
		goto aT
	}
	aY = K
aU:
	ee = m.G1
	bO = 0
	if base.B2i32(ee == bO)|base.B2i32(aX == bO) != 0 {
		goto aV
	}
	aZ = aY
aW:
	eh = m.G1
	if eh == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aX:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aX == 1) != 0 {
		goto aY
	}
	bS = a0
aZ:
	a1 = bS
h:
	el = m.G1
	if el == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ev = m.G1
	if ev == 1 {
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
	bW = bV
	goto M
aN:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aw = dY
	ax = dZ
	ay = d0
	az = d1
	K = d2
	bK = d3
	goto aO
j:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bU
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 24
	bV = 0
	goto i
aP:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aX = ea
	goto aQ
aR:
	ec = m.G0
	bL = ec - 16
	m.G0 = bL
	z = bL
	bM = base.B2i32(K == 0)
	goto aS
aT:
	if bM != 0 {
		a0 = K
		goto aX
	}
	cI = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cI)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hr = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hr
		bN = base.I32_wrap_i64(cI) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bN
		aY = bN
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	a1 = -1
	goto h
aV:
	bP = 0
	m.StepsLeft = b - 1
	ef = Fn12363(m, aw, ax, ay, az, z, bP)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bT = aY
		bU = bP
		goto j
	}
	aZ = ef
	goto aW
aY:
	bQ = 0
	m.StepsLeft = b - 1
	ej = Fn12363(m, aw, ax, ay, az, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ek = m.G1
	if ek == bR {
		bT = a0
		bU = bR
		goto j
	}
	bS = ej
	goto aZ
a0:
	m.G0 = z + 16
	bV = a1
	goto i
O:
	ex = base.B2i32(0 < i)
	if 0 < i {
		ad = ex
		ae = i
		af = aA
		ag = aB
		goto c
	}
	bY = i + 1
	switch bY {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bY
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
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = eC
	aD = eA
	aE = eB
	goto T
U:
	aF = 0
	eE = m.G1
	if eE == 2 {
		goto a1
	}
	a3 = aC
	a4 = aD
	aj = aE
	b2 = aF
	b3 = aF
a2:
	eO = m.G1
	if eO == 2 {
		goto a3
	}
	b4 = aF
a4:
	eV = m.G1
	if eV == 0 {
		goto a5
	}
	N = b2
	b6 = aF
	a5 = b3
a6:
	eX = m.G1
	if eX == 0 {
		goto a7
	}
	aG = a5
a8:
	eY = m.G1
	b7 = 0
	if base.B2i32(eY == b7)|base.B2i32(b4 == b7) != 0 {
		goto a9
	}
	a6 = aj
ba:
	e1 = m.G1
	if e1 == 0 {
		goto bb
	}
	b8 = aG
bc:
	a7 = b8
k:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fd = m.G1
	if fd == 1 {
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
	O = b9
	goto V
a1:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 20
	eI = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	a3 = eJ
	a4 = eK
	aj = eL
	b2 = eN
	b3 = eM
	goto a2
be:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = N
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 20
	b9 = 0
	goto l
a3:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b4 = eU
	goto a4
a5:
	eW = m.G0
	b5 = eW - 16
	m.G0 = b5
	N = b5
	b6 = base.B2i32(0 <= aj)
	a5 = -1
	goto a6
a7:
	if b6 != 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
		aG = N + 12
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	a7 = a5
	goto k
a9:
	m.StepsLeft = b - 1
	eZ = Fn12407(m, a3, a4, aj, aG)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto be
	}
	a6 = eZ
	goto ba
bb:
	if a6 == 0 {
		e2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
		b8 = e2
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = a6
	a7 = -1
	goto k
bd:
	m.G0 = N + 16
	b9 = a7
	goto l
W:
	if 0 <= O {
		H = O
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if ff != 0 {
		H = O
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, _consts[2]))
	if fg != 6 {
		H = O
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	fi = *(*int32)(unsafe.Add(a, uint32(g)))
	fj = *(*int32)(unsafe.Add(a, _consts[2]))
	fk = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = fi
	j = fh
	k = fj
	l = fk
	goto X
Y:
	ca = fl
	goto Z
aa:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 4) != 0 {
		goto bf
	}
	a8 = ah
bg:
	fR = m.G1
	if a8 != 0 {
		goto bh
	}
	cf = 1
bi:
	if cf == 0 {
		bn = j
		goto f
	}
	a9 = a8
	goto ab
bf:
	fn = m.G1
	if fn == 2 {
		goto bj
	}
	aH = P
bk:
	fu = m.G1
	fv = m.G1
	if fv == 2 {
		goto bl
	}
	cb = 0
bm:
	if base.B2i32(fu == 0)|base.B2i32(cb == 0) != 0 {
		goto bn
	}
	cc = aH
bo:
	fE = m.G1
	if fE == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fQ = m.G1
	if fQ == 1 {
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
	a8 = ce
	goto bg
bj:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aH = ft
	goto bk
bq:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + cd
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = aH
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + cd
	ce = 0
	goto m
bl:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cb = fB
	goto bm
bn:
	m.StepsLeft = b - 1
	fC = Fn5024(m, aH, 27869648)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bq
	}
	cc = fC
	goto bo
bp:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cc+136))))
	ce = fF
	goto m
bh:
	cf = fR
	goto bi
ac:
	cg = 0
	fT = m.G1
	if fT == 2 {
		goto br
	}
	aI = P
	ci = cg
bs:
	f0 = m.G1
	if f0 != 0 {
		goto bt
	}
	ba = 2
bu:
	f1 = m.G1
	f2 = m.G1
	if f2 == 2 {
		goto bv
	}
	cj = cg
bw:
	if base.B2i32(f1 == 0)|base.B2i32(cj == 0) != 0 {
		goto bx
	}
	bb = aI
by:
	gb = m.G1
	if gb == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gn = m.G1
	if gn == 1 {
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
	al = cm
	goto ad
bA:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aI
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ba
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 8
	cm = 0
	goto n
br:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 8
	fX = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ch)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aI = fY
	ci = fZ
	goto bs
bt:
	ba = ci
	goto bu
bv:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cj = f8
	goto bw
bx:
	m.StepsLeft = b - 1
	f9 = Fn5024(m, aI, 27869648)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bA
	}
	bb = f9
	goto by
bz:
	gc = *(*int32)(unsafe.Add(a, uint32(bb+248)))
	if gc != 0 {
		goto bB
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bb+244)))
	ck = gd
bC:
	cm = ck
	goto n
bB:
	ck = ba
	goto bC
ae:
	am = a9
	goto af
ag:
	if am != 0 {
		co = al
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	aJ = c + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	gs = Fn10103(m, 3248, aJ)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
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
	cn = gs
	goto aj
ak:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = j
	G = base.B2i32(gv&-3 != 0)
	goto aq
am:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cp = base.B2i32(bc != -1)
	if cp != 0 {
		cq = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
		aK = bc + cq
		aL = c + 12
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	bj = -1
	aQ = cp
	goto d
ao:
	an = 0
	gy = m.G1
	if gy == 2 {
		goto bD
	}
	aM = aK
	aN = an
	aO = aL
	aP = an
	R = l
	cr = an
bE:
	gJ = m.G1
	if gJ == 2 {
		goto bF
	}
	bd = an
bG:
	gQ = m.G1
	if gQ == 0 {
		goto bH
	}
	F = cr
	ct = an
bI:
	gS = m.G1
	if gS == 0 {
		goto bJ
	}
	be = R
bK:
	gT = m.G1
	cv = 0
	if base.B2i32(gT == cv)|base.B2i32(bd == cv) != 0 {
		goto bL
	}
	bf = be
bM:
	gW = m.G1
	if gW == 0 {
		bh = bf
		goto o
	}
	bg = bf
bN:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bd == 1) != 0 {
		goto bO
	}
	cz = bg
bP:
	bh = cz
o:
	g0 = m.G1
	if g0 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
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
	cD = cC
	goto ap
bD:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 24
	gC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(Q)))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aM = gD
	aN = gE
	aO = gF
	aP = gG
	R = gH
	cr = gI
	goto bE
q:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = cB
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	cC = 0
	goto p
bF:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	bd = gP
	goto bG
bH:
	gR = m.G0
	cs = gR - 16
	m.G0 = cs
	F = cs
	ct = base.B2i32(R == 0)
	goto bI
bJ:
	if ct != 0 {
		bg = R
		goto bN
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cJ)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		hs = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = hs
		cu = base.I32_wrap_i64(cJ) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = cu
		be = cu
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	bh = -1
	goto o
bL:
	cw = 0
	m.StepsLeft = b - 1
	gU = Fn12363(m, aM, aN, aO, aP, F, cw)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		cA = be
		cB = cw
		goto q
	}
	bf = gU
	goto bM
bO:
	cx = 0
	m.StepsLeft = b - 1
	gY = Fn12363(m, aM, aN, aO, aP, cx, cx)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gZ = m.G1
	if gZ == cy {
		cA = bg
		cB = cy
		goto q
	}
	cz = gY
	goto bP
bQ:
	m.G0 = F + 16
	cC = bh
	goto p
ar:
	bi = base.B2i32(0 < G)
	if 0 < G {
		bk = G
		cG = bi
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
	cF = hc
	goto at
av:
	aR = -1
	he = base.B2i32(bk != aR)
	if bk != aR {
		bZ = he
		b0 = aR
		b1 = k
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
	cH = bn
	goto az
aA:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn6490(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cJ, cK, cL, cM, cN, e, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, g, bn, bo, bp, al, T, U, V, bq, W, X, Y int32
	var Z, c1, c2, c3, c4, c5, c6, c7, h, c8, c9, br, bs, bt, I, am int32
	var c, aS, da, bu, db, dc, an, y, dd, bv, bw, de, df, dg, dh, di int32
	var bx, dj, dk, ao, by, dl, aT, dm, dn, do, dp, dq, dr, ds, dt, bz int32
	var du, dv, aU, dw, dx, dy, bA, dz, dA, dB, dC, dD, dE, bB, dF, dG int32
	var dH, bC, dI, aa, dJ, ab, dK, ap, dL, dM, bD, dN, bE, dO, dP, bF int32
	var aq, dQ, bG, aV, bH, bI, ar, as, aW, dR, ac, dS, dT, dU, dV, dW int32
	var J, dX, dY, dZ, d0, d1, d2, at, au, av, aw, K, bJ, d3, d4, d5 int32
	var d6, d7, d8, d9, aX, ea, eb, bK, z, bL, ec, bM, aY, ed, bN, bO int32
	var ee, ef, aZ, eg, a0, eh, bP, ei, bQ, ej, bR, a1, ek, bS, bT, el int32
	var em, en, eo, ep, eq, L, er, es, et, bU, eu, bV, bW, ax, ay, i int32
	var ev, ew, bX, ad, ae, af, ag, ex, A, B, C, D, E, bY, bZ, b0 int32
	var a2, ah, ey, ez, eA, eB, az, aA, aB, eC, b1, eD, eE, eF, eG, eH int32
	var aC, eI, eJ, eK, eL, a3, a4, a5, b2, eM, eN, eO, eP, eQ, eR, eS int32
	var b3, eT, eU, N, a6, aD, aE, eV, b4, b5, eW, eX, aF, eY, b6, eZ int32
	var b7, e0, e1, e2, e3, e4, e5, aG, e6, e7, e8, b8, e9, O, fa, fb int32
	var fc, fd, fe, ff, fg, P, j, k, l, fh, b9, fi, fj, fk, fl, fm int32
	var fn, fo, fp, aH, fq, fr, fs, ft, fu, fv, fw, fx, ca, fy, fz, cb int32
	var fA, fB, fC, fD, fE, fF, fG, cc, fH, fI, fJ, fK, fL, cd, fM, a7 int32
	var fN, ce, a8, fO, cf, fP, fQ, fR, fS, fT, cg, fU, fV, aI, ch, fW int32
	var a9, fX, fY, fZ, f0, f1, f2, f3, f4, ci, f5, f6, ba, f7, f8, f9 int32
	var cj, ga, gb, gc, gd, ge, gf, ck, gg, gh, gi, cl, gj, ai, gk, aj int32
	var gl, aJ, gm, gn, gp, cm, gq, gr, cn, gs, bb, co, cp, aK, aL, gt int32
	var ak, gu, gv, gw, gx, gy, Q, gz, gA, gB, gC, gD, gE, aM, aN, aO int32
	var aP, R, cq, gF, gG, gH, gI, gJ, gK, gL, bc, gM, gN, cr, F, cs int32
	var gO, ct, bd, gP, cu, cv, gQ, gR, be, gS, bf, gT, cw, gU, cx, gV int32
	var cy, bg, gW, cz, cA, gX, gY, gZ, g0, g1, g2, S, g3, g4, g5, cB int32
	var g6, cC, cD, G, g7, bh, bi, aQ, g8, cE, bj, cF, g9, aR, ha, bk int32
	var bl, hb, bm, hc, cG, H, hd, n, o, p, q, r, s, t, u, v int32
	var w, x, he, hf, hg, hh, hi, hj, f, hk, hl, hm int32
	var cH, hn, cI, ho int64
	d = 0
	cJ = m.G1
	if cJ == 2 {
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
	c1 = m.G1
	if c1 == 2 {
		goto s
	}
	h = d
t:
	c8 = m.G1
	if c8 == 0 {
		goto u
	}
	I = bn
	am = bo
	c = bp
	aS = bq
v:
	da = m.G1
	if da == 0 {
		goto w
	}
	an = am
	y = al
x:
	dd = m.G1
	bv = 0
	if base.B2i32(dd == bv)|base.B2i32(h == bv) != 0 {
		goto y
	}
	aa = an
z:
	dJ = m.G1
	if dJ != 0 {
		goto A
	}
	ab = base.B2i32(aa == 2)
B:
	dK = m.G1
	if dK == 0 {
		goto C
	}
	ap = I
D:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bE = ap
F:
	dO = m.G1
	if dO == 0 {
		goto G
	}
	aq = bE
H:
	dQ = m.G1
	if dQ == 0 {
		goto I
	}
	ar = aa
	as = y
	aW = ab
J:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	bV = ar
L:
	bW = aq
	ax = as
	ay = aW
	i = bV
M:
	ev = m.G1
	if ev == 0 {
		goto N
	}
	ad = bW
	ae = i
	af = ax
	ag = ay
c:
	ex = m.G1
	if ex == 0 {
		goto O
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
P:
	bY = ad
	bZ = ae
	b0 = af
	a2 = ag
	ah = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey == 0 {
		goto R
	}
	az = bY
	aA = bZ
	aB = b0
S:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	O = aA
U:
	fa = m.G1
	if fa == 0 {
		goto V
	}
	P = az
	j = O
	k = aB
	l = a2
W:
	fh = m.G1
	if l != 0 {
		goto X
	}
	b9 = 1
Y:
	if b9 != 0 {
		goto Z
	}
	a8 = ah
aa:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
	ai = P
ac:
	gk = m.G1
	if gk != 0 {
		goto ad
	}
	aj = base.B2i32(ai == 2)
ae:
	gl = m.G1
	if gl == 0 {
		goto af
	}
	aJ = ai
ag:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	cm = aJ
ai:
	gq = m.G1
	if gq == 0 {
		goto aj
	}
	cn = cm
ak:
	gs = m.G1
	if gs == 0 {
		goto al
	}
	aK = cn
	aL = j
am:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	cC = aK
ao:
	cD = aL
	G = cC
ap:
	g7 = m.G1
	if g7 == 0 {
		goto aq
	}
	bi = G
	aQ = cD
d:
	g8 = m.G1
	if k != 0 {
		goto ar
	}
	cE = 1
as:
	if cE == 0 {
		bk = aQ
		bl = k
		goto e
	}
	bj = bi
	cF = aQ
at:
	g9 = m.G1
	if g9 == 0 {
		goto au
	}
	bk = cF
	bl = k
e:
	hb = m.G1
	if hb == 0 {
		goto av
	}
aw:
	bm = bk
f:
	hc = m.G1
	if hc != 0 {
		goto ax
	}
	cG = -1
ay:
	H = cG
b:
	hd = m.G1
	if hd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 52
	cN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cO
	bn = c0
	bo = cP
	bp = cQ
	al = cR
	T = cS
	U = cT
	V = cU
	bq = cV
	W = cW
	X = cX
	Y = cY
	Z = cZ
	goto r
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
s:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	h = c7
	goto t
u:
	c9 = m.G0
	br = c9 - 4112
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
	db = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	an = dc
	y = db
	goto x
y:
	bw = 0
	de = m.G1
	if de == 2 {
		goto aA
	}
	ao = an
	by = bw
aB:
	dl = m.G1
	if dl != 0 {
		goto aC
	}
	aT = 2
aD:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	bz = bw
aF:
	if base.B2i32(dm == 0)|base.B2i32(bz == 0) != 0 {
		goto aG
	}
	aU = ao
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dI = m.G1
	if dI == 1 {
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
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bC = 0
	goto g
aA:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bx)))
	dk = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ao = dj
	by = dk
	goto aB
aC:
	aT = by
	goto aD
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bz = dt
	goto aF
aG:
	m.StepsLeft = b - 1
	du = Fn5024(m, ao, 27869648)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aJ
	}
	aU = du
	goto aH
aI:
	dx = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if dx != 0 {
		goto aK
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bA = dy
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
	dM = Fn10103(m, 3248, ap)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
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
	bE = dM
	goto F
G:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = dP & -3
	bW = bF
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
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	at = ar
	au = as
	av = ac
	aw = ac
	K = aq
	bJ = ac
aN:
	d3 = m.G1
	if d3 == 2 {
		goto aO
	}
	aX = ac
aP:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	z = bJ
	bL = ac
aR:
	ec = m.G1
	if ec == 0 {
		goto aS
	}
	aY = K
aT:
	ed = m.G1
	bN = 0
	if base.B2i32(ed == bN)|base.B2i32(aX == bN) != 0 {
		goto aU
	}
	aZ = aY
aV:
	eg = m.G1
	if eg == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aW:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(aX == 1) != 0 {
		goto aX
	}
	bR = a0
aY:
	a1 = bR
h:
	ek = m.G1
	if ek == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eu = m.G1
	if eu == 1 {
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
	bV = bU
	goto L
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(J)))
	dY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	at = dX
	au = dY
	av = dZ
	aw = d0
	K = d1
	bJ = d2
	goto aN
j:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bT
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 24
	bU = 0
	goto i
aO:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aX = d9
	goto aP
aQ:
	eb = m.G0
	bK = eb - 16
	m.G0 = bK
	z = bK
	bL = base.B2i32(K == 0)
	goto aR
aS:
	if bL != 0 {
		a0 = K
		goto aW
	}
	cH = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cH)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hn = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hn
		bM = base.I32_wrap_i64(cH) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bM
		aY = bM
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	a1 = -1
	goto h
aU:
	bO = 0
	m.StepsLeft = b - 1
	ee = Fn12363(m, at, au, av, aw, z, bO)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bS = aY
		bT = bO
		goto j
	}
	aZ = ee
	goto aV
aX:
	bP = 0
	m.StepsLeft = b - 1
	ei = Fn12363(m, at, au, av, aw, bP, bP)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ej = m.G1
	if ej == bQ {
		bS = a0
		bT = bQ
		goto j
	}
	bR = ei
	goto aY
aZ:
	m.G0 = z + 16
	bU = a1
	goto i
N:
	ew = base.B2i32(0 < i)
	if 0 < i {
		ad = ew
		ae = i
		af = ax
		ag = ay
		goto c
	}
	bX = i + 1
	switch bX {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bX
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
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	az = eB
	aA = ez
	aB = eA
	goto S
T:
	b1 = 0
	eD = m.G1
	if eD == 2 {
		goto a0
	}
	a3 = az
	a4 = aA
	a5 = aB
	b2 = b1
a1:
	eM = m.G1
	if eM == 2 {
		goto a2
	}
	b3 = b1
a3:
	eT = m.G1
	if eT == 0 {
		goto a4
	}
	a6 = a4
	aD = a5
	aE = b2
a5:
	eV = m.G1
	b4 = 0
	if base.B2i32(eV == b4)|base.B2i32(b3 == b4) != 0 {
		goto a6
	}
	aF = aD
a7:
	eY = m.G1
	if eY == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e9 = m.G1
	if e9 == 1 {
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
	O = b8
	goto U
a0:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	a3 = eI
	a4 = eJ
	a5 = eK
	b2 = eL
	goto a1
a9:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = a3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aE
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	b8 = 0
	goto k
a2:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	b3 = eS
	goto a3
a4:
	eU = m.G0
	N = eU - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a4
	a6 = N + 8
	aD = N + 4
	aE = N
	goto a5
a6:
	b5 = 1
	m.StepsLeft = b - 1
	eW = Fn12401(m, a3, a6, b5, aD)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == b5 {
		goto a9
	}
	aF = eW
	goto a7
a8:
	if aF != 0 {
		goto ba
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b7 = eZ
bb:
	m.G0 = aE + 16
	b8 = b7
	goto k
ba:
	if aF == 76 {
		goto bc
	}
	b6 = aF
bd:
	*(*int32)(unsafe.Add(a, _consts[2])) = b6
	b7 = -1
	goto bb
bc:
	b6 = 8
	goto bd
V:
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
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = fe
	j = fd
	k = ff
	l = fg
	goto W
X:
	b9 = fh
	goto Y
Z:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 4) != 0 {
		goto be
	}
	a7 = ah
bf:
	fN = m.G1
	if a7 != 0 {
		goto bg
	}
	ce = 1
bh:
	if ce == 0 {
		bm = j
		goto f
	}
	a8 = a7
	goto aa
be:
	fj = m.G1
	if fj == 2 {
		goto bi
	}
	aH = P
bj:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bk
	}
	ca = 0
bl:
	if base.B2i32(fq == 0)|base.B2i32(ca == 0) != 0 {
		goto bm
	}
	cb = aH
bn:
	fA = m.G1
	if fA == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	a7 = cd
	goto bf
bi:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aH = fp
	goto bj
bp:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + cc
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aH
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cc
	cd = 0
	goto l
bk:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	ca = fx
	goto bl
bm:
	m.StepsLeft = b - 1
	fy = Fn5024(m, aH, 27869648)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bp
	}
	cb = fy
	goto bn
bo:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cb+136))))
	cd = fB
	goto l
bg:
	ce = fN
	goto bh
ab:
	cf = 0
	fP = m.G1
	if fP == 2 {
		goto bq
	}
	aI = P
	ch = cf
br:
	fW = m.G1
	if fW != 0 {
		goto bs
	}
	a9 = 2
bt:
	fX = m.G1
	fY = m.G1
	if fY == 2 {
		goto bu
	}
	ci = cf
bv:
	if base.B2i32(fX == 0)|base.B2i32(ci == 0) != 0 {
		goto bw
	}
	ba = aI
bx:
	f7 = m.G1
	if f7 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gj = m.G1
	if gj == 1 {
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
	ai = cl
	goto ac
bz:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aI
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = a9
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	cl = 0
	goto m
bq:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cg)))
	fV = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aI = fU
	ch = fV
	goto br
bs:
	a9 = ch
	goto bt
bu:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ci = f4
	goto bv
bw:
	m.StepsLeft = b - 1
	f5 = Fn5024(m, aI, 27869648)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bz
	}
	ba = f5
	goto bx
by:
	f8 = *(*int32)(unsafe.Add(a, uint32(ba+248)))
	if f8 != 0 {
		goto bA
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ba+244)))
	cj = f9
bB:
	cl = cj
	goto m
bA:
	cj = a9
	goto bB
ad:
	aj = a8
	goto ae
af:
	if aj != 0 {
		cn = ai
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	aJ = c + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	gn = Fn10103(m, 3248, aJ)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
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
	cm = gn
	goto ai
aj:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cD = j
	G = base.B2i32(gr&-3 != 0)
	goto ap
al:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	co = base.B2i32(bb != -1)
	if co != 0 {
		cp = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
		aK = bb + cp
		aL = c + 12
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	bi = -1
	aQ = co
	goto d
an:
	ak = 0
	gu = m.G1
	if gu == 2 {
		goto bC
	}
	aM = aK
	aN = aL
	aO = ak
	aP = ak
	R = l
	cq = ak
bD:
	gF = m.G1
	if gF == 2 {
		goto bE
	}
	bc = ak
bF:
	gM = m.G1
	if gM == 0 {
		goto bG
	}
	F = cq
	cs = ak
bH:
	gO = m.G1
	if gO == 0 {
		goto bI
	}
	bd = R
bJ:
	gP = m.G1
	cu = 0
	if base.B2i32(gP == cu)|base.B2i32(bc == cu) != 0 {
		goto bK
	}
	be = bd
bL:
	gS = m.G1
	if gS == 0 {
		bg = be
		goto n
	}
	bf = be
bM:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(bc == 1) != 0 {
		goto bN
	}
	cy = bf
bO:
	bg = cy
n:
	gW = m.G1
	if gW == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g6 = m.G1
	if g6 == 1 {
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
	cC = cB
	goto ao
bC:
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
	cq = gE
	goto bD
p:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = cA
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
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	cB = 0
	goto o
bE:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bc = gL
	goto bF
bG:
	gN = m.G0
	cr = gN - 16
	m.G0 = cr
	F = cr
	cs = base.B2i32(R == 0)
	goto bH
bI:
	if cs != 0 {
		bf = R
		goto bM
	}
	cI = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cI)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		ho = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = ho
		ct = base.I32_wrap_i64(cI) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = ct
		bd = ct
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	bg = -1
	goto n
bK:
	cv = 0
	m.StepsLeft = b - 1
	gQ = Fn12363(m, aM, aN, aO, aP, F, cv)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cz = bd
		cA = cv
		goto p
	}
	be = gQ
	goto bL
bN:
	cw = 0
	m.StepsLeft = b - 1
	gU = Fn12363(m, aM, aN, aO, aP, cw, cw)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gV = m.G1
	if gV == cx {
		cz = bf
		cA = cx
		goto p
	}
	cy = gU
	goto bO
bP:
	m.G0 = F + 16
	cB = bg
	goto o
aq:
	bh = base.B2i32(0 < G)
	if 0 < G {
		bj = G
		cF = bh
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
	cE = g8
	goto as
au:
	aR = -1
	ha = base.B2i32(bj != aR)
	if bj != aR {
		bY = ha
		bZ = aR
		b0 = k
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
	cG = bm
	goto ay
az:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn6507(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, du, dv, dw, dx, dy, i, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, J, bT, al, bU, a4, a5, X, a6, a7, am, an, ao, dL int32
	var dM, dN, dO, dP, dQ, dR, o, dS, bV, bW, a8, j, dT, bX, Y, dU int32
	var dV, dW, dX, dY, Z, dZ, d0, d1, d2, d3, ap, bY, bZ, b0, b1, d4 int32
	var d5, d6, d7, d8, d9, ea, aq, eb, ec, b2, b3, b4, a9, ed, ee, aa int32
	var ab, ac, ar, ef, b5, as, eg, b6, eh, ei, ad, ej, b7, P, b8, ek int32
	var b9, at, el, em, ca, en, Q, eo, ba, ep, au, eq, er, bb, es, et int32
	var cb, eu, bc, bd, be, bf, ev, ew, ex, ey, ez, eA, ae, eB, eC, eD int32
	var cc, eE, c, eF, cd, eG, ce, eH, av, R, p, q, eI, eJ, aw, eK int32
	var bg, eL, eM, eN, eO, eP, ax, eQ, eR, eS, eT, bh, ay, cf, cg, eU int32
	var eV, eW, eX, eY, eZ, e0, ch, e1, e2, bi, ci, bj, bk, e3, cj, ck int32
	var e4, e5, cl, e6, e7, e8, e9, fa, fb, fc, az, fd, fe, ff, cm, cn int32
	var fg, bl, fh, co, cp, cq, cr, cs, f, ct, fi, r, s, t, L, aA int32
	var S, l, fj, af, fk, fl, fm, fn, fo, aB, fp, fq, fr, fs, K, cu int32
	var cv, cw, ft, fu, fv, fw, fx, fy, fz, bm, fA, aC, fB, cx, aD, bn int32
	var bo, fC, cy, cz, bp, aE, fD, cA, bq, fE, cB, fF, fG, br, fH, fI int32
	var fJ, cC, cD, bs, fK, cE, fL, cF, cG, cH, fM, fN, fO, fP, fQ, fR int32
	var aF, fS, fT, fU, fV, fW, bt, fX, ag, fY, cI, fZ, f0, f1, bu, f2 int32
	var cJ, f3, cK, g, aG, f4, f5, aH, f6, f7, cL, cM, bv, aI, f8, f9 int32
	var ga, ah, gb, cN, bw, cO, aJ, bx, gc, gd, ge, by, gf, aK, gg, bz int32
	var gh, gi, gj, gk, gl, aL, gm, gn, gp, gq, h, bA, bB, cP, gr, gs int32
	var gt, gu, gv, gw, gx, ai, gy, aj, gz, gA, aM, aN, cQ, cR, gB, cS int32
	var gC, gD, gE, cT, T, gF, gG, gH, cU, gI, bC, gJ, U, ak, gK, gL int32
	var gM, cV, cW, gN, gO, bD, gP, gQ, gR, aO, aP, aQ, gS, gT, gU, gV int32
	var gW, gX, aR, gY, gZ, g0, cX, g1, u, cY, cZ, g2, aS, g3, g4, g5 int32
	var bE, g6, c0, g7, c1, c2, bF, bG, g8, g9, ha, aT, aU, N, hb, hc int32
	var hd, he, hf, hg, aV, hh, hi, hj, hk, aW, bH, bI, bJ, hl, hm, hn int32
	var ho, hp, hq, hr, hs, c3, c4, ht, hu, c5, hv, hw, hx, hy, hz, hA int32
	var hB, aX, hC, hD, hE, c6, hF, V, c7, hG, W, hH, hI, hJ, hK, c8 int32
	var bK, hL, c9, hM, bL, da, aY, aZ, a0, a1, hN, db, dc, dd, de, hO int32
	var df, hP, hQ, hR, hS, hT, hU, hV, dg, hW, hX, hY, hZ, h0, h1, h2 int32
	var dh, h3, h4, bM, h5, di, dj, h6, h7, h8, h9, ia, ib, ic, dk, id int32
	var ie, ig, ih, ii, ij, ik, v, w, x, y, z, A, B, C, D, E int32
	var F, G, il, im, in, io, ip, iq, k, ir, is, it int32
	var dl, iu, iv, bN, bO, iw, ix, bP, bQ, d, e, iy, dm, dn, bR, do int64
	var dp, O, dq, iz, bS, dr, a2, a3, ds, dt, H, I int64
	n = 0
	dl = 0
	du = m.G1
	if du == 2 {
		goto n
	}
	J = l0
	bT = n
	al = n
	bU = n
	a4 = n
	a5 = n
	bN = dl
	bO = dl
	X = n
	a6 = n
	a7 = n
	am = n
	an = n
	ao = n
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
	a8 = bT
	j = bU
s:
	dT = m.G1
	bX = 0
	if base.B2i32(dT == bX)|base.B2i32(o == bX) != 0 {
		goto t
	}
	c = a4
u:
	eF = m.G1
	if eF == 0 {
		goto v
	}
	av = a8
	R = a5
	bP = bN
	bQ = bO
	p = a6
	q = a7
w:
	eI = m.G1
	if eI == 0 {
		goto x
	}
	aw = av
y:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	bl = aw
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	cq = R
	cr = X
C:
	cs = bl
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
	aA = cs
	S = al
	d = bP
	e = bQ
	l = ao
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
	bt = aA
J:
	fX = m.G1
	if fX == 0 {
		goto K
	}
	ag = bt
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
	aG = cK
U:
	f4 = m.G1
	if f4 == 0 {
		goto V
	}
	aH = S
W:
	f6 = m.G1
	if f6 == 0 {
		goto X
	}
	bv = aG
	aI = aH
Y:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ah = bv
aa:
	gb = m.G1
	if gb == 0 {
		goto ab
	}
	aJ = ah
	bx = aI
ac:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(o == 5) != 0 {
		goto ad
	}
	by = bx
ae:
	gf = m.G1
	if gf == 0 {
		goto af
	}
	aK = aJ
ag:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(o == 6) != 0 {
		goto ah
	}
	u = aK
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
	aS = cZ
am:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bE = aS
ao:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	c1 = u
	c2 = bE
	dp = d
aq:
	bF = c1
	bG = c2
	O = dp
h:
	g8 = m.G1
	if g8 == 0 {
		goto ar
	}
	aT = bF
	aU = bG
	N = l
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(o == 8) != 0 {
		goto at
	}
	V = aT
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
		bK = V >> (uint(c7) % 32)
		goto ax
	}
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(o == 9) != 0 {
		goto ay
	}
	c8 = V
az:
	bK = c8
ax:
	hL = m.G1
	if hL == 0 {
		goto aA
	}
	da = bK
	dr = e
aB:
	aY = g
	aZ = da
	a0 = W
	a2 = O
	a3 = dr
	a1 = N
d:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	db = aY
	dc = aZ
	dd = a0
	ds = a2
	dt = a3
	de = a1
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
	bT = dK
	al = dA
	bU = dB
	a4 = dC
	a5 = dD
	bN = iu
	bO = iv
	X = dE
	a6 = dF
	a7 = dG
	am = dH
	an = dI
	ao = dJ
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
	bV = m.G0
	bW = bV - 32
	m.G0 = bW
	a8 = bV
	j = bW
	goto s
t:
	Y = 0
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	ap = 16384
	bY = Y
	bZ = Y
	b0 = Y
	b1 = Y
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
	aa = bY
	ab = bZ
	ac = b0
	ar = b1
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
	as = ap
aO:
	eg = m.G1
	b6 = 0
	if base.B2i32(eg == b6)|base.B2i32(aq == b6) != 0 {
		goto aP
	}
	ad = aa
aQ:
	ej = m.G1
	if ej == 0 {
		goto aR
	}
	P = as
	b8 = ad
aS:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	at = b8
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
	ba = ab
aY:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aq == 2) != 0 {
		goto aZ
	}
	bb = P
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
		w = a8
		x = al
		y = a4
		z = a5
		H = bN
		I = bO
		A = X
		B = a6
		C = a7
		D = am
		E = an
		F = ao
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
	bY = d3
	bZ = d0
	b0 = d1
	b1 = d2
	goto aI
e:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bf
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bc
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = be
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
	b2 = ec - 16
	m.G0 = b2
	b3 = ap + 17
	b4 = 24
	if uint32(b4) < uint32(b3) {
		goto a5
	}
	a9 = b4
a6:
	m.StepsLeft = b - 1
	ed = Fn5695(m, a9)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = base.B2i32(ed == 0)
	ab = a9
	ac = b2
	ar = ee
	goto aM
a5:
	a9 = b3
	goto a6
aN:
	if aa != 0 {
		P = ap
		b8 = aa
		goto aS
	}
	m.StepsLeft = b - 1
	b5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b5
	as = b5
	goto aO
aP:
	m.StepsLeft = b - 1
	eh = Fn5541(m, as, ar, 5, ab)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bc = as
		bd = aa
		be = ab
		bf = 0
		goto e
	}
	ad = eh
	goto aQ
aR:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+16))) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b7
	cb = ad
	goto a3
aT:
	m.StepsLeft = b - 1
	b9 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b9
	at = b9
	goto aU
aV:
	m.StepsLeft = b - 1
	em = Fn5541(m, at, ar, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ca = 1
	en = m.G1
	if en == ca {
		bc = P
		bd = at
		be = ab
		bf = ca
		goto e
	}
	Q = em
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = P
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	ba = Q + 16
	goto aY
aZ:
	au = 1
	m.StepsLeft = b - 1
	eq = Fn5743(m, au, P, au, au)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == au {
		bc = P
		bd = Q
		be = ba
		bf = 2
		goto e
	}
	bb = eq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(et)
	goto a2
a4:
	m.G0 = ac + 16
	cc = cb
	goto i
v:
	iw = *(*int64)(unsafe.Add(a, uint32(J+24)))
	cd = J + 16
	ix = *(*int64)(unsafe.Add(a, uint32(cd)))
	eG = *(*int32)(unsafe.Add(a, _consts[70]))
	ce = J + 32
	eH = *(*int32)(unsafe.Add(a, uint32(ce)))
	av = eH
	R = eG
	bP = iw
	bQ = ix
	p = cd
	q = ce
	goto w
x:
	if av != 0 {
		cs = av
		f = R
		ct = X
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = eJ
	goto y
z:
	bg = 0
	eL = m.G1
	if eL == 2 {
		goto a7
	}
	bh = aw
	ay = R
	cf = bg
	cg = bg
a8:
	eU = m.G1
	if eU == 2 {
		goto a9
	}
	ch = bg
ba:
	e1 = m.G1
	if e1 == 0 {
		goto bb
	}
	bj = cf
	bk = cg
bc:
	e3 = m.G1
	cj = 0
	if base.B2i32(e3 == cj)|base.B2i32(ch == cj) != 0 {
		goto bd
	}
	cl = ay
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
		w = aw
		x = al
		y = c
		z = R
		H = bP
		I = bQ
		A = X
		B = p
		C = q
		D = am
		E = an
		F = ao
		G = cn
		goto a
	}
	bl = cm
	goto A
a7:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	eR = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bh = eQ
	ay = eR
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
	az = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bh
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bj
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
	bi = e2 - 16
	m.G0 = bi
	ci = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ci
	bj = ci
	bk = bi
	goto bc
bd:
	ck = 0
	m.StepsLeft = b - 1
	e4 = Fn10785(m, bj, bh, ay, ck)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bg
	}
	cl = e4
	goto be
bf:
	m.G0 = bk + 16
	cm = cl
	goto j
B:
	co = *(*int32)(unsafe.Add(a, _consts[71]))
	if bl != 0 {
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
	bm = af
bm:
	fA = m.G1
	if fA == 0 {
		goto bn
	}
	cx = af
	aD = cu
	bn = cv
	bo = cw
bo:
	fC = m.G1
	if fC == 0 {
		goto bp
	}
	bp = aD
	aE = bo
bq:
	fD = m.G1
	if aE != 0 {
		goto br
	}
	cA = 1
bs:
	bq = 0
	fE = m.G1
	if base.B2i32(fE == bq)|base.B2i32(bm == bq) != 0 {
		goto bt
	}
	cB = bq
bu:
	if cB != 0 {
		goto bv
	}
	br = bp
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	cC = aE
by:
	cD = br
	bs = cC
bz:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(bm == 1) != 0 {
		goto bA
	}
b:
	fV = m.G1
	if fV == 1 {
		v = L
		w = aA
		x = S
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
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
	aB = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aB)))
	fq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(aB)+12))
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
	aF = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = K
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bn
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
	bm = fz
	goto bm
bn:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if aC&8192 == 0 {
		goto b
	}
	if K == 0 {
		goto b
	}
	if K&3 != 0 {
		goto b
	}
	if aC&1073745920 == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cx = base.B2i32(uint32(aC&532676608) < 12582912)
	aD = aC
	bn = fB
	bo = 1
	goto bo
bp:
	if cx != 0 {
		cD = aD
		bs = bo
		goto bz
	}
	cy = 127
	cz = int32(uint32(aD)>>22) & cy
	bp = cz
	aE = base.B2i32(cz != cy)
	goto bq
br:
	cA = fD
	goto bs
bt:
	cB = cA
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn4504(m, K)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cF = bp
		cG = aE
		cH = 0
		goto k
	}
	br = fF
	goto bw
bx:
	m.StepsLeft = b - 1
	fI = Fn4511(m, br)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+12)))
	cC = fJ
	goto by
bA:
	m.StepsLeft = b - 1
	Fn9402(m, K, bn, 0, bs)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fL = m.G1
	if fL == cE {
		cF = cD
		cG = bs
		cH = cE
		goto k
	}
	goto b
I:
	iy = *(*int64)(unsafe.Add(a, uint32(p)))
	bt = base.B2i32(0 <= iy)
	goto J
K:
	if bt == 0 {
		g = L
		aG = 16384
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
	bu = L
bC:
	f2 = m.G1
	if f2 == 0 {
		aY = bu
		aZ = ag
		a0 = S
		a2 = d
		a3 = e
		a1 = l
		goto d
	}
	cJ = bu
	goto P
bB:
	m.StepsLeft = b - 1
	f0 = Fn9415(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		v = L
		w = ag
		x = S
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 3
		goto a
	}
	bu = f0
	goto bC
Q:
	cK = ag
	goto T
R:
	dn = dm
	goto S
V:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = f5
	goto W
X:
	if aH != 0 {
		aJ = aG
		bx = aH
		goto ac
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	cL = 1
	cM = aG<<(uint(cL)%32) | cL
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	bv = cM
	aI = f7
	goto Y
Z:
	m.StepsLeft = b - 1
	f9 = Fn10772(m, aI, f, 2, j)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		v = g
		w = bv
		x = aI
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 4
		goto a
	}
	ah = f9
	goto aa
ab:
	cN = *(*int32)(unsafe.Add(a, _consts[71]))
	bw = base.B2i32(f != cN)
	if f != cN {
		bF = ah
		bG = bw
		O = d
		goto h
	}
	cO = base.B2i32(ah != 2)
	if ah != 2 {
		bF = cO
		bG = bw
		O = d
		goto h
	}
	aY = g
	aZ = cO
	a0 = bw
	a2 = d
	a3 = e
	a1 = l
	goto d
ad:
	m.StepsLeft = b - 1
	gd = Fn9415(m, c, 16384)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		v = g
		w = aJ
		x = bx
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 5
		goto a
	}
	by = gd
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	aK = j + 8
	goto ag
ah:
	bz = 0
	gh = m.G1
	if gh == 2 {
		goto bD
	}
	h = c
	bA = 3252
	bB = aK
	cP = bz
bE:
	gr = m.G1
	if gr == 2 {
		goto bF
	}
	ai = bz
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
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM&2048 != 0 {
		U = h
		ak = aM
		goto f
	}
	aN = aM
	cQ = base.B2i32(aM&16415 != 16389)
bK:
	if cQ != 0 {
		goto bL
	}
	cR = 1
bM:
	if cR != 0 {
		goto bN
	}
	T = aN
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
	bC = h
bS:
	gJ = m.G1
	if gJ == 0 {
		goto bT
	}
	U = bC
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
	bD = cV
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
		w = aK
		x = by
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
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
	aL = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aL)))
	gn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	h = gm
	bA = gn
	bB = gp
	cP = gq
	goto bE
c:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aQ
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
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
	aN = aj
	cQ = bz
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
	Fn9456(m, h)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		aO = h
		aP = aN
		aQ = 0
		goto c
	}
	goto b4
b5:
	cT = aN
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
	gH = Fn5194(m, bA, bB, 3229, h)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gI = m.G1
	if gI == cU {
		aO = h
		aP = T
		aQ = cU
		goto c
	}
	bC = gH
	goto bS
bT:
	cX = bC
	goto l
bU:
	m.StepsLeft = b - 1
	Fn5120(m, U)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aO = U
		aP = ak
		aQ = 2
		goto c
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	gO = *(*int32)(unsafe.Add(a, _consts[9]))
	bD = gO
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4979(m, bD, 25250188, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		aO = bD
		aP = cW
		aQ = 3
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
	aS = by
	goto am
an:
	m.StepsLeft = b - 1
	g4 = Fn9415(m, c, aS)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		v = g
		w = u
		x = aS
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 7
		goto a
	}
	bE = g4
	goto ao
ap:
	if u < 0 {
		aY = g
		aZ = u
		a0 = bE
		a2 = d
		a3 = e
		a1 = l
		goto d
	}
	c0 = base.B2i32(u == 0)
	if u == 0 {
		db = g
		dc = u
		dd = c0
		ds = d
		dt = e
		de = l
		goto aD
	}
	bR = 0
	g7 = base.B2i32(d < bR)
	if d < bR {
		goto b7
	}
	do = base.I64_extend_i32_u(u)
b8:
	c1 = g7
	c2 = c0
	dp = d + do
	goto aq
b7:
	do = bR
	goto b8
ar:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	ha = *(*int32)(unsafe.Add(a, _consts[72]))
	aT = g9
	aU = ha
	N = j + 8
	goto as
at:
	hc = m.G1
	if hc == 2 {
		goto b9
	}
	aW = aT
	bH = aU
	bI = 1
	bJ = N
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
	c5 = aW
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
		w = aT
		x = aU
		y = c
		z = f
		H = O
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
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
	aV = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aV)))
	hi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = hh
	bH = hi
	bI = hj
	bJ = hk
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
	aX = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bJ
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
	ht = Fn10805(m, aW, bH, bI, bJ, c4)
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
	W = aU
	goto aw
ay:
	m.StepsLeft = b - 1
	hJ = Fn7346(m, V)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		v = g
		w = V
		x = W
		y = c
		z = f
		H = O
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
		G = 9
		goto a
	}
	c8 = hJ
	goto az
aA:
	dq = base.I64_extend_i32_s(bK)
	iz = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = dq + iz
	bS = e - dq
	c9 = *(*int32)(unsafe.Add(a, _consts[71]))
	hM = base.B2i32(f != c9)
	if f != c9 {
		L = g
		aA = hM
		S = W
		d = O
		e = bS
		l = N
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if bL != 0 {
		L = g
		aA = bL
		S = W
		d = O
		e = bS
		l = N
		goto g
	}
	da = bL
	dr = bS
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
	bM = dg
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
		H = ds
		I = dt
		A = r
		B = p
		C = q
		D = s
		E = t
		F = de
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
	*(*int32)(unsafe.Add(a, uint32(ie))) = bM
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
	h4 = *(*int32)(unsafe.Add(a, _consts[73]))
	bM = h4
	goto cm
cn:
	dj = 0
	m.StepsLeft = b - 1
	Fn4979(m, bM, 25292253, dj)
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
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cb, cc, cd, ce, cf, r, cg, ch, ci, cj, ck, cl, d, e, n int32
	var aA, bj, G, cm, cn, co, cp, cq, cr, cs, f, ct, cu, bk, c, cv int32
	var bl, H, cw, cx, cy, cz, cA, I, cB, cC, cD, cE, aB, bm, bn, bo int32
	var cF, cG, cH, cI, cJ, cK, cL, aC, cM, cN, aD, aE, cO, bp, aF, bq int32
	var br, bs, cP, bt, u, aG, v, J, aH, K, cQ, cR, bu, cS, cT, cU int32
	var bv, bw, aI, L, aJ, cV, N, aK, aL, cW, bx, cX, cY, by, cZ, bz int32
	var aM, c0, aN, bA, c1, bB, O, c2, bC, bD, bE, bF, c3, c4, c5, c6 int32
	var c7, c8, P, c9, da, db, w, dc, Q, dd, R, x, de, df, bG, dg int32
	var S, dh, di, T, U, dj, dk, dl, bH, dm, V, W, bI, s, o, dn int32
	var do, dp, X, dq, dr, ds, dt, du, Y, dv, dw, dx, dy, aO, bJ, bK int32
	var bL, dz, dA, dB, dC, dD, dE, dF, aP, dG, dH, aQ, aR, dI, bM, aS int32
	var bN, bO, bP, dJ, bQ, y, aT, z, Z, aU, aa, dK, dL, bR, dM, dN int32
	var dO, bS, bT, aV, ab, aW, dP, ac, aX, aY, dQ, bU, dR, dS, bV, dT int32
	var bW, aZ, dU, a0, bX, dV, bY, ad, dW, bZ, b0, b1, b2, dX, dY, dZ int32
	var d0, d1, d2, ae, d3, d4, d5, A, d6, af, d7, ag, B, d8, d9, ea int32
	var ah, eb, ec, ai, aj, ed, ee, ef, b3, eg, a1, C, ak, eh, b4, ei int32
	var b5, a2, a3, a4, ej, ek, al, el, em, en, b6, a5, a6, a7, eo, ep int32
	var am, eq, er, es, a8, an, D, E, et, eu, ao, ev, ew, ex, b7, a9 int32
	var ba, bb, ey, ez, ap, eA, eB, eC, b8, bc, bd, be, eD, eE, aq, eF int32
	var eG, eH, ar, as, bf, bg, eI, eJ, bh, bi, eK, eL, eM, g, h, i int32
	var j, k, l, eN, eO, eP, eQ, eR, eS, t, eT, eU, eV int32
	var p, q, at, au, av, aw, ax, ay, az, b9, ca int64
	F = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	d = l0
	e = l1
	n = l2
	aA = F
	bj = F
	G = F
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	f = F
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	c = bj
o:
	cv = m.G1
	bl = 0
	if base.B2i32(cv == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
	Q = aA
q:
	dd = m.G1
	if dd == 0 {
		goto r
	}
	R = Q
	x = G
s:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	S = R
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	T = S
	U = x
w:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bH = T
y:
	dm = m.G1
	if dm == 0 {
		goto z
	}
	s = bH
	o = U
A:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	af = n
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	ag = af
	B = s
G:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ah = ag
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	ai = ah
	aj = B
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	b3 = d
M:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	b5 = b3
	a2 = ai
	a3 = aj
	a4 = o
O:
	ej = m.G1
	if ej == 0 {
		goto P
	}
	al = b5
Q:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	b6 = al
	a5 = a2
	a6 = a3
	a7 = a4
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	am = b6
W:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	a8 = am
	an = a5
	D = a6
	E = a7
f:
	et = m.G1
	if et == 0 {
		goto aa
	}
	ao = a8
ab:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	ex = m.G1
	if ex == 0 {
		goto ae
	}
	b7 = ao
	a9 = an
	ba = D
	bb = E
af:
	ey = m.G1
	if ey == 0 {
		goto ag
	}
	ap = b7
ah:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	b8 = ap
	bc = a9
	bd = ba
	be = bb
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	aq = b8
an:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	eH = m.G1
	if eH == 0 {
		goto aq
	}
	ar = aq
	as = bc
	bf = bd
	bg = be
g:
	eI = m.G1
	if eI == 0 {
		goto ar
	}
	bh = ar
	bi = e
as:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eM = m.G1
	if eM == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = cg
	e = cl
	n = ch
	aA = ci
	bj = cj
	G = ck
	goto k
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = l
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	m.StepsLeft = b
	return
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	f = cs
	goto m
n:
	cu = m.G0
	bk = cu + -64
	m.G0 = bk
	c = bk
	goto o
p:
	H = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	aB = d
	bm = H
	bn = H
	bo = H
ax:
	cF = m.G1
	if cF == 2 {
		goto ay
	}
	aC = H
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	aD = bm
	aE = bo
aB:
	cO = m.G1
	if aE != 0 {
		goto aC
	}
	bp = 1
aD:
	if bp == 0 {
		O = aD
		goto d
	}
	aF = aB
	bq = aD
	br = bn
	bs = aE
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto aF
	}
	v = aF
	J = bq
	aH = br
	K = bs
aG:
	cQ = m.G1
	if cQ == 0 {
		goto aH
	}
aI:
	cR = m.G1
	bu = 0
	if base.B2i32(cR == bu)|base.B2i32(aC == bu) != 0 {
		goto aJ
	}
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
	aI = J
	L = aH
	aJ = K
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	aL = aI
aQ:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(aC == 1) != 0 {
		goto aR
	}
aS:
	cY = m.G1
	if cY == 0 {
		goto aT
	}
	by = aL
aU:
	cZ = m.G1
	if cZ == 0 {
		goto aV
	}
	bB = by
aW:
	O = bB
d:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		g = d
		h = e
		i = n
		j = aA
		k = G
		l = 0
		goto a
	}
	Q = w
	goto q
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aB = cB
	bm = cC
	bn = cE
	bo = cD
	goto ax
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bF
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bD
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	w = 0
	goto b
ay:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = cL
	goto az
aA:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cN & 128
	goto aB
aC:
	bp = cO
	goto aD
aF:
	bt = 0
	u = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if u == 2 {
		O = bt
		goto d
	}
	if u == 0 {
		goto aY
	}
	if u&3 != 0 {
		goto aZ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG&2048 != 0 {
		goto a0
	}
	v = u
	J = bt
	aH = aG
	K = aG&31 - 5
	goto aG
aY:
	w = 1
	goto b
aZ:
	w = 1
	goto b
a0:
	w = 1
	goto b
aH:
	switch K {
	case 0:
		O = J
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5020(m, v, 25218719)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		bC = J
		bD = aH
		bE = K
		bF = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bw = bv & -2
	aI = bw
	L = bv
	aJ = bw
	goto aO
aP:
	N = aI
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27749872 {
		by = N
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if aK != 0 {
		N = aK
		goto a1
	}
	aL = aK
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5019(m, aJ, 27749872)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cX = m.G1
	if cX == bx {
		bC = aL
		bD = L
		bE = aJ
		bF = bx
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bz = v + 20
	aM = 1
	if L&aM == 0 {
		goto a2
	}
	aN = bz
a3:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	c1 = base.B2i32(bA&128 == 0)
	if bA&128 == 0 {
		aF = aN
		bq = aM
		br = L
		bs = c1
		goto aE
	}
	bB = aM
	goto aW
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	aN = c0
	goto a3
aX:
	w = O
	goto b
r:
	if Q != 0 {
		b5 = d
		a2 = n
		a3 = Q
		a4 = G
		goto O
	}
	R = c + 32
	x = c + 60
	goto s
t:
	m.StepsLeft = b - 1
	df = Fn6536(m, d, R, x)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dg = m.G1
	if dg == bG {
		g = d
		h = e
		i = n
		j = R
		k = x
		l = bG
		goto a
	}
	S = df
	goto u
v:
	di = base.B2i32(S == 0)
	if S == 0 {
		b6 = d
		a5 = n
		a6 = di
		a7 = x
		goto U
	}
	T = c + 52
	U = c + 48
	goto w
x:
	m.StepsLeft = b - 1
	dk = Fn6536(m, d, T, U)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = d
		h = e
		i = n
		j = T
		k = U
		l = 2
		goto a
	}
	bH = dk
	goto y
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = W + 16
	if uint32(bI) < uint32(W) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	if uint32(V) < uint32(bI) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	s = c + 32
	o = V
	goto A
B:
	m.StepsLeft = b - 1
	Fn7377(m, s, n)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 3
		goto a
	}
	goto C
D:
	X = 0
	dq = m.G1
	if dq == 2 {
		goto a4
	}
	aO = d
	bJ = X
	bK = X
	bL = X
a5:
	dz = m.G1
	if dz == 2 {
		goto a6
	}
	aP = X
a7:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	aQ = bJ
	aR = bL
a9:
	dI = m.G1
	if aR != 0 {
		goto ba
	}
	bM = 1
bb:
	if bM == 0 {
		ad = aQ
		goto e
	}
	aS = aO
	bN = aQ
	bO = bK
	bP = aR
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto bd
	}
	z = aS
	Z = bN
	aU = bO
	aa = bP
be:
	dK = m.G1
	if dK == 0 {
		goto bf
	}
bg:
	dL = m.G1
	bR = 0
	if base.B2i32(dL == bR)|base.B2i32(aP == bR) != 0 {
		goto bh
	}
bi:
	dN = m.G1
	if dN == 0 {
		goto bj
	}
bk:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
	aV = Z
	ab = aU
	aW = aa
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
	aY = aV
bo:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aP == 1) != 0 {
		goto bp
	}
bq:
	dS = m.G1
	if dS == 0 {
		goto br
	}
	bV = aY
bs:
	dT = m.G1
	if dT == 0 {
		goto bt
	}
	bY = bV
bu:
	ad = bY
e:
	dW = m.G1
	if dW == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 4
		goto a
	}
	af = A
	goto E
a4:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aO = dv
	bJ = dw
	bK = dy
	bL = dx
	goto a5
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	A = 0
	goto c
a6:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aP = dF
	goto a7
a8:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aO+8))))
	aQ = 1
	aR = dH & 128
	goto a9
ba:
	bM = dI
	goto bb
bd:
	bQ = 0
	y = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if y == 2 {
		ad = bQ
		goto e
	}
	if y == 0 {
		goto bw
	}
	if y&3 != 0 {
		goto bx
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if aT&2048 != 0 {
		goto by
	}
	z = y
	Z = bQ
	aU = aT
	aa = aT&31 - 5
	goto be
bw:
	A = 1
	goto c
bx:
	A = 1
	goto c
by:
	A = 1
	goto c
bf:
	switch aa {
	case 0:
		ad = Z
		goto e
	default:
	case 7:
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5020(m, z, 25218719)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bZ = Z
		b0 = aU
		b1 = aa
		b2 = 0
		goto i
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bS = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bT = bS & -2
	aV = bT
	ab = bS
	aW = bT
	goto bm
bn:
	ac = aV
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 27749872 {
		bV = ac
		goto bs
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aX != 0 {
		ac = aX
		goto bz
	}
	aY = aX
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5019(m, aW, 27749872)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dR = m.G1
	if dR == bU {
		bZ = aY
		b0 = ab
		b1 = aW
		b2 = bU
		goto i
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bW = z + 20
	aZ = 1
	if ab&aZ == 0 {
		goto bA
	}
	a0 = bW
bB:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a0+8))))
	dV = base.B2i32(bX&128 == 0)
	if bX&128 == 0 {
		aS = a0
		bN = aZ
		bO = ab
		bP = dV
		goto bc
	}
	bY = aZ
	goto bu
bA:
	dU = *(*int32)(unsafe.Add(a, uint32(bW)))
	a0 = dU
	goto bB
bv:
	A = ad
	goto c
F:
	if af != 0 {
		b7 = d
		a9 = af
		ba = s
		bb = o
		goto af
	}
	ag = c + 60
	B = c + 56
	goto G
H:
	m.StepsLeft = b - 1
	d9 = Fn6536(m, d, ag, B)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = e
		i = ag
		j = B
		k = o
		l = 5
		goto a
	}
	ah = d9
	goto I
J:
	ec = base.B2i32(ah == 0)
	if ah == 0 {
		b8 = d
		bc = ec
		bd = B
		be = o
		goto al
	}
	ai = c + 52
	aj = c + 48
	goto K
L:
	m.StepsLeft = b - 1
	ee = Fn6536(m, d, ai, aj)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = d
		h = e
		i = ai
		j = aj
		k = o
		l = 6
		goto a
	}
	b3 = ee
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = C + 16
	if uint32(ak) < uint32(C) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	if uint32(a1) < uint32(ak) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)+32))
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	at = 56
	au = 8
	av = 4278190080
	aw = 24
	ax = 16711680
	ay = 40
	az = 65280
	b9 = int64(uint64(q)>>(uint(au)%64))&av | int64(uint64(q)>>(uint(aw)%64))&ax | (int64(uint64(q)>>(uint(ay)%64))&az | int64(uint64(q)>>(uint(at)%64))) | (q&ax<<(uint(aw)%64) | q&av<<(uint(au)%64) | (q<<(uint(at)%64) | q&az<<(uint(ay)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b9
	ca = int64(uint64(p)>>(uint(au)%64))&av | int64(uint64(p)>>(uint(aw)%64))&ax | (int64(uint64(p)>>(uint(ay)%64))&az | int64(uint64(p)>>(uint(at)%64))) | (p&ax<<(uint(aw)%64) | p&av<<(uint(au)%64) | (p&az<<(uint(ay)%64) | p<<(uint(at)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ca
	eh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b4 = eh + C
	*(*int64)(unsafe.Add(a, uint32(b4))) = b9
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = ca
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 16
	m.G0 = c - -64
	m.StepsLeft = b
	return
P:
	ek = *(*int32)(unsafe.Add(a, _consts[74]))
	al = ek
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, al, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = al
		h = e
		i = a2
		j = a3
		k = a4
		l = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ep = *(*int32)(unsafe.Add(a, _consts[75]))
	am = ep
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, am, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = am
		h = e
		i = a5
		j = a6
		k = a7
		l = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	eu = *(*int32)(unsafe.Add(a, _consts[19]))
	ao = eu
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, ao, 25357799, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = ao
		h = e
		i = an
		j = D
		k = E
		l = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ez = *(*int32)(unsafe.Add(a, _consts[74]))
	ap = ez
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = ap
		h = e
		i = a9
		j = ba
		k = bb
		l = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eE = *(*int32)(unsafe.Add(a, _consts[75]))
	aq = eE
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aq
		h = e
		i = bc
		j = bd
		k = be
		l = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	eJ = *(*int32)(unsafe.Add(a, _consts[19]))
	bh = eJ
	bi = c + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn4979(m, bh, 25357799, bi)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		g = bh
		h = bi
		i = as
		j = bf
		k = bg
		l = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, i, h, J, ac, F, N, O int32
	var av, aw, P, ad, ax, Q, R, ay, ae, S, T, by, bz, bA, bB, bC int32
	var bD, bE, p, bF, bG, az, bH, bI, bJ, bK, af, U, ag, G, r, bL int32
	var aA, bM, bN, d, bO, bP, aB, aC, aD, ah, bQ, bR, V, ai, aj, bS int32
	var bT, aE, aF, f, aG, n, j, aH, aI, ak, k, K, al, q, bU, bV int32
	var W, bW, aJ, bX, bY, bZ, aK, b0, aL, b1, X, o, l, b2, aM, b3 int32
	var aN, b4, b5, H, b6, aO, Y, b7, aP, b8, b9, s, ca, am, cb, Z int32
	var cc, aQ, cd, ce, I, cf, an, ao, aa, ap, cg, ch, aR, ci, cj, L int32
	var ck, aq, cl, aS, aT, ar, as, at, cm, aU, ab, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, cn, co, au, cp, cq, cr, a8, a9 int32
	var t, u, v, w, x, y, z, A, B, C, D, E, cs, ct, cu, cv int32
	var cw, cx, e, cy, cz, cA int32
	var ba int64
	g = 0
	bb = m.G1
	if bb == 2 {
		goto b
	}
	i = l0
	h = l1
	J = l2
	ac = l3
	F = l4
	N = l5
	O = l6
	av = g
	aw = g
	P = g
	ad = g
	ax = g
	Q = g
	R = g
	ay = g
	ae = g
	S = g
	T = g
c:
	by = m.G1
	if by == 2 {
		goto d
	}
	p = g
e:
	bF = m.G1
	if bF == 0 {
		goto f
	}
	U = av
	ag = aw
	G = ax
	r = ay
g:
	bL = m.G1
	aA = 0
	if base.B2i32(bL == aA)|base.B2i32(p == aA) != 0 {
		goto h
	}
	d = ad
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	V = U
	ai = ag
	aj = ae
k:
	bS = m.G1
	if bS == 0 {
		goto l
	}
	aF = V
	f = ai
	aG = G
	n = aj
	j = S
	aH = T
m:
	aI = aF
	ak = P
	k = aG
	K = Q
	al = R
	q = aH
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto o
	}
	W = aI
p:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	X = W
	o = ak
	l = al
t:
	b2 = m.G1
	if N != 0 {
		goto u
	}
	aM = 1
v:
	if aM != 0 {
		goto w
	}
	ao = X
	aa = o
	ap = K
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 5) != 0 {
		goto A
	}
	L = aa
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aS = l
D:
	aT = ao
	ar = L
	as = ap
	at = aS
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	aW = aT
	aX = k
	aY = q
G:
	aZ = aW
	a0 = f
	a1 = ar
	a2 = aX
	a3 = as
	a4 = at
	a5 = n
	a6 = j
	a7 = aY
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	au = h
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 6) != 0 {
		goto K
	}
L:
	cr = m.G1
	if cr == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
b:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 72
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bg
	h = bx
	J = bh
	ac = bi
	F = bj
	N = bk
	O = bl
	av = bm
	aw = bn
	P = bo
	ad = bq
	ax = bp
	Q = bs
	R = br
	ay = bt
	ae = bu
	S = bv
	T = bw
	goto c
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = E
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = D
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 72
	m.StepsLeft = b
	return
d:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	p = bE
	goto e
f:
	bG = m.G0
	az = bG - 32
	m.G0 = az
	bH = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bJ&16 != 0 {
		goto O
	}
	af = 0
P:
	U = af + 44
	ag = af
	G = bI
	r = az
	goto g
O:
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	af = bK
	goto P
h:
	m.StepsLeft = b - 1
	bM = Fn6676(m, U, 36)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		t = h
		u = U
		v = ag
		w = P
		x = ad
		y = G
		z = Q
		A = R
		B = ae
		C = S
		D = T
		E = 0
		goto a
	}
	d = bM
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aB = bP + 68
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	ba = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ba
	*(*int64)(unsafe.Add(a, uint32(d+16))) = ba
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aC
	ah = d + 32
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bR = bQ & 192
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bR)
	V = base.B2i32(uint32(h) < 2)
	ai = ah
	aj = aD
	goto k
l:
	if V != 0 {
		aZ = V
		a0 = ai
		a1 = P
		a2 = G
		a3 = Q
		a4 = R
		a5 = aj
		a6 = S
		a7 = T
		goto H
	}
	bT = base.B2i32(G&65535 == 4)
	if G&65535 == 4 {
		goto Q
	}
	aE = 21
R:
	aF = bT
	f = F + 12
	aG = J
	n = aE
	j = d + 28
	aH = 1
	goto m
Q:
	aE = 15
	goto R
o:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	W = bV
	goto p
q:
	m.StepsLeft = b - 1
	Fn6720(m, i, W, F, 0, O)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bX = m.G1
	if bX == aJ {
		t = h
		u = W
		v = f
		w = ak
		x = d
		y = k
		z = K
		A = al
		B = n
		C = j
		D = q
		E = aJ
		goto a
	}
	goto r
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	aK = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(k+aK)))
	aL = b0 + aK
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = aL
	o = b1
	l = bZ
	goto t
u:
	aM = b2
	goto v
w:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 2) != 0 {
		goto S
	}
	H = K
T:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	Y = X
V:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(p == 3) != 0 {
		goto W
	}
	s = H
X:
	ca = m.G1
	if ca == 0 {
		goto Y
	}
	Z = Y
Z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 4) != 0 {
		goto aa
	}
	I = o
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	ao = Z
	aa = I
	ap = s
	goto x
S:
	aN = 0
	m.StepsLeft = b - 1
	b4 = Fn6672(m, i, l, o, 18, aN, aN)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		t = h
		u = X
		v = f
		w = o
		x = d
		y = k
		z = K
		A = l
		B = n
		C = j
		D = q
		E = 2
		goto a
	}
	H = b4
	goto T
U:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	Y = r + 16
	goto V
W:
	aP = 1
	m.StepsLeft = b - 1
	b8 = Fn6675(m, i, l, o, n, aP, Y)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aP {
		t = h
		u = Y
		v = f
		w = o
		x = d
		y = k
		z = H
		A = l
		B = n
		C = j
		D = q
		E = 3
		goto a
	}
	s = b8
	goto X
Y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = am
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(am+4))) = s
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cb + 1
	Z = am
	goto Z
aa:
	aQ = 0
	m.StepsLeft = b - 1
	cd = Fn6672(m, i, l, o, 9, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		t = h
		u = Z
		v = f
		w = o
		x = d
		y = k
		z = s
		A = l
		B = n
		C = j
		D = q
		E = 4
		goto a
	}
	I = cd
	goto ab
ac:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(an+4))) = I
	aT = Z
	ar = I
	as = s
	at = an
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto z
A:
	aR = 1
	m.StepsLeft = b - 1
	ci = Fn6675(m, i, l, aa, n, aR, r)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aR {
		t = h
		u = ao
		v = f
		w = aa
		x = d
		y = k
		z = ap
		A = l
		B = n
		C = j
		D = q
		E = 5
		goto a
	}
	L = ci
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = L
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
	aS = aq
	goto D
F:
	aU = k + 8
	ab = q + 2
	aV = base.B2i32(uint32(ab) < uint32(h))
	if uint32(ab) < uint32(h) {
		aI = aV
		ak = ar
		k = aU
		K = as
		al = at
		q = ab
		goto n
	}
	aW = aV
	aX = aU
	aY = ab
	goto G
I:
	co = *(*int32)(unsafe.Add(a, uint32(J+h<<2-4)))
	au = co
	goto J
K:
	m.StepsLeft = b - 1
	Fn6720(m, i, au, F, N, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		t = au
		u = aZ
		v = a0
		w = a1
		x = d
		y = a2
		z = a3
		A = a4
		B = a5
		C = a6
		D = a7
		E = 6
		goto a
	}
	goto L
M:
	a8 = F + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = d
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = d
	m.G0 = r + 32
	goto N
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dd = Fn6971(m, ae, d, c)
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
	dn = Fn6971(m, ae, at, c)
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
	dq = Fn9550(m, j, au)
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
	b3 = base.B2i32(base.B2i32(b2 == 27878876) == 0)
	if base.B2i32(b2 == 27878876) == 0 {
		aA = b3
		aj = q
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, _consts[50]))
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
	dS = Fn4536(m, ah, b7)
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
	dY = Fn4536(m, az, ba)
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
	ed = Fn8692(m, j)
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
	eJ = Fn10772(m, o, 3473, bp, bp)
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
	eP = Fn7534(m, o)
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
	bw = 25387446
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
	fm = Fn7048(m, bu)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aZ = fm
	bA = fn
	goto bb
bc:
	cG = 0
	m.StepsLeft = b - 1
	fp = Fn4978(m, 2, aZ, bv, -1, cG, bw, bA)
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
	Fn5150(m, bB)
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
func Fn6986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ct = Fn6756(m, s, c, z)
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
	cz = Fn6765(m, Y, c, z)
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
	cU = *(*int32)(unsafe.Add(a, _consts[39]))
	aC = cU
	goto aF
aG:
	m.StepsLeft = b - 1
	cW = Fn3907(m, aC, ab)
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
	dg = Fn6986(m, D, ad, z)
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
	dl = Fn3927(m, E, F)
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
	dp = Fn8298(m, E)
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
	du = *(*int32)(unsafe.Add(a, _consts[76]))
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
	dP = Fn5542(m, al, 8, am)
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
	bF = 27749024
a3:
	aO = bF
	aP = y + 16
	goto aV
a2:
	bF = 27748912
	goto a3
aW:
	m.StepsLeft = b - 1
	dV = Fn9306(m, aP, aO, O)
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
	ei = Fn6986(m, w, as, z)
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
	en = Fn6986(m, w, at, z)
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
	er = Fn5930(m, G, I, X)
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
	ev = Fn8298(m, G)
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
func Fn7477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c2, c3, c4, c5, c6, J, c7, c8, c9, da, db, dc, d, y, w int32
	var bL, bM, bN, dd, de, df, dg, dh, di, dj, e, dk, bO, a0, z, p int32
	var dl, al, dm, bP, bQ, bR, a1, dn, bS, do, dp, a2, dq, W, dr, bT int32
	var ds, bU, dt, K, du, dv, dw, dx, bV, X, dy, am, dz, an, dA, dB int32
	var dC, L, dD, N, ao, dE, dF, bW, ap, bX, A, x, a3, a4, a5, dG int32
	var bY, bZ, dH, b0, dI, a6, a7, aq, dJ, ar, b1, b2, b3, as, a8, a9 int32
	var ba, bb, bc, dK, bd, dL, dM, dN, dO, dP, be, dQ, dR, dS, Y, b4 int32
	var b5, dT, dU, dV, dW, dX, dY, dZ, b6, d0, b7, d1, at, au, d2, b8 int32
	var bf, d3, d4, B, d5, bg, b9, d6, ca, cb, d7, d8, d9, ea, eb, ec int32
	var bh, ed, ee, ef, cc, eg, bi, eh, f, c, q, av, bj, Z, ei, ej int32
	var cd, ce, cf, ek, bk, bl, bm, O, aa, el, cg, aw, em, ch, ci, cj int32
	var bn, en, eo, ep, eq, er, es, ck, et, eu, ax, bo, ev, ew, ex, ey int32
	var ez, eA, eB, eC, cl, eD, eE, cm, eF, eG, eH, eI, eJ, eK, eL, cn int32
	var eM, eN, eO, co, eP, bp, eQ, ab, eR, eS, eT, cp, C, eU, eV, eW int32
	var P, eX, bq, eY, eZ, e0, e1, e2, ay, e3, e4, e5, e6, Q, D, cq int32
	var cr, e7, e8, e9, fa, fb, fc, fd, ac, fe, ff, cs, r, az, fg, ct int32
	var fh, cu, fi, fj, br, fk, t, fl, ad, fm, fn, fo, fp, cv, fq, bs int32
	var fr, ae, fs, aA, aB, ft, cw, fu, fv, fw, fx, aC, fy, cx, fz, fA int32
	var cy, bt, fB, aD, aE, aF, aG, fC, fD, fE, fF, fG, fH, aH, fI, fJ int32
	var fK, cz, fL, o, fM, fN, fO, E, fP, R, fQ, fR, fS, cA, fT, fU int32
	var fV, fW, fX, bu, fY, fZ, f0, S, af, cB, f1, f2, f3, f4, f5, f6 int32
	var f7, aI, f8, cC, f9, aJ, cD, ga, cE, gb, gc, bv, gd, u, ge, aK int32
	var gf, gg, gh, gi, cF, gj, bw, gk, T, gl, gm, gn, cG, ag, gp, gq int32
	var bx, by, bz, gr, gs, gt, gu, gv, gw, bA, gx, gy, gz, bB, gA, aL int32
	var gB, aM, gC, gD, gE, gF, gG, gH, gI, gJ, F, gK, gL, gM, gN, gO int32
	var gP, gQ, cH, gR, cI, gS, bC, gT, cJ, cK, gU, gV, gW, gX, gY, gZ int32
	var g0, cL, g1, g2, g3, g4, g5, bD, g6, aN, g7, aO, g8, g9, ha, hb int32
	var hc, hd, he, hf, G, hg, hh, hi, hj, hk, hl, hm, cM, hn, cN, ho int32
	var bE, hp, cO, cP, hq, hr, hs, ht, hu, hv, hw, cQ, hx, hy, hz, hA int32
	var hB, bF, hC, bG, hD, aP, hE, bH, hF, hG, hH, hI, hJ, aQ, hK, hL int32
	var hM, hN, U, H, cR, cS, hO, hP, hQ, hR, hS, hT, hU, ah, hV, hW int32
	var cT, s, aR, hX, cU, hY, cV, hZ, h0, bI, h1, v, h2, ai, h3, h4 int32
	var h5, h6, cW, h7, bJ, h8, aj, h9, aS, aT, ia, cX, ib, ic, id, ie int32
	var aU, ig, cY, ih, ii, cZ, bK, ij, aV, aW, aX, aY, ik, il, im, in int32
	var io, ip, aZ, iq, ir, is, c0, it, c1, I, iu, g, h, i, j, k int32
	var l, n, iv, iw, ix, iy, iz, iA, V, iB, iC, iD int32
	ak = 0
	c2 = m.G1
	if c2 == 2 {
		goto C
	}
	d = l0
	y = l1
	w = l2
	bL = ak
	bM = ak
	bN = ak
D:
	dd = m.G1
	if dd == 2 {
		goto E
	}
	e = ak
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	a0 = bL
	z = bM
	p = bN
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	al = a0
J:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	a1 = al
L:
	dn = m.G1
	bS = 0
	if base.B2i32(dn == bS)|base.B2i32(e == bS) != 0 {
		goto M
	}
	a2 = a1
N:
	dq = m.G1
	if dq == 0 {
		X = a2
		goto e
	}
	W = a2
f:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	K = W
P:
	du = m.G1
	if base.B2i32(du == 0)&(K&1) != 0 {
		goto Q
	}
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	bV = K
S:
	X = bV
e:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	am = X
U:
	dz = m.G1
	if dz == 0 {
		goto V
	}
	an = y
W:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	L = an
Y:
	dD = m.G1
	if dD == 0 {
		goto Z
	}
	N = am
	ao = z
aa:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
	as = d
	a8 = L
	a9 = w
	ba = N
	bb = ao
	bc = p
ac:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bi = as
ae:
	eh = m.G1
	if eh == 0 {
		goto af
	}
	f = bi
	c = a8
	q = a9
	av = ba
	bj = bb
	Z = bc
r:
	ei = m.G1
	if ei == 0 {
		goto ag
	}
	bm = av
	O = bj
	aa = Z
ah:
	el = m.G1
	if el == 0 {
		goto ai
	}
	aw = bm
aj:
	em = m.G1
	if em == 0 {
		goto ak
	}
	bn = aw
al:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	bp = bn
an:
	eQ = m.G1
	if eQ == 0 {
		C = bp
		goto s
	}
	ab = bp
g:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
	cp = ab
ap:
	C = cp
s:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	P = aa
ar:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
	o = O
at:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	E = C
av:
	fP = m.G1
	if fP != 0 {
		goto aw
	}
	R = base.B2i32(1 < E)
ax:
	fQ = m.G1
	if fQ == 0 {
		goto ay
	}
az:
	fR = m.G1
	if fR == 0 {
		goto aA
	}
aB:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
	aL = f
aD:
	gB = m.G1
	if gB == 0 {
		goto aE
	}
	aM = aL
aF:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
	aN = aM
aH:
	g7 = m.G1
	if g7 == 0 {
		goto aI
	}
	aO = aN
aJ:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
	bG = aO
aL:
	hD = m.G1
	if hD|bG == 0 {
		I = o
		goto b
	}
	aP = bG
h:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 13) != 0 {
		goto aM
	}
	c1 = o
aN:
	I = c1
b:
	iu = m.G1
	if iu == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 24
	c6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	da = *(*int32)(unsafe.Add(a, uint32(J)+16))
	db = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = c7
	y = dc
	w = c8
	bL = c9
	bM = da
	bN = db
	goto D
a:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = n
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = l
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 24
	m.StepsLeft = b
	return 0
E:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	e = dj
	goto F
G:
	bO = 1
	a0 = 4
	z = bO
	p = d & bO
	goto H
I:
	if p != 0 {
		X = a0
		goto e
	}
	al = base.B2i32(d == 0)
	goto J
K:
	if al != 0 {
		W = al
		goto f
	}
	bP = d & 2
	if bP != 0 {
		W = bP
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = base.B2i32(bQ&31 != 10)
	if bQ&31 != 10 {
		W = bR
		goto f
	}
	a1 = bR
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn4225(m, d)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = d
		h = y
		i = w
		j = a1
		k = z
		l = p
		n = 0
		goto a
	}
	a2 = do
	goto N
O:
	bT = 0
	m.StepsLeft = b - 1
	ds = Fn10772(m, d, 3121, bT, bT)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dt = m.G1
	if dt == bU {
		g = d
		h = y
		i = w
		j = W
		k = z
		l = p
		n = bU
		goto a
	}
	K = ds
	goto P
Q:
	X = K >> 1
	goto e
R:
	m.StepsLeft = b - 1
	dw = Fn7346(m, K)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = d
		h = y
		i = w
		j = K
		k = z
		l = p
		n = 2
		goto a
	}
	bV = dw
	goto S
T:
	am = base.F64_lt(base.F64_convert_i32_s(X), base.F64_add(base.F64_mul(base.F64_convert_i32_s(y), float64(-0.415241)), float64(-0.125)))
	goto U
V:
	if am != 0 {
		I = z
		goto b
	}
	an = 0 - y
	goto W
X:
	m.StepsLeft = b - 1
	dB = Fn7354(m, 10, an)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = d
		h = an
		i = w
		j = am
		k = z
		l = p
		n = 3
		goto a
	}
	L = dB
	goto Y
Z:
	N = L & 1
	ao = base.B2i32(p == 0)
	goto aa
ab:
	if ao != 0 {
		f = d
		c = L
		q = w
		av = N
		bj = ao
		Z = p
		goto r
	}
	dF = base.B2i32(N == 0)
	if N == 0 {
		f = d
		c = L
		q = w
		av = N
		bj = dF
		Z = p
		goto r
	}
	bW = 1
	ap = d >> (uint(bW) % 32)
	bX = d >> 31
	A = ap ^ bX - bX
	x = L >> (uint(bW) % 32)
	a3 = base.I32_div_s(x, int32(2))
	switch w {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	b0 = a3 + A - 1
	dI = base.I32_rem_s(b0, x)
	a6 = A
	a7 = p
	aq = b0 - dI
t:
	dJ = base.B2i32(ap < 0)
	if ap < 0 {
		goto aR
	}
	ar = aq
aS:
	b1 = 0
	b2 = base.B2i32(ar+1073741824 < b1)
	if b2 == b1 {
		goto aT
	}
	as = ar
	a8 = b2
	a9 = dJ
	ba = a6
	bb = ap
	bc = a7
	goto ac
aP:
	bZ = a3 + A
	dH = base.I32_rem_s(bZ, x)
	a6 = A
	a7 = p
	aq = bZ - dH
	goto t
aQ:
	a4 = base.I32_div_s(a3+A, x)
	a5 = x * a4
	dG = base.B2i32((a5-A)<<1 == x)
	if (a5-A)<<1 == x {
		goto aU
	}
	bY = a4
aV:
	a6 = dG
	a7 = a5
	aq = bY * x
	goto t
aU:
	bY = a4 & -2
	goto aV
aR:
	ar = 0 - aq
	goto aS
aT:
	b3 = 1
	m.StepsLeft = b
	return ar<<(uint(b3)%32) | b3
ad:
	bd = 0
	dL = m.G1
	if dL == 2 {
		goto aW
	}
	Y = as
	b4 = bd
	b5 = bd
aX:
	dT = m.G1
	if dT == 2 {
		goto aY
	}
	b6 = bd
aZ:
	d0 = m.G1
	if d0 == 0 {
		goto a0
	}
	at = b4
	au = b5
a1:
	d2 = m.G1
	b8 = 0
	if base.B2i32(d2 == b8)|base.B2i32(b6 == b8) != 0 {
		goto a2
	}
	B = at
a3:
	d5 = m.G1
	if d5 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eg = m.G1
	if eg == 1 {
		g = as
		h = a8
		i = a9
		j = ba
		k = bb
		l = bc
		n = 4
		goto a
	}
	bi = cc
	goto ae
aW:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(be)))
	dR = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(be)+8))
	Y = dQ
	b4 = dR
	b5 = dS
	goto aX
a5:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Y
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = au
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	cc = 0
	goto u
aY:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	b6 = dZ
	goto aZ
a0:
	b7 = Y >> 31
	d1 = *(*int32)(unsafe.Add(a, _consts[4]))
	at = d1
	au = b7 ^ Y - b7
	goto a1
a2:
	bf = 1
	m.StepsLeft = b - 1
	d3 = Fn4117(m, at, bf, bf)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bf {
		goto a5
	}
	B = d3
	goto a3
a4:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg&16384 != 0 {
		goto a6
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = au
	ca = bg
	cb = 1
a7:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = cb
	if Y < 0 {
		goto a8
	}
a9:
	cc = B
	goto u
a6:
	b9 = bg&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	ca = b9
	cb = au
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(B))) = ca & -8193
	goto a9
af:
	m.StepsLeft = b
	return bi
ag:
	ej = base.B2i32(c == 0)
	if c == 0 {
		bk = ej
		bl = Z
		goto v
	}
	cd = c & 3
	if cd != 0 {
		bk = cd
		bl = Z
		goto v
	}
	ce = 1
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	ek = base.B2i32(cf&31 == 4)
	if cf&31 == 4 {
		I = ce
		goto b
	}
	bk = ce
	bl = ek
v:
	bm = base.B2i32(av == 0)
	O = bk
	aa = bl
	goto ah
ai:
	if bm != 0 {
		aw = base.B2i32(c == 0)
		goto aj
	}
	cg = 1
	C = c>>(uint(cg)%32) | cg
	goto s
ak:
	if aw != 0 {
		ab = aw
		goto g
	}
	ch = c & 2
	if ch != 0 {
		ab = ch
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = base.B2i32(ci&31 != 10)
	if ci&31 != 10 {
		ab = cj
		goto g
	}
	bn = cj
	goto al
am:
	eo = m.G1
	if eo == 2 {
		goto ba
	}
	ax = c
	bo = 5
bb:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto bc
	}
	cl = 0
bd:
	if base.B2i32(ev == 0)|base.B2i32(cl == 0) != 0 {
		goto be
	}
	cm = ax
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eP = m.G1
	if eP == 1 {
		g = f
		h = c
		i = q
		j = bn
		k = O
		l = aa
		n = 5
		goto a
	}
	bp = co
	goto an
ba:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(ck)))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	ax = et
	bo = eu
	goto bb
bh:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = bo
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	co = 0
	goto w
bc:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cl = eC
	goto bd
be:
	m.StepsLeft = b - 1
	eD = Fn4201(m, ax, bo, 3697)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bh
	}
	cm = eD
	goto bf
bg:
	co = cm
	goto w
ao:
	m.StepsLeft = b - 1
	eS = Fn7390(m, c, 5)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = f
		h = c
		i = q
		j = ab
		k = O
		l = aa
		n = 6
		goto a
	}
	cp = eS
	goto ap
aq:
	m.StepsLeft = b - 1
	eV = Fn7362(m, f, c)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		g = f
		h = c
		i = q
		j = C
		k = O
		l = aa
		n = 7
		goto a
	}
	P = eV
	goto ar
as:
	bq = 0
	eY = m.G1
	if eY == 2 {
		goto bi
	}
	Q = f
	D = P
	cq = bq
	cr = bq
bj:
	e7 = m.G1
	if e7 == 2 {
		goto bk
	}
	ac = bq
bl:
	fe = m.G1
	if fe == 0 {
		goto bm
	}
	r = cq
	az = cr
bn:
	fg = m.G1
	if az != 0 {
		goto bo
	}
	ct = 1
bp:
	if ct != 0 {
		goto bq
	}
	t = Q
br:
	fl = m.G1
	if fl != 0 {
		goto bs
	}
	ad = base.B2i32(t == 0)
bt:
	fm = m.G1
	if fm == 0 {
		goto bu
	}
bv:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(ac == 1) != 0 {
		goto bw
	}
	bs = t
bx:
	fr = m.G1
	if fr == 0 {
		bt = bs
		goto x
	}
	ae = bs
i:
	fs = m.G1
	if fs == 0 {
		goto by
	}
	aA = ae
	aB = D
bz:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(ac == 2) != 0 {
		goto bA
	}
bB:
	fv = m.G1
	if fv == 0 {
		goto bC
	}
	aC = aA
bD:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(ac == 3) != 0 {
		goto bE
	}
	cy = aC
bF:
	bt = cy
x:
	fB = m.G1
	if fB == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fL = m.G1
	if fL == 1 {
		g = f
		h = c
		i = q
		j = C
		k = O
		l = P
		n = 8
		goto a
	}
	o = cz
	goto at
bi:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 16
	e2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Q = e3
	D = e6
	cq = e4
	cr = e5
	goto bj
c:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aG
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	cz = 0
	goto y
bk:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	ac = fd
	goto bl
bm:
	ff = m.G0
	cs = ff - 16
	m.G0 = cs
	r = cs
	az = base.B2i32(Q&1 == 0)
	goto bn
bo:
	ct = fg
	goto bp
bq:
	fh = m.G1
	cu = 0
	if base.B2i32(fh == cu)|base.B2i32(ac == cu) != 0 {
		goto bH
	}
	br = Q
bI:
	fk = m.G1
	if fk == 0 {
		bt = br
		goto x
	}
	t = br
	goto br
bH:
	m.StepsLeft = b - 1
	fi = Fn7365(m, Q, D)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		aD = Q
		aE = D
		aF = az
		aG = 0
		goto c
	}
	br = fi
	goto bI
bs:
	ad = az
	goto bt
bu:
	if ad != 0 {
		ae = t
		goto i
	}
	if t&2 != 0 {
		ae = t
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if fn&31 != 10 {
		ae = t
		goto i
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	fp = Fn4196(m, t, D)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fq = m.G1
	if fq == cv {
		aD = t
		aE = D
		aF = ad
		aG = cv
		goto c
	}
	bs = fp
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	aA = r + 12
	aB = r + 8
	goto bz
bA:
	cw = 1
	m.StepsLeft = b - 1
	Fn7325(m, aA, aB, cw)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == cw {
		aD = aA
		aE = aB
		aF = ad
		aG = 2
		goto c
	}
	goto bB
bC:
	fw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = fx
	goto bD
bE:
	cx = 1
	m.StepsLeft = b - 1
	fz = Fn10772(m, aC, 45, cx, r)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == cx {
		aD = aC
		aE = aB
		aF = ad
		aG = 3
		goto c
	}
	cy = fz
	goto bF
bG:
	m.G0 = r + 16
	cz = bt
	goto y
au:
	m.StepsLeft = b - 1
	fN = Fn7401(m, P, C)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		g = f
		h = c
		i = q
		j = C
		k = o
		l = P
		n = 9
		goto a
	}
	E = fN
	goto av
aw:
	R = P
	goto ax
ay:
	if R != 0 {
		aP = f
		goto h
	}
	if E != 1 {
		I = o
		goto b
	}
	goto az
aA:
	switch q {
	case 0:
		aM = f
		goto aF
	case 1:
	default:
		aO = f
		goto aJ
	}
	goto aB
aC:
	cA = 0
	fT = m.G1
	if fT == 2 {
		goto bJ
	}
	S = o
	af = c
	cB = cA
bK:
	f1 = m.G1
	if f1 == 2 {
		goto bL
	}
	aI = cA
bM:
	f8 = m.G1
	cC = 1
	f9 = m.G1
	if f9 != 0 {
		goto bN
	}
	aJ = base.B2i32(S&cC == 0)
bO:
	if aJ != 0 {
		goto bP
	}
	cD = cC
bQ:
	if cD != 0 {
		goto bR
	}
	u = S
bS:
	ge = m.G1
	if ge != 0 {
		goto bT
	}
	aK = base.B2i32(u == 0)
bU:
	gf = m.G1
	if gf == 0 {
		goto bV
	}
bW:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(aI == 1) != 0 {
		goto bX
	}
	bw = u
bY:
	gk = m.G1
	if gk == 0 {
		ag = bw
		goto z
	}
	T = bw
j:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(aI == 2) != 0 {
		goto bZ
	}
	cG = T
b0:
	ag = cG
z:
	gp = m.G1
	if gp == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gA = m.G1
	if gA == 1 {
		g = f
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 10
		goto a
	}
	aL = bB
	goto aD
bJ:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bu)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	S = fY
	af = f0
	cB = fZ
	goto bK
l:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bz
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = by
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	bB = 0
	goto k
bL:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aI = f7
	goto bM
bN:
	aJ = cB
	goto bO
bP:
	cD = f8
	goto bQ
bR:
	ga = m.G1
	cE = 0
	if base.B2i32(ga == cE)|base.B2i32(aI == cE) != 0 {
		goto b2
	}
	bv = S
b3:
	gd = m.G1
	if gd == 0 {
		ag = bv
		goto z
	}
	u = bv
	goto bS
b2:
	m.StepsLeft = b - 1
	gb = Fn7357(m, S, af, 3697)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bx = S
		by = aJ
		bz = 0
		goto l
	}
	bv = gb
	goto b3
bT:
	aK = aJ
	goto bU
bV:
	if aK != 0 {
		T = u
		goto j
	}
	if u&2 != 0 {
		T = u
		goto j
	}
	gg = *(*int32)(unsafe.Add(a, uint32(u)))
	if gg&31 != 10 {
		T = u
		goto j
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	gi = Fn4203(m, u, af)
	a = m.M
	b = m.StepsLeft
	cF = 1
	gj = m.G1
	if gj == cF {
		bx = u
		by = aK
		bz = cF
		goto l
	}
	bw = gi
	goto bY
bZ:
	m.StepsLeft = b - 1
	gm = Fn7390(m, T, af)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		bx = T
		by = aK
		bz = 2
		goto l
	}
	cG = gm
	goto b0
b1:
	if ag&1 == 0 {
		m.StepsLeft = b - 1
		gq = Fn4230(m, ag)
		a = m.M
		b = m.StepsLeft
		bB = gq
		goto k
	}
	bB = ag << 30 >> 31 & 6
	goto k
aE:
	if aL != 0 {
		aP = aL
		goto h
	}
	I = o
	goto b
aG:
	gD = m.G1
	if gD == 2 {
		goto b4
	}
	F = aM
b5:
	gK = m.G1
	if gK == 2 {
		goto b6
	}
	cH = 0
b7:
	gR = m.G1
	if gR == 0 {
		goto b8
	}
	bC = F
b9:
	gT = m.G1
	cJ = 0
	if base.B2i32(gT == cJ)|base.B2i32(cH == cJ) != 0 {
		goto ca
	}
cb:
	gV = m.G1
	if gV == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g6 = m.G1
	if g6 == 1 {
		g = aM
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 11
		goto a
	}
	aN = bD
	goto aH
b4:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	F = gJ
	goto b5
cd:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = cK
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cL = 4
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cL
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = bC
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + cL
	bD = 0
	goto m
b6:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cH = gQ
	goto b7
b8:
	if F&1 != 0 {
		goto ce
	}
	if F == 0 {
		goto n
	}
	if F&2 != 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if cI&31 != 10 {
		goto n
	}
	bD = int32(uint32(cI&8192) >> 13)
	goto m
ce:
	bD = base.B2i32(1 < F)
	goto m
n:
	gS = *(*int32)(unsafe.Add(a, _consts[77]))
	bC = gS
	goto b9
ca:
	cK = 0
	m.StepsLeft = b - 1
	Fn4979(m, bC, 25218526, cK)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto cd
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if aN != 0 {
		aP = aN
		goto h
	}
	I = o
	goto b
aK:
	g9 = m.G1
	if g9 == 2 {
		goto cf
	}
	G = aO
cg:
	hg = m.G1
	if hg == 2 {
		goto ch
	}
	cM = 0
ci:
	hn = m.G1
	if hn == 0 {
		goto cj
	}
	bE = G
ck:
	hp = m.G1
	cO = 0
	if base.B2i32(hp == cO)|base.B2i32(cM == cO) != 0 {
		goto cl
	}
cm:
	hr = m.G1
	if hr == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hC = m.G1
	if hC == 1 {
		g = aO
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 12
		goto a
	}
	bG = bF
	goto aL
cf:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	G = hf
	goto cg
co:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = cP
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + cQ
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = bE
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + cQ
	bF = 0
	goto o
ch:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	cM = hm
	goto ci
cj:
	if G&1 != 0 {
		goto cp
	}
	if G == 0 {
		goto p
	}
	if G&2 != 0 {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if cN&31 != 10 {
		goto p
	}
	bF = base.B2i32(cN&8192 == 0)
	goto o
cp:
	bF = int32(uint32(G) >> 31)
	goto o
p:
	ho = *(*int32)(unsafe.Add(a, _consts[77]))
	bE = ho
	goto ck
cl:
	cP = 0
	m.StepsLeft = b - 1
	Fn4979(m, bE, 25218526, cP)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto co
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bH = 0
	hF = m.G1
	if hF == 2 {
		goto cq
	}
	U = o
	H = c
	cR = bH
	cS = bH
cr:
	hO = m.G1
	if hO == 2 {
		goto cs
	}
	ah = bH
ct:
	hV = m.G1
	if hV == 0 {
		goto cu
	}
	s = cR
	aR = cS
cv:
	hX = m.G1
	if aR != 0 {
		goto cw
	}
	cU = 1
cx:
	if cU != 0 {
		goto cy
	}
	v = U
cz:
	h2 = m.G1
	if h2 != 0 {
		goto cA
	}
	ai = base.B2i32(v == 0)
cB:
	h3 = m.G1
	if h3 == 0 {
		goto cC
	}
cD:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(ah == 1) != 0 {
		goto cE
	}
	bJ = v
cF:
	h8 = m.G1
	if h8 == 0 {
		bK = bJ
		goto A
	}
	aj = bJ
q:
	h9 = m.G1
	if h9 == 0 {
		goto cG
	}
	aS = aj
	aT = H
cH:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(ah == 2) != 0 {
		goto cI
	}
cJ:
	ic = m.G1
	if ic == 0 {
		goto cK
	}
	aU = aS
cL:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(ah == 3) != 0 {
		goto cM
	}
	cZ = aU
cN:
	bK = cZ
A:
	ij = m.G1
	if ij == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	it = m.G1
	if it == 1 {
		g = aP
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 13
		goto a
	}
	c1 = c0
	goto aN
cq:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 16
	hJ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	U = hK
	H = hN
	cR = hL
	cS = hM
	goto cr
d:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = aY
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 16
	c0 = 0
	goto B
cs:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	ah = hU
	goto ct
cu:
	hW = m.G0
	cT = hW - 16
	m.G0 = cT
	s = cT
	aR = base.B2i32(U&1 == 0)
	goto cv
cw:
	cU = hX
	goto cx
cy:
	hY = m.G1
	cV = 0
	if base.B2i32(hY == cV)|base.B2i32(ah == cV) != 0 {
		goto cP
	}
	bI = U
cQ:
	h1 = m.G1
	if h1 == 0 {
		bK = bI
		goto A
	}
	v = bI
	goto cz
cP:
	m.StepsLeft = b - 1
	hZ = Fn7364(m, U, H)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		aV = U
		aW = H
		aX = aR
		aY = 0
		goto d
	}
	bI = hZ
	goto cQ
cA:
	ai = aR
	goto cB
cC:
	if ai != 0 {
		aj = v
		goto q
	}
	if v&2 != 0 {
		aj = v
		goto q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if h4&31 != 10 {
		aj = v
		goto q
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	h6 = Fn4191(m, v, H)
	a = m.M
	b = m.StepsLeft
	cW = 1
	h7 = m.G1
	if h7 == cW {
		aV = v
		aW = H
		aX = ai
		aY = cW
		goto d
	}
	bJ = h6
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	aS = s + 12
	aT = s + 8
	goto cH
cI:
	cX = 1
	m.StepsLeft = b - 1
	Fn7325(m, aS, aT, cX)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == cX {
		aV = aS
		aW = aT
		aX = ai
		aY = 2
		goto d
	}
	goto cJ
cK:
	id = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = id
	ie = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aU = ie
	goto cL
cM:
	cY = 1
	m.StepsLeft = b - 1
	ih = Fn10772(m, aU, 43, cY, s)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == cY {
		aV = aU
		aW = aT
		aX = ai
		aY = 3
		goto d
	}
	cZ = ih
	goto cN
cO:
	m.G0 = s + 16
	c0 = bK
	goto B
aO:
	m.StepsLeft = b
	return I
}
func Fn8525(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, p, u, a2, Z, aa, a3, ab, ac, ad, L, bP, bQ, bR, bS, bT int32
	var bU, bV, s, bW, bX, a4, bY, ae, H, bZ, a5, b0, b1, aA, b2, af int32
	var b3, a6, b4, aB, a7, a8, b5, aC, b6, aD, b7, b8, b, ag, d, f int32
	var g, I, q, b9, ca, T, cb, cc, a9, cd, P, ce, aE, e, cf, aF int32
	var r, ah, cg, ch, U, ci, cj, ck, Q, cl, aG, h, cm, ai, cn, co int32
	var aj, cp, ba, cq, cr, R, cs, ct, cu, cv, ak, cw, V, cx, cy, cz int32
	var bb, al, cA, bc, cB, cC, am, cD, cE, bd, N, aH, cF, cG, W, cH int32
	var cI, cJ, S, cK, aI, be, an, ao, J, cL, aJ, cM, bf, aK, X, cN int32
	var cO, cP, K, cQ, cR, ap, bg, bh, aL, aM, aN, aO, cS, bi, j, k int32
	var i, l, n, o, cT, bj, O, aP, aQ, aR, aS, aT, aU, aV, cU, cV int32
	var bk, Y, aq, cW, bl, aW, cX, bm, bn, ar, as, cY, at, cZ, c0, c1 int32
	var c2, c3, au, c4, c5, c6, c7, aX, bo, bp, bq, c8, c9, da, db, dc int32
	var dd, de, aY, df, dg, aZ, dh, av, aw, a0, ax, di, br, dj, dk, ay int32
	var dl, dm, bs, bt, dn, do, bu, dp, bv, bw, dq, bx, by, dr, ds, dt int32
	var du, dv, dw, az, dx, dy, dz, bz, dA, a1, dB, dC, dD, dE, v, w int32
	var x, y, z, A, B, C, D, E, dF, dG, dH, dI, dJ, dK, F, dL int32
	var dM, dN int32
	G = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	p = l0
	u = l1
	a2 = G
	Z = G
	aa = G
	a3 = G
	ab = G
	ac = G
	ad = G
	L = G
m:
	bP = m.G1
	if bP == 2 {
		goto n
	}
	s = G
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	ae = a2
	H = a3
q:
	bZ = m.G1
	a5 = 0
	if base.B2i32(bZ == a5)|base.B2i32(s == a5) != 0 {
		goto r
	}
	aA = ae
s:
	b2 = m.G1
	if b2 != 0 {
		goto t
	}
	af = base.B2i32(aA == 0)
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	b = u
	ag = af
	d = Z
	f = aa
	g = ab
	I = ac
	q = ad
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	T = ag
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
	P = L
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
C:
	aE = T
	e = P
e:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	r = p
	ah = aE
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	U = ah
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	Q = I
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
K:
	aG = U
	h = Q
f:
	cm = m.G1
	if cm != 0 {
		goto L
	}
	ai = base.B2i32(d == 2)
M:
	cn = m.G1
	if cn == 0 {
		goto N
	}
	aj = ai
O:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 3) != 0 {
		goto P
	}
	R = aj
Q:
	cs = m.G1
	if base.B2i32(cs == 0)&base.B2i32(R == 2) != 0 {
		aL = r
		aM = b
		aN = R
		aO = d
		goto g
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(s == 4) != 0 {
		goto R
	}
	ak = R
S:
	cw = m.G1
	if cw == 0 {
		goto T
	}
	V = ak
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	al = r
W:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(s == 5) != 0 {
		goto X
	}
	am = al
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
	N = am
	aH = V
h:
	cF = m.G1
	if cF == 0 {
		goto aa
	}
	W = aH
ab:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(s == 6) != 0 {
		goto ac
	}
	S = d
ad:
	cK = m.G1
	if cK == 0 {
		goto ae
	}
	be = N
af:
	an = be
	ao = W
	J = S
d:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	aK = an
	X = ao
ah:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(s == 7) != 0 {
		goto ai
	}
	K = b
aj:
	cQ = m.G1
	if cQ == 0 {
		goto ak
	}
	bh = aK
al:
	aL = bh
	aM = K
	aN = X
	aO = J
g:
	cS = m.G1
	if cS != 0 {
		goto am
	}
	bi = 0
an:
	j = aL
	k = aM
	i = bi
	l = aO
	n = h
	o = e
a:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	bj = j
	O = k
	aP = i
	aQ = l
	aR = f
	aS = g
	aT = n
	aU = q
	aV = o
ap:
	cU = m.G1
	if cU == 0 {
		goto aq
	}
	ar = bj
	as = O
ar:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 8) != 0 {
		goto as
	}
	a1 = as
at:
	dB = m.G1
	if dB == 0 {
		goto au
	}
av:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(s == 9) != 0 {
		goto aw
	}
ax:
	dE = m.G1
	if dE == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 40
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p = bF
	u = bO
	a2 = bG
	Z = bH
	aa = bI
	a3 = bJ
	ab = bK
	ac = bL
	ad = bM
	L = bN
	goto m
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = E
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = D
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 40
	m.StepsLeft = c
	return 0
n:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	s = bV
	goto o
p:
	bX = m.G0
	a4 = bX - 48
	m.G0 = a4
	bY = *(*int32)(unsafe.Add(a, _consts[78]))
	ae = bY
	H = a4
	goto q
r:
	m.StepsLeft = c - 1
	b0 = Fn7537(m, u, ae)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = p
		w = u
		x = ae
		y = Z
		z = aa
		A = ab
		B = ac
		C = ad
		D = L
		E = 0
		goto b
	}
	aA = b0
	goto s
t:
	af = aA
	goto u
v:
	if af != 0 {
		bj = p
		O = u
		aP = af
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = L
		goto ap
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6&1040384 != 0 {
		goto az
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	aB = b4
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8&1040384 != 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aC = b5
aC:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aD = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = b8
	ag = base.B2i32(a7 == 2)
	d = a7
	f = b7
	g = b6
	I = a6
	q = base.B2i32(u&3 == aD) & base.B2i32(u != aD) & base.B2i32(a8 < aD)
	goto w
az:
	aB = p + 16
	goto aA
aB:
	aC = u + 16
	goto aC
x:
	if ag != 0 {
		aE = ag
		e = L
		goto e
	}
	ca = base.B2i32(f == 2)
	if f == 2 {
		aE = ca
		e = L
		goto e
	}
	T = 0
	goto y
z:
	m.StepsLeft = c - 1
	cc = Fn8529(m, d, f)
	a = m.M
	c = m.StepsLeft
	a9 = 1
	cd = m.G1
	if cd == a9 {
		v = p
		w = b
		x = T
		y = d
		z = f
		A = g
		B = I
		C = q
		D = L
		E = a9
		goto b
	}
	P = cc
	goto A
B:
	if 0 < P {
		j = p
		k = b
		i = T
		l = d
		n = I
		o = P
		goto a
	}
	if q&base.B2i32(P == 0) != 0 {
		j = p
		k = b
		i = T
		l = d
		n = I
		o = P
		goto a
	}
	goto C
D:
	aF = 0
	r = base.B2i32(p&3 == aF) & base.B2i32(p != aF) & base.B2i32(I < aF)
	ah = base.B2i32(g == 2)
	goto E
F:
	if ah != 0 {
		aG = ah
		h = I
		goto f
	}
	ch = base.B2i32(b == 2)
	if b == 2 {
		aG = ch
		h = I
		goto f
	}
	U = 0
	goto G
H:
	m.StepsLeft = c - 1
	cj = Fn8529(m, b, g)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		v = r
		w = b
		x = U
		y = d
		z = f
		A = g
		B = I
		C = q
		D = e
		E = 2
		goto b
	}
	Q = cj
	goto I
J:
	if 0 < Q {
		j = r
		k = b
		i = U
		l = d
		n = Q
		o = e
		goto a
	}
	if base.B2i32(Q == 0)&r != 0 {
		j = r
		k = b
		i = U
		l = d
		n = Q
		o = e
		goto a
	}
	goto K
L:
	ai = aG
	goto M
N:
	if ai != 0 {
		V = ai
		goto U
	}
	co = base.B2i32(b == 2)
	if b == 2 {
		N = r
		aH = co
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = b
	aj = H + 32
	goto O
P:
	ba = 1
	m.StepsLeft = c - 1
	cq = Fn10772(m, d, 135, ba, aj)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ba {
		v = r
		w = b
		x = aj
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 3
		goto b
	}
	R = cq
	goto Q
R:
	m.StepsLeft = c - 1
	cu = Fn4132(m, R, d, b)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		v = r
		w = b
		x = R
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 4
		goto b
	}
	ak = cu
	goto S
T:
	if ak != 0 {
		N = r
		aH = ak
		goto h
	}
	j = r
	k = b
	i = 6
	l = d
	n = h
	o = e
	goto a
V:
	cy = base.B2i32(g == 2)
	if g == 2 {
		an = cy
		ao = V
		J = d
		goto d
	}
	cz = base.B2i32(b != 2)
	if b != 2 {
		an = cz
		ao = V
		J = d
		goto d
	}
	bb = base.B2i32(f != 2)
	if bb != 0 {
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = f
		al = H + 16
		goto W
	}
	j = bb
	k = b
	i = 6
	l = d
	n = h
	o = e
	goto a
X:
	bc = 1
	m.StepsLeft = c - 1
	cB = Fn10772(m, g, 135, bc, al)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == bc {
		v = al
		w = b
		x = V
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 5
		goto b
	}
	am = cB
	goto Y
Z:
	cE = base.B2i32(am == 2)
	if am == 2 {
		goto aD
	}
	bd = 6
aE:
	j = cE
	k = b
	i = bd
	l = d
	n = h
	o = e
	goto a
aD:
	bd = 0
	goto aE
aa:
	cG = base.B2i32(g == 2)
	if g == 2 {
		an = N
		ao = cG
		J = d
		goto d
	}
	W = 0
	goto ab
ac:
	m.StepsLeft = c - 1
	cI = Fn8529(m, d, g)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = N
		w = b
		x = W
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 6
		goto b
	}
	S = cI
	goto ad
ae:
	if 0 < S {
		j = N
		k = b
		i = W
		l = S
		n = h
		o = e
		goto a
	}
	aI = base.B2i32(S == 0) & N
	if aI != 0 {
		j = aI
		k = b
		i = W
		l = S
		n = h
		o = e
		goto a
	}
	be = aI
	goto af
ag:
	aJ = 6
	cM = base.B2i32(b == 2)
	if b == 2 {
		j = cM
		k = b
		i = aJ
		l = J
		n = h
		o = e
		goto a
	}
	bf = base.B2i32(f == 2)
	if f == 2 {
		j = bf
		k = b
		i = aJ
		l = J
		n = h
		o = e
		goto a
	}
	aK = bf
	X = aJ
	goto ah
ai:
	m.StepsLeft = c - 1
	cO = Fn8529(m, b, f)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		v = aK
		w = b
		x = X
		y = J
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 7
		goto b
	}
	K = cO
	goto aj
ak:
	cR = base.B2i32(0 < K)
	if 0 < K {
		aL = cR
		aM = K
		aN = X
		aO = J
		goto g
	}
	ap = 0
	bg = base.B2i32(q&base.B2i32(K == ap) == ap)
	if q&base.B2i32(K == ap) == ap {
		j = bg
		k = K
		i = X
		l = J
		n = h
		o = e
		goto a
	}
	bh = bg
	goto al
am:
	bi = aN
	goto an
ao:
	m.G0 = H + 48
	m.StepsLeft = c
	return i
aq:
	cV = *(*int32)(unsafe.Add(a, _consts[77]))
	if O == 0 {
		goto i
	}
	if O&3 != 0 {
		goto i
	}
	Y = O + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aq == 0 {
		goto aF
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cW&8220 != 0 {
		goto aG
	}
	bm = aq
aH:
	bn = bm
aI:
	ar = cV
	as = bn
	goto ar
i:
	switch O {
	case 0:
		Y = 28505444
		goto c
	default:
	case 2:
		goto aJ
	case 6:
		goto aK
	}
	if O&1 != 0 {
		goto aL
	}
	bk = 28506972
aM:
	Y = bk
	goto c
aK:
	Y = 28505440
	goto c
aJ:
	Y = 28505436
	goto c
aL:
	bk = 28505372
	goto aM
aF:
	bn = 0
	goto aI
aG:
	bl = aq
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bl+20)))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if cX&8220 != 0 {
		bl = aW
		goto aN
	}
	bm = aW
	goto aH
as:
	at = 0
	cZ = m.G1
	if cZ == 2 {
		goto aO
	}
	aX = as
	bo = at
	bp = at
	bq = at
aP:
	c8 = m.G1
	if c8 == 2 {
		goto aQ
	}
	aY = at
aR:
	df = m.G1
	if df == 0 {
		goto aS
	}
	av = aX
	aw = bo
	a0 = bp
	ax = bq
aT:
	di = m.G1
	br = 0
	if base.B2i32(di == br)|base.B2i32(aY == br) != 0 {
		goto aU
	}
	ay = av
aV:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto aW
	}
	bs = base.B2i32(ay == 2)
aX:
	if bs != 0 {
		goto aY
	}
	bt = 1
aZ:
	if bt != 0 {
		goto a0
	}
	bw = aw
a1:
	dq = m.G1
	if dq == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dA = m.G1
	if dA == 1 {
		v = ar
		w = as
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = 8
		goto b
	}
	a1 = bz
	goto at
aO:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(au)))
	c5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aX = c4
	bo = c6
	bp = c7
	bq = c5
	goto aP
k:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = by
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bz = 0
	goto j
aQ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aY = de
	goto aR
aS:
	dg = m.G0
	aZ = dg - 16
	m.G0 = aZ
	m.StepsLeft = c - 1
	dh = Fn7517(m, aX)
	a = m.M
	c = m.StepsLeft
	av = dh
	aw = 2
	a0 = aZ
	ax = aZ + 15
	goto aT
aU:
	m.StepsLeft = c - 1
	dj = Fn10497(m, av, ax, 4875)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bx = av
		by = 0
		goto k
	}
	ay = dj
	goto aV
aW:
	bs = ax
	goto aX
aY:
	bt = dl
	goto aZ
a0:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(aY == 1) != 0 {
		goto a3
	}
	bv = aw
a4:
	bw = bv
	goto a1
a3:
	m.StepsLeft = c - 1
	do = Fn9452(m, ay)
	a = m.M
	c = m.StepsLeft
	bu = 1
	dp = m.G1
	if dp == bu {
		bx = ay
		by = bu
		goto k
	}
	bv = do
	goto a4
a2:
	m.G0 = a0 + 16
	bz = bw
	goto j
au:
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	goto av
aw:
	m.StepsLeft = c - 1
	Fn4979(m, ar, 25357757, H)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		v = ar
		w = a1
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = 9
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cm, cn, co, cp, cq, u, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, g, h, D, aD, aE, aF, Q, aG, R, S, cB, cC, cD, cE, cF int32
	var cG, cH, e, cI, bd, cJ, cK, cL, cM, cN, cO, cP, ag, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, be, cY, cZ, bf, c0, c1, c2, c3, c4, c5, bg int32
	var c6, c7, c8, c9, da, bh, db, c, dc, dd, de, bi, bj, E, T, ah int32
	var df, aH, aI, dg, dh, U, A, K, ai, L, N, di, bk, dj, dk, bl int32
	var dl, aJ, dm, aK, dn, do, bm, F, aj, dp, dq, dr, V, ds, W, bn int32
	var ak, al, G, dt, X, bo, bp, bq, du, br, bs, aL, dv, bt, bu, bv int32
	var bw, Y, H, Z, B, C, dw, dx, am, dy, an, dz, dA, dB, ao, ap int32
	var dC, dD, dE, v, aM, dF, bx, by, bz, x, bA, I, bB, bC, dG, O int32
	var bD, aa, aq, dH, bE, aN, dI, bF, bG, bH, ar, f, as, dJ, dK, bI int32
	var dL, aO, aP, dM, bJ, dN, dO, dP, dQ, dR, dS, dT, d, dU, dV, dW int32
	var dX, dY, dZ, d0, aQ, d1, bK, at, d2, d3, bL, bM, aR, ab, bN, d4 int32
	var bO, aS, bP, d5, bQ, d6, d7, d8, bR, d9, ea, aT, eb, J, ec, ed int32
	var bS, ee, bT, ef, bU, bV, eg, eh, ei, ej, ek, bW, el, em, en, eo int32
	var ep, aU, eq, bX, ac, i, er, es, y, et, eu, ev, bY, ew, au, ex int32
	var aV, aW, ey, ez, P, eA, av, eB, aX, aY, eC, eD, ad, eE, bZ, aw int32
	var b0, aZ, a0, a1, eF, ae, af, ax, ay, az, aA, eG, eH, b1, b2, b3 int32
	var b4, b5, b6, eI, b7, a2, a3, a4, a5, a6, a7, a8, eJ, eK, aB, eL int32
	var eM, eN, b8, b9, ca, a9, cb, cc, cd, ce, eO, cf, eP, eQ, eR, eS int32
	var eT, cg, eU, eV, ba, ch, eW, eX, eY, eZ, e0, e1, e2, ci, e3, e4 int32
	var aC, e5, bb, bc, e6, cj, e7, e8, e9, fa, fb, fc, fd, fe, ck, ff int32
	var fg, fh, fi, fj, j, k, l, n, o, p, q, r, s, t, fk, fl int32
	var fm, fn, fo, fp, w, fq, fr, fs int32
	var cl int64
	z = 0
	cm = m.G1
	if cm == 2 {
		goto p
	}
	g = l0
	h = l1
	D = l2
	aD = z
	aE = z
	aF = z
	Q = z
	aG = z
	R = z
	S = z
q:
	cB = m.G1
	if cB == 2 {
		goto r
	}
	e = z
s:
	cI = m.G1
	bd = 0
	if base.B2i32(cI == bd)|base.B2i32(e == bd) != 0 {
		goto t
	}
	c = aG
u:
	dc = m.G1
	if dc == 0 {
		goto v
	}
	E = aD
	T = aE
	ah = aF
w:
	df = m.G1
	if df == 0 {
		goto x
	}
	U = E
	A = T
	K = ah
	ai = Q
	L = R
	N = S
y:
	di = m.G1
	if U != 0 {
		goto z
	}
	bk = 1
A:
	if bk != 0 {
		goto B
	}
	aK = ai
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	F = U
	aj = aK
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	V = aj
G:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	bn = A
I:
	ak = F
	al = bn
	G = V
f:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	bu = ak
	bv = al
K:
	bw = bu
	Y = bv
	H = K
	Z = G
	B = L
	C = N
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	am = bw
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	an = am
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	ao = g
	ap = h
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	v = ao
	aM = ap
V:
	dF = m.G1
	if dF == 0 {
		goto W
	}
	by = an
	bz = Y
X:
	x = aM
	bA = by
	I = bz
	bB = H
	bC = Z
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	ar = bA
	f = bB
	as = bC
aa:
	dJ = m.G1
	if dJ == 0 {
		goto ab
	}
	aP = ar
ac:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bX = f
ae:
	ac = aP
	i = bX
b:
	er = m.G1
	if er == 0 {
		goto af
	}
	y = ac
ag:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
	bY = as
ai:
	ew = m.G1
	if ew != 0 {
		goto aj
	}
	au = base.B2i32(i == 0)
ak:
	ex = m.G1
	if ex == 0 {
		goto al
	}
	aW = au
am:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
ao:
	P = aW
j:
	eA = m.G1
	if eA != 0 {
		goto ap
	}
	av = base.B2i32(y == 0)
aq:
	eB = m.G1
	if eB == 0 {
		goto ar
	}
	aY = av
as:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
au:
	ad = aY
k:
	eE = m.G1
	if eE == 0 {
		goto av
	}
	aZ = x
	a0 = y
	a1 = I
aw:
	eF = m.G1
	if eF == 0 {
		b1 = v
		b2 = aZ
		b3 = a0
		b4 = a1
		b5 = ad
		b6 = P
		goto ax
	}
	ae = v
	af = aZ
	ax = a0
	ay = a1
	az = ad
	aA = P
l:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	b1 = ae
	b2 = af
	b3 = ax
	b4 = ay
	b5 = az
	b6 = aA
ax:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	b7 = b1
	a2 = b2
	a3 = b3
	a4 = b4
	a5 = b5
	a6 = b6
	a7 = B
	a8 = C
aB:
	eJ = m.G1
	if eJ == 0 {
		goto aC
	}
	aB = b7
aD:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(e == 9) != 0 {
		goto aE
	}
aF:
	eN = m.G1
	if eN == 0 {
		goto aG
	}
	b8 = aB
	b9 = a2
	ca = a3
	a9 = a4
	cb = a5
	cc = a6
	cd = a7
	ce = a8
aH:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 10) != 0 {
		goto aI
	}
aJ:
	fj = m.G1
	if fj == 0 {
		goto aK
	}
	m.StepsLeft = b
	return
p:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 40
	cq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = cr
	h = cA
	D = cs
	aD = ct
	aE = cu
	aF = cv
	Q = cw
	aG = cx
	R = cy
	S = cz
	goto q
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = t
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = s
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 40
	m.StepsLeft = b
	return
r:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto s
t:
	cJ = m.G1
	if cJ == 2 {
		goto aL
	}
	ag = D
aM:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	be = 0
aO:
	if base.B2i32(cQ == 0)|base.B2i32(be == 0) != 0 {
		goto aP
	}
	bf = ag
aQ:
	c0 = m.G1
	if c0 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G1
	if db == 1 {
		j = g
		k = h
		l = aD
		n = aE
		o = aF
		p = Q
		q = aG
		r = R
		s = S
		t = 0
		goto a
	}
	c = bh
	goto u
aL:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ag = cP
	goto aM
aS:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + bg
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ag
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + bg
	bh = 0
	goto m
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	be = cX
	goto aO
aP:
	m.StepsLeft = b - 1
	cY = Fn5900(m, ag)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aS
	}
	bf = cY
	goto aQ
aR:
	bh = bf
	goto m
v:
	dd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	de = base.I32_div_s(g, int32(2))
	bi = dd + de
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = bi
	T = base.B2i32(uint32(bi) <= uint32(int32(1)<<(uint(bj)%32)))
	ah = bj
	goto w
x:
	if T != 0 {
		bw = E
		Y = T
		H = ah
		Z = Q
		B = R
		C = S
		goto L
	}
	if 134217728 <= uint32(E) {
		b7 = g
		a2 = h
		a3 = E
		a4 = T
		a5 = ah
		a6 = Q
		a7 = R
		a8 = S
		goto aB
	}
	aH = 32 - base.I32_clz(E)
	aI = aH << 3
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[79]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[80]))))
	U = base.B2i32(15 < uint32(E))
	A = int32(12) << (uint(aH) % 32)
	K = aH
	ai = aI
	L = dg
	N = dh
	goto y
z:
	bk = di
	goto A
B:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 1) != 0 {
		goto aT
	}
	aJ = ai
aU:
	dm = m.G1
	if dm == 0 {
		ak = U
		al = A
		G = aJ
		goto f
	}
	aK = aJ
	goto C
aT:
	m.StepsLeft = b - 1
	dk = Fn5715(m, A)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dl = m.G1
	if dl == bl {
		j = g
		k = h
		l = U
		n = A
		o = K
		p = ai
		q = c
		r = L
		s = N
		t = bl
		goto a
	}
	aJ = dk
	goto aU
D:
	do = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[81])))
	bm = do << 2
	F = bm
	aj = A + bm
	goto E
F:
	m.StepsLeft = b - 1
	dq = Fn5715(m, aj)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = g
		k = h
		l = F
		n = A
		o = K
		p = aj
		q = c
		r = L
		s = N
		t = 2
		goto a
	}
	V = dq
	goto G
H:
	W = A + V
	if W == 0 {
		ak = F
		al = W
		G = V
		goto f
	}
	if F == 0 {
		ak = F
		al = W
		G = V
		goto f
	}
	base.MemoryFill(m, W, int32(0), F)
	bn = W
	goto I
J:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bo = int32(1) << (uint(X) % 32)
	cl = base.I64_extend_i32_u(bo) * 12
	if base.I32_wrap_i64(int64(uint64(cl)>>32)) != 0 {
		b8 = g
		b9 = h
		ca = X
		a9 = bo
		cb = K
		cc = G
		cd = L
		ce = N
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = base.I32_wrap_i64(cl)
	if bq != 0 {
		goto aV
	}
aW:
	if 5 <= uint32(X) {
		goto aX
	}
	br = 0
aY:
	m.StepsLeft = b - 1
	Fn5740(m, bp, int32(int64(br)+int64(int32(12)<<(uint(X)%32))))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = G
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(L)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c+bs))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(K)
	aL = c + 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bt = dv + bs
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bt)
	bu = aL
	bv = bt
	goto K
aV:
	base.MemoryCopy(m, G, bp, bq)
	goto aW
aX:
	du = *(*int32)(unsafe.Add(a, uint32(X<<3)+uint32(_consts[81])))
	br = du << 2
	goto aY
M:
	dx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = dx
	goto N
O:
	if am != 0 {
		ae = g
		af = h
		ax = am
		ay = Y
		az = H
		aA = Z
		goto l
	}
	an = base.B2i32(2 < g)
	goto P
Q:
	if an != 0 {
		v = g
		aM = h
		goto V
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	dB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ao = dA
	ap = dB
	goto R
S:
	m.StepsLeft = b - 1
	Fn9358(m, c, D, ao, ap)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = ao
		k = ap
		l = an
		n = Y
		o = H
		p = Z
		q = c
		r = B
		s = C
		t = 3
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return
W:
	bx = base.B2i32(4 < uint32(H))
	if 4 < uint32(H) {
		ae = v
		af = aM
		ax = bx
		ay = Y
		az = H
		aA = Z
		goto l
	}
	by = bx
	bz = 0
	goto X
Z:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O == 0 {
		goto n
	}
	if O&3 != 0 {
		goto n
	}
	aa = O + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aq == 0 {
		goto aZ
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if dH&8220 != 0 {
		goto a0
	}
	bF = aq
a1:
	bG = bF
a2:
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = base.B2i32(bG != bH)
	f = O
	as = bH
	goto aa
n:
	switch O {
	case 0:
		aa = 28505444
		goto c
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if O&1 != 0 {
		goto a5
	}
	bD = 28506972
a6:
	aa = bD
	goto c
a4:
	aa = 28505440
	goto c
a3:
	aa = 28505436
	goto c
a5:
	bD = 28505372
	goto a6
aZ:
	bG = 0
	goto a2
a0:
	bE = aq
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if dI&8220 != 0 {
		bE = aN
		goto a7
	}
	bF = aN
	goto a1
ab:
	if ar != 0 {
		ac = ar
		i = f
		goto b
	}
	dK = base.B2i32(f == 0)
	if f == 0 {
		ac = dK
		i = f
		goto b
	}
	bI = f & 3
	if bI != 0 {
		ac = bI
		i = f
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aO = dL & 8
	if aO != 0 {
		ac = aO
		i = f
		goto b
	}
	aP = aO
	goto ac
ad:
	bJ = 0
	dN = m.G1
	if dN == 2 {
		goto a8
	}
	d = f
a9:
	dU = m.G1
	if dU == 2 {
		goto ba
	}
	aQ = bJ
bb:
	d1 = m.G1
	if d1 == 0 {
		goto bc
	}
	at = bJ
bd:
	d2 = m.G1
	if d2 == 0 {
		goto be
	}
bf:
	d8 = m.G1
	bR = 0
	if base.B2i32(d8 == bR)|base.B2i32(aQ == bR) != 0 {
		goto bg
	}
	aT = d
bh:
	eb = m.G1
	if eb == 0 {
		goto bi
	}
	J = aT
d:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aQ == 1) != 0 {
		goto bj
	}
	bT = J
bk:
	ef = m.G1
	if ef == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eq = m.G1
	if eq == 1 {
		j = v
		k = x
		l = aP
		n = I
		o = f
		p = as
		q = c
		r = B
		s = C
		t = 4
		goto a
	}
	bX = aU
	goto ae
a8:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	d = dT
	goto a9
o:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bV
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bW
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bU
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bW
	aU = 0
	goto g
ba:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aQ = d0
	goto bb
bc:
	bK = 0
	at = base.B2i32(d == bK) | base.B2i32(d&3 != bK)
	goto bd
be:
	if at == 0 {
		goto bm
	}
	bL = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(bL)%32)&43 != 0 {
		goto bn
	}
	bM = 0
bo:
	if bM != 0 {
		goto e
	}
	aR = d&1 | 20
bp:
	if uint32(aR) < 4 {
		goto h
	}
	if aR == 26 {
		goto bq
	}
	if at != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 26 {
		goto e
	}
	if aS&127002 == 53274 {
		goto e
	}
	if aS&131072 != 0 {
		goto br
	}
	bP = 1610612736
bs:
	bQ = bP
bt:
	if bQ&67633151 != 0 {
		J = d
		goto d
	}
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d7 = *(*int32)(unsafe.Add(a, _consts[11]))
	if d6 != d7 {
		J = d
		goto d
	}
	goto bf
bu:
	if ab&131072 != 0 {
		J = d
		goto d
	}
	goto h
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bQ = d5
	goto bt
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = d3 & 31
	goto bp
bn:
	bM = base.B2i32(uint32(bL) <= 5)
	goto bo
bq:
	if at != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab&127007 == 53274 {
		goto bu
	}
	if ab&31 != 26 {
		goto i
	}
	if ab&127002 == 53274 {
		goto i
	}
	if ab&131072 != 0 {
		goto bv
	}
	bN = 1610612736
bw:
	bO = bN
bx:
	if bO&67633151 == 0 {
		goto h
	}
	J = d
	goto d
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bO = d4
	goto bx
bv:
	bN = 1879048193
	goto bw
br:
	bP = 1879048193
	goto bs
bg:
	m.StepsLeft = b - 1
	d9 = Fn9411(m, d)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bU = d
		bV = 0
		goto o
	}
	aT = d9
	goto bh
bi:
	aU = aT
	goto g
bj:
	m.StepsLeft = b - 1
	ed = Fn9465(m, J)
	a = m.M
	b = m.StepsLeft
	bS = 1
	ee = m.G1
	if ee == bS {
		bU = J
		bV = bS
		goto o
	}
	bT = ed
	goto bk
bl:
	aU = bT
	goto g
af:
	es = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = es
	goto ag
ah:
	m.StepsLeft = b - 1
	eu = Fn9325(m, c, i, y)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		j = v
		k = x
		l = y
		n = I
		o = i
		p = as
		q = c
		r = B
		s = C
		t = 5
		goto a
	}
	bY = eu
	goto ai
aj:
	au = bY
	goto ak
al:
	if au != 0 {
		P = au
		goto j
	}
	aV = i & 3
	if aV != 0 {
		P = aV
		goto j
	}
	aW = aV
	goto am
an:
	m.StepsLeft = b - 1
	Fn5546(m, D, i)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = v
		k = x
		l = y
		n = I
		o = i
		p = aW
		q = c
		r = B
		s = C
		t = 6
		goto a
	}
	goto ao
ap:
	av = i
	goto aq
ar:
	if av != 0 {
		ad = av
		goto k
	}
	aX = y & 3
	if aX != 0 {
		ad = aX
		goto k
	}
	aY = aX
	goto as
at:
	m.StepsLeft = b - 1
	Fn5546(m, D, y)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = v
		k = x
		l = y
		n = I
		o = aY
		p = P
		q = c
		r = B
		s = C
		t = 7
		goto a
	}
	goto au
av:
	bZ = x + 8
	aw = I + 2
	b0 = base.B2i32(aw < v)
	if aw < v {
		x = bZ
		bA = b0
		I = aw
		bB = ad
		bC = P
		goto Y
	}
	aZ = bZ
	a0 = b0
	a1 = aw
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn9359(m, c, ae, af, D)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = ae
		k = af
		l = ax
		n = ay
		o = az
		p = aA
		q = c
		r = B
		s = C
		t = 8
		goto a
	}
	goto az
aA:
	m.StepsLeft = b
	return
aC:
	eK = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = eK
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4979(m, aB, 25252279, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = aB
		k = a2
		l = a3
		n = a4
		o = a5
		p = a6
		q = c
		r = a7
		s = a8
		t = 9
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cf = 0
	eP = m.G1
	if eP == 2 {
		goto by
	}
	ba = 12
	ch = cf
bz:
	eW = m.G1
	if eW == 2 {
		goto bA
	}
	ci = cf
bB:
	e3 = m.G1
	if e3 == 0 {
		goto bC
	}
	bb = ba
	bc = ch
bD:
	e6 = m.G1
	cj = 0
	if base.B2i32(e6 == cj)|base.B2i32(ci == cj) != 0 {
		goto bE
	}
bF:
	e8 = m.G1
	if e8 == 0 {
		goto bG
	}
bH:
	fi = m.G1
	if fi == 1 {
		j = b8
		k = b9
		l = ca
		n = a9
		o = cb
		p = cc
		q = c
		r = cd
		s = ce
		t = 10
		goto a
	}
	goto aJ
by:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cg)))
	eV = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ba = eU
	ch = eV
	goto bz
bI:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bb
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bc
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	goto bH
bA:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ci = e2
	goto bB
bC:
	e4 = m.G0
	aC = e4 - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a9
	e5 = *(*int32)(unsafe.Add(a, _consts[19]))
	bb = e5
	bc = aC
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4979(m, bb, 25349411, bc)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto bI
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, b0, b1, b2, b3, b4, s, b5, b6, b7, b8, b9, ca, cb, cc, l int32
	var av, h, n, aU, F, Q, aV, cd, ce, cf, cg, ch, ci, cj, q, ck int32
	var aW, aw, cl, Y, ax, r, cm, aX, R, Z, cn, aY, ay, co, aZ, a0 int32
	var aa, cp, a1, a2, cq, cr, a3, e, a4, cs, a5, C, ab, ct, a6, ac int32
	var a7, az, aA, aB, aC, cu, cv, a8, cw, ad, cx, cy, a9, o, ba, ae int32
	var cz, af, cA, bb, S, ag, cB, bc, aD, cC, bd, be, ah, cD, bf, cE int32
	var cF, bg, f, bh, cG, aE, d, cH, ai, cI, bi, bj, bk, aF, aG, cJ int32
	var aH, cK, cL, cM, cN, cO, G, cP, cQ, cR, cS, cT, cU, aj, ak, aI int32
	var al, aJ, bl, cV, T, cW, cX, cY, cZ, c0, c1, c2, aK, c3, bm, aL int32
	var c4, c5, p, c6, c7, bn, U, c8, aM, aN, bo, c9, aO, bp, da, bq int32
	var db, dc, br, bs, bt, bu, dd, de, df, dg, dh, di, H, dj, dk, dl int32
	var bv, dm, bw, c, bx, dn, do, by, bz, am, an, dp, bA, dq, dr, ds int32
	var bB, ao, dt, bC, bD, du, dv, ap, dw, V, W, dx, dy, dz, bE, bF int32
	var aq, I, dA, bG, dB, dC, dD, bH, ar, dE, bI, bJ, dF, dG, J, dH int32
	var dI, dJ, bK, bL, as, K, dK, bM, dL, dM, dN, bN, at, dO, bO, bP int32
	var dP, dQ, L, dR, dS, bQ, dT, dU, X, bR, dV, dW, D, bS, dX, dY int32
	var bT, dZ, d0, bU, N, O, d1, aP, aQ, au, d2, aR, bV, bW, bX, i int32
	var j, k, g, d3, aS, aT, d4, d5, d6, d7, d8, bY, bZ, E, d9, t int32
	var u, v, w, x, y, z, A, ea, eb, ec, ed, ee, ef, B, eg, eh int32
	var ei int32
	_ = d5
	P = 0
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	l = l0
	av = l1
	h = l2
	n = l3
	aU = P
	F = P
	Q = P
	aV = P
r:
	cd = m.G1
	if cd == 2 {
		goto s
	}
	q = P
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	Y = av
	ax = aU
	r = aV
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	aa = Y
x:
	cp = m.G1
	a1 = 0
	if base.B2i32(cp == a1)|base.B2i32(q == a1) != 0 {
		goto y
	}
	a3 = l
z:
	e = a3
	a4 = aa
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	C = a4
	ab = ax
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	aB = ab
	aC = Q
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	ad = C
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	a9 = aC
I:
	o = ad
	ba = aB
	ae = a9
J:
	cz = m.G1
	if cz != 0 {
		goto K
	}
	af = base.B2i32(ae&18432 == 2048)
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	ah = af
N:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	bg = o
P:
	f = bg
	bh = ah
Q:
	cG = m.G1
	if cG == 0 {
		goto R
	}
	aE = bh
	d = ae
S:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	ai = aE
U:
	cI = m.G1
	if cI == 0 {
		goto V
	}
	aG = ai
W:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(q == 3) != 0 {
		goto X
	}
	bw = h
Y:
	c = bw
	bx = aG
Z:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
	am = bx
	an = F
ab:
	dp = m.G1
	if an != 0 {
		goto ac
	}
	bA = 1
ad:
	if bA != 0 {
		goto ae
	}
	ao = am
af:
	dt = m.G1
	if dt == 0 {
		goto ag
	}
	V = ao
	W = an
ah:
	dx = m.G1
	if dx == 0 {
		goto ai
	}
	aq = V
	I = W
aj:
	dA = m.G1
	if I != 0 {
		goto ak
	}
	bG = 1
al:
	if bG != 0 {
		goto am
	}
	ar = aq
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	as = ar
	K = I
ap:
	dK = m.G1
	if K != 0 {
		goto aq
	}
	bM = 1
ar:
	if bM != 0 {
		goto as
	}
	at = as
at:
	dO = m.G1
	if dO == 0 {
		goto au
	}
	i = c
	j = at
	k = K
	g = d
a:
	d3 = m.G1
	if d3 == 0 {
		goto av
	}
	aS = i
	aT = n
aw:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(q == 7) != 0 {
		goto ax
	}
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	bZ = g
aA:
	E = bZ
c:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 32
	b4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = b5
	av = cc
	h = b6
	n = b7
	aU = b8
	F = b9
	Q = ca
	aV = cb
	goto r
b:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = A
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 32
	m.StepsLeft = b
	return 0
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	q = cj
	goto t
u:
	aW = m.G0
	aw = aW - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = av
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = base.B2i32(cl&18432 == 2048)
	ax = aW
	r = aw
	goto v
w:
	if Y != 0 {
		e = l
		a4 = Y
		goto A
	}
	if l == 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	R = l + 4
d:
	Z = *(*int32)(unsafe.Add(a, uint32(R)))
	if Z == 0 {
		goto aC
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if cn&8220 != 0 {
		goto aD
	}
	aZ = Z
aE:
	a0 = aZ
aF:
	aa = a0
	goto x
f:
	switch l {
	case 0:
		R = 28505444
		goto d
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if l&1 != 0 {
		goto aI
	}
	aX = 28506972
aJ:
	R = aX
	goto d
aH:
	R = 28505440
	goto d
aG:
	R = 28505436
	goto d
aI:
	aX = 28505372
	goto aJ
aC:
	a0 = 0
	goto aF
aD:
	aY = Z
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if co&8220 != 0 {
		aY = ay
		goto aK
	}
	aZ = ay
	goto aE
y:
	a2 = 1
	m.StepsLeft = b - 1
	cq = Fn9419(m, aa, l, a2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == a2 {
		t = l
		u = aa
		v = h
		w = n
		x = ax
		y = F
		z = Q
		A = 0
		goto b
	}
	a3 = cq
	goto z
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = a5
	ab = base.B2i32(a5 == 0)
	goto C
D:
	if ab != 0 {
		az = ab
		aA = Q
		goto g
	}
	a6 = C & 3
	if a6 != 0 {
		az = a6
		aA = Q
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = base.B2i32(ac&31 == 5)
	if ac&31 == 5 {
		o = C
		ba = a7
		ae = ac
		goto J
	}
	az = a7
	aA = ac
g:
	aB = az
	aC = aA
	goto E
F:
	m.StepsLeft = b - 1
	cv = Fn7561(m, C, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cw = m.G1
	if cw == a8 {
		t = e
		u = C
		v = h
		w = n
		x = aB
		y = F
		z = aC
		A = a8
		goto b
	}
	ad = cv
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	a9 = cy
	goto I
K:
	af = ba
	goto L
M:
	if af != 0 {
		f = o
		bh = af
		goto Q
	}
	if o == 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	S = o + 4
e:
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if ag == 0 {
		goto aL
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if cB&8220 != 0 {
		goto aM
	}
	bd = ag
aN:
	be = bd
aO:
	ah = be
	goto N
h:
	switch o {
	case 0:
		S = 28505444
		goto e
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if o&1 != 0 {
		goto aR
	}
	bb = 28506972
aS:
	S = bb
	goto e
aQ:
	S = 28505440
	goto e
aP:
	S = 28505436
	goto e
aR:
	bb = 28505372
	goto aS
aL:
	be = 0
	goto aO
aM:
	bc = ag
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if cC&8220 != 0 {
		bc = aD
		goto aT
	}
	bd = aD
	goto aN
O:
	bf = 1
	m.StepsLeft = b - 1
	cE = Fn9419(m, ah, o, bf)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == bf {
		t = e
		u = o
		v = h
		w = n
		x = ah
		y = F
		z = ae
		A = 2
		goto b
	}
	bg = cE
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	aE = base.B2i32(h == 2)
	d = 0
	goto S
T:
	if aE != 0 {
		E = d
		goto c
	}
	ai = base.B2i32(h == 0)
	goto U
V:
	if ai != 0 {
		aF = ai
		goto i
	}
	bi = h & 3
	if bi != 0 {
		aF = bi
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = base.B2i32(bj&31 == 5)
	if bj&31 == 5 {
		c = h
		bx = bk
		goto Z
	}
	aF = bk
i:
	aG = aF
	goto W
X:
	aH = 0
	cK = m.G1
	if cK == 2 {
		goto aU
	}
	aj = h
	ak = 5
	aI = 25250284
	al = 3377
	aJ = aH
	bl = aH
aV:
	cV = m.G1
	if cV != 0 {
		goto aW
	}
	T = 2
aX:
	cW = m.G1
	if cW == 2 {
		goto aY
	}
	aK = aH
aZ:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(aK == bm) != 0 {
		goto a0
	}
	p = aJ
a1:
	c6 = m.G1
	if c6 == 0 {
		goto a2
	}
	aO = ak
	bp = T
a3:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aK == 1) != 0 {
		goto a4
	}
a5:
	dc = m.G1
	if dc == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		t = e
		u = f
		v = h
		w = n
		x = aG
		y = F
		z = d
		A = 3
		goto b
	}
	bw = bv
	goto Y
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bu
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bs
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bv = 0
	goto j
aU:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 24
	cO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aj = cP
	ak = cQ
	aI = cR
	al = cS
	aJ = cT
	bl = cU
	goto aV
aW:
	T = bl
	goto aX
aY:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aK = c2
	goto aZ
a0:
	aL = 0
	m.StepsLeft = b - 1
	c4 = Fn10952(m, aj, al, aL, aL)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		br = ak
		bs = T
		bt = aJ
		bu = aL
		goto k
	}
	p = c4
	goto a1
a2:
	switch p - 2 {
	case 0, 8:
		bo = T
		goto a7
	default:
	}
	if p == 0 {
		goto l
	}
	if p&3 != 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = T
	aN = c7 & 31
m:
	if aN != ak {
		goto a8
	}
	bo = p
a7:
	bv = bo
	goto j
a8:
	m.StepsLeft = b - 1
	c9 = Fn9894(m, al)
	a = m.M
	b = m.StepsLeft
	aO = c9
	bp = aM
	goto a3
l:
	bn = 1
	U = base.I32_rotl(p, int32(31))
	if base.B2i32(uint32(U) <= 5)&(int32(base.Ui32(int32(43))>>(uint(U)%32))&bn) == 0 {
		aM = U
		aN = p&bn | 20
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[82])))
	aM = U
	aN = c8
	goto m
a4:
	m.StepsLeft = b - 1
	Fn5045(m, aj, aI, aO, p)
	a = m.M
	b = m.StepsLeft
	bq = 1
	db = m.G1
	if db == bq {
		br = aO
		bs = bp
		bt = p
		bu = bq
		goto k
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	if c == 2 {
		E = d
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	by = 127
	bz = int32(uint32(do)>>22) & by
	am = bz
	an = base.B2i32(bz != by)
	goto ab
ac:
	bA = dp
	goto ad
ae:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(q == 4) != 0 {
		goto a9
	}
	bB = am
ba:
	ao = bB
	goto af
a9:
	m.StepsLeft = b - 1
	dr = Fn4504(m, e)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		t = e
		u = f
		v = c
		w = n
		x = am
		y = an
		z = d
		A = 4
		goto b
	}
	bB = dr
	goto ba
ag:
	bC = 0
	if ao < bC {
		ap = bC
		goto n
	}
	bD = ao & 16777215
	du = *(*int32)(unsafe.Add(a, _consts[55]))
	if du <= bD {
		ap = 0
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[49])))
	ap = dv
n:
	dw = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	V = ap
	W = base.B2i32(dw != 1)
	goto ah
ai:
	if W != 0 {
		i = c
		j = V
		k = W
		g = d
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(V+71))))
	if dy&1 != 0 {
		i = c
		j = V
		k = W
		g = d
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = 127
	bF = int32(uint32(dz)>>22) & bE
	aq = bF
	I = base.B2i32(bF != bE)
	goto aj
ak:
	bG = dA
	goto al
am:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 5) != 0 {
		goto bb
	}
	bH = aq
bc:
	ar = bH
	goto an
bb:
	m.StepsLeft = b - 1
	dC = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		t = e
		u = f
		v = c
		w = n
		x = aq
		y = I
		z = d
		A = 5
		goto b
	}
	bH = dC
	goto bc
ao:
	bI = 0
	if ar < bI {
		J = bI
		goto o
	}
	bJ = ar & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[55]))
	if dF <= bJ {
		J = 0
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bJ<<4)+uint32(_consts[49])))
	J = dG
o:
	dH = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if dH != 1 {
		i = c
		j = J
		k = I
		g = d
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(J+71))))
	if dI&1 != 0 {
		i = c
		j = J
		k = I
		g = d
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 127
	bL = int32(uint32(dJ)>>22) & bK
	as = bL
	K = base.B2i32(bL != bK)
	goto ap
aq:
	bM = dK
	goto ar
as:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 6) != 0 {
		goto bd
	}
	bN = as
be:
	at = bN
	goto at
bd:
	m.StepsLeft = b - 1
	dM = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		t = e
		u = f
		v = c
		w = n
		x = as
		y = K
		z = d
		A = 6
		goto b
	}
	bN = dM
	goto be
au:
	bO = 0
	if at < bO {
		L = bO
		goto p
	}
	bP = at & 16777215
	dP = *(*int32)(unsafe.Add(a, _consts[55]))
	if dP <= bP {
		L = 0
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[49])))
	L = dQ
p:
	dR = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dR != 1 {
		i = c
		j = L
		k = K
		g = d
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(L+71))))
	if dS&1 != 0 {
		i = c
		j = L
		k = K
		g = d
		goto a
	}
	bQ = e + 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dT&32 != 0 {
		goto bf
	}
	X = bQ
bg:
	bR = f + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dV&32 != 0 {
		goto bh
	}
	D = bR
bi:
	bS = c + 16
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dX&32 != 0 {
		goto bj
	}
	bT = bS
bk:
	dZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if dZ != 1 {
		i = c
		j = X
		k = D
		g = d
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if d0 != 1 {
		i = c
		j = X
		k = D
		g = d
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bU == 0 {
		E = d
		goto c
	}
	if 1 < bU {
		E = d
		goto c
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if N < 0 {
		i = N
		j = X
		k = D
		g = d
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	d1 = base.B2i32(O < 0)
	if O < 0 {
		i = N
		j = O
		k = D
		g = d1
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if base.I32_extend8_s(aP) < 0 {
		i = N
		j = O
		k = D
		g = aP
		goto a
	}
	aQ = 255
	au = aP & aQ
	d2 = base.B2i32(uint32(au) < uint32(N&aQ))
	if d2 == 0 {
		goto bl
	}
bm:
	aR = 0
	if au == O&255 {
		goto bn
	}
	bV = aR
bo:
	if uint32(au) < uint32(N&aQ) {
		goto bp
	}
	bW = bV
bq:
	if n&-3 != 0 {
		goto br
	}
	bX = bW
bs:
	E = bX
	goto c
bf:
	dU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	X = dU
	goto bg
bh:
	dW = *(*int32)(unsafe.Add(a, uint32(bR)))
	D = dW
	goto bi
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = dY
	goto bk
bl:
	if uint32(au) < uint32(O&255) {
		E = 6
		goto c
	}
	goto bm
bn:
	bV = 6
	goto bo
bp:
	bW = aR
	goto bq
br:
	bX = aR
	goto bs
av:
	aS = base.B2i32(n&-3 != 0)
	aT = r + 8
	goto aw
ax:
	m.StepsLeft = b - 1
	d5 = Fn9564(m, e, f, aS, 4396, aT)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		t = e
		u = f
		v = aS
		w = aT
		x = j
		y = k
		z = g
		A = 7
		goto b
	}
	goto ay
az:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d8 == 2 {
		goto bt
	}
	bY = 0
bu:
	bZ = bY
	goto aA
bt:
	bY = 6
	goto bu
aB:
	m.G0 = r + 16
	m.StepsLeft = b
	return E
}
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, d, c, h, H, aK, am, I, an, J, K, L, aL int32
	var D, bN, bO, bP, bQ, bR, bS, bT, n, bU, aM, aN, ao, N, bV, aO int32
	var bW, bX, e, bY, aP, V, W, bZ, aQ, aR, X, Y, b0, aS, b1, b2 int32
	var aT, b3, aU, Z, b4, aV, aW, aX, b5, b6, ap, b7, b8, b9, aY, aa int32
	var ab, ac, ca, cb, cc, aq, cd, ce, aZ, a0, ar, as, a1, cf, at, cg int32
	var a2, ch, ci, au, a3, av, cj, a4, a5, a6, i, F, o, j, q, k int32
	var ck, cl, cm, cn, E, co, cp, cq, cr, aw, cs, ax, ct, a7, a8, ay int32
	var az, cu, cv, cw, a9, O, P, cx, aA, ba, ad, cy, aB, ae, G, cz int32
	var af, cA, ag, cB, cC, cD, bb, bc, Q, cE, bd, ah, aC, be, bf, bg int32
	var bh, bi, aD, cF, bj, bk, bl, ai, aE, bm, bn, cG, bo, aj, cH, bp int32
	var bq, br, aF, R, ak, S, aG, bs, cI, T, cJ, cK, cL, U, cM, aH int32
	var aI, al, cN, bt, cO, aJ, cP, bu, p, cQ, r, s, t, u, v, w int32
	var x, y, z, A, B, C, cR, cS, cT, cU, cV, cW, g, cX, cY, cZ int32
	l = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	d = l0
	c = l1
	h = l2
	H = l3
	aK = l
	am = l
	I = l
	an = l
	J = l
	K = l
	L = l
	aL = l
	D = l
f:
	bN = m.G1
	if bN == 2 {
		goto g
	}
	n = l
h:
	bU = m.G1
	if bU == 0 {
		goto i
	}
	ao = aK
	N = aL
j:
	bV = m.G1
	aO = 0
	if base.B2i32(bV == aO)|base.B2i32(n == aO) != 0 {
		goto k
	}
	e = an
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	V = ao
	W = am
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	X = V
	Y = W
p:
	b0 = m.G1
	if X != 0 {
		goto q
	}
	aS = 1
r:
	if aS != 0 {
		goto s
	}
	Z = Y
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	aa = X
	ab = Z
	ac = I
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	aq = aa
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	a0 = ab
z:
	ar = aq
	as = a0
	a1 = ac
A:
	cf = m.G1
	if cf != 0 {
		goto B
	}
	at = base.B2i32(ar != 3145728)
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	i = at
	F = as
	o = a1
	j = J
	q = K
	k = L
E:
	ck = m.G1
	if ck|h == 0 {
		goto F
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	E = D
H:
	co = m.G1
	if co == 0 {
		goto I
	}
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
	aw = d
L:
	cs = m.G1
	if cs == 0 {
		ay = aw
		az = F
		goto M
	}
	ax = aw
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	a7 = ax
	a8 = F
O:
	ay = a7
	az = a8
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
	a9 = az
Q:
	O = ay
	P = a9
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	aB = O
	ae = c
	G = h
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	af = aB
V:
	cA = m.G1
	if cA == 0 {
		goto W
	}
	ag = af
X:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 6) != 0 {
		goto Y
	}
	bb = ae
Z:
	bc = ag
	Q = bb
aa:
	cE = m.G1
	if cE == 0 {
		goto ab
	}
	be = bc
	bf = Q
	bg = G
ac:
	bh = be
	bi = bf
	aD = bg
ad:
	cF = m.G1
	if cF != 0 {
		goto ae
	}
	bj = aD + i
af:
	bk = bh
	bl = bi
	ai = aD
	aE = bj
	bm = P
	bn = E
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	bp = bk
	bq = bl
	br = bm
ai:
	aF = bp
	R = bq
	ak = ai
	S = aE
	aG = br
	bs = o
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = m.G1
	if cI != 0 {
		goto ak
	}
	T = R + S
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 7) != 0 {
		goto am
	}
	U = aF
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bt = R
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	aJ = bt
ar:
	cP = m.G1
	if cP != 0 {
		goto as
	}
	bu = aJ + ak
at:
	p = bu
a:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 52
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bA
	c = bM
	h = bB
	H = bC
	aK = bD
	am = bE
	I = bF
	an = bG
	J = bH
	K = bI
	L = bJ
	aL = bK
	D = bL
	goto f
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = C
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return 0
g:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	n = bT
	goto h
i:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	ao = aM
	N = aN
	goto j
k:
	m.StepsLeft = b - 1
	bW = Fn4541(m, d, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = d
		s = c
		t = h
		u = ao
		v = am
		w = I
		x = an
		y = J
		z = K
		A = L
		B = D
		C = 0
		goto b
	}
	e = bW
	goto l
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aP & 3145728
	W = aP
	goto n
o:
	if V != 0 {
		ar = V
		as = W
		a1 = I
		goto A
	}
	aQ = 127
	aR = int32(uint32(W)>>22) & aQ
	X = base.B2i32(aR != aQ)
	Y = aR
	goto p
q:
	aS = b0
	goto r
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto av
	}
	aU = Y
aw:
	Z = aU
	goto t
av:
	m.StepsLeft = b - 1
	b2 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b3 = m.G1
	if b3 == aT {
		r = d
		s = c
		t = h
		u = X
		v = Y
		w = I
		x = e
		y = J
		z = K
		A = L
		B = D
		C = aT
		goto b
	}
	aU = b2
	goto aw
u:
	aV = c + 16
	aW = 0
	if Z < aW {
		ap = aW
		goto d
	}
	aX = Z & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b5 <= aX {
		ap = 0
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[49])))
	ap = b6
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aY = aV
ay:
	aa = aY
	ab = ap
	ac = b7
	goto v
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = b9
	goto ay
w:
	m.StepsLeft = b - 1
	cb = Fn9431(m, aa, ac, ab)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = d
		s = c
		t = h
		u = aa
		v = ab
		w = ac
		x = e
		y = J
		z = K
		A = L
		B = D
		C = 2
		goto b
	}
	aq = cb
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = aq | ce&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	a0 = aZ
	goto z
B:
	at = ar
	goto C
D:
	if at == 0 {
		goto az
	}
	a2 = d + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto aA
	}
	au = a2
aB:
	a3 = c + 16
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as&8192 != 0 {
		goto aC
	}
	a4 = a3
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a6 = base.B2i32(a5 <= av)
	if a6 == 0 {
		goto aE
	}
	i = au
	F = a6
	o = av
	j = au + av
	q = a4
	k = a5
	goto E
az:
	p = -1
	goto a
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	au = ci
	goto aB
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cj
	goto aD
aE:
	p = -1
	goto a
F:
	bk = d
	bl = c
	ai = 0
	aE = i
	bm = F
	bn = D
	goto ag
G:
	m.StepsLeft = b - 1
	cm = Fn9502(m, d)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = D
		C = 3
		goto b
	}
	E = cm
	goto H
I:
	if H != 0 {
		ax = d
		goto c
	}
	if E != 0 {
		ax = d
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	cq = Fn9501(m, d, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 4
		goto b
	}
	aw = cq
	goto L
N:
	if H != 0 {
		O = o
		P = k
		goto R
	}
	a7 = o
	a8 = k
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn9501(m, c, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = ay
		s = c
		t = h
		u = i
		v = az
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 5
		goto b
	}
	a9 = cv
	goto Q
S:
	aA = -1
	if h < 0 {
		goto aF
	}
	ad = h
aG:
	cy = base.B2i32(O-ad < P)
	if O-ad < P {
		p = aA
		goto a
	}
	aB = cy
	ae = aA
	G = ad
	goto T
aF:
	ba = O + h
	if ba < 0 {
		p = aA
		goto a
	}
	ad = ba
	goto aG
U:
	if H != 0 {
		bh = aB
		bi = ae
		aD = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	af = base.B2i32(E == 0)
	goto V
W:
	if af == 0 {
		bc = af
		Q = G + i
		goto aa
	}
	ag = N + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cC = Fn9525(m, i, j, ag, e)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		r = ag
		s = ae
		t = G
		u = i
		v = P
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 6
		goto b
	}
	bb = cC
	goto Z
ab:
	if uint32(j) < uint32(Q) {
		goto aH
	}
	bd = Q
aI:
	if Q != 0 {
		goto aJ
	}
	ah = 0
aK:
	if ah != 0 {
		goto aL
	}
	aC = j
aM:
	be = aC
	bf = ah
	bg = aC - i
	goto ac
aH:
	bd = j
	goto aI
aJ:
	ah = bd
	goto aK
aL:
	aC = ah
	goto aM
ae:
	bj = i
	goto af
ah:
	if k == 0 {
		goto aN
	}
	bo = o - ai
	m.StepsLeft = b - 1
	aj = Fn8645(m, q, k, aE, bo, e)
	a = m.M
	b = m.StepsLeft
	cH = base.B2i32(aj < 0)
	if aj < 0 {
		p = aj
		goto a
	}
	bp = cH
	bq = aj
	br = bo
	goto ai
aN:
	p = ai
	goto a
ak:
	T = bs
	goto al
am:
	m.StepsLeft = b - 1
	cK = Fn8848(m, e, S, T, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		r = aF
		s = R
		t = ak
		u = S
		v = aG
		w = T
		x = e
		y = j
		z = q
		A = k
		B = bn
		C = 7
		goto b
	}
	U = cK
	goto an
ao:
	if U == T {
		aJ = R
		goto ar
	}
	aH = U - S
	aI = aG - aH
	if !(0 < aI) {
		bt = aH
		goto ap
	}
	m.StepsLeft = b - 1
	al = Fn8645(m, q, k, U, aI, e)
	a = m.M
	b = m.StepsLeft
	cN = base.B2i32(al < 0)
	if al < 0 {
		p = al
		goto a
	}
	aF = cN
	R = al
	ak = aH + ak
	S = U
	aG = aI
	bs = T
	goto aj
aq:
	p = -1
	goto a
as:
	bu = aJ
	goto at
au:
	m.G0 = N + 16
	m.StepsLeft = b
	return p
}
func Fn9626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c6, c7, c8, c9, da, E, db, dc, dd, de, df, dg, dh, z, F int32
	var A, bz, aQ, bA, e, di, dj, dk, dl, dm, dn, do, f, dp, dq, bB int32
	var ah, B, dr, bC, d, ai, ds, bD, bE, X, aj, aR, dt, du, bF, dv int32
	var dw, bG, Y, dx, dy, g, ak, dz, aS, Z, al, dA, bH, bI, bJ, am int32
	var an, ao, dB, bK, ap, dC, dD, dE, dF, dG, aq, dH, dI, dJ, dK, aT int32
	var bL, bM, bN, dL, dM, dN, dO, dP, dQ, dR, bO, dS, dT, aU, aa, dU int32
	var G, dV, dW, dX, dY, dZ, d0, bP, d1, d2, aV, d3, bQ, d4, aW, d5 int32
	var ar, aX, aY, aZ, d6, bR, bS, d7, d8, d9, ea, eb, ec, ed, ee, as int32
	var ef, eg, eh, bT, ei, ej, T, at, a0, ek, el, bU, bV, bW, a1, bX int32
	var em, en, bY, a2, c, ab, h, eo, ep, eq, au, er, bZ, es, et, b0 int32
	var eu, av, C, ev, b1, ew, ex, ey, ez, eA, b2, eB, eC, aw, b3, eD int32
	var a3, eE, eF, eG, eH, eI, eJ, eK, eL, b4, eM, eN, a4, eO, b5, eP int32
	var eQ, a5, eR, eS, eT, eU, eV, eW, b6, eX, eY, eZ, b7, e0, ac, e1 int32
	var ax, H, e2, e3, e4, ay, e5, b8, e6, b9, ca, cb, s, i, j, e7 int32
	var az, e8, cc, cd, ce, I, e9, fa, fb, fc, fd, fe, aA, ff, fg, fh int32
	var fi, aB, a6, a7, a8, fj, fk, fl, fm, fn, fo, fp, fq, cf, cg, ch int32
	var fr, fs, ci, ft, fu, fv, fw, fx, fy, fz, aC, fA, fB, fC, cj, fD int32
	var a9, fE, ck, cl, fF, U, fG, J, fH, fI, fJ, fK, cm, fL, fM, ba int32
	var fN, cn, fO, bb, fP, fQ, co, V, fR, fS, cp, fT, fU, cq, cr, bc int32
	var fV, fW, ad, fX, fY, cs, bd, ct, cu, cv, cw, aD, aE, fZ, be, f0 int32
	var f1, f2, f3, f4, bf, f5, f6, f7, ae, cx, cy, f8, f9, ga, gb, gc int32
	var gd, ge, cz, gf, cA, gg, aF, aG, gh, cB, bg, gi, gj, K, gk, bh int32
	var cC, gl, cD, cE, gm, gn, gp, gq, gr, gs, bi, gt, gu, gv, cF, gw int32
	var bj, gx, L, aH, N, gy, cG, D, O, gz, gA, gB, gC, gD, bk, gE int32
	var P, gF, gG, gH, Q, gI, cH, cI, cJ, cK, cL, bl, gJ, bm, gK, gL int32
	var gM, gN, gO, bn, gP, gQ, gR, af, cM, cN, gS, gT, gU, gV, gW, gX int32
	var gY, cO, gZ, cP, g0, aI, aJ, g1, cQ, bo, g2, g3, R, g4, bp, cR int32
	var g5, cS, cT, g6, g7, g8, g9, ha, hb, bq, hc, hd, he, cU, hf, cV int32
	var u, v, t, w, x, y, hg, ag, aK, aL, aM, aN, aO, hh, cW, hi int32
	var hj, hk, hl, hm, br, hn, ho, hp, aP, bs, bt, hq, hr, hs, ht, hu int32
	var hv, hw, bu, hx, cX, hy, hz, bv, hA, cY, hB, hC, cZ, c0, hD, hE int32
	var hF, hG, hH, hI, bw, hJ, hK, hL, hM, hN, bx, c1, c2, c3, c4, c5 int32
	var hO, hP, by, hQ, hR, hS, k, l, n, o, p, q, r, hT, hU, hV int32
	var hW, hX, hY, S, hZ, h0, h1 int32
	W = 0
	c6 = m.G1
	if c6 == 2 {
		goto s
	}
	z = l0
	F = l1
	A = l2
	bz = W
	aQ = W
	bA = W
	e = W
t:
	di = m.G1
	if di == 2 {
		goto u
	}
	f = W
v:
	dp = m.G1
	if dp == 0 {
		goto w
	}
	ah = bz
	B = bA
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	d = ah
	ai = aQ
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	X = z
	aj = F
	aR = ai
B:
	dt = m.G1
	if dt|aj == 0 {
		Y = X >> 1
		goto C
	}
	du = m.G1
	bF = 0
	if base.B2i32(du == bF)|base.B2i32(f == bF) != 0 {
		goto D
	}
	bG = X
E:
	Y = bG
C:
	dx = m.G1
	if dx == 0 {
		goto F
	}
	g = aj
	ak = aR
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	am = Y
	an = A
	ao = ak
I:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
K:
	ej = m.G1
	if ej == 0 {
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
	a0 = ao
g:
	ek = m.G1
	if ek == 0 {
		goto L
	}
	bV = T
	bW = g
	a1 = at
	bX = a0
M:
	em = m.G1
	if em != 0 {
		goto N
	}
	en = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	bY = en
O:
	a2 = bW
	c = a1
	ab = bX
	h = bY
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	au = a2
R:
	er = m.G1
	if er == 0 {
		goto S
	}
	av = au
	C = d
T:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
	ac = e
V:
	e1 = m.G1
	if e1 == 0 {
		goto W
	}
	ax = av
	H = ab
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	ay = ax
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	b9 = ay
	ca = C
ab:
	cb = b9
	s = ca
	i = H
	j = ac
ac:
	e7 = m.G1
	if e7 != 0 {
		goto ad
	}
	az = base.B2i32(s == 0)
ae:
	e8 = m.G1
	if e8 == 0 {
		goto af
	}
	I = az
ag:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	a9 = h
ai:
	fE = m.G1
	if fE == 0 {
		goto aj
	}
	aD = a9
	aE = c
ak:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
	bj = aE
am:
	gx = m.G1
	if gx == 0 {
		u = aD
		v = I
		t = bj
		w = s
		x = i
		y = j
		goto b
	}
	L = aD
	aH = I
	N = bj
c:
	gy = m.G1
	if gy == 0 {
		goto an
	}
	D = aH
	O = s
ao:
	gz = m.G1
	if gz == 0 {
		goto ap
	}
aq:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 7) != 0 {
		goto ar
	}
	bk = O
as:
	gE = m.G1
	if gE == 0 {
		goto at
	}
au:
	P = bk
av:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	Q = N
ax:
	gI = m.G1
	if gI == 0 {
		goto ay
	}
	bl = L
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
	cV = Q
aB:
	u = bl
	v = D
	t = cV
	w = P
	x = i
	y = j
b:
	hg = m.G1
	if hg == 0 {
		goto aC
	}
	ag = u
	aK = v
	aL = t
	aM = w
	aN = x
	aO = y
h:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
aE:
	hN = m.G1
	if hN == 0 {
		goto aF
	}
	bx = ag
	c1 = aK
	c2 = aL
	c3 = aM
	c4 = aN
	c5 = aO
aG:
	hO = m.G1
	if hO == 0 {
		goto aH
	}
	by = bx
aI:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
aK:
	hS = m.G1
	if hS == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 28
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	z = db
	F = dh
	A = dc
	bz = dd
	aQ = de
	bA = df
	e = dg
	goto t
a:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = r
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = q
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 28
	m.StepsLeft = b
	return 0
u:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	f = do
	goto v
w:
	dq = m.G0
	bB = dq - 16
	m.G0 = bB
	ah = base.B2i32(z <= 0)
	B = bB
	goto x
y:
	if ah != 0 {
		ag = z
		aK = F
		aL = A
		aM = ah
		aN = aQ
		aO = e
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bC
	d = bC
	ai = base.B2i32(z == 1)
	goto z
A:
	if ai != 0 {
		bV = z
		bW = F
		a1 = A
		bX = ai
		goto M
	}
	bD = base.B2i32(z != 2)
	if z != 2 {
		ag = z
		aK = F
		aL = A
		aM = d
		aN = bD
		aO = e
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F+4)))
	X = bE
	aj = base.B2i32(bE&1 == 0)
	aR = bD
	goto B
D:
	m.StepsLeft = b - 1
	dv = Fn7346(m, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = X
		l = aj
		n = A
		o = d
		p = aR
		q = e
		r = 0
		goto a
	}
	bG = dv
	goto E
F:
	dy = *(*int32)(unsafe.Add(a, uint32(A+12)))
	g = dy
	ak = base.B2i32(0 <= Y)
	goto G
H:
	if ak != 0 {
		T = Y
		at = A
		a0 = ak
		goto g
	}
	aS = Y + g
	Z = base.B2i32(0 <= aS)
	if 0 <= aS {
		T = aS
		at = A
		a0 = Z
		goto g
	}
	al = 2
	dA = base.B2i32(d == 0)
	if d == 0 {
		u = dA
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	bH = d & 3
	if bH != 0 {
		u = bH
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = base.B2i32(bI&31 != 6)
	if bI&31 != 6 {
		u = bJ
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	am = bJ
	an = al
	ao = Z
	goto I
J:
	bK = 2
	ap = 0
	dC = m.G1
	if dC == bK {
		goto aM
	}
	aT = bK
	bL = ap
	bM = ap
	bN = ap
aN:
	dL = m.G1
	if dL == 2 {
		goto aO
	}
	bO = ap
aP:
	dS = m.G1
	if dS == 0 {
		goto aQ
	}
	aX = bL
	aY = bM
	aZ = bN
aR:
	d6 = m.G1
	bR = 0
	if base.B2i32(d6 == bR)|base.B2i32(bO == bR) != 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
i:
	bT = 1
	ei = m.G1
	if ei == bT {
		k = am
		l = g
		n = an
		o = d
		p = ao
		q = e
		r = bT
		goto a
	}
	goto K
aM:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aT = dH
	bL = dI
	bM = dK
	bN = dJ
	goto aN
aV:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aT
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	goto i
aO:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bO = dR
	goto aP
aQ:
	dT = m.G0
	aU = dT - 16
	m.G0 = aU
	aa = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aa
	dU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	G = dU
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if dV != 0 {
		goto aX
	}
aY:
	dX = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dY&2147418113 == 1717960705 {
		goto aZ
	}
	bP = G + 28
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if uint32(bP) < uint32(d1+d2<<2) {
		G = bP
		goto aW
	}
	ar = 0
d:
	aX = ar
	aY = aa
	aZ = aU
	goto aR
a0:
	aV = *(*int32)(unsafe.Add(a, uint32(G+16)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if d3&2 != 0 {
		ar = aV
		goto d
	}
	bQ = aV
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ-4)))
	aW = d4 & -4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if d5&2 == 0 {
		bQ = aW
		goto a1
	}
	ar = aW
	goto d
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dW != 0 {
		goto a0
	}
	goto aY
aZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	ar = d0
	goto d
aS:
	bS = 1
	m.StepsLeft = b - 1
	Fn10813(m, aY, aX, bS, aT)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bS {
		goto aV
	}
	goto aT
aU:
	m.G0 = aZ + 16
	goto i
L:
	el = base.B2i32(T < g)
	if T < g {
		goto a2
	}
	bU = g
a3:
	a2 = g
	c = at
	ab = el
	h = bU
	goto P
a2:
	bU = T
	goto a3
N:
	bY = bV
	goto O
Q:
	m.StepsLeft = b - 1
	ep = Fn9502(m, c)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		k = h
		l = a2
		n = c
		o = d
		p = ab
		q = e
		r = 2
		goto a
	}
	au = ep
	goto R
S:
	if au != 0 {
		cb = au
		s = d
		i = ab
		j = e
		goto ac
	}
	bZ = c + 16
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if es&32 != 0 {
		goto a4
	}
	b0 = bZ
a5:
	eu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = eu
	C = b0
	goto T
a4:
	et = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = et
	goto a5
U:
	b1 = 0
	ew = m.G1
	if ew == 2 {
		goto a6
	}
	aw = c
	b3 = b1
a7:
	eD = m.G1
	if eD != 0 {
		goto a8
	}
	a3 = 0
a9:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	b4 = b1
bb:
	if base.B2i32(eE == 0)|base.B2i32(b4 == 0) != 0 {
		goto bc
	}
	a4 = aw
bd:
	eO = m.G1
	if eO == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e0 = m.G1
	if e0 == 1 {
		k = h
		l = av
		n = c
		o = C
		p = ab
		q = e
		r = 3
		goto a
	}
	ac = b7
	goto V
bf:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = a3
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	b7 = 0
	goto j
a6:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b2)))
	eC = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aw = eB
	b3 = eC
	goto a7
a8:
	a3 = b3
	goto a9
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	b4 = eL
	goto bb
bc:
	m.StepsLeft = b - 1
	eM = Fn4504(m, aw)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bf
	}
	a4 = eM
	goto bd
be:
	if a4 < 0 {
		a5 = a3
		goto k
	}
	b5 = a4 & 16777215
	eP = *(*int32)(unsafe.Add(a, _consts[55]))
	if eP <= b5 {
		a5 = 0
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b5<<4)+uint32(_consts[49])))
	a5 = eQ
k:
	b7 = a5
	goto j
W:
	ax = av + C
	H = h + C
	goto X
Y:
	m.StepsLeft = b - 1
	e3 = Fn8855(m, ac, C, H, ax)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = h
		l = ax
		n = c
		o = C
		p = H
		q = ac
		r = 4
		goto a
	}
	ay = e3
	goto Z
aa:
	b8 = base.B2i32(ay != H)
	if ay != H {
		bx = h
		c1 = b8
		c2 = c
		c3 = C
		c4 = H
		c5 = ac
		goto aG
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b9 = b8
	ca = e6
	goto ab
ad:
	az = cb
	goto ae
af:
	if az != 0 {
		L = h
		aH = az
		N = c
		goto c
	}
	cc = s & 3
	if cc != 0 {
		L = h
		aH = cc
		N = c
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	ce = base.B2i32(cd&31 != 6)
	if cd&31 != 6 {
		L = h
		aH = ce
		N = c
		goto c
	}
	I = ce
	goto ag
ah:
	fa = m.G1
	if fa == 2 {
		goto bg
	}
	aB = s
	a6 = c
	a7 = h
	a8 = 1
bh:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bi
	}
	cf = 0
bj:
	if base.B2i32(fj == 0)|base.B2i32(cf == 0) != 0 {
		goto bk
	}
	ci = aB
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fD = m.G1
	if fD == 1 {
		k = h
		l = I
		n = c
		o = s
		p = i
		q = j
		r = 5
		goto a
	}
	a9 = cj
	goto ai
bg:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aA)))
	fg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = ff
	a6 = fg
	a7 = fh
	a8 = fi
	goto bh
bn:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = ch
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a8
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	cj = 0
	goto l
bi:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cf = fq
	goto bj
bk:
	cg = 1
	ch = 0
	m.StepsLeft = b - 1
	fr = Fn8680(m, aB, a6, a7, a8, cg, ch)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == cg {
		goto bn
	}
	ci = fr
	goto bl
bm:
	cj = ci
	goto l
aj:
	ck = 0
	cl = base.B2i32(ck <= a9)
	if cl == ck {
		goto bo
	}
	fF = m.G0
	U = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(fF-16)+12)) = U
	fG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	J = fG
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if fH != 0 {
		goto bq
	}
br:
	fJ = *(*int32)(unsafe.Add(a, uint32(J+16)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK&2147418113 == 1717960705 {
		goto bs
	}
	cm = J + 28
	fL = *(*int32)(unsafe.Add(a, uint32(U)))
	fM = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(cm) < uint32(fL+fM<<2) {
		J = cm
		goto bp
	}
e:
	cq = U + 68
bt:
	cr = 2
	bc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if bc == 0 {
		ad = cr
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fV&126976 != 8192 {
		ad = cr
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	ad = fW
m:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if fX&32 != 0 {
		goto bu
	}
	cs = ad + 36
bv:
	bd = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = 0
	cu = base.B2i32(bd+1073741824 < ct)
	if cu == ct {
		goto bw
	}
	aD = cu
	aE = bd
	goto ak
bo:
	u = cl
	v = I
	t = 2
	w = s
	x = i
	y = j
	goto b
n:
	cq = V - 8
	goto bt
f:
	fR = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	if fR == V {
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(V)))
	cp = 5
	if fS&cp != cp {
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(V+4)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+1)))
	if fU&1 == 0 {
		goto n
	}
	goto e
bs:
	fQ = *(*int32)(unsafe.Add(a, uint32(J+8)))
	co = *(*int32)(unsafe.Add(a, uint32(fQ+4)))
	if co == 0 {
		goto e
	}
	V = co
	goto f
bx:
	ba = *(*int32)(unsafe.Add(a, uint32(J+16)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if fN&2 != 0 {
		V = ba
		goto f
	}
	cn = ba
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cn-4)))
	bb = fO & -4
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fP&2 == 0 {
		cn = bb
		goto by
	}
	V = bb
	goto f
bq:
	fI = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if fI != 0 {
		goto bx
	}
	goto br
bu:
	fY = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	cs = fY
	goto bv
bw:
	cv = 1
	cw = bd << (uint(cv) % 32)
	u = cw
	v = I
	t = cw | cv
	w = s
	x = i
	y = j
	goto b
al:
	be = 0
	f0 = m.G1
	if f0 == 2 {
		goto bz
	}
	ae = aE
	cx = be
	cy = be
bA:
	f8 = m.G1
	if f8 == 2 {
		goto bB
	}
	cz = be
bC:
	gf = m.G1
	if gf == 0 {
		goto bD
	}
	aF = cx
	aG = cy
bE:
	gh = m.G1
	cB = 0
	if base.B2i32(gh == cB)|base.B2i32(cz == cB) != 0 {
		goto bF
	}
	K = aF
bG:
	gk = m.G1
	if gk == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gw = m.G1
	if gw == 1 {
		k = aD
		l = I
		n = aE
		o = s
		p = i
		q = j
		r = 6
		goto a
	}
	bj = cF
	goto am
bz:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 12
	f4 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ae = f5
	cx = f6
	cy = f7
	goto bA
bI:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aG
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	cF = 0
	goto o
bB:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cz = ge
	goto bC
bD:
	cA = ae >> 31
	gg = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = gg
	aG = cA ^ ae - cA
	goto bE
bF:
	bg = 1
	m.StepsLeft = b - 1
	gi = Fn4117(m, aF, bg, bg)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == bg {
		goto bI
	}
	K = gi
	goto bG
bH:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if bh&16384 != 0 {
		goto bJ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = aG
	cD = bh
	cE = 1
bK:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = cE
	if ae < 0 {
		goto bL
	}
bM:
	cF = K
	goto o
bJ:
	cC = bh&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = cC
	cD = cC
	cE = aG
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(K))) = cD & -8193
	goto bM
an:
	cG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = base.B2i32(cG == 0)
	O = cG
	goto ao
ap:
	if D != 0 {
		goto p
	}
	if O&3 != 0 {
		goto p
	}
	gA = *(*int32)(unsafe.Add(a, uint32(O)))
	if gA&31 == 5 {
		P = O
		goto av
	}
p:
	goto aq
ar:
	m.StepsLeft = b - 1
	gC = Fn7561(m, O, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = L
		l = D
		n = N
		o = O
		p = i
		q = j
		r = 7
		goto a
	}
	bk = gC
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bk
	goto au
aw:
	m.StepsLeft = b - 1
	gG = Fn9747(m, N, P, L)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		k = L
		l = D
		n = N
		o = P
		p = i
		q = j
		r = 8
		goto a
	}
	Q = gG
	goto ax
ay:
	cH = 0
	cI = base.B2i32(cH <= Q)
	if cI == cH {
		goto bN
	}
	cJ = base.B2i32(1073741823 < uint32(Q))
	if cJ == 0 {
		goto bO
	}
	bl = cJ
	goto az
bN:
	u = cI
	v = D
	t = 2
	w = P
	x = i
	y = j
	goto b
bO:
	cK = 1
	cL = Q << (uint(cK) % 32)
	u = cL
	v = D
	t = cL | cK
	w = P
	x = i
	y = j
	goto b
aA:
	bm = 0
	gK = m.G1
	if gK == 2 {
		goto bP
	}
	af = Q
	cM = bm
	cN = bm
bQ:
	gS = m.G1
	if gS == 2 {
		goto bR
	}
	cO = bm
bS:
	gZ = m.G1
	if gZ == 0 {
		goto bT
	}
	aI = cM
	aJ = cN
bU:
	g1 = m.G1
	cQ = 0
	if base.B2i32(g1 == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bV
	}
	R = aI
bW:
	g4 = m.G1
	if g4 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hf = m.G1
	if hf == 1 {
		k = bl
		l = D
		n = Q
		o = P
		p = i
		q = j
		r = 9
		goto a
	}
	cV = cU
	goto aB
bP:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(bn)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	af = gP
	cM = gQ
	cN = gR
	goto bQ
bY:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = af
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = aJ
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 12
	cU = 0
	goto q
bR:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cO = gY
	goto bS
bT:
	cP = af >> 31
	g0 = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = g0
	aJ = cP ^ af - cP
	goto bU
bV:
	bo = 1
	m.StepsLeft = b - 1
	g2 = Fn4117(m, aI, bo, bo)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == bo {
		goto bY
	}
	R = g2
	goto bW
bX:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if bp&16384 != 0 {
		goto bZ
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = aJ
	cS = bp
	cT = 1
b0:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cT
	if af < 0 {
		goto b1
	}
b2:
	cU = R
	goto q
bZ:
	cR = bp&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	cS = cR
	cT = aJ
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(R))) = cS & -8193
	goto b2
aC:
	m.G0 = B + 16
	m.StepsLeft = b
	return t
aD:
	cW = 2
	hi = m.G1
	if hi == cW {
		goto b3
	}
	aP = ag
	bs = 1
	bt = cW
b4:
	hq = m.G1
	if hq == 2 {
		goto b5
	}
	bu = 0
b6:
	hx = m.G1
	cX = 0
	if base.B2i32(hx == cX)|base.B2i32(bu == cX) != 0 {
		goto b7
	}
	bv = aP
b8:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(bu == 1) != 0 {
		goto b9
	}
ca:
	hC = m.G1
	if hC == 0 {
		goto cb
	}
cc:
	hM = m.G1
	if hM == 1 {
		k = ag
		l = aK
		n = aL
		o = aM
		p = aN
		q = aO
		r = 10
		goto a
	}
	goto aE
b3:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 12
	hm = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(br)))
	ho = *(*int32)(unsafe.Add(a, uint32(br)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(br)+8))
	aP = hn
	bs = ho
	bt = hp
	goto b4
r:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = c0
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bt
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 12
	goto cc
b5:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	bu = hw
	goto b6
b7:
	m.StepsLeft = b - 1
	hy = Fn10738(m, aP, bs, bt)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		cZ = aP
		c0 = 0
		goto r
	}
	bv = hy
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5150(m, bv)
	a = m.M
	b = m.StepsLeft
	cY = 1
	hB = m.G1
	if hB == cY {
		cZ = bv
		c0 = cY
		goto r
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	hP = *(*int32)(unsafe.Add(a, _consts[37]))
	by = hP
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4979(m, by, 25168129, B)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		k = by
		l = c1
		n = c2
		o = c3
		p = c4
		q = c5
		r = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cG = Fn4504(m, c)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[55]))
	if cJ <= bv {
		aY = 0
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[49])))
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
	cR = Fn7561(m, C, 5, 25250284, 3377)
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
	cW = Fn4541(m, c, H)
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
	Fn9769(m, H, D, E, y, v, x)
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
	c5 = Fn4504(m, c)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[55]))
	if c8 <= bN {
		bc = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[49])))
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
	df = Fn9770(m, V, F, I, as, at, au)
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
	dl = Fn9771(m, c, Y, F, I, X, Z, aa)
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
	dM = Fn9502(m, aC)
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
	dR = Fn4550(m, P, z, aD, bg)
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
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[83]))))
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
	ed = Fn9773(m, c, aI, L, K)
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
	eh = *(*int32)(unsafe.Add(a, _consts[11]))
	aQ = eh
	goto at
au:
	m.StepsLeft = b - 1
	ej = Fn9449(m, aQ, c)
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
	eo = Fn9529(m, c, T, aS)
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
	Fn9509(m, aT, c)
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
func Fn9763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, e, I, z, ac, aZ, aC, aD, a0, T, J, j, k, cd int32
	var ce, cf, cg, ch, ci, cj, h, ck, cl, a1, cm, ad, A, cn, a2, a3 int32
	var co, cp, U, cq, aE, cr, a4, cs, ct, cu, K, cv, B, cw, cx, cy int32
	var cz, a5, cA, cB, aF, cC, a6, cD, aG, cE, cF, a7, L, cG, cH, a8 int32
	var cI, cJ, a9, ba, aH, cK, cL, l, cM, cN, cO, bb, cP, bc, bd, cQ int32
	var cR, ae, aI, be, C, f, aJ, c, af, cS, cT, bf, bg, ag, ah, cU int32
	var bh, cV, cW, bi, cX, bj, ai, cY, bk, bl, cZ, c0, aK, bm, aj, V int32
	var W, c1, bn, c2, c3, aL, ak, X, c4, c5, c6, c7, c8, c9, aM, da int32
	var db, dc, al, aN, aO, dd, de, df, dg, dh, di, dj, dk, bo, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, aP, du, dv, dw, bq, dx, aQ, dy int32
	var br, bs, dz, bt, Y, D, E, F, dA, am, dB, an, bu, G, aR, dC int32
	var bv, dD, dE, dF, dG, dH, bw, dI, dJ, ao, bx, dK, dL, dM, dN, dO int32
	var dP, dQ, by, dR, dS, aS, dT, bz, dU, dV, bA, dW, dX, dY, dZ, d0 int32
	var d1, d2, bB, d3, d4, d5, bC, d6, H, d7, ap, d8, bD, bE, N, O int32
	var P, Q, bF, R, n, bG, d9, ea, aT, eb, aU, ec, ed, bH, bI, bJ int32
	var ee, ef, aV, bK, eg, aq, Z, eh, ei, ej, ar, ek, el, aa, ab, em int32
	var en, eo, aW, ep, bL, aX, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var eq, as, at, S, au, av, aw, ax, ay, az, er, aA, es, et, eu, aB int32
	var ev, ew, aY, ex, o, p, q, r, s, t, u, v, w, x, y, ey int32
	var ez, eA, eB, eC, eD, g, eE, eF, eG int32
	i = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	e = l0
	I = l1
	z = l2
	ac = l3
	aZ = i
	aC = i
	aD = i
	a0 = i
	T = i
	J = i
	j = i
	k = i
n:
	cd = m.G1
	if cd == 2 {
		goto o
	}
	h = i
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ad = aZ
	A = a0
r:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(h == a2) != 0 {
		goto s
	}
	U = ac
t:
	cq = m.G1
	if cq != 0 {
		goto u
	}
	aE = base.B2i32(0 <= U)
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	C = I
	f = U
	aJ = aE
	c = aC
	af = aD
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	ag = aJ
	ah = af
z:
	cU = m.G1
	if ah != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	ai = ag
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	aj = ai
	V = ah
	W = T
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	ak = aj
	X = J
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	aQ = ak
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
	br = aQ
	bs = X
L:
	dz = m.G1
	if dz != 0 {
		goto M
	}
	bt = f + 1
N:
	Y = bt
	D = V
	E = W
	F = bs
d:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	am = z
P:
	dB = m.G1
	if dB == 0 {
		goto Q
	}
	G = am
	aR = Y
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	H = aR
T:
	d7 = m.G1
	if d7 != 0 {
		goto U
	}
	ap = base.B2i32(G < 2)
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	bD = G
	bE = f
	N = E
	O = F
	P = j
	Q = k
X:
	bF = ap
	R = bD
	n = bE
	bG = D
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	aT = bF
aa:
	eb = m.G1
	if eb == 0 {
		goto ab
	}
	aq = aT
	Z = bG
ac:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	ar = aq
ae:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
ag:
	aa = ar
	ab = Z
e:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	aW = aa
ai:
	ep = m.G1
	if ep == 0 {
		goto aj
	}
	bM = R
	bN = n
ak:
	bO = aW
	bP = bM
	bQ = bN
	bR = ab
	bS = N
	bT = O
	bU = P
	bV = Q
al:
	eq = m.G1
	if eq == 0 {
		goto am
	}
	as = bO
	at = bP
	S = bQ
	au = H
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = bV
f:
	er = m.G1
	if er != 0 {
		goto an
	}
	aA = as - S
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aB = au
aq:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 8) != 0 {
		goto ar
	}
as:
	aY = aB
g:
	ex = m.G1
	if ex == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 48
	b0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = b1
	I = cc
	z = b2
	ac = b3
	aZ = b4
	aC = b5
	aD = b6
	a0 = b7
	T = b8
	J = b9
	j = ca
	k = cb
	goto n
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = y
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 48
	m.StepsLeft = b
	return 0
o:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = cj
	goto p
q:
	cl = m.G0
	a1 = cl - 16
	m.G0 = a1
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = cm
	A = a1
	goto r
s:
	a3 = 0
	m.StepsLeft = b - 1
	co = Fn9764(m, I, e, ad, ac, a3)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		o = I
		p = z
		q = ac
		r = ad
		s = aC
		t = aD
		u = T
		v = J
		w = j
		x = k
		y = a3
		goto a
	}
	U = co
	goto t
u:
	aE = ad
	goto v
w:
	if aE == 0 {
		goto au
	}
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a4
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if cs&31 == 5 {
		goto av
	}
	cu = m.G0
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(cu-16)+12)) = K
	cv = *(*int32)(unsafe.Add(a, uint32(K+8)))
	B = cv
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if cw != 0 {
		goto ax
	}
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz&2147418113 == 1717960705 {
		goto az
	}
	a5 = B + 28
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	cB = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(a5) < uint32(cA+cB<<2) {
		B = a5
		goto aw
	}
b:
	a9 = K + 68
aA:
	ba = 2
	aH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if aH == 0 {
		l = ba
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cK&126976 != 8192 {
		l = ba
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	l = cL
h:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cM&32 != 0 {
		goto aB
	}
	bb = l + 36
	cP = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bc = bb
	bd = bb + cP<<2
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = cQ
	aI = cR
	be = l
aD:
	C = ae
	f = aI
	aJ = ae
	c = be
	af = base.B2i32(aI != ae)
	goto x
au:
	aY = 2
	goto g
av:
	ct = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ae = U + ct
	aI = U
	be = a4
	goto aD
i:
	a9 = L - 8
	goto aA
c:
	cG = *(*int32)(unsafe.Add(a, uint32(K - -64)))
	if cG == L {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	a8 = 5
	if cH&a8 != a8 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L+4)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	if cJ&1 == 0 {
		goto i
	}
	goto b
az:
	cF = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	if a7 == 0 {
		goto b
	}
	L = a7
	goto c
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cC&2 != 0 {
		L = aF
		goto c
	}
	a6 = aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	aG = cD & -4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cE&2 == 0 {
		a6 = aG
		goto aF
	}
	L = aG
	goto c
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cx != 0 {
		goto aE
	}
	goto ay
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(l+44)))
	cO = *(*int32)(unsafe.Add(a, uint32(l+48)))
	bc = cN
	bd = cO
	goto aC
y:
	if af != 0 {
		Y = aJ
		D = af
		E = T
		F = J
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 127
	bg = int32(uint32(cT)>>22) & bf
	ag = bg
	ah = base.B2i32(bg != bf)
	goto z
A:
	bh = cU
	goto B
C:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto aG
	}
	bj = ag
aH:
	ai = bj
	goto D
aG:
	m.StepsLeft = b - 1
	cW = Fn4504(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cX = m.G1
	if cX == bi {
		o = C
		p = z
		q = f
		r = ag
		s = c
		t = ah
		u = T
		v = J
		w = j
		x = k
		y = bi
		goto a
	}
	bj = cW
	goto aH
E:
	bk = 0
	if ai < bk {
		aK = bk
		goto j
	}
	bl = ai & 16777215
	cZ = *(*int32)(unsafe.Add(a, _consts[55]))
	if cZ <= bl {
		aK = 0
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[49])))
	aK = c0
j:
	bm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aj = base.B2i32(bm <= f)
	V = aK
	W = bm
	goto F
G:
	if aj != 0 {
		br = aj
		bs = J
		goto L
	}
	bn = e + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c2&32 != 0 {
		goto aI
	}
	aL = bn
aJ:
	ak = aL + W
	X = f + aL
	goto H
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	aL = c3
	goto aJ
I:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	al = X
	aN = ak
	aO = V
aL:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aM
	}
	bo = 0
aN:
	if base.B2i32(dd == 0)|base.B2i32(bo == 0) != 0 {
		goto aO
	}
	bp = al
aP:
	dn = m.G1
	if dn == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dx = m.G1
	if dx == 1 {
		o = C
		p = z
		q = f
		r = ak
		s = c
		t = V
		u = W
		v = X
		w = j
		x = k
		y = 2
		goto a
	}
	aQ = bq
	goto J
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	db = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	al = da
	aN = db
	aO = dc
	goto aL
aR:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = al
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bq = 0
	goto k
aM:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bo = dk
	goto aN
aO:
	m.StepsLeft = b - 1
	dl = Fn8846(m, al, aN, aO)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aR
	}
	bp = dl
	goto aP
aQ:
	bq = bp
	goto k
K:
	Y = f + aQ
	D = V
	E = W
	F = X
	goto d
M:
	bt = br
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	am = base.B2i32(c == 2)
	goto P
Q:
	if am != 0 {
		as = C
		at = am
		S = f
		au = Y
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bu = base.B2i32(an == 1)
	if an == 1 {
		as = C
		at = an
		S = f
		au = bu
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	G = an
	aR = bu
	goto R
S:
	bv = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	ao = G
	bx = bv
aT:
	dK = m.G1
	if dK == 2 {
		goto aU
	}
	by = bv
aV:
	dR = m.G1
	if dR == 0 {
		goto aW
	}
	aS = bx
aX:
	dT = m.G1
	bz = 0
	if base.B2i32(dT == bz)|base.B2i32(by == bz) != 0 {
		goto aY
	}
	bA = ao
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d6 = m.G1
	if d6 == 1 {
		o = C
		p = G
		q = f
		r = aR
		s = c
		t = D
		u = E
		v = F
		w = j
		x = k
		y = 3
		goto a
	}
	H = bC
	goto T
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bw)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ao = dI
	bx = dJ
	goto aT
a1:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aS
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bC = 0
	goto l
aU:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	by = dQ
	goto aV
aW:
	dS = *(*int32)(unsafe.Add(a, _consts[39]))
	aS = dS
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn3907(m, aS, ao)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto a1
	}
	bA = dU
	goto aZ
a0:
	bC = bA
	goto l
U:
	ap = C
	goto V
W:
	if ap != 0 {
		bO = ap
		bP = G
		bQ = f
		bR = D
		bS = E
		bT = F
		bU = j
		bV = k
		goto al
	}
	bD = G - 1
	bE = 40
	N = c + 44
	O = c + 36
	P = c + 28
	Q = c + 48
	goto X
Z:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aT = ea & 32
	goto aa
ab:
	if aT == 0 {
		goto a2
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	bH = *(*int32)(unsafe.Add(a, uint32(n+ed-36)))
	bI = 0
	bJ = base.B2i32(bI <= bH)
	if bJ == bI {
		goto a3
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = bH
	bK = ee
a4:
	eg = *(*int32)(unsafe.Add(a, uint32(bK+n-36)))
	aq = aV
	Z = eg - aV
	goto ac
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(P)))
	aV = aU
	bK = O + ef<<2
	goto a4
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(n+c)))
	ec = base.B2i32(0 <= aU)
	if 0 <= aU {
		goto a5
	}
	aa = 2
	ab = ec
	goto e
a3:
	aa = 2
	ab = bJ
	goto e
ad:
	m.StepsLeft = b - 1
	ei = Fn9529(m, e, aq, Z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		o = aq
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 4
		goto a
	}
	ar = ei
	goto ae
af:
	m.StepsLeft = b - 1
	Fn9509(m, ar, e)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = ar
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 5
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	en = Fn3927(m, H, aa)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		o = aa
		p = R
		q = n
		r = H
		s = c
		t = ab
		u = N
		v = O
		w = P
		x = Q
		y = 6
		goto a
	}
	aW = en
	goto ai
aj:
	bL = n + 4
	aX = R - 1
	if aX != 0 {
		bF = aW
		R = aX
		n = bL
		bG = ab
		goto Y
	}
	bM = aX
	bN = bL
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	aY = H
	goto g
an:
	aA = as
	goto ao
ap:
	m.StepsLeft = b - 1
	et = Fn9529(m, e, S, aA)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		o = aA
		p = at
		q = S
		r = au
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 7
		goto a
	}
	aB = et
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9509(m, aB, e)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		o = aA
		p = at
		q = S
		r = aB
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 8
		goto a
	}
	goto as
at:
	m.G0 = A + 16
	m.StepsLeft = b
	return aY
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cT = Fn4504(m, f)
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
	cW = *(*int32)(unsafe.Add(a, _consts[55]))
	if cW <= bo {
		aN = 0
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[49])))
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
	c2 = Fn9431(m, Y, aa, Z)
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
	da = Fn8850(m, t, c, B, B)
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
	dg = Fn4550(m, L, y, 0, t)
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
	dB = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = dB
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	dD = Fn4117(m, ag, aS, aS)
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
	ed = Fn5913(m, aU, aj, aW)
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
	eN = Fn5913(m, aY, ao, a0)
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
	fn = Fn5913(m, a2, av, a4)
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
	fF = Fn8850(m, t, c, d, y)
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
	fM = *(*int32)(unsafe.Add(a, _consts[84]))
	aH = fM
	aI = z + 16
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4979(m, aH, 25205154, aI)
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
	fS = *(*int32)(unsafe.Add(a, _consts[84]))
	bd = fS
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4979(m, bd, 25202639, z)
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
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c2, c3, c4, c5, c6, u, c7, c8, c9, da, db, dc, dd, de, df int32
	var c, d, e, bS, v, C, an, f, bT, dg, dh, di, dj, dk, dl, dm int32
	var i, dn, do, a3, bU, dp, a4, bV, dq, dr, av, ao, ds, dt, ap, aw int32
	var bW, bX, a5, ax, du, bY, dv, dw, a6, dx, bZ, a7, dy, dz, Q, dA int32
	var dB, b0, a8, dC, b1, ay, dD, a9, b2, dE, b3, R, b4, dF, dG, ba int32
	var dH, S, D, b5, dI, F, b6, b7, b8, aq, w, x, az, dJ, b9, dK int32
	var ca, dL, dM, dN, dO, dP, bb, dQ, dR, dS, bc, aA, cb, dT, aB, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, cc, cd, d2, d3, aC, d4, ce, d5, cf int32
	var bd, d6, d7, d8, d9, ea, eb, be, ec, ed, ee, cg, ch, ef, T, eg int32
	var eh, bf, ci, bg, cj, ck, bh, aD, ei, ej, ek, g, el, aE, em, cl int32
	var aF, aG, aH, cm, U, cn, en, bi, eo, ep, co, aI, V, eq, bj, bk int32
	var er, es, aJ, et, cp, bl, cq, cr, cs, G, H, I, J, K, eu, ev int32
	var ct, ew, bm, aK, ex, ey, ez, j, y, W, X, z, L, N, eA, aL int32
	var eB, eC, eD, eE, eF, aM, eG, eH, eI, eJ, h, cu, bn, ar, eK, eL int32
	var eM, eN, eO, eP, eQ, aN, eR, aO, eS, eT, cv, aP, aQ, eU, cw, eV int32
	var eW, A, eX, aR, eY, eZ, cx, aS, aT, e0, e1, cy, e2, cz, e3, e4 int32
	var cA, cB, cC, cD, cE, e5, cF, cG, cH, cI, e6, e7, bo, e8, e9, fa int32
	var bp, bq, br, bs, bt, fb, fc, fd, fe, ff, fg, aU, fh, fi, fj, cJ int32
	var fk, Y, fl, aV, fm, cK, as, at, cL, cM, fn, fo, fp, aW, au, fq int32
	var fr, fs, ft, cN, aX, cO, cP, cQ, cR, bu, bv, bw, bx, fu, aY, fv int32
	var by, fw, fx, cS, Z, aa, ab, O, ac, ad, ae, af, fy, P, ag, ah int32
	var ai, aj, ak, al, am, fz, bz, fA, fB, fC, fD, fE, bA, fF, fG, fH int32
	var aZ, bB, bC, fI, fJ, fK, fL, fM, fN, fO, bD, fP, cT, fQ, fR, bE int32
	var fS, cU, fT, fU, cV, cW, fV, fW, fX, fY, fZ, f0, bF, f1, f2, f3 int32
	var f4, f5, a0, bG, bH, a1, bI, bJ, bK, bL, f6, cX, f7, f8, f9, ga int32
	var gb, bM, gc, gd, ge, a2, bN, bO, gf, gg, gh, gi, gj, gk, gl, bP int32
	var gm, cY, gn, gp, bQ, gq, cZ, gr, gs, c0, c1, gt, gu, gv, gw, gx int32
	var gy, bR, gz, gA, gB, gC, gD, k, l, n, o, p, q, r, s, t int32
	var gE, gF, gG, gH, gI, gJ, B, gK, gL, gM int32
	_ = fr
	E = 0
	c2 = m.G1
	if c2 == 2 {
		goto o
	}
	c = l0
	d = l1
	e = l2
	bS = E
	v = E
	C = E
	an = E
	f = E
	bT = E
p:
	dg = m.G1
	if dg == 2 {
		goto q
	}
	i = E
r:
	dn = m.G1
	if dn == 0 {
		goto s
	}
	av = bS
	ao = bT
t:
	ds = m.G1
	if ds == 0 {
		goto u
	}
	a5 = av
	ax = an
v:
	du = m.G1
	bY = 0
	if base.B2i32(du == bY)|base.B2i32(i == bY) != 0 {
		goto w
	}
	a6 = a5
x:
	dx = m.G1
	if dx == 0 {
		Z = c
		aa = d
		ab = e
		O = a6
		ac = v
		ad = C
		ae = ax
		af = f
		goto b
	}
	bZ = a6
	a7 = ax
y:
	dy = m.G1
	if dy == 0 {
		goto z
	}
	aq = bZ
	w = v
	x = C
	az = a7
A:
	dJ = m.G1
	if aq != 0 {
		goto B
	}
	b9 = 1
C:
	if b9 == 0 {
		j = c
		y = e
		W = aq
		X = w
		z = x
		L = az
		N = f
		goto c
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	T = aq
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	bh = T
	aD = az
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	g = bh
I:
	el = m.G1
	if el != 0 {
		goto J
	}
	aE = base.B2i32(c == 0)
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	cl = w
	aF = aD
	aG = f
M:
	aH = c
	cm = aE
	U = cl
	cn = x
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = m.G1
	if en == 0 {
		goto O
	}
	aI = cm
	V = cn
P:
	eq = m.G1
	if eq == 0 {
		goto Q
	}
	bk = aI
R:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
T:
	aJ = bk
g:
	et = m.G1
	if et == 0 {
		goto U
	}
	cq = aH
	cr = U
V:
	cs = cq
	G = aJ
	H = cr
	I = V
	J = aF
	K = aG
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	aK = cs
Y:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
aa:
	ez = m.G1
	if ez == 0 {
		Z = aK
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	j = aK
	y = G
	W = g
	X = H
	z = I
	L = J
	N = K
c:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
	Y = X
ac:
	fl = m.G1
	if fl == 0 {
		goto ad
	}
	aV = W
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	cK = aV
ag:
	as = d
	at = cK
	cL = L
	cM = N
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto ai
	}
	aW = cL
	au = cM
aj:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(i == 6) != 0 {
		goto ak
	}
al:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	cP = as
	cQ = at
	cR = aW
an:
	bu = cP
	bv = cQ
	bw = cR
	bx = au
ao:
	fu = m.G1
	if fu != 0 {
		goto ap
	}
	aY = ao + 12
aq:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 7) != 0 {
		goto ar
	}
	cS = bv
as:
	Z = aY
	aa = bu
	ab = y
	O = cS
	ac = Y
	ad = z
	ae = bw
	af = bx
b:
	fy = m.G1
	if fy == 0 {
		goto at
	}
	P = Z
	ag = aa
	ah = ab
	ai = O
	aj = ac
	ak = ad
	al = ae
	am = af
d:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 8) != 0 {
		goto au
	}
av:
	f5 = m.G1
	if f5 == 0 {
		goto aw
	}
	a0 = P
	bG = ag
	bH = ah
	a1 = ai
	bI = aj
	bJ = ak
	bK = al
	bL = am
h:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 9) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 36
	c6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	da = *(*int32)(unsafe.Add(a, uint32(u)+16))
	db = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+28))
	de = *(*int32)(unsafe.Add(a, uint32(u)+32))
	df = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = c7
	d = df
	e = c8
	bS = c9
	v = dc
	C = db
	an = da
	f = dd
	bT = de
	goto p
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = t
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ao
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 36
	m.StepsLeft = b
	return 0
q:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	i = dm
	goto r
s:
	do = m.G0
	a3 = 16
	bU = do - a3
	m.G0 = bU
	dp = m.G0
	a4 = dp - a3
	m.G0 = a4
	m.StepsLeft = b - 1
	bV = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bV
	dq = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	dr = Fn10718(m, dq)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + a3
	av = base.B2i32(dr == 0)
	ao = bU
	goto t
u:
	if av != 0 {
		bZ = av
		a7 = an
		goto y
	}
	dt = base.B2i32(1 < c)
	if 1 < c {
		P = c
		ag = d
		ah = e
		ai = dt
		aj = v
		ak = C
		al = an
		am = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 0 {
		P = c
		ag = d
		ah = e
		ai = ap
		aj = v
		ak = C
		al = an
		am = f
		goto d
	}
	aw = ap & 3
	if aw != 0 {
		P = c
		ag = d
		ah = e
		ai = ap
		aj = v
		ak = C
		al = aw
		am = f
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = base.B2i32(bW&31 != 8)
	if bW&31 != 8 {
		P = c
		ag = d
		ah = e
		ai = bX
		aj = v
		ak = C
		al = aw
		am = f
		goto d
	}
	a5 = bX
	ax = aw
	goto v
w:
	m.StepsLeft = b - 1
	dv = Fn7550(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = c
		l = d
		n = e
		o = a5
		p = v
		q = C
		r = ax
		s = f
		t = 0
		goto a
	}
	a6 = dv
	goto x
z:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if dz&32 == 0 {
		goto aA
	}
	a9 = e
aB:
	b2 = 2
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+2)))
	if dE&1 != 0 {
		goto aC
	}
	b3 = 96
aD:
	R = *(*int32)(unsafe.Add(a, uint32(b3+a9)))
	if R == 2 {
		S = R
		D = b2
		goto e
	}
	b4 = R + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if dF&1 == 0 {
		goto aE
	}
	ba = b4
aF:
	if ba == 0 {
		S = R
		D = b2
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = R
	D = dH
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b5&8192 != 0 {
		goto aG
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D+12)))
	F = dI
aH:
	if c < 0 {
		a0 = c
		bG = d
		bH = e
		a1 = F
		bI = S
		bJ = D
		bK = a7
		bL = f
		goto h
	}
	b6 = base.B2i32(F == -1)
	if b6 == 0 {
		goto aI
	}
	b8 = b6
aJ:
	aq = base.B2i32(c != F)
	w = S
	x = D
	az = b8
	goto A
aA:
	Q = e
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dA&8223 != 8194 {
		goto aL
	}
	if Q == 0 {
		goto aM
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if dB&8220 != 0 {
		goto aN
	}
	b1 = Q
aO:
	ay = b1
aP:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ay+94))))
	if dD&32 == 0 {
		Q = ay
		goto aK
	}
	a9 = ay
	goto aB
aL:
	S = v
	D = 2
	goto e
aM:
	ay = 0
	goto aP
aN:
	b0 = Q
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if dC&8220 != 0 {
		b0 = a8
		goto aQ
	}
	b1 = a8
	goto aO
aC:
	b3 = 104
	goto aD
aE:
	dG = *(*int32)(unsafe.Add(a, uint32(b4)))
	ba = dG
	goto aF
aG:
	F = int32(uint32(b5)>>15) & 127
	goto aH
aI:
	b7 = base.B2i32(F < c)
	if F < c {
		a0 = c
		bG = d
		bH = e
		a1 = F
		bI = S
		bJ = D
		bK = b7
		bL = f
		goto h
	}
	b8 = b7
	goto aJ
B:
	b9 = dJ
	goto C
D:
	ca = 0
	dL = m.G1
	if dL == 2 {
		goto aR
	}
	bc = e
	aA = 3281
	cb = ca
aS:
	dT = m.G1
	if dT != 0 {
		goto aT
	}
	aB = 0
aU:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	cc = ca
aW:
	if base.B2i32(dU == 0)|base.B2i32(cc == 0) != 0 {
		goto aX
	}
	aC = aA
aY:
	d4 = m.G1
	if d4 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ch = 1
	ef = m.G1
	if ef == ch {
		k = c
		l = d
		n = e
		o = aq
		p = w
		q = x
		r = az
		s = f
		t = ch
		goto a
	}
	T = cg
	goto E
a0:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = cd
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	cg = 0
	goto i
aR:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	dR = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = dQ
	aA = dR
	cb = dS
	goto aS
aT:
	aB = cb
	goto aU
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	cc = d1
	goto aW
aX:
	cd = 0
	m.StepsLeft = b - 1
	d2 = Fn10763(m, bc, aA, cd)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto a0
	}
	aC = d2
	goto aY
aZ:
	if aC == 0 {
		bd = aB
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if ce == 0 {
		bd = aB
		goto j
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if d5&15 != 7 {
		goto a1
	}
	cf = 0
a2:
	bd = cf
j:
	cg = bd
	goto i
a1:
	cf = aC
	goto a2
F:
	eh = base.B2i32(T == 0)
	if T == 0 {
		j = c
		y = e
		W = T
		X = w
		z = x
		L = eh
		N = f
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T+8)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = base.B2i32(ci&15 != 1)
	if ci&15 != 1 {
		j = c
		y = e
		W = bf
		X = w
		z = x
		L = bg
		N = f
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	ck = base.B2i32(cj != 4575)
	if cj != 4575 {
		j = c
		y = e
		W = ck
		X = w
		z = x
		L = bg
		N = f
		goto c
	}
	bh = ck
	aD = bg
	goto G
H:
	m.StepsLeft = b - 1
	ej = Fn7530(m, e)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = c
		l = d
		n = e
		o = bh
		p = w
		q = x
		r = aD
		s = f
		t = 2
		goto a
	}
	g = ej
	goto I
J:
	aE = e
	goto K
L:
	if aE != 0 {
		cs = c
		G = aE
		H = w
		I = x
		J = aD
		K = f
		goto W
	}
	cl = 0
	aF = g + 16
	aG = g + 20
	goto M
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+U)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	if eo&4064 != 0 {
		goto a3
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	co = ep
a4:
	*(*int32)(unsafe.Add(a, uint32(co+U))) = bi
	aI = base.B2i32(bi == 0)
	V = bi
	goto P
a3:
	co = aF
	goto a4
Q:
	if aI != 0 {
		aJ = aI
		goto g
	}
	bj = V & 3
	if bj != 0 {
		aJ = bj
		goto g
	}
	bk = bj
	goto R
S:
	m.StepsLeft = b - 1
	Fn5546(m, g, V)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		k = aH
		l = d
		n = bk
		o = g
		p = U
		q = V
		r = aF
		s = aG
		t = 3
		goto a
	}
	goto T
U:
	cp = U + 4
	bl = aH - 1
	if bl != 0 {
		aH = bl
		cm = aJ
		U = cp
		cn = V
		goto N
	}
	cq = bl
	cr = cp
	goto V
X:
	ev = base.B2i32(g == 0)
	if g == 0 {
		Z = ev
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	ct = g & 3
	if ct != 0 {
		Z = ct
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bm = ew & 8
	if bm != 0 {
		Z = bm
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	aK = bm
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10498(m, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		k = aK
		l = d
		n = G
		o = g
		p = H
		q = I
		r = J
		s = K
		t = 4
		goto a
	}
	goto aa
ab:
	aL = 0
	eB = m.G1
	if eB == 2 {
		goto a5
	}
	h = j
	cu = aL
	bn = aL
	ar = aL
a6:
	eK = m.G1
	if eK == 2 {
		goto a7
	}
	aN = aL
a8:
	eR = m.G1
	if eR != 0 {
		goto a9
	}
	aO = base.B2i32(h < 0)
ba:
	eS = m.G1
	if eS == 0 {
		goto bb
	}
	aP = aO
	aQ = bn
bc:
	eU = m.G1
	cw = 0
	if base.B2i32(eU == cw)|base.B2i32(aN == cw) != 0 {
		goto bd
	}
	A = aP
be:
	eX = m.G1
	if eX == 0 {
		goto bf
	}
	aR = aQ
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	aS = aR
	aT = ar
bi:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(aN == 1) != 0 {
		goto bj
	}
	cz = h
bk:
	e3 = m.G1
	if e3 == 0 {
		goto bl
	}
	cB = cz
bm:
	cC = cB
	cD = aS
	cE = aT
bn:
	e5 = m.G1
	if e5 == 0 {
		goto bo
	}
	cF = cC
	cG = A
	cH = cD
	cI = cE
bp:
	e6 = m.G1
	if e6 == 0 {
		goto bq
	}
	bo = cF
br:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aN == 2) != 0 {
		goto bs
	}
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fk = m.G1
	if fk == 1 {
		k = j
		l = d
		n = y
		o = W
		p = X
		q = z
		r = L
		s = N
		t = 5
		goto a
	}
	Y = cJ
	goto ac
a5:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	eH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h = eG
	cu = eJ
	bn = eH
	ar = eI
	goto a6
f:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bt
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bs
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	cJ = 0
	goto k
a7:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aN = eQ
	goto a8
a9:
	aO = cu
	goto ba
bb:
	if aO != 0 {
		cF = h
		cG = aO
		cH = bn
		cI = ar
		goto bp
	}
	eT = *(*int32)(unsafe.Add(a, _consts[76]))
	if 4 < uint32(h) {
		goto l
	}
	if uint32(h) <= 2 {
		goto l
	}
	cv = h<<3 + 20
bv:
	aP = eT
	aQ = cv
	goto bc
l:
	cv = 40
	goto bv
bd:
	m.StepsLeft = b - 1
	eV = Fn5542(m, aP, 8, aQ)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bp = h
		bq = aP
		br = aQ
		bs = ar
		bt = 0
		goto f
	}
	A = eV
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 2
	aR = base.B2i32(uint32(h) < 5)
	goto bg
bh:
	if aR != 0 {
		cC = h
		cD = aR
		cE = ar
		goto bn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if eZ&16777216 != 0 {
		goto bw
	}
	cx = 27749024
bx:
	aS = A + 16
	aT = cx
	goto bi
bw:
	cx = 27748912
	goto bx
bj:
	m.StepsLeft = b - 1
	e1 = Fn9306(m, aS, aT, h)
	a = m.M
	b = m.StepsLeft
	cy = 1
	e2 = m.G1
	if e2 == cy {
		bp = h
		bq = A
		br = aS
		bs = aT
		bt = cy
		goto f
	}
	cz = e1
	goto bk
bl:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)))
	cA = e4 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	cB = cA
	goto bm
bo:
	cJ = A
	goto k
bq:
	e7 = *(*int32)(unsafe.Add(a, _consts[19]))
	bo = e7
	goto br
bs:
	m.StepsLeft = b - 1
	Fn4979(m, bo, 25356262, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		bp = bo
		bq = cG
		br = cH
		bs = cI
		bt = 2
		goto f
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Y
	aV = base.B2i32(j == 0)
	goto ae
af:
	if aV != 0 {
		bu = d
		bv = aV
		bw = L
		bx = N
		goto ao
	}
	cK = 0
	goto ag
ai:
	m.StepsLeft = b - 1
	fo = Fn3937(m, z, at)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(as)))
	aW = fo
	au = fp
	goto aj
ak:
	m.StepsLeft = b - 1
	fr = Fn5930(m, Y, aW, au)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		k = j
		l = as
		n = y
		o = at
		p = Y
		q = z
		r = aW
		s = au
		t = 6
		goto a
	}
	goto al
am:
	cN = as + 4
	aX = at + 1
	cO = base.B2i32(aX != j)
	if aX != j {
		as = cN
		at = aX
		cL = cO
		cM = au
		goto ah
	}
	cP = cN
	cQ = aX
	cR = cO
	goto an
ap:
	aY = j
	goto aq
ar:
	by = 1
	m.StepsLeft = b - 1
	fw = Fn7551(m, by, aY, y, by)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == by {
		k = aY
		l = bu
		n = y
		o = bv
		p = Y
		q = z
		r = bw
		s = bx
		t = 7
		goto a
	}
	cS = fw
	goto as
at:
	m.G0 = ao + 16
	m.StepsLeft = b
	return O
au:
	bz = 0
	fA = m.G1
	if fA == 2 {
		goto by
	}
	aZ = P
	bB = bz
	bC = bz
bz:
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	bD = bz
bB:
	fP = m.G1
	cT = 0
	if base.B2i32(fP == cT)|base.B2i32(bD == cT) != 0 {
		goto bC
	}
	bE = aZ
bD:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(bD == 1) != 0 {
		goto bE
	}
bF:
	fU = m.G1
	if fU == 0 {
		goto bG
	}
bH:
	f4 = m.G1
	if f4 == 1 {
		k = P
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = am
		t = 8
		goto a
	}
	goto av
by:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bA)))
	fG = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aZ = fF
	bB = fG
	bC = fH
	goto bz
m:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cW
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cV
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	goto bH
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bD = fO
	goto bB
bC:
	m.StepsLeft = b - 1
	fQ = Fn10738(m, aZ, bB, bC)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		cV = aZ
		cW = 0
		goto m
	}
	bE = fQ
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5150(m, bE)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fT = m.G1
	if fT == cU {
		cV = bE
		cW = cU
		goto m
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cX = 0
	f7 = m.G1
	if f7 == 2 {
		goto bI
	}
	a2 = a0
	bN = cX
	bO = a1
bJ:
	gf = m.G1
	if gf == 2 {
		goto bK
	}
	bP = cX
bL:
	gm = m.G1
	cY = 0
	if base.B2i32(gm == cY)|base.B2i32(bP == cY) != 0 {
		goto bM
	}
	bQ = a2
bN:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bP == 1) != 0 {
		goto bO
	}
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
bR:
	gC = m.G1
	if gC == 1 {
		k = a0
		l = bG
		n = bH
		o = a1
		p = bI
		q = bJ
		r = bK
		s = bL
		t = 9
		goto a
	}
	goto ay
bI:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bM)))
	gd = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	a2 = gc
	bN = gd
	bO = ge
	goto bJ
n:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = c1
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = c0
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bO
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	goto bR
bK:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bP = gl
	goto bL
bM:
	m.StepsLeft = b - 1
	gn = Fn10738(m, a2, bN, bO)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		c0 = a2
		c1 = 0
		goto n
	}
	bQ = gn
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5150(m, bQ)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gr = m.G1
	if gr == cZ {
		c0 = bQ
		c1 = cZ
		goto n
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10082(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c3, c4, c5, c6, c7, c, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, o, A, br, bs, as, at, bt, au, bu, J, di, dj, dk, dl, dm int32
	var dn, do, k, dp, bv, bw, bx, dq, av, K, B, aw, dr, by, ax, ds int32
	var dt, du, dv, dw, bz, dx, dy, bA, bB, dz, dA, dB, dC, dD, dE, dF int32
	var ay, dG, dH, az, T, g, dI, bC, dJ, dK, aA, dL, aB, dM, aC, dN int32
	var bD, dO, dP, bE, bF, dQ, dR, dS, dT, dU, dV, bG, dW, dX, dY, dZ int32
	var d0, d1, d2, bH, bI, bJ, aD, bK, bL, d3, bM, aE, h, bN, l, U int32
	var d4, aF, d5, aG, bO, d6, d7, aH, d8, bP, bQ, bR, aI, C, d9, aJ int32
	var ea, eb, aK, ec, bS, aL, ed, ee, ef, L, bT, aM, V, eg, W, eh int32
	var ei, ej, ek, el, X, em, en, eo, ep, Y, bU, bV, aN, eq, er, es int32
	var et, eu, ev, ew, aO, ex, ey, bW, ez, Z, N, eA, bX, aP, eB, eC int32
	var aa, eD, aQ, eE, eF, ab, eG, aR, eH, eI, bY, bZ, eJ, b0, b1, b2 int32
	var eK, eL, eM, eN, eO, eP, ac, eQ, eR, eS, b3, eT, b4, ad, ae, af int32
	var eU, b5, b6, b7, aS, aT, p, aU, eV, eW, b8, D, E, aV, aW, aX int32
	var aY, eX, eY, b9, eZ, e0, ca, e1, cb, cc, cd, ce, cf, cg, e2, ch int32
	var ci, cj, aZ, e, i, e3, e4, a0, e5, a1, ck, e6, e7, a2, e8, cl int32
	var cm, cn, ag, a3, e9, co, fa, fb, O, fc, fd, a4, a5, cp, cq, a6 int32
	var cr, a7, fe, a8, n, a9, ff, fg, fh, ba, F, G, fi, cs, fj, ah int32
	var fk, fl, fm, fn, fo, ai, fp, fq, fr, fs, aj, ct, cu, bb, ft, fu int32
	var fv, fw, fx, fy, fz, bc, fA, fB, cv, fC, ak, P, fD, cw, bd, fE int32
	var fF, be, fG, bf, fH, fI, bg, fJ, bh, fK, fL, fM, cx, cy, cz, fN int32
	var fO, fP, fQ, fR, fS, al, fT, fU, fV, fW, fX, fY, am, H, Q, fZ int32
	var bi, f0, f1, f2, f3, f4, cA, f5, f6, cB, cC, f7, f8, f9, ga, gb int32
	var gc, gd, bj, ge, gf, bk, an, j, gg, cD, gh, gi, bl, gj, bm, gk int32
	var bn, gl, cE, gm, gn, cF, cG, gp, gq, gr, gs, gt, gu, cH, gv, gw int32
	var gx, gy, gz, R, ao, gA, cI, cJ, ap, aq, gB, gC, q, r, s, t int32
	var u, v, w, x, gD, gE, gF, gG, gH, gI, d, gJ, gK, gL int32
	var gM, gN, y, bo, gO, cK, gP, cL, gQ, cM, cN, cO, cP, cQ, S, bp int64
	var cR, cS, ar, cT, cU, cV, I, gR, cW, gS, cX, gT, cY, cZ, c0, c1 int64
	var c2, bq, z int64
	_ = fK
	f = 0
	c3 = m.G1
	if c3 == 2 {
		goto q
	}
	o = l0
	y = l1
	A = l2
	br = f
	bs = f
	bo = 0
	as = f
	at = f
	bt = f
	au = f
	bu = f
	J = f
r:
	di = m.G1
	if di == 2 {
		goto s
	}
	k = f
t:
	dp = m.G1
	if dp == 0 {
		goto u
	}
	av = br
	K = bs
	B = bt
	aw = bu
v:
	dr = m.G1
	by = 0
	if base.B2i32(dr == by)|base.B2i32(k == by) != 0 {
		goto w
	}
	S = bo
x:
	d0 = m.G1
	if d0 == 0 {
		goto y
	}
	aE = av
	h = K
	bN = as
	l = at
	U = au
z:
	d4 = m.G1
	if d4 == 0 {
		goto A
	}
	aI = aE
	C = bN
B:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	aK = aI
D:
	ec = m.G1
	if ec == 0 {
		goto E
	}
	aM = aK
	V = h
F:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	b4 = aM
H:
	ad = b4
	ae = V
	af = C
b:
	eU = m.G1
	if eU == 0 {
		goto I
	}
	aS = ad
	aT = ae
	p = af
	aU = l
J:
	eV = m.G1
	if eV == 0 {
		goto K
	}
	b8 = aS
	cS = S
	D = aU
	E = J
L:
	aV = A
	aW = b8
	aX = aT
	ar = cS
	aY = U
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto N
	}
	I = ar
O:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	ca = aV
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	cj = ca
	aZ = aW
	e = aX
	i = aY
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	ag = cj
	a3 = aZ
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(k == 4) != 0 {
		goto V
	}
	O = a3
W:
	fc = m.G1
	if fc == 0 {
		goto X
	}
	cp = ag
	cq = e
Y:
	a6 = cp
	cr = O
	a7 = cq
Z:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	a8 = a6
	n = cr
	a9 = a7
e:
	ff = m.G1
	if ff == 0 {
		goto ab
	}
	F = a8
	G = a9
ac:
	fi = m.G1
	if F != 0 {
		goto ad
	}
	cs = 1
ae:
	if cs != 0 {
		goto af
	}
ag:
	fX = m.G1
	if fX == 0 {
		goto ah
	}
	am = F
	H = n
	Q = G
c:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 6) != 0 {
		goto ai
	}
	bq = I
aj:
	gz = m.G1
	if gz == 0 {
		goto ak
	}
	cI = H
	cJ = Q
al:
	ap = cI
	aq = cJ
d:
	gB = m.G1
	if gB == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 56
	c7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	de = *(*int32)(unsafe.Add(a, uint32(c)+40))
	df = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gN = *(*int64)(unsafe.Add(a, uint32(c)+4))
	o = c8
	y = gN
	A = c9
	br = da
	bs = db
	bo = gM
	as = dc
	at = dd
	bt = de
	au = df
	bu = dg
	J = dh
	goto r
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = x
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 56
	m.StepsLeft = b
	return 0
s:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	k = do
	goto t
u:
	bv = m.G0
	bw = bv - 16
	m.G0 = bw
	bx = o + 160
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	av = bv
	K = bx
	B = bw
	aw = dq
	goto v
w:
	ax = 0
	ds = m.G1
	if ds == 2 {
		goto an
	}
	bA = ax
	bB = ax
ao:
	dz = m.G1
	if dz == 2 {
		goto ap
	}
	ay = ax
aq:
	dG = m.G1
	if dG == 0 {
		goto ar
	}
	T = bA
	g = bB
as:
	dI = m.G1
	bC = 0
	if base.B2i32(dI == bC)|base.B2i32(ay == bC) != 0 {
		goto at
	}
	aA = T
au:
	dL = m.G1
	if dL != 0 {
		goto av
	}
	aB = base.B2i32(aA == 0)
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	aC = aB
ay:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ay == 1) != 0 {
		goto az
	}
f:
	dP = m.G1
	if dP == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		q = A
		r = av
		s = K
		z = bo
		t = as
		u = at
		v = au
		w = J
		x = 0
		goto a
	}
	S = cQ
	goto x
an:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bz)))
	dy = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = dy
	bB = dx
	goto ao
h:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bF
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = g
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	cQ = 0
	goto g
ap:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ay = dF
	goto aq
ar:
	dH = m.G0
	az = dH - 32
	m.G0 = az
	T = az + 16
	g = az
	goto as
at:
	m.StepsLeft = b - 1
	dJ = Fn12369(m, 28445120, T)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bE = T
		bF = 0
		goto h
	}
	aA = dJ
	goto au
av:
	aB = aA
	goto aw
ax:
	if aB != 0 {
		goto f
	}
	aC = g + 16
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10254(m, aC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dO = m.G1
	if dO == bD {
		bE = aC
		bF = bD
		goto h
	}
	goto f
aA:
	gO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	cK = 0
	m.StepsLeft = b - 1
	Fn12652(m, g, gO, cK, 1000000000, cK)
	a = m.M
	b = m.StepsLeft
	gP = int64(*(*int32)(unsafe.Add(a, uint32(g)+24)))
	cL = *(*int64)(unsafe.Add(a, uint32(g)))
	gQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 32
	cM = gP + cL
	cN = -1
	if uint64(cM) < uint64(cL) {
		goto aB
	}
	cO = cM
aC:
	if gQ != 0 {
		goto aD
	}
	cP = cO
aE:
	cQ = cP
	goto g
aB:
	cO = cN
	goto aC
aD:
	cP = cN
	goto aE
y:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	d2 = d1&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(d2)
	bH = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+180)))
	aD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	bL = base.B2i32(aD&8192 == bK)
	if bL == bK {
		goto aF
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bM = d3
aG:
	aE = bM
	h = bH
	bN = aD
	l = bI
	U = bL
	goto z
aF:
	bM = int32(uint32(aD)>>15) & 127
	goto aG
A:
	if aE == 0 {
		goto aH
	}
	bO = l + 160
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	d7 = d6 & 127
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(d7)
	aH = h + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	bP = d8 | 2
	*(*int32)(unsafe.Add(a, uint32(aH))) = bP
	bQ = aH
	bR = bP
aI:
	aI = bQ
	C = bR
	goto B
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(h+16)))
	d5 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aG = aF & (d5 ^ -1)
	if aG != 0 {
		bQ = aG
		bR = aF
		goto aI
	}
	ad = aG
	ae = h
	af = aF
	goto b
C:
	aJ = 1
	m.StepsLeft = b - 1
	ea = Fn9968(m, l, aJ)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == aJ {
		q = A
		r = aI
		s = h
		z = S
		t = C
		u = l
		v = U
		w = J
		x = aJ
		goto a
	}
	aK = ea
	goto D
E:
	if aK == 0 {
		goto aJ
	}
aK:
	ee = *(*int32)(unsafe.Add(a, uint32(l+248)))
	if ee == 0 {
		goto aL
	}
	L = 2
aM:
	bT = base.B2i32(L == 2)
	if L == 2 {
		ad = bT
		ae = L
		af = C
		goto b
	}
	aM = bT
	V = L
	goto F
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aL = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ed = base.B2i32((bS^-1)&aL&10 == 0)
	if (bS^-1)&aL&10 == 0 {
		ad = ed
		ae = aL
		af = C
		goto b
	}
	goto aK
aL:
	ef = *(*int32)(unsafe.Add(a, uint32(l+244)))
	L = ef
	goto aM
G:
	W = 0
	eh = m.G1
	if eh == 2 {
		goto aN
	}
	Y = V
	bU = W
	bV = W
	aN = W
aO:
	eq = m.G1
	if eq == 2 {
		goto aP
	}
	aO = W
aQ:
	ex = m.G1
	if ex == 0 {
		goto aR
	}
	Z = bU
	N = bV
aS:
	eA = m.G1
	bX = 0
	if base.B2i32(eA == bX)|base.B2i32(aO == bX) != 0 {
		goto aT
	}
	aa = Z
aU:
	eD = m.G1
	if eD != 0 {
		goto aV
	}
	aQ = base.B2i32(aa != 10)
aW:
	eE = m.G1
	if eE == 0 {
		goto aX
	}
	ab = aa
aY:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aO == 1) != 0 {
		goto aZ
	}
	bY = ab
a0:
	bZ = bY
a1:
	eJ = m.G1
	if eJ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = m.G1
	if eT == 1 {
		q = A
		r = aM
		s = V
		z = S
		t = C
		u = l
		v = U
		w = J
		x = 2
		goto a
	}
	b4 = b3
	goto H
aN:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	en = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = em
	bU = ep
	bV = en
	aN = eo
	goto aO
j:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = b2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b1
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	b3 = 0
	goto i
aP:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aO = ew
	goto aQ
aR:
	ey = m.G0
	bW = ey - 16
	m.G0 = bW
	ez = *(*int32)(unsafe.Add(a, _consts[85]))
	Z = ez
	N = bW
	goto aS
aT:
	aP = 0
	m.StepsLeft = b - 1
	eB = Fn10952(m, Y, Z, aP, aP)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		b0 = Z
		b1 = aN
		b2 = aP
		goto j
	}
	aa = eB
	goto aU
aV:
	aQ = aN
	goto aW
aX:
	if aQ != 0 {
		bZ = aa
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	eF = *(*int32)(unsafe.Add(a, _consts[86]))
	ab = eF
	goto aY
aZ:
	aR = 1
	m.StepsLeft = b - 1
	eH = Fn10772(m, Y, ab, aR, N)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == aR {
		b0 = ab
		b1 = aQ
		b2 = aR
		goto j
	}
	bY = eH
	goto a0
a2:
	m.G0 = N + 16
	b3 = bZ
	goto i
I:
	b5 = o + 160
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b7 = 1
	aS = b7
	aT = b6
	p = b5
	aU = base.B2i32(b6&3 != b7)
	goto J
K:
	if aU != 0 {
		ap = aS
		aq = aT
		goto d
	}
	bp = y - S
	eW = base.B2i32(uint64(y) < uint64(bp))
	if uint64(y) < uint64(bp) {
		goto a3
	}
	cR = bp
a4:
	b8 = eW
	cS = cR
	D = o + 24
	E = base.B2i32(1 < uint32(A))
	goto L
a3:
	cR = 0
	goto a4
N:
	cT = 1000000000
	cU = base.I64_div_u_s(ar, cT)
	*(*int64)(unsafe.Add(a, uint32(B))) = cU
	cV = ar - cU*cT
	*(*uint32)(unsafe.Add(a, uint32(B)+8)) = uint32(cV)
	I = cV
	goto O
P:
	b9 = 0
	m.StepsLeft = b - 1
	eZ = Fn12370(m, 28445124, b9, B, b9)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		q = aV
		r = aW
		s = aX
		z = I
		t = p
		u = D
		v = aY
		w = E
		x = 3
		goto a
	}
	ca = eZ
	goto Q
R:
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+180)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce&8192 != 0 {
		goto a5
	}
	cg = cd + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ci = e2
a6:
	cj = ch
	aZ = ci
	e = cb
	i = cc
	goto S
a5:
	cf = int32(uint32(ce) >> 15)
	ch = cf
	ci = cf & 127
	goto a6
T:
	if aZ == 0 {
		goto a7
	}
	ck = i + 160
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	e7 = e6 & 127
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(e7)
	a2 = e + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	cl = e8 | 2
	*(*int32)(unsafe.Add(a, uint32(a2))) = cl
	cm = cl
	cn = a2
a8:
	ag = cm
	a3 = cn
	goto U
a7:
	e4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a0 = e4 ^ -1
	e5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a1 = a0 & e5
	if a1 != 0 {
		cm = a1
		cn = a0
		goto a8
	}
	a6 = a1
	cr = a0
	a7 = e
	goto Z
V:
	co = 1
	m.StepsLeft = b - 1
	fa = Fn9968(m, i, co)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == co {
		q = ag
		r = a3
		s = e
		z = I
		t = p
		u = D
		v = i
		w = E
		x = 4
		goto a
	}
	O = fa
	goto W
X:
	if O != 0 {
		a8 = ag
		n = O
		a9 = e
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a5 = (fd ^ -1) & a4 & 10
	if a5 != 0 {
		a8 = a5
		n = O
		a9 = a4
		goto e
	}
	cp = a5
	cq = a4
	goto Y
aa:
	am = a6
	H = 0
	Q = a7
	goto c
ab:
	fg = *(*int32)(unsafe.Add(a, uint32(i+248)))
	if fg == 0 {
		goto a9
	}
	ba = 2
ba:
	F = base.B2i32(ba == 2)
	G = ba
	goto ac
a9:
	fh = *(*int32)(unsafe.Add(a, uint32(i+244)))
	ba = fh
	goto ba
ad:
	cs = fi
	goto ae
af:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(k == 5) != 0 {
		goto bb
	}
bc:
	goto ag
bb:
	ah = 0
	fk = m.G1
	if fk == 2 {
		goto bd
	}
	aj = G
	ct = ah
	cu = ah
	bb = ah
be:
	ft = m.G1
	if ft == 2 {
		goto bf
	}
	bc = ah
bg:
	fA = m.G1
	if fA == 0 {
		goto bh
	}
	ak = ct
	P = cu
bi:
	fD = m.G1
	cw = 0
	if base.B2i32(fD == cw)|base.B2i32(bc == cw) != 0 {
		goto bj
	}
	be = ak
bk:
	fG = m.G1
	if fG != 0 {
		goto bl
	}
	bf = base.B2i32(be != 10)
bm:
	fH = m.G1
	if fH == 0 {
		goto bn
	}
	bg = be
bo:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(bc == 1) != 0 {
		goto bp
	}
k:
	fM = m.G1
	if fM == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		q = F
		r = n
		s = G
		z = I
		t = p
		u = D
		v = i
		w = E
		x = 5
		goto a
	}
	goto bc
bd:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	fq = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = fp
	ct = fs
	cu = fq
	bb = fr
	goto be
m:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cz
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cy
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	goto l
bf:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bc = fz
	goto bg
bh:
	fB = m.G0
	cv = fB - 16
	m.G0 = cv
	fC = *(*int32)(unsafe.Add(a, _consts[85]))
	ak = fC
	P = cv
	goto bi
bj:
	bd = 0
	m.StepsLeft = b - 1
	fE = Fn10952(m, aj, ak, bd, bd)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		cx = ak
		cy = bb
		cz = bd
		goto m
	}
	be = fE
	goto bk
bl:
	bf = bb
	goto bm
bn:
	if bf != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	fI = *(*int32)(unsafe.Add(a, _consts[86]))
	bg = fI
	goto bo
bp:
	bh = 1
	m.StepsLeft = b - 1
	fK = Fn10772(m, aj, bg, bh, P)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == bh {
		cx = bg
		cy = bf
		cz = bh
		goto m
	}
	goto k
bq:
	m.G0 = P + 16
	goto l
ah:
	if n == 0 {
		am = F
		H = n
		Q = G
		goto c
	}
	if E != 0 {
		am = F
		H = n
		Q = G
		goto c
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(o+160))))
	ap = n
	aq = fY
	goto d
ai:
	bi = 0
	f0 = m.G1
	if f0 == 2 {
		goto br
	}
	cB = bi
	cC = bi
bs:
	f7 = m.G1
	if f7 == 2 {
		goto bt
	}
	bj = bi
bu:
	ge = m.G1
	if ge == 0 {
		goto bv
	}
	an = cB
	j = cC
bw:
	gg = m.G1
	cD = 0
	if base.B2i32(gg == cD)|base.B2i32(bj == cD) != 0 {
		goto bx
	}
	bl = an
by:
	gj = m.G1
	if gj != 0 {
		goto bz
	}
	bm = base.B2i32(bl == 0)
bA:
	gk = m.G1
	if gk == 0 {
		goto bB
	}
	bn = bm
bC:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bj == 1) != 0 {
		goto bD
	}
n:
	gn = m.G1
	if gn == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gy = m.G1
	if gy == 1 {
		q = am
		r = H
		s = Q
		z = I
		t = p
		u = D
		v = i
		w = E
		x = 6
		goto a
	}
	bq = c2
	goto aj
br:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cB = f6
	cC = f5
	goto bs
p:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cG
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = j
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 8
	c2 = 0
	goto o
bt:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bj = gd
	goto bu
bv:
	gf = m.G0
	bk = gf - 32
	m.G0 = bk
	an = bk + 16
	j = bk
	goto bw
bx:
	m.StepsLeft = b - 1
	gh = Fn12369(m, 28445120, an)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		cF = an
		cG = 0
		goto p
	}
	bl = gh
	goto by
bz:
	bm = bl
	goto bA
bB:
	if bm != 0 {
		goto n
	}
	bn = j + 16
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn10254(m, bn)
	a = m.M
	b = m.StepsLeft
	cE = 1
	gm = m.G1
	if gm == cE {
		cF = bn
		cG = cE
		goto p
	}
	goto n
bE:
	gR = *(*int64)(unsafe.Add(a, uint32(j)+16))
	cW = 0
	m.StepsLeft = b - 1
	Fn12652(m, j, gR, cW, 1000000000, cW)
	a = m.M
	b = m.StepsLeft
	gS = int64(*(*int32)(unsafe.Add(a, uint32(j)+24)))
	cX = *(*int64)(unsafe.Add(a, uint32(j)))
	gT = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + 32
	cY = gS + cX
	cZ = -1
	if uint64(cY) < uint64(cX) {
		goto bF
	}
	c0 = cY
bG:
	if gT != 0 {
		goto bH
	}
	c1 = c0
bI:
	c2 = c1
	goto o
bF:
	c0 = cZ
	goto bG
bH:
	c1 = cZ
	goto bI
ak:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint64(y) < uint64(bq) {
		ap = H
		aq = R
		goto d
	}
	ao = 1
	gA = base.B2i32(R&3 == ao)
	if R&3 == ao {
		aV = gA
		aW = ao
		aX = R
		ar = y - bq
		aY = i
		goto M
	}
	cI = ao
	cJ = R
	goto al
am:
	gC = aq&252 | aw&3
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(gC)
	m.G0 = B + 16
	m.StepsLeft = b
	return ap
}
func Fn10213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, dW, dX, dY, dZ, d0, o, d1, d2, d3, d4, d5, d6, d7, d8, aW int32
	var p, b2, b3, b4, b5, b6, b7, d9, ea, eb, ec, ed, ee, ef, d, eg int32
	var b8, b9, c, aX, aY, aZ, H, w, q, eh, ca, ei, I, J, K, ej int32
	var ek, a0, L, cb, el, cc, em, cd, ce, r, x, Q, aj, cf, en, eo int32
	var cg, a1, ep, eq, er, es, et, a2, eu, ev, ew, R, ch, ci, ex, ey int32
	var ez, eA, eB, eC, eD, cj, eE, ck, eF, ak, al, eG, cl, a3, eH, eI int32
	var y, eJ, a4, cm, eK, cn, co, eL, eM, eN, eO, eP, eQ, a5, eR, eS int32
	var eT, cp, eU, cq, N, eV, cr, S, am, cs, eW, eX, a6, eY, eZ, e0 int32
	var e1, e2, a7, e3, e4, e5, T, ct, cu, e6, e7, e8, e9, fa, fb, fc int32
	var cv, fd, cw, fe, an, ao, ff, cx, a8, fg, fh, z, fi, a9, cy, fj int32
	var cz, cA, fk, fl, fm, fn, fo, fp, ba, fq, fr, fs, cB, cC, ft, cD int32
	var U, fu, cE, V, ap, cF, fv, fw, bb, fx, fy, fz, fA, fB, bc, fC int32
	var fD, fE, W, cG, cH, fF, fG, fH, fI, fJ, fK, fL, cI, fM, cJ, fN int32
	var aq, ar, fO, cK, bd, fP, fQ, A, fR, be, cL, fS, cM, cN, fT, fU int32
	var fV, fW, fX, fY, bf, fZ, f0, f1, cO, f2, cP, as, f3, at, f4, cQ int32
	var cR, cS, bg, bh, bi, au, X, f5, f6, av, aw, f7, f8, f9, Y, ga int32
	var gb, O, cT, gc, cU, gd, cV, cW, cX, s, t, Z, ax, cY, ge, gf int32
	var bj, gg, gh, gi, gj, gk, bk, gl, gm, gn, aa, cZ, c0, gp, gq, gr int32
	var gs, gt, gu, gv, c1, gw, c2, gx, ay, az, gy, c3, bl, gz, gA, B int32
	var gB, bm, c4, gC, c5, c6, gD, gE, gF, gG, gH, gI, bn, gJ, gK, gL int32
	var c7, gM, c8, C, gN, c9, ab, aA, da, gO, gP, bo, gQ, gR, gS, gT int32
	var gU, bp, gV, gW, gX, ac, db, dc, gY, gZ, g0, g1, g2, g3, g4, dd int32
	var g5, de, g6, aB, aC, g7, df, bq, g8, g9, D, ha, br, dg, hb, dh int32
	var di, hc, hd, he, hf, hg, hh, bs, hi, hj, hk, dj, hl, dk, P, hm int32
	var dl, ad, aD, dm, hn, ho, bt, hp, hq, hr, hs, ht, bu, hu, hv, hw int32
	var ae, dn, do, hx, hy, hz, hA, hB, hC, hD, dp, hE, dq, hF, aE, aF int32
	var hG, dr, bv, hH, hI, E, hJ, bw, ds, hK, dt, du, hL, hM, hN, hO int32
	var hP, hQ, bx, hR, hS, hT, dv, hU, dw, af, hV, by, dx, dy, dz, dA int32
	var ag, bz, hW, bA, hX, hY, hZ, h0, h1, bB, h2, h3, h4, ah, dB, dC int32
	var h5, h6, h7, h8, h9, ia, ib, dD, ic, dE, id, aG, aH, ie, dF, bC int32
	var ig, ih, F, ii, bD, dG, ij, dH, dI, ik, il, im, in, io, ip, bE int32
	var iq, ir, is, dJ, it, bF, iu, bG, aI, bH, bI, bJ, bK, iv, iw, bL int32
	var aJ, bM, bN, bO, bP, ix, bQ, dK, iy, bR, aK, bS, bT, bU, bV, bW int32
	var iz, bX, iA, iB, iC, iD, iE, bY, iF, iG, iH, ai, dL, dM, iI, iJ int32
	var iK, iL, iM, iN, iO, dN, iP, dO, iQ, aL, aM, iR, dP, bZ, iS, iT int32
	var G, iU, b0, dQ, iV, dR, dS, iW, iX, iY, iZ, i0, i1, b1, i2, i3 int32
	var i4, dT, i5, dU, aN, aO, e, aP, aQ, aR, aS, i6, i7, aT, i8, aU int32
	var dV, aV, i9, f, g, h, i, j, k, l, n, ja, jb, jc, jd, je int32
	var jf, u, jg, jh, ji int32
	v = 0
	dW = m.G1
	if dW == 2 {
		goto p
	}
	aW = l0
	p = l1
	b2 = v
	b3 = v
	b4 = v
	b5 = v
	b6 = v
	b7 = v
q:
	d9 = m.G1
	if d9 == 2 {
		goto r
	}
	d = v
s:
	eg = m.G1
	if eg == 0 {
		goto t
	}
	b9 = b2
u:
	c = aW
	aX = b9
	aY = b3
	aZ = b4
	H = b5
	w = b6
	q = b7
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if eh == 0 {
		goto v
	}
	I = aX
	J = aY
	K = aZ
w:
	ej = m.G1
	if ej == 0 {
		goto x
	}
	r = I
	x = J
	Q = K
	aj = H
y:
	cf = 1
	en = m.G1
	if en|aj == 0 {
		N = Q<<(uint(cf)%32) | cf
		goto z
	}
	eo = m.G1
	cg = 0
	if base.B2i32(eo == cg)|base.B2i32(d == cg) != 0 {
		goto A
	}
	cq = Q
B:
	N = cq
z:
	eV = m.G1
	if eV == 0 {
		goto C
	}
	S = aj
	am = w
D:
	cs = 1
	eW = m.G1
	if eW|am == 0 {
		U = S<<(uint(cs)%32) | cs
		goto E
	}
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	cD = S
G:
	U = cD
E:
	fu = m.G1
	if fu == 0 {
		goto H
	}
	V = am
	ap = q
I:
	cF = 1
	fv = m.G1
	if fv|ap == 0 {
		as = V<<(uint(cF)%32) | cF
		goto J
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	cP = V
L:
	as = cP
J:
	f3 = m.G1
	if f3 == 0 {
		goto M
	}
	cS = r
	bg = x
	bh = N
	bi = U
	au = as
	X = ap
N:
	f5 = m.G1
	if f5 == 0 {
		goto O
	}
	av = cS
	aw = bg
P:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	Y = bh
R:
	ga = m.G1
	if ga == 0 {
		goto S
	}
	s = av
	t = aw
	Z = Y
	ax = bi
T:
	cY = 1
	ge = m.G1
	if ge|ax == 0 {
		C = Z<<(uint(cY)%32) | cY
		goto U
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	c8 = Z
W:
	C = c8
U:
	gN = m.G1
	if gN == 0 {
		goto X
	}
	ab = ax
	aA = au
Y:
	da = 1
	gO = m.G1
	if gO|aA == 0 {
		P = ab<<(uint(da)%32) | da
		goto Z
	}
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	dk = ab
ab:
	P = dk
Z:
	hm = m.G1
	if hm == 0 {
		goto ac
	}
	ad = aA
	aD = X
ad:
	dm = 1
	hn = m.G1
	if hn|aD == 0 {
		af = ad<<(uint(dm)%32) | dm
		goto ae
	}
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	dw = ad
ag:
	af = dw
ae:
	hV = m.G1
	if hV == 0 {
		goto ah
	}
	ag = s
	bz = aD
ai:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	bF = bz
ak:
	iu = m.G1
	if iu == 0 {
		aN = c
		aO = ag
		e = t
		aP = C
		aQ = P
		aR = af
		aS = bF
		goto b
	}
	bG = ag
	aI = t
	bH = C
	bI = P
	bJ = af
	bK = bF
al:
	iv = m.G1
	if iv == 0 {
		goto am
	}
	bL = bG
	aJ = aI
	bM = bH
	bN = bI
	bO = bJ
	bP = bK
an:
	ix = m.G1
	if ix == 0 {
		goto ao
	}
	dK = c
ap:
	iy = m.G1
	if iy == 0 {
		goto aq
	}
	bR = dK
	aK = bL
	bS = aJ
	bT = bM
	bU = bN
	bV = bO
	bW = bP
ar:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	dU = bW
at:
	aN = bR
	aO = aK
	e = bS
	aP = bT
	aQ = bU
	aR = bV
	aS = dU
b:
	i6 = m.G1
	if i6 == 0 {
		goto au
	}
	dV = aO
av:
	aV = dV
c:
	i9 = m.G1
	if i9 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 32
	d0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = d1
	p = d8
	b2 = d2
	b3 = d3
	b4 = d4
	b5 = d5
	b6 = d6
	b7 = d7
	goto q
a:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = n
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 32
	m.StepsLeft = b
	return 0
r:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	d = ef
	goto s
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if b8 != 0 {
		b9 = b8
		goto u
	}
	m.StepsLeft = b
	return 0
v:
	ca = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	I = 0
	J = ca
	K = ei & 15
	goto w
x:
	switch K {
	case 0:
	default:
		aV = I
		goto c
	case 4:
		cS = I
		bg = J
		bh = K
		bi = H
		au = w
		X = q
		goto N
	case 6:
		bG = I
		aI = J
		bH = K
		bI = H
		bJ = w
		bK = q
		goto al
	case 11:
		bL = I
		aJ = J
		bM = K
		bN = H
		bO = w
		bP = q
		goto an
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ek+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if L == 0 {
		goto f
	}
	if L&3 != 0 {
		goto f
	}
	if cb&31 == 5 {
		cd = L
		goto ax
	}
f:
	if cb&8192 != 0 {
		goto ay
	}
	el = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cc = el
az:
	em = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = em
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(a0+44)))
	r = a0
	x = cd
	Q = ce
	aj = base.B2i32(ce+1073741824 < 0)
	goto y
ay:
	cc = L + 12
	goto az
A:
	a1 = 0
	ep = m.G1
	if ep == 2 {
		goto aA
	}
	R = Q
	ch = a1
	ci = a1
aB:
	ex = m.G1
	if ex == 2 {
		goto aC
	}
	cj = a1
aD:
	eE = m.G1
	if eE == 0 {
		goto aE
	}
	ak = ch
	al = ci
aF:
	eG = m.G1
	cl = 0
	if base.B2i32(eG == cl)|base.B2i32(cj == cl) != 0 {
		goto aG
	}
	y = ak
aH:
	eJ = m.G1
	if eJ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eU = m.G1
	if eU == 1 {
		f = c
		g = r
		h = x
		i = Q
		j = aj
		k = w
		l = q
		n = 0
		goto a
	}
	cq = cp
	goto B
aA:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(a2)))
	ev = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	R = eu
	ch = ev
	ci = ew
	goto aB
aJ:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = R
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = al
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	cp = 0
	goto g
aC:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	cj = eD
	goto aD
aE:
	ck = R >> 31
	eF = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = eF
	al = ck ^ R - ck
	goto aF
aG:
	a3 = 1
	m.StepsLeft = b - 1
	eH = Fn4117(m, ak, a3, a3)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == a3 {
		goto aJ
	}
	y = eH
	goto aH
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a4&16384 != 0 {
		goto aK
	}
	eK = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = al
	cn = a4
	co = 1
aL:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = co
	if R < 0 {
		goto aM
	}
aN:
	cp = y
	goto g
aK:
	cm = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	cn = cm
	co = al
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(y))) = cn & -8193
	goto aN
C:
	cr = *(*int32)(unsafe.Add(a, uint32(r+48)))
	S = cr
	am = base.B2i32(cr+1073741824 < 0)
	goto D
F:
	a6 = 0
	eY = m.G1
	if eY == 2 {
		goto aO
	}
	T = S
	ct = a6
	cu = a6
aP:
	e6 = m.G1
	if e6 == 2 {
		goto aQ
	}
	cv = a6
aR:
	fd = m.G1
	if fd == 0 {
		goto aS
	}
	an = ct
	ao = cu
aT:
	ff = m.G1
	cx = 0
	if base.B2i32(ff == cx)|base.B2i32(cv == cx) != 0 {
		goto aU
	}
	z = an
aV:
	fi = m.G1
	if fi == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cC = 1
	ft = m.G1
	if ft == cC {
		f = c
		g = r
		h = x
		i = N
		j = S
		k = am
		l = q
		n = cC
		goto a
	}
	cD = cB
	goto G
aO:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	T = e3
	ct = e4
	cu = e5
	goto aP
aX:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = T
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ao
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	cB = 0
	goto h
aQ:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cv = fc
	goto aR
aS:
	cw = T >> 31
	fe = *(*int32)(unsafe.Add(a, _consts[4]))
	an = fe
	ao = cw ^ T - cw
	goto aT
aU:
	a8 = 1
	m.StepsLeft = b - 1
	fg = Fn4117(m, an, a8, a8)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == a8 {
		goto aX
	}
	z = fg
	goto aV
aW:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a9&16384 != 0 {
		goto aY
	}
	fj = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ao
	cz = a9
	cA = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = cA
	if T < 0 {
		goto a0
	}
a1:
	cB = z
	goto h
aY:
	cy = a9&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	cz = cy
	cA = ao
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(z))) = cz & -8193
	goto a1
H:
	cE = *(*int32)(unsafe.Add(a, uint32(r+52)))
	V = cE
	ap = base.B2i32(cE+1073741824 < 0)
	goto I
K:
	bb = 0
	fx = m.G1
	if fx == 2 {
		goto a2
	}
	W = V
	cG = bb
	cH = bb
a3:
	fF = m.G1
	if fF == 2 {
		goto a4
	}
	cI = bb
a5:
	fM = m.G1
	if fM == 0 {
		goto a6
	}
	aq = cG
	ar = cH
a7:
	fO = m.G1
	cK = 0
	if base.B2i32(fO == cK)|base.B2i32(cI == cK) != 0 {
		goto a8
	}
	A = aq
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f2 = m.G1
	if f2 == 1 {
		f = c
		g = r
		h = x
		i = N
		j = U
		k = V
		l = ap
		n = 2
		goto a
	}
	cP = cO
	goto L
a2:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 12
	fB = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	fD = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	W = fC
	cG = fD
	cH = fE
	goto a3
bb:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = ar
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	cO = 0
	goto i
a4:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cI = fL
	goto a5
a6:
	cJ = W >> 31
	fN = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = fN
	ar = cJ ^ W - cJ
	goto a7
a8:
	bd = 1
	m.StepsLeft = b - 1
	fP = Fn4117(m, aq, bd, bd)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == bd {
		goto bb
	}
	A = fP
	goto a9
ba:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if be&16384 != 0 {
		goto bc
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = ar
	cM = be
	cN = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cN
	if W < 0 {
		goto be
	}
bf:
	cO = A
	goto i
bc:
	cL = be&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	cM = cL
	cN = ar
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(A))) = cM & -8193
	goto bf
M:
	at = *(*int32)(unsafe.Add(a, uint32(r+56)))
	f4 = base.B2i32(at+1073741824 < 0)
	if at+1073741824 < 0 {
		bR = c
		aK = at
		bS = x
		bT = N
		bU = U
		bV = as
		bW = f4
		goto ar
	}
	cQ = 1
	cR = at << (uint(cQ) % 32)
	aN = c
	aO = cR
	e = x
	aP = N
	aQ = U
	aR = as
	aS = cR | cQ
	goto b
O:
	f6 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	av = 0
	aw = f6
	goto P
Q:
	m.StepsLeft = b - 1
	f8 = Fn8006(m, aw, 0)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = c
		g = av
		h = aw
		i = bh
		j = bi
		k = au
		l = X
		n = 3
		goto a
	}
	Y = f8
	goto R
S:
	if Y == 0 {
		aV = av
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	O = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if O == 0 {
		goto j
	}
	if O&3 != 0 {
		goto j
	}
	if cT&31 == 5 {
		cV = O
		goto bg
	}
j:
	if cT&8192 != 0 {
		goto bh
	}
	gc = *(*int32)(unsafe.Add(a, uint32(O+20)))
	cU = gc
bi:
	gd = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = gd
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+44)))
	s = cW
	t = cV
	Z = cX
	ax = base.B2i32(cX+1073741824 < 0)
	goto T
bh:
	cU = O + 12
	goto bi
V:
	bj = 0
	gg = m.G1
	if gg == 2 {
		goto bj
	}
	aa = Z
	cZ = bj
	c0 = bj
bk:
	gp = m.G1
	if gp == 2 {
		goto bl
	}
	c1 = bj
bm:
	gw = m.G1
	if gw == 0 {
		goto bn
	}
	ay = cZ
	az = c0
bo:
	gy = m.G1
	c3 = 0
	if base.B2i32(gy == c3)|base.B2i32(c1 == c3) != 0 {
		goto bp
	}
	B = ay
bq:
	gB = m.G1
	if gB == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gM = m.G1
	if gM == 1 {
		f = c
		g = s
		h = t
		i = Z
		j = ax
		k = au
		l = X
		n = 4
		goto a
	}
	c8 = c7
	goto W
bj:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 12
	gk = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(bk)))
	gm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aa = gl
	cZ = gm
	c0 = gn
	goto bk
bs:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aa
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = az
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 12
	c7 = 0
	goto k
bl:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	c1 = gv
	goto bm
bn:
	c2 = aa >> 31
	gx = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = gx
	az = c2 ^ aa - c2
	goto bo
bp:
	bl = 1
	m.StepsLeft = b - 1
	gz = Fn4117(m, ay, bl, bl)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == bl {
		goto bs
	}
	B = gz
	goto bq
br:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if bm&16384 != 0 {
		goto bt
	}
	gC = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = az
	c5 = bm
	c6 = 1
bu:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = c6
	if aa < 0 {
		goto bv
	}
bw:
	c7 = B
	goto k
bt:
	c4 = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = c4
	c5 = c4
	c6 = az
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(B))) = c5 & -8193
	goto bw
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(s+48)))
	ab = c9
	aA = base.B2i32(c9+1073741824 < 0)
	goto Y
aa:
	bo = 0
	gQ = m.G1
	if gQ == 2 {
		goto bx
	}
	ac = ab
	db = bo
	dc = bo
by:
	gY = m.G1
	if gY == 2 {
		goto bz
	}
	dd = bo
bA:
	g5 = m.G1
	if g5 == 0 {
		goto bB
	}
	aB = db
	aC = dc
bC:
	g7 = m.G1
	df = 0
	if base.B2i32(g7 == df)|base.B2i32(dd == df) != 0 {
		goto bD
	}
	D = aB
bE:
	ha = m.G1
	if ha == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hl = m.G1
	if hl == 1 {
		f = c
		g = s
		h = t
		i = C
		j = ab
		k = aA
		l = X
		n = 5
		goto a
	}
	dk = dj
	goto ab
bx:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 12
	gU = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(bp)))
	gW = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ac = gV
	db = gW
	dc = gX
	goto by
bG:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ac
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aC
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	dj = 0
	goto l
bz:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	dd = g4
	goto bA
bB:
	de = ac >> 31
	g6 = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = g6
	aC = de ^ ac - de
	goto bC
bD:
	bq = 1
	m.StepsLeft = b - 1
	g8 = Fn4117(m, aB, bq, bq)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == bq {
		goto bG
	}
	D = g8
	goto bE
bF:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if br&16384 != 0 {
		goto bH
	}
	hb = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = aC
	dh = br
	di = 1
bI:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = di
	if ac < 0 {
		goto bJ
	}
bK:
	dj = D
	goto l
bH:
	dg = br&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	dh = dg
	di = aC
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(D))) = dh & -8193
	goto bK
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(s+52)))
	ad = dl
	aD = base.B2i32(dl+1073741824 < 0)
	goto ad
af:
	bt = 0
	hp = m.G1
	if hp == 2 {
		goto bL
	}
	ae = ad
	dn = bt
	do = bt
bM:
	hx = m.G1
	if hx == 2 {
		goto bN
	}
	dp = bt
bO:
	hE = m.G1
	if hE == 0 {
		goto bP
	}
	aE = dn
	aF = do
bQ:
	hG = m.G1
	dr = 0
	if base.B2i32(hG == dr)|base.B2i32(dp == dr) != 0 {
		goto bR
	}
	E = aE
bS:
	hJ = m.G1
	if hJ == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hU = m.G1
	if hU == 1 {
		f = c
		g = s
		h = t
		i = C
		j = P
		k = ad
		l = aD
		n = 6
		goto a
	}
	dw = dv
	goto ag
bL:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(bu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	ae = hu
	dn = hv
	do = hw
	goto bM
bU:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aF
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	dv = 0
	goto m
bN:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dp = hD
	goto bO
bP:
	dq = ae >> 31
	hF = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = hF
	aF = dq ^ ae - dq
	goto bQ
bR:
	bv = 1
	m.StepsLeft = b - 1
	hH = Fn4117(m, aE, bv, bv)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == bv {
		goto bU
	}
	E = hH
	goto bS
bT:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if bw&16384 != 0 {
		goto bV
	}
	hK = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = aF
	dt = bw
	du = 1
bW:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = du
	if ae < 0 {
		goto bX
	}
bY:
	dv = E
	goto m
bV:
	ds = bw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	dt = ds
	du = aF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(E))) = dt & -8193
	goto bY
ah:
	by = *(*int32)(unsafe.Add(a, uint32(s+56)))
	dx = 0
	dy = base.B2i32(by+1073741824 < dx)
	if dy != dx {
		ag = by
		bz = dy
		goto ai
	}
	dz = 1
	dA = by << (uint(dz) % 32)
	aN = c
	aO = dA
	e = t
	aP = C
	aQ = P
	aR = af
	aS = dA | dz
	goto b
aj:
	bA = 0
	hX = m.G1
	if hX == 2 {
		goto bZ
	}
	ah = ag
	dB = bA
	dC = bA
b0:
	h5 = m.G1
	if h5 == 2 {
		goto b1
	}
	dD = bA
b2:
	ic = m.G1
	if ic == 0 {
		goto b3
	}
	aG = dB
	aH = dC
b4:
	ie = m.G1
	dF = 0
	if base.B2i32(ie == dF)|base.B2i32(dD == dF) != 0 {
		goto b5
	}
	F = aG
b6:
	ii = m.G1
	if ii == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	it = m.G1
	if it == 1 {
		f = c
		g = ag
		h = t
		i = C
		j = P
		k = af
		l = bz
		n = 7
		goto a
	}
	bF = dJ
	goto ak
bZ:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 12
	h1 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	ah = h2
	dB = h3
	dC = h4
	goto b0
b8:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ah
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = aH
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	dJ = 0
	goto n
b1:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	dD = ib
	goto b2
b3:
	dE = ah >> 31
	id = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = id
	aH = dE ^ ah - dE
	goto b4
b5:
	bC = 1
	m.StepsLeft = b - 1
	ig = Fn4117(m, aG, bC, bC)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == bC {
		goto b8
	}
	F = ig
	goto b6
b7:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if bD&16384 != 0 {
		goto b9
	}
	ij = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = aH
	dH = bD
	dI = 1
ca:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dI
	if ah < 0 {
		goto cb
	}
cc:
	dJ = F
	goto n
b9:
	dG = bD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	dH = dG
	dI = aH
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(F))) = dH & -8193
	goto cc
am:
	iw = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	c = iw
	aX = bG
	aY = aI
	aZ = bH
	H = bI
	w = bJ
	q = bK
	goto e
ao:
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if bQ != 0 {
		c = bQ
		aX = bL
		aY = aJ
		aZ = bM
		H = bN
		w = bO
		q = bP
		goto e
	}
	dK = bQ
	goto ap
aq:
	m.StepsLeft = b
	return 0
as:
	bX = 0
	iA = m.G1
	if iA == 2 {
		goto cd
	}
	ai = aK
	dL = bX
	dM = bX
ce:
	iI = m.G1
	if iI == 2 {
		goto cf
	}
	dN = bX
cg:
	iP = m.G1
	if iP == 0 {
		goto ch
	}
	aL = dL
	aM = dM
ci:
	iR = m.G1
	dP = 0
	if base.B2i32(iR == dP)|base.B2i32(dN == dP) != 0 {
		goto cj
	}
	G = aL
ck:
	iU = m.G1
	if iU == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i5 = m.G1
	if i5 == 1 {
		f = bR
		g = aK
		h = bS
		i = bT
		j = bU
		k = bV
		l = bW
		n = 8
		goto a
	}
	dU = dT
	goto at
cd:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 12
	iE = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bY)))
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	ai = iF
	dL = iG
	dM = iH
	goto ce
cm:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = 0
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ai
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = aM
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 12
	dT = 0
	goto o
cf:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	dN = iO
	goto cg
ch:
	dO = ai >> 31
	iQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = iQ
	aM = dO ^ ai - dO
	goto ci
cj:
	bZ = 1
	m.StepsLeft = b - 1
	iS = Fn4117(m, aL, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == bZ {
		goto cm
	}
	G = iS
	goto ck
cl:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b0&16384 != 0 {
		goto cn
	}
	iV = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aM
	dR = b0
	dS = 1
co:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = dS
	if ai < 0 {
		goto cp
	}
cq:
	dT = G
	goto o
cn:
	dQ = b0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	dR = dQ
	dS = aM
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(G))) = dR & -8193
	goto cq
au:
	if e == 0 {
		aU = e
		goto d
	}
	if e&3 != 0 {
		aU = e
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if i7&31 != 7 {
		aU = e
		goto d
	}
	m.StepsLeft = b - 1
	aT = Fn3937(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto cr
	}
	if aT&3 != 0 {
		goto cs
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if i8&31 != 5 {
		aV = 0
		goto c
	}
	aU = aT
d:
	if p != 0 {
		goto ct
	}
cu:
	dV = aN
	goto av
cr:
	m.StepsLeft = b
	return 0
cs:
	m.StepsLeft = b
	return 0
ct:
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	*(*int32)(unsafe.Add(a, uint32(p+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aR
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aP
	goto cu
aw:
	m.StepsLeft = b
	return aV
}
func Fn10408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d0, d1, d2, d3, d4, e, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, d, W, R, aB, a6, cb, cc, X, Y int32
	var a7, a8, Z, aa, ab, ac, ad, el, em, en, eo, ep, eq, er, g, es int32
	var et, cd, S, h, eu, ce, ev, a9, ae, T, ew, cf, ao, ex, ey, ez int32
	var eA, eB, ap, eC, eD, eE, eF, eG, aC, cg, ch, ci, cj, eH, eI, eJ int32
	var eK, eL, eM, eN, aD, eO, eP, ck, cl, cm, ba, eQ, eR, aq, ar, as int32
	var aE, eS, cn, aF, eT, co, eU, eV, at, eW, cp, af, cq, eX, cr, aG int32
	var eY, eZ, cs, e0, ag, e1, bb, e2, aH, e3, e4, bc, e5, e6, ct, e7 int32
	var bd, be, bf, bg, e8, e9, fa, fb, fc, fd, au, fe, ff, fg, cu, fh int32
	var ah, fi, fj, fk, fl, fm, fn, fo, cv, fp, fq, av, aw, fr, fs, ft int32
	var fu, fv, fw, fx, bh, fy, cw, fz, cx, cy, fA, fB, bi, fC, aI, fD int32
	var fE, bj, fF, fG, cz, fH, cA, fI, cB, cC, cD, fJ, fK, fL, fM, fN int32
	var fO, cE, fP, fQ, fR, bk, cF, fS, bl, fT, L, bm, bn, bo, fU, cG int32
	var fV, fW, fX, fY, fZ, cH, f0, f1, aJ, cI, f2, bp, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, cJ, gb, gc, bq, gd, cK, ge, gf, br, gg, gh, gi int32
	var gj, gk, gl, cL, gm, gn, gp, cM, gq, aK, gr, bs, bt, bu, bv, gs int32
	var aL, gt, gu, gv, gw, gx, aM, gy, gz, gA, gB, H, cN, cO, bw, gC int32
	var gD, gE, gF, gG, gH, gI, bx, gJ, gK, cP, cQ, aN, by, gL, cR, bz int32
	var gM, cS, gN, gO, bA, gP, cT, gQ, gR, gS, gT, cU, aO, bB, bC, gU int32
	var gV, cV, gW, bD, gX, gY, cW, cX, cY, cZ, gZ, g0, g1, g2, g3, g4 int32
	var aP, g5, g6, g7, c0, g8, c1, c, aQ, aR, i, g9, aS, ha, hb, c2 int32
	var hc, c3, c4, c5, c6, B, A, C, N, O, bE, bF, bG, G, ai, aj int32
	var hd, aT, he, hf, hg, hh, hi, bH, hj, hk, hl, D, c7, c8, hm, hn int32
	var ho, hp, hq, hr, hs, c9, ht, da, aU, bI, db, hu, dc, dd, bJ, aV int32
	var hv, de, bK, hw, df, hx, hy, bL, hz, hA, hB, hC, dg, dh, ak, bM int32
	var hD, di, hE, bN, dj, hF, hG, hH, hI, hJ, hK, hL, hM, hN, bO, hO int32
	var hP, hQ, ax, hR, bP, hS, dk, dl, U, E, aW, hT, dm, bQ, hU, hV int32
	var dn, hW, do, hX, hY, dp, ay, bR, hZ, aX, h0, h1, h2, h3, h4, bS int32
	var h5, h6, h7, F, dq, dr, h8, h9, ia, ib, ic, id, ie, ds, ig, dt int32
	var aY, bT, du, ih, dv, dw, bU, aZ, ii, dx, bV, ij, dy, ik, il, bW int32
	var im, in, io, ip, dz, dA, al, bX, iq, dB, ir, bY, dC, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, bZ, iB, iC, iD, az, iE, I, iF, dD, a0 int32
	var J, a1, P, K, iG, iH, iI, Q, iJ, dE, a2, iK, iL, a3, a4, iM int32
	var iN, iO, dF, iP, dG, iQ, dH, dI, dJ, dK, am, iR, iS, iT, V, aA int32
	var iU, iV, iW, iX, iY, an, iZ, b0, dL, dM, dN, dO, dP, i0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, i1, i2, a5, i3, i4, i5, dQ, dR, dS, dT int32
	var b9, dU, dV, dW, dX, i6, i7, i8, i9, ja, jb, jc, jd, ca, je, jf int32
	var jg, jh, ji, jj, jk, jl, dY, jm, jn, jo, jp, jq, jr, js, dZ, jt int32
	var ju, jv, jw, jx, jy, jz, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, jA, jB, jC, jD, jE, jF, f, jG, jH, jI int32
	z = 0
	d0 = m.G1
	if d0 == 2 {
		goto o
	}
	d = l0
	W = l1
	R = l2
	aB = l3
	a6 = l4
	cb = z
	cc = z
	X = z
	Y = z
	a7 = z
	a8 = z
	Z = z
	aa = z
	ab = z
	ac = z
	ad = z
p:
	el = m.G1
	if el == 2 {
		goto q
	}
	g = z
r:
	es = m.G1
	if es == 0 {
		goto s
	}
	S = cb
	h = cc
t:
	eu = m.G1
	if eu == 0 {
		goto u
	}
	a9 = aB
	ae = a7
	T = a8
v:
	ew = m.G1
	cf = 0
	if base.B2i32(ew == cf)|base.B2i32(g == cf) != 0 {
		goto w
	}
	ah = a9
x:
	fi = m.G1
	if fi|T == 0 {
		goto y
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	bl = S
A:
	fT = m.G1
	if fT == 0 {
		c = ah
		aQ = bl
		aR = ae
		i = T
		goto f
	}
	L = ah
	bm = bl
	bn = ae
	bo = T
B:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aK = bo
D:
	gr = m.G1
	if gr == 0 {
		goto E
	}
	bu = bm
	bv = bn
F:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	c1 = bv
H:
	c = L
	aQ = bu
	aR = c1
	i = aK
f:
	g9 = m.G1
	if g9 == 0 {
		goto I
	}
	c5 = aQ
	c6 = X
	B = Z
	A = ab
	C = ac
J:
	N = W
	O = R
	bE = c5
	bF = c6
	bG = Y
	G = aR
	ai = aa
	aj = ad
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	bP = bE
M:
	hS = m.G1
	if hS == 0 {
		goto N
	}
	U = bP
	E = bF
	aW = bG
O:
	hT = m.G1
	if hT == 0 {
		goto P
	}
	bQ = aW
Q:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	dn = bQ
T:
	hW = m.G1
	if hW == 0 {
		goto U
	}
	ay = U
	bR = dn
V:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	I = ai
X:
	iF = m.G1
	if iF == 0 {
		goto Y
	}
	a0 = N
	J = O
	a1 = ay
	P = bR
	K = aj
Z:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	Q = a1
ab:
	iJ = m.G1
	if iJ == 0 {
		goto ac
	}
	a2 = a0
ad:
	iK = m.G1
	if iK == 0 {
		goto ae
	}
	a3 = a2
	a4 = G
af:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
	dF = a3
ah:
	iP = m.G1
	if iP == 0 {
		goto ai
	}
	dI = dF
	dJ = a4
aj:
	dK = dI
	am = dJ
ak:
	iR = m.G1
	if iR == 0 {
		goto al
	}
	V = dK
	aA = E
am:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
	an = aA
aq:
	iZ = m.G1
	if iZ == 0 {
		goto ar
	}
	dN = J
	dO = Q
	dP = P
as:
	i0 = m.G1
	if i0 == 0 {
		goto at
	}
	b1 = V
	b2 = dN
	b3 = dO
	b4 = an
	b5 = dP
	b6 = am
	b7 = I
	b8 = K
au:
	i1 = m.G1
	if i1 == 0 {
		goto av
	}
	a5 = d
aw:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 11) != 0 {
		goto ax
	}
ay:
	i5 = m.G1
	if i5 == 0 {
		goto az
	}
	dQ = a5
	dR = b1
	dS = b2
	dT = b3
	b9 = b4
	dU = b5
	dV = b6
	dW = b7
	dX = b8
aA:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 12) != 0 {
		goto aB
	}
aC:
	jz = m.G1
	if jz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + -64
	d4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = d5
	W = ek
	R = d6
	aB = d7
	a6 = d8
	cb = d9
	cc = ea
	X = eb
	Y = ec
	a7 = ed
	a8 = ee
	Z = ef
	aa = ei
	ab = eg
	ac = eh
	ad = ej
	goto p
a:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = y
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = x
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - -64
	m.StepsLeft = b
	return 0
q:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	g = er
	goto r
s:
	et = m.G0
	cd = et - 16
	m.G0 = cd
	S = base.B2i32(aB != 2)
	h = cd
	goto t
u:
	if S != 0 {
		L = aB
		bm = S
		bn = a7
		bo = a8
		goto B
	}
	ce = d + 104
	ev = *(*int32)(unsafe.Add(a, uint32(ce)))
	a9 = ce
	ae = 1048576
	T = ev
	goto v
w:
	ao = 0
	ex = m.G1
	if ex == 2 {
		goto aE
	}
	aC = R
	cg = ao
	ch = ao
	ci = ao
	cj = ao
aF:
	eH = m.G1
	if eH == 2 {
		goto aG
	}
	aD = ao
aH:
	eO = m.G1
	if eO == 0 {
		goto aI
	}
	aq = cg
	ar = ch
	as = ci
	aE = cj
aJ:
	eS = m.G1
	if eS == 0 {
		goto aK
	}
	aF = aC
aL:
	eT = m.G1
	co = 0
	if base.B2i32(eT == co)|base.B2i32(aD == co) != 0 {
		goto aM
	}
	at = aq
aN:
	eW = m.G1
	if eW == 0 {
		goto aO
	}
	af = aF
	cq = at
aP:
	eX = m.G1
	if eX == 0 {
		goto aQ
	}
	aG = cq
aR:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aD == 1) != 0 {
		goto aS
	}
	ag = aG
aT:
	e1 = m.G1
	if e1 == 0 {
		goto aU
	}
	bb = ar
aV:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aD == 2) != 0 {
		goto aW
	}
	bc = af
aX:
	e5 = m.G1
	if e5 == 0 {
		goto aY
	}
aZ:
	ct = ag
a0:
	e7 = m.G1
	if e7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fh = m.G1
	if fh == 1 {
		j = d
		k = W
		l = R
		n = a9
		o = S
		p = X
		q = Y
		r = ae
		s = T
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 0
		goto a
	}
	ah = cu
	goto x
aE:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 20
	eB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aC = eC
	cg = eG
	ch = eD
	ci = eE
	cj = eF
	goto aF
g:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bg
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = aE
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	cu = 0
	goto i
aG:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aD = eN
	goto aH
aI:
	eP = m.G0
	ck = eP - 16
	m.G0 = ck
	cl = aC + 17
	cm = 24
	if uint32(cm) < uint32(cl) {
		goto a2
	}
	ba = cm
a3:
	m.StepsLeft = b - 1
	eQ = Fn5695(m, ba)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = base.B2i32(eQ == 0)
	ar = ba
	as = ck
	aE = eR
	goto aJ
a2:
	ba = cl
	goto a3
aK:
	if aq != 0 {
		af = aC
		cq = aq
		goto aP
	}
	m.StepsLeft = b - 1
	cn = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cn
	aF = cn
	goto aL
aM:
	m.StepsLeft = b - 1
	eU = Fn5541(m, aF, aE, 5, ar)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bd = aF
		be = aq
		bf = ar
		bg = 0
		goto g
	}
	at = eU
	goto aN
aO:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(at+16))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(at+12))) = cp
	ct = at
	goto a0
aQ:
	m.StepsLeft = b - 1
	cr = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cr
	aG = cr
	goto aR
aS:
	m.StepsLeft = b - 1
	eZ = Fn5541(m, aG, aE, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cs = 1
	e0 = m.G1
	if e0 == cs {
		bd = af
		be = aG
		bf = ar
		bg = cs
		goto g
	}
	ag = eZ
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ag+20))) = af
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = 0
	bb = ag + 16
	goto aV
aW:
	aH = 1
	m.StepsLeft = b - 1
	e3 = Fn5743(m, aH, af, aH, aH)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == aH {
		bd = af
		be = ag
		bf = bb
		bg = 2
		goto g
	}
	bc = e3
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(e6)
	goto aZ
a1:
	m.G0 = as + 16
	cu = ct
	goto i
y:
	c = ah
	aQ = S
	aR = ae
	i = 0
	goto f
z:
	fk = m.G1
	if fk == 2 {
		goto a4
	}
	av = ah
	aw = T
a5:
	fr = m.G1
	if fr == 2 {
		goto a6
	}
	bh = 0
a7:
	fy = m.G1
	if aw != 0 {
		goto a8
	}
	cw = 1
a9:
	if cw != 0 {
		goto ba
	}
	aI = av
bb:
	fD = m.G1
	if fD == 0 {
		goto bc
	}
	bj = aw
bd:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(bh == 1) != 0 {
		goto be
	}
	cA = aI
bf:
	fI = m.G1
	if fI == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = 1
	fS = m.G1
	if fS == cF {
		j = d
		k = W
		l = R
		n = ah
		o = S
		p = X
		q = Y
		r = ae
		s = T
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = cF
		goto a
	}
	bl = bk
	goto A
a4:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(cv)))
	fq = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	av = fp
	aw = fq
	goto a5
j:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = cD
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	bk = 0
	goto h
a6:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bh = fx
	goto a7
a8:
	cw = fy
	goto a9
ba:
	fz = m.G1
	cx = 0
	if base.B2i32(fz == cx)|base.B2i32(bh == cx) != 0 {
		goto bh
	}
	bi = av
bi:
	fC = m.G1
	if fC == 0 {
		goto bj
	}
	aI = bi
	goto bb
bh:
	cy = 0
	m.StepsLeft = b - 1
	fA = Fn4536(m, av, cy)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cB = av
		cC = aw
		cD = cy
		goto j
	}
	bi = fA
	goto bi
bj:
	bk = bi
	goto h
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(aw+68)))
	bj = fE & 16777215
	goto bd
be:
	m.StepsLeft = b - 1
	fG = Fn4536(m, aI, bj)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fH = m.G1
	if fH == cz {
		cB = aI
		cC = bj
		cD = cz
		goto j
	}
	cA = fG
	goto bf
bg:
	bk = cA
	goto h
C:
	cG = 0
	fV = m.G1
	if fV == 2 {
		goto bk
	}
	aJ = L
	cI = cG
bl:
	f2 = m.G1
	if f2 != 0 {
		goto bm
	}
	bp = 0
bn:
	f3 = m.G1
	f4 = m.G1
	if f4 == 2 {
		goto bo
	}
	cJ = cG
bp:
	if base.B2i32(f3 == 0)|base.B2i32(cJ == 0) != 0 {
		goto bq
	}
	bq = aJ
br:
	gd = m.G1
	if gd == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gq = m.G1
	if gq == 1 {
		j = d
		k = W
		l = R
		n = L
		o = bm
		p = X
		q = Y
		r = bn
		s = bo
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 2
		goto a
	}
	aK = cM
	goto D
bt:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bp
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	cM = 0
	goto k
bk:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 8
	fZ = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	aJ = f0
	cI = f1
	goto bl
bm:
	bp = cI
	goto bn
bo:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cJ = ga
	goto bp
bq:
	m.StepsLeft = b - 1
	gb = Fn4504(m, aJ)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bt
	}
	bq = gb
	goto br
bs:
	if bq < 0 {
		br = bp
		goto l
	}
	cK = bq & 16777215
	ge = *(*int32)(unsafe.Add(a, _consts[55]))
	if ge <= cK {
		br = 0
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cK<<4)+uint32(_consts[49])))
	br = gf
l:
	cM = br
	goto k
E:
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = bs & 3145728
	if bt != 0 {
		c = L
		aQ = bs
		aR = bt
		i = aK
		goto f
	}
	bu = bs
	bv = bt
	goto F
G:
	aL = 0
	gt = m.G1
	if gt == 2 {
		goto bu
	}
	H = L
	cN = aL
	cO = aL
	bw = aL
bv:
	gC = m.G1
	if gC == 2 {
		goto bw
	}
	bx = aL
bx:
	gJ = m.G1
	if gJ == 0 {
		goto by
	}
	aN = cN
	by = cO
bz:
	gL = m.G1
	if aN != 0 {
		goto bA
	}
	cR = 1
bB:
	bz = 0
	gM = m.G1
	if base.B2i32(gM == bz)|base.B2i32(bx == bz) != 0 {
		goto bC
	}
	cS = bz
bD:
	if cS != 0 {
		goto bE
	}
	bA = by
bF:
	gP = m.G1
	if gP == 0 {
		goto bG
	}
	aO = aN
	bB = bA
	bC = bw
bH:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bx == 1) != 0 {
		goto bI
	}
	bD = aO
bJ:
	gX = m.G1
	if gX == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g8 = m.G1
	if g8 == 1 {
		j = d
		k = W
		l = R
		n = L
		o = bu
		p = X
		q = Y
		r = bv
		s = aK
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 3
		goto a
	}
	c1 = c0
	goto H
bu:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(aM)))
	gz = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	H = gy
	cN = gB
	cO = gz
	bw = gA
	goto bv
n:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = cZ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = H
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cY
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	c0 = 0
	goto m
bw:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bx = gI
	goto bx
by:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	cP = 127
	cQ = int32(uint32(gK)>>22) & cP
	aN = base.B2i32(cQ != cP)
	by = cQ
	goto bz
bA:
	cR = gL
	goto bB
bC:
	cS = cR
	goto bD
bE:
	m.StepsLeft = b - 1
	gN = Fn4504(m, H)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cW = aN
		cX = by
		cY = bw
		cZ = 0
		goto n
	}
	bA = gN
	goto bF
bG:
	cT = H + 16
	m.StepsLeft = b - 1
	gQ = Fn4511(m, bA)
	a = m.M
	b = m.StepsLeft
	gR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gS&32 != 0 {
		goto bL
	}
	cU = cT
bM:
	aO = cU
	bB = gQ
	bC = gR
	goto bH
bL:
	gT = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = gT
	goto bM
bI:
	m.StepsLeft = b - 1
	gV = Fn9431(m, aO, bC, bB)
	a = m.M
	b = m.StepsLeft
	cV = 1
	gW = m.G1
	if gW == cV {
		cW = aO
		cX = bB
		cY = bC
		cZ = cV
		goto n
	}
	bD = gV
	goto bJ
bK:
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gY&-3145729 | bD
	c0 = bD
	goto m
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d+68)))
	ha = base.B2i32(aS == 0)
	if aS == 0 {
		goto bN
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aS)))
	c2 = hb + 40
	hc = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = c2
	c4 = hc
bO:
	c5 = c3
	c6 = aS
	B = c4
	A = c + 16
	C = c + 12
	goto J
bN:
	c3 = ha
	c4 = 1
	goto bO
L:
	aT = 0
	he = m.G1
	if he == 2 {
		goto bP
	}
	D = c
	c7 = aT
	c8 = aT
bQ:
	hm = m.G1
	if hm == 2 {
		goto bR
	}
	c9 = aT
bS:
	ht = m.G1
	if ht == 0 {
		goto bT
	}
	aU = c7
	bI = c8
	db = aT
bU:
	hu = m.G1
	if hu == 0 {
		goto bV
	}
	bJ = aU
	aV = bI
bW:
	hv = m.G1
	if aV != 0 {
		goto bX
	}
	de = 1
bY:
	bK = 0
	hw = m.G1
	if base.B2i32(hw == bK)|base.B2i32(c9 == bK) != 0 {
		goto bZ
	}
	df = bK
b0:
	if df != 0 {
		goto b1
	}
	bL = bJ
b2:
	hz = m.G1
	if hz == 0 {
		goto b3
	}
	dg = bL
	dh = aV
b4:
	ak = dg
	bM = dh
b5:
	hD = m.G1
	if hD == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hR = m.G1
	if hR == 1 {
		j = d
		k = N
		l = O
		n = c
		o = bE
		p = bF
		q = bG
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 4
		goto a
	}
	bP = ax
	goto M
bP:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bH)))
	hk = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	D = hj
	c7 = hk
	c8 = hl
	goto bQ
b7:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = D
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = aV
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	ax = 0
	goto b
bR:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	c9 = hs
	goto bS
bT:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = da
	bI = -17
	db = base.B2i32(uint32(da&532676608) < 12582912)
	goto bU
bV:
	if db != 0 {
		ak = aU
		bM = bI
		goto b5
	}
	dc = 127
	dd = int32(uint32(aU)>>22) & dc
	bJ = dd
	aV = base.B2i32(dd != dc)
	goto bW
bX:
	de = hv
	goto bY
bZ:
	df = de
	goto b0
b1:
	m.StepsLeft = b - 1
	hx = Fn4504(m, D)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto b7
	}
	bL = hx
	goto b2
b3:
	m.StepsLeft = b - 1
	hA = Fn4511(m, bL)
	a = m.M
	b = m.StepsLeft
	hB = *(*int32)(unsafe.Add(a, uint32(hA+12)))
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	dg = hC
	dh = -16 - hB
	goto b4
b6:
	if ak&8192 == 0 {
		goto b8
	}
	if ak&1073745920 != 0 {
		goto b9
	}
	hH = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ax = hH
	goto b
b8:
	if D == 0 {
		goto d
	}
	if D&3 != 0 {
		goto d
	}
	if ak&31 != 26 {
		goto d
	}
	if ak&118810 == 53274 {
		goto d
	}
	if ak&131072 != 0 {
		goto ca
	}
	di = 1610612736
cb:
	bN = di
cc:
	dj = 66584576
	if bN&dj != dj {
		goto cd
	}
	m.StepsLeft = b - 1
	hF = Fn5537(m, D)
	a = m.M
	b = m.StepsLeft
	ax = hF + bM
	goto b
d:
	hE = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bN = hE
	goto cc
ca:
	di = 1879048193
	goto cb
cd:
	ax = bM + (int32(uint32(bN)>>17)&508 + 12)
	goto b
b9:
	hG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ax = hG
	goto b
N:
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	dl = O + B
	U = dl
	E = dk
	aW = base.B2i32(uint32(dl) <= uint32(bP-dk))
	goto O
P:
	if aW != 0 {
		dn = aW
		goto T
	}
	dm = base.B2i32(U+E < 0)
	if U+E < 0 {
		b1 = N
		b2 = O
		b3 = U
		b4 = E
		b5 = dm
		b6 = G
		b7 = ai
		b8 = aj
		goto au
	}
	bQ = dm
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9510(m, c, U)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		j = d
		k = N
		l = O
		n = c
		o = U
		p = E
		q = bQ
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 5
		goto a
	}
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hX = base.B2i32(do&32 == 0)
	if do&32 == 0 {
		goto ce
	}
	hY = *(*int32)(unsafe.Add(a, uint32(A)))
	dp = hY
cf:
	ay = dp
	bR = hX
	goto V
ce:
	dp = A
	goto cf
W:
	aX = 0
	h0 = m.G1
	if h0 == 2 {
		goto cg
	}
	F = c
	dq = aX
	dr = aX
ch:
	h8 = m.G1
	if h8 == 2 {
		goto ci
	}
	ds = aX
cj:
	ig = m.G1
	if ig == 0 {
		goto ck
	}
	aY = dq
	bT = dr
	du = aX
cl:
	ih = m.G1
	if ih == 0 {
		goto cm
	}
	bU = aY
	aZ = bT
cn:
	ii = m.G1
	if aZ != 0 {
		goto co
	}
	dx = 1
cp:
	bV = 0
	ij = m.G1
	if base.B2i32(ij == bV)|base.B2i32(ds == bV) != 0 {
		goto cq
	}
	dy = bV
cr:
	if dy != 0 {
		goto cs
	}
	bW = bU
ct:
	im = m.G1
	if im == 0 {
		goto cu
	}
	dz = bW
	dA = aZ
cv:
	al = dz
	bX = dA
cw:
	iq = m.G1
	if iq == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iE = m.G1
	if iE == 1 {
		j = d
		k = N
		l = O
		n = c
		o = ay
		p = E
		q = bR
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 6
		goto a
	}
	I = az
	goto X
cg:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	F = h5
	dq = h6
	dr = h7
	goto ch
cy:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = F
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aZ
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 12
	az = 0
	goto c
ci:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ds = ie
	goto cj
ck:
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	aY = dt
	bT = -17
	du = base.B2i32(uint32(dt&532676608) < 12582912)
	goto cl
cm:
	if du != 0 {
		al = aY
		bX = bT
		goto cw
	}
	dv = 127
	dw = int32(uint32(aY)>>22) & dv
	bU = dw
	aZ = base.B2i32(dw != dv)
	goto cn
co:
	dx = ii
	goto cp
cq:
	dy = dx
	goto cr
cs:
	m.StepsLeft = b - 1
	ik = Fn4504(m, F)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		goto cy
	}
	bW = ik
	goto ct
cu:
	m.StepsLeft = b - 1
	in = Fn4511(m, bW)
	a = m.M
	b = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(in+12)))
	ip = *(*int32)(unsafe.Add(a, uint32(F)))
	dz = ip
	dA = -16 - io
	goto cv
cx:
	if al&8192 == 0 {
		goto cz
	}
	if al&1073745920 != 0 {
		goto cA
	}
	iu = *(*int32)(unsafe.Add(a, uint32(F+20)))
	az = iu
	goto c
cz:
	if F == 0 {
		goto e
	}
	if F&3 != 0 {
		goto e
	}
	if al&31 != 26 {
		goto e
	}
	if al&118810 == 53274 {
		goto e
	}
	if al&131072 != 0 {
		goto cB
	}
	dB = 1610612736
cC:
	bY = dB
cD:
	dC = 66584576
	if bY&dC != dC {
		goto cE
	}
	m.StepsLeft = b - 1
	is = Fn5537(m, F)
	a = m.M
	b = m.StepsLeft
	az = is + bX
	goto c
e:
	ir = *(*int32)(unsafe.Add(a, uint32(F+8)))
	bY = ir
	goto cD
cB:
	dB = 1879048193
	goto cC
cE:
	az = bX + (int32(uint32(bY)>>17)&508 + 12)
	goto c
cA:
	it = *(*int32)(unsafe.Add(a, uint32(F+12)))
	az = it
	goto c
Y:
	dD = ay + E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dD
	a0 = h + 8
	J = N + O
	a1 = ay + I
	P = dD
	K = h + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	iH = Fn10397(m, d, K, J, a0, a1, a6)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		j = d
		k = a0
		l = J
		n = c
		o = a1
		p = E
		q = P
		r = G
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 7
		goto a
	}
	Q = iH
	goto ab
ac:
	dE = 1
	a2 = base.B2i32(uint32(dE) < uint32(base.I32_rotl(G, int32(12))-dE))
	goto ad
ae:
	if a2 != 0 {
		dK = a2
		am = G
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	iL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = iL
	a4 = h + 4
	goto af
ag:
	m.StepsLeft = b - 1
	iN = Fn9429(m, P, a3, i, a4)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		j = d
		k = a3
		l = J
		n = c
		o = Q
		p = E
		q = P
		r = a4
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 8
		goto a
	}
	dF = iN
	goto ah
ai:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = dG | iQ&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	dI = dH
	dJ = dG
	goto aj
al:
	iS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = iT
	aA = iS + (E - P)
	goto am
an:
	m.StepsLeft = b - 1
	Fn9453(m, c, aA)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		j = d
		k = V
		l = J
		n = c
		o = Q
		p = aA
		q = P
		r = am
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 9
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	iX = Fn10409(m, d)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = d
		k = V
		l = J
		n = c
		o = Q
		p = aA
		q = P
		r = am
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 10
		goto a
	}
	an = iX
	goto aq
ar:
	b0 = base.B2i32(an != 2)
	if an != 2 {
		dQ = d
		dR = V
		dS = J
		dT = Q
		b9 = an
		dU = b0
		dV = am
		dW = I
		dX = K
		goto aA
	}
	dL = J - V
	dM = base.B2i32(Q == 2)
	if Q == 2 {
		N = V
		O = dL
		bE = dM
		bF = an
		bG = b0
		G = am
		ai = I
		aj = K
		goto K
	}
	dN = dL
	dO = dM
	dP = b0
	goto as
at:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
av:
	i2 = *(*int32)(unsafe.Add(a, _consts[19]))
	a5 = i2
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4979(m, a5, 25249423, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		j = a5
		k = b1
		l = b2
		n = c
		o = b3
		p = b4
		q = b5
		r = b6
		s = i
		t = B
		u = b7
		v = A
		w = C
		x = b8
		y = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	i7 = m.G1
	if i7 == 2 {
		goto cF
	}
	ca = b9
cG:
	je = m.G1
	jf = m.G1
	if jf == 2 {
		goto cH
	}
	dY = 0
cI:
	if base.B2i32(je == 0)|base.B2i32(dY == 0) != 0 {
		goto cJ
	}
cK:
	jn = m.G1
	if jn == 0 {
		goto cL
	}
cM:
	jy = m.G1
	if jy == 1 {
		j = dQ
		k = dR
		l = dS
		n = c
		o = dT
		p = b9
		q = dU
		r = dV
		s = i
		t = B
		u = dW
		v = A
		w = C
		x = dX
		y = 12
		goto a
	}
	goto aC
cF:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	ca = jd
	goto cG
cN:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dZ
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ca
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + dZ
	goto cM
cH:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	dY = jl
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5174(m, ca, 6, 10)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cN
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10710(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ct, cu, cv, cw, cx, y, cy, cz, cA, cB, a8, P, s, o, cC int32
	var cD, cE, cF, cG, cH, cI, d, cJ, cK, t, cL, a9, cM, cN, z, cO int32
	var cP, ba, cQ, c, cR, bb, cS, cT, cU, cV, cW, Q, cX, cY, cZ, A int32
	var R, bc, c0, c1, c2, c3, c4, c5, c6, bd, c7, c8, S, c9, be, da int32
	var db, bf, dc, dd, de, df, dg, dh, di, T, dj, dk, dl, bg, dm, v int32
	var dn, do, dp, e, dq, bh, dr, ds, dt, du, dv, U, dw, dx, dy, B int32
	var V, bi, dz, dA, dB, dC, dD, dE, dF, bj, dG, dH, W, dI, bk, dJ int32
	var dK, bl, dL, dM, dN, dO, dP, dQ, dR, X, dS, dT, dU, bm, dV, p int32
	var dW, dX, dY, k, dZ, bn, d0, d1, d2, d3, d4, Y, d5, d6, d7, Z int32
	var aa, bo, d8, d9, ea, eb, ec, ed, ee, bp, ef, eg, ab, eh, bq, ei int32
	var ej, ek, el, em, en, eo, ac, ep, eq, er, es, et, eu, ev, br, ew int32
	var ex, ey, ez, eA, ad, eB, eC, eD, C, ae, bs, eE, eF, eG, eH, eI int32
	var eJ, eK, bt, eL, eM, af, eN, bu, eO, eP, bv, eQ, eR, eS, eT, eU int32
	var eV, eW, ag, eX, eY, eZ, bw, e0, D, e1, e2, e3, q, e4, bx, e5 int32
	var e6, e7, e8, e9, ah, fa, fb, fc, ai, aj, by, fd, fe, ff, fg, fh int32
	var fi, fj, bz, fk, fl, ak, fm, bA, fn, fo, fp, fq, fr, fs, ft, al int32
	var fu, fv, fw, fx, fy, fz, fA, bB, fB, fC, fD, fE, fF, am, fG, fH int32
	var fI, E, an, bC, fJ, fK, fL, fM, fN, fO, fP, bD, fQ, fR, ao, fS int32
	var bE, fT, fU, bF, fV, fW, fX, fY, fZ, f0, f1, ap, f2, f3, f4, bG int32
	var f5, F, f6, f7, f8, n, f9, bH, ga, gb, gc, gd, ge, aq, gf, gg int32
	var gh, ar, as, bI, gi, gj, gk, gl, gm, gn, gp, bJ, gq, gr, at, gs int32
	var bK, gt, gu, gv, gw, gx, gy, gz, au, gA, gB, gC, gD, gE, gF, gG int32
	var bL, gH, gI, gJ, gK, gL, av, gM, gN, gO, aw, ax, bM, gP, gQ, gR int32
	var gS, gT, gU, gV, bN, gW, gX, ay, gY, bO, gZ, g0, g1, g2, g3, g4 int32
	var g5, az, g6, g7, g8, g9, ha, bP, hb, hc, bQ, hd, he, hf, hg, hh int32
	var aA, hi, hj, hk, G, aB, bR, hl, hm, hn, ho, hp, hq, hr, bS, hs int32
	var ht, aC, hu, bT, hv, hw, bU, hx, hy, hz, hA, hB, hC, hD, aD, hE int32
	var hF, hG, bV, hH, H, hI, hJ, hK, r, hL, bW, hM, hN, hO, hP, hQ int32
	var aE, hR, hS, hT, aF, aG, bX, hU, hV, hW, hX, hY, hZ, h0, bY, h1 int32
	var h2, aH, h3, bZ, h4, h5, h6, h7, h8, h9, ia, aI, ib, ic, id, ie int32
	var ig, ih, ii, b0, ij, ik, il, im, in, aJ, io, ip, iq, I, aK, b1 int32
	var ir, is, it, iu, iv, iw, ix, b2, iy, iz, aL, iA, b3, iB, iC, b4 int32
	var iD, iE, iF, iG, iH, iI, iJ, aM, iK, iL, iM, b5, iN, J, iO, iP int32
	var iQ, l, iR, b6, iS, iT, iU, iV, iW, aN, iX, iY, iZ, aO, aP, b7 int32
	var i0, i1, i2, i3, i4, i5, i6, b8, i7, i8, aQ, i9, b9, ja, jb, jc int32
	var jd, je, jf, jg, aR, jh, ji, jj, jk, jl, jm, jn, ca, jo, jp, jq int32
	var jr, js, aS, jt, ju, jv, aT, aU, cb, jw, jx, jy, jz, jA, jB, jC int32
	var cc, jD, jE, aV, jF, cd, jG, jH, jI, jJ, jK, jL, jM, aW, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, K, j1, j2, j3 int32
	var j4, j5, j6, j7, aX, j8, ce, j9, ka, w, kb, cf, kc, cg, kd, ch int32
	var ci, ke, kf, kg, kh, ki, cj, kj, kk, kl, km, kn, ko, kp, ck, kq int32
	var kr, ks, kt, ku, aY, kv, kw, kx, aZ, a0, cl, ky, kz, kA, kB, kC int32
	var kD, kE, cm, kF, kG, a1, kH, cn, kI, kJ, kK, kL, kM, kN, kO, a2 int32
	var kP, kQ, kR, kS, kT, kU, kV, co, kW, kX, kY, kZ, k0, cp, k1, k2 int32
	var x, a3, k3, k4, k5, k6, k7, k8, k9, L, la, cq, lb, lc, N, ld int32
	var le, cr, lf, a4, lg, lh, a5, a6, a7, li, lj, lk, ll, lm, ln, cs int32
	var lo, lp, lq, lr, f, g, h, i, j, ls, lt, lu, lv, lw, lx, O int32
	var ly, lz, lA int32
	u = 0
	ct = m.G1
	if ct == 2 {
		goto t
	}
	a8 = u
	P = u
	s = u
	o = u
u:
	cC = m.G1
	if cC == 2 {
		goto v
	}
	d = u
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	t = a8
y:
	cL = m.G1
	a9 = 0
	if base.B2i32(cL == a9)|base.B2i32(d == a9) != 0 {
		goto z
	}
	z = P
A:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	c = z
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	v = t
E:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	e = s
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	p = v
I:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
	k = o
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
M:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
O:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 8) != 0 {
		goto P
	}
	D = p
Q:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 9) != 0 {
		goto R
	}
	q = D
S:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 10) != 0 {
		goto T
	}
U:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 11) != 0 {
		goto V
	}
W:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 12) != 0 {
		goto X
	}
	F = q
Y:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 13) != 0 {
		goto Z
	}
	n = F
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 14) != 0 {
		goto ab
	}
ac:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 15) != 0 {
		goto ad
	}
ae:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 16) != 0 {
		goto af
	}
ag:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 17) != 0 {
		goto ah
	}
ai:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 18) != 0 {
		goto aj
	}
	H = n
ak:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 19) != 0 {
		goto al
	}
	r = H
am:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 20) != 0 {
		goto an
	}
ao:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(d == 21) != 0 {
		goto ap
	}
aq:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(d == 22) != 0 {
		goto ar
	}
	J = r
as:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 23) != 0 {
		goto at
	}
	l = J
au:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 24) != 0 {
		goto av
	}
aw:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 25) != 0 {
		goto ax
	}
ay:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 26) != 0 {
		goto az
	}
aA:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(d == 27) != 0 {
		goto aB
	}
aC:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 28) != 0 {
		goto aD
	}
aE:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 29) != 0 {
		goto aF
	}
aG:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(d == 30) != 0 {
		goto aH
	}
aI:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 31) != 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b
	return
t:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a8 = cy
	P = cB
	s = cz
	o = cA
	goto u
a:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = j
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 16
	m.StepsLeft = b
	return
v:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	d = cI
	goto w
x:
	cK = *(*int32)(unsafe.Add(a, _consts[87]))
	t = cK
	goto y
z:
	m.StepsLeft = b - 1
	cM = Fn9884(m, 25169689, 4)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		f = t
		g = P
		h = s
		i = o
		j = 0
		goto a
	}
	z = cM
	goto A
B:
	m.StepsLeft = b - 1
	cP = Fn4339(m, t, z)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cQ = m.G1
	if cQ == ba {
		f = t
		g = z
		h = s
		i = o
		j = ba
		goto a
	}
	c = cP
	goto C
D:
	bb = 0
	cS = m.G1
	if cS == 2 {
		goto aL
	}
	A = 27869108
	R = 5
	bc = bb
aM:
	c0 = m.G1
	if c0 == 2 {
		goto aN
	}
	bd = bb
aO:
	c7 = m.G1
	if c7 == 0 {
		goto aP
	}
	S = bc
aQ:
	c9 = m.G1
	be = 0
	if base.B2i32(c9 == be)|base.B2i32(bd == be) != 0 {
		goto aR
	}
	bf = A
aS:
	dc = m.G1
	if dc == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dm = m.G1
	if dm == 1 {
		f = t
		g = c
		h = s
		i = o
		j = 2
		goto a
	}
	v = bg
	goto E
aL:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	A = cX
	R = cY
	bc = cZ
	goto aM
aU:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(T))) = A
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	bg = 0
	goto d
aN:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bd = c6
	goto aO
aP:
	c8 = *(*int32)(unsafe.Add(a, _consts[11]))
	S = c8
	goto aQ
aR:
	m.StepsLeft = b - 1
	da = Fn9443(m, S, A, R, 2)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aU
	}
	bf = da
	goto aS
aT:
	bg = bf
	goto d
F:
	m.StepsLeft = b - 1
	do = Fn7541(m, v)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = v
		g = c
		h = s
		i = o
		j = 3
		goto a
	}
	e = do
	goto G
H:
	bh = 0
	dr = m.G1
	if dr == 2 {
		goto aV
	}
	B = 27869314
	V = 4
	bi = bh
aW:
	dz = m.G1
	if dz == 2 {
		goto aX
	}
	bj = bh
aY:
	dG = m.G1
	if dG == 0 {
		goto aZ
	}
	W = bi
a0:
	dI = m.G1
	bk = 0
	if base.B2i32(dI == bk)|base.B2i32(bj == bk) != 0 {
		goto a1
	}
	bl = B
a2:
	dL = m.G1
	if dL == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dV = m.G1
	if dV == 1 {
		f = v
		g = c
		h = e
		i = o
		j = 4
		goto a
	}
	p = bm
	goto I
aV:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	B = dw
	V = dx
	bi = dy
	goto aW
a4:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	bm = 0
	goto e
aX:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bj = dF
	goto aY
aZ:
	dH = *(*int32)(unsafe.Add(a, _consts[11]))
	W = dH
	goto a0
a1:
	m.StepsLeft = b - 1
	dJ = Fn9443(m, W, B, V, 2)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto a4
	}
	bl = dJ
	goto a2
a3:
	bm = bl
	goto e
J:
	m.StepsLeft = b - 1
	dX = Fn7541(m, p)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = p
		g = c
		h = e
		i = o
		j = 5
		goto a
	}
	k = dX
	goto K
L:
	bn = 0
	d0 = m.G1
	if d0 == 2 {
		goto a5
	}
	Z = 25313792
	aa = e
	bo = bn
a6:
	d8 = m.G1
	if d8 == 2 {
		goto a7
	}
	bp = bn
a8:
	ef = m.G1
	if ef == 0 {
		goto a9
	}
	ab = bo
ba:
	eh = m.G1
	bq = 0
	if base.B2i32(eh == bq)|base.B2i32(bp == bq) != 0 {
		goto bb
	}
f:
	es = m.G1
	if es == 1 {
		f = p
		g = c
		h = e
		i = k
		j = 6
		goto a
	}
	goto M
a5:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = d5
	aa = d6
	bo = d7
	goto a6
bc:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto f
a7:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bp = ee
	goto a8
a9:
	eg = *(*int32)(unsafe.Add(a, _consts[87]))
	ab = eg
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn10674(m, ab, Z, aa)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bc
	}
	goto f
N:
	m.StepsLeft = b - 1
	Fn10674(m, c, 25313797, e)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		f = p
		g = c
		h = e
		i = k
		j = 7
		goto a
	}
	goto O
P:
	br = 0
	ew = m.G1
	if ew == 2 {
		goto bd
	}
	C = 27869161
	ae = 10
	bs = br
be:
	eE = m.G1
	if eE == 2 {
		goto bf
	}
	bt = br
bg:
	eL = m.G1
	if eL == 0 {
		goto bh
	}
	af = bs
bi:
	eN = m.G1
	bu = 0
	if base.B2i32(eN == bu)|base.B2i32(bt == bu) != 0 {
		goto bj
	}
	bv = C
bk:
	eQ = m.G1
	if eQ == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e0 = m.G1
	if e0 == 1 {
		f = p
		g = c
		h = e
		i = k
		j = 8
		goto a
	}
	D = bw
	goto Q
bd:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	eC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	C = eB
	ae = eC
	bs = eD
	goto be
bm:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	bw = 0
	goto g
bf:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bt = eK
	goto bg
bh:
	eM = *(*int32)(unsafe.Add(a, _consts[11]))
	af = eM
	goto bi
bj:
	m.StepsLeft = b - 1
	eO = Fn9443(m, af, C, ae, 2)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bm
	}
	bv = eO
	goto bk
bl:
	bw = bv
	goto g
R:
	m.StepsLeft = b - 1
	e2 = Fn7541(m, D)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = D
		g = c
		h = e
		i = k
		j = 9
		goto a
	}
	q = e2
	goto S
T:
	bx = 0
	e5 = m.G1
	if e5 == 2 {
		goto bn
	}
	ai = 25319220
	aj = q
	by = bx
bo:
	fd = m.G1
	if fd == 2 {
		goto bp
	}
	bz = bx
bq:
	fk = m.G1
	if fk == 0 {
		goto br
	}
	ak = by
bs:
	fm = m.G1
	bA = 0
	if base.B2i32(fm == bA)|base.B2i32(bz == bA) != 0 {
		goto bt
	}
h:
	fx = m.G1
	if fx == 1 {
		f = q
		g = c
		h = e
		i = k
		j = 10
		goto a
	}
	goto U
bn:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 12
	e9 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(ah)))
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = fa
	aj = fb
	by = fc
	goto bo
bu:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 12
	goto h
bp:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bz = fj
	goto bq
br:
	fl = *(*int32)(unsafe.Add(a, _consts[87]))
	ak = fl
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn10674(m, ak, ai, aj)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bu
	}
	goto h
V:
	m.StepsLeft = b - 1
	Fn10674(m, c, 25319225, q)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = q
		g = c
		h = e
		i = k
		j = 11
		goto a
	}
	goto W
X:
	bB = 0
	fB = m.G1
	if fB == 2 {
		goto bv
	}
	E = 27869172
	an = 11
	bC = bB
bw:
	fJ = m.G1
	if fJ == 2 {
		goto bx
	}
	bD = bB
by:
	fQ = m.G1
	if fQ == 0 {
		goto bz
	}
	ao = bC
bA:
	fS = m.G1
	bE = 0
	if base.B2i32(fS == bE)|base.B2i32(bD == bE) != 0 {
		goto bB
	}
	bF = E
bC:
	fV = m.G1
	if fV == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f5 = m.G1
	if f5 == 1 {
		f = q
		g = c
		h = e
		i = k
		j = 12
		goto a
	}
	F = bG
	goto Y
bv:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 12
	fF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(am)))
	fH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	E = fG
	an = fH
	bC = fI
	goto bw
bE:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = E
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	bG = 0
	goto i
bx:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bD = fP
	goto by
bz:
	fR = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = fR
	goto bA
bB:
	m.StepsLeft = b - 1
	fT = Fn9443(m, ao, E, an, 2)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bE
	}
	bF = fT
	goto bC
bD:
	bG = bF
	goto i
Z:
	m.StepsLeft = b - 1
	f7 = Fn7541(m, F)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = F
		g = c
		h = e
		i = k
		j = 13
		goto a
	}
	n = f7
	goto aa
ab:
	bH = 0
	ga = m.G1
	if ga == 2 {
		goto bF
	}
	ar = 25315217
	as = n
	bI = bH
bG:
	gi = m.G1
	if gi == 2 {
		goto bH
	}
	bJ = bH
bI:
	gq = m.G1
	if gq == 0 {
		goto bJ
	}
	at = bI
bK:
	gs = m.G1
	bK = 0
	if base.B2i32(gs == bK)|base.B2i32(bJ == bK) != 0 {
		goto bL
	}
j:
	gD = m.G1
	if gD == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 14
		goto a
	}
	goto ac
bF:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 12
	ge = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(aq)))
	gg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = gf
	as = gg
	bI = gh
	goto bG
bM:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	goto j
bH:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	bJ = gp
	goto bI
bJ:
	gr = *(*int32)(unsafe.Add(a, _consts[87]))
	at = gr
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn10674(m, at, ar, as)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bM
	}
	goto j
ad:
	m.StepsLeft = b - 1
	Fn10674(m, c, 25315222, n)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 15
		goto a
	}
	goto ae
af:
	bL = 0
	gH = m.G1
	if gH == 2 {
		goto bN
	}
	aw = 25315898
	ax = 1
	bM = bL
bO:
	gP = m.G1
	if gP == 2 {
		goto bP
	}
	bN = bL
bQ:
	gW = m.G1
	if gW == 0 {
		goto bR
	}
	ay = bM
bS:
	gY = m.G1
	bO = 0
	if base.B2i32(gY == bO)|base.B2i32(bN == bO) != 0 {
		goto bT
	}
k:
	g9 = m.G1
	if g9 == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 16
		goto a
	}
	goto ag
bN:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(av)))
	gN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = gM
	ax = gN
	bM = gO
	goto bO
bU:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = 0
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	goto k
bP:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bN = gV
	goto bQ
bR:
	gX = *(*int32)(unsafe.Add(a, _consts[87]))
	ay = gX
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn10674(m, ay, aw, ax)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bU
	}
	goto k
ah:
	bP = 1
	m.StepsLeft = b - 1
	Fn10674(m, c, 25315903, bP)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == bP {
		f = n
		g = c
		h = e
		i = k
		j = 17
		goto a
	}
	goto ai
aj:
	bQ = 0
	hd = m.G1
	if hd == 2 {
		goto bV
	}
	G = 27869120
	aB = 40
	bR = bQ
bW:
	hl = m.G1
	if hl == 2 {
		goto bX
	}
	bS = bQ
bY:
	hs = m.G1
	if hs == 0 {
		goto bZ
	}
	aC = bR
b0:
	hu = m.G1
	bT = 0
	if base.B2i32(hu == bT)|base.B2i32(bS == bT) != 0 {
		goto b1
	}
	bU = G
b2:
	hx = m.G1
	if hx == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hH = m.G1
	if hH == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 18
		goto a
	}
	H = bV
	goto ak
bV:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	hj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	G = hi
	aB = hj
	bR = hk
	goto bW
b4:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	bV = 0
	goto l
bX:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bS = hr
	goto bY
bZ:
	ht = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = ht
	goto b0
b1:
	m.StepsLeft = b - 1
	hv = Fn9443(m, aC, G, aB, 2)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto b4
	}
	bU = hv
	goto b2
b3:
	bV = bU
	goto l
al:
	m.StepsLeft = b - 1
	hJ = Fn7541(m, H)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		f = H
		g = c
		h = e
		i = k
		j = 19
		goto a
	}
	r = hJ
	goto am
an:
	bW = 0
	hM = m.G1
	if hM == 2 {
		goto b5
	}
	aF = 25314038
	aG = r
	bX = bW
b6:
	hU = m.G1
	if hU == 2 {
		goto b7
	}
	bY = bW
b8:
	h1 = m.G1
	if h1 == 0 {
		goto b9
	}
	aH = bX
ca:
	h3 = m.G1
	bZ = 0
	if base.B2i32(h3 == bZ)|base.B2i32(bY == bZ) != 0 {
		goto cb
	}
m:
	ie = m.G1
	if ie == 1 {
		f = r
		g = c
		h = e
		i = k
		j = 20
		goto a
	}
	goto ao
b5:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 12
	hQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(aE)))
	hS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = hR
	aG = hS
	bX = hT
	goto b6
cc:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto m
b7:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bY = h0
	goto b8
b9:
	h2 = *(*int32)(unsafe.Add(a, _consts[87]))
	aH = h2
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn10674(m, aH, aF, aG)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto cc
	}
	goto m
ap:
	m.StepsLeft = b - 1
	Fn10674(m, c, 25314043, r)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = r
		g = c
		h = e
		i = k
		j = 21
		goto a
	}
	goto aq
ar:
	b0 = 0
	ij = m.G1
	if ij == 2 {
		goto cd
	}
	I = 27869264
	aK = 49
	b1 = b0
ce:
	ir = m.G1
	if ir == 2 {
		goto cf
	}
	b2 = b0
cg:
	iy = m.G1
	if iy == 0 {
		goto ch
	}
	aL = b1
ci:
	iA = m.G1
	b3 = 0
	if base.B2i32(iA == b3)|base.B2i32(b2 == b3) != 0 {
		goto cj
	}
	b4 = I
ck:
	iD = m.G1
	if iD == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iN = m.G1
	if iN == 1 {
		f = r
		g = c
		h = e
		i = k
		j = 22
		goto a
	}
	J = b5
	goto as
cd:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 12
	in = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ip = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	I = io
	aK = ip
	b1 = iq
	goto ce
cm:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 12
	b5 = 0
	goto n
cf:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	b2 = ix
	goto cg
ch:
	iz = *(*int32)(unsafe.Add(a, _consts[11]))
	aL = iz
	goto ci
cj:
	m.StepsLeft = b - 1
	iB = Fn9443(m, aL, I, aK, 2)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cm
	}
	b4 = iB
	goto ck
cl:
	b5 = b4
	goto n
at:
	m.StepsLeft = b - 1
	iP = Fn7541(m, J)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		f = J
		g = c
		h = e
		i = k
		j = 23
		goto a
	}
	l = iP
	goto au
av:
	b6 = 0
	iS = m.G1
	if iS == 2 {
		goto cn
	}
	aO = 25306943
	aP = l
	b7 = b6
co:
	i0 = m.G1
	if i0 == 2 {
		goto cp
	}
	b8 = b6
cq:
	i7 = m.G1
	if i7 == 0 {
		goto cr
	}
	aQ = b7
cs:
	i9 = m.G1
	b9 = 0
	if base.B2i32(i9 == b9)|base.B2i32(b8 == b9) != 0 {
		goto ct
	}
o:
	jk = m.G1
	if jk == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 24
		goto a
	}
	goto aw
cn:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 12
	iW = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(aN)))
	iY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aO = iX
	aP = iY
	b7 = iZ
	goto co
cu:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 12
	goto o
cp:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	b8 = i6
	goto cq
cr:
	i8 = *(*int32)(unsafe.Add(a, _consts[87]))
	aQ = i8
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn10674(m, aQ, aO, aP)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cu
	}
	goto o
ax:
	m.StepsLeft = b - 1
	Fn10674(m, c, 25306948, l)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 25
		goto a
	}
	goto ay
az:
	ca = 0
	jo = m.G1
	if jo == 2 {
		goto cv
	}
	aT = 25319828
	aU = k
	cb = ca
cw:
	jw = m.G1
	if jw == 2 {
		goto cx
	}
	cc = ca
cy:
	jD = m.G1
	if jD == 0 {
		goto cz
	}
	aV = cb
cA:
	jF = m.G1
	cd = 0
	if base.B2i32(jF == cd)|base.B2i32(cc == cd) != 0 {
		goto cB
	}
p:
	jQ = m.G1
	if jQ == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 26
		goto a
	}
	goto aA
cv:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 12
	js = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aS)))
	ju = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = jt
	aU = ju
	cb = jv
	goto cw
cC:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = 0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 12
	goto p
cx:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	cc = jC
	goto cy
cz:
	jE = *(*int32)(unsafe.Add(a, _consts[87]))
	aV = jE
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn10674(m, aV, aT, aU)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto cC
	}
	goto p
aB:
	m.StepsLeft = b - 1
	Fn10674(m, c, 25319833, k)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 27
		goto a
	}
	goto aC
aD:
	jU = m.G1
	if jU == 2 {
		goto cD
	}
	K = k
cE:
	j1 = m.G1
	if j1 == 2 {
		goto cF
	}
	aX = 0
cG:
	j8 = m.G1
	ce = 0
	if base.B2i32(j8 == ce)|base.B2i32(aX == ce) != 0 {
		goto cH
	}
	w = K
cI:
	kb = m.G1
	if kb == 0 {
		goto cJ
	}
cK:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aX == 1) != 0 {
		goto cL
	}
q:
	ko = m.G1
	if ko == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 28
		goto a
	}
	goto aE
cD:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	K = j0
	goto cE
r:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = ci
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + cj
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = ch
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + cj
	goto q
cF:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	aX = j7
	goto cG
cH:
	m.StepsLeft = b - 1
	j9 = Fn9465(m, K)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		ch = K
		ci = 0
		goto r
	}
	w = j9
	goto cI
cJ:
	cf = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cf+556))) = w
	*(*int32)(unsafe.Add(a, uint32(cf+552))) = w
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn11131(m, w)
	a = m.M
	b = m.StepsLeft
	cg = 1
	kd = m.G1
	if kd == cg {
		ch = w
		ci = cg
		goto r
	}
	goto q
aF:
	ck = 0
	kq = m.G1
	if kq == 2 {
		goto cM
	}
	aZ = 25313877
	a0 = e
	cl = ck
cN:
	ky = m.G1
	if ky == 2 {
		goto cO
	}
	cm = ck
cP:
	kF = m.G1
	if kF == 0 {
		goto cQ
	}
	a1 = cl
cR:
	kH = m.G1
	cn = 0
	if base.B2i32(kH == cn)|base.B2i32(cm == cn) != 0 {
		goto cS
	}
s:
	kS = m.G1
	if kS == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 29
		goto a
	}
	goto aG
cM:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 12
	ku = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = *(*int32)(unsafe.Add(a, uint32(aY)))
	kw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = kv
	a0 = kw
	cl = kx
	goto cN
cT:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 12
	goto s
cO:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	cm = kE
	goto cP
cQ:
	kG = *(*int32)(unsafe.Add(a, _consts[87]))
	a1 = kG
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn10674(m, a1, aZ, a0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		goto cT
	}
	goto s
aH:
	m.StepsLeft = b - 1
	Fn10674(m, c, 25313882, e)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 30
		goto a
	}
	goto aI
aJ:
	co = 0
	kW = m.G1
	if kW == 2 {
		goto cU
	}
	x = 25299183
	a3 = co
cV:
	k3 = m.G1
	if k3 == 2 {
		goto cW
	}
	L = co
cX:
	la = m.G1
	cq = 0
	if base.B2i32(la == cq)|base.B2i32(L == cq) != 0 {
		goto cY
	}
	N = a3
cZ:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(L == 1) != 0 {
		goto c0
	}
	a4 = x
c1:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(L == 2) != 0 {
		goto c2
	}
b:
	lr = m.G1
	if lr == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 31
		goto a
	}
	goto aK
cU:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 8
	k0 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	k2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	x = k1
	a3 = k2
	goto cV
c:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = a7
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = a5
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = a6
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 8
	goto b
cW:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	L = k9
	goto cX
cY:
	m.StepsLeft = b - 1
	lb = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		a5 = x
		a6 = a3
		a7 = 0
		goto c
	}
	N = lb
	goto cZ
c0:
	m.StepsLeft = b - 1
	le = Fn9428(m, x)
	a = m.M
	b = m.StepsLeft
	cr = 1
	lf = m.G1
	if lf == cr {
		a5 = x
		a6 = N
		a7 = cr
		goto c
	}
	a4 = le
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn7140(m, N, a4)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		a5 = a4
		a6 = N
		a7 = 2
		goto c
	}
	goto b
	goto b
}
func Fn10805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cu, cv, cw, cx, cy, i, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, g, ac, e, f, h, bk, bl, bm, am, ad, aX, aY int32
	var v, cM, cN, cO, cP, cQ, cR, cS, D, cT, cU, E, bn, bo, c, av int32
	var d, cV, bp, cW, cX, w, cY, cZ, c0, aw, y, c1, an, ax, c2, ae int32
	var af, F, c3, c4, bq, aZ, c5, c6, c7, c8, c9, ay, da, db, dc, dd int32
	var az, ag, br, bs, de, df, dg, dh, di, dj, dk, a0, dl, dm, aA, dn int32
	var aB, aC, do, bt, dp, dq, G, dr, ds, dt, du, a1, a2, dv, dw, bu int32
	var dx, bv, a3, dy, bw, bx, by, bz, dz, dA, dB, dC, dD, dE, aD, dF int32
	var dG, dH, bA, bB, dI, H, dJ, ao, bC, bD, bE, bF, A, B, bG, dK int32
	var dL, bH, q, x, dM, dN, I, dO, dP, ap, aE, dQ, dR, dS, aF, dT int32
	var bI, bJ, ah, dU, dV, bK, a4, a5, bL, bM, bN, a6, aG, dW, bO, dX int32
	var dY, dZ, bP, bQ, aH, aI, aJ, d0, aK, d1, d2, d3, d4, d5, J, d6 int32
	var d7, d8, d9, ea, eb, ec, aq, ar, ai, C, a7, bR, a8, ed, ee, ef int32
	var eg, eh, ei, ej, as, ek, el, em, aL, en, bS, eo, ep, K, eq, er int32
	var at, es, et, bT, eu, aM, ev, ew, bU, bV, ex, ey, ez, a9, eA, ba int32
	var eB, eC, eD, eE, eF, bW, bX, eG, aN, aO, aP, aQ, aR, eH, eI, eJ int32
	var eK, eL, eM, L, eN, eO, eP, bY, eQ, bZ, eR, eS, eT, b0, b1, N int32
	var aj, bb, ak, eU, bc, b2, b3, au, aS, aT, eV, eW, eX, bd, eY, j int32
	var k, l, n, r, o, s, t, u, eZ, e0, e1, b4, b5, b6, b7, b8 int32
	var b9, be, ca, cb, cc, e2, cd, ce, cf, cg, ch, aU, ci, cj, ck, e3 int32
	var bf, e4, cl, cm, cn, e5, bg, e6, e7, e8, e9, fa, co, fb, fc, O int32
	var al, fd, fe, ff, fg, fh, fi, fj, aV, fk, fl, cp, fm, aW, fn, cq int32
	var fo, fp, bh, fq, cr, fr, fs, cs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var bi, bj, fB, fC, fD, fE, fF, fG, ct, fH, fI, fJ, fK, fL, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, fM, fN, fO, fP, fQ int32
	var fR, p, fS, fT, fU int32
	z = 0
	cu = m.G1
	if cu == 2 {
		goto m
	}
	g = l0
	ac = l1
	e = l2
	f = l3
	h = l4
	bk = z
	bl = z
	bm = z
	am = z
	ad = z
	aX = z
	aY = z
	v = z
n:
	cM = m.G1
	if cM == 2 {
		goto o
	}
	D = z
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	c = bk
	av = bl
	d = bm
r:
	cV = m.G1
	bp = 0
	if base.B2i32(cV == bp)|base.B2i32(D == bp) != 0 {
		goto s
	}
	w = aX
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	aw = av
	y = aY
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	ae = aw
	af = am
	F = ad
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	H = ae
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	bE = af
	bF = F
D:
	A = H
	B = bE
	bG = bF
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	q = bG
	x = v
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	aE = A
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(D == 2) != 0 {
		goto J
	}
	aF = aE
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
	bJ = aF
M:
	ah = bJ
c:
	dU = m.G1
	if dU == 0 {
		goto N
	}
	aG = h
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	aH = e
	aI = aG
	aJ = ah
Q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(D == 3) != 0 {
		goto R
	}
	bZ = f
S:
	eR = m.G1
	if eR == 0 {
		goto T
	}
	b0 = aH
	b1 = aJ
U:
	N = b0
	aj = bZ
	bb = aI
	ak = b1
g:
	eU = m.G1
	if eU == 0 {
		goto V
	}
	au = g
	aS = bb
	aT = B
W:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(D == 4) != 0 {
		goto X
	}
	bd = d
Y:
	eY = m.G1
	if eY == 0 {
		b5 = au
		b6 = N
		b7 = aj
		b8 = aS
		b9 = ak
		be = bd
		ca = aT
		cb = q
		cc = x
		goto Z
	}
	j = au
	k = N
	l = aj
	n = aS
	r = ak
	o = bd
	s = aT
	t = q
	u = x
a:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(D == 5) != 0 {
		goto aa
	}
	b4 = o
ab:
	b5 = j
	b6 = k
	b7 = l
	b8 = n
	b9 = r
	be = b4
	ca = s
	cb = t
	cc = u
Z:
	e2 = m.G1
	if e2 == 0 {
		goto ac
	}
	cd = b5
	ce = b6
	cf = b7
	cg = b8
	ch = b9
	aU = be
	ci = ca
	cj = cb
	ck = cc
ad:
	e3 = m.G1
	if e3 == 0 {
		goto ae
	}
	cm = cd
	cn = c
af:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(D == 6) != 0 {
		goto ag
	}
ah:
	fL = m.G1
	if fL == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 52
	cy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = cz
	ac = cL
	e = cA
	f = cB
	h = cC
	bk = cD
	bl = cE
	bm = cF
	am = cG
	ad = cH
	aX = cI
	aY = cJ
	v = cK
	goto n
b:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = ab
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aa
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 52
	m.StepsLeft = b
	return 0
o:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	D = cS
	goto p
q:
	cU = m.G0
	E = cU - 96
	m.G0 = E
	bn = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = e
	if h != 0 {
		goto aj
	}
	bo = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 303130
	c = E
	av = E + 4
	d = bn
	goto r
aj:
	bo = 4
	goto ak
s:
	m.StepsLeft = b - 1
	cW = Fn10771(m, d, g, ac, av)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = av
		V = d
		W = am
		X = ad
		Y = aX
		Z = aY
		aa = v
		ab = 0
		goto b
	}
	w = cW
	goto t
u:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	aw = base.B2i32(w == 0)
	y = c0
	goto v
w:
	if aw != 0 {
		j = g
		k = e
		l = f
		n = h
		r = aw
		o = d
		s = am
		t = ad
		u = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if an == 0 {
		j = g
		k = e
		l = f
		n = h
		r = an
		o = d
		s = am
		t = ad
		u = v
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if ax == 0 {
		j = g
		k = e
		l = f
		n = h
		r = an
		o = d
		s = ax
		t = ad
		u = v
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ae = an
	af = ax
	F = c2&15 - 7
	goto x
y:
	switch F {
	case 0:
		j = g
		k = e
		l = f
		n = h
		r = ae
		o = d
		s = af
		t = F
		u = v
		goto a
	default:
		A = ae
		B = af
		bG = F
		goto E
	case 4:
	}
	goto z
A:
	bq = 2
	aZ = 0
	c5 = m.G1
	if c5 == bq {
		goto al
	}
	az = bq
	ag = ae
	br = aZ
	bs = aZ
am:
	de = m.G1
	if de == 2 {
		goto an
	}
	a0 = aZ
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	aB = br
	aC = bs
aq:
	do = m.G1
	bt = 0
	if base.B2i32(do == bt)|base.B2i32(a0 == bt) != 0 {
		goto ar
	}
	G = az
as:
	dr = m.G1
	if dr == 0 {
		goto at
	}
	a1 = ag
	a2 = aC
au:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(a0 == 1) != 0 {
		goto av
	}
	bv = G
aw:
	a3 = bv
h:
	dy = m.G1
	if dy == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 1
	dI = m.G1
	if dI == bB {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = ae
		V = d
		W = af
		X = F
		Y = w
		Z = y
		aa = v
		ab = bB
		goto b
	}
	H = bA
	goto B
al:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	db = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = da
	ag = dd
	br = db
	bs = dc
	goto am
j:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bz
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bw
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = by
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	bA = 0
	goto i
an:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a0 = dk
	goto ao
ap:
	dm = m.G0
	aA = dm - 16
	m.G0 = aA
	dn = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dn
	aB = aA
	aC = aA + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	dp = Fn10896(m, az, ag, aC)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bw = az
		bx = ag
		by = aC
		bz = 0
		goto j
	}
	G = dp
	goto as
at:
	if G == 0 {
		goto ay
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ds != 0 {
		a3 = G
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	a1 = du
	a2 = dt
	goto au
ay:
	a3 = 0
	goto h
av:
	m.StepsLeft = b - 1
	dw = Fn10776(m, G, a1, a2)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dx = m.G1
	if dx == bu {
		bw = G
		bx = a1
		by = a2
		bz = bu
		goto j
	}
	bv = dw
	goto aw
ax:
	m.G0 = aB + 16
	bA = a3
	goto i
C:
	if H == 0 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = af
		t = F
		u = v
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ao == 0 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = ao
		t = F
		u = v
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bD = base.B2i32(bC&15 == 7)
	if bC&15 == 7 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = ao
		t = bD
		u = v
		goto a
	}
	bE = ao
	bF = bD
	goto D
F:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	bH = int32(uint32(dL)>>18) & 3
	q = bH
	x = base.B2i32(bH == 1)
	goto G
H:
	if x != 0 {
		ah = A
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if dN == 2961 {
		ah = A
		goto c
	}
	if base.B2i32(h == 0)&base.B2i32(q == 2) != 0 {
		j = g
		k = e
		l = f
		n = h
		r = A
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	if h != 0 {
		ah = A
		goto c
	}
	if q != 3 {
		ah = A
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if I == 0 {
		ap = I
		goto e
	}
	if I&3 != 0 {
		ap = I
		goto e
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if dO&31 != 28 {
		ap = I
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ap = dP
e:
	if y == 10 {
		j = g
		k = e
		l = f
		n = h
		r = ap
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	aE = ap
	goto I
J:
	m.StepsLeft = b - 1
	dR = Fn7537(m, y, aE)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = aE
		V = d
		W = B
		X = q
		Y = w
		Z = y
		aa = x
		ab = 2
		goto b
	}
	aF = dR
	goto K
L:
	bI = base.B2i32(aF == 0)
	if aF == 0 {
		j = g
		k = e
		l = f
		n = h
		r = bI
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	bJ = bI
	goto M
N:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if dV&2 == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	aG = base.B2i32(129 <= e)
	goto O
az:
	bK = d + 104
	m.StepsLeft = b - 1
	Fn10088(m, bK)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if uint32(a4) < uint32(a5) {
		goto aB
	}
	bL = (a4-a5)>>2 + 1
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(d+108)))
	bN = int32(uint32(bM) >> 2)
	if bN == 0 {
		goto aD
	}
	if uint32(bM) < 8196 {
		goto aE
	}
	a6 = base.B2i32(uint32(bN-2048) < uint32(bL))
k:
	if a6 != 0 {
		cd = g
		ce = e
		cf = f
		cg = h
		ch = ah
		aU = d
		ci = B
		cj = q
		ck = x
		goto ad
	}
	goto aA
aB:
	bL = (a5 - a4) >> 2
	goto aC
aD:
	a6 = 0
	goto k
aE:
	a6 = 1
	goto k
P:
	if aG == 0 {
		goto aF
	}
	bO = 8
	dX = *(*int32)(unsafe.Add(a, uint32(w+bO)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+bO)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	bP = 0
	bQ = base.B2i32(dZ&15 == bP)
	if bQ == bP {
		goto aG
	}
	aH = c + 80
	aI = c + 88
	aJ = c + 92
	goto Q
aF:
	N = e
	aj = f
	bb = aG
	ak = 0
	goto g
aG:
	N = e
	aj = f
	bb = bQ
	ak = 0
	goto g
R:
	aK = 0
	d1 = m.G1
	if d1 == 2 {
		goto aH
	}
	aq = aH
	ar = f
	ai = aI
	C = aJ
	a7 = aK
	bR = aK
	a8 = aK
aI:
	ed = m.G1
	if ed == 2 {
		goto aJ
	}
	as = aK
aK:
	ek = m.G1
	if ek == 0 {
		goto aL
	}
	aL = bR
aM:
	en = m.G1
	bS = 0
	if base.B2i32(en == bS)|base.B2i32(as == bS) != 0 {
		goto aN
	}
	K = aL
aO:
	eq = m.G1
	if eq == 0 {
		goto aP
	}
	at = a8
aQ:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(as == 1) != 0 {
		goto aR
	}
	aM = ar
aS:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	bU = base.B2i32(a7 == 0)
aU:
	if bU != 0 {
		goto aV
	}
	bV = 1
aW:
	if bV != 0 {
		goto aX
	}
	ba = C
aY:
	eB = m.G1
	if eB == 0 {
		goto aZ
	}
a0:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(as == 3) != 0 {
		goto a1
	}
	bW = ba
a2:
	bX = bW
a3:
	eG = m.G1
	if eG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		P = g
		Q = aH
		R = f
		S = aI
		T = c
		U = aJ
		V = d
		W = B
		X = q
		Y = w
		Z = y
		aa = x
		ab = 3
		goto b
	}
	bZ = bY
	goto S
aH:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 28
	d5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aq = d6
	ar = ec
	ai = d7
	C = d8
	a7 = d9
	bR = ea
	a8 = eb
	goto aI
d:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aR
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = aQ
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 28
	bY = 0
	goto l
aJ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	as = ej
	goto aK
aL:
	el = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = el | 1
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = em
	goto aM
aN:
	m.StepsLeft = b - 1
	eo = Fn3914(m, aL)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		aN = ar
		aO = C
		aP = aL
		aQ = a8
		aR = 0
		goto d
	}
	K = eo
	goto aO
aP:
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	at = er
	goto aQ
aR:
	m.StepsLeft = b - 1
	et = Fn3929(m, K, ar, at)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eu = m.G1
	if eu == bT {
		aN = ar
		aO = C
		aP = K
		aQ = at
		aR = bT
		goto d
	}
	aM = et
	goto aS
aT:
	bU = aM
	goto aU
aV:
	bV = ev
	goto aW
aX:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(as == 2) != 0 {
		goto a5
	}
	a9 = C
a6:
	eA = m.G1
	if eA == 0 {
		bX = a9
		goto a3
	}
	ba = a9
	goto aY
a5:
	m.StepsLeft = b - 1
	ey = Fn3930(m, K)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aN = aM
		aO = C
		aP = K
		aQ = at
		aR = 2
		goto d
	}
	a9 = ey
	goto a6
aZ:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = eC | 64
	goto a0
a1:
	m.StepsLeft = b - 1
	eE = Fn5893(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aN = aM
		aO = ba
		aP = K
		aQ = at
		aR = 3
		goto d
	}
	bW = eE
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = bX
	bY = aq
	goto l
T:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b0 = eT
	b1 = eS
	goto U
V:
	bc = d + 80
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 44
	au = c + 52
	aS = bc
	aT = b2
	goto W
X:
	m.StepsLeft = b - 1
	eW = Fn10877(m, d, au, aj)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		P = au
		Q = N
		R = aj
		S = aS
		T = c
		U = ak
		V = d
		W = aT
		X = q
		Y = w
		Z = y
		aa = x
		ab = 4
		goto b
	}
	bd = eW
	goto Y
aa:
	m.StepsLeft = b - 1
	e0 = Fn10959(m, o, j, ac, k, l, n, y)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		P = j
		Q = k
		R = l
		S = n
		T = c
		U = r
		V = o
		W = s
		X = t
		Y = w
		Z = y
		aa = u
		ab = 5
		goto b
	}
	b4 = e0
	goto ab
ac:
	m.G0 = c + 96
	m.StepsLeft = b
	return be
ae:
	bf = aU + 84
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cl = e4 | 2
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cl)
	cm = cl
	cn = bf
	goto af
ag:
	bg = 0
	e6 = m.G1
	if e6 == 2 {
		goto a7
	}
	O = aU
	al = bg
a8:
	fd = m.G1
	if fd == 2 {
		goto a9
	}
	aV = bg
ba:
	fk = m.G1
	if fk == 0 {
		goto bb
	}
	cp = bg
bc:
	fm = m.G1
	if fm == 0 {
		goto bd
	}
	aW = al
be:
	fn = m.G1
	cq = 0
	if base.B2i32(fn == cq)|base.B2i32(aV == cq) != 0 {
		goto bf
	}
bg:
	fp = m.G1
	if fp == 0 {
		goto bh
	}
	bh = aW
bi:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aV == 1) != 0 {
		goto bj
	}
bk:
	fs = m.G1
	if fs == 0 {
		goto bl
	}
	cs = bh
bm:
	ft = m.G1
	if ft == 0 {
		goto bn
	}
bo:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aV == 2) != 0 {
		goto bp
	}
bq:
	fA = m.G1
	if fA == 0 {
		goto br
	}
bs:
	fK = m.G1
	if fK == 1 {
		P = cm
		Q = ce
		R = cf
		S = cg
		T = cn
		U = ch
		V = aU
		W = ci
		X = cj
		Y = w
		Z = y
		aa = ck
		ab = 6
		goto b
	}
	goto ah
a7:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(co)))
	fc = *(*int32)(unsafe.Add(a, uint32(co)+4))
	O = fb
	al = fc
	goto a8
f:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bi
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	goto bs
a9:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aV = fj
	goto ba
bb:
	m.StepsLeft = b - 1
	fl = Fn5525(m)
	a = m.M
	b = m.StepsLeft
	cp = fl
	goto bc
bd:
	if cp != 0 {
		bh = al
		goto bi
	}
	if 2 <= uint32(al) {
		cs = al
		goto bm
	}
	aW = al ^ 1
	goto be
bf:
	m.StepsLeft = b - 1
	Fn10730(m, O, aW)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bi = aW
		bj = 0
		goto f
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn5009(m, 25328707, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fr = m.G1
	if fr == cr {
		bi = bh
		bj = cr
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	fu = 2
	*(*uint8)(unsafe.Add(a, uint32(O+84))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(O+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+216)))
	*(*int32)(unsafe.Add(a, uint32(O+76))) = fx
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn10731(m, O, 6)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bi = cs
		bj = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a3 == 0 {
		goto af
	}
	a5 = a3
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
	cY = *(*int32)(unsafe.Add(a, _consts[58]))
	if cY != 0 {
		goto k
	}
	cZ = m.G0
	ap = 16
	aq = cZ - ap
	m.G0 = aq
	m.StepsLeft = b - 1
	a1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	a4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a4
	c4 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+12)))
	a5 = c5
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
	dp = *(*int32)(unsafe.Add(a, _consts[56]))
	P = dp
	Q = bb
	goto am
an:
	if P == 0 {
		goto at
	}
	dr = *(*int32)(unsafe.Add(a, _consts[57]))
	if dr == 0 {
		at = P
		goto l
	}
	m.StepsLeft = b - 1
	bc = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bc
	R = bc
	goto ao
at:
	at = 28489568
	goto l
ap:
	m.StepsLeft = b - 1
	dt = Fn11085(m, R)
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
	dJ = Fn10757(m, c, l)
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
	d3 = Fn10567(m, V)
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
	eo = Fn9322(m, z, j, Y)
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
	i = *(*int32)(unsafe.Add(a, _consts[88]))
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
	bT = *(*int32)(unsafe.Add(a, _consts[89]))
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
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = B + o&524287*20
	bz = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bz == 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if uint32(et) < 10 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, _consts[89]))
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
	eD = *(*int32)(unsafe.Add(a, _consts[88]))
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
	fd = Fn10580(m, ak, aP, 2)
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
func Fn11306(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cF, cG, cH, cI, cJ, A, cK, cL, cM, cN, cO, cP, cQ, cR, c int32
	var aT, d, bs, bt, B, aU, G, cS, cT, cU, cV, cW, cX, cY, h, cZ int32
	var bu, Z, aa, J, i, c0, bv, c1, c2, f, c3, ab, c4, c5, aV, c6 int32
	var bw, aW, c7, aX, c8, c9, da, db, dc, bx, dd, de, by, bz, df, dg int32
	var dh, di, dj, dk, dl, bA, dm, dn, bB, do, ac, ad, dp, dq, bC, ae int32
	var dr, bD, ds, dt, bE, aY, du, dv, dw, dx, dy, dz, dA, bF, dB, dC int32
	var dD, bG, bH, dE, z, dF, dG, dH, dI, bI, K, af, dJ, ag, dK, dL int32
	var ah, P, Q, dM, dN, dO, ai, dP, bJ, dQ, bK, bL, L, aj, ak, al int32
	var dR, bM, bN, bO, bP, C, t, aZ, am, dS, dT, an, e, dU, bQ, dV int32
	var dW, H, dX, dY, dZ, ao, ap, d0, d1, d2, R, d3, bR, bS, g, bT int32
	var d4, S, d5, aq, a0, T, a1, d6, bU, d7, U, ar, d8, bV, d9, ea int32
	var eb, bW, as, D, ec, ed, at, ee, au, ef, V, eg, eh, ei, ej, ek int32
	var av, el, em, en, eo, aw, bX, bY, bZ, ep, eq, er, es, et, eu, ev int32
	var b0, ew, ex, a2, b1, b2, b3, b4, b5, ey, ax, ez, b6, ay, b7, az int32
	var eA, b8, eB, b9, ca, cb, cc, cd, eC, a3, a4, eD, ce, a5, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, aA, eM, eN, eO, eP, cf, eQ, eR, a6, eS int32
	var cg, a7, eT, a8, aB, eU, ch, ci, cj, W, X, Y, eV, eW, eX, ck int32
	var cl, E, eY, cm, eZ, e0, a9, e1, cn, e2, ba, aC, bb, e3, e4, aD int32
	var aE, aF, aG, aH, e5, aI, co, bc, bd, be, bf, e6, e7, aJ, e8, bg int32
	var e9, fa, fb, fc, fd, aK, fe, ff, fg, fh, N, bh, cp, cq, fi, fj int32
	var fk, fl, fm, fn, fo, bi, fp, fq, cr, cs, aL, bj, fr, ct, fs, ft int32
	var bk, fu, cu, fv, fw, cv, cw, fx, fy, fz, fA, fB, fC, aM, fD, fE int32
	var fF, fG, fH, j, u, v, w, x, y, fI, bl, fJ, fK, fL, fM, fN int32
	var aN, fO, fP, fQ, fR, O, aO, bm, cx, fS, fT, fU, fV, fW, fX, fY int32
	var bn, fZ, bo, f0, aP, aQ, cy, f1, cz, f2, aR, bp, f3, cA, f4, f5 int32
	var bq, f6, f7, br, f8, cB, f9, ga, cC, cD, cE, gb, gc, gd, ge, gf int32
	var gg, aS, gh, gi, gj, gk, gl, k, l, n, o, p, q, r, s, gm int32
	var gn, gp, gq, gr, gs, F, gt, gu, gv int32
	I = 0
	cF = m.G1
	if cF == 2 {
		goto s
	}
	c = l0
	aT = l1
	d = l2
	bs = I
	bt = I
	B = I
	aU = I
	G = I
t:
	cS = m.G1
	if cS == 2 {
		goto u
	}
	h = I
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	aa = aT
	J = bs
	i = bt
x:
	c0 = m.G1
	bv = 0
	if base.B2i32(c0 == bv)|base.B2i32(h == bv) != 0 {
		goto y
	}
	f = aU
z:
	c3 = m.G1
	if c3 != 0 {
		goto A
	}
	ab = base.B2i32(f == 0)
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	aV = ab
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	aW = aV
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	z = J
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	K = aW
	af = G
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	ah = z
	P = B
	Q = af
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	ai = ah
N:
	dP = m.G1
	if dP == 0 {
		goto O
	}
	bK = K
	bL = ai
P:
	L = bK
	aj = bL
	ak = P
	al = Q
c:
	dR = m.G1
	if dR != 0 {
		goto Q
	}
	bM = c + 16
	if L != 0 {
		goto R
	}
	bN = bM
S:
	bO = bM
	bP = bN
T:
	C = bO
	t = ak
	aZ = al
	am = bP
f:
	dS = m.G1
	if dS == 0 {
		goto U
	}
	an = am
	e = aZ
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	H = an
X:
	dX = m.G1
	if dX == 0 {
		goto Y
	}
	ao = H
	ap = C
Z:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	R = ao
ab:
	d3 = m.G1
	if d3 == 0 {
		goto ac
	}
	bS = ap
ad:
	g = R
	bT = bS
ae:
	d4 = m.G1
	if d4 == 0 {
		goto af
	}
	U = bT
	ar = t
ag:
	d8 = m.G1
	if U != 0 {
		goto ah
	}
	bV = 1
ai:
	if bV == 0 {
		aD = c
		aE = g
		aF = d
		aG = U
		aH = ar
		goto d
	}
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	eb = m.G1
	if eb == 0 {
		goto al
	}
	as = U
	D = ar
am:
	ec = m.G1
	if ec == 0 {
		goto an
	}
	at = as
ao:
	ee = m.G1
	if ee == 0 {
		goto ap
	}
	au = at
aq:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto ar
	}
as:
	cf = au
at:
	eQ = m.G1
	if eQ == 0 {
		goto au
	}
	W = g
	X = d
	Y = cf
av:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
ax:
	eX = m.G1
	if eX == 0 {
		goto ay
	}
	ba = W
	aC = X
	bb = Y
az:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(h == 8) != 0 {
		goto aA
	}
aB:
	aD = c
	aE = ba
	aF = aC
	aG = bb
	aH = D
d:
	e5 = m.G1
	if e5 == 0 {
		goto aC
	}
	aI = aD
	co = aE
	bc = aF
	bd = aG
	be = aH
	bf = e
aD:
	e6 = m.G1
	if e6 == 0 {
		goto aE
	}
	aJ = co
aF:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 9) != 0 {
		goto aG
	}
aH:
	fH = m.G1
	if fH == 0 {
		goto aI
	}
	j = aI
	u = aJ
	v = bc
	w = bd
	x = be
	y = bf
b:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 10) != 0 {
		goto aJ
	}
aK:
	gl = m.G1
	if gl == 0 {
		goto aL
	}
	m.StepsLeft = b
	return
s:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 32
	cJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cK
	aT = cR
	d = cL
	bs = cM
	bt = cN
	B = cO
	aU = cP
	G = cQ
	goto t
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = s
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 32
	m.StepsLeft = b
	return
u:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	h = cY
	goto v
w:
	bu = m.G0
	Z = bu - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aT
	aa = Z + 4
	J = bu
	i = Z
	goto x
y:
	m.StepsLeft = b - 1
	c1 = Fn9907(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = c
		l = aa
		n = d
		o = J
		p = B
		q = aU
		r = G
		s = 0
		goto a
	}
	f = c1
	goto z
A:
	ab = aa
	goto B
C:
	if ab != 0 {
		aI = c
		co = ab
		bc = d
		bd = J
		be = B
		bf = G
		goto aD
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aV = base.B2i32(c5&1 == 0)
	goto D
E:
	if aV == 0 {
		goto aM
	}
aN:
	C = J
	t = B
	aZ = G
	am = c + 16
	goto f
aO:
	aW = bw
	goto F
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bw != 0 {
		goto aO
	}
	goto aN
G:
	aX = 0
	c8 = m.G1
	if c8 == 2 {
		goto aP
	}
	by = aX
	bz = aX
aQ:
	df = m.G1
	if df == 2 {
		goto aR
	}
	bA = aX
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	ac = by
	ad = bz
aU:
	dp = m.G1
	if dp == 0 {
		goto aV
	}
	ae = ac
aW:
	dr = m.G1
	bD = 0
	if base.B2i32(dr == bD)|base.B2i32(bA == bD) != 0 {
		goto aX
	}
	bE = ae
aY:
	aY = bE
g:
	du = m.G1
	if du == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bH = 1
	dE = m.G1
	if dE == bH {
		k = c
		l = aW
		n = d
		o = J
		p = B
		q = f
		r = G
		s = bH
		goto a
	}
	z = bG
	goto H
aP:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bx)))
	de = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dd
	bz = de
	goto aQ
a0:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ae
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ad
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bG = 0
	goto h
aR:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bA = dl
	goto aS
aT:
	dn = m.G0
	bB = dn - 16
	m.G0 = bB
	do = *(*int32)(unsafe.Add(a, _consts[56]))
	ac = do
	ad = bB
	goto aU
aV:
	if ac == 0 {
		goto a1
	}
	dq = *(*int32)(unsafe.Add(a, _consts[57]))
	if dq == 0 {
		aY = ac
		goto g
	}
	m.StepsLeft = b - 1
	bC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bC
	ae = bC
	goto aW
a1:
	aY = 28489568
	goto g
aX:
	m.StepsLeft = b - 1
	ds = Fn11085(m, ae)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a0
	}
	bE = ds
	goto aY
aZ:
	m.G0 = ad + 16
	bG = aY
	goto h
I:
	if z == 0 {
		goto i
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if dG != 0 {
		goto i
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if dH == 0 {
		C = z
		t = B
		aZ = G
		am = c + 16
		goto f
	}
i:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bI = 0
	K = bI
	af = base.B2i32(dI&1 == bI)
	goto J
K:
	if af != 0 {
		L = K
		aj = z
		ak = B
		al = af
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+96)))
	dK = base.B2i32(ag == 0)
	if ag == 0 {
		L = K
		aj = z
		ak = dK
		al = ag
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = dL
	P = i + 12
	Q = ag
	goto L
M:
	m.StepsLeft = b - 1
	dN = Fn9322(m, Q, ah, P)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = c
		l = K
		n = d
		o = ah
		p = P
		q = f
		r = Q
		s = 2
		goto a
	}
	ai = dN
	goto N
O:
	bJ = base.B2i32(ai == 0)
	if ai == 0 {
		L = K
		aj = bJ
		ak = P
		al = Q
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = dQ
	bL = bJ
	goto P
Q:
	bO = aj
	bP = L
	goto T
R:
	bN = L
	goto S
U:
	dT = *(*int32)(unsafe.Add(a, uint32(am+44)))
	an = i + 12
	e = dT
	goto V
W:
	bQ = 1
	m.StepsLeft = b - 1
	dV = Fn10835(m, e, f, an, bQ)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bQ {
		k = c
		l = an
		n = d
		o = C
		p = t
		q = f
		r = e
		s = 3
		goto a
	}
	H = dV
	goto X
Y:
	if H != 0 {
		g = H
		bT = C
		goto ae
	}
	if c == 0 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	if c&3 != 0 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY&31 != 3 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[87]))
	ao = dZ
	ap = i + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	d1 = Fn10835(m, ao, f, ap, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = c
		l = ao
		n = d
		o = ap
		p = t
		q = f
		r = e
		s = 4
		goto a
	}
	R = d1
	goto ab
ac:
	bR = base.B2i32(R == 0)
	if R == 0 {
		j = c
		u = R
		v = d
		w = bR
		x = t
		y = e
		goto b
	}
	bS = bR
	goto ad
af:
	S = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if S == 0 {
		j = c
		u = g
		v = d
		w = S
		x = t
		y = e
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aq = d5&15 - 7
	switch aq {
	case 0:
		j = c
		u = g
		v = d
		w = S
		x = aq
		y = e
		goto b
	default:
		bU = aq
	case 4:
		goto a2
	}
a3:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = base.B2i32(int32(uint32(d7)>>18)&3 == d)
	ar = bU
	goto ag
a2:
	a0 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if a0 == 0 {
		j = c
		u = g
		v = d
		w = a0
		x = aq
		y = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = base.B2i32(T == 0)
	if T == 0 {
		j = c
		u = g
		v = d
		w = T
		x = a1
		y = e
		goto b
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d6&15 == 7 {
		j = c
		u = g
		v = d
		w = T
		x = a1
		y = e
		goto b
	}
	bU = a1
	goto a3
ah:
	bV = d8
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10879(m, g, c, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = c
		l = g
		n = d
		o = U
		p = ar
		q = f
		r = e
		s = 5
		goto a
	}
	goto ak
al:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = bW
	D = base.B2i32(bW == c)
	goto am
an:
	if base.B2i32(D == 0)&base.B2i32(as != e) != 0 {
		ba = g
		aC = d
		bb = as
		goto az
	}
	ed = *(*int32)(unsafe.Add(a, _consts[58]))
	at = ed
	goto ao
ap:
	if at != 0 {
		cf = at
		goto at
	}
	au = i + 8
	goto aq
ar:
	V = 0
	eg = m.G1
	if eg == 2 {
		goto a4
	}
	aw = au
	bX = V
	bY = V
	bZ = V
a5:
	ep = m.G1
	if ep == 2 {
		goto a6
	}
	b0 = V
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	b6 = V
	ay = bX
	b7 = bY
	az = bZ
a9:
	eA = m.G1
	if eA == 0 {
		goto ba
	}
	a4 = b7
bb:
	eD = m.G1
	ce = 0
	if base.B2i32(eD == ce)|base.B2i32(b0 == ce) != 0 {
		goto bc
	}
j:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
k:
	eP = m.G1
	if eP == 1 {
		k = c
		l = g
		n = d
		o = au
		p = D
		q = f
		r = e
		s = 6
		goto a
	}
	goto as
a4:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	em = *(*int32)(unsafe.Add(a, uint32(av)+4))
	en = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = el
	bX = eo
	bY = em
	bZ = en
	goto a5
be:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = a5
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ay
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	goto k
a6:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b0 = ev
	goto a7
a8:
	ex = m.G0
	a2 = ex - 16
	m.G0 = a2
	b1 = *(*int32)(unsafe.Add(a, _consts[62]))
	b2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b2 != 0 {
		ax = b2
		goto l
	}
	m.StepsLeft = b - 1
	b3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b3
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	if b5 == b4 {
		ax = b4
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ax = ey
l:
	ez = *(*int32)(unsafe.Add(a, uint32(b1+44)))
	b6 = base.B2i32(ax != ez)
	ay = a2
	b7 = ax
	az = b1
	goto a9
ba:
	if b6 == 0 {
		goto bf
	}
	ca = *(*int32)(unsafe.Add(a, _consts[58]))
	if ca != 0 {
		a3 = ca
		goto m
	}
	m.StepsLeft = b - 1
	cb = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	if cd == cc {
		a3 = cc
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	a3 = eC
m:
	a4 = a3
	goto bb
bf:
	b8 = az + 48
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = eB + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	goto j
bc:
	a5 = 0
	m.StepsLeft = b - 1
	Fn11375(m, a4, az, a5, a5, aw)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto be
	}
	goto j
bd:
	m.G0 = ay + 16
	goto k
au:
	eR = *(*int32)(unsafe.Add(a, _consts[58]))
	if eR != 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[62]))
	eS = *(*int32)(unsafe.Add(a, uint32(a6+184)))
	cg = *(*int32)(unsafe.Add(a, uint32(a6+44)))
	if eS == cg {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9988(m, a6, cg)
	a = m.M
	b = m.StepsLeft
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if eT&15 == 11 {
		goto bg
	}
	aB = g
bh:
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = eU&-786433 | d<<18
	*(*int32)(unsafe.Add(a, uint32(aB))) = ch
	ci = aB
	cj = ch
bi:
	W = ci
	X = cj
	Y = a7
	goto av
bg:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if a8 == 0 {
		ci = a8
		cj = d
		goto bi
	}
	aB = a8
	goto bh
aw:
	m.StepsLeft = b - 1
	Fn10828(m, c, f)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = c
		l = W
		n = X
		o = Y
		p = D
		q = f
		r = e
		s = 7
		goto a
	}
	goto ax
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[58]))
	if ck != 0 {
		aD = ck
		aE = W
		aF = X
		aG = Y
		aH = D
		goto d
	}
	cl = i + 8
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	eY = *(*int32)(unsafe.Add(a, uint32(E+184)))
	cm = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if eY != cm {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E+188)))
	e0 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if eZ != e0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9990(m, E, cm)
	a = m.M
	b = m.StepsLeft
o:
	a9 = E + 48
	e1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	cn = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cn
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if e2 == 0 {
		goto bj
	}
bk:
	aD = cl
	aE = W
	aF = X
	aG = Y
	aH = D
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, E+40)
	a = m.M
	b = m.StepsLeft
	goto bk
aA:
	m.StepsLeft = b - 1
	Fn10853(m, c, f, 5, 0, aC)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = c
		l = ba
		n = aC
		o = bb
		p = D
		q = f
		r = e
		s = 8
		goto a
	}
	goto aB
aC:
	m.G0 = i + 16
	m.StepsLeft = b
	return
aE:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = e7
	goto aF
aG:
	bg = 0
	e9 = m.G1
	if e9 == 2 {
		goto bl
	}
	N = aI
	bh = aJ
	cp = bg
	cq = bg
bm:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	bi = bg
bo:
	fp = m.G1
	if fp == 0 {
		goto bp
	}
	aL = cp
	bj = cq
bq:
	fr = m.G1
	ct = 0
	if base.B2i32(fr == ct)|base.B2i32(bi == ct) != 0 {
		goto br
	}
	bk = aL
bs:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bi == 1) != 0 {
		goto bt
	}
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 1 {
		k = aI
		l = aJ
		n = bc
		o = bd
		p = be
		q = f
		r = bf
		s = 9
		goto a
	}
	goto aH
bl:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(aK)))
	ff = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	N = fe
	bh = fh
	cp = ff
	cq = fg
	goto bm
p:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cw
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = N
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	goto bw
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bi = fo
	goto bo
bp:
	if N == 0 {
		goto e
	}
	if N&3 != 0 {
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(N)))
	if fq&31 != 3 {
		goto e
	}
	cr = 41
	cs = 25367706
bx:
	aL = cs
	bj = cr
	goto bq
e:
	cr = 40
	cs = 25367518
	goto bx
br:
	m.StepsLeft = b - 1
	fs = Fn9426(m, aL, bj)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cv = aL
		cw = 0
		goto p
	}
	bk = fs
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5149(m, bk, N, bh)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fv = m.G1
	if fv == cu {
		cv = bk
		cw = cu
		goto p
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bl = 0
	fJ = m.G1
	if fJ == 2 {
		goto by
	}
	O = j
	aO = f
	bm = bl
	cx = bl
bz:
	fS = m.G1
	if fS == 2 {
		goto bA
	}
	bn = bl
bB:
	fZ = m.G1
	if fZ == 0 {
		goto bC
	}
	aR = bm
	bp = cx
bD:
	f3 = m.G1
	cA = 0
	if base.B2i32(f3 == cA)|base.B2i32(bn == cA) != 0 {
		goto bE
	}
	bq = aR
bF:
	f6 = m.G1
	if f6 == 0 {
		goto bG
	}
	br = aO
bH:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(bn == 1) != 0 {
		goto bI
	}
bJ:
	ga = m.G1
	if ga == 0 {
		goto bK
	}
bL:
	gk = m.G1
	if gk == 1 {
		k = j
		l = u
		n = v
		o = w
		p = x
		q = f
		r = y
		s = 10
		goto a
	}
	goto aK
by:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	fP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	O = fO
	aO = fR
	bm = fP
	cx = fQ
	goto bz
q:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = cE
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = O
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bp
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 16
	goto bL
bA:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bn = fY
	goto bB
bC:
	bo = 0
	if O == bo {
		aP = bo
		goto r
	}
	if O&3 != 0 {
		aP = bo
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	aP = base.B2i32(f0&31 == 3)
r:
	aQ = bm << 2 & 12
	if aP != 0 {
		goto bM
	}
	cy = aQ + 27747940
bN:
	f1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if aP != 0 {
		goto bO
	}
	cz = aQ + 27747908
bP:
	f2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	aR = f2
	bp = f1
	goto bD
bM:
	cy = aQ + 27747956
	goto bN
bO:
	cz = aQ + 27747924
	goto bP
bE:
	m.StepsLeft = b - 1
	f4 = Fn9426(m, bp, aR)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		cC = aO
		cD = aR
		cE = 0
		goto q
	}
	bq = f4
	goto bF
bG:
	m.StepsLeft = b - 1
	f7 = Fn5148(m, aO)
	a = m.M
	b = m.StepsLeft
	br = f7
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5149(m, bq, O, br)
	a = m.M
	b = m.StepsLeft
	cB = 1
	f9 = m.G1
	if f9 == cB {
		cC = br
		cD = bq
		cE = cB
		goto q
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11528(m *base.Module, l0 int32, l1 int32) int32 {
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
	cu = Fn5735(m, ac, I, q)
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
	cE = Fn5735(m, ah, K, r)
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
	cQ = Fn5735(m, ao, N, t)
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
	c2 = Fn5735(m, aw, P, v)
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
	ds = *(*int32)(unsafe.Add(a, _consts[90]))
	a6 = ds
	goto aJ
aK:
	b2 = 1
	m.StepsLeft = b - 1
	du = Fn12575(m, 25392768, 33, b2, a6)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == b2 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
