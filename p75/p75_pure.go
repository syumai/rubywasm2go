package p75

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p65"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, ik, il, im, in, io, U, ip, iq, ir, is, it, iu, a9, aG, cN int32
	var bH, bI, bJ, iv, iw, ix, iy, iz, iA, iB, ap, iC, iD, V, bK, ba int32
	var b, iE, cO, cP, ag, ah, ai, iF, n, o, d, I, J, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var p, K, iG, c9, da, aq, aH, iH, q, r, e, L, N, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var s, W, t, C, f, O, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, iI, dM, dN, dO, dP, u, aI, ar int32
	var as, at, iJ, dQ, bL, iK, dR, bb, bc, iL, dS, iM, iN, bM, iO, dT int32
	var dU, bd, dV, iP, dW, dX, dY, iQ, dZ, d0, d1, bN, bO, iR, iS, iT int32
	var iU, d2, d3, d4, d5, d6, d7, d8, iV, v, D, g, P, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, iW int32
	var er, es, et, eu, w, aJ, au, av, aw, iX, ev, bP, iY, ew, be, bf int32
	var iZ, i0, ex, i1, bQ, i2, ey, ez, bg, eA, i3, eB, eC, eD, i4, eE int32
	var eF, eG, bR, bS, i5, i6, i7, i8, eH, eI, eJ, eK, bT, bU, bV, i9 int32
	var x, y, h, Q, R, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, z, X, e4, bW, bX, bY, bZ, ja int32
	var A, E, i, S, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, jb, jc, jd, B, F, j, T, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, je int32
	var jf, jg, jh, ji, aK, b0, aL, fF, fG, fH, ax, ay, aj, ak, al, jj int32
	var bh, fI, fJ, fK, fL, b1, b2, aM, b3, aN, jk, jl, jm, fM, jn, jo int32
	var fN, bi, aO, aP, jp, jq, jr, js, jt, ju, az, jv, jw, jx, jy, jz int32
	var jA, fO, aA, l, b4, fP, aB, jB, jC, jD, jE, jF, jG, jH, bj, jI int32
	var jJ, bk, bl, fQ, jK, jL, fR, b5, jM, jN, jO, bm, aQ, aR, bn, jP int32
	var fS, jQ, fT, jR, jS, Y, jT, jU, fU, jV, bo, bp, Z, jW, fV, bq int32
	var br, jX, jY, fW, jZ, bs, j0, fX, fY, bt, fZ, j1, j2, f0, f1, f2 int32
	var f3, j3, f4, f5, f6, f7, j4, aS, j5, j6, j7, j8, j9, ka, kb, kc int32
	var f8, kd, ke, kf, kg, kh, ki, kj, f9, kk, kl, km, kn, ko, kp, kq int32
	var ga, kr, ks, b6, b7, kt, gb, ku, kv, kw, kx, ky, b8, kz, kA, kB int32
	var gc, bu, b9, kC, kD, kE, kF, kG, kH, kI, gd, kJ, kK, ge, kL, ca int32
	var kM, gf, kN, kO, kP, kQ, kR, kS, kT, kU, kV, cb, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, k4, k5, gg, k6, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li, lj, cc, cd, ce, cf, cg, lk, ll, lm, ln, lo, lp int32
	var aC, lq, lr, ls, lt, lu, gh, lv, bv, lw, lx, ly, lz, bw, bx, by int32
	var lA, ch, lB, lC, lD, lE, lF, aT, lG, lH, lI, lJ, lK, aa, ci, ad int32
	var gi, bz, lL, lM, lN, lO, lP, lQ, lR, cj, lS, bA, lT, bB, lU, gj int32
	var bC, bD, lV, gk, lW, lX, bE, lY, gl, ck, gm, gn, lZ, gp, gq, gr int32
	var gs, l2, gt, l3, l4, gu, gv, gw, gx, l5, l6, l7, l8, l9, ma, aU int32
	var mb, mc, md, me, gy, gz, gA, mf, k, ae, mg, gB, gC, mh, gD, gE int32
	var mi, bF, mj, af, mk, cl, gF, gG, gH, gI, gJ, cm, gK, gL, gM, cn int32
	var gN, ml, co, cp, gO, mm, mn, mo, cq, gP, mp, mq, mr, ms, mt, mu int32
	var cr, cs, ct, cu, cv, mv, aV, mw, mx, my, mz, mA, mB, mC, mD, gQ int32
	var mE, mF, mG, mH, mI, mJ, mK, gR, mL, mM, mN, mO, mP, mQ, mR, gS int32
	var mS, mT, cw, cx, mU, gT, mV, mW, mX, mY, mZ, cy, m0, m1, m2, gU int32
	var bG, cz, m3, m4, m5, m6, m7, m8, m9, gV, na, nb, gW, nc, cA, nd int32
	var gX, ne, nf, ng, nh, ni, nj, nk, nl, nm, cB, nn, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, gY, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, aW, aX, aY, aZ, a0, a1, nL, nM, nN, nO, nP, nQ int32
	var ab, nR, nS, nT int32
	var cC, nU, nV, nW, cD, gZ, g0, a2, cE, cF, g1, g2, g3, cG, G, H int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, aD, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, nX, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, a3, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var a4, hN, cH, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, nY, cI, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, am, an, ao, a5, aE, aF, nZ, n0, n1, n2, n3, ij, cJ int64
	var cK, cL, cM, a6, a7, a8 int64
	_, _, _ = kN, mj, ne
	ac = 0
	cC = 0
	ik = m.G1
	if ik == 2 {
		goto w
	}
	a9 = l0
	aG = l1
	cN = ac
	bH = ac
	bI = ac
	bJ = ac
	cD = cC
	gZ = cC
	g0 = cC
x:
	iv = m.G1
	if iv == 2 {
		goto y
	}
	ap = ac
z:
	iC = m.G1
	if iC == 0 {
		goto A
	}
	ba = a9
	b = cN
	cE = gZ
	cF = g0
B:
	iE = m.G1
	if iE == 0 {
		goto C
	}
	g2 = cE
	g3 = cF
D:
	cO = ba
	cP = aG
	ag = bH
	ah = bI
	ai = bJ
	cG = cD
	G = g2
	H = g3
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iF = m.G1
	if iF == 0 {
		goto F
	}
	aq = cO
	aH = cP
	aD = cG
G:
	iH = m.G1
	if iH == 0 {
		goto H
	}
	u = aq
	aI = aH
	ar = ag
	as = ah
	at = ai
	a3 = aD
I:
	iJ = m.G1
	if iJ == 0 {
		goto J
	}
	bL = aI
K:
	iK = m.G1
	if iK == 0 {
		goto L
	}
	bb = bL
	bc = ar
M:
	iL = m.G1
	dS = 0
	if base.B2i32(iL == dS)|base.B2i32(ap == dS) != 0 {
		goto N
	}
	bM = bb
O:
	iO = m.G1
	if iO == 0 {
		goto P
	}
	dU = bc
Q:
	bd = bM
	dV = dU
R:
	iP = m.G1
	if iP == 0 {
		goto S
	}
	dZ = u
	d0 = dV
T:
	d1 = dZ
	bN = bd
	bO = d0
U:
	iR = m.G1
	if iR == 0 {
		goto V
	}
	d4 = d1
	d5 = bN
	d6 = bO
	d7 = as
	d8 = at
	hB = a3
W:
	iV = m.G1
	if iV == 0 {
		goto X
	}
	w = d4
	aJ = d5
	au = d6
	av = d7
	aw = d8
	a4 = hB
Y:
	iX = m.G1
	if iX == 0 {
		goto Z
	}
	bP = aJ
aa:
	iY = m.G1
	if iY == 0 {
		goto ab
	}
	be = bP
	bf = au
ac:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(ap == 1) != 0 {
		goto ad
	}
	bQ = be
ae:
	i2 = m.G1
	if i2 == 0 {
		goto af
	}
	ez = bf
ag:
	bg = bQ
	eA = ez
ah:
	i3 = m.G1
	if i3 == 0 {
		goto ai
	}
	eE = w
	eF = eA
aj:
	eG = eE
	bR = bg
	bS = eF
ak:
	i5 = m.G1
	if i5 == 0 {
		goto al
	}
	eJ = eG
	eK = bR
	bT = bS
	bU = av
	bV = aw
	cH = a4
am:
	i9 = m.G1
	if i9 == 0 {
		goto an
	}
	e4 = eJ
	bW = eK
	bX = bT
	bY = bU
	bZ = bV
	cI = cH
ao:
	ja = m.G1
	if ja == 0 {
		goto ap
	}
	fG = e4
	fH = bW
aq:
	ax = fG
	ay = fH
	aj = bX
	ak = bY
	al = bZ
	am = cI
	an = G
	ao = H
k:
	jj = m.G1
	if jj == 0 {
		goto ar
	}
	fK = ax
	fL = ay
as:
	b1 = fK
	b2 = fL
	aM = aj
	b3 = ak
	aN = al
	a5 = am
	aE = an
	aF = ao
p:
	jk = m.G1
	if jk == 0 {
		goto at
	}
	bi = b1
	aO = b2
	aP = b3
au:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(ap == 2) != 0 {
		goto av
	}
aw:
	lu = m.G1
	if lu == 0 {
		goto ax
	}
	bv = bi
ay:
	lw = m.G1
	if lw == 0 {
		goto az
	}
	bw = bv
	bx = aO
	by = aP
aA:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(ap == 3) != 0 {
		goto aB
	}
aC:
	gy = bw
	gz = bx
	gA = by
aD:
	mf = m.G1
	if mf == 0 {
		goto aE
	}
	cr = gy
	cs = gz
	ct = aM
	cu = gA
	cv = aN
	cK = a5
	cL = aE
	cM = aF
q:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(ap == 4) != 0 {
		goto aF
	}
aG:
	nK = m.G1
	if nK == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 48
	io = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(U)))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(U)+12))
	nU = *(*int64)(unsafe.Add(a, uint32(U)+16))
	is = *(*int32)(unsafe.Add(a, uint32(U)+24))
	nV = *(*int64)(unsafe.Add(a, uint32(U)+28))
	nW = *(*int64)(unsafe.Add(a, uint32(U)+36))
	it = *(*int32)(unsafe.Add(a, uint32(U)+44))
	iu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a9 = ip
	aG = iu
	cN = iq
	bH = ir
	bI = is
	bJ = it
	cD = nU
	gZ = nW
	g0 = nV
	goto x
l:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = a1
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aY
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(ab)+28)) = a8
	*(*int64)(unsafe.Add(a, uint32(ab)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = a0
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 48
	m.StepsLeft = c
	return 0
y:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	ap = iB
	goto z
A:
	iD = m.G0
	V = iD - 96
	m.G0 = V
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = bK
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = bK
	*(*int64)(unsafe.Add(a, uint32(V)+64)) = a2
	*(*int64)(unsafe.Add(a, uint32(V)+56)) = a2
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = a9
	*(*int32)(unsafe.Add(a, uint32(V)+52)) = a9 + aG
	ba = base.B2i32(aG <= bK)
	b = V
	cE = a2
	cF = a2
	goto B
C:
	if ba != 0 {
		b1 = ba
		b2 = aG
		aM = bH
		b3 = bI
		aN = bJ
		a5 = cD
		aE = cE
		aF = cF
		goto p
	}
	g1 = 0
	g2 = g1
	g3 = g1
	goto D
F:
	n = b + 48
	o = b + 32
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(I) <= uint32(d) {
		p = 0
		goto e
	}
	J = 1
	cQ = d + J
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	cR = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	g4 = base.I64_extend_i32_u(cR & 127)
	*(*int64)(unsafe.Add(a, uint32(o))) = g4
	if 0 <= cR {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cQ) {
		goto aI
	}
	cS = d + 2
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	cT = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	g5 = base.I64_extend_i32_u(cT&127)<<7 | g4
	*(*int64)(unsafe.Add(a, uint32(o))) = g5
	if 0 <= cT {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cS) {
		goto aJ
	}
	cU = d + 3
	*(*int32)(unsafe.Add(a, uint32(n))) = cU
	cV = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	g6 = base.I64_extend_i32_u(cV&127)<<14 | g5
	*(*int64)(unsafe.Add(a, uint32(o))) = g6
	if 0 <= cV {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cU) {
		goto aK
	}
	cW = d + 4
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	cX = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	g7 = base.I64_extend_i32_u(cX&127)<<21 | g6
	*(*int64)(unsafe.Add(a, uint32(o))) = g7
	if 0 <= cX {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cW) {
		goto aL
	}
	cY = d + 5
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	g8 = base.I64_extend_i32_u(cZ&127)<<28 | g7
	*(*int64)(unsafe.Add(a, uint32(o))) = g8
	if 0 <= cZ {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cY) {
		goto aM
	}
	c0 = d + 6
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	g9 = base.I64_extend_i32_u(c1&127)<<35 | g8
	*(*int64)(unsafe.Add(a, uint32(o))) = g9
	if 0 <= c1 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c0) {
		goto aN
	}
	c2 = d + 7
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	ha = base.I64_extend_i32_u(c3&127)<<42 | g9
	*(*int64)(unsafe.Add(a, uint32(o))) = ha
	if 0 <= c3 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c2) {
		goto aO
	}
	c4 = d + 8
	*(*int32)(unsafe.Add(a, uint32(n))) = c4
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	hb = base.I64_extend_i32_u(c5&127)<<49 | ha
	*(*int64)(unsafe.Add(a, uint32(o))) = hb
	if 0 <= c5 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c4) {
		goto aP
	}
	c6 = d + 9
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	hc = base.I64_extend_i32_u(c7&127)<<56 | hb
	*(*int64)(unsafe.Add(a, uint32(o))) = hc
	if 0 <= c7 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c6) {
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d + 10
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(c8)<<63 | hc
	p = base.B2i32(0 <= c8)
e:
	K = p
h:
	iG = base.B2i32(K == 0)
	if K == 0 {
		b1 = iG
		b2 = o
		aM = ag
		b3 = ah
		aN = ai
		a5 = cG
		aE = G
		aF = H
		goto p
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c9 = base.I32_wrap_i64(hd) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	he = int64(uint64(hd) >> 3)
	da = base.I32_wrap_i64(he)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = da
	aq = da - 1
	aH = c9
	aD = he
	goto G
aI:
	K = 0
	goto h
aJ:
	K = 0
	goto h
aK:
	K = 0
	goto h
aL:
	K = 0
	goto h
aM:
	K = 0
	goto h
aN:
	K = 0
	goto h
aO:
	K = 0
	goto h
aP:
	K = 0
	goto h
H:
	switch aq {
	case 0:
		goto aQ
	case 1:
	case 2:
		d4 = aq
		d5 = aH
		d6 = ag
		d7 = ah
		d8 = ai
		hB = aD
		goto W
	case 3:
		eJ = aq
		eK = aH
		bT = ag
		bU = ah
		bV = ai
		cH = aD
		goto am
	default:
		e4 = aq
		bW = aH
		bX = ag
		bY = ah
		bZ = ai
		cI = aD
		goto ao
	}
	hp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hp
	t = b + 48
	C = b + 32
	*(*int64)(unsafe.Add(a, uint32(C))) = hp
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(O) <= uint32(f) {
		goto a
	}
	du = f + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	dv = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	hq = base.I64_extend_i32_u(dv & 127)
	*(*int64)(unsafe.Add(a, uint32(C))) = hq
	if 0 <= dv {
		goto a
	}
	if uint32(O) <= uint32(du) {
		goto a
	}
	dw = f + 2
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	dx = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	hr = base.I64_extend_i32_u(dx&127)<<7 | hq
	*(*int64)(unsafe.Add(a, uint32(C))) = hr
	if 0 <= dx {
		goto a
	}
	if uint32(O) <= uint32(dw) {
		goto a
	}
	dy = f + 3
	*(*int32)(unsafe.Add(a, uint32(t))) = dy
	dz = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	hs = base.I64_extend_i32_u(dz&127)<<14 | hr
	*(*int64)(unsafe.Add(a, uint32(C))) = hs
	if 0 <= dz {
		goto a
	}
	if uint32(O) <= uint32(dy) {
		goto a
	}
	dA = f + 4
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	dB = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	ht = base.I64_extend_i32_u(dB&127)<<21 | hs
	*(*int64)(unsafe.Add(a, uint32(C))) = ht
	if 0 <= dB {
		goto a
	}
	if uint32(O) <= uint32(dA) {
		goto a
	}
	dC = f + 5
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	dD = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	hu = base.I64_extend_i32_u(dD&127)<<28 | ht
	*(*int64)(unsafe.Add(a, uint32(C))) = hu
	if 0 <= dD {
		goto a
	}
	if uint32(O) <= uint32(dC) {
		goto a
	}
	dE = f + 6
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	dF = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	hv = base.I64_extend_i32_u(dF&127)<<35 | hu
	*(*int64)(unsafe.Add(a, uint32(C))) = hv
	if 0 <= dF {
		goto a
	}
	if uint32(O) <= uint32(dE) {
		goto a
	}
	dG = f + 7
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	dH = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	hw = base.I64_extend_i32_u(dH&127)<<42 | hv
	*(*int64)(unsafe.Add(a, uint32(C))) = hw
	if 0 <= dH {
		goto a
	}
	if uint32(O) <= uint32(dG) {
		goto a
	}
	dI = f + 8
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	hx = base.I64_extend_i32_u(dJ&127)<<49 | hw
	*(*int64)(unsafe.Add(a, uint32(C))) = hx
	if 0 <= dJ {
		goto a
	}
	if uint32(O) <= uint32(dI) {
		goto a
	}
	dK = f + 9
	*(*int32)(unsafe.Add(a, uint32(t))) = dK
	dL = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	hy = base.I64_extend_i32_u(dL&127)<<56 | hx
	*(*int64)(unsafe.Add(a, uint32(C))) = hy
	if 0 <= dL {
		goto a
	}
	if uint32(O) <= uint32(dK) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f + 10
	iI = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(iI)<<63 | hy
a:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dN = base.I32_wrap_i64(hz)
	dO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dP = dN + dO
	u = dN
	aI = dM
	ar = base.B2i32(uint32(dP) <= uint32(dM))
	as = dO
	at = dP
	a3 = hz
	goto I
aQ:
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hf
	q = b + 48
	r = b + 32
	*(*int64)(unsafe.Add(a, uint32(r))) = hf
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(L) <= uint32(e) {
		s = 0
		goto f
	}
	N = 1
	db = e + N
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	dc = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	hg = base.I64_extend_i32_u(dc & 127)
	*(*int64)(unsafe.Add(a, uint32(r))) = hg
	if 0 <= dc {
		s = N
		goto f
	}
	if uint32(L) <= uint32(db) {
		goto aR
	}
	dd = e + 2
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	de = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	hh = base.I64_extend_i32_u(de&127)<<7 | hg
	*(*int64)(unsafe.Add(a, uint32(r))) = hh
	if 0 <= de {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dd) {
		goto aS
	}
	df = e + 3
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	dg = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	hi = base.I64_extend_i32_u(dg&127)<<14 | hh
	*(*int64)(unsafe.Add(a, uint32(r))) = hi
	if 0 <= dg {
		s = N
		goto f
	}
	if uint32(L) <= uint32(df) {
		goto aT
	}
	dh = e + 4
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	di = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	hj = base.I64_extend_i32_u(di&127)<<21 | hi
	*(*int64)(unsafe.Add(a, uint32(r))) = hj
	if 0 <= di {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dh) {
		goto aU
	}
	dj = e + 5
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	dk = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	hk = base.I64_extend_i32_u(dk&127)<<28 | hj
	*(*int64)(unsafe.Add(a, uint32(r))) = hk
	if 0 <= dk {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dj) {
		goto aV
	}
	dl = e + 6
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	dm = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	hl = base.I64_extend_i32_u(dm&127)<<35 | hk
	*(*int64)(unsafe.Add(a, uint32(r))) = hl
	if 0 <= dm {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dl) {
		goto aW
	}
	dn = e + 7
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	do = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	hm = base.I64_extend_i32_u(do&127)<<42 | hl
	*(*int64)(unsafe.Add(a, uint32(r))) = hm
	if 0 <= do {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dn) {
		goto aX
	}
	dp = e + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	dq = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	hn = base.I64_extend_i32_u(dq&127)<<49 | hm
	*(*int64)(unsafe.Add(a, uint32(r))) = hn
	if 0 <= dq {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dp) {
		goto aY
	}
	dr = e + 9
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	ds = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	ho = base.I64_extend_i32_u(ds&127)<<56 | hn
	*(*int64)(unsafe.Add(a, uint32(r))) = ho
	if 0 <= ds {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dr) {
		s = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e + 10
	dt = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(dt)<<63 | ho
	s = base.B2i32(0 <= dt)
f:
	W = s
i:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ax = W
	ay = r
	aj = ag
	ak = ah
	al = ai
	am = aD
	an = G
	ao = nX
	goto k
aR:
	W = 0
	goto i
aS:
	W = 0
	goto i
aT:
	W = 0
	goto i
aU:
	W = 0
	goto i
aV:
	W = 0
	goto i
aW:
	W = 0
	goto i
aX:
	W = 0
	goto i
aY:
	W = 0
	goto i
J:
	if ar == 0 {
		goto aZ
	}
	if 2147483639 <= uint32(u) {
		cr = u
		cs = aI
		ct = ar
		cu = as
		cv = at
		cK = a3
		cL = G
		cM = H
		goto q
	}
	bL = base.B2i32(10 < uint32(u))
	goto K
aZ:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(dQ)
	d1 = u
	bN = aI
	bO = ar
	goto U
L:
	if bL != 0 {
		dR = u & 2147483640
		bb = dR + 8
		bc = dR
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(a3)
	bd = b + 32
	dV = ar
	goto R
N:
	m.StepsLeft = c - 1
	iM = Fn9650(m, bb)
	a = m.M
	c = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		aW = u
		aX = bb
		aY = bc
		aZ = as
		a0 = at
		a6 = a3
		a7 = G
		a8 = H
		a1 = 0
		goto l
	}
	bM = iM
	goto O
P:
	dT = bc - 2147483640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	dU = dT
	goto Q
S:
	dW = 0
	dX = base.B2i32(u == dW)
	if dX == dW {
		goto a0
	}
a1:
	dY = u + bd
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(iQ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dZ = dY
	d0 = dX
	goto T
a0:
	base.MemoryCopy(m, bd, as, u)
	goto a1
V:
	iS = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if iS < 0 {
		goto a2
	}
	d2 = bN
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	hA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hA
	ax = d3
	ay = d2
	aj = bO
	ak = as
	al = at
	am = hA
	an = G
	ao = H
	goto k
a2:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn9834(m, iU)
	a = m.M
	c = m.StepsLeft
	d2 = iT & 2147483647
	goto a3
X:
	hC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hC
	v = b + 48
	D = b + 32
	*(*int64)(unsafe.Add(a, uint32(D))) = hC
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(P) <= uint32(g) {
		goto b
	}
	d9 = g + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	ea = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	hD = base.I64_extend_i32_u(ea & 127)
	*(*int64)(unsafe.Add(a, uint32(D))) = hD
	if 0 <= ea {
		goto b
	}
	if uint32(P) <= uint32(d9) {
		goto b
	}
	eb = g + 2
	*(*int32)(unsafe.Add(a, uint32(v))) = eb
	ec = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	hE = base.I64_extend_i32_u(ec&127)<<7 | hD
	*(*int64)(unsafe.Add(a, uint32(D))) = hE
	if 0 <= ec {
		goto b
	}
	if uint32(P) <= uint32(eb) {
		goto b
	}
	ed = g + 3
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	ee = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	hF = base.I64_extend_i32_u(ee&127)<<14 | hE
	*(*int64)(unsafe.Add(a, uint32(D))) = hF
	if 0 <= ee {
		goto b
	}
	if uint32(P) <= uint32(ed) {
		goto b
	}
	ef = g + 4
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	eg = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	hG = base.I64_extend_i32_u(eg&127)<<21 | hF
	*(*int64)(unsafe.Add(a, uint32(D))) = hG
	if 0 <= eg {
		goto b
	}
	if uint32(P) <= uint32(ef) {
		goto b
	}
	eh = g + 5
	*(*int32)(unsafe.Add(a, uint32(v))) = eh
	ei = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	hH = base.I64_extend_i32_u(ei&127)<<28 | hG
	*(*int64)(unsafe.Add(a, uint32(D))) = hH
	if 0 <= ei {
		goto b
	}
	if uint32(P) <= uint32(eh) {
		goto b
	}
	ej = g + 6
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	ek = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	hI = base.I64_extend_i32_u(ek&127)<<35 | hH
	*(*int64)(unsafe.Add(a, uint32(D))) = hI
	if 0 <= ek {
		goto b
	}
	if uint32(P) <= uint32(ej) {
		goto b
	}
	el = g + 7
	*(*int32)(unsafe.Add(a, uint32(v))) = el
	em = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	hJ = base.I64_extend_i32_u(em&127)<<42 | hI
	*(*int64)(unsafe.Add(a, uint32(D))) = hJ
	if 0 <= em {
		goto b
	}
	if uint32(P) <= uint32(el) {
		goto b
	}
	en = g + 8
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	eo = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	hK = base.I64_extend_i32_u(eo&127)<<49 | hJ
	*(*int64)(unsafe.Add(a, uint32(D))) = hK
	if 0 <= eo {
		goto b
	}
	if uint32(P) <= uint32(en) {
		goto b
	}
	ep = g + 9
	*(*int32)(unsafe.Add(a, uint32(v))) = ep
	eq = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	hL = base.I64_extend_i32_u(eq&127)<<56 | hK
	*(*int64)(unsafe.Add(a, uint32(D))) = hL
	if 0 <= eq {
		goto b
	}
	if uint32(P) <= uint32(ep) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g + 10
	iW = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_extend_i32_u(iW)<<63 | hL
b:
	er = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	es = base.I32_wrap_i64(hM)
	et = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eu = es + et
	w = es
	aJ = er
	au = base.B2i32(uint32(eu) <= uint32(er))
	av = et
	aw = eu
	a4 = hM
	goto Y
Z:
	if au == 0 {
		goto a4
	}
	if 2147483639 <= uint32(w) {
		cr = w
		cs = aJ
		ct = au
		cu = av
		cv = aw
		cK = a4
		cL = G
		cM = H
		goto q
	}
	bP = base.B2i32(10 < uint32(w))
	goto aa
a4:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(ev)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ev)
	eG = w
	bR = aJ
	bS = au
	goto ak
ab:
	if bP != 0 {
		ew = w & 2147483640
		be = ew + 8
		bf = ew
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(a4)
	bg = b + 32
	eA = au
	goto ah
ad:
	m.StepsLeft = c - 1
	i0 = Fn9650(m, be)
	a = m.M
	c = m.StepsLeft
	ex = 1
	i1 = m.G1
	if i1 == ex {
		aW = w
		aX = be
		aY = bf
		aZ = av
		a0 = aw
		a6 = a4
		a7 = G
		a8 = H
		a1 = ex
		goto l
	}
	bQ = i0
	goto ae
af:
	ey = bf - 2147483640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	ez = ey
	goto ag
ai:
	eB = 0
	eC = base.B2i32(w == eB)
	if eC == eB {
		goto a5
	}
a6:
	eD = w + bg
	i4 = 0
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(i4)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	eE = eD
	eF = eC
	goto aj
a5:
	base.MemoryCopy(m, bg, av, w)
	goto a6
al:
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if i6 < 0 {
		goto a7
	}
	eH = bR
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	hN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hN
	ax = eI
	ay = eH
	aj = bS
	ak = av
	al = aw
	am = hN
	an = G
	ao = H
	goto k
a7:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn9834(m, i8)
	a = m.M
	c = m.StepsLeft
	eH = i7 & 2147483647
	goto a8
an:
	hO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hO
	x = b + 48
	y = b + 32
	*(*int64)(unsafe.Add(a, uint32(y))) = hO
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(Q) <= uint32(h) {
		z = 0
		goto g
	}
	R = 1
	eL = h + R
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	eM = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	hP = base.I64_extend_i32_u(eM & 127)
	*(*int64)(unsafe.Add(a, uint32(y))) = hP
	if 0 <= eM {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eL) {
		goto a9
	}
	eN = h + 2
	*(*int32)(unsafe.Add(a, uint32(x))) = eN
	eO = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	hQ = base.I64_extend_i32_u(eO&127)<<7 | hP
	*(*int64)(unsafe.Add(a, uint32(y))) = hQ
	if 0 <= eO {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eN) {
		goto ba
	}
	eP = h + 3
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	hR = base.I64_extend_i32_u(eQ&127)<<14 | hQ
	*(*int64)(unsafe.Add(a, uint32(y))) = hR
	if 0 <= eQ {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eP) {
		goto bb
	}
	eR = h + 4
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	eS = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	hS = base.I64_extend_i32_u(eS&127)<<21 | hR
	*(*int64)(unsafe.Add(a, uint32(y))) = hS
	if 0 <= eS {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eR) {
		goto bc
	}
	eT = h + 5
	*(*int32)(unsafe.Add(a, uint32(x))) = eT
	eU = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	hT = base.I64_extend_i32_u(eU&127)<<28 | hS
	*(*int64)(unsafe.Add(a, uint32(y))) = hT
	if 0 <= eU {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eT) {
		goto bd
	}
	eV = h + 6
	*(*int32)(unsafe.Add(a, uint32(x))) = eV
	eW = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	hU = base.I64_extend_i32_u(eW&127)<<35 | hT
	*(*int64)(unsafe.Add(a, uint32(y))) = hU
	if 0 <= eW {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eV) {
		goto be
	}
	eX = h + 7
	*(*int32)(unsafe.Add(a, uint32(x))) = eX
	eY = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	hV = base.I64_extend_i32_u(eY&127)<<42 | hU
	*(*int64)(unsafe.Add(a, uint32(y))) = hV
	if 0 <= eY {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eX) {
		goto bf
	}
	eZ = h + 8
	*(*int32)(unsafe.Add(a, uint32(x))) = eZ
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	hW = base.I64_extend_i32_u(e0&127)<<49 | hV
	*(*int64)(unsafe.Add(a, uint32(y))) = hW
	if 0 <= e0 {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eZ) {
		goto bg
	}
	e1 = h + 9
	*(*int32)(unsafe.Add(a, uint32(x))) = e1
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	hX = base.I64_extend_i32_u(e2&127)<<56 | hW
	*(*int64)(unsafe.Add(a, uint32(y))) = hX
	if 0 <= e2 {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(e1) {
		z = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h + 10
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+9)))
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(e3)<<63 | hX
	z = base.B2i32(0 <= e3)
g:
	X = z
j:
	nY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ax = X
	ay = y
	aj = bT
	ak = bU
	al = bV
	am = cH
	an = nY
	ao = H
	goto k
a9:
	X = 0
	goto j
ba:
	X = 0
	goto j
bb:
	X = 0
	goto j
bc:
	X = 0
	goto j
bd:
	X = 0
	goto j
be:
	X = 0
	goto j
bf:
	X = 0
	goto j
bg:
	X = 0
	goto j
ap:
	switch bW {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	case 5:
		goto bk
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK = ji
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	b0 = aK
bl:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fF = base.B2i32(uint32(b0) <= uint32(aL))
	if uint32(b0) <= uint32(aL) {
		ax = fF
		ay = aL
		aj = bX
		ak = bY
		al = bZ
		am = cI
		an = G
		ao = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	fG = fF
	fH = aL
	goto aq
bk:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = jh + 4
	goto m
bj:
	h8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h8
	B = b + 48
	F = b + 32
	*(*int64)(unsafe.Add(a, uint32(F))) = h8
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(T) <= uint32(j) {
		goto c
	}
	fn = j + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	fo = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	h9 = base.I64_extend_i32_u(fo & 127)
	*(*int64)(unsafe.Add(a, uint32(F))) = h9
	if 0 <= fo {
		goto c
	}
	if uint32(T) <= uint32(fn) {
		goto c
	}
	fp = j + 2
	*(*int32)(unsafe.Add(a, uint32(B))) = fp
	fq = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	ia = base.I64_extend_i32_u(fq&127)<<7 | h9
	*(*int64)(unsafe.Add(a, uint32(F))) = ia
	if 0 <= fq {
		goto c
	}
	if uint32(T) <= uint32(fp) {
		goto c
	}
	fr = j + 3
	*(*int32)(unsafe.Add(a, uint32(B))) = fr
	fs = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	ib = base.I64_extend_i32_u(fs&127)<<14 | ia
	*(*int64)(unsafe.Add(a, uint32(F))) = ib
	if 0 <= fs {
		goto c
	}
	if uint32(T) <= uint32(fr) {
		goto c
	}
	ft = j + 4
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	fu = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	ic = base.I64_extend_i32_u(fu&127)<<21 | ib
	*(*int64)(unsafe.Add(a, uint32(F))) = ic
	if 0 <= fu {
		goto c
	}
	if uint32(T) <= uint32(ft) {
		goto c
	}
	fv = j + 5
	*(*int32)(unsafe.Add(a, uint32(B))) = fv
	fw = int32(*(*int8)(unsafe.Add(a, uint32(j)+4)))
	id = base.I64_extend_i32_u(fw&127)<<28 | ic
	*(*int64)(unsafe.Add(a, uint32(F))) = id
	if 0 <= fw {
		goto c
	}
	if uint32(T) <= uint32(fv) {
		goto c
	}
	fx = j + 6
	*(*int32)(unsafe.Add(a, uint32(B))) = fx
	fy = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	ie = base.I64_extend_i32_u(fy&127)<<35 | id
	*(*int64)(unsafe.Add(a, uint32(F))) = ie
	if 0 <= fy {
		goto c
	}
	if uint32(T) <= uint32(fx) {
		goto c
	}
	fz = j + 7
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	fA = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	ig = base.I64_extend_i32_u(fA&127)<<42 | ie
	*(*int64)(unsafe.Add(a, uint32(F))) = ig
	if 0 <= fA {
		goto c
	}
	if uint32(T) <= uint32(fz) {
		goto c
	}
	fB = j + 8
	*(*int32)(unsafe.Add(a, uint32(B))) = fB
	fC = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	ih = base.I64_extend_i32_u(fC&127)<<49 | ig
	*(*int64)(unsafe.Add(a, uint32(F))) = ih
	if 0 <= fC {
		goto c
	}
	if uint32(T) <= uint32(fB) {
		goto c
	}
	fD = j + 9
	*(*int32)(unsafe.Add(a, uint32(B))) = fD
	fE = int32(*(*int8)(unsafe.Add(a, uint32(j)+8)))
	ii = base.I64_extend_i32_u(fE&127)<<56 | ih
	*(*int64)(unsafe.Add(a, uint32(F))) = ii
	if 0 <= fE {
		goto c
	}
	if uint32(T) <= uint32(fD) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = j + 10
	je = int32(*(*int8)(unsafe.Add(a, uint32(j)+9)))
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(je)<<63 | ii
c:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = jf + jg
	goto m
bi:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = jd + 8
	goto m
bh:
	hY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hY
	A = b + 48
	E = b + 32
	*(*int64)(unsafe.Add(a, uint32(E))) = hY
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	S = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(S) <= uint32(i) {
		goto d
	}
	e5 = i + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	hZ = base.I64_extend_i32_u(e6 & 127)
	*(*int64)(unsafe.Add(a, uint32(E))) = hZ
	if 0 <= e6 {
		goto d
	}
	if uint32(S) <= uint32(e5) {
		goto d
	}
	e7 = i + 2
	*(*int32)(unsafe.Add(a, uint32(A))) = e7
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	h0 = base.I64_extend_i32_u(e8&127)<<7 | hZ
	*(*int64)(unsafe.Add(a, uint32(E))) = h0
	if 0 <= e8 {
		goto d
	}
	if uint32(S) <= uint32(e7) {
		goto d
	}
	e9 = i + 3
	*(*int32)(unsafe.Add(a, uint32(A))) = e9
	fa = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	h1 = base.I64_extend_i32_u(fa&127)<<14 | h0
	*(*int64)(unsafe.Add(a, uint32(E))) = h1
	if 0 <= fa {
		goto d
	}
	if uint32(S) <= uint32(e9) {
		goto d
	}
	fb = i + 4
	*(*int32)(unsafe.Add(a, uint32(A))) = fb
	fc = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	h2 = base.I64_extend_i32_u(fc&127)<<21 | h1
	*(*int64)(unsafe.Add(a, uint32(E))) = h2
	if 0 <= fc {
		goto d
	}
	if uint32(S) <= uint32(fb) {
		goto d
	}
	fd = i + 5
	*(*int32)(unsafe.Add(a, uint32(A))) = fd
	fe = int32(*(*int8)(unsafe.Add(a, uint32(i)+4)))
	h3 = base.I64_extend_i32_u(fe&127)<<28 | h2
	*(*int64)(unsafe.Add(a, uint32(E))) = h3
	if 0 <= fe {
		goto d
	}
	if uint32(S) <= uint32(fd) {
		goto d
	}
	ff = i + 6
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	fg = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	h4 = base.I64_extend_i32_u(fg&127)<<35 | h3
	*(*int64)(unsafe.Add(a, uint32(E))) = h4
	if 0 <= fg {
		goto d
	}
	if uint32(S) <= uint32(ff) {
		goto d
	}
	fh = i + 7
	*(*int32)(unsafe.Add(a, uint32(A))) = fh
	fi = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	h5 = base.I64_extend_i32_u(fi&127)<<42 | h4
	*(*int64)(unsafe.Add(a, uint32(E))) = h5
	if 0 <= fi {
		goto d
	}
	if uint32(S) <= uint32(fh) {
		goto d
	}
	fj = i + 8
	*(*int32)(unsafe.Add(a, uint32(A))) = fj
	fk = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	h6 = base.I64_extend_i32_u(fk&127)<<49 | h5
	*(*int64)(unsafe.Add(a, uint32(E))) = h6
	if 0 <= fk {
		goto d
	}
	if uint32(S) <= uint32(fj) {
		goto d
	}
	fl = i + 9
	*(*int32)(unsafe.Add(a, uint32(A))) = fl
	fm = int32(*(*int8)(unsafe.Add(a, uint32(i)+8)))
	h7 = base.I64_extend_i32_u(fm&127)<<56 | h6
	*(*int64)(unsafe.Add(a, uint32(E))) = h7
	if 0 <= fm {
		goto d
	}
	if uint32(S) <= uint32(fl) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = i + 10
	jb = int32(*(*int8)(unsafe.Add(a, uint32(i)+9)))
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(jb)<<63 | h7
d:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b0 = jc
	goto bl
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fJ = base.B2i32(uint32(fI) < uint32(bh))
	if uint32(fI) < uint32(bh) {
		cO = fJ
		cP = bh
		ag = aj
		ah = ak
		ai = al
		cG = am
		G = an
		H = ao
		goto E
	}
	fK = fJ
	fL = bh
	goto as
at:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jm = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if jm < 0 {
		goto bm
	}
	fM = b + 80
bn:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jo = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if jo < 0 {
		goto bo
	}
	fN = b - -64
bp:
	bi = b + 32
	aO = fM
	aP = fN
	goto au
bm:
	fM = jl
	goto bn
bo:
	fN = jn
	goto bp
av:
	jq = m.G1
	if jq == 2 {
		goto bq
	}
	fO = 0
	aA = aP
	l = bi
	b4 = aO
	fP = ac
	aB = ac
br:
	jB = m.G1
	if jB == 2 {
		goto bs
	}
	bj = ac
bt:
	jI = m.G1
	if jI == 0 {
		goto bu
	}
	aQ = fO
	aR = b4
	bn = fP
bv:
	jP = m.G1
	if aR != 0 {
		goto bw
	}
	fS = 1
bx:
	if fS != 0 {
		goto by
	}
	fU = aA
bz:
	jV = m.G1
	if jV == 0 {
		goto bA
	}
	bp = aQ
	Z = fU
bB:
	jW = m.G1
	if jW == 0 {
		goto bC
	}
	bq = bp
	br = aB
bD:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bj == 1) != 0 {
		goto bE
	}
	bs = bq
bF:
	j0 = m.G1
	if j0 == 0 {
		goto bG
	}
	fX = l
bH:
	fY = bs
	bt = fX
	fZ = br
bI:
	j1 = m.G1
	if j1 == 0 {
		goto bJ
	}
bK:
	f0 = fY
	f1 = Z
	f2 = bt
	f3 = fZ
bL:
	j3 = m.G1
	if j3 == 0 {
		goto bM
	}
	f4 = f0
	f5 = f1
	f6 = f2
	f7 = f3
bN:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(bj == 2) != 0 {
		goto bO
	}
bP:
	lj = m.G1
	if lj == 0 {
		goto bQ
	}
r:
	lt = m.G1
	if lt == 1 {
		aW = bi
		aX = aO
		aY = aM
		aZ = aP
		a0 = aN
		a6 = a5
		a7 = aE
		a8 = aF
		a1 = 2
		goto l
	}
	goto aw
bq:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 24
	ju = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(az)))
	jw = *(*int32)(unsafe.Add(a, uint32(az)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(az)+16))
	jy = *(*int32)(unsafe.Add(a, uint32(az)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(az)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fO = jA
	aA = jw
	l = jv
	b4 = jz
	fP = jx
	aB = jy
	goto br
n:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = cg
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = cf
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 24
	goto r
bs:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	bj = jH
	goto bt
bu:
	jJ = m.G0
	bk = jJ - 16
	m.G0 = bk
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bl
	fQ = bk + 12
	if aF != 1 {
		bm = bl
		goto o
	}
	jK = *(*int32)(unsafe.Add(a, _consts[0]))
	if jK == 0 {
		bm = bl
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b4
	*(*int32)(unsafe.Add(a, _consts[2])) = base.B2i32(aE == 1)
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if jL != 0 {
		goto bR
	}
	fR = 16963853
bS:
	*(*int32)(unsafe.Add(a, _consts[3])) = fR
	b5 = 0
	m.StepsLeft = c - 1
	jM = Fn9627(m, 2, b5, b5)
	a = m.M
	c = m.StepsLeft
	if jM == b5 {
		bm = bl
		goto o
	}
	jN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = jN
	jO = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = jO
o:
	aQ = fQ
	aR = bm
	bn = bk
	goto bv
bR:
	fR = aA
	goto bS
bw:
	fS = jP
	goto bx
by:
	jQ = m.G1
	fT = 0
	if base.B2i32(jQ == fT)|base.B2i32(bj == fT) != 0 {
		goto bT
	}
	Y = aA
bU:
	jT = m.G1
	if jT == 0 {
		goto bV
	}
	fU = Y
	goto bz
bT:
	m.StepsLeft = c - 1
	jR = Fn9650(m, 32)
	a = m.M
	c = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		cc = aQ
		cd = aA
		ce = l
		cf = aB
		cg = 0
		goto n
	}
	Y = jR
	goto bU
bV:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = -9223371899415822305
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	jU = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+31)) = uint8(jU)
	nZ = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(Y))) = nZ
	n0 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = n0
	n1 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = n1
	n2 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(Y)+23)) = n2
	f0 = aQ
	f1 = Y
	f2 = l
	f3 = aB
	goto bL
bA:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if 2147483639 <= uint32(bo) {
		f4 = aQ
		f5 = bo
		f6 = l
		f7 = aB
		goto bN
	}
	bp = base.B2i32(10 < uint32(bo))
	Z = bo
	goto bB
bC:
	if bp != 0 {
		fV = Z & 2147483640
		bq = fV + 8
		br = fV
		goto bD
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(Z)
	fY = bp
	bt = l
	fZ = aB
	goto bI
bE:
	m.StepsLeft = c - 1
	jY = Fn9650(m, bq)
	a = m.M
	c = m.StepsLeft
	fW = 1
	jZ = m.G1
	if jZ == fW {
		cc = bq
		cd = Z
		ce = l
		cf = br
		cg = fW
		goto n
	}
	bs = jY
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br - 2147483640
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	fX = bs
	goto bH
bJ:
	if Z != 0 {
		goto bW
	}
bX:
	j2 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bt))) = uint8(j2)
	m.StepsLeft = c - 1
	Fn9834(m, aR)
	a = m.M
	c = m.StepsLeft
	goto bK
bW:
	base.MemoryCopy(m, bt, aR, Z)
	goto bX
bM:
	m.G0 = bn + 16
	goto r
bO:
	aS = 0
	j5 = m.G1
	j6 = m.G1
	if j6 == 2 {
		goto bY
	}
	f8 = 0
bZ:
	if base.B2i32(j5 == aS)|base.B2i32(f8 == 0) != 0 {
		goto b0
	}
b1:
	lc = m.G1
	if lc == 0 {
		goto b2
	}
b3:
	li = m.G1
	if li == 1 {
		cc = f4
		cd = f5
		ce = f6
		cf = f7
		cg = 2
		goto n
	}
	goto bP
b4:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	goto b3
bY:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	f8 = kc
	goto bZ
b0:
	kd = m.G1
	if kd == 2 {
		goto b5
	}
	f9 = aS
b6:
	kk = m.G1
	if kk == 2 {
		goto b7
	}
	ga = aS
b8:
	kr = m.G1
	if kr == 0 {
		goto b9
	}
	b7 = f9
ca:
	kt = m.G1
	gb = 0
	if base.B2i32(kt == gb)|base.B2i32(ga == gb) != 0 {
		goto cb
	}
cc:
	k0 = m.G1
	if k0 == 0 {
		goto cd
	}
ce:
	lb = m.G1
	if lb == 1 {
		goto b4
	}
	goto b1
b5:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	f9 = kj
	goto b6
cf:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	gg = 4
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + gg
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = b7
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + gg
	goto ce
b7:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	ga = kq
	goto b8
b9:
	ks = m.G0
	b6 = ks - 16
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6))) = 16859058
	b7 = b6
	goto ca
cb:
	ku = m.G1
	if ku == 2 {
		goto cg
	}
	gc = aS
	bu = b7
	b9 = 16980447
ch:
	kC = m.G1
	if kC == 2 {
		goto ci
	}
	gd = aS
cj:
	kJ = m.G1
	if kJ == 0 {
		goto ck
	}
	ca = gc
cl:
	kM = m.G1
	gf = 0
	if base.B2i32(kM == gf)|base.B2i32(gd == gf) != 0 {
		goto cm
	}
cn:
	kP = m.G1
	if kP == 0 {
		goto co
	}
cp:
	kZ = m.G1
	if kZ == 1 {
		goto cf
	}
	goto cc
cg:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 12
	ky = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(b8)))
	kA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	gc = kB
	bu = kA
	b9 = kz
	goto ch
cq:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = b9
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = ca
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 12
	goto cp
ci:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	gd = kI
	goto cj
ck:
	kK = m.G0
	ge = kK - 16
	m.G0 = ge
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = bu
	kL = *(*int32)(unsafe.Add(a, _consts[10]))
	ca = kL
	goto cl
cm:
	m.StepsLeft = c - 1
	kN = Fn9645(m, ca, b9, bu)
	a = m.M
	c = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto cq
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	lv = int32(*(*int8)(unsafe.Add(a, uint32(b)+43)))
	bv = base.B2i32(lv < gh)
	goto ay
az:
	if bv != 0 {
		ly = *(*int32)(unsafe.Add(a, uint32(b)+32))
		lz = *(*int32)(unsafe.Add(a, uint32(b)+36))
		bw = b + 8
		bx = ly
		by = lz
		goto aA
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lx
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n3
	gy = bv
	gz = aO
	gA = aP
	goto aD
aB:
	ch = 0
	lB = m.G1
	if lB == 2 {
		goto cr
	}
	aa = bw
	ci = bx
	ad = by
	gi = ch
	bz = ch
cs:
	lL = m.G1
	if lL == 2 {
		goto ct
	}
	cj = ch
cu:
	lS = m.G1
	if lS != 0 {
		goto cv
	}
	bA = base.B2i32(2147483639 <= uint32(ad))
cw:
	lT = m.G1
	if lT == 0 {
		goto cx
	}
	bB = bA
cy:
	lU = m.G1
	if lU == 0 {
		goto cz
	}
	bC = bB
	bD = bz
cA:
	lV = m.G1
	gk = 0
	if base.B2i32(lV == gk)|base.B2i32(cj == gk) != 0 {
		goto cB
	}
	bE = bC
cC:
	lY = m.G1
	if lY == 0 {
		goto cD
	}
	gl = aa
cE:
	ck = gl
	gm = bE
	gn = bD
cF:
	lZ = m.G1
	if lZ == 0 {
		goto cG
	}
	gq = ck
	gr = gm
	gs = gn
cH:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(cj == 1) != 0 {
		goto cI
	}
cJ:
	l4 = m.G1
	if l4 == 0 {
		goto cK
	}
s:
	me = m.G1
	if me == 1 {
		aW = bw
		aX = bx
		aY = aM
		aZ = by
		a0 = aN
		a6 = a5
		a7 = aE
		a8 = aF
		a1 = 3
		goto l
	}
	goto aC
cr:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 20
	lF = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(aT)))
	lH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	lK = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aa = lG
	ci = lK
	ad = lH
	gi = lI
	bz = lJ
	goto cs
t:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = gx
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = gu
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = gw
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 20
	goto s
ct:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	cj = lR
	goto cu
cv:
	bA = gi
	goto cw
cx:
	if bA != 0 {
		gq = aa
		gr = bA
		gs = bz
		goto cH
	}
	bB = base.B2i32(10 < uint32(ad))
	goto cy
cz:
	if bB != 0 {
		gj = ad & 2147483640
		bC = gj + 8
		bD = gj
		goto cA
	}
	*(*uint8)(unsafe.Add(a, uint32(aa)+11)) = uint8(ad)
	ck = aa
	gm = bB
	gn = bz
	goto cF
cB:
	m.StepsLeft = c - 1
	lW = Fn9650(m, bC)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		gu = aa
		gv = bC
		gw = bD
		gx = 0
		goto t
	}
	bE = lW
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bD - 2147483640
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE
	gl = bE
	goto cE
cG:
	gp = ad + 1
	if gp != 0 {
		goto cL
	}
cM:
	goto s
cL:
	base.MemoryCopy(m, ck, ci, gp)
	goto cM
cI:
	m.StepsLeft = c - 1
	Fn43(m)
	a = m.M
	c = m.StepsLeft
	gt = 1
	l3 = m.G1
	if l3 == gt {
		gu = gq
		gv = gr
		gw = gs
		gx = gt
		goto t
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	k = b + 20
	ae = b + 8
	mg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gB = int32(*(*int8)(unsafe.Add(a, uint32(ae)+11)))
	if gB < 0 {
		goto cN
	}
	gC = gB
cO:
	if gC != 0 {
		goto cP
	}
cQ:
	mn = int32(*(*int8)(unsafe.Add(a, uint32(b)+19)))
	if mn < 0 {
		goto cR
	}
cS:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gP == 0 {
		goto cT
	}
	cJ = base.I64_extend_i32_u(gP) | base.I64_extend_i32_u(cq)<<32
u:
	mp = int32(*(*int8)(unsafe.Add(a, uint32(b)+43)))
	if mp < 0 {
		goto cU
	}
cV:
	mr = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if mr < 0 {
		goto cW
	}
cX:
	mt = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if mt < 0 {
		goto cY
	}
cZ:
	m.G0 = b + 96
	m.StepsLeft = c
	return cJ
cN:
	gC = mg
	goto cO
cP:
	m.StepsLeft = c - 1
	Fn41(m, k, 10)
	a = m.M
	c = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gD = int32(*(*int8)(unsafe.Add(a, uint32(ae)+11)))
	if gD < 0 {
		goto c0
	}
	gE = gD
c1:
	m.StepsLeft = c - 1
	Fn41(m, k, base.I64_extend_i32_u(gE))
	a = m.M
	c = m.StepsLeft
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(ae)+11)))
	mj = base.B2i32(bF < 0)
	if bF < 0 {
		goto c2
	}
	af = bF
c3:
	mk = *(*int32)(unsafe.Add(a, uint32(ae)))
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if cl != 0 {
		goto c4
	}
	gM = 128
	if af <= gM {
		goto c5
	}
	cn = af
c6:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cn
	m.StepsLeft = c - 1
	gN = Fn9833(m, cn)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = gN
	ml = *(*int32)(unsafe.Add(a, uint32(k)+4))
	co = gN
	cp = ml
v:
	if af != 0 {
		goto c7
	}
c8:
	mm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = mm + af
	goto cQ
c0:
	gE = mh
	goto c1
c2:
	af = mi
	goto c3
c4:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gG+af <= gF {
		co = cl
		cp = gG
		goto v
	}
	gH = cl
	gI = gF
c9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gJ = gI << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gJ
	m.StepsLeft = c - 1
	cm = Fn9836(m, gH, gJ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	gK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gK < gL+af {
		gH = cm
		gI = gK
		goto c9
	}
	co = cm
	cp = gL
	goto v
c5:
	cn = gM
	goto c6
c7:
	if bF < 0 {
		goto da
	}
	gO = ae
db:
	base.MemoryCopy(m, co+cp, gO, af)
	goto c8
da:
	gO = mk
	goto db
cR:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn9834(m, mo)
	a = m.M
	c = m.StepsLeft
	goto cS
cT:
	ij = 0
	if cq == 0 {
		cJ = ij
		goto u
	}
	m.StepsLeft = c - 1
	Fn9834(m, cq)
	a = m.M
	c = m.StepsLeft
	cJ = ij
	goto u
cU:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn9834(m, mq)
	a = m.M
	c = m.StepsLeft
	goto cV
cW:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn9834(m, ms)
	a = m.M
	c = m.StepsLeft
	goto cX
cY:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn9834(m, mu)
	a = m.M
	c = m.StepsLeft
	goto cZ
aF:
	aV = 0
	mw = m.G1
	mx = m.G1
	if mx == 2 {
		goto dc
	}
	gQ = 0
dd:
	if base.B2i32(mw == aV)|base.B2i32(gQ == 0) != 0 {
		goto de
	}
df:
	nD = m.G1
	if nD == 0 {
		goto dg
	}
dh:
	nJ = m.G1
	if nJ == 1 {
		aW = cr
		aX = cs
		aY = ct
		aZ = cu
		a0 = cv
		a6 = cK
		a7 = cL
		a8 = cM
		a1 = 4
		goto l
	}
	goto aG
di:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	goto dh
dc:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	gQ = mD
	goto dd
de:
	mE = m.G1
	if mE == 2 {
		goto dj
	}
	gR = aV
dk:
	mL = m.G1
	if mL == 2 {
		goto dl
	}
	gS = aV
dm:
	mS = m.G1
	if mS == 0 {
		goto dn
	}
	cx = gR
do:
	mU = m.G1
	gT = 0
	if base.B2i32(mU == gT)|base.B2i32(gS == gT) != 0 {
		goto dp
	}
dq:
	nr = m.G1
	if nr == 0 {
		goto dr
	}
ds:
	nC = m.G1
	if nC == 1 {
		goto di
	}
	goto df
dj:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	gR = mK
	goto dk
dt:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	gY = 4
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + gY
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = cx
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + gY
	goto ds
dl:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	gS = mR
	goto dm
dn:
	mT = m.G0
	cw = mT - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = 16859058
	cx = cw
	goto do
dp:
	mV = m.G1
	if mV == 2 {
		goto du
	}
	gU = aV
	bG = cx
	cz = 16980447
dv:
	m3 = m.G1
	if m3 == 2 {
		goto dw
	}
	gV = aV
dx:
	na = m.G1
	if na == 0 {
		goto dy
	}
	cA = gU
dz:
	nd = m.G1
	gX = 0
	if base.B2i32(nd == gX)|base.B2i32(gV == gX) != 0 {
		goto dA
	}
dB:
	ng = m.G1
	if ng == 0 {
		goto dC
	}
dD:
	nq = m.G1
	if nq == 1 {
		goto dt
	}
	goto dq
du:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 12
	mZ = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	m1 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	gU = m2
	bG = m1
	cz = m0
	goto dv
dE:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = 0
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cz
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cA
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 12
	goto dD
dw:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	gV = m9
	goto dx
dy:
	nb = m.G0
	gW = nb - 16
	m.G0 = gW
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = bG
	nc = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = nc
	goto dz
dA:
	m.StepsLeft = c - 1
	ne = Fn9645(m, cA, cz, bG)
	a = m.M
	c = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		goto dE
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bS, bT, bU, bV, bW, A, bX, bY, bZ, b0, b1, b2, b3, b4, v int32
	var a6, ab, H, a7, l, r, p, b5, b6, b7, b8, b9, ca, cb, c, cc int32
	var cd, a8, ce, I, k, cf, a9, cg, ba, ch, ci, aE, cj, aF, ck, cl int32
	var ac, cm, aG, cn, co, cp, cq, cr, ad, cs, ct, cu, cv, aH, aI, bb int32
	var bc, cw, cx, cy, cz, cA, cB, cC, bd, cD, cE, J, ae, af, aJ, cF int32
	var be, cG, cH, bf, cI, cJ, aK, bg, cK, cL, cM, cN, cO, cP, ag, cQ int32
	var cR, cS, bh, bi, cT, n, cU, aL, cV, cW, K, cX, bj, cY, cZ, c0 int32
	var aM, c1, aN, c2, c3, ah, c4, c5, c6, y, c7, ai, c8, aj, c9, da int32
	var bk, bl, db, ak, dc, bm, dd, de, al, df, dg, bn, dh, di, aO, dj int32
	var bo, L, dk, am, dl, bp, dm, dn, bq, x, N, C, do, dp, O, dq int32
	var br, dr, bs, ds, dt, aP, du, aQ, dv, dw, an, dx, dy, dz, P, dA int32
	var Q, dB, ao, dC, bt, dD, dE, bu, D, bv, dF, dG, R, dH, bw, dI int32
	var dJ, dK, aR, dL, ap, dM, aq, dN, bx, dO, dP, s, dQ, ar, dR, by int32
	var dS, dT, E, dU, dV, S, dW, bz, dX, dY, dZ, aS, d0, as, d1, at int32
	var d2, bA, d3, d4, o, d5, au, d6, bB, d7, d8, F, d9, ea, T, eb int32
	var bC, ec, ed, ee, aT, ef, av, eg, aw, eh, bD, ei, ej, q, ek, ax int32
	var el, bE, em, en, G, eo, ep, U, eq, bF, er, es, et, aU, eu, ay int32
	var ev, az, ew, bG, ex, ey, t, ez, aA, eA, bH, eB, eC, u, eD, eE int32
	var V, eF, bI, eG, eH, eI, aV, eJ, aW, eK, eL, W, eM, bJ, eN, eO int32
	var w, eP, eQ, eR, bK, eS, eT, X, eU, bL, eV, eW, eX, aX, eY, aY int32
	var eZ, e0, aB, e1, e2, e3, bM, e4, e5, Y, e6, bN, e7, e8, e9, aZ int32
	var fa, a0, fb, fc, aC, fd, fe, ff, bO, fg, fh, Z, fi, bP, fj, fk int32
	var fl, a1, fm, a2, fn, fo, aD, fp, fq, fr, bQ, fs, ft, aa, fu, bR int32
	var fv, fw, fx, a3, fy, a4, fz, fA, a5, fB, fC, fD, fE, d, e, f int32
	var g, h, i, j, fF, fG, fH, fI, fJ, fK, B, fL, fM, fN int32
	_ = fC
	z = 0
	bS = m.G1
	if bS == 2 {
		goto g
	}
	v = l0
	a6 = z
	ab = z
	H = z
	a7 = z
	l = z
	r = z
	p = z
h:
	b5 = m.G1
	if b5 == 2 {
		goto i
	}
	c = z
j:
	cc = m.G1
	if cc == 0 {
		goto k
	}
	I = a6
	k = a7
l:
	cf = m.G1
	if I != 0 {
		goto m
	}
	a9 = 1
n:
	if a9 != 0 {
		goto o
	}
	aF = I
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ac = aF
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	n = ac
t:
	cU = m.G1
	if cU != 0 {
		goto u
	}
	aL = base.B2i32(n == 2)
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	K = aL
x:
	cX = m.G1
	if K != 0 {
		goto y
	}
	bj = 1
z:
	if bj != 0 {
		goto A
	}
	aN = K
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	ah = aN
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 3) != 0 {
		goto E
	}
	y = ah
F:
	c7 = m.G1
	if c7 != 0 {
		goto G
	}
	ai = base.B2i32(y == 2)
H:
	c8 = m.G1
	if c8 == 0 {
		goto I
	}
	aj = ai
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	ak = aj
L:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 4) != 0 {
		goto M
	}
	al = ak
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	bn = al
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	aO = bn
c:
	dj = m.G1
	if dj != 0 {
		goto R
	}
	bo = 43
S:
	L = bo
d:
	dk = m.G1
	if dk == 0 {
		goto T
	}
	am = y
U:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 5) != 0 {
		goto V
	}
	bq = n
W:
	x = bq
	N = am
	C = L
b:
	do = m.G1
	if do == 0 {
		goto X
	}
	O = N
Y:
	dq = m.G1
	if O != 0 {
		goto Z
	}
	br = 1
aa:
	if br != 0 {
		goto ab
	}
	aQ = O
ac:
	dv = m.G1
	if dv == 0 {
		goto ad
	}
	an = aQ
ae:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 7) != 0 {
		goto af
	}
	P = an
ag:
	dA = m.G1
	if dA != 0 {
		goto ah
	}
	Q = base.B2i32(P == 2)
ai:
	dB = m.G1
	if dB == 0 {
		goto aj
	}
	ao = P
ak:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	bu = x
am:
	D = bu
	bv = ao
an:
	dF = m.G1
	if dF == 0 {
		goto ao
	}
	R = bv
ap:
	dH = m.G1
	if R != 0 {
		goto aq
	}
	bw = 1
ar:
	if bw != 0 {
		goto as
	}
	ap = R
at:
	dM = m.G1
	if dM == 0 {
		goto au
	}
	aq = Q
av:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	s = aq
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	ar = ap
az:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 11) != 0 {
		goto aA
	}
	E = D
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	S = ar
aD:
	dW = m.G1
	if S != 0 {
		goto aE
	}
	bz = 1
aF:
	if bz != 0 {
		goto aG
	}
	as = S
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	at = r
aJ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(c == 13) != 0 {
		goto aK
	}
	o = at
aL:
	d5 = m.G1
	if d5 == 0 {
		goto aM
	}
	au = as
aN:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 14) != 0 {
		goto aO
	}
	F = E
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	T = au
aR:
	eb = m.G1
	if T != 0 {
		goto aS
	}
	bC = 1
aT:
	if bC != 0 {
		goto aU
	}
	av = T
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	aw = p
aX:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(c == 16) != 0 {
		goto aY
	}
	q = aw
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	ax = av
a1:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(c == 17) != 0 {
		goto a2
	}
	G = F
a3:
	eo = m.G1
	if eo == 0 {
		goto a4
	}
	U = ax
a5:
	eq = m.G1
	if U != 0 {
		goto a6
	}
	bF = 1
a7:
	if bF != 0 {
		goto a8
	}
	ay = U
a9:
	ev = m.G1
	if ev == 0 {
		goto ba
	}
	az = l
bb:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 19) != 0 {
		goto bc
	}
	t = ay
bd:
	ez = m.G1
	if ez == 0 {
		goto be
	}
	aA = az
bf:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 20) != 0 {
		goto bg
	}
	u = aA
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	V = G
bj:
	eF = m.G1
	if V != 0 {
		goto bk
	}
	bI = 1
bl:
	if bI != 0 {
		goto bm
	}
	aW = V
bn:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	W = aW
bp:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(c == 22) != 0 {
		goto bq
	}
	w = s
br:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 23) != 0 {
		goto bs
	}
	bK = W
bt:
	eS = m.G1
	if eS == 0 {
		goto bu
	}
	X = bK
bv:
	eU = m.G1
	if X != 0 {
		goto bw
	}
	bL = 1
bx:
	if bL != 0 {
		goto by
	}
	aY = X
bz:
	eZ = m.G1
	if eZ == 0 {
		goto bA
	}
	aB = aY
bB:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 25) != 0 {
		goto bC
	}
	bM = aB
bD:
	e4 = m.G1
	if e4 == 0 {
		goto bE
	}
	Y = bM
bF:
	e6 = m.G1
	if Y != 0 {
		goto bG
	}
	bN = 1
bH:
	if bN != 0 {
		goto bI
	}
	a0 = Y
bJ:
	fb = m.G1
	if fb == 0 {
		goto bK
	}
	aC = a0
bL:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 27) != 0 {
		goto bM
	}
	bO = aC
bN:
	fg = m.G1
	if fg == 0 {
		goto bO
	}
	Z = bO
bP:
	fi = m.G1
	if Z != 0 {
		goto bQ
	}
	bP = 1
bR:
	if bP != 0 {
		goto bS
	}
	a2 = Z
bT:
	fn = m.G1
	if fn == 0 {
		goto bU
	}
	aD = a2
bV:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 29) != 0 {
		goto bW
	}
	bQ = aD
bX:
	fs = m.G1
	if fs == 0 {
		goto bY
	}
	aa = bQ
bZ:
	fu = m.G1
	if aa != 0 {
		goto b0
	}
	bR = 1
b1:
	if bR != 0 {
		goto b2
	}
	a4 = aa
b3:
	fz = m.G1
	if fz == 0 {
		goto b4
	}
	a5 = a4
b5:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(c == 31) != 0 {
		goto b6
	}
e:
	fE = m.G1
	if fE == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 32
	bW = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v = bX
	a6 = b4
	ab = bY
	H = bZ
	a7 = b0
	l = b1
	r = b2
	p = b3
	goto h
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = j
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = i
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 32
	m.StepsLeft = b
	return 0
i:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	c = cb
	goto j
k:
	cd = m.G0
	a8 = cd - 192
	m.G0 = a8
	ce = *(*int32)(unsafe.Add(a, _consts[11]))
	I = ce
	k = a8
	goto l
m:
	a9 = cf
	goto n
o:
	cg = m.G1
	ba = 0
	if base.B2i32(cg == ba)|base.B2i32(c == ba) != 0 {
		goto b8
	}
	aE = I
b9:
	cj = m.G1
	if cj == 0 {
		goto ca
	}
cb:
	aF = aE
	goto p
b8:
	m.StepsLeft = b - 1
	ch = Fn7908(m, 16810684, 7)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		d = I
		e = ab
		f = H
		g = l
		h = r
		i = p
		j = 0
		goto a
	}
	aE = ch
	goto b9
ca:
	*(*int32)(unsafe.Add(a, _consts[11])) = aE
	goto cb
q:
	m.StepsLeft = b - 1
	cl = Fn7914(m, aF)
	a = m.M
	b = m.StepsLeft
	ac = cl
	goto r
s:
	aG = 0
	cn = m.G1
	if cn == 2 {
		goto cc
	}
	aH = v
	aI = ac
	bb = aG
	bc = aG
cd:
	cw = m.G1
	if cw == 2 {
		goto ce
	}
	bd = aG
cf:
	cD = m.G1
	if cD == 0 {
		goto cg
	}
	ae = aI
	af = bb
	aJ = bc
ch:
	cF = m.G1
	be = 0
	if base.B2i32(cF == be)|base.B2i32(bd == be) != 0 {
		goto ci
	}
	bf = ae
cj:
	cI = m.G1
	if cI == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	cT = m.G1
	if cT == bi {
		d = ac
		e = ab
		f = H
		g = l
		h = r
		i = p
		j = bi
		goto a
	}
	n = bh
	goto t
cc:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)))
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aH = cs
	aI = ct
	bb = cu
	bc = cv
	goto cd
cl:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aJ
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	bh = 0
	goto f
ce:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	bd = cC
	goto cf
cg:
	cE = m.G0
	J = cE - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aI
	ae = J + 12
	af = J
	aJ = J + 8
	goto ch
ci:
	m.StepsLeft = b - 1
	cG = Fn4736(m, aH, ae, aJ)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto cl
	}
	bf = cG
	goto cj
ck:
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.G0 = af + 16
	if bf != 0 {
		goto cm
	}
	aK = 10
cn:
	if aK == 10 {
		goto co
	}
	bg = aK
cp:
	bh = bg
	goto f
cm:
	aK = cJ
	goto cn
co:
	bg = 2
	goto cp
u:
	aL = ab
	goto v
w:
	if aL != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, _consts[12]))
	K = cW
	goto x
y:
	bj = cX
	goto z
A:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 2) != 0 {
		goto cq
	}
	aM = K
cr:
	c1 = m.G1
	if c1 == 0 {
		goto cs
	}
ct:
	aN = aM
	goto B
cq:
	m.StepsLeft = b - 1
	cZ = Fn7908(m, 16840590, 12)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		d = n
		e = K
		f = H
		g = l
		h = r
		i = p
		j = 2
		goto a
	}
	aM = cZ
	goto cr
cs:
	*(*int32)(unsafe.Add(a, _consts[12])) = aM
	goto ct
C:
	m.StepsLeft = b - 1
	c3 = Fn7914(m, aN)
	a = m.M
	b = m.StepsLeft
	ah = c3
	goto D
E:
	m.StepsLeft = b - 1
	c5 = Fn4729(m, v, ah)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = n
		e = ah
		f = H
		g = l
		h = r
		i = p
		j = 3
		goto a
	}
	y = c5
	goto F
G:
	ai = H
	goto H
I:
	if ai != 0 {
		x = n
		N = y
		C = ai
		goto b
	}
	aj = n & 1
	goto J
K:
	if aj != 0 {
		bn = aj
		goto P
	}
	da = base.B2i32(n == 0)
	if n == 0 {
		x = n
		N = y
		C = da
		goto b
	}
	bk = n & 2
	if bk != 0 {
		x = n
		N = y
		C = bk
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	db = base.B2i32(bl&31 != 10)
	if bl&31 != 10 {
		x = n
		N = y
		C = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = 1
	ak = k + 176
	goto L
M:
	bm = 1
	m.StepsLeft = b - 1
	dd = Fn8594(m, n, 60, bm, ak)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == bm {
		d = n
		e = y
		f = ak
		g = l
		h = r
		i = p
		j = 4
		goto a
	}
	al = dd
	goto N
O:
	dg = base.B2i32(al == 0)
	if al == 0 {
		aO = dg
		goto c
	}
	L = 45
	goto d
Q:
	di = base.B2i32(0 <= n)
	if 0 <= n {
		aO = di
		goto c
	}
	L = 45
	goto d
R:
	bo = aO
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y
	am = k + 160
	goto U
V:
	bp = 1
	m.StepsLeft = b - 1
	dm = Fn8594(m, n, L, bp, am)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bp {
		d = n
		e = am
		f = L
		g = l
		h = r
		i = p
		j = 5
		goto a
	}
	bq = dm
	goto W
X:
	dp = *(*int32)(unsafe.Add(a, _consts[13]))
	O = dp
	goto Y
Z:
	br = dq
	goto aa
ab:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(c == 6) != 0 {
		goto cu
	}
	aP = O
cv:
	du = m.G1
	if du == 0 {
		goto cw
	}
cx:
	aQ = aP
	goto ac
cu:
	bs = 6
	m.StepsLeft = b - 1
	ds = Fn7908(m, 16795561, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		d = x
		e = O
		f = C
		g = l
		h = r
		i = p
		j = bs
		goto a
	}
	aP = ds
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[13])) = aP
	goto cx
ad:
	m.StepsLeft = b - 1
	dw = Fn7914(m, aQ)
	a = m.M
	b = m.StepsLeft
	an = dw
	goto ae
af:
	m.StepsLeft = b - 1
	dy = Fn4729(m, v, an)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		d = x
		e = an
		f = C
		g = l
		h = r
		i = p
		j = 7
		goto a
	}
	P = dy
	goto ag
ah:
	Q = C
	goto ai
aj:
	if Q != 0 {
		D = x
		bv = P
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = P
	ao = k + 144
	goto ak
al:
	bt = 1
	m.StepsLeft = b - 1
	dD = Fn8594(m, x, 43, bt, ao)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bt {
		d = x
		e = ao
		f = Q
		g = l
		h = r
		i = p
		j = 8
		goto a
	}
	bu = dD
	goto am
ao:
	dG = *(*int32)(unsafe.Add(a, _consts[14]))
	R = dG
	goto ap
aq:
	bw = dH
	goto ar
as:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 9) != 0 {
		goto cy
	}
	aR = R
cz:
	dL = m.G1
	if dL == 0 {
		goto cA
	}
cB:
	ap = aR
	goto at
cy:
	m.StepsLeft = b - 1
	dJ = Fn7908(m, 16783908, 3)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		d = D
		e = R
		f = Q
		g = l
		h = r
		i = p
		j = 9
		goto a
	}
	aR = dJ
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[14])) = aR
	goto cB
au:
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = 172801
	aq = k + 128
	goto av
aw:
	bx = 1
	m.StepsLeft = b - 1
	dO = Fn8594(m, D, ap, bx, aq)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bx {
		d = D
		e = ap
		f = aq
		g = l
		h = r
		i = p
		j = 10
		goto a
	}
	s = dO
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 172801
	ar = k + 112
	goto az
aA:
	by = 1
	m.StepsLeft = b - 1
	dS = Fn8594(m, D, 37, by, ar)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == by {
		d = D
		e = ar
		f = s
		g = l
		h = r
		i = p
		j = 11
		goto a
	}
	E = dS
	goto aB
aC:
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	S = dV
	goto aD
aE:
	bz = dW
	goto aF
aG:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(c == 12) != 0 {
		goto cC
	}
	aS = S
cD:
	d0 = m.G1
	if d0 == 0 {
		goto cE
	}
cF:
	as = aS
	goto aH
cC:
	m.StepsLeft = b - 1
	dY = Fn7908(m, 16783908, 3)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		d = E
		e = S
		f = s
		g = l
		h = r
		i = p
		j = 12
		goto a
	}
	aS = dY
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[15])) = aS
	goto cF
aI:
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 7201
	at = k + 96
	goto aJ
aK:
	bA = 1
	m.StepsLeft = b - 1
	d3 = Fn8594(m, E, as, bA, at)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bA {
		d = E
		e = as
		f = s
		g = l
		h = at
		i = p
		j = 13
		goto a
	}
	o = d3
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 7201
	au = k + 80
	goto aN
aO:
	bB = 1
	m.StepsLeft = b - 1
	d7 = Fn8594(m, E, 37, bB, au)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bB {
		d = E
		e = au
		f = s
		g = l
		h = o
		i = p
		j = 14
		goto a
	}
	F = d7
	goto aP
aQ:
	ea = *(*int32)(unsafe.Add(a, _consts[16]))
	T = ea
	goto aR
aS:
	bC = eb
	goto aT
aU:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(c == 15) != 0 {
		goto cG
	}
	aT = T
cH:
	ef = m.G1
	if ef == 0 {
		goto cI
	}
cJ:
	av = aT
	goto aV
cG:
	m.StepsLeft = b - 1
	ed = Fn7908(m, 16783908, 3)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		d = F
		e = T
		f = s
		g = l
		h = o
		i = p
		j = 15
		goto a
	}
	aT = ed
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[16])) = aT
	goto cJ
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = 121
	aw = k - -64
	goto aX
aY:
	bD = 1
	m.StepsLeft = b - 1
	ei = Fn8594(m, F, av, bD, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == bD {
		d = F
		e = av
		f = s
		g = l
		h = o
		i = aw
		j = 16
		goto a
	}
	q = ei
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 121
	ax = k + 48
	goto a1
a2:
	bE = 1
	m.StepsLeft = b - 1
	em = Fn8594(m, F, 37, bE, ax)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bE {
		d = F
		e = ax
		f = s
		g = l
		h = o
		i = q
		j = 17
		goto a
	}
	G = em
	goto a3
a4:
	ep = *(*int32)(unsafe.Add(a, _consts[17]))
	U = ep
	goto a5
a6:
	bF = eq
	goto a7
a8:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(c == 18) != 0 {
		goto cK
	}
	aU = U
cL:
	eu = m.G1
	if eu == 0 {
		goto cM
	}
cN:
	ay = aU
	goto a9
cK:
	m.StepsLeft = b - 1
	es = Fn7908(m, 16783908, 3)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		d = G
		e = U
		f = s
		g = l
		h = o
		i = q
		j = 18
		goto a
	}
	aU = es
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[17])) = aU
	goto cN
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 3
	az = k + 32
	goto bb
bc:
	bG = 1
	m.StepsLeft = b - 1
	ex = Fn8594(m, G, ay, bG, az)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bG {
		d = G
		e = ay
		f = s
		g = az
		h = o
		i = q
		j = 19
		goto a
	}
	t = ex
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	aA = k + 16
	goto bf
bg:
	bH = 1
	m.StepsLeft = b - 1
	eB = Fn8594(m, G, 37, bH, aA)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bH {
		d = G
		e = t
		f = s
		g = aA
		h = o
		i = q
		j = 20
		goto a
	}
	u = eB
	goto bh
bi:
	eE = *(*int32)(unsafe.Add(a, _consts[18]))
	V = eE
	goto bj
bk:
	bI = eF
	goto bl
bm:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 21) != 0 {
		goto cO
	}
	aV = V
cP:
	eJ = m.G1
	if eJ == 0 {
		goto cQ
	}
cR:
	aW = aV
	goto bn
cO:
	m.StepsLeft = b - 1
	eH = Fn7908(m, 16894071, 2)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = V
		e = t
		f = s
		g = u
		h = o
		i = q
		j = 21
		goto a
	}
	aV = eH
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[18])) = aV
	goto cR
bo:
	m.StepsLeft = b - 1
	eL = Fn7914(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	W = eL
	goto bp
bq:
	bJ = 1
	m.StepsLeft = b - 1
	eN = Fn8594(m, 4881177, 43, bJ, k)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bJ {
		d = W
		e = t
		f = s
		g = u
		h = o
		i = q
		j = 22
		goto a
	}
	w = eN
	goto br
bs:
	m.StepsLeft = b - 1
	eQ = Fn4744(m, v, W, w)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		d = W
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 23
		goto a
	}
	bK = eQ
	goto bt
bu:
	eT = *(*int32)(unsafe.Add(a, _consts[19]))
	X = eT
	goto bv
bw:
	bL = eU
	goto bx
by:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 24) != 0 {
		goto cS
	}
	aX = X
cT:
	eY = m.G1
	if eY == 0 {
		goto cU
	}
cV:
	aY = aX
	goto bz
cS:
	m.StepsLeft = b - 1
	eW = Fn7908(m, 16820076, 4)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		d = X
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 24
		goto a
	}
	aX = eW
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[19])) = aX
	goto cV
bA:
	m.StepsLeft = b - 1
	e0 = Fn7914(m, aY)
	a = m.M
	b = m.StepsLeft
	aB = e0
	goto bB
bC:
	m.StepsLeft = b - 1
	e2 = Fn4744(m, v, aB, o)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		d = aB
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 25
		goto a
	}
	bM = e2
	goto bD
bE:
	e5 = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = e5
	goto bF
bG:
	bN = e6
	goto bH
bI:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 26) != 0 {
		goto cW
	}
	aZ = Y
cX:
	fa = m.G1
	if fa == 0 {
		goto cY
	}
cZ:
	a0 = aZ
	goto bJ
cW:
	m.StepsLeft = b - 1
	e8 = Fn7908(m, 16844288, 3)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		d = Y
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 26
		goto a
	}
	aZ = e8
	goto cX
cY:
	*(*int32)(unsafe.Add(a, _consts[20])) = aZ
	goto cZ
bK:
	m.StepsLeft = b - 1
	fc = Fn7914(m, a0)
	a = m.M
	b = m.StepsLeft
	aC = fc
	goto bL
bM:
	m.StepsLeft = b - 1
	fe = Fn4744(m, v, aC, q)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		d = aC
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 27
		goto a
	}
	bO = fe
	goto bN
bO:
	fh = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = fh
	goto bP
bQ:
	bP = fi
	goto bR
bS:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(c == 28) != 0 {
		goto c0
	}
	a1 = Z
c1:
	fm = m.G1
	if fm == 0 {
		goto c2
	}
c3:
	a2 = a1
	goto bT
c0:
	m.StepsLeft = b - 1
	fk = Fn7908(m, 16907663, 3)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		d = Z
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 28
		goto a
	}
	a1 = fk
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[21])) = a1
	goto c3
bU:
	m.StepsLeft = b - 1
	fo = Fn7914(m, a2)
	a = m.M
	b = m.StepsLeft
	aD = fo
	goto bV
bW:
	m.StepsLeft = b - 1
	fq = Fn4744(m, v, aD, t)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		d = aD
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 29
		goto a
	}
	bQ = fq
	goto bX
bY:
	ft = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = ft
	goto bZ
b0:
	bR = fu
	goto b1
b2:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 30) != 0 {
		goto c4
	}
	a3 = aa
c5:
	fy = m.G1
	if fy == 0 {
		goto c6
	}
c7:
	a4 = a3
	goto b3
c4:
	m.StepsLeft = b - 1
	fw = Fn7908(m, 16840590, 12)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		d = aa
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 30
		goto a
	}
	a3 = fw
	goto c5
c6:
	*(*int32)(unsafe.Add(a, _consts[22])) = a3
	goto c7
b4:
	m.StepsLeft = b - 1
	fA = Fn7914(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = fA
	goto b5
b6:
	m.StepsLeft = b - 1
	fC = Fn4744(m, v, a5, u)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		d = a5
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 31
		goto a
	}
	goto e
b7:
	m.G0 = k + 192
	m.StepsLeft = b
	return v
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, fN, fO, fP, fQ, fR, G, fS, fT, fU, fV, fW, fX, fY, fZ, H int32
	var z, dK, b5, aP, dL, C, D, f0, f1, f2, f3, f4, f5, f6, c, f7 int32
	var f8, dM, aQ, A, f9, ga, gb, dN, b6, dO, gc, gd, aj, ak, ge, gf int32
	var dP, b7, gg, gh, gi, gj, gk, dQ, gl, gm, X, dR, gn, gp, gq, gr int32
	var gs, gt, gu, b8, gv, dS, aR, dT, gw, aS, gx, dU, gy, gz, b9, gA int32
	var al, dV, gB, gC, ca, gD, gE, dW, gF, dX, gG, dY, dZ, d0, gH, gI int32
	var gJ, gK, gL, gM, d1, gN, gO, gP, cb, gQ, aT, gR, d2, E, N, gS int32
	var cc, gT, d3, gU, am, O, P, gV, cd, gW, gX, gY, gZ, g0, aU, g1 int32
	var g2, g3, g4, aV, d4, aW, d5, g5, g6, g7, g8, g9, ha, hb, ce, hc int32
	var hd, cf, Q, cg, he, d6, d7, hf, hg, ch, hh, ci, hi, hj, aX, aY int32
	var hk, hl, cj, hm, d8, hn, ho, hp, d9, ck, hq, ea, eb, ec, hr, hs int32
	var ht, hu, hv, hw, aZ, hx, hy, hz, ed, ee, hA, Y, hB, hC, hD, Z int32
	var hE, hF, a0, ef, aa, an, ao, ap, hG, eg, hH, hI, a1, eh, cl, cm int32
	var cn, hJ, hK, co, ei, ej, cp, cq, ek, a2, hL, el, hM, a3, cr, hN int32
	var hO, hP, a4, a5, a6, a7, a8, hQ, hR, hS, hT, hU, hV, hW, hX, a9 int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, em, en, h6, h7, eo, h8, h9, ia int32
	var ib, ic, id, ep, ie, ig, ih, ii, ij, eq, ik, cs, il, er, ct, cu int32
	var cv, ba, im, cw, in, cx, io, ip, iq, ir, is, bb, it, iu, iv, iw int32
	var bc, es, bd, et, ix, iy, iz, iA, iB, iC, iD, cy, iE, iF, cz, R int32
	var cA, iG, eu, ev, iH, iI, cB, iJ, cC, iK, iL, be, bf, iM, iN, cD int32
	var iO, ew, iP, iQ, iR, ex, cE, iS, ey, ez, eA, iT, iU, iV, iW, iX int32
	var iY, bg, iZ, i0, i1, eB, i2, eC, cF, cG, cH, cI, cJ, bh, eD, aq int32
	var l, r, cK, ar, i3, bi, i4, i5, i6, eE, i7, bj, bk, i8, i9, ja int32
	var I, cL, jb, n, jc, jd, cM, cN, bl, eF, as, at, eG, eH, eI, eJ int32
	var eK, cO, cP, cQ, je, jf, jg, cR, jh, cS, F, au, J, ji, cT, jj int32
	var av, eL, cU, cV, cW, jk, jl, jm, eM, cX, jn, eN, jo, cY, jp, ab int32
	var p, jq, aw, jr, js, jt, ju, jv, ax, jw, jx, jy, jz, jA, ac, eO int32
	var cZ, eP, ad, jB, jC, jD, jE, jF, jG, jH, ay, jI, jJ, eQ, eR, bm int32
	var S, jK, eS, jL, jM, q, jN, ae, jO, jP, eT, eU, c0, az, aA, jQ int32
	var bn, c1, c2, jR, eV, jS, jT, eW, jU, jV, c3, jW, eX, jX, c4, eY int32
	var eZ, jY, jZ, j0, bo, bp, bq, j1, j2, j3, br, bs, bt, bu, bv, j4 int32
	var j5, j6, j7, j8, j9, aB, ka, kb, kc, e0, kd, s, ke, kf, e1, e2 int32
	var c5, bw, af, kg, aC, e3, c6, c7, c8, kh, ki, kj, e4, c9, kk, e5 int32
	var kl, K, T, km, kn, ko, kp, kq, aD, kr, e6, e7, da, db, e8, ks int32
	var dc, dd, de, kt, ku, kv, df, kw, t, bx, by, x, o, u, kx, ky int32
	var e9, bz, B, kz, U, kA, kB, kC, kD, dg, kE, bA, kF, dh, kG, kH int32
	var kI, kJ, kK, aE, kL, kM, kN, kO, kP, bB, bC, aF, fa, fb, kQ, kR int32
	var kS, kT, kU, kV, kW, aG, kX, kY, fc, aH, aI, kZ, k0, k1, fd, di int32
	var bD, dj, k2, fe, k3, k4, aJ, V, ff, k5, k6, bE, k7, k8, fg, k9 int32
	var bF, la, lb, bG, bH, lc, ld, le, lf, fh, fi, bI, lg, lh, li, fj int32
	var fk, lj, bJ, bK, bL, bM, bN, lk, ll, lm, ln, lo, lp, aK, lq, lr int32
	var ls, fl, lt, dk, lu, fm, ag, lv, lw, bO, lx, dl, ly, lz, lA, lB int32
	var lC, dm, lD, lE, lF, y, fn, fo, lG, lH, lI, lJ, lK, lL, lM, fp int32
	var lN, lO, fq, dn, aL, lP, lQ, fr, fs, ft, lR, lS, bP, lT, fu, fv int32
	var lU, lV, fw, lW, fx, bQ, lX, lY, lZ, l3, l4, l5, l6, do, l7, l8 int32
	var l9, fy, ma, aM, mb, mc, bR, md, me, mf, dp, mg, mh, dq, dr, bS int32
	var mi, mj, mk, ds, ml, bT, bU, ah, v, mm, mn, mo, ai, mp, dt, mq int32
	var fz, mr, ms, fA, aN, bV, mt, fB, du, mu, fC, dv, bW, dw, mv, mw int32
	var mx, bX, dx, my, mz, mA, dy, mB, dz, dA, dB, bY, dC, dD, mC, mD int32
	var mE, dE, mF, bZ, aO, b0, b1, b2, b3, mG, mH, mI, fD, fE, fF, dF int32
	var dG, fG, mJ, fH, mK, mL, mM, mN, mO, fI, mP, mQ, dH, fJ, mR, mS int32
	var mT, mU, mV, mW, mX, fK, mY, mZ, b4, m0, dI, dJ, m1, fL, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, fM, na, nb, nc, nd, ne, w, nf, d, e int32
	var f, g, h, i, j, k, ng, nh, ni, nj, nk, nl, L, nm, nn, no int32
	W = 0
	fN = m.G1
	if fN == 2 {
		goto F
	}
	H = l0
	z = l1
	dK = l2
	b5 = W
	aP = W
	dL = W
	C = W
	D = W
G:
	f0 = m.G1
	if f0 == 2 {
		goto H
	}
	c = W
I:
	f7 = m.G1
	if f7 == 0 {
		goto J
	}
	aQ = dK
	A = dL
K:
	f9 = m.G1
	if f9 == 0 {
		goto L
	}
	aj = aQ
	ak = b5
M:
	ge = m.G1
	if ge|aj == 0 {
		goto N
	}
	gf = m.G1
	dP = 0
	if base.B2i32(gf == dP)|base.B2i32(c == dP) != 0 {
		goto O
	}
	aT = aP
P:
	gR = m.G1
	if gR == 0 {
		goto Q
	}
	E = H
	N = aT
j:
	gS = m.G1
	if gS == 0 {
		goto R
	}
	am = E
	O = aj
	P = ak
S:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 1) != 0 {
		goto T
	}
	Y = N
U:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(c == 2) != 0 {
		goto V
	}
	Z = am
W:
	hE = m.G1
	if hE == 0 {
		goto X
	}
	aa = Z
	an = O
	ao = P
	ap = Y
f:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(c == 3) != 0 {
		goto Y
	}
Z:
	hI = m.G1
	if hI == 0 {
		goto aa
	}
	a1 = aa
	eh = z
	cl = an
	cm = ao
	cn = ap
ab:
	hJ = m.G1
	if hJ == 0 {
		goto ac
	}
	ei = eh
ad:
	ej = a1
	cp = ei
	cq = cl
	ek = cm
	a2 = cn
ae:
	hL = m.G1
	if hL == 0 {
		goto af
	}
	a3 = ej
	cr = ek
ag:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 4) != 0 {
		goto ah
	}
ai:
	hP = m.G1
	if hP == 0 {
		goto aj
	}
	a4 = a3
	a5 = cp
	a6 = cq
	a7 = cr
	a8 = a2
ak:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(c == 5) != 0 {
		goto al
	}
	cs = a4
am:
	il = m.G1
	if il == 0 {
		cF = cs
		cG = a5
		cH = a6
		cI = a7
		cJ = a8
		goto k
	}
	er = cs
	ct = a5
	cu = a6
	cv = a7
	ba = a8
an:
	im = m.G1
	if im != 0 {
		goto ao
	}
	cw = -1
ap:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 6) != 0 {
		goto aq
	}
	eC = ba
ar:
	cF = cw
	cG = ct
	cH = cu
	cI = cv
	cJ = eC
k:
	bh = cF
	eD = cG
	aq = cH
	l = cI
	r = cJ
	cK = C
	ar = D
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto at
	}
	bi = eD
au:
	i4 = m.G1
	if i4 == 0 {
		goto av
	}
	bj = bh
	bk = bi
aw:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(c == 7) != 0 {
		goto ax
	}
ay:
	ja = m.G1
	if ja == 0 {
		goto az
	}
	I = bj
	cL = bk
l:
	jb = m.G1
	if jb != 0 {
		goto aA
	}
	n = l & 3
aB:
	jc = m.G1
	if jc == 0 {
		goto aC
	}
	cO = cL
	cP = aq
	cQ = ar
aD:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(c == 8) != 0 {
		goto aE
	}
	cR = l
aF:
	jh = m.G1
	if jh == 0 {
		w = cR
		goto b
	}
	cS = cO
	F = cP
	au = cR
	J = cQ
aG:
	ji = m.G1
	if ji == 0 {
		goto aH
	}
	cT = I
aI:
	jj = m.G1
	if jj == 0 {
		goto aJ
	}
	cV = cT
	cW = cS
aK:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
aM:
	jm = m.G1
	if jm == 0 {
		goto aN
	}
	eM = cV
	cX = cW
aO:
	jn = m.G1
	if jn == 0 {
		goto aP
	}
	ab = eM
	p = au
aQ:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(c == 10) != 0 {
		goto aR
	}
	s = cX
aS:
	ke = m.G1
	if ke == 0 {
		goto aT
	}
	c5 = ab
	bw = r
	af = J
aU:
	kg = m.G1
	if kg == 0 {
		goto aV
	}
	c7 = c5
	c8 = F
aW:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 11) != 0 {
		goto aX
	}
aY:
	kj = m.G1
	if kj == 0 {
		goto aZ
	}
	e4 = c7
	c9 = c8
a0:
	kk = m.G1
	if kk == 0 {
		goto a1
	}
	dc = e4
	dd = c9
	de = bw
a2:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(c == 12) != 0 {
		goto a3
	}
	df = p
a4:
	kw = m.G1
	if kw == 0 {
		w = df
		goto b
	}
	t = dc
	bx = s
	by = dd
	x = df
	o = de
	u = af
m:
	kx = m.G1
	if kx == 0 {
		goto a5
	}
	bz = bx
	B = by
a6:
	kz = m.G1
	if kz == 0 {
		goto a7
	}
	U = bz
a8:
	kA = m.G1
	if kA == 0 {
		goto a9
	}
ba:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(c == 13) != 0 {
		goto bb
	}
	dg = x
bc:
	kE = m.G1
	if kE == 0 {
		w = dg
		goto b
	}
	bA = dg
bd:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(c == 14) != 0 {
		goto be
	}
	dk = bA
bf:
	lu = m.G1
	if lu == 0 {
		w = dk
		goto b
	}
	fm = U
	ag = dk
bg:
	lv = m.G1
	if lv == 0 {
		goto bh
	}
	bO = fm
bi:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(c == 15) != 0 {
		goto bj
	}
	aM = bO
bk:
	mb = m.G1
	if mb == 0 {
		goto bl
	}
	bR = t
bm:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(c == 16) != 0 {
		goto bn
	}
bo:
	mf = m.G1
	if mf == 0 {
		goto bp
	}
	dp = bR
bq:
	mg = m.G1
	if mg == 0 {
		goto br
	}
	dq = dp
	dr = aM
	bS = ag
bs:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(c == 17) != 0 {
		goto bt
	}
	ds = bS
bu:
	ml = m.G1
	if ml == 0 {
		w = ds
		goto b
	}
	bT = dq
	bU = dr
	ah = B
	v = ds
n:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(c == 18) != 0 {
		goto bv
	}
	ai = bT
bw:
	mp = m.G1
	if mp != 0 {
		goto bx
	}
	dt = base.B2i32(ai == 0)
by:
	mq = m.G1
	if mq == 0 {
		goto bz
	}
	bW = ai
	dw = dt
bA:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(c == 19) != 0 {
		goto bB
	}
bC:
	mx = m.G1
	if mx == 0 {
		goto bD
	}
	bX = bW
	dx = dw
bE:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(c == 20) != 0 {
		goto bF
	}
	dy = v
bG:
	mB = m.G1
	if mB == 0 {
		w = dy
		goto b
	}
	dz = bX
	dA = dx
	dB = ah
	bY = dy
	dC = o
	dD = u
bH:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(c == 21) != 0 {
		goto bI
	}
	dE = bY
bJ:
	mF = m.G1
	if mF == 0 {
		w = dE
		goto b
	}
	bZ = dz
	aO = dA
	b0 = dB
	b1 = dE
	b2 = dC
	b3 = dD
o:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(c == 22) != 0 {
		goto bK
	}
bL:
	mI = m.G1
	if mI == 0 {
		goto bM
	}
	fD = bZ
	fE = aO
	fF = b0
	dF = b1
	dG = b2
	fG = b3
bN:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(c == 23) != 0 {
		goto bO
	}
bP:
	ne = m.G1
	if ne == 0 {
		goto bQ
	}
	w = dF
b:
	nf = m.G1
	if nf == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 32
	fR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(G)))
	fT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = fS
	z = fZ
	dK = fT
	b5 = fU
	aP = fV
	dL = fW
	C = fX
	D = fY
	goto G
a:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = k
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = j
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 32
	m.StepsLeft = b
	return 0
H:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	c = f6
	goto I
J:
	f8 = m.G0
	dM = f8 - 32
	m.G0 = dM
	aQ = base.B2i32(H <= 0)
	A = dM
	goto K
L:
	if aQ != 0 {
		aa = H
		an = aQ
		ao = b5
		ap = aP
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(H<<2+z-4)))
	gb = m.G0
	dN = 16
	b6 = gb - dN
	m.G0 = b6
	dO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dO
	gc = *(*int32)(unsafe.Add(a, uint32(dO+8)))
	m.StepsLeft = b - 1
	gd = Fn8556(m, gc)
	a = m.M
	b = m.StepsLeft
	m.G0 = b6 + dN
	aj = gd
	ak = ga
	goto M
N:
	E = H
	N = 2
	goto j
O:
	b7 = 0
	gg = m.G1
	if gg == 2 {
		goto bS
	}
	X = ak
	dR = b7
bT:
	gn = m.G1
	if gn == 2 {
		goto bU
	}
	b8 = b7
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	aR = dR
	dT = b7
bX:
	gw = m.G1
	if gw == 0 {
		goto bY
	}
	aS = aR
bZ:
	gx = m.G1
	dU = 0
	if base.B2i32(gx == dU)|base.B2i32(b8 == dU) != 0 {
		goto b0
	}
	b9 = X
b1:
	gA = m.G1
	if gA == 0 {
		goto b2
	}
	al = b9
	dV = aS
b3:
	gB = m.G1
	if gB == 0 {
		goto b4
	}
	ca = dV
b5:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(b8 == 1) != 0 {
		goto b6
	}
	dX = al
b7:
	gG = m.G1
	if gG == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gQ = m.G1
	if gQ == 1 {
		d = H
		e = z
		f = aj
		g = ak
		h = aP
		i = C
		j = D
		k = 0
		goto a
	}
	aT = cb
	goto P
bS:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 8
	gk = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gm = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	X = gl
	dR = gm
	goto bT
p:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = d0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = dY
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 8
	cb = 0
	goto g
bU:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	b8 = gu
	goto bV
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(X)))
	aR = dS
	dT = dS & 32768
	goto bX
bY:
	if dT != 0 {
		al = X
		dV = aR
		goto b3
	}
	aS = int32(uint32(aR)>>16) & 15
	goto bZ
b0:
	m.StepsLeft = b - 1
	gy = Fn4714(m, X, aS)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		dY = X
		dZ = aS
		d0 = 0
		goto p
	}
	b9 = gy
	goto b1
b2:
	cb = b9
	goto g
b4:
	gC = *(*int32)(unsafe.Add(a, uint32(al+28)))
	ca = gC
	goto b5
b6:
	m.StepsLeft = b - 1
	gE = Fn4714(m, al, ca)
	a = m.M
	b = m.StepsLeft
	dW = 1
	gF = m.G1
	if gF == dW {
		dY = al
		dZ = ca
		d0 = dW
		goto p
	}
	dX = gE
	goto b7
b8:
	cb = dX
	goto g
Q:
	d2 = H - 1
	if d2 != 0 {
		E = d2
		N = aT
		goto j
	}
	aa = 0
	an = aj
	ao = ak
	ap = aT
	goto f
R:
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	gT = base.B2i32(uint32(E) < 2)
	if uint32(E) < 2 {
		er = E
		ct = z
		cu = gT
		cv = cc
		ba = N
		goto an
	}
	d3 = base.B2i32(E != 2)
	if E != 2 {
		aa = E
		an = d3
		ao = cc
		ap = N
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = gU
	O = d3
	P = cc
	goto S
T:
	cd = 0
	gW = m.G1
	if gW == 2 {
		goto b9
	}
	aV = N
	d4 = cd
	aW = 1
	d5 = cd
ca:
	g5 = m.G1
	if g5 == 2 {
		goto cb
	}
	ce = cd
cc:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	Q = d4
	cg = d5
ce:
	he = m.G1
	d6 = 0
	if base.B2i32(he == d6)|base.B2i32(ce == d6) != 0 {
		goto cf
	}
	ch = aV
cg:
	hh = m.G1
	if hh != 0 {
		goto ch
	}
	ci = base.B2i32(ch == 0)
ci:
	hi = m.G1
	if hi == 0 {
		goto cj
	}
	aX = ci
	aY = aW
ck:
	hk = m.G1
	if hk == 0 {
		goto cl
	}
	cj = aX
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(ce == 1) != 0 {
		goto cn
	}
co:
	ho = m.G1
	if ho == 0 {
		goto cp
	}
cq:
	hp = m.G1
	if hp != 0 {
		goto cr
	}
	d9 = 0
cs:
	ck = d9
q:
	hq = m.G1
	if hq == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ee = 1
	hA = m.G1
	if hA == ee {
		d = am
		e = z
		f = O
		g = P
		h = N
		i = C
		j = D
		k = ee
		goto a
	}
	Y = ed
	goto U
b9:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 16
	g0 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = g1
	d4 = g4
	aW = g3
	d5 = g2
	goto ca
s:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = ec
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ea
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = cg
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	ed = 0
	goto r
cb:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	ce = hb
	goto cc
cd:
	hd = m.G0
	cf = hd - 16
	m.G0 = cf
	Q = cf
	cg = cf + 12
	goto ce
cf:
	d7 = 1
	m.StepsLeft = b - 1
	hf = Fn3446(m, aV, 17970916, d7, cg)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == d7 {
		ea = aV
		eb = aW
		ec = 0
		goto s
	}
	ch = hf
	goto cg
ch:
	ci = ch
	goto ci
cj:
	if ci != 0 {
		ck = aW
		goto q
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aX = hj
	aY = 1
	goto ck
cl:
	switch aX {
	case 0:
		goto cq
	default:
	case 6:
		ck = aY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 16838220
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aX
	hl = *(*int32)(unsafe.Add(a, _consts[24]))
	cj = hl
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn3962(m, cj, 17970880, Q)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	hn = m.G1
	if hn == d8 {
		ea = cj
		eb = aY
		ec = d8
		goto s
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	d9 = aY
	goto cs
ct:
	m.G0 = Q + 16
	ed = ck
	goto r
V:
	m.StepsLeft = b - 1
	hC = Fn6067(m, am)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		d = am
		e = z
		f = O
		g = P
		h = Y
		i = C
		j = D
		k = 2
		goto a
	}
	Z = hC
	goto W
X:
	hF = base.B2i32(Z&1 == 0)
	if Z&1 == 0 {
		a1 = Z
		eh = hF
		cl = O
		cm = P
		cn = Y
		goto ab
	}
	a0 = Z >> 1
	ef = base.B2i32(a0 < 0)
	if a0 < 0 {
		ej = a0
		cp = ef
		cq = O
		ek = P
		a2 = Y
		goto ae
	}
	cF = a0
	cG = ef
	cH = O
	cI = P
	cJ = Y
	goto k
Y:
	eg = 1
	m.StepsLeft = b - 1
	Fn8570(m, aa, eg, 2)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == eg {
		d = aa
		e = z
		f = an
		g = ao
		h = ap
		i = C
		j = D
		k = 3
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	hK = *(*int32)(unsafe.Add(a, uint32(a1)))
	co = int32(uint32(hK)>>13) & 1
	if co != 0 {
		a4 = a1
		a5 = co
		a6 = cl
		a7 = cm
		a8 = cn
		goto ak
	}
	ei = co
	goto ad
af:
	el = 2
	if a2 == 0 {
		w = el
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = hM
	cr = el
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3962(m, a3, 16843662, 0)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		d = a3
		e = cp
		f = cq
		g = cr
		h = a2
		i = C
		j = D
		k = 4
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hR = m.G1
	if hR == 2 {
		goto cu
	}
	a9 = a4
cv:
	hY = m.G1
	hZ = m.G1
	if hZ == 2 {
		goto cw
	}
	em = 0
cx:
	if base.B2i32(hY == 0)|base.B2i32(em == 0) != 0 {
		goto cy
	}
	eo = a9
cz:
	h8 = m.G1
	if h8 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ik = m.G1
	if ik == 1 {
		d = a4
		e = a5
		f = a6
		g = a7
		h = a8
		i = C
		j = D
		k = 5
		goto a
	}
	cs = eq
	goto am
cu:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	a9 = hX
	goto cv
cB:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = en
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ep = 4
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + ep
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = a9
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + ep
	eq = 0
	goto t
cw:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	em = h5
	goto cx
cy:
	en = 0
	m.StepsLeft = b - 1
	h6 = Fn5895(m, a9, en)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto cB
	}
	eo = h6
	goto cz
cA:
	eq = eo
	goto t
ao:
	cw = er
	goto ap
aq:
	cx = 0
	io = m.G1
	if io == 2 {
		goto cC
	}
	bc = ba
	es = cx
	bd = 1
	et = cx
cD:
	ix = m.G1
	if ix == 2 {
		goto cE
	}
	cy = cx
cF:
	iE = m.G1
	if iE == 0 {
		goto cG
	}
	R = es
	cA = et
cH:
	iG = m.G1
	eu = 0
	if base.B2i32(iG == eu)|base.B2i32(cy == eu) != 0 {
		goto cI
	}
	cB = bc
cJ:
	iJ = m.G1
	if iJ != 0 {
		goto cK
	}
	cC = base.B2i32(cB == 0)
cL:
	iK = m.G1
	if iK == 0 {
		goto cM
	}
	be = cC
	bf = bd
cN:
	iM = m.G1
	if iM == 0 {
		goto cO
	}
	cD = be
cP:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(cy == 1) != 0 {
		goto cQ
	}
cR:
	iQ = m.G1
	if iQ == 0 {
		goto cS
	}
cT:
	iR = m.G1
	if iR != 0 {
		goto cU
	}
	ex = 0
cV:
	cE = ex
u:
	iS = m.G1
	if iS == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i2 = m.G1
	if i2 == 1 {
		d = cw
		e = ct
		f = cu
		g = cv
		h = ba
		i = C
		j = D
		k = 6
		goto a
	}
	eC = eB
	goto ar
cC:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 16
	is = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bb)))
	iu = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = it
	es = iw
	bd = iv
	et = iu
	goto cD
w:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = eA
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ey
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cA
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 16
	eB = 0
	goto v
cE:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	cy = iD
	goto cF
cG:
	iF = m.G0
	cz = iF - 16
	m.G0 = cz
	R = cz
	cA = cz + 12
	goto cH
cI:
	ev = 1
	m.StepsLeft = b - 1
	iH = Fn3446(m, bc, 17970916, ev, cA)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == ev {
		ey = bc
		ez = bd
		eA = 0
		goto w
	}
	cB = iH
	goto cJ
cK:
	cC = cB
	goto cL
cM:
	if cC != 0 {
		cE = bd
		goto u
	}
	iL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	be = iL
	bf = 1
	goto cN
cO:
	switch be {
	case 0:
		goto cT
	default:
	case 6:
		cE = bf
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 16838220
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = be
	iN = *(*int32)(unsafe.Add(a, _consts[24]))
	cD = iN
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn3962(m, cD, 17970880, R)
	a = m.M
	b = m.StepsLeft
	ew = 1
	iP = m.G1
	if iP == ew {
		ey = cD
		ez = bf
		eA = ew
		goto w
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	ex = bf
	goto cV
cW:
	m.G0 = R + 16
	eB = cE
	goto v
at:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	bi = base.B2i32(6 < uint32(l))
	goto au
av:
	if bi != 0 {
		I = bh
		cL = bi
		goto l
	}
	i5 = base.B2i32(int32(1)<<(uint(l)%32)&69 == 0)
	if int32(1)<<(uint(l)%32)&69 == 0 {
		I = bh
		cL = i5
		goto l
	}
	if r == 0 {
		goto cX
	}
	if uint32(l) <= 6 {
		goto cY
	}
	eE = 0
cZ:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eE
	i7 = *(*int32)(unsafe.Add(a, _consts[25]))
	bj = i7
	bk = A + 16
	goto aw
cX:
	w = 2
	goto b
cY:
	i6 = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[26])))
	eE = i6
	goto cZ
ax:
	m.StepsLeft = b - 1
	Fn3962(m, bj, 16851596, bk)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		d = bj
		e = bk
		f = aq
		g = l
		h = r
		i = cK
		j = ar
		k = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	n = cK
	goto aB
aC:
	if n != 0 {
		as = aq
		at = ar
		goto x
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l)))
	if jd&31 != 12 {
		as = aq
		at = ar
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cN = cM & -2
	bl = cN
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 17210864 {
		cS = bl
		F = cN
		au = l
		J = cM
		goto aG
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bl)+52))
	if eF != 0 {
		bl = eF
		goto c0
	}
	as = cN
	at = cM
x:
	eG = l & 1
	if eG == 0 {
		goto c1
	}
	eK = eG
c2:
	cO = eK
	cP = as
	cQ = at
	goto aD
c1:
	eH = l & 2
	if eH != 0 {
		t = I
		bx = eH
		by = as
		x = l
		o = r
		u = at
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	eJ = base.B2i32(eI&31 != 10)
	if eI&31 != 10 {
		t = I
		bx = eJ
		by = as
		x = l
		o = r
		u = at
		goto m
	}
	eK = eJ
	goto c2
aE:
	m.StepsLeft = b - 1
	jf = Fn505(m, l)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		d = I
		e = cO
		f = cP
		g = l
		h = r
		i = n
		j = cQ
		k = 8
		goto a
	}
	cR = jf
	goto aF
aH:
	if I == -1 {
		dz = I
		dA = cS
		dB = F
		bY = au
		dC = r
		dD = J
		goto bH
	}
	cT = F
	goto aI
aJ:
	av = cT
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = base.B2i32(av == 17210864)
	if av == 17210864 {
		eM = av
		cX = eL
		goto aO
	}
	cU = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if cU != 0 {
		av = cU
		goto c3
	}
	cV = cU
	cW = eL
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3988(m, F, 17210864)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		d = cV
		e = cW
		f = F
		g = au
		h = r
		i = n
		j = J
		k = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	eN = au + 20
	if J&1 == 0 {
		goto c4
	}
	cY = eN
c5:
	jp = *(*int32)(unsafe.Add(a, uint32(cY)))
	ab = jp
	p = cY
	goto aQ
c4:
	jo = *(*int32)(unsafe.Add(a, uint32(eN)))
	cY = jo
	goto c5
aR:
	aw = 0
	jr = m.G1
	if jr == 2 {
		goto c6
	}
	ac = ab
	eO = aw
	cZ = aw
	eP = aw
	ad = aw
c7:
	jB = m.G1
	if jB == 2 {
		goto c8
	}
	ay = aw
c9:
	jI = m.G1
	if jI == 0 {
		goto da
	}
	bm = eO
	S = eP
db:
	jK = m.G1
	eS = 0
	if base.B2i32(jK == eS)|base.B2i32(ay == eS) != 0 {
		goto dc
	}
	q = cZ
dd:
	jN = m.G1
	if jN != 0 {
		goto de
	}
	ae = base.B2i32(q == 0)
df:
	jO = m.G1
	if jO == 0 {
		goto dg
	}
	c0 = ae
	az = S
	aA = ad
dh:
	jQ = m.G1
	if jQ == 0 {
		goto di
	}
	c2 = c0
dj:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(ay == 1) != 0 {
		goto dk
	}
dl:
	jT = m.G1
	if jT == 0 {
		goto dm
	}
	eW = c2
dn:
	jU = m.G1
	jV = m.G1
	if jV != 0 {
		goto do
	}
	c3 = q + 20
	if aA&1 != 0 {
		goto dp
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c3)))
	eX = jW
dq:
	*(*int32)(unsafe.Add(a, uint32(eX))) = ac
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	c4 = c3
	eY = jX & 8
dr:
	if eY != 0 {
		goto ds
	}
	eZ = 1
dt:
	if eZ != 0 {
		goto du
	}
dv:
	j0 = m.G1
	if j0 == 0 {
		goto dw
	}
	bo = c4
	bp = az
	bq = aA
h:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(ay == 3) != 0 {
		goto dx
	}
dy:
	j3 = m.G1
	if j3 == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kd = m.G1
	if kd == 1 {
		d = ab
		e = cX
		f = F
		g = p
		h = r
		i = n
		j = J
		k = 10
		goto a
	}
	s = e0
	goto aS
c6:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 20
	jv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(ax)))
	jx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	jA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ac = jw
	eO = jx
	cZ = jA
	eP = jy
	ad = jz
	goto c7
c:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = bv
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ac
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bu
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 20
	e0 = 0
	goto y
c8:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ay = jH
	goto c9
da:
	jJ = *(*int32)(unsafe.Add(a, _consts[27]))
	eQ = 1
	if uint32(ac) <= uint32(eQ) {
		goto dA
	}
	eR = ac
dB:
	bm = jJ
	S = eR<<2 + 16
	goto db
dA:
	eR = eQ
	goto dB
dc:
	m.StepsLeft = b - 1
	jL = Fn4442(m, bm, S, 17210864)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		br = bm
		bs = cZ
		bt = S
		bu = ad
		bv = 0
		goto c
	}
	q = jL
	goto dd
de:
	ae = bm
	goto df
dg:
	if ae != 0 {
		bo = ae
		bp = S
		bq = ad
		goto h
	}
	if q&3 != 0 {
		bo = ae
		bp = S
		bq = ad
		goto h
	}
	jP = *(*int32)(unsafe.Add(a, uint32(q)))
	if jP&31 != 12 {
		bo = ae
		bp = S
		bq = ad
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eU = eT & -2
	c0 = eU
	az = eU
	aA = eT
	goto dh
di:
	bn = c0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 17210864 {
		eW = bn
		goto dn
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	if c1 != 0 {
		bn = c1
		goto dC
	}
	c2 = c1
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3988(m, az, 17210864)
	a = m.M
	b = m.StepsLeft
	eV = 1
	jS = m.G1
	if jS == eV {
		br = c2
		bs = q
		bt = az
		bu = aA
		bv = eV
		goto c
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	c4 = eW
	eY = ac
	goto dr
dp:
	eX = c3
	goto dq
ds:
	eZ = jU
	goto dt
du:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(ay == 2) != 0 {
		goto dD
	}
dE:
	goto dv
dD:
	m.StepsLeft = b - 1
	Fn8400(m, q)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		br = c4
		bs = q
		bt = az
		bu = aA
		bv = 2
		goto c
	}
	goto dE
dw:
	e0 = q
	goto y
dx:
	m.StepsLeft = b - 1
	Fn3989(m, q, 16851687)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		br = bo
		bs = q
		bt = bp
		bu = bq
		bv = 3
		goto c
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if s&3 != 0 {
		bZ = ab
		aO = s
		b0 = F
		b1 = p
		b2 = r
		b3 = J
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, uint32(s)))
	if kf&31 != 12 {
		bZ = ab
		aO = s
		b0 = F
		b1 = p
		b2 = r
		b3 = J
		goto o
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e2 = e1 & -2
	c5 = e2
	bw = e1
	af = e2
	goto aU
aV:
	aC = c5
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = base.B2i32(aC == 17210864)
	if aC == 17210864 {
		e4 = aC
		c9 = e3
		goto a0
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	if c6 != 0 {
		aC = c6
		goto dF
	}
	c7 = c6
	c8 = e3
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3988(m, af, 17210864)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		d = c7
		e = s
		f = c8
		g = p
		h = bw
		i = n
		j = af
		k = 11
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	e5 = s + 20
	if bw&1 == 0 {
		goto dG
	}
	K = e5
dH:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(K))) = T
	km = int32(*(*uint16)(unsafe.Add(a, uint32(p)+12)))
	*(*uint16)(unsafe.Add(a, uint32(K)+12)) = uint16(km)
	kn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = kn
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(p)+14)))
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(ko)
	kp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = kp
	if 1073741824 <= uint32(T) {
		fD = K
		fE = s
		fF = c9
		dF = p
		dG = T
		fG = af
		goto bN
	}
	kq = base.B2i32(T == 0)
	if T == 0 {
		da = kq
		db = T
		goto z
	}
	aD = T << 2
	kr = base.B2i32(aD == 0)
	if aD == 0 {
		da = kr
		db = aD
		goto z
	}
	e6 = 16
	e7 = p + e6
	base.MemoryCopy(m, K+e6, e7, aD)
	da = e7
	db = aD
z:
	e8 = A + 28
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = e8
	ks = *(*int32)(unsafe.Add(a, uint32(e8)))
	dc = ks
	dd = da
	de = db
	goto a2
dG:
	kl = *(*int32)(unsafe.Add(a, uint32(e5)))
	K = kl
	goto dH
a3:
	m.StepsLeft = b - 1
	ku = Fn506(m, s)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		d = dc
		e = s
		f = dd
		g = p
		h = de
		i = n
		j = af
		k = 12
		goto a
	}
	df = ku
	goto a4
a5:
	if n != 0 {
		bT = t
		bU = bx
		ah = by
		v = x
		goto n
	}
	ky = *(*int32)(unsafe.Add(a, uint32(x)))
	e9 = ky & 31
	bz = e9
	B = base.B2i32(e9 == 14)
	goto a6
a7:
	if B != 0 {
		fm = bz
		ag = x
		goto bg
	}
	U = bz - 4
	goto a8
a9:
	switch U {
	case 0:
	case 1:
		dq = t
		dr = U
		bS = x
		goto bs
	default:
		bT = t
		bU = U
		ah = B
		v = x
		goto n
	case 11:
		bA = x
		goto bd
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	kC = Fn507(m, x, t, o)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		d = t
		e = U
		f = B
		g = x
		h = o
		i = n
		j = u
		k = 13
		goto a
	}
	dg = kC
	goto bc
be:
	dh = 0
	kG = m.G1
	if kG == 2 {
		goto dI
	}
	bB = bA
	bC = t
	aF = o
	fa = dh
	fb = dh
dJ:
	kQ = m.G1
	if kQ == 2 {
		goto dK
	}
	aG = dh
dL:
	kX = m.G1
	if kX == 0 {
		goto dM
	}
	aH = fa
	aI = fb
dN:
	kZ = m.G1
	if kZ == 0 {
		goto dO
	}
	di = bB
	bD = bC
	dj = aF
dP:
	k2 = m.G1
	fe = 0
	if base.B2i32(k2 == fe)|base.B2i32(aG == fe) != 0 {
		goto dQ
	}
dR:
	k4 = m.G1
	if k4 == 0 {
		goto dS
	}
	aJ = di
	V = bD
	ff = dj
dT:
	k5 = m.G1
	if k5 == 0 {
		goto dU
	}
	bE = ff
dV:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(aG == 1) != 0 {
		goto dW
	}
	bF = bE
dX:
	la = m.G1
	if la == 0 {
		goto dY
	}
	bG = aJ
	bH = aH
dZ:
	lc = m.G1
	if lc|bH != 0 {
		goto d0
	}
	fi = 1
	bI = V<<(uint(fi)%32) | fi
d1:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(aG == 3) != 0 {
		goto d2
	}
	fj = bI
d3:
	fk = fj
d4:
	lj = m.G1
	if lj == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lt = m.G1
	if lt == 1 {
		d = t
		e = U
		f = B
		g = bA
		h = o
		i = n
		j = u
		k = 14
		goto a
	}
	dk = fl
	goto bf
dI:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 20
	kK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)))
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bB = kL
	bC = kP
	aF = kM
	fa = kN
	fb = kO
	goto dJ
d:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = bN
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = aI
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 20
	fl = 0
	goto A
dK:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	aG = kW
	goto dL
dM:
	kY = m.G0
	fc = kY - 16
	m.G0 = fc
	aH = base.B2i32(bC != -1)
	aI = fc
	goto dN
dO:
	if aH != 0 {
		aJ = bB
		V = bC
		ff = aF
		goto dT
	}
	k0 = base.B2i32(aF == 0)
	if aF == 0 {
		fk = 2
		goto d4
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	fd = Fn188(m, bB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI))) = fd
	di = fd
	bD = k1
	dj = k0
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn3962(m, bD, 16956796, aI)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		bJ = di
		bK = bD
		bL = dj
		bM = aH
		bN = 0
		goto d
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	k6 = Fn3462(m, aJ)
	a = m.M
	b = m.StepsLeft
	bE = k6
	goto dV
dW:
	m.StepsLeft = b - 1
	k8 = Fn505(m, bE)
	a = m.M
	b = m.StepsLeft
	fg = 1
	k9 = m.G1
	if k9 == fg {
		bJ = aJ
		bK = V
		bL = bE
		bM = aH
		bN = fg
		goto d
	}
	bF = k8
	goto dX
dY:
	m.StepsLeft = b - 1
	lb = Fn3463(m, aJ)
	a = m.M
	b = m.StepsLeft
	bG = lb
	bH = base.B2i32(1073741823 < uint32(V))
	goto dZ
d0:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(aG == 2) != 0 {
		goto d6
	}
	fh = V
d7:
	bI = fh
	goto d1
d6:
	m.StepsLeft = b - 1
	le = Fn3237(m, V)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		bJ = bG
		bK = V
		bL = bF
		bM = bH
		bN = 2
		goto d
	}
	fh = le
	goto d7
d2:
	m.StepsLeft = b - 1
	lh = Fn518(m, bF, bG, bI)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		bJ = bG
		bK = bI
		bL = bF
		bM = bH
		bN = 3
		goto d
	}
	fj = lh
	goto d3
d5:
	m.G0 = aI + 16
	fl = fk
	goto A
bh:
	lw = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bO = lw
	goto bi
bj:
	dl = 0
	ly = m.G1
	if ly == 2 {
		goto d8
	}
	y = bO
	fn = dl
	fo = dl
d9:
	lG = m.G1
	if lG == 2 {
		goto ea
	}
	fp = dl
eb:
	lN = m.G1
	if lN == 0 {
		goto ec
	}
	dn = fn
	aL = fo
ed:
	lP = m.G1
	if lP == 0 {
		goto ee
	}
	bP = dn
ef:
	lT = m.G1
	fu = 0
	if base.B2i32(lT == fu)|base.B2i32(fp == fu) != 0 {
		goto eg
	}
	fw = y
eh:
	lW = m.G1
	if lW != 0 {
		goto ei
	}
	fx = base.B2i32(fw&-3 != 0)
ej:
	bQ = fx
i:
	lX = m.G1
	if lX == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ma = m.G1
	if ma == 1 {
		d = t
		e = bO
		f = B
		g = ag
		h = o
		i = n
		j = u
		k = 15
		goto a
	}
	aM = fy
	goto bk
d8:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 12
	lC = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(dm)))
	lE = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	y = lD
	fn = lF
	fo = lE
	goto d9
el:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 0
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(do))) = y
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = aL
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 12
	fy = 0
	goto B
ea:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	fp = lM
	goto eb
ec:
	lO = m.G0
	fq = lO - 16
	m.G0 = fq
	dn = base.B2i32(y == 0)
	aL = fq
	goto ed
ee:
	if dn != 0 {
		goto C
	}
	if y&3 != 0 {
		goto C
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(y)))
	ft = lQ & 31
em:
	switch ft - 10 {
	case 0:
		bQ = 0
		goto i
	default:
	case 5:
		goto en
	case 11:
		goto eo
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	lS = *(*int32)(unsafe.Add(a, _consts[28]))
	bP = lS
	goto ef
C:
	fr = base.I32_rotl(y, int32(31))
	if int32(1)<<(uint(fr)%32)&43 != 0 {
		goto eq
	}
	fs = 0
er:
	if fs != 0 {
		goto ep
	}
	ft = y&1 | 20
	goto em
eq:
	fs = base.B2i32(uint32(fr) <= 5)
	goto er
en:
	lR = *(*int32)(unsafe.Add(a, uint32(y+12)))
	bQ = base.B2i32(lR == 1)
	goto i
eo:
	bQ = base.B2i32(uint32(y) < 2)
	goto i
eg:
	fv = 1
	m.StepsLeft = b - 1
	lU = Fn8594(m, y, bP, fv, aL)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == fv {
		goto el
	}
	fw = lU
	goto eh
ei:
	fx = bP
	goto ej
ek:
	m.G0 = aL + 16
	fy = bQ
	goto B
bl:
	if aM != 0 {
		dp = t
		goto bq
	}
	if o != 0 {
		mc = *(*int32)(unsafe.Add(a, _consts[24]))
		bR = mc
		goto bm
	}
	w = 2
	goto b
bn:
	m.StepsLeft = b - 1
	Fn3962(m, bR, 16830183, 0)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		d = bR
		e = aM
		f = B
		g = ag
		h = o
		i = n
		j = u
		k = 16
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	mh = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	bh = dp
	eD = aM
	aq = B
	l = mh
	r = o
	cK = n
	ar = u
	goto as
bt:
	m.StepsLeft = b - 1
	mj = Fn509(m, bS, o)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		d = dq
		e = dr
		f = B
		g = bS
		h = o
		i = n
		j = u
		k = 17
		goto a
	}
	ds = mj
	goto bu
bv:
	m.StepsLeft = b - 1
	mn = Fn6064(m, v, 5, 16860276, 16820114)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		d = bT
		e = bU
		f = ah
		g = v
		h = o
		i = n
		j = u
		k = 18
		goto a
	}
	ai = mn
	goto bw
bx:
	dt = bU
	goto by
bz:
	if dt != 0 {
		goto D
	}
	if ai&3 != 0 {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ai)))
	mr = base.B2i32(fz&31 == 5)
	if fz&31 == 5 {
		bX = ai
		dx = mr
		goto bE
	}
D:
	if o == 0 {
		goto es
	}
	ms = *(*int32)(unsafe.Add(a, _consts[25]))
	if v == 0 {
		goto E
	}
	if v&3 != 0 {
		goto E
	}
	aN = v + 4
e:
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bV == 0 {
		goto et
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if mt&8220 != 0 {
		goto eu
	}
	fC = bV
ev:
	dv = fC
ew:
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	bW = ms
	dw = dv
	goto bA
es:
	w = 2
	goto b
E:
	switch v {
	case 0:
		aN = 18731348
		goto e
	default:
	case 2:
		goto ex
	case 6:
		goto ey
	}
	if v&1 != 0 {
		goto ez
	}
	fA = 18732892
eA:
	aN = fA
	goto e
ey:
	aN = 18731344
	goto e
ex:
	aN = 18731340
	goto e
ez:
	fA = 18731276
	goto eA
et:
	dv = 0
	goto ew
eu:
	fB = bV
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(fB+20)))
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if mu&8220 != 0 {
		fB = du
		goto eB
	}
	fC = du
	goto ev
bB:
	m.StepsLeft = b - 1
	Fn3962(m, bW, 16851663, A)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		d = bW
		e = dw
		f = ah
		g = v
		h = o
		i = n
		j = u
		k = 19
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.StepsLeft = b - 1
	mz = Fn509(m, bX, o)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		d = bX
		e = dx
		f = ah
		g = v
		h = o
		i = n
		j = u
		k = 20
		goto a
	}
	dy = mz
	goto bG
bI:
	m.StepsLeft = b - 1
	mD = Fn506(m, bY)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		d = dz
		e = dA
		f = dB
		g = bY
		h = dC
		i = n
		j = dD
		k = 21
		goto a
	}
	dE = mD
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3989(m, aO, 16851687)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		d = bZ
		e = aO
		f = b0
		g = b1
		h = b2
		i = n
		j = b3
		k = 22
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	fH = 0
	mK = m.G1
	if mK == 2 {
		goto eC
	}
	dH = 4
	fJ = fH
eD:
	mR = m.G1
	if mR == 2 {
		goto eE
	}
	fK = fH
eF:
	mY = m.G1
	if mY == 0 {
		goto eG
	}
	dI = dH
	dJ = fJ
eH:
	m1 = m.G1
	fL = 0
	if base.B2i32(m1 == fL)|base.B2i32(fK == fL) != 0 {
		goto eI
	}
eJ:
	m3 = m.G1
	if m3 == 0 {
		goto eK
	}
eL:
	nd = m.G1
	if nd == 1 {
		d = fD
		e = fE
		f = fF
		g = dF
		h = dG
		i = n
		j = fG
		k = 23
		goto a
	}
	goto bP
eC:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 8
	mO = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(fI)))
	mQ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	dH = mP
	fJ = mQ
	goto eD
eM:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = 0
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = dI
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = dJ
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 8
	goto eL
eE:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 4
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	fK = mX
	goto eF
eG:
	mZ = m.G0
	b4 = mZ - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4))) = dH
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = dG
	m0 = *(*int32)(unsafe.Add(a, _consts[24]))
	dI = m0
	dJ = b4
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn3962(m, dI, 16957968, dJ)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		goto eM
	}
	goto eJ
eK:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = A + 32
	m.StepsLeft = b
	return w
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, fL, fM, fN, fO, fP, z, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, K, x, L, b0, P, c6, b1, b2, c7, c8, f, e, f2 int32
	var f3, f4, f5, f6, f7, f8, g, f9, c9, b3, b4, d, aa, ga, da, a0 int32
	var gb, gc, gd, ge, gf, a1, gg, gh, gi, gj, ab, an, aA, db, gk, gl int32
	var gm, gn, gp, gq, gr, b5, gs, ao, gt, gu, dc, dd, de, a2, a3, gv int32
	var b6, df, gw, dg, gx, gy, gz, dh, gA, di, a4, a5, gB, gC, b7, gD int32
	var dj, gE, gF, dk, dl, dm, dn, gG, gH, gI, gJ, gK, gL, a6, gM, gN int32
	var gO, do, gP, h, gQ, dp, a7, a8, gR, gS, dq, gT, a9, ac, gU, ba int32
	var gV, dr, ds, dt, b8, gW, du, gX, gY, gZ, dv, g0, bb, ap, aq, ar int32
	var g1, g2, g3, bc, g4, dw, bd, aB, N, aC, g5, be, g6, b9, g7, g8 int32
	var g9, ha, hb, dx, hc, hd, bf, dy, he, hf, hg, hh, hi, hj, hk, dz int32
	var hl, dA, ai, dB, hm, hn, ho, dC, hp, hq, ca, hr, dD, hs, ht, hu int32
	var hv, hw, hx, hy, dE, hz, hA, hB, dF, hC, dG, hD, dH, dI, dJ, hE int32
	var hF, Q, w, aD, T, hG, hH, dK, dL, bg, bh, hI, dM, hJ, hK, hL int32
	var dN, ad, hM, hN, dO, dP, bi, bj, hO, dQ, hP, hQ, hR, dR, aj, hS int32
	var dS, bk, hT, hU, hV, cb, hW, R, v, cc, c, hX, bl, hY, hZ, dT int32
	var dU, bm, bn, h0, dV, h1, h2, h3, dW, aE, h4, h5, dX, dY, bo, aF int32
	var h6, dZ, h7, h8, h9, d0, cd, ia, ib, bp, d1, ic, id, ie, d2, d3 int32
	var ig, ce, d4, d5, d6, ih, d7, U, as, at, bq, br, ii, d8, d9, bs int32
	var bt, ij, ea, ik, il, im, eb, in, io, ec, ae, bu, ip, cf, iq, ed int32
	var ir, is, it, ee, bv, af, au, iu, ef, iv, iw, ix, iy, iz, eg, iA int32
	var iB, bw, eh, iC, cg, iD, iE, iF, iG, iH, iI, iJ, iK, ei, iL, iM int32
	var ch, iN, ej, iO, iP, ci, iQ, iR, iS, iT, iU, iV, ek, iW, iX, iY int32
	var el, iZ, aG, i0, aH, i1, i2, i3, bx, i4, em, i5, en, eo, cj, aI int32
	var ck, cl, aJ, i6, ep, i7, i8, eq, cm, by, i9, er, es, ja, et, av int32
	var cn, co, eu, jb, jc, ev, cp, ew, bz, aK, ex, jd, je, jf, jg, jh int32
	var ji, ey, jj, bA, bB, cq, cr, cs, jk, jl, jm, S, jn, ct, ez, eA int32
	var jo, cu, eB, ag, V, bC, aL, bD, jp, eC, eD, bE, aM, jq, eE, jr int32
	var js, jt, eF, bF, ju, cv, jv, bG, eG, jw, jx, jy, eH, bH, bI, aw int32
	var jz, eI, jA, jB, jC, jD, jE, eJ, jF, jG, bJ, eK, jH, cw, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, eL, jQ, jR, cx, jS, eM, jT, jU, cy, jV int32
	var jW, jX, jY, jZ, j0, eN, j1, j2, j3, eO, j4, aN, j5, aO, j6, j7 int32
	var j8, bK, j9, eP, eQ, cz, cA, cB, cC, ka, eR, eS, ah, ak, eT, cD int32
	var eU, kb, cE, cF, kc, kd, eV, ke, kf, kg, kh, aP, ki, cG, cH, kj int32
	var kk, eW, kl, aQ, bL, bM, aR, km, kn, ko, ax, kp, eX, eY, eZ, kq int32
	var aS, kr, cI, e0, ks, kt, ku, kv, kw, kx, e1, ky, e2, e3, cJ, cK int32
	var bN, bO, cL, u, W, X, Y, kz, bP, kA, e4, kB, cM, e5, kC, e6 int32
	var cN, e7, kD, e8, al, O, aT, cO, cP, kE, aU, cQ, cR, kF, e9, fa int32
	var kG, kH, fb, bQ, aV, ay, aW, kI, cS, kJ, kK, kL, kM, kN, bR, kO int32
	var kP, kQ, kR, bS, cT, fc, fd, kS, kT, kU, kV, kW, kX, kY, fe, kZ int32
	var k0, k1, cU, cV, k2, ff, k3, k4, fg, k5, k6, k7, k8, k9, la, lb int32
	var bT, lc, ld, le, fh, lf, aX, lg, lh, aY, li, lj, lk, ll, lm, ln int32
	var fi, lo, lp, cW, bU, lq, lr, ls, lt, lu, lv, lw, cX, lx, fj, ly int32
	var lz, cY, lA, lB, fk, lC, fl, fm, lD, lE, lF, lG, lH, lI, fn, lJ int32
	var lK, lL, lM, lN, az, bV, bW, bX, cZ, lO, fo, fp, fq, lP, c0, lQ int32
	var lR, lS, lT, lU, c1, lV, lW, lX, aZ, fr, fs, lY, lZ, l5, l6, l7 int32
	var l8, l9, ft, ma, fu, mb, bY, bZ, mc, fv, c2, md, me, am, mf, c3 int32
	var fw, mg, fx, fy, mh, mi, mj, mk, ml, mm, c4, mn, mo, mp, fz, mq int32
	var fA, A, B, C, D, E, F, G, y, H, I, mr, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, ms, mt, c5, mu, mv, mw, i, j, k, l int32
	var n, o, p, q, r, s, t, mx, my, mz, mA, mB, mC, J, mD, mE int32
	var mF int32
	_ = lB
	Z = 0
	fL = m.G1
	if fL == 2 {
		goto t
	}
	K = l0
	x = l1
	L = l2
	b0 = l3
	P = l4
	c6 = Z
	b1 = Z
	b2 = Z
	c7 = Z
	c8 = Z
	f = Z
	e = Z
u:
	f2 = m.G1
	if f2 == 2 {
		goto v
	}
	g = Z
w:
	f9 = m.G1
	if f9 == 0 {
		goto x
	}
	b4 = c6
	d = c7
	aa = c8
y:
	ga = m.G1
	da = 0
	if base.B2i32(ga == da)|base.B2i32(g == da) != 0 {
		goto z
	}
	h = b1
A:
	gQ = m.G1
	if gQ == 0 {
		goto B
	}
	a7 = b4
	a8 = b2
C:
	gR = m.G1
	if gR == 0 {
		goto D
	}
	a9 = a7
	ac = a8
E:
	gU = m.G1
	if gU == 0 {
		goto F
	}
	ba = a9
G:
	gV = m.G1
	if gV == 0 {
		goto H
	}
	b8 = ba
I:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	gY = m.G1
	if gY == 0 {
		goto L
	}
	bb = K
	ap = x
	aq = P
	ar = b8
M:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	bc = bb
O:
	g4 = m.G1
	if g4 == 0 {
		goto P
	}
	bd = bc
	aB = ap
	N = aq
	aC = ar
c:
	g5 = m.G1
	if g5 != 0 {
		goto Q
	}
	be = aa + 12
R:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	dG = be
T:
	hD = m.G1
	if hD == 0 {
		goto U
	}
	Q = dG
	w = aB
	aD = aC
	T = ac
V:
	hG = m.G1
	if hG == 0 {
		goto W
	}
	bg = L
	bh = h
X:
	hI = m.G1
	if bg != 0 {
		goto Y
	}
	dM = 1
Z:
	if dM != 0 {
		goto aa
	}
	ad = bh
ab:
	hM = m.G1
	if hM == 0 {
		goto ac
	}
	bi = bg
	bj = aD
ad:
	hO = m.G1
	if bi != 0 {
		goto ae
	}
	dQ = 1
af:
	if dQ != 0 {
		goto ag
	}
	aj = bj
ah:
	hS = m.G1
	if hS == 0 {
		goto ai
	}
	bk = bi
aj:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	cb = Q
al:
	hW = m.G1
	if hW == 0 {
		A = cb
		B = w
		C = bk
		D = N
		E = aj
		F = ad
		G = T
		y = d
		H = f
		I = e
		goto b
	}
	R = cb
	v = bk
	cc = aj
	c = ad
am:
	hX = m.G1
	if hX != 0 {
		goto an
	}
	bl = base.B2i32(N == 0)
ao:
	hY = m.G1
	if hY == 0 {
		goto ap
	}
	bm = bl
	bn = cc
aq:
	h0 = m.G1
	if bm != 0 {
		goto ar
	}
	dV = 1
as:
	if dV != 0 {
		goto at
	}
	aE = bn
au:
	h4 = m.G1
	if h4 == 0 {
		goto av
	}
	bo = bm
	aF = T
aw:
	h6 = m.G1
	if aF != 0 {
		goto ax
	}
	dZ = 1
ay:
	if dZ != 0 {
		goto az
	}
	cd = bo
aA:
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto aB
	}
	bp = base.B2i32(cd == aE)
aC:
	if bp != 0 {
		goto aD
	}
	d1 = 1
aE:
	if d1 != 0 {
		goto aF
	}
	d3 = R
aG:
	ig = m.G1
	if ig == 0 {
		goto aH
	}
	U = d3
	as = w
	at = bp
	bq = aE
	br = aF
aI:
	ii = m.G1
	if ii == 0 {
		goto aJ
	}
	bs = bq
	bt = br
aK:
	ij = m.G1
	if bt != 0 {
		goto aL
	}
	ea = 1
aM:
	if ea != 0 {
		goto aN
	}
	ae = as
	bu = bs
aO:
	ip = m.G1
	if ip == 0 {
		goto aP
	}
	bv = at
	af = bu
	au = bt
aQ:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 11) != 0 {
		goto aR
	}
	aG = ae
aS:
	i0 = m.G1
	if i0 != 0 {
		goto aT
	}
	aH = bv + au
aU:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(g == 12) != 0 {
		goto aV
	}
	bx = U
aW:
	i4 = m.G1
	if i4 == 0 {
		goto aX
	}
	en = bx
	eo = aG
aY:
	cj = en
	aI = eo
	ck = aH
	cl = af
	aJ = au
e:
	i6 = m.G1
	if i6 == 0 {
		goto aZ
	}
	bA = cj
	bB = aI
	cq = ck
	cr = cl
	cs = aJ
a0:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(g == 13) != 0 {
		goto a1
	}
	S = f
a2:
	jn = m.G1
	if jn == 0 {
		goto a3
	}
	ag = bA
	V = bB
	bC = cq
	aL = cr
	bD = cs
a4:
	jp = m.G1
	if jp == 0 {
		goto a5
	}
	bE = bC
	aM = bD
a6:
	jq = m.G1
	if aM != 0 {
		goto a7
	}
	eE = 1
a8:
	if eE != 0 {
		goto a9
	}
	bF = bE
ba:
	ju = m.G1
	if ju == 0 {
		goto bb
	}
	bH = bF
	bI = aL
	aw = aM
bc:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(g == 15) != 0 {
		goto bd
	}
	aN = bI
be:
	j5 = m.G1
	if j5 != 0 {
		goto bf
	}
	aO = bH + aw
bg:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(g == 16) != 0 {
		goto bh
	}
	bK = ag
bi:
	j9 = m.G1
	if j9 == 0 {
		goto bj
	}
	eQ = bK
bk:
	cz = eQ
	cA = aO
	cB = aN
	cC = aw
f:
	ka = m.G1
	if ka != 0 {
		goto bl
	}
	eR = 0
bm:
	eS = cz
	ah = V
	ak = eR
	eT = cB
	cD = cC
	eU = e
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = m.G1
	if kb == 0 {
		goto bo
	}
	aQ = eS
	bL = eT
	bM = cD
	aR = eU
bp:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 17) != 0 {
		goto bq
	}
	ax = bL
br:
	kp = m.G1
	if kp == 0 {
		goto bs
	}
	eZ = aQ
bt:
	kq = m.G1
	if kq == 0 {
		goto bu
	}
	e2 = eZ
	e3 = ah
bv:
	cJ = e2
	cK = e3
	bN = v
	bO = ak
	cL = ax
	u = c
	W = bM
	X = S
	Y = aR
g:
	kz = m.G1
	if kz == 0 {
		goto bw
	}
	al = cJ
	O = cK
	aT = bN
	cO = bO
	cP = cL
bx:
	kE = m.G1
	if kE == 0 {
		goto by
	}
	bQ = al
	aV = aT
	ay = cO
	aW = cP
bz:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(g == 18) != 0 {
		goto bA
	}
	aX = d
bB:
	lg = m.G1
	if lg == 0 {
		goto bC
	}
	aY = bQ
bD:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 19) != 0 {
		goto bE
	}
bF:
	lN = m.G1
	if lN == 0 {
		A = aY
		B = O
		C = aV
		D = ay
		E = aW
		F = u
		G = W
		y = aX
		H = X
		I = Y
		goto b
	}
	az = aY
	bV = aV
	bW = ay
	bX = aW
	cZ = aX
bG:
	lO = m.G1
	fo = 0
	if base.B2i32(lO == fo)&base.B2i32(fo <= az+1073741824) != 0 {
		goto bH
	}
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 20) != 0 {
		goto bI
	}
	fA = cZ
bJ:
	A = az
	B = O
	C = bV
	D = bW
	E = bX
	F = u
	G = W
	y = fA
	H = X
	I = Y
b:
	mr = m.G1
	if mr == 0 {
		goto bK
	}
	fB = A
	fC = B
	fD = C
	fE = D
	fF = E
	fG = F
	fH = G
	fI = y
	fJ = H
	fK = I
bL:
	ms = m.G1
	if ms == 0 {
		goto bM
	}
	c5 = fB
bN:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(g == 21) != 0 {
		goto bO
	}
bP:
	mw = m.G1
	if mw == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 48
	fP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(z)))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fW = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fX = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fY = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+40))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = fQ
	x = f1
	L = fR
	b0 = fS
	P = fT
	c6 = fU
	b1 = fV
	b2 = fW
	c7 = fY
	c8 = fX
	f = fZ
	e = f0
	goto u
a:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = t
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = s
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 48
	m.StepsLeft = b
	return 0
v:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	g = f8
	goto w
x:
	c9 = m.G0
	b3 = c9 - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = x
	b4 = c9
	d = 2
	aa = b3
	goto y
z:
	a0 = 0
	gb = m.G1
	if gb == 2 {
		goto bR
	}
	ab = K
	an = 17315420
	aA = a0
	db = a0
bS:
	gk = m.G1
	if gk == 2 {
		goto bT
	}
	b5 = a0
bU:
	gs = m.G1
	if gs != 0 {
		goto bV
	}
	ao = base.B2i32(ab == 0)
bW:
	gt = m.G1
	if gt == 0 {
		goto bX
	}
	de = a0
	a2 = aA
	a3 = ao
bY:
	gv = m.G1
	if gv == 0 {
		goto bZ
	}
b0:
	gw = m.G1
	dg = 0
	if base.B2i32(gw == dg)|base.B2i32(b5 == dg) != 0 {
		goto b1
	}
b2:
	gy = m.G1
	if gy == 0 {
		goto b3
	}
b4:
	gz = m.G1
	if gz == 0 {
		goto b5
	}
	a4 = a2
	a5 = a3
d:
	gB = m.G1
	if gB == 0 {
		goto b6
	}
	b7 = an
b7:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(b5 == 1) != 0 {
		goto b8
	}
b9:
	gF = m.G1
	if gF == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gP = m.G1
	if gP == 1 {
		i = K
		j = x
		k = L
		l = P
		n = b4
		o = b1
		p = b2
		q = d
		r = f
		s = e
		t = 0
		goto a
	}
	h = do
	goto A
bR:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(a1)))
	gh = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ab = gg
	an = gh
	aA = gj
	db = gi
	goto bS
i:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = dn
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ab
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dl
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	do = 0
	goto h
bT:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	b5 = gr
	goto bU
bV:
	ao = db
	goto bW
bX:
	if ao != 0 {
		a4 = aA
		a5 = ao
		goto d
	}
	if ab&3 != 0 {
		a4 = aA
		a5 = ao
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gu&31 != 12 {
		a4 = aA
		a5 = ao
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	dd = dc & -2
	de = dd
	a2 = dc
	a3 = dd
	goto bY
bZ:
	b6 = de
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == b6 {
		goto b4
	}
	df = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if df != 0 {
		b6 = df
		goto cb
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3988(m, a3, an)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		dk = an
		dl = a2
		dm = a3
		dn = 0
		goto i
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	dh = ab + 20
	if a2&1 != 0 {
		goto cc
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = gA
cd:
	do = di
	goto h
cc:
	di = dh
	goto cd
b6:
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	b7 = gC
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3989(m, ab, b7)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gE = m.G1
	if gE == dj {
		dk = b7
		dl = a4
		dm = a5
		dn = dj
		goto i
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = dp
	a8 = base.B2i32(dp == 2)
	goto C
D:
	if a8 != 0 {
		fB = K
		fC = x
		fD = L
		fE = P
		fF = a7
		fG = h
		fH = a8
		fI = d
		fJ = f
		fK = e
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 2
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = gS & -2
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = base.B2i32(gT < dq)
	ac = dq
	goto E
F:
	if a9 != 0 {
		A = K
		B = x
		C = L
		D = P
		E = a9
		F = h
		G = ac
		y = d
		H = f
		I = e
		goto b
	}
	ba = base.B2i32(x == 0)
	goto G
H:
	if ba != 0 {
		bd = K
		aB = x
		N = P
		aC = ba
		goto c
	}
	dr = x & 3
	if dr != 0 {
		bd = K
		aB = x
		N = P
		aC = dr
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	dt = base.B2i32(ds&31 != 6)
	if ds&31 != 6 {
		bd = K
		aB = x
		N = P
		aC = dt
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	b8 = dt
	goto I
J:
	m.StepsLeft = b - 1
	Fn4436(m, K, x)
	a = m.M
	b = m.StepsLeft
	du = 1
	gX = m.G1
	if gX == du {
		i = K
		j = x
		k = L
		l = P
		n = b8
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = du
		goto a
	}
	goto K
L:
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P != 0 {
		goto ce
	}
	dv = 724
cf:
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bb = g0
	ap = gZ
	aq = dv
	ar = h + 16
	goto M
ce:
	dv = 723
	goto cf
N:
	m.StepsLeft = b - 1
	g2 = Fn6921(m, bb, ap, aq, h, ar)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		i = bb
		j = ap
		k = L
		l = aq
		n = ar
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = 2
		goto a
	}
	bc = g2
	goto O
P:
	dw = base.B2i32(bc != -1)
	if bc != -1 {
		cJ = dw
		cK = ap
		bN = L
		bO = aq
		cL = ar
		u = h
		W = ac
		X = f
		Y = e
		goto g
	}
	A = dw
	B = ap
	C = L
	D = aq
	E = ar
	F = h
	G = ac
	y = d
	H = f
	I = e
	goto b
Q:
	be = bd
	goto R
S:
	b9 = 0
	g7 = m.G1
	if g7 == 2 {
		goto cg
	}
	bf = be
	dy = b9
ch:
	he = m.G1
	if he == 2 {
		goto ci
	}
	dz = b9
cj:
	hl = m.G1
	if hl == 0 {
		goto ck
	}
	ai = dy
	dB = b9
cl:
	hm = m.G1
	if hm == 0 {
		goto cm
	}
cn:
	ho = m.G1
	dC = 0
	if base.B2i32(ho == dC)|base.B2i32(dz == dC) != 0 {
		goto co
	}
	ca = ai
cp:
	hr = m.G1
	if hr == 0 {
		goto cq
	}
cr:
	dD = ca
cs:
	hs = m.G1
	if hs == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hC = m.G1
	if hC == 1 {
		i = be
		j = aB
		k = L
		l = N
		n = aC
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = 3
		goto a
	}
	dG = dF
	goto T
cg:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(dx)))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bf = hc
	dy = hd
	goto ch
cu:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = 0
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = ai
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 8
	dF = 0
	goto j
ci:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dz = hk
	goto cj
ck:
	dA = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = dA
	dB = base.B2i32(dA == 0)
	goto cl
cm:
	if dB != 0 {
		goto k
	}
	if ai&3 != 0 {
		goto k
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hn&31 == 5 {
		dD = ai
		goto cs
	}
k:
	goto cn
co:
	m.StepsLeft = b - 1
	hp = Fn6063(m, ai, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto cu
	}
	ca = hp
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca
	goto cr
ct:
	dF = dD
	goto j
U:
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = dH
	w = dJ
	aD = base.B2i32(dI <= hE-hF)
	T = dI
	goto V
W:
	if aD != 0 {
		R = Q
		v = L
		cc = aD
		c = h
		goto am
	}
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	dK = 127
	dL = int32(uint32(hH)>>22) & dK
	bg = base.B2i32(dL != dK)
	bh = dL
	goto X
Y:
	dM = hI
	goto Z
aa:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 4) != 0 {
		goto cv
	}
	dN = bh
cw:
	ad = dN
	goto ab
cv:
	m.StepsLeft = b - 1
	hK = Fn3537(m, w)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		i = Q
		j = w
		k = bg
		l = N
		n = aD
		o = bh
		p = T
		q = d
		r = f
		s = e
		t = 4
		goto a
	}
	dN = hK
	goto cw
ac:
	hN = *(*int32)(unsafe.Add(a, uint32(Q)))
	dO = 127
	dP = int32(uint32(hN)>>22) & dO
	bi = base.B2i32(dP != dO)
	bj = dP
	goto ad
ae:
	dQ = hO
	goto af
ag:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(g == 5) != 0 {
		goto cx
	}
	dR = bj
cy:
	aj = dR
	goto ah
cx:
	m.StepsLeft = b - 1
	hQ = Fn3537(m, Q)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		i = Q
		j = w
		k = bi
		l = N
		n = bj
		o = ad
		p = T
		q = d
		r = f
		s = e
		t = 5
		goto a
	}
	dR = hQ
	goto cy
ai:
	dS = base.B2i32(aj == ad)
	if aj == ad {
		A = Q
		B = w
		C = dS
		D = N
		E = aj
		F = ad
		G = T
		y = d
		H = f
		I = e
		goto b
	}
	bk = dS
	goto aj
ak:
	m.StepsLeft = b - 1
	hU = Fn3571(m, w, Q)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		i = Q
		j = w
		k = bk
		l = N
		n = aj
		o = ad
		p = T
		q = d
		r = f
		s = e
		t = 6
		goto a
	}
	cb = hU
	goto al
an:
	bl = N
	goto ao
ap:
	if bl != 0 {
		bA = R
		bB = w
		cq = bl
		cr = cc
		cs = T
		goto a0
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(w)))
	dT = 127
	dU = int32(uint32(hZ)>>22) & dT
	bm = base.B2i32(dU != dT)
	bn = dU
	goto aq
ar:
	dV = h0
	goto as
at:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 7) != 0 {
		goto cz
	}
	dW = bn
cA:
	aE = dW
	goto au
cz:
	m.StepsLeft = b - 1
	h2 = Fn3537(m, w)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		i = R
		j = w
		k = v
		l = bm
		n = bn
		o = c
		p = T
		q = d
		r = f
		s = e
		t = 7
		goto a
	}
	dW = h2
	goto cA
av:
	h5 = *(*int32)(unsafe.Add(a, uint32(R)))
	dX = 127
	dY = int32(uint32(h5)>>22) & dX
	bo = dY
	aF = base.B2i32(dY != dX)
	goto aw
ax:
	dZ = h6
	goto ay
az:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 8) != 0 {
		goto cB
	}
	d0 = bo
cC:
	cd = d0
	goto aA
cB:
	m.StepsLeft = b - 1
	h8 = Fn3537(m, R)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		i = R
		j = w
		k = v
		l = bo
		n = aE
		o = c
		p = aF
		q = d
		r = f
		s = e
		t = 8
		goto a
	}
	d0 = h8
	goto cC
aB:
	bp = cd
	goto aC
aD:
	d1 = ia
	goto aE
aF:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 9) != 0 {
		goto cD
	}
	d2 = R
cE:
	d3 = d2
	goto aG
cD:
	m.StepsLeft = b - 1
	id = Fn3571(m, w, R)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		i = R
		j = w
		k = v
		l = bp
		n = aE
		o = c
		p = aF
		q = d
		r = f
		s = e
		t = 9
		goto a
	}
	d2 = id
	goto cE
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = ce + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if d6&8192 != 0 {
		goto cF
	}
	d7 = d4
cG:
	U = d7
	as = ce
	at = d5
	bq = d6
	br = base.B2i32(d5 == 0)
	goto aI
cF:
	ih = *(*int32)(unsafe.Add(a, uint32(d4)))
	d7 = ih
	goto cG
aJ:
	if br != 0 {
		cj = U
		aI = as
		ck = at
		cl = bq
		aJ = br
		goto e
	}
	d8 = 127
	d9 = int32(uint32(bq)>>22) & d8
	bs = d9
	bt = base.B2i32(d9 != d8)
	goto aK
aL:
	ea = ij
	goto aM
aN:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 10) != 0 {
		goto cH
	}
	eb = bs
cI:
	in = m.G1
	if in != 0 {
		goto cJ
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = io
cK:
	ae = ec
	bu = eb
	goto aO
cH:
	m.StepsLeft = b - 1
	il = Fn3537(m, as)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		i = U
		j = as
		k = v
		l = at
		n = bs
		o = c
		p = bt
		q = d
		r = f
		s = e
		t = 10
		goto a
	}
	eb = il
	goto cI
cJ:
	ec = as
	goto cK
aP:
	cf = *(*int32)(unsafe.Add(a, _consts[29]))
	iq = base.B2i32(cf == bu)
	if cf == bu {
		cj = U
		aI = ae
		ck = at
		cl = iq
		aJ = cf
		goto e
	}
	ed = ae + 16
	ir = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if is&32 != 0 {
		goto cL
	}
	ee = ed
cM:
	bv = ee
	af = U + at
	au = ir
	goto aQ
cL:
	it = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = it
	goto cM
aR:
	ef = 0
	iv = m.G1
	if iv == 2 {
		goto cN
	}
	bw = ae
	eh = ef
cO:
	iC = m.G1
	if iC != 0 {
		goto cP
	}
	cg = 0
cQ:
	iD = m.G1
	iE = m.G1
	if iE == 2 {
		goto cR
	}
	ei = ef
cS:
	if base.B2i32(iD == 0)|base.B2i32(ei == 0) != 0 {
		goto cT
	}
	ch = bw
cU:
	iN = m.G1
	if iN == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iZ = m.G1
	if iZ == 1 {
		i = U
		j = ae
		k = v
		l = bv
		n = af
		o = c
		p = au
		q = d
		r = f
		s = e
		t = 11
		goto a
	}
	aG = el
	goto aS
cW:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bw
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = cg
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	el = 0
	goto l
cN:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(eg)))
	iB = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	bw = iA
	eh = iB
	goto cO
cP:
	cg = eh
	goto cQ
cR:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	ei = iK
	goto cS
cT:
	m.StepsLeft = b - 1
	iL = Fn3537(m, bw)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto cW
	}
	ch = iL
	goto cU
cV:
	if ch < 0 {
		ci = cg
		goto m
	}
	ej = ch & 16777215
	iO = *(*int32)(unsafe.Add(a, _consts[30]))
	if iO <= ej {
		ci = 0
		goto m
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ej<<4)+uint32(_consts[31])))
	ci = iP
m:
	el = ci
	goto l
aT:
	aH = bv
	goto aU
aV:
	m.StepsLeft = b - 1
	i2 = Fn7078(m, aG, U, af, aH)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		i = U
		j = aG
		k = v
		l = aH
		n = af
		o = c
		p = au
		q = d
		r = f
		s = e
		t = 12
		goto a
	}
	bx = i2
	goto aW
aX:
	em = base.B2i32(bx != af)
	if bx != af {
		A = em
		B = aG
		C = v
		D = aH
		E = af
		F = c
		G = au
		y = d
		H = f
		I = e
		goto b
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = em
	eo = i5
	goto aY
aZ:
	ep = aI + 16
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if i7&32 != 0 {
		goto cX
	}
	eq = ep
cY:
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	by = cm + 16
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+1)))
	es = base.B2i32(er&32 == 0)
	if er&32 == 0 {
		goto cZ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	et = ja
c0:
	av = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if av != 0 {
		goto c1
	}
c2:
	bz = 0
c3:
	if bz != 0 {
		A = bz
		B = av
		C = v
		D = es
		E = by
		F = c
		G = aJ
		y = d
		H = f
		I = e
		goto b
	}
	aK = 0
	ex = c + 16
	m.StepsLeft = b - 1
	Fn7100(m, ex)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jd = Fn7101(m, ex, 1)
	a = m.M
	b = m.StepsLeft
	if jd == aK {
		goto c4
	}
c5:
	cJ = bz
	cK = av
	bN = v
	bO = es
	cL = by
	u = c
	W = aJ
	X = f
	Y = e
	goto g
cX:
	i8 = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = i8
	goto cY
cZ:
	et = by
	goto c0
c1:
	cn = i9 + eq
	co = et
	eu = av
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	ev = jb - jc
	if ev != 0 {
		bz = ev
		goto c3
	}
	cp = 1
	ew = eu - cp
	if ew != 0 {
		cn = cn + cp
		co = co + cp
		eu = ew
		goto c6
	}
	goto c2
c4:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if je == 1 {
		goto c7
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ji))) = aK
	ey = aK + av
c8:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ey
	goto c5
c7:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg + aK
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ey = jh + (aK + av)
	goto c8
a1:
	m.StepsLeft = b - 1
	jl = Fn3571(m, bB, bA)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		i = bA
		j = bB
		k = v
		l = cq
		n = cr
		o = c
		p = cs
		q = d
		r = f
		s = e
		t = 13
		goto a
	}
	S = jl
	goto a2
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = ct + 16
	eA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if eA&8192 != 0 {
		goto c9
	}
	cu = ez
da:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = cu
	V = eB + cu
	bC = base.B2i32(eB == 0)
	aL = ct
	bD = eA
	goto a4
c9:
	jo = *(*int32)(unsafe.Add(a, uint32(ez)))
	cu = jo
	goto da
a5:
	if bC != 0 {
		cz = ag
		cA = bC
		cB = aL
		cC = bD
		goto f
	}
	eC = 127
	eD = int32(uint32(bD)>>22) & eC
	bE = eD
	aM = base.B2i32(eD != eC)
	goto a6
a7:
	eE = jq
	goto a8
a9:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(g == 14) != 0 {
		goto db
	}
	eF = bE
dc:
	bF = eF
	goto ba
db:
	m.StepsLeft = b - 1
	js = Fn3537(m, aL)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		i = ag
		j = V
		k = v
		l = bE
		n = aL
		o = c
		p = aM
		q = d
		r = S
		s = e
		t = 14
		goto a
	}
	eF = js
	goto dc
bb:
	cv = *(*int32)(unsafe.Add(a, _consts[29]))
	jv = base.B2i32(cv == bF)
	if cv == bF {
		cz = ag
		cA = jv
		cB = cv
		cC = aM
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = bG + 16
	jw = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if jx&32 != 0 {
		goto dd
	}
	eH = eG
de:
	bH = eH
	bI = bG
	aw = jw
	goto bc
dd:
	jy = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = jy
	goto de
bd:
	eI = 0
	jA = m.G1
	if jA == 2 {
		goto df
	}
	bJ = bI
	eK = eI
dg:
	jH = m.G1
	if jH != 0 {
		goto dh
	}
	cw = 0
di:
	jI = m.G1
	jJ = m.G1
	if jJ == 2 {
		goto dj
	}
	eL = eI
dk:
	if base.B2i32(jI == 0)|base.B2i32(eL == 0) != 0 {
		goto dl
	}
	cx = bJ
dm:
	jS = m.G1
	if jS == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j4 = m.G1
	if j4 == 1 {
		i = ag
		j = V
		k = v
		l = bH
		n = bI
		o = c
		p = aw
		q = d
		r = S
		s = e
		t = 15
		goto a
	}
	aN = eO
	goto be
do:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = cw
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 8
	eO = 0
	goto n
df:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 8
	jE = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jG = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	bJ = jF
	eK = jG
	goto dg
dh:
	cw = eK
	goto di
dj:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	eL = jP
	goto dk
dl:
	m.StepsLeft = b - 1
	jQ = Fn3537(m, bJ)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto do
	}
	cx = jQ
	goto dm
dn:
	if cx < 0 {
		cy = cw
		goto o
	}
	eM = cx & 16777215
	jT = *(*int32)(unsafe.Add(a, _consts[30]))
	if jT <= eM {
		cy = 0
		goto o
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eM<<4)+uint32(_consts[31])))
	cy = jU
o:
	eO = cy
	goto n
bf:
	aO = bH
	goto bg
bh:
	m.StepsLeft = b - 1
	j7 = Fn7078(m, aN, ag, V, aO)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		i = ag
		j = V
		k = v
		l = aO
		n = aN
		o = c
		p = aw
		q = d
		r = S
		s = e
		t = 16
		goto a
	}
	bK = j7
	goto bi
bj:
	eP = base.B2i32(bK != V)
	if bK != V {
		A = eP
		B = V
		C = v
		D = aO
		E = aN
		F = c
		G = aw
		y = d
		H = S
		I = e
		goto b
	}
	eQ = eP
	goto bk
bl:
	eR = cA
	goto bm
bo:
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cF = cE + 16
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+1)))
	if kc&32 != 0 {
		goto dp
	}
	eV = cF
dq:
	ke = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aP = Fn6906(m, eV, ke, ah, kg-(kh+ak), S)
	a = m.M
	b = m.StepsLeft
	ki = base.B2i32(aP == -1)
	if aP == -1 {
		A = ki
		B = ah
		C = v
		D = ak
		E = cF
		F = c
		G = cD
		y = d
		H = S
		I = aP
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = cG + 16
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	if kj&32 != 0 {
		goto dr
	}
	eW = cH
ds:
	kl = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aQ = ah + aP
	bL = eW + kl
	bM = cH
	aR = aP
	goto bp
dp:
	kd = *(*int32)(unsafe.Add(a, uint32(cF)))
	eV = kd
	goto dq
dr:
	kk = *(*int32)(unsafe.Add(a, uint32(cH)))
	eW = kk
	goto ds
bq:
	m.StepsLeft = b - 1
	kn = Fn7073(m, S, ah, aQ, bL)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		i = aQ
		j = ah
		k = v
		l = ak
		n = bL
		o = c
		p = bM
		q = d
		r = S
		s = aR
		t = 17
		goto a
	}
	ax = kn
	goto br
bs:
	eX = base.B2i32(aQ == ax)
	if eX != 0 {
		eZ = eX
		goto bt
	}
	eY = ak - ah
	eS = eY
	ah = ax
	ak = ax + eY
	eT = ax
	cD = bM
	eU = aR
	goto bn
bu:
	aS = ak + aR
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	e0 = c + 16
	m.StepsLeft = b - 1
	Fn7100(m, e0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ks = Fn7101(m, e0, 1)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto dt
	}
du:
	e2 = aS
	e3 = cI
	goto bv
dt:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if kt == 1 {
		goto dv
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(kx))) = aS
	e1 = aS + cI
dw:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ky))) = e1
	goto du
dv:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv + aS
	kw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = kw + (aS + cI)
	goto dw
bw:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bP
	kA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = kA | 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+36)))
	if bN == 0 {
		goto dx
	}
	if e4&1 != 0 {
		goto dy
	}
	cM = bP
dz:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	kC = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cM + kC
	e6 = cM
	cN = e5
dA:
	e7 = 0
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if e4&1 != 0 {
		goto dB
	}
	e8 = e7
dC:
	al = kD - e8
	O = bP
	aT = base.B2i32(b0 == e7)
	cO = e6
	cP = cN
	goto bx
dx:
	kB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	e6 = bO
	cN = kB
	goto dA
dy:
	cM = 0
	goto dz
dB:
	e8 = bP
	goto dC
by:
	if aT != 0 {
		az = al
		bV = aT
		bW = cO
		bX = cP
		cZ = d
		goto bG
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if cQ < O {
		A = al
		B = O
		C = aT
		D = cQ
		E = aU
		F = u
		G = W
		y = d
		H = X
		I = Y
		goto b
	}
	cR = cQ - O
	kF = base.B2i32(al < cR)
	if al < cR {
		goto dD
	}
	e9 = cR
dE:
	fa = aU + 16
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if kG&32 != 0 {
		goto dF
	}
	fb = fa
dG:
	bQ = fb + O
	aV = kF
	ay = e9
	aW = aU
	goto bz
dD:
	e9 = al
	goto dE
dF:
	kH = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kH
	goto dG
bA:
	cS = 0
	kJ = m.G1
	if kJ == 2 {
		goto dH
	}
	bS = bQ
	cT = ay
	fc = cS
	fd = cS
dI:
	kS = m.G1
	if kS == 2 {
		goto dJ
	}
	fe = cS
dK:
	kZ = m.G1
	if kZ == 0 {
		goto dL
	}
	cU = fc
	cV = fd
dM:
	k2 = m.G1
	ff = 0
	if base.B2i32(k2 == ff)|base.B2i32(fe == ff) != 0 {
		goto dN
	}
	fg = bS
dO:
	k5 = m.G1
	if k5 == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lf = m.G1
	if lf == 1 {
		i = bQ
		j = O
		k = aV
		l = ay
		n = aW
		o = u
		p = W
		q = d
		r = X
		s = Y
		t = 18
		goto a
	}
	aX = fh
	goto bB
dH:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 16
	kN = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(bR)))
	kP = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = kO
	cT = kP
	fc = kR
	fd = kQ
	goto dI
dQ:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = cU
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	fh = 0
	goto p
dJ:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	fe = kY
	goto dK
dL:
	k0 = *(*int32)(unsafe.Add(a, _consts[32]))
	k1 = *(*int32)(unsafe.Add(a, _consts[33]))
	cU = k1
	cV = k0
	goto dM
dN:
	m.StepsLeft = b - 1
	k3 = Fn7496(m, cU, bS, cT, cV)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dQ
	}
	fg = k3
	goto dO
dP:
	fh = fg
	goto p
bC:
	lh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aY = lh
	goto bD
bE:
	lj = m.G1
	if lj == 2 {
		goto dR
	}
	cW = aX
	bU = aY
dS:
	lq = m.G1
	if lq == 2 {
		goto dT
	}
	cX = 0
dU:
	lx = m.G1
	fj = 0
	if base.B2i32(lx == fj)|base.B2i32(cX == fj) != 0 {
		goto dV
	}
	cY = bU
dW:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(cX == 1) != 0 {
		goto dX
	}
q:
	lM = m.G1
	if lM == 1 {
		i = aY
		j = O
		k = aV
		l = ay
		n = aW
		o = u
		p = W
		q = aX
		r = X
		s = Y
		t = 19
		goto a
	}
	goto bF
dR:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 8
	ln = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(fi)))
	lp = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	cW = lo
	bU = lp
	goto dS
r:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = fm
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = cW
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = fl
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 8
	goto q
dT:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	cX = lw
	goto dU
dV:
	m.StepsLeft = b - 1
	ly = Fn3537(m, bU)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		fl = bU
		fm = 0
		goto r
	}
	cY = ly
	goto dW
dX:
	m.StepsLeft = b - 1
	lB = Fn3566(m, cW, cY)
	a = m.M
	b = m.StepsLeft
	fk = 1
	lC = m.G1
	if lC == fk {
		fl = cY
		fm = fk
		goto r
	}
	goto q
bH:
	fp = 1
	fq = az << (uint(fp) % 32)
	A = fq
	B = O
	C = bV
	D = bW
	E = bX
	F = u
	G = W
	y = fq | fp
	H = X
	I = Y
	goto b
bI:
	c0 = 0
	lQ = m.G1
	if lQ == 2 {
		goto dY
	}
	aZ = az
	fr = c0
	fs = c0
dZ:
	lY = m.G1
	if lY == 2 {
		goto d0
	}
	ft = c0
d1:
	ma = m.G1
	if ma == 0 {
		goto d2
	}
	bY = fr
	bZ = fs
d3:
	mc = m.G1
	fv = 0
	if base.B2i32(mc == fv)|base.B2i32(ft == fv) != 0 {
		goto d4
	}
	am = bY
d5:
	mf = m.G1
	if mf == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mq = m.G1
	if mq == 1 {
		i = az
		j = O
		k = bV
		l = bW
		n = bX
		o = u
		p = W
		q = cZ
		r = X
		s = Y
		t = 20
		goto a
	}
	fA = fz
	goto bJ
dY:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 12
	lU = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	lW = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	aZ = lV
	fr = lW
	fs = lX
	goto dZ
d7:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = 0
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = bZ
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 12
	fz = 0
	goto s
d0:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ft = l9
	goto d1
d2:
	fu = aZ >> 31
	mb = *(*int32)(unsafe.Add(a, _consts[34]))
	bY = mb
	bZ = fu ^ aZ - fu
	goto d3
d4:
	c2 = 1
	m.StepsLeft = b - 1
	md = Fn3221(m, bY, c2, c2)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == c2 {
		goto d7
	}
	am = md
	goto d5
d6:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c3&16384 != 0 {
		goto d8
	}
	mg = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = bZ
	fx = c3
	fy = 1
d9:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = fy
	if aZ < 0 {
		goto ea
	}
eb:
	fz = am
	goto s
d8:
	fw = c3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(am))) = fw
	fx = fw
	fy = bZ
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(am))) = fx & -8193
	goto eb
bK:
	m.G0 = aa + 16
	m.StepsLeft = b
	return y
bM:
	mt = *(*int32)(unsafe.Add(a, _consts[24]))
	c5 = mt
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn3962(m, c5, 16797711, 0)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		i = c5
		j = fC
		k = fD
		l = fE
		n = fF
		o = fG
		p = fH
		q = fI
		r = fJ
		s = fK
		t = 21
		goto a
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fh, fi, fj, fk, fl, I, fm, fn, fo, fp, fq, fr, fs, g, A int32
	var d, at, dc, dd, au, ft, fu, fv, fw, fx, fy, fz, f, fA, fB, de int32
	var aO, c, fC, df, dg, fD, dh, di, b0, aP, v, fE, aQ, b1, b2, fF int32
	var dj, fG, fH, dk, fI, dl, fJ, X, dm, fK, fL, fM, fN, b3, dn, aR int32
	var N, ah, b4, fO, b5, fP, fQ, fR, fS, fT, do, fU, fV, aS, dp, fW int32
	var fX, fY, fZ, f0, f1, f2, dq, f3, dr, Y, ds, f4, f5, f6, dt, f7 int32
	var f8, b6, f9, du, ga, gb, gc, gd, ge, gf, gg, dv, gh, gi, gj, dw int32
	var dx, gk, dy, gl, dz, gm, av, b7, gn, aT, gp, gq, gr, gs, gt, b8 int32
	var gu, gv, gw, aw, dA, dB, gx, gy, gz, gA, gB, gC, gD, ax, gE, gF int32
	var dC, dD, Z, dE, ay, gG, gH, gI, dF, gJ, gK, b9, gL, aU, gM, az int32
	var gN, gO, dG, gP, aV, gQ, dH, gR, aW, gS, gT, gU, ca, gV, cb, gW int32
	var gX, gY, aX, aY, aZ, gZ, g0, g1, g2, g3, g4, cc, g5, g6, g7, dI int32
	var g8, cd, g9, aA, aB, aC, aD, aE, ha, hb, hc, ce, a0, a1, a2, a3 int32
	var hd, he, hf, hg, hh, hi, hj, hk, a4, hl, hm, hn, ho, hp, hq, hr int32
	var cf, hs, dJ, ht, hu, a5, hv, hw, dK, hx, dL, hy, dM, dN, hz, hA int32
	var hB, hC, hD, dO, hE, hF, hG, hH, hI, dP, hJ, a6, hK, hL, hM, dQ int32
	var a7, a8, cg, a9, hN, ba, hO, ch, hP, hQ, hR, hS, hT, dR, hU, hV int32
	var bb, dS, hW, hX, hY, hZ, h0, h1, h2, dT, h3, dU, aa, dV, h4, h5 int32
	var h6, dW, h7, h8, ci, h9, dX, ia, ib, ic, id, ie, ig, ih, dY, ii int32
	var ij, ik, dZ, il, cj, im, aF, bc, bd, be, bf, in, d0, io, ip, bg int32
	var ai, h, u, ab, iq, ir, bh, is, it, d1, ac, iu, ck, iv, iw, ix int32
	var iy, iz, cl, iA, iB, d2, d3, iC, iD, iE, iF, iG, iH, iI, cm, iJ int32
	var iK, aG, bi, iL, d4, iM, d5, iN, iO, cn, iP, d6, d7, iQ, iR, d8 int32
	var iS, d9, ea, iT, eb, ec, iU, iV, iW, iX, iY, iZ, co, i0, i1, i2 int32
	var ed, i3, w, i4, ee, ef, i5, i6, cp, cq, i7, i8, O, ad, i9, ja int32
	var jb, jc, jd, je, B, jf, jg, jh, ji, jj, jk, jl, jm, jn, eg, eh int32
	var e, aH, ei, bj, ej, aj, bk, jo, jp, jq, jr, js, jt, ju, J, jv int32
	var ek, el, em, ae, jw, jx, en, af, eo, cr, jy, cs, ep, aI, eq, bl int32
	var ct, cu, er, jz, es, aJ, bm, cv, et, jA, cw, ak, K, al, aK, cx int32
	var cy, cz, cA, cB, bn, cC, cD, aL, x, i, jB, eu, jC, jD, y, jE int32
	var bo, jF, ev, jG, ew, jH, am, jI, jJ, bp, jK, jL, bq, jM, jN, jO int32
	var cE, jP, jQ, jR, jS, jT, ex, ey, ez, jU, jV, P, jW, jX, jY, jZ int32
	var j0, j1, an, j2, j3, j4, eA, j5, j6, eB, br, j7, j8, j9, bs, ka int32
	var eC, kb, eD, cF, eE, ao, cG, eF, cH, cI, cJ, eG, eH, kc, kd, eI int32
	var bt, cK, eJ, ke, kf, eK, cL, cM, cN, cO, eL, kg, kh, cP, ki, kj int32
	var kk, eM, bu, bv, eN, G, ag, ap, aq, ar, kl, km, bw, kn, ko, bx int32
	var kp, kq, kr, cQ, ks, kt, ku, kv, kw, eO, eP, eQ, eR, kx, ky, cR int32
	var kz, kA, kB, cS, kC, aM, eS, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var kD, Q, R, S, T, U, V, W, kE, kF, kG, kH, kI, kJ, C, kK int32
	var kL, kM, eT, cT, cU, cV, cW, eU, cX, cY, eV, kN, bH, eW, bI, as int32
	var cZ, c0, bJ, c1, kO, kP, kQ, bK, kR, kS, kT, c2, bL, bM, bN, bO int32
	var bP, bQ, bR, kU, kV, kW, kX, kY, kZ, k0, k1, bS, k2, k3, k4, k5 int32
	var k6, k7, k8, c3, k9, eX, la, lb, bT, lc, ld, eY, le, eZ, lf, e0 int32
	var e1, lg, lh, li, lj, lk, e2, ll, lm, ln, lo, lp, e3, lq, bU, lr int32
	var ls, lt, e4, e5, e6, e7, e8, e9, bV, fa, lu, lv, c4, lw, lx, ly int32
	var j, k, l, n, o, p, q, r, lz, lA, lB, lC, lD, lE, L, lF int32
	var lG, lH int32
	var fb, lI, lJ, D, E, fc, H, F, lK, c5, fd, lL, lM, c6, aN, fe int64
	var ff, bW, bX, c7, c8, c9, da, bY, bZ, db, fg, s, t int64
	_, _, _, _ = jQ, jS, kt, kv
	z = 0
	fb = 0
	fh = m.G1
	if fh == 2 {
		goto F
	}
	g = l0
	A = l1
	d = l2
	at = z
	dc = z
	dd = z
	au = z
	D = fb
	E = fb
G:
	ft = m.G1
	if ft == 2 {
		goto H
	}
	f = z
I:
	fA = m.G1
	if fA == 0 {
		goto J
	}
	aO = dc
	c = dd
K:
	fC = m.G1
	if fC == 0 {
		goto L
	}
	b0 = at
	aP = aO
	v = au
M:
	fE = m.G1
	if fE == 0 {
		goto N
	}
	b2 = b0
O:
	fF = m.G1
	dj = 0
	if base.B2i32(fF == dj)|base.B2i32(f == dj) != 0 {
		goto P
	}
Q:
	fH = m.G1
	if fH == 0 {
		goto R
	}
	dk = b2
S:
	fI = m.G1
	if fI == 0 {
		goto T
	}
	aR = g
	N = A
	ah = dk
	b4 = aP
U:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
	dy = aR
W:
	gl = m.G1
	if gl == 0 {
		goto X
	}
	av = dy
	b7 = b4
Y:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
	cd = b7
aa:
	g9 = m.G1
	if g9 == 0 {
		bg = av
		ai = N
		h = ah
		u = cd
		ab = v
		goto f
	}
	aA = av
	aB = N
	aC = ah
	aD = cd
	aE = v
g:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	hc = m.G1
	if hc == 0 {
		goto ad
	}
	ce = aA
	a0 = aB
	a1 = aC
	a2 = aD
	a3 = aE
ae:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	a6 = ce
ag:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
ai:
	hM = m.G1
	if hM == 0 {
		goto aj
	}
	dQ = a6
	a7 = a0
	a8 = a1
	cg = a2
	a9 = a3
ak:
	hN = m.G1
	if hN == 0 {
		goto al
	}
	ba = dQ
am:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
	cj = ba
ao:
	im = m.G1
	if im == 0 {
		goto ap
	}
	aF = cj
	bc = a7
	bd = a8
	be = cg
	bf = a9
l:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(f == 7) != 0 {
		goto aq
	}
ar:
	ip = m.G1
	if ip == 0 {
		goto as
	}
	bg = aF
	ai = bc
	h = bd
	u = be
	ab = bf
f:
	iq = m.G1
	if iq == 0 {
		goto at
	}
	bh = bg
au:
	is = m.G1
	if is == 0 {
		goto av
	}
	ac = bh
	H = D
	F = E
aw:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(f == 8) != 0 {
		goto ax
	}
	w = ai
ay:
	i4 = m.G1
	if i4 == 0 {
		goto az
	}
	O = ac
	ad = ab
aA:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
	bH = O
	eW = w
	bI = d
	as = h
	cZ = u
	c0 = f
	bJ = c
	c1 = ad
	c9 = H
	da = F
aC:
	kO = m.G1
	if kO == 0 {
		goto aD
	}
	bK = eW
aE:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(c0 == 10) != 0 {
		goto aF
	}
aG:
	kT = m.G1
	if kT == 0 {
		goto aH
	}
	c2 = bH
	bL = bK
	bM = bI
	bN = as
	bO = cZ
	bP = c0
	bQ = bJ
	bR = c1
	bY = c9
	bZ = da
aI:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(bP == 11) != 0 {
		goto aJ
	}
	bU = c2
aK:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(bP == 12) != 0 {
		goto aL
	}
aM:
	lt = m.G1
	if lt == 0 {
		goto aN
	}
	e4 = bU
	e5 = bL
	e6 = bM
	e7 = bN
	e8 = bO
	e9 = bP
	bV = bQ
	fa = bR
	db = bY
	fg = bZ
aO:
	lu = m.G1
	if lu == 0 {
		goto aP
	}
	c4 = e4
aQ:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(e9 == 13) != 0 {
		goto aR
	}
aS:
	ly = m.G1
	if ly == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 44
	fl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(I)))
	fn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lI = *(*int64)(unsafe.Add(a, uint32(I)+28))
	lJ = *(*int64)(unsafe.Add(a, uint32(I)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g = fm
	A = fs
	d = fn
	at = fo
	dc = fp
	dd = fq
	au = fr
	D = lI
	E = lJ
	goto G
a:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = r
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(L)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = t
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 44
	m.StepsLeft = b
	return 0
H:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	f = fz
	goto I
J:
	fB = m.G0
	de = fB - 16
	m.G0 = de
	aO = base.B2i32(d == 0)
	c = de
	goto K
L:
	if aO != 0 {
		aA = g
		aB = A
		aC = at
		aD = aO
		aE = au
		goto g
	}
	df = d & 3
	if df != 0 {
		aA = g
		aB = A
		aC = at
		aD = df
		aE = au
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	fD = base.B2i32(dg&31 != 12)
	if dg&31 != 12 {
		aA = g
		aB = A
		aC = at
		aD = fD
		aE = au
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	di = dh & -2
	b0 = di
	aP = di
	v = dh
	goto M
N:
	aQ = b0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 17923252 {
		dk = aQ
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	if b1 != 0 {
		aQ = b1
		goto aU
	}
	b2 = b1
	goto O
P:
	m.StepsLeft = b - 1
	Fn3988(m, aP, 17923252)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		j = g
		k = A
		l = d
		n = b2
		o = aP
		p = c
		q = v
		s = D
		t = E
		r = 0
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dl = d + 20
	if v&1 == 0 {
		goto aV
	}
	X = dl
aW:
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	fK = base.B2i32(dm == 0)
	if dm == 0 {
		ce = g
		a0 = A
		a1 = X
		a2 = fK
		a3 = v
		goto ae
	}
	fL = base.B2i32(g <= 0)
	if g <= 0 {
		aF = g
		bc = A
		bd = X
		be = fL
		bf = v
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fM
	fN = base.B2i32(g == 1)
	if g == 1 {
		dQ = g
		a7 = A
		a8 = X
		cg = fN
		a9 = v
		goto ak
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b3
	dn = base.B2i32(g != 2)
	if g != 2 {
		aF = g
		bc = b3
		bd = X
		be = dn
		bf = v
		goto l
	}
	aR = c + 12
	N = b3
	ah = X
	b4 = dn
	goto U
aV:
	fJ = *(*int32)(unsafe.Add(a, uint32(dl)))
	X = fJ
	goto aW
V:
	b5 = 0
	fP = m.G1
	if fP == 2 {
		goto aX
	}
	aS = aR
	dp = b5
aY:
	fW = m.G1
	if fW == 2 {
		goto aZ
	}
	dq = b5
a0:
	f3 = m.G1
	if f3 == 0 {
		goto a1
	}
	Y = dp
	ds = b5
a2:
	f4 = m.G1
	if f4 == 0 {
		goto a3
	}
a4:
	f6 = m.G1
	dt = 0
	if base.B2i32(f6 == dt)|base.B2i32(dq == dt) != 0 {
		goto a5
	}
	b6 = Y
a6:
	f9 = m.G1
	if f9 == 0 {
		goto a7
	}
a8:
	du = b6
a9:
	ga = m.G1
	if ga == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dx = 1
	gk = m.G1
	if gk == dx {
		j = aR
		k = N
		l = d
		n = ah
		o = b4
		p = c
		q = v
		s = D
		t = E
		r = dx
		goto a
	}
	dy = dw
	goto W
aX:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(do)))
	fV = *(*int32)(unsafe.Add(a, uint32(do)+4))
	aS = fU
	dp = fV
	goto aY
bb:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aS
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = Y
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	dw = 0
	goto m
aZ:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	dq = f2
	goto a0
a1:
	dr = *(*int32)(unsafe.Add(a, uint32(aS)))
	Y = dr
	ds = base.B2i32(dr == 0)
	goto a2
a3:
	if ds != 0 {
		goto n
	}
	if Y&3 != 0 {
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if f5&31 == 5 {
		du = Y
		goto a9
	}
n:
	goto a4
a5:
	m.StepsLeft = b - 1
	f7 = Fn6063(m, Y, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bb
	}
	b6 = f7
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6
	goto a8
ba:
	dw = du
	goto m
X:
	dz = 0
	gm = base.B2i32(N == 2)
	if N == 2 {
		bg = gm
		ai = N
		h = ah
		u = dz
		ab = v
		goto f
	}
	av = c + 8
	b7 = dz
	goto Y
Z:
	aT = 0
	gp = m.G1
	if gp == 2 {
		goto bc
	}
	aw = av
	dA = aT
	dB = aT
bd:
	gx = m.G1
	if gx == 2 {
		goto be
	}
	ax = aT
bf:
	gE = m.G1
	if gE == 0 {
		goto bg
	}
	Z = dA
	dE = aT
	ay = dB
bh:
	gG = m.G1
	if gG == 0 {
		goto bi
	}
bj:
	gI = m.G1
	dF = 0
	if base.B2i32(gI == dF)|base.B2i32(ax == dF) != 0 {
		goto bk
	}
	b9 = Z
bl:
	gL = m.G1
	if gL == 0 {
		goto bm
	}
bn:
	aU = b9
bo:
	gM = m.G1
	if gM != 0 {
		goto bp
	}
	az = ay + 12
bq:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(ax == 1) != 0 {
		goto br
	}
	aV = aU
bs:
	gQ = m.G1
	if gQ == 0 {
		goto bt
	}
	aW = aV
bu:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(ax == 2) != 0 {
		goto bv
	}
bw:
	gU = m.G1
	if gU == 0 {
		goto bx
	}
	ca = aW
by:
	gV = m.G1
	if gV == 0 {
		goto bz
	}
	cb = ca
bA:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(ax == 3) != 0 {
		goto bB
	}
bC:
	gY = m.G1
	if gY == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g8 = m.G1
	if g8 == 1 {
		j = av
		k = N
		l = d
		n = ah
		o = b7
		p = c
		q = v
		s = D
		t = E
		r = 2
		goto a
	}
	cd = dI
	goto aa
bc:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 12
	gt = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(b8)))
	gv = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	aw = gu
	dA = gv
	dB = gw
	goto bd
c:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = aZ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aX
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = ay
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	dI = 0
	goto o
be:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ax = gD
	goto bf
bg:
	gF = m.G0
	dC = gF - 16
	m.G0 = dC
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	Z = dD
	dE = base.B2i32(dD == 0)
	ay = dC
	goto bh
bi:
	if dE != 0 {
		goto p
	}
	if Z&3 != 0 {
		goto p
	}
	gH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gH&31 == 5 {
		aU = Z
		goto bo
	}
p:
	goto bj
bk:
	m.StepsLeft = b - 1
	gJ = Fn6063(m, Z, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		aX = aw
		aY = Z
		aZ = 0
		goto c
	}
	b9 = gJ
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	goto bn
bp:
	az = aw
	goto bq
br:
	m.StepsLeft = b - 1
	gO = Fn7583(m, aU, az)
	a = m.M
	b = m.StepsLeft
	dG = 1
	gP = m.G1
	if gP == dG {
		aX = az
		aY = aU
		aZ = dG
		goto c
	}
	aV = gO
	goto bs
bt:
	if aV != 0 {
		ca = aV
		goto by
	}
	dH = *(*int32)(unsafe.Add(a, _consts[24]))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if gR != 0 {
		cb = dH
		goto bA
	}
	aW = dH
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3962(m, aW, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		aX = az
		aY = aW
		aZ = 2
		goto c
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.G0 = ay + 16
	dI = ca
	goto o
bB:
	m.StepsLeft = b - 1
	Fn3962(m, cb, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		aX = az
		aY = cb
		aZ = 3
		goto c
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn3989(m, d, 16873262)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		j = aA
		k = aB
		l = d
		n = aC
		o = aD
		p = c
		q = aE
		s = D
		t = E
		r = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	he = m.G1
	if he == 2 {
		goto bE
	}
	a4 = 16838931
bF:
	hl = m.G1
	if hl == 2 {
		goto bG
	}
	cf = 0
bH:
	hs = m.G1
	dJ = 0
	if base.B2i32(hs == dJ)|base.B2i32(cf == dJ) != 0 {
		goto bI
	}
	a5 = a4
bJ:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(cf == 1) != 0 {
		goto bK
	}
	dL = a5
bL:
	hy = m.G1
	if hy == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hJ = m.G1
	if hJ == 1 {
		j = ce
		k = a0
		l = d
		n = a1
		o = a2
		p = c
		q = a3
		s = D
		t = E
		r = 4
		goto a
	}
	a6 = dP
	goto ag
bE:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	a4 = hk
	goto bF
r:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dN
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dO = 4
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + dO
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = dM
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + dO
	dP = 0
	goto q
bG:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cf = hr
	goto bH
bI:
	m.StepsLeft = b - 1
	ht = Fn7516(m, a4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		dM = a4
		dN = 0
		goto r
	}
	a5 = ht
	goto bJ
bK:
	m.StepsLeft = b - 1
	hw = Fn8404(m, a5)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hx = m.G1
	if hx == dK {
		dM = a5
		dN = dK
		goto r
	}
	dL = hw
	goto bL
bM:
	dP = dL
	goto q
ah:
	m.StepsLeft = b - 1
	Fn3962(m, a6, 16873150, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		j = a6
		k = a0
		l = d
		n = a1
		o = a2
		p = c
		q = a3
		s = D
		t = E
		r = 5
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	ba = c + 12
	goto am
an:
	ch = 0
	hP = m.G1
	if hP == 2 {
		goto bN
	}
	bb = ba
	dS = ch
bO:
	hW = m.G1
	if hW == 2 {
		goto bP
	}
	dT = ch
bQ:
	h3 = m.G1
	if h3 == 0 {
		goto bR
	}
	aa = dS
	dV = ch
bS:
	h4 = m.G1
	if h4 == 0 {
		goto bT
	}
bU:
	h6 = m.G1
	dW = 0
	if base.B2i32(h6 == dW)|base.B2i32(dT == dW) != 0 {
		goto bV
	}
	ci = aa
bW:
	h9 = m.G1
	if h9 == 0 {
		goto bX
	}
bY:
	dX = ci
bZ:
	ia = m.G1
	if ia == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	il = m.G1
	if il == 1 {
		j = ba
		k = a7
		l = d
		n = a8
		o = cg
		p = c
		q = a9
		s = D
		t = E
		r = 6
		goto a
	}
	cj = dZ
	goto ao
bN:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 8
	hT = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(dR)))
	hV = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bb = hU
	dS = hV
	goto bO
b1:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bb
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = aa
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	dZ = 0
	goto s
bP:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dT = h2
	goto bQ
bR:
	dU = *(*int32)(unsafe.Add(a, uint32(bb)))
	aa = dU
	dV = base.B2i32(dU == 0)
	goto bS
bT:
	if dV != 0 {
		goto t
	}
	if aa&3 != 0 {
		goto t
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h5&31 == 5 {
		dX = aa
		goto bZ
	}
t:
	goto bU
bV:
	m.StepsLeft = b - 1
	h7 = Fn6063(m, aa, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		goto b1
	}
	ci = h7
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ci
	goto bY
b0:
	dZ = dX
	goto s
ap:
	bg = cj
	ai = a7
	h = a8
	u = 0
	ab = a9
	goto f
aq:
	d0 = 1
	m.StepsLeft = b - 1
	Fn8570(m, aF, d0, 2)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == d0 {
		j = aF
		k = bc
		l = d
		n = bd
		o = be
		p = c
		q = bf
		s = D
		t = E
		r = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ir = *(*int32)(unsafe.Add(a, uint32(h)+60))
	bh = ir
	goto au
av:
	if bh != 0 {
		c2 = bh
		bL = ai
		bM = d
		bN = h
		bO = u
		bP = f
		bQ = c
		bR = ab
		bY = D
		bZ = E
		goto aI
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+12))
	fc = base.I64_extend_i32_s(d1)
	ac = d1
	H = fc + 20
	F = fc
	goto aw
ax:
	ck = 0
	iv = m.G1
	if iv == 2 {
		goto b2
	}
	c5 = H
	d2 = ck
	d3 = ck
b3:
	iC = m.G1
	if iC == 2 {
		goto b4
	}
	cm = ck
b5:
	iJ = m.G1
	if iJ == 0 {
		goto b6
	}
	aG = d2
	bi = d3
b7:
	iL = m.G1
	if aG != 0 {
		goto b8
	}
	d4 = 1
b9:
	if d4 != 0 {
		goto ca
	}
	d7 = aG
cb:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(cm == 1) != 0 {
		goto cc
	}
	d9 = bi
cd:
	ea = d9
ce:
	iT = m.G1
	if iT == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i3 = m.G1
	if i3 == 1 {
		j = ac
		k = ai
		l = d
		n = h
		o = u
		p = c
		q = ab
		s = H
		t = F
		r = 8
		goto a
	}
	w = ed
	goto ay
b2:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 16
	iz = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(iz)))
	lK = *(*int64)(unsafe.Add(a, uint32(cl)))
	iA = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	c5 = lK
	d2 = iB
	d3 = iA
	goto b3
v:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = ec
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int64)(unsafe.Add(a, uint32(co))) = c5
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = bi
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	ed = 0
	goto u
b4:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cm = iI
	goto b5
b6:
	iK = *(*int32)(unsafe.Add(a, _consts[35]))
	aG = iK
	bi = 0
	goto b7
b8:
	d4 = iL
	goto b9
ca:
	iM = m.G1
	d5 = 0
	if base.B2i32(iM == d5)|base.B2i32(cm == d5) != 0 {
		goto cg
	}
	cn = aG
ch:
	iP = m.G1
	if cn != 0 {
		goto ci
	}
	d6 = 1
cj:
	if d6 == 0 {
		ea = bi
		goto ce
	}
	d7 = cn
	goto cb
cg:
	m.StepsLeft = b - 1
	iN = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		eb = aG
		ec = 0
		goto v
	}
	cn = iN
	goto ch
ci:
	d6 = iP
	goto cj
cc:
	m.StepsLeft = b - 1
	iR = Fn1662(m, c5)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	iS = m.G1
	if iS == d8 {
		eb = d7
		ec = d8
		goto v
	}
	d9 = iR
	goto cd
cf:
	ed = ea
	goto u
az:
	if w == 0 {
		e4 = ac
		e5 = w
		e6 = d
		e7 = h
		e8 = u
		e9 = f
		bV = c
		fa = ab
		db = H
		fg = F
		goto aO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ef = ee + 16
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+1)))
	if i5&32 != 0 {
		goto ck
	}
	cp = ef
cl:
	if ac != 0 {
		goto cm
	}
cn:
	cq = ac + w
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = 0
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = fd
	*(*int64)(unsafe.Add(a, uint32(cq))) = fd
	i7 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = i7 + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(h)))
	O = i8
	ad = cp
	goto aA
ck:
	i6 = *(*int32)(unsafe.Add(a, uint32(ef)))
	cp = i6
	goto cl
cm:
	base.MemoryCopy(m, w, cp, ac)
	goto cn
aB:
	ja = m.G1
	if ja == 2 {
		goto co
	}
	eg = z
	eh = z
	e = O
	aH = z
	ei = z
	bj = u
	ej = z
	aj = w
	bk = 3
	c6 = F
	aN = F
cp:
	jo = m.G1
	if jo == 2 {
		goto cq
	}
	J = z
cr:
	jv = m.G1
	if jv == 0 {
		goto cs
	}
	em = eg
	ae = ej
ct:
	jw = m.G1
	if jw == 0 {
		goto cu
	}
	cC = em
	cD = eh
	aL = aH
	x = ei
	i = bj
cv:
	jB = m.G1
	eu = 0
	if base.B2i32(jB == eu)|base.B2i32(J == eu) != 0 {
		goto cw
	}
	y = cD
cx:
	jE = m.G1
	if jE == 0 {
		goto cy
	}
	bo = cC
cz:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(J == 1) != 0 {
		goto cA
	}
	am = bo
cB:
	jI = m.G1
	if jI == 0 {
		goto cC
	}
	bp = aL
cD:
	jK = m.G1
	if jK == 0 {
		goto cE
	}
	bq = bp
cF:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(J == 2) != 0 {
		goto cG
	}
	cE = bq
cH:
	jP = m.G1
	if jP == 0 {
		goto cI
	}
	ey = cE
cJ:
	ez = ey
cK:
	jU = m.G1
	if jU == 0 {
		goto cL
	}
	P = ez
cM:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(J == 3) != 0 {
		goto cN
	}
cO:
	jY = m.G1
	if jY == 0 {
		goto cP
	}
	an = am
cQ:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(J == 4) != 0 {
		goto cR
	}
	eA = y
cS:
	j5 = m.G1
	if j5 == 0 {
		goto cT
	}
	br = eA
cU:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(J == 5) != 0 {
		goto cV
	}
	bs = an
cW:
	ka = m.G1
	if ka == 0 {
		goto cX
	}
	eN = bs
cY:
	G = eN
	ag = br
	ap = P
	aq = x
	ar = i
d:
	kl = m.G1
	if kl == 0 {
		goto cZ
	}
	bw = e
c0:
	kn = m.G1
	if kn == 0 {
		goto c1
	}
	bx = bw
c2:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(J == 6) != 0 {
		goto c3
	}
	cQ = ag
c4:
	ks = m.G1
	if ks == 0 {
		goto c5
	}
	eP = bx
c6:
	eQ = cQ
	eR = eP
c7:
	kx = m.G1
	if kx == 0 {
		goto c8
	}
	cR = eR
c9:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(J == 7) != 0 {
		goto da
	}
db:
	kB = m.G1
	if kB == 0 {
		by = O
		bz = w
		bA = d
		bB = G
		bC = h
		bD = u
		bE = f
		bF = c
		bG = ad
		bW = H
		bX = F
		goto h
	}
	cS = G
dc:
	kC = m.G1
	if kC == 0 {
		goto dd
	}
	eS = cS
de:
	by = O
	bz = w
	bA = d
	bB = eS
	bC = h
	bD = u
	bE = f
	bF = c
	bG = ad
	bW = H
	bX = F
h:
	kD = m.G1
	if kD == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kN = m.G1
	if kN == 1 {
		j = eT
		k = cT
		l = cU
		n = cV
		o = cW
		p = cX
		q = cY
		s = c7
		t = c8
		r = 9
		goto a
	}
	bH = eV
	eW = cT
	bI = cU
	as = cV
	cZ = cW
	c0 = eU
	bJ = cX
	c1 = cY
	c9 = c7
	da = c8
	goto aC
co:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 52
	je = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(B)))
	jg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	lL = *(*int64)(unsafe.Add(a, uint32(B)+12))
	lM = *(*int64)(unsafe.Add(a, uint32(B)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ji = *(*int32)(unsafe.Add(a, uint32(B)+32))
	jj = *(*int32)(unsafe.Add(a, uint32(B)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+44))
	jl = *(*int32)(unsafe.Add(a, uint32(B)+48))
	jm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(B)+36))
	eg = ji
	eh = jn
	e = jf
	aH = jj
	ei = jk
	bj = jm
	ej = jl
	aj = jg
	bk = jh
	c6 = lL
	aN = lM
	goto cp
b:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = W
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = c6
	*(*int64)(unsafe.Add(a, uint32(C)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = ae
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 52
	eT = O
	cT = w
	cU = d
	cV = h
	cW = u
	eU = f
	cX = c
	cY = ad
	c7 = H
	c8 = F
	eV = 0
	goto w
cq:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	J = ju
	goto cr
cs:
	ek = m.G0
	el = ek - 16
	m.G0 = el
	em = ek
	ae = el
	goto ct
cu:
	if bj != 0 {
		af = bj
		goto x
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	en = *(*int32)(unsafe.Add(a, uint32(jx)))
	if en != 0 {
		af = en
		goto x
	}
	ak = aH
	K = -1
	al = 0
i:
	aK = 1
	cx = base.B2i32(aK < K)
	if aK < K {
		cy = aK
		cz = cx
		cA = ak
		cB = K
		bn = al
		goto y
	}
	if K != 0 {
		G = aK
		ag = cx
		ap = ak
		aq = K
		ar = al
		goto d
	}
	cy = aK
	cz = cx
	cA = ak
	cB = K
	bn = al
y:
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn
	cC = cy
	cD = cz
	aL = cA
	x = cB
	i = bn
	goto cv
x:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = eo - 1
	if eo <= 0 {
		ak = aH
		K = cr
		al = af
		goto i
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = jy + cr<<4
	ep = aH
	aI = cr
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if eq == 0 {
		es = ep
		goto z
	}
	bl = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bl+eq))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bl+af))))
	if ct == cu {
		goto di
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[36]))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[36]))))
	if er != jz {
		es = er
		goto z
	}
dj:
	bl = bl + 1
	goto dh
dk:
	ak = cw
	K = -1
	al = af
	goto i
z:
	if aI != 0 {
		cw = es
		goto A
	}
	aJ = 0
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[37]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+af))))
	if bm == cv {
		goto dm
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[36]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[36]))))
	if et != jA {
		cw = et
		goto A
	}
dn:
	aJ = aJ + 1
	goto dl
di:
	if ct != 0 {
		goto dj
	}
	ak = cu
	K = aI
	al = af
	goto i
A:
	if 0 < aI {
		cs = cs - 16
		ep = cw
		aI = aI - 1
		goto dg
	}
	goto dk
dm:
	if bm != 0 {
		goto dn
	}
	cy = aJ
	cz = bm
	cA = cv
	cB = 0
	bn = af
	goto y
cw:
	m.StepsLeft = b - 1
	jC = Fn1682(m, 16921090, ae)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		Q = cC
		R = cD
		S = e
		T = aL
		U = x
		V = i
		W = 0
		goto b
	}
	y = jC
	goto cx
cy:
	if y != 0 {
		bo = ae + 12
		goto cz
	}
	G = 7
	ag = y
	ap = aL
	aq = x
	ar = i
	goto d
cA:
	ev = 0
	m.StepsLeft = b - 1
	jG = Fn1706(m, e, y, -1, 128, ev, bo, ev)
	a = m.M
	b = m.StepsLeft
	ew = 1
	jH = m.G1
	if jH == ew {
		Q = bo
		R = y
		S = e
		T = aL
		U = x
		V = i
		W = ew
		goto b
	}
	am = jG
	goto cB
cC:
	jJ = *(*int32)(unsafe.Add(a, _consts[38]))
	bp = base.B2i32(jJ == 0)
	goto cD
cE:
	if bp != 0 {
		ez = bp
		goto cK
	}
	jL = *(*int32)(unsafe.Add(a, _consts[39]))
	bq = jL
	goto cF
cG:
	m.StepsLeft = b - 1
	jN = m.T0[bq].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		Q = am
		R = y
		S = e
		T = bq
		U = x
		V = i
		W = 2
		goto b
	}
	cE = jN
	goto cH
cI:
	jQ = 18705640
	jR = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = jR - cE
	jS = 18705676
	jT = *(*int32)(unsafe.Add(a, _consts[41]))
	ex = jT - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = ex
	ey = ex
	goto cJ
cL:
	jV = *(*int32)(unsafe.Add(a, _consts[42]))
	P = jV
	goto cM
cN:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		Q = am
		R = y
		S = e
		T = P
		U = x
		V = i
		W = 3
		goto b
	}
	goto cO
cP:
	if am != 0 {
		G = am
		ag = y
		ap = P
		aq = x
		ar = i
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+200)) = uint8(x)
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	j0 = jZ | 8
	*(*uint8)(unsafe.Add(a, uint32(e)+202)) = uint8(j0)
	j1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	an = j1
	goto cQ
cR:
	m.StepsLeft = b - 1
	j3 = Fn1707(m, an)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		Q = an
		R = y
		S = e
		T = P
		U = x
		V = i
		W = 4
		goto b
	}
	eA = j3
	goto cS
cT:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	eB = j6 & 247
	*(*uint8)(unsafe.Add(a, uint32(e)+202)) = uint8(eB)
	br = eB
	goto cU
cV:
	m.StepsLeft = b - 1
	j8 = Fn1713(m, an)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		Q = an
		R = br
		S = e
		T = P
		U = x
		V = i
		W = 5
		goto b
	}
	bs = j8
	goto cW
cX:
	if bs != 0 {
		G = bs
		ag = br
		ap = P
		aq = x
		ar = i
		goto d
	}
	eC = 0
	if i == eC {
		goto do
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eD <= 0 {
		goto dp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eE = eD - 1
	ao = eE
	cG = cF + eE<<4
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if eF == 0 {
		goto B
	}
	cH = eF
	cI = i
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if cJ == eG {
		goto ds
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[36]))))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[36]))))
	if kc != kd {
		goto B
	}
dt:
	eI = 1
	cH = cH + eI
	cI = cI + eI
	goto dr
j:
	if bv != 0 {
		cS = bv
		goto dc
	}
	eN = 1
	goto cY
e:
	bv = bu
	goto j
k:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(cM+cL<<4)+4))
	if cO == cN {
		bu = cN
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(eL)))
	cP = *(*int32)(unsafe.Add(a, uint32(kh)+64))
	ki = *(*int32)(unsafe.Add(a, uint32(cP)))
	if ki != 17926888 {
		bu = cN
		goto e
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+52))
	if kk != 0 {
		goto du
	}
	eM = cP
dv:
	bv = eM
	goto j
do:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cL = eC
	cM = kb
	goto k
dp:
	bv = 0
	goto j
dw:
	bu = eK
	goto e
B:
	if ao != 0 {
		goto C
	}
	bt = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[37]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bt+i))))
	if cK == eJ {
		goto dy
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[36]))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[36]))))
	if ke != kf {
		goto C
	}
dz:
	bt = bt + 1
	goto dx
ds:
	if cJ != 0 {
		goto dt
	}
	eH = 0
	if ao < eH {
		bu = eH
		goto e
	}
	cL = ao
	cM = cF
	goto k
C:
	eK = 0
	if eK < ao {
		ao = ao - 1
		cG = cG - 16
		goto dq
	}
	goto dw
dy:
	if cK != 0 {
		goto dz
	}
	cL = 0
	cM = cF
	goto k
du:
	eM = 0
	goto dv
cZ:
	if aj == 0 {
		by = O
		bz = w
		bA = d
		bB = G
		bC = h
		bD = u
		bE = f
		bF = c
		bG = ad
		bW = H
		bX = F
		goto h
	}
	if bk&1 == 0 {
		by = O
		bz = w
		bA = d
		bB = G
		bC = h
		bD = u
		bE = f
		bF = c
		bG = ad
		bW = H
		bX = F
		goto h
	}
	km = *(*int32)(unsafe.Add(a, _consts[38]))
	bw = base.B2i32(km == 0)
	goto c0
c1:
	if bw != 0 {
		eQ = ag
		eR = bw
		goto c7
	}
	ko = *(*int32)(unsafe.Add(a, _consts[39]))
	bx = ko
	goto c2
c3:
	m.StepsLeft = b - 1
	kq = m.T0[bx].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		Q = G
		R = ag
		S = bx
		T = ap
		U = aq
		V = ar
		W = 6
		goto b
	}
	cQ = kq
	goto c4
c5:
	kt = 18705640
	ku = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = ku - cQ
	kv = 18705676
	kw = *(*int32)(unsafe.Add(a, _consts[41]))
	eO = kw - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = eO
	eP = eO
	goto c6
c8:
	ky = *(*int32)(unsafe.Add(a, _consts[42]))
	cR = ky
	goto c9
da:
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32))(m, aj)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		Q = G
		R = eQ
		S = cR
		T = ap
		U = aq
		V = ar
		W = 7
		goto b
	}
	goto db
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(aM))) = c6
	*(*int32)(unsafe.Add(a, uint32(aM)+36)) = bk
	fe = *(*int64)(unsafe.Add(a, _consts[43]))
	if fe < aN {
		goto dA
	}
	ff = fe
dB:
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ff
	eS = 0
	goto de
dA:
	ff = aN
	goto dB
df:
	m.G0 = ae + 16
	eT = by
	cT = bz
	cU = bA
	cV = bC
	cW = bD
	eU = bE
	cX = bF
	cY = bG
	c7 = bW
	c8 = bX
	eV = bB
	goto w
aD:
	kP = *(*int32)(unsafe.Add(a, uint32(as)+56))
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = kP - 1
	kQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bK = kQ
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1549(m, bK, bH)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		j = bH
		k = bK
		l = bI
		n = as
		o = cZ
		p = bJ
		q = c1
		s = c9
		t = da
		r = 10
		goto a
	}
	goto aG
aH:
	m.G0 = bJ + 16
	m.StepsLeft = b
	return bI
aJ:
	kV = m.G1
	if kV == 2 {
		goto dC
	}
	bS = 16838254
dD:
	k2 = m.G1
	if k2 == 2 {
		goto dE
	}
	c3 = 0
dF:
	k9 = m.G1
	eX = 0
	if base.B2i32(k9 == eX)|base.B2i32(c3 == eX) != 0 {
		goto dG
	}
	bT = bS
dH:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(c3 == 1) != 0 {
		goto dI
	}
	eZ = bT
dJ:
	lf = m.G1
	if lf == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lq = m.G1
	if lq == 1 {
		j = c2
		k = bL
		l = bM
		n = bN
		o = bO
		p = bQ
		q = bR
		s = bY
		t = bZ
		r = 11
		goto a
	}
	bU = e3
	goto aK
dC:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	bS = k1
	goto dD
E:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = e1
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	e2 = 4
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + e2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = e0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + e2
	e3 = 0
	goto D
dE:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	c3 = k8
	goto dF
dG:
	m.StepsLeft = b - 1
	la = Fn7516(m, bS)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		e0 = bS
		e1 = 0
		goto E
	}
	bT = la
	goto dH
dI:
	m.StepsLeft = b - 1
	ld = Fn8404(m, bT)
	a = m.M
	b = m.StepsLeft
	eY = 1
	le = m.G1
	if le == eY {
		e0 = bT
		e1 = eY
		goto E
	}
	eZ = ld
	goto dJ
dK:
	e3 = eZ
	goto D
aL:
	m.StepsLeft = b - 1
	Fn3962(m, bU, 16901554, 0)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		j = bU
		k = bL
		l = bM
		n = bN
		o = bO
		p = bQ
		q = bR
		s = bY
		t = bZ
		r = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(bV))) = db
	lv = *(*int32)(unsafe.Add(a, _consts[44]))
	c4 = lv
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3962(m, c4, 16840819, bV)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		j = c4
		k = e5
		l = e6
		n = e7
		o = e8
		p = bV
		q = fa
		s = db
		t = fg
		r = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1826(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var q, j, ap, aq, B, ar, r, as, at, C, s, au, D, av, E, F int64
	var aw, ax, ay, d, g, G, az, aA, aB, H, I, t, J, aC, aD, c int64
	var bl, bm, bn, bo, aE, aF, aG, u, aH, K, aI, aJ, e, aK, aL, v int64
	var L, N, aM, O, h, P, f, aN, aO, i int64
	var k, bp, aP, Q, bq, aQ, br, bs, R, bt, bu, bv, aR, w, aS, bw int32
	var aT, bx, by, bz, bA, bB, aU, bC, aV, bD, aW, aX, bE, bF, bG, S int32
	var T, bH, U, aY, V, bI, aZ, a0, W, bJ, X, x, a1, bK, bL, a2 int32
	var bM, bN, Y, a3, bO, bP, bQ, a4, a5, a6, y, Z, bR, bS, bT, aa int32
	var ab, bU, bV, a7, a8, bW, bX, a9, ac, ba, bY, ad, ae, bZ, b0, af int32
	var b1, b2, z, A, l, bb, bc, bd, b3, be, ag, n, ah, ai, bf, aj int32
	var ak, bg, al, bh, o, bi, bj, bk, b4, am, an, p, b5, ao, b6, b7 int32
	q = 0
	j = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[45]))))
	switch bp {
	case 0:
		goto v
	case 1:
		goto w
	case 2, 27:
		e = j
		goto b
	case 3:
		goto h
	case 4, 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	case 18:
		goto K
	case 19:
		goto L
	case 20:
		goto M
	case 21:
		goto N
	case 22:
		goto O
	case 23:
		goto P
	case 24:
		goto Q
	case 25:
		goto R
	case 26:
		goto S
	default:
	case 29:
		goto T
	case 30:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
a:
	i = 1
c:
	m.StepsLeft = b
	return i
d:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[46]))))
	if b5&70 == 0 {
		i = f
		goto c
	}
	ao = base.I32_wrap_i64(f) + l0 + 1
	aN = f
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	aO = aN + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[46]))))
	if b7&70 != 0 {
		ao = ao + 1
		aN = aO
		goto V
	}
	i = aO
	goto c
f:
	z = 0
	A = aX
	l = aW
	v = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((A-58)&255) <= 245 {
		goto X
	}
	bd = l
Y:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+(l0+1)))))
	z = z + 1
	A = b3
	l = bd
	v = v + 1
	goto W
b:
	af = l0 + base.I32_wrap_i64(e)
	aK = e - 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = aK + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[46]))))
	if b2&70 != 0 {
		af = af + 1
		aK = aL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return aL
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 110
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return 0
U:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bZ != 187 {
		e = j
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if b0 != 191 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	m.StepsLeft = b
	return 3
v:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bX != 39 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 155
	a9 = l0 + 1
	aG = 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aG + 1
	ac = a9 + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[46]))))
	if bY&8 != 0 {
		a9 = ac
		aG = u
		goto aa
	}
	if ba == 39 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	ad = ac
	K = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == 0 {
		goto j
	}
	if ae == 39 {
		goto j
	}
	ad = ad + 1
	K = K + 1
	goto ad
w:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[45]))))
	if 2 < uint32(bN) {
		e = j
		goto b
	}
	Y = l0 + 2
	aD = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = aD + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[45]))))
	if uint32(bO) < 3 {
		Y = Y + 1
		aD = c
		goto ae
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[46]))))
	if bP&70 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(c)-1))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[36]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[36]))))
	bn = base.I64_rem_s(c^(bl*3^bm<<2), int64(127))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bn))+uint32(_consts[47]))))
	if a5 != 0 {
		goto ag
	}
k:
	m.StepsLeft = b
	return c
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aZ == 0 {
		goto ah
	}
	a0 = aZ
	d = 1
	g = q
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = a0 & 255
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[46]))))
	if bJ&70 != 0 {
		goto aj
	}
	if W != 40 {
		goto l
	}
	if g <= 0 {
		goto l
	}
	X = l0 + base.I32_wrap_i64(d) + 1
	G = d + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if x == 0 {
		goto al
	}
	az = G + 1
	if x != 41 {
		goto am
	}
an:
	if x == 41 {
		i = az
		goto c
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return G
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	V = l0 + 1
	ax = q
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 246 <= uint32((bI-58)&255) {
		V = V + 1
		ax = ay
		goto ao
	}
	i = ay
	goto c
ap:
	U = l0 + 1
	F = 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY == 0 {
		goto ar
	}
	aw = F + 1
	if aY != 93 {
		U = U + 1
		F = aw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return aw
h:
	aW = 156
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aX != 48 {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bE|32 != 120 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[46]))))
	if bG&8 == 0 {
		goto f
	}
	S = l0 + 3
	E = 3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[46]))))
	if bH&8 == 0 {
		goto at
	}
au:
	S = S + 1
	E = E + 1
	goto as
S:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 245 < uint32((bD-58)&255) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 142
	goto a
av:
	if k == 39 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return s
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return av
ax:
	aU = aP
	C = 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aU&255 {
		goto az
	}
	au = C
aA:
	D = au + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(D)))))
	if aV != 0 {
		aU = aV
		C = D
		goto ay
	}
	av = D
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 115
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 103
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25
	goto a
C:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bB != 124 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 112
	m.StepsLeft = b
	return 2
H:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bA != 61 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	m.StepsLeft = b
	return 2
F:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bz - 61 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 55
	goto a
E:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch by - 60 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 57
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 54
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bx == 61 {
		goto aI
	}
	at = 1
aJ:
	m.StepsLeft = b
	return at
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 111
	goto a
I:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bv != 42 {
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aR == 0 {
		goto i
	}
	w = l0 + 3
	aS = aR
	r = 3
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS&255 == 42 {
		goto aL
	}
aM:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aT == 0 {
		as = r
		goto n
	}
	w = w + 1
	aS = aT
	r = r + 1
	goto aK
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 109
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 107
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 22
	goto a
D:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bs - 45 {
	case 0:
		goto aN
	default:
	case 17:
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 108
	goto a
z:
	Q = l0 + 1
	ap = q
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aQ = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[46]))))
	if br&aQ != 0 {
		Q = Q + aQ
		ap = aq
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	m.StepsLeft = b
	return aq
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aP != 0 {
		goto ax
	}
	av = 1
	goto m
B:
	if k != 93 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 113
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bu == 62 {
		goto aQ
	}
	ar = 2
aR:
	m.StepsLeft = b
	return ar
aN:
	R = l0 + 2
	B = 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch bt {
	case 0, 10:
		goto aT
	default:
	}
	R = R + 1
	B = B + 1
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	m.StepsLeft = b
	return B
aQ:
	ar = 3
	goto aR
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	m.StepsLeft = b
	return as
aU:
	as = r + 1
	goto n
aL:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bw == 47 {
		goto aU
	}
	goto aM
aI:
	at = 2
	goto aJ
aF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 105
	m.StepsLeft = b
	return 2
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	m.StepsLeft = b
	return 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 56
	m.StepsLeft = b
	return 2
aE:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 106
	m.StepsLeft = b
	return 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 58
	m.StepsLeft = b
	return 2
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 104
	goto a
az:
	s = C + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(s)))))
	if bC != k {
		goto av
	}
	au = s
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 118
	m.StepsLeft = b
	return s
at:
	if T != 95 {
		p = T
		f = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 183
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return F
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return aC
ah:
	aC = 1
	goto o
aV:
	if J != 0 {
		i = t
		goto c
	}
	aC = t
	goto o
g:
	goto aV
p:
	I = aB + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(I)))))
	if a2 != 0 {
		a0 = a2
		d = I
		g = H
		goto ai
	}
	t = I
	J = H
	goto g
aj:
	aB = d
	H = g + 1
	goto p
l:
	if W != 58 {
		t = d
		J = g
		goto g
	}
	aA = d + 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(aA)))))
	if bL != 58 {
		t = d
		J = g
		goto g
	}
	aB = aA
	H = g
	goto p
am:
	a1 = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[46]))))
	if bK&a1 == 0 {
		X = X + a1
		G = az
		goto ak
	}
	goto an
af:
	e = c + 1
	goto b
q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[48]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW
	goto k
ag:
	a6 = a5
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = a6 & 255
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[49]))))
	if c != bo {
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[50]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[51]))))
	if a4&223 != bR {
		goto e
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[52]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bS != bT&223 {
		goto e
	}
	if c < 3 {
		goto q
	}
	aa = l0 + 2
	ab = Z + 17924274
	aE = c - 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bU != bV&223 {
		goto e
	}
	a7 = 1
	aF = aE - 1
	if aF != 0 {
		aa = aa + a7
		ab = ab + a7
		aE = aF
		goto aX
	}
	goto q
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))))
	if a8 != 0 {
		a6 = a8
		goto aW
	}
	goto k
r:
	m.StepsLeft = b
	return aJ + aI
ab:
	aH = 1
	if u&aH == 0 {
		aI = u
		aJ = aH
		goto r
	}
	goto ac
aY:
	aI = K
	aJ = base.I64_extend_i32_u(base.B2i32(ae != 0))
	goto r
j:
	goto aY
s:
	if (o|32)&255 != 101 {
		p = o
		f = h
		goto d
	}
	bj = l0 + bh
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if uint32((bk-58)&255) <= 245 {
		goto aZ
	}
a0:
	if bi == 156 {
		goto a1
	}
a2:
	am = base.I32_wrap_i64(h) + l0 + 2
	P = h + 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32((an-58)&255) <= 245 {
		goto a4
	}
a5:
	am = am + 1
	P = P + 1
	goto a3
t:
	n = be
	ai = 154
	aj = l
	N = v
	ag = n
	ah = ai
	bf = aj
	L = N
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto a6
	}
	ak = base.I32_wrap_i64(L)
	aM = L
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = ak + 1
	O = aM + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(l0+1)))))
	if 245 < uint32((al-58)&255) {
		ak = bg
		aM = O
		goto a7
	}
	if al&255 != 95 {
		bh = bg
		o = al
		bi = bf
		h = O
		goto s
	}
	n = 0
	ai = 183
	N = O
	ag = n
	ah = ai
	L = N
	goto u
a8:
	be = 1
	goto t
X:
	bb = A & 255
	if bb == 95 {
		bc = 183
		*(*int32)(unsafe.Add(a, uint32(l1))) = bc
		bd = bc
		goto Y
	}
	if bb != 46 {
		bh = z
		o = A
		bi = l
		h = v
		goto s
	}
	if l != 156 {
		goto a8
	}
	be = 0
	goto t
a6:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	n = 1
	aj = ah
	ag = n
	bf = aj
	goto u
aZ:
	switch bk - 43 {
	case 0, 2:
	default:
		p = o
		f = h
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+2))))
	if uint32((b4-58)&255) < 246 {
		p = o
		f = h
		goto d
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 154
	goto a2
a4:
	if an&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 183
		goto a5
	}
	p = an
	f = P
	goto d
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	az = 16784603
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
	az = 16784648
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
	az = 16784626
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
	eF = Fn1999(m, aD, h, Y, Z)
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
	Fn2050(m, d, 16784448, aF)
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
	Fn2050(m, d, 16958269, bl)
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
	e1 = Fn1999(m, aG, E, aa, ab)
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
	Fn2050(m, d, 16784448, aI)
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
	Fn2050(m, d, 16958269, br)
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
	Fn2050(m, d, 16784603, aK)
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
	Fn2050(m, d, 16784648, aQ)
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
	fv = Fn1999(m, aj, F, ak, al)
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
	Fn2050(m, d, 16784448, aR)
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
	Fn2050(m, d, 16958269, bE)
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
	Fn2050(m, d, 16784725, bG)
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
	Fn1712(m, G)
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
	Fn2050(m, d, az, bI)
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
	dM = 16855768
bB:
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB - aA
	goto bl
bA:
	dM = 16864160
	goto bB
bm:
	m.StepsLeft = c - 1
	Fn2050(m, d, 16784801, b)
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
func Fn2402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, fG, fH, fI, fJ, fK, y, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, c, f, S, ag, aE, aa, du, ah, ai int32
	var dv, aj, dw, cg, dx, dy, ak, f1, f2, f3, f4, f5, f6, f7, g, f8 int32
	var dz, dA, f9, ga, al, B, e, aF, am, gb, dB, dC, gc, gd, d, ge int32
	var gf, bh, dD, gg, dE, gh, dF, gi, dG, j, gj, dH, gk, dI, dJ, bi int32
	var bj, gl, gm, ch, gn, ci, dK, dL, dM, an, dN, dO, T, cj, ab, bk int32
	var gp, gq, gr, gs, bl, ao, gt, gu, gv, h, gw, bm, gx, dP, gy, gz int32
	var gA, dQ, bn, bo, gB, bp, gC, gD, dR, gE, dS, dT, bq, br, aG, gF int32
	var gG, bs, gH, dU, gI, gJ, gK, gL, gM, ck, gN, gO, gP, bt, aH, cl int32
	var gQ, gR, gS, gT, gU, gV, gW, cm, gX, dV, gY, gZ, I, g0, g1, dW int32
	var g2, g3, g4, g5, dX, dY, g6, g7, g8, g9, ha, hb, cn, hc, hd, he int32
	var co, hf, cp, hg, ac, hh, dZ, hi, cq, aI, hj, hk, aJ, hl, cr, hm int32
	var hn, ho, hp, hq, aK, hr, hs, ht, hu, J, C, aL, d0, hv, hw, hx int32
	var hy, hz, hA, hB, bu, hC, d1, hD, U, d2, hE, hF, hG, hH, hI, d3 int32
	var hJ, hK, ap, hL, d4, hM, d5, hN, hO, hP, bv, d6, hQ, hR, hS, cs int32
	var ct, hT, d7, aM, hU, d8, cu, cv, cw, cx, hV, hW, hX, hY, hZ, h0 int32
	var aN, h1, h2, h3, cy, h4, cz, h5, bw, bx, h6, cA, d9, ea, eb, ec int32
	var by, bz, bA, h7, ed, bB, ee, ef, eg, eh, ei, cB, ej, cC, cD, ek int32
	var cE, cF, h8, el, h9, em, en, eo, bC, bD, V, bE, G, ia, ep, cG int32
	var aO, ib, ic, eq, er, es, aq, et, cH, W, bF, id, ie, bG, ig, ih int32
	var ii, i, ij, bH, ik, eu, il, im, in, ev, bI, bJ, io, ip, iq, ir int32
	var ew, ex, bK, bL, is, it, bM, iu, ey, iv, iw, ix, iy, iz, cI, iA int32
	var iB, iC, bN, aP, cJ, iD, iE, iF, iG, iH, iI, iJ, cK, iK, ez, iL int32
	var iM, K, iN, iO, eA, iP, iQ, iR, iS, eB, eC, iT, iU, iV, iW, iX int32
	var iY, cL, iZ, i0, i1, cM, i2, cN, i3, ad, i4, eD, i5, bO, ar, i6 int32
	var i7, aQ, i8, cO, i9, ja, jb, jc, jd, aR, je, jf, jg, jh, L, D int32
	var aS, eE, ji, jj, jk, jl, jm, jn, jo, bP, jp, eF, jq, X, eG, jr int32
	var js, jt, ju, jv, eH, jw, jx, as, jy, eI, jz, eJ, jA, jB, jC, bQ int32
	var eK, jD, jE, jF, cP, cQ, jG, eL, aT, jH, eM, cR, cS, cT, cU, jI int32
	var jJ, jK, jL, jM, jN, aU, jO, jP, jQ, cV, jR, cW, jS, bR, eN, jT int32
	var bS, eO, eP, eQ, aV, aW, aX, jU, bT, eR, eS, cX, cY, jV, cZ, eT int32
	var c0, bU, aY, jW, jX, bV, aZ, jY, jZ, j0, z, j1, bW, j2, c1, j3 int32
	var j4, j5, a0, j6, bX, c2, j7, j8, bY, bZ, j9, eU, ka, b0, c3, kb int32
	var eV, kc, kd, ke, kf, kg, c4, kh, ki, kj, b1, a1, c5, kk, kl, km int32
	var kn, ko, kp, kq, c6, kr, eW, ks, kt, N, ku, kv, eX, kw, kx, ky int32
	var kz, eY, eZ, kA, kB, kC, kD, kE, kF, c7, kG, kH, kI, c8, kJ, e0 int32
	var at, b2, au, av, H, aw, O, kK, a2, kL, kM, e1, e2, a3, ae, e3 int32
	var e4, ax, e5, kN, e6, e7, ay, b3, az, kO, e8, kP, e9, kQ, kR, fa int32
	var Y, kS, kT, b4, kU, fb, kV, kW, kX, kY, kZ, c9, k0, k1, k2, b5 int32
	var a4, da, k3, k4, k5, k6, k7, k8, k9, db, la, fc, lb, lc, P, ld int32
	var le, fd, lf, lg, lh, li, fe, ff, lj, lk, ll, lm, ln, lo, dc, lp int32
	var lq, lr, dd, ls, de, lt, af, lu, fg, lv, df, a5, lw, lx, a6, ly int32
	var dg, lz, lA, lB, lC, lD, a7, lE, lF, lG, lH, Q, E, a8, fh, lI int32
	var lJ, lK, lL, lM, lN, lO, b6, lP, fi, lQ, Z, fj, lR, lS, lT, lU int32
	var lV, fk, lW, lX, aA, lY, fl, lZ, fm, l6, l7, l8, b7, fn, l9, ma int32
	var mb, dh, di, mc, fo, a9, md, fp, dj, dk, dl, dm, me, mf, mg, mh int32
	var mi, mj, ba, mk, ml, mm, dn, mn, do, mo, b8, b9, mp, ca, fq, fr int32
	var fs, cb, dp, cc, mq, ft, cd, fu, fv, fw, fx, fy, bb, bc, bd, be int32
	var bf, bg, mr, ce, ms, mt, R, mu, mv, mw, fz, cf, mx, my, mz, dq int32
	var mA, mB, fA, fB, mC, fC, mD, mE, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, mF, mG, mH, mI, mJ, mK, A, mL, mM, mN int32
	var aB, mO, fD, dr, aC, mP, fE, ds, aD, mQ, fF, dt int64
	F = 0
	fG = m.G1
	if fG == 2 {
		goto G
	}
	c = l0
	f = l1
	S = l2
	ag = l3
	aE = l4
	aa = l5
	du = F
	ah = F
	ai = F
	dv = F
	aj = F
	dw = F
	cg = F
	dx = F
	dy = F
	ak = F
H:
	f1 = m.G1
	if f1 == 2 {
		goto I
	}
	g = F
J:
	f8 = m.G1
	if f8 == 0 {
		goto K
	}
	al = du
	B = dv
	e = dw
	aF = dx
	am = dy
L:
	gb = m.G1
	dB = 0
	if base.B2i32(gb == dB)|base.B2i32(g == dB) != 0 {
		goto M
	}
	d = cg
N:
	ge = m.G1
	gf = m.G1
	if gf != 0 {
		goto O
	}
	bh = base.B2i32(aa == 0)
P:
	if bh != 0 {
		goto Q
	}
	dD = 1
R:
	if dD != 0 {
		goto S
	}
	j = aF
T:
	gj = m.G1
	if gj == 0 {
		goto U
	}
	bi = bh
	bj = aa
V:
	gl = m.G1
	if gl == 0 {
		goto W
	}
	ch = bi
X:
	gn = m.G1
	if gn == 0 {
		goto Y
	}
	dK = ch
	dL = ah
	dM = aj
Z:
	an = dK
	dN = bj
	dO = al
	T = dL
	cj = ai
	ab = dM
	bk = ak
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	bl = dN
	ao = dO
ac:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(g == 2) != 0 {
		goto ad
	}
	h = bl
ae:
	gw = m.G1
	if gw != 0 {
		goto af
	}
	bm = base.B2i32(h == 0)
ag:
	gx = m.G1
	if gx == 0 {
		goto ah
	}
	bn = bm
	bo = bk
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	bp = bn
ak:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 3) != 0 {
		goto al
	}
am:
	dR = bp
an:
	gE = m.G1
	if gE == 0 {
		goto ao
	}
	dT = ao
ap:
	bq = dT
	br = dR
	aG = bo
aq:
	gF = m.G1
	if gF == 0 {
		goto ar
	}
	bs = an
as:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	cp = bs
au:
	hg = m.G1
	if hg == 0 {
		by = cp
		bz = bq
		bA = br
		goto p
	}
	ac = cp
av:
	hh = m.G1
	if hh == 0 {
		goto aw
	}
	cq = bq
	aI = br
ax:
	hj = m.G1
	if hj == 0 {
		goto ay
	}
	aJ = cq
az:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	cz = ac
aB:
	h5 = m.G1
	if h5 == 0 {
		by = cz
		bz = aJ
		bA = aI
		goto p
	}
	bw = cz
	bx = aJ
aC:
	h6 = m.G1
	if h6 == 0 {
		goto aD
	}
	eb = bx
	ec = aI
aE:
	by = bw
	bz = eb
	bA = ec
p:
	h7 = m.G1
	if h7 == 0 {
		goto aF
	}
	eg = h
	eh = T
	ei = ab
aG:
	cB = by
	ej = eg
	cC = bz
	cD = eh
	ek = bA
	cE = ei
	cF = aG
aH:
	h8 = m.G1
	if h8 == 0 {
		goto aI
	}
	en = cB
	eo = ej
	bC = cC
	bD = cD
	V = ek
	bE = cE
	G = cF
aJ:
	ia = m.G1
	if ia == 0 {
		goto aK
	}
	cG = en
	aO = eo
aL:
	ib = m.G1
	if ib == 0 {
		goto aM
	}
	er = cG
	es = bD
aN:
	aq = er
	et = aO
	cH = bC
	W = es
	bF = bE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = m.G1
	if id == 0 {
		goto aP
	}
	bG = et
aQ:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 6) != 0 {
		goto aR
	}
	i = bG
aS:
	ij = m.G1
	if ij != 0 {
		goto aT
	}
	bH = base.B2i32(i == 0)
aU:
	ik = m.G1
	if ik == 0 {
		goto aV
	}
	bI = bH
	bJ = bF
aW:
	io = m.G1
	if io == 0 {
		goto aX
	}
aY:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(g == 7) != 0 {
		goto aZ
	}
q:
	ir = m.G1
	if ir == 0 {
		goto a0
	}
	ex = bI
a1:
	bK = ex
	bL = bJ
a2:
	is = m.G1
	if is == 0 {
		goto a3
	}
	bM = aq
a4:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 8) != 0 {
		goto a5
	}
	cN = bM
a6:
	i3 = m.G1
	if i3 == 0 {
		aV = cN
		aW = bK
		aX = bL
		goto r
	}
	ad = cN
a7:
	i4 = m.G1
	if i4 == 0 {
		goto a8
	}
	bO = bK
	ar = bL
a9:
	i6 = m.G1
	if i6 == 0 {
		goto ba
	}
	aQ = bO
bb:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 9) != 0 {
		goto bc
	}
	cW = ad
bd:
	jS = m.G1
	if jS == 0 {
		aV = cW
		aW = aQ
		aX = ar
		goto r
	}
	bR = cW
	eN = aQ
be:
	jT = m.G1
	if jT == 0 {
		goto bf
	}
	eP = eN
	eQ = ar
bg:
	aV = bR
	aW = eP
	aX = eQ
r:
	jU = m.G1
	if jU == 0 {
		goto bh
	}
	cX = i
	cY = W
bi:
	jV = m.G1
	if jV == 0 {
		goto bj
	}
	cZ = aV
	eT = cX
	c0 = aW
	bU = cY
	aY = aX
bk:
	jW = m.G1
	if jW == 0 {
		goto bl
	}
	bV = cZ
	aZ = eT
bm:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 10) != 0 {
		goto bn
	}
	z = bV
bo:
	j1 = m.G1
	if j1 != 0 {
		goto bp
	}
	bW = base.B2i32(z == 0)
bq:
	j2 = m.G1
	if j2 == 0 {
		goto br
	}
	bX = bW
	c2 = bU
bs:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(g == 11) != 0 {
		goto bt
	}
bu:
	bY = bX
	bZ = c2
s:
	j9 = m.G1
	if j9 == 0 {
		goto bv
	}
	b0 = aZ
	c3 = V
bw:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(g == 12) != 0 {
		goto bx
	}
	e0 = z
by:
	at = e0
	b2 = b0
	au = bY
	av = bZ
	H = c3
	aw = aY
	O = G
b:
	kK = m.G1
	if kK != 0 {
		goto bz
	}
	a2 = base.B2i32(ag == 0)
bA:
	kL = m.G1
	if kL == 0 {
		goto bB
	}
	e1 = a2
	e2 = aw
bC:
	a3 = at
	ae = e1
	e3 = au
	e4 = av
	ax = e2
	e5 = e
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = m.G1
	if kN == 0 {
		goto bE
	}
	ay = e3
	b3 = e4
	az = e5
bF:
	kO = m.G1
	if az != 0 {
		goto bG
	}
	e8 = 1
bH:
	if e8 != 0 {
		goto bI
	}
	Y = b3
bJ:
	kS = m.G1
	if kS == 0 {
		goto bK
	}
	b4 = a3
bL:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(g == 14) != 0 {
		goto bM
	}
	de = b4
bN:
	lt = m.G1
	if lt == 0 {
		cb = de
		dp = ay
		cc = az
		goto t
	}
	af = de
bO:
	lu = m.G1
	if lu == 0 {
		goto bP
	}
	df = ay
	a5 = az
bQ:
	lw = m.G1
	if lw == 0 {
		goto bR
	}
	a6 = df
bS:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(g == 15) != 0 {
		goto bT
	}
	do = af
bU:
	mo = m.G1
	if mo == 0 {
		cb = do
		dp = a6
		cc = a5
		goto t
	}
	b8 = do
	b9 = a6
bV:
	mp = m.G1
	if mp == 0 {
		goto bW
	}
	fr = b9
	fs = a5
bX:
	cb = b8
	dp = fr
	cc = fs
t:
	mq = m.G1
	if mq == 0 {
		goto bY
	}
	fw = ae
	fx = dp
	fy = ax
bZ:
	bb = cb
	bc = fw
	bd = fx
	be = Y
	bf = fy
	bg = cc
u:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(g == 16) != 0 {
		goto b0
	}
	R = bb
b1:
	mu = m.G1
	if mu == 0 {
		goto b2
	}
	cf = f
b3:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(g == 17) != 0 {
		goto b4
	}
	dq = c
b5:
	mA = m.G1
	mB = m.G1
	if mB != 0 {
		goto b6
	}
	fA = base.B2i32(R == 0)
b7:
	if fA != 0 {
		goto b8
	}
	fB = 1
b9:
	if fB != 0 {
		goto ca
	}
cb:
	mE = m.G1
	if mE == 0 {
		goto cc
	}
cd:
	m.StepsLeft = b
	return
G:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + -64
	fK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fU = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(y)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(y)+48))
	fX = *(*int32)(unsafe.Add(a, uint32(y)+52))
	fY = *(*int32)(unsafe.Add(a, uint32(y)+56))
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	f0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fL
	f = f0
	S = fM
	ag = fN
	aE = fO
	aa = fP
	du = fQ
	ah = fS
	ai = fR
	dv = fT
	aj = fU
	dw = fV
	cg = fW
	dx = fY
	dy = fX
	ak = fZ
	goto H
a:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = x
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = w
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - -64
	m.StepsLeft = b
	return
I:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	g = f7
	goto J
K:
	dz = m.G0
	dA = dz + -64
	m.G0 = dA
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ga = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	al = dz
	B = dA
	e = ga
	aF = 0
	am = f9
	goto L
M:
	dC = 0
	m.StepsLeft = b - 1
	gc = Fn2435(m, am, aE, dC)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		k = c
		l = f
		n = aE
		o = aa
		p = al
		q = ah
		r = ai
		s = aj
		t = e
		u = cg
		v = aF
		w = ak
		x = dC
		goto a
	}
	d = gc
	goto N
O:
	bh = aE
	goto P
Q:
	dD = ge
	goto R
S:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 1) != 0 {
		goto ce
	}
	dG = aF
cf:
	j = dG
	goto T
ce:
	dE = 0
	m.StepsLeft = b - 1
	gh = Fn2304(m, am, aa, dE, dE)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gi = m.G1
	if gi == dF {
		k = c
		l = f
		n = bh
		o = aa
		p = al
		q = ah
		r = ai
		s = aj
		t = e
		u = d
		v = aF
		w = ak
		x = dF
		goto a
	}
	dG = gh
	goto cf
U:
	if d != 0 {
		goto cg
	}
	dJ = aa
ch:
	bi = base.B2i32(S == 0)
	bj = dJ
	goto V
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	dH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(dH)+24))
	dI = gk - 1
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = dI
	dJ = dI
	goto ch
W:
	if bi != 0 {
		en = bi
		eo = bj
		bC = al
		bD = ah
		V = ai
		bE = aj
		G = ak
		goto aJ
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	ch = gm
	goto X
Y:
	if ch != 0 {
		ci = 0
		dK = ci
		dL = ci
		dM = ci
		goto Z
	}
	cB = 0
	ej = bj
	cC = al
	cD = ah
	ek = ai
	cE = aj
	cF = ak
	goto aH
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(T+gq))))
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = gs
	ao = gr
	goto ac
ad:
	m.StepsLeft = b - 1
	gu = Fn1677(m, bl, 52)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		k = c
		l = f
		n = an
		o = bl
		p = ao
		q = T
		r = cj
		s = ab
		t = e
		u = d
		v = j
		w = bk
		x = 2
		goto a
	}
	h = gu
	goto ae
af:
	bm = cj
	goto ag
ah:
	if bm != 0 {
		bq = ao
		br = bm
		aG = bk
		goto aq
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dP
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	gy = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(gy)
	gz = 76
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = *(*int32)(unsafe.Add(a, uint32(gA)+140))
	bn = dQ
	bo = base.B2i32(dP < dQ)
	goto ai
aj:
	if bo != 0 {
		dR = bn
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = bn
	bp = B + 32
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1718(m, c, 16968314, bp)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = c
		l = f
		n = an
		o = h
		p = ao
		q = T
		r = bp
		s = ab
		t = e
		u = d
		v = j
		w = bo
		x = 3
		goto a
	}
	goto am
ao:
	dS = ao + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(dS)
	dT = dS
	goto ap
ar:
	if an != 0 {
		ac = an
		goto av
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = gG
	goto as
at:
	dU = 0
	gI = m.G1
	if gI == 2 {
		goto ci
	}
	bt = bs
	aH = h
	cl = dU
cj:
	gQ = m.G1
	if gQ == 2 {
		goto ck
	}
	cm = dU
cl:
	gX = m.G1
	dV = 0
	if base.B2i32(gX == dV)|base.B2i32(cm == dV) != 0 {
		goto cm
	}
	I = cl
cn:
	g0 = m.G1
	if g0 == 0 {
		goto co
	}
cp:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(cm == 1) != 0 {
		goto cq
	}
cr:
	g3 = m.G1
	if g3 == 0 {
		goto cs
	}
ct:
	g4 = m.G1
	if g4 == 0 {
		goto cu
	}
v:
	g5 = m.G1
	if g5 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hf = m.G1
	if hf == 1 {
		k = c
		l = f
		n = bs
		o = h
		p = bq
		q = T
		r = br
		s = ab
		t = e
		u = d
		v = j
		w = aG
		x = 4
		goto a
	}
	cp = co
	goto au
ci:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 12
	gM = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	gO = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	bt = gN
	aH = gP
	cl = gO
	goto cj
w:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = dY
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = bt
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = dX
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 12
	co = 0
	goto c
ck:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	cm = gW
	goto cl
cm:
	m.StepsLeft = b - 1
	gY = Fn1677(m, bt, 72)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		dX = cl
		dY = 0
		goto w
	}
	I = gY
	goto cn
co:
	if I != 0 {
		goto ct
	}
	if aH == 0 {
		goto v
	}
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn1657(m, bt, aH)
	a = m.M
	b = m.StepsLeft
	dW = 1
	g2 = m.G1
	if g2 == dW {
		dX = I
		dY = dW
		goto w
	}
	goto cr
cs:
	co = I
	goto c
cu:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aH
	goto v
cv:
	co = I
	goto c
aw:
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	hi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cq = dZ
	aI = base.B2i32(dZ < hi)
	goto ax
ay:
	if aI != 0 {
		bw = ac
		bx = cq
		goto aC
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = hk
	goto az
aA:
	cr = 0
	hm = m.G1
	if hm == 2 {
		goto cw
	}
	J = aJ
	C = ac
	aL = h
	d0 = cr
	fD = 0
cx:
	hv = m.G1
	if hv == 2 {
		goto cy
	}
	bu = cr
cz:
	hC = m.G1
	if hC == 0 {
		goto cA
	}
	U = d0
	d2 = cr
cB:
	hE = m.G1
	if hE == 0 {
		goto cC
	}
	dr = fD
cD:
	hI = m.G1
	d3 = 0
	if base.B2i32(hI == d3)|base.B2i32(bu == d3) != 0 {
		goto cE
	}
	ap = U
cF:
	hL = m.G1
	if ap != 0 {
		goto cG
	}
	d4 = 1
cH:
	if d4 == 0 {
		aM = ap
		goto cI
	}
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bu == 1) != 0 {
		goto cJ
	}
cK:
	hO = m.G1
	hP = m.G1
	if hP != 0 {
		goto cL
	}
	bv = base.B2i32(aL == 0)
cM:
	if bv != 0 {
		goto cN
	}
	d6 = 1
cO:
	if d6 != 0 {
		goto cP
	}
cQ:
	hS = m.G1
	if hS == 0 {
		goto cR
	}
	cs = bv
	ct = ap
x:
	hT = m.G1
	if hT != 0 {
		goto cS
	}
	d7 = cs
cT:
	aM = d7
cI:
	hU = m.G1
	if hU == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h4 = m.G1
	if h4 == 1 {
		k = c
		l = f
		n = ac
		o = h
		p = aJ
		q = T
		r = aI
		s = ab
		t = e
		u = d
		v = j
		w = aG
		x = 5
		goto a
	}
	cz = cy
	goto aB
cw:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 24
	hq = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)))
	hs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	mO = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	J = hr
	C = hu
	aL = hs
	d0 = ht
	fD = mO
	goto cx
e:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cx
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = J
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cw
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = dr
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 24
	cy = 0
	goto d
cy:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bu = hB
	goto cz
cA:
	d1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d1 << 1
	hD = *(*int32)(unsafe.Add(a, uint32(J)+380))
	U = d1<<5 | 8
	d2 = base.B2i32(uint32(hD) <= uint32(C))
	goto cB
cC:
	if d2 != 0 {
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(J)+372))
	if uint32(hF) <= uint32(C) {
		goto cV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)+376))
	if uint32(C) < uint32(hG) {
		goto f
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(J)+334)))
	if uint32(U) <= uint32(hH) {
		cs = C
		ct = U
		goto x
	}
f:
	dr = base.I64_extend_i32_u(U)
	goto cD
cV:
	if 129 <= uint32(U) {
		goto f
	}
	cs = C
	ct = U
	goto x
cE:
	m.StepsLeft = b - 1
	hJ = Fn1678(m, J, C, dr)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		cv = C
		cw = U
		cx = 0
		goto e
	}
	ap = hJ
	goto cF
cG:
	d4 = hL
	goto cH
cJ:
	m.StepsLeft = b - 1
	Fn1857(m, J, C)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	hN = m.G1
	if hN == d5 {
		cv = C
		cw = ap
		cx = d5
		goto e
	}
	goto cK
cL:
	bv = C
	goto cM
cN:
	d6 = hO
	goto cO
cP:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bu == 2) != 0 {
		goto cW
	}
cX:
	goto cQ
cW:
	m.StepsLeft = b - 1
	Fn1657(m, J, aL)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		cv = bv
		cw = ap
		cx = 2
		goto e
	}
	goto cX
cR:
	cy = 0
	goto d
cS:
	d7 = ct
	goto cT
cU:
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8 + 1
	cu = aM + d8<<4
	*(*int32)(unsafe.Add(a, uint32(cu+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cu+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = aL
	cy = aM
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx + 1
	cA = bx<<4 + bw
	*(*int32)(unsafe.Add(a, uint32(cA+20))) = 0
	d9 = cA + 12
	*(*int64)(unsafe.Add(a, uint32(d9))) = 0
	ea = cA + 8
	*(*int32)(unsafe.Add(a, uint32(ea))) = h
	eb = ea
	ec = d9
	goto aE
aF:
	ed = T + 2
	bB = ab + 1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	ef = base.B2i32(uint32(bB) < uint32(ee))
	if uint32(bB) < uint32(ee) {
		an = by
		dN = ef
		dO = bz
		T = ed
		cj = bA
		ab = bB
		bk = aG
		goto aa
	}
	eg = ef
	eh = ed
	ei = bB
	goto aG
aI:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	h9 = base.B2i32(el == 1)
	if el == 1 {
		goto cY
	}
	em = 13
cZ:
	at = cB
	b2 = h9
	au = cC
	av = cD
	H = em
	aw = cE
	O = cF
	goto b
cY:
	em = 12
	goto cZ
aK:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	cG = ep
	aO = base.B2i32(ep != 2)
	goto aL
aM:
	if aO != 0 {
		cZ = cG
		eT = aO
		c0 = bC
		bU = bD
		aY = bE
		goto bk
	}
	ic = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if !(ic <= 0) {
		eq = 0
		er = eq
		es = eq
		goto aN
	}
	at = 0
	b2 = aO
	au = bC
	av = bD
	H = 12
	aw = bE
	O = G
	goto b
aP:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = ie
	goto aQ
aR:
	m.StepsLeft = b - 1
	ih = Fn1677(m, bG, 52)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		k = c
		l = f
		n = aq
		o = bG
		p = cH
		q = W
		r = V
		s = bF
		t = e
		u = d
		v = j
		w = G
		x = 6
		goto a
	}
	i = ih
	goto aS
aT:
	bH = cH
	goto aU
aV:
	if bH != 0 {
		bK = bH
		bL = bF
		goto a2
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = eu
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1
	il = 65535
	*(*uint16)(unsafe.Add(a, uint32(i)+34)) = uint16(il)
	im = 76
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(im)
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	ev = *(*int32)(unsafe.Add(a, uint32(in)+140))
	bI = base.B2i32(eu < ev)
	bJ = ev
	goto aW
aX:
	if bI != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1718(m, c, 16968314, B)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		k = c
		l = f
		n = aq
		o = i
		p = bI
		q = W
		r = V
		s = bJ
		t = e
		u = d
		v = j
		w = G
		x = 7
		goto a
	}
	goto q
a0:
	ew = W + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+32)) = uint16(ew)
	ex = ew
	goto a1
a3:
	if aq != 0 {
		ad = aq
		goto a7
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = it
	goto a4
a5:
	ey = 0
	iv = m.G1
	if iv == 2 {
		goto c0
	}
	bN = bM
	aP = i
	cJ = ey
c1:
	iD = m.G1
	if iD == 2 {
		goto c2
	}
	cK = ey
c3:
	iK = m.G1
	ez = 0
	if base.B2i32(iK == ez)|base.B2i32(cK == ez) != 0 {
		goto c4
	}
	K = cJ
c5:
	iN = m.G1
	if iN == 0 {
		goto c6
	}
c7:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(cK == 1) != 0 {
		goto c8
	}
c9:
	iQ = m.G1
	if iQ == 0 {
		goto da
	}
db:
	iR = m.G1
	if iR == 0 {
		goto dc
	}
y:
	iS = m.G1
	if iS == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i2 = m.G1
	if i2 == 1 {
		k = c
		l = f
		n = bM
		o = i
		p = bK
		q = W
		r = V
		s = bL
		t = e
		u = d
		v = j
		w = G
		x = 8
		goto a
	}
	cN = cM
	goto a6
c0:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 12
	iz = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(cI)))
	iB = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bN = iA
	aP = iC
	cJ = iB
	goto c1
z:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = eC
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bN
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = eB
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 12
	cM = 0
	goto g
c2:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	cK = iJ
	goto c3
c4:
	m.StepsLeft = b - 1
	iL = Fn1677(m, bN, 72)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		eB = cJ
		eC = 0
		goto z
	}
	K = iL
	goto c5
c6:
	if K != 0 {
		goto db
	}
	if aP == 0 {
		goto y
	}
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1657(m, bN, aP)
	a = m.M
	b = m.StepsLeft
	eA = 1
	iP = m.G1
	if iP == eA {
		eB = K
		eC = eA
		goto z
	}
	goto c9
da:
	cM = K
	goto g
dc:
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aP
	goto y
dd:
	cM = K
	goto g
a8:
	eD = *(*int32)(unsafe.Add(a, uint32(ad)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bO = base.B2i32(eD < i5)
	ar = eD
	goto a9
ba:
	if bO != 0 {
		bR = ad
		eN = bO
		goto be
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = i7
	goto bb
bc:
	cO = 0
	i9 = m.G1
	if i9 == 2 {
		goto de
	}
	L = aQ
	D = ad
	aS = i
	eE = cO
	fE = 0
df:
	ji = m.G1
	if ji == 2 {
		goto dg
	}
	bP = cO
dh:
	jp = m.G1
	if jp == 0 {
		goto di
	}
	X = eE
	eG = cO
dj:
	jr = m.G1
	if jr == 0 {
		goto dk
	}
	ds = fE
dl:
	jv = m.G1
	eH = 0
	if base.B2i32(jv == eH)|base.B2i32(bP == eH) != 0 {
		goto dm
	}
	as = X
dn:
	jy = m.G1
	if as != 0 {
		goto do
	}
	eI = 1
dp:
	if eI == 0 {
		aT = as
		goto dq
	}
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(bP == 1) != 0 {
		goto dr
	}
ds:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto dt
	}
	bQ = base.B2i32(aS == 0)
du:
	if bQ != 0 {
		goto dv
	}
	eK = 1
dw:
	if eK != 0 {
		goto dx
	}
dy:
	jF = m.G1
	if jF == 0 {
		goto dz
	}
	cP = bQ
	cQ = as
A:
	jG = m.G1
	if jG != 0 {
		goto dA
	}
	eL = cP
dB:
	aT = eL
dq:
	jH = m.G1
	if jH == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jR = m.G1
	if jR == 1 {
		k = c
		l = f
		n = ad
		o = i
		p = aQ
		q = W
		r = V
		s = ar
		t = e
		u = d
		v = j
		w = G
		x = 9
		goto a
	}
	cW = cV
	goto bd
de:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 24
	jd = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	mP = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	L = je
	D = jh
	aS = jf
	eE = jg
	fE = mP
	goto df
i:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = cU
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cT
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ds
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 24
	cV = 0
	goto h
dg:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	bP = jo
	goto dh
di:
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = eF << 1
	jq = *(*int32)(unsafe.Add(a, uint32(L)+380))
	X = eF<<5 | 8
	eG = base.B2i32(uint32(jq) <= uint32(D))
	goto dj
dk:
	if eG != 0 {
		goto j
	}
	js = *(*int32)(unsafe.Add(a, uint32(L)+372))
	if uint32(js) <= uint32(D) {
		goto dD
	}
	jt = *(*int32)(unsafe.Add(a, uint32(L)+376))
	if uint32(D) < uint32(jt) {
		goto j
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(L)+334)))
	if uint32(X) <= uint32(ju) {
		cP = D
		cQ = X
		goto A
	}
j:
	ds = base.I64_extend_i32_u(X)
	goto dl
dD:
	if 129 <= uint32(X) {
		goto j
	}
	cP = D
	cQ = X
	goto A
dm:
	m.StepsLeft = b - 1
	jw = Fn1678(m, L, D, ds)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		cS = D
		cT = X
		cU = 0
		goto i
	}
	as = jw
	goto dn
do:
	eI = jy
	goto dp
dr:
	m.StepsLeft = b - 1
	Fn1857(m, L, D)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	jA = m.G1
	if jA == eJ {
		cS = D
		cT = as
		cU = eJ
		goto i
	}
	goto ds
dt:
	bQ = D
	goto du
dv:
	eK = jB
	goto dw
dx:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(bP == 2) != 0 {
		goto dE
	}
dF:
	goto dy
dE:
	m.StepsLeft = b - 1
	Fn1657(m, L, aS)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		cS = bQ
		cT = as
		cU = 2
		goto i
	}
	goto dF
dz:
	cV = 0
	goto h
dA:
	eL = cQ
	goto dB
dC:
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM + 1
	cR = aT + eM<<4
	*(*int32)(unsafe.Add(a, uint32(cR+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cR+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = aS
	cV = aT
	goto h
bf:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar + 1
	bS = ar<<4 + bR
	*(*int32)(unsafe.Add(a, uint32(bS+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(bS+12))) = 0
	eO = bS + 8
	*(*int32)(unsafe.Add(a, uint32(eO))) = i
	eP = eO
	eQ = bS
	goto bg
bh:
	bT = W + 1
	eR = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	eS = base.B2i32(bT < eR)
	if bT < eR {
		aq = aV
		et = eS
		cH = aW
		W = bT
		bF = aX
		goto aO
	}
	cX = eS
	cY = bT
	goto bi
bj:
	at = aV
	b2 = cX
	au = aW
	av = cY
	H = 12
	aw = aX
	O = G
	goto b
bl:
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = jX
	aZ = base.B2i32(cZ == 1)
	goto bm
bn:
	m.StepsLeft = b - 1
	jZ = Fn1677(m, bV, 52)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		k = c
		l = f
		n = bV
		o = aZ
		p = c0
		q = bU
		r = V
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 10
		goto a
	}
	z = jZ
	goto bo
bp:
	bW = c0
	goto bq
br:
	if bW != 0 {
		bY = bW
		bZ = bU
		goto s
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(z))) = aD
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = c1
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	j3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(z)+34)) = uint16(j3)
	j4 = 76
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j5)+140))
	j6 = base.B2i32(c1 < a0)
	if c1 < a0 {
		bY = j6
		bZ = a0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a0
	bX = B + 16
	c2 = a0
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1718(m, c, 16968314, bX)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = c
		l = f
		n = z
		o = aZ
		p = bX
		q = c2
		r = V
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 11
		goto a
	}
	goto bu
bv:
	if aZ != 0 {
		goto dG
	}
	eU = 13
dH:
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = ka
	c3 = eU
	goto bw
dG:
	eU = 12
	goto dH
bx:
	eV = 0
	kc = m.G1
	if kc == 2 {
		goto dI
	}
	b1 = b0
	a1 = z
	c5 = eV
dJ:
	kk = m.G1
	if kk == 2 {
		goto dK
	}
	c6 = eV
dL:
	kr = m.G1
	eW = 0
	if base.B2i32(kr == eW)|base.B2i32(c6 == eW) != 0 {
		goto dM
	}
	N = c5
dN:
	ku = m.G1
	if ku == 0 {
		goto dO
	}
dP:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c6 == 1) != 0 {
		goto dQ
	}
dR:
	kx = m.G1
	if kx == 0 {
		goto dS
	}
dT:
	ky = m.G1
	if ky == 0 {
		goto dU
	}
B:
	kz = m.G1
	if kz == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kJ = m.G1
	if kJ == 1 {
		k = c
		l = f
		n = z
		o = b0
		p = bY
		q = bZ
		r = c3
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 12
		goto a
	}
	e0 = c8
	goto by
dI:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(c4)))
	ki = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	b1 = kh
	a1 = kj
	c5 = ki
	goto dJ
C:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eZ
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = b1
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = eY
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 12
	c8 = 0
	goto k
dK:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	c6 = kq
	goto dL
dM:
	m.StepsLeft = b - 1
	ks = Fn1677(m, b1, 72)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		eY = c5
		eZ = 0
		goto C
	}
	N = ks
	goto dN
dO:
	if N != 0 {
		goto dT
	}
	if a1 == 0 {
		goto B
	}
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn1657(m, b1, a1)
	a = m.M
	b = m.StepsLeft
	eX = 1
	kw = m.G1
	if kw == eX {
		eY = N
		eZ = eX
		goto C
	}
	goto dR
dS:
	c8 = N
	goto k
dU:
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a1
	goto B
dV:
	c8 = N
	goto k
bz:
	a2 = b2
	goto bA
bB:
	if a2 != 0 {
		bb = at
		bc = a2
		bd = au
		be = av
		bf = aw
		bg = e
		goto u
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if kM <= 0 {
		bb = at
		bc = a2
		bd = au
		be = av
		bf = aw
		bg = e
		goto u
	}
	e1 = ag + 8
	e2 = 0
	goto bC
bE:
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e7 = 0
	ay = e6
	b3 = e7
	az = base.B2i32(e6 == e7)
	goto bF
bG:
	e8 = kO
	goto bH
bI:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(g == 13) != 0 {
		goto dW
	}
	fa = b3
dX:
	Y = fa
	goto bJ
dW:
	e9 = 0
	m.StepsLeft = b - 1
	kQ = Fn2304(m, am, ay, e9, e9)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		k = c
		l = f
		n = a3
		o = ae
		p = ay
		q = b3
		r = H
		s = ax
		t = az
		u = d
		v = j
		w = O
		x = 13
		goto a
	}
	fa = kQ
	goto dX
bK:
	if a3 != 0 {
		af = a3
		goto bO
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = kT
	goto bL
bM:
	fb = 0
	kV = m.G1
	if kV == 2 {
		goto dY
	}
	b5 = b4
	a4 = Y
	da = fb
dZ:
	k3 = m.G1
	if k3 == 2 {
		goto d0
	}
	db = fb
d1:
	la = m.G1
	fc = 0
	if base.B2i32(la == fc)|base.B2i32(db == fc) != 0 {
		goto d2
	}
	P = da
d3:
	ld = m.G1
	if ld == 0 {
		goto d4
	}
d5:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(db == 1) != 0 {
		goto d6
	}
d7:
	lg = m.G1
	if lg == 0 {
		goto d8
	}
d9:
	lh = m.G1
	if lh == 0 {
		goto ea
	}
D:
	li = m.G1
	if li == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ls = m.G1
	if ls == 1 {
		k = c
		l = f
		n = b4
		o = ae
		p = ay
		q = Y
		r = H
		s = ax
		t = az
		u = d
		v = j
		w = O
		x = 14
		goto a
	}
	de = dd
	goto bN
dY:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	k1 = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	b5 = k0
	a4 = k2
	da = k1
	goto dZ
E:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ff
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 4
	lo = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = b5
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = fe
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 12
	dd = 0
	goto l
d0:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	db = k9
	goto d1
d2:
	m.StepsLeft = b - 1
	lb = Fn1677(m, b5, 72)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		fe = da
		ff = 0
		goto E
	}
	P = lb
	goto d3
d4:
	if P != 0 {
		goto d9
	}
	if a4 == 0 {
		goto D
	}
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn1657(m, b5, a4)
	a = m.M
	b = m.StepsLeft
	fd = 1
	lf = m.G1
	if lf == fd {
		fe = P
		ff = fd
		goto E
	}
	goto d7
d8:
	dd = P
	goto l
ea:
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a4
	goto D
eb:
	dd = P
	goto l
bP:
	fg = *(*int32)(unsafe.Add(a, uint32(af)))
	lv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	df = fg
	a5 = base.B2i32(fg < lv)
	goto bQ
bR:
	if a5 != 0 {
		b8 = af
		b9 = df
		goto bV
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = lx
	goto bS
bT:
	dg = 0
	lz = m.G1
	if lz == 2 {
		goto ec
	}
	Q = a6
	E = af
	a8 = Y
	fh = dg
	fF = 0
ed:
	lI = m.G1
	if lI == 2 {
		goto ee
	}
	b6 = dg
ef:
	lP = m.G1
	if lP == 0 {
		goto eg
	}
	Z = fh
	fj = dg
eh:
	lR = m.G1
	if lR == 0 {
		goto ei
	}
	dt = fF
ej:
	lV = m.G1
	fk = 0
	if base.B2i32(lV == fk)|base.B2i32(b6 == fk) != 0 {
		goto ek
	}
	aA = Z
el:
	lY = m.G1
	if aA != 0 {
		goto em
	}
	fl = 1
en:
	if fl == 0 {
		a9 = aA
		goto eo
	}
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(b6 == 1) != 0 {
		goto ep
	}
eq:
	l7 = m.G1
	l8 = m.G1
	if l8 != 0 {
		goto er
	}
	b7 = base.B2i32(a8 == 0)
es:
	if b7 != 0 {
		goto et
	}
	fn = 1
eu:
	if fn != 0 {
		goto ev
	}
ew:
	mb = m.G1
	if mb == 0 {
		goto ex
	}
	dh = b7
	di = aA
F:
	mc = m.G1
	if mc != 0 {
		goto ey
	}
	fo = dh
ez:
	a9 = fo
eo:
	md = m.G1
	if md == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mn = m.G1
	if mn == 1 {
		k = c
		l = f
		n = af
		o = ae
		p = a6
		q = Y
		r = H
		s = ax
		t = a5
		u = d
		v = j
		w = O
		x = 15
		goto a
	}
	do = dn
	goto bU
ec:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 24
	lD = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(a7)))
	lF = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	mQ = *(*int64)(unsafe.Add(a, uint32(a7)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = lE
	E = lH
	a8 = lF
	fh = lG
	fF = mQ
	goto ed
n:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = dm
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dl
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = dt
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 24
	dn = 0
	goto m
ee:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	b6 = lO
	goto ef
eg:
	fi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fi << 1
	lQ = *(*int32)(unsafe.Add(a, uint32(Q)+380))
	Z = fi<<5 | 8
	fj = base.B2i32(uint32(lQ) <= uint32(E))
	goto eh
ei:
	if fj != 0 {
		goto o
	}
	lS = *(*int32)(unsafe.Add(a, uint32(Q)+372))
	if uint32(lS) <= uint32(E) {
		goto eB
	}
	lT = *(*int32)(unsafe.Add(a, uint32(Q)+376))
	if uint32(E) < uint32(lT) {
		goto o
	}
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+334)))
	if uint32(Z) <= uint32(lU) {
		dh = E
		di = Z
		goto F
	}
o:
	dt = base.I64_extend_i32_u(Z)
	goto ej
eB:
	if 129 <= uint32(Z) {
		goto o
	}
	dh = E
	di = Z
	goto F
ek:
	m.StepsLeft = b - 1
	lW = Fn1678(m, Q, E, dt)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		dk = E
		dl = Z
		dm = 0
		goto n
	}
	aA = lW
	goto el
em:
	fl = lY
	goto en
ep:
	m.StepsLeft = b - 1
	Fn1857(m, Q, E)
	a = m.M
	b = m.StepsLeft
	fm = 1
	l6 = m.G1
	if l6 == fm {
		dk = E
		dl = aA
		dm = fm
		goto n
	}
	goto eq
er:
	b7 = E
	goto es
et:
	fn = l7
	goto eu
ev:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(b6 == 2) != 0 {
		goto eC
	}
eD:
	goto ew
eC:
	m.StepsLeft = b - 1
	Fn1657(m, Q, a8)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		dk = b7
		dl = aA
		dm = 2
		goto n
	}
	goto eD
ex:
	dn = 0
	goto m
ey:
	fo = di
	goto ez
eA:
	fp = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = fp + 1
	dj = a9 + fp<<4
	*(*int32)(unsafe.Add(a, uint32(dj+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(dj+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(dj+8))) = a8
	dn = a9
	goto m
bW:
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9 + 1
	ca = b9<<4 + b8
	*(*int32)(unsafe.Add(a, uint32(ca+20))) = 0
	fq = ca + 12
	*(*int64)(unsafe.Add(a, uint32(fq))) = 0
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = Y
	fr = ca
	fs = fq
	goto bX
bY:
	ft = ae + 16
	cd = ax + 1
	fu = *(*int32)(unsafe.Add(a, uint32(ag)))
	fv = base.B2i32(cd < fu)
	if cd < fu {
		a3 = cb
		ae = ft
		e3 = fv
		e4 = Y
		ax = cd
		e5 = cc
		goto bD
	}
	fw = ft
	fx = fv
	fy = cd
	goto bZ
b0:
	ce = 0
	m.StepsLeft = b - 1
	ms = Fn2237(m, c, bb, d, j, ce, ce, ce, 276955136, ce)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		k = c
		l = f
		n = bb
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 16
		goto a
	}
	R = ms
	goto b1
b2:
	if R != 0 {
		goto eE
	}
eF:
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = f
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 0
	if S != 0 {
		goto eG
	}
	fz = -1
eH:
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = fz
	cf = B + 36
	goto b3
eE:
	mv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = mv | 134217728
	goto eF
eG:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	fz = mw
	goto eH
b4:
	m.StepsLeft = b - 1
	my = Fn2233(m, c, R, cf)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		k = c
		l = cf
		n = R
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 17
		goto a
	}
	dq = my
	goto b5
b6:
	fA = dq
	goto b7
b8:
	fB = mA
	goto b9
ca:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(g == 18) != 0 {
		goto eI
	}
eJ:
	goto cb
eI:
	fC = 1
	m.StepsLeft = b - 1
	Fn2113(m, am, R, fC)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == fC {
		k = dq
		l = cf
		n = R
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 18
		goto a
	}
	goto eJ
cc:
	m.G0 = B - -64
	goto cd
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var cx, cy, cz, e7, cA, e8, cB, aZ, aB, Y, e9, cC, fa, cD, fb, fc int32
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
	eF = Fn2394(m, E, aq)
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
	eQ = Fn1677(m, E, W)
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
	eU = Fn1662(m, W)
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
	e3 = Fn1851(m, c, 76, 0, h, ay)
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
	cA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if an != 0 {
		goto a1
	}
	cB = 35
a2:
	aZ = cA
	aB = base.B2i32(cA < e8)
	Y = cB
	goto W
a1:
	cB = 31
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
	fb = Fn1851(m, c, Y, l, cD, cD)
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
	fj = Fn1851(m, c, 9, bB, bB, bB)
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
	fQ = Fn1851(m, N, a5, a6, a7, a8)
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
	c8 = 18706056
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
	gl = Fn1851(m, c, 95, l, ad, aj)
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
	gx = Fn2554(m, Q, O, X, F, an, i)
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
	gE = Fn1851(m, c, 81, ae, i, 0)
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
	g1 = Fn1851(m, c, 51, i, af, 0)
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
	aP = Fn2385(m, p)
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
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c0, c1, c2, c3, c4, aV, c5, c6, c7, S, ae, at, c8, c9, da int32
	var db, dc, dd, de, bF, df, dg, dh, bG, y, di, bH, aW, bI, bJ, dj int32
	var dk, bK, dl, dm, dn, do, dp, k, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, bL, bM, aX, c, e, bN, aY, T, aZ, dz, dA, dB, dC, dD, dE int32
	var dF, i, dG, dH, dI, U, a0, d, dJ, bO, bP, V, dK, bQ, dL, dM int32
	var a1, dN, dO, dP, bR, dQ, a2, bS, a3, a4, dR, au, af, W, dS, bT int32
	var a5, dT, bU, dU, dV, bV, av, f, dW, j, bW, bX, dX, dY, a6, dZ int32
	var d0, d1, bY, d2, bZ, a7, d3, z, d4, d5, d6, a8, b0, b1, d7, b2 int32
	var b3, d8, b4, d9, a9, b5, b6, aw, ba, bb, bc, ea, b7, eb, ax, ag int32
	var E, g, ec, ed, ah, ee, b8, ai, ef, b9, eg, ca, ay, az, X, eh int32
	var cb, ei, ej, ek, el, cc, O, em, aj, en, cd, eo, ep, eq, h, er int32
	var ce, Y, aA, es, cf, et, eu, ev, cg, ew, bd, aB, ex, ey, ez, be int32
	var eA, ch, bf, Z, ak, P, ci, bg, bh, bi, eB, cj, aC, ck, F, cl int32
	var cm, cn, co, bj, G, cp, cq, bk, bl, bm, aD, aE, eC, aF, cr, cs int32
	var ct, Q, al, aG, aH, am, an, ao, eD, eE, aa, ap, ab, l, R, A int32
	var B, eF, aI, eG, aJ, cu, aK, bn, eH, eI, bo, bp, eJ, cv, eK, n int32
	var aL, aM, eL, H, eM, eN, eO, cw, bq, eP, eQ, eR, aq, eS, cx, cy int32
	var br, bs, eT, eU, eV, I, eW, cz, eX, aN, bt, eY, eZ, e0, bu, e1 int32
	var e2, e3, cA, aO, e4, cB, cC, cD, ar, J, aP, as, e5, bv, e6, bw int32
	var aQ, e7, e8, bx, e9, cE, fa, ac, cF, cG, by, cH, cI, cJ, cK, fb int32
	var bz, fc, cL, cM, bA, cN, cO, fd, cP, fe, cQ, K, cR, ff, fg, cS int32
	var cT, fh, fi, cU, fj, fk, fl, cV, fm, cW, aR, fn, o, p, q, r int32
	var s, t, u, v, fo, fp, fq, fr, fs, ft, w, fu, fv, fw, aS, fx int32
	var cX, fy, fz, fA, fB, fC, fD, fE, bB, fF, fG, fH int32
	var fI, C, cY, fJ, bC, bD, fK, cZ, bE, D, aT, L, ad, aU, x int64
	_, _, _ = eO, eQ, e3
	N = 0
	c0 = m.G1
	if c0 == 2 {
		goto o
	}
	S = l0
	ae = l1
	at = l2
p:
	c8 = m.G1
	if c8 == 2 {
		goto q
	}
	bF = N
r:
	df = m.G1
	if df == 0 {
		goto s
	}
t:
	dk = m.G1
	bK = 0
	if base.B2i32(dk == bK)|base.B2i32(bF == bK) != 0 {
		goto u
	}
	cX = S
v:
	fy = m.G1
	if fy == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	S = c5
	ae = c6
	at = c7
	goto p
x:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = S
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = at
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	m.StepsLeft = b
	return 0
q:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bF = de
	goto r
s:
	dg = *(*int32)(unsafe.Add(a, uint32(S)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(S)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(dg+(dh-1)&ae<<2)))
	if bG != 0 {
		goto y
	}
z:
	if at != 0 {
		goto t
	}
	m.StepsLeft = b
	return 0
A:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aW != 0 {
		goto B
	}
	m.StepsLeft = b
	return y + 8
y:
	y = bG
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if di == ae {
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bH != 0 {
		y = bH
		goto C
	}
	goto z
B:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	*(*int32)(unsafe.Add(a, uint32(bJ)+44)) = dj - 1
	m.StepsLeft = b
	return y + 8
u:
	dl = m.G1
	if dl == 2 {
		goto D
	}
	bL = N
	bM = N
	aX = 0
	c = S
	e = at
	bN = N
	aY = N
	T = ae
	aZ = N
	C = 0
E:
	dz = m.G1
	if dz == 2 {
		goto F
	}
	i = N
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	U = bL
	a0 = bM
	d = bN
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	au = a0
	af = aX
	W = aY
K:
	dS = m.G1
	if au != 0 {
		goto L
	}
	bT = 1
M:
	a5 = 0
	dT = m.G1
	if base.B2i32(dT == a5)|base.B2i32(i == a5) != 0 {
		goto N
	}
	bU = a5
O:
	if bU != 0 {
		goto P
	}
Q:
	dV = m.G1
	if dV == 0 {
		goto R
	}
	av = au
	f = aZ
S:
	dW = m.G1
	if dW == 0 {
		goto T
	}
	aw = U
	ba = av
	bb = af
	bc = W
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 1) != 0 {
		goto V
	}
W:
	ax = aw
	ag = ba
	E = bb
	g = bc
d:
	ec = m.G1
	if ec == 0 {
		goto X
	}
	ah = ax
Y:
	ee = m.G1
	if ee == 0 {
		goto Z
	}
	ay = ah
	az = ag
	X = E
aa:
	eh = m.G1
	if X != 0 {
		goto ab
	}
	cb = 1
ac:
	if cb != 0 {
		goto ad
	}
	O = ay
ae:
	em = m.G1
	if em == 0 {
		goto af
	}
	aj = az
	D = C
ag:
	en = m.G1
	if aj != 0 {
		goto ah
	}
	cd = 1
ai:
	if cd == 0 {
		bl = O
		bm = aj
		aD = X
		aE = e
		goto i
	}
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(i == 3) != 0 {
		goto aj
	}
	h = X
ak:
	er = m.G1
	if er == 0 {
		goto al
	}
	Y = O
	aA = aj
am:
	es = m.G1
	if aA != 0 {
		goto an
	}
	cf = 1
ao:
	if cf != 0 {
		goto ap
	}
aq:
	ev = m.G1
	if ev == 0 {
		goto ar
	}
	bd = aA
	aB = e
as:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 5) != 0 {
		goto at
	}
	be = Y
au:
	eA = m.G1
	if eA == 0 {
		goto av
	}
	bl = be
	bm = bd
	aD = h
	aE = aB
i:
	eC = m.G1
	if eC == 0 {
		goto aw
	}
	cs = bl
	ct = bm
ax:
	Q = cs
	al = ct
	aG = aD
	aH = aE
	am = d
	an = g
	ao = f
	aT = D
e:
	eD = m.G1
	if eD == 0 {
		goto ay
	}
	aa = Q
	ap = al
	ab = aG
	l = aH
	R = am
	A = an
	B = ao
	L = aT
b:
	eF = m.G1
	if eF != 0 {
		goto az
	}
	aI = base.B2i32(l != 1)
aA:
	eG = m.G1
	if eG == 0 {
		goto aB
	}
	aK = aa
	bn = aI
aC:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 6) != 0 {
		goto aD
	}
aE:
	bo = aK
	bp = bn
j:
	eJ = m.G1
	if eJ == 0 {
		goto aF
	}
	n = bo
	aL = bp
	aM = ab
aG:
	eL = m.G1
	if eL == 0 {
		goto aH
	}
	br = aM
	bs = R
	ad = L
aI:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(i == 7) != 0 {
		goto aJ
	}
	I = br
aK:
	eW = m.G1
	if eW == 0 {
		goto aL
	}
	aN = aL
	bt = bs
aM:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(i == 8) != 0 {
		goto aN
	}
	bu = aN
aO:
	e1 = m.G1
	if e1 == 0 {
		goto aP
	}
	cB = n
	cC = bu
	cD = bt
aQ:
	ar = cB
	J = cC
	aP = I
	as = cD
	aU = ad
f:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	bv = base.B2i32(l != 1)
aS:
	e6 = m.G1
	if e6 == 0 {
		goto aT
	}
	aQ = ar
aU:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(i == 9) != 0 {
		goto aV
	}
aW:
	bx = aQ
k:
	e9 = m.G1
	if e9 == 0 {
		goto aX
	}
	cG = bx
aY:
	by = cG
	cH = J
	cI = as
	cJ = A
	cK = B
aZ:
	fb = m.G1
	if fb == 0 {
		goto a0
	}
	cL = by
	cM = cH
	bA = cI
	cN = cJ
	cO = cK
a1:
	fd = m.G1
	if fd == 0 {
		goto a2
	}
	cQ = cM
a3:
	K = cL
	cR = cQ
a4:
	ff = m.G1
	if ff == 0 {
		goto a5
	}
	cW = cR
a6:
	aR = cW
g:
	fn = m.G1
	if fn == 0 {
		aS = aR
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fx = m.G1
	if fx == 1 {
		goto x
	}
	cX = aS
	goto v
D:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 44
	dp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	du = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fI = *(*int64)(unsafe.Add(a, uint32(k)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bL = dt
	bM = ds
	aX = dy
	c = dq
	e = dr
	bN = du
	aY = dv
	T = dx
	aZ = dw
	C = fI
	goto E
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = v
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = u
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 44
	aS = 0
	goto c
F:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	i = dF
	goto G
H:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	U = dH
	a0 = base.B2i32(e != 1)
	d = dI
	goto I
J:
	if a0 != 0 {
		a3 = aX
		a4 = aY
		goto h
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = U - bP
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(dK) <= uint32(V) {
		aR = bO
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dL = base.B2i32(uint32(bQ) <= uint32(V))
	if uint32(bQ) <= uint32(V) {
		aR = bO
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, _consts[54]))
	if dM == 0 {
		bR = dL
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[55]))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 < dN+dO {
		bR = a1
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, _consts[56]))
	a2 = a1
	bS = dP
a7:
	if bS == 0 {
		a3 = V
		a4 = a2
		goto h
	}
	if uint32(V) <= uint32(bP) {
		a3 = V
		a4 = a2
		goto h
	}
	aS = 0
	goto c
h:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	au = base.B2i32(uint32(U) < uint32(dR))
	af = a3
	W = a4
	goto K
l:
	dQ = *(*int32)(unsafe.Add(a, _consts[57]))
	a2 = bR
	bS = dQ
	goto a7
L:
	bT = dS
	goto M
N:
	bU = bT
	goto O
P:
	m.StepsLeft = b - 1
	Fn2757(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = U
		p = au
		q = af
		r = e
		s = d
		t = W
		u = aZ
		x = C
		v = 0
		goto a
	}
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = base.B2i32(bV == 0)
	f = bV
	goto S
T:
	if av != 0 {
		ax = U
		ag = av
		E = af
		g = W
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if bW != 0 {
		ax = j
		ag = bW
		E = af
		g = W
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(dX+1) < uint32(bX) {
		goto a8
	}
a9:
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+56))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	a8 = d4 + d5&(d6-1)<<2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	b1 = b0 + 16
	if j != b0 {
		a8 = b1
		goto ba
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = b3
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = d8 - b4
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = d9 - b4
	*(*int32)(unsafe.Add(a, uint32(b3)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b6 = base.B2i32(a9 == b5)
	if a9 == b5 {
		cL = j
		cM = b6
		bA = d
		cN = z
		cO = f
		goto a1
	}
	aw = j
	ba = b6
	bb = a9
	bc = z
	goto U
a8:
	dY = *(*int32)(unsafe.Add(a, _consts[54]))
	if dY == 0 {
		bY = bX
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[55]))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 < dZ+d0 {
		bY = a6
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[56]))
	bZ = a6
	a7 = d1
bb:
	d3 = base.B2i32(a7 == 0)
	if a7 == 0 {
		ax = j
		ag = d3
		E = bZ
		g = W
		goto d
	}
	goto a9
m:
	d2 = *(*int32)(unsafe.Add(a, _consts[57]))
	bZ = bY
	a7 = d2
	goto bb
V:
	m.StepsLeft = b - 1
	Fn2764(m, aw)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eb = m.G1
	if eb == b7 {
		o = aw
		p = ba
		q = bb
		r = e
		s = d
		t = bc
		u = f
		x = C
		v = b7
		goto a
	}
	goto W
X:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ah = ed
	goto Y
Z:
	if ah != 0 {
		Q = ah
		al = ag
		aG = E
		aH = e
		am = d
		an = g
		ao = f
		aT = C
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b8 != 0 {
		aa = ah
		ap = b8
		ab = E
		l = e
		R = d
		A = g
		B = f
		L = C
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[58]))
	ef = base.B2i32(ai == 0)
	if ai == 0 {
		aa = ai
		ap = ef
		ab = E
		l = e
		R = d
		A = g
		B = f
		L = C
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eg = base.B2i32(uint32(b9) < 3)
	if uint32(b9) < 3 {
		aa = ai
		ap = eg
		ab = E
		l = e
		R = d
		A = g
		B = f
		L = C
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, _consts[59]))
	ay = ai
	az = ca
	X = base.B2i32(ca == 0)
	goto aa
ab:
	cb = eh
	goto ac
ad:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 2) != 0 {
		goto bc
	}
bd:
	ek = m.G1
	if ek != 0 {
		goto be
	}
	el = *(*int32)(unsafe.Add(a, _consts[58]))
	cc = el
bf:
	O = cc
	goto ae
bc:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		o = ay
		p = az
		q = X
		r = e
		s = d
		t = g
		u = f
		x = C
		v = 2
		goto a
	}
	goto bd
be:
	cc = ay
	goto bf
af:
	if 0 < O {
		goto bg
	}
	fJ = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	bC = fJ
	bD = 0 - base.I64_extend_i32_s(O)<<10
bh:
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	cZ = fK * bC
	if bD < cZ {
		goto bi
	}
	bE = cZ
bj:
	aj = base.B2i32(bE < bC)
	D = bE
	goto ag
bg:
	cY = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	bC = cY
	bD = cY * base.I64_extend_i32_u(O)
	goto bh
bi:
	bE = bD
	goto bj
ah:
	cd = en
	goto ai
aj:
	m.StepsLeft = b - 1
	ep = Fn1662(m, D)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		o = O
		p = aj
		q = X
		r = e
		s = d
		t = g
		u = f
		x = D
		v = 3
		goto a
	}
	h = ep
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	ce = *(*int32)(unsafe.Add(a, _consts[60]))
	Y = ce
	aA = base.B2i32(ce == 0)
	goto am
an:
	cf = es
	goto ao
ap:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(i == 4) != 0 {
		goto bk
	}
bl:
	goto aq
bk:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		o = Y
		p = aA
		q = h
		r = e
		s = d
		t = g
		u = f
		x = D
		v = 4
		goto a
	}
	goto bl
ar:
	cg = base.B2i32(h == 0)
	if h == 0 {
		bl = Y
		bm = cg
		aD = h
		aE = e
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = cg
	aB = ew
	goto as
at:
	m.StepsLeft = b - 1
	ey = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		o = Y
		p = bd
		q = h
		r = aB
		s = d
		t = g
		u = f
		x = D
		v = 5
		goto a
	}
	be = ey
	goto au
av:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = base.I32_div_s(be, Z)
	if ak&1 == 0 {
		goto bm
	}
	P = bf + h
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ch
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = P + 32
	bg = P
	bh = h + Z
	bi = ak - ci
bn:
	eB = base.B2i32(ak == 1)
	if ak == 1 {
		Q = bg
		al = eB
		aG = bh
		aH = Z
		am = bi
		an = g
		ao = f
		aT = D
		goto e
	}
	cj = bg
	aC = bh
	ck = bi
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = bf + aC
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	cm = 32
	cn = F + cm
	*(*int32)(unsafe.Add(a, uint32(F+12))) = cn
	co = 0
	*(*int32)(unsafe.Add(a, uint32(F+28))) = co
	*(*int32)(unsafe.Add(a, uint32(F+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aC
	bj = aC + Z
	G = bf + bj
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	cp = G + cm
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bj
	cq = bj + Z
	bk = ck - 2
	if bk != 0 {
		cj = G
		aC = cq
		ck = bk
		goto bo
	}
	Q = G
	al = F
	aG = cq
	aH = Z
	am = bk
	an = cp
	ao = cn
	aT = D
	goto e
bm:
	bg = ch
	bh = h
	bi = ak
	goto bn
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cr = base.B2i32(aF == 0)
	if aF == 0 {
		aa = aF
		ap = cr
		ab = aD
		l = aE
		R = d
		A = g
		B = f
		L = D
		goto b
	}
	cs = aF
	ct = cr
	goto ax
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	by = Q
	cH = al
	cI = am
	cJ = an
	cK = ao
	goto aZ
az:
	aI = ap
	goto aA
aB:
	if aI != 0 {
		bo = aa
		bp = aI
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	cu = base.B2i32(aJ == 0)
	if aJ == 0 {
		bo = aJ
		bp = cu
		goto j
	}
	aK = aJ
	bn = cu
	goto aC
aD:
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = aK
		p = bn
		q = ab
		r = l
		s = R
		t = A
		u = B
		x = L
		v = 6
		goto a
	}
	goto aE
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eK = *(*int32)(unsafe.Add(a, _consts[55]))
	n = cv
	aL = 0
	aM = base.B2i32(eK < cv)
	goto aG
aH:
	if aM != 0 {
		cx = aM
		cy = R
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[61]))
	eM = base.B2i32(H == 0)
	if H == 0 {
		cx = H
		cy = eM
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, _consts[61])) = eN
	eO = 18706012
	cw = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cw - 1
	bq = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[56])) = base.B2i32(cw <= bq)
	eP = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(eP) < uint32(n) {
		goto bp
	}
bq:
	eQ = 18705644
	eR = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = eR + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = aq
	eS = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(aq) <= uint32(eS) {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = aq
	ar = aq
	J = H
	aP = H
	as = bq
	aU = L
	goto f
n:
	br = cx
	bs = cy
	ad = base.I64_extend_i32_s(n)
	goto aI
bp:
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	goto bq
br:
	ar = aq
	J = H
	aP = H
	as = bq
	aU = L
	goto f
aJ:
	m.StepsLeft = b - 1
	eU = Fn1662(m, ad)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		o = n
		p = aL
		q = br
		r = l
		s = bs
		t = A
		u = B
		x = ad
		v = 7
		goto a
	}
	I = eU
	goto aK
aL:
	cz = base.B2i32(I == 0)
	if I == 0 {
		ar = n
		J = aL
		aP = I
		as = cz
		aU = ad
		goto f
	}
	eX = *(*int32)(unsafe.Add(a, _consts[39]))
	aN = eX
	bt = cz
	goto aM
aN:
	m.StepsLeft = b - 1
	eZ = m.T0[aN].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		o = n
		p = aN
		q = I
		r = l
		s = bt
		t = A
		u = B
		x = ad
		v = 8
		goto a
	}
	bu = eZ
	goto aO
aP:
	e2 = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(e2) < uint32(n) {
		goto bs
	}
bt:
	e3 = 18705648
	cA = *(*int32)(unsafe.Add(a, _consts[67]))
	aO = cA + bu
	*(*int32)(unsafe.Add(a, _consts[67])) = aO
	e4 = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(e4) < uint32(aO) {
		goto bu
	}
bv:
	cB = aO
	cC = I
	cD = cA
	goto aQ
bs:
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[68])) = aO
	goto bv
aR:
	bv = l
	goto aS
aT:
	if bv != 0 {
		bx = ar
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, _consts[60]))
	if bw == 0 {
		bx = bw
		goto k
	}
	aQ = bw
	goto aU
aV:
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		o = aQ
		p = J
		q = aP
		r = bv
		s = as
		t = A
		u = B
		x = aU
		v = 9
		goto a
	}
	goto aW
aX:
	cE = 0
	if J == cE {
		aS = cE
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = J + fa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = J
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ac + 32
	cG = ac
	goto aY
a0:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = fc + 1
	K = by
	cR = bz
	goto a4
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = cP + (cO - fe)
	cQ = cP
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c
	fg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cS = 1
	cT = (fg - cS) & T << 2
	fh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fi = *(*int32)(unsafe.Add(a, uint32(cT+fh)))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = fi
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = cU
	fj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cU
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = T
	fk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fk + cS
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cT+fl))) = K
	cV = K + 8
	fm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(T) <= uint32(fm) {
		aR = cV
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	cW = cV
	goto a6
w:
	m.StepsLeft = b
	return cX
}
func Fn2768(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, c6, c7, c8, c9, da, C, db, dc, dd, de, df, dg, dh, k, O int32
	var bM, bN, z, n, o, di, dj, dk, dl, dm, dn, do, d, dp, dq, bO int32
	var dr, P, l, ds, bP, dt, bQ, du, dv, ae, dw, dx, a7, dy, dz, af int32
	var dA, dB, ag, dC, dD, bR, dE, Q, dF, dG, dH, ah, dI, dJ, dK, D int32
	var dL, dM, ai, dN, dO, dP, a8, dQ, dR, dS, a9, dT, dU, dV, G, bS int32
	var bT, aj, bU, dW, dX, ak, dY, dZ, d0, al, d1, am, b, A, d2, an int32
	var d3, d4, d5, d6, d7, d8, d9, bV, ba, ea, eb, ec, bW, ed, ee, R int32
	var ef, bX, eg, ao, eh, ei, ej, ek, el, bY, em, en, r, ap, eo, ep int32
	var eq, er, es, et, eu, bZ, ev, ew, aq, b0, ex, ey, b1, ar, ez, b2 int32
	var eA, bb, bc, bd, eB, b3, eC, eD, b4, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, b5, eM, eN, eO, be, eP, E, eQ, b6, bf, eR, eS, eT, bg, bh int32
	var eU, eV, as, at, eW, b7, eX, eY, au, eZ, e0, av, aw, e1, b8, e2 int32
	var e3, ax, e4, e5, ay, S, e6, b9, e7, e8, az, e9, fa, aA, fb, ca int32
	var fc, fd, bi, fe, cb, T, U, ff, fg, aB, aC, V, W, fh, fi, fj int32
	var aD, fk, fl, fm, aE, aF, X, H, fn, fo, fp, aG, fq, fr, fs, aH int32
	var aI, aJ, ft, fu, fv, bj, fw, cc, aK, p, s, t, fx, fy, aL, fz int32
	var fA, fB, Y, fC, cd, fD, fE, fF, ce, fG, fH, Z, fI, cf, fJ, aM int32
	var fK, fL, fM, fN, fO, cg, fP, fQ, u, aN, fR, fS, fT, fU, fV, fW int32
	var fX, ch, fY, fZ, aO, ci, f0, f1, cj, aP, f2, ck, f3, bk, bl, bm int32
	var f4, cl, f5, f6, cm, f7, f8, f9, ga, gb, gc, gd, ge, cn, gf, gg int32
	var gh, bn, gi, aQ, gj, co, bo, gk, bp, aa, gl, gm, I, gn, gp, gq int32
	var bq, gr, gs, gt, gu, gv, cp, gw, gx, v, aR, gy, gz, gA, gB, gC int32
	var gD, gE, cq, gF, gG, aS, cr, gH, gI, cs, aT, gJ, ct, gK, br, bs int32
	var bt, gL, cu, gM, gN, cv, gO, gP, gQ, gR, gS, gT, gU, gV, cw, gW int32
	var gX, gY, bu, gZ, aU, g0, cx, bv, g1, J, g2, g3, K, g4, g5, g6 int32
	var bw, g7, g8, g9, ha, hb, cy, hc, hd, w, aV, he, hf, hg, hh, hi int32
	var hj, hk, cz, hl, hm, aW, cA, hn, ho, cB, aX, hp, cC, hq, bx, by int32
	var bz, hr, cD, hs, ht, cE, hu, hv, hw, hx, hy, hz, hA, hB, cF, hC int32
	var hD, hE, bA, hF, aY, hG, cG, bB, hH, ab, hI, hJ, L, hK, hL, hM int32
	var bC, hN, hO, hP, hQ, hR, cH, hS, hT, x, aZ, hU, hV, hW, hX, hY int32
	var hZ, h0, cI, h1, h2, a0, cJ, h3, h4, cK, a1, h5, cL, h6, bD, bE int32
	var bF, h7, cM, h8, h9, cN, ia, ib, ic, id, ie, ig, ih, ii, cO, ij int32
	var ik, il, bG, im, a2, in, cP, cQ, io, ac, ip, cR, ad, iq, ir, a3 int32
	var is, it, iu, bH, iv, iw, ix, iy, iz, cS, iA, iB, y, a4, iC, iD int32
	var iE, iF, iG, iH, iI, cT, iJ, iK, a5, cU, iL, iM, cV, a6, iN, cW int32
	var iO, bI, bJ, bK, iP, cX, iQ, iR, cY, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, cZ, i0, i1, i2, bL, i3, c0, q, i4, e, f, g, h, i, j int32
	var i5, i6, i7, i8, i9, ja, F, jb, jc, jd int32
	var c1, c2, c3, c4, N, je, jf, jg, jh, ji, c5, jj, jk int64
	_, _ = dR, dU
	B = 0
	c6 = m.G1
	if c6 == 2 {
		goto u
	}
	k = l0
	O = B
	bM = B
	bN = B
	z = B
	n = B
	o = B
v:
	di = m.G1
	if di == 2 {
		goto w
	}
	d = B
x:
	dp = m.G1
	if dp == 0 {
		goto y
	}
	P = bM
	l = bN
z:
	ds = m.G1
	if P != 0 {
		goto A
	}
	bP = 1
B:
	if bP == 0 {
		a7 = P
		goto l
	}
	dt = m.G1
	bQ = 0
	if base.B2i32(dt == bQ)|base.B2i32(d == bQ) != 0 {
		goto C
	}
	ae = P
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	a7 = ae
l:
	dy = m.G1
	if dy == 0 {
		goto F
	}
	af = a7
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	ag = af
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	Q = ag
K:
	dF = m.G1
	if dF == 0 {
		goto L
	}
	ah = O
M:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	D = Q
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	ai = ah
Q:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	a8 = ai
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	aj = a8
	bU = D
U:
	dW = m.G1
	if dW == 0 {
		goto V
	}
	ak = bU
W:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	al = ak
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	am = aj
	b = al
	A = z
c:
	d2 = m.G1
	if d2 == 0 {
		goto aa
	}
	an = am
ab:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	ba = an
af:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	bW = ba
ah:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	R = bW
aj:
	ef = m.G1
	if R != 0 {
		goto ak
	}
	bX = 1
al:
	if bX == 0 {
		bg = R
		bh = A
		goto m
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 7) != 0 {
		goto am
	}
	E = R
an:
	eQ = m.G1
	if eQ == 0 {
		goto ao
	}
	bf = A
ap:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 8) != 0 {
		goto aq
	}
ar:
	eT = m.G1
	if eT == 0 {
		q = E
		goto b
	}
	bg = E
	bh = bf
m:
	eU = m.G1
	if eU == 0 {
		goto as
	}
	as = bg
	at = bh
at:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 9) != 0 {
		goto au
	}
	au = as
av:
	eZ = m.G1
	if eZ == 0 {
		goto aw
	}
	av = au
	aw = at
ax:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 10) != 0 {
		goto ay
	}
	ax = av
az:
	e4 = m.G1
	if e4 == 0 {
		goto aA
	}
	ay = ax
	S = aw
aB:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
	az = ay
aD:
	e9 = m.G1
	if e9 == 0 {
		goto aE
	}
	aA = az
aF:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 12) != 0 {
		goto aG
	}
	bi = aA
aH:
	fe = m.G1
	if fe != 0 {
		goto aI
	}
	cb = base.B2i32(bi == 0)
aJ:
	T = bi
	U = cb
d:
	ff = m.G1
	if ff == 0 {
		goto aK
	}
	aB = T
	aC = U
	V = n
	W = o
aL:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	aD = aB
aN:
	fk = m.G1
	if fk == 0 {
		goto aO
	}
	aE = aD
	aF = aC
	X = V
	H = W
aP:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	aG = aE
aR:
	fq = m.G1
	if fq == 0 {
		goto aS
	}
	aH = aG
	aI = aF
	aJ = X
aT:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	bj = aH
aV:
	fw = m.G1
	if fw != 0 {
		goto aW
	}
	cc = base.B2i32(bj == 0)
aX:
	aK = bj
	p = cc
	s = aJ
	t = H
n:
	fx = m.G1
	if fx == 0 {
		goto aY
	}
	aL = aK
aZ:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 16) != 0 {
		goto a0
	}
	Y = aL
a1:
	fC = m.G1
	if Y != 0 {
		goto a2
	}
	cd = 1
a3:
	if cd == 0 {
		q = Y
		goto b
	}
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 17) != 0 {
		goto a4
	}
	ce = Y
a5:
	fG = m.G1
	if fG == 0 {
		goto a6
	}
	Z = ce
a7:
	fI = m.G1
	if Z != 0 {
		goto a8
	}
	cf = 1
a9:
	if cf != 0 {
		goto ba
	}
	bo = Z
bb:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 19) != 0 {
		goto bc
	}
	I = bo
bd:
	gn = m.G1
	if gn|I == 0 {
		goto be
	}
bf:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 20) != 0 {
		goto bg
	}
	aU = I
bh:
	g0 = m.G1
	if aU != 0 {
		goto bi
	}
	cx = 1
bj:
	if cx == 0 {
		q = aU
		goto b
	}
	bv = aU
bk:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(d == 21) != 0 {
		goto bl
	}
	K = bv
bm:
	g4 = m.G1
	if g4|K == 0 {
		goto bn
	}
bo:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 22) != 0 {
		goto bp
	}
	aY = K
bq:
	hG = m.G1
	if aY != 0 {
		goto br
	}
	cG = 1
bs:
	if cG == 0 {
		q = aY
		goto b
	}
	bB = aY
bt:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(d == 23) != 0 {
		goto bu
	}
	L = bB
bv:
	hK = m.G1
	if hK|L == 0 {
		goto bw
	}
bx:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 24) != 0 {
		goto by
	}
	a2 = L
bz:
	in = m.G1
	if a2 != 0 {
		goto bA
	}
	cP = 1
bB:
	if cP == 0 {
		q = a2
		goto b
	}
	cQ = a2
bC:
	io = m.G1
	if io != 0 {
		goto bD
	}
	ac = 0
bE:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(d == 25) != 0 {
		goto bF
	}
	a3 = b
bG:
	is = m.G1
	if is|a3 == 0 {
		goto bH
	}
bI:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(d == 26) != 0 {
		goto bJ
	}
	c0 = ac
bK:
	q = c0
b:
	i4 = m.G1
	if i4 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 28
	da = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	de = *(*int32)(unsafe.Add(a, uint32(C)+16))
	df = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = db
	O = dh
	bM = dc
	bN = dd
	z = de
	n = df
	o = dg
	goto v
a:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = j
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = i
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 28
	m.StepsLeft = c
	return 0
w:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	d = do
	goto x
y:
	dq = m.G0
	bO = dq + -64
	m.G0 = bO
	dr = *(*int32)(unsafe.Add(a, _consts[35]))
	P = dr
	l = bO
	goto z
A:
	bP = ds
	goto B
C:
	m.StepsLeft = c - 1
	du = Fn1661(m)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		e = O
		f = P
		g = z
		h = n
		i = o
		j = 0
		goto a
	}
	ae = du
	goto D
E:
	dx = base.B2i32(ae == 0)
	if ae == 0 {
		a7 = dx
		goto l
	}
	q = 7
	goto b
F:
	dz = *(*int32)(unsafe.Add(a, _consts[38]))
	af = base.B2i32(dz == 0)
	goto G
H:
	if af != 0 {
		aj = O
		bU = af
		goto U
	}
	dB = *(*int32)(unsafe.Add(a, _consts[70]))
	ag = dB
	goto I
J:
	m.StepsLeft = c - 1
	dD = m.T0[ag].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	c = m.StepsLeft
	bR = 1
	dE = m.G1
	if dE == bR {
		e = O
		f = ag
		g = z
		h = n
		i = o
		j = bR
		goto a
	}
	Q = dD
	goto K
L:
	dG = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(dG) <= 71 {
		goto bM
	}
bN:
	c1 = *(*int64)(unsafe.Add(a, _consts[72]))
	if c1 <= 0 {
		goto e
	}
	c2 = base.I64_extend_i32_s(Q)
	c3 = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	if c1-c2 <= c3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
e:
	dH = *(*int32)(unsafe.Add(a, _consts[69]))
	ah = dH
	goto M
bM:
	*(*int32)(unsafe.Add(a, _consts[71])) = 72
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[57])) = 1
	c4 = *(*int64)(unsafe.Add(a, _consts[73]))
	if c4 == 0 {
		goto e
	}
	if c3 < c4-c2 {
		goto e
	}
	q = 7
	goto b
N:
	m.StepsLeft = c - 1
	dJ = m.T0[ah].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	c = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		e = ah
		f = Q
		g = z
		h = n
		i = o
		j = 2
		goto a
	}
	D = dJ
	goto O
P:
	if D != 0 {
		dM = *(*int32)(unsafe.Add(a, _consts[39]))
		ai = dM
		goto Q
	}
	q = 7
	goto b
R:
	m.StepsLeft = c - 1
	dO = m.T0[ai].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		e = ai
		f = D
		g = z
		h = n
		i = o
		j = 3
		goto a
	}
	a8 = dO
	goto S
T:
	dR = 18705640
	dS = *(*int32)(unsafe.Add(a, _consts[40]))
	a9 = dS + a8
	*(*int32)(unsafe.Add(a, _consts[40])) = a9
	dT = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(dT) < uint32(a9) {
		goto bP
	}
bQ:
	dU = 18705676
	dV = *(*int32)(unsafe.Add(a, _consts[41]))
	G = dV + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = G
	bS = *(*int32)(unsafe.Add(a, _consts[75]))
	bT = base.B2i32(uint32(G) <= uint32(bS))
	if uint32(G) <= uint32(bS) {
		am = G
		b = D
		A = bT
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = G
	am = G
	b = D
	A = bT
	goto c
bP:
	*(*int32)(unsafe.Add(a, _consts[74])) = a9
	goto bQ
V:
	dX = *(*int32)(unsafe.Add(a, _consts[69]))
	ak = dX
	goto W
X:
	m.StepsLeft = c - 1
	dZ = m.T0[ak].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	c = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		e = aj
		f = ak
		g = z
		h = n
		i = o
		j = 4
		goto a
	}
	al = dZ
	goto Y
Z:
	if al != 0 {
		am = aj
		b = al
		A = z
		goto c
	}
	q = 7
	goto b
aa:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1246
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1247
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1248
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1249
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1250
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	an = b + 56
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn1684(m, 16, an)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		e = an
		f = b
		g = A
		h = n
		i = o
		j = 5
		goto a
	}
	goto ad
ae:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6 ^ -115042451
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d7 ^ 374959635
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8 ^ 2088812202
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = d9 ^ -1694259585
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	ba = bV
	goto af
ag:
	m.StepsLeft = c - 1
	eb = Fn1867(m, k, 16945520, 17948100, b, 1251)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		e = ba
		f = b
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	bW = eb
	goto ah
ai:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	R = base.B2i32(ee == 0)
	goto aj
ak:
	bX = ef
	goto al
am:
	ao = 0
	eh = m.G1
	if eh == 2 {
		goto bR
	}
	r = k
	ap = ao
bS:
	eo = m.G1
	if eo == 2 {
		goto bT
	}
	bZ = ao
bU:
	ev = m.G1
	if ev == 0 {
		goto bV
	}
	aq = ao
	b0 = ao
bW:
	ex = m.G1
	if ex == 0 {
		goto bX
	}
	bd = ap
bY:
	eB = m.G1
	b3 = 0
	if base.B2i32(eB == b3)|base.B2i32(bZ == b3) != 0 {
		goto bZ
	}
b0:
	eD = m.G1
	if eD == 0 {
		goto b1
	}
	b4 = bd
b2:
	eE = m.G1
	if eE == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eP = m.G1
	if eP == 1 {
		e = R
		f = b
		g = A
		h = n
		i = o
		j = 7
		goto a
	}
	E = be
	goto an
bR:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bY)))
	en = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	r = em
	ap = en
	goto bS
b4:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = r
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = bd
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	be = 0
	goto f
bT:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bZ = eu
	goto bU
bV:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	aq = ew
	b0 = base.B2i32(ap == 3082)
	goto bW
bX:
	if b0|aq&255 == 0 {
		b4 = ap
		goto b2
	}
	ey = base.B2i32(aq&255 == 0)
	if aq&255 == 0 {
		bc = ey
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if b1 != 0 {
		bc = b1
		goto o
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(r)+320)) = ar
	*(*uint8)(unsafe.Add(a, uint32(r)+83)) = uint8(ar)
	ez = *(*int32)(unsafe.Add(a, uint32(r)+328))
	b2 = ez - 1
	*(*int32)(unsafe.Add(a, uint32(r)+328)) = b2
	if b2 == ar {
		goto b5
	}
	bb = ar
b6:
	*(*uint16)(unsafe.Add(a, uint32(r)+332)) = uint16(bb)
	bc = bb
o:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 7
	bd = bc
	goto bY
b5:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(r)+334)))
	bb = eA
	goto b6
bZ:
	m.StepsLeft = c - 1
	Fn1725(m, r, 7)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto b4
	}
	goto b0
b1:
	be = 7
	goto f
b3:
	eF = *(*int32)(unsafe.Add(a, uint32(r)+72))
	be = b4 & eF
	goto f
ao:
	b6 = base.B2i32(E == 0)
	if E == 0 {
		bg = E
		bh = b6
		goto m
	}
	bf = b6
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn2774(m, b)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = E
		f = b
		g = bf
		h = n
		i = o
		j = 8
		goto a
	}
	goto ar
as:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = eV
	at = 0
	goto at
au:
	b7 = 0
	m.StepsLeft = c - 1
	eX = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16796337, b7, 1252, b7)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		e = as
		f = b
		g = at
		h = n
		i = o
		j = 9
		goto a
	}
	au = eX
	goto av
aw:
	if au != 0 {
		T = au
		U = at
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = e0
	aw = 0
	goto ax
ay:
	b8 = 0
	m.StepsLeft = c - 1
	e2 = m.T0[av].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16794933, b8, 1253, b8)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		e = av
		f = b
		g = aw
		h = n
		i = o
		j = 10
		goto a
	}
	ax = e2
	goto az
aA:
	if ax != 0 {
		T = ax
		U = aw
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = e5
	S = 0
	goto aB
aC:
	b9 = 0
	m.StepsLeft = c - 1
	e7 = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16945845, b9, 1254, b9)
	a = m.M
	c = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		e = ay
		f = b
		g = S
		h = n
		i = o
		j = 11
		goto a
	}
	az = e7
	goto aD
aE:
	if az != 0 {
		T = az
		U = S
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = fa
	goto aF
aG:
	ca = 0
	m.StepsLeft = c - 1
	fc = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16882450, ca, 1255, ca)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = aA
		f = b
		g = S
		h = n
		i = o
		j = 12
		goto a
	}
	bi = fc
	goto aH
aI:
	cb = S
	goto aJ
aK:
	if U == 0 {
		q = T
		goto b
	}
	je = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = je
	jf = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = jf
	jg = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = jg
	jh = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = jh
	ji = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ji
	c5 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c5
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = base.I32_wrap_i64(c5)
	aC = 0
	V = l + 16 | 4
	W = fg
	goto aL
aM:
	m.StepsLeft = c - 1
	fi = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aB, b, V, 0)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = aB
		f = b
		g = aC
		h = V
		i = W
		j = 13
		goto a
	}
	aD = fi
	goto aN
aO:
	if aD != 0 {
		aK = aD
		p = aC
		s = V
		t = W
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aE = fm
	aF = 0
	X = l + 36
	H = fl
	goto aP
aQ:
	m.StepsLeft = c - 1
	fo = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aE, b, X, 0)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		e = aE
		f = b
		g = aF
		h = X
		i = H
		j = 14
		goto a
	}
	aG = fo
	goto aR
aS:
	if aG != 0 {
		aK = aG
		p = aF
		s = X
		t = H
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l)+48))
	aH = fs
	aI = l + 52
	aJ = fr
	goto aT
aU:
	m.StepsLeft = c - 1
	fu = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aH, b, aI, 0)
	a = m.M
	c = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = aH
		f = b
		g = aI
		h = aJ
		i = H
		j = 15
		goto a
	}
	bj = fu
	goto aV
aW:
	cc = aI
	goto aX
aY:
	if p == 0 {
		q = aK
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = jj
	jk = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l))) = jk
	fy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = fy
	goto aZ
a0:
	m.StepsLeft = c - 1
	fA = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16825992, b, l, 0)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = aL
		f = b
		g = p
		h = s
		i = t
		j = 16
		goto a
	}
	Y = fA
	goto a1
a2:
	cd = fC
	goto a3
a4:
	m.StepsLeft = c - 1
	fE = Fn1867(m, k, 16909053, 17957520, b, 0)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		e = Y
		f = b
		g = p
		h = s
		i = t
		j = 17
		goto a
	}
	ce = fE
	goto a5
a6:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	Z = base.B2i32(fH == 0)
	goto a7
a8:
	cf = fI
	goto a9
ba:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 18) != 0 {
		goto b7
	}
	aQ = Z
b8:
	gj = m.G1
	if aQ != 0 {
		goto b9
	}
	co = 1
ca:
	if co == 0 {
		q = aQ
		goto b
	}
	bo = aQ
	goto bb
b7:
	aM = 0
	fK = m.G1
	if fK == 2 {
		goto cb
	}
	u = k
	aN = aM
cc:
	fR = m.G1
	if fR == 2 {
		goto cd
	}
	ch = aM
ce:
	fY = m.G1
	if fY == 0 {
		goto cf
	}
	aO = aM
	ci = aM
cg:
	f0 = m.G1
	if f0 == 0 {
		goto ch
	}
	bm = aN
ci:
	f4 = m.G1
	cl = 0
	if base.B2i32(f4 == cl)|base.B2i32(ch == cl) != 0 {
		goto cj
	}
ck:
	f6 = m.G1
	if f6 == 0 {
		goto cl
	}
	cm = bm
cm:
	f7 = m.G1
	if f7 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gi = m.G1
	if gi == 1 {
		e = Z
		f = b
		g = p
		h = s
		i = t
		j = 18
		goto a
	}
	aQ = bn
	goto b8
cb:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cg)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	u = fP
	aN = fQ
	goto cc
co:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = u
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = bm
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	bn = 0
	goto g
cd:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	ch = fX
	goto ce
cf:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	aO = fZ
	ci = base.B2i32(aN == 3082)
	goto cg
ch:
	if ci|aO&255 == 0 {
		cm = aN
		goto cm
	}
	f1 = base.B2i32(aO&255 == 0)
	if aO&255 == 0 {
		bl = f1
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)+220))
	if cj != 0 {
		bl = cj
		goto p
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(u)+320)) = aP
	*(*uint8)(unsafe.Add(a, uint32(u)+83)) = uint8(aP)
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+328))
	ck = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(u)+328)) = ck
	if ck == aP {
		goto cp
	}
	bk = aP
cq:
	*(*uint16)(unsafe.Add(a, uint32(u)+332)) = uint16(bk)
	bl = bk
p:
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = 7
	bm = bl
	goto ci
cp:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+334)))
	bk = f3
	goto cq
cj:
	m.StepsLeft = c - 1
	Fn1725(m, u, 7)
	a = m.M
	c = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto co
	}
	goto ck
cl:
	bn = 7
	goto g
cn:
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+72))
	bn = cm & f8
	goto g
b9:
	co = gj
	goto ca
bc:
	bp = 1
	aa = 0
	m.StepsLeft = c - 1
	gl = Fn1887(m, k, 16945520, bp, bp, b, 1256, aa, aa, aa, aa, aa)
	a = m.M
	c = m.StepsLeft
	gm = m.G1
	if gm == bp {
		e = bo
		f = b
		g = p
		h = s
		i = t
		j = 19
		goto a
	}
	I = gl
	goto bd
be:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if gp == 0 {
		bv = I
		goto bk
	}
	goto bf
bg:
	bq = 0
	gr = m.G1
	if gr == 2 {
		goto cr
	}
	v = k
	aR = I
cs:
	gy = m.G1
	if gy == 2 {
		goto ct
	}
	cq = bq
cu:
	gF = m.G1
	if gF == 0 {
		goto cv
	}
	aS = bq
	cr = bq
cw:
	gH = m.G1
	if gH == 0 {
		goto cx
	}
	bt = aR
cy:
	gL = m.G1
	cu = 0
	if base.B2i32(gL == cu)|base.B2i32(cq == cu) != 0 {
		goto cz
	}
cA:
	gN = m.G1
	if gN == 0 {
		goto cB
	}
	cv = bt
cC:
	gO = m.G1
	if gO == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gZ = m.G1
	if gZ == 1 {
		e = I
		f = b
		g = p
		h = s
		i = t
		j = 20
		goto a
	}
	aU = bu
	goto bh
cr:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cp)))
	gx = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	v = gw
	aR = gx
	goto cs
cE:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = v
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bt
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 8
	bu = 0
	goto h
ct:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cq = gE
	goto cu
cv:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	aS = gG
	cr = base.B2i32(aR == 3082)
	goto cw
cx:
	if cr|aS&255 == 0 {
		cv = aR
		goto cC
	}
	gI = base.B2i32(aS&255 == 0)
	if aS&255 == 0 {
		bs = gI
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)+220))
	if cs != 0 {
		bs = cs
		goto q
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(v)+320)) = aT
	*(*uint8)(unsafe.Add(a, uint32(v)+83)) = uint8(aT)
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+328))
	ct = gJ - 1
	*(*int32)(unsafe.Add(a, uint32(v)+328)) = ct
	if ct == aT {
		goto cF
	}
	br = aT
cG:
	*(*uint16)(unsafe.Add(a, uint32(v)+332)) = uint16(br)
	bs = br
q:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 7
	bt = bs
	goto cy
cF:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+334)))
	br = gK
	goto cG
cz:
	m.StepsLeft = c - 1
	Fn1725(m, v, 7)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto cE
	}
	goto cA
cB:
	bu = 7
	goto h
cD:
	gP = *(*int32)(unsafe.Add(a, uint32(v)+72))
	bu = cv & gP
	goto h
bi:
	cx = g0
	goto bj
bl:
	J = 0
	m.StepsLeft = c - 1
	g2 = Fn1887(m, k, 16894837, J, 2099201, b, 1257, J, J, J, J, J)
	a = m.M
	c = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		e = bv
		f = b
		g = p
		h = s
		i = t
		j = 21
		goto a
	}
	K = g2
	goto bm
bn:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if g5 == 0 {
		bB = K
		goto bt
	}
	goto bo
bp:
	bw = 0
	g7 = m.G1
	if g7 == 2 {
		goto cH
	}
	w = k
	aV = K
cI:
	he = m.G1
	if he == 2 {
		goto cJ
	}
	cz = bw
cK:
	hl = m.G1
	if hl == 0 {
		goto cL
	}
	aW = bw
	cA = bw
cM:
	hn = m.G1
	if hn == 0 {
		goto cN
	}
	bz = aV
cO:
	hr = m.G1
	cD = 0
	if base.B2i32(hr == cD)|base.B2i32(cz == cD) != 0 {
		goto cP
	}
cQ:
	ht = m.G1
	if ht == 0 {
		goto cR
	}
	cE = bz
cS:
	hu = m.G1
	if hu == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hF = m.G1
	if hF == 1 {
		e = K
		f = b
		g = p
		h = s
		i = t
		j = 22
		goto a
	}
	aY = bA
	goto bq
cH:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(cy)))
	hd = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	w = hc
	aV = hd
	goto cI
cU:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = w
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bz
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	bA = 0
	goto i
cJ:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	cz = hk
	goto cK
cL:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	aW = hm
	cA = base.B2i32(aV == 3082)
	goto cM
cN:
	if cA|aW&255 == 0 {
		cE = aV
		goto cS
	}
	ho = base.B2i32(aW&255 == 0)
	if aW&255 == 0 {
		by = ho
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)+220))
	if cB != 0 {
		by = cB
		goto r
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(w)+320)) = aX
	*(*uint8)(unsafe.Add(a, uint32(w)+83)) = uint8(aX)
	hp = *(*int32)(unsafe.Add(a, uint32(w)+328))
	cC = hp - 1
	*(*int32)(unsafe.Add(a, uint32(w)+328)) = cC
	if cC == aX {
		goto cV
	}
	bx = aX
cW:
	*(*uint16)(unsafe.Add(a, uint32(w)+332)) = uint16(bx)
	by = bx
r:
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 7
	bz = by
	goto cO
cV:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(w)+334)))
	bx = hq
	goto cW
cP:
	m.StepsLeft = c - 1
	Fn1725(m, w, 7)
	a = m.M
	c = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto cU
	}
	goto cQ
cR:
	bA = 7
	goto i
cT:
	hv = *(*int32)(unsafe.Add(a, uint32(w)+72))
	bA = cE & hv
	goto i
br:
	cG = hG
	goto bs
bu:
	ab = 0
	m.StepsLeft = c - 1
	hI = Fn1887(m, k, 16882466, 2, 19922945, b, 1258, ab, ab, ab, ab, ab)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		e = bB
		f = b
		g = p
		h = s
		i = t
		j = 23
		goto a
	}
	L = hI
	goto bv
bw:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if hL == 0 {
		cQ = L
		goto bC
	}
	goto bx
by:
	bC = 0
	hN = m.G1
	if hN == 2 {
		goto cX
	}
	x = k
	aZ = L
cY:
	hU = m.G1
	if hU == 2 {
		goto cZ
	}
	cI = bC
c0:
	h1 = m.G1
	if h1 == 0 {
		goto c1
	}
	a0 = bC
	cJ = bC
c2:
	h3 = m.G1
	if h3 == 0 {
		goto c3
	}
	bF = aZ
c4:
	h7 = m.G1
	cM = 0
	if base.B2i32(h7 == cM)|base.B2i32(cI == cM) != 0 {
		goto c5
	}
c6:
	h9 = m.G1
	if h9 == 0 {
		goto c7
	}
	cN = bF
c8:
	ia = m.G1
	if ia == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	im = m.G1
	if im == 1 {
		e = L
		f = b
		g = p
		h = s
		i = t
		j = 24
		goto a
	}
	a2 = bG
	goto bz
cX:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(cH)))
	hT = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	x = hS
	aZ = hT
	goto cY
da:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = x
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bF
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 8
	bG = 0
	goto j
cZ:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	cI = h0
	goto c0
c1:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	a0 = h2
	cJ = base.B2i32(aZ == 3082)
	goto c2
c3:
	if cJ|a0&255 == 0 {
		cN = aZ
		goto c8
	}
	h4 = base.B2i32(a0&255 == 0)
	if a0&255 == 0 {
		bE = h4
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+220))
	if cK != 0 {
		bE = cK
		goto s
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+320)) = a1
	*(*uint8)(unsafe.Add(a, uint32(x)+83)) = uint8(a1)
	h5 = *(*int32)(unsafe.Add(a, uint32(x)+328))
	cL = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(x)+328)) = cL
	if cL == a1 {
		goto db
	}
	bD = a1
dc:
	*(*uint16)(unsafe.Add(a, uint32(x)+332)) = uint16(bD)
	bE = bD
s:
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = 7
	bF = bE
	goto c4
db:
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+334)))
	bD = h6
	goto dc
c5:
	m.StepsLeft = c - 1
	Fn1725(m, x, 7)
	a = m.M
	c = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		goto da
	}
	goto c6
c7:
	bG = 7
	goto j
c9:
	ib = *(*int32)(unsafe.Add(a, uint32(x)+72))
	bG = cN & ib
	goto j
bA:
	cP = in
	goto bB
bD:
	ac = cQ
	goto bE
bF:
	cR = 1
	ad = 0
	m.StepsLeft = c - 1
	iq = Fn1887(m, k, 16846219, cR, 18874369, b, 1259, ad, ad, ad, ad, ad)
	a = m.M
	c = m.StepsLeft
	ir = m.G1
	if ir == cR {
		e = ac
		f = b
		g = p
		h = s
		i = t
		j = 25
		goto a
	}
	a3 = iq
	goto bG
bH:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if it == 0 {
		q = ac
		goto b
	}
	goto bI
bJ:
	bH = 0
	iv = m.G1
	if iv == 2 {
		goto dd
	}
	y = k
	a4 = a3
de:
	iC = m.G1
	if iC == 2 {
		goto df
	}
	cT = bH
dg:
	iJ = m.G1
	if iJ == 0 {
		goto dh
	}
	a5 = bH
	cU = bH
di:
	iL = m.G1
	if iL == 0 {
		goto dj
	}
	bK = a4
dk:
	iP = m.G1
	cX = 0
	if base.B2i32(iP == cX)|base.B2i32(cT == cX) != 0 {
		goto dl
	}
dm:
	iR = m.G1
	if iR == 0 {
		goto dn
	}
	cY = bK
do:
	iS = m.G1
	if iS == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i3 = m.G1
	if i3 == 1 {
		e = ac
		f = a3
		g = p
		h = s
		i = t
		j = 26
		goto a
	}
	c0 = bL
	goto bK
dd:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(cS)))
	iB = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	y = iA
	a4 = iB
	goto de
dq:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bK
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 8
	bL = 0
	goto k
df:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cT = iI
	goto dg
dh:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+83)))
	a5 = iK
	cU = base.B2i32(a4 == 3082)
	goto di
dj:
	if cU|a5&255 == 0 {
		cY = a4
		goto do
	}
	iM = base.B2i32(a5&255 == 0)
	if a5&255 == 0 {
		bJ = iM
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+220))
	if cV != 0 {
		bJ = cV
		goto t
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+320)) = a6
	*(*uint8)(unsafe.Add(a, uint32(y)+83)) = uint8(a6)
	iN = *(*int32)(unsafe.Add(a, uint32(y)+328))
	cW = iN - 1
	*(*int32)(unsafe.Add(a, uint32(y)+328)) = cW
	if cW == a6 {
		goto dr
	}
	bI = a6
ds:
	*(*uint16)(unsafe.Add(a, uint32(y)+332)) = uint16(bI)
	bJ = bI
t:
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = 7
	bK = bJ
	goto dk
dr:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(y)+334)))
	bI = iO
	goto ds
dl:
	m.StepsLeft = c - 1
	Fn1725(m, y, 7)
	a = m.M
	c = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto dq
	}
	goto dm
dn:
	bL = 7
	goto k
dp:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+72))
	bL = cY & iT
	goto k
bL:
	m.G0 = l - -64
	m.StepsLeft = c
	return q
}
func Fn2787(m *base.Module, l0 int32, l1 int32) int32 {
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
	cz = 0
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
	o = bT
	bQ = cz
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
	cz = iw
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
	fW = Fn1682(m, 16880019, cK)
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
		bk = cz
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
	f1 = *(*int32)(unsafe.Add(a, _consts[35]))
	aH = f1
	o = f0
	bQ = ix
	goto K
L:
	cL = f2
	goto M
N:
	m.StepsLeft = b - 1
	f4 = Fn1661(m)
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
		bk = bQ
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
	ga = Fn1662(m, bj)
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
		bk = bj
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
	b5 = 16906405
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
		bk = bj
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
	Fn1666(m, b6, b5, bA)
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
	cc = 16906405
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
		bk = bj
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
	Fn1666(m, cd, cc, bI)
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
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fG, fH, fI, fJ, fK, C, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, cb, cc, cd, c6, c7, c8, c9, da, db, dc, dd, fW, fX, fY int32
	var fZ, f0, f1, f2, de, f3, f4, df, f5, ce, cf, f6, dg, dh, d, h int32
	var di, dj, a9, ap, n, aq, g, dk, ba, i, f7, f8, dl, c, bb, j int32
	var f9, bc, ga, dm, cg, D, f, gb, gc, gd, X, bd, be, ge, dn, do int32
	var ch, dp, gf, gg, af, gh, dq, dr, gi, gj, ds, dt, du, ci, gk, dv int32
	var ag, ar, B, gl, dw, dx, gm, gn, bf, Y, gp, dy, dz, bg, as, gq int32
	var dA, gr, gs, dB, dC, gt, dD, bh, ah, gu, gv, bi, gw, gx, bj, gy int32
	var gz, gA, cj, gB, gC, dE, gD, gE, dF, dG, dH, dI, ck, gF, gG, bk int32
	var gH, gI, dJ, dK, gJ, dL, dM, dN, bl, at, au, gK, cl, cm, gL, gM int32
	var gN, av, gO, dO, dP, dQ, dR, Z, aw, bm, H, gP, bn, gQ, dS, dT int32
	var dU, dV, gR, ax, ay, bo, gS, gT, gU, bp, dW, dX, gV, P, I, cn int32
	var dY, dZ, d0, co, d1, az, d2, bq, d3, cp, d4, d5, cq, br, d6, d7 int32
	var d8, d9, ea, eb, gW, ec, J, ed, gX, bs, gY, Q, gZ, g0, g1, ee int32
	var ef, eg, cr, eh, g2, ei, cs, g3, g4, g5, bt, ej, ct, ek, el, em int32
	var g6, g7, cu, cv, cw, en, eo, g8, aA, ep, K, eq, g9, bu, er, es int32
	var et, bv, ha, hb, bw, hc, hd, bx, he, hf, hg, cx, hh, hi, eu, hj int32
	var hk, ev, ew, ex, ey, by, hl, hm, aB, hn, ho, hp, ez, aa, eA, ai int32
	var eB, eC, hq, cy, eD, eE, cz, cA, hr, hs, ht, bz, eF, eG, eH, bA int32
	var cB, hu, aC, eI, eJ, eK, bB, bC, bD, hv, hw, hx, aD, aE, aF, aG int32
	var hy, hz, bE, hA, hB, R, L, k, l, hC, eL, hD, hE, hF, eM, cC int32
	var eN, ab, eO, hG, hH, bF, hI, hJ, hK, eP, hL, hM, hN, eQ, eR, cD int32
	var hO, cE, bG, cF, bH, bI, hP, hQ, bJ, bK, hR, hS, hT, eS, eT, eU int32
	var W, N, S, T, U, hU, eV, eW, eX, aH, bL, aI, aJ, aK, hV, eY int32
	var aL, E, aM, eZ, cG, cH, aN, cI, aO, aP, cJ, ac, hW, hX, cK, e0 int32
	var hY, bM, bN, hZ, cL, aj, aQ, e1, e2, aR, bO, h0, cM, e3, aS, e4 int32
	var h1, h2, ak, F, cN, bP, aT, bQ, bR, bS, aU, bT, bU, al, h3, h4 int32
	var bV, e5, e6, cO, bW, h5, e7, aV, e8, e9, bX, h6, fa, fb, fc, fd int32
	var h7, h8, aW, bY, h9, fe, am, ia, ad, ib, cP, cQ, cR, ic, id, ff int32
	var fg, ie, ig, fh, cS, fi, fj, ih, ii, ij, ik, il, bZ, aX, b0, cT int32
	var im, fk, in, b1, b2, io, ip, iq, fl, fm, fn, cU, aY, ir, fo, fp int32
	var cV, cW, cX, is, it, iu, cY, cZ, fq, fr, fs, ft, an, V, ao, c0 int32
	var b3, aZ, a0, a1, ae, a2, a3, a4, iv, iw, c1, ix, fu, fv, c2, iy int32
	var iz, iA, a5, iB, iC, b4, iD, iE, iF, b5, c3, iG, fw, iH, b6, iI int32
	var o, p, q, r, s, t, u, v, w, x, y, z, iJ, iK, iL, iM int32
	var iN, iO, G, iP, iQ, iR int32
	var iS, fx, e, fy, fz, fA, b7, b8, a6, fB, fC, c4, b9, a7, fD, c5 int64
	var ca, fE, fF, iT, a8, A int64
	_, _, _, _ = gC, gD, hi, hj
	O = 0
	fG = m.G1
	if fG == 2 {
		goto u
	}
	cb = l0
	cc = l1
	cd = l2
	fx = l3
	c6 = O
	c7 = O
	c8 = O
	c9 = O
	da = O
	db = O
	dc = O
	dd = O
v:
	fW = m.G1
	if fW == 2 {
		goto w
	}
	de = O
x:
	f3 = m.G1
	if f3 == 0 {
		goto y
	}
	ce = c6
	cf = da
z:
	f6 = m.G1
	if f6 == 0 {
		goto A
	}
	dg = c7
	dh = dd
B:
	d = cb
	h = cc
	di = cd
	e = fx
	dj = ce
	a9 = dg
	ap = c8
	n = de
	aq = c9
	g = cf
	dk = db
	ba = dc
	i = dh
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = m.G1
	if f7 == 0 {
		goto D
	}
	c = di
	bb = dj
	j = dk
E:
	f9 = m.G1
	if f9 == 0 {
		goto F
	}
	cg = bb
	D = a9
	f = ba
G:
	gb = m.G1
	if gb == 0 {
		goto H
	}
	X = cg
	bd = ap
	be = aq
I:
	ge = m.G1
	if ge == 0 {
		goto J
	}
	do = bd
K:
	ch = do
	dp = be
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto M
	}
	af = dp
N:
	gh = m.G1
	dq = 0
	if base.B2i32(gh == dq)|base.B2i32(n == dq) != 0 {
		goto O
	}
P:
	gj = m.G1
	if gj == 0 {
		goto Q
	}
	ci = ch
R:
	gk = m.G1
	if gk != 0 {
		goto S
	}
	dv = ci
T:
	ag = dv
	ar = ci
	B = af
e:
	gl = m.G1
	if gl == 0 {
		goto U
	}
	bf = ag
	Y = ar
V:
	gp = m.G1
	if gp == 0 {
		goto W
	}
	bg = bf
	as = D
X:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(n == 1) != 0 {
		goto Y
	}
Z:
	gs = m.G1
	if gs == 0 {
		R = bg
		L = as
		k = Y
		l = B
		goto b
	}
	dB = bg
	dC = as
aa:
	gt = m.G1
	if gt == 0 {
		goto ab
	}
	bh = dB
	ah = dC
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	bi = bh
ae:
	gw = m.G1
	if gw == 0 {
		goto af
	}
	bj = bi
ag:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(n == 2) != 0 {
		goto ah
	}
	cj = bj
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	dG = cj
	dH = Y
ak:
	dI = dG
	ck = dH
al:
	gF = m.G1
	if gF == 0 {
		goto am
	}
	bk = dI
an:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(n == 3) != 0 {
		goto ao
	}
ap:
	dJ = bk
	dK = ck
aq:
	gJ = m.G1
	if gJ == 0 {
		goto ar
	}
	dM = dJ
as:
	dN = dM
	bl = ah
	at = dK
	au = B
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto au
	}
	cm = dN
av:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(n == 4) != 0 {
		goto aw
	}
ax:
	gN = m.G1
	if gN == 0 {
		goto ay
	}
	Z = cm
	aw = bl
	bm = at
	H = au
az:
	gP = m.G1
	if gP == 0 {
		goto aA
	}
	bn = bm
aB:
	gQ = m.G1
	if gQ == 0 {
		goto aC
	}
	ax = Z
	ay = aw
	bo = bn
aD:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(n == 5) != 0 {
		goto aE
	}
aF:
	gU = m.G1
	if gU == 0 {
		R = ax
		L = ay
		k = bo
		l = H
		goto b
	}
	bp = ax
	dW = ay
	dX = bo
aG:
	gV = m.G1
	if gV == 0 {
		goto aH
	}
	ep = bp
	K = dW
	eq = dX
aI:
	g9 = m.G1
	if g9 == 0 {
		goto aJ
	}
	et = ep
	bv = eq
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
	bw = et
aM:
	hc = m.G1
	if hc == 0 {
		goto aN
	}
	bx = bw
aO:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(n == 6) != 0 {
		goto aP
	}
	cx = bx
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	ew = cx
	ex = bv
aS:
	ey = ew
	by = ex
aT:
	hl = m.G1
	if hl == 0 {
		goto aU
	}
	aB = ey
aV:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(n == 7) != 0 {
		goto aW
	}
aX:
	hp = m.G1
	if hp == 0 {
		goto aY
	}
	ez = aB
	aa = K
	eA = by
	ai = H
aZ:
	eB = ez
	eC = eA
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq == 0 {
		goto a1
	}
	cz = eB
	cA = eC
a2:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(n == 8) != 0 {
		goto a3
	}
a4:
	ht = m.G1
	if ht == 0 {
		goto a5
	}
	eG = cz
	eH = cA
a6:
	bA = eG
	cB = eH
i:
	hu = m.G1
	if hu == 0 {
		goto a7
	}
	bB = bA
	bC = aa
	bD = cB
a8:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(n == 9) != 0 {
		goto a9
	}
ba:
	hx = m.G1
	if hx == 0 {
		R = bB
		L = bC
		k = bD
		l = ai
		goto b
	}
	aD = bB
	aE = bC
	aF = bD
	aG = ai
j:
	hy = m.G1
	if hy == 0 {
		goto bb
	}
	bE = aD
bc:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(n == 10) != 0 {
		goto bd
	}
be:
	R = bE
	L = aE
	k = aF
	l = aG
b:
	hC = m.G1
	if hC == 0 {
		goto bf
	}
	eN = R
	ab = L
bg:
	eO = eN
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = m.G1
	if hG == 0 {
		goto bi
	}
	bF = eO
bj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(n == 11) != 0 {
		goto bk
	}
bl:
	hK = m.G1
	if hK == 0 {
		goto bm
	}
	cD = bF
bn:
	hO = m.G1
	if hO == 0 {
		W = cD
		N = ab
		S = k
		T = l
		U = f
		goto d
	}
	cE = cD
	bG = ab
	cF = k
	bH = l
	bI = f
k:
	hP = m.G1
	if hP == 0 {
		goto bo
	}
	bJ = cE
	bK = cF
bp:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(n == 12) != 0 {
		goto bq
	}
br:
	hT = m.G1
	if hT == 0 {
		goto bs
	}
	eT = bJ
	eU = bG
bt:
	W = eT
	N = eU
	S = bK
	T = bH
	U = bI
d:
	hU = m.G1
	if hU == 0 {
		goto bu
	}
	eX = W
bv:
	aH = eX
	bL = N
	aI = S
	aJ = T
	aK = U
g:
	hV = m.G1
	if hV == 0 {
		goto bw
	}
	aL = d
	E = h
	aM = c
	a6 = e
	eZ = aH
	cG = bL
	cH = aI
	aN = n
	cI = aJ
	aO = g
	aP = j
	cJ = aK
	ac = i
bx:
	hW = m.G1
	if hW == 0 {
		goto by
	}
	ak = aL
	F = E
	cN = aM
	ca = a6
	bP = eZ
	aT = cG
	bQ = cH
	bR = aN
	bS = cI
	aU = aO
	bT = aP
	bU = cJ
	al = ac
l:
	h3 = m.G1
	h4 = m.G1
	if h4 != 0 {
		goto bz
	}
	bV = base.B2i32(aT < 2)
bA:
	if bV != 0 {
		goto bB
	}
	e5 = 1
bC:
	if e5 == 0 {
		cV = bV
		cW = bP
		cX = aT
		goto m
	}
	e6 = bV
	cO = bP
	bW = aT
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = m.G1
	if h5 == 0 {
		goto bE
	}
	aX = e6
	b0 = cO
	cT = bW
bF:
	im = m.G1
	if im == 0 {
		goto bG
	}
	b1 = b0
	b2 = cT
bH:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(bR == 13) != 0 {
		goto bI
	}
bJ:
	iq = m.G1
	if iq == 0 {
		goto bK
	}
	fm = b1
	fn = b2
bL:
	cU = fm
	aY = fn
bM:
	ir = m.G1
	if ir == 0 {
		goto bN
	}
	fp = aX
bO:
	cV = fp
	cW = cU
	cX = aY
m:
	is = m.G1
	if is == 0 {
		goto bP
	}
	fr = cV
	fs = cW
	ft = cX
bQ:
	an = ak
	V = F
	ao = fr
	a8 = ca
	c0 = fs
	b3 = ft
	aZ = bQ
	a0 = bR
	a1 = bS
	ae = aU
	a2 = bT
	a3 = bU
	a4 = al
n:
	iv = m.G1
	if iv == 0 {
		goto bR
	}
	c1 = c0
bS:
	ix = m.G1
	if ix|c1 == 0 {
		goto bT
	}
	c2 = c1
bU:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(a0 == 14) != 0 {
		goto bV
	}
	a5 = c2
bW:
	iB = m.G1
	if iB == 0 {
		goto bX
	}
	b4 = an
bY:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(a0 == 15) != 0 {
		goto bZ
	}
b0:
	iF = m.G1
	if iF == 0 {
		b6 = ae
		goto h
	}
	b5 = b4
	c3 = a5
o:
	iG = m.G1
	if iG == 0 {
		goto b1
	}
b2:
	b6 = ae
h:
	iI = m.G1
	if iI == 0 {
		goto b3
	}
b4:
	m.StepsLeft = b
	return
u:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 52
	fK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	iS = *(*int64)(unsafe.Add(a, uint32(C)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fS = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(C)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cb = fL
	cc = fV
	cd = fM
	fx = iS
	c6 = fN
	c7 = fO
	c8 = fP
	c9 = fQ
	da = fR
	db = fS
	dc = fT
	dd = fU
	goto v
a:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = z
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = y
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 52
	m.StepsLeft = b
	return
w:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	de = f2
	goto x
y:
	f4 = m.G0
	df = f4 - 32
	m.G0 = df
	f5 = *(*int32)(unsafe.Add(a, uint32(cb)+44))
	ce = f5
	cf = df
	goto z
A:
	if ce != 0 {
		b6 = cf
		goto h
	}
	dg = base.B2i32(cd == 0)
	dh = cc + 80
	goto B
D:
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(f8)+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	c = i + dl*104
	bb = a9 & 1
	j = dl
	goto E
F:
	if bb != 0 {
		cE = bb
		bG = a9
		cF = ap
		bH = aq
		bI = ba
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ga = base.B2i32(bc == 0)
	if bc == 0 {
		cE = ga
		bG = bc
		cF = ap
		bH = aq
		bI = ba
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = dm
	D = bc
	f = dm & 2
	goto G
H:
	if f != 0 {
		ez = cg
		aa = D
		eA = ap
		ai = aq
		goto aZ
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	X = 0
	bd = gd
	be = gc
	goto I
J:
	if bd != 0 {
		ag = X
		ar = bd
		B = be
		goto e
	}
	fy = *(*int64)(unsafe.Add(a, uint32(D)+32))
	dn = base.B2i32(e <= fy)
	if e <= fy {
		ag = X
		ar = dn
		B = be
		goto e
	}
	do = dn
	goto K
M:
	gg = *(*int32)(unsafe.Add(a, uint32(D)+24))
	af = gg
	goto N
O:
	dr = 0
	m.StepsLeft = b - 1
	Fn2893(m, d, D, dr)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		o = d
		p = h
		q = c
		A = e
		r = X
		s = D
		t = ch
		u = af
		v = g
		w = j
		x = f
		y = i
		z = dr
		goto a
	}
	goto P
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ds != 0 {
		ci = ds
		goto R
	}
	dt = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dt != 0 {
		ag = X
		ar = dt
		B = af
		goto e
	}
	fz = *(*int64)(unsafe.Add(a, uint32(D)+32))
	du = base.B2i32(e <= fz)
	if e <= fz {
		ag = X
		ar = du
		B = af
		goto e
	}
	ch = du
	dp = af
	goto L
S:
	dv = X
	goto T
U:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dx = base.B2i32(B <= dw)
	if B <= dw {
		aD = ag
		aE = D
		aF = dx
		aG = B
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	bf = base.B2i32(B <= gn)
	Y = dx
	goto V
W:
	if bf != 0 {
		dB = bf
		dC = D
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 267
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	bg = dz
	as = dy
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2841(m, as, 16980178, g)
	a = m.M
	b = m.StepsLeft
	dA = 1
	gr = m.G1
	if gr == dA {
		o = d
		p = h
		q = c
		A = e
		r = bg
		s = as
		t = Y
		u = B
		v = g
		w = j
		x = f
		y = i
		z = dA
		goto a
	}
	goto Z
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = base.B2i32(dD == 0)
	ah = dD
	goto ac
ad:
	if bh != 0 {
		dJ = bh
		dK = Y
		goto aq
	}
	gv = *(*int32)(unsafe.Add(a, _consts[38]))
	bi = base.B2i32(gv == 0)
	goto ae
af:
	if bi != 0 {
		dI = bi
		ck = Y
		goto al
	}
	gx = *(*int32)(unsafe.Add(a, _consts[39]))
	bj = gx
	goto ag
ah:
	m.StepsLeft = b - 1
	gz = m.T0[bj].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bj
		s = ah
		t = Y
		u = B
		v = g
		w = j
		x = f
		y = i
		z = 2
		goto a
	}
	cj = gz
	goto ai
aj:
	gC = 18705640
	dE = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = dE - cj
	gD = 18705676
	gE = *(*int32)(unsafe.Add(a, _consts[41]))
	dF = gE - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = dF
	dG = dF
	dH = dE
	goto ak
am:
	gG = *(*int32)(unsafe.Add(a, _consts[42]))
	bk = gG
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bk
		s = ah
		t = ck
		u = B
		v = g
		w = j
		x = f
		y = i
		z = 3
		goto a
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dL = B - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dL
	dM = dL
	goto as
au:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cl != 0 {
		R = cl
		L = bl
		k = at
		l = au
		goto b
	}
	cm = cl
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2894(m, d, c)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		o = d
		p = h
		q = c
		A = e
		r = cm
		s = bl
		t = at
		u = au
		v = g
		w = j
		x = f
		y = i
		z = 4
		goto a
	}
	goto ax
ay:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gO = base.B2i32(av == 0)
	if av == 0 {
		R = gO
		L = av
		k = at
		l = au
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	dQ = 8
	dR = (dP<<(uint(dQ)%32) | int32(uint32(dP)>>(uint(dQ)%32))) & 65535
	Z = dR
	aw = av
	bm = base.B2i32(dR == 0)
	H = dO
	goto az
aA:
	if bm != 0 {
		ep = Z
		K = aw
		eq = bm
		goto aI
	}
	bn = base.B2i32(uint32(Z) < 4)
	goto aB
aC:
	if bn == 0 {
		goto b5
	}
	dU = bn
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 267
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	gR = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gR
	ax = g + 16
	ay = dV
	bo = dU
	goto aD
b5:
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dT = base.B2i32(Z < dS)
	if Z < dS {
		bp = Z
		dW = aw
		dX = dT
		goto aG
	}
	dU = dT
	goto b6
aE:
	m.StepsLeft = b - 1
	Fn2841(m, ay, 16980178, ax)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		o = d
		p = h
		q = c
		A = e
		r = ax
		s = ay
		t = bo
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 5
		goto a
	}
	goto aF
aH:
	P = bp + H
	I = c + 88
	cn = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 0 <= cn {
		goto b7
	}
	dY = 255
	dZ = cn & dY
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(P)+1)))
	co = d0 & dY
	if 0 <= d0 {
		goto b8
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	az = (d1&127 | dZ<<14) & 2080895
	if 0 <= d1 {
		goto b9
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	bq = (co<<14 | d2&127) & 2080895
	if 0 <= d2 {
		goto ca
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	cp = d3 | az<<14
	d4 = base.I32_extend8_s(d3)
	if 0 <= d4 {
		goto cb
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(P)+5)))
	cq = d5&255 | bq<<14
	br = bq | az<<7
	if 0 <= d5 {
		goto cc
	}
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(P)+6)))
	d7 = d6&255 | cp<<14
	if 0 <= d6 {
		goto cd
	}
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(P)+7)))
	ea = d9&255 | cq<<14
	eb = d7 & 2080895
	if 0 <= d9 {
		goto ce
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	ec = 15
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ea<<8&532709120|(gW|eb<<(uint(ec)%32))) | base.I64_extend_i32_u(int32(uint32(d4)>>3)&ec|br<<4)<<32
	J = 9
c:
	ed = J + bp
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ed)
	gX = m.G0
	bs = gX - 16
	m.G0 = bs
	gY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if gY == 0 {
		goto cf
	}
cg:
	m.G0 = bs + 16
	R = ed
	L = I
	k = J
	l = H
	goto b
b7:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cn) & 255
	J = 1
	goto c
b8:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(dZ<<7&16256 | co)
	J = 2
	goto c
b9:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(az | co<<7&16256)
	J = 3
	goto c
ca:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(bq | az<<7)
	J = 4
	goto c
cb:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cp|bq<<7) | base.I64_extend_i32_u(int32(uint32(az)>>18))<<32
	J = 5
	goto c
cc:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cq|cp<<7&266354560) | base.I64_extend_i32_u(int32(uint32(br)>>18))<<32
	J = 6
	goto c
cd:
	d8 = 7
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(d7&-266354561|cq<<(uint(d8)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(br)>>11))<<32
	J = d8
	goto c
ce:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ea&-266354561|eb<<7) | base.I64_extend_i32_u(int32(uint32(br)>>4))<<32
	J = 8
	goto c
cf:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+68))
	if g0 == 1 {
		goto ch
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bt = g5 + Q
	ej = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	ct = ej & 255
	if 0 <= ej {
		goto ci
	}
	ek = int32(*(*int8)(unsafe.Add(a, uint32(bt)+1)))
	el = ek & 255
	if 0 <= ek {
		goto cj
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(bt)+2)))
	if 0 <= em {
		goto ck
	}
	m.StepsLeft = b - 1
	g6 = Fn2895(m, bt, bs+8)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cu = g6
	cv = g7 & 2147483647
p:
	cw = cv
	en = cu + Q
cl:
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = int32(uint32(cw) >> (uint(eo) % 32))
	g8 = cw & eo
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(g8)
	aA = en
f:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(aA)
	goto cg
ch:
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	if ee < eg {
		goto cm
	}
	cr = eg
cn:
	if cr <= Q {
		goto co
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ef)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(eh+Q))))
	if g2 != 0 {
		goto cp
	}
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(ei)
	cs = Q + ei
	if cr <= cs {
		goto q
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cs+eh))))
	if g3 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	aA = Q + 2
	goto f
cm:
	cr = ee
	goto cn
co:
	aA = Q
	goto f
cp:
	aA = Q
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	aA = cs
	goto f
ci:
	cw = ct
	en = Q + 1
	goto cl
cj:
	cu = 2
	cv = ct<<7&16256 | el
	goto p
ck:
	cu = 3
	cv = el<<7&16256 | ct<<14&2080768 | em
	goto p
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	er = *(*int32)(unsafe.Add(a, uint32(K)+8))
	es = base.B2i32(bu <= er)
	if bu <= er {
		dN = es
		bl = K
		at = bu
		au = H
		goto at
	}
	et = es
	bv = bu
	goto aK
aL:
	hb = *(*int32)(unsafe.Add(a, _consts[38]))
	bw = base.B2i32(hb == 0)
	goto aM
aN:
	if bw != 0 {
		ey = bw
		by = bv
		goto aT
	}
	hd = *(*int32)(unsafe.Add(a, _consts[39]))
	bx = hd
	goto aO
aP:
	m.StepsLeft = b - 1
	hf = m.T0[bx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bx
		s = K
		t = bv
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 6
		goto a
	}
	cx = hf
	goto aQ
aR:
	hi = 18705640
	eu = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = eu - cx
	hj = 18705676
	hk = *(*int32)(unsafe.Add(a, _consts[41]))
	ev = hk - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = ev
	ew = ev
	ex = eu
	goto aS
aU:
	hm = *(*int32)(unsafe.Add(a, _consts[42]))
	aB = hm
	goto aV
aW:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		o = d
		p = h
		q = c
		A = e
		r = aB
		s = K
		t = by
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 7
		goto a
	}
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	R = aB
	L = K
	k = by
	l = H
	goto b
a1:
	cy = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if eD != 0 {
		bA = cy
		cB = eD
		goto i
	}
	fA = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	eE = base.B2i32(fA <= e)
	if fA <= e {
		bA = cy
		cB = eE
		goto i
	}
	cz = cy
	cA = eE
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn2897(m, d, aa, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = d
		p = h
		q = c
		A = e
		r = cz
		s = aa
		t = cA
		u = ai
		v = g
		w = j
		x = f
		y = i
		z = 8
		goto a
	}
	goto a4
a5:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eF = base.B2i32(bz == 0)
	if bz == 0 {
		eB = bz
		eC = eF
		goto a0
	}
	eG = bz
	eH = eF
	goto a6
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eJ = base.B2i32(eI <= aC)
	if eI <= aC {
		aD = bA
		aE = aC
		aF = eJ
		aG = ai
		goto j
	}
	eK = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eK
	bB = eK
	bC = aC
	bD = eJ
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2898(m, d, c)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bB
		s = bC
		t = bD
		u = ai
		v = g
		w = j
		x = f
		y = i
		z = 9
		goto a
	}
	goto ba
bb:
	if aD != 0 {
		R = aD
		L = aE
		k = aF
		l = aG
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bE = hz
	goto bc
bd:
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32, int32))(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bE
		s = aE
		t = aF
		u = aG
		v = g
		w = j
		x = f
		y = i
		z = 10
		goto a
	}
	goto be
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hD = base.B2i32(eL == 0)
	if eL == 0 {
		aH = hD
		bL = L
		aI = k
		aJ = l
		aK = f
		goto g
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if f != 0 {
		goto cq
	}
	hF = base.B2i32(b7 < e)
	if !(b7 < e) {
		W = hF
		N = 0
		S = k
		T = l
		U = f
		goto d
	}
cr:
	eM = 0
	cC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cC != 0 {
		W = cC
		N = eM
		S = k
		T = l
		U = f
		goto d
	}
	eN = cC
	ab = eM
	goto bg
cq:
	hE = base.B2i32(e < b7)
	if e < b7 {
		goto cr
	}
	W = hE
	N = 0
	S = k
	T = l
	U = f
	goto d
bi:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bF = hH
	goto bj
bk:
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32, int32, int32))(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bF
		s = ab
		t = k
		u = l
		v = g
		w = j
		x = f
		y = i
		z = 11
		goto a
	}
	goto bl
bm:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hL = base.B2i32(eP == 0)
	if eP == 0 {
		aH = hL
		bL = ab
		aI = k
		aJ = l
		aK = f
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if f == 0 {
		goto cs
	}
	hN = base.B2i32(b8 <= e)
	if b8 <= e {
		W = hN
		N = ab
		S = k
		T = l
		U = f
		goto d
	}
ct:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eR = base.B2i32(eQ == 0)
	if eQ == 0 {
		eO = eR
		goto bh
	}
	cD = eR
	goto bn
cs:
	hM = base.B2i32(b8 < e)
	if b8 < e {
		goto ct
	}
	W = hM
	N = ab
	S = k
	T = l
	U = f
	goto d
bo:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bJ = g + 28
	bK = hQ
	goto bp
bq:
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32, int32, int32))(m, d, c, bJ)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bJ
		s = bG
		t = bK
		u = bH
		v = g
		w = j
		x = bI
		y = i
		z = 12
		goto a
	}
	goto br
bs:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eT = eS
	eU = base.B2i32(eS == 0)
	goto bt
bu:
	if N != 0 {
		aH = W
		bL = N
		aI = S
		aJ = T
		aK = U
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eW = base.B2i32(eV == 0)
	if eV == 0 {
		aL = d
		E = h
		aM = c
		a6 = e
		eZ = eW
		cG = N
		cH = S
		aN = n
		cI = T
		aO = g
		aP = j
		cJ = U
		ac = i
		goto bx
	}
	eX = eW
	goto bv
bw:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ak = d
	F = h
	cN = eY
	ca = e
	bP = aH
	aT = j + eY
	bQ = aI
	bR = n
	bS = aJ
	aU = g
	bT = j
	bU = aK
	al = i
	goto l
by:
	fB = *(*int64)(unsafe.Add(a, uint32(aM)+88))
	fC = *(*int64)(unsafe.Add(a, uint32(E)+64))
	if fB == fC {
		goto cu
	}
	cK = base.B2i32(fB < fC)
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+56))
	hY = base.B2i32(cK != e0)
	if cK != e0 {
		an = aL
		V = E
		ao = aM
		a8 = a6
		c0 = hY
		b3 = cG
		aZ = cH
		a0 = aN
		a1 = cI
		ae = aO
		a2 = aP
		a3 = cJ
		a4 = ac
		goto n
	}
	bM = cK
cv:
	if bM != 0 {
		goto cw
	}
	c4 = 9223372036854775807
cx:
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = c4
	bN = *(*int32)(unsafe.Add(a, uint32(E)+72))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+52))
	cL = aP + hZ
	aj = aM
	aQ = cL
	e1 = aP ^ 1
	b9 = c4
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 2
	aR = base.I32_div_s(aQ, e2)
	bO = bN + aR<<(uint(e2)%32)
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
	if h0 == 0 {
		aS = aj
		c5 = b9
		goto r
	}
	cM = ac + e1*104
	a7 = *(*int64)(unsafe.Add(a, uint32(cM)+88))
	fD = *(*int64)(unsafe.Add(a, uint32(aj)+88))
	if a7 == fD {
		ak = aL
		F = E
		cN = aj
		ca = a6
		bP = aQ
		aT = cL
		bQ = cM
		bR = aN
		bS = bO
		aU = aO
		bT = aR
		bU = bN
		al = ac
		goto l
	}
	if base.B2i32(fD < a7) != bM {
		goto cz
	}
	e3 = cM
cA:
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = a7
	aS = e3
	c5 = a7
r:
	e4 = base.I32_div_s(aS-ac, int32(104))
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(e4)
	h1 = base.B2i32(aQ&-2 == 2)
	if aQ&-2 == 2 {
		an = aL
		V = E
		ao = aS
		a8 = a6
		c0 = h1
		b3 = cL
		aZ = e4
		a0 = aN
		a1 = bO
		ae = aO
		a2 = aR
		a3 = bN
		a4 = ac
		goto n
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(bN+(aR^1)<<2))))
	aj = aS
	aQ = aR
	e1 = h2
	b9 = c5
	goto cy
cu:
	hX = *(*int32)(unsafe.Add(a, uint32(E)+56))
	bM = hX
	goto cv
cw:
	c4 = int64(-9223372036854775807 - 1)
	goto cx
cz:
	if bM != base.B2i32(b9 < a7) {
		aS = aj
		c5 = b9
		goto r
	}
	e3 = aj
	goto cA
bz:
	bV = cN
	goto bA
bB:
	e5 = h3
	goto bC
bE:
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	if e7 != 0 {
		cV = e7
		cW = cO
		cX = bW
		goto m
	}
	aV = int32(uint32(bW) >> 1)
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	e9 = 2
	bX = e8 + aV<<(uint(e9)%32)
	h6 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fa = base.I32_div_s(h6, e9)
	if fa <= aV {
		goto cB
	}
	fd = e8 + aV<<3
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+4)))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	aW = h7
	bY = h8
cC:
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(h9)
	fe = F + 80
	am = fe + bY*104
	ia = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if ia != 0 {
		goto cD
	}
	fj = aW
cE:
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(fj)
	bZ = 0
s:
	aX = bZ
	b0 = base.B2i32(bZ == 0)
	cT = aV
	goto bF
cB:
	fb = 1
	fc = (aV - fa) << (uint(fb) % 32)
	aW = fc | fb
	bY = fc
	goto cC
cF:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(am)+101)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+101)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+100)))
	ik = ih | (ii | ij)
	*(*uint8)(unsafe.Add(a, uint32(am)+101)) = uint8(ik)
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+101)) = uint8(il)
	bZ = aW
	goto s
cD:
	ad = fe + aW*104
	ib = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ib == 0 {
		goto cG
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)+76))
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if cP < cQ {
		goto cH
	}
	cR = cQ
cI:
	if 0 < cR {
		goto cJ
	}
cK:
	fg = cP - cQ
	if fg != 0 {
		cS = fg
		goto t
	}
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(ie)
	fE = *(*int64)(unsafe.Add(a, uint32(am)+88))
	fF = *(*int64)(unsafe.Add(a, uint32(ad)+88))
	if fE == fF {
		goto cF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if ig == base.B2i32(fF < fE) {
		goto cL
	}
	fh = 1
cM:
	cS = fh
t:
	if cS < 0 {
		goto cN
	}
	fi = aW
cO:
	fj = fi
	goto cE
cG:
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	bZ = 0
	goto s
cH:
	cR = cP
	goto cI
cJ:
	ic = *(*int32)(unsafe.Add(a, uint32(am)+72))
	id = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	m.StepsLeft = b - 1
	ff = Fn9625(m, ic, id, cR)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		cS = ff
		goto t
	}
	goto cK
cL:
	fh = -1
	goto cM
cN:
	fi = bY
	goto cO
bG:
	if b0 != 0 {
		cU = b0
		aY = cT
		goto bM
	}
	fk = al + aX*104
	in = *(*int32)(unsafe.Add(a, uint32(fk)+36))
	b1 = in
	b2 = fk
	goto bH
bI:
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32, int32, int32))(m, ak, b2, 0)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		o = ak
		p = F
		q = aX
		A = ca
		r = b1
		s = b2
		t = bQ
		u = bS
		v = aU
		w = bT
		x = bU
		y = al
		z = 13
		goto a
	}
	goto bJ
bK:
	fl = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fm = fl
	fn = fl + aX
	goto bL
bN:
	fo = base.B2i32(1 < aY)
	if 1 < aY {
		e6 = fo
		cO = cU
		bW = aY
		goto bD
	}
	fp = fo
	goto bO
bP:
	it = *(*int32)(unsafe.Add(a, uint32(F)+72))
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(it)+4)))
	cY = al + iu*104
	iT = *(*int64)(unsafe.Add(a, uint32(cY)+88))
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = iT
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	fq = base.B2i32(cZ == 0)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(fq)
	if cZ == 0 {
		b6 = aU
		goto h
	}
	fr = cY
	fs = fq
	ft = cZ
	goto bQ
bR:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+60)))
	c1 = base.B2i32(iw == 0)
	goto bS
bT:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)+96))
	fv = base.B2i32(fu == 0)
	if fu == 0 {
		b5 = an
		c3 = fv
		goto o
	}
	c2 = fv
	goto bU
bV:
	m.StepsLeft = b - 1
	iz = Fn2900(m, V)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		o = an
		p = V
		q = ao
		A = a8
		r = c2
		s = b3
		t = aZ
		u = a1
		v = ae
		w = a2
		x = a3
		y = a4
		z = 14
		goto a
	}
	a5 = iz
	goto bW
bX:
	if a5 != 0 {
		b5 = an
		c3 = a5
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(V)+48))
	b4 = iC
	goto bY
bZ:
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32))(m, V, ao)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		o = b4
		p = V
		q = ao
		A = a8
		r = a5
		s = b3
		t = aZ
		u = a1
		v = ae
		w = a2
		x = a3
		y = a4
		z = 15
		goto a
	}
	goto b0
b1:
	fw = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	iH = base.B2i32(fw == 0)
	if fw == 0 {
		d = b5
		h = V
		di = iH
		e = a8
		dj = c3
		a9 = 1
		ap = aZ
		n = a0
		aq = a1
		g = ae
		dk = a2
		ba = a3
		i = a4
		goto C
	}
	goto b2
b3:
	m.G0 = b6 + 32
	goto b4
}
func Fn3776(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, eD, eE, eF, eG, eH, eI, eJ, be, eK, eL, eM, eN, eO, eP, eQ int32
	var cj, eR, ar, as, bf, eS, eT, eU, eV, ck, eW, f, eX, cl, cm, eY int32
	var eZ, e0, e1, e2, i, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, cn int32
	var co, V, cp, cq, cr, y, cs, z, A, fd, fe, ff, fg, fh, fi, fj int32
	var j, fk, fl, g, fm, fn, fo, ct, fp, fq, at, bg, cu, cv, cw, bh int32
	var cx, fr, cy, fs, bi, c, bj, W, O, au, B, C, ft, cz, fu, fv int32
	var h, fw, fx, fy, fz, fA, fB, fC, cA, fD, fE, d, cB, fF, fG, bk int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, cC, fP, cD, fQ, bl, fR, cE, fS int32
	var fT, fU, fV, fW, fX, fY, cF, fZ, f0, f1, cG, cH, f2, bm, f3, X int32
	var f4, f5, Y, f6, Z, f7, f8, f9, ga, gb, av, gc, gd, ge, gf, aw int32
	var cI, cJ, cK, gg, gh, gi, gj, gk, gl, gm, cL, gn, gp, cM, cN, cO int32
	var cP, gq, cQ, cR, cS, gr, gs, gt, bn, cT, bo, bp, bq, cU, cV, br int32
	var gu, cW, gv, gw, gx, gy, gz, gA, gB, gC, ax, gD, gE, gF, cX, gG int32
	var P, gH, gI, bs, gJ, cY, bt, bu, cZ, gK, aa, gL, gM, ay, gN, bv int32
	var gO, gP, Q, G, c0, gQ, bw, ab, az, c1, c2, gR, gS, c3, c4, gT int32
	var gU, bx, c5, c6, gV, c7, gW, gX, gY, gZ, g0, c8, by, c9, g1, aA int32
	var g2, da, g3, bz, g4, db, dc, g5, dd, g6, bA, g7, g8, g9, de, ha int32
	var ac, R, H, aB, aC, I, J, K, hb, df, dg, hc, dh, hd, aD, aE int32
	var he, hf, di, bB, hg, hh, hi, aF, hj, aG, hk, hl, hm, hn, ho, bC int32
	var hp, hq, hr, L, dj, dk, hs, ht, hu, hv, hw, hx, hy, bD, hz, dl int32
	var dm, hA, hB, bE, hC, bF, ad, dn, hD, hE, hF, aH, hG, do, bG, hH int32
	var dp, hI, hJ, hK, bH, hL, hM, dq, hN, aI, hO, hP, hQ, dr, hR, ds int32
	var dt, hS, du, dv, hT, hU, hV, hW, hX, hY, bI, hZ, h0, h1, dw, h2 int32
	var ae, h3, h4, h5, h6, aJ, af, h7, aK, h8, h9, ia, ib, ic, D, id int32
	var ie, ig, ih, ii, ij, ik, il, ag, S, aL, aM, aN, aO, bJ, dx, im int32
	var in, io, ip, iq, ir, is, bK, it, iu, aP, dy, iv, iw, ix, dz, iy int32
	var aQ, dA, dB, iz, dC, dD, iA, iB, bL, iC, aR, iD, iE, dE, iF, dF int32
	var iG, dG, dH, iH, iI, iJ, iK, iL, iM, E, iN, iO, iP, bM, iQ, bN int32
	var iR, dI, ah, iS, bO, iT, dJ, bP, bQ, dK, iU, ai, iV, iW, aS, iX int32
	var l, dL, dM, dN, aj, ak, al, am, an, iY, bR, dO, iZ, aT, bS, aU int32
	var i0, i1, i2, i3, i4, i5, bT, i6, i7, i8, aV, bU, dP, i9, ja, jb int32
	var jc, jd, je, jf, dQ, jg, jh, bV, ji, dR, jj, jk, jl, dS, jm, jn int32
	var jo, jp, jq, jr, js, jt, bW, ju, jv, jw, jx, jy, ao, bX, bY, aW int32
	var bZ, b0, b1, b2, b3, jz, T, jA, jB, jC, jD, jE, aX, jF, jG, jH int32
	var jI, aY, dT, dU, dV, jJ, jK, jL, jM, jN, jO, jP, dW, jQ, jR, dX int32
	var aZ, ap, b4, dY, dZ, jS, a0, d0, jT, jU, a1, a2, a3, b5, jV, d1 int32
	var jW, jX, d2, d3, jY, jZ, j0, j1, j2, j3, j4, a4, j5, j6, j7, d4 int32
	var j8, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, j9, ef, a5, aq, U int32
	var a6, a7, a8, a9, ba, bb, ka, kb, b6, kc, kd, ke, kf, kg, kh, b7 int32
	var ki, kj, kk, F, b8, eg, kl, km, kn, ko, kp, kq, kr, b9, ks, kt int32
	var eh, N, ku, kv, kw, ei, kx, ej, ca, ek, el, ky, kz, cb, em, cc int32
	var en, kA, kB, eo, ep, eq, er, cd, ce, cf, kC, es, bc, kD, kE, kF int32
	var et, kG, kH, kI, kJ, kK, kL, kM, bd, kN, kO, kP, kQ, kR, kS, kT int32
	var cg, kU, eu, kV, kW, ch, kX, ev, kY, kZ, ew, ex, k0, k1, k2, k3 int32
	var k4, ey, k5, k6, k7, k8, k9, ez, la, lb, eA, lc, ld, le, lf, lg int32
	var lh, ci, li, lj, lk, ll, lm, n, o, p, q, r, s, t, u, v int32
	var w, x, ln, lo, lp, lq, lr, ls, k, lt, lu, lv, eB, lw, lx, ly int32
	var lz, lA, lB, lC, eC, lD, lE, lF, lG, lH int32
	_, _ = jj, kD
	e = 0
	eD = m.G1
	if eD == 2 {
		goto y
	}
	be = l1
z:
	eK = m.G1
	if eK == 2 {
		goto A
	}
	cj = e
B:
	eR = m.G1
	if eR == 0 {
		goto C
	}
	f = be
D:
	eX = m.G1
	cl = 0
	if base.B2i32(eX == cl)|base.B2i32(cj == cl) != 0 {
		goto E
	}
F:
	lx = m.G1
	if lx == 0 {
		goto G
	}
	m.StepsLeft = b
	return
y:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	be = eJ
	goto z
H:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	eC = 4
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + eC
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = eB
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + eC
	m.StepsLeft = b
	return
A:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cj = eQ
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[84])))
	as = *(*int32)(unsafe.Add(a, uint32(ar+76)))
	bf = ar + 48
	*(*int32)(unsafe.Add(a, uint32(as+24))) = bf
	eS = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, _consts[23])) = bf
	*(*int32)(unsafe.Add(a, uint32(eS+228))) = bf
	eT = *(*int32)(unsafe.Add(a, uint32(as+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+36)))
	if eU != as {
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, _consts[85]))
	if eV <= 0 {
		goto k
	}
	ck = ar - -64
	eW = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = eW | 8
k:
	f = ar
	goto D
E:
	cm = 0
	eY = m.G1
	if eY == 2 {
		goto I
	}
	cn = e
	co = cm
	V = f
	cp = cm
	cq = e
	cr = e
	y = e
	cs = e
	z = e
	A = e
J:
	fd = m.G1
	if fd == 2 {
		goto K
	}
	j = e
L:
	fk = m.G1
	if fk == 0 {
		goto M
	}
	c = cn
	bj = co
	W = V
	O = cp
	au = cq
	B = cr
	C = cs
N:
	ft = m.G1
	cz = 0
	if base.B2i32(ft == cz)|base.B2i32(j == cz) != 0 {
		goto O
	}
	h = bj
P:
	fw = m.G1
	if fw == 0 {
		goto Q
	}
R:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(j == 1) != 0 {
		goto S
	}
	bm = au
T:
	f3 = m.G1
	if f3 != 0 {
		goto U
	}
	X = base.B2i32(bm == 0)
V:
	f4 = m.G1
	if f4 == 0 {
		goto W
	}
	Y = W
X:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(j == 2) != 0 {
		goto Y
	}
	P = X
Z:
	gH = m.G1
	if gH == 0 {
		goto aa
	}
	G = Y
	c0 = P
ab:
	gQ = m.G1
	if gQ == 0 {
		goto ac
	}
	ac = h
	R = O
	H = c0
	aB = B
	aC = y
	I = C
	J = z
	K = A
ad:
	hb = m.G1
	if hb == 0 {
		goto ae
	}
	aD = aB
	aE = aC
af:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(j == 3) != 0 {
		goto ag
	}
ah:
	di = aD
	bB = aE
ai:
	hg = m.G1
	if hg == 0 {
		goto aj
	}
	aF = di
ak:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(j == 4) != 0 {
		goto al
	}
	ae = aF
am:
	h3 = m.G1
	if h3 == 0 {
		goto an
	}
	aJ = ac
	af = bB
ao:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
	bN = aJ
aq:
	iR = m.G1
	if iR == 0 {
		goto ar
	}
	l = bN
	dL = G
	dM = R
	dN = H
	aj = ae
	ak = af
	al = I
	am = J
	an = K
as:
	iY = m.G1
	if iY == 0 {
		goto at
	}
	aT = dL
	bS = dM
	aU = dN
au:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(j == 6) != 0 {
		goto av
	}
aw:
	jy = m.G1
	if jy == 0 {
		goto ax
	}
	ao = l
	bX = aT
	bY = bS
	aW = aU
	bZ = aj
	b0 = ak
	b1 = al
	b2 = am
	b3 = an
ay:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(j == 7) != 0 {
		goto az
	}
	d5 = bY
aA:
	d6 = ao
	d7 = bX
	d8 = d5
	d9 = aW
	ea = bZ
	eb = b0
	ec = b1
	ed = b2
	ee = b3
aB:
	j9 = m.G1
	if j9 != 0 {
		goto aC
	}
	ef = 1
aD:
	a5 = d6
	aq = ef
	U = d8
	a6 = d9
	a7 = ea
	a8 = eb
	a9 = ec
	ba = ed
	bb = ee
d:
	ka = m.G1
	if ka == 0 {
		goto aE
	}
	b6 = a5
aF:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(j == 8) != 0 {
		goto aG
	}
aH:
	lm = m.G1
	if lm == 0 {
		goto aI
	}
	eB = f
aJ:
	lw = m.G1
	if lw == 1 {
		goto H
	}
	goto F
I:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 40
	e2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(i)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = e4
	co = fc
	V = e3
	cp = e6
	cq = e5
	cr = e7
	y = e8
	cs = e9
	z = fa
	A = fb
	goto J
a:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = x
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = w
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 40
	eB = n
	goto aJ
K:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	j = fj
	goto L
M:
	fl = m.G0
	g = fl - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = V
	fm = *(*int32)(unsafe.Add(a, uint32(V+76)))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[86]))))
	if fn&8 != 0 {
		goto aK
	}
aL:
	fq = *(*int32)(unsafe.Add(a, uint32(g)+44))
	at = *(*int32)(unsafe.Add(a, uint32(fq+24)))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 10
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bg
	cu = 12
	cv = *(*int32)(unsafe.Add(a, uint32(at+cu)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(at+28)))
	bh = *(*int32)(unsafe.Add(a, uint32(cw+16)))
	cx = *(*int32)(unsafe.Add(a, uint32(bh+44)))
	fr = *(*int32)(unsafe.Add(a, uint32(cw+cu)))
	cy = base.B2i32(cx != fr)
	if cy == bg {
		goto aM
	}
	bi = bg
aN:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bi
	c = g
	bj = bi
	W = at
	O = cv
	au = cy
	B = cx
	C = bh
	goto N
aK:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ct = fo + 248
	fp = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = fp + 1
	goto aL
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(bh+48)))
	bi = fs
	goto aN
O:
	m.StepsLeft = b - 1
	fu = Fn4561(m, 24600)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		n = f
		o = bj
		p = W
		q = O
		r = au
		s = B
		t = y
		u = C
		v = z
		w = A
		x = 0
		goto a
	}
	h = fu
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	goto R
S:
	fy = m.G1
	if fy == 2 {
		goto aO
	}
	d = h
	cB = 0
aP:
	fF = m.G0
	fG = m.G1
	if fG != 0 {
		goto aQ
	}
	bk = fF
aR:
	fH = m.G1
	fI = m.G1
	if fI == 2 {
		goto aS
	}
	cC = 0
aT:
	if base.B2i32(fH == 0)|base.B2i32(cC == 0) != 0 {
		goto aU
	}
	cE = d
aV:
	fS = m.G1
	if fS == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cH = 1
	f2 = m.G1
	if f2 == cH {
		n = f
		o = h
		p = W
		q = O
		r = au
		s = B
		t = y
		u = C
		v = z
		w = A
		x = cH
		goto a
	}
	bm = cG
	goto T
aX:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = d
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bk
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	cG = 0
	goto l
aO:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(cA)))
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	d = fD
	cB = fE
	goto aP
aQ:
	bk = cB
	goto aR
aS:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cC = fO
	goto aT
aU:
	fP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	switch fP {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	case 3:
		goto a0
	}
	m.StepsLeft = b - 1
	Fn9721(m, 16981085, 16908010, 108, 16851228)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fR = m.G1
	if fR == 1 {
		goto aX
	}
	cE = bl
	goto aV
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	m.StepsLeft = b - 1
	Fn9847(m, d)
	a = m.M
	b = m.StepsLeft
	bl = -1
	goto e
a0:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = 2
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	bl = fQ
	goto e
aZ:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = 2
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = cD
	bl = cD
	goto e
aW:
	m.G0 = bk
	cG = cE
	goto l
U:
	X = bm
	goto V
W:
	if X != 0 {
		G = W
		c0 = X
		goto ab
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = f5
	goto X
Y:
	Z = 0
	f7 = m.G1
	if f7 == 2 {
		goto a1
	}
	aw = Y
	cI = Z
	cJ = Z
	cK = Z
a2:
	gg = m.G1
	if gg == 2 {
		goto a3
	}
	cL = Z
a4:
	gn = m.G1
	gp = m.G1
	if gp != 0 {
		goto a5
	}
	cM = 12
	cN = *(*int32)(unsafe.Add(a, uint32(aw+cM)))
	cO = 16
	cP = cN + cO
	gq = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+cO)))
	gr = *(*int32)(unsafe.Add(a, uint32(cS+44)))
	gs = *(*int32)(unsafe.Add(a, uint32(cR+cM)))
	if gr == gs {
		goto a6
	}
	bn = cQ
a7:
	cT = *(*int32)(unsafe.Add(a, uint32(cN+20)))
	bo = gq
	bp = cT
	bq = bn
	cU = base.B2i32(bn == cT)
a8:
	if cU != 0 {
		goto a9
	}
	cV = 1
ba:
	br = 0
	gu = m.G1
	if base.B2i32(gu == br)|base.B2i32(cL == br) != 0 {
		goto bb
	}
	cW = br
bc:
	if cW != 0 {
		goto bd
	}
be:
	gw = m.G1
	if gw == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gG = m.G1
	if gG == 1 {
		n = f
		o = h
		p = Y
		q = O
		r = X
		s = B
		t = y
		u = C
		v = z
		w = A
		x = 2
		goto a
	}
	P = cX
	goto Z
a1:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 16
	gb = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(av)))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = gc
	cI = gf
	cJ = gd
	cK = ge
	goto a2
bg:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bo
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	cX = 0
	goto m
a3:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cL = gm
	goto a4
a5:
	bo = cI
	bp = cJ
	bq = cK
	cU = Z
	goto a8
a6:
	gt = *(*int32)(unsafe.Add(a, uint32(cS+48)))
	bn = gt
	goto a7
a9:
	cV = gn
	goto ba
bb:
	cW = cV
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn9060(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bg
	}
	goto be
bf:
	cX = bo
	goto m
aa:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = O
	gI = m.G0
	bs = gI - 16
	m.G0 = bs
	if h == 0 {
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[92]))
	if gJ != 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn9834(m, h)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = bs + 16
	bv = 1
	gO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(gO+24)))
	Q = *(*int32)(unsafe.Add(a, uint32(gP+76)))
	switch P - 6 {
	case 0:
		a5 = Q
		aq = bv
		U = Q
		a6 = P
		a7 = B
		a8 = y
		a9 = C
		ba = z
		bb = A
		goto d
	default:
		ao = Q
		bX = bv
		bY = Q
		aW = P
		bZ = B
		b0 = y
		b1 = C
		b2 = z
		b3 = A
		goto ay
	case 2:
		l = Q
		dL = bv
		dM = Q
		dN = P
		aj = B
		ak = y
		al = C
		am = z
		an = A
		goto as
	}
bh:
	cY = *(*int32)(unsafe.Add(a, _consts[93]))
	if cY == 0 {
		goto bi
	}
	aa = cY
bj:
	if aa == 0 {
		ay = aa
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, _consts[94]))
	if gL != 0 {
		ay = aa
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aa+328)))
	m.StepsLeft = b - 1
	Fn4507(m, gM, h)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	gN = Fn4417(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, gN, h)
	a = m.M
	b = m.StepsLeft
	goto f
bi:
	bt = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bt
	bu = 0
	if bt == bu {
		ay = bu
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if cZ == 0 {
		ay = bu
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	aa = gK
	goto bj
ac:
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(G+12))) = c + bw
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	az = *(*int32)(unsafe.Add(a, uint32(ab+bw)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[95])))
	c2 = c1 + 20
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c1+bw))))
	if gR&1 == 0 {
		goto bk
	}
	c3 = c2
bl:
	c4 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if c4 < 2 {
		bx = c + 12
		goto n
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if gT&32 != 0 {
		bx = az + 12
		goto n
	}
	gU = *(*int32)(unsafe.Add(a, uint32(az+20)))
	bx = gU
n:
	c5 = ab + 16
	c6 = 2
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	gV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c7 = 24
	gW = *(*int32)(unsafe.Add(a, uint32(gV+c7)))
	*(*int32)(unsafe.Add(a, uint32(gW+76))) = c6
	gX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gY = *(*int32)(unsafe.Add(a, uint32(gX+c7)))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[95])))
	c8 = g0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(c8+20)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if c9 != 3 {
		goto bn
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(by+4)))
	c8 = g1
	goto bm
bk:
	gS = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = gS
	goto bl
o:
	*(*int32)(unsafe.Add(a, uint32(gY - -64))) = dc
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dd = 24
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+dd)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(g6+68))) = bA
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+dd)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+28)))
	de = *(*int32)(unsafe.Add(a, uint32(g9+12)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(de+22))))
	ac = ab
	R = bA
	H = c3
	aB = de
	aC = base.B2i32(ha&8 == bA)
	I = bx
	J = c4
	K = c5
	goto ad
p:
	dc = 0
	goto o
bo:
	aA = *(*int32)(unsafe.Add(a, uint32(by+8)))
	if aA == 0 {
		goto p
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if g2&2 == 0 {
		goto bp
	}
	db = aA
bq:
	dc = db
	goto o
bn:
	if c9 == 2 {
		goto p
	}
	goto bo
bp:
	da = aA
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(da-4)))
	bz = g3 & -4
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if g4&2 == 0 {
		da = bz
		goto br
	}
	db = bz
	goto bq
ae:
	if aC != 0 {
		di = aB
		bB = aC
		goto ai
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dg = 8
	hc = *(*int32)(unsafe.Add(a, uint32(df+dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(df+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 524288
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(dh+dg)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hd
	aD = aB + 16
	aE = c + 52
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9069(m, aE, aD, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		n = f
		o = ac
		p = G
		q = R
		r = H
		s = aD
		t = aE
		u = I
		v = J
		w = K
		x = 3
		goto a
	}
	goto ah
aj:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[95])))
	aF = hi
	goto ak
al:
	aG = 0
	hk = m.G1
	if hk == 2 {
		goto bs
	}
	L = aF
	dj = aG
	dk = aG
bt:
	hs = m.G1
	if hs == 2 {
		goto bu
	}
	bD = aG
bv:
	hz = m.G1
	if hz == 0 {
		goto bw
	}
	bF = dj
	ad = dk
	dn = aG
bx:
	hD = m.G1
	if hD == 0 {
		goto by
	}
	aH = bF
bz:
	hG = m.G1
	if aH != 0 {
		goto bA
	}
	do = 1
bB:
	bG = 0
	hH = m.G1
	if base.B2i32(hH == bG)|base.B2i32(bD == bG) != 0 {
		goto bC
	}
	dp = bG
bD:
	if dp != 0 {
		goto bE
	}
bF:
	hJ = m.G1
	if hJ == 0 {
		goto bG
	}
	bH = ad
bH:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bD == 1) != 0 {
		goto bI
	}
	aI = L
bJ:
	hO = m.G1
	if hO == 0 {
		goto bK
	}
	ds = aH
bL:
	dt = ds
bM:
	hS = m.G1
	if hS == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h2 = m.G1
	if h2 == 1 {
		n = f
		o = ac
		p = G
		q = R
		r = H
		s = aF
		t = bB
		u = I
		v = J
		w = K
		x = 4
		goto a
	}
	ae = dw
	goto am
bs:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bC)))
	hq = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	L = hp
	dj = hr
	dk = hq
	goto bt
r:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = dv
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aH
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	dw = 0
	goto q
bu:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bD = hy
	goto bv
bw:
	dl = L + 20
	dm = 0
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if hA&1 == dm {
		goto bO
	}
	bE = dl
bP:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	bF = dm
	ad = bE
	dn = base.B2i32(hC&8 == 0)
	goto bx
bO:
	hB = *(*int32)(unsafe.Add(a, uint32(dl)))
	bE = hB
	goto bP
by:
	if dn != 0 {
		dt = bF
		goto bM
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+2)))
	aH = hF & 64
	goto bz
bA:
	do = hG
	goto bB
bC:
	dp = do
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn6376(m, L, ad)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		du = ad
		dv = 0
		goto r
	}
	goto bF
bG:
	hK = *(*int32)(unsafe.Add(a, _consts[96]))
	bH = hK
	goto bH
bI:
	m.StepsLeft = b - 1
	hM = Fn8456(m, L, bH)
	a = m.M
	b = m.StepsLeft
	dq = 1
	hN = m.G1
	if hN == dq {
		du = bH
		dv = dq
		goto r
	}
	aI = hM
	goto bJ
bK:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if hP&32 != 0 {
		goto bQ
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	dr = hQ
bR:
	hR = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	ds = hR
	goto bL
bQ:
	dr = aI + 12
	goto bR
bN:
	dw = dt
	goto q
an:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4+24)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	aJ = h6
	af = h5
	goto ao
ap:
	aK = 0
	h8 = m.G1
	if h8 == 2 {
		goto bS
	}
	ag = af
	S = H
	aL = J
	aM = I
	aN = aJ
	aO = aK
	bJ = ae
	dx = aK
bT:
	im = m.G1
	if im == 2 {
		goto bU
	}
	bK = aK
bV:
	it = m.G1
	iu = m.G1
	if iu != 0 {
		goto bW
	}
	aP = S
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dy != 3 {
		goto bY
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw+20)))
	aP = ix
	goto bX
g:
	iQ = m.G1
	if iQ == 1 {
		n = f
		o = aJ
		p = G
		q = R
		r = H
		s = ae
		t = af
		u = I
		v = J
		w = K
		x = 5
		goto a
	}
	bN = bM
	goto aq
bS:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 32
	ic = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	ie = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(D)+24))
	il = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ag = id
	S = ie
	aL = ig
	aM = ih
	aN = ii
	aO = ij
	bJ = ik
	dx = il
	goto bT
s:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dH
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = aQ
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 32
	bM = 0
	goto g
bU:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bK = is
	goto bV
bW:
	aQ = dx
	dA = aK
bZ:
	if dA != 0 {
		goto b0
	}
	dB = 1
b1:
	if dB != 0 {
		goto b2
	}
	aR = ag
b3:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bK == 1) != 0 {
		goto b4
	}
	dF = aR
b5:
	iG = m.G1
	if iG == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	aQ = dz
	dA = base.B2i32(iy&1 == 0)
	goto bZ
b7:
	dz = 10
	goto t
bY:
	if dy == 2 {
		goto b7
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	dz = iv
	goto t
b0:
	dB = it
	goto b1
b2:
	iz = m.G1
	dC = 0
	if base.B2i32(iz == dC)|base.B2i32(bK == dC) != 0 {
		goto b8
	}
	bL = ag
b9:
	iC = m.G1
	if iC == 0 {
		goto ca
	}
	aR = bL
	goto b3
b8:
	dD = 0
	m.StepsLeft = b - 1
	iA = Fn8809(m, ag, S, aQ, aL, aM, aN, aO, dD)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		dG = ag
		dH = dD
		goto s
	}
	bL = iA
	goto b9
ca:
	bM = bL
	goto g
b4:
	m.StepsLeft = b - 1
	iE = Fn8810(m, aR, S, aQ, aL, aM, aN, aO, bJ)
	a = m.M
	b = m.StepsLeft
	dE = 1
	iF = m.G1
	if iF == dE {
		dG = aR
		dH = dE
		goto s
	}
	dF = iE
	goto b5
b6:
	bM = dF
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	dI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = dI
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iS = m.G0
	bO = iS - 16
	m.G0 = bO
	if ah == 0 {
		goto h
	}
	iT = *(*int32)(unsafe.Add(a, _consts[92]))
	if iT != 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn9834(m, ah)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = bO + 16
	d6 = dI
	d7 = ah
	d8 = R
	d9 = H
	ea = ae
	eb = af
	ec = I
	ed = J
	ee = K
	goto aB
cb:
	dJ = *(*int32)(unsafe.Add(a, _consts[93]))
	if dJ == 0 {
		goto cc
	}
	ai = dJ
cd:
	if ai == 0 {
		aS = ai
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, _consts[94]))
	if iV != 0 {
		aS = ai
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ai+328)))
	m.StepsLeft = b - 1
	Fn4507(m, iW, ah)
	a = m.M
	b = m.StepsLeft
	goto h
c:
	m.StepsLeft = b - 1
	iX = Fn4417(m, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, iX, ah)
	a = m.M
	b = m.StepsLeft
	goto h
cc:
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	bQ = 0
	if bP == bQ {
		aS = bQ
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if dK == 0 {
		aS = bQ
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	ai = iU
	goto cd
at:
	bR = 0
	dO = base.B2i32(l == 5)
	if l == 5 {
		a5 = l
		aq = bR
		U = bR
		a6 = dO
		a7 = aj
		a8 = ak
		a9 = al
		ba = am
		bb = an
		goto d
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aT = iZ
	bS = bR
	aU = dO
	goto au
av:
	i1 = m.G1
	if i1 == 2 {
		goto ce
	}
	aV = aT
	bU = l
	dP = e
cf:
	i9 = m.G1
	if i9 == 2 {
		goto cg
	}
	dQ = e
ch:
	jg = m.G1
	if jg == 0 {
		goto ci
	}
	bV = dP
cj:
	ji = m.G1
	dR = 0
	if base.B2i32(ji == dR)|base.B2i32(dQ == dR) != 0 {
		goto ck
	}
cl:
	jl = m.G1
	if jl == 0 {
		goto cm
	}
u:
	jx = m.G1
	if jx == 1 {
		n = f
		o = l
		p = aT
		q = bS
		r = aU
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = 6
		goto a
	}
	goto aw
ce:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 12
	i5 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	i7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aV = i6
	bU = i7
	dP = i8
	goto cf
cn:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bV
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	goto u
cg:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dQ = jf
	goto ch
ci:
	jh = *(*int32)(unsafe.Add(a, uint32(aV+180)))
	bV = jh
	goto cj
ck:
	m.StepsLeft = b - 1
	jj = Fn3046(m, bV, bU)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto cn
	}
	goto cl
cm:
	dS = aV + 160
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jn = jm & 127
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(jn)
	goto u
ax:
	a5 = l
	aq = 1
	U = l
	a6 = aU
	a7 = aj
	a8 = ak
	a9 = al
	ba = am
	bb = an
	goto d
az:
	T = 0
	jA = m.G1
	if jA == 2 {
		goto co
	}
	aY = aW
	dT = T
	dU = T
	dV = T
cp:
	jJ = m.G1
	if jJ == 2 {
		goto cq
	}
	dW = T
cr:
	jQ = m.G1
	if jQ == 0 {
		goto cs
	}
	aZ = dT
	ap = dU
	b4 = dV
	dY = T
	dZ = T
ct:
	jS = m.G1
	if jS == 0 {
		goto cu
	}
	a3 = ap
	b5 = b4
cv:
	jV = m.G1
	d1 = 0
	if base.B2i32(jV == d1)|base.B2i32(dW == d1) != 0 {
		goto cw
	}
	d2 = a3
cx:
	d3 = d2
cy:
	jY = m.G1
	if jY == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j8 = m.G1
	if j8 == 1 {
		n = f
		o = ao
		p = bX
		q = bY
		r = aW
		s = bZ
		t = b0
		u = b1
		v = b2
		w = b3
		x = 7
		goto a
	}
	d5 = d4
	goto aA
co:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 16
	jE = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(aX)))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = jF
	dT = jI
	dU = jG
	dV = jH
	goto cp
cA:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = 0
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aY
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aZ
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 16
	d4 = 0
	goto v
cq:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	dW = jP
	goto cr
cs:
	jR = m.G0
	dX = jR - 16
	m.G0 = dX
	aZ = dX
	ap = 2
	b4 = 16836732
	dY = 16837126
	dZ = aY - 1
	goto ct
cu:
	switch dZ {
	case 0:
		a0 = dY
		goto i
	case 1:
		goto cB
	case 2:
		goto cC
	case 3:
		goto cD
	case 4:
		a1 = ap
		a2 = b4
	default:
		d3 = ap
		goto cy
	}
j:
	a3 = a1
	b5 = a2
	goto cv
i:
	if ao != 10 {
		goto cE
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = d0
	jT = *(*int32)(unsafe.Add(a, uint32(d0+12)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT+4)))
	a1 = jU
	a2 = a0
	goto j
cB:
	a0 = 16855096
	goto i
cD:
	a1 = ap
	a2 = 16871143
	goto j
cC:
	a0 = 16785588
	goto i
cE:
	a1 = ao
	a2 = a0
	goto j
cw:
	m.StepsLeft = b - 1
	jW = Fn8822(m, b5, a3, aY)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		goto cA
	}
	d2 = jW
	goto cx
cz:
	m.G0 = aZ + 16
	d4 = d3
	goto v
aC:
	ef = d7
	goto aD
aE:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = kb
	goto aF
aG:
	kd = m.G1
	if kd == 2 {
		goto cF
	}
	F = b6
	b8 = aq
	eg = 0
cG:
	kl = m.G1
	if kl == 2 {
		goto cH
	}
	b9 = e
cI:
	ks = m.G1
	if ks == 0 {
		goto cJ
	}
	cd = F
	ce = b8
	cf = eg
cK:
	kC = m.G1
	es = 0
	if base.B2i32(kC == es)|base.B2i32(b9 == es) != 0 {
		goto cL
	}
cM:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(b9 == 1) != 0 {
		goto cN
	}
cO:
	lb = m.G1
	if lb == 0 {
		goto cP
	}
cQ:
	ll = m.G1
	if ll == 1 {
		n = f
		o = b6
		p = aq
		q = U
		r = a6
		s = a7
		t = a8
		u = a9
		v = ba
		w = bb
		x = 8
		goto a
	}
	goto aH
cF:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 12
	kh = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(b7)))
	kj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	F = ki
	b8 = kj
	eg = kk
	goto cG
w:
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = eA
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 4
	lh = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cd
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = cf
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 12
	goto cQ
cH:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	b9 = kr
	goto cI
cJ:
	kt = m.G0
	eh = 16
	N = kt - eh
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = U
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))))
	kv = ku | 3
	*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))) = uint8(kv)
	kw = *(*int32)(unsafe.Add(a, uint32(F+eh)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(F+108))) = 2
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(F+44))) = ei
	*(*int32)(unsafe.Add(a, uint32(F+36))) = ei
	kx = *(*int32)(unsafe.Add(a, _consts[23]))
	ej = *(*int32)(unsafe.Add(a, uint32(kx+24)))
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[97])))
	if ca != 0 {
		goto cR
	}
	el = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = el
	ky = *(*int32)(unsafe.Add(a, uint32(el+28)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky+240)))
	cb = kz
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[98])))
	if em != 0 {
		cb = em
		goto cS
	}
	cc = cb
cT:
	if b8 != 0 {
		goto cU
	}
	eo = U
cV:
	ep = eo & -3
	if ep != 0 {
		goto cW
	}
	eq = 1
cX:
	if ep != 0 {
		goto cY
	}
	er = N + 4
cZ:
	cd = er
	ce = eq
	cf = cc
	goto cK
cR:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[98]))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[97]))) = ek
	cc = ca
	goto cT
cU:
	en = cc - -64
	kA = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = kA | 2
	kB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eo = kB
	goto cV
cW:
	eq = -1
	goto cX
cY:
	er = N + 8
	goto cZ
cL:
	bc = 0
	m.StepsLeft = b - 1
	kD = Fn3771(m, cf, ce, cd, bc, bc, bc)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		eA = bc
		goto w
	}
	goto cM
cN:
	et = 0
	kG = m.G1
	if kG == 2 {
		goto c0
	}
	bd = et
c1:
	kN = m.G1
	if kN == 2 {
		goto c2
	}
	cg = et
c3:
	kU = m.G1
	eu = 0
	if base.B2i32(kU == eu)|base.B2i32(cg == eu) != 0 {
		goto c4
	}
	ch = bd
c5:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(cg == 1) != 0 {
		goto c6
	}
c7:
	kZ = m.G1
	if kZ == 0 {
		goto c8
	}
c9:
	ez = 1
	la = m.G1
	if la == ez {
		eA = ez
		goto w
	}
	goto cO
c0:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bd = kM
	goto c1
x:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = ex
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	ey = 4
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + ey
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = ew
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + ey
	goto c9
c2:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	cg = kT
	goto c3
c4:
	m.StepsLeft = b - 1
	kV = Fn4098(m, bd)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		ew = bd
		ex = 0
		goto x
	}
	ch = kV
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn9722(m, ch)
	a = m.M
	b = m.StepsLeft
	ev = 1
	kY = m.G1
	if kY == ev {
		ew = ch
		ex = ev
		goto x
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3894(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, jd, je, jf, jg, jh, K, ji, jj, jk, jl, jm, jn, jo, jp, L int32
	var fy, aS, aT, aU, aV, fz, au, jq, jr, js, jt, ju, jv, jw, g, jx int32
	var jy, fA, bK, ae, jz, fB, fC, jA, fD, ds, dt, bL, c, ah, jB, aW int32
	var fE, du, dv, dw, jC, fF, jD, jE, fG, fH, jF, dx, fI, jG, fJ, jH int32
	var N, dy, C, e, jI, aX, fK, dz, dA, dB, jJ, fL, jK, jL, fM, fN int32
	var jM, jN, fO, jO, dC, d, jP, bM, dD, dE, jQ, jR, jS, fP, jT, jU int32
	var fQ, jV, f, jW, bN, dF, dG, jX, jY, jZ, fR, j0, j1, fS, j2, dH int32
	var t, j3, j4, j5, j6, fT, fU, j7, bO, j8, bP, j9, ka, bQ, kb, fV int32
	var kc, kd, ke, kf, kg, dI, kh, ki, kj, aY, dJ, fW, kk, kl, km, kn int32
	var ko, kp, kq, fX, kr, aZ, ks, fY, fZ, kt, ku, bR, kv, f0, kw, kx int32
	var bS, ky, kz, kA, kB, kC, kD, dK, kE, kF, kG, dL, kH, bT, kI, kJ int32
	var f1, kK, kL, f2, f3, kM, kN, bU, kO, f4, kP, kQ, kR, kS, kT, dM int32
	var kU, kV, kW, a0, dN, f5, kX, kY, kZ, k0, k1, k2, k3, f6, k4, a1 int32
	var k5, f7, f8, k6, k7, bV, k8, f9, k9, la, bW, lb, lc, ld, le, lf int32
	var lg, dO, lh, li, lj, dP, lk, bX, ll, lm, ln, av, lo, bY, lp, lq int32
	var lr, ls, lt, lu, bZ, lv, lw, lx, ly, b0, dQ, dR, dS, lz, lA, lB int32
	var lC, lD, lE, lF, lG, ga, gb, lH, lI, gc, lJ, lK, lL, lM, lN, lO int32
	var lP, b1, lQ, lR, lS, gd, lT, aw, lU, ge, gf, gg, b2, a2, lV, dT int32
	var dU, lW, gh, lX, lY, lZ, l1, l2, dV, l3, l4, F, gi, l5, l6, l7 int32
	var l8, l9, ma, mb, ax, mc, dW, md, me, gj, gk, dX, mf, gl, mg, mh int32
	var gm, mi, mj, ay, mk, ml, gn, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var gp, mv, mw, gq, mx, a3, a4, my, mz, mA, mB, mC, mD, dY, mE, mF int32
	var mG, mH, b3, af, mI, gr, mJ, mK, mL, mM, mN, dZ, mO, mP, G, gs int32
	var mQ, mR, mS, mT, mU, mV, mW, az, mX, d0, mY, mZ, gt, gu, d1, m0 int32
	var gv, m1, m2, gw, m3, m4, aA, m5, m6, gx, m7, m8, m9, na, nb, nc int32
	var nd, ne, nf, gy, ng, nh, gz, ni, a5, a6, nj, nk, nl, nm, nn, no int32
	var d2, np, nq, nr, ns, nt, gA, nu, nv, nw, nx, ny, d3, nz, nA, H int32
	var gB, nB, nC, nD, nE, nF, nG, nH, aB, nI, d4, nJ, nK, gC, gD, d5 int32
	var nL, gE, nM, nN, gF, nO, nP, aC, nQ, nR, gG, nS, nT, nU, nV, nW int32
	var nX, nY, nZ, n0, gH, n1, n2, gI, n3, a7, a8, n4, n5, n6, n7, n8 int32
	var n9, d6, oa, ob, oc, od, oe, gJ, a9, of, gK, og, b4, oh, oi, oj int32
	var ok, ol, b5, om, on, oo, gL, gM, gN, op, oq, or, os, ot, ou, ov int32
	var d7, ow, ox, d8, gO, oy, b6, b7, d9, oz, gP, oA, oB, ai, oC, ea int32
	var oD, oE, oF, gQ, oG, oH, gR, gS, gT, oI, oJ, oK, oL, oM, oN, b8 int32
	var oO, oP, oQ, gU, oR, eb, oS, gV, oT, gW, gX, gY, ec, oU, gZ, oV int32
	var oW, oX, oY, oZ, g0, o0, ed, o1, o2, o3, o4, o5, o6, o7, ee, o8 int32
	var g1, o9, pa, b9, pb, pc, g2, pd, g3, pe, g4, g5, pf, pg, ph, pi int32
	var pj, pk, g6, pl, pm, pn, g7, po, ef, pp, ca, J, pq, pr, ba, g8 int32
	var ps, cb, pt, pu, pv, pw, px, cc, py, pz, pA, g9, ha, hb, pB, pC int32
	var pD, pE, pF, pG, pH, eg, pI, pJ, eh, hc, pK, cd, ce, ei, pL, hd int32
	var pM, pN, aj, pO, ej, pP, pQ, pR, he, pS, pT, hf, hg, hh, pU, pV int32
	var pW, pX, pY, pZ, cf, p0, p1, p2, hi, p3, ek, p4, hj, p5, p6, cg int32
	var p7, p8, p9, ch, qa, hk, qb, qc, qd, hl, y, qe, ci, qf, qg, hm int32
	var qh, hn, bb, ho, qi, cj, hp, el, em, en, ck, qj, cl, qk, ql, qm int32
	var qn, qo, bc, qp, qq, qr, qs, qt, aD, cm, hq, hr, hs, qu, qv, qw int32
	var qx, qy, qz, qA, eo, qB, qC, am, ht, bd, cn, co, qD, hu, qE, qF int32
	var be, qG, ep, qH, eq, cp, qI, qJ, hv, cq, hw, qK, er, qL, qM, es int32
	var qN, hx, hy, hz, qO, hA, hB, hC, qP, qQ, qR, qS, qT, qU, bf, qV int32
	var qW, qX, hD, qY, cr, qZ, hE, hF, et, cs, q0, ct, q1, q2, q3, q4 int32
	var q5, cu, q6, q7, q8, hG, hH, hI, q9, ra, rb, rc, rd, re, rf, eu int32
	var rg, rh, ev, hJ, ri, cv, cw, ew, rj, hK, rk, rl, ak, rm, ex, rn int32
	var ro, rp, hL, rq, rr, hM, hN, hO, rs, rt, ru, rv, rw, rx, cx, ry int32
	var rz, rA, hP, rB, ey, rC, aE, an, rD, ez, rE, rF, rG, rH, rI, cy int32
	var rJ, rK, rL, rM, aF, ao, hQ, hR, rN, rO, rP, rQ, rR, rS, rT, bg int32
	var rU, rV, hS, O, cz, rW, hT, rX, hU, rY, rZ, eA, r0, U, r1, bh int32
	var r2, r3, r4, r5, hV, r6, eB, r7, bi, r8, cA, cB, r9, sa, sb, sc int32
	var sd, cC, se, hW, sf, sg, hX, eC, sh, cD, cE, cF, cG, si, sj, sk int32
	var sl, sm, sn, cH, so, sp, sq, hY, sr, cI, ss, hZ, st, su, sv, sw int32
	var sx, eD, sy, sz, sA, aG, bj, h0, sB, sC, sD, sE, sF, sG, sH, cJ int32
	var sI, h1, sJ, cK, h2, sK, h3, sL, sM, eE, sN, V, sO, cL, sP, sQ int32
	var sR, sS, h4, sT, eF, sU, aH, sV, sW, sX, h5, sY, eG, eH, eI, sZ int32
	var s0, s1, s2, s3, s4, eJ, s5, s6, s7, cM, s8, u, s9, cN, ta, tb int32
	var cO, tc, h6, td, te, tf, tg, th, eK, ti, tj, tk, bk, eL, h7, tl int32
	var tm, tn, to, tp, tq, tr, h8, ts, bl, tt, h9, ia, tu, tv, cP, tw int32
	var ib, tx, ty, cQ, tz, tA, tB, tC, tD, tE, eM, tF, tG, tH, eN, tI int32
	var cR, tJ, tK, tL, ic, tM, tN, id, ie, tO, tP, cS, tQ, ig, tR, tS int32
	var tT, tU, tV, eO, tW, tX, tY, bm, eP, ih, tZ, t0, t1, t2, t3, t4 int32
	var t5, ii, t6, bn, t7, ij, ik, t8, t9, cT, ua, il, ub, uc, cU, ud int32
	var ue, uf, ug, uh, ui, eQ, uj, uk, ul, eR, um, cV, un, uo, up, im int32
	var aI, uq, in, bo, cW, ur, us, ut, uu, uv, uw, cX, ux, uy, uz, uA int32
	var cY, eS, eT, eU, uB, uC, uD, uE, uF, uG, uH, uI, io, ip, uJ, uK int32
	var iq, uL, uM, uN, uO, uP, uQ, uR, cZ, uS, uT, uU, ir, uV, aJ, uW int32
	var c0, al, uX, uY, uZ, c1, u0, eV, u1, u2, u3, u4, u5, c2, u6, u7 int32
	var u8, u9, aK, ap, is, it, va, vb, vc, vd, ve, vf, vg, bp, vh, vi int32
	var iu, P, c3, vj, iv, vk, iw, vl, vm, eW, vn, W, vo, bq, vp, vq int32
	var vr, vs, ix, vt, eX, vu, br, vv, c4, c5, vw, vx, vy, vz, vA, c6 int32
	var vB, iy, vC, vD, iz, eY, vE, c7, c8, c9, da, vF, vG, vH, vI, vJ int32
	var vK, db, vL, vM, vN, iA, vO, bs, vP, vQ, aL, iB, vR, vS, vT, dc int32
	var vU, vV, dd, vW, eZ, vX, vY, vZ, v0, v1, de, v2, v3, v4, v5, aM int32
	var aq, iC, iD, v6, v7, v8, v9, wa, wb, wc, bt, wd, we, iE, Q, df int32
	var wf, iF, wg, iG, wh, wi, e0, wj, X, wk, bu, wl, wm, wn, wo, iH int32
	var wp, e1, wq, bv, wr, dg, dh, ws, wt, wu, wv, ww, di, wx, iI, wy int32
	var wz, iJ, e2, wA, dj, dk, dl, dm, wB, wC, wD, wE, wF, wG, dn, wH int32
	var wI, wJ, iK, wK, iL, R, Y, Z, aa, wL, aN, bw, bx, by, bz, bA int32
	var bB, wM, wN, wO, iM, do, e3, e4, e5, e6, e7, wP, wQ, dp, wR, wS int32
	var wT, iN, iO, e8, iP, iQ, iR, iS, wU, wV, e9, wW, wX, wY, h, i int32
	var j, k, l, n, o, p, wZ, w0, w1, w2, w3, w4, S, w5, w6, w7 int32
	var fa, w8, w9, xa, D, A, z, iT, xb, ar, xc, xd, fb, fc, xe, fd float64
	var fe, iU, xf, bC, aO, iV, E, xg, as, xh, xi, ff, fg, xj, fh, fi float64
	var iW, xk, bD, aP, B, xl, at, xm, xn, fj, fk, xo, fl, fm, iX, xp float64
	var bE, aQ, I, iY, iZ, i0, i1, fn, bF, i2, bG, fo, i3, i4, i5, i6 float64
	var dq, fp, i7, i8, i9, aR, dr, fq, T, xq, fr, xr, fs, v, w, x float64
	var xs, ft, xt, fu, ab, ac, ad, bH, bI, bJ, fv, fw, fx, ja, jb, jc float64
	var q, r, s float64
	ag = 0
	fa = float64(0)
	jd = m.G1
	if jd == 2 {
		goto aj
	}
	L = l0
	fy = ag
	aS = ag
	aT = ag
	aU = ag
	aV = ag
	fz = ag
	au = ag
	D = fa
	A = fa
	z = fa
ak:
	jq = m.G1
	if jq == 2 {
		goto al
	}
	g = ag
am:
	jx = m.G1
	if jx == 0 {
		goto an
	}
	bK = fy
	ae = fz
ao:
	jz = m.G1
	if jz == 0 {
		goto ap
	}
	dt = bK
	bL = aT
	c = aU
	ah = aV
aq:
	jB = m.G1
	if jB == 0 {
		goto ar
	}
	dv = dt
	dw = aS
as:
	jC = m.G1
	fF = 0
	if base.B2i32(jC == fF)|base.B2i32(g == fF) != 0 {
		goto at
	}
au:
	jE = m.G1
	if jE == 0 {
		goto av
	}
	fG = dv
	fH = dw
aw:
	jF = m.G1
	if jF == 0 {
		goto ax
	}
	N = L
	dy = fG
	C = fH
	e = au
ay:
	jI = m.G1
	if jI == 0 {
		goto az
	}
	dA = dy
	dB = bL
aA:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(g == 1) != 0 {
		goto aB
	}
aC:
	jL = m.G1
	if jL == 0 {
		goto aD
	}
	fM = dA
	fN = dB
aE:
	jM = m.G1
	if jM == 0 {
		goto aF
	}
	dC = fM
	d = fN
aG:
	jP = m.G1
	if jP == 0 {
		goto aH
	}
	dE = dC
aI:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 2) != 0 {
		goto aJ
	}
aK:
	jS = m.G1
	if jS == 0 {
		goto aL
	}
	fP = dE
aM:
	jT = m.G1
	if jT == 0 {
		goto aN
	}
	f = fP
aO:
	jW = m.G1
	if jW == 0 {
		goto aP
	}
	dG = ah
aQ:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(g == 3) != 0 {
		goto aR
	}
aS:
	jZ = m.G1
	if jZ == 0 {
		goto aT
	}
	fR = dG
aU:
	j0 = m.G1
	if j0 == 0 {
		goto aV
	}
	dH = N
	t = fR
aW:
	j3 = m.G1
	if j3 == 0 {
		goto aX
	}
	bO = dH
aY:
	j8 = m.G1
	if j8 == 0 {
		goto aZ
	}
	bP = bO
a0:
	j9 = m.G1
	if j9 == 0 {
		goto a1
	}
	bQ = bP
a2:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(g == 4) != 0 {
		goto a3
	}
	bT = bQ
a4:
	kI = m.G1
	if kI == 0 {
		goto a5
	}
	f1 = bT
a6:
	kK = m.G1
	if kK == 0 {
		goto a7
	}
	bU = f1
a8:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(g == 5) != 0 {
		goto a9
	}
	bX = bU
ba:
	ll = m.G1
	if ll == 0 {
		goto bb
	}
	av = bX
f:
	lo = m.G1
	if lo == 0 {
		goto bc
	}
	bY = av
bd:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(g == 6) != 0 {
		goto be
	}
	aw = bY
bf:
	lU = m.G1
	if lU != 0 {
		goto bg
	}
	ge = base.B2i32(aw == 10)
	if aw == 10 {
		iM = aw
		do = f
		e3 = ge
		e4 = d
		e5 = c
		e6 = t
		e7 = e
		fv = D
		fw = A
		fx = z
		goto bh
	}
	gf = ge
	gg = base.B2i32(aw&-3 != 0)
bi:
	b2 = gf
	a2 = gg
K:
	if a2 != 0 {
		goto bj
	}
	iT = math.Float64frombits(uint64(0x7ff0000000000000))
bk:
	lV = m.G1
	if lV == 0 {
		b3 = a2
		af = b2
		E = iT
		goto bl
	}
	dT = a2
	dU = b2
bm:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(g == 7) != 0 {
		goto bn
	}
	iV = D
bo:
	b3 = dT
	af = dU
	E = iV
bl:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(g == 8) != 0 {
		goto bp
	}
	B = A
bq:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(g == 9) != 0 {
		goto br
	}
	I = z
bs:
	oe = m.G1
	if oe == 0 {
		goto bt
	}
	a9 = b3
	T = E
bu:
	of = m.G1
	if a9 != 0 {
		goto bv
	}
	gK = 1
bw:
	if gK != 0 {
		goto bx
	}
	gV = a9
by:
	oT = m.G1
	if oT == 0 {
		goto bz
	}
	ec = gV
bA:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(g == 11) != 0 {
		goto bB
	}
	ef = ec
bC:
	pp = m.G1
	if pp == 0 {
		R = ef
		Y = f
		Z = af
		aa = c
		ab = T
		ac = B
		ad = I
		goto b
	}
	ca = ef
	J = af
	v = T
	w = B
	x = I
u:
	pq = m.G1
	pr = m.G1
	if pr != 0 {
		goto bD
	}
	ba = base.B2i32(d != 2)
bE:
	if ba != 0 {
		goto bF
	}
	g8 = 1
bG:
	if g8 != 0 {
		goto bH
	}
	hj = ba
bI:
	p5 = m.G1
	if p5 == 0 {
		goto bJ
	}
	cg = hj
bK:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(g == 13) != 0 {
		goto bL
	}
	ch = cg
bM:
	qa = m.G1
	if ch != 0 {
		goto bN
	}
	hk = 1
bO:
	if hk != 0 {
		goto bP
	}
	y = f
bQ:
	qe = m.G1
	if qe != 0 {
		goto bR
	}
	ci = base.B2i32(y == 1)
bS:
	qf = m.G1
	if qf == 0 {
		goto bT
	}
	en = ci
	ck = J
bU:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(g == 15) != 0 {
		goto bV
	}
	cr = en
bW:
	qZ = m.G1
	if qZ == 0 {
		goto bX
	}
	hF = cr
bY:
	et = hF
	cs = ck
bZ:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(g == 16) != 0 {
		goto b0
	}
	ey = et
b1:
	rC = m.G1
	if rC == 0 {
		R = ey
		Y = y
		Z = cs
		aa = c
		ab = v
		ac = w
		ad = x
		goto b
	}
	aE = ey
	an = cs
l:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(g == 17) != 0 {
		goto b2
	}
	cI = aE
b3:
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(g == 18) != 0 {
		goto b4
	}
	u = an
b5:
	s9 = m.G1
	if s9 != 0 {
		goto b6
	}
	cN = base.B2i32(u&1 == 0)
b7:
	ta = m.G1
	if ta == 0 {
		goto b8
	}
	cO = cN
b9:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(g == 19) != 0 {
		goto ca
	}
	cR = cO
cb:
	tJ = m.G1
	if tJ == 0 {
		goto cc
	}
	ic = cR
cd:
	tM = m.G1
	if tM == 0 {
		goto ce
	}
	cS = ic
cf:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(g == 20) != 0 {
		goto cg
	}
	cV = cS
ch:
	un = m.G1
	if un == 0 {
		goto ci
	}
	aI = cV
g:
	uq = m.G1
	if uq == 0 {
		goto cj
	}
	bo = aI
	cW = c
ck:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(g == 21) != 0 {
		goto cl
	}
	aJ = cW
cm:
	uW = m.G1
	if uW == 0 {
		goto cn
	}
co:
	c0 = bo
	al = aJ
L:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(g == 22) != 0 {
		goto cp
	}
	c1 = c0
cq:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(g == 23) != 0 {
		goto cr
	}
	bs = c1
cs:
	vP = m.G1
	vQ = m.G1
	if vQ != 0 {
		goto ct
	}
	aL = base.B2i32(t == 0)
cu:
	if aL != 0 {
		goto cv
	}
	iB = 1
cw:
	if iB == 0 {
		dd = bs
		goto M
	}
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(g == 24) != 0 {
		goto cx
	}
	dc = bs
cy:
	vU = m.G1
	if vU == 0 {
		goto cz
	}
	dd = dc
M:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(g == 25) != 0 {
		goto cA
	}
	iL = dd
cB:
	R = iL
	Y = aL
	Z = u
	aa = al
	ab = v
	ac = w
	ad = x
b:
	wL = m.G1
	if wL == 0 {
		goto cC
	}
	aN = R
	bw = Y
	bx = Z
	by = d
	bz = aa
	bA = t
	bB = e
	bH = ab
	bI = ac
	bJ = ad
v:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(g == 26) != 0 {
		goto cD
	}
cE:
	wO = m.G1
	if wO == 0 {
		goto cF
	}
	iM = aN
	do = bw
	e3 = bx
	e4 = by
	e5 = bz
	e6 = bA
	e7 = bB
	fv = bH
	fw = bI
	fx = bJ
bh:
	wP = m.G1
	if wP == 0 {
		goto cG
	}
	dp = iM
cH:
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(g == 27) != 0 {
		goto cI
	}
cJ:
	wT = m.G1
	if wT == 0 {
		goto cK
	}
	iN = dp
	iO = do
	e8 = e3
	iP = e4
	iQ = e5
	iR = e6
	iS = e7
	ja = fv
	jb = fw
	jc = fx
cL:
	wU = m.G1
	if wU == 0 {
		goto cM
	}
	e9 = iN
cN:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(g == 28) != 0 {
		goto cO
	}
cP:
	wY = m.G1
	if wY == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 56
	jh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(K)))
	jj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(K)+20))
	jn = *(*int32)(unsafe.Add(a, uint32(K)+24))
	w8 = *(*float64)(unsafe.Add(a, uint32(K)+28))
	jo = *(*int32)(unsafe.Add(a, uint32(K)+36))
	w9 = *(*float64)(unsafe.Add(a, uint32(K)+40))
	xa = *(*float64)(unsafe.Add(a, uint32(K)+48))
	jp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = ji
	fy = jp
	aS = jj
	aT = jk
	aU = jm
	aV = jl
	fz = jn
	au = jo
	D = w8
	A = w9
	z = xa
	goto ak
a:
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = p
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + 4
	w4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(w4)))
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
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 + 56
	m.StepsLeft = b
	return 0
al:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	g = jw
	goto am
an:
	jy = m.G0
	fA = jy - 16
	m.G0 = fA
	bK = base.B2i32(L == 0)
	ae = fA
	goto ao
ap:
	if bK != 0 {
		aN = L
		bw = bK
		bx = aS
		by = aT
		bz = aU
		bA = aV
		bB = au
		bH = D
		bI = A
		bJ = z
		goto v
	}
	fB = L & 3
	if fB != 0 {
		aN = L
		bw = fB
		bx = aS
		by = aT
		bz = aU
		bA = aV
		bB = au
		bH = D
		bI = A
		bJ = z
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	jA = base.B2i32(fC&31 != 12)
	if fC&31 != 12 {
		aN = L
		bw = jA
		bx = aS
		by = aT
		bz = aU
		bA = aV
		bB = au
		bH = D
		bI = A
		bJ = z
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ds = fD & -2
	dt = ds
	bL = fD
	c = ds
	ah = ds
	goto aq
ar:
	aW = dt
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = base.B2i32(aW == 17959472)
	if aW == 17959472 {
		fG = aW
		fH = fE
		goto aw
	}
	du = *(*int32)(unsafe.Add(a, uint32(aW+52)))
	if du != 0 {
		aW = du
		goto cR
	}
	dv = du
	dw = fE
	goto as
at:
	m.StepsLeft = b - 1
	Fn3988(m, c, 17959472)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		h = L
		i = dv
		j = dw
		k = bL
		l = c
		n = ah
		o = au
		q = D
		r = A
		s = z
		p = 0
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dx = L + 20
	fI = bL & 1
	if fI != 0 {
		goto cS
	}
	jG = *(*int32)(unsafe.Add(a, uint32(dx)))
	fJ = jG
cT:
	jH = *(*int32)(unsafe.Add(a, uint32(fJ+48)))
	N = dx
	dy = ah
	C = fI
	e = jH
	goto ay
cS:
	fJ = dx
	goto cT
az:
	aX = dy
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = base.B2i32(aX == 17959472)
	if aX == 17959472 {
		fM = aX
		fN = fK
		goto aE
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if dz != 0 {
		aX = dz
		goto cU
	}
	dA = dz
	dB = fK
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3988(m, c, 17959472)
	a = m.M
	b = m.StepsLeft
	fL = 1
	jK = m.G1
	if jK == fL {
		h = N
		i = dA
		j = C
		k = dB
		l = c
		n = ah
		o = e
		q = D
		r = A
		s = z
		p = fL
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if C != 0 {
		goto cV
	}
	jN = *(*int32)(unsafe.Add(a, uint32(N)))
	fO = jN
cW:
	jO = *(*int32)(unsafe.Add(a, uint32(fO+52)))
	dC = ah
	d = jO
	goto aG
cV:
	fO = N
	goto cW
aH:
	bM = dC
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == 17959472 {
		fP = bM
		goto aM
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bM+52)))
	if dD != 0 {
		bM = dD
		goto cX
	}
	dE = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3988(m, c, 17959472)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		h = N
		i = dE
		j = C
		k = d
		l = c
		n = ah
		o = e
		q = D
		r = A
		s = z
		p = 2
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if C != 0 {
		goto cY
	}
	jU = *(*int32)(unsafe.Add(a, uint32(N)))
	fQ = jU
cZ:
	jV = *(*int32)(unsafe.Add(a, uint32(fQ+56)))
	f = jV
	goto aO
cY:
	fQ = N
	goto cZ
aP:
	bN = ah
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 17959472 {
		fR = bN
		goto aU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bN+52)))
	if dF != 0 {
		bN = dF
		goto c0
	}
	dG = dF
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3988(m, c, 17959472)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		h = N
		i = f
		j = C
		k = d
		l = c
		n = dG
		o = e
		q = D
		r = A
		s = z
		p = 3
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if C != 0 {
		goto c1
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(N)))
	fS = j1
c2:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(fS+60))))
	dH = base.B2i32(e == 0)
	t = j2
	goto aW
c1:
	fS = N
	goto c2
aX:
	if dH != 0 {
		goto N
	}
	if e&3 != 0 {
		goto N
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if j4&31 == 4 {
		goto O
	}
N:
	if d == 0 {
		goto P
	}
	if d&3 != 0 {
		goto P
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if j5&31 == 4 {
		goto O
	}
P:
	j6 = base.B2i32(f == 0)
	if f == 0 {
		ca = j6
		J = C
		v = D
		w = A
		x = z
		goto u
	}
	fT = f & 3
	if fT != 0 {
		ca = fT
		J = C
		v = D
		w = A
		x = z
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f)))
	j7 = base.B2i32(fU&31 != 4)
	if fU&31 != 4 {
		ca = j7
		J = C
		v = D
		w = A
		x = z
		goto u
	}
O:
	bO = base.B2i32(d != 2)
	goto aY
aZ:
	if bO != 0 {
		dT = bO
		dU = C
		goto bm
	}
	bP = base.B2i32(f&1 == 0)
	goto a0
a1:
	if bP != 0 {
		f1 = bP
		goto a6
	}
	ka = *(*int32)(unsafe.Add(a, _consts[34]))
	bQ = ka
	goto a2
a3:
	fV = 0
	kc = m.G1
	if kc == 2 {
		goto c3
	}
	aY = bQ
	dJ = 60
	fW = fV
c4:
	kk = m.G1
	if kk == 2 {
		goto c5
	}
	fX = fV
c6:
	kr = m.G1
	if kr == 0 {
		goto c7
	}
	aZ = fW
c8:
	ks = m.G1
	fY = 0
	if base.B2i32(ks == fY)|base.B2i32(fX == fY) != 0 {
		goto c9
	}
	bR = aY
da:
	kv = m.G1
	if kv == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kH = m.G1
	if kH == 1 {
		h = bQ
		i = f
		j = C
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 4
		goto a
	}
	bT = dL
	goto a4
c3:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(dI)))
	ki = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	aY = kh
	dJ = ki
	fW = kj
	goto c4
dc:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = fZ
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aY
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = aZ
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	dL = 0
	goto w
c5:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	fX = kq
	goto c6
c7:
	if aY != 0 {
		aZ = 0
		goto c8
	}
	dL = 1
	goto w
c9:
	fZ = 0
	m.StepsLeft = b - 1
	kt = Fn8587(m, aY, dJ, fZ)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dc
	}
	bR = kt
	goto da
db:
	if bR == 0 {
		bS = aZ
		goto x
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	if f0 == 0 {
		bS = aZ
		goto x
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if kw&15 == 7 {
		bS = aZ
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = int32(uint32(kx)>>20) & 1
x:
	dL = bS
	goto w
a5:
	kJ = base.B2i32(bT == 0)
	if bT == 0 {
		av = kJ
		goto f
	}
	b2 = C
	a2 = int32(uint32(f) >> 31)
	goto K
a7:
	kL = base.B2i32(f == 0)
	if f == 0 {
		av = kL
		goto f
	}
	f2 = f & 2
	if f2 != 0 {
		av = f2
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	kM = base.B2i32(f3&31 != 10)
	if f3&31 != 10 {
		av = kM
		goto f
	}
	kN = *(*int32)(unsafe.Add(a, _consts[34]))
	bU = kN
	goto a8
a9:
	f4 = 0
	kP = m.G1
	if kP == 2 {
		goto dd
	}
	a0 = bU
	dN = 60
	f5 = f4
de:
	kX = m.G1
	if kX == 2 {
		goto df
	}
	f6 = f4
dg:
	k4 = m.G1
	if k4 == 0 {
		goto dh
	}
	a1 = f5
di:
	k5 = m.G1
	f7 = 0
	if base.B2i32(k5 == f7)|base.B2i32(f6 == f7) != 0 {
		goto dj
	}
	bV = a0
dk:
	k8 = m.G1
	if k8 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lk = m.G1
	if lk == 1 {
		h = bU
		i = f
		j = C
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 5
		goto a
	}
	bX = dP
	goto ba
dd:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 12
	kT = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(dM)))
	kV = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	a0 = kU
	dN = kV
	f5 = kW
	goto de
dm:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = f8
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = a0
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = a1
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 12
	dP = 0
	goto y
df:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	f6 = k3
	goto dg
dh:
	if a0 != 0 {
		a1 = 0
		goto di
	}
	dP = 1
	goto y
dj:
	f8 = 0
	m.StepsLeft = b - 1
	k6 = Fn8587(m, a0, dN, f8)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		goto dm
	}
	bV = k6
	goto dk
dl:
	if bV == 0 {
		bW = a1
		goto z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	if f9 == 0 {
		bW = a1
		goto z
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if k9&15 == 7 {
		bW = a1
		goto z
	}
	la = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = int32(uint32(la)>>20) & 1
z:
	dP = bW
	goto y
bb:
	lm = base.B2i32(bX == 0)
	if bX == 0 {
		av = lm
		goto f
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b2 = C
	a2 = base.B2i32(ln&32 == 0)
	goto K
bc:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 1
	bY = ae + 8
	goto bd
be:
	lq = m.G1
	if lq == 2 {
		goto dn
	}
	b0 = f
	dQ = 60
	dR = 1
	dS = bY
do:
	lz = m.G1
	lA = m.G1
	if lA == 2 {
		goto dp
	}
	ga = 0
dq:
	if base.B2i32(lz == 0)|base.B2i32(ga == 0) != 0 {
		goto dr
	}
	gc = b0
ds:
	lJ = m.G1
	if lJ == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	lT = m.G1
	if lT == 1 {
		h = bY
		i = f
		j = C
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 6
		goto a
	}
	aw = gd
	goto bf
dn:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 16
	lu = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	lw = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = lv
	dQ = lw
	dR = lx
	dS = ly
	goto do
du:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = gb
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dS
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 16
	gd = 0
	goto Q
dp:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	ga = lG
	goto dq
dr:
	gb = 0
	m.StepsLeft = b - 1
	lH = Fn8606(m, b0, dQ, dR, dS, 10, gb)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto du
	}
	gc = lH
	goto ds
dt:
	gd = gc
	goto Q
bg:
	gf = C
	gg = aw
	goto bi
bj:
	iT = math.Float64frombits(uint64(0xfff0000000000000))
	goto bk
bn:
	gh = 0
	lX = m.G1
	if lX == 2 {
		goto dv
	}
	F = d
	gi = gh
	ar = float64(0)
dw:
	l5 = m.G1
	if l5 == 2 {
		goto dx
	}
	ax = gh
dy:
	mc = m.G1
	if mc != 0 {
		goto dz
	}
	dW = base.B2i32(F == 0)
dA:
	md = m.G1
	if md == 0 {
		goto dB
	}
	dX = dW
dC:
	mf = m.G1
	gl = 0
	if base.B2i32(mf == gl)|base.B2i32(ax == gl) != 0 {
		goto dD
	}
dE:
	mh = m.G1
	if mh == 0 {
		goto dF
	}
	gm = dX
dG:
	mi = m.G1
	if mi == 0 {
		goto dH
	}
	ay = gm
dI:
	mk = m.G1
	if mk == 0 {
		goto dJ
	}
dK:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(ax == 1) != 0 {
		goto dL
	}
	fb = ar
dM:
	mn = m.G1
	if mn == 0 {
		goto dN
	}
	fc = fb
dO:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(ax == 2) != 0 {
		goto dP
	}
	fd = fc
dQ:
	mq = m.G1
	if mq == 0 {
		goto dR
	}
	fe = fd
dS:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(ax == 3) != 0 {
		goto dT
	}
dU:
	mt = m.G1
	if mt == 0 {
		goto dV
	}
	iU = fe
dW:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(ax == 4) != 0 {
		goto dX
	}
	gq = F
dY:
	mx = m.G1
	if mx == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	mH = m.G1
	if mH == 1 {
		h = dT
		i = f
		j = dU
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 7
		goto a
	}
	iV = aO
	goto bo
dv:
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 - 16
	l2 = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	l4 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	xb = *(*float64)(unsafe.Add(a, uint32(dV)+8))
	F = l3
	gi = l4
	ar = xb
	goto dw
h:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = a4
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = F
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = a3
	*(*float64)(unsafe.Add(a, uint32(dY)+8)) = bC
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 16
	aO = float64(0)
	goto c
dx:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	ax = mb
	goto dy
dz:
	dW = gi
	goto dA
dB:
	if dW == 0 {
		goto d0
	}
d1:
	gj = 0
	gk = base.B2i32(F&1 == gj)
	if gk == gj {
		goto d2
	}
	dX = gk
	goto dC
d0:
	me = base.B2i32(F&3 == 0)
	if F&3 == 0 {
		gm = me
		goto dG
	}
	goto d1
d2:
	aO = base.F64_convert_i32_s(F >> 1)
	goto c
dD:
	m.StepsLeft = b - 1
	Fn4005(m, F, 16798824)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		a3 = dX
		bC = ar
		a4 = 0
		goto h
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = mj&31 - 4
	goto dI
dJ:
	switch ay {
	case 0:
		goto d3
	case 1:
		fe = ar
		goto dS
	default:
		iU = ar
		goto dW
	case 6:
	case 11:
		fc = ar
		goto dO
	}
	goto dK
d3:
	xc = *(*float64)(unsafe.Add(a, uint32(F+12)))
	aO = xc
	goto c
dL:
	m.StepsLeft = b - 1
	xd = Fn3269(m, F)
	a = m.M
	b = m.StepsLeft
	gn = 1
	mm = m.G1
	if mm == gn {
		a3 = ay
		bC = ar
		a4 = gn
		goto h
	}
	fb = xd
	goto dM
dN:
	aO = fb
	goto c
dP:
	m.StepsLeft = b - 1
	xe = Fn6084(m, F)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		a3 = ay
		bC = fc
		a4 = 2
		goto h
	}
	fd = xe
	goto dQ
dR:
	aO = fd
	goto c
dT:
	m.StepsLeft = b - 1
	Fn4005(m, F, 16798824)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		a3 = ay
		bC = fe
		a4 = 3
		goto h
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	gp = 4
	m.StepsLeft = b - 1
	mv = Fn6063(m, F, gp, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		a3 = ay
		bC = iU
		a4 = gp
		goto h
	}
	gq = mv
	goto dY
dZ:
	xf = *(*float64)(unsafe.Add(a, uint32(gq+12)))
	aO = xf
	goto c
bp:
	gr = 0
	mJ = m.G1
	if mJ == 2 {
		goto d4
	}
	G = e
	gs = gr
	as = float64(0)
d5:
	mQ = m.G1
	if mQ == 2 {
		goto d6
	}
	az = gr
d7:
	mX = m.G1
	if mX != 0 {
		goto d8
	}
	d0 = base.B2i32(G == 0)
d9:
	mY = m.G1
	if mY == 0 {
		goto ea
	}
	d1 = d0
eb:
	m0 = m.G1
	gv = 0
	if base.B2i32(m0 == gv)|base.B2i32(az == gv) != 0 {
		goto ec
	}
ed:
	m2 = m.G1
	if m2 == 0 {
		goto ee
	}
	gw = d1
ef:
	m3 = m.G1
	if m3 == 0 {
		goto eg
	}
	aA = gw
eh:
	m5 = m.G1
	if m5 == 0 {
		goto ei
	}
ej:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(az == 1) != 0 {
		goto ek
	}
	ff = as
el:
	m8 = m.G1
	if m8 == 0 {
		goto em
	}
	fg = ff
en:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(az == 2) != 0 {
		goto eo
	}
	fh = fg
ep:
	nb = m.G1
	if nb == 0 {
		goto eq
	}
	fi = fh
er:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(az == 3) != 0 {
		goto es
	}
et:
	ne = m.G1
	if ne == 0 {
		goto eu
	}
	iW = fi
ev:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(az == 4) != 0 {
		goto ew
	}
	gz = G
ex:
	ni = m.G1
	if ni == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ns = m.G1
	if ns == 1 {
		h = b3
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = E
		r = A
		s = z
		p = 8
		goto a
	}
	B = aP
	goto bq
d4:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 16
	mN = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(mN)))
	mO = *(*int32)(unsafe.Add(a, uint32(dZ)))
	mP = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	xg = *(*float64)(unsafe.Add(a, uint32(dZ)+8))
	G = mO
	gs = mP
	as = xg
	goto d5
i:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = a6
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = G
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = a5
	*(*float64)(unsafe.Add(a, uint32(d2)+8)) = bD
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	aP = float64(0)
	goto d
d6:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	az = mW
	goto d7
d8:
	d0 = gs
	goto d9
ea:
	if d0 == 0 {
		goto ez
	}
eA:
	gt = 0
	gu = base.B2i32(G&1 == gt)
	if gu == gt {
		goto eB
	}
	d1 = gu
	goto eb
ez:
	mZ = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		gw = mZ
		goto ef
	}
	goto eA
eB:
	aP = base.F64_convert_i32_s(G >> 1)
	goto d
ec:
	m.StepsLeft = b - 1
	Fn4005(m, G, 16798824)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		a5 = d1
		bD = as
		a6 = 0
		goto i
	}
	goto ed
ee:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m4 = *(*int32)(unsafe.Add(a, uint32(G)))
	aA = m4&31 - 4
	goto eh
ei:
	switch aA {
	case 0:
		goto eC
	case 1:
		fi = as
		goto er
	default:
		iW = as
		goto ev
	case 6:
	case 11:
		fg = as
		goto en
	}
	goto ej
eC:
	xh = *(*float64)(unsafe.Add(a, uint32(G+12)))
	aP = xh
	goto d
ek:
	m.StepsLeft = b - 1
	xi = Fn3269(m, G)
	a = m.M
	b = m.StepsLeft
	gx = 1
	m7 = m.G1
	if m7 == gx {
		a5 = aA
		bD = as
		a6 = gx
		goto i
	}
	ff = xi
	goto el
em:
	aP = ff
	goto d
eo:
	m.StepsLeft = b - 1
	xj = Fn6084(m, G)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		a5 = aA
		bD = fg
		a6 = 2
		goto i
	}
	fh = xj
	goto ep
eq:
	aP = fh
	goto d
es:
	m.StepsLeft = b - 1
	Fn4005(m, G, 16798824)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		a5 = aA
		bD = fi
		a6 = 3
		goto i
	}
	goto et
eu:
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	gy = 4
	m.StepsLeft = b - 1
	ng = Fn6063(m, G, gy, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		a5 = aA
		bD = iW
		a6 = gy
		goto i
	}
	gz = ng
	goto ex
ey:
	xk = *(*float64)(unsafe.Add(a, uint32(gz+12)))
	aP = xk
	goto d
br:
	gA = 0
	nu = m.G1
	if nu == 2 {
		goto eD
	}
	H = f
	gB = gA
	at = float64(0)
eE:
	nB = m.G1
	if nB == 2 {
		goto eF
	}
	aB = gA
eG:
	nI = m.G1
	if nI != 0 {
		goto eH
	}
	d4 = base.B2i32(H == 0)
eI:
	nJ = m.G1
	if nJ == 0 {
		goto eJ
	}
	d5 = d4
eK:
	nL = m.G1
	gE = 0
	if base.B2i32(nL == gE)|base.B2i32(aB == gE) != 0 {
		goto eL
	}
eM:
	nN = m.G1
	if nN == 0 {
		goto eN
	}
	gF = d5
eO:
	nO = m.G1
	if nO == 0 {
		goto eP
	}
	aC = gF
eQ:
	nQ = m.G1
	if nQ == 0 {
		goto eR
	}
eS:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(aB == 1) != 0 {
		goto eT
	}
	fj = at
eU:
	nT = m.G1
	if nT == 0 {
		goto eV
	}
	fk = fj
eW:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(aB == 2) != 0 {
		goto eX
	}
	fl = fk
eY:
	nW = m.G1
	if nW == 0 {
		goto eZ
	}
	fm = fl
e0:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(aB == 3) != 0 {
		goto e1
	}
e2:
	nZ = m.G1
	if nZ == 0 {
		goto e3
	}
	iX = fm
e4:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(aB == 4) != 0 {
		goto e5
	}
	gI = H
e6:
	n3 = m.G1
	if n3 == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	od = m.G1
	if od == 1 {
		h = b3
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = E
		r = B
		s = z
		p = 9
		goto a
	}
	I = aQ
	goto bs
eD:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 16
	ny = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = *(*int32)(unsafe.Add(a, uint32(d3)))
	nA = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	xl = *(*float64)(unsafe.Add(a, uint32(d3)+8))
	H = nz
	gB = nA
	at = xl
	goto eE
j:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = a8
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = H
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = a7
	*(*float64)(unsafe.Add(a, uint32(d6)+8)) = bE
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 16
	aQ = float64(0)
	goto e
eF:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 4
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	aB = nH
	goto eG
eH:
	d4 = gB
	goto eI
eJ:
	if d4 == 0 {
		goto e8
	}
e9:
	gC = 0
	gD = base.B2i32(H&1 == gC)
	if gD == gC {
		goto fa
	}
	d5 = gD
	goto eK
e8:
	nK = base.B2i32(H&3 == 0)
	if H&3 == 0 {
		gF = nK
		goto eO
	}
	goto e9
fa:
	aQ = base.F64_convert_i32_s(H >> 1)
	goto e
eL:
	m.StepsLeft = b - 1
	Fn4005(m, H, 16798824)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		a7 = d5
		bE = at
		a8 = 0
		goto j
	}
	goto eM
eN:
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	nP = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = nP&31 - 4
	goto eQ
eR:
	switch aC {
	case 0:
		goto fb
	case 1:
		fm = at
		goto e0
	default:
		iX = at
		goto e4
	case 6:
	case 11:
		fk = at
		goto eW
	}
	goto eS
fb:
	xm = *(*float64)(unsafe.Add(a, uint32(H+12)))
	aQ = xm
	goto e
eT:
	m.StepsLeft = b - 1
	xn = Fn3269(m, H)
	a = m.M
	b = m.StepsLeft
	gG = 1
	nS = m.G1
	if nS == gG {
		a7 = aC
		bE = at
		a8 = gG
		goto j
	}
	fj = xn
	goto eU
eV:
	aQ = fj
	goto e
eX:
	m.StepsLeft = b - 1
	xo = Fn6084(m, H)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		a7 = aC
		bE = fk
		a8 = 2
		goto j
	}
	fl = xo
	goto eY
eZ:
	aQ = fl
	goto e
e1:
	m.StepsLeft = b - 1
	Fn4005(m, H, 16798824)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		a7 = aC
		bE = fm
		a8 = 3
		goto j
	}
	goto e2
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	gH = 4
	m.StepsLeft = b - 1
	n1 = Fn6063(m, H, gH, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		a7 = aC
		bE = iX
		a8 = gH
		goto j
	}
	gI = n1
	goto e6
e7:
	xp = *(*float64)(unsafe.Add(a, uint32(gI+12)))
	aQ = xp
	goto e
bt:
	if base.F64_eq(I, float64(0)) != 0 {
		dr = math.Float64frombits(uint64(0x7ff0000000000000))
		goto A
	}
	iY = base.F64_abs(I)
	if base.F64_eq(iY, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto fc
	}
	iZ = float64(0.5)
	i0 = base.F64_sub(E, B)
	i1 = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(B), base.F64_abs(E)), base.F64_abs(i0)), iY), float64(2.220446049250313e-16))
	if base.F64_gt(i1, iZ) != 0 {
		goto fd
	}
	fn = i1
fe:
	bF = base.F64_div(i0, I)
	if t != 0 {
		goto ff
	}
	i6 = float64(0)
	if base.F64_lt(bF, i6) != 0 {
		dr = i6
		goto A
	}
	dq = base.F64_floor(base.F64_add(bF, fn))
	fp = base.F64_add(dq, float64(1))
	i7 = base.F64_add(base.F64_mul(fp, I), B)
	if base.F64_lt(B, E) != 0 {
		goto fg
	}
	if base.F64_le(E, i7) != 0 {
		goto fh
	}
	i8 = dq
fi:
	if base.F64_gt(B, E) != 0 {
		goto fj
	}
	i9 = dq
fk:
	aR = i9
k:
	dr = base.F64_add(aR, float64(1))
A:
	fq = dr
fl:
	a9 = base.F64_ne(base.F64_abs(fq), math.Float64frombits(uint64(0x7ff0000000000000)))
	T = fq
	goto bu
fc:
	if base.F64_gt(I, float64(0)) != 0 {
		goto fm
	}
	gJ = base.F64_ge(B, E)
fn:
	fq = base.F64_convert_i32_u(gJ)
	goto fl
fm:
	gJ = base.F64_le(B, E)
	goto fn
fd:
	fn = iZ
	goto fe
ff:
	i2 = float64(0)
	if base.F64_le(bF, i2) != 0 {
		dr = i2
		goto A
	}
	if base.F64_lt(bF, float64(1)) != 0 {
		goto fo
	}
	bG = base.F64_floor(base.F64_sub(bF, fn))
fp:
	fo = base.F64_add(bG, float64(1))
	i3 = base.F64_add(base.F64_mul(fo, I), B)
	if base.F64_lt(B, E) != 0 {
		goto fq
	}
	if base.F64_lt(E, i3) != 0 {
		goto fr
	}
	i4 = bG
fs:
	if base.F64_gt(B, E) != 0 {
		goto ft
	}
	i5 = bG
fu:
	aR = i5
	goto k
fo:
	bG = float64(0)
	goto fp
fq:
	if base.F64_gt(E, i3) == 0 {
		aR = bG
		goto k
	}
	aR = fo
	goto k
fr:
	i4 = fo
	goto fs
ft:
	i5 = i4
	goto fu
fg:
	if base.F64_ge(E, i7) == 0 {
		aR = dq
		goto k
	}
	aR = fp
	goto k
fh:
	i8 = fp
	goto fi
fj:
	i9 = i8
	goto fk
bv:
	gK = of
	goto bw
bx:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(g == 10) != 0 {
		goto fv
	}
	eb = a9
fw:
	oS = m.G1
	if oS == 0 {
		R = eb
		Y = f
		Z = af
		aa = c
		ab = T
		ac = B
		ad = I
		goto b
	}
	gV = eb
	goto by
fv:
	b4 = 0
	oh = m.G1
	if oh == 2 {
		goto fx
	}
	fr = T
	gL = b4
	gM = b4
	gN = b4
fy:
	op = m.G1
	if op == 2 {
		goto fz
	}
	d7 = b4
fA:
	ow = m.G1
	if ow == 0 {
		goto fB
	}
	b6 = gL
	b7 = gM
	d9 = gN
fC:
	oz = m.G1
	gP = 0
	if base.B2i32(oz == gP)|base.B2i32(d7 == gP) != 0 {
		goto fD
	}
	ai = b6
fE:
	oC = m.G1
	if oC == 0 {
		goto fF
	}
	ea = b7
fG:
	oD = m.G1
	if oD == 0 {
		goto fH
	}
fI:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(d7 == 1) != 0 {
		goto fJ
	}
m:
	oH = m.G1
	if oH == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	oR = m.G1
	if oR == 1 {
		h = a9
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = T
		r = B
		s = I
		p = 10
		goto a
	}
	eb = gU
	goto fw
fx:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 20
	ol = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ol)))
	xq = *(*float64)(unsafe.Add(a, uint32(b5)))
	om = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	on = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	fr = xq
	gL = oo
	gM = om
	gN = on
	goto fy
S:
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = gT
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 4
	oN = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*float64)(unsafe.Add(a, uint32(b8))) = fr
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = d9
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 20
	gU = 0
	goto R
fz:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	d7 = ov
	goto fA
fB:
	ox = m.G0
	d8 = ox - 16
	m.G0 = d8
	gO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = gO
	oy = *(*int32)(unsafe.Add(a, _consts[99]))
	b6 = gO
	b7 = oy
	d9 = d8
	goto fC
fD:
	m.StepsLeft = b - 1
	oA = Fn4431(m, b6, b7, 4, 20)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		gR = b6
		gS = b7
		gT = 0
		goto S
	}
	ai = oA
	goto fE
fF:
	*(*float64)(unsafe.Add(a, uint32(ai+12))) = fr
	ea = base.B2i32(ai == 0)
	goto fG
fH:
	if ea != 0 {
		goto m
	}
	if ai&3 != 0 {
		goto m
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if oE&8 != 0 {
		goto m
	}
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn8400(m, ai)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	oG = m.G1
	if oG == gQ {
		gR = ai
		gS = ea
		gT = gQ
		goto S
	}
	goto m
fK:
	m.G0 = d9 + 16
	gU = ai
	goto R
bz:
	gW = 0
	gX = base.B2i32(base.F64_lt(T, float64(1.073741824e+09)) == gW)
	if gX != gW {
		ec = gX
		goto bA
	}
	gY = 1
	R = base.I32_trunc_sat_f64_s(T)<<(uint(gY)%32) | gY
	Y = f
	Z = af
	aa = c
	ab = T
	ac = B
	ad = I
	goto b
bB:
	gZ = 0
	oV = m.G1
	if oV == 2 {
		goto fL
	}
	fs = T
	ed = gZ
fM:
	o1 = m.G1
	if o1 == 2 {
		goto fN
	}
	ee = gZ
fO:
	o8 = m.G1
	g1 = 0
	if base.B2i32(o8 == g1)|base.B2i32(ee == g1) != 0 {
		goto fP
	}
	b9 = ed
fQ:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(ee == 1) != 0 {
		goto fR
	}
	g3 = b9
fS:
	pe = m.G1
	if pe == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	po = m.G1
	if po == 1 {
		h = ec
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = T
		r = B
		s = I
		p = 11
		goto a
	}
	ef = g7
	goto bC
fL:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 12
	oZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	xr = *(*float64)(unsafe.Add(a, uint32(g0)))
	o0 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	fs = xr
	ed = o0
	goto fM
U:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = g5
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*float64)(unsafe.Add(a, uint32(g6))) = fs
	*(*int32)(unsafe.Add(a, uint32(g6)+8)) = g4
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 12
	g7 = 0
	goto T
fN:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 4
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	ee = o7
	goto fO
fP:
	m.StepsLeft = b - 1
	o9 = Fn3268(m, fs)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		g4 = ed
		g5 = 0
		goto U
	}
	b9 = o9
	goto fQ
fR:
	m.StepsLeft = b - 1
	pc = Fn3236(m, b9)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	pd = m.G1
	if pd == g2 {
		g4 = b9
		g5 = g2
		goto U
	}
	g3 = pc
	goto fS
fT:
	g7 = g3
	goto T
bD:
	ba = ca
	goto bE
bF:
	g8 = pq
	goto bG
bH:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(g == 12) != 0 {
		goto fU
	}
	ek = ba
fV:
	p4 = m.G1
	if p4 == 0 {
		R = ek
		Y = f
		Z = J
		aa = c
		ab = v
		ac = w
		ad = x
		goto b
	}
	hj = ek
	goto bI
fU:
	cb = 0
	pt = m.G1
	if pt == 2 {
		goto fW
	}
	ft = math.Float64frombits(uint64(0x7ff0000000000000))
	g9 = cb
	ha = cb
	hb = cb
fX:
	pB = m.G1
	if pB == 2 {
		goto fY
	}
	eg = cb
fZ:
	pI = m.G1
	if pI == 0 {
		goto f0
	}
	cd = g9
	ce = ha
	ei = hb
f1:
	pL = m.G1
	hd = 0
	if base.B2i32(pL == hd)|base.B2i32(eg == hd) != 0 {
		goto f2
	}
	aj = cd
f3:
	pO = m.G1
	if pO == 0 {
		goto f4
	}
	ej = ce
f5:
	pP = m.G1
	if pP == 0 {
		goto f6
	}
f7:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(eg == 1) != 0 {
		goto f8
	}
n:
	pT = m.G1
	if pT == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	p3 = m.G1
	if p3 == 1 {
		h = ba
		i = f
		j = J
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 12
		goto a
	}
	ek = hi
	goto fV
fW:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 20
	px = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(px)))
	xs = *(*float64)(unsafe.Add(a, uint32(cc)))
	py = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	pz = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	pA = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	ft = xs
	g9 = pA
	ha = py
	hb = pz
	goto fX
W:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = hh
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*float64)(unsafe.Add(a, uint32(cf))) = ft
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = ei
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 20
	hi = 0
	goto V
fY:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	eg = pH
	goto fZ
f0:
	pJ = m.G0
	eh = pJ - 16
	m.G0 = eh
	hc = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = hc
	pK = *(*int32)(unsafe.Add(a, _consts[99]))
	cd = hc
	ce = pK
	ei = eh
	goto f1
f2:
	m.StepsLeft = b - 1
	pM = Fn4431(m, cd, ce, 4, 20)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		hf = cd
		hg = ce
		hh = 0
		goto W
	}
	aj = pM
	goto f3
f4:
	*(*float64)(unsafe.Add(a, uint32(aj+12))) = ft
	ej = base.B2i32(aj == 0)
	goto f5
f6:
	if ej != 0 {
		goto n
	}
	if aj&3 != 0 {
		goto n
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if pQ&8 != 0 {
		goto n
	}
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn8400(m, aj)
	a = m.M
	b = m.StepsLeft
	he = 1
	pS = m.G1
	if pS == he {
		hf = aj
		hg = ej
		hh = he
		goto W
	}
	goto n
f9:
	m.G0 = ei + 16
	hi = aj
	goto V
bJ:
	p6 = *(*int32)(unsafe.Add(a, _consts[100]))
	cg = p6
	goto bK
bL:
	m.StepsLeft = b - 1
	p8 = Fn6044(m, f, cg)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		h = cg
		i = f
		j = J
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 13
		goto a
	}
	ch = p8
	goto bM
bN:
	hk = qa
	goto bO
bP:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(g == 14) != 0 {
		goto ga
	}
	hl = f
gb:
	y = hl
	goto bQ
ga:
	m.StepsLeft = b - 1
	qc = Fn6067(m, f)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		h = ch
		i = f
		j = J
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 14
		goto a
	}
	hl = qc
	goto gb
bR:
	ci = ch
	goto bS
bT:
	if ci != 0 {
		et = ci
		cs = J
		goto bZ
	}
	qg = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	hm = qg & 32
	if hm != 0 {
		el = hm
		em = J
		goto X
	}
	qh = base.B2i32(y == 0)
	if y == 0 {
		aE = qh
		an = J
		goto l
	}
	hn = y & 3
	if hn != 0 {
		aE = hn
		an = J
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ho = *(*int32)(unsafe.Add(a, _consts[33]))
	qi = base.B2i32(bb == ho)
	if bb == ho {
		el = bb
		em = qi
		goto X
	}
	cj = *(*int32)(unsafe.Add(a, _consts[102]))
	hp = base.B2i32(cj == bb)
	if cj == bb {
		aE = hp
		an = cj
		goto l
	}
	el = hp
	em = cj
X:
	en = el
	ck = em
	goto bU
bV:
	cl = 0
	qk = m.G1
	if qk == 2 {
		goto gc
	}
	aD = y
	cm = 1
	hq = cl
	hr = cl
	hs = cl
gd:
	qu = m.G1
	if qu == 2 {
		goto ge
	}
	eo = cl
gf:
	qB = m.G1
	if qB == 0 {
		goto gg
	}
	bd = hq
	cn = hr
	co = hs
gh:
	qD = m.G1
	hu = 0
	if base.B2i32(qD == hu)|base.B2i32(eo == hu) != 0 {
		goto gi
	}
	be = cn
gj:
	qG = m.G1
	if qG != 0 {
		goto gk
	}
	ep = base.B2i32(be == 0)
gl:
	qH = m.G1
	if qH == 0 {
		goto gm
	}
	hw = be
gn:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(eo == 1) != 0 {
		goto gp
	}
	es = aD
gq:
	qN = m.G1
	if qN != 0 {
		goto gr
	}
	if es&-3 != 0 {
		goto gs
	}
	hx = 0
gt:
	hy = hx
gu:
	hz = hy
gv:
	qO = m.G1
	if qO == 0 {
		goto gw
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	qY = m.G1
	if qY == 1 {
		h = en
		i = y
		j = ck
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 15
		goto a
	}
	cr = hD
	goto bW
gc:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 20
	qo = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(qo)))
	qp = *(*int32)(unsafe.Add(a, uint32(bc)))
	qq = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	qs = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	qt = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aD = qp
	cm = qt
	hq = qq
	hr = qr
	hs = qs
	goto gd
Z:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = hC
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aD
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = hA
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = hB
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 20
	hD = 0
	goto Y
ge:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	eo = qA
	goto gf
gg:
	qC = m.G0
	am = qC - 32
	m.G0 = am
	ht = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = ht
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 303130
	bd = am
	cn = ht
	co = am + 8
	goto gh
gi:
	m.StepsLeft = b - 1
	qE = Fn8593(m, cn, aD, 140, co)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		hA = cn
		hB = co
		hC = 0
		goto Z
	}
	be = qE
	goto gj
gk:
	ep = co
	goto gl
gm:
	if ep != 0 {
		cq = be
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if eq == 0 {
		cq = eq
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(eq+8)))
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if qI&15 != 1 {
		cq = cp
		goto o
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if qJ != 3383 {
		cq = cp
		goto o
	}
	if aD == cm {
		goto gx
	}
	hv = 0
gy:
	hz = hv
	goto gv
o:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm
	hw = cq
	goto gn
gx:
	hv = 6
	goto gy
gp:
	er = 1
	m.StepsLeft = b - 1
	qL = Fn8594(m, aD, 140, er, bd)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == er {
		hA = hw
		hB = ep
		hC = er
		goto Z
	}
	es = qL
	goto gq
gr:
	hy = es
	goto gu
gs:
	hx = 6
	goto gt
gw:
	m.G0 = bd + 32
	hD = hz
	goto Y
bX:
	hE = base.B2i32(cr == 0)
	if cr == 0 {
		aE = hE
		an = ck
		goto l
	}
	hF = hE
	goto bY
b0:
	ct = 0
	q1 = m.G1
	if q1 == 2 {
		goto gz
	}
	fu = math.Float64frombits(uint64(0x7ff0000000000000))
	hG = ct
	hH = ct
	hI = ct
gA:
	q9 = m.G1
	if q9 == 2 {
		goto gB
	}
	eu = ct
gC:
	rg = m.G1
	if rg == 0 {
		goto gD
	}
	cv = hG
	cw = hH
	ew = hI
gE:
	rj = m.G1
	hK = 0
	if base.B2i32(rj == hK)|base.B2i32(eu == hK) != 0 {
		goto gF
	}
	ak = cv
gG:
	rm = m.G1
	if rm == 0 {
		goto gH
	}
	ex = cw
gI:
	rn = m.G1
	if rn == 0 {
		goto gJ
	}
gK:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(eu == 1) != 0 {
		goto gL
	}
p:
	rr = m.G1
	if rr == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	rB = m.G1
	if rB == 1 {
		h = et
		i = y
		j = cs
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 16
		goto a
	}
	ey = hP
	goto b1
gz:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 20
	q5 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(q5)))
	xt = *(*float64)(unsafe.Add(a, uint32(cu)))
	q6 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	q8 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	fu = xt
	hG = q8
	hH = q6
	hI = q7
	goto gA
ab:
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = hO
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + 4
	rx = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*float64)(unsafe.Add(a, uint32(cx))) = fu
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = hN
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = ew
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA + 20
	hP = 0
	goto aa
gB:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	eu = rf
	goto gC
gD:
	rh = m.G0
	ev = rh - 16
	m.G0 = ev
	hJ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = hJ
	ri = *(*int32)(unsafe.Add(a, _consts[99]))
	cv = hJ
	cw = ri
	ew = ev
	goto gE
gF:
	m.StepsLeft = b - 1
	rk = Fn4431(m, cv, cw, 4, 20)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		hM = cv
		hN = cw
		hO = 0
		goto ab
	}
	ak = rk
	goto gG
gH:
	*(*float64)(unsafe.Add(a, uint32(ak+12))) = fu
	ex = base.B2i32(ak == 0)
	goto gI
gJ:
	if ex != 0 {
		goto p
	}
	if ak&3 != 0 {
		goto p
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if ro&8 != 0 {
		goto p
	}
	goto gK
gL:
	m.StepsLeft = b - 1
	Fn8400(m, ak)
	a = m.M
	b = m.StepsLeft
	hL = 1
	rq = m.G1
	if rq == hL {
		hM = ak
		hN = ex
		hO = hL
		goto ab
	}
	goto p
gM:
	m.G0 = ew + 16
	hP = ak
	goto aa
b2:
	ez = 0
	rE = m.G1
	if rE == 2 {
		goto gN
	}
	aF = d
	ao = e
	hQ = ez
	hR = ez
gO:
	rN = m.G1
	if rN == 2 {
		goto gP
	}
	bg = ez
gQ:
	rU = m.G1
	if rU == 0 {
		goto gR
	}
	O = hQ
	cz = hR
gS:
	rW = m.G1
	if cz != 0 {
		goto gT
	}
	hT = 1
gU:
	if hT != 0 {
		goto gV
	}
	U = aF
gW:
	r1 = m.G1
	if r1 != 0 {
		goto gX
	}
	bh = base.B2i32(U == 0)
gY:
	r2 = m.G1
	if r2 == 0 {
		goto gZ
	}
g0:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(bg == 1) != 0 {
		goto g1
	}
	eB = U
g2:
	r7 = m.G1
	if r7 == 0 {
		eC = eB
		goto ac
	}
	bi = eB
B:
	r8 = m.G1
	if r8 == 0 {
		goto g3
	}
	cA = bi
	cB = ao
g4:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(bg == 2) != 0 {
		goto g5
	}
g6:
	sb = m.G1
	if sb == 0 {
		goto g7
	}
	cC = cA
g8:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(bg == 3) != 0 {
		goto g9
	}
	hX = cC
ha:
	eC = hX
ac:
	sh = m.G1
	if sh == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	sr = m.G1
	if sr == 1 {
		h = aE
		i = y
		j = an
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 17
		goto a
	}
	cI = hY
	goto b3
gN:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 16
	rI = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	rK = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	rM = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aF = rJ
	ao = rM
	hQ = rK
	hR = rL
	goto gO
q:
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = cG
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm + 4
	sn = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cD
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = cF
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq + 16
	hY = 0
	goto ad
gP:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 4
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	bg = rT
	goto gQ
gR:
	rV = m.G0
	hS = rV - 16
	m.G0 = hS
	O = hS
	cz = base.B2i32(aF&1 == 0)
	goto gS
gT:
	hT = rW
	goto gU
gV:
	rX = m.G1
	hU = 0
	if base.B2i32(rX == hU)|base.B2i32(bg == hU) != 0 {
		goto hc
	}
	eA = aF
hd:
	r0 = m.G1
	if r0 == 0 {
		eC = eA
		goto ac
	}
	U = eA
	goto gW
hc:
	m.StepsLeft = b - 1
	rY = Fn5888(m, aF, ao)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		cD = aF
		cE = ao
		cF = cz
		cG = 0
		goto q
	}
	eA = rY
	goto hd
gX:
	bh = cz
	goto gY
gZ:
	if bh != 0 {
		bi = U
		goto B
	}
	if U&2 != 0 {
		bi = U
		goto B
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if r3&31 != 10 {
		bi = U
		goto B
	}
	goto g0
g1:
	m.StepsLeft = b - 1
	r5 = Fn3283(m, U, ao)
	a = m.M
	b = m.StepsLeft
	hV = 1
	r6 = m.G1
	if r6 == hV {
		cD = U
		cE = ao
		cF = bh
		cG = hV
		goto q
	}
	eB = r5
	goto g2
g3:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ao
	cA = O + 12
	cB = O + 8
	goto g4
g5:
	m.StepsLeft = b - 1
	Fn5852(m, cA, cB)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == 1 {
		cD = cA
		cE = cB
		cF = bh
		cG = 2
		goto q
	}
	goto g6
g7:
	sc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cC = sd
	goto g8
g9:
	hW = 1
	m.StepsLeft = b - 1
	sf = Fn8594(m, cC, 45, hW, O)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == hW {
		cD = cC
		cE = cB
		cF = bh
		cG = 3
		goto q
	}
	hX = sf
	goto ha
hb:
	m.G0 = O + 16
	hY = eC
	goto ad
b4:
	hZ = 0
	st = m.G1
	if st == 2 {
		goto he
	}
	aG = cI
	bj = y
	h0 = hZ
hf:
	sB = m.G1
	if sB == 2 {
		goto hg
	}
	cJ = hZ
hh:
	sI = m.G1
	h1 = 1
	sJ = m.G1
	if sJ != 0 {
		goto hi
	}
	cK = base.B2i32(aG&h1 == 0)
hj:
	if cK != 0 {
		goto hk
	}
	h2 = h1
hl:
	if h2 != 0 {
		goto hm
	}
	V = aG
hn:
	sO = m.G1
	if sO != 0 {
		goto ho
	}
	cL = base.B2i32(V == 0)
hp:
	sP = m.G1
	if sP == 0 {
		goto hq
	}
hr:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(cJ == 1) != 0 {
		goto hs
	}
	eF = V
ht:
	sU = m.G1
	if sU == 0 {
		goto hu
	}
	aH = eF
C:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(cJ == 2) != 0 {
		goto hv
	}
	h5 = aH
hw:
	sY = m.G1
	if sY == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	s8 = m.G1
	if s8 == 1 {
		h = cI
		i = y
		j = an
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 18
		goto a
	}
	u = cM
	goto b5
he:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 12
	sx = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, uint32(eD)))
	sz = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	aG = sy
	bj = sA
	h0 = sz
	goto hf
D:
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = eI
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 4
	s4 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eG
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eH
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 12
	cM = 0
	goto r
hg:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	cJ = sH
	goto hh
hi:
	cK = h0
	goto hj
hk:
	h2 = sI
	goto hl
hm:
	sK = m.G1
	h3 = 0
	if base.B2i32(sK == h3)|base.B2i32(cJ == h3) != 0 {
		goto hy
	}
	eE = aG
hz:
	sN = m.G1
	if sN == 0 {
		goto hA
	}
	V = eE
	goto hn
hy:
	m.StepsLeft = b - 1
	sL = Fn5881(m, aG, bj, 3697)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		eG = aG
		eH = cK
		eI = 0
		goto D
	}
	eE = sL
	goto hz
hA:
	cM = eE
	goto r
ho:
	cL = cK
	goto hp
hq:
	if cL != 0 {
		aH = V
		goto C
	}
	if V&2 != 0 {
		aH = V
		goto C
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if sQ&31 != 10 {
		aH = V
		goto C
	}
	goto hr
hs:
	m.StepsLeft = b - 1
	sS = Fn3290(m, V, bj)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	sT = m.G1
	if sT == h4 {
		eG = V
		eH = cL
		eI = h4
		goto D
	}
	eF = sS
	goto ht
hu:
	cM = eF
	goto r
hv:
	m.StepsLeft = b - 1
	sW = Fn5912(m, aH, bj)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		eG = aH
		eH = cL
		eI = 2
		goto D
	}
	h5 = sW
	goto hw
hx:
	cM = h5
	goto r
b6:
	cN = cI
	goto b7
b8:
	if cN != 0 {
		ic = cN
		goto cd
	}
	tb = *(*int32)(unsafe.Add(a, _consts[34]))
	cO = tb
	goto b9
ca:
	h6 = 0
	td = m.G1
	if td == 2 {
		goto hB
	}
	bk = cO
	eL = 60
	h7 = h6
hC:
	tl = m.G1
	if tl == 2 {
		goto hD
	}
	h8 = h6
hE:
	ts = m.G1
	if ts == 0 {
		goto hF
	}
	bl = h7
hG:
	tt = m.G1
	h9 = 0
	if base.B2i32(tt == h9)|base.B2i32(h8 == h9) != 0 {
		goto hH
	}
	cP = bk
hI:
	tw = m.G1
	if tw == 0 {
		goto hJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tI = m.G1
	if tI == 1 {
		h = cO
		i = y
		j = u
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 19
		goto a
	}
	cR = eN
	goto cb
hB:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 12
	th = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(th)))
	ti = *(*int32)(unsafe.Add(a, uint32(eK)))
	tj = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	bk = ti
	eL = tj
	h7 = tk
	goto hC
hK:
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = ia
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + 4
	tE = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bk
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = bl
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 12
	eN = 0
	goto E
hD:
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to - 4
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	h8 = tr
	goto hE
hF:
	if bk != 0 {
		bl = 0
		goto hG
	}
	eN = 1
	goto E
hH:
	ia = 0
	m.StepsLeft = b - 1
	tu = Fn8587(m, bk, eL, ia)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		goto hK
	}
	cP = tu
	goto hI
hJ:
	if cP == 0 {
		cQ = bl
		goto F
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cP+8)))
	if ib == 0 {
		cQ = bl
		goto F
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if tx&15 == 7 {
		cQ = bl
		goto F
	}
	ty = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = int32(uint32(ty)>>20) & 1
F:
	eN = cQ
	goto E
cc:
	tK = base.B2i32(cR == 0)
	if cR == 0 {
		aI = tK
		goto g
	}
	tL = base.B2i32(0 <= u)
	if 0 <= u {
		c0 = tL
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
ce:
	tN = base.B2i32(u == 0)
	if u == 0 {
		aI = tN
		goto g
	}
	id = u & 2
	if id != 0 {
		aI = id
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(u)))
	tO = base.B2i32(ie&31 != 10)
	if ie&31 != 10 {
		aI = tO
		goto g
	}
	tP = *(*int32)(unsafe.Add(a, _consts[34]))
	cS = tP
	goto cf
cg:
	ig = 0
	tR = m.G1
	if tR == 2 {
		goto hL
	}
	bm = cS
	eP = 60
	ih = ig
hM:
	tZ = m.G1
	if tZ == 2 {
		goto hN
	}
	ii = ig
hO:
	t6 = m.G1
	if t6 == 0 {
		goto hP
	}
	bn = ih
hQ:
	t7 = m.G1
	ij = 0
	if base.B2i32(t7 == ij)|base.B2i32(ii == ij) != 0 {
		goto hR
	}
	cT = bm
hS:
	ua = m.G1
	if ua == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	um = m.G1
	if um == 1 {
		h = cS
		i = y
		j = u
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 20
		goto a
	}
	cV = eR
	goto ch
hL:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 12
	tV = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(tV)))
	tW = *(*int32)(unsafe.Add(a, uint32(eO)))
	tX = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	bm = tW
	eP = tX
	ih = tY
	goto hM
hU:
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ik
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + 4
	ui = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bm
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = bn
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 12
	eR = 0
	goto G
hN:
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 - 4
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	ii = t5
	goto hO
hP:
	if bm != 0 {
		bn = 0
		goto hQ
	}
	eR = 1
	goto G
hR:
	ik = 0
	m.StepsLeft = b - 1
	t8 = Fn8587(m, bm, eP, ik)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		goto hU
	}
	cT = t8
	goto hS
hT:
	if cT == 0 {
		cU = bn
		goto H
	}
	il = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	if il == 0 {
		cU = bn
		goto H
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	if ub&15 == 7 {
		cU = bn
		goto H
	}
	uc = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = int32(uint32(uc)>>20) & 1
H:
	eR = cU
	goto G
ci:
	uo = base.B2i32(cV == 0)
	if cV == 0 {
		aI = uo
		goto g
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	im = up & 32
	if im != 0 {
		c0 = im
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
cj:
	in = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = in
	bo = in
	cW = ae + 12
	goto ck
cl:
	us = m.G1
	if us == 2 {
		goto hV
	}
	cY = u
	eS = 60
	eT = 1
	eU = cW
hW:
	uB = m.G1
	uC = m.G1
	if uC == 2 {
		goto hX
	}
	io = 0
hY:
	if base.B2i32(uB == 0)|base.B2i32(io == 0) != 0 {
		goto hZ
	}
	iq = cY
h0:
	uL = m.G1
	if uL == 0 {
		goto h1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	uV = m.G1
	if uV == 1 {
		h = bo
		i = y
		j = u
		k = d
		l = cW
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 21
		goto a
	}
	aJ = ir
	goto cm
hV:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 16
	uw = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(uw)))
	ux = *(*int32)(unsafe.Add(a, uint32(cX)))
	uy = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	uA = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = ux
	eS = uy
	eT = uz
	eU = uA
	goto hW
h2:
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = ip
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + 4
	uR = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = eU
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 16
	ir = 0
	goto ae
hX:
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF - 4
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	io = uI
	goto hY
hZ:
	ip = 0
	m.StepsLeft = b - 1
	uJ = Fn8606(m, cY, eS, eT, eU, 10, ip)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		goto h2
	}
	iq = uJ
	goto h0
h1:
	ir = iq
	goto ae
cn:
	if aJ == 10 {
		iN = bo
		iO = y
		e8 = u
		iP = d
		iQ = aJ
		iR = t
		iS = e
		ja = v
		jb = w
		jc = x
		goto cL
	}
	if aJ&-3 != 0 {
		R = bo
		Y = y
		Z = u
		aa = aJ
		ab = v
		ac = w
		ad = x
		goto b
	}
	goto co
cp:
	m.StepsLeft = b - 1
	uY = Fn5882(m, y, u)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		h = c0
		i = y
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 22
		goto a
	}
	c1 = uY
	goto cq
cr:
	eV = 0
	u1 = m.G1
	if u1 == 2 {
		goto h3
	}
	aK = e
	ap = c1
	is = eV
	it = eV
h4:
	va = m.G1
	if va == 2 {
		goto h5
	}
	bp = eV
h6:
	vh = m.G1
	if vh == 0 {
		goto h7
	}
	P = is
	c3 = it
h8:
	vj = m.G1
	if c3 != 0 {
		goto h9
	}
	iv = 1
ia:
	if iv != 0 {
		goto ib
	}
	W = aK
ic:
	vo = m.G1
	if vo != 0 {
		goto id
	}
	bq = base.B2i32(W == 0)
ie:
	vp = m.G1
	if vp == 0 {
		goto ig
	}
ih:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(bp == 1) != 0 {
		goto ii
	}
	eX = W
ij:
	vu = m.G1
	if vu == 0 {
		eY = eX
		goto af
	}
	br = eX
I:
	vv = m.G1
	if vv == 0 {
		goto ik
	}
	c4 = br
	c5 = ap
il:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(bp == 2) != 0 {
		goto im
	}
in:
	vy = m.G1
	if vy == 0 {
		goto io
	}
	c6 = c4
ip:
	vB = m.G1
	if base.B2i32(vB == 0)|base.B2i32(bp == 3) != 0 {
		goto iq
	}
	iz = c6
ir:
	eY = iz
af:
	vE = m.G1
	if vE == 0 {
		goto is
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	vO = m.G1
	if vO == 1 {
		h = c1
		i = y
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 23
		goto a
	}
	bs = iA
	goto cs
h3:
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 - 16
	u5 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	u7 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	u8 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	u9 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aK = u6
	ap = u9
	is = u7
	it = u8
	goto h4
s:
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = da
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 4
	vK = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(db))) = c7
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = c9
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 16
	iA = 0
	goto ag
h5:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 4
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	bp = vg
	goto h6
h7:
	vi = m.G0
	iu = vi - 16
	m.G0 = iu
	P = iu
	c3 = base.B2i32(aK&1 == 0)
	goto h8
h9:
	iv = vj
	goto ia
ib:
	vk = m.G1
	iw = 0
	if base.B2i32(vk == iw)|base.B2i32(bp == iw) != 0 {
		goto it
	}
	eW = aK
iu:
	vn = m.G1
	if vn == 0 {
		eY = eW
		goto af
	}
	W = eW
	goto ic
it:
	m.StepsLeft = b - 1
	vl = Fn5887(m, aK, ap)
	a = m.M
	b = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		c7 = aK
		c8 = ap
		c9 = c3
		da = 0
		goto s
	}
	eW = vl
	goto iu
id:
	bq = c3
	goto ie
ig:
	if bq != 0 {
		br = W
		goto I
	}
	if W&2 != 0 {
		br = W
		goto I
	}
	vq = *(*int32)(unsafe.Add(a, uint32(W)))
	if vq&31 != 10 {
		br = W
		goto I
	}
	goto ih
ii:
	m.StepsLeft = b - 1
	vs = Fn3278(m, W, ap)
	a = m.M
	b = m.StepsLeft
	ix = 1
	vt = m.G1
	if vt == ix {
		c7 = W
		c8 = ap
		c9 = bq
		da = ix
		goto s
	}
	eX = vs
	goto ij
ik:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ap
	c4 = P + 12
	c5 = P + 8
	goto il
im:
	m.StepsLeft = b - 1
	Fn5852(m, c4, c5)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		c7 = c4
		c8 = c5
		c9 = bq
		da = 2
		goto s
	}
	goto in
io:
	vz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = vz
	vA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c6 = vA
	goto ip
iq:
	iy = 1
	m.StepsLeft = b - 1
	vC = Fn8594(m, c6, 43, iy, P)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == iy {
		c7 = c6
		c8 = c5
		c9 = bq
		da = 3
		goto s
	}
	iz = vC
	goto ir
is:
	m.G0 = P + 16
	iA = eY
	goto ag
ct:
	aL = y
	goto cu
cv:
	iB = vP
	goto cw
cx:
	m.StepsLeft = b - 1
	vS = Fn3092(m, bs, d)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		h = bs
		i = aL
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 24
		goto a
	}
	dc = vS
	goto cy
cz:
	vV = base.B2i32(dc == 0)
	if dc == 0 {
		dd = vV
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
cA:
	eZ = 0
	vX = m.G1
	if vX == 2 {
		goto iv
	}
	aM = u
	aq = 3
	iC = eZ
	iD = eZ
iw:
	v6 = m.G1
	if v6 == 2 {
		goto ix
	}
	bt = eZ
iy:
	wd = m.G1
	if wd == 0 {
		goto iz
	}
	Q = iC
	df = iD
iA:
	wf = m.G1
	if df != 0 {
		goto iB
	}
	iF = 1
iC:
	if iF != 0 {
		goto iD
	}
	X = aM
iE:
	wk = m.G1
	if wk != 0 {
		goto iF
	}
	bu = base.B2i32(X == 0)
iG:
	wl = m.G1
	if wl == 0 {
		goto iH
	}
iI:
	wn = m.G1
	if base.B2i32(wn == 0)|base.B2i32(bt == 1) != 0 {
		goto iJ
	}
	e1 = X
iK:
	wq = m.G1
	if wq == 0 {
		e2 = e1
		goto ah
	}
	bv = e1
J:
	wr = m.G1
	if wr == 0 {
		goto iL
	}
	dg = bv
	dh = aq
iM:
	ws = m.G1
	if base.B2i32(ws == 0)|base.B2i32(bt == 2) != 0 {
		goto iN
	}
iO:
	wu = m.G1
	if wu == 0 {
		goto iP
	}
	di = dg
iQ:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(bt == 3) != 0 {
		goto iR
	}
	iJ = di
iS:
	e2 = iJ
ah:
	wA = m.G1
	if wA == 0 {
		goto iT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	wK = m.G1
	if wK == 1 {
		h = dd
		i = aL
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 25
		goto a
	}
	iL = iK
	goto cB
iv:
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 - 16
	v1 = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(v1)))
	v2 = *(*int32)(unsafe.Add(a, uint32(de)))
	v3 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	v4 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	v5 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	aM = v2
	aq = v5
	iC = v3
	iD = v4
	goto iw
t:
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = dm
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF + 4
	wG = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dj
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = dl
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 16
	iK = 0
	goto ai
ix:
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 - 4
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	bt = wc
	goto iy
iz:
	we = m.G0
	iE = we - 16
	m.G0 = iE
	Q = iE
	df = base.B2i32(aM&1 == 0)
	goto iA
iB:
	iF = wf
	goto iC
iD:
	wg = m.G1
	iG = 0
	if base.B2i32(wg == iG)|base.B2i32(bt == iG) != 0 {
		goto iU
	}
	e0 = aM
iV:
	wj = m.G1
	if wj == 0 {
		e2 = e0
		goto ah
	}
	X = e0
	goto iE
iU:
	m.StepsLeft = b - 1
	wh = Fn5887(m, aM, aq)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		dj = aM
		dk = aq
		dl = df
		dm = 0
		goto t
	}
	e0 = wh
	goto iV
iF:
	bu = df
	goto iG
iH:
	if bu != 0 {
		bv = X
		goto J
	}
	if X&2 != 0 {
		bv = X
		goto J
	}
	wm = *(*int32)(unsafe.Add(a, uint32(X)))
	if wm&31 != 10 {
		bv = X
		goto J
	}
	goto iI
iJ:
	m.StepsLeft = b - 1
	wo = Fn3278(m, X, aq)
	a = m.M
	b = m.StepsLeft
	iH = 1
	wp = m.G1
	if wp == iH {
		dj = X
		dk = aq
		dl = bu
		dm = iH
		goto t
	}
	e1 = wo
	goto iK
iL:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	dg = Q + 12
	dh = Q + 8
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn5852(m, dg, dh)
	a = m.M
	b = m.StepsLeft
	wt = m.G1
	if wt == 1 {
		dj = dg
		dk = dh
		dl = bu
		dm = 2
		goto t
	}
	goto iO
iP:
	wv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	di = ww
	goto iQ
iR:
	iI = 1
	m.StepsLeft = b - 1
	wy = Fn8594(m, di, 43, iI, Q)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == iI {
		dj = di
		dk = dh
		dl = bu
		dm = 3
		goto t
	}
	iJ = wy
	goto iS
iT:
	m.G0 = Q + 16
	iK = e2
	goto ai
cC:
	m.G0 = ae + 16
	m.StepsLeft = b
	return R
cD:
	m.StepsLeft = b - 1
	Fn3989(m, aN, 16823382)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		h = aN
		i = bw
		j = bx
		k = by
		l = bz
		n = bA
		o = bB
		q = bH
		r = bI
		s = bJ
		p = 26
		goto a
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	wQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dp = wQ
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn3448(m, do, dp, 16836107)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		h = dp
		i = do
		j = e3
		k = e4
		l = e5
		n = e6
		o = e7
		q = fv
		r = fw
		s = fx
		p = 27
		goto a
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	wV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	e9 = wV
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn3448(m, e8, e9, 16836107)
	a = m.M
	b = m.StepsLeft
	wX = m.G1
	if wX == 1 {
		h = e9
		i = iO
		j = e8
		k = iP
		l = iQ
		n = iR
		o = iS
		q = ja
		r = jb
		s = jc
		p = 28
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d2, d3, d4, d5, d6, E, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var A, F, d, P, cA, cB, aR, cC, V, eg, eh, ei, ej, ek, el, em int32
	var f, en, eo, cD, cE, W, bg, e, ep, w, eq, cF, er, G, es, et int32
	var cG, cH, cI, cJ, eu, bh, aS, aT, ai, aj, ev, ew, cK, ex, ey, cL int32
	var ak, ez, bi, eA, eB, aU, bj, eC, cM, eD, eE, X, Y, Z, aa, ab int32
	var eF, cN, cO, s, r, cP, al, cQ, t, u, eG, cR, aV, c, eH, eI int32
	var cS, cT, cU, cV, eJ, bk, am, eK, cW, eL, cX, eM, eN, bl, eO, an int32
	var eP, eQ, cY, aW, Q, eR, eS, ao, eT, cZ, eU, eV, eW, bm, eX, ap int32
	var eY, eZ, bn, e0, e1, aq, e2, c0, e3, e4, e5, bo, e6, ar, e7, e8 int32
	var bp, c1, e9, bq, as, fa, c2, fb, c3, fc, fd, br, fe, at, ff, fg int32
	var bs, c4, fh, fi, au, ac, fj, c5, fk, fl, fm, bt, fn, av, fo, fp int32
	var bu, fq, fr, aw, fs, c6, ft, fu, fv, bv, fw, ax, fx, fy, bw, c7 int32
	var fz, bx, ay, fA, c8, fB, fC, fD, by, fE, az, fF, fG, bz, c9, fH int32
	var fI, aA, ad, fJ, da, fK, fL, fM, bA, fN, aB, fO, fP, bB, fQ, fR int32
	var aC, fS, db, fT, fU, fV, bC, fW, aD, fX, fY, bD, dc, dd, B, x int32
	var fZ, ae, af, f0, aX, f1, de, f2, f3, f4, f5, f6, bE, f7, f8, f9 int32
	var aY, bF, df, ga, gb, gc, gd, ge, gf, gg, dg, gh, gi, dh, ag, gj int32
	var di, dj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bG, gv, gw, gx int32
	var gy, gz, dk, bH, bI, aE, aF, gA, dl, bJ, dm, dn, gB, do, bK, dp int32
	var dq, dr, ds, dt, du, bL, bM, aG, bN, bO, bP, gC, dv, dw, C, aZ int32
	var v, y, H, a0, z, gD, bQ, bR, a1, ah, gE, dx, gF, gG, gH, R int32
	var gI, dy, gJ, aH, dz, dA, bS, dB, K, bT, S, L, D, N, T, gK int32
	var a2, gL, gM, bU, gN, gO, gP, gQ, gR, bV, gS, gT, gU, aI, dC, dD int32
	var gV, gW, gX, gY, gZ, g0, g1, dE, g2, dF, g3, a3, a4, g4, dG, bW int32
	var g5, g6, U, g7, bX, dH, g8, dI, dJ, g9, ha, hb, hc, hd, he, bY int32
	var hf, hg, hh, dK, hi, dL, dM, a5, hj, hk, hl, I, hm, dN, hn, ho int32
	var hp, hq, dO, bZ, hr, b0, dP, dQ, dR, a6, a7, a8, a9, ba, bb, aJ int32
	var hs, dS, b1, b2, b3, bc, b4, b5, ht, hu, bd, hv, hw, hx, dT, b6 int32
	var b7, b8, b9, ca, cb, hy, hz, be, hA, hB, hC, aK, aL, aM, aN, aO int32
	var aP, aQ, hD, hE, hF, dU, cc, cd, ce, cf, cg, ch, ci, cj, ck, hG int32
	var hH, bf, hI, hJ, hK, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, hL int32
	var cv, hM, hN, hO, hP, hQ, dV, hR, hS, dW, dX, hT, hU, hV, hW, hX int32
	var hY, hZ, dY, h0, h1, cw, dZ, cx, cy, h2, d0, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, d1, ib, ic, id, ie, ig, ih, cz, ii, ij, ik, g, h int32
	var i, j, k, l, n, o, p, q, il, im, in, io, ip, iq, J, ir int32
	var is, it int32
	var iu int64
	O = 0
	d2 = m.G1
	if d2 == 2 {
		goto m
	}
	A = l0
	F = l1
	d = l2
	P = O
	cA = O
	cB = O
	aR = O
	cC = O
	V = O
n:
	eg = m.G1
	if eg == 2 {
		goto o
	}
	f = O
p:
	en = m.G1
	if en == 0 {
		goto q
	}
	W = cA
	bg = cB
	e = cC
r:
	ep = m.G1
	if ep == 0 {
		goto s
	}
	aS = A
	aT = W
	ai = bg
	aj = aR
t:
	ev = m.G1
	if ev|aS == 0 {
		ak = ai >> 1
		goto u
	}
	ew = m.G1
	cK = 0
	if base.B2i32(ew == cK)|base.B2i32(f == cK) != 0 {
		goto v
	}
	cL = ai
w:
	ak = cL
u:
	ez = m.G1
	if ez == 0 {
		goto x
	}
	aU = aS
	bj = P
y:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	eE = m.G1
	if eE == 0 {
		goto B
	}
	X = aU
	Y = bj
	Z = aT
	aa = ak
	ab = aj
c:
	eF = m.G1
	if eF == 0 {
		goto C
	}
	cN = ab
	cO = V
D:
	s = X
	r = F
	cP = Y
	al = Z
	cQ = aa
	t = cN
	u = cO
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto F
	}
	aV = cP
	c = cQ
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	bk = aV
	am = al
I:
	eK = m.G1
	if am != 0 {
		goto J
	}
	cW = 1
K:
	if cW != 0 {
		goto L
	}
	an = am
M:
	eP = m.G1
	if eP == 0 {
		goto N
	}
	aW = bk
	Q = an
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	ao = aW
Q:
	eT = m.G1
	if ao != 0 {
		goto R
	}
	cZ = 1
S:
	if cZ != 0 {
		goto T
	}
	ap = ao
U:
	eY = m.G1
	if eY == 0 {
		goto V
	}
	aq = ap
W:
	e2 = m.G1
	if aq != 0 {
		goto X
	}
	c0 = 1
Y:
	if c0 != 0 {
		goto Z
	}
	ar = aq
aa:
	e7 = m.G1
	if e7 == 0 {
		goto ab
	}
	bq = ar
	as = Q
ac:
	fa = m.G1
	if as != 0 {
		goto ad
	}
	c2 = 1
ae:
	if c2 != 0 {
		goto af
	}
	at = as
ag:
	ff = m.G1
	if ff == 0 {
		goto ah
	}
	au = bq
	ac = at
ai:
	fj = m.G1
	if au != 0 {
		goto aj
	}
	c5 = 1
ak:
	if c5 != 0 {
		goto al
	}
	av = au
am:
	fo = m.G1
	if fo == 0 {
		goto an
	}
	aw = av
ao:
	fs = m.G1
	if aw != 0 {
		goto ap
	}
	c6 = 1
aq:
	if c6 != 0 {
		goto ar
	}
	ax = aw
as:
	fx = m.G1
	if fx == 0 {
		goto at
	}
	bx = ax
	ay = ac
au:
	fA = m.G1
	if ay != 0 {
		goto av
	}
	c8 = 1
aw:
	if c8 != 0 {
		goto ax
	}
	az = ay
ay:
	fF = m.G1
	if fF == 0 {
		goto az
	}
	aA = bx
	ad = az
aA:
	fJ = m.G1
	if aA != 0 {
		goto aB
	}
	da = 1
aC:
	if da != 0 {
		goto aD
	}
	aB = aA
aE:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	aC = aB
aG:
	fS = m.G1
	if aC != 0 {
		goto aH
	}
	db = 1
aI:
	if db != 0 {
		goto aJ
	}
	aD = aC
aK:
	fX = m.G1
	if fX == 0 {
		goto aL
	}
	dd = aD
aM:
	B = dd
	x = ad
b:
	fZ = m.G1
	if fZ == 0 {
		goto aN
	}
	ae = B
	af = x
d:
	f0 = m.G1
	if f0 == 0 {
		goto aO
	}
	aX = t
aP:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 11) != 0 {
		goto aQ
	}
aR:
	gz = m.G1
	if gz != 0 {
		goto aS
	}
	dk = c
aT:
	bH = ae
	bI = af
	aE = dk
	aF = u
aU:
	gA = m.G1
	if gA == 0 {
		goto aV
	}
	dm = s
	dn = r
aW:
	gB = m.G1
	if gB != 0 {
		goto aX
	}
	if aE == 10 {
		goto aY
	}
	do = aE
aZ:
	bK = 1
	if uint32(aF) <= uint32(bK) {
		goto a0
	}
	dp = aF
a1:
	dq = bK
	dr = do
	ds = dp
	dt = 0
a2:
	du = dn
	bL = dq
	bM = dr
	aG = ds
	bN = aE
	bO = aF
	bP = dt
a3:
	gC = m.G1
	if gC == 0 {
		goto a4
	}
	dw = du
a5:
	C = bP
	aZ = dw
	v = bL
	y = bM
	H = aG
	a0 = bN
	z = bO
a6:
	gD = m.G1
	if gD == 0 {
		goto a7
	}
	a1 = aZ
	ah = a0
a8:
	gE = m.G1
	if a1 != 0 {
		goto a9
	}
	dx = 1
ba:
	if dx != 0 {
		goto bb
	}
bc:
	gH = m.G1
	if gH == 0 {
		goto bd
	}
	K = C
	bT = a1
	S = v
	L = y
	D = H
	N = ah
	T = z
h:
	gK = m.G1
	if gK != 0 {
		goto be
	}
	a2 = base.B2i32(1073741823 < uint32(D))
bf:
	gL = m.G1
	if a2|gL != 0 {
		goto bg
	}
	dM = 1
	a5 = D<<(uint(dM)%32) | dM
bh:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 14) != 0 {
		goto bi
	}
	I = a5
bj:
	hm = m.G1
	if hm != 0 {
		goto bk
	}
	if I&-3 == 0 {
		a6 = K
		a7 = I
		a8 = S
		a9 = L
		ba = N
		bb = T
		aJ = 2
		goto e
	}
	dN = base.B2i32(I&1 == 0)
bl:
	hn = m.G1
	if dN|hn != 0 {
		goto bm
	}
	bZ = I >> 1
bn:
	hr = m.G1
	if hr != 0 {
		goto bo
	}
	if K != 0 {
		goto bp
	}
	b0 = d
bq:
	if bZ&D != 0 {
		goto br
	}
	dP = 0
bs:
	dQ = b0
	dR = dP
bt:
	a6 = dQ
	a7 = I
	a8 = S
	a9 = bZ
	ba = N
	bb = T
	aJ = dR
e:
	hs = m.G1
	if hs == 0 {
		goto bu
	}
	dS = a6
	b1 = a7
	b2 = a8
	b3 = a9
	bc = aJ
	b4 = ba
	b5 = bb
bv:
	ht = m.G1
	if ht == 0 {
		goto bw
	}
	bd = dS
bx:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 16) != 0 {
		goto by
	}
bz:
	hx = m.G1
	if hx == 0 {
		goto bA
	}
	dT = bd
	b6 = b1
	b7 = b2
	b8 = b3
	b9 = bc
	ca = b4
	cb = b5
bB:
	hy = m.G1
	if hy == 0 {
		goto bC
	}
	be = dT
bD:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 17) != 0 {
		goto bE
	}
bF:
	hC = m.G1
	if hC == 0 {
		goto bG
	}
	aK = be
	aL = b6
	aM = b7
	aN = b8
	aO = b9
	aP = ca
	aQ = cb
f:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 18) != 0 {
		goto bH
	}
bI:
	hF = m.G1
	if hF == 0 {
		goto bJ
	}
	dU = aK
	cc = aL
	cd = d
	ce = aM
	cf = aN
	cg = aO
	ch = f
	ci = aP
	cj = e
	ck = aQ
bK:
	hG = m.G1
	if hG == 0 {
		goto bL
	}
	bf = dU
bM:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ch == 19) != 0 {
		goto bN
	}
bO:
	hK = m.G1
	if hK == 0 {
		goto bP
	}
	cl = bf
	cm = cc
	cn = cd
	co = ce
	cp = cf
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
bQ:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(cr == 20) != 0 {
		goto bR
	}
bS:
	ig = m.G1
	if ig == 0 {
		goto bT
	}
	cz = cl
bU:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(cr == 21) != 0 {
		goto bV
	}
bW:
	ik = m.G1
	if ik == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 36
	d6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(E)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(E)+4))
	A = d7
	F = ef
	d = d8
	P = d9
	cA = eb
	cB = ea
	aR = ec
	cC = ed
	V = ee
	goto n
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = q
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = p
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 36
	m.StepsLeft = b
	return 0
o:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	f = em
	goto p
q:
	eo = m.G0
	cD = eo - 32
	m.G0 = cD
	cE = 2
	W = cE
	bg = base.B2i32(A != cE)
	e = cD
	goto r
s:
	if bg == 0 {
		goto bY
	}
	cJ = 1
	eu = base.B2i32(0 < A)
	if 0 < A {
		X = A
		Y = cJ
		Z = W
		aa = eu
		ab = aR
		goto c
	}
	C = 0
	aZ = F
	v = cJ
	y = W
	H = 1
	a0 = aR
	z = V
	goto a6
g:
	aS = base.B2i32(w&1 == 0)
	aT = G
	ai = w
	aj = bh
	goto t
bY:
	w = *(*int32)(unsafe.Add(a, uint32(F)))
	eq = base.B2i32(w&255 == 14)
	if w&255 == 14 {
		X = A
		Y = P
		Z = W
		aa = w
		ab = eq
		goto c
	}
	if w == 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	er = base.B2i32(cF&31 == 20)
	if cF&31 == 20 {
		X = A
		Y = P
		Z = W
		aa = w
		ab = er
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	es = base.B2i32(G&255 == 14)
	if G&255 == 14 {
		X = A
		Y = P
		Z = G
		aa = w
		ab = es
		goto c
	}
	et = base.B2i32(G == 0)
	if G == 0 {
		bh = et
		goto g
	}
	cG = G & 3
	if cG != 0 {
		bh = cG
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	cI = base.B2i32(cH&31 != 20)
	if cH&31 != 20 {
		bh = cI
		goto g
	}
	X = A
	Y = P
	Z = G
	aa = w
	ab = cI
	goto c
v:
	m.StepsLeft = b - 1
	ex = Fn5870(m, ai)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		g = aS
		h = F
		i = d
		j = P
		k = aT
		l = ai
		n = aj
		o = e
		p = V
		q = 0
		goto a
	}
	cL = ex
	goto w
x:
	bi = 0
	if !(bi < ak) {
		eB = *(*int32)(unsafe.Add(a, _consts[24]))
		aU = eB
		bj = bi
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(F+4)))
	du = F
	bL = bi
	bM = eA
	aG = ak
	bN = aj
	bO = V
	bP = 1
	goto a3
z:
	m.StepsLeft = b - 1
	Fn3962(m, aU, 16982951, 0)
	a = m.M
	b = m.StepsLeft
	cM = 1
	eD = m.G1
	if eD == cM {
		g = aU
		h = F
		i = d
		j = bj
		k = aT
		l = ak
		n = aj
		o = e
		p = V
		q = cM
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cN = 10
	cO = 0
	goto D
F:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = base.B2i32(cR&255 == 14)
	c = cR
	goto G
H:
	if aV == 0 {
		goto bZ
	}
	cV = aV
b0:
	eJ = *(*int32)(unsafe.Add(a, _consts[103]))
	bk = cV
	am = eJ
	goto I
bZ:
	eI = base.B2i32(c == 0)
	if c == 0 {
		ae = eI
		af = al
		goto d
	}
	cS = c & 3
	if cS != 0 {
		ae = cS
		af = al
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = base.B2i32(cT&31 != 20)
	if cT&31 != 20 {
		ae = cU
		af = al
		goto d
	}
	cV = cU
	goto b0
J:
	cW = eK
	goto K
L:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 2) != 0 {
		goto b1
	}
	bl = am
b2:
	eO = m.G1
	if eO == 0 {
		goto b3
	}
b4:
	an = bl
	goto M
b1:
	cX = 1
	m.StepsLeft = b - 1
	eM = Fn7908(m, 16831828, cX)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cX {
		g = s
		h = r
		i = d
		j = bk
		k = am
		l = c
		n = t
		o = e
		p = u
		q = 2
		goto a
	}
	bl = eM
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[103])) = bl
	goto b4
N:
	if an&1 != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	eQ = Fn7914(m, an)
	a = m.M
	b = m.StepsLeft
	cY = eQ
b6:
	aW = base.B2i32(cY == c)
	Q = 1
	goto O
b5:
	cY = an<<8 | 14
	goto b6
P:
	if aW != 0 {
		B = aW
		x = Q
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, _consts[104]))
	ao = eS
	goto Q
R:
	cZ = eT
	goto S
T:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 3) != 0 {
		goto b7
	}
	bm = ao
b8:
	eX = m.G1
	if eX == 0 {
		goto b9
	}
ca:
	ap = bm
	goto U
b7:
	m.StepsLeft = b - 1
	eV = Fn7908(m, 16903271, 4)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		g = s
		h = r
		i = d
		j = ao
		k = Q
		l = c
		n = t
		o = e
		p = u
		q = 3
		goto a
	}
	bm = eV
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[104])) = bm
	goto ca
V:
	if ap&1 != 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	eZ = Fn7914(m, ap)
	a = m.M
	b = m.StepsLeft
	bn = eZ
cc:
	e0 = base.B2i32(bn == c)
	if bn == c {
		B = e0
		x = Q
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[105]))
	aq = e1
	goto W
cb:
	bn = ap<<8 | 14
	goto cc
X:
	c0 = e2
	goto Y
Z:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 4) != 0 {
		goto cd
	}
	bo = aq
ce:
	e6 = m.G1
	if e6 == 0 {
		goto cf
	}
cg:
	ar = bo
	goto aa
cd:
	m.StepsLeft = b - 1
	e4 = Fn7908(m, 16882342, 8)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = s
		h = r
		i = d
		j = aq
		k = Q
		l = c
		n = t
		o = e
		p = u
		q = 4
		goto a
	}
	bo = e4
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[105])) = bo
	goto cg
ab:
	if ar&1 != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	e8 = Fn7914(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = e8
ci:
	c1 = base.B2i32(bp == c)
	if bp == c {
		B = c1
		x = Q
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[106]))
	bq = c1
	as = e9
	goto ac
ch:
	bp = ar<<8 | 14
	goto ci
ad:
	c2 = fa
	goto ae
af:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 5) != 0 {
		goto cj
	}
	br = as
ck:
	fe = m.G1
	if fe == 0 {
		goto cl
	}
cm:
	at = br
	goto ag
cj:
	c3 = 1
	m.StepsLeft = b - 1
	fc = Fn7908(m, 16783880, c3)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == c3 {
		g = s
		h = r
		i = d
		j = bq
		k = as
		l = c
		n = t
		o = e
		p = u
		q = 5
		goto a
	}
	br = fc
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[106])) = br
	goto cm
ah:
	if at&1 != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	fg = Fn7914(m, at)
	a = m.M
	b = m.StepsLeft
	bs = fg
co:
	c4 = 2
	fh = base.B2i32(bs == c)
	if bs == c {
		B = fh
		x = c4
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, _consts[107]))
	au = fi
	ac = c4
	goto ai
cn:
	bs = at<<8 | 14
	goto co
aj:
	c5 = fj
	goto ak
al:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 6) != 0 {
		goto cp
	}
	bt = au
cq:
	fn = m.G1
	if fn == 0 {
		goto cr
	}
cs:
	av = bt
	goto am
cp:
	m.StepsLeft = b - 1
	fl = Fn7908(m, 16867933, 5)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		g = s
		h = r
		i = d
		j = au
		k = ac
		l = c
		n = t
		o = e
		p = u
		q = 6
		goto a
	}
	bt = fl
	goto cq
cr:
	*(*int32)(unsafe.Add(a, _consts[107])) = bt
	goto cs
an:
	if av&1 != 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	fp = Fn7914(m, av)
	a = m.M
	b = m.StepsLeft
	bu = fp
cu:
	fq = base.B2i32(bu == c)
	if bu == c {
		B = fq
		x = ac
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, _consts[108]))
	aw = fr
	goto ao
ct:
	bu = av<<8 | 14
	goto cu
ap:
	c6 = fs
	goto aq
ar:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 7) != 0 {
		goto cv
	}
	bv = aw
cw:
	fw = m.G1
	if fw == 0 {
		goto cx
	}
cy:
	ax = bv
	goto as
cv:
	m.StepsLeft = b - 1
	fu = Fn7908(m, 16879768, 8)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		g = s
		h = r
		i = d
		j = aw
		k = ac
		l = c
		n = t
		o = e
		p = u
		q = 7
		goto a
	}
	bv = fu
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[108])) = bv
	goto cy
at:
	if ax&1 != 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	fy = Fn7914(m, ax)
	a = m.M
	b = m.StepsLeft
	bw = fy
cA:
	c7 = base.B2i32(bw == c)
	if bw == c {
		B = c7
		x = ac
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, _consts[109]))
	bx = c7
	ay = fz
	goto au
cz:
	bw = ax<<8 | 14
	goto cA
av:
	c8 = fA
	goto aw
ax:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 8) != 0 {
		goto cB
	}
	by = ay
cC:
	fE = m.G1
	if fE == 0 {
		goto cD
	}
cE:
	az = by
	goto ay
cB:
	m.StepsLeft = b - 1
	fC = Fn7908(m, 16783153, 2)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		g = s
		h = r
		i = d
		j = bx
		k = ay
		l = c
		n = t
		o = e
		p = u
		q = 8
		goto a
	}
	by = fC
	goto cC
cD:
	*(*int32)(unsafe.Add(a, _consts[109])) = by
	goto cE
az:
	if az&1 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	fG = Fn7914(m, az)
	a = m.M
	b = m.StepsLeft
	bz = fG
cG:
	c9 = 3
	fH = base.B2i32(bz == c)
	if bz == c {
		B = fH
		x = c9
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, _consts[110]))
	aA = fI
	ad = c9
	goto aA
cF:
	bz = az<<8 | 14
	goto cG
aB:
	da = fJ
	goto aC
aD:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 9) != 0 {
		goto cH
	}
	bA = aA
cI:
	fN = m.G1
	if fN == 0 {
		goto cJ
	}
cK:
	aB = bA
	goto aE
cH:
	m.StepsLeft = b - 1
	fL = Fn7908(m, 16867899, 10)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		g = s
		h = r
		i = d
		j = aA
		k = ad
		l = c
		n = t
		o = e
		p = u
		q = 9
		goto a
	}
	bA = fL
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, _consts[110])) = bA
	goto cK
aF:
	if aB&1 != 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	fP = Fn7914(m, aB)
	a = m.M
	b = m.StepsLeft
	bB = fP
cM:
	fQ = base.B2i32(bB == c)
	if bB == c {
		B = fQ
		x = ad
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, _consts[111]))
	aC = fR
	goto aG
cL:
	bB = aB<<8 | 14
	goto cM
aH:
	db = fS
	goto aI
aJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(f == 10) != 0 {
		goto cN
	}
	bC = aC
cO:
	fW = m.G1
	if fW == 0 {
		goto cP
	}
cQ:
	aD = bC
	goto aK
cN:
	m.StepsLeft = b - 1
	fU = Fn7908(m, 16879742, 17)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		g = s
		h = r
		i = d
		j = aC
		k = ad
		l = c
		n = t
		o = e
		p = u
		q = 10
		goto a
	}
	bC = fU
	goto cO
cP:
	*(*int32)(unsafe.Add(a, _consts[111])) = bC
	goto cQ
aL:
	if aD&1 != 0 {
		goto cR
	}
	m.StepsLeft = b - 1
	fY = Fn7914(m, aD)
	a = m.M
	b = m.StepsLeft
	bD = fY
cS:
	dc = base.B2i32(bD != c)
	if bD != c {
		dS = s
		b1 = r
		b2 = dc
		b3 = ad
		bc = c
		b4 = t
		b5 = u
		goto bv
	}
	dd = dc
	goto aM
cR:
	bD = aD<<8 | 14
	goto cS
aN:
	bH = B
	bI = x
	aE = t
	aF = x | u
	goto aU
aO:
	if t != 10 {
		dT = s
		b6 = r
		b7 = ae
		b8 = af
		b9 = c
		ca = t
		cb = u
		goto bB
	}
	aX = e + 16
	goto aP
aQ:
	de = 0
	f2 = m.G1
	if f2 == 2 {
		goto cT
	}
	aY = aX
	bF = c
	df = de
cU:
	ga = m.G1
	if ga == 2 {
		goto cV
	}
	dg = de
cW:
	gh = m.G1
	if gh == 0 {
		goto cX
	}
	ag = df
cY:
	gj = m.G1
	di = 0
	if base.B2i32(gj == di)|base.B2i32(dg == di) != 0 {
		goto cZ
	}
c0:
	gl = m.G1
	if gl == 0 {
		goto c1
	}
j:
	gy = m.G1
	if gy == 1 {
		g = s
		h = r
		i = d
		j = ae
		k = af
		l = c
		n = aX
		o = e
		p = u
		q = 11
		goto a
	}
	goto aR
cT:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aY = f7
	bF = f8
	df = f9
	goto cU
c2:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aY
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = ag
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	goto j
cV:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	dg = gg
	goto cW
cX:
	gi = m.G0
	dh = gi - 16
	m.G0 = dh
	ag = dh
	goto cY
cZ:
	dj = 1
	m.StepsLeft = b - 1
	Fn8197(m, ag, bF, dj)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == dj {
		goto c2
	}
	goto c0
c1:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	iu = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = iu
	gn = base.I32_div_s(gm, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = base.I64_extend_i32_s(gn)
	m.G0 = ag + 16
	goto j
aS:
	dk = aX
	goto aT
aV:
	dl = r + 4
	bJ = s - 1
	if bJ != 0 {
		s = bJ
		r = dl
		cP = bH
		al = bI
		cQ = c
		t = aE
		u = aF
		goto E
	}
	dm = bJ
	dn = dl
	goto aW
aX:
	dq = bH
	dr = bI
	ds = c
	dt = dm
	goto a2
aY:
	do = 2
	goto aZ
a0:
	dp = bK
	goto a1
a4:
	dv = base.B2i32(aG&1 == 0)
	if aG&1 == 0 {
		K = bP
		bT = dv
		S = bL
		L = bM
		D = aG
		N = bN
		T = bO
		goto h
	}
	dw = dv
	goto a5
a7:
	if d == 0 {
		aK = C
		aL = aZ
		aM = v
		aN = y
		aO = H
		aP = a0
		aQ = z
		goto f
	}
	if d&3 != 0 {
		aK = C
		aL = aZ
		aM = v
		aN = y
		aO = H
		aP = a0
		aQ = z
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = bQ & 2048
	if bR != 0 {
		aK = C
		aL = bQ
		aM = v
		aN = y
		aO = H
		aP = bR
		aQ = z
		goto f
	}
	a1 = base.B2i32(bQ&16415 != 16389)
	ah = bR
	goto a8
a9:
	dx = gE
	goto ba
bb:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 12) != 0 {
		goto c3
	}
c4:
	goto bc
c3:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = C
		h = a1
		i = d
		j = v
		k = y
		l = H
		n = ah
		o = e
		p = z
		q = 12
		goto a
	}
	goto c4
bd:
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if R == 0 {
		dU = C
		cc = R
		cd = d
		ce = v
		cf = y
		cg = H
		ch = f
		ci = ah
		cj = e
		ck = z
		goto bK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if gI < 0 {
		cl = C
		cm = R
		cn = d
		co = v
		cp = y
		cq = H
		cr = f
		cs = ah
		ct = e
		cu = z
		goto bQ
	}
	if v != 0 {
		goto c5
	}
	dy = 3
c6:
	gJ = *(*int32)(unsafe.Add(a, uint32(R+96)))
	if gJ != 0 {
		a6 = C
		a7 = R
		a8 = v
		a9 = y
		ba = ah
		bb = z
		aJ = dy
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R+56)))
	dz = base.B2i32(aH == 0)
	if aH == 0 {
		K = C
		bT = aH
		S = v
		L = y
		D = H
		N = dz
		T = z
		goto h
	}
	dA = 6
	if aH != 0 {
		goto c7
	}
	bS = dA
c8:
	if v != 0 {
		goto c9
	}
	dB = bS
da:
	a6 = bS
	a7 = aH
	a8 = v
	a9 = y
	ba = dz
	bb = z
	aJ = dB
	goto e
c5:
	dy = 6
	goto c6
c7:
	bS = 3
	goto c8
c9:
	dB = dA
	goto da
be:
	a2 = bT
	goto bf
bg:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 13) != 0 {
		goto db
	}
	dL = a2
dc:
	a5 = dL
	goto bh
db:
	bU = 0
	gN = m.G1
	if gN == 2 {
		goto dd
	}
	aI = D
	dC = bU
	dD = bU
de:
	gV = m.G1
	if gV == 2 {
		goto df
	}
	dE = bU
dg:
	g2 = m.G1
	if g2 == 0 {
		goto dh
	}
	a3 = dC
	a4 = dD
di:
	g4 = m.G1
	dG = 0
	if base.B2i32(g4 == dG)|base.B2i32(dE == dG) != 0 {
		goto dj
	}
	U = a3
dk:
	g7 = m.G1
	if g7 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hi = m.G1
	if hi == 1 {
		g = K
		h = a2
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 13
		goto a
	}
	dL = dK
	goto dc
dd:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bV)))
	gT = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aI = gS
	dC = gT
	dD = gU
	goto de
dm:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aI
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = a4
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	dK = 0
	goto k
df:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dE = g1
	goto dg
dh:
	dF = aI >> 31
	g3 = *(*int32)(unsafe.Add(a, _consts[34]))
	a3 = g3
	a4 = dF ^ aI - dF
	goto di
dj:
	bW = 1
	m.StepsLeft = b - 1
	g5 = Fn3221(m, a3, bW, bW)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == bW {
		goto dm
	}
	U = g5
	goto dk
dl:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if bX&16384 != 0 {
		goto dn
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = a4
	dI = bX
	dJ = 1
do:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = dJ
	if aI < 0 {
		goto dp
	}
dq:
	dK = U
	goto k
dn:
	dH = bX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	dI = dH
	dJ = a4
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(U))) = dI & -8193
	goto dq
bi:
	m.StepsLeft = b - 1
	hk = Fn4992(m, d, a5, L)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		g = K
		h = a5
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 14
		goto a
	}
	I = hk
	goto bj
bk:
	dN = N
	goto bl
bm:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 15) != 0 {
		goto dr
	}
	dO = L
ds:
	bZ = dO
	goto bn
dr:
	m.StepsLeft = b - 1
	hp = Fn5870(m, I)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		g = K
		h = I
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 15
		goto a
	}
	dO = hp
	goto ds
bo:
	dQ = K
	dR = D
	goto bt
bp:
	b0 = I
	goto bq
br:
	dP = b0
	goto bs
bu:
	m.G0 = e + 32
	m.StepsLeft = b
	return aJ
bw:
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	hu = *(*int32)(unsafe.Add(a, _consts[24]))
	bd = hu
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3962(m, bd, 16995437, e)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = bd
		h = b1
		i = d
		j = b2
		k = b3
		l = bc
		n = b4
		o = e
		p = b5
		q = 16
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	hz = *(*int32)(unsafe.Add(a, _consts[24]))
	be = hz
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3962(m, be, 16888438, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		g = be
		h = b6
		i = d
		j = b7
		k = b8
		l = b9
		n = ca
		o = e
		p = cb
		q = 17
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn4072(m, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		g = aK
		h = aL
		i = d
		j = aM
		k = aN
		l = aO
		n = aP
		o = e
		p = aQ
		q = 18
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	hH = *(*int32)(unsafe.Add(a, _consts[112]))
	bf = hH
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3962(m, bf, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		g = bf
		h = cc
		i = cd
		j = ce
		k = cf
		l = cg
		n = ci
		o = cj
		p = ck
		q = 19
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cv = 0
	hM = m.G1
	if hM == 2 {
		goto dt
	}
	dW = cv
	dX = cv
du:
	hT = m.G1
	if hT == 2 {
		goto dv
	}
	dY = cv
dw:
	h0 = m.G1
	if h0 == 0 {
		goto dx
	}
	cx = dW
	cy = dX
dy:
	h2 = m.G1
	d0 = 0
	if base.B2i32(h2 == d0)|base.B2i32(dY == d0) != 0 {
		goto dz
	}
dA:
	h4 = m.G1
	if h4 == 0 {
		goto dB
	}
l:
	ie = m.G1
	if ie == 1 {
		g = cl
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		n = cs
		o = ct
		p = cu
		q = 20
		goto a
	}
	goto bS
dt:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 8
	hQ = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(dV)))
	hS = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = hS
	dX = hR
	goto du
dC:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = cy
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = cx
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 8
	goto l
dv:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dY = hZ
	goto dw
dx:
	h1 = m.G0
	cw = h1 - 16
	m.G0 = cw
	dZ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = dZ
	cx = dZ
	cy = cw
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn8056(m, cx)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		goto dC
	}
	goto dA
dB:
	m.G0 = cy + 16
	goto l
bT:
	ih = *(*int32)(unsafe.Add(a, _consts[112]))
	cz = ih
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3962(m, cz, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		g = cz
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		n = cs
		o = ct
		p = cu
		q = 21
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, fB, fC, fD, fE, fF, D, fG, fH, fI, fJ, fK, fL, fM, J, Y int32
	var an, dm, dn, bA, bB, fN, fO, fP, fQ, fR, fS, fT, ao, fU, fV, do int32
	var E, ap, fW, dp, fX, dq, dr, fY, fZ, f0, f1, aq, ar, as, at, au int32
	var f2, f3, ds, f4, dt, f5, f6, f7, av, bC, f8, f9, ga, gb, gc, gd int32
	var y, ge, gf, gg, gh, gi, gj, gk, gl, gm, q, Z, du, aw, c, ax int32
	var bD, K, z, gn, gp, gq, gr, gs, gt, gu, e, gv, gw, dv, f, gx int32
	var dw, gy, gz, gA, gB, gC, gD, gE, ay, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, dx, gN, gO, dy, gP, gQ, gR, gS, gT, gU, dz, gV, gW, gX, gY int32
	var gZ, dA, g0, d, g1, g2, dB, g3, v, g4, az, L, g5, g6, g7, bE int32
	var g8, aA, g9, N, dC, dD, t, bF, ha, hb, bG, dE, dF, hc, hd, bH int32
	var aa, p, he, dG, hf, hg, hh, hi, hj, hk, F, hl, hm, hn, ho, hp int32
	var hq, hr, ab, dH, dI, ac, ad, aB, bI, hs, ht, hu, hv, hw, hx, hy int32
	var ae, hz, hA, dJ, hB, A, aC, hC, dK, bJ, hD, hE, hF, hG, hH, aD int32
	var hI, hJ, hK, hL, bK, aE, dL, dM, hM, hN, hO, hP, hQ, hR, hS, dN int32
	var hT, hU, bL, dO, bM, bN, hV, dP, dQ, hW, hX, dR, hY, hZ, h0, h1 int32
	var h2, h3, h4, aF, h5, h6, h7, dS, h8, af, h9, aG, ia, ib, dT, ic int32
	var id, ie, ig, ih, dU, ii, ij, aH, dV, ik, il, im, in, io, ip, iq int32
	var dW, ir, is, aI, it, dX, bO, iu, iv, O, iw, dY, ix, dZ, iy, iz int32
	var iA, iB, iC, iD, d0, iE, iF, iG, d1, d2, iH, d3, d4, bP, iI, aJ int32
	var iJ, iK, d5, iL, iM, iN, iO, iP, d6, iQ, iR, aK, d7, iS, iT, iU int32
	var iV, iW, iX, iY, d8, iZ, i0, aL, i1, d9, bQ, i2, i3, P, i4, ea int32
	var i5, eb, i6, i7, i8, i9, ja, jb, ec, jc, jd, je, ed, jf, ee, ef int32
	var aM, jg, jh, eg, ji, jj, eh, ei, jk, aN, aO, aP, jl, jm, jn, jo int32
	var jp, jq, G, jr, js, jt, ej, ju, Q, jv, ek, bR, jw, jx, jy, H int32
	var jz, aQ, R, jA, jB, jC, aR, jD, jE, el, em, en, bS, r, u, jF int32
	var aS, jG, jH, jI, jJ, jK, aT, jL, jM, jN, jO, bT, eo, ep, eq, jP int32
	var jQ, jR, jS, jT, jU, jV, bU, jW, jX, bV, bW, jY, er, bX, es, et int32
	var eu, jZ, ev, ag, bY, ah, aU, bZ, aV, j0, j1, ew, j2, j3, j4, ex int32
	var ey, b0, aW, b1, j5, aX, b2, b3, j6, ez, j7, j8, eA, j9, eB, b4 int32
	var ka, b5, eC, kb, eD, aY, kc, eE, eF, eG, eH, kd, ke, kf, kg, kh int32
	var ki, aZ, kj, kk, kl, ai, km, a0, kn, a1, aj, ko, kp, kq, a2, kr int32
	var ks, a3, w, kt, ku, kv, b6, kw, kx, ky, b7, kz, kA, eI, b8, kB int32
	var eJ, kC, kD, kE, kF, kG, kH, kI, C, kJ, kK, kL, kM, kN, kO, kP int32
	var b9, kQ, ca, kR, kS, eK, eL, eM, cb, kT, eN, kU, kV, kW, eO, kX int32
	var kY, eP, kZ, k0, k1, k2, k3, eQ, k4, k5, k6, k7, k8, eR, k9, cc int32
	var la, eS, lb, cd, S, lc, eT, ld, le, lf, lg, lh, li, lj, a4, lk int32
	var ll, lm, ln, lo, lp, lq, a5, lr, eU, ls, eV, lt, lu, a6, lv, eW int32
	var eX, lw, lx, ce, ly, eY, lz, lA, lB, cf, lC, lD, lE, cg, ch, lF int32
	var lG, lH, lI, lJ, eZ, lK, lL, lM, lN, lO, lP, lQ, e0, ci, lR, a7 int32
	var lS, lT, lU, lV, lW, a8, lX, lY, lZ, l3, a9, cj, e1, ck, l4, l5 int32
	var l6, l7, l8, l9, ma, ba, mb, mc, bb, md, e2, cl, T, U, V, me int32
	var x, mf, e3, e4, bc, ak, bd, cm, mg, be, cn, co, mh, e5, mi, mj int32
	var cp, mk, e6, ml, bf, mm, cq, e7, e8, cr, e9, fa, fb, mn, fc, cs int32
	var ct, cu, mo, mp, bg, mq, fd, mr, ms, al, bh, bi, bj, mt, mu, mv int32
	var cv, cw, cx, cy, cz, mw, mx, my, mz, mA, mB, bk, mC, mD, mE, fe int32
	var mF, cA, mG, cB, am, mH, ff, bl, bm, cC, mI, cD, mJ, mK, mL, mM int32
	var mN, W, mO, mP, mQ, mR, mS, mT, cE, cF, cG, bn, fg, fh, mU, mV int32
	var mW, mX, mY, mZ, m0, fi, m1, m2, cH, fj, cI, cJ, m3, fk, m4, m5 int32
	var fl, m6, m7, m8, m9, na, nb, nc, X, nd, ne, nf, fm, ng, fn, cK int32
	var bo, cL, cM, cN, cO, nh, fo, cP, cQ, cR, cS, cT, ni, nj, bp, nk int32
	var nl, nm, cU, bq, br, bs, bt, bu, nn, no, bv, np, nq, nr, fp, cV int32
	var cW, cX, cY, cZ, ns, nt, bw, nu, nv, nw, fq, c0, c1, c2, c3, c4 int32
	var nx, ny, bx, nz, nA, nB, fr, c5, c6, c7, c8, c9, nC, nD, by, nE int32
	var nF, nG, fs, da, db, dc, dd, de, nH, nI, bz, nJ, nK, nL, ft, fu int32
	var fv, fw, fx, fy, nM, nN, df, nO, nP, nQ, g, h, i, j, k, l int32
	var n, o, nR, nS, nT, nU, nV, nW, B, nX, nY, nZ, fz, n0, fA, n1 int32
	var dg, dh, di, dj, dk, dl, n2, n3, n4, n5, n6, n7, I, n8, n9, oa int32
	s = 0
	fB = m.G1
	if fB == 2 {
		goto x
	}
	J = l0
	Y = l1
	an = l2
	dm = s
	dn = s
	bA = s
	bB = s
y:
	fN = m.G1
	if fN == 2 {
		goto z
	}
	ao = s
A:
	fU = m.G1
	if fU == 0 {
		goto B
	}
	E = dm
	ap = dn
C:
	fW = m.G1
	if ap != 0 {
		goto D
	}
	dp = 1
E:
	if dp != 0 {
		goto F
	}
G:
	f0 = m.G1
	if f0 == 0 {
		goto H
	}
	aq = J
	ar = Y
	as = ap
	at = bA
	au = bB
I:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(ao == 1) != 0 {
		goto J
	}
	dt = aq
K:
	f5 = m.G1
	if f5 == 0 {
		goto L
	}
	av = dt
	bC = ar
M:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(ao == 2) != 0 {
		goto N
	}
	fA = av
O:
	n1 = m.G1
	if n1 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 28
	fF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	fH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(D)+24))
	fM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	J = fG
	Y = fM
	an = fH
	dm = fI
	dn = fJ
	bA = fK
	bB = fL
	goto y
d:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = dl
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = dk
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 28
	m.StepsLeft = b
	return 0
z:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ao = fT
	goto A
B:
	fV = m.G0
	do = fV - 16
	m.G0 = do
	E = do
	ap = base.B2i32(4294967292 < uint32(J-4))
	goto C
D:
	dp = fW
	goto E
F:
	fX = m.G1
	dq = 0
	if base.B2i32(fX == dq)|base.B2i32(ao == dq) != 0 {
		goto Q
	}
R:
	fZ = m.G1
	if fZ == 0 {
		goto S
	}
	goto G
Q:
	dr = 1
	m.StepsLeft = b - 1
	Fn8570(m, J, dr, 3)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == dr {
		dg = J
		dh = Y
		di = ap
		dj = bA
		dk = bB
		dl = 0
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	aq = J - 1
	ar = Y + 4
	as = f1
	at = E + 12
	au = E + 8
	goto I
J:
	m.StepsLeft = b - 1
	f3 = Fn5364(m, an, aq, ar, at, au)
	a = m.M
	b = m.StepsLeft
	ds = 1
	f4 = m.G1
	if f4 == ds {
		dg = aq
		dh = ar
		di = as
		dj = at
		dk = au
		dl = ds
		goto d
	}
	dt = f3
	goto K
L:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	av = f7
	bC = f6
	goto M
N:
	f9 = m.G1
	if f9 == 2 {
		goto T
	}
	q = an
	Z = as
	du = s
	aw = s
	c = av
	ax = s
	bD = s
	K = bC
	z = s
U:
	gn = m.G1
	if gn == 2 {
		goto V
	}
	e = s
W:
	gv = m.G1
	if gv == 0 {
		goto X
	}
	f = du
Y:
	gx = m.G1
	dw = 0
	if base.B2i32(gx == dw)|base.B2i32(e == dw) != 0 {
		goto Z
	}
	d = bD
aa:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 1) != 0 {
		goto ab
	}
	v = Z
ac:
	g4 = m.G1
	if g4 == 0 {
		goto ad
	}
	az = aw
	L = ax
ae:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 2) != 0 {
		goto af
	}
	bE = az
ag:
	g8 = m.G1
	if g8 != 0 {
		goto ah
	}
	aA = base.B2i32(bE == 0)
ai:
	g9 = m.G1
	if g9 == 0 {
		goto aj
	}
	t = aA
	bF = L
ak:
	ha = m.G1
	if ha == 0 {
		goto al
	}
	aa = bF
	p = z
am:
	he = m.G1
	dG = 0
	if p&base.B2i32(he == dG) == dG {
		goto an
	}
	bS = q
	r = v
	u = aa
ao:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	a0 = bS
aq:
	kn = m.G1
	if kn == 0 {
		goto ar
	}
	a1 = a0
	aj = t
as:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	a2 = a1
au:
	kr = m.G1
	if kr == 0 {
		goto av
	}
	a3 = a2
	w = aj
aw:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	b6 = a3
ay:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
	b7 = b6
aA:
	kz = m.G1
	if kz == 0 {
		goto aB
	}
	b8 = b7
aC:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 10) != 0 {
		goto aD
	}
	cc = b8
aE:
	la = m.G1
	if la == 0 {
		goto aF
	}
	cd = cc
	S = c
aG:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	lQ = m.G1
	if lQ == 0 {
		goto aJ
	}
	ci = cd
aK:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(e == 12) != 0 {
		goto aL
	}
	cA = ci
aM:
	mG = m.G1
	if mG == 0 {
		goto aN
	}
	bl = cA
	bm = r
	cC = S
aO:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
	fn = bm
aQ:
	cK = bl
	bo = fn
	cL = w
	cM = cC
	cN = u
	cO = p
j:
	nh = m.G1
	if nh == 0 {
		goto aR
	}
	fo = cK
	cP = bo
	cQ = cL
	cR = cM
	cS = cN
	cT = cO
aS:
	ni = m.G1
	if ni == 0 {
		goto aT
	}
	bp = fo
aU:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 14) != 0 {
		goto aV
	}
aW:
	nm = m.G1
	if nm == 0 {
		goto aX
	}
	cU = bp
	bq = cP
	br = cQ
	bs = cR
	bt = cS
	bu = cT
k:
	nn = m.G1
	if nn == 0 {
		goto aY
	}
	bv = cU
aZ:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 15) != 0 {
		goto a0
	}
a1:
	nr = m.G1
	if nr == 0 {
		goto a2
	}
	fp = bv
	cV = bq
	cW = br
	cX = bs
	cY = bt
	cZ = bu
a3:
	ns = m.G1
	if ns == 0 {
		goto a4
	}
	bw = fp
a5:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
a7:
	nw = m.G1
	if nw == 0 {
		goto a8
	}
	fq = bw
	c0 = cV
	c1 = cW
	c2 = cX
	c3 = cY
	c4 = cZ
a9:
	nx = m.G1
	if nx == 0 {
		goto ba
	}
	bx = fq
bb:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	nB = m.G1
	if nB == 0 {
		goto be
	}
	fr = bx
	c5 = c0
	c6 = c1
	c7 = c2
	c8 = c3
	c9 = c4
bf:
	nC = m.G1
	if nC == 0 {
		goto bg
	}
	by = fr
bh:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(e == 18) != 0 {
		goto bi
	}
bj:
	nG = m.G1
	if nG == 0 {
		goto bk
	}
	fs = by
	da = c5
	db = c6
	dc = c7
	dd = c8
	de = c9
bl:
	nH = m.G1
	if nH == 0 {
		goto bm
	}
	bz = fs
bn:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(e == 19) != 0 {
		goto bo
	}
bp:
	nL = m.G1
	if nL == 0 {
		goto bq
	}
	ft = bz
	fu = da
	fv = db
	fw = dc
	fx = dd
	fy = de
br:
	nM = m.G1
	if nM == 0 {
		goto bs
	}
	df = ft
bt:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 20) != 0 {
		goto bu
	}
bv:
	nQ = m.G1
	if nQ == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	n0 = m.G1
	if n0 == 1 {
		dg = av
		dh = bC
		di = as
		dj = at
		dk = au
		dl = 2
		goto d
	}
	fA = fz
	goto O
T:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 36
	gd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(y)))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = ge
	Z = gm
	du = gh
	aw = gi
	c = gf
	ax = gj
	bD = gk
	K = gg
	z = gl
	goto U
a:
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = o
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 4
	nW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = n
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 36
	fz = 0
	goto l
V:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	e = gu
	goto W
X:
	gw = m.G0
	dv = gw - 48
	m.G0 = dv
	f = dv
	goto Y
Z:
	gy = m.G1
	if gy == 2 {
		goto bx
	}
	ay = Z
by:
	gF = m.G1
	gG = m.G1
	if gG == 2 {
		goto bz
	}
	dx = 0
bA:
	if base.B2i32(gF == 0)|base.B2i32(dx == 0) != 0 {
		goto bB
	}
	dy = ay
bC:
	gP = m.G1
	if gP == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g0 = m.G1
	if g0 == 1 {
		g = q
		h = Z
		i = aw
		j = c
		k = ax
		l = bD
		n = z
		o = 0
		goto a
	}
	d = dA
	goto aa
bx:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ay = gE
	goto by
bE:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + dz
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = ay
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + dz
	dA = 0
	goto m
bz:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	dx = gM
	goto bA
bB:
	m.StepsLeft = b - 1
	gN = Fn6063(m, ay, 11, 16922254, 3441)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto bE
	}
	dy = gN
	goto bC
bD:
	dA = dy
	goto m
ab:
	m.StepsLeft = b - 1
	g2 = Fn5302(m, q)
	a = m.M
	b = m.StepsLeft
	dB = 1
	g3 = m.G1
	if g3 == dB {
		g = q
		h = Z
		i = aw
		j = c
		k = ax
		l = d
		n = z
		o = dB
		goto a
	}
	v = g2
	goto ac
ad:
	az = f + 32
	L = f + 12
	goto ae
af:
	m.StepsLeft = b - 1
	g6 = Fn5293(m, v, az, L)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		g = q
		h = v
		i = az
		j = c
		k = L
		l = d
		n = z
		o = 2
		goto a
	}
	bE = g6
	goto ag
ah:
	aA = bE
	goto ai
aj:
	if aA != 0 {
		fo = q
		cP = v
		cQ = aA
		cR = c
		cS = L
		cT = z
		goto aS
	}
	N = c + K
	if uint32(N) < uint32(c) {
		cU = q
		bq = v
		br = N
		bs = c
		bt = L
		bu = z
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dD = base.B2i32(uint32(dC) < uint32(N))
	if uint32(dC) < uint32(N) {
		cU = q
		bq = v
		br = N
		bs = c
		bt = dD
		bu = z
		goto k
	}
	t = N
	bF = dD
	goto ak
al:
	if K == 0 {
		goto bF
	}
	hb = m.G0
	bG = hb - 16
	m.G0 = bG
	dE = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	hc = *(*int32)(unsafe.Add(a, uint32(dF+248)))
	if hc == 0 {
		goto bG
	}
	bH = 2
bH:
	m.G0 = bG + 16
	aa = bH
	p = base.B2i32(bH == 2)
	goto am
bF:
	cK = q
	bo = 1
	cL = t
	cM = c
	cN = bF
	cO = z
	goto j
bG:
	hd = *(*int32)(unsafe.Add(a, uint32(dF+244)))
	bH = hd
	goto bH
an:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 3) != 0 {
		goto bI
	}
	Q = v
bJ:
	jv = m.G1
	if jv == 0 {
		goto bK
	}
	bR = aa
bL:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(e == 4) != 0 {
		goto bM
	}
	H = Q
bN:
	jz = m.G1
	if jz == 0 {
		goto bO
	}
	aQ = q
	R = bR
bP:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 5) != 0 {
		goto bQ
	}
	aR = aQ
bR:
	jD = m.G1
	if jD == 0 {
		goto bS
	}
	en = aR
bT:
	bS = en
	r = H
	u = R
	goto ao
bI:
	hg = m.G1
	if hg == 2 {
		goto bU
	}
	ab = aa
	dH = s
	dI = s
	ac = c
	ad = K
	aB = d
	bI = q
bV:
	hs = m.G1
	if hs == 2 {
		goto bW
	}
	ae = s
bX:
	hz = m.G1
	if hz == 0 {
		goto bY
	}
	A = dH
	aC = dI
bZ:
	hC = m.G1
	dK = 0
	if base.B2i32(hC == dK)|base.B2i32(ae == dK) != 0 {
		goto b0
	}
	af = aC
b1:
	h9 = m.G1
	if h9 == 0 {
		goto b2
	}
	aG = ab
b3:
	ia = m.G1
	if ia|aG != 0 {
		goto b4
	}
	d4 = 1
	bP = ac<<(uint(d4)%32) | d4
b5:
	iI = m.G1
	if iI == 0 {
		goto b6
	}
	aJ = bP
b7:
	iJ = m.G1
	if iJ|aJ != 0 {
		goto b8
	}
	ef = 1
	aM = ad<<(uint(ef)%32) | ef
b9:
	jg = m.G1
	if jg == 0 {
		goto ca
	}
cb:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(ae == 3) != 0 {
		goto cc
	}
	eh = aM
cd:
	ei = eh
ce:
	jk = m.G1
	if jk == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ju = m.G1
	if ju == 1 {
		g = q
		h = v
		i = t
		j = c
		k = aa
		l = d
		n = p
		o = 3
		goto a
	}
	Q = ej
	goto bJ
bU:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 28
	hk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	hm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ab = hl
	dH = hp
	dI = hr
	ac = hn
	ad = ho
	aB = hq
	bI = hm
	goto bV
c:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = aP
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aO
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 28
	ej = 0
	goto n
bW:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	ae = hy
	goto bX
bY:
	hA = m.G0
	dJ = hA - 32
	m.G0 = dJ
	hB = *(*int32)(unsafe.Add(a, _consts[113]))
	A = dJ
	aC = hB
	goto bZ
b0:
	bJ = 0
	hD = m.G1
	if hD == 2 {
		goto cg
	}
	bK = ab
	aE = aC
	dL = bJ
	dM = bJ
ch:
	hM = m.G1
	if hM == 2 {
		goto ci
	}
	dN = bJ
cj:
	hT = m.G1
	if hT == 0 {
		goto ck
	}
	bM = dL
	bN = dM
cl:
	hV = m.G1
	dP = 0
	if base.B2i32(hV == dP)|base.B2i32(dN == dP) != 0 {
		goto cm
	}
	dR = aE
cn:
	hY = m.G1
	if hY == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h8 = m.G1
	if h8 == 1 {
		aN = ab
		aO = aC
		aP = 0
		goto c
	}
	af = dS
	goto b1
cg:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bK = hI
	aE = hJ
	dL = hL
	dM = hK
	goto ch
cp:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = dQ
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bM
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	dS = 0
	goto o
ci:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	dN = hS
	goto cj
ck:
	hU = m.G0
	bL = hU - 16
	m.G0 = bL
	dO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dO
	bM = dO
	bN = bL
	goto cl
cm:
	dQ = 0
	m.StepsLeft = b - 1
	hW = Fn8604(m, bM, bK, aE, dQ)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cp
	}
	dR = hW
	goto cn
co:
	m.G0 = bN + 16
	dS = dR
	goto o
b2:
	if af == 0 {
		ei = 10
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	aG = base.B2i32(1073741823 < uint32(ac))
	goto b3
b4:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(ae == 1) != 0 {
		goto cq
	}
	d3 = aG
cr:
	bP = d3
	goto b5
cq:
	dT = 0
	ic = m.G1
	if ic == 2 {
		goto cs
	}
	aH = ac
	dV = dT
ct:
	ik = m.G1
	if ik == 2 {
		goto cu
	}
	dW = dT
cv:
	ir = m.G1
	if ir == 0 {
		goto cw
	}
	aI = dV
cx:
	it = m.G1
	dX = 0
	if base.B2i32(it == dX)|base.B2i32(dW == dX) != 0 {
		goto cy
	}
	O = aI
cz:
	iw = m.G1
	if iw == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d2 = 1
	iH = m.G1
	if iH == d2 {
		aN = aG
		aO = af
		aP = d2
		goto c
	}
	d3 = d1
	goto cr
cs:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(dU)))
	ij = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	aH = ii
	dV = ij
	goto ct
cB:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aH
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = aI
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 8
	d1 = 0
	goto p
cu:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dW = iq
	goto cv
cw:
	is = *(*int32)(unsafe.Add(a, _consts[34]))
	aI = is
	goto cx
cy:
	bO = 1
	m.StepsLeft = b - 1
	iu = Fn3221(m, aI, bO, bO)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == bO {
		goto cB
	}
	O = iu
	goto cz
cA:
	dY = *(*int32)(unsafe.Add(a, uint32(O)))
	if dY&16384 != 0 {
		goto cC
	}
	ix = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = aH
	dZ = 1
cD:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = dZ
	d1 = O
	goto p
cC:
	*(*int32)(unsafe.Add(a, uint32(O))) = dY&-16744449 | 32768
	dZ = aH
	goto cD
b6:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bP
	aJ = base.B2i32(1073741823 < uint32(ad))
	goto b7
b8:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(ae == 2) != 0 {
		goto cE
	}
	ee = aJ
cF:
	aM = ee
	goto b9
cE:
	d5 = 0
	iL = m.G1
	if iL == 2 {
		goto cG
	}
	aK = ad
	d7 = d5
cH:
	iS = m.G1
	if iS == 2 {
		goto cI
	}
	d8 = d5
cJ:
	iZ = m.G1
	if iZ == 0 {
		goto cK
	}
	aL = d7
cL:
	i1 = m.G1
	d9 = 0
	if base.B2i32(i1 == d9)|base.B2i32(d8 == d9) != 0 {
		goto cM
	}
	P = aL
cN:
	i4 = m.G1
	if i4 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jf = m.G1
	if jf == 1 {
		aN = aJ
		aO = af
		aP = 2
		goto c
	}
	ee = ed
	goto cF
cG:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	iR = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	aK = iQ
	d7 = iR
	goto cH
cP:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aK
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = aL
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 8
	ed = 0
	goto q
cI:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	d8 = iY
	goto cJ
cK:
	i0 = *(*int32)(unsafe.Add(a, _consts[34]))
	aL = i0
	goto cL
cM:
	bQ = 1
	m.StepsLeft = b - 1
	i2 = Fn3221(m, aL, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == bQ {
		goto cP
	}
	P = i2
	goto cN
cO:
	ea = *(*int32)(unsafe.Add(a, uint32(P)))
	if ea&16384 != 0 {
		goto cQ
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = aK
	eb = 1
cR:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = eb
	ed = P
	goto q
cQ:
	*(*int32)(unsafe.Add(a, uint32(P))) = ea&-16744449 | 32768
	eb = aK
	goto cR
ca:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aM
	goto cb
cc:
	eg = 1
	m.StepsLeft = b - 1
	ji = Fn8066(m, aB, 4016, A, eg)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == eg {
		aN = aM
		aO = af
		aP = 3
		goto c
	}
	eh = ji
	goto cd
cf:
	m.G0 = A + 32
	ej = ei
	goto n
bK:
	ek = base.B2i32(Q != 10)
	if Q != 10 {
		cK = q
		bo = Q
		cL = t
		cM = c
		cN = ek
		cO = p
		goto j
	}
	bR = ek
	goto bL
bM:
	m.StepsLeft = b - 1
	jx = Fn5302(m, q)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		g = q
		h = Q
		i = t
		j = c
		k = bR
		l = d
		n = p
		o = 4
		goto a
	}
	H = jx
	goto bN
bO:
	aQ = f + 32
	R = f + 12
	goto bP
bQ:
	m.StepsLeft = b - 1
	jB = Fn5293(m, H, aQ, R)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		g = aQ
		h = H
		i = t
		j = c
		k = R
		l = d
		n = p
		o = 5
		goto a
	}
	aR = jB
	goto bR
bS:
	jE = base.B2i32(aR == 0)
	if aR == 0 {
		fp = jE
		cV = H
		cW = t
		cX = c
		cY = R
		cZ = p
		goto a3
	}
	el = *(*int32)(unsafe.Add(a, uint32(H+4)))
	em = base.B2i32(uint32(el) < uint32(t))
	if uint32(el) < uint32(t) {
		fq = em
		c0 = H
		c1 = t
		c2 = c
		c3 = R
		c4 = p
		goto a9
	}
	en = em
	goto bT
ap:
	aS = 0
	jG = m.G1
	if jG == 2 {
		goto cS
	}
	bT = r
	eo = aS
	ep = aS
	eq = aS
cT:
	jP = m.G1
	if jP == 2 {
		goto cU
	}
	bU = aS
cV:
	jW = m.G1
	if jW == 0 {
		goto cW
	}
	bV = eo
	bW = eq
cX:
	jY = m.G1
	if bW != 0 {
		goto cY
	}
	er = 1
cZ:
	if er == 0 {
		aY = bV
		goto e
	}
	bX = bT
	es = bV
	et = ep
	eu = bW
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = m.G1
	if jZ == 0 {
		goto c1
	}
	ah = bX
	aU = es
	bZ = et
	aV = eu
c2:
	j0 = m.G1
	if j0 == 0 {
		goto c3
	}
c4:
	j1 = m.G1
	ew = 0
	if base.B2i32(j1 == ew)|base.B2i32(bU == ew) != 0 {
		goto c5
	}
c6:
	j3 = m.G1
	if j3 == 0 {
		goto c7
	}
c8:
	j4 = m.G1
	if j4 == 0 {
		goto c9
	}
	b0 = aU
	aW = bZ
	b1 = aV
da:
	j5 = m.G1
	if j5 == 0 {
		goto db
	}
	b3 = b0
dc:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bU == 1) != 0 {
		goto dd
	}
de:
	j8 = m.G1
	if j8 == 0 {
		goto df
	}
	eA = b3
dg:
	j9 = m.G1
	if j9 == 0 {
		goto dh
	}
	eD = eA
di:
	aY = eD
e:
	kc = m.G1
	if kc == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	km = m.G1
	if km == 1 {
		g = bS
		h = r
		i = t
		j = c
		k = u
		l = d
		n = p
		o = 6
		goto a
	}
	a0 = ai
	goto aq
cS:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 16
	jK = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(aT)))
	jM = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bT = jL
	eo = jM
	ep = jO
	eq = jN
	goto cT
r:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = eH
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ah
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = eF
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 16
	ai = 0
	goto b
cU:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	bU = jV
	goto cV
cW:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bT+8))))
	bV = 1
	bW = jX & 128
	goto cX
cY:
	er = jY
	goto cZ
c1:
	ev = 0
	ag = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	if ag == 2 {
		aY = ev
		goto e
	}
	if ag == 0 {
		goto dk
	}
	if ag&3 != 0 {
		goto dl
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bY&2048 != 0 {
		goto dm
	}
	ah = ag
	aU = ev
	bZ = bY
	aV = bY&31 - 5
	goto c2
dk:
	ai = 1
	goto b
dl:
	ai = 1
	goto b
dm:
	ai = 1
	goto b
c3:
	switch aV {
	case 0:
		aY = aU
		goto e
	default:
	case 7:
		goto c8
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn3989(m, ah, 16829635)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		eE = aU
		eF = bZ
		eG = aV
		eH = 0
		goto r
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	ex = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	ey = ex & -2
	b0 = ey
	aW = ex
	b1 = ey
	goto da
db:
	aX = b0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 17962992 {
		eA = aX
		goto dg
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if b2 != 0 {
		aX = b2
		goto dn
	}
	b3 = b2
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn3988(m, b1, 17962992)
	a = m.M
	b = m.StepsLeft
	ez = 1
	j7 = m.G1
	if j7 == ez {
		eE = b3
		eF = aW
		eG = b1
		eH = ez
		goto r
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	eB = ah + 20
	b4 = 1
	if aW&b4 == 0 {
		goto do
	}
	b5 = eB
dp:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b5+8))))
	kb = base.B2i32(eC&128 == 0)
	if eC&128 == 0 {
		bX = b5
		es = b4
		et = aW
		eu = kb
		goto c0
	}
	eD = b4
	goto di
do:
	ka = *(*int32)(unsafe.Add(a, uint32(eB)))
	b5 = ka
	goto dp
dj:
	ai = aY
	goto b
ar:
	if a0 != 0 {
		fr = a0
		c5 = r
		c6 = t
		c7 = c
		c8 = u
		c9 = p
		goto bf
	}
	a1 = f + 32
	aj = f + 12
	goto as
at:
	m.StepsLeft = b - 1
	kp = Fn5293(m, r, a1, aj)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		g = a1
		h = r
		i = aj
		j = c
		k = u
		l = d
		n = p
		o = 7
		goto a
	}
	a2 = kp
	goto au
av:
	ks = base.B2i32(a2 == 0)
	if a2 == 0 {
		fs = ks
		da = r
		db = aj
		dc = c
		dd = u
		de = p
		goto bl
	}
	a3 = f + 28
	w = f + 24
	goto aw
ax:
	m.StepsLeft = b - 1
	ku = Fn5293(m, r, a3, w)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		g = a3
		h = r
		i = w
		j = c
		k = u
		l = d
		n = p
		o = 8
		goto a
	}
	b6 = ku
	goto ay
az:
	m.StepsLeft = b - 1
	kx = Fn5007(m, d)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		g = b6
		h = r
		i = w
		j = c
		k = u
		l = d
		n = p
		o = 9
		goto a
	}
	b7 = kx
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	kA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eI = c + kA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eI
	b8 = eI
	goto aC
aD:
	eJ = 0
	kC = m.G1
	if kC == 2 {
		goto dq
	}
	C = d
dr:
	kJ = m.G1
	if kJ == 2 {
		goto ds
	}
	b9 = eJ
dt:
	kQ = m.G1
	if kQ != 0 {
		goto du
	}
	ca = base.B2i32(C == 0)
dv:
	kR = m.G1
	kS = m.G1
	if kS != 0 {
		goto dw
	}
	if ca != 0 {
		goto f
	}
	if C&3 != 0 {
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if eK&2048 != 0 {
		goto f
	}
	eL = base.B2i32(eK&16415 != 16389)
dx:
	if eL != 0 {
		goto dy
	}
	eM = 1
dz:
	cb = 0
	kT = m.G1
	if base.B2i32(kT == cb)|base.B2i32(b9 == cb) != 0 {
		goto dA
	}
	eN = cb
dB:
	if eN != 0 {
		goto dC
	}
dD:
	kV = m.G1
	if kV == 0 {
		goto dE
	}
f:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(b9 == 1) != 0 {
		goto dF
	}
dG:
	kY = m.G1
	if kY == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	k9 = m.G1
	if k9 == 1 {
		g = b8
		h = r
		i = w
		j = c
		k = u
		l = d
		n = p
		o = 10
		goto a
	}
	cc = eR
	goto aE
dq:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	C = kI
	goto dr
t:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = eP
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	eQ = 4
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + eQ
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = C
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + eQ
	eR = 0
	goto s
ds:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	b9 = kP
	goto dt
du:
	ca = eJ
	goto dv
dw:
	eL = ca
	goto dx
dy:
	eM = kR
	goto dz
dA:
	eN = eM
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn7533(m, C)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		eP = 0
		goto t
	}
	goto dD
dE:
	eR = C
	goto s
dF:
	m.StepsLeft = b - 1
	Fn4072(m, C)
	a = m.M
	b = m.StepsLeft
	eO = 1
	kX = m.G1
	if kX == eO {
		eP = eO
		goto t
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eS = cc + 12
	lb = *(*int32)(unsafe.Add(a, uint32(eS)))
	cd = eS
	S = lb
	goto aG
aH:
	eT = 0
	ld = m.G1
	if ld == 2 {
		goto dI
	}
	a4 = S
dJ:
	lk = m.G1
	if lk == 2 {
		goto dK
	}
	a5 = eT
dL:
	lr = m.G1
	if lr != 0 {
		goto dM
	}
	eU = base.B2i32(a4 == 0)
dN:
	ls = m.G1
	if ls == 0 {
		goto dO
	}
	a6 = a4
dP:
	lv = m.G1
	eW = 0
	if base.B2i32(lv == eW)|base.B2i32(a5 == eW) != 0 {
		goto dQ
	}
dR:
	lx = m.G1
	if lx == 0 {
		goto dS
	}
	ce = a6
dT:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(a5 == 1) != 0 {
		goto dU
	}
dV:
	lA = m.G1
	if lA == 0 {
		goto dW
	}
	cf = ce
dX:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(a5 == 2) != 0 {
		goto dY
	}
dZ:
	lE = m.G1
	if lE == 0 {
		goto d0
	}
u:
	lP = m.G1
	if lP == 1 {
		g = cd
		h = r
		i = w
		j = S
		k = u
		l = d
		n = p
		o = 11
		goto a
	}
	goto aI
dI:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	a4 = lj
	goto dJ
g:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = ch
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	eZ = 4
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + eZ
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = cg
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + eZ
	goto u
dK:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	a5 = lq
	goto dL
dM:
	eU = eT
	goto dN
dO:
	if eU != 0 {
		lu = *(*int32)(unsafe.Add(a, _consts[112]))
		a6 = lu
		goto dP
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	lt = base.B2i32(eV < 0)
	if eV < 0 {
		ce = lt
		goto dT
	}
	goto u
dQ:
	eX = 0
	m.StepsLeft = b - 1
	Fn3962(m, a6, 16848051, eX)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		cg = a6
		ch = eX
		goto g
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	eY = 1
	lz = m.G1
	if lz == eY {
		cg = ce
		ch = eY
		goto g
	}
	goto dV
dW:
	lB = *(*int32)(unsafe.Add(a, _consts[112]))
	cf = lB
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn3962(m, cf, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		cg = cf
		ch = 2
		goto g
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 3013
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = S
	e0 = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = e0
	ci = e0
	goto aK
aL:
	a7 = 0
	lS = m.G1
	if lS == 2 {
		goto d1
	}
	a9 = r
	cj = a7
	e1 = a7
	ck = a7
d2:
	l4 = m.G1
	if l4 == 2 {
		goto d3
	}
	ba = a7
d4:
	mb = m.G1
	if mb == 0 {
		goto d5
	}
	bb = e1
d6:
	md = m.G1
	if bb != 0 {
		goto d7
	}
	e2 = 1
d8:
	if e2 != 0 {
		goto d9
	}
	cr = a9
	e9 = cj
	fa = bb
	fb = ck
ea:
	mn = m.G1
	if mn == 0 {
		goto eb
	}
	fc = cr
	cs = e9
	ct = fa
	cu = fb
ec:
	mo = m.G1
	if mo == 0 {
		goto ed
	}
	bg = fc
ee:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(ba == 1) != 0 {
		goto ef
	}
eg:
	ms = m.G1
	if ms == 0 {
		goto eh
	}
	al = bg
	bh = cs
	bi = ct
	bj = cu
h:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(ba == 2) != 0 {
		goto ei
	}
ej:
	mv = m.G1
	if mv == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mF = m.G1
	if mF == 1 {
		g = ci
		h = r
		i = w
		j = S
		k = u
		l = d
		n = p
		o = 12
		goto a
	}
	cA = fe
	goto aM
d1:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 16
	lW = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(a8)))
	lY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	l3 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = lX
	cj = l3
	e1 = lY
	ck = lZ
	goto d2
i:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = cz
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cv
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cw
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	fe = 0
	goto v
d3:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	ba = ma
	goto d4
d5:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(a9+9))))
	bb = base.B2i32(mc&2 == 0)
	goto d6
d7:
	e2 = md
	goto d8
d9:
	cl = a9
	T = cj
	U = bb
	V = ck
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = m.G1
	if me == 0 {
		goto em
	}
	bc = cl
	ak = T
	bd = U
	cm = V
en:
	mg = m.G1
	if mg == 0 {
		goto eo
	}
	co = cm
ep:
	mh = m.G1
	e5 = 0
	if base.B2i32(mh == e5)|base.B2i32(ba == e5) != 0 {
		goto eq
	}
er:
	mj = m.G1
	if mj == 0 {
		goto es
	}
	cp = co
et:
	mk = m.G1
	if mk == 0 {
		goto eu
	}
	e7 = bc
	e8 = bd
ev:
	cr = e7
	e9 = ak
	fa = e8
	fb = cp
	goto ea
em:
	x = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	if x == 2 {
		fc = x
		cs = T
		ct = U
		cu = V
		goto ec
	}
	if x == 0 {
		al = x
		bh = T
		bi = U
		bj = V
		goto h
	}
	if x&3 != 0 {
		al = x
		bh = T
		bi = U
		bj = V
		goto h
	}
	mf = *(*int32)(unsafe.Add(a, uint32(x)))
	if mf&31 != 12 {
		al = x
		bh = T
		bi = U
		bj = V
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	e4 = e3 & -2
	bc = x
	ak = e3
	bd = e4
	cm = e4
	goto en
eo:
	be = cm
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 17962992 {
		cp = be
		goto et
	}
	cn = *(*int32)(unsafe.Add(a, uint32(be+52)))
	if cn != 0 {
		be = cn
		goto ew
	}
	co = cn
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn3988(m, bd, 17962992)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		cv = bc
		cw = ak
		cx = bd
		cy = co
		cz = 0
		goto i
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	e6 = bc + 20
	if ak&1 == 0 {
		goto ex
	}
	bf = e6
ey:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(bf+9))))
	cq = mm & 2
	if cq != 0 {
		cl = bf
		T = ak
		U = cq
		V = cp
		goto el
	}
	e7 = bf
	e8 = cq
	goto ev
ex:
	ml = *(*int32)(unsafe.Add(a, uint32(e6)))
	bf = ml
	goto ey
eb:
	fe = cr
	goto v
ed:
	mp = *(*int32)(unsafe.Add(a, _consts[114]))
	bg = mp
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn3962(m, bg, 16984575, 0)
	a = m.M
	b = m.StepsLeft
	fd = 1
	mr = m.G1
	if mr == fd {
		cv = bg
		cw = cs
		cx = ct
		cy = cu
		cz = fd
		goto i
	}
	goto eg
eh:
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	m.StepsLeft = b - 1
	Fn3989(m, al, 16829635)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		cv = al
		cw = bh
		cx = bi
		cy = bj
		cz = 2
		goto i
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cB = cA + 16
	am = *(*int32)(unsafe.Add(a, uint32(cB)))
	mH = base.B2i32(am == -1)
	if am == -1 {
		ft = mH
		fu = cB
		fv = w
		fw = am
		fx = u
		fy = p
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = am + 1
	ff = f + 32
	bl = ff
	bm = ff
	cC = am
	goto aO
aP:
	cD = 0
	mJ = m.G1
	if mJ == 2 {
		goto ez
	}
	cE = 3014
	cF = bl
	cG = 3015
	bn = bm
	fg = cD
	fh = cD
eA:
	mU = m.G1
	if mU == 2 {
		goto eB
	}
	fi = cD
eC:
	m1 = m.G1
	if m1 == 0 {
		goto eD
	}
	cI = fg
	cJ = fh
eE:
	m3 = m.G1
	fk = 0
	if base.B2i32(m3 == fk)|base.B2i32(fi == fk) != 0 {
		goto eF
	}
	fl = bn
eG:
	m6 = m.G1
	if m6 == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ng = m.G1
	if ng == 1 {
		g = bl
		h = bm
		i = w
		j = cC
		k = u
		l = d
		n = p
		o = 13
		goto a
	}
	fn = fm
	goto aQ
ez:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 24
	mN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(mN)))
	mO = *(*int32)(unsafe.Add(a, uint32(W)))
	mP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(W)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cE = mO
	cF = mP
	cG = mQ
	bn = mR
	fg = mT
	fh = mS
	goto eA
eI:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = 0
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = cI
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 24
	fm = 0
	goto w
eB:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	fi = m0
	goto eC
eD:
	m2 = m.G0
	cH = m2 - 16
	m.G0 = cH
	fj = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = fj
	cI = fj
	cJ = cH
	goto eE
eF:
	m.StepsLeft = b - 1
	m4 = Fn4118(m, cI, cE, cF, cG, bn)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto eI
	}
	fl = m4
	goto eG
eH:
	m.G0 = cJ + 16
	fm = fl
	goto w
aR:
	m.G0 = f + 48
	fz = bo
	goto l
aT:
	nj = *(*int32)(unsafe.Add(a, _consts[114]))
	bp = nj
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3962(m, bp, 16984764, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = bp
		h = cP
		i = cQ
		j = cR
		k = cS
		l = d
		n = cT
		o = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	no = *(*int32)(unsafe.Add(a, _consts[24]))
	bv = no
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3962(m, bv, 16983847, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		g = bv
		h = bq
		i = br
		j = bs
		k = bt
		l = d
		n = bu
		o = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	nt = *(*int32)(unsafe.Add(a, _consts[114]))
	bw = nt
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3962(m, bw, 16984764, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		g = bw
		h = cV
		i = cW
		j = cX
		k = cY
		l = d
		n = cZ
		o = 16
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ny = *(*int32)(unsafe.Add(a, _consts[24]))
	bx = ny
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3962(m, bx, 16983847, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		g = bx
		h = c0
		i = c1
		j = c2
		k = c3
		l = d
		n = c4
		o = 17
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	nD = *(*int32)(unsafe.Add(a, _consts[115]))
	by = nD
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3962(m, by, 16984373, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		g = by
		h = c5
		i = c6
		j = c7
		k = c8
		l = d
		n = c9
		o = 18
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	nI = *(*int32)(unsafe.Add(a, _consts[114]))
	bz = nI
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3962(m, bz, 16984669, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		g = bz
		h = da
		i = db
		j = dc
		k = dd
		l = d
		n = de
		o = 19
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	nN = *(*int32)(unsafe.Add(a, _consts[116]))
	df = nN
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3962(m, df, 16983483, 0)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		g = df
		h = fu
		i = fv
		j = fw
		k = fx
		l = d
		n = fy
		o = 20
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = E + 16
	m.StepsLeft = b
	return fA
}
func Fn5401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, A, D, f, ck, cl, cm, aP, W, S, E, L int32
	var F, G, H, eS, eT, eU, eV, eW, eX, eY, j, eZ, e0, N, cn, e1 int32
	var e2, c, aQ, B, e3, co, e4, e5, cp, e6, aR, e7, e8, aS, O, e9 int32
	var fa, cq, fb, bK, fc, cr, fd, fe, aT, ff, fg, fh, cs, aU, bL, fi int32
	var fj, fk, ct, bM, X, fl, fm, fn, fo, fp, fq, h, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, cu, cv, k, bN, bO, Y, at int32
	var aV, Z, cw, au, aa, ab, fE, fF, fG, fH, fI, fJ, fK, T, fL, fM int32
	var bP, fN, fO, aW, I, bQ, fP, cx, fQ, fR, fS, fT, fU, fV, fW, aX int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, cy, cz, f5, f6, cA, f7, f8, f9 int32
	var ga, gb, gc, cB, gd, ge, gf, gg, gh, cC, gi, J, gj, gk, aY, aZ int32
	var gl, cD, gm, gn, gp, gq, gr, a0, gs, gt, gu, gv, bR, bS, a1, cE int32
	var gw, gx, gy, gz, gA, gB, gC, cF, gD, gE, av, bT, bU, gF, cG, bV int32
	var gG, gH, cH, gI, gJ, gK, gL, gM, gN, gO, a2, gP, gQ, gR, cI, cJ int32
	var gS, cK, gT, gU, cL, a3, C, gV, cM, cN, cO, bW, a4, U, ac, gW int32
	var cP, cQ, a5, a6, cR, ad, a7, a8, gX, gY, gZ, cS, cT, aw, cU, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, a9, g9, ha, hb, hc, hd, he, hf int32
	var hg, cV, cW, hh, hi, cX, hj, hk, hl, hm, hn, ho, cY, hp, hq, hr int32
	var hs, ht, cZ, hu, c0, ba, hv, bX, c1, bY, c2, c3, c4, c5, c6, c7 int32
	var bb, bc, bd, hw, c8, c9, hx, da, db, dc, be, ax, bf, ay, az, hy int32
	var bg, hz, hA, hB, hC, hD, dd, hE, de, df, bh, bi, bZ, hF, hG, hH int32
	var hI, dg, dh, di, dj, dk, dl, dm, dn, do, dp, hJ, dq, hK, hL, hM int32
	var hN, hO, dr, hP, hQ, b0, ds, hR, hS, hT, hU, hV, hW, hX, dt, hY int32
	var hZ, bj, h0, b1, b2, h1, du, h2, h3, h4, h5, h6, h7, h8, h9, dv int32
	var ia, ib, ic, id, ie, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, ig, ih, ii, ij, ik, il, i, im, in, io, ip, iq, ir, dw, dx int32
	var is, aA, bk, aq, it, iu, iv, iw, ix, iy, iz, iA, bl, iB, iC, iD int32
	var iE, iF, iG, iH, iI, dy, dz, iJ, iK, dA, iL, iM, iN, iO, iP, iQ int32
	var dB, iR, iS, iT, iU, iV, dC, iW, l, iX, aB, iY, dD, iZ, i0, i1 int32
	var i2, i3, bm, i4, i5, i6, i7, b3, b4, bn, dE, i8, i9, ja, jb, jc int32
	var jd, je, dF, jf, jg, aC, b5, b6, jh, dG, b7, ji, jj, dH, jk, jl int32
	var jm, jn, jo, jp, jq, bo, jr, js, jt, dI, ju, dJ, jv, dK, jw, jx int32
	var dL, b8, bp, P, jy, dM, dN, aD, aE, aF, dO, dP, dQ, bq, ar, aG int32
	var jz, jA, jB, dR, dS, aH, br, bs, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, bt, jL, jM, jN, jO, jP, jQ, jR, jS, dT, dU, jT, jU, dV, jV int32
	var jW, jX, jY, jZ, j0, dW, j1, j2, j3, j4, j5, dX, j6, dY, aI, j7 int32
	var K, dZ, d0, d1, aJ, Q, b9, j8, j9, ka, bu, aK, aL, kb, kc, kd int32
	var ca, ke, d2, cb, d3, d4, kf, kg, d5, cc, bv, d6, bw, bx, by, bz int32
	var bA, bB, kh, d7, ki, bC, bD, kj, bE, kk, cd, kl, km, kn, ko, kp int32
	var ce, kq, kr, ks, bF, d8, d9, kt, ku, kv, kw, kx, ky, kz, ea, kA int32
	var eb, bG, V, kB, ec, cf, cg, ch, kC, ed, kD, kE, bH, kF, kG, ee int32
	var ef, eg, kH, eh, kI, ei, kJ, kK, kL, kM, kN, kO, ci, kP, kQ, kR int32
	var ej, kS, bI, kT, kU, ek, el, em, kV, kW, aM, bJ, aN, kX, kY, kZ int32
	var en, k0, eo, k1, ep, eq, er, es, k2, et, eu, aO, ev, k3, ew, k4 int32
	var k5, k6, ex, R, cj, k7, ey, k8, k9, la, lb, lc, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, ld, le, lf, lg, lh, li, g int32
	var lj, lk, ll int32
	var as, lm, ln, lo, lp, lq, lr, ls, lt int64
	_, _ = hA, hG
	d = 0
	ez = m.G1
	if ez == 2 {
		goto n
	}
	A = l0
	D = l1
	f = l2
	ck = d
	cl = d
	cm = d
	aP = d
	W = d
	S = d
	E = d
	L = d
	F = d
	G = d
	H = d
o:
	eS = m.G1
	if eS == 2 {
		goto p
	}
	j = d
q:
	eZ = m.G1
	if eZ == 0 {
		goto r
	}
	c = ck
	aQ = cl
	B = cm
s:
	e3 = m.G1
	co = 0
	if base.B2i32(e3 == co)|base.B2i32(j == co) != 0 {
		goto t
	}
	cp = aQ
u:
	e6 = m.G1
	if e6 != 0 {
		goto v
	}
	aR = base.B2i32(D == 0)
w:
	e7 = m.G1
	if e7 == 0 {
		goto x
	}
	aS = aR
	O = aP
y:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	bK = aS
A:
	fc = m.G1
	if fc == 0 {
		goto B
	}
	aT = bK
C:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	cs = aT
E:
	aU = cs
	bL = O
d:
	fi = m.G1
	if fi == 0 {
		goto F
	}
	bM = D
	X = bL
G:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	iq = m.G1
	if iq == 0 {
		goto J
	}
	aA = bM
	bk = aU
	aq = W
K:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	l = S
M:
	iX = m.G1
	if iX == 0 {
		goto N
	}
	aB = bk
O:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
	dJ = aA
Q:
	jv = m.G1
	if jv == 0 {
		goto R
	}
	b8 = dJ
	bp = B
	P = L
S:
	jy = m.G1
	if jy == 0 {
		goto T
	}
	dM = aq
	dN = E
	aD = F
	aE = G
	aF = H
U:
	dO = b8
	dP = aB
	dQ = bp
	bq = X
	ar = dM
	aG = dN
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = m.G1
	if jz == 0 {
		goto W
	}
	aH = dO
	br = dP
	bs = dQ
X:
	jC = m.G1
	if jC|br == 0 {
		aI = aH >> 1
		goto Y
	}
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
	dY = bq
aa:
	aI = dY
Y:
	j7 = m.G1
	if j7 == 0 {
		goto ab
	}
	bu = aH
	aK = br
	aL = bs
ac:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	ca = bu
ae:
	ke = m.G1
	if ke == 0 {
		goto af
	}
	d3 = ar
	d4 = aG
ag:
	kf = m.G1
	if kf == 0 {
		goto ah
	}
	d5 = ca
ai:
	cc = d5
	bv = aK
	d6 = aL
	bw = aI
	bx = d3
	by = d4
	bz = aD
	bA = aE
	bB = aF
aj:
	kh = m.G1
	if kh == 0 {
		goto ak
	}
	bC = cc
	bD = d6
al:
	kj = m.G1
	if kj == 0 {
		goto am
	}
	bE = bC
an:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(j == 8) != 0 {
		goto ao
	}
	bI = bE
ap:
	kT = m.G1
	if kT == 0 {
		goto aq
	}
	aM = f
	bJ = bD
	aN = bw
ar:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(j == 9) != 0 {
		goto as
	}
	en = bI
at:
	k0 = m.G1
	if k0 == 0 {
		goto au
	}
	ep = en
	eq = aM
	er = bJ
	es = aN
av:
	k2 = m.G1
	if k2 == 0 {
		goto aw
	}
ax:
	et = ep
	eu = eq
	aO = er
	ev = es
ay:
	k3 = m.G1
	if k3 == 0 {
		goto az
	}
	R = et
	cj = eu
aA:
	k7 = m.G1
	if cj != 0 {
		goto aB
	}
	ey = 1
aC:
	if ey != 0 {
		goto aD
	}
aE:
	lb = m.G1
	if lb == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 56
	eD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = eE
	D = eR
	f = eF
	ck = eG
	cl = eH
	cm = eI
	aP = eJ
	W = eK
	S = eL
	E = eM
	L = eN
	F = eO
	G = eP
	H = eQ
	goto o
a:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = z
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = y
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 56
	m.StepsLeft = b
	return 0
p:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	j = eY
	goto q
r:
	e0 = m.G0
	N = e0 + -64
	m.G0 = N
	as = 0
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(N))) = as
	cn = A + 12
	e1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	c = N
	aQ = e2
	B = cn
	goto s
t:
	m.StepsLeft = b - 1
	e4 = Fn7534(m, aQ, c, 48)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = D
		o = f
		p = aQ
		q = B
		r = aP
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 0
		goto a
	}
	cp = e4
	goto u
v:
	aR = cp
	goto w
x:
	if aR != 0 {
		aU = aR
		bL = aP
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = c + 48
	O = e8
	goto y
z:
	m.StepsLeft = b - 1
	fa = Fn7433(m, O, D, aS)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fb = m.G1
	if fb == cq {
		n = D
		o = f
		p = aS
		q = B
		r = O
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = cq
		goto a
	}
	bK = fa
	goto A
B:
	if bK != 0 {
		goto aG
	}
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aT = fe
	goto C
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fd = base.B2i32(0 <= cr)
	if 0 <= cr {
		aU = fd
		bL = O
		goto d
	}
	goto aH
D:
	m.StepsLeft = b - 1
	fg = Fn7436(m, O, D, aT)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		n = D
		o = f
		p = aT
		q = B
		r = O
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 2
		goto a
	}
	cs = fg
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1112686937
	fj = 1132
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(fj)
	lm = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = lm
	fk = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ct = fk + 96
	ln = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = base.I64_rotr(ln, int64(32))
	bM = ct
	X = 0
	goto G
H:
	fm = m.G1
	if fm == 2 {
		goto aI
	}
	cu = d
	cv = d
	k = A
	bN = d
	bO = d
	Y = d
	at = d
	aV = c
	Z = d
	cw = d
	au = d
	aa = d
	ab = d
aJ:
	fE = m.G1
	if fE == 2 {
		goto aK
	}
	T = d
aL:
	fL = m.G1
	if fL == 0 {
		goto aM
	}
	aW = cu
	I = cv
	bQ = cw
aN:
	fP = m.G1
	cx = 0
	if base.B2i32(fP == cx)|base.B2i32(T == cx) != 0 {
		goto aO
	}
	J = bO
aP:
	gj = m.G1
	if gj == 0 {
		goto aQ
	}
	aY = aW
	aZ = bN
aR:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(T == 1) != 0 {
		goto aS
	}
	cK = aY
aT:
	gT = m.G1
	if gT == 0 {
		goto aU
	}
	a3 = cK
	C = aZ
aV:
	gV = m.G1
	if gV == 0 {
		goto aW
	}
	bW = a3
	a4 = I
	U = at
	ac = au
aX:
	gW = m.G1
	if gW == 0 {
		goto aY
	}
	cP = a4
	cQ = Y
	a5 = Z
	a6 = aa
aZ:
	cR = bW
	ad = cP
	a7 = cQ
	a8 = ab
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = m.G1
	if gX != 0 {
		goto a1
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if gY&32 != 0 {
		goto a2
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	cS = gZ
a3:
	cT = *(*int32)(unsafe.Add(a, uint32(cS+ad)))
	aw = cT
	cU = base.B2i32(cT&1 == 0)
a4:
	g0 = m.G1
	if cU|g0 == 0 {
		goto a5
	}
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(T == 2) != 0 {
		goto a6
	}
	c0 = aw
a7:
	ba = c0
a8:
	hv = m.G1
	if hv == 0 {
		goto a9
	}
	c2 = ad
	c3 = a7
	c4 = a8
ba:
	c5 = ba
	c6 = c2
	c7 = c3
	bb = a5
	bc = a6
	bd = c4
bb:
	hw = m.G1
	if hw == 0 {
		goto bc
	}
	be = c5
	ax = c6
	bf = k
	ay = J
	az = c7
bd:
	hy = m.G1
	if hy == 0 {
		goto be
	}
	bg = bf
bf:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(T == 3) != 0 {
		goto bg
	}
bh:
	hC = m.G1
	if hC == 0 {
		goto bi
	}
	de = be
	df = ax
bj:
	bh = de
	bi = df
	bZ = bg
bk:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(T == 4) != 0 {
		goto bl
	}
bm:
	hI = m.G1
	if hI == 0 {
		goto bn
	}
	dg = bh
	dh = bi
	di = bZ
	dj = ay
	dk = az
	dl = U
	dm = bb
	dn = ac
	do = bc
	dp = bd
bo:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(T == 5) != 0 {
		goto bp
	}
bq:
	ie = m.G1
	if ie == 0 {
		goto br
	}
e:
	ip = m.G1
	if ip == 1 {
		n = bM
		o = f
		p = aU
		q = B
		r = X
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 3
		goto a
	}
	goto I
aI:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 52
	fq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(h)))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cu = fD
	cv = fs
	k = fr
	bN = ft
	bO = fu
	Y = fv
	at = fx
	aV = fC
	Z = fy
	cw = fw
	au = fz
	aa = fA
	ab = fB
	goto aJ
b:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ap
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ao
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 52
	goto e
aK:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	T = fK
	goto aL
aM:
	fM = m.G0
	bP = fM - 16
	m.G0 = bP
	fN = *(*int32)(unsafe.Add(a, uint32(k)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+12)))
	aW = fO
	I = bP
	bQ = bP
	goto aN
aO:
	fQ = m.G1
	if fQ == 2 {
		goto bs
	}
	aX = aW
bt:
	fX = m.G1
	fY = m.G1
	if fY == 2 {
		goto bu
	}
	cy = 0
bv:
	if base.B2i32(fX == 0)|base.B2i32(cy == 0) != 0 {
		goto bw
	}
	cA = aX
bx:
	f7 = m.G1
	if f7 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gi = m.G1
	if gi == 1 {
		ae = aW
		af = I
		ag = k
		ah = bN
		ai = bO
		aj = Y
		ak = at
		al = Z
		am = au
		an = aa
		ao = ab
		ap = 0
		goto b
	}
	J = cC
	goto aP
bs:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	aX = fW
	goto bt
bz:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cz
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cB = 4
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + cB
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = aX
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + cB
	cC = 0
	goto f
bu:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cy = f4
	goto bv
bw:
	cz = 0
	m.StepsLeft = b - 1
	f5 = Fn3032(m, cz, aX)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bz
	}
	cA = f5
	goto bx
by:
	cC = cA
	goto f
aQ:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = gk
	aZ = I + 8
	goto aR
aS:
	cD = 0
	gm = m.G1
	if gm == 2 {
		goto bA
	}
	bR = aY
	bS = 3097
	a1 = aZ
	cE = cD
bB:
	gw = m.G1
	if gw == 2 {
		goto bC
	}
	cF = cD
bD:
	gD = m.G1
	if gD == 0 {
		goto bE
	}
	bT = bS
	bU = cE
bF:
	gF = m.G1
	cG = 0
	if base.B2i32(gF == cG)|base.B2i32(cF == cG) != 0 {
		goto bG
	}
	cH = a1
bH:
	gI = m.G1
	if gI == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = 1
	gS = m.G1
	if gS == cJ {
		ae = aY
		af = I
		ag = k
		ah = aZ
		ai = J
		aj = Y
		ak = at
		al = Z
		am = au
		an = aa
		ao = ab
		ap = cJ
		goto b
	}
	cK = cI
	goto aT
bA:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 16
	gr = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(a0)))
	gt = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	bR = gs
	bS = gt
	a1 = gu
	cE = gv
	goto bB
bJ:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = bV
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bR
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bU
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 16
	cI = 0
	goto g
bC:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cF = gC
	goto bD
bE:
	gE = m.G0
	av = gE - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bS
	bT = av + 8
	bU = av
	goto bF
bG:
	bV = 0
	m.StepsLeft = b - 1
	gG = Fn7448(m, bR, 4135, bV, bT, bV)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bJ
	}
	cH = gG
	goto bH
bI:
	m.G0 = bU + 16
	cI = cH
	goto g
aU:
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	cL = *(*int32)(unsafe.Add(a, uint32(gU+12)))
	a3 = base.B2i32(1073741824 <= uint32(cL))
	C = cL
	goto aV
aW:
	if a3 != 0 {
		dg = a3
		dh = I
		di = k
		dj = J
		dk = Y
		dl = at
		dm = Z
		dn = au
		do = aa
		dp = ab
		goto bo
	}
	cM = C << 2
	cN = (cM + 15) & -16
	cO = I - cN
	m.G0 = cO
	bW = cN
	a4 = base.B2i32(C == 0)
	U = cO
	ac = cM
	goto aX
aY:
	if a4 != 0 {
		c5 = bW
		c6 = a4
		c7 = Y
		bb = Z
		bc = aa
		bd = ab
		goto bb
	}
	cP = 0
	cQ = C
	a5 = J + 12
	a6 = J + 20
	goto aZ
a1:
	aw = cR
	cU = a8
	goto a4
a2:
	cS = a5
	goto a3
a5:
	ba = aw >> 1
	goto a8
a6:
	g2 = m.G1
	if g2 == 2 {
		goto bK
	}
	a9 = aw
bL:
	g9 = m.G1
	ha = m.G1
	if ha == 2 {
		goto bM
	}
	cV = 0
bN:
	if base.B2i32(g9 == 0)|base.B2i32(cV == 0) != 0 {
		goto bO
	}
	cX = a9
bP:
	hj = m.G1
	if hj == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hu = m.G1
	if hu == 1 {
		ae = aw
		af = ad
		ag = k
		ah = C
		ai = J
		aj = a7
		ak = U
		al = a5
		am = ac
		an = a6
		ao = a8
		ap = 2
		goto b
	}
	c0 = cZ
	goto a7
bK:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	a9 = g8
	goto bL
bR:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = cW
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + cY
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = a9
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + cY
	cZ = 0
	goto h
bM:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cV = hg
	goto bN
bO:
	cW = 0
	m.StepsLeft = b - 1
	hh = Fn5895(m, a9, cW)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bR
	}
	cX = hh
	goto bP
bQ:
	cZ = cX
	goto h
a9:
	bX = ad + U
	*(*int32)(unsafe.Add(a, uint32(bX))) = ba
	c1 = ad + 4
	bY = a7 - 1
	if bY != 0 {
		cR = ba
		ad = c1
		a7 = bY
		a8 = bX
		goto a0
	}
	c2 = c1
	c3 = bY
	c4 = bX
	goto ba
bc:
	c8 = 12
	c9 = k + c8
	hx = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(hx)))
	db = *(*int32)(unsafe.Add(a, uint32(da+c8)))
	dc = db & 3
	be = db
	ax = da
	bf = base.B2i32(dc == 0)
	ay = dc
	az = c9
	goto bd
be:
	if bf != 0 {
		bh = be
		bi = ax
		bZ = bf
		goto bk
	}
	bg = 4 - ay
	goto bf
bg:
	m.StepsLeft = b - 1
	hA = Fn7534(m, ax, 17963447, bg)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		ae = be
		af = ax
		ag = bg
		ah = C
		ai = ay
		aj = az
		ak = U
		al = bb
		am = ac
		an = bc
		ao = bd
		ap = 3
		goto b
	}
	goto bh
bi:
	hD = *(*int32)(unsafe.Add(a, uint32(az)))
	dd = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(dd+12)))
	de = hE
	df = dd
	goto bj
bl:
	m.StepsLeft = b - 1
	hG = Fn7534(m, bi, U, ac)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		ae = bh
		af = bi
		ag = bZ
		ah = C
		ai = ay
		aj = az
		ak = U
		al = bb
		am = ac
		an = bc
		ao = bd
		ap = 4
		goto b
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(aV+20))) = C
	*(*int32)(unsafe.Add(a, uint32(aV+28))) = bh
	m.G0 = bQ + 16
	goto e
bp:
	dq = 0
	hK = m.G1
	if hK == 2 {
		goto bS
	}
	b0 = 4
	ds = dq
bT:
	hR = m.G1
	if hR == 2 {
		goto bU
	}
	dt = dq
bV:
	hY = m.G1
	if hY == 0 {
		goto bW
	}
	b1 = b0
	b2 = ds
bX:
	h1 = m.G1
	du = 0
	if base.B2i32(h1 == du)|base.B2i32(dt == du) != 0 {
		goto bY
	}
bZ:
	h3 = m.G1
	if h3 == 0 {
		goto b0
	}
b1:
	id = m.G1
	if id == 1 {
		ae = dg
		af = dh
		ag = di
		ah = C
		ai = dj
		aj = dk
		ak = dl
		al = dm
		am = dn
		an = do
		ao = dp
		ap = 5
		goto b
	}
	goto bq
bS:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(dr)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	b0 = hP
	ds = hQ
	goto bT
b2:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = b1
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = b2
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	goto b1
bU:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dt = hX
	goto bV
bW:
	hZ = m.G0
	bj = hZ - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = b0
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = C
	h0 = *(*int32)(unsafe.Add(a, _consts[24]))
	b1 = h0
	b2 = bj
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3962(m, b1, 16957968, b2)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto b2
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ir = *(*int32)(unsafe.Add(a, uint32(B)))
	dw = *(*int32)(unsafe.Add(a, uint32(ir+4)))
	dx = dw + 12
	is = *(*int32)(unsafe.Add(a, uint32(dx)))
	aA = dw
	bk = is
	aq = dx
	goto K
L:
	iu = m.G1
	if iu == 2 {
		goto b3
	}
	bl = bk
b4:
	iB = m.G1
	iC = m.G1
	if iC == 2 {
		goto b5
	}
	dy = 0
b6:
	if base.B2i32(iB == 0)|base.B2i32(dy == 0) != 0 {
		goto b7
	}
	dA = bl
b8:
	iL = m.G1
	if iL == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iW = m.G1
	if iW == 1 {
		n = aA
		o = f
		p = bk
		q = B
		r = X
		s = aq
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 4
		goto a
	}
	l = dC
	goto M
b3:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	bl = iA
	goto b4
ca:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = dz
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	dB = 4
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + dB
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = bl
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + dB
	dC = 0
	goto i
b5:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	dy = iI
	goto b6
b7:
	dz = 0
	m.StepsLeft = b - 1
	iJ = Fn3032(m, dz, bl)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		goto ca
	}
	dA = iJ
	goto b8
b9:
	dC = dA
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	aB = c + 48
	goto O
P:
	dD = 0
	iZ = m.G1
	if iZ == 2 {
		goto cb
	}
	b3 = aA
	b4 = 3096
	bn = aB
	dE = dD
cc:
	i8 = m.G1
	if i8 == 2 {
		goto cd
	}
	dF = dD
ce:
	jf = m.G1
	if jf == 0 {
		goto cf
	}
	b5 = b4
	b6 = dE
cg:
	jh = m.G1
	dG = 0
	if base.B2i32(jh == dG)|base.B2i32(dF == dG) != 0 {
		goto ch
	}
	dH = bn
ci:
	jk = m.G1
	if jk == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ju = m.G1
	if ju == 1 {
		n = aA
		o = f
		p = aB
		q = B
		r = X
		s = aq
		t = l
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 5
		goto a
	}
	dJ = dI
	goto Q
cb:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 16
	i3 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	i5 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	b3 = i4
	b4 = i5
	bn = i6
	dE = i7
	goto cc
ck:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = b7
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = b6
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	dI = 0
	goto j
cd:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dF = je
	goto ce
cf:
	jg = m.G0
	aC = jg - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = b4
	b5 = aC + 8
	b6 = aC
	goto cg
ch:
	b7 = 0
	m.StepsLeft = b - 1
	ji = Fn7448(m, b3, 4135, b7, b5, b7)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto ck
	}
	dH = ji
	goto ci
cj:
	m.G0 = b6 + 16
	dI = dH
	goto j
R:
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	jw = *(*int32)(unsafe.Add(a, uint32(dK)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jx
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	b8 = dK
	bp = base.B2i32(dL == 0)
	P = dL
	goto S
T:
	if bp != 0 {
		cc = b8
		bv = aB
		d6 = bp
		bw = X
		bx = aq
		by = E
		bz = F
		bA = G
		bB = H
		goto aj
	}
	dM = 0
	dN = P
	aD = l + 12
	aE = c - -64
	aF = l + 20
	goto U
W:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if jA&32 != 0 {
		goto cl
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aF)))
	dR = jB
cm:
	dS = *(*int32)(unsafe.Add(a, uint32(dR+ar)))
	aH = dS
	br = base.B2i32(dS&1 == 0)
	bs = bq
	goto X
cl:
	dR = aD
	goto cm
Z:
	jE = m.G1
	if jE == 2 {
		goto cn
	}
	bt = aH
co:
	jL = m.G1
	jM = m.G1
	if jM == 2 {
		goto cp
	}
	dT = 0
cq:
	if base.B2i32(jL == 0)|base.B2i32(dT == 0) != 0 {
		goto cr
	}
	dV = bt
cs:
	jV = m.G1
	if jV == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j6 = m.G1
	if j6 == 1 {
		n = aH
		o = f
		p = br
		q = bs
		r = bq
		s = ar
		t = l
		u = aG
		v = P
		w = aD
		x = aE
		y = aF
		z = 6
		goto a
	}
	dY = dX
	goto aa
cn:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bt = jK
	goto co
cu:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dU
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	dW = 4
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + dW
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = bt
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + dW
	dX = 0
	goto k
cp:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	dT = jS
	goto cq
cr:
	dU = 0
	m.StepsLeft = b - 1
	jT = Fn5895(m, bt, dU)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto cu
	}
	dV = jT
	goto cs
ct:
	dX = dV
	goto k
ab:
	K = aI - bs
	if uint32(K) < 128 {
		aJ = K
		Q = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(K)
	dZ = int32(uint32(K) >> 8)
	if uint32(K) < 16384 {
		goto cv
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(dZ)
	d0 = int32(uint32(K) >> 16)
	if uint32(K) < 2097152 {
		goto cw
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+61)) = uint8(d0)
	d1 = int32(uint32(K) >> 24)
	if uint32(K) < 268435456 {
		goto cx
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(d1)
	aJ = 0
	Q = 4
c:
	b9 = 1
	j8 = (aJ<<(uint(b9)%32) | b9) << (uint(Q) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-Q+63))) = uint8(j8)
	j9 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	bu = Q + b9
	aK = aE + (Q ^ -1)
	aL = ka
	goto ac
cv:
	aJ = dZ
	Q = 1
	goto c
cw:
	aJ = d0
	Q = 2
	goto c
cx:
	aJ = d1
	Q = 3
	goto c
ad:
	m.StepsLeft = b - 1
	kc = Fn7534(m, aL, aK, bu)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		n = bu
		o = f
		p = aK
		q = aL
		r = aI
		s = ar
		t = l
		u = aG
		v = P
		w = aD
		x = aE
		y = aF
		z = 7
		goto a
	}
	ca = kc
	goto ae
af:
	d2 = ar + 4
	cb = aG - 1
	if cb != 0 {
		dO = ca
		dP = aK
		dQ = aL
		bq = aI
		ar = d2
		aG = cb
		goto V
	}
	d3 = d2
	d4 = cb
	goto ag
ah:
	kg = *(*int32)(unsafe.Add(a, uint32(A+12)))
	d5 = kg
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	d7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	ki = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ki
	bC = base.B2i32(f&-3 == 0)
	bD = d7
	goto al
am:
	if bC != 0 {
		ep = bC
		eq = f
		er = bD
		es = bw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	bE = c + 48
	goto an
ao:
	cd = 0
	kl = m.G1
	if kl == 2 {
		goto cy
	}
	bF = bE
	d8 = cd
	d9 = cd
cz:
	kt = m.G1
	if kt == 2 {
		goto cA
	}
	ea = cd
cB:
	kA = m.G1
	if kA == 0 {
		goto cC
	}
	bG = d8
	V = d9
cD:
	kB = m.G1
	if kB == 0 {
		goto cE
	}
	ch = bG
cF:
	kC = m.G1
	ed = 0
	if base.B2i32(kC == ed)|base.B2i32(ea == ed) != 0 {
		goto cG
	}
	bH = V
cH:
	kF = m.G1
	if kF == 0 {
		goto cI
	}
	ee = ch
cJ:
	ef = ee
	eg = bH
cK:
	kH = m.G1
	if kH == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kS = m.G1
	if kS == 1 {
		n = bE
		o = f
		p = bv
		q = bD
		r = bw
		s = bx
		t = l
		u = by
		v = P
		w = bz
		x = bA
		y = bB
		z = 8
		goto a
	}
	bI = ej
	goto ap
cy:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 12
	kp = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(ce)))
	kr = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	bF = kq
	d8 = ks
	d9 = kr
	goto cz
cM:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bF
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ch
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 12
	ej = 0
	goto l
cA:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	ea = kz
	goto cB
cC:
	eb = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = base.B2i32(eb == 0)
	V = eb
	goto cD
cE:
	if bG != 0 {
		cg = bG
		goto m
	}
	ec = V & 3
	if ec != 0 {
		cg = ec
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if cf&31 == 5 {
		ef = cf
		eg = V
		goto cK
	}
	cg = cf
m:
	ch = cg
	goto cF
cG:
	m.StepsLeft = b - 1
	kD = Fn6063(m, V, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		goto cM
	}
	bH = kD
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH
	kG = *(*int32)(unsafe.Add(a, uint32(bH)))
	ee = kG
	goto cJ
cL:
	eh = eg + 16
	if ef&8192 != 0 {
		goto cN
	}
	ei = eh
cO:
	ej = ei
	goto l
cN:
	kI = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = kI
	goto cO
aq:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ek = 12
	el = *(*int32)(unsafe.Add(a, uint32(kU+ek)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	em = A + ek
	kV = *(*int32)(unsafe.Add(a, uint32(em)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	aM = kW
	bJ = el
	aN = em
	goto ar
as:
	m.StepsLeft = b - 1
	kY = Fn7534(m, aM, bI, bJ)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		n = bI
		o = aM
		p = bv
		q = bJ
		r = aN
		s = bx
		t = l
		u = by
		v = P
		w = bz
		x = bA
		y = bB
		z = 9
		goto a
	}
	en = kY
	goto at
au:
	eo = *(*int32)(unsafe.Add(a, uint32(aN)))
	k1 = *(*int32)(unsafe.Add(a, uint32(eo)))
	et = eo
	eu = aM
	aO = k1
	ev = aN
	goto ay
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto ax
az:
	ew = aO + 16
	k4 = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if k5&32 != 0 {
		goto cP
	}
	ex = ew
cQ:
	R = ex
	cj = base.B2i32(47 < uint32(k4))
	goto aA
cP:
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = k6
	goto cQ
aB:
	ey = k7
	goto aC
aD:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(j == 10) != 0 {
		goto cR
	}
cS:
	la = m.G1
	if la == 0 {
		goto cT
	}
	goto aE
cR:
	m.StepsLeft = b - 1
	Fn3982(m, 16783378, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		n = R
		o = cj
		p = bv
		q = aO
		r = ev
		s = bx
		t = l
		u = by
		v = P
		w = bz
		x = bA
		y = bB
		z = 10
		goto a
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	lo = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(R))) = lt
	lc = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.G0 = c - -64
	m.StepsLeft = b
	return lc
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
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
	c1 = Fn5387(m, ai, 36)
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
	da = Fn5387(m, al, 36)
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
	Fn5413(m, e, I, z, 0, f)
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
	dp = Fn5387(m, an, 36)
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
	dv = Fn5383(m, e, w, v, 18, bB, bB)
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
	dz = Fn5386(m, e, w, v, 82, bD, ao)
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
	dE = Fn5383(m, e, w, v, 18, bI, bI)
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
	dJ = Fn5424(m, e, w, v, E, bL, bM, x, bM)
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
	dO = Fn5383(m, e, w, v, 18, bQ, bQ)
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
	dT = Fn5386(m, e, w, v, aq, bW, ar)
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
	dZ = Fn5383(m, e, w, v, 9, bZ, bZ)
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
	Fn5413(m, e, af, z, 0, f)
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
	d5 = Fn5383(m, e, w, v, 57, b1, b1)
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
	d9 = Fn5386(m, e, w, v, 59, b2, ax)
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
	Fn5413(m, e, af, z, 0, f)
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
	ei = Fn5424(m, e, w, v, ad, 3, b5, x, b5)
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
	em = Fn5386(m, e, w, v, 23, b6, A)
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
	es = Fn5383(m, e, w, v, 57, cc, cc)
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
	ey = Fn5383(m, e, w, v, 9, cl, cl)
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
func Fn5570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cK, cL, cM, cN, cO, v, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, bE, bF, at, bG, y, z, bH, bI, bJ, bK, cZ, c0, c1, c2, c3 int32
	var c4, c5, i, c6, c7, R, G, bL, w, au, aW, A, bM, c8, aX, aY int32
	var c9, bN, aZ, X, a0, bO, bP, bQ, bR, bS, a1, a2, a3, da, av, db int32
	var bT, aw, a4, ax, ay, dc, az, a5, bU, dd, bV, S, bW, bX, bY, bZ int32
	var f, b0, h, c, j, d, e, t, g, b1, de, df, u, dg, dh, Y int32
	var di, b2, b3, dj, dk, b4, dl, dm, Z, dn, b5, do, dp, aA, dq, aB int32
	var dr, b6, ds, dt, aa, du, a6, a7, a8, dv, b7, C, H, b8, dw, dx int32
	var D, dy, b9, dz, dA, dB, dC, ca, dD, dE, aC, dF, cb, dG, dH, ab int32
	var dI, a9, ba, bb, dJ, cc, aD, ac, ad, dK, cd, dL, dM, aE, dN, ce int32
	var dO, dP, ae, dQ, bc, bd, be, dR, cf, cg, aF, aG, dS, aH, dT, ch int32
	var dU, dV, af, dW, bf, bg, bh, dX, ci, ag, ah, aI, dY, dZ, d0, bi int32
	var bj, cj, d1, d2, ai, aj, d3, ck, d4, d5, d6, d7, aJ, B, cl, d8 int32
	var cm, aK, d9, ea, eb, ak, ec, bk, E, ed, bl, cn, al, ee, aL, co int32
	var ef, cp, eg, cq, bm, eh, aM, cr, cs, ei, ej, bn, am, an, aN, ek int32
	var ct, el, em, ao, en, bo, cu, bp, eo, cv, aO, aP, aQ, aR, ep, cw int32
	var cx, cy, eq, cz, cA, cB, aS, F, ap, T, U, V, er, aT, es, cC int32
	var et, eu, aq, ev, cD, bq, cE, br, ew, ex, ey, aU, aV, bs, ar, bt int32
	var ez, cF, eA, eB, as, eC, bu, bv, eD, cG, cH, cI, cJ, I, J, K int32
	var L, N, O, P, Q, eE, bw, bx, by, bz, bA, bB, bC, bD, eF, eG int32
	var k, l, n, o, p, q, r, s, eH, eI, eJ, eK, eL, eM, x, eN int32
	var eO, eP int32
	_ = dc
	W = 0
	cK = m.G1
	if cK == 2 {
		goto h
	}
	bE = l0
	bF = l1
	at = l2
	bG = l3
	y = l4
	z = l5
	bH = W
	bI = W
	bJ = W
	bK = W
i:
	cZ = m.G1
	if cZ == 2 {
		goto j
	}
	i = W
k:
	c6 = m.G1
	if c6 == 0 {
		goto l
	}
	bY = bH
	bZ = bI
	f = bJ
	b0 = bK
m:
	h = bE
	c = bF
	j = at
	d = bG
	e = z
	t = bY
	g = bZ
	b1 = b0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto o
	}
	u = b1
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	Y = u
r:
	di = m.G1
	b2 = 0
	if base.B2i32(di == b2)|base.B2i32(i == b2) != 0 {
		goto s
	}
t:
	dk = m.G1
	if dk == 0 {
		bw = h
		bx = c
		by = j
		bz = d
		bA = e
		bB = t
		bC = g
		bD = Y
		goto g
	}
	b4 = Y
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	Z = b4
w:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	dp = m.G1
	if dp == 0 {
		bw = h
		bx = c
		by = j
		bz = d
		bA = e
		bB = t
		bC = g
		bD = Z
		goto g
	}
	aA = Z
z:
	dq = m.G1
	if dq == 0 {
		goto A
	}
	aB = j
B:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	aa = t
D:
	du = m.G1
	if du == 0 {
		goto E
	}
	C = aB
	H = aa
	b8 = aA
F:
	dw = m.G1
	if dw == 0 {
		goto G
	}
	D = b8
H:
	dy = m.G1
	if D != 0 {
		goto I
	}
	b9 = 1
J:
	if b9 != 0 {
		goto K
	}
L:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	aC = C
P:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
	ab = H
R:
	dI = m.G1
	if dI == 0 {
		goto S
	}
	aD = aC
	ac = ab
	ad = D
T:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	aE = aD
X:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
	ae = ac
Z:
	dQ = m.G1
	if dQ == 0 {
		goto aa
	}
	cg = aE
	aF = ae
	aG = ad
ab:
	dS = m.G1
	if dS == 0 {
		goto ac
	}
	aH = cg
ad:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 8) != 0 {
		goto ae
	}
	af = aF
af:
	dW = m.G1
	if dW == 0 {
		goto ag
	}
	ag = aH
	ah = af
	aI = aG
ah:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 9) != 0 {
		goto ai
	}
aj:
	d0 = m.G1
	if d0 == 0 {
		I = h
		J = c
		K = ag
		L = d
		N = e
		O = ah
		P = g
		Q = aI
		goto b
	}
	bi = ag
	bj = ah
	cj = aI
ak:
	d1 = m.G1
	if d1 == 0 {
		goto al
	}
	ai = bi
	aj = cj
am:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 10) != 0 {
		goto an
	}
ao:
	d5 = m.G1
	if d5 == 0 {
		goto ap
	}
	aJ = ai
	B = bj
	cl = aj
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	aK = cl
as:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 11) != 0 {
		goto at
	}
au:
	eb = m.G1
	if eb == 0 {
		goto av
	}
	bk = aJ
	E = aK
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	am = bk
	an = d
	aN = e
ay:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 12) != 0 {
		goto az
	}
	ao = B
aA:
	en = m.G1
	if en == 0 {
		goto aB
	}
	aO = am
	aP = an
	aQ = aN
	aR = ao
d:
	ep = m.G1
	if ep == 0 {
		goto aC
	}
	cA = aO
	cB = aQ
aD:
	aS = cA
	F = aP
	ap = cB
	T = aR
	U = g
	V = E
e:
	er = m.G1
	if er == 0 {
		goto aE
	}
	aT = aS
aF:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 13) != 0 {
		goto aG
	}
	aq = U
aH:
	ev = m.G1
	if ev == 0 {
		goto aI
	}
	aU = c
	aV = aT
	bs = ap
	ar = T
	bt = aq
aJ:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(i == 14) != 0 {
		goto aK
	}
	as = bt
aL:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	cH = h
	cI = aV
	cJ = ar
aN:
	I = cH
	J = aU
	K = cI
	L = F
	N = bs
	O = cJ
	P = as
	Q = V
b:
	eE = m.G1
	if eE == 0 {
		goto aO
	}
	bw = I
	bx = J
	by = K
	bz = L
	bA = N
	bB = O
	bC = P
	bD = Q
g:
	eF = m.G1
	if eF == 0 {
		goto aP
	}
	m.StepsLeft = b
	return
h:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 40
	cO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bE = cP
	bF = cY
	at = cQ
	bG = cR
	y = cS
	z = cT
	bH = cU
	bI = cV
	bJ = cW
	bK = cX
	goto i
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = s
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 40
	m.StepsLeft = b
	return
j:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	i = c5
	goto k
l:
	c7 = m.G0
	R = c7 - 144
	m.G0 = R
	G = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	bL = 8
	w = *(*int32)(unsafe.Add(a, uint32(at+bL)))
	au = *(*int32)(unsafe.Add(a, uint32(z+60)))
	aW = *(*int32)(unsafe.Add(a, uint32(au+bL)))
	A = *(*int32)(unsafe.Add(a, uint32(z+112)))
	bM = aW + A<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(c8) <= uint32(w) {
		goto aQ
	}
	bR = A - 8
	if uint32(A) < uint32(bR) {
		goto aR
	}
	bS = bR
aS:
	a1 = A
	a2 = bM - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) <= uint32(bS) {
		goto f
	}
	a3 = a1 - 1
	da = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(w) < uint32(da) {
		a1 = a3
		a2 = a2 - 4
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(z+112))) = a3
	S = a3 + G
c:
	*(*int32)(unsafe.Add(a, uint32(R)+136)) = S
	bW = at + 4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(R)+140)) = bX
	bY = S
	bZ = bX
	f = R
	b0 = bW
	goto m
f:
	av = R + 112
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	bT = *(*int32)(unsafe.Add(a, uint32(au+8)))
	aw = 0
	a4 = db - 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(uint32(a4-aw)>>1) + aw
	ay = *(*int32)(unsafe.Add(a, uint32(bT+ax<<2)))
	if w == ay {
		goto aV
	}
	dc = base.B2i32(uint32(ay) < uint32(w))
	if uint32(ay) < uint32(w) {
		goto aW
	}
	az = aw
aX:
	if uint32(ay) < uint32(w) {
		goto aY
	}
	a5 = ax - 1
aZ:
	if uint32(az) <= uint32(a5) {
		aw = az
		a4 = a5
		goto aU
	}
	bU = az - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + G
	dd = *(*int32)(unsafe.Add(a, uint32(bT+bU<<2)))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = w - dd
a0:
	bV = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(z+112))) = bV - G
	S = bV
	goto c
aQ:
	aX = A + 1
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(aX) < uint32(aY) {
		goto a1
	}
a2:
	S = A + G
	goto c
a3:
	bN = A + 9
	if uint32(bN) < uint32(aY) {
		goto a4
	}
	aZ = aY
a5:
	if uint32(aZ) <= uint32(aX) {
		goto f
	}
	X = A
	a0 = aW + A<<2 + 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(w) < uint32(bO) {
		goto a7
	}
	if bO == w {
		goto a8
	}
	bQ = X + 1
	if aZ-1 != bQ {
		X = bQ
		a0 = a0 + 4
		goto a6
	}
	goto f
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(aX<<2+aW)))
	if uint32(c9) <= uint32(w) {
		goto a3
	}
	goto a2
a4:
	aZ = bN
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(z+112))) = X
	S = X + G
	goto c
a8:
	bP = X + 1
	*(*int32)(unsafe.Add(a, uint32(z+112))) = bP
	S = bP + G
	goto c
aR:
	bS = 0
	goto aS
aV:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = G + ax
	goto a0
aW:
	az = ax + 1
	goto aX
aY:
	a5 = a4
	goto aZ
o:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	u = df - 4
	goto p
q:
	switch u {
	case 0:
	default:
		aJ = j
		B = t
		cl = u
		goto aq
	case 2:
		C = j
		H = t
		b8 = u
		goto F
	case 42:
		bi = j
		bj = t
		cj = u
		goto ak
	case 48, 104:
		aA = u
		goto z
	case 50:
		ag = j
		ah = t
		aI = u
		goto ah
	case 51, 65, 79, 89, 120, 122, 138, 140, 141:
		cg = j
		aF = t
		aG = u
		goto ab
	case 82:
		aD = j
		ac = t
		ad = u
		goto T
	case 111:
		b4 = u
		goto u
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Y = dh
	goto r
s:
	b3 = 0
	m.StepsLeft = b - 1
	Fn5595(m, h, c, Y, b3, y, e)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		k = c
		l = j
		n = d
		o = e
		p = t
		q = g
		r = Y
		s = b3
		goto a
	}
	goto t
v:
	dm = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Z = dm
	goto w
x:
	m.StepsLeft = b - 1
	Fn5595(m, h, c, Z, d, 0, e)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	do = m.G1
	if do == b5 {
		k = c
		l = j
		n = d
		o = e
		p = t
		q = g
		r = Z
		s = b5
		goto a
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	aB = f + 48
	goto B
C:
	b6 = 1
	m.StepsLeft = b - 1
	ds = Fn5386(m, h, t, g, 23, b6, aB)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b6 {
		k = c
		l = aB
		n = d
		o = e
		p = t
		q = g
		r = aA
		s = 2
		goto a
	}
	aa = ds
	goto D
E:
	a6 = c + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = aa
	a8 = y + 28
	dv = *(*int32)(unsafe.Add(a, uint32(a8)))
	b7 = dv + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = b7
	I = b7
	J = c
	K = a7
	L = d
	N = e
	O = a8
	P = a6
	Q = aA
	goto b
G:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	D = base.B2i32(dx&4 == 0)
	goto H
I:
	b9 = dy
	goto J
K:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 3) != 0 {
		goto a9
	}
ba:
	dB = m.G1
	if dB == 0 {
		aS = C
		F = d
		ap = e
		T = H
		U = g
		V = D
		goto e
	}
	goto L
a9:
	m.StepsLeft = b - 1
	Fn5413(m, h, C, c, 0, e)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = c
		l = C
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 3
		goto a
	}
	goto ba
M:
	ca = 1
	m.StepsLeft = b - 1
	Fn5413(m, h, C, c, ca, e)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == ca {
		k = c
		l = C
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 4
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = d
	aC = f - -64
	goto P
Q:
	cb = 1
	m.StepsLeft = b - 1
	dG = Fn5386(m, h, H, g, 23, cb, aC)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cb {
		k = c
		l = aC
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 5
		goto a
	}
	ab = dG
	goto R
S:
	a9 = c + 12
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = ab
	bb = d + 28
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	cc = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cc
	I = cc
	J = c
	K = ba
	L = d
	N = e
	O = bb
	P = a9
	Q = D
	goto b
U:
	cd = 1
	m.StepsLeft = b - 1
	Fn5413(m, h, aD, c, cd, e)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == cd {
		k = c
		l = aD
		n = d
		o = e
		p = ac
		q = g
		r = ad
		s = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = d
	aE = f + 80
	goto X
Y:
	ce = 1
	m.StepsLeft = b - 1
	dO = Fn5386(m, h, ac, g, 23, ce, aE)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == ce {
		k = c
		l = aE
		n = d
		o = e
		p = ac
		q = g
		r = ad
		s = 7
		goto a
	}
	ae = dO
	goto Z
aa:
	bc = c + 12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = bd
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = ae
	be = d + 28
	dR = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = dR + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = cf
	I = cf
	J = c
	K = bd
	L = d
	N = e
	O = be
	P = bc
	Q = ad
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = d
	aH = f + 96
	goto ad
ae:
	ch = 1
	m.StepsLeft = b - 1
	dU = Fn5386(m, h, aF, g, 23, ch, aH)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == ch {
		k = c
		l = aH
		n = d
		o = e
		p = aF
		q = g
		r = aG
		s = 8
		goto a
	}
	af = dU
	goto af
ag:
	bf = c + 12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = af
	bh = d + 28
	dX = *(*int32)(unsafe.Add(a, uint32(bh)))
	ci = dX + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci
	I = ci
	J = c
	K = bg
	L = d
	N = e
	O = bh
	P = bf
	Q = aG
	goto b
ai:
	m.StepsLeft = b - 1
	Fn5436(m, ag, y, d, h, ah, c, 0, e)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = c
		l = ag
		n = d
		o = e
		p = ah
		q = g
		r = aI
		s = 9
		goto a
	}
	goto aj
al:
	d2 = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	ai = d2
	aj = f + 136
	goto am
an:
	ck = 1
	m.StepsLeft = b - 1
	Fn5435(m, h, ai, aj, c, 0, e, ck)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == ck {
		k = c
		l = ai
		n = d
		o = e
		p = bj
		q = g
		r = aj
		s = 10
		goto a
	}
	goto ao
ap:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+136))
	aS = ai
	F = d
	ap = e
	T = d7
	U = d6
	V = aj
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = 0
	cm = f + 112
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = cm
	aK = cm
	goto as
at:
	m.StepsLeft = b - 1
	Fn5413(m, h, aJ, aK, 0, e)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = c
		l = aJ
		n = d
		o = e
		p = B
		q = g
		r = aK
		s = 11
		goto a
	}
	goto au
av:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+116))
	ec = base.B2i32(ak == 0)
	if ak == 0 {
		aS = ec
		F = d
		ap = e
		T = B
		U = g
		V = ak
		goto e
	}
	bk = ak
	E = ak
	goto aw
ax:
	bl = bk
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	al = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	ee = base.B2i32(cn&-2 == 2)
	if cn&-2 == 2 {
		goto bc
	}
	if al != 0 {
		bl = al
		goto bb
	}
	aO = al
	aP = d
	aQ = ee
	aR = B
	goto d
bc:
	if al != 0 {
		goto bd
	}
be:
	eg = *(*int32)(unsafe.Add(a, uint32(E)))
	if eg&-2 != 2 {
		goto bf
	}
	aM = E
bg:
	cr = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	cs = base.B2i32(cr != 7)
	if cr != 7 {
		aO = aM
		aP = d
		aQ = cs
		aR = B
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej&-3 != 0 {
		goto bh
	}
	bn = y
bi:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bn
	am = bn
	an = f + 32
	aN = cs
	goto ay
bd:
	aL = al
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	ef = base.B2i32(co&-2 == 2)
	if co&-2 == 2 {
		aO = aL
		aP = d
		aQ = ef
		aR = B
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if cp != 0 {
		aL = cp
		goto bj
	}
	goto be
bf:
	cq = E
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eh&-2 != 2 {
		cq = bm
		goto bk
	}
	aM = bm
	goto bg
bh:
	bn = d
	goto bi
az:
	ct = 1
	m.StepsLeft = b - 1
	el = Fn5386(m, h, B, g, 23, ct, an)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == ct {
		k = c
		l = am
		n = an
		o = aN
		p = B
		q = g
		r = E
		s = 12
		goto a
	}
	ao = el
	goto aA
aB:
	bo = c + 12
	cu = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = cu
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = ao
	bp = am + 28
	eo = *(*int32)(unsafe.Add(a, uint32(bp)))
	cv = eo + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cv
	I = cv
	J = c
	K = am
	L = an
	N = aN
	O = bp
	P = bo
	Q = E
	goto b
aC:
	cw = c + 12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = E
	cy = *(*int32)(unsafe.Add(a, uint32(f)+124))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy
	eq = *(*int32)(unsafe.Add(a, uint32(f)+116))
	cz = eq + 8
	*(*int32)(unsafe.Add(a, uint32(cz))) = cx
	cA = cz
	cB = cy
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	aT = f + 16
	goto aF
aG:
	cC = 1
	m.StepsLeft = b - 1
	et = Fn5386(m, h, T, U, 15, cC, aT)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == cC {
		k = c
		l = aT
		n = F
		o = ap
		p = T
		q = U
		r = V
		s = 13
		goto a
	}
	aq = et
	goto aH
aI:
	cD = aq + 8
	bq = c + 12
	cE = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	*(*int32)(unsafe.Add(a, uint32(bq))) = aq
	*(*int32)(unsafe.Add(a, uint32(cE+4))) = aq
	br = y + 28
	ew = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ew + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	ex = *(*int32)(unsafe.Add(a, uint32(f)+140))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+136))
	aU = ey
	aV = ex
	bs = cD
	ar = bq
	bt = br
	goto aJ
aK:
	cF = 1
	m.StepsLeft = b - 1
	eA = Fn5386(m, h, aU, aV, 23, cF, f)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == cF {
		k = aU
		l = aV
		n = F
		o = bs
		p = ar
		q = bt
		r = V
		s = 14
		goto a
	}
	as = eA
	goto aL
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = as
	bv = F + 28
	eD = *(*int32)(unsafe.Add(a, uint32(bv)))
	cG = eD + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cG
	cH = cG
	cI = bu
	cJ = bv
	goto aN
aO:
	m.G0 = f + 144
	m.StepsLeft = b
	return
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(by+20)))
	h = bw
	c = bx
	j = eG
	d = bz
	e = bA
	t = bB
	g = bC
	b1 = bD
	goto n
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ef, eg, eh, ei, ej, g, ek, el, em, en, eo, ep, eq, er, o int32
	var ck, j, B, cl, al, cm, am, es, et, eu, ev, ew, ex, ey, C, ez int32
	var eA, bh, c, an, ao, eB, D, eC, cn, co, eD, eE, eF, eG, eH, bi int32
	var eI, eJ, eK, aI, bj, cp, eL, eM, eN, eO, eP, eQ, eR, cq, eS, eT int32
	var cr, N, eU, cs, ct, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bk int32
	var e5, e6, e7, e8, e9, cu, cv, bl, fa, cw, fb, fc, fd, bm, bn, fe int32
	var cx, bo, bp, E, ff, cy, fg, fh, cz, cA, fi, O, ap, aJ, fj, bq int32
	var fk, fl, fm, fn, fo, aq, fp, fq, fr, fs, ft, br, bs, aK, cB, cC int32
	var fu, fv, fw, fx, fy, fz, fA, cD, fB, fC, bt, cE, fD, fE, fF, bu int32
	var bv, fG, cF, fH, fI, cG, fJ, fK, fL, fM, fN, fO, fP, ar, fQ, fR int32
	var fS, cH, fT, p, fU, cI, fV, cJ, fW, cK, aL, bw, fX, bx, fY, fZ int32
	var f0, f1, f2, cL, f3, f4, by, bz, f5, f6, f7, f8, f9, ga, gb, bA int32
	var gc, cM, gd, ge, bB, gf, gg, cN, gh, P, gi, cO, cP, gj, gk, gl int32
	var gm, gn, gp, cQ, gq, gr, gs, cR, gt, as, gu, aM, gv, cS, aN, at int32
	var cT, gw, gx, aO, gy, au, gz, gA, gB, gC, gD, Q, gE, gF, gG, gH int32
	var gI, gJ, av, bC, cU, h, aw, cV, gK, gL, gM, gN, gO, gP, gQ, F int32
	var gR, gS, cW, aP, aQ, gT, cX, cY, gU, bD, ax, cZ, bE, aR, aS, aT int32
	var gV, bF, aU, bG, bH, gW, c0, c1, gX, gY, c2, k, c3, bI, gZ, c4 int32
	var c5, g0, bJ, g1, g2, c6, c7, c8, c9, g3, bK, aV, G, q, g4, g5 int32
	var aW, g6, g7, da, g8, aX, g9, ha, ay, hb, hc, hd, he, hf, hg, bL int32
	var hh, hi, aY, hj, hk, hl, db, dc, hm, hn, bM, ho, hp, hq, R, S int32
	var T, U, V, hr, hs, ht, hu, hv, hw, W, hx, hy, hz, dd, hA, bN int32
	var hB, de, bO, df, dg, bP, r, dh, bQ, aZ, di, bR, dj, hC, hD, hE int32
	var hF, hG, hH, hI, s, hJ, hK, hL, hM, hN, hO, hP, bS, l, e, dk int32
	var dl, dm, dn, hQ, hR, hS, hT, hU, hV, hW, n, hX, hY, do, dp, hZ int32
	var dq, h0, dr, ds, d, H, a0, bT, bU, h1, h2, a1, a2, h3, dt, du int32
	var h4, h5, h6, h7, h8, a3, h9, ia, ib, ic, bV, bW, a4, dv, id, ie int32
	var ig, ih, ii, ij, ik, dw, il, im, az, bX, bY, in, dx, bZ, io, ip int32
	var dy, iq, ir, is, it, iu, iv, iw, a5, ix, iy, iz, dz, iA, dA, iB int32
	var dB, aA, X, iC, dC, iD, iE, dD, iF, b0, iG, iH, a6, iI, dE, iJ int32
	var iK, aB, iL, iM, dF, b1, t, iN, iO, iP, b2, iQ, dG, b3, iR, iS int32
	var iT, dH, dI, iU, iV, Y, a7, iW, dJ, iX, iY, iZ, i0, i1, a8, i2 int32
	var i3, i4, i5, b4, b5, a9, dK, i6, i7, i8, i9, ja, jb, jc, dL, jd int32
	var je, aC, b6, b7, jf, dM, b8, jg, jh, dN, ji, jj, jk, jl, jm, jn int32
	var jo, ba, jp, jq, jr, dO, js, b9, jt, dP, bb, ju, jv, jw, ca, jx int32
	var jy, jz, jA, jB, dQ, bc, jC, u, v, w, x, y, jD, jE, jF, jG int32
	var jH, jI, z, jJ, jK, jL, dR, jM, dS, jN, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, jO, jP, jQ, jR, jS, jT, i, jU, jV, jW int32
	var dT, jX, jY, aD, aE, jZ, cb, bd, dU, aF, dV, cc, dW, dX, dY, dZ int64
	var cd, be, d0, aG, d1, ce, d2, d3, d4, d5, cf, d6, j0, d7, d8, j1 int64
	var d9, cg, aH, ch, bf, j2, ai, bg, ea, ci, cj, I, J, eb, ec, j3 int64
	var ed, K, j4, L, ee, A, aj, ak int64
	_ = hc
	f = 0
	dT = 0
	ef = m.G1
	if ef == 2 {
		goto r
	}
	o = l0
	ck = l1
	j = l2
	B = l3
	cl = f
	al = f
	cm = f
	am = f
	aD = dT
	aE = dT
s:
	es = m.G1
	if es == 2 {
		goto t
	}
	C = f
u:
	ez = m.G1
	if ez == 0 {
		goto v
	}
	c = ck
	an = cl
	ao = cm
w:
	eB = m.G1
	if eB == 0 {
		goto x
	}
	D = an
y:
	eC = m.G1
	cn = 0
	if base.B2i32(eC == cn)|base.B2i32(C == cn) != 0 {
		goto z
	}
A:
	e9 = m.G1
	if e9 == 0 {
		goto B
	}
	bl = B
	ch = aD
	bf = aE
C:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(C == 1) != 0 {
		goto D
	}
	ai = ch
E:
	fc = m.G1
	if fc == 0 {
		goto F
	}
	bm = bl
	bn = D
	ci = ai
	cj = bf
f:
	fe = m.G1
	if fe == 0 {
		goto G
	}
	cx = ao
H:
	bo = bm
	bp = bn
	E = cx
	I = ci
	J = cj
g:
	ff = m.G1
	if ff == 0 {
		goto I
	}
	O = j
	ap = bo
	aJ = bp
J:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(C == 2) != 0 {
		goto K
	}
	p = aJ
L:
	fU = m.G1
	if fU == 0 {
		goto M
	}
	aL = al
	bw = am
N:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(C == 3) != 0 {
		goto O
	}
	as = bw
P:
	gu = m.G1
	if gu == 0 {
		goto Q
	}
	aM = aL
R:
	gv = m.G1
	if aM != 0 {
		goto S
	}
	cS = 1
T:
	if cS != 0 {
		goto U
	}
	bP = o
	r = c
	dh = O
	bQ = ap
	aZ = p
	di = aM
	bR = E
	dj = as
	eb = I
	ec = J
V:
	hC = m.G1
	if hC == 0 {
		goto W
	}
X:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(C == 5) != 0 {
		goto Y
	}
	dS = bQ
Z:
	jN = m.G1
	if jN == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 48
	ej = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	el = *(*int32)(unsafe.Add(a, uint32(g)+8))
	em = *(*int32)(unsafe.Add(a, uint32(g)+12))
	en = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	jX = *(*int64)(unsafe.Add(a, uint32(g)+24))
	jY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+40))
	eq = *(*int32)(unsafe.Add(a, uint32(g)+44))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = ek
	ck = er
	j = el
	B = em
	cl = en
	al = eo
	cm = ep
	am = eq
	aD = jY
	aE = jX
	goto s
b:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = ah
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = ag
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 48
	m.StepsLeft = b
	return 0
t:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	C = ey
	goto u
v:
	eA = m.G0
	bh = eA - 80
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+60)) = j
	c = bh
	an = B - 1
	ao = 0
	goto w
x:
	switch an {
	case 0:
		bm = B
		bn = an
		ci = aD
		cj = aE
		goto f
	case 1:
		bo = B
		bp = an
		E = ao
		I = aD
		J = aE
		goto g
	default:
	}
	D = c - -64
	goto y
z:
	co = 0
	eD = m.G1
	if eD == 2 {
		goto ab
	}
	aI = D
	bj = B
	cp = co
ac:
	eL = m.G1
	if eL == 2 {
		goto ad
	}
	cq = co
ae:
	eS = m.G1
	if eS == 0 {
		goto af
	}
	N = cp
ag:
	eU = m.G1
	cs = 0
	if base.B2i32(eU == cs)|base.B2i32(cq == cs) != 0 {
		goto ah
	}
ai:
	eW = m.G1
	if eW == 0 {
		goto aj
	}
h:
	e8 = m.G1
	if e8 == 1 {
		Z = o
		aa = c
		ab = j
		ac = B
		ad = D
		ae = al
		af = ao
		ag = am
		aj = aD
		ak = aE
		ah = 0
		goto b
	}
	goto A
ab:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bi)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	aI = eI
	bj = eJ
	cp = eK
	goto ac
ak:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aI
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = N
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto h
ad:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cq = eR
	goto ae
af:
	eT = m.G0
	cr = eT - 16
	m.G0 = cr
	N = cr
	goto ag
ah:
	ct = 1
	m.StepsLeft = b - 1
	Fn8197(m, N, bj, ct)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == ct {
		goto ak
	}
	goto ai
aj:
	eX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jZ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = jZ
	eY = base.I32_div_s(eX, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = base.I64_extend_i32_s(eY)
	m.G0 = N + 16
	goto h
B:
	cu = c + 16
	cb = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bd = 0
	dU = 1000000000
	aF = 32
	dV = int64(uint64(cb) >> (uint(aF) % 64))
	cc = 4294967295
	dW = cb & cc
	dX = dU * dW
	dY = int64(uint64(dX)>>(uint(aF)%64)) + dU*dV
	dZ = dW*bd + dY&cc
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = cb*bd + bd + bd*dV + int64(uint64(dY)>>(uint(aF)%64)) + int64(uint64(dZ)>>(uint(aF)%64))
	*(*int64)(unsafe.Add(a, uint32(cu))) = dX&cc | dZ<<(uint(aF)%64)
	cd = *(*int64)(unsafe.Add(a, uint32(c)+72))
	be = 0
	d0 = 1000
	aG = 32
	d1 = int64(uint64(cd) >> (uint(aG) % 64))
	ce = 4294967295
	d2 = cd & ce
	d3 = d0 * d2
	d4 = int64(uint64(d3)>>(uint(aG)%64)) + d0*d1
	d5 = d2*be + d4&ce
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd*be + be + be*d1 + int64(uint64(d4)>>(uint(aG)%64)) + int64(uint64(d5)>>(uint(aG)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = d3&ce | d5<<(uint(aG)%64)
	cf = -1
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	j0 = *(*int64)(unsafe.Add(a, uint32(c)))
	d7 = d6 + j0
	if uint64(d7) < uint64(d6) {
		goto al
	}
	d8 = d7
am:
	j1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j1 != 0 {
		goto an
	}
	d9 = d8
ao:
	cg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if cg != 0 {
		goto ap
	}
	aH = d9
aq:
	cv = base.B2i32(aH == 0)
	if aH == 0 {
		bm = cv
		bn = D
		ci = cg
		cj = aH
		goto f
	}
	bl = cv
	ch = cg
	bf = aH
	goto C
al:
	d8 = cf
	goto am
an:
	d9 = cf
	goto ao
ap:
	aH = cf
	goto aq
D:
	m.StepsLeft = b - 1
	j2 = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fb = m.G1
	if fb == cw {
		Z = o
		aa = c
		ab = j
		ac = bl
		ad = D
		ae = al
		af = ao
		ag = am
		aj = ch
		ak = bf
		ah = cw
		goto b
	}
	ai = j2
	goto E
F:
	bg = ai + bf
	fd = base.B2i32(uint64(bg) < uint64(ai))
	if uint64(bg) < uint64(ai) {
		goto ar
	}
	ea = bg
as:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ea
	bo = fd
	bp = D
	E = c + 48
	I = ai
	J = bg
	goto g
ar:
	ea = -1
	goto as
G:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	cx = c + 48
	goto H
I:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if cy&8192 != 0 {
		goto at
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j+20)))
	fh = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cz = fg
	cA = fh
au:
	fi = *(*int32)(unsafe.Add(a, _consts[118]))
	O = cA
	ap = cz
	aJ = fi
	goto J
at:
	cz = j + 12
	cA = int32(uint32(cy)>>15) & 127
	goto au
K:
	bq = 0
	fk = m.G1
	if fk == 2 {
		goto av
	}
	br = aJ
	bs = 4
	aK = 18069376
	cB = bq
	cC = bq
aw:
	fu = m.G1
	if fu == 2 {
		goto ax
	}
	cD = bq
ay:
	fB = m.G1
	if fB == 0 {
		goto az
	}
	bu = cB
	bv = cC
aA:
	fG = m.G1
	cF = 0
	if base.B2i32(fG == cF)|base.B2i32(cD == cF) != 0 {
		goto aB
	}
	cG = aK
aC:
	fJ = m.G1
	if fJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fT = m.G1
	if fT == 1 {
		Z = o
		aa = c
		ab = O
		ac = ap
		ad = aJ
		ae = al
		af = E
		ag = am
		aj = I
		ak = J
		ah = 2
		goto b
	}
	p = cH
	goto L
av:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 20
	fo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aq)))
	fq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	br = fp
	bs = fq
	aK = fr
	cB = ft
	cC = fs
	goto aw
aE:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = br
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bu
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	cH = 0
	goto i
ax:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cD = fA
	goto ay
az:
	fC = m.G0
	bt = fC - 16
	m.G0 = bt
	cE = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cE
	fD = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+12)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+328)))
	bu = fF
	bv = bt
	goto aA
aB:
	m.StepsLeft = b - 1
	fH = Fn4443(m, bu, br, bs, aK)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto aE
	}
	cG = fH
	goto aC
aD:
	m.G0 = bv + 16
	cH = cG
	goto i
M:
	cI = p + 20
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	cJ = fV & 1
	if cJ != 0 {
		goto aF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = fW
aG:
	aL = cK
	bw = cJ
	goto N
aF:
	cK = cI
	goto aG
O:
	bx = 0
	fY = m.G1
	if fY == 2 {
		goto aH
	}
	by = bx
	bz = bx
aI:
	f5 = m.G1
	if f5 == 2 {
		goto aJ
	}
	bA = bx
aK:
	gc = m.G1
	cM = 0
	if base.B2i32(gc == cM)|base.B2i32(bA == cM) != 0 {
		goto aL
	}
	bB = bz
aM:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(bA == 1) != 0 {
		goto aN
	}
	P = by
aO:
	gi = m.G1
	if gi == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G1
	if gt == 1 {
		Z = o
		aa = c
		ab = O
		ac = ap
		ad = p
		ae = aL
		af = E
		ag = bw
		aj = I
		ak = J
		ah = 3
		goto b
	}
	as = cR
	goto P
aH:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 8
	f2 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	by = f3
	bz = f4
	goto aI
k:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cP
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = by
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cR = 0
	goto j
aJ:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bA = gb
	goto aK
aL:
	m.StepsLeft = b - 1
	gd = Fn4561(m, 48)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		cO = bz
		cP = 0
		goto k
	}
	bB = gd
	goto aM
aN:
	m.StepsLeft = b - 1
	gg = Fn4561(m, 24)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gh = m.G1
	if gh == cN {
		cO = bB
		cP = cN
		goto k
	}
	P = gg
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bB
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 18076176
	*(*int64)(unsafe.Add(a, uint32(P))) = 770
	cR = P
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(aL))) = as
	aM = base.B2i32(O <= 0)
	goto R
S:
	cS = gv
	goto T
U:
	aN = O
	at = ap
	cT = aM
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto aR
	}
	aO = cT
aS:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 4) != 0 {
		goto aT
	}
	bN = aO
aU:
	hB = m.G1
	if hB == 0 {
		goto aV
	}
	df = aN
	dg = at
aW:
	bP = o
	r = c
	dh = df
	bQ = dg
	aZ = p
	di = bN
	bR = E
	dj = as
	eb = I
	ec = J
	goto V
aR:
	gx = *(*int32)(unsafe.Add(a, uint32(at)))
	aO = gx
	goto aS
aT:
	au = 0
	gz = m.G1
	if gz == 2 {
		goto aX
	}
	av = au
	bC = p
	cU = au
	h = aO
	aw = au
	cV = au
aY:
	gK = m.G1
	if gK == 2 {
		goto aZ
	}
	F = au
a0:
	gR = m.G1
	if gR == 0 {
		goto a1
	}
	aP = cU
	aQ = cV
a2:
	gT = m.G1
	if gT == 0 {
		goto a3
	}
	bF = av
	aU = bC
	bG = aP
	bH = aw
a4:
	gW = m.G1
	c0 = 0
	if base.B2i32(gW == c0)|base.B2i32(F == c0) != 0 {
		goto a5
	}
a6:
	gY = m.G1
	if gY == 0 {
		goto a7
	}
	c2 = bF
	k = aU
	c3 = bG
	bI = bH
a8:
	gZ = m.G1
	if gZ == 0 {
		goto a9
	}
	aV = c2
	G = c3
	q = bI
ba:
	g4 = m.G1
	if g4 == 0 {
		goto bb
	}
	aW = aV
bc:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(F == 1) != 0 {
		goto bd
	}
	aX = aW
be:
	g9 = m.G1
	if g9 == 0 {
		goto bf
	}
	ay = aX
bg:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(F == 2) != 0 {
		goto bh
	}
bi:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(F == 3) != 0 {
		goto bj
	}
bk:
	hg = m.G1
	if hg == 0 {
		goto bl
	}
	bL = ay
bm:
	hh = m.G1
	if hh == 0 {
		goto bn
	}
	aY = k
bo:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(F == 4) != 0 {
		goto bp
	}
bq:
	hl = m.G1
	if hl == 0 {
		goto br
	}
	db = bL
	dc = aY
bs:
	hm = m.G1
	if hm == 0 {
		goto bt
	}
	bM = dc
bu:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(F == 5) != 0 {
		goto bv
	}
bw:
	hq = m.G1
	if hq == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hA = m.G1
	if hA == 1 {
		Z = o
		aa = c
		ab = aN
		ac = at
		ad = p
		ae = aO
		af = E
		ag = as
		aj = I
		ak = J
		ah = 4
		goto b
	}
	bN = dd
	goto aU
aX:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 24
	gD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)))
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	av = gJ
	bC = gE
	cU = gF
	h = gI
	aw = gG
	cV = gH
	goto aY
c:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = V
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = aQ
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	dd = 0
	goto l
aZ:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	F = gQ
	goto a0
a1:
	gS = m.G0
	cW = gS - 16
	m.G0 = cW
	aP = base.B2i32(h == 0)
	aQ = cW
	goto a2
a3:
	if aP != 0 {
		aR = av
		aS = aP
		aT = aw
		goto d
	}
	cX = h & 3
	if cX != 0 {
		aR = av
		aS = cX
		aT = aw
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	gU = base.B2i32(cY&31 != 12)
	if cY&31 != 12 {
		aR = av
		aS = gU
		aT = aw
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ax = bD & -2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = base.B2i32(ax == 18069312)
	if ax == 18069312 {
		c2 = cZ
		k = bC
		c3 = ax
		bI = bD
		goto a8
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if bE != 0 {
		ax = bE
		goto by
	}
	aR = cZ
	aS = bE
	aT = bD
d:
	gV = *(*int32)(unsafe.Add(a, _consts[24]))
	bF = aR
	aU = gV
	bG = aS
	bH = aT
	goto a4
a5:
	c1 = 0
	m.StepsLeft = b - 1
	Fn3962(m, aU, 16797592, c1)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		R = bF
		S = aU
		T = bG
		U = bH
		V = c1
		goto c
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	c4 = 20
	c5 = h + c4
	if bI&1 == 0 {
		goto bz
	}
	bJ = c5
bA:
	g1 = *(*int32)(unsafe.Add(a, uint32(k+c4)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	c6 = *(*int32)(unsafe.Add(a, _consts[93]))
	if c6 != 0 {
		bK = c6
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c7
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c7+28)))
	if c9 == c8 {
		bK = c8
		goto m
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c9+12)))
	bK = g3
m:
	aV = base.B2i32(bK != g2)
	G = bJ
	q = g1
	goto ba
bz:
	g0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bJ = g0
	goto bA
bb:
	if aV != 0 {
		bL = aV
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = g5
	goto bc
bd:
	m.StepsLeft = b - 1
	g7 = Fn7433(m, aW, h, 0)
	a = m.M
	b = m.StepsLeft
	da = 1
	g8 = m.G1
	if g8 == da {
		R = aW
		S = k
		T = G
		U = q
		V = da
		goto c
	}
	aX = g7
	goto be
bf:
	if aX != 0 {
		db = aX
		dc = k
		goto bs
	}
	ha = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = ha
	goto bg
bh:
	m.StepsLeft = b - 1
	hc = Fn7436(m, ay, h, G)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		R = ay
		S = k
		T = G
		U = q
		V = 2
		goto c
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4436(m, k, h)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		R = ay
		S = k
		T = G
		U = q
		V = 3
		goto c
	}
	goto bk
bl:
	m.G0 = aQ + 16
	dd = k
	goto l
bn:
	hi = *(*int32)(unsafe.Add(a, _consts[119]))
	aY = hi
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3962(m, aY, 16820547, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		R = bL
		S = aY
		T = G
		U = q
		V = 4
		goto c
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	hn = *(*int32)(unsafe.Add(a, _consts[24]))
	bM = hn
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3962(m, bM, 16902208, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		R = db
		S = bM
		T = G
		U = q
		V = 5
		goto c
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	de = at + 4
	bO = aN - 1
	if bO != 0 {
		aN = bO
		at = de
		cT = bN
		goto aQ
	}
	df = bO
	dg = de
	goto aW
W:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = aZ
	goto X
Y:
	hE = m.G1
	if hE == 2 {
		goto bB
	}
	bS = aZ
	l = bP
	e = bR
	dk = f
	dl = f
	dm = f
	dn = f
	ed = 0
bC:
	hQ = m.G1
	if hQ == 2 {
		goto bD
	}
	n = f
bE:
	hX = m.G1
	if hX == 0 {
		goto bF
	}
	ds = bS
	d = dk
	H = dl
	a0 = dn
bG:
	bT = ds
	bU = dm
	K = ed
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = m.G1
	if h1 == 0 {
		goto bH
	}
	a1 = bT
	a2 = bU
bI:
	h3 = m.G1
	dt = 0
	if base.B2i32(h3 == dt)|base.B2i32(n == dt) != 0 {
		goto bJ
	}
	dA = a1
bK:
	iB = m.G1
	if iB == 0 {
		goto bL
	}
	aA = dA
	X = a2
bM:
	iC = m.G1
	if X != 0 {
		goto bN
	}
	dC = 1
bO:
	if dC != 0 {
		goto bP
	}
	b1 = aA
	t = X
bQ:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(n == 3) != 0 {
		goto bR
	}
	b2 = b1
bS:
	iQ = m.G1
	if iQ == 0 {
		goto bT
	}
	b3 = b2
bU:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(n == 4) != 0 {
		goto bV
	}
	L = K
bW:
	iT = m.G1
	if iT == 0 {
		goto bX
	}
	dI = b3
bY:
	iU = m.G1
	if iU == 0 {
		goto bZ
	}
	Y = dI
	a7 = l
b0:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(n == 5) != 0 {
		goto b1
	}
	b9 = a7
b2:
	jt = m.G1
	if jt == 0 {
		goto b3
	}
	bb = e
b4:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(n == 6) != 0 {
		goto b5
	}
	ca = b9
b6:
	jx = m.G1
	if jx == 0 {
		goto b7
	}
b8:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(n == 7) != 0 {
		goto b9
	}
	dQ = Y
ca:
	bc = dQ
e:
	jC = m.G1
	if jC == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jM = m.G1
	if jM == 1 {
		Z = bP
		aa = r
		ab = dh
		ac = bQ
		ad = aZ
		ae = di
		af = bR
		ag = dj
		aj = eb
		ak = ec
		ah = 5
		goto b
	}
	dS = dR
	goto Z
bB:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 36
	hI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(s)))
	hK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	j3 = *(*int64)(unsafe.Add(a, uint32(s)+28))
	hP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = hP
	l = hJ
	e = hK
	dk = hL
	dl = hM
	dm = hN
	dn = hO
	ed = j3
	goto bC
a:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = y
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = A
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 36
	dR = 0
	goto o
bD:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	n = hW
	goto bE
bF:
	hY = m.G0
	do = hY - 48
	m.G0 = do
	dp = bS + 20
	hZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if dq != 0 {
		goto cc
	}
	dr = 0
cd:
	ds = dp
	d = do
	H = dr
	a0 = hZ
	goto bG
cc:
	h0 = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	dr = h0
	goto cd
bH:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	h2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = h2
	a2 = d + 36
	goto bI
bJ:
	du = 0
	h4 = m.G1
	if h4 == 2 {
		goto ce
	}
	bV = a1
	bW = 3686
	a4 = a2
	dv = du
cf:
	id = m.G1
	if id == 2 {
		goto cg
	}
	dw = du
ch:
	il = m.G1
	if il == 0 {
		goto ci
	}
	bX = bW
	bY = dv
cj:
	in = m.G1
	dx = 0
	if base.B2i32(in == dx)|base.B2i32(dw == dx) != 0 {
		goto ck
	}
	dy = a4
cl:
	iq = m.G1
	if iq == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iA = m.G1
	if iA == 1 {
		u = a1
		v = l
		w = e
		x = a2
		A = K
		y = 0
		goto a
	}
	dA = dz
	goto bK
ce:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ia = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	bV = h9
	bW = ia
	a4 = ib
	dv = ic
	goto cf
cn:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = bZ
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bY
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	dz = 0
	goto p
cg:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	dw = ik
	goto ch
ci:
	im = m.G0
	az = im - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bW
	bX = az + 8
	bY = az
	goto cj
ck:
	bZ = 0
	m.StepsLeft = b - 1
	io = Fn7448(m, bV, 4135, bZ, bX, bZ)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		goto cn
	}
	dy = io
	goto cl
cm:
	m.G0 = bY + 16
	dz = dy
	goto p
bL:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aA = dB
	X = base.B2i32(dB == 0)
	goto bM
bN:
	dC = iC
	goto bO
bP:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(n == 1) != 0 {
		goto co
	}
	b0 = aA
cp:
	iG = m.G1
	if iG == 0 {
		goto cq
	}
	a6 = b0
cr:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(n == 2) != 0 {
		goto cs
	}
	aB = a6
ct:
	iL = m.G1
	if iL == 0 {
		goto cu
	}
	dF = X
cv:
	b1 = aB
	t = dF
	goto bQ
co:
	m.StepsLeft = b - 1
	iE = Fn6604(m, H, aA)
	a = m.M
	b = m.StepsLeft
	dD = 1
	iF = m.G1
	if iF == dD {
		u = aA
		v = l
		w = e
		x = X
		A = K
		y = dD
		goto a
	}
	b0 = iE
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b0
	iH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iH
	a6 = d + 16
	goto cr
cs:
	dE = 2
	m.StepsLeft = b - 1
	iJ = Fn3034(m, dE, a6)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		u = a6
		v = l
		w = e
		x = X
		A = K
		y = dE
		goto a
	}
	aB = iJ
	goto ct
cu:
	iM = base.B2i32(aB != 2)
	if aB != 2 {
		bc = aB
		goto e
	}
	dF = iM
	goto cv
bR:
	m.StepsLeft = b - 1
	iO = Fn6605(m, l, H, e)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		u = b1
		v = l
		w = e
		x = t
		A = K
		y = 3
		goto a
	}
	b2 = iO
	goto bS
bT:
	if b2 == 0 {
		goto cw
	}
	dG = base.B2i32(e == 0)
	if e == 0 {
		bT = dG
		bU = t
		goto n
	}
	b3 = dG
	goto bU
cw:
	bc = 2
	goto e
bV:
	m.StepsLeft = b - 1
	j4 = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		u = b3
		v = l
		w = e
		x = t
		A = K
		y = 4
		goto a
	}
	L = j4
	goto bW
bX:
	ee = *(*int64)(unsafe.Add(a, uint32(e)))
	dH = base.B2i32(uint64(L) < uint64(ee))
	if uint64(L) < uint64(ee) {
		bT = dH
		bU = t
		K = L
		goto n
	}
	dI = dH
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	iV = *(*int32)(unsafe.Add(a, uint32(a0)))
	Y = d + 36
	a7 = iV
	goto b0
b1:
	dJ = 0
	iX = m.G1
	if iX == 2 {
		goto cx
	}
	b4 = a7
	b5 = 3686
	a9 = Y
	dK = dJ
cy:
	i6 = m.G1
	if i6 == 2 {
		goto cz
	}
	dL = dJ
cA:
	jd = m.G1
	if jd == 0 {
		goto cB
	}
	b6 = b5
	b7 = dK
cC:
	jf = m.G1
	dM = 0
	if base.B2i32(jf == dM)|base.B2i32(dL == dM) != 0 {
		goto cD
	}
	dN = a9
cE:
	ji = m.G1
	if ji == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	js = m.G1
	if js == 1 {
		u = Y
		v = a7
		w = e
		x = t
		A = L
		y = 5
		goto a
	}
	b9 = dO
	goto b2
cx:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 16
	i1 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	b4 = i2
	b5 = i3
	a9 = i4
	dK = i5
	goto cy
cG:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = b8
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b7
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	dO = 0
	goto q
cz:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	dL = jc
	goto cA
cB:
	je = m.G0
	aC = je - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = b5
	b6 = aC + 8
	b7 = aC
	goto cC
cD:
	b8 = 0
	m.StepsLeft = b - 1
	jg = Fn7448(m, b4, 4135, b8, b6, b8)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		goto cG
	}
	dN = jg
	goto cE
cF:
	m.G0 = b7 + 16
	dO = dN
	goto q
b3:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dP != 0 {
		bb = dP
		goto b4
	}
	bc = 2
	goto e
b5:
	m.StepsLeft = b - 1
	jv = Fn6604(m, H, bb)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		u = Y
		v = b9
		w = bb
		x = t
		A = L
		y = 6
		goto a
	}
	ca = jv
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca
	jy = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = jy
	goto b8
b9:
	m.StepsLeft = b - 1
	jA = Fn3034(m, 2, d)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		u = Y
		v = ca
		w = bb
		x = t
		A = L
		y = 7
		goto a
	}
	dQ = jA
	goto ca
cb:
	m.G0 = d + 48
	dR = bc
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = r - -64
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = r + 60
	m.G0 = r + 80
	m.StepsLeft = b
	return dS
}
func Fn7622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, eO, eP, eQ, eR, eS, g, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, am, f, e, j, aK, d, aL, cH int32
	var aM, aN, ac, W, aO, K, J, E, F, fa, fb, fc, fd, fe, ff, fg int32
	var k, fh, fi, an, cI, fj, cJ, fk, fl, cK, fm, b, fn, ao, fo, fp int32
	var fq, fr, fs, ap, ft, fu, fv, fw, fx, G, cL, cM, bT, bU, fy, fz int32
	var fA, fB, fC, fD, fE, aP, fF, cN, aQ, aR, fG, cO, fH, cP, fI, fJ int32
	var U, fK, aS, bV, aT, aU, fL, cQ, cR, aV, aW, fM, cS, fN, fO, cT int32
	var fP, cU, bW, fQ, fR, cV, fS, cW, cX, bX, bY, fT, fU, fV, fW, cY int32
	var X, fX, cZ, bZ, b0, b1, b2, b3, fY, fZ, f0, f1, f2, f3, aq, f4 int32
	var f5, f6, c0, f7, f8, b4, f9, c1, ga, c2, Y, H, ar, ad, h, gb int32
	var aX, aY, gc, c3, c4, aZ, a0, gd, c5, ge, gf, gg, c6, a1, gh, c7 int32
	var c8, gi, gj, b5, c9, gk, da, db, dc, L, dd, a2, gl, de, gm, b6 int32
	var df, gn, gp, gq, gr, gs, ae, Z, a3, gt, a4, a5, b7, a6, I, gu int32
	var dg, dh, a7, a8, gv, di, gw, gx, gy, dj, a9, gz, dk, dl, gA, gB int32
	var b8, gC, gD, dm, dn, aa, V, gE, ba, gF, do, b9, ca, dp, gG, cb int32
	var dq, gH, gI, cc, bb, dr, cd, ce, bc, as, gJ, bd, gK, gL, gM, gN int32
	var gO, be, gP, gQ, gR, gS, ab, ds, dt, du, gT, gU, gV, gW, gX, gY int32
	var gZ, bf, g0, g1, dv, g2, cf, O, g3, dw, bg, g4, dx, cg, g5, dy int32
	var g6, g7, bh, g8, g9, dz, ha, ch, hb, dA, dB, hc, hd, he, ci, cj int32
	var ck, hf, hg, hh, hi, hj, hk, bi, hl, hm, hn, dC, ho, bj, hp, bk int32
	var hq, dD, dE, dF, hr, cl, dG, dH, hs, ht, dI, bl, dJ, hu, dK, at int32
	var dL, bm, dM, dN, hv, dO, hw, dP, hx, au, cm, av, aw, ax, ay, hy int32
	var dQ, dR, bn, bo, hz, dS, hA, hB, hC, dT, bp, hD, dU, dV, hE, hF int32
	var cn, dW, hG, dX, dY, dZ, bq, hH, br, bs, hI, hJ, hK, co, hL, cp int32
	var bt, cq, bu, bv, bw, bx, by, hM, cr, hN, d0, d1, af, bz, l, ag int32
	var P, Q, R, S, T, hO, d2, cs, hP, d3, az, aA, aB, hQ, hR, d4 int32
	var aC, aD, N, hS, d5, d6, hT, d7, d8, d9, bA, aE, bB, hU, ea, hV int32
	var hW, hX, eb, ah, hY, ec, ed, hZ, h0, ct, aF, h1, h2, h3, cu, h4 int32
	var bC, bD, cv, h5, ee, ef, bE, bF, h6, eg, h7, h8, h9, eh, bG, ia int32
	var ei, ej, ek, ib, ic, cw, id, ie, ig, el, bH, bI, bJ, ih, ii, ij int32
	var cx, ik, il, cy, aG, cz, em, im, en, ai, aH, aI, aj, in, bK, cA int32
	var bL, cB, eo, bM, bN, ep, io, ip, bO, cC, eq, er, aJ, bP, ak, cD int32
	var cE, iq, ir, is, es, et, bQ, eu, ev, it, iu, iv, ew, bR, iw, ex int32
	var ey, ix, iy, cF, al, iz, ez, bS, iA, iB, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, iC, iD, cG, iE, iF, iG, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, iH, iI, iJ int32
	var iK, iL, iM, i, iN, iO, iP int32
	var eN int64
	D = 0
	eO = m.G1
	if eO == 2 {
		goto A
	}
	am = l0
	f = l1
	e = l2
	j = l3
	aK = l4
	d = l5
	aL = D
	cH = D
	aM = D
	aN = D
	ac = D
	W = D
	aO = D
	K = D
	J = D
	E = D
	F = D
B:
	fa = m.G1
	if fa == 2 {
		goto C
	}
	k = D
D:
	fh = m.G1
	fi = m.G1
	if fi != 0 {
		goto E
	}
	an = f | d
F:
	if an != 0 {
		goto G
	}
	cI = 1
H:
	if cI != 0 {
		goto I
	}
	b = am
J:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
L:
	f8 = m.G1
	if f8 == 0 {
		goto M
	}
	Y = aL
	H = an
	ar = aM
	ad = aN
	h = aO
N:
	gb = m.G1
	if gb == 0 {
		goto O
	}
	aX = ar
	aY = ac
P:
	gc = m.G1
	if gc == 0 {
		goto Q
	}
	aZ = Y
	a0 = aX
R:
	gd = m.G1
	if a0 != 0 {
		goto S
	}
	c5 = 1
T:
	if c5 != 0 {
		goto U
	}
	a1 = aZ
V:
	gh = m.G1
	if gh == 0 {
		goto W
	}
	da = a1
	db = a0
	dc = aY
X:
	L = da
	dd = db
	a2 = dc
Y:
	gl = m.G1
	if gl == 0 {
		goto Z
	}
	a4 = L
	a5 = dd
	b7 = ad
	a6 = a2
	I = W
aa:
	gu = m.G1
	if gu == 0 {
		goto ab
	}
	a7 = a4
	a8 = b7
ac:
	gv = m.G1
	if a8 != 0 {
		goto ad
	}
	di = 1
ae:
	if di != 0 {
		goto af
	}
	a9 = a7
ag:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	dm = a9
	dn = a8
ai:
	aa = dm
	V = dn
aj:
	gE = m.G1
	if gE != 0 {
		goto ak
	}
	ba = aa & 8192
al:
	gF = m.G1
	if gF == 0 {
		goto am
	}
	cd = aa
	ce = ba
	bc = a6
	as = K
an:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(k == 4) != 0 {
		goto ao
	}
	bj = V
ap:
	hp = m.G1
	if hp == 0 {
		goto aq
	}
	at = cd
	dL = ce
	bm = bj
	dM = bc
	dN = as
ar:
	hv = m.G1
	if hv == 0 {
		goto as
	}
	au = dL
	cm = dM
	av = dN
	aw = J
	ax = E
	ay = F
at:
	hy = m.G1
	if hy == 0 {
		goto au
	}
	bn = at
	bo = cm
av:
	hz = m.G1
	if bo != 0 {
		goto aw
	}
	dS = 1
ax:
	if dS != 0 {
		goto ay
	}
	bp = bn
az:
	hD = m.G1
	if hD == 0 {
		goto aA
	}
	dX = bp
	dY = bo
aB:
	dZ = dX
	bq = dY
aC:
	hH = m.G1
	if hH == 0 {
		goto aD
	}
	br = dZ
	bs = bm
aE:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(k == 6) != 0 {
		goto aF
	}
	co = br
aG:
	hL = m.G1
	if hL == 0 {
		goto aH
	}
aI:
	cp = co
	bt = au
	cq = bs
	bu = bq
	bv = av
	bw = aw
	bx = ax
	by = ay
m:
	hM = m.G1
	if hM == 0 {
		goto aJ
	}
	d0 = cp
	d1 = cq
aK:
	af = d0
	bz = bt
	l = d1
	ag = bu
	P = I
	Q = bv
	R = bw
	S = bx
	T = by
d:
	hO = m.G1
	if hO == 0 {
		goto aL
	}
	az = af
	aA = H
	aB = bz
aM:
	hQ = m.G1
	if hQ == 0 {
		goto aN
	}
	aC = aA
	aD = aB
	N = ag
aO:
	hS = m.G1
	if hS == 0 {
		goto aP
	}
	bA = az
	aE = aC
	bB = aD
aQ:
	hU = m.G1
	if bB != 0 {
		goto aR
	}
	ea = 1
aS:
	if ea != 0 {
		goto aT
	}
	ah = bA
aU:
	hY = m.G1
	if hY == 0 {
		goto aV
	}
	aF = bB
aW:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(k == 8) != 0 {
		goto aX
	}
	cu = aE
aY:
	h4 = m.G1
	if h4 == 0 {
		cy = ah
		aG = cu
		cz = aF
		goto n
	}
	bC = ah
	bD = cu
	cv = aF
aZ:
	h5 = m.G1
	if h5 == 0 {
		goto a0
	}
	bE = bD
	bF = cv
a1:
	h6 = m.G1
	if bF != 0 {
		goto a2
	}
	eg = 1
a3:
	if eg != 0 {
		goto a4
	}
	bG = bE
a5:
	ia = m.G1
	if ia == 0 {
		goto a6
	}
	bH = bC
	bI = bG
	bJ = bF
a7:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(k == 10) != 0 {
		goto a8
	}
	cx = bI
a9:
	ik = m.G1
	if ik == 0 {
		goto ba
	}
bb:
	cy = bH
	aG = cx
	cz = bJ
n:
	if aG != 3145728 {
		goto bc
	}
	em = 0
bd:
	im = m.G1
	if im != 0 {
		goto be
	}
	en = em
bf:
	ai = en
	aH = aG
	aI = cz
	aj = N
e:
	in = m.G1
	if in == 0 {
		goto bg
	}
	aJ = f
	bP = e
	ak = d
	cD = aH
	cE = aj
bh:
	iq = m.G1
	ir = m.G1
	if ir != 0 {
		goto bi
	}
	if aJ == 0 {
		goto bj
	}
	es = 127
	et = int32(uint32(bP)>>22) & es
	bQ = et
	eu = base.B2i32(et != es)
bk:
	if eu != 0 {
		goto bl
	}
	ev = 1
bm:
	if ev != 0 {
		goto bn
	}
	bR = bQ
bo:
	iw = m.G1
	if iw == 0 {
		goto bp
	}
	ez = bR
bq:
	bS = ez
f:
	iA = m.G1
	if iA == 0 {
		goto br
	}
	eA = aJ
	eB = bS
	eC = ak
	eD = ai
	eE = cD
	eF = aI
	eG = l
	eH = cE
	eI = P
	eJ = Q
	eK = R
	eL = S
	eM = T
bs:
	iC = m.G1
	if iC == 0 {
		goto bt
	}
	cG = b
bu:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(k == 12) != 0 {
		goto bv
	}
bw:
	iG = m.G1
	if iG == 0 {
		goto bx
	}
	m.StepsLeft = c
	return
A:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 68
	eS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = eT
	f = e9
	e = eU
	j = eV
	aK = eW
	d = eX
	aL = eY
	cH = e0
	aM = eZ
	aN = e1
	ac = e2
	W = e3
	aO = e4
	K = e5
	J = e6
	E = e7
	F = e8
	goto B
a:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = C
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aK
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
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 68
	m.StepsLeft = c
	return
C:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	k = fg
	goto D
E:
	an = cH
	goto F
G:
	cI = fh
	goto H
I:
	fj = m.G1
	cJ = 0
	if base.B2i32(fj == cJ)|base.B2i32(k == cJ) != 0 {
		goto by
	}
	cK = am
bz:
	fm = m.G1
	if fm == 0 {
		goto bA
	}
	b = cK
	goto J
by:
	m.StepsLeft = c - 1
	fk = Fn7620(m, am, e)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		n = am
		o = f
		p = e
		q = d
		r = aL
		s = an
		t = aM
		u = aN
		v = ac
		w = W
		x = aO
		y = K
		z = J
		A = E
		B = F
		C = 0
		goto a
	}
	cK = fk
	goto bz
bA:
	m.StepsLeft = c
	return
K:
	ao = 0
	fo = m.G1
	if fo == 2 {
		goto bB
	}
	G = b
	cL = ao
	cM = ao
	bT = ao
	bU = ao
bC:
	fy = m.G1
	if fy == 2 {
		goto bD
	}
	aP = ao
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	aQ = cL
	aR = cM
bG:
	fG = m.G1
	if aR != 0 {
		goto bH
	}
	cO = 1
bI:
	if cO == 0 {
		X = aQ
		goto b
	}
	fH = m.G1
	cP = 0
	if base.B2i32(fH == cP)|base.B2i32(aP == cP) != 0 {
		goto bJ
	}
bK:
	fJ = m.G1
	if fJ == 0 {
		goto bL
	}
	aS = aQ
	bV = aR
	aT = bT
	aU = bU
bM:
	fL = m.G1
	if fL == 0 {
		goto bN
	}
	aV = aS
	aW = bV
bO:
	fM = m.G1
	if aW != 0 {
		goto bP
	}
	cS = 1
bQ:
	if cS != 0 {
		goto bR
	}
	bW = aV
bS:
	fQ = m.G1
	if fQ == 0 {
		goto bT
	}
	cW = bW
	cX = aW
bU:
	bX = cW
	bY = cX
bV:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aP == 2) != 0 {
		goto bW
	}
bX:
	fV = m.G1
	if fV == 0 {
		goto bY
	}
	cY = bX
bZ:
	X = cY
b:
	fX = m.G1
	cZ = 3145728
	if base.B2i32(fX == 0)&base.B2i32(X&cZ == cZ) != 0 {
		goto b0
	}
o:
	c0 = 1
	f7 = m.G1
	if f7 == c0 {
		n = b
		o = f
		p = e
		q = d
		r = aL
		s = an
		t = aM
		u = aN
		v = ac
		w = W
		x = aO
		y = K
		z = J
		A = E
		B = F
		C = c0
		goto a
	}
	goto L
bB:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	fu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = ft
	cL = fx
	cM = fu
	bT = fw
	bU = fv
	goto bC
g:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = b3
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = b1
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 20
	goto o
bD:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aP = fE
	goto bE
bF:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = cN
	aR = base.B2i32(cN&1074288640 == 0)
	goto bG
bH:
	cO = fG
	goto bI
bJ:
	m.StepsLeft = c - 1
	Fn7500(m, G)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		bZ = aQ
		b0 = aR
		b1 = bT
		b2 = bU
		b3 = 0
		goto g
	}
	goto bK
bL:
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
	fK = *(*int32)(unsafe.Add(a, uint32(G+12)))
	aS = U
	bV = 1
	aT = base.B2i32(uint32(U&532676608) < 12582912)
	aU = fK
	goto bM
bN:
	if aT != 0 {
		bX = aS
		bY = bV
		goto bV
	}
	cQ = 127
	cR = int32(uint32(aS)>>22) & cQ
	aV = cR
	aW = base.B2i32(cR != cQ)
	goto bO
bP:
	cS = fM
	goto bQ
bR:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aP == 1) != 0 {
		goto b1
	}
	cU = aV
b2:
	bW = cU
	goto bS
b1:
	m.StepsLeft = c - 1
	fO = Fn3537(m, G)
	a = m.M
	c = m.StepsLeft
	cT = 1
	fP = m.G1
	if fP == cT {
		bZ = aV
		b0 = aW
		b1 = aT
		b2 = aU
		b3 = cT
		goto g
	}
	cU = fO
	goto b2
bT:
	m.StepsLeft = c - 1
	fR = Fn3544(m, bW)
	a = m.M
	c = m.StepsLeft
	cV = fR + 12
	fS = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = cV
	cX = fS
	goto bU
bW:
	m.StepsLeft = c - 1
	Fn7490(m, G, aU, 0, bY)
	a = m.M
	c = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		bZ = bX
		b0 = bY
		b1 = aT
		b2 = aU
		b3 = 2
		goto g
	}
	goto bX
bY:
	fW = *(*int32)(unsafe.Add(a, uint32(G)))
	cY = fW
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(G))) = X & -3145729
	goto o
M:
	b4 = b + 16
	f9 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c1&8192 != 0 {
		goto b3
	}
	c2 = b4
b4:
	Y = c1
	H = b4
	ar = base.B2i32(d <= e)
	ad = c2
	h = f9
	goto N
b3:
	ga = *(*int32)(unsafe.Add(a, uint32(b4)))
	c2 = ga
	goto b4
O:
	if ar != 0 {
		af = Y
		bz = ar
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
		eA = f
		eB = e
		eC = d
		eD = Y
		eE = H
		eF = ar
		eG = ad
		eH = ac
		eI = W
		eJ = K
		eK = J
		eL = E
		eM = F
		goto bs
	}
	aX = base.B2i32(uint32(Y&532676608) < 12582912)
	aY = -17
	goto P
Q:
	if aX != 0 {
		L = Y
		dd = aX
		a2 = aY
		goto Y
	}
	c3 = 127
	c4 = int32(uint32(Y)>>22) & c3
	aZ = c4
	a0 = base.B2i32(c4 != c3)
	goto R
S:
	c5 = gd
	goto T
U:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(k == 2) != 0 {
		goto b5
	}
	c6 = aZ
b6:
	a1 = c6
	goto V
b5:
	m.StepsLeft = c - 1
	gf = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = b
		o = f
		p = e
		q = d
		r = aZ
		s = H
		t = a0
		u = ad
		v = aY
		w = W
		x = h
		y = K
		z = J
		A = E
		B = F
		C = 2
		goto a
	}
	c6 = gf
	goto b6
W:
	c7 = 0
	if a1 < c7 {
		b5 = c7
		goto p
	}
	c8 = a1 & 16777215
	gi = *(*int32)(unsafe.Add(a, _consts[30]))
	if gi <= c8 {
		b5 = 0
		goto p
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c8<<4)+uint32(_consts[31])))
	b5 = gj
p:
	c9 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	gk = *(*int32)(unsafe.Add(a, uint32(b)))
	da = gk
	db = c9
	dc = -16 - c9
	goto X
Z:
	if L&8192 == 0 {
		goto b7
	}
	if L&1073745920 != 0 {
		goto b8
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = L
	Z = gs
h:
	a3 = h + (d - e)
	gt = base.B2i32(a3 <= Z)
	if a3 <= Z {
		af = ae
		bz = gt
		l = ad
		ag = Z
		P = a3
		Q = K
		R = J
		S = E
		T = F
		goto d
	}
	a4 = ae
	a5 = base.B2i32(uint32(ae&532676608) < 12582912)
	b7 = 1
	a6 = Z
	I = a3
	goto aa
b7:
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
		goto b9
	}
	de = 1610612736
ca:
	b6 = de
cb:
	df = 66584576
	if b6&df != df {
		goto cc
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(gn+16))))
	gq = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = gq
	Z = a2 + gp
	goto h
c:
	gm = *(*int32)(unsafe.Add(a, uint32(b+8)))
	b6 = gm
	goto cb
b9:
	de = 1879048193
	goto ca
cc:
	ae = L
	Z = a2 + (int32(uint32(b6)>>17)&508 + 12)
	goto h
b8:
	gr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ae = L
	Z = gr
	goto h
ab:
	if a5 != 0 {
		aa = a4
		V = b7
		goto aj
	}
	dg = 127
	dh = int32(uint32(a4)>>22) & dg
	a7 = dh
	a8 = base.B2i32(dh != dg)
	goto ac
ad:
	di = gv
	goto ae
af:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(k == 3) != 0 {
		goto cd
	}
	dj = a7
ce:
	a9 = dj
	goto ag
cd:
	m.StepsLeft = c - 1
	gx = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		n = b
		o = f
		p = e
		q = d
		r = a7
		s = H
		t = a5
		u = a8
		v = a6
		w = I
		x = h
		y = K
		z = J
		A = E
		B = F
		C = 3
		goto a
	}
	dj = gx
	goto ce
ah:
	dk = 0
	if a9 < dk {
		b8 = dk
		goto q
	}
	dl = a9 & 16777215
	gA = *(*int32)(unsafe.Add(a, _consts[30]))
	if gA <= dl {
		b8 = 0
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(dl<<4)+uint32(_consts[31])))
	b8 = gB
q:
	gC = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = gD
	dn = gC
	goto ai
ak:
	ba = a5
	goto al
am:
	if ba != 0 {
		at = aa
		dL = ba
		bm = V
		dM = a6
		dN = K
		goto ar
	}
	do = 0
	b9 = b & 3
	ca = base.B2i32(b == do) | base.B2i32(b9 != do)
	if ca != 0 {
		goto i
	}
	if aa&31 != 26 {
		goto i
	}
	if aa&118810 == 53274 {
		goto i
	}
	if aa&131072 != 0 {
		goto cf
	}
	dp = 1610612736
cg:
	cb = dp
ch:
	dq = 66584576
	if cb&dq != dq {
		goto ci
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(gH+16))))
	cc = gI
cj:
	bb = V + I
	dr = base.B2i32(bb <= cc-16)
	if bb <= cc-16 {
		cp = bb
		bt = dr
		cq = V
		bu = ca
		bv = b9
		bw = J
		bx = E
		by = F
		goto m
	}
	cd = bb
	ce = dr
	bc = ca
	as = b9
	goto an
i:
	gG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cb = gG
	goto ch
cf:
	dp = 1879048193
	goto cg
ci:
	cc = int32(uint32(cb)>>17)&508 + 12
	goto cj
ao:
	bd = 0
	gK = m.G1
	if gK == 2 {
		goto ck
	}
	ab = I
	ds = bd
	dt = bd
	du = bd
cl:
	gT = m.G1
	if gT == 2 {
		goto cm
	}
	bf = bd
cn:
	g0 = m.G1
	if g0 == 0 {
		goto co
	}
	cf = ds
	O = dt
	eN = 0
cp:
	g3 = m.G1
	if g3 == 0 {
		goto cq
	}
	cg = du
cr:
	g5 = m.G1
	dy = 0
	if base.B2i32(g5 == dy)|base.B2i32(bf == dy) != 0 {
		goto cs
	}
ct:
	g7 = m.G1
	if g7 == 0 {
		goto cu
	}
	bh = cg
cv:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bf == 1) != 0 {
		goto cw
	}
	ch = ab
cx:
	hb = m.G1
	if hb == 0 {
		goto cy
	}
	dA = ch
	dB = bh
cz:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bf == 2) != 0 {
		goto cA
	}
cB:
	he = m.G1
	if he == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ho = m.G1
	if ho == 1 {
		n = b
		o = f
		p = e
		q = d
		r = cd
		s = H
		t = ce
		u = V
		v = bc
		w = I
		x = h
		y = as
		z = J
		A = E
		B = F
		C = 4
		goto a
	}
	bj = dC
	goto ap
ck:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(be)))
	gQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ab = gP
	ds = gS
	dt = gQ
	du = gR
	goto cl
j:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = ck
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ci
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cf
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	dC = 0
	goto r
cm:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bf = gZ
	goto cn
co:
	g1 = m.G0
	dv = g1 - 32
	m.G0 = dv
	g2 = *(*int32)(unsafe.Add(a, _consts[24]))
	cf = g2
	O = dv
	eN = base.I64_extend_i32_u(ab)
	goto cp
cq:
	dw = base.I32_wrap_i64(eN)
	bg = V + dw
	if uint32(dw) <= uint32(bg) {
		bh = bg
		goto cv
	}
	m.StepsLeft = c - 1
	g4 = Fn4419(m)
	a = m.M
	c = m.StepsLeft
	if g4 != 0 {
		dA = ab
		dB = bg
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(O+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = V
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(O))) = dx
	cg = bg
	goto cr
cs:
	m.StepsLeft = c - 1
	Fn4420(m, cf, 16890515, O)
	a = m.M
	c = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		ci = ab
		cj = cg
		ck = 0
		goto j
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = c - 1
	g9 = Fn4561(m, bh)
	a = m.M
	c = m.StepsLeft
	dz = 1
	ha = m.G1
	if ha == dz {
		ci = ab
		cj = bh
		ck = dz
		goto j
	}
	ch = g9
	goto cx
cy:
	m.G0 = O + 32
	dC = ch
	goto r
cA:
	m.StepsLeft = c - 1
	Fn4421(m)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		ci = dA
		cj = dB
		ck = 2
		goto j
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if bk&8192 != 0 {
		goto cD
	}
	dD = H
cE:
	dE = b + 12
	if bc != 0 {
		goto k
	}
	if bk&31 != 26 {
		goto k
	}
	if bk&127002 == 53274 {
		goto k
	}
	if bk&131072 != 0 {
		goto cF
	}
	dF = 1610612736
cG:
	cl = dF
cH:
	dG = *(*int32)(unsafe.Add(a, uint32(dE)))
	dH = 66584576
	if cl&dH != dH {
		goto cI
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs+16))))
	dI = ht
cJ:
	bl = dI - 16
	if bl == 0 {
		goto s
	}
	if bl == 0 {
		goto s
	}
	base.MemoryCopy(m, bj, dD, bl)
s:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = dG
	dJ = b + 16
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bj
	if b == 0 {
		goto t
	}
	if as != 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hu&-405505 | 8192
t:
	dK = b + 20
	*(*int32)(unsafe.Add(a, uint32(dK))) = I
	cp = bl
	bt = dJ
	cq = dK
	bu = dG
	bv = as
	bw = dE
	bx = E
	by = F
	goto m
cD:
	hq = *(*int32)(unsafe.Add(a, uint32(H)))
	dD = hq
	goto cE
k:
	hr = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cl = hr
	goto cH
cF:
	dF = 1879048193
	goto cG
cI:
	dI = int32(uint32(cl)>>17)&508 + 12
	goto cJ
as:
	dO = b + 20
	hw = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = b + 16
	hx = *(*int32)(unsafe.Add(a, uint32(dP)))
	au = dP
	cm = 1
	av = dO
	aw = hw
	ax = hx
	ay = base.B2i32(uint32(at&532676608) < 12582912)
	goto at
au:
	if ay != 0 {
		dZ = at
		bq = cm
		goto aC
	}
	dQ = 127
	dR = int32(uint32(at)>>22) & dQ
	bn = dR
	bo = base.B2i32(dR != dQ)
	goto av
aw:
	dS = hz
	goto ax
ay:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(k == 5) != 0 {
		goto cK
	}
	dT = bn
cL:
	bp = dT
	goto az
cK:
	m.StepsLeft = c - 1
	hB = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bn
		s = H
		t = au
		u = bm
		v = bo
		w = I
		x = h
		y = av
		z = aw
		A = ax
		B = ay
		C = 5
		goto a
	}
	dT = hB
	goto cL
aA:
	dU = 0
	if bp < dU {
		cn = dU
		goto u
	}
	dV = bp & 16777215
	hE = *(*int32)(unsafe.Add(a, _consts[30]))
	if hE <= dV {
		cn = 0
		goto u
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dV<<4)+uint32(_consts[31])))
	cn = hF
u:
	dW = cn + 12
	hG = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = dW
	dY = hG
	goto aB
aD:
	br = bq + aw
	bs = bm + I
	goto aE
aF:
	m.StepsLeft = c - 1
	hJ = Fn4579(m, ax, bs, br)
	a = m.M
	c = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		n = b
		o = f
		p = e
		q = d
		r = br
		s = H
		t = au
		u = bs
		v = bq
		w = I
		x = h
		y = av
		z = aw
		A = ax
		B = ay
		C = 6
		goto a
	}
	co = hJ
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	goto aI
aJ:
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if cr&8192 != 0 {
		hN = *(*int32)(unsafe.Add(a, uint32(H)))
		d0 = cr
		d1 = hN
		goto aK
	}
	af = cr
	bz = bt
	l = H
	ag = bu
	P = I
	Q = bv
	R = bw
	S = bx
	T = by
	goto d
aL:
	d2 = 0
	cs = 1048576
	hP = base.B2i32(af&3145728 != cs)
	if af&3145728 != cs {
		goto cM
	}
	d3 = cs
cN:
	az = d3
	aA = hP
	aB = base.B2i32(d == d2)
	goto aM
cM:
	d3 = d2
	goto cN
aN:
	if aB != 0 {
		ai = az
		aH = aA
		aI = aB
		aj = ag
		goto e
	}
	if aA != 0 {
		ai = az
		aH = aA
		aI = aB
		aj = ag
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = d4 & 3145728
	aD = base.B2i32(hR == d)
	N = d4
	goto aO
aP:
	if aD != 0 {
		bC = az
		bD = aC
		cv = aD
		goto aZ
	}
	d5 = 1048576
	if aC == d5 {
		ai = d5
		aH = aC
		aI = aD
		aj = N
		goto e
	}
	d6 = j + 16
	if N&8192 != 0 {
		goto cO
	}
	d7 = d6
cP:
	d8 = 127
	d9 = int32(uint32(N)>>22) & d8
	bA = d9
	aE = d7 + aK
	bB = base.B2i32(d9 != d8)
	goto aQ
cO:
	hT = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = hT
	goto cP
aR:
	ea = hU
	goto aS
aT:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(k == 7) != 0 {
		goto cQ
	}
	eb = bA
cR:
	ah = eb
	goto aU
cQ:
	m.StepsLeft = c - 1
	hW = Fn3537(m, j)
	a = m.M
	c = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bA
		s = aE
		t = bB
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
	eb = hW
	goto cR
aV:
	ec = 0
	if ah < ec {
		ct = ec
		goto v
	}
	ed = ah & 16777215
	hZ = *(*int32)(unsafe.Add(a, _consts[30]))
	if hZ <= ed {
		ct = 0
		goto v
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ed<<4)+uint32(_consts[31])))
	ct = h0
v:
	aF = ct
	goto aW
aX:
	m.StepsLeft = c - 1
	h2 = Fn7509(m, aE, d, aF)
	a = m.M
	c = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		n = b
		o = f
		p = e
		q = d
		r = ah
		s = aE
		t = aF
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
	cu = h2
	goto aY
a0:
	if bD != 0 {
		cy = bC
		aG = bD
		cz = cv
		goto n
	}
	ee = 127
	ef = int32(uint32(N)>>22) & ee
	bE = ef
	bF = base.B2i32(ef != ee)
	goto a1
a2:
	eg = h6
	goto a3
a4:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(k == 9) != 0 {
		goto cS
	}
	eh = bE
cT:
	bG = eh
	goto a5
cS:
	m.StepsLeft = c - 1
	h8 = Fn3537(m, j)
	a = m.M
	c = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bC
		s = bE
		t = bF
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
	eh = h8
	goto cT
a6:
	ei = j + 16
	ej = 0
	if bG < ej {
		cw = ej
		goto w
	}
	ek = bG & 16777215
	ib = *(*int32)(unsafe.Add(a, _consts[30]))
	if ib <= ek {
		cw = 0
		goto w
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ek<<4)+uint32(_consts[31])))
	cw = ic
w:
	id = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ie&32 != 0 {
		goto cU
	}
	el = ei
cV:
	bH = el
	bI = cw
	bJ = id
	goto a7
cU:
	ig = *(*int32)(unsafe.Add(a, uint32(ei)))
	el = ig
	goto cV
a8:
	m.StepsLeft = c - 1
	ii = Fn7509(m, bH, bJ, bI)
	a = m.M
	c = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bH
		s = bI
		t = bJ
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
	cx = ii
	goto a9
ba:
	il = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cx | il&-3145729
	goto bb
bc:
	em = aG
	goto bd
be:
	en = cy
	goto bf
bg:
	if e == d {
		bL = aH
		cB = aj
		goto x
	}
	bK = h - (f + e)
	if bK == 0 {
		bL = bK
		cB = aj
		goto x
	}
	cA = f + l
	base.MemoryCopy(m, cA+d, e+cA, bK)
	bL = bK
	cB = cA
x:
	if 0 <= e {
		bN = bL
		goto l
	}
	if f <= d {
		bN = bL
		goto l
	}
	eo = 0
	bM = eo - e
	if bM == eo {
		bN = bM
		goto l
	}
	base.MemoryFill(m, l+h, int32(0), bM)
	bN = bM
l:
	if d <= 0 {
		cC = bN
		goto y
	}
	ep = j + 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if io&32 != 0 {
		goto cW
	}
	bO = ep
cX:
	if d == 0 {
		cC = bO
		goto y
	}
	base.MemoryCopy(m, f+l, aK+bO, d)
	cC = bO
y:
	eq = h + (d - e)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = base.B2i32(12582911 < uint32(er&532676608))
	bP = er
	ak = eq + l
	cD = cC
	cE = cB
	goto bh
cW:
	ip = *(*int32)(unsafe.Add(a, uint32(ep)))
	bO = ip
	goto cX
bi:
	bQ = bP
	eu = aJ
	goto bk
bj:
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(is)
	bS = bP
	goto f
bl:
	ev = iq
	goto bm
bn:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(k == 11) != 0 {
		goto cY
	}
	ew = bQ
cZ:
	bR = ew
	goto bo
cY:
	m.StepsLeft = c - 1
	iu = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		n = b
		o = aJ
		p = bQ
		q = ak
		r = ai
		s = cD
		t = aI
		u = l
		v = cE
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 11
		goto a
	}
	ew = iu
	goto cZ
bp:
	ex = 0
	if bR < ex {
		cF = ex
		goto z
	}
	ey = bR & 16777215
	ix = *(*int32)(unsafe.Add(a, _consts[30]))
	if ix <= ey {
		cF = 0
		goto z
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ey<<4)+uint32(_consts[31])))
	cF = iy
z:
	al = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(iz)
	if al < 2 {
		bS = al
		goto f
	}
	if al == 0 {
		bS = al
		goto f
	}
	base.MemoryFill(m, ak, int32(0), al)
	ez = al
	goto bq
br:
	iB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai | iB&-3145729
	m.StepsLeft = c
	return
bt:
	iD = *(*int32)(unsafe.Add(a, _consts[24]))
	cG = iD
	goto bu
bv:
	m.StepsLeft = c - 1
	Fn3962(m, cG, 16862026, 0)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		n = cG
		o = eA
		p = eB
		q = eC
		r = eD
		s = eE
		t = eF
		u = eG
		v = eH
		w = eI
		x = h
		y = eJ
		z = eK
		A = eL
		B = eM
		C = 12
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, eS, eT, eU, eV, eW, u, eX, eY, eZ, e0, e1, e2, e3, e4, L int32
	var C, D, cI, cJ, bB, bC, ak, e5, e6, e7, e8, e9, fa, fb, e, fc int32
	var fd, cK, aJ, c, fe, cL, ff, fg, cM, bD, cN, fh, fi, al, aK, am int32
	var fj, fk, cO, bE, fl, fm, fn, fo, fp, cP, fq, fr, Y, cQ, fs, ft int32
	var fu, fv, fw, fx, fy, bF, fz, cR, aL, cS, fA, aM, fB, cT, fC, fD int32
	var bG, fE, an, cU, fF, fG, bH, fH, fI, cV, fJ, cW, fK, cX, cY, cZ int32
	var fL, fM, fN, fO, fP, fQ, c0, fR, fS, fT, bI, fU, aN, fV, c1, d int32
	var P, fW, c2, fX, bJ, bK, fY, fZ, f0, q, ao, z, aO, f1, c3, f2 int32
	var f3, c4, f4, bL, f5, c5, f6, aP, f7, c6, f8, f9, c7, ga, c8, ap int32
	var aQ, E, gb, c9, gc, bM, gd, ge, gf, gg, gh, aR, gi, gj, gk, gl int32
	var Z, aS, da, db, gm, gn, gp, gq, gr, gs, gt, bN, gu, gv, dc, aq int32
	var Q, gw, gx, dd, gy, gz, de, aT, gA, df, gB, gC, bO, bP, gD, dg int32
	var gE, gF, dh, di, dj, dk, gG, gH, gI, gJ, gK, gL, aU, gM, gN, gO int32
	var dl, gP, bQ, gQ, dm, dn, R, gR, gS, aV, gT, gU, gV, S, gW, gX int32
	var gY, gZ, g0, aa, ar, as, at, au, av, g1, do, g2, g3, dp, dq, dr int32
	var aW, ds, dt, g4, aX, g5, du, g6, g7, dv, dw, bR, g8, g9, ha, dx int32
	var hb, dy, dz, ab, r, aY, A, aw, F, hc, ax, hd, he, aZ, a0, ay int32
	var hf, hg, hh, dA, hi, dB, a1, a2, hj, a3, hk, hl, hm, dC, hn, dD int32
	var dE, a4, T, a5, ho, a6, hp, hq, hr, dF, hs, ht, dG, dH, bS, bT int32
	var hu, hv, dI, ac, az, ad, hw, aA, hx, dJ, hy, hz, hA, hB, hC, hD int32
	var dK, bU, bV, bW, hE, hF, a7, hG, hH, hI, bX, bY, bZ, b0, hJ, dL int32
	var hK, hL, dM, a8, hM, hN, hO, hP, hQ, hR, G, hS, hT, hU, hV, hW int32
	var hX, dN, dO, b1, dP, b2, b3, hY, hZ, h0, h1, h2, h3, h4, a9, h5 int32
	var h6, ba, dQ, aB, b4, bb, aC, h7, dR, dS, H, h8, dT, bc, h9, dU int32
	var ae, ia, ib, ic, id, ie, U, ig, ih, ii, ij, ik, il, im, b5, aD int32
	var b6, dV, dW, bd, be, in, io, ip, iq, ir, is, it, bf, iu, iv, dX int32
	var bg, bh, iw, ix, bi, iy, dY, dZ, iz, iA, aE, iB, d0, bj, iC, d1 int32
	var iD, d2, iE, af, iF, d3, iG, d4, b7, b8, iH, iI, iJ, b9, iK, ca int32
	var cb, cc, cd, ce, iL, iM, iN, iO, iP, iQ, V, iR, iS, iT, d5, iU int32
	var d6, d7, aF, iV, d8, d9, cf, ea, iW, eb, ec, ed, ee, ef, ag, bk int32
	var iX, cg, eg, ah, eh, ei, ej, bl, ch, iY, ci, iZ, ek, i0, i1, i2 int32
	var el, em, en, eo, ep, i3, eq, cj, ck, cl, i4, i5, er, i6, cm, i7 int32
	var bm, bn, bo, i8, es, i9, ja, et, jb, cn, jc, eu, ev, ew, jd, co int32
	var je, cp, cq, cr, cs, jf, jg, jh, ji, jj, jk, I, jl, jm, jn, ex int32
	var jo, ey, W, jp, f, g, h, i, j, k, l, jq, jr, js, jt, ju int32
	var jv, v, jw, jx, jy int32
	var aG, jz, jA, jB, w, x, y, ct, ez, cu, bp, eA, eB, cv, ai, J int64
	var X, bq, jC, eC, B, br, eD, bs, eE, eF, eG, eH, cw, eI, bt, eJ int64
	var cx, bu, bv, jD, aj, jE, cy, eK, bw, cz, cA, cB, aH, bx, N, jF int64
	var jG, jH, eL, aI, K, s, eM, eN, eO, eP, O, cC, eQ, by, cD, bz int64
	var cE, eR, cF, bA, cG, cH, n, o, p int64
	t = 0
	aG = 0
	eS = m.G1
	if eS == 2 {
		goto t
	}
	L = l0
	C = l1
	D = l2
	cI = t
	cJ = t
	bB = t
	bC = t
	ak = t
	w = aG
	x = aG
	y = aG
u:
	e5 = m.G1
	if e5 == 2 {
		goto v
	}
	e = t
w:
	fc = m.G1
	if fc == 0 {
		goto x
	}
	aJ = cI
	c = cJ
y:
	fe = m.G1
	if fe == 0 {
		goto z
	}
	al = aJ
	aK = bB
	am = bC
A:
	fj = m.G1
	if fj|aK == 0 {
		goto B
	}
	fk = m.G1
	cO = 0
	if base.B2i32(fk == cO)|base.B2i32(e == cO) != 0 {
		goto C
	}
	aN = aK
D:
	fV = m.G1
	if fV == 0 {
		goto E
	}
	d = L
	P = aN
g:
	fW = m.G1
	if fW == 0 {
		goto F
	}
	q = C
	ao = al
	z = am
	aO = ak
G:
	f1 = m.G1
	if ao != 0 {
		goto H
	}
	c3 = 1
I:
	if c3 != 0 {
		goto J
	}
	c5 = ao
K:
	f6 = m.G1
	if f6 != 0 {
		goto L
	}
	aP = c + 16
M:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	c7 = aP
O:
	ga = m.G1
	if ga == 0 {
		goto P
	}
	ap = c7
	aQ = P
	E = aO
Q:
	gb = m.G1
	c9 = 0
	if E&base.B2i32(gb == c9) == c9 {
		goto R
	}
	dn = ap
	R = aQ
S:
	gR = m.G1
	if gR == 0 {
		goto T
	}
	aV = dn
U:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	S = aV
W:
	gW = m.G1
	if gW == 0 {
		goto X
	}
Y:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
aa:
	gZ = m.G1
	if gZ == 0 {
		goto ab
	}
	aa = d
	ar = q
	as = S
	at = R
	au = z
	av = E
c:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
	dp = aa
	dq = ar
	dr = as
	aW = at
	ds = au
	dt = av
	bp = w
	eA = x
	eB = y
af:
	g4 = m.G1
	if g4 == 0 {
		goto ag
	}
	ab = dp
	r = dq
	aY = dr
	A = aW
	aw = ds
	F = dt
	ai = bp
	J = eA
	X = eB
h:
	hc = m.G1
	if hc != 0 {
		goto ah
	}
	ax = base.B2i32(aY == 0)
ai:
	hd = m.G1
	if hd == 0 {
		goto aj
	}
	aZ = ab
	a0 = ax
	ay = aw
ak:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	dA = aZ
am:
	hi = m.G1
	if hi == 0 {
		goto an
	}
	a1 = dA
	a2 = a0
	bq = ai
ao:
	hj = m.G1
	if hj == 0 {
		goto ap
	}
	a3 = a2
aq:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	hm = m.G1
	if hm == 0 {
		goto at
	}
	eC = bq
au:
	dC = a3
	B = eC
av:
	hn = m.G1
	if hn == 0 {
		goto aw
	}
	a4 = a1
	T = dC
	a5 = ay
	br = X
ax:
	ho = m.G1
	if ho == 0 {
		goto ay
	}
	a6 = a5
az:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
aB:
	hr = m.G1
	if hr == 0 {
		goto aC
	}
	dG = r
	dH = a6
	eF = J
	eG = br
aD:
	bS = dG
	bT = dH
	eH = eF
	cw = eG
aE:
	hu = m.G1
	if hu == 0 {
		goto aF
	}
	dI = a4
	ac = bS
	az = T
	ad = bT
	cx = B
	bu = eH
	bv = cw
aG:
	hw = m.G1
	if hw != 0 {
		goto aH
	}
	aA = c + 16
aI:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
aK:
	hz = m.G1
	if hz == 0 {
		goto aL
	}
	aj = cx
aM:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	cy = bv
aO:
	hC = m.G1
	if hC == 0 {
		goto aP
	}
	dK = aA
	bU = ac
	bV = az
	bW = ad
	cz = aj
	cA = bu
	cB = cy
aQ:
	hE = m.G1
	if hE == 0 {
		goto aR
	}
	a7 = dK
aS:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 12) != 0 {
		goto aT
	}
aU:
	hI = m.G1
	if hI == 0 {
		goto aV
	}
	bX = a7
	bY = bU
	bZ = bV
	b0 = bW
	aH = cz
	bx = cA
	N = cB
i:
	hJ = m.G1
	if hJ == 0 {
		goto aW
	}
	a8 = bX
aX:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(e == 13) != 0 {
		goto aY
	}
	ey = a8
aZ:
	W = ey
b:
	jp = m.G1
	if jp == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 56
	eW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(u)))
	eY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	jz = *(*int64)(unsafe.Add(a, uint32(u)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jA = *(*int64)(unsafe.Add(a, uint32(u)+32))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	jB = *(*int64)(unsafe.Add(a, uint32(u)+44))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	L = eX
	C = e4
	D = eY
	cI = eZ
	cJ = e0
	bB = e1
	bC = e2
	ak = e3
	w = jz
	x = jA
	y = jB
	goto u
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = l
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(v)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = k
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 56
	m.StepsLeft = b
	return 0
v:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	e = fb
	goto w
x:
	fd = m.G0
	cK = fd - 48
	m.G0 = cK
	aJ = base.B2i32(L <= 0)
	c = cK
	goto y
z:
	if aJ != 0 {
		aa = L
		ar = C
		as = aJ
		at = bB
		au = bC
		av = ak
		goto c
	}
	cL = 2
	ff = *(*int32)(unsafe.Add(a, uint32(L<<(uint(cL)%32)+C-4)))
	fg = m.G0
	cM = 16
	bD = fg - cM
	m.G0 = bD
	cN = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cN
	fh = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	m.StepsLeft = b - 1
	fi = Fn8556(m, fh)
	a = m.M
	b = m.StepsLeft
	m.G0 = bD + cM
	al = ff
	aK = fi
	am = cL
	goto A
B:
	d = L
	P = 2
	goto g
C:
	bE = 0
	fl = m.G1
	if fl == 2 {
		goto a1
	}
	Y = al
	cQ = bE
a2:
	fs = m.G1
	if fs == 2 {
		goto a3
	}
	bF = bE
a4:
	fz = m.G1
	if fz == 0 {
		goto a5
	}
	aL = cQ
	cS = bE
a6:
	fA = m.G1
	if fA == 0 {
		goto a7
	}
	aM = aL
a8:
	fB = m.G1
	cT = 0
	if base.B2i32(fB == cT)|base.B2i32(bF == cT) != 0 {
		goto a9
	}
	bG = Y
ba:
	fE = m.G1
	if fE == 0 {
		goto bb
	}
	an = bG
	cU = aM
bc:
	fF = m.G1
	if fF == 0 {
		goto bd
	}
	bH = cU
be:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(bF == 1) != 0 {
		goto bf
	}
	cW = an
bg:
	fK = m.G1
	if fK == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fU = m.G1
	if fU == 1 {
		f = L
		g = C
		h = al
		i = aK
		j = am
		k = ak
		n = w
		o = x
		p = y
		l = 0
		goto a
	}
	aN = bI
	goto D
a1:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(cP)))
	fr = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	Y = fq
	cQ = fr
	goto a2
j:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cX
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cY
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	bI = 0
	goto d
a3:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bF = fy
	goto a4
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	aL = cR
	cS = cR & 32768
	goto a6
a7:
	if cS != 0 {
		an = Y
		cU = aL
		goto bc
	}
	aM = int32(uint32(aL)>>16) & 15
	goto a8
a9:
	m.StepsLeft = b - 1
	fC = Fn4714(m, Y, aM)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cX = Y
		cY = aM
		cZ = 0
		goto j
	}
	bG = fC
	goto ba
bb:
	bI = bG
	goto d
bd:
	fG = *(*int32)(unsafe.Add(a, uint32(an+28)))
	bH = fG
	goto be
bf:
	m.StepsLeft = b - 1
	fI = Fn4714(m, an, bH)
	a = m.M
	b = m.StepsLeft
	cV = 1
	fJ = m.G1
	if fJ == cV {
		cX = an
		cY = bH
		cZ = cV
		goto j
	}
	cW = fI
	goto bg
bh:
	bI = cW
	goto d
E:
	c1 = L - 1
	if c1 != 0 {
		d = c1
		P = aN
		goto g
	}
	aa = 0
	ar = C
	as = al
	at = aN
	au = am
	av = ak
	goto c
F:
	c2 = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		goto bi
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bJ = fX
	bK = 2
bj:
	fY = base.B2i32(bK != d)
	if bK != d {
		aa = d
		ar = C
		as = fY
		at = P
		au = bJ
		av = c2
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[120]))
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	q = f0
	ao = fZ
	z = bJ
	aO = c2
	goto G
bi:
	bJ = am
	bK = 1
	goto bj
H:
	c3 = f1
	goto I
J:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 1) != 0 {
		goto bk
	}
	bL = ao
bl:
	f5 = m.G1
	if f5 == 0 {
		goto bm
	}
bn:
	c5 = bL
	goto K
bk:
	m.StepsLeft = b - 1
	f3 = Fn7908(m, 16786066, 9)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	f4 = m.G1
	if f4 == c4 {
		f = d
		g = q
		h = ao
		i = P
		j = z
		k = aO
		n = w
		o = x
		p = y
		l = c4
		goto a
	}
	bL = f3
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[120])) = bL
	goto bn
L:
	aP = c5
	goto M
N:
	c6 = 1
	m.StepsLeft = b - 1
	f8 = Fn3446(m, P, 18732900, c6, aP)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == c6 {
		f = d
		g = q
		h = aP
		i = P
		j = z
		k = aO
		n = w
		o = x
		p = y
		l = 2
		goto a
	}
	c7 = f8
	goto O
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = c8
	aQ = 1
	E = base.B2i32(c8 == 10)
	goto Q
R:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 3) != 0 {
		goto bo
	}
	bQ = ap
bp:
	gQ = m.G1
	if gQ != 0 {
		goto bq
	}
	dm = base.B2i32(bQ != 0)
br:
	dn = bQ
	R = dm
	goto S
bo:
	bM = 0
	gd = m.G1
	if gd == 2 {
		goto bs
	}
	Z = ap
	aS = 16786066
	da = bM
	db = bM
bt:
	gm = m.G1
	if gm == 2 {
		goto bu
	}
	bN = bM
bv:
	gu = m.G1
	if gu == 0 {
		goto bw
	}
	aq = da
	Q = db
bx:
	gw = m.G1
	if gw == 0 {
		goto by
	}
	gx = m.G1
	dd = 0
	if base.B2i32(gx == dd)|base.B2i32(bN == dd) != 0 {
		goto bz
	}
bA:
	gz = m.G1
	if gz != 0 {
		goto bB
	}
	de = base.B2i32(Z != 2)
bC:
	aT = de
k:
	gA = m.G1
	if gA == 0 {
		goto bD
	}
	df = aT
bE:
	gB = m.G1
	if gB == 0 {
		goto bF
	}
	bO = Z
	bP = aS
bG:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(bN == 1) != 0 {
		goto bH
	}
bI:
	gF = m.G1
	if gF == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gP = m.G1
	if gP == 1 {
		f = d
		g = q
		h = ap
		i = aQ
		j = z
		k = E
		n = w
		o = x
		p = y
		l = 3
		goto a
	}
	bQ = dl
	goto bp
bs:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 16
	gh = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	gj = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Z = gi
	aS = gj
	da = gl
	db = gk
	goto bt
m:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = dk
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dh
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dj
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	dl = 0
	goto l
bu:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bN = gt
	goto bv
bw:
	gv = m.G0
	dc = gv - 32
	m.G0 = dc
	aq = 1
	Q = dc
	goto bx
by:
	switch Z {
	case 0:
		goto bK
	default:
	case 6:
		aT = aq
		goto k
	}
	df = aq
	goto bE
bK:
	aT = 0
	goto k
bz:
	m.StepsLeft = b - 1
	Fn3975(m, 17970880, Q)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		dh = Z
		di = aS
		dj = aq
		dk = 0
		goto m
	}
	goto bA
bB:
	de = aq
	goto bC
bD:
	m.G0 = Q + 32
	dl = aT
	goto l
bF:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = Z
	gC = *(*int32)(unsafe.Add(a, _consts[24]))
	bO = gC
	bP = Q + 16
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3962(m, bO, 17970880, bP)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gE = m.G1
	if gE == dg {
		dh = bO
		di = bP
		dj = df
		dk = dg
		goto m
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	dm = aQ
	goto br
T:
	gS = *(*int32)(unsafe.Add(a, _consts[121]))
	aV = gS
	goto U
V:
	m.StepsLeft = b - 1
	gU = Fn6044(m, q, aV)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		f = d
		g = q
		h = aV
		i = R
		j = z
		k = E
		n = w
		o = x
		p = y
		l = 4
		goto a
	}
	S = gU
	goto W
X:
	if d != 1 {
		ab = d
		r = q
		aY = S
		A = R
		aw = z
		F = E
		ai = w
		J = x
		X = y
		goto h
	}
	if S != 0 {
		ab = d
		r = q
		aY = S
		A = R
		aw = z
		F = E
		ai = w
		J = x
		X = y
		goto h
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn7793(m, c, q, 10)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		f = d
		g = q
		h = S
		i = R
		j = z
		k = E
		n = w
		o = x
		p = y
		l = 5
		goto a
	}
	goto aa
ab:
	ct = int64(*(*int32)(unsafe.Add(a, uint32(D+12))))
	ez = *(*int64)(unsafe.Add(a, uint32(c)))
	cu = int64(uint64(ez) >> 3)
	g0 = base.B2i32(uint64(cu) < uint64(ct))
	if uint64(cu) < uint64(ct) {
		dp = g0
		dq = q
		dr = S
		aW = R
		ds = z
		dt = E
		bp = ez
		eA = ct
		eB = cu
		goto af
	}
	W = 2
	goto b
ac:
	do = 1
	m.StepsLeft = b - 1
	Fn8570(m, aa, do, 2)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == do {
		f = aa
		g = ar
		h = as
		i = at
		j = au
		k = av
		n = w
		o = x
		p = y
		l = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aX = D + 16
	g5 = *(*int32)(unsafe.Add(a, uint32(D)))
	du = g5 & 8192
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if g6 == 1 {
		goto bL
	}
	if du != 0 {
		goto bM
	}
	dx = aX
bN:
	if aW != 0 {
		goto bO
	}
	cv = bp ^ 7
bP:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dx+base.I32_wrap_i64(int64(uint64(cv)>>3))))))
	dy = int32(uint32(hb) >> (uint(base.I32_wrap_i64(cv)&7) % 32))
bQ:
	dz = 1
	W = dy<<(uint(dz)%32)&2 | dz
	goto b
bL:
	if du != 0 {
		goto bR
	}
	dv = aX
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW != 0 {
		goto bT
	}
	bR = dw ^ 7
bU:
	g8 = base.I32_div_s(bR, int32(8))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+dv))))
	dy = int32(uint32(g9) >> (uint(bR&7) % 32))
	goto bQ
bR:
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	dv = g7
	goto bS
bT:
	bR = dw
	goto bU
bM:
	ha = *(*int32)(unsafe.Add(a, uint32(aX)))
	dx = ha
	goto bN
bO:
	cv = bp
	goto bP
ah:
	ax = aY
	goto ai
aj:
	if ax != 0 {
		dI = ab
		ac = r
		az = ax
		ad = aw
		cx = ai
		bu = J
		bv = X
		goto aG
	}
	he = base.B2i32(ab == 2)
	if ab == 2 {
		dK = he
		bU = r
		bV = ax
		bW = aw
		cz = ai
		cA = J
		cB = X
		goto aQ
	}
	aZ = c + 44
	a0 = c + 40
	ay = c + 36
	goto ak
al:
	m.StepsLeft = b - 1
	hg = Fn6786(m, r, aZ, a0, ay)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		f = aZ
		g = r
		h = a0
		i = A
		j = ay
		k = F
		n = ai
		o = J
		p = X
		l = 7
		goto a
	}
	dA = hg
	goto am
an:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = dB
	a2 = base.B2i32(dB == 2)
	bq = 0
	goto ao
ap:
	if a2 != 0 {
		dC = a2
		B = bq
		goto av
	}
	a3 = c + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7793(m, a3, a1, r)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = a1
		g = r
		h = a3
		i = A
		j = ay
		k = F
		n = bq
		o = J
		p = X
		l = 8
		goto a
	}
	goto as
at:
	jC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eC = jC
	goto au
aw:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dE = 2
	a4 = dE
	T = dD
	a5 = base.B2i32(dD == dE)
	br = B
	goto ax
ay:
	if a5 != 0 {
		bS = r
		bT = a5
		eH = J
		cw = br
		goto aE
	}
	a6 = c + 16
	goto az
aA:
	m.StepsLeft = b - 1
	Fn7793(m, a6, T, r)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		f = a4
		g = r
		h = T
		i = A
		j = a6
		k = F
		n = B
		o = J
		p = br
		l = 9
		goto a
	}
	goto aB
aC:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dF = base.B2i32(eD != -1)
	hs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bs = eD + base.I64_extend_i32_u(dF&base.B2i32(hs == 0))
	ht = base.B2i32(uint64(B) < uint64(bs))
	if uint64(B) < uint64(bs) {
		goto bV
	}
	eE = B
bW:
	dG = ht
	dH = dF
	eF = bs
	eG = eE
	goto aD
bV:
	eE = bs
	goto bW
aF:
	eI = int64(*(*int32)(unsafe.Add(a, uint32(D+12))))
	if eI < 0 {
		goto bX
	}
	bt = eI << 3
bY:
	if uint64(bt) < uint64(B) {
		W = a4
		goto b
	}
	hv = base.B2i32(T == 2)
	if T == 2 {
		goto bZ
	}
	eJ = cw
b0:
	bX = hv
	bY = bS
	bZ = T
	b0 = bT
	aH = B
	bx = bt
	N = eJ - B
	goto i
bX:
	bt = -1
	goto bY
bZ:
	eJ = bt
	goto b0
aH:
	aA = dI
	goto aI
aJ:
	dJ = 10
	m.StepsLeft = b - 1
	Fn7793(m, aA, ac, dJ)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		f = aA
		g = ac
		h = az
		i = A
		j = ad
		k = F
		n = cx
		o = bu
		p = bv
		l = dJ
		goto a
	}
	goto aK
aL:
	jD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aj = jD
	goto aM
aN:
	m.StepsLeft = b - 1
	jE = Fn7794(m, ad)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = aA
		g = ac
		h = az
		i = A
		j = ad
		k = F
		n = aj
		o = bu
		p = bv
		l = 11
		goto a
	}
	cy = jE
	goto aO
aP:
	eK = int64(*(*int32)(unsafe.Add(a, uint32(D+12))))
	if eK < 0 {
		goto b1
	}
	bw = eK << 3
b2:
	hD = base.B2i32(uint64(aj) <= uint64(bw))
	if uint64(aj) <= uint64(bw) {
		bX = hD
		bY = ac
		bZ = az
		b0 = ad
		aH = aj
		bx = bw
		N = cy
		goto i
	}
	W = 2
	goto b
b1:
	bw = -1
	goto b2
aR:
	hF = *(*int32)(unsafe.Add(a, _consts[24]))
	a7 = hF
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3962(m, a7, 16883968, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		f = a7
		g = bU
		h = bV
		i = A
		j = bW
		k = F
		n = cz
		o = cA
		p = cB
		l = 12
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if uint64(bx-aH) < uint64(N) {
		goto b3
	}
	if N == 0 {
		goto b4
	}
	dL = D + 16
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if hK&32 != 0 {
		goto b5
	}
	dM = dL
b6:
	a8 = dM
	goto aX
b3:
	W = 2
	goto b
b4:
	W = 1
	goto b
b5:
	hL = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = hL
	goto b6
aY:
	hN = m.G1
	if hN == 2 {
		goto b7
	}
	dN = 0
	dO = t
	b1 = t
	dP = t
	b2 = a8
	b3 = A
	eL = aG
	aI = aG
	K = aH
b8:
	hY = m.G1
	if hY == 2 {
		goto b9
	}
	a9 = t
ca:
	h5 = m.G1
	if h5 == 0 {
		goto cb
	}
	aB = dN
	b4 = t
	bb = dO
	aC = dP
	s = eL
cc:
	h7 = m.G1
	if h7 == 0 {
		goto cd
	}
	dS = b4
	H = b1
ce:
	h8 = m.G1
	if h8 == 0 {
		goto cf
	}
	bc = aB
cg:
	h9 = m.G1
	dU = 0
	if base.B2i32(h9 == dU)|base.B2i32(a9 == dU) != 0 {
		goto ch
	}
	d6 = bb
ci:
	d7 = bc
	aF = d6
cj:
	iV = m.G1
	if iV == 0 {
		goto ck
	}
	d9 = d7
	cf = aF
	ea = H
cl:
	iW = m.G1
	if iW == 0 {
		goto cm
	}
	ed = d9
	ee = ea
	eN = aI
cn:
	ef = ed
	ag = cf
	bk = ee
	eO = eN
co:
	iX = m.G1
	if iX == 0 {
		goto cp
	}
	em = ef
	eR = eO
cq:
	en = em
	eo = ag
	ep = bk
	cF = eR
cr:
	i3 = m.G1
	if i3 == 0 {
		goto cs
	}
	cj = en
	ck = eo
	cl = ep
	bA = cF
ct:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(a9 == 1) != 0 {
		goto cu
	}
	cm = cj
cv:
	i7 = m.G1
	if i7 == 0 {
		co = cm
		goto n
	}
	bm = cm
	bn = ck
	bo = cl
	cG = bA
o:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(a9 == 2) != 0 {
		goto cw
	}
	et = bm
cx:
	jb = m.G1
	if jb == 0 {
		goto cy
	}
cz:
	co = et
n:
	je = m.G1
	if je == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jo = m.G1
	if jo == 1 {
		f = a8
		g = bY
		h = bZ
		i = A
		j = b0
		k = F
		n = aH
		o = bx
		p = N
		l = 13
		goto a
	}
	ey = ex
	goto aZ
b7:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 48
	hR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(G)))
	hT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	jF = *(*int64)(unsafe.Add(a, uint32(G)+24))
	hV = *(*int32)(unsafe.Add(a, uint32(G)+32))
	jG = *(*int64)(unsafe.Add(a, uint32(G)+36))
	hW = *(*int32)(unsafe.Add(a, uint32(G)+44))
	jH = *(*int64)(unsafe.Add(a, uint32(G)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dN = hX
	dO = hU
	b1 = hV
	dP = hW
	b2 = hS
	b3 = hT
	eL = jF
	aI = jG
	K = jH
	goto b8
e:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = cs
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cq
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(I)+36)) = cH
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = aC
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 48
	ex = 0
	goto p
b9:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	a9 = h4
	goto ca
cb:
	h6 = m.G0
	ba = h6 - 16
	m.G0 = ba
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dQ
	aB = ba
	b4 = base.B2i32(uint64(N) < 65)
	bb = dQ
	aC = ba
	s = N + K
	goto cc
cd:
	if b4 != 0 {
		d9 = aB
		cf = bb
		ea = b1
		goto cl
	}
	dR = base.I32_wrap_i64(int64(uint64(N+7) >> 3))
	dS = base.B2i32(1023 < uint32(dR))
	H = dR
	goto ce
cf:
	if dS != 0 {
		bc = aC + 12
		goto cg
	}
	dT = aB - (H+15)&-16
	m.G0 = dT
	d7 = aB
	aF = dT
	goto cj
ch:
	ae = 0
	ia = m.G1
	if ia == 2 {
		goto cB
	}
	b5 = bc
	aD = H
	b6 = ae
	dV = ae
	dW = ae
	bd = ae
	be = ae
cC:
	in = m.G1
	if in == 2 {
		goto cD
	}
	bf = ae
cE:
	iu = m.G1
	if iu == 0 {
		goto cF
	}
	bg = dV
	bh = dW
cG:
	iw = m.G1
	if iw == 0 {
		goto cH
	}
	bi = b5
cI:
	iy = m.G1
	dY = 0
	if base.B2i32(iy == dY)|base.B2i32(bf == dY) != 0 {
		goto cJ
	}
cK:
	iA = m.G1
	if iA == 0 {
		goto cL
	}
	aE = bi
cM:
	iB = m.G1
	if iB == 0 {
		goto cN
	}
	bj = bg
cO:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bf == 1) != 0 {
		goto cP
	}
	af = bj
cQ:
	iF = m.G1
	if iF == 0 {
		goto cR
	}
	b7 = bd
	b8 = be
cS:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bf == 2) != 0 {
		goto cT
	}
	b9 = aE
cU:
	iK = m.G1
	if iK == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iU = m.G1
	if iU == 1 {
		cp = bc
		cq = bb
		cr = H
		cH = aI
		cs = 0
		goto e
	}
	d6 = d5
	goto ci
cB:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 28
	ie = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(U)))
	ih = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(U)+20))
	il = *(*int32)(unsafe.Add(a, uint32(U)+24))
	im = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b5 = ig
	aD = im
	b6 = ih
	dV = ii
	dW = ij
	bd = ik
	be = il
	goto cC
f:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = ce
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = cd
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 28
	d5 = 0
	goto q
cD:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	bf = it
	goto cE
cF:
	iv = m.G0
	dX = iv - 16
	m.G0 = dX
	bg = base.B2i32(0 <= aD)
	bh = dX
	goto cG
cH:
	if bg != 0 {
		aE = b5
		goto cM
	}
	ix = *(*int32)(unsafe.Add(a, _consts[24]))
	bi = ix
	goto cI
cJ:
	dZ = 0
	m.StepsLeft = b - 1
	Fn3962(m, bi, 16964780, dZ)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		ca = bi
		cb = bg
		cc = bd
		cd = be
		ce = dZ
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	d0 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d0
	bj = d0
	goto cO
cP:
	d1 = 0
	m.StepsLeft = b - 1
	iD = Fn4428(m, bj, d1, 32794, 1610612736, d1, 16)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	iE = m.G1
	if iE == d2 {
		ca = aE
		cb = bj
		cc = bd
		cd = be
		ce = d2
		goto f
	}
	af = iD
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	d3 = af + 12
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(iG)
	d4 = af + 4
	*(*int64)(unsafe.Add(a, uint32(d4))) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = af
	b7 = d3
	b8 = d4
	goto cS
cT:
	m.StepsLeft = b - 1
	iI = Fn4561(m, aD)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		ca = aE
		cb = af
		cc = b7
		cd = b8
		ce = 2
		goto f
	}
	b9 = iI
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(af+8))) = aD
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b6)
	m.G0 = bh + 16
	d5 = b9
	goto q
ck:
	if H != 0 {
		goto cW
	}
cX:
	d8 = base.B2i32(uint64(K) < uint64(s))
	if uint64(K) < uint64(s) {
		ef = d8
		ag = aF
		bk = H
		eO = aI
		goto co
	}
	bm = d8
	bn = aF
	bo = H
	cG = aI
	goto o
cW:
	base.MemoryFill(m, aF, int32(0), H)
	goto cX
cm:
	eM = 0
	eb = 0
	ec = base.B2i32(uint64(s) <= uint64(K))
	if uint64(s) <= uint64(K) {
		en = ec
		eo = cf
		ep = eb
		cF = eM
		goto cr
	}
	ed = ec
	ee = eb
	eN = eM
	goto cn
cp:
	eP = s - 1
	O = K
	cC = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int64(uint64(O) >> 3)
	if int64(uint64(eP)>>3) != base.I64_extend32_s(eQ) {
		goto cY
	}
	cg = base.I32_wrap_i64(eP) & 7
cZ:
	eg = base.I32_wrap_i64(O) & 7
	ah = cg - eg + 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(eQ)+b2))))
	if b3 != 0 {
		goto c0
	}
	ej = -1
	bl = int32(int64(ej<<(uint(ah)%32))^int64(ej)) & int32(uint32(eh)>>(uint(cg^7)%32))
	by = s - (base.I64_extend_i32_u(ah) + O)
c1:
	if ag != 0 {
		goto c2
	}
	bz = cC | base.I64_extend_i32_u(bl)<<(uint(by)%64)
	cE = base.I64_extend_i32_u(ah) + O
	el = base.B2i32(uint64(cE) < uint64(s))
	if uint64(cE) < uint64(s) {
		O = cE
		cC = bz
		goto r
	}
	if 1073741823 < uint64(bz) {
		cj = el
		ck = ag
		cl = bk
		bA = bz
		goto ct
	}
	em = el
	eR = bz
	goto cq
cY:
	cg = 7
	goto cZ
c0:
	ei = -1
	bl = int32(int64(ei<<(uint(ah)%32))^int64(ei)) & int32(uint32(eh)>>(uint(eg)%32))
	by = O - K
	goto c1
c2:
	ch = ag + base.I32_wrap_i64(int64(uint64(by)>>3))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	ci = base.I32_wrap_i64(by) & 7
	iZ = int32(int64(iY) | int64(bl<<(uint(ci)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(iZ)
	if 9 <= uint32(ah+ci) {
		goto c3
	}
c4:
	cD = base.I64_extend_i32_u(ah) + O
	i2 = base.B2i32(uint64(s) <= uint64(cD))
	if uint64(s) <= uint64(cD) {
		bm = i2
		bn = ag
		bo = bk
		cG = cC
		goto o
	}
	O = cD
	goto r
c3:
	ek = ch + 1
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	i1 = i0 | int32(uint32(bl)>>(uint(8-ci)%32))
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(i1)
	goto c4
cs:
	eq = 1
	co = base.I32_wrap_i64(cF)<<(uint(eq)%32) | eq
	goto n
cu:
	m.StepsLeft = b - 1
	i5 = Fn3257(m, bA)
	a = m.M
	b = m.StepsLeft
	er = 1
	i6 = m.G1
	if i6 == er {
		cp = cj
		cq = ck
		cr = cl
		cH = bA
		cs = er
		goto e
	}
	cm = i5
	goto cv
cw:
	es = 1
	m.StepsLeft = b - 1
	i9 = Fn3243(m, bn, bo, es, 0, 66)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == es {
		cp = bm
		cq = bn
		cr = bo
		cH = cG
		cs = 2
		goto e
	}
	et = i9
	goto cx
cy:
	cn = aC + 12
	jc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if jc == 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cn)))
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = ev
	if eu == ev {
		goto s
	}
	ew = eu + 4
	jd = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int64)(unsafe.Add(a, uint32(ew))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, jd)
	a = m.M
	b = m.StepsLeft
s:
	goto cz
cA:
	m.G0 = aC + 16
	ex = co
	goto p
a0:
	m.G0 = c + 48
	m.StepsLeft = b
	return W
}
func Fn8471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fZ, f0, f1, f2, f3, w, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, c, f, F, d, a7, an, dm, ao, G, O, H int32
	var dn, V, ap, gi, gj, gk, gl, gm, gn, gp, g, gq, do, dp, b0, aq int32
	var gr, dq, gs, gt, gu, gv, gw, dr, gx, gy, ds, a8, gz, gA, gB, gC int32
	var gD, gE, gF, b1, gG, gH, dt, b2, gI, du, b3, gJ, gK, gL, gM, gN int32
	var dv, gO, gP, dw, dx, gQ, gR, gS, gT, gU, gV, gW, dy, gX, gY, dz int32
	var gZ, a9, ba, g0, g1, dA, bb, g2, dB, g3, g4, dC, b4, g5, g6, g7 int32
	var g8, g9, ha, hb, dD, hc, hd, he, dE, hf, ar, hg, hh, hi, hj, hk int32
	var dF, hl, dG, dH, hm, hn, ho, hp, hq, hr, dI, hs, ht, hu, hv, hw int32
	var hx, aJ, hy, hz, b5, hA, hB, hC, hD, hE, dJ, hF, hG, dK, dL, hH int32
	var hI, hJ, hK, hL, hM, hN, dM, hO, hP, dN, hQ, bc, bd, hR, hS, dO int32
	var be, hT, dP, hU, hV, dQ, b6, hW, hX, hY, hZ, h0, h1, h2, dR, h3 int32
	var h4, h5, dS, dT, h6, W, h7, h8, dU, b7, b8, b9, h9, ia, ib, dV int32
	var ca, bf, ic, dW, aK, v, id, dX, ie, as, ig, ih, ii, ij, ik, at int32
	var il, im, in, io, ip, iq, cb, bg, cc, dY, dZ, d0, ir, is, it, iu int32
	var iv, iw, ix, d1, iy, iz, cd, iA, iB, d2, d3, bh, ce, cf, cg, ch int32
	var iC, d4, d5, iD, iE, d6, iF, iG, iH, iI, iJ, iK, iL, au, iM, iN int32
	var iO, d7, iP, d8, x, iQ, d9, ea, eb, ec, ed, u, iR, ci, cj, ee int32
	var ck, ef, eg, aL, eh, cl, X, bi, iS, av, bj, bk, bl, ei, iT, ej int32
	var ek, aM, el, em, en, iU, eo, ep, eq, cm, er, iV, es, et, eu, ev int32
	var iW, ae, ew, ex, iX, cn, co, iY, iZ, i0, ey, aN, Y, i1, ez, cp int32
	var i2, eA, i3, i4, i5, i6, i7, aO, i8, i9, ja, jb, jc, af, ag, cq int32
	var cr, eB, jd, je, jf, jg, jh, ji, jj, cs, jk, eC, jl, ct, eD, jm int32
	var eE, jn, eF, eG, eH, bm, cu, cv, jo, eI, jp, jq, bn, jr, eJ, js int32
	var jt, eK, eL, ju, jv, jw, jx, jy, jz, aP, jA, jB, jC, eM, jD, eN int32
	var L, ah, cw, bo, ai, eO, jE, bp, jF, jG, jH, aw, jI, bq, jJ, cx int32
	var cy, jK, jL, aQ, jM, eP, ax, N, aj, eQ, I, jN, eR, jO, br, bs int32
	var J, jP, bt, cz, eS, eT, bu, bv, jQ, jR, jS, cA, jT, y, bw, Z int32
	var jU, bx, jV, cB, cC, jW, jX, by, jY, eU, ay, eV, cD, cE, jZ, eW int32
	var aa, bz, cF, eX, eY, eZ, e0, j0, bA, e1, j1, e2, e3, e, P, Q int32
	var z, B, C, D, j2, j3, aR, j4, j5, cG, j6, j7, j8, j9, ka, e4 int32
	var kb, kc, e5, e6, kd, ke, kf, kg, kh, ki, kj, e7, kk, kl, e8, km int32
	var bB, bC, kn, ko, e9, bD, kp, fa, kq, kr, fb, cH, ks, kt, ku, kv int32
	var kw, kx, ky, fc, kz, kA, kB, fd, kC, R, kD, kE, fe, cI, cJ, cK int32
	var kF, kG, kH, ff, cL, cM, S, kI, cN, kJ, bE, ak, az, kK, cO, cP int32
	var kL, kM, aA, kN, fg, cQ, kO, cR, fh, cS, fi, kP, bF, kQ, cT, kR int32
	var kS, fj, aS, kT, kU, kV, fk, fl, fm, fn, kW, fo, fp, K, cU, aT int32
	var ab, aB, aC, aD, T, aE, kX, kY, aU, kZ, k0, cV, k1, k2, k3, k4 int32
	var k5, fq, k6, k7, fr, fs, k8, k9, la, lb, lc, ld, le, ft, lf, lg int32
	var fu, lh, bG, bH, li, lj, fv, bI, lk, fw, ll, lm, fx, cW, ln, lo int32
	var lp, lq, lr, ls, lt, fy, lu, lv, lw, fz, lx, ac, ly, lz, lA, lB int32
	var lC, lD, fA, cX, aV, lE, lF, bJ, bK, lG, cY, lH, lI, lJ, lK, lL int32
	var aF, lM, lN, lO, lP, lQ, lR, cZ, ad, c0, bL, c1, fB, lS, lT, lU int32
	var lV, lW, lX, lY, c2, lZ, fC, bM, c3, l4, fD, l5, c4, fE, l6, c5 int32
	var c6, l7, fF, l8, l9, aW, U, ma, aG, mb, mc, md, fG, al, c7, c8 int32
	var me, fH, mf, aX, mg, c9, mh, fI, fJ, fK, fL, mi, mj, mk, ml, mm int32
	var mn, aH, mo, mp, mq, mr, ms, bN, bO, bP, aY, aZ, bQ, bR, bS, a0 int32
	var bT, mt, a1, mu, mv, mw, mx, my, a2, mz, mA, mB, mC, mD, da, a3 int32
	var fM, fN, fO, mE, mF, mG, mH, mI, mJ, mK, bU, mL, mM, fP, mN, am int32
	var db, mO, a4, mP, dc, fQ, mQ, dd, de, bV, fR, mR, bW, a5, mS, fS int32
	var mT, mU, df, mV, bX, fT, mW, bY, mX, mY, fU, mZ, fV, fW, m0, m1 int32
	var m2, m3, m4, m5, dg, dh, di, m6, m7, m8, m9, na, nb, a6, nc, nd int32
	var ne, nf, aI, dj, ng, dk, fX, nh, dl, bZ, fY, ni, h, i, j, k int32
	var l, n, o, p, q, r, s, t, nj, nk, nl, nm, nn, no, A, np int32
	var nq, nr int32
	var ns int64
	_, _, _ = hk, mY, m3
	E = 0
	fZ = m.G1
	if fZ == 2 {
		goto ac
	}
	c = l0
	f = l1
	F = l2
	d = l3
	a7 = E
	an = E
	dm = E
	ao = E
	G = E
	O = E
	H = E
	dn = E
	V = E
	ap = E
ad:
	gi = m.G1
	if gi == 2 {
		goto ae
	}
	g = E
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	b0 = dm
	aq = dn
ah:
	gr = m.G1
	dq = 0
	if base.B2i32(gr == dq)|base.B2i32(g == dq) != 0 {
		goto ai
	}
aj:
	hw = m.G1
	if hw == 0 {
		goto ak
	}
	aJ = b0
al:
	hy = m.G1
	if hy|aJ == 0 {
		ca = aJ
		bf = c + 16
		goto u
	}
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 1) != 0 {
		goto am
	}
	W = a7
an:
	h7 = m.G1
	if h7 == 0 {
		goto ao
	}
	b9 = aJ
ap:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(g == 2) != 0 {
		goto aq
	}
	dV = W
ar:
	ca = b9
	bf = dV
u:
	ic = m.G1
	if ic == 0 {
		goto as
	}
	aK = bf
	v = ca
at:
	id = m.G1
	if aK != 0 {
		goto au
	}
	dX = 1
av:
	if dX != 0 {
		goto aw
	}
	x = aK
ax:
	iQ = m.G1
	if iQ == 0 {
		goto ay
	}
	ec = an
	ed = ao
	u = ap
az:
	iR = m.G1
	if iR == 0 {
		goto aA
	}
	cl = ec
	X = ed
	bi = V
aB:
	iS = m.G1
	if iS == 0 {
		goto aC
	}
	cn = cl
	co = bi
aD:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(g == 4) != 0 {
		goto aE
	}
	ey = cn
aF:
	aN = co
	Y = ey
v:
	i1 = m.G1
	if i1 == 0 {
		goto aG
	}
	cp = O
aH:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(g == 5) != 0 {
		goto aI
	}
	eN = x
aJ:
	L = eN
	ah = Y
	cw = X
	bo = cp
	ai = aN
w:
	if L != 0 {
		goto aK
	}
	eO = 0
aL:
	jE = m.G1
	if jE != 0 {
		goto aM
	}
	bp = eO
aN:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(g == 6) != 0 {
		goto aO
	}
	aw = bp
aP:
	jI = m.G1
	if jI != 0 {
		goto aQ
	}
	bq = base.B2i32(F == 0)
aR:
	jJ = m.G1
	if jJ == 0 {
		goto aS
	}
	cy = bq
aT:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(g == 7) != 0 {
		goto aU
	}
aV:
	aQ = cy
x:
	jM = m.G1
	if jM == 0 {
		goto aW
	}
	ax = L
	N = ah
	aj = aw
	eQ = aQ
	I = ai
aX:
	jN = m.G1
	if jN == 0 {
		goto aY
	}
	br = G
	bs = eQ
	J = H
aZ:
	jP = m.G1
	if jP == 0 {
		goto a0
	}
	bu = br
	bv = bs
a1:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 8) != 0 {
		goto a2
	}
	cA = ax
a3:
	jT = m.G1
	if jT == 0 {
		e = cA
		P = N
		Q = aj
		z = bu
		B = bv
		C = J
		D = I
		goto c
	}
	y = cA
	bw = bu
	Z = bv
y:
	jU = m.G1
	if jU == 0 {
		goto a4
	}
	bx = aj
a5:
	jV = m.G1
	if jV == 0 {
		goto a6
	}
	cC = bx
a7:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 9) != 0 {
		goto a8
	}
a9:
	by = cC
z:
	jY = m.G1
	if jY == 0 {
		goto ba
	}
	aa = y
	bz = N
	cF = by
	eX = bw
	eY = Z
	eZ = J
	e0 = I
bb:
	j0 = m.G1
	if j0 == 0 {
		goto bc
	}
	e2 = eX
	e3 = eZ
bd:
	e = aa
	P = bz
	Q = cF
	z = e2
	B = eY
	C = e3
	D = e0
c:
	j2 = m.G1
	if j2 == 0 {
		goto be
	}
	aR = f
bf:
	j4 = m.G1
	if j4|aR == 0 {
		cL = aR
		cM = v
		S = c + 16
		goto A
	}
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(g == 10) != 0 {
		goto bg
	}
	R = v
bh:
	kD = m.G1
	if kD == 0 {
		goto bi
	}
	cK = aR
bj:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(g == 11) != 0 {
		goto bk
	}
	ff = P
bl:
	cL = cK
	cM = R
	S = ff
A:
	kI = m.G1
	if kI == 0 {
		goto bm
	}
	bE = cL
	ak = cM
	az = Q
bn:
	kK = m.G1
	if kK == 0 {
		goto bo
	}
	cP = bE
bp:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 12) != 0 {
		goto bq
	}
br:
	aA = cP
B:
	kN = m.G1
	if kN == 0 {
		goto bs
	}
	K = aA
	cU = e
	aT = S
	ab = ak
	aB = az
	aC = z
	aD = B
	T = C
	aE = D
C:
	kX = m.G1
	if kX == 0 {
		goto bt
	}
	aU = cU
bu:
	kZ = m.G1
	if kZ|aU == 0 {
		cX = aU
		aV = c + 16
		goto D
	}
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(g == 13) != 0 {
		goto bv
	}
	ac = aU
bw:
	ly = m.G1
	if ly == 0 {
		goto bx
	}
by:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(g == 14) != 0 {
		goto bz
	}
	fA = aT
bA:
	cX = ac
	aV = fA
D:
	lE = m.G1
	if lE == 0 {
		goto bB
	}
	bJ = d
	bK = cX
bC:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(g == 15) != 0 {
		goto bD
	}
bE:
	ms = m.G1
	if ms == 0 {
		goto bF
	}
bG:
	bN = K
	bO = bJ
	bP = bK
	aY = aV
	aZ = ab
	bQ = aB
	bR = aC
	bS = aD
	a0 = T
	bT = aE
j:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(g == 16) != 0 {
		goto bH
	}
bI:
	aI = aZ
	dj = a0
E:
	ng = m.G1
	if ng == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 56
	f3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(w)))
	f5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(w)+36))
	gd = *(*int32)(unsafe.Add(a, uint32(w)+40))
	ge = *(*int32)(unsafe.Add(a, uint32(w)+44))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+48))
	gg = *(*int32)(unsafe.Add(a, uint32(w)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = f4
	f = gh
	F = f5
	d = f6
	a7 = f7
	an = f8
	dm = f9
	ao = ga
	G = gb
	O = gc
	H = gd
	dn = ge
	V = gf
	ap = gg
	goto ad
a:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = t
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = s
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 56
	m.StepsLeft = b
	return 0
ae:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	g = gp
	goto af
ag:
	do = m.G0
	dp = do - 16
	m.G0 = dp
	b0 = do
	aq = dp
	goto ah
ai:
	gs = m.G1
	if gs == 2 {
		goto bK
	}
	ds = 0
	a8 = c
bL:
	gz = m.G1
	if gz == 2 {
		goto bM
	}
	b1 = E
bN:
	gG = m.G1
	if gG == 0 {
		goto bO
	}
	b2 = ds
bP:
	gI = m.G1
	du = 0
	if base.B2i32(gI == du)|base.B2i32(b1 == du) != 0 {
		goto bQ
	}
	ar = b2
bR:
	hg = m.G1
	if hg == 0 {
		goto bS
	}
bT:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(b1 == 1) != 0 {
		goto bU
	}
d:
	hv = m.G1
	if hv == 1 {
		h = f
		i = d
		j = a7
		k = an
		l = b0
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = 0
		goto a
	}
	goto aj
bK:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 8
	gw = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(dr)))
	gy = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ds = gy
	a8 = gx
	goto bL
F:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = dH
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a8
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = dG
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 8
	goto d
bM:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	b1 = gF
	goto bN
bO:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+1)))
	dt = gH & 64
	if dt != 0 {
		goto d
	}
	b2 = dt
	goto bP
bQ:
	b3 = 0
	gJ = m.G1
	if gJ == 2 {
		goto bV
	}
	dw = b3
	dx = b3
bW:
	gQ = m.G1
	if gQ == 2 {
		goto bX
	}
	dy = b3
bY:
	gX = m.G1
	if gX == 0 {
		goto bZ
	}
	a9 = dw
	ba = dx
b0:
	g0 = m.G1
	if g0 == 0 {
		goto b1
	}
	bb = a9
b2:
	g2 = m.G1
	dB = 0
	if base.B2i32(g2 == dB)|base.B2i32(dy == dB) != 0 {
		goto b3
	}
	dC = bb
b4:
	b4 = dC
G:
	g5 = m.G1
	if g5 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	hf = m.G1
	if hf == 1 {
		dG = b2
		dH = 0
		goto F
	}
	ar = dE
	goto bR
bV:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 8
	gN = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(dv)))
	gP = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	dw = gO
	dx = gP
	goto bW
b6:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bb
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = ba
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	dE = 0
	goto H
bX:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	dy = gW
	goto bY
bZ:
	gY = m.G0
	dz = gY - 16
	m.G0 = dz
	gZ = *(*int32)(unsafe.Add(a, _consts[122]))
	a9 = gZ
	ba = dz
	goto b0
b1:
	if a9 == 0 {
		goto b7
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[123]))
	if g1 == 0 {
		b4 = a9
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dA
	bb = dA
	goto b2
b7:
	b4 = 18715472
	goto G
b3:
	m.StepsLeft = b - 1
	g3 = Fn8833(m, bb)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto b6
	}
	dC = g3
	goto b4
b5:
	m.G0 = ba + 16
	dE = b4
	goto H
bS:
	if ar == 0 {
		goto I
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(ar+72))))
	if hh != 0 {
		goto I
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ar+73))))
	if hi != 1 {
		goto d
	}
I:
	goto bT
bU:
	m.StepsLeft = b - 1
	hk = Fn3361(m, a8, ar)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hl = m.G1
	if hl == dF {
		dG = ar
		dH = dF
		goto F
	}
	goto d
ak:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aJ = base.B2i32(hx&64 == 0)
	goto al
am:
	b5 = 0
	hA = m.G1
	if hA == 2 {
		goto b8
	}
	dK = b5
	dL = b5
b9:
	hH = m.G1
	if hH == 2 {
		goto ca
	}
	dM = b5
cb:
	hO = m.G1
	if hO == 0 {
		goto cc
	}
	bc = dK
	bd = dL
cd:
	hR = m.G1
	if hR == 0 {
		goto ce
	}
	be = bc
cf:
	hT = m.G1
	dP = 0
	if base.B2i32(hT == dP)|base.B2i32(dM == dP) != 0 {
		goto cg
	}
	dQ = be
ch:
	b6 = dQ
J:
	hW = m.G1
	if hW == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dT = 1
	h6 = m.G1
	if h6 == dT {
		h = f
		i = d
		j = a7
		k = an
		l = aJ
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = dT
		goto a
	}
	W = dS
	goto an
b8:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(dJ)))
	hG = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = hF
	dL = hG
	goto b9
cj:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = be
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = bd
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 8
	dS = 0
	goto K
ca:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dM = hN
	goto cb
cc:
	hP = m.G0
	dN = hP - 16
	m.G0 = dN
	hQ = *(*int32)(unsafe.Add(a, _consts[122]))
	bc = hQ
	bd = dN
	goto cd
ce:
	if bc == 0 {
		goto ck
	}
	hS = *(*int32)(unsafe.Add(a, _consts[123]))
	if hS == 0 {
		b6 = bc
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = dO
	be = dO
	goto cf
ck:
	b6 = 18715472
	goto J
cg:
	m.StepsLeft = b - 1
	hU = Fn8833(m, be)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cj
	}
	dQ = hU
	goto ch
ci:
	m.G0 = bd + 16
	dS = b6
	goto K
ao:
	h8 = base.B2i32(W == 0)
	if W == 0 {
		b8 = h8
		goto k
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(W+72))))
	if dU != 0 {
		b8 = dU
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(W+73))))
	if b7 != 0 {
		b8 = b7
		goto k
	}
	ca = b7
	bf = c + 16
	goto u
k:
	b9 = b8
	goto ap
aq:
	m.StepsLeft = b - 1
	ia = Fn3361(m, c, W)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = f
		i = d
		j = W
		k = an
		l = b9
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = 2
		goto a
	}
	dV = ia
	goto ar
as:
	dW = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	aK = dW
	v = dW
	goto at
au:
	dX = id
	goto av
aw:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(g == 3) != 0 {
		goto cl
	}
	d8 = aK
cm:
	x = d8
	goto ax
cl:
	as = 0
	ig = m.G1
	if ig == 2 {
		goto cn
	}
	cb = c
	bg = as
	cc = as
	dY = as
	dZ = as
	d0 = as
co:
	ir = m.G1
	if ir == 2 {
		goto cp
	}
	d1 = as
cq:
	iy = m.G1
	if iy == 0 {
		goto cr
	}
	bh = bg
	ce = cc
	cf = dY
	cg = dZ
	ch = d0
cs:
	iC = m.G1
	d4 = 0
	if base.B2i32(iC == d4)|base.B2i32(d1 == d4) != 0 {
		goto ct
	}
	d6 = bh
cu:
	iF = m.G1
	if iF == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	iP = m.G1
	if iP == 1 {
		h = f
		i = d
		j = aK
		k = an
		l = v
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = 3
		goto a
	}
	d8 = d7
	goto cm
cn:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 24
	ik = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(at)))
	im = *(*int32)(unsafe.Add(a, uint32(at)+4))
	in = *(*int32)(unsafe.Add(a, uint32(at)+8))
	io = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(at)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(at)+20))
	cb = il
	bg = im
	cc = in
	dY = iq
	dZ = io
	d0 = ip
	goto co
cw:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cb
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = cf
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 24
	d7 = 0
	goto L
cp:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	d1 = ix
	goto cq
cr:
	iz = m.G0
	cd = iz - 16
	m.G0 = cd
	iA = *(*int32)(unsafe.Add(a, _consts[124]))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA+bg&524287*20+17))))
	d2 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = d2
	if cc != 0 {
		goto cx
	}
	d3 = 53274
cy:
	bh = bg & -1610612737
	ce = d3
	cf = d2
	cg = cd
	ch = iB<<2 + 12
	goto cs
cx:
	d3 = 53530
	goto cy
ct:
	d5 = 1
	m.StepsLeft = b - 1
	iD = Fn4428(m, cf, cb, ce, bh, d5, ch)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == d5 {
		goto cw
	}
	d6 = iD
	goto cu
cv:
	m.G0 = cg + 16
	d7 = d6
	goto L
ay:
	d9 = 0
	ea = base.B2i32(x&3 != d9)
	eb = base.B2i32(x == d9)
	ec = eb
	ed = ea
	u = ea | eb
	goto az
aA:
	if u == 0 {
		goto cz
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ef = ck & 67108864
	if ef != 0 {
		L = x
		ah = ck
		cw = ef
		bo = O
		ai = V
		goto w
	}
	aL = ck
M:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aL
	eh = 0
	cl = base.B2i32(aL&67108864 == eh)
	X = aL
	bi = eh
	goto aB
cA:
	if ci&131072 != 0 {
		goto cB
	}
	eg = 1610612736
cC:
	aL = eg
	goto M
cz:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(ci&31 == 26)&base.B2i32(ci&127002 != 53274) != 0 {
		goto cA
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ee = cj & 67108864
	if ee != 0 {
		L = x
		ah = cj
		cw = ee
		bo = O
		ai = V
		goto w
	}
	aL = cj
	goto M
cB:
	eg = 1879048193
	goto cC
aC:
	if cl == 0 {
		aN = bi
		Y = X
		goto v
	}
	av = 0
	if 174 < uint32(f) {
		goto cD
	}
	bj = f
cE:
	bk = *(*int32)(unsafe.Add(a, _consts[124]))
	bl = bk + X&524287*20
	ei = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if ei == 0 {
		goto N
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if uint32(iT) < 10 {
		goto N
	}
	ej = *(*int32)(unsafe.Add(a, _consts[125]))
	ek = ej + ei<<4 - 16
	if ek == 0 {
		ae = av
		goto b
	}
	aM = ek
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bj != el {
		goto cG
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	ev = bk + iU&524287*20
cH:
	iW = base.I32_div_s(ev-bk, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = iW | X&2146959360
	ae = 1
b:
	ew = 0
	ex = base.B2i32(ae == ew)
	if ex == ew {
		goto cI
	}
	cn = ex
	co = 1
	goto aD
cD:
	bj = int32(uint32(f) >> 4)
	goto cE
N:
	eq = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	if eq == 524287 {
		ae = av
		goto b
	}
	cm = bl
	er = eq
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	if iV == bj {
		ev = cm
		goto cH
	}
	es = 524287
	et = bk + er&es*20
	eu = *(*int32)(unsafe.Add(a, uint32(et+12)))
	if eu != es {
		cm = et
		er = eu
		goto cJ
	}
	ae = av
	goto b
cK:
	ae = av
	goto b
O:
	ep = ej + eo<<4 - 16
	if ep != 0 {
		aM = ep
		goto cF
	}
	goto cK
cG:
	if uint32(bj) < uint32(el) {
		goto cL
	}
	en = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	if en != 0 {
		eo = en
		goto O
	}
	ae = av
	goto b
cL:
	em = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if em == 0 {
		ae = av
		goto b
	}
	eo = em
	goto O
cI:
	iX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aN = bi
	Y = iX
	goto v
aE:
	m.StepsLeft = b - 1
	iZ = Fn7374(m, x, f)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		h = f
		i = d
		j = x
		k = cn
		l = v
		n = X
		o = G
		p = O
		q = H
		r = co
		s = u
		t = 4
		goto a
	}
	ey = iZ
	goto aF
aG:
	ez = base.B2i32(Y&67108864 == 0)
	if Y&67108864 == 0 {
		ax = x
		N = Y
		aj = X
		eQ = ez
		I = aN
		goto aX
	}
	cp = ez
	goto aH
aI:
	eA = 0
	i3 = m.G1
	if i3 == 2 {
		goto cM
	}
	af = c
	ag = x
	cq = Y
	cr = 1
	eB = eA
cN:
	jd = m.G1
	if jd == 2 {
		goto cO
	}
	cs = eA
cP:
	jk = m.G1
	if jk == 0 {
		goto cQ
	}
	cu = cr
	cv = eB
cR:
	jo = m.G1
	eI = 0
	if base.B2i32(jo == eI)|base.B2i32(cs == eI) != 0 {
		goto cS
	}
	bn = af
cT:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(cs == 1) != 0 {
		goto cU
	}
cV:
	jt = m.G1
	if jt == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	jD = m.G1
	if jD == 1 {
		h = f
		i = d
		j = x
		k = Y
		l = v
		n = X
		o = G
		p = cp
		q = H
		r = aN
		s = u
		t = 5
		goto a
	}
	eN = eM
	goto aJ
cM:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 20
	i7 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	i9 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	af = i8
	ag = jc
	cq = i9
	cr = ja
	eB = jb
	goto cN
Q:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = eL
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = eK
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cv
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 20
	eM = 0
	goto P
cO:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	cs = jj
	goto cP
cQ:
	eC = 0
	if ag != 0 {
		goto cX
	}
	eF = eC
cY:
	eG = *(*int32)(unsafe.Add(a, uint32(af)))
	if eG&256 == 0 {
		bm = eC
		goto l
	}
	eH = 1
	if af == 0 {
		bm = eH
		goto l
	}
	if af&3 != 0 {
		bm = eH
		goto l
	}
	bm = base.B2i32(eG&30 != 2)
l:
	cu = cr + eF
	cv = bm
	goto cR
cX:
	jl = *(*int32)(unsafe.Add(a, _consts[124]))
	if ag&3 != 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ct&31 != 26 {
		goto m
	}
	if ct&127002 == 53274 {
		goto m
	}
	if ct&131072 != 0 {
		goto cZ
	}
	eD = 1610612736
c0:
	eE = eD
c1:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jl+eE&524287*20+16))))
	eF = jn
	goto cY
m:
	jm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	eE = jm
	goto c1
cZ:
	eD = 1879048193
	goto c0
cS:
	m.StepsLeft = b - 1
	jp = Fn4926(m, af, cq, cu, cv)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		eK = af
		eL = 0
		goto Q
	}
	bn = jp
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn8462(m, ag, 4645, bn, 0)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	js = m.G1
	if js == eJ {
		eK = bn
		eL = eJ
		goto Q
	}
	goto cV
cW:
	eM = bn
	goto P
aK:
	eO = L + 12
	goto aL
aM:
	bp = cw
	goto aN
aO:
	m.StepsLeft = b - 1
	jG = Fn7436(m, bp, f, F)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		h = f
		i = d
		j = L
		k = ah
		l = v
		n = bp
		o = G
		p = bo
		q = H
		r = ai
		s = u
		t = 6
		goto a
	}
	aw = jG
	goto aP
aQ:
	bq = bo
	goto aR
aS:
	if bq != 0 {
		aQ = bq
		goto x
	}
	cx = F & 3
	if cx != 0 {
		aQ = cx
		goto x
	}
	cy = cx
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4436(m, L, F)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		h = f
		i = d
		j = L
		k = ah
		l = v
		n = aw
		o = G
		p = cy
		q = H
		r = ai
		s = u
		t = 7
		goto a
	}
	goto aV
aW:
	if L != v {
		aa = L
		bz = ah
		cF = aw
		eX = G
		eY = aQ
		eZ = H
		e0 = ai
		goto bb
	}
	eP = base.B2i32(aw == 0)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eP)
	K = f
	cU = eP
	aT = ah
	ab = v
	aB = aw
	aC = G
	aD = aQ
	T = 255
	aE = ai
	goto C
aY:
	eR = *(*int32)(unsafe.Add(a, _consts[124]))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(eR+N&524287*20+16))))
	br = eR
	bs = base.B2i32(I == 0)
	J = jO - 1
	goto aZ
a0:
	if bs != 0 {
		y = ax
		bw = br
		Z = bs
		goto y
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(br+aj&524287*20+17))))
	cz = int32(uint32(aj)>>19) & 127
	eS = base.B2i32(uint32(bt) < uint32(cz))
	if uint32(bt) < uint32(cz) {
		goto c2
	}
	eT = bt
c3:
	if uint32(J&255) < uint32(eT) {
		y = ax
		bw = bt
		Z = eS
		goto y
	}
	bu = 1
	bv = eS
	goto a1
c2:
	eT = cz
	goto c3
a2:
	m.StepsLeft = b - 1
	jR = Fn8475(m, c, ax, aj, N, F)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		h = f
		i = d
		j = ax
		k = N
		l = v
		n = aj
		o = bu
		p = bv
		q = J
		r = I
		s = u
		t = 8
		goto a
	}
	cA = jR
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(y+J&255<<2+12))) = F
	bx = base.B2i32(F == 0)
	goto a5
a6:
	if bx != 0 {
		by = bx
		goto z
	}
	cB = F & 3
	if cB != 0 {
		by = cB
		goto z
	}
	cC = cB
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4436(m, y, F)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		h = f
		i = d
		j = y
		k = N
		l = v
		n = cC
		o = bw
		p = Z
		q = J
		r = I
		s = u
		t = 9
		goto a
	}
	goto a9
ba:
	eU = 0
	if I == eU {
		e = y
		P = N
		Q = by
		z = eU
		B = Z
		C = J
		D = I
		goto c
	}
	if u != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay&31 != 26 {
		goto n
	}
	if ay&127002 == 53274 {
		goto n
	}
	eV = 0
	cD = base.B2i32(N&268435456 == eV)
	if cD == eV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay & -131078
	e = y
	P = cD
	Q = ay
	z = 1
	B = Z
	C = J
	D = I
	goto c
n:
	cE = y + 8
	jZ = *(*int32)(unsafe.Add(a, uint32(cE)))
	eW = N&-1744306177 | jZ&1677197312
	*(*int32)(unsafe.Add(a, uint32(cE))) = eW
	e = y
	P = eW
	Q = cE
	z = 1
	B = Z
	C = J
	D = I
	goto c
c4:
	*(*int32)(unsafe.Add(a, uint32(y))) = ay | 131072
	e = y
	P = cD
	Q = ay
	z = 1
	B = Z
	C = J
	D = I
	goto c
bc:
	if aa == 0 {
		goto e
	}
	if aa&3 != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bA&31 != 26 {
		goto e
	}
	if bA&127002 == 53274 {
		goto e
	}
	if bz&268435456 != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA & -131078
R:
	e2 = base.B2i32(cF == 0)
	e3 = 255
	goto bd
e:
	e1 = aa + 8
	j1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = j1&1677197312 | bz&-1677197313
	goto R
c5:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA | 131072
	goto R
be:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if e == v {
		K = f
		cU = e
		aT = P
		ab = v
		aB = Q
		aC = z
		aD = B
		T = C
		aE = D
		goto C
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aR = base.B2i32(j3&64 == 0)
	goto bf
bg:
	cG = 0
	j6 = m.G1
	if j6 == 2 {
		goto c6
	}
	e5 = cG
	e6 = cG
c7:
	kd = m.G1
	if kd == 2 {
		goto c8
	}
	e7 = cG
c9:
	kk = m.G1
	if kk == 0 {
		goto da
	}
	bB = e5
	bC = e6
db:
	kn = m.G1
	if kn == 0 {
		goto dc
	}
	bD = bB
dd:
	kp = m.G1
	fa = 0
	if base.B2i32(kp == fa)|base.B2i32(e7 == fa) != 0 {
		goto de
	}
	fb = bD
df:
	cH = fb
S:
	ks = m.G1
	if ks == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	kC = m.G1
	if kC == 1 {
		h = aR
		i = d
		j = e
		k = P
		l = v
		n = Q
		o = z
		p = B
		q = C
		r = D
		s = u
		t = 10
		goto a
	}
	R = fd
	goto bh
c6:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 8
	ka = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(e4)))
	kc = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = kb
	e6 = kc
	goto c7
dh:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = 0
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bD
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = bC
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 8
	fd = 0
	goto T
c8:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	e7 = kj
	goto c9
da:
	kl = m.G0
	e8 = kl - 16
	m.G0 = e8
	km = *(*int32)(unsafe.Add(a, _consts[122]))
	bB = km
	bC = e8
	goto db
dc:
	if bB == 0 {
		goto di
	}
	ko = *(*int32)(unsafe.Add(a, _consts[123]))
	if ko == 0 {
		cH = bB
		goto S
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = e9
	bD = e9
	goto dd
di:
	cH = 18715472
	goto S
de:
	m.StepsLeft = b - 1
	kq = Fn8833(m, bD)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto dh
	}
	fb = kq
	goto df
dg:
	m.G0 = bC + 16
	fd = cH
	goto T
bi:
	kE = base.B2i32(R == 0)
	if R == 0 {
		cJ = kE
		goto o
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(R+72))))
	if fe != 0 {
		cJ = fe
		goto o
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(R+73))))
	if cI != 0 {
		cJ = cI
		goto o
	}
	cL = cI
	cM = R
	S = c + 16
	goto A
o:
	cK = cJ
	goto bj
bk:
	m.StepsLeft = b - 1
	kG = Fn3361(m, c, R)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		h = cK
		i = d
		j = e
		k = P
		l = R
		n = Q
		o = z
		p = B
		q = C
		r = D
		s = u
		t = 11
		goto a
	}
	ff = kG
	goto bl
bm:
	cN = S + 8
	kJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = e
	bE = base.B2i32(e == 0)
	ak = kJ
	az = cN
	goto bn
bo:
	if bE != 0 {
		aA = bE
		goto B
	}
	cO = e & 3
	if cO != 0 {
		aA = cO
		goto B
	}
	cP = cO
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn4436(m, c, e)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		h = cP
		i = d
		j = e
		k = S
		l = ak
		n = az
		o = z
		p = B
		q = C
		r = D
		s = u
		t = 12
		goto a
	}
	goto br
bs:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(S+12))) = fg
	if ak == fg {
		goto dj
	}
	if e == ak {
		goto dk
	}
	cQ = 0
	kO = m.G0
	cR = kO - 16
	m.G0 = cR
	fh = *(*int32)(unsafe.Add(a, _consts[93]))
	if fh == cQ {
		goto dl
	}
	bF = fh
dm:
	if bF != 0 {
		goto dn
	}
do:
	cT = bF
U:
	m.StepsLeft = b - 1
	kR = Fn4417(m, cT)
	a = m.M
	b = m.StepsLeft
	fj = kR
dp:
	aS = *(*int32)(unsafe.Add(a, uint32(ak&-65536)))
	kT = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if kT != 0 {
		goto dq
	}
dr:
	ns = *(*int64)(unsafe.Add(a, uint32(aS+8)))
	kV = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	fk = base.I32_wrap_i64(int64(uint64(ns*base.I64_extend_i32_u(ak-kV)) >> 48))
	fl = int32(1) << (uint(fk) % 32)
	fm = aS + int32(uint32(fk)>>3)&8188 + 1596
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fl&fn == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn & int32(int64(fl)^int64(int32(-1)))
	kW = *(*int32)(unsafe.Add(a, uint32(aS+36)))
	fo = kW + 512
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp - 1
p:
	m.G0 = cR + 16
	bN = aA
	bO = d
	bP = e
	aY = S
	aZ = e
	bQ = az
	bR = z
	bS = B
	a0 = C
	bT = D
	goto j
dj:
	bN = aA
	bO = d
	bP = e
	aY = S
	aZ = e
	bQ = az
	bR = z
	bS = B
	a0 = C
	bT = D
	goto j
dk:
	bN = aA
	bO = d
	bP = e
	aY = S
	aZ = e
	bQ = az
	bR = z
	bS = B
	a0 = C
	bT = D
	goto j
ds:
	kS = *(*int32)(unsafe.Add(a, uint32(bF+328)))
	fj = kS
	goto dp
dl:
	cS = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = cS
	if cS == 0 {
		cT = cQ
		goto U
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cS+28)))
	if fi == 0 {
		cT = cQ
		goto U
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fi+12)))
	bF = kP
	goto dm
dn:
	kQ = *(*int32)(unsafe.Add(a, _consts[94]))
	if kQ == 0 {
		goto ds
	}
	goto do
dq:
	kU = *(*int32)(unsafe.Add(a, uint32(aS+36)))
	if kU != fj {
		goto p
	}
	goto dr
bt:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aU = base.B2i32(kY&64 == 0)
	goto bu
bv:
	cV = 0
	k1 = m.G1
	if k1 == 2 {
		goto dt
	}
	fr = cV
	fs = cV
du:
	k8 = m.G1
	if k8 == 2 {
		goto dv
	}
	ft = cV
dw:
	lf = m.G1
	if lf == 0 {
		goto dx
	}
	bG = fr
	bH = fs
dy:
	li = m.G1
	if li == 0 {
		goto dz
	}
	bI = bG
dA:
	lk = m.G1
	fw = 0
	if base.B2i32(lk == fw)|base.B2i32(ft == fw) != 0 {
		goto dB
	}
	fx = bI
dC:
	cW = fx
V:
	ln = m.G1
	if ln == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	lx = m.G1
	if lx == 1 {
		h = K
		i = d
		j = aU
		k = aT
		l = ab
		n = aB
		o = aC
		p = aD
		q = T
		r = aE
		s = u
		t = 13
		goto a
	}
	ac = fz
	goto bw
dt:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 8
	k5 = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(fq)))
	k7 = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = k6
	fs = k7
	goto du
dE:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = 0
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bI
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = bH
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 8
	fz = 0
	goto W
dv:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	ft = le
	goto dw
dx:
	lg = m.G0
	fu = lg - 16
	m.G0 = fu
	lh = *(*int32)(unsafe.Add(a, _consts[122]))
	bG = lh
	bH = fu
	goto dy
dz:
	if bG == 0 {
		goto dF
	}
	lj = *(*int32)(unsafe.Add(a, _consts[123]))
	if lj == 0 {
		cW = bG
		goto V
	}
	fv = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fv
	bI = fv
	goto dA
dF:
	cW = 18715472
	goto V
dB:
	m.StepsLeft = b - 1
	ll = Fn8833(m, bI)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		goto dE
	}
	fx = ll
	goto dC
dD:
	m.G0 = bH + 16
	fz = cW
	goto W
bx:
	if ac == 0 {
		goto X
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if lz != 0 {
		goto X
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if lA == 0 {
		cX = ac
		aV = c + 16
		goto D
	}
X:
	goto by
bz:
	m.StepsLeft = b - 1
	lC = Fn3361(m, c, ac)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		h = K
		i = d
		j = ac
		k = aT
		l = ab
		n = aB
		o = aC
		p = aD
		q = T
		r = aE
		s = u
		t = 14
		goto a
	}
	fA = lC
	goto bA
bB:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bJ = lF
	bK = T & 255
	goto bC
bD:
	cY = 0
	lH = m.G1
	if lH == 2 {
		goto dG
	}
	cZ = c
	ad = aV
	c0 = K
	bL = bK
	c1 = F
	fB = cY
dH:
	lS = m.G1
	if lS == 2 {
		goto dI
	}
	c2 = cY
dJ:
	lZ = m.G1
	if lZ == 0 {
		goto dK
	}
	bM = fB
	c3 = cY
dL:
	l4 = m.G1
	if l4 == 0 {
		goto dM
	}
	fD = c3
dN:
	l5 = m.G1
	if l5 == 0 {
		goto dO
	}
	c5 = c0
	c6 = c1
dP:
	l7 = m.G1
	fF = 0
	if base.B2i32(l7 == fF)|base.B2i32(c2 == fF) != 0 {
		goto dQ
	}
dR:
	l9 = m.G1
	if l9 == 0 {
		goto f
	}
	aW = c5
	U = c6
dS:
	ma = m.G1
	if ma == 0 {
		goto dT
	}
	c7 = ad
	c8 = U
dU:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(c2 == 1) != 0 {
		goto dV
	}
dW:
	aX = c7
g:
	mg = m.G1
	if mg == 0 {
		goto f
	}
	c9 = aX
Y:
	mh = m.G1
	if mh == 0 {
		goto dX
	}
f:
	mr = m.G1
	if mr == 1 {
		h = K
		i = bJ
		j = bK
		k = aV
		l = ab
		n = aB
		o = aC
		p = aD
		q = T
		r = aE
		s = u
		t = 15
		goto a
	}
	goto bE
dG:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 24
	lL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = *(*int32)(unsafe.Add(a, uint32(aF)))
	lN = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	cZ = lM
	ad = lN
	c0 = lO
	bL = lP
	c1 = lQ
	fB = lR
	goto dH
Z:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = fL
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = fK
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = bM
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 24
	goto f
dI:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	c2 = lY
	goto dJ
dK:
	fC = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	bM = fC
	c3 = base.B2i32(fC == 0)
	goto dL
dM:
	if c3 != 0 {
		aX = ad
		goto g
	}
	fD = base.B2i32(bL == 255)
	goto dN
dO:
	if bJ|fD == 0 {
		aW = c0
		U = c1
		goto dS
	}
	c4 = ad + 12
	fE = *(*int32)(unsafe.Add(a, uint32(c4)))
	l6 = base.B2i32(fE == 0)
	if fE == 0 {
		aX = ad
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = l6
	c6 = c4
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn8442(m, cZ, ad)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		fI = ad
		fJ = c5
		fK = c6
		fL = 0
		goto Z
	}
	goto dR
dT:
	aG = bM + bL<<2 + 12
	if U == 0 {
		al = U
		goto q
	}
	if U&3 != 0 {
		al = U
		goto q
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if mb&1 != 0 {
		al = U
		goto q
	}
	if aW == 0 {
		c9 = aG
		goto Y
	}
	m.StepsLeft = b - 1
	mc = Fn7922(m, aW)
	a = m.M
	b = m.StepsLeft
	if mc != 0 {
		c9 = aG
		goto Y
	}
	m.StepsLeft = b - 1
	md = Fn7921(m, aW)
	a = m.M
	b = m.StepsLeft
	if md != 0 {
		goto dY
	}
	fG = U
dZ:
	al = fG
q:
	*(*int32)(unsafe.Add(a, uint32(aG))) = al
	if al == 0 {
		aX = aG
		goto g
	}
	if al&3 != 0 {
		aX = aG
		goto g
	}
	c7 = aG
	c8 = al
	goto dU
dY:
	fG = 18
	goto dZ
dV:
	m.StepsLeft = b - 1
	Fn4436(m, bM, c8)
	a = m.M
	b = m.StepsLeft
	fH = 1
	mf = m.G1
	if mf == fH {
		fI = c7
		fJ = aW
		fK = c8
		fL = fH
		goto Z
	}
	goto dW
dX:
	*(*int32)(unsafe.Add(a, uint32(c9))) = 18
	goto f
bF:
	if base.B2i32(K&14 == 2)&base.B2i32(174 < uint32(K)) != 0 {
		aI = ab
		dj = T
		goto E
	}
	if base.B2i32(K&14 == 12)&base.B2i32(174 < uint32(K)) != 0 {
		aI = ab
		dj = T
		goto E
	}
	goto bG
bH:
	a1 = 0
	mu = m.G1
	if mu == 2 {
		goto d0
	}
	da = c
	a3 = aY
	fM = a1
	fN = a1
	fO = a1
d1:
	mE = m.G1
	if mE == 2 {
		goto d2
	}
	bU = a1
d3:
	mL = m.G1
	if mL == 0 {
		goto d4
	}
	am = fM
	db = fN
d5:
	mO = m.G1
	if mO == 0 {
		goto d6
	}
	de = db
	bV = fO
	fR = a1
d7:
	mR = m.G1
	if mR == 0 {
		goto d8
	}
	bW = de
	a5 = bV
d9:
	mS = m.G1
	fS = 0
	if base.B2i32(mS == fS)|base.B2i32(bU == fS) != 0 {
		goto ea
	}
	df = bW
eb:
	mV = m.G1
	if mV == 0 {
		fV = df
		fW = a5
		goto ec
	}
	bX = df
	fT = a5
ed:
	mW = m.G1
	if mW != 0 {
		goto ee
	}
	bY = am + 15
ef:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(bU == 1) != 0 {
		goto eg
	}
eh:
	fV = bX
	fW = bY
ec:
	m0 = m.G1
	if m0 == 0 {
		goto ei
	}
ej:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(bU == 2) != 0 {
		goto ek
	}
h:
	m5 = m.G1
	if m5 == 0 {
		goto el
	}
aa:
	nf = m.G1
	if nf == 1 {
		h = bN
		i = bO
		j = bP
		k = aY
		l = aZ
		n = bQ
		o = bR
		p = bS
		q = a0
		r = bT
		s = u
		t = 16
		goto a
	}
	goto bI
d0:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 20
	my = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(a2)))
	mA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	da = mz
	a3 = mA
	fM = mD
	fN = mB
	fO = mC
	goto d1
r:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = di
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	nb = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = da
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = am
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 20
	goto aa
d2:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	bU = mK
	goto d3
d4:
	mM = m.G0
	fP = mM - 16
	m.G0 = fP
	mN = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	am = fP
	db = mN
	goto d5
d6:
	if db != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if a4 == 0 {
		goto h
	}
	mP = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+15)) = uint8(mP)
	if a4&3 != 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if dc&31 != 26 {
		goto s
	}
	if dc&127002 == 53274 {
		goto s
	}
	if dc&131072 != 0 {
		goto em
	}
	fQ = 1610612736
en:
	dd = fQ
eo:
	de = dd
	bV = a4
	fR = base.B2i32(dd&67108864 == 0)
	goto d7
s:
	mQ = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	dd = mQ
	goto eo
em:
	fQ = 1879048193
	goto en
d8:
	if fR != 0 {
		bX = de
		fT = bV
		goto ed
	}
	bW = bV + 12
	a5 = am + 15
	goto d9
ea:
	m.StepsLeft = b - 1
	mT = Fn7449(m, bW, 4643, a5)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		dg = bW
		dh = a5
		di = 0
		goto r
	}
	df = mT
	goto eb
ee:
	bY = fT
	goto ef
eg:
	m.StepsLeft = b - 1
	mY = Fn7381(m, bX, 4644, bY)
	a = m.M
	b = m.StepsLeft
	fU = 1
	mZ = m.G1
	if mZ == fU {
		dg = bX
		dh = bY
		di = fU
		goto r
	}
	goto eh
ei:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+15)))
	if m1 != 1 {
		goto h
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	m3 = Fn8439(m, da, a3)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		dg = fV
		dh = fW
		di = 2
		goto r
	}
	goto h
el:
	m.G0 = am + 16
	goto aa
bJ:
	if aI == 0 {
		goto i
	}
	if aI&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dk&31 != 26 {
		goto i
	}
	if dk&127002 == 53274 {
		goto i
	}
	if dk&131072 != 0 {
		goto ep
	}
	fX = 1610612736
eq:
	dl = fX
er:
	if c&3 != 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ&31 != 26 {
		goto t
	}
	if bZ&127002 == 53274 {
		goto t
	}
	if dl&268435456 != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ & -131078
ab:
	m.G0 = aq + 16
	m.StepsLeft = b
	return dj & 255
i:
	nh = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	dl = nh
	goto er
ep:
	fX = 1879048193
	goto eq
t:
	fY = c + 8
	ni = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ni&1677197312 | dl&-1677197313
	goto ab
es:
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ | 131072
	goto ab
}
func Fn9205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var X, be, bf, bg, bh, bi, t, bj, bk, bl, u, b, v, bm, bn, bo int32
	var bp, bq, br, bs, w, bt, bu, k, bv, bw, Y, bx, by, x, bz, bA int32
	var y, bB, bC, Z, bD, z, bE, bF, bG, bH, bI, aa, ab, l, bJ, ac int32
	var bK, bL, ad, bM, ae, bN, af, ag, bO, ah, bP, ai, bQ, A, n, o int32
	var bR, B, aj, bS, C, ak, al, D, bT, bU, E, am, g, bV, bW, bX int32
	var bY, bZ, an, b0, b1, b2, b3, ao, b4, b5, b6, b7, ap, h, F, aq int32
	var G, b8, b9, H, ar, as, at, p, ca, cb, cc, cd, ce, cf, cg, au int32
	var av, ch, aw, ci, ax, cj, ay, ck, az, cl, aA, cm, aB, I, cn, co int32
	var aC, cp, aD, q, aE, cq, cr, cs, aF, ct, aG, cu, aH, cv, aI, J int32
	var cw, cx, aJ, r, cy, cz, aK, cA, aL, cB, K, aM, f, cC, L, cD int32
	var aN, aO, aP, N, cE, aQ, O, aR, s, aS, aT, cF, cG, cH, P, aU int32
	var Q, cI, aV, aW, cJ, cK, cL, cM, cN, cO, cP, aX, cQ, cR, cS, cT int32
	var cU, cV, cW, aY, cX, cY, i, R, cZ, aZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a0, c8, c9, da, db, dc, dd, de, S, df, a1, dg, dh, di int32
	var dj, dk, dl, dm, a2, dn, do, dp, dq, dr, ds, dt, a3, du, dv, j int32
	var T, dw, a4, dx, dy, dz, dA, dB, dC, dD, dE, a5, dF, dG, dH, dI int32
	var dJ, a6, dK, dL, U, V, dM, a7, a8, dN, a9, dO, ba, dP, c, dQ int32
	var bb, e, dR, bc, bd, dS, dT, dU, dV, dW, dX, W, dY, dZ, d0 int32
	_, _ = c0, dx
	X = 0
	be = m.G1
	if be == 2 {
		goto t
	}
	u = l0
	b = l1
	v = X
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	w = X
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	k = u
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	Q = k
A:
	cI = m.G1
	aV = 0
	if base.B2i32(cI == aV)|base.B2i32(w == aV) != 0 {
		goto B
	}
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	S = Q
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(w == 1) != 0 {
		goto F
	}
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	U = S
	V = v
j:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	c = U
a:
	dQ = m.G1
	if dQ != 0 {
		goto J
	}
	bb = 0
K:
	e = bb
b:
	dR = m.G1
	if dR == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = bj
	b = bk
	v = bl
	goto u
k:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bd
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	m.StepsLeft = d
	return 0
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	w = bs
	goto w
x:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	k = bu
	goto y
z:
	switch k {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	default:
		S = k
		goto E
	}
Z:
	Q = bw
	goto A
Y:
	K = 1
	if l2 <= 0 {
		c = K
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = base.I32_extend8_s(aM)
	if 0 <= f {
		e = K
		goto b
	}
	if aM&127 == 0 {
		e = K
		goto b
	}
	cC = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cC
		goto a
	}
	L = f + 95
	if uint32(L&255) <= 8 {
		goto aa
	}
	if uint32((f+80)&255) <= 71 {
		goto ab
	}
	if uint32((f+127)&255) <= 31 {
		goto ac
	}
	N = f + 86
	if 84 < uint32(N&255) {
		s = N
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aQ = N
	O = cE
ad:
	aR = 2
	if base.I32_extend8_s(O) < -95 {
		e = aR
		goto b
	}
	if uint32((O+-64)&255) < 63 {
		e = aR
		goto b
	}
	s = aQ
e:
	if f&-2 == -88 {
		goto ae
	}
af:
	if 5 < uint32(s&255) {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 94 <= uint32((cF+95)&255) {
		goto l
	}
	m.StepsLeft = d
	return 2
X:
	aI = 1
	if l2 <= 0 {
		c = aI
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= J {
		e = aI
		goto b
	}
	cw = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cw
		goto a
	}
	cx = base.B2i32(uint32((J+1)&255) < 130)
	if uint32((J+1)&255) < 130 {
		c = cx
		goto a
	}
	aJ = 2
	r = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if r < -1 {
		e = aJ
		goto b
	}
	if uint32((r+-64)&255) < 63 {
		e = aJ
		goto b
	}
	cy = base.B2i32(uint32(l2) < 4)
	if uint32(l2) < 4 {
		c = cy
		goto a
	}
	cz = base.B2i32(uint32((r-58)&255) < 246)
	if uint32((r-58)&255) < 246 {
		c = cz
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cA = base.B2i32(125 < uint32((aK+127)&255))
	if 125 < uint32((aK+127)&255) {
		c = cA
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cB = base.B2i32(10 <= uint32((aL-48)&255))
	if 10 <= uint32((aL-48)&255) {
		c = cB
		goto a
	}
	m.StepsLeft = d
	return 4
W:
	aD = 1
	if l2 <= 0 {
		c = aD
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= q {
		e = aD
		goto b
	}
	if l2 == 1 {
		goto m
	}
	if 93 < uint32((q+95)&255) {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cq = base.B2i32(94 <= uint32((aE+95)&255))
	if 94 <= uint32((aE+95)&255) {
		c = cq
		goto a
	}
	m.StepsLeft = d
	return 2
V:
	aB = 1
	if l2 <= 0 {
		c = aB
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= I {
		e = aB
		goto b
	}
	cn = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cn
		goto a
	}
	co = base.B2i32(93 < uint32((I+95)&255))
	if 93 < uint32((I+95)&255) {
		c = co
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cp = base.B2i32(94 <= uint32((aC+95)&255))
	if 94 <= uint32((aC+95)&255) {
		c = cp
		goto a
	}
	m.StepsLeft = d
	return 2
U:
	as = 1
	if l2 <= 0 {
		c = as
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.I32_extend8_s(at)
	if 0 <= p {
		e = as
		goto b
	}
	if l2 == 1 {
		goto f
	}
	if 14 < uint32((p+127)&255) {
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(ca) <= 159 {
		goto f
	}
	m.StepsLeft = d
	return 2
T:
	F = 1
	if l2 <= 0 {
		c = F
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.I32_extend8_s(aq)
	if 0 <= G {
		e = F
		goto b
	}
	if aq&127 == 0 {
		e = F
		goto b
	}
	b8 = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = b8
		goto a
	}
	b9 = base.B2i32(125 < uint32((G+127)&255))
	if 125 < uint32((G+127)&255) {
		c = b9
		goto a
	}
	H = 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32((ar+127)&255) < 126 {
		e = H
		goto b
	}
	if 26 <= uint32((ar&-33-65)&255) {
		c = H
		goto a
	}
	e = H
	goto b
S:
	if l2 <= 0 {
		goto c
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= g {
		ap = 1
		goto n
	}
	if l2 == 1 {
		goto g
	}
	if 29 < uint32((g+62)&255) {
		goto g
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -64 <= bV {
		goto g
	}
	h = 2
d:
	m.StepsLeft = d
	return h
R:
	al = 1
	if l2 <= 0 {
		c = al
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= D {
		e = al
		goto b
	}
	bT = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = bT
		goto a
	}
	bU = base.B2i32(uint32((D+1)&255) < 162)
	if uint32((D+1)&255) < 162 {
		c = bU
		goto a
	}
	E = 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32((am+-64)&255) < 63 {
		e = E
		goto b
	}
	if 94 <= uint32((am+95)&255) {
		c = E
		goto a
	}
	e = E
	goto b
Q:
	A = 1
	if l2 <= 0 {
		c = A
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		e = A
		goto b
	}
	if uint32((n+95)&255) < 63 {
		e = A
		goto b
	}
	bR = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = bR
		goto a
	}
	if uint32((o+127)&255) <= 30 {
		goto ag
	}
	bS = base.B2i32(28 < uint32((o+32)&255))
	if 28 < uint32((o+32)&255) {
		U = bS
		V = n
		goto j
	}
	C = 2
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if ak < -3 {
		e = C
		goto b
	}
	if 63 <= uint32((ak+-64)&255) {
		c = C
		goto a
	}
	e = C
	goto b
P:
	aa = 1
	if l2 <= 0 {
		c = aa
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = base.I32_extend8_s(ab)
	if 0 <= l {
		e = aa
		goto b
	}
	bJ = base.B2i32(l2 == 1)
	if l2 == 1 {
		goto o
	}
	if l != -114 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bK = base.B2i32(94 <= uint32((ac+95)&255))
	if 94 <= uint32((ac+95)&255) {
		c = bK
		goto a
	}
	m.StepsLeft = d
	return 2
M:
	m.StepsLeft = d
	return base.B2i32(0 < l2)
N:
	bH = base.B2i32(l2 <= 0)
	if l2 <= 0 {
		c = bH
		goto a
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = d
	return base.B2i32(0 <= bI)
O:
	bw = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Z
	}
	Y = 0
	if l2 == Y {
		e = Y
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[127]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[128]))))
	if x == 0 {
		goto ah
	}
	if l2 == 1 {
		c = x
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[127]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(bA+x<<4)+uint32(_consts[128]))))
	if y == 0 {
		goto ai
	}
	if l2 == 2 {
		c = y
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[127]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bC+y<<4)+uint32(_consts[128]))))
	if Z == 0 {
		goto aj
	}
	bD = base.B2i32(l2 == 3)
	if l2 == 3 {
		c = bD
		goto a
	}
	z = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[127]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Z<<(uint(z)%32))+uint32(_consts[128]))))
	if bG != 0 {
		c = z
		goto a
	}
	e = z
	goto b
ah:
	m.StepsLeft = d
	return 1
ai:
	m.StepsLeft = d
	return 2
aj:
	m.StepsLeft = d
	return 3
o:
	if l2 == 1 {
		c = bJ
		goto a
	}
	if uint32((l+95)&255) <= 93 {
		goto ak
	}
	if uint32(l2) < 3 {
		goto h
	}
	if l != -113 {
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bM = base.B2i32(93 < uint32((ad+95)&255))
	if 93 < uint32((ad+95)&255) {
		c = bM
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	bN = base.B2i32(94 <= uint32((ae+95)&255))
	if 94 <= uint32((ae+95)&255) {
		c = bN
		goto a
	}
	m.StepsLeft = d
	return 3
h:
	af = ab - 163
	switch af {
	case 0:
		goto al
	default:
		c = af
		goto a
	case 3:
		goto am
	case 4:
		goto an
	}
ak:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 94 <= uint32((bL+95)&255) {
		goto h
	}
	m.StepsLeft = d
	return 2
an:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bQ = base.B2i32(33 <= uint32((ai+95)&255))
	if 33 <= uint32((ai+95)&255) {
		c = bQ
		goto a
	}
	m.StepsLeft = d
	return 2
am:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bP = base.B2i32(24 <= uint32((ah+95)&255))
	if 24 <= uint32((ah+95)&255) {
		c = bP
		goto a
	}
	m.StepsLeft = d
	return 2
al:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bO = base.B2i32(26 <= uint32((ag+63)&255))
	if 26 <= uint32((ag+63)&255) {
		c = bO
		goto a
	}
	m.StepsLeft = d
	return 2
ag:
	B = 2
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aj < -3 {
		e = B
		goto b
	}
	if uint32((aj+-64)&255) < 63 {
		e = B
		goto b
	}
	U = B
	V = n
	goto j
n:
	h = ap
	goto d
c:
	ap = 0
	goto n
g:
	if uint32(l2) < 3 {
		goto c
	}
	if g == -32 {
		goto ao
	}
	if uint32((g+31)&255) <= 11 {
		goto ap
	}
	if g != -19 {
		goto i
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -97 < an {
		goto p
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= b0 {
		goto p
	}
	h = 3
	goto d
ao:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if bW&224 != 160 {
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= bX {
		goto c
	}
	h = 3
	goto d
q:
	if ao&240 != 160 {
		goto c
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < b4 {
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if b5 != 237 {
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if b6&240 != 176 {
		goto c
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	if -64 <= b7 {
		goto c
	}
	h = 6
	goto d
p:
	if uint32(l2) < 6 {
		goto c
	}
	ao = an
	goto q
i:
	if g&-2 == -18 {
		goto aq
	}
	if uint32(l2) < 6 {
		goto c
	}
	if g != -19 {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ao = b3
	goto q
ap:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < bY {
		goto i
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= bZ {
		goto i
	}
	h = 3
	goto d
aq:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < b1 {
		goto c
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= b2 {
		goto c
	}
	h = 3
	goto d
f:
	cb = base.B2i32(uint32(l2) < 3)
	if uint32(l2) < 3 {
		c = cb
		goto a
	}
	if 9 < uint32((p+112)&255) {
		goto r
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(cc) < 160 {
		goto r
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if !(uint32(cd) <= 159) {
		m.StepsLeft = d
		return 3
	}
r:
	if p&-2 != -102 {
		goto s
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if ce&240 != 224 {
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if !(uint32(cf) <= 159) {
		m.StepsLeft = d
		return 3
	}
s:
	cg = base.B2i32(l2 == 3)
	if l2 == 3 {
		c = cg
		goto a
	}
	au = at - 156
	switch au {
	case 0:
		goto ar
	case 1:
	default:
		c = au
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ck = base.B2i32(9 < uint32((ay+11)&255))
	if 9 < uint32((ay+11)&255) {
		c = ck
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cl = base.B2i32(uint32(az) < 160)
	if uint32(az) < 160 {
		c = cl
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cm = base.B2i32(uint32(aA) <= 159)
	if uint32(aA) <= 159 {
		c = cm
		goto a
	}
	m.StepsLeft = d
	return 4
ar:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ch = base.B2i32(4 < uint32((av+16)&255))
	if 4 < uint32((av+16)&255) {
		c = ch
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	ci = base.B2i32(uint32(aw) < 160)
	if uint32(aw) < 160 {
		c = ci
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cj = base.B2i32(uint32(ax) <= 159)
	if uint32(ax) <= 159 {
		c = cj
		goto a
	}
	m.StepsLeft = d
	return 4
m:
	cr = base.B2i32(uint32(l2) < 4)
	if uint32(l2) < 4 {
		c = cr
		goto a
	}
	cs = base.B2i32(q != -114)
	if q != -114 {
		c = cs
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ct = base.B2i32(15 < uint32((aF+95)&255))
	if 15 < uint32((aF+95)&255) {
		c = ct
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cu = base.B2i32(93 < uint32((aG+95)&255))
	if 93 < uint32((aG+95)&255) {
		c = cu
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cv = base.B2i32(94 <= uint32((aH+95)&255))
	if 94 <= uint32((aH+95)&255) {
		c = cv
		goto a
	}
	m.StepsLeft = d
	return 4
aa:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(uint32((cD+95)&255) < 94) {
		s = f + 86
		goto e
	}
	m.StepsLeft = d
	return 2
ab:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(uint32((aN+95)&255) < 94) {
		aQ = f + 86
		O = aN
		goto ad
	}
	m.StepsLeft = d
	return 2
ac:
	aO = 2
	aP = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aP < -1 {
		e = aO
		goto b
	}
	if uint32((aP+-64)&255) < 63 {
		e = aO
		goto b
	}
	s = f + 86
	goto e
ae:
	aS = 2
	aT = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aT < -95 {
		e = aS
		goto b
	}
	if uint32((aT+-64)&255) < 63 {
		e = aS
		goto b
	}
	goto af
l:
	if 6 < uint32((f+8)&255) {
		goto as
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(94 <= uint32((cG+95)&255)) {
		m.StepsLeft = d
		return 2
	}
as:
	cH = base.B2i32(6 < uint32(L&255))
	if 6 < uint32(L&255) {
		c = cH
		goto a
	}
	P = 2
	aU = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aU < -95 {
		e = P
		goto b
	}
	if uint32((aU+-64)&255) < 63 {
		e = P
		goto b
	}
	c = P
	goto a
B:
	aW = 0
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	aX = aW
au:
	cQ = m.G1
	if cQ == 2 {
		goto av
	}
	aY = aW
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	R = aX
ay:
	cZ = m.G1
	aZ = 0
	if base.B2i32(cZ == aZ)|base.B2i32(aY == aZ) != 0 {
		goto az
	}
aA:
	c2 = m.G1
	if c2 == 0 {
		goto aB
	}
aC:
	dd = m.G1
	if dd == 1 {
		bc = Q
		bd = 0
		goto k
	}
	goto C
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aX = cP
	goto au
aD:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a0
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = R
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + a0
	goto aC
av:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aY = cW
	goto aw
ax:
	cY = m.G0
	i = cY - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 365
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16855909
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16908125
	*(*int32)(unsafe.Add(a, uint32(i))) = 16950255
	R = i
	goto ay
az:
	m.StepsLeft = d - 1
	c0 = Fn9792(m, 18700336, 17010044, R)
	a = m.M
	d = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a1 = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	a2 = a1
aF:
	dn = m.G1
	if dn == 2 {
		goto aG
	}
	a3 = a1
aH:
	du = m.G1
	if du == 0 {
		goto aI
	}
	T = a2
aJ:
	dw = m.G1
	a4 = 0
	if base.B2i32(dw == a4)|base.B2i32(a3 == a4) != 0 {
		goto aK
	}
aL:
	dz = m.G1
	if dz == 0 {
		goto aM
	}
aN:
	a6 = 1
	dK = m.G1
	if dK == a6 {
		bc = S
		bd = a6
		goto k
	}
	goto G
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a2 = dm
	goto aF
aO:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a5
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = T
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a5
	goto aN
aG:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a3 = dt
	goto aH
aI:
	dv = m.G0
	j = dv - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 955
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16855886
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16908125
	*(*int32)(unsafe.Add(a, uint32(j))) = 16981192
	T = j
	goto aJ
aK:
	m.StepsLeft = d - 1
	dx = Fn9792(m, 18700336, 17010044, T)
	a = m.M
	d = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a7 = V - 130
	switch a7 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
	default:
		c = a7
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dP = base.B2i32(33 <= uint32((ba+-64)&255))
	if 33 <= uint32((ba+-64)&255) {
		c = dP
		goto a
	}
	m.StepsLeft = d
	return 2
aQ:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dO = base.B2i32(24 <= uint32((a9+97)&255))
	if 24 <= uint32((a9+97)&255) {
		c = dO
		goto a
	}
	m.StepsLeft = d
	return 2
aP:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dN = base.B2i32(26 <= uint32((a8-96)&255))
	if 26 <= uint32((a8-96)&255) {
		c = dN
		goto a
	}
	m.StepsLeft = d
	return 2
J:
	bb = c
	goto K
L:
	m.StepsLeft = d
	return e
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, i, W, X, Y, Z, aa, n, c, C, D int32
	var E, ab, ac, ad, ae, af, ag, ah, F, ai, aj, G, e, j, s, ak int32
	var f, t, k, H, I, u, o, J, v, w, p, q, r, x, y, K int32
	var L, g, d, z, al, am, N, A, an, O, P, ao, ap, Q, B, aq int32
	var ar, as, at, au, av, aw, ax, l, ay, az, aA int32
	h = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	n = l0
	c = l1
	C = h
	D = h
	E = h
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	F = h
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	e = C
	j = E
	s = h
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	L = l2
	g = e
	d = D
	z = j
k:
	al = m.G1
	if al == 0 {
		goto l
	}
m:
	an = m.G1
	O = 0
	if base.B2i32(an == O)|base.B2i32(F == O) != 0 {
		goto n
	}
	Q = g
o:
	B = Q
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = W
	c = aa
	C = X
	D = Y
	E = Z
	goto e
u:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	F = ah
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = G
	j = aj
	s = base.B2i32(G != 0)
	goto i
j:
	if e == 0 {
		goto v
	}
	if l2 == 0 {
		goto w
	}
	f = e
	t = 0
	k = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 9 {
		goto y
	}
	I = t&-8 + 8
	if uint32(I) <= uint32(l2) {
		u = I
		goto b
	}
	x = f
	y = k
c:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = base.B2i32(K == 0)
	g = K
	d = x
	z = y
	goto k
a:
	if r == 0 {
		goto r
	}
	x = p
	y = q
	goto c
v:
	p = e
	q = j
	r = s
	goto a
w:
	p = e
	q = j
	r = s
	goto a
z:
	p = v
	q = w
	r = J
	goto a
b:
	o = 1
	J = base.B2i32(f != o)
	v = f - o
	w = k + o
	if f == o {
		p = v
		q = w
		r = J
		goto a
	}
	if uint32(u) < uint32(l2) {
		f = v
		t = u
		k = w
		goto x
	}
	goto z
A:
	u = t + 1
	goto b
y:
	if H == 32 {
		goto A
	}
	x = f
	y = k
	goto c
l:
	if L != 0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = g + 8
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(uint32(am-A) < uint32(d)) {
		*(*int32)(unsafe.Add(a, uint32(N))) = d + A
		B = g + A + 12
		goto p
	}
B:
	goto m
n:
	P = 1
	m.StepsLeft = b - 1
	ao = Fn9150(m, n, d, P)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == P {
		goto u
	}
	Q = ao
	goto o
q:
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b
	return
C:
	base.MemoryCopy(m, B, z, d)
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18100168
	goto t
}
func Fn9534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cT, cU, cV, cW, cX, h, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c, d, bk, bl, bm, bn, u, v, w, bo, c8, c9, da, db, dc int32
	var dd, de, C, df, dg, bp, bq, br, dh, aI, bs, g, i, aJ, D, di int32
	var bt, R, s, dj, bu, aK, bv, dk, S, dl, dm, bw, bx, by, bz, T int32
	var U, j, r, aL, bA, bB, dn, aM, do, V, W, bC, aN, bD, dp, dq int32
	var X, aO, dr, Y, aP, Z, aQ, ds, bE, dt, du, aa, dv, bF, bG, dw int32
	var bH, bI, t, E, F, G, dx, ab, bJ, bK, bL, dy, bM, bN, bO, bP int32
	var bQ, dz, bR, dA, e, n, bS, bT, ac, ad, ae, dB, aR, bU, af, dC int32
	var x, k, dD, bV, dE, dF, bW, dG, aS, dH, dI, dJ, aT, dK, bX, bY int32
	var aU, ag, bZ, b0, b1, aV, H, aW, I, b2, b3, ah, b4, b5, dL, ai int32
	var dM, aj, b6, aX, ak, b7, aY, J, K, al, b8, aZ, b9, o, p, a0 int32
	var dN, a1, dO, a2, dP, a3, dQ, ca, a4, dR, a5, dS, cb, a6, dT, a7 int32
	var dU, a8, dV, am, dW, dX, dY, dZ, d0, d1, L, d2, d3, d4, d5, d6 int32
	var cc, cd, ce, y, cf, d7, d8, d9, ea, eb, ec, ed, cg, ee, ch, ef int32
	var a9, an, z, eg, eh, ei, ao, ba, ej, ci, ek, el, bb, cj, ck, em int32
	var cl, N, en, cm, bc, cn, ap, co, cp, cq, cr, cs, bd, ct, cu, eo int32
	var cv, cw, cx, cy, cz, ep, eq, er, es, et, eu, ev, O, ew, ex, ey int32
	var cA, ez, be, eA, A, B, q, P, aq, ar, as, at, au, eB, cB, eC int32
	var bf, av, eD, eE, aw, bg, eF, eG, eH, bh, cC, cD, eI, cE, Q, eJ int32
	var cF, bi, cG, ax, cH, cI, cJ, cK, cL, bj, cM, cN, eK, cO, cP, cQ int32
	var cR, cS, eL, eM, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, eN, eO int32
	var eP, eQ, eR, eS, l, eT, eU, eV int32
	f = 0
	cT = m.G1
	if cT == 2 {
		goto h
	}
	c = l0
	d = l1
	bk = f
	bl = f
	bm = f
	bn = f
	u = f
	v = f
	w = f
	bo = f
i:
	c8 = m.G1
	if c8 == 2 {
		goto j
	}
	C = f
k:
	df = m.G1
	if df == 0 {
		goto l
	}
	g = bk
	i = bl
	aJ = bm
	D = bo
m:
	di = m.G1
	if di == 0 {
		goto n
	}
	R = aJ
	s = bn
o:
	dj = m.G1
	if dj == 0 {
		goto p
	}
	bx = g
	by = R
	bz = s
	T = v
	U = w
q:
	j = bx
	r = i
	aL = by
	bA = bz
	bB = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn != 0 {
		goto s
	}
	aM = aL & 1
t:
	do = m.G1
	if do == 0 {
		goto u
	}
	Y = r
	aP = aM
	Z = bA
	aQ = bB
v:
	ds = m.G1
	bE = 0
	if base.B2i32(ds == bE)|base.B2i32(C == bE) != 0 {
		goto w
	}
	aa = Y
x:
	dv = m.G1
	if dv == 0 {
		goto y
	}
	bH = aa
	bI = Z
z:
	t = bH
	E = aP
	F = bI
	G = aQ
d:
	dx = m.G1
	if dx == 0 {
		goto A
	}
	bK = j
	bL = F
B:
	dy = m.G1
	if dy == 0 {
		goto a
	}
	bM = bK
	bN = t
	bO = E
	bP = bL
	bQ = G
C:
	dz = m.G1
	if dz == 0 {
		goto D
	}
	e = bM
	n = bN
	bS = bO
	bT = bP
	ac = bQ
	ad = T
	ae = U
E:
	dB = m.G1
	if dB == 0 {
		goto F
	}
	x = bS
	k = bT
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(C == 1) != 0 {
		goto J
	}
	aS = e
K:
	dH = m.G1
	if dH == 0 {
		goto L
	}
	aT = aS
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	ai = aT
O:
	dM = m.G1
	if dM == 0 {
		goto P
	}
	a0 = ai
Q:
	dN = m.G1
	if dN == 0 {
		goto R
	}
	a1 = a0
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	a2 = a1
U:
	dP = m.G1
	if dP == 0 {
		goto V
	}
	a3 = a2
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	a4 = a3
Y:
	dR = m.G1
	if dR == 0 {
		goto Z
	}
	a5 = a4
aa:
	dS = m.G1
	if dS == 0 {
		goto ab
	}
	a6 = a5
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	a7 = a6
ae:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	a8 = a7
ag:
	dV = m.G1
	if dV != 0 {
		goto ah
	}
	am = d + 8
ai:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
	be = c
ak:
	eA = m.G1
	if eA == 0 {
		goto al
	}
	A = be
	B = am
	q = a8
	P = n
	aq = x
	ar = k
	as = ac
	at = ad
	au = ae
e:
	eB = m.G1
	if eB == 0 {
		goto am
	}
	bf = aq
	av = as
an:
	eD = m.G1
	if eD == 0 {
		goto ao
	}
	aw = P
	bg = bf
ap:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(C == 3) != 0 {
		goto aq
	}
	bh = aw
ar:
	cC = 1
	if uint32(bh) <= uint32(cC) {
		goto as
	}
	cD = bh
at:
	eI = m.G1
	if eI != 0 {
		goto au
	}
	cE = cD
av:
	Q = cE
aw:
	eJ = m.G1
	if eJ == 0 {
		goto ax
	}
a:
	eM = m.G1
	if eM == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
h:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 40
	cX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cY
	d = c7
	bk = cZ
	bl = c0
	bm = c1
	bn = c2
	u = c3
	v = c4
	w = c5
	bo = c6
	goto i
c:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aH
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = D
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 40
	m.StepsLeft = b
	return
j:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	C = de
	goto k
l:
	dg = m.G0
	bp = 16
	bq = dg - bp
	m.G0 = bq
	br = 12
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(d+br))) = uint8(dh)
	aI = *(*int32)(unsafe.Add(a, uint32(c+br)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aI
	bs = *(*int32)(unsafe.Add(a, uint32(c+bp)))
	g = aI
	i = bs
	aJ = base.B2i32(uint32(aI) < uint32(bs))
	D = bq
	goto m
n:
	if aJ != 0 {
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		R = bt
		s = bt - 91
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
p:
	switch s {
	case 0:
		goto aA
	case 1:
		e = g
		n = i
		bS = R
		bT = s
		ac = u
		ad = v
		ae = w
		goto E
	case 2:
		goto aB
	default:
	}
	bu = R - 38
	switch bu {
	case 0:
		goto aC
	default:
		A = c
		B = d
		q = g
		P = i
		aq = bu
		ar = s
		as = u
		at = v
		au = w
		goto e
	case 7:
		goto aD
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 6
	S = g + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = S
	dl = base.B2i32(uint32(i) <= uint32(S))
	if uint32(i) <= uint32(S) {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dm != 58 {
		goto a
	}
	bw = g + 2
	if uint32(i) <= uint32(bw) {
		goto a
	}
	bx = bw
	by = 0
	bz = dl
	T = c + 40
	U = c + 16
	goto q
aC:
	aK = g + 1
	if uint32(i) <= uint32(aK) {
		A = c
		B = d
		q = g
		P = i
		aq = aK
		ar = s
		as = u
		at = v
		au = w
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dk = base.B2i32(bv != 38)
	if bv != 38 {
		A = c
		B = d
		q = g
		P = i
		aq = dk
		ar = s
		as = u
		at = v
		au = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g + 2
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g + 1
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g + 1
	goto a
s:
	aM = aL
	goto t
u:
	if aM == 0 {
		goto aE
	}
aF:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = dq
aG:
	aO = 0
	if aO <= base.I32_extend8_s(X) {
		goto aH
	}
	dr = *(*int32)(unsafe.Add(a, uint32(T)))
	Y = r - j
	aP = aO
	Z = dr
	aQ = X
	goto v
aE:
	V = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch W - 92 {
	case 0:
		t = r
		E = V
		F = V
		G = W
		goto d
	case 1:
		goto a
	default:
	}
	if W != 58 {
		X = W
		goto aG
	}
	bC = j + 1
	aN = base.B2i32(uint32(bC) < uint32(r))
	if aN == 0 {
		goto aI
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dp = base.B2i32(bD == 93)
	if bD == 93 {
		bM = j
		bN = r
		bO = dp
		bP = V
		bQ = aN
		goto C
	}
	goto aF
aI:
	t = r
	E = 0
	F = V
	G = aN
	goto d
aH:
	t = r
	E = aO
	F = 1
	G = X
	goto d
w:
	m.StepsLeft = b - 1
	dt = Fn9205(m, Z, j, Y)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		ay = c
		az = d
		aA = j
		aB = Y
		aC = aP
		aD = Z
		aE = aQ
		aF = T
		aG = U
		aH = 0
		goto c
	}
	aa = dt
	goto x
y:
	bF = 1
	if uint32(aa) <= uint32(bF) {
		goto aJ
	}
	bG = aa
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	bH = dw
	bI = bG
	goto z
aJ:
	bG = bF
	goto aK
A:
	ab = j + F
	bJ = base.B2i32(uint32(ab) < uint32(t))
	if uint32(ab) < uint32(t) {
		j = ab
		r = t
		aL = E
		bA = bJ
		bB = G
		goto r
	}
	bK = ab
	bL = bJ
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	bR = c + 12
	dA = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dA + 1
	goto a
F:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	bU = 12
	*(*uint8)(unsafe.Add(a, uint32(d+bU))) = uint8(aR)
	af = e + aR
	*(*int32)(unsafe.Add(a, uint32(c+bU))) = af
	if !(uint32(n) <= uint32(af)) {
		dC = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		x = af
		k = dC - 48
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 92
	goto a
H:
	switch k {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		ai = e
		goto O
	default:
		a8 = e
		goto ag
	case 20, 24, 35, 39, 52, 56, 67, 71:
		goto aL
	case 32, 64:
	case 49:
		a4 = e
		goto Y
	case 50:
		a5 = e
		goto aa
	case 53:
		a6 = e
		goto ac
	case 54:
		a3 = e
		goto W
	case 62:
		a0 = e
		goto Q
	case 66:
		a2 = e
		goto U
	case 68:
		a1 = e
		goto S
	case 70:
		a7 = e
		goto ae
	case 72:
		aT = e
		goto M
	}
	goto I
aL:
	bV = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e + bV
	goto a
J:
	m.StepsLeft = b - 1
	dF = Fn9525(m, c)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dG = m.G1
	if dG == bW {
		ay = c
		az = d
		aA = e
		aB = n
		aC = x
		aD = k
		aE = ac
		aF = ad
		aG = ae
		aH = bW
		goto c
	}
	aS = dF
	goto K
L:
	if aS == 0 {
		dI = *(*int32)(unsafe.Add(a, uint32(c+12)))
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI-1))))
		*(*int32)(unsafe.Add(a, uint32(d+8))) = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto a
N:
	bX = 12
	bY = c + bX
	aU = 2
	ag = aT + aU
	*(*int32)(unsafe.Add(a, uint32(bY))) = ag
	bZ = D + bX
	b0 = 0
	b1 = n - ag
	if uint32(b1) <= uint32(n) {
		goto aM
	}
	aV = b0
aN:
	H = 0
	aW = b0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == aU {
		b5 = aU
		goto aP
	}
	if H == aV {
		goto aQ
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ag+H))))
	b2 = I - 48
	if uint32(b2&255) <= 9 {
		ah = b2
		goto f
	}
	if uint32((I-97)&255) <= 5 {
		goto aR
	}
	if 6 <= uint32((I-65)&255) {
		goto aS
	}
	b3 = I - 55
aT:
	ah = b3
f:
	b4 = H + 1
	if uint32(ah) < 16 {
		H = b4
		aW = ah + aW<<4
		goto aO
	}
	b5 = b4 - 1
aP:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b5
aU:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aW
	dL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ag + dL
	goto a
aM:
	aV = b1
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aV
	goto aU
aR:
	ah = I - 87
	goto f
aS:
	b3 = -1
	goto aT
P:
	aj = 1
	b6 = n - x
	if uint32(n) < uint32(b6) {
		goto aV
	}
	aX = b6
aW:
	if aX == 1 {
		o = k
		p = aj
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	b7 = ak - 48
	if 10 <= uint32(b7&255) {
		goto aX
	}
	aY = b7
aY:
	if 7 < uint32(aY) {
		o = k
		p = aj
		goto b
	}
	J = aY + k<<3
	K = 2
	if aX == K {
		o = J
		p = K
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ai+3))))
	b8 = al - 48
	if 10 <= uint32(b8&255) {
		goto aZ
	}
	aZ = b8
a0:
	if 7 < uint32(aZ) {
		o = J
		p = K
		goto b
	}
	b9 = 3
	o = J<<(uint(b9)%32) | aZ
	p = b9
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x + p
	*(*int32)(unsafe.Add(a, uint32(d+8))) = o
	goto a
aV:
	aX = 0
	goto aW
aX:
	if uint32((ak-97)&255) < 6 {
		o = k
		p = aj
		goto b
	}
	if 6 <= uint32((ak-65)&255) {
		o = k
		p = aj
		goto b
	}
	aY = ak - 55
	goto aY
aZ:
	if uint32((al-97)&255) < 6 {
		o = J
		p = K
		goto b
	}
	if 6 <= uint32((al-65)&255) {
		o = J
		p = K
		goto b
	}
	aZ = al - 55
	goto a0
R:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 10
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a0 + 2
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 9
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a1 + 2
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 13
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a2 + 2
	goto a
X:
	ca = 12
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ca
	*(*int32)(unsafe.Add(a, uint32(c+ca))) = a3 + 2
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 7
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a4 + 2
	goto a
ab:
	cb = 8
	*(*int32)(unsafe.Add(a, uint32(d+cb))) = cb
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a5 + 2
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 27
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a6 + 2
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 11
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a7 + 2
	goto a
ah:
	am = d
	goto ai
aj:
	dX = m.G1
	if dX == 2 {
		goto a1
	}
	cc = 0
	cd = f
	ce = f
	y = c
	cf = f
a2:
	d7 = m.G1
	if d7 == 2 {
		goto a3
	}
	cg = f
a4:
	ee = m.G1
	if ee == 0 {
		goto a5
	}
	a9 = cc
	an = ce
	z = cf
a6:
	eg = m.G1
	if eg == 0 {
		goto a7
	}
	ao = a9
	ba = cd
a8:
	ej = m.G1
	ci = 0
	if base.B2i32(ej == ci)|base.B2i32(cg == ci) != 0 {
		goto a9
	}
	bb = ao
ba:
	cj = 1
	if uint32(bb) <= uint32(cj) {
		goto bb
	}
	ck = bb
bc:
	em = m.G1
	if em != 0 {
		goto bd
	}
	cl = ck
be:
	N = cl
bf:
	en = m.G1
	if en == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ez = m.G1
	if ez == 1 {
		ay = c
		az = am
		aA = a8
		aB = n
		aC = x
		aD = k
		aE = ac
		aF = ad
		aG = ae
		aH = 2
		goto c
	}
	be = cA
	goto ak
a1:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = d6
	cd = d3
	ce = d4
	y = d2
	cf = d5
	goto a2
bh:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(O))) = y
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = z
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	cA = 0
	goto g
a3:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	cg = ed
	goto a4
a5:
	ch = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(ch))))
	a9 = base.B2i32(0 <= ef)
	an = 1
	z = ch
	goto a6
a7:
	if a9 != 0 {
		N = an
		goto bf
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ei = *(*int32)(unsafe.Add(a, uint32(y+40)))
	ao = ei
	ba = eh - z
	goto a8
a9:
	m.StepsLeft = b - 1
	ek = Fn9205(m, ao, z, ba)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bh
	}
	bb = ek
	goto ba
bb:
	ck = cj
	goto bc
bd:
	cl = an
	goto be
bg:
	cm = N & 3
	bc = 0
	if 4 <= uint32(N) {
		goto bi
	}
	cr = bc
	cs = bc
bj:
	bd = cr + z
	ct = cs
	cu = cm
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cv = eo | ct<<8
	cw = 1
	cx = cu - cw
	if cx != 0 {
		bd = bd + cw
		ct = cv
		cu = cx
		goto bk
	}
	cy = cv
bl:
	cz = y + 12
	ep = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = N + ep
	cA = cy
	goto g
bi:
	cn = bc
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = cn + 4
	if ap != N&-4 {
		cn = ap
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(ap+z-4)))
	cp = 16711935
	cq = base.I32_rotr(co&cp, int32(8)) | base.I32_rotr(co, int32(24))&cp
	if cm == 0 {
		cy = cq
		goto bl
	}
	cr = ap
	cs = cq
	goto bj
al:
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	goto a
am:
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cB
	eC = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	bf = base.B2i32(0 <= eC)
	av = cB
	goto an
ao:
	if bf != 0 {
		Q = av
		goto aw
	}
	eE = *(*int32)(unsafe.Add(a, uint32(A+40)))
	aw = P - q
	bg = eE
	goto ap
aq:
	m.StepsLeft = b - 1
	eG = Fn9205(m, bg, q, aw)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		ay = A
		az = B
		aA = q
		aB = aw
		aC = bg
		aD = ar
		aE = av
		aF = at
		aG = au
		aH = 3
		goto c
	}
	bh = eG
	goto ar
as:
	cD = cC
	goto at
au:
	cE = av
	goto av
ax:
	cF = Q & 3
	bi = 0
	if 4 <= uint32(Q) {
		goto bn
	}
	cK = bi
	cL = bi
bo:
	bj = q + cL
	cM = cK
	cN = cF
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cO = eK | cM<<8
	cP = 1
	cQ = cN - cP
	if cQ != 0 {
		bj = bj + cP
		cM = cO
		cN = cQ
		goto bp
	}
	cR = cO
bq:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cR
	cS = A + 12
	eL = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = Q + eL
	goto a
bn:
	cG = bi
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = cG + 4
	if ax != Q&-4 {
		cG = ax
		goto br
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q+ax-4)))
	cI = 16711935
	cJ = base.I32_rotr(cH&cI, int32(8)) | base.I32_rotr(cH, int32(24))&cI
	if cF == 0 {
		cR = cJ
		goto bq
	}
	cK = cJ
	cL = ax
	goto bo
ay:
	m.G0 = D + 16
	goto az
}
