package p85

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p75"
	"unsafe"
)

func Fn43(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ay, g2, g3, g4, g5, g6, T, g7, g8, g9, ha, hb, hc, aY, az, b6 int32
	var bj, bk, bl, hd, he, hf, hg, hh, hi, hj, al, hk, hl, U, bm, aZ int32
	var b, hm, b7, b8, ac, ad, ae, hn, l, n, d, H, I, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var o, J, ho, cs, ct, am, aA, hp, p, q, e, K, L, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var r, V, s, B, f, N, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, hq, c5, c6, c7, c8, t, aB, an int32
	var ao, ap, hr, c9, bn, hs, da, a0, a1, ht, db, hu, hv, bo, hw, dc int32
	var dd, a2, de, hx, df, dg, dh, hy, di, dj, dk, bp, bq, hz, hA, hB int32
	var hC, dl, dm, dn, do, dp, dq, dr, hD, u, C, g, O, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, hE int32
	var dK, dL, dM, dN, v, aC, aq, ar, as, hF, dO, br, hG, dP, a3, a4 int32
	var hH, hI, dQ, hJ, bs, hK, dR, dS, a5, dT, hL, dU, dV, dW, hM, dX int32
	var dY, dZ, bt, bu, hN, hO, hP, hQ, d0, d1, d2, d3, bv, bw, bx, hR int32
	var w, x, h, P, Q, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, y, W, en, by, bz, bA, bB, hS int32
	var z, D, i, R, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, hT, hU, hV, A, E, j, S, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, hW int32
	var hX, hY, hZ, h0, aD, bC, aE, eY, eZ, e0, at, au, af, ag, ah, h1 int32
	var a6, e1, e2, e3, e4, bD, bE, aF, bF, aG, h2, h3, h4, e5, h5, h6 int32
	var e6, a7, aH, aI, h7, h8, h9, e7, ia, a8, ib, ic, id, ie, a9, ba int32
	var bb, ig, bG, ih, ii, ij, ik, il, aJ, im, in, io, ip, iq, X, bH int32
	var Z, e8, bc, ir, is, it, iu, iv, iw, ix, bI, iy, bd, iz, be, iA int32
	var e9, bf, bg, iB, fa, iC, iD, bh, iE, fb, bJ, fc, fd, iF, fe, ff int32
	var fg, fh, iG, fi, iH, iI, fj, fk, fl, fm, iJ, iK, iL, iM, iN, iO int32
	var aK, iP, iQ, iR, iS, fn, fo, fp, iT, k, aa, iU, fq, fr, iV, fs int32
	var ft, iW, bi, iX, ab, iY, bK, fu, fv, fw, fx, fy, bL, fz, fA, fB int32
	var bM, fC, iZ, bN, bO, fD, i0, i1, i2, bP, fE, i3, i4, i5, i6, i7 int32
	var i8, bQ, bR, bS, bT, bU, i9, fF, ja, jb, jc, jd, je, jf, jg, jh int32
	var fG, ji, jj, jk, jl, jm, jn, jo, jp, jq, aL, aM, aN, aO, aP, aQ int32
	var jr, js, jt, ju, jv, jw, Y, jx, jy, jz int32
	var bV, jA, jB, jC, bW, fH, fI, aR, bX, bY, fJ, fK, fL, bZ, F, G int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, av, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, jD, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, aS, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var aT, gw, b0, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, jE, b1, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, ai, aj, ak, aU, aw, ax, jF, g1, b2, b3, b4, b5, aV int64
	var aW, aX int64
	_ = iX
	ay = 0
	bV = 0
	g2 = m.G1
	if g2 == 2 {
		goto t
	}
	aY = l0
	az = l1
	b6 = ay
	bj = ay
	bW = bV
	bk = ay
	fH = bV
	fI = bV
	bl = ay
u:
	hd = m.G1
	if hd == 2 {
		goto v
	}
	al = ay
w:
	hk = m.G1
	if hk == 0 {
		goto x
	}
	aZ = aY
	b = b6
	bX = fH
	bY = fI
y:
	hm = m.G1
	if hm == 0 {
		goto z
	}
	fK = bX
	fL = bY
A:
	b7 = aZ
	b8 = az
	ac = bj
	bZ = bW
	ad = bk
	F = fK
	G = fL
	ae = bl
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hn = m.G1
	if hn == 0 {
		goto C
	}
	am = b7
	aA = b8
	av = bZ
D:
	hp = m.G1
	if hp == 0 {
		goto E
	}
	t = am
	aB = aA
	an = ac
	aS = av
	ao = ad
	ap = ae
F:
	hr = m.G1
	if hr == 0 {
		goto G
	}
	bn = aB
H:
	hs = m.G1
	if hs == 0 {
		goto I
	}
	a0 = bn
	a1 = an
J:
	ht = m.G1
	db = 0
	if base.B2i32(ht == db)|base.B2i32(al == db) != 0 {
		goto K
	}
	bo = a0
L:
	hw = m.G1
	if hw == 0 {
		goto M
	}
	dd = a1
N:
	a2 = bo
	de = dd
O:
	hx = m.G1
	if hx == 0 {
		goto P
	}
	di = t
	dj = de
Q:
	dk = di
	bp = a2
	bq = dj
R:
	hz = m.G1
	if hz == 0 {
		goto S
	}
	dn = dk
	do = bp
	dp = bq
	gj = aS
	dq = ao
	dr = ap
T:
	hD = m.G1
	if hD == 0 {
		goto U
	}
	v = dn
	aC = do
	aq = dp
	aT = gj
	ar = dq
	as = dr
V:
	hF = m.G1
	if hF == 0 {
		goto W
	}
	br = aC
X:
	hG = m.G1
	if hG == 0 {
		goto Y
	}
	a3 = br
	a4 = aq
Z:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(al == 1) != 0 {
		goto aa
	}
	bs = a3
ab:
	hK = m.G1
	if hK == 0 {
		goto ac
	}
	dS = a4
ad:
	a5 = bs
	dT = dS
ae:
	hL = m.G1
	if hL == 0 {
		goto af
	}
	dX = v
	dY = dT
ag:
	dZ = dX
	bt = a5
	bu = dY
ah:
	hN = m.G1
	if hN == 0 {
		goto ai
	}
	d2 = dZ
	d3 = bt
	bv = bu
	b0 = aT
	bw = ar
	bx = as
aj:
	hR = m.G1
	if hR == 0 {
		goto ak
	}
	en = d2
	by = d3
	bz = bv
	b1 = b0
	bA = bw
	bB = bx
al:
	hS = m.G1
	if hS == 0 {
		goto am
	}
	eZ = en
	e0 = by
an:
	at = eZ
	au = e0
	af = bz
	ai = b1
	ag = bA
	aj = F
	ak = G
	ah = bB
k:
	h1 = m.G1
	if h1 == 0 {
		goto ao
	}
	e3 = at
	e4 = au
ap:
	bD = e3
	bE = e4
	aF = af
	aU = ai
	bF = ag
	aw = aj
	ax = ak
	aG = ah
n:
	h2 = m.G1
	if h2 == 0 {
		goto aq
	}
	a7 = bD
	aH = bE
	aI = bF
ar:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(al == 2) != 0 {
		goto as
	}
at:
	h9 = m.G1
	if h9 == 0 {
		goto au
	}
	a8 = a7
av:
	ib = m.G1
	if ib == 0 {
		goto aw
	}
	a9 = a8
	ba = aH
	bb = aI
ax:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(al == 3) != 0 {
		goto ay
	}
az:
	fn = a9
	fo = ba
	fp = bb
aA:
	iT = m.G1
	if iT == 0 {
		goto aB
	}
	bQ = fn
	bR = fo
	bS = aF
	b3 = aU
	bT = fp
	b4 = aw
	b5 = ax
	bU = aG
o:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(al == 4) != 0 {
		goto aC
	}
aD:
	jq = m.G1
	if jq == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 48
	g6 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(T)))
	g8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jA = *(*int64)(unsafe.Add(a, uint32(T)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(T)+24))
	jB = *(*int64)(unsafe.Add(a, uint32(T)+28))
	jC = *(*int64)(unsafe.Add(a, uint32(T)+36))
	hb = *(*int32)(unsafe.Add(a, uint32(T)+44))
	hc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aY = g7
	az = hc
	b6 = g8
	bj = g9
	bW = jA
	bk = ha
	fH = jB
	fI = jC
	bl = hb
	goto u
l:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = aQ
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aN
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(Y)+28)) = aW
	*(*int64)(unsafe.Add(a, uint32(Y)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = aP
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 48
	m.StepsLeft = c
	return 0
v:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	al = hj
	goto w
x:
	hl = m.G0
	U = hl - 96
	m.G0 = U
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = bm
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(U)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = bm
	*(*int64)(unsafe.Add(a, uint32(U)+64)) = aR
	*(*int64)(unsafe.Add(a, uint32(U)+56)) = aR
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = aY
	*(*int32)(unsafe.Add(a, uint32(U)+52)) = aY + az
	aZ = base.B2i32(az <= bm)
	b = U
	bX = aR
	bY = aR
	goto y
z:
	if aZ != 0 {
		bD = aZ
		bE = az
		aF = bj
		aU = bW
		bF = bk
		aw = bX
		ax = bY
		aG = bl
		goto n
	}
	fJ = 0
	fK = fJ
	fL = fJ
	goto A
C:
	l = b + 48
	n = b + 32
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(H) <= uint32(d) {
		o = 0
		goto e
	}
	I = 1
	b9 = d + I
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	ca = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	fM = base.I64_extend_i32_u(ca & 127)
	*(*int64)(unsafe.Add(a, uint32(n))) = fM
	if 0 <= ca {
		o = I
		goto e
	}
	if uint32(H) <= uint32(b9) {
		goto aF
	}
	cb = d + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	cc = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	fN = base.I64_extend_i32_u(cc&127)<<7 | fM
	*(*int64)(unsafe.Add(a, uint32(n))) = fN
	if 0 <= cc {
		o = I
		goto e
	}
	if uint32(H) <= uint32(cb) {
		goto aG
	}
	cd = d + 3
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	fO = base.I64_extend_i32_u(ce&127)<<14 | fN
	*(*int64)(unsafe.Add(a, uint32(n))) = fO
	if 0 <= ce {
		o = I
		goto e
	}
	if uint32(H) <= uint32(cd) {
		goto aH
	}
	cf = d + 4
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	cg = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	fP = base.I64_extend_i32_u(cg&127)<<21 | fO
	*(*int64)(unsafe.Add(a, uint32(n))) = fP
	if 0 <= cg {
		o = I
		goto e
	}
	if uint32(H) <= uint32(cf) {
		goto aI
	}
	ch = d + 5
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	fQ = base.I64_extend_i32_u(ci&127)<<28 | fP
	*(*int64)(unsafe.Add(a, uint32(n))) = fQ
	if 0 <= ci {
		o = I
		goto e
	}
	if uint32(H) <= uint32(ch) {
		goto aJ
	}
	cj = d + 6
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	ck = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	fR = base.I64_extend_i32_u(ck&127)<<35 | fQ
	*(*int64)(unsafe.Add(a, uint32(n))) = fR
	if 0 <= ck {
		o = I
		goto e
	}
	if uint32(H) <= uint32(cj) {
		goto aK
	}
	cl = d + 7
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	cm = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	fS = base.I64_extend_i32_u(cm&127)<<42 | fR
	*(*int64)(unsafe.Add(a, uint32(n))) = fS
	if 0 <= cm {
		o = I
		goto e
	}
	if uint32(H) <= uint32(cl) {
		goto aL
	}
	cn = d + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	co = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	fT = base.I64_extend_i32_u(co&127)<<49 | fS
	*(*int64)(unsafe.Add(a, uint32(n))) = fT
	if 0 <= co {
		o = I
		goto e
	}
	if uint32(H) <= uint32(cn) {
		goto aM
	}
	cp = d + 9
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	cq = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	fU = base.I64_extend_i32_u(cq&127)<<56 | fT
	*(*int64)(unsafe.Add(a, uint32(n))) = fU
	if 0 <= cq {
		o = I
		goto e
	}
	if uint32(H) <= uint32(cp) {
		o = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d + 10
	cr = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(cr)<<63 | fU
	o = base.B2i32(0 <= cr)
e:
	J = o
h:
	ho = base.B2i32(J == 0)
	if J == 0 {
		bD = ho
		bE = n
		aF = ac
		aU = bZ
		bF = ad
		aw = F
		ax = G
		aG = ae
		goto n
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cs = base.I32_wrap_i64(fV) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	fW = int64(uint64(fV) >> 3)
	ct = base.I32_wrap_i64(fW)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	am = ct - 1
	aA = cs
	av = fW
	goto D
aF:
	J = 0
	goto h
aG:
	J = 0
	goto h
aH:
	J = 0
	goto h
aI:
	J = 0
	goto h
aJ:
	J = 0
	goto h
aK:
	J = 0
	goto h
aL:
	J = 0
	goto h
aM:
	J = 0
	goto h
E:
	switch am {
	case 0:
		goto aN
	case 1:
	case 2:
		dn = am
		do = aA
		dp = ac
		gj = av
		dq = ad
		dr = ae
		goto T
	case 3:
		d2 = am
		d3 = aA
		bv = ac
		b0 = av
		bw = ad
		bx = ae
		goto aj
	default:
		en = am
		by = aA
		bz = ac
		b1 = av
		bA = ad
		bB = ae
		goto al
	}
	f7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f7
	s = b + 48
	B = b + 32
	*(*int64)(unsafe.Add(a, uint32(B))) = f7
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(N) <= uint32(f) {
		goto a
	}
	cN = f + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cN
	cO = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	f8 = base.I64_extend_i32_u(cO & 127)
	*(*int64)(unsafe.Add(a, uint32(B))) = f8
	if 0 <= cO {
		goto a
	}
	if uint32(N) <= uint32(cN) {
		goto a
	}
	cP = f + 2
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	f9 = base.I64_extend_i32_u(cQ&127)<<7 | f8
	*(*int64)(unsafe.Add(a, uint32(B))) = f9
	if 0 <= cQ {
		goto a
	}
	if uint32(N) <= uint32(cP) {
		goto a
	}
	cR = f + 3
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	cS = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	ga = base.I64_extend_i32_u(cS&127)<<14 | f9
	*(*int64)(unsafe.Add(a, uint32(B))) = ga
	if 0 <= cS {
		goto a
	}
	if uint32(N) <= uint32(cR) {
		goto a
	}
	cT = f + 4
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	cU = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	gb = base.I64_extend_i32_u(cU&127)<<21 | ga
	*(*int64)(unsafe.Add(a, uint32(B))) = gb
	if 0 <= cU {
		goto a
	}
	if uint32(N) <= uint32(cT) {
		goto a
	}
	cV = f + 5
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	cW = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	gc = base.I64_extend_i32_u(cW&127)<<28 | gb
	*(*int64)(unsafe.Add(a, uint32(B))) = gc
	if 0 <= cW {
		goto a
	}
	if uint32(N) <= uint32(cV) {
		goto a
	}
	cX = f + 6
	*(*int32)(unsafe.Add(a, uint32(s))) = cX
	cY = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	gd = base.I64_extend_i32_u(cY&127)<<35 | gc
	*(*int64)(unsafe.Add(a, uint32(B))) = gd
	if 0 <= cY {
		goto a
	}
	if uint32(N) <= uint32(cX) {
		goto a
	}
	cZ = f + 7
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	ge = base.I64_extend_i32_u(c0&127)<<42 | gd
	*(*int64)(unsafe.Add(a, uint32(B))) = ge
	if 0 <= c0 {
		goto a
	}
	if uint32(N) <= uint32(cZ) {
		goto a
	}
	c1 = f + 8
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	gf = base.I64_extend_i32_u(c2&127)<<49 | ge
	*(*int64)(unsafe.Add(a, uint32(B))) = gf
	if 0 <= c2 {
		goto a
	}
	if uint32(N) <= uint32(c1) {
		goto a
	}
	c3 = f + 9
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	gg = base.I64_extend_i32_u(c4&127)<<56 | gf
	*(*int64)(unsafe.Add(a, uint32(B))) = gg
	if 0 <= c4 {
		goto a
	}
	if uint32(N) <= uint32(c3) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f + 10
	hq = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(hq)<<63 | gg
a:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c6 = base.I32_wrap_i64(gh)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c8 = c6 + c7
	t = c6
	aB = c5
	an = base.B2i32(uint32(c8) <= uint32(c5))
	aS = gh
	ao = c7
	ap = c8
	goto F
aN:
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	p = b + 48
	q = b + 32
	*(*int64)(unsafe.Add(a, uint32(q))) = fX
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(K) <= uint32(e) {
		r = 0
		goto f
	}
	L = 1
	cu = e + L
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	cv = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	fY = base.I64_extend_i32_u(cv & 127)
	*(*int64)(unsafe.Add(a, uint32(q))) = fY
	if 0 <= cv {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cu) {
		goto aO
	}
	cw = e + 2
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	cx = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	fZ = base.I64_extend_i32_u(cx&127)<<7 | fY
	*(*int64)(unsafe.Add(a, uint32(q))) = fZ
	if 0 <= cx {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cw) {
		goto aP
	}
	cy = e + 3
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	cz = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	f0 = base.I64_extend_i32_u(cz&127)<<14 | fZ
	*(*int64)(unsafe.Add(a, uint32(q))) = f0
	if 0 <= cz {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cy) {
		goto aQ
	}
	cA = e + 4
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	cB = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	f1 = base.I64_extend_i32_u(cB&127)<<21 | f0
	*(*int64)(unsafe.Add(a, uint32(q))) = f1
	if 0 <= cB {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cA) {
		goto aR
	}
	cC = e + 5
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	cD = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	f2 = base.I64_extend_i32_u(cD&127)<<28 | f1
	*(*int64)(unsafe.Add(a, uint32(q))) = f2
	if 0 <= cD {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cC) {
		goto aS
	}
	cE = e + 6
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	cF = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	f3 = base.I64_extend_i32_u(cF&127)<<35 | f2
	*(*int64)(unsafe.Add(a, uint32(q))) = f3
	if 0 <= cF {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cE) {
		goto aT
	}
	cG = e + 7
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	cH = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	f4 = base.I64_extend_i32_u(cH&127)<<42 | f3
	*(*int64)(unsafe.Add(a, uint32(q))) = f4
	if 0 <= cH {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cG) {
		goto aU
	}
	cI = e + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	f5 = base.I64_extend_i32_u(cJ&127)<<49 | f4
	*(*int64)(unsafe.Add(a, uint32(q))) = f5
	if 0 <= cJ {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cI) {
		goto aV
	}
	cK = e + 9
	*(*int32)(unsafe.Add(a, uint32(p))) = cK
	cL = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	f6 = base.I64_extend_i32_u(cL&127)<<56 | f5
	*(*int64)(unsafe.Add(a, uint32(q))) = f6
	if 0 <= cL {
		r = L
		goto f
	}
	if uint32(K) <= uint32(cK) {
		r = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 10
	cM = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cM)<<63 | f6
	r = base.B2i32(0 <= cM)
f:
	V = r
i:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	at = V
	au = q
	af = ac
	ai = av
	ag = ad
	aj = jD
	ak = G
	ah = ae
	goto k
aO:
	V = 0
	goto i
aP:
	V = 0
	goto i
aQ:
	V = 0
	goto i
aR:
	V = 0
	goto i
aS:
	V = 0
	goto i
aT:
	V = 0
	goto i
aU:
	V = 0
	goto i
aV:
	V = 0
	goto i
G:
	if an == 0 {
		goto aW
	}
	if 2147483639 <= uint32(t) {
		bQ = t
		bR = aB
		bS = an
		b3 = aS
		bT = ao
		b4 = F
		b5 = G
		bU = ap
		goto o
	}
	bn = base.B2i32(10 < uint32(t))
	goto H
aW:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(c9)
	dk = t
	bp = aB
	bq = an
	goto R
I:
	if bn != 0 {
		da = t & 2147483640
		a0 = da + 8
		a1 = da
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(aS)
	a2 = b + 32
	de = an
	goto O
K:
	m.StepsLeft = c - 1
	hu = Fn12456(m, a0)
	a = m.M
	c = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		aL = t
		aM = a0
		aN = a1
		aV = aS
		aO = ao
		aW = F
		aX = G
		aP = ap
		aQ = 0
		goto l
	}
	bo = hu
	goto L
M:
	dc = a1 - 2147483640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	dd = dc
	goto N
P:
	df = 0
	dg = base.B2i32(t == df)
	if dg == df {
		goto aX
	}
aY:
	dh = t + a2
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	di = dh
	dj = dg
	goto Q
aX:
	base.MemoryCopy(m, a2, ao, t)
	goto aY
S:
	hA = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if hA < 0 {
		goto aZ
	}
	dl = bp
a0:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	gi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	at = dm
	au = dl
	af = bq
	ai = gi
	ag = ao
	aj = F
	ak = G
	ah = ap
	goto k
aZ:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	Fn12457(m, hB)
	a = m.M
	c = m.StepsLeft
	dl = hC & 2147483647
	goto a0
U:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gk
	u = b + 48
	C = b + 32
	*(*int64)(unsafe.Add(a, uint32(C))) = gk
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(O) <= uint32(g) {
		goto b
	}
	ds = g + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	dt = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	gl = base.I64_extend_i32_u(dt & 127)
	*(*int64)(unsafe.Add(a, uint32(C))) = gl
	if 0 <= dt {
		goto b
	}
	if uint32(O) <= uint32(ds) {
		goto b
	}
	du = g + 2
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	dv = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	gm = base.I64_extend_i32_u(dv&127)<<7 | gl
	*(*int64)(unsafe.Add(a, uint32(C))) = gm
	if 0 <= dv {
		goto b
	}
	if uint32(O) <= uint32(du) {
		goto b
	}
	dw = g + 3
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	dx = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	gn = base.I64_extend_i32_u(dx&127)<<14 | gm
	*(*int64)(unsafe.Add(a, uint32(C))) = gn
	if 0 <= dx {
		goto b
	}
	if uint32(O) <= uint32(dw) {
		goto b
	}
	dy = g + 4
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	dz = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	gp = base.I64_extend_i32_u(dz&127)<<21 | gn
	*(*int64)(unsafe.Add(a, uint32(C))) = gp
	if 0 <= dz {
		goto b
	}
	if uint32(O) <= uint32(dy) {
		goto b
	}
	dA = g + 5
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	dB = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	gq = base.I64_extend_i32_u(dB&127)<<28 | gp
	*(*int64)(unsafe.Add(a, uint32(C))) = gq
	if 0 <= dB {
		goto b
	}
	if uint32(O) <= uint32(dA) {
		goto b
	}
	dC = g + 6
	*(*int32)(unsafe.Add(a, uint32(u))) = dC
	dD = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	gr = base.I64_extend_i32_u(dD&127)<<35 | gq
	*(*int64)(unsafe.Add(a, uint32(C))) = gr
	if 0 <= dD {
		goto b
	}
	if uint32(O) <= uint32(dC) {
		goto b
	}
	dE = g + 7
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	dF = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	gs = base.I64_extend_i32_u(dF&127)<<42 | gr
	*(*int64)(unsafe.Add(a, uint32(C))) = gs
	if 0 <= dF {
		goto b
	}
	if uint32(O) <= uint32(dE) {
		goto b
	}
	dG = g + 8
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	dH = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	gt = base.I64_extend_i32_u(dH&127)<<49 | gs
	*(*int64)(unsafe.Add(a, uint32(C))) = gt
	if 0 <= dH {
		goto b
	}
	if uint32(O) <= uint32(dG) {
		goto b
	}
	dI = g + 9
	*(*int32)(unsafe.Add(a, uint32(u))) = dI
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	gu = base.I64_extend_i32_u(dJ&127)<<56 | gt
	*(*int64)(unsafe.Add(a, uint32(C))) = gu
	if 0 <= dJ {
		goto b
	}
	if uint32(O) <= uint32(dI) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = g + 10
	hE = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(hE)<<63 | gu
b:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dL = base.I32_wrap_i64(gv)
	dM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dN = dL + dM
	v = dL
	aC = dK
	aq = base.B2i32(uint32(dN) <= uint32(dK))
	aT = gv
	ar = dM
	as = dN
	goto V
W:
	if aq == 0 {
		goto a1
	}
	if 2147483639 <= uint32(v) {
		bQ = v
		bR = aC
		bS = aq
		b3 = aT
		bT = ar
		b4 = F
		b5 = G
		bU = as
		goto o
	}
	br = base.B2i32(10 < uint32(v))
	goto X
a1:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(dO)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(dO)
	dZ = v
	bt = aC
	bu = aq
	goto ah
Y:
	if br != 0 {
		dP = v & 2147483640
		a3 = dP + 8
		a4 = dP
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(aT)
	a5 = b + 32
	dT = aq
	goto ae
aa:
	m.StepsLeft = c - 1
	hI = Fn12456(m, a3)
	a = m.M
	c = m.StepsLeft
	dQ = 1
	hJ = m.G1
	if hJ == dQ {
		aL = v
		aM = a3
		aN = a4
		aV = aT
		aO = ar
		aW = F
		aX = G
		aP = as
		aQ = dQ
		goto l
	}
	bs = hI
	goto ab
ac:
	dR = a4 - 2147483640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	dS = dR
	goto ad
af:
	dU = 0
	dV = base.B2i32(v == dU)
	if dV == dU {
		goto a2
	}
a3:
	dW = v + a5
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dX = dW
	dY = dV
	goto ag
a2:
	base.MemoryCopy(m, a5, ar, v)
	goto a3
ai:
	hO = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if hO < 0 {
		goto a4
	}
	d0 = bt
a5:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d1
	gw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gw
	at = d1
	au = d0
	af = bu
	ai = gw
	ag = ar
	aj = F
	ak = G
	ah = as
	goto k
a4:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	Fn12457(m, hP)
	a = m.M
	c = m.StepsLeft
	d0 = hQ & 2147483647
	goto a5
ak:
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gx
	w = b + 48
	x = b + 32
	*(*int64)(unsafe.Add(a, uint32(x))) = gx
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	P = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(P) <= uint32(h) {
		y = 0
		goto g
	}
	Q = 1
	d4 = h + Q
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	gy = base.I64_extend_i32_u(d5 & 127)
	*(*int64)(unsafe.Add(a, uint32(x))) = gy
	if 0 <= d5 {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(d4) {
		goto a6
	}
	d6 = h + 2
	*(*int32)(unsafe.Add(a, uint32(w))) = d6
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	gz = base.I64_extend_i32_u(d7&127)<<7 | gy
	*(*int64)(unsafe.Add(a, uint32(x))) = gz
	if 0 <= d7 {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(d6) {
		goto a7
	}
	d8 = h + 3
	*(*int32)(unsafe.Add(a, uint32(w))) = d8
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	gA = base.I64_extend_i32_u(d9&127)<<14 | gz
	*(*int64)(unsafe.Add(a, uint32(x))) = gA
	if 0 <= d9 {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(d8) {
		goto a8
	}
	ea = h + 4
	*(*int32)(unsafe.Add(a, uint32(w))) = ea
	eb = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	gB = base.I64_extend_i32_u(eb&127)<<21 | gA
	*(*int64)(unsafe.Add(a, uint32(x))) = gB
	if 0 <= eb {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(ea) {
		goto a9
	}
	ec = h + 5
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	ed = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	gC = base.I64_extend_i32_u(ed&127)<<28 | gB
	*(*int64)(unsafe.Add(a, uint32(x))) = gC
	if 0 <= ed {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(ec) {
		goto ba
	}
	ee = h + 6
	*(*int32)(unsafe.Add(a, uint32(w))) = ee
	ef = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	gD = base.I64_extend_i32_u(ef&127)<<35 | gC
	*(*int64)(unsafe.Add(a, uint32(x))) = gD
	if 0 <= ef {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(ee) {
		goto bb
	}
	eg = h + 7
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	eh = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	gE = base.I64_extend_i32_u(eh&127)<<42 | gD
	*(*int64)(unsafe.Add(a, uint32(x))) = gE
	if 0 <= eh {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(eg) {
		goto bc
	}
	ei = h + 8
	*(*int32)(unsafe.Add(a, uint32(w))) = ei
	ej = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	gF = base.I64_extend_i32_u(ej&127)<<49 | gE
	*(*int64)(unsafe.Add(a, uint32(x))) = gF
	if 0 <= ej {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(ei) {
		goto bd
	}
	ek = h + 9
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	el = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	gG = base.I64_extend_i32_u(el&127)<<56 | gF
	*(*int64)(unsafe.Add(a, uint32(x))) = gG
	if 0 <= el {
		y = Q
		goto g
	}
	if uint32(P) <= uint32(ek) {
		y = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h + 10
	em = int32(*(*int8)(unsafe.Add(a, uint32(h)+9)))
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(em)<<63 | gG
	y = base.B2i32(0 <= em)
g:
	W = y
j:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	at = W
	au = x
	af = bv
	ai = b0
	ag = bw
	aj = F
	ak = jE
	ah = bx
	goto k
a6:
	W = 0
	goto j
a7:
	W = 0
	goto j
a8:
	W = 0
	goto j
a9:
	W = 0
	goto j
ba:
	W = 0
	goto j
bb:
	W = 0
	goto j
bc:
	W = 0
	goto j
bd:
	W = 0
	goto j
am:
	switch by {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	default:
	case 5:
		goto bh
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD = h0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bC = aD
bi:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eY = base.B2i32(uint32(bC) <= uint32(aE))
	if uint32(bC) <= uint32(aE) {
		at = eY
		au = aE
		af = bz
		ai = b1
		ag = bA
		aj = F
		ak = G
		ah = bB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	eZ = eY
	e0 = aE
	goto an
bh:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aD = hZ + 4
	goto m
bg:
	gR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gR
	A = b + 48
	E = b + 32
	*(*int64)(unsafe.Add(a, uint32(E))) = gR
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	S = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(S) <= uint32(j) {
		goto c
	}
	eG = j + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	eH = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	gS = base.I64_extend_i32_u(eH & 127)
	*(*int64)(unsafe.Add(a, uint32(E))) = gS
	if 0 <= eH {
		goto c
	}
	if uint32(S) <= uint32(eG) {
		goto c
	}
	eI = j + 2
	*(*int32)(unsafe.Add(a, uint32(A))) = eI
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	gT = base.I64_extend_i32_u(eJ&127)<<7 | gS
	*(*int64)(unsafe.Add(a, uint32(E))) = gT
	if 0 <= eJ {
		goto c
	}
	if uint32(S) <= uint32(eI) {
		goto c
	}
	eK = j + 3
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	eL = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	gU = base.I64_extend_i32_u(eL&127)<<14 | gT
	*(*int64)(unsafe.Add(a, uint32(E))) = gU
	if 0 <= eL {
		goto c
	}
	if uint32(S) <= uint32(eK) {
		goto c
	}
	eM = j + 4
	*(*int32)(unsafe.Add(a, uint32(A))) = eM
	eN = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	gV = base.I64_extend_i32_u(eN&127)<<21 | gU
	*(*int64)(unsafe.Add(a, uint32(E))) = gV
	if 0 <= eN {
		goto c
	}
	if uint32(S) <= uint32(eM) {
		goto c
	}
	eO = j + 5
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	eP = int32(*(*int8)(unsafe.Add(a, uint32(j)+4)))
	gW = base.I64_extend_i32_u(eP&127)<<28 | gV
	*(*int64)(unsafe.Add(a, uint32(E))) = gW
	if 0 <= eP {
		goto c
	}
	if uint32(S) <= uint32(eO) {
		goto c
	}
	eQ = j + 6
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	eR = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	gX = base.I64_extend_i32_u(eR&127)<<35 | gW
	*(*int64)(unsafe.Add(a, uint32(E))) = gX
	if 0 <= eR {
		goto c
	}
	if uint32(S) <= uint32(eQ) {
		goto c
	}
	eS = j + 7
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	eT = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	gY = base.I64_extend_i32_u(eT&127)<<42 | gX
	*(*int64)(unsafe.Add(a, uint32(E))) = gY
	if 0 <= eT {
		goto c
	}
	if uint32(S) <= uint32(eS) {
		goto c
	}
	eU = j + 8
	*(*int32)(unsafe.Add(a, uint32(A))) = eU
	eV = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	gZ = base.I64_extend_i32_u(eV&127)<<49 | gY
	*(*int64)(unsafe.Add(a, uint32(E))) = gZ
	if 0 <= eV {
		goto c
	}
	if uint32(S) <= uint32(eU) {
		goto c
	}
	eW = j + 9
	*(*int32)(unsafe.Add(a, uint32(A))) = eW
	eX = int32(*(*int8)(unsafe.Add(a, uint32(j)+8)))
	g0 = base.I64_extend_i32_u(eX&127)<<56 | gZ
	*(*int64)(unsafe.Add(a, uint32(E))) = g0
	if 0 <= eX {
		goto c
	}
	if uint32(S) <= uint32(eW) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = j + 10
	hW = int32(*(*int8)(unsafe.Add(a, uint32(j)+9)))
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(hW)<<63 | g0
c:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = hX + hY
	goto m
bf:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aD = hV + 8
	goto m
be:
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gH
	z = b + 48
	D = b + 32
	*(*int64)(unsafe.Add(a, uint32(D))) = gH
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(R) <= uint32(i) {
		goto d
	}
	eo = i + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	ep = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	gI = base.I64_extend_i32_u(ep & 127)
	*(*int64)(unsafe.Add(a, uint32(D))) = gI
	if 0 <= ep {
		goto d
	}
	if uint32(R) <= uint32(eo) {
		goto d
	}
	eq = i + 2
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	er = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	gJ = base.I64_extend_i32_u(er&127)<<7 | gI
	*(*int64)(unsafe.Add(a, uint32(D))) = gJ
	if 0 <= er {
		goto d
	}
	if uint32(R) <= uint32(eq) {
		goto d
	}
	es = i + 3
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	et = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	gK = base.I64_extend_i32_u(et&127)<<14 | gJ
	*(*int64)(unsafe.Add(a, uint32(D))) = gK
	if 0 <= et {
		goto d
	}
	if uint32(R) <= uint32(es) {
		goto d
	}
	eu = i + 4
	*(*int32)(unsafe.Add(a, uint32(z))) = eu
	ev = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	gL = base.I64_extend_i32_u(ev&127)<<21 | gK
	*(*int64)(unsafe.Add(a, uint32(D))) = gL
	if 0 <= ev {
		goto d
	}
	if uint32(R) <= uint32(eu) {
		goto d
	}
	ew = i + 5
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	ex = int32(*(*int8)(unsafe.Add(a, uint32(i)+4)))
	gM = base.I64_extend_i32_u(ex&127)<<28 | gL
	*(*int64)(unsafe.Add(a, uint32(D))) = gM
	if 0 <= ex {
		goto d
	}
	if uint32(R) <= uint32(ew) {
		goto d
	}
	ey = i + 6
	*(*int32)(unsafe.Add(a, uint32(z))) = ey
	ez = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	gN = base.I64_extend_i32_u(ez&127)<<35 | gM
	*(*int64)(unsafe.Add(a, uint32(D))) = gN
	if 0 <= ez {
		goto d
	}
	if uint32(R) <= uint32(ey) {
		goto d
	}
	eA = i + 7
	*(*int32)(unsafe.Add(a, uint32(z))) = eA
	eB = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	gO = base.I64_extend_i32_u(eB&127)<<42 | gN
	*(*int64)(unsafe.Add(a, uint32(D))) = gO
	if 0 <= eB {
		goto d
	}
	if uint32(R) <= uint32(eA) {
		goto d
	}
	eC = i + 8
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	eD = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	gP = base.I64_extend_i32_u(eD&127)<<49 | gO
	*(*int64)(unsafe.Add(a, uint32(D))) = gP
	if 0 <= eD {
		goto d
	}
	if uint32(R) <= uint32(eC) {
		goto d
	}
	eE = i + 9
	*(*int32)(unsafe.Add(a, uint32(z))) = eE
	eF = int32(*(*int8)(unsafe.Add(a, uint32(i)+8)))
	gQ = base.I64_extend_i32_u(eF&127)<<56 | gP
	*(*int64)(unsafe.Add(a, uint32(D))) = gQ
	if 0 <= eF {
		goto d
	}
	if uint32(R) <= uint32(eE) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = i + 10
	hT = int32(*(*int8)(unsafe.Add(a, uint32(i)+9)))
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_extend_i32_u(hT)<<63 | gQ
d:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = hU
	goto bi
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e2 = base.B2i32(uint32(e1) < uint32(a6))
	if uint32(e1) < uint32(a6) {
		b7 = e2
		b8 = a6
		ac = af
		bZ = ai
		ad = ag
		F = aj
		G = ak
		ae = ah
		goto B
	}
	e3 = e2
	e4 = a6
	goto ap
aq:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if h4 < 0 {
		goto bj
	}
	e5 = b + 80
bk:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if h6 < 0 {
		goto bl
	}
	e6 = b - -64
bm:
	a7 = b + 32
	aH = e5
	aI = e6
	goto ar
bj:
	e5 = h3
	goto bk
bl:
	e6 = h5
	goto bm
as:
	m.StepsLeft = c - 1
	Fn52(m, a7, aw, aH, aI, ax)
	a = m.M
	c = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		aL = a7
		aM = aH
		aN = aF
		aV = aU
		aO = aI
		aW = aw
		aX = ax
		aP = aG
		aQ = 2
		goto l
	}
	goto at
au:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	ia = int32(*(*int8)(unsafe.Add(a, uint32(b)+43)))
	a8 = base.B2i32(ia < e7)
	goto av
aw:
	if a8 != 0 {
		id = *(*int32)(unsafe.Add(a, uint32(b)+32))
		ie = *(*int32)(unsafe.Add(a, uint32(b)+36))
		a9 = b + 8
		ba = id
		bb = ie
		goto ax
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ic
	jF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jF
	fn = a8
	fo = aH
	fp = aI
	goto aA
ay:
	bG = 0
	ih = m.G1
	if ih == 2 {
		goto bn
	}
	X = a9
	bH = ba
	Z = bb
	e8 = bG
	bc = bG
bo:
	ir = m.G1
	if ir == 2 {
		goto bp
	}
	bI = bG
bq:
	iy = m.G1
	if iy != 0 {
		goto br
	}
	bd = base.B2i32(2147483639 <= uint32(Z))
bs:
	iz = m.G1
	if iz == 0 {
		goto bt
	}
	be = bd
bu:
	iA = m.G1
	if iA == 0 {
		goto bv
	}
	bf = be
	bg = bc
bw:
	iB = m.G1
	fa = 0
	if base.B2i32(iB == fa)|base.B2i32(bI == fa) != 0 {
		goto bx
	}
	bh = bf
by:
	iE = m.G1
	if iE == 0 {
		goto bz
	}
	fb = X
bA:
	bJ = fb
	fc = bh
	fd = bg
bB:
	iF = m.G1
	if iF == 0 {
		goto bC
	}
	ff = bJ
	fg = fc
	fh = fd
bD:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(bI == 1) != 0 {
		goto bE
	}
bF:
	iI = m.G1
	if iI == 0 {
		goto bG
	}
p:
	iS = m.G1
	if iS == 1 {
		aL = a9
		aM = ba
		aN = aF
		aV = aU
		aO = bb
		aW = aw
		aX = ax
		aP = aG
		aQ = 3
		goto l
	}
	goto az
bn:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 20
	il = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(aJ)))
	in = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	io = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	X = im
	bH = iq
	Z = in
	e8 = io
	bc = ip
	goto bo
q:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = fm
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = fl
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	goto p
bp:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	bI = ix
	goto bq
br:
	bd = e8
	goto bs
bt:
	if bd != 0 {
		ff = X
		fg = bd
		fh = bc
		goto bD
	}
	be = base.B2i32(10 < uint32(Z))
	goto bu
bv:
	if be != 0 {
		e9 = Z & 2147483640
		bf = e9 + 8
		bg = e9
		goto bw
	}
	*(*uint8)(unsafe.Add(a, uint32(X)+11)) = uint8(Z)
	bJ = X
	fc = be
	fd = bc
	goto bB
bx:
	m.StepsLeft = c - 1
	iC = Fn12456(m, bf)
	a = m.M
	c = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		fj = X
		fk = bf
		fl = bg
		fm = 0
		goto q
	}
	bh = iC
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bg - 2147483640
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(X))) = bh
	fb = bh
	goto bA
bC:
	fe = Z + 1
	if fe != 0 {
		goto bH
	}
bI:
	goto p
bH:
	base.MemoryCopy(m, bJ, bH, fe)
	goto bI
bE:
	m.StepsLeft = c - 1
	Fn44(m)
	a = m.M
	c = m.StepsLeft
	fi = 1
	iH = m.G1
	if iH == fi {
		fj = ff
		fk = fg
		fl = fh
		fm = fi
		goto q
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	k = b + 20
	aa = b + 8
	iU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(aa)+11)))
	if fq < 0 {
		goto bJ
	}
	fr = fq
bK:
	if fr != 0 {
		goto bL
	}
bM:
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(b)+19)))
	if i1 < 0 {
		goto bN
	}
bO:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fE == 0 {
		goto bP
	}
	b2 = base.I64_extend_i32_u(fE) | base.I64_extend_i32_u(bP)<<32
r:
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(b)+43)))
	if i3 < 0 {
		goto bQ
	}
bR:
	i5 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if i5 < 0 {
		goto bS
	}
bT:
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if i7 < 0 {
		goto bU
	}
bV:
	m.G0 = b + 96
	m.StepsLeft = c
	return b2
bJ:
	fr = iU
	goto bK
bL:
	m.StepsLeft = c - 1
	Fn42(m, k, base.I64_extend_i32_u(int32(1))<<3|2)
	a = m.M
	c = m.StepsLeft
	iV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fs = int32(*(*int8)(unsafe.Add(a, uint32(aa)+11)))
	if fs < 0 {
		goto bW
	}
	ft = fs
bX:
	m.StepsLeft = c - 1
	Fn42(m, k, base.I64_extend_i32_u(ft))
	a = m.M
	c = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(aa)+11)))
	iX = base.B2i32(bi < 0)
	if bi < 0 {
		goto bY
	}
	ab = bi
bZ:
	iY = *(*int32)(unsafe.Add(a, uint32(aa)))
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if bK != 0 {
		goto b0
	}
	fB = 128
	if ab <= fB {
		goto b1
	}
	bM = ab
b2:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bM
	m.StepsLeft = c - 1
	fC = Fn12741(m, bM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bN = fC
	bO = iZ
s:
	if ab != 0 {
		goto b3
	}
b4:
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i0 + ab
	goto bM
bW:
	ft = iV
	goto bX
bY:
	ab = iW
	goto bZ
b0:
	fu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fv+ab <= fu {
		bN = bK
		bO = fv
		goto s
	}
	fw = fu
	fx = bK
b5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fy = fw << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fy
	m.StepsLeft = c - 1
	bL = Fn12747(m, fx, fy)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	fz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fz < fA+ab {
		fw = fz
		fx = bL
		goto b5
	}
	bN = bL
	bO = fA
	goto s
b1:
	bM = fB
	goto b2
b3:
	if bi < 0 {
		goto b6
	}
	fD = aa
b7:
	base.MemoryCopy(m, bN+bO, fD, ab)
	goto b4
b6:
	fD = iY
	goto b7
bN:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn12457(m, i2)
	a = m.M
	c = m.StepsLeft
	goto bO
bP:
	g1 = 0
	if bP == 0 {
		b2 = g1
		goto r
	}
	m.StepsLeft = c - 1
	Fn12745(m, bP)
	a = m.M
	c = m.StepsLeft
	b2 = g1
	goto r
bQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn12457(m, i4)
	a = m.M
	c = m.StepsLeft
	goto bR
bS:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn12457(m, i6)
	a = m.M
	c = m.StepsLeft
	goto bT
bU:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn12457(m, i8)
	a = m.M
	c = m.StepsLeft
	goto bV
aC:
	fF = 0
	ja = m.G1
	jb = m.G1
	if jb == 2 {
		goto b8
	}
	fG = fF
b9:
	if base.B2i32(ja == fF)|base.B2i32(fG == 0) != 0 {
		goto ca
	}
cb:
	jj = m.G1
	if jj == 0 {
		goto cc
	}
cd:
	jp = m.G1
	if jp == 1 {
		aL = bQ
		aM = bR
		aN = bS
		aV = b3
		aO = bT
		aW = b4
		aX = b5
		aP = bU
		aQ = 4
		goto l
	}
	goto aD
ce:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = 0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	goto cd
b8:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	fG = jh
	goto b9
ca:
	m.StepsLeft = c - 1
	Fn50(m, 25249597)
	a = m.M
	c = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, fR, fS, fT, fU, fV, u, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, o, bG, d, da, db, dc, dd, de, df, dg, bH, f7, f8, f9 int32
	var ga, gb, gc, gd, e, ge, gf, dh, aK, gg, di, bI, gh, bJ, gi, gj int32
	var gk, gl, bK, c, K, r, I, s, aj, gm, gn, dj, gp, aL, aM, gq int32
	var dk, gr, dl, dm, gs, gt, gu, dn, bL, gv, do, gw, gx, gy, dp, dq int32
	var f, bM, gz, gA, dr, ak, ds, dt, gB, al, gC, gD, gE, gF, gG, U int32
	var gH, gI, gJ, gK, gL, gM, x, V, bN, du, dv, bO, gN, gO, gP, gQ int32
	var gR, gS, gT, bP, gU, gV, bQ, gW, W, aN, gX, dw, gY, dx, gZ, g0 int32
	var bR, g1, am, g2, dy, g3, g4, dz, dA, L, bS, bT, g5, g6, g7, dB int32
	var aO, dC, dD, g8, dE, g9, ha, hb, dF, dG, hc, hd, he, hf, dH, dI int32
	var dJ, dK, hg, hh, hi, hj, hk, hl, X, hm, hn, ho, dL, hp, hq, hr int32
	var bU, aP, hs, ht, bV, hu, aQ, an, hv, bW, aR, bX, aS, aT, N, hw int32
	var bY, hx, hy, hz, hA, hB, aU, hC, hD, hE, hF, aV, bZ, b0, b1, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, dM, dN, hO, hP, dO, hQ, hR, hS, hT int32
	var hU, hV, hW, aW, hX, hY, hZ, dP, h0, v, h1, h2, dQ, dR, ao, b2 int32
	var J, O, b3, P, h3, h4, aX, h5, dS, h6, aY, h7, h8, h9, ia, ib int32
	var aZ, ic, id, ie, ig, Y, dT, dU, dV, ih, ii, ij, ik, il, im, in int32
	var b4, io, ip, dW, iq, b5, ap, ir, is, it, iu, iv, iw, ix, aq, b6 int32
	var iy, dX, iz, dY, iA, iB, b7, iC, b8, iD, iE, iF, b9, iG, iH, iI int32
	var dZ, d0, iJ, iK, iL, iM, iN, iO, a0, iP, iQ, iR, iS, iT, a1, d1 int32
	var d2, a2, a3, iU, a4, iV, iW, iX, iY, iZ, a5, i0, i1, i2, i3, ar int32
	var d3, d4, ca, i4, i5, i6, i7, i8, i9, ja, cb, jb, jc, d5, jd, a6 int32
	var E, je, d6, cc, jf, jg, Q, jh, cd, ji, jj, ce, jk, d7, d8, cf int32
	var cg, jl, d9, jm, jn, ea, jo, eb, ec, ed, ee, jp, jq, jr, js, jt int32
	var ju, a7, jv, jw, jx, ef, jy, ch, jz, y, R, as, ci, at, jA, jB int32
	var au, jC, eg, jD, a8, jE, jF, jG, jH, jI, a9, jJ, jK, jL, jM, Z int32
	var eh, ei, ej, jN, jO, jP, jQ, jR, jS, jT, cj, jU, jV, ek, jW, ck int32
	var av, jX, jY, jZ, j0, j1, j2, j3, aw, cl, j4, el, j5, em, j6, j7 int32
	var cm, j8, cn, j9, ka, kb, co, kc, kd, ke, en, eo, kf, kg, kh, ki int32
	var kj, kk, ba, kl, km, kn, ko, kp, ax, kq, cp, kr, ks, ep, bb, kt int32
	var cq, eq, ku, kv, cr, er, kw, kx, cs, es, ky, kz, et, bc, kA, ct int32
	var cu, bd, be, cv, bf, bg, kB, kC, eu, ev, ew, ay, az, bh, aA, bi int32
	var kD, bj, kE, kF, kG, kH, kI, bk, kJ, kK, kL, kM, aa, ex, ey, ez int32
	var kN, kO, kP, kQ, kR, kS, kT, cw, kU, kV, eA, kW, cx, aB, kX, kY int32
	var kZ, k0, k1, k2, k3, aC, cy, k4, eB, k5, eC, k6, k7, cz, k8, cA int32
	var k9, la, lb, cB, lc, ld, le, eD, eE, lf, lg, lh, li, lj, lk, bl int32
	var ll, lm, ln, lo, lp, lq, lr, eF, ls, eG, p, bm, q, aD, t, lt int32
	var lu, aE, lv, eH, lw, bn, lx, ly, lz, lA, lB, bo, lC, lD, lE, lF int32
	var F, eI, eJ, cC, lG, lH, lI, lJ, lK, lL, lM, cD, lN, lO, eK, eL int32
	var bp, cE, lP, eM, cF, lQ, eN, lR, lS, cG, lT, eO, lU, lV, lW, lX int32
	var eP, bq, cH, cI, lY, lZ, eQ, l3, cJ, l4, l5, eR, eS, eT, eU, l6 int32
	var l7, l8, l9, ma, mb, br, mc, md, me, eV, mf, eW, aF, mg, z, mh int32
	var eX, mi, bs, mj, eY, eZ, e0, cK, mk, e1, ml, mm, e2, G, bt, mn int32
	var mo, mp, A, mq, e3, mr, ms, mt, mu, e4, mv, mw, mx, bu, my, mz int32
	var mA, bv, mB, aG, mC, mD, mE, mF, mG, ab, mH, mI, mJ, mK, mL, mM int32
	var B, ac, cL, e5, e6, cM, mN, mO, mP, mQ, mR, mS, mT, cN, mU, mV int32
	var cO, mW, ad, bw, mX, e7, mY, e8, mZ, m0, cP, m1, aH, m2, e9, m3 int32
	var m4, fa, fb, S, cQ, cR, m5, m6, m7, fc, bx, fd, fe, m8, ff, m9 int32
	var na, nb, fg, fh, nc, nd, ne, nf, fi, fj, fk, fl, ng, nh, ni, nj int32
	var nk, nl, ae, nm, nn, no, np, fm, nq, nr, fn, ns, by, fo, fp, nt int32
	var fq, nu, nv, nw, fr, cS, nx, ny, nz, nA, nB, bz, nC, nD, nE, bA int32
	var nF, aI, nG, nH, nI, nJ, nK, af, nL, nM, nN, nO, nP, nQ, C, ag int32
	var cT, fs, ft, cU, nR, nS, nT, nU, nV, nW, nX, cV, nY, nZ, cW, n0 int32
	var ah, bB, n1, fu, n2, fv, n3, n4, cX, n5, aJ, n6, fw, n7, n8, fx int32
	var fy, T, cY, cZ, n9, oa, ob, fz, bC, fA, fB, oc, fC, od, oe, of int32
	var fD, fE, og, oh, oi, oj, fF, fG, fH, fI, ok, ol, om, on, oo, op int32
	var ai, oq, or, os, ot, c0, ou, fJ, ov, ow, H, c1, c2, c3, c4, ox int32
	var oy, oz, oA, fK, fL, oB, bD, oC, oD, oE, oF, oG, oH, c5, oI, oJ int32
	var oK, c6, bE, bF, oL, oM, oN, oO, oP, oQ, oR, c7, oS, oT, fM, oU int32
	var fN, oV, oW, c8, oX, fO, oY, oZ, fP, fQ, o0, o1, o2, o3, o4, o5 int32
	var c9, o6, o7, o8, o9, pa, g, h, i, j, k, l, n, pb, pc, pd int32
	var pe, pf, pg, w, ph, pi, pj int32
	_, _, _ = iG, kc, lc
	D = 0
	fR = m.G1
	if fR == 2 {
		goto R
	}
	o = l0
	bG = l1
	d = l2
	da = D
	db = D
	dc = D
	dd = D
	de = D
	df = D
	dg = D
	bH = D
S:
	f7 = m.G1
	if f7 == 2 {
		goto T
	}
	e = D
U:
	ge = m.G1
	if ge == 0 {
		goto V
	}
	bK = da
	c = db
	K = dc
	r = dd
	I = de
	s = df
	aj = dg
W:
	gm = m.G1
	if gm == 0 {
		goto X
	}
	aL = bK
	aM = bH
Y:
	gq = m.G1
	if aM != 0 {
		goto Z
	}
	dk = 1
aa:
	if dk != 0 {
		goto ab
	}
	bL = aL
ac:
	gv = m.G1
	if gv != 0 {
		goto ad
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gw = 44
	*(*uint8)(unsafe.Add(a, uint32(do+bL))) = uint8(gw)
	gx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gx + 1
	gy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dp = do
	dq = gy
ae:
	f = dp
	bM = dq
af:
	gz = m.G1
	gA = m.G1
	if gA != 0 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ak = dr
	ds = base.B2i32(dr == 0)
ah:
	if ds != 0 {
		goto ai
	}
	dt = 1
aj:
	if dt == 0 {
		bV = ak
		goto i
	}
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	aP = ak
an:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(e == 2) != 0 {
		goto ao
	}
ap:
	bV = aP
i:
	hu = m.G1
	if hu == 0 {
		goto aq
	}
	aQ = bV
	an = K
ar:
	hv = m.G1
	if hv == 0 {
		goto as
	}
	aS = o
	aT = aQ
	N = an
at:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(e == 3) != 0 {
		goto au
	}
	v = aS
av:
	h1 = m.G1
	if h1 == 0 {
		goto aw
	}
	J = v
	O = aT
	b3 = N
	P = s
j:
	h3 = m.G1
	if h3 == 0 {
		goto ax
	}
	aX = b3
ay:
	h5 = m.G1
	if aX != 0 {
		goto az
	}
	dS = 1
aA:
	if dS != 0 {
		goto aB
	}
aC:
	iT = m.G1
	if iT == 0 {
		goto aD
	}
	a2 = d
	a3 = aX
aE:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 5) != 0 {
		goto aF
	}
	ch = J
aG:
	jz = m.G1
	if jz == 0 {
		p = ch
		bm = a2
		q = O
		aD = a3
		t = P
		goto b
	}
	y = ch
	R = a2
	as = O
	ci = a3
	at = P
k:
	jA = m.G1
	if jA == 0 {
		goto aH
	}
	au = ci
aI:
	jC = m.G1
	if au != 0 {
		goto aJ
	}
	eg = 1
aK:
	if eg != 0 {
		goto aL
	}
aM:
	kp = m.G1
	if kp == 0 {
		goto aN
	}
	bd = y
	be = R
	cv = as
	bf = au
	bg = at
l:
	kB = m.G1
	if kB == 0 {
		goto aO
	}
	ew = cv
aP:
	ay = bd
	az = be
	bh = ew
	aA = bf
	bi = bg
aQ:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(e == 7) != 0 {
		goto aR
	}
aS:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(e == 8) != 0 {
		goto aT
	}
	eF = ay
aU:
	ls = m.G1
	if ls != 0 {
		goto aV
	}
	eG = aA
aW:
	p = eF
	bm = az
	q = eG
	aD = aA
	t = bi
b:
	lt = m.G1
	if lt == 0 {
		goto aX
	}
	aE = bm
aY:
	lv = m.G1
	if aE != 0 {
		goto aZ
	}
	eH = 1
a0:
	if eH != 0 {
		goto a1
	}
	aF = aE
a2:
	mg = m.G1
	if mg != 0 {
		goto a3
	}
	z = base.B2i32(aF == 1048576)
a4:
	mh = m.G1
	if mh == 0 {
		goto a5
	}
	cK = aF
a6:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(e == 10) != 0 {
		goto a7
	}
	e2 = p
a8:
	G = e2
	bt = cK
c:
	mn = m.G1
	if mn == 0 {
		goto a9
	}
	A = bt
ba:
	mq = m.G1
	if A != 0 {
		goto bb
	}
	e3 = 1
bc:
	if e3 != 0 {
		goto bd
	}
be:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(e == 12) != 0 {
		goto bf
	}
m:
	mw = m.G1
	if mw == 0 {
		goto bg
	}
	bu = G
bh:
	my = m.G1
	if my == 0 {
		goto bi
	}
	bv = bu
bj:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 13) != 0 {
		goto bk
	}
bl:
	fm = bv
bm:
	nq = m.G1
	nr = m.G1
	if nr != 0 {
		goto bn
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = fn
	fo = base.B2i32(fn != ns)
bo:
	if fo != 0 {
		goto bp
	}
	fp = 1
bq:
	if fp != 0 {
		goto br
	}
	cS = by
bs:
	nx = m.G1
	if nx == 0 {
		goto bt
	}
	bz = cS
bu:
	nC = m.G1
	if nC == 0 {
		goto bv
	}
	bA = bz
bw:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(e == 15) != 0 {
		goto bx
	}
by:
	c0 = bA
bz:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(e == 16) != 0 {
		goto bA
	}
bB:
	ow = m.G1
	if ow == 0 {
		goto bC
	}
	H = c0
	c1 = A
	c2 = q
	c3 = z
	c4 = t
n:
	ox = m.G1
	if ox == 0 {
		goto bD
	}
bE:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(e == 17) != 0 {
		goto bF
	}
bG:
	pa = m.G1
	if pa == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 44
	fV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(u)))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = fW
	bG = f6
	d = fX
	da = fY
	db = fZ
	dc = f0
	dd = f1
	de = f2
	df = f3
	dg = f4
	bH = f5
	goto S
a:
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = n
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 4
	pg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = l
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 44
	m.StepsLeft = b
	return 0
T:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	e = gd
	goto U
V:
	gf = m.G0
	dh = gf - 16
	m.G0 = dh
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == 0 {
		goto o
	}
	if o&3 != 0 {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	bJ = gg & 31
p:
	gi = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aK)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bK = base.B2i32(gl != 1)
	c = gk
	K = bJ
	r = aK
	I = dh
	s = gi
	aj = gj
	goto W
o:
	di = 1
	bI = base.I32_rotl(o, int32(31))
	if base.B2i32(uint32(bI) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bI)%32))&di) == 0 {
		bJ = o&di | 20
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[0])))
	bJ = gh
	goto p
X:
	if bK != 0 {
		dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
		gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aL = dj
		aM = base.B2i32(dj != gp)
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(gn)
	f = bH
	bM = aj
	goto af
Z:
	dk = gq
	goto aa
ab:
	gr = m.G1
	dl = 0
	if base.B2i32(gr == dl)|base.B2i32(e == dl) != 0 {
		goto bI
	}
bJ:
	gt = m.G1
	if gt != 0 {
		goto bK
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = gu
bL:
	bL = dn
	goto ac
bI:
	dm = 1
	m.StepsLeft = b - 1
	Fn227(m, c, dm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == dm {
		g = o
		h = d
		i = aL
		j = K
		k = s
		l = aM
		n = 0
		goto a
	}
	goto bJ
bK:
	dn = aL
	goto bL
ad:
	dp = aM
	dq = bL
	goto ae
ag:
	ak = bM
	ds = f
	goto ah
ai:
	dt = gz
	goto aj
ak:
	al = 0
	gC = m.G1
	if gC == 2 {
		goto bM
	}
	x = c
	V = ak
	bN = al
	du = al
	dv = al
	bO = al
bN:
	gN = m.G1
	if gN == 2 {
		goto bO
	}
	bP = al
bP:
	gU = m.G1
	if gU == 0 {
		goto bQ
	}
	W = du
	aN = dv
bR:
	gX = m.G1
	if aN != 0 {
		goto bS
	}
	dw = 1
bT:
	if dw != 0 {
		goto bU
	}
	am = V
bV:
	g2 = m.G1
	if g2 == 0 {
		goto bW
	}
	L = am
	bS = bN
	bT = aN
bX:
	g5 = m.G1
	g6 = m.G1
	if g6 != 0 {
		goto bY
	}
	if bS != 0 {
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = dB
	dC = base.B2i32(uint32(L) <= uint32(g7-dB))
bZ:
	if dC != 0 {
		goto b0
	}
	dD = 1
b1:
	if dD != 0 {
		goto b2
	}
	dG = aO
b3:
	hc = m.G1
	if hc == 0 {
		goto b4
	}
q:
	hf = m.G1
	if hf == 0 {
		goto b5
	}
r:
	dL = 1
	hp = m.G1
	if hp == dL {
		g = o
		h = d
		i = ak
		j = K
		k = s
		l = f
		n = dL
		goto a
	}
	goto al
bM:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 24
	gG = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(U)))
	gI = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(U)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	x = gH
	V = gM
	bN = gI
	du = gJ
	dv = gK
	bO = gL
	goto bN
s:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = dK
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bO
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 24
	goto r
bO:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bP = gT
	goto bP
bQ:
	gV = m.G0
	bQ = gV - 16
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = V
	gW = *(*int32)(unsafe.Add(a, uint32(x)+20))
	W = bQ
	aN = base.B2i32(gW == 0)
	goto bR
bS:
	dw = gX
	goto bT
bU:
	gY = m.G1
	dx = 0
	if base.B2i32(gY == dx)|base.B2i32(bP == dx) != 0 {
		goto b6
	}
	bR = V
b7:
	g1 = m.G1
	if g1 == 0 {
		goto b8
	}
b9:
	am = bR
	goto bV
b6:
	m.StepsLeft = b - 1
	gZ = Fn9578(m, V)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		dH = V
		dI = bN
		dJ = aN
		dK = 0
		goto s
	}
	bR = gZ
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bR
	goto b9
bW:
	dy = am + 16
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if g3&32 != 0 {
		goto ca
	}
	dz = dy
cb:
	dA = *(*int32)(unsafe.Add(a, uint32(am)+12))
	L = dA
	bS = base.B2i32(dA == 0)
	bT = dz
	goto bX
ca:
	g4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = g4
	goto cb
bY:
	aO = bS
	dC = bO
	goto bZ
b0:
	dD = g5
	goto b1
b2:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bP == 1) != 0 {
		goto cc
	}
cd:
	ha = m.G1
	if ha != 0 {
		goto ce
	}
	hb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = hb
cf:
	dG = dF
	goto b3
cc:
	m.StepsLeft = b - 1
	Fn227(m, x, L)
	a = m.M
	b = m.StepsLeft
	dE = 1
	g9 = m.G1
	if g9 == dE {
		dH = L
		dI = aO
		dJ = bT
		dK = dE
		goto s
	}
	goto cd
ce:
	dF = aO
	goto cf
b4:
	if L != 0 {
		goto cg
	}
ch:
	he = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = he + L
	goto q
cg:
	hd = *(*int32)(unsafe.Add(a, uint32(x)+16))
	base.MemoryCopy(m, hd+dG, bT, L)
	goto ch
b5:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = W + 12
	m.G0 = W + 16
	goto r
am:
	hr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(hr)))
	if bU == 0 {
		bV = bU
		goto i
	}
	aP = bU
	goto an
ao:
	m.StepsLeft = b - 1
	Fn245(m, c, aP, s)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		g = o
		h = d
		i = aP
		j = K
		k = s
		l = f
		n = 2
		goto a
	}
	goto ap
aq:
	aQ = 0
	an = K - 5
	goto ar
as:
	switch an {
	case 0:
		J = o
		O = aQ
		b3 = an
		P = s
		goto j
	default:
	case 15:
		y = o
		R = d
		as = aQ
		ci = an
		at = s
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+40)))
	if aR != 1 {
		ay = o
		az = d
		bh = bW
		aA = aR
		bi = s
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	if bX&-3 == 0 {
		H = o
		c1 = d
		c2 = bX
		c3 = aR
		c4 = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	aS = I + 8
	aT = bX
	N = aR
	goto at
au:
	bY = 2
	hx = m.G1
	if hx == bY {
		goto ci
	}
	aV = aT
	bZ = bY
	b0 = aS
	b1 = bY
cj:
	hG = m.G1
	hH = m.G1
	if hH == 2 {
		goto ck
	}
	dM = 0
cl:
	if base.B2i32(hG == 0)|base.B2i32(dM == 0) != 0 {
		goto cm
	}
	dO = aV
cn:
	hQ = m.G1
	if hQ == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h0 = m.G1
	if h0 == 1 {
		g = aS
		h = d
		i = aT
		j = N
		k = s
		l = f
		n = 3
		goto a
	}
	v = dP
	goto av
ci:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 16
	hB = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(aU)))
	hD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = hC
	bZ = hD
	b0 = hE
	b1 = hF
	goto cj
cp:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = dN
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = b1
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 16
	dP = 0
	goto t
ck:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dM = hN
	goto cl
cm:
	dN = 0
	m.StepsLeft = b - 1
	hO = Fn8105(m, aV, bZ, b0, b1, dN)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto cp
	}
	dO = hO
	goto cn
co:
	dP = dO
	goto t
aw:
	if v == 0 {
		goto u
	}
	if v&3 != 0 {
		goto u
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = h2 & 31
cq:
	b2 = 1
	switch ao - 5 {
	case 0:
		J = v
		O = b2
		b3 = N
		P = ao
		goto j
	default:
		bd = v
		be = d
		cv = b2
		bf = N
		bg = ao
		goto l
	case 15:
		y = v
		R = d
		as = b2
		ci = N
		at = ao
		goto k
	}
u:
	dQ = base.I32_rotl(v, int32(31))
	if uint32(dQ) <= 5 {
		goto cr
	}
cs:
	ao = v&1 | 20
	goto cq
cr:
	dR = int32(1) << (uint(dQ) % 32) & 43
	if dR != 0 {
		bd = v
		be = d
		cv = dR
		bf = N
		bg = s
		goto l
	}
	goto cs
ax:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = base.B2i32(h4 == 5)
	goto ay
az:
	dS = h5
	goto aA
aB:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(e == 4) != 0 {
		goto ct
	}
cu:
	goto aC
ct:
	aY = 0
	h7 = m.G1
	if h7 == 2 {
		goto cv
	}
	Y = d
	dT = aY
	dU = aY
	dV = aY
cw:
	ih = m.G1
	if ih == 2 {
		goto cx
	}
	b4 = aY
cy:
	io = m.G1
	if io == 0 {
		goto cz
	}
	b5 = dT
	ap = dU
cA:
	ir = m.G1
	if ir == 0 {
		goto cB
	}
	aq = b5
	b6 = dV
cC:
	iy = m.G1
	if aq != 0 {
		goto cD
	}
	dX = 1
cE:
	if dX != 0 {
		goto cF
	}
	b8 = aq
cG:
	iD = m.G1
	if iD == 0 {
		goto cH
	}
cI:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(b4 == 1) != 0 {
		goto cJ
	}
d:
	iI = m.G1
	if iI == 0 {
		goto cK
	}
v:
	iS = m.G1
	if iS == 1 {
		g = J
		h = d
		i = O
		j = aX
		k = P
		l = f
		n = 4
		goto a
	}
	goto cu
cv:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 16
	ib = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(aZ)))
	id = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Y = ic
	dT = ig
	dU = id
	dV = ie
	goto cw
w:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = d0
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Y
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b6
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 16
	goto v
cx:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	b4 = in
	goto cy
cz:
	ip = m.G0
	dW = ip - 16
	m.G0 = dW
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+13)))
	b5 = iq
	ap = dW
	goto cA
cB:
	if b5 != 0 {
		goto d
	}
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+13)) = uint8(is)
	it = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+8))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+36)))
	if iv != 0 {
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, _consts[1]))
	ix = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = ix
	b6 = iw
	goto cC
cD:
	dX = iy
	goto cE
cF:
	iz = m.G1
	dY = 0
	if base.B2i32(iz == dY)|base.B2i32(b4 == dY) != 0 {
		goto cL
	}
	b7 = aq
cM:
	iC = m.G1
	if iC == 0 {
		goto cN
	}
cO:
	b8 = b7
	goto cG
cL:
	m.StepsLeft = b - 1
	iA = Fn9997(m, 25247204, 18)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		dZ = aq
		d0 = 0
		goto w
	}
	b7 = iA
	goto cM
cN:
	*(*int32)(unsafe.Add(a, _consts[2])) = b7
	goto cO
cH:
	iE = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = iE
	goto cI
cJ:
	b9 = 1
	m.StepsLeft = b - 1
	iG = Fn10885(m, b6, b8, b9, ap)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == b9 {
		dZ = b8
		d0 = b9
		goto w
	}
	goto d
cK:
	m.G0 = ap + 16
	goto v
aD:
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d2 = base.B2i32(a1 == d1)
	if a1 == d1 {
		p = J
		bm = d2
		q = O
		aD = a1
		t = P
		goto b
	}
	a2 = d2
	a3 = a1
	goto aE
aF:
	a4 = 0
	iV = m.G1
	if iV == 2 {
		goto cP
	}
	ar = J
	d3 = a4
	d4 = a4
	ca = a4
cQ:
	i4 = m.G1
	if i4 == 2 {
		goto cR
	}
	cb = a4
cS:
	jb = m.G1
	if jb == 0 {
		goto cT
	}
	a6 = d3
	E = d4
cU:
	je = m.G1
	d6 = 0
	if base.B2i32(je == d6)|base.B2i32(cb == d6) != 0 {
		goto cV
	}
	Q = a6
cW:
	jh = m.G1
	if jh != 0 {
		goto cX
	}
	cd = base.B2i32(Q == 0)
cY:
	ji = m.G1
	if ji == 0 {
		goto cZ
	}
	d8 = ar
	cf = Q
	cg = cd
c0:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(cb == 1) != 0 {
		goto c1
	}
c2:
	jn = m.G1
	if jn == 0 {
		goto c3
	}
	ea = cf
c4:
	jo = m.G1
	if jo == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jy = m.G1
	if jy == 1 {
		g = J
		h = a2
		i = O
		j = a3
		k = P
		l = f
		n = 5
		goto a
	}
	ch = ef
	goto aG
cP:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 16
	iZ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i1 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ar = i0
	d3 = i3
	d4 = i1
	ca = i2
	goto cQ
y:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = ee
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = eb
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ed
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 16
	ef = 0
	goto x
cR:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	cb = ja
	goto cS
cT:
	jc = m.G0
	d5 = jc - 32
	m.G0 = d5
	jd = *(*int32)(unsafe.Add(a, _consts[4]))
	a6 = jd
	E = d5
	goto cU
cV:
	cc = 0
	m.StepsLeft = b - 1
	jf = Fn10885(m, ar, a6, cc, cc)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		eb = ar
		ec = a6
		ed = ca
		ee = cc
		goto y
	}
	Q = jf
	goto cW
cX:
	cd = ca
	goto cY
cZ:
	if cd != 0 {
		goto z
	}
	if Q&3 != 0 {
		goto z
	}
	jj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jj&31 == 5 {
		ea = Q
		goto c4
	}
z:
	m.StepsLeft = b - 1
	ce = Fn7626(m, ar)
	a = m.M
	b = m.StepsLeft
	jk = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	d7 = Fn7626(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E+16))) = d7
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 25200365
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 25250815
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	d8 = ce
	cf = d7
	cg = jk
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5083(m, cg, 25367025, E)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	jm = m.G1
	if jm == d9 {
		eb = d8
		ec = cf
		ed = cg
		ee = d9
		goto y
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.G0 = E + 32
	ef = ea
	goto x
aH:
	jB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	au = base.B2i32(jB == 20)
	goto aI
aJ:
	eg = jC
	goto aK
aL:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 6) != 0 {
		goto c6
	}
c7:
	goto aM
c6:
	a8 = 0
	jE = m.G1
	if jE == 2 {
		goto c8
	}
	Z = R
	eh = a8
	ei = a8
	ej = a8
c9:
	jN = m.G1
	if jN == 2 {
		goto da
	}
	cj = a8
db:
	jU = m.G1
	if jU == 0 {
		goto dc
	}
	ck = eh
	av = ei
dd:
	jX = m.G1
	if jX == 0 {
		goto de
	}
	aw = ck
	cl = ej
df:
	j4 = m.G1
	if aw != 0 {
		goto dg
	}
	el = 1
dh:
	if el != 0 {
		goto di
	}
	cn = aw
dj:
	j9 = m.G1
	if j9 == 0 {
		goto dk
	}
dl:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(cj == 1) != 0 {
		goto dm
	}
e:
	ke = m.G1
	if ke == 0 {
		goto dn
	}
A:
	ko = m.G1
	if ko == 1 {
		g = y
		h = R
		i = as
		j = au
		k = at
		l = f
		n = 6
		goto a
	}
	goto c7
c8:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 16
	jI = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	jK = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Z = jJ
	eh = jM
	ei = jK
	ej = jL
	goto c9
B:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = eo
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cl
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 16
	goto A
da:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	cj = jT
	goto db
dc:
	jV = m.G0
	ek = jV - 16
	m.G0 = ek
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+13)))
	ck = jW
	av = ek
	goto dd
de:
	if ck != 0 {
		goto e
	}
	jY = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+13)) = uint8(jY)
	jZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+36)))
	if j1 != 0 {
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[1]))
	j3 = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = j3
	cl = j2
	goto df
dg:
	el = j4
	goto dh
di:
	j5 = m.G1
	em = 0
	if base.B2i32(j5 == em)|base.B2i32(cj == em) != 0 {
		goto do
	}
	cm = aw
dp:
	j8 = m.G1
	if j8 == 0 {
		goto dq
	}
dr:
	cn = cm
	goto dj
do:
	m.StepsLeft = b - 1
	j6 = Fn9997(m, 25247204, 18)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		en = aw
		eo = 0
		goto B
	}
	cm = j6
	goto dp
dq:
	*(*int32)(unsafe.Add(a, _consts[2])) = cm
	goto dr
dk:
	ka = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ka
	goto dl
dm:
	co = 1
	m.StepsLeft = b - 1
	kc = Fn10885(m, cl, cn, co, av)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == co {
		en = cn
		eo = co
		goto B
	}
	goto e
dn:
	m.G0 = av + 16
	goto A
aN:
	ax = 0
	kq = m.G0
	cp = kq - 16
	if y == ax {
		goto f
	}
	if y&3 != 0 {
		goto f
	}
	kr = *(*int32)(unsafe.Add(a, uint32(y)))
	if kr&31 != 20 {
		goto f
	}
	ks = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cu = ks
C:
	p = cu
	bm = R
	q = as
	aD = au
	t = at
	goto b
f:
	if 44799 < uint32(y) {
		goto ds
	}
	ep = 8
dt:
	bb = int32(uint32(y) >> (uint(ep) % 32))
	if bb == 0 {
		ct = ax
		goto D
	}
	kt = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(kt) <= uint32(bb) {
		ct = ax
		goto D
	}
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = cq
	eq = cq + 20
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(cq+16))))
	if ku&1 == 0 {
		goto du
	}
	cr = eq
dv:
	er = int32(uint32(bb) >> 9)
	kw = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(kw) <= uint32(er) {
		bc = ax
		goto E
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(kx+er<<2)))
	if cs == 0 {
		bc = ax
		goto E
	}
	es = cs + 20
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(cs+16))))
	if ky&1 == 0 {
		goto dw
	}
	et = es
dx:
	bc = et + bb&511<<3 + 8
E:
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = cp + 12
	if bc == 0 {
		goto dy
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	ct = kA
D:
	cu = ct
	goto C
ds:
	ep = 12
	goto dt
du:
	kv = *(*int32)(unsafe.Add(a, uint32(eq)))
	cr = kv
	goto dv
dw:
	kz = *(*int32)(unsafe.Add(a, uint32(es)))
	et = kz
	goto dx
dy:
	cu = 0
	goto C
aO:
	kC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(kC)+40)))
	ev = base.B2i32(eu == 1)
	if eu == 1 {
		H = bd
		c1 = be
		c2 = ev
		c3 = bf
		c4 = bg
		goto n
	}
	ew = ev
	goto aP
aR:
	bj = 0
	kE = m.G1
	if kE == 2 {
		goto dz
	}
	aa = az
	ex = bj
	ey = bj
	ez = bj
dA:
	kN = m.G1
	if kN == 2 {
		goto dB
	}
	cw = bj
dC:
	kU = m.G1
	if kU == 0 {
		goto dD
	}
	cx = ex
	aB = ey
dE:
	kX = m.G1
	if kX == 0 {
		goto dF
	}
	aC = cx
	cy = ez
dG:
	k4 = m.G1
	if aC != 0 {
		goto dH
	}
	eB = 1
dI:
	if eB != 0 {
		goto dJ
	}
	cA = aC
dK:
	k9 = m.G1
	if k9 == 0 {
		goto dL
	}
dM:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(cw == 1) != 0 {
		goto dN
	}
g:
	le = m.G1
	if le == 0 {
		goto dO
	}
F:
	lo = m.G1
	if lo == 1 {
		g = ay
		h = az
		i = bh
		j = aA
		k = bi
		l = f
		n = 7
		goto a
	}
	goto aS
dz:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 16
	kI = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(kI)))
	kJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aa = kJ
	ex = kM
	ey = kK
	ez = kL
	goto dA
G:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = eE
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cy
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 16
	goto F
dB:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	cw = kT
	goto dC
dD:
	kV = m.G0
	eA = kV - 16
	m.G0 = eA
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+13)))
	cx = kW
	aB = eA
	goto dE
dF:
	if cx != 0 {
		goto g
	}
	kY = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+13)) = uint8(kY)
	kZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+36)))
	if k1 != 0 {
		goto g
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[1]))
	k3 = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = k3
	cy = k2
	goto dG
dH:
	eB = k4
	goto dI
dJ:
	k5 = m.G1
	eC = 0
	if base.B2i32(k5 == eC)|base.B2i32(cw == eC) != 0 {
		goto dP
	}
	cz = aC
dQ:
	k8 = m.G1
	if k8 == 0 {
		goto dR
	}
dS:
	cA = cz
	goto dK
dP:
	m.StepsLeft = b - 1
	k6 = Fn9997(m, 25247204, 18)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		eD = aC
		eE = 0
		goto G
	}
	cz = k6
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, _consts[2])) = cz
	goto dS
dL:
	la = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = la
	goto dM
dN:
	cB = 1
	m.StepsLeft = b - 1
	lc = Fn10885(m, cy, cA, cB, aB)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == cB {
		eD = cA
		eE = cB
		goto G
	}
	goto g
dO:
	m.G0 = aB + 16
	goto F
aT:
	m.StepsLeft = b - 1
	lq = Fn7667(m, ay, 5, 25250815, 25200365)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		g = ay
		h = az
		i = bh
		j = aA
		k = bi
		l = f
		n = 8
		goto a
	}
	eF = lq
	goto aU
aV:
	eG = bh
	goto aW
aX:
	lu = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = lu & 3145728
	goto aY
aZ:
	eH = lv
	goto a0
a1:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(e == 9) != 0 {
		goto dT
	}
	eW = aE
dU:
	aF = eW
	goto a2
dT:
	bn = 0
	lx = m.G1
	if lx == 2 {
		goto dV
	}
	F = p
	eI = bn
	eJ = bn
	cC = bn
dW:
	lG = m.G1
	if lG == 2 {
		goto dX
	}
	cD = bn
dY:
	lN = m.G1
	if lN == 0 {
		goto dZ
	}
	bp = eI
	cE = eJ
d0:
	lP = m.G1
	if bp != 0 {
		goto d1
	}
	eM = 1
d2:
	cF = 0
	lQ = m.G1
	if base.B2i32(lQ == cF)|base.B2i32(cD == cF) != 0 {
		goto d3
	}
	eN = cF
d4:
	if eN != 0 {
		goto d5
	}
	cG = cE
d6:
	lT = m.G1
	if lT == 0 {
		goto d7
	}
	bq = bp
	cH = cG
	cI = cC
d8:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(cD == 1) != 0 {
		goto d9
	}
	cJ = bq
ea:
	l4 = m.G1
	if l4 == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mf = m.G1
	if mf == 1 {
		g = p
		h = aE
		i = q
		j = aD
		k = t
		l = f
		n = 9
		goto a
	}
	eW = eV
	goto dU
dV:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 16
	lB = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(bo)))
	lD = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	lF = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	F = lC
	eI = lF
	eJ = lD
	cC = lE
	goto dW
I:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = eU
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(br))) = F
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = eT
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 16
	eV = 0
	goto H
dX:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	cD = lM
	goto dY
dZ:
	lO = *(*int32)(unsafe.Add(a, uint32(F)))
	eK = 127
	eL = int32(uint32(lO)>>22) & eK
	bp = base.B2i32(eL != eK)
	cE = eL
	goto d0
d1:
	eM = lP
	goto d2
d3:
	eN = eM
	goto d4
d5:
	m.StepsLeft = b - 1
	lR = Fn4608(m, F)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		eR = bp
		eS = cE
		eT = cC
		eU = 0
		goto I
	}
	cG = lR
	goto d6
d7:
	eO = F + 16
	m.StepsLeft = b - 1
	lU = Fn4615(m, cG)
	a = m.M
	b = m.StepsLeft
	lV = *(*int32)(unsafe.Add(a, uint32(F+12)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if lW&32 != 0 {
		goto ec
	}
	eP = eO
ed:
	bq = eP
	cH = lU
	cI = lV
	goto d8
ec:
	lX = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = lX
	goto ed
d9:
	m.StepsLeft = b - 1
	lZ = Fn9543(m, bq, cI, cH)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	l3 = m.G1
	if l3 == eQ {
		eR = bq
		eS = cH
		eT = cI
		eU = eQ
		goto I
	}
	cJ = lZ
	goto ea
eb:
	l5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l5&-3145729 | cJ
	eV = cJ
	goto H
a3:
	z = aD
	goto a4
a5:
	if z != 0 {
		G = p
		bt = aF
		goto c
	}
	eX = base.B2i32(aF != 2097152)
	if eX == 0 {
		goto ee
	}
	e0 = eX
ef:
	cK = e0
	goto a6
ee:
	mi = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = int32(uint32(mi)>>22) & 127
	mj = *(*int32)(unsafe.Add(a, _consts[8]))
	if bs == mj {
		G = p
		bt = bs
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, _consts[9]))
	eZ = base.B2i32(eY == bs)
	if eY == bs {
		G = p
		bt = eZ
		goto c
	}
	e0 = eZ
	goto ef
a7:
	e1 = 1
	m.StepsLeft = b - 1
	ml = Fn239(m, r, p, q, e1)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == e1 {
		g = p
		h = cK
		i = q
		j = z
		k = t
		l = f
		n = 10
		goto a
	}
	e2 = ml
	goto a8
a9:
	mo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mp = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.B2i32(mo != mp)
	goto ba
bb:
	e3 = mq
	goto bc
bd:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 11) != 0 {
		goto eg
	}
eh:
	mt = m.G1
	if mt == 0 {
		goto m
	}
	goto be
eg:
	m.StepsLeft = b - 1
	Fn237(m, c, r, G)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		g = G
		h = A
		i = q
		j = z
		k = t
		l = f
		n = 11
		goto a
	}
	goto eh
bf:
	e4 = 1
	m.StepsLeft = b - 1
	Fn225(m, c, r, G, e4)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == e4 {
		g = G
		h = A
		i = q
		j = z
		k = t
		l = f
		n = 12
		goto a
	}
	goto m
bg:
	mx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bu = base.B2i32(mx == 0)
	goto bh
bi:
	if bu != 0 {
		fm = bu
		goto bm
	}
	mz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+8))
	bv = mA
	goto bj
bk:
	aG = 0
	mC = m.G1
	if mC == 2 {
		goto ei
	}
	B = c
	ac = bv
	cL = aG
	e5 = aG
	e6 = aG
	cM = aG
ej:
	mN = m.G1
	if mN == 2 {
		goto ek
	}
	cN = aG
el:
	mU = m.G1
	if mU == 0 {
		goto em
	}
	ad = e5
	bw = e6
en:
	mX = m.G1
	if bw != 0 {
		goto eo
	}
	e7 = 1
ep:
	if e7 != 0 {
		goto eq
	}
	aH = ac
er:
	m2 = m.G1
	if m2 == 0 {
		goto es
	}
	S = aH
	cQ = cL
	cR = bw
et:
	m5 = m.G1
	m6 = m.G1
	if m6 != 0 {
		goto eu
	}
	if cQ != 0 {
		goto J
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bx = fc
	fd = base.B2i32(uint32(S) <= uint32(m7-fc))
ev:
	if fd != 0 {
		goto ew
	}
	fe = 1
ex:
	if fe != 0 {
		goto ey
	}
	fh = bx
ez:
	nc = m.G1
	if nc == 0 {
		goto eA
	}
J:
	nf = m.G1
	if nf == 0 {
		goto eB
	}
K:
	np = m.G1
	if np == 1 {
		g = bv
		h = A
		i = q
		j = z
		k = t
		l = f
		n = 13
		goto a
	}
	goto bl
ei:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 24
	mG = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(ab)))
	mI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	B = mH
	ac = mM
	cL = mI
	e5 = mJ
	e6 = mK
	cM = mL
	goto ej
L:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = fl
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cM
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 24
	goto K
ek:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	cN = mT
	goto el
em:
	mV = m.G0
	cO = mV - 16
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = ac
	mW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ad = cO
	bw = base.B2i32(mW == 0)
	goto en
eo:
	e7 = mX
	goto ep
eq:
	mY = m.G1
	e8 = 0
	if base.B2i32(mY == e8)|base.B2i32(cN == e8) != 0 {
		goto eC
	}
	cP = ac
eD:
	m1 = m.G1
	if m1 == 0 {
		goto eE
	}
eF:
	aH = cP
	goto er
eC:
	m.StepsLeft = b - 1
	mZ = Fn9578(m, ac)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		fi = ac
		fj = cL
		fk = bw
		fl = 0
		goto L
	}
	cP = mZ
	goto eD
eE:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cP
	goto eF
es:
	e9 = aH + 16
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if m3&32 != 0 {
		goto eG
	}
	fa = e9
eH:
	fb = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	S = fb
	cQ = base.B2i32(fb == 0)
	cR = fa
	goto et
eG:
	m4 = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = m4
	goto eH
eu:
	bx = cQ
	fd = cM
	goto ev
ew:
	fe = m5
	goto ex
ey:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(cN == 1) != 0 {
		goto eI
	}
eJ:
	na = m.G1
	if na != 0 {
		goto eK
	}
	nb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fg = nb
eL:
	fh = fg
	goto ez
eI:
	m.StepsLeft = b - 1
	Fn227(m, B, S)
	a = m.M
	b = m.StepsLeft
	ff = 1
	m9 = m.G1
	if m9 == ff {
		fi = S
		fj = bx
		fk = cR
		fl = ff
		goto L
	}
	goto eJ
eK:
	fg = bx
	goto eL
eA:
	if S != 0 {
		goto eM
	}
eN:
	ne = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ne + S
	goto J
eM:
	nd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, nd+fh, cR, S)
	goto eN
eB:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	m.G0 = ad + 16
	goto K
bn:
	by = fm
	fo = A
	goto bo
bp:
	fp = nq
	goto bq
br:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(e == 14) != 0 {
		goto eO
	}
eP:
	nv = m.G1
	if nv != 0 {
		goto eQ
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = nw
eR:
	cS = fr
	goto bs
eO:
	fq = 1
	m.StepsLeft = b - 1
	Fn227(m, c, fq)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == fq {
		g = by
		h = A
		i = q
		j = z
		k = t
		l = f
		n = 14
		goto a
	}
	goto eP
eQ:
	fr = by
	goto eR
bt:
	ny = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nz = 58
	*(*uint8)(unsafe.Add(a, uint32(ny+cS))) = uint8(nz)
	nA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = nA + 1
	nB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bz = base.B2i32(nB == 0)
	goto bu
bv:
	if bz != 0 {
		c0 = bz
		goto bz
	}
	nD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	bA = nE
	goto bw
bx:
	aI = 0
	nG = m.G1
	if nG == 2 {
		goto eS
	}
	C = c
	ag = bA
	cT = aI
	fs = aI
	ft = aI
	cU = aI
eT:
	nR = m.G1
	if nR == 2 {
		goto eU
	}
	cV = aI
eV:
	nY = m.G1
	if nY == 0 {
		goto eW
	}
	ah = fs
	bB = ft
eX:
	n1 = m.G1
	if bB != 0 {
		goto eY
	}
	fu = 1
eZ:
	if fu != 0 {
		goto e0
	}
	aJ = ag
e1:
	n6 = m.G1
	if n6 == 0 {
		goto e2
	}
	T = aJ
	cY = cT
	cZ = bB
e3:
	n9 = m.G1
	oa = m.G1
	if oa != 0 {
		goto e4
	}
	if cY != 0 {
		goto M
	}
	ob = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bC = fz
	fA = base.B2i32(uint32(T) <= uint32(ob-fz))
e5:
	if fA != 0 {
		goto e6
	}
	fB = 1
e7:
	if fB != 0 {
		goto e8
	}
	fE = bC
e9:
	og = m.G1
	if og == 0 {
		goto fa
	}
M:
	oj = m.G1
	if oj == 0 {
		goto fb
	}
N:
	ot = m.G1
	if ot == 1 {
		g = bA
		h = A
		i = q
		j = z
		k = t
		l = f
		n = 15
		goto a
	}
	goto by
eS:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 24
	nK = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(af)))
	nM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(af)+12))
	nO = *(*int32)(unsafe.Add(a, uint32(af)+16))
	nP = *(*int32)(unsafe.Add(a, uint32(af)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	C = nL
	ag = nQ
	cT = nM
	fs = nN
	ft = nO
	cU = nP
	goto eT
O:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = fI
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = C
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = fH
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = cU
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 24
	goto N
eU:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	cV = nX
	goto eV
eW:
	nZ = m.G0
	cW = nZ - 16
	m.G0 = cW
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = ag
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ah = cW
	bB = base.B2i32(n0 == 0)
	goto eX
eY:
	fu = n1
	goto eZ
e0:
	n2 = m.G1
	fv = 0
	if base.B2i32(n2 == fv)|base.B2i32(cV == fv) != 0 {
		goto fc
	}
	cX = ag
fd:
	n5 = m.G1
	if n5 == 0 {
		goto fe
	}
ff:
	aJ = cX
	goto e1
fc:
	m.StepsLeft = b - 1
	n3 = Fn9578(m, ag)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		fF = ag
		fG = cT
		fH = bB
		fI = 0
		goto O
	}
	cX = n3
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cX
	goto ff
e2:
	fw = aJ + 16
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if n7&32 != 0 {
		goto fg
	}
	fx = fw
fh:
	fy = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	T = fy
	cY = base.B2i32(fy == 0)
	cZ = fx
	goto e3
fg:
	n8 = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = n8
	goto fh
e4:
	bC = cY
	fA = cU
	goto e5
e6:
	fB = n9
	goto e7
e8:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(cV == 1) != 0 {
		goto fi
	}
fj:
	oe = m.G1
	if oe != 0 {
		goto fk
	}
	of = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fD = of
fl:
	fE = fD
	goto e9
fi:
	m.StepsLeft = b - 1
	Fn227(m, C, T)
	a = m.M
	b = m.StepsLeft
	fC = 1
	od = m.G1
	if od == fC {
		fF = T
		fG = bC
		fH = cZ
		fI = fC
		goto O
	}
	goto fj
fk:
	fD = bC
	goto fl
fa:
	if T != 0 {
		goto fm
	}
fn:
	oi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = oi + T
	goto M
fm:
	oh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, oh+fE, cZ, T)
	goto fn
fb:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ah + 12
	m.G0 = ah + 16
	goto N
bA:
	fJ = 1
	m.StepsLeft = b - 1
	Fn225(m, c, r, bG, fJ)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == fJ {
		g = c0
		h = A
		i = q
		j = z
		k = t
		l = f
		n = 16
		goto a
	}
	goto bB
bC:
	m.G0 = I + 16
	m.StepsLeft = b
	return 0
bD:
	if H == 0 {
		goto P
	}
	if H&3 != 0 {
		goto P
	}
	oy = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bD = oy
h:
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	goto bE
P:
	switch H {
	case 0:
		fL = 28510708
		goto fo
	default:
	case 2:
		goto fp
	case 6:
		goto fq
	}
	if H&1 != 0 {
		goto fr
	}
	fK = 28512220
fs:
	fL = fK
fo:
	oB = *(*int32)(unsafe.Add(a, uint32(fL)))
	bD = oB
	goto h
fq:
	oA = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = oA
	goto h
fp:
	oz = *(*int32)(unsafe.Add(a, _consts[11]))
	bD = oz
	goto h
fr:
	fK = 28510636
	goto fs
bF:
	oD = m.G1
	if oD == 2 {
		goto ft
	}
	c6 = H
	bE = 25314455
	bF = I
fu:
	oL = m.G1
	if oL == 2 {
		goto fv
	}
	c7 = 0
fw:
	oS = m.G1
	if oS == 0 {
		goto fx
	}
fy:
	oU = m.G1
	fN = 0
	if base.B2i32(oU == fN)|base.B2i32(c7 == fN) != 0 {
		goto fz
	}
	c8 = bE
fA:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(c7 == 1) != 0 {
		goto fB
	}
fC:
	oZ = m.G1
	if oZ == 0 {
		goto fD
	}
fE:
	o9 = m.G1
	if o9 == 1 {
		g = H
		h = c1
		i = c2
		j = c3
		k = c4
		l = f
		n = 17
		goto a
	}
	goto bG
ft:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 12
	oH = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(c5)))
	oJ = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	c6 = oI
	bE = oJ
	bF = oK
	goto fu
Q:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = fQ
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c6
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = bF
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 12
	goto fE
fv:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 4
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	c7 = oR
	goto fw
fx:
	oT = m.G0
	fM = oT - 16
	m.G0 = fM
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = bF
	goto fy
fz:
	m.StepsLeft = b - 1
	oV = Fn9416(m, bE, bF)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		fP = bE
		fQ = 0
		goto Q
	}
	c8 = oV
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn248(m, c6, c8)
	a = m.M
	b = m.StepsLeft
	fO = 1
	oY = m.G1
	if oY == fO {
		fP = c8
		fQ = fO
		goto Q
	}
	goto fC
fD:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn634(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eC, eD, eE, eF, eG, z, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, d, cP, af, cQ, O, E, P, J, bA, K, H, eS, eT, eU int32
	var eV, eW, eX, eY, f, eZ, cR, cS, bB, c, e0, cT, cU, e1, e2, e3 int32
	var e4, e5, e6, e7, ay, e8, e9, fa, fb, fc, fd, fe, ff, cV, cW, fg int32
	var fh, cX, fi, fj, fk, fl, fm, fn, cY, fo, fp, fq, fr, fs, cZ, ft int32
	var e, fu, c0, X, fv, az, aA, bC, fw, c1, c2, aB, bD, Q, fx, ag int32
	var c3, bE, bF, bG, fy, c4, fz, fA, aC, c5, fB, bH, fC, bI, c6, aD int32
	var v, R, Y, fD, fE, aE, g, fF, bJ, fG, fH, fI, fJ, fK, ah, fL int32
	var fM, fN, fO, ai, A, c7, c8, fP, fQ, fR, fS, fT, fU, fV, aF, fW int32
	var fX, c9, fY, aG, Z, fZ, da, db, f0, f1, aH, f2, f3, aj, f4, f5 int32
	var dc, f6, aI, f7, dd, de, df, f8, f9, dg, dh, ga, bK, gb, gc, bL int32
	var bM, bN, gd, ge, gf, gg, gh, gi, ak, gj, gk, gl, gm, gn, di, aJ int32
	var bO, gp, dj, dk, al, bP, dl, B, y, gq, aK, aL, gr, gs, gt, gu int32
	var gv, S, aa, aM, gw, bQ, gx, gy, gz, gA, gB, aN, gC, gD, gE, gF int32
	var aO, bR, dm, dn, gG, gH, gI, gJ, gK, gL, gM, do, gN, gO, gP, bS int32
	var bT, gQ, dp, gR, gS, dq, gT, gU, gV, gW, gX, gY, gZ, aP, g0, g1 int32
	var g2, dr, g3, w, g4, aQ, g5, ds, g6, bU, bV, g7, g8, T, g9, bW int32
	var ha, hb, hc, hd, he, aR, hf, hg, hh, hi, aS, bX, dt, du, hj, hk int32
	var hl, hm, hn, ho, hp, dv, hq, hr, hs, bY, bZ, ht, dw, hu, hv, dx int32
	var hw, hx, hy, hz, hA, hB, hC, aT, hD, hE, hF, dy, hG, ab, hH, dz int32
	var hI, hJ, hK, hL, hM, dA, hN, hO, am, dB, hP, hQ, hR, hS, hT, hU int32
	var hV, dC, hW, hX, b0, hY, dD, hZ, h0, dE, h1, h2, h3, h4, h5, h6 int32
	var h7, dF, h8, h9, ia, dG, ib, aU, ic, dH, id, ie, ig, ih, ii, dI int32
	var ij, ik, aV, dJ, il, im, in, io, ip, iq, ir, dK, is, it, aW, aX int32
	var iu, dL, iv, iw, dM, ix, iy, iz, iA, iB, iC, iD, dN, iE, iF, iG int32
	var dO, iH, aY, iI, F, iJ, iK, iL, ac, iM, dP, an, iN, dQ, iO, iP int32
	var iQ, dR, b1, iR, iS, dS, dT, ao, b2, U, iT, ap, dU, b3, b4, b5 int32
	var iU, iV, iW, aZ, dV, iX, iY, a0, b6, aq, a1, ar, iZ, i0, i1, i2 int32
	var i3, i4, dW, i5, i6, a2, a3, i7, i8, i9, ja, jb, jc, jd, dX, je int32
	var jf, jg, dY, jh, ji, jj, jk, jl, jm, jn, dZ, jo, jp, jq, jr, js int32
	var b7, d0, b8, b9, ca, cb, L, N, jt, d1, d2, d3, I, d4, V, ad int32
	var d5, ju, d6, cc, cd, jv, a4, jw, jx, ce, d7, d8, jy, cf, ae, as int32
	var jz, d9, ea, eb, ec, cg, jA, jB, jC, ed, jD, ch, jE, ci, jF, jG int32
	var jH, jI, jJ, ee, jK, jL, at, ef, jM, jN, jO, jP, jQ, jR, jS, cj int32
	var jT, jU, eg, au, eh, jV, jW, ei, jX, jY, jZ, j0, ck, j1, ej, j2 int32
	var j3, ek, el, j4, j5, j6, j7, j8, j9, em, ka, kb, kc, kd, ke, a5 int32
	var a6, cl, kf, cm, en, kg, kh, cn, ki, a7, av, aw, ax, kj, kk, kl int32
	var a8, km, eo, co, kn, ko, a9, kp, kq, kr, ba, cp, cq, cr, cs, ct int32
	var cu, cv, ks, kt, ku, bb, bc, bd, be, bf, bg, bh, bi, bj, kv, ep int32
	var kw, kx, ky, kz, kA, kB, kC, eq, kD, kE, kF, kG, kH, kI, kJ, er int32
	var kK, kL, cw, kM, es, et, kN, kO, kP, kQ, kR, kS, kT, eu, kU, kV int32
	var kW, kX, kY, kZ, k0, bk, cx, cy, cz, cA, cB, cC, cD, cE, k1, k2 int32
	var k3, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, k4, ev, k5, k6 int32
	var k7, k8, k9, ew, la, lb, cF, ex, lc, ld, le, lf, lg, lh, li, ey int32
	var lj, lk, cG, ll, cH, cI, lm, ez, ln, lo, lp, lq, lr, ls, lt, lu int32
	var eA, lv, lw, lx, ly, lz, h, i, j, k, l, n, o, p, q, r int32
	var s, t, lA, lB, lC, lD, lE, lF, C, lG, lH, lI int32
	var lJ, G, lK, cJ, lL, lM, bw, lN, cK, cL, cM, x, lO, lP, bx, eB int64
	var W, lQ, cN, by, cO, bz, u int64
	D = 0
	eC = m.G1
	if eC == 2 {
		goto p
	}
	d = l0
	cP = D
	af = D
	cQ = D
	O = D
	E = D
	P = D
	J = D
	bA = D
	K = D
	G = 0
	H = D
q:
	eS = m.G1
	if eS == 2 {
		goto r
	}
	f = D
s:
	eZ = m.G1
	if eZ == 0 {
		goto t
	}
	bB = cP
	c = cQ
u:
	e0 = m.G1
	cT = 0
	if base.B2i32(e0 == cT)|base.B2i32(f == cT) != 0 {
		goto v
	}
	e = bA
w:
	fu = m.G1
	if fu == 0 {
		goto x
	}
	X = bB
y:
	fv = m.G1
	if fv == 0 {
		goto z
	}
	aA = X
	bC = af
A:
	fw = m.G1
	if fw == 0 {
		goto B
	}
	aB = aA
	bD = bC
	Q = O
C:
	fx = m.G1
	if fx == 0 {
		goto D
	}
	bF = bD
	bG = P
E:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	fA = m.G1
	if fA == 0 {
		goto H
	}
	aC = bF
	c5 = bG
I:
	fB = m.G1
	if fB == 0 {
		goto J
	}
	aD = aB
	v = c5
	R = J
	Y = K
K:
	fD = m.G1
	if fD == 0 {
		goto L
	}
	aE = aD
	g = H
M:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
O:
	gn = m.G1
	if gn == 0 {
		goto P
	}
	aJ = aE
	bO = aC
	cM = G
Q:
	gp = m.G1
	if aJ != 0 {
		goto R
	}
	dj = 1
S:
	if dj == 0 {
		b8 = aJ
		b9 = bO
		ca = Q
		cb = E
		L = R
		N = Y
		W = cM
		goto g
	}
	dk = aJ
	al = bO
	bP = Q
	dl = E
	B = R
	y = Y
	x = cM
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = m.G1
	if gq == 0 {
		goto U
	}
	aK = dk
	aL = dl
V:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
X:
	gt = m.G1
	if gt == 0 {
		goto Y
	}
	S = aK
	aa = bP
	aM = aL
Z:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	w = al
ab:
	g4 = m.G1
	if g4 != 0 {
		goto ac
	}
	aQ = base.B2i32(w == 0)
ad:
	g5 = m.G1
	if g5 == 0 {
		goto ae
	}
	bV = aQ
af:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
ah:
	T = bV
c:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	ab = aa
aj:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	aU = S
al:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
	aY = aU
an:
	iI = m.G1
	if iI != 0 {
		goto ao
	}
	F = c + 36
ap:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	ac = ab
ar:
	iM = m.G1
	if iM == 0 {
		goto as
	}
	an = aY
at:
	iN = m.G1
	if an != 0 {
		goto au
	}
	dQ = 1
av:
	if dQ != 0 {
		goto aw
	}
	b1 = an
ax:
	iR = m.G1
	if iR == 0 {
		goto ay
	}
	ao = b1
	b2 = w
	U = ac
az:
	iT = m.G1
	if iT == 0 {
		goto aA
	}
	b4 = b2
	b5 = B
aB:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	iW = m.G1
	if iW == 0 {
		goto aE
	}
	aZ = b4
	dV = b5
aF:
	iX = m.G1
	if iX == 0 {
		goto aG
	}
	aq = ao
	a1 = dV
	ar = y
aH:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	js = m.G1
	if js == 0 {
		goto aK
	}
	d0 = aZ
	eB = x
aL:
	b8 = aq
	b9 = d0
	ca = U
	cb = F
	L = a1
	N = ar
	W = eB
g:
	jt = m.G1
	if jt == 0 {
		goto aM
	}
	d2 = b9
	d3 = ca
	I = cb
aN:
	d4 = b8
	V = d2
	ad = d3
	d5 = v
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = m.G1
	if ju == 0 {
		goto aP
	}
	cc = d4
	cd = d5
aQ:
	jv = m.G1
	if jv == 0 {
		goto aR
	}
	cf = cc
	ae = V
	as = cd
aS:
	jz = m.G1
	if jz == 0 {
		goto aT
	}
	cg = cf
aU:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 13) != 0 {
		goto aV
	}
	ed = cg
aW:
	jD = m.G1
	if jD == 0 {
		goto aX
	}
	ch = ed
aY:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 14) != 0 {
		goto aZ
	}
a0:
	ke = m.G1
	if ke == 0 {
		goto a1
	}
	a5 = ch
	a6 = ae
	cl = as
h:
	kf = m.G1
	if kf == 0 {
		goto a2
	}
	a7 = a5
	av = a6
	aw = ad
	ax = cl
a3:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(f == 15) != 0 {
		goto a4
	}
	a8 = a7
a5:
	km = m.G1
	if km == 0 {
		goto a6
	}
	co = a8
a7:
	kn = m.G1
	if kn == 0 {
		goto a8
	}
	a9 = d
a9:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(f == 16) != 0 {
		goto ba
	}
bb:
	kr = m.G1
	if kr == 0 {
		goto bc
	}
	ba = a9
	cp = co
	cq = av
	cr = aw
	cs = I
	ct = ax
	cu = L
	cv = N
	cN = W
bd:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(f == 17) != 0 {
		goto be
	}
bf:
	ku = m.G1
	if ku == 0 {
		goto bg
	}
	bb = ba
	bc = cp
	bd = cq
	be = cr
	bf = cs
	bg = ct
	bh = cu
	bi = cv
	by = cN
	bj = g
i:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f == 18) != 0 {
		goto bh
	}
bi:
	k0 = m.G1
	if k0 == 0 {
		goto bj
	}
	bk = bb
	cx = bc
	cy = bd
	cz = be
	cA = bf
	cB = bg
	cC = bh
	cD = bi
	cO = by
	cE = bj
bk:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 19) != 0 {
		goto bl
	}
bm:
	k3 = m.G1
	if k3 == 0 {
		goto bn
	}
	bl = bk
	bm = cx
	bn = cy
	bo = c
	bp = cz
	bq = cA
	br = cB
	bs = cC
	bt = e
	bu = cD
	bz = cO
	bv = cE
d:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(f == 20) != 0 {
		goto bo
	}
bp:
	lz = m.G1
	if lz == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 52
	eG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	eI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+36))
	lJ = *(*int64)(unsafe.Add(a, uint32(z)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = eH
	cP = eR
	af = eI
	cQ = eJ
	O = eL
	E = eK
	P = eM
	J = eN
	bA = eO
	K = eP
	G = lJ
	H = eQ
	goto q
a:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = t
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = s
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 52
	m.StepsLeft = b
	return 0
r:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	f = eY
	goto s
t:
	cR = m.G0
	cS = cR - 48
	m.G0 = cS
	bB = cR
	c = cS
	goto u
v:
	cU = 0
	e1 = m.G1
	if e1 == 2 {
		goto br
	}
	ay = cU
bs:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bt
	}
	cV = cU
bu:
	if base.B2i32(e8 == 0)|base.B2i32(cV == 0) != 0 {
		goto bv
	}
	cX = ay
bw:
	fi = m.G1
	if fi == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ft = m.G1
	if ft == 1 {
		h = d
		i = bB
		j = af
		k = c
		l = O
		n = E
		o = P
		p = J
		q = bA
		r = K
		u = G
		s = H
		t = 0
		goto a
	}
	e = cZ
	goto w
br:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	ay = e7
	goto bs
by:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cW
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + cY
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = ay
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + cY
	cZ = 0
	goto j
bt:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cV = ff
	goto bu
bv:
	cW = 0
	m.StepsLeft = b - 1
	fg = Fn4011(m, cW, ay)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto by
	}
	cX = fg
	goto bw
bx:
	cZ = cX
	goto j
x:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c0
	X = base.B2i32(d == c0)
	goto y
z:
	if X != 0 {
		bl = d
		bm = X
		bn = af
		bo = c
		bp = O
		bq = E
		br = P
		bs = J
		bt = e
		bu = K
		bz = G
		bv = H
		goto d
	}
	if d&3 != 0 {
		bl = d
		bm = X
		bn = af
		bo = c
		bp = O
		bq = E
		br = P
		bs = J
		bt = e
		bu = K
		bz = G
		bv = H
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&2048 != 0 {
		bl = d
		bm = X
		bn = az
		bo = c
		bp = O
		bq = E
		br = P
		bs = J
		bt = e
		bu = K
		bz = G
		bv = H
		goto d
	}
	aA = base.B2i32(az&31 != 12)
	bC = az
	goto A
B:
	if aA != 0 {
		bk = d
		cx = aA
		cy = bC
		cz = O
		cA = E
		cB = P
		cC = J
		cD = K
		cO = G
		cE = H
		goto bk
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = c1 & -2
	aB = c2
	bD = c2
	Q = c1
	goto C
D:
	ag = bD
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = base.B2i32(ag == 25615092)
	if ag == 25615092 {
		aC = ag
		c5 = c3
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	if bE != 0 {
		ag = bE
		goto bz
	}
	bF = bE
	bG = c3
	goto E
F:
	m.StepsLeft = b - 1
	Fn5123(m, aB, 25615092)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	fz = m.G1
	if fz == c4 {
		h = d
		i = aB
		j = bF
		k = c
		l = Q
		n = E
		o = bG
		p = J
		q = e
		r = K
		u = G
		s = H
		t = c4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = d + 20
	if Q&1 == 0 {
		goto bA
	}
	bI = bH
bB:
	c6 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aD = base.B2i32(c6 == 0)
	v = bH
	R = bI
	Y = c6
	goto K
bA:
	fC = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = fC
	goto bB
L:
	if aD != 0 {
		bb = d
		bc = aD
		bd = aC
		be = Q
		bf = E
		bg = v
		bh = R
		bi = Y
		by = G
		bj = H
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
	aE = c + 24
	g = fE
	goto M
N:
	bJ = 0
	fG = m.G1
	if fG == 2 {
		goto bC
	}
	ai = aE
	A = Y
	c7 = bJ
	c8 = bJ
	cJ = 0
bD:
	fP = m.G1
	if fP == 2 {
		goto bE
	}
	aF = bJ
bF:
	fW = m.G1
	if fW == 0 {
		goto bG
	}
	aG = c7
	Z = c8
bH:
	fZ = m.G1
	da = 0
	if base.B2i32(fZ == da)|base.B2i32(aF == da) != 0 {
		goto bI
	}
	bw = cJ
bJ:
	f1 = m.G1
	if f1 != 0 {
		goto bK
	}
	aH = base.B2i32(bw < 0)
bL:
	f2 = m.G1
	if f2 == 0 {
		goto bM
	}
	aj = aH
bN:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(aF == 1) != 0 {
		goto bO
	}
	aI = Z
bP:
	f7 = m.G1
	dd = 0
	if base.B2i32(f7 == dd)&base.B2i32(dd <= aI) != 0 {
		dg = aj
		dh = aI
		goto bQ
	}
	de = aj
	df = aI
bR:
	f8 = m.G1
	if f8 == 0 {
		goto bS
	}
	dg = de
	dh = df
bQ:
	ga = m.G1
	if ga == 0 {
		goto bT
	}
bU:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aF == 2) != 0 {
		goto bV
	}
b:
	gm = m.G1
	if gm == 1 {
		h = d
		i = aE
		j = aC
		k = c
		l = Q
		n = E
		o = v
		p = R
		q = e
		r = Y
		u = G
		s = g
		t = 2
		goto a
	}
	goto O
bC:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 24
	fK = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	fM = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lK = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = fL
	A = fO
	c7 = fM
	c8 = fN
	cJ = lK
	goto bD
e:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bN
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bM
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = cK
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 24
	goto b
bE:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aF = fV
	goto bF
bG:
	if A != 0 {
		c9 = A + 44
		base.MemoryFill(m, c9, int32(0), int32(1024))
		fY = *(*int32)(unsafe.Add(a, uint32(A)+4))
		aG = fY
		Z = c9
		goto bH
	}
	m.StepsLeft = b - 1
	fX = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fX))) = 28
	lL = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(ai))) = lL
	goto b
bI:
	db = 0
	m.StepsLeft = b - 1
	lM = Fn12487(m, aG, 0, db)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bL = aG
		bM = Z
		cK = cJ
		bN = db
		goto e
	}
	bw = lM
	goto bJ
bK:
	aH = aG
	goto bL
bM:
	if aH != 0 {
		de = aH
		df = Z
		goto bR
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aj = f3
	goto bN
bO:
	m.StepsLeft = b - 1
	f5 = Fn12490(m, aj, Z, 1024)
	a = m.M
	b = m.StepsLeft
	dc = 1
	f6 = m.G1
	if f6 == dc {
		bL = aj
		bM = Z
		cK = bw
		bN = dc
		goto e
	}
	aI = f5
	goto bP
bS:
	lN = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(ai))) = lN
	f9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f9 | 2
	goto b
bT:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = bK
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bK
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn261(m, ai, A)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bL = dg
		bM = dh
		cK = bw
		bN = 2
		goto e
	}
	goto b
P:
	cL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cL
	di = base.I32_wrap_i64(cL)
	aJ = base.B2i32(di == 0)
	bO = di
	cM = cL
	goto Q
R:
	dj = gp
	goto S
U:
	lO = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lO
	aK = c + 24
	aL = c + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn256(m, aK, y, aL)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = d
		i = aK
		j = al
		k = c
		l = bP
		n = aL
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 3
		goto a
	}
	goto X
Y:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = gv
	aa = gu
	aM = base.I32_wrap_i64(int64(uint64(x) >> 32))
	goto Z
aa:
	bQ = 0
	gx = m.G1
	if gx == 2 {
		goto bW
	}
	aO = al
	bR = aM
	dm = bQ
	dn = bQ
bX:
	gG = m.G1
	if gG == 2 {
		goto bY
	}
	do = bQ
bZ:
	gN = m.G1
	if gN == 0 {
		goto b0
	}
	bS = dm
	bT = dn
b1:
	gQ = m.G1
	dp = 0
	if base.B2i32(gQ == dp)|base.B2i32(do == dp) != 0 {
		goto b2
	}
	dq = aO
b3:
	gT = m.G1
	if gT == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g3 = m.G1
	if g3 == 1 {
		h = d
		i = S
		j = al
		k = c
		l = aa
		n = aM
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 4
		goto a
	}
	w = dr
	goto ab
bW:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 16
	gB = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(aN)))
	gD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = gC
	bR = gD
	dm = gF
	dn = gE
	goto bX
b5:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bS
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	dr = 0
	goto k
bY:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	do = gM
	goto bZ
b0:
	gO = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	gP = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	bS = gO
	bT = gP
	goto b1
b2:
	m.StepsLeft = b - 1
	gR = Fn9524(m, bS, aO, bR, bT)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto b5
	}
	dq = gR
	goto b3
b4:
	dr = dq
	goto k
ac:
	aQ = aM
	goto ad
ae:
	if aQ != 0 {
		T = aQ
		goto c
	}
	ds = w & 3
	if ds != 0 {
		T = ds
		goto c
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bU = g6 & 8
	if bU != 0 {
		T = bU
		goto c
	}
	bV = bU
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10611(m, w)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = d
		i = S
		j = w
		k = c
		l = aa
		n = bV
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 5
		goto a
	}
	goto ah
ai:
	bW = 0
	ha = m.G1
	if ha == 2 {
		goto b6
	}
	aS = S
	bX = aa
	dt = bW
	du = bW
b7:
	hj = m.G1
	if hj == 2 {
		goto b8
	}
	dv = bW
b9:
	hq = m.G1
	if hq == 0 {
		goto ca
	}
	bY = dt
	bZ = du
cb:
	ht = m.G1
	dw = 0
	if base.B2i32(ht == dw)|base.B2i32(dv == dw) != 0 {
		goto cc
	}
	dx = aS
cd:
	hw = m.G1
	if hw == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hG = m.G1
	if hG == 1 {
		h = d
		i = S
		j = w
		k = c
		l = aa
		n = T
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 6
		goto a
	}
	ab = dy
	goto aj
b6:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 16
	he = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(aR)))
	hg = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = hf
	bX = hg
	dt = hi
	du = hh
	goto b7
cf:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bY
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	dy = 0
	goto l
b8:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	dv = hp
	goto b9
ca:
	hr = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	hs = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	bY = hr
	bZ = hs
	goto cb
cc:
	m.StepsLeft = b - 1
	hu = Fn9524(m, bY, aS, bX, bZ)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto cf
	}
	dx = hu
	goto cd
ce:
	dy = dx
	goto l
ak:
	dz = 0
	hI = m.G1
	if hI == 2 {
		goto cg
	}
	am = w
	dB = dz
ch:
	hP = m.G1
	if hP == 2 {
		goto ci
	}
	dC = dz
cj:
	hW = m.G1
	if hW == 0 {
		goto ck
	}
	b0 = dB
cl:
	hY = m.G1
	dD = 0
	if base.B2i32(hY == dD)|base.B2i32(dC == dD) != 0 {
		goto cm
	}
	dE = am
cn:
	h1 = m.G1
	if h1 == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ib = m.G1
	if ib == 1 {
		h = d
		i = S
		j = w
		k = c
		l = ab
		n = T
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 7
		goto a
	}
	aU = dG
	goto al
cg:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 8
	hM = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(dA)))
	hO = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	am = hN
	dB = hO
	goto ch
cp:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = am
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = b0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 8
	dG = 0
	goto m
ci:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	dC = hV
	goto cj
ck:
	m.StepsLeft = b - 1
	hX = Fn7626(m, am)
	a = m.M
	b = m.StepsLeft
	b0 = hX
	goto cl
cm:
	m.StepsLeft = b - 1
	hZ = Fn9561(m, b0, am)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		goto cp
	}
	dE = hZ
	goto cn
co:
	dG = dE
	goto m
am:
	dH = 0
	id = m.G1
	if id == 2 {
		goto cq
	}
	aV = ab
	dJ = dH
cr:
	il = m.G1
	if il == 2 {
		goto cs
	}
	dK = dH
ct:
	is = m.G1
	if is == 0 {
		goto cu
	}
	aX = dJ
cv:
	iu = m.G1
	dL = 0
	if base.B2i32(iu == dL)|base.B2i32(dK == dL) != 0 {
		goto cw
	}
	dM = aV
cx:
	ix = m.G1
	if ix == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iH = m.G1
	if iH == 1 {
		h = d
		i = aU
		j = w
		k = c
		l = ab
		n = T
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 8
		goto a
	}
	aY = dO
	goto an
cq:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 8
	ii = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(dI)))
	ik = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	aV = ij
	dJ = ik
	goto cr
cz:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aV
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = aX
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 8
	dO = 0
	goto n
cs:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	dK = ir
	goto ct
cu:
	it = m.G0
	aW = it - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = aU
	aX = aW
	goto cv
cw:
	m.StepsLeft = b - 1
	iv = Fn4013(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto cz
	}
	dM = iv
	goto cx
cy:
	m.G0 = aX + 16
	dO = dM
	goto n
ao:
	F = T
	goto ap
aq:
	m.StepsLeft = b - 1
	iK = Fn5299(m, 473, aY, F)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		h = d
		i = aY
		j = w
		k = c
		l = ab
		n = F
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 9
		goto a
	}
	ac = iK
	goto ar
as:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dP != 0 {
		b8 = dP
		b9 = w
		ca = ac
		cb = F
		L = B
		N = y
		W = x
		goto g
	}
	an = base.B2i32(ac&-3 == 0)
	goto at
au:
	dQ = iN
	goto av
aw:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(f == 10) != 0 {
		goto cA
	}
	dR = an
cB:
	b1 = dR
	goto ax
cA:
	m.StepsLeft = b - 1
	iP = Fn4031(m, e, w)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		h = d
		i = an
		j = w
		k = c
		l = ac
		n = F
		o = v
		p = B
		q = e
		r = y
		u = x
		s = g
		t = 10
		goto a
	}
	dR = iP
	goto cB
ay:
	iS = *(*int32)(unsafe.Add(a, uint32(d)))
	if iS&31 != 12 {
		ba = d
		cp = b1
		cq = w
		cr = ac
		cs = F
		ct = v
		cu = B
		cv = y
		cN = x
		goto bd
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = dS & -2
	ao = dT
	b2 = dT
	U = dS
	goto az
aA:
	ap = b2
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = base.B2i32(ap == 25615092)
	if ap == 25615092 {
		aZ = ap
		dV = dU
		goto aF
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if b3 != 0 {
		ap = b3
		goto cC
	}
	b4 = b3
	b5 = dU
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5123(m, ao, 25615092)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		h = d
		i = ao
		j = b4
		k = c
		l = U
		n = F
		o = v
		p = b5
		q = e
		r = y
		u = x
		s = g
		t = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if U&1 == 0 {
		goto cD
	}
	a0 = v
cE:
	b6 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if b6 == 0 {
		bb = d
		bc = ao
		bd = aZ
		be = U
		bf = F
		bg = v
		bh = a0
		bi = b6
		by = x
		bj = g
		goto i
	}
	aq = c + 24
	a1 = a0
	ar = b6
	goto aH
cD:
	iY = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = iY
	goto cE
aI:
	i0 = m.G1
	if i0 == 2 {
		goto cF
	}
	a2 = aq
	a3 = ar
cG:
	i7 = m.G1
	if i7 == 2 {
		goto cH
	}
	dX = 0
cI:
	je = m.G1
	if je|a3 == 0 {
		goto cJ
	}
	jg = m.G1
	dY = 0
	if base.B2i32(jg == dY)|base.B2i32(dX == dY) != 0 {
		goto cK
	}
f:
	jr = m.G1
	if jr == 1 {
		h = d
		i = aq
		j = aZ
		k = c
		l = U
		n = F
		o = v
		p = a1
		q = e
		r = ar
		u = x
		s = g
		t = 12
		goto a
	}
	goto aJ
cF:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 8
	i4 = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	i6 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	a2 = i5
	a3 = i6
	goto cG
cL:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a2
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = a3
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 8
	goto f
cH:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	dX = jd
	goto cI
cJ:
	m.StepsLeft = b - 1
	jf = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jf))) = 28
	lP = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(a2))) = lP
	goto f
cK:
	m.StepsLeft = b - 1
	Fn261(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		goto cL
	}
	goto f
aK:
	bx = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bx
	b7 = base.I32_wrap_i64(bx)
	if b7 != 0 {
		dk = aq
		al = b7
		bP = U
		dl = F
		B = a1
		y = ar
		x = bx
		goto T
	}
	d0 = b7
	eB = bx
	goto aL
aM:
	d1 = 0
	d2 = d1
	d3 = d1
	I = e + 12
	goto aN
aP:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = d6 & 8192
	cd = d6
	goto aQ
aR:
	if cc == 0 {
		goto cM
	}
	ce = int32(uint32(cd)>>15) & 127
	if uint32(V) < uint32(ce) {
		a5 = I
		a6 = V
		cl = ce
		goto h
	}
	d7 = I
	d8 = ce
cN:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cf = d7
	ae = jy
	as = d8
	goto aS
cM:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	jw = base.B2i32(a4 <= V)
	if a4 <= V {
		d7 = jw
		d8 = a4
		goto cN
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a5 = jx
	a6 = V
	cl = a4
	goto h
aT:
	if ae != 0 {
		ch = cf
		goto aY
	}
	d9 = 0
	ea = base.B2i32(g <= d9)
	if ea == d9 {
		goto cO
	}
	ec = ea
cP:
	cg = ec
	goto aU
cO:
	eb = g - as
	*(*int32)(unsafe.Add(a, uint32(L))) = eb
	ec = eb
	goto cP
aV:
	m.StepsLeft = b - 1
	jB = Fn4081(m, e)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		h = d
		i = cg
		j = ae
		k = c
		l = ad
		n = I
		o = as
		p = L
		q = e
		r = N
		u = W
		s = g
		t = 13
		goto a
	}
	ed = jB
	goto aW
aX:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
aZ:
	ci = 0
	jF = m.G1
	if jF == 2 {
		goto cQ
	}
	at = ae
	ef = ci
cR:
	jM = m.G1
	if jM == 2 {
		goto cS
	}
	cj = ci
cT:
	jT = m.G1
	if jT == 0 {
		goto cU
	}
	au = ef
	eh = ci
cV:
	jV = m.G1
	if jV == 0 {
		goto cW
	}
cX:
	jW = m.G1
	ei = 0
	if base.B2i32(jW == ei)|base.B2i32(cj == ei) != 0 {
		goto cY
	}
cZ:
	jY = m.G1
	if jY == 0 {
		goto c0
	}
c1:
	jZ = m.G1
	if jZ == 0 {
		goto c2
	}
	ck = au
c3:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(cj == 1) != 0 {
		goto c4
	}
c5:
	j3 = m.G1
	if j3 == 0 {
		goto c6
	}
c7:
	kd = m.G1
	if kd == 1 {
		h = d
		i = ch
		j = ae
		k = c
		l = ad
		n = I
		o = as
		p = L
		q = e
		r = N
		u = W
		s = g
		t = 14
		goto a
	}
	goto a0
cQ:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 8
	jJ = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(ee)))
	jL = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	at = jK
	ef = jL
	goto cR
o:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = el
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(em))) = at
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = ek
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 8
	goto c7
cS:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	cj = jS
	goto cT
cU:
	jU = m.G0
	eg = jU - 16
	m.G0 = eg
	au = eg
	eh = base.B2i32(4294967287 < uint32(at-9))
	goto cV
cW:
	if eh != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5113(m, 25295800, au)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		ek = au
		el = 0
		goto o
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	j0 = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	ck = j0
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn5292(m, ck, at)
	a = m.M
	b = m.StepsLeft
	ej = 1
	j2 = m.G1
	if j2 == ej {
		ek = ck
		el = ej
		goto o
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	cm = *(*int32)(unsafe.Add(a, uint32(a5+ad)))
	en = cm + 16
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+1)))
	if kg&32 != 0 {
		goto c8
	}
	cn = en
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cn
	ki = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ki
	lQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = lQ
	a7 = c + 8
	av = a6 + 1
	aw = ad + 4
	ax = cn
	goto a3
c8:
	kh = *(*int32)(unsafe.Add(a, uint32(en)))
	cn = kh
	goto c9
a4:
	m.StepsLeft = b - 1
	kk = Fn258(m, N, a7)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		h = d
		i = a7
		j = av
		k = c
		l = aw
		n = I
		o = ax
		p = L
		q = e
		r = N
		u = W
		s = g
		t = 15
		goto a
	}
	a8 = kk
	goto a5
a6:
	eo = base.B2i32(a8 == 0)
	if a8 == 0 {
		d4 = eo
		V = av
		ad = aw
		d5 = ax
		goto aO
	}
	co = eo
	goto a7
a8:
	ko = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = ko
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5083(m, a9, 25291561, 0)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		h = a9
		i = co
		j = av
		k = c
		l = aw
		n = I
		o = ax
		p = L
		q = e
		r = N
		u = W
		s = g
		t = 16
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn5124(m, ba, 25238146)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		h = ba
		i = cp
		j = cq
		k = c
		l = cr
		n = cs
		o = ct
		p = cu
		q = e
		r = cv
		u = cN
		s = g
		t = 17
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	ep = 0
	kw = m.G1
	if kw == 2 {
		goto da
	}
	eq = ep
db:
	kD = m.G1
	if kD == 2 {
		goto dc
	}
	er = ep
dd:
	kK = m.G1
	if kK == 0 {
		goto de
	}
	cw = eq
df:
	kM = m.G1
	es = 0
	if base.B2i32(kM == es)|base.B2i32(er == es) != 0 {
		goto dg
	}
dh:
	kO = m.G1
	if kO == 0 {
		goto di
	}
dj:
	kZ = m.G1
	if kZ == 1 {
		h = bb
		i = bc
		j = bd
		k = c
		l = be
		n = bf
		o = bg
		p = bh
		q = e
		r = bi
		u = by
		s = bj
		t = 18
		goto a
	}
	goto bi
da:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	eq = kC
	goto db
dk:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = et
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + eu
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = cw
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + eu
	goto dj
dc:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	er = kJ
	goto dd
de:
	kL = *(*int32)(unsafe.Add(a, _consts[13]))
	cw = kL
	goto df
dg:
	et = 0
	m.StepsLeft = b - 1
	Fn5083(m, cw, 25270122, et)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		goto dk
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn5124(m, bk, 25238146)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		h = bk
		i = cx
		j = cy
		k = c
		l = cz
		n = cA
		o = cB
		p = cC
		q = e
		r = cD
		u = cO
		s = cE
		t = 19
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ev = 0
	k5 = m.G1
	if k5 == 2 {
		goto dl
	}
	cF = 25316264
	ex = ev
dm:
	lc = m.G1
	if lc == 2 {
		goto dn
	}
	ey = ev
do:
	lj = m.G1
	if lj == 0 {
		goto dp
	}
	cH = cF
	cI = ex
dq:
	lm = m.G1
	ez = 0
	if base.B2i32(lm == ez)|base.B2i32(ey == ez) != 0 {
		goto dr
	}
ds:
	lo = m.G1
	if lo == 0 {
		goto dt
	}
du:
	ly = m.G1
	if ly == 1 {
		h = bl
		i = bm
		j = bn
		k = bo
		l = bp
		n = bq
		o = br
		p = bs
		q = bt
		r = bu
		u = bz
		s = bv
		t = 20
		goto a
	}
	goto bp
dl:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 8
	k9 = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(ew)))
	lb = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	cF = la
	ex = lb
	goto dm
dv:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = 0
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = cH
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = cI
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 8
	goto du
dn:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	ey = li
	goto do
dp:
	lk = m.G0
	cG = lk - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF
	ll = *(*int32)(unsafe.Add(a, _consts[14]))
	cH = ll
	cI = cG
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn5083(m, cH, 25203121, cI)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		goto dv
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cE, cF, cG, cH, cI, i, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, at, al, F, bj, bk, ac, ae, X, aK, af, ag int32
	var G, ah, f, cX, cY, cZ, c0, c1, c2, c3, A, c4, c5, aL, ai, g int32
	var c6, bl, bm, bn, c7, c8, bo, bp, aM, d, c9, da, bq, db, aj, br int32
	var dc, au, dd, de, df, dg, bs, Y, dh, bt, Z, aN, di, dj, av, dk int32
	var aw, ax, aO, dl, dm, dn, aP, do, bu, bv, dp, aQ, dq, bw, dr, aR int32
	var am, bx, by, bz, bA, aS, ay, bB, bC, bD, bE, bF, bG, an, aT, bH int32
	var ds, bI, bJ, dt, du, B, s, az, l, ao, ap, j, aa, dv, dw, dx int32
	var e, dy, aq, dz, dA, bK, bL, aU, t, n, q, dB, ar, bM, aV, aW int32
	var aX, dC, dD, dE, bN, bO, dF, bP, dG, c, bQ, dH, p, aY, ab, bR int32
	var bS, bT, bU, dI, bV, dJ, dK, bW, aZ, as, bX, a0, aA, bY, bZ, dL int32
	var b0, dM, b1, aB, a1, b2, a2, b3, a3, b4, b5, b6, b7, b8, a4, a5 int32
	var aC, b9, a6, ca, a7, cb, cc, aD, cd, ce, cf, a8, aE, aF, aG, aH int32
	var aI, dN, dO, dP, cg, ch, ci, a9, cj, ck, cl, cm, dQ, cn, co, cp int32
	var cq, cr, cs, ct, ba, bb, bc, dR, cu, C, D, h, u, v, w, E int32
	var x, r, y, z, dS, bd, cv, be, cw, dT, cx, bf, bg, bh, dU, dV int32
	var dW, cy, dX, aJ, dY, dZ, d0, cz, cA, d1, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, d2, d3, d4, d5, d6, d7, k, d8 int32
	var d9, ea int32
	var eb, ak, cB, bi, cC, ec, cD, ad, ed, W int64
	o = 0
	cE = m.G1
	if cE == 2 {
		goto h
	}
	at = l0
	al = l1
	F = o
	bj = o
	bk = o
	ac = o
	ae = o
	X = o
	aK = o
	af = o
	ag = o
	G = o
	ak = 0
	ah = o
	f = o
i:
	cX = m.G1
	if cX == 2 {
		goto j
	}
	A = o
k:
	c4 = m.G1
	if c4 == 0 {
		goto l
	}
	ai = bj
	g = bk
m:
	c6 = m.G1
	bl = 0
	if base.B2i32(c6 == bl)|base.B2i32(A == bl) != 0 {
		goto n
	}
o:
	c8 = m.G1
	if c8 == 0 {
		goto p
	}
	aM = at
	d = aK
q:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(A == 1) != 0 {
		goto r
	}
	aj = aM
s:
	br = 1
	dc = m.G1
	if dc != 0 {
		goto t
	}
	au = base.B2i32(aj&br == 0)
u:
	dd = m.G1
	if au|dd == 0 {
		Y = aj >> (uint(br) % 32)
		goto v
	}
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(A == 2) != 0 {
		goto w
	}
	bs = au
x:
	Y = bs
v:
	dh = m.G1
	if dh == 0 {
		goto y
	}
	Z = aj
	aN = ai
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ax = Z
	aO = aN
	bi = ak
B:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(A == 3) != 0 {
		goto C
	}
	aP = ax
D:
	do = m.G1
	if do == 0 {
		cA = aP
		goto E
	}
	bu = aP
	bv = aO
	cC = bi
F:
	dp = m.G1
	if dp == 0 {
		goto G
	}
	B = bu
	s = Y
	az = bv
	l = ae
	ao = X
	ap = af
	j = ag
	ad = cC
	aa = ah
H:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(A == 4) != 0 {
		goto I
	}
	e = ac
J:
	dy = m.G1
	if dy != 0 {
		goto K
	}
	aq = e & 3
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	aU = F
	t = aq
	n = ao
	q = ap
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	aW = aU
	aX = G
P:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(A == 5) != 0 {
		goto Q
	}
R:
	dE = m.G1
	if dE == 0 {
		goto S
	}
	bN = aW
	bO = aX
T:
	dF = m.G1
	if dF == 0 {
		goto U
	}
	aE = bN
	aF = t
	aG = n
	aH = q
	aI = bO
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(A == 6) != 0 {
		goto V
	}
W:
	dP = m.G1
	if dP == 0 {
		goto X
	}
	cg = aE
	ch = aF
	ci = e
	a9 = l
	cj = aG
	ck = aH
	cl = aI
	cm = f
Y:
	dQ = m.G1
	if dQ != 0 {
		goto Z
	}
	cn = B * a9
aa:
	co = cg
	cp = ch
	cq = ci
	cr = a9
	cs = cj
	ct = ck
	ba = cl
	bb = cm
	bc = cn
ab:
	dR = m.G1
	if dR == 0 {
		goto ac
	}
	cu = j
ad:
	C = bc
	D = s
	h = co
	u = cp
	v = cq
	w = cr
	E = cs
	x = ct
	r = cu
	y = ba
	z = bb
a:
	dS = m.G1
	if dS == 0 {
		goto ae
	}
	bf = C
	bg = D
	bh = E
af:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(A == 7) != 0 {
		goto ag
	}
	cy = bf
ah:
	dX = m.G1
	if dX == 0 {
		goto ai
	}
	aJ = cy
aj:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(A == 8) != 0 {
		goto ak
	}
	cz = aJ
al:
	cA = cz
E:
	d1 = m.G1
	if d1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + -64
	cI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+44))
	eb = *(*int64)(unsafe.Add(a, uint32(i)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+56))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = cJ
	al = cW
	F = cK
	bj = cL
	bk = cM
	ac = cN
	ae = cO
	X = cP
	aK = cQ
	af = cR
	ag = cS
	G = cT
	ak = eb
	ah = cU
	f = cV
	goto i
b:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = V
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = S
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = U
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - -64
	m.StepsLeft = b
	return 0
j:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	A = c3
	goto k
l:
	c5 = m.G0
	aL = c5 - 48
	m.G0 = aL
	ai = aL + 40
	g = aL
	goto m
n:
	bm = 0
	bn = 1
	m.StepsLeft = b - 1
	Fn650(m, ai, at, bm, bn)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bn {
		H = at
		I = al
		J = F
		K = ai
		L = ac
		N = ae
		O = X
		P = aK
		Q = af
		R = ag
		S = G
		W = ak
		T = ah
		U = f
		V = bm
		goto b
	}
	goto o
p:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bp
	aM = bp
	d = bo
	goto q
r:
	m.StepsLeft = b - 1
	da = Fn7674(m, al)
	a = m.M
	b = m.StepsLeft
	bq = 1
	db = m.G1
	if db == bq {
		H = aM
		I = al
		J = F
		K = ai
		L = ac
		N = ae
		O = X
		P = d
		Q = af
		R = ag
		S = G
		W = ak
		T = ah
		U = f
		V = bq
		goto b
	}
	aj = da
	goto s
t:
	au = al
	goto u
w:
	m.StepsLeft = b - 1
	df = Fn7454(m, aj)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		H = aj
		I = au
		J = F
		K = ai
		L = ac
		N = ae
		O = X
		P = d
		Q = af
		R = ag
		S = G
		W = ak
		T = ah
		U = f
		V = 2
		goto b
	}
	bs = df
	goto x
y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	Z = bt
	aN = base.B2i32(3 < uint32(bt))
	goto z
A:
	if aN == 0 {
		goto an
	}
ao:
	av = base.B2i32(Z == 65535)
	if Z == 65535 {
		aw = av
		goto c
	}
	dk = base.B2i32(Z == 65533)
	if Z == 65533 {
		aw = av
		goto c
	}
	if Y != 0 {
		bu = dk
		bv = av
		cC = ak
		goto F
	}
	aw = av
c:
	cB = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cB
	ax = g + 8
	aO = aw
	bi = cB
	goto B
an:
	dj = base.B2i32(Z != 2)
	if Z != 2 {
		aw = dj
		goto c
	}
	goto ao
C:
	m.StepsLeft = b - 1
	dm = Fn741(m, ax)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		H = ax
		I = Y
		J = F
		K = aO
		L = ac
		N = ae
		O = X
		P = d
		Q = af
		R = ag
		S = G
		W = bi
		T = ah
		U = f
		V = 3
		goto b
	}
	aP = dm
	goto D
G:
	aQ = 1
	if 0 < Y {
		goto ap
	}
	bw = -1
	dr = base.I32_div_u_s(Y^bw, int32(9))
	aR = dr ^ bw
aq:
	am = aR*-9 + Y
	if am <= 0 {
		an = aQ
		aT = X
		goto e
	}
	bx = 7
	by = am & bx
	if uint32(bx) <= uint32(am-1) {
		goto ar
	}
	bB = aQ
	bC = X
as:
	bD = bB
	bE = by
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = bD * 10
	bG = bE - 1
	if bG != 0 {
		bD = bF
		bE = bG
		goto at
	}
	an = bF
	aT = bC
e:
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cD = ec * base.I64_extend_i32_u(an)
	bH = base.B2i32(999999999 < uint64(cD))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = bH + ds
	bJ = 9
	dt = base.I32_div_u_s(bI*bJ+8, bJ)
	du = base.I32_div_u_s(int32(1000000000), an)
	B = an
	s = du
	az = dt
	l = am
	ao = aT
	ap = bH
	j = aR
	ad = cD
	aa = bI
	goto H
ap:
	dq = base.I32_div_u_s(Y, int32(9))
	aR = dq
	goto aq
ar:
	bz = aQ
	bA = am & 2147483640
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = bz * 100000000
	ay = bA - 8
	if ay != 0 {
		bz = aS
		bA = ay
		goto au
	}
	if by == 0 {
		an = aS
		aT = ay
		goto e
	}
	bB = aS
	bC = ay
	goto as
I:
	m.StepsLeft = b - 1
	dw = Fn651(m, az)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		H = B
		I = s
		J = F
		K = az
		L = ac
		N = l
		O = ao
		P = d
		Q = ap
		R = j
		S = G
		W = ad
		T = aa
		U = f
		V = 4
		goto b
	}
	e = dw
	goto J
K:
	aq = az
	goto L
M:
	if aq != 0 {
		aE = F
		aF = aq
		aG = ao
		aH = ap
		aI = G
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if dA&31 != 12 {
		aE = F
		aF = aq
		aG = ao
		aH = ap
		aI = G
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = bK & -2
	aU = bL
	t = bL
	n = d + 16
	q = bK
	goto N
O:
	ar = aU
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = base.B2i32(ar == 25615168)
	if ar == 25615168 {
		bN = ar
		bO = bM
		goto T
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	if aV != 0 {
		ar = aV
		goto av
	}
	aW = aV
	aX = bM
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5123(m, t, 25615168)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		H = B
		I = s
		J = aW
		K = t
		L = e
		N = l
		O = n
		P = d
		Q = q
		R = j
		S = aX
		W = ad
		T = aa
		U = f
		V = 5
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bP = e + 20
	if q&1 == 0 {
		goto aw
	}
	c = bP
ax:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bQ
	dH = 1
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = e
	p = c + 16
	if l == bQ {
		goto ay
	}
	if 1000000000 <= uint64(ad) {
		goto az
	}
	a5 = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC-1 < a5 {
		C = B
		D = s
		h = c
		u = t
		v = e
		w = aC
		E = n
		x = a5
		r = j
		y = p
		z = f
		goto a
	}
	b9 = aC<<2 + 12
	a6 = b9 + d
	ca = aC
	a7 = b9 + c
	cb = a5
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	aD = base.I32_div_u_s(cc, s)
	*(*int32)(unsafe.Add(a, uint32(a7))) = (cc-aD*s)*B + cb
	cd = 4
	ce = a7 - cd
	cf = a6 - cd
	a8 = ca - 1
	if a8 != 0 {
		a6 = cf
		ca = a8
		a7 = ce
		cb = aD
		goto aA
	}
	C = B
	D = s
	h = c
	u = aD
	v = cf
	w = a8
	E = ce
	x = aD
	r = j
	y = p
	z = f
	goto a
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(bP)))
	c = dG
	goto ax
ay:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	ab = base.I32_extend16_s(aY)
	switch aY {
	case 0:
		goto aB
	case 1:
		goto f
	case 2:
		goto aC
	case 3:
		goto g
	default:
	}
	switch aY - 65533 {
	case 0:
		goto g
	default:
	case 2:
		goto f
	}
aC:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	if 0 < ab {
		goto aD
	}
	bW = -2
aE:
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(bW)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = base.B2i32(uint32(aZ) < uint32(as))
	if uint32(aZ) < uint32(as) {
		goto aF
	}
	a0 = as
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	aA = a0 << 2
	if aA == 0 {
		C = aA
		D = as
		h = c
		u = bX
		v = e
		w = l
		E = n
		x = q
		r = j
		y = p
		z = f
		goto a
	}
	base.MemoryCopy(m, p, n, aA)
	C = aA
	D = as
	h = c
	u = bX
	v = e
	w = l
	E = n
	x = q
	r = j
	y = p
	z = f
	goto a
f:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY
	if bY < ab {
		goto aH
	}
	b0 = c + 12
	dM = 65535
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(dM)
	C = b0
	D = ab
	h = c
	u = t
	v = e
	w = l
	E = n
	x = q
	r = j
	y = p
	z = f
	goto a
g:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bT
	if bT < ab {
		goto aI
	}
	bV = c + 12
	dJ = 65533
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(dJ)
	C = bV
	D = ab
	h = c
	u = t
	v = e
	w = l
	E = n
	x = q
	r = j
	y = p
	z = f
	goto a
aB:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR
	bS = c + 12
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(bR)
	C = bS
	D = ab
	h = c
	u = t
	v = e
	w = l
	E = n
	x = q
	r = j
	y = p
	z = f
	goto a
aI:
	bU = c + 12
	dI = 3
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(dI)
	C = bU
	D = ab
	h = c
	u = t
	v = e
	w = l
	E = n
	x = q
	r = j
	y = p
	z = f
	goto a
aD:
	bW = 2
	goto aE
aF:
	a0 = aZ
	goto aG
aH:
	bZ = c + 12
	dL = 1
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(dL)
	C = bZ
	D = ab
	h = c
	u = t
	v = e
	w = l
	E = n
	x = q
	r = j
	y = p
	z = f
	goto a
az:
	b1 = 0
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB == b1 {
		co = c
		cp = t
		cq = e
		cr = l
		cs = n
		ct = q
		ba = p
		bb = aB
		bc = b1
		goto ab
	}
	a1 = p
	b2 = 0
	a2 = n
	b3 = aB
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b4 = base.I32_div_u_s(a3, s)
	*(*int32)(unsafe.Add(a, uint32(a1))) = B*b2 + b4
	b5 = 4
	b6 = a1 + b5
	b7 = a2 + b5
	b8 = a3 - s*b4
	a4 = b3 - 1
	if a4 != 0 {
		a1 = b6
		b2 = b8
		a2 = b7
		b3 = a4
		goto aJ
	}
	cg = c
	ch = a3
	ci = b6
	a9 = b8
	cj = b7
	ck = a4
	cl = p
	cm = aB
	goto Y
V:
	m.StepsLeft = b - 1
	Fn5124(m, e, 25242190)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		H = B
		I = s
		J = aE
		K = aF
		L = e
		N = l
		O = aG
		P = d
		Q = aH
		R = j
		S = aI
		W = ad
		T = aa
		U = f
		V = 6
		goto b
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cn = B
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(ba+bb<<2))) = bc
	cu = j + 1
	goto ad
ae:
	bd = h + aa<<2 + 12
	cv = aa + 1
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = cv - 1
	cw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cw == 0 {
		bd = bd - 4
		cv = be
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = be
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(dT)
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx
	bf = cx
	bg = be
	bh = cw
	goto af
ag:
	m.StepsLeft = b - 1
	dV = Fn656(m, h, r)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		H = bf
		I = bg
		J = h
		K = u
		L = v
		N = w
		O = bh
		P = d
		Q = x
		R = r
		S = y
		W = ad
		T = aa
		U = z
		V = 7
		goto b
	}
	cy = dV
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = g + 32
	ed = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ed
	aJ = g + 16
	goto aj
ak:
	m.StepsLeft = b - 1
	dZ = Fn741(m, aJ)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		H = aJ
		I = bg
		J = h
		K = u
		L = v
		N = w
		O = bh
		P = d
		Q = x
		R = r
		S = y
		W = ad
		T = aa
		U = z
		V = 8
		goto b
	}
	cz = dZ
	goto al
am:
	m.G0 = g + 48
	m.StepsLeft = b
	return cA
}
func Fn1424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dz, dA, dB, dC, dD, z, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, g, x, y, T, b1, b2, L, U, V, W, dO, dP, dQ, dR, dS int32
	var dT, dU, h, dV, dW, b3, N, i, dX, dY, b4, a0, a1, ap, G, aq int32
	var dZ, X, b5, a2, a3, a4, d0, b6, d1, d2, b7, ar, d3, a5, b8, d4 int32
	var a6, d5, b9, Y, Z, c, d6, aa, ca, a7, a8, a9, d7, cb, d8, d9 int32
	var ba, bb, ea, eb, as, at, cc, cd, ce, bc, O, cf, ec, bd, be, ab int32
	var cg, bf, ac, v, e, A, f, B, w, ed, ch, ee, ef, au, eg, bg int32
	var eh, ei, ej, ek, el, av, em, en, eo, ep, bh, aw, ci, cj, eq, er int32
	var es, et, eu, ev, ew, ck, ex, ey, bi, cl, bj, bk, ez, cm, cn, eA int32
	var eB, co, eC, eD, eE, eF, eG, eH, eI, ax, eJ, eK, eL, cp, eM, bl int32
	var eN, cq, cr, ay, eO, bm, eP, eQ, eR, eS, eT, cs, eU, eV, az, ct int32
	var eW, eX, eY, eZ, e0, e1, e2, cu, e3, cv, H, cw, e4, e5, e6, cx int32
	var e7, e8, bn, e9, cy, fa, fb, fc, fd, fe, ff, fg, cz, fh, fi, fj int32
	var cA, fk, cB, fl, fm, aA, fn, cC, fo, fp, fq, fr, fs, cD, ft, fu int32
	var I, cE, fv, fw, fx, fy, fz, fA, fB, cF, fC, fD, bo, fE, fF, bp int32
	var fG, cG, cH, fH, fI, cI, cJ, fJ, fK, fL, fM, fN, fO, fP, cK, fQ int32
	var fR, fS, cL, fT, aB, fU, cM, cN, cO, bq, C, D, fV, aC, fW, fX int32
	var aD, fY, cP, fZ, f0, f1, f2, f3, aE, f4, f5, f6, f7, aF, br, bs int32
	var cQ, f8, f9, ga, gb, gc, gd, ge, cR, gf, gg, gh, bt, bu, gi, cS int32
	var gj, gk, cT, gl, gm, gn, gp, gq, gr, gs, aG, gt, gu, gv, cU, gw int32
	var j, gx, gy, cV, gz, bv, aH, gA, gB, gC, cW, aI, gD, aJ, gE, aK int32
	var gF, gG, gH, gI, gJ, bw, gK, gL, gM, ad, cX, cY, gN, gO, gP, gQ int32
	var gR, gS, gT, ae, gU, gV, cZ, c0, J, c1, af, gW, gX, gY, c2, gZ int32
	var g0, bx, g1, aL, g2, ag, g3, g4, c3, g5, aM, g6, c4, g7, aN, g8 int32
	var g9, ha, by, hb, bz, hc, hd, he, aO, aP, aQ, hf, hg, hh, hi, hj int32
	var hk, bA, hl, hm, hn, c5, ho, c6, hp, hq, aR, hr, c7, hs, ht, hu int32
	var hv, hw, c8, hx, hy, K, c9, hz, hA, hB, hC, hD, hE, hF, da, hG int32
	var hH, bB, hI, hJ, bC, hK, db, dc, hL, hM, dd, de, hN, hO, hP, hQ int32
	var hR, hS, hT, df, hU, hV, hW, dg, hX, bD, hY, P, Q, hZ, dh, h0 int32
	var h1, h2, h3, h4, di, h5, h6, d, dj, h7, h8, h9, ia, ib, ic, id int32
	var aS, ie, ig, dk, bE, ih, dl, ii, ij, R, ik, bF, il, im, dm, bG int32
	var in, io, dn, ip, aT, iq, ir, is, it, do, iu, iv, bH, bI, iw, ix int32
	var iy, iz, iA, iB, dp, iC, iD, iE, iF, iG, bJ, dq, iH, iI, dr, aU int32
	var aV, bK, aW, iJ, aX, iK, iL, iM, iN, ds, bL, iO, dt, bM, iP, iQ int32
	var iR, ah, ai, S, aj, ak, al, am, an, ao, iS, iT, iU, aY, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, iV, iW, iX, iY, iZ, i0, bV, i1, i2, i3 int32
	var aZ, bW, bX, i4, i5, i6, i7, i8, i9, ja, bY, jb, du, jc, jd, bZ int32
	var je, dv, jf, jg, dw, dx, jh, ji, jj, jk, jl, jm, b0, jn, jo, jp int32
	var jq, jr, k, l, n, o, p, q, r, s, t, u, js, jt, ju, jv int32
	var jw, jx, E, jy, jz, jA int32
	var dy int64
	F = 0
	dz = m.G1
	if dz == 2 {
		goto s
	}
	g = l0
	x = l1
	y = l2
	T = F
	b1 = F
	b2 = F
	L = F
	U = F
	V = F
	W = F
t:
	dO = m.G1
	if dO == 2 {
		goto u
	}
	h = F
v:
	dV = m.G1
	if dV == 0 {
		goto w
	}
	N = b1
	i = b2
x:
	dX = m.G1
	if dX == 0 {
		goto y
	}
	a1 = T
	ap = N
	G = U
	aq = V
z:
	dZ = m.G1
	if dZ == 0 {
		goto A
	}
	a3 = a1
	a4 = W
B:
	d0 = m.G1
	b6 = 0
	if base.B2i32(d0 == b6)|base.B2i32(h == b6) != 0 {
		goto C
	}
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	b7 = a3
	ar = a4
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	b9 = y
	Y = b7
	Z = L
	c = aq
H:
	d6 = m.G1
	if d6 == 0 {
		goto I
	}
	a8 = b9
	a9 = ap
J:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
L:
	d9 = m.G1
	if d9 == 0 {
		goto M
	}
	ba = a8
	bb = a9
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	bf = g
	ac = x
	v = ba
	e = Y
	A = bb
	f = Z
	B = G
	w = ar
P:
	ed = m.G1
	if ed == 0 {
		goto Q
	}
	au = bf
R:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 2) != 0 {
		goto S
	}
	bl = au
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	ay = bl
V:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	cB = ay
X:
	fl = m.G1
	if fl == 0 {
		goto Y
	}
	aA = cB
Z:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	aB = v
ab:
	fU = m.G1
	if fU != 0 {
		goto ac
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	cN = e + 8
	cO = 853
ad:
	bq = aA
	C = cN
	D = cO
f:
	fV = m.G1
	if fV != 0 {
		goto ae
	}
	aC = base.B2i32(w == 0)
af:
	fW = m.G1
	if fW == 0 {
		goto ag
	}
	aD = aC
ah:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	j = e
aj:
	gx = m.G1
	if gx == 0 {
		goto ak
	}
	aH = aD
al:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
an:
	gC = m.G1
	if gC == 0 {
		P = aH
		Q = j
		goto b
	}
	cW = aH
	aI = j
ao:
	gD = m.G1
	if gD != 0 {
		goto ap
	}
	aJ = i + 8
aq:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
	c6 = aJ
as:
	hp = m.G1
	if hp == 0 {
		goto at
	}
	aR = c6
au:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 8) != 0 {
		goto av
	}
	bD = aR
aw:
	hY = m.G1
	if hY == 0 {
		goto ax
	}
ay:
	P = bD
	Q = aI
b:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
aA:
	iG = m.G1
	if iG == 0 {
		goto aB
	}
	aU = P
	aV = Q
	bK = A
	aW = B
aC:
	iJ = m.G1
	if iJ == 0 {
		goto aD
	}
	aX = bK
aE:
	iK = m.G1
	if iK|aX != 0 {
		goto aF
	}
	bL = f >> 1
aG:
	iO = m.G1
	if iO != 0 {
		goto aH
	}
	dt = bL - 1
aI:
	bM = dt
aJ:
	iP = m.G1
	if iP == 0 {
		goto aK
	}
	ah = aU
	ai = D
	S = C
	aj = aV
	ak = bM
	al = f
	am = aW
	an = c
	ao = w
d:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 11) != 0 {
		goto aL
	}
aM:
	iU = m.G1
	if iU == 0 {
		goto aN
	}
	aY = ah
	bN = ai
	bO = S
	bP = aj
	bQ = ak
	bR = al
	bS = am
	bT = an
	bU = ao
g:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(h == 12) != 0 {
		goto aO
	}
aP:
	jr = m.G1
	if jr == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 40
	dD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+36))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = dE
	x = dN
	y = dF
	T = dG
	b1 = dH
	b2 = dI
	L = dJ
	U = dK
	V = dL
	W = dM
	goto t
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = u
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 40
	m.StepsLeft = b
	return 0
u:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto v
w:
	dW = m.G0
	b3 = dW - 16
	m.G0 = b3
	N = base.B2i32(y == 0)
	i = b3
	goto x
y:
	if N != 0 {
		ah = g
		ai = x
		S = y
		aj = T
		ak = N
		al = L
		am = U
		an = V
		ao = W
		goto d
	}
	if y&3 != 0 {
		ah = g
		ai = x
		S = y
		aj = T
		ak = N
		al = L
		am = U
		an = V
		ao = W
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	if dY&31 != 12 {
		ah = g
		ai = x
		S = y
		aj = T
		ak = N
		al = L
		am = U
		an = V
		ao = W
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a0 = b4 & -2
	a1 = a0
	ap = a0
	G = a0
	aq = b4
	goto z
A:
	X = a1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = base.B2i32(X == 25742024)
	if X == 25742024 {
		b7 = X
		ar = b5
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if a2 != 0 {
		X = a2
		goto aR
	}
	a3 = a2
	a4 = b5
	goto B
C:
	m.StepsLeft = b - 1
	Fn5123(m, G, 25742024)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		k = g
		l = x
		n = y
		o = a3
		p = ap
		q = L
		r = G
		s = aq
		t = a4
		u = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a5 = y + 20
	b8 = aq & 1
	if b8 == 0 {
		goto aS
	}
	a6 = a5
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b9 = a6
	Y = a5
	Z = b8
	c = d5
	goto H
aS:
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = d4
	goto aT
I:
	aa = ap
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = base.B2i32(aa == 25742024)
	if aa == 25742024 {
		ba = ca
		bb = aa
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if a7 != 0 {
		aa = a7
		goto aU
	}
	a8 = ca
	a9 = a7
	goto J
K:
	m.StepsLeft = b - 1
	Fn5123(m, G, 25742024)
	a = m.M
	b = m.StepsLeft
	cb = 1
	d8 = m.G1
	if d8 == cb {
		k = g
		l = x
		n = a8
		o = Y
		p = a9
		q = Z
		r = G
		s = c
		t = ar
		u = cb
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if Z == 0 {
		goto aV
	}
	as = Y
aW:
	if g <= 0 {
		aY = g
		bN = x
		bO = ba
		bP = as
		bQ = bb
		bR = Z
		bS = G
		bT = c
		bU = ar
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	if g != 1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	ce = 1
	bc = ce
	O = ce
aY:
	if uint32(g) <= uint32(O) {
		goto aZ
	}
	cf = O << 2
	ec = *(*int32)(unsafe.Add(a, uint32(cf+x)))
	bd = cf
	be = ec
	ab = O + 1
a0:
	cg = base.B2i32(g != ab)
	if g != ab {
		aY = g
		bN = cg
		bO = at
		bP = as
		bQ = bd
		bR = be
		bS = ab
		bT = c
		bU = bc
		goto g
	}
	bf = base.B2i32(at == 0)
	ac = cg
	v = at
	e = as
	A = bd
	f = be
	B = ab
	w = bc
	goto P
aV:
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	as = eb
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cc
	cd = 2
	bc = base.B2i32(cc == cd)
	O = cd
	goto aY
aZ:
	bd = O
	be = 2
	ab = O
	goto a0
Q:
	if bf != 0 {
		goto h
	}
	if v&3 != 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	ee = base.B2i32(ch&31 != 11)
	if ch&31 == 11 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
		bq = ee
		C = v
		D = 851
		goto f
	}
h:
	ef = *(*int32)(unsafe.Add(a, _consts[15]))
	au = ef
	goto R
S:
	bg = 0
	eh = m.G1
	if eh == 2 {
		goto a1
	}
	bh = v
	aw = au
	ci = bg
	cj = bg
a2:
	eq = m.G1
	if eq == 2 {
		goto a3
	}
	ck = bg
a4:
	ex = m.G1
	if ex == 0 {
		goto a5
	}
	bj = ci
	bk = cj
a6:
	ez = m.G1
	cm = 0
	if base.B2i32(ez == cm)|base.B2i32(ck == cm) != 0 {
		goto a7
	}
	co = aw
a8:
	eC = m.G1
	if eC == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		k = au
		l = ac
		n = v
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 2
		goto a
	}
	bl = cp
	goto T
a1:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	en = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bh = em
	aw = en
	ci = ep
	cj = eo
	goto a2
ba:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = cn
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bj
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	cp = 0
	goto i
a3:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ck = ew
	goto a4
a5:
	ey = m.G0
	bi = ey - 16
	m.G0 = bi
	cl = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cl
	bj = cl
	bk = bi
	goto a6
a7:
	cn = 0
	m.StepsLeft = b - 1
	eA = Fn10898(m, bj, bh, aw, cn)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto ba
	}
	co = eA
	goto a8
a9:
	m.G0 = bk + 16
	cp = co
	goto i
U:
	cq = 0
	cr = base.B2i32(bl == cq)
	if cr != cq {
		ay = i + 12
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	bq = cr
	C = v
	D = 852
	goto f
W:
	bm = 0
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	az = ay
	ct = bm
bc:
	eW = m.G1
	if eW == 2 {
		goto bd
	}
	cu = bm
be:
	e3 = m.G1
	if e3 == 0 {
		goto bf
	}
	H = ct
	cw = bm
bg:
	e4 = m.G1
	if e4 == 0 {
		goto bh
	}
bi:
	e6 = m.G1
	cx = 0
	if base.B2i32(e6 == cx)|base.B2i32(cu == cx) != 0 {
		goto bj
	}
	bn = H
bk:
	e9 = m.G1
	if e9 == 0 {
		goto bl
	}
bm:
	cy = bn
bn:
	fa = m.G1
	if fa == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fk = m.G1
	if fk == 1 {
		k = ay
		l = ac
		n = v
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 3
		goto a
	}
	cB = cA
	goto X
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cs)))
	eV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	az = eU
	ct = eV
	goto bc
bp:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = H
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 8
	cA = 0
	goto j
bd:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cu = e2
	goto be
bf:
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	H = cv
	cw = base.B2i32(cv == 0)
	goto bg
bh:
	if cw != 0 {
		goto k
	}
	if H&3 != 0 {
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if e5&31 == 5 {
		cy = H
		goto bn
	}
k:
	goto bi
bj:
	m.StepsLeft = b - 1
	e7 = Fn7669(m, H, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bp
	}
	bn = e7
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(az))) = bn
	goto bm
bo:
	cA = cy
	goto j
Y:
	fm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = fm
	goto Z
aa:
	cC = 0
	fo = m.G1
	if fo == 2 {
		goto bq
	}
	I = aA
	cE = cC
br:
	fv = m.G1
	if fv == 2 {
		goto bs
	}
	cF = cC
bt:
	fC = m.G1
	if fC == 0 {
		goto bu
	}
	bo = cE
bv:
	fE = m.G1
	if fE == 0 {
		goto bw
	}
	bp = bo
bx:
	fG = m.G1
	cG = 0
	if base.B2i32(fG == cG)|base.B2i32(cF == cG) != 0 {
		goto by
	}
	cI = I
bz:
	cJ = cI
bA:
	fJ = m.G1
	if fJ == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fT = m.G1
	if fT == 1 {
		k = aA
		l = ac
		n = v
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 4
		goto a
	}
	aB = cL
	goto ab
bq:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cD)))
	fu = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	I = ft
	cE = fu
	goto br
bC:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = I
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = bp
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 8
	cL = 0
	goto l
bs:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cF = fB
	goto bt
bu:
	fD = *(*int32)(unsafe.Add(a, uint32(I)))
	bo = base.B2i32(fD&18432 == 2048)
	goto bv
bw:
	if bo != 0 {
		cJ = I
		goto bA
	}
	m.StepsLeft = b - 1
	fF = Fn7626(m, I)
	a = m.M
	b = m.StepsLeft
	bp = fF
	goto bx
by:
	cH = 1
	m.StepsLeft = b - 1
	fH = Fn9531(m, bp, I, cH)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == cH {
		goto bC
	}
	cI = fH
	goto bz
bB:
	cL = cJ
	goto l
ac:
	cN = aB
	cO = ac
	goto ad
ae:
	aC = bq
	goto af
ag:
	if aC != 0 {
		cW = aC
		aI = e
		goto ao
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aD = fX
	goto ah
ai:
	cP = 0
	fZ = m.G1
	if fZ == 2 {
		goto bD
	}
	aF = 25354366
	br = 8
	bs = aD
	cQ = cP
bE:
	f8 = m.G1
	if f8 == 2 {
		goto bF
	}
	cR = cP
bG:
	gf = m.G1
	if gf == 0 {
		goto bH
	}
	bt = bs
	bu = cQ
bI:
	gi = m.G1
	cS = 0
	if base.B2i32(gi == cS)|base.B2i32(cR == cS) != 0 {
		goto bJ
	}
	cT = aF
bK:
	gl = m.G1
	if gl == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gw = m.G1
	if gw == 1 {
		k = aD
		l = D
		n = C
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 5
		goto a
	}
	j = cU
	goto aj
bD:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 16
	f3 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = f4
	br = f5
	bs = f6
	cQ = f7
	goto bE
bM:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bu
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 16
	cU = 0
	goto m
bF:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cR = ge
	goto bG
bH:
	gg = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	gh = Fn4604(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = gh
	bu = gg
	goto bI
bJ:
	m.StepsLeft = b - 1
	gj = Fn9555(m, bu, aF, br, bt)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto bM
	}
	cT = gj
	goto bK
bL:
	cU = cT
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	gy = base.B2i32(j == 0)
	if j == 0 {
		P = gy
		Q = j
		goto b
	}
	cV = j & 3
	if cV != 0 {
		P = cV
		Q = j
		goto b
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bv = gz & 8
	if bv != 0 {
		P = bv
		Q = j
		goto b
	}
	aH = bv
	goto al
am:
	m.StepsLeft = b - 1
	Fn10611(m, j)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		k = aH
		l = D
		n = C
		o = j
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 6
		goto a
	}
	goto an
ap:
	aJ = cW
	goto aq
ar:
	aK = 0
	gF = m.G1
	if gF == 2 {
		goto bN
	}
	ad = aJ
	cX = aK
	cY = aK
bO:
	gN = m.G1
	if gN == 2 {
		goto bP
	}
	ae = aK
bQ:
	gU = m.G1
	if gU == 0 {
		goto bR
	}
	J = cX
	c1 = aK
	af = cY
bS:
	gW = m.G1
	if gW == 0 {
		goto bT
	}
bU:
	gY = m.G1
	c2 = 0
	if base.B2i32(gY == c2)|base.B2i32(ae == c2) != 0 {
		goto bV
	}
	bx = J
bW:
	g1 = m.G1
	if g1 == 0 {
		goto bX
	}
bY:
	aL = bx
bZ:
	g2 = m.G1
	if g2 != 0 {
		goto b0
	}
	ag = af + 12
b1:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ae == 1) != 0 {
		goto b2
	}
	aM = aL
b3:
	g6 = m.G1
	if g6 == 0 {
		goto b4
	}
	aN = aM
b5:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(ae == 2) != 0 {
		goto b6
	}
b7:
	ha = m.G1
	if ha == 0 {
		goto b8
	}
	by = aN
b9:
	hb = m.G1
	if hb == 0 {
		goto ca
	}
	bz = by
cb:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(ae == 3) != 0 {
		goto cc
	}
cd:
	he = m.G1
	if he == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ho = m.G1
	if ho == 1 {
		k = aJ
		l = D
		n = C
		o = aI
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 7
		goto a
	}
	c6 = c5
	goto as
bN:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(bw)))
	gL = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ad = gK
	cX = gL
	cY = gM
	goto bO
c:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aQ
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aO
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = af
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	c5 = 0
	goto n
bP:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	ae = gT
	goto bQ
bR:
	gV = m.G0
	cZ = gV - 16
	m.G0 = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	J = c0
	c1 = base.B2i32(c0 == 0)
	af = cZ
	goto bS
bT:
	if c1 != 0 {
		goto o
	}
	if J&3 != 0 {
		goto o
	}
	gX = *(*int32)(unsafe.Add(a, uint32(J)))
	if gX&31 == 5 {
		aL = J
		goto bZ
	}
o:
	goto bU
bV:
	m.StepsLeft = b - 1
	gZ = Fn7669(m, J, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aO = ad
		aP = J
		aQ = 0
		goto c
	}
	bx = gZ
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx
	goto bY
b0:
	ag = ad
	goto b1
b2:
	m.StepsLeft = b - 1
	g4 = Fn9629(m, aL, ag)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	g5 = m.G1
	if g5 == c3 {
		aO = ag
		aP = aL
		aQ = c3
		goto c
	}
	aM = g4
	goto b3
b4:
	if aM != 0 {
		by = aM
		goto b9
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[17]))
	g7 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if g7 != 0 {
		bz = c4
		goto cb
	}
	aN = c4
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5083(m, aN, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		aO = ag
		aP = aN
		aQ = 2
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.G0 = af + 16
	c5 = by
	goto n
cc:
	m.StepsLeft = b - 1
	Fn5083(m, bz, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		aO = ag
		aP = bz
		aQ = 3
		goto c
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	hq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = hq
	goto au
av:
	c7 = 0
	hs = m.G1
	if hs == 2 {
		goto cf
	}
	K = aR
	c9 = c7
cg:
	hz = m.G1
	if hz == 2 {
		goto ch
	}
	da = c7
ci:
	hG = m.G1
	if hG == 0 {
		goto cj
	}
	bB = c9
ck:
	hI = m.G1
	if hI == 0 {
		goto cl
	}
	bC = bB
cm:
	hK = m.G1
	db = 0
	if base.B2i32(hK == db)|base.B2i32(da == db) != 0 {
		goto cn
	}
	dd = K
co:
	de = dd
cp:
	hN = m.G1
	if hN == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hX = m.G1
	if hX == 1 {
		k = aR
		l = D
		n = C
		o = aI
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 8
		goto a
	}
	bD = dg
	goto aw
cf:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 8
	hw = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(c8)))
	hy = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	K = hx
	c9 = hy
	goto cg
cr:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(df))) = K
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = bC
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	dg = 0
	goto p
ch:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	da = hF
	goto ci
cj:
	hH = *(*int32)(unsafe.Add(a, uint32(K)))
	bB = base.B2i32(hH&18432 == 2048)
	goto ck
cl:
	if bB != 0 {
		de = K
		goto cp
	}
	m.StepsLeft = b - 1
	hJ = Fn7626(m, K)
	a = m.M
	b = m.StepsLeft
	bC = hJ
	goto cm
cn:
	dc = 1
	m.StepsLeft = b - 1
	hL = Fn9531(m, bC, K, dc)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == dc {
		goto cr
	}
	dd = hL
	goto co
cq:
	dg = de
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bD
	goto ay
az:
	dh = 0
	h0 = m.G1
	if h0 == 2 {
		goto cs
	}
	d = c
	dj = dh
ct:
	h7 = m.G1
	if h7 == 2 {
		goto cu
	}
	aS = dh
cv:
	ie = m.G1
	if ie == 0 {
		goto cw
	}
	bE = dj
cx:
	ih = m.G1
	dl = 0
	if base.B2i32(ih == dl)|base.B2i32(aS == dl) != 0 {
		goto cy
	}
	R = bE
cz:
	ik = m.G1
	if ik == 0 {
		goto cA
	}
	bG = R
cB:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(aS == 1) != 0 {
		goto cC
	}
	aT = bG
cD:
	iq = m.G1
	if iq == 0 {
		goto cE
	}
cF:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(aS == 2) != 0 {
		goto cG
	}
	do = aT
cH:
	iu = m.G1
	if iu == 0 {
		goto cI
	}
q:
	iF = m.G1
	if iF == 1 {
		k = P
		l = D
		n = C
		o = Q
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 9
		goto a
	}
	goto aA
cs:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 8
	h4 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(di)))
	h6 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	d = h5
	dj = h6
	goto ct
e:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = bI
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = d
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = bH
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 8
	goto q
cu:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aS = id
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = -1
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	dk = ig | 32
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(dk)
	bE = dk
	goto cx
cy:
	m.StepsLeft = b - 1
	ii = Fn5822(m, 76)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		bH = bE
		bI = 0
		goto e
	}
	R = ii
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(R))) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bF
	il = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	im = il | 31
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(im)
	dm = d + 248
	m.StepsLeft = b - 1
	Fn9174(m, dm)
	a = m.M
	b = m.StepsLeft
	dy = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d)+268)) = dy
	*(*int64)(unsafe.Add(a, uint32(d)+260)) = dy
	bG = dm
	goto cB
cC:
	m.StepsLeft = b - 1
	io = Fn4012(m)
	a = m.M
	b = m.StepsLeft
	dn = 1
	ip = m.G1
	if ip == dn {
		bH = bG
		bI = dn
		goto e
	}
	aT = io
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = aT
	goto cF
cG:
	m.StepsLeft = b - 1
	is = Fn8396(m)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		bH = aT
		bI = 2
		goto e
	}
	do = is
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = do
	m.StepsLeft = b - 1
	iv = Fn4658(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = iv
	goto q
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dq = bJ + 16
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1)))
	if iH&32 != 0 {
		goto cJ
	}
	dr = dq
cK:
	aU = dr
	aV = bJ
	bK = 0
	aW = base.B2i32(f == 2)
	goto aC
cJ:
	iI = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = iI
	goto cK
aD:
	if aW != 0 {
		bM = bK
		goto aJ
	}
	aX = base.B2i32(f&1 == 0)
	goto aE
aF:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(h == 10) != 0 {
		goto cL
	}
	ds = aX
cM:
	bL = ds
	goto aG
cL:
	m.StepsLeft = b - 1
	iM = Fn7454(m, f)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		k = aU
		l = D
		n = C
		o = aV
		p = aX
		q = f
		r = aW
		s = c
		t = w
		u = 10
		goto a
	}
	ds = iM
	goto cM
aH:
	dt = bL
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bM
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	iR = iQ & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(iR)
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
aL:
	m.StepsLeft = b - 1
	Fn5124(m, S, 25217511)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		k = ah
		l = ai
		n = S
		o = aj
		p = ak
		q = al
		r = am
		s = an
		t = ao
		u = 11
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iW = m.G1
	if iW == 2 {
		goto cN
	}
	aZ = aY
	bW = 1
	bX = 3
cO:
	i4 = m.G1
	if i4 == 2 {
		goto cP
	}
	bY = 0
cQ:
	jb = m.G1
	du = 0
	if base.B2i32(jb == du)|base.B2i32(bY == du) != 0 {
		goto cR
	}
	bZ = aZ
cS:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(bY == 1) != 0 {
		goto cT
	}
cU:
	jg = m.G1
	if jg == 0 {
		goto cV
	}
cW:
	jq = m.G1
	if jq == 1 {
		k = aY
		l = bN
		n = bO
		o = bP
		p = bQ
		q = bR
		r = bS
		s = bT
		t = bU
		u = 12
		goto a
	}
	goto aP
cN:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 12
	i0 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	i2 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aZ = i1
	bW = i2
	bX = i3
	goto cO
r:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = dx
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = dw
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bX
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 12
	goto cW
cP:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	bY = ja
	goto cQ
cR:
	m.StepsLeft = b - 1
	jc = Fn10851(m, aZ, bW, bX)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		dw = aZ
		dx = 0
		goto r
	}
	bZ = jc
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn5257(m, bZ)
	a = m.M
	b = m.StepsLeft
	dv = 1
	jf = m.G1
	if jf == dv {
		dw = bZ
		dx = dv
		goto r
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1793(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var bL, am, an, ao, bM, ap, E, t, aq, bN, ar, as, at, W, bO, F int32
	var au, G, h, av, H, I, bP, aw, ax, ay, bQ, az, bR, bS, aA, aB int32
	var bT, aC, X, Y, aD, aE, bU, aF, bV, bW, aG, bX, Z, aH, J, bY int32
	var aI, bZ, aJ, b0, b1, aK, b2, b3, b4, b5, b6, b7, b8, aL, b9, ca int32
	var cb, aM, cc, cd, ce, k, b, aN, aO, aP, cf, cg, aQ, ch, ci, aR int32
	var aS, cj, ck, cl, cm, aT, aU, aV, i, cn, co, cp, cq, cr, cs, aW int32
	var ct, o, cu, cv, cw, cx, cy, u, cz, cA, cB, s, e, K, L, p int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, aX, cL, v, aY, cM, cN, cO int32
	var w, A, aZ, cP, q, x, cQ, cR, aa, cS, ab, ac, a0, a1, N, cT int32
	var ad, cU, cV, cW, cX, a2, cY, a3, a4, a5, ae, r, cZ, c0, c1, c2 int32
	var c3, O, c4, c5, a6, P, af, a7, a8, c6, a9, Q, c7, B, C, f int32
	var ag, g, c8, ah, c9, da, db, dc, dd, de, df, dg, dh, di, ba, dj int32
	var bb, bc, bd, D, dk, ai, R, be, dl, dm, bf, y, bg, bh, S, dn int32
	var do, l, bi, dp, dq, z, dr, T, ds, bj, bk, bl, dt, bm, du, dv int32
	var bn, bo, dw, bp, aj, ak, bq, br, dx, bs, dy, dz, bt, dA, al, bu int32
	var U, dB, bv, dC, bw, dD, bx, dE, by, bz, dF, dG, dH, dI, dJ, dK int32
	var n, c, bA, bB, bC, dL, dM, bD, dN, dO, bE, bF, dP, dQ, dR, dS int32
	var bG, bH, bI, j, dT, dU, dV, dW, dX, dY, bJ, dZ, bK, V int32
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = bL - 5
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(am) < uint32(an) {
		goto n
	}
	ao = an
o:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+4))
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	E = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	ar = (bN + 42) >> 3
	if uint32(aq) < uint32(ar) {
		w = t
		A = E
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	W = as - at
	bO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	F = W + bO
	au = aq - ar
	if uint32(F) < uint32(au) {
		goto q
	}
	G = au
r:
	if 65535 <= uint32(G) {
		goto s
	}
	h = G
t:
	if uint32(h) < uint32(ao) {
		goto u
	}
v:
	av = 0
	H = base.B2i32(l1 == 4) & base.B2i32(F == h)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	if 14 <= I {
		goto w
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
	aC = int32(int64(bT) | int64(H<<(uint(I)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(aC)
	X = aC
	Y = I + 3
x:
	if 9 <= Y {
		goto y
	}
	if Y <= 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG + 1
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aG+bX))) = uint8(X)
e:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = Z
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(Z)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + J
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bY))) = uint8(av)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI + J
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aI+bZ))) = uint8(Z)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + J
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = 65535
	*(*uint8)(unsafe.Add(a, uint32(aJ+b0))) = uint8(b1)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK + J
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b3 = 255
	*(*uint8)(unsafe.Add(a, uint32(aK+b2))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b4 + av
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(b5+b6-4))) = uint8(h)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = 8
	b9 = int32(uint32(h) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b7+b8-3))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aM = h ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ca+cb-2))) = uint8(aM)
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ce = int32(uint32(aM) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cc+cd-1))) = uint8(ce)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if aN == 16 {
		goto z
	}
	if aN < 8 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(aS+cj))) = uint8(ck)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	aT = cm - 8
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aT
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aU) < uint32(aV) {
		goto C
	}
	i = aV
D:
	if i == 0 {
		goto f
	}
	if i != 0 {
		goto E
	}
F:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cp + i
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq + i
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cr + i
	cs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cs - i
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW - i
	if aW != i {
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
f:
	if as != at {
		goto G
	}
	s = h
H:
	if s != 0 {
		goto I
	}
J:
	if H == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = cO
	A = 0
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aZ == ap {
		goto K
	}
	q = ap - aZ
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(x) <= uint32(q) {
		goto L
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(q) < uint32(cS-ab) {
		ad = ab
		goto g
	}
	ac = ab - x
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ac
	if ac != 0 {
		goto M
	}
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if uint32(a1) <= 1 {
		goto O
	}
P:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if uint32(cT) <= uint32(N) {
		ad = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = N
	ad = N
g:
	if q != 0 {
		goto Q
	}
R:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a2 = cX + q
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a2
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	a4 = cY - a3
	if uint32(q) < uint32(a4) {
		goto S
	}
	a5 = a4
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = a5 + a3
	ae = a2
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ae
	r = ae
V:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if uint32(cZ) < uint32(r) {
		goto W
	}
X:
	if A == 0 {
		goto Y
	}
	switch l1 {
	case 0, 4:
		goto b
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 != 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if r != c2 {
		goto b
	}
	m.StepsLeft = d
	return 1
n:
	ao = am
	goto o
q:
	G = F
	goto r
s:
	h = 65535
	goto t
u:
	if base.B2i32(l1 != 4)&base.B2i32(G == 0) != 0 {
		w = t
		A = E
		goto a
	}
	if F != h {
		w = t
		A = E
		goto a
	}
	if l1 == 0 {
		w = t
		A = E
		goto a
	}
	goto v
w:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
	aw = int32(int64(bP) | int64(H<<(uint(I)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + ay
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ax+bQ))) = uint8(aw)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + ay
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(az+bR))) = uint8(bS)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	aB = int32(uint32(H&65535) >> (uint(16-aA) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(aB)
	X = aB
	Y = aA - 13
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aE
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aD+bU))) = uint8(X)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF + aE
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(aF+bV))) = uint8(bW)
	goto e
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + aP
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(aO+cf))) = uint8(cg)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + aP
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+ch))) = uint8(ci)
	aR = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint16(aR)
	aT = aR
	goto B
C:
	i = aU
	goto D
E:
	cn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, cn, co, i)
	goto F
G:
	if uint32(W) < uint32(h) {
		goto Z
	}
	o = h
aa:
	if o != 0 {
		goto ab
	}
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cy + o
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cz + o
	cA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cA - o
	cB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cB + o
	s = h - o
	goto H
Z:
	o = W
	goto aa
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, cv, cw+cx, o)
	goto ac
I:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L != 0 {
		goto ad
	}
	v = e
	aY = K
ae:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s + aY
	cM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cM - s
	cN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cN + s
	goto J
ad:
	if uint32(L) < uint32(s) {
		goto af
	}
	p = s
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L - p
	if p != 0 {
		goto ah
	}
ai:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+24))
	switch cE - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + p
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cK + p
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	v = aX
	aY = cL
	goto ae
af:
	p = L
	goto ag
ah:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, K, cC, p)
	goto ai
ak:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	m.StepsLeft = d - 1
	cI = Fn1779(m, cH, K, p)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cI
	goto h
aj:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+48))
	m.StepsLeft = d - 1
	cG = Fn1775(m, cF, K, p)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cG
	goto h
K:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	r = cP
	goto V
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = 2
	if x != 0 {
		goto al
	}
am:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aa
	ae = aa
	goto U
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	base.MemoryCopy(m, cQ, cR-x, x)
	goto am
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, a0, x+a0, ac)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = a1 + 1
	goto P
Q:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	base.MemoryCopy(m, cU+ad, cW-q, q)
	goto R
S:
	a5 = q
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = r
	goto X
Y:
	m.StepsLeft = d
	return 3
b:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	O = c3 - r
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if uint32(c5) <= uint32(O) {
		B = O
		C = r
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a6 < P {
		B = O
		C = r
		goto c
	}
	af = r - P
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a6 - P
	if af != 0 {
		goto an
	}
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if uint32(a8) <= 1 {
		goto ap
	}
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a9 = c6 + O
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if uint32(c7) <= uint32(Q) {
		B = a9
		C = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = Q
	B = a9
	C = Q
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(B) < uint32(ag) {
		goto ar
	}
	g = ag
as:
	if g != 0 {
		goto at
	}
	D = C
au:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if uint32(dk) < uint32(D) {
		goto av
	}
aw:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	R = D - ai
	be = 65535
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	bf = dl - (dm+42)>>3
	if uint32(be) <= uint32(bf) {
		goto ax
	}
	y = bf
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(y) < uint32(bg) {
		goto az
	}
	bh = bg
aA:
	if uint32(R) < uint32(bh) {
		goto aB
	}
aC:
	if uint32(R) < uint32(y) {
		goto aD
	}
	l = y
aE:
	bi = 0
	if l1 != 4 {
		z = bi
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq != 0 {
		z = bi
		goto i
	}
	z = base.B2i32(uint32(R) <= uint32(y))
i:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	if 14 <= T {
		goto aF
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
	bp = int32(int64(dw) | int64(z<<(uint(T)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(bp)
	aj = bp
	ak = T + 3
aG:
	if 9 <= ak {
		goto aH
	}
	if ak <= 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + 1
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bt+dA))) = uint8(aj)
j:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = al
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(al)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + U
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bu+dB))) = uint8(l)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv + U
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = 8
	dD = int32(uint32(l) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bv+dC))) = uint8(dD)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bx + U
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	by = l ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(bx+dE))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bz + U
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dG = int32(uint32(by) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bz+dF))) = uint8(dG)
	if l == al {
		goto k
	}
	if l == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, dH+dI, dr+ai, l)
k:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dJ + l
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dK + l
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if bA == 16 {
		goto aI
	}
	if bA < 8 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(bF+dP))) = uint8(dQ)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint16(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	bG = dS - 8
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = bG
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(bH) < uint32(bI) {
		goto aL
	}
	j = bI
aM:
	if j == 0 {
		goto l
	}
	if j != 0 {
		goto aN
	}
aO:
	dV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dV + j
	dW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dW + j
	dX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dX + j
	dY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dY - j
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bJ - j
	if bJ != j {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dZ
l:
	if z != 0 {
		goto aP
	}
	bK = 0
aQ:
	V = bK
d:
	m.StepsLeft = d
	return V
an:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, a7, P+a7, af)
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = a8 + 1
	goto aq
ar:
	g = B
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag - g
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ah = c8 + C
	if g != 0 {
		goto aR
	}
aS:
	da = *(*int32)(unsafe.Add(a, uint32(f)+28))
	db = *(*int32)(unsafe.Add(a, uint32(da)+24))
	switch db - 1 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
m:
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + g
	dh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dh + g
	di = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ba = di + g
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ba
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	bc = dj - bb
	if uint32(g) < uint32(bc) {
		goto aV
	}
	bd = bc
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = bd + bb
	D = ba
	goto au
aR:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, ah, c9, g)
	goto aS
aU:
	de = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = d - 1
	df = Fn1779(m, de, ah, g)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = df
	goto m
aT:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = d - 1
	dd = Fn1775(m, dc, ah, g)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dd
	goto m
aV:
	bd = g
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = D
	goto aw
ax:
	y = be
	goto ay
az:
	bh = y
	goto aA
aB:
	S = 0
	if l1 == S {
		V = S
		goto d
	}
	if base.B2i32(l1 == 4)|base.B2i32(D != ai) == 0 {
		V = S
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if do != 0 {
		V = S
		goto d
	}
	goto aC
aD:
	l = R
	goto aE
aF:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
	bj = int32(int64(ds) | int64(z<<(uint(T)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bk + bl
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bk+dt))) = uint8(bj)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bm + bl
	du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(bm+du))) = uint8(dv)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	bo = int32(uint32(z&65535) >> (uint(16-bn) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(bo)
	aj = bo
	ak = bn - 13
	goto aG
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bq + br
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bq+dx))) = uint8(aj)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bs + br
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(bs+dy))) = uint8(dz)
	goto j
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bB + bC
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(bB+dL))) = uint8(dM)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bD + bC
	dN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(bD+dN))) = uint8(dO)
	bE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint16(bE)
	bG = bE
	goto aK
aL:
	j = bH
	goto aM
aN:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dT, dU, j)
	goto aO
aP:
	bK = 2
	goto aQ
}
func Fn2310(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bZ, b0, b1, b2, b3, i, b4, b5, b6, b7, b8, g, j, k, aj int32
	var A, b9, ca, cb, cc, cd, ce, cf, t, cg, ch, l, ci, ak, cj, al int32
	var ck, cl, u, cm, am, an, cn, B, ao, ap, aq, co, ar, cp, cq, C int32
	var cr, cs, ct, n, cu, as, cv, cw, at, cx, v, cy, au, w, cz, D int32
	var av, E, aw, cA, ax, h, ay, cB, az, cC, F, cD, cE, cF, cG, cH int32
	var aA, G, H, cI, I, aB, J, cJ, K, L, x, N, aC, aD, y, O int32
	var cK, cL, P, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, Q, R, S, aU, aV, aW, aX, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, c, a7, a8, d, a9, ba, e, bb, bc, f, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, U, V, W, bA, bB, bC, bD, bE, bF, bG, bH int32
	var X, Y, Z, bI, bJ, bK, bL, bM, bN, bO, aa, ab, ac, bP, bQ, bR int32
	var bS, bT, bU, ad, ae, af, bV, bW, z, o, bX, bY, cM, cN, cO, ag int32
	var ah, ai, cP, cQ, cR, cS, cT, cU, p, cV, cW, cX int32
	var cY, cZ, c0, c1, q, r int64
	_, _, _ = cE, cK, cM
	s = 0
	bZ = m.G1
	if bZ == 2 {
		goto d
	}
	g = l0
	j = l1
	k = s
	aj = s
	A = s
e:
	b9 = m.G1
	if b9 == 2 {
		goto f
	}
	t = s
g:
	cg = m.G1
	if cg == 0 {
		goto h
	}
	l = aj
i:
	ci = m.G1
	if l != 0 {
		goto j
	}
	ak = 1
k:
	if ak != 0 {
		goto l
	}
	an = l
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	ap = an
o:
	aq = ap
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	ar = aq
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	C = ar
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	n = C
v:
	cu = m.G1
	if n != 0 {
		goto w
	}
	as = 1
x:
	if as == 0 {
		w = n
		goto b
	}
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
	v = n
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	w = v
b:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	av = k
C:
	E = av
	aw = w
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	h = E
	ay = aw
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	F = ay
H:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(t == 2) != 0 {
		goto I
	}
J:
	cG = m.G1
	if cG != 0 {
		goto K
	}
	cH = *(*int32)(unsafe.Add(a, _consts[27]))
	aA = cH
L:
	G = h
	H = aA
c:
	cI = m.G1
	if cI != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = H
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(I)
	*(*int32)(unsafe.Add(a, _consts[27])) = I
	aB = I
N:
	J = aB
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
d:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = b4
	j = b8
	k = b5
	aj = b6
	A = b7
	goto e
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ai
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
	m.StepsLeft = b
	return
f:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	t = cf
	goto g
h:
	ch = *(*int32)(unsafe.Add(a, _consts[24]))
	l = ch
	goto i
j:
	ak = ci
	goto k
l:
	cj = m.G1
	al = 0
	if base.B2i32(cj == al)|base.B2i32(t == al) != 0 {
		goto R
	}
	u = l
S:
	cm = m.G1
	if u != 0 {
		goto T
	}
	am = 1
U:
	if am == 0 {
		aq = u
		goto p
	}
	an = u
	goto m
R:
	m.StepsLeft = b - 1
	ck = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ag = k
		ah = l
		ai = 0
		goto a
	}
	u = ck
	goto S
T:
	am = cm
	goto U
n:
	B = base.B2i32(g <= 0)
	if j != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		ar = B
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	ap = B
	goto o
V:
	ao = B
	goto W
q:
	m.StepsLeft = b
	return
s:
	cq = *(*int32)(unsafe.Add(a, _consts[25]))
	C = base.B2i32(cq == 0)
	goto t
u:
	if C != 0 {
		ct = *(*int32)(unsafe.Add(a, _consts[24]))
		n = ct
		goto v
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	J = cs
	goto O
w:
	as = cu
	goto x
y:
	m.StepsLeft = b - 1
	cw = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	at = 1
	cx = m.G1
	if cx == at {
		ag = k
		ah = n
		ai = at
		goto a
	}
	v = cw
	goto z
A:
	au = base.B2i32(v == 0)
	if v == 0 {
		w = au
		goto b
	}
	cY = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[35])) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[25])) = cZ
	E = k
	aw = au
	goto D
B:
	c0 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[25])) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[35])) = c1
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	if D != 0 {
		h = D
		ay = w
		goto F
	}
	av = D
	goto C
E:
	q = 0
	*(*int64)(unsafe.Add(a, _consts[27])) = q
	*(*int64)(unsafe.Add(a, _consts[37])) = q
	*(*int64)(unsafe.Add(a, _consts[29])) = q
	*(*int64)(unsafe.Add(a, _consts[34])) = q
	*(*int64)(unsafe.Add(a, _consts[28])) = q
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ax
	G = E
	H = ax
	goto c
G:
	az = *(*int32)(unsafe.Add(a, _consts[61]))
	if az == 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(h)+56))
		F = cC
		goto H
	}
	r = 0
	*(*int64)(unsafe.Add(a, _consts[32])) = r
	*(*int64)(unsafe.Add(a, _consts[41])) = r
	*(*int64)(unsafe.Add(a, _consts[33])) = r
	*(*int64)(unsafe.Add(a, _consts[38])) = r
	*(*int64)(unsafe.Add(a, _consts[30])) = r
	*(*int32)(unsafe.Add(a, _consts[28])) = az
	G = h
	H = 0
	goto c
I:
	m.StepsLeft = b - 1
	cE = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, h, 44, 28484956)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ag = h
		ah = F
		ai = 2
		goto a
	}
	goto J
K:
	aA = A
	goto L
M:
	aB = G
	goto N
P:
	K = J & 255
	if uint32(K) < uint32(g) {
		goto X
	}
	o = g
	bX = j
	bY = K
Y:
	if o != 0 {
		goto Z
	}
aa:
	cM = 28485068
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	cO = cN - o
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(cO)
	goto Q
X:
	L = g
	x = j
	N = K
	aC = base.B2i32(J&255 == 0)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC&1 == 0 {
		goto ac
	}
	y = L
	O = x
ad:
	cK = 28484988
	cL = *(*int32)(unsafe.Add(a, _consts[27]))
	P = cL + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = P
	aE = *(*int32)(unsafe.Add(a, _consts[28]))
	aF = *(*int32)(unsafe.Add(a, _consts[25]))
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	aH = *(*int32)(unsafe.Add(a, _consts[30]))
	aI = *(*int32)(unsafe.Add(a, _consts[31]))
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	aK = *(*int32)(unsafe.Add(a, _consts[33]))
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	aM = *(*int32)(unsafe.Add(a, _consts[35]))
	aN = *(*int32)(unsafe.Add(a, _consts[36]))
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
	aP = *(*int32)(unsafe.Add(a, _consts[38]))
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	aR = *(*int32)(unsafe.Add(a, _consts[40]))
	aS = *(*int32)(unsafe.Add(a, _consts[41]))
	aT = P
	Q = aE
	R = aH
	S = aL
	aU = aO
	aV = aS
	aW = aF
	aX = aG
	T = aP
	aY = aI
	aZ = aJ
	a0 = aK
	a1 = aM
	a2 = aR
	a3 = aN
	a4 = aQ
	a5 = 10
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = Q + aW
	c = 16
	a7 = base.I32_rotl(a6^aT, c)
	a8 = aX + a7
	d = 12
	a9 = base.I32_rotl(a8^Q, d)
	ba = a9 + a6
	e = 8
	bb = base.I32_rotl(a7^ba, e)
	bc = a8 + bb
	f = 7
	bd = base.I32_rotl(bc^a9, f)
	be = T + a4
	bf = base.I32_rotl(be^a2, c)
	bg = aV + bf
	bh = base.I32_rotl(bg^T, d)
	bi = bh + be
	bj = bd + bi
	bk = S + a1
	bl = base.I32_rotl(bk^a3, c)
	bm = aU + bl
	bn = base.I32_rotl(bm^S, d)
	bo = bn + bk
	bp = base.I32_rotl(bo^bl, e)
	bq = base.I32_rotl(bj^bp, c)
	br = R + aY
	bs = base.I32_rotl(br^aZ, c)
	bt = a0 + bs
	bu = base.I32_rotl(bt^R, d)
	bv = bu + br
	bw = base.I32_rotl(bv^bs, e)
	bx = bw + bt
	by = bq + bx
	bz = base.I32_rotl(bd^by, d)
	U = bj + bz
	V = base.I32_rotl(U^bq, e)
	W = by + V
	bA = base.I32_rotl(bz^W, f)
	bB = base.I32_rotl(bf^bi, e)
	bC = bg + bB
	bD = base.I32_rotl(bC^bh, f)
	bE = bo + bD
	bF = base.I32_rotl(bE^bw, c)
	bG = bc + bF
	bH = base.I32_rotl(bG^bD, d)
	X = bE + bH
	Y = base.I32_rotl(X^bF, e)
	Z = bG + Y
	bI = base.I32_rotl(Z^bH, f)
	bJ = bm + bp
	bK = base.I32_rotl(bJ^bn, f)
	bL = bv + bK
	bM = base.I32_rotl(bL^bb, c)
	bN = bC + bM
	bO = base.I32_rotl(bK^bN, d)
	aa = bL + bO
	ab = base.I32_rotl(aa^bM, e)
	ac = bN + ab
	bP = base.I32_rotl(bO^ac, f)
	bQ = base.I32_rotl(bu^bx, f)
	bR = ba + bQ
	bS = base.I32_rotl(bR^bB, c)
	bT = bJ + bS
	bU = base.I32_rotl(bQ^bT, d)
	ad = bR + bU
	ae = base.I32_rotl(ad^bS, e)
	af = bT + ae
	bV = base.I32_rotl(bU^af, f)
	bW = a5 - 1
	if bW != 0 {
		aT = ab
		Q = bA
		R = bV
		S = bP
		aU = af
		aV = ac
		aW = ad
		aX = Z
		T = bI
		aY = aa
		aZ = Y
		a0 = W
		a1 = X
		a2 = ae
		a3 = V
		a4 = U
		a5 = bW
		goto ae
	}
	z = 64
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[42])) = ae + aR
	*(*int32)(unsafe.Add(a, _consts[43])) = V + aN
	*(*int32)(unsafe.Add(a, _consts[44])) = Y + aJ
	*(*int32)(unsafe.Add(a, _consts[45])) = ab + P
	*(*int32)(unsafe.Add(a, _consts[46])) = aS + ac
	*(*int32)(unsafe.Add(a, _consts[47])) = af + aO
	*(*int32)(unsafe.Add(a, _consts[48])) = W + aK
	*(*int32)(unsafe.Add(a, _consts[49])) = Z + aG
	*(*int32)(unsafe.Add(a, _consts[50])) = bI + aP
	*(*int32)(unsafe.Add(a, _consts[51])) = bP + aL
	*(*int32)(unsafe.Add(a, _consts[52])) = bV + aH
	*(*int32)(unsafe.Add(a, _consts[53])) = bA + aE
	*(*int32)(unsafe.Add(a, _consts[54])) = U + aQ
	*(*int32)(unsafe.Add(a, _consts[55])) = X + aM
	*(*int32)(unsafe.Add(a, _consts[56])) = aa + aI
	*(*int32)(unsafe.Add(a, _consts[57])) = ad + aF
	if z < y {
		L = y
		x = O
		N = z
		aC = 0
		goto ab
	}
	o = y
	bX = O
	bY = z
	goto Y
ac:
	if N != 0 {
		goto af
	}
ag:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	y = L - aD
	O = aD + x
	goto ad
af:
	base.MemoryCopy(m, x, int32(28485004), N)
	goto ag
Z:
	base.MemoryCopy(m, bX, bY-o+28485004, o)
	goto aa
}
func Fn2507(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bH, bI, bJ, bK, bL, d, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, b, i, am, an, ao, ap, aq, ar, as, at, au, av, bY int32
	var bZ, b0, b1, b2, b3, b4, X, b5, b6, E, b7, aw, b8, b9, ca, cb int32
	var cc, cd, ce, cf, F, f, G, u, H, k, I, J, K, L, cg, ax int32
	var ch, ci, Y, ay, az, Z, cj, ck, aa, ab, N, cl, aA, aB, aC, cm int32
	var cn, aD, aE, ac, aF, co, aG, cp, aH, cq, cr, aI, aJ, cs, aK, O int32
	var aL, l, aM, P, aN, aO, ct, aP, cu, cv, aQ, cw, v, cx, cy, aR int32
	var ad, aS, ae, aT, af, aU, ag, cz, cA, cB, cC, cD, aV, aW, A, aX int32
	var aY, aZ, a0, a1, a2, g, a3, Q, R, a4, a5, a6, a7, B, a8, a9 int32
	var ba, bb, bc, bd, h, be, n, bf, bg, cE, cF, bh, cG, cH, bi, bj int32
	var bk, bl, bm, bn, bo, bp, cI, cJ, cK, cL, cM, cN, e, cO, cP, cQ int32
	var C, cR, cS, cT, cU, cV, ah, ai, aj, ak, al, cW, w, o, bq, p int64
	var q, br, r, s, bs, D, x, bt, bu, bv, bw, bx, t, S, T, U int64
	var V, by, y, bz, z, bA, W, bB, bC, bD, bE, bF, bG int64
	_ = co
	j = 0
	C = 0
	bH = m.G1
	if bH == 2 {
		goto l
	}
	b = l0
	i = l1
	am = j
	ah = C
	an = j
	ao = j
	ap = j
	ai = C
	aj = C
	aq = j
	ar = j
	ak = C
	as = j
	at = j
	au = j
	al = C
	av = j
m:
	bY = m.G1
	if bY == 2 {
		goto n
	}
	X = j
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	F = am
	f = an
	G = ao
	u = ap
	H = aq
	k = ar
	I = as
	J = at
	K = au
	L = av
q:
	cg = m.G1
	ax = 0
	if base.B2i32(cg == ax)|base.B2i32(X == ax) != 0 {
		goto r
	}
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	O = i
	aL = F
	t = ah
	l = G
	S = ai
	T = aj
	aM = H
	U = ak
	P = I
	aN = K
	V = al
	aO = L
u:
	ct = m.G1
	if O != 0 {
		goto v
	}
	aP = 1
w:
	if aP != 0 {
		goto x
	}
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
b:
	cB = m.G1
	if cB == 0 {
		goto A
	}
c:
	cD = m.G1
	if cD == 0 {
		goto B
	}
a:
	cF = m.G1
	if cF == 0 {
		goto C
	}
D:
	m.StepsLeft = c
	return
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 88
	bL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	cT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cU = *(*int64)(unsafe.Add(a, uint32(d)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+76))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = bM
	i = bX
	am = bN
	ah = cR
	an = bO
	ao = bP
	ap = bQ
	ai = cS
	aj = cT
	aq = bR
	ar = bS
	ak = cU
	as = bT
	at = bU
	au = bV
	al = cV
	av = bW
	goto m
d:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bD
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bm
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = bG
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = bo
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 88
	m.StepsLeft = c
	return
n:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	X = b4
	goto o
p:
	b6 = m.G0
	E = b6 - 16
	m.G0 = E
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(i)+256)) = aw
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+96))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(i)+220)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+52))
	F = cf
	f = b9
	G = cc
	u = ce
	H = aw
	k = ca
	I = cd
	J = E
	K = cb
	L = E + 12
	goto q
r:
	m.StepsLeft = c - 1
	Fn2523(m, b, L)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		bi = i
		bj = F
		bC = ah
		bk = G
		bD = ai
		bE = aj
		bl = H
		bF = ak
		bm = I
		bn = K
		bG = al
		bo = L
		bp = 0
		goto d
	}
	goto s
t:
	Y = 0
	ay = u + I
	az = -8
	Z = (G*20 + 7) & az
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if cj == Y {
		aa = H
		goto e
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if ck&2 != 0 {
		aa = 8
		goto e
	}
	cW = *(*int64)(unsafe.Add(a, uint32(f)+120))
	aa = base.I32_wrap_i64(int64(uint64(cW)>>30)) & 8
e:
	ab = base.B2i32(u == Y)&base.B2i32(Y < ay) + ay
	N = K + Z
	w = base.I64_extend_i32_s((F - Z) & az)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	aA = cl&-9 | aa
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+241)))
	if aB != 0 {
		goto E
	}
	ac = ab
F:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(aF)
	o = base.I64_extend_i32_u(ac * 40)
	bq = w - o
	co = base.B2i32(w < o)
	if w < o {
		goto G
	}
	aG = N + base.I32_wrap_i64(bq)
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	if w < o {
		goto I
	}
	p = bq
J:
	q = base.I64_extend_i32_u(k * 40)
	br = p - q
	cp = base.B2i32(p < q)
	if p < q {
		goto K
	}
	aH = base.I32_wrap_i64(br) + N
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	if p < q {
		goto M
	}
	r = br
N:
	cq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = (base.I64_extend_i32_u(cq<<2) + 7) & 8589934584
	bs = r - s
	cr = base.B2i32(r < s)
	if r < s {
		goto O
	}
	aI = base.I32_wrap_i64(bs) + N
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	if r < s {
		goto Q
	}
	D = bs
R:
	aJ = u << 2
	x = (base.I64_extend_i32_u(aJ) + 7) & 8589934584
	cs = base.B2i32(D < x)
	if D < x {
		goto S
	}
	aK = base.I32_wrap_i64(D-x) + N
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	if p < q {
		goto U
	}
	bt = 0
V:
	if w < o {
		goto W
	}
	bu = 0
X:
	if r < s {
		goto Y
	}
	bv = 0
Z:
	if D < x {
		goto aa
	}
	bw = 0
ab:
	bx = bt + bu + bv + bw
	O = base.B2i32(bx == 0)
	aL = cs
	t = bx
	l = ac
	S = s
	T = x
	aM = cp
	U = q
	P = aJ
	aN = cr
	V = o
	aO = Z
	goto u
E:
	aC = aB & 3
	cm = aC | aA&252
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(cm)
	cn = aC<<2 ^ 12
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(cn)
	aD = 10
	if ab <= aD {
		goto ac
	}
	aE = ab
ad:
	ac = aE
	goto F
ac:
	aE = aD
	goto ad
G:
	aG = aF
	goto H
I:
	p = w
	goto J
K:
	aH = 0
	goto L
M:
	r = p
	goto N
O:
	aI = 0
	goto P
Q:
	D = r
	goto R
S:
	aK = 0
	goto T
U:
	bt = q
	goto V
W:
	bu = o
	goto X
Y:
	bv = s
	goto Z
aa:
	bw = x
	goto ab
v:
	aP = ct
	goto w
x:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(X == 1) != 0 {
		goto ae
	}
	v = O
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	goto y
ae:
	m.StepsLeft = c - 1
	cv = Fn2303(m, f, t)
	a = m.M
	c = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		bi = O
		bj = aL
		bC = t
		bk = l
		bD = S
		bE = T
		bl = aM
		bF = U
		bm = P
		bn = aN
		bG = V
		bo = aO
		bp = aQ
		goto d
	}
	v = cv
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if cy != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR != 0 {
		ad = aR
		y = t
		goto f
	}
	if uint64(t) < uint64(V) {
		ad = 0
		y = t
		goto f
	}
	by = t - V
	ad = base.I32_wrap_i64(by) + v
	y = by
f:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS != 0 {
		ae = aS
		z = y
		goto g
	}
	if uint64(y) < uint64(U) {
		ae = 0
		z = y
		goto g
	}
	bz = y - U
	ae = base.I32_wrap_i64(bz) + v
	z = bz
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT != 0 {
		af = aT
		W = z
		goto h
	}
	if z < S {
		af = 0
		W = z
		goto h
	}
	bA = z - S
	af = base.I32_wrap_i64(bA) + v
	W = bA
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aU != 0 {
		ag = aU
		goto i
	}
	if W < T {
		ag = 0
		goto i
	}
	ag = base.I32_wrap_i64(W-T) + v
i:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	goto c
z:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if cA == 0 {
		goto c
	}
	goto b
A:
	cC = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
B:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if k <= 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k&3 == 0 {
		goto ah
	}
	aW = k & 3
	A = aV
	aX = aW
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(A+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(A+20))) = f
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(A+16))) = uint16(aY)
	aZ = A + 40
	a0 = aX - aY
	if a0 != 0 {
		A = aZ
		aX = a0
		goto ai
	}
	a1 = aZ
	a2 = k - aW
aj:
	if uint32(k) < 4 {
		goto j
	}
	g = a1
	a3 = a2 + 4
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(g+144))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+140))) = f
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(g+136))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(g+104))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+100))) = f
	*(*uint16)(unsafe.Add(a, uint32(g+96))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(g - -64))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+60))) = f
	*(*uint16)(unsafe.Add(a, uint32(g+56))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(g+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f
	*(*uint16)(unsafe.Add(a, uint32(g+16))) = uint16(R)
	a4 = 4
	a5 = a3 - a4
	if a4 < a5 {
		g = g + 160
		a3 = a5
		goto ak
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l <= 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = l & 3
	if a7 == 0 {
		goto al
	}
	B = a6
	a8 = a7
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(B+24))) = a9
	*(*int32)(unsafe.Add(a, uint32(B+20))) = f
	*(*uint16)(unsafe.Add(a, uint32(B+16))) = uint16(a9)
	ba = B + 40
	bb = a8 - 1
	if bb != 0 {
		B = ba
		a8 = bb
		goto am
	}
	bc = ba
	bd = l & -4
an:
	if uint32(l) < 4 {
		goto k
	}
	h = bc
	be = bd + 4
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h+144))) = n
	*(*int32)(unsafe.Add(a, uint32(h+140))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+136))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h+104))) = n
	*(*int32)(unsafe.Add(a, uint32(h+100))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+96))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = n
	*(*int32)(unsafe.Add(a, uint32(h+60))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+56))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h+24))) = n
	*(*int32)(unsafe.Add(a, uint32(h+20))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+16))) = uint16(n)
	bf = 4
	bg = be - bf
	if bf < bg {
		h = h + 160
		be = bg
		goto ao
	}
k:
	if P == 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryFill(m, cE, int32(0), P)
	goto a
ah:
	a1 = aV
	a2 = k
	goto aj
al:
	bc = a6
	bd = l
	goto an
C:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(cG)
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	cH = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	m.G0 = J + 16
	goto D
}
func Fn2567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cA, cB, cC, cD, cE, r, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var D, f, by, bz, x, E, y, bA, bB, cO, cP, cQ, cR, cS, cT, cU int32
	var d, cV, cW, bC, bD, aR, s, O, cX, bE, z, P, cY, bF, bG, Q int32
	var ai, R, cZ, bH, c0, c1, c2, bI, c3, c4, c, aS, e, c5, c6, aj int32
	var c7, c8, c9, ak, al, da, db, dc, bJ, bK, bL, dd, A, de, aT, bM int32
	var bN, am, bO, aU, an, df, dg, dh, bP, aV, F, di, dj, dk, bQ, ao int32
	var ap, dl, bR, aW, aX, S, dm, dn, bS, do, bT, aq, T, ar, bU, bV int32
	var bW, as, aY, aZ, a0, a1, dp, bX, bY, at, a2, U, bZ, dq, dr, b0 int32
	var au, V, ds, av, b1, b2, b3, b4, b5, W, a3, dt, b6, du, aw, G int32
	var dv, H, dw, dx, ax, I, dy, dz, a4, a5, b7, ay, a6, a7, dA, dB int32
	var X, Y, Z, dC, a8, b8, dD, dE, b9, a9, J, az, aA, dF, aB, ca int32
	var cb, cc, ba, cd, ce, t, u, dG, cf, aC, bb, dH, cg, ch, ci, aa int32
	var dI, dJ, cj, aD, K, dK, ab, dL, aE, ac, dM, bc, bd, dN, aF, be int32
	var dO, dP, ad, ae, dQ, bf, ck, cl, cm, B, dR, cn, bg, aG, dS, af int32
	var co, dT, dU, C, dV, dW, dX, cp, aH, ag, dY, dZ, d0, d1, bh, d2 int32
	var aI, bi, aJ, d3, bj, bk, bl, cq, aK, bm, bn, L, d4, cr, cs, q int32
	var ct, d5, d6, cu, aL, N, d7, d8, aM, d9, ea, cv, eb, ec, aN, ed int32
	var ee, aO, ef, eg, eh, bo, ei, ej, ek, el, em, cw, cx, cy, aP, en int32
	var eo, ah, ep, eq, er, bp, cz, bq, br, bs, es, et, eu, ev, ew, bt int32
	var bu, bv, bw, ex, bx, ey, ez, aQ, eA, g, h, i, j, k, l, n int32
	var o, p, eB, eC, eD, eE, eF, eG, v, eH, eI, eJ int32
	_, _ = ej, el
	w = 0
	cA = m.G1
	if cA == 2 {
		goto j
	}
	D = l0
	f = l1
	by = w
	bz = w
	x = w
	E = w
	y = w
	bA = w
	bB = w
k:
	cO = m.G1
	if cO == 2 {
		goto l
	}
	d = w
m:
	cV = m.G1
	if cV == 0 {
		goto n
	}
	aR = bz
	s = bA
	O = bB
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	z = by
	P = aR
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
	Q = D
	ai = P
	R = O
s:
	cZ = m.G1
	bH = 0
	if base.B2i32(cZ == bH)|base.B2i32(d == bH) != 0 {
		goto t
	}
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
w:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	c4 = m.G1
	if c4 == 0 {
		aQ = R
		goto b
	}
	c = Q
	aS = ai
	e = R
f:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	aj = aS
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
	ak = z
	al = aj
C:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	bJ = al
E:
	bK = ak
	bL = bJ
F:
	dd = m.G1
	if dd == 0 {
		goto G
	}
	as = bK
	aY = bL
	aZ = x
	a0 = E
	a1 = y
H:
	dp = m.G1
	if dp == 0 {
		goto I
	}
	bX = a0
J:
	bY = as
	at = aY
	a2 = aZ
	U = bX
	bZ = a1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto L
	}
	au = bY
	V = bZ
M:
	ds = m.G1
	if ds == 0 {
		goto N
	}
	b2 = au
	b3 = a2
O:
	b4 = b2
	b5 = at
	W = b3
	a3 = V
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if dt == 0 {
		goto Q
	}
	aw = b4
	G = b5
R:
	dv = m.G1
	if dv == 0 {
		goto S
	}
	ay = aw
	a6 = G
	a7 = a3
T:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
V:
	X = ay
	Y = a6
	Z = a7
c:
	dC = m.G1
	if dC == 0 {
		goto W
	}
	b8 = W
X:
	dD = m.G1
	if dD == 0 {
		goto Y
	}
	b9 = Y
Z:
	a9 = X
	J = b9
	az = b8
	aA = Z
g:
	dF = m.G1
	if dF == 0 {
		goto aa
	}
	cb = a9
	cc = U
ab:
	ba = cb
	cd = J
	ce = az
	t = cc
	u = aA
ac:
	dG = m.G1
	if dG == 0 {
		goto ad
	}
	aC = cd
	bb = ce
ae:
	dH = m.G1
	if aC != 0 {
		goto af
	}
	cg = 1
ag:
	if cg != 0 {
		goto ah
	}
	cl = ba
	cm = aC
	B = bb
ai:
	dR = m.G1
	if dR == 0 {
		goto aj
	}
	bg = cl
	aG = cm
ak:
	dS = m.G1
	if dS == 0 {
		goto al
	}
am:
	af = bg
	co = aG
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = m.G1
	if dT == 0 {
		goto ao
	}
	C = co
ap:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
ar:
	dX = m.G1
	if dX == 0 {
		goto as
	}
	cp = af
at:
	aH = cp
	ag = C
au:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 6) != 0 {
		goto av
	}
aw:
	d0 = m.G1
	if d0 == 0 {
		goto ax
	}
	aK = f
	bm = aH
	bn = ag
	L = B
ay:
	d4 = m.G1
	if aK != 0 {
		goto az
	}
	cr = 1
aA:
	if cr != 0 {
		goto aB
	}
	bq = aK
	br = bm
	bs = bn
aC:
	es = m.G1
	if es == 0 {
		goto aD
	}
aE:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
aG:
	ew = m.G1
	if ew == 0 {
		aQ = e
		goto b
	}
	bt = bq
	bu = br
	bv = bs
	bw = L
h:
	ex = m.G1
	if ex != 0 {
		goto aH
	}
	bx = 5
aI:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	aQ = bx
b:
	eA = m.G1
	if eA == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 36
	cE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = cF
	f = cN
	by = cG
	bz = cH
	x = cI
	E = cJ
	y = cK
	bA = cL
	bB = cM
	goto k
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = p
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = o
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 36
	m.StepsLeft = b
	return 0
l:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	d = cU
	goto m
n:
	cW = m.G0
	bC = cW - 32
	m.G0 = bC
	bD = 0
	aR = base.B2i32(D == bD)
	s = bC
	O = bD
	goto o
p:
	if aR != 0 {
		aQ = O
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+93)))
	z = bE
	P = bE - 109
	goto q
r:
	switch P {
	case 0, 9:
		c = D
		aS = P
		e = O
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8:
		bG = P
		goto aM
	default:
	}
	bF = base.B2i32(z == 186)
	if z == 186 {
		c = D
		aS = bF
		e = O
		goto f
	}
	bG = bF
aM:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 25285498
	Q = s + 16
	ai = bG
	R = 21
	goto s
t:
	m.StepsLeft = b - 1
	Fn2269(m, 21, 25215506, Q)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		g = Q
		h = f
		i = z
		j = ai
		k = x
		l = E
		n = y
		o = R
		p = 0
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 193904
	*(*int32)(unsafe.Add(a, uint32(s))) = 25261676
	goto w
x:
	m.StepsLeft = b - 1
	Fn2269(m, 21, 25303602, s)
	a = m.M
	b = m.StepsLeft
	bI = 1
	c3 = m.G1
	if c3 == bI {
		g = Q
		h = f
		i = z
		j = ai
		k = x
		l = E
		n = y
		o = R
		p = bI
		goto a
	}
	goto y
z:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+90)))
	aj = base.B2i32(c6&8 == 0)
	goto A
B:
	if aj != 0 {
		bK = z
		bL = aj
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ak = c9
	al = c8
	goto C
D:
	m.StepsLeft = b - 1
	db = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, ak, c, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = c
		h = f
		i = ak
		j = al
		k = x
		l = E
		n = y
		o = e
		p = 2
		goto a
	}
	bJ = db
	goto E
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if de == 0 {
		goto aN
	}
	bU = x
	bV = E
	bW = y
aO:
	as = base.B2i32(A <= 0)
	aY = A
	aZ = bU
	a0 = bV
	a1 = bW
	goto H
aN:
	aT = 1
	if A <= 0 {
		aq = x
		T = aT
		ar = y
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = 0
	if A != 1 {
		goto aP
	}
	bR = bN
	aW = x
	aX = aT
aQ:
	S = *(*int32)(unsafe.Add(a, uint32(bM+bR<<4)+4))
	dm = base.B2i32(S == 0)
	if S == 0 {
		aq = aW
		T = aX
		ar = dm
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = bS
	do = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if do != 0 {
		goto aR
	}
	bT = aX
aS:
	aq = aW
	T = bT
	ar = bS
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(T)
	bU = aq
	bV = T
	bW = ar
	goto aO
aP:
	am = bM + 20
	bO = bN
	aU = aT
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am-16)))
	if an != 0 {
		goto aU
	}
	aV = aU
aV:
	F = *(*int32)(unsafe.Add(a, uint32(am)))
	if F != 0 {
		goto aW
	}
	ao = aV
aX:
	ap = bO + 2
	dl = base.B2i32(A&2147483646 != ap)
	if A&2147483646 != ap {
		am = am + 32
		bO = ap
		aU = ao
		goto aT
	}
	if A&1 == 0 {
		aq = F
		T = ao
		ar = dl
		goto d
	}
	bR = ap
	aW = F
	aX = ao
	goto aQ
aU:
	df = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dg
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if dh != 0 {
		goto aY
	}
	bP = aU
aZ:
	aV = bP
	goto aV
aY:
	bP = 0
	goto aZ
aW:
	di = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if dk != 0 {
		goto a0
	}
	bQ = aV
a1:
	ao = bQ
	goto aX
a0:
	bQ = 0
	goto a1
aR:
	bT = 0
	goto aS
I:
	if as != 0 {
		ba = as
		cd = aY
		ce = aZ
		t = a0
		u = a1
		goto ac
	}
	bX = 0
	goto J
L:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(dr+U<<4)+12))
	au = b0
	V = base.B2i32(b0 == 0)
	goto M
N:
	if V != 0 {
		a9 = au
		J = at
		az = a2
		aA = V
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	b1 = base.B2i32(av == 0)
	if av == 0 {
		a9 = b1
		J = at
		az = av
		aA = V
		goto g
	}
	b2 = b1
	b3 = av
	goto O
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+43)))
	aw = base.B2i32(du != 1)
	G = b6
	goto R
S:
	if aw != 0 {
		X = aw
		Y = G
		Z = a3
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+52))
	dw = base.B2i32(H == 0)
	if H == 0 {
		X = H
		Y = G
		Z = dw
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if c == dx {
		goto a2
	}
	ax = H
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	dy = base.B2i32(I == 0)
	if I == 0 {
		X = I
		Y = ax
		Z = dy
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if dz != c {
		ax = I
		goto a3
	}
	a4 = I
	a5 = ax + 24
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b7
	ay = a4
	a6 = a5
	a7 = b7
	goto T
a2:
	a4 = H
	a5 = G + 52
	goto a4
U:
	m.StepsLeft = b - 1
	Fn2387(m, ay)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = c
		h = f
		i = ay
		j = a6
		k = W
		l = U
		n = a7
		o = e
		p = 3
		goto a
	}
	goto V
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a8 != 0 {
		b4 = X
		b5 = Y
		W = a8
		a3 = Z
		goto P
	}
	b8 = a8
	goto X
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b9 = dE
	goto Z
aa:
	aB = U + 1
	ca = base.B2i32(aB < J)
	if aB < J {
		bY = ca
		at = J
		a2 = az
		U = aB
		bZ = aA
		goto K
	}
	cb = ca
	cc = aB
	goto ab
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+420))
	aC = base.B2i32(cf == 0)
	bb = cf
	goto ae
af:
	cg = dH
	goto ag
ah:
	ch = ba
	ci = aC
	aa = bb
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto a6
	}
	aD = ch
	K = ci
a7:
	dK = m.G1
	if dK == 0 {
		goto a8
	}
	aF = aD
	be = K
a9:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 4) != 0 {
		goto ba
	}
bb:
	ad = aF
	ae = be
e:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	ck = aa
bd:
	cl = ad
	cm = ae
	B = ck
	goto ai
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	aD = base.B2i32(cj == 0)
	K = cj
	goto a7
a8:
	if aD != 0 {
		ad = aD
		ae = K
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if ab == 0 {
		ad = ab
		ae = K
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c == dL {
		goto be
	}
	aE = ab
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if ac == 0 {
		ad = ac
		ae = aE
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dM != c {
		aE = ac
		goto bf
	}
	bc = ac
	bd = aE + 24
bg:
	dN = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dN
	aF = bc
	be = bd
	goto a9
be:
	bc = ab
	bd = K + 52
	goto bg
ba:
	m.StepsLeft = b - 1
	Fn2387(m, aF)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = c
		h = f
		i = aF
		j = be
		k = aa
		l = t
		n = u
		o = e
		p = 4
		goto a
	}
	goto bb
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bf != 0 {
		ch = ad
		ci = ae
		aa = bf
		goto a5
	}
	ck = bf
	goto bd
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+436))
	bg = cn
	aG = base.B2i32(cn == 0)
	goto ak
al:
	if aG != 0 {
		aH = bg
		ag = aG
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	goto am
ao:
	dU = *(*int32)(unsafe.Add(a, uint32(af)+24))
	C = dU
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2387(m, af)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		g = c
		h = f
		i = af
		j = C
		k = B
		l = t
		n = u
		o = e
		p = 5
		goto a
	}
	goto ar
as:
	if C != 0 {
		af = C
		co = C
		goto an
	}
	cp = C
	goto at
av:
	m.StepsLeft = b - 1
	Fn2568(m, c, 68)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = c
		h = f
		i = aH
		j = ag
		k = B
		l = t
		n = u
		o = e
		p = 6
		goto a
	}
	goto aw
ax:
	if f != 0 {
		bk = ag
		bl = B
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d1 != 0 {
		bt = f
		bu = aH
		bv = ag
		bw = B
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bh <= 0 {
		bk = bh
		bl = B
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = d2 + 4
	bi = bh
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		goto bi
	}
bj:
	bj = bi - 1
	if bj != 0 {
		aI = aI + 16
		bi = bj
		goto bh
	}
	bk = bj
	bl = aJ
i:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+556))
	aK = base.B2i32(cq == 0)
	bm = cq
	bn = bk
	L = bl
	goto ay
bi:
	d3 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if d3 != 0 {
		bt = f
		bu = aI
		bv = bi
		bw = aJ
		goto h
	}
	goto bj
az:
	cr = d4
	goto aA
aB:
	cs = aK
	q = bm
	ct = bn
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if d5 == 0 {
		goto bl
	}
	aL = cs
	N = ct
bm:
	d7 = m.G1
	if d7 == 0 {
		goto bn
	}
	aM = aL
bo:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 7) != 0 {
		goto bp
	}
bq:
	cv = aM
br:
	eb = m.G1
	if eb == 0 {
		goto bs
	}
	aN = cv
bt:
	ed = m.G1
	if ed == 0 {
		goto bu
	}
	aO = aN
bv:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 8) != 0 {
		goto bw
	}
	bo = N
bx:
	ei = m.G1
	if ei == 0 {
		goto by
	}
	cx = aO
bz:
	cy = cx
	aP = bo
bA:
	en = m.G1
	if en == 0 {
		goto bB
	}
	ah = cy
bC:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 9) != 0 {
		goto bD
	}
bE:
	er = m.G1
	if er == 0 {
		goto bF
	}
	cz = q
bG:
	bq = ah
	br = cz
	bs = aP
	goto aC
bl:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = d6
	cu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = base.B2i32(cu == 0)
	N = cu
	goto bm
bn:
	if aL != 0 {
		cv = aL
		goto br
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aM = d8
	goto bo
bp:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = c
		h = aM
		i = q
		j = N
		k = L
		l = t
		n = u
		o = e
		p = 7
		goto a
	}
	goto bq
bs:
	ec = *(*int32)(unsafe.Add(a, _consts[62]))
	aN = base.B2i32(ec == 0)
	goto bt
bu:
	if aN != 0 {
		cy = aN
		aP = N
		goto bA
	}
	ee = *(*int32)(unsafe.Add(a, _consts[63]))
	aO = ee
	goto bv
bw:
	m.StepsLeft = b - 1
	eg = m.T0[aO].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = c
		h = aO
		i = q
		j = N
		k = L
		l = t
		n = u
		o = e
		p = 8
		goto a
	}
	bo = eg
	goto bx
by:
	ej = 28484856
	ek = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ek - bo
	el = 28484892
	em = *(*int32)(unsafe.Add(a, _consts[65]))
	cw = em - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = cw
	cx = cw
	goto bz
bB:
	eo = *(*int32)(unsafe.Add(a, _consts[66]))
	ah = eo
	goto bC
bD:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		g = c
		h = ah
		i = q
		j = aP
		k = L
		l = t
		n = u
		o = e
		p = 9
		goto a
	}
	goto bE
bF:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if bp != 0 {
		cs = ah
		q = bp
		ct = aP
		goto bk
	}
	cz = bp
	goto bG
aD:
	et = 167
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(et)
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2359(m, c)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = c
		h = bq
		i = br
		j = bs
		k = L
		l = t
		n = u
		o = e
		p = 10
		goto a
	}
	goto aG
aH:
	bx = e
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2362(m, c, 5, 25194561, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		g = c
		h = bt
		i = bu
		j = bv
		k = bw
		l = t
		n = u
		o = bx
		p = 11
		goto a
	}
	goto aK
aL:
	m.G0 = s + 32
	m.StepsLeft = b
	return aQ
}
func Fn2745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, em, en, eo, ep, eq, e, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, d, ae, cx, bN, cy, cz, bO, bP, bQ, bR, cA int32
	var cB, bS, bT, eF, eG, eH, eI, eJ, eK, eL, l, eM, cC, cD, cE, bU int32
	var bV, c, G, n, eN, eO, cF, cG, cH, cI, cJ, cK, H, I, cL, cM int32
	var af, r, J, R, K, eP, eQ, cN, o, S, eR, cO, eS, cP, eT, cQ int32
	var cR, bW, eU, eV, eW, eX, eY, ag, eZ, e0, e1, e2, e3, T, aT, aU int32
	var cS, cT, e4, e5, e6, e7, e8, e9, fa, aV, fb, cU, ah, bX, fc, fd int32
	var cV, fe, aW, p, ff, aX, cW, aY, bY, fg, cX, bZ, fh, fi, aZ, fj int32
	var cY, b0, a0, fk, fl, a1, fm, fn, cZ, fo, ai, fp, fq, fr, fs, ft int32
	var c0, fu, fv, fw, c1, c2, c3, fx, fy, c4, aj, fz, b1, b2, b3, fA int32
	var fB, fC, fD, fE, fF, ak, fG, fH, fI, c5, fJ, a2, fK, c6, c7, fL int32
	var c8, fM, a3, c9, a4, b4, fN, a5, b5, g, i, fO, da, db, al, a6 int32
	var dc, fP, fQ, fR, a7, fS, dd, fT, fU, de, a8, df, dg, dh, di, b6 int32
	var fV, fW, U, dj, fX, a9, b7, b8, dk, ba, b9, am, fY, fZ, f0, bb int32
	var f1, ca, dl, an, V, W, f2, f3, dm, dn, cb, cc, f4, f5, f6, do int32
	var f7, f8, f9, dp, dq, dr, ds, ga, gb, cd, dt, du, ao, X, ap, aq int32
	var ar, gc, dv, gd, dw, dx, dy, bc, Y, as, bd, be, ge, bf, dz, dA int32
	var ce, gf, gg, cf, dB, dC, bg, bh, bi, bj, bk, bl, s, t, gh, bm int32
	var gi, dD, gj, dE, dF, L, dG, cg, ch, ci, bn, cj, gk, bo, dH, gl int32
	var gm, dI, dJ, dK, at, Z, bp, k, bq, gn, gp, ck, dL, gq, gr, dM int32
	var dN, au, av, br, gs, dO, dP, cl, gt, gu, gv, dQ, gw, bs, bt, gx int32
	var gy, N, aw, ax, gz, dR, dS, cm, cn, gA, bu, ay, az, bv, aA, aB int32
	var aC, gB, dT, dU, dV, O, co, cp, dW, cq, bw, cr, gC, cs, gD, gE int32
	var dX, dY, dZ, aD, aE, bx, q, by, gF, gG, ct, d0, gH, gI, d1, d2 int32
	var aF, aG, bz, gJ, d3, d4, cu, gK, gL, gM, d5, gN, bA, bB, gO, gP int32
	var aa, bC, bD, gQ, d6, d7, d8, d9, ab, aH, aI, ac, aJ, aK, aL, aM int32
	var aN, gR, ea, bE, cv, gS, bF, gT, gU, gV, eb, gW, ec, ed, gX, ee int32
	var ef, gY, u, v, w, x, y, z, A, B, C, D, E, gZ, g0, g1 int32
	var g2, g3, g4, f, g5, g6, g7 int32
	var g8, cw, j, g9, ha, aO, ad, aP, bG, bH, P, eg, bI, hb, eh, ei int64
	var bJ, aQ, aR, Q, ej, bK, hc, ek, el, bL, bM, aS, hd, he, F int64
	h = 0
	em = m.G1
	if em == 2 {
		goto p
	}
	d = l0
	ae = l1
	cx = h
	bN = h
	cy = h
	cz = h
	bO = h
	bP = h
	bQ = h
	bR = h
	cw = 0
	cA = h
	cB = h
	bS = h
	bT = h
q:
	eF = m.G1
	if eF == 2 {
		goto r
	}
	l = h
s:
	eM = m.G1
	if eM == 0 {
		goto t
	}
	bU = cx
	bV = cy
	c = cz
	G = cA
	n = cB
u:
	eN = m.G1
	if eN == 0 {
		goto v
	}
	cI = bU
	cJ = bO
	cK = bP
	H = bR
	I = bT
w:
	cL = cI
	cM = bN
	af = bV
	r = cJ
	J = cK
	R = bQ
	j = cw
	K = bS
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto y
	}
	o = cL
	S = cM
z:
	eR = m.G1
	if S != 0 {
		goto A
	}
	cO = 1
B:
	if cO != 0 {
		goto C
	}
	dy = o
	bc = S
	Y = af
	as = r
	bd = R
	bG = j
	be = K
D:
	ge = m.G1
	if ge == 0 {
		goto E
	}
	dA = dy
	ce = J
F:
	gf = m.G1
	if gf == 0 {
		goto G
	}
	dB = dA
H:
	dC = dB
	bg = bc
	bh = Y
	bi = as
	bj = ce
	bk = bd
	bl = H
	bH = bG
	s = be
	t = I
I:
	gh = m.G1
	if gh != 0 {
		goto J
	}
	bm = base.B2i32(ae != 2)
K:
	gi = m.G1
	if gi == 0 {
		goto L
	}
	dE = bm
	dF = bh
M:
	L = dE
	dG = bg
	cg = dF
	ch = bi
	ci = bj
	bn = bk
	cj = bl
	P = bH
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = m.G1
	if gk == 0 {
		goto O
	}
	at = dG
	Z = cg
	bp = ch
	k = ci
	bq = cj
P:
	gn = m.G1
	if gn == 0 {
		goto Q
	}
	au = bp
	av = bn
	br = bq
R:
	gs = m.G1
	if gs == 0 {
		goto S
	}
	cl = br
	bI = P
T:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	dQ = au
V:
	gw = m.G1
	if gw == 0 {
		goto W
	}
	ei = bI
X:
	bs = dQ
	bt = cl
	bJ = ei
h:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
Z:
	N = bs
	aw = av
	ax = bt
	aQ = bJ
i:
	gz = m.G1
	if gz == 0 {
		goto aa
	}
	cm = L
	cn = at
ab:
	gA = m.G1
	if gA == 0 {
		ab = cm
		aH = cn
		aI = Z
		ac = N
		aJ = k
		aK = aw
		aL = ax
		aS = aQ
		aM = s
		aN = t
		goto b
	}
	bu = cm
	ay = cn
	az = Z
	bv = N
	aA = k
	aB = aw
	aC = ax
	aR = aQ
f:
	gB = m.G1
	if gB == 0 {
		goto ac
	}
	dU = bu
	dV = az
ad:
	O = dU
	co = ay
	cp = dV
	dW = bv
	cq = aA
	bw = aB
	cr = aC
	Q = aR
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = m.G1
	if gC == 0 {
		goto af
	}
	aD = co
	aE = cp
	bx = dW
	q = cq
	by = cr
ag:
	gF = m.G1
	if gF == 0 {
		goto ah
	}
	aF = bx
	aG = bw
	bz = by
ai:
	gJ = m.G1
	if gJ == 0 {
		goto aj
	}
	cu = bz
	bK = Q
ak:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(l == 6) != 0 {
		goto al
	}
	d5 = aF
am:
	gN = m.G1
	if gN == 0 {
		goto an
	}
	el = bK
ao:
	bA = d5
	bB = cu
	bL = el
j:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(l == 7) != 0 {
		goto ap
	}
aq:
	aa = bA
	bC = aG
	bD = bB
	bM = bL
k:
	gQ = m.G1
	if gQ == 0 {
		goto ar
	}
	d8 = O
	d9 = aD
as:
	ab = d8
	aH = d9
	aI = aE
	ac = aa
	aJ = q
	aK = bC
	aL = bD
	aS = bM
	aM = s
	aN = t
b:
	gR = m.G1
	if gR == 0 {
		goto at
	}
	bE = d
	cv = aJ
au:
	gS = m.G1
	if gS == 0 {
		goto av
	}
	bF = ab
aw:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(l == 8) != 0 {
		goto ax
	}
	eb = bE
ay:
	gW = m.G1
	if eb != 0 {
		goto az
	}
	ec = 1
aA:
	if ec == 0 {
		ef = bF
		goto aB
	}
	ed = bF
aC:
	gX = m.G1
	if gX != 0 {
		goto aD
	}
	ee = ac
aE:
	ef = ee
aB:
	gY = m.G1
	if gY == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + -64
	eq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(e)+36))
	g8 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	eA = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eC = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = er
	ae = eE
	cx = es
	bN = et
	cy = ew
	cz = eu
	bO = ev
	bP = ex
	bQ = ey
	bR = ez
	cw = g8
	cA = eA
	cB = eB
	bS = eC
	bT = eD
	goto q
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = E
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = D
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - -64
	m.StepsLeft = b
	return 0
r:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	l = eL
	goto s
t:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	bU = base.B2i32(0 < cE)
	bV = cE
	c = cD
	G = cC - 1
	n = cC
	goto u
v:
	if bU != 0 {
		cG = n * 48
		cH = 0
		cI = cG
		cJ = cH
		cK = cH
		H = cG - 32
		I = base.B2i32(ae != 2)
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(c)+532))
	cF = eO - 1
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = cF
	dC = cF
	bg = bN
	bh = bV
	bi = bO
	bj = bP
	bk = bQ
	bl = bR
	bH = cw
	s = bS
	t = bT
	goto I
y:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(eQ+J<<4)+4))
	o = cN
	S = base.B2i32(cN == 0)
	goto z
A:
	cO = eR
	goto B
C:
	eS = m.G1
	cP = 0
	if I&base.B2i32(eS == cP) == cP {
		goto aG
	}
	c7 = S
aH:
	fL = m.G1
	if fL == 0 {
		goto aI
	}
	a5 = o
	b5 = c7
	g = af
	i = R
aJ:
	fO = m.G1
	if fO == 0 {
		goto aK
	}
	da = a5
	db = b5
aL:
	al = da
	a6 = db
	dc = K
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = m.G1
	if fP == 0 {
		goto aN
	}
	a7 = dc
aO:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(l == 1) != 0 {
		goto aP
	}
aQ:
	fU = m.G1
	if fU == 0 {
		goto aR
	}
	dh = al
	di = a6
	b6 = a7
aS:
	fV = m.G1
	if fV == 0 {
		goto aT
	}
	ba = dh
	b9 = di
	aO = j
	am = b6
aU:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(l == 2) != 0 {
		goto aV
	}
	bb = b9
aW:
	f1 = m.G1
	if f1 == 0 {
		goto aX
	}
	dl = ba
aY:
	an = dl
	V = bb
	ad = aO
	W = am
c:
	f2 = m.G1
	if f2 == 0 {
		goto aZ
	}
	cc = an
a0:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(l == 3) != 0 {
		goto a1
	}
	do = V
a2:
	f7 = m.G1
	if f7 == 0 {
		goto a3
	}
	dt = cc
	du = g
a4:
	ao = dt
	X = do
	ap = du
	aq = i
	aP = ad
	ar = W
d:
	gc = m.G1
	if gc != 0 {
		goto a5
	}
	if r != 0 {
		goto a6
	}
	dv = X
a7:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dw = dv
	dx = gd
a8:
	dy = ao
	bc = X
	Y = dx
	as = dw
	bd = aq
	bG = aP
	be = ar
	goto D
aG:
	eT = m.G1
	cQ = 0
	if base.B2i32(eT == cQ)|base.B2i32(l == cQ) != 0 {
		goto a9
	}
	a2 = S
ba:
	fK = m.G1
	if a2 != 0 {
		goto bb
	}
	c6 = 1
bc:
	if c6 == 0 {
		ao = o
		X = a2
		ap = af
		aq = R
		aP = j
		ar = K
		goto d
	}
	c7 = a2
	goto aH
a9:
	cR = 2
	bW = 0
	eU = m.G1
	if eU == cR {
		goto bd
	}
	T = o
	aT = cR
	aU = G
	cS = bW
	cT = bW
be:
	e4 = m.G1
	if e4 == 2 {
		goto bf
	}
	aV = bW
bg:
	fb = m.G1
	if fb == 0 {
		goto bh
	}
	ah = cS
	bX = cT
bi:
	fc = m.G1
	if fc == 0 {
		goto bj
	}
	aW = T
	p = bX
bk:
	ff = m.G1
	if ff == 0 {
		goto bl
	}
	aY = aW
	bY = ah
bm:
	fg = m.G1
	cX = 0
	if base.B2i32(fg == cX)|base.B2i32(aV == cX) != 0 {
		goto bn
	}
	aZ = bY
bo:
	fj = m.G1
	if aZ != 0 {
		goto bp
	}
	cY = 1
bq:
	if cY == 0 {
		aj = aZ
		goto e
	}
	b0 = aY
	a0 = aZ
l:
	fk = m.G1
	if fk == 0 {
		goto br
	}
	a1 = b0
bs:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aV == 1) != 0 {
		goto bt
	}
	ai = a0
bu:
	fp = m.G1
	if fp == 0 {
		goto bv
	}
bw:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aV == 2) != 0 {
		goto bx
	}
	c0 = ai
by:
	fu = m.G1
	if fu == 0 {
		goto bz
	}
bA:
	aj = c0
e:
	fz = m.G1
	if fz == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fJ = m.G1
	if fJ == 1 {
		u = d
		v = o
		w = S
		x = af
		y = r
		z = J
		A = R
		B = H
		F = j
		C = K
		D = I
		E = 0
		goto a
	}
	a2 = c5
	goto ba
bd:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 20
	eY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	T = eZ
	aT = e0
	aU = e1
	cS = e3
	cT = e2
	goto be
g:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = b3
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = b2
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	c5 = 0
	goto m
bf:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	aV = fa
	goto bg
bh:
	cU = 0
	ah = cU
	bX = base.B2i32(T == cU)
	goto bi
bj:
	if bX != 0 {
		aj = ah
		goto e
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if fd != 2 {
		aj = ah
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = fe
	aW = base.B2i32(aT != 2)
	p = cV
	goto bk
bl:
	if aW != 0 {
		b0 = aW
		a0 = ah
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cW = base.B2i32(aX == 0)
	if aX == 0 {
		b0 = aX
		a0 = cW
		goto l
	}
	aY = aX
	bY = cW
	goto bm
bn:
	bZ = 0
	m.StepsLeft = b - 1
	fh = Fn2403(m, aY, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		b1 = aY
		b2 = bY
		b3 = bZ
		goto g
	}
	aZ = fh
	goto bo
bp:
	cY = fj
	goto bq
br:
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = fl
	goto bs
bt:
	m.StepsLeft = b - 1
	fn = Fn2699(m, a1, aT, aU)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	fo = m.G1
	if fo == cZ {
		b1 = a1
		b2 = a0
		b3 = cZ
		goto g
	}
	ai = fn
	goto bu
bv:
	if ai != 0 {
		aj = ai
		goto e
	}
	if 0 <= aU {
		goto n
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if fq&16 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
n:
	goto bw
bx:
	m.StepsLeft = b - 1
	fs = Fn2374(m, p)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		b1 = a1
		b2 = ai
		b3 = 2
		goto g
	}
	c0 = fs
	goto by
bz:
	fv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+56))
	c1 = *(*int32)(unsafe.Add(a, uint32(fw)+28))
	c2 = 16711935
	c3 = base.I32_rotr(c1&c2, int32(8)) | base.I32_rotr(c1, int32(24))&c2
	if c3 != 0 {
		goto bC
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+28))
	c4 = fy
bD:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c4
	goto bA
bC:
	c4 = c3
	goto bD
bB:
	c5 = aj
	goto m
bb:
	c6 = fK
	goto bc
aI:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	fM = base.B2i32(c8 != 2)
	if c8 != 2 {
		ao = o
		X = 0
		ap = fM
		aq = R
		aP = j
		ar = K
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = c9
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	if b4 != 0 {
		ao = c9
		X = b4
		ap = a4
		aq = a3
		aP = j
		ar = K
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a4)+104))
	a5 = base.B2i32(fN < n)
	b5 = b4
	g = a4
	i = a3
	goto aJ
aK:
	if a5 != 0 {
		an = a5
		V = b5
		ad = j
		W = K
		goto c
	}
	da = H
	db = G
	goto aL
aN:
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+100))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+al)))
	a7 = fR
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2401(m, a7)
	a = m.M
	b = m.StepsLeft
	dd = 1
	fT = m.G1
	if fT == dd {
		u = d
		v = al
		w = a6
		x = g
		y = r
		z = J
		A = i
		B = H
		F = j
		C = a7
		D = I
		E = dd
		goto a
	}
	goto aQ
aR:
	de = al + 48
	a8 = a6 + 1
	df = *(*int32)(unsafe.Add(a, uint32(g)+104))
	dg = base.B2i32(a8 < df)
	if a8 < df {
		al = de
		a6 = a8
		dc = dg
		goto aM
	}
	dh = de
	di = a8
	b6 = dg
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = G
	fW = *(*int32)(unsafe.Add(a, uint32(g)+100))
	U = fW + G*48
	dj = *(*int32)(unsafe.Add(a, uint32(U)+28))
	fX = base.B2i32(dj == 0)
	if dj == 0 {
		an = U
		V = fX
		ad = j
		W = b6
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	b7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if b7 == 0 {
		an = U
		V = b7
		ad = j
		W = a9
		goto c
	}
	b8 = base.B2i32(b7 == 27714296)
	if b8 != 0 {
		g9 = int64(*(*uint32)(unsafe.Add(a, uint32(U)+24)))
		ha = *(*int64)(unsafe.Add(a, uint32(g)+168))
		ba = U
		b9 = b8
		aO = g9 * (ha + 4)
		am = a9
		goto aU
	}
	dk = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = dk
	an = dk
	V = b8
	ad = j
	W = a9
	goto c
aV:
	m.StepsLeft = b - 1
	fZ = Fn2691(m, am, aO)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		u = d
		v = ba
		w = b9
		x = g
		y = r
		z = J
		A = i
		B = H
		F = aO
		C = am
		D = I
		E = 2
		goto a
	}
	bb = fZ
	goto aW
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ca
	if bb != 0 {
		ao = ca
		X = bb
		ap = g
		aq = i
		aP = aO
		ar = am
		goto d
	}
	dl = ca
	goto aY
aZ:
	f3 = base.B2i32(0 < n)
	if 0 < n {
		cb = f3
		goto o
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	dn = base.B2i32(dm&16 == 0)
	if dm&16 == 0 {
		cb = dn
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 0
	cb = dn
o:
	cc = cb
	goto a0
a1:
	m.StepsLeft = b - 1
	f5 = Fn2374(m, i)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		u = d
		v = cc
		w = V
		x = g
		y = r
		z = J
		A = i
		B = H
		F = ad
		C = W
		D = I
		E = 3
		goto a
	}
	do = f5
	goto a2
a3:
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+56))
	dp = *(*int32)(unsafe.Add(a, uint32(f9)+28))
	dq = 16711935
	dr = base.I32_rotr(dp&dq, int32(8))
	ds = dr | base.I32_rotr(dp, int32(24))&dq
	if ds == 0 {
		goto bE
	}
	cd = ds
bF:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = cd
	dt = cd
	du = dr
	goto a4
bE:
	ga = *(*int32)(unsafe.Add(a, uint32(i)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+28))
	cd = gb
	goto bF
a5:
	dw = r
	dx = ap
	goto a8
a6:
	dv = r
	goto a7
E:
	bf = J + 1
	dz = base.B2i32(bf < Y)
	if bf < Y {
		cL = dz
		cM = bc
		af = Y
		r = as
		J = bf
		R = bd
		j = bG
		K = be
		goto x
	}
	dA = dz
	ce = bf
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(c)+532))
	cf = gg - 1
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = cf
	if as != 0 {
		ab = cf
		aH = bc
		aI = Y
		ac = as
		aJ = ce
		aK = bd
		aL = H
		aS = bG
		aM = be
		aN = I
		goto b
	}
	dB = cf
	goto H
J:
	bm = dC
	goto K
L:
	if bm != 0 {
		bu = bm
		ay = bg
		az = bh
		bv = bi
		aA = bj
		aB = bk
		aC = bl
		aR = bH
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+432))
	gj = base.B2i32(dD == 0)
	if dD == 0 {
		bu = gj
		ay = bg
		az = bh
		bv = bi
		aA = bj
		aB = bk
		aC = bl
		aR = bH
		goto f
	}
	dE = 0
	dF = -1
	goto M
O:
	bo = cg + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+408))
	gl = base.B2i32(dH <= bo)
	if dH <= bo {
		bu = L
		ay = gl
		az = bo
		bv = ch
		aA = ci
		aB = bn
		aC = cj
		aR = P
		goto f
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+432))
	dI = *(*int32)(unsafe.Add(a, uint32(gm+L)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	dK = 0
	at = dJ
	Z = bo
	bp = dK
	k = dI
	bq = base.B2i32(dJ == dK)
	goto P
Q:
	if bq != 0 {
		N = bp
		aw = bn
		ax = bq
		aQ = P
		goto i
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	dL = *(*int32)(unsafe.Add(a, uint32(ck)))
	gq = base.B2i32(dL < 2)
	if dL < 2 {
		N = bp
		aw = ck
		ax = gq
		aQ = P
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gr + 1
	dM = *(*int32)(unsafe.Add(a, uint32(ck)+88))
	dN = 0
	au = dN
	av = dM
	br = base.B2i32(dM == dN)
	goto R
S:
	if br != 0 {
		bs = au
		bt = br
		bJ = P
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dP = base.B2i32(dO < n)
	if dO < n {
		bs = au
		bt = dP
		bJ = P
		goto h
	}
	eg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eg & -268435457
	cl = dP
	bI = eg
	goto T
U:
	m.StepsLeft = b - 1
	gu = m.T0[av].(func(*base.Module, int32, int32) int32)(m, at, G)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		u = d
		v = L
		w = at
		x = Z
		y = au
		z = k
		A = av
		B = cl
		F = bI
		C = s
		D = t
		E = 4
		goto a
	}
	dQ = gu
	goto V
W:
	hb = *(*int64)(unsafe.Add(a, uint32(c)+32))
	eh = hb | bI&268435456
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eh
	ei = eh
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2387(m, k)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		u = d
		v = L
		w = at
		x = Z
		y = bs
		z = k
		A = av
		B = bt
		F = bJ
		C = s
		D = t
		E = 5
		goto a
	}
	goto Z
aa:
	dR = L + 4
	dS = base.B2i32(N == 0)
	if N == 0 {
		L = dR
		dG = dS
		cg = Z
		ch = N
		ci = k
		bn = aw
		cj = ax
		P = aQ
		goto N
	}
	cm = dR
	cn = dS
	goto ab
ac:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if dT != 0 {
		dU = 0
		dV = -1
		goto ad
	}
	ab = dT
	aH = ay
	aI = az
	ac = 0
	aJ = aA
	aK = aB
	aL = aC
	aS = aR
	aM = s
	aN = t
	goto b
af:
	cs = cp + 1
	gD = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if !(gD <= cs) {
		gE = *(*int32)(unsafe.Add(a, uint32(c)+432))
		dX = *(*int32)(unsafe.Add(a, uint32(gE+O)))
		dY = *(*int32)(unsafe.Add(a, uint32(dX)+8))
		dZ = 0
		aD = dY
		aE = cs
		bx = dZ
		q = dX
		by = base.B2i32(dY == dZ)
		goto ag
	}
	ab = O
	aH = co
	aI = cs
	ac = 0
	aJ = cq
	aK = bw
	aL = cr
	aS = Q
	aM = s
	aN = t
	goto b
ah:
	if by != 0 {
		aa = bx
		bC = bw
		bD = by
		bM = Q
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gG)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	gH = base.B2i32(d0 < 2)
	if d0 < 2 {
		aa = bx
		bC = ct
		bD = gH
		bM = Q
		goto k
	}
	gI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gI + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	d2 = 0
	aF = d2
	aG = d1
	bz = base.B2i32(d1 == d2)
	goto ai
aj:
	if bz != 0 {
		bA = aF
		bB = bz
		bL = Q
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	d4 = base.B2i32(d3 < n)
	if d3 < n {
		bA = aF
		bB = d4
		bL = Q
		goto j
	}
	ej = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ej & -268435457
	cu = d4
	bK = ej
	goto ak
al:
	m.StepsLeft = b - 1
	gL = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, aD, G)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		u = d
		v = O
		w = aD
		x = aE
		y = aF
		z = q
		A = aG
		B = cu
		F = bK
		C = s
		D = t
		E = 6
		goto a
	}
	d5 = gL
	goto am
an:
	hc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ek = hc | bK&268435456
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ek
	el = ek
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2387(m, q)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		u = d
		v = O
		w = aD
		x = aE
		y = bA
		z = q
		A = aG
		B = bB
		F = bL
		C = s
		D = t
		E = 7
		goto a
	}
	goto aq
ar:
	d6 = O + 4
	d7 = base.B2i32(aa == 0)
	if aa == 0 {
		O = d6
		co = d7
		cp = aE
		dW = aa
		cq = q
		bw = bC
		cr = bD
		Q = bM
		goto ae
	}
	d8 = d6
	d9 = d7
	goto as
at:
	if ae == 2 {
		goto bG
	}
bH:
	ea = *(*int32)(unsafe.Add(a, _consts[67]))
	bE = base.B2i32(ea == 0)
	cv = ea
	goto au
bG:
	hd = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = he
	goto bH
av:
	if bE != 0 {
		ed = ab
		goto aC
	}
	bF = 778
	goto aw
ax:
	m.StepsLeft = b - 1
	gU = m.T0[cv].(func(*base.Module, int32) int32)(m, 203)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		u = bE
		v = bF
		w = aH
		x = aI
		y = ac
		z = cv
		A = aK
		B = aL
		F = aS
		C = aM
		D = aN
		E = 8
		goto a
	}
	eb = gU
	goto ay
az:
	ec = gW
	goto aA
aD:
	ee = ed
	goto aE
aF:
	m.StepsLeft = b
	return ef
}
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cS, cT, cU, cV, cW, f, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, n, o, bv, ag, T, aT, bw, aU, bx int32
	var by, bz, bA, bB, bC, aV, aW, dd, de, df, dg, dh, di, dj, u, dk int32
	var dl, bD, aX, dm, aY, ah, bE, ai, dn, bF, v, aZ, a0, do, a1, U int32
	var V, bG, dp, dq, bH, bI, bJ, aj, ak, al, bK, bL, dr, bM, a2, bN int32
	var W, X, Y, Z, bO, bP, a3, a4, a5, a6, c, k, a7, j, p, i int32
	var l, ds, dt, am, du, bQ, bR, bS, s, t, bT, a8, d, an, aa, q int32
	var dv, dw, ao, dx, a9, bU, bV, ap, ab, aq, dy, x, ba, bW, bb, dz int32
	var y, bX, bc, bY, bd, ar, be, bf, bZ, b0, dA, b1, b2, as, at, b3 int32
	var b4, b5, dB, bg, dC, au, av, aw, ax, r, z, e, dD, dE, ay, dF int32
	var b6, dG, dH, b7, dI, az, dJ, dK, dL, b8, dM, b9, ca, cb, aA, dN int32
	var cc, dO, dP, bh, dQ, dR, aB, dS, dT, aC, dU, dV, dW, bi, dX, dY int32
	var cd, dZ, d0, ce, cf, cg, ch, bj, d1, d2, aD, d3, d4, aE, aF, d5 int32
	var d6, ci, d7, cj, ck, cl, aG, aH, bk, bl, d8, d9, cm, cn, co, cp int32
	var bm, bn, ac, ad, ea, cq, eb, aI, aJ, ec, aK, cr, aL, bo, ed, ee int32
	var ef, bp, eg, cs, bq, aM, eh, ct, aN, cu, cv, cw, cx, cy, br, aO int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, w, A, cJ, cK, ei, bs int32
	var ej, cL, cM, cN, aP, bt, bu, ek, el, aQ, em, en, eo, cO, ep, cP int32
	var cQ, eq, er, aR, aS, es, cR, ae, af, et, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, eu, ev, ew, ex, ey int32
	var ez, g, eA, eB, eC int32
	var eD int64
	_, _ = dY, dZ
	h = 0
	cS = m.G1
	if cS == 2 {
		goto o
	}
	n = l0
	o = l1
	bv = h
	ag = h
	T = h
	aT = h
	bw = h
	aU = h
	bx = h
	by = h
	bz = h
	bA = h
	bB = h
	bC = h
	aV = h
	aW = h
p:
	dd = m.G1
	if dd == 2 {
		goto q
	}
	u = h
r:
	dk = m.G1
	if dk == 0 {
		goto s
	}
	a3 = bv
	a4 = ag
	a5 = T
	a6 = aT
	c = bw
	k = bx
	a7 = by
	j = bz
	p = bA
	i = bB
	l = bC
t:
	ds = m.G1
	if ds == 0 {
		goto u
	}
	am = a3
v:
	du = m.G1
	if du == 0 {
		goto w
	}
	bR = a5
	bS = a7
	s = aV
	t = aW
x:
	bT = am
	a8 = a4
	d = bR
	an = a6
	aa = aU
	q = bS
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto z
	}
	ao = bT
A:
	dx = m.G1
	if dx == 0 {
		goto B
	}
	ap = ao
	ab = a8
	aq = an
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	ax = ap
	r = ab
	z = aq
	e = aa
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	ay = ax
G:
	dF = m.G1
	b6 = 0
	if base.B2i32(dF == b6)|base.B2i32(u == b6) != 0 {
		goto H
	}
I:
	dH = m.G1
	if dH == 0 {
		aR = i
		aS = l
		goto e
	}
	b7 = ay
J:
	dI = m.G1
	if dI != 0 {
		goto K
	}
	az = base.B2i32(c == 0)
L:
	dJ = m.G1
	if dJ == 0 {
		goto M
	}
	aA = az
N:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(u == 1) != 0 {
		goto O
	}
P:
	dP = m.G1
	if dP == 0 {
		aE = aA
		aF = r
		goto f
	}
	bh = aA
g:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	aB = bh
R:
	dS = m.G1
	if dS == 0 {
		goto S
	}
	aC = aB
T:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(u == 2) != 0 {
		goto U
	}
	bi = aC
V:
	dX = m.G1
	if dX == 0 {
		goto W
	}
	cf = bi
	cg = r
X:
	ch = cf
	bj = cg
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	aD = ch
aa:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(u == 3) != 0 {
		goto ab
	}
ac:
	aE = aD
	aF = bj
f:
	d5 = m.G1
	if d5 == 0 {
		goto ad
	}
	ck = aE
	cl = aF
ae:
	aG = ck
	aH = cl
	bk = z
	bl = e
h:
	d8 = m.G1
	if d8 == 0 {
		goto af
	}
	co = aG
	cp = aH
ag:
	bm = co
	bn = cp
	ac = bk
	ad = bl
i:
	ea = m.G1
	if ea == 0 {
		goto ah
	}
	aI = bm
	aJ = bn
ai:
	ec = m.G1
	if ec == 0 {
		goto aj
	}
	aL = aI
	bo = aJ
ak:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(u == 4) != 0 {
		goto al
	}
	bp = aL
am:
	eg = m.G1
	if bp != 0 {
		goto an
	}
	cs = 1
ao:
	if cs == 0 {
		aR = i
		aS = l
		goto e
	}
	bq = bp
	aM = bo
j:
	eh = m.G1
	if eh == 0 {
		goto ap
	}
	cw = bq
	cx = d
	cy = q
aq:
	br = n
	aO = o
	cz = cw
	cA = aM
	cB = cx
	cC = ac
	cD = c
	cE = ad
	cF = k
	cG = cy
	cH = j
	cI = p
	w = i
	A = l
	cJ = s
	cK = t
ar:
	ei = m.G1
	if ei == 0 {
		goto as
	}
	cL = cz
	cM = cA
	cN = cB
at:
	aP = cL
	bt = cM
	bu = cN
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = m.G1
	if ek == 0 {
		goto av
	}
	aQ = bt
aw:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(u == 5) != 0 {
		goto ax
	}
	cO = aQ
ay:
	ep = m.G1
	if ep == 0 {
		goto az
	}
aA:
	er = m.G1
	if er == 0 {
		goto aB
	}
	aR = w
	aS = A
e:
	es = m.G1
	if es != 0 {
		goto aC
	}
	cR = 2
aD:
	ae = aR
	af = cR
c:
	et = m.G1
	if et == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + -64
	cW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	da = *(*int32)(unsafe.Add(a, uint32(f)+56))
	db = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = cX
	o = dc
	bv = cY
	ag = cZ
	T = c0
	aT = c1
	bw = c2
	aU = c3
	bx = c5
	by = c4
	bz = c6
	bA = c7
	bB = c8
	bC = c9
	aV = da
	aW = db
	goto p
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = S
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = R
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - -64
	m.StepsLeft = b
	return 0
q:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	u = dj
	goto r
s:
	dl = m.G0
	bD = dl - 16
	m.G0 = bD
	aX = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(dm)))
	ah = *(*int32)(unsafe.Add(a, uint32(aX)+40))
	if ah == 0 {
		goto aF
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	ai = bE - 1
	if bE <= 0 {
		goto aG
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	bF = T
	v = ai
	aZ = dn + ai<<4
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	do = base.B2i32(a0 == 0)
	if a0 == 0 {
		bI = do
		bJ = bF
		goto k
	}
	a1 = a0
	U = ah
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V == bG {
		goto aJ
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[68]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[68]))))
	if dp != dq {
		bI = U
		bJ = V
		goto k
	}
aK:
	bH = 1
	a1 = a1 + bH
	U = U + bH
	goto aI
b:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a3 = base.B2i32(bP == bO)
	a4 = W
	a5 = X
	a6 = Y
	c = aY
	k = bP
	a7 = ah
	j = aX
	p = Z
	i = bD
	l = bO
	goto t
aF:
	W = ag
	X = T
	Y = aT
	Z = -1
	goto b
aG:
	W = ag
	X = T
	Y = ai
	Z = ai
	goto b
aL:
	W = bM
	X = a2
	Y = bN
	Z = -1
	goto b
k:
	if v != 0 {
		bM = bI
		a2 = bJ
		goto l
	}
	aj = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[69]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ah))))
	if ak == al {
		goto aN
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[68]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[68]))))
	dr = base.B2i32(bK != bL)
	if bK != bL {
		bM = dr
		a2 = al
		goto l
	}
aO:
	aj = aj + 1
	goto aM
aJ:
	if V != 0 {
		goto aK
	}
	W = U
	X = V
	Y = v
	Z = v
	goto b
l:
	bN = v - 1
	if 0 < v {
		bF = a2
		v = bN
		aZ = aZ - 16
		goto aH
	}
	goto aL
aN:
	if ak != 0 {
		goto aO
	}
	W = ak
	X = al
	Y = v
	Z = 0
	goto b
u:
	if a3 != 0 {
		ae = i
		af = l
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(k)))
	am = base.B2i32(dt <= 0)
	goto v
w:
	if am != 0 {
		br = n
		aO = o
		cz = am
		cA = a4
		cB = a5
		cC = a6
		cD = c
		cE = aU
		cF = k
		cG = a7
		cH = j
		cI = p
		w = i
		A = l
		cJ = aV
		cK = aW
		goto ar
	}
	bQ = k + 8
	bR = bQ
	bS = 0
	s = j + 4
	t = bQ
	goto x
z:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	ao = dw
	goto A
B:
	if ao != 0 {
		bm = ao
		bn = a8
		ac = an
		ad = aa
		goto i
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	bU = a9 & 4
	if bU != 0 {
		bm = a9
		bn = bU
		ac = an
		ad = aa
		goto i
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ap = a9
	ab = bV
	aq = bV & 1
	goto C
D:
	if aq != 0 {
		aG = ap
		aH = ab
		bk = aq
		bl = aa
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ba = base.B2i32(x == 0)
	if x == 0 {
		aG = ap
		aH = ab
		bk = ba
		bl = x
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = bW - 1
	if bW <= 0 {
		goto aP
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = bb
	bX = ba
	bc = dz + bb<<4
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bY == 0 {
		b2 = bX
		goto m
	}
	bd = bY
	ar = x
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == bf {
		goto aS
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[68]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[68]))))
	dA = base.B2i32(bZ != b0)
	if bZ != b0 {
		b2 = dA
		goto m
	}
aT:
	b1 = 1
	bd = bd + b1
	ar = ar + b1
	goto aR
d:
	ax = base.B2i32(au == p)
	r = av
	z = aw
	e = x
	goto E
aP:
	au = bb
	av = ab
	aw = ba
	goto d
aU:
	au = -1
	av = dC
	aw = bg
	goto d
m:
	if y != 0 {
		bg = b2
		goto n
	}
	as = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[69]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(as+x))))
	b4 = base.B2i32(at != b3)
	if b4 == 0 {
		goto aW
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[68]))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[68]))))
	if b5 != dB {
		bg = b5
		goto n
	}
aX:
	as = as + 1
	goto aV
aS:
	if bf != 0 {
		goto aT
	}
	au = y
	av = ar
	aw = be
	goto d
n:
	dC = base.B2i32(0 < y)
	if 0 < y {
		y = y - 1
		bX = bg
		bc = bc - 16
		goto aQ
	}
	goto aU
aW:
	if at != 0 {
		goto aX
	}
	au = 0
	av = at
	aw = b4
	goto d
F:
	if ax != 0 {
		b7 = ax
		goto J
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	eD = *(*int64)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(i))) = eD
	ay = dE
	goto G
H:
	m.StepsLeft = b - 1
	Fn2347(m, ay, 25203397, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		B = n
		C = o
		D = ay
		E = r
		F = d
		G = z
		H = c
		I = e
		J = k
		K = q
		L = j
		N = p
		O = i
		P = l
		Q = s
		R = t
		S = 0
		goto a
	}
	goto I
K:
	az = b7
	goto L
M:
	if az != 0 {
		bh = az
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(dK) <= uint32(e) {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(dL) <= uint32(e) {
		goto aZ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(dM)) {
		b9 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = b9
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		aE = b9
		aF = r
		goto f
	}
aY:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+552))
	cb = base.B2i32(ca == 0)
	if ca == 0 {
		bh = cb
		goto g
	}
	aA = cb
	goto N
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	aE = b8
	aF = r
	goto f
O:
	m.StepsLeft = b - 1
	Fn2275(m, c, e)
	a = m.M
	b = m.StepsLeft
	cc = 1
	dO = m.G1
	if dO == cc {
		B = n
		C = o
		D = aA
		E = r
		F = d
		G = z
		H = c
		I = e
		J = k
		K = q
		L = j
		N = p
		O = i
		P = l
		Q = s
		R = t
		S = cc
		goto a
	}
	goto P
Q:
	dR = *(*int32)(unsafe.Add(a, _consts[62]))
	aB = base.B2i32(dR == 0)
	goto R
S:
	if aB != 0 {
		ch = aB
		bj = r
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, _consts[63]))
	aC = dT
	goto T
U:
	m.StepsLeft = b - 1
	dV = m.T0[aC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		B = n
		C = o
		D = aC
		E = r
		F = d
		G = z
		H = c
		I = e
		J = k
		K = q
		L = j
		N = p
		O = i
		P = l
		Q = s
		R = t
		S = 2
		goto a
	}
	bi = dV
	goto V
W:
	dY = 28484856
	cd = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cd - bi
	dZ = 28484892
	d0 = *(*int32)(unsafe.Add(a, _consts[65]))
	ce = d0 - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = ce
	cf = ce
	cg = cd
	goto X
Z:
	d2 = *(*int32)(unsafe.Add(a, _consts[66]))
	aD = d2
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		B = n
		C = o
		D = aD
		E = bj
		F = d
		G = z
		H = c
		I = e
		J = k
		K = q
		L = j
		N = p
		O = i
		P = l
		Q = s
		R = t
		S = 3
		goto a
	}
	goto ac
ad:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	ci = d6 | 1024
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(ci)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	cj = d7 | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cj)
	ck = ci
	cl = cj
	goto ae
af:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cm = aH | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cm)
	cn = aG | 256
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d9
	co = cn
	cp = cm
	goto ag
ah:
	cq = t + q*48
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+14)))
	aI = cq
	aJ = eb & 8
	goto ai
aj:
	if aJ != 0 {
		bq = aI
		aM = aJ
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	cr = base.B2i32(aK == 0)
	if aK == 0 {
		bq = aK
		aM = cr
		goto j
	}
	aL = aK
	bo = cr
	goto ak
al:
	m.StepsLeft = b - 1
	ee = Fn2502(m, s, aL)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		B = n
		C = o
		D = aL
		E = bo
		F = d
		G = ac
		H = c
		I = ad
		J = k
		K = q
		L = j
		N = p
		O = i
		P = l
		Q = s
		R = t
		S = 4
		goto a
	}
	bp = ee
	goto am
an:
	cs = eg
	goto ao
ap:
	ct = d + 48
	aN = q + 1
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	cv = base.B2i32(aN < cu)
	if aN < cu {
		bT = cv
		a8 = aM
		d = ct
		an = ac
		aa = ad
		q = aN
		goto y
	}
	cw = cv
	cx = ct
	cy = aN
	goto aq
as:
	bs = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if bs == 0 {
		ae = w
		af = A
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ej <= 0 {
		ae = w
		af = A
		goto c
	}
	cL = 20
	cM = bs
	cN = 0
	goto at
av:
	el = *(*int32)(unsafe.Add(a, uint32(aP+bt)))
	aQ = el
	goto aw
ax:
	m.StepsLeft = b - 1
	en = Fn2913(m, br, aQ)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		B = br
		C = aO
		D = aP
		E = aQ
		F = bu
		G = cC
		H = cD
		I = cE
		J = cF
		K = cG
		L = cH
		N = cI
		O = w
		P = A
		Q = cJ
		R = cK
		S = 5
		goto a
	}
	cO = en
	goto ay
az:
	if cO != 0 {
		aR = w
		aS = A
		goto e
	}
	cP = bu + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	eq = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cP < eq {
		aP = aP + 24
		bt = cQ
		bu = cP
		goto au
	}
	goto aA
aB:
	ae = w
	af = 0
	goto c
aC:
	cR = aS
	goto aD
aE:
	m.G0 = ae + 16
	m.StepsLeft = b
	return af
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, cZ, c0, c1, c2, c3, d, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, l, a9, ba, g, X, n, bK, bL, bM int32
	var ar, as, bb, bc, at, au, av, dk, dl, dm, dn, do, dp, dq, s, dr int32
	var ds, dt, aw, b, ax, f, du, bN, bO, dv, ay, bd, az, h, dw, bP int32
	var bQ, N, w, x, bR, o, bS, bT, be, bf, bg, dx, dy, O, aA, p int32
	var dz, bU, dA, dB, q, dC, dD, dE, i, aB, P, dF, ae, dG, bV, dH int32
	var dI, bW, dJ, bh, dK, aC, dL, bX, Y, af, bi, dM, dN, ag, bY, dO int32
	var dP, dQ, bj, dR, bk, dS, bZ, Z, b0, b1, aD, ah, aa, dT, dU, dV int32
	var aE, dW, dX, dY, b2, b3, dZ, bl, Q, ai, d0, aj, d1, d2, d3, aF int32
	var d4, b4, d5, b5, b6, b7, aG, aH, ak, d6, aI, b8, d7, d8, bm, b9 int32
	var aJ, ca, cb, cc, cd, ce, cf, bn, bo, bp, ab, bq, br, al, bs, bt int32
	var bu, d9, ea, am, eb, cg, ec, ed, ee, ch, ef, ci, eg, eh, an, j int32
	var cj, t, ck, cl, aK, aL, aM, aN, aO, aP, aQ, ei, cm, ej, cn, co int32
	var ek, cp, cq, el, aR, r, ao, em, cr, en, bv, eo, ep, eq, er, es int32
	var R, et, eu, ev, ew, ex, ey, ez, u, aS, aT, aU, aV, bw, cs, eA int32
	var eB, eC, eD, eE, eF, eG, ct, eH, eI, cu, eJ, aW, cv, cw, eK, cx int32
	var eL, eM, bx, eN, aX, eO, eP, S, by, bz, eQ, eR, eS, eT, cy, eU int32
	var eV, eW, eX, eY, eZ, e0, T, e1, e2, e3, cz, e4, bA, e5, aY, e6 int32
	var cA, ac, cB, cC, cD, aZ, e7, cE, e8, a0, ap, e9, cF, fa, fb, fc int32
	var bB, fd, a1, fe, cG, ad, cH, cI, cJ, bC, ff, fg, cK, fh, a2, cL int32
	var cM, fi, bD, fj, fk, fl, fm, fn, U, fo, fp, fq, fr, fs, ft, fu int32
	var v, a3, a4, a5, a6, bE, cN, fv, fw, fx, fy, fz, fA, fB, cO, fC int32
	var fD, cP, fE, a7, cQ, cR, fF, cS, fG, fH, bF, fI, a8, fJ, fK, V int32
	var bG, bH, fL, fM, fN, fO, cT, fP, fQ, fR, fS, fT, fU, fV, W, fW int32
	var fX, fY, cU, fZ, cV, f0, bI, f1, f2, aq, f3, cW, f4, f5, bJ, f6 int32
	var cX, cY, f7, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, f8, f9, ga, gb, gc, gd, e, ge, gf, gg int32
	k = 0
	cZ = m.G1
	if cZ == 2 {
		goto h
	}
	l = l0
	a9 = l1
	ba = l2
	g = l3
	X = l4
	n = l5
	bK = k
	bL = k
	bM = k
	ar = k
	as = k
	bb = k
	bc = k
	at = k
	au = k
	av = k
i:
	dk = m.G1
	if dk == 2 {
		goto j
	}
	s = k
k:
	dr = m.G1
	if dr == 0 {
		goto l
	}
	aw = a9
	b = bK
	ax = bL
	f = bM
m:
	du = m.G1
	if du == 0 {
		goto n
	}
	ay = aw
	bd = ba
	az = ax
	h = bb
o:
	dw = m.G1
	if dw == 0 {
		goto p
	}
	bP = ay
	bQ = X
	N = bc
	w = au
q:
	x = bP
	bR = bd
	o = bQ
	bS = az
	bT = ar
	be = as
	bf = at
	bg = av
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dx = m.G1
	if dx == 0 {
		goto s
	}
	O = bR
	aA = bS
	p = bT
t:
	dz = m.G1
	bU = 0
	if base.B2i32(dz == bU)|base.B2i32(s == bU) != 0 {
		goto u
	}
	q = bf
v:
	dC = m.G1
	if dC == 0 {
		goto w
	}
	i = aA
	aB = be
	P = bg
x:
	dF = m.G1
	if dF == 0 {
		goto y
	}
	ae = aB
z:
	dG = m.G1
	if ae != 0 {
		goto A
	}
	bV = 1
B:
	if bV != 0 {
		goto C
	}
	aC = O
D:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	af = aC
	bi = ae
F:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto G
	}
	ag = base.B2i32(i < bi)
H:
	if ag != 0 {
		goto I
	}
	bY = 1
J:
	if bY != 0 {
		goto K
	}
	bk = af
L:
	dS = m.G1
	if dS == 0 {
		goto M
	}
	b0 = i
	b1 = ag
N:
	aD = bk
	ah = b0
	aa = b1
b:
	dT = m.G1
	if dT == 0 {
		goto O
	}
	aE = aD
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	bl = aE
	Q = ah
	ai = p
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	aj = bl
T:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(s == 3) != 0 {
		goto U
	}
V:
	d3 = m.G1
	if d3 == 0 {
		aG = aj
		aH = Q
		ak = ai
		goto c
	}
	aF = aj
W:
	d4 = m.G1
	if d4 == 0 {
		goto X
	}
	b6 = aF
	b7 = ai
Y:
	aG = b6
	aH = Q
	ak = b7
c:
	d6 = m.G1
	if d6 == 0 {
		goto Z
	}
	cb = x
	cc = aG
	cd = o
	ce = aH
	cf = ak
aa:
	bn = cb
	bo = cc
	bp = cd
	ab = ce
	bq = cf
	br = aa
	al = N
	bs = q
	bt = w
	bu = P
ab:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	am = l
ad:
	eb = m.G1
	if am != 0 {
		goto ae
	}
	cg = 1
af:
	if cg != 0 {
		goto ag
	}
	ci = am
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	j = ci
	cj = bn
	t = bo
	ck = bp
	cl = ab
	aK = bq
	aL = br
	aM = h
	aN = al
	aO = bs
	aP = bt
	aQ = bu
aj:
	ei = m.G1
	if ei == 0 {
		goto ak
	}
	aR = cj
	r = ck
	ao = cl
al:
	em = m.G1
	if ao != 0 {
		goto am
	}
	cr = 1
an:
	if cr != 0 {
		goto ao
	}
	aY = aR
ap:
	e6 = m.G1
	if e6 == 0 {
		goto aq
	}
	cB = aY
	cC = ao
ar:
	cD = cB
	aZ = cC
as:
	e7 = m.G1
	if e7 == 0 {
		goto at
	}
	a0 = cD
	ap = g
au:
	e9 = m.G1
	if ap != 0 {
		goto av
	}
	cF = 1
aw:
	if cF != 0 {
		goto ax
	}
	a1 = a0
ay:
	fe = m.G1
	if fe == 0 {
		goto az
	}
	cH = a1
	cI = ap
aA:
	cJ = cH
	bC = cI
aB:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto aC
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a2 = cK
	cL = base.B2i32(cK < fh)
aD:
	if cL != 0 {
		goto aE
	}
	cM = 1
aF:
	if cM != 0 {
		goto aG
	}
	bI = a2
aH:
	f1 = m.G1
	if f1 == 0 {
		goto aI
	}
d:
	f3 = m.G1
	if f3 == 0 {
		goto aJ
	}
	cX = aZ
aK:
	cY = cX
aL:
	f7 = m.G1
	if f7 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + -64
	c3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	da = *(*int32)(unsafe.Add(a, uint32(d)+28))
	db = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	de = *(*int32)(unsafe.Add(a, uint32(d)+44))
	df = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+56))
	di = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = c4
	a9 = dj
	ba = c5
	g = c6
	X = c7
	n = c8
	bK = c9
	bL = da
	bM = db
	ar = dc
	as = dd
	bb = de
	bc = df
	at = dg
	au = dh
	av = di
	goto i
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = L
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = K
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - -64
	m.StepsLeft = c
	return 0
j:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	s = dq
	goto k
l:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	aw = a9 - 1
	b = ds
	ax = 0
	f = dt
	goto m
n:
	switch aw {
	case 0:
		cY = ax
		goto aL
	case 1:
	default:
		j = l
		cj = aw
		t = ba
		ck = X
		cl = ax
		aK = ar
		aL = as
		aM = bb
		aN = bc
		aO = at
		aP = au
		aQ = av
		goto aj
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)+48))
	bO = f + bN
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bO
	dv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = base.B2i32(0 < f)
	bd = bO
	az = dv
	h = bN + 1
	goto o
p:
	if ay != 0 {
		bP = X + 8
		bQ = 0
		N = f - 1
		w = az + f
		goto q
	}
	bn = ay
	bo = bd
	bp = X
	ab = az
	bq = ar
	br = as
	al = f - 1
	bs = at
	bt = au
	bu = av
	goto ab
s:
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	O = o + h
	aA = dy
	p = o + n
	goto t
u:
	m.StepsLeft = c - 1
	dA = Fn2550(m, l, aA)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		y = l
		z = x
		A = O
		B = g
		C = o
		D = aA
		E = p
		F = be
		G = h
		H = N
		I = bf
		J = w
		K = bg
		L = 0
		goto a
	}
	q = dA
	goto v
w:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = dE
	aB = dD
	P = base.B2i32(N <= o)
	goto x
y:
	if P != 0 {
		af = O
		bi = aB
		goto F
	}
	ae = base.B2i32(i < aB)
	goto z
A:
	bV = dG
	goto B
C:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(s == 1) != 0 {
		goto aN
	}
	bh = O
aO:
	dK = m.G1
	if dK == 0 {
		aD = bh
		ah = i
		aa = ae
		goto b
	}
	aC = bh
	goto D
aN:
	m.StepsLeft = c - 1
	dI = Fn2518(m, b, 53, p, w, O)
	a = m.M
	c = m.StepsLeft
	bW = 1
	dJ = m.G1
	if dJ == bW {
		y = l
		z = x
		A = O
		B = g
		C = o
		D = i
		E = p
		F = ae
		G = h
		H = N
		I = q
		J = w
		K = P
		L = bW
		goto a
	}
	bh = dI
	goto aO
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = bX + i*20
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Y))) = 53
	aD = aC
	ah = Y
	aa = bX
	goto b
G:
	ag = bi
	goto H
I:
	bY = dM
	goto J
K:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(s == 2) != 0 {
		goto aP
	}
	bj = af
aQ:
	dR = m.G1
	if dR == 0 {
		aD = bj
		ah = i
		aa = ag
		goto b
	}
	bk = bj
	goto L
aP:
	m.StepsLeft = c - 1
	dP = Fn2518(m, b, 54, p, g, af)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		y = l
		z = x
		A = af
		B = g
		C = o
		D = i
		E = p
		F = ag
		G = h
		H = N
		I = q
		J = w
		K = P
		L = 2
		goto a
	}
	bj = dP
	goto aQ
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = bZ + i*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Z))) = 54
	b0 = Z
	b1 = bZ
	goto N
O:
	dU = *(*int32)(unsafe.Add(a, uint32(b)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+83)))
	aE = dV
	goto P
Q:
	if aE != 0 {
		aG = aE
		aH = ah
		ak = p
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b2 = dX + dY*20
	b3 = b2 - 19
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	bl = b3
	Q = b2
	ai = base.B2i32(dZ == 0)
	goto R
S:
	if ai != 0 {
		aF = bl
		goto W
	}
	aj = Q - 20
	goto T
U:
	m.StepsLeft = c - 1
	Fn2506(m, b, aj, q, -2)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		y = l
		z = x
		A = aj
		B = g
		C = o
		D = Q
		E = ai
		F = aa
		G = h
		H = N
		I = q
		J = w
		K = P
		L = 3
		goto a
	}
	goto V
X:
	b4 = base.B2i32(q == 0)
	if q == 0 {
		aG = aF
		aH = Q
		ak = b4
		goto c
	}
	d5 = 254
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(d5)
	b5 = Q - 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = q
	b6 = b5
	b7 = b4
	goto Y
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < aI {
		goto aR
	}
	bm = ak
aS:
	b9 = x + 16
	aJ = o + 1
	ca = base.B2i32(f != aJ)
	if f != aJ {
		x = b9
		bR = ca
		o = aJ
		bS = aI
		bT = bm
		be = aa
		bf = q
		bg = P
		goto r
	}
	cb = b9
	cc = ca
	cd = aJ
	ce = aI
	cf = bm
	goto aa
aR:
	b8 = aI * 20
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d8 = 128
	*(*uint16)(unsafe.Add(a, uint32(b8+d7-18))) = uint16(d8)
	bm = b8
	goto aS
ac:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+112))
	am = base.B2i32(ab < ea)
	goto ad
ae:
	cg = eb
	goto af
ag:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(s == 4) != 0 {
		goto aT
	}
	ch = am
aU:
	ef = m.G1
	if ef == 0 {
		goto aV
	}
	ci = ch
	goto ah
aT:
	m.StepsLeft = c - 1
	ed = Fn2518(m, b, 81, n, h, al)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		y = am
		z = bn
		A = bo
		B = g
		C = bp
		D = ab
		E = bq
		F = br
		G = h
		H = al
		I = bs
		J = bt
		K = bu
		L = 4
		goto a
	}
	ch = ed
	goto aU
aV:
	m.StepsLeft = c
	return h
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	eh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = eh + ab*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(an))) = 81
	m.StepsLeft = c
	return h
ak:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if cm == 0 {
		goto aW
	}
	co = cm - 1
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(co)
	ek = *(*int32)(unsafe.Add(a, uint32(co&255<<2+j)+132))
	cp = ek
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	el = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aR = cq
	r = cp
	ao = base.B2i32(cq < el)
	goto al
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+48))
	cn = ej + 1
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = cn
	cp = cn
	goto aX
am:
	cr = em
	goto an
ao:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(s == 5) != 0 {
		goto aY
	}
	bA = aR
aZ:
	e5 = m.G1
	if e5 == 0 {
		cD = bA
		aZ = ao
		goto as
	}
	aY = bA
	goto ap
aY:
	bv = 0
	eo = m.G1
	if eo == 2 {
		goto a0
	}
	u = b
	aS = 28
	aT = t
	aU = g
	aV = n
	bw = f
	cs = bv
a1:
	eA = m.G1
	if eA == 2 {
		goto a2
	}
	ct = bv
a3:
	eH = m.G1
	eI = m.G1
	if eI != 0 {
		goto a4
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)+108))
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+112))
	aW = cu
	cv = base.B2i32(cu < eJ)
a5:
	if cv != 0 {
		goto a6
	}
	cw = 1
a7:
	if cw != 0 {
		goto a8
	}
	aX = aW
a9:
	eO = m.G1
	if eO == 0 {
		goto ba
	}
bb:
	bz = aX
bc:
	eQ = m.G1
	if eQ == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e4 = m.G1
	if e4 == 1 {
		y = j
		z = aR
		A = t
		B = g
		C = r
		D = ao
		E = aK
		F = aL
		G = aM
		H = aN
		I = aO
		J = aP
		K = aQ
		L = 5
		goto a
	}
	bA = cz
	goto aZ
a0:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 28
	es = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(R)))
	eu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(R)+24))
	u = et
	aS = eu
	aT = ev
	aU = ew
	aV = ex
	bw = ey
	cs = ez
	goto a1
be:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = aW
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	cz = 0
	goto e
a2:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ct = eG
	goto a3
a4:
	aW = cs
	cv = bv
	goto a5
a6:
	cw = eH
	goto a7
a8:
	eK = m.G1
	cx = 0
	if base.B2i32(eK == cx)|base.B2i32(ct == cx) != 0 {
		goto bf
	}
	bx = aW
bg:
	eN = m.G1
	if eN == 0 {
		bz = bx
		goto bc
	}
	aX = bx
	goto a9
bf:
	m.StepsLeft = c - 1
	eL = Fn2518(m, u, aS, aT, aU, aV)
	a = m.M
	c = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto be
	}
	bx = eL
	goto bg
ba:
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = aX + 1
	eP = *(*int32)(unsafe.Add(a, uint32(u)+104))
	S = eP + aX*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aT
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(by)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(by)
	goto bb
bd:
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+83)))
	if eS == 0 {
		goto bh
	}
bi:
	cz = bz
	goto e
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(u)+104))
	cy = eT + bz*20
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = bw
	eU = 253
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(eU)
	goto bi
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = cA + aY*20
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ac))) = 64796
	cB = ac
	cC = cA
	goto ar
at:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a0 = cE
	ap = base.B2i32(cE < e8)
	goto au
av:
	cF = e9
	goto aw
ax:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(s == 6) != 0 {
		goto bj
	}
	bB = a0
bk:
	fd = m.G1
	if fd == 0 {
		cJ = bB
		bC = ap
		goto aB
	}
	a1 = bB
	goto ay
bj:
	m.StepsLeft = c - 1
	fb = Fn2518(m, b, 98, n, f, r)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		y = j
		z = a0
		A = t
		B = ap
		C = r
		D = aZ
		E = aK
		F = aL
		G = aM
		H = aN
		I = aO
		J = aP
		K = aQ
		L = 6
		goto a
	}
	bB = fb
	goto bk
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = cG + a1*20
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ad))) = 98
	cH = ad
	cI = cG
	goto aA
aC:
	a2 = cJ
	cL = bC
	goto aD
aE:
	cM = ff
	goto aF
aG:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(s == 7) != 0 {
		goto bl
	}
	cV = a2
bm:
	f0 = m.G1
	if f0 == 0 {
		goto d
	}
	bI = cV
	goto aH
bl:
	bD = 0
	fj = m.G1
	if fj == 2 {
		goto bn
	}
	v = b
	a3 = 140
	a4 = t
	a5 = r
	a6 = n
	bE = f
	cN = bD
bo:
	fv = m.G1
	if fv == 2 {
		goto bp
	}
	cO = bD
bq:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto br
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+108))
	fE = *(*int32)(unsafe.Add(a, uint32(v)+112))
	a7 = cP
	cQ = base.B2i32(cP < fE)
bs:
	if cQ != 0 {
		goto bt
	}
	cR = 1
bu:
	if cR != 0 {
		goto bv
	}
	a8 = a7
bw:
	fJ = m.G1
	if fJ == 0 {
		goto bx
	}
by:
	bH = a8
bz:
	fL = m.G1
	if fL == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fZ = m.G1
	if fZ == 1 {
		y = j
		z = a2
		A = t
		B = bC
		C = r
		D = aZ
		E = aK
		F = aL
		G = aM
		H = aN
		I = aO
		J = aP
		K = aQ
		L = 7
		goto a
	}
	cV = cU
	goto bm
bn:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 28
	fn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	fp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(U)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(U)+24))
	v = fo
	a3 = fp
	a4 = fq
	a5 = fr
	a6 = fs
	bE = ft
	cN = fu
	goto bo
bB:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = a7
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 28
	cU = 0
	goto f
bp:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cO = fB
	goto bq
br:
	a7 = cN
	cQ = bD
	goto bs
bt:
	cR = fC
	goto bu
bv:
	fF = m.G1
	cS = 0
	if base.B2i32(fF == cS)|base.B2i32(cO == cS) != 0 {
		goto bC
	}
	bF = a7
bD:
	fI = m.G1
	if fI == 0 {
		bH = bF
		goto bz
	}
	a8 = bF
	goto bw
bC:
	m.StepsLeft = c - 1
	fG = Fn2518(m, v, a3, a4, a5, a6)
	a = m.M
	c = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bB
	}
	bF = fG
	goto bD
bx:
	*(*int32)(unsafe.Add(a, uint32(v)+108)) = a8 + 1
	fK = *(*int32)(unsafe.Add(a, uint32(v)+104))
	V = fK + a8*20
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a4
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(bG)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(bG)
	goto by
bA:
	fM = *(*int32)(unsafe.Add(a, uint32(v)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+83)))
	if fN == 0 {
		goto bE
	}
bF:
	cU = bH
	goto f
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(v)+104))
	cT = fO + bH*20
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = bE
	fP = 253
	*(*uint8)(unsafe.Add(a, uint32(cT)+1)) = uint8(fP)
	goto bF
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = f2 + bI*20
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aq))) = 64908
	goto d
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < cW {
		goto bG
	}
bH:
	if r == 0 {
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if 7 < uint32(bJ) {
		goto g
	}
	f6 = bJ + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(bJ<<2+j)+132)) = r
g:
	cX = t
	goto aK
bG:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f5 = 16
	*(*uint16)(unsafe.Add(a, uint32(f4+cW*20-18))) = uint16(f5)
	goto bH
aM:
	m.StepsLeft = c
	return cY
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dl, dm, dn, do, dp, d, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, h, ac, bn, r, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, dI, dJ, dK, dL, dM int32
	var dN, dO, p, dP, dQ, b8, b9, ca, cb, cc, bo, ad, dR, bp, bq, av int32
	var ae, cd, K, br, I, ce, q, i, n, af, k, dS, cf, dT, bs, l int32
	var dU, aw, cg, ch, dV, dW, ax, ay, az, aA, dX, dY, dZ, ci, d0, cj int32
	var ck, d1, cl, aB, aC, d2, cm, bt, d3, d4, J, d5, bu, d6, cn, ag int32
	var ah, V, d7, co, d8, d9, cp, ea, bv, eb, aD, ec, cq, cr, ed, W int32
	var cs, ct, cu, cv, cw, cx, cy, ee, ef, bw, eg, cz, ai, aj, L, N int32
	var eh, cA, ei, bx, ej, ek, el, em, en, O, eo, ep, eq, er, es, et int32
	var eu, s, aE, aF, aG, aH, by, cB, ev, ew, ex, ey, ez, eA, eB, cC int32
	var eC, eD, cD, eE, aI, cE, cF, eF, cG, eG, eH, bz, eI, aJ, eJ, eK int32
	var P, bA, bB, eL, eM, eN, eO, cH, eP, eQ, eR, eS, eT, eU, eV, Q int32
	var eW, eX, eY, cI, eZ, bC, e0, aK, e1, cJ, cK, e2, X, cL, Y, bD int32
	var ak, al, e3, e4, aL, j, e5, cM, e6, e7, o, e8, e9, aM, c, fa int32
	var fb, cN, t, aN, bE, fc, am, cO, cP, fd, cQ, cR, fe, an, ff, cS int32
	var bF, bG, bH, bI, aO, aP, bJ, ao, aQ, fg, fh, fi, cT, aR, ap, R int32
	var u, v, w, fj, aS, fk, cU, g, aT, fl, fm, fn, cV, fo, cW, cX int32
	var cY, aU, fp, fq, fr, aq, fs, ft, aV, fu, fv, aW, fw, fx, fy, bK int32
	var fz, fA, cZ, fB, fC, c0, c1, c2, c3, bL, fD, fE, aX, fF, fG, ar int32
	var as, fH, bM, fI, c4, fJ, at, aY, au, Z, fK, c5, fL, bN, fM, fN int32
	var fO, fP, fQ, S, fR, fS, fT, fU, fV, fW, fX, x, aZ, a0, a1, a2 int32
	var bO, c6, fY, fZ, f0, f1, f2, f3, f4, c7, f5, f6, c8, f7, a3, c9 int32
	var da, f8, db, f9, ga, bP, gb, a4, gc, gd, T, bQ, bR, ge, gf, gg int32
	var gh, dc, gi, gj, gk, gl, gm, gn, gp, U, gq, gr, gs, dd, gt, bS int32
	var gu, a5, gv, de, df, gw, aa, dg, dh, di, a6, a7, a8, a9, ba, bb int32
	var bc, bd, gx, gy, dj, ab, be, bf, bg, bh, bi, bj, bk, bl, gz, bT int32
	var gA, gB, y, z, A, B, C, D, E, F, G, H, gC, gD, gE, gF int32
	var gG, gH, e, gI, gJ, gK int32
	var gL, bm, dk int64
	_, _ = fA, fB
	f = 0
	dl = m.G1
	if dl == 2 {
		goto k
	}
	h = l0
	ac = l1
	bn = l2
	r = l3
	bm = l4
	bU = f
	bV = f
	bW = f
	bX = f
	bY = f
	bZ = f
	b0 = f
	b1 = f
	b2 = f
	b3 = f
	b4 = f
	b5 = f
	b6 = f
	b7 = f
l:
	dI = m.G1
	if dI == 2 {
		goto m
	}
	p = f
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	cb = bn
	cc = bU
	bo = bV
	ad = b3
p:
	dR = m.G1
	if dR == 0 {
		goto q
	}
	bp = b4
	bq = b5
r:
	av = cb
	ae = cc
	cd = bo
	K = bW
	br = bX
	I = bY
	ce = bZ
	q = b0
	i = b1
	n = b2
	af = b6
	k = b7
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if dS == 0 {
		goto t
	}
	bs = cd
	l = ce
u:
	dU = m.G1
	if dU == 0 {
		goto v
	}
	ax = ae
	ay = bs
	az = br
	aA = af
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	aB = ax
	aC = ay
y:
	d2 = m.G1
	cm = 0
	if base.B2i32(d2 == cm)|base.B2i32(p == cm) != 0 {
		goto z
	}
	J = aC
A:
	d5 = m.G1
	if d5 == 0 {
		goto B
	}
	ag = aB
	ah = K
	V = az
C:
	d7 = m.G1
	if ah != 0 {
		goto D
	}
	co = 1
E:
	if co != 0 {
		goto F
	}
	aD = ag
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
	ct = aD
	cu = ah
	cv = V
I:
	cw = ct
	cx = cu
	cy = cv
J:
	ee = m.G1
	if ee == 0 {
		goto K
	}
	ai = cw
	aj = cx
	L = cy
	N = I
L:
	eh = m.G1
	if aj != 0 {
		goto M
	}
	cA = 1
N:
	if cA != 0 {
		goto O
	}
	aK = ai
P:
	e1 = m.G1
	if e1 == 0 {
		goto Q
	}
	cL = aK
	Y = J
	bD = aj
	ak = L
	al = N
R:
	e3 = m.G1
	if e3 == 0 {
		goto S
	}
	aL = cL
	j = q
T:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(p == 3) != 0 {
		goto U
	}
	o = n
V:
	e8 = m.G1
	if e8 == 0 {
		goto W
	}
	aM = aL
	c = bD
X:
	fa = m.G1
	if fa == 0 {
		goto Y
	}
	bI = aM
	aO = Y
	aP = ak
	bJ = al
	ao = i
	aQ = k
Z:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(p == 4) != 0 {
		goto aa
	}
	cT = bI
ab:
	aR = cT
	ap = aO
	R = aP
	u = bJ
	v = ao
	w = aQ
c:
	fj = m.G1
	if fj != 0 {
		goto ac
	}
	aS = base.B2i32(c == 0)
ad:
	fk = m.G1
	if fk == 0 {
		goto ae
	}
	g = aS
	aT = ap
af:
	fl = m.G1
	if fl == 0 {
		goto ag
	}
	aU = aT
ah:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(p == 5) != 0 {
		goto ai
	}
aj:
	fr = m.G1
	if fr == 0 {
		ar = g
		as = aU
		goto b
	}
	aq = aU
f:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	aV = g
al:
	fu = m.G1
	if fu == 0 {
		goto am
	}
	aW = aV
an:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(p == 6) != 0 {
		goto ao
	}
	bK = aW
ap:
	fz = m.G1
	if fz == 0 {
		goto aq
	}
	c1 = bK
	c2 = aq
ar:
	c3 = c1
	bL = c2
as:
	fD = m.G1
	if fD == 0 {
		goto at
	}
	aX = c3
au:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(p == 7) != 0 {
		goto av
	}
aw:
	ar = aX
	as = bL
b:
	fH = m.G1
	if fH == 0 {
		goto ax
	}
	at = ar
	aY = as
	au = c
	Z = R
ay:
	fK = m.G1
	if au != 0 {
		goto az
	}
	c5 = 1
aA:
	if c5 != 0 {
		goto aB
	}
	a5 = at
aC:
	gv = m.G1
	if gv == 0 {
		goto aD
	}
	dg = a5
	dh = au
	di = Z
aE:
	a6 = dg
	a7 = dh
	a8 = di
	a9 = u
	ba = j
	bb = v
	bc = o
	bd = w
d:
	gx = m.G1
	if gx == 0 {
		goto aF
	}
	dj = a6
aG:
	ab = dj
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bc
	bk = aA
	bl = bd
e:
	gz = m.G1
	if gz == 0 {
		goto aH
	}
g:
	gB = m.G1
	if gB == 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b
	return
k:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 80
	dp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	du = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = dq
	ac = dH
	bn = dr
	r = ds
	bm = gL
	bU = dt
	bV = du
	bW = dv
	bX = dw
	bY = dx
	bZ = dy
	b0 = dz
	b1 = dA
	b2 = dC
	b3 = dB
	b4 = dD
	b5 = dE
	b6 = dF
	b7 = dG
	goto l
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = H
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = G
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 80
	m.StepsLeft = b
	return
m:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	p = dO
	goto n
o:
	dQ = m.G0
	b8 = dQ - 16
	m.G0 = b8
	b9 = bn + 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+44)))
	cb = b9
	cc = ca
	bo = base.B2i32(ca <= b9)
	ad = b8
	goto p
q:
	if bo != 0 {
		goto g
	}
	bp = h + 132
	bq = ac + 760
	goto r
t:
	cf = bq + av*104
	dT = *(*int32)(unsafe.Add(a, uint32(cf)+60))
	bs = base.B2i32(dT == 0)
	l = cf
	goto u
v:
	if bs != 0 {
		ab = ae
		be = K
		bf = br
		bg = I
		bh = q
		bi = i
		bj = n
		bk = af
		bl = k
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+46)))
	if cg != 0 {
		ab = ae
		be = K
		bf = cg
		bg = I
		bh = q
		bi = i
		bj = n
		bk = af
		bl = k
		goto e
	}
	dk = *(*int64)(unsafe.Add(a, uint32(aw)))
	ch = base.B2i32(dk&bm != 0)
	if dk&bm != 0 {
		ab = ae
		be = K
		bf = ch
		bg = I
		bh = q
		bi = i
		bj = n
		bk = af
		bl = k
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+41)))
	ax = base.B2i32(dW&1 == 0)
	ay = aw
	az = ch
	aA = dV
	goto w
x:
	if ax != 0 {
		cL = ax
		Y = ay
		bD = K
		ak = az
		al = I
		goto R
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if ci == 0 {
		goto aK
	}
	ck = ci - 1
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(ck)
	d1 = *(*int32)(unsafe.Add(a, uint32(bp+ck&255<<2)))
	cl = d1
aL:
	aB = dZ
	aC = cl
	goto y
aK:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	cj = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cj
	cl = cj
	goto aL
z:
	bt = 0
	m.StepsLeft = b - 1
	d3 = Fn3436(m, h, aB, l, bt, bt, aC)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		y = aB
		z = aC
		A = K
		B = az
		C = I
		D = q
		E = i
		F = n
		G = k
		H = bt
		goto a
	}
	J = d3
	goto A
B:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	cn = *(*int32)(unsafe.Add(a, uint32(bu)+108))
	ag = bu
	ah = base.B2i32(cn < d6)
	V = cn
	goto C
D:
	co = d7
	goto E
F:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(p == 1) != 0 {
		goto aM
	}
	bv = ag
aN:
	eb = m.G1
	if eb == 0 {
		cw = bv
		cx = ah
		cy = V
		goto J
	}
	aD = bv
	goto G
aM:
	m.StepsLeft = b - 1
	d9 = Fn2518(m, ag, 13, J, r, 0)
	a = m.M
	b = m.StepsLeft
	cp = 1
	ea = m.G1
	if ea == cp {
		y = ag
		z = J
		A = ah
		B = V
		C = I
		D = q
		E = i
		F = n
		G = k
		H = cp
		goto a
	}
	bv = d9
	goto aN
H:
	cq = V + 1
	*(*int32)(unsafe.Add(a, uint32(aD)+108)) = cq
	cr = V * 20
	ed = *(*int32)(unsafe.Add(a, uint32(aD)+104))
	W = cr + ed
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(W))) = 13
	ct = W
	cu = cq
	cv = cr
	goto I
K:
	ef = *(*int32)(unsafe.Add(a, uint32(l)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	cz = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	ai = bw
	aj = base.B2i32(cz < eg)
	L = ef
	N = cz
	goto L
M:
	cA = eh
	goto N
O:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(p == 2) != 0 {
		goto aO
	}
	bC = ai
aP:
	e0 = m.G1
	if e0 == 0 {
		a6 = bC
		a7 = aj
		a8 = L
		a9 = N
		ba = q
		bb = i
		bc = n
		bd = k
		goto d
	}
	aK = bC
	goto P
aO:
	bx = 0
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	s = ai
	aE = 65
	aF = L
	aG = r
	aH = J
	by = 1
	cB = bx
aR:
	ev = m.G1
	if ev == 2 {
		goto aS
	}
	cC = bx
aT:
	eC = m.G1
	eD = m.G1
	if eD != 0 {
		goto aU
	}
	cD = *(*int32)(unsafe.Add(a, uint32(s)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(s)+112))
	aI = cD
	cE = base.B2i32(cD < eE)
aV:
	if cE != 0 {
		goto aW
	}
	cF = 1
aX:
	if cF != 0 {
		goto aY
	}
	aJ = aI
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
a1:
	bB = aJ
a2:
	eL = m.G1
	if eL == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eZ = m.G1
	if eZ == 1 {
		y = ai
		z = J
		A = aj
		B = L
		C = N
		D = q
		E = i
		F = n
		G = k
		H = 2
		goto a
	}
	bC = cI
	goto aP
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 28
	en = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(O)))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	er = *(*int32)(unsafe.Add(a, uint32(O)+12))
	es = *(*int32)(unsafe.Add(a, uint32(O)+16))
	et = *(*int32)(unsafe.Add(a, uint32(O)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+24))
	s = eo
	aE = ep
	aF = eq
	aG = er
	aH = es
	by = et
	cB = eu
	goto aR
a4:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aI
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 28
	cI = 0
	goto h
aS:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cC = eB
	goto aT
aU:
	aI = cB
	cE = bx
	goto aV
aW:
	cF = eC
	goto aX
aY:
	eF = m.G1
	cG = 0
	if base.B2i32(eF == cG)|base.B2i32(cC == cG) != 0 {
		goto a5
	}
	bz = aI
a6:
	eI = m.G1
	if eI == 0 {
		bB = bz
		goto a2
	}
	aJ = bz
	goto aZ
a5:
	m.StepsLeft = b - 1
	eG = Fn2518(m, s, aE, aF, aG, aH)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto a4
	}
	bz = eG
	goto a6
a0:
	*(*int32)(unsafe.Add(a, uint32(s)+108)) = aJ + 1
	eK = *(*int32)(unsafe.Add(a, uint32(s)+104))
	P = eK + aJ*20
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aF
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(bA)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(P)+1)) = uint8(bA)
	goto a1
a3:
	eM = *(*int32)(unsafe.Add(a, uint32(s)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+83)))
	if eN == 0 {
		goto a7
	}
a8:
	cI = bB
	goto h
a7:
	eO = *(*int32)(unsafe.Add(a, uint32(s)+104))
	cH = eO + bB*20
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = by
	eP = 253
	*(*uint8)(unsafe.Add(a, uint32(cH)+1)) = uint8(eP)
	goto a8
Q:
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(aK)+108)) = N + cJ
	cK = N * 20
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)+104))
	X = cK + e2
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(X))) = 64833
	a6 = X
	a7 = cK
	a8 = L
	a9 = N
	ba = q
	bb = i
	bc = n
	bd = k
	goto d
S:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+24)))
	aL = ad + 12
	j = e4
	goto T
U:
	cM = 0
	m.StepsLeft = b - 1
	e6 = Fn3441(m, h, l, cM, cM, aL)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		y = aL
		z = Y
		A = bD
		B = ak
		C = al
		D = j
		E = i
		F = n
		G = k
		H = 3
		goto a
	}
	o = e6
	goto V
W:
	e9 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aM = base.B2i32(j == 0)
	c = e9
	goto X
Y:
	if aM != 0 {
		aR = aM
		ap = Y
		R = ak
		u = al
		v = i
		w = k
		goto c
	}
	fb = base.B2i32(c == 0)
	if c == 0 {
		aR = fb
		ap = Y
		R = ak
		u = al
		v = i
		w = k
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = j
	aN = c
	bE = o
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if 65 < fc {
		goto ba
	}
	am = 1
	cO = aN + am
	cP = bE + am
	fd = base.B2i32(am < t)
	cQ = t - am
	if am < t {
		t = cQ
		aN = cO
		bE = cP
		goto a9
	}
	aR = cQ
	ap = cO
	R = cP
	u = fd
	v = i
	w = cN
	goto c
ba:
	cR = 1
	fe = base.B2i32(uint32(t) < 2)
	if uint32(t) < 2 {
		bG = fe
		bH = cR
		goto i
	}
	an = 0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*int8)(unsafe.Add(a, uint32(c+j-1+an))))
	if 65 < ff {
		goto bc
	}
	cS = 1
	bF = an - cS
	if 2 < bF+t+cS {
		an = bF
		goto bb
	}
	bG = bF
	bH = cR
i:
	bI = t
	aO = aN
	aP = bE
	bJ = bG
	ao = bH
	aQ = cN
	goto Z
bc:
	bG = an
	bH = t + an
	goto i
aa:
	m.StepsLeft = b - 1
	fh = Fn3081(m, aQ, 97, aP, ao, 0, aO, ao)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		y = bI
		z = aO
		A = c
		B = aP
		C = bJ
		D = j
		E = ao
		F = o
		G = aQ
		H = 4
		goto a
	}
	cT = fh
	goto ab
ac:
	aS = aR
	goto ad
ae:
	if aS != 0 {
		ar = aS
		as = ap
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	g = cU
	aT = base.B2i32(cU == 0)
	goto af
ag:
	if aT != 0 {
		aq = aT
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(fm) <= uint32(c) {
		goto bd
	}
	fn = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(fn) <= uint32(c) {
		goto be
	}
	fo = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(c) < uint32(fo)) {
		cW = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = cW
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = c
		ar = g
		as = cW
		goto b
	}
bd:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+552))
	cY = base.B2i32(cX == 0)
	if cX == 0 {
		aq = cY
		goto f
	}
	aU = cY
	goto ah
be:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = c
	ar = g
	as = cV
	goto b
ai:
	m.StepsLeft = b - 1
	Fn2275(m, g, c)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		y = g
		z = aU
		A = c
		B = R
		C = u
		D = j
		E = v
		F = o
		G = w
		H = 5
		goto a
	}
	goto aj
ak:
	ft = *(*int32)(unsafe.Add(a, _consts[62]))
	aV = base.B2i32(ft == 0)
	goto al
am:
	if aV != 0 {
		c3 = aV
		bL = aq
		goto as
	}
	fv = *(*int32)(unsafe.Add(a, _consts[63]))
	aW = fv
	goto an
ao:
	m.StepsLeft = b - 1
	fx = m.T0[aW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		y = aW
		z = aq
		A = c
		B = R
		C = u
		D = j
		E = v
		F = o
		G = w
		H = 6
		goto a
	}
	bK = fx
	goto ap
aq:
	fA = 28484856
	cZ = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cZ - bK
	fB = 28484892
	fC = *(*int32)(unsafe.Add(a, _consts[65]))
	c0 = fC - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = c0
	c1 = c0
	c2 = cZ
	goto ar
at:
	fE = *(*int32)(unsafe.Add(a, _consts[66]))
	aX = fE
	goto au
av:
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		y = aX
		z = bL
		A = c
		B = R
		C = u
		D = j
		E = v
		F = o
		G = w
		H = 7
		goto a
	}
	goto aw
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	c4 = *(*int32)(unsafe.Add(a, uint32(bM)+108))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+60))
	at = bM
	aY = fJ
	au = base.B2i32(c4 < fI)
	Z = c4
	goto ay
az:
	c5 = fK
	goto aA
aB:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(p == 8) != 0 {
		goto bf
	}
	bS = at
bg:
	gu = m.G1
	if gu == 0 {
		a6 = bS
		a7 = au
		a8 = Z
		a9 = u
		ba = j
		bb = v
		bc = o
		bd = w
		goto d
	}
	a5 = bS
	goto aC
bf:
	bN = 0
	fM = m.G1
	if fM == 2 {
		goto bh
	}
	x = at
	aZ = 65
	a0 = aY
	a1 = r
	a2 = o
	bO = j
	c6 = bN
bi:
	fY = m.G1
	if fY == 2 {
		goto bj
	}
	c7 = bN
bk:
	f5 = m.G1
	f6 = m.G1
	if f6 != 0 {
		goto bl
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+108))
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+112))
	a3 = c8
	c9 = base.B2i32(c8 < f7)
bm:
	if c9 != 0 {
		goto bn
	}
	da = 1
bo:
	if da != 0 {
		goto bp
	}
	a4 = a3
bq:
	gc = m.G1
	if gc == 0 {
		goto br
	}
bs:
	bR = a4
bt:
	ge = m.G1
	if ge == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G1
	if gt == 1 {
		y = at
		z = aY
		A = au
		B = Z
		C = u
		D = j
		E = v
		F = o
		G = w
		H = 8
		goto a
	}
	bS = dd
	goto bg
bh:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 28
	fQ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	fS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(S)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(S)+24))
	x = fR
	aZ = fS
	a0 = fT
	a1 = fU
	a2 = fV
	bO = fW
	c6 = fX
	goto bi
bv:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = a3
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 28
	dd = 0
	goto j
bj:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	c7 = f4
	goto bk
bl:
	a3 = c6
	c9 = bN
	goto bm
bn:
	da = f5
	goto bo
bp:
	f8 = m.G1
	db = 0
	if base.B2i32(f8 == db)|base.B2i32(c7 == db) != 0 {
		goto bw
	}
	bP = a3
bx:
	gb = m.G1
	if gb == 0 {
		bR = bP
		goto bt
	}
	a4 = bP
	goto bq
bw:
	m.StepsLeft = b - 1
	f9 = Fn2518(m, x, aZ, a0, a1, a2)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bv
	}
	bP = f9
	goto bx
br:
	*(*int32)(unsafe.Add(a, uint32(x)+108)) = a4 + 1
	gd = *(*int32)(unsafe.Add(a, uint32(x)+104))
	T = gd + a4*20
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a0
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(bQ)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(bQ)
	goto bs
bu:
	gf = *(*int32)(unsafe.Add(a, uint32(x)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+83)))
	if gg == 0 {
		goto by
	}
bz:
	dd = bR
	goto j
by:
	gh = *(*int32)(unsafe.Add(a, uint32(x)+104))
	dc = gh + bR*20
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = bO
	gi = 253
	*(*uint8)(unsafe.Add(a, uint32(dc)+1)) = uint8(gi)
	goto bz
aD:
	de = Z + 1
	*(*int32)(unsafe.Add(a, uint32(a5)+108)) = de
	df = Z * 20
	gw = *(*int32)(unsafe.Add(a, uint32(a5)+104))
	aa = df + gw
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aa))) = 64833
	dg = aa
	dh = de
	di = df
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 0
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+44)))
	dj = gy
	goto aG
aH:
	bT = av + 1
	gA = base.B2i32(bT < ab&255)
	if bT < ab&255 {
		av = bT
		ae = ab
		cd = gA
		K = be
		br = bf
		I = bg
		ce = l
		q = bh
		i = bi
		n = bj
		af = bk
		k = bl
		goto s
	}
	goto g
aI:
	m.G0 = ad + 16
	goto aJ
}
func Fn3572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, e, a8, J, a9, ba, at, bb, bc, N, au, cd, ce, cf, cg, ch int32
	var ci, cj, h, ck, cl, bd, cm, cn, C, av, co, cp, be, O, cq, cr int32
	var cs, ct, bf, bg, Z, D, c, v, P, cu, bh, bi, bj, cv, cw, aw int32
	var ax, cx, bk, bl, cy, cz, bm, aa, d, cA, ay, E, az, cB, cC, bn int32
	var Q, cD, cE, cF, cG, cH, cI, cJ, R, ab, K, y, f, cK, cL, bo int32
	var cM, ac, cN, S, cO, T, cP, ad, bp, aA, aB, aC, aD, aE, aF, cQ int32
	var cR, bq, z, aG, ae, cS, af, cT, cU, cV, cW, cX, cY, br, cZ, bs int32
	var bt, aH, ag, c0, bu, c1, c2, bv, aI, ah, A, c3, c4, aJ, B, ai int32
	var bw, aj, c5, bx, U, by, c6, bz, aK, c7, bA, c8, c9, bB, da, bC int32
	var aL, db, V, dc, aM, bD, bE, aN, aO, aP, aQ, W, aR, ak, bF, aS int32
	var X, aT, aU, al, dd, aV, bG, de, aW, bH, aX, F, aY, G, L, df int32
	var bI, dg, dh, di, dj, dk, am, dl, dm, dn, do, aZ, a0, Y, bJ, dp int32
	var dq, dr, ds, dt, du, dv, bK, dw, dx, a1, a2, dy, bL, dz, dA, bM int32
	var dB, dC, dD, dE, dF, dG, dH, an, dI, dJ, dK, bN, dL, w, dM, bO int32
	var bP, dN, dO, ao, dP, dQ, ap, dR, dS, aq, dT, dU, dV, a3, dW, dX int32
	var dY, dZ, d0, bQ, bR, bS, a4, d1, d2, ar, d3, d4, bT, bU, d5, a5 int32
	var d6, d7, d8, d9, k, l, n, o, p, q, r, s, t, ea, eb, ec int32
	var ed, ee, ef, i, eg, eh, ei int32
	var ej, bV, ek, bW, el, H, as, em, bX, en, I, j, eo, ep, u int64
	var a6, a7 float64
	_, _, _, _ = ct, cG, dX, dZ
	x = 0
	bY = m.G1
	if bY == 2 {
		goto k
	}
	e = l0
	a8 = l1
	J = l2
	a9 = x
	ba = x
	bV = 0
	at = x
	bb = x
	bc = x
	N = x
	au = x
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	h = x
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	Z = a8
	D = a9
	c = ba
	as = bV
	v = bb
	P = bc
p:
	cu = m.G1
	if cu == 0 {
		goto q
	}
	ax = Z
r:
	cx = m.G1
	bk = 0
	if base.B2i32(cx == bk)|base.B2i32(h == bk) != 0 {
		goto s
	}
	bm = P
t:
	aa = ax
	d = bm
d:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	R = aa
	ab = J
	K = D
	j = as
	y = at
	f = au
v:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	ac = ab
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	aC = R
	aD = ac
	aE = K
	aF = N
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	bq = aC
	z = aD
	aG = aE
	ae = aF
C:
	cS = m.G1
	if cS != 0 {
		goto D
	}
	af = c + 40
E:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	aH = af
	ag = aG
I:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	c2 = m.G1
	if c2 == 0 {
		goto e
	}
	bv = aH
	aI = z
	ah = ag
	A = ae
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	F = bv
	aY = aI
	G = ah
	L = y
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	w = aY
P:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	dO = m.G1
	if dO != 0 {
		goto S
	}
	ao = base.B2i32(w == 0)
T:
	dP = m.G1
	if dP == 0 {
		goto U
	}
	ap = ao
V:
	dR = m.G1
	if dR == 0 {
		goto W
	}
	aq = ap
X:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 7) != 0 {
		goto Y
	}
	a3 = G
Z:
	dW = m.G1
	if dW == 0 {
		goto aa
	}
	bR = aq
ab:
	bS = bR
	a4 = a3
ac:
	d1 = m.G1
	if d1 == 0 {
		goto ad
	}
	ar = bS
ae:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 8) != 0 {
		goto af
	}
ag:
	bT = ar
	bU = a4
ah:
	d5 = m.G1
	if d5 != 0 {
		goto ai
	}
	a5 = c + 40
aj:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
al:
	d8 = m.G1
	if d8 == 0 {
		goto am
	}
e:
	d9 = m.G1
	if d9 == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
k:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 48
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ej = *(*int64)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = b3
	a8 = cc
	J = b4
	a9 = b5
	ba = b6
	bV = ej
	at = b7
	bb = b8
	bc = b9
	N = ca
	au = cb
	goto l
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = t
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 48
	m.StepsLeft = b
	return
m:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = cj
	goto n
o:
	cl = m.G0
	bd = cl - 352
	m.G0 = bd
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	C = *(*int32)(unsafe.Add(a, uint32(J)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	if av&36 != 0 {
		goto ap
	}
	if av&8 != 0 {
		goto aq
	}
	bW = 0
	if av&18 == 0 {
		H = bW
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if co == 0 {
		H = bW
		goto b
	}
	cp = m.G0
	be = 16
	O = cp - be
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	m.StepsLeft = b - 1
	ct = Fn2496(m, cq, O+8, cr, cs)
	a = m.M
	b = m.StepsLeft
	el = *(*int64)(unsafe.Add(a, uint32(O)+8))
	m.G0 = O + be
	H = el
b:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Z = base.B2i32(bg == bf)
	D = bg
	c = bd
	as = H
	v = cn
	P = bf
	goto p
ap:
	ek = *(*int64)(unsafe.Add(a, uint32(C)))
	H = ek
	goto b
aq:
	a6 = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(a6, float64(-9.223372036854775e+18)) != 0 {
		goto ar
	}
	if base.F64_gt(a6, float64(9.223372036854775e+18)) != 0 {
		goto as
	}
	H = base.I64_trunc_sat_f64_s(a6)
	goto b
ar:
	H = int64(-9223372036854775807 - 1)
	goto b
as:
	H = 9223372036854775807
	goto b
q:
	if Z != 0 {
		aa = Z
		d = P
		goto d
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	bi = 514
	if bh&bi != bi {
		goto at
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	cv = base.B2i32(bj != 1)
	if bj == 1 {
		cw = *(*int32)(unsafe.Add(a, uint32(D)+8))
		aa = cv
		d = cw
		goto d
	}
at:
	aw = bh & 1
	if aw != 0 {
		aa = aw
		d = P
		goto d
	}
	ax = aw
	goto r
s:
	bl = 1
	m.StepsLeft = b - 1
	cy = Fn2296(m, D, bl)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == bl {
		k = e
		l = ax
		n = J
		o = D
		u = as
		p = at
		q = P
		r = N
		s = au
		t = 0
		goto a
	}
	bm = cy
	goto t
u:
	ay = base.I32_wrap_i64(as)
	E = *(*int32)(unsafe.Add(a, uint32(J)+8))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(E)+16)))
	if az&36 != 0 {
		goto au
	}
	if az&8 != 0 {
		goto av
	}
	bX = 0
	if az&18 == 0 {
		I = bX
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cB == 0 {
		I = bX
		goto c
	}
	cC = m.G0
	bn = 16
	Q = cC - bn
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+18)))
	m.StepsLeft = b - 1
	cG = Fn2496(m, cD, Q+8, cE, cF)
	a = m.M
	b = m.StepsLeft
	en = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	m.G0 = Q + bn
	I = en
c:
	cH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+ay<<4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+388))
	*(*int32)(unsafe.Add(a, uint32(v)+388)) = 0
	R = c + 40
	ab = cI
	K = ay
	j = I
	y = base.B2i32(ay == 1)
	f = cJ
	goto v
au:
	em = *(*int64)(unsafe.Add(a, uint32(E)))
	I = em
	goto c
av:
	a7 = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(a7, float64(-9.223372036854775e+18)) != 0 {
		goto aw
	}
	if base.F64_gt(a7, float64(9.223372036854775e+18)) != 0 {
		goto ax
	}
	I = base.I64_trunc_sat_f64_s(a7)
	goto c
aw:
	I = int64(-9223372036854775807 - 1)
	goto c
ax:
	I = 9223372036854775807
	goto c
w:
	m.StepsLeft = b - 1
	cL = Fn3559(m, R, ab, v, d, y)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cM = m.G1
	if cM == bo {
		k = e
		l = R
		n = ab
		o = K
		u = j
		p = y
		q = d
		r = N
		s = f
		t = bo
		goto a
	}
	ac = cL
	goto x
y:
	if ac != 0 {
		bq = R
		z = ac
		aG = K
		ae = N
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+308))
	cO = base.B2i32(S == 0)
	if S == 0 {
		aA = cO
		aB = K
		goto h
	}
	T = int32(*(*int16)(unsafe.Add(a, uint32(S)+34)))
	cP = base.B2i32(T == 1)
	if T == 1 {
		aA = cP
		aB = K
		goto h
	}
	ad = base.I32_wrap_i64(j)
	bp = base.B2i32(ad < T)
	if ad < T {
		bv = bp
		aI = T
		ah = ad
		A = S
		goto L
	}
	aA = bp
	aB = ad
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 125559
	*(*int32)(unsafe.Add(a, uint32(c))) = 25228170
	aC = aA
	aD = 11
	aE = aB
	aF = S
	goto z
A:
	m.StepsLeft = b - 1
	Fn2269(m, 11, 25303602, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		k = e
		l = aC
		n = aD
		o = aE
		u = j
		p = y
		q = d
		r = aF
		s = f
		t = 2
		goto a
	}
	goto B
D:
	af = bq
	goto E
F:
	m.StepsLeft = b - 1
	Fn3567(m, af)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = e
		l = af
		n = z
		o = aG
		u = j
		p = y
		q = d
		r = ae
		s = f
		t = 3
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(v)+388)) = f
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	if cX&1 == 0 {
		goto e
	}
	cY = base.B2i32(z == 2)
	if z == 2 {
		goto ay
	}
	br = z << 2
	cZ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[70])))
	bs = br
	bt = cZ
az:
	aH = bs
	ag = bt
	goto I
ay:
	bs = cY
	bt = 25213434
	goto az
J:
	bu = 1
	m.StepsLeft = b - 1
	Fn2436(m, e, ag, -1, bu, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == bu {
		k = e
		l = aH
		n = z
		o = ag
		u = j
		p = y
		q = d
		r = ae
		s = f
		t = 4
		goto a
	}
	goto K
M:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aJ = c4 + ah*12
	B = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if ah < aI-1 {
		goto aA
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aJ-12)))
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	if bB != da {
		goto aB
	}
	V = B
aC:
	dc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aM = dc
	bD = y
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = bE
	aN = bE
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eo = Fn2491(m, aN+aM, c+348)
	a = m.M
	b = m.StepsLeft
	aO = base.I32_wrap_i64(eo) + aN
	aP = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if aP&-2 == 184 {
		aN = aO
		goto aE
	}
	if aP != 22 {
		aT = aO
		aU = aP
		al = bD
		goto i
	}
	aQ = aO
	W = 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ep = Fn2491(m, aQ+aM, c+348)
	a = m.M
	b = m.StepsLeft
	aR = base.I32_wrap_i64(ep) + aQ
	ak = *(*int32)(unsafe.Add(a, uint32(c)+348))
	switch ak - 22 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	if ak != 186 {
		aS = ak
		X = W
		goto f
	}
	aT = aR
	aU = ak
	al = W
i:
	dd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aV = dd + aT
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aV
	if aU != 25 {
		aM = aV
		bD = al
		goto aD
	}
	bG = aV - 1
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bG
	de = *(*int32)(unsafe.Add(a, uint32(A)+44))
	aW = bG
	bH = al
	aX = d + de
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW - d
	F = c + 16
	aY = aW
	G = aX
	L = bH
	goto N
aA:
	ai = 0
	bw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bw == ai {
		U = ai
		goto g
	}
	if B == 0 {
		U = ai
		goto g
	}
	aj = B
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bw == c5 {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bx != 0 {
		aj = bx
		goto aJ
	}
	U = ai
g:
	by = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if by != c6 {
		goto aL
	}
	bA = B
aM:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aW = c8
	bH = U
	aX = c9
	goto aI
aK:
	U = aj
	goto g
aL:
	bz = B
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if c7 != by {
		bz = aK
		goto aN
	}
	bA = aK
	goto aM
aB:
	bC = B
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	db = *(*int32)(unsafe.Add(a, uint32(aL)))
	if db != bB {
		bC = aL
		goto aO
	}
	V = aL
	goto aC
aP:
	aT = aR
	aU = aS
	al = X
	goto i
f:
	if 0 < X {
		aQ = aR
		W = X
		goto aF
	}
	goto aP
aH:
	bF = 22
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = bF
	aS = bF
	X = W - 1
	goto f
aG:
	aS = 22
	X = W + 1
	goto f
O:
	bI = 0
	dg = m.G1
	if dg == 2 {
		goto aQ
	}
	aZ = v
	a0 = 25200869
	Y = F
	bJ = bI
aR:
	dp = m.G1
	if dp == 2 {
		goto aS
	}
	bK = bI
aT:
	dw = m.G1
	if dw == 0 {
		goto aU
	}
	a2 = bJ
aV:
	dy = m.G1
	bL = 0
	if base.B2i32(dy == bL)|base.B2i32(bK == bL) != 0 {
		goto aW
	}
	bM = Y
aX:
	dB = m.G1
	if dB == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = m.G1
	if dL == 1 {
		k = e
		l = F
		n = aY
		o = G
		u = j
		p = L
		q = d
		r = A
		s = f
		t = 5
		goto a
	}
	w = bN
	goto P
aQ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(am)))
	dm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(am)+8))
	do = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aZ = dl
	a0 = dm
	Y = dn
	bJ = do
	goto aR
aZ:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a2
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	bN = 0
	goto j
aS:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bK = dv
	goto aT
aU:
	dx = m.G0
	a1 = dx - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = Y
	a2 = a1
	goto aV
aW:
	m.StepsLeft = b - 1
	dz = Fn2365(m, aZ, a0, Y)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aZ
	}
	bM = dz
	goto aX
aY:
	m.G0 = a2 + 16
	bN = bM
	goto j
Q:
	bO = -1
	bP = 1
	m.StepsLeft = b - 1
	Fn2436(m, e, w, bO, bP, bO)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bP {
		k = e
		l = F
		n = w
		o = G
		u = j
		p = L
		q = d
		r = A
		s = f
		t = 6
		goto a
	}
	goto R
S:
	ao = e
	goto T
U:
	if ao != 0 {
		bT = ao
		bU = G
		goto ah
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = base.B2i32(dQ == 0)
	goto V
W:
	if ap != 0 {
		bS = ap
		a4 = G
		goto ac
	}
	dS = *(*int32)(unsafe.Add(a, _consts[63]))
	aq = dS
	goto X
Y:
	m.StepsLeft = b - 1
	dU = m.T0[aq].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		k = aq
		l = F
		n = w
		o = G
		u = j
		p = L
		q = d
		r = A
		s = f
		t = 7
		goto a
	}
	a3 = dU
	goto Z
aa:
	dX = 28484856
	dY = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = dY - a3
	dZ = 28484892
	d0 = *(*int32)(unsafe.Add(a, _consts[65]))
	bQ = d0 - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bQ
	bR = bQ
	goto ab
ad:
	d2 = *(*int32)(unsafe.Add(a, _consts[66]))
	ar = d2
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		k = ar
		l = F
		n = w
		o = a4
		u = j
		p = L
		q = d
		r = A
		s = f
		t = 8
		goto a
	}
	goto ag
ai:
	a5 = bT
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3567(m, a5)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		k = a5
		l = F
		n = w
		o = bU
		u = j
		p = L
		q = d
		r = A
		s = f
		t = 9
		goto a
	}
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(v)+388)) = f
	goto e
an:
	m.G0 = c + 352
	goto ao
}
func Fn3794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, b1, b2, b3, b4, b5, x, b6, b7, b8, b9, ca, cb, cc, c, N int32
	var B, a8, q, e, f, cd, ce, cf, cg, ch, ci, cj, d, ck, cl, t int32
	var cm, a9, cn, co, O, cp, ba, cq, bb, cr, cs, aa, ct, bc, bd, cu int32
	var cv, ab, cw, cx, ac, cy, cz, be, cA, H, cB, cC, cD, cE, ad, cF int32
	var cG, cH, u, cI, cJ, cK, ae, cL, cM, cN, aK, cO, cP, cQ, aL, cR int32
	var cS, cT, I, bf, bg, bh, aM, cU, cV, P, cW, cX, cY, af, cZ, bi int32
	var Q, R, c0, r, bj, c1, bk, bl, bm, c2, S, T, c3, bn, c4, c5 int32
	var c6, ag, c7, bo, ah, c8, bp, aN, c9, da, db, ai, dc, bq, aO, aP int32
	var dd, U, aQ, aR, de, br, bs, bt, p, aS, aT, df, dg, aj, dh, bu int32
	var bv, V, ak, bw, di, dj, al, dk, dl, dm, bx, am, by, bz, bA, bB int32
	var bC, bD, bE, W, dn, bF, J, an, do, dp, ao, dq, dr, ap, ds, dt int32
	var du, aU, dv, dw, bG, dx, dy, bH, bI, bJ, bK, aV, dz, dA, aq, dB int32
	var dC, ar, as, dD, dE, at, dF, dG, au, dH, dI, dJ, aW, dK, dL, bL int32
	var dM, dN, bM, bN, bO, bP, aX, dO, dP, av, dQ, dR, aw, ax, ay, az int32
	var dS, dT, dU, aA, aB, s, aC, dV, v, aY, w, aZ, dW, bQ, C, aD int32
	var dX, dY, bR, dZ, y, D, aE, d0, bS, d1, d2, d3, d4, bT, d5, d6 int32
	var d7, d8, d9, ea, eb, bU, bV, bW, ec, ed, bX, bY, a0, a1, ee, bZ int32
	var a2, b0, ef, g, h, i, j, k, l, n, eg, eh, ei, ej, ek, el int32
	var z, em, en, eo int32
	var ep, A, a3, a4, E, a5, aF, F, aG, X, Y, Z, a6, a7, G, aH int64
	var aI, K, aJ, o int64
	_, _, _, _, _, _ = cP, cS, dw, dx, dL, dM
	L = 0
	b1 = m.G1
	if b1 == 2 {
		goto h
	}
	c = l0
	N = l1
	B = l2
	a8 = L
	q = L
	A = 0
	e = L
	f = L
i:
	cd = m.G1
	if cd == 2 {
		goto j
	}
	d = L
k:
	ck = m.G1
	if ck == 0 {
		goto l
	}
	t = a8
m:
	cm = m.G1
	if t != 0 {
		goto n
	}
	a9 = 1
o:
	if a9 != 0 {
		goto p
	}
	U = N
	aQ = t
	aR = q
	a7 = A
q:
	de = m.G1
	if de == 0 {
		goto r
	}
	bs = c
s:
	bt = bs
	p = U
	aS = aQ
	aT = aR
	G = a7
t:
	df = m.G1
	if df == 0 {
		goto u
	}
	aj = bt
v:
	dh = m.G1
	if dh == 0 {
		goto w
	}
	bu = aj
	bv = aS
x:
	V = bu
	ak = bv
	bw = aT
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto z
	}
	al = bw
A:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 7) != 0 {
		goto B
	}
C:
	dm = m.G1
	if dm == 0 {
		goto D
	}
	bA = V
	bB = ak
	bC = al
E:
	bD = bA
	bE = bB
	W = bC
F:
	dn = m.G1
	if dn == 0 {
		goto G
	}
	J = bD
	an = bE
H:
	do = m.G1
	if do == 0 {
		goto I
	}
	ao = an
J:
	dq = m.G1
	if dq == 0 {
		goto K
	}
	ap = ao
L:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 8) != 0 {
		goto M
	}
	aU = ap
N:
	dv = m.G1
	if dv == 0 {
		goto O
	}
	bI = aU
	bJ = W
P:
	bK = bI
	aV = bJ
Q:
	dz = m.G1
	if dz == 0 {
		goto R
	}
	aq = bK
S:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 9) != 0 {
		goto T
	}
U:
	ar = aq
	as = aV
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	at = J
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	au = at
Z:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 10) != 0 {
		goto aa
	}
	aW = au
ab:
	dK = m.G1
	if dK == 0 {
		goto ac
	}
	bN = aW
	bO = ar
ad:
	bP = bN
	aX = bO
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	av = bP
ag:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 11) != 0 {
		goto ah
	}
ai:
	aw = av
	ax = p
	ay = aX
	az = as
	aH = G
e:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 12) != 0 {
		goto aj
	}
ak:
	dU = m.G1
	if dU == 0 {
		goto al
	}
	aA = aw
	aB = ax
	s = ay
	aC = az
	aI = aH
b:
	dV = m.G1
	if dV == 0 {
		goto am
	}
an:
	v = aA
	aY = aB
	w = s
	aZ = aC
	aJ = aI
f:
	dW = m.G1
	if dW == 0 {
		goto ao
	}
	C = aY
	aD = aZ
ap:
	dX = m.G1
	if dX == 0 {
		goto aq
	}
	y = aD
	D = e
	aE = f
ar:
	d0 = m.G1
	if aE != 0 {
		goto as
	}
	bS = 1
at:
	if bS != 0 {
		goto au
	}
av:
	d7 = m.G1
	if d7 == 0 {
		goto aw
	}
ax:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 14) != 0 {
		goto ay
	}
az:
	eb = m.G1
	if eb == 0 {
		goto aA
	}
	bX = C
	bY = y
aB:
	a0 = bX
	a1 = bY
g:
	ee = m.G1
	if ee != 0 {
		goto aC
	}
	bZ = B
aD:
	a2 = a0
	b0 = bZ
aE:
	ef = m.G1
	if ef == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 36
	b5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ep = *(*int64)(unsafe.Add(a, uint32(x)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = b6
	N = cc
	B = b7
	a8 = b8
	q = b9
	A = ep
	e = ca
	f = cb
	goto i
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = n
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 36
	m.StepsLeft = b
	return 0
j:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	d = cj
	goto k
l:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = cl
	goto m
n:
	a9 = cm
	goto o
p:
	cn = m.G1
	if cn == 0 {
		goto aG
	}
	O = N
aH:
	cp = m.G1
	if O != 0 {
		goto aI
	}
	ba = 1
aJ:
	if ba != 0 {
		goto aK
	}
	bd = O
aL:
	cu = m.G1
	if cu == 0 {
		goto aM
	}
	ab = bd
aN:
	cw = m.G1
	if cw == 0 {
		goto aO
	}
	ac = ab
aP:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto aQ
	}
	H = t
aR:
	cB = m.G1
	if cB == 0 {
		goto aS
	}
	ad = ac
	F = A
aT:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 2) != 0 {
		goto aU
	}
	u = H
aV:
	cI = m.G1
	if cI == 0 {
		goto aW
	}
	ae = ad
aX:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 3) != 0 {
		goto aY
	}
	aK = ae
aZ:
	cO = m.G1
	if cO == 0 {
		goto a0
	}
	bh = aK
	aM = u
	aG = F
a1:
	cU = m.G1
	if cU == 0 {
		goto a2
	}
	P = bh
a3:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 4) != 0 {
		goto a4
	}
	af = aM
a5:
	cZ = m.G1
	if af != 0 {
		goto a6
	}
	bi = 1
a7:
	if bi == 0 {
		aA = c
		aB = P
		s = af
		aC = q
		aI = aG
		goto b
	}
	Q = P
	R = af
	X = aG
c:
	c0 = m.G1
	if c0 == 0 {
		goto a8
	}
	r = Q
	bj = R
	Y = X
a9:
	c1 = m.G1
	if c1 == 0 {
		goto ba
	}
	S = bj
	T = q
bb:
	c3 = m.G1
	if T != 0 {
		goto bc
	}
	bn = 1
bd:
	if bn != 0 {
		goto be
	}
	ah = T
bf:
	c8 = m.G1
	if c8 == 0 {
		goto bg
	}
	aN = S
	Z = Y
bh:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 6) != 0 {
		goto bi
	}
	ai = aN
bj:
	dc = m.G1
	if ai != 0 {
		goto bk
	}
	bq = 1
bl:
	if bq == 0 {
		v = c
		aY = r
		w = ai
		aZ = ah
		aJ = Z
		goto f
	}
	aO = ai
	aP = ah
	a6 = Z
bm:
	dd = m.G1
	if dd == 0 {
		goto bn
	}
	U = r
	aQ = aO
	aR = aP
	a7 = a6
	goto q
aG:
	if N != 0 {
		r = N
		bj = t
		Y = A
		goto a9
	}
	co = *(*int32)(unsafe.Add(a, _consts[24]))
	O = co
	goto aH
aI:
	ba = cp
	goto aJ
aK:
	cq = m.G1
	bb = 0
	if base.B2i32(cq == bb)|base.B2i32(d == bb) != 0 {
		goto bo
	}
	aa = O
bp:
	ct = m.G1
	if aa != 0 {
		goto bq
	}
	bc = 1
br:
	if bc == 0 {
		Q = aa
		R = t
		X = A
		goto c
	}
	bd = aa
	goto aL
bo:
	m.StepsLeft = b - 1
	cr = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = c
		h = O
		i = t
		j = q
		o = A
		k = e
		l = f
		n = 0
		goto a
	}
	aa = cr
	goto bp
bq:
	bc = ct
	goto br
aM:
	cv = *(*int32)(unsafe.Add(a, _consts[62]))
	ab = base.B2i32(cv == 0)
	goto aN
aO:
	if ab != 0 {
		bh = ab
		aM = t
		aG = A
		goto a1
	}
	cx = *(*int32)(unsafe.Add(a, _consts[71]))
	ac = cx
	goto aP
aQ:
	m.StepsLeft = b - 1
	cz = m.T0[ac].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	be = 1
	cA = m.G1
	if cA == be {
		g = c
		h = ac
		i = t
		j = q
		o = A
		k = e
		l = f
		n = be
		goto a
	}
	H = cz
	goto aR
aS:
	cC = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(cC) <= 47 {
		goto bs
	}
bt:
	a3 = *(*int64)(unsafe.Add(a, _consts[73]))
	if a3 <= 0 {
		aF = a3
		goto d
	}
	a4 = base.I64_extend_i32_s(H)
	E = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	if a3-a4 <= E {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	aF = E
d:
	cE = *(*int32)(unsafe.Add(a, _consts[75]))
	ad = cE
	F = aF
	goto aT
bs:
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
	a5 = *(*int64)(unsafe.Add(a, _consts[76]))
	if a5 == 0 {
		aF = E
		goto d
	}
	cD = base.B2i32(E < a5-a4)
	if E < a5-a4 {
		aF = E
		goto d
	}
	Q = cD
	R = H
	X = E
	goto c
aU:
	m.StepsLeft = b - 1
	cG = m.T0[ad].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		g = c
		h = ad
		i = H
		j = q
		o = F
		k = e
		l = f
		n = 2
		goto a
	}
	u = cG
	goto aV
aW:
	cJ = base.B2i32(u == 0)
	if u == 0 {
		Q = cJ
		R = u
		X = F
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, _consts[63]))
	ae = cK
	goto aX
aY:
	m.StepsLeft = b - 1
	cM = m.T0[ae].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = c
		h = ae
		i = u
		j = q
		o = F
		k = e
		l = f
		n = 3
		goto a
	}
	aK = cM
	goto aZ
a0:
	cP = 28484856
	cQ = *(*int32)(unsafe.Add(a, _consts[64]))
	aL = cQ + aK
	*(*int32)(unsafe.Add(a, _consts[64])) = aL
	cR = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(cR) < uint32(aL) {
		goto bv
	}
bw:
	cS = 28484892
	cT = *(*int32)(unsafe.Add(a, _consts[65]))
	I = cT + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = I
	bf = *(*int32)(unsafe.Add(a, _consts[78]))
	bg = base.B2i32(uint32(I) <= uint32(bf))
	if uint32(I) <= uint32(bf) {
		aA = c
		aB = I
		s = u
		aC = bg
		aI = F
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = I
	aA = c
	aB = I
	s = u
	aC = bg
	aI = F
	goto b
bv:
	*(*int32)(unsafe.Add(a, _consts[77])) = aL
	goto bw
a2:
	cV = *(*int32)(unsafe.Add(a, _consts[75]))
	P = cV
	goto a3
a4:
	m.StepsLeft = b - 1
	cX = m.T0[P].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = c
		h = P
		i = aM
		j = q
		o = aG
		k = e
		l = f
		n = 4
		goto a
	}
	af = cX
	goto a5
a6:
	bi = cZ
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	aw = c
	ax = Q
	ay = R
	az = q
	aH = X
	goto e
ba:
	bk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bl = 0
	bm = base.B2i32(bk&7 == bl)
	if bm != bl {
		c2 = *(*int32)(unsafe.Add(a, _consts[24]))
		S = bk
		T = c2
		goto bb
	}
	v = c
	aY = r
	w = r
	aZ = bm
	aJ = Y
	goto f
bc:
	bn = c3
	goto bd
be:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 5) != 0 {
		goto bx
	}
	ag = T
by:
	c7 = m.G1
	if ag != 0 {
		goto bz
	}
	bo = 1
bA:
	if bo == 0 {
		aO = S
		aP = ag
		a6 = Y
		goto bm
	}
	ah = ag
	goto bf
bx:
	m.StepsLeft = b - 1
	c5 = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = c
		h = r
		i = S
		j = T
		o = Y
		k = e
		l = f
		n = 5
		goto a
	}
	ag = c5
	goto by
bz:
	bo = c7
	goto bA
bg:
	bp = S<<2 + 48
	aN = bp
	Z = base.I64_extend_i32_u(bp)
	goto bh
bi:
	m.StepsLeft = b - 1
	da = Fn2290(m, r, Z)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = c
		h = r
		i = aN
		j = ah
		o = Z
		k = e
		l = f
		n = 6
		goto a
	}
	ai = da
	goto bj
bk:
	bq = dc
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	bt = c
	p = r
	aS = aO
	aT = aP
	G = a6
	goto t
r:
	br = base.B2i32(U == 0)
	if U == 0 {
		aw = br
		ax = U
		ay = aQ
		az = aR
		aH = a7
		goto e
	}
	bs = br
	goto s
u:
	dg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = base.B2i32(dg <= 0)
	goto v
w:
	if aj != 0 {
		bD = aj
		bE = aS
		W = aT
		goto F
	}
	bu = p + 12
	bv = 0
	goto x
z:
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	al = dj
	goto A
B:
	m.StepsLeft = b - 1
	Fn3784(m, al)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = V
		h = p
		i = ak
		j = al
		o = G
		k = e
		l = f
		n = 7
		goto a
	}
	goto C
D:
	bx = V + 4
	am = ak + 1
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = base.B2i32(am < by)
	if am < by {
		V = bx
		ak = am
		bw = bz
		goto y
	}
	bA = bx
	bB = am
	bC = bz
	goto E
G:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = bF
	an = base.B2i32(bF == 0)
	goto H
I:
	if an != 0 {
		ar = an
		as = W
		goto V
	}
	dp = *(*int32)(unsafe.Add(a, _consts[62]))
	ao = base.B2i32(dp == 0)
	goto J
K:
	if ao != 0 {
		bK = ao
		aV = W
		goto Q
	}
	dr = *(*int32)(unsafe.Add(a, _consts[63]))
	ap = dr
	goto L
M:
	m.StepsLeft = b - 1
	dt = m.T0[ap].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = J
		h = p
		i = ap
		j = W
		o = G
		k = e
		l = f
		n = 8
		goto a
	}
	aU = dt
	goto N
O:
	dw = 28484856
	bG = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = bG - aU
	dx = 28484892
	dy = *(*int32)(unsafe.Add(a, _consts[65]))
	bH = dy - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bH
	bI = bH
	bJ = bG
	goto P
R:
	dA = *(*int32)(unsafe.Add(a, _consts[66]))
	aq = dA
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = J
		h = p
		i = aq
		j = aV
		o = G
		k = e
		l = f
		n = 9
		goto a
	}
	goto U
W:
	dE = *(*int32)(unsafe.Add(a, _consts[62]))
	at = base.B2i32(dE == 0)
	goto X
Y:
	if at != 0 {
		bP = at
		aX = ar
		goto ae
	}
	dG = *(*int32)(unsafe.Add(a, _consts[63]))
	au = dG
	goto Z
aa:
	m.StepsLeft = b - 1
	dI = m.T0[au].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = au
		h = p
		i = ar
		j = as
		o = G
		k = e
		l = f
		n = 10
		goto a
	}
	aW = dI
	goto ab
ac:
	dL = 28484856
	bL = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = bL - aW
	dM = 28484892
	dN = *(*int32)(unsafe.Add(a, _consts[65]))
	bM = dN - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bM
	bN = bM
	bO = bL
	goto ad
af:
	dP = *(*int32)(unsafe.Add(a, _consts[66]))
	av = dP
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = av
		h = p
		i = aX
		j = as
		o = G
		k = e
		l = f
		n = 11
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3784(m, B)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = aw
		h = ax
		i = ay
		j = az
		o = aH
		k = e
		l = f
		n = 12
		goto a
	}
	goto ak
al:
	m.StepsLeft = b
	return 0
am:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(s))) = K
	goto an
ao:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	C = bQ
	aD = base.B2i32(bQ <= 0)
	goto ap
aq:
	if aD != 0 {
		a0 = C
		a1 = aD
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bR = w + 8
	dZ = *(*int32)(unsafe.Add(a, uint32(bR+C<<2)))
	y = dZ
	D = bR
	aE = dY
	goto ar
as:
	bS = d0
	goto at
au:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 13) != 0 {
		goto bB
	}
bC:
	d3 = m.G1
	if d3 == 0 {
		goto bD
	}
	goto av
bB:
	m.StepsLeft = b - 1
	Fn3784(m, B)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		g = v
		h = C
		i = w
		j = y
		o = aJ
		k = D
		l = aE
		n = 13
		goto a
	}
	goto bC
bD:
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4 - bT
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d5 - bT
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = d6
	b0 = y
	goto aE
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if d8 != 0 {
		a0 = C
		a1 = y
		goto g
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3784(m, y)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = v
		h = C
		i = w
		j = y
		o = aJ
		k = D
		l = aE
		n = 14
		goto a
	}
	goto az
aA:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bV = 1
	bW = bU - bV
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bW
	ec = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(ec+bU<<2-8))) = B
	ed = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = ed - bV
	bY = bW
	goto aB
aC:
	bZ = a1
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(w+a2<<2+12))) = b0
	m.StepsLeft = b
	return w
}
func Fn3795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, db, dc, dd, de, df, e, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, v, h, aK, aL, bX, bY, ag, bZ, R, b0, B, C int32
	var z, dt, du, dv, dw, dx, dy, dz, f, dA, dB, ah, b1, b2, D, b3 int32
	var dC, aM, dD, aN, dE, b4, aO, dF, bp, S, b5, b6, b7, b8, bq, b9 int32
	var ca, cb, br, cc, cd, dG, ai, ce, cf, dH, F, aj, H, w, A, dI int32
	var cg, dJ, ch, dK, dL, aP, dM, ci, ak, dN, dO, dP, cj, dQ, c, dR int32
	var ck, bs, al, aQ, bt, dS, I, aR, bu, aS, bv, cl, dT, cm, bw, cn int32
	var co, cp, bx, aT, by, bz, dU, bA, bB, bC, bD, dV, aU, dW, aV, dX int32
	var cq, aW, dY, bE, T, cr, cs, ct, cu, bF, cv, cw, cx, bG, cy, cz int32
	var dZ, am, cA, d0, an, aX, E, aY, ao, ap, d1, cB, d2, d3, d4, aZ int32
	var d5, cC, cD, d6, cE, cF, aq, a0, ar, d7, d8, d9, as, at, au, ea int32
	var eb, ec, bH, ed, a1, cG, cH, cI, ee, ef, eg, eh, ei, ej, a2, a3 int32
	var a4, a5, a6, ek, el, em, cJ, J, bI, K, L, N, O, en, eo, a7 int32
	var ep, eq, a8, er, es, et, bJ, eu, ev, ew, ex, ey, cK, cL, cM, av int32
	var ez, eA, U, eB, eC, eD, bK, cN, V, aw, ax, ay, az, aA, aB, aC int32
	var eE, eF, a9, eG, eH, cO, eI, d, bL, W, ba, X, Y, Z, aa, ab int32
	var eJ, cP, bb, P, eK, eL, eM, aD, Q, eN, cQ, eO, eP, eQ, bc, eR int32
	var cR, cS, eS, cT, bM, eT, eU, eV, ac, eW, cU, eX, cV, cW, cX, bN int32
	var cY, eY, cZ, c0, bO, c1, ad, eZ, e0, bd, e1, e2, be, ae, e3, e4 int32
	var aE, e5, c2, e6, e7, e8, bf, e9, c3, bg, fa, fb, fc, bh, fd, c4 int32
	var bP, c5, fe, c6, c7, G, ff, bQ, bi, fg, bR, aF, fh, bj, c8, bk int32
	var aG, bl, fi, fj, fk, fl, bS, bm, bT, fm, fn, bU, fo, fp, fq, c9 int32
	var bV, fr, i, j, k, l, n, o, p, q, r, s, t, fs, ft, fu int32
	var fv, fw, fx, g, fy, fz, fA int32
	var fB, bn, x, aH, af, aI, da, bo, aJ, bW, u int64
	_, _ = ev, ex
	y = 0
	db = m.G1
	if db == 2 {
		goto o
	}
	v = l0
	h = l1
	aK = l2
	aL = l3
	bX = y
	bY = y
	ag = y
	bZ = y
	R = y
	b0 = y
	B = y
	bn = 0
	C = y
	z = y
p:
	dt = m.G1
	if dt == 2 {
		goto q
	}
	f = y
r:
	dA = m.G1
	if dA == 0 {
		goto s
	}
	F = aK
	aj = bX
	H = bY
	w = bZ
	A = b0
t:
	dI = m.G1
	if aj != 0 {
		goto u
	}
	cg = 1
v:
	if cg == 0 {
		ak = aj
		goto h
	}
	dJ = m.G1
	ch = 0
	if base.B2i32(dJ == ch)|base.B2i32(f == ch) != 0 {
		goto w
	}
	aP = aj
x:
	dM = m.G1
	if dM == 0 {
		goto y
	}
	ak = aP
h:
	dN = m.G1
	if dN != 0 {
		goto z
	}
	x = base.I64_extend_i32_s(F) + 1
A:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = ag
C:
	dR = m.G1
	if dR == 0 {
		goto D
	}
	an = F
	aX = ak
	E = H
	aY = R
	ao = B
	ap = C
E:
	d1 = m.G1
	if an != 0 {
		goto F
	}
	cB = 1
G:
	if cB != 0 {
		goto H
	}
	cD = an
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	aq = cD
	a0 = aX
	ar = aY
K:
	d7 = m.G1
	if d7 == 0 {
		goto L
	}
	as = a0
	at = ao
	au = ap
M:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	bH = aq
O:
	ed = m.G1
	if ed == 0 {
		J = bH
		bI = as
		K = ar
		L = at
		N = au
		O = z
		goto i
	}
	a1 = bH
	cG = as
	cH = at
	cI = au
P:
	ee = m.G1
	if ee == 0 {
		goto Q
	}
	a2 = cG
	a3 = ar
	a4 = cH
	a5 = cI
	a6 = z
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	cJ = a1
T:
	J = cJ
	bI = a2
	K = a3
	L = a4
	N = a5
	O = a6
i:
	en = m.G1
	if en == 0 {
		goto U
	}
	a7 = bI
V:
	ep = m.G1
	if ep == 0 {
		goto W
	}
	a8 = a7
X:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	bJ = E
Z:
	eu = m.G1
	if eu == 0 {
		goto aa
	}
	cL = a8
ab:
	cM = cL
	av = bJ
ac:
	ez = m.G1
	if ez == 0 {
		goto ad
	}
	U = cM
ae:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
ag:
	eD = m.G1
	if eD == 0 {
		goto ah
	}
	cN = J
ai:
	V = cN
	aw = U
	ax = av
	ay = c
	az = K
	aA = L
	aH = x
	aB = N
	aC = O
f:
	eE = m.G1
	if eE == 0 {
		goto aj
	}
	a9 = v
ak:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	cO = 0
	eI = m.G1
	if eI == cO {
		bV = cO
		goto j
	}
	d = a9
	bL = V
	W = aw
	ba = ax
	X = ay
	Y = az
	Z = aA
	af = aH
	aa = aB
	ab = aC
an:
	eJ = m.G1
	if eJ == 0 {
		goto ao
	}
	bb = h
	P = bL
ap:
	eK = m.G1
	if eK == 0 {
		goto aq
	}
	aD = bb
	Q = ba
ar:
	eN = m.G1
	if aD != 0 {
		goto as
	}
	cQ = 1
at:
	if cQ != 0 {
		goto au
	}
	cS = aD
av:
	eS = m.G1
	if eS == 0 {
		goto aw
	}
	bM = cS
	aI = af
ax:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 9) != 0 {
		goto ay
	}
	ac = P
az:
	eW = m.G1
	if eW == 0 {
		goto aA
	}
	cV = bM
	cW = ac
aB:
	cX = cV
	bN = cW
	cY = Q
	da = aI
aC:
	eY = m.G1
	if eY == 0 {
		goto aD
	}
	c0 = cX
aE:
	bO = c0
	c1 = bN
	ad = cY
	bo = da
aF:
	eZ = m.G1
	if eZ == 0 {
		goto aG
	}
	bd = c1
aH:
	e1 = m.G1
	if e1 == 0 {
		goto aI
	}
	be = bO
	ae = bd
aJ:
	e3 = m.G1
	if e3 == 0 {
		goto aK
	}
	aE = be
aL:
	e5 = m.G1
	if aE != 0 {
		goto aM
	}
	c2 = 1
aN:
	if c2 != 0 {
		goto aO
	}
	bg = aE
aP:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 11) != 0 {
		goto aQ
	}
	bh = ae
aR:
	fd = m.G1
	if bh != 0 {
		goto aS
	}
	c4 = 1
aT:
	if c4 == 0 {
		c7 = bg
		G = bh
		goto aU
	}
	bP = bg
	c5 = bh
aV:
	fe = m.G1
	if fe == 0 {
		goto aW
	}
	c7 = bP
	G = c5
aU:
	ff = m.G1
	if ff == 0 {
		goto aX
	}
aY:
	bQ = c7
	bi = G
aZ:
	fg = m.G1
	if fg == 0 {
		goto a0
	}
	bR = bQ
	aF = bi
a1:
	fh = m.G1
	if fh == 0 {
		goto a2
	}
	c8 = ad
a3:
	bk = bR
	aG = aF
	bl = c8
g:
	fi = m.G1
	if fi == 0 {
		goto a4
	}
	bS = bk
	bm = aG
	bT = bl
	bW = bo
k:
	fm = m.G1
	if fm == 0 {
		goto a5
	}
	bU = d
a6:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 12) != 0 {
		goto a7
	}
a8:
	fq = m.G1
	if fq != 0 {
		goto a9
	}
	c9 = 0
ba:
	bV = c9
j:
	fr = m.G1
	if fr == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 60
	df = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	di = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	do = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fB = *(*int64)(unsafe.Add(a, uint32(e)+44))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = dg
	h = ds
	aK = dh
	aL = di
	bX = dj
	bY = dk
	ag = dl
	bZ = dm
	R = dn
	b0 = do
	B = dp
	bn = fB
	C = dq
	z = dr
	goto p
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = t
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = s
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 60
	m.StepsLeft = b
	return 0
q:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	f = dz
	goto r
s:
	dB = m.G0
	ah = dB - 16
	m.G0 = ah
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = h
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if b3 < b2 {
		goto bc
	}
	cf = b3
bd:
	dH = *(*int32)(unsafe.Add(a, _consts[24]))
	F = cf
	aj = dH
	H = D
	w = ah
	A = b1
	goto t
bc:
	if D&3 == 0 {
		S = D
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dC == 0 {
		goto be
	}
	aM = D + 1
	if aM&3 == 0 {
		S = aM
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if dD == 0 {
		ai = aM
		goto c
	}
	aN = D + 2
	if aN&3 == 0 {
		S = aN
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if dE == 0 {
		ai = aN
		goto c
	}
	b4 = 3
	aO = D + b4
	if aO&b4 == 0 {
		S = aO
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if dF == 0 {
		ai = aO
		goto c
	}
	bp = D + 4
	if bp&3 != 0 {
		ai = bp
		goto c
	}
	S = bp
b:
	b5 = S - 5
	b6 = S - 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	b8 = b5 + b7
	bq = b6 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	ca = -2139062144
	if (16843008-b9|b9)&ca == ca {
		b5 = b8
		b6 = bq
		goto bf
	}
	cb = b8
	br = bq
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 1
	cd = cb + cc
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dG != 0 {
		cb = cd
		br = br + cc
		goto bg
	}
	ai = cd
c:
	ce = ai - D
bh:
	cf = ce
	goto bd
be:
	ce = 0
	goto bh
u:
	cg = dI
	goto v
w:
	m.StepsLeft = b - 1
	dK = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = v
		j = h
		k = F
		l = aj
		n = H
		o = ag
		p = R
		q = B
		u = bn
		r = C
		s = z
		t = 0
		goto a
	}
	aP = dK
	goto x
y:
	ci = base.B2i32(aP == 0)
	if aP == 0 {
		ak = ci
		goto h
	}
	V = 7
	aw = ci
	ax = H
	ay = ag
	az = R
	aA = B
	aH = bn
	aB = C
	aC = z
	goto f
z:
	x = bn
	goto A
B:
	m.StepsLeft = b - 1
	dP = Fn2287(m, x)
	a = m.M
	b = m.StepsLeft
	cj = 1
	dQ = m.G1
	if dQ == cj {
		i = v
		j = h
		k = F
		l = ak
		n = H
		o = ag
		p = R
		q = B
		u = x
		r = C
		s = z
		t = cj
		goto a
	}
	c = dP
	goto C
D:
	if c == 0 {
		goto bi
	}
	ck = 0
	bs = base.B2i32(F == ck)
	if bs == ck {
		goto bj
	}
bk:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(F+c))) = uint8(al)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aQ - 34 {
	case 0, 5:
		goto l
	case 1, 2, 3, 4:
		bA = bs
		bB = al
		bC = B
		bD = C
		goto m
	default:
	}
	switch aQ - 91 {
	case 0, 5:
		goto l
	default:
		bA = bs
		bB = al
		bC = B
		bD = C
	}
m:
	if c&3 == 0 {
		T = c
		goto d
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dV == 0 {
		goto bl
	}
	aU = c + 1
	if aU&3 == 0 {
		T = aU
		goto d
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dW == 0 {
		am = aU
		goto e
	}
	aV = c + 2
	if aV&3 == 0 {
		T = aV
		goto d
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dX == 0 {
		am = aV
		goto e
	}
	cq = 3
	aW = c + cq
	if aW&cq == 0 {
		T = aW
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dY == 0 {
		am = aW
		goto e
	}
	bE = c + 4
	if bE&3 != 0 {
		am = bE
		goto e
	}
	T = bE
d:
	cr = T - 5
	cs = T - 4
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 4
	cu = cr + ct
	bF = cs + ct
	cv = *(*int32)(unsafe.Add(a, uint32(bF)))
	cw = -2139062144
	if (16843008-cv|cv)&cw == cw {
		cr = cu
		cs = bF
		goto bm
	}
	cx = cu
	bG = bF
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = 1
	cz = cx + cy
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dZ != 0 {
		cx = cz
		bG = bG + cy
		goto bn
	}
	am = cz
e:
	cA = am - c
bo:
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+76))
	an = d0
	aX = bA
	E = cA
	aY = bB
	ao = bC
	ap = bD
	goto E
bi:
	V = 7
	aw = ak
	ax = H
	ay = c
	az = R
	aA = B
	aH = x
	aB = C
	aC = z
	goto f
bj:
	base.MemoryCopy(m, c, H, F)
	goto bk
l:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dS = base.B2i32(bt == 0)
	if bt == 0 {
		bx = dS
		aT = al
		by = B
		bz = C
		goto n
	}
	if aQ == 91 {
		goto bp
	}
	I = aQ
bq:
	aR = bt
	bu = 1
	aS = al
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + 1
	cl = base.B2i32(aR&255 == I)
	if aR&255 == I {
		goto bs
	}
	cm = aR
	bw = bv
bt:
	cn = c + aS
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(cm)
	co = aS + 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bw+c))))
	if cp != 0 {
		aR = cp
		bu = bw
		aS = co
		goto br
	}
	bx = cn
	aT = co
	by = I
	bz = cl
n:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aT))) = uint8(dU)
	bA = bx
	bB = aT
	bC = by
	bD = bz
	goto m
bp:
	I = 93
	goto bq
bs:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bv+c))))
	if I != dT {
		bx = bv
		aT = aS
		by = I
		bz = cl
		goto n
	}
	cm = I
	bw = bu + 2
	goto bt
bl:
	cA = 0
	goto bo
F:
	cB = d1
	goto G
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto bu
	}
	aZ = an
bv:
	d5 = m.G1
	if aZ != 0 {
		goto bw
	}
	cC = 1
bx:
	if cC == 0 {
		J = aZ
		bI = aX
		K = aY
		L = ao
		N = ap
		O = z
		goto i
	}
	cD = aZ
	goto I
bu:
	m.StepsLeft = b - 1
	d3 = Fn3742(m, A)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		i = v
		j = h
		k = an
		l = aX
		n = E
		o = c
		p = aY
		q = ao
		u = x
		r = ap
		s = z
		t = 2
		goto a
	}
	aZ = d3
	goto bv
bw:
	cC = d5
	goto bx
J:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if aL != 0 {
		goto by
	}
	cF = 1
bz:
	aq = cF
	a0 = base.B2i32(cE == 0)
	ar = cE
	goto K
by:
	cF = 3
	goto bz
L:
	if a0 != 0 {
		a1 = aq
		cG = a0
		cH = ao
		cI = ap
		goto P
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+76))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = d9
	at = w + 4
	au = d8
	goto M
N:
	m.StepsLeft = b - 1
	eb = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, au, at, aq, c, E, 1585)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		i = v
		j = h
		k = aq
		l = as
		n = E
		o = c
		p = ar
		q = at
		u = x
		r = au
		s = z
		t = 3
		goto a
	}
	bH = eb
	goto O
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(A)+76))
	eg = *(*int32)(unsafe.Add(a, uint32(A)+100))
	eh = *(*int32)(unsafe.Add(a, uint32(A)+104))
	ei = *(*int32)(unsafe.Add(a, uint32(A)+80))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	a2 = ej
	a3 = w + 4
	a4 = eh
	a5 = eg
	a6 = ef
	goto R
S:
	m.StepsLeft = b - 1
	el = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, a6, a3, a1, c, E, a5, a4, 1585)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		i = v
		j = h
		k = a1
		l = a2
		n = E
		o = c
		p = a3
		q = a4
		u = x
		r = a5
		s = a6
		t = 4
		goto a
	}
	cJ = el
	goto T
U:
	eo = *(*int32)(unsafe.Add(a, _consts[62]))
	a7 = base.B2i32(eo == 0)
	goto V
W:
	if a7 != 0 {
		cM = a7
		av = E
		goto ac
	}
	eq = *(*int32)(unsafe.Add(a, _consts[63]))
	a8 = eq
	goto X
Y:
	m.StepsLeft = b - 1
	es = m.T0[a8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = v
		j = h
		k = J
		l = a8
		n = E
		o = c
		p = K
		q = L
		u = x
		r = N
		s = O
		t = 5
		goto a
	}
	bJ = es
	goto Z
aa:
	ev = 28484856
	ew = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ew - bJ
	ex = 28484892
	ey = *(*int32)(unsafe.Add(a, _consts[65]))
	cK = ey - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = cK
	cL = cK
	goto ab
ad:
	eA = *(*int32)(unsafe.Add(a, _consts[66]))
	U = eA
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = v
		j = h
		k = J
		l = U
		n = av
		o = c
		p = K
		q = L
		u = x
		r = N
		s = O
		t = 6
		goto a
	}
	goto ag
ah:
	if J != 0 {
		V = J
		aw = U
		ax = av
		ay = c
		az = K
		aA = L
		aH = x
		aB = N
		aC = O
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bK == 0 {
		d = v
		bL = bK
		W = U
		ba = av
		X = c
		Y = K
		Z = L
		af = x
		aa = N
		ab = O
		goto an
	}
	cN = bK
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a9 = eF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3784(m, a9)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		i = a9
		j = h
		k = V
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		u = aH
		r = aB
		s = aC
		t = 7
		goto a
	}
	goto am
ao:
	if h != 0 {
		bO = h
		c1 = bL
		ad = ba
		bo = af
		goto aF
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cP & 7
	P = cP
	goto ap
aq:
	if bb != 0 {
		cX = bb
		bN = P
		cY = ba
		da = af
		goto aC
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eM = *(*int32)(unsafe.Add(a, _consts[24]))
	aD = eM
	Q = eL
	goto ar
as:
	cQ = eN
	goto at
au:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 8) != 0 {
		goto bA
	}
	bc = aD
bB:
	eR = m.G1
	if bc != 0 {
		goto bC
	}
	cR = 1
bD:
	if cR == 0 {
		bS = bc
		bm = P
		bT = Q
		bW = af
		goto k
	}
	cS = bc
	goto av
bA:
	m.StepsLeft = b - 1
	eP = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = d
		j = aD
		k = P
		l = W
		n = Q
		o = X
		p = Y
		q = Z
		u = af
		r = aa
		s = ab
		t = 8
		goto a
	}
	bc = eP
	goto bB
bC:
	cR = eR
	goto bD
aw:
	cT = P<<2 + 32
	bM = cT
	aI = base.I64_extend_i32_u(cT)
	goto ax
ay:
	m.StepsLeft = b - 1
	eU = Fn2290(m, Q, aI)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = d
		j = bM
		k = P
		l = W
		n = Q
		o = X
		p = Y
		q = Z
		u = aI
		r = aa
		s = ab
		t = 9
		goto a
	}
	ac = eU
	goto az
aA:
	cU = base.B2i32(ac == 0)
	if ac == 0 {
		bS = cU
		bm = ac
		bT = Q
		bW = aI
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cV = cU
	cW = eX
	goto aB
aD:
	cZ = bN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	c0 = cZ
	goto aE
aG:
	e0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bd = e0
	goto aH
aI:
	if bd != 0 {
		bR = bO
		aF = bd
		goto a1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = e2
	ae = 0
	goto aJ
aK:
	if be != 0 {
		bQ = be
		bi = ae
		goto aZ
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[24]))
	aE = e4
	goto aL
aM:
	c2 = e5
	goto aN
aO:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 10) != 0 {
		goto bE
	}
	bf = aE
bF:
	e9 = m.G1
	if bf != 0 {
		goto bG
	}
	c3 = 1
bH:
	if c3 == 0 {
		bP = bf
		c5 = ae
		goto aV
	}
	bg = bf
	goto aP
bE:
	m.StepsLeft = b - 1
	e7 = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		i = d
		j = aE
		k = ae
		l = W
		n = ad
		o = X
		p = Y
		q = Z
		u = bo
		r = aa
		s = ab
		t = 10
		goto a
	}
	bf = e7
	goto bF
bG:
	c3 = e9
	goto bH
aQ:
	m.StepsLeft = b - 1
	fb = Fn2287(m, 44)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		i = d
		j = bg
		k = ae
		l = W
		n = ad
		o = X
		p = Y
		q = Z
		u = bo
		r = aa
		s = ab
		t = 11
		goto a
	}
	bh = fb
	goto aR
aS:
	c4 = fd
	goto aT
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c6
	bk = bP
	aG = c6
	bl = ad
	goto g
aX:
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 0
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G))) = aJ
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bi
	bk = bQ
	aG = bi
	bl = ad
	goto g
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if bj == 0 {
		bk = bR
		aG = aF
		bl = bj
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(aF+bj*24-4))) = uint8(aL)
	c8 = bj
	goto a3
a4:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fj+fk<<2-4))) = aG
	fl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = fl
	goto j
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	fn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bU = fn
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3784(m, bU)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = bU
		j = bS
		k = bm
		l = W
		n = bT
		o = X
		p = Y
		q = Z
		u = bW
		r = aa
		s = ab
		t = 12
		goto a
	}
	goto a8
a9:
	c9 = bm
	goto ba
bb:
	m.G0 = w + 16
	m.StepsLeft = b
	return bV
}
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ed, ee, ef, eg, eh, f, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, h, a0, ce, D, a1, a2, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, ez, eA, eB, eC, eD, eE, eF int32
	var J, eG, cq, cr, cs, ct, cu, cv, cw, s, cx, cy, aq, S, cz, ar int32
	var cA, a3, cB, a4, cC, cD, cE, cF, eH, v, a5, as, at, au, cG, cH int32
	var a6, av, cI, cJ, cK, cL, K, a7, a8, cM, cN, cO, p, aw, a9, cP int32
	var cQ, cR, T, ba, bb, cS, cT, bc, ax, eI, ay, bd, be, bf, cU, cV int32
	var cW, cX, cY, L, eJ, cZ, eK, bg, bh, c0, bi, az, eL, bj, bk, bl int32
	var eM, c1, bm, c2, c3, c4, c5, c6, c7, c8, c9, da, db, aA, e, aB int32
	var c, w, n, E, l, j, q, eN, dc, dd, bn, de, bo, aC, aD, eO int32
	var bp, bq, br, bs, eP, df, dg, eQ, r, dh, bt, di, bu, aE, aF, eR int32
	var U, bv, bw, eS, dj, eT, dk, dl, aG, i, eU, dm, dn, eV, do, dp int32
	var eW, dq, eX, bx, by, eY, eZ, dr, e0, e1, ds, dt, du, V, W, N int32
	var x, aH, O, o, e2, aI, e3, e4, X, e5, dv, e6, dw, e7, e8, aJ int32
	var e9, fa, aK, fb, fc, dx, fd, t, fe, dy, dz, aL, P, aM, ff, fg int32
	var aN, fh, fi, aO, fj, fk, fl, bz, fm, fn, dA, fo, fp, dB, dC, dD int32
	var dE, bA, fq, fr, aP, fs, ft, dF, dG, fu, bB, dH, dI, dJ, dK, y int32
	var dL, dM, bC, z, A, B, fv, u, Y, aQ, dN, aR, bD, dO, dP, dQ int32
	var dR, dS, bE, Q, bF, dT, dU, dV, F, d, bG, dW, dX, dY, Z, bH int32
	var bI, dZ, d0, bJ, aS, fw, aT, bK, bL, bM, d1, d2, d3, d4, d5, R int32
	var fx, d6, fy, bN, bO, d7, bP, aU, fz, bQ, bR, bS, fA, fB, bT, bU int32
	var fC, d8, fD, bV, bW, bX, bY, bZ, b0, b1, b2, fE, d9, aV, aa, b3 int32
	var aW, G, ab, ac, ad, fF, aX, aY, fG, fH, fI, H, fJ, fK, ea, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, fL, aZ, fM, ae, af, ag, ah, ai, aj int32
	var ak, al, am, fN, fO, fP, fQ, fR, fS, g, fT, fU, fV int32
	var fW, eb, ec, an, I, C, cc, ao, cd, ap int64
	_, _, _, _, _, _, _, _, _ = eI, eL, eO, eR, fn, fo, fw, fz, fB
	k = 0
	ed = m.G1
	if ed == 2 {
		goto s
	}
	h = l0
	a0 = l1
	ce = l2
	D = l3
	a1 = l4
	a2 = l5
	cf = k
	cg = k
	ch = k
	ci = k
	cj = k
	ck = k
	cl = k
	cm = k
	cn = k
	co = k
	cp = k
	eb = 0
t:
	ez = m.G1
	if ez == 2 {
		goto u
	}
	J = k
v:
	eG = m.G1
	if eG == 0 {
		goto w
	}
	cu = ce
	cv = a1
	cw = ci
	s = ck
	cx = cl
	cy = cm
	aq = cn
	S = co
x:
	cz = cu
	ar = cv
	cA = cf
	a3 = cg
	cB = ch
	a4 = cw
	cC = cj
	cD = cx
	cE = cy
	cF = cp
	ec = eb
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = m.G1
	if eH == 0 {
		goto z
	}
	c6 = cz
	c7 = ar
	c8 = cA
	c9 = a3
	da = cB
	db = cC
	aA = cF
A:
	e = c6
	aB = c7
	c = c8
	w = c9
	n = da
	E = a4
	l = db
	j = cD
	q = cE
	an = ec
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto B
	}
	x = e
	aH = aB
	O = c
	o = w
C:
	e2 = m.G1
	if e2 == 0 {
		goto D
	}
	aI = aH
E:
	e3 = m.G1
	if e3 == 0 {
		goto F
	}
	X = aI
	I = an
G:
	e5 = m.G1
	if X != 0 {
		goto H
	}
	dv = 1
I:
	if dv == 0 {
		aK = X
		goto h
	}
	e6 = m.G1
	dw = 0
	if base.B2i32(e6 == dw)|base.B2i32(J == dw) != 0 {
		goto J
	}
	aJ = X
K:
	e9 = m.G1
	if e9 == 0 {
		goto L
	}
	aK = aJ
h:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(J == 1) != 0 {
		goto M
	}
	t = E
N:
	fe = m.G1
	if fe == 0 {
		goto O
	}
	aL = x
	P = aK
	aM = O
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	aN = aM
R:
	fh = m.G1
	if fh == 0 {
		goto S
	}
	aO = aN
T:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(J == 2) != 0 {
		goto U
	}
	bz = aO
V:
	fm = m.G1
	if fm == 0 {
		goto W
	}
	dC = bz
	dD = n
X:
	dE = dC
	bA = dD
Y:
	fq = m.G1
	if fq == 0 {
		goto Z
	}
	aP = dE
aa:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(J == 3) != 0 {
		goto ab
	}
ac:
	dF = aP
	dG = bA
ad:
	fu = m.G1
	if fu == 0 {
		goto ae
	}
	dI = P
	dJ = j
	dK = q
af:
	y = aL
	dL = dI
	dM = dF
	bC = dG
	z = t
	A = dJ
	B = dK
	C = I
ag:
	fv = m.G1
	if fv == 0 {
		goto ah
	}
	bV = y
	bW = dL
	bX = dM
	bY = bC
	bZ = z
	b0 = l
	b1 = A
	b2 = B
	cc = C
i:
	fE = m.G1
	if fE != 0 {
		goto ai
	}
	d9 = o
aj:
	aV = bV
	aa = d9
	b3 = bX
	aW = bY
	G = bZ
	ab = b0
	ac = b1
	ad = b2
	ao = cc
j:
	fF = m.G1
	if fF == 0 {
		goto ak
	}
	aX = aV
	aY = b3
al:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(J == 4) != 0 {
		goto am
	}
	H = aY
an:
	fJ = m.G1
	if fJ == 0 {
		goto ao
	}
	b4 = aX
	b5 = aa
	b6 = H
	b7 = o
	b8 = G
	b9 = ab
	ca = ac
	cb = ad
	cd = ao
k:
	fL = m.G1
	if fL == 0 {
		goto ap
	}
	aZ = S
e:
	fM = m.G1
	if fM == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 76
	eh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+12))
	el = *(*int32)(unsafe.Add(a, uint32(f)+16))
	em = *(*int32)(unsafe.Add(a, uint32(f)+20))
	en = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	er = *(*int32)(unsafe.Add(a, uint32(f)+40))
	es = *(*int32)(unsafe.Add(a, uint32(f)+44))
	et = *(*int32)(unsafe.Add(a, uint32(f)+48))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fW = *(*int64)(unsafe.Add(a, uint32(f)+68))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = ei
	a0 = ey
	ce = ej
	D = ek
	a1 = el
	a2 = em
	cf = en
	cg = eo
	ch = ep
	ci = eq
	cj = er
	ck = es
	cl = et
	cm = eu
	cn = ev
	co = ew
	cp = ex
	eb = fW
	goto t
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = am
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = ap
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 76
	m.StepsLeft = b
	return 0
u:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	J = eF
	goto v
w:
	cq = D + a1
	cr = *(*int32)(unsafe.Add(a, uint32(h)+128))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+132))
	ct = cr + cs
	cu = ct
	cv = D
	cw = cr
	s = cq
	cx = cs
	cy = ct - 6
	aq = cq - 1
	S = 0
	goto x
z:
	if uint32(s) <= uint32(ar) {
		aZ = S
		goto e
	}
	v = ar
	a5 = a3
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	at = as & 255
	if as < 0 {
		goto as
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(h+at))))
	if eM != 0 {
		goto at
	}
	c1 = a5
	bm = v + 1
au:
	if uint32(bm) < uint32(s) {
		v = bm
		a5 = c1
		goto ar
	}
	aZ = S
	goto e
l:
	c6 = a4
	c7 = v
	c8 = c2
	c9 = c3
	da = c5
	db = as
	aA = c4
	goto A
at:
	c2 = at
	c3 = a5
	c4 = v - D
	c5 = 1
	goto l
av:
	c2 = p
	c3 = aw
	c4 = v - D
	c5 = 0
	goto l
as:
	au = v + 1
	if 4294967232 <= uint32(as) {
		goto aw
	}
	p = at
	aw = au
ax:
	a9 = 0
	if 1048575 < uint32(p) {
		L = a9
		goto b
	}
	cP = int32(uint32(p)>>15) & 131070
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP)+uint32(_consts[79]))))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cP)+uint32(_consts[80]))))
	if uint32(cQ) <= uint32(cR) {
		L = a9
		goto b
	}
	T = p & 65535
	ba = cQ
	bb = cR
	cS = -1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = ba + bb
	bc = int32(uint32(cT) >> 1)
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(cT&-2)+uint32(_consts[81]))))
	eI = base.B2i32(uint32(T) < uint32(ax))
	if uint32(T) < uint32(ax) {
		goto az
	}
	ay = bc
aA:
	if uint32(T) < uint32(ax) {
		goto aB
	}
	bd = ba
aC:
	if uint32(T) < uint32(ax) {
		goto aD
	}
	be = bc + 1
aE:
	if be < bd {
		ba = bd
		bb = be
		cS = ay
		goto ay
	}
	bf = 0
	if ay < bf {
		L = bf
		goto b
	}
	cU = ay << 1
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+uint32(_consts[82]))))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+uint32(_consts[81]))))
	if uint32(int32(uint32(cV)>>5)+cW) <= uint32(T) {
		L = bf
		goto b
	}
	cX = cV & 31
	if cX != 30 {
		L = cX
		goto b
	}
	if (p-cW)&1 != 0 {
		goto aF
	}
	cY = 9
aG:
	L = cY
b:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+(h+148)))))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+140))
	if cZ <= 0 {
		bl = a9
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+144))
	bg = cZ - 1
	bh = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = 1
	bi = int32(uint32(bg+bh) >> (uint(c0) % 32))
	az = *(*int32)(unsafe.Add(a, uint32(eK+bi<<2)))
	if p == az {
		bl = c0
		goto m
	}
	eL = base.B2i32(az < p)
	if az < p {
		goto aI
	}
	bj = bi - 1
aJ:
	if az < p {
		goto aK
	}
	bk = bh
aL:
	if bk <= bj {
		bg = bj
		bh = bk
		goto aH
	}
	bl = 0
m:
	if eJ^bl != 0 {
		goto av
	}
	c1 = aw
	bm = aw
	goto au
aw:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[83]))))
	if uint32(s) <= uint32(au) {
		K = cG
		a7 = au
		goto n
	}
	cH = aq - v
	a6 = cG
	av = au
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cI&192 != 128 {
		K = a6
		a7 = av
		goto n
	}
	cJ = cI&63 | a6<<6
	cK = 1
	cL = cH - cK
	if cL != 0 {
		cH = cL
		a6 = cJ
		av = av + cK
		goto aM
	}
	K = cJ
	a7 = s
n:
	a8 = 65533
	if K&-2048 == 55296 {
		goto aN
	}
	cM = K
aO:
	if uint32(K) < 128 {
		goto aP
	}
	cN = cM
aQ:
	if K&-2 == 65534 {
		goto aR
	}
	cO = cN
aS:
	p = cO
	aw = a7
	goto ax
aN:
	cM = a8
	goto aO
aP:
	cN = a8
	goto aQ
aR:
	cO = a8
	goto aS
az:
	ay = cS
	goto aA
aB:
	bd = bc
	goto aC
aD:
	be = bb
	goto aE
aF:
	cY = 5
	goto aG
aI:
	bj = bg
	goto aJ
aK:
	bk = bi + 1
	goto aL
B:
	if n == 0 {
		goto aT
	}
	e1 = base.B2i32(uint32((l-65)&255) < 26)
	if uint32((l-65)&255) < 26 {
		goto aU
	}
	ds = l
aV:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ds)
	dt = e1
	du = aB + 1
aW:
	V = e + 1
	W = dt
	N = du
d:
	x = V
	aH = base.B2i32(uint32(s) <= uint32(N))
	O = W
	o = N
	goto C
aT:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+136))
	if c <= 127 {
		goto aX
	}
	if uint32(c) <= 65535 {
		goto aY
	}
	dk = 40
	if uint32(c-66560) < uint32(dk) {
		goto aZ
	}
	dl = c
a0:
	aG = dl
f:
	i = aG
o:
	eU = base.B2i32(i == 0)
	if i == 0 {
		V = e
		W = eU
		N = w
		goto d
	}
	dm = base.B2i32(127 < uint32(i))
	if dm == 0 {
		goto a1
	}
	if uint32(i) <= 2047 {
		goto a2
	}
	if uint32(i) <= 65535 {
		goto a3
	}
	bx = 63
	by = 128
	eY = i&bx | by
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(eY)
	eZ = int32(uint32(i)>>6)&bx | by
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(eZ)
	dr = int32(uint32(i)>>12)&bx | by
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(dr)
	e0 = int32(uint32(i)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(e0)
	V = e + 4
	W = dr
	N = w
	goto d
aX:
	if uint32(c-65) < 26 {
		goto a4
	}
	dd = c
a5:
	i = dd
	goto o
a4:
	dd = c | 32
	goto a5
aY:
	bn = 0
	de = -1
	bo = 162
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(uint32(bn+bo) >> 1)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[84]))))
	eO = base.B2i32(uint32(c) < uint32(aD))
	if uint32(c) < uint32(aD) {
		goto a7
	}
	bp = aC
a8:
	if uint32(c) < uint32(aD) {
		goto a9
	}
	bq = bo
ba:
	if uint32(c) < uint32(aD) {
		goto bb
	}
	br = aC + 1
bc:
	if br <= bq {
		bn = br
		de = bp
		bo = bq
		goto a6
	}
	bs = bp << 2
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[85]))))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+uint32(_consts[84]))))
	if uint32(eP+df) <= uint32(c) {
		r = c
		goto p
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[86]))))
	if dg&(c^df)&1 != 0 {
		r = c
		goto p
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(dg&254)+uint32(_consts[87]))))
	r = (eQ + c) & 65535
p:
	if dc == 0 {
		aG = r
		goto f
	}
	dh = 0
	bt = 125
	di = dh
	bu = dh
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = base.I32_div_s(bt+bu, int32(2))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[88]))))
	eR = base.B2i32(uint32(r<<3|7) < uint32(aF))
	if uint32(r<<3|7) < uint32(aF) {
		goto be
	}
	U = aE
bf:
	if uint32(r<<3|7) < uint32(aF) {
		goto bg
	}
	bv = bt
bh:
	if uint32(r<<3|7) < uint32(aF) {
		goto bi
	}
	bw = aE + 1
bj:
	if bw <= bv {
		bt = bv
		di = U
		bu = bw
		goto bd
	}
	if dc != 2 {
		goto bk
	}
bl:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[88]))))
	if uint32(int32(uint32(dj)>>3)+dj&7) < uint32(r) {
		aG = r
		goto f
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[89]))))
	i = eT & 127
	goto o
a7:
	bp = de
	goto a8
a9:
	bq = aC - 1
	goto ba
bb:
	br = bn
	goto bc
be:
	U = di
	goto bf
bg:
	bv = aE - 1
	goto bh
bi:
	bw = bu
	goto bj
bk:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(U)+uint32(_consts[89]))))
	if eS < 0 {
		aG = r
		goto f
	}
	goto bl
aZ:
	dl = c + dk
	goto a0
a1:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
	dt = dm
	du = w
	goto aW
a2:
	dn = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(dn)
	eV = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eV)
	V = e + 2
	W = dn
	N = w
	goto d
a3:
	do = 63
	dp = 128
	eW = i&do | dp
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(eW)
	dq = int32(uint32(i)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dq)
	eX = int32(uint32(i)>>6)&do | dp
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(eX)
	V = e + 3
	W = dq
	N = w
	goto d
aU:
	ds = l + 32
	goto aV
D:
	if aH != 0 {
		bV = x
		bW = aH
		bX = O
		bY = n
		bZ = E
		b0 = l
		b1 = j
		b2 = q
		cc = an
		goto i
	}
	aI = base.B2i32(uint32(x) <= uint32(q))
	goto E
F:
	if aI != 0 {
		y = x
		dL = aI
		dM = O
		bC = n
		z = E
		A = j
		B = q
		C = an
		goto ag
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[24]))
	X = e4
	I = base.I64_extend_i32_s(j) << 1
	goto G
H:
	dv = e5
	goto I
J:
	m.StepsLeft = b - 1
	e7 = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		ae = x
		af = X
		ag = O
		ah = n
		ai = E
		aj = l
		ak = j
		al = q
		ap = I
		am = 0
		goto a
	}
	aJ = e7
	goto K
L:
	fa = base.B2i32(aJ == 0)
	if aJ == 0 {
		aK = fa
		goto h
	}
	m.StepsLeft = b
	return 7
M:
	m.StepsLeft = b - 1
	fc = Fn2287(m, I)
	a = m.M
	b = m.StepsLeft
	dx = 1
	fd = m.G1
	if fd == dx {
		ae = x
		af = aK
		ag = O
		ah = n
		ai = E
		aj = l
		ak = j
		al = q
		ap = I
		am = dx
		goto a
	}
	t = fc
	goto N
O:
	if t == 0 {
		goto bm
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if j != 0 {
		goto bn
	}
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+128))
	aL = t + (x - dy)
	P = dz
	aM = base.B2i32(dz == 0)
	goto P
bm:
	m.StepsLeft = b
	return 7
bn:
	base.MemoryCopy(m, t, dy, j)
	goto bo
Q:
	if aM != 0 {
		dF = aM
		dG = n
		goto ad
	}
	fg = *(*int32)(unsafe.Add(a, _consts[62]))
	aN = base.B2i32(fg == 0)
	goto R
S:
	if aN != 0 {
		dE = aN
		bA = n
		goto Y
	}
	fi = *(*int32)(unsafe.Add(a, _consts[63]))
	aO = fi
	goto T
U:
	m.StepsLeft = b - 1
	fk = m.T0[aO].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		ae = aL
		af = P
		ag = aO
		ah = n
		ai = t
		aj = l
		ak = j
		al = q
		ap = I
		am = 2
		goto a
	}
	bz = fk
	goto V
W:
	fn = 28484856
	dA = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = dA - bz
	fo = 28484892
	fp = *(*int32)(unsafe.Add(a, _consts[65]))
	dB = fp - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = dB
	dC = dB
	dD = dA
	goto X
Z:
	fr = *(*int32)(unsafe.Add(a, _consts[66]))
	aP = fr
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		ae = aL
		af = P
		ag = aP
		ah = bA
		ai = t
		aj = l
		ak = j
		al = q
		ap = I
		am = 3
		goto a
	}
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = t
	bB = j << 1
	*(*int32)(unsafe.Add(a, uint32(h)+132)) = bB
	dH = t + bB
	dI = dH
	dJ = bB
	dK = dH - 6
	goto af
ah:
	u = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	Y = u & 255
	if u < 0 {
		goto bp
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+Y))))
	fD = base.B2i32(d8 == 0)
	if d8 == 0 {
		bV = y
		bW = fD
		bX = Y
		bY = bC
		bZ = z
		b0 = u
		b1 = A
		b2 = B
		cc = C
		goto i
	}
	e = y
	aB = o
	c = Y
	w = o
	n = 1
	E = z
	l = u
	j = A
	q = B
	an = C
	goto g
bp:
	aQ = o + 1
	if 4294967232 <= uint32(u) {
		goto bq
	}
	F = aQ
	d = Y
br:
	bG = 0
	if 1048575 < uint32(d) {
		R = bG
		goto c
	}
	dW = int32(uint32(d)>>15) & 131070
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW)+uint32(_consts[79]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(dW)+uint32(_consts[80]))))
	if uint32(dX) <= uint32(dY) {
		R = bG
		goto c
	}
	Z = d & 65535
	bH = dX
	bI = dY
	dZ = -1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = bH + bI
	bJ = int32(uint32(d0) >> 1)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d0&-2)+uint32(_consts[81]))))
	fw = base.B2i32(uint32(Z) < uint32(aS))
	if uint32(Z) < uint32(aS) {
		goto bt
	}
	aT = bJ
bu:
	if uint32(Z) < uint32(aS) {
		goto bv
	}
	bK = bH
bw:
	if uint32(Z) < uint32(aS) {
		goto bx
	}
	bL = bJ + 1
by:
	if bL < bK {
		bH = bK
		bI = bL
		dZ = aT
		goto bs
	}
	bM = 0
	if aT < bM {
		R = bM
		goto c
	}
	d1 = aT << 1
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+uint32(_consts[82]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+uint32(_consts[81]))))
	if uint32(int32(uint32(d2)>>5)+d3) <= uint32(Z) {
		R = bM
		goto c
	}
	d4 = d2 & 31
	if d4 != 30 {
		R = d4
		goto c
	}
	if (d-d3)&1 != 0 {
		goto bz
	}
	d5 = 9
bA:
	R = d5
c:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(R+(h+148)))))
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+140))
	if d6 <= 0 {
		bS = bG
		goto q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(h)+144))
	bN = d6 - 1
	bO = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = 1
	bP = int32(uint32(bN+bO) >> (uint(d7) % 32))
	aU = *(*int32)(unsafe.Add(a, uint32(fy+bP<<2)))
	if d == aU {
		bS = d7
		goto q
	}
	fz = base.B2i32(aU < d)
	if aU < d {
		goto bC
	}
	bQ = bP - 1
bD:
	if aU < d {
		goto bE
	}
	bR = bO
bF:
	if bR <= bQ {
		bN = bQ
		bO = bR
		goto bB
	}
	bS = 0
q:
	if fx^bS != 0 {
		goto bG
	}
	fA = base.B2i32(uint32(d-818) < 4294967246)
	if uint32(d-818) < 4294967246 {
		aV = y
		aa = F
		b3 = d
		aW = fA
		G = z
		ab = u
		ac = A
		ad = B
		ao = C
		goto j
	}
	fB = base.B2i32(uint32(d) < 800)
	if uint32(d) < 800 {
		goto bH
	}
	bT = 221688
bI:
	if uint32(d) < 800 {
		goto bJ
	}
	bU = -800
bK:
	fC = base.B2i32(int32(uint32(bT)>>(uint(bU+d)%32))&1 == 0)
	if int32(uint32(bT)>>(uint(bU+d)%32))&1 == 0 {
		aV = y
		aa = F
		b3 = d
		aW = fC
		G = z
		ab = u
		ac = A
		ad = B
		ao = C
		goto j
	}
	b4 = y
	b5 = F
	b6 = d
	b7 = F
	b8 = z
	b9 = u
	ca = A
	cb = B
	cd = C
	goto k
bq:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[83]))))
	if uint32(s) <= uint32(aQ) {
		bE = aQ
		Q = dN
		goto r
	}
	aR = aQ
	bD = dN
	dO = aq - o
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dP&192 != 128 {
		bE = aR
		Q = bD
		goto r
	}
	dQ = dP&63 | bD<<6
	dR = 1
	dS = dO - dR
	if dS != 0 {
		aR = aR + dR
		bD = dQ
		dO = dS
		goto bL
	}
	bE = s
	Q = dQ
r:
	bF = 65533
	if Q&-2048 == 55296 {
		goto bM
	}
	dT = Q
bN:
	if uint32(Q) < 128 {
		goto bO
	}
	dU = dT
bP:
	if Q&-2 == 65534 {
		goto bQ
	}
	dV = dU
bR:
	F = bE
	d = dV
	goto br
bM:
	dT = bF
	goto bN
bO:
	dU = bF
	goto bP
bQ:
	dV = bF
	goto bR
bt:
	aT = dZ
	goto bu
bv:
	bK = bJ
	goto bw
bx:
	bL = bI
	goto by
bz:
	d5 = 5
	goto bA
bC:
	bQ = bN
	goto bD
bE:
	bR = bP + 1
	goto bF
bG:
	b4 = y
	b5 = F
	b6 = d
	b7 = F
	b8 = z
	b9 = u
	ca = A
	cb = B
	cd = C
	goto k
bH:
	bT = 134389727
	goto bI
bJ:
	bU = -768
	goto bK
ai:
	d9 = bW
	goto aj
ak:
	aX = aV - G
	aY = o - D
	goto al
am:
	m.StepsLeft = b - 1
	fH = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a0, 0, G, aX, aA, aY)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		ae = aX
		af = aa
		ag = aY
		ah = aW
		ai = G
		aj = ab
		ak = ac
		al = ad
		ap = ao
		am = 4
		goto a
	}
	H = fH
	goto an
ao:
	fK = base.B2i32(H == 0)
	if H == 0 {
		cz = fK
		ar = aa
		cA = H
		a3 = o
		cB = aW
		a4 = G
		cC = ab
		cD = ac
		cE = ad
		cF = aA
		ec = ao
		goto y
	}
	if H != 101 {
		goto bS
	}
	ea = 0
bT:
	aZ = ea
	goto e
bS:
	ea = H
	goto bT
ap:
	e = b4
	aB = b5
	c = b6
	w = b7
	n = 0
	E = b8
	l = b9
	j = ca
	q = cb
	an = cd
	goto g
aq:
	m.StepsLeft = b
	return aZ
}
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, bM, bN, bO, bP, bQ, A, bR, bS, bT, bU, bV, bW, bX, d, bi int32
	var bj, bb, T, av, U, bY, bZ, b0, b1, b2, b3, b4, e, b5, b6, bk int32
	var B, aw, c, b7, bl, bm, b8, ax, C, b9, ca, ah, cb, bn, cc, cd int32
	var V, ce, cf, cg, ay, az, ch, bo, ci, cj, aA, o, D, p, ck, bp int32
	var aB, aC, cl, bq, cm, cn, co, br, E, aD, cp, bs, bt, cq, aE, F int32
	var cr, cs, ai, ct, cu, cv, W, cw, cx, cy, aF, aG, cz, cA, cB, aH int32
	var s, X, t, cC, bu, G, aI, cD, bv, bw, cE, aJ, H, cF, cG, aj int32
	var cH, cI, cJ, Y, cK, cL, cM, aK, aL, cN, cO, cP, aM, u, Z, v int32
	var cQ, bx, I, aN, cR, by, bz, cS, aO, J, cT, cU, ak, cV, cW, cX int32
	var aa, cY, cZ, c0, aP, aQ, c1, c2, c3, al, q, K, r, c4, c5, aR int32
	var c6, aS, bA, aT, bc, c7, c8, bd, be, c9, bB, L, aU, da, bC, bD int32
	var db, aV, N, dc, dd, am, de, df, dg, ab, dh, di, dj, aW, aX, dk int32
	var dl, dm, aY, w, ac, x, dn, bE, O, aZ, do, bF, bG, dp, a0, P int32
	var dq, dr, an, ds, dt, du, ad, dv, dw, dx, a1, a2, dy, dz, dA, a3 int32
	var y, ae, z, dB, bH, Q, a4, dC, bI, bJ, dD, a5, R, dE, dF, ao int32
	var dG, dH, dI, af, dJ, dK, dL, a6, a7, dM, dN, dO, a8, ap, aq, ar int32
	var dP, bK, ag, bf, dQ, bL, dR, a9, as, dS, dT, ba, dU, dV, dW, at int32
	var dX, dY, dZ, bg, bh, d0, d1, d2, f, g, h, i, j, k, l, n int32
	var d3, d4, d5, d6, d7, d8, S, d9, ea, eb int32
	au = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	d = l0
	bi = l1
	bj = l2
	bb = l3
	T = au
	av = au
	U = au
l:
	bY = m.G1
	if bY == 2 {
		goto m
	}
	e = au
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	B = bi
	aw = bj
	c = bb
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	ax = aw
	C = av
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	ah = ax
t:
	cb = m.G1
	bn = 0
	if base.B2i32(cb == bn)|base.B2i32(e == bn) != 0 {
		goto u
	}
v:
	cd = m.G1
	if cd == 0 {
		aA = ah
		o = T
		D = C
		p = U
		goto b
	}
	V = ah
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	ay = T
	az = U
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
C:
	aA = V
	o = ay
	D = C
	p = az
b:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	aB = B
	aC = aA
E:
	cl = m.G1
	if aC != 0 {
		goto F
	}
	bq = 1
G:
	if bq != 0 {
		goto H
	}
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	E = aB
	aD = aC
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	aE = aD
	F = D
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	ai = aE
O:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
Q:
	cv = m.G1
	if cv == 0 {
		aH = ai
		s = o
		X = F
		t = p
		goto c
	}
	W = ai
R:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	aF = o
	aG = p
T:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
X:
	aH = W
	s = aF
	X = F
	t = aG
c:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	G = E
	aI = aH
Z:
	cD = m.G1
	if cD == 0 {
		goto aa
	}
	aJ = aI
	H = X
ab:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	aj = aJ
ad:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
af:
	cJ = m.G1
	if cJ == 0 {
		aM = aj
		u = s
		Z = H
		v = t
		goto d
	}
	Y = aj
ag:
	cK = m.G1
	if cK == 0 {
		goto ah
	}
	aK = s
	aL = t
ai:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
ak:
	cP = m.G1
	if cP == 0 {
		goto al
	}
am:
	aM = Y
	u = aK
	Z = H
	v = aL
d:
	cQ = m.G1
	if cQ == 0 {
		goto an
	}
	I = G
	aN = aM
ao:
	cR = m.G1
	if cR == 0 {
		goto ap
	}
	aO = aN
	J = Z
aq:
	cT = m.G1
	if cT == 0 {
		goto ar
	}
	ak = aO
as:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
au:
	cX = m.G1
	if cX == 0 {
		al = ak
		q = u
		K = J
		r = v
		goto e
	}
	aa = ak
av:
	cY = m.G1
	if cY == 0 {
		goto aw
	}
	aP = u
	aQ = v
ax:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
aB:
	al = aa
	q = aP
	K = J
	r = aQ
e:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	aR = I
aD:
	c6 = m.G1
	if c6 == 0 {
		goto aE
	}
	aT = aR
	bc = al
aF:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
aH:
	bd = aT
	be = bc
j:
	c9 = m.G1
	if c9 == 0 {
		goto aI
	}
	L = bd
	aU = be
aJ:
	da = m.G1
	if da == 0 {
		goto aK
	}
	aV = aU
	N = K
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	am = aV
aN:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
aP:
	dg = m.G1
	if dg == 0 {
		aY = am
		w = q
		ac = N
		x = r
		goto f
	}
	ab = am
aQ:
	dh = m.G1
	if dh == 0 {
		goto aR
	}
	aW = q
	aX = r
aS:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 11) != 0 {
		goto aT
	}
aU:
	dm = m.G1
	if dm == 0 {
		goto aV
	}
aW:
	aY = ab
	w = aW
	ac = N
	x = aX
f:
	dn = m.G1
	if dn == 0 {
		goto aX
	}
	O = L
	aZ = aY
aY:
	do = m.G1
	if do == 0 {
		goto aZ
	}
	a0 = aZ
	P = ac
a0:
	dq = m.G1
	if dq == 0 {
		goto a1
	}
	an = a0
a2:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 12) != 0 {
		goto a3
	}
a4:
	du = m.G1
	if du == 0 {
		a3 = an
		y = w
		ae = P
		z = x
		goto g
	}
	ad = an
a5:
	dv = m.G1
	if dv == 0 {
		goto a6
	}
	a1 = w
	a2 = x
a7:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 13) != 0 {
		goto a8
	}
a9:
	dA = m.G1
	if dA == 0 {
		goto ba
	}
bb:
	a3 = ad
	y = a1
	ae = P
	z = a2
g:
	dB = m.G1
	if dB == 0 {
		goto bc
	}
	Q = O
	a4 = a3
bd:
	dC = m.G1
	if dC == 0 {
		goto be
	}
	a5 = a4
	R = ae
bf:
	dE = m.G1
	if dE == 0 {
		goto bg
	}
	ao = a5
bh:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 14) != 0 {
		goto bi
	}
bj:
	dI = m.G1
	if dI == 0 {
		a8 = ao
		ap = y
		aq = R
		ar = z
		goto h
	}
	af = ao
bk:
	dJ = m.G1
	if dJ == 0 {
		goto bl
	}
	a6 = y
	a7 = z
bm:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 15) != 0 {
		goto bn
	}
bo:
	dO = m.G1
	if dO == 0 {
		goto bp
	}
bq:
	a8 = af
	ap = a6
	aq = R
	ar = a7
h:
	dP = m.G1
	if dP == 0 {
		goto br
	}
	ag = d
	bf = Q
bs:
	dQ = m.G1
	if dQ == 0 {
		goto bt
	}
	a9 = bf
	as = a8
bu:
	dS = m.G1
	if dS == 0 {
		goto bv
	}
	ba = a9
bw:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 16) != 0 {
		goto bx
	}
by:
	dW = m.G1
	if dW == 0 {
		goto bz
	}
	at = ba
bA:
	dX = m.G1
	if dX == 0 {
		goto bB
	}
	bg = c
	bh = aq
bC:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 17) != 0 {
		goto bD
	}
bE:
	d2 = m.G1
	if d2 == 0 {
		goto bF
	}
i:
	m.StepsLeft = b
	return
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 28
	bQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+24))
	d = bR
	bi = bS
	bj = bT
	bb = bU
	T = bX
	av = bV
	U = bW
	goto l
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = n
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = j
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 28
	m.StepsLeft = b
	return
m:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e = b4
	goto n
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = bk
	aw = base.B2i32(bk == 0)
	c = b6
	goto p
q:
	if aw != 0 {
		aA = aw
		o = T
		D = av
		p = U
		goto b
	}
	bl = B & 3
	if bl != 0 {
		aA = bl
		o = T
		D = av
		p = U
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	ax = b8
	C = bm
	goto r
s:
	if ax != 0 {
		V = ax
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ca
	goto t
u:
	m.StepsLeft = b - 1
	Fn5713(m, ah, B)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		f = d
		g = B
		h = ah
		i = c
		j = T
		k = C
		l = U
		n = 0
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	ay = cg
	az = cf
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, B, ay)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ci = m.G1
	if ci == bo {
		f = d
		g = B
		h = V
		i = c
		j = ay
		k = C
		l = az
		n = bo
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	goto C
D:
	bp = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aB = bp
	aC = base.B2i32(bp == 0)
	goto E
F:
	bq = cl
	goto G
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 2) != 0 {
		goto bG
	}
bH:
	goto I
bG:
	m.StepsLeft = b - 1
	Fn10044(m, aB, 2868, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		f = d
		g = aB
		h = aC
		i = c
		j = o
		k = D
		l = p
		n = 2
		goto a
	}
	goto bH
J:
	br = *(*int32)(unsafe.Add(a, uint32(d+8)))
	E = br
	aD = base.B2i32(br == 0)
	goto K
L:
	if aD != 0 {
		aH = aD
		s = o
		X = D
		t = p
		goto c
	}
	bs = E & 3
	if bs != 0 {
		aH = bs
		s = o
		X = D
		t = p
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(bt)))
	aE = cq
	F = bt
	goto M
N:
	if aE != 0 {
		W = aE
		goto R
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = cs
	goto O
P:
	m.StepsLeft = b - 1
	Fn5713(m, ai, E)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		f = d
		g = E
		h = ai
		i = c
		j = o
		k = F
		l = p
		n = 3
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	aF = cy
	aG = cx
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32, int32))(m, E, aF)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		f = d
		g = E
		h = W
		i = c
		j = aF
		k = F
		l = aG
		n = 4
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	goto X
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	G = bu
	aI = base.B2i32(bu == 0)
	goto Z
aa:
	if aI != 0 {
		aM = aI
		u = s
		Z = X
		v = t
		goto d
	}
	bv = G & 3
	if bv != 0 {
		aM = bv
		u = s
		Z = X
		v = t
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(bw)))
	aJ = cE
	H = bw
	goto ab
ac:
	if aJ != 0 {
		Y = aJ
		goto ag
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = cG
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5713(m, aj, G)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		f = d
		g = G
		h = aj
		i = c
		j = s
		k = H
		l = t
		n = 5
		goto a
	}
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	aK = cM
	aL = cL
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, G, aK)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		f = d
		g = G
		h = Y
		i = c
		j = aK
		k = H
		l = aL
		n = 6
		goto a
	}
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	goto am
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d+32)))
	I = bx
	aN = base.B2i32(bx == 0)
	goto ao
ap:
	if aN != 0 {
		al = aN
		q = u
		K = Z
		r = v
		goto e
	}
	by = I & 3
	if by != 0 {
		al = by
		q = u
		K = Z
		r = v
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(bz)))
	aO = cS
	J = bz
	goto aq
ar:
	if aO != 0 {
		aa = aO
		goto av
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cU
	goto as
at:
	m.StepsLeft = b - 1
	Fn5713(m, ak, I)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		f = d
		g = I
		h = ak
		i = c
		j = u
		k = J
		l = v
		n = 7
		goto a
	}
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aP = c0
	aQ = cZ
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, I, aP)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		f = d
		g = I
		h = aa
		i = c
		j = aP
		k = J
		l = aQ
		n = 8
		goto a
	}
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(J))) = aa
	goto aB
aC:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+78))))
	aR = c5 & 2
	goto aD
aE:
	if aR != 0 {
		bd = aR
		be = al
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bA = base.B2i32(aS == 0)
	if aS == 0 {
		bd = aS
		be = bA
		goto j
	}
	aT = aS
	bc = bA
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn10044(m, aT, 2869, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = d
		g = aT
		h = bc
		i = c
		j = q
		k = K
		l = r
		n = 9
		goto a
	}
	goto aH
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(d+24)))
	L = bB
	aU = base.B2i32(bB == 0)
	goto aJ
aK:
	if aU != 0 {
		aY = aU
		w = q
		ac = K
		x = r
		goto f
	}
	bC = L & 3
	if bC != 0 {
		aY = bC
		w = q
		ac = K
		x = r
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	db = *(*int32)(unsafe.Add(a, uint32(bD)))
	aV = db
	N = bD
	goto aL
aM:
	if aV != 0 {
		ab = aV
		goto aQ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	am = dd
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5713(m, am, L)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		f = d
		g = L
		h = am
		i = c
		j = q
		k = N
		l = r
		n = 10
		goto a
	}
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	di = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	aW = dj
	aX = di
	goto aS
aT:
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32))(m, L, aW)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		f = d
		g = L
		h = ab
		i = c
		j = aW
		k = N
		l = aX
		n = 11
		goto a
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(N))) = ab
	goto aW
aX:
	bE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	O = bE
	aZ = base.B2i32(bE == 0)
	goto aY
aZ:
	if aZ != 0 {
		a3 = aZ
		y = w
		ae = ac
		z = x
		goto g
	}
	bF = O & 3
	if bF != 0 {
		a3 = bF
		y = w
		ae = ac
		z = x
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(bG)))
	a0 = dp
	P = bG
	goto a0
a1:
	if a0 != 0 {
		ad = a0
		goto a5
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	an = dr
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5713(m, an, O)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		f = d
		g = O
		h = an
		i = c
		j = w
		k = P
		l = x
		n = 12
		goto a
	}
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(ad)))
	a1 = dx
	a2 = dw
	goto a7
a8:
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32, int32))(m, O, a1)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		f = d
		g = O
		h = ad
		i = c
		j = a1
		k = P
		l = a2
		n = 13
		goto a
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(P))) = ad
	goto bb
bc:
	bH = *(*int32)(unsafe.Add(a, uint32(d+40)))
	Q = bH
	a4 = base.B2i32(bH == 0)
	goto bd
be:
	if a4 != 0 {
		a8 = a4
		ap = y
		aq = ae
		ar = z
		goto h
	}
	bI = Q & 3
	if bI != 0 {
		a8 = bI
		ap = y
		aq = ae
		ar = z
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	a5 = dD
	R = bJ
	goto bf
bg:
	if a5 != 0 {
		af = a5
		goto bk
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = dF
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5713(m, ao, Q)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = d
		g = Q
		h = ao
		i = c
		j = y
		k = R
		l = z
		n = 14
		goto a
	}
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(af+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(af)))
	a6 = dL
	a7 = dK
	goto bm
bn:
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, Q, a6)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = d
		g = Q
		h = af
		i = c
		j = a6
		k = R
		l = a7
		n = 15
		goto a
	}
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(R))) = af
	goto bq
br:
	bK = *(*int32)(unsafe.Add(a, uint32(d+56)))
	ag = bK
	bf = base.B2i32(bK == 0)
	goto bs
bt:
	if bf != 0 {
		goto i
	}
	if ag&3 != 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(bL)))
	a9 = dR
	as = bL
	goto bu
bv:
	if a9 != 0 {
		at = a9
		goto bA
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = dT
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5713(m, ba, ag)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		f = ag
		g = ba
		h = as
		i = c
		j = ap
		k = aq
		l = ar
		n = 16
		goto a
	}
	goto by
bz:
	m.StepsLeft = b
	return
bB:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(at+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	bg = dZ
	bh = dY
	goto bC
bD:
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32, int32))(m, ag, bg)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		f = ag
		g = at
		h = as
		i = bg
		j = ap
		k = bh
		l = ar
		n = 17
		goto a
	}
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	goto i
}
func Fn6408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, f5, f6, f7, f8, f9, z, ga, gb, gc, gd, ge, gf, gg, gh, p int32
	var K, o, e, dq, dr, P, ds, gi, gj, gk, gl, gm, gn, gp, f, gq int32
	var gr, dt, gs, ak, c, d, gt, du, gu, dv, gv, gw, s, gx, aV, gy int32
	var aW, gz, gA, gB, gC, gD, al, gE, gF, gG, gH, gI, am, Q, dw, dx int32
	var bM, gJ, gK, gL, gM, gN, gO, gP, aX, gQ, gR, dy, gS, gT, bN, A int32
	var gU, aY, gV, dz, gW, gX, aZ, gY, gZ, a0, g0, g1, dA, g2, bO, g3 int32
	var g4, g5, bP, bQ, bR, g6, dB, g7, g8, g9, bS, bT, bU, bV, bW, ha int32
	var hb, hc, hd, he, hf, an, hg, hh, hi, dC, hj, bX, hk, hl, dD, hm int32
	var hn, ho, hp, hq, hr, hs, B, ht, hu, hv, hw, hx, hy, hz, dE, hA int32
	var dF, hB, hC, hD, dG, hE, hF, dH, dI, hG, hH, hI, hJ, hK, hL, dJ int32
	var hM, hN, hO, hP, hQ, dK, hR, v, hS, a1, hT, hU, a2, hV, dL, hW int32
	var hX, bY, dM, dN, dO, dP, a3, bZ, hY, hZ, h0, ao, h1, a4, h2, a5 int32
	var h3, h4, h5, h6, h7, ap, h8, h9, ia, ib, ic, aq, R, dQ, dR, b0 int32
	var id, ie, ig, ih, ii, ij, ik, a6, il, im, dS, in, io, b1, C, ip int32
	var a7, iq, dT, ir, is, a8, it, iu, a9, iv, iw, dU, ix, b2, iy, iz int32
	var iA, b3, b4, b5, iB, dV, iC, iD, iE, b6, b7, b8, b9, ca, iF, iG int32
	var iH, iI, iJ, iK, ar, iL, iM, iN, iO, cb, S, T, iP, cc, cd, D int32
	var as, iQ, iR, iS, w, iT, ba, iU, bb, iV, iW, iX, iY, iZ, at, i0 int32
	var i1, i2, i3, i4, au, U, dW, dX, ce, i5, i6, i7, i8, i9, ja, jb int32
	var bc, jc, jd, dY, je, jf, cf, E, jg, bd, jh, dZ, ji, jj, be, jk int32
	var jl, bf, jm, jn, d0, jo, cg, jp, jq, jr, ch, ci, cj, js, d1, jt int32
	var ju, jv, ck, cl, cm, cn, co, jw, jx, jy, jz, jA, jB, av, jC, jD int32
	var jE, jF, d2, jG, d3, d4, d5, d6, V, d7, bg, aw, jH, jI, d8, u int32
	var d9, bh, L, jJ, jK, ax, ea, jL, cp, jM, jN, jO, jP, jQ, eb, jR int32
	var jS, ec, ed, jT, jU, jV, jW, jX, jY, jZ, ee, j0, j1, bi, j2, cq int32
	var ef, j3, j4, cr, cs, bj, j5, eg, j6, j7, ct, j8, eh, j9, ka, ei int32
	var bk, kb, kc, kd, ke, kf, kg, kh, ej, ki, kj, kk, cu, kl, F, km int32
	var kn, cv, ek, el, ko, kp, cw, cx, ay, em, cy, cz, cA, kq, en, kr int32
	var ks, kt, ku, kv, kw, kx, G, ky, kz, kA, kB, kC, kD, kE, eo, kF int32
	var ep, kG, kH, kI, eq, kJ, kK, er, es, kL, kM, kN, kO, kP, kQ, et int32
	var kR, kS, kT, kU, kV, eu, kW, t, kX, az, kY, ev, kZ, ew, k0, k1 int32
	var k2, k3, k4, ex, k5, k6, bl, ey, k7, cB, k8, k9, la, lb, lc, ld int32
	var le, lf, ez, lg, lh, cC, li, eA, lj, lk, cD, ll, lm, ln, lo, lp int32
	var lq, eB, lr, ls, lt, eC, lu, x, lv, eD, lw, lx, eE, eF, ly, lz int32
	var eG, bm, bn, aA, lA, lB, lC, lD, lE, y, N, aB, aC, lF, lG, lH int32
	var W, lI, X, lJ, lK, bo, lL, lM, lN, lO, lP, aD, lQ, lR, lS, lT int32
	var lU, aE, Y, eH, eI, cE, lV, lW, lX, lY, lZ, l4, l5, bp, l6, l7 int32
	var eJ, l8, l9, cF, H, ma, bq, mb, eK, mc, md, br, me, mf, bs, mg int32
	var mh, eL, mi, cG, mj, mk, ml, cH, cI, cJ, mm, eM, mn, mo, mp, cK int32
	var cL, cM, cN, cO, mq, mr, ms, mt, mu, mv, aF, mw, mx, my, mz, mA int32
	var cP, mB, mC, mD, mE, mF, eN, mG, mH, eO, eP, mI, mJ, mK, mL, mM int32
	var mN, mO, eQ, mP, mQ, bt, mR, cQ, eR, mS, mT, cR, cS, bu, mU, eS int32
	var mV, mW, cT, mX, eT, mY, mZ, eU, bv, m0, m1, m2, m3, m4, m5, m6 int32
	var eV, m7, m8, m9, cU, na, eW, I, nb, nc, cV, eX, eY, nd, ne, cW int32
	var cX, aG, eZ, e0, cY, cZ, e1, e2, bw, bx, e3, by, nf, aH, ng, nh int32
	var ni, c0, nj, e4, e5, e6, e7, e8, nk, nl, e9, fa, bz, bA, c1, bB int32
	var aI, nm, bC, nn, no, np, fb, Z, aa, aJ, aK, ab, nq, aL, nr, c2 int32
	var ns, nt, nu, nv, nw, aM, nx, ny, nz, nA, nB, O, aN, ac, fc, fd int32
	var nC, nD, nE, nF, nG, nH, nI, bD, nJ, fe, bE, aO, nK, nL, ff, c3 int32
	var nM, fg, nN, nO, aP, nP, nQ, fh, fi, nR, bF, c4, nS, fj, nT, nU int32
	var aQ, c5, nV, c6, fk, bG, aR, nW, fl, fm, fn, nX, nY, c7, nZ, n0 int32
	var n1, c8, c9, da, n2, n3, n4, n5, n6, n7, aS, n8, n9, oa, ob, oc int32
	var od, fo, fp, bH, bI, bJ, oe, fq, of, ad, og, oh, oi, oj, ok, ae int32
	var ol, om, on, oo, op, oq, q, fr, db, fs, ft, fu, or, os, ot, ou int32
	var ov, ow, ox, fv, oy, oz, oA, fw, fx, fy, oB, dc, fz, dd, oC, fA int32
	var fB, bK, aT, de, fC, oD, oE, oF, df, oG, fD, oH, oI, oJ, fE, fF int32
	var oK, dg, fG, oL, oM, oN, fH, oO, oP, oQ, oR, oS, oT, oU, oV, af int32
	var oW, oX, oY, oZ, o0, o1, fI, fJ, o2, fK, fL, fM, dh, di, dj, o3 int32
	var fN, o4, ag, o5, o6, o7, o8, o9, ah, pa, pb, pc, pd, pe, pf, r int32
	var fO, dk, fP, fQ, fR, pg, ph, pi, pj, pk, pl, pm, fS, pn, po, pp int32
	var fT, fU, fV, pq, dl, fW, dm, pr, fX, fY, bL, aU, dn, fZ, ps, pt int32
	var pu, do, pv, f0, pw, px, py, f1, f2, pz, dp, f3, pA, pB, pC, f4 int32
	var pD, pE, pF, pG, pH, pI, pJ, pK, ai, pL, pM, pN, pO, pP, pQ, g int32
	var h, i, j, k, l, n, pR, pS, pT, pU, pV, pW, J, pX, pY, pZ int32
	_, _, _, _ = g7, iC, jt, mn
	aj = 0
	f5 = m.G1
	if f5 == 2 {
		goto Q
	}
	p = l0
	K = l1
	o = l2
	e = l3
	dq = aj
	dr = aj
	P = aj
	ds = aj
R:
	gi = m.G1
	if gi == 2 {
		goto S
	}
	f = aj
T:
	gq = m.G1
	if gq == 0 {
		goto U
	}
	ak = dq
	c = dr
	d = ds
V:
	gt = m.G1
	if ak != 0 {
		goto W
	}
	du = 1
X:
	if du != 0 {
		goto Y
	}
	u = K
	d9 = o
	bh = ak
	L = P
Z:
	jJ = m.G1
	jK = m.G1
	if jK != 0 {
		goto aa
	}
	ax = base.B2i32(u != 2)
ab:
	if ax != 0 {
		goto ac
	}
	ea = 1
ad:
	if ea != 0 {
		goto ae
	}
	cA = bh
af:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	t = ax
ah:
	kX = m.G1
	if kX == 0 {
		goto ai
	}
	az = cA
aj:
	kY = m.G1
	if az != 0 {
		goto ak
	}
	ev = 1
al:
	if ev == 0 {
		y = u
		N = t
		aB = az
		aC = L
		goto b
	}
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
	x = az
an:
	lv = m.G1
	if lv == 0 {
		goto ao
	}
	bm = u
	bn = t
	aA = L
ap:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(f == 10) != 0 {
		goto aq
	}
ar:
	lC = m.G1
	if lC == 0 {
		goto as
	}
	y = bm
	N = bn
	aB = x
	aC = aA
b:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(f == 11) != 0 {
		goto at
	}
	W = aC
au:
	lI = m.G1
	if lI != 0 {
		goto av
	}
	X = W
aw:
	lJ = m.G1
	if lJ == 0 {
		goto ax
	}
ay:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(f == 12) != 0 {
		goto az
	}
aA:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(f == 13) != 0 {
		goto aB
	}
	eW = X
aC:
	I = eW
aD:
	nb = m.G1
	if nb == 0 {
		goto aE
	}
	e1 = y
	e2 = N
aF:
	bw = e1
	bx = e2
	e3 = I
	by = W
aG:
	nf = m.G1
	if nf != 0 {
		goto aH
	}
	aH = c + 68
aI:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(f == 14) != 0 {
		goto aJ
	}
	c0 = d
aK:
	nj = m.G1
	if nj == 0 {
		Z = bw
		aa = bx
		aJ = aH
		aK = by
		ab = c0
		goto l
	}
	e4 = bw
	e5 = bx
	e6 = aH
	e7 = by
	e8 = c0
aL:
	nk = m.G1
	if nk == 0 {
		goto aM
	}
	e9 = e5
	fa = e6
aN:
	bz = e4
	bA = e9
	c1 = fa
	bB = e7
	aI = e8
m:
	nm = m.G1
	if nm != 0 {
		goto aO
	}
	bC = c + 68
aP:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(f == 15) != 0 {
		goto aQ
	}
	fb = aI
aR:
	Z = bz
	aa = bA
	aJ = bC
	aK = bB
	ab = fb
l:
	nq = m.G1
	if nq != 0 {
		goto aS
	}
	aL = p + 12
aT:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
aV:
	oc = m.G1
	if oc == 0 {
		goto aW
	}
	bH = Z
	bI = aa
	bJ = ab
aX:
	oe = m.G1
	if bI != 0 {
		goto aY
	}
	fq = 1
aZ:
	if fq != 0 {
		goto a0
	}
a1:
	o1 = m.G1
	if o1 == 0 {
		goto a2
	}
	dh = bH
	di = bI
	dj = bJ
a3:
	o3 = m.G1
	if di != 0 {
		goto a4
	}
	fN = 1
a5:
	if fN != 0 {
		goto a6
	}
a7:
	pQ = m.G1
	if pQ == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
Q:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 32
	f9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(z)))
	gb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(z)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(z)+24))
	gg = *(*int32)(unsafe.Add(a, uint32(z)+28))
	gh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p = ga
	K = gh
	o = gb
	e = gc
	dq = gd
	dr = ge
	P = gf
	ds = gg
	goto R
a:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = n
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = l
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 32
	m.StepsLeft = b
	return
S:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	f = gp
	goto T
U:
	gr = m.G0
	dt = gr - 80
	m.G0 = dt
	gs = *(*int32)(unsafe.Add(a, uint32(p+76)))
	ak = base.B2i32(o == 2)
	c = dt
	d = gs
	goto V
W:
	du = gt
	goto X
Y:
	gu = m.G1
	dv = 0
	if base.B2i32(gu == dv)|base.B2i32(f == dv) != 0 {
		goto ba
	}
	s = ak
bb:
	gx = m.G1
	if gx == 0 {
		goto bc
	}
	aV = K
bd:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 1) != 0 {
		goto be
	}
bf:
	bX = aV
bg:
	hk = m.G1
	if hk == 0 {
		goto bh
	}
bi:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 2) != 0 {
		goto bj
	}
	v = bX
bk:
	hS = m.G1
	if hS == 0 {
		goto bl
	}
	a1 = P
bm:
	hT = m.G1
	if hT == 0 {
		goto bn
	}
	a2 = a1
bo:
	hV = m.G1
	if hV == 0 {
		goto bp
	}
	a3 = v
	bZ = a2
bq:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
	ao = bZ
bs:
	h1 = m.G1
	if h1 == 0 {
		goto bt
	}
	a4 = a3
bu:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 4) != 0 {
		goto bv
	}
bw:
	cb = a4
	S = s
	T = ao
n:
	iP = m.G1
	if iP == 0 {
		goto bx
	}
	cd = cb
	D = S
	as = T
by:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(f == 5) != 0 {
		goto bz
	}
	w = cd
bA:
	iT = m.G1
	if iT == 0 {
		goto bB
	}
	ba = o
bC:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 6) != 0 {
		goto bD
	}
bE:
	d2 = ba
bF:
	jG = m.G1
	if jG == 0 {
		goto bG
	}
	d4 = w
	d5 = d2
	d6 = as
bH:
	V = d4
	d7 = d5
	bg = D
	aw = d6
bI:
	jH = m.G1
	if jH == 0 {
		goto bJ
	}
	u = V
	d9 = d7
	bh = bg
	L = aw
	goto Z
ba:
	m.StepsLeft = b - 1
	gv = Fn4614(m, K)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = K
		h = o
		i = e
		j = ak
		k = P
		l = d
		n = 0
		goto a
	}
	s = gv
	goto bb
bc:
	if s != 0 {
		bX = K
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	aV = c + 48
	goto bd
be:
	aW = 0
	gz = m.G1
	if gz == 2 {
		goto bK
	}
	am = 25289901
	Q = aV
	dw = aW
	dx = aW
	bM = aW
bL:
	gJ = m.G1
	if gJ == 2 {
		goto bM
	}
	aX = aW
bN:
	gQ = m.G1
	if gQ == 0 {
		goto bO
	}
	bN = dw
	A = dx
bP:
	gU = m.G1
	if gU == 0 {
		goto bQ
	}
	aY = bN
bR:
	gV = m.G1
	dz = 0
	if base.B2i32(gV == dz)|base.B2i32(aX == dz) != 0 {
		goto bS
	}
	aZ = aY
bT:
	gY = m.G1
	if gY == 0 {
		goto bU
	}
	a0 = bM
bV:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(aX == 1) != 0 {
		goto bW
	}
	bO = Q
bX:
	g3 = m.G1
	if g3 == 0 {
		goto bY
	}
	bP = am
	bQ = bO
	bR = aZ
bZ:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aX == 2) != 0 {
		goto b0
	}
o:
	g9 = m.G1
	if g9 == 0 {
		goto b1
	}
p:
	dC = 1
	hj = m.G1
	if hj == dC {
		g = aV
		h = o
		i = e
		j = s
		k = P
		l = d
		n = dC
		goto a
	}
	goto bf
bK:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 20
	gD = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(al)))
	gF = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(al)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = gE
	Q = gI
	dw = gF
	dx = gG
	bM = gH
	goto bL
c:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = bW
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bS
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bV
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 20
	goto p
bM:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	aX = gP
	goto bN
bO:
	gR = m.G0
	dy = gR - 16
	m.G0 = dy
	m.StepsLeft = b - 1
	gS = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bN = base.B2i32(gT == 2)
	A = dy
	goto bP
bQ:
	if bN != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	aY = A + 8
	goto bR
bS:
	m.StepsLeft = b - 1
	gW = Fn11149(m, aY)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		bS = am
		bT = Q
		bU = aY
		bV = bM
		bW = 0
		goto c
	}
	aZ = gW
	goto bT
bU:
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a0 = gZ
	goto bV
bW:
	m.StepsLeft = b - 1
	g1 = Fn5091(m, 0, aZ, a0, am, Q)
	a = m.M
	b = m.StepsLeft
	dA = 1
	g2 = m.G1
	if g2 == dA {
		bS = am
		bT = Q
		bU = aZ
		bV = a0
		bW = dA
		goto c
	}
	bO = g1
	goto bX
bY:
	g4 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bO
	g5 = *(*int32)(unsafe.Add(a, _consts[91]))
	bP = g4
	bQ = g5
	bR = A + 12
	goto bZ
b0:
	dB = 1
	m.StepsLeft = b - 1
	g7 = Fn11004(m, bP, bQ, dB, bR)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == dB {
		bS = bP
		bT = bQ
		bU = bR
		bV = a0
		bW = 2
		goto c
	}
	goto o
b1:
	m.G0 = A + 16
	goto p
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = s
	goto bi
bj:
	dD = 0
	hm = m.G1
	if hm == 2 {
		goto b2
	}
	B = o
b3:
	ht = m.G1
	if ht == 2 {
		goto b4
	}
	dE = dD
b5:
	hA = m.G1
	if hA != 0 {
		goto b6
	}
	dF = base.B2i32(B == 0)
b7:
	hB = m.G1
	if hB == 0 {
		goto b8
	}
b9:
	hD = m.G1
	dG = 0
	if base.B2i32(hD == dG)|base.B2i32(dE == dG) != 0 {
		goto ca
	}
	dH = B
cb:
	dI = dH
cc:
	hG = m.G1
	if hG == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hR = m.G1
	if hR == 1 {
		g = bX
		h = o
		i = e
		j = s
		k = P
		l = d
		n = 2
		goto a
	}
	v = dK
	goto bk
b2:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	B = hs
	goto b3
ce:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	dJ = 4
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + dJ
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = B
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + dJ
	dK = 0
	goto q
b4:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dE = hz
	goto b5
b6:
	dF = dD
	goto b7
b8:
	if dF != 0 {
		goto r
	}
	if B&3 != 0 {
		goto r
	}
	hC = *(*int32)(unsafe.Add(a, uint32(B)))
	if hC&31 == 5 {
		dI = B
		goto cc
	}
r:
	goto b9
ca:
	m.StepsLeft = b - 1
	hE = Fn7672(m, B, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto ce
	}
	dH = hE
	goto cb
cd:
	dK = dI
	goto q
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	a1 = base.B2i32(v == 2)
	goto bm
bn:
	if a1 != 0 {
		cd = v
		D = s
		as = a1
		goto by
	}
	hU = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a2 = base.B2i32(hU != 1)
	goto bo
bp:
	if a2 != 0 {
		dO = v
		dP = a2
		goto s
	}
	dL = v + 16
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if hW&32 != 0 {
		goto cf
	}
	bY = dL
cg:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	dN = base.B2i32(dM != 45)
	if dM != 45 {
		dO = dN
		dP = bY
		goto s
	}
	cb = dN
	S = 0
	T = s
	goto n
s:
	a3 = dO
	bZ = dP
	goto bq
cf:
	hX = *(*int32)(unsafe.Add(a, uint32(dL)))
	bY = hX
	goto cg
br:
	m.StepsLeft = b - 1
	hZ = Fn4614(m, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		g = a3
		h = o
		i = e
		j = s
		k = bZ
		l = d
		n = 3
		goto a
	}
	ao = hZ
	goto bs
bt:
	if ao != 0 {
		cb = a3
		S = s
		T = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	a4 = c + 32
	goto bu
bv:
	a5 = 0
	h3 = m.G1
	if h3 == 2 {
		goto ch
	}
	aq = 25289901
	R = a4
	dQ = a5
	dR = a5
	b0 = a5
ci:
	id = m.G1
	if id == 2 {
		goto cj
	}
	a6 = a5
ck:
	il = m.G1
	if il == 0 {
		goto cl
	}
	b1 = dQ
	C = dR
cm:
	ip = m.G1
	if ip == 0 {
		goto cn
	}
	a7 = b1
co:
	iq = m.G1
	dT = 0
	if base.B2i32(iq == dT)|base.B2i32(a6 == dT) != 0 {
		goto cp
	}
	a8 = a7
cq:
	it = m.G1
	if it == 0 {
		goto cr
	}
	a9 = b0
cs:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(a6 == 1) != 0 {
		goto ct
	}
	b2 = R
cu:
	iy = m.G1
	if iy == 0 {
		goto cv
	}
	b3 = aq
	b4 = b2
	b5 = a8
cw:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(a6 == 2) != 0 {
		goto cx
	}
t:
	iE = m.G1
	if iE == 0 {
		goto cy
	}
u:
	iO = m.G1
	if iO == 1 {
		g = a4
		h = o
		i = e
		j = s
		k = ao
		l = d
		n = 4
		goto a
	}
	goto bw
ch:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 20
	h7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = h8
	R = ic
	dQ = h9
	dR = ia
	b0 = ib
	goto ci
d:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = ca
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = b6
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = b9
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 20
	goto u
cj:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	a6 = ik
	goto ck
cl:
	im = m.G0
	dS = im - 16
	m.G0 = dS
	m.StepsLeft = b - 1
	in = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	b1 = base.B2i32(io == 2)
	C = dS
	goto cm
cn:
	if b1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = R
	a7 = C + 8
	goto co
cp:
	m.StepsLeft = b - 1
	ir = Fn11149(m, a7)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		b6 = aq
		b7 = R
		b8 = a7
		b9 = b0
		ca = 0
		goto d
	}
	a8 = ir
	goto cq
cr:
	iu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a9 = iu
	goto cs
ct:
	m.StepsLeft = b - 1
	iw = Fn5091(m, 0, a8, a9, aq, R)
	a = m.M
	b = m.StepsLeft
	dU = 1
	ix = m.G1
	if ix == dU {
		b6 = aq
		b7 = R
		b8 = a8
		b9 = a9
		ca = dU
		goto d
	}
	b2 = iw
	goto cu
cv:
	iz = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b2
	iA = *(*int32)(unsafe.Add(a, _consts[91]))
	b3 = iz
	b4 = iA
	b5 = C + 12
	goto cw
cx:
	dV = 1
	m.StepsLeft = b - 1
	iC = Fn11004(m, b3, b4, dV, b5)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == dV {
		b6 = b3
		b7 = b4
		b8 = b5
		b9 = a9
		ca = 2
		goto d
	}
	goto t
cy:
	m.G0 = C + 16
	goto u
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	if S != T {
		goto cz
	}
	cc = 0
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cc
	V = cc
	d7 = o
	bg = S
	aw = T
	goto bI
cz:
	cc = S
	goto cA
bz:
	m.StepsLeft = b - 1
	iR = Fn4614(m, o)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		g = cd
		h = o
		i = e
		j = D
		k = as
		l = d
		n = 5
		goto a
	}
	w = iR
	goto bA
bB:
	if w != 0 {
		d2 = o
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	ba = c + 16
	goto bC
bD:
	bb = 0
	iV = m.G1
	if iV == 2 {
		goto cB
	}
	au = 25289901
	U = ba
	dW = bb
	dX = bb
	ce = bb
cC:
	i5 = m.G1
	if i5 == 2 {
		goto cD
	}
	bc = bb
cE:
	jc = m.G1
	if jc == 0 {
		goto cF
	}
	cf = dW
	E = dX
cG:
	jg = m.G1
	if jg == 0 {
		goto cH
	}
	bd = cf
cI:
	jh = m.G1
	dZ = 0
	if base.B2i32(jh == dZ)|base.B2i32(bc == dZ) != 0 {
		goto cJ
	}
	be = bd
cK:
	jk = m.G1
	if jk == 0 {
		goto cL
	}
	bf = ce
cM:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(bc == 1) != 0 {
		goto cN
	}
	cg = U
cO:
	jp = m.G1
	if jp == 0 {
		goto cP
	}
	ch = au
	ci = cg
	cj = be
cQ:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(bc == 2) != 0 {
		goto cR
	}
v:
	jv = m.G1
	if jv == 0 {
		goto cS
	}
w:
	jF = m.G1
	if jF == 1 {
		g = w
		h = ba
		i = e
		j = D
		k = as
		l = d
		n = 6
		goto a
	}
	goto bE
cB:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 20
	iZ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(at)))
	i1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = i0
	U = i4
	dW = i1
	dX = i2
	ce = i3
	goto cC
e:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = co
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ck
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cn
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 20
	goto w
cD:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	bc = jb
	goto cE
cF:
	jd = m.G0
	dY = jd - 16
	m.G0 = dY
	m.StepsLeft = b - 1
	je = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	cf = base.B2i32(jf == 2)
	E = dY
	goto cG
cH:
	if cf != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	bd = E + 8
	goto cI
cJ:
	m.StepsLeft = b - 1
	ji = Fn11149(m, bd)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		ck = au
		cl = U
		cm = bd
		cn = ce
		co = 0
		goto e
	}
	be = ji
	goto cK
cL:
	jl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bf = jl
	goto cM
cN:
	m.StepsLeft = b - 1
	jn = Fn5091(m, 0, be, bf, au, U)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	jo = m.G1
	if jo == d0 {
		ck = au
		cl = U
		cm = be
		cn = bf
		co = d0
		goto e
	}
	cg = jn
	goto cO
cP:
	jq = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cg
	jr = *(*int32)(unsafe.Add(a, _consts[91]))
	ch = jq
	ci = jr
	cj = E + 12
	goto cQ
cR:
	d1 = 1
	m.StepsLeft = b - 1
	jt = Fn11004(m, ch, ci, d1, cj)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == d1 {
		ck = ch
		cl = ci
		cm = cj
		cn = bf
		co = 2
		goto e
	}
	goto v
cS:
	m.G0 = E + 16
	goto w
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w
	d3 = base.B2i32(w == D)
	if w == D {
		e4 = w
		e5 = d3
		e6 = D
		e7 = as
		e8 = d
		goto aL
	}
	d4 = D
	d5 = d3
	d6 = w
	goto bH
bJ:
	jI = *(*int32)(unsafe.Add(a, _consts[92]))
	if jI == V {
		d8 = 0
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = d8
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
		bz = V
		bA = d8
		c1 = bg
		bB = aw
		aI = d
		goto m
	}
	bz = aw
	bA = V
	c1 = bg
	bB = aw
	aI = d
	goto m
aa:
	ax = d9
	goto ab
ac:
	ea = jJ
	goto ad
ae:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(f == 7) != 0 {
		goto cT
	}
	F = bh
cU:
	km = m.G1
	if km == 0 {
		goto cV
	}
	cA = F
	goto af
cT:
	cp = 0
	jM = m.G1
	if jM == 2 {
		goto cW
	}
	ec = cp
	ed = cp
cX:
	jT = m.G1
	if jT == 2 {
		goto cY
	}
	ee = cp
cZ:
	j0 = m.G1
	if j0 == 0 {
		goto c0
	}
	bi = ed
c1:
	j2 = m.G1
	if j2 == 0 {
		goto c2
	}
	cs = ec
	bj = bi
c3:
	j5 = m.G1
	eg = 0
	if base.B2i32(j5 == eg)|base.B2i32(ee == eg) != 0 {
		goto c4
	}
	ct = cs
c5:
	j8 = m.G1
	if j8 == 0 {
		goto c6
	}
	ei = bj
c7:
	bk = ei
f:
	kb = m.G1
	if kb == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	kl = m.G1
	if kl == 1 {
		g = u
		h = ax
		i = e
		j = bh
		k = L
		l = d
		n = 7
		goto a
	}
	F = cu
	goto cU
cW:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 8
	jQ = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(eb)))
	jS = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	ec = jS
	ed = jR
	goto cX
c9:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bj
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = cs
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 8
	cu = 0
	goto g
cY:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	ee = jZ
	goto cZ
c0:
	j1 = *(*int32)(unsafe.Add(a, _consts[93]))
	bi = j1
	goto c1
c2:
	if bi != 0 {
		bk = bi
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, _consts[94]))
	if !(0 <= cq) {
		cs = cq
		bj = 0
		goto c3
	}
	ef = cq & 16777215
	j3 = *(*int32)(unsafe.Add(a, _consts[95]))
	if ef < j3 {
		goto da
	}
	cr = 0
db:
	*(*int32)(unsafe.Add(a, _consts[93])) = cr
	cu = cr
	goto g
da:
	j4 = *(*int32)(unsafe.Add(a, uint32(ef<<4)+uint32(_consts[96])))
	cr = j4
	goto db
c4:
	m.StepsLeft = b - 1
	j6 = Fn4662(m)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto c9
	}
	ct = j6
	goto c5
c6:
	if ct < 0 {
		bk = bj
		goto f
	}
	eh = ct & 16777215
	j9 = *(*int32)(unsafe.Add(a, _consts[95]))
	if j9 <= eh {
		bk = 0
		goto f
	}
	ka = *(*int32)(unsafe.Add(a, uint32(eh<<4)+uint32(_consts[96])))
	ei = ka
	goto c7
c8:
	cu = bk
	goto g
cV:
	kn = *(*int32)(unsafe.Add(a, _consts[92]))
	if kn == F {
		goto dc
	}
	cv = *(*int32)(unsafe.Add(a, _consts[97]))
	if cv != 0 {
		cx = cv
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, _consts[98]))
	if ek < 0 {
		cx = cv
		goto x
	}
	el = ek & 16777215
	ko = *(*int32)(unsafe.Add(a, _consts[95]))
	if el < ko {
		goto dd
	}
	cw = 0
de:
	*(*int32)(unsafe.Add(a, _consts[97])) = cw
	cx = cw
x:
	ay = cx
df:
	switch ay {
	case 0, 2:
		goto y
	default:
	}
	if ay == F {
		goto y
	}
	cy = ay
	cz = F
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	Z = cy
	aa = cz
	aJ = F
	aK = L
	ab = d
	goto l
y:
	if ay == F {
		goto dh
	}
	em = 0
di:
	cy = em
	cz = 0
	goto dg
dc:
	ay = 0
	goto df
dd:
	kp = *(*int32)(unsafe.Add(a, uint32(el<<4)+uint32(_consts[96])))
	cw = kp
	goto de
dh:
	em = F
	goto di
ag:
	en = 0
	kr = m.G1
	if kr == 2 {
		goto dj
	}
	G = u
dk:
	ky = m.G1
	if ky == 2 {
		goto dl
	}
	eo = en
dm:
	kF = m.G1
	if kF != 0 {
		goto dn
	}
	ep = base.B2i32(G == 0)
do:
	kG = m.G1
	if kG == 0 {
		goto dp
	}
dq:
	kI = m.G1
	eq = 0
	if base.B2i32(kI == eq)|base.B2i32(eo == eq) != 0 {
		goto dr
	}
	er = G
ds:
	es = er
dt:
	kL = m.G1
	if kL == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kW = m.G1
	if kW == 1 {
		g = u
		h = ax
		i = e
		j = cA
		k = L
		l = d
		n = 8
		goto a
	}
	t = eu
	goto ah
dj:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	G = kx
	goto dk
dv:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	et = 4
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + et
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = G
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + et
	eu = 0
	goto z
dl:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	eo = kE
	goto dm
dn:
	ep = en
	goto do
dp:
	if ep != 0 {
		goto A
	}
	if G&3 != 0 {
		goto A
	}
	kH = *(*int32)(unsafe.Add(a, uint32(G)))
	if kH&31 == 5 {
		es = G
		goto dt
	}
A:
	goto dq
dr:
	m.StepsLeft = b - 1
	kJ = Fn7672(m, G, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto dv
	}
	er = kJ
	goto ds
du:
	eu = es
	goto z
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	az = base.B2i32(t == 2)
	goto aj
ak:
	ev = kY
	goto al
am:
	ew = 0
	k0 = m.G1
	if k0 == 2 {
		goto dw
	}
	bl = t
	ey = ew
dx:
	k7 = m.G1
	if k7 != 0 {
		goto dy
	}
	cB = 0
dz:
	k8 = m.G1
	k9 = m.G1
	if k9 == 2 {
		goto dA
	}
	ez = ew
dB:
	if base.B2i32(k8 == 0)|base.B2i32(ez == 0) != 0 {
		goto dC
	}
	cC = bl
dD:
	li = m.G1
	if li == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lu = m.G1
	if lu == 1 {
		g = u
		h = t
		i = e
		j = az
		k = L
		l = d
		n = 9
		goto a
	}
	x = eC
	goto an
dF:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bl
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cB
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 8
	eC = 0
	goto B
dw:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 8
	k4 = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	k6 = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	bl = k5
	ey = k6
	goto dx
dy:
	cB = ey
	goto dz
dA:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	ez = lf
	goto dB
dC:
	m.StepsLeft = b - 1
	lg = Fn4608(m, bl)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		goto dF
	}
	cC = lg
	goto dD
dE:
	if cC < 0 {
		cD = cB
		goto C
	}
	eA = cC & 16777215
	lj = *(*int32)(unsafe.Add(a, _consts[95]))
	if lj <= eA {
		cD = 0
		goto C
	}
	lk = *(*int32)(unsafe.Add(a, uint32(eA<<4)+uint32(_consts[96])))
	cD = lk
C:
	eC = cD
	goto B
ao:
	eD = *(*int32)(unsafe.Add(a, uint32(x+12)))
	lw = base.B2i32(eD != 1)
	if eD != 1 {
		y = u
		N = t
		aB = x
		aC = lw
		goto b
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(x+71))))
	eE = lx & 1
	if eE != 0 {
		y = u
		N = t
		aB = x
		aC = eE
		goto b
	}
	eF = t + 16
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ly&32 != 0 {
		goto dG
	}
	eG = eF
dH:
	bm = eG
	bn = c + 76
	aA = c + 72
	goto ap
dG:
	lz = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = lz
	goto dH
aq:
	m.StepsLeft = b - 1
	Fn6364(m, bm, x, bn, aA, 0)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		g = bm
		h = bn
		i = e
		j = x
		k = aA
		l = d
		n = 10
		goto a
	}
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c - -64
	lD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = lE
	bx = lD
	e3 = x
	by = aA
	goto aG
at:
	m.StepsLeft = b - 1
	lG = Fn4614(m, y)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		g = y
		h = N
		i = e
		j = aB
		k = aC
		l = d
		n = 11
		goto a
	}
	W = lG
	goto au
av:
	X = aB
	goto aw
ax:
	if X != 0 {
		I = X
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto ay
az:
	bo = 0
	lL = m.G1
	if lL == 2 {
		goto dI
	}
	aE = 25289901
	Y = c
	eH = bo
	eI = bo
	cE = bo
dJ:
	lV = m.G1
	if lV == 2 {
		goto dK
	}
	bp = bo
dL:
	l6 = m.G1
	if l6 == 0 {
		goto dM
	}
	cF = eH
	H = eI
dN:
	ma = m.G1
	if ma == 0 {
		goto dO
	}
	bq = cF
dP:
	mb = m.G1
	eK = 0
	if base.B2i32(mb == eK)|base.B2i32(bp == eK) != 0 {
		goto dQ
	}
	br = bq
dR:
	me = m.G1
	if me == 0 {
		goto dS
	}
	bs = cE
dT:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(bp == 1) != 0 {
		goto dU
	}
	cG = Y
dV:
	mj = m.G1
	if mj == 0 {
		goto dW
	}
	cH = aE
	cI = cG
	cJ = br
dX:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(bp == 2) != 0 {
		goto dY
	}
D:
	mp = m.G1
	if mp == 0 {
		goto dZ
	}
E:
	mz = m.G1
	if mz == 1 {
		g = y
		h = N
		i = e
		j = X
		k = W
		l = d
		n = 12
		goto a
	}
	goto aA
dI:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 20
	lP = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	lR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	lS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	lU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = lQ
	Y = lU
	eH = lR
	eI = lS
	cE = lT
	goto dJ
h:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = cO
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cK
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = cN
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 20
	goto E
dK:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	bp = l5
	goto dL
dM:
	l7 = m.G0
	eJ = l7 - 16
	m.G0 = eJ
	m.StepsLeft = b - 1
	l8 = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	cF = base.B2i32(l9 == 2)
	H = eJ
	goto dN
dO:
	if cF != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Y
	bq = H + 8
	goto dP
dQ:
	m.StepsLeft = b - 1
	mc = Fn11149(m, bq)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		cK = aE
		cL = Y
		cM = bq
		cN = cE
		cO = 0
		goto h
	}
	br = mc
	goto dR
dS:
	mf = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bs = mf
	goto dT
dU:
	m.StepsLeft = b - 1
	mh = Fn5091(m, 0, br, bs, aE, Y)
	a = m.M
	b = m.StepsLeft
	eL = 1
	mi = m.G1
	if mi == eL {
		cK = aE
		cL = Y
		cM = br
		cN = bs
		cO = eL
		goto h
	}
	cG = mh
	goto dV
dW:
	mk = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cG
	ml = *(*int32)(unsafe.Add(a, _consts[91]))
	cH = mk
	cI = ml
	cJ = H + 12
	goto dX
dY:
	eM = 1
	m.StepsLeft = b - 1
	mn = Fn11004(m, cH, cI, eM, cJ)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == eM {
		cK = cH
		cL = cI
		cM = cJ
		cN = bs
		cO = 2
		goto h
	}
	goto D
dZ:
	m.G0 = H + 16
	goto E
aB:
	cP = 0
	mB = m.G1
	if mB == 2 {
		goto d0
	}
	eO = cP
	eP = cP
d1:
	mI = m.G1
	if mI == 2 {
		goto d2
	}
	eQ = cP
d3:
	mP = m.G1
	if mP == 0 {
		goto d4
	}
	bt = eP
d5:
	mR = m.G1
	if mR == 0 {
		goto d6
	}
	cS = eO
	bu = bt
d7:
	mU = m.G1
	eS = 0
	if base.B2i32(mU == eS)|base.B2i32(eQ == eS) != 0 {
		goto d8
	}
	cT = cS
d9:
	mX = m.G1
	if mX == 0 {
		goto ea
	}
	eU = bu
eb:
	bv = eU
i:
	m0 = m.G1
	if m0 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	na = m.G1
	if na == 1 {
		g = y
		h = N
		i = e
		j = X
		k = W
		l = d
		n = 13
		goto a
	}
	eW = cU
	goto aC
d0:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 8
	mF = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(eN)))
	mH = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eO = mH
	eP = mG
	goto d1
ed:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bu
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = cS
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 8
	cU = 0
	goto j
d2:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	eQ = mO
	goto d3
d4:
	mQ = *(*int32)(unsafe.Add(a, _consts[93]))
	bt = mQ
	goto d5
d6:
	if bt != 0 {
		bv = bt
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[94]))
	if !(0 <= cQ) {
		cS = cQ
		bu = 0
		goto d7
	}
	eR = cQ & 16777215
	mS = *(*int32)(unsafe.Add(a, _consts[95]))
	if eR < mS {
		goto ee
	}
	cR = 0
ef:
	*(*int32)(unsafe.Add(a, _consts[93])) = cR
	cU = cR
	goto j
ee:
	mT = *(*int32)(unsafe.Add(a, uint32(eR<<4)+uint32(_consts[96])))
	cR = mT
	goto ef
d8:
	m.StepsLeft = b - 1
	mV = Fn4662(m)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto ed
	}
	cT = mV
	goto d9
ea:
	if cT < 0 {
		bv = bu
		goto i
	}
	eT = cT & 16777215
	mY = *(*int32)(unsafe.Add(a, _consts[95]))
	if mY <= eT {
		bv = 0
		goto i
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(eT<<4)+uint32(_consts[96])))
	eU = mZ
	goto eb
ec:
	cU = bv
	goto j
aE:
	nc = *(*int32)(unsafe.Add(a, _consts[92]))
	if nc == I {
		goto eg
	}
	cV = *(*int32)(unsafe.Add(a, _consts[97]))
	if cV != 0 {
		cX = cV
		goto F
	}
	eX = *(*int32)(unsafe.Add(a, _consts[98]))
	if eX < 0 {
		cX = cV
		goto F
	}
	eY = eX & 16777215
	nd = *(*int32)(unsafe.Add(a, _consts[95]))
	if eY < nd {
		goto eh
	}
	cW = 0
ei:
	*(*int32)(unsafe.Add(a, _consts[97])) = cW
	cX = cW
F:
	aG = cX
ej:
	switch aG {
	case 0, 2:
		goto G
	default:
	}
	if aG == I {
		goto G
	}
	cY = aG
	cZ = I
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cY
	e1 = cY
	e2 = cZ
	goto aF
G:
	if aG == I {
		goto el
	}
	eZ = 0
em:
	if W != 0 {
		goto en
	}
	e0 = eZ
eo:
	cY = e0
	cZ = 0
	goto ek
eg:
	aG = 0
	goto ej
eh:
	ne = *(*int32)(unsafe.Add(a, uint32(eY<<4)+uint32(_consts[96])))
	cW = ne
	goto ei
el:
	eZ = I
	goto em
en:
	e0 = I
	goto eo
aH:
	aH = e3
	goto aI
aJ:
	m.StepsLeft = b - 1
	nh = Fn10529(m, e, aH, d)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		g = bw
		h = bx
		i = e
		j = aH
		k = by
		l = d
		n = 14
		goto a
	}
	c0 = nh
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	nl = *(*int32)(unsafe.Add(a, _consts[92]))
	e9 = 0
	fa = nl
	goto aN
aO:
	bC = c1
	goto aP
aQ:
	m.StepsLeft = b - 1
	no = Fn10529(m, e, bC, aI)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		g = bz
		h = bA
		i = e
		j = bC
		k = bB
		l = aI
		n = 15
		goto a
	}
	fb = no
	goto aR
aS:
	aL = e
	goto aT
aU:
	c2 = 0
	ns = m.G1
	if ns == 2 {
		goto ep
	}
	O = aL
	aN = ab
	ac = Z
	fc = c2
	fd = c2
eq:
	nC = m.G1
	if nC == 2 {
		goto er
	}
	bD = c2
es:
	nJ = m.G1
	if nJ == 0 {
		goto et
	}
	bE = fc
	aO = fd
eu:
	nK = m.G1
	if nK == 0 {
		goto ev
	}
ew:
	nL = m.G1
	if ac != 0 {
		goto ex
	}
	ff = 1
ey:
	c3 = 0
	nM = m.G1
	if base.B2i32(nM == c3)|base.B2i32(bD == c3) != 0 {
		goto ez
	}
	fg = c3
eA:
	if fg != 0 {
		goto eB
	}
	aP = ac
eC:
	nP = m.G1
	if nP == 0 {
		goto eD
	}
	bF = O
	c4 = aP
eE:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(bD == 1) != 0 {
		goto eF
	}
eG:
	nU = m.G1
	if nU == 0 {
		goto eH
	}
	aQ = bF
	c5 = c4
H:
	nV = m.G1
	if nV == 0 {
		goto eI
	}
	fk = c5
eJ:
	bG = aQ
	aR = fk
I:
	nW = m.G1
	if nW == 0 {
		goto eK
	}
	fm = bG
	fn = aR
eL:
	nX = m.G1
	if nX == 0 {
		goto eM
	}
	c7 = fm
eN:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(bD == 2) != 0 {
		goto eO
	}
eP:
	n1 = m.G1
	if n1 == 0 {
		goto eQ
	}
J:
	ob = m.G1
	if ob == 1 {
		g = Z
		h = aa
		i = aL
		j = aJ
		k = aK
		l = ab
		n = 16
		goto a
	}
	goto aV
ep:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 20
	nw = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(aM)))
	ny = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	O = nx
	aN = ny
	ac = nz
	fc = nB
	fd = nA
	goto eq
k:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = da
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = c8
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = bE
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 20
	goto J
er:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 4
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	bD = nI
	goto es
et:
	fe = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = fe & 4
	aO = fe
	goto eu
ev:
	if aa != 0 {
		aQ = O
		c5 = ac
		goto H
	}
	if aO&5 != 1 {
		aQ = O
		c5 = ac
		goto H
	}
	goto ew
ex:
	ff = nL
	goto ey
ez:
	fg = ff
	goto eA
eB:
	m.StepsLeft = b - 1
	nN = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		c8 = O
		c9 = ac
		da = 0
		goto k
	}
	aP = nN
	goto eC
eD:
	nQ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	if nQ != 1 {
		fi = aP
		goto K
	}
	m.StepsLeft = b - 1
	fh = Fn4605(m, aP)
	a = m.M
	b = m.StepsLeft
	if fh != 0 {
		fi = fh
		goto K
	}
	bG = O
	aR = base.B2i32(aN&32512 == 0)
	goto I
K:
	nR = *(*int32)(unsafe.Add(a, _consts[17]))
	bF = nR
	c4 = fi
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn5083(m, bF, 25275710, 0)
	a = m.M
	b = m.StepsLeft
	fj = 1
	nT = m.G1
	if nT == fj {
		c8 = bF
		c9 = c4
		da = fj
		goto k
	}
	goto eG
eH:
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	c6 = base.B2i32(aN&32512 == 0)
	if aN&32512 == 0 {
		bG = aQ
		aR = c6
		goto I
	}
	if bE != 0 {
		fm = aQ
		fn = c6
		goto eL
	}
	fk = c6
	goto eJ
eK:
	if aR != 0 {
		goto L
	}
	if bE != 0 {
		goto L
	}
	fl = aO | 4096
eR:
	*(*int32)(unsafe.Add(a, uint32(bG))) = fl
eS:
	goto J
L:
	if aR == 0 {
		goto eS
	}
	fl = aO & -4097
	goto eR
eM:
	nY = *(*int32)(unsafe.Add(a, _consts[17]))
	c7 = nY
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn5083(m, c7, 25275919, 0)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		c8 = c7
		c9 = fn
		da = 2
		goto k
	}
	goto eP
eQ:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(p+76))) = ab
	*(*int32)(unsafe.Add(a, uint32(p+72))) = aa
	*(*int32)(unsafe.Add(a, uint32(p+68))) = Z
	od = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(p+80))) = od
	fo = p + 84
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bH = fo
	bI = base.B2i32(fp == 0)
	bJ = fp
	goto aX
aY:
	fq = oe
	goto aZ
a0:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(f == 17) != 0 {
		goto eT
	}
eU:
	o0 = m.G1
	if o0 == 0 {
		goto eV
	}
eW:
	goto a1
eT:
	ad = 0
	og = m.G1
	if og == 2 {
		goto eX
	}
	q = bJ
	fr = ad
	db = ad
	fs = ad
	ft = ad
	fu = ad
eY:
	or = m.G1
	if or == 2 {
		goto eZ
	}
	fv = ad
e0:
	oy = m.G1
	if oy == 0 {
		goto e1
	}
	dc = fr
	fz = db
	dd = fu
e2:
	oC = m.G1
	if oC == 0 {
		goto e3
	}
	fA = dc
	fB = fz
	bK = ft
e4:
	aT = fA
	de = fB
	fC = fs
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = m.G1
	if oD == 0 {
		goto e6
	}
	df = fC
e7:
	oG = m.G1
	fD = 0
	if base.B2i32(oG == fD)|base.B2i32(fv == fD) != 0 {
		goto e8
	}
e9:
	oI = m.G1
	if oI == 0 {
		goto fa
	}
M:
	oM = m.G1
	if oM == 0 {
		goto fb
	}
N:
	oZ = m.G1
	if oZ == 1 {
		g = bH
		h = bI
		i = aL
		j = aJ
		k = aK
		l = bJ
		n = 17
		goto a
	}
	goto eU
eX:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 24
	ok = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(ae)))
	om = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	on = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	op = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	oq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	q = ol
	fr = oq
	db = om
	fs = on
	ft = oo
	fu = op
	goto eY
fc:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = 0
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dd
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 24
	goto N
eZ:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 4
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	fv = ox
	goto e0
e1:
	oz = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if oz != 0 {
		goto fd
	}
	fx = db
fe:
	fy = q + 60
	oB = *(*int32)(unsafe.Add(a, uint32(fy)))
	dc = base.B2i32(oB <= 0)
	fz = fx
	dd = fy
	goto e2
fd:
	oA = *(*int32)(unsafe.Add(a, uint32(q+16)))
	fw = *(*int32)(unsafe.Add(a, uint32(q+24)))
	m.StepsLeft = b - 1
	Fn5847(m, oA, fw)
	a = m.M
	b = m.StepsLeft
	fx = fw
	goto fe
e3:
	if dc != 0 {
		goto M
	}
	fA = 16
	fB = 0
	bK = q + 48
	goto e4
e6:
	oE = *(*int32)(unsafe.Add(a, uint32(bK)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+aT-16)))
	df = oF
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn10509(m, df)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		goto fc
	}
	goto e9
fa:
	oJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	fE = oJ + aT
	fF = *(*int32)(unsafe.Add(a, uint32(fE-12)))
	oK = *(*int32)(unsafe.Add(a, uint32(fE)))
	m.StepsLeft = b - 1
	Fn5847(m, fF, oK-fF)
	a = m.M
	b = m.StepsLeft
	dg = de + 1
	fG = *(*int32)(unsafe.Add(a, uint32(dd)))
	oL = base.B2i32(dg < fG)
	if dg < fG {
		aT = aT + 24
		de = dg
		fC = oL
		goto e5
	}
	goto M
fb:
	oN = *(*int32)(unsafe.Add(a, uint32(q+44)))
	fH = *(*int32)(unsafe.Add(a, uint32(q+32)))
	m.StepsLeft = b - 1
	Fn5847(m, fH, oN-fH)
	a = m.M
	b = m.StepsLeft
	oO = *(*int32)(unsafe.Add(a, uint32(q+48)))
	oP = *(*int32)(unsafe.Add(a, uint32(q+56)))
	m.StepsLeft = b - 1
	Fn5847(m, oO, oP*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, q, 108)
	a = m.M
	b = m.StepsLeft
	goto N
eV:
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	goto eW
a2:
	fI = p + 88
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	if fJ != 0 {
		goto ff
	}
fg:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(p+100))) = fK
	*(*int64)(unsafe.Add(a, uint32(p+92))) = 0
	fL = p + 104
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	dh = fL
	di = base.B2i32(fM == fK)
	dj = fM
	goto a3
ff:
	o2 = *(*int32)(unsafe.Add(a, uint32(p+100)))
	m.StepsLeft = b - 1
	Fn5847(m, fJ, o2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	goto fg
a4:
	fN = o3
	goto a5
a6:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(f == 18) != 0 {
		goto fh
	}
fi:
	pP = m.G1
	if pP == 0 {
		goto fj
	}
fk:
	goto a7
fh:
	ag = 0
	o5 = m.G1
	if o5 == 2 {
		goto fl
	}
	r = dj
	fO = ag
	dk = ag
	fP = ag
	fQ = ag
	fR = ag
fm:
	pg = m.G1
	if pg == 2 {
		goto fn
	}
	fS = ag
fo:
	pn = m.G1
	if pn == 0 {
		goto fp
	}
	dl = fO
	fW = dk
	dm = fR
fq:
	pr = m.G1
	if pr == 0 {
		goto fr
	}
	fX = dl
	fY = fW
	bL = fQ
fs:
	aU = fX
	dn = fY
	fZ = fP
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ps = m.G1
	if ps == 0 {
		goto fu
	}
	do = fZ
fv:
	pv = m.G1
	f0 = 0
	if base.B2i32(pv == f0)|base.B2i32(fS == f0) != 0 {
		goto fw
	}
fx:
	px = m.G1
	if px == 0 {
		goto fy
	}
O:
	pB = m.G1
	if pB == 0 {
		goto fz
	}
P:
	pO = m.G1
	if pO == 1 {
		g = dh
		h = di
		i = aL
		j = aJ
		k = aK
		l = dj
		n = 18
		goto a
	}
	goto fi
fl:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 24
	o9 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(ah)))
	pb = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	pf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	r = pa
	fO = pf
	dk = pb
	fP = pc
	fQ = pd
	fR = pe
	goto fm
fA:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = 0
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = dm
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 24
	goto P
fn:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	fS = pm
	goto fo
fp:
	po = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if po != 0 {
		goto fB
	}
	fU = dk
fC:
	fV = r + 60
	pq = *(*int32)(unsafe.Add(a, uint32(fV)))
	dl = base.B2i32(pq <= 0)
	fW = fU
	dm = fV
	goto fq
fB:
	pp = *(*int32)(unsafe.Add(a, uint32(r+16)))
	fT = *(*int32)(unsafe.Add(a, uint32(r+24)))
	m.StepsLeft = b - 1
	Fn5847(m, pp, fT)
	a = m.M
	b = m.StepsLeft
	fU = fT
	goto fC
fr:
	if dl != 0 {
		goto O
	}
	fX = 16
	fY = 0
	bL = r + 48
	goto fs
fu:
	pt = *(*int32)(unsafe.Add(a, uint32(bL)))
	pu = *(*int32)(unsafe.Add(a, uint32(pt+aU-16)))
	do = pu
	goto fv
fw:
	m.StepsLeft = b - 1
	Fn10509(m, do)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto fA
	}
	goto fx
fy:
	py = *(*int32)(unsafe.Add(a, uint32(bL)))
	f1 = py + aU
	f2 = *(*int32)(unsafe.Add(a, uint32(f1-12)))
	pz = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.StepsLeft = b - 1
	Fn5847(m, f2, pz-f2)
	a = m.M
	b = m.StepsLeft
	dp = dn + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(dm)))
	pA = base.B2i32(dp < f3)
	if dp < f3 {
		aU = aU + 24
		dn = dp
		fZ = pA
		goto ft
	}
	goto O
fz:
	pC = *(*int32)(unsafe.Add(a, uint32(r+44)))
	f4 = *(*int32)(unsafe.Add(a, uint32(r+32)))
	m.StepsLeft = b - 1
	Fn5847(m, f4, pC-f4)
	a = m.M
	b = m.StepsLeft
	pD = *(*int32)(unsafe.Add(a, uint32(r+48)))
	pE = *(*int32)(unsafe.Add(a, uint32(r+56)))
	m.StepsLeft = b - 1
	Fn5847(m, pD, pE*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, r, 108)
	a = m.M
	b = m.StepsLeft
	goto P
fj:
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	goto fk
a8:
	*(*int32)(unsafe.Add(a, uint32(p+112))) = 0
	m.G0 = c + 80
	goto a9
}
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bW, bX, bY, bZ, b0, f, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, g, d, c, E, T, l, a8, a9 int32
	var U, aE, V, W, ba, O, bb, J, K, ci, cj, ck, cl, cm, cn, co int32
	var j, cp, cq, bc, bd, cr, cs, X, ag, F, L, ct, be, bf, cu, cv int32
	var bg, cw, ah, ai, cx, cy, cz, aF, aG, aj, cA, cB, bh, cC, B, cD int32
	var cE, bi, bj, bk, aH, cF, cG, bl, cH, cI, ak, al, aI, am, an, cJ int32
	var bm, cK, cL, Y, cM, aJ, aK, cN, cO, Z, ao, ap, aq, aL, cP, bn int32
	var cQ, cR, aa, cS, aM, aN, cT, bo, bp, bq, br, bs, bt, bu, h, aO int32
	var aP, aQ, cU, bv, cV, cW, ar, as, I, cX, bw, cY, cZ, ab, c0, bx int32
	var aR, by, bz, c1, c2, bA, bB, bC, c3, c4, c5, e, aS, C, at, D int32
	var ac, G, c6, bD, bE, c7, c8, H, c9, aT, da, au, aU, db, dc, dd int32
	var de, df, bF, dg, dh, av, aV, P, Q, di, bG, bH, dj, dk, R, dl int32
	var aW, bI, aX, aY, dm, dn, bJ, do, aw, ad, ax, dp, bK, dq, dr, ae int32
	var ds, aZ, dt, du, ay, az, a0, dv, bL, dw, dx, af, dy, a1, bM, bN int32
	var a2, a3, a4, dz, dA, bO, bP, dB, dC, dD, dE, aA, aB, aC, aD, dF int32
	var bQ, dG, dH, N, dI, a5, dJ, dK, a6, a7, bR, dL, bS, dM, dN, S int32
	var dO, bT, bU, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, dP, dQ, dR, dS, dT, dU, i, dV, dW, dX int32
	var bV int64
	k = 0
	bW = m.G1
	if bW == 2 {
		goto d
	}
	g = l0
	d = l1
	c = l2
	E = l3
	T = l4
	l = l5
	a8 = k
	a9 = k
	U = k
	aE = k
	V = k
	W = k
	ba = k
	O = k
	bb = k
	J = k
	K = k
e:
	ci = m.G1
	if ci == 2 {
		goto f
	}
	j = k
g:
	cp = m.G1
	if cp == 0 {
		goto h
	}
	X = a8
	ag = a9
	F = ba
	L = bb
i:
	ct = m.G1
	be = 0
	if base.B2i32(ct == be)|base.B2i32(j == be) != 0 {
		goto j
	}
k:
	cv = m.G1
	if cv == 0 {
		goto l
	}
	ah = ag
	ai = aE
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	aG = X
	aj = ah
o:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	B = ai
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	ak = aG
	al = aj
	aI = U
	am = V
	an = W
s:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	Y = aI
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	Z = ak
	ao = al
	ap = Y
	aq = am
	aL = O
w:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(j == 3) != 0 {
		goto x
	}
	aa = ap
y:
	cS = m.G1
	if cS == 0 {
		goto z
	}
	bp = Z
	bq = ao
	br = aq
A:
	bs = bp
	bt = bq
	bu = aa
	h = B
	aO = br
	aP = an
	aQ = aL
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	ar = bs
	as = bt
	I = bu
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
	ab = aO
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	e = ar
	aS = as
	C = ab
	at = aP
	D = aQ
	ac = J
	G = K
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(j == 5) != 0 {
		goto I
	}
	H = F
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	au = aS
	aU = at
L:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 6) != 0 {
		goto M
	}
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	av = l
	aV = au
	P = aU
	Q = ac
P:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 7) != 0 {
		goto Q
	}
	R = av
R:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	aX = aV
	aY = I
T:
	dm = m.G1
	if dm == 0 {
		goto U
	}
	aw = R
	ad = aX
	ax = aY
V:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 8) != 0 {
		goto W
	}
	ae = aw
X:
	ds = m.G1
	if ds == 0 {
		goto Y
	}
	ay = ae
	az = ax
	a0 = H
Z:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 9) != 0 {
		goto aa
	}
	af = ay
ab:
	dy = m.G1
	if dy == 0 {
		goto ac
	}
	bM = az
ad:
	bN = af
	a2 = ad
	a3 = bM
	a4 = a0
ae:
	dz = m.G1
	if dz == 0 {
		goto af
	}
	aA = d
	aB = bN
	aC = P
	aD = Q
ag:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 10) != 0 {
		goto ah
	}
	N = aA
ai:
	dI = m.G1
	if dI == 0 {
		goto aj
	}
	a6 = N
	a7 = c
	bR = a3
ak:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(j == 11) != 0 {
		goto al
	}
	S = g
am:
	dO = m.G1
	if dO == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
d:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 68
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = b1
	d = ch
	c = b2
	E = b3
	T = b4
	l = b5
	a8 = b7
	a9 = b6
	U = b8
	aE = b9
	V = ca
	W = cb
	ba = cc
	O = cd
	bb = ce
	J = cf
	K = cg
	goto e
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = A
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = z
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 68
	m.StepsLeft = b
	return
f:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	j = co
	goto g
h:
	cq = m.G0
	bc = cq - 32
	m.G0 = bc
	bd = d + 2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	cs = *(*int32)(unsafe.Add(a, uint32(d+16)))
	X = bd
	ag = cs
	F = cr
	L = bc
	goto i
j:
	bf = 0
	m.StepsLeft = b - 1
	Fn6828(m, g, ag, E, bf, l)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		n = d
		o = c
		p = l
		q = X
		r = ag
		s = U
		t = aE
		u = V
		v = W
		w = F
		x = O
		y = J
		z = K
		A = bf
		goto a
	}
	goto k
l:
	bg = 0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ah = base.B2i32(cw&4 == bg)
	ai = bg
	goto m
n:
	if ah != 0 {
		bs = X
		bt = ah
		bu = U
		h = ai
		aO = V
		aP = W
		aQ = O
		goto B
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cy&16 != 0 {
		goto ap
	}
	aF = 0
aq:
	aG = aF
	aj = aF + 44
	goto o
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aF = cz
	goto aq
p:
	m.StepsLeft = b - 1
	cB = Fn6784(m, aj, 36)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cC = m.G1
	if cC == bh {
		n = d
		o = c
		p = l
		q = aG
		r = aj
		s = U
		t = ai
		u = V
		v = W
		w = F
		x = O
		y = J
		z = K
		A = bh
		goto a
	}
	B = cB
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	cE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bi = cE + 68
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk
	aH = B + 32
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cG = cF & 192
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cG)
	bV = 4294967295
	*(*int64)(unsafe.Add(a, uint32(B+24))) = bV
	*(*int64)(unsafe.Add(a, uint32(B+16))) = bV
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bj
	bl = c + 4
	cH = *(*int32)(unsafe.Add(a, uint32(bl)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cI
	al = cH
	aI = aH
	am = bl
	an = bk
	goto s
t:
	bm = 0
	m.StepsLeft = b - 1
	cK = Fn6780(m, g, ak, al, 18, bm, bm)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		n = d
		o = c
		p = l
		q = ak
		r = al
		s = aI
		t = B
		u = am
		v = an
		w = F
		x = O
		y = J
		z = K
		A = 2
		goto a
	}
	Y = cK
	goto u
v:
	aJ = E + 12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Y
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = Y
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = B
	Z = aJ
	ao = L + 16
	ap = cN
	aq = cO
	aL = aK
	goto w
x:
	bn = 1
	m.StepsLeft = b - 1
	cQ = Fn6783(m, g, aq, ap, 82, bn, ao)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == bn {
		n = d
		o = c
		p = l
		q = Z
		r = ao
		s = ap
		t = B
		u = aq
		v = an
		w = F
		x = aL
		y = J
		z = K
		A = 3
		goto a
	}
	aa = cQ
	goto y
z:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = aa
	aN = B + 28
	cT = *(*int32)(unsafe.Add(a, uint32(aN)))
	bo = cT + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo
	bp = aN
	bq = bo
	br = aM
	goto A
C:
	bv = c + 4
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = cW
	as = cV
	I = bv
	goto D
E:
	bw = 0
	m.StepsLeft = b - 1
	cY = Fn6780(m, g, ar, as, 18, bw, bw)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		n = d
		o = c
		p = l
		q = ar
		r = as
		s = I
		t = h
		u = aO
		v = aP
		w = F
		x = aQ
		y = J
		z = K
		A = 4
		goto a
	}
	ab = cY
	goto F
G:
	bx = 8
	aR = E + 12
	by = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(ab+bx))) = by
	*(*int32)(unsafe.Add(a, uint32(aR))) = ab
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(by+bz))) = ab
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = *(*int32)(unsafe.Add(a, uint32(I)))
	bA = 2
	bB = int32(uint32(F)>>(uint(bA)%32)) & bx
	bC = l + 84
	c3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c3+c4<<(uint(bA)%32)-bz)))
	e = aR
	aS = bB
	C = bC
	at = c5
	D = bB | 1
	ac = c2
	G = c1
	goto H
I:
	bD = 1
	bE = 0
	m.StepsLeft = b - 1
	c7 = Fn6847(m, g, G, ac, at, bD, bE, D, bE)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bD {
		n = d
		o = c
		p = l
		q = e
		r = aS
		s = I
		t = h
		u = C
		v = at
		w = F
		x = D
		y = ac
		z = G
		A = 5
		goto a
	}
	H = c7
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = H
	da = *(*int32)(unsafe.Add(a, uint32(d+56)))
	au = da
	aU = aT
	goto L
M:
	m.StepsLeft = b - 1
	Fn6828(m, g, au, E, 0, l)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		n = d
		o = c
		p = l
		q = e
		r = au
		s = I
		t = h
		u = C
		v = aU
		w = H
		x = D
		y = ac
		z = G
		A = 6
		goto a
	}
	goto N
O:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	dg = *(*int32)(unsafe.Add(a, uint32(d+44)))
	dh = *(*int32)(unsafe.Add(a, uint32(bF+dg<<2-4)))
	av = dh
	aV = bF
	P = df
	Q = de
	goto P
Q:
	bG = 0
	bH = 1
	m.StepsLeft = b - 1
	dj = Fn6847(m, g, Q, P, av, 3, bG, bH, bG)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == bH {
		n = d
		o = c
		p = av
		q = e
		r = aV
		s = I
		t = h
		u = C
		v = P
		w = H
		x = D
		y = Q
		z = G
		A = 7
		goto a
	}
	R = dj
	goto R
S:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	bI = aW + 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = R
	aX = bI
	aY = aW
	goto T
U:
	if T != 0 {
		bN = R
		a2 = aX
		a3 = aY
		a4 = H
		goto ae
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = c + 4
	do = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aw = do
	ad = dn
	ax = bJ
	goto V
W:
	bK = 0
	m.StepsLeft = b - 1
	dq = Fn6780(m, g, ad, aw, 57, bK, bK)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		n = d
		o = c
		p = aw
		q = e
		r = ad
		s = ax
		t = h
		u = C
		v = P
		w = H
		x = D
		y = Q
		z = G
		A = 8
		goto a
	}
	ae = dq
	goto X
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = aZ
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = ae
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	ay = dt
	az = du
	a0 = aZ
	goto Z
aa:
	bL = 1
	m.StepsLeft = b - 1
	dw = Fn6783(m, g, az, ay, 59, bL, L)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == bL {
		n = d
		o = c
		p = ay
		q = e
		r = ad
		s = az
		t = h
		u = C
		v = P
		w = a0
		x = D
		y = Q
		z = G
		A = 9
		goto a
	}
	af = dw
	goto ab
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(a1+4))) = af
	bM = a1
	goto ad
af:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = 4
	bP = c + bO
	dB = *(*int32)(unsafe.Add(a, uint32(bP)))
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	dD = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dE = *(*int32)(unsafe.Add(a, uint32(dC+dD<<2-bO)))
	aA = dE
	aB = bP
	aC = dB
	aD = dA
	goto ag
ah:
	bQ = 0
	m.StepsLeft = b - 1
	dG = Fn6847(m, g, aD, aC, aA, 3, bQ, D, bQ)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		n = aA
		o = c
		p = aB
		q = e
		r = a2
		s = a3
		t = h
		u = C
		v = aC
		w = a4
		x = D
		y = aD
		z = G
		A = 10
		goto a
	}
	N = dG
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = N
	if T == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = h
	*(*int32)(unsafe.Add(a, uint32(h+8))) = N
	*(*int32)(unsafe.Add(a, uint32(E+12))) = h
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	a6 = dK
	a7 = dJ
	bR = a5
	goto ak
al:
	bS = 0
	m.StepsLeft = b - 1
	dM = Fn6780(m, g, a7, a6, 9, bS, bS)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		n = a6
		o = a7
		p = aB
		q = e
		r = a2
		s = bR
		t = h
		u = C
		v = aC
		w = a4
		x = D
		y = aD
		z = G
		A = 11
		goto a
	}
	S = dM
	goto am
an:
	bT = E + 12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = bU
	*(*int32)(unsafe.Add(a, uint32(bT))) = S
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = S
	if T != 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S+4))) = h
	*(*int32)(unsafe.Add(a, uint32(h+8))) = S
	*(*int32)(unsafe.Add(a, uint32(E+12))) = h
c:
	m.G0 = L + 32
	goto ao
}
func Fn7352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, eW, eX, eY, eZ, e0, w, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, g, c, cN, U, aD, L, cO, x, d, h, fb, fc, fd, fe, ff int32
	var fg, fh, i, fi, cP, cQ, aE, e, fj, cR, fk, cS, aF, fl, fm, fn int32
	var fo, fp, bB, fq, fr, fs, aG, bC, cT, ft, fu, fv, fw, fx, fy, fz int32
	var cU, fA, fB, bD, fC, cV, cW, fD, fE, cX, fF, fG, fH, fI, fJ, fK int32
	var fL, bE, fM, fN, fO, cY, fP, bF, fQ, cZ, fR, c0, aH, y, fS, c1 int32
	var aj, fT, c2, ak, c3, c4, fU, bG, al, aI, bH, aJ, fV, bI, fW, fX int32
	var fY, fZ, f0, aK, f1, f2, f3, f4, aL, bJ, c5, c6, f5, f6, f7, f8 int32
	var f9, ga, gb, c7, gc, gd, ge, bK, bL, gf, c8, gg, gh, c9, gi, gj int32
	var gk, gl, gm, gn, gp, aM, gq, gr, gs, da, db, gt, bM, gu, bN, gv int32
	var dc, aN, aO, N, aP, gw, dd, gx, V, aQ, aR, gy, de, aS, gz, df int32
	var dg, gA, W, am, aT, gB, bO, gC, gD, gE, gF, gG, aU, gH, gI, gJ int32
	var gK, aV, bP, dh, di, gL, gM, gN, gO, gP, gQ, gR, dj, gS, gT, gU int32
	var bQ, bR, gV, dk, gW, gX, dl, gY, gZ, g0, g1, g2, g3, g4, aW, g5 int32
	var g6, g7, dm, g8, bS, g9, ha, bT, hb, dn, v, bU, aX, do, hc, dp int32
	var bV, bW, bX, bY, f, an, aY, C, hd, dq, he, bZ, hf, hg, hh, hi int32
	var hj, b0, hk, hl, hm, ao, dr, ds, hn, ho, hp, hq, hr, hs, ht, dt int32
	var hu, du, hv, aZ, a0, hw, dv, b1, hx, hy, O, hz, b2, dw, hA, dx int32
	var dy, hB, hC, hD, hE, hF, hG, b3, hH, hI, hJ, dz, hK, dA, hL, hM int32
	var dB, b4, a1, hN, hO, X, E, hP, hQ, hR, hS, hT, hU, a2, hV, hW int32
	var hX, hY, a3, b5, b6, b7, hZ, h0, h1, h2, h3, h4, h5, h6, dC, dD int32
	var h7, h8, dE, h9, ia, ib, ic, id, ie, ig, a4, ih, ii, ij, dF, ik int32
	var D, il, im, a5, in, b8, io, ip, iq, ir, is, dG, it, iu, a6, dH int32
	var iv, iw, ix, iy, iz, iA, iB, dI, iC, dJ, P, dK, iD, iE, iF, dL int32
	var iG, iH, b9, iI, dM, iJ, iK, iL, iM, iN, iO, iP, dN, iQ, iR, iS int32
	var dO, iT, dP, iU, iV, ca, dQ, iW, Q, a7, ap, iX, cb, iY, iZ, i0 int32
	var i1, i2, a8, i3, i4, i5, i6, a9, cc, dR, dS, i7, i8, i9, ja, jb int32
	var jc, jd, dT, je, jf, jg, cd, ce, jh, dU, ji, jj, dV, jk, jl, jm int32
	var jn, jo, jp, jq, ba, jr, js, jt, dW, ju, Y, jv, cf, dX, dY, jw int32
	var jx, dZ, bb, cg, bc, jy, jz, jA, d0, jB, ch, bd, jC, d1, jD, d2 int32
	var d3, d4, be, z, aq, bf, ar, as, jE, d5, jF, d6, jG, jH, ci, jI int32
	var bg, jJ, d7, d8, jK, jL, bh, d9, ea, eb, ec, ed, ee, cj, at, bi int32
	var bj, bk, bl, bm, jM, ef, u, eg, ck, bn, F, G, H, I, jN, bo int32
	var jO, eh, jP, cl, jQ, jR, jS, jT, jU, cm, jV, jW, jX, au, ei, ej int32
	var jY, jZ, j0, j1, j2, j3, j4, ek, j5, el, j6, bp, bq, j7, em, cn int32
	var j8, j9, R, ka, co, en, kb, eo, ep, kc, kd, ke, kf, kg, kh, cp int32
	var ki, kj, kk, eq, kl, er, km, kn, es, cq, br, ko, kp, J, K, kq int32
	var kr, ks, kt, ku, kv, bs, kw, kx, ky, kz, bt, cr, cs, ct, kA, kB int32
	var kC, kD, kE, kF, kG, kH, et, eu, kI, kJ, ev, kK, kL, kM, kN, kO int32
	var kP, kQ, bu, kR, kS, kT, ew, kU, S, kV, ex, ey, bv, kW, cu, kX int32
	var kY, kZ, k0, k1, ez, k2, k3, bw, eA, k4, k5, k6, k7, k8, k9, la int32
	var eB, lb, eC, T, eD, lc, ld, le, eE, lf, lg, cv, lh, eF, li, lj int32
	var lk, ll, lm, ln, lo, eG, lp, lq, lr, eH, ls, eI, lt, cw, bx, eJ int32
	var eK, eL, eM, av, aw, ax, ay, Z, az, aA, aB, aC, lu, eN, cx, cy int32
	var cz, cA, cB, cC, cD, cE, lv, lw, by, lx, ly, lz, eO, eP, cF, cG int32
	var cH, cI, cJ, cK, cL, lA, lB, bz, bA, lC, lD, lE, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, lF, eQ, lG, lH, lI, lJ, lK, lL, lM, eR, lN int32
	var lO, lP, lQ, lR, lS, lT, eS, lU, lV, cM, lW, eT, eU, lX, lY, lZ int32
	var l2, l3, l4, l5, eV, l6, l7, l8, l9, ma, mb, mc, j, k, l, n int32
	var o, p, q, r, s, t, md, me, mf, mg, mh, mi, A, mj, mk, ml int32
	B = 0
	eW = m.G1
	if eW == 2 {
		goto r
	}
	g = l0
	c = l1
	cN = B
	U = B
	aD = B
	L = B
	cO = B
	x = B
	d = B
	h = B
s:
	fb = m.G1
	if fb == 2 {
		goto t
	}
	i = B
u:
	fi = m.G1
	if fi == 0 {
		goto v
	}
	aE = cN
	e = cO
w:
	fj = m.G1
	if g != 0 {
		goto x
	}
	cR = 1
y:
	if cR != 0 {
		goto z
	}
	cZ = aD
A:
	fR = m.G1
	if fR == 0 {
		goto B
	}
	aH = aE
	y = cZ
C:
	fS = m.G1
	if fS == 0 {
		goto D
	}
	al = aH
	aI = U
	bH = y
	aJ = L
E:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	bM = bH
G:
	gu = m.G1
	if gu == 0 {
		goto H
	}
	aN = al
	aO = aI
	N = bM
	aP = aJ
d:
	gw = m.G1
	if gw == 0 {
		goto I
	}
	V = aN
	aQ = aO
	aR = aP
J:
	gy = m.G1
	if gy == 0 {
		goto K
	}
	aS = aR
L:
	gz = m.G1
	if gz == 0 {
		goto M
	}
	W = V
	am = aQ
	aT = aS
N:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
	bS = N
P:
	g9 = m.G1
	if g9 == 0 {
		goto Q
	}
	v = W
	bU = am
	aX = bS
	do = aT
R:
	hc = m.G1
	if hc == 0 {
		goto S
	}
	f = g
	an = bU
	aY = do
	C = x
T:
	hd = m.G1
	if hd|aY == 0 {
		goto U
	}
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(i == 3) != 0 {
		goto V
	}
	dA = an
W:
	hL = m.G1
	if hL == 0 {
		goto X
	}
	dB = aX
Y:
	b4 = dA
	a1 = dB
Z:
	hN = m.G1
	if hN == 0 {
		goto aa
	}
	X = b4
	E = aY
ab:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
	D = a1
ad:
	il = m.G1
	if il == 0 {
		goto ae
	}
	a5 = X
af:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(i == 5) != 0 {
		goto ag
	}
	dP = a5
ah:
	iU = m.G1
	if iU == 0 {
		goto ai
	}
	Q = dP
	a7 = E
	ap = h
aj:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(i == 6) != 0 {
		goto ak
	}
	Y = D
al:
	jv = m.G1
	if jv == 0 {
		goto am
	}
	bb = v
	cg = a7
	bc = C
an:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
	d0 = bb
ap:
	jB = m.G1
	if jB == 0 {
		goto aq
	}
	ch = d0
	bd = cg
ar:
	jC = m.G1
	if jC == 0 {
		goto as
	}
	be = ch
	z = Q
	aq = bd
	bf = bc
	ar = d
	as = ap
at:
	jE = m.G1
	if aq != 0 {
		goto au
	}
	d5 = 1
av:
	if d5 != 0 {
		goto aw
	}
	bg = ar
ax:
	jJ = m.G1
	if jJ == 0 {
		goto ay
	}
	ec = f
	ed = be
	ee = bf
az:
	cj = ec
	at = ed
	bi = z
	bj = aq
	bk = ee
	bl = bg
	bm = as
e:
	jM = m.G1
	if jM == 0 {
		goto aA
	}
	u = cj
	eg = at
	ck = bi
	bn = Y
	F = bj
	G = bk
	H = bl
	I = bm
aB:
	jN = m.G1
	if jN != 0 {
		goto aC
	}
	bo = base.B2i32(u+1073741824 < 0)
aD:
	jO = m.G1
	if bo|jO == 0 {
		goto aE
	}
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(i == 9) != 0 {
		goto aF
	}
	er = bo
aG:
	km = m.G1
	if km == 0 {
		goto aH
	}
	es = bn
aI:
	cq = er
	br = es
aJ:
	ko = m.G1
	if ko == 0 {
		goto aK
	}
	J = cq
	K = ck
aL:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 10) != 0 {
		goto aM
	}
	S = br
aN:
	kV = m.G1
	if kV == 0 {
		goto aO
	}
	bv = c
aP:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(i == 11) != 0 {
		goto aQ
	}
	eI = bv
aR:
	lt = m.G1
	if lt == 0 {
		goto aS
	}
	eK = u
	eL = eI
	eM = S
aT:
	av = eK
	aw = eL
	ax = J
	ay = K
	Z = eM
	az = F
	aA = G
	aB = H
	aC = I
c:
	lu = m.G1
	if lu == 0 {
		goto aU
	}
	eN = av
	cx = aw
	cy = ax
	cz = ay
	cA = Z
	cB = az
	cC = aA
	cD = aB
	cE = aC
aV:
	lv = m.G1
	if lv == 0 {
		goto aW
	}
	by = eN
aX:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(i == 12) != 0 {
		goto aY
	}
aZ:
	lz = m.G1
	if lz == 0 {
		goto a0
	}
	eO = by
	eP = cx
	cF = cy
	cG = cz
	cH = cA
	cI = cB
	cJ = cC
	cK = cD
	cL = cE
a1:
	lA = m.G1
	if lA == 0 {
		goto a2
	}
	bz = eO
	bA = eP
a3:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(i == 13) != 0 {
		goto a4
	}
a5:
	lE = m.G1
	if lE == 0 {
		goto a6
	}
	aa = bz
	ab = bA
	ac = cF
	ad = cG
	ae = cH
	af = cI
	ag = cJ
	ah = cK
	ai = cL
b:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(i == 14) != 0 {
		goto a7
	}
a8:
	mc = m.G1
	if mc == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 40
	e0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = e1
	c = fa
	cN = e2
	U = e3
	aD = e4
	L = e5
	cO = e6
	x = e7
	d = e8
	h = e9
	goto s
a:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = t
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = s
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 40
	m.StepsLeft = b
	return 0
t:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	i = fh
	goto u
v:
	cP = m.G0
	cQ = cP - 32
	m.G0 = cQ
	aE = cP
	e = cQ
	goto w
x:
	cR = fj
	goto y
z:
	fk = m.G1
	cS = 0
	if base.B2i32(fk == cS)|base.B2i32(i == cS) != 0 {
		goto ba
	}
	bF = aD
bb:
	fQ = m.G1
	if fQ == 0 {
		av = g
		aw = c
		ax = aE
		ay = U
		Z = bF
		az = L
		aA = x
		aB = d
		aC = h
		goto c
	}
	cZ = bF
	goto A
ba:
	aF = 0
	fl = m.G1
	if fl == 2 {
		goto bc
	}
	aG = aF
	bC = aF
	cT = aF
bd:
	ft = m.G1
	if ft == 2 {
		goto be
	}
	cU = aF
bf:
	fA = m.G1
	if fA == 0 {
		goto bg
	}
	bD = cT
bh:
	fC = m.G1
	cV = 0
	if base.B2i32(fC == cV)|base.B2i32(cU == cV) != 0 {
		goto bi
	}
	cX = aG
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fP = m.G1
	if fP == 1 {
		j = g
		k = c
		l = aE
		n = U
		o = aD
		p = L
		q = x
		r = d
		s = h
		t = 0
		goto a
	}
	bF = cY
	goto bb
bc:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 12
	fp = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bB)))
	fr = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	aG = fq
	bC = fr
	cT = fs
	goto bd
bl:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cW
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aG
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bD
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 12
	cY = 0
	goto f
be:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cU = fz
	goto bf
bg:
	fB = *(*int32)(unsafe.Add(a, _consts[3]))
	bD = fB
	goto bh
bi:
	cW = 0
	m.StepsLeft = b - 1
	fD = Fn9555(m, bD, aG, bC, cW)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bl
	}
	cX = fD
	goto bj
bk:
	cY = cX
	goto f
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(c0 == 0)
	y = c0
	goto C
D:
	if aH != 0 {
		aN = aH
		aO = U
		N = y
		aP = L
		goto d
	}
	c1 = y & 3
	if c1 != 0 {
		aN = c1
		aO = U
		N = y
		aP = L
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	fT = base.B2i32(aj&31 != 5)
	if aj&31 != 5 {
		aN = aj
		aO = fT
		N = y
		aP = L
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+20)))
	c3 = base.B2i32(c2-ak < g)
	if c2-ak < g {
		aa = g
		ab = c
		ac = aj
		ad = ak
		ae = y
		af = c3
		ag = x
		ah = d
		ai = h
		goto b
	}
	c4 = y + 16
	if aj&8192 != 0 {
		goto bm
	}
	bG = c4
bn:
	al = ak + bG
	aI = ak
	bH = bG
	aJ = c3
	goto E
bm:
	fU = *(*int32)(unsafe.Add(a, uint32(c4)))
	bG = fU
	goto bn
F:
	bI = 0
	fW = m.G1
	if fW == 2 {
		goto bo
	}
	aL = al
	bJ = g
	c5 = bI
	c6 = bI
bp:
	f5 = m.G1
	if f5 == 2 {
		goto bq
	}
	c7 = bI
br:
	gc = m.G1
	if gc == 0 {
		goto bs
	}
	bK = c5
	bL = c6
bt:
	gf = m.G1
	c8 = 0
	if base.B2i32(gf == c8)|base.B2i32(c7 == c8) != 0 {
		goto bu
	}
	c9 = aL
bv:
	gi = m.G1
	if gi == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = 1
	gt = m.G1
	if gt == db {
		j = g
		k = c
		l = al
		n = aI
		o = bH
		p = aJ
		q = x
		r = d
		s = h
		t = db
		goto a
	}
	bM = da
	goto G
bo:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = f1
	bJ = f2
	c5 = f4
	c6 = f3
	goto bp
bx:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	da = 0
	goto g
bq:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	c7 = gb
	goto br
bs:
	gd = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ge = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	bK = gd
	bL = ge
	goto bt
bu:
	m.StepsLeft = b - 1
	gg = Fn9524(m, bK, aL, bJ, bL)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bx
	}
	c9 = gg
	goto bv
bw:
	da = c9
	goto g
H:
	bN = c + 20
	gv = *(*int32)(unsafe.Add(a, uint32(bN)))
	dc = gv + g
	*(*int32)(unsafe.Add(a, uint32(bN))) = dc
	av = dc
	aw = bN
	ax = al
	ay = aI
	Z = bM
	az = aJ
	aA = x
	aB = d
	aC = h
	goto c
I:
	dd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	V = gx
	aQ = dd
	aR = base.B2i32(0 < dd)
	goto J
K:
	de = 0
	if base.B2i32(aR == de)&base.B2i32(V <= de) != 0 {
		u = g
		eg = V
		ck = aQ
		bn = N
		F = aR
		G = x
		H = d
		I = h
		goto aB
	}
	aS = base.B2i32(V < g)
	goto L
M:
	if aS != 0 {
		v = V
		bU = aQ
		aX = N
		do = aS
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dg = c + 20
	gA = *(*int32)(unsafe.Add(a, uint32(dg)))
	W = dg
	am = df + gA
	aT = df
	goto N
O:
	bO = 0
	gC = m.G1
	if gC == 2 {
		goto by
	}
	aV = am
	bP = g
	dh = bO
	di = bO
bz:
	gL = m.G1
	if gL == 2 {
		goto bA
	}
	dj = bO
bB:
	gS = m.G1
	if gS == 0 {
		goto bC
	}
	bQ = dh
	bR = di
bD:
	gV = m.G1
	dk = 0
	if base.B2i32(gV == dk)|base.B2i32(dj == dk) != 0 {
		goto bE
	}
	dl = aV
bF:
	gY = m.G1
	if gY == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g8 = m.G1
	if g8 == 1 {
		j = g
		k = c
		l = W
		n = am
		o = N
		p = aT
		q = x
		r = d
		s = h
		t = 2
		goto a
	}
	bS = dm
	goto P
by:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aU)))
	gI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = gH
	bP = gI
	dh = gK
	di = gJ
	goto bz
bH:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bQ
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	dm = 0
	goto h
bA:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	dj = gR
	goto bB
bC:
	gT = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	gU = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	bQ = gT
	bR = gU
	goto bD
bE:
	m.StepsLeft = b - 1
	gW = Fn9524(m, bQ, aV, bP, bR)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto bH
	}
	dl = gW
	goto bF
bG:
	dm = dl
	goto h
Q:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ha + g
	bT = c + 12
	hb = *(*int32)(unsafe.Add(a, uint32(bT)))
	dn = hb - g
	*(*int32)(unsafe.Add(a, uint32(bT))) = dn
	av = dn
	aw = bT
	ax = W
	ay = am
	Z = bS
	az = aT
	aA = x
	aB = d
	aC = h
	goto c
S:
	dp = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bW = g - v
	if dp < bV {
		goto bI
	}
	bX = bV
bJ:
	if bX < bW {
		goto bK
	}
	bY = bX
bL:
	f = bW
	an = bY
	aY = base.B2i32(bY+1073741824 < 0)
	C = bV
	goto T
bI:
	bX = dp
	goto bJ
bK:
	bY = bW
	goto bL
U:
	dq = 1
	b4 = an<<(uint(dq)%32) | dq
	a1 = aX
	goto Z
V:
	bZ = 0
	hf = m.G1
	if hf == 2 {
		goto bM
	}
	ao = an
	dr = bZ
	ds = bZ
bN:
	hn = m.G1
	if hn == 2 {
		goto bO
	}
	dt = bZ
bP:
	hu = m.G1
	if hu == 0 {
		goto bQ
	}
	aZ = dr
	a0 = ds
bR:
	hw = m.G1
	dv = 0
	if base.B2i32(hw == dv)|base.B2i32(dt == dv) != 0 {
		goto bS
	}
	O = aZ
bT:
	hz = m.G1
	if hz == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hK = m.G1
	if hK == 1 {
		j = f
		k = c
		l = v
		n = an
		o = aX
		p = aY
		q = C
		r = d
		s = h
		t = 3
		goto a
	}
	dA = dz
	goto W
bM:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 12
	hj = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(b0)))
	hl = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ao = hk
	dr = hl
	ds = hm
	goto bN
bV:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ao
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = a0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 12
	dz = 0
	goto i
bO:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dt = ht
	goto bP
bQ:
	du = ao >> 31
	hv = *(*int32)(unsafe.Add(a, _consts[100]))
	aZ = hv
	a0 = du ^ ao - du
	goto bR
bS:
	b1 = 1
	m.StepsLeft = b - 1
	hx = Fn4221(m, aZ, b1, b1)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == b1 {
		goto bV
	}
	O = hx
	goto bT
bU:
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b2&16384 != 0 {
		goto bW
	}
	hA = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = a0
	dx = b2
	dy = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = dy
	if ao < 0 {
		goto bY
	}
bZ:
	dz = O
	goto i
bW:
	dw = b2&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(O))) = dw
	dx = dw
	dy = a0
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(O))) = dx & -8193
	goto bZ
X:
	hM = *(*int32)(unsafe.Add(a, uint32(c)))
	dB = hM
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b4
	hO = *(*int32)(unsafe.Add(a, _consts[101]))
	X = e + 24
	E = hO
	goto ab
ac:
	hQ = m.G1
	if hQ == 2 {
		goto b0
	}
	a3 = a1
	b5 = E
	b6 = 1
	b7 = X
b1:
	hZ = m.G1
	h0 = m.G1
	if h0 == 2 {
		goto b2
	}
	dC = 0
b3:
	if base.B2i32(hZ == 0)|base.B2i32(dC == 0) != 0 {
		goto b4
	}
	dE = a3
b5:
	h9 = m.G1
	if h9 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ik = m.G1
	if ik == 1 {
		j = f
		k = c
		l = v
		n = X
		o = a1
		p = E
		q = C
		r = d
		s = h
		t = 4
		goto a
	}
	D = dF
	goto ad
b0:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 16
	hU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(a2)))
	hW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = hV
	b5 = hW
	b6 = hX
	b7 = hY
	goto b1
b7:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = 0
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b7
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 16
	dF = 0
	goto j
b2:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	dC = h6
	goto b3
b4:
	dD = 1
	m.StepsLeft = b - 1
	h7 = Fn10918(m, a3, b5, b6, b7, dD)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == dD {
		goto b7
	}
	dE = h7
	goto b5
b6:
	dF = dE
	goto j
ae:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	if im == 0 {
		eN = f
		cx = c
		cy = v
		cz = X
		cA = D
		cB = E
		cC = C
		cD = d
		cE = h
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	if D == 2 {
		aa = f
		ab = c
		ac = v
		ad = X
		ae = D
		af = E
		ag = C
		ah = d
		ai = h
		goto b
	}
	a5 = e + 28
	goto af
ag:
	b8 = 0
	io = m.G1
	if io == 2 {
		goto b8
	}
	a6 = a5
	dH = b8
b9:
	iv = m.G1
	if iv == 2 {
		goto ca
	}
	dI = b8
cb:
	iC = m.G1
	if iC == 0 {
		goto cc
	}
	P = dH
	dK = b8
cd:
	iD = m.G1
	if iD == 0 {
		goto ce
	}
cf:
	iF = m.G1
	dL = 0
	if base.B2i32(iF == dL)|base.B2i32(dI == dL) != 0 {
		goto cg
	}
	b9 = P
ch:
	iI = m.G1
	if iI == 0 {
		goto ci
	}
cj:
	dM = b9
ck:
	iJ = m.G1
	if iJ == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iT = m.G1
	if iT == 1 {
		j = f
		k = c
		l = v
		n = a5
		o = D
		p = E
		q = C
		r = d
		s = h
		t = 5
		goto a
	}
	dP = dO
	goto ah
b8:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(dG)))
	iu = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	a6 = it
	dH = iu
	goto b9
cm:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = a6
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = P
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	dO = 0
	goto k
ca:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	dI = iB
	goto cb
cc:
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	P = dJ
	dK = base.B2i32(dJ == 0)
	goto cd
ce:
	if dK != 0 {
		goto l
	}
	if P&3 != 0 {
		goto l
	}
	iE = *(*int32)(unsafe.Add(a, uint32(P)))
	if iE&31 == 5 {
		dM = P
		goto ck
	}
l:
	goto cf
cg:
	m.StepsLeft = b - 1
	iG = Fn7669(m, P, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		goto cm
	}
	b9 = iG
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(a6))) = b9
	goto cj
cl:
	dO = dM
	goto k
ai:
	iV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	if ca < f {
		aa = f
		ab = c
		ac = v
		ad = ca
		ae = D
		af = E
		ag = C
		ah = d
		ai = h
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	iW = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = ca
	a7 = dQ + iW
	ap = dQ
	goto aj
ak:
	cb = 0
	iY = m.G1
	if iY == 2 {
		goto cn
	}
	a9 = a7
	cc = v
	dR = cb
	dS = cb
co:
	i7 = m.G1
	if i7 == 2 {
		goto cp
	}
	dT = cb
cq:
	je = m.G1
	if je == 0 {
		goto cr
	}
	cd = dR
	ce = dS
cs:
	jh = m.G1
	dU = 0
	if base.B2i32(jh == dU)|base.B2i32(dT == dU) != 0 {
		goto ct
	}
	dV = a9
cu:
	jk = m.G1
	if jk == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ju = m.G1
	if ju == 1 {
		j = f
		k = c
		l = v
		n = Q
		o = D
		p = a7
		q = C
		r = d
		s = ap
		t = 6
		goto a
	}
	Y = dW
	goto al
cn:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 16
	i2 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = i3
	cc = i4
	dR = i6
	dS = i5
	goto co
cw:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cd
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	dW = 0
	goto m
cp:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	dT = jd
	goto cq
cr:
	jf = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	jg = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	cd = jf
	ce = jg
	goto cs
ct:
	m.StepsLeft = b - 1
	ji = Fn9524(m, cd, a9, cc, ce)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cw
	}
	dV = ji
	goto cu
cv:
	dW = dV
	goto m
am:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dX = cf + 16
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+1)))
	jw = base.B2i32(dY&32 == 0)
	if dY&32 == 0 {
		goto cx
	}
	jx = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = jx
cy:
	bb = dZ
	cg = jw
	bc = cf
	goto an
cx:
	dZ = dX
	goto cy
ao:
	m.StepsLeft = b - 1
	jz = Fn9569(m, Y, bb, f)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		j = f
		k = c
		l = bb
		n = Q
		o = Y
		p = cg
		q = bc
		r = d
		s = ap
		t = 7
		goto a
	}
	d0 = jz
	goto ap
aq:
	ch = 0
	bd = base.B2i32(Q <= f)
	goto ar
as:
	if bd != 0 {
		cj = f
		at = ch
		bi = Q
		bj = bd
		bk = bc
		bl = d
		bm = ap
		goto e
	}
	d1 = c + 4
	jD = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = Q - f
	d3 = c + 8
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	be = d1
	z = d2
	aq = base.B2i32(d2 <= d4)
	bf = d3
	ar = jD
	as = d4
	goto at
au:
	d5 = jE
	goto av
aw:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 8) != 0 {
		goto cz
	}
	ci = ar
cA:
	jI = m.G1
	if jI == 0 {
		goto cB
	}
cC:
	bg = ci
	goto ax
cz:
	d6 = 1
	m.StepsLeft = b - 1
	jG = Fn5845(m, ar, z, d6, as)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == d6 {
		j = f
		k = c
		l = be
		n = z
		o = Y
		p = aq
		q = bf
		r = ar
		s = as
		t = 8
		goto a
	}
	ci = jG
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	*(*int32)(unsafe.Add(a, uint32(be))) = ci
	goto cC
ay:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d8 = d7 + 16
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+1)))
	if jK&32 != 0 {
		goto cD
	}
	bh = d8
cE:
	d9 = 0
	if z == d9 {
		cj = f
		at = d9
		bi = z
		bj = aq
		bk = bh
		bl = bg
		bm = as
		goto e
	}
	if z != 0 {
		goto cF
	}
	eb = f
cG:
	ec = eb
	ed = z
	ee = bh
	goto az
cD:
	jL = *(*int32)(unsafe.Add(a, uint32(d8)))
	bh = jL
	goto cE
cF:
	ea = f + bh
	base.MemoryCopy(m, bg, ea, z)
	eb = ea
	goto cG
aA:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	ef = c + 12
	*(*int32)(unsafe.Add(a, uint32(ef))) = at
	av = ef
	aw = c
	ax = at
	ay = bi
	Z = Y
	az = bj
	aA = bk
	aB = bl
	aC = bm
	goto c
aC:
	bo = eg
	goto aD
aE:
	eh = 1
	cq = u<<(uint(eh)%32) | eh
	br = bn
	goto aJ
aF:
	cl = 0
	jQ = m.G1
	if jQ == 2 {
		goto cH
	}
	au = u
	ei = cl
	ej = cl
cI:
	jY = m.G1
	if jY == 2 {
		goto cJ
	}
	ek = cl
cK:
	j5 = m.G1
	if j5 == 0 {
		goto cL
	}
	bp = ei
	bq = ej
cM:
	j7 = m.G1
	em = 0
	if base.B2i32(j7 == em)|base.B2i32(ek == em) != 0 {
		goto cN
	}
	R = bp
cO:
	ka = m.G1
	if ka == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kl = m.G1
	if kl == 1 {
		j = u
		k = c
		l = bo
		n = ck
		o = bn
		p = F
		q = G
		r = H
		s = I
		t = 9
		goto a
	}
	er = eq
	goto aG
cH:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 12
	jU = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(cm)))
	jW = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	au = jV
	ei = jW
	ej = jX
	goto cI
cQ:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = au
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = bq
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 12
	eq = 0
	goto n
cJ:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	ek = j4
	goto cK
cL:
	el = au >> 31
	j6 = *(*int32)(unsafe.Add(a, _consts[100]))
	bp = j6
	bq = el ^ au - el
	goto cM
cN:
	cn = 1
	m.StepsLeft = b - 1
	j8 = Fn4221(m, bp, cn, cn)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == cn {
		goto cQ
	}
	R = j8
	goto cO
cP:
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	if co&16384 != 0 {
		goto cR
	}
	kb = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = bq
	eo = co
	ep = 1
cS:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = ep
	if au < 0 {
		goto cT
	}
cU:
	eq = R
	goto n
cR:
	en = co&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	eo = en
	ep = bq
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(R))) = eo & -8193
	goto cU
aH:
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	es = kn
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cq
	kp = *(*int32)(unsafe.Add(a, _consts[101]))
	J = e + 24
	K = kp
	goto aL
aM:
	kr = m.G1
	if kr == 2 {
		goto cV
	}
	bt = br
	cr = K
	cs = 1
	ct = J
cW:
	kA = m.G1
	kB = m.G1
	if kB == 2 {
		goto cX
	}
	et = 0
cY:
	if base.B2i32(kA == 0)|base.B2i32(et == 0) != 0 {
		goto cZ
	}
	ev = bt
c0:
	kK = m.G1
	if kK == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kU = m.G1
	if kU == 1 {
		j = u
		k = c
		l = J
		n = K
		o = br
		p = F
		q = G
		r = H
		s = I
		t = 10
		goto a
	}
	S = ew
	goto aN
cV:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 16
	kv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bs)))
	kx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = kw
	cr = kx
	cs = ky
	ct = kz
	goto cW
c2:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ct
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 16
	ew = 0
	goto o
cX:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	et = kH
	goto cY
cZ:
	eu = 1
	m.StepsLeft = b - 1
	kI = Fn10918(m, bt, cr, cs, ct, eu)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == eu {
		goto c2
	}
	ev = kI
	goto c0
c1:
	ew = ev
	goto o
aO:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	ey = base.B2i32(ex == 0)
	if ex == 0 {
		eO = u
		eP = ey
		cF = J
		cG = K
		cH = S
		cI = F
		cJ = G
		cK = H
		cL = I
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	if S == 2 {
		aa = u
		ab = ey
		ac = J
		ad = K
		ae = S
		af = F
		ag = G
		ah = H
		ai = I
		goto b
	}
	bv = e + 28
	goto aP
aQ:
	cu = 0
	kX = m.G1
	if kX == 2 {
		goto c3
	}
	bw = bv
	eA = cu
c4:
	k4 = m.G1
	if k4 == 2 {
		goto c5
	}
	eB = cu
c6:
	lb = m.G1
	if lb == 0 {
		goto c7
	}
	T = eA
	eD = cu
c8:
	lc = m.G1
	if lc == 0 {
		goto c9
	}
da:
	le = m.G1
	eE = 0
	if base.B2i32(le == eE)|base.B2i32(eB == eE) != 0 {
		goto db
	}
	cv = T
dc:
	lh = m.G1
	if lh == 0 {
		goto dd
	}
de:
	eF = cv
df:
	li = m.G1
	if li == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ls = m.G1
	if ls == 1 {
		j = u
		k = bv
		l = J
		n = K
		o = S
		p = F
		q = G
		r = H
		s = I
		t = 11
		goto a
	}
	eI = eH
	goto aR
c3:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 8
	k1 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(ez)))
	k3 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bw = k2
	eA = k3
	goto c4
dh:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = 0
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 4
	lo = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bw
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = T
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 8
	eH = 0
	goto p
c5:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	eB = la
	goto c6
c7:
	eC = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = eC
	eD = base.B2i32(eC == 0)
	goto c8
c9:
	if eD != 0 {
		goto q
	}
	if T&3 != 0 {
		goto q
	}
	ld = *(*int32)(unsafe.Add(a, uint32(T)))
	if ld&31 == 5 {
		eF = T
		goto df
	}
q:
	goto da
db:
	m.StepsLeft = b - 1
	lf = Fn7669(m, T, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		goto dh
	}
	cv = lf
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cv
	goto de
dg:
	eH = eF
	goto p
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	eJ = base.B2i32(bx != u)
	if bx != u {
		aa = eJ
		ab = bx
		ac = J
		ad = K
		ae = cw
		af = F
		ag = G
		ah = H
		ai = I
		goto b
	}
	eK = eJ
	eL = bx
	eM = cw
	goto aT
aU:
	m.G0 = e + 32
	m.StepsLeft = b
	return Z
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25294435
	lw = *(*int32)(unsafe.Add(a, _consts[99]))
	by = lw
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5083(m, by, 25202065, e)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		j = by
		k = cx
		l = cy
		n = cz
		o = cA
		p = cB
		q = cC
		r = cD
		s = cE
		t = 12
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25294435
	lB = *(*int32)(unsafe.Add(a, _consts[99]))
	bz = e + 16
	bA = lB
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5083(m, bA, 25202065, bz)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		j = bz
		k = bA
		l = cF
		n = cG
		o = cH
		p = cI
		q = cJ
		r = cK
		s = cL
		t = 13
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eQ = 0
	lG = m.G1
	if lG == 2 {
		goto di
	}
	eR = eQ
dj:
	lN = m.G1
	if lN == 2 {
		goto dk
	}
	eS = eQ
dl:
	lU = m.G1
	if lU == 0 {
		goto dm
	}
	cM = eR
dn:
	lW = m.G1
	eT = 0
	if base.B2i32(lW == eT)|base.B2i32(eS == eT) != 0 {
		goto do
	}
dp:
	lY = m.G1
	if lY == 0 {
		goto dq
	}
dr:
	mb = m.G1
	if mb == 1 {
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = af
		q = ag
		r = ah
		s = ai
		t = 14
		goto a
	}
	goto a8
di:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	eR = lM
	goto dj
ds:
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = eU
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	eV = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + eV
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cM
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + eV
	goto dr
dk:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	eS = lT
	goto dl
dm:
	lV = *(*int32)(unsafe.Add(a, _consts[17]))
	cM = lV
	goto dn
do:
	eU = 0
	m.StepsLeft = b - 1
	Fn5083(m, cM, 25176397, eU)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, gP, gQ, gR, gS, gT, H, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, ax, B, x, b6, d3, d4, C, S, D, b7, O, g5, g6, g7 int32
	var g8, g9, ha, hb, g, hc, hd, d5, A, c, he, b8, hf, d6, b9, z int32
	var E, hg, hh, d7, d8, hi, hj, d9, ca, hk, ak, hl, ea, hm, hn, al int32
	var ho, hp, cb, hq, hr, hs, ht, hu, aY, hv, hw, hx, hy, ay, aZ, cc int32
	var cd, hz, hA, hB, hC, hD, hE, hF, ce, hG, eb, ec, ed, hH, hI, a0 int32
	var hJ, cf, hK, ee, hL, hM, cg, ch, hN, ci, hO, hP, ef, cj, hQ, eg int32
	var eh, ei, ej, hR, hS, hT, hU, hV, hW, a1, hX, hY, hZ, ek, el, h0 int32
	var ck, h1, a2, T, h2, a3, h3, cl, h4, h5, h6, h7, h8, cm, h9, ia int32
	var ib, a4, em, en, ic, id, ie, ig, ih, ii, ij, eo, ik, ep, a5, af int32
	var il, eq, cn, co, cp, im, er, in, io, a6, ip, iq, es, et, eu, ir int32
	var ev, is, ew, it, iu, iv, iw, ix, iy, cq, iz, iA, iB, ex, iC, d int32
	var iD, iE, a7, iF, ey, iG, iH, iI, iJ, iK, ez, iL, iM, a8, eA, iN int32
	var cr, iO, iP, iQ, iR, iS, iT, iU, iV, eB, iW, iX, cs, iY, eC, iZ int32
	var i0, ct, i1, i2, i3, i4, i5, i6, eD, i7, i8, i9, eE, ja, f, jb int32
	var eF, jc, jd, eG, cu, je, U, jf, cv, eH, eI, cw, eJ, cx, jg, eK int32
	var eL, cy, cz, am, jh, eM, eN, eO, eP, eQ, eR, eS, I, w, a9, h int32
	var az, eT, i, ji, cA, jj, cB, ba, eU, jk, eV, cC, an, eW, aA, bb int32
	var cD, jl, cE, jm, jn, jo, jp, jq, aB, jr, js, jt, ju, jv, cF, cG int32
	var bc, eX, eY, jw, jx, jy, jz, jA, jB, jC, bd, jD, jE, ao, cH, cI int32
	var jF, eZ, jG, jH, ap, jI, cJ, jJ, jK, jL, jM, jN, e0, jO, cK, cL int32
	var jP, jQ, jR, jS, jT, jU, aC, jV, jW, jX, e1, jY, cM, jZ, V, G int32
	var be, e2, j0, e3, aD, j1, cN, j2, j3, j4, j5, j6, aE, j7, j8, j9 int32
	var ka, kb, cO, cP, bf, e4, e5, kc, kd, ke, kf, kg, kh, ki, bg, kj int32
	var kk, aq, cQ, cR, kl, e6, km, kn, ar, ko, cS, kp, kq, kr, ks, kt int32
	var e7, ku, cT, cU, kv, kw, kx, ky, kz, kA, aF, kB, kC, kD, e8, kE int32
	var aG, kF, kG, cV, kH, e9, fa, fb, as, aH, bh, e, y, kI, kJ, ag int32
	var ah, kK, kL, kM, kN, kO, kP, cW, kQ, kR, kS, bi, cX, bj, kT, kU int32
	var kV, kW, kX, kY, kZ, cY, k0, fc, k1, k2, bk, k3, fd, k4, k5, fe int32
	var ff, k6, k7, k8, k9, la, lb, cZ, lc, ld, le, fg, lf, J, lg, bl int32
	var lh, fh, li, c0, c1, lj, lk, aI, ll, bm, lm, ln, lo, lp, lq, bn int32
	var lr, ls, lt, lu, c2, fi, c3, c4, lv, lw, lx, ly, lz, lA, lB, bo int32
	var lC, lD, bp, bq, at, lE, fj, lF, lG, br, lH, fk, lI, bs, bt, lJ int32
	var lK, fl, lL, bu, lM, lN, lO, fm, lP, c5, c6, c7, c8, lQ, lR, lS int32
	var lT, lU, lV, bv, lW, lX, lY, fn, lZ, c9, l3, fo, fp, fq, F, W int32
	var K, l4, fr, fs, ft, fu, fv, l5, aJ, l6, fw, l7, l8, l9, ma, mb int32
	var mc, fx, md, me, bw, da, mf, mg, mh, mi, mj, mk, ml, mm, fy, db int32
	var fz, mn, mo, fA, mp, mq, mr, ms, mt, mu, mv, fB, mw, mx, my, fC int32
	var mz, dc, mA, bx, mB, mC, mD, mE, mF, mG, fD, mH, mI, by, dd, mJ int32
	var mK, mL, mM, mN, mO, mP, mQ, fE, fF, de, mR, mS, fG, mT, mU, mV int32
	var mW, mX, mY, mZ, fH, m0, m1, m2, fI, m3, fJ, P, m4, m5, fK, fL int32
	var fM, fN, df, dg, fO, bz, m6, m7, m8, bA, aK, m9, na, nb, nc, nd int32
	var ne, nf, ng, bB, nh, ni, nj, nk, nl, nm, nn, no, fP, np, nq, fQ int32
	var nr, ns, nt, nu, nv, nw, fR, nx, ny, nz, nA, nB, fS, nC, bC, nD int32
	var nE, nF, nG, fT, au, bD, aL, nH, nI, aM, fU, nJ, dh, nK, nL, nM int32
	var nN, nO, bE, nP, nQ, nR, nS, aN, bF, di, dj, nT, nU, nV, nW, nX int32
	var nY, nZ, dk, n0, fV, fW, fX, n1, n2, bG, n3, dl, n4, fY, n5, n6 int32
	var dm, dn, n7, do, n8, n9, fZ, dp, oa, f0, f1, f2, f3, ob, oc, od int32
	var oe, of, og, bH, oh, oi, oj, f4, ok, dq, ol, dr, om, ds, on, oo int32
	var op, oq, or, bI, os, ot, ou, ov, av, bJ, f5, f6, ow, ox, oy, oz int32
	var oA, oB, oC, dt, oD, f7, du, bK, oE, f8, f9, oF, oG, aO, oH, ga int32
	var oI, oJ, dv, dw, oK, gb, oL, gc, oM, gd, bL, oN, ge, gf, gg, oO int32
	var oP, oQ, oR, oS, oT, bM, oU, oV, oW, gh, oX, dx, oY, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, oZ, o0, gi, X, Y, Q, R, Z, aa, ab, ac int32
	var ad, ae, o1, o2, o3, o4, o5, o6, dy, o7, o8, o9, bN, dz, dA, pa int32
	var pb, pc, pd, pe, pf, pg, dB, ph, gj, pi, pj, dC, pk, gk, pl, pm int32
	var gl, gm, pn, po, pp, pq, pr, ps, dD, pt, pu, pv, pw, px, dE, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, py, pz, bX, pA, pB, pC, bY, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, pD, gn, pE, pF, pG, pH, pI, dO int32
	var pJ, pK, pL, bZ, dP, dQ, pM, pN, pO, pP, pQ, pR, pS, dR, pT, gp int32
	var pU, pV, dS, pW, gq, pX, pY, gr, gs, pZ, p0, p1, p2, p3, p4, dT int32
	var p5, p6, p7, p8, p9, gt, gu, dU, b0, gv, dV, gw, gx, gy, gz, gA int32
	var qa, dW, qb, qc, qd, qe, qf, b1, qg, qh, qi, qj, aw, b2, gB, gC int32
	var qk, ql, qm, qn, qo, qp, qq, dX, qr, gD, dY, b3, qs, gE, gF, qt int32
	var qu, aX, qv, gG, qw, qx, dZ, d0, qy, gH, qz, gI, qA, gJ, b4, qB int32
	var gK, gL, gM, qC, qD, qE, qF, qG, qH, b5, qI, qJ, qK, gN, qL, gO int32
	var ai, aj, qM, j, k, l, n, o, p, q, r, s, t, u, v, qN int32
	var qO, qP, qQ, qR, qS, L, qT, qU, qV int32
	var d1, d2 int64
	_, _, _ = jg, jJ, kp
	N = 0
	gP = m.G1
	if gP == 2 {
		goto N
	}
	ax = l0
	B = l1
	x = l2
	b6 = N
	d3 = N
	d4 = N
	C = N
	S = N
	D = N
	b7 = N
	O = N
O:
	g5 = m.G1
	if g5 == 2 {
		goto P
	}
	g = N
Q:
	hc = m.G1
	if hc == 0 {
		goto R
	}
	A = d3
	c = d4
S:
	he = m.G1
	if he == 0 {
		goto T
	}
	b9 = ax
	z = b6
	E = b7
U:
	hg = m.G1
	if hg == 0 {
		goto V
	}
	ak = b9
W:
	hl = m.G1
	ea = 0
	if base.B2i32(hl == ea)|base.B2i32(g == ea) != 0 {
		goto X
	}
	al = z
Y:
	ho = m.G1
	if ho == 0 {
		goto Z
	}
aa:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	ck = al
ac:
	h1 = m.G1
	if h1 == 0 {
		ai = ck
		aj = c
		goto b
	}
	a2 = ak
	T = ck
e:
	h2 = m.G1
	if h2 != 0 {
		goto ad
	}
	a3 = c + 12
ae:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	d = S
ag:
	iD = m.G1
	if iD == 0 {
		goto ah
	}
	a7 = a3
ai:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(g == 3) != 0 {
		goto aj
	}
	f = O
ak:
	jb = m.G1
	if jb == 0 {
		goto al
	}
	eM = a7
	eN = B
	eO = x
	eP = T
	eQ = A
	eR = D
am:
	eS = eM
	I = eN
	w = eO
	a9 = eP
	h = eQ
	az = C
	eT = eR
	i = E
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = m.G1
	if ji != 0 {
		goto ao
	}
	cA = a9 - h
ap:
	jj = m.G1
	if jj == 0 {
		goto aq
	}
	aA = cA
	bb = a9
	cD = eT
ar:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(g == 4) != 0 {
		goto as
	}
	cM = az
at:
	jZ = m.G1
	if jZ == 0 {
		goto au
	}
	V = aA
	G = bb
	be = cM
	e2 = cD
av:
	j0 = m.G1
	if j0 == 0 {
		goto aw
	}
	aD = e2
ax:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 5) != 0 {
		goto ay
	}
	aG = be
az:
	kF = m.G1
	if kF == 0 {
		goto aA
	}
	e9 = G
	fa = h
	fb = aD
aB:
	as = V
	aH = e9
	bh = fa
	e = aG
	y = fb
l:
	kI = m.G1
	if kI == 0 {
		goto aC
	}
	ag = I
	ah = bh
aD:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(g == 6) != 0 {
		goto aE
	}
	J = aH
aF:
	lg = m.G1
	if lg != 0 {
		goto aG
	}
	bl = base.B2i32(J == 0)
aH:
	lh = m.G1
	if lh == 0 {
		goto aI
	}
	c1 = bl
aJ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(g == 7) != 0 {
		goto aK
	}
aL:
	aI = c1
f:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(g == 8) != 0 {
		goto aM
	}
	c9 = aI
aN:
	l3 = m.G1
	if l3 == 0 {
		goto aO
	}
	fq = c9
	F = ag
	W = J
	K = ah
aP:
	l4 = m.G1
	if l4 == 0 {
		goto aQ
	}
	aJ = fq
aR:
	l6 = m.G1
	if aJ != 0 {
		goto aS
	}
	fw = 1
aT:
	if fw != 0 {
		goto aU
	}
	bx = w
aV:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(g == 10) != 0 {
		goto aW
	}
	fJ = bx
aX:
	P = fJ
aY:
	m4 = m.G1
	if m4 == 0 {
		goto aZ
	}
	fO = aJ
	bz = i
a0:
	m6 = m.G1
	if m6 == 0 {
		goto a1
	}
	bA = fO
	aK = W
a2:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(g == 11) != 0 {
		goto a3
	}
	bC = bA
a4:
	nD = m.G1
	if nD == 0 {
		goto a5
	}
a6:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(g == 12) != 0 {
		goto a7
	}
a8:
	nG = m.G1
	if nG == 0 {
		goto a9
	}
	fT = bC
	au = P
	bD = aK
	aL = bz
ba:
	nH = m.G1
	nI = m.G1
	if nI != 0 {
		goto bb
	}
	aM = aL
bc:
	if aM != 0 {
		goto bd
	}
	fU = 1
be:
	if fU != 0 {
		goto bf
	}
	dr = bD
bg:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(g == 14) != 0 {
		goto bh
	}
	dx = dr
bi:
	oY = m.G1
	if oY == 0 {
		ai = dx
		aj = c
		goto b
	}
	aP = aM
	aQ = F
	aR = au
	aS = dx
	aT = K
	aU = e
	aV = y
	aW = aL
d:
	oZ = m.G1
	if oZ == 0 {
		goto bj
	}
	gi = aS
bk:
	X = aP
	Y = aQ
	Q = aR
	R = gi
	Z = aT
	aa = aU
	ab = d
	ac = aV
	ad = aW
	ae = f
c:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(g == 15) != 0 {
		goto bl
	}
bm:
	px = m.G1
	if px == 0 {
		goto bn
	}
	dE = X
	bO = Y
	bP = Q
	bQ = R
	bR = Z
	bS = aa
	bT = ab
	bU = ac
	bV = ad
	bW = ae
m:
	py = m.G1
	if py == 0 {
		goto bo
	}
	bX = dE
bp:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(g == 16) != 0 {
		goto bq
	}
br:
	pC = m.G1
	if pC == 0 {
		goto bs
	}
	bY = bX
	dF = bO
	dG = bP
	dH = bQ
	dI = bR
	dJ = bS
	dK = bT
	dL = bU
	dM = bV
	dN = bW
bt:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(g == 17) != 0 {
		goto bu
	}
bv:
	p9 = m.G1
	if p9 == 0 {
		goto bw
	}
	gt = bY
	gu = dF
	dU = dG
	b0 = dH
	gv = dI
	dV = c
	gw = dJ
	gx = dK
	gy = dL
	gz = dM
	gA = dN
bx:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(g == 18) != 0 {
		goto by
	}
	gO = b0
bz:
	ai = gO
	aj = dV
b:
	qM = m.G1
	if qM == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 44
	gT = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(H)))
	gV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+32))
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+36))
	g3 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ax = gU
	B = g4
	x = gV
	b6 = gW
	d3 = gX
	d4 = gY
	C = gZ
	S = g0
	D = g1
	b7 = g2
	O = g3
	goto O
a:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = v
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = u
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 44
	m.StepsLeft = b
	return 0
P:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	g = hb
	goto Q
R:
	hd = m.G0
	d5 = hd - 16
	m.G0 = d5
	A = base.B2i32(uint32(ax-3) <= 4294967293)
	c = d5
	goto S
T:
	if A != 0 {
		bY = ax
		dF = B
		dG = x
		dH = b6
		dI = A
		dJ = C
		dK = S
		dL = D
		dM = b7
		dN = O
		goto bt
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	if ax != 1 {
		goto bB
	}
	d6 = 0
bC:
	b9 = base.B2i32(b8&255 == 14)
	z = b8
	E = d6
	goto U
bB:
	hf = *(*int32)(unsafe.Add(a, uint32(B+4)))
	d6 = base.B2i32(hf&-3 == 0)
	goto bC
V:
	if b9 == 0 {
		goto bD
	}
bE:
	if z&255 == 14 {
		goto bF
	}
	hj = *(*int32)(unsafe.Add(a, uint32(z+20)))
	d9 = hj
bG:
	ca = base.B2i32(d9&14 == 10)
bH:
	hk = base.B2i32(ca == 0)
	if ca == 0 {
		X = hk
		Y = B
		Q = x
		R = z
		Z = A
		aa = C
		ab = S
		ac = D
		ad = E
		ae = O
		goto c
	}
	ak = c + 12
	goto W
bD:
	hh = base.B2i32(z == 0)
	if z == 0 {
		a2 = hh
		T = z
		goto e
	}
	d7 = z & 3
	if d7 != 0 {
		a2 = d7
		T = z
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	hi = base.B2i32(d8&31 != 20)
	if d8&31 != 20 {
		a2 = hi
		T = z
		goto e
	}
	goto bE
bF:
	if uint32(z) < 44800 {
		ca = 0
		goto bH
	}
	d9 = int32(uint32(z) >> 8)
	goto bG
X:
	m.StepsLeft = b - 1
	hm = Fn10020(m, ak)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		j = ak
		k = B
		l = x
		n = z
		o = A
		p = c
		q = C
		r = S
		s = D
		t = E
		u = O
		v = 0
		goto a
	}
	al = hm
	goto Y
Z:
	if al == 0 {
		goto bI
	}
	if E != 0 {
		gt = ak
		gu = B
		dU = x
		b0 = al
		gv = A
		dV = c
		gw = C
		gx = S
		gy = D
		gz = E
		gA = O
		goto bx
	}
	goto aa
bI:
	ai = 2
	aj = c
	goto b
ab:
	cb = 0
	hq = m.G1
	if hq == 2 {
		goto bJ
	}
	ay = x
	aZ = al
	cc = cb
	cd = cb
bK:
	hz = m.G1
	if hz == 2 {
		goto bL
	}
	ce = cb
bM:
	hG = m.G1
	eb = 0
	if base.B2i32(hG == eb)|base.B2i32(ce == eb) != 0 {
		goto bN
	}
	a0 = cc
bO:
	hJ = m.G1
	if hJ != 0 {
		goto bP
	}
	cf = base.B2i32(a0 != 2)
bQ:
	hK = m.G1
	if hK == 0 {
		goto bR
	}
	cg = ay
	ch = a0
bS:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(ce == 1) != 0 {
		goto bT
	}
	ef = ch
bU:
	cj = ef
n:
	hQ = m.G1
	if hQ == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	el = 1
	h0 = m.G1
	if h0 == el {
		j = ak
		k = B
		l = x
		n = al
		o = A
		p = c
		q = C
		r = S
		s = D
		t = E
		u = O
		v = el
		goto a
	}
	ck = ek
	goto ac
bJ:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aY)))
	hw = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ay = hv
	aZ = hy
	cc = hw
	cd = hx
	goto bK
p:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = ej
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eg
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ei
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 16
	ek = 0
	goto o
bL:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ce = hF
	goto bM
bN:
	ec = 0
	ed = 1
	m.StepsLeft = b - 1
	hH = Fn10768(m, ay, aZ, ec, ed)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == ed {
		eg = ay
		eh = cc
		ei = cd
		ej = ec
		goto p
	}
	a0 = hH
	goto bO
bP:
	cf = cd
	goto bQ
bR:
	if cf != 0 {
		cj = a0
		goto n
	}
	ee = 2
	hL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if hL&31 != 3 {
		cj = ee
		goto n
	}
	hM = *(*int32)(unsafe.Add(a, _consts[102]))
	cg = hM
	ch = ee
	goto bS
bT:
	ci = 1
	m.StepsLeft = b - 1
	hO = Fn10768(m, cg, aZ, 0, ci)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == ci {
		eg = cg
		eh = ch
		ei = cf
		ej = ci
		goto p
	}
	ef = hO
	goto bU
bV:
	ek = cj
	goto o
ad:
	a3 = a2
	goto ae
af:
	cl = 0
	h4 = m.G1
	if h4 == 2 {
		goto bW
	}
	a4 = a3
	em = cl
	en = cl
bX:
	ic = m.G1
	if ic == 2 {
		goto bY
	}
	eo = cl
bZ:
	ik = m.G1
	if ik == 0 {
		goto b0
	}
	a5 = em
	af = en
b1:
	il = m.G1
	if il == 0 {
		goto b2
	}
	cp = a5
b3:
	im = m.G1
	er = 0
	if base.B2i32(im == er)|base.B2i32(eo == er) != 0 {
		goto b4
	}
	a6 = af
b5:
	ip = m.G1
	if ip == 0 {
		goto b6
	}
	es = cp
b7:
	et = es
	eu = a6
b8:
	ir = m.G1
	if ir == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iC = m.G1
	if iC == 1 {
		j = a3
		k = B
		l = x
		n = T
		o = A
		p = c
		q = C
		r = S
		s = D
		t = E
		u = O
		v = 2
		goto a
	}
	d = ex
	goto ag
bW:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 12
	h8 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	ia = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	a4 = h9
	em = ib
	en = ia
	goto bX
ca:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = a4
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = cp
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	ex = 0
	goto q
bY:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	eo = ij
	goto bZ
b0:
	ep = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = base.B2i32(ep == 0)
	af = ep
	goto b1
b2:
	if a5 != 0 {
		co = a5
		goto r
	}
	eq = af & 3
	if eq != 0 {
		co = eq
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if cn&31 == 5 {
		et = cn
		eu = af
		goto b8
	}
	co = cn
r:
	cp = co
	goto b3
b4:
	m.StepsLeft = b - 1
	in = Fn7669(m, af, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto ca
	}
	a6 = in
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6
	iq = *(*int32)(unsafe.Add(a, uint32(a6)))
	es = iq
	goto b7
b9:
	ev = eu + 16
	if et&8192 != 0 {
		goto cb
	}
	ew = ev
cc:
	ex = ew
	goto q
cb:
	is = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = is
	goto cc
ah:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = iE
	goto ai
aj:
	ey = 0
	iG = m.G1
	if iG == 2 {
		goto cd
	}
	a8 = a7
	eA = ey
ce:
	iN = m.G1
	if iN != 0 {
		goto cf
	}
	cr = 0
cg:
	iO = m.G1
	iP = m.G1
	if iP == 2 {
		goto ch
	}
	eB = ey
ci:
	if base.B2i32(iO == 0)|base.B2i32(eB == 0) != 0 {
		goto cj
	}
	cs = a8
ck:
	iY = m.G1
	if iY == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ja = m.G1
	if ja == 1 {
		j = a7
		k = B
		l = x
		n = T
		o = A
		p = c
		q = C
		r = d
		s = D
		t = E
		u = O
		v = 3
		goto a
	}
	f = eE
	goto ak
cm:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = 0
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = a8
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = cr
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 8
	eE = 0
	goto s
cd:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(ez)))
	iM = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	a8 = iL
	eA = iM
	goto ce
cf:
	cr = eA
	goto cg
ch:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	eB = iV
	goto ci
cj:
	m.StepsLeft = b - 1
	iW = Fn4608(m, a8)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		goto cm
	}
	cs = iW
	goto ck
cl:
	if cs < 0 {
		ct = cr
		goto t
	}
	eC = cs & 16777215
	iZ = *(*int32)(unsafe.Add(a, _consts[95]))
	if iZ <= eC {
		ct = 0
		goto t
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(eC<<4)+uint32(_consts[96])))
	ct = i0
t:
	eE = ct
	goto s
al:
	eF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	jc = base.B2i32(eF != 1)
	if eF != 1 {
		dE = jc
		bO = B
		bP = x
		bQ = T
		bR = A
		bS = C
		bT = d
		bU = D
		bV = E
		bW = f
		goto m
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	eG = jd & 1
	if eG != 0 {
		dE = eG
		bO = B
		bP = x
		bQ = T
		bR = A
		bS = C
		bT = d
		bU = D
		bV = E
		bW = f
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	je = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	U = d + je
	jf = base.B2i32(uint32(U) <= uint32(d))
	if uint32(U) <= uint32(d) {
		X = jf
		Y = U
		Q = x
		R = cu
		Z = A
		aa = C
		ab = d
		ac = D
		ad = E
		ae = f
		goto c
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cv == 0 {
		X = cv
		Y = U
		Q = x
		R = cu
		Z = A
		aa = C
		ab = d
		ac = D
		ad = E
		ae = f
		goto c
	}
	eH = 2
	eI = d + eH
	cw = base.B2i32(uint32(eI) < uint32(U))
	if cw == 0 {
		cy = x
		cz = cw
		am = d
		goto u
	}
	if cv != 58 {
		cy = x
		cz = cw
		am = d
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[102]))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	jg = base.B2i32(cx == 58)
	if cx == 58 {
		goto cn
	}
	eK = x
co:
	if cx == 58 {
		goto cp
	}
	eL = d
cq:
	cy = eK
	cz = eJ
	am = eL
u:
	jh = base.B2i32(uint32(U) <= uint32(am))
	if uint32(U) <= uint32(am) {
		ai = eH
		aj = c
		goto b
	}
	eM = jh
	eN = U
	eO = cy
	eP = am
	eQ = am
	eR = cz
	goto am
cn:
	eK = eJ
	goto co
cp:
	eL = eI
	goto cq
ao:
	cA = eS
	goto ap
aq:
	cB = cA
	ba = a9
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	jk = base.B2i32(eU == 58)
	if eU == 58 {
		V = cB
		G = ba
		be = az
		e2 = jk
		goto av
	}
	eV = 1
	cC = cB + eV
	an = ba + eV
	if uint32(an) < uint32(I) {
		cB = cC
		ba = an
		goto cr
	}
	eW = base.B2i32(an == h)
	if an == h {
		aP = cC
		aQ = I
		aR = w
		aS = an
		aT = h
		aU = az
		aV = eW
		aW = i
		goto d
	}
	aA = cC
	bb = an
	cD = eW
	goto ar
as:
	cE = 0
	jm = m.G1
	if jm == 2 {
		goto cs
	}
	cF = h
	cG = aA
	bc = f
	eX = cE
	eY = cE
ct:
	jw = m.G1
	if jw == 2 {
		goto cu
	}
	bd = cE
cv:
	jD = m.G1
	if jD == 0 {
		goto cw
	}
	cH = eX
	cI = eY
cx:
	jF = m.G1
	eZ = 0
	if base.B2i32(jF == eZ)|base.B2i32(bd == eZ) != 0 {
		goto cy
	}
	ap = bc
cz:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(bd == 1) != 0 {
		goto cA
	}
cB:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(bd == 2) != 0 {
		goto cC
	}
	e0 = ap
cD:
	jO = m.G1
	if jO == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jY = m.G1
	if jY == 1 {
		j = aA
		k = I
		l = w
		n = bb
		o = h
		p = c
		q = az
		r = d
		s = cD
		t = i
		u = f
		v = 4
		goto a
	}
	cM = e1
	goto at
cs:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 20
	jq = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(aB)))
	js = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	jv = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cF = jr
	cG = jv
	bc = js
	eX = jt
	eY = ju
	goto ct
g:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = cL
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cI
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 20
	e1 = 0
	goto v
cu:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	bd = jC
	goto cv
cw:
	jE = m.G0
	ao = jE - 32
	m.G0 = ao
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = d1
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = d1
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = d1
	cH = ao
	cI = ao + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	jG = Fn9537(m, cI, cF, cG, bc)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		cK = bc
		cL = 0
		goto g
	}
	ap = jG
	goto cz
cA:
	cJ = 1
	m.StepsLeft = b - 1
	jJ = Fn9986(m, ap, cJ)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == cJ {
		cK = ap
		cL = cJ
		goto g
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	jM = Fn10021(m, ap)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		cK = ap
		cL = 2
		goto g
	}
	e0 = jM
	goto cD
cE:
	m.G0 = cH + 32
	e1 = e0
	goto v
au:
	as = aA
	aH = bb
	bh = h
	e = cM
	y = h
	goto l
aw:
	e3 = base.B2i32(G == h)
	if G == h {
		aP = V
		aQ = I
		aR = w
		aS = G
		aT = h
		aU = be
		aV = e3
		aW = i
		goto d
	}
	aD = e3
	goto ax
ay:
	cN = 0
	j2 = m.G1
	if j2 == 2 {
		goto cF
	}
	cO = h
	cP = V
	bf = f
	e4 = cN
	e5 = cN
cG:
	kc = m.G1
	if kc == 2 {
		goto cH
	}
	bg = cN
cI:
	kj = m.G1
	if kj == 0 {
		goto cJ
	}
	cQ = e4
	cR = e5
cK:
	kl = m.G1
	e6 = 0
	if base.B2i32(kl == e6)|base.B2i32(bg == e6) != 0 {
		goto cL
	}
	ar = bf
cM:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(bg == 1) != 0 {
		goto cN
	}
cO:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bg == 2) != 0 {
		goto cP
	}
	e7 = ar
cQ:
	ku = m.G1
	if ku == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kE = m.G1
	if kE == 1 {
		j = V
		k = I
		l = w
		n = G
		o = h
		p = c
		q = be
		r = d
		s = aD
		t = i
		u = f
		v = 5
		goto a
	}
	aG = e8
	goto az
cF:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 20
	j6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	kb = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cO = j7
	cP = kb
	bf = j8
	e4 = j9
	e5 = ka
	goto cG
h:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = cU
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cO
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = cR
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 20
	e8 = 0
	goto w
cH:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	bg = ki
	goto cI
cJ:
	kk = m.G0
	aq = kk - 32
	m.G0 = aq
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = d2
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = d2
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = d2
	cQ = aq
	cR = aq + 8
	goto cK
cL:
	m.StepsLeft = b - 1
	km = Fn9537(m, cR, cO, cP, bf)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		cT = bf
		cU = 0
		goto h
	}
	ar = km
	goto cM
cN:
	cS = 1
	m.StepsLeft = b - 1
	kp = Fn9986(m, ar, cS)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == cS {
		cT = ar
		cU = cS
		goto h
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	ks = Fn10021(m, ar)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		cT = ar
		cU = 2
		goto h
	}
	e7 = ks
	goto cQ
cR:
	m.G0 = cQ + 32
	e8 = e7
	goto w
aA:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if kG != 58 {
		goto cS
	}
	cV = G + 2
	if uint32(I) <= uint32(cV) {
		aP = V
		aQ = I
		aR = w
		aS = G
		aT = h
		aU = aG
		aV = aD
		aW = i
		goto d
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if kH != 58 {
		aP = V
		aQ = I
		aR = w
		aS = G
		aT = h
		aU = aG
		aV = aD
		aW = i
		goto d
	}
	e9 = cV
	fa = cV
	fb = h
	goto aB
cS:
	as = V
	aH = G
	bh = h
	e = aG
	y = h
	goto l
aC:
	if e != 0 {
		fq = as
		F = I
		W = aH
		K = bh
		goto aP
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = y - d
	ah = kJ
	goto aD
aE:
	kL = m.G1
	if kL == 2 {
		goto cT
	}
	bi = ah
	cX = ag
	bj = as
cU:
	kT = m.G1
	if kT == 2 {
		goto cV
	}
	cY = 0
cW:
	k0 = m.G1
	fc = 0
	if base.B2i32(k0 == fc)|base.B2i32(cY == fc) != 0 {
		goto cX
	}
	bk = bj
cY:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(cY == 1) != 0 {
		goto cZ
	}
c0:
	k5 = m.G1
	if k5 == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lf = m.G1
	if lf == 1 {
		j = as
		k = ag
		l = w
		n = aH
		o = ah
		p = c
		q = e
		r = d
		s = y
		t = i
		u = f
		v = 6
		goto a
	}
	J = fg
	goto aF
cT:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 12
	kP = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(cW)))
	kR = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	bi = kQ
	cX = kR
	bj = kS
	goto cU
y:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = ff
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bi
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = fe
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	fg = 0
	goto x
cV:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	cY = kZ
	goto cW
cX:
	m.StepsLeft = b - 1
	k1 = Fn9642(m, bi, cX, bj)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		fe = bj
		ff = 0
		goto y
	}
	bk = k1
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn9622(m, bk, bi)
	a = m.M
	b = m.StepsLeft
	fd = 1
	k4 = m.G1
	if k4 == fd {
		fe = bk
		ff = fd
		goto y
	}
	goto c0
c1:
	fg = bk
	goto x
aG:
	bl = as
	goto aH
aI:
	if bl != 0 {
		aI = bl
		goto f
	}
	fh = J & 3
	if fh != 0 {
		aI = fh
		goto f
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	c0 = li & 8
	if c0 != 0 {
		aI = c0
		goto f
	}
	c1 = c0
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn10611(m, J)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		j = c1
		k = ag
		l = w
		n = J
		o = ah
		p = c
		q = e
		r = d
		s = y
		t = i
		u = f
		v = 7
		goto a
	}
	goto aL
aM:
	bm = 0
	lm = m.G1
	if lm == 2 {
		goto c2
	}
	c2 = J
	fi = bm
	c3 = bm
	c4 = bm
c3:
	lv = m.G1
	if lv == 2 {
		goto c4
	}
	bo = bm
c5:
	lC = m.G1
	if lC == 0 {
		goto c6
	}
	bq = c2
	at = fi
c7:
	lE = m.G1
	fj = 0
	if base.B2i32(lE == fj)|base.B2i32(bo == fj) != 0 {
		goto c8
	}
	br = c4
c9:
	lH = m.G1
	if lH == 0 {
		goto da
	}
	bs = bq
	bt = c3
db:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(bo == 1) != 0 {
		goto dc
	}
	bu = bs
dd:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(bo == 2) != 0 {
		goto de
	}
	fm = bu
df:
	lP = m.G1
	if lP == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lZ = m.G1
	if lZ == 1 {
		j = aI
		k = ag
		l = w
		n = J
		o = ah
		p = c
		q = e
		r = d
		s = y
		t = i
		u = f
		v = 8
		goto a
	}
	c9 = fn
	goto aN
c2:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 16
	lq = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(bn)))
	ls = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	c2 = lr
	fi = lu
	c3 = ls
	c4 = lt
	goto c3
i:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = c8
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = c5
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = c7
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 16
	fn = 0
	goto z
c4:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	bo = lB
	goto c5
c6:
	lD = m.G0
	bp = lD - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = c2
	bq = bp + 12
	at = bp
	goto c7
c8:
	m.StepsLeft = b - 1
	lF = Fn9625(m, bq)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		c5 = bq
		c6 = c3
		c7 = c4
		c8 = 0
		goto i
	}
	br = lF
	goto c9
da:
	fk = *(*int32)(unsafe.Add(a, uint32(at)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(fk+12)))
	bs = fk
	bt = lI
	goto db
dc:
	m.StepsLeft = b - 1
	lK = Fn4610(m, bs)
	a = m.M
	b = m.StepsLeft
	fl = 1
	lL = m.G1
	if lL == fl {
		c5 = bs
		c6 = bt
		c7 = br
		c8 = fl
		goto i
	}
	bu = lK
	goto dd
de:
	m.StepsLeft = b - 1
	lN = Fn9990(m, br, bt, bu, 0)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		c5 = bu
		c6 = bt
		c7 = br
		c8 = 2
		goto i
	}
	fm = lN
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = at + 12
	m.G0 = at + 16
	fn = base.B2i32(fm == 10)
	goto z
aO:
	fo = 0
	fp = base.B2i32(c9 == fo)
	if fp != fo {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
		X = fp
		Y = ag
		Q = w
		R = J
		Z = ah
		aa = e
		ab = d
		ac = y
		ad = i
		ae = f
		goto c
	}
	ai = 2
	aj = c
	goto b
aQ:
	if base.B2i32(e&14 == 10)&base.B2i32(174 < uint32(e)) == 0 {
		goto dh
	}
	l5 = base.B2i32(uint32(F) <= uint32(W))
	if uint32(F) <= uint32(W) {
		fT = l5
		au = w
		bD = W
		aL = i
		goto ba
	}
	aJ = i
	goto aR
dh:
	fr = 0
	fs = base.B2i32(e&1 == fr)
	if fs != fr {
		m.StepsLeft = b - 1
		fv = Fn10005(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = fv
		X = fs
		Y = F
		Q = w
		R = fv
		Z = K
		aa = e
		ab = d
		ac = y
		ad = i
		ae = f
		goto c
	}
	ft = e << 8
	fu = ft | 14
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fu
	X = ft
	Y = F
	Q = w
	R = fu
	Z = K
	aa = e
	ab = d
	ac = y
	ad = i
	ae = f
	goto c
aS:
	fw = l6
	goto aT
aU:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(g == 9) != 0 {
		goto di
	}
	dc = w
dj:
	mA = m.G1
	if mA == 0 {
		P = dc
		goto aY
	}
	bx = dc
	goto aV
di:
	l8 = m.G1
	if l8 == 2 {
		goto dk
	}
	bw = w
	da = e
dl:
	mf = m.G1
	mg = m.G1
	if mg == 2 {
		goto dm
	}
	fy = 0
dn:
	if base.B2i32(mf == 0)|base.B2i32(fy == 0) != 0 {
		goto do
	}
	fA = bw
dp:
	mp = m.G1
	if mp == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mz = m.G1
	if mz == 1 {
		j = aJ
		k = F
		l = w
		n = W
		o = K
		p = c
		q = e
		r = d
		s = y
		t = i
		u = f
		v = 9
		goto a
	}
	dc = fC
	goto dj
dk:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 8
	mc = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = *(*int32)(unsafe.Add(a, uint32(fx)))
	me = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	bw = md
	da = me
	goto dl
dr:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = db
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bw
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = da
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	fC = 0
	goto A
dm:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	fy = mm
	goto dn
do:
	db = 0
	fz = 1
	m.StepsLeft = b - 1
	mn = Fn10762(m, bw, da, db, fz, db)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == fz {
		goto dr
	}
	fA = mn
	goto dp
dq:
	fC = fA
	goto A
aW:
	mC = m.G1
	if mC == 2 {
		goto ds
	}
	by = bx
	dd = e
dt:
	mJ = m.G1
	mK = m.G1
	if mK == 2 {
		goto du
	}
	fE = 0
dv:
	if base.B2i32(mJ == 0)|base.B2i32(fE == 0) != 0 {
		goto dw
	}
	fG = by
dx:
	mT = m.G1
	if mT == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m3 = m.G1
	if m3 == 1 {
		j = aJ
		k = F
		l = bx
		n = W
		o = K
		p = c
		q = e
		r = d
		s = y
		t = i
		u = f
		v = 10
		goto a
	}
	fJ = fI
	goto aX
ds:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 8
	mG = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(fD)))
	mI = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	by = mH
	dd = mI
	goto dt
dz:
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = de
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 4
	mZ = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = by
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = dd
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 8
	fI = 0
	goto B
du:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	fE = mQ
	goto dv
dw:
	fF = 1
	de = 0
	m.StepsLeft = b - 1
	mR = Fn10762(m, by, dd, fF, de, de)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == fF {
		goto dz
	}
	fG = mR
	goto dx
dy:
	fI = fG
	goto B
aZ:
	m5 = base.B2i32(P == 0)
	if P == 0 {
		df = m5
		dg = i
		goto C
	}
	fK = P & 3
	if fK != 0 {
		df = fK
		dg = i
		goto C
	}
	fL = 1
	fM = *(*int32)(unsafe.Add(a, uint32(P)))
	fN = base.B2i32(fM&30 == 2)
	if fM&30 == 2 {
		eS = fN
		I = F
		w = P
		a9 = W
		h = K
		az = e
		eT = y
		i = fL
		goto an
	}
	df = fN
	dg = fL
C:
	fO = df
	bz = dg
	goto a0
a1:
	m7 = *(*int32)(unsafe.Add(a, _consts[5]))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = m8
	aK = m7
	goto a2
a3:
	na = m.G1
	if na == 2 {
		goto dA
	}
	bB = bA
dB:
	nh = m.G1
	ni = m.G1
	if ni == 2 {
		goto dC
	}
	fP = 0
dD:
	if base.B2i32(nh == 0)|base.B2i32(fP == 0) != 0 {
		goto dE
	}
	fQ = bB
dF:
	nr = m.G1
	if nr == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nC = m.G1
	if nC == 1 {
		j = bA
		k = F
		l = P
		n = aK
		o = K
		p = c
		q = e
		r = d
		s = y
		t = bz
		u = f
		v = 11
		goto a
	}
	bC = fS
	goto a4
dA:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 4
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	bB = ng
	goto dB
dH:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	fR = 4
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + fR
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = bB
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + fR
	fS = 0
	goto D
dC:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	fP = no
	goto dD
dE:
	m.StepsLeft = b - 1
	np = Fn9707(m, bB)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		goto dH
	}
	fQ = np
	goto dF
dG:
	fS = fQ
	goto D
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5083(m, aK, 25269109, c)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		j = bC
		k = F
		l = P
		n = aK
		o = K
		p = c
		q = e
		r = d
		s = y
		t = bz
		u = f
		v = 12
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	aM = fT
	goto bc
bd:
	fU = nH
	goto be
bf:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(g == 13) != 0 {
		goto dI
	}
	dq = bD
dJ:
	ol = m.G1
	if ol == 0 {
		ai = dq
		aj = c
		goto b
	}
	dr = dq
	goto bg
dI:
	dh = 0
	nK = m.G1
	if nK == 2 {
		goto dK
	}
	aN = au
	bF = e
	di = dh
	dj = dh
dL:
	nT = m.G1
	if nT == 2 {
		goto dM
	}
	dk = dh
dN:
	n0 = m.G1
	fV = 0
	if base.B2i32(n0 == fV)|base.B2i32(dk == fV) != 0 {
		goto dO
	}
	bG = di
dP:
	n3 = m.G1
	if n3 != 0 {
		goto dQ
	}
	dl = base.B2i32(bG != 2)
dR:
	n4 = m.G1
	if n4 == 0 {
		goto dS
	}
	dm = aN
	dn = bG
dT:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(dk == 1) != 0 {
		goto dU
	}
	fZ = dn
dV:
	dp = fZ
E:
	oa = m.G1
	if oa == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ok = m.G1
	if ok == 1 {
		j = aM
		k = F
		l = au
		n = bD
		o = K
		p = c
		q = e
		r = d
		s = y
		t = aL
		u = f
		v = 13
		goto a
	}
	dq = f4
	goto dJ
dK:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 16
	nO = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(bE)))
	nQ = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	aN = nP
	bF = nS
	di = nQ
	dj = nR
	goto dL
G:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = f3
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = f0
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = f2
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 16
	f4 = 0
	goto F
dM:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	dk = nZ
	goto dN
dO:
	fW = 0
	fX = 1
	m.StepsLeft = b - 1
	n1 = Fn10768(m, aN, bF, fW, fX)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == fX {
		f0 = aN
		f1 = di
		f2 = dj
		f3 = fW
		goto G
	}
	bG = n1
	goto dP
dQ:
	dl = dj
	goto dR
dS:
	if dl != 0 {
		dp = bG
		goto E
	}
	fY = 2
	n5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if n5&31 != 3 {
		dp = fY
		goto E
	}
	n6 = *(*int32)(unsafe.Add(a, _consts[102]))
	dm = n6
	dn = fY
	goto dT
dU:
	do = 1
	m.StepsLeft = b - 1
	n8 = Fn10768(m, dm, bF, 0, do)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == do {
		f0 = dm
		f1 = dn
		f2 = dl
		f3 = do
		goto G
	}
	fZ = n8
	goto dV
dW:
	f4 = dp
	goto F
bh:
	ds = 0
	on = m.G1
	if on == 2 {
		goto dX
	}
	av = au
	bJ = e
	f5 = ds
	f6 = ds
dY:
	ow = m.G1
	if ow == 2 {
		goto dZ
	}
	dt = ds
d0:
	oD = m.G1
	if oD == 0 {
		goto d1
	}
	du = f5
	bK = f6
d2:
	oE = m.G1
	f8 = 0
	if base.B2i32(oE == f8)|base.B2i32(dt == f8) != 0 {
		goto d3
	}
	aO = du
d4:
	oH = m.G1
	if oH == 0 {
		goto d5
	}
	dv = av
	dw = aO
d6:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(dt == 1) != 0 {
		goto d7
	}
	gd = dw
d8:
	bL = gd
j:
	oN = m.G1
	if oN == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oX = m.G1
	if oX == 1 {
		j = aM
		k = F
		l = au
		n = dr
		o = K
		p = c
		q = e
		r = d
		s = y
		t = aL
		u = f
		v = 14
		goto a
	}
	dx = gh
	goto bi
dX:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 16
	or = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(or)))
	os = *(*int32)(unsafe.Add(a, uint32(bI)))
	ot = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ov = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	av = os
	bJ = ov
	f5 = ot
	f6 = ou
	goto dY
I:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = gg
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ge
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = bK
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 16
	gh = 0
	goto H
dZ:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	dt = oC
	goto d0
d1:
	f7 = *(*int32)(unsafe.Add(a, _consts[102]))
	du = f7
	bK = base.B2i32(f7 != av)
	goto d2
d3:
	f9 = 0
	m.StepsLeft = b - 1
	oF = Fn10768(m, av, bJ, bK, f9)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		ge = av
		gf = du
		gg = f9
		goto I
	}
	aO = oF
	goto d4
d5:
	if bK != 0 {
		bL = aO
		goto j
	}
	if aO != 2 {
		bL = aO
		goto j
	}
	ga = 2
	oI = *(*int32)(unsafe.Add(a, uint32(av)))
	if oI&31 != 3 {
		bL = ga
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, _consts[102]))
	dv = oJ
	dw = ga
	goto d6
d7:
	gb = 0
	m.StepsLeft = b - 1
	oL = Fn10768(m, dv, bJ, gb, gb)
	a = m.M
	b = m.StepsLeft
	gc = 1
	oM = m.G1
	if oM == gc {
		ge = dv
		gf = dw
		gg = gc
		goto I
	}
	gd = oL
	goto d8
d9:
	gh = bL
	goto H
bj:
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gi = o0
	goto bk
bl:
	o2 = m.G1
	if o2 == 2 {
		goto ea
	}
	bN = 27763280
	dz = Q
	dA = R
eb:
	pa = m.G1
	if pa == 2 {
		goto ec
	}
	dB = 0
ed:
	ph = m.G1
	gj = 0
	if base.B2i32(ph == gj)|base.B2i32(dB == gj) != 0 {
		goto ee
	}
	dC = bN
ef:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(dB == 1) != 0 {
		goto eg
	}
eh:
	pm = m.G1
	if pm == 0 {
		goto ei
	}
ej:
	pw = m.G1
	if pw == 1 {
		j = X
		k = Y
		l = Q
		n = R
		o = Z
		p = c
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = 15
		goto a
	}
	goto bm
ea:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 12
	o6 = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	o8 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	bN = o7
	dz = o8
	dA = o9
	goto eb
J:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = gm
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gl
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dA
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 12
	goto ej
ec:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	dB = pg
	goto ed
ee:
	m.StepsLeft = b - 1
	pi = Fn9540(m, bN)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		gl = bN
		gm = 0
		goto J
	}
	dC = pi
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn7665(m, dC, dz, dA)
	a = m.M
	b = m.StepsLeft
	gk = 1
	pl = m.G1
	if pl == gk {
		gl = dC
		gm = gk
		goto J
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	pz = *(*int32)(unsafe.Add(a, _consts[17]))
	bX = pz
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5083(m, bX, 25362043, 0)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		j = bX
		k = bO
		l = bP
		n = bQ
		o = bR
		p = c
		q = bS
		r = bT
		s = bU
		t = bV
		u = bW
		v = 16
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	gn = 2
	pE = m.G1
	if pE == gn {
		goto ek
	}
	bZ = bY
	dP = 1
	dQ = gn
el:
	pM = m.G1
	if pM == 2 {
		goto em
	}
	dR = 0
en:
	pT = m.G1
	gp = 0
	if base.B2i32(pT == gp)|base.B2i32(dR == gp) != 0 {
		goto eo
	}
	dS = bZ
ep:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(dR == 1) != 0 {
		goto eq
	}
er:
	pY = m.G1
	if pY == 0 {
		goto es
	}
et:
	p8 = m.G1
	if p8 == 1 {
		j = bY
		k = dF
		l = dG
		n = dH
		o = dI
		p = c
		q = dJ
		r = dK
		s = dL
		t = dM
		u = dN
		v = 17
		goto a
	}
	goto bv
ek:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 12
	pI = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(pI)))
	pJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	pK = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	bZ = pJ
	dP = pK
	dQ = pL
	goto el
K:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = gs
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = gr
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = dQ
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 12
	goto et
em:
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - 4
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	dR = pS
	goto en
eo:
	m.StepsLeft = b - 1
	pU = Fn10851(m, bZ, dP, dQ)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		gr = bZ
		gs = 0
		goto K
	}
	dS = pU
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn5257(m, dS)
	a = m.M
	b = m.StepsLeft
	gq = 1
	pX = m.G1
	if pX == gq {
		gr = dS
		gs = gq
		goto K
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	dW = 0
	qb = m.G1
	if qb == 2 {
		goto eu
	}
	aw = dU
	b2 = b0
	gB = dW
	gC = dW
ev:
	qk = m.G1
	if qk == 2 {
		goto ew
	}
	dX = dW
ex:
	qr = m.G1
	if qr == 0 {
		goto ey
	}
	dY = gB
	b3 = gC
ez:
	qs = m.G1
	gE = 0
	if base.B2i32(qs == gE)|base.B2i32(dX == gE) != 0 {
		goto eA
	}
	aX = dY
eB:
	qv = m.G1
	if qv == 0 {
		goto eC
	}
	dZ = aw
	d0 = aX
eD:
	qy = m.G1
	if base.B2i32(qy == 0)|base.B2i32(dX == 1) != 0 {
		goto eE
	}
	gJ = d0
eF:
	b4 = gJ
k:
	qB = m.G1
	if qB == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	qL = m.G1
	if qL == 1 {
		j = gt
		k = gu
		l = dU
		n = b0
		o = gv
		p = dV
		q = gw
		r = gx
		s = gy
		t = gz
		u = gA
		v = 18
		goto a
	}
	gO = gN
	goto bz
eu:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 16
	qf = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(b1)))
	qh = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	qi = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aw = qg
	b2 = qj
	gB = qh
	gC = qi
	goto ev
M:
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = gM
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 4
	qH = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = gK
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = b3
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 16
	gN = 0
	goto L
ew:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	dX = qq
	goto ex
ey:
	gD = *(*int32)(unsafe.Add(a, _consts[102]))
	dY = gD
	b3 = base.B2i32(gD != aw)
	goto ez
eA:
	gF = 0
	m.StepsLeft = b - 1
	qt = Fn10768(m, aw, b2, b3, gF)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		gK = aw
		gL = dY
		gM = gF
		goto M
	}
	aX = qt
	goto eB
eC:
	if b3 != 0 {
		b4 = aX
		goto k
	}
	if aX != 2 {
		b4 = aX
		goto k
	}
	gG = 2
	qw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if qw&31 != 3 {
		b4 = gG
		goto k
	}
	qx = *(*int32)(unsafe.Add(a, _consts[102]))
	dZ = qx
	d0 = gG
	goto eD
eE:
	gH = 0
	m.StepsLeft = b - 1
	qz = Fn10768(m, dZ, b2, gH, gH)
	a = m.M
	b = m.StepsLeft
	gI = 1
	qA = m.G1
	if qA == gI {
		gK = dZ
		gL = d0
		gM = gI
		goto M
	}
	gJ = qz
	goto eF
eG:
	gN = b4
	goto L
bA:
	m.G0 = aj + 16
	m.StepsLeft = b
	return ai
}
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, b6, b7, b8, b9, ca, A, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, c, d, f, aa, l, aZ, a0, E, a1, n, cl, cm, cn, co, cp int32
	var cq, cr, o, cs, a2, a3, ct, aA, p, L, cu, a4, cv, cw, N, cx int32
	var O, cy, ab, cz, a5, cA, aB, cB, cC, cD, P, cE, Q, cF, ac, cG int32
	var cH, a6, cI, ad, cJ, aC, a7, R, cK, cL, a8, a9, S, J, F, cM int32
	var cN, ae, cO, ba, cP, cQ, g, cR, cS, bb, bc, aD, cT, af, cU, cV int32
	var cW, cX, cY, ag, cZ, c0, c1, c2, T, bd, be, bf, c3, c4, c5, c6 int32
	var c7, c8, c9, aE, da, aF, db, dc, dd, ah, aG, aH, de, bg, df, dg int32
	var aI, dh, di, ai, dj, bh, dk, bi, dl, bj, dm, bk, bl, bm, dn, do int32
	var dp, dq, dr, ds, aj, dt, du, dv, bn, dw, y, dx, dy, dz, ak, dA int32
	var dB, dC, e, dD, bo, bp, bq, br, dE, bs, dF, bt, aJ, al, U, V int32
	var dG, bu, dH, dI, dJ, dK, dL, bv, dM, dN, am, bw, dO, aK, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, bx, dX, dY, aL, dZ, by, d0, d1, aM, d2 int32
	var d3, d4, d5, d6, d7, bz, d8, d9, ea, bA, eb, aN, ec, an, ao, ed int32
	var W, ee, ef, eg, eh, ei, ap, ej, ek, el, em, X, bB, bC, bD, en int32
	var eo, ep, eq, er, es, et, bE, eu, ev, aO, aP, bF, C, aQ, aq, bG int32
	var ew, ex, aR, ey, bH, ez, eA, eB, eC, bI, bJ, eD, eE, eF, eG, eH int32
	var eI, eJ, ar, eK, eL, eM, bK, eN, bL, eO, bM, eP, bN, eQ, z, D int32
	var i, Y, K, G, H, eR, as, eS, aS, eT, at, bO, eU, aT, aU, eV int32
	var eW, au, aV, eX, eY, eZ, j, e0, bP, bQ, e1, e2, av, aw, e3, bR int32
	var e4, Z, ax, e5, e6, e7, h, e8, bS, bT, bU, aW, aX, bV, bW, e9 int32
	var fa, ay, aY, bX, bY, fb, bZ, fc, fd, k, fe, ff, b0, az, fg, q int32
	var r, s, t, u, v, w, x, fh, fi, fj, fk, fl, fm, B, fn, fo int32
	var fp int32
	var b1, fq, fr, b2, fs, ft, b3, fu, fv, b4, fw, fx, b5, fy, fz int64
	_ = ez
	I = 0
	b6 = m.G1
	if b6 == 2 {
		goto j
	}
	c = l0
	d = l1
	f = l2
	aa = l3
	l = l4
	aZ = I
	a0 = I
	E = I
	a1 = I
	n = I
k:
	cl = m.G1
	if cl == 2 {
		goto l
	}
	o = I
m:
	cs = m.G1
	if cs == 0 {
		goto n
	}
	aA = aZ
	p = a0
	L = a1
o:
	cu = m.G1
	a4 = 0
	if base.B2i32(cu == a4)|base.B2i32(o == a4) != 0 {
		goto p
	}
	N = aa
q:
	cx = m.G1
	if cx != 0 {
		goto r
	}
	O = base.B2i32(N == 0)
s:
	cy = m.G1
	if cy == 0 {
		goto t
	}
	ab = N
u:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	aB = ab
x:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	P = aB
z:
	cE = m.G1
	if cE != 0 {
		goto A
	}
	Q = base.B2i32(P == 0)
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	ac = P
D:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
F:
	a6 = ac
G:
	cI = m.G1
	if cI != 0 {
		goto H
	}
	ad = base.B2i32(d == 0)
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	S = ad
	J = Q
	F = E
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	ae = S
M:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(o == 4) != 0 {
		goto N
	}
	g = ae
O:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	aD = g
Q:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
	y = J
S:
	dx = m.G1
	if dx == 0 {
		goto T
	}
	ak = aD
U:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 6) != 0 {
		goto V
	}
	e = ak
W:
	dD = m.G1
	if dD == 0 {
		goto X
	}
	aJ = d
	al = f
	U = F
	V = n
Y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(o == 7) != 0 {
		goto Z
	}
	aN = c
aa:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
	an = aN
	ao = aJ
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(o == 8) != 0 {
		goto ad
	}
	bL = an
ae:
	eO = m.G1
	if eO == 0 {
		goto af
	}
	z = bL
	D = ao
	i = al
	Y = e
	K = y
	G = U
	H = V
b:
	eR = m.G1
	if eR != 0 {
		goto ag
	}
	as = base.B2i32(i == 0)
ah:
	eS = m.G1
	if eS == 0 {
		goto ai
	}
	au = as
	aV = K
aj:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(o == 9) != 0 {
		goto ak
	}
	j = au
al:
	e0 = m.G1
	if e0 == 0 {
		goto am
	}
	av = j
	aw = aV
c:
	e3 = m.G1
	if e3 == 0 {
		goto an
	}
	Z = av
	ax = aw
ao:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(o == 10) != 0 {
		goto ap
	}
	h = ax
aq:
	e8 = m.G1
	if e8 == 0 {
		goto ar
	}
	ay = z
	aY = i
	bX = G
	bY = H
as:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(o == 11) != 0 {
		goto at
	}
	k = Z
au:
	fe = m.G1
	if fe == 0 {
		goto av
	}
aw:
	az = k
d:
	fg = m.G1
	if fg == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 40
	ca = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cb
	d = ck
	f = cc
	aa = cd
	l = ce
	aZ = cf
	a0 = cg
	E = ch
	a1 = ci
	n = cj
	goto k
a:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = x
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = w
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 40
	m.StepsLeft = b
	return 0
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	o = cr
	goto m
n:
	a2 = m.G0
	a3 = a2 - 32
	m.G0 = a3
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	aA = a2
	p = a3
	L = ct
	goto o
p:
	m.StepsLeft = b - 1
	cv = Fn7981(m, c, d)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		q = c
		r = d
		s = f
		t = aa
		u = aA
		v = E
		w = n
		x = 0
		goto a
	}
	N = cv
	goto q
r:
	O = aA
	goto s
t:
	if O != 0 {
		aB = N
		goto x
	}
	ab = N + 4
	goto u
v:
	m.StepsLeft = b - 1
	Fn7821(m, c, ab, 25233279)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cA = m.G1
	if cA == a5 {
		q = c
		r = d
		s = f
		t = ab
		u = O
		v = E
		w = n
		x = a5
		goto a
	}
	goto w
y:
	m.StepsLeft = b - 1
	cC = Fn7981(m, c, f)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		q = c
		r = d
		s = f
		t = aB
		u = O
		v = E
		w = n
		x = 2
		goto a
	}
	P = cC
	goto z
A:
	Q = O
	goto B
C:
	if Q != 0 {
		a6 = P
		goto G
	}
	ac = P + 4
	goto D
E:
	m.StepsLeft = b - 1
	Fn7821(m, c, ac, 25233279)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		q = c
		r = d
		s = f
		t = ac
		u = Q
		v = E
		w = n
		x = 3
		goto a
	}
	goto F
H:
	ad = a6
	goto I
J:
	if ad != 0 {
		z = c
		D = d
		i = f
		Y = ad
		K = Q
		G = E
		H = n
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = base.B2i32(aC&32512 != 17920)
	if aC&32512 != 17920 {
		goto ay
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cK = base.B2i32(R == 0)
	if R == 0 {
		z = c
		D = d
		i = f
		Y = cK
		K = R
		G = a7
		H = n
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	a8 = R
	a9 = cL
az:
	S = int32(uint32(a9)>>8)&127 - 68
	J = a8
	F = a7
	goto K
ay:
	a8 = d
	a9 = aC
	goto az
L:
	switch S {
	case 0:
		aD = S
		goto Q
	case 1:
	default:
		z = c
		D = d
		i = f
		Y = S
		K = J
		G = F
		H = n
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ae = cN
	goto M
N:
	ba = 4
	m.StepsLeft = b - 1
	cP = Fn7413(m, ae, 57, 36, ba)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		q = c
		r = d
		s = f
		t = ae
		u = J
		v = F
		w = n
		x = ba
		goto a
	}
	g = cP
	goto O
P:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b1
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b1
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 14592
	fq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = fr
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+28))) = f
	*(*int32)(unsafe.Add(a, uint32(g+24))) = d
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cS&32767 | L<<15
	bb = c + 208
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bc
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + 1
	az = g
	goto d
R:
	af = 0
	cU = m.G1
	if cU == 2 {
		goto aA
	}
	T = J
	bd = af
	be = af
	bf = af
aB:
	c3 = m.G1
	if c3 == 2 {
		goto aC
	}
	aE = af
aD:
	da = m.G1
	if da == 0 {
		goto aE
	}
	ah = bd
	aG = be
	aH = bf
aF:
	de = m.G1
	bg = 0
	if base.B2i32(de == bg)|base.B2i32(aE == bg) != 0 {
		goto aG
	}
	aI = ah
aH:
	dh = m.G1
	if dh == 0 {
		goto aI
	}
	ai = T
aJ:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aE == 1) != 0 {
		goto aK
	}
	bj = ai
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dw = m.G1
	if dw == 1 {
		q = c
		r = d
		s = f
		t = aD
		u = J
		v = F
		w = n
		x = 5
		goto a
	}
	y = bn
	goto S
aA:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	T = cZ
	bd = c2
	be = c0
	bf = c1
	goto aB
f:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bm
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aH
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	bn = 0
	goto e
aC:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto aD
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(T+24)))
	db = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	dc = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	ah = dd
	aG = db
	aH = dc
	goto aF
aG:
	m.StepsLeft = b - 1
	df = Fn9549(m, aG, aH, ah)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bk = T
		bl = ah
		bm = 0
		goto f
	}
	aI = df
	goto aH
aI:
	di = *(*int32)(unsafe.Add(a, uint32(T+28)))
	ai = di
	goto aJ
aK:
	bh = 0
	m.StepsLeft = b - 1
	dk = Fn8817(m, aI, ai, bh, bh)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dl = m.G1
	if dl == bi {
		bk = ai
		bl = aI
		bm = bi
		goto f
	}
	bj = dk
	goto aL
aM:
	bn = bj
	goto e
T:
	dy = base.B2i32(y == 2)
	if y == 2 {
		z = c
		D = d
		i = f
		Y = dy
		K = y
		G = F
		H = n
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ak = dz
	goto U
V:
	m.StepsLeft = b - 1
	dB = Fn7413(m, ak, 57, 36, 4)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		q = c
		r = d
		s = f
		t = ak
		u = y
		v = F
		w = n
		x = 6
		goto a
	}
	e = dB
	goto W
X:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b2
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b2
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 14592
	fs = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ft
	bo = e + 32
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*int32)(unsafe.Add(a, uint32(e+28))) = f
	*(*int32)(unsafe.Add(a, uint32(e+24))) = d
	bq = c + 208
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = br
	*(*int32)(unsafe.Add(a, uint32(bq))) = br + 1
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = dE << 15
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	bt = bs | dF&32767
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	aJ = bt
	al = bs
	U = bp
	V = bo
	goto Y
Z:
	bu = 0
	dH = m.G1
	if dH == 2 {
		goto aN
	}
	am = y
	bw = bu
aO:
	dO = m.G1
	if dO != 0 {
		goto aP
	}
	aK = 0
aQ:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aR
	}
	bx = bu
aS:
	if base.B2i32(dP == 0)|base.B2i32(bx == 0) != 0 {
		goto aT
	}
	aL = am
aU:
	dZ = m.G1
	if dZ == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		q = c
		r = aJ
		s = al
		t = e
		u = y
		v = U
		w = V
		x = 7
		goto a
	}
	aN = bA
	goto aa
aW:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aK
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bA = 0
	goto g
aN:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bv)))
	dN = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	am = dM
	bw = dN
	goto aO
aP:
	aK = bw
	goto aQ
aR:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bx = dW
	goto aS
aT:
	m.StepsLeft = b - 1
	dX = Fn4608(m, am)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aW
	}
	aL = dX
	goto aU
aV:
	if aL < 0 {
		aM = aK
		goto h
	}
	by = aL & 16777215
	d0 = *(*int32)(unsafe.Add(a, _consts[95]))
	if d0 <= by {
		aM = 0
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[96])))
	aM = d1
h:
	bA = aM
	goto g
ab:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 3843
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aN
	an = y + 20
	ao = p + 8
	goto ac
ad:
	W = 0
	ee = m.G1
	if ee == 2 {
		goto aX
	}
	X = an
	bB = W
	bC = W
	bD = W
aY:
	en = m.G1
	if en == 2 {
		goto aZ
	}
	bE = W
a0:
	eu = m.G1
	if eu == 0 {
		goto a1
	}
	C = bB
	aQ = bC
	aq = bD
	bG = W
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	aR = X
a4:
	ey = m.G1
	bH = 0
	if base.B2i32(ey == bH)|base.B2i32(bE == bH) != 0 {
		goto a5
	}
a6:
	eB = m.G1
	if eB == 0 {
		goto a7
	}
	bI = aq
a8:
	bJ = bI
a9:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eN = m.G1
	if eN == 1 {
		q = an
		r = ao
		s = al
		t = e
		u = y
		v = U
		w = V
		x = 8
		goto a
	}
	bL = bK
	goto ae
aX:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ap)))
	ek = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	X = ej
	bB = ek
	bC = em
	bD = el
	goto aY
bb:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aQ
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	bK = 0
	goto i
aZ:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bE = et
	goto a0
a1:
	ev = m.G0
	aO = ev - 32
	m.G0 = aO
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = aP
	bF = *(*int32)(unsafe.Add(a, uint32(X+68)))
	C = aO
	aQ = bF
	aq = aP
	bG = base.B2i32(bF == aP)
	goto a2
a3:
	if bG != 0 {
		bJ = aq
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 3844
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = X
	ex = *(*int32)(unsafe.Add(a, uint32(X+60)))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = ex
	aR = C + 12
	goto a4
a5:
	m.StepsLeft = b - 1
	ez = Fn9455(m, aQ, 4306, aR)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bb
	}
	goto a6
a7:
	eC = *(*int32)(unsafe.Add(a, uint32(C)+24))
	bI = eC
	goto a8
ba:
	m.G0 = C + 32
	bK = bJ
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 28
	bM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bM != 0 {
		goto bc
	}
	bN = U
bd:
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ&32767 | L<<15
	az = e
	goto d
bc:
	eP = *(*int32)(unsafe.Add(a, uint32(bM+32)))
	bN = eP
	goto bd
ag:
	as = Y
	goto ah
ai:
	if as != 0 {
		av = as
		aw = K
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	eT = base.B2i32(aS&32512 != 17920)
	if aS&32512 != 17920 {
		goto be
	}
	at = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bO = base.B2i32(at == 0)
	if at == 0 {
		av = at
		aw = bO
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	aT = bO
	aU = eU
bf:
	eV = base.B2i32(aU&32512 != 17664)
	if aU&32512 != 17664 {
		av = eV
		aw = aT
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(z+204)))
	au = eW
	aV = aT
	goto aj
be:
	aT = eT
	aU = aS
	goto bf
ak:
	m.StepsLeft = b - 1
	eY = Fn7413(m, au, 58, 32, 4)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		q = z
		r = D
		s = i
		t = au
		u = aV
		v = G
		w = H
		x = 9
		goto a
	}
	j = eY
	goto al
am:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = b3
	*(*int64)(unsafe.Add(a, uint32(j+12))) = b3
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 14848
	fu = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = fv
	*(*int32)(unsafe.Add(a, uint32(j+28))) = D
	*(*int32)(unsafe.Add(a, uint32(j+24))) = i
	bP = z + 208
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(j)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e1&32767 | e2<<15
	az = j
	goto d
an:
	bR = z + 204
	e4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	Z = bR
	ax = e4
	goto ao
ap:
	m.StepsLeft = b - 1
	e6 = Fn7413(m, ax, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		q = z
		r = D
		s = i
		t = Z
		u = ax
		v = G
		w = H
		x = 10
		goto a
	}
	h = e6
	goto aq
ar:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = b4
	*(*int64)(unsafe.Add(a, uint32(h+12))) = b4
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 11008
	bS = 12
	fw = *(*int64)(unsafe.Add(a, uint32(i+bS)))
	*(*int64)(unsafe.Add(a, uint32(h+bS))) = fw
	bT = 4
	bU = i + bT
	fx = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(h+bT))) = fx
	aW = z + 208
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + bV
	bW = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = bV
	*(*int32)(unsafe.Add(a, uint32(h+24))) = i
	*(*int32)(unsafe.Add(a, uint32(h+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+20))) = aX
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e9&32767 | bW<<15
	fa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ay = aW
	aY = fa
	bX = bW
	bY = aX
	goto as
at:
	bZ = 36
	m.StepsLeft = b - 1
	fc = Fn7413(m, aY, bZ, bZ, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		q = ay
		r = D
		s = aY
		t = Z
		u = h
		v = bX
		w = bY
		x = 11
		goto a
	}
	k = fc
	goto au
av:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = b5
	*(*int64)(unsafe.Add(a, uint32(k+12))) = b5
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 9216
	fy = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k+12))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k+4))) = fz
	*(*int32)(unsafe.Add(a, uint32(k+32))) = h
	*(*int32)(unsafe.Add(a, uint32(k+28))) = 143
	*(*int32)(unsafe.Add(a, uint32(k+24))) = D
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ff&32767 | L<<15
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = b0
	*(*int32)(unsafe.Add(a, uint32(ay))) = b0 + 1
	goto aw
ax:
	m.G0 = p + 32
	m.StepsLeft = b
	return az
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ea, eb, ec, ed, ee, e, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, cm, v, p, Z, q, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, eu, ev, ew, ex, ey, ez, eA, r, eB, eC, cx int32
	var bi, d, eD, N, eE, ai, ay, eF, cy, eG, cz, w, eH, cA, cB, i int32
	var cC, cD, az, cE, cF, eI, cG, aa, eJ, aA, eK, cH, bj, eL, aB, bk int32
	var cI, f, O, aC, s, h, U, P, aj, aD, eM, aE, ak, eN, eO, aF int32
	var eP, cJ, eQ, eR, aG, eS, eT, cK, cL, cM, bl, aH, aI, eU, eV, aJ int32
	var eW, eX, cN, eY, bm, cO, eZ, cP, bn, c, n, k, o, e0, bo, e1 int32
	var cQ, cR, aK, e2, cS, j, Q, aL, t, e3, V, e4, e5, e6, e7, e8 int32
	var e9, cT, fa, fb, aM, bp, fc, fd, fe, ff, fg, fh, fi, fj, cU, fk int32
	var fl, cV, fm, fn, fo, fp, fq, fr, fs, cW, ft, fu, fv, cX, fw, u int32
	var fx, al, aN, fy, fz, cY, cZ, c0, bq, aO, aP, fA, c1, fB, fC, br int32
	var fD, ab, aQ, ac, ad, c2, fE, fF, W, ae, fG, aR, fH, fI, fJ, fK int32
	var fL, aS, fM, fN, fO, fP, aT, bs, bt, c3, fQ, fR, fS, fT, fU, fV int32
	var fW, c4, fX, fY, fZ, bu, bv, f0, c5, f1, f2, c6, f3, f4, f5, f6 int32
	var f7, f8, f9, aU, ga, gb, gc, c7, gd, am, ge, c8, gf, aV, gg, gh int32
	var gi, gj, gk, bw, gl, gm, gn, c9, bx, by, gp, aW, gq, gr, gs, gt int32
	var gu, gv, gw, bz, gx, da, gy, gz, bA, gA, db, bB, bC, gB, gC, gD int32
	var gE, gF, aX, gG, gH, dc, gI, dd, de, gJ, df, dg, dh, di, gK, gL int32
	var gM, gN, gO, gP, bD, gQ, gR, gS, dj, gT, aY, gU, dk, X, an, R int32
	var ao, ap, S, gV, aq, af, ar, dl, bE, bF, dm, dn, gW, do, bG, dp int32
	var dq, dr, bH, bI, ag, ah, ds, gX, dt, du, dv, gY, dw, dx, dy, gZ int32
	var dz, dA, dB, g0, dC, dD, dE, bJ, aZ, bK, bL, dF, g1, dG, bM, bN int32
	var a0, dH, dI, g2, dJ, bO, a1, a2, a3, a4, a5, g3, dK, g4, g5, g6 int32
	var g7, g8, a6, g9, ha, hb, hc, bP, bQ, as, dL, hd, he, hf, hg, hh int32
	var hi, hj, dM, hk, hl, bR, bS, hm, dN, hn, ho, dO, hp, hq, hr, hs int32
	var ht, hu, hv, a7, hw, hx, hy, dP, hz, bT, hA, at, bU, bV, a8, bW int32
	var bX, bY, bZ, b0, hB, a9, hC, dQ, hD, hE, hF, hG, hH, ba, hI, hJ int32
	var hK, hL, b1, b2, bb, dR, hM, hN, hO, hP, hQ, hR, hS, dS, hT, hU int32
	var b3, b4, hV, dT, hW, hX, hY, hZ, h0, h1, h2, h3, h4, bc, h5, h6 int32
	var h7, h8, dU, dV, dW, b5, dX, dY, dZ, d0, d1, h9, au, ia, ib, ic int32
	var id, ie, av, ig, ih, ii, ij, ik, T, b6, d2, b7, b8, il, im, in int32
	var io, ip, iq, ir, bd, is, it, b9, Y, iu, d3, iv, iw, be, ix, d4 int32
	var ca, bf, iy, iz, d5, iA, d6, iB, iC, iD, d7, iE, bg, bh, aw, iF int32
	var cb, iG, iH, cc, iI, cd, ce, d8, iJ, iK, cf, cg, iL, d9, iM, iN int32
	var iO, ch, ci, cj, ck, cl, iP, iQ, iR, iS, iT, iU, ax, iV, iW, iX int32
	var iY, iZ, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, i0, i1, i2, i3, i4, i5, g, i6, i7, i8 int32
	_, _ = hW, iM
	l = 0
	ea = m.G1
	if ea == 2 {
		goto q
	}
	cm = l0
	v = l1
	p = l2
	Z = l3
	q = l4
	cn = l
	co = l
	cp = l
	cq = l
	cr = l
	cs = l
	ct = l
	cu = l
	cv = l
	cw = l
r:
	eu = m.G1
	if eu == 2 {
		goto s
	}
	r = l
t:
	eB = m.G1
	if eB == 0 {
		goto u
	}
	bi = cm
	d = cr
v:
	eD = m.G1
	if eD == 0 {
		goto w
	}
	f = bi
	O = cn
	aC = co
	s = cp
	h = cq
	U = cs
	P = ct
	aj = cu
	aD = cv
x:
	eM = m.G1
	if eM == 0 {
		goto y
	}
	aE = aC
	ak = cw
z:
	eN = m.G1
	if eN == 0 {
		goto A
	}
	aF = aE
B:
	eP = m.G1
	cJ = 0
	if base.B2i32(eP == cJ)|base.B2i32(r == cJ) != 0 {
		goto C
	}
	aG = U
D:
	eS = m.G1
	if eS != 0 {
		goto E
	}
	eT = base.B2i32(uint32(s) < uint32(aG))
	if uint32(s) < uint32(aG) {
		goto F
	}
	cK = 25404709
G:
	cL = eT
	cM = cK
H:
	bl = cL
	aH = aG
	aI = cM
I:
	eU = m.G1
	if eU == 0 {
		goto J
	}
	aJ = bl
K:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(r == 1) != 0 {
		goto L
	}
	bm = P
M:
	if uint32(bm) < uint32(h) {
		goto N
	}
	cO = 25404709
O:
	eZ = m.G1
	if eZ != 0 {
		goto P
	}
	cP = cO
Q:
	bn = aJ
	c = aH
	n = bm
	k = aI
	o = cP
g:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	j = p
	Q = Z
	aL = bn
	t = s
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	V = aj
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
	u = q
W:
	fx = m.G1
	if fx == 0 {
		goto X
	}
	bq = v
	aO = O
	aP = aL
Y:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(r == 3) != 0 {
		goto Z
	}
	br = bq
aa:
	fD = m.G1
	if fD == 0 {
		X = br
		an = Q
		R = u
		ao = aO
		ap = aP
		S = V
		goto b
	}
	ab = br
	aQ = u
	ac = aO
	ad = aP
	c2 = V
ab:
	fE = m.G1
	if fE == 0 {
		goto ac
	}
	W = Q
	ae = c2
ad:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(r == 4) != 0 {
		goto ae
	}
	am = aQ
af:
	ge = m.G1
	if ab != 0 {
		goto ag
	}
	c8 = 1
ah:
	if c8 == 0 {
		X = ab
		an = W
		R = am
		ao = ac
		ap = ad
		S = ae
		goto b
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(r == 5) != 0 {
		goto ai
	}
	aY = ab
aj:
	gU = m.G1
	if gU == 0 {
		goto ak
	}
	dk = ae
al:
	X = aY
	an = W
	R = am
	ao = ac
	ap = ad
	S = dk
b:
	gV = m.G1
	if gV == 0 {
		goto am
	}
	bO = f
	a1 = an
	a2 = ao
	a3 = ap
	a4 = t
	a5 = h
an:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(r == 6) != 0 {
		goto ao
	}
	bT = bO
ap:
	hA = m.G1
	if hA == 0 {
		goto aq
	}
	at = bT
	bU = X
	bV = a1
	a8 = R
	bW = a2
	bX = a3
	bY = a4
	bZ = a5
	b0 = S
ar:
	hB = m.G1
	if hB == 0 {
		goto as
	}
	a9 = at
at:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(r == 7) != 0 {
		goto au
	}
av:
	dU = a9
	dV = bU
	dW = bV
	b5 = a8
	dX = bW
	dY = bX
	dZ = bY
	d0 = bZ
	d1 = b0
aw:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(r == 8) != 0 {
		goto ax
	}
c:
	iZ = m.G1
	if iZ == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
q:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 60
	ee = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+24))
	el = *(*int32)(unsafe.Add(a, uint32(e)+28))
	em = *(*int32)(unsafe.Add(a, uint32(e)+32))
	en = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	er = *(*int32)(unsafe.Add(a, uint32(e)+52))
	es = *(*int32)(unsafe.Add(a, uint32(e)+56))
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = ef
	v = et
	p = eg
	Z = eh
	q = ei
	cn = ej
	co = ek
	cp = el
	cq = em
	cr = en
	cs = ep
	ct = eo
	cu = eq
	cv = er
	cw = es
	goto r
a:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = L
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = K
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 60
	m.StepsLeft = b
	return
s:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	r = eA
	goto t
u:
	eC = m.G0
	cx = eC + -64
	m.G0 = cx
	bi = base.B2i32(p == 0)
	d = cx
	goto v
w:
	if bi != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(q+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ai = N + eE
	if uint32(ai) <= uint32(N) {
		w = ai
		goto d
	}
	ay = ai - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if eF != 10 {
		w = ai
		goto d
	}
	if uint32(ay) <= uint32(N) {
		goto aA
	}
	cy = ai - 2
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if eG == 13 {
		goto aB
	}
	cz = ay
aC:
	w = cz
d:
	eH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if eH != Z {
		goto aD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cA < w-N {
		goto aE
	}
	cB = w
aF:
	i = cB
aG:
	cC = 30
	if cC < i-N {
		goto aH
	}
	cD = N
aI:
	az = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = i + az
	if uint32(cE) <= uint32(cD) {
		goto aK
	}
	cF = az - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cF+i))))
	if eI != 10 {
		az = cF
		goto aJ
	}
aK:
	cG = 30
	if cG < w-i {
		goto aL
	}
	aa = w
aM:
	eJ = base.B2i32(uint32(aa) <= uint32(i))
	if uint32(aa) <= uint32(i) {
		aB = i
		bk = eJ
		goto h
	}
	aA = i
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cH = eK - 10
	switch cH {
	case 0, 3:
		aB = aA
		bk = cH
		goto h
	default:
	}
	bj = aA + 1
	eL = base.B2i32(bj != aa)
	if bj != aa {
		aA = bj
		goto aN
	}
	aB = aa
	bk = eL
h:
	cI = aB - i - az
	f = i
	O = cI
	aC = base.B2i32(5 <= cI)
	s = N
	h = w
	U = cE
	P = aB
	aj = bk
	aD = 25404709
	goto x
aA:
	w = ay
	goto d
aB:
	cz = cy
	goto aC
aD:
	i = w
	goto aG
aE:
	cB = N + cA
	goto aF
aH:
	cD = i - cC
	goto aI
aL:
	aa = i + cG
	goto aM
y:
	if aC != 0 {
		aE = base.B2i32(uint32(s) < uint32(U))
		ak = 25404709
		goto z
	}
	bn = aC
	c = U
	n = P
	k = aD
	o = 25404709
	goto g
A:
	if aE == 0 {
		bl = aE
		aH = U
		aI = 25404709
		goto I
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aF = eO
	goto B
C:
	m.StepsLeft = b - 1
	eQ = Fn8962(m, aF, s, U, f)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		x = f
		y = v
		z = p
		A = Z
		B = q
		C = O
		D = aF
		E = s
		F = h
		G = U
		H = P
		I = aj
		J = aD
		K = ak
		L = 0
		goto a
	}
	aG = eQ
	goto D
E:
	cL = aF
	cM = aD
	goto H
F:
	cK = 25348511
	goto G
J:
	if uint32(h) <= uint32(P) {
		bn = bl
		c = aH
		n = P
		k = aI
		o = ak
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aJ = eV
	goto K
L:
	m.StepsLeft = b - 1
	eX = Fn8962(m, aJ, f, P, h)
	a = m.M
	b = m.StepsLeft
	cN = 1
	eY = m.G1
	if eY == cN {
		x = f
		y = v
		z = p
		A = Z
		B = q
		C = O
		D = aJ
		E = s
		F = h
		G = aH
		H = P
		I = aj
		J = aI
		K = ak
		L = cN
		goto a
	}
	bm = eX
	goto M
N:
	cO = 25348511
	goto O
P:
	cP = ak
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z == bo {
		goto aO
	}
	aK = s
aP:
	if O <= 4 {
		goto aQ
	}
aR:
	if uint32(aK) < uint32(c) {
		goto aS
	}
	cS = aK
aT:
	j = cS
	Q = base.B2i32(v&-3 == 0)
	aL = bo
	t = aK
	goto S
aO:
	e1 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cQ = s + e1
	if uint32(f) < uint32(cQ) {
		goto aU
	}
	cR = cQ
aV:
	aK = cR
	goto aP
aU:
	cR = f
	goto aV
aQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bo == e2 {
		goto c
	}
	goto aR
aS:
	cS = c
	goto aT
T:
	if Q != 0 {
		ab = v
		aQ = q
		ac = O
		ad = aL
		c2 = aj
		goto ab
	}
	V = 0
	goto U
V:
	e5 = m.G1
	if e5 == 2 {
		goto aW
	}
	aM = v
	bp = 3601
aX:
	fc = m.G1
	fd = m.G1
	if fd == 2 {
		goto aY
	}
	cU = 0
aZ:
	if base.B2i32(fc == 0)|base.B2i32(cU == 0) != 0 {
		goto a0
	}
	cV = aM
a1:
	fm = m.G1
	if fm == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fw = m.G1
	if fw == 1 {
		x = f
		y = v
		z = j
		A = Q
		B = q
		C = O
		D = aL
		E = t
		F = h
		G = c
		H = n
		I = V
		J = k
		K = o
		L = 2
		goto a
	}
	u = cX
	goto W
aW:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(cT)))
	fb = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	aM = fa
	bp = fb
	goto aX
a3:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aM
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bp
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	cX = 0
	goto i
aY:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cU = fj
	goto aZ
a0:
	m.StepsLeft = b - 1
	fk = Fn10693(m, aM, bp, 2)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto a3
	}
	cV = fk
	goto a1
a2:
	cX = cV
	goto i
X:
	al = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if al <= 0 {
		X = v
		an = Q
		R = u
		ao = O
		ap = al
		S = V
		goto b
	}
	aN = u + 16
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if fy&32 != 0 {
		goto a4
	}
	cY = aN
a5:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+al-1))))
	c0 = base.B2i32(cZ == 10)
	if cZ == 10 {
		X = c0
		an = Q
		R = u
		ao = aN
		ap = al
		S = V
		goto b
	}
	bq = c0
	aO = aN
	aP = al
	goto Y
a4:
	fz = *(*int32)(unsafe.Add(a, uint32(aN)))
	cY = fz
	goto a5
Z:
	c1 = 1
	m.StepsLeft = b - 1
	fB = Fn9569(m, u, 25404706, c1)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == c1 {
		x = f
		y = bq
		z = j
		A = Q
		B = u
		C = aO
		D = aP
		E = t
		F = h
		G = c
		H = n
		I = V
		J = k
		K = o
		L = 3
		goto a
	}
	br = fB
	goto aa
ac:
	fF = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	W = fF
	ae = 0
	goto ad
ae:
	aR = 0
	fH = m.G1
	if fH == 2 {
		goto a6
	}
	aT = aR
	bs = aR
	bt = W
	c3 = aR
a7:
	fQ = m.G1
	if fQ == 2 {
		goto a8
	}
	c4 = aR
a9:
	fX = m.G1
	if fX == 0 {
		goto ba
	}
	bu = bt
	bv = c3
bb:
	f0 = m.G1
	c5 = 0
	if base.B2i32(f0 == c5)|base.B2i32(c4 == c5) != 0 {
		goto bc
	}
	c6 = aT
bd:
	f3 = m.G1
	if f3 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gd = m.G1
	if gd == 1 {
		x = f
		y = ab
		z = j
		A = W
		B = aQ
		C = ac
		D = ad
		E = t
		F = h
		G = c
		H = n
		I = ae
		J = k
		K = o
		L = 4
		goto a
	}
	am = c7
	goto af
a6:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 16
	fL = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(aS)))
	fN = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = fM
	bs = fN
	bt = fO
	c3 = fP
	goto a7
bf:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bv
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	c7 = 0
	goto j
a8:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	c4 = fW
	goto a9
ba:
	fY = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	fZ = Fn4604(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = fZ
	bv = fY
	goto bb
bc:
	m.StepsLeft = b - 1
	f1 = Fn9555(m, bv, aT, bs, bu)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bf
	}
	c6 = f1
	goto bd
be:
	c7 = c6
	goto j
ag:
	c8 = ge
	goto ah
ai:
	aV = 0
	gg = m.G1
	if gg == 2 {
		goto bg
	}
	c9 = aV
	bx = aV
	by = aV
bh:
	gp = m.G1
	if gp != 0 {
		goto bi
	}
	aW = 0
bj:
	gq = m.G1
	if gq == 2 {
		goto bk
	}
	bz = aV
bl:
	gx = m.G1
	da = 0
	if base.B2i32(gx == da)|base.B2i32(bz == da) != 0 {
		goto bm
	}
	bA = bx
bn:
	gA = m.G1
	if gA == 0 {
		goto bo
	}
	bB = bA
	bC = by
bp:
	gB = m.G1
	if gB == 0 {
		goto bq
	}
	aX = aW
br:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bz == 1) != 0 {
		goto bs
	}
	dd = aX
bt:
	de = dd
bu:
	gJ = m.G1
	if gJ == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gT = m.G1
	if gT == 1 {
		x = f
		y = ab
		z = j
		A = W
		B = am
		C = ac
		D = ad
		E = t
		F = h
		G = c
		H = n
		I = ae
		J = k
		K = o
		L = 5
		goto a
	}
	aY = dj
	goto aj
bg:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 12
	gk = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	gm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	c9 = gl
	bx = gn
	by = gm
	goto bh
l:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = di
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = df
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dh
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	dj = 0
	goto k
bi:
	aW = c9
	goto bj
bk:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bz = gw
	goto bl
bm:
	m.StepsLeft = b - 1
	gy = Fn8397(m)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		df = aW
		dg = bx
		dh = by
		di = 0
		goto l
	}
	bA = gy
	goto bn
bo:
	db = *(*int32)(unsafe.Add(a, _consts[103]))
	bB = base.B2i32(bA == db)
	bC = db
	goto bp
bq:
	if bB == 0 {
		goto bw
	}
bx:
	gE = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	gF = Fn12677(m, gE)
	a = m.M
	b = m.StepsLeft
	aX = gF
	goto br
bw:
	gC = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+8)))
	if 0 <= gD {
		de = aW
		goto bu
	}
	goto bx
bs:
	m.StepsLeft = b - 1
	gH = Fn12559(m, aX)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gI = m.G1
	if gI == dc {
		df = aX
		dg = bB
		dh = bC
		di = dc
		goto l
	}
	dd = gH
	goto bt
bv:
	dj = de
	goto k
ak:
	if aY != 0 {
		at = f
		bU = aY
		bV = W
		a8 = am
		bW = ac
		bX = ad
		bY = t
		bZ = h
		b0 = ae
		goto ar
	}
	dk = 1
	goto al
am:
	if uint32(f) < uint32(h) {
		goto by
	}
	aq = h
bz:
	af = d - (aq-c+17)&-16
	m.G0 = af
	if uint32(j) <= uint32(c) {
		aZ = af
		bK = c
		bL = t
		goto m
	}
	if uint32(t) < uint32(c) {
		goto bA
	}
	ar = t
bB:
	dl = (ar - c) & 3
	if dl != 0 {
		goto bC
	}
	bH = af
	bI = c
bD:
	if 4294967292 < uint32(c-ar) {
		aZ = bH
		bK = bI
		bL = ar
		goto m
	}
	ag = bH
	ah = bI
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = 9
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if gX == ds {
		goto bF
	}
	dt = 32
bG:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dt)
	du = 1
	dv = 9
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(ah+du))))
	if gY == dv {
		goto bH
	}
	dw = 32
bI:
	*(*uint8)(unsafe.Add(a, uint32(ag+du))) = uint8(dw)
	dx = 2
	dy = 9
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+dx))))
	if gZ == dy {
		goto bJ
	}
	dz = 32
bK:
	*(*uint8)(unsafe.Add(a, uint32(ag+dx))) = uint8(dz)
	dA = 3
	dB = 9
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+dA))))
	if g0 == dB {
		goto bL
	}
	dC = 32
bM:
	*(*uint8)(unsafe.Add(a, uint32(ag+dA))) = uint8(dC)
	dD = 4
	dE = ag + dD
	bJ = ah + dD
	if uint32(bJ) < uint32(j) {
		ag = dE
		ah = bJ
		goto bE
	}
	aZ = dE
	bK = bJ
	bL = ar
m:
	dF = n - c
	g1 = 94
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(g1)
	dG = 1
	bM = aZ + dG
	bN = bK + dG
	if uint32(bN) < uint32(aq) {
		goto bN
	}
	dH = bN
	dI = bM
bO:
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(g2)
	*(*int32)(unsafe.Add(a, uint32(d+20))) = af
	dJ = d + 16
	*(*int32)(unsafe.Add(a, uint32(dJ))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	bO = dJ
	a1 = aq
	a2 = dH
	a3 = dF
	a4 = bL
	a5 = af
	goto an
by:
	aq = f
	goto bz
bA:
	ar = c
	goto bB
bC:
	bE = af
	bF = c
	dm = dl
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 9
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if gW == dn {
		goto bQ
	}
	do = 32
bR:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(do)
	bG = 1
	dp = bE + bG
	dq = bF + bG
	dr = dm - bG
	if dr != 0 {
		bE = dp
		bF = dq
		dm = dr
		goto bP
	}
	bH = dp
	bI = dq
	goto bD
bQ:
	do = dn
	goto bR
bF:
	dt = ds
	goto bG
bH:
	dw = dv
	goto bI
bJ:
	dz = dy
	goto bK
bL:
	dC = dB
	goto bM
bN:
	a0 = aq - bN
	if a0 != 0 {
		goto bS
	}
bT:
	dH = a0
	dI = bM + a0
	goto bO
bS:
	base.MemoryFill(m, bM, int32(126), a0)
	goto bT
ao:
	dK = 0
	g4 = m.G1
	if g4 == 2 {
		goto bU
	}
	bP = R
	bQ = 25390683
	as = d
	dL = dK
bV:
	hd = m.G1
	if hd == 2 {
		goto bW
	}
	dM = dK
bX:
	hk = m.G1
	if hk == 0 {
		goto bY
	}
	bS = dL
bZ:
	hm = m.G1
	dN = 0
	if base.B2i32(hm == dN)|base.B2i32(dM == dN) != 0 {
		goto b0
	}
	dO = as
b1:
	hp = m.G1
	if hp == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hz = m.G1
	if hz == 1 {
		x = bO
		y = X
		z = j
		A = a1
		B = R
		C = a2
		D = a3
		E = a4
		F = a5
		G = c
		H = n
		I = S
		J = k
		K = o
		L = 6
		goto a
	}
	bT = dP
	goto ap
bU:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 16
	g8 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ha = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bP = g9
	bQ = ha
	as = hb
	dL = hc
	goto bV
b3:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bP
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bS
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	dP = 0
	goto n
bW:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dM = hj
	goto bX
bY:
	hl = m.G0
	bR = hl - 16
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = as
	bS = bR
	goto bZ
b0:
	m.StepsLeft = b - 1
	hn = Fn9408(m, bP, bQ, as)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		goto b3
	}
	dO = hn
	goto b1
b2:
	m.G0 = bS + 16
	dP = dO
	goto n
aq:
	if S == 0 {
		goto c
	}
	dU = bT
	dV = X
	dW = a1
	b5 = R
	dX = a2
	dY = a3
	dZ = a4
	d0 = a5
	d1 = S
	goto aw
as:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = o
	*(*int32)(unsafe.Add(a, uint32(d+56))) = at
	*(*int32)(unsafe.Add(a, uint32(d+52))) = n - at
	*(*int32)(unsafe.Add(a, uint32(d+48))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = at - j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j - c
	a9 = d + 32
	goto at
au:
	dQ = 0
	hD = m.G1
	if hD == 2 {
		goto b4
	}
	b1 = a8
	b2 = 25390698
	bb = a9
	dR = dQ
b5:
	hM = m.G1
	if hM == 2 {
		goto b6
	}
	dS = dQ
b7:
	hT = m.G1
	if hT == 0 {
		goto b8
	}
	b4 = dR
b9:
	hV = m.G1
	dT = 0
	if base.B2i32(hV == dT)|base.B2i32(dS == dT) != 0 {
		goto ca
	}
cb:
	hY = m.G1
	if hY == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h8 = m.G1
	if h8 == 1 {
		x = a9
		y = bU
		z = j
		A = bV
		B = a8
		C = bW
		D = bX
		E = bY
		F = bZ
		G = c
		H = n
		I = b0
		J = k
		K = o
		L = 7
		goto a
	}
	goto av
b4:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(ba)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	b1 = hI
	b2 = hJ
	bb = hK
	dR = hL
	goto b5
cd:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = b1
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = b4
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	goto o
b6:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	dS = hS
	goto b7
b8:
	hU = m.G0
	b3 = hU - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = bb
	b4 = b3
	goto b9
ca:
	m.StepsLeft = b - 1
	hW = Fn9408(m, b1, b2, bb)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cd
	}
	goto cb
cc:
	m.G0 = b4 + 16
	goto o
ax:
	au = 0
	ia = m.G1
	if ia == 2 {
		goto ce
	}
	T = b5
	b6 = au
	d2 = au
	b7 = au
	b8 = au
cf:
	il = m.G1
	if il == 2 {
		goto cg
	}
	bd = au
ch:
	is = m.G1
	if is == 0 {
		goto ci
	}
	Y = d2
cj:
	iu = m.G1
	d3 = 0
	if base.B2i32(iu == d3)|base.B2i32(bd == d3) != 0 {
		goto ck
	}
	be = b6
cl:
	ix = m.G1
	if ix == 0 {
		goto cm
	}
	ca = b7
	bf = b8
cn:
	iy = m.G1
	if iy == 0 {
		goto co
	}
	bg = T
	bh = be
	aw = ca
cp:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(bd == 1) != 0 {
		goto cq
	}
	cc = bg
cr:
	iI = m.G1
	if iI == 0 {
		goto cs
	}
	cd = cc
	ce = bh
	d8 = aw
ct:
	iJ = m.G1
	if iJ == 0 {
		goto cu
	}
	cf = cd
	cg = d8
cv:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(bd == 2) != 0 {
		goto cw
	}
e:
	iO = m.G1
	if iO == 0 {
		goto cx
	}
p:
	iY = m.G1
	if iY == 1 {
		x = dU
		y = dV
		z = j
		A = dW
		B = b5
		C = dX
		D = dY
		E = dZ
		F = d0
		G = c
		H = n
		I = d1
		J = k
		K = o
		L = 8
		goto a
	}
	goto c
ce:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 20
	ie = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(av)))
	ih = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(av)+4))
	T = ig
	b6 = ij
	d2 = ik
	b7 = ih
	b8 = ii
	goto cf
f:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = cl
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ch
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = ck
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 20
	goto p
cg:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	bd = ir
	goto ch
ci:
	it = m.G0
	b9 = it - 16
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = T
	Y = b9
	goto cj
ck:
	m.StepsLeft = b - 1
	iv = Fn8397(m)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		ch = T
		ci = b6
		cj = b7
		ck = b8
		cl = 0
		goto f
	}
	be = iv
	goto cl
cm:
	d4 = *(*int32)(unsafe.Add(a, _consts[103]))
	ca = d4
	bf = base.B2i32(be == d4)
	goto cn
co:
	if bf == 0 {
		goto cy
	}
cz:
	d6 = T + 16
	iB = *(*int32)(unsafe.Add(a, uint32(T+12)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if iC&32 != 0 {
		goto cA
	}
	d7 = d6
cB:
	iE = *(*int32)(unsafe.Add(a, _consts[104]))
	bg = iE
	bh = d7
	aw = iB
	goto cp
cy:
	iz = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	d5 = *(*int32)(unsafe.Add(a, uint32(iz+8)))
	iA = base.B2i32(0 <= d5)
	if 0 <= d5 {
		cd = T
		ce = be
		d8 = iA
		goto ct
	}
	goto cz
cA:
	iD = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = iD
	goto cB
cq:
	cb = 1
	m.StepsLeft = b - 1
	iG = Fn12686(m, bh, cb, aw, bg)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == cb {
		ch = bg
		ci = bh
		cj = aw
		ck = bf
		cl = cb
		goto f
	}
	cc = iG
	goto cr
cs:
	if uint32(aw) <= uint32(cc) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Y + 8
	goto e
cu:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cd
	iK = *(*int32)(unsafe.Add(a, _consts[105]))
	cf = iK
	cg = Y + 12
	goto cv
cw:
	d9 = 1
	m.StepsLeft = b - 1
	iM = Fn11004(m, ce, cf, d9, cg)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == d9 {
		ch = cf
		ci = ce
		cj = cg
		ck = bf
		cl = 2
		goto f
	}
	goto e
cx:
	m.G0 = Y + 16
	goto p
ay:
	m.G0 = d - -64
	goto az
}
func Fn8088(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, eQ, eR, eS, eT, eU, x, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, au, g, P, cq, bs, Q, bt, L, cr, Z, bu, N, e7 int32
	var e8, e9, fa, fb, fc, fd, h, fe, ff, cs, fg, av, D, fh, ct, fi int32
	var fj, fk, fl, fm, cu, fn, fo, aw, bv, fp, fq, fr, fs, ft, fu, fv int32
	var fw, cv, fx, fy, cw, fz, fA, fB, fC, fD, fE, fF, cx, fG, fH, fI int32
	var cy, fJ, c, fK, fL, fM, bw, fN, fO, ax, bx, d, fP, ay, fQ, aa int32
	var fR, fS, fT, fU, fV, az, fW, fX, fY, fZ, aA, cz, cA, cB, f0, f1 int32
	var f2, f3, f4, f5, f6, cC, f7, f8, by, cD, cE, cF, cG, cH, f9, aB int32
	var ga, cI, aC, cJ, aD, gb, cK, gc, cL, cM, cN, cO, cP, gd, bz, bA int32
	var ge, cQ, bB, gf, gg, gh, gi, gj, gk, gl, gm, aE, gn, gp, gq, cR int32
	var gr, bC, gs, gt, R, gu, gv, bD, gw, gx, gy, gz, gA, aF, gB, gC int32
	var gD, gE, bE, aG, cS, cT, gF, gG, gH, gI, gJ, gK, gL, cU, gM, gN int32
	var bF, bG, aH, gO, cV, gP, gQ, cW, gR, gS, cX, gT, gU, gV, gW, gX int32
	var gY, aI, gZ, g0, g1, cY, g2, cZ, e, g3, g4, E, g5, c0, g6, g7 int32
	var bH, g8, c1, g9, aJ, ha, hb, c2, hc, c3, y, S, c4, aK, hd, F int32
	var c5, aL, he, aM, hf, hg, c6, bI, hh, bJ, c7, hi, hj, c8, bK, hk int32
	var bL, c9, hl, bM, da, ab, bN, hm, db, bO, hn, dc, dd, ho, de, bP int32
	var df, dg, aN, hp, dh, di, bQ, aO, bR, dj, dk, dl, ac, ad, ae, af int32
	var ag, ah, bS, bT, bU, bV, bW, aP, hq, ai, hr, hs, ht, hu, hv, T int32
	var hw, hx, hy, hz, hA, hB, O, aj, aQ, dm, dn, bX, hC, hD, hE, hF int32
	var hG, hH, hI, ak, hJ, hK, do, hL, hM, bY, U, hN, hO, aR, hP, dp int32
	var hQ, hR, al, hS, hT, am, hU, hV, dq, hW, aS, hX, hY, hZ, bZ, h0 int32
	var h1, h2, aT, aU, aV, aW, aX, h3, h4, h5, h6, h7, h8, V, h9, ia int32
	var ib, ic, an, b0, aY, G, B, v, id, ie, ig, w, ih, dr, ii, ij int32
	var ik, il, im, in, io, aZ, ip, iq, ir, is, it, iu, iv, iw, ds, dt int32
	var ix, iy, du, iz, iA, iB, iC, iD, iE, dv, iF, iG, iH, iI, iJ, dw int32
	var iK, f, iL, iM, iN, b1, iO, iP, iQ, dx, iR, a0, iS, dy, iT, b2 int32
	var b3, iU, iV, ao, iW, iX, iY, iZ, i0, i1, i2, i3, a1, i4, i5, i6 int32
	var i7, i8, i9, ja, jb, dz, jc, jd, je, jf, jg, jh, ji, dA, jj, jk int32
	var jl, jm, jn, dB, jo, dC, jp, jq, ap, a2, jr, dD, js, b4, jt, ju int32
	var jv, jw, jx, dE, jy, jz, dF, b5, jA, jB, jC, jD, jE, jF, jG, b6 int32
	var jH, jI, a3, jJ, dG, jK, jL, C, jM, jN, b7, jO, jP, dH, jQ, jR int32
	var jS, dI, dJ, dK, jT, jU, jV, jW, jX, jY, dL, jZ, j0, j1, dM, j2 int32
	var W, j3, dN, dO, i, j4, j5, a4, j6, a5, j7, aq, j8, j9, ka, kb int32
	var kc, a6, kd, ke, kf, kg, a7, dP, dQ, dR, kh, ki, kj, kk, kl, km int32
	var kn, dS, ko, kp, b8, dT, dU, dV, dW, dX, kq, a8, kr, dY, a9, dZ int32
	var ba, ks, d0, kt, d1, d2, d3, d4, d5, ku, b9, ca, kv, d6, cb, kw int32
	var kx, ky, kz, kA, kB, kC, kD, bb, kE, kF, kG, kH, bc, kI, kJ, X int32
	var kK, d7, kL, kM, kN, kO, kP, kQ, kR, kS, bd, kT, kU, kV, kW, kX int32
	var kY, kZ, k0, d8, k1, k2, k3, k4, k5, k6, k7, d9, k8, k9, la, lb int32
	var lc, ea, ld, cc, le, lf, lg, lh, li, lj, lk, ll, eb, lm, ln, Y int32
	var ec, lo, ar, ed, be, ee, ef, eg, lp, lq, H, bf, lr, ls, eh, lt int32
	var cd, ce, lu, cf, ei, lv, ej, ek, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, el, cg, as, lF, lG, lH, em, lI, en, eo, I, lJ, ep, lK, lL int32
	var ch, lM, eq, lN, er, ci, J, bg, bh, bi, bj, lO, lP, bk, lQ, bl int32
	var lR, at, lS, lT, lU, lV, lW, bm, lX, lY, lZ, l2, bn, es, et, eu int32
	var l3, l4, l5, l6, l7, l8, l9, ev, ma, mb, cj, ew, ex, ey, ez, eA int32
	var mc, bo, md, eB, bp, eC, bq, me, eD, mf, eE, eF, eG, eH, eI, mg int32
	var ck, cl, mh, eJ, cm, mi, mj, mk, ml, mm, mn, mo, mp, br, mq, mr int32
	var ms, mt, eK, mu, eL, mv, mw, cn, co, mx, my, mz, mA, mB, K, mC int32
	var eM, mD, mE, cp, mF, eN, mG, j, k, l, n, o, p, q, r, s int32
	var t, u, mH, mI, mJ, mK, mL, mM, z, mN, mO, mP int32
	var eO, eP int64
	_ = jP
	A = 0
	eQ = m.G1
	if eQ == 2 {
		goto J
	}
	au = l0
	g = l1
	P = A
	cq = A
	bs = A
	Q = A
	bt = A
	L = A
	cr = A
	Z = A
	bu = A
	N = A
K:
	e7 = m.G1
	if e7 == 2 {
		goto L
	}
	h = A
M:
	fe = m.G1
	if fe == 0 {
		goto N
	}
	av = cq
	D = cr
O:
	fh = m.G1
	ct = 0
	if base.B2i32(fh == ct)|base.B2i32(h == ct) != 0 {
		goto P
	}
	c = bt
Q:
	fK = m.G1
	if fK == 0 {
		goto R
	}
	ax = av
	bx = bs
	d = bu
S:
	fP = m.G1
	if fP == 0 {
		goto T
	}
	ay = ax
U:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 1) != 0 {
		goto V
	}
W:
	bC = ay
X:
	gs = m.G1
	if gs == 0 {
		goto Y
	}
	R = bx
Z:
	gu = m.G1
	if gu|R != 0 {
		goto aa
	}
	e = 2
ab:
	g3 = m.G1
	if g3 == 0 {
		goto ac
	}
	aJ = bC
ad:
	ha = m.G1
	if ha == 0 {
		goto ae
	}
	bS = P
	bT = aJ
	bU = R
	bV = Q
	bW = L
	aP = N
af:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 3) != 0 {
		goto ag
	}
ah:
	an = bS
	b0 = bT
	aY = bU
	G = bV
	B = bW
	v = aP
ai:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	w = b0
ak:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
	f = aY
am:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	b1 = an
ao:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	dx = b1
aq:
	iR = m.G1
	if iR != 0 {
		goto ar
	}
	a0 = base.B2i32(f == 0)
as:
	iS = m.G1
	if iS == 0 {
		goto at
	}
	b3 = a0
au:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(h == 8) != 0 {
		goto av
	}
aw:
	ao = b3
e:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(h == 9) != 0 {
		goto ax
	}
	dC = ao
ay:
	jp = m.G1
	if jp == 0 {
		goto az
	}
	ap = dC
	a2 = G
aA:
	jr = m.G1
	if ap != 0 {
		goto aB
	}
	dD = 1
aC:
	if dD != 0 {
		goto aD
	}
	dO = ap
	i = a2
aE:
	j4 = m.G1
	if j4 == 0 {
		goto aF
	}
	a4 = dO
aG:
	j6 = m.G1
	if j6 == 0 {
		goto aH
	}
	a5 = a4
aI:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 11) != 0 {
		goto aJ
	}
aK:
	bc = a5
aL:
	kI = m.G1
	if kI == 0 {
		goto aM
	}
	X = B
aN:
	kK = m.G1
	if X != 0 {
		goto aO
	}
	d7 = 1
aP:
	if d7 != 0 {
		goto aQ
	}
	cg = bc
	as = X
aR:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(h == 14) != 0 {
		goto aS
	}
	em = cg
aT:
	lI = m.G1
	if lI == 0 {
		goto aU
	}
	er = em
aV:
	ci = er
	J = w
	bg = f
	bh = i
	bi = as
	bj = v
h:
	lO = m.G1
	if lO == 0 {
		goto aW
	}
	bk = ci
aX:
	lQ = m.G1
	if lQ == 0 {
		goto aY
	}
	bl = bk
aZ:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(h == 15) != 0 {
		goto a0
	}
a1:
	eK = bl
a2:
	mu = m.G1
	if mu == 0 {
		goto a3
	}
	cn = g
	co = bg
a4:
	mx = m.G1
	if mx == 0 {
		goto a5
	}
a6:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(h == 16) != 0 {
		goto a7
	}
b:
	mA = m.G1
	if mA == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
J:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 48
	eU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	eW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+40))
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+44))
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	au = eV
	g = e6
	P = eX
	cq = eW
	bs = eY
	Q = eZ
	bt = e0
	L = e1
	cr = e2
	Z = e3
	bu = e4
	N = e5
	goto K
a:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = u
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = t
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 48
	m.StepsLeft = b
	return
L:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	h = fd
	goto M
N:
	ff = m.G0
	cs = ff - 16
	m.G0 = cs
	fg = *(*int32)(unsafe.Add(a, _consts[106]))
	av = fg
	D = cs
	goto O
P:
	fi = m.G1
	if fi == 2 {
		goto ba
	}
	aw = au
	bv = av
bb:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bc
	}
	cv = 0
bd:
	if base.B2i32(fp == 0)|base.B2i32(cv == 0) != 0 {
		goto be
	}
	cw = aw
bf:
	fz = m.G1
	if fz == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fJ = m.G1
	if fJ == 1 {
		j = g
		k = P
		l = av
		n = bs
		o = Q
		p = bt
		q = L
		r = Z
		s = bu
		t = N
		u = 0
		goto a
	}
	c = cy
	goto Q
ba:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cu)))
	fo = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aw = fn
	bv = fo
	goto bb
bh:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aw
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bv
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 8
	cy = 0
	goto i
bc:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cv = fw
	goto bd
be:
	m.StepsLeft = b - 1
	fx = Fn10693(m, aw, bv, 2)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bh
	}
	cw = fx
	goto bf
bg:
	cy = cw
	goto i
R:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fL&32 != 0 {
		goto bi
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bw = fM
bj:
	fN = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	fO = *(*int32)(unsafe.Add(a, _consts[107]))
	ax = fO
	bx = bw
	d = fN
	goto S
bi:
	bw = c + 12
	goto bj
T:
	if ax != 0 {
		bC = ax
		goto X
	}
	ay = D + 8
	goto U
V:
	aa = 0
	fR = m.G1
	if fR == 2 {
		goto bk
	}
	aA = ay
	cz = aa
	cA = aa
	cB = aa
bl:
	f0 = m.G1
	if f0 == 2 {
		goto bm
	}
	cC = aa
bn:
	f7 = m.G1
	if f7 == 0 {
		goto bo
	}
	cI = aa
	aC = cz
	cJ = cA
	aD = cB
bp:
	gb = m.G1
	if gb == 0 {
		goto bq
	}
	bA = cJ
br:
	ge = m.G1
	cQ = 0
	if base.B2i32(ge == cQ)|base.B2i32(cC == cQ) != 0 {
		goto bs
	}
j:
	gg = m.G1
	if gg == 0 {
		goto bt
	}
k:
	cR = 1
	gr = m.G1
	if gr == cR {
		j = g
		k = P
		l = ay
		n = bx
		o = Q
		p = c
		q = L
		r = Z
		s = d
		t = N
		u = cR
		goto a
	}
	goto W
bk:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(az)))
	fX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = fW
	cz = fZ
	cA = fX
	cB = fY
	goto bl
bu:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bB
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	goto k
bm:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cC = f6
	goto bn
bo:
	f8 = m.G0
	by = f8 - 16
	m.G0 = by
	cD = *(*int32)(unsafe.Add(a, _consts[108]))
	cE = *(*int32)(unsafe.Add(a, _consts[107]))
	if cE != 0 {
		aB = cE
		goto l
	}
	m.StepsLeft = b - 1
	cF = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = cF
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	if cH == cG {
		aB = cG
		goto l
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	aB = f9
l:
	ga = *(*int32)(unsafe.Add(a, uint32(cD+44)))
	cI = base.B2i32(aB != ga)
	aC = by
	cJ = aB
	aD = cD
	goto bp
bq:
	if cI == 0 {
		goto bv
	}
	cM = *(*int32)(unsafe.Add(a, _consts[107]))
	if cM != 0 {
		bz = cM
		goto m
	}
	m.StepsLeft = b - 1
	cN = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cN
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(cN+28)))
	if cP == cO {
		bz = cO
		goto m
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	bz = gd
m:
	bA = bz
	goto br
bv:
	cK = aD + 48
	gc = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = gc + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL
	goto j
bs:
	bB = 0
	m.StepsLeft = b - 1
	Fn11488(m, bA, aD, bB, bB, aA)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bu
	}
	goto j
bt:
	m.G0 = aC + 16
	goto k
Y:
	gt = *(*int32)(unsafe.Add(a, _consts[109]))
	R = gt
	goto Z
aa:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(h == 2) != 0 {
		goto bw
	}
	cZ = Z
bx:
	e = cZ
	goto ab
bw:
	bD = 0
	gw = m.G1
	if gw == 2 {
		goto by
	}
	bE = R
	aG = d
	cS = bD
	cT = bD
bz:
	gF = m.G1
	if gF == 2 {
		goto bA
	}
	cU = bD
bB:
	gM = m.G1
	if gM == 0 {
		goto bC
	}
	bG = cS
	aH = cT
bD:
	gO = m.G1
	cV = 0
	if base.B2i32(gO == cV)|base.B2i32(cU == cV) != 0 {
		goto bE
	}
	cW = aG
bF:
	gR = m.G1
	if gR == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g2 = m.G1
	if g2 == 1 {
		j = g
		k = P
		l = bC
		n = R
		o = Q
		p = c
		q = L
		r = Z
		s = d
		t = N
		u = 2
		goto a
	}
	cZ = cY
	goto bx
by:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 16
	gA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(aF)))
	gC = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bE = gB
	aG = gC
	cS = gE
	cT = gD
	goto bz
bH:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bG
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 16
	cY = 0
	goto n
bA:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	cU = gL
	goto bB
bC:
	gN = m.G0
	bF = gN - 16
	m.G0 = bF
	bG = bF + 12
	aH = bF
	goto bD
bE:
	m.StepsLeft = b - 1
	gP = Fn6020(m, bE, aG, bG)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bH
	}
	cW = gP
	goto bF
bG:
	gS = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	m.G0 = aH + 16
	if cW != 0 {
		goto bI
	}
	cX = 2
bJ:
	cY = cX
	goto n
bI:
	cX = gS
	goto bJ
ac:
	g4 = *(*int32)(unsafe.Add(a, _consts[107]))
	if g4 == 0 {
		goto bK
	}
bL:
	aJ = base.B2i32(e == 2)
	goto ad
bK:
	E = *(*int32)(unsafe.Add(a, _consts[108]))
	g5 = *(*int32)(unsafe.Add(a, uint32(E+184)))
	c0 = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if g5 != c0 {
		goto o
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(E+188)))
	g7 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if g6 != g7 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10103(m, E, c0)
	a = m.M
	b = m.StepsLeft
o:
	bH = E + 48
	g8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	c1 = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = c1
	*(*int32)(unsafe.Add(a, uint32(D+8))) = c1
	g9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if g9 == 0 {
		goto bM
	}
bN:
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, E+40)
	a = m.M
	b = m.StepsLeft
	goto bN
ae:
	if aJ != 0 {
		an = P
		b0 = aJ
		aY = R
		G = Q
		B = L
		v = N
		goto ai
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = hb & 8192
	if c2 != 0 {
		goto bO
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e+20)))
	c3 = hc
bP:
	y = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c == y {
		bP = N
		goto p
	}
	S = 25231028
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = c4 & 8192
	if aK != 0 {
		goto bQ
	}
	hd = *(*int32)(unsafe.Add(a, uint32(y+12)))
	F = hd
bR:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = c5 & 8192
	if aL != 0 {
		goto bS
	}
	he = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aM = he
bT:
	hf = base.B2i32(F != aM)
	if F != aM {
		ac = hf
		ad = y
		ae = F
		af = aM
		ag = L
		ah = S
		goto c
	}
	if aK != 0 {
		goto bU
	}
	hg = *(*int32)(unsafe.Add(a, uint32(y+20)))
	c6 = hg
bV:
	bI = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aL != 0 {
		goto bW
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bJ = hh
bX:
	c7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hi = base.B2i32(bI != c7)
	if bI != c7 {
		ac = hi
		ad = y
		ae = F
		af = bI
		ag = bJ
		ah = S
		goto c
	}
	if aK != 0 {
		goto bY
	}
	hj = *(*int32)(unsafe.Add(a, uint32(y+20)))
	c8 = hj
bZ:
	bK = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	if aL != 0 {
		goto b0
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bL = hk
b1:
	c9 = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	hl = base.B2i32(bK != c9)
	if bK != c9 {
		ac = hl
		ad = y
		ae = F
		af = bK
		ag = bL
		ah = S
		goto c
	}
	if F < 4 {
		bP = S
		goto p
	}
	bM = 12
	da = y + bM
	ab = bM
	bN = F - 3
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK != 0 {
		goto b3
	}
	hm = *(*int32)(unsafe.Add(a, uint32(y+20)))
	db = hm
b4:
	bO = *(*int32)(unsafe.Add(a, uint32(db+ab)))
	if aL != 0 {
		goto b5
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dc = hn
b6:
	dd = *(*int32)(unsafe.Add(a, uint32(dc+ab)))
	ho = base.B2i32(bO != dd)
	if bO != dd {
		ac = da
		ad = ho
		ae = ab
		af = bN
		ag = bO
		ah = S
		goto c
	}
	de = bN - 1
	if de != 0 {
		ab = ab + 4
		bN = de
		goto b2
	}
	bP = S
p:
	df = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eO = *(*int64)(unsafe.Add(a, uint32(df+16)))
	if eO&1 == 0 {
		goto b7
	}
	dg = df + 17
b8:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	if c2 != 0 {
		goto b9
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e+20)))
	dh = hp
ca:
	di = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(dh+di)))
	aO = *(*int32)(unsafe.Add(a, uint32(bQ+di)))
	eP = *(*int64)(unsafe.Add(a, uint32(aO+16)))
	bR = base.I32_wrap_i64(eP)
	if eP&1 == 0 {
		goto cb
	}
	dj = aO + 17
cc:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	dl = base.B2i32((aN^dk)&512 == 0)
	if (aN^dk)&512 == 0 {
		ci = dl
		J = bQ
		bg = aO
		bh = aN
		bi = bR
		bj = bP
		goto h
	}
	ac = dl
	ad = bQ
	ae = aO
	af = aN
	ag = bR
	ah = 25286050
c:
	bS = ac
	bT = ad
	bU = ae
	bV = af
	bW = ag
	aP = ah
	goto af
bO:
	c3 = e + 12
	goto bP
bQ:
	F = int32(uint32(c4)>>15) & 127
	goto bR
bS:
	aM = int32(uint32(c5)>>15) & 127
	goto bT
bU:
	c6 = y + 12
	goto bV
bW:
	bJ = c + 12
	goto bX
bY:
	c8 = y + 12
	goto bZ
b0:
	bL = c + 12
	goto b1
b3:
	db = da
	goto b4
b5:
	dc = c + bM
	goto b6
b7:
	dg = base.I32_wrap_i64(eO)
	goto b8
b9:
	dh = e + 12
	goto ca
cb:
	dj = bR
	goto cc
ag:
	ai = 0
	hr = m.G1
	if hr == 2 {
		goto cd
	}
	O = 3
	aj = aP
	aQ = ai
	dm = ai
	dn = ai
	bX = ai
ce:
	hC = m.G1
	if hC == 2 {
		goto cf
	}
	ak = ai
cg:
	hJ = m.G1
	if hJ == 0 {
		goto ch
	}
	bY = dm
	U = dn
ci:
	hN = m.G1
	if hN == 0 {
		goto cj
	}
	aR = bY
ck:
	hP = m.G1
	dp = 0
	if base.B2i32(hP == dp)|base.B2i32(ak == dp) != 0 {
		goto cl
	}
	al = aR
cm:
	hS = m.G1
	if hS == 0 {
		goto cn
	}
	am = bX
co:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(ak == 1) != 0 {
		goto cp
	}
	aS = aj
cq:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(ak == 2) != 0 {
		goto cr
	}
	bZ = O
cs:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(ak == 3) != 0 {
		goto ct
	}
f:
	h2 = m.G1
	if h2 == 0 {
		goto cu
	}
q:
	ic = m.G1
	if ic == 1 {
		j = g
		k = bS
		l = bT
		n = bU
		o = bV
		p = c
		q = bW
		r = e
		s = d
		t = aP
		u = 3
		goto a
	}
	goto ah
cd:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 24
	hv = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(T)))
	hx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(T)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	O = hw
	aj = hB
	aQ = hx
	dm = hy
	dn = hz
	bX = hA
	goto ce
d:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = aX
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aT
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aW
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 24
	goto q
cf:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ak = hI
	goto cg
ch:
	hK = m.G0
	do = hK - 16
	m.G0 = do
	m.StepsLeft = b - 1
	hL = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	bY = base.B2i32(hM == 2)
	U = do
	goto ci
cj:
	if bY != 0 {
		goto f
	}
	hO = *(*int32)(unsafe.Add(a, _consts[110]))
	if int32(uint32(hO)>>(uint(O)%32))&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aQ
	aR = U + 12
	goto ck
cl:
	m.StepsLeft = b - 1
	hQ = Fn11149(m, aR)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		aT = O
		aU = aj
		aV = aR
		aW = bX
		aX = 0
		goto d
	}
	al = hQ
	goto cm
cn:
	hT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	am = hT
	goto co
cp:
	m.StepsLeft = b - 1
	hV = Fn5091(m, 0, al, am, aj, aQ)
	a = m.M
	b = m.StepsLeft
	dq = 1
	hW = m.G1
	if hW == dq {
		aT = O
		aU = aj
		aV = al
		aW = am
		aX = dq
		goto d
	}
	aS = hV
	goto cq
cr:
	m.StepsLeft = b - 1
	hY = Fn5097(m, O)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aT = O
		aU = aS
		aV = al
		aW = am
		aX = 2
		goto d
	}
	bZ = hY
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5096(m, aS, bZ)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		aT = bZ
		aU = aS
		aV = al
		aW = am
		aX = 3
		goto d
	}
	goto f
cu:
	m.G0 = U + 16
	goto q
aj:
	m.StepsLeft = b - 1
	ie = Fn6819(m, d)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		j = g
		k = an
		l = b0
		n = aY
		o = G
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 4
		goto a
	}
	w = ie
	goto ak
al:
	dr = 2
	ii = m.G1
	if ii == dr {
		goto cv
	}
	aZ = dr
cw:
	ip = m.G1
	iq = m.G1
	if iq == 2 {
		goto cx
	}
	ds = 0
cy:
	if base.B2i32(ip == 0)|base.B2i32(ds == 0) != 0 {
		goto cz
	}
	du = aZ
cA:
	iz = m.G1
	if iz == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iK = m.G1
	if iK == 1 {
		j = g
		k = an
		l = w
		n = aY
		o = G
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 5
		goto a
	}
	f = dw
	goto am
cv:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	aZ = io
	goto cw
cC:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = dt
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	dv = 4
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + dv
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = aZ
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + dv
	dw = 0
	goto r
cx:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ds = iw
	goto cy
cz:
	dt = 0
	m.StepsLeft = b - 1
	ix = Fn4011(m, dt, aZ)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cC
	}
	du = ix
	goto cA
cB:
	dw = du
	goto r
an:
	m.StepsLeft = b - 1
	iM = Fn4031(m, f, c)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		j = g
		k = an
		l = w
		n = f
		o = G
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 6
		goto a
	}
	b1 = iM
	goto ao
ap:
	m.StepsLeft = b - 1
	iP = Fn4031(m, f, w)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		j = g
		k = b1
		l = w
		n = f
		o = G
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 7
		goto a
	}
	dx = iP
	goto aq
ar:
	a0 = dx
	goto as
at:
	if a0 != 0 {
		ao = a0
		goto e
	}
	dy = f & 3
	if dy != 0 {
		ao = dy
		goto e
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b2 = iT & 8
	if b2 != 0 {
		ao = b2
		goto e
	}
	b3 = b2
	goto au
av:
	m.StepsLeft = b - 1
	Fn10611(m, f)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		j = g
		k = b3
		l = w
		n = f
		o = G
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 8
		goto a
	}
	goto aw
ax:
	iX = m.G1
	if iX == 2 {
		goto cD
	}
	a1 = f
cE:
	i4 = m.G1
	i5 = m.G1
	if i5 == 2 {
		goto cF
	}
	dz = 0
cG:
	if base.B2i32(i4 == 0)|base.B2i32(dz == 0) != 0 {
		goto cH
	}
cI:
	jd = m.G1
	if jd == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jo = m.G1
	if jo == 1 {
		j = g
		k = ao
		l = w
		n = f
		o = G
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 9
		goto a
	}
	dC = dB
	goto ay
cD:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	a1 = i3
	goto cE
cK:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + dA
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = a1
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + dA
	dB = 0
	goto s
cF:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dz = jb
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn8365(m, a1)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cK
	}
	goto cI
cJ:
	dB = a1
	goto s
az:
	jq = *(*int32)(unsafe.Add(a, _consts[109]))
	ap = jq
	a2 = 0
	goto aA
aB:
	dD = jr
	goto aC
aD:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(h == 10) != 0 {
		goto cL
	}
	W = ap
cM:
	j3 = m.G1
	if j3 != 0 {
		goto cN
	}
	if W == 0 {
		goto t
	}
	if W&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 0
t:
	dN = W
cO:
	dO = W
	i = dN
	goto aE
cL:
	b4 = 0
	jt = m.G1
	if jt == 2 {
		goto cP
	}
	dF = b4
	b5 = b4
cQ:
	jA = m.G1
	if jA == 2 {
		goto cR
	}
	b6 = b4
cS:
	jH = m.G1
	if jH == 0 {
		goto cT
	}
	a3 = dF
cU:
	jJ = m.G1
	dG = 0
	if base.B2i32(jJ == dG)|base.B2i32(b6 == dG) != 0 {
		goto cV
	}
	C = a3
cW:
	jM = m.G1
	if jM == 0 {
		goto cX
	}
	b7 = b5
cY:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(b6 == 1) != 0 {
		goto cZ
	}
c0:
	jR = m.G1
	if jR == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j2 = m.G1
	if j2 == 1 {
		j = g
		k = ap
		l = w
		n = f
		o = a2
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 10
		goto a
	}
	W = dM
	goto cM
cP:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 8
	jx = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(dE)))
	jz = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = jy
	b5 = jz
	goto cQ
v:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = dK
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dI
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dJ
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 8
	dM = 0
	goto u
cR:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	b6 = jG
	goto cS
cT:
	jI = *(*int32)(unsafe.Add(a, _consts[111]))
	a3 = jI
	goto cU
cV:
	m.StepsLeft = b - 1
	jK = Fn5649(m, a3, 8, 40)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		dI = a3
		dJ = b5
		dK = 0
		goto v
	}
	C = jK
	goto cW
cX:
	*(*int64)(unsafe.Add(a, uint32(C+12))) = 2
	jN = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = jN | 16777216
	b7 = C + 16
	goto cY
cZ:
	m.StepsLeft = b - 1
	jP = Fn9418(m, b7, 27753968, 0)
	a = m.M
	b = m.StepsLeft
	dH = 1
	jQ = m.G1
	if jQ == dH {
		dI = C
		dJ = b7
		dK = dH
		goto v
	}
	goto c0
c1:
	jS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = jS | 32768
	m.StepsLeft = b - 1
	Fn5655(m, C)
	a = m.M
	b = m.StepsLeft
	dM = C
	goto u
cN:
	dN = a2
	goto cO
aF:
	j5 = *(*int32)(unsafe.Add(a, _consts[107]))
	a4 = j5
	goto aG
aH:
	if a4 != 0 {
		bc = a4
		goto aL
	}
	a5 = D + 12
	goto aI
aJ:
	aq = 0
	j8 = m.G1
	if j8 == 2 {
		goto c2
	}
	a7 = a5
	dP = aq
	dQ = aq
	dR = aq
c3:
	kh = m.G1
	if kh == 2 {
		goto c4
	}
	dS = aq
c5:
	ko = m.G1
	if ko == 0 {
		goto c6
	}
	dY = aq
	a9 = dP
	dZ = dQ
	ba = dR
c7:
	ks = m.G1
	if ks == 0 {
		goto c8
	}
	ca = dZ
c9:
	kv = m.G1
	d6 = 0
	if base.B2i32(kv == d6)|base.B2i32(dS == d6) != 0 {
		goto da
	}
w:
	kx = m.G1
	if kx == 0 {
		goto db
	}
x:
	kH = m.G1
	if kH == 1 {
		j = g
		k = a5
		l = w
		n = f
		o = i
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 11
		goto a
	}
	goto aK
c2:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 16
	kc = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(a6)))
	ke = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = kd
	dP = kg
	dQ = ke
	dR = kf
	goto c3
dc:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = cb
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 16
	goto x
c4:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	dS = kn
	goto c5
c6:
	kp = m.G0
	b8 = kp - 16
	m.G0 = b8
	dT = *(*int32)(unsafe.Add(a, _consts[108]))
	dU = *(*int32)(unsafe.Add(a, _consts[107]))
	if dU != 0 {
		a8 = dU
		goto y
	}
	m.StepsLeft = b - 1
	dV = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = dV
	dW = 0
	dX = *(*int32)(unsafe.Add(a, uint32(dV+28)))
	if dX == dW {
		a8 = dW
		goto y
	}
	kq = *(*int32)(unsafe.Add(a, uint32(dX+12)))
	a8 = kq
y:
	kr = *(*int32)(unsafe.Add(a, uint32(dT+44)))
	dY = base.B2i32(a8 != kr)
	a9 = b8
	dZ = a8
	ba = dT
	goto c7
c8:
	if dY == 0 {
		goto dd
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[107]))
	if d2 != 0 {
		b9 = d2
		goto z
	}
	m.StepsLeft = b - 1
	d3 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = d3
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(d3+28)))
	if d5 == d4 {
		b9 = d4
		goto z
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d5+12)))
	b9 = ku
z:
	ca = b9
	goto c9
dd:
	d0 = ba + 48
	kt = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = kt + 1
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d1
	goto w
da:
	cb = 0
	m.StepsLeft = b - 1
	Fn11488(m, ca, ba, cb, cb, a7)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		goto dc
	}
	goto w
db:
	m.G0 = a9 + 16
	goto x
aM:
	kJ = *(*int32)(unsafe.Add(a, _consts[109]))
	X = kJ
	goto aN
aO:
	d7 = kK
	goto aP
aQ:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(h == 12) != 0 {
		goto de
	}
	cc = bc
df:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(h == 13) != 0 {
		goto dg
	}
dh:
	lE = m.G1
	if lE != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = i
	el = i
dj:
	cg = cc
	as = el
	goto aR
de:
	kM = m.G1
	if kM == 2 {
		goto dk
	}
	bd = i
dl:
	kT = m.G1
	kU = m.G1
	if kU == 2 {
		goto dm
	}
	d8 = 0
dn:
	if base.B2i32(kT == 0)|base.B2i32(d8 == 0) != 0 {
		goto do
	}
dp:
	k2 = m.G1
	if k2 == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ld = m.G1
	if ld == 1 {
		j = g
		k = bc
		l = w
		n = f
		o = i
		p = c
		q = X
		r = e
		s = d
		t = v
		u = 12
		goto a
	}
	cc = ea
	goto df
dk:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	bd = kS
	goto dl
dr:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	d9 = 4
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + d9
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = bd
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + d9
	ea = 0
	goto A
dm:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	d8 = k0
	goto dn
do:
	m.StepsLeft = b - 1
	Fn8365(m, bd)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		goto dr
	}
	goto dp
dq:
	ea = bd
	goto A
dg:
	lf = m.G1
	if lf == 2 {
		goto ds
	}
	eb = 0
dt:
	lm = m.G1
	if lm == 0 {
		goto du
	}
dv:
	lv = m.G1
	ej = 0
	if base.B2i32(lv == ej)|base.B2i32(eb == ej) != 0 {
		goto dw
	}
dx:
	lx = m.G1
	if lx == 0 {
		goto dy
	}
B:
	lD = m.G1
	if lD == 1 {
		j = g
		k = cc
		l = w
		n = f
		o = i
		p = c
		q = X
		r = e
		s = d
		t = v
		u = 13
		goto a
	}
	goto dh
dz:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = ek
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	goto B
ds:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	eb = ll
	goto dt
du:
	ln = m.G0
	Y = ln - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = i
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if ec&30 != 2 {
		goto C
	}
	if ec&4096 != 0 {
		goto g
	}
	lo = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = lo
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = ar | 4096
	if ed == ar {
		goto C
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar == be {
		goto dB
	}
	ee = be
dC:
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ar != be {
		ar = be
		goto dA
	}
C:
	ef = *(*int32)(unsafe.Add(a, _consts[107]))
	if ef == 0 {
		goto dD
	}
	H = ef
dE:
	bf = *(*int32)(unsafe.Add(a, uint32(H+132)))
	lr = *(*int32)(unsafe.Add(a, uint32(H+136)))
	if bf != lr {
		goto dF
	}
	eh = H + 128
	lt = *(*int32)(unsafe.Add(a, uint32(eh)))
	if bf != 0 {
		goto dG
	}
	cd = 64
dH:
	m.StepsLeft = b - 1
	ce = Fn12747(m, lt, cd<<2)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(H+136))) = cd
	*(*int32)(unsafe.Add(a, uint32(eh))) = ce
	lu = *(*int32)(unsafe.Add(a, uint32(H+132)))
	cf = lu
	ei = ce
dI:
	*(*int32)(unsafe.Add(a, uint32(H+132))) = cf + 1
	*(*int32)(unsafe.Add(a, uint32(ei+cf<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Y + 8
g:
	m.G0 = Y + 16
	goto B
dB:
	ee = ed
	goto dC
dD:
	eg = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = eg
	lp = *(*int32)(unsafe.Add(a, uint32(eg+28)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp+12)))
	H = lq
	goto dE
dF:
	ls = *(*int32)(unsafe.Add(a, uint32(H+128)))
	cf = bf
	ei = ls
	goto dI
dG:
	cd = bf << 1
	goto dH
dw:
	ek = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25167408, ek)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		goto dz
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	el = X
	goto dj
aS:
	m.StepsLeft = b - 1
	lG = Fn6037(m, as, d, f)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		j = g
		k = cg
		l = w
		n = f
		o = i
		p = c
		q = as
		r = e
		s = d
		t = v
		u = 14
		goto a
	}
	em = lG
	goto aT
aU:
	en = *(*int32)(unsafe.Add(a, _consts[107]))
	if en != 0 {
		ci = en
		J = w
		bg = f
		bh = i
		bi = as
		bj = v
		goto h
	}
	eo = D + 12
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	lJ = *(*int32)(unsafe.Add(a, uint32(I+184)))
	ep = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if lJ != ep {
		goto D
	}
	lK = *(*int32)(unsafe.Add(a, uint32(I+188)))
	lL = *(*int32)(unsafe.Add(a, uint32(I+48)))
	if lK != lL {
		goto D
	}
	m.StepsLeft = b - 1
	Fn10103(m, I, ep)
	a = m.M
	b = m.StepsLeft
D:
	ch = I + 48
	lM = *(*int32)(unsafe.Add(a, uint32(ch)))
	eq = lM - 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = eq
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq
	lN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if lN == 0 {
		goto dJ
	}
dK:
	er = eo
	goto aV
dJ:
	*(*int32)(unsafe.Add(a, uint32(I+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, I+40)
	a = m.M
	b = m.StepsLeft
	goto dK
aW:
	lP = *(*int32)(unsafe.Add(a, _consts[107]))
	bk = lP
	goto aX
aY:
	if bk != 0 {
		eK = bk
		goto a2
	}
	bl = D + 4
	goto aZ
a0:
	at = 0
	lS = m.G1
	if lS == 2 {
		goto dL
	}
	bn = bl
	es = at
	et = at
	eu = at
dM:
	l3 = m.G1
	if l3 == 2 {
		goto dN
	}
	ev = at
dO:
	ma = m.G1
	if ma == 0 {
		goto dP
	}
	eB = at
	bp = es
	eC = et
	bq = eu
dQ:
	me = m.G1
	if me == 0 {
		goto dR
	}
	cl = eC
dS:
	mh = m.G1
	eJ = 0
	if base.B2i32(mh == eJ)|base.B2i32(ev == eJ) != 0 {
		goto dT
	}
E:
	mj = m.G1
	if mj == 0 {
		goto dU
	}
F:
	mt = m.G1
	if mt == 1 {
		j = g
		k = bl
		l = J
		n = bg
		o = bh
		p = c
		q = bi
		r = e
		s = d
		t = bj
		u = 15
		goto a
	}
	goto a1
dL:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 16
	lW = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(bm)))
	lY = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	l2 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = lX
	es = l2
	et = lY
	eu = lZ
	goto dM
dV:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = cm
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = bp
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 16
	goto F
dN:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ev = l9
	goto dO
dP:
	mb = m.G0
	cj = mb - 16
	m.G0 = cj
	ew = *(*int32)(unsafe.Add(a, _consts[108]))
	ex = *(*int32)(unsafe.Add(a, _consts[107]))
	if ex != 0 {
		bo = ex
		goto G
	}
	m.StepsLeft = b - 1
	ey = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ey
	ez = 0
	eA = *(*int32)(unsafe.Add(a, uint32(ey+28)))
	if eA == ez {
		bo = ez
		goto G
	}
	mc = *(*int32)(unsafe.Add(a, uint32(eA+12)))
	bo = mc
G:
	md = *(*int32)(unsafe.Add(a, uint32(ew+44)))
	eB = base.B2i32(bo != md)
	bp = cj
	eC = bo
	bq = ew
	goto dQ
dR:
	if eB == 0 {
		goto dW
	}
	eF = *(*int32)(unsafe.Add(a, _consts[107]))
	if eF != 0 {
		ck = eF
		goto H
	}
	m.StepsLeft = b - 1
	eG = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = eG
	eH = 0
	eI = *(*int32)(unsafe.Add(a, uint32(eG+28)))
	if eI == eH {
		ck = eH
		goto H
	}
	mg = *(*int32)(unsafe.Add(a, uint32(eI+12)))
	ck = mg
H:
	cl = ck
	goto dS
dW:
	eD = bq + 48
	mf = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = mf + 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	*(*int32)(unsafe.Add(a, uint32(bn))) = eE
	goto E
dT:
	cm = 0
	m.StepsLeft = b - 1
	Fn11488(m, cl, bq, cm, cm, bn)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto dV
	}
	goto E
dU:
	m.G0 = bp + 16
	goto F
a3:
	eL = g + 12
	mv = *(*int32)(unsafe.Add(a, uint32(eL)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(mv)+2)))
	cn = mw & 64
	co = eL
	goto a4
a5:
	if cn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = J
	if J == 0 {
		goto b
	}
	if J&3 != 0 {
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5653(m, au, J)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		j = cn
		k = eK
		l = J
		n = co
		o = bh
		p = c
		q = bi
		r = e
		s = d
		t = bj
		u = 16
		goto a
	}
	goto b
a8:
	mB = *(*int32)(unsafe.Add(a, _consts[107]))
	if mB == 0 {
		goto dX
	}
dY:
	m.G0 = D + 16
	goto a9
dX:
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	mC = *(*int32)(unsafe.Add(a, uint32(K+184)))
	eM = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if mC != eM {
		goto I
	}
	mD = *(*int32)(unsafe.Add(a, uint32(K+188)))
	mE = *(*int32)(unsafe.Add(a, uint32(K+48)))
	if mD != mE {
		goto I
	}
	m.StepsLeft = b - 1
	Fn10103(m, K, eM)
	a = m.M
	b = m.StepsLeft
I:
	cp = K + 48
	mF = *(*int32)(unsafe.Add(a, uint32(cp)))
	eN = mF - 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eN
	*(*int32)(unsafe.Add(a, uint32(D+4))) = eN
	mG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if mG == 0 {
		goto dZ
	}
d0:
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(K+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, K+40)
	a = m.M
	b = m.StepsLeft
	goto d0
}
func Fn8411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, fX, fY, fZ, f0, f1, z, f2, f3, f4, f5, f6, f7, f8, o, q int32
	var dj, dk, dl, aj, f, f9, ga, gb, gc, gd, ge, gf, e, gg, gh, dm int32
	var ak, c, br, gi, bs, gj, dn, u, bt, gk, do, bu, gl, gm, bv, gn int32
	var K, gp, bw, dp, bx, dq, gq, al, gr, by, gs, gt, dr, ds, gu, gv int32
	var gw, am, an, gx, dt, x, E, gy, gz, L, gA, ao, gB, gC, gD, gE int32
	var gF, N, gG, gH, gI, gJ, gK, bz, ap, du, bA, dv, gL, gM, gN, gO int32
	var gP, gQ, gR, bB, gS, dw, bC, bD, bE, gT, dx, gU, gV, F, gW, dy int32
	var gX, gY, dz, bF, gZ, dA, g0, g1, dB, dC, dD, g2, g3, g4, g5, g6 int32
	var g7, O, g8, g9, ha, dE, dF, hb, aq, hc, dG, hd, he, hf, hg, hh int32
	var bG, hi, hj, hk, bH, bI, dH, hl, hm, hn, ho, hp, hq, hr, bJ, hs int32
	var ht, P, hu, ar, as, hv, dI, hw, hx, dJ, hy, at, hz, bK, hA, hB int32
	var dK, hC, dL, dM, hD, hE, hF, hG, hH, hI, bL, hJ, hK, hL, dN, hM int32
	var bM, hN, dO, dP, au, dQ, hO, bN, hP, dR, dS, dT, dU, A, dV, Q int32
	var hQ, av, hR, aw, hS, dW, hT, hU, hV, hW, hX, R, hY, hZ, h0, h1 int32
	var h2, bO, bP, bQ, ax, dX, h3, h4, h5, h6, h7, h8, h9, dY, ia, ib int32
	var ay, ic, az, id, dZ, ie, ig, d0, ih, ii, ij, ik, il, im, in, S int32
	var io, ip, iq, d1, ir, bR, is, d2, d3, it, d4, aA, aB, iu, iv, aC int32
	var iw, d5, ix, iy, iz, iA, iB, aD, iC, iD, iE, iF, bS, aE, aF, d6 int32
	var iG, iH, iI, iJ, iK, iL, iM, bT, iN, iO, d7, T, iP, d8, iQ, iR int32
	var bU, iS, bV, iT, bW, iU, iV, d9, iW, ea, eb, iX, iY, iZ, i0, i1 int32
	var i2, aG, i3, i4, i5, ec, i6, bX, i7, ed, ee, ef, i8, eg, eh, ei int32
	var ej, aH, bY, bZ, b0, i9, b1, ja, jb, jc, jd, je, b2, jf, jg, jh int32
	var v, b3, ek, ji, jj, jk, jl, jm, jn, jo, b4, jp, jq, jr, js, aI int32
	var jt, b5, el, ju, aJ, b6, b7, G, jv, em, jw, jx, b8, jy, jz, en int32
	var jA, b9, ca, eo, ep, eq, cb, cc, jB, jC, er, jD, es, et, eu, jE int32
	var jF, jG, jH, jI, jJ, cd, jK, jL, jM, jN, jO, ev, ce, cf, cg, ch int32
	var jP, jQ, aK, jR, jS, jT, p, r, ci, s, t, jU, jV, jW, aL, jX int32
	var jY, cj, jZ, ew, ex, ey, ez, j0, ck, j1, aM, j2, U, j3, j4, j5 int32
	var j6, j7, j8, cl, j9, ka, kb, cm, cn, co, kc, kd, ke, kf, kg, kh int32
	var ki, kj, eA, eB, kk, kl, km, kn, ko, kp, kq, cp, kr, ks, kt, ku int32
	var kv, eC, kw, aN, kx, cq, ky, kz, kA, kB, kC, aO, kD, kE, kF, kG int32
	var B, cr, cs, eD, kH, kI, kJ, kK, kL, kM, kN, ct, kO, kP, eE, eF int32
	var H, kQ, cu, eG, cv, eH, kR, aP, kS, cw, kT, kU, eI, kV, kW, kX int32
	var kY, eJ, eK, kZ, k0, k1, k2, k3, eL, k4, k5, eM, k6, k7, k8, k9 int32
	var la, lb, aQ, lc, ld, le, lf, eN, lg, lh, aR, li, lj, aS, lk, aT int32
	var ll, eO, lm, ln, lo, lp, lq, V, lr, ls, lt, lu, lv, cx, cy, cz int32
	var aU, eP, lw, lx, ly, lz, lA, lB, lC, eQ, lD, lE, aV, lF, aW, lG int32
	var eR, lH, lI, eS, lJ, lK, lL, lM, lN, lO, lP, W, lQ, lR, lS, eT int32
	var lT, aX, lU, aY, lV, lW, lX, cA, lY, aZ, cB, lZ, eU, l2, l3, l4 int32
	var l5, l6, a0, l7, l8, l9, ma, cC, a1, a2, eV, mb, mc, md, me, mf int32
	var mg, mh, cD, mi, mj, eW, X, mk, eX, ml, mm, cE, mn, cF, mo, cG int32
	var mp, mq, eY, mr, eZ, e0, ms, mt, mu, mv, mw, mx, a3, my, mz, mA int32
	var e1, mB, a4, mC, Y, e2, e3, e4, cH, cI, cJ, mD, Z, a5, a6, mE int32
	var mF, mG, cK, aa, e5, mH, mI, ab, a7, mJ, a8, mK, mL, mM, mN, mO int32
	var ac, mP, mQ, mR, mS, mT, cL, a9, e6, cM, e7, mU, mV, mW, mX, mY int32
	var mZ, m0, cN, m1, e8, cO, cP, cQ, m2, e9, m3, m4, I, m5, fa, m6 int32
	var m7, fb, cR, m8, fc, m9, na, fd, fe, ff, nb, nc, nd, ne, nf, ng int32
	var ad, nh, ni, nj, fg, nk, ba, nl, fh, nm, nn, no, np, nq, cS, nr int32
	var ns, nt, cT, cU, fi, nu, nv, nw, nx, ny, nz, nA, cV, nB, nC, ae int32
	var nD, bb, bc, nE, fj, nF, nG, fk, nH, bd, nI, cW, nJ, nK, fl, nL int32
	var fm, fn, nM, nN, nO, nP, nQ, nR, cX, nS, nT, nU, fo, nV, cY, nW int32
	var fp, fq, w, y, fr, nX, nY, nZ, cZ, fs, ft, be, n0, bf, n1, fu int32
	var n2, fv, bg, bh, bi, bj, n3, n4, n5, c0, n6, c1, fw, fx, fy, n7 int32
	var c2, fz, c3, c4, c5, n8, n9, af, bk, oa, bl, ob, oc, od, oe, of int32
	var ag, og, oh, oi, oj, ok, c6, bm, fA, c7, fB, ol, om, on, oo, op int32
	var oq, or, c8, os, fC, c9, da, db, ot, fD, ou, ov, J, ow, fE, ox int32
	var oy, fF, dc, oz, fG, oA, oB, fH, fI, fJ, oC, oD, oE, oF, oG, oH int32
	var ah, oI, oJ, oK, fK, oL, bn, oM, fL, oN, oO, oP, oQ, oR, dd, oS int32
	var oT, oU, de, df, fM, oV, oW, oX, oY, oZ, o0, o1, dg, o2, o3, ai int32
	var o4, bo, bp, o5, fN, o6, o7, fO, o8, bq, o9, dh, pa, pb, fP, pc int32
	var fQ, fR, pd, pe, pf, pg, ph, pi, di, pj, pk, pl, fS, pm, fT, pn int32
	var fU, fV, fW, d, po, g, h, i, j, k, l, n, pp, pq, pr, ps int32
	var pt, pu, C, pv, pw, px int32
	var py int64
	_ = jC
	D = 0
	fX = m.G1
	if fX == 2 {
		goto K
	}
	o = l0
	q = l1
	dj = D
	dk = D
	dl = D
	aj = D
	f = D
L:
	f9 = m.G1
	if f9 == 2 {
		goto M
	}
	e = D
N:
	gg = m.G1
	if gg == 0 {
		goto O
	}
	ak = dj
	c = dk
	br = dl
P:
	gi = m.G1
	if gi == 0 {
		goto Q
	}
	u = ak
	bt = br
R:
	gk = m.G1
	do = 0
	if base.B2i32(gk == do)|base.B2i32(e == do) != 0 {
		goto S
	}
	bv = bt
T:
	gn = m.G1
	if gn == 0 {
		goto U
	}
	an = bv
V:
	gx = m.G1
	if gx == 0 {
		goto W
	}
	x = an
	E = aj
X:
	gy = m.G1
	if gy == 0 {
		goto Y
	}
	L = o
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 1) != 0 {
		goto aa
	}
	aq = u
ab:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	bM = L
ad:
	hN = m.G1
	if hN == 0 {
		goto ae
	}
	au = bM
	dQ = aq
af:
	hO = m.G1
	if hO == 0 {
		goto ag
	}
	dT = dQ
	dU = E
ah:
	A = au
	dV = dT
	Q = dU
ai:
	hQ = m.G1
	if hQ != 0 {
		goto aj
	}
	av = x & 2048
ak:
	hR = m.G1
	if hR == 0 {
		goto al
	}
	aw = av
am:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 3) != 0 {
		goto an
	}
	bR = aw
ao:
	is = m.G1
	if is == 0 {
		goto ap
	}
	aA = bR
	aB = x
aq:
	iu = m.G1
	if iu == 0 {
		goto ar
	}
	aC = A
as:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 4) != 0 {
		goto at
	}
	bX = aC
au:
	i7 = m.G1
	if i7 == 0 {
		goto av
	}
	ef = bX
aw:
	i8 = m.G1
	if i8 == 0 {
		goto ax
	}
	ei = q
	ej = aA
ay:
	aH = ef
	bY = ei
	bZ = ej
	b0 = aB
az:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 5) != 0 {
		goto aA
	}
aB:
	jO = m.G1
	if jO == 0 {
		goto aC
	}
	ev = aH
	ce = bY
	cf = bZ
	cg = b0
	ch = Q
aD:
	jP = m.G1
	if jP == 0 {
		goto aE
	}
	aK = ev
aF:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 6) != 0 {
		goto aG
	}
aH:
	jT = m.G1
	if jT == 0 {
		goto aI
	}
	p = aK
	r = ce
	ci = cf
	s = cg
	t = ch
aJ:
	jU = m.G1
	if jU == 0 {
		goto aK
	}
	aL = ci
aL:
	jX = m.G1
	if jX == 0 {
		goto aM
	}
	aM = aL
aN:
	j2 = m.G1
	if j2 == 0 {
		goto aO
	}
	U = aM
aP:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(e == 7) != 0 {
		goto aQ
	}
aR:
	kv = m.G1
	if kv == 0 {
		eN = U
		goto aS
	}
	eC = U
aT:
	kw = m.G1
	if kw != 0 {
		goto aU
	}
	aN = c + 44
aV:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(e == 8) != 0 {
		goto aW
	}
aX:
	eN = aN
aS:
	lg = m.G1
	if lg == 0 {
		goto aY
	}
	aR = eN
aZ:
	li = m.G1
	if li == 0 {
		goto a0
	}
	aS = aR
a1:
	lk = m.G1
	if lk == 0 {
		goto a2
	}
	aT = aS
a3:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(e == 9) != 0 {
		goto a4
	}
	aX = aT
a5:
	lU = m.G1
	if lU == 0 {
		goto a6
	}
	aZ = p
	cB = aX
a7:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(e == 10) != 0 {
		goto a8
	}
	a4 = aZ
a9:
	mC = m.G1
	if mC == 0 {
		goto ba
	}
	e3 = r
	e4 = cB
bb:
	cH = a4
	cI = e3
	cJ = e4
h:
	mD = m.G1
	if mD == 0 {
		goto bc
	}
	Z = cH
	a5 = cI
	a6 = cJ
i:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(e == 11) != 0 {
		goto bd
	}
be:
	mG = m.G1
	if mG == 0 {
		goto bf
	}
	cK = Z
	aa = a5
	e5 = a6
bg:
	mH = m.G1
	if mH == 0 {
		goto bh
	}
	ab = cK
	a7 = e5
bi:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(e == 12) != 0 {
		goto bj
	}
	ba = a7
bk:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(e == 13) != 0 {
		goto bl
	}
	cY = ab
bm:
	nW = m.G1
	if nW == 0 {
		goto bn
	}
	w = cY
	y = aa
	fr = ba
bo:
	nX = m.G1
	if nX == 0 {
		goto bp
	}
	be = fr
bq:
	n0 = m.G1
	if n0 == 0 {
		goto br
	}
	bg = be
	bh = s
	bi = t
	bj = f
bs:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(e == 14) != 0 {
		goto bt
	}
	c0 = w
bu:
	n6 = m.G1
	if n6 == 0 {
		goto bv
	}
	c2 = c0
	fz = bg
	c3 = bh
	c4 = bi
	c5 = bj
bw:
	n8 = m.G1
	if n8 == 0 {
		goto bx
	}
	af = c2
	bk = fz
by:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(e == 15) != 0 {
		goto bz
	}
	bn = bk
bA:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(e == 16) != 0 {
		goto bB
	}
	fT = af
bC:
	pn = m.G1
	if pn == 0 {
		goto bD
	}
	fW = bn
bE:
	d = fW
a:
	po = m.G1
	if po == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 28
	f1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)))
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = f2
	q = f8
	dj = f3
	dk = f4
	dl = f5
	aj = f6
	f = f7
	goto L
b:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = n
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 28
	m.StepsLeft = b
	return 0
M:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	e = gf
	goto N
O:
	gh = m.G0
	dm = gh + -64
	m.G0 = dm
	ak = 1
	c = dm
	br = base.B2i32(o == 0)
	goto P
Q:
	if br != 0 {
		d = ak
		goto a
	}
	if o&3 != 0 {
		d = ak
		goto a
	}
	bs = 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	dn = gj & bs
	if dn != 0 {
		d = bs
		goto a
	}
	u = bs
	bt = dn
	goto R
S:
	bu = 0
	m.StepsLeft = b - 1
	gl = Fn8412(m, o, 4025, bu, bu)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		g = o
		h = q
		i = u
		j = bt
		k = aj
		l = f
		n = bu
		goto b
	}
	bv = gl
	goto T
U:
	if bv == 0 {
		d = u
		goto a
	}
	K = 0
	gp = m.G0
	bw = gp - 16
	m.G0 = bw
	if o == K {
		am = K
		goto e
	}
	if o&3 != 0 {
		am = K
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, _consts[107]))
	if dp == 0 {
		goto bG
	}
	al = dp
bH:
	if al != 0 {
		goto bI
	}
bJ:
	by = al
j:
	m.StepsLeft = b - 1
	gs = Fn5629(m, by)
	a = m.M
	b = m.StepsLeft
	dr = gs
bK:
	ds = 0
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if gu == ds {
		am = ds
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+36)))
	am = base.B2i32(dr != gw)
e:
	m.G0 = bw + 16
	an = am
	goto V
bL:
	gt = *(*int32)(unsafe.Add(a, uint32(al+328)))
	dr = gt
	goto bK
bG:
	m.StepsLeft = b - 1
	bx = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bx
	if bx == 0 {
		by = K
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	if dq == 0 {
		by = K
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	al = gq
	goto bH
bI:
	gr = *(*int32)(unsafe.Add(a, _consts[113]))
	if gr == 0 {
		goto bL
	}
	goto bJ
W:
	if an != 0 {
		ev = o
		ce = q
		cf = u
		cg = an
		ch = aj
		goto aD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	x = dt
	E = dt&31 - 11
	goto X
Y:
	switch E {
	case 0:
	case 1:
		au = o
		dQ = u
		goto af
	default:
		A = o
		dV = u
		Q = E
		goto ai
	case 15:
		d = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	gz = *(*int32)(unsafe.Add(a, _consts[114]))
	L = gz
	goto Z
aa:
	ao = 0
	gB = m.G1
	if gB == 2 {
		goto bM
	}
	bz = 25385129
	ap = c
	du = ao
	bA = ao
	dv = ao
bN:
	gL = m.G1
	if gL == 2 {
		goto bO
	}
	bB = ao
bP:
	gS = m.G1
	if gS == 0 {
		goto bQ
	}
	bD = du
	bE = dv
bR:
	gT = m.G1
	dx = 0
	if base.B2i32(gT == dx)|base.B2i32(bB == dx) != 0 {
		goto bS
	}
	F = bD
bT:
	gW = m.G1
	if gW == 0 {
		goto bU
	}
	bF = bA
bV:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bB == 1) != 0 {
		goto bW
	}
bX:
	g1 = m.G1
	if g1 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = 1
	hb = m.G1
	if hb == dF {
		g = L
		h = q
		i = u
		j = x
		k = E
		l = f
		n = dF
		goto b
	}
	aq = dE
	goto ab
bM:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 20
	gF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(N)))
	gH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bz = gG
	ap = gK
	du = gH
	bA = gI
	dv = gJ
	goto bN
l:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = dD
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bE
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 20
	dE = 0
	goto k
bO:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bB = gR
	goto bP
bQ:
	dw = m.G0
	bC = dw - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = ap
	bD = dw
	bE = bC
	goto bR
bS:
	m.StepsLeft = b - 1
	gU = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		dB = bD
		dC = bA
		dD = 0
		goto l
	}
	F = gU
	goto bT
bU:
	dy = F + 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if gX&32 != 0 {
		goto bZ
	}
	dz = dy
b0:
	bF = dz
	goto bV
bZ:
	gY = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = gY
	goto b0
bW:
	m.StepsLeft = b - 1
	Fn9413(m, F, bF, bz, ap)
	a = m.M
	b = m.StepsLeft
	dA = 1
	g0 = m.G1
	if g0 == dA {
		dB = F
		dC = bF
		dD = dA
		goto l
	}
	goto bX
bY:
	m.G0 = bE + 16
	dE = F
	goto k
ac:
	dG = 0
	hd = m.G1
	if hd == 2 {
		goto b1
	}
	bH = L
	bI = aq
	dH = dG
b2:
	hl = m.G1
	if hl == 2 {
		goto b3
	}
	bJ = dG
b4:
	hs = m.G1
	if hs == 0 {
		goto b5
	}
	ar = bI
	as = dH
b6:
	hv = m.G1
	dI = 0
	if base.B2i32(hv == dI)|base.B2i32(bJ == dI) != 0 {
		goto b7
	}
	dJ = ar
b8:
	hy = m.G1
	if hy != 0 {
		goto b9
	}
	at = as + 8
ca:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bJ == 1) != 0 {
		goto cb
	}
	dK = at
cc:
	hC = m.G1
	if hC == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hM = m.G1
	if hM == 1 {
		g = L
		h = q
		i = aq
		j = x
		k = E
		l = f
		n = 2
		goto b
	}
	bM = dN
	goto ad
b1:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bG)))
	hj = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = hi
	bI = hk
	dH = hj
	goto b2
n:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = dM
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = as
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 12
	dN = 0
	goto m
b3:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bJ = hr
	goto b4
b5:
	ht = m.G0
	P = ht - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bI
	m.StepsLeft = b - 1
	hu = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = hu
	ar = P + 8
	as = P
	goto b6
b7:
	m.StepsLeft = b - 1
	hw = Fn9619(m, ar)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		dL = ar
		dM = 0
		goto n
	}
	dJ = hw
	goto b8
b9:
	at = dJ
	goto ca
cb:
	bK = 1
	m.StepsLeft = b - 1
	hA = Fn7660(m, bK, at, bH)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == bK {
		dL = at
		dM = bK
		goto n
	}
	dK = hA
	goto cc
cd:
	m.G0 = as + 16
	dN = dK
	goto m
ae:
	dO = 2
	dP = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if dP == 0 {
		d = dO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = bM
	d = dO
	goto a
ag:
	bN = au + 16
	hP = *(*int32)(unsafe.Add(a, uint32(bN)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(hP&-2+61))))
	dS = base.B2i32(dR&1 == 0)
	if dR&1 == 0 {
		p = au
		r = q
		ci = bN
		s = x
		t = dS
		goto aJ
	}
	dT = bN
	dU = dS
	goto ah
aj:
	av = dV
	goto ak
al:
	if av != 0 {
		aH = A
		bY = q
		bZ = av
		b0 = x
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	aw = c + 44
	goto am
an:
	dW = 0
	hT = m.G1
	if hT == 2 {
		goto ce
	}
	bO = 4027
	bP = A
	bQ = 4028
	ax = aw
	dX = dW
cf:
	h3 = m.G1
	if h3 == 2 {
		goto cg
	}
	dY = dW
ch:
	ia = m.G1
	if ia == 0 {
		goto ci
	}
	az = dX
cj:
	id = m.G1
	dZ = 0
	if base.B2i32(id == dZ)|base.B2i32(dY == dZ) != 0 {
		goto ck
	}
	d0 = ax
cl:
	ih = m.G1
	if ih == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ir = m.G1
	if ir == 1 {
		g = A
		h = q
		i = aw
		j = x
		k = Q
		l = f
		n = 3
		goto b
	}
	bR = d1
	goto ao
ce:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 20
	hX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(R)))
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bO = hY
	bP = hZ
	bQ = h0
	ax = h1
	dX = h2
	goto cf
cn:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bO
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = az
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 20
	d1 = 0
	goto o
cg:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	dY = h9
	goto ch
ci:
	ib = m.G0
	ay = ib - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 0
	ic = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ic
	az = ay
	goto cj
ck:
	m.StepsLeft = b - 1
	ie = Fn5296(m, bO, bP, bQ, ax, az)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cn
	}
	d0 = ie
	goto cl
cm:
	m.G0 = az + 16
	d1 = d0
	goto o
ap:
	if bR != 0 {
		d4 = *(*int32)(unsafe.Add(a, uint32(A)))
		aA = d4 & 2048
		aB = d4
		goto aq
	}
	d2 = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if d3 == 0 {
		d = d2
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(d3))) = it
	d = d2
	goto a
ar:
	if aA != 0 {
		ef = A
		goto aw
	}
	iv = *(*int32)(unsafe.Add(a, _consts[114]))
	aC = iv
	goto as
at:
	d5 = 0
	ix = m.G1
	if ix == 2 {
		goto co
	}
	bS = aC
	aE = 25168399
	aF = 40
	d6 = d5
cp:
	iG = m.G1
	if iG == 2 {
		goto cq
	}
	bT = d5
cr:
	iN = m.G1
	if iN == 0 {
		goto cs
	}
	T = d6
ct:
	iP = m.G1
	d8 = 0
	if base.B2i32(iP == d8)|base.B2i32(bT == d8) != 0 {
		goto cu
	}
	bU = aE
cv:
	iS = m.G1
	if iS == 0 {
		goto cw
	}
	bV = bU
cx:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(bT == 1) != 0 {
		goto cy
	}
	d9 = aF
cz:
	iW = m.G1
	if iW == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i6 = m.G1
	if i6 == 1 {
		g = aC
		h = q
		i = aA
		j = aB
		k = Q
		l = f
		n = 4
		goto b
	}
	bX = ec
	goto au
co:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 16
	iB = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aD)))
	iD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bS = iC
	aE = iF
	aF = iD
	d6 = iE
	goto cp
q:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = eb
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bS
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = T
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	ec = 0
	goto p
cq:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	bT = iM
	goto cr
cs:
	iO = m.G0
	d7 = iO - 16
	m.G0 = d7
	T = d7
	goto ct
cu:
	m.StepsLeft = b - 1
	iQ = Fn9546(m, aE, aF)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		ea = aE
		eb = 0
		goto q
	}
	bU = iQ
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bU
	bV = T + 12
	goto cx
cy:
	bW = 1
	m.StepsLeft = b - 1
	iU = Fn7660(m, bW, bV, bS)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == bW {
		ea = bV
		eb = bW
		goto q
	}
	d9 = iU
	goto cz
cA:
	m.G0 = T + 16
	ec = d9
	goto p
av:
	ed = 2
	ee = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if ee == 0 {
		d = ed
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = bX
	d = ed
	goto a
ax:
	eg = 1
	eh = aB & 256
	if eh != 0 {
		d = eg
		goto a
	}
	ei = eh
	ej = eg
	goto ay
aA:
	b1 = 0
	ja = m.G1
	if ja == 2 {
		goto cB
	}
	v = aH
	b3 = b1
	ek = b1
cC:
	ji = m.G1
	if ji == 2 {
		goto cD
	}
	b4 = b1
cE:
	jp = m.G1
	if jp == 0 {
		goto cF
	}
	aI = ek
cG:
	jt = m.G1
	if jt == 0 {
		goto cH
	}
	b7 = b3
	G = aI
cI:
	jv = m.G1
	em = 0
	if base.B2i32(jv == em)|base.B2i32(b4 == em) != 0 {
		goto cJ
	}
	b8 = b7
cK:
	jy = m.G1
	if jy == 0 {
		goto cL
	}
	ep = b8
	eq = G
cM:
	cb = ep
	cc = eq
r:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(b4 == 1) != 0 {
		goto cN
	}
c:
	jN = m.G1
	if jN == 1 {
		g = aH
		h = bY
		i = bZ
		j = b0
		k = Q
		l = f
		n = 5
		goto b
	}
	goto aB
cB:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 12
	je = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(b2)))
	jg = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	v = jf
	b3 = jh
	ek = jg
	goto cC
s:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = eu
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = v
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = es
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 12
	goto c
cD:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	b4 = jo
	goto cE
cF:
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	if jq&31 != 1 {
		goto c
	}
	jr = *(*int32)(unsafe.Add(a, _consts[107]))
	if jr != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	js = Fn5688(m, v)
	a = m.M
	b = m.StepsLeft
	aI = base.B2i32(js == 0)
	goto cG
cH:
	if aI != 0 {
		cb = b3
		cc = aI
		goto r
	}
	if v == 0 {
		goto d
	}
	if v&3 != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b5&31 != 26 {
		goto d
	}
	if b5&127002 == 53274 {
		goto d
	}
	if b5&131072 != 0 {
		goto cO
	}
	el = 1610612736
cP:
	aJ = el
cQ:
	b6 = aJ & 335544320
	if b6 != 0 {
		cb = b6
		cc = aJ
		goto r
	}
	b7 = b6
	G = aJ
	goto cI
d:
	ju = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aJ = ju
	goto cQ
cO:
	el = 1879048193
	goto cP
cJ:
	m.StepsLeft = b - 1
	jw = Fn9348(m, G)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		es = b7
		et = G
		eu = 0
		goto s
	}
	b8 = jw
	goto cK
cL:
	if b8&67108864 != 0 {
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, _consts[116]))
	en = jz + G&524287*20
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(en+16))))
	b9 = int32(uint32(G)>>19) & 255
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(en+17))))
	if uint32(ca) < uint32(b9) {
		goto cR
	}
	eo = ca
cS:
	if uint32(eo) <= uint32(jA) {
		goto c
	}
	ep = ca
	eq = b9
	goto cM
cR:
	eo = b9
	goto cS
cN:
	m.StepsLeft = b - 1
	jC = Fn5673(m, v)
	a = m.M
	b = m.StepsLeft
	er = 1
	jD = m.G1
	if jD == er {
		es = cb
		et = cc
		eu = er
		goto s
	}
	goto c
aC:
	d = 0
	goto a
aE:
	jQ = *(*int32)(unsafe.Add(a, _consts[117]))
	aK = jQ
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5083(m, aK, 25210477, 0)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		g = aK
		h = ce
		i = cf
		j = cg
		k = ch
		l = f
		n = 6
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	jV = *(*int32)(unsafe.Add(a, uint32(ci)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(jV&-2+60))))
	aL = base.B2i32(jW&128 == 0)
	goto aL
aM:
	if aL != 0 {
		w = p
		y = r
		fr = aL
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	jY = m.G0
	cj = jY - 16
	m.G0 = cj
	jZ = *(*int32)(unsafe.Add(a, _consts[108]))
	ew = *(*int32)(unsafe.Add(a, _consts[107]))
	if ew != 0 {
		ck = ew
		goto t
	}
	m.StepsLeft = b - 1
	ex = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ex
	ey = 0
	ez = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	if ez == ey {
		ck = ey
		goto t
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ez+12)))
	ck = j0
t:
	j1 = *(*int32)(unsafe.Add(a, uint32(jZ+44)))
	m.G0 = cj + 16
	aM = base.B2i32(base.B2i32(j1 == ck) == 0)
	goto aN
aO:
	if aM != 0 {
		eC = aM
		goto aT
	}
	U = c + 44
	goto aP
aQ:
	j4 = m.G1
	if j4 == 2 {
		goto cT
	}
	cm = p
	cn = 4029
	co = U
cU:
	kc = m.G1
	kd = m.G1
	if kd == 2 {
		goto cV
	}
	eA = 0
cW:
	if base.B2i32(kc == 0)|base.B2i32(eA == 0) != 0 {
		goto cX
	}
u:
	ku = m.G1
	if ku == 1 {
		g = p
		h = r
		i = U
		j = s
		k = t
		l = f
		n = 7
		goto b
	}
	goto aR
cT:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 12
	j8 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	ka = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	cm = j9
	cn = ka
	co = kb
	goto cU
cY:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cm
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = co
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	goto u
cV:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	eA = kj
	goto cW
cX:
	eB = 1
	m.StepsLeft = b - 1
	Fn5821(m, cm, cn, co, eB)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == eB {
		goto cY
	}
	goto u
aU:
	aN = eC
	goto aV
aW:
	cq = 0
	ky = m.G1
	if ky == 2 {
		goto cZ
	}
	B = p
	cr = 4029
	cs = aN
	eD = cq
c0:
	kH = m.G1
	if kH == 2 {
		goto c1
	}
	ct = cq
c2:
	kO = m.G1
	if kO == 0 {
		goto c3
	}
	eF = cq
	H = eD
c4:
	kQ = m.G1
	if kQ == 0 {
		goto c5
	}
c6:
	kY = m.G1
	eJ = 0
	if base.B2i32(kY == eJ)|base.B2i32(ct == eJ) != 0 {
		goto c7
	}
c8:
	k0 = m.G1
	if k0 == 0 {
		goto c9
	}
da:
	k1 = m.G1
	if k1 == 0 {
		goto db
	}
dc:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(ct == 1) != 0 {
		goto dd
	}
de:
	k5 = m.G1
	if k5 == 0 {
		goto df
	}
v:
	lf = m.G1
	if lf == 1 {
		g = p
		h = r
		i = aN
		j = s
		k = t
		l = f
		n = 8
		goto b
	}
	goto aX
cZ:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 16
	kC = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(aO)))
	kE = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	B = kD
	cr = kG
	cs = kE
	eD = kF
	goto c0
w:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = eM
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = H
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	goto v
c1:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	ct = kN
	goto c2
c3:
	kP = m.G0
	eE = kP - 16
	m.G0 = eE
	eF = base.B2i32(B == 0)
	H = eE
	goto c4
c5:
	if eF != 0 {
		goto f
	}
	if B&3 != 0 {
		goto f
	}
	cu = 0
	eG = *(*int32)(unsafe.Add(a, _consts[107]))
	if eG == cu {
		goto dg
	}
	aP = eG
dh:
	if aP != 0 {
		goto di
	}
dj:
	cw = aP
x:
	m.StepsLeft = b - 1
	kT = Fn5629(m, cw)
	a = m.M
	b = m.StepsLeft
	eI = kT
dk:
	kV = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if kV == 0 {
		goto f
	}
	kW = *(*int32)(unsafe.Add(a, uint32(B&-65536)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW+36)))
	if eI != kX {
		goto da
	}
f:
	goto c6
dl:
	kU = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	eI = kU
	goto dk
dg:
	m.StepsLeft = b - 1
	cv = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cv
	if cv == 0 {
		cw = cu
		goto x
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	if eH == 0 {
		cw = cu
		goto x
	}
	kR = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	aP = kR
	goto dh
di:
	kS = *(*int32)(unsafe.Add(a, _consts[113]))
	if kS == 0 {
		goto dl
	}
	goto dj
c7:
	eK = 1
	m.StepsLeft = b - 1
	Fn5821(m, B, cr, cs, eK)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == eK {
		eM = 0
		goto w
	}
	goto c8
c9:
	m.G0 = H + 16
	goto v
db:
	m.StepsLeft = b - 1
	k2 = Fn5674(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H))) = k2
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn5113(m, 25210534, H)
	a = m.M
	b = m.StepsLeft
	eL = 1
	k4 = m.G1
	if k4 == eL {
		eM = eL
		goto w
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	lh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = lh
	goto aZ
a0:
	if aR != 0 {
		cK = p
		aa = r
		e5 = aR
		goto bg
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aS = lj & 8
	goto a1
a2:
	if aS != 0 {
		Z = p
		a5 = r
		a6 = aS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	aT = c + 44
	goto a3
a4:
	eO = 0
	lm = m.G1
	if lm == 2 {
		goto dm
	}
	cx = 4027
	cy = p
	cz = 4028
	aU = aT
	eP = eO
dn:
	lw = m.G1
	if lw == 2 {
		goto do
	}
	eQ = eO
dp:
	lD = m.G1
	if lD == 0 {
		goto dq
	}
	aW = eP
dr:
	lG = m.G1
	eR = 0
	if base.B2i32(lG == eR)|base.B2i32(eQ == eR) != 0 {
		goto ds
	}
	eS = aU
dt:
	lJ = m.G1
	if lJ == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lT = m.G1
	if lT == 1 {
		g = p
		h = r
		i = aT
		j = s
		k = t
		l = f
		n = 9
		goto b
	}
	aX = eT
	goto a5
dm:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 20
	lq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(V)))
	ls = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cx = lr
	cy = ls
	cz = lt
	aU = lu
	eP = lv
	goto dn
dv:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aW
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 20
	eT = 0
	goto y
do:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	eQ = lC
	goto dp
dq:
	lE = m.G0
	aV = lE - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 0
	lF = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(aV))) = lF
	aW = aV
	goto dr
ds:
	m.StepsLeft = b - 1
	lH = Fn5296(m, cx, cy, cz, aU, aW)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto dv
	}
	eS = lH
	goto dt
du:
	m.G0 = aW + 16
	eT = eS
	goto y
a6:
	if aX == 0 {
		goto dw
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	cA = lX & 8
	if cA != 0 {
		Z = p
		a5 = r
		a6 = cA
		goto i
	}
	lY = *(*int32)(unsafe.Add(a, _consts[114]))
	aZ = lY
	cB = cA
	goto a7
dw:
	aY = *(*int32)(unsafe.Add(a, uint32(r+20)))
	lV = base.B2i32(aY == 0)
	if aY == 0 {
		cH = aY
		cI = lV
		cJ = aX
		goto h
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aY))) = lW
	d = 2
	goto a
a8:
	eU = 0
	l2 = m.G1
	if l2 == 2 {
		goto dx
	}
	cC = aZ
	a1 = 25168399
	a2 = 40
	eV = eU
dy:
	mb = m.G1
	if mb == 2 {
		goto dz
	}
	cD = eU
dA:
	mi = m.G1
	if mi == 0 {
		goto dB
	}
	X = eV
dC:
	mk = m.G1
	eX = 0
	if base.B2i32(mk == eX)|base.B2i32(cD == eX) != 0 {
		goto dD
	}
	cE = a1
dE:
	mn = m.G1
	if mn == 0 {
		goto dF
	}
	cF = cE
dG:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(cD == 1) != 0 {
		goto dH
	}
	eY = a2
dI:
	mr = m.G1
	if mr == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mB = m.G1
	if mB == 1 {
		g = aZ
		h = r
		i = cB
		j = s
		k = t
		l = f
		n = 10
		goto b
	}
	a4 = e1
	goto a9
dx:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 16
	l6 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l8 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cC = l7
	a1 = ma
	a2 = l8
	eV = l9
	goto dy
A:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = e0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cC
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = X
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 16
	e1 = 0
	goto z
dz:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	cD = mh
	goto dA
dB:
	mj = m.G0
	eW = mj - 16
	m.G0 = eW
	X = eW
	goto dC
dD:
	m.StepsLeft = b - 1
	ml = Fn9546(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		eZ = a1
		e0 = 0
		goto A
	}
	cE = ml
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cE
	cF = X + 12
	goto dG
dH:
	cG = 1
	m.StepsLeft = b - 1
	mp = Fn7660(m, cG, cF, cC)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == cG {
		eZ = cF
		e0 = cG
		goto A
	}
	eY = mp
	goto dI
dJ:
	m.G0 = X + 16
	e1 = eY
	goto z
ba:
	Y = *(*int32)(unsafe.Add(a, uint32(r+20)))
	e2 = base.B2i32(Y == 0)
	if Y == 0 {
		cH = a4
		cI = e2
		cJ = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	e3 = e2
	e4 = Y
	goto bb
bc:
	d = 2
	goto a
bd:
	m.StepsLeft = b - 1
	Fn8365(m, Z)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		g = Z
		h = a5
		i = a6
		j = s
		k = t
		l = f
		n = 11
		goto b
	}
	goto be
bf:
	d = 1
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cK
	mI = *(*int32)(unsafe.Add(a, _consts[114]))
	ab = mI
	a7 = c + 32
	goto bi
bj:
	a8 = 0
	mK = m.G1
	if mK == 2 {
		goto dK
	}
	cL = 25191360
	a9 = a7
	e6 = a8
	cM = a8
	e7 = a8
dL:
	mU = m.G1
	if mU == 2 {
		goto dM
	}
	cN = a8
dN:
	m1 = m.G1
	if m1 == 0 {
		goto dO
	}
	cP = e6
	cQ = e7
dP:
	m2 = m.G1
	e9 = 0
	if base.B2i32(m2 == e9)|base.B2i32(cN == e9) != 0 {
		goto dQ
	}
	I = cP
dR:
	m5 = m.G1
	if m5 == 0 {
		goto dS
	}
	cR = cM
dT:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(cN == 1) != 0 {
		goto dU
	}
dV:
	na = m.G1
	if na == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nk = m.G1
	if nk == 1 {
		g = ab
		h = aa
		i = a7
		j = s
		k = t
		l = f
		n = 12
		goto b
	}
	ba = fg
	goto bk
dK:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 20
	mO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(ac)))
	mQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cL = mP
	a9 = mT
	e6 = mQ
	cM = mR
	e7 = mS
	goto dL
C:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ff
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cQ
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 20
	fg = 0
	goto B
dM:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	cN = m0
	goto dN
dO:
	e8 = m.G0
	cO = e8 - 16
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = a9
	cP = e8
	cQ = cO
	goto dP
dQ:
	m.StepsLeft = b - 1
	m3 = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		fd = cP
		fe = cM
		ff = 0
		goto C
	}
	I = m3
	goto dR
dS:
	fa = I + 16
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if m6&32 != 0 {
		goto dX
	}
	fb = fa
dY:
	cR = fb
	goto dT
dX:
	m7 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = m7
	goto dY
dU:
	m.StepsLeft = b - 1
	Fn9413(m, I, cR, cL, a9)
	a = m.M
	b = m.StepsLeft
	fc = 1
	m9 = m.G1
	if m9 == fc {
		fd = I
		fe = cR
		ff = fc
		goto C
	}
	goto dV
dW:
	m.G0 = cQ + 16
	fg = I
	goto B
bl:
	fh = 0
	nm = m.G1
	if nm == 2 {
		goto dZ
	}
	cT = ab
	cU = ba
	fi = fh
d0:
	nu = m.G1
	if nu == 2 {
		goto d1
	}
	cV = fh
d2:
	nB = m.G1
	if nB == 0 {
		goto d3
	}
	bb = cU
	bc = fi
d4:
	nE = m.G1
	fj = 0
	if base.B2i32(nE == fj)|base.B2i32(cV == fj) != 0 {
		goto d5
	}
	fk = bb
d6:
	nH = m.G1
	if nH != 0 {
		goto d7
	}
	bd = bc + 8
d8:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(cV == 1) != 0 {
		goto d9
	}
	fl = bd
ea:
	nL = m.G1
	if nL == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nV = m.G1
	if nV == 1 {
		g = ab
		h = aa
		i = ba
		j = s
		k = t
		l = f
		n = 13
		goto b
	}
	cY = fo
	goto bm
dZ:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 12
	nq = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(cS)))
	ns = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = nr
	cU = nt
	fi = ns
	goto d0
E:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = fn
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cT
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = bc
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 12
	fo = 0
	goto D
d1:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	cV = nA
	goto d2
d3:
	nC = m.G0
	ae = nC - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cU
	m.StepsLeft = b - 1
	nD = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = nD
	bb = ae + 8
	bc = ae
	goto d4
d5:
	m.StepsLeft = b - 1
	nF = Fn9619(m, bb)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		fm = bb
		fn = 0
		goto E
	}
	fk = nF
	goto d6
d7:
	bd = fk
	goto d8
d9:
	cW = 1
	m.StepsLeft = b - 1
	nJ = Fn7660(m, cW, bd, cT)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == cW {
		fm = bd
		fn = cW
		goto E
	}
	fl = nJ
	goto ea
eb:
	m.G0 = bc + 16
	fo = fl
	goto D
bn:
	fp = 2
	fq = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	if fq == 0 {
		d = fp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = cY
	d = fp
	goto a
bp:
	if w == 0 {
		goto g
	}
	if w&3 != 0 {
		goto g
	}
	nY = *(*int32)(unsafe.Add(a, uint32(w)))
	if nY&31 != 12 {
		goto g
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cZ = nZ & -2
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cZ == 27859872 {
		ft = 6
		goto ed
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cZ+52)))
	if fs != 0 {
		cZ = fs
		goto ec
	}
g:
	ft = 0
ed:
	be = base.B2i32(ft == 0)
	goto bq
br:
	if be != 0 {
		c2 = w
		fz = be
		c3 = s
		c4 = t
		c5 = f
		goto bw
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bf
	n1 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bf
	fu = y + 16
	n2 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if n2 != 0 {
		goto ee
	}
	fv = bf
ef:
	bg = 0
	bh = fu
	bi = fv
	bj = c + 40
	goto bs
ee:
	fv = c + 44
	goto ef
bt:
	m.StepsLeft = b - 1
	n4 = Fn11160(m, w, 10, bi, bj)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		g = w
		h = y
		i = bg
		j = bh
		k = bi
		l = bj
		n = 14
		goto b
	}
	c0 = n4
	goto bu
bv:
	if c0 != 0 {
		d = bg
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c1 == 0 {
		goto F
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fw == 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fw
	py = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c1+4))) = py
F:
	fx = 2
	fy = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if fy == 0 {
		d = fx
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(fy))) = n7
	d = fx
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c2
	n9 = *(*int32)(unsafe.Add(a, _consts[114]))
	af = n9
	bk = c + 16
	goto by
bz:
	bl = 0
	ob = m.G1
	if ob == 2 {
		goto eg
	}
	c6 = 25385129
	bm = bk
	fA = bl
	c7 = bl
	fB = bl
eh:
	ol = m.G1
	if ol == 2 {
		goto ei
	}
	c8 = bl
ej:
	os = m.G1
	if os == 0 {
		goto ek
	}
	da = fA
	db = fB
el:
	ot = m.G1
	fD = 0
	if base.B2i32(ot == fD)|base.B2i32(c8 == fD) != 0 {
		goto em
	}
	J = da
en:
	ow = m.G1
	if ow == 0 {
		goto eo
	}
	dc = c7
ep:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(c8 == 1) != 0 {
		goto eq
	}
er:
	oB = m.G1
	if oB == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oL = m.G1
	if oL == 1 {
		g = af
		h = y
		i = bk
		j = c3
		k = c4
		l = c5
		n = 15
		goto b
	}
	bn = fK
	goto bA
eg:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 20
	of = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(of)))
	og = *(*int32)(unsafe.Add(a, uint32(ag)))
	oh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	oj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ok = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c6 = og
	bm = ok
	fA = oh
	c7 = oi
	fB = oj
	goto eh
H:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = fJ
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = fI
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = db
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 20
	fK = 0
	goto G
ei:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	c8 = or
	goto ej
ek:
	fC = m.G0
	c9 = fC - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = bm
	da = fC
	db = c9
	goto el
em:
	m.StepsLeft = b - 1
	ou = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		fH = da
		fI = c7
		fJ = 0
		goto H
	}
	J = ou
	goto en
eo:
	fE = J + 16
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ox&32 != 0 {
		goto et
	}
	fF = fE
eu:
	dc = fF
	goto ep
et:
	oy = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = oy
	goto eu
eq:
	m.StepsLeft = b - 1
	Fn9413(m, J, dc, c6, bm)
	a = m.M
	b = m.StepsLeft
	fG = 1
	oA = m.G1
	if oA == fG {
		fH = J
		fI = dc
		fJ = fG
		goto H
	}
	goto er
es:
	m.G0 = db + 16
	fK = J
	goto G
bB:
	fL = 0
	oN = m.G1
	if oN == 2 {
		goto ev
	}
	de = af
	df = bn
	fM = fL
ew:
	oV = m.G1
	if oV == 2 {
		goto ex
	}
	dg = fL
ey:
	o2 = m.G1
	if o2 == 0 {
		goto ez
	}
	bo = df
	bp = fM
eA:
	o5 = m.G1
	fN = 0
	if base.B2i32(o5 == fN)|base.B2i32(dg == fN) != 0 {
		goto eB
	}
	fO = bo
eC:
	o8 = m.G1
	if o8 != 0 {
		goto eD
	}
	bq = bp + 8
eE:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(dg == 1) != 0 {
		goto eF
	}
	fP = bq
eG:
	pc = m.G1
	if pc == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pm = m.G1
	if pm == 1 {
		g = af
		h = y
		i = bn
		j = c3
		k = c4
		l = c5
		n = 16
		goto b
	}
	fT = fS
	goto bC
ev:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 12
	oR = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(dd)))
	oT = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = oS
	df = oU
	fM = oT
	goto ew
J:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = fR
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(di))) = de
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = bp
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	fS = 0
	goto I
ex:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	dg = o1
	goto ey
ez:
	o3 = m.G0
	ai = o3 - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = df
	m.StepsLeft = b - 1
	o4 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = o4
	bo = ai + 8
	bp = ai
	goto eA
eB:
	m.StepsLeft = b - 1
	o6 = Fn9619(m, bo)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		fQ = bo
		fR = 0
		goto J
	}
	fO = o6
	goto eC
eD:
	bq = fO
	goto eE
eF:
	dh = 1
	m.StepsLeft = b - 1
	pa = Fn7660(m, dh, bq, de)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == dh {
		fQ = bq
		fR = dh
		goto J
	}
	fP = pa
	goto eG
eH:
	m.G0 = bp + 16
	fS = fP
	goto I
bD:
	fU = 2
	fV = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if fV == 0 {
		d = fU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = fT
	fW = fU
	goto bE
bF:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
}
func Fn8621(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, fv, fw, fx, fy, fz, I, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, aF, dg, b6, a8, aG, aH, J, i, x, dh, aI, fL, fM, fN int32
	var fO, fP, fQ, fR, j, fS, fT, b7, di, fU, b8, dj, fV, fW, a9, h int32
	var fX, fY, b9, dk, fZ, dl, f0, f1, ba, dm, dn, f2, do, aJ, bb, f3 int32
	var dp, bc, f4, f5, f6, f7, f8, aw, f9, ga, gb, gc, gd, ge, bd, ca int32
	var cb, cc, cd, dq, gf, gg, gh, gi, gj, gk, gl, dr, gm, gn, ce, gp int32
	var ds, gq, gr, dt, gs, gt, gu, gv, gw, gx, gy, ax, gz, gA, gB, du int32
	var gC, cf, gD, c, dv, dw, gE, cg, gF, be, ch, bf, dx, dy, dz, bg int32
	var K, ad, Y, B, e, gG, ci, cj, gH, dA, ck, gI, cl, gJ, gK, gL int32
	var gM, gN, bh, gO, gP, gQ, gR, ay, ao, dB, dC, gS, gT, gU, gV, gW int32
	var gX, gY, aK, gZ, g0, dD, L, bi, g1, dE, g2, dF, g3, g4, cm, g5 int32
	var Z, g6, aL, g7, g8, g9, ha, dG, hb, cn, hc, aM, hd, bj, bk, he int32
	var dH, hf, hg, hh, hi, bl, hj, dI, hk, hl, dJ, co, hm, bm, bn, bo int32
	var bp, hn, ho, hp, hq, hr, hs, bq, ht, hu, hv, dK, dL, hw, dM, dN int32
	var aN, hx, dO, dP, hy, dQ, dR, aO, br, hz, cp, dS, dT, az, aP, bs int32
	var cq, hA, hB, hC, dU, hD, dV, bt, dW, cr, cs, ct, hE, dX, aA, aB int32
	var aa, hF, aQ, dY, hG, dZ, d0, d1, d2, d3, d4, cu, z, C, d, f int32
	var A, hH, d5, hI, d6, d7, d8, d9, bu, hJ, ea, hK, cv, hL, hM, hN int32
	var hO, hP, bv, hQ, hR, hS, hT, aC, ap, eb, ec, hU, hV, hW, hX, hY int32
	var hZ, h0, aR, h1, h2, ed, N, bw, h3, ee, h4, ef, h5, h6, cw, h7 int32
	var ab, h8, aS, h9, ia, ib, ic, eg, id, cx, ie, aT, ig, bx, by, ih int32
	var eh, ii, ij, ik, il, bz, im, ei, in, io, ej, cy, ip, bA, bB, bC int32
	var bD, iq, ir, is, it, iu, iv, bE, iw, ix, iy, ek, iz, el, y, iA int32
	var g, iB, em, iC, cz, iD, iE, cA, cB, cC, iF, cD, iG, iH, iI, iJ int32
	var iK, cE, iL, iM, iN, aU, en, eo, iO, iP, iQ, iR, iS, iT, iU, ep int32
	var iV, eq, iW, bF, bG, iX, er, cF, iY, iZ, aq, i0, cG, es, i1, et int32
	var eu, i2, i3, i4, i5, i6, i7, cH, i8, i9, ja, ev, jb, ew, cI, ac int32
	var jc, jd, je, aV, jf, jg, ex, ar, aW, jh, ji, jj, jk, ey, bH, jl int32
	var jm, jn, aX, jo, jp, jq, bI, jr, aY, ae, as, js, cJ, jt, ju, cK int32
	var jv, ez, eA, eB, eC, aZ, bJ, bK, jw, cL, eD, eE, a0, bL, jx, jy int32
	var jz, jA, eF, cM, eG, eH, eI, eJ, jB, eK, cN, cO, cP, cQ, jC, eL int32
	var cR, cS, cT, cU, jD, jE, cV, cW, cX, cY, jF, cZ, jG, jH, jI, jJ int32
	var jK, c0, jL, jM, jN, a1, eM, eN, jO, jP, jQ, jR, jS, jT, jU, eO int32
	var jV, eP, jW, bM, bN, jX, eQ, c1, jY, jZ, at, j0, c2, eR, j1, eS int32
	var eT, j2, j3, j4, j5, j6, j7, c3, j8, j9, ka, eU, kb, eV, a2, af int32
	var D, E, F, kc, kd, c4, c5, ke, kf, kg, bO, kh, a3, au, ki, kj int32
	var kk, kl, eW, bP, km, kn, ko, aD, kp, kq, kr, a4, ks, kt, ag, ah int32
	var ai, aj, ak, al, am, an, ku, c6, kv, kw, kx, ky, kz, eX, kA, kB int32
	var bQ, c7, kC, kD, kE, kF, kG, kH, kI, kJ, eY, eZ, kK, kL, e0, kM int32
	var kN, kO, kP, kQ, kR, kS, e1, kT, kU, kV, e2, kW, e3, G, O, P int32
	var Q, R, S, T, U, V, W, kX, c8, e4, bR, bS, bT, bU, bV, bW int32
	var bX, bY, aE, bZ, kY, kZ, a5, k0, e5, b0, k1, k2, k3, k4, k5, b1 int32
	var k6, k7, k8, k9, av, e6, e7, e8, la, lb, lc, ld, le, lf, lg, e9 int32
	var lh, li, c9, fa, a6, lj, lk, da, b2, db, dc, ll, fb, lm, ln, b3 int32
	var lo, fc, lp, lq, dd, lr, ls, lt, lu, lv, lw, b4, lx, ly, lz, fd int32
	var lA, b5, lB, lC, lD, lE, fe, ff, de, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, lF, lG, lH, lI, lJ, lK, lL, lM, fp, lN, lO, lP, lQ, lR int32
	var lS, lT, df, a7, lU, fq, lV, lW, lX, lY, fr, lZ, fs, l1, ft, l2 int32
	var l3, l4, l5, l6, fu, l7, l8, l9, ma, mb, mc, md, k, l, n, o int32
	var p, q, r, s, t, u, v, w, me, mf, mg, mh, mi, mj, X, mk int32
	var ml, mm int32
	_, _, _, _ = ji, jy, kj, lV
	H = 0
	fv = m.G1
	if fv == 2 {
		goto x
	}
	aF = l0
	dg = H
	b6 = H
	a8 = H
	aG = H
	aH = H
	J = H
	i = H
	x = H
	dh = H
	aI = H
y:
	fL = m.G1
	if fL == 2 {
		goto z
	}
	j = H
A:
	fS = m.G1
	if fS == 0 {
		goto B
	}
	a9 = dg
	h = dh
C:
	fX = m.G1
	if fX == 0 {
		goto D
	}
	aJ = a9
	bb = b6
E:
	f3 = m.G1
	dp = 0
	if base.B2i32(f3 == dp)|base.B2i32(j == dp) != 0 {
		goto F
	}
	cf = aF
G:
	gD = m.G1
	if gD == 0 {
		G = cf
		O = aJ
		P = bb
		Q = a8
		R = aG
		S = aH
		T = J
		U = i
		V = x
		W = aI
		goto b
	}
	c = cf
	dv = aJ
	dw = bb
H:
	gE = m.G1
	if gE == 0 {
		goto I
	}
	bg = dv
	K = dw
	ad = a8
	Y = aG
	B = aH
	e = aI
J:
	gG = m.G1
	if gG == 0 {
		goto K
	}
	cj = bg
L:
	gH = m.G1
	if gH == 0 {
		goto M
	}
	ck = cj
N:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	dM = K
P:
	dN = ck
	aN = dM
Q:
	hx = m.G1
	if hx == 0 {
		goto R
	}
	dS = dN
	dT = aN
	az = ad
S:
	aP = dS
	bs = dT
	cq = Y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
	dU = cq
V:
	hD = m.G1
	if hD == 0 {
		goto W
	}
	cr = aP
	cs = bs
	ct = dU
X:
	hE = m.G1
	if hE == 0 {
		G = c
		O = cr
		P = cs
		Q = az
		R = ct
		S = B
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	dX = cr
	aA = cs
	aB = az
	aa = ct
Y:
	hF = m.G1
	if hF == 0 {
		goto Z
	}
	d2 = dX
	d3 = B
	d4 = J
aa:
	cu = d2
	z = aA
	C = aB
	d = aa
	f = d3
	A = d4
j:
	hH = m.G1
	if hH == 0 {
		goto ab
	}
	bu = cu
ac:
	hJ = m.G1
	if C != 0 {
		goto ad
	}
	ea = 1
ae:
	if ea != 0 {
		goto af
	}
	y = z
ag:
	iA = m.G1
	if iA != 0 {
		goto ah
	}
	g = y & 1
ai:
	iB = m.G1
	if iB == 0 {
		goto aj
	}
	cz = bu
ak:
	iD = m.G1
	if iD|cz == 0 {
		goto al
	}
	cB = cz
	cC = i
am:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(j == 4) != 0 {
		goto an
	}
	ew = cC
ao:
	cI = cB
	ac = ew
ap:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(j == 5) != 0 {
		goto aq
	}
	aV = C
ar:
	jf = m.G1
	if jf == 0 {
		goto as
	}
	ex = cI
at:
	ar = ex
	aW = aV
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(j == 6) != 0 {
		goto av
	}
aw:
	jk = m.G1
	if jk == 0 {
		goto ax
	}
	bH = aW
ay:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(j == 7) != 0 {
		goto az
	}
	aX = ar
aA:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(j == 8) != 0 {
		goto aB
	}
	bI = bH
aC:
	jr = m.G1
	if base.B2i32(jr == 0)&base.B2i32(bI != 3) != 0 {
		ar = aX
		aW = bI
		goto au
	}
	aY = aX
	ae = bI
	as = ac
d:
	js = m.G1
	if js != 0 {
		goto aD
	}
	cJ = f | e
aE:
	jt = m.G1
	if jt == 0 {
		goto aF
	}
	aZ = cJ
	bJ = A
	bK = as
aG:
	jw = m.G1
	if jw == 0 {
		goto aH
	}
	eD = aZ
	eE = ae
aI:
	a0 = eD
	bL = eE
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(j == 9) != 0 {
		goto aK
	}
aL:
	jA = m.G1
	if jA == 0 {
		goto aM
	}
	eG = a0
	eH = bL
aN:
	eI = eG
	eJ = eH
aO:
	jB = m.G1
	if jB != 0 {
		goto aP
	}
	eK = f
aQ:
	cN = eJ
	cO = bJ
	cP = bK
	cQ = eK
aR:
	jC = m.G1
	if g != 0 {
		goto aS
	}
	eL = 1
aT:
	if eL == 0 {
		cV = cQ
		cW = cN
		cX = cO
		cY = cP
		goto aU
	}
	cR = cQ
	cS = cN
	cT = cO
	cU = cP
aV:
	jD = m.G1
	if jD == 0 {
		goto aW
	}
aX:
	cV = cR
	cW = cS
	cX = cT
	cY = cU
aU:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(j == 10) != 0 {
		goto aY
	}
	eV = y
aZ:
	a2 = cV
	af = eV
	D = cW
	E = cX
	F = cY
a0:
	kc = m.G1
	if kc == 0 {
		goto a1
	}
	c5 = a2
a2:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(j == 11) != 0 {
		goto a3
	}
	bO = c5
a4:
	kh = m.G1
	if base.B2i32(kh == 0)&base.B2i32(bO == 3) != 0 {
		G = c
		O = bO
		P = af
		Q = D
		R = d
		S = f
		T = E
		U = F
		V = g
		W = e
		goto b
	}
	a3 = bO
	au = af
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(j == 12) != 0 {
		goto a6
	}
a7:
	kl = m.G1
	if kl == 0 {
		goto a8
	}
	bP = a3
a9:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
	aD = au
bb:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(j == 14) != 0 {
		goto bc
	}
	a4 = bP
bd:
	ks = m.G1
	if base.B2i32(ks == 0)&base.B2i32(a4 != 3) != 0 {
		a3 = a4
		au = aD
		goto a5
	}
	kt = m.G1
	if kt == 0 {
		G = c
		O = a4
		P = aD
		Q = D
		R = d
		S = f
		T = E
		U = F
		V = g
		W = e
		goto b
	}
	ag = a4
	ah = aD
	ai = D
	aj = d
	ak = f
	al = E
	am = F
	an = g
c:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(j == 15) != 0 {
		goto be
	}
	e3 = c
bf:
	G = e3
	O = ag
	P = ah
	Q = ai
	R = aj
	S = ak
	T = al
	U = am
	V = an
	W = e
b:
	kX = m.G1
	if kX == 0 {
		goto bg
	}
	c8 = G
	e4 = O
	bR = P
	bS = j
	bT = Q
	bU = R
	bV = S
	bW = T
	bX = U
	bY = V
	aE = h
	bZ = W
bh:
	kY = m.G1
	if kY == 0 {
		goto bi
	}
	a5 = e4
bj:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(bS == 16) != 0 {
		goto bk
	}
	b5 = c8
bl:
	lB = m.G1
	if lB == 0 {
		goto bm
	}
bn:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(bS == 17) != 0 {
		goto bo
	}
bp:
	lE = m.G1
	if lE == 0 {
		goto bq
	}
	fe = b5
	ff = a5
	de = bR
	fg = bS
	fh = bT
	fi = bU
	fj = bV
	fk = bW
	fl = bX
	fm = bY
	fn = aE
	fo = bZ
br:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(fg == 18) != 0 {
		goto bs
	}
bt:
	md = m.G1
	if md == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 44
	fz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(I)))
	fB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(I)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(I)+28))
	fH = *(*int32)(unsafe.Add(a, uint32(I)+32))
	fI = *(*int32)(unsafe.Add(a, uint32(I)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+40))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aF = fA
	dg = fK
	b6 = fB
	a8 = fC
	aG = fD
	aH = fE
	J = fF
	i = fG
	x = fH
	dh = fI
	aI = fJ
	goto y
a:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = w
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = v
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 44
	m.StepsLeft = b
	return 0
z:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	j = fR
	goto A
B:
	fT = m.G0
	b7 = 16
	di = fT - b7
	m.G0 = di
	fU = m.G0
	b8 = fU - b7
	m.G0 = b8
	m.StepsLeft = b - 1
	dj = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = dj
	fV = *(*int32)(unsafe.Add(a, uint32(dj+8)))
	m.StepsLeft = b - 1
	fW = Fn10832(m, fV)
	a = m.M
	b = m.StepsLeft
	m.G0 = b8 + b7
	a9 = base.B2i32(fW != 0)
	h = di
	goto C
D:
	if a9 != 0 {
		c = aF
		dv = a9
		dw = b6
		goto H
	}
	fY = m.G0
	b9 = fY - 16
	m.G0 = b9
	m.StepsLeft = b - 1
	dk = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dk
	fZ = *(*int32)(unsafe.Add(a, uint32(dk+8)))
	m.StepsLeft = b - 1
	dl = Fn10856(m, fZ)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		goto bv
	}
	ba = 0
bw:
	m.G0 = b9 + 16
	dm = 0
	dn = base.B2i32(ba&1 == dm)
	if dn == dm {
		goto bx
	}
	m.StepsLeft = b - 1
	f2 = Fn10005(m, ba)
	a = m.M
	b = m.StepsLeft
	do = f2
by:
	aJ = do
	bb = dn
	goto E
bv:
	f0 = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+32)))
	ba = f1
	goto bw
bx:
	do = ba<<8 | 14
	goto by
F:
	bc = 0
	f4 = m.G1
	if f4 == 2 {
		goto bz
	}
	bd = aF
	ca = aJ
	cb = bc
	cc = bc
	cd = 4172
	dq = bc
bA:
	gf = m.G1
	if gf == 2 {
		goto bB
	}
	dr = bc
bC:
	gm = m.G1
	if gm == 0 {
		goto bD
	}
	ce = dq
bE:
	gp = m.G1
	ds = 0
	if base.B2i32(gp == ds)|base.B2i32(dr == ds) != 0 {
		goto bF
	}
	dt = bd
bG:
	gs = m.G1
	if gs == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gC = m.G1
	if gC == 1 {
		k = aF
		l = aJ
		n = bb
		o = a8
		p = aG
		q = aH
		r = J
		s = i
		t = x
		u = h
		v = aI
		w = 0
		goto a
	}
	cf = du
	goto G
bz:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 24
	f8 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ga = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bd = f9
	ca = ga
	cb = gb
	cc = gc
	cd = gd
	dq = ge
	goto bA
bI:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bd
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ce
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 24
	du = 0
	goto k
bB:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	dr = gl
	goto bC
bD:
	m.StepsLeft = b - 1
	gn = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	ce = gn
	goto bE
bF:
	m.StepsLeft = b - 1
	gq = Fn4917(m, bd, ca, cb, cc, cd, ce)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bI
	}
	dt = gq
	goto bG
bH:
	du = dt
	goto k
I:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&1040384 != 0 {
		goto bJ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	be = gF
bK:
	ch = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if ch == 2 {
		c8 = c
		e4 = be
		bR = ch
		bS = j
		bT = cg
		bU = aG
		bV = aH
		bW = J
		bX = i
		bY = x
		aE = h
		bZ = aI
		goto bh
	}
	bf = 0
	dx = 1
	dy = *(*int32)(unsafe.Add(a, uint32(be)))
	dz = dy & dx
	bg = base.B2i32(dz == bf)
	K = ch
	ad = base.B2i32(c == bf) | base.B2i32(c&3 != bf) | base.B2i32(bf <= cg)
	Y = dy
	B = dx
	e = dz
	goto J
bJ:
	be = c + 16
	goto bK
K:
	if bg != 0 {
		dX = bg
		aA = K
		aB = ad
		aa = Y
		goto Y
	}
	ci = K & 1
	if ci != 0 {
		cj = ci
		goto L
	}
	cu = ci
	z = K
	C = ad
	d = Y
	f = 0
	A = Y
	goto j
M:
	if ad != 0 {
		dN = cj
		aN = K
		goto Q
	}
	dA = base.B2i32(K == -2147483647)
	if K == -2147483647 {
		G = c
		O = dA
		P = K
		Q = ad
		R = Y
		S = B
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	ck = dA
	goto N
O:
	cl = 0
	gJ = m.G1
	if gJ == 2 {
		goto bL
	}
	ay = K
	ao = 3
	dB = cl
	dC = cl
bM:
	gS = m.G1
	if gS == 2 {
		goto bN
	}
	aK = cl
bO:
	gZ = m.G1
	if gZ == 0 {
		goto bP
	}
	L = dB
	bi = dC
bQ:
	g1 = m.G1
	if bi != 0 {
		goto bR
	}
	dE = 1
bS:
	if dE != 0 {
		goto bT
	}
	Z = ay
bU:
	g6 = m.G1
	if g6 != 0 {
		goto bV
	}
	aL = base.B2i32(Z == 0)
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
bY:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(aK == 1) != 0 {
		goto bZ
	}
	cn = Z
b0:
	hc = m.G1
	if hc == 0 {
		co = cn
		goto l
	}
	aM = cn
h:
	hd = m.G1
	if hd == 0 {
		goto b1
	}
	bj = aM
	bk = ao
b2:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(aK == 2) != 0 {
		goto b3
	}
b4:
	hg = m.G1
	if hg == 0 {
		goto b5
	}
	bl = bj
b6:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(aK == 3) != 0 {
		goto b7
	}
	dJ = bl
b8:
	co = dJ
l:
	hm = m.G1
	if hm == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dL = 1
	hw = m.G1
	if hw == dL {
		k = c
		l = ck
		n = K
		o = ad
		p = Y
		q = B
		r = J
		s = i
		t = x
		u = h
		v = e
		w = dL
		goto a
	}
	dM = dK
	goto P
bL:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bh)))
	gP = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ay = gO
	ao = gR
	dB = gP
	dC = gQ
	goto bM
e:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = bp
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bo
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 16
	dK = 0
	goto m
bN:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	aK = gY
	goto bO
bP:
	g0 = m.G0
	dD = g0 - 16
	m.G0 = dD
	L = dD
	bi = base.B2i32(ay&1 == 0)
	goto bQ
bR:
	dE = g1
	goto bS
bT:
	g2 = m.G1
	dF = 0
	if base.B2i32(g2 == dF)|base.B2i32(aK == dF) != 0 {
		goto ca
	}
	cm = ay
cb:
	g5 = m.G1
	if g5 == 0 {
		co = cm
		goto l
	}
	Z = cm
	goto bU
ca:
	m.StepsLeft = b - 1
	g3 = Fn7473(m, ay, ao)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		bm = ay
		bn = ao
		bo = bi
		bp = 0
		goto e
	}
	cm = g3
	goto cb
bV:
	aL = bi
	goto bW
bX:
	if aL != 0 {
		aM = Z
		goto h
	}
	if Z&2 != 0 {
		aM = Z
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g8&31 != 10 {
		aM = Z
		goto h
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	ha = Fn4300(m, Z, ao)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hb = m.G1
	if hb == dG {
		bm = Z
		bn = ao
		bo = aL
		bp = dG
		goto e
	}
	cn = ha
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	bj = L + 12
	bk = L + 8
	goto b2
b3:
	dH = 1
	m.StepsLeft = b - 1
	Fn7433(m, bj, bk, dH)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dH {
		bm = bj
		bn = bk
		bo = aL
		bp = 2
		goto e
	}
	goto b4
b5:
	hh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bl = hi
	goto b6
b7:
	dI = 1
	m.StepsLeft = b - 1
	hk = Fn10885(m, bl, 45, dI, L)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == dI {
		bm = bl
		bn = bk
		bo = aL
		bp = 3
		goto e
	}
	dJ = hk
	goto b8
b9:
	m.G0 = L + 16
	dK = co
	goto m
R:
	if aN&1 != 0 {
		goto cc
	}
	dO = 2147483647
	dP = *(*int32)(unsafe.Add(a, uint32(aN)))
	hy = base.B2i32(int32(uint32(dP)>>13)&1 == 0)
	if int32(uint32(dP)>>13)&1 == 0 {
		G = c
		O = dO
		P = hy
		Q = ad
		R = Y
		S = B
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	dQ = dO
cd:
	dR = 1
	aO = dQ >> (uint(dR) % 32)
	br = Y >> (uint(dR) % 32)
	hz = base.B2i32(aO < br)
	if aO < br {
		G = c
		O = aO
		P = hz
		Q = br
		R = Y
		S = B
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	cp = 1
	dS = aO<<(uint(cp)%32) | cp
	dT = aO + cp
	az = br
	goto S
cc:
	dQ = aN
	goto cd
U:
	m.StepsLeft = b - 1
	hB = Fn11084(m, aP)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		k = c
		l = aP
		n = bs
		o = az
		p = cq
		q = B
		r = J
		s = i
		t = x
		u = h
		v = e
		w = 2
		goto a
	}
	dU = hB
	goto V
W:
	dV = aP - 2
	bt = bs - 1
	dW = base.B2i32(az < bt)
	if az < bt {
		aP = dV
		bs = bt
		cq = dW
		goto T
	}
	cr = dV
	cs = bt
	ct = dW
	goto X
Z:
	aQ = -2147483647
	dY = base.B2i32(aa != 2)
	if dY == 0 {
		goto ce
	}
	hG = base.B2i32(aa == 0)
	if aa == 0 {
		ag = hG
		ah = aA
		ai = aB
		aj = aa
		ak = B
		al = aQ
		am = i
		an = x
		goto c
	}
	dZ = aa & 2
	if dZ != 0 {
		ag = dZ
		ah = aA
		ai = aB
		aj = aa
		ak = B
		al = aQ
		am = i
		an = x
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d1 = base.B2i32(d0&31 != 10)
	if d0&31 != 10 {
		ag = d1
		ah = aA
		ai = aB
		aj = aa
		ak = B
		al = aQ
		am = i
		an = x
		goto c
	}
	d2 = d1
	d3 = 0
	d4 = aQ
	goto aa
ce:
	cu = dY
	z = aA
	C = aB
	d = 2
	f = B
	A = aQ
	goto j
ab:
	d5 = z & 1
	if d5 == 0 {
		goto cf
	}
	d9 = d5
cg:
	bu = d9
	goto ac
cf:
	hI = base.B2i32(z == 0)
	if z == 0 {
		ag = hI
		ah = z
		ai = C
		aj = d
		ak = f
		al = A
		am = i
		an = x
		goto c
	}
	d6 = z & 2
	if d6 != 0 {
		ag = d6
		ah = z
		ai = C
		aj = d
		ak = f
		al = A
		am = i
		an = x
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	d8 = base.B2i32(d7&31 != 10)
	if d7&31 != 10 {
		ag = d8
		ah = z
		ai = C
		aj = d
		ak = f
		al = A
		am = i
		an = x
		goto c
	}
	d9 = d8
	goto cg
ad:
	ea = hJ
	goto ae
af:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(j == 3) != 0 {
		goto ch
	}
	el = z
ci:
	y = el
	goto ag
ch:
	cv = 0
	hL = m.G1
	if hL == 2 {
		goto cj
	}
	aC = z
	ap = 3
	eb = cv
	ec = cv
ck:
	hU = m.G1
	if hU == 2 {
		goto cl
	}
	aR = cv
cm:
	h1 = m.G1
	if h1 == 0 {
		goto cn
	}
	N = eb
	bw = ec
co:
	h3 = m.G1
	if bw != 0 {
		goto cp
	}
	ee = 1
cq:
	if ee != 0 {
		goto cr
	}
	ab = aC
cs:
	h8 = m.G1
	if h8 != 0 {
		goto ct
	}
	aS = base.B2i32(ab == 0)
cu:
	h9 = m.G1
	if h9 == 0 {
		goto cv
	}
cw:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(aR == 1) != 0 {
		goto cx
	}
	cx = ab
cy:
	ie = m.G1
	if ie == 0 {
		cy = cx
		goto n
	}
	aT = cx
i:
	ig = m.G1
	if ig == 0 {
		goto cz
	}
	bx = aT
	by = ap
cA:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(aR == 2) != 0 {
		goto cB
	}
cC:
	ij = m.G1
	if ij == 0 {
		goto cD
	}
	bz = bx
cE:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(aR == 3) != 0 {
		goto cF
	}
	ej = bz
cG:
	cy = ej
n:
	ip = m.G1
	if ip == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iz = m.G1
	if iz == 1 {
		k = c
		l = bu
		n = z
		o = C
		p = d
		q = f
		r = A
		s = i
		t = x
		u = h
		v = e
		w = 3
		goto a
	}
	el = ek
	goto ci
cj:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 16
	hP = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	hR = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aC = hQ
	ap = hT
	eb = hR
	ec = hS
	goto ck
f:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = bD
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bA
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 16
	ek = 0
	goto o
cl:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	aR = h0
	goto cm
cn:
	h2 = m.G0
	ed = h2 - 16
	m.G0 = ed
	N = ed
	bw = base.B2i32(aC&1 == 0)
	goto co
cp:
	ee = h3
	goto cq
cr:
	h4 = m.G1
	ef = 0
	if base.B2i32(h4 == ef)|base.B2i32(aR == ef) != 0 {
		goto cI
	}
	cw = aC
cJ:
	h7 = m.G1
	if h7 == 0 {
		cy = cw
		goto n
	}
	ab = cw
	goto cs
cI:
	m.StepsLeft = b - 1
	h5 = Fn7473(m, aC, ap)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		bA = aC
		bB = ap
		bC = bw
		bD = 0
		goto f
	}
	cw = h5
	goto cJ
ct:
	aS = bw
	goto cu
cv:
	if aS != 0 {
		aT = ab
		goto i
	}
	if ab&2 != 0 {
		aT = ab
		goto i
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ia&31 != 10 {
		aT = ab
		goto i
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	ic = Fn4300(m, ab, ap)
	a = m.M
	b = m.StepsLeft
	eg = 1
	id = m.G1
	if id == eg {
		bA = ab
		bB = ap
		bC = aS
		bD = eg
		goto f
	}
	cx = ic
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ap
	bx = N + 12
	by = N + 8
	goto cA
cB:
	eh = 1
	m.StepsLeft = b - 1
	Fn7433(m, bx, by, eh)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == eh {
		bA = bx
		bB = by
		bC = aS
		bD = 2
		goto f
	}
	goto cC
cD:
	ik = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bz = il
	goto cE
cF:
	ei = 1
	m.StepsLeft = b - 1
	in = Fn10885(m, bz, 45, ei, N)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == ei {
		bA = bz
		bB = by
		bC = aS
		bD = 3
		goto f
	}
	ej = in
	goto cG
cH:
	m.G0 = N + 16
	ek = cy
	goto o
ah:
	g = x
	goto ai
aj:
	if g != 0 {
		aY = bu
		ae = C
		as = i
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	iC = base.B2i32(int32(uint32(em)>>13)&1 == 0)
	if int32(uint32(em)>>13)&1 == 0 {
		aY = iC
		ae = C
		as = i
		goto d
	}
	cz = f | e
	goto ak
al:
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = int32(uint32(iE)>>13) & 1
	if cA != 0 {
		cI = cA
		ac = d
		goto ap
	}
	cB = cA
	cC = d
	goto am
an:
	cD = 0
	iG = m.G1
	if iG == 2 {
		goto cK
	}
	aU = 1073741824
	en = cD
	eo = cD
cL:
	iO = m.G1
	if iO == 2 {
		goto cM
	}
	ep = cD
cN:
	iV = m.G1
	if iV == 0 {
		goto cO
	}
	bF = en
	bG = eo
cP:
	iX = m.G1
	er = 0
	if base.B2i32(iX == er)|base.B2i32(ep == er) != 0 {
		goto cQ
	}
	aq = bF
cR:
	i0 = m.G1
	if i0 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jb = m.G1
	if jb == 1 {
		k = c
		l = cB
		n = y
		o = C
		p = d
		q = f
		r = A
		s = cC
		t = g
		u = h
		v = e
		w = 4
		goto a
	}
	ew = ev
	goto ao
cK:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 12
	iK = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(cE)))
	iM = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	aU = iL
	en = iM
	eo = iN
	goto cL
cT:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = bG
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 12
	ev = 0
	goto p
cM:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	ep = iU
	goto cN
cO:
	eq = aU >> 31
	iW = *(*int32)(unsafe.Add(a, _consts[100]))
	bF = iW
	bG = eq ^ aU - eq
	goto cP
cQ:
	cF = 1
	m.StepsLeft = b - 1
	iY = Fn4221(m, bF, cF, cF)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == cF {
		goto cT
	}
	aq = iY
	goto cR
cS:
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cG&16384 != 0 {
		goto cU
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = bG
	et = cG
	eu = 1
cV:
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = eu
	if aU < 0 {
		goto cW
	}
cX:
	ev = aq
	goto p
cU:
	es = cG&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aq))) = es
	et = es
	eu = bG
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(aq))) = et & -8193
	goto cX
aq:
	m.StepsLeft = b - 1
	jd = Fn4283(m, ac, y)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		k = c
		l = cI
		n = y
		o = C
		p = d
		q = f
		r = A
		s = ac
		t = g
		u = h
		v = e
		w = 5
		goto a
	}
	aV = jd
	goto ar
as:
	jg = base.B2i32(aV == 3)
	if aV == 3 {
		aY = jg
		ae = aV
		as = ac
		goto d
	}
	ex = y
	goto at
av:
	m.StepsLeft = b - 1
	ji = Fn11084(m, ar)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		k = c
		l = ar
		n = y
		o = aW
		p = d
		q = f
		r = A
		s = ac
		t = g
		u = h
		v = e
		w = 6
		goto a
	}
	goto aw
ax:
	ey = base.B2i32(aW == 1)
	if aW == 1 {
		aY = ar
		ae = ey
		as = ac
		goto d
	}
	bH = ey
	goto ay
az:
	m.StepsLeft = b - 1
	jm = Fn4300(m, ar, 3)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		k = c
		l = ar
		n = y
		o = bH
		p = d
		q = f
		r = A
		s = ac
		t = g
		u = h
		v = e
		w = 7
		goto a
	}
	aX = jm
	goto aA
aB:
	m.StepsLeft = b - 1
	jp = Fn4283(m, ac, aX)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		k = c
		l = aX
		n = y
		o = bH
		p = d
		q = f
		r = A
		s = ac
		t = g
		u = h
		v = e
		w = 8
		goto a
	}
	bI = jp
	goto aC
aD:
	cJ = aY
	goto aE
aF:
	if cJ == 0 {
		goto cY
	}
	cK = A
cZ:
	if g != 0 {
		ez = y
		goto q
	}
	jv = *(*int32)(unsafe.Add(a, uint32(y)))
	if int32(uint32(jv)>>13)&1 != 0 {
		ez = 2147483647
		goto q
	}
	cR = f
	cS = ae
	cT = cK
	cU = as
	goto aV
cY:
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(uint32(ju)>>13)&1 != 0 {
		cN = ae
		cO = A
		cP = as
		cQ = 0
		goto aR
	}
	cK = -2147483647
	goto cZ
q:
	eA = 1
	eB = ez >> (uint(eA) % 32)
	eC = cK >> (uint(eA) % 32)
	aZ = eB
	bJ = base.B2i32(eB < eC)
	bK = eC
	goto aG
aH:
	if bJ != 0 {
		eI = aZ
		eJ = ae
		goto aO
	}
	cL = 1
	eD = aZ<<(uint(cL)%32) | cL
	eE = aZ + cL
	goto aI
aK:
	m.StepsLeft = b - 1
	jy = Fn11084(m, a0)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		k = c
		l = a0
		n = y
		o = bL
		p = d
		q = f
		r = bJ
		s = bK
		t = g
		u = h
		v = e
		w = 9
		goto a
	}
	goto aL
aM:
	eF = a0 - 2
	cM = bL - 1
	if bK < cM {
		a0 = eF
		bL = cM
		goto aJ
	}
	eG = eF
	eH = cM
	goto aN
aP:
	eK = eI
	goto aQ
aS:
	eL = jC
	goto aT
aW:
	jE = *(*int32)(unsafe.Add(a, uint32(y)))
	if int32(uint32(jE)>>13)&1 == 0 {
		a2 = cR
		af = y
		D = cS
		E = cT
		F = cU
		goto a0
	}
	goto aX
aY:
	cZ = 0
	jG = m.G1
	if jG == 2 {
		goto c0
	}
	a1 = -1073741825
	eM = cZ
	eN = cZ
c1:
	jO = m.G1
	if jO == 2 {
		goto c2
	}
	eO = cZ
c3:
	jV = m.G1
	if jV == 0 {
		goto c4
	}
	bM = eM
	bN = eN
c5:
	jX = m.G1
	eQ = 0
	if base.B2i32(jX == eQ)|base.B2i32(eO == eQ) != 0 {
		goto c6
	}
	at = bM
c7:
	j0 = m.G1
	if j0 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kb = m.G1
	if kb == 1 {
		k = c
		l = cV
		n = y
		o = cW
		p = d
		q = f
		r = cX
		s = cY
		t = g
		u = h
		v = e
		w = 10
		goto a
	}
	eV = eU
	goto aZ
c0:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 12
	jK = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(c0)))
	jM = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	a1 = jL
	eM = jM
	eN = jN
	goto c1
c9:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a1
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = bN
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 12
	eU = 0
	goto r
c2:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	eO = jU
	goto c3
c4:
	eP = a1 >> 31
	jW = *(*int32)(unsafe.Add(a, _consts[100]))
	bM = jW
	bN = eP ^ a1 - eP
	goto c5
c6:
	c1 = 1
	m.StepsLeft = b - 1
	jY = Fn4221(m, bM, c1, c1)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == c1 {
		goto c9
	}
	at = jY
	goto c7
c8:
	c2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c2&16384 != 0 {
		goto da
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = bN
	eS = c2
	eT = 1
db:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = eT
	if a1 < 0 {
		goto dc
	}
dd:
	eU = at
	goto r
da:
	eR = c2&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(at))) = eR
	eS = eR
	eT = bN
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(at))) = eS & -8193
	goto dd
a1:
	if a2 != 0 {
		fe = c
		ff = a2
		de = af
		fg = j
		fh = D
		fi = d
		fj = f
		fk = E
		fl = F
		fm = g
		fn = h
		fo = e
		goto br
	}
	if e != 0 {
		G = c
		O = a2
		P = af
		Q = D
		R = d
		S = f
		T = E
		U = F
		V = g
		W = e
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = int32(uint32(kd)>>13) & 1
	if c4 != 0 {
		G = c
		O = c4
		P = af
		Q = D
		R = d
		S = f
		T = E
		U = F
		V = g
		W = e
		goto b
	}
	c5 = c4
	goto a2
a3:
	m.StepsLeft = b - 1
	kf = Fn4283(m, d, af)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		k = c
		l = c5
		n = af
		o = D
		p = d
		q = f
		r = E
		s = F
		t = g
		u = h
		v = e
		w = 11
		goto a
	}
	bO = kf
	goto a4
a6:
	m.StepsLeft = b - 1
	kj = Fn11084(m, au)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		k = c
		l = a3
		n = au
		o = D
		p = d
		q = f
		r = E
		s = F
		t = g
		u = h
		v = e
		w = 12
		goto a
	}
	goto a7
a8:
	eW = base.B2i32(a3 == 1)
	if a3 == 1 {
		G = c
		O = eW
		P = au
		Q = D
		R = d
		S = f
		T = E
		U = F
		V = g
		W = e
		goto b
	}
	bP = eW
	goto a9
ba:
	m.StepsLeft = b - 1
	kn = Fn4300(m, au, 3)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		k = c
		l = bP
		n = au
		o = D
		p = d
		q = f
		r = E
		s = F
		t = g
		u = h
		v = e
		w = 13
		goto a
	}
	aD = kn
	goto bb
bc:
	m.StepsLeft = b - 1
	kq = Fn4283(m, d, aD)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		k = c
		l = bP
		n = aD
		o = D
		p = d
		q = f
		r = E
		s = F
		t = g
		u = h
		v = e
		w = 14
		goto a
	}
	a4 = kq
	goto bd
be:
	c6 = 0
	kv = m.G1
	if kv == 2 {
		goto de
	}
	bQ = c6
	c7 = c6
df:
	kC = m.G1
	kD = m.G1
	if kD == 2 {
		goto dg
	}
	eY = c6
dh:
	if base.B2i32(kC == 0)|base.B2i32(eY == 0) != 0 {
		goto di
	}
	e0 = bQ
dj:
	kM = m.G1
	if kM == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kW = m.G1
	if kW == 1 {
		k = c
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = am
		t = an
		u = h
		v = e
		w = 15
		goto a
	}
	e3 = e2
	goto bf
de:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 8
	kz = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(eX)))
	kB = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	bQ = kA
	c7 = kB
	goto df
dl:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = eZ
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bQ
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = c7
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 8
	e2 = 0
	goto s
dg:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	eY = kJ
	goto dh
di:
	eZ = 0
	m.StepsLeft = b - 1
	kK = Fn10987(m, bQ, c7, eZ)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dl
	}
	e0 = kK
	goto dj
dk:
	e2 = e0
	goto s
bg:
	m.G0 = h + 16
	m.StepsLeft = b
	return G
bi:
	kZ = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = kZ
	goto bj
bk:
	e5 = 2
	b0 = 0
	k1 = m.G1
	if k1 == e5 {
		goto dm
	}
	av = e5
	e6 = b0
	e7 = b0
	e8 = b0
dn:
	la = m.G1
	if la == 2 {
		goto do
	}
	e9 = b0
dp:
	lh = m.G1
	if lh == 0 {
		goto dq
	}
	da = av
	b2 = e6
	db = e7
	dc = e8
dr:
	ll = m.G1
	fb = 0
	if base.B2i32(ll == fb)|base.B2i32(e9 == fb) != 0 {
		goto ds
	}
	b3 = b2
dt:
	lo = m.G1
	if lo == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lA = m.G1
	if lA == 1 {
		k = c8
		l = a5
		n = bR
		o = bT
		p = bU
		q = bV
		r = bW
		s = bX
		t = bY
		u = aE
		v = bZ
		w = 16
		goto a
	}
	b5 = fd
	goto bl
dm:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 16
	k5 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	k7 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	av = k6
	e6 = k7
	e7 = k9
	e8 = k8
	goto dn
dv:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = da
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = db
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 16
	fd = 0
	goto t
do:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	e9 = lg
	goto dp
dq:
	li = m.G0
	c9 = li - 16
	m.G0 = c9
	if av == 0 {
		goto u
	}
	if av&3 != 0 {
		goto u
	}
	a6 = av + 4
g:
	lj = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	lk = Fn7625(m, lj)
	a = m.M
	b = m.StepsLeft
	da = 0
	b2 = lk
	db = c9 + 15
	dc = c9
	goto dr
u:
	switch av {
	case 0:
		a6 = 28510708
		goto g
	default:
	case 2:
		goto dw
	case 6:
		goto dx
	}
	if av&1 != 0 {
		goto dy
	}
	fa = 28512220
dz:
	a6 = fa
	goto g
dx:
	a6 = 28510704
	goto g
dw:
	a6 = 28510700
	goto g
dy:
	fa = 28510636
	goto dz
ds:
	m.StepsLeft = b - 1
	lm = Fn10610(m, b2, db, 4957)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		goto dv
	}
	b3 = lm
	goto dt
du:
	if b3 == 2 {
		dd = da
		goto v
	}
	fc = b3 + 16
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+1)))
	if lp&32 == 0 {
		dd = fc
		goto v
	}
	lq = *(*int32)(unsafe.Add(a, uint32(fc)))
	dd = lq
v:
	m.G0 = dc + 16
	fd = dd
	goto t
bm:
	*(*int32)(unsafe.Add(a, uint32(aE))) = b5
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5083(m, a5, 25203222, aE)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		k = b5
		l = a5
		n = bR
		o = bT
		p = bU
		q = bV
		r = bW
		s = bX
		t = bY
		u = aE
		v = bZ
		w = 17
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	lG = m.G1
	if lG == 2 {
		goto dA
	}
	fp = de
dB:
	lN = m.G1
	if lN == 2 {
		goto dC
	}
	df = 0
dD:
	a7 = fp
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = m.G1
	fq = 0
	if base.B2i32(lU == fq)|base.B2i32(df == fq) != 0 {
		goto dF
	}
dG:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(df == 1) != 0 {
		goto dH
	}
	fs = a7
dI:
	l1 = m.G1
	if l1 == 0 {
		a7 = fs
		goto dE
	}
dJ:
	mc = m.G1
	if mc == 1 {
		k = fe
		l = ff
		n = de
		o = fh
		p = fi
		q = fj
		r = fk
		s = fl
		t = fm
		u = fn
		v = fo
		w = 18
		goto a
	}
	goto bt
dA:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	fp = lM
	goto dB
w:
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ft
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	fu = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + fu
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = a7
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + fu
	goto dJ
dC:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	df = lT
	goto dD
dF:
	m.StepsLeft = b - 1
	lV = Fn11084(m, a7)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		ft = 0
		goto w
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	lY = Fn4300(m, a7, 3)
	a = m.M
	b = m.StepsLeft
	fr = 1
	lZ = m.G1
	if lZ == fr {
		ft = fr
		goto w
	}
	fs = lY
	goto dI
bu:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ds, dt, du, dv, dw, c, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, ao, h, w, x, aL, cf, bx, cg, by, ch, ci, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, ap, aq, ar, as, at, dX, dY, dZ, d0, d1 int32
	var d2, d3, p, d4, d5, cj, ck, bJ, j, q, d6, d7, aM, f, d8, cl int32
	var X, Y, Z, aa, ab, cm, cn, r, aN, co, aO, bK, au, d9, ea, eb int32
	var aP, aQ, g, ec, cp, ed, ee, av, ef, cq, eg, aR, aS, eh, ei, cr int32
	var ej, ek, cs, el, ct, cu, aw, em, cv, en, cw, aT, bL, bM, n, eo int32
	var cx, y, cy, aU, ax, aV, ep, cz, eq, cA, er, es, et, aW, ac, ad int32
	var eu, ev, ew, aX, ex, ey, cB, aY, cC, ay, az, aA, ez, bN, aZ, a0 int32
	var a1, a2, eA, a3, cD, cE, cF, k, bO, bP, bQ, l, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, eB, cG, cH, cI, ae, cJ, cK, af, ag, ah int32
	var cL, b1, aB, aC, a4, cM, aD, a5, aE, s, aF, aG, a6, aH, aI, eC int32
	var a7, i, eD, eE, eF, a8, a9, eG, eH, eI, cN, cO, cP, o, eJ, cQ int32
	var eK, ba, bb, eL, eM, cR, eN, eO, eP, cS, cT, aJ, eQ, cU, b2, b3 int32
	var b4, z, eR, cV, ai, aj, cW, cX, t, bc, b5, cY, b6, bd, be, eS int32
	var eT, cZ, c0, b7, bf, u, eU, bg, b8, v, eV, c1, c2, c3, ak, c4 int32
	var aK, c5, c6, eW, eX, c7, eY, bh, bi, bj, al, eZ, e0, e1, c8, e2 int32
	var e3, e4, e5, bk, am, an, e6, e7, e8, c9, e9, fa, da, bl, db, dc int32
	var b9, ca, fb, fc, dd, de, df, dg, bm, cb, cc, fd, fe, ff, cd, bn int32
	var bo, fg, fh, fi, fj, fk, bp, bq, br, bs, bt, bu, fl, bv, fm, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, fn, ce, fo, bw, fp, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, fq, fr, fs, ft, fu, fv, d, fw, fx, fy int32
	_ = fh
	e = 0
	ds = m.G1
	if ds == 2 {
		goto g
	}
	ao = l0
	h = l1
	w = l2
	x = l3
	aL = l4
	cf = e
	bx = e
	cg = e
	by = e
	ch = e
	ci = e
	bz = e
	bA = e
	bB = e
	bC = e
	bD = e
	bE = e
	bF = e
	bG = e
	bH = e
	bI = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
h:
	dX = m.G1
	if dX == 2 {
		goto i
	}
	p = e
j:
	d4 = m.G1
	if d4 == 0 {
		goto k
	}
	bJ = cf
	j = ch
	q = ci
l:
	d6 = m.G1
	if d6 == 0 {
		goto m
	}
	aM = bJ
	f = cg
n:
	d8 = m.G1
	if d8 == 0 {
		goto o
	}
	cl = by
	X = bB
	Y = bD
	Z = bF
	aa = bG
	ab = bI
p:
	cm = aM
	cn = bx
	r = cl
	aN = bz
	co = bA
	aO = bC
	bK = bE
	au = bH
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto r
	}
	aP = cm
	aQ = cn
	g = co
s:
	ec = m.G1
	cp = 0
	if base.B2i32(ec == cp)|base.B2i32(p == cp) != 0 {
		goto t
	}
	av = bK
u:
	ef = m.G1
	if ef == 0 {
		goto v
	}
	aR = aP
	aS = aQ
w:
	eh = m.G1
	if eh|aS == 0 {
		goto x
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
	ct = aR
z:
	cu = aS
	aw = ct
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	aT = aw
	bL = cu
	bM = aN
	n = aO
C:
	eo = m.G1
	if eo == 0 {
		goto D
	}
	cx = aT
E:
	y = cx
	cy = bL
	aU = bM
	ax = av
	aV = au
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto G
	}
	aW = cy
	ac = aU
	ad = aV
H:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(p == 2) != 0 {
		goto I
	}
	aX = aW
J:
	ex = m.G1
	if ex == 0 {
		goto K
	}
	ay = aX
	az = ac
	aA = ad
b:
	ez = m.G1
	if ez == 0 {
		goto L
	}
	bN = y
	aZ = ay
	a0 = az
	a1 = ax
	a2 = aA
d:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	cE = bN
	cF = r
N:
	k = h
	bO = cE
	bP = aZ
	bQ = cF
	l = q
	bR = a0
	bS = g
	bT = X
	bU = n
	bV = Y
	bW = a1
	bX = Z
	bY = aa
	bZ = a2
	b0 = ab
e:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	cI = bO
	ae = bP
	cJ = bV
	cK = bX
	af = ap
	ag = aq
	ah = ar
P:
	cL = w
	b1 = cI
	aB = bQ
	aC = bR
	a4 = bS
	cM = bT
	aD = bU
	a5 = cJ
	aE = bW
	s = cK
	aF = bY
	aG = bZ
	a6 = b0
	aH = as
	aI = at
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto R
	}
	a7 = cL
	i = cM
S:
	eD = m.G1
	if eD == 0 {
		goto T
	}
	a8 = a7
	a9 = b1
U:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(p == 3) != 0 {
		goto V
	}
	cN = a5
W:
	cO = a8
	cP = a9
	o = cN
X:
	eJ = m.G1
	if eJ == 0 {
		goto Y
	}
	ba = cO
	bb = cP
Z:
	eL = m.G1
	if eL|ba == 0 {
		goto aa
	}
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(p == 4) != 0 {
		goto ab
	}
	cS = bb
ac:
	cT = ba
	aJ = cS
ad:
	eQ = m.G1
	if eQ == 0 {
		goto ae
	}
	b3 = cT
	b4 = a4
	z = a6
af:
	eR = m.G1
	if eR == 0 {
		goto ag
	}
	cV = aB
	ai = b4
	aj = aH
ah:
	cW = b3
	cX = aJ
	t = cV
	bc = aC
	b5 = aD
	cY = aE
	b6 = aF
	bd = aG
	be = aI
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	b7 = cW
	bf = cX
	u = cY
ak:
	eU = m.G1
	if eU == 0 {
		goto al
	}
	bg = b7
	b8 = b5
	v = b6
am:
	eV = m.G1
	if eV == 0 {
		goto an
	}
	c1 = bf
	c2 = b8
ao:
	c3 = bg
	ak = c1
	c4 = bc
	aK = c2
	c5 = bd
	c6 = be
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto aq
	}
	bh = c3
	bi = c4
	bj = c5
	al = c6
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(p == 5) != 0 {
		goto as
	}
	c8 = bi
at:
	e2 = m.G1
	if e2 == 0 {
		goto au
	}
	bk = bh
	am = c8
	an = bj
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(p == 6) != 0 {
		goto aw
	}
	c9 = bk
ax:
	e9 = m.G1
	if e9 == 0 {
		goto ay
	}
	dc = c9
	b9 = ak
	ca = aK
az:
	fb = m.G1
	if fb == 0 {
		goto aA
	}
	dd = dc
aB:
	de = dd
	df = b9
	dg = am
	bm = ca
	cb = an
	cc = al
aC:
	fd = m.G1
	if fd == 0 {
		goto aD
	}
	cd = de
	bn = df
	bo = dg
aE:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(p == 7) != 0 {
		goto aF
	}
aG:
	fj = m.G1
	if fj == 0 {
		goto aH
	}
aI:
	bp = bn
	bq = bo
	br = bm
	bs = v
	bt = cb
	bu = cc
f:
	fl = m.G1
	if fl == 0 {
		goto aJ
	}
	dh = t
aK:
	di = bp
	dj = dh
	dk = bq
	dl = ai
	dm = br
	dn = u
	do = bs
	dp = bt
	dq = aj
	dr = bu
aL:
	fn = m.G1
	if fn == 0 {
		goto aM
	}
aN:
	bw = l
c:
	fp = m.G1
	if fp == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 104
	dw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = dx
	h = dW
	w = dy
	x = dz
	aL = dA
	cf = dB
	bx = dD
	cg = dC
	by = dE
	ch = dF
	ci = dG
	bz = dH
	bA = dI
	bB = dJ
	bC = dK
	bD = dL
	bE = dM
	bF = dN
	bG = dO
	bH = dP
	bI = dQ
	ap = dR
	aq = dS
	ar = dT
	as = dU
	at = dV
	goto h
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = W
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = V
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 104
	m.StepsLeft = b
	return 0
i:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	p = d3
	goto j
k:
	d5 = m.G0
	cj = d5 - 304
	m.G0 = cj
	ck = h - ao
	bJ = base.B2i32(uint32(ck) <= 255)
	j = cj
	q = ck
	goto l
m:
	if bJ != 0 {
		d7 = *(*int32)(unsafe.Add(a, uint32(w+60)))
		aM = base.B2i32(aL == 0)
		f = d7
		goto n
	}
	bw = -6
	goto c
o:
	if aM != 0 {
		k = h
		bO = aM
		bP = bx
		bQ = by
		l = q
		bR = bz
		bS = bA
		bT = bB
		bU = bC
		bV = bD
		bW = bE
		bX = bF
		bY = bG
		bZ = bH
		b0 = bI
		goto e
	}
	if q != 0 {
		cl = 0
		X = w + 72
		Y = f + 12
		Z = f + 40
		aa = f + 28
		ab = f + 8
		goto p
	}
	base.MemoryFill(m, x, int32(1), int32(256))
	bw = 0
	goto c
r:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = eb
	aQ = ea
	g = ao + r
	goto s
t:
	m.StepsLeft = b - 1
	ed = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aQ, g, h, j, f)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		A = h
		B = w
		C = aP
		D = aQ
		E = r
		F = q
		G = aN
		H = g
		I = X
		J = aO
		K = Y
		L = bK
		N = Z
		O = aa
		P = au
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = 0
		goto a
	}
	av = ed
	goto u
v:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	aR = cq
	aS = base.B2i32(cq != eg)
	goto w
x:
	ei = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto aP
	}
	cr = 0
aQ:
	cu = ei
	aw = cr
	goto A
aP:
	cr = aR
	goto aQ
y:
	m.StepsLeft = b - 1
	ek = Fn8958(m, g, h, f)
	a = m.M
	b = m.StepsLeft
	cs = 1
	el = m.G1
	if el == cs {
		A = h
		B = w
		C = aR
		D = aS
		E = r
		F = q
		G = aN
		H = g
		I = X
		J = aO
		K = Y
		L = av
		N = Z
		O = aa
		P = au
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = cs
		goto a
	}
	ct = ek
	goto z
B:
	cv = h - g
	en = base.B2i32(uint32(h) < uint32(aw+g))
	if uint32(h) < uint32(aw+g) {
		goto aR
	}
	cw = aw
aS:
	aT = base.B2i32(av <= 0)
	bL = en
	bM = cv
	n = cw
	goto C
aR:
	cw = cv
	goto aS
D:
	if aT != 0 {
		bN = aT
		aZ = bL
		a0 = bM
		a1 = av
		a2 = au
		goto d
	}
	cx = j
	goto E
G:
	cz = *(*int32)(unsafe.Add(a, uint32(y+4)))
	eq = base.B2i32(cz != 1)
	if cz != 1 {
		ay = eq
		az = aU
		aA = aV
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	er = base.B2i32(n != cA)
	if n != cA {
		ay = er
		az = aU
		aA = aV
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(y+8)))
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	aW = et
	ac = j + 272
	ad = es
	goto H
I:
	m.StepsLeft = b - 1
	ev = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		A = h
		B = w
		C = y
		D = aW
		E = r
		F = q
		G = ac
		H = g
		I = X
		J = n
		K = Y
		L = ax
		N = Z
		O = aa
		P = ad
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = 2
		goto a
	}
	aX = ev
	goto J
K:
	ey = base.B2i32(aX != n)
	if aX != n {
		ay = ey
		az = ac
		aA = ad
		goto b
	}
	cB = y + 20
	aY = ax - 1
	cC = base.B2i32(aY == 0)
	if aY == 0 {
		bN = cB
		aZ = cC
		a0 = ac
		a1 = aY
		a2 = ad
		goto d
	}
	y = cB
	cy = cC
	aU = ac
	ax = aY
	aV = ad
	goto F
L:
	k = g
	bO = y
	bP = ay
	bQ = r
	l = r
	bR = az
	bS = g
	bT = X
	bU = n
	bV = Y
	bW = ax
	bX = Z
	bY = aa
	bZ = aA
	b0 = ab
	goto e
M:
	a3 = r + n
	cD = base.B2i32(uint32(a3) < uint32(q))
	if uint32(a3) < uint32(q) {
		cm = cD
		cn = aZ
		r = a3
		aN = a0
		co = g
		aO = n
		bK = a1
		au = a2
		goto q
	}
	cE = cD
	cF = a3
	goto N
O:
	cG = l + 1
	base.MemoryFill(m, x, cG, int32(256))
	if l != 0 {
		cH = 0
		cI = cG
		ae = j + 28
		cJ = cH
		cK = cH
		af = f + 12
		ag = f + 8
		ah = w + 72
		goto P
	}
	bw = 0
	goto c
R:
	a7 = base.B2i32(aL == 0)
	i = ao + s
	goto S
T:
	if a7 != 0 {
		cO = a7
		cP = b1
		o = a5
		goto X
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	eF = *(*int32)(unsafe.Add(a, uint32(f+40)))
	a8 = eF
	a9 = eE
	goto U
V:
	m.StepsLeft = b - 1
	eH = m.T0[a8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a9, i, k, j, f)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		A = k
		B = a8
		C = a9
		D = ae
		E = aB
		F = l
		G = aC
		H = a4
		I = i
		J = aD
		K = a5
		L = aE
		N = s
		O = aF
		P = aG
		Q = a6
		R = af
		S = ag
		T = ah
		U = aH
		V = aI
		W = 3
		goto a
	}
	cN = eH
	goto W
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	ba = base.B2i32(cQ != eK)
	bb = cQ
	goto Z
aa:
	eM = base.B2i32(uint32(i) < uint32(k))
	if uint32(i) < uint32(k) {
		goto aT
	}
	cR = 0
aU:
	cT = eM
	aJ = cR
	goto ad
aT:
	cR = bb
	goto aU
ab:
	m.StepsLeft = b - 1
	eO = Fn8958(m, i, k, f)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		A = k
		B = ba
		C = bb
		D = ae
		E = aB
		F = l
		G = aC
		H = a4
		I = i
		J = aD
		K = o
		L = aE
		N = s
		O = aF
		P = aG
		Q = a6
		R = af
		S = ag
		T = ah
		U = aH
		V = aI
		W = 4
		goto a
	}
	cS = eO
	goto ac
ae:
	cU = k - i
	if uint32(k) < uint32(aJ+i) {
		goto aV
	}
	b2 = aJ
aW:
	b3 = base.B2i32(b2 <= 0)
	b4 = cU
	z = b2
	goto af
aV:
	b2 = cU
	goto aW
ag:
	if b3 != 0 {
		di = aJ
		dj = aB
		dk = aC
		dl = b4
		dm = aD
		dn = aE
		do = aF
		dp = aG
		dq = aH
		dr = aI
		goto aL
	}
	cV = 0
	ai = o & -2
	aj = o & 1
	goto ah
aj:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(t+i))))
	cZ = x + eT
	c0 = l - (t + s)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(c0)
	b7 = base.B2i32(o <= 0)
	bf = cZ
	u = c0
	goto ak
al:
	if b7 != 0 {
		bp = bf
		bq = bc
		br = b5
		bs = b6
		bt = bd
		bu = be
		goto f
	}
	bg = base.B2i32(o == 1)
	b8 = 0
	v = t + (j + 272)
	goto am
an:
	if bg != 0 {
		de = bg
		df = bf
		dg = bc
		bm = b8
		cb = bd
		cc = be
		goto aC
	}
	c1 = ae
	c2 = 0
	goto ao
aq:
	eX = *(*int32)(unsafe.Add(a, uint32(ak-20)))
	c7 = f + 28
	eY = *(*int32)(unsafe.Add(a, uint32(c7)))
	bh = c7
	bi = eY
	bj = j + 272
	al = eX
	goto ar
as:
	m.StepsLeft = b - 1
	e0 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, al, bj, f)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		A = k
		B = bh
		C = ak
		D = ae
		E = t
		F = l
		G = bi
		H = ai
		I = i
		J = aK
		K = o
		L = u
		N = s
		O = v
		P = bj
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = al
		W = 5
		goto a
	}
	c8 = e0
	goto at
au:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(e3+x))) = uint8(u)
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = e5
	am = j + 272
	an = e4
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, an, am, f)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		A = k
		B = bk
		C = ak
		D = ae
		E = t
		F = l
		G = am
		H = ai
		I = i
		J = aK
		K = o
		L = u
		N = s
		O = v
		P = an
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = al
		W = 6
		goto a
	}
	c9 = e7
	goto ax
ay:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(x+fa))) = uint8(u)
	da = ak + 40
	bl = aK + 2
	db = base.B2i32(bl != ai)
	if bl != ai {
		c3 = db
		ak = da
		c4 = am
		aK = bl
		c5 = an
		c6 = al
		goto ap
	}
	dc = db
	b9 = da
	ca = bl
	goto az
aA:
	fc = base.B2i32(aj == 0)
	if aj == 0 {
		bp = b9
		bq = am
		br = ca
		bs = v
		bt = an
		bu = al
		goto f
	}
	dd = fc
	goto aB
aD:
	fe = *(*int32)(unsafe.Add(a, uint32(j+bm*20+8)))
	ff = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cd = ff
	bn = j + 272
	bo = fe
	goto aE
aF:
	m.StepsLeft = b - 1
	fh = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn, f)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		A = k
		B = cd
		C = bn
		D = ae
		E = t
		F = l
		G = bo
		H = ai
		I = i
		J = bm
		K = o
		L = u
		N = s
		O = v
		P = cb
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = cc
		W = 7
		goto a
	}
	goto aG
aH:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(x+fk))) = uint8(u)
	goto aI
aJ:
	bv = t + 1
	fm = base.B2i32(bv < z)
	if bv < z {
		cW = fm
		cX = bp
		t = bv
		bc = bq
		b5 = br
		cY = u
		b6 = bs
		bd = bt
		be = bu
		goto ai
	}
	dh = bv
	goto aK
aM:
	ce = s + z
	fo = base.B2i32(uint32(ce) < uint32(l))
	if uint32(ce) < uint32(l) {
		cL = fo
		b1 = di
		aB = dj
		aC = dk
		a4 = dl
		cM = i
		aD = dm
		a5 = o
		aE = dn
		s = ce
		aF = do
		aG = dp
		a6 = z
		aH = dq
		aI = dr
		goto Q
	}
	goto aN
aO:
	m.G0 = j + 304
	m.StepsLeft = b
	return bw
}
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, cR, cS, cT, cU, cV, h, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, i, d, g, bl, bm, bn, s, n, o, t, u, c7, c8, c9 int32
	var da, db, dc, dd, v, de, df, bo, bp, dg, j, k, b, dh, Q, bq int32
	var br, aE, aF, di, dj, Z, aa, dk, bs, dl, dm, ab, dn, ac, aG, L int32
	var bt, bu, ad, ae, aH, bv, bw, bx, by, bz, do, bA, bB, bC, aI, aJ int32
	var R, bD, bE, dp, dq, af, ag, dr, ds, bF, dt, ah, du, ai, dv, aK int32
	var aL, bG, bH, bI, dw, N, bJ, bK, aM, aN, dx, dy, bL, dz, S, aj int32
	var dA, bM, bN, dB, dC, ak, al, T, dD, dE, dF, aO, dG, dH, bO, aP int32
	var bP, bQ, dI, dJ, bR, bS, bT, aQ, dK, bU, aR, bV, bW, bX, bY, dL int32
	var bZ, dM, dN, b0, aS, b1, b2, b3, b4, dO, b5, dP, dQ, w, x, b6 int32
	var b7, aT, b8, dR, b9, ca, dS, aU, aV, am, dT, cb, cc, aW, cd, ce int32
	var cf, cg, an, ao, ch, U, ci, ap, dU, cj, dV, dW, aq, ar, dX, dY int32
	var dZ, as, d0, ck, d1, cl, at, cm, cn, co, cp, cq, d2, cr, d3, cs int32
	var ct, cu, V, aX, cv, cw, cx, cy, d4, cz, d5, aY, cA, cB, d6, cC int32
	var W, au, cD, aZ, a0, a1, a2, a3, a4, d7, d8, X, d9, ea, av, eb int32
	var ec, ed, a5, ee, cE, cF, ef, O, aw, cG, a6, a7, a8, a9, ba, bb int32
	var eg, eh, ei, ax, ej, ek, el, ay, em, bc, az, cH, en, cI, cJ, p int32
	var y, Y, cK, cL, q, bd, be, bf, bg, bh, eo, cM, aA, aB, ep, bi int32
	var eq, cN, er, aC, P, es, et, eu, aD, ev, ew, cO, ex, bj, cP, ey int32
	var ez, bk, eA, eB, eC, cQ, e, f, eD, z, A, B, C, D, E, F int32
	var G, H, I, J, K, eE, eF, eG, eH, eI, eJ, l, eK, eL, eM int32
	r = 0
	cR = m.G1
	if cR == 2 {
		goto c
	}
	i = l0
	d = l1
	g = l2
	bl = r
	bm = r
	bn = r
	s = r
	n = r
	o = r
	t = r
	u = r
d:
	c7 = m.G1
	if c7 == 2 {
		goto e
	}
	v = r
f:
	de = m.G1
	if de == 0 {
		goto g
	}
	j = bl
	k = bm
	b = bn
h:
	dh = m.G1
	if dh == 0 {
		goto i
	}
j:
	Q = i
	bq = j
	br = k
	aE = n
	aF = o
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	di = m.G1
	if di == 0 {
		goto l
	}
	Z = bq
	aa = br
m:
	dk = m.G1
	bs = 0
	if base.B2i32(dk == bs)|base.B2i32(v == bs) != 0 {
		goto n
	}
	ab = Z
o:
	dn = m.G1
	if dn == 0 {
		goto p
	}
	bv = Q
	bw = ab
	bx = aa
	by = aE
	bz = aF
q:
	do = m.G1
	if do == 0 {
		goto r
	}
	bA = bv
	bB = bw
	bC = bx
	aI = by
	aJ = bz
s:
	R = bA
	bD = bB
	bE = bC
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dp = m.G1
	if dp == 0 {
		goto u
	}
	af = bD
	ag = bE
v:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
	ah = af
x:
	du = m.G1
	if du == 0 {
		goto y
	}
	bG = R
	bH = ah
	bI = ag
z:
	dw = m.G1
	if dw == 0 {
		goto A
	}
	N = bG
	bJ = bH
	bK = bI
	aM = aI
	aN = aJ
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	S = bJ
	aj = bK
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	ak = N
	al = g
	T = aj
F:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(v == 2) != 0 {
		goto G
	}
	aO = ak
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	aP = aO
	bP = al
	bQ = T
J:
	dI = m.G1
	if dI != 0 {
		goto K
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	bR = dJ - S
L:
	bS = bP
	bT = bQ
	aQ = bR
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	bU = aQ
	aR = bS
	bV = S
	bW = bT
	bX = aM
	bY = aN
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	b0 = bU
	aS = aR
	b1 = bV
	b2 = bW
	b3 = bX
	b4 = bY
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
	w = b0
	x = aS
	b6 = b1
	b7 = b2
	aT = b3
	b8 = b4
S:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	aU = b6
	aV = b7
	am = b8
U:
	dT = m.G1
	if dT == 0 {
		goto V
	}
	ce = aU
	cf = aV
	cg = aT
	an = t
	ao = u
W:
	ch = ce
	U = cf
	ci = s
	ap = cg
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dU = m.G1
	if dU == 0 {
		goto Y
	}
	aq = ch
	ar = ci
Z:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(v == 3) != 0 {
		goto aa
	}
	as = aq
ab:
	d0 = m.G1
	if d0|as == 0 {
		goto ac
	}
	co = U
	cp = ar
	cq = ap
ad:
	d2 = m.G1
	if d2 == 0 {
		goto ae
	}
	cs = w
	ct = co
af:
	cu = cs
	V = as
	aX = ct
	cv = cp
	cw = cq
	cx = an
	cy = ao
ag:
	d4 = m.G1
	if d4 == 0 {
		goto ah
	}
	W = cu
	au = x
	cD = V
	aZ = aX
	a0 = cv
	a1 = cw
	a2 = am
	a3 = cx
	a4 = cy
ai:
	d7 = m.G1
	if d7 == 0 {
		goto aj
	}
	X = cD
ak:
	d9 = m.G1
	if d9 == 0 {
		goto al
	}
	av = W
am:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(v == 4) != 0 {
		goto an
	}
	a5 = X
ao:
	ee = m.G1
	if ee == 0 {
		e = a5
		f = b
		goto a
	}
	cE = av
	cF = a5
ap:
	ef = m.G1
	if ef == 0 {
		goto aq
	}
	O = cE
	aw = au
	cG = cF
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
ar:
	eg = m.G1
	if eg == 0 {
		goto as
	}
	ax = cG
at:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(v == 5) != 0 {
		goto au
	}
	ay = ax
av:
	em = m.G1
	if em == 0 {
		goto aw
	}
	p = O
	y = d
	Y = aw
	cK = ay
	cL = a6
	q = b
	bd = a7
	be = a8
	bf = a9
	bg = ba
	bh = bb
ax:
	eo = m.G1
	if eo == 0 {
		goto ay
	}
	aA = cK
	aB = cL
az:
	ep = m.G1
	if ep == 0 {
		goto aA
	}
	aC = aA
	P = aB
aB:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(v == 6) != 0 {
		goto aC
	}
	aD = aC
aD:
	ev = m.G1
	if ev == 0 {
		goto aE
	}
	bj = aD
	cP = P
aF:
	ey = m.G1
	if ey == 0 {
		goto aG
	}
	bk = p
aH:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(v == 7) != 0 {
		goto aI
	}
	cQ = bj
aJ:
	e = cQ
	f = q
a:
	eD = m.G1
	if eD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 44
	cV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = cW
	d = c6
	g = cX
	bl = cY
	bm = cZ
	bn = c0
	s = c1
	n = c2
	o = c3
	t = c4
	u = c5
	goto d
b:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = K
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = J
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 44
	m.StepsLeft = c
	return 0
e:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	v = dd
	goto f
g:
	df = m.G0
	bo = df - 16
	m.G0 = bo
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	j = bp
	k = dg
	b = bo
	goto h
i:
	switch k {
	case 0:
		N = i
		bJ = j
		bK = k
		aM = n
		aN = o
		goto B
	case 1, 3:
		b0 = i
		aS = g
		b1 = j
		b2 = k
		b3 = n
		b4 = o
		goto Q
	case 2:
		bU = i
		aR = g
		bV = j
		bW = k
		bX = n
		bY = o
		goto O
	case 4:
		w = i
		x = g
		b6 = j
		b7 = k
		aT = n
		b8 = o
		goto S
	case 5:
		O = i
		aw = g
		cG = j
		a6 = k
		a7 = s
		a8 = n
		a9 = o
		ba = t
		bb = u
		goto ar
	case 6:
		p = i
		y = d
		Y = g
		cK = j
		cL = k
		q = b
		bd = s
		be = n
		bf = o
		bg = t
		bh = u
		goto ax
	default:
		e = j
		f = b
		goto a
	case 8:
	case 9:
		bA = i
		bB = j
		bC = k
		aI = n
		aJ = o
		goto s
	case 10:
		W = i
		au = g
		cD = j
		aZ = k
		a0 = s
		a1 = n
		a2 = o
		a3 = t
		a4 = u
		goto ai
	}
	goto j
l:
	dj = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	Z = dj
	aa = b + 12
	goto m
n:
	m.StepsLeft = c - 1
	dl = Fn8954(m, Z, aa, g)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		z = Q
		A = d
		B = g
		C = Z
		D = aa
		E = b
		F = s
		G = aE
		H = aF
		I = t
		J = u
		K = 0
		goto b
	}
	ab = dl
	goto o
p:
	if ab != 0 {
		e = ab
		f = b
		goto a
	}
	ac = -1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG == ac {
		goto aL
	}
	bt = aG + L
aM:
	bu = base.B2i32(L == -1)
	if L == -1 {
		goto aN
	}
	ad = bt
aO:
	if uint32(aG^-1) < uint32(L) {
		goto aP
	}
	ae = ad
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	aH = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if aH != 0 {
		Q = aH
		bq = ae
		br = L
		aE = ad
		aF = bu
		goto k
	}
	bv = aH
	bw = ae
	bx = L
	by = ad
	bz = bu
	goto q
aL:
	bt = ac
	goto aM
aN:
	ad = ac
	goto aO
aP:
	ae = ac
	goto aQ
r:
	e = 0
	f = b
	goto a
u:
	dq = *(*int32)(unsafe.Add(a, uint32(R+4)))
	af = dq
	ag = b + 12
	goto v
w:
	m.StepsLeft = c - 1
	ds = Fn8954(m, af, ag, g)
	a = m.M
	c = m.StepsLeft
	bF = 1
	dt = m.G1
	if dt == bF {
		z = R
		A = d
		B = g
		C = af
		D = ag
		E = b
		F = s
		G = aI
		H = aJ
		I = t
		J = u
		K = bF
		goto b
	}
	ah = ds
	goto x
y:
	if ah != 0 {
		e = ah
		f = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = base.B2i32(uint32(ai) <= uint32(dv))
	if aK == 0 {
		goto aR
	}
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aL != 0 {
		R = aL
		bD = ai
		bE = aK
		goto t
	}
	bG = aL
	bH = ai
	bI = aK
	goto z
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	goto aS
A:
	e = 0
	f = b
	goto a
C:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(N+12))))
	bL = 4
	dz = *(*int32)(unsafe.Add(a, uint32(N+bL)))
	S = dz
	aj = base.B2i32(dy&bL == 0)
	goto D
E:
	if aj != 0 {
		aP = N
		bP = g
		bQ = aj
		goto J
	}
	bM = 8
	bN = g + bM
	dB = *(*int32)(unsafe.Add(a, uint32(bN)))
	dC = *(*int32)(unsafe.Add(a, uint32(N+bM)))
	ak = dC
	al = bN
	T = dB
	goto F
G:
	m.StepsLeft = c - 1
	dE = Fn8965(m, T, S, ak)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		z = ak
		A = d
		B = al
		C = S
		D = T
		E = b
		F = s
		G = aM
		H = aN
		I = t
		J = u
		K = 2
		goto b
	}
	aO = dE
	goto H
I:
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	bO = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	bS = bO
	bT = T
	aQ = bO * aO
	goto M
K:
	bR = aP
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	e = 0
	f = b
	goto a
P:
	bZ = 8
	dM = *(*int32)(unsafe.Add(a, uint32(aR+bZ)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+bZ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	e = 0
	f = b
	goto a
R:
	b5 = 8
	dP = *(*int32)(unsafe.Add(a, uint32(aS+b5)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+b5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	e = 0
	f = b
	goto a
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if b9&128 == 0 {
		ca = w + 8
		dS = *(*int32)(unsafe.Add(a, uint32(ca)))
		aU = base.B2i32(0 < dS)
		aV = b9
		am = ca
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	e = 0
	f = b
	goto a
V:
	if aU == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x+104)))
	if cb != 0 {
		goto aU
	}
	cc = x + 72
aV:
	aW = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if aW != 0 {
		goto aW
	}
	cd = w + 12
aX:
	ce = aW
	cf = cd
	cg = 0
	an = cc
	ao = x + 60
	goto W
aT:
	cu = w
	V = 0
	aX = aV
	cv = s
	cw = aT
	cx = t
	cy = u
	goto ag
aU:
	cc = cb
	goto aV
aW:
	cd = aW
	goto aX
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if !(dV < cj) {
		dW = *(*int32)(unsafe.Add(a, uint32(an+cj<<2)))
		aq = dW
		ar = b + 12
		goto Z
	}
	e = -208
	f = b
	goto a
aa:
	m.StepsLeft = c - 1
	dY = Fn8954(m, aq, ar, x)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		z = w
		A = d
		B = x
		C = aq
		D = U
		E = b
		F = ar
		G = ap
		H = am
		I = an
		J = ao
		K = 3
		goto b
	}
	as = dY
	goto ab
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(d1) < uint32(ck) {
		goto aY
	}
aZ:
	cl = U + 4
	at = ap + 1
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	cn = base.B2i32(at < cm)
	if at < cm {
		ch = as
		U = cl
		ci = cn
		ap = at
		goto X
	}
	co = cl
	cp = cn
	cq = at
	goto ad
aY:
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	goto aZ
ae:
	cr = w + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = cr
	ct = d3
	goto af
ah:
	if aX&32768 == 0 {
		e = V
		f = b
		goto a
	}
	cz = 8
	d5 = *(*int32)(unsafe.Add(a, uint32(x+cz)))
	aY = *(*int32)(unsafe.Add(a, uint32(d5+cz)))
	if aY == 0 {
		goto a0
	}
	cA = -1
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	d6 = base.I32_div_u_s(cA, aY)
	if uint32(d6) <= uint32(cB) {
		goto a1
	}
	cC = cB * aY
a2:
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	e = V
	f = b
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	e = V
	f = b
	goto a
a1:
	cC = cA
	goto a2
aj:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(W+4))))
	X = d8 & 128
	goto ak
al:
	if X != 0 {
		cE = W
		cF = X
		goto ap
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W+20)))
	av = ea
	goto am
an:
	m.StepsLeft = c - 1
	ec = Fn8954(m, av, d, au)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		z = av
		A = d
		B = au
		C = X
		D = aZ
		E = b
		F = a0
		G = a1
		H = a2
		I = a3
		J = a4
		K = 4
		goto b
	}
	a5 = ec
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	e = 0
	f = b
	goto a
as:
	eh = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if eh != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(O+8)))
		ax = ei
		goto at
	}
	e = 0
	f = b
	goto a
au:
	m.StepsLeft = c - 1
	ek = Fn8954(m, ax, d, aw)
	a = m.M
	c = m.StepsLeft
	el = m.G1
	if el == 1 {
		z = O
		A = d
		B = aw
		C = ax
		D = a6
		E = b
		F = a7
		G = a8
		H = a9
		I = ba
		J = bb
		K = 5
		goto b
	}
	ay = ek
	goto av
aw:
	if ay != 0 {
		e = ay
		f = b
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc == 0 {
		goto a3
	}
	az = *(*int32)(unsafe.Add(a, uint32(O+16)))
	switch az + 1 {
	case 0:
		goto a4
	case 1:
		cJ = az
		goto a5
	default:
	}
	cH = -1
	en = base.I32_div_u_s(cH, az)
	if uint32(en) <= uint32(bc) {
		goto a6
	}
	cI = az * bc
a7:
	cJ = cI
a5:
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	e = 0
	f = b
	goto a
a3:
	e = 0
	f = b
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	e = 0
	f = b
	goto a
a6:
	cI = cH
	goto a7
ay:
	cM = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if base.I32_popcnt(cM) == 1 {
		aA = 0
		aB = base.I32_ctz(cM)
		goto az
	}
	e = 0
	f = q
	goto a
aA:
	switch aB {
	case 0:
	case 1, 2, 3:
		bj = aA
		cP = aB
		goto aF
	default:
		e = aA
		f = q
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bi&2 != 0 {
		goto a8
	}
	if bi&8 != 0 {
		goto a9
	}
	cN = p + 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = bi | 8
	er = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aC = er
	P = cN
	goto aB
a8:
	eq = *(*int32)(unsafe.Add(a, uint32(p+32)))
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	e = 0
	f = q
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(y))) = -1
	e = 0
	f = q
	goto a
aC:
	m.StepsLeft = c - 1
	et = Fn8954(m, aC, y, Y)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		z = p
		A = y
		B = Y
		C = aC
		D = P
		E = q
		F = bd
		G = be
		H = bf
		I = bg
		J = bh
		K = 6
		goto b
	}
	aD = et
	goto aD
aE:
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	cO = ew & -9
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	if aD != 0 {
		e = aD
		f = q
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cO | 2
	*(*int32)(unsafe.Add(a, uint32(p+32))) = ex
	e = 0
	f = q
	goto a
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(p+24)))
	bk = ez
	goto aH
aI:
	m.StepsLeft = c - 1
	eB = Fn8954(m, bk, y, Y)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		z = bk
		A = y
		B = Y
		C = bj
		D = cP
		E = q
		F = bd
		G = be
		H = bf
		I = bg
		J = bh
		K = 7
		goto b
	}
	cQ = eB
	goto aJ
aK:
	m.G0 = f + 16
	m.StepsLeft = c
	return e
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fv, fw, fx, fy, fz, d, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, i, b6, f, g, j, au, bc, av, aw int32
	var ax, c1, ay, az, aA, aB, aC, fQ, fR, fS, fT, fU, fV, fW, s, fX int32
	var fY, b7, c, fZ, f0, bd, c2, c3, c4, t, y, z, c5, c6, u, c7 int32
	var be, b8, c8, c9, f1, b9, da, db, dc, A, bf, bg, v, w, f2, dd int32
	var bh, k, f3, de, l, df, dg, dh, f4, di, f5, dj, f6, aD, bi, bj int32
	var f7, dk, f8, f9, dl, dm, dn, do, ga, ca, dp, gb, gc, dq, gd, cb int32
	var dr, cc, ge, ds, ad, gf, gg, gh, gi, gj, B, gk, gl, gm, gn, gp int32
	var gq, gr, n, bk, aE, dt, du, dv, dw, gs, gt, gu, gv, gw, gx, gy int32
	var cd, gz, gA, ce, gB, gC, gD, cf, aF, cg, ch, gE, dx, gF, gG, gH int32
	var gI, gJ, ci, cj, ck, gK, dy, gL, gM, dz, dA, dB, dC, gN, gO, gP int32
	var gQ, gR, gS, C, gT, gU, gV, gW, ae, gX, bl, gY, aG, gZ, bm, dD int32
	var dE, dF, dG, dH, dI, aH, aI, aJ, g0, dJ, g1, aK, g2, cl, g3, g4 int32
	var aL, g5, cm, cn, bn, bo, bp, g6, dK, co, g7, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, g8, dW, dX, dY, af, D, ag, E, dZ, ah int32
	var cp, cq, d0, cr, d1, g9, d2, d3, ha, bq, F, G, hb, hc, d4, d5 int32
	var ai, o, d6, cs, ct, hd, he, d7, hf, d8, hg, aM, br, bs, hh, d9 int32
	var hi, hj, ea, eb, ec, ed, hk, cu, ee, hl, hm, ef, hn, cv, eg, cw int32
	var ho, aj, hp, hq, hr, hs, ht, H, hu, hv, hw, hx, hy, hz, hA, p int32
	var bt, aN, eh, ei, ej, ek, hB, hC, hD, hE, hF, hG, hH, cx, hI, hJ int32
	var cy, hK, hL, hM, cz, aO, cA, cB, hN, el, hO, hP, hQ, hR, hS, cC int32
	var cD, cE, hT, em, hU, hV, en, eo, ep, eq, hW, hX, hY, hZ, h0, h1 int32
	var I, h2, h3, h4, h5, ak, h6, cF, cG, bu, er, es, et, eu, ev, ew int32
	var ex, ey, bv, bw, bx, h7, h8, ez, eA, by, eB, bz, bA, x, bB, aP int32
	var aQ, aR, aS, aT, aU, aV, h9, eC, eD, eE, eF, bC, eG, al, bD, eH int32
	var cH, ia, ib, ic, aW, aX, id, eI, ie, ig, aY, ih, eJ, cI, eK, eL int32
	var ii, am, an, q, aZ, cJ, bE, bF, a0, a1, bG, bH, a2, bI, a3, ij int32
	var eM, eN, bJ, a4, bK, ao, eO, eP, eQ, ik, eR, il, eS, im, a5, J int32
	var a6, in, io, ip, eT, eU, eV, eW, iq, cK, ir, is, it, bL, cL, iu int32
	var ap, iv, iw, ix, iy, iz, K, iA, iB, iC, iD, iE, iF, iG, r, bM int32
	var a7, eX, eY, eZ, e0, iH, iI, iJ, iK, iL, iM, iN, cM, iO, iP, cN int32
	var iQ, iR, iS, cO, a8, cP, cQ, iT, e1, iU, iV, iW, iX, iY, cR, cS int32
	var cT, iZ, e2, i0, i1, e3, e4, e5, e6, i2, i3, i4, i5, i6, i7, L int32
	var i8, i9, ja, jb, aq, jc, jd, cU, bN, e7, e8, e9, fa, ar, cV, bO int32
	var a9, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, je, bZ, jf, fb, b0 int32
	var as, ba, fc, fd, b1, jg, fe, b2, bb, jh, b3, ji, ff, jj, jk, b4 int32
	var jl, fg, cW, cX, jm, jn, fh, fi, fj, cY, fk, fl, fm, fn, b5, fo int32
	var fp, fq, fr, jo, fs, cZ, c0, jp, ft, jq, jr, fu, at, js, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, jt, ju int32
	var jv, jw, jx, jy, e, jz, jA, jB int32
	h = 0
	fv = m.G1
	if fv == 2 {
		goto s
	}
	i = l0
	b6 = l1
	f = l2
	g = l3
	j = l4
	au = h
	bc = h
	av = h
	aw = h
	ax = h
	c1 = h
	ay = h
	az = h
	aA = h
	aB = h
	aC = h
t:
	fQ = m.G1
	if fQ == 2 {
		goto u
	}
	s = h
v:
	fX = m.G1
	if fX == 0 {
		goto w
	}
	b7 = b6
	c = c1
x:
	fZ = m.G1
	if fZ == 0 {
		goto y
	}
	c3 = b7
	c4 = bc
	t = aw
	y = az
	z = aC
z:
	c5 = c3
	c6 = au
	u = c4
	c7 = av
	be = ax
	b8 = ay
	c8 = aA
	c9 = aB
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto B
	}
	A = c5
	bf = c6
	bg = c7
	v = c8
	w = c9
C:
	f2 = m.G1
	if f2 == 0 {
		goto D
	}
	bh = bg
	k = b8
E:
	f3 = m.G1
	if bh != 0 {
		goto F
	}
	de = 1
G:
	if de != 0 {
		goto H
	}
	dI = A
	aH = bf
	aI = bh
	aJ = be
I:
	g0 = m.G1
	if g0 == 0 {
		goto J
	}
	aK = dI
K:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
	aL = aH
M:
	g5 = m.G1
	if g5 == 0 {
		goto N
	}
	cm = aK
	cn = aL
	bn = aI
	bo = aJ
	bp = k
g:
	g6 = m.G1
	if g6 == 0 {
		goto O
	}
	dL = cm
	dM = cn
	dN = u
	dO = bn
	dP = t
	dQ = bo
	dR = bp
	dS = y
	dT = v
	dU = w
	dV = z
P:
	g8 = m.G1
	if g8 == 0 {
		goto Q
	}
	dX = dL
	dY = dN
	af = dS
	D = dT
	ag = dV
R:
	E = dX
	dZ = dM
	ah = dY
	cp = dO
	cq = dP
	d0 = dQ
	cr = dR
	d1 = dU
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = m.G1
	if g9 == 0 {
		goto T
	}
	bq = dZ
	F = d0
	G = d1
U:
	hb = m.G1
	if hb == 0 {
		goto V
	}
	d5 = bq
	ai = cr
W:
	o = E
	d6 = d5
	cs = cp
	ct = cq
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = m.G1
	if hd == 0 {
		goto Y
	}
	aM = d6
	br = cs
	bs = ct
Z:
	hh = m.G1
	if hh == 0 {
		goto aa
	}
	cw = bs
ab:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(s == 2) != 0 {
		goto ac
	}
ad:
	ak = cw
b:
	h6 = m.G1
	if h6 == 0 {
		goto ae
	}
	et = o
	eu = aM
	ev = br
	ew = ak
af:
	ex = et
	ey = eu
	bv = ev
	bw = ew
	bx = ai
ag:
	h7 = m.G1
	if h7 == 0 {
		goto ah
	}
	bz = ex
	bA = ey
	x = ah
	bB = bv
	aP = bw
	aQ = F
	aR = bx
	aS = af
	aT = D
	aU = G
	aV = ag
f:
	h9 = m.G1
	if h9 == 0 {
		goto ai
	}
	eD = i
	eE = bz
	eF = g
	bC = bB
aj:
	eG = eD
	al = eE
	bD = eF
	eH = j
	cH = bA
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia == 0 {
		goto al
	}
	aW = eG
	aX = eH
am:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(s == 3) != 0 {
		goto an
	}
	aY = cH
ao:
	ih = m.G1
	if ih == 0 {
		goto ap
	}
	eK = al
	eL = bD
aq:
	ii = m.G1
	if ii == 0 {
		goto ar
	}
	am = aW
	an = eK
	q = eL
	aZ = aX
	cJ = aY
	bE = x
	bF = bC
	a0 = aP
	a1 = aQ
	bG = aR
	bH = aS
	a2 = aT
	bI = aU
	a3 = aV
h:
	ij = m.G1
	if ij == 0 {
		goto as
	}
	eN = cJ
	bJ = bG
	a4 = bH
	bK = bI
at:
	ao = an
	eO = eN
	eP = bE
	eQ = bF
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = m.G1
	if ik == 0 {
		goto av
	}
	a5 = eO
	J = eP
	a6 = eQ
aw:
	in = m.G1
	if in == 0 {
		goto ax
	}
	cL = J
ay:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(s == 4) != 0 {
		goto az
	}
aA:
	aq = cL
c:
	jc = m.G1
	if jc == 0 {
		goto aB
	}
	e8 = ao
	e9 = a5
	fa = aq
aC:
	ar = am
	cV = e8
	bO = q
	a9 = aZ
	bP = e9
	bQ = fa
	bR = a6
	bS = a0
	bT = a1
	bU = bJ
	bV = a4
	bW = a2
	bX = bK
	bY = a3
i:
	je = m.G1
	if je != 0 {
		goto aD
	}
	bZ = base.B2i32(c <= 0)
aE:
	jf = m.G1
	if jf == 0 {
		goto aF
	}
	fb = bZ
	b0 = bR
aG:
	as = fb
	ba = bO
	fc = a9
	fd = bP
	b1 = c
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = m.G1
	if jg == 0 {
		goto aI
	}
	b2 = fc
	bb = fd
aJ:
	jh = m.G1
	if jh == 0 {
		goto aK
	}
	b3 = b2
aL:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(s == 5) != 0 {
		goto aM
	}
	b4 = bb
aN:
	jl = m.G1
	if b4 != 0 {
		goto aO
	}
	fg = 1
aP:
	if fg == 0 {
		at = b4
		goto d
	}
	cW = b3
	cX = b4
aQ:
	jm = m.G1
	if jm == 0 {
		goto aR
	}
	fk = as
	fl = ba
	fm = b1
aS:
	fn = fk
	b5 = fl
	fo = cW
	fp = cX
	fq = b0
	fr = fm
aT:
	jo = m.G1
	if jo == 0 {
		goto aU
	}
	cZ = ar
	c0 = fp
aV:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(s == 6) != 0 {
		goto aW
	}
	fu = c0
aX:
	at = fu
d:
	js = m.G1
	if js == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + -64
	fz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fN = *(*int32)(unsafe.Add(a, uint32(d)+56))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+60))
	fP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = fA
	b6 = fP
	f = fB
	g = fC
	j = fD
	au = fE
	bc = fF
	av = fG
	aw = fH
	ax = fI
	c1 = fJ
	ay = fK
	az = fL
	aA = fM
	aB = fN
	aC = fO
	goto t
a:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ac
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ab
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - -64
	m.StepsLeft = b
	return 0
u:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	s = fW
	goto v
w:
	fY = *(*int32)(unsafe.Add(a, uint32(j)))
	b7 = base.B2i32(b6 == 0)
	c = fY
	goto x
y:
	if b7 == 0 {
		goto aZ
	}
	bd = 0
	c2 = base.B2i32(c <= bd)
	if c <= bd {
		bz = c2
		bA = au
		x = bd
		bB = av
		aP = aw
		aQ = ax
		aR = ay
		aS = az
		aT = aA
		aU = aB
		aV = aC
		goto f
	}
	c3 = c2
	c4 = bd
	t = f + 116
	y = i + 8
	z = f + 12
	goto z
aZ:
	f0 = base.B2i32(0 < c)
	if 0 < c {
		dL = f0
		dM = au
		dN = bc
		dO = av
		dP = aw
		dQ = ax
		dR = ay
		dS = az
		dT = aA
		dU = aB
		dV = aC
		goto P
	}
	am = i
	an = 0
	q = g
	aZ = j
	cJ = au
	bE = bc
	bF = av
	a0 = aw
	a1 = ax
	bG = ay
	bH = az
	a2 = aA
	bI = aB
	a3 = aC
	goto h
B:
	b9 = j + u<<3
	da = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	db = b9 + 8
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	A = da
	bf = dc
	bg = base.B2i32(uint32(dc) < uint32(da))
	v = b9
	w = db
	goto C
D:
	if bg != 0 {
		cm = A
		cn = bf
		bn = bg
		bo = be
		bp = b8
		goto g
	}
	if uint32(g) < uint32(A) {
		goto a0
	}
	dd = g
a1:
	bh = base.B2i32(uint32(g) <= uint32(A))
	k = dd
	goto E
a0:
	dd = A
	goto a1
F:
	de = f3
	goto G
H:
	l = A
	df = bf
	dg = bh
	dh = be
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = m.G1
	if f4 == 0 {
		goto a3
	}
	aD = df
	bi = dg
	bj = dh
a4:
	f7 = m.G1
	if f7 == 0 {
		goto a5
	}
	cc = bj
a6:
	ge = m.G1
	ds = 0
	if base.B2i32(ge == ds)|base.B2i32(s == ds) != 0 {
		goto a7
	}
a8:
	ae = cc
e:
	gX = m.G1
	if gX == 0 {
		goto a9
	}
	dE = l
	dF = aD
	dG = bi
	dH = ae
ba:
	dI = dE
	aH = dF
	aI = dG
	aJ = dH
	goto I
a3:
	di = int32(1) << (uint(l&7) % 32)
	f5 = base.I32_div_s(l, int32(8))
	dj = y + f5
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	aD = dj
	bi = di
	bj = base.B2i32(di&f6 == 0)
	goto a4
a5:
	if bj != 0 {
		ae = bj
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, _consts[118]))
	f8 = base.B2i32(dk == 4308)
	if dk == 4308 {
		ae = f8
		goto e
	}
	f9 = m.G0
	dl = *(*int32)(unsafe.Add(a, _consts[107]))
	if dl != 0 {
		ca = dl
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(f9-16)+12)) = dm
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	if do == dn {
		ca = dn
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(do+12)))
	ca = ga
j:
	dp = *(*int32)(unsafe.Add(a, uint32(ca+312)))
	gb = base.B2i32(dp&-3 == 0)
	if dp&-3 == 0 {
		ae = gb
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(z)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(gc+11))))
	gd = base.B2i32(dq&4 == 0)
	if dq&4 == 0 {
		ae = gd
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if cb&67108864 != 0 {
		ae = cb
		goto e
	}
	dr = cb | 67108864
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	cc = dr
	goto a6
a7:
	ad = 0
	gf = m.G1
	if gf == 2 {
		goto bb
	}
	n = f
	bk = 25274755
	aE = ad
	dt = ad
	du = ad
	dv = ad
	dw = ad
bc:
	gs = m.G1
	if gs == 2 {
		goto bd
	}
	cd = ad
be:
	gz = m.G1
	if gz == 0 {
		goto bf
	}
	cf = dt
	aF = du
	cg = dv
	ch = dw
bg:
	gE = m.G1
	dx = 0
	if base.B2i32(gE == dx)|base.B2i32(cd == dx) != 0 {
		goto bh
	}
bi:
	gG = m.G1
	if gG == 0 {
		goto bj
	}
	ci = n
	cj = bk
	ck = aE
bk:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(cd == 1) != 0 {
		goto bl
	}
bm:
	gM = m.G1
	if gM == 0 {
		goto bn
	}
k:
	gW = m.G1
	if gW == 1 {
		N = i
		O = l
		P = g
		Q = j
		R = aD
		S = u
		T = bi
		U = t
		V = cc
		W = c
		X = k
		Y = y
		Z = v
		aa = w
		ab = z
		ac = 0
		goto a
	}
	goto a8
bb:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 28
	gj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(B)))
	gl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(B)+24))
	n = gk
	bk = gl
	aE = gm
	dt = gr
	du = gn
	dv = gp
	dw = gq
	goto bc
l:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = dC
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dz
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = cf
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 28
	goto k
bd:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cd = gy
	goto be
bf:
	gA = m.G0
	ce = gA - 272
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+268)) = aE
	gB = *(*int32)(unsafe.Add(a, uint32(n+32)))
	gC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	gD = *(*int32)(unsafe.Add(a, uint32(n+36)))
	cf = gD
	aF = ce
	cg = gC
	ch = gB
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn8998(m, aF, 256, cg, ch, cf, bk, aE)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		dz = n
		dA = bk
		dB = aE
		dC = 0
		goto l
	}
	goto bi
bj:
	gH = *(*int32)(unsafe.Add(a, uint32(n+128)))
	gI = *(*int32)(unsafe.Add(a, uint32(n+120)))
	gJ = *(*int32)(unsafe.Add(a, uint32(n+124)))
	ci = gJ
	cj = gH
	ck = gI
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn8763(m, cj, ck, ci, aF)
	a = m.M
	b = m.StepsLeft
	dy = 1
	gL = m.G1
	if gL == dy {
		dz = ci
		dA = cj
		dB = ck
		dC = dy
		goto l
	}
	goto bm
bn:
	m.G0 = aF + 272
	goto k
a9:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	gY = bi | bl
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(gY)
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	gZ = base.B2i32(uint32(aG) <= uint32(l))
	if uint32(aG) <= uint32(l) {
		cm = l
		cn = aG
		bn = gZ
		bo = bl
		bp = k
		goto g
	}
	bm = l + 1
	dD = base.B2i32(k != bm)
	if k != bm {
		l = bm
		df = aG
		dg = dD
		dh = bl
		goto a2
	}
	dE = bm
	dF = aG
	dG = dD
	dH = bl
	goto ba
J:
	dJ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g1 = base.B2i32(uint32(k) <= uint32(dJ))
	if uint32(k) <= uint32(dJ) {
		bz = g1
		bA = aH
		x = u
		bB = aI
		aP = t
		aQ = aJ
		aR = k
		aS = y
		aT = v
		aU = w
		aV = z
		goto f
	}
	aK = i + 40
	goto K
L:
	cl = 1
	m.StepsLeft = b - 1
	g3 = Fn9073(m, aK, f, k, aH, cl)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == cl {
		N = i
		O = aK
		P = g
		Q = j
		R = aH
		S = u
		T = aI
		U = t
		V = aJ
		W = c
		X = k
		Y = y
		Z = v
		aa = w
		ab = z
		ac = cl
		goto a
	}
	aL = g3
	goto M
N:
	if aL != 0 {
		at = aL
		goto d
	}
	bz = aK
	bA = aL
	x = u + 1
	bB = aI
	aP = t
	aQ = aJ
	aR = k
	aS = y
	aT = v
	aU = w
	aV = z
	goto f
O:
	dK = 0
	co = u + 1
	g7 = base.B2i32(c == co)
	if c == co {
		at = dK
		goto d
	}
	c5 = g7
	c6 = dK
	u = co
	c7 = bn
	be = bo
	b8 = bp
	c8 = v
	c9 = w
	goto A
Q:
	dW = 0
	dX = dW
	dY = dW
	af = i + 8
	D = f + 116
	ag = f + 12
	goto R
T:
	d2 = ah<<3 + j
	d3 = d2 + 4
	ha = *(*int32)(unsafe.Add(a, uint32(d3)))
	bq = base.B2i32(uint32(ha) <= uint32(E))
	F = d2
	G = d3
	goto U
V:
	if bq != 0 {
		ex = E
		ey = bq
		bv = cp
		bw = cq
		bx = cr
		goto ag
	}
	hc = base.B2i32(uint32(g) < uint32(E))
	if uint32(g) < uint32(E) {
		goto bo
	}
	d4 = g
bp:
	d5 = hc
	ai = d4
	goto W
bo:
	d4 = E
	goto bp
Y:
	he = base.B2i32(o == ai)
	if o == ai {
		ar = i
		cV = o
		bO = g
		a9 = j
		bP = he
		bQ = ah
		bR = cs
		bS = ct
		bT = F
		bU = ai
		bV = af
		bW = D
		bX = G
		bY = ag
		goto i
	}
	d7 = int32(1) << (uint(o&7) % 32)
	hf = base.I32_div_s(o, int32(8))
	d8 = af + hf
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	aM = d8
	br = d7
	bs = base.B2i32(d7&hg == 0)
	goto Z
aa:
	if bs != 0 {
		ak = bs
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[118]))
	hi = base.B2i32(d9 == 4308)
	if d9 == 4308 {
		ak = hi
		goto b
	}
	hj = m.G0
	ea = *(*int32)(unsafe.Add(a, _consts[107]))
	if ea != 0 {
		cu = ea
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(hj-16)+12)) = eb
	ec = 0
	ed = *(*int32)(unsafe.Add(a, uint32(eb+28)))
	if ed == ec {
		cu = ec
		goto m
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	cu = hk
m:
	ee = *(*int32)(unsafe.Add(a, uint32(cu+312)))
	hl = base.B2i32(ee&-3 == 0)
	if ee&-3 == 0 {
		ak = hl
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ag)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(hm+11))))
	hn = base.B2i32(ef&4 == 0)
	if ef&4 == 0 {
		ak = hn
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if cv&67108864 != 0 {
		ak = cv
		goto b
	}
	eg = cv | 67108864
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	cw = eg
	goto ab
ac:
	aj = 0
	hp = m.G1
	if hp == 2 {
		goto bq
	}
	p = f
	bt = 25274755
	aN = aj
	eh = aj
	ei = aj
	ej = aj
	ek = aj
br:
	hB = m.G1
	if hB == 2 {
		goto bs
	}
	cx = aj
bt:
	hI = m.G1
	if hI == 0 {
		goto bu
	}
	cz = eh
	aO = ei
	cA = ej
	cB = ek
bv:
	hN = m.G1
	el = 0
	if base.B2i32(hN == el)|base.B2i32(cx == el) != 0 {
		goto bw
	}
bx:
	hP = m.G1
	if hP == 0 {
		goto by
	}
	cC = p
	cD = bt
	cE = aN
bz:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(cx == 1) != 0 {
		goto bA
	}
bB:
	hV = m.G1
	if hV == 0 {
		goto bC
	}
n:
	h5 = m.G1
	if h5 == 1 {
		N = i
		O = o
		P = g
		Q = j
		R = aM
		S = ah
		T = br
		U = cw
		V = F
		W = c
		X = ai
		Y = af
		Z = D
		aa = G
		ab = ag
		ac = 2
		goto a
	}
	goto ad
bq:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 28
	ht = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(H)))
	hv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(H)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(H)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(H)+24))
	p = hu
	bt = hv
	aN = hw
	eh = hA
	ei = hx
	ej = hy
	ek = hz
	goto br
o:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = eq
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(I))) = en
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cz
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 28
	goto n
bs:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	cx = hH
	goto bt
bu:
	hJ = m.G0
	cy = hJ - 272
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+268)) = aN
	hK = *(*int32)(unsafe.Add(a, uint32(p+32)))
	hL = *(*int32)(unsafe.Add(a, uint32(p+8)))
	hM = *(*int32)(unsafe.Add(a, uint32(p+36)))
	cz = hM
	aO = cy
	cA = hL
	cB = hK
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn8998(m, aO, 256, cA, cB, cz, bt, aN)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		en = p
		eo = bt
		ep = aN
		eq = 0
		goto o
	}
	goto bx
by:
	hQ = *(*int32)(unsafe.Add(a, uint32(p+128)))
	hR = *(*int32)(unsafe.Add(a, uint32(p+120)))
	hS = *(*int32)(unsafe.Add(a, uint32(p+124)))
	cC = hS
	cD = hQ
	cE = hR
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn8763(m, cD, cE, cC, aO)
	a = m.M
	b = m.StepsLeft
	em = 1
	hU = m.G1
	if hU == em {
		en = cC
		eo = cD
		ep = cE
		eq = em
		goto o
	}
	goto bB
bC:
	m.G0 = aO + 272
	goto n
ae:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cG = br | cF
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cG)
	bu = o + 1
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	es = base.B2i32(uint32(bu) < uint32(er))
	if uint32(bu) < uint32(er) {
		o = bu
		d6 = es
		cs = cG
		ct = cF
		goto X
	}
	et = bu
	eu = es
	ev = cG
	ew = cF
	goto af
ah:
	h8 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ez = 1
	eA = h8 + ez
	by = ah + ez
	eB = base.B2i32(c == by)
	if c == by {
		am = i
		an = eA
		q = g
		aZ = j
		cJ = eB
		bE = by
		bF = bv
		a0 = bw
		a1 = F
		bG = bx
		bH = af
		a2 = D
		bI = G
		a3 = ag
		goto h
	}
	E = eA
	dZ = eB
	ah = by
	cp = bv
	cq = bw
	d0 = F
	cr = bx
	d1 = G
	goto S
ai:
	if !(c <= x) {
		eC = j + x<<3
		eD = eC
		eE = eC + 4
		eF = c - x
		bC = i + 40
		goto aj
	}
	m.StepsLeft = b
	return 0
al:
	ib = *(*int32)(unsafe.Add(a, uint32(al+4)))
	ic = *(*int32)(unsafe.Add(a, uint32(al)))
	aW = ic
	aX = ib
	goto am
an:
	eI = 1
	m.StepsLeft = b - 1
	ie = Fn9073(m, bC, f, aW, aX, eI)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == eI {
		N = aW
		O = al
		P = bD
		Q = aX
		R = cH
		S = x
		T = bC
		U = aP
		V = aQ
		W = c
		X = aR
		Y = aS
		Z = aT
		aa = aU
		ab = aV
		ac = 3
		goto a
	}
	aY = ie
	goto ao
ap:
	if aY != 0 {
		at = aY
		goto d
	}
	eJ = al + 8
	cI = bD - 1
	if cI != 0 {
		eG = aW
		al = eJ
		bD = cI
		eH = aX
		cH = aY
		goto ak
	}
	eK = eJ
	eL = cI
	goto aq
ar:
	m.StepsLeft = b
	return 0
as:
	eM = base.B2i32(uint32(q) <= uint32(an))
	if uint32(q) <= uint32(an) {
		ar = am
		cV = an
		bO = q
		a9 = aZ
		bP = eM
		bQ = bE
		bR = bF
		bS = a0
		bT = a1
		bU = bG
		bV = bH
		bW = a2
		bX = bI
		bY = a3
		goto i
	}
	eN = eM
	bJ = f + 12
	a4 = f + 116
	bK = am + 8
	goto at
av:
	eR = int32(1) << (uint(ao&7) % 32)
	il = base.I32_div_s(ao, int32(8))
	eS = bK + il
	im = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	a5 = eS
	J = base.B2i32(eR&im == 0)
	a6 = eR
	goto aw
ax:
	if J != 0 {
		aq = J
		goto c
	}
	io = *(*int32)(unsafe.Add(a, _consts[118]))
	if io == 4308 {
		aq = J
		goto c
	}
	ip = m.G0
	eT = *(*int32)(unsafe.Add(a, _consts[107]))
	if eT != 0 {
		cK = eT
		goto p
	}
	eU = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ip-16)+12)) = eU
	eV = 0
	eW = *(*int32)(unsafe.Add(a, uint32(eU+28)))
	if eW == eV {
		cK = eV
		goto p
	}
	iq = *(*int32)(unsafe.Add(a, uint32(eW+12)))
	cK = iq
p:
	ir = *(*int32)(unsafe.Add(a, uint32(cK+312)))
	if ir&-3 == 0 {
		aq = J
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(bJ)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(is+11))))
	if it&4 == 0 {
		aq = J
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if bL&67108864 != 0 {
		aq = bL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bL | 67108864
	cL = bL
	goto ay
az:
	ap = 0
	iv = m.G1
	if iv == 2 {
		goto bD
	}
	r = f
	bM = 25274755
	a7 = ap
	eX = ap
	eY = ap
	eZ = ap
	e0 = ap
bE:
	iH = m.G1
	if iH == 2 {
		goto bF
	}
	cM = ap
bG:
	iO = m.G1
	if iO == 0 {
		goto bH
	}
	cO = eX
	a8 = eY
	cP = eZ
	cQ = e0
bI:
	iT = m.G1
	e1 = 0
	if base.B2i32(iT == e1)|base.B2i32(cM == e1) != 0 {
		goto bJ
	}
bK:
	iV = m.G1
	if iV == 0 {
		goto bL
	}
	cR = r
	cS = bM
	cT = a7
bM:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(cM == 1) != 0 {
		goto bN
	}
bO:
	i1 = m.G1
	if i1 == 0 {
		goto bP
	}
q:
	jb = m.G1
	if jb == 1 {
		N = am
		O = ao
		P = q
		Q = aZ
		R = a5
		S = cL
		T = a6
		U = a0
		V = a1
		W = c
		X = bJ
		Y = a4
		Z = a2
		aa = bK
		ab = a3
		ac = 4
		goto a
	}
	goto aA
bD:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 28
	iz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(K)))
	iB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(K)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(K)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(K)+24))
	r = iA
	bM = iB
	a7 = iC
	eX = iG
	eY = iD
	eZ = iE
	e0 = iF
	goto bE
r:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = e6
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e3
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = cO
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 28
	goto q
bF:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	cM = iN
	goto bG
bH:
	iP = m.G0
	cN = iP - 272
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+268)) = a7
	iQ = *(*int32)(unsafe.Add(a, uint32(r+32)))
	iR = *(*int32)(unsafe.Add(a, uint32(r+8)))
	iS = *(*int32)(unsafe.Add(a, uint32(r+36)))
	cO = iS
	a8 = cN
	cP = iR
	cQ = iQ
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn8998(m, a8, 256, cP, cQ, cO, bM, a7)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		e3 = r
		e4 = bM
		e5 = a7
		e6 = 0
		goto r
	}
	goto bK
bL:
	iW = *(*int32)(unsafe.Add(a, uint32(r+128)))
	iX = *(*int32)(unsafe.Add(a, uint32(r+120)))
	iY = *(*int32)(unsafe.Add(a, uint32(r+124)))
	cR = iY
	cS = iW
	cT = iX
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn8763(m, cS, cT, cR, a8)
	a = m.M
	b = m.StepsLeft
	e2 = 1
	i0 = m.G1
	if i0 == e2 {
		e3 = cR
		e4 = cS
		e5 = cT
		e6 = e2
		goto r
	}
	goto bO
bP:
	m.G0 = a8 + 272
	goto q
aB:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cU = a6 | jd
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(cU)
	bN = ao + 1
	e7 = base.B2i32(q != bN)
	if q != bN {
		ao = bN
		eO = e7
		eP = cU
		eQ = a6
		goto au
	}
	e8 = bN
	e9 = e7
	fa = cU
	goto aC
aD:
	bZ = cV
	goto aE
aF:
	if bZ != 0 {
		fn = bZ
		b5 = bO
		fo = a9
		fp = bP
		fq = bR
		fr = c
		goto aT
	}
	fb = a9 + 4
	b0 = ar + 40
	goto aG
aI:
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	b2 = base.B2i32(uint32(fe) <= uint32(ba))
	bb = fe
	goto aJ
aK:
	if b2 != 0 {
		cW = b2
		cX = bb
		goto aQ
	}
	b3 = bb - 1
	goto aL
aM:
	ff = 1
	m.StepsLeft = b - 1
	jj = Fn9073(m, b0, f, ba, b3, ff)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == ff {
		N = ar
		O = as
		P = ba
		Q = b3
		R = bb
		S = bQ
		T = b0
		U = bS
		V = bT
		W = b1
		X = bU
		Y = bV
		Z = bW
		aa = bX
		ab = bY
		ac = 5
		goto a
	}
	b4 = jj
	goto aN
aO:
	fg = jl
	goto aP
aR:
	jn = *(*int32)(unsafe.Add(a, uint32(as+4)))
	fh = 1
	fi = jn + fh
	fj = as + 8
	cY = b1 - fh
	if cY != 0 {
		as = fj
		ba = fi
		fc = cW
		fd = cX
		b1 = cY
		goto aH
	}
	fk = fj
	fl = fi
	fm = cY
	goto aS
aU:
	fs = 0
	if 2147483646 < uint32(b5) {
		at = fs
		goto d
	}
	cZ = ar + 40
	c0 = fs
	goto aV
aW:
	ft = 1
	m.StepsLeft = b - 1
	jq = Fn9073(m, cZ, f, b5, 2147483647, ft)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == ft {
		N = cZ
		O = fn
		P = b5
		Q = fo
		R = c0
		S = bQ
		T = fq
		U = bS
		V = bT
		W = fr
		X = bU
		Y = bV
		Z = bW
		aa = bX
		ab = bY
		ac = 6
		goto a
	}
	fu = jq
	goto aX
aY:
	m.StepsLeft = b
	return at
}
func Fn10875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f8, f9, ga, gb, gc, q, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var g, w, d, cv, cw, cx, cy, cz, cA, gm, gn, gp, gq, gr, gs, gt int32
	var h, gu, gv, cB, c, R, a2, a3, S, T, gw, gx, U, J, gy, cC int32
	var gz, cD, a4, gA, gB, gC, gD, gE, cE, gF, gG, cF, cG, gH, gI, gJ int32
	var gK, gL, gM, gN, cH, gO, gP, cI, gQ, ag, ah, gR, gS, cJ, ai, gT int32
	var cK, gU, gV, cL, a5, gW, gX, gY, gZ, g0, g1, g2, cM, g3, g4, g5 int32
	var cN, g6, r, g7, g8, cO, cP, cQ, a6, a7, g9, ha, cR, hb, cS, a8 int32
	var aj, a9, hc, V, cT, ba, cU, hd, he, bb, bc, ak, cV, cW, cX, cY int32
	var cZ, bd, c0, c1, c2, be, c3, bf, c4, c5, hf, bg, c6, c7, hg, bh int32
	var e, K, x, hh, hi, al, hj, am, hk, W, hl, hm, hn, ho, hp, an int32
	var hq, hr, hs, ht, ao, c8, c9, da, hu, hv, hw, hx, hy, hz, hA, db int32
	var hB, hC, bi, dc, dd, de, df, dg, hD, ap, hE, dh, aq, di, ar, hF int32
	var dj, hG, dk, dl, dm, dn, do, hH, bj, bk, hI, dp, bl, hJ, hK, hL int32
	var hM, hN, hO, hP, hQ, as, hR, hS, hT, hU, hV, dq, hW, L, X, hX int32
	var dr, hY, bm, hZ, h0, h1, h2, h3, ds, h4, h5, dt, du, h6, h7, h8 int32
	var h9, ia, ib, ic, dv, id, ie, dw, ig, at, au, ih, ii, dx, av, ij int32
	var dy, ik, il, dz, bn, im, in, io, ip, iq, ir, is, dA, it, iu, iv int32
	var dB, iw, s, ix, iy, dC, dD, dE, bo, bp, iz, iA, iB, dF, aw, ax int32
	var B, iC, dG, iD, dH, dI, iE, iF, bq, br, ay, dJ, dK, dL, dM, dN int32
	var bs, dO, dP, dQ, bt, dR, bu, dS, dT, iG, az, bv, iH, dU, iI, dV int32
	var iJ, iK, dW, iL, Y, Z, iM, bw, iN, iO, iP, iQ, iR, aA, iS, iT int32
	var iU, iV, aB, y, bx, by, iW, iX, iY, iZ, i0, i1, i2, aC, i3, dX int32
	var dY, i4, i5, C, i6, dZ, i7, d0, i8, d1, D, bz, i9, ja, d2, jb int32
	var d3, jc, bA, jd, bB, d4, d5, d6, d7, d8, d9, ea, eb, bC, aD, ec int32
	var je, ed, jf, jg, ee, jh, ji, bD, bE, bF, bG, bH, jj, jk, jl, jm int32
	var jn, jo, aE, jp, jq, jr, ef, js, f, jt, bI, ju, jv, jw, jx, jy int32
	var aF, jz, jA, jB, jC, bJ, bK, eg, eh, jD, jE, jF, jG, jH, jI, jJ int32
	var ei, jK, jL, ej, bL, ek, jM, jN, el, bM, aa, jO, em, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, aG, jX, jY, jZ, j0, j1, bN, en, j2, j3, bO int32
	var bP, aH, eo, ep, eq, er, es, bQ, et, eu, ev, bR, ew, bS, ex, ey int32
	var j4, bT, ab, ez, j5, j6, ac, bU, aI, eA, eB, bV, eC, eD, bW, bX int32
	var bY, eE, eF, eG, bZ, b0, b1, eH, eI, eJ, j7, eK, j8, eL, j9, E int32
	var eM, eN, aJ, ka, eO, kb, kc, eP, kd, aK, eQ, eR, b2, eS, ke, eT int32
	var kf, aL, kg, eU, eV, kh, ad, N, aM, ki, eW, kj, b3, kk, kl, km int32
	var kn, ko, eX, kp, kq, eY, eZ, kr, ks, kt, ku, kv, kw, kx, e0, ky int32
	var kz, e1, kA, aN, aO, kB, kC, e2, aP, kD, e3, kE, kF, e4, b4, kG int32
	var kH, kI, kJ, kK, kL, kM, e5, kN, kO, kP, e6, kQ, t, kR, kS, e7 int32
	var e8, e9, b5, b6, kT, kU, kV, fa, F, aQ, G, kW, fb, b7, kX, kY int32
	var kZ, b8, O, aR, aS, k0, b9, fc, k1, k2, ca, cb, aT, fd, fe, ff int32
	var fg, fh, cc, fi, fj, fk, cd, fl, ce, fm, fn, k3, aU, fo, P, fp int32
	var k4, k5, ae, cf, aV, fq, fr, cg, fs, ft, ch, ci, cj, fu, fv, fw int32
	var ck, cl, cm, fx, fy, fz, k6, fA, k7, fB, k8, H, fC, fD, aW, k9 int32
	var fE, la, lb, fF, lc, af, fG, fH, cn, fI, ld, fJ, fK, fL, aX, aY int32
	var le, fM, fN, fO, fP, i, j, u, lf, fQ, fR, z, lg, fS, lh, li int32
	var co, lj, fT, lk, fU, cp, ll, fV, fW, lm, cq, fX, fY, fZ, f0, ln int32
	var cr, cs, ct, lo, Q, f1, lp, lq, lr, f2, f3, f4, aZ, I, ls, cu int32
	var f5, lt, lu, f6, a0, a1, lv, k, l, n, o, p, lw, lx, ly, lz int32
	var lA, lB, v, lC, lD, lE int32
	var f7 int64
	A = 0
	f8 = m.G1
	if f8 == 2 {
		goto L
	}
	g = l0
	w = l1
	d = l2
	cv = A
	cw = A
	cx = A
	cy = A
	cz = A
	cA = A
M:
	gm = m.G1
	if gm == 2 {
		goto N
	}
	h = A
O:
	gu = m.G1
	if gu == 0 {
		goto P
	}
	c = cz
	R = cA
Q:
	a2 = cv
	a3 = cw
	S = cx
	T = cy
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto R
	}
	U = a2
	J = a3
S:
	gy = m.G1
	if U != 0 {
		goto T
	}
	cC = 1
U:
	if cC == 0 {
		a8 = U
		aj = J
		a9 = S
		goto i
	}
	gz = m.G1
	cD = 0
	if base.B2i32(gz == cD)|base.B2i32(h == cD) != 0 {
		goto V
	}
	r = U
W:
	g7 = m.G1
	if g7 == 0 {
		goto X
	}
	a7 = S
Y:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(h == 1) != 0 {
		goto Z
	}
	cS = J
aa:
	a8 = r
	aj = cS
	a9 = a7
i:
	hc = m.G1
	if hc == 0 {
		goto ab
	}
	bh = a8
	e = aj
	K = a9
	x = T
ac:
	hh = m.G1
	if hh == 0 {
		goto ad
	}
	al = bh
ae:
	hj = m.G1
	if hj == 0 {
		goto af
	}
	am = al
ag:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 2) != 0 {
		goto ah
	}
ai:
	hV = m.G1
	if hV == 0 {
		goto aj
	}
	L = am
	X = K
ak:
	hX = m.G1
	if X != 0 {
		goto al
	}
	dr = 1
am:
	if dr == 0 {
		aw = L
		ax = X
		B = x
		goto j
	}
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 3) != 0 {
		goto an
	}
	s = X
ao:
	ix = m.G1
	if ix == 0 {
		goto ap
	}
	bp = x
aq:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(h == 4) != 0 {
		goto ar
	}
	dF = L
as:
	aw = dF
	ax = s
	B = bp
j:
	iC = m.G1
	if iC == 0 {
		goto at
	}
	Y = aw
	Z = ax
au:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 5) != 0 {
		goto av
	}
	f = B
aw:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 6) != 0 {
		goto ax
	}
ay:
	j1 = m.G1
	if j1 == 0 {
		goto az
	}
	ad = Y
	N = e
	aM = Z
aA:
	ki = m.G1
	if ad != 0 {
		goto aB
	}
	eW = 1
aC:
	if eW == 0 {
		F = ad
		aQ = N
		G = aM
		goto k
	}
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(h == 7) != 0 {
		goto aD
	}
	t = ad
aE:
	kR = m.G1
	if kR == 0 {
		goto aF
	}
	b6 = aM
aG:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(h == 8) != 0 {
		goto aH
	}
	fa = N
aI:
	F = t
	aQ = fa
	G = b6
k:
	kW = m.G1
	if kW == 0 {
		goto aJ
	}
	b7 = aQ
aK:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(h == 9) != 0 {
		goto aL
	}
aM:
	kZ = m.G1
	if kZ == 0 {
		i = F
		j = G
		u = f
		goto b
	}
	b8 = F
	O = b7
	aR = G
	aS = f
l:
	k0 = m.G1
	if k0 == 0 {
		goto aN
	}
	fN = b8
	fO = aR
	fP = aS
aO:
	i = fN
	j = fO
	u = fP
b:
	lf = m.G1
	if lf == 0 {
		goto aP
	}
	fU = i
	cp = j
aQ:
	ll = m.G1
	if ll == 0 {
		goto aR
	}
	f4 = g
aS:
	aZ = f4
	I = c
c:
	ls = m.G1
	if ls == 0 {
		goto aT
	}
	cu = aZ
	f5 = I
aU:
	lt = m.G1
	if lt == 0 {
		goto aV
	}
	f6 = cu
aW:
	a0 = f6
	a1 = f5
d:
	lv = m.G1
	if lv == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 36
	gc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(q)))
	ge = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(q)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(q)+24))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	gk = *(*int32)(unsafe.Add(a, uint32(q)+32))
	gl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = gd
	w = gl
	d = ge
	cv = gf
	cw = gg
	cx = gh
	cy = gi
	cz = gj
	cA = gk
	goto M
a:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = p
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 4
	lB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = R
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 36
	m.StepsLeft = b
	return 0
N:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	h = gt
	goto O
P:
	gv = m.G0
	cB = gv - 32
	m.G0 = cB
	c = cB
	R = g + 16
	goto Q
R:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	U = gx & 64
	J = R
	goto S
T:
	cC = gy
	goto U
V:
	a4 = 0
	gA = m.G1
	if gA == 2 {
		goto aY
	}
	cF = a4
	cG = a4
aZ:
	gH = m.G1
	if gH == 2 {
		goto a0
	}
	cH = a4
a1:
	gO = m.G1
	if gO == 0 {
		goto a2
	}
	ag = cF
	ah = cG
a3:
	gR = m.G1
	if gR == 0 {
		goto a4
	}
	ai = ag
a5:
	gT = m.G1
	cK = 0
	if base.B2i32(gT == cK)|base.B2i32(cH == cK) != 0 {
		goto a6
	}
	cL = ai
a7:
	a5 = cL
m:
	gW = m.G1
	if gW == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g6 = m.G1
	if g6 == 1 {
		k = U
		l = J
		n = S
		o = T
		p = 0
		goto a
	}
	r = cN
	goto W
aY:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(cE)))
	gG = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = gF
	cG = gG
	goto aZ
a9:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ai
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = ah
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 8
	cN = 0
	goto n
a0:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cH = gN
	goto a1
a2:
	gP = m.G0
	cI = gP - 16
	m.G0 = cI
	gQ = *(*int32)(unsafe.Add(a, _consts[119]))
	ag = gQ
	ah = cI
	goto a3
a4:
	if ag == 0 {
		goto ba
	}
	gS = *(*int32)(unsafe.Add(a, _consts[120]))
	if gS == 0 {
		a5 = ag
		goto m
	}
	m.StepsLeft = b - 1
	cJ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cJ
	ai = cJ
	goto a5
ba:
	a5 = 28494832
	goto m
a6:
	m.StepsLeft = b - 1
	gU = Fn11198(m, ai)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto a9
	}
	cL = gU
	goto a7
a8:
	m.G0 = ah + 16
	cN = a5
	goto n
X:
	g8 = base.B2i32(r == 0)
	if r == 0 {
		a6 = g8
		goto o
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r+72))))
	if cO != 0 {
		a6 = cO
		goto o
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(r+73))))
	cQ = base.B2i32(cP != 1)
	if cP != 1 {
		a8 = r
		aj = J
		a9 = cQ
		goto i
	}
	a6 = cQ
o:
	a7 = a6
	goto Y
Z:
	m.StepsLeft = b - 1
	ha = Fn10870(m, g, r)
	a = m.M
	b = m.StepsLeft
	cR = 1
	hb = m.G1
	if hb == cR {
		k = r
		l = J
		n = a7
		o = T
		p = cR
		goto a
	}
	cS = ha
	goto aa
ab:
	V = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	if V == 0 {
		aZ = g
		I = c
		goto c
	}
	cT = 16
	ba = 0
	cU = V + 20
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(V+cT))))
	if hd&1 == ba {
		goto bb
	}
	bb = cU
bc:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc <= 0 {
		bg = ba
		goto p
	}
	if 174 < uint32(d) {
		goto bd
	}
	ak = d
be:
	cV = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	cW = 2
	cX = cV + bc<<(uint(cW)%32)
	cY = 1
	cZ = bc - cY
	bd = ak & cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(cX+bd<<(uint(cW)%32))))
	if ak != int32(uint32(c0)>>(uint(cY)%32)) {
		goto bf
	}
	c5 = bd
bg:
	hf = *(*int32)(unsafe.Add(a, uint32(cV+c5<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+cT))) = hf
	bg = 1
p:
	if bg == 0 {
		aZ = g
		I = c
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+8)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+2)))
	bh = c7
	e = V
	K = c6
	x = base.B2i32(hg&128 == 0)
	goto ac
bb:
	he = *(*int32)(unsafe.Add(a, uint32(cU)))
	bb = he
	goto bc
bd:
	ak = int32(uint32(d) >> 4)
	goto be
bf:
	c1 = bd
	c2 = c0
	be = 1
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c2&1 == 0 {
		bg = ba
		goto p
	}
	c3 = 1
	bf = (c1 + be) & cZ
	c4 = *(*int32)(unsafe.Add(a, uint32(cX+bf<<2)))
	if ak != int32(uint32(c4)>>(uint(c3)%32)) {
		c1 = bf
		c2 = c4
		be = be + c3
		goto bh
	}
	c5 = bf
	goto bg
ad:
	if x != 0 {
		fU = bh
		cp = K
		goto aQ
	}
	hi = *(*int32)(unsafe.Add(a, _consts[107]))
	al = hi
	goto ae
af:
	if al != 0 {
		b8 = al
		O = e
		aR = K
		aS = x
		goto l
	}
	am = c + 12
	goto ag
ah:
	W = 0
	hl = m.G1
	if hl == 2 {
		goto bi
	}
	ao = am
	c8 = W
	c9 = W
	da = W
bj:
	hu = m.G1
	if hu == 2 {
		goto bk
	}
	db = W
bl:
	hB = m.G1
	if hB == 0 {
		goto bm
	}
	dh = W
	aq = c8
	di = c9
	ar = da
bn:
	hF = m.G1
	if hF == 0 {
		goto bo
	}
	bk = di
bp:
	hI = m.G1
	dp = 0
	if base.B2i32(hI == dp)|base.B2i32(db == dp) != 0 {
		goto bq
	}
q:
	hK = m.G1
	if hK == 0 {
		goto br
	}
r:
	hU = m.G1
	if hU == 1 {
		k = am
		l = e
		n = K
		o = x
		p = 2
		goto a
	}
	goto ai
bi:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 16
	hp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(an)))
	hr = *(*int32)(unsafe.Add(a, uint32(an)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = hq
	c8 = ht
	c9 = hr
	da = hs
	goto bj
bs:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = bl
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 16
	goto r
bk:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	db = hA
	goto bl
bm:
	hC = m.G0
	bi = hC - 16
	m.G0 = bi
	dc = *(*int32)(unsafe.Add(a, _consts[108]))
	dd = *(*int32)(unsafe.Add(a, _consts[107]))
	if dd != 0 {
		ap = dd
		goto s
	}
	m.StepsLeft = b - 1
	de = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = de
	df = 0
	dg = *(*int32)(unsafe.Add(a, uint32(de+28)))
	if dg == df {
		ap = df
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(dg+12)))
	ap = hD
s:
	hE = *(*int32)(unsafe.Add(a, uint32(dc+44)))
	dh = base.B2i32(ap != hE)
	aq = bi
	di = ap
	ar = dc
	goto bn
bo:
	if dh == 0 {
		goto bt
	}
	dl = *(*int32)(unsafe.Add(a, _consts[107]))
	if dl != 0 {
		bj = dl
		goto t
	}
	m.StepsLeft = b - 1
	dm = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dm
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	if do == dn {
		bj = dn
		goto t
	}
	hH = *(*int32)(unsafe.Add(a, uint32(do+12)))
	bj = hH
t:
	bk = bj
	goto bp
bt:
	dj = ar + 48
	hG = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = hG + 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk
	goto q
bq:
	bl = 0
	m.StepsLeft = b - 1
	Fn11488(m, bk, ar, bl, bl, ao)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto bs
	}
	goto q
br:
	m.G0 = aq + 16
	goto r
aj:
	dq = *(*int32)(unsafe.Add(a, _consts[107]))
	if dq != 0 {
		b8 = dq
		O = e
		aR = K
		aS = x
		goto l
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	L = R
	X = hW & 64
	goto ak
al:
	dr = hX
	goto am
an:
	bm = 0
	hZ = m.G1
	if hZ == 2 {
		goto bu
	}
	dt = bm
	du = bm
bv:
	h6 = m.G1
	if h6 == 2 {
		goto bw
	}
	dv = bm
bx:
	id = m.G1
	if id == 0 {
		goto by
	}
	at = dt
	au = du
bz:
	ih = m.G1
	if ih == 0 {
		goto bA
	}
	av = at
bB:
	ij = m.G1
	dy = 0
	if base.B2i32(ij == dy)|base.B2i32(dv == dy) != 0 {
		goto bC
	}
	dz = av
bD:
	bn = dz
u:
	im = m.G1
	if im == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iw = m.G1
	if iw == 1 {
		k = L
		l = e
		n = X
		o = x
		p = 3
		goto a
	}
	s = dB
	goto ao
bu:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	h5 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	dt = h4
	du = h5
	goto bv
bF:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = av
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = au
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 8
	dB = 0
	goto v
bw:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dv = ic
	goto bx
by:
	ie = m.G0
	dw = ie - 16
	m.G0 = dw
	ig = *(*int32)(unsafe.Add(a, _consts[119]))
	at = ig
	au = dw
	goto bz
bA:
	if at == 0 {
		goto bG
	}
	ii = *(*int32)(unsafe.Add(a, _consts[120]))
	if ii == 0 {
		bn = at
		goto u
	}
	m.StepsLeft = b - 1
	dx = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dx
	av = dx
	goto bB
bG:
	bn = 28494832
	goto u
bC:
	m.StepsLeft = b - 1
	ik = Fn11198(m, av)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		goto bF
	}
	dz = ik
	goto bD
bE:
	m.G0 = au + 16
	dB = bn
	goto v
ap:
	iy = base.B2i32(s == 0)
	if s == 0 {
		bo = iy
		goto w
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if dC != 0 {
		bo = dC
		goto w
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	dE = base.B2i32(dD != 1)
	if dD != 1 {
		aw = L
		ax = s
		B = dE
		goto j
	}
	bo = dE
w:
	bp = bo
	goto aq
ar:
	m.StepsLeft = b - 1
	iA = Fn10870(m, g, s)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		k = L
		l = e
		n = s
		o = bp
		p = 4
		goto a
	}
	dF = iA
	goto as
at:
	dG = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	iD = base.B2i32(e != dG)
	if e != dG {
		i = iD
		j = ax
		u = B
		goto b
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dH
	dI = e + 20
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if iE&1 == dH {
		goto bH
	}
	bq = dI
bI:
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br <= 0 {
		goto x
	}
	if 174 < uint32(d) {
		goto bJ
	}
	ay = d
bK:
	dJ = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	dK = 2
	dL = dJ + br<<(uint(dK)%32)
	dM = 1
	dN = br - dM
	bs = ay & dN
	dO = *(*int32)(unsafe.Add(a, uint32(dL+bs<<(uint(dK)%32))))
	if ay != int32(uint32(dO)>>(uint(dM)%32)) {
		goto bL
	}
	dT = bs
bM:
	iG = *(*int32)(unsafe.Add(a, uint32(dJ+dT<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = iG
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = base.B2i32(az == 0)
	if az == 0 {
		i = az
		j = bv
		u = B
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(az+8)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+2)))
	iI = base.B2i32(dU&128 == 0)
	if dU&128 == 0 {
		i = iI
		j = bv
		u = B
		goto b
	}
	dV = e + 20
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if iJ&1 == 0 {
		goto bN
	}
	dW = dV
bO:
	iL = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	Y = iL
	Z = bv
	goto au
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(dI)))
	bq = iF
	goto bI
bJ:
	ay = int32(uint32(d) >> 4)
	goto bK
bL:
	dP = bs
	dQ = dO
	bt = 1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dQ&1 == 0 {
		goto x
	}
	dR = 1
	bu = (dP + bt) & dN
	dS = *(*int32)(unsafe.Add(a, uint32(dL+bu<<2)))
	if ay != int32(uint32(dS)>>(uint(dR)%32)) {
		dP = bu
		dQ = dS
		bt = bt + dR
		goto bP
	}
	dT = bu
	goto bM
bN:
	iK = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = iK
	goto bO
av:
	bw = 0
	iN = m.G1
	if iN == 2 {
		goto bQ
	}
	aB = 27874376
	y = Y
	bx = bw
	by = bw
bR:
	iW = m.G1
	if iW == 2 {
		goto bS
	}
	aC = bw
bT:
	i3 = m.G1
	dX = 0
	if base.B2i32(i3 == dX)|base.B2i32(aC == dX) != 0 {
		goto bU
	}
	C = by
bV:
	i6 = m.G1
	if i6 == 0 {
		goto bW
	}
	D = aB
	bz = bx
bX:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(aC == 1) != 0 {
		goto bY
	}
	d3 = bz
bZ:
	jc = m.G1
	if jc == 0 {
		goto b0
	}
	bA = d3
b1:
	jd = m.G1
	if jd == 0 {
		goto b2
	}
	bC = D
	aD = y
	ec = bA
b3:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(aC == 2) != 0 {
		goto b4
	}
	ee = aD
b5:
	jh = m.G1
	if jh == 0 {
		goto b6
	}
y:
	ji = m.G1
	if ji == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	js = m.G1
	if js == 1 {
		k = Y
		l = e
		n = Z
		o = B
		p = 5
		goto a
	}
	f = ef
	goto aw
bQ:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 16
	iR = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(aA)))
	iT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = iS
	y = iV
	bx = iT
	by = iU
	goto bR
e:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = bH
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bG
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	ef = 0
	goto z
bS:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	aC = i2
	goto bT
bU:
	dY = 0
	m.StepsLeft = b - 1
	i4 = Fn5659(m, dY, 16, aB)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		bD = aB
		bE = y
		bF = bx
		bG = by
		bH = dY
		goto e
	}
	C = i4
	goto bV
bW:
	dZ = C + 20
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	d0 = i7 & 1
	if d0 != 0 {
		goto b8
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = i8
b9:
	D = d1
	bz = d0
	goto bX
b8:
	d1 = dZ
	goto b9
bY:
	m.StepsLeft = b - 1
	ja = Fn8366(m, C)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jb = m.G1
	if jb == d2 {
		bD = D
		bE = y
		bF = bz
		bG = C
		bH = d2
		goto e
	}
	d3 = ja
	goto bZ
b0:
	f7 = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = f7
	*(*int64)(unsafe.Add(a, uint32(D))) = f7
	bA = base.B2i32(y <= 0)
	goto b1
b2:
	if bA != 0 {
		goto y
	}
	bB = 2
	d4 = 3
	d5 = int32(uint32(y) >> (uint(d4) % 32))
	d6 = d5 | int32(uint32(int32(uint32(y)>>(uint(bB)%32))|y|d5)>>(uint(bB)%32))
	d7 = 4
	d8 = d6 | int32(uint32(d6)>>(uint(d7)%32))
	d9 = d8 | int32(uint32(d8)>>8)
	ea = int32(uint32(d9) >> 16)
	eb = (d9|ea)<<(uint(bB)%32) + d7
	*(*int32)(unsafe.Add(a, uint32(D))) = eb
	bC = D + 12
	aD = eb << (uint(d4) % 32)
	ec = ea
	goto b3
b4:
	ed = 1
	m.StepsLeft = b - 1
	jf = Fn5661(m, ed, aD)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == ed {
		bD = bC
		bE = aD
		bF = ec
		bG = C
		bH = 2
		goto e
	}
	ee = jf
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(bC))) = ee
	goto y
b7:
	ef = C
	goto z
ax:
	bI = 0
	ju = m.G1
	if ju == 2 {
		goto ca
	}
	bJ = 5007
	bK = f
	eg = bI
	eh = bI
cb:
	jD = m.G1
	if jD == 2 {
		goto cc
	}
	ei = bI
cd:
	jK = m.G1
	if jK == 0 {
		goto ce
	}
	bM = eg
	aa = eh
cf:
	jO = m.G1
	em = 0
	if base.B2i32(jO == em)|base.B2i32(ei == em) != 0 {
		goto cg
	}
ch:
	jQ = m.G1
	if jQ == 0 {
		goto ci
	}
A:
	j0 = m.G1
	if j0 == 1 {
		k = Y
		l = e
		n = Z
		o = f
		p = 6
		goto a
	}
	goto ay
ca:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 16
	jy = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(aF)))
	jA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bJ = jz
	bK = jA
	eg = jC
	eh = jB
	goto cb
cj:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = 0
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bM
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	goto A
cc:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	ei = jJ
	goto cd
ce:
	jL = m.G0
	ej = 16
	bL = jL - ej
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = e
	ek = e + 20
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(e+ej))))
	if jM&1 != 0 {
		goto ck
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = jN
cl:
	bM = el
	aa = bL
	goto cf
ck:
	el = ek
	goto cl
cg:
	m.StepsLeft = b - 1
	Fn10043(m, bM, bJ, bK)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		goto cj
	}
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	m.G0 = aa + 16
	goto A
az:
	bN = 0
	en = f + 20
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if j2&1 == bN {
		goto cm
	}
	bO = en
cn:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP <= 0 {
		bT = bN
		goto B
	}
	if 174 < uint32(d) {
		goto co
	}
	aH = d
cp:
	eo = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	ep = 2
	eq = eo + bP<<(uint(ep)%32)
	er = 1
	es = bP - er
	bQ = aH & es
	et = *(*int32)(unsafe.Add(a, uint32(eq+bQ<<(uint(ep)%32))))
	if aH != int32(uint32(et)>>(uint(er)%32)) {
		goto cq
	}
	ey = bQ
cr:
	j4 = *(*int32)(unsafe.Add(a, uint32(eo+ey<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j4
	bT = 1
B:
	if bT != 0 {
		goto cs
	}
	eV = Z
ct:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ad = kh & 64
	N = R
	aM = eV
	goto aA
cm:
	j3 = *(*int32)(unsafe.Add(a, uint32(en)))
	bO = j3
	goto cn
co:
	aH = int32(uint32(d) >> 4)
	goto cp
cq:
	eu = bQ
	ev = et
	bR = 1
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ev&1 == 0 {
		bT = bN
		goto B
	}
	ew = 1
	bS = (eu + bR) & es
	ex = *(*int32)(unsafe.Add(a, uint32(eq+bS<<2)))
	if aH != int32(uint32(ex)>>(uint(ew)%32)) {
		eu = bS
		ev = ex
		bR = bR + ew
		goto cu
	}
	ey = bS
	goto cr
cs:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ez = f + 20
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if j5&1 == 0 {
		goto cv
	}
	ac = ez
cw:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bU <= 0 {
		goto C
	}
	if 174 < uint32(d) {
		goto cx
	}
	aI = d
cy:
	eA = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	eB = 2
	bV = eA + bU<<(uint(eB)%32)
	eC = 1
	eD = bU - eC
	bW = aI & eD
	bX = *(*int32)(unsafe.Add(a, uint32(bV+bW<<(uint(eB)%32))))
	if aI != int32(uint32(bX)>>(uint(eC)%32)) {
		goto cz
	}
	b1 = bW
	eH = bX
cA:
	eI = bV + b1<<2
	if eH&1 == 0 {
		goto cB
	}
cC:
	eK = ac + 4
	j8 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(eK))) = j8 - eL
	*(*int32)(unsafe.Add(a, uint32(eA+b1<<2))) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = j9 & eL
C:
	E = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if E <= 0 {
		aL = E
		goto f
	}
	eM = 0
	if E != 1 {
		goto cD
	}
	eR = eM
	b2 = E
cE:
	eS = 12
	ke = *(*int32)(unsafe.Add(a, uint32(ab+eS+eR*eS)))
	eT = ke + 4
	kf = *(*int32)(unsafe.Add(a, uint32(eT)))
	if kf == 10 {
		aL = b2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = 10
	aL = b2
f:
	kg = *(*int32)(unsafe.Add(a, uint32(ab)))
	eU = 12
	m.StepsLeft = b - 1
	Fn5847(m, ab, kg*eU+eU)
	a = m.M
	b = m.StepsLeft
	eV = aL
	goto ct
cv:
	j6 = *(*int32)(unsafe.Add(a, uint32(ez)))
	ac = j6
	goto cw
cx:
	aI = int32(uint32(d) >> 4)
	goto cy
cz:
	bY = 1
	eE = bW
	eF = bX
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eF&1 == 0 {
		goto C
	}
	eG = 1
	bZ = (bY + eE) & eD
	b0 = *(*int32)(unsafe.Add(a, uint32(bV+bZ<<2)))
	if aI != int32(uint32(b0)>>(uint(eG)%32)) {
		bY = bY + eG
		eE = bZ
		eF = b0
		goto cF
	}
	b1 = bZ
	eH = b0
	goto cA
cB:
	eJ = ac + 8
	j7 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = j7 - 1
	goto cC
cD:
	eN = eM
	aJ = ab + 24
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aJ-12)))
	eO = ka + 4
	kb = *(*int32)(unsafe.Add(a, uint32(eO)))
	if kb != 10 {
		goto cH
	}
cI:
	kc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eP = kc + 4
	kd = *(*int32)(unsafe.Add(a, uint32(eP)))
	if kd != 10 {
		goto cJ
	}
cK:
	aK = eN + 2
	eQ = base.B2i32(E&2147483646 != aK)
	if E&2147483646 != aK {
		eN = aK
		aJ = aJ + 24
		goto cG
	}
	if E&1 == 0 {
		aL = eQ
		goto f
	}
	eR = aK
	b2 = eQ
	goto cE
cH:
	*(*int32)(unsafe.Add(a, uint32(eO))) = 10
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(eP))) = 10
	goto cK
aB:
	eW = ki
	goto aC
aD:
	b3 = 0
	kk = m.G1
	if kk == 2 {
		goto cL
	}
	eY = b3
	eZ = b3
cM:
	kr = m.G1
	if kr == 2 {
		goto cN
	}
	e0 = b3
cO:
	ky = m.G1
	if ky == 0 {
		goto cP
	}
	aN = eY
	aO = eZ
cQ:
	kB = m.G1
	if kB == 0 {
		goto cR
	}
	aP = aN
cS:
	kD = m.G1
	e3 = 0
	if base.B2i32(kD == e3)|base.B2i32(e0 == e3) != 0 {
		goto cT
	}
	e4 = aP
cU:
	b4 = e4
D:
	kG = m.G1
	if kG == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kQ = m.G1
	if kQ == 1 {
		k = ad
		l = N
		n = aM
		o = f
		p = 7
		goto a
	}
	t = e6
	goto aE
cL:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 8
	ko = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(eX)))
	kq = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	eY = kp
	eZ = kq
	goto cM
cW:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = aP
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = aO
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 8
	e6 = 0
	goto E
cN:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	e0 = kx
	goto cO
cP:
	kz = m.G0
	e1 = kz - 16
	m.G0 = e1
	kA = *(*int32)(unsafe.Add(a, _consts[119]))
	aN = kA
	aO = e1
	goto cQ
cR:
	if aN == 0 {
		goto cX
	}
	kC = *(*int32)(unsafe.Add(a, _consts[120]))
	if kC == 0 {
		b4 = aN
		goto D
	}
	m.StepsLeft = b - 1
	e2 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = e2
	aP = e2
	goto cS
cX:
	b4 = 28494832
	goto D
cT:
	m.StepsLeft = b - 1
	kE = Fn11198(m, aP)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto cW
	}
	e4 = kE
	goto cU
cV:
	m.G0 = aO + 16
	e6 = b4
	goto E
aF:
	kS = base.B2i32(t == 0)
	if t == 0 {
		b5 = kS
		goto F
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+72))))
	if e7 != 0 {
		b5 = e7
		goto F
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(t+73))))
	e9 = base.B2i32(e8 != 1)
	if e8 != 1 {
		F = t
		aQ = N
		G = e9
		goto k
	}
	b5 = e9
F:
	b6 = b5
	goto aG
aH:
	m.StepsLeft = b - 1
	kU = Fn10870(m, g, t)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		k = t
		l = N
		n = b6
		o = f
		p = 8
		goto a
	}
	fa = kU
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(aQ+28))) = f
	if f == 0 {
		i = F
		j = G
		u = f
		goto b
	}
	fb = f & 3
	if fb != 0 {
		i = F
		j = G
		u = f
		goto b
	}
	b7 = fb
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5653(m, g, f)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		k = F
		l = b7
		n = G
		o = f
		p = 9
		goto a
	}
	goto aM
aN:
	b9 = 0
	fc = O + 20
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if k1&1 == b9 {
		goto cY
	}
	ca = fc
cZ:
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb <= 0 {
		aU = b9
		goto G
	}
	if 174 < uint32(d) {
		goto c0
	}
	aT = d
c1:
	fd = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	fe = 2
	ff = fd + cb<<(uint(fe)%32)
	fg = 1
	fh = cb - fg
	cc = aT & fh
	fi = *(*int32)(unsafe.Add(a, uint32(ff+cc<<(uint(fe)%32))))
	if aT != int32(uint32(fi)>>(uint(fg)%32)) {
		goto c2
	}
	fn = cc
c3:
	k3 = *(*int32)(unsafe.Add(a, uint32(fd+fn<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = k3
	aU = 1
G:
	fo = base.B2i32(aU == 0)
	if aU == 0 {
		i = fo
		j = aR
		u = aS
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fp = O + 20
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if k4&1 == 0 {
		goto c4
	}
	ae = fp
c5:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cf <= 0 {
		goto H
	}
	if 174 < uint32(d) {
		goto c6
	}
	aV = d
c7:
	fq = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	fr = 2
	cg = fq + cf<<(uint(fr)%32)
	fs = 1
	ft = cf - fs
	ch = aV & ft
	ci = *(*int32)(unsafe.Add(a, uint32(cg+ch<<(uint(fr)%32))))
	if aV != int32(uint32(ci)>>(uint(fs)%32)) {
		goto c8
	}
	cm = ch
	fx = ci
c9:
	fy = cg + cm<<2
	if fx&1 == 0 {
		goto da
	}
db:
	fA = ae + 4
	k7 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(fA))) = k7 - fB
	*(*int32)(unsafe.Add(a, uint32(fq+cm<<2))) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = k8 & fB
H:
	H = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if H <= 0 {
		aX = fo
		aY = H
		goto g
	}
	fC = 0
	if H != 1 {
		goto dc
	}
	fH = fC
	cn = H
dd:
	fI = 12
	ld = *(*int32)(unsafe.Add(a, uint32(P+fI+fH*fI)))
	fJ = ld + 4
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = base.B2i32(fK == 10)
	if fK == 10 {
		aX = fL
		aY = cn
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 10
	aX = fL
	aY = cn
g:
	le = *(*int32)(unsafe.Add(a, uint32(P)))
	fM = 12
	m.StepsLeft = b - 1
	Fn5847(m, P, le*fM+fM)
	a = m.M
	b = m.StepsLeft
	fN = aX
	fO = aY
	fP = P
	goto aO
cY:
	k2 = *(*int32)(unsafe.Add(a, uint32(fc)))
	ca = k2
	goto cZ
c0:
	aT = int32(uint32(d) >> 4)
	goto c1
c2:
	fj = cc
	fk = fi
	cd = 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fk&1 == 0 {
		aU = b9
		goto G
	}
	fl = 1
	ce = (fj + cd) & fh
	fm = *(*int32)(unsafe.Add(a, uint32(ff+ce<<2)))
	if aT != int32(uint32(fm)>>(uint(fl)%32)) {
		fj = ce
		fk = fm
		cd = cd + fl
		goto de
	}
	fn = ce
	goto c3
c4:
	k5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	ae = k5
	goto c5
c6:
	aV = int32(uint32(d) >> 4)
	goto c7
c8:
	cj = 1
	fu = ch
	fv = ci
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fv&1 == 0 {
		goto H
	}
	fw = 1
	ck = (cj + fu) & ft
	cl = *(*int32)(unsafe.Add(a, uint32(cg+ck<<2)))
	if aV != int32(uint32(cl)>>(uint(fw)%32)) {
		cj = cj + fw
		fu = ck
		fv = cl
		goto df
	}
	cm = ck
	fx = cl
	goto c9
da:
	fz = ae + 8
	k6 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = k6 - 1
	goto db
dc:
	fD = fC
	aW = P + 24
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aW-12)))
	fE = k9 + 4
	la = *(*int32)(unsafe.Add(a, uint32(fE)))
	if la != 10 {
		goto dh
	}
di:
	lb = *(*int32)(unsafe.Add(a, uint32(aW)))
	fF = lb + 4
	lc = *(*int32)(unsafe.Add(a, uint32(fF)))
	if lc != 10 {
		goto dj
	}
dk:
	af = fD + 2
	fG = base.B2i32(H&2147483646 != af)
	if H&2147483646 != af {
		fD = af
		aW = aW + 24
		goto dg
	}
	if H&1 == 0 {
		aX = af
		aY = fG
		goto g
	}
	fH = af
	cn = fG
	goto dd
dh:
	*(*int32)(unsafe.Add(a, uint32(fE))) = 10
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(fF))) = 10
	goto dk
aP:
	fQ = *(*int32)(unsafe.Add(a, _consts[107]))
	if fQ != 0 {
		a2 = i
		a3 = fQ
		S = j
		T = u
		goto h
	}
	fR = c + 12
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	lg = *(*int32)(unsafe.Add(a, uint32(z+184)))
	fS = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if lg != fS {
		goto I
	}
	lh = *(*int32)(unsafe.Add(a, uint32(z+188)))
	li = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if lh != li {
		goto I
	}
	m.StepsLeft = b - 1
	Fn10103(m, z, fS)
	a = m.M
	b = m.StepsLeft
I:
	co = z + 48
	lj = *(*int32)(unsafe.Add(a, uint32(co)))
	fT = lj - 1
	*(*int32)(unsafe.Add(a, uint32(co))) = fT
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT
	lk = *(*int32)(unsafe.Add(a, uint32(co)))
	if lk == 0 {
		goto dl
	}
dm:
	a2 = i
	a3 = fR
	S = j
	T = u
	goto h
dl:
	*(*int32)(unsafe.Add(a, uint32(z+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, z+40)
	a = m.M
	b = m.StepsLeft
	goto dm
aR:
	fV = 27874568
	fW = *(*int32)(unsafe.Add(a, uint32(fU+8)))
	if fW == 0 {
		a0 = fV
		a1 = c
		goto d
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if lm&15 == 7 {
		a0 = fV
		a1 = c
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	if w&1 != 0 {
		goto dn
	}
	fX = *(*int32)(unsafe.Add(a, uint32(w+12)))
	fY = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if f0 == fZ {
		cr = fX
		cs = fY
		ct = fZ
		goto J
	}
	ln = *(*int32)(unsafe.Add(a, uint32(f0)))
	cr = fX
	cs = fY
	ct = ln
J:
	lo = base.B2i32(cq <= 0)
	if cq <= 0 {
		aZ = lo
		I = c
		goto c
	}
	Q = cp + 12
	f1 = cq
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if cs != lp {
		goto K
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(Q+8))))
	if lq != cr {
		goto K
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(Q+10))))
	if lr == ct {
		cu = Q
		f5 = c
		goto aU
	}
K:
	f2 = Q + 12
	f3 = f1 - 1
	if f3 != 0 {
		Q = f2
		f1 = f3
		goto do
	}
	f4 = f2
	goto aS
dn:
	cr = int32(uint32(w)>>4) & 8191
	cs = int32(uint32(w)>>1) & 7
	ct = 0
	goto J
aT:
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = I + 20
	a0 = 0
	a1 = I
	goto d
aV:
	lu = *(*int32)(unsafe.Add(a, uint32(cu)))
	f6 = lu
	goto aW
aX:
	m.G0 = a1 + 32
	m.StepsLeft = b
	return a0
}
func Fn11121(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, c8, c9, da, db, dc, bA, dd, de, df, bB, l, h, dg, dh, di int32
	var dj, dk, dl, dm, c, dn, cf, cg, do, dp, dq, dr, ds, bC, dt, du int32
	var dv, aZ, v, ch, dw, dx, dy, dz, dA, dB, dC, a0, dD, dE, bD, k int32
	var dF, ci, bE, dG, cj, dH, dI, a1, dJ, dK, dL, a2, dM, dN, ck, dO int32
	var bF, dP, a3, bG, dQ, dR, dS, cl, dT, bH, bI, bJ, dU, dV, dW, dX int32
	var dY, dZ, bK, d0, d1, d2, cm, d3, i, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, cn, ed, ee, C, co, ef, T, cp, a4, cq, cr, cs, eg, eh int32
	var n, a5, ei, ej, ct, ek, bL, bM, el, bN, cu, em, cv, cw, en, eo int32
	var ep, eq, er, es, et, cx, eu, ev, bO, ew, ex, ey, ez, eA, U, eB int32
	var eC, eD, eE, eF, o, a6, a7, cy, bP, eG, eH, eI, eJ, eK, eL, eM int32
	var D, eN, eO, w, eP, cz, eQ, eR, E, eS, cA, eT, eU, eV, eW, a8 int32
	var eX, eY, eZ, bQ, e0, cB, e1, V, W, X, Y, e2, e3, e4, e5, e6 int32
	var e7, Z, e8, e9, fa, fb, fc, a9, fd, fe, ff, fg, fh, aa, fi, fj int32
	var fk, fl, fm, p, ba, bb, cC, bR, fn, fo, fp, fq, fr, fs, ft, F int32
	var fu, fv, x, fw, cD, fx, fy, G, fz, cE, fA, fB, fC, fD, bc, fE int32
	var fF, fG, bS, fH, cF, fI, ab, ac, ad, ae, fJ, fK, fL, fM, fN, fO int32
	var af, fP, fQ, fR, fS, fT, bd, fU, fV, fW, fX, fY, ag, fZ, f0, f1 int32
	var f2, f3, q, be, bf, cG, bT, f4, f5, f6, f7, f8, f9, ga, H, gb int32
	var gc, y, gd, cH, ge, gf, I, gg, cI, gh, gi, gj, gk, bg, gl, gm int32
	var gn, bU, gp, cJ, gq, ah, ai, aj, ak, gr, gs, gt, gu, gv, gw, al int32
	var gx, gy, gz, gA, gB, bh, gC, gD, gE, gF, gG, am, gH, gI, gJ, gK int32
	var gL, r, bi, bj, cK, bV, gM, gN, gO, gP, gQ, gR, gS, J, gT, gU int32
	var z, gV, cL, gW, gX, K, gY, cM, gZ, g0, g1, g2, bk, g3, g4, g5 int32
	var bW, g6, cN, g7, an, ao, ap, aq, g8, g9, ha, hb, hc, hd, ar, he int32
	var hf, hg, hh, hi, bX, hj, hk, hl, hm, hn, as, ho, hp, hq, hr, hs int32
	var s, bl, bm, cO, bY, ht, hu, hv, hw, hx, hy, hz, L, hA, hB, A int32
	var hC, cP, hD, hE, N, hF, cQ, hG, hH, hI, hJ, bn, hK, hL, hM, bZ int32
	var hN, cR, hO, at, au, av, aw, hP, hQ, hR, hS, hT, hU, ax, hV, hW int32
	var hX, hY, hZ, b0, h0, h1, h2, h3, h4, ay, h5, h6, h7, h8, h9, t int32
	var bo, bp, cS, b1, ia, ib, ic, id, ie, ig, ih, O, ii, ij, B, ik int32
	var cT, il, im, P, in, cU, io, ip, iq, ir, bq, is, it, iu, b2, iv int32
	var cV, iw, az, aA, aB, aC, ix, iy, iz, iA, iB, iC, aD, iD, iE, iF int32
	var iG, iH, iI, aE, iJ, iK, iL, aF, iM, iN, iO, iP, aG, iQ, iR, iS int32
	var u, iT, iU, iV, iW, br, iX, iY, iZ, i0, i1, i2, bs, i3, i4, i5 int32
	var i6, b3, bt, b4, b5, i7, i8, i9, ja, jb, jc, jd, b6, je, cW, jf int32
	var jg, b7, jh, cX, ji, cY, cZ, jj, jk, jl, jm, jn, jo, bu, jp, jq int32
	var jr, js, jt, ju, bv, jv, c0, jw, jx, jy, bw, jz, c1, jA, jB, jC int32
	var aH, jD, jE, jF, aI, jG, jH, jI, jJ, aJ, jK, jL, jM, aK, jN, jO int32
	var jP, jQ, aL, jR, jS, jT, aM, jU, jV, jW, jX, aN, jY, jZ, j0, aO int32
	var j1, j2, j3, j4, aP, j5, j6, j7, aQ, j8, j9, ka, kb, aR, kc, kd int32
	var ke, aS, kf, kg, j, kh, ki, kj, kk, kl, km, b8, kn, ko, kp, b9 int32
	var ca, bx, kq, kr, ks, kt, ku, kv, kw, cb, kx, c2, ky, kz, by, kA int32
	var c3, kB, kC, c4, c5, kD, kE, kF, kG, kH, kI, cc, kJ, kK, kL, c6 int32
	var kM, Q, kN, kO, kP, kQ, aT, kR, kS, kT, kU, aU, kV, kW, kX, aV int32
	var kY, kZ, k0, k1, aW, k2, k3, k4, aX, k5, k6, k7, k8, R, k9, la int32
	var lb, S, lc, ld, le, lf, lg, cd, lh, li, lj, bz, lk, ll, lm, ln int32
	var c7, lo, d, e, f, g, lp, lq, lr, ls, lt, lu, ce, lv, lw, lx int32
	aY = 0
	c8 = m.G1
	if c8 == 2 {
		goto x
	}
	bB = aY
	l = aY
	h = aY
y:
	dg = m.G1
	if dg == 2 {
		goto z
	}
	c = aY
A:
	dn = m.G1
	cf = 0
	if base.B2i32(dn == cf)|base.B2i32(c == cf) != 0 {
		goto B
	}
	i = bB
C:
	d4 = m.G1
	if d4 == 0 {
		goto D
	}
E:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(c == 1) != 0 {
		goto F
	}
G:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(c == 2) != 0 {
		goto H
	}
I:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(c == 3) != 0 {
		goto J
	}
K:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 4) != 0 {
		goto L
	}
M:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
O:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
Q:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
S:
	iH = m.G1
	if iH == 0 {
		goto T
	}
	aE = i
U:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(c == 8) != 0 {
		goto V
	}
	aF = l
W:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(c == 9) != 0 {
		goto X
	}
Y:
	iO = m.G1
	if iO == 0 {
		goto Z
	}
	aG = aE
aa:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 10) != 0 {
		goto ab
	}
	u = aF
ac:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(c == 11) != 0 {
		goto ad
	}
ae:
	iV = m.G1
	if iV == 0 {
		goto af
	}
	br = aG
ag:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(c == 12) != 0 {
		goto ah
	}
ai:
	jt = m.G1
	if jt == 0 {
		goto aj
	}
	bv = br
ak:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(c == 13) != 0 {
		goto al
	}
am:
	jx = m.G1
	if jx == 0 {
		goto an
	}
	bw = bv
ao:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(c == 14) != 0 {
		goto ap
	}
aq:
	jB = m.G1
	if jB == 0 {
		goto ar
	}
	aH = bw
as:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 15) != 0 {
		goto at
	}
	aI = u
au:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(c == 16) != 0 {
		goto av
	}
aw:
	jI = m.G1
	if jI == 0 {
		goto ax
	}
	aJ = aH
ay:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(c == 17) != 0 {
		goto az
	}
	aK = aI
aA:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(c == 18) != 0 {
		goto aB
	}
aC:
	jP = m.G1
	if jP == 0 {
		goto aD
	}
	aL = aJ
aE:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(c == 19) != 0 {
		goto aF
	}
	aM = aK
aG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(c == 20) != 0 {
		goto aH
	}
aI:
	jW = m.G1
	if jW == 0 {
		goto aJ
	}
	aN = aL
aK:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(c == 21) != 0 {
		goto aL
	}
	aO = aM
aM:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 22) != 0 {
		goto aN
	}
aO:
	j3 = m.G1
	if j3 == 0 {
		goto aP
	}
	aP = aN
aQ:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 23) != 0 {
		goto aR
	}
	aQ = aO
aS:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(c == 24) != 0 {
		goto aT
	}
aU:
	ka = m.G1
	if ka == 0 {
		goto aV
	}
	aR = aP
aW:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(c == 25) != 0 {
		goto aX
	}
	aS = aQ
aY:
	kf = m.G1
	if kf == 0 {
		goto aZ
	}
	j = h
a0:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 26) != 0 {
		goto a1
	}
	Q = aR
a2:
	kN = m.G1
	if kN == 0 {
		goto a3
	}
a4:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(c == 27) != 0 {
		goto a5
	}
	aT = aS
a6:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(c == 28) != 0 {
		goto a7
	}
a8:
	kT = m.G1
	if kT == 0 {
		goto a9
	}
	aU = Q
ba:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(c == 29) != 0 {
		goto bb
	}
	aV = aT
bc:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(c == 30) != 0 {
		goto bd
	}
be:
	k0 = m.G1
	if k0 == 0 {
		goto bf
	}
	aW = aU
bg:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(c == 31) != 0 {
		goto bh
	}
	aX = aV
bi:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(c == 32) != 0 {
		goto bj
	}
bk:
	k7 = m.G1
	if k7 == 0 {
		goto bl
	}
	R = aW
bm:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(c == 33) != 0 {
		goto bn
	}
	S = aX
bo:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(c == 34) != 0 {
		goto bp
	}
bq:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(c == 35) != 0 {
		goto br
	}
	cd = R
bs:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(c == 36) != 0 {
		goto bt
	}
	bz = cd
bu:
	lk = m.G1
	if lk == 0 {
		goto bv
	}
bw:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(c == 37) != 0 {
		goto bx
	}
	c7 = bz
by:
	lo = m.G1
	if lo == 0 {
		goto bz
	}
bA:
	m.StepsLeft = b
	return
x:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bA)))
	de = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	df = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = dd
	l = df
	h = de
	goto y
a:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = g
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = d
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = f
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 12
	m.StepsLeft = b
	return
z:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	c = dm
	goto A
B:
	cg = 0
	do = m.G1
	if do == 2 {
		goto bB
	}
	aZ = 25356381
	v = 6
	ch = cg
bC:
	dw = m.G1
	if dw == 2 {
		goto bD
	}
	a0 = cg
bE:
	dD = m.G1
	if dD == 0 {
		goto bF
	}
	k = ch
bG:
	dF = m.G1
	if dF == 0 {
		goto bH
	}
	bE = aZ
bI:
	dG = m.G1
	cj = 0
	if base.B2i32(dG == cj)|base.B2i32(a0 == cj) != 0 {
		goto bJ
	}
bK:
	dI = m.G1
	if dI == 0 {
		goto bL
	}
	a1 = bE
j:
	dJ = m.G1
	if dJ == 0 {
		goto bM
	}
	a2 = a1
bN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(a0 == 1) != 0 {
		goto bO
	}
	bF = a2
bP:
	dP = m.G1
	if dP == 0 {
		goto bQ
	}
	a3 = bF
	bG = v
bR:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(a0 == 2) != 0 {
		goto bS
	}
	cl = a3
bT:
	dT = m.G1
	if dT == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d3 = m.G1
	if d3 == 1 {
		d = bB
		e = l
		f = h
		g = 0
		goto a
	}
	i = cm
	goto C
bB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	du = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aZ = dt
	v = dv
	ch = du
	goto bC
h:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = k
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 12
	cm = 0
	goto k
bD:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a0 = dC
	goto bE
bF:
	dE = m.G0
	bD = dE - 32
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = 1610612736
	k = bD
	goto bG
bH:
	if aZ != 0 {
		a1 = aZ
		goto j
	}
	ci = 25404709
	if v == 0 {
		a1 = ci
		goto j
	}
	bE = ci
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bH = bE
		bI = v
		bJ = 0
		goto h
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	dK = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dK
	dL = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+30)) = uint16(dL)
	a2 = k + 4
	goto bN
bO:
	m.StepsLeft = b - 1
	dN = Fn9528(m, a2)
	a = m.M
	b = m.StepsLeft
	ck = 1
	dO = m.G1
	if dO == ck {
		bH = a2
		bI = v
		bJ = ck
		goto h
	}
	bF = dN
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bF
	a3 = k + 4
	bG = k + 30
	goto bR
bS:
	m.StepsLeft = b - 1
	dR = Fn9502(m, 28512176, a3, bG)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bH = a3
		bI = bG
		bJ = 2
		goto h
	}
	cl = dR
	goto bT
bU:
	m.G0 = k + 32
	cm = cl
	goto k
D:
	*(*int32)(unsafe.Add(a, _consts[121])) = i
	goto E
F:
	d6 = m.G1
	if d6 == 2 {
		goto bV
	}
	cn = 0
bW:
	ed = m.G1
	if ed == 0 {
		goto bX
	}
bY:
	em = m.G1
	cv = 0
	if base.B2i32(em == cv)|base.B2i32(cn == cv) != 0 {
		goto bZ
	}
b0:
	eo = m.G1
	if eo == 0 {
		goto b1
	}
l:
	cx = 1
	eu = m.G1
	if eu == cx {
		d = i
		e = l
		f = h
		g = cx
		goto a
	}
	goto G
b2:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cw
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	goto l
bV:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	cn = ec
	goto bW
bX:
	ee = m.G0
	C = ee - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	if i == 0 {
		goto i
	}
	if i&3 != 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if co&30 != 2 {
		goto m
	}
	if co&4096 != 0 {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	T = ef
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = T | 4096
	if cp == T {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if T == a4 {
		goto b4
	}
	cq = a4
b5:
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if T != a4 {
		T = a4
		goto b3
	}
m:
	cr = *(*int32)(unsafe.Add(a, _consts[107]))
	if cr == 0 {
		goto b6
	}
	n = cr
b7:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+132)))
	ei = *(*int32)(unsafe.Add(a, uint32(n+136)))
	if a5 != ei {
		goto b8
	}
	ct = n + 128
	ek = *(*int32)(unsafe.Add(a, uint32(ct)))
	if a5 != 0 {
		goto b9
	}
	bL = 64
ca:
	m.StepsLeft = b - 1
	bM = Fn12747(m, ek, bL<<2)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n+136))) = bL
	*(*int32)(unsafe.Add(a, uint32(ct))) = bM
	el = *(*int32)(unsafe.Add(a, uint32(n+132)))
	bN = el
	cu = bM
cb:
	*(*int32)(unsafe.Add(a, uint32(n+132))) = bN + 1
	*(*int32)(unsafe.Add(a, uint32(cu+bN<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = C + 8
i:
	m.G0 = C + 16
	goto l
b4:
	cq = cp
	goto b5
b6:
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cs
	eg = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+12)))
	n = eh
	goto b7
b8:
	ej = *(*int32)(unsafe.Add(a, uint32(n+128)))
	bN = a5
	cu = ej
	goto cb
b9:
	bL = a5 << 1
	goto ca
bZ:
	cw = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25167408, cw)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto b2
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bO = 0
	ew = m.G1
	if ew == 2 {
		goto cc
	}
	o = 25240933
	a6 = 5058
	a7 = -1
	cy = bO
	bP = bO
cd:
	eG = m.G1
	if eG == 2 {
		goto ce
	}
	D = bO
cf:
	eN = m.G1
	if eN == 0 {
		goto cg
	}
	w = cy
ch:
	eP = m.G1
	cz = 0
	if base.B2i32(eP == cz)|base.B2i32(D == cz) != 0 {
		goto ci
	}
	E = bP
cj:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(D == 1) != 0 {
		goto ck
	}
cl:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(D == 2) != 0 {
		goto cm
	}
	a8 = w
cn:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(D == 3) != 0 {
		goto co
	}
	bQ = o
cp:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(D == 4) != 0 {
		goto cq
	}
n:
	fb = m.G1
	if fb == 1 {
		d = i
		e = l
		f = h
		g = 2
		goto a
	}
	goto I
cc:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(U)))
	eC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = eB
	a6 = eF
	a7 = eC
	cy = eD
	bP = eE
	goto cd
b:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = Y
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = X
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	goto n
ce:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	D = eM
	goto cf
cg:
	eO = *(*int32)(unsafe.Add(a, _consts[122]))
	w = eO
	goto ch
ci:
	m.StepsLeft = b - 1
	eQ = Fn9998(m, o)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		V = o
		W = w
		X = bP
		Y = 0
		goto b
	}
	E = eQ
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn10965(m, w, E, a6, a7, 2)
	a = m.M
	b = m.StepsLeft
	cA = 1
	eT = m.G1
	if eT == cA {
		V = o
		W = w
		X = E
		Y = cA
		goto b
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	eV = Fn4449(m, w, 0, 10)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		V = o
		W = w
		X = E
		Y = 2
		goto b
	}
	a8 = eV
	goto cn
co:
	m.StepsLeft = b - 1
	eY = Fn9998(m, o)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		V = o
		W = a8
		X = E
		Y = 3
		goto b
	}
	bQ = eY
	goto cp
cq:
	cB = 1
	m.StepsLeft = b - 1
	Fn10965(m, a8, bQ, a6, a7, cB)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == cB {
		V = bQ
		W = a8
		X = E
		Y = 4
		goto b
	}
	goto n
J:
	a9 = 0
	fd = m.G1
	if fd == 2 {
		goto cr
	}
	p = 25198717
	ba = 5059
	bb = a9
	cC = a9
	bR = a9
cs:
	fn = m.G1
	if fn == 2 {
		goto ct
	}
	F = a9
cu:
	fu = m.G1
	if fu == 0 {
		goto cv
	}
	x = cC
cw:
	fw = m.G1
	cD = 0
	if base.B2i32(fw == cD)|base.B2i32(F == cD) != 0 {
		goto cx
	}
	G = bR
cy:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(F == 1) != 0 {
		goto cz
	}
cA:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(F == 2) != 0 {
		goto cB
	}
	bc = x
cC:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(F == 3) != 0 {
		goto cD
	}
	bS = p
cE:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(F == 4) != 0 {
		goto cF
	}
o:
	fS = m.G1
	if fS == 1 {
		d = i
		e = l
		f = h
		g = 3
		goto a
	}
	goto K
cr:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 20
	fh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(aa)))
	fj = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p = fi
	ba = fm
	bb = fj
	cC = fk
	bR = fl
	goto cs
c:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = ae
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ad
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto o
ct:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	F = ft
	goto cu
cv:
	fv = *(*int32)(unsafe.Add(a, _consts[122]))
	x = fv
	goto cw
cx:
	m.StepsLeft = b - 1
	fx = Fn9998(m, p)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		ab = p
		ac = x
		ad = bR
		ae = 0
		goto c
	}
	G = fx
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn10965(m, x, G, ba, bb, 2)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fA = m.G1
	if fA == cE {
		ab = p
		ac = x
		ad = G
		ae = cE
		goto c
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	fC = Fn4449(m, x, 0, 10)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		ab = p
		ac = x
		ad = G
		ae = 2
		goto c
	}
	bc = fC
	goto cC
cD:
	m.StepsLeft = b - 1
	fF = Fn9998(m, p)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ab = p
		ac = bc
		ad = G
		ae = 3
		goto c
	}
	bS = fF
	goto cE
cF:
	cF = 1
	m.StepsLeft = b - 1
	Fn10965(m, bc, bS, ba, bb, cF)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == cF {
		ab = bS
		ac = bc
		ad = G
		ae = 4
		goto c
	}
	goto o
L:
	bd = 0
	fU = m.G1
	if fU == 2 {
		goto cG
	}
	q = 25329511
	be = 5060
	bf = bd
	cG = bd
	bT = bd
cH:
	f4 = m.G1
	if f4 == 2 {
		goto cI
	}
	H = bd
cJ:
	gb = m.G1
	if gb == 0 {
		goto cK
	}
	y = cG
cL:
	gd = m.G1
	cH = 0
	if base.B2i32(gd == cH)|base.B2i32(H == cH) != 0 {
		goto cM
	}
	I = bT
cN:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(H == 1) != 0 {
		goto cO
	}
cP:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(H == 2) != 0 {
		goto cQ
	}
	bg = y
cR:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(H == 3) != 0 {
		goto cS
	}
	bU = q
cT:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(H == 4) != 0 {
		goto cU
	}
p:
	gA = m.G1
	if gA == 1 {
		d = i
		e = l
		f = h
		g = 4
		goto a
	}
	goto M
cG:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	q = fZ
	be = f3
	bf = f0
	cG = f1
	bT = f2
	goto cH
d:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ak
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = aj
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	goto p
cI:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	H = ga
	goto cJ
cK:
	gc = *(*int32)(unsafe.Add(a, _consts[122]))
	y = gc
	goto cL
cM:
	m.StepsLeft = b - 1
	ge = Fn9998(m, q)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		ah = q
		ai = y
		aj = bT
		ak = 0
		goto d
	}
	I = ge
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn10965(m, y, I, be, bf, 2)
	a = m.M
	b = m.StepsLeft
	cI = 1
	gh = m.G1
	if gh == cI {
		ah = q
		ai = y
		aj = I
		ak = cI
		goto d
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	gj = Fn4449(m, y, 0, 10)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		ah = q
		ai = y
		aj = I
		ak = 2
		goto d
	}
	bg = gj
	goto cR
cS:
	m.StepsLeft = b - 1
	gm = Fn9998(m, q)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		ah = q
		ai = bg
		aj = I
		ak = 3
		goto d
	}
	bU = gm
	goto cT
cU:
	cJ = 1
	m.StepsLeft = b - 1
	Fn10965(m, bg, bU, be, bf, cJ)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == cJ {
		ah = bU
		ai = bg
		aj = I
		ak = 4
		goto d
	}
	goto p
N:
	bh = 0
	gC = m.G1
	if gC == 2 {
		goto cV
	}
	r = 25329788
	bi = 5061
	bj = bh
	cK = bh
	bV = bh
cW:
	gM = m.G1
	if gM == 2 {
		goto cX
	}
	J = bh
cY:
	gT = m.G1
	if gT == 0 {
		goto cZ
	}
	z = cK
c0:
	gV = m.G1
	cL = 0
	if base.B2i32(gV == cL)|base.B2i32(J == cL) != 0 {
		goto c1
	}
	K = bV
c2:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(J == 1) != 0 {
		goto c3
	}
c4:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(J == 2) != 0 {
		goto c5
	}
	bk = z
c6:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(J == 3) != 0 {
		goto c7
	}
	bW = r
c8:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(J == 4) != 0 {
		goto c9
	}
q:
	hh = m.G1
	if hh == 1 {
		d = i
		e = l
		f = h
		g = 5
		goto a
	}
	goto O
cV:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 20
	gG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(am)))
	gI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	r = gH
	bi = gL
	bj = gI
	cK = gJ
	bV = gK
	goto cW
e:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = aq
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ap
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 20
	goto q
cX:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	J = gS
	goto cY
cZ:
	gU = *(*int32)(unsafe.Add(a, _consts[122]))
	z = gU
	goto c0
c1:
	m.StepsLeft = b - 1
	gW = Fn9998(m, r)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		an = r
		ao = z
		ap = bV
		aq = 0
		goto e
	}
	K = gW
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn10965(m, z, K, bi, bj, 2)
	a = m.M
	b = m.StepsLeft
	cM = 1
	gZ = m.G1
	if gZ == cM {
		an = r
		ao = z
		ap = K
		aq = cM
		goto e
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	g1 = Fn4449(m, z, 0, 10)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		an = r
		ao = z
		ap = K
		aq = 2
		goto e
	}
	bk = g1
	goto c6
c7:
	m.StepsLeft = b - 1
	g4 = Fn9998(m, r)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		an = r
		ao = bk
		ap = K
		aq = 3
		goto e
	}
	bW = g4
	goto c8
c9:
	cN = 1
	m.StepsLeft = b - 1
	Fn10965(m, bk, bW, bi, bj, cN)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == cN {
		an = bW
		ao = bk
		ap = K
		aq = 4
		goto e
	}
	goto q
P:
	bX = 0
	hj = m.G1
	if hj == 2 {
		goto da
	}
	s = 25248065
	bl = 5062
	bm = -1
	cO = bX
	bY = bX
db:
	ht = m.G1
	if ht == 2 {
		goto dc
	}
	L = bX
dd:
	hA = m.G1
	if hA == 0 {
		goto de
	}
	A = cO
df:
	hC = m.G1
	cP = 0
	if base.B2i32(hC == cP)|base.B2i32(L == cP) != 0 {
		goto dg
	}
	N = bY
dh:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(L == 1) != 0 {
		goto di
	}
dj:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(L == 2) != 0 {
		goto dk
	}
	bn = A
dl:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(L == 3) != 0 {
		goto dm
	}
	bZ = s
dn:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(L == 4) != 0 {
		goto do
	}
r:
	hY = m.G1
	if hY == 1 {
		d = i
		e = l
		f = h
		g = 6
		goto a
	}
	goto Q
da:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 20
	hn = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(as)))
	hp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(as)+16))
	hs = *(*int32)(unsafe.Add(a, uint32(as)+4))
	s = ho
	bl = hs
	bm = hp
	cO = hq
	bY = hr
	goto db
f:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = aw
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = av
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 20
	goto r
dc:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	L = hz
	goto dd
de:
	hB = *(*int32)(unsafe.Add(a, _consts[122]))
	A = hB
	goto df
dg:
	m.StepsLeft = b - 1
	hD = Fn9998(m, s)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		at = s
		au = A
		av = bY
		aw = 0
		goto f
	}
	N = hD
	goto dh
di:
	m.StepsLeft = b - 1
	Fn10965(m, A, N, bl, bm, 2)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hG = m.G1
	if hG == cQ {
		at = s
		au = A
		av = N
		aw = cQ
		goto f
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	hI = Fn4449(m, A, 0, 10)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		at = s
		au = A
		av = N
		aw = 2
		goto f
	}
	bn = hI
	goto dl
dm:
	m.StepsLeft = b - 1
	hL = Fn9998(m, s)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		at = s
		au = bn
		av = N
		aw = 3
		goto f
	}
	bZ = hL
	goto dn
do:
	cR = 1
	m.StepsLeft = b - 1
	Fn10965(m, bn, bZ, bl, bm, cR)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == cR {
		at = bZ
		au = bn
		av = N
		aw = 4
		goto f
	}
	goto r
R:
	b0 = 0
	h0 = m.G1
	if h0 == 2 {
		goto dp
	}
	t = 25171877
	bo = 5063
	bp = -1
	cS = b0
	b1 = b0
dq:
	ia = m.G1
	if ia == 2 {
		goto dr
	}
	O = b0
ds:
	ii = m.G1
	if ii == 0 {
		goto dt
	}
	B = cS
du:
	ik = m.G1
	cT = 0
	if base.B2i32(ik == cT)|base.B2i32(O == cT) != 0 {
		goto dv
	}
	P = b1
dw:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(O == 1) != 0 {
		goto dx
	}
dy:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(O == 2) != 0 {
		goto dz
	}
	bq = B
dA:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(O == 3) != 0 {
		goto dB
	}
	b2 = t
dC:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(O == 4) != 0 {
		goto dD
	}
s:
	iG = m.G1
	if iG == 1 {
		d = i
		e = l
		f = h
		g = 7
		goto a
	}
	goto S
dp:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 20
	h4 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	t = h5
	bo = h9
	bp = h6
	cS = h7
	b1 = h8
	goto dq
g:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = aC
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = aB
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 20
	goto s
dr:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	O = ih
	goto ds
dt:
	ij = *(*int32)(unsafe.Add(a, _consts[122]))
	B = ij
	goto du
dv:
	m.StepsLeft = b - 1
	il = Fn9998(m, t)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		az = t
		aA = B
		aB = b1
		aC = 0
		goto g
	}
	P = il
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn10965(m, B, P, bo, bp, 2)
	a = m.M
	b = m.StepsLeft
	cU = 1
	io = m.G1
	if io == cU {
		az = t
		aA = B
		aB = P
		aC = cU
		goto g
	}
	goto dy
dz:
	m.StepsLeft = b - 1
	iq = Fn4449(m, B, 0, 10)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		az = t
		aA = B
		aB = P
		aC = 2
		goto g
	}
	bq = iq
	goto dA
dB:
	m.StepsLeft = b - 1
	it = Fn9998(m, t)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		az = t
		aA = bq
		aB = P
		aC = 3
		goto g
	}
	b2 = it
	goto dC
dD:
	cV = 1
	m.StepsLeft = b - 1
	Fn10965(m, bq, b2, bo, bp, cV)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == cV {
		az = b2
		aA = bq
		aB = P
		aC = 4
		goto g
	}
	goto s
T:
	iI = *(*int32)(unsafe.Add(a, _consts[123]))
	aE = iI
	goto U
V:
	m.StepsLeft = b - 1
	iK = Fn9997(m, 25240837, 13)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		d = aE
		e = l
		f = h
		g = 8
		goto a
	}
	aF = iK
	goto W
X:
	m.StepsLeft = b - 1
	Fn4485(m, aE, aF, 5064, -1)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		d = aE
		e = aF
		f = h
		g = 9
		goto a
	}
	goto Y
Z:
	iP = *(*int32)(unsafe.Add(a, _consts[123]))
	aG = iP
	goto aa
ab:
	m.StepsLeft = b - 1
	iR = Fn9997(m, 25298790, 13)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		d = aG
		e = aF
		f = h
		g = 10
		goto a
	}
	u = iR
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4485(m, aG, u, 5065, -1)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		d = aG
		e = u
		f = h
		g = 11
		goto a
	}
	goto ae
af:
	iW = *(*int32)(unsafe.Add(a, _consts[123]))
	br = iW
	goto ag
ah:
	iY = m.G1
	if iY == 2 {
		goto dE
	}
	b3 = br
	bt = 25249368
	b4 = 5066
	b5 = -1
dF:
	i7 = m.G1
	if i7 == 2 {
		goto dG
	}
	b6 = 0
dH:
	je = m.G1
	cW = 0
	if base.B2i32(je == cW)|base.B2i32(b6 == cW) != 0 {
		goto dI
	}
	b7 = bt
dJ:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(b6 == 1) != 0 {
		goto dK
	}
t:
	js = m.G1
	if js == 1 {
		d = br
		e = u
		f = h
		g = 12
		goto a
	}
	goto ai
dE:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 16
	i2 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	b3 = i3
	bt = i4
	b4 = i5
	b5 = i6
	goto dF
u:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = cZ
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = b3
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = b5
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	goto t
dG:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	b6 = jd
	goto dH
dI:
	m.StepsLeft = b - 1
	jf = Fn9998(m, bt)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		cY = bt
		cZ = 0
		goto u
	}
	b7 = jf
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn10965(m, b3, b7, b4, b5, 2)
	a = m.M
	b = m.StepsLeft
	cX = 1
	ji = m.G1
	if ji == cX {
		cY = b7
		cZ = cX
		goto u
	}
	goto t
aj:
	ju = *(*int32)(unsafe.Add(a, _consts[123]))
	bv = ju
	goto ak
al:
	c0 = 1
	m.StepsLeft = b - 1
	Fn10966(m, bv, 3233, 9, 0, c0)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == c0 {
		d = bv
		e = u
		f = h
		g = 13
		goto a
	}
	goto am
an:
	jy = *(*int32)(unsafe.Add(a, _consts[122]))
	bw = jy
	goto ao
ap:
	c1 = 1
	m.StepsLeft = b - 1
	Fn10966(m, bw, 3217, 9, 0, c1)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == c1 {
		d = bw
		e = u
		f = h
		g = 14
		goto a
	}
	goto aq
ar:
	jC = *(*int32)(unsafe.Add(a, _consts[122]))
	aH = jC
	goto as
at:
	m.StepsLeft = b - 1
	jE = Fn9997(m, 25283069, 11)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		d = aH
		e = u
		f = h
		g = 15
		goto a
	}
	aI = jE
	goto au
av:
	m.StepsLeft = b - 1
	Fn4485(m, aH, aI, 5067, -1)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		d = aH
		e = aI
		f = h
		g = 16
		goto a
	}
	goto aw
ax:
	jJ = *(*int32)(unsafe.Add(a, _consts[124]))
	aJ = jJ
	goto ay
az:
	m.StepsLeft = b - 1
	jL = Fn9997(m, 25298778, 11)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		d = aJ
		e = aI
		f = h
		g = 17
		goto a
	}
	aK = jL
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4485(m, aJ, aK, 5068, -1)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		d = aJ
		e = aK
		f = h
		g = 18
		goto a
	}
	goto aC
aD:
	jQ = *(*int32)(unsafe.Add(a, _consts[124]))
	aL = jQ
	goto aE
aF:
	m.StepsLeft = b - 1
	jS = Fn9997(m, 25298743, 10)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		d = aL
		e = aK
		f = h
		g = 19
		goto a
	}
	aM = jS
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4485(m, aL, aM, 5068, -1)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		d = aL
		e = aM
		f = h
		g = 20
		goto a
	}
	goto aI
aJ:
	jX = *(*int32)(unsafe.Add(a, _consts[124]))
	aN = jX
	goto aK
aL:
	m.StepsLeft = b - 1
	jZ = Fn9997(m, 25240825, 11)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		d = aN
		e = aM
		f = h
		g = 21
		goto a
	}
	aO = jZ
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4485(m, aN, aO, 5069, -1)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		d = aN
		e = aO
		f = h
		g = 22
		goto a
	}
	goto aO
aP:
	j4 = *(*int32)(unsafe.Add(a, _consts[124]))
	aP = j4
	goto aQ
aR:
	m.StepsLeft = b - 1
	j6 = Fn9997(m, 25240814, 10)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		d = aP
		e = aO
		f = h
		g = 23
		goto a
	}
	aQ = j6
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4485(m, aP, aQ, 5069, -1)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		d = aP
		e = aQ
		f = h
		g = 24
		goto a
	}
	goto aU
aV:
	kb = *(*int32)(unsafe.Add(a, _consts[102]))
	aR = kb
	goto aW
aX:
	m.StepsLeft = b - 1
	kd = Fn9997(m, 25213762, 18)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		d = aR
		e = aQ
		f = h
		g = 25
		goto a
	}
	aS = kd
	goto aY
aZ:
	kg = *(*int32)(unsafe.Add(a, _consts[17]))
	j = kg
	goto a0
a1:
	ki = m.G1
	if ki == 2 {
		goto dL
	}
	b9 = aR
	ca = aS
	bx = j
dM:
	kq = m.G1
	if kq == 2 {
		goto dN
	}
	cb = 0
dO:
	kx = m.G1
	c2 = 0
	if base.B2i32(kx == c2)|base.B2i32(cb == c2) != 0 {
		goto dP
	}
	by = bx
dQ:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(cb == 1) != 0 {
		goto dR
	}
dS:
	kC = m.G1
	if kC == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kM = m.G1
	if kM == 1 {
		d = aR
		e = aS
		f = j
		g = 26
		goto a
	}
	Q = c6
	goto a2
dL:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 12
	km = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(b8)))
	ko = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = kn
	ca = ko
	bx = kp
	goto dM
w:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = c5
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	kI = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = b9
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = c4
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 12
	c6 = 0
	goto v
dN:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	cb = kw
	goto dO
dP:
	m.StepsLeft = b - 1
	ky = Fn4438(m, b9, ca, bx)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		c4 = bx
		c5 = 0
		goto w
	}
	by = ky
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn11122(m, by)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	kB = m.G1
	if kB == c3 {
		c4 = by
		c5 = c3
		goto w
	}
	goto dS
dT:
	c6 = by
	goto v
a3:
	*(*int32)(unsafe.Add(a, _consts[125])) = Q
	goto a4
a5:
	m.StepsLeft = b - 1
	kP = Fn9997(m, 25255344, 10)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		d = Q
		e = aS
		f = j
		g = 27
		goto a
	}
	aT = kP
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4485(m, Q, aT, 5070, -1)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		d = Q
		e = aT
		f = j
		g = 28
		goto a
	}
	goto a8
a9:
	kU = *(*int32)(unsafe.Add(a, _consts[125]))
	aU = kU
	goto ba
bb:
	m.StepsLeft = b - 1
	kW = Fn9997(m, 25253147, 3)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		d = aU
		e = aT
		f = j
		g = 29
		goto a
	}
	aV = kW
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4485(m, aU, aV, 5071, 0)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		d = aU
		e = aV
		f = j
		g = 30
		goto a
	}
	goto be
bf:
	k1 = *(*int32)(unsafe.Add(a, _consts[125]))
	aW = k1
	goto bg
bh:
	m.StepsLeft = b - 1
	k3 = Fn9997(m, 25257869, 5)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		d = aW
		e = aV
		f = j
		g = 31
		goto a
	}
	aX = k3
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4485(m, aW, aX, 5072, 0)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		d = aW
		e = aX
		f = j
		g = 32
		goto a
	}
	goto bk
bl:
	k8 = *(*int32)(unsafe.Add(a, _consts[125]))
	R = k8
	goto bm
bn:
	m.StepsLeft = b - 1
	la = Fn9997(m, 25200365, 4)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		d = R
		e = aX
		f = j
		g = 33
		goto a
	}
	S = la
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4485(m, R, S, 5073, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		d = R
		e = S
		f = j
		g = 34
		goto a
	}
	goto bq
br:
	m.StepsLeft = b - 1
	lf = Fn9997(m, 25182741, 6)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		d = R
		e = S
		f = j
		g = 35
		goto a
	}
	cd = lf
	goto bs
bt:
	m.StepsLeft = b - 1
	li = Fn9997(m, 25253147, 3)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		d = cd
		e = S
		f = j
		g = 36
		goto a
	}
	bz = li
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[126])) = bz
	goto bw
bx:
	m.StepsLeft = b - 1
	lm = Fn9997(m, 25257869, 5)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		d = bz
		e = S
		f = j
		g = 37
		goto a
	}
	c7 = lm
	goto by
bz:
	*(*int32)(unsafe.Add(a, _consts[127])) = c7
	goto bA
}
func Fn11700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var J, ap, aq, ar, as, at, au, av, K, aw, ax, ay, az, aA, aB, aC int32
	var L, aD, aE, N, d, aF, aG, aH, B, O, P, aI, aJ, C, Q, aK int32
	var aL, aM, aN, j, aO, i, D, aP, E, k, R, S, T, f, aQ, g int32
	var aR, aS, U, u, aT, v, aU, w, aV, aW, r, aX, aY, V, W, X int32
	var s, aZ, Y, F, Z, x, a0, y, a1, aa, l, a2, a3, n, a4, a5 int32
	var ab, ac, z, a6, ad, ae, o, a7, a8, G, H, A, af, t, a9, ba int32
	var ag, p, bb, h, bc, ah, ai, bd, be, bf, bg, bh, bi, bj, aj, bk int32
	var bl, bm, bn, bo, bp, bq, ak, br, bs, q, I, bt, al, bu, bv, bw int32
	var bx, by, bz, bA, bB, am, bC, bD, bE, bF, bG, bH, bI, c, bJ, an int32
	var b, bK, bL, bM, bN, bO, bP, ao, bQ, bR, bS, bT, bU int32
	_ = bu
	J = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	K = J
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	L = J
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	N = l0
	d = K
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
j:
	bc = m.G1
	ah = 0
	if base.B2i32(bc == ah)|base.B2i32(L == ah) != 0 {
		goto k
	}
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	c = d
b:
	bJ = m.G1
	if bJ != 0 {
		goto n
	}
	an = 0
o:
	b = an
a:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	K = av
	goto d
q:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + ao
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = d
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ao
	m.StepsLeft = e
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	L = aC
	goto f
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	N = aE
	d = 0
	goto h
i:
	switch N {
	case 0, 1:
		b = d
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	default:
	}
	goto j
B:
	if l2 <= 0 {
		c = d
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = base.I32_extend8_s(ag)
	bb = base.B2i32(0 <= p)
	if 0 <= p {
		c = bb
		goto b
	}
	h = 1
	if l2 == h {
		goto C
	}
D:
	if l2 != 1 {
		c = h
		goto b
	}
	if uint32((p+80)&255) < 72 {
		b = h
		goto a
	}
	if uint32((p+127)&255) < 32 {
		b = h
		goto a
	}
	if uint32((p+88)&255) < 87 {
		b = h
		goto a
	}
	switch ag - 161 {
	case 0, 1, 2, 3, 4, 5, 6, 87, 88, 89, 90, 91, 92, 93:
		b = h
		goto a
	default:
		c = h
		goto b
	}
A:
	if l2 <= 0 {
		c = d
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= G {
		c = G
		goto b
	}
	H = G + 127
	A = 1
	if base.B2i32(l2 == A)&base.B2i32(uint32(H&255) < 126) != 0 {
		b = A
		goto a
	}
	if l2 == 1 {
		goto E
	}
	af = base.B2i32(3 < uint32(l2))
	if 3 < uint32(l2) {
		c = af
		goto b
	}
	if 125 < uint32(H&255) {
		c = af
		goto b
	}
	t = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if 9 < uint32((a9-48)&255) {
		c = t
		goto b
	}
	if l2 != 3 {
		b = t
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if 126 <= uint32((ba+127)&255) {
		c = t
		goto b
	}
	b = t
	goto a
z:
	if l2 <= 0 {
		c = d
		goto b
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	a6 = base.B2i32(0 <= z)
	if 0 <= z {
		c = a6
		goto b
	}
	ad = 1
	if l2 == ad {
		goto F
	}
G:
	ae = base.B2i32(3 < uint32(l2))
	if 3 < uint32(l2) {
		c = ae
		goto b
	}
	if z != -114 {
		c = ae
		goto b
	}
	o = 1
	if l2 == o {
		b = o
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 15 < uint32((a7+95)&255) {
		c = o
		goto b
	}
	if l2 != 3 {
		b = o
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if 94 <= uint32((a8+95)&255) {
		c = o
		goto b
	}
	b = o
	goto a
y:
	if l2 <= 0 {
		c = d
		goto b
	}
	ab = 0
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if ab <= ac {
		b = ab
		goto a
	}
	b = base.B2i32(l2 == 1) & base.B2i32(uint32((ac+95)&255) < 94)
	goto a
x:
	if l2 <= 0 {
		c = d
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = base.I32_extend8_s(X)
	aZ = base.B2i32(0 <= s)
	if 0 <= s {
		c = aZ
		goto b
	}
	Y = 1
	if l2 == Y {
		goto H
	}
I:
	F = base.B2i32(2 < uint32(l2))
	if F == 0 {
		goto J
	}
	if l2 != 3 {
		c = F
		goto b
	}
	aa = F
K:
	switch X - 156 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		c = aa
		goto b
	}
w:
	if l2 <= 0 {
		c = d
		goto b
	}
	V = 0
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if V <= W {
		b = V
		goto a
	}
	b = base.B2i32(l2 == 1) & base.B2i32(uint32((W+127)&255) < 126)
	goto a
v:
	if l2 <= 0 {
		c = d
		goto b
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	aQ = base.B2i32(0 <= f)
	if 0 <= f {
		c = aQ
		goto b
	}
	g = 1
	if l2 == g {
		goto N
	}
O:
	if uint32(l2) <= 2 {
		goto P
	}
	w = base.B2i32(5 < uint32(l2))
	if 5 < uint32(l2) {
		c = w
		goto b
	}
	if f != -19 {
		c = w
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if aV&240 != 160 {
		c = w
		goto b
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l1+2))))
	if -65 < aW {
		c = w
		goto b
	}
	r = 1
	if l2 == 3 {
		b = r
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aX != 237 {
		c = r
		goto b
	}
	if l2 != 5 {
		b = r
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if aY&240 != 176 {
		c = r
		goto b
	}
	b = r
	goto a
u:
	if l2 <= 0 {
		c = d
		goto b
	}
	S = 0
	T = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if S <= T {
		b = S
		goto a
	}
	b = base.B2i32(l2 == 1) & base.B2i32(uint32((T+95)&255) < 94)
	goto a
t:
	if l2 <= 0 {
		c = d
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= E {
		c = d
		goto b
	}
	k = 1
	R = E + 127
	if base.B2i32(l2 == k)&base.B2i32(uint32(R&255) < 31) != 0 {
		b = k
		goto a
	}
	if l2 != 1 {
		c = k
		goto b
	}
	if uint32(R&255) < 31 {
		b = k
		goto a
	}
	if 29 <= uint32((E+32)&255) {
		c = k
		goto b
	}
	b = k
	goto a
s:
	if l2 <= 0 {
		c = d
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.I32_extend8_s(aN)
	aO = base.B2i32(0 <= j)
	if 0 <= j {
		c = aO
		goto b
	}
	i = 1
	if base.B2i32(l2 == i)&base.B2i32(j == -114) != 0 {
		b = i
		goto a
	}
	if l2 == 1 {
		goto Q
	}
	if 2 < uint32(l2) {
		c = i
		goto b
	}
	if j != -113 {
		c = i
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32((aP+95)&255) < 94 {
		b = i
		goto a
	}
	c = i
	goto b
r:
	if uint32(l2-4) < 4294967293 {
		b = 0
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[128]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[129]))))
	O = base.B2i32(1 < uint32(B))
	if uint32(B) < 2 {
		b = O
		goto a
	}
	if l2 == 1 {
		b = O
		goto a
	}
	P = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+P))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[128]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+B<<4)+uint32(_consts[129]))))
	Q = base.B2i32(uint32(P) < uint32(C))
	if uint32(C) < 2 {
		b = Q
		goto a
	}
	if l2 == 2 {
		b = Q
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[128]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+C<<4)+uint32(_consts[129]))))
	b = base.B2i32(1 < uint32(aM))
	goto a
Q:
	if uint32((j+95)&255) < 94 {
		b = i
		goto a
	}
	D = j + 113
	if 25 <= uint32(D&255) {
		c = D
		goto b
	}
	b = int32(base.Ui32(int32(26214401)) >> (uint(D) % 32))
	goto a
N:
	if uint32((f+62)&255) < 30 {
		b = g
		goto a
	}
	goto O
P:
	if f == -32 {
		goto R
	}
	if uint32((f+31)&255) <= 11 {
		goto S
	}
	U = base.B2i32(f != -19)
	if U == 0 {
		goto T
	}
	if f&-2 != -18 {
		c = U
		goto b
	}
	v = 1
	if l2 == v {
		b = v
		goto a
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l1+1))))
	if -64 <= aU {
		c = v
		goto b
	}
	b = v
	goto a
R:
	if l2 == 1 {
		b = g
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if aR&224 != 160 {
		c = g
		goto b
	}
	b = g
	goto a
S:
	if l2 == 1 {
		b = g
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(l1+1))))
	if -64 <= aS {
		c = g
		goto b
	}
	b = g
	goto a
T:
	u = 1
	if l2 == u {
		b = u
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l1+1))))
	if -80 <= aT {
		c = u
		goto b
	}
	b = u
	goto a
H:
	if uint32((s+127)&255) < 15 {
		b = Y
		goto a
	}
	goto I
J:
	Z = base.B2i32(9 < uint32((s+112)&255))
	if Z == 0 {
		goto U
	}
	if s&-2 != -102 {
		aa = Z
		goto K
	}
	y = 1
	if l2 == y {
		b = y
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if a1&240 != 224 {
		c = y
		goto b
	}
	b = y
	goto a
U:
	x = 1
	if l2 == x {
		b = x
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(a0) <= 159 {
		c = x
		goto b
	}
	b = x
	goto a
M:
	n = 1
	if l2 == n {
		b = n
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 9 < uint32((a4+11)&255) {
		c = n
		goto b
	}
	if uint32(l2) < 3 {
		b = n
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if uint32(a5) <= 159 {
		c = n
		goto b
	}
	b = n
	goto a
L:
	l = 1
	if l2 == l {
		b = l
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 4 < uint32((a2+16)&255) {
		c = l
		goto b
	}
	if uint32(l2) < 3 {
		b = l
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if uint32(a3) <= 159 {
		c = l
		goto b
	}
	b = l
	goto a
F:
	if uint32((z+95)&255) < 94 {
		b = ad
		goto a
	}
	goto G
E:
	if 126 <= uint32(H&255) {
		c = A
		goto b
	}
	b = A
	goto a
C:
	if uint32((p+95)&255) < 9 {
		b = h
		goto a
	}
	goto D
k:
	ai = 0
	bd = m.G1
	if bd == 2 {
		goto V
	}
	aj = ai
W:
	bk = m.G1
	if bk == 2 {
		goto X
	}
	ak = ai
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	I = aj
aa:
	bt = m.G1
	al = 0
	if base.B2i32(bt == al)|base.B2i32(ak == al) != 0 {
		goto ab
	}
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
ae:
	bH = m.G1
	if bH == 1 {
		goto q
	}
	goto l
V:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto W
af:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + am
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = I
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + am
	goto ae
X:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ak = bq
	goto Y
Z:
	bs = m.G0
	q = bs - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 995
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25223743
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25299454
	*(*int32)(unsafe.Add(a, uint32(q))) = 25373835
	I = q
	goto aa
ab:
	m.StepsLeft = e - 1
	bu = Fn12680(m, 28479440, 25402732, I)
	a = m.M
	e = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = e - 1
	Fn12533(m)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	an = c
	goto o
p:
	m.StepsLeft = e
	return b & 1
}
func Fn12074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, ee, ef, eg, eh, ei, l, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, aP, b, f, aw, cC, bv, cD, bw, bx, by, n int32
	var o, bz, bA, ex, ey, ez, eA, eB, eC, eD, i, eE, eF, cE, aQ, d int32
	var eG, bB, eH, eI, aR, aS, aT, aU, bC, eJ, cF, eK, cG, ax, cH, E int32
	var aV, eL, eM, cI, eN, eO, ay, j, g, h, eP, cJ, eQ, eR, aj, eS int32
	var cK, eT, eU, k, eV, eW, eX, e, eY, cL, p, bD, eZ, e0, e1, e2 int32
	var cM, e3, cN, I, az, e4, cO, e5, e6, e7, aA, aB, aC, aD, e8, cP int32
	var e9, fa, bE, bF, bG, bH, fb, cQ, fc, fd, aW, aX, aY, aE, aF, fe int32
	var ff, fg, cR, fh, cS, fi, aZ, a0, a1, fj, a2, fk, fl, fm, fn, fo int32
	var ak, fp, fq, fr, fs, ft, fu, a3, bI, bJ, bK, bL, cT, fv, fw, fx int32
	var fy, fz, fA, fB, cU, fC, cV, W, cW, fD, fE, bM, cX, cY, a4, fF int32
	var cZ, fG, fH, c0, X, fI, fJ, fK, fL, fM, fN, fO, fP, al, fQ, fR int32
	var fS, c1, fT, c2, J, aG, aH, aI, Y, Z, fU, c3, fV, c4, fW, bN int32
	var fX, fY, fZ, aJ, aK, aL, aM, f0, a5, f1, f2, f3, f4, f5, O, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, a6, bO, bP, bQ, bR, bS, bT, c5, ge int32
	var gf, gg, gh, gi, gj, gk, c6, gl, c7, aa, c8, gm, gn, bU, c9, da int32
	var a7, gp, db, gq, gr, dc, K, gs, gt, gu, gv, gw, gx, gy, gz, P int32
	var gA, gB, gC, dd, gD, bV, gE, F, bW, bX, Q, am, an, ao, gF, R int32
	var gG, de, gH, df, gI, gJ, a8, a9, ba, aN, aO, gK, gL, gM, dg, gN int32
	var dh, gO, bb, bc, bd, gP, be, gQ, gR, gS, gT, gU, ap, gV, gW, gX int32
	var gY, gZ, g0, bf, bY, bZ, b0, b1, di, g1, g2, g3, g4, g5, g6, g7 int32
	var dj, g8, dk, ab, dl, g9, ha, b2, dm, dn, bg, hb, do, hc, hd, dp int32
	var ac, he, hf, hg, hh, hi, hj, hk, hl, aq, hm, hn, ho, dq, hp, dr int32
	var H, ad, ae, L, af, S, T, hq, ds, hr, dt, hs, b3, ht, hu, hv int32
	var bh, bi, bj, bk, hw, bl, hx, hy, hz, hA, hB, U, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, bm, b4, b5, b6, b7, b8, b9, du, hK, hL, hM, hN int32
	var hO, hP, hQ, dv, hR, dw, ag, dx, hS, hT, ca, dy, dz, bn, hU, dA int32
	var hV, hW, dB, N, hX, hY, hZ, h0, h1, h2, h3, h4, V, h5, h6, h7 int32
	var dC, h8, dD, ar, cb, cc, cd, ce, cf, cg, h9, bo, ch, ia, dE, ib int32
	var dF, ic, dG, bp, bq, br, ci, id, bs, ie, ig, ih, ii, ij, as, ik int32
	var il, im, in, io, ip, bt, cj, ck, cl, cm, dH, iq, ir, is, it, iu int32
	var iv, iw, dI, ix, dJ, ah, dK, iy, iz, cn, dL, dM, bu, iA, dN, iB int32
	var iC, dO, ai, iD, iE, iF, iG, iH, iI, iJ, iK, at, iL, iM, iN, dP int32
	var iO, dQ, dR, dS, co, dT, cp, iP, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, iQ, dU, iR, iS, iT, iU, iV, iW, iX, dV, iY, iZ, i0, i1 int32
	var i2, i3, i4, dW, i5, i6, au, cA, i7, dX, i8, i9, ja, jb, jc, jd int32
	var je, jf, dY, jg, jh, ji, jj, jk, jl, jm, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, jn, d9, jo, jp, jq, jr, js, jt, ju, ea, jv, jw int32
	var jx, jy, jz, jA, jB, eb, jC, jD, av, cB, jE, ec, jF, jG, jH, jI int32
	var jJ, jK, jL, jM, ed, jN, jO, jP, jQ, jR, jS, jT, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, jU, jV, jW, jX, jY, jZ, D int32
	var j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int64
	_, _ = i8, jF
	G = 0
	ee = m.G1
	if ee == 2 {
		goto q
	}
	aP = l0
	b = l1
	f = l2
	aw = l3
	cC = G
	bv = G
	cD = G
	bw = G
	bx = G
	by = G
	n = G
	o = G
	bz = G
	bA = G
r:
	ex = m.G1
	if ex == 2 {
		goto s
	}
	i = G
t:
	eE = m.G1
	if eE == 0 {
		goto u
	}
	aQ = cC
	d = cD
v:
	eG = m.G1
	if eG == 0 {
		goto w
	}
	aR = aQ
	aS = bv
	aT = bw
	aU = bx
	bC = by
x:
	eJ = m.G1
	cF = 0
	if base.B2i32(eJ == cF)|base.B2i32(i == cF) != 0 {
		goto y
	}
z:
	cG = aR
	ax = aS
	cH = aT
	E = aU
	aV = bC
A:
	eL = m.G1
	if eL == 0 {
		goto B
	}
	ay = cG
	j = cH
	g = bz
	h = bA
C:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
E:
	eR = m.G1
	if eR != 0 {
		goto F
	}
	aj = (aw + 1) & 65535
G:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	k = aV
I:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	e = aj
K:
	eY = m.G1
	if eY == 0 {
		goto L
	}
	p = ay
	bD = ax
M:
	eZ = m.G1
	if eZ == 0 {
		goto N
	}
	I = p
	az = bD
O:
	e4 = m.G1
	if e4 == 0 {
		goto P
	}
	aA = I
	aB = az
	aC = E
	aD = n
Q:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	fa = m.G1
	if fa == 0 {
		J = e
		aG = aA
		aH = aB
		aI = aC
		Y = aD
		Z = o
		goto c
	}
	bE = aA
	bF = aB
	bG = aC
	bH = aD
d:
	fb = m.G1
	if fb == 0 {
		goto T
	}
	aW = bE
	aX = bF
	aY = bG
	aE = bH
	aF = o
U:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	fg = m.G1
	if fg == 0 {
		goto X
	}
	aZ = aW
	a0 = aX
	a1 = aY
Y:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	c2 = e
aa:
	J = c2
	aG = aZ
	aH = a0
	aI = a1
	Y = aE
	Z = aF
c:
	fU = m.G1
	if fU == 0 {
		goto ab
	}
	aJ = aG
	aK = aH
	aL = j
	aM = aI
ac:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 7) != 0 {
		goto ad
	}
	bV = J
ae:
	gE = m.G1
	if gE == 0 {
		ar = bV
		cb = aJ
		cc = aK
		cd = aL
		ce = aM
		cf = Y
		cg = Z
		goto af
	}
	F = bV
	bW = aJ
	bX = aK
	Q = aL
	am = aM
	an = Y
	ao = Z
e:
	gF = m.G1
	if gF == 0 {
		goto ag
	}
	a8 = bW
	a9 = bX
	ba = am
	aN = an
	aO = ao
ah:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
aj:
	gM = m.G1
	if gM == 0 {
		goto ak
	}
	bb = a8
	bc = a9
	bd = ba
al:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(i == 9) != 0 {
		goto am
	}
	dr = F
an:
	H = dr
	ad = bb
	ae = bc
	L = Q
	af = bd
	S = aN
	T = aO
b:
	hq = m.G1
	if hq == 0 {
		goto ao
	}
	bh = ad
	bi = ae
	bj = L
	bk = af
ap:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 10) != 0 {
		goto aq
	}
	dD = H
ar:
	ar = dD
	cb = bh
	cc = bi
	cd = bj
	ce = bk
	cf = S
	cg = T
af:
	h9 = m.G1
	if h9 == 0 {
		goto as
	}
	bo = f
	ch = k
at:
	ia = m.G1
	if ia == 0 {
		goto au
	}
	bp = b
	bq = bo
	br = cb
	ci = ch
av:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(i == 11) != 0 {
		goto aw
	}
	dQ = ar
ax:
	dR = bp
	dS = bq
	co = dQ
	dT = br
	cp = ci
ay:
	iP = m.G1
	if iP == 0 {
		goto az
	}
	cq = dR
	cr = dS
	cs = co
	ct = dT
	cu = cc
	cv = cd
	cw = ce
	cx = cp
	cy = cf
	cz = cg
aA:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(i == 12) != 0 {
		goto aB
	}
aC:
	jm = m.G1
	if jm == 0 {
		goto aD
	}
	dZ = cq
	d0 = cr
	d1 = cs
	d2 = ct
	d3 = cu
	d4 = cv
	d5 = cw
	d6 = cx
	d7 = cy
	d8 = cz
aE:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(i == 13) != 0 {
		goto aF
	}
aG:
	jT = m.G1
	if jT == 0 {
		goto aH
	}
	m.StepsLeft = c
	return
q:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 56
	ei = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	ek = *(*int32)(unsafe.Add(a, uint32(l)+8))
	el = *(*int32)(unsafe.Add(a, uint32(l)+12))
	em = *(*int32)(unsafe.Add(a, uint32(l)+16))
	en = *(*int32)(unsafe.Add(a, uint32(l)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+32))
	er = *(*int32)(unsafe.Add(a, uint32(l)+36))
	es = *(*int32)(unsafe.Add(a, uint32(l)+40))
	et = *(*int32)(unsafe.Add(a, uint32(l)+44))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+52))
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = ej
	b = ew
	f = ek
	aw = el
	cC = em
	bv = en
	cD = eo
	bw = ep
	bx = eq
	by = er
	n = es
	o = et
	bz = eu
	bA = ev
	goto r
a:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = C
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = B
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 56
	m.StepsLeft = c
	return
s:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	i = eD
	goto t
u:
	eF = m.G0
	cE = eF - 80
	m.G0 = cE
	aQ = base.B2i32(f == 2)
	d = cE
	goto v
w:
	if aQ != 0 {
		cG = aQ
		ax = bv
		cH = bw
		E = bx
		aV = by
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+200)))
	eH = *(*int32)(unsafe.Add(a, uint32(b+172)))
	eI = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aR = b + 4
	aS = b + 276
	aT = eI - bB
	aU = bB - eH
	bC = bB
	goto x
y:
	m.StepsLeft = c - 1
	Fn11682(m, aR, aS, aU, aT, 266)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		q = b
		r = f
		s = aw
		t = aR
		u = aS
		v = aT
		w = aU
		x = bC
		y = n
		z = o
		A = bz
		B = bA
		C = 0
		goto a
	}
	goto z
B:
	eM = *(*int32)(unsafe.Add(a, uint32(b+204)))
	cI = b + 196
	eN = *(*int32)(unsafe.Add(a, uint32(cI)))
	eO = *(*int32)(unsafe.Add(a, uint32(b+200)))
	ay = cI
	j = eO
	g = eM
	h = eN
	goto C
D:
	m.StepsLeft = c - 1
	Fn11987(m, b)
	a = m.M
	c = m.StepsLeft
	cJ = 1
	eQ = m.G1
	if eQ == cJ {
		q = b
		r = f
		s = aw
		t = ay
		u = ax
		v = j
		w = E
		x = aV
		y = n
		z = o
		A = g
		B = h
		C = cJ
		goto a
	}
	goto E
F:
	aj = aw
	goto G
H:
	cK = 1
	m.StepsLeft = c - 1
	eT = Fn12165(m, b, cK, aj)
	a = m.M
	c = m.StepsLeft
	eU = m.G1
	if eU == cK {
		q = b
		r = f
		s = aj
		t = ay
		u = ax
		v = j
		w = E
		x = aV
		y = n
		z = o
		A = g
		B = h
		C = 2
		goto a
	}
	k = eT
	goto I
J:
	m.StepsLeft = c - 1
	eW = Fn12165(m, b, 0, aj)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		q = b
		r = f
		s = aj
		t = ay
		u = ax
		v = j
		w = E
		x = k
		y = n
		z = o
		A = g
		B = h
		C = 3
		goto a
	}
	e = eW
	goto K
L:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	p = cL
	bD = base.B2i32(86 < uint32(cL))
	goto M
N:
	if bD == 0 {
		goto aI
	}
	e2 = base.B2i32(p == 87)
	if p == 87 {
		F = e
		bW = p
		bX = e2
		Q = j
		am = E
		an = n
		ao = o
		goto e
	}
	cM = base.B2i32(p == 144)
	if p == 144 {
		F = e
		bW = p
		bX = cM
		Q = j
		am = E
		an = n
		ao = o
		goto e
	}
	e3 = base.B2i32(p != 112)
	if p != 112 {
		H = e
		ad = e3
		ae = cM
		L = j
		af = E
		S = n
		T = o
		goto b
	}
f:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	I = cN
	az = cN - 51
	goto O
aI:
	e0 = base.B2i32(p == 10)
	if p == 10 {
		goto f
	}
	e1 = base.B2i32(p == 63)
	if p == 63 {
		goto f
	}
	H = e
	ad = e1
	ae = e0
	L = j
	af = E
	S = n
	T = o
	goto b
P:
	switch az {
	case 0, 12:
		J = e
		aG = I
		aH = az
		aI = E
		Y = n
		Z = o
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		bE = I
		bF = az
		bG = E
		bH = n
		goto d
	default:
	}
	cO = base.B2i32(I == 10)
	if I == 10 {
		J = e
		aG = I
		aH = cO
		aI = E
		Y = n
		Z = o
		goto c
	}
	e5 = base.B2i32(I != 112)
	if I != 112 {
		bE = e5
		bF = cO
		bG = E
		bH = n
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aA = b + 4
	aB = b + 276
	aC = e6
	aD = e7
	goto Q
R:
	cP = 1
	m.StepsLeft = c - 1
	Fn11682(m, aA, aB, aC, aD, cP)
	a = m.M
	c = m.StepsLeft
	e9 = m.G1
	if e9 == cP {
		q = b
		r = f
		s = e
		t = aA
		u = aB
		v = j
		w = aC
		x = k
		y = aD
		z = o
		A = g
		B = h
		C = 4
		goto a
	}
	goto S
T:
	cQ = e + 8
	fc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fd = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aW = cQ
	aX = b + 4
	aY = b + 276
	aE = fc
	aF = fd
	goto U
V:
	m.StepsLeft = c - 1
	Fn11682(m, aX, aY, aE, aF, 0)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		q = b
		r = f
		s = e
		t = aW
		u = aX
		v = j
		w = aY
		x = k
		y = aE
		z = aF
		A = g
		B = h
		C = 5
		goto a
	}
	goto W
X:
	cR = b + 28
	fh = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fh + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	j3 = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j3
	aZ = d + 48
	a0 = cS
	a1 = fi
	goto Y
Z:
	a2 = 0
	fk = m.G1
	if fk == 2 {
		goto aJ
	}
	a3 = a1
	bI = a0
	bJ = a2
	bK = aZ
	bL = e
	cT = a2
aK:
	fv = m.G1
	if fv == 2 {
		goto aL
	}
	cU = a2
aM:
	fC = m.G1
	if fC == 0 {
		goto aN
	}
	W = cT
	cW = a2
aO:
	fD = m.G1
	if fD == 0 {
		goto aP
	}
aQ:
	fF = m.G1
	cZ = 0
	if base.B2i32(fF == cZ)|base.B2i32(cU == cZ) != 0 {
		goto aR
	}
	c0 = W
aS:
	X = c0
aT:
	fI = m.G1
	if fI == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fT = m.G1
	if fT == 1 {
		q = b
		r = f
		s = e
		t = aZ
		u = a0
		v = j
		w = a1
		x = k
		y = aE
		z = aF
		A = g
		B = h
		C = 6
		goto a
	}
	c2 = c1
	goto aa
aJ:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 24
	fo = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(ak)))
	fq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a3 = fp
	bI = fu
	bJ = fq
	bK = fr
	bL = fs
	cT = ft
	goto aK
aV:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = W
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 24
	c1 = 0
	goto g
aL:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cU = fB
	goto aM
aN:
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = cV
	cW = base.B2i32(cV == 0)
	goto aO
aP:
	if cW != 0 {
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(W+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(W+8)))
	cX = fE - bM
	cY = W + bM
	a4 = (-12 - cY) & 3
	if uint32(cX) < uint32(a4) {
		goto h
	}
	if !(uint32(cX-a4) < 20) {
		*(*int32)(unsafe.Add(a, uint32(W+8))) = a4 + bM + 20
		X = a4 + (cY + 12)
		goto aT
	}
h:
	goto aQ
aR:
	m.StepsLeft = c - 1
	fG = Fn11616(m, a3, 20, 4)
	a = m.M
	c = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto aV
	}
	c0 = fG
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bI
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(bJ)
	fJ = 51
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(fJ)
	j4 = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = j4
	c1 = X
	goto g
ab:
	if h != 76 {
		cq = b
		cr = f
		cs = J
		ct = aG
		cu = aH
		cv = j
		cw = aI
		cx = k
		cy = Y
		cz = Z
		goto aA
	}
	c3 = b + 28
	fV = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = fV + 1
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g - j
	fW = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bN = j - fW
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bN
	fX = *(*int32)(unsafe.Add(a, uint32(J+12)))
	fY = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fX + fY - bN
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	j5 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j6
	aJ = c4
	aK = d + 40
	aL = fZ
	aM = d + 32
	goto ac
ad:
	a5 = 0
	f1 = m.G1
	if f1 == 2 {
		goto aW
	}
	a6 = aL
	bO = aJ
	bP = a5
	bQ = aK
	bR = k
	bS = J
	bT = aM
	c5 = a5
aX:
	ge = m.G1
	if ge == 2 {
		goto aY
	}
	c6 = a5
aZ:
	gl = m.G1
	if gl == 0 {
		goto a0
	}
	aa = c5
	c8 = a5
a1:
	gm = m.G1
	if gm == 0 {
		goto a2
	}
a3:
	gp = m.G1
	db = 0
	if base.B2i32(gp == db)|base.B2i32(c6 == db) != 0 {
		goto a4
	}
	dc = aa
a5:
	K = dc
a6:
	gs = m.G1
	if gs == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gD = m.G1
	if gD == 1 {
		q = b
		r = f
		s = J
		t = aJ
		u = aK
		v = aL
		w = aM
		x = k
		y = Y
		z = Z
		A = g
		B = h
		C = 7
		goto a
	}
	bV = dd
	goto ae
aW:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 32
	f5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(O)))
	f7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(O)+24))
	gc = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a6 = f6
	bO = gd
	bP = f7
	bQ = f8
	bR = f9
	bS = ga
	bT = gb
	c5 = gc
	goto aX
a8:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a6
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = aa
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 32
	dd = 0
	goto i
aY:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	c6 = gk
	goto aZ
a0:
	c7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	aa = c7
	c8 = base.B2i32(c7 == 0)
	goto a1
a2:
	if c8 != 0 {
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	c9 = gn - bU
	da = aa + bU
	a7 = (-12 - da) & 3
	if uint32(c9) < uint32(a7) {
		goto j
	}
	if !(uint32(c9-a7) < 32) {
		*(*int32)(unsafe.Add(a, uint32(aa+8))) = a7 + bU + 32
		K = a7 + (da + 12)
		goto a6
	}
j:
	goto a3
a4:
	m.StepsLeft = c - 1
	gq = Fn11616(m, a6, 32, 4)
	a = m.M
	c = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto a8
	}
	dc = gq
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bO
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(bP)
	gt = 1
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(gt)
	j7 = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = j8
	dd = K
	goto i
ag:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	gG = base.B2i32(R == 51)
	if R == 51 {
		H = F
		ad = R
		ae = gG
		L = Q
		af = am
		S = an
		T = ao
		goto b
	}
	de = base.B2i32(R == 87)
	if R == 87 {
		H = F
		ad = R
		ae = de
		L = Q
		af = am
		S = an
		T = ao
		goto b
	}
	gH = base.B2i32(R == 144)
	if R == 144 {
		H = F
		ad = gH
		ae = de
		L = Q
		af = am
		S = an
		T = ao
		goto b
	}
	df = F + 8
	gI = *(*int32)(unsafe.Add(a, uint32(df)))
	gJ = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a8 = df
	a9 = b + 4
	ba = b + 276
	aN = gI
	aO = gJ
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn11682(m, a9, ba, aN, aO, 0)
	a = m.M
	c = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		q = b
		r = f
		s = F
		t = a8
		u = a9
		v = Q
		w = ba
		x = k
		y = aN
		z = aO
		A = g
		B = h
		C = 8
		goto a
	}
	goto aj
ak:
	dg = b + 28
	gN = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = gN + 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	gO = *(*int32)(unsafe.Add(a, uint32(b)))
	j9 = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = j9
	bb = d + 56
	bc = dh
	bd = gO
	goto al
am:
	be = 0
	gQ = m.G1
	if gQ == 2 {
		goto a9
	}
	bf = bd
	bY = bc
	bZ = be
	b0 = bb
	b1 = F
	di = be
ba:
	g1 = m.G1
	if g1 == 2 {
		goto bb
	}
	dj = be
bc:
	g8 = m.G1
	if g8 == 0 {
		goto bd
	}
	ab = di
	dl = be
be:
	g9 = m.G1
	if g9 == 0 {
		goto bf
	}
bg:
	hb = m.G1
	do = 0
	if base.B2i32(hb == do)|base.B2i32(dj == do) != 0 {
		goto bh
	}
	dp = ab
bi:
	ac = dp
bj:
	he = m.G1
	if he == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hp = m.G1
	if hp == 1 {
		q = b
		r = f
		s = F
		t = bb
		u = bc
		v = Q
		w = bd
		x = k
		y = aN
		z = aO
		A = g
		B = h
		C = 9
		goto a
	}
	dr = dq
	goto an
a9:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 24
	gU = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(ap)))
	gW = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bf = gV
	bY = g0
	bZ = gW
	b0 = gX
	b1 = gY
	di = gZ
	goto ba
bl:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bf
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = ab
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 24
	dq = 0
	goto k
bb:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	dj = g7
	goto bc
bd:
	dk = *(*int32)(unsafe.Add(a, uint32(bf)))
	ab = dk
	dl = base.B2i32(dk == 0)
	goto be
bf:
	if dl != 0 {
		goto l
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	dm = ha - b2
	dn = ab + b2
	bg = (-12 - dn) & 3
	if uint32(dm) < uint32(bg) {
		goto l
	}
	if !(uint32(dm-bg) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ab+8))) = bg + b2 + 20
		ac = bg + (dn + 12)
		goto bj
	}
l:
	goto bg
bh:
	m.StepsLeft = c - 1
	hc = Fn11616(m, bf, 20, 4)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bl
	}
	dp = hc
	goto bi
bk:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bY
	*(*uint16)(unsafe.Add(a, uint32(ac)+2)) = uint16(bZ)
	hf = 51
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(hf)
	ka = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ka
	dq = ac
	goto k
ao:
	if h != 76 {
		dZ = b
		d0 = f
		d1 = H
		d2 = ad
		d3 = ae
		d4 = L
		d5 = af
		d6 = k
		d7 = S
		d8 = T
		goto aE
	}
	ds = b + 28
	hr = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = hr + 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g - L
	hs = *(*int32)(unsafe.Add(a, uint32(b+172)))
	b3 = L - hs
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = b3
	ht = *(*int32)(unsafe.Add(a, uint32(H+12)))
	hu = *(*int32)(unsafe.Add(a, uint32(H+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ht + hu - b3
	hv = *(*int32)(unsafe.Add(a, uint32(b)))
	kb = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = kc
	bh = dt
	bi = d + 24
	bj = hv
	bk = d + 16
	goto ap
aq:
	bl = 0
	hx = m.G1
	if hx == 2 {
		goto bm
	}
	bm = bj
	b4 = bh
	b5 = bl
	b6 = bi
	b7 = k
	b8 = H
	b9 = bk
	du = bl
bn:
	hK = m.G1
	if hK == 2 {
		goto bo
	}
	dv = bl
bp:
	hR = m.G1
	if hR == 0 {
		goto bq
	}
	ag = du
	dx = bl
br:
	hS = m.G1
	if hS == 0 {
		goto bs
	}
bt:
	hU = m.G1
	dA = 0
	if base.B2i32(hU == dA)|base.B2i32(dv == dA) != 0 {
		goto bu
	}
	dB = ag
bv:
	N = dB
bw:
	hX = m.G1
	if hX == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h8 = m.G1
	if h8 == 1 {
		q = b
		r = f
		s = H
		t = bh
		u = bi
		v = bj
		w = bk
		x = k
		y = S
		z = T
		A = g
		B = h
		C = 10
		goto a
	}
	dD = dC
	goto ar
bm:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 32
	hB = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(U)))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(U)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(U)+24))
	hI = *(*int32)(unsafe.Add(a, uint32(U)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bm = hC
	b4 = hJ
	b5 = hD
	b6 = hE
	b7 = hF
	b8 = hG
	b9 = hH
	du = hI
	goto bn
by:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = ag
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 32
	dC = 0
	goto m
bo:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	dv = hQ
	goto bp
bq:
	dw = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = dw
	dx = base.B2i32(dw == 0)
	goto br
bs:
	if dx != 0 {
		goto n
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	dy = hT - ca
	dz = ag + ca
	bn = (-12 - dz) & 3
	if uint32(dy) < uint32(bn) {
		goto n
	}
	if !(uint32(dy-bn) < 32) {
		*(*int32)(unsafe.Add(a, uint32(ag+8))) = bn + ca + 32
		N = bn + (dz + 12)
		goto bw
	}
n:
	goto bt
bu:
	m.StepsLeft = c - 1
	hV = Fn11616(m, bm, 32, 4)
	a = m.M
	c = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		goto by
	}
	dB = hV
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b4
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(b5)
	hY = 2
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(hY)
	kd = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = ke
	dC = N
	goto m
as:
	bo = base.B2i32(f == 2)
	ch = 9
	goto at
au:
	if bo != 0 {
		dR = b
		dS = bo
		co = ar
		dT = cb
		cp = ch
		goto ay
	}
	dE = b + 28
	ib = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = ib + 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	ic = *(*int32)(unsafe.Add(a, uint32(b)))
	dG = 8
	kf = *(*int64)(unsafe.Add(a, uint32(ar+dG)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kf
	bp = ic
	bq = dF
	br = d + dG
	ci = 0
	goto av
aw:
	bs = 0
	ie = m.G1
	if ie == 2 {
		goto bz
	}
	bt = bp
	cj = bq
	ck = bs
	cl = br
	cm = ar
	dH = bs
bA:
	iq = m.G1
	if iq == 2 {
		goto bB
	}
	dI = bs
bC:
	ix = m.G1
	if ix == 0 {
		goto bD
	}
	ah = dH
	dK = bs
bE:
	iy = m.G1
	if iy == 0 {
		goto bF
	}
bG:
	iA = m.G1
	dN = 0
	if base.B2i32(iA == dN)|base.B2i32(dI == dN) != 0 {
		goto bH
	}
	dO = ah
bI:
	ai = dO
bJ:
	iD = m.G1
	if iD == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iO = m.G1
	if iO == 1 {
		q = bp
		r = bq
		s = ar
		t = br
		u = cc
		v = cd
		w = ce
		x = ci
		y = cf
		z = cg
		A = g
		B = h
		C = 11
		goto a
	}
	dQ = dP
	goto ax
bz:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 24
	ij = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(as)))
	il = *(*int32)(unsafe.Add(a, uint32(as)+8))
	im = *(*int32)(unsafe.Add(a, uint32(as)+12))
	in = *(*int32)(unsafe.Add(a, uint32(as)+16))
	io = *(*int32)(unsafe.Add(a, uint32(as)+20))
	ip = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bt = ik
	cj = ip
	ck = il
	cl = im
	cm = in
	dH = io
	goto bA
bL:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = ah
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 24
	dP = 0
	goto o
bB:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	dI = iw
	goto bC
bD:
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	ah = dJ
	dK = base.B2i32(dJ == 0)
	goto bE
bF:
	if dK != 0 {
		goto p
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	dL = iz - cn
	dM = ah + cn
	bu = (-12 - dM) & 3
	if uint32(dL) < uint32(bu) {
		goto p
	}
	if !(uint32(dL-bu) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ah+8))) = bu + cn + 20
		ai = bu + (dM + 12)
		goto bJ
	}
p:
	goto bG
bH:
	m.StepsLeft = c - 1
	iB = Fn11616(m, bt, 20, 4)
	a = m.M
	c = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto bL
	}
	dO = iB
	goto bI
bK:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cj
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(ck)
	iE = 51
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(iE)
	kg = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = kg
	dP = ai
	goto o
az:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aP))) = co
	m.G0 = d + 80
	m.StepsLeft = c
	return
aB:
	dU = 0
	iR = m.G1
	if iR == 2 {
		goto bM
	}
	dV = dU
bN:
	iY = m.G1
	if iY == 2 {
		goto bO
	}
	dW = dU
bP:
	i5 = m.G1
	if i5 == 0 {
		goto bQ
	}
	cA = dV
bR:
	i7 = m.G1
	dX = 0
	if base.B2i32(i7 == dX)|base.B2i32(dW == dX) != 0 {
		goto bS
	}
bT:
	ja = m.G1
	if ja == 0 {
		goto bU
	}
bV:
	jl = m.G1
	if jl == 1 {
		q = cq
		r = cr
		s = cs
		t = ct
		u = cu
		v = cv
		w = cw
		x = cx
		y = cy
		z = cz
		A = g
		B = h
		C = 12
		goto a
	}
	goto aC
bM:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dV = iX
	goto bN
bW:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dY = 4
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + dY
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = cA
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + dY
	goto bV
bO:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dW = i4
	goto bP
bQ:
	i6 = m.G0
	au = i6 - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 2380
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 25260880
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(au))) = 25310728
	cA = au
	goto bR
bS:
	m.StepsLeft = c - 1
	i8 = Fn12680(m, 28479440, 25402732, cA)
	a = m.M
	c = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto bW
	}
	goto bT
bU:
	m.StepsLeft = c - 1
	Fn12533(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	d9 = 0
	jo = m.G1
	if jo == 2 {
		goto bX
	}
	ea = d9
bY:
	jv = m.G1
	if jv == 2 {
		goto bZ
	}
	eb = d9
b0:
	jC = m.G1
	if jC == 0 {
		goto b1
	}
	cB = ea
b2:
	jE = m.G1
	ec = 0
	if base.B2i32(jE == ec)|base.B2i32(eb == ec) != 0 {
		goto b3
	}
b4:
	jH = m.G1
	if jH == 0 {
		goto b5
	}
b6:
	jS = m.G1
	if jS == 1 {
		q = dZ
		r = d0
		s = d1
		t = d2
		u = d3
		v = d4
		w = d5
		x = d6
		y = d7
		z = d8
		A = g
		B = h
		C = 13
		goto a
	}
	goto aG
bX:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	ea = ju
	goto bY
b7:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = 0
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	ed = 4
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + ed
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cB
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + ed
	goto b6
bZ:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	eb = jB
	goto b0
b1:
	jD = m.G0
	av = jD - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 2398
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 25260917
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(av))) = 25310728
	cB = av
	goto b2
b3:
	m.StepsLeft = c - 1
	jF = Fn12680(m, 28479440, 25402732, cB)
	a = m.M
	c = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto b7
	}
	goto b4
b5:
	m.StepsLeft = c - 1
	Fn12533(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, dq, dr, ds, dt, du, g, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, R, O, bv, at, b8, b9, ca, cb, au, av int32
	var aw, ax, ay, az, aA, dK, dL, dM, dN, dO, dP, dQ, u, dR, dS, cc int32
	var cd, dT, Z, aN, S, c, dU, dV, ce, dW, aB, P, dX, dY, dZ, aO int32
	var aP, aQ, aR, d0, cf, d1, d2, aS, cg, ch, ci, d3, d4, d5, aT, aU int32
	var aV, aW, d6, cj, d7, d8, bw, bx, by, bz, d9, ck, ea, eb, ec, ed int32
	var ee, ef, eg, cl, eh, ei, ej, ek, el, em, en, cm, eo, ep, aa, bA int32
	var eq, cn, er, es, et, eu, ev, ew, ex, ey, co, ez, eA, eB, eC, eD int32
	var eE, eF, d, k, l, cp, bB, eG, bC, cq, cr, cs, h, i, o, p int32
	var r, s, ab, bD, n, bE, f, eH, eI, ct, eJ, ac, e, eK, aX, eL int32
	var eM, eN, aY, aC, eO, eP, eQ, cu, cv, eR, cw, bF, aZ, eS, cx, ad int32
	var eT, eU, eV, eW, a0, aD, eX, eY, eZ, bG, aE, e0, e1, a1, e2, e3 int32
	var e4, a2, aF, e5, e6, e7, cy, ae, e8, cz, e9, fa, aG, fb, bH, fc int32
	var a3, fd, cA, bI, fe, ff, fg, a4, fh, cB, a5, bJ, fi, fj, fk, a6 int32
	var a7, fl, fm, T, af, v, t, fn, ag, cC, a8, fo, bK, aH, cD, cE int32
	var fp, a9, fq, bL, bM, cF, cG, cH, bN, cI, fr, bO, cJ, ba, cK, cL int32
	var cM, cN, cO, cP, cQ, bP, cR, bQ, bR, fs, cS, ft, cT, cU, cV, cW int32
	var fu, cX, fv, bb, bc, bS, bT, bd, fw, be, fx, fy, fz, fA, fB, aI int32
	var fC, fD, fE, fF, fG, bf, bU, bV, bW, cY, fH, fI, fJ, fK, fL, fM int32
	var fN, cZ, fO, c0, U, c1, fP, fQ, bX, c2, c3, bg, fR, c4, fS, fT int32
	var c5, ah, fU, fV, fW, fX, fY, fZ, f0, f1, aJ, f2, f3, f4, c6, f5 int32
	var bY, f6, ai, aj, ak, al, am, an, ao, ap, f7, c7, f8, f9, ga, gb int32
	var gc, gd, ge, c8, gf, gg, gh, gi, gj, gk, gl, c9, gm, gn, aq, bZ int32
	var gp, da, gq, gr, gs, gt, gu, gv, gw, gx, db, gy, gz, gA, gB, gC int32
	var gD, gE, V, bh, aK, aL, bi, bj, bk, w, aM, bl, bm, bn, bo, bp int32
	var bq, gF, dc, gG, dd, gH, de, gI, gJ, b0, br, b1, b2, gK, bs, gL int32
	var gM, gN, gO, gP, ar, gQ, gR, gS, gT, gU, gV, bt, b3, b4, b5, b6 int32
	var df, gW, gX, gY, gZ, g0, g1, g2, dg, g3, dh, W, di, g4, g5, b7 int32
	var dj, dk, bu, g6, dl, g7, g8, dm, Q, g9, dn, ha, hb, hc, hd, he int32
	var hf, hg, as, hh, hi, hj, do, hk, dp, X, Y, hl, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, hm, hn, ho, hp int32
	var hq, hr, j, hs, ht, hu int32
	var hv, hw, hx, hy int64
	_, _ = er, gq
	q = 0
	dq = m.G1
	if dq == 2 {
		goto l
	}
	R = l0
	O = l1
	bv = l2
	at = l3
	b8 = q
	b9 = q
	ca = q
	cb = q
	au = q
	av = q
	aw = q
	ax = q
	ay = q
	az = q
	aA = q
m:
	dK = m.G1
	if dK == 2 {
		goto n
	}
	u = q
o:
	dR = m.G1
	if dR == 0 {
		goto p
	}
	Z = b8
	aN = b9
	S = ca
	c = cb
q:
	dU = m.G1
	if dU == 0 {
		goto r
	}
	aB = bv
	P = aN
s:
	dX = m.G1
	if dX == 0 {
		goto t
	}
	aO = R
	aP = aB
	aQ = at
	aR = Z
u:
	d0 = m.G1
	cf = 0
	if base.B2i32(d0 == cf)|base.B2i32(u == cf) != 0 {
		goto v
	}
w:
	d2 = m.G1
	if d2 == 0 {
		X = O
		Y = c
		goto b
	}
	aS = aO
	cg = aP
	ch = aQ
	ci = aR
x:
	d3 = m.G1
	if d3 == 0 {
		goto y
	}
	aT = aS
	aU = cg
	aV = ch
	aW = ci
z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(u == 1) != 0 {
		goto A
	}
B:
	d8 = m.G1
	if d8 == 0 {
		X = O
		Y = c
		goto b
	}
	bw = aT
	bx = aU
	by = aV
	bz = aW
C:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
E:
	eF = m.G1
	if eF == 0 {
		goto F
	}
	d = bw
	k = bx
	l = by
	cp = bz
	bB = P
G:
	eG = m.G1
	if eG == 0 {
		goto H
	}
	cq = O
	cr = bB
	cs = au
	h = av
	i = aw
	o = ax
	p = ay
	r = az
	s = aA
I:
	ab = cq
	bD = cp
	n = cr
	bE = S
	f = cs
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = m.G1
	if eH == 0 {
		goto J
	}
	ac = bD
	e = bE
K:
	eK = m.G1
	if eK == 0 {
		goto L
	}
	aX = ab
M:
	eL = m.G1
	if eL == 0 {
		goto N
	}
	aY = aX
	aC = ac
O:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(u == 3) != 0 {
		goto P
	}
Q:
	eQ = m.G1
	if eQ == 0 {
		goto R
	}
	cu = aY
	cv = aC
S:
	eR = m.G1
	if eR == 0 {
		goto T
	}
	bF = cu
	aZ = cv
U:
	eS = m.G1
	if eS == 0 {
		goto V
	}
	a0 = bF
	aD = aZ
W:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
Y:
	eZ = m.G1
	if eZ == 0 {
		goto Z
	}
	bG = a0
	aE = aD
g:
	e0 = m.G1
	if e0 == 0 {
		goto aa
	}
	a1 = bG
ab:
	e2 = m.G1
	if e2 == 0 {
		goto ac
	}
	a2 = a1
	aF = aE
ad:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(u == 5) != 0 {
		goto ae
	}
af:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	cy = a2
	ae = aF
ah:
	e8 = m.G1
	if e8 == 0 {
		goto ai
	}
	a5 = cy
	bJ = ae
aj:
	fi = m.G1
	if fi == 0 {
		goto ak
	}
	a6 = bJ
	a7 = e
al:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(u == 6) != 0 {
		goto am
	}
an:
	T = a5
	af = a6
	v = a7
	t = f
c:
	fn = m.G1
	if fn == 0 {
		goto ao
	}
	cG = T
	cH = af
	bN = v
	cI = t
ap:
	fr = m.G1
	if fr == 0 {
		goto aq
	}
	cM = cG
	cN = cH
	cO = n
	cP = cI
ar:
	cQ = cM
	bP = cN
	cR = cO
	bQ = bN
	bR = cP
as:
	fs = m.G1
	if fs == 0 {
		goto at
	}
	bb = d
	bc = cQ
	bS = k
	bT = l
	bd = cR
au:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(u == 7) != 0 {
		goto av
	}
	bY = bc
aw:
	f6 = m.G1
	if f6 == 0 {
		X = bY
		Y = c
		goto b
	}
	ai = bb
	aj = bY
	ak = bS
	al = bT
	am = bP
	an = bd
	ao = bQ
	ap = bR
d:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(u == 8) != 0 {
		goto ax
	}
ay:
	gE = m.G1
	if gE == 0 {
		goto az
	}
	V = ai
	bh = aj
	aK = ak
	aL = al
	bi = am
	bj = an
	bk = ao
	w = c
	aM = ap
	bl = h
	bm = i
	bn = o
	bo = p
	bp = r
	bq = s
e:
	gF = m.G1
	if gF == 0 {
		goto aA
	}
	b0 = V
	br = bh
	b1 = aK
	b2 = bj
aB:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(u == 9) != 0 {
		goto aC
	}
	dp = br
aD:
	X = dp
	Y = w
b:
	hl = m.G1
	if hl == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 60
	du = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+44))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+56))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = dv
	O = dJ
	bv = dw
	at = dx
	b8 = dy
	b9 = dz
	ca = dA
	cb = dB
	au = dC
	av = dD
	aw = dE
	ax = dF
	ay = dG
	az = dH
	aA = dI
	goto m
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = N
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = L
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 60
	m.StepsLeft = b
	return 0
n:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	u = dQ
	goto o
p:
	dS = m.G0
	cc = dS - 32
	m.G0 = cc
	cd = *(*int32)(unsafe.Add(a, uint32(R+288)))
	dT = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	Z = base.B2i32(O == 0)
	aN = dT
	S = cd
	c = cc
	goto q
r:
	if Z != 0 {
		d = R
		k = bv
		l = at
		cp = Z
		bB = aN
		goto G
	}
	if aN == 0 {
		X = O
		Y = c
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(S+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	aB = dW - 89
	P = ce
	goto s
t:
	switch aB {
	case 0:
		aS = R
		cg = aB
		ch = at
		ci = Z
		goto x
	default:
		bw = R
		bx = aB
		by = at
		bz = Z
		goto C
	case 8:
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P+8)))
	dZ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aO = R + 276
	aP = R + 4
	aQ = dY
	aR = dZ
	goto u
v:
	m.StepsLeft = b - 1
	Fn11682(m, aP, aO, aQ, aR, 200)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		x = aO
		y = O
		z = aP
		A = aQ
		B = aR
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = 0
		goto a
	}
	goto w
y:
	d4 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	d5 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aT = aS + 276
	aU = aS + 4
	aV = d4
	aW = d5
	goto z
A:
	m.StepsLeft = b - 1
	Fn11682(m, aU, aT, aV, aW, 174)
	a = m.M
	b = m.StepsLeft
	cj = 1
	d7 = m.G1
	if d7 == cj {
		x = aT
		y = O
		z = aU
		A = aV
		B = aW
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = cj
		goto a
	}
	goto B
D:
	ck = 0
	ea = m.G1
	if ea == 2 {
		goto aF
	}
	cl = ck
aG:
	eh = m.G1
	if eh == 2 {
		goto aH
	}
	cm = ck
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	bA = cl
aK:
	eq = m.G1
	cn = 0
	if base.B2i32(eq == cn)|base.B2i32(cm == cn) != 0 {
		goto aL
	}
aM:
	et = m.G1
	if et == 0 {
		goto aN
	}
aO:
	eE = m.G1
	if eE == 1 {
		x = bw
		y = O
		z = bx
		A = by
		B = bz
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = 2
		goto a
	}
	goto E
aF:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	cl = eg
	goto aG
aP:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + co
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + co
	goto aO
aH:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	cm = en
	goto aI
aJ:
	ep = m.G0
	aa = ep - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 15505
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 25193470
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(aa))) = 25373835
	bA = aa
	goto aK
aL:
	m.StepsLeft = b - 1
	er = Fn12680(m, 28479440, 25402732, bA)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto aP
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if bB != 0 {
		bC = 0
		cq = bC
		cr = bC
		cs = bC
		h = d + 276
		i = d + 4
		o = S + 16
		p = d + 172
		r = S + 24
		s = d + 288
		goto I
	}
	X = 0
	Y = c
	goto b
J:
	eI = *(*int32)(unsafe.Add(a, uint32(r)))
	ct = *(*int32)(unsafe.Add(a, uint32(eI+n<<2)))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	ac = eJ - 89
	e = ct
	goto K
L:
	switch ac {
	case 0:
		a5 = ab
		bJ = ac
		goto aj
	default:
		T = ab
		af = ac
		v = e
		t = f
		goto c
	case 8:
	}
	aX = base.B2i32(ab&1 == 0)
	goto M
N:
	if aX != 0 {
		cu = aX
		cv = ac
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aY = eN
	aC = eM
	goto O
P:
	m.StepsLeft = b - 1
	Fn11682(m, i, h, aY, aC, 199)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		x = d
		y = aY
		z = k
		A = l
		B = aC
		C = n
		D = e
		E = c
		F = f
		G = h
		H = i
		I = o
		J = p
		K = r
		L = s
		N = 3
		goto a
	}
	goto Q
R:
	T = 1
	af = aC
	v = e
	t = f
	goto c
T:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	bF = cw
	aZ = cw
	goto U
V:
	cx = bF
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ad == 0 {
		bG = ad
		aE = aZ
		goto g
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+30))))
	if eT != 0 {
		bG = ad
		aE = aZ
		goto g
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ad+28))))
	if eU&64 == 0 {
		cx = ad
		goto aQ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a0 = eW
	aD = eV
	goto W
X:
	m.StepsLeft = b - 1
	Fn11682(m, i, h, a0, aD, 201)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		x = d
		y = a0
		z = k
		A = l
		B = aD
		C = n
		D = e
		E = c
		F = f
		G = h
		H = i
		I = o
		J = p
		K = r
		L = s
		N = 4
		goto a
	}
	goto Y
Z:
	T = 0
	af = aD
	v = e
	t = f
	goto c
aa:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+28))))
	a1 = base.B2i32(e1&32 == 0)
	goto ab
ac:
	if a1 != 0 {
		cy = a1
		ae = aE
		goto ah
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a2 = e4
	aF = e3
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn11682(m, i, h, a2, aF, 198)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		x = d
		y = a2
		z = k
		A = l
		B = aF
		C = n
		D = e
		E = c
		F = f
		G = h
		H = i
		I = o
		J = p
		K = r
		L = s
		N = 5
		goto a
	}
	goto af
ag:
	T = 0
	af = aF
	v = e
	t = f
	goto c
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(e+12)))
	e9 = base.B2i32(uint32(cz) < 2)
	if uint32(cz) < 2 {
		ai = d
		aj = e9
		ak = k
		al = l
		am = ae
		an = n
		ao = e
		ap = f
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = e + 8
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	bH = fa + fb
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if fc != 95 {
		ai = d
		aj = bH
		ak = k
		al = l
		am = ae
		an = n
		ao = aG
		ap = f
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bH+1))))
	if a3 == 48 {
		ai = d
		aj = a3
		ak = k
		al = l
		am = ae
		an = n
		ao = aG
		ap = f
		goto d
	}
	fd = base.B2i32(base.B2i32(uint32((a3-48)&255) < 10) == 0)
	if base.B2i32(uint32((a3-48)&255) < 10) == 0 {
		ai = d
		aj = fd
		ak = k
		al = l
		am = ae
		an = n
		ao = aG
		ap = f
		goto d
	}
	cA = 255
	bI = f & cA
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(fe+ff+1))))
	a4 = (fg - 48) & cA
	fh = base.B2i32(uint32(a4) < uint32(bI))
	if uint32(a4) < uint32(bI) {
		goto aR
	}
	cB = a4
aS:
	T = 0
	af = fh
	v = a4
	t = cB
	goto c
aR:
	cB = bI
	goto aS
ak:
	if f&255 == 0 {
		cG = a5
		cH = bJ
		bN = e
		cI = f
		goto ap
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fk = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a6 = fj
	a7 = fk
	goto al
am:
	m.StepsLeft = b - 1
	Fn11682(m, i, h, a6, a7, 173)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		x = d
		y = a5
		z = k
		A = l
		B = a6
		C = n
		D = a7
		E = c
		F = f
		G = h
		H = i
		I = o
		J = p
		K = r
		L = s
		N = 6
		goto a
	}
	goto an
ao:
	ag = n + 1
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = base.B2i32(uint32(ag) < uint32(cC))
	if uint32(ag) < uint32(cC) {
		ab = T
		bD = a8
		n = ag
		bE = v
		f = t
		goto f
	}
	if t&255 != 0 {
		goto aT
	}
	cF = T & 1
	if cF != 0 {
		cQ = cF
		bP = a8
		cR = ag
		bQ = v
		bR = t
		goto as
	}
	X = 0
	Y = c
	goto b
aT:
	fo = *(*int32)(unsafe.Add(a, uint32(d+288)))
	bK = *(*int32)(unsafe.Add(a, uint32(fo)))
	if bK == 0 {
		V = d
		bh = bK
		aK = k
		aL = l
		bi = a8
		bj = ag
		bk = v
		w = c
		aM = t
		bl = h
		bm = i
		bn = o
		bo = p
		bp = r
		bq = s
		goto e
	}
	aH = bK
	cD = a8
	cE = ag
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aH+30))))
	if fp == 1 {
		V = d
		bh = aH
		aK = k
		aL = l
		bi = cD
		bj = cE
		bk = v
		w = c
		aM = t
		bl = h
		bm = i
		bn = o
		bo = p
		bp = r
		bq = s
		goto e
	}
	a9 = aH + 28
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bL = fq | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bM != 0 {
		aH = bM
		cD = bL
		cE = a9
		goto aU
	}
	V = d
	bh = bM
	aK = k
	aL = l
	bi = bL
	bj = a9
	bk = v
	w = c
	aM = t
	bl = h
	bm = i
	bn = o
	bo = p
	bp = r
	bq = s
	goto e
aq:
	bO = 1
	cJ = 0
	ba = n + bO
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	cL = base.B2i32(uint32(ba) < uint32(cK))
	if uint32(ba) < uint32(cK) {
		ab = bO
		bD = cL
		n = ba
		bE = bN
		f = cJ
		goto f
	}
	cM = bO
	cN = cL
	cO = ba
	cP = cJ
	goto ar
at:
	cS = d + 28
	ft = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = ft + 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = 8
	cV = *(*int32)(unsafe.Add(a, uint32(l+cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV - cW
	fu = *(*int32)(unsafe.Add(a, uint32(d+172)))
	cX = cW - fu
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	hv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hv
	bb = c + cU
	bc = cT
	bS = cX
	bT = cV
	bd = fv
	goto au
av:
	be = 0
	fx = m.G1
	if fx == 2 {
		goto aV
	}
	bf = bd
	bU = bc
	bV = be
	bW = bb
	cY = be
aW:
	fH = m.G1
	if fH == 2 {
		goto aX
	}
	cZ = be
aY:
	fO = m.G1
	if fO == 0 {
		goto aZ
	}
	U = cY
	c1 = be
a0:
	fP = m.G1
	if fP == 0 {
		goto a1
	}
a2:
	fR = m.G1
	c4 = 0
	if base.B2i32(fR == c4)|base.B2i32(cZ == c4) != 0 {
		goto a3
	}
	c5 = U
a4:
	ah = c5
a5:
	fU = m.G1
	if fU == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f5 = m.G1
	if f5 == 1 {
		x = bb
		y = bc
		z = bS
		A = bT
		B = bP
		C = bd
		D = bQ
		E = c
		F = bR
		G = h
		H = i
		I = o
		J = p
		K = r
		L = s
		N = 7
		goto a
	}
	bY = c6
	goto aw
aV:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 20
	fB = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aI)))
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bf = fC
	bU = fG
	bV = fD
	bW = fE
	cY = fF
	goto aW
a7:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = U
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 20
	c6 = 0
	goto h
aX:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cZ = fN
	goto aY
aZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	U = c0
	c1 = base.B2i32(c0 == 0)
	goto a0
a1:
	if c1 != 0 {
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(U+8)))
	c2 = fQ - bX
	c3 = U + bX
	bg = (-12 - c3) & 3
	if uint32(c2) < uint32(bg) {
		goto i
	}
	if !(uint32(c2-bg) < 16) {
		*(*int32)(unsafe.Add(a, uint32(U+8))) = bg + bX + 16
		ah = bg + (c3 + 12)
		goto a5
	}
i:
	goto a2
a3:
	m.StepsLeft = b - 1
	fS = Fn11616(m, bf, 16, 4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto a7
	}
	c5 = fS
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bU
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(bV)
	fV = 90
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(fV)
	hw = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hw
	c6 = ah
	goto h
ax:
	c7 = 0
	f8 = m.G1
	if f8 == 2 {
		goto a8
	}
	c8 = c7
a9:
	gf = m.G1
	if gf == 2 {
		goto ba
	}
	c9 = c7
bb:
	gm = m.G1
	if gm == 0 {
		goto bc
	}
	bZ = c8
bd:
	gp = m.G1
	da = 0
	if base.B2i32(gp == da)|base.B2i32(c9 == da) != 0 {
		goto be
	}
bf:
	gs = m.G1
	if gs == 0 {
		goto bg
	}
bh:
	gD = m.G1
	if gD == 1 {
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		C = an
		D = ao
		E = c
		F = ap
		G = h
		H = i
		I = o
		J = p
		K = r
		L = s
		N = 8
		goto a
	}
	goto ay
a8:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	c8 = ge
	goto a9
bi:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	db = 4
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + db
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = bZ
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + db
	goto bh
ba:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	c9 = gl
	goto bb
bc:
	gn = m.G0
	aq = gn - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 15536
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 25193470
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(aq))) = 25362759
	bZ = aq
	goto bd
be:
	m.StepsLeft = b - 1
	gq = Fn12680(m, 28479440, 25402732, bZ)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bi
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dc = V + 28
	gG = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = gG + 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	gH = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	de = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = gH - de
	gI = *(*int32)(unsafe.Add(a, uint32(V+172)))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = de - gI
	gJ = *(*int32)(unsafe.Add(a, uint32(V)))
	hx = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = hx
	b0 = w + 16
	br = dd
	b1 = aM & 255
	b2 = gJ
	goto aB
aC:
	bs = 0
	gL = m.G1
	if gL == 2 {
		goto bj
	}
	bt = b2
	b3 = br
	b4 = bs
	b5 = b0
	b6 = b1
	df = bs
bk:
	gW = m.G1
	if gW == 2 {
		goto bl
	}
	dg = bs
bm:
	g3 = m.G1
	if g3 == 0 {
		goto bn
	}
	W = df
	di = bs
bo:
	g4 = m.G1
	if g4 == 0 {
		goto bp
	}
bq:
	g6 = m.G1
	dl = 0
	if base.B2i32(g6 == dl)|base.B2i32(dg == dl) != 0 {
		goto br
	}
	dm = W
bs:
	Q = dm
bt:
	g9 = m.G1
	if g9 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hk = m.G1
	if hk == 1 {
		x = b0
		y = br
		z = b1
		A = aL
		B = bi
		C = b2
		D = bk
		E = w
		F = aM
		G = bl
		H = bm
		I = bn
		J = bo
		K = bp
		L = bq
		N = 9
		goto a
	}
	dp = do
	goto aD
bj:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 24
	gP = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	gR = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bt = gQ
	b3 = gV
	b4 = gR
	b5 = gS
	b6 = gT
	df = gU
	goto bk
bv:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bt
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = W
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 24
	do = 0
	goto j
bl:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	dg = g2
	goto bm
bn:
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	W = dh
	di = base.B2i32(dh == 0)
	goto bo
bp:
	if di != 0 {
		goto k
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	dj = g5 - b7
	dk = W + b7
	bu = (-12 - dk) & 3
	if uint32(dj) < uint32(bu) {
		goto k
	}
	if !(uint32(dj-bu) < 20) {
		*(*int32)(unsafe.Add(a, uint32(W+8))) = bu + b7 + 20
		Q = bu + (dk + 12)
		goto bt
	}
k:
	goto bq
br:
	m.StepsLeft = b - 1
	g7 = Fn11616(m, bt, 20, 4)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bv
	}
	dm = g7
	goto bs
bu:
	dn = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+17)) = uint16(dn)
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b3
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(b4)
	ha = 111
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(ha)
	*(*uint8)(unsafe.Add(a, uint32(Q)+19)) = uint8(dn)
	hy = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = hy
	do = Q
	goto j
aE:
	m.G0 = Y + 32
	m.StepsLeft = b
	return X
}
func Fn12265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dU, dV, dW, dX, dY, A, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, c, d, cb, cc, cd, G, H, z, B, y, d9, ea, eb, ec, ed int32
	var ee, ef, e, eg, ce, cf, eh, aG, aH, E, ei, cg, ej, ek, el, em int32
	var aI, T, en, ch, eo, ep, eq, ah, er, es, et, eu, ev, ew, ci, ex int32
	var ey, bv, aJ, ez, eA, eB, eC, eD, eE, eF, cj, eG, bw, eH, ck, eI int32
	var eJ, eK, eL, eM, eN, eO, cl, eP, eQ, eR, eS, eT, bx, aK, cm, cn int32
	var co, cp, eU, O, eV, eW, eX, eY, eZ, J, e0, e1, e2, e3, e4, e5 int32
	var e6, K, cq, by, cr, bz, ai, aj, e7, e8, e9, fa, fb, fc, fd, bA int32
	var fe, cs, aL, aM, ff, ct, cu, P, aN, U, fg, fh, cv, cw, aO, bB int32
	var cx, fi, ak, aP, aQ, fj, cy, fk, fl, bC, fm, bD, cz, cA, cB, fn int32
	var bE, bF, bG, bH, bI, fo, cC, fp, fq, cD, cE, cF, cG, cH, cI, fr int32
	var fs, ft, fu, fv, fw, L, fx, fy, fz, fA, fB, cJ, al, Q, fC, cK int32
	var fD, fE, fF, aR, fG, cL, am, V, an, cM, cN, fH, fI, aS, cO, aT int32
	var ao, fJ, fK, fL, cP, bJ, cQ, cR, cS, bK, aU, bL, aV, fM, ap, fN int32
	var bM, fO, fP, fQ, fR, fS, bN, fT, fU, fV, W, X, cT, fW, fX, fY int32
	var fZ, f0, f1, f2, Y, f3, cU, aq, cV, f4, cW, f5, cX, f6, f7, cY int32
	var bO, aW, f8, cZ, I, c0, f9, ga, aX, gb, c1, gc, gd, ge, aY, gf int32
	var gg, gh, gi, ar, gj, gk, gl, bP, c2, c3, c4, gm, c5, c6, gn, gp int32
	var gq, as, at, au, gr, gs, gt, gu, gv, gw, bQ, gx, gy, gz, gA, gB int32
	var c7, Z, aZ, a0, a1, a2, aa, c8, c9, gC, a3, gD, gE, gF, bR, av int32
	var da, gG, db, dc, dd, de, bS, df, dg, gH, dh, di, dj, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, a4, a5, a6, a7, a8, aw, a9, gI, gJ, gK int32
	var dk, b2, ba, gL, dl, ab, ac, ad, b3, dm, N, dn, do, gM, gN, dp int32
	var dq, ae, af, R, gO, gP, ax, gQ, gR, gS, gT, gU, dr, ay, bb, ds int32
	var gV, gW, gX, az, gY, gZ, g0, dt, b4, du, dv, g1, g2, dw, aA, dx int32
	var b5, g3, bc, dy, dz, dA, dB, dC, s, t, u, v, w, x, g4, bd int32
	var dD, be, b6, g5, g6, g7, dE, b7, bf, g8, dF, C, dG, g9, ha, bg int32
	var hb, hc, hd, he, bh, hf, hg, hh, hi, bi, hj, hk, hl, hm, aB, hn int32
	var ho, hp, b8, dH, dI, dJ, hq, dK, hr, S, ag, hs, dL, ht, hu, hv int32
	var hw, dM, hx, hy, hz, aC, hA, hB, hC, hD, bj, hE, hF, dN, aD, hG int32
	var bk, hH, hI, hJ, aE, hK, hL, hM, hN, bl, hO, hP, hQ, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, hR, dO, hS, hT, hU, hV, hW, hX, hY, dP int32
	var hZ, h0, h1, h2, h3, h4, h5, dQ, h6, h7, b9, h8, dR, dS, h9, ia int32
	var ib, ic, id, ie, ig, ih, dT, ii, ij, ik, il, im, in, io, f, g int32
	var h, i, j, k, l, n, o, p, ip, iq, ir, is, it, iu, D, iv int32
	var iw, ix int32
	var iy, aF, iz, r, iA, ca, q int64
	_ = h9
	F = 0
	dU = m.G1
	if dU == 2 {
		goto j
	}
	c = l0
	d = l1
	cb = F
	cc = F
	cd = F
	G = F
	H = F
	z = F
	B = F
	y = F
	aF = 0
k:
	d9 = m.G1
	if d9 == 2 {
		goto l
	}
	e = F
m:
	eg = m.G1
	if eg == 0 {
		goto n
	}
	aG = cb
	aH = cc
	E = cd
o:
	ei = m.G1
	cg = 0
	if base.B2i32(ei == cg)|base.B2i32(e == cg) != 0 {
		goto p
	}
q:
	ek = m.G1
	if ek == 0 {
		goto r
	}
	aI = aG
	T = aH
s:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	ep = m.G1
	if ep == 0 {
		goto v
	}
	ah = aI
w:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	eT = m.G1
	if eT == 0 {
		goto z
	}
	r = aF
A:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	fB = m.G1
	if fB == 0 {
		goto D
	}
	al = ah
	Q = T
E:
	fC = m.G1
	if al != 0 {
		goto F
	}
	cK = 1
G:
	if cK == 0 {
		bm = c
		bn = al
		bo = Q
		bp = E
		bq = G
		br = H
		bs = z
		bt = B
		bu = y
		goto c
	}
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	fF = m.G1
	if fF != 0 {
		goto J
	}
	aR = base.B2i32(Q == 0)
K:
	fG = m.G1
	if fG == 0 {
		goto L
	}
	cL = aR
	am = E
M:
	V = cL
	an = Q
	cM = G
	cN = H
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = m.G1
	if fH == 0 {
		goto O
	}
	aT = cM
	ao = cN
P:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	fL = m.G1
	if fL == 0 {
		goto S
	}
	cQ = V
	cR = an
T:
	cS = cQ
	bK = cR
	aU = am
	bL = aT
	aV = ao
U:
	fM = m.G1
	if fM != 0 {
		goto V
	}
	ap = c + 216
W:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	gB = m.G1
	if gB == 0 {
		goto Z
	}
	b1 = ap
	a4 = bK
	a5 = aU
	a6 = bL
	a7 = aV
	a8 = z
	aw = B
	a9 = y
aa:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	b2 = b1
	ba = a4
ae:
	gL = m.G1
	if gL == 0 {
		goto af
	}
	dl = a5
	ab = a7
	ac = a8
	ad = aw
ag:
	b3 = b2
	dm = ba
	N = dl
	dn = a6
	do = a9
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = m.G1
	if gM == 0 {
		goto ai
	}
	ae = dm
	af = dn
	R = do
aj:
	gO = m.G1
	if gO == 0 {
		goto ak
	}
	ax = b3
al:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	gU = m.G1
	if gU != 0 {
		goto aq
	}
	dr = ax << 2
ar:
	ay = dr
	bb = ae
	ds = af
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = m.G1
	if gV == 0 {
		goto at
	}
	az = ds
au:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
aw:
	g0 = m.G1
	if g0 == 0 {
		goto ax
	}
	du = ay
	dv = bb
ay:
	g1 = m.G1
	if g1 == 0 {
		goto az
	}
	dw = du
aA:
	aA = dw
	dx = dv
	b5 = az
aB:
	g3 = m.G1
	if g3 == 0 {
		goto aC
	}
	dz = dx
	dA = N
aD:
	dB = aA
	dC = dz
	s = dA
	t = b5
	u = ab
	v = ac
	w = ad
	x = R
aE:
	g4 = m.G1
	if g4 == 0 {
		goto aF
	}
	be = dB
	b6 = dC
aG:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	g7 = m.G1
	if g7 == 0 {
		goto aJ
	}
	b7 = be
	bf = b6
aK:
	g8 = m.G1
	if bf != 0 {
		goto aL
	}
	dF = 1
aM:
	if dF != 0 {
		goto aN
	}
	dI = b7
	dJ = bf
aO:
	hq = m.G1
	if hq == 0 {
		goto aP
	}
	S = dI
	ag = dJ
aQ:
	hs = m.G1
	if ag != 0 {
		goto aR
	}
	dL = 1
aS:
	if dL != 0 {
		goto aT
	}
aU:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(e == 17) != 0 {
		goto aV
	}
aW:
	hy = m.G1
	if hy == 0 {
		goto aX
	}
	aC = ag
aY:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 18) != 0 {
		goto aZ
	}
a0:
	hC = m.G1
	if hC == 0 {
		goto a1
	}
	bj = S
a2:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 19) != 0 {
		goto a3
	}
a4:
	dN = bj
	aD = aC
a5:
	hG = m.G1
	if hG != 0 {
		goto a6
	}
	bk = c + 276
a7:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 20) != 0 {
		goto a8
	}
a9:
	hJ = m.G1
	if hJ != 0 {
		goto ba
	}
	aE = c + 264
bb:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 21) != 0 {
		goto bc
	}
bd:
	hM = m.G1
	if hM == 0 {
		goto be
	}
	bl = c
bf:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 22) != 0 {
		goto bg
	}
bh:
	hQ = m.G1
	if hQ == 0 {
		goto bi
	}
	bm = bl
	bn = aE
	bo = aD
	bp = s
	bq = t
	br = u
	bs = v
	bt = w
	bu = x
c:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(e == 23) != 0 {
		goto bj
	}
bk:
	io = m.G1
	if io == 0 {
		goto bl
	}
	m.StepsLeft = b
	return
j:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 48
	dY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	iy = *(*int64)(unsafe.Add(a, uint32(A)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dZ
	d = d8
	cb = d0
	cc = d1
	cd = d2
	G = d3
	H = d4
	z = d5
	B = d6
	y = d7
	aF = iy
	goto k
a:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = p
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = o
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = q
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 48
	m.StepsLeft = b
	return
l:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	e = ef
	goto m
n:
	ce = *(*int32)(unsafe.Add(a, uint32(c+336)))
	cf = ce + 9
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	aG = ce
	aH = cf
	E = eh
	goto o
p:
	m.StepsLeft = b - 1
	Fn11637(m, d, E)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = c
		g = aG
		h = aH
		i = E
		j = G
		k = H
		l = z
		n = B
		o = y
		q = aF
		p = 0
		goto a
	}
	goto q
r:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	em = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = em
	T = el
	goto s
t:
	m.StepsLeft = b - 1
	Fn11628(m, d, aI, T)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eo = m.G1
	if eo == ch {
		f = c
		g = aI
		h = T
		i = E
		j = G
		k = H
		l = z
		n = B
		o = y
		q = aF
		p = ch
		goto a
	}
	goto u
v:
	eq = *(*int32)(unsafe.Add(a, uint32(c+452)))
	ah = eq
	goto w
x:
	es = m.G1
	if es == 2 {
		goto bm
	}
	bv = d
	aJ = ah
bn:
	ez = m.G1
	if ez == 2 {
		goto bo
	}
	cj = 0
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	bw = aJ
br:
	eH = m.G1
	ck = 0
	if base.B2i32(eH == ck)|base.B2i32(cj == ck) != 0 {
		goto bs
	}
d:
	eS = m.G1
	if eS == 1 {
		f = c
		g = ah
		h = T
		i = E
		j = G
		k = H
		l = z
		n = B
		o = y
		q = aF
		p = 2
		goto a
	}
	goto y
bm:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(ci)))
	ey = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	bv = ex
	aJ = ey
	goto bn
bt:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = bv
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = bw
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	goto d
bo:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	cj = eF
	goto bp
bq:
	bw = aJ<<1 ^ aJ>>31
	goto br
bs:
	m.StepsLeft = b - 1
	Fn11637(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bt
	}
	goto d
z:
	bx = *(*int32)(unsafe.Add(a, uint32(c+180)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if bx != aK {
		goto bu
	}
	co = aK
bv:
	cp = *(*int32)(unsafe.Add(a, uint32(c+172)))
	m.StepsLeft = b - 1
	iz = Fn12297(m, cp, co-cp)
	a = m.M
	b = m.StepsLeft
	r = iz
	goto A
bu:
	m.StepsLeft = b - 1
	cm = Fn11905(m, bx, 10, aK-bx)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto bw
	}
	cn = aK
bx:
	co = cn
	goto bv
bw:
	cn = cm + 1
	goto bx
B:
	O = 0
	eV = m.G1
	if eV == 2 {
		goto by
	}
	K = d
	ca = r
	cq = O
	by = O
	cr = O
	bz = O
	ai = O
	aj = O
bz:
	e7 = m.G1
	if e7 == 2 {
		goto bA
	}
	bA = O
bB:
	fe = m.G1
	if fe == 0 {
		goto bC
	}
	aL = cq
	aM = cr
bD:
	ff = m.G1
	if ff == 0 {
		goto bE
	}
	P = aL
	aN = by
	U = bz
bF:
	fg = m.G1
	if fg == 0 {
		goto bG
	}
	ak = aN
	aP = ai
	aQ = aj
bH:
	fj = m.G1
	cy = 0
	if base.B2i32(fj == cy)|base.B2i32(bA == cy) != 0 {
		goto bI
	}
	bC = P
bJ:
	fm = m.G1
	if fm == 0 {
		goto bK
	}
bL:
	bD = bC
	cz = ak
	cA = aP
	cB = aQ
bM:
	fn = m.G1
	if fn == 0 {
		goto bN
	}
	bE = bD
	bF = cz
	bG = U
	bH = cA
	bI = cB
e:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(bA == 1) != 0 {
		goto bO
	}
bP:
	fq = m.G1
	if fq == 0 {
		goto bQ
	}
f:
	fA = m.G1
	if fA == 1 {
		f = c
		g = ah
		h = T
		i = E
		j = G
		k = H
		l = z
		n = B
		o = y
		q = r
		p = 3
		goto a
	}
	goto C
by:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 36
	eZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	e1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(J)+32))
	iA = *(*int64)(unsafe.Add(a, uint32(J)+4))
	K = e0
	ca = iA
	cq = e1
	by = e2
	cr = e3
	bz = e4
	ai = e5
	aj = e6
	goto bz
g:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cI
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = cF
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = cG
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = cH
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 36
	goto f
bA:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bA = fd
	goto bB
bC:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = base.B2i32(4294967288 <= uint32(cs))
	aM = cs
	goto bD
bE:
	if aL != 0 {
		bE = aL
		bF = by
		bG = bz
		bH = ai
		bI = aj
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K+4)))
	cu = aM + 8
	P = ct
	aN = base.B2i32(uint32(ct) < uint32(cu))
	U = cu
	goto bF
bG:
	if aN == 0 {
		goto bR
	}
	cv = 1
	if uint32(P) <= uint32(cv) {
		goto bS
	}
	cw = P
bT:
	aO = cw
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO < 0 {
		bE = P
		bF = aO
		bG = U
		bH = ai
		bI = aj
		goto e
	}
	bB = aO << 1
	if uint32(bB) < uint32(U) {
		aO = bB
		goto bU
	}
	cx = K + 8
	fi = *(*int32)(unsafe.Add(a, uint32(cx)))
	ak = bB
	aP = fi
	aQ = cx
	goto bH
bR:
	fh = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bD = fh
	cz = aN
	cA = ai
	cB = aj
	goto bM
bS:
	cw = cv
	goto bT
bI:
	m.StepsLeft = b - 1
	fk = Fn5842(m, aP, ak, P)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		cD = P
		cE = ak
		cF = U
		cG = aP
		cH = aQ
		cI = 0
		goto g
	}
	bC = fk
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(K+4))) = ak
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bC
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(K))) = U
	*(*int64)(unsafe.Add(a, uint32(bD+aM))) = ca
	goto f
bO:
	m.StepsLeft = b - 1
	Fn11625(m)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fp = m.G1
	if fp == cC {
		cD = bE
		cE = bF
		cF = bG
		cG = bH
		cH = bI
		cI = cC
		goto g
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+380)))
	al = base.B2i32(cJ == -1)
	Q = cJ
	goto E
F:
	cK = fC
	goto G
H:
	m.StepsLeft = b - 1
	Fn11637(m, d, Q)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = c
		g = al
		h = Q
		i = E
		j = G
		k = H
		l = z
		n = B
		o = y
		q = r
		p = 4
		goto a
	}
	goto I
J:
	aR = al
	goto K
L:
	if aR != 0 {
		cS = aR
		bK = Q
		aU = E
		bL = G
		aV = H
		goto U
	}
	cL = 0
	am = c + 388
	goto M
O:
	fI = *(*int32)(unsafe.Add(a, uint32(am)))
	aS = *(*int32)(unsafe.Add(a, uint32(fI+V)))
	cO = base.B2i32(aS == -1)
	if aS == -1 {
		bm = c
		bn = V
		bo = an
		bp = am
		bq = cO
		br = aS
		bs = z
		bt = B
		bu = y
		goto c
	}
	aT = cO
	ao = aS
	goto P
Q:
	m.StepsLeft = b - 1
	Fn11637(m, d, ao)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = c
		g = V
		h = an
		i = am
		j = aT
		k = ao
		l = z
		n = B
		o = y
		q = r
		p = 5
		goto a
	}
	goto R
S:
	cP = V + 4
	bJ = an - 1
	if bJ != 0 {
		V = cP
		an = bJ
		cM = aT
		cN = ao
		goto N
	}
	cQ = cP
	cR = bJ
	goto T
V:
	ap = cS
	goto W
X:
	bM = 0
	fO = m.G1
	if fO == 2 {
		goto bV
	}
	W = ap
	X = d
	cT = bM
bW:
	fW = m.G1
	if fW == 2 {
		goto bX
	}
	Y = bM
bY:
	f3 = m.G1
	if f3 == 0 {
		goto bZ
	}
	aq = cT
	cV = bM
b0:
	f4 = m.G1
	cW = 0
	if cV&base.B2i32(f4 == cW) == cW {
		goto b1
	}
	c5 = W
	c6 = aq
b2:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(Y == 4) != 0 {
		goto b3
	}
b4:
	gq = m.G1
	if gq == 0 {
		goto b5
	}
h:
	gA = m.G1
	if gA == 1 {
		f = c
		g = ap
		h = bK
		i = aU
		j = bL
		k = aV
		l = z
		n = B
		o = y
		q = r
		p = 6
		goto a
	}
	goto Y
bV:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 12
	fS = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(bN)))
	fU = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	W = fT
	X = fU
	cT = fV
	goto bW
b:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = au
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = at
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	goto h
bX:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	Y = f2
	goto bY
bZ:
	m.StepsLeft = b - 1
	cU = Fn11714(m, W)
	a = m.M
	b = m.StepsLeft
	aq = cU
	cV = base.B2i32(cU == -1)
	goto b0
b1:
	f5 = m.G1
	cX = 0
	if base.B2i32(f5 == cX)|base.B2i32(Y == cX) != 0 {
		goto b6
	}
b7:
	f7 = m.G1
	if f7 == 0 {
		goto b8
	}
	bO = W
	aW = aq
b9:
	f8 = m.G1
	if aW != 0 {
		goto ca
	}
	cZ = 1
cb:
	if cZ != 0 {
		goto cc
	}
	c3 = bO
	c4 = aW
cd:
	gm = m.G1
	if gm == 0 {
		goto h
	}
	c5 = c3
	c6 = c4
	goto b2
b6:
	m.StepsLeft = b - 1
	Fn11637(m, X, aq)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		as = W
		at = aq
		au = 0
		goto b
	}
	goto b7
b8:
	cY = *(*int32)(unsafe.Add(a, uint32(W+4)))
	bO = cY
	aW = base.B2i32(cY == 0)
	goto b9
ca:
	cZ = f8
	goto cb
cc:
	I = bO
	c0 = aW
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = m.G1
	if f9 == 0 {
		goto cf
	}
	aX = c0
cg:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(Y == 1) != 0 {
		goto ch
	}
ci:
	gd = m.G1
	if gd == 0 {
		goto cj
	}
	aY = aX
ck:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(Y == 2) != 0 {
		goto cl
	}
cm:
	gh = m.G1
	if gh == 0 {
		goto cn
	}
	ar = aY
co:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(Y == 3) != 0 {
		goto cp
	}
cq:
	gl = m.G1
	if gl == 0 {
		goto cr
	}
	c2 = I
cs:
	c3 = c2
	c4 = ar
	goto cd
cf:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(I+12))))
	aX = ga
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn11636(m, X, aX)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gc = m.G1
	if gc == c1 {
		as = I
		at = aX
		au = c1
		goto b
	}
	goto ci
cj:
	ge = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aY = ge
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn11637(m, X, aY)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		as = I
		at = aY
		au = 2
		goto b
	}
	goto cm
cn:
	gi = *(*int32)(unsafe.Add(a, uint32(I+8)))
	ar = gi
	goto co
cp:
	m.StepsLeft = b - 1
	Fn11637(m, X, ar)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		as = I
		at = ar
		au = 3
		goto b
	}
	goto cq
cr:
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if bP != 0 {
		I = bP
		c0 = ar
		goto ce
	}
	c2 = bP
	goto cs
b3:
	m.StepsLeft = b - 1
	Fn12262(m)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		as = c5
		at = c6
		au = 4
		goto b
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	c7 = c + 240
	Z = *(*int32)(unsafe.Add(a, uint32(c7)))
	if Z == 0 {
		goto ct
	}
	aZ = Z & 3
	a0 = *(*int32)(unsafe.Add(a, uint32(c+236)))
	a1 = 0
	if 4 <= uint32(Z) {
		goto cu
	}
	db = a1
	dc = a1
	dd = Z
	de = y
cv:
	bS = a0 + dc<<3 + 4
	df = db
	dg = aZ
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bS)))
	dh = base.B2i32(gH != 0)
	di = dh + df
	dj = bS + 8
	bT = dg - 1
	if bT != 0 {
		bS = dj
		df = di
		dg = bT
		goto cw
	}
	bU = dj
	bV = di
	bW = dh
	bX = dd
	bY = bT
	bZ = a0
	b0 = de
i:
	b1 = bU
	a4 = bV
	a5 = bW
	a6 = bX
	a7 = bY
	a8 = bZ
	aw = c7
	a9 = b0
	goto aa
ct:
	bU = ap
	bV = 0
	bW = aU
	bX = Z
	bY = aV
	bZ = z
	b0 = y
	goto i
cu:
	a2 = Z & -4
	aa = a0 + 28
	c8 = a1
	c9 = a1
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aa-24)))
	a3 = 0
	gD = *(*int32)(unsafe.Add(a, uint32(aa-16)))
	gE = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	gF = *(*int32)(unsafe.Add(a, uint32(aa)))
	bR = base.B2i32(gC != a3) + c8 + base.B2i32(gD != a3) + base.B2i32(gE != a3) + base.B2i32(gF != a3)
	av = c9 + 4
	da = base.B2i32(a2 != av)
	if a2 != av {
		aa = aa + 32
		c8 = bR
		c9 = av
		goto cx
	}
	gG = base.B2i32(aZ == 0)
	if aZ == 0 {
		bU = gG
		bV = bR
		bW = av
		bX = a2
		bY = aZ
		bZ = a0
		b0 = da
		goto i
	}
	db = bR
	dc = av
	dd = a2
	de = da
	goto cv
ab:
	m.StepsLeft = b - 1
	Fn11637(m, d, a4)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		f = c
		g = b1
		h = a4
		i = a5
		j = a6
		k = a7
		l = a8
		n = aw
		o = a9
		q = r
		p = 7
		goto a
	}
	goto ac
ad:
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	b2 = dk
	ba = base.B2i32(dk == 0)
	goto ae
af:
	if ba != 0 {
		dB = b2
		dC = ba
		s = a5
		t = a6
		u = a7
		v = a8
		w = aw
		x = a9
		goto aE
	}
	dl = 0
	ab = c + 232
	ac = c + 240
	ad = c + 236
	goto ag
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(ad)))
	dp = gN + N<<3
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	ae = dq
	af = dp
	R = base.B2i32(dq == 0)
	goto aj
ak:
	if R != 0 {
		aA = b3
		dx = ae
		b5 = af
		goto aB
	}
	gP = *(*int32)(unsafe.Add(a, uint32(af)))
	ax = gP
	goto al
am:
	m.StepsLeft = b - 1
	Fn11637(m, d, N)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		f = c
		g = ax
		h = ae
		i = N
		j = af
		k = ab
		l = ac
		n = ad
		o = R
		q = r
		p = 8
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn11637(m, d, ae)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		f = c
		g = ax
		h = ae
		i = N
		j = af
		k = ab
		l = ac
		n = ad
		o = R
		q = r
		p = 9
		goto a
	}
	goto ap
aq:
	dr = ax
	goto ar
at:
	gW = *(*int32)(unsafe.Add(a, uint32(ab)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW+ay)))
	az = gX
	goto au
av:
	m.StepsLeft = b - 1
	Fn11637(m, d, az)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		f = c
		g = ay
		h = bb
		i = N
		j = az
		k = ab
		l = ac
		n = ad
		o = R
		q = r
		p = 10
		goto a
	}
	goto aw
ax:
	dt = ay + 4
	b4 = bb - 1
	if b4 != 0 {
		ay = dt
		bb = b4
		ds = az
		goto as
	}
	du = dt
	dv = b4
	goto ay
az:
	g2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dw = g2
	goto aA
aC:
	bc = N + 1
	dy = base.B2i32(uint32(bc) < uint32(aA))
	if uint32(bc) < uint32(aA) {
		b3 = aA
		dm = dy
		N = bc
		dn = b5
		do = R
		goto ah
	}
	dz = dy
	dA = bc
	goto aD
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(c+244)))
	dD = base.B2i32(bd == -1)
	if bd == -1 {
		bm = c
		bn = bd
		bo = dD
		bp = s
		bq = t
		br = u
		bs = v
		bt = w
		bu = x
		goto c
	}
	be = bd
	b6 = dD
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn11637(m, d, be)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		f = c
		g = be
		h = b6
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 11
		goto a
	}
	goto aI
aJ:
	dE = *(*int32)(unsafe.Add(a, uint32(c+248)))
	b7 = dE
	bf = base.B2i32(dE == 0)
	goto aK
aL:
	dF = g8
	goto aM
aN:
	C = b7
	dG = bf
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = m.G1
	if g9 == 0 {
		goto cz
	}
	bg = dG
cA:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 12) != 0 {
		goto cB
	}
cC:
	hd = m.G1
	if hd == 0 {
		goto cD
	}
	bh = bg
cE:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 13) != 0 {
		goto cF
	}
cG:
	hh = m.G1
	if hh == 0 {
		goto cH
	}
	bi = bh
cI:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 14) != 0 {
		goto cJ
	}
cK:
	hl = m.G1
	if hl == 0 {
		goto cL
	}
	aB = bi
cM:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 15) != 0 {
		goto cN
	}
cO:
	hp = m.G1
	if hp == 0 {
		goto cP
	}
	dH = C
cQ:
	dI = dH
	dJ = aB
	goto aO
cz:
	ha = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bg = ha
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn11637(m, d, bg)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		f = c
		g = C
		h = bg
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 12
		goto a
	}
	goto cC
cD:
	he = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bh = he
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn11637(m, d, bh)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		f = c
		g = C
		h = bh
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 13
		goto a
	}
	goto cG
cH:
	hi = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bi = hi
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn11637(m, d, bi)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		f = c
		g = C
		h = bi
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 14
		goto a
	}
	goto cK
cL:
	hm = *(*int32)(unsafe.Add(a, uint32(C+16)))
	aB = hm
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn11637(m, d, aB)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = c
		g = C
		h = aB
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 15
		goto a
	}
	goto cO
cP:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b8 != 0 {
		C = b8
		dG = aB
		goto cy
	}
	dH = b8
	goto cQ
aP:
	dK = c + 260
	hr = *(*int32)(unsafe.Add(a, uint32(dK)))
	S = dK
	ag = hr
	goto aQ
aR:
	dL = hs
	goto aS
aT:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 16) != 0 {
		goto cR
	}
cS:
	hv = m.G1
	if hv == 0 {
		dN = S
		aD = ag
		goto a5
	}
	goto aU
cR:
	m.StepsLeft = b - 1
	Fn11636(m, d, 0)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		f = c
		g = S
		h = ag
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 16
		goto a
	}
	goto cS
aV:
	dM = 1
	m.StepsLeft = b - 1
	Fn11636(m, d, dM)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == dM {
		f = c
		g = S
		h = ag
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 17
		goto a
	}
	goto aW
aX:
	hz = *(*int32)(unsafe.Add(a, uint32(c+256)))
	aC = hz
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn11637(m, d, aC)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = c
		g = S
		h = aC
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 18
		goto a
	}
	goto a0
a1:
	hD = *(*int32)(unsafe.Add(a, uint32(S)))
	bj = hD
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn11637(m, d, bj)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		f = c
		g = bj
		h = aC
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 19
		goto a
	}
	goto a4
a6:
	bk = dN
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn12267(m, bk, d)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		f = c
		g = bk
		h = aD
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 20
		goto a
	}
	goto a9
ba:
	aE = bk
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn12267(m, aE, d)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		f = c
		g = aE
		h = aD
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 21
		goto a
	}
	goto bd
be:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c+484))))
	bl = hN
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn11636(m, d, bl)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		f = bl
		g = aE
		h = aD
		i = s
		j = t
		k = u
		l = v
		n = w
		o = x
		q = r
		p = 22
		goto a
	}
	goto bh
bi:
	m.StepsLeft = b
	return
bj:
	dO = 0
	hS = m.G1
	if hS == 2 {
		goto cT
	}
	dP = dO
cU:
	hZ = m.G1
	if hZ == 2 {
		goto cV
	}
	dQ = dO
cW:
	h6 = m.G1
	if h6 == 0 {
		goto cX
	}
	b9 = dP
cY:
	h8 = m.G1
	dR = 0
	if base.B2i32(h8 == dR)|base.B2i32(dQ == dR) != 0 {
		goto cZ
	}
c0:
	ib = m.G1
	if ib == 0 {
		goto c1
	}
c2:
	in = m.G1
	if in == 1 {
		f = bm
		g = bn
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = bt
		o = bu
		q = r
		p = 23
		goto a
	}
	goto bk
cT:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	dP = hY
	goto cU
c3:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + dT
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = b9
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + dT
	goto c2
cV:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	dQ = h5
	goto cW
cX:
	h7 = *(*int32)(unsafe.Add(a, _consts[104]))
	b9 = h7
	goto cY
cZ:
	dS = 1
	m.StepsLeft = b - 1
	h9 = Fn12686(m, 25393853, 33, dS, b9)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == dS {
		goto c3
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
}
