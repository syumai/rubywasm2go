package p76

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p66"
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
	iM = Fn9682(m, bb)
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
	Fn9849(m, iU)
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
	i0 = Fn9682(m, be)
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
	Fn9849(m, i8)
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
	fR = 16965593
bS:
	*(*int32)(unsafe.Add(a, _consts[3])) = fR
	b5 = 0
	m.StepsLeft = c - 1
	jM = Fn9659(m, 6, b5, b5)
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
	jR = Fn9682(m, 32)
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
	jY = Fn9682(m, bq)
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
	Fn9849(m, aR)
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
	*(*int32)(unsafe.Add(a, uint32(b6))) = 16859547
	b7 = b6
	goto ca
cb:
	ku = m.G1
	if ku == 2 {
		goto cg
	}
	gc = aS
	bu = b7
	b9 = 16982302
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
	kN = Fn9677(m, ca, b9, bu)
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
	lW = Fn9682(m, bC)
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
	gN = Fn9848(m, cn)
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
	cm = Fn9851(m, gH, gJ)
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
	Fn9849(m, mo)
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
	Fn9849(m, cq)
	a = m.M
	c = m.StepsLeft
	cJ = ij
	goto u
cU:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn9849(m, mq)
	a = m.M
	c = m.StepsLeft
	goto cV
cW:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn9849(m, ms)
	a = m.M
	c = m.StepsLeft
	goto cX
cY:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn9849(m, mu)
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
	*(*int32)(unsafe.Add(a, uint32(cw))) = 16859547
	cx = cw
	goto do
dp:
	mV = m.G1
	if mV == 2 {
		goto du
	}
	gU = aV
	bG = cx
	cz = 16982302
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
	ne = Fn9677(m, cA, cz, bG)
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
func Fn983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, dA, dB, dC, dD, dE, e, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, b, X, Y, i, u, ax, bQ, bR, bS, Z int32
	var ay, bT, aa, bU, bV, dU, dV, dW, dX, dY, dZ, d0, ab, d1, d2, ac int32
	var d3, ad, d4, ae, d5, bW, af, d6, az, v, bX, bY, bZ, b0, aA, b1 int32
	var b2, b3, aB, b4, b5, d7, L, b6, b7, aC, w, d, aD, x, d8, N int32
	var aE, d9, aF, ag, aG, ea, aH, b8, aI, eb, ec, y, ed, b9, aJ, ee int32
	var ef, eg, ca, cb, cc, ah, cd, ce, eh, cf, cg, ei, O, aK, aL, aM int32
	var g, q, ej, ch, ek, ci, cj, el, em, ai, en, eo, ck, cl, ep, j int32
	var aN, aO, aP, n, o, z, eq, cm, cn, h, p, aj, er, es, ak, et int32
	var eu, al, co, cp, ev, am, aQ, ew, aR, cq, aS, ex, ey, A, ez, cr int32
	var aT, eA, eB, eC, cs, aU, ct, eD, cu, cv, cw, cx, an, aV, aW, P int32
	var eE, eF, Q, cy, eG, eH, cz, eI, ao, eJ, eK, cA, cB, eL, aX, aY int32
	var eM, R, B, cC, cD, cE, cF, cG, cH, cI, ap, aZ, S, C, cJ, a0 int32
	var a1, a2, cK, cL, a3, cM, aq, a4, a5, cN, a6, cO, ar, a7, a8, a9 int32
	var cP, cQ, cR, ba, cS, bb, cT, T, D, bc, bd, be, bf, bg, bh, bi int32
	var eN, U, bj, cU, bk, bl, eO, cV, cW, bm, bn, bo, bp, bq, eP, eQ int32
	var eR, as, br, eS, bs, cX, bt, eT, eU, E, eV, cY, bu, eW, eX, eY int32
	var cZ, c0, c1, eZ, e0, e1, r, s, F, G, H, e2, bv, e3, at, bw int32
	var e4, bx, c2, by, e5, e6, I, e7, c3, bz, e8, e9, fa, c4, c5, c6 int32
	var fb, bA, J, bB, c7, c8, fc, c9, fd, bC, da, fe, db, ff, bD, dc int32
	var fg, dd, fh, bE, de, fi, df, dg, dh, fj, bF, fk, di, dj, dk, dl int32
	var dm, dn, au, V, av, W, aw, fl, do, bG, fm, dp, fn, fo, bH, fp int32
	var dq, fq, dr, fr, ds, dt, fs, K, t, ft, du, fu, fv, k, fw, dv int32
	var dw, dx, dy, fx, bI, bJ, bK, bL, bM, bN, bO, bP, fy, fz, fA, fB int32
	var fC, fD, f, fE, fF, fG int32
	var dz, fH, fI, fJ, fK int64
	l = 0
	dA = m.G1
	if dA == 2 {
		goto n
	}
	b = l0
	X = l1
	Y = l2
	i = l3
	u = l4
	ax = l5
	bQ = l
	bR = l
	bS = l
	Z = l
	ay = l
	bT = l
	aa = l
	bU = l
	bV = l
o:
	dU = m.G1
	if dU == 2 {
		goto p
	}
	ab = l
q:
	d1 = m.G1
	if d1 == 0 {
		goto r
	}
	w = bQ
	d = bR
	aD = bS
	x = bT
s:
	d8 = m.G1
	if d8 == 0 {
		goto t
	}
	O = i
	aK = w
	aL = aD
	aM = ay
	g = bU
	q = bV
u:
	ej = m.G1
	if O != 0 {
		goto v
	}
	ch = 1
w:
	if ch != 0 {
		goto x
	}
	cl = O
y:
	ep = m.G1
	if ep != 0 {
		goto z
	}
	j = b + 112
A:
	aN = cl
	aO = aK
	aP = aL
	n = Z
	o = aM
	z = x
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eq = m.G1
	if eq == 0 {
		goto B
	}
	h = aN
	p = aO
	aj = aP
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	ak = aj
E:
	et = m.G1
	if et == 0 {
		goto F
	}
	cu = h
	cv = p
	cw = o
G:
	cx = cu
	an = cv
	aV = ak
	aW = n
	P = cw
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eE = m.G1
	eF = m.G1
	if eF != 0 {
		goto I
	}
	Q = base.B2i32(2 < uint32(an))
J:
	if Q != 0 {
		goto K
	}
	cy = 1
L:
	if cy != 0 {
		goto M
	}
	cB = Q
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	be = cB
	bf = an
	bg = aV
	bh = aW
	bi = P
P:
	eN = m.G1
	if eN == 0 {
		au = be
		V = bf
		av = bg
		W = bh
		aw = bi
		goto Q
	}
	U = be
	bj = bf
	cU = bg
	bk = bh
	bl = bi
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	cW = cU
T:
	bm = U
	bn = bj
	bo = cW
	bp = bk
	bq = bl
l:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	r = bm
	s = bn
	F = bo
	G = bp
	H = bq
b:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	dk = r
	dl = s
	dm = F
	dn = G
W:
	au = dk
	V = dl
	av = dm
	W = dn
	aw = H
Q:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	bG = z
Y:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(ab == 2) != 0 {
		goto Z
	}
	bH = au
aa:
	fp = m.G1
	if bH != 0 {
		goto ab
	}
	dq = 1
ac:
	if dq == 0 {
		aN = bH
		aO = V
		aP = av
		n = W
		o = aw
		z = bG
		goto k
	}
	fq = m.G1
	if fq == 0 {
		k = d
		goto a
	}
	dr = W
ad:
	fr = m.G1
	if fr == 0 {
		goto ae
	}
	ds = dr
	dt = j
af:
	fs = m.G1
	if fs == 0 {
		goto ag
	}
	K = ds
	t = dt
c:
	ft = m.G1
	if ft == 0 {
		goto ah
	}
ai:
	k = d
a:
	fw = m.G1
	if fw != 0 {
		goto aj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dv != 0 {
		goto ak
	}
al:
	dw = 0
am:
	dx = k
	dy = dw
an:
	fx = m.G1
	if fx == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 60
	dE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = dF
	X = dT
	Y = dG
	i = dH
	u = dI
	ax = dJ
	bQ = dK
	bR = dL
	bS = dM
	Z = dN
	ay = dO
	bT = dP
	aa = dQ
	bU = dR
	bV = dS
	goto o
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bP
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = q
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 60
	m.StepsLeft = c
	return 0
p:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ab = d0
	goto q
r:
	d2 = m.G0
	ac = d2 - 16
	m.G0 = ac
	if i != 0 {
		goto ap
	}
	b7 = 0
aq:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	m.StepsLeft = c - 1
	aC = Fn9848(m, 16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aC
	w = aC
	d = ac
	aD = base.B2i32(aC == 0)
	x = b7
	goto s
ap:
	if i&3 == 0 {
		v = i
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d3 == 0 {
		goto ar
	}
	ad = i + 1
	if ad&3 == 0 {
		v = ad
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if d4 == 0 {
		L = ad
		goto f
	}
	ae = i + 2
	if ae&3 == 0 {
		v = ae
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if d5 == 0 {
		L = ae
		goto f
	}
	bW = 3
	af = i + bW
	if af&bW == 0 {
		v = af
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if d6 == 0 {
		L = af
		goto f
	}
	az = i + 4
	if az&3 != 0 {
		L = az
		goto f
	}
	v = az
e:
	bX = v - 5
	bY = v - 4
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = 4
	b0 = bX + bZ
	aA = bY + bZ
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = -2139062144
	if (16843008-b1|b1)&b2 == b2 {
		bX = b0
		bY = aA
		goto as
	}
	b3 = b0
	aB = aA
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b4 = 1
	b5 = b3 + b4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if d7 != 0 {
		b3 = b5
		aB = aB + b4
		goto at
	}
	L = b5
f:
	b6 = L - i
au:
	b7 = b6
	goto aq
ar:
	b6 = 0
	goto au
t:
	if aD != 0 {
		ds = Z
		dt = aa
		goto af
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w + 16
	*(*int64)(unsafe.Add(a, uint32(w))) = dz
	N = d + 8
	aE = d + 12
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(x) < uint32(d9-aF) {
		goto aw
	}
	ag = d + 4
	aG = 1
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	b8 = (ea - aH) << (uint(aG) % 32)
	if uint32(b8) <= uint32(aG) {
		goto ax
	}
	aI = b8
ay:
	if aH != 0 {
		goto az
	}
	m.StepsLeft = c - 1
	ec = Fn9848(m, aI)
	a = m.M
	c = m.StepsLeft
	y = ec
aA:
	if y == 0 {
		goto aB
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aJ = ed - b9
	if aJ != 0 {
		goto aC
	}
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = y + (ee - b9)
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = y + (ef-eg)<<(uint(ca)%32)
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	cb = ca
aE:
	if cb != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
aw:
	cc = base.B2i32(uint32(x) < 2)
	if cc == 0 {
		goto aF
	}
	cf = cc
	cg = ay
aG:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = ei
	aK = aF
	aL = cf
	aM = cg
	g = N
	q = aE
	goto u
ax:
	aI = aG
	goto ay
az:
	m.StepsLeft = c - 1
	eb = Fn9851(m, aH, aI)
	a = m.M
	c = m.StepsLeft
	y = eb
	goto aA
aB:
	cb = 0
	goto aE
aC:
	base.MemoryFill(m, y+aJ, int32(0), aJ)
	goto aD
aF:
	ah = x - 1
	cd = 0
	ce = base.B2i32(ah == cd)
	if ce == cd {
		goto aH
	}
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah + eh
	cf = ce
	cg = ah
	goto aG
aH:
	base.MemoryCopy(m, aF, i+1, ah)
	goto aI
v:
	ch = ej
	goto w
x:
	ek = m.G1
	ci = 0
	if base.B2i32(ek == ci)|base.B2i32(ab == ci) != 0 {
		goto aJ
	}
	ai = O
aK:
	en = m.G1
	if en == 0 {
		goto aL
	}
	ck = ai
aM:
	cl = ck
	goto y
aJ:
	cj = 1
	m.StepsLeft = c - 1
	el = Fn765(m, b, cj)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == cj {
		bI = O
		bJ = aK
		bK = aL
		bL = Z
		bM = aM
		bN = x
		bO = aa
		bP = 0
		goto g
	}
	ai = el
	goto aK
aL:
	eo = base.B2i32(ai == 0)
	if ai == 0 {
		k = d
		goto a
	}
	ck = eo
	goto aM
z:
	j = aa
	goto A
B:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	h = cn
	p = cm
	aj = base.B2i32(uint32((cn-48)&255) < 10)
	goto C
D:
	if aj != 0 {
		r = h
		s = p
		F = aj
		G = n
		H = o
		goto b
	}
	es = base.B2i32(uint32((h&223-65)&255) < 26)
	if uint32((h&223-65)&255) < 26 {
		r = h
		s = p
		F = es
		G = n
		H = o
		goto b
	}
	ak = h - 33
	goto E
F:
	switch ak {
	case 0, 3, 5, 6, 7, 8, 9, 10, 12, 13, 14, 25, 26, 28, 30, 31, 62, 93:
		r = h
		s = p
		F = ak
		G = n
		H = o
		goto b
	default:
	case 4:
		goto aN
	}
	eu = base.B2i32(X == 0)
	if X == 0 {
		bm = h
		bn = p
		bo = eu
		bp = n
		bq = o
		goto l
	}
	al = h - 91
	switch al {
	case 0, 2:
		r = h
		s = p
		F = al
		G = n
		H = o
		goto b
	case 1:
		bm = h
		bn = p
		bo = al
		bp = n
		bq = o
		goto l
	default:
		U = h
		bj = p
		cU = al
		bk = n
		bl = o
		goto R
	}
aN:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ev = base.B2i32(uint32(cp+5) < uint32(co))
	if uint32(cp+5) < uint32(co) {
		ct = ev
		goto m
	}
	am = d + 4
	aQ = 1
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	cq = (ew - aR) << (uint(aQ) % 32)
	if uint32(cq) <= uint32(aQ) {
		goto aO
	}
	aS = cq
aP:
	if aR != 0 {
		goto aQ
	}
	m.StepsLeft = c - 1
	ey = Fn9848(m, aS)
	a = m.M
	c = m.StepsLeft
	A = ey
aR:
	if A == 0 {
		goto aS
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = ez - cr
	if aT != 0 {
		goto aT
	}
aU:
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + (eA - cr)
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A + (eB-eC)<<(uint(cs)%32)
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	aU = cs
aV:
	if aU != 0 {
		ct = aU
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
m:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cu = ct
	cv = eD
	cw = 0
	goto G
aO:
	aS = aQ
	goto aP
aQ:
	m.StepsLeft = c - 1
	ex = Fn9851(m, aR, aS)
	a = m.M
	c = m.StepsLeft
	A = ex
	goto aR
aS:
	aU = 0
	goto aV
aT:
	base.MemoryFill(m, A+aT, int32(0), aT)
	goto aU
I:
	Q = cx
	goto J
K:
	cy = eE
	goto L
M:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ab == 1) != 0 {
		goto aW
	}
	ao = Q
aX:
	eJ = m.G1
	if eJ == 0 {
		goto aY
	}
	cA = ao
aZ:
	cB = cA
	goto N
aW:
	m.StepsLeft = c - 1
	eH = Fn765(m, b, 3)
	a = m.M
	c = m.StepsLeft
	cz = 1
	eI = m.G1
	if eI == cz {
		bI = Q
		bJ = an
		bK = aV
		bL = aW
		bM = P
		bN = z
		bO = j
		bP = cz
		goto g
	}
	ao = eH
	goto aX
aY:
	eK = base.B2i32(ao == 0)
	if ao == 0 {
		k = d
		goto a
	}
	cA = eK
	goto aZ
O:
	aX = 16795185
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if eM != 37 {
		K = aX
		t = j
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if uint32((R-48)&255) < 10 {
		goto a0
	}
	switch R&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		K = aX
		t = j
		goto c
	}
a0:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	cC = B - 48
	if uint32(cC&255) < 10 {
		goto a1
	}
	switch B&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		K = aX
		t = j
		goto c
	}
a1:
	if 96 < uint32(B&255) {
		goto a2
	}
	cD = cC
a3:
	if uint32((B-65)&255) < 6 {
		goto a4
	}
	cE = cD
a5:
	cF = R << 4
	cG = cF - 112
	if 96 < uint32(R&255) {
		goto a6
	}
	cH = cF
a7:
	if uint32((R-65)&255) < 6 {
		goto a8
	}
	cI = cH
a9:
	ap = base.I32_extend8_s(cE + cI)
	if P == 0 {
		goto ba
	}
	if ap <= -65 {
		S = P
		goto d
	}
	K = 16795216
	t = j
	goto c
a2:
	cD = B - 87
	goto a3
a4:
	cE = B - 55
	goto a5
a6:
	cH = cG
	goto a7
a8:
	cI = cG
	goto a9
d:
	C = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cJ + C
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(ap)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + C
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + C
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2 - C
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	if 0 <= cL {
		aq = C
		goto h
	}
	a3 = cL & 255
	if a3&224 == 192 {
		aq = 2
		goto h
	}
	if a3&240 == 224 {
		aq = 3
		goto h
	}
	if a3&248 == 240 {
		goto bb
	}
	cM = 0
bc:
	aq = cM
h:
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + a4
	a5 = aq + cK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2 - a4
	cN = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if 0 <= cN {
		ar = C
		goto i
	}
	a6 = cN & 255
	if a6&224 == 192 {
		goto bd
	}
	if a6&240 == 224 {
		goto be
	}
	if a6&248 == 240 {
		goto bf
	}
	cO = 0
bg:
	ar = cO
i:
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + a7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + a7
	a8 = ar + a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	a9 = a2 - a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	cP = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	cQ = 0
	cR = base.B2i32(cP < cQ)
	if cR == cQ {
		T = cR
		D = 1
		goto j
	}
	ba = cP & 255
	cS = base.B2i32(ba&224 != 192)
	if cS == 0 {
		T = cS
		D = 2
		goto j
	}
	bb = base.B2i32(ba&240 != 224)
	if bb == 0 {
		T = bb
		D = 3
		goto j
	}
	if ba&248 == 240 {
		goto bh
	}
	cT = 0
bi:
	T = bb
	D = cT
j:
	bc = D + a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = S - 1
	if bd != 0 {
		cx = bc
		an = a9
		aV = D
		aW = T
		P = bd
		goto H
	}
	be = bc
	bf = a9
	bg = D
	bh = T
	bi = bd
	goto P
bj:
	S = 4
	goto d
ba:
	if 0 <= ap {
		goto bk
	}
	aZ = ap & 255
	if aZ&224 == 192 {
		goto bl
	}
	if aZ&240 == 224 {
		goto bm
	}
	if aZ&248 == 240 {
		goto bj
	}
	K = 16795285
	t = j
	goto c
bk:
	S = 1
	goto d
bl:
	S = 2
	goto d
bm:
	S = 3
	goto d
bb:
	cM = 4
	goto bc
bd:
	ar = 2
	goto i
be:
	ar = 3
	goto i
bf:
	cO = 4
	goto bg
bh:
	cT = 4
	goto bi
S:
	cV = base.B2i32(U == 44)
	if U == 44 {
		r = U
		s = bj
		F = cV
		G = bk
		H = bl
		goto b
	}
	cW = cV
	goto T
U:
	if z != 0 {
		e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(ax))) = e1
		dx = d
		dy = 1
		goto an
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(eR+5) < uint32(eQ) {
		goto bn
	}
	as = d + 4
	br = 1
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	cX = (eS - bs) << (uint(br) % 32)
	if uint32(cX) <= uint32(br) {
		goto bo
	}
	bt = cX
bp:
	if bs != 0 {
		goto bq
	}
	m.StepsLeft = c - 1
	eU = Fn9848(m, bt)
	a = m.M
	c = m.StepsLeft
	E = eU
br:
	if E == 0 {
		goto bs
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = eV - cY
	if bu != 0 {
		goto bt
	}
bu:
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + (eW - cY)
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E + (eX-eY)<<(uint(cZ)%32)
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	c0 = cZ
bv:
	if c0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		k = d
		goto a
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16927243
	if Y != 0 {
		goto bw
	}
	c1 = 16862984
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	fH = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fH
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eZ
	fI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fI
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e0
	k = d
	goto a
bo:
	bt = br
	goto bp
bq:
	m.StepsLeft = c - 1
	eT = Fn9851(m, bs, bt)
	a = m.M
	c = m.StepsLeft
	E = eT
	goto br
bs:
	c0 = 0
	goto bv
bt:
	base.MemoryFill(m, E+bu, int32(0), bu)
	goto bu
bw:
	c1 = 16865724
	goto bx
V:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bv) <= uint32(e3+5) {
		goto by
	}
	bA = r
	J = s
bz:
	if base.I32_extend8_s(bA) < 0 {
		goto bA
	}
	bE = J
bB:
	de = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE + de
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = df + de
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dg
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fi)
	dh = dg
bC:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + bF
	fk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fk + bF
	di = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dj = di - bF
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	dk = di
	dl = dj
	dm = dh
	dn = bv
	goto W
by:
	at = d + 4
	bw = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	c2 = (e4 - bx) << (uint(bw) % 32)
	if uint32(c2) <= uint32(bw) {
		goto bD
	}
	by = c2
bE:
	if bx != 0 {
		goto bF
	}
	m.StepsLeft = c - 1
	e6 = Fn9848(m, by)
	a = m.M
	c = m.StepsLeft
	I = e6
bG:
	if I == 0 {
		goto bH
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	bz = e7 - c3
	if bz != 0 {
		goto bI
	}
bJ:
	e8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I + (e8 - c3)
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I + (e9-fa)<<(uint(c4)%32)
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	c5 = c4
bK:
	if c5 == 0 {
		dr = bv
		goto ad
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	bA = fb
	J = c6
	goto bz
bD:
	by = bw
	goto bE
bF:
	m.StepsLeft = c - 1
	e5 = Fn9851(m, bx, by)
	a = m.M
	c = m.StepsLeft
	I = e5
	goto bG
bH:
	c5 = 0
	goto bK
bI:
	base.MemoryFill(m, I+bz, int32(0), bz)
	goto bJ
bA:
	bB = bA & 255
	if bB&224 != 192 {
		goto bL
	}
	bD = J
bM:
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD + dc
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dd + dc
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bE = fh
	goto bB
bL:
	c7 = base.B2i32(bB&240 == 224)
	if c7 == 0 {
		goto bN
	}
	bC = J
bO:
	da = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC + da
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db + da
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = ff
	goto bM
bN:
	if bB&248 != 240 {
		dh = c7
		goto bC
	}
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J + c8
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c9 + c8
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bC = fd
	goto bO
X:
	do = z + 1
	if V != 0 {
		aN = au
		aO = V
		aP = av
		n = W
		o = aw
		z = do
		goto k
	}
	bG = do
	goto Y
Z:
	dp = 1
	m.StepsLeft = c - 1
	fn = Fn765(m, b, dp)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == dp {
		bI = au
		bJ = V
		bK = av
		bL = W
		bM = aw
		bN = bG
		bO = j
		bP = 2
		goto g
	}
	bH = fn
	goto aa
ab:
	dq = fp
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if Y != 0 {
		goto bP
	}
	du = 16862984
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du
	fJ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fJ
	fu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	fK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	fv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	goto ai
bP:
	du = 16865724
	goto bQ
aj:
	dw = b
	goto am
ak:
	m.StepsLeft = c - 1
	Fn9849(m, dv)
	a = m.M
	c = m.StepsLeft
	goto al
ao:
	m.G0 = dx + 16
	m.StepsLeft = c
	return dy
}
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	an = 17317340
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
	Fn4019(m, a3, an)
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
	Fn4020(m, ab, b7)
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
	Fn4467(m, K, x)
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
	dv = 733
cf:
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bb = g0
	ap = gZ
	aq = dv
	ar = h + 16
	goto M
ce:
	dv = 732
	goto cf
N:
	m.StepsLeft = b - 1
	g2 = Fn6952(m, bb, ap, aq, h, ar)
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
	hp = Fn6094(m, ai, 5, 16860765, 3377)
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
	hK = Fn3568(m, w)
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
	hQ = Fn3568(m, Q)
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
	hU = Fn3602(m, w, Q)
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
	h2 = Fn3568(m, w)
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
	h8 = Fn3568(m, R)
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
	id = Fn3602(m, w, R)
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
	il = Fn3568(m, as)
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
	cf = *(*int32)(unsafe.Add(a, _consts[11]))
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
	iL = Fn3568(m, bw)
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
	iO = *(*int32)(unsafe.Add(a, _consts[12]))
	if iO <= ej {
		ci = 0
		goto m
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ej<<4)+uint32(_consts[13])))
	ci = iP
m:
	el = ci
	goto l
aT:
	aH = bv
	goto aU
aV:
	m.StepsLeft = b - 1
	i2 = Fn7109(m, aG, U, af, aH)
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
	Fn7131(m, ex)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jd = Fn7132(m, ex, 1)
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
	jl = Fn3602(m, bB, bA)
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
	js = Fn3568(m, aL)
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
	cv = *(*int32)(unsafe.Add(a, _consts[11]))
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
	jQ = Fn3568(m, bJ)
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
	jT = *(*int32)(unsafe.Add(a, _consts[12]))
	if jT <= eM {
		cy = 0
		goto o
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eM<<4)+uint32(_consts[13])))
	cy = jU
o:
	eO = cy
	goto n
bf:
	aO = bH
	goto bg
bh:
	m.StepsLeft = b - 1
	j7 = Fn7109(m, aN, ag, V, aO)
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
	aP = Fn6937(m, eV, ke, ah, kg-(kh+ak), S)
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
	kn = Fn7104(m, S, ah, aQ, bL)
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
	Fn7131(m, e0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ks = Fn7132(m, e0, 1)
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
	k0 = *(*int32)(unsafe.Add(a, _consts[14]))
	k1 = *(*int32)(unsafe.Add(a, _consts[15]))
	cU = k1
	cV = k0
	goto dM
dN:
	m.StepsLeft = b - 1
	k3 = Fn7527(m, cU, bS, cT, cV)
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
	ly = Fn3568(m, bU)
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
	lB = Fn3597(m, cW, cY)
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
	mb = *(*int32)(unsafe.Add(a, _consts[16]))
	bY = mb
	bZ = fu ^ aZ - fu
	goto d3
d4:
	c2 = 1
	m.StepsLeft = b - 1
	md = Fn3252(m, bY, c2, c2)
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
	mt = *(*int32)(unsafe.Add(a, _consts[17]))
	c5 = mt
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn3993(m, c5, 16797766, 0)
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
func Fn1661(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bF, bG, bH, bI, bJ, A, bK, bL, bM, bN, bO, bP, d, aO, aP int32
	var aQ, s, x, bQ, bR, bS, bT, bU, bV, bW, e, bX, bY, aR, S, H int32
	var b, bZ, b0, T, b1, aS, b2, b3, t, b4, b5, aT, b6, aU, b7, I int32
	var r, b8, aV, b9, aW, ca, cb, cc, cd, ce, U, cf, cg, V, ch, ci int32
	var cj, az, ck, cl, aX, cm, cn, aY, aZ, a0, a1, aA, co, cp, W, cq int32
	var cr, B, C, y, cs, a2, aB, X, ct, a3, D, a4, a5, a6, cu, cv int32
	var cw, cx, w, k, Y, u, cy, cz, cA, Z, cB, cC, cD, a7, cE, a8 int32
	var a9, ba, aa, cF, cG, cH, aC, cI, cJ, ab, cK, cL, ac, cM, cN, cO int32
	var aD, cP, cQ, cR, cS, cT, bb, bc, bd, aE, cU, cV, ad, cW, cX, J int32
	var K, cY, be, bf, aF, l, p, cZ, c0, ae, c1, c2, c3, af, ag, c4 int32
	var c5, c6, bg, ah, n, c7, c8, c9, bh, da, bi, db, L, dc, bj, dd int32
	var de, df, dg, dh, ai, di, dj, aj, dk, dl, dm, aG, dn, do, dp, dq int32
	var dr, bk, bl, bm, ds, dt, ak, du, dv, N, dw, q, dx, dy, dz, bn int32
	var dA, bo, dB, O, v, dC, bp, dD, dE, dF, dG, dH, al, dI, dJ, am int32
	var dK, dL, dM, aH, dN, dO, dP, dQ, dR, bq, br, bs, dS, dT, an, dU int32
	var dV, E, F, dW, dX, dY, ao, ap, dZ, d0, d1, bt, aq, o, d2, d3 int32
	var d4, bu, d5, bv, d6, P, d7, bw, d8, d9, ea, eb, ec, ar, ed, ee int32
	var as, ef, eg, eh, aI, ei, ej, ek, el, em, bx, by, bz, en, eo, at int32
	var ep, eq, Q, er, aJ, au, aK, aL, es, et, eu, ev, ew, av, R, aw int32
	var ex, bA, ey, ez, eA, eB, eC, ax, eD, eE, ay, eF, eG, eH, aM, eI int32
	var eJ, eK, eL, eM, bB, bC, bD, bE, eN, eO, aN, eP, eQ, f, g, h int32
	var i, j, eR, eS, eT, eU, eV, eW, G, eX, eY, eZ int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cl, cm, cQ, cS, do, dq, dO, dQ, ej, el, eJ, eL
	z = 0
	bF = m.G1
	if bF == 2 {
		goto j
	}
	d = l0
	aO = z
	aP = z
	aQ = z
	s = z
	x = z
k:
	bQ = m.G1
	if bQ == 2 {
		goto l
	}
	e = z
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	S = aO
	H = aP
	b = aQ
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	T = S
q:
	b1 = m.G1
	aS = 0
	if base.B2i32(b1 == aS)|base.B2i32(e == aS) != 0 {
		goto r
	}
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	I = T
	r = H
u:
	b8 = m.G1
	if I != 0 {
		goto v
	}
	aV = 1
w:
	if aV != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	U = I
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	V = U
C:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	az = V
E:
	ck = m.G1
	if ck == 0 {
		goto F
	}
	aZ = az
	a0 = s
G:
	a1 = aZ
	aA = a0
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	W = a1
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	B = W
	C = r
	y = aA
b:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	aB = B
	X = C
N:
	ct = m.G1
	if X != 0 {
		goto O
	}
	a3 = 1
P:
	if a3 != 0 {
		goto Q
	}
	bf = aB
	aF = X
	l = y
	p = x
R:
	cZ = m.G1
	if cZ == 0 {
		goto S
	}
	ae = bf
T:
	c1 = m.G1
	if c1 == 0 {
		goto U
	}
	af = ae
	ag = aF
V:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
X:
	c6 = m.G1
	if c6 == 0 {
		goto Y
	}
	ah = af
	n = ag
Z:
	c7 = m.G1
	if c7 == 0 {
		goto aa
	}
	L = ah
ab:
	dc = m.G1
	if L != 0 {
		goto ac
	}
	bj = 1
ad:
	if bj != 0 {
		goto ae
	}
af:
	dg = m.G1
	if dg == 0 {
		goto ag
	}
	ai = L
ah:
	di = m.G1
	if di == 0 {
		goto ai
	}
	aj = ai
aj:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
	aG = aj
al:
	dn = m.G1
	if dn == 0 {
		goto am
	}
	bl = aG
an:
	bm = bl
ao:
	ds = m.G1
	if ds == 0 {
		goto ap
	}
	ak = bm
aq:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 11) != 0 {
		goto ar
	}
as:
	N = ak
d:
	dw = m.G1
	if dw == 0 {
		goto at
	}
	O = N
	v = n
au:
	dC = m.G1
	if O != 0 {
		goto av
	}
	bp = 1
aw:
	if bp != 0 {
		goto ax
	}
ay:
	dG = m.G1
	if dG == 0 {
		goto az
	}
	al = O
aA:
	dI = m.G1
	if dI == 0 {
		goto aB
	}
	am = al
aC:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 13) != 0 {
		goto aD
	}
	aH = am
aE:
	dN = m.G1
	if dN == 0 {
		goto aF
	}
	br = aH
aG:
	bs = br
aH:
	dS = m.G1
	if dS == 0 {
		goto aI
	}
	an = bs
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 14) != 0 {
		goto aK
	}
aL:
	E = an
	F = v
c:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
	ao = E
	ap = F
aN:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 15) != 0 {
		goto aO
	}
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	aq = ao
	o = ap
aR:
	d2 = m.G1
	if d2 == 0 {
		goto aS
	}
	P = aq
aT:
	d7 = m.G1
	if P != 0 {
		goto aU
	}
	bw = 1
aV:
	if bw != 0 {
		goto aW
	}
aX:
	eb = m.G1
	if eb == 0 {
		goto aY
	}
	ar = P
aZ:
	ed = m.G1
	if ed == 0 {
		goto a0
	}
	as = ar
a1:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 17) != 0 {
		goto a2
	}
	aI = as
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	by = aI
a5:
	bz = by
a6:
	en = m.G1
	if en == 0 {
		goto a7
	}
	at = bz
a8:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 18) != 0 {
		goto a9
	}
ba:
	Q = at
e:
	er = m.G1
	if er == 0 {
		goto bb
	}
	av = Q
	R = o
	aw = p
bc:
	ex = m.G1
	if av != 0 {
		goto bd
	}
	bA = 1
be:
	if bA != 0 {
		goto bf
	}
bg:
	eB = m.G1
	if eB == 0 {
		goto bh
	}
	ax = av
bi:
	eD = m.G1
	if eD == 0 {
		goto bj
	}
	ay = ax
bk:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 20) != 0 {
		goto bl
	}
	aM = R
bm:
	eI = m.G1
	if eI == 0 {
		goto bn
	}
	bC = ay
bo:
	bD = bC
	bE = aM
bp:
	eN = m.G1
	if eN == 0 {
		goto bq
	}
	aN = bD
br:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 21) != 0 {
		goto bs
	}
g:
	m.StepsLeft = c
	return
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = bK
	aO = bP
	aP = bL
	aQ = bM
	s = bN
	x = bO
	goto k
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = j
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = i
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	m.StepsLeft = c
	return
l:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	e = bW
	goto m
n:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+116))
	S = base.B2i32(aR == 0)
	H = aR
	b = bY
	goto o
p:
	if S != 0 {
		B = S
		C = H
		y = s
		goto b
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+146)))
	T = b0 * 5
	goto q
r:
	m.StepsLeft = c - 1
	Fn1666(m, H, T)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = T
		g = H
		h = s
		i = x
		j = 0
		goto a
	}
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)+116))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(b4) <= uint32(t) {
		goto bt
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(b5) <= uint32(t) {
		goto bu
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(t) < uint32(b6)) {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(t))) = aU
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = t
		B = aU
		C = t
		y = s
		goto b
	}
bt:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	I = base.B2i32(b7 == 0)
	r = t
	goto u
bu:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = t
	B = aT
	C = t
	y = s
	goto b
v:
	aV = b8
	goto w
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto bv
	}
bw:
	cb = m.G1
	if cb == 0 {
		B = I
		C = r
		y = s
		goto b
	}
	goto y
bv:
	m.StepsLeft = c - 1
	Fn1663(m, b, r)
	a = m.M
	c = m.StepsLeft
	aW = 1
	ca = m.G1
	if ca == aW {
		f = I
		g = r
		h = s
		i = x
		j = aW
		goto a
	}
	goto bw
z:
	cd = base.B2i32(r == 0)
	if r == 0 {
		B = cd
		C = r
		y = s
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, _consts[18]))
	U = base.B2i32(ce == 0)
	goto A
B:
	if U != 0 {
		a1 = U
		aA = s
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, _consts[19]))
	V = cg
	goto C
D:
	m.StepsLeft = c - 1
	ci = m.T0[V].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		f = V
		g = r
		h = s
		i = x
		j = 2
		goto a
	}
	az = ci
	goto E
F:
	cl = 18699368
	aX = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aX - az
	cm = 18699404
	cn = *(*int32)(unsafe.Add(a, _consts[21]))
	aY = cn - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = aY
	aZ = aY
	a0 = aX
	goto G
I:
	cp = *(*int32)(unsafe.Add(a, _consts[22]))
	W = cp
	goto J
K:
	m.StepsLeft = c - 1
	m.T0[W].(func(*base.Module, int32))(m, r)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = W
		g = r
		h = aA
		i = x
		j = 3
		goto a
	}
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+228))
	aB = a2
	X = base.B2i32(a2 == 0)
	goto N
O:
	a3 = ct
	goto P
Q:
	D = aB
	a4 = X
	a5 = y
	a6 = x
bx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cu = m.G1
	if cu == 0 {
		goto by
	}
	w = D
	k = a4
	Y = a5
	u = a6
bz:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto bA
	}
bB:
	cA = m.G1
	if cA != 0 {
		goto bC
	}
	Z = base.B2i32(b == 0)
bD:
	cB = m.G1
	if cB == 0 {
		goto bE
	}
	aa = Z
bF:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 5) != 0 {
		goto bG
	}
bH:
	cH = m.G1
	if cH == 0 {
		J = aa
		K = u
		goto f
	}
	aC = aa
h:
	cI = m.G1
	if cI == 0 {
		goto bI
	}
	ab = aC
bJ:
	cK = m.G1
	if cK == 0 {
		goto bK
	}
	ac = ab
bL:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 6) != 0 {
		goto bM
	}
	aD = u
bN:
	cP = m.G1
	if cP == 0 {
		goto bO
	}
	bc = ac
bP:
	bd = bc
	aE = aD
bQ:
	cU = m.G1
	if cU == 0 {
		goto bR
	}
	ad = bd
bS:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 7) != 0 {
		goto bT
	}
bU:
	J = ad
	K = aE
f:
	cY = m.G1
	if w != 0 {
		goto bV
	}
	be = 1
bW:
	if be == 0 {
		D = w
		a4 = k
		a5 = J
		a6 = K
		goto bx
	}
	bf = w
	aF = k
	l = J
	p = K
	goto R
by:
	cv = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	w = cv
	k = D
	Y = cw
	u = cx
	goto bz
bA:
	m.StepsLeft = c - 1
	Fn1667(m, b, u, Y)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		f = w
		g = k
		h = Y
		i = u
		j = 4
		goto a
	}
	goto bB
bC:
	Z = Y
	goto bD
bE:
	if Z != 0 {
		aC = Z
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(cC) <= uint32(k) {
		goto bX
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(cD) <= uint32(k) {
		goto bY
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(k) < uint32(cE)) {
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(k))) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = k
		J = a8
		K = u
		goto f
	}
bX:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ba = base.B2i32(a9 == 0)
	if a9 == 0 {
		aC = ba
		goto h
	}
	aa = ba
	goto bF
bY:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = k
	J = a7
	K = u
	goto f
bG:
	m.StepsLeft = c - 1
	Fn1663(m, b, k)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		f = w
		g = k
		h = aa
		i = u
		j = 5
		goto a
	}
	goto bH
bI:
	cJ = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = base.B2i32(cJ == 0)
	goto bJ
bK:
	if ab != 0 {
		bd = ab
		aE = u
		goto bQ
	}
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = cL
	goto bL
bM:
	m.StepsLeft = c - 1
	cN = m.T0[ac].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		f = w
		g = k
		h = ac
		i = u
		j = 6
		goto a
	}
	aD = cN
	goto bN
bO:
	cQ = 18699368
	cR = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = cR - aD
	cS = 18699404
	cT = *(*int32)(unsafe.Add(a, _consts[21]))
	bb = cT - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = bb
	bc = bb
	goto bP
bR:
	cV = *(*int32)(unsafe.Add(a, _consts[22]))
	ad = cV
	goto bS
bT:
	m.StepsLeft = c - 1
	m.T0[ad].(func(*base.Module, int32))(m, k)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = w
		g = k
		h = ad
		i = aE
		j = 7
		goto a
	}
	goto bU
bV:
	be = cY
	goto bW
S:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+151)))
	ae = base.B2i32(c0 == 0)
	goto T
U:
	if ae != 0 {
		E = ae
		F = aF
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	af = c3
	ag = c2
	goto V
W:
	m.StepsLeft = c - 1
	Fn1666(m, ag, af)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = af
		g = ag
		h = l
		i = p
		j = 8
		goto a
	}
	goto X
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ah = base.B2i32(bg == 0)
	n = bg
	goto Z
aa:
	if ah != 0 {
		N = ah
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(c8) <= uint32(n) {
		goto bZ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(c9) <= uint32(n) {
		goto b0
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(n) < uint32(da)) {
		bi = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(n))) = bi
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = n
		N = bi
		goto d
	}
bZ:
	db = *(*int32)(unsafe.Add(a, uint32(b)+552))
	L = base.B2i32(db == 0)
	goto ab
b0:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = n
	N = bh
	goto d
ac:
	bj = dc
	goto ad
ae:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 9) != 0 {
		goto b1
	}
b2:
	df = m.G1
	if df == 0 {
		N = L
		goto d
	}
	goto af
b1:
	m.StepsLeft = c - 1
	Fn1663(m, b, n)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		f = L
		g = n
		h = l
		i = p
		j = 9
		goto a
	}
	goto b2
ag:
	dh = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = base.B2i32(dh == 0)
	goto ah
ai:
	if ai != 0 {
		bm = ai
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, _consts[19]))
	aj = dj
	goto aj
ak:
	m.StepsLeft = c - 1
	dl = m.T0[aj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		f = aj
		g = n
		h = l
		i = p
		j = 10
		goto a
	}
	aG = dl
	goto al
am:
	do = 18699368
	dp = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = dp - aG
	dq = 18699404
	dr = *(*int32)(unsafe.Add(a, _consts[21]))
	bk = dr - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = bk
	bl = bk
	goto an
ap:
	dt = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = dt
	goto aq
ar:
	m.StepsLeft = c - 1
	m.T0[ak].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = ak
		g = n
		h = l
		i = p
		j = 11
		goto a
	}
	goto as
at:
	q = *(*int32)(unsafe.Add(a, uint32(d)+204))
	dx = base.B2i32(q == 0)
	if q == 0 {
		E = dx
		F = q
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(dy) <= uint32(q) {
		goto b3
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(dz) <= uint32(q) {
		goto b4
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(q) < uint32(dA)) {
		bo = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(q))) = bo
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = q
		E = bo
		F = q
		goto c
	}
b3:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+552))
	O = base.B2i32(dB == 0)
	v = q
	goto au
b4:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = q
	E = bn
	F = q
	goto c
av:
	bp = dC
	goto aw
ax:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 12) != 0 {
		goto b5
	}
b6:
	dF = m.G1
	if dF == 0 {
		E = O
		F = v
		goto c
	}
	goto ay
b5:
	m.StepsLeft = c - 1
	Fn1663(m, b, v)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		f = O
		g = v
		h = l
		i = p
		j = 12
		goto a
	}
	goto b6
az:
	dH = *(*int32)(unsafe.Add(a, _consts[18]))
	al = base.B2i32(dH == 0)
	goto aA
aB:
	if al != 0 {
		bs = al
		goto aH
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[19]))
	am = dJ
	goto aC
aD:
	m.StepsLeft = c - 1
	dL = m.T0[am].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		f = am
		g = v
		h = l
		i = p
		j = 13
		goto a
	}
	aH = dL
	goto aE
aF:
	dO = 18699368
	dP = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = dP - aH
	dQ = 18699404
	dR = *(*int32)(unsafe.Add(a, _consts[21]))
	bq = dR - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = bq
	br = bq
	goto aG
aI:
	dT = *(*int32)(unsafe.Add(a, _consts[22]))
	an = dT
	goto aJ
aK:
	m.StepsLeft = c - 1
	m.T0[an].(func(*base.Module, int32))(m, v)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		f = an
		g = v
		h = l
		i = p
		j = 14
		goto a
	}
	goto aL
aM:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ao = dY
	ap = dX
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn1667(m, b, ap, ao)
	a = m.M
	c = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		f = ao
		g = ap
		h = l
		i = p
		j = 15
		goto a
	}
	goto aP
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+200))
	aq = base.B2i32(bt == 0)
	o = bt
	goto aR
aS:
	if aq != 0 {
		Q = aq
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(d3) <= uint32(o) {
		goto b7
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(d4) <= uint32(o) {
		goto b8
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(o) < uint32(d5)) {
		bv = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(o))) = bv
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
		Q = bv
		goto e
	}
b7:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	P = base.B2i32(d6 == 0)
	goto aT
b8:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = o
	Q = bu
	goto e
aU:
	bw = d7
	goto aV
aW:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 16) != 0 {
		goto b9
	}
ca:
	ea = m.G1
	if ea == 0 {
		Q = P
		goto e
	}
	goto aX
b9:
	m.StepsLeft = c - 1
	Fn1663(m, b, o)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = P
		g = o
		h = l
		i = p
		j = 16
		goto a
	}
	goto ca
aY:
	ec = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = base.B2i32(ec == 0)
	goto aZ
a0:
	if ar != 0 {
		bz = ar
		goto a6
	}
	ee = *(*int32)(unsafe.Add(a, _consts[19]))
	as = ee
	goto a1
a2:
	m.StepsLeft = c - 1
	eg = m.T0[as].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		f = as
		g = o
		h = l
		i = p
		j = 17
		goto a
	}
	aI = eg
	goto a3
a4:
	ej = 18699368
	ek = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = ek - aI
	el = 18699404
	em = *(*int32)(unsafe.Add(a, _consts[21]))
	bx = em - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = bx
	by = bx
	goto a5
a7:
	eo = *(*int32)(unsafe.Add(a, _consts[22]))
	at = eo
	goto a8
a9:
	m.StepsLeft = c - 1
	m.T0[at].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		f = at
		g = o
		h = l
		i = p
		j = 18
		goto a
	}
	goto ba
bb:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aJ != 0 {
		aL = p
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = aK
	if aK == 0 {
		aL = au
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = au
	aL = au
i:
	es = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(es) <= uint32(d) {
		goto cb
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(et) <= uint32(d) {
		goto cc
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(ev)) {
		ew = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ew
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		m.StepsLeft = c
		return
	}
cb:
	av = base.B2i32(aJ == 0)
	R = aJ
	aw = aL
	goto bc
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
bd:
	bA = ex
	goto be
bf:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 19) != 0 {
		goto cd
	}
ce:
	eA = m.G1
	if eA == 0 {
		goto cf
	}
	goto bg
cd:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		f = av
		g = R
		h = l
		i = aw
		j = 19
		goto a
	}
	goto ce
cf:
	m.StepsLeft = c
	return
bh:
	eC = *(*int32)(unsafe.Add(a, _consts[18]))
	ax = base.B2i32(eC == 0)
	goto bi
bj:
	if ax != 0 {
		bD = ax
		bE = R
		goto bp
	}
	eE = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = eE
	goto bk
bl:
	m.StepsLeft = c - 1
	eG = m.T0[ay].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = ay
		g = R
		h = l
		i = aw
		j = 20
		goto a
	}
	aM = eG
	goto bm
bn:
	eJ = 18699368
	eK = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = eK - aM
	eL = 18699404
	eM = *(*int32)(unsafe.Add(a, _consts[21]))
	bB = eM - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = bB
	bC = bB
	goto bo
bq:
	eO = *(*int32)(unsafe.Add(a, _consts[22]))
	aN = eO
	goto br
bs:
	m.StepsLeft = c - 1
	m.T0[aN].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = aN
		g = bE
		h = l
		i = aw
		j = 21
		goto a
	}
	goto g
	goto g
}
func Fn1852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a0, a1, l, dj, H, I, J, a2, dk, dl, a3, a4, n, K, a5, dm int32
	var dn, do, L, h, i, a6, a7, N, a8, a9, O, P, ba, dp, dq, bb int32
	var bc, bd, be, bf, bg, bh, o, dr, ds, Q, R, S, bi, dt, du, bj int32
	var bk, T, bl, j, bm, bn, U, bo, bp, V, W, bq, dv, dw, br, bs int32
	var bt, bu, bv, bw, bx, p, dx, dy, X, Y, Z, by, dz, dA, bz, bA int32
	var aa, bB, bC, ab, q, bD, bE, bF, ac, bG, bH, ad, bI, dB, dC, bJ int32
	var bK, bL, bM, bN, bO, bP, r, dD, dE, ae, af, ag, bQ, dF, dG, bR int32
	var bS, ah, bT, bU, ai, aj, s, bV, bW, bX, dH, dI, t, bY, bZ, dJ int32
	var dK, ak, u, al, b0, dL, dM, v, am, b1, dN, an, b2, b3, ao, b4 int32
	var b5, b6, ap, b7, dO, dP, b8, b9, ca, cb, cc, cd, w, dQ, dR, aq int32
	var ar, as, ce, dS, dT, dU, cf, cg, dV, ch, dW, dX, dY, at, ci, cj int32
	var au, ck, cl, cm, av, cn, dZ, d0, co, cp, cq, cr, cs, ct, x, d1 int32
	var d2, aw, ax, ay, cu, d3, d4, d5, cv, cw, d6, cx, az, aA, k, cy int32
	var cz, aB, cA, cB, cC, aC, aD, cD, d7, d8, cE, cF, cG, cH, cI, cJ int32
	var cK, y, d9, ea, aE, aF, aG, cL, eb, ec, cM, cN, aH, cO, cP, aI int32
	var aJ, aK, aL, aM, aN, aO, f, g, ed, c, d, ee, ef, z, aP, cQ int32
	var eg, eh, ei, aQ, cR, cS, aR, cT, cU, cV, aS, cW, ej, ek, cX, cY int32
	var cZ, c0, c1, c2, A, el, em, aT, aU, aV, c3, en, eo, ep, c4, c5 int32
	var eq, c6, e, B, aW, c7, er, es, C, aX, c8, et, eu, D, aY, c9 int32
	var ev, ew, E, da, ex, ey, db, dc, dd, de, df, dg, F, ez, eA, G int32
	var aZ, dh, eB, eC, eD, di, eE int32
	if l2 != 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(L)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 0 {
		goto A
	}
	a6 = 0
	a7 = i
	N = l1 + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = (a6 + a7&223) * -1640531535
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a9 != 0 {
		a6 = a8
		a7 = a9
		N = N + 1
		goto B
	}
	O = a8
C:
	P = h + 8
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ba != 0 {
		goto D
	}
	bc = h + 12
	bd = h + 16
E:
	be = 18699764
	bf = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bf == 0 {
		T = be
		goto d
	}
	bg = bd
	bh = bf
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if O != dr {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Q = l1
	R = ds
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if S == bi {
		goto H
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[23]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[23]))))
	if dt != du {
		goto i
	}
I:
	bj = 1
	Q = Q + bj
	R = R + bj
	goto G
J:
	B = 7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))))
	if aW == c7 {
		goto L
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[23]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[23]))))
	if er == es {
		goto j
	}
	C = 7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[25]))))
	if aX == c8 {
		goto N
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[23]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[23]))))
	if et == eu {
		goto k
	}
	D = 7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	if aY == c9 {
		goto P
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[23]))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[23]))))
	if ev == ew {
		goto l
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
m:
	k = *(*int32)(unsafe.Add(a, uint32(aA+az<<4)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cy == 0 {
		goto Q
	}
	cz = 0
	aB = l1 + 1
	cA = cy
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = (cz + cA&223) * -1640531535
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cC != 0 {
		cz = cB
		aB = aB + 1
		cA = cC
		goto R
	}
	aC = cB
S:
	aD = k + 8
	cD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cD != 0 {
		goto T
	}
	cF = k + 12
	cG = k + 16
U:
	cH = 18699764
	cI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cI == 0 {
		aH = cH
		goto e
	}
	cJ = cI
	cK = cG
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aC != d9 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aE = l1
	aF = ea
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aG == cL {
		goto X
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[23]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[23]))))
	if eb != ec {
		goto n
	}
Y:
	cM = 1
	aE = aE + cM
	aF = aF + cM
	goto W
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < a0 {
		goto Z
	}
aa:
	n = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))))
	if K == a5 {
		goto ac
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[23]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[23]))))
	if dm == dn {
		goto o
	}
	m.StepsLeft = b
	return 0
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a1+l<<4)))
	H = l2
	I = dj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J == a2 {
		goto af
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[23]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[23]))))
	if dk != dl {
		goto ag
	}
ah:
	a3 = 1
	H = H + a3
	I = I + a3
	goto ae
ag:
	a4 = l + 1
	if a4 != a0 {
		l = a4
		goto ad
	}
	goto aa
af:
	if J != 0 {
		goto ah
	}
	az = l
	aA = a1
	goto m
o:
	n = n + 1
	goto ab
ai:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = 0
	aA = do
	goto m
ac:
	if K == 0 {
		goto ai
	}
	goto o
A:
	O = 0
	goto C
D:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	dq = base.I32_rem_u_s(O, dp)
	bb = ba + dq<<3
	bc = bb
	bd = bb + 4
	goto E
d:
	bl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bl != 0 {
		e = bl
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if i == 0 {
		goto aj
	}
	bm = 0
	bn = i
	U = l1 + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = (bm + bn&223) * -1640531535
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bp != 0 {
		bm = bo
		bn = bp
		U = U + 1
		goto ak
	}
	V = bo
al:
	W = j + 8
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bq != 0 {
		goto am
	}
	bs = j + 12
	bt = j + 16
an:
	bu = 18699764
	bv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bv == 0 {
		aa = bu
		goto f
	}
	bw = bt
	bx = bv
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(bw)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V != dx {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = l1
	Y = dy
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Z == by {
		goto aq
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[23]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[23]))))
	if dz != dA {
		goto p
	}
ar:
	bz = 1
	X = X + bz
	Y = Y + bz
	goto ap
as:
	T = be
	goto d
i:
	bk = bh - 1
	if bk != 0 {
		bg = o
		bh = bk
		goto F
	}
	goto as
H:
	if S != 0 {
		goto I
	}
	T = o
	goto d
aj:
	V = 0
	goto al
am:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	dw = base.I32_rem_u_s(V, dv)
	br = bq + dw<<3
	bs = br
	bt = br + 4
	goto an
f:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bB != 0 {
		e = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 3 <= bC {
		goto at
	}
au:
	ai = 0
	if l1 == ai {
		goto av
	}
	aj = l1
	s = 16912414
	bV = 8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bW == 0 {
		goto ax
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[23]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[23]))))
	if bX != dI {
		bZ = bX
		goto q
	}
	t = 1
	bY = bV - t
	if uint32(t) < uint32(bY) {
		aj = aj + t
		s = s + t
		bV = bY
		goto aw
	}
	ak = 0
r:
	if ak != 0 {
		e = ai
		goto a
	}
	u = 7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))))
	if al == b0 {
		goto az
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[23]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[23]))))
	if dL == dM {
		goto s
	}
	v = 7
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))))
	if am == b1 {
		goto aB
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[23]))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[23]))))
	if dW != dX {
		e = ai
		goto a
	}
aC:
	v = v + 1
	goto aA
aD:
	aa = bu
	goto f
p:
	bA = bx - 1
	if bA != 0 {
		bw = p
		bx = bA
		goto ao
	}
	goto aD
aq:
	if Z != 0 {
		goto ar
	}
	aa = p
	goto f
at:
	ab = 2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(L+ab<<4)+12))
	bD = 0
	if i != 0 {
		goto aF
	}
	ad = bD
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bI != 0 {
		goto aH
	}
	bK = q + 12
	bL = q + 16
aI:
	bM = 18699764
	bN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bN == 0 {
		ah = bM
		goto g
	}
	bO = bL
	bP = bN
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ad != dD {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = l1
	af = dE
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ag == bQ {
		goto aL
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[23]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[23]))))
	if dF != dG {
		goto t
	}
aM:
	bR = 1
	ae = ae + bR
	af = af + bR
	goto aK
aF:
	bE = bD
	bF = i
	ac = l1 + 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = (bE + bF&223) * -1640531535
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bH != 0 {
		bE = bG
		bF = bH
		ac = ac + 1
		goto aN
	}
	ad = bG
	goto aG
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dC = base.I32_rem_u_s(ad, dB)
	bJ = bI + dC<<3
	bK = bJ
	bL = bJ + 4
	goto aI
g:
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bT != 0 {
		e = bT
		goto a
	}
	bU = ab + 1
	if bU != bC {
		ab = bU
		goto aE
	}
	goto au
aO:
	ah = bM
	goto g
t:
	bS = bP - 1
	if bS != 0 {
		bO = r
		bP = bS
		goto aJ
	}
	goto aO
aL:
	if ag != 0 {
		goto aM
	}
	ah = r
	goto g
av:
	ak = -1
	goto r
q:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[23]))))
	ak = bZ - dK
	goto r
ax:
	bZ = 0
	goto q
s:
	u = u + 1
	goto ay
aP:
	dY = 16826228
	at = 0
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if ci == at {
		goto aQ
	}
	cj = ci
	au = 16826229
	ck = at
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = (ck + cj&223) * -1640531535
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cm != 0 {
		cj = cm
		au = au + 1
		ck = cl
		goto aR
	}
	av = cl
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cn != 0 {
		goto aT
	}
	cp = j + 12
	cq = j + 16
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cr != 0 {
		goto aV
	}
aW:
	d6 = *(*int32)(unsafe.Add(a, _consts[28]))
	cx = d6
aX:
	m.StepsLeft = b
	return cx
az:
	if al == 0 {
		goto aP
	}
	goto s
aB:
	if am != 0 {
		goto aC
	}
	dN = 16826209
	an = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if b2 == an {
		goto aY
	}
	b3 = b2
	ao = 16826210
	b4 = an
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = (b4 + b3&223) * -1640531535
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if b6 != 0 {
		b3 = b6
		ao = ao + 1
		b4 = b5
		goto aZ
	}
	ap = b5
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if b7 != 0 {
		goto a1
	}
	b9 = h + 12
	ca = h + 16
a2:
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if cb != 0 {
		goto a3
	}
a4:
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
	ch = dV
a5:
	m.StepsLeft = b
	return ch
aY:
	ap = an
	goto a0
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	dP = base.I32_rem_u_s(ap, dO)
	b8 = b7 + dP<<3
	b9 = b8
	ca = b8 + 4
	goto a2
a3:
	cc = ca
	cd = cb
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(cc)))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ap != dQ {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aq = dR
	ar = dN
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as == ce {
		goto a8
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[23]))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[23]))))
	if dT != dU {
		goto u
	}
a9:
	cf = 1
	aq = aq + cf
	ar = ar + cf
	goto a7
u:
	cg = cd - 1
	if cg != 0 {
		cc = w
		cd = cg
		goto a6
	}
	goto a4
a8:
	if as != 0 {
		goto a9
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = dS
	goto a5
aQ:
	av = at
	goto aS
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	d0 = base.I32_rem_u_s(av, dZ)
	co = cn + d0<<3
	cp = co
	cq = co + 4
	goto aU
aV:
	cs = cq
	ct = cr
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(cs)))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if av != d1 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aw = d2
	ax = dY
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == cu {
		goto bc
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[23]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[23]))))
	if d4 != d5 {
		goto v
	}
bd:
	cv = 1
	aw = aw + cv
	ax = ax + cv
	goto bb
v:
	cw = ct - 1
	if cw != 0 {
		cs = x
		ct = cw
		goto ba
	}
	goto aW
bc:
	if ay != 0 {
		goto bd
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cx = d3
	goto aX
Q:
	aC = 0
	goto S
T:
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d8 = base.I32_rem_u_s(aC, d7)
	cE = cD + d8<<3
	cF = cE
	cG = cE + 4
	goto U
e:
	cO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if cO != 0 {
		e = cO
		goto a
	}
	cP = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aI == cP {
		goto be
	}
	if aI&223 != 83 {
		goto bf
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aJ == 0 {
		goto bg
	}
	if aJ&223 != 81 {
		goto bh
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aK == 0 {
		goto bi
	}
	if aK&223 != 76 {
		goto bj
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aL == 0 {
		goto bk
	}
	if aL&223 != 73 {
		goto bl
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aM == 0 {
		goto bm
	}
	if aM&223 != 84 {
		goto bn
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aN == 0 {
		goto bo
	}
	if aN&223 != 69 {
		goto bp
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aO == 0 {
		goto bq
	}
	if aO == 95 {
		goto br
	}
	f = aO + 17925552
	g = 16912420
c:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = g
	d = ed
b:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[23]))))
	if d != ef {
		e = cP
		goto a
	}
br:
	if az == 1 {
		goto J
	}
	z = 7
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[25]))))
	if aP == cQ {
		goto bt
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[23]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[23]))))
	if eg == eh {
		goto w
	}
	m.StepsLeft = b
	return 0
bu:
	aH = cH
	goto e
n:
	cN = cJ - 1
	if cN != 0 {
		cJ = cN
		cK = y
		goto V
	}
	goto bu
X:
	if aG != 0 {
		goto Y
	}
	aH = y
	goto e
be:
	c = 16912414
	d = 0
	goto b
bf:
	f = aI + 17925552
	g = 16912414
	goto c
bg:
	c = 16912415
	d = 0
	goto b
bh:
	f = aJ + 17925552
	g = 16912415
	goto c
bi:
	c = 16912416
	d = 0
	goto b
bj:
	f = aK + 17925552
	g = 16912416
	goto c
bk:
	c = 16912417
	d = 0
	goto b
bl:
	f = aL + 17925552
	g = 16912417
	goto c
bm:
	c = 16912418
	d = 0
	goto b
bn:
	f = aM + 17925552
	g = 16912418
	goto c
bo:
	c = 16912419
	d = 0
	goto b
bp:
	f = aN + 17925552
	g = 16912419
	goto c
bq:
	c = 16912420
	d = 0
	goto b
w:
	z = z + 1
	goto bs
bv:
	ei = 16826228
	aQ = 0
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if cR == aQ {
		goto bw
	}
	cS = cR
	aR = 16826229
	cT = aQ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = (cT + cS&223) * -1640531535
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cV != 0 {
		cS = cV
		aR = aR + 1
		cT = cU
		goto bx
	}
	aS = cU
by:
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cW != 0 {
		goto bz
	}
	cY = k + 12
	cZ = k + 16
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if c0 != 0 {
		goto bB
	}
bC:
	eq = *(*int32)(unsafe.Add(a, _consts[28]))
	c6 = eq
bD:
	e = c6
	goto a
bt:
	if aP == 0 {
		goto bv
	}
	goto w
bw:
	aS = aQ
	goto by
bz:
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	ek = base.I32_rem_u_s(aS, ej)
	cX = cW + ek<<3
	cY = cX
	cZ = cX + 4
	goto bA
bB:
	c1 = cZ
	c2 = c0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c1)))
	el = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aS != el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aT = em
	aU = ei
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV == c3 {
		goto bG
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[23]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[23]))))
	if eo != ep {
		goto x
	}
bH:
	c4 = 1
	aT = aT + c4
	aU = aU + c4
	goto bF
x:
	c5 = c2 - 1
	if c5 != 0 {
		c1 = A
		c2 = c5
		goto bE
	}
	goto bC
bG:
	if aV != 0 {
		goto bH
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c6 = en
	goto bD
j:
	B = B + 1
	goto K
h:
	E = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	da = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if da != 0 {
		goto bI
	}
	dc = E + 12
	dd = E + 16
bJ:
	de = *(*int32)(unsafe.Add(a, uint32(dc)))
	if de != 0 {
		goto bK
	}
bL:
	eE = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b
	return eE
L:
	if aW == 0 {
		goto h
	}
	goto j
k:
	C = C + 1
	goto M
N:
	if aX == 0 {
		goto h
	}
	goto k
l:
	D = D + 1
	goto O
P:
	if aY == 0 {
		goto h
	}
	goto l
bI:
	ex = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ey = base.I32_rem_u_s(int32(1927239730), ex)
	db = da + ey<<3
	dc = db
	dd = db + 4
	goto bJ
bK:
	df = de
	dg = dd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(dg)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ez != 1927239730 {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+eA))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[29]))))
	if aZ == dh {
		goto bO
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23]))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[23]))))
	if eC != eD {
		goto y
	}
bP:
	G = G + 1
	goto bN
y:
	di = df - 1
	if di != 0 {
		df = di
		dg = F
		goto bM
	}
	goto bL
bO:
	if aZ != 0 {
		goto bP
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b
	return eB
}
func Fn1934(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, dt, du, dv, dw, dx, h, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, c, f, bX, bY, bZ, b0, b1, E, r, o, j, dJ, dK, dL int32
	var dM, dN, dO, dP, p, dQ, dR, b2, b3, F, a5, b, a6, dS, b4, b5 int32
	var a7, G, e, dT, a8, dU, b6, b7, a9, dV, dW, b8, dX, dY, b9, dZ int32
	var ba, ca, d0, T, s, as, d1, cb, d2, d3, at, au, H, d4, cc, d5 int32
	var d6, I, d7, d8, cd, d9, ce, cf, cg, ch, ea, eb, ec, av, aw, ax int32
	var ed, ee, ci, ef, cj, ay, bb, bc, eg, ck, cl, cm, cn, co, eh, cp int32
	var bd, cq, be, U, V, ei, ej, cr, cs, ct, cu, cv, bf, bg, ek, cw int32
	var el, em, en, bh, az, bi, bj, eo, cx, cy, cz, cA, bk, ep, eq, cB int32
	var er, aA, aB, aC, es, bl, bm, et, eu, t, aD, aE, J, W, ev, ew int32
	var ex, K, ey, ez, cC, eA, cD, cE, cF, cG, bn, bo, eB, eC, eD, aF int32
	var aG, aH, eE, eF, eG, cH, aI, aJ, bp, bq, aK, eH, cI, br, bs, bt int32
	var bu, L, eI, aL, cJ, N, bv, aM, cK, cL, cM, cN, cO, O, q, l int32
	var n, P, eJ, eK, cP, eL, aN, aO, X, eM, bw, eN, eO, eP, aP, u int32
	var Q, R, eQ, eR, eS, Y, eT, cQ, eU, cR, cS, cT, aQ, eV, eW, eX int32
	var aR, Z, aa, eY, eZ, e0, bx, e1, cU, cV, cW, cX, e2, cY, ab, ac int32
	var ad, ae, e3, by, af, e4, cZ, bz, bA, ag, ah, ai, aj, ak, e5, e6 int32
	var bB, e7, c0, bC, c1, c2, c3, c4, c5, e8, c6, e9, bD, aS, bE, bF int32
	var bG, bH, bI, fa, c7, al, bJ, bK, bL, bM, bN, bO, fb, fc, aT, fd int32
	var c8, fe, ff, fg, S, aU, aV, fh, fi, fj, am, fk, c9, fl, da, db int32
	var dc, fm, fn, fo, bP, aW, bQ, fp, fq, fr, dd, aX, fs, de, ft, df int32
	var bR, dg, aY, fu, dh, fv, di, g, fw, v, w, x, y, z, A, B int32
	var C, fx, fy, fz, fA, fB, fC, i, fD, fE, fF int32
	var fG, aZ, dj, a0, dk, an, bS, bT, dl, ao, bU, bV, dm, dn, ap, do int64
	var a1, dp, aq, a2, dq, ar, a3, dr, bW, ds, a4, D int64
	k = 0
	dt = m.G1
	if dt == 2 {
		goto j
	}
	c = l0
	f = l1
	bX = k
	bY = k
	bZ = k
	b0 = k
	b1 = k
	E = k
	r = k
	o = k
	j = k
	aZ = 0
k:
	dJ = m.G1
	if dJ == 2 {
		goto l
	}
	p = k
m:
	dQ = m.G1
	if dQ == 0 {
		goto n
	}
	F = bX
	a5 = bY
	b = bZ
	a6 = b1
o:
	dS = m.G1
	if dS == 0 {
		goto p
	}
	a7 = a5
	G = b0
	e = a6
q:
	dT = m.G1
	if dT == 0 {
		goto r
	}
	T = F
	s = a7
	as = G
	a0 = aZ
s:
	d1 = m.G1
	if d1 == 0 {
		goto t
	}
	at = T
	au = as
	H = E
	an = a0
u:
	d4 = m.G1
	cc = 0
	if base.B2i32(d4 == cc)|base.B2i32(p == cc) != 0 {
		goto v
	}
	I = at
w:
	d7 = m.G1
	if d7 == 0 {
		goto x
	}
	cf = I
	cg = au
	ch = H
	bS = an
y:
	ea = m.G1
	if ea == 0 {
		goto z
	}
	av = cf
	aw = cg
	ax = ch
A:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
	cj = av
C:
	ay = cj
	bb = aw
	bc = ax
	bT = bS
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	cl = ay
F:
	cm = cl
	cn = bb
	co = bc
	dl = bT
G:
	eh = m.G1
	if eh == 0 {
		goto H
	}
	be = cm
	U = cn
	V = co
	ao = dl
f:
	ei = m.G1
	if ei == 0 {
		goto I
	}
	ct = be
J:
	cu = ct
	cv = s
	bf = U
	bg = V
	bU = ao
K:
	ek = m.G1
	if ek == 0 {
		goto L
	}
	bh = cu
	az = cv
	bi = bf
	bj = bg
	bV = bU
M:
	eo = m.G1
	if az != 0 {
		goto N
	}
	cx = 1
O:
	if cx == 0 {
		bz = bh
		bA = az
		ag = bi
		ah = bj
		ai = r
		aj = o
		ak = j
		a3 = bV
		goto g
	}
	cy = bh
	cz = az
	cA = bi
	bk = bj
	dm = bV
P:
	ep = m.G1
	if ep == 0 {
		goto Q
	}
	aA = cy
	aB = cz
	aC = cA
	ap = dm
R:
	es = m.G1
	if es == 0 {
		goto S
	}
	t = aA
	aD = aB
	aE = aC
	J = bk
	W = r
T:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
	K = aD
V:
	ey = m.G1
	if ey == 0 {
		goto W
	}
	cE = t
	cF = K
	cG = aE
	bn = J
	bo = W
X:
	eB = m.G1
	if eB == 0 {
		goto Y
	}
	aF = cE
	aG = cF
	aH = cG
Z:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(p == 3) != 0 {
		goto aa
	}
	cH = aG
ab:
	aI = aF
	aJ = cH
	bp = aH
	bq = bn
	aK = bo
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	br = aI
	bs = aJ
	bt = bp
	bu = bq
	L = aK
h:
	eI = m.G1
	if eI == 0 {
		goto ae
	}
	cL = br
	cM = bs
	cN = bt
	cO = bu
af:
	O = cL
	q = cM
	l = cN
	n = cO
	P = L
c:
	eJ = m.G1
	if eJ == 0 {
		goto ag
	}
	aN = O
	aO = P
	X = o
	a1 = ap
ah:
	eM = m.G1
	if eM == 0 {
		goto ai
	}
	aP = aN
	u = aO
	Q = X
	R = j
	aq = a1
aj:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(p == 4) != 0 {
		goto ak
	}
	Y = aP
al:
	eT = m.G1
	if eT == 0 {
		goto am
	}
	cR = Y
	cS = u
	cT = Q
	aQ = R
	a2 = aq
an:
	eV = m.G1
	if eV == 0 {
		goto ao
	}
	aR = cR
	Z = cS
	aa = cT
ap:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(p == 5) != 0 {
		goto aq
	}
	bx = aR
ar:
	e1 = m.G1
	if e1 == 0 {
		ab = bx
		ac = Z
		ad = aa
		ae = aQ
		ar = a2
		goto d
	}
	cU = bx
	cV = Z
	cW = aa
	cX = aQ
	dq = a2
as:
	e2 = m.G1
	if e2 != 0 {
		goto at
	}
	cY = 1
au:
	ab = cY
	ac = cV
	ad = cW
	ae = cX
	ar = dq
d:
	e3 = m.G1
	if e3 == 0 {
		goto av
	}
	bz = ab
	bA = q
	ag = l
	ah = n
	ai = ac
	aj = ad
	ak = ae
	a3 = ar
g:
	e5 = m.G1
	if e5 == 0 {
		goto aw
	}
	c0 = bz
	bC = bA
	c1 = ag
	c2 = ah
	c3 = ai
	c4 = aj
	c5 = ak
	dr = a3
ax:
	e8 = m.G1
	if e8 == 0 {
		goto ay
	}
	bD = c0
	aS = bC
	bE = c1
	bF = c2
	bG = c3
	bH = c4
	bI = c5
	bW = dr
i:
	fa = m.G1
	if fa != 0 {
		goto az
	}
	ds = 510
	c7 = aS + 2
aA:
	al = aS
	bJ = bE
	bK = bF
	bL = bG
	bM = bH
	bN = bI
	a4 = ds
	bO = c7
aB:
	fb = m.G1
	if fb == 0 {
		goto aC
	}
	aT = bO
aD:
	fd = m.G1
	if fd == 0 {
		goto aE
	}
	S = aT
	aU = al
	aV = bJ
aF:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(p == 6) != 0 {
		goto aG
	}
	am = aU
aH:
	fk = m.G1
	if fk == 0 {
		goto aI
	}
	da = S
	db = am
	dc = aV
aJ:
	fm = m.G1
	if fm == 0 {
		goto aK
	}
	bP = da
	aW = db
	bQ = dc
aL:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(p == 7) != 0 {
		goto aM
	}
	dd = aW
aN:
	aX = dd
aO:
	fs = m.G1
	if fs|aX == 0 {
		aY = aX
		goto e
	}
	de = aX
aP:
	ft = m.G1
	if ft == 0 {
		goto aQ
	}
	aY = de
e:
	fu = m.G1
	if fu == 0 {
		goto aR
	}
aS:
	dh = aY
aT:
	fv = m.G1
	if fv != 0 {
		goto aU
	}
	di = 0
aV:
	g = di
a:
	fw = m.G1
	if fw == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 52
	dx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fG = *(*int64)(unsafe.Add(a, uint32(h)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = dy
	f = dI
	bX = dz
	bY = dB
	bZ = dA
	b0 = dC
	b1 = dD
	E = dE
	r = dF
	o = dG
	j = dH
	aZ = fG
	goto k
b:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = C
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = B
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 52
	m.StepsLeft = d
	return 0
l:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	p = dP
	goto m
n:
	dR = m.G0
	b2 = dR - 192
	m.G0 = b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	F = b3
	a5 = 0
	b = b2
	a6 = base.B2i32(f <= b3)
	goto o
p:
	if a6 != 0 {
		g = a5
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+28)))
	a7 = base.B2i32(b5 == F)
	G = b5
	e = b4
	goto q
r:
	if a7 == 0 {
		goto aX
	}
	dU = base.B2i32(f != 1)
	if f != 1 {
		goto aY
	}
	b6 = dU
aZ:
	b7 = 1
	if uint32((G-b7)&255) <= uint32(b7) {
		goto a0
	}
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	ba = b8
a1:
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(ba)
	ca = *(*int32)(unsafe.Add(a, _consts[30]))
	dj = base.I64_extend_i32_s(ca)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	T = ca
	s = ba
	as = base.B2i32(d0&3 != 1)
	a0 = dj
	goto s
aY:
	dX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(dX)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	dY = base.B2i32(f != 4)
	if f != 4 {
		bz = F
		bA = dY
		ag = G
		ah = E
		ai = r
		aj = o
		ak = j
		a3 = aZ
		goto g
	}
	b9 = 1
	dZ = base.B2i32(F != 2)
	if F != 2 {
		cu = dZ
		cv = b9
		bf = G
		bg = E
		bU = aZ
		goto K
	}
	ba = b9
	goto a1
aX:
	a8 = 5
	if 1 < uint32(f) {
		g = a8
		goto a
	}
	if uint32(G) <= 2 {
		b6 = a8
		goto aZ
	}
	g = a8
	goto a
a0:
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a9)
	dV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dV + a9
	dW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dW + a9
	dh = b6
	goto aT
t:
	if as != 0 {
		cf = T
		cg = as
		ch = E
		bS = a0
		goto y
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if cb != 0 {
		be = T
		U = cb
		V = E
		ao = a0
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	dk = base.I64_extend_i32_s(T + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 160
	d3 = *(*int32)(unsafe.Add(a, _consts[31]))
	at = d2
	au = b + 96
	H = d3
	an = dk
	goto u
v:
	m.StepsLeft = d - 1
	d5 = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, at, 13, au)
	a = m.M
	d = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		v = at
		w = s
		x = au
		y = H
		z = r
		A = o
		B = j
		D = an
		C = 0
		goto b
	}
	I = d5
	goto w
x:
	d8 = base.B2i32(I < 0)
	if I < 0 {
		cm = I
		cn = d8
		co = H
		dl = an
		goto G
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(cd)
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ce = d9 + cd
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ce
	ay = I
	bb = ce
	bc = H
	bT = an
	goto D
z:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 128
	ec = *(*int32)(unsafe.Add(a, _consts[31]))
	av = eb
	aw = b + 112
	ax = ec
	goto A
B:
	m.StepsLeft = d - 1
	ee = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, 13, aw)
	a = m.M
	d = m.StepsLeft
	ci = 1
	ef = m.G1
	if ef == ci {
		v = av
		w = s
		x = aw
		y = ax
		z = r
		A = o
		B = j
		D = bS
		C = ci
		goto b
	}
	cj = ee
	goto C
E:
	ck = base.B2i32(ay == 0)
	if ay == 0 {
		be = ck
		U = bb
		V = bc
		ao = bT
		goto f
	}
	cl = ck
	goto F
H:
	cp = 5
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
	switch bd - 2 {
	case 0, 4, 8, 25, 44:
		g = cp
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto a2
	default:
	}
	switch bd - 63 {
	case 0:
		cq = 3
		goto a3
	default:
	case 10:
		g = cp
		goto a
	}
a2:
	cq = 3850
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	g = cq
	goto a
I:
	ej = base.B2i32(f != 4)
	if f != 4 {
		bh = ej
		az = s
		bi = U
		bj = V
		bV = ao
		goto M
	}
	cr = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cr)
	cs = base.B2i32(s == 0)
	if s == 0 {
		cy = cs
		cz = s
		cA = U
		bk = V
		dm = ao
		goto P
	}
	ct = cs
	goto J
L:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	el = base.B2i32(1 < cw)
	if 1 < cw {
		g = 5
		goto a
	}
	em = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(em)
	en = *(*int32)(unsafe.Add(a, _consts[30]))
	bD = el
	aS = en
	bE = bf
	bF = bg
	bG = r
	bH = o
	bI = j
	bW = bU
	goto i
N:
	cx = eo
	goto O
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	eq = *(*int32)(unsafe.Add(a, _consts[30]))
	dn = base.I64_extend_i32_s(eq + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dn
	cB = 1
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	aA = base.B2i32(er&3 != cB)
	aB = 0
	aC = cB
	ap = dn
	goto R
S:
	if aA != 0 {
		cE = aA
		cF = aB
		cG = aC
		bn = bk
		bo = r
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+29)))
	if bm != 0 {
		O = bl
		q = aB
		l = aC
		n = 0
		P = bm
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 160
	eu = *(*int32)(unsafe.Add(a, _consts[31]))
	t = bl
	aD = et
	aE = b - -64
	J = eu
	W = bm
	goto T
U:
	m.StepsLeft = d - 1
	ew = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, aD, 13, aE)
	a = m.M
	d = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		v = t
		w = aD
		x = aE
		y = J
		z = W
		A = o
		B = j
		D = ap
		C = 2
		goto b
	}
	K = ew
	goto V
W:
	ez = base.B2i32(K < 0)
	if K < 0 {
		br = t
		bs = K
		bt = ez
		bu = J
		L = W
		goto h
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+29)) = uint8(cC)
	eA = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cD = eA + cC
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cD
	aI = t
	aJ = K
	bp = cD
	bq = J
	aK = W
	goto ac
Y:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	eD = *(*int32)(unsafe.Add(a, _consts[31]))
	aF = b + 80
	aG = eC
	aH = eD
	goto Z
aa:
	m.StepsLeft = d - 1
	eF = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aG, 13, aF)
	a = m.M
	d = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		v = aF
		w = aG
		x = aH
		y = bn
		z = bo
		A = o
		B = j
		D = ap
		C = 3
		goto b
	}
	cH = eF
	goto ab
ad:
	if aJ != 0 {
		br = aI
		bs = aJ
		bt = bp
		bu = bq
		L = aK
		goto h
	}
	cI = 0
	O = aI
	q = cI
	l = 1
	n = cI
	P = aK
	goto c
ae:
	aL = 0
	cJ = 5
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	bv = N - 2
	switch bv {
	case 0, 4, 8, 25, 44:
		O = bv
		q = cJ
		l = aL
		n = N
		P = L
		goto c
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		cK = bv
		goto a4
	default:
	}
	aM = N - 63
	switch aM {
	case 0:
		goto a5
	default:
		cK = aM
	case 10:
		O = aM
		q = cJ
		l = aL
		n = N
		P = L
		goto c
	}
a4:
	cL = cK
	cM = 3850
	cN = aL
	cO = N
	goto af
a5:
	O = aM
	q = 3
	l = aL
	n = N
	P = L
	goto c
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(eK)
	cP = *(*int32)(unsafe.Add(a, _consts[30]))
	do = base.I64_extend_i32_s(cP)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	aN = 0
	aO = base.B2i32(eL&3 != 1)
	X = cP
	a1 = do
	goto ah
ai:
	if aO != 0 {
		cR = aN
		cS = aO
		cT = X
		aQ = j
		a2 = a1
		goto an
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+29)))
	if eN != 0 {
		ab = aN
		ac = bw
		ad = X
		ae = j
		ar = a1
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	dp = base.I64_extend_i32_s(X + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dp
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 160
	eP = *(*int32)(unsafe.Add(a, _consts[31]))
	aP = eO
	u = bw
	Q = b + 32
	R = eP
	aq = dp
	goto aj
ak:
	m.StepsLeft = d - 1
	eR = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, aP, 13, Q)
	a = m.M
	d = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		v = aP
		w = q
		x = l
		y = n
		z = u
		A = Q
		B = R
		D = aq
		C = 4
		goto b
	}
	Y = eR
	goto al
am:
	if Y < 0 {
		cU = Y
		cV = u
		cW = Q
		cX = R
		dq = aq
		goto as
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+29)) = uint8(cQ)
	eU = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = eU + cQ
	ab = Y
	ac = u
	ad = Q
	ae = R
	ar = aq
	goto d
ao:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	eX = *(*int32)(unsafe.Add(a, _consts[31]))
	aR = eW
	Z = b + 48
	aa = eX
	goto ap
aq:
	m.StepsLeft = d - 1
	eZ = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, aR, 13, Z)
	a = m.M
	d = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		v = aR
		w = q
		x = l
		y = n
		z = Z
		A = aa
		B = aQ
		D = a2
		C = 5
		goto b
	}
	bx = eZ
	goto ar
at:
	cY = cU
	goto au
av:
	by = l & base.B2i32(ab != 0)
	if by != 0 {
		goto a6
	}
	af = q
a7:
	switch af {
	case 0:
		c0 = by
		bC = af
		c1 = l
		c2 = n
		c3 = ac
		c4 = ad
		c5 = ae
		dr = ar
		goto ax
	default:
	case 5:
		g = af
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if by != 0 {
		goto a8
	}
	cZ = n
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ
	g = af
	goto a
a6:
	af = 2058
	goto a7
a8:
	cZ = e4
	goto a9
aw:
	e6 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(e6)
	bB = *(*int32)(unsafe.Add(a, _consts[30]))
	e7 = base.B2i32(f != 2)
	if f != 2 {
		bD = e7
		aS = bB
		bE = ag
		bF = ah
		bG = ai
		bH = aj
		bI = ak
		bW = a3
		goto i
	}
	al = bB
	bJ = ag
	bK = ah
	bL = ai
	bM = aj
	bN = ak
	a4 = 1
	bO = bB + 1
	goto aB
ay:
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c6
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e9 + c6
	aY = bC
	goto e
az:
	ds = bW
	c7 = bD
	goto aA
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(bO)
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	aT = base.B2i32(fc&3 != 1)
	goto aD
aE:
	if aT != 0 {
		da = aT
		db = al
		dc = bJ
		goto aJ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+29)))
	if fe != 0 {
		aY = al
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(al + 2)
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 160
	fg = *(*int32)(unsafe.Add(a, _consts[31]))
	S = c8
	aU = ff
	aV = fg
	goto aF
aG:
	m.StepsLeft = d - 1
	fi = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aU, 13, b)
	a = m.M
	d = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		v = S
		w = aU
		x = aV
		y = bK
		z = bL
		A = bM
		B = bN
		D = a4
		C = 6
		goto b
	}
	am = fi
	goto aH
aI:
	if am < 0 {
		de = am
		goto aP
	}
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+29)) = uint8(c9)
	fl = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = fl + c9
	aX = am
	goto aO
aK:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	fo = *(*int32)(unsafe.Add(a, _consts[31]))
	bP = b + 16
	aW = fn
	bQ = fo
	goto aL
aM:
	m.StepsLeft = d - 1
	fq = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, aW, 13, bP)
	a = m.M
	d = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		v = bP
		w = aW
		x = bQ
		y = bK
		z = bL
		A = bM
		B = bN
		D = a4
		C = 7
		goto b
	}
	dd = fq
	goto aN
aQ:
	df = 5
	bR = *(*int32)(unsafe.Add(a, _consts[32]))
	switch bR - 2 {
	case 0, 4, 8, 25, 44:
		g = df
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto ba
	default:
	}
	switch bR - 63 {
	case 0:
		dg = 3
		goto bb
	default:
	case 10:
		g = df
		goto a
	}
ba:
	dg = 3850
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bR
	g = dg
	goto a
aR:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	goto aS
aU:
	di = dh
	goto aV
aW:
	m.G0 = b + 192
	m.StepsLeft = d
	return g
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, gY, gZ, g0, g1, g2, f, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, j, aV, aI, cj int32
	var aW, dY, dZ, d0, bl, d1, bm, bn, bo, ck, cl, bp, bq, br, bs, bt int32
	var bu, ho, hp, hq, hr, hs, ht, hu, p, hv, d2, cm, hw, c, aX, d3 int32
	var hx, d4, d5, hy, cn, co, cp, cq, hz, hA, hB, d6, bv, cr, d7, d8 int32
	var d9, ea, eb, ec, bw, ed, ee, aB, cs, hC, ef, hD, hE, eg, ct, bx int32
	var hF, hG, cu, cv, hH, eh, hI, hJ, cw, hK, ei, ej, cx, hL, ek, hM int32
	var el, em, aJ, aY, cy, hN, en, eo, ep, eq, er, es, et, cz, hO, by int32
	var bz, hP, bA, hQ, eu, hR, hS, hT, hU, hV, cA, hW, hX, hY, aK, aZ int32
	var cB, hZ, h0, h1, h2, h3, h4, h5, cC, h6, ev, h7, h8, a0, h9, ew int32
	var ex, ia, a1, ib, ic, id, ey, ie, ez, ig, ih, ii, eA, eB, eC, bB int32
	var cD, ij, ik, eD, il, aL, im, eE, eF, in, eG, eH, io, eI, ip, eJ int32
	var cE, iq, eK, eL, eM, ir, is, it, iu, iv, iw, cF, ix, iy, iz, eN int32
	var eO, iA, eP, iB, iC, eQ, eR, eS, cG, cH, eT, iD, eU, eV, cI, bC int32
	var cJ, eW, cK, cL, cM, cN, cO, q, cP, cQ, cR, cS, cT, cU, iE, iF int32
	var cV, iG, eX, eY, a2, cW, X, af, aM, l, ag, au, bD, ah, ai, aj int32
	var ak, al, iH, bE, iI, cX, iJ, eZ, cY, bF, iK, iL, iM, e0, a3, Y int32
	var iN, bG, iO, iP, iQ, a4, iR, e1, av, iS, iT, iU, d, iV, iW, e2 int32
	var e3, bH, iX, e4, iY, iZ, aN, i0, e5, e6, e7, cZ, e8, i1, c0, i2 int32
	var e9, fa, fb, fc, fd, fe, aC, ff, c1, c2, fg, bI, fh, c3, fi, c4 int32
	var c5, c6, i3, fj, fk, fl, fm, fn, i4, c7, c8, bJ, Z, aa, ab, i5 int32
	var i6, c9, fo, fp, fq, fr, fs, ft, da, aw, db, ac, aO, am, an, bK int32
	var bL, ax, i7, bM, i8, a5, bN, i9, ja, jb, fu, fv, jc, i, fw, fx int32
	var fy, dc, fz, jd, dd, je, fA, fB, fC, fD, fE, fF, aD, fG, de, df int32
	var fH, bO, fI, dg, fJ, jf, fK, fL, fM, fN, fO, ad, dh, aE, di, aP int32
	var ar, jg, bP, a6, jh, ji, jj, fP, fQ, jk, e, h, fR, jl, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, fS, jv, fT, jw, jx, jy, jz, fU, fV int32
	var fW, jA, dj, jB, jC, a7, bQ, jD, jE, jF, jG, jH, jI, bR, bS, a8 int32
	var a9, jJ, jK, jL, bT, jM, fX, aQ, bU, aR, aS, jN, jO, ba, dk, dl int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, aF, r, as, n, s, o, t int32
	var u, v, w, x, y, z, A, jP, jQ, bV, jR, jS, bW, jT, jU, jV int32
	var dm, jW, jX, jY, jZ, j0, f7, f8, f9, aG, j1, j2, bb, j3, j4, j5 int32
	var ga, dn, bX, j6, j7, j8, bc, j9, gb, gc, bY, aH, bZ, bd, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, ka, kb, gd, ge, gf, gg, do int32
	var cb, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ay, kc, dA, kd int32
	var gh, ke, kf, kg, kh, ki, dB, kj, kk, kl, aT, be, dC, km, kn, ko int32
	var kp, kq, kr, ks, dD, kt, gi, ku, kv, bf, kw, gj, gk, kx, bg, ky int32
	var kz, kA, gl, kB, gm, kC, kD, kE, gn, gp, gq, cc, dE, kF, kG, gr int32
	var kH, aU, kI, gs, gt, kJ, gu, gv, kK, gw, kL, gx, dF, kM, gy, gz int32
	var gA, kN, kO, kP, kQ, kR, kS, dG, kT, kU, kV, gB, kW, dH, kX, gC int32
	var kY, ae, kZ, k0, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, k1, k2, k3, k4, k5, k6, g, k7, k8, k9 int32
	var dI, la, lb, lc, gD, gE, gF, gG, gH, dJ, cd, bh, dK, ce, dL, cf int64
	var dM, dN, bi, at, bj, ao, gI, dO, gJ, gK, gL, gM, gN, ld, az, dP int64
	var gO, cg, dQ, gP, ap, aq, gQ, dR, gR, gS, gT, gU, gV, le, aA, lf int64
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, ly, lz, dS, gW, dT, dU, dV, bk, gX, T, U, ch, ci, dW int64
	var dX, V, W int64
	_, _ = jX, jZ
	k = 0
	dI = 0
	gY = m.G1
	if gY == 2 {
		goto u
	}
	j = l0
	aV = l1
	aI = l2
	cj = l3
	aW = l4
	dY = k
	dZ = k
	d0 = k
	bl = k
	d1 = k
	bm = k
	bn = k
	bo = k
	ck = k
	cl = k
	bp = k
	bq = k
	br = k
	bs = k
	bt = k
	bu = k
	gD = dI
	gE = dI
	gF = dI
v:
	ho = m.G1
	if ho == 2 {
		goto w
	}
	p = k
x:
	hv = m.G1
	if hv == 0 {
		goto y
	}
	c = dZ
	aX = d0
	d3 = d1
z:
	hx = m.G1
	if hx == 0 {
		goto A
	}
	d9 = aV
	ea = dY
	eb = aX
	ec = d3
	bw = ck
	ce = gD
	dL = gE
	cf = gF
B:
	ed = d9
	ee = ea
	aB = eb
	cs = ec
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = m.G1
	if hC == 0 {
		goto D
	}
	ct = ed
	bx = ee
E:
	hF = m.G1
	if hF|ct == 0 {
		goto F
	}
	cv = ct
G:
	hH = m.G1
	eh = 0
	if base.B2i32(hH == eh)|base.B2i32(p == eh) != 0 {
		goto H
	}
	cw = bx
I:
	hK = m.G1
	if hK == 0 {
		goto J
	}
	ej = cv
	cx = cw
K:
	hL = m.G1
	if hL != 0 {
		goto L
	}
	ek = 1
	hM = cx - ek
	*(*uint16)(unsafe.Add(a, uint32(j)+70)) = uint16(hM)
	el = 0
	em = ek
M:
	aJ = el
	aY = cs
	cy = em
N:
	hN = m.G1
	if hN == 0 {
		goto O
	}
	et = cy
	cz = aB
P:
	hO = m.G1
	if hO == 0 {
		goto Q
	}
	by = et
	bz = cl
R:
	hP = m.G1
	if hP == 0 {
		goto S
	}
	bA = by
T:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(p == 1) != 0 {
		goto U
	}
	eP = aJ
V:
	iB = m.G1
	if iB == 0 {
		goto W
	}
	eQ = aY
	eR = bz
X:
	eS = bA
	cG = eP
	cH = eQ
	eT = eR
Y:
	iD = m.G1
	if iD == 0 {
		goto Z
	}
	eV = eS
aa:
	cI = eV
	bC = cG
	cJ = cz
	eW = bl
	cK = cH
	cL = bm
	cM = bn
	cN = bo
	cO = bw
	q = eT
	cP = bp
	cQ = bq
	cR = br
	cS = bs
	cT = bt
	cU = bu
	dM = ce
	dN = cf
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = m.G1
	if iE == 0 {
		goto ac
	}
	cV = eW
ad:
	iG = m.G1
	if iG == 0 {
		goto ae
	}
	eX = cM
af:
	eY = cI
	a2 = bC
	cW = cJ
	X = cV
	af = cK
	aM = cL
	l = eX
	ag = cN
	au = cO
	bD = cP
	ah = cQ
	ai = cR
	aj = cS
	ak = cT
	al = cU
	bi = dM
	at = dN
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH != 0 {
		goto ah
	}
	bE = base.B2i32(l == q)
ai:
	iI = m.G1
	if iI == 0 {
		goto aj
	}
	cY = bE
	bF = cW
ak:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(p == 2) != 0 {
		goto al
	}
am:
	iM = m.G1
	if iM == 0 {
		goto an
	}
	a3 = cY
	Y = bD
ao:
	iN = m.G1
	if iN == 0 {
		goto ap
	}
	bG = a2
aq:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(p == 3) != 0 {
		goto ar
	}
as:
	iQ = m.G1
	if iQ == 0 {
		ae = bG
		goto b
	}
	a4 = bG
at:
	iR = m.G1
	if iR == 0 {
		goto au
	}
	av = bF
	ao = bi
av:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(p == 4) != 0 {
		goto aw
	}
	d = aM
ax:
	iV = m.G1
	if iV == 0 {
		goto ay
	}
	bH = a3
az:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(p == 5) != 0 {
		goto aA
	}
	aN = a4
aB:
	i0 = m.G1
	if i0 == 0 {
		goto aC
	}
	c3 = bH
	fi = aN
	c4 = av
	c5 = d
	c6 = Y
	dP = ao
aD:
	i3 = m.G1
	if i3 == 0 {
		goto aE
	}
	fj = c3
	fk = fi
	fl = c4
	fm = c5
	fn = c6
	gO = dP
aF:
	i4 = m.G1
	if i4 == 0 {
		goto aG
	}
	c7 = fj
	c8 = fk
	bJ = fl
	Z = fm
	aa = au
	ab = fn
	cg = gO
j:
	i5 = m.G1
	if i5 == 0 {
		goto aH
	}
	fp = c7
	fq = af
	fr = ah
	fs = ai
	gP = cg
	ap = at
aI:
	ft = fp
	da = c8
	aw = bJ
	db = X
	ac = fq
	aO = ag
	am = fr
	an = fs
	bK = aj
	bL = ak
	ax = al
	aq = gP
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = m.G1
	if i7 != 0 {
		goto aK
	}
	bM = base.B2i32(uint32(aw) < uint32(aa))
aL:
	i8 = m.G1
	if i8 == 0 {
		goto aM
	}
	a5 = bM
	bN = da
aN:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(p == 6) != 0 {
		goto aO
	}
aP:
	jb = m.G1
	if jb == 0 {
		goto aQ
	}
	fu = a5
	fv = bN
aR:
	jc = m.G1
	if jc == 0 {
		goto aS
	}
	ad = fu
	dh = fv
	aE = aw
	di = db
	aP = bK
	ar = bL
aT:
	jg = m.G1
	if jg == 0 {
		goto aU
	}
	bP = dh
	a6 = di
aV:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(p == 7) != 0 {
		goto aW
	}
aX:
	jj = m.G1
	if jj == 0 {
		aQ = bP
		bU = a6
		aR = aO
		aS = ax
		goto h
	}
	fP = bP
	fQ = a6
aY:
	jk = m.G1
	if jk == 0 {
		goto aZ
	}
	bR = fP
	bS = fQ
	a8 = aO
	a9 = ax
a0:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(p == 8) != 0 {
		goto a1
	}
	bT = bS
a2:
	jM = m.G1
	if bT != 0 {
		goto a3
	}
	fX = 1
a4:
	if fX == 0 {
		aF = ad
		r = bR
		as = aE
		n = bT
		s = ac
		o = Z
		t = a8
		u = aa
		v = ab
		w = am
		x = an
		y = aP
		z = ar
		A = a9
		T = aq
		U = ap
		goto d
	}
	aQ = bR
	bU = bT
	aR = a8
	aS = a9
h:
	jN = m.G1
	if jN == 0 {
		goto a5
	}
	f1 = ad
	f2 = bU
	f3 = ac
	f4 = am
	f5 = an
	f6 = aP
	gX = aq
a6:
	aF = f1
	r = aQ
	as = aE
	n = f2
	s = f3
	o = Z
	t = aR
	u = aa
	v = ab
	w = f4
	x = f5
	y = f6
	z = ar
	A = aS
	T = gX
	U = ap
d:
	jP = m.G1
	if jP == 0 {
		goto a7
	}
	bV = aF
a8:
	jR = m.G1
	if jR == 0 {
		goto a9
	}
	bW = bV
ba:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(p == 9) != 0 {
		goto bb
	}
	dm = as
bc:
	jW = m.G1
	if jW == 0 {
		goto bd
	}
	f8 = bW
be:
	f9 = f8
	aG = dm
bf:
	j1 = m.G1
	if j1 == 0 {
		goto bg
	}
	bb = f9
bh:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(p == 10) != 0 {
		goto bi
	}
bj:
	j5 = m.G1
	if j5 == 0 {
		goto bk
	}
	dn = bb
	bX = l
bl:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(p == 11) != 0 {
		goto bm
	}
	bc = r
bn:
	j9 = m.G1
	if j9 == 0 {
		goto bo
	}
	gc = dn
bp:
	bY = gc
	aH = bc
	bZ = aG
	bd = n
	b0 = s
	b1 = o
	b2 = bX
	b3 = t
	b4 = u
	b5 = v
	b6 = w
	b7 = x
	b8 = y
	b9 = z
	ca = A
	ch = T
	ci = U
i:
	ka = m.G1
	if ka != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bd
	kb = base.B2i32(aH == 101)
	if aH == 101 {
		goto br
	}
	gd = aH
bs:
	ge = kb
	gf = gd
bt:
	gg = ge
	do = bZ
	cb = bd
	dp = b0
	dq = b1
	dr = b2
	ds = b3
	dt = b4
	du = b5
	dv = b6
	dw = b7
	dx = b8
	dy = b9
	dz = ca
	dW = ch
	dX = ci
	ay = gf
bu:
	kc = m.G1
	if kc == 0 {
		goto bv
	}
	dA = gg
bw:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(p == 12) != 0 {
		goto bx
	}
	dH = ay
by:
	kX = m.G1
	if kX == 0 {
		goto bz
	}
bA:
	ae = dH
b:
	kZ = m.G1
	if kZ == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 108
	g2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(f)))
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ha = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hb = *(*int32)(unsafe.Add(a, uint32(f)+36))
	la = *(*int64)(unsafe.Add(a, uint32(f)+40))
	hc = *(*int32)(unsafe.Add(a, uint32(f)+48))
	hd = *(*int32)(unsafe.Add(a, uint32(f)+52))
	he = *(*int32)(unsafe.Add(a, uint32(f)+56))
	lb = *(*int64)(unsafe.Add(a, uint32(f)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(f)+68))
	hg = *(*int32)(unsafe.Add(a, uint32(f)+72))
	lc = *(*int64)(unsafe.Add(a, uint32(f)+76))
	hh = *(*int32)(unsafe.Add(a, uint32(f)+84))
	hi = *(*int32)(unsafe.Add(a, uint32(f)+88))
	hj = *(*int32)(unsafe.Add(a, uint32(f)+92))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+96))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+100))
	hm = *(*int32)(unsafe.Add(a, uint32(f)+104))
	hn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = g3
	aV = hn
	aI = g4
	cj = g5
	aW = g6
	dY = g8
	dZ = g7
	d0 = g9
	bl = ha
	d1 = hb
	bm = hc
	bn = hd
	bo = he
	ck = hf
	cl = hg
	bp = hh
	bq = hi
	br = hj
	bs = hk
	bt = hl
	bu = hm
	gD = la
	gE = lb
	gF = lc
	goto v
a:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = S
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = dL
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = R
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 108
	m.StepsLeft = b
	return 0
w:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	p = hu
	goto x
y:
	d2 = m.G0
	cm = d2 - 96
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+44)) = 1
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+52)))
	c = cm
	aX = hw
	d3 = d2
	goto z
A:
	if aX == 0 {
		goto bC
	}
	d4 = 64
	if uint32(d4) <= uint32(aX) {
		goto bD
	}
	d5 = aX
bE:
	gG = base.I64_extend_i32_u(d5)
	hy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gH = 0
	cn = hy
	co = ck
	dJ = gH
	cd = gH
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*int16)(unsafe.Add(a, uint32(cn))))
	if cp != -2 {
		goto bG
	}
	d6 = co
bH:
	bv = d6
	bh = cd | int64(1)<<(uint(dJ)%64)
k:
	dK = dJ + 1
	if gG != dK {
		cn = cn + 2
		co = bv
		dJ = dK
		cd = bh
		goto bF
	}
	cr = 0
	if bh == 0 {
		ae = cr
		goto b
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d7 != 0 {
		ae = cr
		goto b
	}
	d8 = 0
	d9 = d7
	ea = cr
	eb = d8
	ec = d8
	bw = bv
	ce = dK
	dL = bh
	cf = gG
	goto B
bC:
	ae = 0
	goto b
bD:
	d5 = d4
	goto bE
bG:
	if cp < 0 {
		bv = co
		bh = cd
		goto k
	}
	cq = cp * 12
	hz = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(cq+hA)+10)))
	if hB&32 == 0 {
		bv = cq
		bh = cd
		goto k
	}
	d6 = cq
	goto bH
D:
	ef = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(ef)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	hE = hD & 241
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(hE)
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(j)+70)))
	ct = base.B2i32(eg == ef)
	bx = eg
	goto E
F:
	hG = *(*int32)(unsafe.Add(a, uint32(j)+116))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+8)))
	if cu != 0 {
		ej = cu
		cx = bx
		goto K
	}
	cv = cu
	goto G
H:
	m.StepsLeft = b - 1
	hI = Fn2070(m, j)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		B = cv
		C = bx
		D = aB
		E = bl
		F = cs
		G = bm
		H = bn
		I = bo
		J = bw
		K = cl
		L = bp
		N = bq
		O = br
		P = bs
		Q = bt
		R = bu
		V = ce
		W = cf
		S = 0
		goto a
	}
	cw = hI
	goto I
J:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aJ = cw
	aY = ei
	cy = base.B2i32(ei == 0)
	goto N
L:
	el = cx
	em = ej
	goto M
O:
	en = 0
	eo = base.B2i32(cy == en)
	if eo == en {
		goto bI
	}
	er = eo
	es = aB
bJ:
	et = er
	cz = es
	goto P
bI:
	ep = base.B2i32(uint32(aB) < 9)
	eq = aB + 1
	if uint32(aB) < 9 {
		ed = ep
		ee = aJ
		aB = eq
		cs = aY
		goto C
	}
	er = ep
	es = eq
	goto bJ
Q:
	by = base.B2i32(aJ != 101)
	bz = 20
	goto R
S:
	if by != 0 {
		eS = by
		cG = aJ
		cH = aY
		eT = bz
		goto Y
	}
	bA = c + 44
	goto T
U:
	eu = 0
	hR = m.G1
	if hR == 2 {
		goto bK
	}
	aK = j
	aZ = bA
	cB = eu
bL:
	hZ = m.G1
	if hZ == 2 {
		goto bM
	}
	cC = eu
bN:
	h6 = m.G1
	ev = 0
	if base.B2i32(h6 == ev)|base.B2i32(cC == ev) != 0 {
		goto bO
	}
	a0 = cB
bP:
	h9 = m.G1
	if h9 == 0 {
		goto bQ
	}
bR:
	ew = aZ
	ex = a0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia == 0 {
		goto bT
	}
	bB = ew
	cD = ex
bU:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(cC == 1) != 0 {
		goto bV
	}
	aL = cD
bW:
	im = m.G1
	if im == 0 {
		goto bX
	}
	eF = bB
bY:
	in = m.G1
	if in == 0 {
		cE = aL
		goto l
	}
	eG = eF
	eH = aL
bZ:
	io = m.G1
	if io == 0 {
		goto b0
	}
b1:
	eI = eH
b2:
	ip = m.G1
	if ip != 0 {
		goto b3
	}
	eJ = 0
b4:
	cE = eJ
l:
	iq = m.G1
	if iq == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eO = 1
	iA = m.G1
	if iA == eO {
		B = bA
		C = aJ
		D = cz
		E = bl
		F = aY
		G = bm
		H = bn
		I = bo
		J = bw
		K = bz
		L = bp
		N = bq
		O = br
		P = bs
		Q = bt
		R = bu
		V = ce
		W = cf
		S = eO
		goto a
	}
	eP = eN
	goto V
bK:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 12
	hV = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(cA)))
	hX = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aK = hW
	aZ = hY
	cB = hX
	goto bL
n:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = eM
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aK
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = eL
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 12
	eN = 0
	goto m
bM:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	cC = h5
	goto bN
bO:
	m.StepsLeft = b - 1
	h7 = Fn2072(m, aK)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		eK = aZ
		eL = cB
		eM = 0
		goto n
	}
	a0 = h7
	goto bP
bQ:
	switch a0 {
	case 0:
	default:
		cE = a0
		goto l
	case 16:
		eG = aZ
		eH = a0
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	goto bR
bT:
	a1 = *(*int32)(unsafe.Add(a, uint32(aK)+116))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+8)))
	if ib != 0 {
		eI = a1
		goto b2
	}
	ic = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	id = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+70)))
	ey = ic + id<<1
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	ez = 8
	ig = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+26)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+1)))
	eA = *(*int32)(unsafe.Add(a, uint32(ig+ih&(ie<<(uint(ez)%32)|ii))))
	eB = 16711935
	eC = base.I32_rotr(eA, int32(24)) & eB
	bB = base.I32_rotr(eA&eB, ez) | eC
	cD = eC
	goto bU
bV:
	m.StepsLeft = b - 1
	ik = Fn2088(m, aK, bB)
	a = m.M
	b = m.StepsLeft
	eD = 1
	il = m.G1
	if il == eD {
		eK = bB
		eL = cD
		eM = eD
		goto n
	}
	aL = ik
	goto bW
bX:
	eE = base.B2i32(aL == 0)
	if aL == 0 {
		ew = eE
		ex = aL
		goto bS
	}
	eF = eE
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(eG))) = 1
	goto b1
b3:
	eJ = eI
	goto b4
b5:
	eN = cE
	goto m
W:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	eQ = iC
	eR = -1
	goto X
Z:
	eU = cH & 255
	if eU != 0 {
		ae = cG
		goto b
	}
	eV = eU
	goto aa
ac:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cV = iF
	goto ad
ae:
	if bC != 0 {
		bY = cI
		aH = bC
		bZ = cJ
		bd = cV
		b0 = cK
		b1 = cL
		b2 = cM
		b3 = cN
		b4 = cO
		b5 = cP
		b6 = cQ
		b7 = cR
		b8 = cS
		b9 = cT
		ca = cU
		ch = dM
		ci = dN
		goto i
	}
	eX = 0
	goto af
ah:
	bE = eY
	goto ai
aj:
	if bE != 0 {
		c3 = bE
		fi = a2
		c4 = cW
		c5 = aM
		c6 = bD
		dP = bi
		goto aD
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bj
	cX = *(*int32)(unsafe.Add(a, uint32(aI)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(iJ)
	eZ = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eZ
	cY = eZ
	bF = cX
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1815(m, j)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		B = cY
		C = a2
		D = bF
		E = X
		F = af
		G = aM
		H = l
		I = ag
		J = au
		K = q
		L = bD
		N = ah
		O = ai
		P = aj
		Q = ak
		R = al
		V = bi
		W = at
		S = 2
		goto a
	}
	goto am
an:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	a3 = base.B2i32(0 <= e0)
	Y = e0
	goto ao
ap:
	if a3 != 0 {
		a4 = a2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838181
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 94520
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	bG = 11
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, c)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		B = a3
		C = bG
		D = bF
		E = X
		F = af
		G = aM
		H = l
		I = ag
		J = au
		K = q
		L = Y
		N = ah
		O = ai
		P = aj
		Q = ak
		R = al
		V = bi
		W = at
		S = 3
		goto a
	}
	goto as
au:
	e1 = Y + 5
	av = e1
	ao = base.I64_extend_i32_u(e1)
	goto av
aw:
	m.StepsLeft = b - 1
	iT = Fn1669(m, ao)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		B = a3
		C = a4
		D = av
		E = X
		F = af
		G = aM
		H = l
		I = ag
		J = au
		K = q
		L = Y
		N = ah
		O = ai
		P = aj
		Q = ak
		R = al
		V = ao
		W = at
		S = 4
		goto a
	}
	d = iT
	goto ax
ay:
	iW = base.B2i32(d == 0)
	if d == 0 {
		fj = iW
		fk = a4
		fl = av
		fm = d
		fn = Y
		gO = ao
		goto aF
	}
	e2 = 0
	e3 = base.B2i32(av == e2)
	if e3 == e2 {
		goto b6
	}
b7:
	bH = e3
	goto az
b6:
	base.MemoryFill(m, d, int32(0), av)
	goto b7
aA:
	e4 = 0
	m.StepsLeft = b - 1
	iY = Fn1868(m, j, e4, Y, d, e4)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		B = bH
		C = a4
		D = av
		E = X
		F = af
		G = d
		H = l
		I = ag
		J = au
		K = q
		L = Y
		N = ah
		O = ai
		P = aj
		Q = ak
		R = al
		V = ao
		W = at
		S = 5
		goto a
	}
	aN = iY
	goto aB
aC:
	if aN != 0 {
		aF = bH
		r = aN
		as = av
		n = X
		s = af
		o = d
		t = ag
		u = au
		v = Y
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		T = ao
		U = at
		goto d
	}
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e6 = 0
	e7 = base.B2i32(e5 < e6)
	if e7 == e6 {
		goto b8
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	e8 = cZ & 255
	if 0 <= cZ {
		goto b9
	}
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= c0 {
		goto ca
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	gI = base.I64_extend_i32_u(e9) & 255
	if 0 <= e9 {
		az = gI
		aC = d
		goto e
	}
	dO = 255
	fa = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	gJ = base.I64_extend_i32_u(cZ)&dO<<14 ^ base.I64_extend_i32_u(c0)&dO<<7 ^ gI<<21 ^ base.I64_extend_i32_u(fa)&dO ^ 270548992
	if 0 <= fa {
		az = gJ
		aC = d + 3
		goto e
	}
	fb = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	gK = base.I64_extend_i32_u(fb)&255 ^ gJ<<7 ^ 16384
	if 0 <= fb {
		az = gK
		aC = d + 4
		goto e
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	gL = base.I64_extend_i32_u(fc)&255 ^ gK<<7 ^ 16384
	if 0 <= fc {
		az = gL
		aC = d + 5
		goto e
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	gM = base.I64_extend_i32_u(fd)&255 ^ gL<<7 ^ 16384
	if 0 <= fd {
		az = gM
		aC = d + 6
		goto e
	}
	fe = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	gN = base.I64_extend_i32_u(fe)&255 ^ gM<<7 ^ 16384
	if 0 <= fe {
		az = gN
		aC = d + 7
		goto e
	}
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	az = ld | gN<<8 ^ 32768
	aC = d + 8
e:
	if 4294967296 <= uint64(az) {
		goto cb
	}
	ff = base.I32_wrap_i64(az)
cc:
	c1 = ff
	c2 = aC - d + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c1
	fg = c2 & 255
	bI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fh = base.B2i32(uint32(bI) <= 98307)
	if uint32(bI) <= 98307 {
		c7 = fh
		c8 = aN
		bJ = fg
		Z = d
		aa = bI
		ab = Y
		cg = ao
		goto j
	}
	aF = fh
	r = 11
	as = fg
	n = X
	s = af
	o = d
	t = ag
	u = bI
	v = Y
	w = ah
	x = ai
	y = aj
	z = ak
	A = al
	T = ao
	U = at
	goto d
b8:
	c7 = e7
	c8 = aN
	bJ = 1
	Z = d
	aa = e5
	ab = Y
	cg = ao
	goto j
b9:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c1 = i1&127<<7 | e8
	c2 = 2
	goto o
ca:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c1 = c0&255 | (e8<<7&16256 | i2&127<<14)
	c2 = 3
	goto o
cb:
	ff = -1
	goto cc
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	gg = c3
	do = c4
	cb = X
	dp = af
	dq = c5
	dr = l
	ds = ag
	dt = au
	du = c6
	dv = ah
	dw = ai
	dx = aj
	dy = ak
	dz = al
	dW = dP
	dX = at
	ay = 0
	goto bu
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	ae = 7
	goto b
aH:
	i6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	dQ = int64(*(*uint16)(unsafe.Add(a, uint32(i6)+8)))
	c9 = base.B2i32(dQ != 0)
	if c9 != 0 {
		fp = c9
		fq = aa
		fr = 20
		fs = 0
		gP = 0
		ap = dQ
		goto aI
	}
	fo = 0
	aF = c9
	r = fo
	as = bJ
	n = fo
	s = af
	o = Z
	t = ag
	u = aa
	v = ab
	w = ah
	x = ai
	y = aj
	z = ak
	A = al
	T = cg
	U = dQ
	goto d
aK:
	bM = ft
	goto aL
aM:
	if bM != 0 {
		fu = bM
		fv = da
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 94551
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16838181
	a5 = c + 32
	bN = 11
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, a5)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		B = a5
		C = bN
		D = aw
		E = db
		F = ac
		G = Z
		H = l
		I = aO
		J = aa
		K = q
		L = ab
		N = am
		O = an
		P = bK
		Q = bL
		R = ax
		V = aq
		W = ap
		S = 6
		goto a
	}
	goto aP
aQ:
	aF = a5
	r = bN
	as = aw
	n = 0
	s = ac
	o = Z
	t = aO
	u = aa
	v = ab
	w = am
	x = an
	y = bK
	z = bL
	A = ax
	T = aq
	U = ap
	goto d
aS:
	i = aw + Z
	fw = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	fx = 0
	fy = base.B2i32(fw < fx)
	if fy == fx {
		goto cd
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	fz = dc & 255
	if 0 <= dc {
		goto ce
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= dd {
		goto cf
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	gQ = base.I64_extend_i32_u(fA) & 255
	if 0 <= fA {
		aA = gQ
		aD = i
		goto f
	}
	dR = 255
	fB = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	gR = base.I64_extend_i32_u(dc)&dR<<14 ^ base.I64_extend_i32_u(dd)&dR<<7 ^ gQ<<21 ^ base.I64_extend_i32_u(fB)&dR ^ 270548992
	if 0 <= fB {
		aA = gR
		aD = i + 3
		goto f
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(i)+4)))
	gS = base.I64_extend_i32_u(fC)&255 ^ gR<<7 ^ 16384
	if 0 <= fC {
		aA = gS
		aD = i + 4
		goto f
	}
	fD = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	gT = base.I64_extend_i32_u(fD)&255 ^ gS<<7 ^ 16384
	if 0 <= fD {
		aA = gT
		aD = i + 5
		goto f
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	gU = base.I64_extend_i32_u(fE)&255 ^ gT<<7 ^ 16384
	if 0 <= fE {
		aA = gU
		aD = i + 6
		goto f
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	gV = base.I64_extend_i32_u(fF)&255 ^ gU<<7 ^ 16384
	if 0 <= fF {
		aA = gV
		aD = i + 7
		goto f
	}
	le = int64(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	aA = le | gV<<8 ^ 32768
	aD = i + 8
f:
	if 4294967296 <= uint64(aA) {
		goto cg
	}
	fG = base.I32_wrap_i64(aA)
ch:
	de = fG
	df = aD - i + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = de
	fH = df&255 + aw
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(bO) < 128 {
		dg = bO
		fJ = fH
		goto q
	}
	fI = 1
	fK = bO
	fL = fH
	fM = fI
	fN = int32(uint32(bO-12) >> (uint(fI) % 32))
ci:
	fO = fN + ac
	ad = fK
	dh = fO
	aE = fL
	di = fy
	aP = fM
	ar = base.B2i32(uint32(fO) <= uint32(ab))
	goto aT
q:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[33]))))
	fK = dg
	fL = fJ
	fM = 0
	fN = jf
	goto ci
cd:
	dg = fw
	fJ = aw + 1
	goto q
ce:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	de = jd&127<<7 | fz
	df = 2
	goto p
cf:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	de = dd&255 | (fz<<7&16256 | je&127<<14)
	df = 3
	goto p
cg:
	fG = -1
	goto ch
aU:
	if ar != 0 {
		fP = dh
		fQ = di
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 94557
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838181
	bP = 11
	a6 = c + 16
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, a6)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		B = ad
		C = bP
		D = aE
		E = a6
		F = ac
		G = Z
		H = l
		I = aO
		J = aa
		K = q
		L = ab
		N = am
		O = an
		P = aP
		Q = ar
		R = ax
		V = aq
		W = ap
		S = 7
		goto a
	}
	goto aX
aZ:
	e = ac + Z
	h = c + 56
	switch ad {
	case 0, 11:
		goto cj
	case 1:
		goto ck
	case 2:
		goto cl
	case 3:
		goto cm
	case 4:
		goto cn
	case 5:
		goto co
	case 6:
		goto cp
	case 7:
		goto cq
	case 8, 9:
		goto cr
	case 10:
		goto cs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = int32(uint32(ad-12) >> (uint(dj) % 32))
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(ad&dj<<(uint(dj)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jB)
c:
	jC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	a7 = an + jC
	if 63 < uint64(aq) {
		goto g
	}
	if int64(uint64(dL)>>(uint(aq)%64))&1 == 0 {
		goto g
	}
	bQ = 0
	jD = base.B2i32(aW == bQ)
	if aW == bQ {
		aQ = bQ
		bU = a7
		aR = jD
		aS = ax
		goto h
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(a7+16))))
	if jE&8 == 0 {
		goto g
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if jF&8 == 0 {
		goto g
	}
	dT = *(*int64)(unsafe.Add(a, uint32(a7)))
	dU = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(dU) < uint64(dT) {
		goto ct
	}
	dV = dU - dT
cu:
	jG = base.B2i32(uint64(dV) < 3)
	if uint64(dV) < 3 {
		aQ = bQ
		bU = a7
		aR = jG
		aS = ax
		goto h
	}
g:
	jH = *(*int32)(unsafe.Add(a, uint32(aI)))
	jI = *(*int32)(unsafe.Add(a, uint32(am+jH)))
	bR = 0
	bS = a7
	a8 = c + 56
	a9 = jI
	goto a0
cr:
	jA = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jA)
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ad - 8)
	goto c
cq:
	ls = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	lt = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	lu = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	lx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ly = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	lz = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	dS = ls + (lt<<48 | lu<<56 | lv<<40 | lw<<32 | lx<<24 | ly<<16 | lz<<8)
	*(*int64)(unsafe.Add(a, uint32(h))) = dS
	fU = 8
	if dS&4503599627370495 != 0 {
		goto cv
	}
	fV = fU
cw:
	gW = 9218868437227405312
	if dS&gW != gW {
		goto cx
	}
	fW = fV
cy:
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(fW)
	goto c
cp:
	lk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	ll = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	lq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	lr = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	jz = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jz)
	*(*int64)(unsafe.Add(a, uint32(h))) = lk + (lq<<48 | lr<<56 | lp<<40 | lo<<32 | ln<<24 | lm<<16 | ll<<8)
	goto c
co:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	jx = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	lg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	lh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	li = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	lj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	jy = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jy)
	*(*int64)(unsafe.Add(a, uint32(h))) = lg | (li<<16 | lj<<24 | lh<<8) | base.I64_extend_i32_u(jw|jx<<8)<<32
	goto c
cn:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	jv = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jv)
	fT = 16711935
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_s(base.I32_rotr(fS, int32(24))&fT | base.I32_rotr(fS&fT, int32(8)))
	goto c
cm:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	jt = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ju = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ju)
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_s(jr | (js<<8 | jt<<16))
	goto c
cl:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	jp = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	jq = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jq)
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_s(jo | jp<<8)
	goto c
ck:
	lf = int64(*(*int8)(unsafe.Add(a, uint32(e))))
	jn = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jn)
	*(*int64)(unsafe.Add(a, uint32(h))) = lf
	goto c
cj:
	jm = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jm)
	goto c
cs:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fR
	jl = 1025
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jl)
	*(*int32)(unsafe.Add(a, uint32(h))) = fR
	goto c
cv:
	fV = 1
	goto cw
cx:
	fW = fU
	goto cy
ct:
	dV = dT - dU
	goto cu
a1:
	m.StepsLeft = b - 1
	jK = Fn2046(m, a8, bS, a9)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		B = ad
		C = bR
		D = aE
		E = bS
		F = ac
		G = Z
		H = l
		I = a8
		J = aa
		K = q
		L = ab
		N = am
		O = an
		P = aP
		Q = ar
		R = a9
		V = aq
		W = ap
		S = 8
		goto a
	}
	bT = jK
	goto a2
a3:
	fX = jM
	goto a4
a5:
	if aP != 0 {
		goto cz
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[33]))))
	ba = jO
cA:
	dk = 0
	bk = aq + 1
	dl = base.B2i32(uint64(ap) <= uint64(bk))
	if uint64(ap) <= uint64(bk) {
		aF = ba
		r = aQ
		as = aE
		n = dk
		s = ac
		o = Z
		t = aR
		u = aa
		v = ab
		w = am
		x = an
		y = dl
		z = ar
		A = aS
		T = bk
		U = ap
		goto d
	}
	fY = an + 40
	fZ = am + 4
	f0 = ba + ac
	if ar != 0 {
		ft = ba
		da = aQ
		aw = aE
		db = dk
		ac = f0
		aO = aR
		am = fZ
		an = fY
		bK = dl
		bL = ar
		ax = aS
		aq = bk
		goto aJ
	}
	f1 = ba
	f2 = dk
	f3 = f0
	f4 = fZ
	f5 = fY
	f6 = dl
	gX = bk
	goto a6
cz:
	ba = int32(uint32(ad-12) >> 1)
	goto cA
a7:
	jQ = *(*int32)(unsafe.Add(a, _consts[18]))
	bV = base.B2i32(jQ == 0)
	goto a8
a9:
	if bV != 0 {
		f9 = bV
		aG = as
		goto bf
	}
	jS = *(*int32)(unsafe.Add(a, _consts[19]))
	bW = jS
	goto ba
bb:
	m.StepsLeft = b - 1
	jU = m.T0[bW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		B = bW
		C = r
		D = as
		E = n
		F = s
		G = o
		H = l
		I = t
		J = u
		K = q
		L = v
		N = w
		O = x
		P = y
		Q = z
		R = A
		V = T
		W = U
		S = 9
		goto a
	}
	dm = jU
	goto bc
bd:
	jX = 18699368
	jY = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = jY - dm
	jZ = 18699404
	j0 = *(*int32)(unsafe.Add(a, _consts[21]))
	f7 = j0 - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = f7
	f8 = f7
	goto be
bg:
	j2 = *(*int32)(unsafe.Add(a, _consts[22]))
	bb = j2
	goto bh
bi:
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		B = bb
		C = r
		D = aG
		E = n
		F = s
		G = o
		H = l
		I = t
		J = u
		K = q
		L = v
		N = w
		O = x
		P = y
		Q = z
		R = A
		V = T
		W = U
		S = 10
		goto a
	}
	goto bj
bk:
	if r != 0 {
		bY = bb
		aH = r
		bZ = aG
		bd = n
		b0 = s
		b1 = o
		b2 = l
		b3 = t
		b4 = u
		b5 = v
		b6 = w
		b7 = x
		b8 = y
		b9 = z
		ca = A
		ch = T
		ci = U
		goto i
	}
	ga = base.B2i32(n == 0)
	if n == 0 {
		bY = ga
		aH = r
		bZ = aG
		bd = n
		b0 = s
		b1 = o
		b2 = l
		b3 = t
		b4 = u
		b5 = v
		b6 = w
		b7 = x
		b8 = y
		b9 = z
		ca = A
		ch = T
		ci = U
		goto i
	}
	dn = ga
	bX = l + 1
	goto bl
bm:
	m.StepsLeft = b - 1
	j7 = Fn1813(m, j)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		B = dn
		C = r
		D = aG
		E = n
		F = s
		G = o
		H = bX
		I = t
		J = u
		K = q
		L = v
		N = w
		O = x
		P = y
		Q = z
		R = A
		V = T
		W = U
		S = 11
		goto a
	}
	bc = j7
	goto bn
bo:
	gb = base.B2i32(bc == 0)
	if bc == 0 {
		eY = gb
		a2 = bc
		cW = aG
		X = n
		af = s
		aM = o
		l = bX
		ag = t
		au = u
		bD = v
		ah = w
		ai = x
		aj = y
		ak = z
		al = A
		bi = T
		at = U
		goto ag
	}
	gc = gb
	goto bp
bq:
	ge = bY
	gf = aH
	goto bt
br:
	gd = 0
	goto bs
bv:
	if aW != 0 {
		ae = ay
		goto b
	}
	if q < 0 {
		ae = ay
		goto b
	}
	if ay != 0 {
		ae = ay
		goto b
	}
	if cb == 0 {
		ae = ay
		goto b
	}
	dA = c + 44
	goto bw
bx:
	gh = 0
	ke = m.G1
	if ke == 2 {
		goto cB
	}
	aT = j
	be = dA
	dC = gh
cC:
	km = m.G1
	if km == 2 {
		goto cD
	}
	dD = gh
cE:
	kt = m.G1
	gi = 0
	if base.B2i32(kt == gi)|base.B2i32(dD == gi) != 0 {
		goto cF
	}
	bf = dC
cG:
	kw = m.G1
	if kw == 0 {
		goto cH
	}
cI:
	gj = be
	gk = bf
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = m.G1
	if kx == 0 {
		goto cK
	}
	cc = gj
	dE = gk
cL:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(dD == 1) != 0 {
		goto cM
	}
	aU = dE
cN:
	kI = m.G1
	if kI == 0 {
		goto cO
	}
	gt = cc
cP:
	kJ = m.G1
	if kJ == 0 {
		dF = aU
		goto r
	}
	gu = gt
	gv = aU
cQ:
	kK = m.G1
	if kK == 0 {
		goto cR
	}
cS:
	gw = gv
cT:
	kL = m.G1
	if kL != 0 {
		goto cU
	}
	gx = 0
cV:
	dF = gx
r:
	kM = m.G1
	if kM == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kW = m.G1
	if kW == 1 {
		B = dA
		C = ay
		D = do
		E = cb
		F = dp
		G = dq
		H = dr
		I = ds
		J = dt
		K = q
		L = du
		N = dv
		O = dw
		P = dx
		Q = dy
		R = dz
		V = dW
		W = dX
		S = 12
		goto a
	}
	dH = gB
	goto by
cB:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(dB)))
	kk = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	aT = kj
	be = kl
	dC = kk
	goto cC
t:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = gA
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aT
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = gz
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 12
	gB = 0
	goto s
cD:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	dD = ks
	goto cE
cF:
	m.StepsLeft = b - 1
	ku = Fn2072(m, aT)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		gy = be
		gz = dC
		gA = 0
		goto t
	}
	bf = ku
	goto cG
cH:
	switch bf {
	case 0:
	default:
		dF = bf
		goto r
	case 16:
		gu = be
		gv = bf
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	goto cI
cK:
	bg = *(*int32)(unsafe.Add(a, uint32(aT)+116))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if ky != 0 {
		gw = bg
		goto cT
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+70)))
	gl = kz + kA<<1
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	gm = 8
	kC = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+26)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+1)))
	gn = *(*int32)(unsafe.Add(a, uint32(kC+kD&(kB<<(uint(gm)%32)|kE))))
	gp = 16711935
	gq = base.I32_rotr(gn, int32(24)) & gp
	cc = base.I32_rotr(gn&gp, gm) | gq
	dE = gq
	goto cL
cM:
	m.StepsLeft = b - 1
	kG = Fn2088(m, aT, cc)
	a = m.M
	b = m.StepsLeft
	gr = 1
	kH = m.G1
	if kH == gr {
		gy = cc
		gz = dE
		gA = gr
		goto t
	}
	aU = kG
	goto cN
cO:
	gs = base.B2i32(aU == 0)
	if aU == 0 {
		gj = gs
		gk = aU
		goto cJ
	}
	gt = gs
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(gu))) = 1
	goto cS
cU:
	gx = gw
	goto cV
cW:
	gB = dF
	goto s
bz:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	kY = base.B2i32(gC == 0)
	if gC == 0 {
		cI = kY
		bC = dH
		cJ = do
		eW = cb
		cK = dp
		cL = dq
		cM = dr
		cN = ds
		cO = dt
		q = -1
		cP = du
		cQ = dv
		cR = dw
		cS = dx
		cT = dy
		cU = dz
		dM = dW
		dN = dX
		goto ab
	}
	goto bA
bB:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(cj))) = k0
	m.G0 = c + 96
	m.StepsLeft = b
	return ae
}
func Fn2365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c5, c6, c7, c8, c9, l, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, O, c, bv, bw, bx, by, bz, bA, K, h, dk, dl, dm, dn, do int32
	var dp, dq, n, dr, ds, bB, at, dt, du, dv, dw, Z, aa, o, d, e int32
	var i, dx, bC, dy, aX, aY, bD, dz, bE, bF, bG, bH, bI, j, dA, bJ int32
	var P, au, dB, bK, dC, ab, dD, bL, bM, dE, dF, av, dG, bN, aZ, bO int32
	var bP, D, bQ, bR, bS, bT, L, E, dH, a0, bU, dI, bV, bW, bX, dJ int32
	var aw, bY, dK, bZ, ac, b0, ax, ay, ad, b1, dL, dM, ae, dN, b2, dO int32
	var b3, dP, dQ, dR, b4, a1, b5, b6, dS, a2, b7, a3, a4, a5, dT, a6 int32
	var dU, b8, dV, dW, dX, dY, dZ, a7, F, a8, d0, d1, b9, ca, Q, G int32
	var cb, cc, d2, az, cd, aA, aB, d3, d4, d5, a9, d6, d7, aC, ce, d8 int32
	var ba, cf, aD, cg, ch, ci, cj, ck, cl, p, aE, N, t, d9, R, ea int32
	var eb, ec, ed, ee, cm, ef, cn, eg, af, aF, ag, eh, ei, ej, ek, el int32
	var em, ah, en, eo, ep, eq, S, co, cp, H, er, es, et, eu, ev, ew int32
	var ex, bb, ey, cq, ez, cr, u, ai, eA, eB, cs, eC, ct, eD, eE, bc int32
	var eF, q, eG, eH, eI, eJ, eK, eL, cu, eM, cv, aG, eN, aH, eO, cw int32
	var bd, eP, be, eQ, cx, cy, eR, eS, eT, eU, eV, eW, aj, eX, eY, eZ int32
	var bf, e0, v, e1, e2, e3, cz, cA, e4, cB, e5, e6, aI, f, I, aJ int32
	var aK, e7, e8, e9, ak, fa, cC, al, am, fb, fc, cD, cE, cF, aL, fd int32
	var bg, cG, fe, ff, fg, fh, aM, T, fi, fj, fk, aN, fl, fm, fn, cH int32
	var aO, aP, fo, fp, cI, bh, fq, fr, fs, cJ, bi, bj, ft, cK, cL, fu int32
	var cM, fv, cN, bk, cO, cP, cQ, U, V, an, ao, ap, aq, fw, aQ, ar int32
	var J, W, aR, as, fx, bl, bm, cR, bn, aS, fy, bo, fz, aT, aU, bp int32
	var bq, fA, aV, fB, fC, fD, cS, fE, cT, cU, cV, fF, cW, fG, fH, fI int32
	var fJ, br, aW, fK, fL, fM, fN, cX, cY, fO, cZ, c0, fP, r, fQ, c1 int32
	var k, fR, w, x, y, z, A, B, C, fS, fT, fU, fV, fW, fX, s int32
	var fY, fZ, f0 int32
	var f1, c2, bs, bt, c3, X, f2, bu, c4, Y int64
	g = 0
	c5 = m.G1
	if c5 == 2 {
		goto o
	}
	O = l0
	c = l1
	bv = g
	bw = g
	bx = g
	by = g
	bz = g
	bA = g
	K = g
	h = g
p:
	dk = m.G1
	if dk == 2 {
		goto q
	}
	n = g
r:
	dr = m.G1
	if dr == 0 {
		goto s
	}
	Z = bv
	aa = bw
	o = bx
	d = by
	e = bz
	i = bA
t:
	dx = m.G1
	if dx == 0 {
		goto u
	}
	bE = O
	bF = Z
	bG = aa
v:
	bH = bE
	bI = bF
	j = bG
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if dA == 0 {
		goto x
	}
	P = bH
	au = bI
y:
	dB = m.G1
	if dB == 0 {
		goto z
	}
	ab = au
A:
	dD = m.G1
	bL = 0
	if base.B2i32(dD == bL)|base.B2i32(n == bL) != 0 {
		goto B
	}
	av = P
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	bS = av
	bT = ab
E:
	L = bS
	E = bT
d:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	bU = j
G:
	dI = m.G1
	if dI == 0 {
		r = E
		goto b
	}
	bV = L
	bW = E
	bX = bU
H:
	dJ = m.G1
	if dJ == 0 {
		goto I
	}
	bZ = bV
	ac = bW
	b0 = bX
	ax = o
J:
	ay = bZ
	ad = b0
	b1 = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto L
	}
	ae = b1
M:
	dN = m.G1
	if ae != 0 {
		goto N
	}
	b2 = 1
O:
	if b2 != 0 {
		goto P
	}
Q:
	dR = m.G1
	if dR == 0 {
		goto R
	}
	b5 = ay
	b6 = ad
S:
	dS = m.G1
	if dS == 0 {
		k = ac
		goto a
	}
	a2 = b5
	b7 = ac
	a3 = b6
	a4 = ax
	a5 = ae
T:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	a7 = a2
	F = b7
	a8 = a3
V:
	d0 = m.G1
	if d0 == 0 {
		goto W
	}
	b9 = a7
	ca = a8
X:
	Q = b9
	G = ca
	cb = a4
	cc = a5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto Z
	}
	aA = cb
	aB = cc
aa:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 2) != 0 {
		goto ab
	}
	a9 = aA
ac:
	d6 = m.G1
	if d6 == 0 {
		goto ad
	}
	ci = Q
	cj = G
	ck = a9
	cl = aB
ae:
	p = ci
	aE = cj
	N = ck
	t = cl
f:
	d9 = m.G1
	if d9 != 0 {
		goto af
	}
	R = base.B2i32(p <= F)
ag:
	ea = m.G1
	if ea == 0 {
		goto ah
	}
ai:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(n == 3) != 0 {
		goto aj
	}
ak:
	ed = m.G1
	if ed == 0 {
		goto al
	}
am:
	ee = m.G1
	if ee == 0 {
		goto an
	}
	af = F
	aF = R
	ag = N
ao:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(n == 4) != 0 {
		goto ap
	}
	v = p
aq:
	e1 = m.G1
	if e1 == 0 {
		goto ar
	}
	aI = af
	f = aF
	I = ag
	aJ = t
	aK = h
as:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(n == 5) != 0 {
		goto at
	}
	ak = aI
au:
	fa = m.G1
	if fa == 0 {
		goto av
	}
	al = aJ
	am = aK
aw:
	fb = m.G1
	if fb == 0 {
		goto ax
	}
	aL = ak
ay:
	fd = m.G1
	if fd == 0 {
		goto az
	}
	aM = aL
	T = I
aA:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(n == 6) != 0 {
		goto aB
	}
	aN = aM
aC:
	fl = m.G1
	if fl == 0 {
		goto aD
	}
	aO = aN
	aP = T
g:
	fo = m.G1
	if fo == 0 {
		goto aE
	}
aF:
	cI = aO
	bh = aP
aG:
	fq = m.G1
	if fq == 0 {
		goto aH
	}
	bi = cI
	bj = bh
l:
	ft = m.G1
	if ft == 0 {
		goto aI
	}
aJ:
	cK = bi
	cL = bj
aK:
	fu = m.G1
	if fu == 0 {
		goto aL
	}
	cQ = cK
aM:
	U = v
	V = cQ
	an = f
	ao = cL
	ap = al
	aq = am
e:
	fw = m.G1
	if fw == 0 {
		goto aN
	}
	aQ = U
	ar = V
	J = an
	W = ao
	aR = ap
	as = aq
h:
	fx = m.G1
	if fx == 0 {
		goto aO
	}
	aT = aQ
	aU = ar
	bp = W
	bq = aR
aP:
	fA = m.G1
	if fA == 0 {
		goto aQ
	}
	aV = aT
aR:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 7) != 0 {
		goto aS
	}
	cS = aV
aT:
	fE = m.G1
	if fE == 0 {
		goto aU
	}
	cU = cS
aV:
	cV = cU
aW:
	fF = m.G1
	if fF == 0 {
		goto aX
	}
	br = cV
	aW = aU
aY:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(n == 8) != 0 {
		goto aZ
	}
a0:
	fM = m.G1
	if fM == 0 {
		goto a1
	}
	cZ = aW
a2:
	c0 = cZ
a3:
	fP = m.G1
	if fP == 0 {
		goto a4
	}
	r = c0
b:
	fQ = m.G1
	if fQ != 0 {
		goto a5
	}
	c1 = 0
a6:
	k = c1
a:
	fR = m.G1
	if fR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 40
	c9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+32))
	di = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = da
	c = dj
	bv = db
	bw = dc
	bx = dd
	by = de
	bz = df
	bA = dg
	K = dh
	h = di
	goto p
c:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = C
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = w
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = B
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 40
	m.StepsLeft = b
	return 0
q:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	n = dq
	goto r
s:
	ds = m.G0
	bB = ds - 96
	m.G0 = bB
	at = *(*int32)(unsafe.Add(a, uint32(O)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(at)+8))
	du = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = dw - 168
	aa = at
	o = du
	d = bB
	e = dv
	i = dt
	goto t
u:
	switch Z {
	case 0, 2, 11:
		bV = O
		bW = Z
		bX = aa
		goto H
	case 1:
		a2 = O
		b7 = Z
		a3 = aa
		a4 = o
		a5 = K
		goto T
	default:
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+26)))
	dy = base.B2i32(bC&2 == 0)
	if bC&2 == 0 {
		r = dy
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aY = base.B2i32(aX == 0)
	if aX == 0 {
		r = aY
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dz = base.B2i32(0 < bD)
	if 0 < bD {
		r = aY
		goto b
	}
	bE = dz
	bF = aY
	bG = aX
	goto v
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = bJ
	au = base.B2i32(bJ < 0)
	goto y
z:
	if au != 0 {
		L = P
		E = au
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bK != 0 {
		L = P
		E = bK
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = dC
	goto A
B:
	bM = 0
	m.StepsLeft = b - 1
	dE = Fn2472(m, bM, c, ab, P)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		w = P
		x = ab
		y = j
		z = o
		A = K
		B = h
		C = bM
		goto c
	}
	av = dE
	goto C
D:
	if av != 0 {
		L = av
		E = ab
		goto d
	}
	m.StepsLeft = b - 1
	bN = Fn2392(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = base.B2i32(65 < uint32(bN))
	if aZ == 0 {
		goto a8
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if bN == 66 {
		goto a9
	}
	bR = base.B2i32(D&255 == 67)
	if D&255 == 67 {
		aQ = bR
		ar = D
		J = j
		W = o
		aR = K
		as = h
		goto h
	}
	bS = bR
	bT = D
	goto E
a8:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	bP = base.B2i32(bO == 65)
	if bO == 65 {
		aQ = bP
		ar = aZ
		J = j
		W = o
		aR = K
		as = h
		goto h
	}
	L = bP
	E = aZ
	goto d
a9:
	bQ = base.B2i32(D&255 != 66)
	if D&255 != 66 {
		L = bQ
		E = D
		goto d
	}
	aQ = bQ
	ar = D
	J = j
	W = o
	aR = K
	as = h
	goto h
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a0 != 0 {
		bH = L
		bI = E
		j = a0
		goto w
	}
	bU = a0
	goto G
I:
	aw = 0
	if o == aw {
		k = aw
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if bY <= 0 {
		k = aw
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bZ = bY
	ac = aw
	b0 = o + 24
	ax = dK
	goto J
L:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = base.B2i32(dM != ax)
	goto M
N:
	b2 = dN
	goto O
P:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(n == 1) != 0 {
		goto ba
	}
bb:
	dQ = m.G1
	if dQ == 0 {
		k = ac
		goto a
	}
	goto Q
ba:
	m.StepsLeft = b - 1
	Fn2588(m, e, i, c)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dP = m.G1
	if dP == b3 {
		w = ay
		x = ac
		y = ad
		z = ax
		A = ae
		B = h
		C = b3
		goto c
	}
	goto bb
R:
	b4 = ad + 48
	a1 = ay - 1
	if a1 != 0 {
		ay = a1
		ad = b4
		b1 = ae
		goto K
	}
	b5 = a1
	b6 = b4
	goto S
U:
	a6 = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+26)))
	if dU&2 != 0 {
		k = a6
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dV = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if b8 != dV {
		k = a6
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dW != 0 {
		k = a6
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+136))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+40))
	a7 = base.B2i32(0 < dZ)
	F = dY
	a8 = b8
	goto V
W:
	if a7 != 0 {
		d1 = *(*int32)(unsafe.Add(a, uint32(i)+36))
		b9 = 0
		ca = d1
		goto X
	}
	p = 0
	aE = a8
	N = a4
	t = a5
	goto f
Z:
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = base.B2i32(az == c)
	if az == c {
		p = Q
		aE = G
		N = az
		t = cd
		goto f
	}
	aA = az
	aB = cd
	goto aa
ab:
	m.StepsLeft = b - 1
	d4 = Fn2472(m, 0, aA, c, -1)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		w = Q
		x = F
		y = G
		z = aA
		A = aB
		B = h
		C = 2
		goto c
	}
	a9 = d4
	goto ac
ad:
	if a9 == 0 {
		goto bc
	}
	ba = aB
bd:
	cf = G + 24
	aD = Q + 1
	cg = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ch = base.B2i32(aD < cg)
	if aD < cg {
		Q = aD
		G = cf
		cb = ch
		cc = ba
		goto Y
	}
	ci = aD
	cj = cf
	ck = ch
	cl = ba
	goto ae
bc:
	d7 = *(*int32)(unsafe.Add(a, uint32(G)))
	aC = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = base.B2i32(0 <= aC^ce)
	if 0 <= aC^ce {
		p = Q
		aE = G
		N = d8
		t = aC
		goto f
	}
	ba = aC
	goto bd
af:
	R = aE
	goto ag
ah:
	if R != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1725(m, e, 16806991, d)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		w = p
		x = F
		y = R
		z = N
		A = t
		B = h
		C = 3
		goto c
	}
	goto ak
al:
	U = F
	V = F
	an = R
	ao = N
	ap = t
	aq = h
	goto e
an:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ef = base.B2i32(p < cm)
	if p < cm {
		U = p
		V = ef
		an = R
		ao = N
		ap = t
		aq = h
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+80)))
	af = eg
	aF = cn
	ag = 0
	goto ao
ap:
	ei = m.G1
	if ei == 2 {
		goto be
	}
	S = aF
	co = g
	cp = g
	H = i
	c2 = 0
bf:
	er = m.G1
	if er == 2 {
		goto bg
	}
	bb = g
bh:
	ey = m.G1
	if ey == 0 {
		goto bi
	}
	cr = g
	u = co
	ai = cp
	bt = c2
bj:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	X = bt
bl:
	eB = m.G1
	if u != 0 {
		goto bm
	}
	cs = 1
bn:
	if cs != 0 {
		goto bo
	}
	q = S
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
br:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(bb == 1) != 0 {
		goto bs
	}
	cv = q
bt:
	aG = cv
bu:
	eN = m.G1
	if eN == 0 {
		goto bv
	}
	aH = aG
i:
	eO = m.G1
	if eO != 0 {
		goto bw
	}
	cw = u
bx:
	bd = cw
by:
	eP = m.G1
	if eP == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e0 = m.G1
	if e0 == 1 {
		w = p
		x = af
		y = aF
		z = ag
		A = t
		B = h
		C = 4
		goto c
	}
	v = bf
	goto aq
be:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f1 = *(*int64)(unsafe.Add(a, uint32(ah)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	S = en
	co = ep
	cp = eq
	H = eo
	c2 = f1
	goto bf
m:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cy
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cx
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(aj)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = ai
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	bf = 0
	goto j
bg:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bb = ex
	goto bh
bi:
	cq = *(*int32)(unsafe.Add(a, uint32(H)+40))
	bs = base.I64_extend_i32_s(cq)
	ez = *(*int32)(unsafe.Add(a, uint32(H)+36))
	cr = base.B2i32(bs&(bs-1) != 0)
	u = ez
	ai = cq
	bt = bs
	goto bj
bk:
	if cr != 0 {
		aH = S
		goto i
	}
	if ai != 0 {
		goto bA
	}
	c3 = 24
bB:
	X = c3
	goto bl
bA:
	c3 = bt * 48
	goto bB
bm:
	cs = eB
	goto bn
bo:
	eC = m.G1
	ct = 0
	if base.B2i32(eC == ct)|base.B2i32(bb == ct) != 0 {
		goto bC
	}
	bc = S
bD:
	eF = m.G1
	if eF == 0 {
		aG = bc
		goto bu
	}
	q = bc
	goto bp
bC:
	m.StepsLeft = b - 1
	eD = Fn1684(m, S, X)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		cx = S
		cy = 0
		goto m
	}
	bc = eD
	goto bD
bq:
	eH = *(*int32)(unsafe.Add(a, uint32(q)+380))
	if uint32(eH) <= uint32(u) {
		goto k
	}
	eI = *(*int32)(unsafe.Add(a, uint32(q)+372))
	if uint32(eI) <= uint32(u) {
		goto bE
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+376))
	if uint32(u) < uint32(eJ) {
		goto k
	}
	f2 = int64(*(*uint16)(unsafe.Add(a, uint32(q)+334)))
	if uint64(X) <= uint64(f2) {
		aH = q
		goto i
	}
k:
	goto br
bE:
	if uint64(X) < 129 {
		aH = q
		goto i
	}
	goto k
bs:
	m.StepsLeft = b - 1
	eL = Fn1685(m, q, u, X)
	a = m.M
	b = m.StepsLeft
	cu = 1
	eM = m.G1
	if eM == cu {
		cx = q
		cy = cu
		goto m
	}
	cv = eL
	goto bt
bv:
	if aG != 0 {
		bd = aG
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = u
	bf = -1
	goto j
bw:
	cw = aH
	goto bx
bz:
	be = ai*24 + bd
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(be))) = bu
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = bd
	bf = ai
	goto j
ar:
	e2 = base.B2i32(v < 0)
	if v < 0 {
		U = v
		V = af
		an = e2
		ao = ag
		ap = t
		aq = h
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cz = e3 + v*24
	*(*int32)(unsafe.Add(a, uint32(cz))) = c
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cA != 0 {
		goto bF
	}
	cB = ag
bG:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = af & 255
	f = cz
	I = cB
	aJ = e5
	aK = e6
	goto as
bF:
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = e4
	goto bG
at:
	m.StepsLeft = b - 1
	e8 = Fn1896(m, aJ, aK, I, aI, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		w = v
		x = aI
		y = f
		z = I
		A = aJ
		B = aK
		C = 5
		goto c
	}
	ak = e8
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = cC
	am = base.B2i32(cC == 0)
	goto aw
ax:
	if am != 0 {
		bi = ak
		bj = I
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	cD = fc & 32
	if cD != 0 {
		bi = cD
		bj = I
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cE
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cE + cF
	aL = base.B2i32(I != cF)
	goto ay
az:
	if aL != 0 {
		aO = aL
		aP = I
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(al)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(bg)))
	fe = base.B2i32(cG != 1)
	if cG != 1 {
		aO = fe
		aP = bg
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	aM = ff
	T = fh
	goto aA
aB:
	m.StepsLeft = b - 1
	fj = Fn2472(m, 0, aM, T, -1)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		w = v
		x = aM
		y = f
		z = T
		A = al
		B = am
		C = 6
		goto c
	}
	aN = fj
	goto aC
aD:
	if aN != 0 {
		aO = aN
		aP = T
		goto g
	}
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fm)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cH = int32(uint32(fn)>>2) & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(cH)
	cI = cH
	bh = T
	goto aG
aE:
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fp)
	goto aF
aH:
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	cJ = int32(uint32(fs)>>20) & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(cJ)
	cK = cJ
	cL = bh
	goto aK
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	goto aJ
aL:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fv = base.B2i32(cM&4 == 0)
	if cM&4 == 0 {
		cP = fv
		goto n
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if cN != 0 {
		cP = cN
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bk
	cO = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cO
	U = v
	V = cO
	an = f
	ao = bk
	ap = al
	aq = am
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	cQ = cP
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(U)
	c0 = V
	goto a3
aO:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bl&50331648 != 0 {
		r = ar
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	if bm <= 0 {
		r = bm
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bn = W + 24
	aS = bm
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cR != fy {
		goto bI
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fz != 0 {
		r = aS
		goto b
	}
	aT = base.B2i32(0 <= bl)
	aU = aS
	bp = cR
	bq = bl
	goto aP
bI:
	bo = aS - 1
	if bo != 0 {
		bn = bn + 48
		aS = bo
		goto bH
	}
	r = bo
	goto b
aQ:
	if aT != 0 {
		cV = aT
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = c4
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = c4
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1225
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = e
	aV = d + 68
	goto aR
aS:
	m.StepsLeft = b - 1
	fC = Fn1844(m, aV, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		w = aV
		x = aU
		y = J
		z = bp
		A = bq
		B = as
		C = 7
		goto c
	}
	cS = fC
	goto aT
aU:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if cT != 0 {
		r = aU
		goto b
	}
	cU = cT
	goto aV
aX:
	cW = 2
	fG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if fG != 0 {
		k = cW
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	fH = 170
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(fJ)
	br = d + 16
	aW = cW
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2588(m, e, i, br)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		w = br
		x = aW
		y = J
		z = bp
		A = bq
		B = as
		C = 8
		goto c
	}
	goto a0
a1:
	fN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if fN != 0 {
		k = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	cX = int32(*(*int16)(unsafe.Add(a, uint32(d)+50)))
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(cX)
	cY = cX * 20
	fO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(cY+fO)+4)) = c
	cZ = cY
	goto a2
a4:
	k = 1
	goto a
a5:
	c1 = r
	goto a6
a7:
	m.G0 = d + 96
	m.StepsLeft = b
	return k
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	gc = Fn2442(m, am, aE, dC)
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
	gh = Fn2311(m, am, aa, dE, dE)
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
	gu = Fn1684(m, bl, 52)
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
	Fn1725(m, c, 16970054, bp)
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
	gY = Fn1684(m, bt, 72)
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
	Fn1664(m, bt, aH)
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
	hJ = Fn1685(m, J, C, dr)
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
	Fn1864(m, J, C)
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
	Fn1664(m, J, aL)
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
	ih = Fn1684(m, bG, 52)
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
	Fn1725(m, c, 16970054, B)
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
	iL = Fn1684(m, bN, 72)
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
	Fn1664(m, bN, aP)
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
	jw = Fn1685(m, L, D, ds)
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
	Fn1864(m, L, D)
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
	Fn1664(m, L, aS)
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
	jZ = Fn1684(m, bV, 52)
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
	Fn1725(m, c, 16970054, bX)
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
	ks = Fn1684(m, b1, 72)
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
	Fn1664(m, b1, a1)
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
	kQ = Fn2311(m, am, ay, e9, e9)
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
	lb = Fn1684(m, b5, 72)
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
	Fn1664(m, b5, a4)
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
	lW = Fn1685(m, Q, E, dt)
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
	Fn1864(m, Q, E)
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
	Fn1664(m, Q, a8)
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
	ms = Fn2244(m, c, bb, d, j, ce, ce, ce, 276955136, ce)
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
	my = Fn2240(m, c, R, cf)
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
	Fn2120(m, am, R, fC)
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
func Fn2526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, fA, fB, fC, fD, fE, h, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, w, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, fS, fT, fU, fV, fW, fX, fY, dh, fZ, f0, f1, f2, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, bN, dr, ds, dt, bO, bP, du, dv, dw, dx int32
	var f3, dy, bQ, f4, dz, dA, dB, dC, dD, dE, dF, c, dG, bR, bS, bT int32
	var bU, t, aO, W, X, K, aP, bV, aQ, f5, f6, aR, f7, dH, dI, dJ int32
	var dK, dL, dM, Y, Z, d, aa, aS, f8, f9, aT, ga, dN, dO, bW, gb int32
	var aU, gc, dP, aV, gd, dQ, bX, aW, ge, ab, gf, bY, bZ, b0, b1, b2 int32
	var b3, ac, ad, aX, gg, dR, dS, gh, gi, aY, gj, dT, dU, ae, L, af int32
	var gk, gl, gm, gn, dV, gp, aZ, gq, dW, gr, N, a0, gs, u, a1, dX int32
	var dY, gt, b4, dZ, d0, b5, gu, a2, b6, gv, gw, gx, gy, q, a3, v int32
	var a4, gz, b7, gA, gB, gC, gD, gE, a5, gF, gG, gH, gI, ag, x, d1 int32
	var b8, gJ, gK, gL, gM, gN, gO, gP, a6, gQ, gR, a7, gS, ah, gT, a8 int32
	var d2, d3, gU, b9, d4, ca, ai, a9, gV, d5, gW, gX, aj, gY, ak, d6 int32
	var d7, gZ, al, g0, ba, d8, d9, g1, cb, ea, cc, bb, cd, g2, g3, eb int32
	var g4, bc, g5, ec, y, O, z, g6, g7, g8, ed, ce, g9, cf, cg, ch int32
	var ci, ha, hb, hc, hd, he, hf, bd, hg, hh, hi, ee, ef, hj, P, hk int32
	var hl, hm, hn, be, am, cj, eg, eh, ei, ho, ej, ck, A, hp, cl, bf int32
	var cm, hq, hr, hs, cn, ek, an, ht, el, em, hu, en, eo, ep, eq, er int32
	var es, et, r, s, i, e, hv, ao, eu, hw, ap, bg, hx, ev, hy, hz int32
	var hA, hB, bh, f, o, hC, Q, hD, B, hE, hF, hG, hH, hI, co, hJ int32
	var hK, hL, ew, ex, cp, hM, hN, hO, hP, hQ, hR, hS, ey, hT, ez, R int32
	var bi, hU, hV, C, eA, hW, cq, hX, eB, hY, hZ, h0, h1, eC, h2, cr int32
	var cs, h3, h4, h5, bj, h6, h7, eD, eE, bk, S, ct, eF, h8, bl, eG int32
	var eH, cu, h9, eI, cv, ia, ib, ic, id, ie, bm, ig, ih, ii, ij, aq int32
	var D, eJ, cw, ik, il, im, in, io, ip, iq, bn, ir, is, bo, it, ar int32
	var iu, bp, eK, eL, iv, cx, eM, cy, as, bq, iw, eN, ix, iy, at, iz int32
	var au, eO, eP, iA, av, iB, br, eQ, eR, iC, cz, eS, cA, bs, cB, iD int32
	var iE, eT, iF, bt, iG, eU, E, T, F, iH, iI, iJ, eV, cC, iK, cD int32
	var cE, cF, cG, iL, iM, iN, iO, iP, iQ, bu, iR, iS, iT, eW, iU, bv int32
	var iV, iW, eX, aw, iX, iY, iZ, i0, i1, i2, i3, cH, i4, i5, i6, eY int32
	var i7, ax, i8, eZ, i9, U, e0, ay, e1, bw, e2, ja, e3, cI, jb, jc int32
	var jd, az, G, je, e4, jf, jg, jh, cJ, ji, cK, jj, cL, jk, jl, jm int32
	var jn, jo, bx, jp, jq, jr, js, aA, H, e5, cM, jt, ju, jv, jw, jx int32
	var jy, jz, by, jA, jB, bz, jC, aB, jD, bA, e6, e7, jE, cN, e8, cO int32
	var aC, bB, jF, e9, jG, jH, aD, jI, aE, fa, fb, jJ, aF, jK, bC, fc int32
	var fd, jL, cP, fe, cQ, bD, cR, jM, jN, ff, jO, bE, jP, fg, I, V int32
	var J, jQ, jR, jS, fh, cS, jT, cT, cU, cV, cW, jU, jV, jW, jX, jY int32
	var jZ, bF, j0, j1, j2, fi, j3, fj, bG, j4, j5, fk, bH, cX, j6, j7 int32
	var bI, aG, bJ, cY, j8, cZ, fl, j9, fm, aH, bK, bL, aI, ka, kb, bM int32
	var kc, fn, kd, c0, fo, ke, p, j, k, l, kf, fp, c1, fq, fr, fs int32
	var ft, fu, c2, c3, fv, c4, kg, fw, kh, fx, ki, fy, fz, kj, aJ, aK int32
	var aL, aM, aN, kk, kl, km, kn, ko, kp, n, kq, kr, ks int32
	g = 0
	fA = m.G1
	if fA == 2 {
		goto E
	}
	w = l0
	c5 = g
	c6 = g
	c7 = g
	c8 = g
	c9 = g
	da = g
	db = g
	dc = g
	dd = g
	de = g
	df = g
	dg = g
F:
	fS = m.G1
	if fS == 2 {
		goto G
	}
	dh = g
H:
	fZ = m.G1
	if fZ == 0 {
		goto I
	}
	di = c8
	dj = da
	dk = db
	dl = dc
	dm = dd
J:
	dn = w
	do = c5
	dp = c6
	dq = c7
	bN = di
	dr = c9
	ds = dj
	dt = dk
	bO = dl
	bP = dm
	du = dh
	dv = de
	dw = df
	dx = dg
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = m.G1
	if f3 == 0 {
		goto L
	}
	dB = do
	dC = bN
	dD = dv
	dE = dw
	dF = dx
M:
	c = dn
	dG = dB
	bR = dp
	bS = dq
	bT = dC
	bU = dr
	t = ds
	aO = dt
	W = bO
	X = bP
	K = du
	aP = dD
	bV = dE
	aQ = dF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = m.G1
	if f5 == 0 {
		goto O
	}
	aR = dG
P:
	f7 = m.G1
	if f7 == 0 {
		goto Q
	}
	dJ = aR
	dK = bR
	dL = bT
R:
	dM = dJ
	Y = dK
	Z = bS
	d = dL
	aa = bU
	aS = aO
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = m.G1
	if f8 == 0 {
		goto T
	}
	aT = dM
U:
	ga = m.G1
	if ga == 0 {
		goto V
	}
	bW = aT
W:
	gb = m.G1
	if gb == 0 {
		goto X
	}
	b3 = bW
	ac = Y
	ad = Z
	aX = aa
Y:
	gg = m.G1
	dR = 0
	if base.B2i32(gg == dR)|base.B2i32(K == dR) != 0 {
		goto Z
	}
	aY = b3
aa:
	gj = m.G1
	if aY != 0 {
		goto ab
	}
	dT = 1
ac:
	if dT == 0 {
		p = aY
		j = ac
		k = ad
		l = aX
		goto a
	}
	dU = aY
	ae = ac
	L = ad
	af = aX
ad:
	gk = m.G1
	if gk == 0 {
		goto ae
	}
	aZ = dU
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	q = aZ
	a3 = ae
	v = L
	a4 = af
ah:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(K == 1) != 0 {
		goto ai
	}
	P = a3
aj:
	hk = m.G1
	if hk == 0 {
		goto ak
	}
	eq = q
	er = P
	es = v
	et = a4
al:
	r = eq
	s = er
	i = es
	e = et
b:
	hv = m.G1
	if hv == 0 {
		goto am
	}
	ap = r
	bg = s
an:
	hx = m.G1
	if hx == 0 {
		goto ao
	}
	bh = ap
	f = bg
	o = i
ap:
	hC = m.G1
	if hC == 0 {
		goto aq
	}
	Q = bh
ar:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(K == 2) != 0 {
		goto as
	}
	ax = Q
at:
	i8 = m.G1
	if i8 == 0 {
		goto au
	}
	eZ = ax
av:
	i9 = m.G1
	if i9 == 0 {
		goto aw
	}
	az = eZ
	G = e
ax:
	je = m.G1
	if az != 0 {
		goto ay
	}
	e4 = 1
az:
	if e4 != 0 {
		goto aA
	}
	cK = az
aB:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(K == 4) != 0 {
		goto aC
	}
	fj = cK
aD:
	bG = fj
aE:
	j4 = m.G1
	if j4 == 0 {
		goto aF
	}
	fk = bG
aG:
	bH = fk
	cX = G
p:
	j6 = m.G1
	if j6 == 0 {
		goto aH
	}
	aH = bH
	bK = f
	bL = o
	aI = cX
k:
	ka = m.G1
	if ka == 0 {
		goto aI
	}
	p = aH
	j = bK
	k = bL
	l = aI
a:
	kf = m.G1
	if kf == 0 {
		goto aJ
	}
	fs = p
	ft = d
aK:
	fu = fs
	c2 = j
	c3 = k
	fv = ft
	c4 = l
aL:
	kg = m.G1
	if kg == 0 {
		goto aM
	}
aN:
	kh = m.G1
	if kh == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 52
	fE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fN = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fO = *(*int32)(unsafe.Add(a, uint32(h)+40))
	fP = *(*int32)(unsafe.Add(a, uint32(h)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = fF
	c5 = fR
	c6 = fG
	c7 = fH
	c8 = fI
	c9 = fJ
	da = fK
	db = fL
	dc = fM
	dd = fN
	de = fO
	df = fP
	dg = fQ
	goto F
c:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = aN
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aQ
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 52
	m.StepsLeft = b
	return 0
G:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	dh = fY
	goto H
I:
	f0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	di = f2
	dj = f0
	dk = f1
	dl = w + 72
	dm = w + 28
	goto J
L:
	dy = 1
	bQ = bN&255 - dy
	f4 = *(*int32)(unsafe.Add(a, uint32(bP+bQ<<2)))
	dz = bO + bQ<<(uint(dy)%32)
	dA = int32(*(*int16)(unsafe.Add(a, uint32(dz))))
	dB = dz
	dC = bQ
	dD = f4
	dE = base.B2i32(dA != -2)
	dF = dA
	goto M
O:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = base.B2i32(f6 <= aO)
	goto P
Q:
	if aR != 0 {
		fu = aR
		c2 = bR
		c3 = bS
		fv = bT
		c4 = bU
		goto aL
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dI = aO * 48
	dJ = dH
	dK = dI
	dL = dH + dI
	goto R
T:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = base.B2i32(aP != f9)
	goto U
V:
	if aT != 0 {
		p = aT
		j = Y
		k = Z
		l = aa
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dO = base.B2i32(aQ != dN)
	if aQ != dN {
		p = dO
		j = Y
		k = Z
		l = aa
		goto a
	}
	bW = dO
	goto W
X:
	if bV != 0 {
		dU = bW
		ae = Y
		L = Z
		af = aa
		goto ad
	}
	aU = 0
	gc = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	if dP == aU {
		bX = aU
		goto q
	}
	aV = dP
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	if gd&32 == 0 {
		bX = aV
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if dQ != 0 {
		aV = dQ
		goto aP
	}
	bX = 0
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = base.B2i32(aW == 0)
	if aW == 0 {
		b0 = aW
		b1 = aU
		b2 = ge
		goto r
	}
	ab = aW
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	bY = gf & 32
	if bY == 0 {
		goto aR
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if bZ != 0 {
		ab = bZ
		goto aQ
	}
	b0 = bZ
	b1 = aU
	b2 = bY
r:
	b3 = b0
	ac = b1
	ad = bX
	aX = b2
	goto Y
aR:
	b0 = ab
	b1 = ab
	b2 = bY
	goto r
Z:
	dS = 0
	m.StepsLeft = b - 1
	gh = Fn2472(m, dS, ad, ac, aP)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		aJ = b3
		aK = ac
		aL = ad
		aM = aX
		aN = dS
		goto c
	}
	aY = gh
	goto aa
ab:
	dT = gj
	goto ac
ae:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if 2 <= uint32(gl) {
		goto aS
	}
aT:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aZ = base.B2i32(gp&8 == 0)
	goto af
aS:
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+4)))
	dV = gn & 1
	if dV != 0 {
		p = dV
		j = ae
		k = L
		l = af
		goto a
	}
	goto aT
ag:
	if aZ != 0 {
		r = aZ
		s = ae
		i = L
		e = af
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	gr = base.B2i32(10 < uint32(dW))
	if 10 < uint32(dW) {
		r = gr
		s = ae
		i = L
		e = af
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gs = base.B2i32(a0 == 0)
	if a0 == 0 {
		r = a0
		s = gs
		i = L
		e = N
		goto b
	}
	u = a0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a1&532480 == 0 {
		goto aV
	}
	dX = 0
	dY = base.B2i32(a1&524288 == dX)
	if dY == dX {
		goto aW
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if b4 != 114 {
		a2 = b4
		goto s
	}
	dZ = b4
	d0 = u + 12
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if b5 != 0 {
		u = b5
		goto aU
	}
	r = b5
	s = dZ
	i = a1
	e = N
	goto b
s:
	b6 = a1 & 32
	if b6 != 0 {
		r = u
		s = a2
		i = b6
		e = N
		goto b
	}
	gv = base.B2i32(a2&255 != 168)
	if a2&255 != 168 {
		r = u
		s = gv
		i = b6
		e = N
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	q = u
	a3 = gy
	v = gw
	a4 = N
	goto ah
aV:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	a2 = gu
	goto s
aW:
	gt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dZ = dY
	d0 = gt + 8
	goto aX
ai:
	b7 = 0
	gA = m.G1
	if gA == 2 {
		goto aY
	}
	ag = a3
	x = a4
	d1 = b7
	b8 = b7
aZ:
	gJ = m.G1
	if gJ == 2 {
		goto a0
	}
	a6 = b7
a1:
	gQ = m.G1
	if gQ == 0 {
		goto a2
	}
	a7 = d1
a3:
	gS = m.G1
	if gS == 0 {
		goto a4
	}
	ca = x
	ai = a7
	a9 = b8
a5:
	gV = m.G1
	d5 = 0
	if base.B2i32(gV == d5)|base.B2i32(a6 == d5) != 0 {
		goto a6
	}
	aj = ca
a7:
	gY = m.G1
	if gY == 0 {
		goto a8
	}
	ak = aj
	d6 = ai
	d7 = a9
a9:
	gZ = m.G1
	if gZ == 0 {
		goto ba
	}
	cc = ak
	bb = d6
	cd = d7
bb:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(a6 == 1) != 0 {
		goto bc
	}
	bc = cc
bd:
	g5 = m.G1
	if bc != 0 {
		goto be
	}
	ec = 1
bf:
	if ec == 0 {
		ce = bc
		goto t
	}
	y = bc
	O = bb
	z = cd
d:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(a6 == 2) != 0 {
		goto bg
	}
	ed = y
bh:
	ce = ed
t:
	g9 = m.G1
	if g9 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ef = 1
	hj = m.G1
	if hj == ef {
		aJ = q
		aK = a3
		aL = v
		aM = a4
		aN = ef
		goto c
	}
	P = ee
	goto aj
aY:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(a5)))
	gG = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ag = gF
	x = gI
	d1 = gG
	b8 = gH
	goto aZ
l:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ci
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ag
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ch
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 16
	ee = 0
	goto u
a0:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	a6 = gP
	goto a1
a2:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	a7 = base.B2i32(gR&4 == 0)
	goto a3
a4:
	if a7 != 0 {
		ak = x
		d6 = a7
		d7 = b8
		goto a9
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if gT&2 != 0 {
		goto bj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d2 = 0
	d3 = base.B2i32(a8 == d2)
	if d3 == d2 {
		goto bk
	}
	d4 = d3
bl:
	ca = d4
	ai = ah
	a9 = a8
	goto a5
bj:
	y = x
	O = ah
	z = ah
	goto d
bk:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+5)))
	b9 = gU & 2
	if b9 != 0 {
		y = b9
		O = ah
		z = a8
		goto d
	}
	d4 = b9
	goto bl
a6:
	m.StepsLeft = b - 1
	gW = Fn1882(m, ag, ai)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cf = ca
		cg = ai
		ch = a9
		ci = 0
		goto l
	}
	aj = gW
	goto a7
a8:
	if aj == 0 {
		y = aj
		O = ai
		z = a9
		goto d
	}
	ce = aj
	goto t
ba:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	if g0&2 != 0 {
		goto bm
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	d8 = 0
	d9 = base.B2i32(ba == d8)
	if d9 == d8 {
		goto bn
	}
	ea = d9
bo:
	cc = ea
	bb = al
	cd = ba
	goto bb
bm:
	y = ak
	O = al
	z = al
	goto d
bn:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+5)))
	cb = g1 & 2
	if cb != 0 {
		y = cb
		O = al
		z = ba
		goto d
	}
	ea = cb
	goto bo
bc:
	m.StepsLeft = b - 1
	g3 = Fn1882(m, ag, bb)
	a = m.M
	b = m.StepsLeft
	eb = 1
	g4 = m.G1
	if g4 == eb {
		cf = cc
		cg = bb
		ch = cd
		ci = eb
		goto l
	}
	bc = g3
	goto bd
be:
	ec = g5
	goto bf
bg:
	m.StepsLeft = b - 1
	g7 = Fn1882(m, ag, z)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		cf = y
		cg = O
		ch = z
		ci = 2
		goto l
	}
	ed = g7
	goto bh
bi:
	ee = ce
	goto u
ak:
	if P == 0 {
		ck = v
		goto m
	}
	hl = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if hl == 1164 {
		ck = v
		goto m
	}
	hm = base.B2i32(v == 0)
	if v == 0 {
		r = q
		s = P
		i = v
		e = hm
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(P)))
	be = hn
	am = v
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cj == eg {
		goto bq
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[23]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[23]))))
	ho = base.B2i32(eh != ei)
	if eh != ei {
		r = q
		s = be
		i = am
		e = ho
		goto b
	}
br:
	ej = 1
	be = be + ej
	am = am + ej
	goto bp
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if A == 0 {
		goto bs
	}
	hp = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cl = W
	bf = X
	cm = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hq == hp {
		goto bu
	}
bv:
	cn = cm + 1
	if A != cn {
		cl = cl + 2
		bf = bf + 4
		cm = cn
		goto bt
	}
	el = cn
bw:
	em = 1
	hu = A + em
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(hu)
	en = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(X+A<<2))) = en
	eo = W + A<<(uint(em)%32)
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(q)+32)))
	*(*uint16)(unsafe.Add(a, uint32(eo))) = uint16(ep)
	eq = ep
	er = eo
	es = en
	et = el
	goto al
bq:
	if cj != 0 {
		goto br
	}
	ck = am
	goto m
v:
	ht = base.B2i32(A != an)
	if A != an {
		r = q
		s = ht
		i = ek
		e = an
		goto b
	}
	el = an
	goto bw
bs:
	ek = ck
	an = 0
	goto v
bu:
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(q)+32)))
	if hr == hs {
		ek = bf
		an = cm
		goto v
	}
	goto bv
am:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hw = base.B2i32(ao&eu == 0)
	if ao&eu == 0 {
		p = ao
		j = hw
		k = i
		l = e
		goto a
	}
	ap = ao
	bg = ao & 256
	goto an
ao:
	if bg != 0 {
		aH = ap
		bK = bg
		bL = i
		aI = e
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = base.B2i32(ev == 0)
	if ev == 0 {
		aH = ap
		bK = hy
		bL = i
		aI = e
		goto k
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bh = base.B2i32(ap&1 == 0)
	f = hz
	o = hB
	goto ap
aq:
	if bh != 0 {
		eZ = bh
		goto av
	}
	Q = f & 255
	goto ar
as:
	B = 0
	hE = m.G1
	if hE == 2 {
		goto bx
	}
	ew = B
	ex = B
	cp = o
by:
	hM = m.G1
	if hM == 2 {
		goto bz
	}
	ey = B
bA:
	hT = m.G1
	if hT == 0 {
		goto bB
	}
	eE = d
	bk = ew
	S = B
	ct = ex
	eF = B
bC:
	h8 = m.G1
	if h8 == 0 {
		goto bD
	}
bE:
	h9 = m.G1
	eI = 0
	if base.B2i32(h9 == eI)|base.B2i32(ey == eI) != 0 {
		goto bF
	}
	bv = bk
bG:
	iV = m.G1
	if iV != 0 {
		goto bH
	}
	if bv == 0 {
		aw = 17929037
		goto i
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bv)))
	eX = iW
bI:
	aw = eX
i:
	iX = m.G1
	if iX == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i7 = m.G1
	if i7 == 1 {
		aJ = Q
		aK = f
		aL = o
		aM = e
		aN = 2
		goto c
	}
	ax = eY
	goto at
bx:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(co)))
	hK = *(*int32)(unsafe.Add(a, uint32(co)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ew = hK
	ex = hL
	cp = hJ
	goto by
bK:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cp
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = ct
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	eY = 0
	goto w
bz:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ey = hS
	goto bA
bB:
	ez = m.G0
	R = ez + -64
	m.G0 = R
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+5)))
	if hU&16 != 0 {
		goto bL
	}
	bj = bi
bM:
	h6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	m.StepsLeft = b - 1
	h7 = Fn2392(m, h6)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	eE = eD
	bk = bj
	S = h7
	ct = R
	eF = base.B2i32(eD == 0)
	goto bC
bL:
	hV = 54
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(hV)
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if eA == 176 {
		goto bN
	}
	cq = eA
bO:
	if cq != 177 {
		goto bP
	}
	eB = C
bQ:
	hY = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if hZ < 2 {
		cr = C
		cs = B
		goto x
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eC = h1 - 1
	h2 = *(*int32)(unsafe.Add(a, uint32(h0+eC<<4+8)))
	cr = h2
	cs = eC
x:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cr
	h3 = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4+cs<<4+8)))
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = h5
	bj = ez + -52
	goto bM
bN:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	cq = hW
	goto bO
bP:
	if cq != 139 {
		cr = C
		cs = B
		goto x
	}
	hX = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eB = hX
	goto bQ
bD:
	if eF == 0 {
		goto bR
	}
	if S == 0 {
		goto e
	}
	cu = S
bS:
	if cu < 66 {
		goto e
	}
	if cu != 66 {
		goto bT
	}
	if Q != 66 {
		aw = 0
		goto i
	}
e:
	goto bE
bR:
	m.StepsLeft = b - 1
	bl = Fn2392(m, eE)
	a = m.M
	b = m.StepsLeft
	if S < 65 {
		goto y
	}
	if bl < 65 {
		goto y
	}
	eG = 67
	if base.B2i32(uint32(bl) < uint32(eG))&base.B2i32(uint32(S) < uint32(eG)) != 0 {
		goto e
	}
	if 66 < base.I32_extend8_s(Q) {
		goto e
	}
	aw = 0
	goto i
y:
	if bl < 65 {
		goto bU
	}
	eH = bl
bV:
	cu = eH | 64
	goto bS
bU:
	eH = S
	goto bV
bT:
	if 66 < base.I32_extend8_s(Q) {
		goto e
	}
	aw = 0
	goto i
bF:
	cv = 0
	ia = m.G1
	if ia == 2 {
		goto bW
	}
	aq = cp
	D = bk
	eJ = cv
	cw = cv
bX:
	ik = m.G1
	if ik == 2 {
		goto bY
	}
	bn = cv
bZ:
	ir = m.G1
	if ir == 0 {
		goto b0
	}
	bo = eJ
b1:
	it = m.G1
	if it == 0 {
		goto b2
	}
	cy = D
	as = bo
	bq = cw
b3:
	iw = m.G1
	eN = 0
	if base.B2i32(iw == eN)|base.B2i32(bn == eN) != 0 {
		goto b4
	}
	at = cy
b5:
	iz = m.G1
	if iz == 0 {
		goto b6
	}
	au = at
	eO = as
	eP = bq
b7:
	iA = m.G1
	if iA == 0 {
		goto b8
	}
	cA = au
	bs = eO
	cB = eP
b9:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bn == 1) != 0 {
		goto ca
	}
	bt = cA
cb:
	iG = m.G1
	if bt != 0 {
		goto cc
	}
	eU = 1
cd:
	if eU == 0 {
		cC = bt
		goto z
	}
	E = bt
	T = bs
	F = cB
f:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bn == 2) != 0 {
		goto ce
	}
	eV = E
cf:
	cC = eV
z:
	iK = m.G1
	if iK == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iU = m.G1
	if iU == 1 {
		goto bK
	}
	bv = eW
	goto bG
bW:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 16
	ie = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(bm)))
	ih = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	aq = ig
	D = ij
	eJ = ih
	cw = ii
	goto bX
n:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = cG
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aq
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cF
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 16
	eW = 0
	goto A
bY:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bn = iq
	goto bZ
b0:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	bo = base.B2i32(is&4 == 0)
	goto b1
b2:
	if bo != 0 {
		au = D
		eO = bo
		eP = cw
		goto b7
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)+16))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+5)))
	if iu&2 != 0 {
		goto ch
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eK = 0
	eL = base.B2i32(bp == eK)
	if eL == eK {
		goto ci
	}
	eM = eL
cj:
	cy = eM
	as = ar
	bq = bp
	goto b3
ch:
	E = D
	T = ar
	F = ar
	goto f
ci:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+5)))
	cx = iv & 2
	if cx != 0 {
		E = cx
		T = ar
		F = bp
		goto f
	}
	eM = cx
	goto cj
b4:
	m.StepsLeft = b - 1
	ix = Fn1882(m, aq, as)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		cD = cy
		cE = as
		cF = bq
		cG = 0
		goto n
	}
	at = ix
	goto b5
b6:
	if at == 0 {
		E = at
		T = as
		F = bq
		goto f
	}
	cC = at
	goto z
b8:
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if iB&2 != 0 {
		goto ck
	}
	br = *(*int32)(unsafe.Add(a, uint32(au)+16))
	eQ = 0
	eR = base.B2i32(br == eQ)
	if eR == eQ {
		goto cl
	}
	eS = eR
cm:
	cA = eS
	bs = av
	cB = br
	goto b9
ck:
	E = au
	T = av
	F = av
	goto f
cl:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(br)+5)))
	cz = iC & 2
	if cz != 0 {
		E = cz
		T = av
		F = br
		goto f
	}
	eS = cz
	goto cm
ca:
	m.StepsLeft = b - 1
	iE = Fn1882(m, aq, bs)
	a = m.M
	b = m.StepsLeft
	eT = 1
	iF = m.G1
	if iF == eT {
		cD = cA
		cE = bs
		cF = cB
		cG = eT
		goto n
	}
	bt = iE
	goto cb
cc:
	eU = iG
	goto cd
ce:
	m.StepsLeft = b - 1
	iI = Fn1882(m, aq, F)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		cD = E
		cE = T
		cF = F
		cG = 2
		goto n
	}
	eV = iI
	goto cf
cg:
	eW = cC
	goto A
bH:
	eX = bv
	goto bI
bJ:
	m.G0 = ct - -64
	eY = aw
	goto w
au:
	if ax != 0 {
		bH = ax
		cX = e
		goto p
	}
	p = ax
	j = f
	k = o
	l = e
	goto a
aw:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	e0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	ay = Fn2392(m, e0)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if e1 != 0 {
		goto cn
	}
	if ay == 0 {
		goto g
	}
	cI = ay
co:
	if cI < 66 {
		goto g
	}
	if cI != 66 {
		goto cp
	}
	jc = base.B2i32(f != 66)
	if f != 66 {
		p = jc
		j = f
		k = o
		l = U
		goto a
	}
g:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	az = base.B2i32(jd != 177)
	G = U
	goto ax
cn:
	m.StepsLeft = b - 1
	bw = Fn2392(m, e1)
	a = m.M
	b = m.StepsLeft
	if ay < 65 {
		goto B
	}
	if bw < 65 {
		goto B
	}
	e2 = 67
	if base.B2i32(uint32(ay) < uint32(e2))&base.B2i32(uint32(bw) < uint32(e2)) != 0 {
		goto g
	}
	ja = base.B2i32(f <= 66)
	if f <= 66 {
		p = ja
		j = f
		k = o
		l = U
		goto a
	}
	goto g
B:
	if bw < 65 {
		goto cq
	}
	e3 = bw
cr:
	cI = e3 | 64
	goto co
cq:
	e3 = ay
	goto cr
cp:
	jb = base.B2i32(f <= 66)
	if f <= 66 {
		p = jb
		j = f
		k = o
		l = U
		goto a
	}
	goto g
ay:
	e4 = je
	goto az
aA:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(K == 3) != 0 {
		goto cs
	}
	cJ = az
ct:
	ji = m.G1
	if ji == 0 {
		bG = cJ
		goto aE
	}
	cK = cJ
	goto aB
cs:
	m.StepsLeft = b - 1
	jg = Fn1880(m, o, G)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		aJ = az
		aK = f
		aL = o
		aM = G
		aN = 3
		goto c
	}
	cJ = jg
	goto ct
aC:
	cL = 0
	jk = m.G1
	if jk == 2 {
		goto cu
	}
	aA = o
	H = G
	e5 = cL
	cM = cL
cv:
	jt = m.G1
	if jt == 2 {
		goto cw
	}
	by = cL
cx:
	jA = m.G1
	if jA == 0 {
		goto cy
	}
	bz = e5
cz:
	jC = m.G1
	if jC == 0 {
		goto cA
	}
	cO = H
	aC = bz
	bB = cM
cB:
	jF = m.G1
	e9 = 0
	if base.B2i32(jF == e9)|base.B2i32(by == e9) != 0 {
		goto cC
	}
	aD = cO
cD:
	jI = m.G1
	if jI == 0 {
		goto cE
	}
	aE = aD
	fa = aC
	fb = bB
cF:
	jJ = m.G1
	if jJ == 0 {
		goto cG
	}
	cQ = aE
	bD = fa
	cR = fb
cH:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(by == 1) != 0 {
		goto cI
	}
	bE = cQ
cJ:
	jP = m.G1
	if bE != 0 {
		goto cK
	}
	fg = 1
cL:
	if fg == 0 {
		cS = bE
		goto C
	}
	I = bE
	V = bD
	J = cR
h:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(by == 2) != 0 {
		goto cM
	}
	fh = I
cN:
	cS = fh
C:
	jT = m.G1
	if jT == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	j3 = m.G1
	if j3 == 1 {
		aJ = cK
		aK = f
		aL = o
		aM = G
		aN = 4
		goto c
	}
	fj = fi
	goto aD
cu:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 16
	jo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(bx)))
	jq = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	js = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aA = jp
	H = js
	e5 = jq
	cM = jr
	goto cv
o:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = cW
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aA
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cV
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 16
	fi = 0
	goto D
cw:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	by = jz
	goto cx
cy:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	bz = base.B2i32(jB&4 == 0)
	goto cz
cA:
	if bz != 0 {
		aE = H
		fa = bz
		fb = cM
		goto cF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+5)))
	if jD&2 != 0 {
		goto cP
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e6 = 0
	e7 = base.B2i32(bA == e6)
	if e7 == e6 {
		goto cQ
	}
	e8 = e7
cR:
	cO = e8
	aC = aB
	bB = bA
	goto cB
cP:
	I = H
	V = aB
	J = aB
	goto h
cQ:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+5)))
	cN = jE & 2
	if cN != 0 {
		I = cN
		V = aB
		J = bA
		goto h
	}
	e8 = cN
	goto cR
cC:
	m.StepsLeft = b - 1
	jG = Fn1882(m, aA, aC)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		cT = cO
		cU = aC
		cV = bB
		cW = 0
		goto o
	}
	aD = jG
	goto cD
cE:
	if aD == 0 {
		I = aD
		V = aC
		J = bB
		goto h
	}
	cS = aD
	goto C
cG:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	if jK&2 != 0 {
		goto cS
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	fc = 0
	fd = base.B2i32(bC == fc)
	if fd == fc {
		goto cT
	}
	fe = fd
cU:
	cQ = fe
	bD = aF
	cR = bC
	goto cH
cS:
	I = aE
	V = aF
	J = aF
	goto h
cT:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+5)))
	cP = jL & 2
	if cP != 0 {
		I = cP
		V = aF
		J = bC
		goto h
	}
	fe = cP
	goto cU
cI:
	m.StepsLeft = b - 1
	jN = Fn1882(m, aA, bD)
	a = m.M
	b = m.StepsLeft
	ff = 1
	jO = m.G1
	if jO == ff {
		cT = cQ
		cU = bD
		cV = cR
		cW = ff
		goto o
	}
	bE = jN
	goto cJ
cK:
	fg = jP
	goto cL
cM:
	m.StepsLeft = b - 1
	jR = Fn1882(m, aA, J)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		cT = I
		cU = V
		cV = J
		cW = 2
		goto o
	}
	fh = jR
	goto cN
cO:
	fi = cS
	goto D
aF:
	if bG != 0 {
		j5 = *(*int32)(unsafe.Add(a, uint32(bG)))
		fk = j5
		goto aG
	}
	bH = 17929037
	cX = G
	goto p
aH:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = bH
	aG = j7
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bJ == cY {
		goto cW
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[23]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[23]))))
	j9 = base.B2i32(cZ != fl)
	if cZ != fl {
		p = bI
		j = j9
		k = aG
		l = cZ
		goto a
	}
cX:
	fm = 1
	bI = bI + fm
	aG = aG + fm
	goto cV
cW:
	if bJ != 0 {
		goto cX
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	aH = j8
	bK = bJ
	bL = aG
	aI = cY
	goto k
aI:
	if aH&130 == 0 {
		goto j
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(kb)+16))
	if bM == 0 {
		goto j
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if kc != 168 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(X)))
	kd = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	if fn != kd {
		goto j
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+32)))
	ke = base.B2i32(c0 == fo)
	if c0 == fo {
		p = ke
		j = c0
		k = fn
		l = aI
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS + 1
	m.StepsLeft = b
	return d
aJ:
	fp = d + 48
	c1 = aS + 1
	fq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fr = base.B2i32(c1 < fq)
	if c1 < fq {
		dM = fr
		Y = j
		Z = k
		d = fp
		aa = l
		aS = c1
		goto S
	}
	fs = fr
	ft = fp
	goto aK
aM:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fw != 0 {
		dG = fu
		bR = c2
		bS = c3
		bT = fv
		bU = c4
		t = fw
		aO = 0
		goto N
	}
	goto aN
aO:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	fy = base.B2i32(uint32(fx) < uint32(ki))
	if fy != 0 {
		fz = fx + 1
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(fz)
		kj = *(*int32)(unsafe.Add(a, uint32(c)))
		dn = c
		do = fy
		dp = c2
		dq = c3
		bN = fz
		dr = c4
		ds = kj
		dt = 0
		bO = W
		bP = X
		du = K
		dv = aP
		dw = bV
		dx = aQ
		goto K
	}
	m.StepsLeft = b
	return 0
}
func Fn2530(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, fw, fx, fy, fz, fA, c, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, aA, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, fY, fZ, f0, f1, f2, f3, f4, dI, f5, f6, z int32
	var f7, cI, f8, f9, ga, dJ, gb, dK, gc, aV, aW, t, aX, cJ, cK, cL int32
	var dL, gd, dM, ge, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, A, d0, cM, n, d1, X, Y, U, Z, B, aB, aa, ab, ac, ad int32
	var P, ae, af, ag, ah, ai, aj, ak, al, gf, gg, cN, gh, cO, d2, d3 int32
	var gi, d4, gj, d5, gk, aY, aZ, a0, gl, d6, d7, d8, d9, ea, C, eb int32
	var D, d, aC, Q, E, F, am, G, h, g, o, R, H, p, I, q int32
	var r, J, u, K, v, L, gm, gn, cP, gp, gq, ec, gr, ed, gs, gt int32
	var ee, gu, gv, gw, a1, gx, aD, gy, ef, gz, gA, cQ, gB, eg, cR, gC int32
	var a2, gD, gE, eh, gF, ei, cS, aE, gG, a3, gH, gI, gJ, ej, cT, aF int32
	var gK, aG, cU, a4, ek, aH, el, em, cV, cW, w, cX, x, cY, y, gL int32
	var gM, S, j, k, cZ, gN, c0, gO, an, N, aI, ao, aJ, c1, c2, en int32
	var gP, c3, eo, ep, eq, er, O, c4, c5, gQ, gR, a5, c6, es, c7, gS int32
	var c8, et, c9, da, db, gT, dc, eu, ev, ew, gU, a6, ex, ey, ez, a7 int32
	var a8, eA, eB, eC, gV, dd, eD, de, a9, eE, eF, gW, eG, eH, eI, eJ int32
	var aK, eK, eL, aL, T, aM, eM, df, gX, eN, eO, dg, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, ba, dh, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ap, gY, bw, fe int32
	var ff, fg, aN, di, aO, bx, aq, aP, by, i, ar, aQ, bz, bA, bB, bC int32
	var bD, bE, as, bF, bG, bH, bI, aR, bJ, bK, gZ, fh, g0, fi, fj, g1 int32
	var dj, fk, fl, aS, at, au, dk, fm, g2, g3, g4, fn, aT, g5, g6, g7 int32
	var aU, g8, fo, fp, bL, bM, bN, bO, g9, fq, bP, bQ, av, V, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aw, b5, b6, b7 int32
	var b8, ha, dl, hb, b9, ca, hc, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, hd int32
	var he, hf, hg, hh, hi, e, hj, hk, hl int32
	var hm, hn, fr, fs, W, ax, ay, ho, hp, hq, hr, hs, l, s, ht, hu int64
	var az, hv, cz, ft, fu, cA, cB, cC, cD, fv, hw, cE, cF, cG, cH int64
	_, _ = gS, gT
	f = 0
	fw = m.G1
	if fw == 2 {
		goto l
	}
	aA = l0
	fr = l1
	fs = l2
	dm = f
	dn = f
	do = f
	dp = f
	dq = f
	dr = f
	ds = f
	dt = f
	du = f
	dv = f
	dw = f
	dx = f
	dy = f
	dz = f
	dA = f
	dB = f
	dC = f
	dD = f
	dE = f
	dF = f
	dG = f
	dH = f
m:
	fY = m.G1
	if fY == 2 {
		goto n
	}
	dI = f
o:
	f5 = m.G1
	if f5 == 0 {
		goto p
	}
	aV = dm
	aW = dn
	t = do
	aX = dp
	cJ = dq
	cK = ds
	cL = du
	dL = dx
q:
	gd = m.G1
	if gd == 0 {
		goto r
	}
	dO = aV
	dP = cJ
	dQ = dt
	dR = dw
	dS = dz
	dT = dA
	dU = dB
	dV = dC
	dW = dD
	dX = dE
	dY = dF
	dZ = dG
s:
	A = aA
	ax = fr
	ay = fs
	d0 = dO
	cM = aW
	n = t
	d1 = aX
	X = dP
	Y = dr
	U = cK
	Z = dQ
	B = cL
	aB = dv
	aa = dR
	ab = dL
	ac = dy
	ad = dI
	P = dS
	ae = dT
	af = dU
	ag = dV
	ah = dW
	ai = dX
	aj = dY
	ak = dZ
	al = dH
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto u
	}
	cN = d0
v:
	gh = m.G1
	if gh == 0 {
		goto w
	}
	aY = cN
	aZ = cM
	a0 = aB
x:
	gl = m.G1
	if gl == 0 {
		goto y
	}
	d7 = aY
	d8 = d1
	d9 = ac
	ea = al
z:
	C = A
	l = ax
	s = ay
	eb = d7
	D = aZ
	d = n
	aC = d8
	Q = X
	E = Y
	F = U
	am = Z
	G = B
	h = a0
	g = aa
	o = ab
	R = d9
	H = ad
	p = P
	I = ae
	q = af
	r = ag
	J = ah
	u = ai
	K = aj
	v = ak
	L = ea
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto B
	}
	cP = eb
C:
	gp = m.G1
	if gp == 0 {
		goto D
	}
	a1 = cP
E:
	gx = m.G1
	if gx == 0 {
		goto F
	}
	aD = a1
G:
	gy = m.G1
	ef = 0
	if base.B2i32(gy == ef)|base.B2i32(H == ef) != 0 {
		goto H
	}
	cQ = aC
I:
	gB = m.G1
	if gB == 0 {
		cS = aD
		aE = cQ
		goto J
	}
	eg = aD
	cR = cQ
K:
	gC = m.G1
	if gC != 0 {
		goto L
	}
	a2 = d + 168
M:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(H == 1) != 0 {
		goto N
	}
	ei = cR
O:
	cS = a2
	aE = ei
J:
	gG = m.G1
	if gG == 0 {
		goto P
	}
	a3 = cS
Q:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(H == 2) != 0 {
		goto R
	}
	ej = aE
S:
	cT = a3
	aF = ej
T:
	gK = m.G1
	if gK == 0 {
		goto U
	}
	eQ = C
	ft = l
	fu = s
	eR = cT
	eS = D
	eT = d
	eU = aF
	eV = Q
	eW = E
	eX = F
	eY = am
	eZ = G
	e0 = h
	e1 = g
	e2 = o
	e3 = R
	e4 = H
	e5 = p
	e6 = I
	e7 = q
	e8 = r
	e9 = J
	fa = u
	fb = K
	fc = v
	fd = L
V:
	ba = eQ
	cA = ft
	cB = fu
	dh = eR
	bb = eS
	bc = eT
	bd = eU
	be = eV
	bf = eW
	bg = eX
	bh = eY
	bi = eZ
	bj = e0
	bk = e1
	bl = e2
	bm = e3
	bn = e4
	bo = e5
	bp = e6
	bq = e7
	br = e8
	bs = e9
	bt = fa
	bu = fb
	bv = fc
	ap = fd
h:
	gY = m.G1
	if gY == 0 {
		goto W
	}
	ff = dh
	fg = bj
X:
	aN = ba
	cC = cA
	cD = cB
	di = ff
	aO = bb
	bx = bc
	aq = bd
	aP = be
	by = bf
	i = bg
	ar = bh
	aQ = bi
	bz = fg
	bA = bk
	bB = bl
	bC = bm
	bD = bn
	bE = bo
	as = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	aR = bu
	bJ = bv
	bK = ap
i:
	gZ = m.G1
	if gZ == 0 {
		goto Y
	}
	fj = di
Z:
	g1 = m.G1
	if g1 == 0 {
		goto aa
	}
	fk = fj
	fl = aO
	aS = by
ab:
	at = fk
	au = fl
	dk = aq
	fm = aP
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if g2 == 0 {
		goto ad
	}
	aT = fm
ae:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bD == 3) != 0 {
		goto af
	}
	aU = dk
ag:
	g8 = m.G1
	if g8 == 0 {
		goto ah
	}
	fp = au
ai:
	bL = fp
	bM = aU
	bN = aT
	bO = aS
e:
	g9 = m.G1
	if g9 != 0 {
		goto aj
	}
	fq = ar
ak:
	bP = aN
	cE = cC
	cF = cD
	bQ = bL
	av = bx
	V = bM
	bR = fq
	bS = bO
	bT = i
	bU = ar
	bV = aQ
	bW = bz
	bX = bA
	bY = bB
	bZ = bC
	b0 = bD
	b1 = bE
	b2 = as
	b3 = bF
	b4 = bG
	aw = bH
	b5 = bI
	b6 = aR
	b7 = bJ
	b8 = bK
f:
	ha = m.G1
	if ha == 0 {
		goto al
	}
am:
	b9 = av
	ca = V
g:
	hc = m.G1
	if hc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 108
	fA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	hm = *(*int64)(unsafe.Add(a, uint32(c)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hn = *(*int64)(unsafe.Add(a, uint32(c)+4))
	aA = fB
	fr = hn
	fs = hm
	dm = fC
	dn = fD
	do = fE
	dp = fG
	dq = fF
	dr = fH
	ds = fI
	dt = fJ
	du = fK
	dv = fL
	dw = fM
	dx = fN
	dy = fO
	dz = fP
	dA = fQ
	dB = fR
	dC = fS
	dD = fT
	dE = fU
	dF = fV
	dG = fW
	dH = fX
	goto m
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cy
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = cG
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cn
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cq
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cr
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cs
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cw
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = cx
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 108
	m.StepsLeft = b
	return 0
n:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	dI = f4
	goto o
p:
	f6 = m.G0
	z = f6 - 608
	m.G0 = z
	f7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(cI)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(z)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+120)) = W
	ga = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+16)))
	dK = ga + gb*48
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+20)))
	aV = f9
	aW = dK
	t = z
	aX = 0
	cJ = gc & 16
	cK = dJ
	cL = f8
	dL = cI
	goto q
r:
	if cJ != 0 {
		b9 = t
		ca = aX
		goto g
	}
	if aV <= 0 {
		b9 = t
		ca = aX
		goto g
	}
	dM = 8
	ge = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	dN = 0
	dO = t + 56
	dP = dN
	dQ = dN
	dR = t + 120
	dS = ge
	dT = cK + 24
	dU = t + dM
	dV = t + 64
	dW = cL + aV*48
	dX = aW + dM
	dY = t + 130
	dZ = t + 128
	goto s
u:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+13)))
	cN = gg & 2
	goto v
w:
	if cN == 0 {
		goto ao
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(cO)+416))
	hp = *(*int64)(unsafe.Add(a, uint32(U)+8))
	d2 = base.B2i32(ho&hp != 0)
	if d2 == 0 {
		goto ap
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+4)))
	if gi&1 == 0 {
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+36))
	gj = base.B2i32(P == d4)
	if P == d4 {
		goto j
	}
	bP = A
	cE = ax
	cF = ay
	bQ = gj
	av = n
	V = 0
	bR = X
	bS = Y
	bT = U
	bU = Z
	bV = B
	bW = aB
	bX = aa
	bY = ab
	bZ = ac
	b0 = ad
	b1 = P
	b2 = ae
	b3 = af
	b4 = ag
	aw = ah
	b5 = ai
	b6 = aj
	b7 = ak
	b8 = al
	goto f
ao:
	bP = A
	cE = ax
	cF = ay
	bQ = cM
	av = n
	V = 0
	bR = X
	bS = Y
	bT = U
	bU = Z
	bV = B
	bW = aB
	bX = aa
	bY = ab
	bZ = ac
	b0 = ad
	b1 = P
	b2 = ae
	b3 = af
	b4 = ag
	aw = ah
	b5 = ai
	b6 = aj
	b7 = ak
	b8 = al
	goto f
ap:
	bP = A
	cE = ax
	cF = ay
	bQ = d2
	av = n
	V = 0
	bR = X
	bS = Y
	bT = U
	bU = Z
	bV = B
	bW = aB
	bX = aa
	bY = ab
	bZ = ac
	b0 = ad
	b1 = P
	b2 = ae
	b3 = af
	b4 = ag
	aw = ah
	b5 = ai
	b6 = aj
	b7 = ak
	b8 = al
	goto f
j:
	d5 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	hq = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+176)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n)+168)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+184)) = hs
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = n + 56
	aY = base.B2i32(0 < d5)
	aZ = d5
	a0 = gk
	goto x
y:
	if aY != 0 {
		d6 = aZ * 48
		d7 = d6
		d8 = 0
		d9 = 1
		ea = a0 + d6
		goto z
	}
	aN = A
	cC = ax
	cD = ay
	di = aY
	aO = aZ
	bx = n
	aq = 0
	aP = X
	by = Y
	i = U
	ar = Z
	aQ = B
	bz = a0
	bA = aa
	bB = ab
	bC = ac
	bD = ad
	bE = P
	as = ae
	bF = af
	bG = ag
	bH = ah
	bI = ai
	aR = aj
	bJ = ak
	bK = al
	goto i
B:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	cP = base.B2i32(gn&4 == 0)
	goto C
D:
	if cP == 0 {
		goto aq
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gr = base.B2i32(p != ec)
	if p != ec {
		ba = C
		cA = l
		cB = s
		dh = gr
		bb = D
		bc = d
		bd = aC
		be = Q
		bf = E
		bg = F
		bh = am
		bi = G
		bj = h
		bk = g
		bl = o
		bm = R
		bn = H
		bo = p
		bp = I
		bq = q
		br = r
		bs = J
		bt = u
		bu = K
		bv = v
		ap = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = h
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = ed
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = ed
	gs = 44
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(gs)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = o
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = gt
	ee = d + 192
ar:
	gu = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(gu)
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = ee
	gv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+43)))
	a1 = base.B2i32(gw != 1)
	goto E
aq:
	gq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ee = gq
	goto ar
F:
	if a1 != 0 {
		eg = a1
		cR = aC
		goto K
	}
	aD = d + 168
	goto G
H:
	m.StepsLeft = b - 1
	gz = Fn2528(m, aD, l, s)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		cb = C
		cG = l
		cH = s
		cc = aD
		cd = D
		ce = d
		cf = aC
		cg = Q
		ch = E
		ci = F
		cj = am
		ck = G
		cl = h
		cm = g
		cn = o
		co = R
		cp = p
		cq = I
		cr = q
		cs = r
		ct = J
		cu = u
		cv = K
		cw = v
		cx = L
		cy = 0
		goto c
	}
	cQ = gz
	goto I
L:
	a2 = eg
	goto M
N:
	m.StepsLeft = b - 1
	gE = Fn2529(m, a2, l)
	a = m.M
	b = m.StepsLeft
	eh = 1
	gF = m.G1
	if gF == eh {
		cb = C
		cG = l
		cH = s
		cc = a2
		cd = D
		ce = d
		cf = cR
		cg = Q
		ch = E
		ci = F
		cj = am
		ck = G
		cl = h
		cm = g
		cn = o
		co = R
		cp = p
		cq = I
		cr = q
		cs = r
		ct = J
		cu = u
		cv = K
		cw = v
		cx = L
		cy = eh
		goto c
	}
	ei = gE
	goto O
P:
	if aE != 0 {
		cT = cS
		aF = aE
		goto T
	}
	a3 = d + 168
	goto Q
R:
	m.StepsLeft = b - 1
	gI = Fn2530(m, a3, l, s)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		cb = C
		cG = l
		cH = s
		cc = a3
		cd = D
		ce = d
		cf = aE
		cg = Q
		ch = E
		ci = F
		cj = am
		ck = G
		cl = h
		cm = g
		cn = o
		co = R
		cp = p
		cq = I
		cr = q
		cs = r
		ct = J
		cu = u
		cv = K
		cw = v
		cx = L
		cy = 2
		goto c
	}
	ej = gI
	goto S
U:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if aG == 0 {
		goto as
	}
	if R != 0 {
		goto at
	}
	a4 = Q & 65535
	ek = a4 << 4
	if ek != 0 {
		goto au
	}
av:
	aH = 0
	el = base.B2i32(a4 == aH)
	if el == aH {
		goto aw
	}
	eN = el
	eO = D
	dg = aH
	eP = E
ax:
	eQ = C
	ft = l
	fu = s
	eR = eN
	eS = eO
	eT = d
	eU = aF
	eV = dg
	eW = eP
	eX = F
	eY = dg
	eZ = G
	e0 = h
	e1 = g
	e2 = o
	e3 = aH
	e4 = H
	e5 = p
	e6 = I
	e7 = q
	e8 = r
	e9 = J
	fa = u
	fb = K
	fc = v
	fd = L
	goto V
as:
	aN = C
	cC = l
	cD = s
	di = cT
	aO = D
	bx = d
	aq = aF
	aP = Q
	by = E
	i = F
	ar = 0
	aQ = G
	bz = h
	bA = g
	bB = o
	bC = R
	bD = H
	bE = p
	as = I
	bF = q
	bG = r
	bH = J
	bI = u
	aR = K
	bJ = v
	bK = L
	goto i
at:
	cU = aG << 4
	if cU != 0 {
		goto ay
	}
az:
	ba = C
	cA = l
	cB = s
	dh = cU
	bb = D
	bc = d
	bd = aF
	be = aG
	bf = E
	bg = F
	bh = aG
	bi = G
	bj = h
	bk = g
	bl = o
	bm = 0
	bn = H
	bo = p
	bp = I
	bq = q
	br = r
	bs = J
	bt = u
	bu = K
	bv = v
	ap = L
	goto h
ay:
	base.MemoryCopy(m, g, r, cU)
	goto az
au:
	base.MemoryCopy(m, q, g, ek)
	goto av
aw:
	em = aH
	cV = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = q + cV<<4
	w = em
	cX = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*int16)(unsafe.Add(a, uint32(cW)+8)))
	cY = r + cX<<4
	y = int32(*(*int16)(unsafe.Add(a, uint32(cY)+8)))
	if y <= x {
		goto aC
	}
	if x+49 < y {
		S = y
		goto a
	}
	if x+31 < y {
		S = y + 1
		goto a
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(y-x)+uint32(_consts[35]))))
	S = y + gM
a:
	ht = *(*int64)(unsafe.Add(a, uint32(cY)))
	j = int32(*(*int16)(unsafe.Add(a, uint32(cW)+10)))
	k = int32(*(*int16)(unsafe.Add(a, uint32(cY)+10)))
	if k <= j {
		goto aD
	}
	c0 = base.B2i32(j+49 < k)
	if j+49 < k {
		an = c0
		N = k
		goto b
	}
	if j+31 < k {
		an = c0
		N = k + 1
		goto b
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k-j)+uint32(_consts[35]))))
	an = c0
	N = k + gO
b:
	hu = *(*int64)(unsafe.Add(a, uint32(cW)))
	az = ht | hu
	aI = w & 65535
	if aI == 0 {
		eJ = an
		goto k
	}
	ao = v
	aJ = w
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = ao - 8
	c2 = base.I32_extend16_s(S)
	en = int32(*(*int16)(unsafe.Add(a, uint32(ao))))
	if c2 <= en {
		goto aF
	}
aG:
	if en <= c2 {
		goto aH
	}
aI:
	c3 = aJ - 1
	if c3&65535 != 0 {
		ao = ao + 16
		aJ = c3
		goto aE
	}
	if uint32(aI) < 3 {
		eJ = c3
		goto k
	}
	eo = 1
	ep = aI - eo
	eq = 3
	er = ep & eq
	if uint32(eq) <= uint32((w-2)&65535) {
		goto aJ
	}
	ey = g
	ez = eo
aK:
	a7 = g + ez<<4
	a8 = ey
	eA = er
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*int16)(unsafe.Add(a, uint32(a7+8))))
	eC = int32(*(*int16)(unsafe.Add(a, uint32(a8)+8)))
	gV = base.B2i32(eC < eB)
	if eC < eB {
		goto aM
	}
	dd = a8
aN:
	eD = eA - 1
	if eD != 0 {
		a7 = a7 + 16
		a8 = dd
		eA = eD
		goto aL
	}
	de = dd
	a9 = a8
	eE = gV
aO:
	if eE != 0 {
		goto aP
	}
	eF = a9 + 8
aQ:
	gW = int32(*(*int16)(unsafe.Add(a, uint32(eF))))
	if gW <= c2 {
		aL = de
		T = w
		aM = a9
		goto d
	}
	aK = de
	eK = w
	eL = a9
aR:
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(aK))) = az
	*(*uint16)(unsafe.Add(a, uint32(aK)+10)) = uint16(N)
	aL = aK
	T = eK
	aM = eL
d:
	eM = cX + 1
	if eM != aG {
		w = T
		cX = eM
		goto aB
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+112)) = uint16(T)
	df = cV + 1
	gX = base.B2i32(a4 != df)
	if a4 != df {
		em = T
		cV = df
		goto aA
	}
	eN = gX
	eO = aL
	dg = T
	eP = aM
	goto ax
aC:
	if y+49 < x {
		S = x
		goto a
	}
	if y+31 < x {
		S = x + 1
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(x-y)+uint32(_consts[35]))))
	S = gL + x
	goto a
aD:
	cZ = base.B2i32(k+49 < j)
	if k+49 < j {
		an = cZ
		N = j
		goto b
	}
	if k+31 < j {
		an = cZ
		N = j + 1
		goto b
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(j-k)+uint32(_consts[35]))))
	an = cZ
	N = gN + j
	goto b
k:
	aK = g + aI<<4
	eK = w + 1
	eL = eJ
	goto aR
aS:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(c1))) = az
	eG = ao + 2
	eH = int32(*(*int16)(unsafe.Add(a, uint32(eG))))
	eI = base.B2i32(eH <= base.I32_extend16_s(N))
	if eH <= base.I32_extend16_s(N) {
		aL = eI
		T = w
		aM = aJ
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(eG))) = uint16(N)
	aL = eI
	T = w
	aM = aJ
	goto d
aF:
	hv = *(*int64)(unsafe.Add(a, uint32(c1)))
	if az == az&hv {
		goto aS
	}
	goto aG
aH:
	cz = *(*int64)(unsafe.Add(a, uint32(c1)))
	gP = base.B2i32(cz&az == cz)
	if cz&az == cz {
		aL = gP
		T = w
		aM = aJ
		goto d
	}
	goto aI
aJ:
	O = d + 112
	c4 = g
	c5 = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(O+32))))
	gR = int32(*(*int16)(unsafe.Add(a, uint32(c4)+8)))
	if gR < gQ {
		goto aU
	}
	a5 = c4
aV:
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(a5)+8)))
	es = O + 48
	c7 = int32(*(*int16)(unsafe.Add(a, uint32(es))))
	gS = base.B2i32(c6 < c7)
	if c6 < c7 {
		goto aW
	}
	c8 = a5
aX:
	if c6 < c7 {
		goto aY
	}
	et = a5 + 8
aZ:
	c9 = int32(*(*int16)(unsafe.Add(a, uint32(et))))
	da = O - -64
	db = int32(*(*int16)(unsafe.Add(a, uint32(da))))
	gT = base.B2i32(c9 < db)
	if c9 < db {
		goto a0
	}
	dc = c8
a1:
	eu = int32(*(*int16)(unsafe.Add(a, uint32(O+80))))
	if c9 < db {
		goto a2
	}
	ev = c8 + 8
a3:
	ew = int32(*(*int16)(unsafe.Add(a, uint32(ev))))
	gU = base.B2i32(ew < eu)
	if ew < eu {
		goto a4
	}
	a6 = dc
a5:
	ex = c5 + 4
	if ep&-4 != ex {
		O = da
		c4 = a6
		c5 = ex
		goto aT
	}
	if er == 0 {
		de = a6
		a9 = dc
		eE = gU
		goto aO
	}
	ey = a6
	ez = c5 + 5
	goto aK
aU:
	a5 = O + 24
	goto aV
aW:
	c8 = O + 40
	goto aX
aY:
	et = es
	goto aZ
a0:
	dc = O + 56
	goto a1
a2:
	ev = da
	goto a3
a4:
	a6 = O + 72
	goto a5
aM:
	dd = a7
	goto aN
aP:
	eF = d + 112 + aI<<4
	goto aQ
W:
	bw = bj + 48
	fe = base.B2i32(uint32(bw) < uint32(ap))
	if uint32(bw) < uint32(ap) {
		C = ba
		l = cA
		s = cB
		eb = fe
		D = bb
		d = bc
		aC = bd
		Q = be
		E = bf
		F = bg
		am = bh
		G = bi
		h = bw
		g = bk
		o = bl
		R = bm
		H = bn
		p = bo
		I = bp
		q = bq
		r = br
		J = bs
		u = bt
		K = bu
		v = bv
		L = ap
		goto A
	}
	ff = fe
	fg = bw
	goto X
Y:
	fh = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(fh))) = aQ
	g0 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+44)) = uint16(g0)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 8192
	fi = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(fi)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(fi)
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = fv
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = fv
	fj = fh
	goto Z
aa:
	if aq != 0 {
		bL = aO
		bM = aq
		bN = aP
		bO = by
		goto e
	}
	dj = ar & 65535
	if dj == 0 {
		bL = aO
		bM = aq
		bN = aP
		bO = dj
		goto e
	}
	fk = aR
	fl = 1
	aS = dj
	goto ab
ad:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(g3)
	hw = *(*int64)(unsafe.Add(a, uint32(at-10)))
	*(*int64)(unsafe.Add(a, uint32(i))) = hw
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(at-2))))
	fn = g4 + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(fn)
	aT = fn
	goto ae
af:
	m.StepsLeft = b - 1
	g6 = Fn2575(m, aN, i)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		cb = aN
		cG = cC
		cH = cD
		cc = at
		cd = au
		ce = bx
		cf = dk
		cg = aT
		ch = aS
		ci = i
		cj = ar
		ck = aQ
		cl = bz
		cm = bA
		cn = bB
		co = bC
		cp = bE
		cq = as
		cr = bF
		cs = bG
		ct = bH
		cu = bI
		cv = aR
		cw = bJ
		cx = bK
		cy = 3
		goto c
	}
	aU = g6
	goto ag
ah:
	if aU != 0 {
		bL = au
		bM = aU
		bN = aT
		bO = aS
		goto e
	}
	fo = au + 1
	if uint32(au) < uint32(aS) {
		at = at + 16
		au = fo
		dk = aU
		fm = aT
		goto ac
	}
	fp = fo
	goto ai
aj:
	fq = bN
	goto ak
al:
	if V != 0 {
		b9 = av
		ca = V
		goto g
	}
	dl = bV + 48
	hb = base.B2i32(uint32(dl) < uint32(aw))
	if uint32(dl) < uint32(aw) {
		A = bP
		ax = cE
		ay = cF
		d0 = hb
		cM = bQ
		n = av
		d1 = V
		X = bR
		Y = bS
		U = bT
		Z = bU
		B = dl
		aB = bW
		aa = bX
		ab = bY
		ac = bZ
		ad = b0
		P = b1
		ae = b2
		af = b3
		ag = b4
		ah = aw
		ai = b5
		aj = b6
		ak = b7
		al = b8
		goto t
	}
	goto am
an:
	m.G0 = b9 + 608
	m.StepsLeft = b
	return ca
}
func Fn2537(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, c3, c4, c5, c6, c7, u, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, W, aQ, aR, aS, aT, bf, aU, bg, bh, aV, di, dj, dk, dl, dm int32
	var dn, do, i, dp, dq, bi, dr, X, D, Y, ds, bj, dt, bk, bl, aW int32
	var du, bm, dv, dw, bn, bo, b, dx, aX, dy, bp, d, bq, Z, aa, E int32
	var j, dz, dA, az, dB, dC, br, dD, bs, dE, bt, dF, dG, aA, ab, ac int32
	var dH, bu, dI, bv, dJ, bw, dK, aY, dL, aB, dM, bx, ad, by, bz, bA int32
	var bB, bC, dN, bD, dO, dP, aC, ae, af, dQ, bE, dR, bF, dS, dT, aZ int32
	var dU, aD, dV, bG, ag, bH, bI, bJ, bK, dW, dX, bL, dY, dZ, ah, I int32
	var ai, aj, d0, bM, d1, d2, d3, a0, d4, a1, d5, bN, J, bO, bP, bQ int32
	var bR, bS, a2, d6, a3, d7, bT, bU, d8, a4, bV, aE, ak, al, K, d9 int32
	var bW, ea, bX, eb, bY, bZ, a5, ec, ed, ee, L, N, aF, ef, b0, eg int32
	var O, am, eh, b1, ei, ej, ek, a6, el, a7, em, b2, P, b3, b4, b5 int32
	var b6, b7, an, en, b8, eo, ep, f, g, aG, eq, b9, er, es, et, ca int32
	var eu, cb, ev, F, ew, cc, ex, ey, ez, eA, eB, aH, eC, eD, aI, eE int32
	var eF, eG, a8, eH, eI, cd, eJ, eK, ce, cf, cg, ch, aJ, eL, eM, ao int32
	var eN, eO, eP, ci, cj, eQ, eR, eS, ck, cl, cm, eT, cn, co, Q, R int32
	var eU, eV, cp, eW, eX, ap, S, aq, ar, eY, cq, eZ, e0, e1, a9, e2 int32
	var ba, e3, cr, T, cs, ct, cu, cv, cw, as, e4, cx, e5, e6, aK, G int32
	var at, e7, cy, e8, cz, e9, fa, bb, fb, aL, fc, cA, au, cB, av, aw int32
	var cC, cD, fd, cE, fe, ff, U, t, ax, fg, cF, fh, fi, fj, bc, fk int32
	var bd, fl, cG, V, cH, cI, cJ, cK, v, fm, cL, fn, fo, h, e, aM int32
	var fp, cM, fq, fr, fs, cN, ft, cO, fu, H, fv, cP, fw, fx, fy, fz int32
	var fA, aN, fB, fC, aO, fD, fE, fF, be, fG, fH, cQ, fI, fJ, cR, cS int32
	var cT, cU, aP, fK, fL, ay, fM, fN, fO, cV, cW, fP, fQ, fR, cX, cY int32
	var cZ, fS, c0, c1, w, x, y, z, A, fT, c2, k, l, n, o, p int32
	var q, r, s, fU, fV, fW, fX, fY, fZ, B, f0, f1, f2 int32
	_, _, _, _ = eI, eJ, fH, fI
	C = 0
	c3 = m.G1
	if c3 == 2 {
		goto f
	}
	W = l0
	aQ = l1
	aR = C
	aS = C
	aT = C
	bf = C
	aU = C
	bg = C
	bh = C
	aV = C
g:
	di = m.G1
	if di == 2 {
		goto h
	}
	i = C
i:
	dp = m.G1
	if dp == 0 {
		goto j
	}
	X = bf
	D = bg
	Y = bh
k:
	ds = m.G1
	if ds == 0 {
		goto l
	}
	aW = W
m:
	du = m.G1
	bm = 0
	if base.B2i32(du == bm)|base.B2i32(i == bm) != 0 {
		goto n
	}
	bn = X
o:
	bo = aW
	b = bn
p:
	dx = m.G1
	if dx != 0 {
		goto q
	}
	aX = base.B2i32(Y == 0)
r:
	dy = m.G1
	if dy == 0 {
		goto s
	}
	bp = aX
t:
	d = bp
	bq = aR
	Z = aS
	aa = aT
	E = aU
	j = aV
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = m.G1
	if dz == 0 {
		goto v
	}
	az = bq
w:
	dB = m.G1
	if dB == 0 {
		goto x
	}
	aA = az
	ab = Z
	ac = aa
y:
	dH = m.G1
	if ac != 0 {
		goto z
	}
	bu = 1
A:
	if bu != 0 {
		goto B
	}
	aB = aA
C:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	bz = aB
	bA = ac
E:
	bB = bz
	bC = bA
F:
	dN = m.G1
	if dN == 0 {
		goto G
	}
	aC = bB
	ae = ab
	af = bC
H:
	dQ = m.G1
	if af != 0 {
		goto I
	}
	bE = 1
J:
	if bE != 0 {
		goto K
	}
	aD = aC
L:
	dV = m.G1
	if dV == 0 {
		goto M
	}
	bH = aD
	bI = af
N:
	bJ = bH
	bK = bI
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	ah = bJ
	I = ae
	ai = bK
	aj = E
Q:
	d0 = m.G1
	if aj != 0 {
		goto R
	}
	bM = 1
S:
	if bM != 0 {
		goto T
	}
	a1 = ah
U:
	d5 = m.G1
	if d5 == 0 {
		goto V
	}
	bP = I
	bQ = aj
W:
	bR = a1
	bS = bP
	a2 = bQ
X:
	d6 = m.G1
	if d6 == 0 {
		goto Y
	}
	aE = bR
	ak = bS
	al = ai
	K = a2
d:
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	L = aE
	N = ak
	aF = al
aa:
	ef = m.G1
	if ef == 0 {
		goto ab
	}
	O = aF
	am = K
ac:
	eh = m.G1
	if am != 0 {
		goto ad
	}
	b1 = 1
ae:
	if b1 != 0 {
		goto af
	}
	a7 = L
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	b4 = O
	b5 = am
ai:
	b6 = a7
	b7 = b4
	an = b5
aj:
	en = m.G1
	if en == 0 {
		goto ak
	}
	f = b6
	g = N
	aG = b7
al:
	eq = m.G1
	if eq == 0 {
		goto am
	}
	F = aG
an:
	ew = m.G1
	if F != 0 {
		goto ao
	}
	cc = 1
ap:
	if cc != 0 {
		goto aq
	}
ar:
	eA = m.G1
	if eA == 0 {
		goto as
	}
	aH = f
at:
	eC = m.G1
	if eC == 0 {
		goto au
	}
	aI = aH
av:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 6) != 0 {
		goto aw
	}
	a8 = aI
ax:
	eH = m.G1
	if eH == 0 {
		goto ay
	}
	cf = a8
	cg = F
az:
	ch = cf
	aJ = cg
aA:
	eL = m.G1
	if eL == 0 {
		goto aB
	}
	ao = ch
aC:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(i == 7) != 0 {
		goto aD
	}
aE:
	eP = m.G1
	if eP == 0 {
		Q = ao
		R = aJ
		goto c
	}
	ci = ao
	cj = aJ
aF:
	eQ = m.G1
	if eQ == 0 {
		goto aG
	}
	cn = ci
	co = cj
aH:
	Q = cn
	R = co
c:
	eU = m.G1
	if eU == 0 {
		goto aI
	}
	ap = Q
	S = g
	aq = R
	ar = an
aJ:
	eY = m.G1
	if ar != 0 {
		goto aK
	}
	cq = 1
aL:
	if cq != 0 {
		goto aM
	}
	ba = ap
aN:
	e3 = m.G1
	if e3 == 0 {
		goto aO
	}
	ct = S
	cu = ar
aP:
	cv = ba
	cw = ct
	as = cu
aQ:
	e4 = m.G1
	if e4 == 0 {
		goto aR
	}
	aK = cv
	G = cw
	at = aq
aS:
	e7 = m.G1
	if at != 0 {
		goto aT
	}
	cy = 1
aU:
	if cy != 0 {
		goto aV
	}
	aL = aK
aW:
	fc = m.G1
	if fc == 0 {
		goto aX
	}
	av = aL
	aw = G
	cC = at
	cD = as
aY:
	fd = m.G1
	if fd == 0 {
		goto aZ
	}
	U = cC
	t = cD
	ax = j
a0:
	fg = m.G1
	if ax != 0 {
		goto a1
	}
	cF = 1
a2:
	if cF != 0 {
		goto a3
	}
	bd = av
a4:
	fl = m.G1
	if fl == 0 {
		goto a5
	}
	cH = U
	cI = ax
a6:
	cJ = bd
	cK = cH
	v = cI
a7:
	fm = m.G1
	if fm == 0 {
		goto a8
	}
	h = cJ
	e = aw
	aM = cK
a9:
	fp = m.G1
	if fp == 0 {
		goto ba
	}
	H = aM
bb:
	fv = m.G1
	if H != 0 {
		goto bc
	}
	cP = 1
bd:
	if cP != 0 {
		goto be
	}
bf:
	fz = m.G1
	if fz == 0 {
		goto bg
	}
	aN = h
bh:
	fB = m.G1
	if fB == 0 {
		goto bi
	}
	aO = aN
bj:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(i == 12) != 0 {
		goto bk
	}
	be = aO
bl:
	fG = m.G1
	if fG == 0 {
		goto bm
	}
	cS = be
	cT = H
bn:
	cU = cS
	aP = cT
bo:
	fK = m.G1
	if fK == 0 {
		goto bp
	}
	ay = cU
bq:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 13) != 0 {
		goto br
	}
bs:
	fO = m.G1
	if fO == 0 {
		w = ay
		x = e
		y = aP
		z = t
		A = v
		goto b
	}
	cV = ay
	cW = aP
bt:
	fP = m.G1
	if fP == 0 {
		goto bu
	}
	c0 = cV
	c1 = cW
bv:
	w = c0
	x = e
	y = c1
	z = t
	A = v
b:
	fT = m.G1
	if fT == 0 {
		goto bw
	}
e:
	m.StepsLeft = c
	return
f:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 40
	c7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	da = *(*int32)(unsafe.Add(a, uint32(u)+12))
	db = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+24))
	de = *(*int32)(unsafe.Add(a, uint32(u)+28))
	df = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	W = c8
	aQ = dh
	aR = c9
	aS = da
	aT = db
	bf = dc
	aU = dd
	bg = de
	bh = df
	aV = dg
	goto g
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = s
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = r
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 40
	m.StepsLeft = c
	return
h:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	i = do
	goto i
j:
	dq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	dr = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	X = dr
	D = bi
	Y = dq
	goto k
l:
	if X != 0 {
		bo = W
		b = X
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+112))
	if bj == 0 {
		goto bx
	}
	bl = bj
by:
	aW = bl
	goto m
bx:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(D)+27)))
	bk = dt | 128
	*(*uint16)(unsafe.Add(a, uint32(D)+27)) = uint16(bk)
	bl = bk
	goto by
n:
	m.StepsLeft = c - 1
	dv = Fn1845(m, D)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = aW
		l = aR
		n = aS
		o = aT
		p = X
		q = aU
		r = aV
		s = 0
		goto a
	}
	bn = dv
	goto o
q:
	aX = bo
	goto r
s:
	if aX != 0 {
		goto e
	}
	bp = Y
	goto t
v:
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	az = dA
	goto w
x:
	if az != 0 {
		aE = az
		ak = Z
		al = aa
		K = E
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+5)))
	dD = base.B2i32(br&16 == 0)
	if br&16 == 0 {
		aE = dD
		ak = Z
		al = aa
		K = E
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	dE = base.B2i32(bs == 91)
	if bs == 91 {
		aE = dE
		ak = Z
		al = aa
		K = E
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aA = bt
	ab = dG
	ac = base.B2i32(bt < dF)
	goto y
z:
	bu = dH
	goto A
B:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 1) != 0 {
		goto bz
	}
	aY = aA
bA:
	dL = m.G1
	if dL == 0 {
		bB = aY
		bC = ac
		goto F
	}
	aB = aY
	goto C
bz:
	bv = 0
	m.StepsLeft = c - 1
	dJ = Fn1858(m, b, 76, bv, ab, bv)
	a = m.M
	c = m.StepsLeft
	bw = 1
	dK = m.G1
	if dK == bw {
		k = d
		l = aA
		n = ab
		o = ac
		p = b
		q = E
		r = j
		s = bw
		goto a
	}
	aY = dJ
	goto bA
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = bx + aB*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(ad))) = 76
	bz = ad
	bA = bx
	goto E
G:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aC = bD
	ae = dP
	af = base.B2i32(bD < dO)
	goto H
I:
	bE = dQ
	goto J
K:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 2) != 0 {
		goto bB
	}
	aZ = aC
bC:
	dU = m.G1
	if dU == 0 {
		bJ = aZ
		bK = af
		goto O
	}
	aD = aZ
	goto L
bB:
	bF = 0
	m.StepsLeft = c - 1
	dS = Fn1858(m, b, 31, ae, bF, bF)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		k = d
		l = aC
		n = ae
		o = af
		p = b
		q = E
		r = j
		s = 2
		goto a
	}
	aZ = dS
	goto bC
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = bG + aD*20
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag))) = 31
	bH = ag
	bI = bG
	goto N
P:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ah = dZ
	I = bL
	ai = dX
	aj = base.B2i32(bL < dY)
	goto Q
R:
	bM = d0
	goto S
T:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 3) != 0 {
		goto bD
	}
	a0 = ah
bE:
	d4 = m.G1
	if d4 == 0 {
		bR = a0
		bS = I
		a2 = aj
		goto X
	}
	a1 = a0
	goto U
bD:
	m.StepsLeft = c - 1
	d2 = Fn1858(m, b, 95, ai, 0, ah)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		k = d
		l = ah
		n = I
		o = ai
		p = b
		q = aj
		r = j
		s = 3
		goto a
	}
	a0 = d2
	goto bE
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = bN + I*20
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J))) = 95
	bP = J
	bQ = bN
	goto W
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+83)))
	if bT == 0 {
		goto bF
	}
	a4 = 18699784
	bV = bT
bG:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	w = a4
	x = a3
	y = bV
	z = a2
	A = j
	goto b
bF:
	bU = a3 * 20
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a4 = bU + d8 - 40
	bV = bU
	goto bG
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bW != 0 {
		w = bW
		x = ak
		y = al
		z = K
		A = j
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if bX != 0 {
		goto bH
	}
	bY = 0
bI:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+112))
	if bZ != 0 {
		goto bJ
	}
	a5 = D
bK:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+27)))
	ed = ec | 2
	*(*uint16)(unsafe.Add(a, uint32(a5)+27)) = uint16(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	L = ee
	N = bY
	aF = base.B2i32(aQ == 0)
	goto aa
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eb
	goto bI
bJ:
	a5 = bZ
	goto bK
ab:
	if aF != 0 {
		av = L
		aw = N
		cC = aF
		cD = K
		goto aY
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	O = b0
	am = base.B2i32(b0 < eg)
	goto ac
ad:
	b1 = eh
	goto ae
af:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 4) != 0 {
		goto bL
	}
	a6 = L
bM:
	el = m.G1
	if el == 0 {
		b6 = a6
		b7 = O
		an = am
		goto aj
	}
	a7 = a6
	goto ag
bL:
	m.StepsLeft = c - 1
	ej = Fn1858(m, b, 169, L, N, 0)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = d
		l = L
		n = N
		o = O
		p = b
		q = am
		r = j
		s = 4
		goto a
	}
	a6 = ej
	goto bM
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = b2 + O*20
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(P))) = 169
	b4 = P
	b5 = b2
	goto ai
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+83)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+44))
	f = b8
	g = ep
	aG = base.B2i32(eo == 0)
	goto al
am:
	if aG != 0 {
		ci = f
		cj = aG
		goto aF
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	er = base.B2i32(b9&16 == 0)
	if b9&16 == 0 {
		Q = f
		R = er
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(es) <= uint32(g) {
		goto bN
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(et) <= uint32(g) {
		goto bO
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(g) < uint32(eu)) {
		cb = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(g))) = cb
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = g
		Q = f
		R = cb
		goto c
	}
bN:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+552))
	F = base.B2i32(ev == 0)
	goto an
bO:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = g
	Q = f
	R = ca
	goto c
ao:
	cc = ew
	goto ap
aq:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 5) != 0 {
		goto bP
	}
bQ:
	ez = m.G1
	if ez == 0 {
		Q = f
		R = F
		goto c
	}
	goto ar
bP:
	m.StepsLeft = c - 1
	Fn1663(m, f, g)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		k = d
		l = f
		n = g
		o = F
		p = b
		q = an
		r = j
		s = 5
		goto a
	}
	goto bQ
as:
	eB = *(*int32)(unsafe.Add(a, _consts[18]))
	aH = base.B2i32(eB == 0)
	goto at
au:
	if aH != 0 {
		ch = aH
		aJ = F
		goto aA
	}
	eD = *(*int32)(unsafe.Add(a, _consts[19]))
	aI = eD
	goto av
aw:
	m.StepsLeft = c - 1
	eF = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		k = d
		l = aI
		n = g
		o = F
		p = b
		q = an
		r = j
		s = 6
		goto a
	}
	a8 = eF
	goto ax
ay:
	eI = 18699368
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = cd - a8
	eJ = 18699404
	eK = *(*int32)(unsafe.Add(a, _consts[21]))
	ce = eK - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = ce
	cf = ce
	cg = cd
	goto az
aB:
	eM = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = eM
	goto aC
aD:
	m.StepsLeft = c - 1
	m.T0[ao].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = d
		l = ao
		n = g
		o = aJ
		p = b
		q = an
		r = j
		s = 7
		goto a
	}
	goto aE
aG:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = eR + eS*20
	cl = ck - 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = g
	cm = ck - 19
	eT = 248
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(eT)
	cn = cm
	co = cl
	goto aH
aI:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ap = eX
	S = cp
	aq = eV
	ar = base.B2i32(cp < eW)
	goto aJ
aK:
	cq = eY
	goto aL
aM:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(i == 8) != 0 {
		goto bR
	}
	a9 = ap
bS:
	e2 = m.G1
	if e2 == 0 {
		cv = a9
		cw = S
		as = ar
		goto aQ
	}
	ba = a9
	goto aN
bR:
	m.StepsLeft = c - 1
	e0 = Fn1858(m, b, 81, aq, ap, 0)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		k = d
		l = ap
		n = S
		o = aq
		p = b
		q = ar
		r = j
		s = 8
		goto a
	}
	a9 = e0
	goto bS
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = cr + S*20
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(T))) = 81
	ct = T
	cu = cr
	goto aP
aR:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aK = cx
	G = e6
	at = base.B2i32(cx < e5)
	goto aS
aT:
	cy = e7
	goto aU
aV:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(i == 9) != 0 {
		goto bT
	}
	bb = aK
bU:
	fb = m.G1
	if fb == 0 {
		w = bb
		x = G
		y = at
		z = as
		A = j
		goto b
	}
	aL = bb
	goto aW
bT:
	cz = 0
	m.StepsLeft = c - 1
	e9 = Fn1858(m, b, 76, cz, G, cz)
	a = m.M
	c = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		k = d
		l = aK
		n = G
		o = at
		p = b
		q = as
		r = j
		s = 9
		goto a
	}
	bb = e9
	goto bU
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	au = cA + aL*20
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(au))) = 76
	w = au
	x = G
	y = cA
	z = as
	A = j
	goto b
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+56))
	U = cE
	t = ff
	ax = base.B2i32(cE < fe)
	goto a0
a1:
	cF = fg
	goto a2
a3:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(i == 10) != 0 {
		goto bV
	}
	bc = av
bW:
	fk = m.G1
	if fk == 0 {
		cJ = bc
		cK = U
		v = ax
		goto a7
	}
	bd = bc
	goto a4
bV:
	m.StepsLeft = c - 1
	fi = Fn1858(m, b, 168, av, aw, t)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = d
		l = av
		n = aw
		o = U
		p = b
		q = t
		r = ax
		s = 10
		goto a
	}
	bc = fi
	goto bW
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = cG + U*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(V))) = 168
	cH = V
	cI = cG
	goto a6
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+83)))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = cL
	e = fo
	aM = base.B2i32(fn == 0)
	goto a9
ba:
	if aM != 0 {
		cV = h
		cW = aM
		goto bt
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	fq = base.B2i32(cM&16 == 0)
	if cM&16 == 0 {
		w = h
		x = e
		y = fq
		z = t
		A = v
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(fr) <= uint32(e) {
		goto bX
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(fs) <= uint32(e) {
		goto bY
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(e) < uint32(ft)) {
		cO = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = cO
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = e
		w = h
		x = e
		y = cO
		z = t
		A = v
		goto b
	}
bX:
	fu = *(*int32)(unsafe.Add(a, uint32(h)+552))
	H = base.B2i32(fu == 0)
	goto bb
bY:
	cN = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = e
	w = h
	x = e
	y = cN
	z = t
	A = v
	goto b
bc:
	cP = fv
	goto bd
be:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 11) != 0 {
		goto bZ
	}
b0:
	fy = m.G1
	if fy == 0 {
		w = h
		x = e
		y = H
		z = t
		A = v
		goto b
	}
	goto bf
bZ:
	m.StepsLeft = c - 1
	Fn1663(m, h, e)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		k = d
		l = h
		n = e
		o = H
		p = b
		q = t
		r = v
		s = 11
		goto a
	}
	goto b0
bg:
	fA = *(*int32)(unsafe.Add(a, _consts[18]))
	aN = base.B2i32(fA == 0)
	goto bh
bi:
	if aN != 0 {
		cU = aN
		aP = H
		goto bo
	}
	fC = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = fC
	goto bj
bk:
	m.StepsLeft = c - 1
	fE = m.T0[aO].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		k = d
		l = aO
		n = e
		o = H
		p = b
		q = t
		r = v
		s = 12
		goto a
	}
	be = fE
	goto bl
bm:
	fH = 18699368
	cQ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = cQ - be
	fI = 18699404
	fJ = *(*int32)(unsafe.Add(a, _consts[21]))
	cR = fJ - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = cR
	cS = cR
	cT = cQ
	goto bn
bp:
	fL = *(*int32)(unsafe.Add(a, _consts[22]))
	ay = fL
	goto bq
br:
	m.StepsLeft = c - 1
	m.T0[ay].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		k = d
		l = ay
		n = e
		o = aP
		p = b
		q = t
		r = v
		s = 13
		goto a
	}
	goto bs
bu:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cX = fQ + fR*20
	cY = cX - 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = e
	cZ = cX - 19
	fS = 248
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(fS)
	c0 = cZ
	c1 = cY
	goto bv
bw:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c2 != 0 {
		d = c2
		bq = w
		Z = x
		aa = y
		E = z
		j = A
		goto u
	}
	goto e
	goto e
}
func Fn2775(m *base.Module, l0 int32) int32 {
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
	dr = *(*int32)(unsafe.Add(a, _consts[36]))
	P = dr
	l = bO
	goto z
A:
	bP = ds
	goto B
C:
	m.StepsLeft = c - 1
	du = Fn1668(m)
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
	dz = *(*int32)(unsafe.Add(a, _consts[18]))
	af = base.B2i32(dz == 0)
	goto G
H:
	if af != 0 {
		aj = O
		bU = af
		goto U
	}
	dB = *(*int32)(unsafe.Add(a, _consts[38]))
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
	dG = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(dG) <= 71 {
		goto bM
	}
bN:
	c1 = *(*int64)(unsafe.Add(a, _consts[40]))
	if c1 <= 0 {
		goto e
	}
	c2 = base.I64_extend_i32_s(Q)
	c3 = int64(*(*uint32)(unsafe.Add(a, _consts[20])))
	if c1-c2 <= c3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
e:
	dH = *(*int32)(unsafe.Add(a, _consts[37]))
	ah = dH
	goto M
bM:
	*(*int32)(unsafe.Add(a, _consts[39])) = 72
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[41])) = 1
	c4 = *(*int64)(unsafe.Add(a, _consts[42]))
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
		dM = *(*int32)(unsafe.Add(a, _consts[19]))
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
	dR = 18699368
	dS = *(*int32)(unsafe.Add(a, _consts[20]))
	a9 = dS + a8
	*(*int32)(unsafe.Add(a, _consts[20])) = a9
	dT = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(dT) < uint32(a9) {
		goto bP
	}
bQ:
	dU = 18699404
	dV = *(*int32)(unsafe.Add(a, _consts[21]))
	G = dV + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = G
	bS = *(*int32)(unsafe.Add(a, _consts[44]))
	bT = base.B2i32(uint32(G) <= uint32(bS))
	if uint32(G) <= uint32(bS) {
		am = G
		b = D
		A = bT
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = G
	am = G
	b = D
	A = bT
	goto c
bP:
	*(*int32)(unsafe.Add(a, _consts[43])) = a9
	goto bQ
V:
	dX = *(*int32)(unsafe.Add(a, _consts[37]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1255
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1256
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1257
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	an = b + 56
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn1691(m, 16, an)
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
	eb = Fn1874(m, k, 16947226, 17950020, b, 1260)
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
	Fn1732(m, r, 7)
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
	Fn2781(m, b)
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
	eX = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16796392, b7, 1261, b7)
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
	e2 = m.T0[av].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16794977, b8, 1262, b8)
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
	e7 = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16947551, b9, 1263, b9)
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
	fc = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16883022, ca, 1264, ca)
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
	je = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = je
	jf = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = jf
	jg = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = jg
	jh = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = jh
	ji = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ji
	c5 = *(*int64)(unsafe.Add(a, _consts[50]))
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
	jj = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = jj
	jk = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(l))) = jk
	fy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = fy
	goto aZ
a0:
	m.StepsLeft = c - 1
	fA = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16826268, b, l, 0)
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
	fE = Fn1874(m, k, 16909832, 17959440, b, 0)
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
	Fn1732(m, u, 7)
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
	gl = Fn1894(m, k, 16947226, bp, bp, b, 1265, aa, aa, aa, aa, aa)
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
	Fn1732(m, v, 7)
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
	g2 = Fn1894(m, k, 16895527, J, 2099201, b, 1266, J, J, J, J, J)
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
	Fn1732(m, w, 7)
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
	hI = Fn1894(m, k, 16883038, 2, 19922945, b, 1267, ab, ab, ab, ab, ab)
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
	Fn1732(m, x, 7)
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
	iq = Fn1894(m, k, 16846581, cR, 18874369, b, 1268, ad, ad, ad, ad, ad)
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
	Fn1732(m, y, 7)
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
func Fn2845(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fH, fI, fJ, fK, fL, v, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, c, b4, dp, Z, b5, dq, aa, ab, dr, ac, ad, fX, fY, fZ int32
	var f0, f1, f2, f3, f, f4, ds, aq, f5, b6, d, e, f6, dt, du, f7 int32
	var f8, ar, f9, aY, ga, gb, as, gc, gd, dv, ge, at, gf, dw, dx, A int32
	var aZ, a0, Q, a1, a2, gg, gh, a3, gi, gj, dy, gk, dz, gl, b7, au int32
	var h, gm, dA, a4, dB, a5, gn, dC, a6, a7, b8, a8, gp, a9, dD, gq int32
	var dE, dF, dG, b9, ba, gr, gs, gt, dH, dI, dJ, G, gu, dK, gv, gw int32
	var gx, av, R, gy, bb, dL, dM, ca, cb, gz, cc, gA, gB, gC, gD, gE int32
	var dN, gF, gG, w, bc, gH, gI, gJ, gK, gL, gM, gN, dO, gO, gP, bd int32
	var dP, gQ, gR, dQ, be, gS, dR, gT, cd, ce, cf, gU, dS, gV, gW, dT int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, dU, g5, g6, g7, cg, g8, dV, dW int32
	var S, g9, aw, ha, dX, dY, hb, hc, hd, dZ, ch, ae, bf, bg, he, hf int32
	var hg, ci, hh, hi, bh, hj, hk, hl, d0, bi, L, g, N, B, C, hm int32
	var hn, ax, ho, d1, hp, ay, hq, hr, hs, ht, hu, af, hv, hw, hx, hy int32
	var hz, hA, cj, D, d2, d3, ck, cl, hB, hC, hD, hE, hF, hG, hH, cm int32
	var hI, bj, ag, hJ, d4, hK, d5, hL, hM, bk, hN, d6, cn, az, hO, hP int32
	var hQ, d7, hR, d8, co, hS, cp, hT, hU, d9, bl, hV, ea, eb, bm, hW int32
	var ec, ed, ee, ef, hX, hY, hZ, h0, h1, h2, ah, h3, h4, h5, eg, h6 int32
	var bn, h7, eh, cq, h8, aA, h9, ia, ib, ic, id, aB, ie, ig, ih, ii int32
	var ij, i, ei, ej, cr, bo, ik, il, im, in, io, ip, iq, cs, ir, ek int32
	var O, bp, is, it, ai, bq, iu, ct, iv, el, em, en, br, bs, iw, eo int32
	var ep, ix, iy, cu, iz, eq, iA, iB, iC, iD, er, iE, es, et, bt, bu int32
	var cv, cw, iF, iG, iH, bv, eu, ev, cx, iI, ew, iJ, iK, iL, cy, iM int32
	var iN, ex, ey, iO, ez, eA, eB, eC, eD, iP, iQ, iR, iS, iT, iU, aC int32
	var iV, iW, iX, aj, iY, T, iZ, eE, cz, U, i0, eF, i1, i2, eG, i3 int32
	var eH, eI, cA, cB, cC, i4, i5, i6, i7, i8, i9, eJ, ja, jb, bw, bx int32
	var jc, jd, je, jf, jg, jh, ji, jj, eK, jk, jl, eL, jm, jn, jo, jp int32
	var jq, jr, js, jt, eM, ju, jv, jw, cD, jx, eN, aD, V, jy, jz, by int32
	var eO, eP, eQ, eR, cE, eS, jA, bz, eT, eU, eV, eW, aE, aF, bA, aG int32
	var jB, eX, bB, bC, cF, bD, bE, bF, bG, jC, jD, jE, jF, cG, jG, cH int32
	var cI, E, bH, ak, al, am, jH, aH, eY, eZ, jI, jJ, cJ, cK, cL, cM int32
	var jK, e0, jL, jM, e1, bI, bJ, y, bK, aI, aJ, aK, jN, e2, cN, W int32
	var jO, e3, jP, jQ, e4, jR, e5, e6, cO, cP, cQ, jS, jT, jU, jV, jW int32
	var jX, e7, jY, jZ, bL, bM, j0, j1, j2, j3, j4, j5, j6, j7, e8, j8 int32
	var j9, e9, ka, kb, kc, kd, ke, kf, kg, kh, fa, ki, kj, kk, cR, kl int32
	var fb, aL, aM, km, kn, fc, aN, H, F, I, J, K, P, ko, kp, kq int32
	var aO, kr, fd, ks, kt, ku, X, kv, fe, cS, cT, kw, ff, bN, aP, kx int32
	var ky, kz, aQ, aR, aS, kA, kB, kC, cU, kD, fg, fh, fi, fj, kE, kF int32
	var kG, kH, kI, kJ, bO, bP, bQ, bR, bS, kK, kL, kM, fk, fl, an, cV int32
	var cW, cX, kN, fm, fn, fo, fp, fq, fr, fs, kO, cY, cZ, c0, c1, c2 int32
	var kP, c3, bT, bU, aT, aU, bV, aV, kQ, bW, kR, kS, kT, c4, ft, fu int32
	var c5, bX, fv, fw, fx, fy, fz, c6, c7, c8, c9, da, db, dc, kU, dd int32
	var fA, bY, de, df, dg, dh, kV, fB, di, aW, kW, kX, bZ, kY, kZ, b0 int32
	var k0, k1, k2, dj, k3, k4, k5, k6, k7, fC, fD, fE, k8, k9, dk, la int32
	var lb, lc, j, k, l, n, o, p, q, r, s, ld, le, lf, lg, lh int32
	var li, x, lj, lk, ll int32
	var lm, ln, b1, ao, u, lo, lp, lq, lr, ls, lt, fF, b2, ap, aX, Y int64
	var dl, lu, b3, lv, lw, dm, fG, dn, lx, do, t int64
	_, _ = k4, k6
	z = 0
	fH = m.G1
	if fH == 2 {
		goto z
	}
	c = l0
	b4 = l1
	b1 = l2
	dp = z
	Z = z
	b5 = z
	dq = z
	aa = z
	ab = z
	dr = z
	ac = z
	ad = z
	ao = 0
A:
	fX = m.G1
	if fX == 2 {
		goto B
	}
	f = z
C:
	f4 = m.G1
	if f4 == 0 {
		goto D
	}
	b6 = dp
	d = dq
	e = dr
E:
	f6 = m.G1
	dt = 0
	if base.B2i32(f6 == dt)|base.B2i32(f == dt) != 0 {
		goto F
	}
	ar = b5
G:
	f9 = m.G1
	if f9 != 0 {
		goto H
	}
	aY = base.B2i32(ar == 0)
I:
	ga = m.G1
	if ga == 0 {
		goto J
	}
	as = aY
K:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	at = ar
M:
	gf = m.G1
	if gf == 0 {
		goto N
	}
	dw = Z
O:
	dx = as
	A = dw
	aZ = at
	a0 = aa
	Q = ab
	a1 = ac
	a2 = ad
	u = ao
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = m.G1
	if gg == 0 {
		goto Q
	}
	a3 = dx
R:
	gi = m.G1
	if gi == 0 {
		goto S
	}
	b7 = a3
	au = aZ
	h = a0
T:
	gm = m.G1
	if gm == 0 {
		goto U
	}
	a6 = b7
	a7 = au
	b8 = a1
	a8 = a2
V:
	gp = m.G1
	if gp == 0 {
		goto W
	}
	b9 = a6
	ba = A
X:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 2) != 0 {
		goto Y
	}
Z:
	gt = m.G1
	if gt != 0 {
		goto aa
	}
	dH = 17930200
ab:
	dI = b9
	dJ = ba
	G = dH
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	av = dI
	R = dJ
ae:
	gy = m.G1
	if gy|av == 0 {
		goto af
	}
	ca = Q
	cb = b8
ag:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 3) != 0 {
		goto ah
	}
	dV = ca
ai:
	dW = cb
	S = dV
aj:
	g9 = m.G1
	if g9 == 0 {
		goto ak
	}
	ch = av
	ae = R
	bf = dW
	bg = a8
al:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 4) != 0 {
		goto am
	}
	ci = bf
an:
	hh = m.G1
	if hh == 0 {
		goto ao
	}
	bh = ch
ap:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 5) != 0 {
		goto aq
	}
	d0 = bg
ar:
	bi = bh
	L = ae
	g = G
	N = S
	B = ci
	C = d0
e:
	hm = m.G1
	if hm == 0 {
		goto as
	}
	ax = bi
at:
	ho = m.G1
	if ax != 0 {
		goto au
	}
	d1 = 1
av:
	if d1 == 0 {
		aE = ax
		aF = L
		bA = h
		aG = N
		goto l
	}
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 6) != 0 {
		goto aw
	}
	bn = ax
ax:
	h7 = m.G1
	if h7 == 0 {
		goto ay
	}
	cq = bn
az:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 7) != 0 {
		goto aA
	}
	T = h
aB:
	iZ = m.G1
	if iZ == 0 {
		goto aC
	}
	cz = cq
	U = L
aD:
	i0 = m.G1
	if i0 == 0 {
		goto aE
	}
	cB = cz
	cC = N
aF:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(f == 8) != 0 {
		goto aG
	}
	eN = cC
aH:
	aD = cB
	V = eN
c:
	jy = m.G1
	if jy == 0 {
		goto aI
	}
	aE = aD
	aF = U
	bA = T
	aG = V
l:
	jB = m.G1
	if jB == 0 {
		goto aJ
	}
	bB = aE
	bC = aF
	cF = g
	bD = bA
	bE = aG
	bF = B
	bG = C
aK:
	jC = m.G1
	if jC == 0 {
		goto aL
	}
	b2 = u
aM:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 9) != 0 {
		goto aN
	}
	cG = cF
aO:
	jG = m.G1
	if jG == 0 {
		dd = bB
		fA = bC
		bY = cG
		de = bD
		df = bE
		dg = bF
		dh = bG
		do = b2
		goto aP
	}
	cH = bB
	cI = bC
	E = cG
	bH = bD
	ak = bE
	al = bF
	am = bG
	ap = b2
m:
	jH = m.G1
	if jH == 0 {
		goto aQ
	}
	cL = cH
	cM = cI
aR:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(f == 10) != 0 {
		goto aS
	}
	e1 = bH
aT:
	bI = cL
	bJ = cM
	y = E
	bK = ak
	aI = al
	aJ = am
	aX = ap
	aK = e1
f:
	jN = m.G1
	if jN == 0 {
		goto aU
	}
	cN = bI
	W = bJ
aV:
	jO = m.G1
	if jO == 0 {
		goto aW
	}
	cP = cN
	cQ = bK
aX:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(f == 11) != 0 {
		goto aY
	}
	fb = cQ
aZ:
	aL = cP
	aM = fb
d:
	km = m.G1
	if km != 0 {
		goto a0
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fc = kn
a1:
	aN = aL
	H = y
	F = aK
	I = aM
	J = aI
	K = aJ
	Y = aX
	P = fc
n:
	ko = m.G1
	if ko == 0 {
		goto a2
	}
a3:
	kp = m.G1
	if kp == 0 {
		goto a4
	}
	aO = aN
a5:
	kr = m.G1
	if aO != 0 {
		goto a6
	}
	fd = 1
a7:
	if fd == 0 {
		cS = aO
		cT = P
		goto o
	}
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(f == 12) != 0 {
		goto a8
	}
	X = P
a9:
	kv = m.G1
	if kv == 0 {
		goto ba
	}
	cS = aO
	cT = X
o:
	kw = m.G1
	if kw == 0 {
		goto bb
	}
	bN = cS
	aP = cT
bc:
	kx = m.G1
	if kx == 0 {
		goto bd
	}
	aQ = bN
	aR = J
	aS = K
be:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(f == 13) != 0 {
		goto bf
	}
	cU = aP
bg:
	kD = m.G1
	if kD == 0 {
		fl = aQ
		an = cU
		cV = H
		cW = aR
		cX = aS
		goto bh
	}
	fg = aQ
	fh = cU
	fi = aR
	fj = aS
bi:
	kE = m.G1
	if kE == 0 {
		goto bj
	}
	bO = fg
	bP = fh
	bQ = H
	bR = fi
	bS = fj
bk:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(f == 14) != 0 {
		goto bl
	}
	fk = bP
bm:
	fl = bO
	an = fk
	cV = bQ
	cW = bR
	cX = bS
bh:
	kN = m.G1
	if kN == 0 {
		goto bn
	}
	fn = fl
bo:
	fo = fn
	fp = an
	fq = cV
	fr = cW
	fs = cX
bp:
	kO = m.G1
	if kO == 0 {
		goto bq
	}
br:
	cY = fo
	cZ = fp
	c0 = fq
	c1 = fr
	c2 = fs
p:
	kP = m.G1
	if kP == 0 {
		goto bs
	}
bt:
	c3 = cY
	bT = cZ
	bU = c0
	aT = F
	aU = I
	bV = c1
	aV = c2
	dl = Y
q:
	kQ = m.G1
	if kQ == 0 {
		goto bu
	}
	bW = c3
	b3 = dl
bv:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(f == 15) != 0 {
		goto bw
	}
bx:
	kT = m.G1
	if kT == 0 {
		goto by
	}
	fw = bW
	fx = bT
	fy = bU
	fz = bV
	fG = b3
bz:
	c6 = fw
	c7 = fx
	c8 = fy
	c9 = aT
	da = aU
	db = fz
	dc = aV
	dn = fG
r:
	kU = m.G1
	if kU == 0 {
		goto bA
	}
bB:
	dd = c6
	fA = c7
	bY = c8
	de = c9
	df = da
	dg = db
	dh = dc
	do = dn
aP:
	kV = m.G1
	if kV == 0 {
		goto bC
	}
	di = c
	aW = fA
bD:
	kW = m.G1
	if kW == 0 {
		goto bE
	}
	bZ = di
bF:
	kY = m.G1
	if kY == 0 {
		goto bG
	}
	b0 = bZ
bH:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(f == 16) != 0 {
		goto bI
	}
	dj = b0
bJ:
	k3 = m.G1
	if k3 == 0 {
		goto bK
	}
	fD = dj
bL:
	fE = fD
bM:
	k8 = m.G1
	if k8 == 0 {
		goto bN
	}
	dk = fE
bO:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(f == 17) != 0 {
		goto bP
	}
s:
	lc = m.G1
	if lc == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 60
	fL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(v)))
	lm = *(*int64)(unsafe.Add(a, uint32(v)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(v)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(v)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(v)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(v)+40))
	fU = *(*int32)(unsafe.Add(a, uint32(v)+44))
	fV = *(*int32)(unsafe.Add(a, uint32(v)+48))
	ln = *(*int64)(unsafe.Add(a, uint32(v)+52))
	fW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = fM
	b4 = fW
	b1 = lm
	dp = fN
	Z = fO
	b5 = fP
	dq = fQ
	aa = fR
	ab = fS
	dr = fT
	ac = fU
	ad = fV
	ao = ln
	goto A
a:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = s
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b4
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(x)+52)) = t
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 60
	m.StepsLeft = b
	return 0
B:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f = f3
	goto C
D:
	ds = m.G0
	aq = ds - 32
	m.G0 = aq
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	b6 = ds
	d = aq
	e = f5
	goto E
F:
	du = 1
	m.StepsLeft = b - 1
	f7 = Fn2837(m, c, du)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == du {
		j = c
		k = b6
		l = Z
		n = b5
		o = aa
		p = ab
		q = ac
		r = ad
		t = ao
		s = 0
		goto a
	}
	ar = f7
	goto G
H:
	aY = b6
	goto I
J:
	if aY != 0 {
		gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
		as = gb
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	c6 = aY
	c7 = Z
	c8 = ar
	c9 = aa
	da = ab
	db = ac
	dc = ad
	dn = ao
	goto r
L:
	m.StepsLeft = b - 1
	gd = Fn2838(m, as, 0, b1)
	a = m.M
	b = m.StepsLeft
	dv = 1
	ge = m.G1
	if ge == dv {
		j = c
		k = as
		l = Z
		n = ar
		o = aa
		p = ab
		q = ac
		r = ad
		t = ao
		s = dv
		goto a
	}
	at = gd
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at
	if at != 0 {
		c6 = as
		c7 = Z
		c8 = at
		c9 = aa
		da = ab
		db = ac
		dc = ad
		dn = ao
		goto r
	}
	dw = 0
	goto O
Q:
	gh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = base.B2i32(gh <= A)
	goto R
S:
	if a3 != 0 {
		bB = a3
		bC = A
		cF = aZ
		bD = a0
		bE = Q
		bF = a1
		bG = a2
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(A+gj))))
	if dy != 0 {
		c3 = dy
		bT = A
		bU = aZ
		aT = a0
		aU = Q
		bV = a1
		aV = a2
		dl = u
		goto q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dz = A<<2 + b4 + 8
	gl = *(*int32)(unsafe.Add(a, uint32(dz)))
	b7 = dz
	au = gl
	h = gk
	goto T
U:
	if h == 0 {
		goto bR
	}
	a4 = 0
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(au)+16)))
	a5 = 1025
	gn = base.B2i32(dB&a5 != a5)
	if dB&a5 != a5 {
		bi = gn
		L = A
		g = au
		N = Q
		B = a4
		C = a4
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)+120))
	a6 = base.B2i32(dC == 0)
	a7 = dC
	b8 = a4
	a8 = a4
	goto V
bR:
	dA = 0
	bi = b7
	L = A
	g = au
	N = Q
	B = dA
	C = dA
	goto e
W:
	if a6 != 0 {
		dF = a6
		goto t
	}
	a9 = A + 1
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+144)))
	gq = base.B2i32(uint32(dD) <= uint32(a9))
	if uint32(dD) <= uint32(a9) {
		dF = gq
		goto t
	}
	dE = a9 * 40
	dI = dE
	dJ = a9
	G = a7 + dE
	goto ac
t:
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(dG)+64)) = 25
	b9 = dF
	ba = dG
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1732(m, ba, 25)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		j = c
		k = b9
		l = ba
		n = a7
		o = h
		p = Q
		q = b8
		r = a8
		t = u
		s = 2
		goto a
	}
	goto Z
aa:
	dH = a7
	goto ab
ad:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	if dK&8192 != 0 {
		goto bS
	}
bT:
	gw = *(*int32)(unsafe.Add(a, uint32(h)+36))
	gx = *(*int32)(unsafe.Add(a, uint32(h)))
	av = gw
	R = gx
	goto ae
bS:
	gv = dK&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(gv)
	goto bT
af:
	bb = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+83)))
	dM = base.B2i32(dL == bb)
	if dL == bb {
		dW = dM
		S = bb
		goto aj
	}
	ca = bb
	cb = dM
	goto ag
ah:
	cc = 0
	gA = m.G1
	if gA == 2 {
		goto bU
	}
	w = R
	bc = av
bV:
	gH = m.G1
	if gH == 2 {
		goto bW
	}
	dO = cc
bX:
	gO = m.G1
	if gO == 0 {
		goto bY
	}
	bd = cc
	dP = cc
bZ:
	gQ = m.G1
	if gQ == 0 {
		goto b0
	}
	cf = bc
b1:
	gU = m.G1
	dS = 0
	if base.B2i32(gU == dS)|base.B2i32(dO == dS) != 0 {
		goto b2
	}
b3:
	gW = m.G1
	if gW == 0 {
		goto b4
	}
	dT = cf
b5:
	gX = m.G1
	if gX == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g8 = m.G1
	if g8 == 1 {
		j = c
		k = av
		l = R
		n = G
		o = h
		p = ca
		q = cb
		r = a8
		t = u
		s = 3
		goto a
	}
	dV = cg
	goto ai
bU:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dN)))
	gG = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	w = gF
	bc = gG
	goto bV
b7:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = w
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = cf
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 8
	cg = 0
	goto g
bW:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	dO = gN
	goto bX
bY:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	bd = gP
	dP = base.B2i32(bc == 3082)
	goto bZ
b0:
	if dP|bd&255 == 0 {
		dT = bc
		goto b5
	}
	gR = base.B2i32(bd&255 == 0)
	if bd&255 == 0 {
		ce = gR
		goto u
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+220))
	if dQ != 0 {
		ce = dQ
		goto u
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(w)+320)) = be
	*(*uint8)(unsafe.Add(a, uint32(w)+83)) = uint8(be)
	gS = *(*int32)(unsafe.Add(a, uint32(w)+328))
	dR = gS - 1
	*(*int32)(unsafe.Add(a, uint32(w)+328)) = dR
	if dR == be {
		goto b8
	}
	cd = be
b9:
	*(*uint16)(unsafe.Add(a, uint32(w)+332)) = uint16(cd)
	ce = cd
u:
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 7
	cf = ce
	goto b1
b8:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+334)))
	cd = gT
	goto b9
b2:
	m.StepsLeft = b - 1
	Fn1732(m, w, 7)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b7
	}
	goto b3
b4:
	cg = 7
	goto g
b6:
	gY = *(*int32)(unsafe.Add(a, uint32(w)+72))
	cg = dT & gY
	goto g
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = S
	aw = 0
	ha = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dX = base.B2i32(ha == aw)
	if dX == aw {
		goto ca
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if dY == 0 {
		goto cb
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dZ = hc + hd
	ch = dZ
	ae = dZ + 1
	bf = hb
	bg = aw
	goto al
ca:
	bi = dX
	L = R
	g = G
	N = S
	B = 0
	C = aw
	goto e
cb:
	cH = dY
	cI = R
	E = G
	bH = h
	ak = S
	al = 0
	am = aw
	ap = u
	goto m
am:
	m.StepsLeft = b - 1
	hf = Fn1734(m, bf, ae)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		j = c
		k = ch
		l = ae
		n = G
		o = h
		p = S
		q = bf
		r = bg
		t = u
		s = 4
		goto a
	}
	ci = hf
	goto an
ao:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = hi
	goto ap
aq:
	m.StepsLeft = b - 1
	hk = Fn1823(m, bh, ae)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = c
		k = bh
		l = ae
		n = G
		o = h
		p = S
		q = ci
		r = bg
		t = u
		s = 5
		goto a
	}
	d0 = hk
	goto ar
as:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ax = base.B2i32(hn == 0)
	goto at
au:
	d1 = ho
	goto av
aw:
	ay = 0
	hq = m.G1
	if hq == 2 {
		goto cc
	}
	cj = e
	D = g
	d2 = ay
	d3 = ay
	ck = ay
	cl = ay
cd:
	hB = m.G1
	if hB == 2 {
		goto ce
	}
	cm = ay
cf:
	hI = m.G1
	if hI == 0 {
		goto cg
	}
	bj = d2
	ag = d3
ch:
	hJ = m.G1
	if bj != 0 {
		goto ci
	}
	d4 = 1
cj:
	if d4 == 0 {
		bm = ag
		goto h
	}
	hK = m.G1
	d5 = 0
	if base.B2i32(hK == d5)|base.B2i32(cm == d5) != 0 {
		goto ck
	}
	bk = cl
cl:
	hN = m.G1
	if hN == 0 {
		goto cm
	}
	cn = bj
	az = ck
cn:
	hO = m.G1
	if hO == 0 {
		goto co
	}
	co = cn
cp:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(cm == 1) != 0 {
		goto cq
	}
	d9 = co
cr:
	bl = d9
i:
	hV = m.G1
	if hV == 0 {
		goto cs
	}
	eb = ag
ct:
	bm = eb
h:
	hW = m.G1
	if hW == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h6 = m.G1
	if h6 == 1 {
		j = c
		k = ax
		l = L
		n = g
		o = h
		p = N
		q = B
		r = C
		t = u
		s = 6
		goto a
	}
	bn = eg
	goto ax
cc:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 24
	hu = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(af)))
	hw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(af)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(af)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cj = hv
	D = hA
	d2 = hw
	d3 = hx
	ck = hy
	cl = hz
	goto cd
w:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = ef
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ee
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 24
	eg = 0
	goto v
ce:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	cm = hH
	goto cf
cg:
	lo = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	bj = base.B2i32(int64(1)<<(uint(lo)%64)&281474976776193 == 0)
	ag = 0
	goto ch
ci:
	d4 = hJ
	goto cj
ck:
	m.StepsLeft = b - 1
	hL = Fn1790(m, D)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		ec = bj
		ed = ck
		ee = cl
		ef = 0
		goto w
	}
	bk = hL
	goto cl
cm:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	cn = base.B2i32(d6&2 == 0)
	az = d6
	goto cn
co:
	if cn != 0 {
		goto cv
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	if hP == 1 {
		hQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
		bl = hQ
		goto i
	}
cv:
	if az&16 != 0 {
		goto cw
	}
	d8 = az & 1
	if d8 != 0 {
		bm = ag
		goto h
	}
	co = d8
	goto cp
cw:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if az&1024 == 0 {
		bl = d7
		goto i
	}
	hR = *(*int32)(unsafe.Add(a, uint32(D)))
	bl = d7 + hR
	goto i
cq:
	cp = 1
	m.StepsLeft = b - 1
	hT = Fn1794(m, D, cp)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == cp {
		ec = co
		ed = az
		ee = bk
		ef = cp
		goto w
	}
	d9 = hT
	goto cr
cs:
	if bl < 17 {
		bm = ag
		goto h
	}
	lp = *(*int64)(unsafe.Add(a, uint32(bk)))
	ea = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	lq = *(*int64)(unsafe.Add(a, uint32(ea)+56))
	lr = *(*int64)(unsafe.Add(a, uint32(bk+8)))
	ls = *(*int64)(unsafe.Add(a, uint32(ea - -64)))
	eb = base.B2i32(lp^lq|(lr^ls) == 0)
	goto ct
cu:
	eg = bm
	goto v
ay:
	eh = base.B2i32(bn == 0)
	if bn == 0 {
		aE = eh
		aF = L
		bA = h
		aG = N
		goto l
	}
	cq = eh
	goto az
aA:
	aA = 0
	h9 = m.G1
	if h9 == 2 {
		goto cx
	}
	i = g
	ei = aA
	ej = aA
	cr = aA
	bo = aA
cy:
	ik = m.G1
	if ik == 2 {
		goto cz
	}
	cs = aA
cA:
	ir = m.G1
	if ir == 0 {
		goto cB
	}
	O = ei
	bp = ej
cC:
	is = m.G1
	if is == 0 {
		goto cD
	}
	ai = bp
	bq = cr
cE:
	iu = m.G1
	if iu == 0 {
		goto cF
	}
	br = bq
	bs = bo
cG:
	iw = m.G1
	eo = 0
	if base.B2i32(iw == eo)|base.B2i32(cs == eo) != 0 {
		goto cH
	}
	cu = O
cI:
	iz = m.G1
	if iz == 0 {
		goto cJ
	}
	es = cu
	et = ai
cK:
	bt = es
	bu = et
	cv = br
	cw = bs
x:
	iF = m.G1
	if iF == 0 {
		goto cL
	}
	bv = bt
	eu = bu
	ev = cv
	cx = cw
cM:
	iI = m.G1
	if iI == 0 {
		goto cN
	}
cO:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(cs == 1) != 0 {
		goto cP
	}
	ex = cx
cQ:
	ey = ex
cR:
	iO = m.G1
	if iO == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	iY = m.G1
	if iY == 1 {
		j = c
		k = cq
		l = L
		n = g
		o = h
		p = N
		q = B
		r = C
		t = u
		s = 7
		goto a
	}
	T = aj
	goto aB
cx:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(aB)))
	ig = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	i = ie
	ei = ij
	ej = ig
	cr = ih
	bo = ii
	goto cy
y:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = eD
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = i
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = eC
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 20
	aj = 0
	goto b
cz:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cs = iq
	goto cA
cB:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	O = ek
	bp = base.B2i32(ek&18 == 0)
	goto cC
cD:
	if bp != 0 {
		bv = O
		eu = bp
		ev = cr
		cx = bo
		goto cM
	}
	it = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = it
	bq = base.B2i32(O&1024 == 0)
	goto cE
cF:
	if bq != 0 {
		bt = O
		bu = ai
		cv = bq
		cw = bo
		goto x
	}
	ct = 0
	iv = *(*int32)(unsafe.Add(a, uint32(i)))
	el = iv + ai
	if el <= ct {
		goto cT
	}
	en = el
cU:
	br = en
	bs = ct
	goto cG
cT:
	em = 1
	if O&16 == 0 {
		bt = O
		bu = ai
		cv = em
		cw = ct
		goto x
	}
	en = em
	goto cU
cH:
	ep = 1
	m.StepsLeft = b - 1
	ix = Fn1726(m, i, br, ep)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == ep {
		ez = O
		eA = ai
		eB = br
		eC = bs
		eD = 0
		goto y
	}
	cu = ix
	goto cI
cJ:
	if cu != 0 {
		ey = bs
		goto cR
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	if eq != 0 {
		goto cV
	}
cW:
	iC = *(*int32)(unsafe.Add(a, uint32(i)))
	iD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	er = iC + iD
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = er
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	es = iE & -1537
	et = er
	goto cK
cV:
	iA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryFill(m, iA+iB, int32(0), eq)
	goto cW
cL:
	iG = bt | 16
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(iG)
	if bu != 0 {
		iH = *(*int32)(unsafe.Add(a, uint32(i)+8))
		aj = iH
		goto b
	}
	aj = 0
	goto b
cN:
	ew = 514
	if bv&ew != ew {
		goto cX
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if iJ == 1 {
		iK = *(*int32)(unsafe.Add(a, uint32(i)+8))
		aj = iK
		goto b
	}
cX:
	if bv&1 == 0 {
		goto cO
	}
	aj = 0
	goto b
cP:
	cy = 1
	m.StepsLeft = b - 1
	iM = Fn1677(m, i, cy)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == cy {
		ez = bv
		eA = eu
		eB = ev
		eC = cx
		eD = cy
		goto y
	}
	ex = iM
	goto cQ
cS:
	aj = ey
	goto b
aC:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	cz = base.B2i32(eE&2 == 0)
	U = eE
	goto aD
aE:
	if cz != 0 {
		goto cY
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	i1 = base.B2i32(eF != 1)
	if eF == 1 {
		i2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
		aD = i1
		V = i2
		goto c
	}
cY:
	if U&16 != 0 {
		goto cZ
	}
	eI = 0
	cA = U & 1
	if cA != 0 {
		aD = cA
		V = eI
		goto c
	}
	cB = cA
	cC = eI
	goto aF
cZ:
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i3 = base.B2i32(U&1024 == 0)
	if U&1024 == 0 {
		aD = i3
		V = eG
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = eH
	V = eG + eH
	goto c
aG:
	i5 = m.G1
	if i5 == 2 {
		goto c0
	}
	bw = g
	bx = 1
c1:
	jc = m.G1
	jd = m.G1
	if jd == 2 {
		goto c2
	}
	eK = 0
c3:
	if base.B2i32(jc == 0)|base.B2i32(eK == 0) != 0 {
		goto c4
	}
	eL = bx
c5:
	jm = m.G1
	if jm == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jx = m.G1
	if jx == 1 {
		j = c
		k = cB
		l = U
		n = g
		o = T
		p = cC
		q = B
		r = C
		t = u
		s = 8
		goto a
	}
	eN = cD
	goto aH
c0:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 8
	i9 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jb = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	bw = ja
	bx = jb
	goto c1
c7:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bw
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = bx
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 8
	cD = 0
	goto j
c2:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	eK = jj
	goto c3
c4:
	m.StepsLeft = b - 1
	jk = Fn1677(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto c7
	}
	eL = jk
	goto c5
c6:
	if eL != 0 {
		jn = *(*int32)(unsafe.Add(a, uint32(bw)+12))
		cD = jn
		goto j
	}
	cD = 0
	goto j
aI:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if jz != 0 {
		goto c8
	}
	bz = 16
	eT = g
c9:
	eU = 16
	eV = bz + T
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eW
	aN = eV
	H = eT
	F = eV + 1
	I = V + (bz ^ -1)
	J = T + eU
	K = bz - eU
	Y = u
	P = eW
	goto n
c8:
	by = 17
	eO = g
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = base.B2i32(by != V)
	if eP == 0 {
		goto db
	}
	cE = by + T
	eS = by + 1
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if jA != 0 {
		by = eS
		eO = cE
		goto da
	}
	bz = eS - 1
	eT = cE
	goto c9
db:
	eQ = 0
	eR = 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eR
	aN = eP
	H = eO
	F = eQ
	I = eQ
	J = B
	K = C
	Y = u
	P = eR
	goto n
aJ:
	if g != 0 {
		cH = aE
		cI = aF
		E = g
		bH = bA
		ak = aG
		al = B
		am = C
		ap = u
		goto m
	}
	eX = 0
	bI = aE
	bJ = aF
	y = eX
	bK = aG
	aI = B
	aJ = C
	aX = u
	aK = eX
	goto f
aL:
	lt = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fF = lt + 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fF
	b2 = fF
	goto aM
aN:
	m.StepsLeft = b - 1
	jE = Fn2839(m, c, b1, d)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		j = c
		k = bB
		l = bC
		n = cF
		o = bD
		p = bE
		q = bF
		r = bG
		t = b2
		s = 9
		goto a
	}
	cG = jE
	goto aO
aQ:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(E)+16)))
	eY = 514
	if aH&eY != eY {
		goto dc
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+18)))
	jI = base.B2i32(eZ != 1)
	if eZ == 1 {
		jJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
		bI = jI
		bJ = aH
		y = E
		bK = ak
		aI = al
		aJ = am
		aX = ap
		aK = jJ
		goto f
	}
dc:
	cJ = 0
	cK = base.B2i32(aH&1 == cJ)
	if cK == cJ {
		bI = cK
		bJ = aH
		y = E
		bK = ak
		aI = al
		aJ = am
		aX = ap
		aK = cJ
		goto f
	}
	cL = cK
	cM = aH
	goto aR
aS:
	e0 = 1
	m.StepsLeft = b - 1
	jL = Fn1677(m, E, e0)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == e0 {
		j = c
		k = cL
		l = cM
		n = E
		o = bH
		p = ak
		q = al
		r = am
		t = ap
		s = 10
		goto a
	}
	e1 = jL
	goto aT
aU:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	cN = base.B2i32(e2&2 == 0)
	W = e2
	goto aV
aW:
	if cN != 0 {
		goto dd
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	jP = base.B2i32(e3 != 1)
	if e3 == 1 {
		jQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
		aL = jP
		aM = jQ
		goto d
	}
dd:
	if W&16 != 0 {
		goto de
	}
	e6 = 0
	cO = W & 1
	if cO != 0 {
		aL = cO
		aM = e6
		goto d
	}
	cP = cO
	cQ = e6
	goto aX
de:
	e4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jR = base.B2i32(W&1024 == 0)
	if W&1024 == 0 {
		aL = jR
		aM = e4
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(y)))
	aL = e5
	aM = e4 + e5
	goto d
aY:
	jT = m.G1
	if jT == 2 {
		goto df
	}
	bL = y
	bM = 1
dg:
	j0 = m.G1
	j1 = m.G1
	if j1 == 2 {
		goto dh
	}
	e8 = 0
di:
	if base.B2i32(j0 == 0)|base.B2i32(e8 == 0) != 0 {
		goto dj
	}
	e9 = bM
dk:
	ka = m.G1
	if ka == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kl = m.G1
	if kl == 1 {
		j = c
		k = cP
		l = W
		n = y
		o = aK
		p = cQ
		q = aI
		r = aJ
		t = aX
		s = 11
		goto a
	}
	fb = cR
	goto aZ
df:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 8
	jX = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(e7)))
	jZ = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	bL = jY
	bM = jZ
	goto dg
dm:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bL
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = bM
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 8
	cR = 0
	goto k
dh:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	e8 = j7
	goto di
dj:
	m.StepsLeft = b - 1
	j8 = Fn1677(m, bL, bM)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto dm
	}
	e9 = j8
	goto dk
dl:
	if e9 != 0 {
		kb = *(*int32)(unsafe.Add(a, uint32(bL)+12))
		cR = kb
		goto k
	}
	cR = 0
	goto k
a0:
	fc = W
	goto a1
a2:
	if P != 0 {
		c3 = aN
		bT = P
		bU = H
		aT = F
		aU = I
		bV = J
		aV = K
		dl = Y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = J
	goto a3
a4:
	if F != 0 {
		kq = *(*int32)(unsafe.Add(a, uint32(e)+76))
		aO = kq
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	cY = aN
	cZ = P
	c0 = H
	c1 = J
	c2 = K
	goto p
a6:
	fd = kr
	goto a7
a8:
	m.StepsLeft = b - 1
	kt = Fn2840(m, e)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		j = c
		k = aO
		l = P
		n = H
		o = F
		p = I
		q = J
		r = K
		t = Y
		s = 12
		goto a
	}
	X = kt
	goto a9
ba:
	fe = base.B2i32(X == 0)
	if X == 0 {
		cS = fe
		cT = X
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	fo = fe
	fp = X
	fq = H
	fr = J
	fs = K
	goto bp
bb:
	ff = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bN = base.B2i32(ff == 0)
	aP = ff
	goto bc
bd:
	if bN != 0 {
		fg = bN
		fh = aP
		fi = J
		fj = K
		goto bi
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kz = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = kz
	aR = d + 16
	aS = ky
	goto be
bf:
	m.StepsLeft = b - 1
	kB = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aS, aR, 4, F, I, 1276)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		j = c
		k = aQ
		l = aP
		n = H
		o = F
		p = I
		q = aR
		r = aS
		t = Y
		s = 13
		goto a
	}
	cU = kB
	goto bg
bj:
	kF = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kG = *(*int32)(unsafe.Add(a, uint32(e)+100))
	kH = *(*int32)(unsafe.Add(a, uint32(e)+80))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bO = kI
	bP = kJ
	bQ = kF
	bR = kG
	bS = d + 16
	goto bk
bl:
	m.StepsLeft = b - 1
	kL = m.T0[bO].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bQ, bS, 4, F, I, bR, bP, 1276)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		j = c
		k = bO
		l = bP
		n = bQ
		o = F
		p = I
		q = bR
		r = bS
		t = Y
		s = 14
		goto a
	}
	fk = kL
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	fm = base.B2i32(an == 0)
	if an == 0 {
		cY = fm
		cZ = an
		c0 = cV
		c1 = cW
		c2 = cX
		goto p
	}
	fn = fm
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 1
	goto br
bs:
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = 0
	goto bt
bu:
	lu = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	bW = d + 28
	b3 = lu
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2822(m, bW, d, b3)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		j = c
		k = bW
		l = bT
		n = bU
		o = aT
		p = aU
		q = bV
		r = aV
		t = b3
		s = 15
		goto a
	}
	goto bx
by:
	lv = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fu = c4 + ft<<3
	lw = *(*int64)(unsafe.Add(a, uint32(fu)))
	dm = lv + lw
	*(*int64)(unsafe.Add(a, uint32(fu))) = dm
	c5 = ft + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c5
	bX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fv = base.B2i32(bX == 0)
	if bX == 0 {
		dx = fv
		A = c5
		aZ = bX
		a0 = aT
		Q = aU
		a1 = c4
		a2 = aV
		u = dm
		goto P
	}
	fw = fv
	fx = c5
	fy = bX
	fz = c4
	fG = dm
	goto bz
bA:
	lx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lx + 1
	goto bB
bC:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	di = base.B2i32(fB == 0)
	aW = fB
	goto bD
bE:
	if di != 0 {
		goto s
	}
	kX = *(*int32)(unsafe.Add(a, _consts[18]))
	bZ = base.B2i32(kX == 0)
	goto bF
bG:
	if bZ != 0 {
		fE = bZ
		goto bM
	}
	kZ = *(*int32)(unsafe.Add(a, _consts[19]))
	b0 = kZ
	goto bH
bI:
	m.StepsLeft = b - 1
	k1 = m.T0[b0].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		j = b0
		k = dd
		l = aW
		n = bY
		o = de
		p = df
		q = dg
		r = dh
		t = do
		s = 16
		goto a
	}
	dj = k1
	goto bJ
bK:
	k4 = 18699368
	k5 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = k5 - dj
	k6 = 18699404
	k7 = *(*int32)(unsafe.Add(a, _consts[21]))
	fC = k7 - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = fC
	fD = fC
	goto bL
bN:
	k9 = *(*int32)(unsafe.Add(a, _consts[22]))
	dk = k9
	goto bO
bP:
	m.StepsLeft = b - 1
	m.T0[dk].(func(*base.Module, int32))(m, aW)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		j = dk
		k = dd
		l = aW
		n = bY
		o = de
		p = df
		q = dg
		r = dh
		t = do
		s = 17
		goto a
	}
	goto s
bQ:
	m.G0 = d + 32
	m.StepsLeft = b
	return bY
}
func Fn2877(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dp, dq, dr, ds, dt, v, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, w, bP, a6, a7, a8, a9, ba, bb, bc, bd, dE, dF, dG, dH, dI int32
	var dJ, dK, d, dL, dM, ah, dN, bQ, q, bR, bS, bT, x, O, bU, t int32
	var e, dO, be, bV, B, C, ai, c, dP, dQ, aj, dR, dS, ak, dT, bW int32
	var dU, dV, bf, dW, dX, dY, dZ, d0, bX, bY, bZ, bg, d1, d2, al, d3 int32
	var b0, d4, P, z, d5, b1, b2, D, am, d6, d7, an, d8, d9, ao, ea int32
	var eb, ec, bh, ed, ee, b3, ef, eg, b4, b5, b6, b7, bi, eh, ei, ap int32
	var ej, ek, b8, Q, el, b9, E, aq, em, en, ar, eo, ep, as, eq, er int32
	var es, bj, et, eu, ca, ev, ew, cb, cc, cd, ce, bk, ex, ey, at, ez int32
	var eA, bl, cf, eB, cg, au, s, eC, bm, bn, bo, eD, ch, av, bp, bq int32
	var eE, ci, cj, F, R, br, ck, cl, eF, cm, G, H, eG, eH, aw, eI int32
	var eJ, ax, eK, eL, eM, bs, eN, eO, cn, eP, eQ, co, cp, cq, cr, bt int32
	var eR, eS, ay, eT, eU, eV, eW, cs, S, bu, eX, ct, az, cu, cv, cw int32
	var cx, cy, aA, aB, aC, aD, eY, eZ, aE, e0, e1, aF, e2, e3, e4, bv int32
	var e5, e6, cz, e7, e8, cA, cB, cC, cD, bw, e9, fa, aG, fb, fc, bx int32
	var T, aH, U, V, fd, cE, aI, r, fe, cF, aJ, by, ff, cG, cH, I int32
	var W, bz, cI, cJ, fg, cK, J, K, fh, fi, aK, fj, fk, aL, fl, fm int32
	var fn, bA, fo, fp, cL, fq, fr, cM, cN, cO, cP, bB, fs, ft, aM, fu int32
	var fv, fw, fx, cQ, X, bC, fy, cR, aN, cS, cT, cU, cV, cW, aO, aP int32
	var aQ, aR, fz, fA, aS, fB, fC, aT, fD, fE, fF, bD, fG, fH, cX, fI int32
	var fJ, cY, cZ, c0, c1, bE, fK, fL, aU, fM, fN, c2, c3, Y, Z, aa int32
	var fO, c4, L, aV, fP, fQ, aW, fR, fS, aX, fT, fU, fV, bF, fW, fX int32
	var c5, fY, fZ, c6, c7, c8, c9, bG, f0, f1, aY, f2, f3, bH, bI, f4 int32
	var aZ, da, db, dc, dd, de, df, dg, ab, ac, ad, ae, af, ag, f5, dh int32
	var N, A, a0, f6, f7, a1, f8, f9, a2, ga, gb, gc, bJ, gd, ge, gf int32
	var gg, gh, di, dj, dk, bK, gi, gj, a3, gk, gl, bL, bM, gm, dl, gn int32
	var a4, gp, gq, a5, gr, gs, gt, bN, gu, gv, gw, gx, gy, dm, dn, do int32
	var gz, gA, bO, gB, gC, f, g, h, i, j, k, l, n, o, p, gD int32
	var gE, gF, gG, gH, gI, y, gJ, gK, gL int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dX, dZ, ee, ef, eu, ev, eO, eP, e6, e7, fp, fq, fH, fI, fX, fY
	_, _, _, _ = ge, gg, gv, gx
	u = 0
	dp = m.G1
	if dp == 2 {
		goto d
	}
	w = l0
	bP = u
	a6 = u
	a7 = u
	a8 = u
	a9 = u
	ba = u
	bb = u
	bc = u
	bd = u
e:
	dE = m.G1
	if dE == 2 {
		goto f
	}
	d = u
g:
	dL = m.G1
	if dL == 0 {
		goto h
	}
	ah = bP
i:
	dN = m.G1
	if dN == 0 {
		goto j
	}
	bQ = bc
	q = bd
k:
	bR = ah
	bS = a6
	bT = a7
	x = a8
	O = a9
	bU = ba
	t = bb
	e = bQ
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto m
	}
	B = bR
	C = bS
	ai = bT
	c = bU
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	aj = ai
p:
	dR = m.G1
	if dR == 0 {
		goto q
	}
	ak = aj
r:
	dT = m.G1
	bW = 0
	if base.B2i32(dT == bW)|base.B2i32(d == bW) != 0 {
		goto s
	}
	bf = O
t:
	dW = m.G1
	if dW == 0 {
		goto u
	}
	bY = ak
v:
	bZ = bY
	bg = bf
w:
	d1 = m.G1
	if d1 == 0 {
		goto x
	}
	al = bZ
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
A:
	P = al
	z = bg
B:
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	D = B
	am = C
D:
	d6 = m.G1
	if d6 == 0 {
		goto E
	}
	an = am
F:
	d8 = m.G1
	if d8 == 0 {
		goto G
	}
	ao = an
H:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	bh = ao
J:
	ed = m.G1
	if ed == 0 {
		goto K
	}
	b5 = bh
	b6 = P
L:
	b7 = b5
	bi = b6
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	ap = b7
O:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
Q:
	b8 = ap
	Q = bi
R:
	el = m.G1
	if el == 0 {
		goto S
	}
	E = D
	aq = b8
T:
	em = m.G1
	if em == 0 {
		goto U
	}
	ar = aq
V:
	eo = m.G1
	if eo == 0 {
		goto W
	}
	as = ar
X:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
	bj = as
Z:
	et = m.G1
	if et == 0 {
		goto aa
	}
	cc = bj
	cd = Q
ab:
	ce = cc
	bk = cd
ac:
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	at = ce
ae:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto af
	}
ag:
	bl = at
	cf = bk
ah:
	eB = m.G1
	if eB == 0 {
		goto ai
	}
	au = E
	s = cf
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	av = au
	bp = bl
	bq = x
al:
	eE = m.G1
	if eE == 0 {
		goto am
	}
	ci = av
	cj = bp
an:
	F = ci
	R = cj
	br = bq
	ck = z
	cl = t
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = m.G1
	if eF == 0 {
		goto ap
	}
	G = ck
	H = cl
aq:
	eG = m.G1
	if eG == 0 {
		goto ar
	}
	aw = br
as:
	eI = m.G1
	if eI == 0 {
		goto at
	}
	ax = aw
au:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 6) != 0 {
		goto av
	}
	bs = ax
aw:
	eN = m.G1
	if eN == 0 {
		goto ax
	}
	cp = bs
	cq = H
ay:
	cr = cp
	bt = cq
az:
	eR = m.G1
	if eR == 0 {
		goto aA
	}
	ay = cr
aB:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
aD:
	eV = m.G1
	if eV == 0 {
		goto aE
	}
	cs = ay
aF:
	S = cs
	bu = bt
aG:
	eX = m.G1
	if eX == 0 {
		goto aH
	}
	cv = F
	cw = R
	cx = G
aI:
	cy = cv
	aA = cw
	aB = S
	aC = cx
	aD = bu
aJ:
	eY = m.G1
	if eY == 0 {
		goto aK
	}
	aE = cy
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	aF = aE
aN:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	bv = aF
aP:
	e5 = m.G1
	if e5 == 0 {
		goto aQ
	}
	cB = bv
	cC = aA
aR:
	cD = cB
	bw = cC
aS:
	e9 = m.G1
	if e9 == 0 {
		goto aT
	}
	aG = cD
aU:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 9) != 0 {
		goto aV
	}
aW:
	bx = aG
	T = bw
	aH = aB
	U = aC
	V = aD
c:
	fd = m.G1
	if fd == 0 {
		goto aX
	}
	aI = bx
	r = s
aY:
	fe = m.G1
	if fe == 0 {
		goto aZ
	}
	aJ = aI
	by = aH
a0:
	ff = m.G1
	if ff == 0 {
		goto a1
	}
	cG = aJ
	cH = T
a2:
	I = cG
	W = cH
	bz = by
	cI = U
	cJ = V
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto a4
	}
	J = cI
	K = cJ
a5:
	fh = m.G1
	if fh == 0 {
		goto a6
	}
	aK = bz
a7:
	fj = m.G1
	if fj == 0 {
		goto a8
	}
	aL = aK
a9:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 10) != 0 {
		goto ba
	}
	bA = aL
bb:
	fo = m.G1
	if fo == 0 {
		goto bc
	}
	cN = bA
	cO = K
bd:
	cP = cN
	bB = cO
be:
	fs = m.G1
	if fs == 0 {
		goto bf
	}
	aM = cP
bg:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 11) != 0 {
		goto bh
	}
bi:
	fw = m.G1
	if fw == 0 {
		goto bj
	}
	cQ = aM
bk:
	X = cQ
	bC = bB
bl:
	fy = m.G1
	if fy == 0 {
		goto bm
	}
	cT = I
	cU = W
	cV = J
bn:
	cW = cT
	aO = cU
	aP = X
	aQ = cV
	aR = bC
bo:
	fz = m.G1
	if fz == 0 {
		goto bp
	}
	aS = cW
bq:
	fB = m.G1
	if fB == 0 {
		goto br
	}
	aT = aS
bs:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 12) != 0 {
		goto bt
	}
	bD = aT
bu:
	fG = m.G1
	if fG == 0 {
		goto bv
	}
	cZ = bD
	c0 = aO
bw:
	c1 = cZ
	bE = c0
bx:
	fK = m.G1
	if fK == 0 {
		goto by
	}
	aU = c1
bz:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 13) != 0 {
		goto bA
	}
bB:
	c2 = aU
	c3 = bE
	Y = aP
	Z = aQ
	aa = aR
bC:
	fO = m.G1
	if fO == 0 {
		goto bD
	}
	L = c2
	aV = c3
bE:
	fP = m.G1
	if fP == 0 {
		goto bF
	}
	aW = aV
bG:
	fR = m.G1
	if fR == 0 {
		goto bH
	}
	aX = aW
bI:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 14) != 0 {
		goto bJ
	}
	bF = aX
bK:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	c7 = bF
	c8 = r
bM:
	c9 = c7
	bG = c8
bN:
	f0 = m.G1
	if f0 == 0 {
		goto bO
	}
	aY = c9
bP:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 15) != 0 {
		goto bQ
	}
bR:
	bH = aY
	bI = bG
bS:
	f4 = m.G1
	if f4 == 0 {
		goto bT
	}
	dc = L
	dd = e
bU:
	de = dc
	df = bH
	dg = bI
	ab = Y
	ac = Z
	ad = c
	ae = aa
	af = dd
	ag = q
bV:
	f5 = m.G1
	if f5 == 0 {
		goto bW
	}
	N = de
	A = df
	a0 = dg
bX:
	f6 = m.G1
	if f6 == 0 {
		goto bY
	}
	a1 = a0
bZ:
	f8 = m.G1
	if f8 == 0 {
		goto b0
	}
	a2 = a1
b1:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 16) != 0 {
		goto b2
	}
	bJ = ac
b3:
	gd = m.G1
	if gd == 0 {
		goto b4
	}
	dj = a2
b5:
	dk = dj
	bK = bJ
b6:
	gi = m.G1
	if gi == 0 {
		goto b7
	}
	a3 = dk
b8:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 17) != 0 {
		goto b9
	}
ca:
	bL = a3
	bM = bK
cb:
	gm = m.G1
	if gm == 0 {
		goto cc
	}
	a4 = N
cd:
	gp = m.G1
	if gp == 0 {
		goto ce
	}
	a5 = a4
cf:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 18) != 0 {
		goto cg
	}
	bN = a5
ch:
	gu = m.G1
	if gu == 0 {
		goto ci
	}
	dn = bN
cj:
	do = dn
ck:
	gz = m.G1
	if gz == 0 {
		goto cl
	}
	bO = do
cm:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 19) != 0 {
		goto cn
	}
b:
	m.StepsLeft = b
	return
d:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 40
	dt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	dv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = du
	bP = dD
	a6 = dv
	a7 = dw
	a8 = dx
	a9 = dy
	ba = dz
	bb = dA
	bc = dB
	bd = dC
	goto e
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = p
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 40
	m.StepsLeft = b
	return
f:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	d = dK
	goto g
h:
	if w == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+52))
	ah = base.B2i32(dM <= 0)
	goto i
j:
	if ah != 0 {
		de = ah
		df = a6
		dg = a7
		ab = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		ag = bd
		goto bV
	}
	bQ = 0
	q = w + 80
	goto k
m:
	be = q + e*104
	bV = *(*int32)(unsafe.Add(a, uint32(be)+72))
	B = be + 72
	C = bV
	ai = base.B2i32(bV == 0)
	c = be
	goto n
o:
	if ai != 0 {
		P = ai
		z = O
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[18]))
	aj = base.B2i32(dQ == 0)
	goto p
q:
	if aj != 0 {
		bZ = aj
		bg = O
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, _consts[19]))
	ak = dS
	goto r
s:
	m.StepsLeft = b - 1
	dU = m.T0[ak].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		f = B
		g = C
		h = ak
		i = x
		j = O
		k = c
		l = t
		n = e
		o = q
		p = 0
		goto a
	}
	bf = dU
	goto t
u:
	dX = 18699368
	dY = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = dY - bf
	dZ = 18699404
	d0 = *(*int32)(unsafe.Add(a, _consts[21]))
	bX = d0 - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = bX
	bY = bX
	goto v
x:
	d2 = *(*int32)(unsafe.Add(a, _consts[22]))
	al = d2
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	d4 = m.G1
	if d4 == b0 {
		f = B
		g = C
		h = al
		i = x
		j = bg
		k = c
		l = t
		n = e
		o = q
		p = b0
		goto a
	}
	goto A
C:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = b2
	am = base.B2i32(b2 == b1)
	goto D
E:
	if am != 0 {
		b8 = am
		Q = P
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[18]))
	an = base.B2i32(d7 == 0)
	goto F
G:
	if an != 0 {
		b7 = an
		bi = P
		goto M
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[19]))
	ao = d9
	goto H
I:
	m.StepsLeft = b - 1
	eb = m.T0[ao].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		f = D
		g = ao
		h = P
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 2
		goto a
	}
	bh = eb
	goto J
K:
	ee = 18699368
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = b3 - bh
	ef = 18699404
	eg = *(*int32)(unsafe.Add(a, _consts[21]))
	b4 = eg - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = b4
	b5 = b4
	b6 = b3
	goto L
N:
	ei = *(*int32)(unsafe.Add(a, _consts[22]))
	ap = ei
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		f = D
		g = ap
		h = bi
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 3
		goto a
	}
	goto Q
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = b9
	aq = base.B2i32(b9 == 0)
	goto T
U:
	if aq != 0 {
		bl = aq
		cf = Q
		goto ah
	}
	en = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = base.B2i32(en == 0)
	goto V
W:
	if ar != 0 {
		ce = ar
		bk = Q
		goto ac
	}
	ep = *(*int32)(unsafe.Add(a, _consts[19]))
	as = ep
	goto X
Y:
	m.StepsLeft = b - 1
	er = m.T0[as].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = E
		g = as
		h = Q
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 4
		goto a
	}
	bj = er
	goto Z
aa:
	eu = 18699368
	ca = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = ca - bj
	ev = 18699404
	ew = *(*int32)(unsafe.Add(a, _consts[21]))
	cb = ew - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = cb
	cc = cb
	cd = ca
	goto ab
ad:
	ey = *(*int32)(unsafe.Add(a, _consts[22]))
	at = ey
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = E
		g = at
		h = bk
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 5
		goto a
	}
	goto ag
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = base.B2i32(cg == 0)
	s = cg
	goto aj
ak:
	if au != 0 {
		bx = au
		T = bl
		aH = x
		U = z
		V = t
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = 1
	bo = bm - bn
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	eD = base.B2i32(bn < bm)
	if bn < bm {
		bx = eD
		T = bo
		aH = x
		U = z
		V = t
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = base.B2i32(ch <= 0)
	bp = bo
	bq = ch
	goto al
am:
	if av != 0 {
		cy = av
		aA = bp
		aB = bq
		aC = z
		aD = t
		goto aJ
	}
	ci = s + 8
	cj = 0
	goto an
ap:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	G = cm
	H = base.B2i32(cm == 0)
	goto aq
ar:
	if H != 0 {
		S = br
		bu = H
		goto aG
	}
	eH = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = base.B2i32(eH == 0)
	goto as
at:
	if aw != 0 {
		cr = aw
		bt = H
		goto az
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[19]))
	ax = eJ
	goto au
av:
	m.StepsLeft = b - 1
	eL = m.T0[ax].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = F
		g = R
		h = s
		i = ax
		j = G
		k = c
		l = H
		n = e
		o = q
		p = 6
		goto a
	}
	bs = eL
	goto aw
ax:
	eO = 18699368
	cn = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = cn - bs
	eP = 18699404
	eQ = *(*int32)(unsafe.Add(a, _consts[21]))
	co = eQ - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = co
	cp = co
	cq = cn
	goto ay
aA:
	eS = *(*int32)(unsafe.Add(a, _consts[22]))
	ay = eS
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = F
		g = R
		h = s
		i = ay
		j = G
		k = c
		l = bt
		n = e
		o = q
		p = 7
		goto a
	}
	goto aD
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cs = eW
	goto aF
aH:
	ct = F + 4
	az = R + 1
	cu = base.B2i32(az < S)
	if az < S {
		F = ct
		R = az
		br = S
		ck = cu
		cl = bu
		goto ao
	}
	cv = ct
	cw = az
	cx = cu
	goto aI
aK:
	eZ = *(*int32)(unsafe.Add(a, _consts[18]))
	aE = base.B2i32(eZ == 0)
	goto aL
aM:
	if aE != 0 {
		cD = aE
		bw = aA
		goto aS
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[19]))
	aF = e1
	goto aN
aO:
	m.StepsLeft = b - 1
	e3 = m.T0[aF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		f = aF
		g = aA
		h = s
		i = aB
		j = aC
		k = c
		l = aD
		n = e
		o = q
		p = 8
		goto a
	}
	bv = e3
	goto aP
aQ:
	e6 = 18699368
	cz = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = cz - bv
	e7 = 18699404
	e8 = *(*int32)(unsafe.Add(a, _consts[21]))
	cA = e8 - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = cA
	cB = cA
	cC = cz
	goto aR
aT:
	fa = *(*int32)(unsafe.Add(a, _consts[22]))
	aG = fa
	goto aU
aV:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = aG
		g = bw
		h = s
		i = aB
		j = aC
		k = c
		l = aD
		n = e
		o = q
		p = 9
		goto a
	}
	goto aW
aX:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aI = base.B2i32(cE == 0)
	r = cE
	goto aY
aZ:
	if aI != 0 {
		c2 = aI
		c3 = T
		Y = aH
		Z = U
		aa = V
		goto bC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = base.B2i32(cF <= 0)
	by = cF
	goto a0
a1:
	if aJ != 0 {
		cW = aJ
		aO = T
		aP = by
		aQ = U
		aR = V
		goto bo
	}
	cG = r + 8
	cH = 0
	goto a2
a4:
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	J = cK
	K = base.B2i32(cK == 0)
	goto a5
a6:
	if K != 0 {
		X = bz
		bC = K
		goto bl
	}
	fi = *(*int32)(unsafe.Add(a, _consts[18]))
	aK = base.B2i32(fi == 0)
	goto a7
a8:
	if aK != 0 {
		cP = aK
		bB = K
		goto be
	}
	fk = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = fk
	goto a9
ba:
	m.StepsLeft = b - 1
	fm = m.T0[aL].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		f = I
		g = W
		h = r
		i = aL
		j = J
		k = c
		l = K
		n = e
		o = q
		p = 10
		goto a
	}
	bA = fm
	goto bb
bc:
	fp = 18699368
	cL = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = cL - bA
	fq = 18699404
	fr = *(*int32)(unsafe.Add(a, _consts[21]))
	cM = fr - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = cM
	cN = cM
	cO = cL
	goto bd
bf:
	ft = *(*int32)(unsafe.Add(a, _consts[22]))
	aM = ft
	goto bg
bh:
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		f = I
		g = W
		h = r
		i = aM
		j = J
		k = c
		l = bB
		n = e
		o = q
		p = 11
		goto a
	}
	goto bi
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = fx
	goto bk
bm:
	cR = I + 32
	aN = W + 1
	cS = base.B2i32(aN < X)
	if aN < X {
		I = cR
		W = aN
		bz = X
		cI = cS
		cJ = bC
		goto a3
	}
	cT = cR
	cU = aN
	cV = cS
	goto bn
bp:
	fA = *(*int32)(unsafe.Add(a, _consts[18]))
	aS = base.B2i32(fA == 0)
	goto bq
br:
	if aS != 0 {
		c1 = aS
		bE = aO
		goto bx
	}
	fC = *(*int32)(unsafe.Add(a, _consts[19]))
	aT = fC
	goto bs
bt:
	m.StepsLeft = b - 1
	fE = m.T0[aT].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		f = aT
		g = aO
		h = r
		i = aP
		j = aQ
		k = c
		l = aR
		n = e
		o = q
		p = 12
		goto a
	}
	bD = fE
	goto bu
bv:
	fH = 18699368
	cX = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = cX - bD
	fI = 18699404
	fJ = *(*int32)(unsafe.Add(a, _consts[21]))
	cY = fJ - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = cY
	cZ = cY
	c0 = cX
	goto bw
by:
	fL = *(*int32)(unsafe.Add(a, _consts[22]))
	aU = fL
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = aU
		g = bE
		h = r
		i = aP
		j = aQ
		k = c
		l = aR
		n = e
		o = q
		p = 13
		goto a
	}
	goto bB
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	L = c4
	aV = base.B2i32(c4 == 0)
	goto bE
bF:
	if aV != 0 {
		bH = aV
		bI = r
		goto bS
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[18]))
	aW = base.B2i32(fQ == 0)
	goto bG
bH:
	if aW != 0 {
		c9 = aW
		bG = r
		goto bN
	}
	fS = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = fS
	goto bI
bJ:
	m.StepsLeft = b - 1
	fU = m.T0[aX].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = L
		g = aX
		h = r
		i = Y
		j = Z
		k = c
		l = aa
		n = e
		o = q
		p = 14
		goto a
	}
	bF = fU
	goto bK
bL:
	fX = 18699368
	c5 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = c5 - bF
	fY = 18699404
	fZ = *(*int32)(unsafe.Add(a, _consts[21]))
	c6 = fZ - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = c6
	c7 = c6
	c8 = c5
	goto bM
bO:
	f1 = *(*int32)(unsafe.Add(a, _consts[22]))
	aY = f1
	goto bP
bQ:
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		f = L
		g = aY
		h = bG
		i = Y
		j = Z
		k = c
		l = aa
		n = e
		o = q
		p = 15
		goto a
	}
	goto bR
bT:
	base.MemoryFill(m, c, int32(0), int32(104))
	aZ = e + 1
	da = *(*int32)(unsafe.Add(a, uint32(w)+52))
	db = base.B2i32(aZ < da)
	if aZ < da {
		bR = db
		bS = bH
		bT = bI
		x = Y
		O = Z
		bU = c
		t = aa
		e = aZ
		goto l
	}
	dc = db
	dd = aZ
	goto bU
bW:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+32))
	N = w + 32
	A = dh
	a0 = base.B2i32(dh == 0)
	goto bX
bY:
	if a0 != 0 {
		bL = a0
		bM = ac
		goto cb
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[18]))
	a1 = base.B2i32(f7 == 0)
	goto bZ
b0:
	if a1 != 0 {
		dk = a1
		bK = ac
		goto b6
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[19]))
	a2 = f9
	goto b1
b2:
	m.StepsLeft = b - 1
	gb = m.T0[a2].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		f = N
		g = A
		h = a2
		i = ab
		j = ac
		k = ad
		l = ae
		n = af
		o = ag
		p = 16
		goto a
	}
	bJ = gb
	goto b3
b4:
	ge = 18699368
	gf = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = gf - bJ
	gg = 18699404
	gh = *(*int32)(unsafe.Add(a, _consts[21]))
	di = gh - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = di
	dj = di
	goto b5
b7:
	gj = *(*int32)(unsafe.Add(a, _consts[22]))
	a3 = gj
	goto b8
b9:
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = N
		g = A
		h = a3
		i = ab
		j = bK
		k = ad
		l = ae
		n = af
		o = ag
		p = 17
		goto a
	}
	goto ca
cc:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dl
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	gn = *(*int32)(unsafe.Add(a, _consts[18]))
	a4 = base.B2i32(gn == dl)
	goto cd
ce:
	if a4 != 0 {
		do = a4
		goto ck
	}
	gq = *(*int32)(unsafe.Add(a, _consts[19]))
	a5 = gq
	goto cf
cg:
	m.StepsLeft = b - 1
	gs = m.T0[a5].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		f = a5
		g = A
		h = bL
		i = ab
		j = bM
		k = ad
		l = ae
		n = af
		o = ag
		p = 18
		goto a
	}
	bN = gs
	goto ch
ci:
	gv = 18699368
	gw = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = gw - bN
	gx = 18699404
	gy = *(*int32)(unsafe.Add(a, _consts[21]))
	dm = gy - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = dm
	dn = dm
	goto cj
cl:
	gA = *(*int32)(unsafe.Add(a, _consts[22]))
	bO = gA
	goto cm
cn:
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bO
		g = A
		h = bL
		i = ab
		j = bM
		k = ad
		l = ae
		n = af
		o = ag
		p = 19
		goto a
	}
	goto b
	goto b
}
func Fn2899(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dG, dH, dI, dJ, dK, e, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, j, bY, bZ, b0, b1, b2, b3, E, b4, F, b5, dW, dX, dY int32
	var dZ, d0, d1, d2, l, d3, d4, b6, b7, aY, c, T, d5, aZ, a0, a1 int32
	var a2, ap, a3, b8, b9, ca, cb, cc, aq, a4, G, d6, d7, cd, d8, d9 int32
	var U, i, n, H, ar, I, ea, eb, as, ec, ed, ee, ef, V, W, eg int32
	var ce, eh, cf, ei, ej, a5, ek, cg, ch, el, em, a6, en, eo, ci, ep int32
	var X, eq, er, cj, ck, Y, es, a7, et, cl, o, a8, eu, ev, at, ew int32
	var ex, au, ey, ez, Z, eA, cm, eB, eC, eD, av, eE, cn, a9, eF, eG int32
	var eH, eI, aw, eJ, co, ba, eK, cp, cq, bb, bc, eL, cr, aa, eM, bd int32
	var cs, ct, cu, cv, cw, f, cx, cy, cz, eN, cA, be, bf, bg, ab, bh int32
	var ax, eO, eP, r, cB, cC, eQ, eR, eS, bi, bj, cD, bk, eT, cE, cF int32
	var ay, ac, az, p, ad, d, eU, cG, eV, eW, eX, J, K, ae, eY, cH int32
	var eZ, e0, e1, bl, e2, cI, bm, e3, e4, e5, af, e6, bn, ag, cJ, e7 int32
	var e8, e9, aA, fa, cK, fb, fc, fd, fe, ff, aB, fg, fh, fi, cL, cM int32
	var bo, fj, fk, fl, fm, fn, fo, fp, bp, fq, fr, ah, aC, fs, cN, ft int32
	var cO, fu, fv, bq, fw, cP, cQ, fx, fy, cR, fz, cS, cT, fA, cU, cV int32
	var fB, fC, fD, fE, fF, fG, aD, fH, fI, fJ, cW, fK, aE, fL, fM, br int32
	var bs, fN, cX, cY, aF, bt, aG, L, fO, fP, cZ, bu, fQ, fR, c0, aH int32
	var bv, bw, bx, c1, fS, fT, c2, aI, c3, fU, by, c4, fV, fW, fX, aJ int32
	var c5, fY, fZ, f0, bz, f1, c6, c7, f2, aK, c8, f3, f4, f5, bA, f6 int32
	var f7, ai, f8, f9, ga, gb, c9, gc, da, gd, db, ge, gf, bB, bC, gg int32
	var bD, gh, gi, s, t, u, v, w, x, y, z, gj, gk, gl, gm, gn int32
	var gp, g, gq, gr, gs int32
	var bE, gt, gu, gv, dc, bF, dd, de, df, bG, dg, dh, N, O, gw, aL int64
	var aj, bH, aM, aN, ak, di, dj, A, aO, bI, aP, aQ, gx, dk, bJ, dl int64
	var dm, B, bK, gy, q, al, bL, bM, bN, dn, do, bO, am, dp, dq, gz int64
	var dr, gA, aR, bP, ds, dt, bQ, bR, aS, du, P, aT, dv, dw, bS, bT int64
	var dx, dy, bU, bV, gB, bW, dz, Q, aU, dA, R, aV, dB, aW, S, aX int64
	var dC, k, bX, dD, dE, an, dF, ao, gC, gD, C, D int64
	_, _, _ = fP, fR, fT
	h = 0
	bE = 0
	dG = m.G1
	if dG == 2 {
		goto p
	}
	j = l0
	bY = h
	bZ = h
	b0 = h
	b1 = h
	b2 = h
	b3 = h
	E = h
	b4 = h
	F = h
	b5 = h
	dc = bE
	bF = bE
	dd = bE
q:
	dW = m.G1
	if dW == 2 {
		goto r
	}
	l = h
s:
	d3 = m.G1
	if d3 == 0 {
		goto t
	}
	aY = bY
	c = b0
	T = b5
	bG = dc
u:
	d5 = m.G1
	if d5 == 0 {
		goto v
	}
	U = aY
	i = bZ
	n = b1
	H = b2
	ar = b3
	I = b4
	aM = bG
	aN = bF
	ak = dd
w:
	ea = m.G1
	if ea == 0 {
		goto x
	}
	as = j
	A = aM
	aO = aN
y:
	ec = m.G1
	if ec == 0 {
		goto z
	}
	V = as
	W = U
A:
	eg = m.G1
	if V != 0 {
		goto B
	}
	ce = 1
C:
	if ce != 0 {
		goto D
	}
	ch = V
E:
	el = m.G1
	if el == 0 {
		goto F
	}
	a6 = ch
	aP = A
	aQ = aO
G:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(l == 1) != 0 {
		goto H
	}
	X = W
I:
	eq = m.G1
	if eq == 0 {
		goto J
	}
	cj = a6
	dk = aP
K:
	ck = cj
	Y = X
	bJ = dk
	dl = aQ
L:
	es = m.G1
	if es == 0 {
		goto M
	}
	o = ck
	a8 = Y
	B = bJ
	bK = dl
c:
	eu = m.G1
	if eu == 0 {
		goto N
	}
	at = a8
	q = bK
O:
	ew = m.G1
	if ew == 0 {
		goto P
	}
	au = at
Q:
	ey = m.G1
	if ey == 0 {
		goto R
	}
	Z = au
S:
	eA = m.G1
	if Z != 0 {
		goto T
	}
	cm = 1
U:
	if cm != 0 {
		goto V
	}
	a9 = Z
W:
	eF = m.G1
	if eF != 0 {
		goto X
	}
	al = q * 28
Y:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
	aw = a9
aa:
	eJ = m.G1
	if aw != 0 {
		goto ab
	}
	co = 1
ac:
	if co == 0 {
		cr = o
		aa = aw
		bN = al
		goto ad
	}
	ba = aw
	bL = al
ae:
	eK = m.G1
	if eK == 0 {
		goto af
	}
	cq = o
ag:
	bb = cq
	bc = ba
	bM = bL
d:
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	cr = bb
	aa = bc
	bN = bM
ad:
	eM = m.G1
	if eM == 0 {
		goto ai
	}
	cu = aa
	cv = i
	cw = n
	do = q
aj:
	f = cr
	cx = cu
	cy = cv
	cz = cw
	bO = bN
	am = do
ak:
	eN = m.G1
	if eN == 0 {
		goto al
	}
	ay = cx
	ac = cy
	az = cz
	p = H
	ad = E
	d = F
	bQ = bO
	bR = am
am:
	eU = m.G1
	if eU == 0 {
		goto an
	}
	J = ay
	K = ac
	ae = az
	P = bQ
	aT = bR
ao:
	eY = m.G1
	if ae != 0 {
		goto ap
	}
	cH = 1
aq:
	if cH != 0 {
		goto ar
	}
	bm = ae
as:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(l == 5) != 0 {
		goto at
	}
	af = K
au:
	e6 = m.G1
	if e6 == 0 {
		goto av
	}
aw:
	bn = J
	ag = af
	cJ = bm
	dv = P
	dw = aT
ax:
	e7 = m.G1
	if e7 == 0 {
		goto ay
	}
	aA = bn
	bU = dv
	bV = dw
az:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(l == 6) != 0 {
		goto aA
	}
	aE = ag
aB:
	fL = m.G1
	if fL == 0 {
		goto aC
	}
aD:
	br = aA
	bs = aE
e:
	fN = m.G1
	if fN == 0 {
		goto aE
	}
	bB = br
	bC = bs
f:
	gg = m.G1
	if gg == 0 {
		goto aF
	}
	bD = bC
g:
	gh = m.G1
	if gh == 0 {
		goto aG
	}
a:
	gi = m.G1
	if gi == 0 {
		goto aH
	}
aI:
	m.StepsLeft = b
	return
p:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 68
	dK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gt = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gv = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+64))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = dL
	bY = dV
	bZ = dM
	b0 = dN
	b1 = dO
	b2 = dP
	b3 = dQ
	E = dR
	b4 = dS
	F = dT
	b5 = dU
	dc = gt
	bF = gu
	dd = gv
	goto q
b:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = z
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = T
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 68
	m.StepsLeft = b
	return
r:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	l = d2
	goto s
t:
	d4 = m.G0
	b6 = d4 - 16
	m.G0 = b6
	de = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = de
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	df = *(*int64)(unsafe.Add(a, uint32(b7)+32))
	aY = base.B2i32(df <= de)
	c = b7
	T = b6
	bG = df
	goto u
v:
	if aY == 0 {
		goto aJ
	}
aK:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(d6)
	goto a
aL:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(d7)
	*(*int64)(unsafe.Add(a, uint32(j))) = aj
	cd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+68))
	U = base.B2i32(G != 1)
	i = cd
	n = aq
	H = a4
	ar = G
	I = d9
	aM = bH
	aN = aL
	ak = aj
	goto w
aJ:
	aZ = 0
	a0 = aZ
	a1 = c + 56
	a2 = aZ
	ap = aZ
	dg = bG
	dh = bF
	N = int64(-9223372036854775807 - 1)
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if b8 != 0 {
		aq = a2
		a4 = b8
		G = ap
		aL = dh
		aj = N
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(a3)))
	b9 = 0
	ca = base.B2i32(ap == b9)
	if ca == b9 {
		goto aN
	}
	cc = ca
aO:
	gw = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gw
	aq = a0
	a4 = cc
	G = 1
	aL = O
	aj = O
h:
	bH = dg - 1
	if bH != 0 {
		a0 = a0 + 1
		a1 = a1 + 4
		a2 = aq
		ap = G
		dg = bH
		dh = aL
		N = aj
		goto aM
	}
	if G != 0 {
		goto aL
	}
	goto aK
aP:
	aq = a2
	a4 = cb
	G = ap + base.B2i32(O == N)
	aL = O
	aj = N
	goto h
aN:
	cb = base.B2i32(N <= O)
	if N <= O {
		goto aP
	}
	cc = cb
	goto aO
x:
	if U != 0 {
		o = j
		a8 = U
		B = aM
		bK = aN
		goto c
	}
	if I != 0 {
		o = j
		a8 = U
		B = aM
		bK = aN
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if eb != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(c)))
	as = base.B2i32(di == dj)
	A = di
	aO = dj
	goto y
z:
	if as != 0 {
		ee = *(*int32)(unsafe.Add(a, uint32(c)+16))
		ef = *(*int32)(unsafe.Add(a, _consts[36]))
		V = ef
		W = ee
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = as
	Y = ed
	bJ = A
	dl = aO
	goto L
B:
	ce = eg
	goto C
D:
	eh = m.G1
	cf = 0
	if base.B2i32(eh == cf)|base.B2i32(l == cf) != 0 {
		goto aQ
	}
	a5 = V
aR:
	ek = m.G1
	if a5 != 0 {
		goto aS
	}
	cg = 1
aT:
	if cg == 0 {
		bD = i
		goto g
	}
	ch = a5
	goto E
aQ:
	m.StepsLeft = b - 1
	ei = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		s = V
		t = W
		u = i
		v = n
		w = H
		x = E
		y = F
		C = A
		D = aO
		z = 0
		goto b
	}
	a5 = ei
	goto aR
aS:
	cg = ek
	goto aT
F:
	em = base.B2i32(A == 0)
	if A == 0 {
		goto aU
	}
	bI = A << 1
aV:
	a6 = em
	aP = bI
	aQ = bI * 24
	goto G
aU:
	bI = 64
	goto aV
H:
	m.StepsLeft = b - 1
	eo = Fn1672(m, W, aQ)
	a = m.M
	b = m.StepsLeft
	ci = 1
	ep = m.G1
	if ep == ci {
		s = a6
		t = W
		u = i
		v = n
		w = H
		x = E
		y = F
		C = aP
		D = aQ
		z = ci
		goto b
	}
	X = eo
	goto I
J:
	er = base.B2i32(X == 0)
	if X == 0 {
		bD = i
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	gx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cj = er
	dk = gx
	goto K
M:
	a7 = 24
	*(*int64)(unsafe.Add(a, uint32(Y+base.I32_wrap_i64(bJ)*a7))) = ak
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(Y+et*a7)+8)) = -1
	dm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dm + 1
	cl = Y + base.I32_wrap_i64(dm)*a7
	*(*int32)(unsafe.Add(a, uint32(cl)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(cl)+16)) = n
	goto a
N:
	if ar < 2 {
		goto a
	}
	if I == 1 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	gy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+48))
	at = ev
	q = gy
	goto O
P:
	if at != 0 {
		f = o
		cx = at
		cy = i
		cz = n
		bO = B
		am = q
		goto ak
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+44))
	au = ex
	goto Q
R:
	if au != 0 {
		bb = o
		bc = au
		bM = B
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = ez
	goto S
T:
	cm = eA
	goto U
V:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 2) != 0 {
		goto aW
	}
	av = Z
aX:
	eE = m.G1
	if av != 0 {
		goto aY
	}
	cn = 1
aZ:
	if cn == 0 {
		ba = av
		bL = B
		goto ae
	}
	a9 = av
	goto W
aW:
	m.StepsLeft = b - 1
	eC = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		s = o
		t = Z
		u = i
		v = n
		w = H
		x = E
		y = F
		C = B
		D = q
		z = 2
		goto b
	}
	av = eC
	goto aX
aY:
	cn = eE
	goto aZ
X:
	al = B
	goto Y
Z:
	m.StepsLeft = b - 1
	eH = Fn1669(m, al)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		s = o
		t = a9
		u = i
		v = n
		w = H
		x = E
		y = F
		C = al
		D = q
		z = 3
		goto b
	}
	aw = eH
	goto aa
ab:
	co = eJ
	goto ac
af:
	cp = base.B2i32(q <= 0)
	if q <= 0 {
		bb = cp
		bc = ba
		bM = bL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 7
	cq = cp
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto a
ai:
	bd = base.I32_wrap_i64(bN)
	if bd != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	dn = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cs = base.I32_wrap_i64(dn) * 24
	ct = cs + aa
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ct
	cu = ct
	cv = bd
	cw = cs
	do = dn
	goto aj
a0:
	base.MemoryFill(m, aa, int32(0), bd)
	goto a1
al:
	if am <= 0 {
		goto a2
	}
	be = 0
	bf = be
	bg = c + 56
	ab = be
	bh = be
	dp = 0
	dq = am
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bg)))
	gz = *(*int64)(unsafe.Add(a, uint32(ax)))
	if ak == gz {
		goto a4
	}
	bi = ab
	bj = bh
	aR = dq
a5:
	bP = dp + 1
	if bP < aR {
		bf = bf + 1
		bg = bg + 4
		ab = bi
		bh = bj
		dp = bP
		dq = aR
		goto a3
	}
	cD = bi
	bk = bj
	ds = bP
	dt = aR
a6:
	eT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cE = eT + (bk + ar*10)
	cF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ay = cE
	ac = cF
	az = base.B2i32(uint32(cE) <= uint32(cF))
	p = cD
	ad = bk
	d = f + 32
	bQ = ds
	bR = dt
	goto am
a2:
	cA = 0
	cD = cA
	bk = cA
	ds = bO
	dt = am
	goto a6
a4:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eO+ab<<2))) = bf
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = eP + ab*24
	cB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cC
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dr
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dr
	m.StepsLeft = b - 1
	eQ = Fn2908(m, cB, cC, r+8, r+16)
	a = m.M
	b = m.StepsLeft
	if eQ != 0 {
		goto a7
	}
a8:
	eS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	gA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bi = ab + 1
	bj = bh + eS
	aR = gA
	goto a5
a7:
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(eR)
	goto a8
an:
	if az != 0 {
		bn = ay
		ag = ac
		cJ = az
		dv = bQ
		dw = bR
		goto ax
	}
	if ac != 0 {
		goto a9
	}
	cG = 64
ba:
	eV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = base.I64_extend_i32_s(cG)
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = aS << 1
	if uint64(aS) < uint64(base.I64_extend_i32_u(ay)) {
		aS = du
		goto bb
	}
	eW = *(*int32)(unsafe.Add(a, _consts[36]))
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	J = eV
	K = eX
	ae = eW
	P = aS
	aT = du
	goto ao
a9:
	cG = ac
	goto ba
ap:
	cH = eY
	goto aq
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(l == 4) != 0 {
		goto bc
	}
	bl = ae
bd:
	e2 = m.G1
	if bl != 0 {
		goto be
	}
	cI = 1
bf:
	if cI == 0 {
		bB = J
		bC = K
		goto f
	}
	bm = bl
	goto as
bc:
	m.StepsLeft = b - 1
	e0 = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		s = f
		t = J
		u = K
		v = ae
		w = p
		x = ad
		y = d
		C = P
		D = aT
		z = 4
		goto b
	}
	bl = e0
	goto bd
be:
	cI = e2
	goto bf
at:
	m.StepsLeft = b - 1
	e4 = Fn1672(m, K, P)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		s = f
		t = J
		u = K
		v = bm
		w = p
		x = ad
		y = d
		C = P
		D = aT
		z = 5
		goto b
	}
	af = e4
	goto au
av:
	if af == 0 {
		bB = J
		bC = af
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = af
	*(*uint32)(unsafe.Add(a, uint32(f)+40)) = uint32(P)
	goto aw
ay:
	if I != 0 {
		br = bn
		bs = ag
		goto e
	}
	bS = *(*int64)(unsafe.Add(a, uint32(c)))
	bT = base.I64_extend_i32_s(ad)
	dx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e8 = base.B2i32(bT+dx <= bS)
	if bT+dx <= bS {
		br = e8
		bs = ag
		goto e
	}
	dy = bS + bT
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = e9
	bU = dy
	bV = dy * 48
	goto az
aA:
	cK = 0
	fb = m.G1
	if fb == 2 {
		goto bg
	}
	cL = cK
	cM = cK
	bo = aA
	bW = bV
bh:
	fj = m.G1
	if fj == 2 {
		goto bi
	}
	bp = h
bj:
	fq = m.G1
	if fq == 0 {
		goto bk
	}
	ah = cL
	aC = cM
bl:
	fs = m.G1
	if ah != 0 {
		goto bm
	}
	cN = 1
bn:
	if cN != 0 {
		goto bo
	}
	cQ = ah
bp:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(bp == 1) != 0 {
		goto bq
	}
	cS = aC
br:
	cT = cS
bs:
	fA = m.G1
	if fA == 0 {
		cW = cT
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fK = m.G1
	if fK == 1 {
		s = f
		t = aA
		u = ag
		v = cJ
		w = p
		x = ad
		y = d
		C = bU
		D = bV
		z = 6
		goto b
	}
	aE = cW
	goto aB
bg:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 20
	ff = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(aB)))
	fh = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	gB = *(*int64)(unsafe.Add(a, uint32(aB)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	cL = fi
	cM = fh
	bo = fg
	bW = gB
	goto bh
j:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = cV
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = aC
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 20
	cW = 0
	goto i
bi:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bp = fp
	goto bj
bk:
	fr = *(*int32)(unsafe.Add(a, _consts[36]))
	ah = fr
	aC = 0
	goto bl
bm:
	cN = fs
	goto bn
bo:
	ft = m.G1
	cO = 0
	if base.B2i32(ft == cO)|base.B2i32(bp == cO) != 0 {
		goto bt
	}
	bq = ah
bu:
	fw = m.G1
	if bq != 0 {
		goto bv
	}
	cP = 1
bw:
	if cP == 0 {
		cT = aC
		goto bs
	}
	cQ = bq
	goto bp
bt:
	m.StepsLeft = b - 1
	fu = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		cU = ah
		cV = 0
		goto j
	}
	bq = fu
	goto bu
bv:
	cP = fw
	goto bw
bq:
	m.StepsLeft = b - 1
	fy = Fn1672(m, bo, bW)
	a = m.M
	b = m.StepsLeft
	cR = 1
	fz = m.G1
	if fz == cR {
		cU = cQ
		cV = cR
		goto j
	}
	cS = fy
	goto br
aC:
	if aE != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
		*(*int64)(unsafe.Add(a, uint32(c))) = bU << 1
		goto aD
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(fM)+44)) = 7
	goto a
aE:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cX
	if p <= cX {
		goto k
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aF = 0
	dz = 9223372036854775807
	if p != 1 {
		goto bx
	}
	bw = aF
	bx = aF
	S = dz
by:
	c1 = cY + bx*24
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+13)))
	if fS != 0 {
		aI = bw
		k = S
		goto m
	}
	aX = *(*int64)(unsafe.Add(a, uint32(c1)+16))
	fT = base.B2i32(aX < S)
	if aX < S {
		goto bz
	}
	dC = S
bA:
	if aX < S {
		goto bB
	}
	c2 = bw
bC:
	aI = c2
	k = dC
m:
	if k == 9223372036854775807 {
		goto k
	}
	c3 = T + 8
	bX = *(*int64)(unsafe.Add(a, uint32(c3)))
	if bX <= k {
		goto bD
	}
bE:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ai = f7 + aI*24
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	ga = Fn2908(m, f8, f9, ai+8, ai+16)
	a = m.M
	b = m.StepsLeft
	if ga != 0 {
		goto bF
	}
bG:
	if I != 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = 24
	*(*int64)(unsafe.Add(a, uint32(c9+gc*da)+8)) = k
	gd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = c9 + gd*da
	*(*int64)(unsafe.Add(a, uint32(db))) = ak
	ge = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gf = *(*int32)(unsafe.Add(a, uint32(ge+aI<<2)))
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = gf
	gC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gC + 1
	goto l
k:
	gD = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gD
	goto a
bx:
	bt = aF
	aG = aF
	L = cY + 40
	Q = dz
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(L-27))))
	if fO == 0 {
		goto bI
	}
	bu = bt
	R = Q
bJ:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(L-3))))
	if fQ == 0 {
		goto bK
	}
	aH = bu
	aW = R
bL:
	bv = aG + 2
	if p&2147483646 != bv {
		bt = aH
		aG = bv
		L = L + 48
		Q = aW
		goto bH
	}
	if p&1 == 0 {
		aI = aH
		k = aW
		goto m
	}
	bw = aH
	bx = bv
	S = aW
	goto by
bI:
	aU = *(*int64)(unsafe.Add(a, uint32(L-24)))
	fP = base.B2i32(aU < Q)
	if aU < Q {
		goto bM
	}
	cZ = bt
bN:
	if aU < Q {
		goto bO
	}
	dA = Q
bP:
	bu = cZ
	R = dA
	goto bJ
bM:
	cZ = aG
	goto bN
bO:
	dA = aU
	goto bP
bK:
	aV = *(*int64)(unsafe.Add(a, uint32(L)))
	fR = base.B2i32(aV < R)
	if aV < R {
		goto bQ
	}
	c0 = bu
bR:
	if aV < R {
		goto bS
	}
	dB = R
bT:
	aH = c0
	aW = dB
	goto bL
bQ:
	c0 = aG + 1
	goto bR
bS:
	dB = aV
	goto bT
bz:
	dC = aX
	goto bA
bB:
	c2 = bx
	goto bC
bD:
	dD = 9223372032559808512
	dE = k & dD
	if dE == bX&dD {
		goto bU
	}
	by = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c4 + by
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c4+fV))) = uint8(by)
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = fW + fX
	an = k >> 32
	if uint64(an) <= 127 {
		goto bV
	}
	if uint64(an) <= 16383 {
		goto bW
	}
	m.StepsLeft = b - 1
	f0 = Fn2080(m, aJ, an)
	a = m.M
	b = m.StepsLeft
	bz = f0
n:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = f1 + bz
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c6
	c7 = c6
	dF = dE
bX:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = f2 + c7
	ao = k - dF + 2
	if uint64(ao) <= 127 {
		goto bY
	}
	if uint64(ao) <= 16383 {
		goto bZ
	}
	m.StepsLeft = b - 1
	f5 = Fn2080(m, aK, ao)
	a = m.M
	b = m.StepsLeft
	bA = f5
o:
	*(*int64)(unsafe.Add(a, uint32(c3))) = k
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f6 + bA
	goto bE
bU:
	fU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = fU
	dF = bX
	goto bX
bV:
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(an)
	bz = by
	goto n
bW:
	c5 = base.I32_wrap_i64(an)
	fY = c5 & 127
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(fY)
	fZ = int32(uint32(c5)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fZ)
	bz = 2
	goto n
bY:
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(ao)
	bA = 1
	goto o
bZ:
	c8 = base.I32_wrap_i64(ao)
	f3 = c8 & 127
	*(*uint8)(unsafe.Add(a, uint32(aK)+1)) = uint8(f3)
	f4 = int32(uint32(c8)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(f4)
	bA = 2
	goto o
bF:
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+13)) = uint8(gb)
	goto bG
aF:
	*(*int32)(unsafe.Add(a, uint32(bB)+44)) = 7
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(bD)+44)) = 7
	goto a
aH:
	m.G0 = T + 16
	goto aI
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, ky, kz, kA, kB, kC, G, kD, kE, kF, kG, kH, kI, kJ, kK, kL int32
	var kM, c, aN, dT, hM, hN, hO, dU, dV, dW, r, kN, kO, kP, kQ, kR int32
	var kS, kT, d, kU, hP, hQ, dX, dY, dZ, kV, d0, e, d1, O, d2, br int32
	var P, v, kW, d3, hR, hS, bs, hT, d4, aO, kX, hU, kY, kZ, bt, hV int32
	var hW, hX, k0, hY, hZ, h0, h1, d5, aP, aF, k1, k2, h2, k3, k4, h3 int32
	var bu, h4, h5, h6, h7, k5, f, h8, h9, k6, ia, k7, ib, Y, B, x int32
	var bv, k8, ic, bw, id, aQ, k9, d6, la, lb, lc, ld, le, bx, lf, lg int32
	var lh, li, aR, by, d7, d8, lj, lk, ll, lm, ln, lo, lp, bz, lq, ie int32
	var lr, ls, ae, lt, bA, lu, ig, ih, d9, lv, lw, ii, lx, ea, ly, eb int32
	var lz, lA, lB, ec, ed, ee, ef, lC, lD, lE, lF, lG, lH, bB, lI, lJ int32
	var lK, eg, lL, bC, lM, ij, bD, bE, lN, eh, lO, lP, lQ, lR, lS, bF int32
	var lT, lU, lV, lW, aS, bG, ei, ej, lX, lY, lZ, l3, l4, l5, l6, bH int32
	var l7, ik, l8, l9, af, ma, bI, mb, il, im, ek, mc, md, in, me, el int32
	var mf, em, mg, mh, mi, en, eo, ep, eq, mj, mk, ml, mm, mn, mo, bJ int32
	var mp, mq, mr, er, ms, bK, mt, io, ip, es, et, mu, iq, ir, mv, Q int32
	var z, C, aG, mw, eu, is, mx, ev, my, mz, mA, mB, mC, bL, mD, mE int32
	var mF, mG, aT, bM, ew, ex, mH, mI, mJ, mK, mL, mM, mN, bN, mO, it int32
	var mP, mQ, ag, mR, bO, mS, iu, iv, ey, mT, mU, iw, mV, ez, mW, eA int32
	var mX, mY, mZ, eB, eC, eD, eE, m0, m1, m2, m3, m4, m5, bP, m6, m7 int32
	var m8, eF, m9, bQ, na, ix, bR, bS, nb, eG, nc, nd, ne, nf, ng, bT int32
	var nh, ni, nj, nk, aU, bU, eH, eI, nl, nm, nn, no, np, nq, nr, bV int32
	var ns, iy, nt, nu, ah, nv, bW, nw, iz, iA, eJ, nx, ny, iB, nz, eK int32
	var nA, eL, nB, nC, nD, eM, eN, eO, eP, nE, nF, nG, nH, nI, nJ, bX int32
	var nK, nL, nM, eQ, nN, bY, nO, iC, iD, eR, aH, nP, iE, nQ, ai, Z int32
	var bZ, nR, iF, eS, b0, nS, eT, nT, nU, nV, nW, nX, b1, nY, nZ, n0 int32
	var n1, aV, b2, eU, eV, n2, n3, n4, n5, n6, n7, n8, b3, n9, iG, oa int32
	var ob, aj, oc, b4, od, iH, iI, eW, oe, of, iJ, og, eX, oh, eY, oi int32
	var oj, ok, eZ, e0, e1, e2, ol, om, on, oo, op, oq, b5, or, os, ot int32
	var e3, ou, b6, iK, ov, b7, e4, ow, e5, ox, oy, oz, oA, oB, b8, oC int32
	var oD, oE, oF, aW, b9, e6, e7, oG, oH, oI, oJ, oK, oL, oM, ca, oN int32
	var iL, oO, oP, ak, oQ, cb, oR, iM, iN, e8, oS, oT, iO, oU, e9, oV int32
	var fa, oW, oX, oY, fb, fc, fd, fe, oZ, o0, o1, o2, o3, o4, cc, o5 int32
	var o6, o7, ff, o8, fg, o9, iP, cd, ce, cf, pa, iQ, cg, ch, H, ci int32
	var cj, pb, iR, iS, pc, R, s, D, aI, pd, fh, iT, pe, fi, pf, pg int32
	var ph, pi, pj, ck, pk, pl, pm, pn, aX, cl, fj, fk, po, pp, pq, pr int32
	var ps, pt, pu, cm, pv, iU, pw, px, al, py, cn, pz, iV, iW, fl, pA int32
	var pB, iX, pC, fm, pD, fn, pE, pF, pG, fo, fp, fq, fr, pH, pI, pJ int32
	var pK, pL, pM, co, pN, pO, pP, fs, pQ, cp, pR, iY, cq, cr, pS, ft int32
	var pT, pU, pV, pW, pX, cs, pY, pZ, p0, p1, aY, ct, fu, fv, p2, p3 int32
	var p4, p5, p6, p7, p8, cu, p9, iZ, qa, qb, am, qc, cv, qd, i0, i1 int32
	var fw, qe, qf, i2, qg, fx, qh, fy, qi, qj, qk, fz, fA, fB, fC, ql int32
	var qm, qn, qo, qp, qq, cw, qr, qs, qt, fD, qu, cx, qv, i3, i4, fE int32
	var an, qw, i5, qx, ao, S, cy, qy, i6, fF, qz, i7, cz, qA, fG, qB int32
	var qC, qD, qE, qF, cA, qG, qH, qI, qJ, aZ, cB, fH, fI, qK, qL, qM int32
	var qN, qO, qP, qQ, cC, qR, i8, qS, qT, ap, qU, cD, qV, i9, ja, fJ int32
	var qW, qX, jb, qY, fK, qZ, fL, q0, q1, q2, fM, fN, fO, fP, q3, q4 int32
	var q5, q6, q7, q8, cE, q9, ra, rb, fQ, rc, cF, rd, re, jc, cG, fR int32
	var rf, fS, rg, rh, ri, rj, rk, cH, rl, rm, rn, ro, a0, cI, fT, fU int32
	var rp, rq, rr, rs, rt, ru, rv, cJ, rw, jd, rx, ry, aq, rz, cK, rA int32
	var je, jf, fV, rB, rC, jg, rD, fW, rE, fX, rF, rG, rH, fY, fZ, f0 int32
	var f1, rI, rJ, rK, rL, rM, rN, cL, rO, rP, rQ, f2, rR, f3, rS, jh int32
	var ji, jj, jk, I, J, E, K, L, rT, jl, jm, jn, t, F, aa, f4 int32
	var T, f5, rU, jo, ar, cM, rV, jp, cN, jq, a1, rW, f6, rX, rY, rZ int32
	var r0, r1, cO, r2, r3, r4, r5, a2, cP, f7, f8, r6, r7, r8, r9, sa int32
	var sb, sc, cQ, sd, jr, se, sf, as, sg, cR, sh, js, jt, f9, si, sj int32
	var ju, sk, ga, sl, gb, sm, sn, so, gc, gd, ge, gf, sp, sq, sr, ss int32
	var st, su, cS, sv, sw, sx, gg, sy, cT, sz, jv, cU, cV, sA, gh, sB int32
	var sC, sD, sE, sF, cW, sG, sH, sI, sJ, a3, cX, gi, gj, sK, sL, sM int32
	var sN, sO, sP, sQ, cY, sR, jw, sS, sT, at, sU, cZ, sV, jx, jy, gk int32
	var sW, sX, jz, sY, gl, sZ, gm, s0, s1, s2, gn, gp, gq, gr, s3, s4 int32
	var s5, s6, s7, s8, c0, s9, ta, tb, gs, tc, c1, td, jA, jB, gt, gu int32
	var y, jC, A, jD, te, tf, ab, c2, tg, jE, c3, jF, a4, th, gv, ti int32
	var tj, tk, tl, tm, c4, tn, to, tp, tq, a5, c5, gw, gx, tr, ts, tt int32
	var tu, tv, tw, tx, c6, ty, jG, tz, tA, au, tB, c7, tC, jH, jI, gy int32
	var tD, tE, jJ, tF, gz, tG, gA, tH, tI, tJ, gB, gC, gD, gE, tK, tL int32
	var tM, tN, tO, tP, c8, tQ, tR, tS, gF, tT, c9, tU, jK, da, db, tV int32
	var gG, tW, tX, tY, tZ, t0, dc, t1, t2, t3, t4, a6, dd, gH, gI, t5 int32
	var t6, t7, t8, t9, ua, ub, de, uc, jL, ud, ue, av, uf, df, ug, jM int32
	var jN, gJ, uh, ui, jO, uj, gK, uk, gL, ul, um, un, gM, gN, gO, gP int32
	var uo, up, uq, ur, us, ut, dg, uu, uv, uw, gQ, ux, dh, uy, jP, jQ int32
	var gR, aw, uz, jR, a7, a8, uA, jS, di, dj, ac, uB, dk, uC, uD, jT int32
	var uE, aJ, jU, jV, jW, a9, ba, bb, bc, uF, bd, be, bf, bg, uG, gS int32
	var gT, bh, gU, U, gV, gW, gX, uH, jX, uI, jY, jZ, j0, j1, dl, j2 int32
	var gY, ax, j3, j4, ay, uJ, uK, uL, j5, j6, aK, w, dm, ad, u, az int32
	var uM, uN, bi, uO, gZ, uP, uQ, uR, uS, uT, dn, uU, uV, uW, uX, bj int32
	var do, g0, g1, uY, uZ, u0, u1, u2, u3, u4, dp, u5, j7, u6, u7, aA int32
	var u8, dq, u9, j8, j9, g2, va, vb, ka, vc, g3, vd, g4, ve, vf, vg int32
	var g5, g6, g7, g8, vh, vi, vj, vk, vl, vm, dr, vn, vo, vp, g9, vq int32
	var ds, vr, vs, kb, dt, vt, du, vu, ha, vv, vw, vx, vy, vz, dv, vA int32
	var vB, vC, vD, bk, dw, hb, hc, vE, vF, vG, vH, vI, vJ, vK, dx, vL int32
	var kc, vM, vN, aB, vO, dy, vP, kd, ke, hd, vQ, vR, kf, vS, he, vT int32
	var hf, vU, vV, vW, hg, hh, hi, hj, vX, vY, vZ, v0, v1, v2, dz, v3 int32
	var v4, v5, hk, v6, dA, v7, v8, kg, hl, hm, V, kh, ki, kj, v9, kk int32
	var wa, aL, W, aM, wb, hn, kl, wc, ho, wd, we, wf, wg, wh, dB, wi int32
	var wj, wk, wl, bl, dC, hp, hq, wm, wn, wo, wp, wq, wr, ws, dD, wt int32
	var km, wu, wv, aC, ww, dE, wx, kn, ko, hr, wy, wz, kp, wA, hs, wB int32
	var ht, wC, wD, wE, hu, hv, hw, hx, wF, wG, wH, wI, wJ, wK, dF, wL int32
	var wM, wN, hy, wO, dG, wP, kq, dH, dI, wQ, hz, wR, wS, wT, wU, wV int32
	var dJ, wW, wX, wY, wZ, bm, dK, hA, hB, w0, w1, w2, w3, w4, w5, w6 int32
	var dL, w7, kr, w8, w9, aD, xa, dM, xb, ks, kt, hC, xc, xd, ku, xe int32
	var hD, xf, hE, xg, xh, xi, hF, hG, hH, hI, xj, xk, xl, xm, xn, xo int32
	var dN, xp, xq, xr, hJ, xs, dO, xt, kv, kw, dP, dQ, xu, dR, bn, bo int32
	var xv, hK, dS, kx, aE, bp, bq, xw, hL, xx, g, h, i, j, k, l int32
	var n, o, p, q, xy, xz, xA, xB, xC, xD, N, xE, xF, xG int32
	var xH, xI, xJ, xK, xL, xM int64
	X = 0
	ky = m.G1
	if ky == 2 {
		goto ac
	}
	c = l0
	aN = l1
	dT = l2
	hM = X
	hN = X
	hO = X
	dU = X
	dV = X
	dW = X
	r = X
ad:
	kN = m.G1
	if kN == 2 {
		goto ae
	}
	d = X
af:
	kU = m.G1
	if kU == 0 {
		goto ag
	}
	dX = hM
	dY = hN
	dZ = hO
ah:
	kV = m.G1
	if kV|dZ == 0 {
		goto ai
	}
	d0 = aN
	e = dT
	d1 = dX
	O = dY
	d2 = dZ
	br = dU
	P = dV
	v = dW
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto ak
	}
	hS = d0
	bs = d1
	hT = d2
al:
	d4 = hS
	aO = hT
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = m.G1
	hU = 0
	if base.B2i32(kX == hU)|base.B2i32(d == hU) != 0 {
		goto an
	}
ao:
	kZ = m.G1
	if kZ == 0 {
		goto ap
	}
	hW = d4
	hX = aO
aq:
	k0 = m.G1
	if k0 == 0 {
		goto ar
	}
	hZ = hW
	h0 = bs
	h1 = hX
as:
	d5 = hZ
	aP = h0
	aF = h1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = m.G1
	if k1 == 0 {
		goto au
	}
av:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(d == 1) != 0 {
		goto aw
	}
ax:
	k4 = m.G1
	if k4 == 0 {
		goto ay
	}
	h5 = d5
	h6 = aP
	h7 = aF
az:
	k5 = m.G1
	if k5 == 0 {
		goto c
	}
	f = h5
	h8 = h6
	h9 = h7
aA:
	k6 = m.G1
	if k6 == 0 {
		goto aB
	}
	Y = h8
	B = O
	x = h9
	bv = br
aC:
	k8 = m.G1
	if k8 == 0 {
		goto aD
	}
	aQ = bv
aE:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(d == 2) != 0 {
		goto aF
	}
	bC = Y
aG:
	lM = m.G1
	if lM == 0 {
		goto aH
	}
	bD = bC
	bE = aQ
aI:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(d == 3) != 0 {
		goto aJ
	}
	bK = bD
aK:
	mt = m.G1
	if mt == 0 {
		goto aL
	}
	ip = bK
aM:
	es = ip
	et = bE
S:
	mu = m.G1
	if mu == 0 {
		goto aN
	}
	Q = es
	z = B
	C = et
	aG = P
aO:
	mw = m.G1
	if mw|aG == 0 {
		goto aP
	}
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(d == 4) != 0 {
		goto aQ
	}
	bQ = Q
aR:
	na = m.G1
	if na == 0 {
		goto aS
	}
	bR = bQ
	bS = aG
aT:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(d == 5) != 0 {
		goto aU
	}
	bY = bR
aV:
	nO = m.G1
	if nO == 0 {
		goto aW
	}
	iD = bY
aX:
	eR = iD
	aH = bS
T:
	nP = m.G1
	if nP == 0 {
		goto aY
	}
	ai = eR
	Z = x
	bZ = C
aZ:
	nR = m.G1
	if nR == 0 {
		goto a0
	}
	b0 = bZ
a1:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(d == 6) != 0 {
		goto a2
	}
	b6 = ai
a3:
	iK = 0
	ov = m.G1
	if ov == iK {
		cd = b6
		ce = b0
		cf = base.B2i32(iK < b6)
		goto U
	}
	b7 = b6
	e4 = b0
a4:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(d == 7) != 0 {
		goto a5
	}
	fg = b7
a6:
	o9 = m.G1
	if o9 != 0 {
		goto a7
	}
	iP = int32(uint32(fg) >> 31)
a8:
	cd = fg
	ce = e4
	cf = iP
U:
	pa = m.G1
	if pa == 0 {
		goto a9
	}
	cg = cd
	ch = z
	H = cf
	ci = ce
	cj = aH
e:
	pb = m.G1
	if pb == 0 {
		goto ba
	}
	R = cg
	s = ch
	D = ci
	aI = cj
bb:
	pd = m.G1
	if pd|aI == 0 {
		goto bc
	}
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 8) != 0 {
		goto bd
	}
	cp = R
be:
	pR = m.G1
	if pR == 0 {
		goto bf
	}
	cq = cp
	cr = aI
bg:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(d == 9) != 0 {
		goto bh
	}
	cx = cq
bi:
	qv = m.G1
	if qv == 0 {
		goto bj
	}
	i4 = cx
bk:
	fE = i4
	an = cr
V:
	qw = m.G1
	if qw == 0 {
		goto bl
	}
	ao = fE
	S = H
	cy = D
bm:
	qy = m.G1
	if qy == 0 {
		goto bn
	}
	cz = cy
bo:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(d == 10) != 0 {
		goto bp
	}
	cF = ao
bq:
	rd = m.G1
	if rd == 0 {
		goto br
	}
	cG = cF
	fR = cz
bs:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(d == 11) != 0 {
		goto bt
	}
	f3 = cG
bu:
	rS = m.G1
	if rS == 0 {
		goto bv
	}
	jj = f3
	jk = S
bw:
	I = jj
	J = s
	E = jk
	K = fR
	L = an
b:
	rT = m.G1
	if rT == 0 {
		goto bx
	}
	jm = I
	jn = E
	t = K
	F = L
by:
	aa = jm
	f4 = J
	T = jn
	f5 = v
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = m.G1
	if rU == 0 {
		goto bz
	}
	ar = f4
	cM = f5
bA:
	rV = m.G1
	if rV == 0 {
		goto bB
	}
	a1 = cM
bC:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(d == 12) != 0 {
		goto bD
	}
	cT = ar
bE:
	sz = m.G1
	if sz == 0 {
		goto bF
	}
	cU = cT
	cV = a1
bG:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(d == 13) != 0 {
		goto bH
	}
	c1 = cU
bI:
	td = m.G1
	if td == 0 {
		goto bJ
	}
	jB = c1
bK:
	gt = jB
	gu = cV
X:
	y = aa
	jC = gt
	A = T
	jD = gu
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	te = m.G1
	if te == 0 {
		goto bM
	}
	ab = jC
	c2 = jD
bN:
	tg = m.G1
	if tg == 0 {
		goto bO
	}
	a4 = c2
bP:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(d == 14) != 0 {
		goto bQ
	}
	c9 = ab
bR:
	tU = m.G1
	if tU == 0 {
		goto bS
	}
	da = c9
	db = a4
bT:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(d == 15) != 0 {
		goto bU
	}
	dh = da
bV:
	uy = m.G1
	if uy == 0 {
		goto bW
	}
	jQ = dh
bX:
	gR = jQ
	aw = db
Y:
	uz = m.G1
	if uz == 0 {
		goto bY
	}
	di = y
	dj = gR
	ac = A
bZ:
	uB = m.G1
	if uB == 0 {
		goto b0
	}
	dk = dj
b1:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(d == 16) != 0 {
		goto b2
	}
b3:
	jT = dk
b4:
	uE = m.G1
	if uE == 0 {
		goto b5
	}
	a9 = di
	ba = jT
	bb = ac
	bc = aw
f:
	uF = m.G1
	if uF == 0 {
		goto b6
	}
	bd = a9
	be = ba
	bf = bb
	bg = bc
g:
	uG = m.G1
	if uG == 0 {
		goto b7
	}
	gS = f
	gT = e
	bh = bd
	gU = be
	U = bf
	gV = t
	gW = F
	gX = bg
Z:
	uH = m.G1
	if uH == 0 {
		goto b8
	}
	jY = gS
	jZ = gT
	j0 = gU
b9:
	j1 = jY
	dl = jZ
	j2 = bh
	gY = j0
	ax = gV
	j3 = gW
	j4 = gX
	ay = r
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uJ = m.G1
	if uJ == 0 {
		goto cb
	}
	aK = j1
	w = dl
	dm = j2
	ad = gY
	u = j3
	az = j4
cc:
	uM = m.G1
	if uM == 0 {
		goto cd
	}
	bi = dm
ce:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(d == 17) != 0 {
		goto cf
	}
	ds = ad
cg:
	vr = m.G1
	if vr == 0 {
		goto ch
	}
	kb = bi
	dt = ds
ci:
	vt = m.G1
	if vt != 0 {
		goto cj
	}
	du = w
ck:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(d == 18) != 0 {
		goto cl
	}
	dA = dt
cm:
	v7 = m.G1
	if v7 == 0 {
		goto cn
	}
	kg = dA
co:
	hl = du
	hm = kg
aa:
	V = hl
	kh = hm
	ki = ax
	kj = ay
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v9 = m.G1
	if v9 == 0 {
		goto cq
	}
	aL = kh
	W = ki
	aM = kj
cr:
	wb = m.G1
	if wb|aM == 0 {
		goto cs
	}
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(d == 19) != 0 {
		goto ct
	}
	dG = W
cu:
	wP = m.G1
	if wP == 0 {
		goto cv
	}
	dH = dG
	dI = aM
cw:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(d == 20) != 0 {
		goto cx
	}
	dO = dH
cy:
	xt = m.G1
	if xt == 0 {
		goto cz
	}
	kw = dO
cA:
	dP = kw
	dQ = dI
ab:
	xu = m.G1
	if xu == 0 {
		goto cB
	}
	dR = V
	bn = dP
	bo = dQ
h:
	xv = m.G1
	if xv == 0 {
		goto cC
	}
	kx = dR
cD:
	aE = kx
	bp = bn
	bq = bo
d:
	xw = m.G1
	if xw == 0 {
		goto cE
	}
c:
	m.StepsLeft = b
	return
ac:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 40
	kC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(G)))
	kE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(G)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(G)+20))
	kI = *(*int32)(unsafe.Add(a, uint32(G)+24))
	kJ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kK = *(*int32)(unsafe.Add(a, uint32(G)+32))
	kL = *(*int32)(unsafe.Add(a, uint32(G)+36))
	kM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = kD
	aN = kM
	dT = kE
	hM = kF
	hN = kG
	hO = kH
	dU = kI
	dV = kJ
	dW = kK
	r = kL
	goto ad
a:
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = q
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC + 4
	xD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = p
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG + 40
	m.StepsLeft = b
	return
ae:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	d = kT
	goto af
ag:
	hP = aN - c
	hQ = hP >> 3
	dX = hP
	dY = hQ
	dZ = base.B2i32(17 <= hQ)
	goto ah
ai:
	gS = aN
	gT = dT
	bh = dX
	gU = dY
	U = aN
	gV = dU
	gW = dV
	gX = dW
	goto Z
ak:
	if e != 0 {
		f = d0
		h8 = d1
		h9 = d2
		goto aA
	}
	d3 = 1
	hR = int32(uint32(O) >> (uint(d3) % 32))
	hS = hR
	bs = O - d3
	hT = hR - d3
	goto al
an:
	m.StepsLeft = b - 1
	Fn3778(m, c, aO, bs)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		g = d4
		h = e
		i = bs
		j = O
		k = aO
		l = br
		n = P
		o = v
		p = r
		q = 0
		goto a
	}
	goto ao
ap:
	bt = aO - 1
	hV = base.B2i32(bt != -1)
	if bt != -1 {
		d4 = hV
		aO = bt
		goto am
	}
	hW = hV
	hX = bt
	goto aq
ar:
	hY = O<<3 + c
	hZ = hY
	h0 = O - 2
	h1 = hY - 8
	goto as
au:
	xH = *(*int64)(unsafe.Add(a, uint32(c)))
	xI = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(c))) = xI
	*(*int64)(unsafe.Add(a, uint32(aF))) = xH
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3778(m, c, 0, aP)
	a = m.M
	b = m.StepsLeft
	h2 = 1
	k3 = m.G1
	if k3 == h2 {
		g = d5
		h = e
		i = aP
		j = O
		k = aF
		l = br
		n = P
		o = v
		p = r
		q = h2
		goto a
	}
	goto ax
ay:
	h3 = aF - 8
	bu = aP - 1
	h4 = base.B2i32(bu != -1)
	if bu != -1 {
		d5 = h4
		aP = bu
		aF = h3
		goto at
	}
	h5 = h4
	h6 = bu
	h7 = h3
	goto az
aB:
	ia = O<<2&-8 + c
	k7 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = k7
	B = ib
	x = ia
	bv = base.B2i32(ib&1 == 0)
	goto aC
aD:
	if bv != 0 {
		bD = Y
		bE = bv
		goto aI
	}
	ic = 0
	bw = base.B2i32(Y&1 == ic)
	if bw != ic {
		aQ = bw
		goto aE
	}
	id = base.B2i32(B < Y)
	if B < Y {
		cg = id
		ch = B
		H = x
		ci = bw
		cj = P
		goto e
	}
	es = id
	et = bw
	goto S
aF:
	d6 = 0
	la = m.G1
	if la == 2 {
		goto cF
	}
	aR = Y
	by = B
	d7 = d6
	d8 = d6
cG:
	lj = m.G1
	if lj == 2 {
		goto cH
	}
	bz = d6
cI:
	lq = m.G1
	ie = 0
	if base.B2i32(lq == ie)|base.B2i32(bz == ie) != 0 {
		goto cJ
	}
	ae = d7
cK:
	lt = m.G1
	if lt != 0 {
		goto cL
	}
	bA = base.B2i32(ae == 2)
cM:
	lu = m.G1
	if lu == 0 {
		goto cN
	}
	d9 = aR
cO:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(bz == 1) != 0 {
		goto cP
	}
	ea = d9
cQ:
	ly = m.G1
	if ly == 0 {
		goto cR
	}
	eb = ea
cS:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(bz == 2) != 0 {
		goto cT
	}
cU:
	lB = m.G1
	if lB == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lL = m.G1
	if lL == 1 {
		g = f
		h = e
		i = Y
		j = B
		k = x
		l = aQ
		n = P
		o = v
		p = r
		q = 2
		goto a
	}
	bC = eg
	goto aG
cF:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 16
	le = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(bx)))
	lg = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	li = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aR = lf
	by = li
	d7 = lg
	d8 = lh
	goto cG
j:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = ef
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 4
	lH = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ec
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ee
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 16
	eg = 0
	goto i
cH:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	bz = lp
	goto cI
cJ:
	m.StepsLeft = b - 1
	lr = Fn5900(m, aR, by)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		ec = aR
		ed = d7
		ee = d8
		ef = 0
		goto j
	}
	ae = lr
	goto cK
cL:
	bA = d8
	goto cM
cN:
	if bA != 0 {
		eb = aR
		goto cS
	}
	ig = 0
	ih = base.B2i32(ae&1 == ig)
	if ih != ig {
		d9 = ih
		goto cO
	}
	eg = ae >> 1
	goto i
cP:
	m.StepsLeft = b - 1
	lw = Fn5901(m, ae)
	a = m.M
	b = m.StepsLeft
	ii = 1
	lx = m.G1
	if lx == ii {
		ec = d9
		ed = ae
		ee = bA
		ef = ii
		goto j
	}
	ea = lw
	goto cQ
cR:
	eg = ea
	goto i
cT:
	m.StepsLeft = b - 1
	Fn3479(m, eb, by, 16850235)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		ec = eb
		ed = ae
		ee = bA
		ef = 2
		goto j
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ij = base.B2i32(bC <= 0)
	if bC <= 0 {
		es = ij
		et = aQ
		goto S
	}
	cg = ij
	ch = B
	H = x
	ci = aQ
	cj = P
	goto e
aJ:
	eh = 0
	lO = m.G1
	if lO == 2 {
		goto cW
	}
	aS = B
	bG = bD
	ei = eh
	ej = eh
cX:
	lX = m.G1
	if lX == 2 {
		goto cY
	}
	bH = eh
cZ:
	l7 = m.G1
	ik = 0
	if base.B2i32(l7 == ik)|base.B2i32(bH == ik) != 0 {
		goto c0
	}
	af = ei
c1:
	ma = m.G1
	if ma != 0 {
		goto c2
	}
	bI = base.B2i32(af == 2)
c3:
	mb = m.G1
	if mb == 0 {
		goto c4
	}
	ek = aS
c5:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(bH == 1) != 0 {
		goto c6
	}
	el = ek
c7:
	mf = m.G1
	if mf == 0 {
		goto c8
	}
	em = el
c9:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(bH == 2) != 0 {
		goto da
	}
db:
	mi = m.G1
	if mi == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ms = m.G1
	if ms == 1 {
		g = f
		h = e
		i = bD
		j = B
		k = x
		l = bE
		n = P
		o = v
		p = r
		q = 3
		goto a
	}
	bK = er
	goto aK
cW:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 16
	lS = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(bF)))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aS = lT
	bG = lW
	ei = lU
	ej = lV
	goto cX
l:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = eq
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = en
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = ep
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 16
	er = 0
	goto k
cY:
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	bH = l6
	goto cZ
c0:
	m.StepsLeft = b - 1
	l8 = Fn5900(m, aS, bG)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		en = aS
		eo = ei
		ep = ej
		eq = 0
		goto l
	}
	af = l8
	goto c1
c2:
	bI = ej
	goto c3
c4:
	if bI != 0 {
		em = aS
		goto c9
	}
	il = 0
	im = base.B2i32(af&1 == il)
	if im != il {
		ek = im
		goto c5
	}
	er = af >> 1
	goto k
c6:
	m.StepsLeft = b - 1
	md = Fn5901(m, af)
	a = m.M
	b = m.StepsLeft
	in = 1
	me = m.G1
	if me == in {
		en = ek
		eo = af
		ep = bI
		eq = in
		goto l
	}
	el = md
	goto c7
c8:
	er = el
	goto k
da:
	m.StepsLeft = b - 1
	Fn3479(m, em, bG, 16850235)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		en = em
		eo = af
		ep = bI
		eq = 2
		goto l
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	io = base.B2i32(bK < 0)
	if bK < 0 {
		cg = io
		ch = B
		H = x
		ci = bE
		cj = P
		goto e
	}
	ip = io
	goto aM
aN:
	iq = f - 8
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	mv = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = mv
	z = iq
	C = ir
	aG = base.B2i32(ir&1 == 0)
	goto aO
aP:
	eu = base.B2i32(Q&1 == 0)
	if Q&1 == 0 {
		bR = Q
		bS = eu
		goto aT
	}
	is = base.B2i32(Q <= C)
	if Q <= C {
		eR = is
		aH = eu
		goto T
	}
	I = is
	J = z
	E = x
	K = C
	L = eu
	goto b
aQ:
	ev = 0
	my = m.G1
	if my == 2 {
		goto dd
	}
	aT = C
	bM = Q
	ew = ev
	ex = ev
de:
	mH = m.G1
	if mH == 2 {
		goto df
	}
	bN = ev
dg:
	mO = m.G1
	it = 0
	if base.B2i32(mO == it)|base.B2i32(bN == it) != 0 {
		goto dh
	}
	ag = ew
di:
	mR = m.G1
	if mR != 0 {
		goto dj
	}
	bO = base.B2i32(ag == 2)
dk:
	mS = m.G1
	if mS == 0 {
		goto dl
	}
	ey = aT
dm:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(bN == 1) != 0 {
		goto dn
	}
	ez = ey
do:
	mW = m.G1
	if mW == 0 {
		goto dp
	}
	eA = ez
dq:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(bN == 2) != 0 {
		goto dr
	}
ds:
	mZ = m.G1
	if mZ == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m9 = m.G1
	if m9 == 1 {
		g = f
		h = e
		i = Q
		j = z
		k = x
		l = C
		n = aG
		o = v
		p = r
		q = 4
		goto a
	}
	bQ = eF
	goto aR
dd:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 16
	mC = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(bL)))
	mE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	aT = mD
	bM = mG
	ew = mE
	ex = mF
	goto de
n:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = eE
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = eB
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = eD
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 16
	eF = 0
	goto m
df:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	bN = mN
	goto dg
dh:
	m.StepsLeft = b - 1
	mP = Fn5900(m, aT, bM)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		eB = aT
		eC = ew
		eD = ex
		eE = 0
		goto n
	}
	ag = mP
	goto di
dj:
	bO = ex
	goto dk
dl:
	if bO != 0 {
		eA = aT
		goto dq
	}
	iu = 0
	iv = base.B2i32(ag&1 == iu)
	if iv != iu {
		ey = iv
		goto dm
	}
	eF = ag >> 1
	goto m
dn:
	m.StepsLeft = b - 1
	mU = Fn5901(m, ag)
	a = m.M
	b = m.StepsLeft
	iw = 1
	mV = m.G1
	if mV == iw {
		eB = ey
		eC = ag
		eD = bO
		eE = iw
		goto n
	}
	ez = mU
	goto do
dp:
	eF = ez
	goto m
dr:
	m.StepsLeft = b - 1
	Fn3479(m, eA, bM, 16850235)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		eB = eA
		eC = ag
		eD = bO
		eE = 2
		goto n
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ix = base.B2i32(0 <= bQ)
	if 0 <= bQ {
		eR = ix
		aH = aG
		goto T
	}
	I = ix
	J = z
	E = x
	K = C
	L = aG
	goto b
aU:
	eG = 0
	nc = m.G1
	if nc == 2 {
		goto du
	}
	aU = bR
	bU = C
	eH = eG
	eI = eG
dv:
	nl = m.G1
	if nl == 2 {
		goto dw
	}
	bV = eG
dx:
	ns = m.G1
	iy = 0
	if base.B2i32(ns == iy)|base.B2i32(bV == iy) != 0 {
		goto dy
	}
	ah = eH
dz:
	nv = m.G1
	if nv != 0 {
		goto dA
	}
	bW = base.B2i32(ah == 2)
dB:
	nw = m.G1
	if nw == 0 {
		goto dC
	}
	eJ = aU
dD:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(bV == 1) != 0 {
		goto dE
	}
	eK = eJ
dF:
	nA = m.G1
	if nA == 0 {
		goto dG
	}
	eL = eK
dH:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(bV == 2) != 0 {
		goto dI
	}
dJ:
	nD = m.G1
	if nD == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	nN = m.G1
	if nN == 1 {
		g = f
		h = e
		i = bR
		j = z
		k = x
		l = C
		n = bS
		o = v
		p = r
		q = 5
		goto a
	}
	bY = eQ
	goto aV
du:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 16
	ng = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(bT)))
	ni = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aU = nh
	bU = nk
	eH = ni
	eI = nj
	goto dv
p:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = eP
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = eM
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = eO
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 16
	eQ = 0
	goto o
dw:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 4
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	bV = nr
	goto dx
dy:
	m.StepsLeft = b - 1
	nt = Fn5900(m, aU, bU)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		eM = aU
		eN = eH
		eO = eI
		eP = 0
		goto p
	}
	ah = nt
	goto dz
dA:
	bW = eI
	goto dB
dC:
	if bW != 0 {
		eL = aU
		goto dH
	}
	iz = 0
	iA = base.B2i32(ah&1 == iz)
	if iA != iz {
		eJ = iA
		goto dD
	}
	eQ = ah >> 1
	goto o
dE:
	m.StepsLeft = b - 1
	ny = Fn5901(m, ah)
	a = m.M
	b = m.StepsLeft
	iB = 1
	nz = m.G1
	if nz == iB {
		eM = eJ
		eN = ah
		eO = bW
		eP = iB
		goto p
	}
	eK = ny
	goto dF
dG:
	eQ = eK
	goto o
dI:
	m.StepsLeft = b - 1
	Fn3479(m, eL, bU, 16850235)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		eM = eL
		eN = ah
		eO = bW
		eP = 2
		goto p
	}
	goto dJ
dK:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	iC = base.B2i32(0 < bY)
	if 0 < bY {
		I = iC
		J = z
		E = x
		K = C
		L = bS
		goto b
	}
	iD = iC
	goto aX
aY:
	iE = *(*int32)(unsafe.Add(a, uint32(c)))
	nQ = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = iE
	Z = nQ
	bZ = base.B2i32(iE&1 == 0)
	goto aZ
a0:
	if bZ != 0 {
		b7 = ai
		e4 = bZ
		goto a4
	}
	iF = 0
	eS = base.B2i32(Z&1 == iF)
	if eS == iF {
		cd = ai
		ce = eS
		cf = base.B2i32(ai < Z)
		goto U
	}
	b0 = eS
	goto a1
a2:
	eT = 0
	nT = m.G1
	if nT == 2 {
		goto dL
	}
	aV = Z
	b2 = ai
	eU = eT
	eV = eT
dM:
	n2 = m.G1
	if n2 == 2 {
		goto dN
	}
	b3 = eT
dO:
	n9 = m.G1
	iG = 0
	if base.B2i32(n9 == iG)|base.B2i32(b3 == iG) != 0 {
		goto dP
	}
	aj = eU
dQ:
	oc = m.G1
	if oc != 0 {
		goto dR
	}
	b4 = base.B2i32(aj == 2)
dS:
	od = m.G1
	if od == 0 {
		goto dT
	}
	eW = aV
dU:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(b3 == 1) != 0 {
		goto dV
	}
	eX = eW
dW:
	oh = m.G1
	if oh == 0 {
		goto dX
	}
	eY = eX
dY:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(b3 == 2) != 0 {
		goto dZ
	}
d0:
	ok = m.G1
	if ok == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ou = m.G1
	if ou == 1 {
		g = f
		h = e
		i = ai
		j = z
		k = Z
		l = b0
		n = aH
		o = v
		p = r
		q = 6
		goto a
	}
	b6 = e3
	goto a3
dL:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 16
	nX = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(b1)))
	nZ = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	n1 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aV = nY
	b2 = n1
	eU = nZ
	eV = n0
	goto dM
r:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = e2
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = eZ
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = e1
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 16
	e3 = 0
	goto q
dN:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	b3 = n8
	goto dO
dP:
	m.StepsLeft = b - 1
	oa = Fn5900(m, aV, b2)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		eZ = aV
		e0 = eU
		e1 = eV
		e2 = 0
		goto r
	}
	aj = oa
	goto dQ
dR:
	b4 = eV
	goto dS
dT:
	if b4 != 0 {
		eY = aV
		goto dY
	}
	iH = 0
	iI = base.B2i32(aj&1 == iH)
	if iI != iH {
		eW = iI
		goto dU
	}
	e3 = aj >> 1
	goto q
dV:
	m.StepsLeft = b - 1
	of = Fn5901(m, aj)
	a = m.M
	b = m.StepsLeft
	iJ = 1
	og = m.G1
	if og == iJ {
		eZ = eW
		e0 = aj
		e1 = b4
		e2 = iJ
		goto r
	}
	eX = of
	goto dW
dX:
	e3 = eX
	goto q
dZ:
	m.StepsLeft = b - 1
	Fn3479(m, eY, b2, 16850235)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		eZ = eY
		e0 = aj
		e1 = b4
		e2 = 2
		goto r
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	e5 = 0
	ox = m.G1
	if ox == 2 {
		goto d2
	}
	aW = b7
	b9 = Z
	e6 = e5
	e7 = e5
d3:
	oG = m.G1
	if oG == 2 {
		goto d4
	}
	ca = e5
d5:
	oN = m.G1
	iL = 0
	if base.B2i32(oN == iL)|base.B2i32(ca == iL) != 0 {
		goto d6
	}
	ak = e6
d7:
	oQ = m.G1
	if oQ != 0 {
		goto d8
	}
	cb = base.B2i32(ak == 2)
d9:
	oR = m.G1
	if oR == 0 {
		goto ea
	}
	e8 = aW
eb:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(ca == 1) != 0 {
		goto ec
	}
	e9 = e8
ed:
	oV = m.G1
	if oV == 0 {
		goto ee
	}
	fa = e9
ef:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(ca == 2) != 0 {
		goto eg
	}
eh:
	oY = m.G1
	if oY == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	o8 = m.G1
	if o8 == 1 {
		g = f
		h = e
		i = b7
		j = z
		k = Z
		l = e4
		n = aH
		o = v
		p = r
		q = 7
		goto a
	}
	fg = ff
	goto a6
d2:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 16
	oB = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(b8)))
	oD = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	oE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	oF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aW = oC
	b9 = oF
	e6 = oD
	e7 = oE
	goto d3
t:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = fe
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fb
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = fd
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 16
	ff = 0
	goto s
d4:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	ca = oM
	goto d5
d6:
	m.StepsLeft = b - 1
	oO = Fn5900(m, aW, b9)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		fb = aW
		fc = e6
		fd = e7
		fe = 0
		goto t
	}
	ak = oO
	goto d7
d8:
	cb = e7
	goto d9
ea:
	if cb != 0 {
		fa = aW
		goto ef
	}
	iM = 0
	iN = base.B2i32(ak&1 == iM)
	if iN != iM {
		e8 = iN
		goto eb
	}
	ff = ak >> 1
	goto s
ec:
	m.StepsLeft = b - 1
	oT = Fn5901(m, ak)
	a = m.M
	b = m.StepsLeft
	iO = 1
	oU = m.G1
	if oU == iO {
		fb = e8
		fc = ak
		fd = cb
		fe = iO
		goto t
	}
	e9 = oT
	goto ed
ee:
	ff = e9
	goto s
eg:
	m.StepsLeft = b - 1
	Fn3479(m, fa, b9, 16850235)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		fb = fa
		fc = ak
		fd = cb
		fe = 2
		goto t
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	iP = Z
	goto a8
a9:
	if cf != 0 {
		goto ej
	}
	iQ = z
ek:
	I = cd
	J = z
	E = iQ
	K = ce
	L = aH
	goto b
ej:
	iQ = c
	goto ek
ba:
	iR = *(*int32)(unsafe.Add(a, uint32(H)))
	iS = f - 8
	pc = *(*int32)(unsafe.Add(a, uint32(iS)))
	R = pc
	s = iS
	D = iR
	aI = base.B2i32(iR&1 == 0)
	goto bb
bc:
	fh = base.B2i32(R&1 == 0)
	if R&1 == 0 {
		cq = R
		cr = fh
		goto bg
	}
	iT = base.B2i32(R <= D)
	if R <= D {
		fE = iT
		an = fh
		goto V
	}
	I = iT
	J = s
	E = H
	K = D
	L = fh
	goto b
bd:
	fi = 0
	pf = m.G1
	if pf == 2 {
		goto el
	}
	aX = D
	cl = R
	fj = fi
	fk = fi
em:
	po = m.G1
	if po == 2 {
		goto en
	}
	cm = fi
eo:
	pv = m.G1
	iU = 0
	if base.B2i32(pv == iU)|base.B2i32(cm == iU) != 0 {
		goto ep
	}
	al = fj
eq:
	py = m.G1
	if py != 0 {
		goto er
	}
	cn = base.B2i32(al == 2)
es:
	pz = m.G1
	if pz == 0 {
		goto et
	}
	fl = aX
eu:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(cm == 1) != 0 {
		goto ev
	}
	fm = fl
ew:
	pD = m.G1
	if pD == 0 {
		goto ex
	}
	fn = fm
ey:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(cm == 2) != 0 {
		goto ez
	}
eA:
	pG = m.G1
	if pG == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	pQ = m.G1
	if pQ == 1 {
		g = f
		h = e
		i = R
		j = s
		k = H
		l = D
		n = aI
		o = v
		p = r
		q = 8
		goto a
	}
	cp = fs
	goto be
el:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 16
	pj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(pj)))
	pk = *(*int32)(unsafe.Add(a, uint32(ck)))
	pl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	aX = pk
	cl = pn
	fj = pl
	fk = pm
	goto em
v:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = fr
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fo
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = fq
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 16
	fs = 0
	goto u
en:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 4
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	cm = pu
	goto eo
ep:
	m.StepsLeft = b - 1
	pw = Fn5900(m, aX, cl)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		fo = aX
		fp = fj
		fq = fk
		fr = 0
		goto v
	}
	al = pw
	goto eq
er:
	cn = fk
	goto es
et:
	if cn != 0 {
		fn = aX
		goto ey
	}
	iV = 0
	iW = base.B2i32(al&1 == iV)
	if iW != iV {
		fl = iW
		goto eu
	}
	fs = al >> 1
	goto u
ev:
	m.StepsLeft = b - 1
	pB = Fn5901(m, al)
	a = m.M
	b = m.StepsLeft
	iX = 1
	pC = m.G1
	if pC == iX {
		fo = fl
		fp = al
		fq = cn
		fr = iX
		goto v
	}
	fm = pB
	goto ew
ex:
	fs = fm
	goto u
ez:
	m.StepsLeft = b - 1
	Fn3479(m, fn, cl, 16850235)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		fo = fn
		fp = al
		fq = cn
		fr = 2
		goto v
	}
	goto eA
eB:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	iY = base.B2i32(0 <= cp)
	if 0 <= cp {
		fE = iY
		an = aI
		goto V
	}
	I = iY
	J = s
	E = H
	K = D
	L = aI
	goto b
bh:
	ft = 0
	pT = m.G1
	if pT == 2 {
		goto eC
	}
	aY = cq
	ct = D
	fu = ft
	fv = ft
eD:
	p2 = m.G1
	if p2 == 2 {
		goto eE
	}
	cu = ft
eF:
	p9 = m.G1
	iZ = 0
	if base.B2i32(p9 == iZ)|base.B2i32(cu == iZ) != 0 {
		goto eG
	}
	am = fu
eH:
	qc = m.G1
	if qc != 0 {
		goto eI
	}
	cv = base.B2i32(am == 2)
eJ:
	qd = m.G1
	if qd == 0 {
		goto eK
	}
	fw = aY
eL:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(cu == 1) != 0 {
		goto eM
	}
	fx = fw
eN:
	qh = m.G1
	if qh == 0 {
		goto eO
	}
	fy = fx
eP:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(cu == 2) != 0 {
		goto eQ
	}
eR:
	qk = m.G1
	if qk == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	qu = m.G1
	if qu == 1 {
		g = f
		h = e
		i = cq
		j = s
		k = H
		l = D
		n = cr
		o = v
		p = r
		q = 9
		goto a
	}
	cx = fD
	goto bi
eC:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 16
	pX = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = *(*int32)(unsafe.Add(a, uint32(cs)))
	pZ = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	p1 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aY = pY
	ct = p1
	fu = pZ
	fv = p0
	goto eD
x:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = fC
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = fz
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = fB
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 16
	fD = 0
	goto w
eE:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	cu = p8
	goto eF
eG:
	m.StepsLeft = b - 1
	qa = Fn5900(m, aY, ct)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		fz = aY
		fA = fu
		fB = fv
		fC = 0
		goto x
	}
	am = qa
	goto eH
eI:
	cv = fv
	goto eJ
eK:
	if cv != 0 {
		fy = aY
		goto eP
	}
	i0 = 0
	i1 = base.B2i32(am&1 == i0)
	if i1 != i0 {
		fw = i1
		goto eL
	}
	fD = am >> 1
	goto w
eM:
	m.StepsLeft = b - 1
	qf = Fn5901(m, am)
	a = m.M
	b = m.StepsLeft
	i2 = 1
	qg = m.G1
	if qg == i2 {
		fz = fw
		fA = am
		fB = cv
		fC = i2
		goto x
	}
	fx = qf
	goto eN
eO:
	fD = fx
	goto w
eQ:
	m.StepsLeft = b - 1
	Fn3479(m, fy, ct, 16850235)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		fz = fy
		fA = am
		fB = cv
		fC = 2
		goto x
	}
	goto eR
eS:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	i3 = base.B2i32(0 < cx)
	if 0 < cx {
		I = i3
		J = s
		E = H
		K = D
		L = cr
		goto b
	}
	i4 = i3
	goto bk
bl:
	i5 = *(*int32)(unsafe.Add(a, uint32(s)))
	qx = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = i5
	S = qx
	cy = base.B2i32(i5&1 == 0)
	goto bm
bn:
	if cy != 0 {
		cG = ao
		fR = cy
		goto bs
	}
	i6 = 0
	fF = base.B2i32(S&1 == i6)
	if fF != i6 {
		cz = fF
		goto bo
	}
	qz = base.B2i32(ao < S)
	if ao < S {
		goto eT
	}
	i7 = s
eU:
	I = qz
	J = s
	E = i7
	K = fF
	L = an
	goto b
eT:
	i7 = c
	goto eU
bp:
	fG = 0
	qB = m.G1
	if qB == 2 {
		goto eV
	}
	aZ = S
	cB = ao
	fH = fG
	fI = fG
eW:
	qK = m.G1
	if qK == 2 {
		goto eX
	}
	cC = fG
eY:
	qR = m.G1
	i8 = 0
	if base.B2i32(qR == i8)|base.B2i32(cC == i8) != 0 {
		goto eZ
	}
	ap = fH
e0:
	qU = m.G1
	if qU != 0 {
		goto e1
	}
	cD = base.B2i32(ap == 2)
e2:
	qV = m.G1
	if qV == 0 {
		goto e3
	}
	fJ = aZ
e4:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(cC == 1) != 0 {
		goto e5
	}
	fK = fJ
e6:
	qZ = m.G1
	if qZ == 0 {
		goto e7
	}
	fL = fK
e8:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(cC == 2) != 0 {
		goto e9
	}
fa:
	q2 = m.G1
	if q2 == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	rc = m.G1
	if rc == 1 {
		g = f
		h = e
		i = ao
		j = s
		k = S
		l = cz
		n = an
		o = v
		p = r
		q = 10
		goto a
	}
	cF = fQ
	goto bq
eV:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 16
	qF = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(qF)))
	qG = *(*int32)(unsafe.Add(a, uint32(cA)))
	qH = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	qJ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aZ = qG
	cB = qJ
	fH = qH
	fI = qI
	goto eW
z:
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = fP
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 4
	q8 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = fM
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = fO
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 16
	fQ = 0
	goto y
eX:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 4
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	cC = qQ
	goto eY
eZ:
	m.StepsLeft = b - 1
	qS = Fn5900(m, aZ, cB)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		fM = aZ
		fN = fH
		fO = fI
		fP = 0
		goto z
	}
	ap = qS
	goto e0
e1:
	cD = fI
	goto e2
e3:
	if cD != 0 {
		fL = aZ
		goto e8
	}
	i9 = 0
	ja = base.B2i32(ap&1 == i9)
	if ja != i9 {
		fJ = ja
		goto e4
	}
	fQ = ap >> 1
	goto y
e5:
	m.StepsLeft = b - 1
	qX = Fn5901(m, ap)
	a = m.M
	b = m.StepsLeft
	jb = 1
	qY = m.G1
	if qY == jb {
		fM = fJ
		fN = ap
		fO = cD
		fP = jb
		goto z
	}
	fK = qX
	goto e6
e7:
	fQ = fK
	goto y
e9:
	m.StepsLeft = b - 1
	Fn3479(m, fL, cB, 16850235)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		fM = fL
		fN = ap
		fO = cD
		fP = 2
		goto z
	}
	goto fa
fb:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	re = base.B2i32(0 < cF)
	if 0 < cF {
		goto fc
	}
	jc = s
fd:
	I = re
	J = s
	E = jc
	K = cz
	L = an
	goto b
fc:
	jc = c
	goto fd
bt:
	fS = 0
	rg = m.G1
	if rg == 2 {
		goto fe
	}
	a0 = cG
	cI = S
	fT = fS
	fU = fS
ff:
	rp = m.G1
	if rp == 2 {
		goto fg
	}
	cJ = fS
fh:
	rw = m.G1
	jd = 0
	if base.B2i32(rw == jd)|base.B2i32(cJ == jd) != 0 {
		goto fi
	}
	aq = fT
fj:
	rz = m.G1
	if rz != 0 {
		goto fk
	}
	cK = base.B2i32(aq == 2)
fl:
	rA = m.G1
	if rA == 0 {
		goto fm
	}
	fV = a0
fn:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(cJ == 1) != 0 {
		goto fo
	}
	fW = fV
fp:
	rE = m.G1
	if rE == 0 {
		goto fq
	}
	fX = fW
fr:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(cJ == 2) != 0 {
		goto fs
	}
ft:
	rH = m.G1
	if rH == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rR = m.G1
	if rR == 1 {
		g = f
		h = e
		i = cG
		j = s
		k = S
		l = fR
		n = an
		o = v
		p = r
		q = 11
		goto a
	}
	f3 = f2
	goto bu
fe:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 16
	rk = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(cH)))
	rm = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	rn = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	ro = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	a0 = rl
	cI = ro
	fT = rm
	fU = rn
	goto ff
B:
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = f1
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 4
	rN = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = fY
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = f0
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 16
	f2 = 0
	goto A
fg:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 4
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	cJ = rv
	goto fh
fi:
	m.StepsLeft = b - 1
	rx = Fn5900(m, a0, cI)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		fY = a0
		fZ = fT
		f0 = fU
		f1 = 0
		goto B
	}
	aq = rx
	goto fj
fk:
	cK = fU
	goto fl
fm:
	if cK != 0 {
		fX = a0
		goto fr
	}
	je = 0
	jf = base.B2i32(aq&1 == je)
	if jf != je {
		fV = jf
		goto fn
	}
	f2 = aq >> 1
	goto A
fo:
	m.StepsLeft = b - 1
	rC = Fn5901(m, aq)
	a = m.M
	b = m.StepsLeft
	jg = 1
	rD = m.G1
	if rD == jg {
		fY = fV
		fZ = aq
		f0 = cK
		f1 = jg
		goto B
	}
	fW = rC
	goto fp
fq:
	f2 = fW
	goto A
fs:
	m.StepsLeft = b - 1
	Fn3479(m, fX, cI, 16850235)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		fY = fX
		fZ = aq
		f0 = cK
		f1 = 2
		goto B
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	jh = int32(uint32(f3) >> 31)
	if jh != 0 {
		goto fv
	}
	ji = s
fw:
	jj = jh
	jk = ji
	goto bw
fv:
	ji = c
	goto fw
bx:
	jl = *(*int32)(unsafe.Add(a, uint32(E)))
	jm = f - 8
	jn = c
	t = jl
	F = jl & 1
	goto by
bz:
	jo = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = jo
	cM = base.B2i32(jo&1 == 0)
	goto bA
bB:
	if cM != 0 {
		cU = ar
		cV = cM
		goto bG
	}
	jp = 0
	cN = base.B2i32(F == jp)
	if cN != jp {
		a1 = cN
		goto bC
	}
	jq = base.B2i32(ar < t)
	if ar < t {
		bd = aa
		be = jq
		bf = T
		bg = cN
		goto g
	}
	gt = jq
	gu = cN
	goto X
bD:
	f6 = 0
	rX = m.G1
	if rX == 2 {
		goto fx
	}
	a2 = t
	cP = ar
	f7 = f6
	f8 = f6
fy:
	r6 = m.G1
	if r6 == 2 {
		goto fz
	}
	cQ = f6
fA:
	sd = m.G1
	jr = 0
	if base.B2i32(sd == jr)|base.B2i32(cQ == jr) != 0 {
		goto fB
	}
	as = f7
fC:
	sg = m.G1
	if sg != 0 {
		goto fD
	}
	cR = base.B2i32(as == 2)
fE:
	sh = m.G1
	if sh == 0 {
		goto fF
	}
	f9 = a2
fG:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(cQ == 1) != 0 {
		goto fH
	}
	ga = f9
fI:
	sl = m.G1
	if sl == 0 {
		goto fJ
	}
	gb = ga
fK:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(cQ == 2) != 0 {
		goto fL
	}
fM:
	so = m.G1
	if so == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sy = m.G1
	if sy == 1 {
		g = f
		h = e
		i = aa
		j = ar
		k = T
		l = t
		n = F
		o = a1
		p = r
		q = 12
		goto a
	}
	cT = gg
	goto bE
fx:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 16
	r1 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(r1)))
	r2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	r3 = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	r4 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	r5 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	a2 = r2
	cP = r5
	f7 = r3
	f8 = r4
	goto fy
D:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = gf
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = gc
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = ge
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 16
	gg = 0
	goto C
fz:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	cQ = sc
	goto fA
fB:
	m.StepsLeft = b - 1
	se = Fn5900(m, a2, cP)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		gc = a2
		gd = f7
		ge = f8
		gf = 0
		goto D
	}
	as = se
	goto fC
fD:
	cR = f8
	goto fE
fF:
	if cR != 0 {
		gb = a2
		goto fK
	}
	js = 0
	jt = base.B2i32(as&1 == js)
	if jt != js {
		f9 = jt
		goto fG
	}
	gg = as >> 1
	goto C
fH:
	m.StepsLeft = b - 1
	sj = Fn5901(m, as)
	a = m.M
	b = m.StepsLeft
	ju = 1
	sk = m.G1
	if sk == ju {
		gc = f9
		gd = as
		ge = cR
		gf = ju
		goto D
	}
	ga = sj
	goto fI
fJ:
	gg = ga
	goto C
fL:
	m.StepsLeft = b - 1
	Fn3479(m, gb, cP, 16850235)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		gc = gb
		gd = as
		ge = cR
		gf = 2
		goto D
	}
	goto fM
fN:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	jv = base.B2i32(cT <= 0)
	if cT <= 0 {
		gt = jv
		gu = a1
		goto X
	}
	bd = aa
	be = jv
	bf = T
	bg = a1
	goto g
bH:
	gh = 0
	sB = m.G1
	if sB == 2 {
		goto fO
	}
	a3 = cU
	cX = t
	gi = gh
	gj = gh
fP:
	sK = m.G1
	if sK == 2 {
		goto fQ
	}
	cY = gh
fR:
	sR = m.G1
	jw = 0
	if base.B2i32(sR == jw)|base.B2i32(cY == jw) != 0 {
		goto fS
	}
	at = gi
fT:
	sU = m.G1
	if sU != 0 {
		goto fU
	}
	cZ = base.B2i32(at == 2)
fV:
	sV = m.G1
	if sV == 0 {
		goto fW
	}
	gk = a3
fX:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(cY == 1) != 0 {
		goto fY
	}
	gl = gk
fZ:
	sZ = m.G1
	if sZ == 0 {
		goto f0
	}
	gm = gl
f1:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(cY == 2) != 0 {
		goto f2
	}
f3:
	s2 = m.G1
	if s2 == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tc = m.G1
	if tc == 1 {
		g = f
		h = e
		i = aa
		j = cU
		k = T
		l = t
		n = F
		o = cV
		p = r
		q = 13
		goto a
	}
	c1 = gs
	goto bI
fO:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 16
	sF = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(sF)))
	sG = *(*int32)(unsafe.Add(a, uint32(cW)))
	sH = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	sI = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	sJ = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	a3 = sG
	cX = sJ
	gi = sH
	gj = sI
	goto fP
F:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = gr
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = gn
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = gq
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 16
	gs = 0
	goto E
fQ:
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN - 4
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	cY = sQ
	goto fR
fS:
	m.StepsLeft = b - 1
	sS = Fn5900(m, a3, cX)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		gn = a3
		gp = gi
		gq = gj
		gr = 0
		goto F
	}
	at = sS
	goto fT
fU:
	cZ = gj
	goto fV
fW:
	if cZ != 0 {
		gm = a3
		goto f1
	}
	jx = 0
	jy = base.B2i32(at&1 == jx)
	if jy != jx {
		gk = jy
		goto fX
	}
	gs = at >> 1
	goto E
fY:
	m.StepsLeft = b - 1
	sX = Fn5901(m, at)
	a = m.M
	b = m.StepsLeft
	jz = 1
	sY = m.G1
	if sY == jz {
		gn = gk
		gp = at
		gq = cZ
		gr = jz
		goto F
	}
	gl = sX
	goto fZ
f0:
	gs = gl
	goto E
f2:
	m.StepsLeft = b - 1
	Fn3479(m, gm, cX, 16850235)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		gn = gm
		gp = at
		gq = cZ
		gr = 2
		goto F
	}
	goto f3
f4:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	jA = base.B2i32(c1 < 0)
	if c1 < 0 {
		bd = aa
		be = jA
		bf = T
		bg = cV
		goto g
	}
	jB = jA
	goto bK
bM:
	tf = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = tf
	c2 = base.B2i32(F == 0)
	goto bN
bO:
	if c2 != 0 {
		da = ab
		db = c2
		goto bT
	}
	jE = 0
	c3 = base.B2i32(ab&1 == jE)
	if c3 != jE {
		a4 = c3
		goto bP
	}
	jF = base.B2i32(t < ab)
	if t < ab {
		a9 = y
		ba = jF
		bb = A
		bc = c3
		goto f
	}
	gR = jF
	aw = c3
	goto Y
bQ:
	gv = 0
	ti = m.G1
	if ti == 2 {
		goto f5
	}
	a5 = ab
	c5 = t
	gw = gv
	gx = gv
f6:
	tr = m.G1
	if tr == 2 {
		goto f7
	}
	c6 = gv
f8:
	ty = m.G1
	jG = 0
	if base.B2i32(ty == jG)|base.B2i32(c6 == jG) != 0 {
		goto f9
	}
	au = gw
ga:
	tB = m.G1
	if tB != 0 {
		goto gb
	}
	c7 = base.B2i32(au == 2)
gc:
	tC = m.G1
	if tC == 0 {
		goto gd
	}
	gy = a5
ge:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(c6 == 1) != 0 {
		goto gf
	}
	gz = gy
gg:
	tG = m.G1
	if tG == 0 {
		goto gh
	}
	gA = gz
gi:
	tH = m.G1
	if base.B2i32(tH == 0)|base.B2i32(c6 == 2) != 0 {
		goto gj
	}
gk:
	tJ = m.G1
	if tJ == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tT = m.G1
	if tT == 1 {
		g = f
		h = e
		i = y
		j = ab
		k = A
		l = t
		n = F
		o = a4
		p = r
		q = 14
		goto a
	}
	c9 = gF
	goto bR
f5:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 16
	tm = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(tm)))
	tn = *(*int32)(unsafe.Add(a, uint32(c4)))
	to = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	tq = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	a5 = tn
	c5 = tq
	gw = to
	gx = tp
	goto f6
H:
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = gE
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO + 4
	tP = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = gB
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = gD
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 16
	gF = 0
	goto G
f7:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 4
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	c6 = tx
	goto f8
f9:
	m.StepsLeft = b - 1
	tz = Fn5900(m, a5, c5)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		gB = a5
		gC = gw
		gD = gx
		gE = 0
		goto H
	}
	au = tz
	goto ga
gb:
	c7 = gx
	goto gc
gd:
	if c7 != 0 {
		gA = a5
		goto gi
	}
	jH = 0
	jI = base.B2i32(au&1 == jH)
	if jI != jH {
		gy = jI
		goto ge
	}
	gF = au >> 1
	goto G
gf:
	m.StepsLeft = b - 1
	tE = Fn5901(m, au)
	a = m.M
	b = m.StepsLeft
	jJ = 1
	tF = m.G1
	if tF == jJ {
		gB = gy
		gC = au
		gD = c7
		gE = jJ
		goto H
	}
	gz = tE
	goto gg
gh:
	gF = gz
	goto G
gj:
	m.StepsLeft = b - 1
	Fn3479(m, gA, c5, 16850235)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		gB = gA
		gC = au
		gD = c7
		gE = 2
		goto H
	}
	goto gk
gl:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	jK = base.B2i32(c9 <= 0)
	if c9 <= 0 {
		gR = jK
		aw = a4
		goto Y
	}
	a9 = y
	ba = jK
	bb = A
	bc = a4
	goto f
bU:
	gG = 0
	tW = m.G1
	if tW == 2 {
		goto gm
	}
	a6 = t
	dd = da
	gH = gG
	gI = gG
gn:
	t5 = m.G1
	if t5 == 2 {
		goto gp
	}
	de = gG
gq:
	uc = m.G1
	jL = 0
	if base.B2i32(uc == jL)|base.B2i32(de == jL) != 0 {
		goto gr
	}
	av = gH
gs:
	uf = m.G1
	if uf != 0 {
		goto gt
	}
	df = base.B2i32(av == 2)
gu:
	ug = m.G1
	if ug == 0 {
		goto gv
	}
	gJ = a6
gw:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(de == 1) != 0 {
		goto gx
	}
	gK = gJ
gy:
	uk = m.G1
	if uk == 0 {
		goto gz
	}
	gL = gK
gA:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(de == 2) != 0 {
		goto gB
	}
gC:
	un = m.G1
	if un == 0 {
		goto gD
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ux = m.G1
	if ux == 1 {
		g = f
		h = e
		i = y
		j = da
		k = A
		l = t
		n = F
		o = db
		p = r
		q = 15
		goto a
	}
	dh = gQ
	goto bV
gm:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 16
	t0 = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	t2 = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	t3 = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	t4 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	a6 = t1
	dd = t4
	gH = t2
	gI = t3
	goto gn
J:
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(up))) = gP
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us + 4
	ut = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = gM
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = gO
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 16
	gQ = 0
	goto I
gp:
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 - 4
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	de = ub
	goto gq
gr:
	m.StepsLeft = b - 1
	ud = Fn5900(m, a6, dd)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		gM = a6
		gN = gH
		gO = gI
		gP = 0
		goto J
	}
	av = ud
	goto gs
gt:
	df = gI
	goto gu
gv:
	if df != 0 {
		gL = a6
		goto gA
	}
	jM = 0
	jN = base.B2i32(av&1 == jM)
	if jN != jM {
		gJ = jN
		goto gw
	}
	gQ = av >> 1
	goto I
gx:
	m.StepsLeft = b - 1
	ui = Fn5901(m, av)
	a = m.M
	b = m.StepsLeft
	jO = 1
	uj = m.G1
	if uj == jO {
		gM = gJ
		gN = av
		gO = df
		gP = jO
		goto J
	}
	gK = ui
	goto gy
gz:
	gQ = gK
	goto I
gB:
	m.StepsLeft = b - 1
	Fn3479(m, gL, dd, 16850235)
	a = m.M
	b = m.StepsLeft
	um = m.G1
	if um == 1 {
		gM = gL
		gN = av
		gO = df
		gP = 2
		goto J
	}
	goto gC
gD:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	jP = base.B2i32(dh < 0)
	if dh < 0 {
		a9 = y
		ba = jP
		bb = A
		bc = db
		goto f
	}
	jQ = jP
	goto bX
bY:
	if uint32(A) <= uint32(y) {
		goto gE
	}
	a7 = y
	a8 = A
gF:
	uA = base.B2i32(uint32(a8) <= uint32(a7))
	if uint32(a8) <= uint32(a7) {
		aa = a7
		f4 = uA
		T = a8
		f5 = aw
		goto W
	}
	jS = a7 + 8
	di = jS
	dj = base.B2i32(f-jS < 9)
	ac = a8
	goto bZ
gE:
	xJ = *(*int64)(unsafe.Add(a, uint32(A)))
	xK = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(A))) = xK
	*(*int64)(unsafe.Add(a, uint32(y))) = xJ
	jR = 8
	a7 = y - jR
	a8 = A + jR
	goto gF
b0:
	if dj != 0 {
		jT = dj
		goto b4
	}
	dk = e - 1
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn3708(m, di, f, dk)
	a = m.M
	b = m.StepsLeft
	uD = m.G1
	if uD == 1 {
		g = f
		h = e
		i = di
		j = dk
		k = ac
		l = t
		n = F
		o = aw
		p = r
		q = 16
		goto a
	}
	goto b3
b5:
	aJ = ac - c
	if aJ <= 8 {
		goto c
	}
	jU = int32(uint32(aJ) >> 3)
	jV = e - 1
	jW = base.B2i32(135 < uint32(aJ))
	if 135 < uint32(aJ) {
		d0 = ac
		e = jV
		d1 = aJ
		O = jU
		d2 = ac
		br = jW
		P = F
		v = aw
		goto aj
	}
	gS = ac
	gT = jV
	bh = aJ
	gU = jU
	U = ac
	gV = jW
	gW = F
	gX = aw
	goto Z
b6:
	y = a9 - 8
	jC = ba
	A = bb
	jD = bc
	goto bL
b7:
	aa = bd
	f4 = be
	T = bf + 8
	f5 = bg
	goto W
b8:
	jX = c + 8
	if uint32(U) <= uint32(jX) {
		goto c
	}
	uI = base.B2i32(bh < 9)
	if bh < 9 {
		goto c
	}
	jY = uI
	jZ = c
	j0 = jX
	goto b9
cb:
	uK = *(*int32)(unsafe.Add(a, uint32(dl+12)))
	uL = *(*int32)(unsafe.Add(a, uint32(c)))
	j5 = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	j6 = j5 & 1
	aK = j6
	w = gY
	dm = base.B2i32(j6 == 0)
	ad = uL
	u = j5
	az = uK
	goto cc
cd:
	if dm != 0 {
		kb = dm
		dt = ad
		goto ci
	}
	if ad&1 == 0 {
		bi = w
		goto ce
	}
	uN = base.B2i32(u < ad)
	if u < ad {
		dR = w
		bn = ax
		bo = ay
		goto h
	}
	hl = w
	hm = uN
	goto aa
cf:
	gZ = 0
	uP = m.G1
	if uP == 2 {
		goto gG
	}
	bj = ad
	do = u
	g0 = gZ
	g1 = gZ
gH:
	uY = m.G1
	if uY == 2 {
		goto gI
	}
	dp = gZ
gJ:
	u5 = m.G1
	j7 = 0
	if base.B2i32(u5 == j7)|base.B2i32(dp == j7) != 0 {
		goto gK
	}
	aA = g0
gL:
	u8 = m.G1
	if u8 != 0 {
		goto gM
	}
	dq = base.B2i32(aA == 2)
gN:
	u9 = m.G1
	if u9 == 0 {
		goto gO
	}
	g2 = bj
gP:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(dp == 1) != 0 {
		goto gQ
	}
	g3 = g2
gR:
	vd = m.G1
	if vd == 0 {
		goto gS
	}
	g4 = g3
gT:
	ve = m.G1
	if base.B2i32(ve == 0)|base.B2i32(dp == 2) != 0 {
		goto gU
	}
gV:
	vg = m.G1
	if vg == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vq = m.G1
	if vq == 1 {
		g = aK
		h = w
		i = bi
		j = ad
		k = U
		l = ax
		n = u
		o = az
		p = ay
		q = 17
		goto a
	}
	ds = g9
	goto cg
gG:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 16
	uT = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(uT)))
	uU = *(*int32)(unsafe.Add(a, uint32(dn)))
	uV = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	uX = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bj = uU
	do = uX
	g0 = uV
	g1 = uW
	goto gH
L:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = g8
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = g5
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = g6
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = g7
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 16
	g9 = 0
	goto K
gI:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 4
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	dp = u4
	goto gJ
gK:
	m.StepsLeft = b - 1
	u6 = Fn5900(m, bj, do)
	a = m.M
	b = m.StepsLeft
	u7 = m.G1
	if u7 == 1 {
		g5 = bj
		g6 = g0
		g7 = g1
		g8 = 0
		goto L
	}
	aA = u6
	goto gL
gM:
	dq = g1
	goto gN
gO:
	if dq != 0 {
		g4 = bj
		goto gT
	}
	j8 = 0
	j9 = base.B2i32(aA&1 == j8)
	if j9 != j8 {
		g2 = j9
		goto gP
	}
	g9 = aA >> 1
	goto K
gQ:
	m.StepsLeft = b - 1
	vb = Fn5901(m, aA)
	a = m.M
	b = m.StepsLeft
	ka = 1
	vc = m.G1
	if vc == ka {
		g5 = g2
		g6 = aA
		g7 = dq
		g8 = ka
		goto L
	}
	g3 = vb
	goto gR
gS:
	g9 = g3
	goto K
gU:
	m.StepsLeft = b - 1
	Fn3479(m, g4, do, 16850235)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		g5 = g4
		g6 = aA
		g7 = dq
		g8 = 2
		goto L
	}
	goto gV
gW:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	vs = base.B2i32(ds <= 0)
	if ds <= 0 {
		hl = bi
		hm = vs
		goto aa
	}
	dR = bi
	bn = ax
	bo = ay
	goto h
cj:
	du = kb
	goto ck
cl:
	ha = 0
	vv = m.G1
	if vv == 2 {
		goto gX
	}
	bk = u
	dw = dt
	hb = ha
	hc = ha
gY:
	vE = m.G1
	if vE == 2 {
		goto gZ
	}
	dx = ha
g0:
	vL = m.G1
	kc = 0
	if base.B2i32(vL == kc)|base.B2i32(dx == kc) != 0 {
		goto g1
	}
	aB = hb
g2:
	vO = m.G1
	if vO != 0 {
		goto g3
	}
	dy = base.B2i32(aB == 2)
g4:
	vP = m.G1
	if vP == 0 {
		goto g5
	}
	hd = bk
g6:
	vQ = m.G1
	if base.B2i32(vQ == 0)|base.B2i32(dx == 1) != 0 {
		goto g7
	}
	he = hd
g8:
	vT = m.G1
	if vT == 0 {
		goto g9
	}
	hf = he
ha:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(dx == 2) != 0 {
		goto hb
	}
hc:
	vW = m.G1
	if vW == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	v6 = m.G1
	if v6 == 1 {
		g = aK
		h = w
		i = du
		j = dt
		k = U
		l = ax
		n = u
		o = az
		p = ay
		q = 18
		goto a
	}
	dA = hk
	goto cm
gX:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 16
	vz = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(vz)))
	vA = *(*int32)(unsafe.Add(a, uint32(dv)))
	vB = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	vC = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	bk = vA
	dw = vD
	hb = vB
	hc = vC
	goto gY
N:
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = hj
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 + 4
	v2 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = hg
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = hi
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 16
	hk = 0
	goto M
gZ:
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH - 4
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	dx = vK
	goto g0
g1:
	m.StepsLeft = b - 1
	vM = Fn5900(m, bk, dw)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		hg = bk
		hh = hb
		hi = hc
		hj = 0
		goto N
	}
	aB = vM
	goto g2
g3:
	dy = hc
	goto g4
g5:
	if dy != 0 {
		hf = bk
		goto ha
	}
	kd = 0
	ke = base.B2i32(aB&1 == kd)
	if ke != kd {
		hd = ke
		goto g6
	}
	hk = aB >> 1
	goto M
g7:
	m.StepsLeft = b - 1
	vR = Fn5901(m, aB)
	a = m.M
	b = m.StepsLeft
	kf = 1
	vS = m.G1
	if vS == kf {
		hg = hd
		hh = aB
		hi = dy
		hj = kf
		goto N
	}
	he = vR
	goto g8
g9:
	hk = he
	goto M
hb:
	m.StepsLeft = b - 1
	Fn3479(m, hf, dw, 16850235)
	a = m.M
	b = m.StepsLeft
	vV = m.G1
	if vV == 1 {
		hg = hf
		hh = aB
		hi = dy
		hj = 2
		goto N
	}
	goto hc
hd:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	v8 = base.B2i32(dA < 0)
	if dA < 0 {
		dR = du
		bn = ax
		bo = ay
		goto h
	}
	kg = v8
	goto co
cq:
	kk = V - 8
	wa = *(*int32)(unsafe.Add(a, uint32(kk)))
	aL = kk
	W = wa
	aM = base.B2i32(aK == 0)
	goto cr
cs:
	hn = base.B2i32(W&1 == 0)
	if W&1 == 0 {
		dH = W
		dI = hn
		goto cw
	}
	kl = base.B2i32(W <= u)
	if W <= u {
		aE = V
		bp = kl
		bq = hn
		goto d
	}
	dP = kl
	dQ = hn
	goto ab
ct:
	ho = 0
	wd = m.G1
	if wd == 2 {
		goto he
	}
	bl = u
	dC = W
	hp = ho
	hq = ho
hf:
	wm = m.G1
	if wm == 2 {
		goto hg
	}
	dD = ho
hh:
	wt = m.G1
	km = 0
	if base.B2i32(wt == km)|base.B2i32(dD == km) != 0 {
		goto hi
	}
	aC = hp
hj:
	ww = m.G1
	if ww != 0 {
		goto hk
	}
	dE = base.B2i32(aC == 2)
hl:
	wx = m.G1
	if wx == 0 {
		goto hm
	}
	hr = bl
hn:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(dD == 1) != 0 {
		goto ho
	}
	hs = hr
hp:
	wB = m.G1
	if wB == 0 {
		goto hq
	}
	ht = hs
hr:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(dD == 2) != 0 {
		goto hs
	}
ht:
	wE = m.G1
	if wE == 0 {
		goto hu
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wO = m.G1
	if wO == 1 {
		g = aK
		h = w
		i = V
		j = aL
		k = U
		l = W
		n = u
		o = az
		p = aM
		q = 19
		goto a
	}
	dG = hy
	goto cu
he:
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg - 16
	wh = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(wh)))
	wi = *(*int32)(unsafe.Add(a, uint32(dB)))
	wj = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	wl = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bl = wi
	dC = wl
	hp = wj
	hq = wk
	goto hf
P:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = hx
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = hu
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = hv
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = hw
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 16
	hy = 0
	goto O
hg:
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp - 4
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	dD = ws
	goto hh
hi:
	m.StepsLeft = b - 1
	wu = Fn5900(m, bl, dC)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		hu = bl
		hv = hp
		hw = hq
		hx = 0
		goto P
	}
	aC = wu
	goto hj
hk:
	dE = hq
	goto hl
hm:
	if dE != 0 {
		ht = bl
		goto hr
	}
	kn = 0
	ko = base.B2i32(aC&1 == kn)
	if ko != kn {
		hr = ko
		goto hn
	}
	hy = aC >> 1
	goto O
ho:
	m.StepsLeft = b - 1
	wz = Fn5901(m, aC)
	a = m.M
	b = m.StepsLeft
	kp = 1
	wA = m.G1
	if wA == kp {
		hu = hr
		hv = aC
		hw = dE
		hx = kp
		goto P
	}
	hs = wz
	goto hp
hq:
	hy = hs
	goto O
hs:
	m.StepsLeft = b - 1
	Fn3479(m, ht, dC, 16850235)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		hu = ht
		hv = aC
		hw = dE
		hx = 2
		goto P
	}
	goto ht
hu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	kq = base.B2i32(0 <= dG)
	if 0 <= dG {
		aE = V
		bp = kq
		bq = aM
		goto d
	}
	dP = kq
	dQ = aM
	goto ab
cx:
	hz = 0
	wR = m.G1
	if wR == 2 {
		goto hv
	}
	bm = dH
	dK = u
	hA = hz
	hB = hz
hw:
	w0 = m.G1
	if w0 == 2 {
		goto hx
	}
	dL = hz
hy:
	w7 = m.G1
	kr = 0
	if base.B2i32(w7 == kr)|base.B2i32(dL == kr) != 0 {
		goto hz
	}
	aD = hA
hA:
	xa = m.G1
	if xa != 0 {
		goto hB
	}
	dM = base.B2i32(aD == 2)
hC:
	xb = m.G1
	if xb == 0 {
		goto hD
	}
	hC = bm
hE:
	xc = m.G1
	if base.B2i32(xc == 0)|base.B2i32(dL == 1) != 0 {
		goto hF
	}
	hD = hC
hG:
	xf = m.G1
	if xf == 0 {
		goto hH
	}
	hE = hD
hI:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(dL == 2) != 0 {
		goto hJ
	}
hK:
	xi = m.G1
	if xi == 0 {
		goto hL
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xs = m.G1
	if xs == 1 {
		g = aK
		h = w
		i = V
		j = aL
		k = U
		l = dH
		n = u
		o = az
		p = dI
		q = 20
		goto a
	}
	dO = hJ
	goto cy
hv:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 16
	wV = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	wX = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	bm = wW
	dK = wZ
	hA = wX
	hB = wY
	goto hw
R:
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = hI
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 4
	xo = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = hF
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = hG
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = hH
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr + 16
	hJ = 0
	goto Q
hx:
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 - 4
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	dL = w6
	goto hy
hz:
	m.StepsLeft = b - 1
	w8 = Fn5900(m, bm, dK)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		hF = bm
		hG = hA
		hH = hB
		hI = 0
		goto R
	}
	aD = w8
	goto hA
hB:
	dM = hB
	goto hC
hD:
	if dM != 0 {
		hE = bm
		goto hI
	}
	ks = 0
	kt = base.B2i32(aD&1 == ks)
	if kt != ks {
		hC = kt
		goto hE
	}
	hJ = aD >> 1
	goto Q
hF:
	m.StepsLeft = b - 1
	xd = Fn5901(m, aD)
	a = m.M
	b = m.StepsLeft
	ku = 1
	xe = m.G1
	if xe == ku {
		hF = hC
		hG = aD
		hH = dM
		hI = ku
		goto R
	}
	hD = xd
	goto hG
hH:
	hJ = hD
	goto Q
hJ:
	m.StepsLeft = b - 1
	Fn3479(m, hE, dK, 16850235)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		hF = hE
		hG = aD
		hH = dM
		hI = 2
		goto R
	}
	goto hK
hL:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	kv = base.B2i32(dO <= 0)
	if dO <= 0 {
		aE = V
		bp = kv
		bq = dI
		goto d
	}
	kw = kv
	goto cA
cB:
	xL = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(V))) = xL
	V = aL
	kh = aL
	ki = dP
	kj = dQ
	goto cp
cC:
	if uint32(w) <= uint32(c) {
		aE = w
		bp = bn
		bq = bo
		goto d
	}
	hK = w
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = hK - 8
	xM = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(hK))) = xM
	if uint32(c) < uint32(dS) {
		hK = dS
		goto hM
	}
	kx = dS
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	hL = w + 8
	xx = base.B2i32(uint32(hL) < uint32(U))
	if uint32(hL) < uint32(U) {
		j1 = xx
		dl = w
		j2 = aE
		gY = hL
		ax = bp
		j3 = u
		j4 = az
		ay = bq
		goto ca
	}
	goto c
	goto c
}
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, fJ, fK, fL, fM, fN, e, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cg, ch, aC, dA, dB int32
	var dC, bC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, f8 int32
	var f9, ga, gb, gc, gd, ge, dQ, gf, X, gg, bD, gh, bE, gi, dR, bF int32
	var gj, ci, aD, dS, dT, dU, dV, cj, dW, dX, dY, ck, dZ, d0, gk, bd int32
	var d1, Y, gl, bG, gm, bH, gn, d2, bI, gp, cl, aE, d3, d4, d5, d6 int32
	var cm, d7, d8, d9, cn, ea, eb, gq, be, ec, co, aF, bJ, cp, cq, cr int32
	var gr, gs, gt, cs, gu, ct, ed, ee, ef, eg, eh, ei, ej, ek, bf, bK int32
	var aG, n, aH, aq, aI, c, aJ, p, aK, aL, F, aM, S, aN, bL, ar int32
	var aO, aP, aQ, gv, gw, el, cu, em, d, bM, bg, ad, W, Z, aa, ab int32
	var ae, gx, en, aR, bN, gy, bO, gz, bh, gA, bP, eo, bi, gB, cv, ep int32
	var gC, eq, cw, er, bQ, cx, bR, cy, bS, f, gD, cz, es, cA, bT, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, o, cB, cC, bU, T, eC, bV, gE int32
	var cD, cE, cF, eD, eE, cG, i, as, gF, eF, gG, gH, Q, gI, bj, gJ int32
	var gK, af, bW, gL, eG, cH, cI, eH, eI, eJ, eK, eL, cJ, g, cK, gM int32
	var gN, eM, gO, j, gP, bX, bY, cL, cM, eN, gQ, gR, eO, cN, eP, cO int32
	var gS, eQ, cP, cQ, eR, gT, gU, eS, cR, eT, cS, eU, eV, U, cT, bZ int32
	var gV, gW, gX, V, gY, aS, gZ, g0, g1, b0, g2, eW, cU, g3, g4, g5 int32
	var cV, g6, b1, eX, g7, g8, eY, at, bk, g9, ha, hb, bl, hc, hd, cW int32
	var eZ, cX, he, hf, hg, bm, hh, hi, e0, e1, b2, aT, b3, hj, e2, ag int32
	var aU, ah, bn, ai, aj, hk, cY, cZ, c0, e3, hl, hm, e4, c1, e5, bo int32
	var c2, c3, c4, e6, e7, c5, c6, c7, e8, c8, c9, hn, au, b4, bp, da int32
	var aV, aW, ho, bq, hp, hq, hr, br, hs, ht, e9, bs, hu, hv, hw, bt int32
	var hx, hy, bu, fa, fb, fc, aX, aY, aZ, a0, a1, a2, hz, fd, ac, av int32
	var aw, ak, al, am, hA, b5, fe, ff, fg, b6, fh, a3, an, a4, a5, a6 int32
	var hB, hC, b7, fi, bv, b8, hD, hE, hF, db, hG, dc, fj, dd, fk, K int32
	var L, N, O, P, hH, a7, fl, fm, bw, fn, b9, de, df, dg, dh, G int32
	var ao, hI, hJ, hK, k, hL, hM, di, dj, fo, hN, hO, fp, dk, fq, dl int32
	var fr, dm, hP, hQ, hR, bx, hS, hT, fs, by, hU, hV, hW, bz, hX, hY int32
	var bA, ft, dn, ca, hZ, h0, h1, cb, h2, R, q, H, I, J, r, s int32
	var t, u, h3, h4, do, cc, h5, h6, h7, cd, h8, fu, fv, fw, a8, dp int32
	var dq, a9, ba, bb, bc, h9, dr, ia, ds, fx, dt, ce, ib, ic, id, du int32
	var ie, ax, ap, ay, az, aA, aB, ig, fy, fz, fA, fB, fC, fD, ih, dv int32
	var dw, bB, cf, fE, dx, fF, fG, dy, fH, dz, ii, fI, ij, ik, il, v int32
	var w, x, y, z, A, B, C, D, E, im, in, io, ip, iq, ir, h int32
	var is, it, iu int32
	l = 0
	fJ = m.G1
	if fJ == 2 {
		goto p
	}
	cg = l0
	ch = l1
	aC = l2
	dA = l3
	dB = l
	dC = l
	bC = l
	dD = l
	dE = l
	dF = l
	dG = l
	dH = l
	dI = l
	dJ = l
	dK = l
	dL = l
	dM = l
	dN = l
	dO = l
	dP = l
q:
	f8 = m.G1
	if f8 == 2 {
		goto r
	}
	dQ = l
s:
	gf = m.G1
	if gf == 0 {
		goto t
	}
	co = dB
	aF = dC
	bJ = dD
	cp = dE
	cq = dG
	cr = dL
u:
	gr = m.G1
	if gr == 0 {
		goto v
	}
	ee = bC
	ef = cq
	eg = dH
	eh = dJ
	ei = dK
	ej = dM
	ek = dN
w:
	bf = cg
	bK = ch
	aG = aC
	n = dA
	aH = co
	aq = aF
	aI = ee
	c = bJ
	aJ = cp
	p = dQ
	aK = dF
	aL = ef
	F = eg
	aM = dI
	S = eh
	aN = ei
	bL = cr
	ar = ej
	aO = ek
	aP = dO
	aQ = dP
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = m.G1
	if gv == 0 {
		goto x
	}
	el = aG
y:
	cu = el
	em = aH
	d = aq
	bM = aI
	bg = aJ
	ad = aK
	W = aL
	Z = aM
	aa = aO
	ab = aP
	ae = aQ
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = m.G1
	if gx == 0 {
		goto A
	}
	aR = cu
	bN = em
B:
	gy = m.G1
	if gy == 0 {
		goto C
	}
	bO = bN
D:
	gz = m.G1
	if gz == 0 {
		goto E
	}
	bh = bO
F:
	gA = m.G1
	if gA == 0 {
		goto G
	}
	bQ = aR
	cx = bh
	bR = bM
	cy = bg
	bS = ad
	f = ae
H:
	gD = m.G1
	if gD == 0 {
		goto I
	}
	ey = bQ
	ez = cx
	eA = bR
	eB = cy
	o = ab
J:
	cB = ey
	cC = ez
	bU = eA
	T = eB
	eC = bS
	bV = Z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = m.G1
	if gE == 0 {
		goto L
	}
	cG = cB
	i = cC
	as = eC
M:
	gF = m.G1
	eF = 0
	if base.B2i32(gF == eF)|base.B2i32(p == eF) != 0 {
		goto N
	}
	Q = bU
O:
	gI = m.G1
	if gI == 0 {
		goto P
	}
	af = cG
	bW = bV
Q:
	gL = m.G1
	if gL == 0 {
		goto R
	}
	cJ = af
	g = as
	cK = bW
S:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(p == 1) != 0 {
		goto T
	}
	j = cK
U:
	gP = m.G1
	if gP == 0 {
		goto V
	}
	U = cJ
	cT = Q
	bZ = T
W:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(p == 2) != 0 {
		goto X
	}
	V = cT
Y:
	gY = m.G1
	if gY == 0 {
		goto Z
	}
	aS = bZ
aa:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
	b0 = i
ac:
	g2 = m.G1
	if g2 == 0 {
		goto ad
	}
	cU = b0
ae:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
	cV = cU
ag:
	g6 = m.G1
	if g6 == 0 {
		b2 = cV
		aT = V
		b3 = aS
		goto ah
	}
	b1 = cV
	eX = aS
ai:
	g7 = m.G1
	if g7 == 0 {
		goto aj
	}
	at = V
	bk = eX
ak:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(p == 5) != 0 {
		goto al
	}
	bl = b1
am:
	hc = m.G1
	if hc == 0 {
		goto an
	}
	cX = bl
ao:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(p == 6) != 0 {
		goto ap
	}
	bm = cX
aq:
	hh = m.G1
	if hh == 0 {
		goto ar
	}
	e1 = bm
as:
	b2 = e1
	aT = at
	b3 = bk
ah:
	hj = m.G1
	if hj == 0 {
		goto at
	}
	ag = U
	aU = b2
	ah = aT
	bn = b3
	ai = g
	aj = j
l:
	hk = m.G1
	if hk == 0 {
		goto au
	}
	e7 = bn
av:
	c5 = ag
	c6 = aU
	c7 = ah
	e8 = e7
	c8 = ai
	c9 = aj
aw:
	hn = m.G1
	if hn == 0 {
		goto ax
	}
	au = c5
	b4 = c6
	bp = c7
	da = e8
	aV = c8
	aW = c9
m:
	ho = m.G1
	if ho != 0 {
		goto ay
	}
	bq = 0
az:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(p == 7) != 0 {
		goto aA
	}
	br = b4
aB:
	hs = m.G1
	if hs == 0 {
		goto aC
	}
	bs = br
aD:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(p == 8) != 0 {
		goto aE
	}
	bt = bp
aF:
	hx = m.G1
	if hx == 0 {
		goto aG
	}
	fb = bs
	fc = bt
aH:
	aX = au
	aY = fb
	aZ = fc
	a0 = bq
	a1 = aV
	a2 = aW
f:
	hz = m.G1
	if hz != 0 {
		goto aI
	}
	fd = 1
aJ:
	ac = aX
	av = aY
	aw = aZ
	ak = fd
	al = a1
	am = a2
c:
	hA = m.G1
	if hA == 0 {
		goto aK
	}
	ff = av
	fg = aw
aL:
	b6 = ac
	fh = ff
	a3 = fg
	an = ak
	a4 = al
	a5 = am
	a6 = o
aM:
	hB = m.G1
	if hB == 0 {
		goto aN
	}
	bv = b6
	b8 = fh
aO:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(p == 9) != 0 {
		goto aP
	}
	db = d
aQ:
	hG = m.G1
	if hG == 0 {
		goto aR
	}
	dc = bv
	fj = b8
	dd = db
	fk = a3
	K = an
	L = a4
	N = a5
	O = a6
	P = f
aS:
	hH = m.G1
	if hH == 0 {
		goto aT
	}
	dg = dc
	dh = fj
	G = dd
	ao = fk
aU:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(p == 10) != 0 {
		goto aV
	}
	k = dg
aW:
	hL = m.G1
	if hL == 0 {
		goto aX
	}
	dm = dh
aY:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(p == 11) != 0 {
		goto aZ
	}
	bx = dm
a0:
	hS = m.G1
	if hS == 0 {
		goto a1
	}
	by = bx
a2:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(p == 12) != 0 {
		goto a3
	}
	bz = ao
a4:
	hX = m.G1
	if hX == 0 {
		goto a5
	}
	dn = by
	ca = bz
a6:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(p == 13) != 0 {
		goto a7
	}
	cb = dn
a8:
	h2 = m.G1
	if h2 == 0 {
		goto a9
	}
	R = k
	q = cb
	H = G
	I = ca
	J = K
	r = L
	s = N
	t = O
	u = P
b:
	h3 = m.G1
	if h3 == 0 {
		goto ba
	}
	do = R
	cc = H
bb:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(p == 14) != 0 {
		goto bc
	}
	cd = do
bd:
	h8 = m.G1
	if h8 == 0 {
		goto be
	}
	fv = cd
	fw = q
	a8 = cc
	dp = I
	dq = J
	a9 = r
	ba = s
	bb = t
	bc = u
bf:
	h9 = m.G1
	if h9 == 0 {
		goto bg
	}
	dt = fv
	ce = fw
bh:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(p == 15) != 0 {
		goto bi
	}
	du = dt
bj:
	ie = m.G1
	if ie == 0 {
		goto bk
	}
	ax = ce
	ap = a8
	ay = a9
	az = ba
	aA = bb
	aB = bc
d:
	ig = m.G1
	if ig == 0 {
		goto bl
	}
	fy = ax
	fz = ap
	fA = ay
	fB = az
	fC = aA
	fD = aB
bm:
	ih = m.G1
	if ih == 0 {
		goto bn
	}
	fI = fy
bo:
	ij = m.G1
	if ij == 0 {
		goto bp
	}
n:
	ik = m.G1
	if ik == 0 {
		goto bq
	}
k:
	il = m.G1
	if il == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 80
	fN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = fO
	ch = f7
	aC = fP
	dA = fQ
	dB = fR
	dC = fS
	bC = fT
	dD = fU
	dE = fV
	dF = fX
	dG = fW
	dH = fY
	dI = f0
	dJ = fZ
	dK = f1
	dL = f2
	dM = f3
	dN = f4
	dO = f5
	dP = f6
	goto q
a:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = E
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = D
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 80
	m.StepsLeft = b
	return 0
r:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	dQ = ge
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(cg)))
	if X&3 == 0 {
		aD = X
		goto g
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if gg == 0 {
		goto bs
	}
	bD = X + 1
	if bD&3 == 0 {
		aD = bD
		goto g
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if gh == 0 {
		bd = bD
		goto h
	}
	bE = X + 2
	if bE&3 == 0 {
		aD = bE
		goto g
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if gi == 0 {
		bd = bE
		goto h
	}
	dR = 3
	bF = X + dR
	if bF&dR == 0 {
		aD = bF
		goto g
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if gj == 0 {
		bd = bF
		goto h
	}
	ci = X + 4
	if ci&3 != 0 {
		bd = ci
		goto h
	}
	aD = ci
g:
	dS = aD - 5
	dT = aD - 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 4
	dV = dS + dU
	cj = dT + dU
	dW = *(*int32)(unsafe.Add(a, uint32(cj)))
	dX = -2139062144
	if (16843008-dW|dW)&dX == dX {
		dS = dV
		dT = cj
		goto bt
	}
	dY = dV
	ck = cj
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 1
	d0 = dY + dZ
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if gk != 0 {
		dY = d0
		ck = ck + dZ
		goto bu
	}
	bd = d0
h:
	d1 = bd - X
bv:
	Y = *(*int32)(unsafe.Add(a, uint32(ch)))
	if Y&3 == 0 {
		aE = Y
		goto i
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if gl == 0 {
		goto bw
	}
	bG = Y + 1
	if bG&3 == 0 {
		aE = bG
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if gm == 0 {
		be = bG
		goto j
	}
	bH = Y + 2
	if bH&3 == 0 {
		aE = bH
		goto i
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if gn == 0 {
		be = bH
		goto j
	}
	d2 = 3
	bI = Y + d2
	if bI&d2 == 0 {
		aE = bI
		goto i
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if gp == 0 {
		be = bI
		goto j
	}
	cl = Y + 4
	if cl&3 != 0 {
		be = cl
		goto j
	}
	aE = cl
i:
	d3 = aE - 5
	d4 = aE - 4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = 4
	d6 = d3 + d5
	cm = d4 + d5
	d7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	d8 = -2139062144
	if (16843008-d7|d7)&d8 == d8 {
		d3 = d6
		d4 = cm
		goto bx
	}
	d9 = d6
	cn = cm
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = 1
	eb = d9 + ea
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if gq != 0 {
		d9 = eb
		cn = cn + ea
		goto by
	}
	be = eb
j:
	ec = be - Y
bz:
	co = d1
	aF = X
	bJ = Y
	cp = ec
	cq = aC & 4
	cr = aC & 1
	goto u
bs:
	d1 = 0
	goto bv
bw:
	ec = 0
	goto bz
v:
	if cq != 0 {
		ct = bC
		goto o
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if gs != 46 {
		ct = bC
		goto o
	}
	if cr == 0 {
		goto bA
	}
	cs = aF
bB:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if gu != 46 {
		goto k
	}
	ct = cs
o:
	ed = 0
	ee = ct
	ef = ed
	eg = co + aF
	eh = bJ + cp
	ei = aC & 2
	ej = aC & 8
	ek = ed
	goto w
bA:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cs = base.B2i32(gt == 92) + aF
	goto bB
x:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	el = gw
	goto y
A:
	en = cu & 255
	aR = en
	bN = base.B2i32(en == 42)
	goto B
C:
	if bN != 0 {
		fy = bN
		fz = d
		fA = ad
		fB = Z
		fC = ab
		fD = ae
		goto bm
	}
	bO = base.B2i32(aR == 63)
	goto D
E:
	if bO != 0 {
		fv = aR
		fw = bO
		a8 = d
		dp = bM
		dq = bg
		a9 = ad
		ba = Z
		bb = ab
		bc = ae
		goto bf
	}
	bh = base.B2i32(aR != 91)
	goto F
G:
	if bh != 0 {
		dc = aR
		fj = bh
		dd = d
		fk = bM
		K = bg
		L = ad
		N = Z
		O = ab
		P = ae
		goto aS
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bP == 0 {
		ax = bh
		ap = d
		ay = ad
		az = Z
		aA = ab
		aB = ae
		goto d
	}
	eo = base.B2i32(bP == 47)
	if eo&base.B2i32(aN != 0) != 0 {
		ax = eo
		ap = d
		ay = ad
		az = Z
		aA = ab
		aB = ae
		goto d
	}
	bi = d + 1
	gB = base.B2i32(uint32(F) <= uint32(bi))
	if uint32(F) <= uint32(bi) {
		R = bi
		q = gB
		H = d
		I = bP
		J = bg
		r = ad
		s = Z
		t = ab
		u = ae
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cv != 94 {
		goto bC
	}
bD:
	ep = d + 2
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	eq = ep
	cw = gC
	er = 1
bE:
	bQ = eq
	cx = cw
	bR = bP
	cy = 0
	bS = base.B2i32(cw&255 != 93)
	f = er
	goto H
bC:
	if cv != 33 {
		eq = bi
		cw = cv
		er = 0
		goto bE
	}
	goto bD
I:
	if bS == 0 {
		goto bF
	}
	eu = bQ
	ev = cx
	ew = bR
	ex = cy
bG:
	ey = eu
	ez = ev
	eA = ew
	eB = ex
	o = S - c
	goto J
bF:
	cz = 93
	es = base.B2i32(bR == cz) & base.B2i32(uint32(c) < uint32(S))
	cA = bQ + 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	et = base.B2i32(bT == cz)
	if bT == cz {
		b6 = cA
		fh = bT
		a3 = et
		an = es
		a4 = bS
		a5 = Z
		a6 = ab
		goto aM
	}
	eu = cA
	ev = bT
	ew = et
	ex = es
	goto bG
L:
	cD = 0
	cE = base.B2i32(bL == cD)
	cF = cE&base.B2i32(cC&255 == 92) + cB
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	eE = base.B2i32(eD == cD)
	if eD == cD {
		R = eE
		q = cF
		H = d
		I = bU
		J = T
		r = cE
		s = bV
		t = o
		u = f
		goto b
	}
	cG = eE
	i = cF
	as = cE
	goto M
N:
	m.StepsLeft = b - 1
	gG = Fn3608(m, i, F, n)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		v = cG
		w = i
		x = d
		y = bU
		z = T
		A = as
		B = bV
		C = o
		D = f
		E = 0
		goto a
	}
	Q = gG
	goto O
P:
	bj = i + Q
	gJ = base.B2i32(uint32(F) <= uint32(bj))
	if uint32(F) <= uint32(bj) {
		R = bj
		q = i
		H = d
		I = Q
		J = T
		r = as
		s = gJ
		t = o
		u = f
		goto b
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	af = bj
	bW = base.B2i32(gK != 45)
	goto Q
R:
	if bW != 0 {
		ag = af
		aU = i
		ah = Q
		bn = T
		ai = as
		aj = bW
		goto l
	}
	eG = af + 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if cH == 93 {
		ag = af
		aU = i
		ah = Q
		bn = T
		ai = as
		aj = cH
		goto l
	}
	cI = as & base.B2i32(cH == 92)
	if cI != 0 {
		goto bH
	}
	eH = 1
bI:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+af))))
	eJ = base.B2i32(eI == 0)
	if eI == 0 {
		R = af
		q = i
		H = d
		I = Q
		J = T
		r = cI
		s = eJ
		t = o
		u = f
		goto b
	}
	eK = af + 2
	if cI != 0 {
		goto bJ
	}
	eL = eG
bK:
	cJ = eK
	g = eL
	cK = eJ
	goto S
bH:
	eH = 2
	goto bI
bJ:
	eL = eK
	goto bK
T:
	m.StepsLeft = b - 1
	gN = Fn3608(m, g, F, n)
	a = m.M
	b = m.StepsLeft
	eM = 1
	gO = m.G1
	if gO == eM {
		v = cJ
		w = i
		x = d
		y = Q
		z = T
		A = g
		B = cK
		C = o
		D = f
		E = eM
		goto a
	}
	j = gN
	goto U
V:
	bX = g + j
	if T != 0 {
		aX = bX
		aY = i
		aZ = Q
		a0 = T
		a1 = g
		a2 = j
		goto f
	}
	bY = base.B2i32(o < Q)
	if bY == 0 {
		goto bL
	}
bM:
	eQ = base.B2i32(o < j)
	if eQ == 0 {
		goto bN
	}
	eV = eQ
bO:
	U = bX
	cT = eV
	bZ = bY
	goto W
bL:
	if Q != 0 {
		goto bP
	}
bQ:
	cO = 0
bR:
	gS = base.B2i32(cO == 0)
	if cO == 0 {
		aX = bX
		aY = i
		aZ = gS
		a0 = bY
		a1 = g
		a2 = j
		goto f
	}
	goto bM
bP:
	cL = i
	cM = c
	eN = Q
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	eO = gQ - gR
	if eO != 0 {
		cO = eO
		goto bR
	}
	cN = 1
	eP = eN - cN
	if eP != 0 {
		cL = cL + cN
		cM = cM + cN
		eN = eP
		goto bS
	}
	goto bQ
bN:
	if j != 0 {
		goto bT
	}
bU:
	cS = 0
bV:
	eU = base.B2i32(cS == 0)
	if cS == 0 {
		aX = bX
		aY = i
		aZ = eU
		a0 = bY
		a1 = g
		a2 = j
		goto f
	}
	eV = eU
	goto bO
bT:
	cP = g
	cQ = c
	eR = j
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	eS = gT - gU
	if eS != 0 {
		cS = eS
		goto bV
	}
	cR = 1
	eT = eR - cR
	if eT != 0 {
		cP = cP + cR
		cQ = cQ + cR
		eR = eT
		goto bW
	}
	goto bU
X:
	m.StepsLeft = b - 1
	gW = Fn3611(m, c, S, 0, n)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		v = U
		w = i
		x = d
		y = cT
		z = bZ
		A = g
		B = j
		C = o
		D = f
		E = 2
		goto a
	}
	V = gW
	goto Y
Z:
	if ar != 0 {
		b1 = i
		eX = bZ
		goto ai
	}
	aS = 0
	goto aa
ab:
	m.StepsLeft = b - 1
	g0 = Fn3611(m, i, F, 0, n)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		v = U
		w = i
		x = d
		y = V
		z = aS
		A = g
		B = j
		C = o
		D = f
		E = 3
		goto a
	}
	b0 = g0
	goto ac
ad:
	eW = base.B2i32(uint32(V) < uint32(b0))
	if uint32(V) < uint32(b0) {
		ac = U
		av = eW
		aw = V
		ak = aS
		al = g
		am = j
		goto c
	}
	cU = eW
	goto ae
af:
	m.StepsLeft = b - 1
	g4 = Fn3611(m, g, F, 0, n)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		v = U
		w = cU
		x = d
		y = V
		z = aS
		A = g
		B = j
		C = o
		D = f
		E = 4
		goto a
	}
	cV = g4
	goto ag
aj:
	if uint32(V) <= 127 {
		goto bX
	}
	eY = V
bY:
	at = eY
	bk = 0
	goto ak
bX:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[53]))))
	eY = g8
	goto bY
al:
	m.StepsLeft = b - 1
	ha = Fn3611(m, b1, F, 0, n)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		v = U
		w = b1
		x = d
		y = at
		z = bk
		A = g
		B = j
		C = o
		D = f
		E = 5
		goto a
	}
	bl = ha
	goto am
an:
	if uint32(bl) <= 127 {
		goto bZ
	}
	cW = bl
b0:
	eZ = base.B2i32(uint32(at) < uint32(cW))
	if uint32(at) < uint32(cW) {
		ac = U
		av = eZ
		aw = at
		ak = bk
		al = g
		am = j
		goto c
	}
	cX = eZ
	goto ao
bZ:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[53]))))
	cW = hd
	goto b0
ap:
	m.StepsLeft = b - 1
	hf = Fn3611(m, g, F, 0, n)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		v = U
		w = cX
		x = d
		y = at
		z = bk
		A = g
		B = j
		C = o
		D = f
		E = 6
		goto a
	}
	bm = hf
	goto aq
ar:
	if uint32(bm) <= 127 {
		goto b1
	}
	e0 = bm
b2:
	e1 = e0
	goto as
b1:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[53]))))
	e0 = hi
	goto b2
at:
	e2 = base.B2i32(uint32(aT) <= uint32(b2))
	if uint32(aT) <= uint32(b2) {
		aX = U
		aY = e2
		aZ = aT
		a0 = b3
		a1 = g
		a2 = j
		goto f
	}
	c5 = U
	c6 = e2
	c7 = aT
	e8 = b3
	c8 = g
	c9 = j
	goto aw
au:
	if bn != 0 {
		aX = ag
		aY = aU
		aZ = ah
		a0 = bn
		a1 = ai
		a2 = aj
		goto f
	}
	cY = base.B2i32(o < ah)
	if cY == 0 {
		goto b3
	}
	if ar != 0 {
		au = ag
		b4 = aU
		bp = ah
		da = cY
		aV = ai
		aW = aj
		goto m
	}
	e7 = cY
	goto av
b3:
	if ah != 0 {
		goto b4
	}
b5:
	bo = 0
b6:
	c2 = 0
	c3 = base.B2i32(bo == c2)
	c4 = base.B2i32(ar == c2)
	if ar == c2 {
		ac = ag
		av = bo
		aw = c4
		ak = c3
		al = ai
		am = aj
		goto c
	}
	e6 = base.B2i32(bo == 0)
	if bo == 0 {
		ac = ag
		av = e6
		aw = c4
		ak = c3
		al = ai
		am = aj
		goto c
	}
	au = ag
	b4 = e6
	bp = c4
	da = c3
	aV = ai
	aW = aj
	goto m
b4:
	cZ = aU
	c0 = c
	e3 = ah
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	e4 = hl - hm
	if e4 != 0 {
		bo = e4
		goto b6
	}
	c1 = 1
	e5 = e3 - c1
	if e5 != 0 {
		cZ = cZ + c1
		c0 = c0 + c1
		e3 = e5
		goto b7
	}
	goto b5
ax:
	ac = c5
	av = c6
	aw = c7
	ak = 0
	al = c8
	am = c9
	goto c
ay:
	bq = da
	goto az
aA:
	m.StepsLeft = b - 1
	hq = Fn3611(m, c, S, 0, n)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		v = au
		w = b4
		x = d
		y = bp
		z = bq
		A = aV
		B = aW
		C = o
		D = f
		E = 7
		goto a
	}
	br = hq
	goto aB
aC:
	if uint32(br) <= 127 {
		goto b8
	}
	e9 = br
b9:
	bs = e9
	goto aD
b8:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[53]))))
	e9 = ht
	goto b9
aE:
	m.StepsLeft = b - 1
	hv = Fn3611(m, au, F, 0, n)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		v = au
		w = bs
		x = d
		y = bp
		z = bq
		A = aV
		B = aW
		C = o
		D = f
		E = 8
		goto a
	}
	bt = hv
	goto aF
aG:
	if uint32(bt) <= 127 {
		goto ca
	}
	bu = bt
cb:
	fa = base.B2i32(bu != bs)
	if bu != bs {
		ac = au
		av = fa
		aw = bu
		ak = bq
		al = aV
		am = aW
		goto c
	}
	fb = fa
	fc = bu
	goto aH
ca:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[53]))))
	bu = hy
	goto cb
aI:
	fd = a0
	goto aJ
aK:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	fe = base.B2i32(b5 != 93)
	if b5 != 93 {
		cB = ac
		cC = b5
		bU = fe
		T = ak
		eC = al
		bV = am
		goto K
	}
	ff = b5
	fg = fe
	goto aL
aN:
	hC = base.B2i32(an == f)
	if an == f {
		R = b6
		q = hC
		H = d
		I = a3
		J = an
		r = a4
		s = a5
		t = a6
		u = f
		goto b
	}
	b7 = b6 + 1
	fi = base.B2i32(b7 == 0)
	if b7 == 0 {
		R = b7
		q = fi
		H = d
		I = a3
		J = an
		r = a4
		s = a5
		t = a6
		u = f
		goto b
	}
	bv = b7
	b8 = fi
	goto aO
aP:
	m.StepsLeft = b - 1
	hE = Fn3608(m, c, S, n)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		v = bv
		w = b8
		x = d
		y = a3
		z = an
		A = a4
		B = a5
		C = a6
		D = f
		E = 9
		goto a
	}
	db = hE
	goto aQ
aR:
	aG = bv
	aH = b8
	aq = bv
	aI = a3
	c = db + c
	aJ = an
	aK = a4
	aL = W
	aM = a5
	aO = aa
	aP = a6
	aQ = f
	goto e
aT:
	a7 = dd + base.B2i32(bL == 0)&base.B2i32(dc == 92)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fl != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(bf))) = a7
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if fn == 0 {
		goto ce
	}
	if aN == 0 {
		goto k
	}
	m.StepsLeft = b
	return base.B2i32(fn != 47)
cf:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	de = base.B2i32(b9 == 0)
	if b9 == 0 {
		R = b9
		q = bw
		H = a7
		I = de
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	df = bw & base.B2i32(b9 == 47)
	if df != 0 {
		R = df
		q = bw
		H = a7
		I = de
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	dg = df
	dh = bw
	G = a7
	ao = de
	goto aU
cc:
	fm = 0
	bw = base.B2i32(aN != fm)
	if bw&base.B2i32(fl == 47) == fm {
		goto cf
	}
	goto cd
ce:
	m.StepsLeft = b
	return 0
aV:
	m.StepsLeft = b - 1
	hJ = Fn3609(m, G, F, n)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		v = dg
		w = dh
		x = G
		y = ao
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 10
		goto a
	}
	k = hJ
	goto aW
aX:
	hM = base.B2i32(k <= 0)
	if k <= 0 {
		R = k
		q = hM
		H = G
		I = ao
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	if S-c < k {
		goto cg
	}
	if k != 0 {
		goto ch
	}
ci:
	dl = 0
cj:
	if dl == 0 {
		aG = k
		aH = dl
		aq = k + G
		aI = ao
		c = k + c
		aJ = K
		aK = L
		aL = W
		aM = N
		aO = aa
		aP = O
		aQ = P
		goto e
	}
cg:
	fr = base.B2i32(ar == 0)
	if ar == 0 {
		R = k
		q = fr
		H = G
		I = ao
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	dm = fr
	goto aY
ch:
	di = G
	dj = c
	fo = k
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	fp = hN - hO
	if fp != 0 {
		dl = fp
		goto cj
	}
	dk = 1
	fq = fo - dk
	if fq != 0 {
		di = di + dk
		dj = dj + dk
		fo = fq
		goto ck
	}
	goto ci
aZ:
	m.StepsLeft = b - 1
	hQ = Fn3611(m, G, F, 0, n)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		v = k
		w = dm
		x = G
		y = ao
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 11
		goto a
	}
	bx = hQ
	goto a0
a1:
	if uint32(bx) <= 127 {
		goto cl
	}
	fs = bx
cm:
	by = fs
	goto a2
cl:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[53]))))
	fs = hT
	goto cm
a3:
	m.StepsLeft = b - 1
	hV = Fn3611(m, c, S, 0, n)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		v = k
		w = by
		x = G
		y = ao
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 12
		goto a
	}
	bz = hV
	goto a4
a5:
	if uint32(bz) <= 127 {
		goto cn
	}
	bA = bz
co:
	ft = base.B2i32(bA != by)
	if bA != by {
		R = k
		q = ft
		H = G
		I = bA
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	dn = ft
	ca = bA
	goto a6
cn:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[53]))))
	bA = hY
	goto co
a7:
	m.StepsLeft = b - 1
	h0 = Fn3608(m, c, S, n)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		v = k
		w = dn
		x = G
		y = ca
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 13
		goto a
	}
	cb = h0
	goto a8
a9:
	aG = k
	aH = cb
	aq = k + G
	aI = ca
	c = cb + c
	aJ = K
	aK = L
	aL = W
	aM = N
	aO = aa
	aP = O
	aQ = P
	goto e
ba:
	if aa == 0 {
		ax = q
		ap = H
		ay = r
		az = s
		aA = t
		aB = u
		goto d
	}
	h4 = base.B2i32(W == 0)
	if W == 0 {
		ax = q
		ap = H
		ay = r
		az = s
		aA = t
		aB = u
		goto d
	}
	do = h4
	cc = aa
	goto bb
bc:
	m.StepsLeft = b - 1
	h6 = Fn3608(m, W, S, n)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		v = do
		w = q
		x = cc
		y = I
		z = J
		A = r
		B = s
		C = t
		D = u
		E = 14
		goto a
	}
	cd = h6
	goto bd
be:
	fu = cd + W
	aG = cd
	aH = q
	aq = cc
	aI = I
	c = fu
	aJ = J
	aK = r
	aL = fu
	aM = s
	aO = aa
	aP = t
	aQ = u
	goto e
bg:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ia = base.B2i32(dr == 0)
	if dr == 0 {
		ax = ia
		ap = a8
		ay = a9
		az = ba
		aA = bb
		aB = bc
		goto d
	}
	ds = base.B2i32(aN != 0)
	fx = ds & base.B2i32(dr == 47)
	if fx != 0 {
		ax = ds
		ap = a8
		ay = a9
		az = ba
		aA = bb
		aB = bc
		goto d
	}
	dt = fx
	ce = ds
	goto bh
bi:
	m.StepsLeft = b - 1
	ic = Fn3608(m, c, S, n)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		v = dt
		w = ce
		x = a8
		y = dp
		z = dq
		A = a9
		B = ba
		C = bb
		D = bc
		E = 15
		goto a
	}
	du = ic
	goto bj
bk:
	aG = du
	aH = ce
	aq = a8 + 1
	aI = dp
	c = du + c
	aJ = dq
	aK = a9
	aL = W
	aM = ba
	aO = aa
	aP = bb
	aQ = bc
	goto e
bl:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap
	goto n
bn:
	dv = fz + 1
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	bB = dv + 1
	if dw == 42 {
		dv = bB
		goto cp
	}
	cf = bB - 1
	if dw == 92 {
		goto cq
	}
	fE = cf
cr:
	if bL != 0 {
		goto cs
	}
	dx = fE
ct:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if fF != 0 {
		goto cu
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(bf))) = dx
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
	m.StepsLeft = b
	return 0
cq:
	fE = bB
	goto cr
cw:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fH != 0 {
		goto cx
	}
cy:
	fI = bB
	goto bo
cs:
	dx = cf
	goto ct
cu:
	fG = 0
	dy = base.B2i32(aN != fG)
	if dy&base.B2i32(fF == 47) == fG {
		goto cw
	}
	goto cv
cx:
	dz = base.B2i32(fH == 47)
	ii = base.B2i32(dz&dy == 0)
	if dz&dy == 0 {
		cu = dw
		em = bB
		d = cf
		bM = ii
		bg = dz
		ad = fA
		W = c
		Z = fB
		aa = cf
		ab = fC
		ae = fD
		goto z
	}
	goto cy
bp:
	*(*int32)(unsafe.Add(a, uint32(bf))) = fI - 1
	goto n
bq:
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
	goto k
br:
	m.StepsLeft = b
	return 1
}
func Fn4460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cV, cW, cX, cY, cZ, s, c0, c1, c2, c3, c4, c5, c6, i, H int32
	var A, j, I, bz, bA, c7, c8, c9, da, db, dc, dd, J, de, df, bB int32
	var bC, aW, K, az, dg, L, dh, bD, di, k, aX, bE, e, dj, dk, aY int32
	var bF, dl, aZ, N, bG, dm, bH, aA, O, aB, dn, a0, a1, a2, a3, do int32
	var bI, dp, dq, bJ, f, aC, dr, bK, P, bL, ds, dt, du, bM, bN, dv int32
	var bO, dw, bP, dx, Q, t, dy, dz, R, bQ, dA, dB, dC, dD, dE, dF int32
	var l, dG, dH, dI, dJ, dK, dL, dM, dN, bR, bS, c, bT, B, aD, bU int32
	var aE, dO, dP, dQ, dR, dS, dT, dU, C, dV, dW, bV, bW, bX, dX, S int32
	var T, u, aF, dY, n, dZ, a4, U, bY, bZ, d0, a5, b0, a6, a7, a8 int32
	var d1, b1, b2, d2, d3, aG, V, W, d4, b3, aH, d5, b4, d6, d7, d8 int32
	var a9, ba, X, D, d9, bb, b5, ea, bc, v, Y, eb, b6, aI, Z, aJ int32
	var ec, ed, bd, be, bf, bg, ee, ef, eg, b7, o, b8, eh, aa, b9, ei int32
	var ej, ek, ca, cb, el, cc, em, cd, en, eo, ce, ep, cf, cg, ch, ci int32
	var cj, eq, er, es, ab, ac, ad, ae, af, ag, et, eu, ev, ew, ex, ey int32
	var p, ez, eA, eB, ck, cl, eC, bh, eD, bi, eE, ah, eF, eG, eH, eI int32
	var eJ, q, eK, eL, eM, eN, eO, eP, eQ, eR, cm, cn, d, co, aK, E int32
	var cp, aL, eS, eT, eU, eV, eW, eX, eY, F, eZ, e0, cq, cr, cs, e1 int32
	var ai, aj, w, aM, e2, ak, e3, bj, al, ct, cu, e4, bk, cv, bl, bm int32
	var bn, e5, cw, cx, e6, e7, x, am, an, e8, cy, aN, e9, cz, fa, fb int32
	var fc, bo, bp, G, ao, fd, bq, cA, fe, br, y, ap, ff, cB, aO, aq int32
	var aP, fg, fh, bs, bt, bu, bv, fi, fj, fk, cC, g, cD, fl, cE, ar int32
	var cF, fm, fn, fo, cG, cH, fp, cI, fq, cJ, fr, bw, fs, cK, cL, ft int32
	var cM, fu, cN, fv, cO, cP, cQ, cR, cS, fw, fx, fy, as, at, au, av int32
	var aw, ax, fz, fA, fB, fC, fD, fE, r, fF, fG, fH, cT, fI, cU, ay int32
	var aQ, fJ, bx, aR, by, fK, fL, fM, fN, aS, aT, aU, aV, fO, fP, fQ int32
	var fR, fS, fT, z, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3 int64
	h = 0
	cV = m.G1
	if cV == 2 {
		goto n
	}
	i = l0
	H = l1
	A = l2
	j = l3
	I = l4
	bz = h
	bA = h
o:
	c7 = m.G1
	if c7 == 2 {
		goto p
	}
	J = h
q:
	de = m.G1
	if de == 0 {
		goto r
	}
	aW = h
	K = bz
	az = bA
s:
	dg = m.G1
	if dg == 0 {
		goto t
	}
	k = I
	aX = l5
	bE = aW
	e = az
u:
	dj = m.G1
	if dj == 0 {
		goto v
	}
	aZ = j
	N = aX
	bG = bE
w:
	dm = m.G1
	if dm == 0 {
		goto x
	}
	a2 = aZ
	a3 = k
y:
	do = m.G1
	bI = 0
	if base.B2i32(do == bI)|base.B2i32(J == bI) != 0 {
		goto z
	}
	bJ = a2
A:
	f = bJ
	aC = a3
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	Q = f
	t = aC
d:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto D
	}
	R = base.B2i32(Q == 0)
E:
	if R != 0 {
		goto F
	}
	bQ = 1
G:
	if bQ != 0 {
		goto H
	}
	bi = R
I:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(J == 2) != 0 {
		goto J
	}
	cU = bi
K:
	ay = cU
	aQ = t
e:
	fJ = m.G1
	if fJ == 0 {
		goto L
	}
	bx = ay
	aR = aQ
	by = e
f:
	fK = m.G1
	if fK == 0 {
		goto M
	}
N:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(J == 3) != 0 {
		goto O
	}
P:
	fN = m.G1
	if fN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	i = c0
	H = c1
	A = c2
	j = c3
	I = c4
	bz = c6
	bA = c5
	goto o
c:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aV
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = K
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 28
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
	J = dd
	goto q
r:
	df = m.G0
	bB = df - 16
	m.G0 = bB
	bC = I + 7
	aW = base.B2i32(519 < uint32(bC))
	K = bB
	az = bC
	goto s
t:
	if aW != 0 {
		bx = j
		aR = I
		by = az
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[54]))))
	dh = base.B2i32(5 <= uint32(L))
	if 5 <= uint32(L) {
		bx = j
		aR = I
		by = L
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bD
	di = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	k = bD
	aX = di & 64
	bE = dh
	e = L
	goto u
v:
	if aX != 0 {
		Q = j
		t = k
		goto d
	}
	if j == 0 {
		Q = j
		t = k
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if dk != 0 {
		Q = j
		t = k
		goto d
	}
	aY = e*88 + i
	bF = *(*int32)(unsafe.Add(a, uint32(aY+60)))
	dl = *(*int32)(unsafe.Add(a, uint32(aY - -64)))
	aZ = bF
	N = aY + 24
	bG = base.B2i32(uint32(bF) < uint32(dl))
	goto w
x:
	if bG == 0 {
		goto R
	}
	O = aZ
S:
	*(*int32)(unsafe.Add(a, uint32(N+36))) = O + k
	aB = N + 16
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = dn + 1
	if O != 0 {
		f = O
		aC = aB
		goto B
	}
	a0 = O
	a1 = aB
g:
	a2 = a0
	a3 = a1
	goto y
R:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i+1400))))
	if bH != 0 {
		a0 = bH
		a1 = k
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N+44)))
	if aA == 0 {
		a0 = aA
		a1 = k
		goto g
	}
	fX = *(*int64)(unsafe.Add(a, uint32(aA+4)))
	*(*int64)(unsafe.Add(a, uint32(N+40))) = fX
	O = aA
	goto S
z:
	m.StepsLeft = b - 1
	dp = Fn4662(m, i, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aS = a2
		aT = a3
		aU = e
		aV = 0
		goto c
	}
	bJ = dp
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(f+4))) = H
	if A&256 == bK {
		ay = f
		aQ = aC
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bL = P + 28
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dt = ds | 16
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dt)
	fY = *(*int64)(unsafe.Add(a, uint32(P+8)))
	du = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bM = base.I32_wrap_i64(int64(uint64(fY*base.I64_extend_i32_u(f-du)) >> 48))
	bN = P + int32(uint32(bM)>>3)&8188 + 1340
	dv = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = int32(int64(dv) | int64(bO<<(uint(bM)%32)))
	dw = *(*int32)(unsafe.Add(a, uint32(P+36)))
	bP = dw + 512
	dx = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = dx + bO
	ay = f
	aQ = aC
	goto e
D:
	R = Q
	goto E
F:
	bQ = dy
	goto G
H:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(J == 1) != 0 {
		goto T
	}
	bh = R
U:
	eD = m.G1
	if eD == 0 {
		ay = bh
		aQ = t
		goto e
	}
	bi = bh
	goto I
T:
	dB = m.G1
	if dB == 2 {
		goto V
	}
	bR = 0
	bS = h
	c = i
	bT = h
	B = e
	aD = H
	bU = h
	aE = A
W:
	dO = m.G1
	if dO == 2 {
		goto X
	}
	C = h
Y:
	dV = m.G1
	if dV == 0 {
		goto Z
	}
	S = bR
	T = bS
	u = bT
	aF = bU
aa:
	dY = m.G1
	if dY == 0 {
		goto ab
	}
	n = T
ac:
	dZ = m.G1
	if dZ == 0 {
		goto ad
	}
	a6 = S
	a7 = aD
	a8 = aE
ae:
	d1 = m.G1
	b1 = 0
	if base.B2i32(d1 == b1)|base.B2i32(C == b1) != 0 {
		goto af
	}
ag:
	d3 = m.G1
	if d3 == 0 {
		goto ah
	}
	aG = a6
	V = a7
	W = a8
ai:
	d4 = m.G1
	if d4 == 0 {
		goto aj
	}
	aH = aG
ak:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(C == 1) != 0 {
		goto al
	}
am:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(C == 2) != 0 {
		goto an
	}
ao:
	a9 = aH
	ba = n
	X = V
	D = W
h:
	d9 = m.G1
	if d9 == 0 {
		goto ap
	}
	bc = a9
	v = ba
	Y = u
aq:
	eb = m.G1
	if eb == 0 {
		goto ar
	}
	bf = bc
	bg = Y
as:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(C == 3) != 0 {
		goto at
	}
	b7 = bf
au:
	o = b7
	b8 = bg
av:
	eh = m.G1
	if eh == 0 {
		goto aw
	}
	cf = o
	cg = v
	ch = b8
	ci = X
	cj = D
ax:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(C == 4) != 0 {
		goto ay
	}
az:
	es = m.G1
	if es == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cl = 1
	eC = m.G1
	if eC == cl {
		aS = R
		aT = t
		aU = e
		aV = cl
		goto c
	}
	bh = ck
	goto U
V:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 32
	dF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bR = dN
	bS = dJ
	c = dH
	bT = dK
	B = dI
	aD = dG
	bU = dL
	aE = dM
	goto W
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ag
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aF
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 32
	ck = 0
	goto i
X:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	C = dU
	goto Y
Z:
	dW = m.G0
	bV = 16
	bW = dW - bV
	m.G0 = bW
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+bV))))
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	S = dX
	T = bX & 64
	u = bX
	aF = bW
	goto aa
ab:
	if T|S&1 == 0 {
		a9 = S
		ba = T
		X = aD
		D = aE
		goto h
	}
	n = base.B2i32(T == 0)
	goto ac
ad:
	if n != 0 {
		aG = S
		V = aD
		W = aE
		goto ai
	}
	a4 = u&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(c+16))) = uint16(a4)
	U = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = U
	bY = 0
	bZ = base.B2i32(U == bY)
	if bZ == bY {
		goto aB
	}
	b0 = bZ
aC:
	a6 = U
	a7 = b0
	a8 = a4
	goto ae
aB:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(U+84))))
	a5 = d0 & 4
	if a5 != 0 {
		cf = U
		cg = n
		ch = u
		ci = a5
		cj = a4
		goto ax
	}
	b0 = a5
	goto aC
af:
	b2 = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16872929, b2)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		ab = a6
		ac = n
		ad = u
		ae = a7
		af = a8
		ag = b2
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b3 = base.B2i32(aG&1 == 0)
	if aG&1 == 0 {
		a9 = b3
		ba = n
		X = V
		D = W
		goto h
	}
	aH = b3
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4497(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	d6 = m.G1
	if d6 == b4 {
		ab = aH
		ac = n
		ad = u
		ae = V
		af = W
		ag = b4
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn4558(m, c, 256)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		ab = aH
		ac = n
		ad = u
		ae = V
		af = W
		ag = 2
		goto a
	}
	goto ao
ap:
	bb = B*88 + c
	b5 = *(*int32)(unsafe.Add(a, uint32(bb+60)))
	ea = *(*int32)(unsafe.Add(a, uint32(bb - -64)))
	bc = b5
	v = bb + 24
	Y = base.B2i32(uint32(b5) < uint32(ea))
	goto aq
ar:
	if Y == 0 {
		goto aD
	}
	Z = bc
aE:
	aJ = v + 16
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec + 1
	ed = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(v+36))) = ed + Z
	if Z != 0 {
		o = Z
		b8 = aJ
		goto av
	}
	bd = Z
	be = aJ
j:
	bf = bd
	bg = be
	goto as
aD:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	if b6 != 0 {
		bd = b6
		be = Y
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if aI == 0 {
		bd = aI
		be = Y
		goto j
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(aI+4)))
	*(*int64)(unsafe.Add(a, uint32(v+40))) = fZ
	Z = aI
	goto aE
at:
	m.StepsLeft = b - 1
	ef = Fn4662(m, c, B)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ab = bf
		ac = v
		ad = bg
		ae = X
		af = D
		ag = 3
		goto a
	}
	b7 = ef
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+4))) = X
	if D&256 != 0 {
		goto aF
	}
aG:
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if eo == 1 {
		goto aH
	}
aI:
	m.G0 = aF + 16
	ck = o
	goto i
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	b9 = aa + 28
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ej = ei | 16
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ej)
	f0 = *(*int64)(unsafe.Add(a, uint32(aa+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ca = base.I32_wrap_i64(int64(uint64(f0*base.I64_extend_i32_u(o-ek)) >> 48))
	cb = aa + int32(uint32(ca)>>3)&8188 + 1340
	el = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = int32(int64(el) | int64(cc<<(uint(ca)%32)))
	em = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	cd = em + 512
	en = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = en + cc
	goto aG
aH:
	ce = c + B*88
	ep = *(*int32)(unsafe.Add(a, uint32(ce+60)))
	*(*int32)(unsafe.Add(a, uint32(ce - -64))) = ep
	goto aI
ay:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		ab = cf
		ac = cg
		ad = ch
		ae = ci
		af = cj
		ag = 4
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ah = 0
	eF = m.G1
	if eF == 2 {
		goto aJ
	}
	cm = ah
	cn = ah
	d = i
	co = ah
	aK = A
	E = e
	cp = ah
	aL = H
aK:
	eS = m.G1
	if eS == 2 {
		goto aL
	}
	F = ah
aM:
	eZ = m.G1
	if eZ == 0 {
		goto aN
	}
	ai = cm
	aj = cn
	w = co
	aM = cp
aO:
	e2 = m.G1
	if e2 == 0 {
		goto aP
	}
	ak = aj
aQ:
	e3 = m.G1
	if e3 == 0 {
		goto aR
	}
	bl = ai
	bm = aK
	bn = aL
aS:
	e5 = m.G1
	cw = 0
	if base.B2i32(e5 == cw)|base.B2i32(F == cw) != 0 {
		goto aT
	}
aU:
	e7 = m.G1
	if e7 == 0 {
		goto aV
	}
	x = bl
	am = bm
	an = bn
aW:
	e8 = m.G1
	if e8 == 0 {
		goto aX
	}
	aN = ak
aY:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(F == 1) != 0 {
		goto aZ
	}
a0:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(F == 2) != 0 {
		goto a1
	}
a2:
	bo = x
	bp = aN
	G = am
	ao = an
k:
	fd = m.G1
	if fd == 0 {
		goto a3
	}
	br = bo
	y = bp
	ap = w
a4:
	ff = m.G1
	if ff == 0 {
		goto a5
	}
	bu = br
	bv = ap
a6:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(F == 3) != 0 {
		goto a7
	}
	cC = bu
a8:
	g = cC
	cD = bv
a9:
	fl = m.G1
	if fl == 0 {
		goto ba
	}
	cO = g
	cP = y
	cQ = cD
	cR = G
	cS = ao
bb:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(F == 4) != 0 {
		goto bc
	}
bd:
	fy = m.G1
	if fy == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fI = m.G1
	if fI == 1 {
		aS = bi
		aT = t
		aU = e
		aV = 2
		goto c
	}
	cU = cT
	goto K
aJ:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 32
	eJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+24))
	eP = *(*int32)(unsafe.Add(a, uint32(q)+28))
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cm = eR
	cn = eN
	d = eL
	co = eO
	aK = eQ
	E = eM
	cp = eP
	aL = eK
	goto aK
b:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = ax
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = aM
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 32
	cT = 0
	goto l
aL:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	F = eY
	goto aM
aN:
	e0 = m.G0
	cq = 16
	cr = e0 - cq
	m.G0 = cr
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d+cq))))
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	ai = e1
	aj = cs & 64
	w = cs
	aM = cr
	goto aO
aP:
	if aj|ai&1 == 0 {
		bo = ai
		bp = aj
		G = aK
		ao = aL
		goto k
	}
	ak = base.B2i32(aj == 0)
	goto aQ
aR:
	if ak != 0 {
		x = ai
		am = aK
		an = aL
		goto aW
	}
	bj = w&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(d+16))) = uint16(bj)
	al = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = al
	ct = 0
	cu = base.B2i32(al == ct)
	if cu == ct {
		goto bf
	}
	cv = cu
bg:
	bl = al
	bm = bj
	bn = cv
	goto aS
bf:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+84))))
	bk = e4 & 4
	if bk != 0 {
		cO = al
		cP = ak
		cQ = w
		cR = bj
		cS = bk
		goto bb
	}
	cv = bk
	goto bg
aT:
	cx = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16872929, cx)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		as = bl
		at = ak
		au = w
		av = bm
		aw = bn
		ax = cx
		goto b
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cy = base.B2i32(x&1 == 0)
	if x&1 == 0 {
		bo = x
		bp = cy
		G = am
		ao = an
		goto k
	}
	aN = cy
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4497(m, d)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fa = m.G1
	if fa == cz {
		as = x
		at = aN
		au = w
		av = am
		aw = an
		ax = cz
		goto b
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4558(m, d, 256)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		as = x
		at = aN
		au = w
		av = am
		aw = an
		ax = 2
		goto b
	}
	goto a2
a3:
	bq = E*88 + d
	cA = *(*int32)(unsafe.Add(a, uint32(bq+60)))
	fe = *(*int32)(unsafe.Add(a, uint32(bq - -64)))
	br = cA
	y = bq + 24
	ap = base.B2i32(uint32(cA) < uint32(fe))
	goto a4
a5:
	if ap == 0 {
		goto bh
	}
	aq = br
bi:
	aP = y + 16
	fg = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg + 1
	fh = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(y+36))) = fh + aq
	if aq != 0 {
		g = aq
		cD = aP
		goto a9
	}
	bs = aq
	bt = aP
m:
	bu = bs
	bv = bt
	goto a6
bh:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d+1400))))
	if cB != 0 {
		bs = cB
		bt = ap
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aO == 0 {
		bs = aO
		bt = ap
		goto m
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(aO+4)))
	*(*int64)(unsafe.Add(a, uint32(y+40))) = f1
	aq = aO
	goto bi
a7:
	m.StepsLeft = b - 1
	fj = Fn4662(m, d, E)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		as = bu
		at = y
		au = bv
		av = G
		aw = ao
		ax = 3
		goto b
	}
	cC = fj
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ao
	cE = g & -65536
	if G&256 != 0 {
		goto bj
	}
bk:
	bw = *(*int32)(unsafe.Add(a, uint32(cE)))
	f3 = *(*int64)(unsafe.Add(a, uint32(bw+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	cK = base.I32_wrap_i64(int64(uint64(f3*base.I64_extend_i32_u(g-fs)) >> 48))
	cL = bw + int32(uint32(cK)>>3)&8188 + 60
	ft = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = int32(int64(ft) | int64(cM<<(uint(cK)%32)))
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if fu == cM {
		goto bl
	}
bm:
	m.G0 = aM + 16
	cT = g
	goto l
bj:
	ar = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = ar + 28
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	fn = fm | 16
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(fn)
	f2 = *(*int64)(unsafe.Add(a, uint32(ar+8)))
	fo = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	cG = base.I32_wrap_i64(int64(uint64(f2*base.I64_extend_i32_u(g-fo)) >> 48))
	cH = ar + int32(uint32(cG)>>3)&8188 + 1340
	fp = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = int32(int64(fp) | int64(cI<<(uint(cG)%32)))
	fq = *(*int32)(unsafe.Add(a, uint32(ar+36)))
	cJ = fq + 512
	fr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fr + cI
	goto bk
bl:
	cN = d + E*88
	fv = *(*int32)(unsafe.Add(a, uint32(cN+60)))
	*(*int32)(unsafe.Add(a, uint32(cN - -64))) = fv
	goto bm
bc:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		as = cO
		at = cP
		au = cQ
		av = cR
		aw = cS
		ax = 4
		goto b
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = K + 16
	m.StepsLeft = b
	return ay
M:
	*(*int32)(unsafe.Add(a, uint32(K))) = aR
	goto N
O:
	m.StepsLeft = b - 1
	Fn4013(m, 16959608, K)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aS = bx
		aT = aR
		aU = by
		aV = 3
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, cw, cx, cy, cz, cA, g, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, b, d, f, h, bi, w, ad, bj, au, bk, ae, x int32
	var av, cO, cP, cQ, cR, cS, cT, cU, t, cV, cW, bl, bm, aw, e, y int32
	var cX, bn, ax, cY, cZ, bo, c0, bp, c1, c2, bq, br, i, c3, bs, ay int32
	var z, c4, aQ, az, u, c5, aA, bt, c6, aB, bu, bv, aC, bw, bx, c7 int32
	var af, ag, ah, A, ai, B, c8, by, c9, da, bz, db, aj, dc, bA, bB int32
	var bC, C, dd, bD, bE, de, bF, bG, bH, bI, p, aD, j, aE, k, n int32
	var r, df, aF, aG, dg, dh, di, s, dj, o, aR, aS, aT, aU, aV, bJ int32
	var dk, aW, bK, dl, dm, bL, aH, bM, bN, bO, aX, bP, dn, aY, bQ, do int32
	var dp, bR, bS, bT, bU, bV, bW, bX, aZ, ak, bY, bZ, aI, D, aJ, aK int32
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
	ad = q
	bj = q
	au = q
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
	ah = az
	A = z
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
	j = bG
	aE = A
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
	ao = j
	ap = s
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
	ad = cI
	bj = cG
	au = cH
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
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = W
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
		a9 = ad
		ba = au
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
	cZ = *(*int32)(unsafe.Add(a, _consts[58]))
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
	c1 = Fn4725(m, d, 2612)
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
		W = ad
		X = au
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
		ao = ad
		ap = z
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
	ah = 4
	A = bx
	ai = aA
	B = aB
	goto z
Z:
	p = d
	aD = w
	j = az
	aE = z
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
	j = az
	aE = bw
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
	da = Fn4737(m, b, B, d, ag)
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
		W = ah
		X = A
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
		ao = ah
		ap = A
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
		j = ah
		aE = A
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
		W = j
		X = aG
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
		ci = j
		cj = s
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
		K = j
		L = s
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
		K = j
		L = s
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
	K = j
	L = s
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
	K = j
	L = s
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
		ao = aV
		ap = aH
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
	K = dv
	L = aH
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
	aI = bV
	D = bV
	aJ = 1
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = aI + 1
	b0 = aI + bZ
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
	if uint32(aJ) < uint32(D) {
		goto aK
	}
	b1 = aJ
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
	if aK != ak {
		aI = aK
		D = b3
		aJ = aJ + 1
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
	*(*int64)(unsafe.Add(a, uint32(bY+aI<<3))) = dW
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
	dz = Fn4748(m, b)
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
	dD = Fn7477(m, aP, d, f, h)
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
	dH = *(*int32)(unsafe.Add(a, _consts[59]))
	bf = dH
	goto V
W:
	m.StepsLeft = c - 1
	Fn3993(m, bf, 16841877, 0)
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
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, fD, fE, fF, fG, fH, n, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, a1, av, ae, af, a2, cX, cY, i, k, e, f, g, fU int32
	var fV, fW, fX, fY, fZ, f0, u, f1, cZ, c0, G, aw, f2, c1, f3, f4 int32
	var f5, f6, f7, ag, f8, f9, ga, gb, gc, gd, bP, l, ah, bQ, c2, V int32
	var ge, gf, gg, gh, gi, gj, gk, ai, gl, gm, c3, bR, c4, bS, a3, a4 int32
	var gn, c5, a5, gp, c6, gq, gr, gs, gt, gu, gv, gw, a6, gx, gy, gz int32
	var gA, gB, gC, gD, gE, c7, gF, gG, c8, gH, gI, gJ, gK, gL, gM, c9 int32
	var gN, gO, gP, gQ, gR, da, gS, a7, gT, a8, gU, a9, gV, gW, gX, gY int32
	var gZ, bT, g0, g1, g2, ax, db, dc, g3, g4, g5, g6, g7, g8, g9, ay int32
	var ha, hb, dd, de, W, df, az, hc, hd, he, dg, hf, hg, bU, hh, ba int32
	var hi, aA, hj, hk, dh, hl, bb, hm, di, hn, bc, ho, hp, hq, bV, hr int32
	var bW, hs, ht, hu, bd, be, bf, hv, hw, hx, hy, hz, hA, bX, hB, hC int32
	var hD, dj, dk, hE, dl, dm, bY, hF, dn, do, aj, ak, bZ, hG, b0, hH int32
	var hI, hJ, hK, hL, dp, hM, hN, b1, bg, hO, hP, hQ, hR, hS, hT, hU int32
	var bh, hV, dq, hW, hX, o, hY, hZ, h0, dr, h1, bi, h2, ds, h3, dt int32
	var h4, h5, b2, h6, b3, b4, b5, h7, h8, h9, ia, ib, ic, du, id, ie int32
	var ig, dv, ih, X, ii, ij, ik, il, im, in, io, H, ip, iq, ir, is int32
	var it, iu, iv, iw, ix, dw, dx, dy, aB, dz, dA, dB, dC, Y, iy, iz int32
	var iA, iB, iC, iD, iE, al, iF, iG, p, Z, b6, dD, iH, dE, dF, iI int32
	var dG, dH, dI, dJ, dK, dL, dM, iJ, dN, iK, b7, q, b8, aa, am, bj int32
	var ab, bk, iL, dO, iM, iN, J, iO, iP, iQ, iR, iS, iT, iU, dP, iV int32
	var iW, j, dQ, iX, iY, b9, iZ, i0, i1, i2, i3, i4, i5, i6, dR, i7 int32
	var dS, i8, ca, i9, dT, ja, jb, jc, jd, je, jf, jg, dU, jh, ji, jj int32
	var dV, dW, jk, an, jl, aC, jm, jn, aD, jo, aE, jp, jq, jr, js, jt int32
	var bl, ju, jv, jw, jx, bm, dX, dY, dZ, jy, jz, jA, jB, jC, jD, jE int32
	var d0, jF, jG, d1, d2, d3, d4, jH, d5, d6, d7, jI, jJ, jK, cb, d8 int32
	var cc, cd, ce, d9, ea, cf, jL, eb, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var bn, jU, jV, jW, ec, jX, cg, jY, jZ, bo, ch, j0, ed, ci, j1, j2 int32
	var j3, cj, j4, j5, j6, ee, ef, eg, ao, eh, ck, cl, cm, j7, j8, cn int32
	var j9, ei, co, cp, ej, ka, aF, kb, kc, bp, kd, ke, ek, el, kf, cq int32
	var kg, em, cr, kh, en, ki, kj, kk, kl, km, kn, ko, kp, cs, kq, kr int32
	var ks, kt, ku, kv, kw, eo, kx, ep, ky, ct, kz, eq, kA, kB, kC, kD int32
	var kE, kF, kG, er, kH, kI, kJ, kK, kL, kM, kN, kO, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, kP, kQ, kR, kS, kT, kU, I, kV, kW, kX, kY, kZ int32
	var cu, k0, k1, es, k2, cv, et, k3, eu, k4, k5, k6, k7, k8, aO, aP int32
	var aQ, aR, aS, k9, la, lb, lc, ld, le, ap, lf, lg, lh, ev, li, r int32
	var lj, bq, lk, br, ew, ll, c, cw, aT, lm, ex, ln, lo, ey, lp, cx int32
	var lq, s, lr, ls, bs, lt, bt, lu, lv, lw, lx, ly, aU, lz, lA, lB int32
	var lC, lD, ac, aV, ez, eA, eB, lE, lF, lG, lH, lI, lJ, lK, bu, lL int32
	var lM, eC, eD, aW, bv, aX, lN, eE, lO, eF, lP, lQ, bw, lR, lS, lT int32
	var bx, cy, lU, aq, lV, lW, eG, lX, cz, lY, eH, lZ, l5, l6, eI, l7 int32
	var cA, l8, eJ, by, l9, cB, cC, cD, ma, mb, mc, md, me, mf, aY, mg int32
	var mh, mi, eK, mj, bz, mk, ml, ar, mm, mn, mo, mp, mq, mr, eL, ms int32
	var mt, bA, cE, mu, mv, mw, mx, my, mz, mA, mB, eM, eN, cF, mC, mD int32
	var eO, mE, mF, mG, mH, mI, mJ, mK, eP, mL, mM, mN, eQ, mO, h, mP int32
	var eR, eS, cG, mQ, cH, mR, mS, mT, mU, mV, bB, mW, mX, mY, mZ, cI int32
	var bC, eT, eU, m0, m1, m2, m3, m4, m5, m6, eV, m7, m8, cJ, cK, bD int32
	var m9, eW, na, nb, eX, nc, nd, eY, ne, nf, ng, nh, ni, nj, bE, nk int32
	var nl, nm, eZ, nn, aZ, no, cL, e0, np, bF, bG, K, nq, e1, nr, ns int32
	var nt, nu, nv, e2, nw, nx, bH, e3, ny, nz, nA, nB, nC, nD, nE, e4 int32
	var nF, nG, cM, nH, e5, nI, nJ, e6, nK, nL, nM, nN, nO, nP, nQ, e7 int32
	var nR, nS, nT, e8, nU, ad, nV, nW, bI, nX, e9, fa, fb, fc, as, a0 int32
	var fd, fe, nY, ff, nZ, cN, n0, n1, n2, bJ, at, au, n3, fg, n4, n5 int32
	var n6, n7, n8, bK, n9, oa, ob, oc, bL, cO, cP, fh, od, oe, of, og int32
	var oh, oi, oj, fi, ok, ol, cQ, om, fj, on, oo, fk, op, oq, or, os int32
	var ot, ou, ov, bM, ow, ox, oy, fl, oz, bN, oA, oB, oC, oD, fm, bO int32
	var fn, fo, fp, fq, fr, cR, cS, cT, cU, cV, oE, oF, oG, L, N, O int32
	var P, Q, R, S, T, U, oH, fs, ft, cW, fu, fv, fw, fx, fy, fz int32
	var oI, oJ, oK, oL, v, w, x, y, z, A, B, C, D, E, F, oM int32
	var oN, oO, oP, oQ, oR, t, oS, oT, oU int32
	var fA, fB, fC int64
	_, _ = oB, oF
	d = 0
	fD = m.G1
	if fD == 2 {
		goto A
	}
	a1 = l0
	av = l1
	ae = l2
	af = l3
	a2 = l4
	cX = d
	cY = d
	i = d
	k = d
	e = d
	f = d
	g = d
B:
	fU = m.G1
	if fU == 2 {
		goto C
	}
	u = d
D:
	f1 = m.G1
	if f1 == 0 {
		goto E
	}
	G = cX
	aw = cY
F:
	f2 = m.G1
	c1 = 0
	if base.B2i32(f2 == c1)|base.B2i32(u == c1) != 0 {
		goto G
	}
	r = a2
H:
	lj = m.G1
	if lj != 0 {
		goto I
	}
	bq = base.B2i32(ae == 2)
J:
	lk = m.G1
	if lk == 0 {
		goto K
	}
	c = bq
	cw = av
	aT = af
L:
	lm = m.G1
	if aT != 0 {
		goto M
	}
	ex = 1
N:
	if ex != 0 {
		goto O
	}
	s = aT
P:
	lr = m.G1
	if lr == 0 {
		goto Q
	}
	bs = cw
R:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(u == 2) != 0 {
		goto S
	}
	bz = bs
T:
	mk = m.G1
	if mk == 0 {
		goto U
	}
	ar = bz
V:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(u == 3) != 0 {
		goto W
	}
	h = G
X:
	mP = m.G1
	if mP == 0 {
		goto Y
	}
	cG = ar
Z:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(u == 4) != 0 {
		goto aa
	}
	aZ = cG
ab:
	no = m.G1
	if no == 0 {
		goto ac
	}
	bF = aZ
	bG = s
	K = k
ad:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(u == 5) != 0 {
		goto ae
	}
	ad = i
af:
	nV = m.G1
	if nV == 0 {
		goto ag
	}
	bI = bF
ah:
	nX = m.G1
	if nX == 0 {
		goto ai
	}
	fa = bG
	fb = e
aj:
	fc = bI
	as = fa
	a0 = fb
	fd = f
	fe = g
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = m.G1
	if nY == 0 {
		goto al
	}
	bJ = fc
	at = fd
	au = fe
am:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(u == 6) != 0 {
		goto an
	}
	bN = bJ
ao:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(u == 7) != 0 {
		goto ap
	}
aq:
	oD = m.G1
	if oD == 0 {
		goto ar
	}
	fp = bN
	fq = as
	fr = a0
as:
	cR = fp
	cS = fq
	cT = fr
	cU = at
	cV = au
at:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(u == 8) != 0 {
		goto au
	}
av:
	L = c
	N = cR
	O = cS
	P = h
	Q = ad
	R = K
	S = cT
	T = cU
	U = cV
b:
	oH = m.G1
	if oH == 0 {
		goto aw
	}
	fs = L
	ft = N
	cW = O
	fu = P
	fv = Q
	fw = R
	fx = S
	fy = T
	fz = U
ax:
	oI = m.G1
	if oI == 0 {
		goto ay
	}
az:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(u == 9) != 0 {
		goto aA
	}
aB:
	oL = m.G1
	if oL == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 48
	fH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(n)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(n)+40))
	fS = *(*int32)(unsafe.Add(a, uint32(n)+44))
	fT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = fI
	av = fT
	ae = fJ
	af = fK
	a2 = fL
	cX = fM
	cY = fN
	i = fP
	k = fO
	e = fQ
	f = fR
	g = fS
	goto B
a:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = F
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = E
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 48
	m.StepsLeft = b
	return 0
C:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	u = f0
	goto D
E:
	cZ = m.G0
	c0 = cZ - 16
	m.G0 = c0
	G = cZ
	aw = c0
	goto F
G:
	f3 = m.G1
	if f3 == 2 {
		goto aD
	}
	bP = av
	l = a1
	ah = ae
	bQ = af
	c2 = d
	V = a2
aE:
	ge = m.G1
	if ge == 2 {
		goto aF
	}
	ai = d
aG:
	gl = m.G1
	if gl == 0 {
		goto aH
	}
	bS = bP
	a3 = bQ
	a4 = c2
aI:
	gn = m.G1
	if gn == 0 {
		goto aJ
	}
	a5 = bS
aK:
	gp = m.G1
	c6 = 0
	if base.B2i32(gp == c6)|base.B2i32(ai == c6) != 0 {
		goto aL
	}
	a7 = ah
aM:
	gT = m.G1
	if gT == 0 {
		goto aN
	}
	a8 = a5
aO:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(ai == 1) != 0 {
		goto aP
	}
	dl = a7
aQ:
	dm = a8
	bY = dl
aR:
	hF = m.G1
	if hF == 0 {
		goto aS
	}
	aj = dm
	ak = bY
	bZ = a3
aT:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(ai == 2) != 0 {
		goto aU
	}
	X = bZ
aV:
	ii = m.G1
	if ii == 0 {
		goto aW
	}
aX:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(ai == 3) != 0 {
		goto aY
	}
aZ:
	kZ = m.G1
	if kZ == 0 {
		goto a0
	}
	cv = aj
	et = V
a1:
	k3 = m.G1
	if cv != 0 {
		goto a2
	}
	eu = 1
a3:
	if eu != 0 {
		goto l
	}
a4:
	k8 = m.G1
	if k8 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	li = m.G1
	if li == 1 {
		v = a1
		w = av
		x = af
		y = a2
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 0
		goto a
	}
	r = ev
	goto H
aD:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bP = gc
	l = f8
	ah = gd
	bQ = f9
	c2 = gb
	V = ga
	goto aE
c:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = aS
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = a4
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 24
	ev = 0
	goto m
aF:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ai = gk
	goto aG
aH:
	gm = m.G0
	c3 = 16
	bR = gm - c3
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(l+44))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+c3))) = bQ
	c4 = l + 12
	*(*int32)(unsafe.Add(a, uint32(c4))) = bP
	*(*int64)(unsafe.Add(a, uint32(l+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ah
	bS = base.B2i32(ah != 2)
	a3 = c4
	a4 = bR
	goto aI
aJ:
	if bS != 0 {
		a5 = l + 152
		goto aK
	}
	c5 = l + 152
	*(*int32)(unsafe.Add(a, uint32(c5))) = 2
	dm = c5
	bY = 16967262
	goto aR
aL:
	gq = m.G1
	if gq == 2 {
		goto a6
	}
	a6 = ah
a7:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto a8
	}
	c7 = 0
a9:
	if base.B2i32(gx == 0)|base.B2i32(c7 == 0) != 0 {
		goto ba
	}
	c8 = a6
bb:
	gH = m.G1
	if gH == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		aO = a5
		aP = ah
		aQ = a3
		aR = V
		aS = 0
		goto c
	}
	a7 = da
	goto aM
a6:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	a6 = gw
	goto a7
bd:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	c9 = 4
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + c9
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = a6
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + c9
	da = 0
	goto n
a8:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	c7 = gE
	goto a9
ba:
	m.StepsLeft = b - 1
	gF = Fn7526(m, a6)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bd
	}
	c8 = gF
	goto bb
bc:
	da = c8
	goto n
aN:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7
	a8 = a4 + 12
	goto aO
aP:
	a9 = 0
	gV = m.G1
	if gV == 2 {
		goto be
	}
	ax = a8
	db = a9
	dc = a9
bf:
	g3 = m.G1
	if g3 == 2 {
		goto bg
	}
	ay = a9
bh:
	ha = m.G1
	if ha == 0 {
		goto bi
	}
	W = db
	df = a9
	az = dc
bj:
	hc = m.G1
	if hc == 0 {
		goto bk
	}
bl:
	he = m.G1
	dg = 0
	if base.B2i32(he == dg)|base.B2i32(ay == dg) != 0 {
		goto bm
	}
	bU = W
bn:
	hh = m.G1
	if hh == 0 {
		goto bo
	}
bp:
	ba = bU
bq:
	hi = m.G1
	if hi != 0 {
		goto br
	}
	aA = az + 12
bs:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(ay == 1) != 0 {
		goto bt
	}
	bb = ba
bu:
	hm = m.G1
	if hm == 0 {
		goto bv
	}
	bc = bb
bw:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(ay == 2) != 0 {
		goto bx
	}
by:
	hq = m.G1
	if hq == 0 {
		goto bz
	}
	bV = bc
bA:
	hr = m.G1
	if hr == 0 {
		goto bB
	}
	bW = bV
bC:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(ay == 3) != 0 {
		goto bD
	}
bE:
	hu = m.G1
	if hu == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dk = 1
	hE = m.G1
	if hE == dk {
		aO = a8
		aP = a7
		aQ = a3
		aR = V
		aS = dk
		goto c
	}
	dl = dj
	goto aQ
be:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 12
	gZ = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ax = g0
	db = g1
	dc = g2
	goto bf
e:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = bf
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bd
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = az
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 12
	dj = 0
	goto o
bg:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ay = g9
	goto bh
bi:
	hb = m.G0
	dd = hb - 16
	m.G0 = dd
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	W = de
	df = base.B2i32(de == 0)
	az = dd
	goto bj
bk:
	if df != 0 {
		goto p
	}
	if W&3 != 0 {
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(W)))
	if hd&31 == 5 {
		ba = W
		goto bq
	}
p:
	goto bl
bm:
	m.StepsLeft = b - 1
	hf = Fn6094(m, W, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		bd = ax
		be = W
		bf = 0
		goto e
	}
	bU = hf
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bU
	goto bp
br:
	aA = ax
	goto bs
bt:
	m.StepsLeft = b - 1
	hk = Fn7614(m, ba, aA)
	a = m.M
	b = m.StepsLeft
	dh = 1
	hl = m.G1
	if hl == dh {
		bd = aA
		be = ba
		bf = dh
		goto e
	}
	bb = hk
	goto bu
bv:
	if bb != 0 {
		bV = bb
		goto bA
	}
	di = *(*int32)(unsafe.Add(a, _consts[17]))
	hn = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if hn != 0 {
		bW = di
		goto bC
	}
	bc = di
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3993(m, bc, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		bd = aA
		be = bc
		bf = 2
		goto e
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.G0 = az + 16
	dj = bV
	goto o
bD:
	m.StepsLeft = b - 1
	Fn3993(m, bW, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		bd = aA
		be = bW
		bf = 3
		goto e
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dn = V - 1
	*(*int32)(unsafe.Add(a, uint32(l+144))) = dn
	*(*int32)(unsafe.Add(a, uint32(l+148))) = bY
	do = l + 128
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	aj = l + 204
	ak = do
	bZ = dn
	goto aT
aU:
	b0 = 0
	hH = m.G1
	if hH == 2 {
		goto bG
	}
	b1 = b0
	bg = b0
bH:
	hO = m.G1
	if hO == 2 {
		goto bI
	}
	bh = b0
bJ:
	hV = m.G1
	dq = 0
	if base.B2i32(hV == dq)|base.B2i32(bh == dq) != 0 {
		goto bK
	}
	o = b1
bL:
	hY = m.G1
	if hY == 0 {
		goto bM
	}
bN:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(bh == 1) != 0 {
		goto bO
	}
	bi = bg
bP:
	h2 = m.G1
	if h2 == 0 {
		goto bQ
	}
bR:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bh == 2) != 0 {
		goto bS
	}
	b2 = bi
bT:
	h6 = m.G1
	if h6 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ih = m.G1
	if ih == 1 {
		aO = aj
		aP = ak
		aQ = bZ
		aR = V
		aS = 2
		goto c
	}
	X = dv
	goto aV
bG:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 8
	hL = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(dp)))
	hN = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	b1 = hM
	bg = hN
	goto bH
g:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = b5
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(du))) = b3
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = b4
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 8
	dv = 0
	goto q
bI:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	bh = hU
	goto bJ
bK:
	m.StepsLeft = b - 1
	hW = Fn4592(m, 420)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		b3 = b1
		b4 = bg
		b5 = 0
		goto g
	}
	o = hW
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1649267441664
	goto bN
bO:
	m.StepsLeft = b - 1
	h0 = Fn4592(m, 64)
	a = m.M
	b = m.StepsLeft
	dr = 1
	h1 = m.G1
	if h1 == dr {
		b3 = o
		b4 = bg
		b5 = dr
		goto g
	}
	bi = h0
	goto bP
bQ:
	ds = o + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	goto bR
bS:
	dt = 1
	m.StepsLeft = b - 1
	h4 = Fn4475(m, dt, 32)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == dt {
		b3 = o
		b4 = bi
		b5 = 2
		goto g
	}
	b2 = h4
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b2))) = o
	dv = b2
	goto q
aW:
	*(*int32)(unsafe.Add(a, uint32(aj))) = X
	goto aX
aY:
	ik = m.G1
	if ik == 2 {
		goto bV
	}
	dw = d
	dx = d
	dy = d
	aB = 3537
	dz = d
	dA = d
	dB = d
	dC = d
	Y = l
bW:
	iy = m.G1
	if iy == 2 {
		goto bX
	}
	al = d
bY:
	iF = m.G1
	if iF == 0 {
		goto bZ
	}
	q = dw
	b8 = dx
	aa = dy
	am = dz
	bj = dA
	ab = dB
	bk = dC
b0:
	iL = m.G1
	dO = 0
	if base.B2i32(iL == dO)|base.B2i32(al == dO) != 0 {
		goto b1
	}
	J = b8
b2:
	iO = m.G1
	if iO == 0 {
		goto b3
	}
b4:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(al == 1) != 0 {
		goto b5
	}
	an = bj
b6:
	jl = m.G1
	if jl != 0 {
		goto b7
	}
	aC = base.B2i32(an == 0)
b8:
	jm = m.G1
	if jm == 0 {
		goto b9
	}
	aD = aB
ca:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(al == 2) != 0 {
		goto cb
	}
	cg = am
cc:
	jY = m.G1
	if jY == 0 {
		goto cd
	}
	bo = aD
	ch = cg
ce:
	j0 = m.G1
	if j0 == 0 {
		goto cf
	}
	ci = J
cg:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(al == 3) != 0 {
		goto ch
	}
	cj = bo
ci:
	j4 = m.G1
	if j4 != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = cj
	j5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ee = j5
	ef = j6
	eg = aa
ck:
	ao = ee
	eh = cj
	ck = ch
	cl = ef
	cm = eg
cl:
	j7 = m.G1
	if j7 == 0 {
		goto cm
	}
	em = ao
	cr = eh
cn:
	kh = m.G1
	if cr != 0 {
		goto co
	}
	en = 1
cp:
	if en != 0 {
		goto cq
	}
cr:
	kO = m.G1
	if kO == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 36
	io = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(H)))
	iq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(H)+12))
	is = *(*int32)(unsafe.Add(a, uint32(H)+20))
	it = *(*int32)(unsafe.Add(a, uint32(H)+24))
	iu = *(*int32)(unsafe.Add(a, uint32(H)+28))
	iv = *(*int32)(unsafe.Add(a, uint32(H)+32))
	iw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dw = iq
	dx = ix
	dy = ir
	aB = ip
	dz = it
	dA = is
	dB = iu
	dC = iv
	Y = iw
	goto bW
r:
	kY = m.G1
	if kY == 1 {
		aO = aj
		aP = ak
		aQ = X
		aR = V
		aS = 3
		goto c
	}
	goto aZ
d:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = aN
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = aL
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 36
	goto r
bX:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	al = iE
	goto bY
bZ:
	iG = m.G0
	p = iG - 80
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 2
	Z = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = Z
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = b6
	dD = Z + 72
	iH = *(*int32)(unsafe.Add(a, uint32(dD)))
	if iH == b6 {
		goto ct
	}
cu:
	dE = Z + 84
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if dF&1 != 0 {
		goto cv
	}
	dG = 0
cw:
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = dG
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = 10
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dH
	dI = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(Z+dI)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+16)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+44)))
	iJ = *(*int32)(unsafe.Add(a, uint32(dK+dI)))
	dN = base.B2i32(dM != iJ)
	if dN == dH {
		goto cx
	}
	b7 = b6
cy:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b7
	q = p
	b8 = b7
	aa = Z
	am = 0
	bj = dN
	ab = dJ
	bk = dM
	goto b0
ct:
	*(*int32)(unsafe.Add(a, uint32(dD))) = p + 28
	goto cu
cv:
	iI = dF & 254
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(iI)
	dG = 1
	goto cw
cx:
	iK = *(*int32)(unsafe.Add(a, uint32(dL+48)))
	b7 = iK
	goto cy
b1:
	m.StepsLeft = b - 1
	iM = Fn4592(m, 24600)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		aG = b8
		aH = aB
		aI = am
		aJ = bj
		aK = ab
		aL = bk
		aM = Y
		aN = 0
		goto d
	}
	J = iM
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60]))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	goto b4
b5:
	iQ = m.G1
	if iQ == 2 {
		goto cz
	}
	j = J
	dQ = 0
cA:
	iX = m.G0
	iY = m.G1
	if iY != 0 {
		goto cB
	}
	b9 = iX
cC:
	iZ = m.G1
	i0 = m.G1
	if i0 == 2 {
		goto cD
	}
	dR = 0
cE:
	if base.B2i32(iZ == 0)|base.B2i32(dR == 0) != 0 {
		goto cF
	}
	dT = j
cG:
	ja = m.G1
	if ja == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dW = 1
	jk = m.G1
	if jk == dW {
		aG = J
		aH = aB
		aI = am
		aJ = bj
		aK = ab
		aL = bk
		aM = Y
		aN = dW
		goto d
	}
	an = dV
	goto b6
cI:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = j
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = b9
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 8
	dV = 0
	goto s
cz:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 8
	iU = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(dP)))
	iW = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	j = iV
	dQ = iW
	goto cA
cB:
	b9 = dQ
	goto cC
cD:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	dR = i6
	goto cE
cF:
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	switch i7 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
	case 3:
		goto cL
	}
	m.StepsLeft = b - 1
	Fn9753(m, 16982940, 16908789, 108, 16851700)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i9 = m.G1
	if i9 == 1 {
		goto cI
	}
	dT = ca
	goto cG
cJ:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))) = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = j
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 24584
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 8
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[64])) = j
	m.StepsLeft = b - 1
	Fn9862(m, j)
	a = m.M
	b = m.StepsLeft
	ca = -1
	goto h
cL:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = 2
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	ca = i8
	goto h
cK:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = 2
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = dS
	ca = dS
	goto h
cH:
	m.G0 = b9
	dV = dT
	goto s
b7:
	aC = bk
	goto b8
b9:
	if aC != 0 {
		bo = aB
		ch = am
		goto ce
	}
	jn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aD = jn
	goto ca
cb:
	aE = 0
	jp = m.G1
	if jp == 2 {
		goto cM
	}
	bm = aD
	dX = aE
	dY = aE
	dZ = aE
cN:
	jy = m.G1
	if jy == 2 {
		goto cO
	}
	d0 = aE
cP:
	jF = m.G1
	jG = m.G1
	if jG != 0 {
		goto cQ
	}
	d1 = 12
	d2 = *(*int32)(unsafe.Add(a, uint32(bm+d1)))
	d3 = 16
	d4 = d2 + d3
	jH = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+d3)))
	jI = *(*int32)(unsafe.Add(a, uint32(d7+44)))
	jJ = *(*int32)(unsafe.Add(a, uint32(d6+d1)))
	if jI == jJ {
		goto cR
	}
	cb = d5
cS:
	d8 = *(*int32)(unsafe.Add(a, uint32(d2+20)))
	cc = jH
	cd = d8
	ce = cb
	d9 = base.B2i32(cb == d8)
cT:
	if d9 != 0 {
		goto cU
	}
	ea = 1
cV:
	cf = 0
	jL = m.G1
	if base.B2i32(jL == cf)|base.B2i32(d0 == cf) != 0 {
		goto cW
	}
	eb = cf
cX:
	if eb != 0 {
		goto cY
	}
cZ:
	jN = m.G1
	if jN == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jX = m.G1
	if jX == 1 {
		aG = J
		aH = aD
		aI = am
		aJ = an
		aK = ab
		aL = aC
		aM = Y
		aN = 2
		goto d
	}
	cg = ec
	goto cc
cM:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 16
	jt = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(bl)))
	jv = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ju
	dX = jx
	dY = jv
	dZ = jw
	goto cN
c1:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = 0
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cc
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 16
	ec = 0
	goto t
cO:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	d0 = jE
	goto cP
cQ:
	cc = dX
	cd = dY
	ce = dZ
	d9 = aE
	goto cT
cR:
	jK = *(*int32)(unsafe.Add(a, uint32(d7+48)))
	cb = jK
	goto cS
cU:
	ea = jF
	goto cV
cW:
	eb = ea
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn9092(m, cd, ce)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto c1
	}
	goto cZ
c0:
	ec = cc
	goto t
cd:
	jZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ao = J
	eh = aD
	ck = cg
	cl = ab
	cm = jZ
	goto cl
cf:
	ed = aa + 12
	*(*int32)(unsafe.Add(a, uint32(ed))) = q
	ci = ed
	goto cg
ch:
	m.StepsLeft = b - 1
	j2 = m.T0[bo].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		aG = ci
		aH = bo
		aI = ch
		aJ = an
		aK = ab
		aL = aC
		aM = Y
		aN = 3
		goto d
	}
	cj = j2
	goto ci
cj:
	ee = ci
	ef = ab
	eg = Y
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(cm+12))) = cl
	j8 = m.G0
	cn = j8 - 16
	m.G0 = cn
	if ao == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[65]))
	if j9 != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn9849(m, ao)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = cn + 16
	ke = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if ke != 0 {
		goto c3
	}
c4:
	cq = aa + 72
	kg = *(*int32)(unsafe.Add(a, uint32(cq)))
	if kg == q+28 {
		goto c5
	}
c6:
	em = cq
	cr = base.B2i32(an == 0)
	goto cn
c2:
	ei = *(*int32)(unsafe.Add(a, _consts[66]))
	if ei == 0 {
		goto c7
	}
	aF = ei
c8:
	if aF == 0 {
		bp = aF
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, _consts[67]))
	if kb != 0 {
		bp = aF
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	m.StepsLeft = b - 1
	Fn4538(m, kc, ao)
	a = m.M
	b = m.StepsLeft
	goto i
f:
	m.StepsLeft = b - 1
	kd = Fn4448(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, kd, ao)
	a = m.M
	b = m.StepsLeft
	goto i
c7:
	co = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = co
	cp = 0
	if co == cp {
		bp = cp
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(co+28)))
	if ej == 0 {
		bp = cp
		goto f
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	aF = ka
	goto c8
c3:
	ek = aa + 84
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if el&1 != 0 {
		goto c9
	}
da:
	goto c4
c9:
	kf = el & 254
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(kf)
	goto da
c5:
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	goto c6
co:
	en = kh
	goto cp
cq:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(al == 4) != 0 {
		goto db
	}
dc:
	kN = m.G1
	if kN == 0 {
		goto dd
	}
	goto cr
db:
	kj = m.G1
	if kj == 2 {
		goto de
	}
	cs = aa
df:
	kq = m.G1
	if kq == 2 {
		goto dg
	}
	eo = 0
dh:
	kx = m.G1
	if kx == 0 {
		goto di
	}
	ct = cs
dj:
	kz = m.G1
	eq = 0
	if base.B2i32(kz == eq)|base.B2i32(eo == eq) != 0 {
		goto dk
	}
dl:
	kB = m.G1
	if kB == 0 {
		goto dm
	}
dn:
	kM = m.G1
	if kM == 1 {
		aG = em
		aH = cr
		aI = ck
		aJ = an
		aK = cl
		aL = aC
		aM = cm
		aN = 4
		goto d
	}
	goto dc
de:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	cs = kp
	goto df
do:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	er = 4
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + er
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = ct
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + er
	goto dn
dg:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eo = kw
	goto dh
di:
	ep = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	*(*int32)(unsafe.Add(a, uint32(ep+16))) = ck
	ky = *(*int32)(unsafe.Add(a, uint32(ep+8)))
	ct = ky
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn9661(m, ct)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto do
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.G0 = q + 80
	goto r
a0:
	fA = 1
	fB = *(*int64)(unsafe.Add(a, uint32(l+248)))
	if uint64(fB) <= uint64(fA) {
		goto dp
	}
	fC = fB
dq:
	cu = X + 20
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	k1 = k0 | 16
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(k1)
	*(*int64)(unsafe.Add(a, uint32(X+24))) = fC
	es = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	k2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cv = base.B2i32(k2 == es)
	et = cu
	goto a1
dp:
	fC = fA
	goto dq
a2:
	eu = k3
	goto a3
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(ai == 4) != 0 {
		goto dr
	}
ds:
	k6 = m.G1
	if k6 == 0 {
		goto dt
	}
du:
	goto a4
dr:
	m.StepsLeft = b - 1
	Fn6216(m, l)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		aO = cv
		aP = ak
		aQ = X
		aR = et
		aS = 4
		goto c
	}
	goto ds
dt:
	k7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if k7 != 0 {
		goto l
	}
	goto du
a5:
	m.G0 = a4 + 16
	ev = X
	goto m
I:
	bq = a1
	goto J
K:
	if bq != 0 {
		L = bq
		N = av
		O = af
		P = G
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ew = base.B2i32(br == 0)
	if br == 0 {
		L = br
		N = ew
		O = af
		P = G
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, _consts[68]))
	c = br
	cw = ew
	aT = ll
	goto L
M:
	ex = lm
	goto N
O:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(u == 1) != 0 {
		goto dv
	}
	cx = aT
dw:
	lq = m.G1
	if lq == 0 {
		goto dx
	}
dy:
	s = cx
	goto P
dv:
	m.StepsLeft = b - 1
	lo = Fn7939(m, 16912690, 14)
	a = m.M
	b = m.StepsLeft
	ey = 1
	lp = m.G1
	if lp == ey {
		v = c
		w = cw
		x = aT
		y = r
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = ey
		goto a
	}
	cx = lo
	goto dw
dx:
	*(*int32)(unsafe.Add(a, _consts[68])) = cx
	goto dy
Q:
	ls = *(*int32)(unsafe.Add(a, _consts[69]))
	bs = ls
	goto R
S:
	bt = 0
	lu = m.G1
	if lu == 2 {
		goto dz
	}
	ac = bs
	aV = s
	ez = bt
	eA = bt
	eB = bt
dA:
	lE = m.G1
	if lE == 2 {
		goto dB
	}
	bu = bt
dC:
	lL = m.G1
	if lL == 0 {
		goto dD
	}
	aW = ez
	bv = eA
	aX = eB
dE:
	lN = m.G1
	if bv != 0 {
		goto dF
	}
	eE = 1
dG:
	if eE == 0 {
		by = aW
		goto j
	}
	lO = m.G1
	eF = 0
	if base.B2i32(lO == eF)|base.B2i32(bu == eF) != 0 {
		goto dH
	}
	bw = bv
dI:
	lR = m.G1
	if lR == 0 {
		goto dJ
	}
	bx = aW
	cy = bw
dK:
	lU = m.G1
	if lU == 0 {
		goto dL
	}
	aq = bx
dM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(bu == 1) != 0 {
		goto dN
	}
	cz = cy
dO:
	lY = m.G1
	if cz != 0 {
		goto dP
	}
	eH = 1
dQ:
	if eH == 0 {
		cA = aq
		goto u
	}
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(bu == 2) != 0 {
		goto dR
	}
	eI = ac
dS:
	l7 = m.G1
	if eI|l7 == 0 {
		by = aq
		goto j
	}
	cA = aq
u:
	l8 = m.G1
	if l8 != 0 {
		goto dT
	}
	eJ = 6
dU:
	by = eJ
j:
	l9 = m.G1
	if l9 == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mj = m.G1
	if mj == 1 {
		v = c
		w = bs
		x = s
		y = r
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 2
		goto a
	}
	bz = eK
	goto T
dz:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 20
	ly = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(aU)))
	lA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	lD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ac = lz
	aV = lD
	ez = lA
	eA = lB
	eB = lC
	goto dA
k:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = cD
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = aX
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 20
	eK = 0
	goto v
dB:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	bu = lK
	goto dC
dD:
	lM = m.G0
	eC = lM - 16
	m.G0 = eC
	eD = 0
	aW = eD
	bv = base.B2i32(ac == eD)
	aX = eC
	goto dE
dF:
	eE = lN
	goto dG
dH:
	m.StepsLeft = b - 1
	lP = Fn8548(m, ac, aV, aX)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		cB = aW
		cC = bv
		cD = 0
		goto k
	}
	bw = lP
	goto dI
dJ:
	lS = base.B2i32(bw == 0)
	if bw == 0 {
		by = aW
		goto j
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	bx = base.B2i32(lT != 10)
	cy = lS
	goto dK
dL:
	if bx != 0 {
		cA = bx
		goto u
	}
	aq = 0
	goto dM
dN:
	m.StepsLeft = b - 1
	lW = Fn8529(m, ac, aV, 0)
	a = m.M
	b = m.StepsLeft
	eG = 1
	lX = m.G1
	if lX == eG {
		cB = aq
		cC = cy
		cD = eG
		goto k
	}
	cz = lW
	goto dO
dP:
	eH = lY
	goto dQ
dR:
	m.StepsLeft = b - 1
	l5 = Fn8527(m, ac, aV)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		cB = aq
		cC = cz
		cD = 2
		goto k
	}
	eI = l5
	goto dS
dT:
	eJ = cA
	goto dU
dV:
	m.G0 = aX + 16
	eK = by
	goto v
U:
	if bz == 0 {
		L = c
		N = bz
		O = s
		P = G
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	ml = *(*int32)(unsafe.Add(a, _consts[69]))
	ar = ml
	goto V
W:
	mn = m.G1
	if mn == 2 {
		goto dW
	}
	bA = ar
	cE = s
dX:
	mu = m.G1
	mv = m.G1
	if mv == 2 {
		goto dY
	}
	eM = 0
dZ:
	if base.B2i32(mu == 0)|base.B2i32(eM == 0) != 0 {
		goto d0
	}
	eO = bA
d1:
	mE = m.G1
	if mE == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mO = m.G1
	if mO == 1 {
		v = c
		w = ar
		x = s
		y = r
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 3
		goto a
	}
	h = eQ
	goto X
dW:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 8
	mr = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = *(*int32)(unsafe.Add(a, uint32(eL)))
	mt = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bA = ms
	cE = mt
	goto dX
d3:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = cF
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bA
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = cE
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 8
	eQ = 0
	goto w
dY:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	eM = mB
	goto dZ
d0:
	eN = 1
	cF = 0
	m.StepsLeft = b - 1
	mC = Fn8538(m, bA, cE, eN, cF, cF)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == eN {
		goto d3
	}
	eO = mC
	goto d1
d2:
	eQ = eO
	goto w
Y:
	if h == 0 {
		L = c
		N = ar
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	if h&3 != 0 {
		L = c
		N = ar
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(h)))
	eS = base.B2i32(eR&31 != 8)
	if eR&31 != 8 {
		L = c
		N = eS
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	cG = eS
	goto Z
aa:
	cH = 0
	mR = m.G1
	if mR == 2 {
		goto d4
	}
	cI = h
	bC = ae
	eT = cH
	eU = cH
d5:
	m0 = m.G1
	if m0 == 2 {
		goto d6
	}
	eV = cH
d7:
	m7 = m.G1
	if m7 == 0 {
		goto d8
	}
	cK = eT
	bD = eU
d9:
	m9 = m.G1
	eW = 0
	if base.B2i32(m9 == eW)|base.B2i32(eV == eW) != 0 {
		goto ea
	}
	eX = bC
eb:
	nc = m.G1
	if nc == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	nn = m.G1
	if nn == 1 {
		v = c
		w = cG
		x = s
		y = r
		z = h
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 4
		goto a
	}
	aZ = eZ
	goto ab
d4:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 16
	mV = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(bB)))
	mX = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	cI = mW
	bC = mX
	eT = mZ
	eU = mY
	goto d5
ed:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = 0
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 4
	nj = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = cI
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cK
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 16
	eZ = 0
	goto x
d6:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	eV = m6
	goto d7
d8:
	m8 = m.G0
	cJ = m8 - 16
	m.G0 = cJ
	cK = cJ + 12
	bD = cJ
	goto d9
ea:
	m.StepsLeft = b - 1
	na = Fn4759(m, cI, bC, cK)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		goto ed
	}
	eX = na
	goto eb
ec:
	nd = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m.G0 = bD + 16
	if eX != 0 {
		goto ee
	}
	eY = 2
ef:
	eZ = eY
	goto x
ee:
	eY = nd
	goto ef
ac:
	if aZ == 2 {
		L = c
		N = aZ
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL != 2 {
		fs = c
		ft = aZ
		cW = cL
		fu = h
		fv = i
		fw = k
		fx = e
		fy = f
		fz = g
		goto ax
	}
	e0 = c + 8
	np = *(*int32)(unsafe.Add(a, uint32(e0)))
	bF = np
	bG = cL
	K = e0
	goto ad
ae:
	e1 = 0
	nr = m.G1
	if nr == 2 {
		goto eg
	}
	bH = bF
	e3 = e1
eh:
	ny = m.G1
	if ny == 2 {
		goto ei
	}
	e4 = e1
ej:
	nF = m.G1
	if nF == 0 {
		goto ek
	}
	cM = e3
el:
	nH = m.G1
	e5 = 0
	if base.B2i32(nH == e5)|base.B2i32(e4 == e5) != 0 {
		goto em
	}
	e6 = bH
en:
	nK = m.G1
	if nK == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nU = m.G1
	if nU == 1 {
		v = c
		w = bF
		x = bG
		y = r
		z = h
		A = i
		B = K
		C = e
		D = f
		E = g
		F = 5
		goto a
	}
	ad = e8
	goto af
eg:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 8
	nv = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = *(*int32)(unsafe.Add(a, uint32(e2)))
	nx = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	bH = nw
	e3 = nx
	goto eh
ep:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = 0
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bH
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = cM
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	e8 = 0
	goto y
ei:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	e4 = nE
	goto ej
ek:
	nG = *(*int32)(unsafe.Add(a, _consts[70]))
	cM = nG
	goto el
em:
	m.StepsLeft = b - 1
	nI = Fn3063(m, cM, bH)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto ep
	}
	e6 = nI
	goto en
eo:
	e8 = e6
	goto y
ag:
	nW = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = base.B2i32(nW <= 0)
	goto ah
ai:
	if bI != 0 {
		cR = bI
		cS = bG
		cT = e
		cU = f
		cV = g
		goto at
	}
	e9 = 0
	fa = e9
	fb = e9
	goto aj
al:
	ff = 4
	nZ = *(*int32)(unsafe.Add(a, uint32(c+ff)))
	cN = *(*int32)(unsafe.Add(a, uint32(as+nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	n1 = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	n2 = *(*int32)(unsafe.Add(a, uint32(cN+ff)))
	bJ = n2
	at = n0
	au = n1
	goto am
an:
	fg = 0
	n4 = m.G1
	if n4 == 2 {
		goto eq
	}
	bL = at
	cO = au
	cP = bJ
	fh = fg
er:
	od = m.G1
	if od == 2 {
		goto es
	}
	fi = fg
et:
	ok = m.G1
	if ok == 0 {
		goto eu
	}
	cQ = fh
ev:
	om = m.G1
	fj = 0
	if base.B2i32(om == fj)|base.B2i32(fi == fj) != 0 {
		goto ew
	}
	fk = bL
ex:
	op = m.G1
	if op == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oz = m.G1
	if oz == 1 {
		v = c
		w = bJ
		x = as
		y = r
		z = h
		A = ad
		B = K
		C = a0
		D = at
		E = au
		F = 6
		goto a
	}
	bN = fl
	goto ao
eq:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 16
	n8 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	oa = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = n9
	cO = oa
	cP = ob
	fh = oc
	goto er
ez:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = 0
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = cQ
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 16
	fl = 0
	goto z
es:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 4
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	fi = oj
	goto et
eu:
	ol = *(*int32)(unsafe.Add(a, _consts[15]))
	cQ = ol
	goto ev
ew:
	m.StepsLeft = b - 1
	on = Fn7527(m, cQ, bL, cO, cP)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		goto ez
	}
	fk = on
	goto ex
ey:
	fl = fk
	goto z
ap:
	m.StepsLeft = b - 1
	oB = Fn3077(m, ad, bN)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		v = c
		w = bN
		x = as
		y = r
		z = h
		A = ad
		B = K
		C = a0
		D = at
		E = au
		F = 7
		goto a
	}
	goto aq
ar:
	fm = as + 4
	bO = a0 + 1
	fn = *(*int32)(unsafe.Add(a, uint32(K)))
	fo = base.B2i32(bO < fn)
	if bO < fn {
		fc = fo
		as = fm
		a0 = bO
		fd = at
		fe = au
		goto ak
	}
	fp = fo
	fq = fm
	fr = bO
	goto as
au:
	m.StepsLeft = b - 1
	oF = Fn4775(m, h, ae, ad)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		v = c
		w = cR
		x = cS
		y = r
		z = h
		A = ad
		B = K
		C = cT
		D = cU
		E = cV
		F = 8
		goto a
	}
	goto av
aw:
	m.G0 = aw + 16
	m.StepsLeft = b
	return r
ay:
	*(*int32)(unsafe.Add(a, uint32(aw))) = cW
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4013(m, 16809126, aw)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		v = fs
		w = ft
		x = cW
		y = r
		z = fu
		A = fv
		B = fw
		C = fx
		D = fy
		E = fz
		F = 9
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fq, fr, fs, ft, fu, B, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var w, y, d, c2, c3, al, bR, c4, q, fE, fF, fG, fH, fI, fJ, fK int32
	var e, fL, fM, c5, fN, c6, c7, bS, am, t, fO, c8, bT, fP, c9, fQ int32
	var fR, an, fS, da, db, fT, fU, bU, u, fV, fW, dc, fX, z, fY, aP int32
	var fZ, dd, bV, f0, de, aQ, ao, ab, f1, f2, f3, f4, df, ap, f5, dg int32
	var dh, f6, aq, bW, f7, aR, di, f8, aS, bX, bY, f9, dj, aT, ga, gb int32
	var gc, gd, ge, aU, gf, gg, gh, gi, bZ, dk, dl, dm, gj, gk, gl, gm int32
	var gn, gp, gq, dn, gr, gs, b0, ar, gt, P, gu, gv, gw, gx, gy, gz int32
	var do, gA, gB, b1, gC, dp, gD, b2, gE, aV, b3, b4, b5, gF, dq, dr int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, aW, gO, gP, gQ, gR, gS, as, aX int32
	var aY, aZ, gT, ds, gU, gV, ac, b6, b7, b8, gW, gX, dt, du, dv, dw int32
	var at, D, E, ad, gY, a0, gZ, dx, dy, g0, b9, g1, g2, g3, dz, F int32
	var A, a1, g4, g5, g6, ca, g7, Q, a2, g8, a3, g9, ha, hb, dA, au int32
	var hc, hd, cb, a4, cc, a5, cd, a6, R, G, he, hf, hg, hh, hi, hj int32
	var a7, hk, hl, hm, hn, a8, ce, cf, cg, ho, hp, hq, hr, hs, ht, hu int32
	var hv, dB, dC, dD, hw, hx, dE, hy, hz, hA, hB, hC, hD, hE, a9, hF int32
	var hG, hH, dF, hI, ch, hJ, hK, ae, hL, S, hM, hN, hO, hP, dG, hQ int32
	var hR, ci, hS, dH, hT, cj, hU, hV, dI, af, hW, hX, dJ, hY, hZ, dK int32
	var dL, ck, h0, h1, av, h2, dM, dN, dO, h3, dP, dQ, h4, cl, T, h5 int32
	var h6, h7, aw, h8, ax, h9, dR, ia, cm, dS, dT, ba, ay, bb, az, ib int32
	var dU, ic, id, ie, dV, aA, ig, dW, dX, ih, ii, cn, ij, bc, bd, ik int32
	var il, im, dY, co, be, bf, U, bg, in, dZ, d0, d1, cp, io, cq, ip int32
	var iq, ir, is, it, cr, iu, iv, iw, aB, d2, d3, ix, iy, iz, iA, iB int32
	var iC, iD, d4, iE, d5, iF, bh, bi, iG, d6, cs, iH, iI, V, iJ, ct int32
	var d7, iK, d8, d9, iL, iM, iN, iO, iP, iQ, cu, iR, iS, iT, ea, iU int32
	var cv, iV, bj, ag, c, bk, r, H, ah, iW, eb, bl, W, iX, ec, ed int32
	var ee, cw, cx, iY, iZ, i0, cy, i1, cz, p, i2, i3, i4, v, i5, ef int32
	var bm, bn, i6, eg, eh, bo, bp, i7, ei, i8, i9, ja, ej, bq, jb, ek int32
	var el, em, jc, jd, cA, je, jf, jg, en, br, bs, bt, jh, ji, jj, cB int32
	var jk, jl, eo, ep, eq, bu, aC, jm, er, jn, x, cC, jo, jp, jq, I int32
	var jr, bv, js, jt, ju, jv, jw, es, J, jx, jy, jz, ai, jA, jB, et int32
	var bw, X, bx, jC, cD, jD, eu, ev, ew, cE, jE, cF, ex, jF, jG, ey int32
	var cG, cH, ez, jH, jI, eA, cI, eB, cJ, cK, jJ, aD, Y, aE, jK, by int32
	var jL, jM, jN, eC, aj, eD, eE, jO, bz, jP, aF, jQ, jR, jS, jT, jU int32
	var K, jV, jW, jX, jY, jZ, j0, j1, j2, aG, ak, bA, cL, eF, eG, eH int32
	var eI, j3, j4, j5, j6, j7, j8, j9, eJ, ka, cM, kb, eK, eL, eM, eN int32
	var bB, eO, eP, kc, kd, eQ, eR, ke, cN, kf, eS, eT, cO, Z, cP, bC int32
	var bD, cQ, eU, kg, cR, kh, L, cS, ki, eV, kj, kk, cT, kl, km, bE int32
	var kn, ko, kp, kq, kr, ks, kt, ku, N, kv, kw, kx, bF, ky, eW, eX int32
	var bG, eY, eZ, kz, kA, e0, bH, bI, aH, aI, aJ, aK, kB, kC, kD, bJ int32
	var kE, e1, e2, kF, cU, e3, e4, bK, bL, aL, aM, kG, e5, kH, kI, kJ int32
	var e6, bM, kK, e7, e8, kL, kM, cV, kN, bN, bO, kO, kP, kQ, e9, fa int32
	var fb, fc, aN, kR, fd, fe, ff, cW, kS, cX, kT, kU, kV, kW, kX, cY int32
	var kY, kZ, k0, aO, fg, fh, k1, k2, k3, k4, k5, k6, k7, fi, k8, fj int32
	var k9, bP, bQ, la, fk, cZ, lb, lc, aa, ld, c0, fl, le, fm, fn, lf int32
	var lg, lh, li, lj, lk, c1, ll, lm, ln, fo, lo, fp, s, lp, f, g int32
	var h, i, j, k, l, n, o, lq, lr, ls, lt, lu, lv, C, lw, lx int32
	var ly int32
	O = 0
	fq = m.G1
	if fq == 2 {
		goto z
	}
	w = l0
	y = l1
	d = l2
	c2 = O
	c3 = O
	al = O
	bR = O
	c4 = O
	q = O
A:
	fE = m.G1
	if fE == 2 {
		goto B
	}
	e = O
C:
	fL = m.G1
	if fL == 0 {
		goto D
	}
	bS = c2
	am = c3
	t = c4
E:
	fO = m.G1
	if am != 0 {
		goto F
	}
	c8 = 1
G:
	bT = 0
	fP = m.G1
	if base.B2i32(fP == bT)|base.B2i32(e == bT) != 0 {
		goto H
	}
	c9 = bT
I:
	if c9 != 0 {
		goto J
	}
	an = bS
K:
	fS = m.G1
	if fS == 0 {
		goto L
	}
	u = bR
M:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	z = am
O:
	fY = m.G1
	if fY != 0 {
		goto P
	}
	aP = base.B2i32(w <= 0)
Q:
	fZ = m.G1
	if fZ == 0 {
		goto R
	}
	aQ = w
	ao = aP
	ab = al
S:
	f1 = m.G1
	if f1|aQ == 0 {
		ap = ao >> 1
		goto T
	}
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
	df = aQ
V:
	ap = df
T:
	f5 = m.G1
	if f5 == 0 {
		goto W
	}
	aS = ap
	bX = y
	bY = ao
X:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 3) != 0 {
		goto Y
	}
Z:
	gS = m.G1
	if gS == 0 {
		s = aS
		goto b
	}
	as = aS
	aX = bX
	aY = bY
	aZ = ab
h:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
ab:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
	ac = as
	b6 = aX
	b7 = aY
	b8 = aZ
i:
	gW = m.G1
	if gW == 0 {
		goto ad
	}
	du = b6
	dv = z
ae:
	dw = ac
	at = du
	D = b7
	E = dv
	ad = b8
af:
	gY = m.G1
	if gY != 0 {
		goto ag
	}
	a0 = base.B2i32(D == 0)
ah:
	gZ = m.G1
	if gZ == 0 {
		goto ai
	}
	F = a0
	A = at
	a1 = D
aj:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(e == 5) != 0 {
		goto ak
	}
	ca = ad
al:
	g7 = m.G1
	if g7 == 0 {
		goto am
	}
	Q = a1
	a2 = ca
an:
	g8 = m.G1
	if g8 == 0 {
		goto ao
	}
	a3 = E
ap:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	dA = a3
ar:
	au = dA
as:
	hc = m.G1
	if hc == 0 {
		goto at
	}
	a5 = F
	cd = Q
	a6 = au
	R = a2
	G = u
au:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 7) != 0 {
		goto av
	}
	ch = a5
aw:
	hJ = m.G1
	if hJ == 0 {
		goto ax
	}
	cl = ch
	T = cd
ay:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 8) != 0 {
		goto az
	}
	aw = cl
aA:
	h8 = m.G1
	if h8 != 0 {
		goto aB
	}
	ax = base.B2i32(T < 0)
aC:
	h9 = m.G1
	if h9 == 0 {
		goto aD
	}
	ba = aw
	ay = A
	bb = T
	az = ax
aE:
	ib = m.G1
	if ba != 0 {
		goto aF
	}
	dU = 1
aG:
	if dU != 0 {
		goto aH
	}
	aA = bb
aI:
	ig = m.G1
	if ig == 0 {
		goto aJ
	}
	bc = ba
	bd = d
aK:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
	dY = aA
aM:
	co = bc
	be = ay
	bf = bd
	U = dY
	bg = az
j:
	in = m.G1
	if in == 0 {
		goto aN
	}
	cp = co
aO:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(e == 11) != 0 {
		goto aP
	}
	cv = cp
aQ:
	iV = m.G1
	if iV == 0 {
		s = cv
		goto b
	}
	bj = cv
	ag = be
	c = bf
	bk = U
	r = bg
	H = R
	ah = G
d:
	iW = m.G1
	if iW == 0 {
		goto aR
	}
	bl = bj
	W = bk
aS:
	iX = m.G1
	if iX == 0 {
		goto aT
	}
	cx = bl
aU:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 12) != 0 {
		goto aV
	}
	cy = W
aW:
	i1 = m.G1
	if i1 == 0 {
		goto aX
	}
aY:
	cz = cx
	p = cy
aZ:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
	v = ah
a1:
	i5 = m.G1
	if i5 == 0 {
		goto a2
	}
	bm = cz
	bn = ag
a3:
	i6 = m.G1
	if i6 == 0 {
		goto a4
	}
	bo = bm
	bp = bn
a5:
	i7 = m.G1
	if bo != 0 {
		goto a6
	}
	ei = 1
a7:
	if ei != 0 {
		goto a8
	}
	bq = bp
a9:
	jb = m.G1
	if jb == 0 {
		goto ba
	}
	br = bo
	bs = bq
	bt = H
bb:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(e == 15) != 0 {
		goto bc
	}
	cB = bs
bd:
	jk = m.G1
	if jk == 0 {
		goto be
	}
	ep = br
bf:
	eq = ep
	bu = cB
	aC = bt
bg:
	jm = m.G1
	if jm == 0 {
		goto bh
	}
	x = eq
	cC = bu
bi:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 16) != 0 {
		goto bj
	}
	I = q
bk:
	jr = m.G1
	if jr != 0 {
		goto bl
	}
	bv = base.B2i32(I == 0)
bm:
	js = m.G1
	if bv|js == 0 {
		goto bn
	}
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(e == 17) != 0 {
		goto bo
	}
	es = bv
bp:
	J = es
bq:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(e == 18) != 0 {
		goto br
	}
	ai = aC
bs:
	jA = m.G1
	if jA == 0 {
		goto bt
	}
	bw = J
	X = r
	bx = ai
bu:
	jC = m.G1
	if jC == 0 {
		goto bv
	}
	aD = bw
	Y = bx
	aE = I
bw:
	jK = m.G1
	if jK == 0 {
		goto bx
	}
	by = X
by:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(e == 19) != 0 {
		goto bz
	}
	eC = by
bA:
	aj = eC
bB:
	if uint32(Y) < uint32(aj) {
		goto bC
	}
	eD = aj
bD:
	if aj != 0 {
		goto bE
	}
	eE = 0
bF:
	jO = m.G1
	if jO != 0 {
		goto bG
	}
	bz = eE
bH:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(e == 20) != 0 {
		goto bI
	}
	eW = aj
bJ:
	eX = bz
	bG = eW
	eY = Y
	eZ = aE
bK:
	kz = m.G1
	if kz == 0 {
		goto bL
	}
	e0 = eX
bM:
	bH = e0
	bI = p
	aH = bG
	aI = eY
	aJ = v
	aK = eZ
bN:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 21) != 0 {
		goto bO
	}
	bJ = x
bP:
	kE = m.G1
	if kE == 0 {
		goto bQ
	}
	bK = bJ
	bL = bH
	aL = bI
	aM = aH
bR:
	kG = m.G1
	if bL != 0 {
		goto bS
	}
	e5 = 1
bT:
	if e5 != 0 {
		goto bU
	}
	bM = bK
bV:
	kK = m.G1
	if kK == 0 {
		goto bW
	}
	bN = bM
	bO = bL
bX:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(e == 23) != 0 {
		goto bY
	}
	e9 = aM
bZ:
	fa = bN
	fb = bO
	fc = aL
	aN = e9
b0:
	kR = m.G1
	if kR == 0 {
		goto b1
	}
	cW = fa
b2:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 24) != 0 {
		goto b3
	}
	fp = cW
b4:
	s = fp
b:
	lp = m.G1
	if lp == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 36
	fu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(B)))
	fw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fB = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	w = fv
	y = fD
	d = fw
	c2 = fx
	c3 = fy
	al = fz
	bR = fA
	c4 = fB
	q = fC
	goto A
a:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = o
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = n
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 36
	m.StepsLeft = b
	return 0
B:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	e = fK
	goto C
D:
	fM = m.G0
	c5 = fM - 16
	m.G0 = c5
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = 127
	c7 = int32(uint32(fN)>>22) & c6
	bS = c7
	am = base.B2i32(c7 != c6)
	t = c5
	goto E
F:
	c8 = fO
	goto G
H:
	c9 = c8
	goto I
J:
	m.StepsLeft = b - 1
	fQ = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = w
		g = y
		h = d
		i = bS
		j = am
		k = al
		l = bR
		n = q
		o = 0
		goto a
	}
	an = fQ
	goto K
L:
	da = 0
	if an < da {
		bU = da
		goto k
	}
	db = an & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[12]))
	if fT <= db {
		bU = 0
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(db<<4)+uint32(_consts[13])))
	bU = fU
k:
	u = bU
	goto M
N:
	m.StepsLeft = b - 1
	fW = Fn7601(m, d, u)
	a = m.M
	b = m.StepsLeft
	dc = 1
	fX = m.G1
	if fX == dc {
		f = w
		g = y
		h = d
		i = an
		j = am
		k = al
		l = u
		n = q
		o = dc
		goto a
	}
	z = fW
	goto O
P:
	aP = an
	goto Q
R:
	if aP != 0 {
		as = w
		aX = y
		aY = aP
		aZ = al
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dd
	bV = base.B2i32(w == 1)
	if w == 1 {
		dw = w
		at = y
		D = dd
		E = z
		ad = bV
		goto af
	}
	f0 = base.B2i32(w != 2)
	if w != 2 {
		as = w
		aX = y
		aY = f0
		aZ = bV
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aQ = base.B2i32(de&1 == 0)
	ao = de
	ab = bV
	goto S
U:
	m.StepsLeft = b - 1
	f3 = Fn5901(m, ao)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = aQ
		g = y
		h = d
		i = ao
		j = z
		k = ab
		l = u
		n = q
		o = 2
		goto a
	}
	df = f3
	goto V
W:
	dg = 0
	dh = base.B2i32(ap < dg)
	if dh == dg {
		goto b6
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = ap + z
	f7 = base.B2i32(0 <= bW)
	if 0 <= bW {
		ac = bW
		b6 = f7
		b7 = aq
		b8 = ab
		goto i
	}
	aR = 2
	if aq == 0 {
		s = aR
		goto b
	}
	if aq&3 != 0 {
		s = aR
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(aq)))
	f8 = base.B2i32(di&31 != 6)
	if di&31 != 6 {
		s = aR
		goto b
	}
	aS = aR
	bX = f8
	bY = aq
	goto X
b6:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ac = ap
	b6 = dh
	b7 = f6
	b8 = ab
	goto i
Y:
	dj = 2
	aT = 0
	ga = m.G1
	if ga == dj {
		goto b7
	}
	bZ = dj
	dk = aT
	dl = aT
	dm = aT
b8:
	gj = m.G1
	if gj == 2 {
		goto b9
	}
	dn = aT
ca:
	gr = m.G1
	if gr == 0 {
		goto cb
	}
	b3 = dk
	b4 = dl
	b5 = dm
cc:
	gF = m.G1
	dq = 0
	if base.B2i32(gF == dq)|base.B2i32(dn == dq) != 0 {
		goto cd
	}
ce:
	gH = m.G1
	if gH == 0 {
		goto cf
	}
l:
	gR = m.G1
	if gR == 1 {
		f = aS
		g = bX
		h = d
		i = bY
		j = z
		k = ab
		l = u
		n = q
		o = 3
		goto a
	}
	goto Z
b7:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 16
	ge = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	gg = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bZ = gf
	dk = gg
	dl = gi
	dm = gh
	goto b8
cg:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = b4
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	goto l
b9:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	dn = gq
	goto ca
cb:
	gs = m.G0
	b0 = gs - 16
	m.G0 = b0
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ar
	gt = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	P = gt
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	if gu != 0 {
		goto ci
	}
cj:
	gw = *(*int32)(unsafe.Add(a, uint32(P+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	if gx&2147418113 == 1717960705 {
		goto ck
	}
	do = P + 28
	gA = *(*int32)(unsafe.Add(a, uint32(ar)))
	gB = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if uint32(do) < uint32(gA+gB<<2) {
		P = do
		goto ch
	}
	aV = 0
e:
	b3 = aV
	b4 = ar
	b5 = b0
	goto cc
cl:
	b1 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gC&2 != 0 {
		aV = b1
		goto e
	}
	dp = b1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(dp-4)))
	b2 = gD & -4
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if gE&2 == 0 {
		dp = b2
		goto cm
	}
	aV = b2
	goto e
ci:
	gv = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if gv != 0 {
		goto cl
	}
	goto cj
ck:
	gy = *(*int32)(unsafe.Add(a, uint32(P+8)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy+4)))
	aV = gz
	goto e
cd:
	dr = 1
	m.StepsLeft = b - 1
	Fn8653(m, b4, b3, dr, bZ)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == dr {
		goto cg
	}
	goto ce
cf:
	m.G0 = b5 + 16
	goto l
aa:
	ds = 1
	m.StepsLeft = b - 1
	Fn8601(m, as, ds, 2)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == ds {
		f = as
		g = aX
		h = d
		i = aY
		j = z
		k = aZ
		l = u
		n = q
		o = 4
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gX = base.B2i32(ac < z)
	if ac < z {
		goto cn
	}
	dt = z
co:
	du = gX
	dv = dt
	goto ae
cn:
	dt = ac
	goto co
ag:
	a0 = dw
	goto ah
ai:
	if a0 != 0 {
		bj = a0
		ag = at
		c = d
		bk = D
		r = E
		H = ad
		ah = u
		goto d
	}
	dx = D & 3
	if dx != 0 {
		bj = dx
		ag = at
		c = d
		bk = D
		r = E
		H = ad
		ah = u
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	g0 = base.B2i32(dy&31 != 6)
	if dy&31 != 6 {
		bj = g0
		ag = at
		c = d
		bk = D
		r = E
		H = ad
		ah = u
		goto d
	}
	b9 = d + 16
	g1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g2&32 != 0 {
		goto cp
	}
	dz = b9
cq:
	F = dz
	A = b9
	a1 = g1
	goto aj
cp:
	g3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	dz = g3
	goto cq
ak:
	m.StepsLeft = b - 1
	g5 = Fn7602(m, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		f = F
		g = A
		h = d
		i = a1
		j = E
		k = ad
		l = u
		n = q
		o = 5
		goto a
	}
	ca = g5
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	Q = F + a1
	a2 = base.B2i32(ca == 0)
	goto an
ao:
	if a2 == 0 {
		au = F + E
		goto as
	}
	a3 = t + 8
	goto ap
aq:
	m.StepsLeft = b - 1
	ha = Fn7619(m, F, Q, a3, u)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = F
		g = A
		h = d
		i = Q
		j = a3
		k = a2
		l = u
		n = q
		o = 6
		goto a
	}
	dA = ha
	goto ar
at:
	hd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(Q) < uint32(au) {
		goto cr
	}
	cb = au
cs:
	if au != 0 {
		goto ct
	}
	a4 = 0
cu:
	if a4 != 0 {
		goto cv
	}
	cc = Q
cw:
	a5 = cc - F
	cd = cc
	a6 = a4
	R = cb
	G = hd
	goto au
cr:
	cb = Q
	goto cs
ct:
	a4 = cb
	goto cu
cv:
	cc = a4
	goto cw
av:
	hf = m.G1
	if hf == 2 {
		goto cx
	}
	a8 = G
	ce = d
	cf = a5
	cg = 1
cy:
	ho = m.G1
	hp = m.G1
	if hp == 2 {
		goto cz
	}
	dB = 0
cA:
	if base.B2i32(ho == 0)|base.B2i32(dB == 0) != 0 {
		goto cB
	}
	dE = a8
cC:
	hy = m.G1
	if hy == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hI = m.G1
	if hI == 1 {
		f = a5
		g = A
		h = d
		i = cd
		j = a6
		k = R
		l = G
		n = q
		o = 7
		goto a
	}
	ch = dF
	goto aw
cx:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 16
	hj = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(a7)))
	hl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = hk
	ce = hl
	cf = hm
	cg = hn
	goto cy
cE:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dD
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cg
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 16
	dF = 0
	goto m
cz:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	dB = hv
	goto cA
cB:
	dC = 1
	dD = 0
	m.StepsLeft = b - 1
	hw = Fn6956(m, a8, ce, cf, cg, dC, dD)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == dC {
		goto cE
	}
	dE = hw
	goto cC
cD:
	dF = dE
	goto m
ax:
	if ch < 0 {
		goto cF
	}
	hK = m.G0
	ae = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(hK-16)+12)) = ae
	hL = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	S = hL
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(S)))
	if hM != 0 {
		goto cH
	}
cI:
	hO = *(*int32)(unsafe.Add(a, uint32(S+16)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if hP&2147418113 == 1717960705 {
		goto cJ
	}
	dG = S + 28
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	hR = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(dG) < uint32(hQ+hR<<2) {
		S = dG
		goto cG
	}
f:
	dK = ae + 68
cK:
	dL = 2
	ck = *(*int32)(unsafe.Add(a, uint32(dK)))
	if ck == 0 {
		av = dL
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if h0&126976 != 8192 {
		av = dL
		goto n
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	av = h1
n:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	dM = 0
	dN = base.B2i32(h2&32 == dM)
	if dN == dM {
		goto cL
	}
	dP = dN
	dQ = av + 36
cM:
	h4 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	cl = dP
	T = h4
	goto ay
cF:
	s = 2
	goto b
o:
	dK = af - 8
	goto cK
g:
	hW = *(*int32)(unsafe.Add(a, uint32(ae - -64)))
	if hW == af {
		goto f
	}
	hX = *(*int32)(unsafe.Add(a, uint32(af)))
	dJ = 5
	if hX&dJ != dJ {
		goto o
	}
	hY = *(*int32)(unsafe.Add(a, uint32(af+4)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+1)))
	if hZ&1 == 0 {
		goto o
	}
	goto f
cJ:
	hV = *(*int32)(unsafe.Add(a, uint32(S+8)))
	dI = *(*int32)(unsafe.Add(a, uint32(hV+4)))
	if dI == 0 {
		goto f
	}
	af = dI
	goto g
cN:
	ci = *(*int32)(unsafe.Add(a, uint32(S+16)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if hS&2 != 0 {
		af = ci
		goto g
	}
	dH = ci
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dH-4)))
	cj = hT & -4
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if hU&2 == 0 {
		dH = cj
		goto cO
	}
	af = cj
	goto g
cH:
	hN = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if hN != 0 {
		goto cN
	}
	goto cI
cL:
	dO = av + 44
	h3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = dO
	dQ = h3
	goto cM
az:
	m.StepsLeft = b - 1
	h6 = Fn7602(m, d)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		f = cl
		g = A
		h = d
		i = T
		j = a6
		k = R
		l = G
		n = q
		o = 8
		goto a
	}
	aw = h6
	goto aA
aB:
	ax = a6
	goto aC
aD:
	if ax != 0 {
		co = aw
		be = A
		bf = d
		U = T
		bg = ax
		goto j
	}
	if aw != 0 {
		co = aw
		be = A
		bf = d
		U = T
		bg = ax
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR&8192 != 0 {
		goto cP
	}
	cm = A
cQ:
	dS = 127
	dT = int32(uint32(dR)>>22) & dS
	ba = base.B2i32(dT != dS)
	ay = cm
	bb = dT
	az = cm + T
	goto aE
cP:
	ia = *(*int32)(unsafe.Add(a, uint32(A)))
	cm = ia
	goto cQ
aF:
	dU = ib
	goto aG
aH:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 9) != 0 {
		goto cR
	}
	dV = bb
cS:
	aA = dV
	goto aI
cR:
	m.StepsLeft = b - 1
	id = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		f = ba
		g = ay
		h = d
		i = bb
		j = az
		k = R
		l = G
		n = q
		o = 9
		goto a
	}
	dV = id
	goto cS
aJ:
	dW = 0
	if aA < dW {
		cn = dW
		goto p
	}
	dX = aA & 16777215
	ih = *(*int32)(unsafe.Add(a, _consts[12]))
	if ih <= dX {
		cn = 0
		goto p
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dX<<4)+uint32(_consts[13])))
	cn = ii
p:
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = cn
	bd = ij & 3145728
	goto aK
aL:
	m.StepsLeft = b - 1
	il = Fn7600(m, ay, az, bc, bd)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		f = bc
		g = ay
		h = bd
		i = aA
		j = az
		k = R
		l = G
		n = q
		o = 10
		goto a
	}
	dY = il
	goto aM
aN:
	dZ = 0
	d0 = base.B2i32(U+1073741824 < dZ)
	if d0 != dZ {
		cp = d0
		goto aO
	}
	d1 = 1
	s = U<<(uint(d1)%32) | d1
	goto b
aP:
	cq = 0
	ip = m.G1
	if ip == 2 {
		goto cT
	}
	aB = U
	d2 = cq
	d3 = cq
cU:
	ix = m.G1
	if ix == 2 {
		goto cV
	}
	d4 = cq
cW:
	iE = m.G1
	if iE == 0 {
		goto cX
	}
	bh = d2
	bi = d3
cY:
	iG = m.G1
	d6 = 0
	if base.B2i32(iG == d6)|base.B2i32(d4 == d6) != 0 {
		goto cZ
	}
	V = bh
c0:
	iJ = m.G1
	if iJ == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iU = m.G1
	if iU == 1 {
		f = cp
		g = be
		h = bf
		i = U
		j = bg
		k = R
		l = G
		n = q
		o = 11
		goto a
	}
	cv = ea
	goto aQ
cT:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cr)))
	iv = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	aB = iu
	d2 = iv
	d3 = iw
	goto cU
c2:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = 0
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aB
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bi
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 12
	ea = 0
	goto q
cV:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	d4 = iD
	goto cW
cX:
	d5 = aB >> 31
	iF = *(*int32)(unsafe.Add(a, _consts[16]))
	bh = iF
	bi = d5 ^ aB - d5
	goto cY
cZ:
	cs = 1
	m.StepsLeft = b - 1
	iH = Fn3252(m, bh, cs, cs)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == cs {
		goto c2
	}
	V = iH
	goto c0
c1:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if ct&16384 != 0 {
		goto c3
	}
	iK = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = bi
	d8 = ct
	d9 = 1
c4:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = d9
	if aB < 0 {
		goto c5
	}
c6:
	ea = V
	goto q
c3:
	d7 = ct&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(V))) = d7
	d8 = d7
	d9 = bi
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(V))) = d8 & -8193
	goto c6
aR:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = base.B2i32(eb == 0)
	W = eb
	goto aS
aT:
	if bl != 0 {
		cw = bl
		goto r
	}
	ec = W & 3
	if ec != 0 {
		cw = ec
		goto r
	}
	ed = *(*int32)(unsafe.Add(a, uint32(W)))
	ee = base.B2i32(ed&31 == 5)
	if ed&31 == 5 {
		cz = ee
		p = W
		goto aZ
	}
	cw = ee
r:
	cx = cw
	goto aU
aV:
	m.StepsLeft = b - 1
	iZ = Fn6094(m, W, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		f = cx
		g = ag
		h = c
		i = W
		j = r
		k = H
		l = ah
		n = q
		o = 12
		goto a
	}
	cy = iZ
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cy
	goto aY
a0:
	m.StepsLeft = b - 1
	i3 = Fn3602(m, c, p)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		f = cz
		g = ag
		h = c
		i = p
		j = r
		k = H
		l = ah
		n = q
		o = 13
		goto a
	}
	v = i3
	goto a1
a2:
	ef = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = ef
	bn = ef & 3145728
	goto a3
a4:
	if bn != 0 {
		eq = bm
		bu = bn
		aC = H
		goto bg
	}
	eg = 127
	eh = int32(uint32(bm)>>22) & eg
	bo = base.B2i32(eh != eg)
	bp = eh
	goto a5
a6:
	ei = i7
	goto a7
a8:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(e == 14) != 0 {
		goto c7
	}
	ej = bp
c8:
	bq = ej
	goto a9
c7:
	m.StepsLeft = b - 1
	i9 = Fn3568(m, p)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		f = bo
		g = bp
		h = c
		i = p
		j = r
		k = H
		l = v
		n = q
		o = 14
		goto a
	}
	ej = i9
	goto c8
ba:
	ek = p + 16
	el = 0
	if bq < el {
		cA = el
		goto s
	}
	em = bq & 16777215
	jc = *(*int32)(unsafe.Add(a, _consts[12]))
	if jc <= em {
		cA = 0
		goto s
	}
	jd = *(*int32)(unsafe.Add(a, uint32(em<<4)+uint32(_consts[13])))
	cA = jd
s:
	je = *(*int32)(unsafe.Add(a, uint32(p+12)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if jf&32 != 0 {
		goto c9
	}
	en = ek
da:
	br = en
	bs = cA
	bt = je
	goto bb
c9:
	jg = *(*int32)(unsafe.Add(a, uint32(ek)))
	en = jg
	goto da
bc:
	m.StepsLeft = b - 1
	ji = Fn7540(m, br, bt, bs)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = br
		g = bs
		h = c
		i = p
		j = r
		k = bt
		l = v
		n = q
		o = 15
		goto a
	}
	cB = ji
	goto bd
be:
	jl = *(*int32)(unsafe.Add(a, uint32(p)))
	eo = cB | jl&-3145729
	*(*int32)(unsafe.Add(a, uint32(p))) = eo
	ep = eo
	goto bf
bh:
	er = 2
	jn = base.B2i32(bu == 3145728)
	if bu == 3145728 {
		s = er
		goto b
	}
	x = er
	cC = jn
	goto bi
bj:
	m.StepsLeft = b - 1
	jp = Fn7602(m, c)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		f = x
		g = cC
		h = c
		i = p
		j = r
		k = aC
		l = v
		n = q
		o = 16
		goto a
	}
	I = jp
	goto bk
bl:
	bv = cC
	goto bm
bn:
	jt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	J = jt
	goto bq
bo:
	m.StepsLeft = b - 1
	jv = Fn7601(m, c, v)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		f = x
		g = bv
		h = c
		i = p
		j = r
		k = aC
		l = v
		n = I
		o = 17
		goto a
	}
	es = jv
	goto bp
br:
	m.StepsLeft = b - 1
	jy = Fn7601(m, p, v)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		f = x
		g = J
		h = c
		i = p
		j = r
		k = aC
		l = v
		n = I
		o = 18
		goto a
	}
	ai = jy
	goto bs
bt:
	if J < ai {
		s = x
		goto b
	}
	jB = base.B2i32(J-r < ai)
	if J-r < ai {
		goto db
	}
	et = r
dc:
	bw = base.B2i32(J == 0)
	X = et
	bx = jB
	goto bu
db:
	et = J - ai
	goto dc
bv:
	if bw != 0 {
		eX = bw
		bG = X
		eY = bx
		eZ = I
		goto bK
	}
	cD = c + 16
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jD&32 == 0 {
		goto dd
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cD)))
	if X != 0 {
		cK = eu
		goto t
	}
	ev = eu
de:
	ew = 12
	cE = *(*int32)(unsafe.Add(a, uint32(p+ew)))
	jE = *(*int32)(unsafe.Add(a, uint32(c+ew)))
	if jE < cE {
		s = x
		goto b
	}
	cF = p + 16
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	jF = base.B2i32(ex&32 == 0)
	if ex&32 == 0 {
		goto df
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ey = jG
dg:
	if cE != 0 {
		goto dh
	}
di:
	cJ = 0
dj:
	if cJ != 0 {
		s = x
		goto b
	}
	bH = cJ
	bI = jF
	aH = 0
	aI = bx
	aJ = cF
	aK = I
	goto bN
t:
	jJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = X
	aD = cK
	Y = cK + jJ
	aE = base.B2i32(I == 0)
	goto bw
dd:
	if X == 0 {
		ev = cD
		goto de
	}
	cK = cD
	goto t
df:
	ey = cF
	goto dg
dh:
	cG = ev
	cH = ey
	ez = cE
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	eA = jH - jI
	if eA != 0 {
		cJ = eA
		goto dj
	}
	cI = 1
	eB = ez - cI
	if eB != 0 {
		cG = cG + cI
		cH = cH + cI
		ez = eB
		goto dk
	}
	goto di
bx:
	if aE == 0 {
		aj = aD + X
		goto bB
	}
	by = t + 12
	goto by
bz:
	m.StepsLeft = b - 1
	jM = Fn7619(m, aD, Y, by, v)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		f = x
		g = aD
		h = c
		i = p
		j = by
		k = Y
		l = v
		n = aE
		o = 19
		goto a
	}
	eC = jM
	goto bA
bC:
	eD = Y
	goto bD
bE:
	eE = eD
	goto bF
bG:
	bz = aD
	goto bH
bI:
	aF = 0
	jQ = m.G1
	if jQ == 2 {
		goto dl
	}
	aG = c
	ak = p
	bA = bz
	cL = v
	eF = aF
	eG = aF
	eH = aF
	eI = aF
dm:
	j3 = m.G1
	if j3 == 2 {
		goto dn
	}
	eJ = aF
do:
	ka = m.G1
	if ka == 0 {
		goto dp
	}
	eS = aG
	eT = ak
	cO = bA
	Z = eF
	cP = eG
	bC = eH
	bD = eI
dq:
	cQ = eS
	eU = eT
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = m.G1
	if kg == 0 {
		goto ds
	}
	L = cQ
	cS = eU
dt:
	ki = m.G1
	eV = 0
	if base.B2i32(ki == eV)|base.B2i32(eJ == eV) != 0 {
		goto du
	}
	cT = cS
dv:
	kl = m.G1
	if kl == 0 {
		goto dw
	}
u:
	ko = m.G1
	if ko == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ky = m.G1
	if ky == 1 {
		f = x
		g = bz
		h = c
		i = p
		j = aj
		k = Y
		l = v
		n = aE
		o = 20
		goto a
	}
	eW = bF
	goto bJ
dl:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 32
	jU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(K)))
	jW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	j1 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	j2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aG = jV
	ak = j2
	bA = jW
	cL = jX
	eF = jY
	eG = jZ
	eH = j0
	eI = j1
	goto dm
dy:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = bD
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 32
	bF = 0
	goto c
dn:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eJ = j9
	goto do
dp:
	cM = aG + 16
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if kb&32 == 0 {
		goto dz
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cM)))
	eM = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eM != 0 {
		bB = eL
		eO = eM
		goto v
	}
	eN = eL
dA:
	bF = bA - eN
	goto c
v:
	eP = ak + 16
	kc = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	eQ = 0
	eR = base.B2i32(kd&32 == eQ)
	if eR == eQ {
		goto dB
	}
	cN = eP
dC:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	eS = bA - bB + 1
	eT = eR
	cO = kf
	Z = bB
	cP = cN
	bC = eO
	bD = bB + kc
	goto dq
dz:
	eK = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eK == 0 {
		eN = cM
		goto dA
	}
	bB = cM
	eO = eK
	goto v
dB:
	ke = *(*int32)(unsafe.Add(a, uint32(eP)))
	cN = ke
	goto dC
ds:
	m.StepsLeft = b - 1
	cR = Fn9831(m, Z, cO, cQ)
	a = m.M
	b = m.StepsLeft
	kh = base.B2i32(cR == 0)
	if cR == 0 {
		goto u
	}
	L = cR
	cS = kh
	goto dt
du:
	m.StepsLeft = b - 1
	kj = Fn7109(m, cL, Z, L, bD)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		goto dy
	}
	cT = kj
	goto dv
dw:
	if L != cT {
		goto dD
	}
	if uint32(bD) < uint32(L+bC) {
		goto w
	}
	m.StepsLeft = b - 1
	km = Fn9657(m, L, cP, bC)
	a = m.M
	b = m.StepsLeft
	if km != 0 {
		goto w
	}
	bF = L - Z
	goto c
dD:
	bE = cT - Z + 1
dE:
	kn = base.B2i32(0 < bE)
	if 0 < bE {
		cQ = bE
		eU = kn
		goto dr
	}
	goto u
w:
	bE = L - Z
	goto dE
dx:
	bF = -1
	goto c
bL:
	kA = base.B2i32(bG < 0)
	if bG < 0 {
		s = x
		goto b
	}
	e0 = kA
	goto bM
bO:
	m.StepsLeft = b - 1
	kC = Fn7602(m, c)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		f = x
		g = bH
		h = c
		i = bI
		j = aH
		k = aI
		l = aJ
		n = aK
		o = 21
		goto a
	}
	bJ = kC
	goto bP
bQ:
	if bJ != 0 {
		fa = bJ
		fb = bH
		fc = bI
		aN = aH
		goto b0
	}
	e1 = c + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e2&8192 != 0 {
		goto dF
	}
	cU = e1
dG:
	e3 = 127
	e4 = int32(uint32(e2)>>22) & e3
	bK = e4
	bL = base.B2i32(e4 != e3)
	aL = cU
	aM = cU + aH
	goto bR
dF:
	kF = *(*int32)(unsafe.Add(a, uint32(e1)))
	cU = kF
	goto dG
bS:
	e5 = kG
	goto bT
bU:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 22) != 0 {
		goto dH
	}
	e6 = bK
dI:
	bM = e6
	goto bV
dH:
	m.StepsLeft = b - 1
	kI = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		f = bK
		g = bL
		h = c
		i = aL
		j = aM
		k = aI
		l = aJ
		n = aK
		o = 22
		goto a
	}
	e6 = kI
	goto dI
bW:
	e7 = 0
	if bM < e7 {
		cV = e7
		goto x
	}
	e8 = bM & 16777215
	kL = *(*int32)(unsafe.Add(a, _consts[12]))
	if kL <= e8 {
		cV = 0
		goto x
	}
	kM = *(*int32)(unsafe.Add(a, uint32(e8<<4)+uint32(_consts[13])))
	cV = kM
x:
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = cV
	bO = kN & 3145728
	goto bX
bY:
	m.StepsLeft = b - 1
	kP = Fn7600(m, aL, aM, bN, bO)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		f = bN
		g = bO
		h = c
		i = aL
		j = aM
		k = aI
		l = aJ
		n = aK
		o = 23
		goto a
	}
	e9 = kP
	goto bZ
b1:
	fd = 0
	fe = base.B2i32(aN+1073741824 < fd)
	if fe != fd {
		cW = fe
		goto b2
	}
	ff = 1
	s = aN<<(uint(ff)%32) | ff
	goto b
b3:
	cX = 0
	kT = m.G1
	if kT == 2 {
		goto dJ
	}
	aO = aN
	fg = cX
	fh = cX
dK:
	k1 = m.G1
	if k1 == 2 {
		goto dL
	}
	fi = cX
dM:
	k8 = m.G1
	if k8 == 0 {
		goto dN
	}
	bP = fg
	bQ = fh
dO:
	la = m.G1
	fk = 0
	if base.B2i32(la == fk)|base.B2i32(fi == fk) != 0 {
		goto dP
	}
	aa = bP
dQ:
	ld = m.G1
	if ld == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lo = m.G1
	if lo == 1 {
		f = cW
		g = fb
		h = c
		i = fc
		j = aN
		k = aI
		l = aJ
		n = aK
		o = 24
		goto a
	}
	fp = fo
	goto b4
dJ:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 12
	kX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(cY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	aO = kY
	fg = kZ
	fh = k0
	goto dK
dS:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = 0
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aO
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = bQ
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	fo = 0
	goto y
dL:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fi = k7
	goto dM
dN:
	fj = aO >> 31
	k9 = *(*int32)(unsafe.Add(a, _consts[16]))
	bP = k9
	bQ = fj ^ aO - fj
	goto dO
dP:
	cZ = 1
	m.StepsLeft = b - 1
	lb = Fn3252(m, bP, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == cZ {
		goto dS
	}
	aa = lb
	goto dQ
dR:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if c0&16384 != 0 {
		goto dT
	}
	le = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(le))) = bQ
	fm = c0
	fn = 1
dU:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = fn
	if aO < 0 {
		goto dV
	}
dW:
	fo = aa
	goto y
dT:
	fl = c0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	fm = fl
	fn = bQ
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm & -8193
	goto dW
b5:
	m.G0 = t + 16
	m.StepsLeft = b
	return s
}
func Fn7712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, h2, h3, h4, h5, h6, J, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, am, aa, d, e2, aj, e3, c7, aw, V, bE, an, e4, ik int32
	var il, im, in, io, ip, iq, h, ir, is, c8, bF, c, e, it, iu, iv int32
	var e5, c9, e6, iw, ix, aG, aH, iy, da, iz, e7, db, iA, iB, iC, iD int32
	var iE, e8, iF, iG, ax, e9, iH, iI, iJ, iK, iL, iM, iN, dc, iO, fa int32
	var bG, fb, iP, bH, iQ, fc, iR, iS, dd, iT, aI, fd, iU, iV, de, iW int32
	var iX, fe, iY, ff, iZ, fg, fh, fi, i0, i1, i2, i3, i4, i5, fj, i6 int32
	var i7, i8, df, i9, fk, f, ac, ja, fl, fm, jb, dg, fn, jc, jd, je int32
	var j, aJ, T, K, jf, fo, jg, jh, fp, ji, dh, jj, fq, jk, bI, aK int32
	var jl, fr, jm, jn, fs, jo, ft, aL, bJ, jp, fu, jq, di, jr, js, jt int32
	var ju, jv, bK, jw, jx, jy, jz, ay, bL, fv, fw, jA, jB, jC, jD, jE int32
	var jF, jG, dj, jH, jI, fx, aM, ao, jJ, jK, fy, jL, jM, fz, bM, jN int32
	var fA, jO, jP, dk, dl, jQ, fB, jR, jS, fC, fD, fE, fF, jT, jU, jV int32
	var jW, jX, jY, bN, jZ, j0, j1, fG, j2, dm, j3, fH, fI, i, j4, j5 int32
	var aN, bO, j6, j7, j8, g, j9, aO, ka, bP, bQ, az, kb, kc, kd, fJ int32
	var ke, fK, bR, bS, kf, bT, kg, kh, ki, fL, kj, fM, aP, aQ, kk, bU int32
	var kl, km, kn, ko, kp, fN, dn, do, kq, bV, fO, bW, kr, bX, ks, kt int32
	var ku, bY, kv, fP, kw, kx, ky, G, fQ, I, kz, kA, fR, aR, bZ, kB int32
	var kC, kD, D, kE, dp, dq, ad, b0, kF, fS, kG, kH, kI, P, kJ, fT int32
	var fU, fV, dr, kK, aS, kL, kM, kN, kO, kP, aT, kQ, kR, kS, kT, kU int32
	var ae, fW, fX, fY, fZ, kV, kW, kX, kY, kZ, k0, k1, aA, k2, k3, aU int32
	var b1, aB, ds, dt, k4, f0, k5, k6, f1, k7, k8, b2, k9, la, f2, lb int32
	var du, lc, b3, ld, le, b4, lf, lg, lh, aV, li, lj, b5, lk, ll, lm int32
	var dv, dw, ln, lo, dx, lp, lq, lr, aW, aX, aY, ls, lt, lu, lv, lw int32
	var lx, aZ, ly, lz, lA, lB, lC, b6, lD, lE, b7, f3, f4, f5, f6, f7 int32
	var b8, lF, b9, lG, f8, dy, lH, ca, lI, lJ, lK, lL, lM, cb, lN, lO int32
	var lP, a0, f9, ga, lQ, lR, lS, lT, lU, lV, lW, dz, lX, lY, gb, lZ int32
	var cc, ap, gc, l3, cd, l4, gd, l5, l6, ge, l7, l8, gf, l9, ma, gg int32
	var gh, mb, mc, md, me, mf, mg, ce, mh, mi, mj, mk, ml, gi, mm, gj int32
	var X, cf, cg, mn, gk, gl, ch, mo, aC, mp, mq, mr, ms, mt, aq, mu int32
	var mv, mw, mx, my, mz, mA, dA, a1, dB, gm, gn, ci, cj, mB, mC, mD int32
	var mE, mF, mG, mH, ck, mI, mJ, gp, cl, cm, mK, mL, cn, mM, gq, gr int32
	var mN, mO, a2, mP, gs, co, mQ, gt, mR, gu, mS, aD, mT, gv, mU, gw int32
	var dC, dD, mV, mW, mX, dE, mY, dF, dG, dH, dI, dJ, mZ, m0, m1, m2 int32
	var m3, m4, ar, m5, m6, m7, gx, m8, gy, cp, ab, m9, a3, na, nb, nc int32
	var nd, ne, af, nf, ng, nh, ni, nj, nk, nl, nm, nn, a4, dK, dL, dM int32
	var dN, dO, gz, dP, dQ, no, np, nq, nr, ns, nt, nu, dR, nv, nw, dS int32
	var ak, nx, gA, ny, nz, dT, nA, gB, gC, as, gD, dU, dV, dW, nB, nC int32
	var dX, dY, dZ, cq, d0, d1, nD, nE, gE, nF, gF, nG, gG, gH, gI, gJ int32
	var nH, nI, nJ, nK, nL, nM, ag, nN, nO, nP, gK, nQ, cr, nR, cs, nS int32
	var d2, gL, d3, ct, nT, nU, nV, gM, nW, nX, d4, d5, gN, d6, d7, nY int32
	var gO, cu, gP, cv, gQ, d8, gR, nZ, gS, gT, n0, gU, gV, gW, gX, gY int32
	var gZ, g0, cw, n1, g1, g2, g3, n2, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, n3, aE, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, n4, n5, n6, hl, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, n7, n8, cx, n9, oa, ob, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, oc, od, oe, ei, cy, cz, cA, cB, cC, cD, cE, cF, cG, of, og int32
	var cH, oh, oi, oj, hm, hn, ej, ek, el, aF, em, en, eo, ep, eq, er int32
	var es, ok, ol, cI, cJ, om, on, oo, et, eu, ev, ew, ex, ey, ez, cK int32
	var eA, eB, eC, eD, eE, op, cL, oq, or, os, ot, ou, cM, ov, ow, ox int32
	var bo, ho, hp, oy, oz, oA, oB, oC, oD, oE, eF, oF, oG, hq, oH, cN int32
	var at, hr, oI, cO, oJ, hs, oK, oL, ht, oM, oN, hu, oO, oP, hv, hw int32
	var oQ, oR, oS, oT, oU, oV, cP, oW, oX, oY, oZ, o0, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, o1, o2, o3, o4, o5, o6, L int32
	var o7, o8, o9 int32
	var bp, pa, pb, pc, pd, pe, N, U, O, F, R, cQ, pf, hx, al, cR int64
	var hy, hz, cS, hA, hB, hC, hD, hE, hF, eG, eH, eI, eJ, cT, pg, cU int64
	var eK, eL, ph, hG, hH, hI, ah, Q, ai, H, hJ, hK, E, hL, cV, cW int64
	var hM, hN, eM, eN, au, Y, hO, S, W, cX, pi, cY, hP, av, bq, hQ int64
	var br, eO, bs, eP, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, bt int64
	var bu, bv, bw, bx, eQ, eR, eS, eT, eU, by, bz, bA, bB, bC, cZ, c0 int64
	var bD, c1, c2, c3, eV, c4, eW, eX, c5, eY, eZ, e0, e1, pj, c6, y int64
	var z, A, B, C int64
	Z = 0
	bp = 0
	h2 = m.G1
	if h2 == 2 {
		goto v
	}
	am = l0
	aa = l1
	d = l2
	e2 = Z
	aj = Z
	e3 = Z
	c7 = Z
	aw = Z
	V = Z
	bE = Z
	an = Z
	e4 = Z
	N = bp
	U = bp
	O = bp
	F = bp
	R = bp
w:
	ik = m.G1
	if ik == 2 {
		goto x
	}
	h = Z
y:
	ir = m.G1
	if ir == 0 {
		goto z
	}
	bF = e2
	c = e3
	e = e4
A:
	it = m.G1
	if it == 0 {
		goto B
	}
	aG = bF
	aH = c7
C:
	iy = m.G1
	if iy == 0 {
		goto D
	}
	da = am
E:
	iz = m.G1
	e7 = 0
	if base.B2i32(iz == e7)|base.B2i32(h == e7) != 0 {
		goto F
	}
	fk = bE
G:
	f = da
	ac = fk
H:
	ja = m.G1
	if ja == 0 {
		goto I
	}
	j = aa
	aJ = aG
	T = aH
	K = aw
J:
	jf = m.G1
	if aJ != 0 {
		goto K
	}
	fo = 1
L:
	if fo != 0 {
		goto M
	}
	fq = aJ
N:
	jk = m.G1
	if jk == 0 {
		goto O
	}
	bI = fq
	aK = an
P:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	fs = bI
R:
	jo = m.G1
	if jo == 0 {
		goto S
	}
	aL = fs
	bJ = aj
T:
	jp = m.G1
	if bJ != 0 {
		goto U
	}
	fu = 1
V:
	if fu != 0 {
		goto W
	}
	fI = aL
	i = aK
X:
	j4 = m.G1
	if j4 == 0 {
		goto Y
	}
	aN = fI
	bO = bJ
Z:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	g = ac
ab:
	j9 = m.G1
	if j9 != 0 {
		goto ac
	}
	aO = base.B2i32(g == 0)
ad:
	ka = m.G1
	if ka == 0 {
		goto ae
	}
	bP = aN
	bQ = aO
	az = V
af:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	fJ = bP
ah:
	ke = m.G1
	if ke == 0 {
		goto ai
	}
	bR = fJ
	bS = bQ
	cQ = U
aj:
	kf = m.G1
	if kf == 0 {
		goto ak
	}
	bT = bS
al:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
an:
	ki = m.G1
	if ki == 0 {
		goto ao
	}
	hx = cQ
ap:
	fL = bT
	al = hx
aq:
	kj = m.G1
	if kj == 0 {
		goto ar
	}
	aP = bR
	aQ = fL
	cR = R
as:
	kk = m.G1
	if kk == 0 {
		goto at
	}
	bU = az
au:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(h == 7) != 0 {
		goto av
	}
aw:
	kn = m.G1
	if kn == 0 {
		goto ax
	}
	fN = aQ
	hB = N
	hC = O
	hD = cR
ay:
	dn = fN
	do = bU
	hE = hB
	hF = hC
	eG = hD
az:
	kq = m.G1
	if kq == 0 {
		goto aA
	}
	bV = aP
	fO = dn
	bW = do
	eH = hE
	eI = al
	eJ = hF
	cT = eG
aB:
	kr = m.G1
	if kr != 0 {
		goto aC
	}
	bX = c + 32
aD:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
aF:
	ku = m.G1
	if ku == 0 {
		goto aG
	}
	bY = bX
	cU = eH
	eK = eI
	eL = eJ
aH:
	kv = m.G1
	if bY != 0 {
		goto aI
	}
	fP = 1
aJ:
	if fP != 0 {
		goto aK
	}
	hH = cU
aL:
	ky = m.G1
	if ky != 0 {
		goto aM
	}
	hI = 0
aN:
	G = bV
	fQ = bY
	I = bW
	ah = hH
	Q = eK
	ai = eL
	H = hI
aO:
	kz = m.G1
	if kz == 0 {
		goto aP
	}
	aR = fQ
	bZ = T
aQ:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	D = bZ
aS:
	kE = m.G1
	if kE == 0 {
		goto aT
	}
	ad = aR
	b0 = K
aU:
	kF = m.G1
	if b0 != 0 {
		goto aV
	}
	fS = 1
aW:
	if fS != 0 {
		goto aX
	}
aY:
	kI = m.G1
	if kI == 0 {
		goto aZ
	}
	P = b0
	E = F
a0:
	kJ = m.G1
	if kJ == 0 {
		goto a1
	}
	dr = f
	eM = ah
	eN = ai
a2:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(h == 12) != 0 {
		goto a3
	}
a4:
	lC = m.G1
	if lC == 0 {
		goto a5
	}
	b6 = dr
	au = eM
	Y = eN
a6:
	lD = m.G1
	if lD == 0 {
		goto a7
	}
	f5 = b6
	f6 = j
	hO = Q
a8:
	f7 = f5
	b8 = f6
	S = au
	W = hO
	cX = Y
a9:
	lF = m.G1
	if lF != 0 {
		goto ba
	}
	b9 = base.B2i32(S != 0)
bb:
	lG = m.G1
	if lG == 0 {
		goto bc
	}
	dy = b9
bd:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(h == 13) != 0 {
		goto be
	}
bf:
	ml = m.G1
	if ml == 0 {
		goto bg
	}
	gi = dy
bh:
	mm = m.G1
	if mm == 0 {
		goto bi
	}
	X = gi
	cf = b8
	cg = ad
	av = cX
bj:
	mn = m.G1
	if mn == 0 {
		goto bk
	}
	ch = cf
bl:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(h == 14) != 0 {
		goto bm
	}
	gy = cg
bn:
	cp = ch
	ab = gy
g:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(h == 15) != 0 {
		goto bo
	}
	cr = cp
bp:
	nR = m.G1
	if nR == 0 {
		goto bq
	}
	d3 = X
	ct = cr
br:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(h == 16) != 0 {
		goto bs
	}
bt:
	nV = m.G1
	if nV == 0 {
		goto bu
	}
	g4 = d3
	g5 = ct
	g6 = G
	g7 = D
	g8 = P
	g9 = I
	ha = g
	hb = e
	hU = S
	hV = av
	hW = E
	hX = H
bv:
	hc = g4
	hd = g5
	he = g6
	hf = ab
	hg = g7
	hh = g8
	hi = g9
	hj = ha
	hk = hb
	hY = hU
	hZ = hV
	h0 = hW
	h1 = hX
bw:
	n3 = m.G1
	if n3 == 0 {
		goto bx
	}
	aE = hc
	a5 = hd
	a6 = he
	a7 = hf
	a8 = hg
	a9 = hh
	ba = hi
	bb = hj
	bc = i
	bd = hk
	bt = hY
	bu = W
	bv = hZ
	bw = h0
	bx = h1
c:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(h == 17) != 0 {
		goto by
	}
bz:
	n6 = m.G1
	if n6 == 0 {
		goto bA
	}
	hl = aE
	d9 = a5
	ea = a6
	eb = a7
	ec = a8
	ed = a9
	ee = ba
	ef = bb
	eg = bc
	eh = bd
	eQ = bt
	eR = bu
	eS = bv
	eT = bw
	eU = bx
bB:
	n7 = m.G1
	if n7 == 0 {
		goto bC
	}
	cx = hl
bD:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(h == 18) != 0 {
		goto bE
	}
bF:
	ob = m.G1
	if ob == 0 {
		goto bG
	}
	be = cx
	bf = d9
	bg = ea
	bh = eb
	bi = ec
	bj = ed
	bk = ee
	bl = ef
	bm = eg
	bn = eh
	by = eQ
	bz = eR
	bA = eS
	bB = eT
	bC = eU
d:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(h == 19) != 0 {
		goto bH
	}
bI:
	oe = m.G1
	if oe == 0 {
		goto bJ
	}
	ei = be
	cy = bf
	cz = bg
	cA = bh
	cB = bi
	cC = bj
	cD = bk
	cE = bl
	cF = bm
	cG = bn
	cZ = by
	c0 = bz
	bD = bA
	c1 = bB
	c2 = bC
h:
	of = m.G1
	if of == 0 {
		goto bK
	}
	cH = ei
bL:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(h == 20) != 0 {
		goto bM
	}
bN:
	oj = m.G1
	if oj == 0 {
		goto bO
	}
	hm = cH
	hn = cy
	ej = d
	ek = cz
	el = cA
	aF = c
	em = h
	en = cB
	eo = cC
	ep = cD
	eq = cE
	er = cF
	es = cG
	c3 = cZ
	eV = c0
	c4 = bD
	eW = c1
	eX = c2
bP:
	ok = m.G1
	if ok == 0 {
		goto bQ
	}
	cI = hm
	cJ = hn
bR:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(em == 21) != 0 {
		goto bS
	}
bT:
	oo = m.G1
	if oo == 0 {
		goto bU
	}
	et = cI
	eu = cJ
	ev = ej
	ew = ek
	ex = el
	ey = aF
	ez = em
	cK = en
	eA = eo
	eB = ep
	eC = eq
	eD = er
	eE = es
	c5 = c3
	eY = eV
	eZ = c4
	e0 = eW
	e1 = eX
i:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(ez == 22) != 0 {
		goto bV
	}
bW:
	o0 = m.G1
	if o0 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 88
	h6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	h8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(J)+20))
	pa = *(*int64)(unsafe.Add(a, uint32(J)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(J)+32))
	pb = *(*int64)(unsafe.Add(a, uint32(J)+36))
	pc = *(*int64)(unsafe.Add(a, uint32(J)+44))
	id = *(*int32)(unsafe.Add(a, uint32(J)+52))
	pd = *(*int64)(unsafe.Add(a, uint32(J)+56))
	ie = *(*int32)(unsafe.Add(a, uint32(J)+64))
	pe = *(*int64)(unsafe.Add(a, uint32(J)+68))
	ig = *(*int32)(unsafe.Add(a, uint32(J)+76))
	ih = *(*int32)(unsafe.Add(a, uint32(J)+80))
	ii = *(*int32)(unsafe.Add(a, uint32(J)+84))
	ij = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = h7
	aa = ij
	d = h8
	e2 = h9
	aj = ia
	e3 = ib
	c7 = ic
	aw = id
	V = ie
	bE = ig
	an = ih
	e4 = ii
	N = pa
	U = pb
	O = pc
	F = pd
	R = pe
	goto w
a:
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = x
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 4
	o6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(L)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = s
	*(*int64)(unsafe.Add(a, uint32(L)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(L)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+84)) = w
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 88
	m.StepsLeft = b
	return 0
x:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	h = iq
	goto y
z:
	is = m.G0
	c8 = is + -64
	m.G0 = c8
	bF = base.B2i32(am <= 0)
	c = c8
	e = c8
	goto A
B:
	if bF != 0 {
		aE = am
		a5 = aa
		a6 = bF
		a7 = aj
		a8 = c7
		a9 = aw
		ba = V
		bb = bE
		bc = an
		bd = e
		bt = N
		bu = U
		bv = O
		bw = F
		bx = R
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(am<<2+aa-4)))
	iv = m.G0
	e5 = 16
	c9 = iv - e5
	m.G0 = c9
	e6 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = e6
	iw = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	m.StepsLeft = b - 1
	ix = Fn8587(m, iw)
	a = m.M
	b = m.StepsLeft
	m.G0 = c9 + e5
	aG = iu
	aH = ix
	goto C
D:
	if aH == 0 {
		f = am
		ac = 2
		goto H
	}
	da = am - 1
	goto E
F:
	db = 0
	iA = m.G1
	if iA == 2 {
		goto bY
	}
	ax = aG
	e9 = db
bZ:
	iH = m.G1
	if iH == 2 {
		goto b0
	}
	dc = db
b1:
	iO = m.G1
	if iO == 0 {
		goto b2
	}
	bG = e9
	fb = db
b3:
	iP = m.G1
	if iP == 0 {
		goto b4
	}
	bH = bG
b5:
	iQ = m.G1
	fc = 0
	if base.B2i32(iQ == fc)|base.B2i32(dc == fc) != 0 {
		goto b6
	}
	dd = ax
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	aI = dd
	fd = bH
b9:
	iU = m.G1
	if iU == 0 {
		goto ca
	}
	de = fd
cb:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(dc == 1) != 0 {
		goto cc
	}
	ff = aI
cd:
	iZ = m.G1
	if iZ == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i9 = m.G1
	if i9 == 1 {
		k = da
		l = aa
		n = d
		o = aG
		p = aj
		q = c
		r = aH
		s = aw
		t = V
		u = bE
		v = an
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 0
		goto a
	}
	fk = df
	goto G
bY:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 8
	iE = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(e8)))
	iG = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	ax = iF
	e9 = iG
	goto bZ
j:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = fi
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fg
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fh
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	df = 0
	goto e
b0:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dc = iN
	goto b1
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(ax)))
	bG = fa
	fb = fa & 32768
	goto b3
b4:
	if fb != 0 {
		aI = ax
		fd = bG
		goto b9
	}
	bH = int32(uint32(bG)>>16) & 15
	goto b5
b6:
	m.StepsLeft = b - 1
	iR = Fn4745(m, ax, bH)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		fg = ax
		fh = bH
		fi = 0
		goto j
	}
	dd = iR
	goto b7
b8:
	df = dd
	goto e
ca:
	iV = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	de = iV
	goto cb
cc:
	m.StepsLeft = b - 1
	iX = Fn4745(m, aI, de)
	a = m.M
	b = m.StepsLeft
	fe = 1
	iY = m.G1
	if iY == fe {
		fg = aI
		fh = de
		fi = fe
		goto j
	}
	ff = iX
	goto cd
ce:
	df = ff
	goto e
I:
	if uint32(f) < 2 {
		aE = f
		a5 = aa
		a6 = aG
		a7 = aj
		a8 = aH
		a9 = aw
		ba = V
		bb = ac
		bc = an
		bd = e
		bt = N
		bu = U
		bv = O
		bw = F
		bx = R
		goto c
	}
	fl = 2
	fm = 1
	if f != fl {
		goto cf
	}
	dg = fl
	fn = fm
cg:
	if fn == 0 {
		aE = f
		a5 = aa
		a6 = fm
		a7 = aj
		a8 = dg
		a9 = aw
		ba = V
		bb = ac
		bc = an
		bd = e
		bt = N
		bu = U
		bv = O
		bw = F
		bx = R
		goto c
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	jd = *(*int32)(unsafe.Add(a, _consts[71]))
	je = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = je
	aJ = jd
	T = dg
	K = jc
	goto J
cf:
	jb = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	dg = jb
	fn = base.B2i32(f == 3)
	goto cg
K:
	fo = jf
	goto L
M:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(h == 1) != 0 {
		goto ch
	}
	dh = aJ
ci:
	jj = m.G1
	if jj == 0 {
		goto cj
	}
ck:
	fq = dh
	goto N
ch:
	m.StepsLeft = b - 1
	jh = Fn7939(m, 16786084, 9)
	a = m.M
	b = m.StepsLeft
	fp = 1
	ji = m.G1
	if ji == fp {
		k = f
		l = j
		n = d
		o = aJ
		p = aj
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = an
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = fp
		goto a
	}
	dh = jh
	goto ci
cj:
	*(*int32)(unsafe.Add(a, _consts[71])) = dh
	goto ck
O:
	bI = c + 32
	aK = 1
	goto P
Q:
	fr = 1
	m.StepsLeft = b - 1
	jm = Fn3477(m, ac, 18726628, fr, bI)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == fr {
		k = f
		l = j
		n = d
		o = bI
		p = aj
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = aK
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 2
		goto a
	}
	fs = jm
	goto R
S:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aL = ft
	bJ = base.B2i32(ft == 10)
	goto T
U:
	fu = jp
	goto V
W:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 3) != 0 {
		goto cl
	}
	dm = aL
cm:
	j3 = m.G1
	if j3 != 0 {
		goto cn
	}
	fH = base.B2i32(dm != 0)
co:
	fI = dm
	i = fH
	goto X
cl:
	di = 0
	jr = m.G1
	if jr == 2 {
		goto cp
	}
	ay = aL
	bL = 16786084
	fv = di
	fw = di
cq:
	jA = m.G1
	if jA == 2 {
		goto cr
	}
	dj = di
cs:
	jH = m.G1
	if jH == 0 {
		goto ct
	}
	aM = fv
	ao = fw
cu:
	jJ = m.G1
	if jJ == 0 {
		goto cv
	}
	jK = m.G1
	fy = 0
	if base.B2i32(jK == fy)|base.B2i32(dj == fy) != 0 {
		goto cw
	}
cx:
	jM = m.G1
	if jM != 0 {
		goto cy
	}
	fz = base.B2i32(ay != 2)
cz:
	bM = fz
k:
	jN = m.G1
	if jN == 0 {
		goto cA
	}
	fA = bM
cB:
	jO = m.G1
	if jO == 0 {
		goto cC
	}
	dk = ay
	dl = bL
cD:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(dj == 1) != 0 {
		goto cE
	}
cF:
	jS = m.G1
	if jS == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j2 = m.G1
	if j2 == 1 {
		k = f
		l = j
		n = d
		o = aL
		p = bJ
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = aK
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 3
		goto a
	}
	dm = fG
	goto cm
cp:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 16
	jv = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bK)))
	jx = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ay = jw
	bL = jx
	fv = jz
	fw = jy
	goto cq
m:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = fF
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = fC
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = fE
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 16
	fG = 0
	goto l
cr:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	dj = jG
	goto cs
ct:
	jI = m.G0
	fx = jI - 32
	m.G0 = fx
	aM = 1
	ao = fx
	goto cu
cv:
	switch ay {
	case 0:
		goto cH
	default:
	case 6:
		bM = aM
		goto k
	}
	fA = aM
	goto cB
cH:
	bM = 0
	goto k
cw:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, ao)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		fC = ay
		fD = bL
		fE = aM
		fF = 0
		goto m
	}
	goto cx
cy:
	fz = aM
	goto cz
cA:
	m.G0 = ao + 32
	fG = bM
	goto l
cC:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ay
	jP = *(*int32)(unsafe.Add(a, _consts[17]))
	dk = jP
	dl = ao + 16
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3993(m, dk, 17977440, dl)
	a = m.M
	b = m.StepsLeft
	fB = 1
	jR = m.G1
	if jR == fB {
		fC = dk
		fD = dl
		fE = fA
		fF = fB
		goto m
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	fH = aK
	goto co
Y:
	j5 = *(*int32)(unsafe.Add(a, _consts[72]))
	aN = 0
	bO = j5
	goto Z
aa:
	m.StepsLeft = b - 1
	j7 = Fn6075(m, j, bO)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = f
		l = j
		n = d
		o = aN
		p = bO
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = i
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 4
		goto a
	}
	g = j7
	goto ab
ac:
	aO = bO
	goto ad
ae:
	if aO != 0 {
		bV = aN
		fO = aO
		bW = V
		eH = N
		eI = U
		eJ = O
		cT = R
		goto aB
	}
	if f == 3 {
		hl = f
		d9 = j
		ea = aN
		eb = aO
		ec = T
		ed = K
		ee = V
		ef = g
		eg = i
		eh = e
		eQ = N
		eR = U
		eS = O
		eT = F
		eU = R
		goto bB
	}
	bP = c + 60
	bQ = c + 56
	az = c + 52
	goto af
ag:
	m.StepsLeft = b - 1
	kc = Fn6817(m, j, bP, bQ, az)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		k = f
		l = j
		n = d
		o = bP
		p = bQ
		q = c
		r = T
		s = K
		t = az
		u = g
		v = i
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 5
		goto a
	}
	fJ = kc
	goto ah
ai:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bR = fK
	bS = base.B2i32(fK == 2)
	cQ = 0
	goto aj
ak:
	if bS != 0 {
		fL = bS
		al = cQ
		goto aq
	}
	bT = c + 32
	goto al
am:
	m.StepsLeft = b - 1
	Fn7824(m, bT, bR, j)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		k = f
		l = j
		n = d
		o = bR
		p = bT
		q = c
		r = T
		s = K
		t = az
		u = g
		v = i
		w = e
		y = N
		z = cQ
		A = O
		B = F
		C = R
		x = 6
		goto a
	}
	goto an
ao:
	pf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	hx = pf
	goto ap
ar:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP = base.B2i32(fM == 2)
	aQ = fM
	cR = al
	goto as
at:
	if aP != 0 {
		dn = aQ
		do = az
		hE = N
		hF = O
		eG = cR
		goto az
	}
	bU = c + 32
	goto au
av:
	m.StepsLeft = b - 1
	Fn7824(m, bU, aQ, j)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		k = f
		l = j
		n = d
		o = aP
		p = aQ
		q = c
		r = T
		s = K
		t = bU
		u = g
		v = i
		w = e
		y = N
		z = al
		A = O
		B = F
		C = cR
		x = 7
		goto a
	}
	goto aw
ax:
	ko = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	hz = base.I64_extend_i32_u(base.B2i32(ko == 0) & base.B2i32(hy != -1))
	cS = hy + hz
	kp = base.B2i32(uint64(al) < uint64(cS))
	if uint64(al) < uint64(cS) {
		goto cI
	}
	hA = al
cJ:
	fN = kp
	hB = cS
	hC = hz
	hD = hA
	goto ay
cI:
	hA = cS
	goto cJ
aA:
	G = aP
	fQ = dn
	I = do
	ah = 1
	Q = al
	ai = 0
	H = eG
	goto aO
aC:
	bX = fO
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn7824(m, bX, j, 10)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		k = f
		l = j
		n = d
		o = bV
		p = bX
		q = c
		r = T
		s = K
		t = bW
		u = g
		v = i
		w = e
		y = eH
		z = eI
		A = eJ
		B = F
		C = cT
		x = 8
		goto a
	}
	goto aF
aG:
	pg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bY = base.B2i32(f != 3)
	cU = 1
	eK = 0
	eL = pg
	goto aH
aI:
	fP = kv
	goto aJ
aK:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(h == 9) != 0 {
		goto cK
	}
	hG = cU
cL:
	hH = hG
	goto aL
cK:
	m.StepsLeft = b - 1
	ph = Fn7825(m, K)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		k = f
		l = j
		n = d
		o = bV
		p = bY
		q = c
		r = T
		s = K
		t = bW
		u = g
		v = i
		w = e
		y = cU
		z = eK
		A = eL
		B = F
		C = cT
		x = 9
		goto a
	}
	hG = ph
	goto cL
aM:
	hI = cT
	goto aN
aP:
	kA = base.B2i32(f == 3)
	if f == 3 {
		goto cM
	}
	fR = K
cN:
	aR = kA
	bZ = fR
	goto aQ
cM:
	fR = T
	goto cN
aR:
	m.StepsLeft = b - 1
	kC = Fn6098(m, bZ)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		k = f
		l = j
		n = d
		o = G
		p = aR
		q = c
		r = bZ
		s = K
		t = I
		u = g
		v = i
		w = e
		y = ah
		z = Q
		A = ai
		B = F
		C = H
		x = 10
		goto a
	}
	D = kC
	goto aS
aT:
	if d == 0 {
		be = f
		bf = j
		bg = G
		bh = aR
		bi = D
		bj = K
		bk = I
		bl = g
		bm = i
		bn = e
		by = ah
		bz = Q
		bA = ai
		bB = F
		bC = H
		goto d
	}
	if d&3 != 0 {
		be = f
		bf = j
		bg = G
		bh = aR
		bi = D
		bj = K
		bk = I
		bl = g
		bm = i
		bn = e
		by = ah
		bz = Q
		bA = ai
		bB = F
		bC = H
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	dq = dp & 2048
	if dq != 0 {
		be = f
		bf = j
		bg = G
		bh = dq
		bi = D
		bj = dp
		bk = I
		bl = g
		bm = i
		bn = e
		by = ah
		bz = Q
		bA = ai
		bB = F
		bC = H
		goto d
	}
	ad = dq
	b0 = base.B2i32(dp&16415 != 16389)
	goto aU
aV:
	fS = kF
	goto aW
aX:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(h == 11) != 0 {
		goto cO
	}
cP:
	goto aY
cO:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		k = f
		l = j
		n = d
		o = G
		p = ad
		q = c
		r = D
		s = b0
		t = I
		u = g
		v = i
		w = e
		y = ah
		z = Q
		A = ai
		B = F
		C = H
		x = 11
		goto a
	}
	goto cP
aZ:
	hJ = int64(*(*int32)(unsafe.Add(a, uint32(d+12))))
	if hJ < 0 {
		goto cQ
	}
	hK = hJ << 3
cR:
	P = base.B2i32(g == 0)
	E = hK
	goto a0
cQ:
	hK = -1
	goto cR
a1:
	if P != 0 {
		b6 = f
		au = ah
		Y = ai
		goto a6
	}
	fT = base.B2i32(uint64(E) < uint64(Q))
	if fT == 0 {
		goto cS
	}
	fV = fT
	hM = ah
	hN = ai
cT:
	dr = fV
	eM = hM
	eN = hN
	goto a2
cS:
	if G != 0 {
		goto cU
	}
	hL = H
cV:
	cV = hL - Q
	cW = E - Q
	fU = base.B2i32(uint64(cV) <= uint64(cW))
	if uint64(cV) <= uint64(cW) {
		f7 = fU
		b8 = j
		S = cV
		W = Q
		cX = cW
		goto a9
	}
	fV = fU
	hM = cV
	hN = cW
	goto cT
cU:
	hL = E
	goto cV
a3:
	aS = 0
	kL = m.G1
	if kL == 2 {
		goto cW
	}
	ae = j
	fW = aS
	fX = aS
	fY = aS
	fZ = aS
cX:
	kV = m.G1
	if kV == 2 {
		goto cY
	}
	aA = aS
cZ:
	k2 = m.G1
	if k2 == 0 {
		goto c0
	}
	b1 = fW
	aB = fX
	ds = fY
	dt = fZ
c1:
	k4 = m.G1
	f0 = 0
	if base.B2i32(k4 == f0)|base.B2i32(aA == f0) != 0 {
		goto c2
	}
	f1 = b1
c3:
	k7 = m.G1
	if k7 == 0 {
		goto c4
	}
	b2 = f1
c5:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(aA == 1) != 0 {
		goto c6
	}
	du = b2
c7:
	lc = m.G1
	if lc != 0 {
		goto c8
	}
	b3 = base.B2i32(du == 0)
c9:
	ld = m.G1
	if ld == 0 {
		goto da
	}
	b4 = b3
db:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(aA == 2) != 0 {
		goto dc
	}
	aV = b4
dd:
	li = m.G1
	if li == 0 {
		goto de
	}
	b5 = ae
df:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(aA == 3) != 0 {
		goto dg
	}
dh:
	lm = m.G1
	if lm == 0 {
		goto di
	}
	dv = b5
	dw = aV
n:
	ln = m.G1
	if ln == 0 {
		goto dj
	}
	dx = dv
dk:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(aA == 4) != 0 {
		goto dl
	}
dm:
	lr = m.G1
	if lr == 0 {
		goto dn
	}
do:
	lB = m.G1
	if lB == 1 {
		k = dr
		l = j
		n = d
		o = G
		p = ad
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = eM
		z = Q
		A = eN
		B = E
		C = H
		x = 12
		goto a
	}
	goto a4
cW:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 20
	kP = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	kR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	kU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ae = kQ
	fW = kU
	fX = kR
	fY = kS
	fZ = kT
	goto cX
b:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = aY
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = dt
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 20
	goto do
cY:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	aA = k1
	goto cZ
c0:
	k3 = m.G0
	aU = k3 - 16
	m.G0 = aU
	b1 = aU + 12
	aB = aU
	ds = aU + 8
	dt = aU + 4
	goto c1
c2:
	m.StepsLeft = b - 1
	k5 = Fn6817(m, ae, b1, ds, dt)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		aW = ae
		aX = b1
		aY = 0
		goto b
	}
	f1 = k5
	goto c3
c4:
	k8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	b2 = k8
	goto c5
c6:
	m.StepsLeft = b - 1
	la = Fn7862(m, b2)
	a = m.M
	b = m.StepsLeft
	f2 = 1
	lb = m.G1
	if lb == f2 {
		aW = ae
		aX = b2
		aY = f2
		goto b
	}
	du = la
	goto c7
c8:
	b3 = du
	goto c9
da:
	if b3 != 0 {
		dv = ae
		dw = b3
		goto n
	}
	le = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	b4 = le
	goto db
dc:
	m.StepsLeft = b - 1
	lg = Fn7862(m, b4)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		aW = ae
		aX = b4
		aY = 2
		goto b
	}
	aV = lg
	goto dd
de:
	if aV == 0 {
		dv = ae
		dw = aV
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ae
	lj = *(*int32)(unsafe.Add(a, _consts[73]))
	b5 = lj
	goto df
dg:
	m.StepsLeft = b - 1
	Fn3993(m, b5, 16860149, aB)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		aW = b5
		aX = aV
		aY = 3
		goto b
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	lo = *(*int32)(unsafe.Add(a, _consts[73]))
	dx = lo
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn3993(m, dx, 16860072, 0)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		aW = dx
		aX = dw
		aY = 4
		goto b
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	lE = base.B2i32(uint64(E) < uint64(Y))
	if uint64(E) < uint64(Y) {
		ei = b6
		cy = lE
		cz = G
		cA = ad
		cB = D
		cC = P
		cD = I
		cE = g
		cF = i
		cG = e
		cZ = au
		c0 = Q
		bD = Y
		c1 = E
		c2 = H
		goto h
	}
	b7 = base.B2i32(Y == E)
	f3 = b7 & base.B2i32(b6 == 2)
	if f3 != 0 {
		ei = f3
		cy = b7
		cz = G
		cA = ad
		cB = D
		cC = P
		cD = I
		cE = g
		cF = i
		cG = e
		cZ = au
		c0 = Q
		bD = Y
		c1 = E
		c2 = H
		goto h
	}
	f4 = base.B2i32(uint64(E-Y) < uint64(au))
	if uint64(E-Y) < uint64(au) {
		hm = f4
		hn = b7
		ej = d
		ek = G
		el = ad
		aF = c
		em = h
		en = D
		eo = P
		ep = I
		eq = g
		er = i
		es = e
		c3 = au
		eV = Q
		c4 = Y
		eW = E
		eX = H
		goto bP
	}
	f5 = f4
	f6 = b7
	hO = Y
	goto a8
ba:
	b9 = f7
	goto bb
bc:
	if b9 != 0 {
		gi = b9
		goto bh
	}
	f8 = base.B2i32(D == 1)
	if D == 1 {
		hc = f8
		hd = b8
		he = G
		hf = ad
		hg = D
		hh = P
		hi = I
		hj = g
		hk = e
		hY = S
		hZ = cX
		h0 = E
		h1 = H
		goto bw
	}
	dy = f8
	goto bd
be:
	ca = 0
	lI = m.G1
	if lI == 2 {
		goto dp
	}
	a0 = D
	cY = 0
	f9 = ca
	ga = ca
dq:
	lQ = m.G1
	if lQ == 2 {
		goto dr
	}
	dz = ca
ds:
	lX = m.G1
	if lX == 0 {
		goto dt
	}
	cc = f9
	ap = ga
	gc = ca
du:
	l3 = m.G1
	if l3 == 0 {
		goto dv
	}
	cd = a0
dw:
	l4 = m.G1
	gd = 0
	if base.B2i32(l4 == gd)|base.B2i32(dz == gd) != 0 {
		goto dx
	}
dy:
	l6 = m.G1
	if l6 == 0 {
		goto dz
	}
	ge = cd
dA:
	l7 = m.G1
	if l7 == 0 {
		goto dB
	}
dC:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(dz == 1) != 0 {
		goto dD
	}
dE:
	ma = m.G1
	if ma == 0 {
		goto dF
	}
dG:
	mk = m.G1
	if mk == 1 {
		k = dy
		l = b8
		n = d
		o = G
		p = ad
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = cX
		B = E
		C = H
		x = 13
		goto a
	}
	goto bf
dp:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 20
	lM = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(cb)))
	pi = *(*int64)(unsafe.Add(a, uint32(cb)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	a0 = lN
	cY = pi
	f9 = lP
	ga = lO
	goto dq
o:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = gh
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = gg
	*(*int64)(unsafe.Add(a, uint32(ce)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = cc
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 20
	goto dG
dr:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	dz = lW
	goto ds
dt:
	lY = m.G0
	gb = lY - 32
	m.G0 = gb
	lZ = *(*int32)(unsafe.Add(a, _consts[74]))
	cc = lZ
	ap = gb
	gc = base.B2i32(a0&1 == 0)
	goto du
dv:
	if gc != 0 {
		ge = a0
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = cY
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a0 >> 1
	cd = ap + 16
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn3993(m, cc, 16883548, cd)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		gg = cd
		gh = 0
		goto o
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	*(*int64)(unsafe.Add(a, uint32(ap))) = cY
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn3993(m, cc, 16883519, ap)
	a = m.M
	b = m.StepsLeft
	gf = 1
	l9 = m.G1
	if l9 == gf {
		gg = ge
		gh = gf
		goto o
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	hP = int64(uint64(S+7) >> 3)
	gj = base.I32_wrap_i64(hP)
	X = gj
	cf = base.B2i32(uint32(gj) < 9)
	cg = c + 32
	av = hP
	goto bj
bk:
	if cf != 0 {
		cp = cf
		ab = cg
		goto g
	}
	if !(uint32(X) <= 1023) {
		ch = c + 60
		goto bl
	}
	gk = (X + 15) & -16
	gl = e - gk
	m.G0 = gl
	cp = gk
	ab = gl
	goto g
bm:
	aC = 0
	mp = m.G1
	if mp == 2 {
		goto dH
	}
	dA = ch
	a1 = X
	dB = aC
	gm = aC
	gn = aC
	ci = aC
	cj = aC
dI:
	mB = m.G1
	if mB == 2 {
		goto dJ
	}
	ck = aC
dK:
	mI = m.G1
	if mI == 0 {
		goto dL
	}
	cl = gm
	cm = gn
dM:
	mK = m.G1
	if mK == 0 {
		goto dN
	}
	cn = dA
dO:
	mM = m.G1
	gq = 0
	if base.B2i32(mM == gq)|base.B2i32(ck == gq) != 0 {
		goto dP
	}
dQ:
	mO = m.G1
	if mO == 0 {
		goto dR
	}
	a2 = cn
dS:
	mP = m.G1
	if mP == 0 {
		goto dT
	}
	co = cl
dU:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(ck == 1) != 0 {
		goto dV
	}
	aD = co
dW:
	mT = m.G1
	if mT == 0 {
		goto dX
	}
	dC = ci
	dD = cj
dY:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(ck == 2) != 0 {
		goto dZ
	}
	dE = a2
d0:
	mY = m.G1
	if mY == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m8 = m.G1
	if m8 == 1 {
		k = X
		l = ch
		n = d
		o = G
		p = cg
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = av
		B = E
		C = H
		x = 14
		goto a
	}
	gy = gx
	goto bn
dH:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 28
	mt = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(aq)))
	mv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	my = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	mA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dA = mu
	a1 = mA
	dB = mv
	gm = mw
	gn = mx
	ci = my
	cj = mz
	goto dI
f:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = dJ
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dF
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = dH
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = dI
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 28
	gx = 0
	goto p
dJ:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 4
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	ck = mH
	goto dK
dL:
	mJ = m.G0
	gp = mJ - 16
	m.G0 = gp
	cl = base.B2i32(0 <= a1)
	cm = gp
	goto dM
dN:
	if cl != 0 {
		a2 = dA
		goto dS
	}
	mL = *(*int32)(unsafe.Add(a, _consts[17]))
	cn = mL
	goto dO
dP:
	gr = 0
	m.StepsLeft = b - 1
	Fn3993(m, cn, 16966520, gr)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		dF = cn
		dG = cl
		dH = ci
		dI = cj
		dJ = gr
		goto f
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	gs = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = gs
	co = gs
	goto dU
dV:
	gt = 0
	m.StepsLeft = b - 1
	mR = Fn4459(m, co, gt, 32794, 1610612736, gt, 16)
	a = m.M
	b = m.StepsLeft
	gu = 1
	mS = m.G1
	if mS == gu {
		dF = a2
		dG = co
		dH = ci
		dI = cj
		dJ = gu
		goto f
	}
	aD = mR
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	gv = aD + 12
	mU = 0
	*(*uint8)(unsafe.Add(a, uint32(gv))) = uint8(mU)
	gw = aD + 4
	*(*int64)(unsafe.Add(a, uint32(gw))) = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = aD
	dC = gv
	dD = gw
	goto dY
dZ:
	m.StepsLeft = b - 1
	mW = Fn4592(m, a1)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		dF = a2
		dG = aD
		dH = dC
		dI = dD
		dJ = 2
		goto f
	}
	dE = mW
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = a1
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(dB)
	m.G0 = cm + 16
	gx = dE
	goto p
bo:
	a3 = 0
	na = m.G1
	if na == 2 {
		goto d2
	}
	a4 = D
	dK = ab
	dL = X
	dM = 1
	dN = a3
	dO = 66
	gz = a3
	dP = a3
	dQ = a3
d3:
	no = m.G1
	if no == 2 {
		goto d4
	}
	dR = a3
d5:
	nv = m.G1
	if nv == 0 {
		goto d6
	}
	ak = gz
d7:
	nx = m.G1
	gA = 0
	if base.B2i32(nx == gA)|base.B2i32(dR == gA) != 0 {
		goto d8
	}
	dT = a4
d9:
	nA = m.G1
	if nA == 0 {
		goto ea
	}
	cq = dT
	d0 = dP
	d1 = dQ
eb:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(dR == 1) != 0 {
		goto ec
	}
	gF = cq
ed:
	nG = m.G1
	if nG == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nQ = m.G1
	if nQ == 1 {
		k = X
		l = cp
		n = d
		o = G
		p = ab
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = av
		B = E
		C = H
		x = 15
		goto a
	}
	cr = gK
	goto bp
d2:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 36
	ne = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(af)))
	ng = *(*int32)(unsafe.Add(a, uint32(af)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(af)+16))
	nj = *(*int32)(unsafe.Add(a, uint32(af)+20))
	nk = *(*int32)(unsafe.Add(a, uint32(af)+24))
	nl = *(*int32)(unsafe.Add(a, uint32(af)+28))
	nm = *(*int32)(unsafe.Add(a, uint32(af)+32))
	nn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a4 = nf
	dK = nn
	dL = ng
	dM = nh
	dN = ni
	dO = nj
	gz = nk
	dP = nl
	dQ = nm
	goto d3
r:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = gJ
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = gG
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = dO
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = gH
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = gI
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 36
	gK = 0
	goto q
d4:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 4
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	dR = nu
	goto d5
d6:
	nw = m.G0
	dS = nw - 16
	m.G0 = dS
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = a4
	ak = dS
	goto d7
d8:
	m.StepsLeft = b - 1
	ny = Fn6098(m, a4)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		gG = a4
		gH = dP
		gI = dQ
		gJ = 0
		goto r
	}
	dT = ny
	goto d9
ea:
	gB = ak + 12
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(gB))) = dT
	gC = 1
	as = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if as&gC != 0 {
		goto ef
	}
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	if dV&8192 != 0 {
		goto eg
	}
	dW = -1
eh:
	if dV&16384 == 0 {
		goto ei
	}
	dX = int32(uint32(dV)>>15) & 511
	dY = dW
	dZ = as + 12
s:
	cq = dZ
	d0 = dX
	d1 = dY
	goto eb
ef:
	gD = 1
	dU = as >> 31
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = as>>(uint(gD)%32) ^ dU - dU
	dX = gC
	dY = dU | gD
	dZ = ak + 8
	goto s
eg:
	dW = 1
	goto eh
ei:
	nB = *(*int32)(unsafe.Add(a, uint32(as+12)))
	nC = *(*int32)(unsafe.Add(a, uint32(as+16)))
	dX = nB
	dY = dW
	dZ = nC
	goto s
ec:
	m.StepsLeft = b - 1
	nE = Fn3272(m, d1, cq, d0, dK, dL, dM, dN, dO)
	a = m.M
	b = m.StepsLeft
	gE = 1
	nF = m.G1
	if nF == gE {
		gG = cq
		gH = d0
		gI = d1
		gJ = gE
		goto r
	}
	gF = nE
	goto ed
ee:
	m.G0 = ak + 16
	gK = gF
	goto q
bq:
	if 1 < uint32(cr) {
		et = X
		eu = cr
		ev = d
		ew = G
		ex = ab
		ey = c
		ez = h
		cK = D
		eA = P
		eB = I
		eC = g
		eD = i
		eE = e
		c5 = S
		eY = W
		eZ = av
		e0 = E
		e1 = H
		goto i
	}
	cs = base.I32_wrap_i64(S) & 7
	if cs != 0 {
		goto ej
	}
	gL = X
ek:
	d3 = gL
	ct = cs
	goto br
ej:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(X+ab-1))))
	d2 = int32(uint32(nS) >> (uint(cs) % 32))
	if d2 != 0 {
		et = d2
		eu = cs
		ev = d
		ew = G
		ex = ab
		ey = c
		ez = h
		cK = D
		eA = P
		eB = I
		eC = g
		eD = i
		eE = e
		c5 = S
		eY = W
		eZ = av
		e0 = E
		e1 = H
		goto i
	}
	gL = d2
	goto ek
bs:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		k = d3
		l = ct
		n = d
		o = G
		p = ab
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = av
		B = E
		C = H
		x = 16
		goto a
	}
	goto bt
bu:
	gM = d + 16
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if nW&32 != 0 {
		goto el
	}
	d4 = gM
em:
	bq = S + W
	if uint64(W) < uint64(bq) {
		goto en
	}
	gV = ct
	gW = G
	gX = D
	gY = P
	gZ = g
	g0 = e
	hR = S
	hS = E
	hT = H
eo:
	cw = c + 60
	n1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if n1 == 0 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = g2
	if g1 == g2 {
		goto t
	}
	g3 = g1 + 4
	n2 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int64)(unsafe.Add(a, uint32(g3))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, n2)
	a = m.M
	b = m.StepsLeft
t:
	g4 = cw
	g5 = gV
	g6 = gW
	g7 = gX
	g8 = gY
	g9 = d4
	ha = gZ
	hb = g0
	hU = hR
	hV = bq
	hW = hS
	hX = hT
	goto bv
el:
	nX = *(*int32)(unsafe.Add(a, uint32(gM)))
	d4 = nX
	goto em
en:
	hQ = bq - 1
	br = W
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int64(uint64(br) >> 3)
	if int64(uint64(hQ)>>3) != base.I64_extend32_s(eO) {
		goto eq
	}
	d5 = base.I32_wrap_i64(hQ) & 7
er:
	gN = base.I32_wrap_i64(br) & 7
	d6 = d5 - gN + 1
	bs = base.I64_extend_i32_u(d6) + br
	if i != 0 {
		goto es
	}
	eP = bq - bs
et:
	d7 = ab + base.I32_wrap_i64(int64(uint64(eP)>>3))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	gO = 7
	cu = base.I32_wrap_i64(eP) & gO
	gP = int32(uint32(nY) >> (uint(cu) % 32))
	if i != 0 {
		goto eu
	}
	cv = d5 ^ gO
ev:
	gQ = -1
	d8 = int32(int64(gQ<<(uint(d6)%32)) ^ int64(gQ))
	gR = base.I32_wrap_i64(eO)
	if 9 <= uint32(d6+cu) {
		goto ew
	}
	gS = gP
ex:
	gT = d4 + gR
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = int32(int64(gS&d8<<(uint(cv)%32)) | int64(n0&int32(int64(d8<<(uint(cv)%32))^int64(int32(-1)))))
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(gU)
	if uint64(bs) < uint64(bq) {
		br = bs
		goto ep
	}
	gV = gU
	gW = cv
	gX = d8
	gY = cu
	gZ = d7
	g0 = gR
	hR = bs
	hS = bs
	hT = eO
	goto eo
eq:
	d5 = 7
	goto er
es:
	eP = br - W
	goto et
eu:
	cv = gN
	goto ev
ew:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(d7+1))))
	gS = int32(int64(gP) | int64(nZ<<(uint(8-cu)%32)))
	goto ex
bx:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
by:
	m.StepsLeft = b - 1
	Fn8601(m, aE, 2, 3)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		k = aE
		l = a5
		n = d
		o = a6
		p = a7
		q = c
		r = a8
		s = a9
		t = ba
		u = bb
		v = bc
		w = bd
		y = bt
		z = bu
		A = bv
		B = bw
		C = bx
		x = 17
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	n8 = *(*int32)(unsafe.Add(a, _consts[17]))
	cx = n8
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3993(m, cx, 16884580, 0)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		k = cx
		l = d9
		n = d
		o = ea
		p = eb
		q = c
		r = ec
		s = ed
		t = ee
		u = ef
		v = eg
		w = eh
		y = eQ
		z = eR
		A = eS
		B = eT
		C = eU
		x = 18
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		k = be
		l = bf
		n = d
		o = bg
		p = bh
		q = c
		r = bi
		s = bj
		t = bk
		u = bl
		v = bm
		w = bn
		y = by
		z = bz
		A = bA
		B = bB
		C = bC
		x = 19
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int64)(unsafe.Add(a, uint32(c))) = bD
	og = *(*int32)(unsafe.Add(a, _consts[73]))
	cH = og
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3993(m, cH, 16859974, c)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		k = cH
		l = cy
		n = d
		o = cz
		p = cA
		q = c
		r = cB
		s = cC
		t = cD
		u = cE
		v = cF
		w = cG
		y = cZ
		z = c0
		A = bD
		B = c1
		C = c2
		x = 20
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = c3
	ol = *(*int32)(unsafe.Add(a, _consts[73]))
	cI = ol
	cJ = aF + 16
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3993(m, cI, 16860004, cJ)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		k = cI
		l = cJ
		n = ej
		o = ek
		p = el
		q = aF
		r = en
		s = eo
		t = ep
		u = eq
		v = er
		w = es
		y = c3
		z = eV
		A = c4
		B = eW
		C = eX
		x = 21
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	cL = 0
	oq = m.G1
	if oq == 2 {
		goto ey
	}
	bo = cK
	c6 = c5
	ho = cL
	hp = cL
ez:
	oy = m.G1
	if oy == 2 {
		goto eA
	}
	eF = cL
eB:
	oF = m.G1
	if oF == 0 {
		goto eC
	}
	cN = ho
	at = hp
	hr = cL
eD:
	oI = m.G1
	if oI == 0 {
		goto eE
	}
	cO = bo
eF:
	oJ = m.G1
	hs = 0
	if base.B2i32(oJ == hs)|base.B2i32(eF == hs) != 0 {
		goto eG
	}
eH:
	oL = m.G1
	if oL == 0 {
		goto eI
	}
	ht = cO
eJ:
	oM = m.G1
	if oM == 0 {
		goto eK
	}
eL:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(eF == 1) != 0 {
		goto eM
	}
eN:
	oP = m.G1
	if oP == 0 {
		goto eO
	}
eP:
	oZ = m.G1
	if oZ == 1 {
		k = et
		l = eu
		n = ev
		o = ew
		p = ex
		q = ey
		r = cK
		s = eA
		t = eB
		u = eC
		v = eD
		w = eE
		y = c5
		z = eY
		A = eZ
		B = e0
		C = e1
		x = 22
		goto a
	}
	goto bW
ey:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 20
	ou = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(cM)))
	pj = *(*int64)(unsafe.Add(a, uint32(cM)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	bo = ov
	c6 = pj
	ho = ox
	hp = ow
	goto ez
u:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = hw
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = hv
	*(*int64)(unsafe.Add(a, uint32(cP)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = cN
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 20
	goto eP
eA:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 4
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	eF = oE
	goto eB
eC:
	oG = m.G0
	hq = oG - 32
	m.G0 = hq
	oH = *(*int32)(unsafe.Add(a, _consts[74]))
	cN = oH
	at = hq
	hr = base.B2i32(bo&1 == 0)
	goto eD
eE:
	if hr != 0 {
		ht = bo
		goto eJ
	}
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = c6
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bo >> 1
	cO = at + 16
	goto eF
eG:
	m.StepsLeft = b - 1
	Fn3993(m, cN, 16883548, cO)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		hv = cO
		hw = 0
		goto u
	}
	goto eH
eI:
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	*(*int64)(unsafe.Add(a, uint32(at))) = c6
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn3993(m, cN, 16883519, at)
	a = m.M
	b = m.StepsLeft
	hu = 1
	oO = m.G1
	if oO == hu {
		hv = ht
		hw = hu
		goto u
	}
	goto eN
eO:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fR, fS, fT, fU, fV, d, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, aN, aO, aP, aQ, aR, bM, aS, aT, dA, aU, aV, f7, f8, f9 int32
	var ga, gb, gc, gd, h, ge, gf, at, aW, c, gg, dB, gh, gi, aX, gj int32
	var aY, au, P, Q, gk, dC, gl, gm, aZ, gn, dD, dE, bN, gp, dF, gq int32
	var gr, gs, gt, gu, bO, gv, dG, gw, gx, gy, gz, gA, gB, gC, dH, gD int32
	var dI, gE, a0, gF, dJ, dK, gG, gH, A, gI, dL, dM, dN, gJ, dO, gK int32
	var gL, gM, gN, gO, gP, gQ, bP, gR, gS, gT, bQ, gU, bR, gV, dP, gW int32
	var dQ, R, gX, a1, gY, a2, gZ, g0, dR, g1, dS, dT, bS, a3, av, aw int32
	var g2, a4, g3, dU, dV, bT, g4, dW, g5, g6, g7, g8, g9, bU, ha, dX int32
	var hb, hc, hd, he, hf, hg, hh, dY, hi, dZ, hj, a5, hk, d0, d1, hl int32
	var hm, B, hn, d2, d3, d4, ho, d5, hp, hq, hr, hs, ht, hu, hv, bV int32
	var hw, hx, hy, bW, hz, bX, hA, d6, hB, d7, ac, hC, a6, hD, bY, d8 int32
	var a7, a8, d9, ea, eb, ec, ed, bZ, b0, b1, hE, b2, hF, hG, hH, hI int32
	var hJ, a9, hK, hL, hM, hN, j, S, ee, ef, hO, hP, hQ, hR, hS, hT int32
	var hU, ax, hV, hW, b3, ba, bb, hX, eg, eh, ei, b4, hY, ej, hZ, h0 int32
	var b5, h1, u, bc, h2, ay, h3, h4, bd, h5, b6, h6, h7, b7, h8, ad int32
	var h9, ia, ib, b8, ic, id, ie, ek, b9, ig, be, bf, bg, bh, ih, ii int32
	var ij, ik, il, im, bi, in, io, ip, el, iq, em, en, ae, af, k, ir int32
	var ag, is, it, iu, iv, f, eo, ep, g, ca, iw, cb, ix, iy, iz, iA int32
	var iB, cc, iC, iD, iE, bj, ao, eq, iF, iG, iH, iI, iJ, iK, iL, er int32
	var iM, iN, es, ap, iO, et, iP, iQ, T, iR, eu, ev, iS, iT, cd, ew int32
	var bk, ce, az, cf, ex, ey, iU, cg, iV, ez, ch, iW, iX, iY, iZ, i0 int32
	var i1, ci, i2, i3, i4, eA, i5, bl, i6, bm, i7, aA, i8, i9, ja, jb int32
	var jc, C, jd, je, jf, jg, jh, ji, jj, jk, jl, aB, cj, ck, cl, cm int32
	var cn, eB, co, cp, jm, jn, jo, jp, jq, jr, js, cq, jt, ju, cr, U int32
	var jv, eC, jw, jx, cs, jy, eD, eE, ah, eF, ct, cu, cv, jz, jA, cw int32
	var cx, cy, bn, cz, cA, jB, jC, eG, jD, eH, jE, eI, eJ, eK, eL, jF int32
	var jG, jH, jI, jJ, jK, D, jL, jM, jN, eM, jO, v, jP, w, E, jQ int32
	var aC, V, jR, bo, jS, eN, eO, cB, jT, eP, jU, jV, jW, jX, jY, cC int32
	var jZ, eQ, j0, j1, j2, j3, j4, j5, j6, eR, j7, eS, j8, bp, j9, eT int32
	var eU, ka, kb, F, kc, eV, eW, eX, kd, eY, ke, kf, kg, kh, ki, kj int32
	var kk, cD, kl, km, kn, cE, ko, cF, kp, eZ, kq, e0, bq, kr, e1, cG int32
	var cH, cI, ks, br, kt, ku, kv, kw, kx, ky, G, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, W, cJ, aD, cK, bs, cL, cM, cN, cO, kI, kJ, kK int32
	var kL, kM, kN, kO, bt, kP, e2, bu, kQ, kR, kS, kT, kU, bv, kV, kW int32
	var kX, kY, bw, cP, cQ, e3, kZ, k0, k1, k2, k3, k4, k5, e4, k6, k7 int32
	var k8, cR, cS, k9, e5, la, lb, e6, lc, ld, le, lf, lg, lh, li, bx int32
	var lj, lk, ll, e7, lm, H, ln, lo, cT, e8, e9, by, lp, lq, fa, lr int32
	var bz, ls, lt, cU, lu, fb, lv, lw, lx, ly, lz, fc, lA, lB, ai, aq int32
	var lC, lD, lE, lF, lG, lH, lI, fd, lJ, fe, lK, lL, ff, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, fg, lU, lV, lW, fh, lX, fi, lY, cV, cW, cX int32
	var cY, cZ, lZ, l7, l8, l9, ma, mb, I, mc, md, me, fj, mf, c0, mg int32
	var aE, c1, c2, c3, mh, c4, mi, mj, mk, ml, mm, J, mn, mo, mp, mq int32
	var mr, ms, mt, mu, mv, c5, X, c6, aF, bA, c7, c8, c9, da, mw, mx int32
	var my, mz, mA, mB, mC, bB, mD, fk, bC, mE, mF, mG, mH, mI, bD, mJ int32
	var mK, mL, mM, bE, db, dc, fl, mN, mO, mP, mQ, mR, mS, mT, fm, mU int32
	var mV, mW, dd, de, mX, fn, mY, mZ, fo, m0, m1, m2, m3, m4, m5, m6 int32
	var bF, m7, m8, m9, fp, na, K, nb, nc, df, fq, fr, bG, nd, ne, fs int32
	var nf, bH, ng, nh, dg, ni, ft, nj, nk, nl, nm, nn, fu, no, np, aj int32
	var ar, nq, nr, ns, nt, nu, nv, nw, fv, nx, fw, ny, nz, fx, nA, nB int32
	var nC, nD, nE, nF, nG, nH, fy, nI, nJ, nK, fz, nL, fA, nM, dh, di int32
	var dj, dk, dl, nN, nO, nP, nQ, nR, nS, L, nT, nU, nV, fB, nW, fC int32
	var fD, nX, l, n, o, p, q, nY, nZ, n0, n1, n2, n3, e, n4, n5 int32
	var n6 int32
	var dm, n7, n8, n9, fE, aG, aH, dn, i, fF, oa, fG, ak, bI, bJ, aI int64
	var ob, oc, al, fH, fI, Y, do, as, od, fJ, aJ, x, y, bK, aK, oe int64
	var of, am, fK, fL, Z, dp, z, aL, dq, fM, dr, fN, N, fO, aa, bL int64
	var aM, og, oh, an, fP, fQ, ab, ds, dt, du, dv, dw, dx, dy, dz, r int64
	var s, t int64
	O = 0
	dm = 0
	fR = m.G1
	if fR == 2 {
		goto I
	}
	aN = l0
	aO = l1
	aP = l2
	aQ = l3
	aR = l4
	bM = l5
	aS = l6
	aT = O
	dA = O
	aU = O
	aV = O
	fE = dm
	aG = dm
	aH = dm
J:
	f7 = m.G1
	if f7 == 2 {
		goto K
	}
	h = O
L:
	ge = m.G1
	if ge == 0 {
		goto M
	}
	aW = bM
	c = dA
	i = fE
N:
	gg = m.G1
	dB = 0
	if base.B2i32(gg == dB)|base.B2i32(h == dB) != 0 {
		goto O
	}
	aX = aW
P:
	gj = m.G1
	if gj == 0 {
		goto Q
	}
	aY = aX
	au = aT
	P = aU
	Q = aV
R:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
T:
	gm = m.G1
	if gm == 0 {
		goto U
	}
	aZ = aY
	ak = aG
	bI = aH
V:
	gn = m.G1
	if gn == 0 {
		goto W
	}
	bN = aZ
	aI = bI
X:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
	bR = bN
Z:
	gV = m.G1
	if gV == 0 {
		R = bR
		as = aI
		goto o
	}
	dP = bR
	do = aI
aa:
	gW = m.G1
	if gW != 0 {
		goto ab
	}
	dQ = base.I32_wrap_i64(do)
ac:
	R = dQ
	as = do
o:
	gX = m.G1
	if gX != 0 {
		goto ad
	}
	a1 = base.B2i32(ak&1 == 0)
ae:
	gY = m.G1
	if gY == 0 {
		goto af
	}
	a2 = a1
ag:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
	fJ = ak
ai:
	dR = a2
	aJ = fJ
aj:
	g1 = m.G1
	if g1 == 0 {
		goto ak
	}
	bS = R
	a3 = dR
	av = P
	aw = Q
	x = aJ
	y = as
p:
	g2 = m.G1
	if g2 != 0 {
		goto al
	}
	a4 = base.B2i32(i&1 == 0)
am:
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	bT = a4
	aK = i
ao:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
	bX = bT
aq:
	hA = m.G1
	if hA == 0 {
		ac = bX
		z = aK
		goto q
	}
	d6 = bX
	dp = aK
ar:
	hB = m.G1
	if hB != 0 {
		goto as
	}
	d7 = base.I32_wrap_i64(dp)
at:
	ac = d7
	z = dp
q:
	hC = m.G1
	if hC != 0 {
		goto au
	}
	a6 = base.B2i32(ac&1 == 0)
av:
	hD = m.G1
	if hD == 0 {
		goto aw
	}
	bZ = a6
	b0 = av
	b1 = aw
ax:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
	em = ac
az:
	en = bZ
	ae = b0
	af = b1
	k = em
aA:
	ir = m.G1
	if ir != 0 {
		goto aB
	}
	ag = base.B2i32(k == 0)
aC:
	is = m.G1
	if is == 0 {
		goto aD
	}
	g = k
	ca = ag
aE:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(h == 6) != 0 {
		goto aF
	}
	bl = ca
aG:
	i6 = m.G1
	if i6 == 0 {
		goto aH
	}
	bm = bl
	aL = z
aI:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(h == 7) != 0 {
		goto aJ
	}
	v = bm
aK:
	jP = m.G1
	if jP == 0 {
		goto aL
	}
	w = g
	E = v
	N = aL
b:
	jQ = m.G1
	if jQ != 0 {
		goto aM
	}
	fO = base.I64_extend_i32_u(w)
aN:
	aC = w
	V = E
	aa = fO
e:
	jR = m.G1
	if jR != 0 {
		goto aO
	}
	bo = base.B2i32(aa&1 == 0)
aP:
	jS = m.G1
	if jS == 0 {
		goto aQ
	}
	cB = bo
	aM = aa
aR:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(h == 8) != 0 {
		goto aS
	}
	cF = cB
aT:
	kp = m.G1
	if kp == 0 {
		bq = cF
		dt = aM
		goto aU
	}
	eZ = cF
	ds = aM
aV:
	kq = m.G1
	if kq != 0 {
		goto aW
	}
	e0 = base.I32_wrap_i64(ds)
aX:
	bq = e0
	dt = ds
aU:
	kr = m.G1
	if base.B2i32(kr == 0)&base.B2i32(bq != 2) != 0 {
		aE = bq
		c1 = V
		c2 = ae
		c3 = af
		dx = dt
		dy = x
		dz = y
		goto r
	}
	e1 = bq
	cG = V
	cH = ae
	cI = af
	du = dt
	dv = x
	dw = y
aY:
	ks = m.G1
	if ks != 0 {
		goto aZ
	}
	br = c + 32
a0:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(h == 9) != 0 {
		goto a1
	}
	c0 = br
a2:
	mg = m.G1
	if mg == 0 {
		fD = c0
		goto a3
	}
	aE = c0
	c1 = cG
	c2 = cH
	c3 = cI
	dx = du
	dy = dv
	dz = dw
r:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(h == 10) != 0 {
		goto a4
	}
	fC = aE
a5:
	fD = fC
a3:
	nX = m.G1
	if nX == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 68
	fV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	n7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n8 = *(*int64)(unsafe.Add(a, uint32(d)+44))
	n9 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = fW
	aO = f6
	aP = fX
	aQ = fY
	aR = fZ
	bM = f0
	aS = f1
	aT = f2
	dA = f3
	aU = f4
	aV = f5
	fE = n7
	aG = n8
	aH = n9
	goto J
a:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = q
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = p
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 68
	m.StepsLeft = b
	return 0
K:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	h = gd
	goto L
M:
	gf = m.G0
	at = gf - 80
	m.G0 = at
	dn = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(at)+48)) = dn
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = dn
	aW = at + 24
	c = at
	i = dn
	goto N
O:
	m.StepsLeft = b - 1
	gh = Fn8229(m, aW)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		l = aW
		n = aT
		o = aU
		p = aV
		r = i
		s = aG
		t = aH
		q = 0
		goto a
	}
	aX = gh
	goto P
Q:
	if aX != 0 {
		bS = aX
		a3 = aT
		av = aU
		aw = aV
		x = aG
		y = aH
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	fF = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fF
	aY = c + 16
	au = c + 8
	P = c + 32
	Q = c + 72
	goto R
S:
	m.StepsLeft = b - 1
	Fn8223(m, aY, au, P, Q)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gl = m.G1
	if gl == dC {
		l = aY
		n = au
		o = P
		p = Q
		r = i
		s = aG
		t = aH
		q = dC
		goto a
	}
	goto T
U:
	oa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	fG = *(*int64)(unsafe.Add(a, uint32(c)+72))
	aZ = base.B2i32(fG&1 == 0)
	ak = oa
	bI = fG
	goto V
W:
	if aZ != 0 {
		dP = aZ
		do = bI
		goto aa
	}
	bJ = bI >> 1
	dD = base.B2i32(2147483647 < uint64(bJ+1073741824))
	if dD != 0 {
		bN = dD
		aI = bJ
		goto X
	}
	dE = 1
	R = base.I32_wrap_i64(bJ)<<(uint(dE)%32) | dE
	as = bJ
	goto o
Y:
	dF = 0
	gq = m.G1
	if gq == 2 {
		goto a7
	}
	al = aI
	dG = dF
	fH = 0
a8:
	gw = m.G1
	if gw == 2 {
		goto a9
	}
	dH = dF
ba:
	gD = m.G1
	if gD == 0 {
		goto bb
	}
	a0 = dG
	Y = fH
bc:
	gF = m.G1
	dJ = 0
	if base.B2i32(gF == dJ)|base.B2i32(dH == dJ) != 0 {
		goto bd
	}
	A = a0
be:
	gI = m.G1
	if gI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gU = m.G1
	if gU == 1 {
		l = bN
		n = au
		o = P
		p = Q
		r = i
		s = ak
		t = aI
		q = 2
		goto a
	}
	bR = bQ
	goto Z
a7:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 20
	gu = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gu)))
	ob = *(*int64)(unsafe.Add(a, uint32(bO)))
	oc = *(*int64)(unsafe.Add(a, uint32(bO)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	al = ob
	dG = gv
	fH = oc
	goto a8
bg:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int64)(unsafe.Add(a, uint32(bP))) = al
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(bP)+12)) = Y
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 20
	bQ = 0
	goto g
a9:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	dH = gC
	goto ba
bb:
	if !(uint64(al+1073741824) <= 2147483647) {
		fI = al >> 63
		gE = *(*int32)(unsafe.Add(a, _consts[16]))
		a0 = gE
		Y = fI ^ al - fI
		goto bc
	}
	dI = 1
	bQ = base.I32_wrap_i64(al)<<(uint(dI)%32) | dI
	goto g
bd:
	dK = 1
	m.StepsLeft = b - 1
	gG = Fn3252(m, a0, 2, dK)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == dK {
		goto bg
	}
	A = gG
	goto be
bf:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if dL&16384 != 0 {
		goto bh
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int64)(unsafe.Add(a, uint32(gJ))) = Y
	if 4294967296 <= uint64(Y) {
		goto bi
	}
	dO = base.B2i32(base.I32_wrap_i64(Y) != 0)
bj:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = dO
bk:
	if al < 0 {
		goto bl
	}
bm:
	bQ = A
	goto g
bh:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = Y
	if base.I32_wrap_i64(Y) != 0 {
		goto bn
	}
	dM = 0
bo:
	if 4294967296 <= uint64(Y) {
		goto bp
	}
	dN = dM
bq:
	*(*int32)(unsafe.Add(a, uint32(A))) = dL&-16744449 | dN
	goto bk
bn:
	dM = 32768
	goto bo
bp:
	dN = 65536
	goto bq
bi:
	dO = 2
	goto bj
bl:
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = gK & -8193
	goto bm
ab:
	dQ = dP
	goto ac
ad:
	a1 = au
	goto ae
af:
	if a1 == 0 {
		dR = a1
		aJ = ak >> 1
		goto aj
	}
	a2 = base.I32_wrap_i64(ak)
	goto ag
ah:
	m.StepsLeft = b - 1
	od = Fn5928(m, a2)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		l = R
		n = a2
		o = P
		p = Q
		r = i
		s = ak
		t = as
		q = 3
		goto a
	}
	fJ = od
	goto ai
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
	dS = base.B2i32(R&1 == 0)
	if R&1 == 0 {
		bS = R
		a3 = dS
		av = P
		aw = Q
		x = aJ
		y = as
		goto p
	}
	dT = R >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dT
	e1 = dT
	cG = dS
	cH = P
	cI = Q
	du = i
	dv = aJ
	dw = as
	goto aY
al:
	a4 = bS
	goto am
an:
	if a4 != 0 {
		d6 = a4
		dp = i
		goto ar
	}
	bK = i >> 1
	dU = base.B2i32(2147483647 < uint64(bK+1073741824))
	if dU != 0 {
		bT = dU
		aK = bK
		goto ao
	}
	dV = 1
	ac = base.I32_wrap_i64(bK)<<(uint(dV)%32) | dV
	z = bK
	goto q
ap:
	dW = 0
	g5 = m.G1
	if g5 == 2 {
		goto br
	}
	am = aK
	dX = dW
	fK = 0
bs:
	hb = m.G1
	if hb == 2 {
		goto bt
	}
	dY = dW
bu:
	hi = m.G1
	if hi == 0 {
		goto bv
	}
	a5 = dX
	Z = fK
bw:
	hk = m.G1
	d0 = 0
	if base.B2i32(hk == d0)|base.B2i32(dY == d0) != 0 {
		goto bx
	}
	B = a5
by:
	hn = m.G1
	if hn == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hz = m.G1
	if hz == 1 {
		l = bT
		n = a3
		o = av
		p = aw
		r = aK
		s = x
		t = y
		q = 4
		goto a
	}
	bX = bW
	goto aq
br:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 20
	g9 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(g9)))
	oe = *(*int64)(unsafe.Add(a, uint32(bU)))
	of = *(*int64)(unsafe.Add(a, uint32(bU)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	am = oe
	dX = ha
	fK = of
	goto bs
bA:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = am
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(bV)+12)) = Z
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 20
	bW = 0
	goto h
bt:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dY = hh
	goto bu
bv:
	if !(uint64(am+1073741824) <= 2147483647) {
		fL = am >> 63
		hj = *(*int32)(unsafe.Add(a, _consts[16]))
		a5 = hj
		Z = fL ^ am - fL
		goto bw
	}
	dZ = 1
	bW = base.I32_wrap_i64(am)<<(uint(dZ)%32) | dZ
	goto h
bx:
	d1 = 1
	m.StepsLeft = b - 1
	hl = Fn3252(m, a5, 2, d1)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == d1 {
		goto bA
	}
	B = hl
	goto by
bz:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d2&16384 != 0 {
		goto bB
	}
	ho = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int64)(unsafe.Add(a, uint32(ho))) = Z
	if 4294967296 <= uint64(Z) {
		goto bC
	}
	d5 = base.B2i32(base.I32_wrap_i64(Z) != 0)
bD:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = d5
bE:
	if am < 0 {
		goto bF
	}
bG:
	bW = B
	goto h
bB:
	*(*int64)(unsafe.Add(a, uint32(B+12))) = Z
	if base.I32_wrap_i64(Z) != 0 {
		goto bH
	}
	d3 = 0
bI:
	if 4294967296 <= uint64(Z) {
		goto bJ
	}
	d4 = d3
bK:
	*(*int32)(unsafe.Add(a, uint32(B))) = d2&-16744449 | d4
	goto bE
bH:
	d3 = 32768
	goto bI
bJ:
	d4 = 65536
	goto bK
bC:
	d5 = 2
	goto bD
bF:
	hp = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = hp & -8193
	goto bG
as:
	d7 = d6
	goto at
au:
	a6 = a3
	goto av
aw:
	if a6 != 0 {
		eb = a6
		ec = av
		ed = aw
		goto s
	}
	bY = ac >> 1
	d8 = 1000000000
	a7 = base.I32_div_s(bY, d8)
	a8 = a7 * d8
	d9 = base.B2i32(bY != a8)
	if bY != a8 {
		eb = d9
		ec = a7
		ed = a8
		goto s
	}
	ea = 1
	en = d9
	ae = a7
	af = a8
	k = a7<<(uint(ea)%32) | ea
	goto aA
s:
	bZ = eb
	b0 = ec
	b1 = ed
	goto ax
ay:
	b2 = 0
	hF = m.G1
	if hF == 2 {
		goto bL
	}
	j = ac
	S = 2000000001
	ee = b2
	ef = b2
bM:
	hO = m.G1
	if hO == 2 {
		goto bN
	}
	ax = b2
bO:
	hV = m.G1
	if hV == 0 {
		goto bP
	}
	ba = ee
	bb = ef
bQ:
	hX = m.G1
	if hX == 0 {
		goto bR
	}
	b4 = ba
bS:
	hY = m.G1
	ej = 0
	if base.B2i32(hY == ej)|base.B2i32(ax == ej) != 0 {
		goto bT
	}
	b5 = S
bU:
	h1 = m.G1
	if h1 == 0 {
		b9 = b5
		goto t
	}
	u = b5
	bc = b4
i:
	h2 = m.G1
	if h2 != 0 {
		goto bV
	}
	ay = base.B2i32(u == 0)
bW:
	h3 = m.G1
	if h3 == 0 {
		goto bX
	}
	bd = u
bY:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(ax == 1) != 0 {
		goto bZ
	}
	b7 = bd
b0:
	h8 = m.G1
	if h8 == 0 {
		b9 = b7
		goto t
	}
	ad = b7
j:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(ax == 2) != 0 {
		goto b1
	}
	b8 = j
b2:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ax == 3) != 0 {
		goto b3
	}
	ek = ad
b4:
	b9 = ek
t:
	ig = m.G1
	if ig == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iq = m.G1
	if iq == 1 {
		l = ac
		n = bZ
		o = b0
		p = b1
		r = z
		s = x
		t = y
		q = 5
		goto a
	}
	em = el
	goto az
bL:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 16
	hJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(a9)))
	hL = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	j = hK
	S = hN
	ee = hL
	ef = hM
	goto bM
f:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = bh
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bb
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 16
	el = 0
	goto u
bN:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	ax = hU
	goto bO
bP:
	hW = m.G0
	b3 = hW - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = S
	ba = base.B2i32(j == 0)
	bb = b3
	goto bQ
bR:
	if ba != 0 {
		u = S
		bc = ba
		goto i
	}
	eg = j & 3
	if eg != 0 {
		u = S
		bc = eg
		goto i
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	ei = base.B2i32(eh&31 != 14)
	if eh&31 != 14 {
		u = S
		bc = ei
		goto i
	}
	b4 = ei
	goto bS
bT:
	m.StepsLeft = b - 1
	hZ = Fn3505(m, j, S)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		be = j
		bf = S
		bg = b4
		bh = 0
		goto f
	}
	b5 = hZ
	goto bU
bV:
	ay = bc
	goto bW
bX:
	if ay != 0 {
		ad = u
		goto j
	}
	if u&3 != 0 {
		ad = u
		goto j
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if h4&31 != 4 {
		ad = u
		goto j
	}
	bd = bb + 12
	goto bY
bZ:
	b6 = 1
	m.StepsLeft = b - 1
	h6 = Fn8712(m, j, 3729, b6, bd)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == b6 {
		be = j
		bf = bd
		bg = ay
		bh = b6
		goto f
	}
	b7 = h6
	goto b0
b1:
	m.StepsLeft = b - 1
	ia = Fn6092(m, j, 15, 16851886, 16832083)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		be = j
		bf = ad
		bg = ay
		bh = 2
		goto f
	}
	b8 = ia
	goto b2
b3:
	m.StepsLeft = b - 1
	id = Fn6879(m, b8, ad)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		be = b8
		bf = ad
		bg = ay
		bh = 3
		goto f
	}
	ek = id
	goto b4
b5:
	m.G0 = bb + 16
	el = b9
	goto u
aB:
	ag = en
	goto aC
aD:
	if ag != 0 {
		f = k
		goto k
	}
	if k&3 != 0 {
		f = k
		goto k
	}
	it = *(*int32)(unsafe.Add(a, uint32(k)))
	if it&31 != 15 {
		f = k
		goto k
	}
	iu = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if iu != 3 {
		w = k
		E = ag
		N = z
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	f = iv
k:
	if f&1 != 0 {
		goto b6
	}
	if f == 0 {
		w = f
		E = ag
		N = z
		goto b
	}
	if f&2 != 0 {
		w = f
		E = ag
		N = z
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	ep = base.B2i32(eo&31 != 10)
	if eo&31 != 10 {
		w = f
		E = ep
		N = z
		goto b
	}
	g = f
	ca = ep
	goto aE
b6:
	aC = f
	V = ag
	aa = base.I64_extend_i32_s(f)
	goto e
aF:
	cb = 0
	ix = m.G1
	if ix == 2 {
		goto b7
	}
	bj = g
	ao = cb
	eq = cb
b8:
	iF = m.G1
	if iF == 2 {
		goto b9
	}
	er = cb
ca:
	iM = m.G1
	if iM == 0 {
		goto cb
	}
	ap = eq
cc:
	iO = m.G1
	et = 0
	if base.B2i32(iO == et)|base.B2i32(er == et) != 0 {
		goto cd
	}
	T = bj
ce:
	iR = m.G1
	if iR == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i5 = m.G1
	if i5 == 1 {
		l = g
		n = ca
		o = ae
		p = af
		r = z
		s = x
		t = y
		q = 6
		goto a
	}
	bl = eA
	goto aG
b7:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(cc)))
	iD = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	bj = iC
	ao = iE
	eq = iD
	goto b8
cg:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = 0
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bj
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ap
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 12
	eA = 0
	goto v
b9:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	er = iL
	goto ca
cb:
	iN = m.G0
	es = iN - 16
	m.G0 = es
	ap = es
	goto cc
cd:
	m.StepsLeft = b - 1
	iP = Fn6098(m, bj)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto cg
	}
	T = iP
	goto ce
cf:
	if T&1 != 0 {
		goto ch
	}
	ev = *(*int32)(unsafe.Add(a, uint32(T)))
	if ev&16384 == 0 {
		goto ci
	}
	cd = T + 12
	ew = int32(uint32(ev)>>15) & 511
cj:
	bk = cd
	ce = ew<<2 + cd
ck:
	az = ce
	cf = bk - ce
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) <= uint32(bk) {
		goto cm
	}
	ex = 4
	ey = az - ex
	iU = *(*int32)(unsafe.Add(a, uint32(ey)))
	if iU == 0 {
		az = ey
		cf = cf + ex
		goto cl
	}
cm:
	if az == bk {
		goto cn
	}
	iV = *(*int32)(unsafe.Add(a, uint32(az-4)))
	ez = base.I32_clz(iV)
	if ao != 0 {
		goto co
	}
cp:
	ch = 0 - (cf + int32(uint32(ez)>>3))
w:
	m.G0 = ap + 16
	eA = ch
	goto v
ch:
	eu = T >> 31
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T>>1 ^ eu - eu
	bk = ap + 12
	ce = ap + 16
	goto ck
ci:
	iS = *(*int32)(unsafe.Add(a, uint32(T+16)))
	iT = *(*int32)(unsafe.Add(a, uint32(T+12)))
	cd = iS
	ew = iT
	goto cj
cn:
	cg = 0
	if ao == cg {
		ch = cg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ch = cg
	goto w
co:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez & 7
	goto cp
aH:
	if 8 < uint32(bl) {
		w = g
		E = bl
		N = z
		goto b
	}
	bm = c + 72
	aL = 1
	goto aI
aJ:
	aA = 0
	i8 = m.G1
	if i8 == 2 {
		goto cq
	}
	aB = g
	cj = bm
	ck = 1
	cl = 8
	cm = aA
	cn = 64
	eB = aA
	co = aA
	cp = aA
cr:
	jm = m.G1
	if jm == 2 {
		goto cs
	}
	cq = aA
ct:
	jt = m.G1
	if jt == 0 {
		goto cu
	}
	U = eB
cv:
	jv = m.G1
	eC = 0
	if base.B2i32(jv == eC)|base.B2i32(cq == eC) != 0 {
		goto cw
	}
	cs = aB
cx:
	jy = m.G1
	if jy == 0 {
		goto cy
	}
	bn = cs
	cz = co
	cA = cp
cz:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(cq == 1) != 0 {
		goto cA
	}
	eH = bn
cB:
	jE = m.G1
	if jE == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jO = m.G1
	if jO == 1 {
		l = g
		n = bm
		o = ae
		p = af
		r = aL
		s = x
		t = y
		q = 7
		goto a
	}
	v = eM
	goto aK
cq:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 36
	jc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(C)))
	je = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(C)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(C)+28))
	jk = *(*int32)(unsafe.Add(a, uint32(C)+32))
	jl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aB = jd
	cj = jl
	ck = je
	cl = jf
	cm = jg
	cn = jh
	eB = ji
	co = jj
	cp = jk
	goto cr
y:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = eL
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = eJ
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = eK
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 36
	eM = 0
	goto x
cs:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	cq = js
	goto ct
cu:
	ju = m.G0
	cr = ju - 16
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = aB
	U = cr
	goto cv
cw:
	m.StepsLeft = b - 1
	jw = Fn6098(m, aB)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		eI = aB
		eJ = co
		eK = cp
		eL = 0
		goto y
	}
	cs = jw
	goto cx
cy:
	eD = U + 12
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(eD))) = cs
	eE = 1
	ah = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ah&eE != 0 {
		goto cD
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cu&8192 != 0 {
		goto cE
	}
	cv = -1
cF:
	if cu&16384 == 0 {
		goto cG
	}
	cw = int32(uint32(cu)>>15) & 511
	cx = cv
	cy = ah + 12
z:
	bn = cy
	cz = cw
	cA = cx
	goto cz
cD:
	eF = 1
	ct = ah >> 31
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ah>>(uint(eF)%32) ^ ct - ct
	cw = eE
	cx = ct | eF
	cy = U + 8
	goto z
cE:
	cv = 1
	goto cF
cG:
	jz = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	jA = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	cw = jz
	cx = cv
	cy = jA
	goto z
cA:
	m.StepsLeft = b - 1
	jC = Fn3272(m, cA, bn, cz, cj, ck, cl, cm, cn)
	a = m.M
	b = m.StepsLeft
	eG = 1
	jD = m.G1
	if jD == eG {
		eI = bn
		eJ = cz
		eK = cA
		eL = eG
		goto y
	}
	eH = jC
	goto cB
cC:
	m.G0 = U + 16
	eM = eH
	goto x
aL:
	switch v + 1 {
	case 0:
		goto cH
	case 1:
		aC = g
		V = v
		aa = aL
		goto e
	default:
	}
	if v != 1 {
		w = g
		E = v
		N = aL
		goto b
	}
	dr = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if 4611686018427387903 < uint64(dr) {
		w = g
		E = v
		N = dr
		goto b
	}
	fN = 1
	aC = g
	V = v
	aa = dr<<(uint(fN)%64) | fN
	goto e
cH:
	dq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if 4611686018427387904 < uint64(dq) {
		w = g
		E = v
		N = dq
		goto b
	}
	fM = 1
	aC = g
	V = v
	aa = fM - dq<<(uint(fM)%64)
	goto e
aM:
	fO = N
	goto aN
aO:
	bo = aC
	goto aP
aQ:
	if bo != 0 {
		eZ = bo
		ds = aa
		goto aV
	}
	bL = aa >> 1
	eN = base.B2i32(2147483647 < uint64(bL+1073741824))
	if eN != 0 {
		cB = eN
		aM = bL
		goto aR
	}
	eO = 1
	aE = base.I32_wrap_i64(bL)<<(uint(eO)%32) | eO
	c1 = V
	c2 = ae
	c3 = af
	dx = bL
	dy = x
	dz = y
	goto r
aS:
	eP = 0
	jU = m.G1
	if jU == 2 {
		goto cI
	}
	an = aM
	eQ = eP
	fP = 0
cJ:
	j0 = m.G1
	if j0 == 2 {
		goto cK
	}
	eR = eP
cL:
	j7 = m.G1
	if j7 == 0 {
		goto cM
	}
	bp = eQ
	ab = fP
cN:
	j9 = m.G1
	eT = 0
	if base.B2i32(j9 == eT)|base.B2i32(eR == eT) != 0 {
		goto cO
	}
	F = bp
cP:
	kc = m.G1
	if kc == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ko = m.G1
	if ko == 1 {
		l = cB
		n = V
		o = ae
		p = af
		r = aM
		s = x
		t = y
		q = 8
		goto a
	}
	cF = cE
	goto aT
cI:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 20
	jY = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(jY)))
	og = *(*int64)(unsafe.Add(a, uint32(cC)))
	oh = *(*int64)(unsafe.Add(a, uint32(cC)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	an = og
	eQ = jZ
	fP = oh
	goto cJ
cR:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = 0
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = an
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(cD)+12)) = ab
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 20
	cE = 0
	goto l
cK:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	eR = j6
	goto cL
cM:
	if !(uint64(an+1073741824) <= 2147483647) {
		fQ = an >> 63
		j8 = *(*int32)(unsafe.Add(a, _consts[16]))
		bp = j8
		ab = fQ ^ an - fQ
		goto cN
	}
	eS = 1
	cE = base.I32_wrap_i64(an)<<(uint(eS)%32) | eS
	goto l
cO:
	eU = 1
	m.StepsLeft = b - 1
	ka = Fn3252(m, bp, 2, eU)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == eU {
		goto cR
	}
	F = ka
	goto cP
cQ:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if eV&16384 != 0 {
		goto cS
	}
	kd = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int64)(unsafe.Add(a, uint32(kd))) = ab
	if 4294967296 <= uint64(ab) {
		goto cT
	}
	eY = base.B2i32(base.I32_wrap_i64(ab) != 0)
cU:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = eY
cV:
	if an < 0 {
		goto cW
	}
cX:
	cE = F
	goto l
cS:
	*(*int64)(unsafe.Add(a, uint32(F+12))) = ab
	if base.I32_wrap_i64(ab) != 0 {
		goto cY
	}
	eW = 0
cZ:
	if 4294967296 <= uint64(ab) {
		goto c0
	}
	eX = eW
c1:
	*(*int32)(unsafe.Add(a, uint32(F))) = eV&-16744449 | eX
	goto cV
cY:
	eW = 32768
	goto cZ
c0:
	eX = 65536
	goto c1
cT:
	eY = 2
	goto cU
cW:
	ke = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ke & -8193
	goto cX
aW:
	e0 = eZ
	goto aX
aZ:
	br = e1
	goto a0
a1:
	ku = m.G1
	if ku == 2 {
		goto c2
	}
	W = aO
	cJ = O
	aD = aN
	cK = O
	bs = aP
	cL = aQ
	cM = aR
	cN = br
	cO = aS
c3:
	kI = m.G1
	if kI == 2 {
		goto c4
	}
	bt = O
c5:
	kP = m.G1
	e2 = 0
	if base.B2i32(kP == e2)|base.B2i32(bt == e2) != 0 {
		goto c6
	}
	H = cJ
c7:
	ln = m.G1
	if ln == 0 {
		goto c8
	}
	by = cK
c9:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(bt == 1) != 0 {
		goto da
	}
	bz = aD
db:
	ls = m.G1
	if ls == 0 {
		goto dc
	}
	cU = W
dd:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(bt == 2) != 0 {
		goto de
	}
	fi = bz
df:
	lY = m.G1
	if lY == 0 {
		fj = fi
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mf = m.G1
	if mf == 1 {
		l = br
		n = cG
		o = cH
		p = cI
		r = du
		s = dv
		t = dw
		q = 9
		goto a
	}
	c0 = fj
	goto a2
c2:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 36
	ky = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(G)))
	kA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(G)+20))
	kE = *(*int32)(unsafe.Add(a, uint32(G)+24))
	kF = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kG = *(*int32)(unsafe.Add(a, uint32(G)+32))
	kH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	W = kH
	cJ = kG
	aD = kz
	cK = kF
	bs = kA
	cL = kB
	cM = kC
	cN = kD
	cO = kE
	goto c3
m:
	lZ = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cZ
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cO
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = cY
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = cW
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 36
	fj = 0
	goto A
c4:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	bt = kO
	goto c5
c6:
	bu = 0
	kQ = m.G1
	if kQ == 2 {
		goto dg
	}
	bw = bu
	cP = bu
	cQ = bs
	e3 = bu
dh:
	kZ = m.G1
	if kZ == 2 {
		goto di
	}
	e4 = bu
dj:
	k6 = m.G1
	if k6 == 0 {
		goto dk
	}
	cR = cQ
	cS = e3
dl:
	k9 = m.G1
	e5 = 0
	if base.B2i32(k9 == e5)|base.B2i32(e4 == e5) != 0 {
		goto dm
	}
	e6 = bw
dn:
	lc = m.G1
	if lc == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lm = m.G1
	if lm == 1 {
		cV = W
		cW = cJ
		cX = aD
		cY = cK
		cZ = 0
		goto m
	}
	H = e7
	goto c7
dg:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 16
	kU = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(bv)))
	kW = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = kV
	cP = kW
	cQ = kX
	e3 = kY
	goto dh
dp:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cS
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 16
	e7 = 0
	goto B
di:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	e4 = k5
	goto dj
dk:
	k7 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	k8 = Fn3564(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = k8
	cS = k7
	goto dl
dm:
	m.StepsLeft = b - 1
	la = Fn7552(m, cS, bw, cP, cR)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto dp
	}
	e6 = la
	goto dn
do:
	e7 = e6
	goto B
c8:
	if H == 0 {
		goto C
	}
	if H&3 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 0
C:
	lo = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = lo & -3145729
	cT = W << 20
	if cT != 0 {
		goto dq
	}
	e8 = 1024
dr:
	if uint32(cT) < uint32(W) {
		goto ds
	}
	e9 = e8
dt:
	by = e9
	goto c9
dq:
	e8 = cT
	goto dr
ds:
	e9 = W
	goto dt
da:
	m.StepsLeft = b - 1
	lq = Fn8206(m, H, aD, W, bs, cL, cM, 2, cN, cO, by)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lr = m.G1
	if lr == fa {
		cV = W
		cW = H
		cX = aD
		cY = by
		cZ = fa
		goto m
	}
	bz = lq
	goto db
dc:
	lt = *(*int32)(unsafe.Add(a, _consts[15]))
	cU = lt
	goto dd
de:
	fb = 0
	lv = m.G1
	if lv == 2 {
		goto du
	}
	ai = bz
	aq = cU
dv:
	lC = m.G1
	if lC == 2 {
		goto dw
	}
	fd = fb
dx:
	lJ = m.G1
	if lJ != 0 {
		goto dy
	}
	fe = base.B2i32(ai == 0)
dz:
	lK = m.G1
	if lK == 0 {
		goto dA
	}
dB:
	lL = m.G1
	ff = 0
	if base.B2i32(lL == ff)|base.B2i32(fd == ff) != 0 {
		goto dC
	}
c:
	lN = m.G1
	if lN == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lX = m.G1
	if lX == 1 {
		cV = cU
		cW = H
		cX = bz
		cY = by
		cZ = 2
		goto m
	}
	fi = fh
	goto df
du:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 8
	lz = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(fc)))
	lB = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	ai = lA
	aq = lB
	goto dv
dE:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = 0
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = ai
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = aq
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 8
	fh = 0
	goto D
dw:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	fd = lI
	goto dx
dy:
	fe = fb
	goto dz
dA:
	if fe != 0 {
		goto c
	}
	if ai&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = aq
	if aq == 0 {
		goto c
	}
	if aq&3 != 0 {
		goto c
	}
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn4467(m, ai, aq)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		goto dE
	}
	goto c
dD:
	fh = ai
	goto D
a4:
	c4 = 0
	mi = m.G1
	if mi == 2 {
		goto dF
	}
	c5 = c4
	X = aO
	c6 = c4
	aF = aN
	bA = aP
	c7 = aQ
	c8 = aR
	c9 = aE
	da = aS
dG:
	mw = m.G1
	if mw == 2 {
		goto dH
	}
	bB = c4
dI:
	mD = m.G1
	fk = 0
	if base.B2i32(mD == fk)|base.B2i32(bB == fk) != 0 {
		goto dJ
	}
	K = c6
dK:
	nb = m.G1
	if nb == 0 {
		goto dL
	}
	bG = c5
dM:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(bB == 1) != 0 {
		goto dN
	}
	bH = aF
dO:
	ng = m.G1
	if ng == 0 {
		goto dP
	}
	dg = X
dQ:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(bB == 2) != 0 {
		goto dR
	}
	fA = bH
dS:
	nM = m.G1
	if nM == 0 {
		fB = fA
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nW = m.G1
	if nW == 1 {
		l = aE
		n = c1
		o = c2
		p = c3
		r = dx
		s = dy
		t = dz
		q = 10
		goto a
	}
	fC = fB
	goto a5
dF:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 36
	mm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(J)))
	mo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	mr = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(J)+24))
	mt = *(*int32)(unsafe.Add(a, uint32(J)+28))
	mu = *(*int32)(unsafe.Add(a, uint32(J)+32))
	mv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c5 = mt
	X = mv
	c6 = mu
	aF = mn
	bA = mo
	c7 = mp
	c8 = mq
	c9 = mr
	da = ms
	goto dG
n:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = dl
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = c9
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = dj
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 36
	fB = 0
	goto E
dH:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	bB = mC
	goto dI
dJ:
	bC = 0
	mE = m.G1
	if mE == 2 {
		goto dT
	}
	bE = bC
	db = bC
	dc = bA
	fl = bC
dU:
	mN = m.G1
	if mN == 2 {
		goto dV
	}
	fm = bC
dW:
	mU = m.G1
	if mU == 0 {
		goto dX
	}
	dd = dc
	de = fl
dY:
	mX = m.G1
	fn = 0
	if base.B2i32(mX == fn)|base.B2i32(fm == fn) != 0 {
		goto dZ
	}
	fo = bE
d0:
	m0 = m.G1
	if m0 == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	na = m.G1
	if na == 1 {
		dh = c5
		di = X
		dj = c6
		dk = aF
		dl = 0
		goto n
	}
	K = fp
	goto dK
dT:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 16
	mI = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	mK = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = mJ
	db = mK
	dc = mL
	fl = mM
	goto dU
d2:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = de
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 16
	fp = 0
	goto F
dV:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	fm = mT
	goto dW
dX:
	mV = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	mW = Fn3564(m, dc)
	a = m.M
	b = m.StepsLeft
	dd = mW
	de = mV
	goto dY
dZ:
	m.StepsLeft = b - 1
	mY = Fn7552(m, de, bE, db, dd)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		goto d2
	}
	fo = mY
	goto d0
d1:
	fp = fo
	goto F
dL:
	if K == 0 {
		goto G
	}
	if K&3 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 0
G:
	nc = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = nc & -3145729
	df = X << 20
	if df != 0 {
		goto d3
	}
	fq = 1024
d4:
	if uint32(df) < uint32(X) {
		goto d5
	}
	fr = fq
d6:
	bG = fr
	goto dM
d3:
	fq = df
	goto d4
d5:
	fr = X
	goto d6
dN:
	m.StepsLeft = b - 1
	ne = Fn8206(m, K, aF, X, bA, c7, c8, c9, 0, da, bG)
	a = m.M
	b = m.StepsLeft
	fs = 1
	nf = m.G1
	if nf == fs {
		dh = bG
		di = X
		dj = K
		dk = aF
		dl = fs
		goto n
	}
	bH = ne
	goto dO
dP:
	nh = *(*int32)(unsafe.Add(a, _consts[15]))
	dg = nh
	goto dQ
dR:
	ft = 0
	nj = m.G1
	if nj == 2 {
		goto d7
	}
	aj = bH
	ar = dg
d8:
	nq = m.G1
	if nq == 2 {
		goto d9
	}
	fv = ft
ea:
	nx = m.G1
	if nx != 0 {
		goto eb
	}
	fw = base.B2i32(aj == 0)
ec:
	ny = m.G1
	if ny == 0 {
		goto ed
	}
ee:
	nz = m.G1
	fx = 0
	if base.B2i32(nz == fx)|base.B2i32(fv == fx) != 0 {
		goto ef
	}
d:
	nB = m.G1
	if nB == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nL = m.G1
	if nL == 1 {
		dh = bG
		di = dg
		dj = K
		dk = bH
		dl = 2
		goto n
	}
	fA = fz
	goto dS
d7:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 8
	nn = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(fu)))
	np = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	aj = no
	ar = np
	goto d8
eh:
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = 0
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 4
	nH = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aj
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = ar
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 8
	fz = 0
	goto H
d9:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	fv = nw
	goto ea
eb:
	fw = ft
	goto ec
ed:
	if fw != 0 {
		goto d
	}
	if aj&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = ar
	if ar == 0 {
		goto d
	}
	if ar&3 != 0 {
		goto d
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn4467(m, aj, ar)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		goto eh
	}
	goto d
eg:
	fz = aj
	goto H
a6:
	m.G0 = c + 80
	m.StepsLeft = b
	return fD
}
func Fn8321(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, dz, dA, dB, dC, dD, C, dE, dF, dG, dH, dI, c, U, bz, aO int32
	var bA, dJ, dK, dL, dM, dN, dO, dP, d, dQ, dR, bB, V, j, dS, W int32
	var dT, bC, bD, X, Y, l, dU, bE, Z, aa, dV, bF, bG, aP, bH, bI int32
	var aQ, D, dW, bJ, aR, dX, dY, dZ, d0, d1, aS, d2, d3, d4, E, bK int32
	var bL, d5, d6, d7, d8, d9, ea, eb, bM, ec, bN, ed, ab, ac, ee, bO int32
	var aT, ef, eg, r, eh, aU, bP, ei, bQ, bR, ej, ek, el, em, en, eo int32
	var aV, ep, eq, er, bS, es, aW, et, p, bT, eu, ad, ev, bU, bV, bW int32
	var ae, ew, ex, bX, ey, aX, ez, w, af, eA, ag, eB, bY, eC, eD, bZ int32
	var e, ah, eE, b0, eF, aY, eG, b1, b2, aZ, b3, b4, ai, eH, b5, b6 int32
	var b7, aj, eI, eJ, eK, a0, eL, x, F, eM, eN, b8, eO, eP, b9, s int32
	var a1, G, eQ, ak, eR, eS, eT, eU, ca, H, eV, cb, al, cc, cd, I int32
	var ce, am, a2, eW, an, cf, y, eX, ao, eY, cg, n, a3, eZ, ch, ci int32
	var a4, cj, ck, ap, e0, cl, cm, cn, aq, e1, e2, e3, a5, e4, z, ar int32
	var e5, as, e6, co, e7, e8, cp, t, a6, at, e9, au, fa, fb, fc, fd int32
	var cq, J, fe, cr, av, cs, ct, cu, a7, a8, cv, cw, cx, ff, a9, cy int32
	var cz, cA, K, cB, cC, fg, cD, ba, aw, cE, cF, cG, cH, cI, bb, bc int32
	var ax, fh, cJ, cK, bd, be, bf, fi, cL, cM, cN, bg, cO, fj, cP, cQ int32
	var L, fk, cR, o, bh, fl, cS, cT, bi, cU, cV, ay, fm, cW, cX, cY int32
	var az, fn, fo, fp, bj, fq, A, aA, fr, aB, fs, cZ, ft, fu, c0, u int32
	var bk, aC, fv, aD, fw, fx, fy, fz, c1, N, fA, c2, aE, c3, c4, c5 int32
	var bl, c6, bm, bn, O, fB, c7, aF, aG, fC, c8, c9, bo, da, db, bp int32
	var P, fD, bq, fE, fF, fG, fH, fI, br, fJ, fK, fL, Q, dc, dd, fM int32
	var fN, fO, fP, fQ, fR, fS, de, fT, df, fU, aH, aI, fV, dg, bs, fW int32
	var fX, v, fY, bt, dh, fZ, di, dj, f0, f1, f2, f3, f4, f5, bu, f6 int32
	var f7, f8, dk, f9, bv, ga, q, dl, gb, aJ, gc, dm, dn, do, aK, gd int32
	var ge, gf, bw, gg, B, aL, gh, aM, gi, dp, gj, gk, dq, R, aN, gl int32
	var gm, k, dr, gn, gp, ds, dt, du, bx, gq, gr, dv, dw, dx, by, dy int32
	var gs, gt, f, g, h, i, gu, gv, gw, gx, gy, gz, S, gA, gB, gC int32
	T = 0
	dz = m.G1
	if dz == 2 {
		goto v
	}
	c = l0
	U = l1
	bz = T
	aO = T
	bA = T
w:
	dJ = m.G1
	if dJ == 2 {
		goto x
	}
	d = T
y:
	dQ = m.G1
	if dQ == 0 {
		goto z
	}
	V = bz
	j = bA
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	W = U
C:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	X = W
	Y = V
	l = aO
E:
	dU = m.G1
	if dU == 0 {
		goto F
	}
	Z = X
	aa = Y
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	aQ = Z
	D = aa
I:
	dW = m.G1
	bJ = 0
	if base.B2i32(dW == bJ)|base.B2i32(d == bJ) != 0 {
		goto J
	}
	aW = aQ
K:
	et = m.G1
	if et == 0 {
		e = aW
		ah = D
		goto c
	}
	p = aW
	bT = D
L:
	eu = m.G1
	if eu != 0 {
		goto M
	}
	ad = base.B2i32(p == 0)
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	ae = ad
P:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
	aX = p
R:
	ez = m.G1
	if ez == 0 {
		e = aX
		ah = ae
		goto c
	}
	w = aX
	af = ae
d:
	eA = m.G1
	if eA == 0 {
		goto S
	}
	ag = af
T:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 2) != 0 {
		goto U
	}
	bZ = w
V:
	e = bZ
	ah = ag
c:
	eE = m.G1
	if eE == 0 {
		goto W
	}
	aY = ah
X:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	ai = aY
Z:
	eH = m.G1
	if eH == 0 {
		goto aa
	}
	aj = ai
ab:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	a0 = e
ad:
	eL = m.G1
	if eL == 0 {
		s = a0
		a1 = aj
		G = l
		goto k
	}
	x = a0
	F = aj
e:
	eM = m.G1
	if eM == 0 {
		goto ae
	}
af:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 4) != 0 {
		goto ag
	}
	b9 = x
ah:
	s = b9
	a1 = F
	G = l
k:
	eQ = m.G1
	if eQ != 0 {
		goto ai
	}
	ak = base.B2i32(s&1 == 0)
aj:
	eR = m.G1
	if ak|eR != 0 {
		goto ak
	}
	H = s >> 1
al:
	eV = m.G1
	if eV == 0 {
		goto am
	}
	an = H
	cf = ak
	y = G
an:
	eX = m.G1
	if eX != 0 {
		goto ao
	}
	ao = base.B2i32(an&253952 != 8192)
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
	n = an
	a3 = ao
ar:
	eZ = m.G1
	if eZ == 0 {
		goto as
	}
	ap = a3
at:
	e0 = m.G1
	if e0 == 0 {
		goto au
	}
	aq = ap
av:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	a5 = n
ax:
	e4 = m.G1
	if e4 == 0 {
		t = a5
		a6 = aq
		at = y
		goto l
	}
	z = a5
	ar = aq
f:
	e5 = m.G1
	if e5 == 0 {
		goto ay
	}
	as = ar
az:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
	cp = z
aB:
	t = cp
	a6 = as
	at = y
l:
	e9 = m.G1
	if e9 != 0 {
		goto aC
	}
	au = base.B2i32(t&1 == 0)
aD:
	fa = m.G1
	if au|fa != 0 {
		goto aE
	}
	J = t >> 1
aF:
	fe = m.G1
	if fe == 0 {
		goto aG
	}
	K = J
	cB = au
	cC = at
aH:
	fg = m.G1
	if fg != 0 {
		goto aI
	}
	cD = 253952
	ba = (K+cD)&cD | K&-253953
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ba
	aw = K & 511
	cE = base.B2i32(aw == 0)
	if aw == 0 {
		bd = aw
		be = ba
		bf = cE
		goto m
	}
	cF = ba & -512
	cG = cF
	cH = cE
	cI = cF | (aw - 1)
aJ:
	bb = cG
	bc = cH
	ax = cI
n:
	fh = m.G1
	if fh == 0 {
		goto aK
	}
	cK = bb
aL:
	bd = ax
	be = cK
	bf = bc
m:
	fi = m.G1
	if fi == 0 {
		goto aM
	}
	cP = bd
	cQ = be
	L = bf
aN:
	fk = m.G1
	if fk == 0 {
		goto aO
	}
	o = cP
	bh = cQ
aP:
	fl = m.G1
	if fl == 0 {
		goto aQ
	}
	ay = bh
aR:
	fm = m.G1
	if fm == 0 {
		goto aS
	}
	az = ay
aT:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 9) != 0 {
		goto aU
	}
	bj = o
aV:
	fq = m.G1
	if fq == 0 {
		u = bj
		bk = az
		aC = L
		goto o
	}
	A = bj
	aA = az
g:
	fr = m.G1
	if fr == 0 {
		goto aW
	}
	aB = aA
aX:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 10) != 0 {
		goto aY
	}
	c0 = A
aZ:
	u = c0
	bk = aB
	aC = L
o:
	fv = m.G1
	if fv != 0 {
		goto a0
	}
	aD = base.B2i32(u&1 == 0)
a1:
	fw = m.G1
	if aD|fw != 0 {
		goto a2
	}
	N = u >> 1
a3:
	fA = m.G1
	if fA == 0 {
		goto a4
	}
	bm = N
	bn = aD
	O = aC
a5:
	fB = m.G1
	if fB == 0 {
		goto a6
	}
	aF = bm
	aG = bn
a7:
	fC = m.G1
	if fC == 0 {
		goto a8
	}
	bp = aF
	P = aG
a9:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 12) != 0 {
		goto ba
	}
	bv = bp
bb:
	ga = m.G1
	if ga == 0 {
		R = bv
		aN = P
		goto h
	}
	q = bv
	dl = P
bc:
	gb = m.G1
	if gb != 0 {
		goto bd
	}
	aJ = base.B2i32(q == 0)
be:
	gc = m.G1
	if gc == 0 {
		goto bf
	}
	aK = aJ
bg:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 13) != 0 {
		goto bh
	}
	bw = q
bi:
	gg = m.G1
	if gg == 0 {
		R = bw
		aN = aK
		goto h
	}
	B = bw
	aL = aK
i:
	gh = m.G1
	if gh == 0 {
		goto bj
	}
	aM = aL
bk:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 14) != 0 {
		goto bl
	}
	dq = B
bm:
	R = dq
	aN = aM
h:
	gl = m.G1
	if gl == 0 {
		goto bn
	}
	k = R
	dr = aN
bo:
	gn = m.G1
	if gn != 0 {
		goto bp
	}
	gp = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(k)>>9)&15+dr-1))))
	if gp == int32(uint32(k)>>13)&31 {
		goto bq
	}
	dt = (k - -8192)&253952 | k&-253953
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dt
	if k&511 == 0 {
		goto j
	}
	du = (k+1)&511 | dt&-512
br:
	bx = du
p:
	gq = m.G1
	if gq == 0 {
		goto bs
	}
j:
	gr = m.G1
	if gr == 0 {
		goto bt
	}
b:
	gt = m.G1
	if gt == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b
	return
v:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(C)))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = dE
	U = dI
	bz = dF
	aO = dG
	bA = dH
	goto w
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = i
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 20
	m.StepsLeft = b
	return
x:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	d = dP
	goto y
z:
	dR = m.G0
	bB = dR - 80
	m.G0 = bB
	V = base.B2i32(U == 0)
	j = bB
	goto A
B:
	if V != 0 {
		goto b
	}
	W = base.B2i32(0 <= U)
	goto C
D:
	if W != 0 {
		cP = W
		cQ = V
		L = aO
		goto aN
	}
	bC = c + 16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	X = bD
	Y = bC
	l = base.B2i32(bD&261632 != 8704)
	goto E
F:
	if l != 0 {
		an = X
		cf = Y
		y = l
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = X&-261633 | 260096
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = bE
	aa = base.B2i32(bE&1 == 0)
	goto G
H:
	if aa != 0 {
		p = Z
		bT = aa
		goto L
	}
	bF = 1
	bG = Z >> (uint(bF) % 32)
	aP = bG - bF
	bH = base.B2i32(bG < -1073741823)
	if bH != 0 {
		aQ = bH
		D = aP
		goto I
	}
	bI = 1
	e = aP<<(uint(bI)%32) | bI
	ah = aP
	goto c
J:
	aR = 0
	dX = m.G1
	if dX == 2 {
		goto bw
	}
	E = D
	bK = aR
	bL = aR
bx:
	d5 = m.G1
	if d5 == 2 {
		goto by
	}
	bM = aR
bz:
	ec = m.G1
	if ec == 0 {
		goto bA
	}
	ab = bK
	ac = bL
bB:
	ee = m.G1
	bO = 0
	if base.B2i32(ee == bO)|base.B2i32(bM == bO) != 0 {
		goto bC
	}
	r = ab
bD:
	eh = m.G1
	if eh == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	es = m.G1
	if es == 1 {
		f = aQ
		g = D
		h = l
		i = 0
		goto a
	}
	aW = bS
	goto K
bw:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	E = d2
	bK = d3
	bL = d4
	goto bx
bF:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = E
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ac
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bS = 0
	goto q
by:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bM = eb
	goto bz
bA:
	bN = E >> 31
	ed = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = ed
	ac = bN ^ E - bN
	goto bB
bC:
	aT = 1
	m.StepsLeft = b - 1
	ef = Fn3252(m, ab, aT, aT)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == aT {
		goto bF
	}
	r = ef
	goto bD
bE:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if aU&16384 != 0 {
		goto bG
	}
	ei = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ac
	bQ = aU
	bR = 1
bH:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bR
	if E < 0 {
		goto bI
	}
bJ:
	bS = r
	goto q
bG:
	bP = aU&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	bQ = bP
	bR = ac
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ & -8193
	goto bJ
M:
	ad = bT
	goto N
O:
	if ad != 0 {
		w = p
		af = ad
		goto d
	}
	bU = p & 2
	if bU != 0 {
		w = p
		af = bU
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = base.B2i32(bV&31 != 10)
	if bV&31 != 10 {
		w = p
		af = bW
		goto d
	}
	ae = bW
	goto P
Q:
	m.StepsLeft = b - 1
	ex = Fn3314(m, p, 3)
	a = m.M
	b = m.StepsLeft
	bX = 1
	ey = m.G1
	if ey == bX {
		f = p
		g = ae
		h = l
		i = bX
		goto a
	}
	aX = ex
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 3
	ag = j + 16
	goto T
U:
	bY = 1
	m.StepsLeft = b - 1
	eC = Fn8625(m, w, 45, bY, ag)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bY {
		f = w
		g = ag
		h = l
		i = 2
		goto a
	}
	bZ = eC
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	eF = base.B2i32(b0&511 == 0)
	if b0&511 == 0 {
		bd = e
		be = eF
		bf = l
		goto m
	}
	aY = base.B2i32(e&1 == 0)
	goto X
Y:
	if aY != 0 {
		ai = base.B2i32(e == 0)
		goto Z
	}
	b1 = 1
	b2 = base.I32_rem_s(e>>(uint(b1)%32), int32(400))
	aZ = b2 << (uint(b1) % 32)
	b3 = aZ + 800
	if b2 < 0 {
		goto bK
	}
	b4 = aZ
bL:
	s = b4 | 1
	a1 = aZ
	G = b3
	goto k
bK:
	b4 = b3
	goto bL
aa:
	if ai != 0 {
		x = e
		F = ai
		goto e
	}
	b5 = e & 2
	if b5 != 0 {
		x = e
		F = b5
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = base.B2i32(b6&31 != 10)
	if b6&31 != 10 {
		x = e
		F = b7
		goto e
	}
	aj = b7
	goto ab
ac:
	m.StepsLeft = b - 1
	eJ = Fn3322(m, e, 801)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		f = e
		g = aj
		h = l
		i = 3
		goto a
	}
	a0 = eJ
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(j))) = 801
	goto af
ag:
	b8 = 1
	m.StepsLeft = b - 1
	eO = Fn8625(m, x, 37, b8, j)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == b8 {
		f = x
		g = F
		h = l
		i = 4
		goto a
	}
	b9 = eO
	goto ah
ai:
	ak = a1
	goto aj
ak:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(d == 5) != 0 {
		goto bM
	}
	ca = s
bN:
	H = ca
	goto al
bM:
	m.StepsLeft = b - 1
	eT = Fn5901(m, s)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = s
		g = ak
		h = G
		i = 5
		goto a
	}
	ca = eT
	goto bN
am:
	cb = 0
	if H < cb {
		goto bO
	}
	al = H
bP:
	if al&3 == 0 {
		goto bQ
	}
	ce = G
bR:
	am = 365
	a2 = ce
r:
	eW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bb = am
	bc = a2
	ax = am | eW&-512
	goto n
bO:
	al = cb - H
	goto bP
bQ:
	cc = 366
	cd = 100
	I = base.I32_div_u_s(al, cd)
	if I*cd != al {
		am = cc
		a2 = I
		goto r
	}
	if I&3 == 0 {
		am = cc
		a2 = I
		goto r
	}
	ce = I
	goto bR
ao:
	ao = cf
	goto ap
aq:
	if ao != 0 {
		K = an
		cB = ao
		cC = y
		goto aH
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	n = cg
	a3 = base.B2i32(cg&1 == 0)
	goto ar
as:
	if a3 != 0 {
		ap = base.B2i32(n == 0)
		goto at
	}
	ch = 1
	ci = base.I32_rem_s(n>>(uint(ch)%32), int32(400))
	a4 = ci << (uint(ch) % 32)
	cj = a4 + 800
	if ci < 0 {
		goto bS
	}
	ck = a4
bT:
	t = ck | 1
	a6 = a4
	at = cj
	goto l
bS:
	ck = cj
	goto bT
au:
	if ap != 0 {
		z = n
		ar = ap
		goto f
	}
	cl = n & 2
	if cl != 0 {
		z = n
		ar = cl
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = base.B2i32(cm&31 != 10)
	if cm&31 != 10 {
		z = n
		ar = cn
		goto f
	}
	aq = cn
	goto av
aw:
	m.StepsLeft = b - 1
	e2 = Fn3322(m, n, 801)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = n
		g = aq
		h = y
		i = 6
		goto a
	}
	a5 = e2
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 801
	as = j + 32
	goto az
aA:
	co = 1
	m.StepsLeft = b - 1
	e7 = Fn8625(m, z, 37, co, as)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == co {
		f = z
		g = as
		h = y
		i = 7
		goto a
	}
	cp = e7
	goto aB
aC:
	au = a6
	goto aD
aE:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 8) != 0 {
		goto bU
	}
	cq = t
bV:
	J = cq
	goto aF
bU:
	m.StepsLeft = b - 1
	fc = Fn5901(m, t)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		f = t
		g = au
		h = at
		i = 8
		goto a
	}
	cq = fc
	goto bV
aG:
	cr = 0
	if J < cr {
		goto bW
	}
	av = J
bX:
	if av&3 == 0 {
		goto bY
	}
bZ:
	a7 = 18087524
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cv = 7680
	cw = a8 + cv
	cx = 1
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cw)>>9)&15+a7-cx))))
	a9 = ff&31<<13 | (cw&cv | a8&-261633)
	cy = a8 & 511
	cz = a9&-512 | (cy - cx)
	if cy != 0 {
		goto b0
	}
	cA = a9
b1:
	bb = a9
	bc = cz
	ax = cA
	goto n
bW:
	av = cr - J
	goto bX
bY:
	cs = 18087512
	ct = 100
	cu = base.I32_div_u_s(av, ct)
	if cu*ct != av {
		a7 = cs
		goto s
	}
	if cu&3 == 0 {
		a7 = cs
		goto s
	}
	goto bZ
b0:
	cA = cz
	goto b1
aI:
	cG = cB
	cH = cC
	cI = K
	goto aJ
aK:
	cJ = c + 16
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ax
	cK = cJ
	goto aL
aM:
	cL = c + 20
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	cN = 7
	bg = int32(uint32(cM)>>6) & cN
	if bg == cN {
		goto b
	}
	if bg != 0 {
		goto b2
	}
	cO = 384
b3:
	fj = cM&65087 | cO
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(fj)
	goto b
b2:
	cO = bg<<6 + -64
	goto b3
aO:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cR
	bh = base.B2i32(cR&1 == 0)
	goto aP
aQ:
	if bh != 0 {
		ay = base.B2i32(o == 0)
		goto aR
	}
	cS = 1
	cT = base.I32_rem_s(o>>(uint(cS)%32), int32(400))
	bi = cT << (uint(cS) % 32)
	cU = bi + 800
	if cT < 0 {
		goto b4
	}
	cV = bi
b5:
	u = cV | 1
	bk = bi
	aC = cU
	goto o
b4:
	cV = cU
	goto b5
aS:
	if ay != 0 {
		A = o
		aA = ay
		goto g
	}
	cW = o & 2
	if cW != 0 {
		A = o
		aA = cW
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	cY = base.B2i32(cX&31 != 10)
	if cX&31 != 10 {
		A = o
		aA = cY
		goto g
	}
	az = cY
	goto aT
aU:
	m.StepsLeft = b - 1
	fo = Fn3322(m, o, 801)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		f = o
		g = az
		h = L
		i = 9
		goto a
	}
	bj = fo
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = 801
	aB = j - -64
	goto aX
aY:
	cZ = 1
	m.StepsLeft = b - 1
	ft = Fn8625(m, A, 37, cZ, aB)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == cZ {
		f = A
		g = aB
		h = L
		i = 10
		goto a
	}
	c0 = ft
	goto aZ
a0:
	aD = bk
	goto a1
a2:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 11) != 0 {
		goto b6
	}
	c1 = u
b7:
	N = c1
	goto a3
b6:
	m.StepsLeft = b - 1
	fy = Fn5901(m, u)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = u
		g = aD
		h = aC
		i = 11
		goto a
	}
	c1 = fy
	goto b7
a4:
	c2 = 0
	if N < c2 {
		goto b8
	}
	aE = N
b9:
	if aE&3 != 0 {
		bl = 18087524
		goto t
	}
	c3 = 100
	c4 = base.I32_div_u_s(aE, c3)
	if aE != c4*c3 {
		bl = 18087512
		goto t
	}
	if c4&3 != 0 {
		goto ca
	}
	c5 = 18087512
cb:
	bl = c5
t:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bm = c6
	bn = bl
	O = base.B2i32(c6&261632 != 260096)
	goto a5
b8:
	aE = c2 - N
	goto b9
ca:
	c5 = 18087524
	goto cb
a6:
	if O != 0 {
		k = bm
		dr = bn
		goto bo
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = c7
	aG = base.B2i32(c7&1 == 0)
	goto a7
a8:
	if aG != 0 {
		q = aF
		dl = aG
		goto bc
	}
	c8 = 1
	c9 = aF >> (uint(c8) % 32)
	bo = c9 + c8
	da = base.B2i32(c9 == 1073741823)
	if da != 0 {
		bp = da
		P = bo
		goto a9
	}
	db = 1
	R = bo<<(uint(db)%32) | db
	aN = bo
	goto h
ba:
	bq = 0
	fE = m.G1
	if fE == 2 {
		goto cc
	}
	Q = P
	dc = bq
	dd = bq
cd:
	fM = m.G1
	if fM == 2 {
		goto ce
	}
	de = bq
cf:
	fT = m.G1
	if fT == 0 {
		goto cg
	}
	aH = dc
	aI = dd
ch:
	fV = m.G1
	dg = 0
	if base.B2i32(fV == dg)|base.B2i32(de == dg) != 0 {
		goto ci
	}
	v = aH
cj:
	fY = m.G1
	if fY == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	f9 = m.G1
	if f9 == 1 {
		f = bp
		g = P
		h = O
		i = 12
		goto a
	}
	bv = dk
	goto bb
cc:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 12
	fI = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(br)))
	fK = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(br)+8))
	Q = fJ
	dc = fK
	dd = fL
	goto cd
cl:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = Q
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = aI
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	dk = 0
	goto u
ce:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	de = fS
	goto cf
cg:
	df = Q >> 31
	fU = *(*int32)(unsafe.Add(a, _consts[16]))
	aH = fU
	aI = df ^ Q - df
	goto ch
ci:
	bs = 1
	m.StepsLeft = b - 1
	fW = Fn3252(m, aH, bs, bs)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == bs {
		goto cl
	}
	v = fW
	goto cj
ck:
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if bt&16384 != 0 {
		goto cm
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = aI
	di = bt
	dj = 1
cn:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dj
	if Q < 0 {
		goto co
	}
cp:
	dk = v
	goto u
cm:
	dh = bt&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	di = dh
	dj = aI
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(v))) = di & -8193
	goto cp
bd:
	aJ = dl
	goto be
bf:
	if aJ != 0 {
		B = q
		aL = aJ
		goto i
	}
	dm = q & 2
	if dm != 0 {
		B = q
		aL = dm
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	do = base.B2i32(dn&31 != 10)
	if dn&31 != 10 {
		B = q
		aL = do
		goto i
	}
	aK = do
	goto bg
bh:
	m.StepsLeft = b - 1
	ge = Fn3309(m, q, 3)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		f = q
		g = aK
		h = O
		i = 13
		goto a
	}
	bw = ge
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 3
	aM = j + 48
	goto bk
bl:
	dp = 1
	m.StepsLeft = b - 1
	gj = Fn8625(m, B, 43, dp, aM)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == dp {
		f = B
		g = aM
		h = O
		i = 14
		goto a
	}
	dq = gj
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	gm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bx = gm&-262144 | 8705
	goto p
bp:
	du = k
	goto br
bq:
	ds = k&-261633 | (k+512)&7680 | 8192
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ds
	if k&511 == 0 {
		goto j
	}
	bx = (k+1)&511 | ds&-246272
	goto p
bs:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bx
	goto j
bt:
	dv = c + 20
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	dx = 7
	by = int32(uint32(dw)>>6) & dx
	if by == dx {
		goto b
	}
	if uint32(by) < 6 {
		goto cq
	}
	dy = -6
cr:
	gs = dw&65087 + (dy+by)<<6
	*(*uint16)(unsafe.Add(a, uint32(dv))) = uint16(gs)
	goto b
cq:
	dy = 1
	goto cr
bu:
	m.G0 = j + 80
	goto bv
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, gR, gS, gT, gU, gV, f, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, c, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, hb, hc, hd, he, hf, hg, hh, e, hi, et, eu int32
	var ev, ew, d, k, g, R, S, J, o, n, ex, j, al, ey, K, aK int32
	var hj, ez, am, an, hk, eA, hl, eB, cA, eC, eD, hm, eE, cB, cC, eF int32
	var eG, eH, cD, L, bo, p, h, hn, bp, bq, ho, eI, cE, hp, hq, hr int32
	var hs, ht, ab, hu, hv, hw, hx, hy, hz, hA, aL, aM, ao, T, cF, eJ int32
	var cG, hB, hC, hD, hE, hF, hG, hH, aN, hI, hJ, hK, br, hL, eK, hM int32
	var hN, ac, hO, hP, aO, hQ, hR, eL, hS, bs, hT, hU, eM, eN, hV, hW int32
	var hX, cH, hY, cI, hZ, h0, h1, h2, h3, eO, eP, h4, bt, bu, bv, bw int32
	var bx, h5, h6, h7, h8, h9, ia, ad, ib, ic, id, eQ, ie, eR, ig, ih int32
	var eS, l, aP, by, ii, ij, aQ, ik, bz, cJ, il, ap, aR, eT, im, eU int32
	var U, eV, eW, in, eX, cK, bA, bB, cL, io, ip, eY, iq, eZ, q, bC int32
	var ir, e0, e1, e2, e3, cM, Y, N, is, it, aq, e4, V, e5, aS, e6 int32
	var cN, bD, e7, ae, iu, e8, iv, cO, cP, e9, ar, fa, fb, bE, cQ, fc int32
	var cR, fd, cS, cT, cU, cV, fe, ff, fg, fh, fi, cW, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, iw, ix, iy, cX, iz, bN, fj, fk, fl, fm, as, at int32
	var fn, fo, iA, iB, au, fp, W, cY, av, cZ, c0, bO, c1, bP, aT, fq int32
	var fr, iC, iD, bQ, iE, c2, fs, aw, ft, bR, c3, fu, c4, fv, c5, c6 int32
	var c7, c8, aU, fw, fx, fy, iF, fz, c9, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, iG, iH, iI, da, iJ, aV, af, ag, Z, b0, ah, ai, fA, aW, ax int32
	var db, ay, az, iK, b1, iL, fB, fC, aX, aj, aA, iM, dc, dd, de, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, b2, iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var fD, i3, i4, fE, i5, i6, i7, i8, i9, ja, fF, jb, jc, jd, je, jf int32
	var fG, jg, df, jh, ji, fH, aB, aC, jj, jk, fI, jl, dg, jm, jn, jo int32
	var jp, jq, fJ, jr, js, aD, fK, jt, ju, jv, jw, jx, jy, jz, dh, jA int32
	var fL, b3, fM, jB, b4, jC, fN, jD, jE, di, jF, aY, fO, jG, jH, dj int32
	var jI, jJ, fP, jK, fQ, jL, fR, fS, fT, jM, jN, jO, jP, jQ, jR, fU int32
	var jS, jT, jU, dk, jV, dl, jW, fV, aE, aF, aZ, a0, a1, jX, b5, jY int32
	var jZ, j0, dm, j1, dn, do, dp, dq, dr, ds, dt, fW, fX, du, fY, dv int32
	var dw, j2, fZ, dx, j3, f0, j4, f1, j5, f2, j6, dy, dz, b6, b7, b8 int32
	var b9, dA, dB, dC, dD, dE, dF, dG, j7, j8, ca, j9, ka, kb, f3, cb int32
	var a2, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, a3, cn, co, kc int32
	var a4, f4, f5, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var kd, dU, ke, f6, dV, dW, kf, dX, kg, kh, ki, kj, kk, f7, kl, km int32
	var ak, aG, kn, ko, kp, kq, kr, ks, kt, cp, ku, kv, f8, kw, cq, kx int32
	var f9, ky, kz, dY, kA, ga, kB, kC, gb, kD, kE, kF, kG, kH, kI, kJ int32
	var kK, dZ, d0, kL, kM, kN, kO, kP, kQ, gc, kR, kS, kT, kU, kV, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, kW int32
	var gd, kX, kY, kZ, k0, k1, k2, k3, ge, k4, k5, k6, k7, k8, k9, la int32
	var gf, lb, lc, gg, gh, d1, ld, gi, gj, le, lf, lg, lh, li, lj, lk int32
	var gk, ll, lm, ln, lo, lp, lq, lr, gl, gm, gn, d2, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, ls, gB, lt, lu, lv, lw, lx, gC int32
	var ly, lz, d3, gD, lA, lB, lC, lD, lE, lF, lG, gE, lH, lI, cr, lJ int32
	var d4, d5, lK, gF, lL, lM, lN, lO, lP, lQ, lR, lS, gG, lT, lU, lV int32
	var lW, lX, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, lY, lZ, l8, l9, ma, mb, i, mc, md, me, gH int32
	var gI, mf, mg, gJ, gK, O, P, gL, aa, cs, d6, ct, gM, aH, Q, gN int64
	var d7, cu, cv, bl, gO, d8, cw, cx, aI, aJ, d9, ea, eb, ec, cy, cz int64
	var ed, ee, bm, bn, gP, gQ, H, I int64
	X = 0
	gI = 0
	gR = m.G1
	if gR == 2 {
		goto r
	}
	c = l0
	ef = l1
	eg = l2
	eh = l3
	ei = l4
	ej = l5
	ek = l6
	el = l7
	em = X
	en = X
	eo = X
	ep = X
	eq = X
	er = X
	es = X
	gJ = gI
	gK = gI
s:
	hb = m.G1
	if hb == 2 {
		goto t
	}
	e = X
u:
	hi = m.G1
	if hi == 0 {
		goto v
	}
	ev = em
	ew = en
	d = eq
w:
	k = ef
	g = eg
	R = eh
	S = ei
	J = ej
	o = ek
	n = el
	ex = ev
	j = ew
	al = eo
	ey = ep
	K = er
	aK = es
	O = gJ
	P = gK
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if hj == 0 {
		goto y
	}
	am = ex
	an = ey
z:
	hk = m.G1
	if an != 0 {
		goto A
	}
	eA = 1
B:
	if eA != 0 {
		goto C
	}
	dn = k
	do = g
	dp = R
	dq = S
	dr = J
	ds = o
	dt = n
	fW = am
	fX = j
	du = al
	fY = an
	dv = K
	dw = aK
	d9 = O
	ea = P
D:
	j2 = m.G1
	if j2 == 0 {
		goto E
	}
	dy = dn
	dz = do
	b6 = dp
	b7 = dq
	b8 = dr
	b9 = ds
	dA = dt
	dB = fW
	dC = fX
	dD = du
	dE = fY
	dF = dv
	dG = dw
	eb = d9
	ec = ea
F:
	j7 = m.G1
	if j7 == 0 {
		goto G
	}
	ca = dy
H:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(e == 7) != 0 {
		goto I
	}
	f3 = ca
J:
	cb = c
	a2 = f3
	cc = dz
	cd = b6
	ce = b7
	cf = b8
	cg = b9
	ch = dA
	ci = dB
	cj = dC
	ck = dD
	cl = dE
	cm = e
	a3 = d
	cn = dF
	co = dG
	cy = eb
	cz = ec
c:
	kc = m.G1
	if kc == 0 {
		goto K
	}
	a4 = cb
	f4 = a2
	f5 = cc
	dH = cd
	dI = ce
	dJ = cf
	dK = cg
	dL = ch
	dM = ci
	dN = cj
	dO = ck
	dP = cl
	dQ = cm
	dR = a3
	dS = cn
	dT = co
	ed = cy
	ee = cz
L:
	kd = m.G1
	if kd == 0 {
		goto M
	}
	dV = f4
	dW = f5
N:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(dQ == 8) != 0 {
		goto O
	}
P:
	kV = m.G1
	if kV == 0 {
		goto Q
	}
	a5 = a4
	a6 = dV
	a7 = dW
	a8 = dH
	a9 = dI
	ba = dJ
	bb = dK
	bc = dL
	bd = dM
	be = dN
	bf = dO
	bg = dP
	bh = dQ
	bi = dR
	bj = dS
	bk = dT
	bm = ed
	bn = ee
d:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(bh == 9) != 0 {
		goto R
	}
S:
	lr = m.G1
	if lr == 0 {
		goto T
	}
	gl = a5
	gm = a6
	gn = a7
	d2 = a8
	gp = a9
	gq = ba
	gr = bb
	gs = bc
	gt = bd
	gu = be
	gv = bf
	gw = bg
	gx = bh
	gy = bi
	gz = bj
	gA = bk
	gP = bm
	gQ = bn
U:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(gx == 10) != 0 {
		goto V
	}
W:
	lX = m.G1
	if lX == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 76
	gV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(f)))
	gX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	mf = *(*int64)(unsafe.Add(a, uint32(f)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	mg = *(*int64)(unsafe.Add(a, uint32(f)+68))
	ha = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = gW
	ef = ha
	eg = gX
	eh = gY
	ei = gZ
	ej = g0
	ek = g1
	el = g2
	em = g3
	en = g4
	eo = g5
	ep = g6
	eq = g7
	er = g8
	es = g9
	gJ = mf
	gK = mg
	goto s
a:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = G
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+68)) = I
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 76
	m.StepsLeft = b
	return 0
t:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	e = hh
	goto u
v:
	et = m.G0
	eu = et - 16
	m.G0 = eu
	ev = et
	ew = 1
	d = eu
	goto w
y:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	am = ez
	an = base.B2i32(ez == 3)
	goto z
A:
	eA = hk
	goto B
C:
	hl = m.G1
	if hl == 0 {
		goto Y
	}
	L = am
	bo = al
	p = an
	h = aK
Z:
	hn = m.G1
	if hn == 0 {
		goto aa
	}
	bp = R
	bq = bo
ab:
	ho = m.G1
	eI = 0
	if base.B2i32(ho == eI)|base.B2i32(e == eI) != 0 {
		goto ac
	}
	eR = S
ad:
	ig = m.G1
	if ig == 0 {
		goto ae
	}
	eS = bp
af:
	l = eS
	aP = eR
	by = bq
ag:
	ii = m.G1
	if ii == 0 {
		goto ah
	}
	ap = aP
	aR = J
	eT = by
ai:
	im = m.G1
	if im == 0 {
		goto aj
	}
	bB = eT
	cL = K
	d6 = O
ak:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(e == 1) != 0 {
		goto al
	}
	eZ = bB
am:
	q = eZ
	bC = cL
	ct = d6
e:
	ir = m.G1
	if ir == 0 {
		goto an
	}
	cM = l
	Y = L
	N = bC
	aH = ct
	Q = P
ao:
	is = m.G1
	if is == 0 {
		goto ap
	}
	cW = k
	bF = cM
	bG = ap
	bH = aR
	bI = o
	bJ = n
	bK = Y
	bL = j
	bM = p
	cv = aH
aq:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 2) != 0 {
		goto ar
	}
	cX = cW
as:
	iz = m.G1
	if iz == 0 {
		cb = c
		a2 = cX
		cc = g
		cd = bF
		ce = bG
		cf = bH
		cg = bI
		ch = bJ
		ci = bK
		cj = bL
		ck = q
		cl = bM
		cm = e
		a3 = d
		cn = N
		co = h
		cy = cv
		cz = Q
		goto c
	}
	bN = cX
	fj = bF
	fk = bG
	fl = bH
	fm = bI
	as = bJ
	at = bK
	fn = bL
	fo = bM
	bl = cv
at:
	iA = m.G1
	if iA == 0 {
		goto au
	}
	c9 = bN
	bS = g
	bT = fj
	bU = fk
	bV = fl
	bW = fm
	bX = at
	bY = fn
	bZ = fo
	cx = bl
av:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 3) != 0 {
		goto aw
	}
	da = c9
ax:
	iJ = m.G1
	if iJ == 0 {
		cb = c
		a2 = da
		cc = bS
		cd = bT
		ce = bU
		cf = bV
		cg = bW
		ch = as
		ci = bX
		cj = bY
		ck = q
		cl = bZ
		cm = e
		a3 = d
		cn = N
		co = h
		cy = cx
		cz = Q
		goto c
	}
	aV = da
	af = bS
	ag = bT
	Z = bU
	b0 = bV
	ah = bW
	ai = as
	fA = bX
	aW = bY
	ax = q
	db = bZ
	ay = N
	az = h
	aI = cx
	aJ = Q
ay:
	iK = m.G1
	if iK != 0 {
		goto az
	}
	b1 = base.B2i32(b0 != 1)
aA:
	iL = m.G1
	if iL == 0 {
		goto aB
	}
	aX = b0
	aj = b1
	aA = db
aC:
	iM = m.G1
	if iM == 0 {
		goto aD
	}
	de = aW
aE:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 4) != 0 {
		goto aF
	}
	df = aj
aG:
	jh = m.G1
	if jh == 0 {
		goto aH
	}
	fH = de
aI:
	aB = df
	aC = fH
aJ:
	jj = m.G1
	if jj == 0 {
		goto aK
	}
aL:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 5) != 0 {
		goto aM
	}
	dl = aB
aN:
	jW = m.G1
	if jW == 0 {
		goto aO
	}
	fV = aX
aP:
	aE = ag
	aF = fV
	aZ = dl
	a0 = aC
	a1 = aA
i:
	jX = m.G1
	if jX != 0 {
		goto aQ
	}
	b5 = aV + 4
aR:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(e == 6) != 0 {
		goto aS
	}
	dm = b5
aT:
	j1 = m.G1
	if j1 == 0 {
		cb = c
		a2 = dm
		cc = af
		cd = aE
		ce = Z
		cf = aF
		cg = ah
		ch = ai
		ci = aZ
		cj = a0
		ck = ax
		cl = a1
		cm = e
		a3 = d
		cn = ay
		co = az
		cy = aI
		cz = aJ
		goto c
	}
	dn = dm
	do = af
	dp = aE
	dq = Z
	dr = aF
	ds = ah
	dt = ai
	fW = aZ
	fX = a0
	du = ax
	fY = a1
	dv = ay
	dw = az
	d9 = aI
	ea = aJ
	goto D
Y:
	switch am - 1 {
	case 0:
		aV = k
		af = g
		ag = R
		Z = S
		b0 = J
		ah = o
		ai = n
		fA = am
		aW = j
		ax = al
		db = an
		ay = K
		az = aK
		aI = O
		aJ = P
		goto ay
	case 1:
		dy = k
		dz = g
		b6 = R
		b7 = S
		b8 = J
		b9 = o
		dA = n
		dB = am
		dC = j
		dD = al
		dE = an
		dF = K
		dG = aK
		eb = O
		ec = P
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	eB = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(cA+4)))
	if J != 0 {
		goto aU
	}
	eD = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eD
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if hm&2 == 0 {
		goto aW
	}
aX:
	L = cA
	bo = base.B2i32(R < 129)
	p = eC
	h = eB
	goto Z
aU:
	eD = 64
	goto aV
aW:
	eE = c + 104
	m.StepsLeft = b - 1
	Fn8091(m, eE)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(eE)))
	cC = *(*int32)(unsafe.Add(a, uint32(c+100)))
	if uint32(cB) < uint32(cC) {
		goto aY
	}
	eF = (cB-cC)>>2 + 1
aZ:
	eG = *(*int32)(unsafe.Add(a, uint32(c+108)))
	eH = int32(uint32(eG) >> 2)
	if eH == 0 {
		goto a0
	}
	if uint32(eG) < 8196 {
		goto a1
	}
	cD = base.B2i32(uint32(eH-2048) < uint32(eF))
j:
	if cD != 0 {
		a4 = c
		f4 = k
		f5 = g
		dH = R
		dI = S
		dJ = J
		dK = o
		dL = n
		dM = cA
		dN = j
		dO = al
		dP = eC
		dQ = e
		dR = d
		dS = K
		dT = eB
		ed = O
		ee = P
		goto L
	}
	goto aX
aY:
	eF = (cC - cB) >> 2
	goto aZ
a0:
	cD = 0
	goto j
a1:
	cD = 1
	goto j
aa:
	if bo != 0 {
		l = R
		aP = S
		by = bo
		goto ag
	}
	bp = d + 8
	bq = d + 12
	goto ab
ac:
	cE = 0
	hp = m.G1
	if hp == 2 {
		goto a2
	}
	aL = d
	aM = S
	ao = bp
	T = bq
	cF = J
	eJ = cE
	cG = cE
a3:
	hB = m.G1
	if hB == 2 {
		goto a4
	}
	aN = cE
a5:
	hI = m.G1
	if hI == 0 {
		goto a6
	}
	br = eJ
a7:
	hL = m.G1
	eK = 0
	if base.B2i32(hL == eK)|base.B2i32(aN == eK) != 0 {
		goto a8
	}
	ac = br
a9:
	hO = m.G1
	if hO == 0 {
		goto ba
	}
	aO = cG
bb:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(aN == 1) != 0 {
		goto bc
	}
	bs = aM
bd:
	hT = m.G1
	hU = m.G1
	if hU != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ac
	*(*int32)(unsafe.Add(a, uint32(T))) = 2
	eM = base.B2i32(cF == 0)
bf:
	if eM != 0 {
		goto bg
	}
	eN = 1
bh:
	if eN != 0 {
		goto bi
	}
	cI = T
bj:
	hZ = m.G1
	if hZ == 0 {
		goto bk
	}
bl:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(aN == 3) != 0 {
		goto bm
	}
	eO = cI
bn:
	eP = eO
bo:
	h4 = m.G1
	if h4 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ie = m.G1
	if ie == 1 {
		r = c
		s = k
		t = g
		u = bp
		v = S
		w = J
		x = o
		y = n
		z = L
		A = j
		B = bq
		C = p
		D = d
		E = K
		F = h
		H = O
		I = P
		G = 0
		goto a
	}
	eR = eQ
	goto ad
a2:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 28
	ht = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(ab)))
	hv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aL = hu
	aM = hA
	ao = hv
	T = hw
	cF = hx
	eJ = hy
	cG = hz
	goto a3
b:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = bx
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = bw
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 28
	eQ = 0
	goto k
a4:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	aN = hH
	goto a5
a6:
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = hJ | 1
	hK = *(*int32)(unsafe.Add(a, uint32(T)))
	br = hK
	goto a7
a8:
	m.StepsLeft = b - 1
	hM = Fn3069(m, br)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		bt = aM
		bu = T
		bv = br
		bw = cG
		bx = 0
		goto b
	}
	ac = hM
	goto a9
ba:
	hP = *(*int32)(unsafe.Add(a, uint32(T)))
	aO = hP
	goto bb
bc:
	m.StepsLeft = b - 1
	hR = Fn3079(m, ac, aM, aO)
	a = m.M
	b = m.StepsLeft
	eL = 1
	hS = m.G1
	if hS == eL {
		bt = aM
		bu = T
		bv = ac
		bw = aO
		bx = eL
		goto b
	}
	bs = hR
	goto bd
be:
	eM = bs
	goto bf
bg:
	eN = hT
	goto bh
bi:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(aN == 2) != 0 {
		goto bq
	}
	cH = T
br:
	hY = m.G1
	if hY == 0 {
		eP = cH
		goto bo
	}
	cI = cH
	goto bj
bq:
	m.StepsLeft = b - 1
	hW = Fn3080(m, ac)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		bt = bs
		bu = T
		bv = ac
		bw = aO
		bx = 2
		goto b
	}
	cH = hW
	goto br
bk:
	h0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h0 | 64
	goto bl
bm:
	m.StepsLeft = b - 1
	h2 = Fn4742(m)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		bt = bs
		bu = cI
		bv = ac
		bw = aO
		bx = 3
		goto b
	}
	eO = h2
	goto bn
bp:
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = eP
	eQ = aL
	goto k
ae:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eS = ih
	goto af
ah:
	ij = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(L) <= uint32(ij+l<<2+32) {
		a5 = c
		a6 = k
		a7 = g
		a8 = l
		a9 = aP
		ba = J
		bb = o
		bc = n
		bd = L
		be = j
		bf = by
		bg = p
		bh = e
		bi = d
		bj = K
		bk = h
		bm = O
		bn = P
		goto d
	}
	if n != 0 {
		goto bs
	}
	aQ = p
bt:
	*(*int32)(unsafe.Add(a, uint32(L+4))) = l<<2 + aQ
	if 1073741824 <= uint32(l) {
		gl = c
		gm = k
		gn = g
		d2 = l
		gp = aP
		gq = aQ
		gr = o
		gs = n
		gt = L
		gu = j
		gv = by
		gw = p
		gx = e
		gy = d
		gz = K
		gA = h
		gP = O
		gQ = P
		goto U
	}
	ik = base.B2i32(l == 0)
	if l == 0 {
		cJ = ik
		goto l
	}
	bz = l << 2
	if bz == 0 {
		cJ = bz
		goto l
	}
	base.MemoryCopy(m, aQ, aP, bz)
	cJ = bz
l:
	il = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = il
	aR = aQ
	eT = cJ
	goto ai
bs:
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	aQ = p + 4
	goto bt
aj:
	if ap != 0 {
		bA = K
		cs = O
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	gL = *(*int64)(unsafe.Add(a, uint32(eU+16)))
	U = base.I32_wrap_i64(gL)
	aa = gL & 1
	if aa == 0 {
		goto bu
	}
	eV = eU + 17
bv:
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	if eW&24958 != 0 {
		bA = U
		cs = aa
		goto f
	}
	if base.I32_wrap_i64(aa) == 0 {
		goto bw
	}
	eX = int32(uint32(U) >> 24)
bx:
	if eX != l {
		bA = U
		cs = aa
		goto f
	}
	cK = 0
	if l != 1 {
		q = cK
		bC = U
		ct = aa
		goto e
	}
	if eW&128 != 0 {
		q = cK
		bC = U
		ct = aa
		goto e
	}
	if j != 0 {
		q = cK
		bC = U
		ct = aa
		goto e
	}
	bA = U
	cs = aa
f:
	bB = base.B2i32(j == 0)
	cL = bA
	d6 = cs
	goto ak
bu:
	eV = U
	goto bv
bw:
	in = *(*int32)(unsafe.Add(a, uint32(U+8)))
	eX = in
	goto bx
al:
	m.StepsLeft = b - 1
	ip = Fn8843(m, c, h, l, aR, ap, o, bB)
	a = m.M
	b = m.StepsLeft
	eY = 1
	iq = m.G1
	if iq == eY {
		r = c
		s = k
		t = g
		u = l
		v = ap
		w = aR
		x = o
		y = n
		z = L
		A = j
		B = bB
		C = p
		D = d
		E = cL
		F = h
		H = d6
		I = P
		G = eY
		goto a
	}
	eZ = ip
	goto am
an:
	e0 = 4
	*(*int32)(unsafe.Add(a, uint32(L+e0))) = p
	e1 = *(*int32)(unsafe.Add(a, uint32(h+e0)))
	e2 = e1 + 16
	gM = *(*int64)(unsafe.Add(a, uint32(e2)))
	if j != 0 {
		goto by
	}
	e3 = 572653569
bz:
	cM = e2
	Y = e1
	N = e3
	aH = gM
	Q = gM & 1
	goto ao
by:
	e3 = 572653825
	goto bz
ap:
	if n != 0 {
		bN = k
		fj = cM
		fk = ap
		fl = aR
		fm = o
		as = n
		at = Y
		fn = j
		fo = p
		bl = aH
		goto at
	}
	if Q == 0 {
		goto bA
	}
	gN = int64(uint64(aH) >> 40)
	d7 = gN
	aq = base.I32_wrap_i64(gN) & 255
bB:
	e4 = 8
	V = *(*int32)(unsafe.Add(a, uint32(c+e4)))
	e5 = 28
	aS = V - e5
	e6 = 4
	cN = *(*int32)(unsafe.Add(a, uint32(V+e6)))
	bD = *(*int32)(unsafe.Add(a, uint32(Y+e4)))
	e7 = 2
	ae = cN + bD<<(uint(e7)%32)
	iu = *(*int32)(unsafe.Add(a, uint32(Y+e6)))
	if uint32(aS) <= uint32(ae+iu<<(uint(e7)%32)+e5) {
		a5 = c
		a6 = k
		a7 = g
		a8 = bD
		a9 = aS
		ba = V
		bb = aq
		bc = ae
		bd = Y
		be = j
		bf = q
		bg = p
		bh = e
		bi = d
		bj = N
		bk = h
		bm = d7
		bn = Q
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	iv = *(*int32)(unsafe.Add(a, uint32(Y)))
	cO = bD - aq
	if cO <= 0 {
		cT = Y
		cU = j
		goto m
	}
	cP = cO & 7
	e9 = 0
	if uint32(aq-bD) <= 4294967288 {
		goto bC
	}
	cQ = e9
bD:
	fc = 2
	cR = cN + (aq<<(uint(fc)%32) + cQ<<(uint(fc)%32))
	fd = cP
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = 2
	cS = fd - 1
	if cS != 0 {
		cR = cR + 4
		fd = cS
		goto bE
	}
	cT = cS
	cU = cQ
m:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	cV = 8
	fe = ae + cV
	*(*int32)(unsafe.Add(a, uint32(fe))) = N | 32
	ff = e8 | 1
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = ff
	*(*int64)(unsafe.Add(a, uint32(V-cV))) = 0
	fg = 12
	*(*int32)(unsafe.Add(a, uint32(V-fg))) = fe
	*(*int32)(unsafe.Add(a, uint32(V-20))) = h
	fh = ae + fg
	*(*int32)(unsafe.Add(a, uint32(V-24))) = fh
	*(*int32)(unsafe.Add(a, uint32(aS))) = iv + q<<2
	*(*int32)(unsafe.Add(a, uint32(V-16))) = g
	fi = c + cV
	*(*int32)(unsafe.Add(a, uint32(fi))) = aS
	cW = fi
	bF = fh
	bG = aS
	bH = V
	bI = ff
	bJ = ae
	bK = cT
	bL = cU
	bM = e8
	cv = d7
	goto aq
bA:
	it = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aH)+4)))
	d7 = aH
	aq = it
	goto bB
bC:
	ar = cN + aq<<2
	fa = e9
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ar))) = cu
	*(*int64)(unsafe.Add(a, uint32(ar+24))) = cu
	*(*int64)(unsafe.Add(a, uint32(ar+16))) = cu
	fb = 8
	*(*int64)(unsafe.Add(a, uint32(ar+fb))) = cu
	bE = fa + fb
	if bE != cO&2147483640 {
		ar = ar + 32
		fa = bE
		goto bF
	}
	if cP == 0 {
		cT = cP
		cU = bE
		goto m
	}
	cQ = bE
	goto bD
ar:
	m.StepsLeft = b - 1
	ix = Fn8641(m, c)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		r = c
		s = cW
		t = g
		u = bF
		v = bG
		w = bH
		x = bI
		y = bJ
		z = bK
		A = bL
		B = q
		C = bM
		D = d
		E = N
		F = h
		H = cv
		I = Q
		G = 2
		goto a
	}
	cX = ix
	goto as
au:
	if Q == 0 {
		goto bG
	}
	gO = int64(uint64(bl) >> 40)
	d8 = gO
	au = base.I32_wrap_i64(gO) & 255
bH:
	fp = 8
	W = *(*int32)(unsafe.Add(a, uint32(c+fp)))
	cY = 28
	av = W - cY
	cZ = 4
	c0 = *(*int32)(unsafe.Add(a, uint32(W+cZ)))
	bO = *(*int32)(unsafe.Add(a, uint32(at+fp)))
	c1 = 2
	bP = c0 + bO<<(uint(c1)%32)
	aT = bP + cZ
	fq = *(*int32)(unsafe.Add(a, uint32(at+cZ)))
	fr = base.B2i32(uint32(av) <= uint32(aT+fq<<(uint(c1)%32)+cY))
	if uint32(av) <= uint32(aT+fq<<(uint(c1)%32)+cY) {
		a5 = c
		a6 = bN
		a7 = g
		a8 = bO
		a9 = au
		ba = W
		bb = aT
		bc = as
		bd = at
		be = fr
		bf = q
		bg = av
		bh = e
		bi = d
		bj = N
		bk = h
		bm = d8
		bn = Q
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	iD = *(*int32)(unsafe.Add(a, uint32(at)))
	bQ = bO - au
	iE = base.B2i32(bQ <= 0)
	if bQ <= 0 {
		c6 = iE
		c7 = fr
		goto n
	}
	c2 = bQ & 7
	fs = 0
	if uint32(au-bO) <= 4294967288 {
		goto bI
	}
	c3 = fs
bJ:
	fu = 2
	c4 = c0 + (au<<(uint(fu)%32) + c3<<(uint(fu)%32)) + 4
	fv = c2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = 2
	c5 = fv - 1
	if c5 != 0 {
		c4 = c4 + 4
		fv = c5
		goto bK
	}
	c6 = c5
	c7 = c3
n:
	*(*int32)(unsafe.Add(a, uint32(aT))) = as
	c8 = 8
	gH = 12
	aU = bP + gH
	*(*int32)(unsafe.Add(a, uint32(aU))) = N | 64
	fw = iC | 1
	*(*int32)(unsafe.Add(a, uint32(bP+c8))) = fw
	*(*int64)(unsafe.Add(a, uint32(W-c8))) = 0
	fx = 16
	*(*int32)(unsafe.Add(a, uint32(W-fx))) = g
	*(*int32)(unsafe.Add(a, uint32(W-20))) = h
	fy = bP + fx
	*(*int32)(unsafe.Add(a, uint32(W-24))) = fy
	*(*int32)(unsafe.Add(a, uint32(W-gH))) = aU
	*(*int32)(unsafe.Add(a, uint32(av))) = iD + q<<2
	*(*int32)(unsafe.Add(a, uint32(c+c8))) = av
	iF = *(*int32)(unsafe.Add(a, uint32(aU)))
	fz = iF | 32
	*(*int32)(unsafe.Add(a, uint32(aU))) = fz
	c9 = aU
	bS = fz
	bT = fy
	bU = fw
	bV = W
	bW = aT
	bX = c6
	bY = c7
	bZ = av
	cx = d8
	goto av
bG:
	iB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bl)+4)))
	d8 = bl
	au = iB
	goto bH
bI:
	aw = c0 + au<<2
	ft = fs
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aw+28))) = cw
	*(*int64)(unsafe.Add(a, uint32(aw+20))) = cw
	*(*int64)(unsafe.Add(a, uint32(aw+12))) = cw
	*(*int64)(unsafe.Add(a, uint32(aw+4))) = cw
	bR = ft + 8
	if bR != bQ&2147483640 {
		aw = aw + 32
		ft = bR
		goto bL
	}
	if c2 == 0 {
		c6 = c2
		c7 = bR
		goto n
	}
	c3 = bR
	goto bJ
aw:
	m.StepsLeft = b - 1
	iH = Fn8641(m, c)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		r = c
		s = c9
		t = bS
		u = bT
		v = bU
		w = bV
		x = bW
		y = as
		z = bX
		A = bY
		B = q
		C = bZ
		D = d
		E = N
		F = h
		H = cx
		I = Q
		G = 3
		goto a
	}
	da = iH
	goto ax
az:
	b1 = fA
	goto aA
aB:
	if b1 != 0 {
		aE = ag
		aF = b0
		aZ = b1
		a0 = aW
		a1 = db
		goto i
	}
	fB = ag<<2 + Z - 4
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aX = fB
	aj = fC
	aA = base.B2i32(fC == 0)
	goto aC
aD:
	if aA != 0 {
		dd = aW
		goto o
	}
	if aj&3 != 0 {
		dd = aW
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dc&31 == 8 {
		aB = aj
		aC = dc
		goto aJ
	}
	dd = dc
o:
	de = dd
	goto aE
aF:
	iO = m.G1
	if iO == 2 {
		goto bM
	}
	b2 = aj
bN:
	iV = m.G1
	iW = m.G1
	if iW == 2 {
		goto bO
	}
	fD = 0
bP:
	if base.B2i32(iV == 0)|base.B2i32(fD == 0) != 0 {
		goto bQ
	}
	fE = b2
bR:
	i5 = m.G1
	if i5 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jg = m.G1
	if jg == 1 {
		r = c
		s = aV
		t = af
		u = ag
		v = Z
		w = aX
		x = ah
		y = ai
		z = aj
		A = de
		B = ax
		C = aA
		D = d
		E = ay
		F = az
		H = aI
		I = aJ
		G = 4
		goto a
	}
	df = fG
	goto aG
bM:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	b2 = iU
	goto bN
bT:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	fF = 4
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + fF
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = b2
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + fF
	fG = 0
	goto p
bO:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	fD = i2
	goto bP
bQ:
	m.StepsLeft = b - 1
	i3 = Fn6094(m, b2, 8, 16857692, 3409)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		goto bT
	}
	fE = i3
	goto bR
bS:
	fG = fE
	goto p
aH:
	ji = *(*int32)(unsafe.Add(a, uint32(df)))
	fH = ji
	goto aI
aK:
	if aC&32768 != 0 {
		goto bU
	}
	fI = int32(uint32(aC)>>16) & 15
bV:
	if fI == 0 {
		goto bW
	}
	goto aL
bU:
	jk = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	fI = jk
	goto bV
bW:
	aE = ag - 1
	aF = 0
	aZ = aB
	a0 = aC
	a1 = aA
	goto i
aM:
	dg = 0
	jm = m.G1
	if jm == 2 {
		goto bX
	}
	aD = aB
	fK = dg
bY:
	jt = m.G1
	if jt == 2 {
		goto bZ
	}
	dh = dg
b0:
	jA = m.G1
	if jA == 0 {
		goto b1
	}
	b3 = fK
	fM = dg
b2:
	jB = m.G1
	if jB == 0 {
		goto b3
	}
	b4 = b3
b4:
	jC = m.G1
	fN = 0
	if base.B2i32(jC == fN)|base.B2i32(dh == fN) != 0 {
		goto b5
	}
	di = aD
b6:
	jF = m.G1
	if jF == 0 {
		goto b7
	}
	aY = di
	fO = b4
b8:
	jG = m.G1
	if jG == 0 {
		goto b9
	}
	dj = fO
ca:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(dh == 1) != 0 {
		goto cb
	}
	fQ = aY
cc:
	jL = m.G1
	if jL == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jV = m.G1
	if jV == 1 {
		r = c
		s = aV
		t = af
		u = ag
		v = Z
		w = aX
		x = ah
		y = ai
		z = aB
		A = aC
		B = ax
		C = aA
		D = d
		E = ay
		F = az
		H = aI
		I = aJ
		G = 5
		goto a
	}
	dl = dk
	goto aN
bX:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 8
	jq = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(fJ)))
	js = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	aD = jr
	fK = js
	goto bY
q:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = fT
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fR
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = fS
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 8
	dk = 0
	goto g
bZ:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	dh = jz
	goto b0
b1:
	fL = *(*int32)(unsafe.Add(a, uint32(aD)))
	b3 = fL
	fM = fL & 32768
	goto b2
b3:
	if fM != 0 {
		aY = aD
		fO = b3
		goto b8
	}
	b4 = int32(uint32(b3)>>16) & 15
	goto b4
b5:
	m.StepsLeft = b - 1
	jD = Fn4745(m, aD, b4)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		fR = aD
		fS = b4
		fT = 0
		goto q
	}
	di = jD
	goto b6
b7:
	dk = di
	goto g
b9:
	jH = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	dj = jH
	goto ca
cb:
	m.StepsLeft = b - 1
	jJ = Fn4745(m, aY, dj)
	a = m.M
	b = m.StepsLeft
	fP = 1
	jK = m.G1
	if jK == fP {
		fR = aY
		fS = dj
		fT = fP
		goto q
	}
	fQ = jJ
	goto cc
cd:
	dk = fQ
	goto g
aO:
	*(*int32)(unsafe.Add(a, uint32(aX))) = dl
	fV = 1
	goto aP
aQ:
	b5 = aV
	goto aR
aS:
	m.StepsLeft = b - 1
	jZ = Fn8634(m, c, b5, af, aE, Z, aF, ah, ai, 0)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		r = c
		s = b5
		t = af
		u = aE
		v = Z
		w = aF
		x = ah
		y = ai
		z = aZ
		A = a0
		B = ax
		C = a1
		D = d
		E = ay
		F = az
		H = aI
		I = aJ
		G = 6
		goto a
	}
	dm = jZ
	goto aT
E:
	fZ = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	dx = fZ + 20
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+16))))
	f0 = j3 & 1
	if f0 != 0 {
		goto ce
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	f1 = j4
cf:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(f1))))
	f2 = int32(uint32(j5) >> 9)
	j6 = *(*int32)(unsafe.Add(a, uint32(dx)))
	k = j6
	g = do
	R = dp
	S = dq
	J = dr
	o = ds
	n = dt
	ex = f2
	j = f2 & 1
	al = du
	ey = f0
	K = dv
	aK = dw
	O = d9
	P = ea
	goto x
ce:
	f1 = dx
	goto cf
G:
	j8 = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	ca = j8
	goto H
I:
	m.StepsLeft = b - 1
	ka = Fn8844(m, c, ca, b6, b7, b8, b9)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		r = c
		s = ca
		t = dz
		u = b6
		v = b7
		w = b8
		x = b9
		y = dA
		z = dB
		A = dC
		B = dD
		C = dE
		D = d
		E = dF
		F = dG
		H = eb
		I = ec
		G = 7
		goto a
	}
	f3 = ka
	goto J
K:
	m.G0 = a3 + 16
	m.StepsLeft = b
	return a2
M:
	dU = a4 + 84
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	f6 = ke | 2
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(f6)
	dV = dU
	dW = f6
	goto N
O:
	dX = 0
	kg = m.G1
	if kg == 2 {
		goto cg
	}
	ak = a4
	aG = dX
ch:
	kn = m.G1
	if kn == 2 {
		goto ci
	}
	cp = dX
cj:
	ku = m.G1
	if ku == 0 {
		goto ck
	}
	f8 = dX
cl:
	kw = m.G1
	if kw == 0 {
		goto cm
	}
	cq = aG
cn:
	kx = m.G1
	f9 = 0
	if base.B2i32(kx == f9)|base.B2i32(cp == f9) != 0 {
		goto co
	}
cp:
	kz = m.G1
	if kz == 0 {
		goto cq
	}
	dY = cq
cr:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(cp == 1) != 0 {
		goto cs
	}
ct:
	kC = m.G1
	if kC == 0 {
		goto cu
	}
	gb = dY
cv:
	kD = m.G1
	if kD == 0 {
		goto cw
	}
cx:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(cp == 2) != 0 {
		goto cy
	}
cz:
	kK = m.G1
	if kK == 0 {
		goto cA
	}
cB:
	kU = m.G1
	if kU == 1 {
		r = a4
		s = dV
		t = dW
		u = dH
		v = dI
		w = dJ
		x = dK
		y = dL
		z = dM
		A = dN
		B = dO
		C = dP
		D = dR
		E = dS
		F = dT
		H = ed
		I = ee
		G = 8
		goto a
	}
	goto P
cg:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 8
	kk = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(f7)))
	km = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	ak = kl
	aG = km
	goto ch
h:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = d0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ak
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = dZ
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 8
	goto cB
ci:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	cp = kt
	goto cj
ck:
	m.StepsLeft = b - 1
	kv = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	f8 = kv
	goto cl
cm:
	if f8 != 0 {
		dY = aG
		goto cr
	}
	if 2 <= uint32(aG) {
		gb = aG
		goto cv
	}
	cq = aG ^ 1
	goto cn
co:
	m.StepsLeft = b - 1
	Fn8597(m, ak, cq)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		dZ = cq
		d0 = 0
		goto h
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	Fn4013(m, 16939024, 0)
	a = m.M
	b = m.StepsLeft
	ga = 1
	kB = m.G1
	if kB == ga {
		dZ = dY
		d0 = ga
		goto h
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	kE = 2
	*(*uint8)(unsafe.Add(a, uint32(ak+84))) = uint8(kE)
	kF = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF+16)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG+216)))
	*(*int32)(unsafe.Add(a, uint32(ak+76))) = kH
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4142(m, ak, 6)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		dZ = gb
		d0 = 2
		goto h
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gd = 0
	kX = m.G1
	if kX == 2 {
		goto cC
	}
	ge = gd
cD:
	k4 = m.G1
	if k4 == 2 {
		goto cE
	}
	gf = gd
cF:
	lb = m.G1
	if lb == 0 {
		goto cG
	}
	d1 = ge
cH:
	ld = m.G1
	gi = 0
	if base.B2i32(ld == gi)|base.B2i32(gf == gi) != 0 {
		goto cI
	}
cJ:
	lf = m.G1
	if lf == 0 {
		goto cK
	}
cL:
	lq = m.G1
	if lq == 1 {
		r = a5
		s = a6
		t = a7
		u = a8
		v = a9
		w = ba
		x = bb
		y = bc
		z = bd
		A = be
		B = bf
		C = bg
		D = bi
		E = bj
		F = bk
		H = bm
		I = bn
		G = 9
		goto a
	}
	goto S
cC:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	ge = k3
	goto cD
cM:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	gk = 4
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + gk
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = d1
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + gk
	goto cL
cE:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	gf = la
	goto cF
cG:
	lc = m.G0
	gg = lc - 16
	m.G0 = gg
	gh = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = gh
	d1 = gh
	goto cH
cI:
	gj = 1
	m.StepsLeft = b - 1
	Fn8597(m, d1, gj)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == gj {
		goto cM
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gB = 0
	lt = m.G1
	if lt == 2 {
		goto cN
	}
	d3 = 4
	gD = gB
cO:
	lA = m.G1
	if lA == 2 {
		goto cP
	}
	gE = gB
cQ:
	lH = m.G1
	if lH == 0 {
		goto cR
	}
	d4 = d3
	d5 = gD
cS:
	lK = m.G1
	gF = 0
	if base.B2i32(lK == gF)|base.B2i32(gE == gF) != 0 {
		goto cT
	}
cU:
	lM = m.G1
	if lM == 0 {
		goto cV
	}
cW:
	lW = m.G1
	if lW == 1 {
		r = gl
		s = gm
		t = gn
		u = d2
		v = gp
		w = gq
		x = gr
		y = gs
		z = gt
		A = gu
		B = gv
		C = gw
		D = gy
		E = gz
		F = gA
		H = gP
		I = gQ
		G = 10
		goto a
	}
	goto W
cN:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 8
	lx = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(gC)))
	lz = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	d3 = ly
	gD = lz
	goto cO
cX:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = d4
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = d5
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 8
	goto cW
cP:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	gE = lG
	goto cQ
cR:
	lI = m.G0
	cr = lI - 16
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(cr))) = d3
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = d2
	lJ = *(*int32)(unsafe.Add(a, _consts[17]))
	d4 = lJ
	d5 = cr
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn3993(m, d4, 16959708, d5)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		goto cX
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gs, gt, gu, gv, gw, w, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, aR, F, ap, x, dS, dT, bZ, b0, b1, b2, R, b3 int32
	var b4, gK, gL, gM, gN, gO, gP, gQ, g, gR, dU, dV, b5, c, gS, dW int32
	var gT, dX, dY, gU, gV, dZ, gW, H, gX, d0, d1, d2, d3, aS, gY, d4 int32
	var X, d5, aq, d6, b6, b7, gZ, g0, b8, g1, d7, aT, aU, g2, b9, g3 int32
	var d8, J, d9, g4, aV, aW, S, e, aX, ea, g5, g6, eb, ca, g7, aY int32
	var g8, cb, g9, ec, ha, hb, aZ, y, z, A, a0, a1, cc, h, d, f int32
	var i, j, hc, ar, ed, G, cd, ce, hd, ee, cf, he, as, hf, cg, hg int32
	var hh, ef, a2, hi, ch, eg, hj, hk, ci, eh, hl, hm, cj, ei, hn, ho int32
	var ej, a3, hp, ck, at, ek, el, hq, hr, em, a4, au, cl, hs, cm, ht int32
	var hu, hv, hw, hx, ad, hy, hz, hA, hB, hC, hD, Y, a5, cn, a6, en int32
	var eo, hE, hF, hG, hH, hI, hJ, hK, ep, hL, hM, eq, a7, B, hN, er int32
	var es, hO, et, co, cp, cq, hP, eu, hQ, hR, cr, hS, hT, hU, cs, hV int32
	var hW, hX, hY, hZ, h0, h1, ae, h2, h3, h4, ev, ew, h5, ct, h6, cu int32
	var a8, ex, h7, ey, ez, eA, eB, T, eC, eD, h8, a9, cv, av, h9, ba int32
	var ia, ib, ic, id, aw, eE, bb, bc, cw, ie, bd, ig, ih, ii, ij, ik int32
	var cx, il, im, in, ax, eF, eG, io, ip, iq, ir, is, it, iu, cy, iv int32
	var iw, ix, be, cz, iy, bf, iz, iA, iB, af, ag, ay, eH, iC, iD, iE int32
	var eI, az, eJ, iF, bg, iG, eK, iH, iI, cA, iJ, eL, cB, iK, iL, eM int32
	var iM, eN, aA, iN, iO, eO, cC, iP, iQ, eP, bh, iR, eQ, eR, eS, iS int32
	var iT, iU, iV, iW, iX, cD, iY, iZ, i0, eT, i1, Z, i2, i3, ah, eU int32
	var i4, eV, i5, bi, eW, eX, i6, i7, eY, bj, aB, cE, i8, cF, i9, ja int32
	var jb, jc, jd, ai, je, jf, jg, jh, ji, jj, aa, bk, cG, bl, eZ, e0 int32
	var jk, jl, jm, jn, jo, jp, jq, e1, jr, js, e2, bm, C, jt, e3, e4 int32
	var ju, e5, cH, cI, cJ, jv, e6, jw, jx, cK, jy, jz, jA, cL, jB, jC int32
	var jD, jE, jF, jG, jH, aj, jI, jJ, jK, e7, jL, cM, jM, cN, K, cO int32
	var aC, jN, ak, al, jO, jP, jQ, cP, bn, jR, cQ, aD, jS, cR, e8, jT int32
	var jU, cS, e9, jV, jW, cT, fa, jX, jY, fb, bo, cU, cV, fc, jZ, j0 int32
	var am, bp, bq, j1, cW, j2, j3, j4, j5, j6, an, j7, j8, j9, ka, kb int32
	var kc, ab, br, cX, bs, fd, fe, kd, ke, kf, kg, kh, ki, kj, ff, kk int32
	var kl, fg, bt, D, km, fh, kn, fi, cY, cZ, fj, ko, fk, kp, kq, kr int32
	var ks, kt, ku, kv, kw, kx, ky, kz, kA, ao, kB, kC, kD, kE, kF, fl int32
	var aE, aF, aG, kG, L, N, O, P, kH, kI, kJ, kK, bu, kL, fm, kM int32
	var kN, kO, kP, kQ, bv, kR, kS, kT, kU, c0, c1, aH, fn, kV, kW, kX int32
	var kY, kZ, k0, k1, fo, k2, k3, c2, c3, k4, fp, k5, k6, fq, k7, k8 int32
	var k9, la, lb, lc, ld, bw, le, lf, lg, fr, lh, bx, li, lj, c4, c5 int32
	var c6, c7, c8, lk, c9, ll, lm, ln, lo, lp, by, lq, lr, ls, lt, da int32
	var db, aI, fs, lu, lv, lw, lx, ly, lz, lA, ft, lB, lC, dc, dd, lD int32
	var fu, lE, lF, fv, lG, lH, lI, lJ, lK, lL, lM, bz, lN, lO, lP, fw int32
	var lQ, bA, lR, lS, fx, fy, U, V, Q, W, lT, lU, bB, lV, fz, lW int32
	var lX, lY, lZ, l4, bC, l5, l6, l7, l8, de, df, aJ, fA, l9, ma, mb int32
	var mc, md, me, mf, fB, mg, mh, dg, dh, mi, fC, mj, mk, fD, ml, mm int32
	var mn, mo, mp, mq, mr, bD, ms, mt, mu, fE, mv, di, mw, mx, fF, bE int32
	var my, fG, mz, mA, mB, mC, mD, bF, mE, mF, mG, mH, dj, dk, aK, fH int32
	var mI, mJ, mK, mL, mM, mN, mO, fI, mP, mQ, dl, dm, mR, fJ, mS, mT int32
	var fK, mU, mV, mW, mX, mY, mZ, m0, bG, m1, m2, m3, fL, m4, dn, m5 int32
	var bH, m6, m7, m8, bI, m9, fM, na, nb, nc, nd, ne, bJ, nf, ng, nh int32
	var ni, do, dp, aL, fN, nj, nk, nl, nm, nn, no, np, fO, nq, nr, dq int32
	var dr, ns, fP, nt, nu, fQ, nv, nw, nx, ny, nz, nA, nB, bK, nC, nD int32
	var nE, fR, nF, bL, nG, nH, ds, nI, dt, nJ, nK, nL, nM, nN, bM, nO int32
	var nP, nQ, nR, du, dv, aM, fS, nS, nT, nU, nV, nW, nX, nY, fT, nZ int32
	var n0, dw, dx, n1, fU, n2, n3, fV, n4, n5, n6, n7, n8, n9, oa, bN int32
	var ob, oc, od, fW, oe, bO, of, og, fX, fY, oh, bP, oi, fZ, oj, ok int32
	var ol, om, on, bQ, oo, op, oq, or, dy, dz, aN, f0, os, ot, ou, ov int32
	var ow, ox, oy, f1, oz, oA, dA, dB, oB, f2, oC, oD, f3, oE, oF, oG int32
	var oH, oI, oJ, oK, bR, oL, oM, oN, f4, oO, bS, oP, oQ, dC, oR, f5 int32
	var dD, oS, f6, oT, oU, oV, oW, oX, bT, oY, oZ, o0, o1, dE, dF, aO int32
	var f7, o2, o3, o4, o5, o6, o7, o8, f8, o9, pa, dG, dH, pb, f9, pc int32
	var pd, ga, pe, pf, pg, ph, pi, pj, pk, bU, pl, pm, pn, gb, po, bV int32
	var pp, pq, gc, gd, pr, ps, aP, pt, ge, pu, dI, pv, pw, px, py, pz int32
	var bW, pA, pB, pC, pD, dJ, dK, aQ, gf, pE, pF, pG, pH, pI, pJ, pK int32
	var gg, pL, pM, dL, dM, pN, gh, pO, pP, gi, pQ, pR, pS, pT, pU, pV int32
	var pW, bX, pX, pY, pZ, gj, p0, dN, p1, gk, gl, p2, gm, p3, p4, p5 int32
	var p6, p7, dO, p8, p9, qa, bY, ac, gn, qb, qc, qd, qe, qf, qg, qh int32
	var gp, qi, gq, qj, dP, qk, dQ, ql, gr, qm, qn, qo, qp, qq, qr, qs int32
	var qt, qu, dR, qv, qw, qx, qy, qz, k, l, n, o, p, q, r, s int32
	var t, u, v, qA, qB, qC, qD, qE, qF, E, qG, qH, qI int32
	_, _ = kp, qm
	I = 0
	gs = m.G1
	if gs == 2 {
		goto M
	}
	aR = l0
	F = l1
	ap = l2
	x = l3
	dS = I
	dT = I
	bZ = I
	b0 = I
	b1 = I
	b2 = I
	R = I
	b3 = I
	b4 = I
N:
	gK = m.G1
	if gK == 2 {
		goto O
	}
	g = I
P:
	gR = m.G1
	if gR == 0 {
		goto Q
	}
	b5 = dS
	c = dT
R:
	gS = m.G1
	if F != 0 {
		goto S
	}
	dW = 1
T:
	if dW != 0 {
		goto U
	}
	H = aR
V:
	gX = m.G1
	if gX == 0 {
		goto W
	}
	a0 = ap
	a1 = b5
	cc = bZ
	h = b0
	d = b1
	f = b2
	i = b3
	j = b4
X:
	hc = m.G1
	if hc == 0 {
		goto Y
	}
	G = a0
	cd = a1
	ce = cc
Z:
	hd = m.G1
	if hd == 0 {
		goto aa
	}
	a4 = G
	au = cd
	cl = ce
ab:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(g == 1) != 0 {
		goto ac
	}
	ct = a4
ad:
	h6 = m.G1
	if h6 == 0 {
		goto ae
	}
	cu = ct
	a8 = au
	ex = cl
af:
	h7 = m.G1
	if h7 == 0 {
		goto ag
	}
	eA = a8
	eB = ex
ah:
	T = cu
	eC = eA
	eD = eB
ai:
	h8 = m.G1
	if h8 == 0 {
		goto aj
	}
	bb = eC
	bc = eD
	cw = R
ak:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(g == 2) != 0 {
		goto al
	}
	Z = cw
am:
	i2 = m.G1
	if i2 == 0 {
		goto an
	}
	bj = T
	aB = bb
	cE = bc
ao:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 3) != 0 {
		goto ap
	}
	cM = bj
aq:
	jM = m.G1
	if jM == 0 {
		goto ar
	}
	cN = cM
	K = aB
	cO = cE
	aC = Z
n:
	jN = m.G1
	if jN == 0 {
		goto as
	}
	ak = cN
	al = cO
at:
	jO = m.G1
	if jO == 0 {
		goto au
	}
	bp = ak
	bq = K
av:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 4) != 0 {
		goto aw
	}
ax:
	kF = m.G1
	if kF != 0 {
		goto ay
	}
	fl = 0
az:
	aE = bp
	aF = bq
	aG = fl
h:
	kG = m.G1
	if kG|d == 0 {
		c4 = H
		c5 = aE
		c6 = aF
		c7 = aG
		c8 = aC
		goto aA
	}
	L = aE
	N = aF
	O = aG
	P = aC
d:
	kH = m.G1
	if kH == 0 {
		goto aB
	}
	bu = H
aC:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 5) != 0 {
		goto aD
	}
	bx = bu
aE:
	li = m.G1
	if li == 0 {
		goto aF
	}
	c4 = bx
	c5 = L
	c6 = N
	c7 = O
	c8 = P
aA:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(g == 6) != 0 {
		goto aG
	}
	bA = c4
aH:
	lR = m.G1
	if lR == 0 {
		goto aI
	}
	fx = bA
aJ:
	fy = fx
	U = c5
	V = c6
	Q = c7
	W = c8
aK:
	lT = m.G1
	if lT == 0 {
		goto aL
	}
	bB = fy
aM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(g == 7) != 0 {
		goto aN
	}
	di = bB
aO:
	mw = m.G1
	if mw == 0 {
		goto aP
	}
	bE = di
aQ:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(g == 8) != 0 {
		goto aR
	}
	dn = bE
aS:
	m5 = m.G1
	if m5 == 0 {
		goto aT
	}
	bH = dn
aU:
	m6 = m.G1
	if m6 == 0 {
		goto aV
	}
	bI = bH
aW:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(g == 9) != 0 {
		goto aX
	}
	bL = bI
aY:
	nG = m.G1
	if nG == 0 {
		goto aZ
	}
	ds = bL
a0:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 10) != 0 {
		goto a1
	}
	bO = ds
a2:
	of = m.G1
	if of == 0 {
		goto a3
	}
	fX = bO
a4:
	fY = fX
a5:
	oh = m.G1
	if oh == 0 {
		goto a6
	}
	bP = fY
a7:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(g == 11) != 0 {
		goto a8
	}
	bS = bP
a9:
	oP = m.G1
	if oP == 0 {
		goto ba
	}
	dC = bS
bb:
	oR = m.G1
	if oR == 0 {
		goto bc
	}
	dD = dC
bd:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(g == 12) != 0 {
		goto be
	}
	bV = dD
bf:
	pp = m.G1
	if pp == 0 {
		goto bg
	}
	gc = bV
bh:
	gd = gc
bi:
	pr = m.G1
	if pr == 0 {
		goto bj
	}
	aP = gd
bk:
	pt = m.G1
	if aP != 0 {
		goto bl
	}
	ge = 1
bm:
	if ge != 0 {
		goto bn
	}
	gl = aP
bo:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(g == 14) != 0 {
		goto bp
	}
c:
	qz = m.G1
	if qz == 0 {
		goto bq
	}
br:
	m.StepsLeft = b
	return
M:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 52
	gw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	gy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(w)+36))
	gG = *(*int32)(unsafe.Add(a, uint32(w)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(w)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(w)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = gx
	F = gJ
	ap = gy
	x = gz
	dS = gA
	dT = gB
	bZ = gC
	b0 = gD
	b1 = gE
	b2 = gF
	R = gG
	b3 = gH
	b4 = gI
	goto N
a:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = v
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = u
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 52
	m.StepsLeft = b
	return
O:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	g = gQ
	goto P
Q:
	dU = m.G0
	dV = dU - 288
	m.G0 = dV
	b5 = dU
	c = dV
	goto R
S:
	dW = gS
	goto T
U:
	gT = m.G1
	dX = 0
	if base.B2i32(gT == dX)|base.B2i32(g == dX) != 0 {
		goto bs
	}
	dZ = aR
bt:
	gW = m.G1
	if gW == 0 {
		goto c
	}
	H = dZ
	goto V
bs:
	dY = 1
	m.StepsLeft = b - 1
	gU = Fn9814(m, 17011613, 34, dY, x)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == dY {
		k = aR
		l = ap
		n = b5
		o = bZ
		p = b0
		q = b1
		r = b2
		s = R
		t = b3
		u = b4
		v = 0
		goto a
	}
	dZ = gU
	goto bt
W:
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	d3 = d2<<2 + d0
	if uint32(d3) <= uint32(ap) {
		X = d1
		goto o
	}
	aS = ap
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	if F == gY {
		goto bv
	}
	d4 = aS + 28
	if uint32(d4) < uint32(d3) {
		aS = d4
		goto bu
	}
	X = d1
o:
	d5 = 2
	aq = (F - d0) >> (uint(d5) % 32)
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d6&d5 == 0 {
		goto bw
	}
	d7 = F
bx:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(d7-8)))
	if aU == aT {
		J = aT
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	switch int32(uint32(g2)>>12)&31 - 2 {
	case 0:
		goto by
	default:
		J = aT
	case 4:
		goto bz
	}
e:
	if 0 <= aq {
		goto bA
	}
	if X != 0 {
		goto p
	}
	aV = aq
	aW = 16988057
i:
	S = 0
	e = d6 & 2147418113
	if uint32(e) <= 1431633920 {
		goto bB
	}
	if e <= 2004287488 {
		goto bC
	}
	g8 = base.B2i32(e == 2004287489)
	if e == 2004287489 {
		goto bD
	}
	cb = base.B2i32(e == 2022178817)
	if e == 2022178817 {
		goto bE
	}
	if e != 2040070145 {
		aZ = cb
		goto g
	}
	y = cb
	z = 16913836
	A = S
b:
	a0 = base.B2i32(X == 0)
	a1 = J
	cc = y
	h = z
	d = X
	f = A
	i = aV
	j = aW
	goto X
bv:
	X = aS
	goto o
bw:
	b6 = F
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6-8)))
	if b7 != 0 {
		goto bG
	}
bH:
	g0 = *(*int32)(unsafe.Add(a, uint32(b6-4)))
	b8 = g0 & -4
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if g1&2 == 0 {
		b6 = b8
		goto bF
	}
	d7 = b8
	goto bx
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if gZ&126976 == 24576 {
		J = b7
		goto e
	}
	goto bH
by:
	b9 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if b9 == 0 {
		J = aT
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if g3&126976 == 24576 {
		goto bI
	}
	d8 = 0
bJ:
	J = d8
	goto e
bz:
	J = aU
	goto e
bI:
	d8 = b9
	goto bJ
p:
	g4 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	aV = g4
	aW = 16987078
	goto i
bA:
	d9 = 16988057
	if uint32(aq) <= uint32(d2) {
		aV = aq
		aW = d9
		goto i
	}
	if X == 0 {
		aV = aq
		aW = d9
		goto i
	}
	goto p
g:
	y = aZ
	z = 16967262
	A = S
	goto b
bK:
	y = aX
	z = 16958668
	A = S
	goto b
bE:
	y = cb
	z = 16929395
	A = S
	goto b
bD:
	y = g8
	z = 16926340
	A = S
	goto b
bL:
	ec = 16937306
	if J == 0 {
		y = aY
		z = ec
		A = S
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(J+8)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha+44)))
	y = aY
	z = ec
	A = hb
	goto b
bM:
	g9 = *(*int32)(unsafe.Add(a, uint32(F-4)))
	y = ca
	z = 16918477
	A = g9 & -4
	goto b
bB:
	if e <= 572653568 {
		goto bN
	}
	eb = base.B2i32(e != 572653569)
	if eb == 0 {
		goto bO
	}
	ca = base.B2i32(e == 858980353)
	if e == 858980353 {
		goto bM
	}
	if e != 1145307137 {
		aZ = ca
		goto g
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(F-4)))
	y = ca
	z = 16922706
	A = g7 & -4
	goto b
bN:
	aX = base.B2i32(e == 0)
	if e == 0 {
		goto bK
	}
	if e != 286326785 {
		aZ = aX
		goto g
	}
	ea = 16935471
	if J == 0 {
		y = aX
		z = ea
		A = S
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+44)))
	y = aX
	z = ea
	A = g6
	goto b
bO:
	y = eb
	z = 16927077
	A = S
	goto b
bC:
	aY = base.B2i32(e == 1431633921)
	if e == 1431633921 {
		goto bL
	}
	if e != 1717960705 {
		aZ = aY
		goto g
	}
	y = aY
	z = 16937300
	A = S
	goto b
Y:
	if a0 != 0 {
		cN = a0
		K = a1
		cO = cc
		aC = R
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ed = base.B2i32(ar == 0)
	if ar == 0 {
		cN = ar
		K = a1
		cO = ed
		aC = R
		goto n
	}
	G = ar
	cd = base.B2i32(ar&255 == 14)
	ce = ed
	goto Z
aa:
	if cd == 0 {
		goto bP
	}
bQ:
	as = 0
	hf = m.G0
	cg = hf - 16
	if G == as {
		goto j
	}
	if G&3 != 0 {
		goto j
	}
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if hg&31 != 20 {
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, uint32(G+16)))
	at = hh
q:
	ek = at + 16
	el = *(*int32)(unsafe.Add(a, uint32(at+12)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if hq&32 != 0 {
		goto bR
	}
	em = ek
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = em
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = el
	a4 = c + 144
	au = c + 112
	cl = el
	goto ab
bP:
	ee = G & 3
	if ee != 0 {
		T = G
		eC = ee
		eD = ce
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	he = base.B2i32(cf&31 != 20)
	if cf&31 != 20 {
		cu = G
		a8 = cf
		ex = he
		goto af
	}
	goto bQ
j:
	if 44799 < uint32(G) {
		goto bT
	}
	ef = 8
bU:
	a2 = int32(uint32(G) >> (uint(ef) % 32))
	if a2 == 0 {
		ck = as
		goto r
	}
	hi = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(hi) <= uint32(a2) {
		ck = as
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ch
	eg = ch + 20
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ch+16))))
	if hj&1 == 0 {
		goto bV
	}
	ci = eg
bW:
	eh = int32(uint32(a2) >> 9)
	hl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(hl) <= uint32(eh) {
		a3 = as
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(hm+eh<<2)))
	if cj == 0 {
		a3 = as
		goto s
	}
	ei = cj + 20
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cj+16))))
	if hn&1 != 0 {
		goto bX
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = ho
bY:
	a3 = ej + a2&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = cg + 12
	if a3 == 0 {
		goto bZ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	ck = hp
r:
	at = ck
	goto q
bT:
	ef = 12
	goto bU
bV:
	hk = *(*int32)(unsafe.Add(a, uint32(eg)))
	ci = hk
	goto bW
bX:
	ej = ei
	goto bY
bZ:
	at = 0
	goto q
bR:
	hr = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = hr
	goto bS
ac:
	cm = 0
	ht = m.G1
	if ht == 2 {
		goto b0
	}
	Y = a4
	a5 = 128
	cn = 16811362
	a6 = au
	en = cm
	eo = cm
b1:
	hE = m.G1
	if hE == 2 {
		goto b2
	}
	ep = cm
b3:
	hL = m.G1
	if hL == 0 {
		goto b4
	}
	a7 = en
	B = eo
b5:
	hN = m.G1
	if hN == 0 {
		goto b6
	}
	cp = a5
	cq = a7
b7:
	hP = m.G1
	eu = 0
	if base.B2i32(hP == eu)|base.B2i32(ep == eu) != 0 {
		goto b8
	}
	cr = cq
b9:
	hS = m.G1
	if hS == 0 {
		goto ca
	}
cb:
	cs = cr
t:
	hV = m.G1
	if hV == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ew = 1
	h5 = m.G1
	if h5 == ew {
		k = H
		l = a4
		n = au
		o = cl
		p = h
		q = d
		r = f
		s = R
		t = i
		u = j
		v = ew
		goto a
	}
	ct = ev
	goto ad
b0:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 24
	hx = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(ad)))
	hz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	Y = hy
	a5 = hz
	cn = hA
	a6 = hB
	en = hD
	eo = hC
	goto b1
cd:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = Y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cq
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 24
	ev = 0
	goto u
b2:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	ep = hK
	goto b3
b4:
	hM = m.G0
	eq = hM - 32
	m.G0 = eq
	a7 = base.B2i32(Y == 0)
	B = eq
	goto b5
b6:
	if a7 == 0 {
		goto ce
	}
	es = a7
cf:
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	hO = 520
	*(*uint16)(unsafe.Add(a, uint32(B)+12)) = uint16(hO)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 4155
	et = 0
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = et
	if Y != 0 {
		goto cg
	}
	co = et
ch:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = co
	cp = B + 4
	cq = es
	goto b7
ce:
	er = -1
	if a5 <= 0 {
		cs = er
		goto t
	}
	es = er
	goto cf
cg:
	co = a5 - 1
	goto ch
b8:
	m.StepsLeft = b - 1
	hQ = Fn7443(m, cp, cn, a6)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cd
	}
	cr = hQ
	goto b9
ca:
	if Y == 0 {
		cs = cr
		goto t
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(hU)
	goto cb
cc:
	m.G0 = B + 32
	ev = cs
	goto u
ae:
	L = ct
	N = au
	O = 0
	P = R
	goto d
ag:
	ey = 1
	ez = base.B2i32(a8&127007 == 16410)
	if a8&127007 == 16410 {
		L = cu
		N = ez
		O = ey
		P = R
		goto d
	}
	eA = ez
	eB = ey
	goto ah
aj:
	a9 = 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if cv == 0 {
		L = T
		N = cv
		O = a9
		P = R
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	h9 = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = (cv - h9) >> 2
	if ba < 0 {
		L = T
		N = ba
		O = a9
		P = av
		goto d
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(av+86))))
	if ia&128 == 0 {
		goto ci
	}
	ic = *(*int32)(unsafe.Add(a, uint32(av+80)))
	id = *(*int32)(unsafe.Add(a, uint32(ic+24)))
	aw = id
cj:
	eE = base.B2i32(uint32(aw) < uint32(ba))
	if uint32(aw) < uint32(ba) {
		L = T
		N = eE
		O = a9
		P = aw
		goto d
	}
	bb = eE
	bc = a9
	cw = aw
	goto ak
ci:
	ib = *(*int32)(unsafe.Add(a, uint32(av+88)))
	aw = ib & 8191
	goto cj
al:
	bd = 0
	ig = m.G1
	if ig == 2 {
		goto ck
	}
	ax = d
	eF = bd
	eG = bd
cl:
	io = m.G1
	if io == 2 {
		goto cm
	}
	cy = bd
cn:
	iv = m.G1
	if iv == 0 {
		goto co
	}
	be = eF
	cz = eG
cp:
	iy = m.G1
	if iy == 0 {
		goto cq
	}
	af = ax
	ag = be
	ay = cz
	eH = bd
cr:
	iC = m.G1
	if iC == 0 {
		goto cs
	}
	az = ag
	eJ = eH
ct:
	iF = m.G1
	if iF == 0 {
		goto cu
	}
	bg = af
cv:
	iG = m.G1
	eK = 0
	if base.B2i32(iG == eK)|base.B2i32(cy == eK) != 0 {
		goto cw
	}
	cA = az
cx:
	iJ = m.G1
	if iJ == 0 {
		aA = cA
		goto v
	}
	eL = bg
	cB = cA
cy:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(cy == 1) != 0 {
		goto cz
	}
	eN = cB
cA:
	aA = eN
v:
	iN = m.G1
	if iN == 0 {
		goto cB
	}
	eO = aA
cC:
	cC = eO
cD:
	iP = m.G1
	if iP == 0 {
		goto cE
	}
	eP = cC
cF:
	bh = eP
k:
	iR = m.G1
	if iR == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i1 = m.G1
	if i1 == 1 {
		k = H
		l = T
		n = bb
		o = bc
		p = h
		q = d
		r = f
		s = cw
		t = i
		u = j
		v = 2
		goto a
	}
	Z = eT
	goto am
ck:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(cx)))
	im = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	in = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	ax = il
	eF = im
	eG = in
	goto cl
x:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = eS
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = eQ
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = ay
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	eT = 0
	goto w
cm:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	cy = iu
	goto cn
co:
	iw = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	be = 0
	cz = ix & 128
	goto cp
cq:
	if cz != 0 {
		bh = be
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	iz = base.B2i32(bf == 0)
	if bf == 0 {
		bh = be
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	iB = *(*int32)(unsafe.Add(a, uint32(ax)))
	af = iB
	ag = iA
	ay = bf
	eH = iz
	goto cr
cs:
	if af != 0 {
		eI = *(*int32)(unsafe.Add(a, uint32(ag)))
		az = eI
		eJ = base.B2i32(eI == af)
		goto ct
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+84))))
	if iD&31 == 0 {
		cC = ag
		goto cD
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	aA = iE
	goto v
cu:
	if eJ != 0 {
		eL = af
		cB = az
		goto cy
	}
	bg = (af - az) >> 2
	goto cv
cw:
	m.StepsLeft = b - 1
	iH = Fn5675(m, ay, bg)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		eQ = bg
		eR = az
		eS = 0
		goto x
	}
	cA = iH
	goto cx
cz:
	m.StepsLeft = b - 1
	iL = Fn5674(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	eM = 1
	iM = m.G1
	if iM == eM {
		eQ = eL
		eR = cB
		eS = eM
		goto x
	}
	eN = iL
	goto cA
cB:
	if aA != 0 {
		bh = aA
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	eO = iO
	goto cC
cE:
	iQ = *(*int32)(unsafe.Add(a, uint32(cC+36)))
	eP = iQ
	goto cF
cG:
	eT = bh
	goto w
an:
	if Z == 0 {
		L = T
		N = bb
		O = bc
		P = Z
		goto d
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(i3+28)))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ah == 0 {
		goto y
	}
	if ah&3 != 0 {
		goto y
	}
	if eU&31 == 5 {
		bi = ah
		goto cH
	}
y:
	if eU&8192 != 0 {
		goto cI
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	eV = i4
cJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	bi = i5
cH:
	eW = bi + 16
	eX = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if i6&32 != 0 {
		goto cK
	}
	eY = eW
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eY
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eX
	bj = c + 144
	aB = c + 128
	cE = eX
	goto ao
cI:
	eV = ah + 12
	goto cJ
cK:
	i7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = i7
	goto cL
ap:
	cF = 0
	i9 = m.G1
	if i9 == 2 {
		goto cM
	}
	aa = bj
	bk = 128
	cG = 16904676
	bl = aB
	eZ = cF
	e0 = cF
cN:
	jk = m.G1
	if jk == 2 {
		goto cO
	}
	e1 = cF
cP:
	jr = m.G1
	if jr == 0 {
		goto cQ
	}
	bm = eZ
	C = e0
cR:
	jt = m.G1
	if jt == 0 {
		goto cS
	}
	cI = bk
	cJ = bm
cT:
	jv = m.G1
	e6 = 0
	if base.B2i32(jv == e6)|base.B2i32(e1 == e6) != 0 {
		goto cU
	}
	cK = cJ
cV:
	jy = m.G1
	if jy == 0 {
		goto cW
	}
cX:
	cL = cK
z:
	jB = m.G1
	if jB == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jL = m.G1
	if jL == 1 {
		k = H
		l = bj
		n = aB
		o = cE
		p = h
		q = d
		r = f
		s = Z
		t = i
		u = j
		v = 3
		goto a
	}
	cM = e7
	goto aq
cM:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 24
	jd = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(ai)))
	jf = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aa = je
	bk = jf
	cG = jg
	bl = jh
	eZ = jj
	e0 = ji
	goto cN
cZ:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aa
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = cJ
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 24
	e7 = 0
	goto A
cO:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	e1 = jq
	goto cP
cQ:
	js = m.G0
	e2 = js - 32
	m.G0 = e2
	bm = base.B2i32(aa == 0)
	C = e2
	goto cR
cS:
	if bm == 0 {
		goto c0
	}
	e4 = bm
c1:
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	ju = 520
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 4155
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = e5
	if aa != 0 {
		goto c2
	}
	cH = e5
c3:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cH
	cI = C + 4
	cJ = e4
	goto cT
c0:
	e3 = -1
	if bk <= 0 {
		cL = e3
		goto z
	}
	e4 = e3
	goto c1
c2:
	cH = bk - 1
	goto c3
cU:
	m.StepsLeft = b - 1
	jw = Fn7443(m, cI, cG, bl)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		goto cZ
	}
	cK = jw
	goto cV
cW:
	if aa == 0 {
		cL = cK
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jA = 0
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(jA)
	goto cX
cY:
	m.G0 = C + 32
	e7 = cL
	goto A
ar:
	L = cM
	N = aB
	O = 0
	P = Z
	goto d
as:
	ak = base.B2i32(K == 0)
	al = 1
	goto at
au:
	if ak != 0 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	if K&3 != 0 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	jP = *(*int32)(unsafe.Add(a, uint32(K)))
	if jP&127007 != 24602 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(jQ+32)))
	bn = 0
	jR = m.G0
	cQ = jR - 16
	if 174 < uint32(cP) {
		goto c4
	}
	aD = cP
c5:
	if aD == 0 {
		am = bn
		goto f
	}
	jS = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(jS) <= uint32(aD) {
		am = bn
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = cR
	e8 = cR + 20
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(cR+16))))
	if jT&1 == 0 {
		goto c6
	}
	cS = e8
c7:
	e9 = int32(uint32(aD) >> 9)
	jV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if uint32(jV) <= uint32(e9) {
		bo = bn
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(jW+e9<<2)))
	if cT == 0 {
		bo = bn
		goto B
	}
	fa = cT + 20
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cT+16))))
	if jX&1 != 0 {
		goto c8
	}
	jY = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = jY
c9:
	bo = fb + aD&511<<3 + 8
B:
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cQ + 12
	cU = 0
	if bo == cU {
		am = cU
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if cV == 0 {
		am = cU
		goto f
	}
	fc = cV + 16
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	if jZ&32 == 0 {
		am = fc
		goto f
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	am = j0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = am
	bp = c + 144
	bq = c + 96
	goto av
c4:
	aD = int32(uint32(cP) >> 4)
	goto c5
c6:
	jU = *(*int32)(unsafe.Add(a, uint32(e8)))
	cS = jU
	goto c7
c8:
	fb = fa
	goto c9
aw:
	cW = 0
	j2 = m.G1
	if j2 == 2 {
		goto da
	}
	ab = bp
	br = 128
	cX = 16812008
	bs = bq
	fd = cW
	fe = cW
db:
	kd = m.G1
	if kd == 2 {
		goto dc
	}
	ff = cW
dd:
	kk = m.G1
	if kk == 0 {
		goto de
	}
	bt = fd
	D = fe
df:
	km = m.G1
	if km == 0 {
		goto dg
	}
	cZ = br
	fj = bt
dh:
	ko = m.G1
	fk = 0
	if base.B2i32(ko == fk)|base.B2i32(ff == fk) != 0 {
		goto di
	}
dj:
	kr = m.G1
	if kr == 0 {
		goto dk
	}
l:
	ku = m.G1
	if ku == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kE = m.G1
	if kE == 1 {
		k = H
		l = bp
		n = bq
		o = al
		p = h
		q = d
		r = f
		s = aC
		t = i
		u = j
		v = 4
		goto a
	}
	goto ax
da:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 24
	j6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(an)))
	j8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(an)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ab = j7
	br = j8
	cX = j9
	bs = ka
	fd = kc
	fe = kb
	goto db
dm:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = fj
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 24
	goto C
dc:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	ff = kj
	goto dd
de:
	kl = m.G0
	fg = kl - 32
	m.G0 = fg
	bt = base.B2i32(ab == 0)
	D = fg
	goto df
dg:
	if bt == 0 {
		goto dn
	}
	fh = bt
do:
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	kn = 520
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(kn)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 4155
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = fi
	if ab != 0 {
		goto dp
	}
	cY = fi
dq:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cY
	cZ = D + 4
	fj = fh
	goto dh
dn:
	if br <= 0 {
		goto l
	}
	fh = -1
	goto do
dp:
	cY = br - 1
	goto dq
di:
	m.StepsLeft = b - 1
	kp = Fn7443(m, cZ, cX, bs)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		goto dm
	}
	goto dj
dk:
	if ab == 0 {
		goto l
	}
	ks = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(kt)
	goto l
dl:
	m.G0 = D + 32
	goto C
ay:
	fl = al
	goto az
aB:
	kI = *(*int32)(unsafe.Add(a, uint32(H)))
	kJ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	kK = base.I32_div_s(kI+kJ<<2-d, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kK
	bu = c + 80
	goto aC
aD:
	fm = 0
	kM = m.G1
	if kM == 2 {
		goto dr
	}
	c0 = x
	c1 = 16988084
	aH = bu
	fn = fm
ds:
	kV = m.G1
	if kV == 2 {
		goto dt
	}
	fo = fm
du:
	k2 = m.G1
	if k2 == 0 {
		goto dv
	}
	c3 = fn
dw:
	k4 = m.G1
	fp = 0
	if base.B2i32(k4 == fp)|base.B2i32(fo == fp) != 0 {
		goto dx
	}
	fq = aH
dy:
	k7 = m.G1
	if k7 == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lh = m.G1
	if lh == 1 {
		k = bu
		l = L
		n = N
		o = O
		p = h
		q = d
		r = f
		s = P
		t = i
		u = j
		v = 5
		goto a
	}
	bx = fr
	goto aE
dr:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 16
	kQ = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(bv)))
	kS = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c0 = kR
	c1 = kS
	aH = kT
	fn = kU
	goto ds
dA:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = 0
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = c3
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 16
	fr = 0
	goto D
dt:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	fo = k1
	goto du
dv:
	k3 = m.G0
	c2 = k3 - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aH
	c3 = c2
	goto dw
dx:
	m.StepsLeft = b - 1
	k5 = Fn9677(m, c0, c1, aH)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		goto dA
	}
	fq = k5
	goto dy
dz:
	m.G0 = c3 + 16
	fr = fq
	goto D
aF:
	lj = base.B2i32(0 <= bx)
	if 0 <= bx {
		fy = lj
		U = L
		V = N
		Q = O
		W = P
		goto aK
	}
	goto c
aG:
	c9 = 0
	ll = m.G1
	if ll == 2 {
		goto dB
	}
	da = x
	db = 16994014
	aI = c9
	fs = c9
dC:
	lu = m.G1
	if lu == 2 {
		goto dD
	}
	ft = c9
dE:
	lB = m.G1
	if lB == 0 {
		goto dF
	}
	dd = fs
dG:
	lD = m.G1
	fu = 0
	if base.B2i32(lD == fu)|base.B2i32(ft == fu) != 0 {
		goto dH
	}
	fv = aI
dI:
	lG = m.G1
	if lG == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lQ = m.G1
	if lQ == 1 {
		k = c4
		l = c5
		n = c6
		o = c7
		p = h
		q = d
		r = f
		s = c8
		t = i
		u = j
		v = 6
		goto a
	}
	bA = fw
	goto aH
dB:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 16
	lp = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(by)))
	lr = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(by)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(by)+12))
	da = lq
	db = lr
	aI = ls
	fs = lt
	goto dC
dK:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = da
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dd
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 16
	fw = 0
	goto E
dD:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	ft = lA
	goto dE
dF:
	lC = m.G0
	dc = lC - 16
	m.G0 = dc
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = aI
	dd = dc
	goto dG
dH:
	m.StepsLeft = b - 1
	lE = Fn9677(m, da, db, aI)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		goto dK
	}
	fv = lE
	goto dI
dJ:
	m.G0 = dd + 16
	fw = fv
	goto E
aI:
	lS = base.B2i32(bA < 0)
	if bA < 0 {
		goto c
	}
	fx = lS
	goto aJ
aL:
	lU = base.I32_rem_s(i, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lU
	bB = c - -64
	goto aM
aN:
	fz = 0
	lW = m.G1
	if lW == 2 {
		goto dL
	}
	de = x
	df = j
	aJ = bB
	fA = fz
dM:
	l9 = m.G1
	if l9 == 2 {
		goto dN
	}
	fB = fz
dO:
	mg = m.G1
	if mg == 0 {
		goto dP
	}
	dh = fA
dQ:
	mi = m.G1
	fC = 0
	if base.B2i32(mi == fC)|base.B2i32(fB == fC) != 0 {
		goto dR
	}
	fD = aJ
dS:
	ml = m.G1
	if ml == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	mv = m.G1
	if mv == 1 {
		k = bB
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 7
		goto a
	}
	di = fE
	goto aO
dL:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	de = l5
	df = l6
	aJ = l7
	fA = l8
	goto dM
dU:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = de
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dh
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 16
	fE = 0
	goto F
dN:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	fB = mf
	goto dO
dP:
	mh = m.G0
	dg = mh - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = aJ
	dh = dg
	goto dQ
dR:
	m.StepsLeft = b - 1
	mj = Fn9677(m, de, df, aJ)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto dU
	}
	fD = mj
	goto dS
dT:
	m.G0 = dh + 16
	fE = fD
	goto F
aP:
	if di < 0 {
		goto c
	}
	mx = *(*int32)(unsafe.Add(a, uint32(F)))
	if mx&2 != 0 {
		goto dV
	}
	fF = 16847094
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fF
	bE = c + 48
	goto aQ
dV:
	fF = 16781698
	goto dW
aR:
	fG = 0
	mz = m.G1
	if mz == 2 {
		goto dX
	}
	dj = x
	dk = 16987505
	aK = bE
	fH = fG
dY:
	mI = m.G1
	if mI == 2 {
		goto dZ
	}
	fI = fG
d0:
	mP = m.G1
	if mP == 0 {
		goto d1
	}
	dm = fH
d2:
	mR = m.G1
	fJ = 0
	if base.B2i32(mR == fJ)|base.B2i32(fI == fJ) != 0 {
		goto d3
	}
	fK = aK
d4:
	mU = m.G1
	if mU == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m4 = m.G1
	if m4 == 1 {
		k = bE
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 8
		goto a
	}
	dn = fL
	goto aS
dX:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 16
	mD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(bF)))
	mF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	dj = mE
	dk = mF
	aK = mG
	fH = mH
	goto dY
d6:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = 0
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dj
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dm
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 16
	fL = 0
	goto G
dZ:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	fI = mO
	goto d0
d1:
	mQ = m.G0
	dl = mQ - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = aK
	dm = dl
	goto d2
d3:
	m.StepsLeft = b - 1
	mS = Fn9677(m, dj, dk, aK)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		goto d6
	}
	fK = mS
	goto d4
d5:
	m.G0 = dm + 16
	fL = fK
	goto G
aT:
	if dn < 0 {
		goto c
	}
	bH = base.B2i32(f == 0)
	goto aU
aV:
	if bH != 0 {
		ds = bH
		goto a0
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m8 = base.I32_rem_s(m7, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = m8
	bI = c + 32
	goto aW
aX:
	fM = 0
	na = m.G1
	if na == 2 {
		goto d7
	}
	do = x
	dp = 16988133
	aL = bI
	fN = fM
d8:
	nj = m.G1
	if nj == 2 {
		goto d9
	}
	fO = fM
ea:
	nq = m.G1
	if nq == 0 {
		goto eb
	}
	dr = fN
ec:
	ns = m.G1
	fP = 0
	if base.B2i32(ns == fP)|base.B2i32(fO == fP) != 0 {
		goto ed
	}
	fQ = aL
ee:
	nv = m.G1
	if nv == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nF = m.G1
	if nF == 1 {
		k = bI
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 9
		goto a
	}
	bL = fR
	goto aY
d7:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 16
	ne = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	do = nf
	dp = ng
	aL = nh
	fN = ni
	goto d8
eg:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = 0
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = do
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dr
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 16
	fR = 0
	goto H
d9:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	fO = np
	goto ea
eb:
	nr = m.G0
	dq = nr - 16
	m.G0 = dq
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = aL
	dr = dq
	goto ec
ed:
	m.StepsLeft = b - 1
	nt = Fn9677(m, do, dp, aL)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto eg
	}
	fQ = nt
	goto ee
ef:
	m.G0 = dr + 16
	fR = fQ
	goto H
aZ:
	nH = base.B2i32(0 <= bL)
	if 0 <= bL {
		fY = nH
		goto a5
	}
	goto c
a1:
	dt = 0
	nJ = m.G1
	if nJ == 2 {
		goto eh
	}
	du = x
	dv = 16994022
	aM = dt
	fS = dt
ei:
	nS = m.G1
	if nS == 2 {
		goto ej
	}
	fT = dt
ek:
	nZ = m.G1
	if nZ == 0 {
		goto el
	}
	dx = fS
em:
	n1 = m.G1
	fU = 0
	if base.B2i32(n1 == fU)|base.B2i32(fT == fU) != 0 {
		goto en
	}
	fV = aM
eo:
	n4 = m.G1
	if n4 == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	oe = m.G1
	if oe == 1 {
		k = ds
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 10
		goto a
	}
	bO = fW
	goto a2
eh:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 16
	nN = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(bM)))
	nP = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	du = nO
	dv = nP
	aM = nQ
	fS = nR
	goto ei
eq:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = 0
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = du
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dx
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 16
	fW = 0
	goto I
ej:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	fT = nY
	goto ek
el:
	n0 = m.G0
	dw = n0 - 16
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = aM
	dx = dw
	goto em
en:
	m.StepsLeft = b - 1
	n2 = Fn9677(m, du, dv, aM)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		goto eq
	}
	fV = n2
	goto eo
ep:
	m.G0 = dx + 16
	fW = fV
	goto I
a3:
	og = base.B2i32(bO < 0)
	if bO < 0 {
		goto c
	}
	fX = og
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	bP = c + 16
	goto a7
a8:
	fZ = 0
	oj = m.G1
	if oj == 2 {
		goto er
	}
	dy = x
	dz = 16811329
	aN = bP
	f0 = fZ
es:
	os = m.G1
	if os == 2 {
		goto et
	}
	f1 = fZ
eu:
	oz = m.G1
	if oz == 0 {
		goto ev
	}
	dB = f0
ew:
	oB = m.G1
	f2 = 0
	if base.B2i32(oB == f2)|base.B2i32(f1 == f2) != 0 {
		goto ex
	}
	f3 = aN
ey:
	oE = m.G1
	if oE == 0 {
		goto ez
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oO = m.G1
	if oO == 1 {
		k = bP
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 11
		goto a
	}
	bS = f4
	goto a9
er:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 16
	on = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	op = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	or = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	dy = oo
	dz = op
	aN = oq
	f0 = or
	goto es
eA:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dy
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = dB
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 16
	f4 = 0
	goto J
et:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	f1 = oy
	goto eu
ev:
	oA = m.G0
	dA = oA - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = aN
	dB = dA
	goto ew
ex:
	m.StepsLeft = b - 1
	oC = Fn9677(m, dy, dz, aN)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto eA
	}
	f3 = oC
	goto ey
ez:
	m.G0 = dB + 16
	f4 = f3
	goto J
ba:
	oQ = base.B2i32(bS < 0)
	if bS < 0 {
		goto c
	}
	dC = oQ
	goto bb
bc:
	if Q != 0 {
		gd = dC
		goto bi
	}
	f5 = c + 144
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	dD = f5
	goto bd
be:
	f6 = 0
	oT = m.G1
	if oT == 2 {
		goto eB
	}
	dE = x
	dF = 16819664
	aO = c
	f7 = f6
eC:
	o2 = m.G1
	if o2 == 2 {
		goto eD
	}
	f8 = f6
eE:
	o9 = m.G1
	if o9 == 0 {
		goto eF
	}
	dH = f7
eG:
	pb = m.G1
	f9 = 0
	if base.B2i32(pb == f9)|base.B2i32(f8 == f9) != 0 {
		goto eH
	}
	ga = aO
eI:
	pe = m.G1
	if pe == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	po = m.G1
	if po == 1 {
		k = dD
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 12
		goto a
	}
	bV = gb
	goto bf
eB:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 16
	oX = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = *(*int32)(unsafe.Add(a, uint32(bT)))
	oZ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	dE = oY
	dF = oZ
	aO = o0
	f7 = o1
	goto eC
eK:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dE
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dH
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 16
	gb = 0
	goto K
eD:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	f8 = o8
	goto eE
eF:
	pa = m.G0
	dG = pa - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = aO
	dH = dG
	goto eG
eH:
	m.StepsLeft = b - 1
	pc = Fn9677(m, dE, dF, aO)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		goto eK
	}
	ga = pc
	goto eI
eJ:
	m.G0 = dH + 16
	gb = ga
	goto K
bg:
	pq = base.B2i32(bV < 0)
	if bV < 0 {
		goto c
	}
	gc = pq
	goto bh
bj:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aP = base.B2i32(ps&32 == 0)
	goto bk
bl:
	ge = pt
	goto bm
bn:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(g == 13) != 0 {
		goto eL
	}
	dN = aP
eM:
	p1 = m.G1
	gk = 0
	if base.B2i32(p1 == gk)&base.B2i32(dN < gk) != 0 {
		goto c
	}
	gl = dN
	goto bo
eL:
	dI = 0
	pv = m.G1
	if pv == 2 {
		goto eN
	}
	dJ = x
	dK = 16913201
	aQ = dI
	gf = dI
eO:
	pE = m.G1
	if pE == 2 {
		goto eP
	}
	gg = dI
eQ:
	pL = m.G1
	if pL == 0 {
		goto eR
	}
	dM = gf
eS:
	pN = m.G1
	gh = 0
	if base.B2i32(pN == gh)|base.B2i32(gg == gh) != 0 {
		goto eT
	}
	gi = aQ
eU:
	pQ = m.G1
	if pQ == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	p0 = m.G1
	if p0 == 1 {
		k = aP
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 13
		goto a
	}
	dN = gj
	goto eM
eN:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 16
	pz = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(pz)))
	pA = *(*int32)(unsafe.Add(a, uint32(bW)))
	pB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	pD = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	dJ = pA
	dK = pB
	aQ = pC
	gf = pD
	goto eO
eW:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = 0
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dM
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 16
	gj = 0
	goto L
eP:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	gg = pK
	goto eQ
eR:
	pM = m.G0
	dL = pM - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = aQ
	dM = dL
	goto eS
eT:
	m.StepsLeft = b - 1
	pO = Fn9677(m, dJ, dK, aQ)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto eW
	}
	gi = pO
	goto eU
eV:
	m.G0 = dM + 16
	gj = gi
	goto L
bp:
	gm = 0
	p3 = m.G1
	if p3 == 2 {
		goto eX
	}
	bY = 10
	ac = x
	gn = gm
eY:
	qb = m.G1
	if qb == 2 {
		goto eZ
	}
	gp = gm
e0:
	qi = m.G1
	if qi == 0 {
		goto e1
	}
	dQ = gn
e2:
	ql = m.G1
	gr = 0
	if base.B2i32(ql == gr)|base.B2i32(gp == gr) != 0 {
		goto e3
	}
e4:
	qo = m.G1
	if qo == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	qy = m.G1
	if qy == 1 {
		k = gl
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 14
		goto a
	}
	goto c
eX:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 12
	p7 = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(p7)))
	p8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	p9 = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	bY = p8
	ac = qa
	gn = p9
	goto eY
e5:
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = 0
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 4
	qu = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bY
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = dQ
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 12
	goto m
eZ:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	gp = qh
	goto e0
e1:
	gq = bY & 255
	qj = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	if gq == qj {
		goto e6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	qk = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dP != qk {
		*(*int32)(unsafe.Add(a, uint32(ac)+20)) = dP + 1
		*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(bY)
		goto m
	}
e6:
	dQ = gq
	goto e2
e3:
	m.StepsLeft = b - 1
	qm = Fn9810(m, ac, dQ)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		goto e5
	}
	goto e4
bq:
	m.G0 = c + 288
	goto br
}
