package p65

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p55"
	"unsafe"
)

func Fn1393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, gZ, g0, g1, g2, g3, F, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, c, cJ, eB, aF, eC, eD, aG, aH, y, x, B, hf, hg, hh int32
	var hi, hj, hk, hl, d, hm, hn, eE, eF, bk, bl, r, ho, eG, hp, bm int32
	var cK, hq, eH, cL, hr, eI, eJ, hs, ht, cM, hu, aI, eK, hv, eL, hw int32
	var bn, L, hx, hy, eM, eN, eO, cN, cO, cP, bo, hz, hA, eP, hB, bp int32
	var hC, hD, eQ, eR, Y, hE, eS, eT, bq, C, ai, hF, aj, eU, hG, hH int32
	var Z, R, hI, eV, eW, eX, ak, hJ, aJ, br, aK, aL, hK, eY, hL, hM int32
	var hN, hO, hP, cQ, hQ, hR, hS, bs, cR, eZ, hT, hU, hV, hW, hX, hY int32
	var hZ, e0, h0, h1, cS, h2, e1, h3, h4, e2, h5, h6, h7, h8, h9, ia int32
	var ib, cT, ic, id, ie, e3, ig, cU, ih, ii, aM, aN, ij, ik, il, cV int32
	var im, al, e4, cW, p, t, in, io, aO, ip, iq, e5, ir, is, cX, it int32
	var aP, iu, iv, bt, iw, ix, iy, iz, iA, iB, iC, cY, iD, iE, iF, bu int32
	var cZ, c0, iG, iH, iI, iJ, iK, iL, iM, iN, e6, e7, iO, iP, e8, iQ int32
	var iR, iS, iT, iU, iV, iW, c1, iX, iY, iZ, e9, i0, c2, i1, fa, i2 int32
	var i3, i4, G, bv, q, i5, i6, i7, S, i8, i9, bw, aa, ja, jb, bx int32
	var jc, c3, jd, je, jf, jg, jh, aQ, ji, jj, jk, jl, jm, by, bz, aR int32
	var fb, c4, jn, jo, jp, jq, jr, js, jt, bA, ju, jv, c5, aS, jw, fc int32
	var jx, jy, bB, jz, jA, jB, aT, bC, jC, fd, jD, jE, fe, jF, c6, jG int32
	var c7, jH, jI, ff, jJ, jK, jL, c8, c9, da, db, jM, jN, jO, jP, jQ int32
	var jR, aU, jS, jT, jU, jV, jW, P, jX, jY, jZ, bD, am, j0, j1, j2 int32
	var dc, j3, bE, j4, aV, fg, j5, j6, fh, j7, bF, aW, D, T, j8, j9 int32
	var ka, bG, kb, ab, kc, fi, bH, bI, kd, ke, kf, bJ, bK, bL, ac, kg int32
	var kh, ki, bM, kj, bN, kk, fj, dd, de, df, dg, kl, aX, fk, km, kn int32
	var fl, ko, bO, U, bP, ad, kp, kq, kr, dh, ks, bQ, kt, ku, kv, kw int32
	var bR, bS, kx, ky, kz, aY, kA, fm, fn, fo, di, dj, dk, kB, kC, kD int32
	var bT, kE, dl, kF, kG, kH, kI, kJ, aZ, kK, kL, kM, kN, kO, bU, bV int32
	var a0, fp, dm, kP, kQ, kR, kS, kT, kU, kV, bW, kW, kX, dn, a1, kY int32
	var fq, kZ, k0, bX, k1, k2, k3, a2, bY, k4, fr, k5, k6, fs, k7, do int32
	var k8, dp, k9, la, ft, lb, lc, ld, dq, dr, ds, dt, le, lf, lg, lh int32
	var li, lj, a3, lk, ll, lm, ln, lo, du, a4, bZ, V, lp, lq, lr, ae int32
	var W, ls, fu, lt, lu, lv, lw, lx, dv, ly, lz, lA, b0, dw, fv, lB int32
	var lC, lD, lE, lF, lG, lH, fw, lI, lJ, dx, lK, fx, lL, lM, fy, lN int32
	var lO, lP, lQ, lR, lS, lT, dy, lU, lV, lW, fz, lX, af, lY, fA, Q int32
	var b1, lZ, fB, fC, l2, dz, l3, l4, l5, l6, l7, dA, l8, l9, ma, a5 int32
	var fD, fE, mb, mc, md, me, mf, mg, mh, fF, mi, fG, mj, b2, b3, mk int32
	var fH, dB, ml, mm, ag, mn, dC, fI, mo, fJ, fK, mp, mq, mr, ms, mt int32
	var mu, dD, mv, mw, mx, fL, my, fM, fN, an, mz, mA, ao, mB, fO, mC int32
	var mD, mE, mF, mG, b4, mH, mI, mJ, mK, b5, dE, dF, fP, mL, mM, mN int32
	var mO, mP, mQ, mR, fQ, mS, mT, dG, mU, fR, mV, mW, fS, mX, mY, mZ int32
	var m0, m1, m2, m3, b6, m4, m5, m6, fT, m7, a6, m8, m9, na, nb, dH int32
	var nc, b7, z, ap, a7, u, s, v, w, nd, b8, ne, fU, nf, aq, b9 int32
	var ng, fV, ar, E, nh, fW, ni, dI, nj, nk, nl, nm, nn, dJ, no, np int32
	var nq, H, fX, fY, nr, ns, nt, nu, nv, nw, nx, fZ, ny, f0, nz, ca int32
	var dK, nA, nB, f1, nC, cb, nD, f2, nE, nF, dL, nG, nH, f3, cc, f4 int32
	var nI, dM, f5, nJ, nK, f6, cd, nL, nM, nN, nO, nP, nQ, nR, dN, nS int32
	var nT, nU, dO, nV, f7, nW, nX, a8, nY, nZ, n0, n1, ce, n2, f8, a9 int32
	var n3, dP, n4, n5, n6, n7, n8, dQ, n9, oa, ob, I, f9, ga, oc, od int32
	var oe, of, og, oh, oi, gb, oj, gc, ok, cf, dR, ol, om, gd, on, cg int32
	var oo, ge, op, oq, dS, or, os, gf, ch, gg, ot, dT, gh, ou, ov, gi int32
	var ci, ow, ox, oy, oz, oA, oB, oC, dU, oD, oE, oF, dV, oG, dW, oH int32
	var oI, oJ, cj, oK, oL, ck, as, at, oM, cl, oN, oO, oP, ba, oQ, gj int32
	var oR, oS, oT, oU, oV, dX, oW, oX, oY, N, dY, gk, oZ, o0, o1, o2 int32
	var o3, o4, o5, gl, o6, gm, o7, gn, o8, dZ, d0, o9, gp, pa, cm, d1 int32
	var pb, gq, gr, pc, pd, gs, pe, pf, pg, ph, pi, pj, pk, d2, pl, pm int32
	var pn, po, pp, d3, d4, d5, pq, pr, ps, cn, pt, pu, gt, co, au, cp int32
	var O, pv, pw, px, py, pz, pA, pB, cq, bb, cr, pC, pD, pE, ah, pF int32
	var gu, pG, gv, pH, pI, cs, pJ, pK, pL, A, pM, pN, pO, gw, pP, pQ int32
	var pR, gx, bc, av, ct, pS, gy, pT, pU, pV, pW, pX, cu, pY, pZ, p0 int32
	var p1, cv, d6, d7, gz, p2, p3, p4, p5, p6, p7, p8, gA, p9, qa, d8 int32
	var qb, gB, qc, qd, gC, qe, qf, qg, qh, qi, qj, qk, cw, ql, qm, qn int32
	var gD, qo, bd, qp, qq, d9, qr, qs, qt, qu, qv, ea, qw, qx, qy, be int32
	var gE, gF, qz, qA, qB, qC, qD, qE, qF, gG, qG, qH, qI, qJ, cx, eb int32
	var ec, qK, gH, qL, qM, gI, qN, qO, qP, qQ, qR, qS, qT, ed, qU, qV int32
	var qW, gJ, qX, ee, qY, qZ, cy, cz, q0, q1, cA, q2, q3, q4, gK, gL int32
	var ef, q5, eg, gM, eh, ei, ej, ek, el, em, en, q6, cB, q7, cC, q8 int32
	var q9, ra, rb, rc, bf, rd, re, rf, rg, rh, cD, cE, bg, gN, eo, ri int32
	var rj, rk, rl, rm, rn, ro, cF, rp, rq, ep, bh, rr, gO, rs, rt, cG int32
	var ru, rv, rw, bi, cH, rx, gP, ry, rz, gQ, rA, eq, rB, er, rC, rD int32
	var gR, rE, rF, rG, es, et, eu, ev, rH, rI, rJ, rK, rL, rM, bj, rN int32
	var rO, rP, rQ, rR, aw, ax, ay, az, aA, aB, aC, aD, aE, rS, gS, rT int32
	var ew, ex, rU, rV, gT, rW, ey, cI, gU, rX, rY, ez, rZ, gV, r0, r1 int32
	var gW, eA, r2, gX, X, r3, e, f, g, h, i, j, k, l, n, o int32
	var r4, r5, r6, r7, r8, r9, J, sa, sb, sc int32
	var gY, sd, se int64
	_, _, _ = jJ, lb, rE
	K = 0
	gZ = m.G1
	if gZ == 2 {
		goto I
	}
	c = l0
	cJ = l1
	eB = K
	aF = K
	eC = K
	eD = K
	aG = K
	aH = K
	y = K
	x = K
	B = K
J:
	hf = m.G1
	if hf == 2 {
		goto K
	}
	d = K
L:
	hm = m.G1
	if hm == 0 {
		goto M
	}
	bk = eB
	bl = eC
	r = eD
N:
	ho = m.G1
	if ho == 0 {
		goto O
	}
	bm = cJ
	cK = bk
P:
	hq = m.G1
	if bm != 0 {
		goto Q
	}
	eH = 1
R:
	cL = 0
	hr = m.G1
	if base.B2i32(hr == cL)|base.B2i32(d == cL) != 0 {
		goto S
	}
	eI = cL
T:
	if eI != 0 {
		goto U
	}
	cM = cK
V:
	hu = m.G1
	if hu == 0 {
		goto W
	}
	aI = bm
	eK = cM
X:
	hv = m.G1
	if hv == 0 {
		goto Y
	}
	bn = eK
	L = bl
Z:
	hx = m.G1
	if hx == 0 {
		goto aa
	}
	cP = bn
	bo = aF
ab:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 1) != 0 {
		goto ac
	}
	bp = cP
ad:
	hC = m.G1
	if hC != 0 {
		goto ae
	}
	if bp != 0 {
		eg = aI
		gM = bp
		eh = bo
		ei = L
		ej = aG
		ek = aH
		el = y
		em = x
		en = B
		goto af
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eQ = hD
ag:
	eR = bo
	Y = eQ
ah:
	hE = m.G1
	if hE == 0 {
		goto ai
	}
	bq = eR
	C = aG
	ai = aH
aj:
	hF = m.G1
	if hF == 0 {
		goto ak
	}
	aJ = aI
	br = Y
	aK = bq
	aL = ai
al:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 2) != 0 {
		goto am
	}
	cU = L
an:
	ih = m.G1
	if ih == 0 {
		goto ao
	}
	aM = br
	aN = cU
ap:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(d == 3) != 0 {
		goto aq
	}
	cV = aJ
ar:
	im = m.G1
	if im == 0 {
		aw = cV
		ax = aM
		ay = aK
		az = aN
		aA = C
		aB = aL
		aC = y
		aD = x
		aE = B
		goto d
	}
	al = cV
	e4 = aM
	cW = aK
	p = aN
	t = aL
as:
	in = m.G1
	if in == 0 {
		goto at
	}
	aO = e4
au:
	ip = m.G1
	if ip == 0 {
		goto av
	}
aw:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(d == 4) != 0 {
		goto ax
	}
	cX = aO
ay:
	it = m.G1
	if it == 0 {
		goto az
	}
aA:
	aP = cX
aB:
	iu = m.G1
	if iu == 0 {
		goto aC
	}
	bt = cW
aD:
	iw = m.G1
	if iw == 0 {
		goto aE
	}
aF:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(d == 5) != 0 {
		goto aG
	}
	c2 = aP
aH:
	i1 = m.G1
	if i1 == 0 {
		goto aI
	}
aJ:
	fa = c2
aK:
	i2 = m.G1
	if i2 == 0 {
		goto aL
	}
	G = fa
	bv = bt
	q = B
aM:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 6) != 0 {
		goto aN
	}
	S = y
aO:
	i8 = m.G1
	if i8 == 0 {
		goto aP
	}
	bw = bv
	aa = C
aQ:
	ja = m.G1
	if ja == 0 {
		goto aR
	}
	bx = al
aS:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 7) != 0 {
		goto aT
	}
aU:
	jW = m.G1
	if jW == 0 {
		X = G
		goto b
	}
	P = bx
aV:
	jX = m.G1
	if jX == 0 {
		goto aW
	}
	bD = bw
	am = x
aX:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(d == 8) != 0 {
		goto aY
	}
	dc = bD
aZ:
	j3 = m.G1
	if j3 == 0 {
		goto a0
	}
	bF = dc
	aW = aa
	D = S
	T = am
a1:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 9) != 0 {
		goto a2
	}
	bG = bF
a3:
	kb = m.G1
	if kb == 0 {
		goto a4
	}
	bJ = P
	bK = G
	bL = bG
	ac = aW
a5:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 10) != 0 {
		goto a6
	}
	bM = bJ
a7:
	kj = m.G1
	if kj != 0 {
		goto a8
	}
	bN = base.B2i32(bM <= 0)
a9:
	kk = m.G1
	if kk == 0 {
		goto ba
	}
	fj = bN
bb:
	dd = bM
	de = fj
	df = bL
	dg = T
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = m.G1
	if kl == 0 {
		goto bd
	}
	bO = dd
	U = de
	bP = df
	ad = dg
be:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 11) != 0 {
		goto bf
	}
	dh = bO
bg:
	ks = m.G1
	if ks == 0 {
		goto bh
	}
	bR = dh
	bS = bP
bi:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 12) != 0 {
		goto bj
	}
	aY = bR
bk:
	kA = m.G1
	if kA == 0 {
		goto bl
	}
	fn = bS
bm:
	fo = aY
	di = U
	dj = fn
	dk = ad
bn:
	kB = m.G1
	if kB == 0 {
		goto bo
	}
	bT = fo
bp:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 13) != 0 {
		goto bq
	}
br:
	lo = m.G1
	if lo == 0 {
		goto bs
	}
	du = bT
	a4 = di
	bZ = dj
	V = dk
q:
	lp = m.G1
	if lp == 0 {
		goto bt
	}
	ae = du
	W = t
bu:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(d == 14) != 0 {
		goto bv
	}
	af = ac
bw:
	lY = m.G1
	if lY == 0 {
		goto bx
	}
	Q = a4
	b1 = bZ
by:
	lZ = m.G1
	if lZ|b1 == 0 {
		goto bz
	}
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(d == 15) != 0 {
		goto bA
	}
	fM = D
bB:
	fN = b1
	an = fM
bC:
	mz = m.G1
	if mz == 0 {
		goto bD
	}
	ao = fN
bE:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 16) != 0 {
		goto bF
	}
	a6 = p
bG:
	m8 = m.G1
	if m8 == 0 {
		goto bH
	}
bI:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(d == 17) != 0 {
		goto bJ
	}
	dH = ae
bK:
	nc = m.G1
	if nc == 0 {
		aw = dH
		ax = Q
		ay = ao
		az = a6
		aA = af
		aB = W
		aC = an
		aD = V
		aE = q
		goto d
	}
	b7 = dH
	z = Q
	ap = ao
	a7 = a6
	u = af
	s = W
	v = an
	w = V
f:
	nd = m.G1
	if nd != 0 {
		goto bL
	}
	b8 = base.B2i32(s != 92)
bM:
	ne = m.G1
	if ne == 0 {
		goto bN
	}
	aq = b8
	b9 = a7
bO:
	ng = m.G1
	if ng == 0 {
		goto bP
	}
	ar = ap
	E = b9
bQ:
	nh = m.G1
	if ar != 0 {
		goto bR
	}
	fW = 1
bS:
	if fW != 0 {
		goto bT
	}
	ce = aq
bU:
	n2 = m.G1
	if n2 == 0 {
		goto bV
	}
	a9 = ar
bW:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 20) != 0 {
		goto bX
	}
	dW = ce
bY:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(d == 21) != 0 {
		goto bZ
	}
	cj = dW
b0:
	oK = m.G1
	if oK == 0 {
		goto b1
	}
	ck = cj
	as = a9
	at = E
r:
	oM = m.G1
	if oM != 0 {
		goto b2
	}
	cl = ck - 2
b3:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(d == 22) != 0 {
		goto b4
	}
	ba = cl
b5:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(d == 23) != 0 {
		goto b6
	}
b7:
	pp = m.G1
	if pp == 0 {
		co = ba
		au = as
		cp = at
		O = q
		goto g
	}
	d3 = ba
	d4 = as
	d5 = at
b8:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(d == 24) != 0 {
		goto b9
	}
	cn = d3
ca:
	pt = m.G1
	if pt == 0 {
		goto cb
	}
	gt = cn
cc:
	co = gt
	au = d4
	cp = d5
	O = q
g:
	pv = m.G1
	if pv == 0 {
		goto cd
	}
	cq = co
	bb = z
	cr = cp
ce:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(d == 25) != 0 {
		goto cf
	}
	ah = cq
cg:
	pF = m.G1
	if pF == 0 {
		goto ch
	}
	cs = cr
ci:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(d == 26) != 0 {
		goto cj
	}
	A = bb
ck:
	pM = m.G1
	if pM == 0 {
		goto cl
	}
	bc = A
	av = au
	ct = cs
cm:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(d == 27) != 0 {
		goto cn
	}
	bd = ct
co:
	qp = m.G1
	if qp == 0 {
		goto cp
	}
cq:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(d == 28) != 0 {
		goto cr
	}
	ee = ah
cs:
	qY = m.G1
	if qY == 0 {
		goto ct
	}
	cy = ee
	cz = bc
cu:
	q0 = m.G1
	if q0 == 0 {
		goto cv
	}
	cA = cy
cw:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(d == 29) != 0 {
		goto cx
	}
	gK = cz
cy:
	gL = cA
	ef = gK
cz:
	q5 = m.G1
	if q5 == 0 {
		goto cA
	}
	eg = gL
	gM = ef
	eh = av
	ei = bd
	ej = u
	ek = s
	el = v
	em = w
	en = O
af:
	q6 = m.G1
	if q6 != 0 {
		goto cB
	}
	cB = 0
cC:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(d == 30) != 0 {
		goto cD
	}
cE:
	rR = m.G1
	if rR == 0 {
		X = cB
		goto b
	}
	aw = eg
	ax = cB
	ay = eh
	az = ei
	aA = ej
	aB = ek
	aC = el
	aD = em
	aE = en
d:
	rS = m.G1
	if rS == 0 {
		goto cF
	}
	ey = aw
	cI = ax
	gU = az
cG:
	rX = m.G1
	if rX == 0 {
		goto cH
	}
	ez = ey
cI:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(d == 31) != 0 {
		goto cJ
	}
	gW = cI
cK:
	eA = gW
cL:
	r2 = m.G1
	if r2 == 0 {
		goto cM
	}
	gX = eA
cN:
	X = gX
b:
	r3 = m.G1
	if r3 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 44
	g3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(F)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(F)+32))
	hc = *(*int32)(unsafe.Add(a, uint32(F)+36))
	hd = *(*int32)(unsafe.Add(a, uint32(F)+40))
	he = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = g4
	cJ = he
	eB = g5
	aF = g6
	eC = g7
	eD = g8
	aG = g9
	aH = ha
	y = hc
	x = hb
	B = hd
	goto J
a:
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = o
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 4
	r9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = n
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 44
	m.StepsLeft = b
	return 0
K:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	d = hl
	goto L
M:
	hn = m.G0
	eE = hn - 80
	m.G0 = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bk = base.B2i32(eF&14 == 0)
	bl = eF
	r = eE
	goto N
O:
	if bk != 0 {
		aI = cJ
		eK = bk
		goto X
	}
	eG = 1
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+241)))
	bm = base.B2i32(hp&eG == 0)
	cK = eG
	goto P
Q:
	eH = hq
	goto R
S:
	eI = eH
	goto T
U:
	eJ = 1
	m.StepsLeft = b - 1
	hs = Fn7841(m, c, bl, eJ, 10295)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == eJ {
		e = bm
		f = cK
		g = aF
		h = bl
		i = aG
		j = aH
		k = y
		l = x
		n = B
		o = 0
		goto a
	}
	cM = hs
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	X = 63
	goto b
Y:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = base.B2i32(uint32(hw) <= uint32(eL))
	L = eL
	goto Z
aa:
	if bn != 0 {
		cN = bn
		cO = aF
		goto s
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	eM = hy & 64
	if eM != 0 {
		cN = eM
		cO = aF
		goto s
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eO = base.B2i32(uint32(eN) < 2)
	if uint32(eN) < 2 {
		eR = eO
		Y = L
		goto ah
	}
	cN = L
	cO = eO
s:
	cP = cN
	bo = cO
	goto ab
ac:
	m.StepsLeft = b - 1
	hA = Fn1369(m, c)
	a = m.M
	b = m.StepsLeft
	eP = 1
	hB = m.G1
	if hB == eP {
		e = aI
		f = cP
		g = bo
		h = L
		i = aG
		j = aH
		k = y
		l = x
		n = B
		o = eP
		goto a
	}
	bp = hA
	goto ad
ae:
	eQ = bp
	goto ag
ai:
	eS = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eS
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bq = base.B2i32(uint32(eT-9) < 4)
	C = eS
	ai = eT
	goto aj
ak:
	if bq != 0 {
		Z = bq
		R = ai
		goto e
	}
	aj = ai - 13
	switch aj {
	case 0:
		goto cP
	default:
		al = aI
		e4 = Y
		cW = aj
		p = L
		t = ai
		goto as
	case 19:
		Z = aj
		R = ai
	}
e:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	eV = hI & 48
	if eV != 0 {
		aw = eV
		ax = Y
		ay = Z
		az = L
		aA = C
		aB = R
		aC = y
		aD = x
		aE = B
		goto d
	}
	eW = 231
	eX = R - 9
	switch eX {
	case 0:
		goto cQ
	case 1:
		goto cR
	case 2:
		goto cS
	case 3:
		goto cT
	case 4:
		goto cU
	default:
		aw = eX
		ax = eW
		ay = Z
		az = L
		aA = C
		aB = R
		aC = y
		aD = x
		aE = B
		goto d
	case 23:
		ak = eW
		goto c
	}
cP:
	eU = 13
	hG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(hG) <= uint32(C) {
		Z = aj
		R = eU
		goto e
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if hH != 10 {
		Z = aj
		R = eU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y + 2
	Z = aj
	R = 10
	goto e
c:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+256))
	aJ = hJ
	br = ak
	aK = Z
	aL = R
	goto al
cT:
	ak = 205
	goto c
cU:
	ak = 229
	goto c
cS:
	ak = 237
	goto c
cQ:
	ak = 233
	goto c
cR:
	ak = 221
	goto c
am:
	eY = 0
	hL = m.G1
	if hL == 2 {
		goto cV
	}
	bs = 25299666
	cR = 34
	eZ = eY
cW:
	hT = m.G1
	if hT == 2 {
		goto cX
	}
	e0 = eY
cY:
	h0 = m.G1
	if h0 == 0 {
		goto cZ
	}
	cS = eZ
c0:
	h2 = m.G1
	e1 = 0
	if base.B2i32(h2 == e1)|base.B2i32(e0 == e1) != 0 {
		goto c1
	}
	e2 = bs
c2:
	h5 = m.G1
	if h5 == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ig = m.G1
	if ig == 1 {
		e = aJ
		f = br
		g = aK
		h = L
		i = C
		j = aL
		k = y
		l = x
		n = B
		o = 2
		goto a
	}
	cU = e3
	goto an
cV:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	bs = hQ
	cR = hR
	eZ = hS
	goto cW
c4:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = bs
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cS
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 12
	e3 = 0
	goto t
cX:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	e0 = hZ
	goto cY
cZ:
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = h1
	goto c0
c1:
	m.StepsLeft = b - 1
	h3 = Fn9585(m, cS, bs, cR, 2)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto c4
	}
	e2 = h3
	goto c2
c3:
	e3 = e2
	goto t
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = cU
	ii = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = ii
	aN = r + 48
	goto ap
aq:
	m.StepsLeft = b - 1
	ik = Fn10915(m, aJ, aM, 2, aN)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		e = aJ
		f = aM
		g = aK
		h = aN
		i = C
		j = aL
		k = y
		l = x
		n = B
		o = 3
		goto a
	}
	cV = ik
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aO = io
	goto au
av:
	if aO != 0 {
		aP = aO
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 60
	goto aw
ax:
	e5 = 1
	m.StepsLeft = b - 1
	ir = Fn5762(m, 60, e5)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == e5 {
		e = al
		f = aO
		g = cW
		h = p
		i = C
		j = t
		k = y
		l = x
		n = B
		o = 4
		goto a
	}
	cX = ir
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cX
	goto aA
aC:
	iv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bt = base.B2i32(iv < 4097)
	goto aD
aE:
	if bt != 0 {
		fa = aP
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 60
	goto aF
aG:
	iy = m.G1
	if iy == 2 {
		goto c5
	}
	bu = aP
	cZ = 60
	c0 = 1
c6:
	iG = m.G1
	iH = m.G1
	if iH == 2 {
		goto c7
	}
	e6 = 0
c8:
	if base.B2i32(iG == 0)|base.B2i32(e6 == 0) != 0 {
		goto c9
	}
	e8 = bu
da:
	iQ = m.G1
	if iQ == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i0 = m.G1
	if i0 == 1 {
		e = al
		f = aP
		g = bt
		h = p
		i = C
		j = t
		k = y
		l = x
		n = B
		o = 5
		goto a
	}
	c2 = e9
	goto aH
c5:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 12
	iC = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(cY)))
	iE = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	bu = iD
	cZ = iE
	c0 = iF
	goto c6
dc:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = e7
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bu
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = c0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 12
	e9 = 0
	goto u
c7:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	e6 = iN
	goto c8
c9:
	e7 = 0
	m.StepsLeft = b - 1
	iO = Fn5861(m, bu, cZ, c0, e7)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto dc
	}
	e8 = iO
	goto da
db:
	e9 = e8
	goto u
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = c2
	goto aJ
aL:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	G = 0
	bv = i3
	q = i4
	goto aM
aN:
	m.StepsLeft = b - 1
	i6 = Fn4668(m, p, bv, q)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		e = al
		f = G
		g = bv
		h = p
		i = C
		j = t
		k = y
		l = x
		n = q
		o = 6
		goto a
	}
	S = i6
	goto aO
aP:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bw = base.B2i32(0 < S)
	aa = i9
	goto aQ
aR:
	if bw != 0 {
		P = al
		goto aV
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = jb
	bx = r + 32
	goto aS
aT:
	c3 = 0
	jd = m.G1
	if jd == 2 {
		goto dd
	}
	by = c
	bz = 25353559
	aR = bx
	fb = c3
	c4 = c3
de:
	jn = m.G1
	if jn == 2 {
		goto df
	}
	bA = c3
dg:
	ju = m.G1
	if ju == 0 {
		goto dh
	}
	aS = fb
di:
	jw = m.G1
	fc = 0
	if base.B2i32(jw == fc)|base.B2i32(bA == fc) != 0 {
		goto dj
	}
	bB = bz
dk:
	jz = m.G1
	if jz == 0 {
		goto dl
	}
	aT = aR
	bC = c4
dm:
	jC = m.G1
	if aT != 0 {
		goto dn
	}
	fd = 1
do:
	if fd != 0 {
		goto dp
	}
	c7 = aT
dq:
	jH = m.G1
	if jH == 0 {
		goto dr
	}
ds:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(bA == 2) != 0 {
		goto dt
	}
du:
	jL = m.G1
	if jL == 0 {
		goto dv
	}
v:
	jV = m.G1
	if jV == 1 {
		e = bx
		f = G
		g = bw
		h = p
		i = aa
		j = t
		k = S
		l = x
		n = q
		o = 7
		goto a
	}
	goto aU
dd:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 20
	jh = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jj = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	by = ji
	bz = jm
	aR = jj
	fb = jk
	c4 = jl
	goto de
h:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = db
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = by
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = da
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 20
	goto v
df:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	bA = jt
	goto dg
dh:
	jv = m.G0
	c5 = jv - 16
	m.G0 = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = aR
	aS = c5
	goto di
dj:
	m.StepsLeft = b - 1
	jx = Fn9446(m, bz, aR)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		c8 = bz
		c9 = aR
		da = c4
		db = 0
		goto h
	}
	bB = jx
	goto dk
dl:
	m.StepsLeft = b - 1
	jA = Fn1378(m, by)
	a = m.M
	b = m.StepsLeft
	jB = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = jB
	bC = jA
	goto dm
dn:
	fd = jC
	goto do
dp:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(bA == 1) != 0 {
		goto dw
	}
	c6 = aT
dx:
	jG = m.G1
	if jG == 0 {
		goto dy
	}
dz:
	c7 = c6
	goto dq
dw:
	m.StepsLeft = b - 1
	jE = Fn10027(m, 25213448, 13)
	a = m.M
	b = m.StepsLeft
	fe = 1
	jF = m.G1
	if jF == fe {
		c8 = bB
		c9 = aT
		da = bC
		db = fe
		goto h
	}
	c6 = jE
	goto dx
dy:
	*(*int32)(unsafe.Add(a, _consts[2])) = c6
	goto dz
dr:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bB
	goto ds
dt:
	ff = 1
	m.StepsLeft = b - 1
	jJ = Fn10915(m, bC, c7, ff, aS)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == ff {
		c8 = bB
		c9 = c7
		da = bC
		db = 2
		goto h
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1329(m, by)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + 16
	goto v
aW:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	jZ = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	bD = jZ
	am = jY
	goto aX
aY:
	m.StepsLeft = b - 1
	j1 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, am, 13, aa)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e = P
		f = G
		g = bD
		h = p
		i = aa
		j = t
		k = S
		l = am
		n = q
		o = 8
		goto a
	}
	dc = j1
	goto aZ
a0:
	if dc != 0 {
		goto w
	}
	bE = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if bE == 95 {
		goto w
	}
	j4 = base.B2i32(0 <= bE)
	if 0 <= bE {
		b7 = P
		z = G
		ap = j4
		a7 = p
		u = bE
		s = t
		v = S
		w = am
		goto f
	}
w:
	aV = p + S
	fg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j5 = base.B2i32(uint32(fg) <= uint32(aV))
	if uint32(fg) <= uint32(aV) {
		b7 = P
		z = G
		ap = j5
		a7 = p
		u = aV
		s = t
		v = S
		w = am
		goto f
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+156))
	j7 = *(*int32)(unsafe.Add(a, uint32(fh)+48))
	bF = j7
	aW = aV
	D = fh
	T = j6
	goto a1
a2:
	m.StepsLeft = b - 1
	j9 = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, T, 13, D)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		e = P
		f = G
		g = bF
		h = p
		i = aW
		j = t
		k = D
		l = T
		n = q
		o = 9
		goto a
	}
	bG = j9
	goto a3
a4:
	if bG != 0 {
		bH = bG
		bI = aW
		goto x
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	kc = base.B2i32(ab == 95)
	if ab == 95 {
		bH = kc
		bI = ab
		goto x
	}
	fi = base.B2i32(0 <= ab)
	if 0 <= ab {
		b7 = P
		z = G
		ap = fi
		a7 = p
		u = ab
		s = t
		v = D
		w = T
		goto f
	}
	bH = fi
	bI = ab
x:
	kd = base.B2i32(P == 0)
	if P == 0 {
		aw = kd
		ax = G
		ay = bH
		az = p
		aA = bI
		aB = t
		aC = D
		aD = T
		aE = q
		goto d
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bJ = kf
	bK = ke
	bL = bH
	ac = bI
	goto a5
a6:
	m.StepsLeft = b - 1
	kh = Fn4668(m, p, bK, bJ)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		e = bJ
		f = bK
		g = bL
		h = p
		i = ac
		j = t
		k = D
		l = T
		n = q
		o = 10
		goto a
	}
	bM = kh
	goto a7
a8:
	bN = bK
	goto a9
ba:
	if bN != 0 {
		fo = bM
		di = bN
		dj = bL
		dk = T
		goto bn
	}
	fj = p
	goto bb
bd:
	aX = dd + de
	fk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	km = base.B2i32(uint32(fk) <= uint32(aX))
	if uint32(fk) <= uint32(aX) {
		du = km
		a4 = aX
		bZ = df
		V = dg
		goto q
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ko = *(*int32)(unsafe.Add(a, uint32(fl)+48))
	bO = fl
	U = aX
	bP = ko
	ad = kn
	goto be
bf:
	m.StepsLeft = b - 1
	kq = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, ad, 13, bO)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		e = bO
		f = U
		g = bP
		h = p
		i = ac
		j = t
		k = D
		l = ad
		n = q
		o = 11
		goto a
	}
	dh = kq
	goto bg
bh:
	if dh != 0 {
		goto y
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	kt = base.B2i32(bQ == 95)
	if bQ == 95 {
		goto y
	}
	ku = base.B2i32(0 <= bQ)
	if 0 <= bQ {
		du = ku
		a4 = U
		bZ = kt
		V = ad
		goto q
	}
y:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bR = kw
	bS = kv
	goto bi
bj:
	m.StepsLeft = b - 1
	ky = Fn4668(m, U, bS, bR)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		e = bR
		f = U
		g = bS
		h = p
		i = ac
		j = t
		k = D
		l = ad
		n = q
		o = 12
		goto a
	}
	aY = ky
	goto bk
bl:
	fm = base.B2i32(0 < aY)
	if 0 < aY {
		dd = aY
		de = U
		df = fm
		dg = ad
		goto bc
	}
	fn = fm
	goto bm
bo:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+156))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = kD
	bT = r + 16
	goto bp
bq:
	dl = 0
	kF = m.G1
	if kF == 2 {
		goto dA
	}
	bU = c
	bV = 25353559
	a0 = bT
	fp = dl
	dm = dl
dB:
	kP = m.G1
	if kP == 2 {
		goto dC
	}
	bW = dl
dD:
	kW = m.G1
	if kW == 0 {
		goto dE
	}
	a1 = fp
dF:
	kY = m.G1
	fq = 0
	if base.B2i32(kY == fq)|base.B2i32(bW == fq) != 0 {
		goto dG
	}
	bX = bV
dH:
	k1 = m.G1
	if k1 == 0 {
		goto dI
	}
	a2 = a0
	bY = dm
dJ:
	k4 = m.G1
	if a2 != 0 {
		goto dK
	}
	fr = 1
dL:
	if fr != 0 {
		goto dM
	}
	dp = a2
dN:
	k9 = m.G1
	if k9 == 0 {
		goto dO
	}
dP:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(bW == 2) != 0 {
		goto dQ
	}
dR:
	ld = m.G1
	if ld == 0 {
		goto dS
	}
z:
	ln = m.G1
	if ln == 1 {
		e = bT
		f = di
		g = dj
		h = p
		i = ac
		j = t
		k = D
		l = dk
		n = q
		o = 13
		goto a
	}
	goto br
dA:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 20
	kJ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	kL = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	bU = kK
	bV = kO
	a0 = kL
	fp = kM
	dm = kN
	goto dB
i:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = dt
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bU
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = ds
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 20
	goto z
dC:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	bW = kV
	goto dD
dE:
	kX = m.G0
	dn = kX - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = a0
	a1 = dn
	goto dF
dG:
	m.StepsLeft = b - 1
	kZ = Fn9446(m, bV, a0)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		dq = bV
		dr = a0
		ds = dm
		dt = 0
		goto i
	}
	bX = kZ
	goto dH
dI:
	m.StepsLeft = b - 1
	k2 = Fn1378(m, bU)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = k3
	bY = k2
	goto dJ
dK:
	fr = k4
	goto dL
dM:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(bW == 1) != 0 {
		goto dT
	}
	do = a2
dU:
	k8 = m.G1
	if k8 == 0 {
		goto dV
	}
dW:
	dp = do
	goto dN
dT:
	m.StepsLeft = b - 1
	k6 = Fn10027(m, 25213448, 13)
	a = m.M
	b = m.StepsLeft
	fs = 1
	k7 = m.G1
	if k7 == fs {
		dq = bX
		dr = a2
		ds = bY
		dt = fs
		goto i
	}
	do = k6
	goto dU
dV:
	*(*int32)(unsafe.Add(a, _consts[2])) = do
	goto dW
dO:
	*(*int32)(unsafe.Add(a, uint32(a1))) = bX
	goto dP
dQ:
	ft = 1
	m.StepsLeft = b - 1
	lb = Fn10915(m, bY, dp, ft, a1)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == ft {
		dq = bX
		dr = dp
		ds = bY
		dt = 2
		goto i
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn1329(m, bU)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + 16
	goto z
bs:
	X = -1
	goto b
bt:
	lq = *(*int32)(unsafe.Add(a, uint32(c)+256))
	lr = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = lr
	W = lq
	goto bu
bv:
	fu = 0
	lt = m.G1
	if lt == 2 {
		goto dX
	}
	b0 = 25370207
	dw = 91
	fv = fu
dY:
	lB = m.G1
	if lB == 2 {
		goto dZ
	}
	fw = fu
d0:
	lI = m.G1
	if lI == 0 {
		goto d1
	}
	dx = fv
d2:
	lK = m.G1
	fx = 0
	if base.B2i32(lK == fx)|base.B2i32(fw == fx) != 0 {
		goto d3
	}
	fy = b0
d4:
	lN = m.G1
	if lN == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lX = m.G1
	if lX == 1 {
		e = ae
		f = a4
		g = bZ
		h = p
		i = ac
		j = W
		k = D
		l = V
		n = q
		o = 14
		goto a
	}
	af = fz
	goto bw
dX:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 12
	lx = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(dv)))
	lz = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	b0 = ly
	dw = lz
	fv = lA
	goto dY
d6:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = 0
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = b0
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = dx
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 12
	fz = 0
	goto A
dZ:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	fw = lH
	goto d0
d1:
	lJ = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = lJ
	goto d2
d3:
	m.StepsLeft = b - 1
	lL = Fn9585(m, dx, b0, dw, 2)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		goto d6
	}
	fy = lL
	goto d4
d5:
	fz = fy
	goto A
bx:
	fA = a4 - p
	Q = fA
	b1 = base.B2i32(fA+1073741824 < 0)
	goto by
bz:
	fB = 1
	fC = Q << (uint(fB) % 32)
	fN = fC
	an = fC | fB
	goto bC
bA:
	dz = 0
	l3 = m.G1
	if l3 == 2 {
		goto d7
	}
	a5 = Q
	fD = dz
	fE = dz
d8:
	mb = m.G1
	if mb == 2 {
		goto d9
	}
	fF = dz
ea:
	mi = m.G1
	if mi == 0 {
		goto eb
	}
	b2 = fD
	b3 = fE
ec:
	mk = m.G1
	fH = 0
	if base.B2i32(mk == fH)|base.B2i32(fF == fH) != 0 {
		goto ed
	}
	ag = b2
ee:
	mn = m.G1
	if mn == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	my = m.G1
	if my == 1 {
		e = ae
		f = Q
		g = b1
		h = p
		i = af
		j = W
		k = D
		l = V
		n = q
		o = 15
		goto a
	}
	fM = fL
	goto bB
d7:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 12
	l7 = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = *(*int32)(unsafe.Add(a, uint32(dA)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	ma = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	a5 = l8
	fD = l9
	fE = ma
	goto d8
eg:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = 0
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = a5
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = b3
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 12
	fL = 0
	goto B
d9:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	fF = mh
	goto ea
eb:
	fG = a5 >> 31
	mj = *(*int32)(unsafe.Add(a, _consts[3]))
	b2 = mj
	b3 = fG ^ a5 - fG
	goto ec
ed:
	dB = 1
	m.StepsLeft = b - 1
	ml = Fn4236(m, b2, dB, dB)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == dB {
		goto eg
	}
	ag = ml
	goto ee
ef:
	dC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dC&16384 != 0 {
		goto eh
	}
	mo = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = b3
	fJ = dC
	fK = 1
ei:
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = fK
	if a5 < 0 {
		goto ej
	}
ek:
	fL = ag
	goto B
eh:
	fI = dC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ag))) = fI
	fJ = fI
	fK = b3
	goto ei
ej:
	*(*int32)(unsafe.Add(a, uint32(ag))) = fJ & -8193
	goto ek
bD:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ao = mA
	goto bE
bF:
	fO = 0
	mC = m.G1
	if mC == 2 {
		goto el
	}
	b5 = p
	dE = Q
	dF = ao
	fP = fO
em:
	mL = m.G1
	if mL == 2 {
		goto en
	}
	fQ = fO
eo:
	mS = m.G1
	if mS == 0 {
		goto ep
	}
	dG = fP
eq:
	mU = m.G1
	fR = 0
	if base.B2i32(mU == fR)|base.B2i32(fQ == fR) != 0 {
		goto er
	}
	fS = b5
es:
	mX = m.G1
	if mX == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m7 = m.G1
	if m7 == 1 {
		e = ae
		f = Q
		g = ao
		h = p
		i = af
		j = W
		k = an
		l = V
		n = q
		o = 16
		goto a
	}
	a6 = fT
	goto bG
el:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 16
	mG = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(b4)))
	mI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = mH
	dE = mI
	dF = mJ
	fP = mK
	goto em
eu:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = 0
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dG
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 16
	fT = 0
	goto C
en:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	fQ = mR
	goto eo
ep:
	mT = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = mT
	goto eq
er:
	m.StepsLeft = b - 1
	mV = Fn9554(m, dG, b5, dE, dF)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto eu
	}
	fS = mV
	goto es
et:
	fT = fS
	goto C
bH:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	goto bI
bJ:
	m.StepsLeft = b - 1
	na = Fn10915(m, W, ae, 3, r)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		e = ae
		f = Q
		g = ao
		h = a6
		i = af
		j = W
		k = an
		l = V
		n = q
		o = 17
		goto a
	}
	dH = na
	goto bK
bL:
	b8 = b7
	goto bM
bN:
	if b8 != 0 {
		d3 = b8
		d4 = ap
		d5 = a7
		goto b8
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aq = fU
	b9 = base.B2i32(uint32(nf) <= uint32(fU))
	goto bO
bP:
	if b9 != 0 {
		ck = aq
		as = ap
		at = b9
		goto r
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ar = base.B2i32(fV != 117)
	E = fV
	goto bQ
bR:
	fW = nh
	goto bS
bT:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(d == 18) != 0 {
		goto ev
	}
	f7 = aq
ew:
	nW = m.G1
	if nW == 0 {
		goto ex
	}
	a8 = f7
ey:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(d == 19) != 0 {
		goto ez
	}
eA:
	n0 = m.G1
	if n0 == 0 {
		goto eB
	}
	ce = a8
	goto bU
ev:
	dI = 0
	nj = m.G1
	if nj == 2 {
		goto eC
	}
	H = c
	fX = dI
	fY = dI
eD:
	nr = m.G1
	if nr == 2 {
		goto eE
	}
	fZ = dI
eF:
	ny = m.G1
	if ny == 0 {
		goto eG
	}
	ca = fX
	dK = fY
eH:
	nA = m.G1
	if nA == 0 {
		goto eI
	}
	cb = dK
eJ:
	nD = m.G1
	f2 = 0
	if base.B2i32(nD == f2)|base.B2i32(fZ == f2) != 0 {
		goto eK
	}
	dL = ca
eL:
	nG = m.G1
	if nG == 0 {
		goto eM
	}
	f3 = dL
eN:
	cc = f3
	f4 = cb
eO:
	nI = m.G1
	if nI == 0 {
		goto eP
	}
	f6 = f4
eQ:
	cd = f6
j:
	nL = m.G1
	if nL == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	nV = m.G1
	if nV == 1 {
		e = aq
		f = z
		g = ar
		h = E
		i = u
		j = s
		k = v
		l = w
		n = q
		o = 18
		goto a
	}
	f7 = dO
	goto ew
eC:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 12
	nn = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(dJ)))
	np = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	H = no
	fX = nq
	fY = np
	goto eD
eS:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = 0
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = H
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = ca
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 12
	dO = 0
	goto k
eE:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 4
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	fZ = nx
	goto eF
eG:
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	nz = *(*int32)(unsafe.Add(a, uint32(H)+44))
	ca = f0
	dK = base.B2i32(uint32(nz) <= uint32(f0))
	goto eH
eI:
	if dK != 0 {
		goto D
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+240)))
	if nB&64 != 0 {
		goto D
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+32))
	nC = base.B2i32(uint32(f1) < 2)
	if uint32(f1) < 2 {
		cc = ca
		f4 = nC
		goto eO
	}
D:
	cb = -1
	goto eJ
eK:
	m.StepsLeft = b - 1
	nE = Fn1369(m, H)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		goto eS
	}
	dL = nE
	goto eL
eM:
	if dL != 0 {
		cd = cb
		goto j
	}
	nH = *(*int32)(unsafe.Add(a, uint32(H)+40))
	f3 = nH
	goto eN
eP:
	dM = cc + 1
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = dM
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if f5 != 13 {
		cd = f5
		goto j
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if uint32(nJ) <= uint32(dM) {
		goto eT
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if nK != 10 {
		cd = 13
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = cc + 2
	f6 = 10
	goto eQ
eT:
	dO = 13
	goto k
eR:
	dO = cd
	goto k
ex:
	nX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = nX
	a8 = r + 76
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn1405(m, c, a8, -1, 0)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		e = a8
		f = z
		g = ar
		h = E
		i = u
		j = s
		k = v
		l = w
		n = q
		o = 19
		goto a
	}
	goto eA
eB:
	n1 = *(*int32)(unsafe.Add(a, uint32(r)+76))
	co = a8
	au = ar
	cp = E
	O = n1
	goto g
bV:
	f8 = base.B2i32(0 <= base.I32_extend8_s(E))
	if 0 <= base.I32_extend8_s(E) {
		ck = ce
		as = f8
		at = E
		goto r
	}
	a9 = f8
	goto bW
bX:
	dP = 0
	n4 = m.G1
	if n4 == 2 {
		goto eU
	}
	I = c
	f9 = dP
	ga = dP
eV:
	oc = m.G1
	if oc == 2 {
		goto eW
	}
	gb = dP
eX:
	oj = m.G1
	if oj == 0 {
		goto eY
	}
	cf = f9
	dR = ga
eZ:
	ol = m.G1
	if ol == 0 {
		goto e0
	}
	cg = dR
e1:
	oo = m.G1
	ge = 0
	if base.B2i32(oo == ge)|base.B2i32(gb == ge) != 0 {
		goto e2
	}
	dS = cf
e3:
	or = m.G1
	if or == 0 {
		goto e4
	}
	gf = dS
e5:
	ch = gf
	gg = cg
e6:
	ot = m.G1
	if ot == 0 {
		goto e7
	}
	gi = gg
e8:
	ci = gi
l:
	ow = m.G1
	if ow == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	oG = m.G1
	if oG == 1 {
		e = ce
		f = z
		g = a9
		h = E
		i = u
		j = s
		k = v
		l = w
		n = q
		o = 20
		goto a
	}
	dW = dV
	goto bY
eU:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 12
	n8 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	oa = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	I = n9
	f9 = ob
	ga = oa
	goto eV
fa:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = 0
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 4
	oC = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = I
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = cf
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 12
	dV = 0
	goto m
eW:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 4
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	gb = oi
	goto eX
eY:
	gc = *(*int32)(unsafe.Add(a, uint32(I)+40))
	ok = *(*int32)(unsafe.Add(a, uint32(I)+44))
	cf = gc
	dR = base.B2i32(uint32(ok) <= uint32(gc))
	goto eZ
e0:
	if dR != 0 {
		goto E
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(I)+240)))
	if om&64 != 0 {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, uint32(I)+32))
	on = base.B2i32(uint32(gd) < 2)
	if uint32(gd) < 2 {
		ch = cf
		gg = on
		goto e6
	}
E:
	cg = -1
	goto e1
e2:
	m.StepsLeft = b - 1
	op = Fn1369(m, I)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		goto fa
	}
	dS = op
	goto e3
e4:
	if dS != 0 {
		ci = cg
		goto l
	}
	os = *(*int32)(unsafe.Add(a, uint32(I)+40))
	gf = os
	goto e5
e7:
	dT = ch + 1
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = dT
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if gh != 13 {
		ci = gh
		goto l
	}
	ou = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if uint32(ou) <= uint32(dT) {
		goto fb
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if ov != 10 {
		ci = 13
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = ch + 2
	gi = 10
	goto e8
fb:
	dV = 13
	goto m
e9:
	dV = ci
	goto m
bZ:
	m.StepsLeft = b - 1
	oI = Fn1406(m, c, E)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		e = dW
		f = z
		g = a9
		h = E
		i = u
		j = s
		k = v
		l = w
		n = q
		o = 21
		goto a
	}
	cj = oI
	goto b0
b1:
	oL = base.B2i32(cj != -1)
	if cj != -1 {
		co = oL
		au = a9
		cp = E
		O = q
		goto g
	}
	X = z
	goto b
b2:
	cl = ck
	goto b3
b4:
	m.StepsLeft = b - 1
	oO = Fn1407(m, c, 0, cl)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		e = cl
		f = z
		g = as
		h = at
		i = u
		j = s
		k = v
		l = w
		n = q
		o = 22
		goto a
	}
	ba = oO
	goto b5
b6:
	gj = 0
	oR = m.G1
	if oR == 2 {
		goto fc
	}
	N = c
	dY = ba
	gk = gj
fd:
	oZ = m.G1
	if oZ == 2 {
		goto fe
	}
	gl = gj
ff:
	o6 = m.G1
	if o6 == 0 {
		goto fg
	}
	dZ = dY
	d0 = gk
fh:
	o9 = m.G1
	if o9 == 0 {
		goto fi
	}
	cm = dZ
	d1 = d0
fj:
	pb = m.G1
	gq = 0
	if base.B2i32(pb == gq)|base.B2i32(gl == gq) != 0 {
		goto fk
	}
	gs = cm
fl:
	pe = m.G1
	if pe == 0 {
		goto fm
	}
n:
	po = m.G1
	if po == 1 {
		e = ba
		f = z
		g = as
		h = at
		i = u
		j = s
		k = v
		l = w
		n = q
		o = 23
		goto a
	}
	goto b7
fc:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 12
	oV = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(oV)))
	oW = *(*int32)(unsafe.Add(a, uint32(dX)))
	oX = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	N = oW
	dY = oX
	gk = oY
	goto fd
fn:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = N
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = d1
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 12
	goto n
fe:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	gl = o5
	goto ff
fg:
	gm = *(*int32)(unsafe.Add(a, uint32(N)+104))
	*(*int32)(unsafe.Add(a, uint32(N)+104)) = gm + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(N)+124))
	*(*uint8)(unsafe.Add(a, uint32(o7+gm))) = uint8(dY)
	gn = *(*int32)(unsafe.Add(a, uint32(N)+108))
	o8 = *(*int32)(unsafe.Add(a, uint32(N)+104))
	dZ = gn
	d0 = base.B2i32(o8 < gn)
	goto fh
fi:
	if d0 != 0 {
		goto n
	}
	gp = dZ << 1
	*(*int32)(unsafe.Add(a, uint32(N)+108)) = gp
	pa = *(*int32)(unsafe.Add(a, uint32(N)+124))
	cm = gp
	d1 = pa
	goto fj
fk:
	gr = 1
	m.StepsLeft = b - 1
	pc = Fn5862(m, d1, cm, gr)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == gr {
		goto fn
	}
	gs = pc
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(N)+124)) = gs
	goto n
b9:
	m.StepsLeft = b - 1
	pr = Fn1406(m, c, s)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		e = d3
		f = z
		g = d4
		h = d5
		i = u
		j = s
		k = v
		l = w
		n = q
		o = 24
		goto a
	}
	cn = pr
	goto ca
cb:
	pu = base.B2i32(cn == -1)
	if cn == -1 {
		X = z
		goto b
	}
	gt = pu
	goto cc
cd:
	pw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	px = *(*int32)(unsafe.Add(a, uint32(c)+124))
	py = 0
	*(*uint8)(unsafe.Add(a, uint32(pw+px))) = uint8(py)
	pz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	pA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pB = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cq = pB
	bb = pz
	cr = pA
	goto ce
cf:
	m.StepsLeft = b - 1
	pD = Fn1387(m, bb, cr, O, 0, cq)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		e = cq
		f = bb
		g = au
		h = cr
		i = u
		j = s
		k = v
		l = w
		n = O
		o = 25
		goto a
	}
	ah = pD
	goto cg
ch:
	gu = *(*int32)(unsafe.Add(a, uint32(c+144)))
	*(*int32)(unsafe.Add(a, uint32(r+68))) = gu
	*(*int32)(unsafe.Add(a, uint32(r+60))) = gu
	pG = *(*int32)(unsafe.Add(a, uint32(c+40)))
	gv = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(r+72))) = pG - gv
	pH = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(r+64))) = pH - gv
	pI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	cs = pI
	goto ci
cj:
	m.StepsLeft = b - 1
	pK = Fn7443(m, cs, 63, 28, 4)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		e = ah
		f = bb
		g = au
		h = cs
		i = u
		j = s
		k = v
		l = w
		n = O
		o = 26
		goto a
	}
	A = pK
	goto ck
cl:
	gY = 0
	*(*int64)(unsafe.Add(a, uint32(A+4))) = gY
	*(*int64)(unsafe.Add(a, uint32(A+12))) = gY
	*(*int32)(unsafe.Add(a, uint32(A+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = 16128
	sd = *(*int64)(unsafe.Add(a, uint32(r)+68))
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(r)+60))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = se
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ah
	pN = *(*int32)(unsafe.Add(a, uint32(A)))
	pO = *(*int32)(unsafe.Add(a, uint32(r)+60))
	*(*int32)(unsafe.Add(a, uint32(A))) = pN&32767 | pO<<15
	gw = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = gw + 1
	pP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = A
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	pR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bc = gx
	av = pR - gx
	ct = pQ
	goto cm
cn:
	gy = 0
	pT = m.G1
	if pT == 2 {
		goto fo
	}
	cv = bc
	d6 = av
	d7 = ct
	gz = gy
fp:
	p2 = m.G1
	if p2 == 2 {
		goto fq
	}
	gA = gy
fr:
	p9 = m.G1
	if p9 == 0 {
		goto fs
	}
	d8 = gz
ft:
	qb = m.G1
	gB = 0
	if base.B2i32(qb == gB)|base.B2i32(gA == gB) != 0 {
		goto fu
	}
	gC = cv
fv:
	qe = m.G1
	if qe == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qo = m.G1
	if qo == 1 {
		e = ah
		f = bc
		g = av
		h = ct
		i = u
		j = s
		k = v
		l = w
		n = O
		o = 27
		goto a
	}
	bd = gD
	goto co
fo:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 16
	pX = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = *(*int32)(unsafe.Add(a, uint32(cu)))
	pZ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	p1 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = pY
	d6 = pZ
	d7 = p0
	gz = p1
	goto fp
fx:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = 0
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = d8
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 16
	gD = 0
	goto F
fq:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	gA = p8
	goto fr
fs:
	qa = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = qa
	goto ft
fu:
	m.StepsLeft = b - 1
	qc = Fn9554(m, d8, cv, d6, d7)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		goto fx
	}
	gC = qc
	goto fv
fw:
	gD = gC
	goto F
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = bd
	goto cq
cr:
	d9 = 0
	qr = m.G1
	if qr == 2 {
		goto fy
	}
	be = ah
	gE = d9
	gF = d9
fz:
	qz = m.G1
	if qz == 2 {
		goto fA
	}
	gG = d9
fB:
	qG = m.G1
	if qG == 0 {
		goto fC
	}
	cx = be
	eb = gE
	ec = gF
fD:
	qK = m.G1
	gH = 0
	if base.B2i32(qK == gH)|base.B2i32(gG == gH) != 0 {
		goto fE
	}
	gI = cx
fF:
	qN = m.G1
	if qN == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	qX = m.G1
	if qX == 1 {
		e = ah
		f = bc
		g = av
		h = bd
		i = u
		j = s
		k = v
		l = w
		n = O
		o = 28
		goto a
	}
	ee = gJ
	goto cs
fy:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 12
	qv = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(qv)))
	qw = *(*int32)(unsafe.Add(a, uint32(ea)))
	qx = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	be = qw
	gE = qy
	gF = qx
	goto fz
fH:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = 0
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = cx
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = eb
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 12
	gJ = 0
	goto G
fA:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 4
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	gG = qF
	goto fB
fC:
	qH = *(*int32)(unsafe.Add(a, uint32(be+12)))
	qI = *(*int32)(unsafe.Add(a, uint32(be+8)))
	qJ = *(*int32)(unsafe.Add(a, uint32(be+4)))
	cx = qJ
	eb = qI
	ec = qH
	goto fD
fE:
	m.StepsLeft = b - 1
	qL = Fn9579(m, ec, eb, cx)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		goto fH
	}
	gI = qL
	goto fF
fG:
	gJ = gI
	goto G
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ee
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+241)))
	cy = base.B2i32(qZ&1 == 0)
	cz = 2
	goto cu
cv:
	if cy != 0 {
		gL = cy
		ef = cz
		goto cz
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cA = q1
	goto cw
cx:
	m.StepsLeft = b - 1
	q3 = Fn7841(m, c, cA, 2, 10355)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		e = cA
		f = cz
		g = av
		h = bd
		i = u
		j = s
		k = v
		l = w
		n = O
		o = 29
		goto a
	}
	gK = q3
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ef
	X = 318
	goto b
cB:
	cB = gM
	goto cC
cD:
	cC = 0
	q8 = m.G1
	if q8 == 2 {
		goto fI
	}
	cD = c
	cE = 25171629
	bg = cC
	gN = cC
	eo = cC
fJ:
	ri = m.G1
	if ri == 2 {
		goto fK
	}
	cF = cC
fL:
	rp = m.G1
	if rp == 0 {
		goto fM
	}
	bh = gN
fN:
	rr = m.G1
	gO = 0
	if base.B2i32(rr == gO)|base.B2i32(cF == gO) != 0 {
		goto fO
	}
	cG = cE
fP:
	ru = m.G1
	if ru == 0 {
		goto fQ
	}
	bi = bg
	cH = eo
fR:
	rx = m.G1
	if bi != 0 {
		goto fS
	}
	gP = 1
fT:
	if gP != 0 {
		goto fU
	}
	er = bi
fV:
	rC = m.G1
	if rC == 0 {
		goto fW
	}
fX:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(cF == 2) != 0 {
		goto fY
	}
fZ:
	rG = m.G1
	if rG == 0 {
		goto f0
	}
H:
	rQ = m.G1
	if rQ == 1 {
		e = eg
		f = cB
		g = eh
		h = ei
		i = ej
		j = ek
		k = el
		l = em
		n = en
		o = 30
		goto a
	}
	goto cE
fI:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 20
	rc = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(rc)))
	rd = *(*int32)(unsafe.Add(a, uint32(bf)))
	re = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	rf = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	rg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	rh = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cD = rd
	cE = rh
	bg = re
	gN = rf
	eo = rg
	goto fJ
o:
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = ev
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 4
	rM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cD
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = eu
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 20
	goto H
fK:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 4
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	cF = ro
	goto fL
fM:
	rq = m.G0
	ep = rq - 16
	m.G0 = ep
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = bg
	bh = ep
	goto fN
fO:
	m.StepsLeft = b - 1
	rs = Fn9446(m, cE, bg)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		es = cE
		et = bg
		eu = eo
		ev = 0
		goto o
	}
	cG = rs
	goto fP
fQ:
	m.StepsLeft = b - 1
	rv = Fn1378(m, cD)
	a = m.M
	b = m.StepsLeft
	rw = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = rw
	cH = rv
	goto fR
fS:
	gP = rx
	goto fT
fU:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(cF == 1) != 0 {
		goto f1
	}
	eq = bi
f2:
	rB = m.G1
	if rB == 0 {
		goto f3
	}
f4:
	er = eq
	goto fV
f1:
	m.StepsLeft = b - 1
	rz = Fn10027(m, 25213448, 13)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	rA = m.G1
	if rA == gQ {
		es = cG
		et = bi
		eu = cH
		ev = gQ
		goto o
	}
	eq = rz
	goto f2
f3:
	*(*int32)(unsafe.Add(a, _consts[2])) = eq
	goto f4
fW:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cG
	goto fX
fY:
	gR = 1
	m.StepsLeft = b - 1
	rE = Fn10915(m, cH, er, gR, bh)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == gR {
		es = cG
		et = er
		eu = cH
		ev = 2
		goto o
	}
	goto fZ
f0:
	m.StepsLeft = b - 1
	Fn1329(m, cD)
	a = m.M
	b = m.StepsLeft
	m.G0 = bh + 16
	goto H
cF:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	rT = gS & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(rT)
	ew = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ex = ew - 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ex
	rU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(ex) <= uint32(rU) {
		goto p
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if rV != 10 {
		goto p
	}
	gT = ew - 2
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if rW != 13 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gT
p:
	ey = base.B2i32(gS&256 == 0)
	cI = 1
	gU = ew
	goto cG
cH:
	if ey != 0 {
		eA = cI
		goto cL
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ez = rY
	goto cI
cJ:
	gV = 1
	m.StepsLeft = b - 1
	r0 = Fn7841(m, c, ez, gV, 10312)
	a = m.M
	b = m.StepsLeft
	r1 = m.G1
	if r1 == gV {
		e = ez
		f = cI
		g = ay
		h = gU
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = 31
		goto a
	}
	gW = r0
	goto cK
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eA
	gX = 63
	goto cN
cO:
	m.G0 = r + 80
	m.StepsLeft = b
	return X
}
func Fn1396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, fx, fy, fz, fA, fB, O, fC, fD, fE, fF, fG, fH, fI, fJ, c int32
	var cf, v, ds, dt, du, dv, dw, fK, fL, fM, fN, fO, fP, fQ, f, fR int32
	var fS, dx, dy, fT, fU, s, ad, az, U, F, fV, bb, dz, dA, bc, bd int32
	var fW, fX, dB, dC, dD, cg, ch, ci, be, fY, dE, fZ, f0, bf, f1, f2 int32
	var dF, dG, J, f3, V, cj, f4, f5, dH, dI, f6, dJ, P, dK, f7, bg int32
	var f8, f9, dL, dM, ga, ck, cl, bh, gb, gc, dN, gd, bi, ge, gf, dO int32
	var dP, W, gg, bj, cm, X, dQ, gh, dR, dS, dT, dU, gi, dV, gj, bk int32
	var bl, cn, co, cp, gk, gl, bm, gm, dW, gn, gp, dX, dY, cq, gq, D int32
	var K, ae, r, af, gr, Y, dZ, gs, d0, d1, aA, bn, aB, gt, d2, gu int32
	var gv, gw, d3, cr, gx, gy, gz, gA, bo, bp, d4, bq, gB, d5, d6, d7 int32
	var aC, aD, aE, gC, cs, aF, ct, br, gD, d8, gE, gF, gG, gH, gI, cu int32
	var gJ, gK, gL, bs, cv, d9, gM, gN, gO, gP, gQ, gR, gS, ea, gT, gU int32
	var cw, gV, eb, ec, gW, gX, ed, gY, gZ, g0, g1, g2, g3, g4, cx, g5 int32
	var g6, g7, ee, g8, bt, g9, ha, hb, bu, bv, bw, hc, hd, he, ef, hf int32
	var d, Z, E, z, u, aa, G, hg, cy, hh, eg, hi, eh, hj, bx, aG int32
	var hk, hl, ei, ej, ek, cz, cA, by, hm, hn, ho, bz, hp, hq, el, em int32
	var Q, en, hr, aH, cB, hs, ht, bA, eo, hu, ep, eq, er, es, aI, R int32
	var aJ, H, hv, et, hw, bB, bC, hx, hy, hz, bD, hA, cC, eu, ev, ew int32
	var ex, ey, ez, ag, A, ah, bE, hB, hC, hD, eA, hE, cD, bF, bG, bH int32
	var ai, hF, eB, eC, eD, aK, bI, bJ, aL, hG, I, hH, hI, hJ, eE, hK int32
	var eF, aM, eG, eH, eI, eJ, eK, eL, aN, aO, aP, aj, L, N, hL, hM int32
	var hN, bK, ab, S, hO, hP, hQ, ak, hR, bL, hS, hT, hU, bM, hV, cE int32
	var hW, hX, hY, hZ, h0, aQ, h1, h2, h3, h4, h5, bN, bO, aR, eM, cF int32
	var h6, h7, h8, h9, ia, ib, ic, bP, id, ie, cG, aS, ig, eN, ih, ii int32
	var bQ, ij, ik, il, aT, bR, im, eO, in, io, eP, ip, cH, iq, cI, ir int32
	var is, eQ, it, iu, iv, cJ, cK, cL, cM, iw, ix, iy, iz, iA, iB, aU int32
	var iC, iD, iE, iF, iG, eR, iH, iI, iJ, bS, iK, eS, iL, iM, iN, iO int32
	var iP, bT, iQ, iR, iS, iT, bU, cN, cO, eT, iU, iV, iW, iX, iY, iZ int32
	var i0, eU, i1, i2, cP, i3, eV, i4, i5, eW, i6, i7, i8, i9, ja, jb int32
	var jc, bV, jd, je, jf, eX, jg, bW, jh, ji, jj, bX, bY, jk, eY, jl int32
	var jm, eZ, jn, jo, jp, e0, al, am, B, an, aV, jq, jr, js, jt, ao int32
	var aW, aX, bZ, aY, aZ, a0, ju, b0, jv, b1, jw, jx, jy, jz, jA, a1 int32
	var jB, jC, jD, jE, jF, b2, b3, a2, e1, cQ, jG, jH, jI, jJ, jK, jL int32
	var jM, b4, jN, jO, cR, a3, jP, e2, jQ, jR, b5, jS, jT, jU, a4, b6 int32
	var jV, e3, jW, jX, e4, jY, cS, jZ, cT, j0, j1, e5, j2, j3, j4, cU int32
	var cV, cW, cX, j5, j6, j7, j8, j9, ka, a5, kb, kc, kd, ke, kf, cY int32
	var e6, cZ, c0, b7, c1, e7, kg, c2, e8, c3, c4, b8, c5, e9, kh, c6 int32
	var c7, c8, c9, b9, da, db, ki, fa, fb, e, a6, w, y, x, g, h int32
	var kj, C, kk, kl, fc, km, kn, ap, ko, dc, kp, fd, kq, kr, aq, ks int32
	var dd, kt, fe, ku, kv, ar, kw, de, kx, ff, ky, kz, as, kA, df, kB int32
	var fg, kC, kD, at, kE, dg, kF, fh, kG, kH, au, kI, dh, kJ, fi, kK int32
	var kL, av, kM, di, kN, fj, kO, kP, aw, kQ, dj, kR, fk, kS, kT, ax int32
	var kU, kV, ca, cb, kW, kX, cc, kY, kZ, k0, fl, fm, dk, k1, fn, dl int32
	var k2, cd, k3, k4, k5, k6, k7, a7, k8, k9, la, lb, lc, ay, a8, fo int32
	var fp, fq, ld, le, lf, lg, lh, li, lj, dm, lk, ll, fr, lm, ln, a9 int32
	var ce, dn, lo, fs, lp, lq, do, lr, ls, lt, dp, dq, lu, dr, lv, lw int32
	var lx, ly, lz, ft, fu, fv, lA, lB, lC, lD, lE, lF, ba, lG, lH, lI int32
	var lJ, lK, fw, t, lL, i, j, k, l, n, o, p, q, lM, lN, lO int32
	var lP, lQ, lR, T, lS, lT, lU int32
	_, _, _ = it, j2, lv
	ac = 0
	fx = m.G1
	if fx == 2 {
		goto z
	}
	c = l0
	cf = l1
	v = l2
	ds = ac
	dt = ac
	du = ac
	dv = ac
	dw = ac
A:
	fK = m.G1
	if fK == 2 {
		goto B
	}
	f = ac
C:
	fR = m.G1
	if fR == 0 {
		goto D
	}
	s = ds
	ad = dt
	az = du
	U = dv
	F = dw
E:
	fV = m.G1
	if fV == 0 {
		goto F
	}
	bc = cf
	bd = az
G:
	fW = m.G1
	if fW == 0 {
		goto H
	}
	ci = bc
	be = bd
I:
	fY = m.G1
	dE = 0
	if base.B2i32(fY == dE)|base.B2i32(f == dE) != 0 {
		goto J
	}
	bf = ci
K:
	f1 = m.G1
	if f1 != 0 {
		goto L
	}
	if bf != 0 {
		ao = c
		aW = bf
		aX = v
		bZ = s
		aY = ad
		aZ = be
		a0 = U
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dF = f2
M:
	dG = bf
	J = dF
N:
	f3 = m.G1
	if f3 == 0 {
		goto O
	}
	P = dG
	dK = J
P:
	f7 = m.G1
	if f7 != 0 {
		goto Q
	}
	bg = base.B2i32(uint32(ad) <= uint32(s))
R:
	f8 = m.G1
	if f8 == 0 {
		goto S
	}
	cl = bg
	bh = dK
T:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	bi = cl
V:
	ge = m.G1
	if ge != 0 {
		goto W
	}
	if bi != 0 {
		D = P
		K = s
		ae = bi
		r = bh
		af = U
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dO = gf
X:
	dP = bh
	W = dO
Y:
	gg = m.G1
	if gg == 0 {
		goto Z
	}
	bk = P
	bl = s
	cn = W
	co = dP
	cp = U
aa:
	gk = m.G1
	if gk == 0 {
		goto ab
	}
	bm = bk
ac:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(f == 2) != 0 {
		goto ad
	}
	dX = bl
ae:
	dY = bm
	cq = dX
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	D = dY
	K = cq
	ae = cn
	r = co
	af = cp
d:
	gr = m.G1
	if gr == 0 {
		goto ah
	}
	aA = K
	bn = ae
	aB = af
ai:
	gt = m.G1
	if bn != 0 {
		goto aj
	}
	d2 = 1
ak:
	if d2 != 0 {
		goto al
	}
	cr = aA
am:
	gx = m.G1
	if gx == 0 {
		goto an
	}
	cs = D
	aF = cr
	ct = bn
	br = aB
ao:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
	bt = ct
aq:
	g9 = m.G1
	if g9 == 0 {
		goto ar
	}
	bu = c
	bv = cs
	bw = v
as:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	ef = bu
au:
	hf = m.G1
	if hf == 0 {
		t = aF
		goto b
	}
	d = ef
	Z = bv
	E = bw
	z = aF
	u = bt
	aa = r
	G = br
c:
	hg = m.G1
	if hg != 0 {
		goto av
	}
	cy = base.B2i32(4294967285 < uint32(u-58))
aw:
	hh = m.G1
	if hh == 0 {
		goto ax
	}
	bx = cy
	aG = aa
ay:
	hk = m.G1
	if hk == 0 {
		goto az
	}
	cA = bx
	by = G
aA:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	bz = cA
aC:
	hp = m.G1
	if hp == 0 {
		goto aD
	}
	el = aG
aE:
	em = bz
	Q = el
	en = by
aF:
	hr = m.G1
	if hr == 0 {
		goto aG
	}
	eq = em
	er = E
	es = en
aH:
	aI = eq
	R = er
	aJ = Q
	H = es
e:
	hv = m.G1
	if hv == 0 {
		goto aI
	}
	bB = aI
	bC = aJ
aJ:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 7) != 0 {
		goto aK
	}
	bD = bB
aL:
	hA = m.G1
	if hA == 0 {
		goto aM
	}
	ew = bD
	ex = u
	ey = bC
aN:
	ez = ew
	ag = R
	A = ex
	ah = ey
	bE = H
aO:
	hB = m.G1
	if hB == 0 {
		goto aP
	}
	cD = ez
	bF = ag
	bG = A
	bH = ah
	ai = bE
l:
	hF = m.G1
	if hF == 0 {
		goto aQ
	}
	eC = cD
aR:
	eD = eC
	aK = bF
	bI = bG
	bJ = bH
	aL = ai
aS:
	hG = m.G1
	if hG == 0 {
		goto aT
	}
	eI = eD
	eJ = z
	eK = bI
	eL = bJ
aU:
	aN = eI
	aO = aK
	aP = eJ
	aj = eK
	L = eL
	N = aL
f:
	hL = m.G1
	if hL == 0 {
		goto aV
	}
	bK = aN
	ab = aO
	S = aP
aW:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 8) != 0 {
		goto aX
	}
	ak = aj
aY:
	hR = m.G1
	if hR != 0 {
		goto aZ
	}
	bL = base.B2i32(0 < ak)
a0:
	hS = m.G1
	if hS == 0 {
		goto a1
	}
	bM = bL
a2:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 9) != 0 {
		goto a3
	}
a4:
	iG = m.G1
	if iG == 0 {
		t = S
		goto b
	}
	eR = bM
a5:
	iH = m.G1
	if iH == 0 {
		goto a6
	}
	bS = eR
a7:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 10) != 0 {
		goto a8
	}
	bW = ak
a9:
	jh = m.G1
	if jh == 0 {
		goto ba
	}
	bX = bS
	bY = L
bb:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(f == 11) != 0 {
		goto bc
	}
	eZ = bX
bd:
	jn = m.G1
	if jn == 0 {
		goto be
	}
	e0 = eZ
	al = ab
	am = S
	B = bW
	an = bY
	aV = N
bf:
	jq = m.G1
	if jq == 0 {
		goto bg
	}
	ao = d
	aW = e0
	aX = al
	bZ = am
	aY = B
	aZ = an
	a0 = aV
i:
	ju = m.G1
	if ju != 0 {
		goto bh
	}
	b0 = 0
bi:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(f == 12) != 0 {
		goto bj
	}
bk:
	kf = m.G1
	if kf == 0 {
		t = b0
		goto b
	}
	cY = ao
	e6 = aW
	cZ = aX
	c0 = b0
	b7 = aY
	c1 = aZ
	e7 = a0
bl:
	kg = m.G1
	if kg == 0 {
		goto bm
	}
	c2 = cY
	e8 = e6
	c3 = cZ
	c4 = c0
	b8 = b7
	c5 = c1
	e9 = e7
bn:
	kh = m.G1
	if kh == 0 {
		goto bo
	}
	c6 = c2
	c7 = e8
	c8 = c3
	c9 = c4
	b9 = b8
	da = c5
	db = e9
m:
	ki = m.G1
	if ki != 0 {
		goto bp
	}
	fa = b9
	fb = 0
bq:
	e = c6
	a6 = c8
	w = c9
	y = b9
	x = da
	g = fa
	h = fb
g:
	kj = m.G1
	if kj == 0 {
		goto br
	}
	C = a6
bs:
	kk = m.G1
	if kk == 0 {
		goto bt
	}
bu:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(f == 13) != 0 {
		goto bv
	}
	ap = w
bw:
	ko = m.G1
	if ko == 0 {
		goto bx
	}
	dc = ap
by:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(f == 14) != 0 {
		goto bz
	}
	aq = dc
bA:
	ks = m.G1
	if ks == 0 {
		goto bB
	}
	dd = aq
bC:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(f == 15) != 0 {
		goto bD
	}
	ar = dd
bE:
	kw = m.G1
	if kw == 0 {
		goto bF
	}
	de = ar
bG:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(f == 16) != 0 {
		goto bH
	}
	as = de
bI:
	kA = m.G1
	if kA == 0 {
		goto bJ
	}
	df = as
bK:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 17) != 0 {
		goto bL
	}
	at = df
bM:
	kE = m.G1
	if kE == 0 {
		goto bN
	}
	dg = at
bO:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 18) != 0 {
		goto bP
	}
	au = dg
bQ:
	kI = m.G1
	if kI == 0 {
		goto bR
	}
	dh = au
bS:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(f == 19) != 0 {
		goto bT
	}
	av = dh
bU:
	kM = m.G1
	if kM == 0 {
		goto bV
	}
	di = av
bW:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(f == 20) != 0 {
		goto bX
	}
	aw = di
bY:
	kQ = m.G1
	if kQ == 0 {
		goto bZ
	}
	dj = aw
b0:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(f == 21) != 0 {
		goto b1
	}
	ax = dj
b2:
	kU = m.G1
	if kU == 0 {
		goto b3
	}
	ca = h
	cb = ax
b4:
	kW = m.G1
	if kW == 0 {
		goto b5
	}
	cc = ca
b6:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(f == 22) != 0 {
		goto b7
	}
	fl = cb
b8:
	fm = cc
	dk = fl
b9:
	k1 = m.G1
	if k1 == 0 {
		goto ca
	}
	fn = fm
	dl = dk
cb:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 23) != 0 {
		goto cc
	}
cd:
	lK = m.G1
	if lK != 0 {
		goto ce
	}
	fw = 0
cf:
	t = fw
b:
	lL = m.G1
	if lL == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 32
	fB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(O)))
	fD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(O)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(O)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(O)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(O)+28))
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = fC
	cf = fJ
	v = fD
	ds = fE
	dt = fF
	du = fG
	dv = fH
	dw = fI
	goto A
a:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = q
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = F
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 32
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
	f = fQ
	goto C
D:
	fS = m.G0
	dx = fS - 48
	m.G0 = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	s = fU
	ad = fT
	az = dy
	U = dy & 577
	F = dx
	goto E
F:
	if U == 0 {
		goto ch
	}
	dA = az
ci:
	bc = base.B2i32(uint32(ad) <= uint32(s))
	bd = dA
	goto G
ch:
	bb = 2064
	dz = base.B2i32(az&bb != bb)
	if az&bb != bb {
		P = cf
		dK = dz
		goto P
	}
	dA = dz
	goto ci
H:
	if bc != 0 {
		cg = bc
		ch = bd
		goto n
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	dB = fX & 64
	if dB != 0 {
		cg = dB
		ch = bd
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dD = base.B2i32(uint32(dC) < 2)
	if uint32(dC) < 2 {
		dG = dD
		J = s
		goto N
	}
	cg = dD
	ch = s
n:
	ci = cg
	be = ch
	goto I
J:
	m.StepsLeft = b - 1
	fZ = Fn1369(m, c)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = c
		j = ci
		k = v
		l = s
		n = ad
		o = be
		p = U
		q = 0
		goto a
	}
	bf = fZ
	goto K
L:
	dF = be
	goto M
O:
	V = J + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f4 = base.B2i32(cj != 13)
	if cj != 13 {
		d = c
		Z = f4
		E = v
		z = s
		u = cj
		aa = J
		G = V
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dH = base.B2i32(uint32(V) < uint32(f5))
	if dH == 0 {
		goto cj
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	f6 = base.B2i32(dI != 10)
	if dI != 10 {
		d = c
		Z = f6
		E = v
		z = s
		u = 13
		aa = J
		G = V
		goto c
	}
	dJ = J + 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dJ
	d = c
	Z = dJ
	E = v
	z = s
	u = 10
	aa = J
	G = V
	goto c
cj:
	d = c
	Z = dH
	E = v
	z = s
	u = 13
	aa = J
	G = V
	goto c
Q:
	bg = ad
	goto R
S:
	if bg != 0 {
		ck = bg
		goto o
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	dL = f9 & 64
	if dL != 0 {
		ck = dL
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ga = base.B2i32(uint32(dM) < 2)
	if uint32(dM) < 2 {
		dP = ga
		W = s
		goto Y
	}
	ck = s
o:
	cl = ck
	bh = -1
	goto T
U:
	m.StepsLeft = b - 1
	gc = Fn1369(m, c)
	a = m.M
	b = m.StepsLeft
	dN = 1
	gd = m.G1
	if gd == dN {
		i = c
		j = P
		k = v
		l = s
		n = cl
		o = bh
		p = U
		q = dN
		goto a
	}
	bi = gc
	goto V
W:
	dO = bi
	goto X
Z:
	bj = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bj
	cm = 13
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X == cm {
		goto ck
	}
	dU = base.B2i32(X != 61)
	if X != 61 {
		D = P
		K = s
		ae = dU
		r = X
		af = X
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 37
	dV = 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+241)))
	bk = base.B2i32(gj&dV == 0)
	bl = dV
	cn = dU
	co = X
	cp = X
	goto aa
ck:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gh = base.B2i32(uint32(dQ) <= uint32(bj))
	if uint32(dQ) <= uint32(bj) {
		D = P
		K = s
		ae = W
		r = cm
		af = gh
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	dS = base.B2i32(dR != 10)
	if dR != 10 {
		D = P
		K = s
		ae = W
		r = cm
		af = dS
		goto d
	}
	dT = W + 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dT
	D = P
	K = s
	ae = dT
	r = 10
	af = dS
	goto d
ab:
	if bk != 0 {
		dY = bk
		cq = bl
		goto af
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bm = gl
	goto ac
ad:
	dW = 1
	m.StepsLeft = b - 1
	gn = Fn7841(m, c, bm, dW, 10447)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == dW {
		i = c
		j = bm
		k = v
		l = bl
		n = cn
		o = co
		p = cp
		q = 2
		goto a
	}
	dX = gn
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cq
	t = 326
	goto b
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if D == 0 {
		goto p
	}
	if Y&48 == 0 {
		goto p
	}
	switch r + 1 {
	case 0:
		ao = c
		aW = D
		aX = v
		bZ = K
		aY = r
		aZ = r
		a0 = Y
		goto i
	default:
		d = c
		Z = D
		E = v
		z = K
		u = r
		aa = r
		G = Y
		goto c
	case 10, 11, 12, 13, 14, 33:
	}
q:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+241)))
	d0 = 1
	if Y&384 != 0 {
		goto cl
	}
	d1 = d0
cm:
	aA = d1
	bn = base.B2i32(gs&d0 == 0)
	aB = Y
	goto ai
p:
	dZ = 115
	if r != dZ {
		goto q
	}
	if Y&4096 != 0 {
		d = c
		Z = D
		E = v
		z = K
		u = dZ
		aa = r
		G = Y
		goto c
	}
	goto q
cl:
	d1 = 16
	goto cm
aj:
	d2 = gt
	goto ak
al:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 3) != 0 {
		goto cn
	}
	d3 = aA
co:
	cr = d3
	goto am
cn:
	m.StepsLeft = b - 1
	gv = Fn7841(m, c, aB, aA, 10453)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		i = c
		j = D
		k = v
		l = aA
		n = bn
		o = r
		p = aB
		q = 3
		goto a
	}
	d3 = gv
	goto co
an:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cr
	gy = base.B2i32(r == -1)
	if r == -1 {
		aC = gy
		aD = aB
		goto h
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	gA = gz & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(gA)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = bo - 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bp
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = base.B2i32(uint32(bp) <= uint32(d4))
	if uint32(bp) <= uint32(d4) {
		aC = bo
		aD = bq
		goto h
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if gB != 10 {
		aC = bo
		aD = bq
		goto h
	}
	d5 = bo - 2
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	d7 = base.B2i32(d6 != 13)
	if d6 != 13 {
		aC = d7
		aD = bq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
	aC = d7
	aD = bq
h:
	aE = 37
	if D == 0 {
		t = aE
		goto b
	}
	if v&904 != 0 {
		t = aE
		goto b
	}
	if uint32(r-9) < 5 {
		t = aE
		goto b
	}
	gC = base.B2i32(r == 32)
	if r == 32 {
		t = aE
		goto b
	}
	cs = gC
	aF = aE
	ct = aC
	br = aD
	goto ao
ap:
	d8 = 0
	gE = m.G1
	if gE == 2 {
		goto cp
	}
	bs = 25241716
	cv = 14
	d9 = d8
cq:
	gM = m.G1
	if gM == 2 {
		goto cr
	}
	ea = d8
cs:
	gT = m.G1
	if gT == 0 {
		goto ct
	}
	cw = d9
cu:
	gV = m.G1
	eb = 0
	if base.B2i32(gV == eb)|base.B2i32(ea == eb) != 0 {
		goto cv
	}
	ed = bs
cw:
	gY = m.G1
	if gY == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g8 = m.G1
	if g8 == 1 {
		i = c
		j = cs
		k = v
		l = aF
		n = ct
		o = r
		p = br
		q = 4
		goto a
	}
	bt = ee
	goto aq
cp:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(cu)))
	gK = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	bs = gJ
	cv = gK
	d9 = gL
	goto cq
cy:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ec
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = bs
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = cw
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	ee = 0
	goto r
cr:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ea = gS
	goto cs
ct:
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = gU
	goto cu
cv:
	ec = 0
	m.StepsLeft = b - 1
	gW = Fn9585(m, cw, bs, cv, ec)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto cy
	}
	ed = gW
	goto cw
cx:
	ee = ed
	goto r
ar:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = bt
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = 9486
	hb = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = ha
	bv = hb
	bw = F + 32
	goto as
at:
	m.StepsLeft = b - 1
	hd = Fn10915(m, bu, bv, 2, bw)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		i = bu
		j = bv
		k = bw
		l = aF
		n = bt
		o = r
		p = br
		q = 5
		goto a
	}
	ef = hd
	goto au
av:
	cy = Z
	goto aw
ax:
	if cy != 0 {
		goto s
	}
	if 4294967269 < uint32(u&-33-91) {
		goto s
	}
	eg = base.B2i32(uint32(u) < 128)
	if uint32(u) < 128 {
		ez = eg
		ag = E
		A = u
		ah = 81
		bE = G
		goto aO
	}
	hi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eD = eg
	aK = E
	bI = u
	bJ = hi
	aL = G
	goto aS
s:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bx = base.B2i32(uint32(hj) <= uint32(eh))
	aG = eh
	goto ay
az:
	if bx != 0 {
		cz = bx
		goto t
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	ei = hl & 64
	if ei != 0 {
		cz = ei
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ek = base.B2i32(uint32(ej) < 2)
	if uint32(ej) < 2 {
		em = ek
		Q = aG
		en = G
		goto aF
	}
	cz = ek
t:
	cA = cz
	by = -1
	goto aA
aB:
	m.StepsLeft = b - 1
	hn = Fn1369(m, d)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		i = d
		j = cA
		k = E
		l = z
		n = u
		o = aG
		p = by
		q = 6
		goto a
	}
	bz = hn
	goto aC
aD:
	if bz != 0 {
		aI = bz
		R = E
		aJ = aG
		H = by
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	el = hq
	goto aE
aG:
	aH = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aH
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	hs = base.B2i32(cB != 13)
	if cB != 13 {
		aI = aH
		R = hs
		aJ = Q
		H = cB
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bA = base.B2i32(uint32(aH) < uint32(ht))
	if bA == 0 {
		goto cz
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	hu = base.B2i32(eo != 10)
	if eo != 10 {
		aI = hu
		R = bA
		aJ = Q
		H = 13
		goto e
	}
	ep = Q + 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ep
	eq = ep
	er = bA
	es = 10
	goto aH
cz:
	aI = aH
	R = bA
	aJ = Q
	H = 13
	goto e
aI:
	et = *(*int32)(unsafe.Add(a, uint32(d)+156))
	hw = *(*int32)(unsafe.Add(a, uint32(et)+48))
	bB = hw
	bC = et
	goto aJ
aK:
	m.StepsLeft = b - 1
	hy = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, H, 13, bC)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		i = d
		j = bB
		k = R
		l = z
		n = u
		o = bC
		p = H
		q = 7
		goto a
	}
	bD = hy
	goto aL
aM:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bD != 0 {
		cD = bD
		bF = R
		bG = u
		bH = cC
		ai = H
		goto l
	}
	eu = int32(*(*int8)(unsafe.Add(a, uint32(cC-1))))
	ev = base.B2i32(eu < 0)
	if eu < 0 {
		cD = ev
		bF = R
		bG = u
		bH = cC
		ai = H
		goto l
	}
	ew = ev
	ex = H
	ey = u
	goto aN
aP:
	hC = base.B2i32(59 < A)
	if 59 < A {
		e0 = hC
		al = ag
		am = z
		B = A
		an = ah
		aV = bE
		goto bf
	}
	hD = base.B2i32(A == -1)
	if A == -1 {
		ao = d
		aW = hD
		aX = ag
		bZ = z
		aY = A
		aZ = ah
		a0 = bE
		goto i
	}
	eA = 41
	hE = base.B2i32(A != 40)
	if A != 40 {
		c6 = d
		c7 = hE
		c8 = ag
		c9 = z
		b9 = A
		da = ah
		db = eA
		goto m
	}
	e = d
	a6 = ag
	w = z
	y = A
	x = ah
	g = eA
	h = A
	goto g
aQ:
	eB = base.B2i32(ai == -1)
	if ai == -1 {
		aN = eB
		aO = bF
		aP = z
		aj = bG
		L = bH
		N = ai
		goto f
	}
	eC = eB
	goto aR
aT:
	I = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	hI = hH & 65471
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(hI)
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eE = base.B2i32(uint32(hJ) < uint32(I))
	if eE == 0 {
		goto cA
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	eF = base.B2i32(hK == 10)
	if eF == 0 {
		goto cB
	}
	aM = bJ - 2
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	eH = base.B2i32(eG != 13)
	if eG != 13 {
		aN = eH
		aO = aK
		aP = I
		aj = aM
		L = I
		N = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aM
	eI = eH
	eJ = I
	eK = aM
	eL = aM
	goto aU
cA:
	aN = eE
	aO = aK
	aP = I
	aj = bI
	L = I
	N = aL
	goto f
cB:
	aN = eF
	aO = aK
	aP = I
	aj = bI
	L = I
	N = aL
	goto f
aV:
	hM = *(*int32)(unsafe.Add(a, uint32(d)+156))
	hN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bK = hN
	ab = hM
	S = 0
	goto aW
aX:
	m.StepsLeft = b - 1
	hP = Fn4668(m, L, bK, ab)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		i = d
		j = bK
		k = ab
		l = S
		n = aj
		o = L
		p = N
		q = 8
		goto a
	}
	ak = hP
	goto aY
aZ:
	bL = bK
	goto a0
a1:
	if bL != 0 {
		eR = bL
		goto a5
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)+156))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hU
	bM = F + 16
	goto a2
a3:
	cE = 0
	hW = m.G1
	if hW == 2 {
		goto cC
	}
	bN = d
	bO = 25353559
	aR = bM
	eM = cE
	cF = cE
cD:
	h6 = m.G1
	if h6 == 2 {
		goto cE
	}
	bP = cE
cF:
	id = m.G1
	if id == 0 {
		goto cG
	}
	aS = eM
cH:
	ig = m.G1
	eN = 0
	if base.B2i32(ig == eN)|base.B2i32(bP == eN) != 0 {
		goto cI
	}
	bQ = bO
cJ:
	ij = m.G1
	if ij == 0 {
		goto cK
	}
	aT = aR
	bR = cF
cL:
	im = m.G1
	if aT != 0 {
		goto cM
	}
	eO = 1
cN:
	if eO != 0 {
		goto cO
	}
	cI = aT
cP:
	ir = m.G1
	if ir == 0 {
		goto cQ
	}
cR:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(bP == 2) != 0 {
		goto cS
	}
cT:
	iv = m.G1
	if iv == 0 {
		goto cU
	}
u:
	iF = m.G1
	if iF == 1 {
		i = d
		j = bM
		k = ab
		l = S
		n = ak
		o = L
		p = N
		q = 9
		goto a
	}
	goto a4
cC:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 20
	h0 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bN = h1
	bO = h5
	aR = h2
	eM = h3
	cF = h4
	goto cD
j:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = cM
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bN
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = cL
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 20
	goto u
cE:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bP = ic
	goto cF
cG:
	ie = m.G0
	cG = ie - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = aR
	aS = cG
	goto cH
cI:
	m.StepsLeft = b - 1
	ih = Fn9446(m, bO, aR)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		cJ = bO
		cK = aR
		cL = cF
		cM = 0
		goto j
	}
	bQ = ih
	goto cJ
cK:
	m.StepsLeft = b - 1
	ik = Fn1378(m, bN)
	a = m.M
	b = m.StepsLeft
	il = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = il
	bR = ik
	goto cL
cM:
	eO = im
	goto cN
cO:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bP == 1) != 0 {
		goto cV
	}
	cH = aT
cW:
	iq = m.G1
	if iq == 0 {
		goto cX
	}
cY:
	cI = cH
	goto cP
cV:
	m.StepsLeft = b - 1
	io = Fn10027(m, 25213448, 13)
	a = m.M
	b = m.StepsLeft
	eP = 1
	ip = m.G1
	if ip == eP {
		cJ = bQ
		cK = aT
		cL = bR
		cM = eP
		goto j
	}
	cH = io
	goto cW
cX:
	*(*int32)(unsafe.Add(a, _consts[2])) = cH
	goto cY
cQ:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ
	goto cR
cS:
	eQ = 1
	m.StepsLeft = b - 1
	it = Fn10915(m, bR, cI, eQ, aS)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == eQ {
		cJ = bQ
		cK = cI
		cL = bR
		cM = 2
		goto j
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn1329(m, bN)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + 16
	goto u
a6:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak + iI
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+156))
	bS = iJ
	goto a7
a8:
	eS = 0
	iL = m.G1
	if iL == 2 {
		goto cZ
	}
	bU = 25249816
	cN = 23
	cO = bS
	eT = eS
c0:
	iU = m.G1
	if iU == 2 {
		goto c1
	}
	eU = eS
c2:
	i1 = m.G1
	if i1 == 0 {
		goto c3
	}
	cP = eT
c4:
	i3 = m.G1
	eV = 0
	if base.B2i32(i3 == eV)|base.B2i32(eU == eV) != 0 {
		goto c5
	}
	eW = bU
c6:
	i6 = m.G1
	if i6 == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jg = m.G1
	if jg == 1 {
		i = d
		j = bS
		k = ab
		l = S
		n = ak
		o = L
		p = N
		q = 10
		goto a
	}
	bW = eX
	goto a9
cZ:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 16
	iP = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	iR = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = iQ
	cN = iR
	cO = iS
	eT = iT
	goto c0
c8:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = cP
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 16
	eX = 0
	goto v
c1:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	eU = i0
	goto c2
c3:
	i2 = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = i2
	goto c4
c5:
	m.StepsLeft = b - 1
	i4 = Fn9554(m, cP, bU, cN, cO)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto c8
	}
	eW = i4
	goto c6
c7:
	eX = eW
	goto v
ba:
	ji = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	jj = *(*int32)(unsafe.Add(a, _consts[6]))
	bX = jj
	bY = ji
	goto bb
bc:
	eY = 1
	m.StepsLeft = b - 1
	jl = Fn10915(m, bY, bX, eY, F)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == eY {
		i = d
		j = bX
		k = ab
		l = S
		n = bW
		o = bY
		p = N
		q = 11
		goto a
	}
	eZ = jl
	goto bd
be:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	jp = jo | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(jp)
	t = S
	goto b
bg:
	jr = base.B2i32(B == 60)
	if B == 60 {
		c2 = d
		e8 = jr
		c3 = al
		c4 = am
		b8 = B
		c5 = an
		e9 = aV
		goto bn
	}
	js = base.B2i32(B == 91)
	if B == 91 {
		cY = d
		e6 = js
		cZ = al
		c0 = am
		b7 = B
		c1 = an
		e7 = aV
		goto bl
	}
	jt = base.B2i32(B != 123)
	if B != 123 {
		c6 = d
		c7 = jt
		c8 = al
		c9 = am
		b9 = B
		da = an
		db = aV
		goto m
	}
	e = d
	a6 = al
	w = am
	y = B
	x = an
	g = 125
	h = B
	goto g
bh:
	b0 = bZ
	goto bi
bj:
	b1 = 0
	jw = m.G1
	if jw == 2 {
		goto c9
	}
	b2 = ao
	b3 = 25270134
	a2 = b1
	e1 = b1
	cQ = b1
da:
	jG = m.G1
	if jG == 2 {
		goto db
	}
	b4 = b1
dc:
	jN = m.G1
	if jN == 0 {
		goto dd
	}
	a3 = e1
de:
	jP = m.G1
	e2 = 0
	if base.B2i32(jP == e2)|base.B2i32(b4 == e2) != 0 {
		goto df
	}
	b5 = b3
dg:
	jS = m.G1
	if jS == 0 {
		goto dh
	}
	a4 = a2
	b6 = cQ
di:
	jV = m.G1
	if a4 != 0 {
		goto dj
	}
	e3 = 1
dk:
	if e3 != 0 {
		goto dl
	}
	cT = a4
dm:
	j0 = m.G1
	if j0 == 0 {
		goto dn
	}
do:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(b4 == 2) != 0 {
		goto dp
	}
dq:
	j4 = m.G1
	if j4 == 0 {
		goto dr
	}
w:
	ke = m.G1
	if ke == 1 {
		i = ao
		j = aW
		k = aX
		l = b0
		n = aY
		o = aZ
		p = a0
		q = 12
		goto a
	}
	goto bk
c9:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 20
	jA = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	jC = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	b2 = jB
	b3 = jF
	a2 = jC
	e1 = jD
	cQ = jE
	goto da
k:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = cX
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = cW
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 20
	goto w
db:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	b4 = jM
	goto dc
dd:
	jO = m.G0
	cR = jO - 16
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = a2
	a3 = cR
	goto de
df:
	m.StepsLeft = b - 1
	jQ = Fn9446(m, b3, a2)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		cU = b3
		cV = a2
		cW = cQ
		cX = 0
		goto k
	}
	b5 = jQ
	goto dg
dh:
	m.StepsLeft = b - 1
	jT = Fn1378(m, b2)
	a = m.M
	b = m.StepsLeft
	jU = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = jU
	b6 = jT
	goto di
dj:
	e3 = jV
	goto dk
dl:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(b4 == 1) != 0 {
		goto ds
	}
	cS = a4
dt:
	jZ = m.G1
	if jZ == 0 {
		goto du
	}
dv:
	cT = cS
	goto dm
ds:
	m.StepsLeft = b - 1
	jX = Fn10027(m, 25213448, 13)
	a = m.M
	b = m.StepsLeft
	e4 = 1
	jY = m.G1
	if jY == e4 {
		cU = b5
		cV = a4
		cW = b6
		cX = e4
		goto k
	}
	cS = jX
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[2])) = cS
	goto dv
dn:
	*(*int32)(unsafe.Add(a, uint32(a3))) = b5
	goto do
dp:
	e5 = 1
	m.StepsLeft = b - 1
	j2 = Fn10915(m, b6, cT, e5, a3)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == e5 {
		cU = b5
		cV = cT
		cW = b6
		cX = 2
		goto k
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn1329(m, b2)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + 16
	goto w
bm:
	e = cY
	a6 = cZ
	w = c0
	y = b7
	x = c1
	g = 93
	h = b7
	goto g
bo:
	e = c2
	a6 = c3
	w = c4
	y = b8
	x = c5
	g = 62
	h = b8
	goto g
bp:
	fa = db
	fb = c7
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = w - 1
	C = x - 73
	goto bs
bt:
	switch C {
	case 0:
		df = w
		goto bK
	default:
		fn = h
		dl = w
		goto cb
	case 8:
	case 14:
		dd = w
		goto bC
	case 32:
		dg = w
		goto bO
	case 40:
		dc = w
		goto by
	case 41:
		di = w
		goto bW
	case 42:
		dj = w
		goto b0
	case 46:
		de = w
		goto bG
	case 47:
		dh = w
		goto bS
	}
	goto bu
bv:
	fc = 1
	m.StepsLeft = b - 1
	km = Fn5677(m, fc, 36)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == fc {
		i = e
		j = h
		k = C
		l = w
		n = y
		o = x
		p = g
		q = 13
		goto a
	}
	ap = km
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	t = 338
	goto b
bz:
	fd = 1
	m.StepsLeft = b - 1
	kq = Fn5677(m, fd, 36)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == fd {
		i = e
		j = h
		k = C
		l = dc
		n = y
		o = x
		p = g
		q = 14
		goto a
	}
	aq = kq
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	t = 338
	goto b
bD:
	fe = 1
	m.StepsLeft = b - 1
	ku = Fn5677(m, fe, 36)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == fe {
		i = e
		j = h
		k = C
		l = dd
		n = y
		o = x
		p = g
		q = 15
		goto a
	}
	ar = ku
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 16394
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	t = 341
	goto b
bH:
	ff = 1
	m.StepsLeft = b - 1
	ky = Fn5677(m, ff, 36)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == ff {
		i = e
		j = h
		k = C
		l = de
		n = y
		o = x
		p = g
		q = 16
		goto a
	}
	as = ky
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 16392
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	t = 342
	goto b
bL:
	fg = 1
	m.StepsLeft = b - 1
	kC = Fn5677(m, fg, 36)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == fg {
		i = e
		j = h
		k = C
		l = df
		n = y
		o = x
		p = g
		q = 17
		goto a
	}
	at = kC
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 16394
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	t = 343
	goto b
bP:
	fh = 1
	m.StepsLeft = b - 1
	kG = Fn5677(m, fh, 36)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == fh {
		i = e
		j = h
		k = C
		l = dg
		n = y
		o = x
		p = g
		q = 18
		goto a
	}
	au = kG
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 16392
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	t = 344
	goto b
bT:
	fi = 1
	m.StepsLeft = b - 1
	kK = Fn5677(m, fi, 36)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == fi {
		i = e
		j = h
		k = C
		l = dh
		n = y
		o = x
		p = g
		q = 19
		goto a
	}
	av = kK
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	t = 339
	goto b
bX:
	fj = 1
	m.StepsLeft = b - 1
	kO = Fn5677(m, fj, 36)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == fj {
		i = e
		j = h
		k = C
		l = di
		n = y
		o = x
		p = g
		q = 20
		goto a
	}
	aw = kO
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	t = 340
	goto b
b1:
	fk = 1
	m.StepsLeft = b - 1
	kS = Fn5677(m, fk, 36)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == fk {
		i = e
		j = h
		k = C
		l = dj
		n = y
		o = x
		p = g
		q = 21
		goto a
	}
	ax = kS
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+241)))
	ca = base.B2i32(kV&1 == 0)
	cb = 4224
	goto b4
b5:
	if ca != 0 {
		fm = ca
		dk = cb
		goto b9
	}
	kX = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cc = kX
	goto b6
b7:
	m.StepsLeft = b - 1
	kZ = Fn7841(m, e, cc, 4224, 10437)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		i = e
		j = cc
		k = C
		l = cb
		n = y
		o = x
		p = g
		q = 22
		goto a
	}
	fl = kZ
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = dk
	t = 337
	goto b
cc:
	cd = 0
	k3 = m.G1
	if k3 == 2 {
		goto dw
	}
	ay = e
	a8 = 25249816
	fo = cd
	fp = cd
	fq = cd
dx:
	ld = m.G1
	if ld == 2 {
		goto dy
	}
	dm = cd
dz:
	lk = m.G1
	if lk == 0 {
		goto dA
	}
	a9 = fo
	ce = fp
	dn = fq
dB:
	lo = m.G1
	fs = 0
	if base.B2i32(lo == fs)|base.B2i32(dm == fs) != 0 {
		goto dC
	}
	do = a8
dD:
	lr = m.G1
	if lr == 0 {
		goto dE
	}
	dp = do
	dq = ce
dF:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(dm == 1) != 0 {
		goto dG
	}
dH:
	lx = m.G1
	if lx == 0 {
		goto dI
	}
x:
	lJ = m.G1
	if lJ == 1 {
		i = e
		j = fn
		k = C
		l = dl
		n = y
		o = x
		p = g
		q = 23
		goto a
	}
	goto cd
dw:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 20
	k7 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	la = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ay = k8
	a8 = lc
	fo = k9
	fp = la
	fq = lb
	goto dx
y:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = fv
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = dn
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 20
	goto x
dy:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	dm = lj
	goto dz
dA:
	ll = m.G0
	fr = ll - 16
	m.G0 = fr
	m.StepsLeft = b - 1
	lm = Fn12754(m, a8)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(ay)+156))
	a9 = fr
	ce = lm
	dn = ln
	goto dB
dC:
	m.StepsLeft = b - 1
	lp = Fn9579(m, a8, ce, dn)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		ft = a8
		fu = ce
		fv = 0
		goto y
	}
	do = lp
	goto dD
dE:
	ls = *(*int32)(unsafe.Add(a, uint32(ay)+256))
	*(*int32)(unsafe.Add(a, uint32(a9))) = do
	lt = *(*int32)(unsafe.Add(a, _consts[6]))
	dp = lt
	dq = ls
	goto dF
dG:
	dr = 1
	m.StepsLeft = b - 1
	lv = Fn10915(m, dq, dp, dr, a9)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == dr {
		ft = dp
		fu = dq
		fv = dr
		goto y
	}
	goto dH
dI:
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+240)))
	lz = ly | 4096
	*(*uint16)(unsafe.Add(a, uint32(ay)+240)) = uint16(lz)
	m.G0 = a9 + 16
	goto x
ce:
	fw = dl
	goto cf
cg:
	m.G0 = F + 48
	m.StepsLeft = b
	return t
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var s, gz, gA, gB, gC, gD, o, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, bh, c, E, bP, bQ, bR, di, dj int32
	var bS, dk, dl, bT, bU, dm, dn, bV, bW, gV, gW, gX, gY, gZ, g0, g1 int32
	var ai, g2, g3, aE, do, dp, g4, w, bX, dq, g5, bY, g6, dr, ds, dt int32
	var du, dv, dw, aj, dx, bZ, b0, dy, dz, b1, dA, dB, b2, dC, g7, b3 int32
	var g8, dD, dE, dF, dG, dH, dI, ak, dJ, b4, b5, g9, dK, b6, dL, dM int32
	var dN, ha, dO, b7, b8, dP, dQ, dR, dS, dT, b9, ca, cb, bi, d, cc int32
	var cd, bj, ce, hb, B, I, x, cf, dU, dV, a2, b, p, y, N, e int32
	var F, hc, dW, a3, a4, hd, J, dX, al, O, dY, dZ, d0, am, n, bk int32
	var he, d1, hf, hg, d2, hh, d3, hi, cg, d4, d5, d6, hj, d7, an, ao int32
	var ap, r, d8, aq, P, ch, d9, bl, g, l, ea, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, eb, hu, ec, hv, hw, hx, hy, ed, ee, ef, hz int32
	var ci, hA, bm, hB, z, eg, cj, eh, hC, ck, hD, ei, ej, ek, el, em int32
	var en, eo, cl, hE, aF, ep, eq, cm, bn, bo, C, A, hF, cn, er, es int32
	var et, eu, bp, co, cp, hG, ev, hH, hI, hJ, ar, aG, ew, hK, ex, as int32
	var bq, hL, hM, ey, hN, ez, eA, br, a5, cq, hO, hP, hQ, hR, hS, bs int32
	var a6, a7, a8, hT, hU, eB, hV, cr, hW, eC, cs, a9, bt, bu, hX, bv int32
	var hY, hZ, h0, ct, h1, cu, eD, eE, eF, eG, h2, bw, eH, bx, cv, cw int32
	var eI, h3, h4, eJ, cx, eK, cy, ba, eL, by, eM, eN, aH, aI, at, h5 int32
	var eO, h6, bb, t, bz, h7, eP, cz, eQ, h8, cA, h9, eR, eS, eT, eU int32
	var eV, eW, eX, cB, ia, au, eY, eZ, bc, bA, bd, G, ib, bB, ic, id int32
	var ie, ig, bC, ih, ii, cC, e0, ij, e1, cD, e2, e3, e4, e5, ik, bD int32
	var il, bE, cE, cF, e6, im, in, e7, cG, e8, cH, e9, fa, bF, aJ, fb int32
	var bG, bH, io, cI, fc, fd, fe, ff, fg, fh, fi, fj, fk, ip, fl, Q int32
	var K, H, R, S, T, U, V, iq, fm, fn, fo, fp, fq, fr, fs, ft int32
	var ir, W, cJ, cK, fu, fv, fw, fx, fy, L, D, aK, av, aw, ax, ay int32
	var az, is, be, it, iu, bf, bI, fz, fA, bg, fB, cL, cM, cN, cO, cP int32
	var cQ, iv, bJ, iw, ix, iy, iz, cR, cS, cT, cU, cV, cW, cX, iA, iB int32
	var iC, fC, fD, cY, cZ, fE, fF, c0, fG, fH, fI, c1, fJ, fK, iD, iE int32
	var iF, iG, iH, h, i, j, k, iI, fL, aA, aL, bK, bL, bM, iJ, iK int32
	var iL, c2, iM, fM, fN, X, Y, iN, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, iO, iP, iQ, iR, iS, iT, q, iU, iV, iW int32
	var fO, iX, iY, c3, c4, u, v, aB, fP, c5, c6, Z, c7, c8, c9, aa float64
	var ab, fQ, fR, aC, aD, fS, fT, a0, a1 float64
	var fU, da, fV, fW, fX, fY, fZ, iZ, ac, f0, db, f1, f2, f3, f4, f5 int64
	var i0, ad, i1, i2, i3, i4, i5, i6, i7, i8, bN, f6, f7, dc, f8, i9 int64
	var ja, jb, jc, jd, ae, f9, ga, gb, gc, gd, ge, gf, af, je, jf, jg int64
	var jh, ji, jj, jk, jl, bO, gg, jm, jn, jo, jp, jq, jr, js, jt, ju int64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, dd, gh, gi, de int64
	var gj, df, gk, gl, gm, gn, gp, jH, ag, gq, dg, gr, gs, gt, gu, gv int64
	var jI, ah, jJ, jK, jL, jM, jN, jO, jP, jQ, dh, gw, gx, gy int64
	s = 0
	fO = float64(0)
	gz = m.G1
	if gz == 2 {
		goto u
	}
	bh = l0
	c = l1
	E = l2
	bP = l3
	bQ = s
	bR = s
	di = s
	dj = s
	bS = s
	dk = s
	dl = s
	c3 = fO
	bT = s
	bU = s
	dm = s
	dn = s
	bV = s
	c4 = fO
	bW = s
v:
	gV = m.G1
	if gV == 2 {
		goto w
	}
	ai = s
x:
	g2 = m.G1
	if g2 == 0 {
		goto y
	}
	ca = bP
	cb = bQ
	bi = di
	d = dj
	cc = dk
	cd = dl
	bj = dm
	ce = dn
z:
	hb = m.G1
	if hb == 0 {
		goto A
	}
	B = bV
B:
	I = bh
	x = ca
	cf = cb
	dU = bR
	dV = bi
	a2 = bS
	b = cc
	p = cd
	u = c3
	y = bT
	N = bU
	e = ce
	v = c4
	F = bW
C:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	hc = m.G1
	if hc == 0 {
		goto D
	}
	a3 = dU
	a4 = dV
E:
	hd = m.G1
	if hd == 0 {
		goto F
	}
	bm = a4
G:
	hB = m.G1
	if hB == 0 {
		goto H
	}
	bn = cf
	bo = a3
	C = bm
	A = a2
I:
	hF = m.G1
	if hF == 0 {
		goto J
	}
	bp = I
	co = bo
	cp = y
K:
	hG = m.G1
	ev = 0
	if base.B2i32(hG == ev)|base.B2i32(ai == ev) != 0 {
		goto L
	}
M:
	hI = m.G1
	if hI == 0 {
		goto N
	}
	ar = bp
	aG = co
	ew = cp
O:
	hK = m.G1
	if hK == 0 {
		goto P
	}
	as = ew
	bq = N
Q:
	hL = m.G1
	if hL == 0 {
		goto R
	}
	br = bn
	a5 = aG
	cq = bq
S:
	hO = m.G1
	if hO == 0 {
		goto T
	}
	bs = br
	a6 = as
	a7 = cq
	a8 = F
U:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ai == 1) != 0 {
		goto V
	}
	cr = a5
W:
	hW = m.G1
	if hW == 0 {
		goto X
	}
	eC = bs
	cs = cr
	a9 = a6
	bt = a7
	bu = a8
Y:
	hX = m.G1
	if hX != 0 {
		goto Z
	}
	bv = d - -64
aa:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ai == 2) != 0 {
		goto ab
	}
	ct = cs
ac:
	h1 = m.G1
	if h1 == 0 {
		goto ad
	}
	cu = bv
	eD = ct
	eE = a9
	eF = bt
	eG = bu
ae:
	h2 = m.G1
	if h2 == 0 {
		goto af
	}
	ba = ar
	eL = cu
	by = eD
	eM = C
	eN = A
	aH = eE
	aI = eF
	at = eG
ag:
	h5 = m.G1
	if h5 == 0 {
		goto ah
	}
	bb = eL
	t = eM
	bz = eN
ai:
	h7 = m.G1
	if h7 == 0 {
		goto aj
	}
	bc = bb
	bA = by
	bd = t
	G = bz
ak:
	ib = m.G1
	if ib == 0 {
		goto al
	}
	bB = ba
am:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ai == 3) != 0 {
		goto an
	}
ao:
	ie = m.G1
	if ie == 0 {
		goto ap
	}
	bC = bB
aq:
	ih = m.G1
	if ih == 0 {
		goto ar
	}
	bF = bC
	aJ = bc
	fb = bA
	bG = bd
	bH = G
as:
	io = m.G1
	if io == 0 {
		goto at
	}
	fc = bF
	fd = aJ
	fe = fb
	ff = bG
	fg = bH
	c8 = u
	fh = aH
	fi = aI
	c9 = v
	fj = at
au:
	if base.F64_lt(c8, c9) != 0 {
		goto av
	}
	fk = 0
aw:
	ip = m.G1
	if ip != 0 {
		goto ax
	}
	fl = fk
ay:
	Q = fc
	K = fd
	H = fl
	R = ff
	S = fg
	aa = c8
	T = fh
	U = fi
	ab = c9
	V = fj
d:
	iq = m.G1
	if iq == 0 {
		goto az
	}
	fm = Q
	fn = K
	fo = H
	fp = R
	fq = S
	fQ = aa
	fr = T
	fs = U
	fR = ab
	ft = V
aA:
	ir = m.G1
	if ir == 0 {
		goto aB
	}
	fw = fn
	fx = fo
	fy = fp
aC:
	L = fm
	D = fw
	aK = fx
	av = fy
	aw = fq
	aC = fQ
	ax = fr
	ay = fs
	aD = fR
	az = ft
k:
	is = m.G1
	if is == 0 {
		goto aD
	}
	cL = x
	cM = aK
	cN = av
	cO = b
	cP = p
	cQ = e
aE:
	iv = m.G1
	if iv == 0 {
		goto aF
	}
	bJ = L
aG:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(ai == 4) != 0 {
		goto aH
	}
aI:
	iy = m.G1
	if iy == 0 {
		goto aJ
	}
	cR = bJ
	cS = cL
	cT = cM
	cU = cN
	cV = cO
	cW = cP
	cX = cQ
m:
	iA = m.G1
	if iA == 0 {
		goto aK
	}
	fC = cR
	fD = cS
	cY = D
	cZ = cT
	fE = cU
	fF = aw
	c0 = cV
	fG = cW
	fS = aC
	fH = ax
	fI = ay
	c1 = cX
	fJ = B
	fT = aD
	fK = az
aL:
	iD = m.G1
	if iD == 0 {
		goto aM
	}
aN:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ai == 5) != 0 {
		goto aO
	}
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	h = cY
	i = cZ
	j = c0
	k = c1
a:
	iI = m.G1
	if iI != 0 {
		goto aR
	}
	fL = base.B2i32(h == 0)
aS:
	aA = i
	aL = d
	bK = j
	bL = k
	bM = fL
l:
	iJ = m.G1
	if iJ == 0 {
		goto aT
	}
	fN = aA
aU:
	X = fN
	Y = aL
c:
	iN = m.G1
	if iN == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 84
	gD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	gF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(o)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(o)+40))
	iX = *(*float64)(unsafe.Add(a, uint32(o)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(o)+52))
	gP = *(*int32)(unsafe.Add(a, uint32(o)+56))
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+60))
	gR = *(*int32)(unsafe.Add(a, uint32(o)+64))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+68))
	iY = *(*float64)(unsafe.Add(a, uint32(o)+72))
	gT = *(*int32)(unsafe.Add(a, uint32(o)+80))
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = gE
	c = gU
	E = gF
	bP = gG
	bQ = gH
	bR = gI
	di = gJ
	dj = gK
	bS = gL
	dk = gM
	dl = gN
	c3 = iX
	bT = gO
	bU = gP
	dm = gQ
	dn = gR
	bV = gS
	c4 = iY
	bW = gT
	goto v
e:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = aZ
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aT
	*(*float64)(unsafe.Add(a, uint32(q)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = aX
	*(*float64)(unsafe.Add(a, uint32(q)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = aY
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 84
	m.StepsLeft = f
	return 0
w:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	ai = g1
	goto x
y:
	g3 = m.G0
	aE = g3 - 112
	m.G0 = aE
	do = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bP != 0 {
		goto aW
	}
	dA = 0
	dB = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if dA <= dB {
		goto aX
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	dC = b2 & 255
	if 0 <= b2 {
		goto aY
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= b3 {
		goto aZ
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f0 = base.I64_extend_i32_u(dD) & 255
	if 0 <= dD {
		ad = f0
		ak = c
		goto f
	}
	db = 255
	dE = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	f1 = base.I64_extend_i32_u(b2)&db<<14 ^ base.I64_extend_i32_u(b3)&db<<7 ^ f0<<21 ^ base.I64_extend_i32_u(dE)&db ^ 270548992
	if 0 <= dE {
		ad = f1
		ak = c + 3
		goto f
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	f2 = base.I64_extend_i32_u(dF)&255 ^ f1<<7 ^ 16384
	if 0 <= dF {
		ad = f2
		ak = c + 4
		goto f
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	f3 = base.I64_extend_i32_u(dG)&255 ^ f2<<7 ^ 16384
	if 0 <= dG {
		ad = f3
		ak = c + 5
		goto f
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	f4 = base.I64_extend_i32_u(dH)&255 ^ f3<<7 ^ 16384
	if 0 <= dH {
		ad = f4
		ak = c + 6
		goto f
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	f5 = base.I64_extend_i32_u(dI)&255 ^ f4<<7 ^ 16384
	if 0 <= dI {
		ad = f5
		ak = c + 7
		goto f
	}
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ad = i0 | f5<<8 ^ 32768
	ak = c + 8
f:
	if 4294967296 <= uint64(ad) {
		goto a0
	}
	dJ = base.I32_wrap_i64(ad)
a1:
	b4 = dJ
	b5 = ak - c + 1
n:
	*(*int32)(unsafe.Add(a, uint32(aE+108))) = b4
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	dK = b5 & 255
	b6 = g9
a2:
	dP = dK
	dQ = bQ
	dR = do
	dS = b6
	dT = dA
	b9 = b6
a3:
	ca = dP
	cb = dQ
	bi = base.B2i32(uint32(bh) < uint32(b9))
	d = aE
	cc = dR
	cd = b9
	bj = dS
	ce = dT
	goto z
o:
	dP = dO
	dQ = b8
	dR = do + 40
	dS = b7
	dT = 1
	b9 = b8 + b7
	goto a3
p:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[7]))))
	dO = dL
	b7 = dN
	b8 = ha
	goto o
aW:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if 0 <= dp {
		goto a4
	}
	w = c + 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	dq = bX & 255
	if 0 <= bX {
		goto a5
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	if 0 <= bY {
		goto a6
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	fU = base.I64_extend_i32_u(dr) & 255
	if 0 <= dr {
		ac = fU
		aj = w
		goto g
	}
	da = 255
	ds = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	fV = base.I64_extend_i32_u(bX)&da<<14 ^ base.I64_extend_i32_u(bY)&da<<7 ^ fU<<21 ^ base.I64_extend_i32_u(ds)&da ^ 270548992
	if 0 <= ds {
		ac = fV
		aj = c + 4
		goto g
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(w)+4)))
	fW = base.I64_extend_i32_u(dt)&255 ^ fV<<7 ^ 16384
	if 0 <= dt {
		ac = fW
		aj = c + 5
		goto g
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(w)+5)))
	fX = base.I64_extend_i32_u(du)&255 ^ fW<<7 ^ 16384
	if 0 <= du {
		ac = fX
		aj = c + 6
		goto g
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(w)+6)))
	fY = base.I64_extend_i32_u(dv)&255 ^ fX<<7 ^ 16384
	if 0 <= dv {
		ac = fY
		aj = c + 7
		goto g
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(w)+7)))
	fZ = base.I64_extend_i32_u(dw)&255 ^ fY<<7 ^ 16384
	if 0 <= dw {
		ac = fZ
		aj = c + 8
		goto g
	}
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	ac = iZ | fZ<<8 ^ 32768
	aj = c + 9
g:
	if 4294967296 <= uint64(ac) {
		goto a7
	}
	dx = base.I32_wrap_i64(ac)
a8:
	bZ = dx
	b0 = aj - w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(aE - -64))) = bZ
	dy = b0&255 + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if uint32(b1) < 128 {
		dL = dy
		dM = b1
		dN = dz
		goto p
	}
	dO = dy
	b7 = dz
	b8 = int32(uint32(b1-12) >> 1)
	goto o
a4:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dL = 2
	dM = dp
	dN = g4
	goto p
a5:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bZ = g5&127<<7 | dq
	b0 = 2
	goto q
a6:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bZ = bY&255 | (dq<<7&16256 | g6&127<<14)
	b0 = 3
	goto q
a7:
	dx = -1
	goto a8
aX:
	dK = 1
	b6 = dB & 255
	goto a2
aY:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b4 = g7&127<<7 | dC
	b5 = 2
	goto n
aZ:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b4 = b3&255 | (dC<<7&16256 | g8&127<<14)
	b5 = 3
	goto n
a0:
	dJ = -1
	goto a1
A:
	if bi != 0 {
		fC = bh
		fD = ca
		cY = cb
		cZ = bR
		fE = bi
		fF = bS
		c0 = cc
		fG = cd
		fS = c3
		fH = bT
		fI = bU
		c1 = ce
		fJ = bV
		fT = c4
		fK = bW
		goto aL
	}
	B = E + 23
	goto B
D:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	a3 = dW
	a4 = base.B2i32(dW&36 == 0)
	goto E
F:
	if a4 == 0 {
		goto a9
	}
	if a3&8 != 0 {
		goto ba
	}
	bm = base.B2i32(a3&2 == 0)
	goto G
a9:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if 10 <= uint32(J) {
		goto bb
	}
	al = -1
	switch J {
	case 0:
		h = J
		i = al
		j = b
		k = e
		goto a
	default:
	case 7:
		goto bc
	}
	n = c + p
	f8 = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = J - 1
	switch bk {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	case 4:
		goto bh
	case 5:
		goto bi
	default:
	}
	an = n
	ao = bk
	ap = y
	af = base.I64_extend_i32_u(J - 8)
h:
	if af < f8 {
		h = J
		i = al
		j = b
		k = e
		goto a
	}
	if af <= f8 {
		L = I
		D = J
		aK = al
		av = an
		aw = ao
		aC = u
		ax = ap
		ay = N
		aD = v
		az = F
		goto k
	}
	h = J
	i = 1
	j = b
	k = e
	goto a
bb:
	if J == 10 {
		goto bj
	}
	dX = 1
bk:
	aA = dX
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
bj:
	dX = -1
	goto bk
bc:
	O = c + p
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+7)))
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(O))))
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+6)))
	bN = i2 + (i1<<48 | i3<<56 | i4<<40 | i5<<32 | i6<<24 | i7<<16 | i8<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bN
	dY = 8
	if bN&4503599627370495 != 0 {
		goto bl
	}
	dZ = dY
bm:
	f6 = 9218868437227405312
	if bN&f6 != f6 {
		goto bn
	}
	d0 = dZ
bo:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(d0)
	am = 7
	aB = base.F64_reinterpret_i64(bN)
	if base.F64_ne(aB, aB) != 0 {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	if base.F64_lt(aB, float64(-9.223372036854776e+18)) != 0 {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	if base.F64_ge(aB, float64(9.223372036854776e+18)) != 0 {
		goto bp
	}
	f7 = base.I64_trunc_sat_f64_s(aB)
	dc = *(*int64)(unsafe.Add(a, uint32(b)))
	if dc < f7 {
		goto bq
	}
	if f7 < dc {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	fP = base.F64_convert_i64_s(dc)
	if base.F64_lt(fP, aB) == 0 {
		fc = I
		fd = am
		fe = al
		ff = a4
		fg = a2
		c8 = aB
		fh = y
		fi = N
		c9 = fP
		fj = F
		goto au
	}
	h = am
	i = 1
	j = b
	k = e
	goto a
bl:
	dZ = 1
	goto bm
bn:
	d0 = dY
	goto bo
bp:
	h = am
	i = 1
	j = b
	k = e
	goto a
bq:
	h = am
	i = 1
	j = b
	k = e
	goto a
bi:
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	f9 = 56
	ga = 65280
	gb = 40
	gc = 16711680
	gd = 24
	ge = 4278190080
	gf = 8
	an = n
	ao = bk
	ap = y
	af = ae<<(uint(f9)%64) | ae&ga<<(uint(gb)%64) | (ae&gc<<(uint(gd)%64) | ae&ge<<(uint(gf)%64)) | (int64(uint64(ae)>>(uint(gb)%64))&ga | int64(uint64(ae)>>(uint(f9)%64)) | (int64(uint64(ae)>>(uint(gf)%64))&ge | int64(uint64(ae)>>(uint(gd)%64))&gc))
	goto h
bh:
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	hj = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d7 = d6 | hj<<8
	an = n
	ao = d7
	ap = d6
	af = ja | (jb<<16 | jc<<24 | jd<<8) | base.I64_extend_i32_u(d7)<<32
	goto h
bg:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	d4 = 16711935
	d5 = base.I32_rotr(cg&d4, int32(8))
	an = cg
	ao = d5
	ap = y
	af = base.I64_extend_i32_s(d5 | base.I32_rotr(cg, int32(24))&d4)
	goto h
bf:
	hg = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d2 = hg << 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	d3 = d2 | hh<<8
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	an = n
	ao = d3
	ap = d2
	af = base.I64_extend_i32_s(d3 | hi)
	goto h
be:
	he = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d1 = he << 8
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	an = n
	ao = d1
	ap = y
	af = base.I64_extend_i32_s(d1 | hf)
	goto h
bd:
	i9 = int64(*(*int8)(unsafe.Add(a, uint32(n))))
	an = n
	ao = bk
	ap = y
	af = i9
	goto h
ba:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if 10 <= uint32(r) {
		goto br
	}
	aq = -1
	switch r {
	case 0:
		h = r
		i = aq
		j = b
		k = e
		goto a
	default:
	case 7:
		goto bs
	}
	g = c + p
	l = d - -64
	switch r {
	case 0, 11:
		goto bt
	case 1:
		goto bu
	case 2:
		goto bv
	case 3:
		goto bw
	case 4:
		goto bx
	case 5:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8, 9:
		goto bB
	case 10:
		goto bC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = int32(uint32(r-12) >> (uint(ci) % 32))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(r&ci<<(uint(ci)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hA)
b:
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(Z, Z) != 0 {
		goto bD
	}
	if base.F64_lt(Z, float64(-9.223372036854776e+18)) != 0 {
		goto bE
	}
	if base.F64_ge(Z, float64(9.223372036854776e+18)) != 0 {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	gi = base.I64_trunc_sat_f64_s(Z)
	de = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if de < gi {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	if gi < de {
		goto bF
	}
	c7 = base.F64_convert_i64_s(de)
	if base.F64_lt(c7, Z) != 0 {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	Q = I
	K = r
	H = base.F64_lt(Z, c7)
	R = a4
	S = l
	aa = Z
	T = y
	U = N
	ab = c7
	V = F
	goto d
br:
	if r == 10 {
		goto bG
	}
	d8 = 1
bH:
	aA = d8
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
bG:
	d8 = -1
	goto bH
bs:
	P = c + p
	je = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(P))))
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	jj = int64(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	jk = int64(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	bO = jf + (je<<48 | jg<<56 | jh<<40 | ji<<32 | jj<<24 | jk<<16 | jl<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bO
	gg = 9218868437227405312
	ch = base.B2i32(bO&4503599627370495 == 0) | base.B2i32(bO&gg != gg)
	if ch != 0 {
		goto bI
	}
	d9 = 1
bJ:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(d9)
	bl = 7
	if ch == 0 {
		h = bl
		i = aq
		j = b
		k = e
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)))
	c6 = base.F64_reinterpret_i64(bO)
	if base.F64_gt(c5, c6) != 0 {
		h = bl
		i = aq
		j = b
		k = e
		goto a
	}
	if base.F64_lt(c5, c6) == 0 {
		L = I
		D = bl
		aK = aq
		av = ch
		aw = a2
		aC = c5
		ax = y
		ay = N
		aD = c6
		az = F
		goto k
	}
	h = bl
	i = 1
	j = b
	k = e
	goto a
bI:
	d9 = 8
	goto bJ
bB:
	hz = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hz)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(r - 8)
	goto b
bA:
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jF = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	jG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	dd = jz + (jA<<48 | jB<<56 | jC<<40 | jD<<32 | jE<<24 | jF<<16 | jG<<8)
	*(*int64)(unsafe.Add(a, uint32(l))) = dd
	ed = 8
	if dd&4503599627370495 != 0 {
		goto bK
	}
	ee = ed
bL:
	gh = 9218868437227405312
	if dd&gh != gh {
		goto bM
	}
	ef = ee
bN:
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ef)
	goto b
bz:
	jr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	js = int64(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jv = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jw = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	jx = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	hy = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hy)
	*(*int64)(unsafe.Add(a, uint32(l))) = jr + (jx<<48 | jy<<56 | jw<<40 | jv<<32 | ju<<24 | jt<<16 | js<<8)
	goto b
by:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hw = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	jo = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jp = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hx = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hx)
	*(*int64)(unsafe.Add(a, uint32(l))) = jn | (jp<<16 | jq<<24 | jo<<8) | base.I64_extend_i32_u(hv|hw<<8)<<32
	goto b
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	hu = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hu)
	ec = 16711935
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(base.I32_rotr(eb, int32(24))&ec | base.I32_rotr(eb&ec, int32(8)))
	goto b
bw:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hs = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	ht = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ht)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(hq | (hr<<8 | hs<<16))
	goto b
bv:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ho = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	hp = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(hn | ho<<8)
	goto b
bu:
	jm = int64(*(*int8)(unsafe.Add(a, uint32(g))))
	hm = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hm)
	*(*int64)(unsafe.Add(a, uint32(l))) = jm
	goto b
bt:
	hl = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hl)
	goto b
bC:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ea
	hk = 1025
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hk)
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	goto b
bK:
	ee = 1
	goto bL
bM:
	ef = ed
	goto bN
bD:
	h = r
	i = 1
	j = b
	k = e
	goto a
bE:
	h = r
	i = 1
	j = b
	k = e
	goto a
bF:
	h = r
	i = 1
	j = b
	k = e
	goto a
H:
	if bm != 0 {
		ba = I
		eL = cf
		by = a3
		eM = bm
		eN = a2
		aH = y
		aI = N
		at = F
		goto ag
	}
	z = c + x
	eg = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if 0 <= eg {
		goto bO
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	eh = cj & 255
	if 0 <= cj {
		goto bP
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 0 <= ck {
		goto bQ
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	gj = base.I64_extend_i32_u(ei) & 255
	if 0 <= ei {
		ag = gj
		goto i
	}
	df = 255
	ej = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	gk = base.I64_extend_i32_u(cj)&df<<14 ^ base.I64_extend_i32_u(ck)&df<<7 ^ gj<<21 ^ base.I64_extend_i32_u(ej)&df ^ 270548992
	if 0 <= ej {
		ag = gk
		goto i
	}
	ek = int32(*(*int8)(unsafe.Add(a, uint32(z)+4)))
	gl = base.I64_extend_i32_u(ek)&255 ^ gk<<7 ^ 16384
	if 0 <= ek {
		ag = gl
		goto i
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(z)+5)))
	gm = base.I64_extend_i32_u(el)&255 ^ gl<<7 ^ 16384
	if 0 <= el {
		ag = gm
		goto i
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(z)+6)))
	gn = base.I64_extend_i32_u(em)&255 ^ gm<<7 ^ 16384
	if 0 <= em {
		ag = gn
		goto i
	}
	en = int32(*(*int8)(unsafe.Add(a, uint32(z)+7)))
	gp = base.I64_extend_i32_u(en)&255 ^ gn<<7 ^ 16384
	if 0 <= en {
		ag = gp
		goto i
	}
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ag = jH | gp<<8 ^ 32768
i:
	if 4294967296 <= uint64(ag) {
		goto bR
	}
	eo = base.I32_wrap_i64(ag)
bS:
	cl = eo
r:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = cl
	hE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aF = hE
bT:
	if uint32(aF) < 12 {
		goto bU
	}
	ep = 1
	eq = 7
	if aF&ep == 0 {
		h = eq
		i = ep
		j = b
		k = e
		goto a
	}
	cm = int32(uint32(aF-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = cm
	bn = eq
	bo = base.B2i32(uint32(I) < uint32(cm+p))
	C = aF
	A = cm
	goto I
bO:
	aF = eg & 255
	goto bT
bP:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cl = hC&127<<7 | eh
	goto r
bQ:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cl = ck&255 | (eh<<7&16256 | hD&127<<14)
	goto r
bR:
	eo = -1
	goto bS
bU:
	h = aF
	i = -1
	j = b
	k = e
	goto a
J:
	if bo == 0 {
		goto bV
	}
	et = bo
	eu = y
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 93862
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25228376
	bp = d + 48
	co = et
	cp = eu
	goto K
bV:
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+8)))
	es = base.B2i32(uint32(e) < uint32(er))
	if uint32(e) < uint32(er) {
		ar = I
		aG = cn
		ew = es
		goto O
	}
	et = cn
	eu = es
	goto bW
L:
	m.StepsLeft = f - 1
	Fn2284(m, 11, 25303715, bp)
	a = m.M
	f = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		aM = bp
		aN = x
		aO = bn
		aP = co
		aQ = C
		aR = A
		aS = b
		aT = p
		a0 = u
		aU = cp
		aV = N
		aW = e
		aX = B
		a1 = v
		aY = F
		aZ = 0
		goto e
	}
	goto M
N:
	hJ = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hJ)
	X = 0
	Y = d
	goto c
P:
	ex = *(*int32)(unsafe.Add(a, uint32(e<<2+aG)+20))
	as = ex
	bq = base.B2i32(ex == 0)
	goto Q
R:
	if bq != 0 {
		cu = bn
		eD = aG
		eE = as
		eF = bq
		eG = F
		goto ae
	}
	hM = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(hM)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+82)) = uint8(ey)
	hN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = hN
	ez = c + p
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	br = base.B2i32(eA != ey)
	a5 = ez
	cq = eA
	goto S
T:
	if br != 0 {
		eC = br
		cs = a5
		a9 = as
		bt = cq
		bu = F
		goto Y
	}
	hP = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bs = hP
	a6 = hS
	a7 = hQ
	a8 = hR
	goto U
V:
	m.StepsLeft = f - 1
	hU = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bs, A, a5, a7, a8)
	a = m.M
	f = m.StepsLeft
	eB = 1
	hV = m.G1
	if hV == eB {
		aM = ar
		aN = x
		aO = bs
		aP = a5
		aQ = C
		aR = A
		aS = b
		aT = p
		a0 = u
		aU = a6
		aV = a7
		aW = e
		aX = B
		a1 = v
		aY = a8
		aZ = eB
		goto e
	}
	cr = hU
	goto W
X:
	Q = ar
	K = C
	H = cr
	R = C
	S = A
	aa = u
	T = a6
	U = a7
	ab = v
	V = a8
	goto d
Z:
	bv = eC
	goto aa
ab:
	m.StepsLeft = f - 1
	hZ = Fn2867(m, bv, b, a9, B)
	a = m.M
	f = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		aM = ar
		aN = x
		aO = bv
		aP = cs
		aQ = C
		aR = A
		aS = b
		aT = p
		a0 = u
		aU = a9
		aV = bt
		aW = e
		aX = B
		a1 = v
		aY = bu
		aZ = 2
		goto e
	}
	ct = hZ
	goto ac
ad:
	Q = ar
	K = C
	H = ct
	R = C
	S = A
	aa = u
	T = a9
	U = bt
	ab = v
	V = bu
	goto d
af:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A < bw {
		goto bX
	}
	bx = bw
bY:
	if bx != 0 {
		goto bZ
	}
b0:
	cy = 0
b1:
	if cy != 0 {
		h = cu
		i = cy
		j = b
		k = e
		goto a
	}
	Q = ar
	K = C
	H = A - bw
	R = C
	S = A
	aa = u
	T = bw
	U = eH
	ab = v
	V = bx
	goto d
bX:
	bx = A
	goto bY
bZ:
	cv = c + p
	cw = eH
	eI = bx
b2:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	eJ = h3 - h4
	if eJ != 0 {
		cy = eJ
		goto b1
	}
	cx = 1
	eK = eI - cx
	if eK != 0 {
		cv = cv + cx
		cw = cw + cx
		eI = eK
		goto b2
	}
	goto b0
ah:
	eO = c + x
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bb = h6
	t = eO
	bz = base.B2i32(by&16 == 0)
	goto ai
aj:
	if bz != 0 {
		bF = ba
		aJ = bb
		fb = by
		bG = t
		bH = bz
		goto as
	}
	eP = -1
	if base.I32_extend8_s(bb) < 0 {
		goto b3
	}
	au = bb
b4:
	if uint32(au) < 12 {
		h = au
		i = eP
		j = b
		k = e
		goto a
	}
	if au&1 != 0 {
		h = au
		i = eP
		j = b
		k = e
		goto a
	}
	eY = au - 12
	eZ = int32(uint32(eY) >> 1)
	bc = au
	bA = eY
	bd = base.B2i32(uint32(p+eZ) <= uint32(ba))
	G = eZ
	goto ak
b3:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	eQ = cz & 255
	if 0 <= cz {
		goto b5
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	if 0 <= cA {
		goto b6
	}
	eR = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	gq = base.I64_extend_i32_u(eR) & 255
	if 0 <= eR {
		ah = gq
		goto j
	}
	dg = 255
	eS = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	gr = base.I64_extend_i32_u(cz)&dg<<14 ^ base.I64_extend_i32_u(cA)&dg<<7 ^ gq<<21 ^ base.I64_extend_i32_u(eS)&dg ^ 270548992
	if 0 <= eS {
		ah = gr
		goto j
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(t)+4)))
	gs = base.I64_extend_i32_u(eT)&255 ^ gr<<7 ^ 16384
	if 0 <= eT {
		ah = gs
		goto j
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(t)+5)))
	gt = base.I64_extend_i32_u(eU)&255 ^ gs<<7 ^ 16384
	if 0 <= eU {
		ah = gt
		goto j
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(t)+6)))
	gu = base.I64_extend_i32_u(eV)&255 ^ gt<<7 ^ 16384
	if 0 <= eV {
		ah = gu
		goto j
	}
	eW = int32(*(*int8)(unsafe.Add(a, uint32(t)+7)))
	gv = base.I64_extend_i32_u(eW)&255 ^ gu<<7 ^ 16384
	if 0 <= eW {
		ah = gv
		goto j
	}
	jI = int64(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	ah = jI | gv<<8 ^ 32768
j:
	if 4294967296 <= uint64(ah) {
		goto b7
	}
	eX = base.I32_wrap_i64(ah)
b8:
	cB = eX
s:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = cB
	ia = *(*int32)(unsafe.Add(a, uint32(d)+60))
	au = ia
	goto b4
b5:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cB = h8&127<<7 | eQ
	goto s
b6:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cB = cA&255 | (eQ<<7&16256 | h9&127<<14)
	goto s
b7:
	eX = -1
	goto b8
al:
	if bd != 0 {
		bC = ba
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 93892
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25228376
	bB = d + 32
	goto am
an:
	m.StepsLeft = f - 1
	Fn2284(m, 11, 25303715, bB)
	a = m.M
	f = m.StepsLeft
	id = m.G1
	if id == 1 {
		aM = bB
		aN = x
		aO = bc
		aP = bA
		aQ = bd
		aR = G
		aS = b
		aT = p
		a0 = u
		aU = aH
		aV = aI
		aW = e
		aX = B
		a1 = v
		aY = at
		aZ = 3
		goto e
	}
	goto ao
ap:
	ig = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ig)
	X = 0
	Y = d
	goto c
ar:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ii&4 != 0 {
		goto b9
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G < bD {
		goto ca
	}
	bE = bD
cb:
	if bE != 0 {
		goto cc
	}
cd:
	cH = 0
ce:
	e9 = 0
	fa = base.B2i32(cH == e9)
	if fa == e9 {
		goto cf
	}
	Q = bC
	K = bc
	H = G - bD
	R = bD
	S = G
	aa = u
	T = fa
	U = bE
	ab = v
	V = at
	goto d
b9:
	if bA == 0 {
		e4 = bd
		e5 = aH
		goto t
	}
	cC = c + p
	e0 = G
cg:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if ij == 0 {
		goto ch
	}
	aA = 1
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
t:
	ik = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = bC
	K = bc
	H = G - ik
	R = e4
	S = G
	aa = u
	T = e5
	U = aI
	ab = v
	V = at
	goto d
ch:
	e1 = 1
	cD = e0 - e1
	e2 = 0
	e3 = base.B2i32(cD == e2)
	if e3 == e2 {
		cC = cC + e1
		e0 = cD
		goto cg
	}
	e4 = cD
	e5 = e3
	goto t
ca:
	bE = G
	goto cb
cc:
	cE = c + p
	cF = il
	e6 = bE
ci:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	e7 = im - in
	if e7 != 0 {
		cH = e7
		goto ce
	}
	cG = 1
	e8 = e6 - cG
	if e8 != 0 {
		cE = cE + cG
		cF = cF + cG
		e6 = e8
		goto ci
	}
	goto cd
cf:
	h = 7
	i = cH
	j = b
	k = e
	goto a
at:
	cI = 1
	switch aJ {
	case 0, 10:
		L = bF
		D = aJ
		aK = cI
		av = bG
		aw = bH
		aC = u
		ax = aH
		ay = aI
		aD = v
		az = at
		goto k
	default:
		h = aJ
		i = cI
		j = b
		k = e
		goto a
	case 7:
		fm = bF
		fn = aJ
		fo = cI
		fp = bG
		fq = bH
		fQ = u
		fr = aH
		fs = aI
		fR = v
		ft = at
		goto aA
	}
av:
	fk = -1
	goto aw
ax:
	fl = fe
	goto ay
az:
	if H == 0 {
		L = Q
		D = K
		aK = H
		av = R
		aw = S
		aC = aa
		ax = T
		ay = U
		aD = ab
		az = V
		goto k
	}
	h = K
	i = H
	j = b
	k = e
	goto a
aB:
	W = c + p
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	jK = int64(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(W))))
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	dh = jK + (jJ<<48 | jL<<56 | jM<<40 | jN<<32 | jO<<24 | jP<<16 | jQ<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dh
	cJ = 1
	gw = 9218868437227405312
	cK = base.B2i32(dh&4503599627370495 == 0) | base.B2i32(dh&gw != gw)
	if cK != 0 {
		goto cj
	}
	fu = cJ
ck:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(fu)
	fv = 7
	if cK != 0 {
		h = fv
		i = cJ
		j = b
		k = e
		goto a
	}
	fw = fv
	fx = cJ
	fy = cK
	goto aC
cj:
	fu = 8
	goto ck
aD:
	be = e + 1
	it = int32(*(*uint16)(unsafe.Add(a, uint32(E)+20)))
	if be == it {
		cR = L
		cS = x
		cT = aK
		cU = av
		cV = b
		cW = p
		cX = be
		goto m
	}
	if 128 <= uint32(D) {
		goto cl
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[7]))))
	bf = iu
cm:
	bI = p + bf
	if uint32(L) < uint32(bI) {
		cR = L
		cS = x
		cT = bf
		cU = av
		cV = b
		cW = bI
		cX = be
		goto m
	}
	fz = b + 40
	fA = x
	gx = base.I64_extend_i32_u(D)
cn:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bg = fA + 1
	gy = int64(uint64(gx) >> 7)
	if gy != 0 {
		fA = bg
		gx = gy
		goto cn
	}
	fB = base.B2i32(uint32(bg) < uint32(bj))
	if uint32(bg) < uint32(bj) {
		I = L
		x = bg
		cf = D
		dU = bf
		dV = fB
		a2 = aw
		b = fz
		p = bI
		u = aC
		y = ax
		N = ay
		e = be
		v = aD
		F = az
		goto C
	}
	cL = bg
	cM = bf
	cN = fB
	cO = fz
	cP = bI
	cQ = be
	goto aE
cl:
	bf = int32(uint32(D-12) >> 1)
	goto cm
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 93943
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25228376
	bJ = d + 16
	goto aG
aH:
	m.StepsLeft = f - 1
	Fn2284(m, 11, 25303715, bJ)
	a = m.M
	f = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		aM = bJ
		aN = cL
		aO = D
		aP = cM
		aQ = cN
		aR = aw
		aS = cO
		aT = cP
		a0 = aC
		aU = ax
		aV = ay
		aW = cQ
		aX = B
		a1 = aD
		aY = az
		aZ = 4
		goto e
	}
	goto aI
aJ:
	iz = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(iz)
	X = 0
	Y = d
	goto c
aK:
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+26)) = uint8(iB)
	iC = int32(*(*int8)(unsafe.Add(a, uint32(E)+22)))
	X = iC
	Y = d
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 93781
	*(*int32)(unsafe.Add(a, uint32(d))) = 25228376
	goto aN
aO:
	m.StepsLeft = f - 1
	Fn2284(m, 11, 25303715, d)
	a = m.M
	f = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		aM = fC
		aN = fD
		aO = cY
		aP = cZ
		aQ = fE
		aR = fF
		aS = c0
		aT = fG
		a0 = fS
		aU = fH
		aV = fI
		aW = c1
		aX = fJ
		a1 = fT
		aY = fK
		aZ = 5
		goto e
	}
	goto aP
aQ:
	iH = 11
	*(*uint8)(unsafe.Add(a, uint32(E)+23)) = uint8(iH)
	X = 0
	Y = d
	goto c
aR:
	fL = h
	goto aS
aT:
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+16))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+iL))))
	if c2 == 0 {
		X = aA
		Y = aL
		goto c
	}
	if c2&2 != 0 {
		goto co
	}
cp:
	fN = 0 - aA
	goto aU
co:
	if bM != 0 {
		goto cq
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	fM = iM & 1
cr:
	if fM == c2&1 {
		X = aA
		Y = aL
		goto c
	}
	goto cp
cq:
	fM = 1
	goto cr
aV:
	m.G0 = Y + 112
	m.StepsLeft = f
	return X
}
func Fn3446(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, y, D, a1, q, d, ab, E, a2, F, a3, ac, ad, G, a4 int64
	var h, ae, c, H, af, ag, I, a5, i, ah, J, ai, aj, K, a6, j int64
	var ak, L, al, N, a7, k, O int64
	var a8, am, a9, an, P, ao, ba, ap, r, aq, bb, ar, bc, as, Q, at int32
	var bd, au, s, av, be, aw, bf, ax, R, ay, bg, az, aA, bh, z, aB int32
	var S, l, t, aC, bi, aD, bj, aE, T, aF, bk, aG, bl, e, aH, bm int32
	var bn, U, A, aI, V, n, u, aJ, bo, aK, bp, aL, W, aM, bq, aN int32
	var br, f, aO, bs, v, B, aP, X, o, w, aQ, bt, aR, bu, aS, Y int32
	var aT, bv, aU, bw, g, aV, bx, Z, x, aW, by, aX, bz, aY, aa, aZ int32
	var bA, a0 int32
	p = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a8 != 179 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == a9 {
		y = 1
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if an < 2 {
		goto g
	}
	P = l0 + 12
	C = 1
	ao = an - 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if am == ba {
		y = int64(1) << (uint(C) % 64)
		goto h
	}
	ap = ao - 1
	if ap != 0 {
		P = P + 4
		C = C + 1
		ao = ap
		goto s
	}
g:
	y = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto t
	}
	d = y
u:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aA&4096 != 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		c = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB <= 0 {
		c = d
		goto a
	}
	S = 0
	ac = 0
	l = aB
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(z+8+S<<4)))
	if t == 0 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi != 168 {
		goto i
	}
	if aC&32 != 0 {
		goto i
	}
	ad = 1
	aD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD == bj {
		h = ad
		e = l
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE < 2 {
		goto z
	}
	T = l0 + 12
	G = ad
	aF = aE - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if aD == bk {
		goto B
	}
	aG = aF - 1
	if aG != 0 {
		T = T + 4
		G = G + 1
		aF = aG
		goto A
	}
	h = 0
	e = l
b:
	ae = h | ac
	aH = S + 1
	if aH < e {
		S = aH
		ac = ae
		l = e
		goto x
	}
	c = d | ae
a:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bm - 169 {
	case 0, 3:
		goto C
	default:
		O = c
	}
j:
	m.StepsLeft = b
	return O
t:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bb != 168 {
		goto k
	}
	if aq&32 != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == bc {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 2 {
		q = p
		goto f
	}
	Q = l0 + 12
	D = 1
	at = as - 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ar == bd {
		goto F
	}
	au = at - 1
	if au != 0 {
		Q = Q + 4
		D = D + 1
		at = au
		goto E
	}
	q = p
f:
	d = y | q
	goto u
k:
	if aq&8454144 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a1 = Fn3446(m, l0, r)
	a = m.M
	b = m.StepsLeft
	q = a1
	goto f
D:
	q = 1
	goto f
F:
	q = int64(1) << (uint(D) % 64)
	goto f
G:
	q = p
	goto f
v:
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if be != 168 {
		goto l
	}
	if av&32 != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == bf {
		goto H
	}
	ab = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ax < 2 {
		F = ab
		goto m
	}
	R = l0 + 12
	E = 1
	ay = ax - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if aw == bg {
		goto J
	}
	az = ay - 1
	if az != 0 {
		R = R + 4
		E = E + 1
		ay = az
		goto I
	}
	F = ab
m:
	c = d | F
	goto a
l:
	if av&8454144 != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn3446(m, l0, s)
	a = m.M
	b = m.StepsLeft
	F = a2
	goto m
H:
	c = d | 1
	goto a
J:
	c = int64(1)<<(uint(E)%64) | d
	goto a
w:
	if aA&64 != 0 {
		goto K
	}
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	a3 = Fn3464(m, l0, bh)
	a = m.M
	b = m.StepsLeft
	c = a3 | d
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto L
y:
	h = 0
	e = l
	goto b
i:
	if aC&8454144 != 0 {
		h = 0
		e = l
		goto b
	}
	m.StepsLeft = b - 1
	a4 = Fn3446(m, l0, t)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	h = a4
	e = bl
	goto b
z:
	h = 0
	e = l
	goto b
B:
	h = int64(1) << (uint(G) % 64)
	e = l
	goto b
C:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bn&1 == 0 {
		O = c
		goto j
	}
	H = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if A == 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI <= 0 {
		v = U
		J = p
		goto n
	}
	V = 0
	n = aI
	af = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(A+8+V<<4)))
	if u == 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bo != 168 {
		goto o
	}
	if aJ&32 != 0 {
		goto o
	}
	ag = 1
	aK = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK == bp {
		i = ag
		f = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aL < 2 {
		goto P
	}
	W = l0 + 12
	I = ag
	aM = aL - 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if aK == bq {
		goto R
	}
	aN = aM - 1
	if aN != 0 {
		W = W + 4
		I = I + 1
		aM = aN
		goto Q
	}
	i = 0
	f = n
c:
	ah = i | af
	aO = V + 1
	if aO < f {
		V = aO
		n = f
		af = ah
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	v = bs
	J = ah
n:
	B = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if B == 0 {
		Z = v
		L = H
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if aP <= 0 {
		Z = v
		L = H
		goto p
	}
	X = 0
	ai = H
	o = aP
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(B+8+X<<4)))
	if w == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bt != 168 {
		goto q
	}
	if aQ&32 != 0 {
		goto q
	}
	aj = 1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aR == bu {
		j = aj
		g = o
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS < 2 {
		goto U
	}
	Y = l0 + 12
	K = aj
	aT = aS - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aR == bv {
		goto W
	}
	aU = aT - 1
	if aU != 0 {
		Y = Y + 4
		K = K + 1
		aT = aU
		goto V
	}
	j = 0
	g = o
d:
	ak = j | ai
	aV = X + 1
	if aV < g {
		X = aV
		ai = ak
		o = g
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Z = bx
	L = ak
p:
	x = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if x == 0 {
		k = 0
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if by != 168 {
		goto r
	}
	if aW&32 != 0 {
		goto r
	}
	al = 1
	aX = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aX == bz {
		k = al
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY < 2 {
		k = 0
		goto e
	}
	aa = l0 + 12
	N = al
	aZ = aY - 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aX == bA {
		k = int64(1) << (uint(N) % 64)
		goto e
	}
	a0 = aZ - 1
	if a0 != 0 {
		aa = aa + 4
		N = N + 1
		aZ = a0
		goto X
	}
	k = 0
e:
	O = k | (L | J) | c
	goto j
M:
	v = U
	J = p
	goto n
O:
	i = 0
	f = n
	goto c
o:
	if aJ&8454144 != 0 {
		i = 0
		f = n
		goto c
	}
	m.StepsLeft = b - 1
	a5 = Fn3446(m, l0, u)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	i = a5
	f = br
	goto c
P:
	i = 0
	f = n
	goto c
R:
	i = int64(1) << (uint(I) % 64)
	f = n
	goto c
T:
	j = 0
	g = o
	goto d
q:
	if aQ&8454144 != 0 {
		j = 0
		g = o
		goto d
	}
	m.StepsLeft = b - 1
	a6 = Fn3446(m, l0, w)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	j = a6
	g = bw
	goto d
U:
	j = 0
	g = o
	goto d
W:
	j = int64(1) << (uint(K) % 64)
	g = o
	goto d
r:
	if aW&8454144 != 0 {
		k = 0
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn3446(m, l0, x)
	a = m.M
	b = m.StepsLeft
	k = a7
	goto e
}
func Fn3464(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, H, I, ap, Q, j, y, aq, bn, ar, bo, as, R, at, bp int32
	var au, bq, e, av, J, aw, S, k, z, ax, br, ay, bs, az, T, aA int32
	var bt, aB, bu, f, aC, K, aD, U, l, A, aE, bv, aF, bw, aG, V int32
	var aH, bx, aI, by, g, aJ, B, aK, bz, aL, bA, aM, W, aN, bB, aO int32
	var C, aP, bC, aQ, bD, aR, X, aS, bE, aT, bF, Y, w, aU, bG, bH int32
	var bI, c, D, aV, bJ, aW, bK, aX, Z, aY, bL, aZ, bM, n, a0, L int32
	var a1, aa, o, E, a2, bN, a3, bO, a4, ab, a5, bP, a6, bQ, h, a7 int32
	var a8, bR, a9 int32
	var N, ba, bb, ac, bS, p, bc, ad, x, bd, be, ae, bT, q, bf, af int64
	var bg, bh, ag, bU, r, bi, ah, ai, bV, s, bj, aj, bW, t, ak, al int64
	var bX, am, O, an, bY, u, F, bk, bl, ao, bZ, v, bm, G, P int64
	if l1 == 0 {
		goto t
	}
	i = l0 + 12
	d = l1
	N = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		ad = N
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap <= 0 {
		ad = N
		goto i
	}
	Q = 0
	ba = 0
	j = ap
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(I+8+Q<<4)))
	if y == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bn != 168 {
		goto j
	}
	if aq&32 != 0 {
		goto j
	}
	bb = 1
	ar = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == bo {
		p = bb
		e = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 2 {
		goto x
	}
	R = i
	ac = bb
	at = as - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar == bp {
		goto z
	}
	au = at - 1
	if au != 0 {
		R = R + 4
		ac = ac + 1
		at = au
		goto y
	}
	p = 0
	e = j
a:
	bc = p | ba
	av = Q + 1
	if av < e {
		Q = av
		ba = bc
		j = e
		goto v
	}
	ad = bc | N
i:
	x = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if J == 0 {
		af = x
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw <= 0 {
		af = x
		goto k
	}
	S = 0
	bd = x
	k = aw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(J+8+S<<4)))
	if z == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br != 168 {
		goto l
	}
	if ax&32 != 0 {
		goto l
	}
	be = 1
	ay = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay == bs {
		q = be
		f = k
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az < 2 {
		goto C
	}
	T = i
	ae = be
	aA = az - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay == bt {
		goto E
	}
	aB = aA - 1
	if aB != 0 {
		T = T + 4
		ae = ae + 1
		aA = aB
		goto D
	}
	q = 0
	f = k
b:
	bf = q | bd
	aC = S + 1
	if aC < f {
		S = aC
		bd = bf
		k = f
		goto A
	}
	af = bf
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if K == 0 {
		ah = x
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if aD <= 0 {
		ah = x
		goto m
	}
	U = 0
	l = aD
	bg = x
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(K+8+U<<4)))
	if A == 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bv != 168 {
		goto n
	}
	if aE&32 != 0 {
		goto n
	}
	bh = 1
	aF = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == bw {
		r = bh
		g = l
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG < 2 {
		goto H
	}
	V = i
	ag = bh
	aH = aG - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if aF == bx {
		goto J
	}
	aI = aH - 1
	if aI != 0 {
		V = V + 4
		ag = ag + 1
		aH = aI
		goto I
	}
	r = 0
	g = l
c:
	bi = r | bg
	aJ = U + 1
	if aJ < g {
		U = aJ
		l = g
		bg = bi
		goto F
	}
	ah = bi
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		s = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bz != 168 {
		goto o
	}
	if aK&32 != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL == bA {
		s = 1
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM < 2 {
		s = 0
		goto d
	}
	W = i
	ai = 1
	aN = aM - 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	if aL == bB {
		s = int64(1) << (uint(ai) % 64)
		goto d
	}
	aO = aN - 1
	if aO != 0 {
		W = W + 4
		ai = ai + 1
		aN = aO
		goto K
	}
	s = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if C == 0 {
		t = 0
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bC != 168 {
		goto p
	}
	if aP&32 != 0 {
		goto p
	}
	bj = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bD {
		t = bj
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		t = 0
		goto e
	}
	X = i
	aS = aR - 1
	aj = bj
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == bE {
		t = int64(1) << (uint(aj) % 64)
		goto e
	}
	aT = aS - 1
	if aT != 0 {
		X = X + 4
		aS = aT
		aj = aj + 1
		goto L
	}
	t = 0
e:
	ak = t | (af | ad | ah | s)
	if H == 0 {
		P = ak
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if bF <= 0 {
		P = ak
		goto q
	}
	Y = 0
	al = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = H + 8 + Y*48
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	if aU&4 != 0 {
		goto N
	}
	c = aU
	am = al
O:
	if c&2048 == 0 {
		goto P
	}
	a0 = c
	F = am
Q:
	if a0&8 == 0 {
		G = F
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if L == 0 {
		G = F
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1 <= 0 {
		G = F
		goto h
	}
	aa = 0
	bk = 0
	o = a1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(L+8+aa<<4)))
	if E == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bN != 168 {
		goto r
	}
	if a2&32 != 0 {
		goto r
	}
	bl = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == bO {
		v = bl
		h = o
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a4 < 2 {
		goto T
	}
	ab = i
	ao = bl
	a5 = a4 - 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a3 == bP {
		goto V
	}
	a6 = a5 - 1
	if a6 != 0 {
		ab = ab + 4
		ao = ao + 1
		a5 = a6
		goto U
	}
	v = 0
	h = o
f:
	bm = v | bk
	a7 = aa + 1
	if a7 < h {
		aa = a7
		bk = bm
		o = h
		goto R
	}
	G = bm | F
h:
	a8 = Y + 1
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < bR {
		Y = a8
		al = G
		goto M
	}
	P = G
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a9 != 0 {
		d = a9
		N = P
		goto u
	}
	m.StepsLeft = b
	return P
t:
	m.StepsLeft = b
	return 0
w:
	p = 0
	e = j
	goto a
j:
	if aq&8454144 != 0 {
		p = 0
		e = j
		goto a
	}
	m.StepsLeft = b - 1
	bS = Fn3446(m, l0, y)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	p = bS
	e = bq
	goto a
x:
	p = 0
	e = j
	goto a
z:
	p = int64(1) << (uint(ac) % 64)
	e = j
	goto a
B:
	q = 0
	f = k
	goto b
l:
	if ax&8454144 != 0 {
		q = 0
		f = k
		goto b
	}
	m.StepsLeft = b - 1
	bT = Fn3446(m, l0, z)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	q = bT
	f = bu
	goto b
C:
	q = 0
	f = k
	goto b
E:
	q = int64(1) << (uint(ae) % 64)
	f = k
	goto b
G:
	r = 0
	g = l
	goto c
n:
	if aE&8454144 != 0 {
		r = 0
		g = l
		goto c
	}
	m.StepsLeft = b - 1
	bU = Fn3446(m, l0, A)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	r = bU
	g = by
	goto c
H:
	r = 0
	g = l
	goto c
J:
	r = int64(1) << (uint(ag) % 64)
	g = l
	goto c
o:
	if aK&8454144 != 0 {
		s = 0
		goto d
	}
	m.StepsLeft = b - 1
	bV = Fn3446(m, l0, B)
	a = m.M
	b = m.StepsLeft
	s = bV
	goto d
p:
	if aP&8454144 != 0 {
		t = 0
		goto e
	}
	m.StepsLeft = b - 1
	bW = Fn3446(m, l0, C)
	a = m.M
	b = m.StepsLeft
	t = bW
	goto e
N:
	bG = *(*int32)(unsafe.Add(a, uint32(w)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	bX = Fn3464(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	c = bI
	am = bX | al
	goto O
P:
	O = 0
	D = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if D == 0 {
		n = c
		u = O
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bJ != 168 {
		goto s
	}
	if aV&32 != 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == bK {
		goto W
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		n = c
		u = O
		goto g
	}
	an = 1
	Z = i
	aY = aX - 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aW == bL {
		goto Y
	}
	aZ = aY - 1
	if aZ != 0 {
		an = an + 1
		Z = Z + 4
		aY = aZ
		goto X
	}
	n = c
	u = O
g:
	a0 = n
	F = u | am
	goto Q
s:
	if aV&8454144 != 0 {
		n = c
		u = O
		goto g
	}
	m.StepsLeft = b - 1
	bY = Fn3446(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	n = bM
	u = bY
	goto g
W:
	n = c
	u = 1
	goto g
Y:
	n = c
	u = int64(1) << (uint(an) % 64)
	goto g
S:
	v = 0
	h = o
	goto f
r:
	if a2&8454144 != 0 {
		v = 0
		h = o
		goto f
	}
	m.StepsLeft = b - 1
	bZ = Fn3446(m, l0, E)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	v = bZ
	h = bQ
	goto f
T:
	v = 0
	h = o
	goto f
V:
	v = int64(1) << (uint(ao) % 64)
	h = o
	goto f
}
func Fn3766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, iF, iG, iH, iI, iJ, E, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var fc, b1, fd, dZ, fe, d0, ff, fg, fh, iT, iU, iV, iW, iX, iY, iZ int32
	var fi, i0, i1, fj, d1, d2, i2, fk, aO, af, aP, aQ, fl, Q, fm, fn int32
	var aR, aS, i3, fo, fp, aT, aU, ag, i4, fq, b2, fr, fs, ft, fu, fv int32
	var aV, ah, aW, aX, fw, R, fx, fy, aY, aZ, i5, fz, fA, a0, a1, ai int32
	var i6, fB, b3, fC, fD, fE, fF, fG, a2, aj, a3, a4, fH, S, fI, fJ int32
	var a5, a6, i7, fK, fL, a7, a8, ak, i8, fM, b4, fN, fO, fP, fQ, fR int32
	var a9, al, ba, bb, fS, T, fT, fU, bc, bd, i9, fV, fW, be, bf, am int32
	var ja, fX, b5, fY, fZ, f0, f1, f2, bg, an, bh, bi, f3, U, f4, f5 int32
	var bj, bk, jb, f6, f7, bl, bm, ao, jc, f8, b6, f9, ga, gb, gc, gd int32
	var i, ap, bn, h, ge, V, gf, gg, k, g, jd, gh, gi, bo, bp, aq int32
	var je, gj, b7, gk, gl, gm, gn, gp, ar, bq, gq, W, gr, gs, jf, gt int32
	var gu, br, bs, as, jg, gv, b8, gw, gx, gy, gz, gA, at, j, gB, X int32
	var gC, gD, jh, gE, gF, bt, bu, au, ji, gG, b9, gH, gI, gJ, gK, gL int32
	var bv, gM, N, gN, gO, jj, gP, gQ, av, aw, ax, jk, bw, jl, gR, jm int32
	var jn, jo, jp, jq, jr, js, bx, jt, ju, jv, jw, jx, jy, jz, gS, jA int32
	var jB, jC, gT, gU, jD, jE, jF, jG, jH, jI, jJ, jK, jL, gV, jM, jN int32
	var jO, jP, jQ, d3, jR, ca, jS, jT, gW, d4, jU, ay, gX, d5, d6, jV int32
	var d7, gY, jW, gZ, g0, d8, d9, ea, jX, g1, eb, cb, az, aA, jY, by int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, bz, j7, j8, j9, ka, kb, kc, kd int32
	var g2, ke, kf, kg, g3, g4, kh, ki, kj, kk, kl, km, kn, ko, kp, g5 int32
	var kq, kr, ks, kt, ku, ec, g6, kv, cc, kw, kx, g7, ed, ky, O, kz int32
	var cd, ee, bA, ce, kA, kB, g8, kC, cf, kD, kE, kF, cg, kG, g9, ha int32
	var ch, ci, cj, ck, cl, cm, kH, hb, P, hc, hd, aB, aC, kI, ef, aD int32
	var cn, eg, kJ, eh, he, kK, kL, hf, ei, ej, ek, kM, hg, kN, kO, hh int32
	var co, aE, kP, aF, aG, kQ, kR, kS, Y, kT, kU, cp, kV, kW, kX, kY int32
	var cq, kZ, k0, k1, k2, k3, hi, cr, cs, ct, cu, cv, cw, k4, hj, D int32
	var el, em, en, eo, k5, cx, k6, hk, k7, k8, k9, la, ep, lb, Z, hl int32
	var hm, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, lc, cI, hn, y, aa int32
	var ho, eq, er, es, et, ab, ld, hp, cJ, cK, le, hq, lf, lg, lh, hr int32
	var hs, bB, li, cL, eu, lj, lk, ht, bC, ll, lm, ln, lo, cM, hu, hv int32
	var hw, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, lp, cX, hx, z, G int32
	var hy, ev, ew, ex, ey, H, lq, hz, cY, cZ, lr, hA, ls, lt, lu, hB int32
	var hC, bD, lv, aH, bE, lw, lx, hD, bF, ly, lz, lA, lB, hE, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, lC, bG, hF, A, ac, hG, ez, eA int32
	var da, db, ad, lD, hH, dc, dd, lE, hI, lF, lG, lH, hJ, hK, aI, lI int32
	var de, eB, hL, hM, eC, lJ, lK, hN, bH, lL, lM, lN, lO, eD, hO, df int32
	var bI, aJ, bJ, aK, bK, bL, bM, bN, bO, aL, lP, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, lQ, dq, hP, B, I, hQ, eE, eF, eG, eH, J int32
	var lR, hR, dr, ds, lS, hS, lT, lU, lV, hT, hU, bP, lW, aM, bQ, lX int32
	var lY, hV, bR, lZ, l4, l5, l6, hW, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, l7, dD, hX, C, K, hY, eI, eJ, eK, eL, L, l8, hZ, dE int32
	var dF, l9, h0, ma, mb, mc, h1, h2, bS, md, aN, bT, me, mf, h3, bU int32
	var mg, mh, mi, mj, h4, eM, dG, eN, dH, eO, dI, eP, eQ, eR, dJ, mk int32
	var dK, dL, dM, dN, ml, h5, h6, f, c, d, e, mm, h7, h8, h9, ia int32
	var mn, ib, ic, mo, n, o, p, q, r, s, t, u, v, w, mp, mq int32
	var mr, ms, mt, mu, F, mv, mw, mx int32
	var my, id, bV, bW, bX, bY, bZ, l, ie, ig, mz, mA, eS, ih, ii, mB int64
	var mC, eT, mD, ij, dO, mE, ik, eU, il, mF, mG, eV, dP, im, in, dQ int64
	var io, eW, mH, mI, eX, dR, ip, iq, dS, ir, eY, mJ, mK, eZ, dT, is int64
	var it, dU, iu, e0, iv, mL, mM, e1, b0, dV, iw, ix, dW, iy, e2, mN int64
	var mO, e3, dX, iz, iA, dY, iB, e4, mP, mQ, e5, e6, x int64
	var e7, e8, e9, fa, iC, fb, iD, iE float64
	_, _, _, _, _ = lo, lB, lO, l6, mj
	ae = 0
	iF = m.G1
	if iF == 2 {
		goto D
	}
	fc = l0
	b1 = l1
	fd = l2
	dZ = l3
	fe = ae
	d0 = ae
	id = 0
	ff = ae
	fg = ae
	fh = ae
E:
	iT = m.G1
	if iT == 2 {
		goto F
	}
	fi = ae
G:
	i0 = m.G1
	if i0 == 0 {
		goto H
	}
	d1 = fe
	d2 = fh
I:
	i2 = m.G1
	if i2 == 0 {
		goto J
	}
	fk = d0
K:
	aO = fc
	af = b1
	aP = fd
	aQ = dZ
	fl = d1
	Q = fk
	bV = id
	fm = ff
	fn = fg
	aR = fi
	aS = d2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto M
	}
	aT = fl
	aU = fm
	ag = fn
N:
	i4 = m.G1
	if i4 == 0 {
		goto O
	}
	ft = aT
	fu = Q
	fv = aU
P:
	aV = aO
	ah = af
	aW = aP
	aX = aQ
	fw = ft
	R = fu
	bW = bV
	fx = fv
	fy = ag
	aY = aR
	aZ = aS
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = m.G1
	if i5 == 0 {
		goto R
	}
	a0 = fw
	a1 = fx
	ai = fy
S:
	i6 = m.G1
	if i6 == 0 {
		goto T
	}
	fE = a0
	fF = R
	fG = a1
U:
	a2 = aV
	aj = ah
	a3 = aW
	a4 = aX
	fH = fE
	S = fF
	bX = bW
	fI = fG
	fJ = ai
	a5 = aY
	a6 = aZ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = m.G1
	if i7 == 0 {
		goto W
	}
	a7 = fH
	a8 = fI
	ak = fJ
X:
	i8 = m.G1
	if i8 == 0 {
		goto Y
	}
	fP = a7
	fQ = S
	fR = a8
Z:
	a9 = a2
	al = aj
	ba = a3
	bb = a4
	fS = fP
	T = fQ
	bY = bX
	fT = fR
	fU = ak
	bc = a5
	bd = a6
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = m.G1
	if i9 == 0 {
		goto ab
	}
	be = fS
	bf = fT
	am = fU
ac:
	ja = m.G1
	if ja == 0 {
		goto ad
	}
	f0 = be
	f1 = T
	f2 = bf
ae:
	bg = a9
	an = al
	bh = ba
	bi = bb
	f3 = f0
	U = f1
	bZ = bY
	f4 = f2
	f5 = am
	bj = bc
	bk = bd
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = m.G1
	if jb == 0 {
		goto ag
	}
	bl = f3
	bm = f4
	ao = f5
ah:
	jc = m.G1
	if jc == 0 {
		goto ai
	}
	gb = bl
	gc = U
	gd = bm
aj:
	i = bg
	ap = an
	bn = bh
	h = bi
	ge = gb
	V = gc
	l = bZ
	gf = gd
	gg = ao
	k = bj
	g = bk
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = m.G1
	if jd == 0 {
		goto al
	}
	bo = ge
	bp = gf
	aq = gg
am:
	je = m.G1
	if je == 0 {
		goto an
	}
	gm = bo
	gn = V
	gp = bp
ao:
	ar = ap
	bq = bn
	gq = gm
	W = gn
	gr = gp
	gs = aq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto aq
	}
	br = gq
	bs = gr
	as = gs
ar:
	jg = m.G1
	if jg == 0 {
		goto as
	}
	gy = br
	gz = W
	gA = bs
at:
	at = ar
	j = bq
	gB = gy
	X = gz
	gC = gA
	gD = as
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if jh == 0 {
		goto av
	}
	bt = gB
	bu = gC
	au = gD
aw:
	ji = m.G1
	if ji == 0 {
		goto ax
	}
	gJ = bt
	gK = X
	gL = bu
ay:
	bv = at
	gM = gJ
	N = gK
	gN = gL
	gO = au
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = m.G1
	if jj == 0 {
		goto aA
	}
	av = gM
	aw = gN
	ax = gO
aB:
	jk = m.G1
	if jk == 0 {
		goto aC
	}
	bw = bv
aD:
	jl = m.G1
	gR = 0
	if base.B2i32(jl == gR)|base.B2i32(k == gR) != 0 {
		goto aE
	}
	ca = av
aF:
	jS = m.G1
	if jS == 0 {
		goto aG
	}
	d5 = bw
	d6 = ca
aH:
	jV = m.G1
	if jV == 0 {
		goto aI
	}
	gZ = d6
	g0 = aw
aJ:
	d8 = d5
	d9 = gZ
	ea = g0
aK:
	jX = m.G1
	if jX == 0 {
		goto aL
	}
	g1 = d8
	eb = d9
	cb = N
	az = ea
	aA = ax
aM:
	jY = m.G1
	if jY != 0 {
		goto aN
	}
	by = 1
aO:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(k == 1) != 0 {
		goto aP
	}
	cc = eb
aQ:
	kw = m.G1
	if kw == 0 {
		goto aR
	}
	cd = by
	ee = j
	bA = cc
	ce = cb
aS:
	kA = m.G1
	if kA == 0 {
		goto aT
	}
	cf = cd
aU:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(k == 2) != 0 {
		goto aV
	}
aW:
	kF = m.G1
	if kF == 0 {
		goto aX
	}
	cg = cf
h:
	kG = m.G1
	if kG == 0 {
		goto aY
	}
	ch = cg
	ci = ee
	cj = bA
	ck = ce
	cl = az
	cm = aA
n:
	kH = m.G1
	if kH == 0 {
		goto aZ
	}
	hb = ch
	P = ci
	hc = cj
	hd = ck
	aB = cl
	aC = cm
a0:
	kI = m.G1
	if kI == 0 {
		goto a1
	}
	aD = hb
	cn = hc
	eg = hd
a2:
	kJ = m.G1
	if kJ == 0 {
		goto a3
	}
	ej = cn
	ek = eg
a4:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(k == 3) != 0 {
		goto a5
	}
	hh = ek
a6:
	co = ej
	aE = hh
i:
	kP = m.G1
	if kP == 0 {
		goto a7
	}
	aF = P
	aG = co
a8:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(k == 4) != 0 {
		goto a9
	}
	Y = aE
ba:
	kT = m.G1
	if kT == 0 {
		goto bb
	}
	cp = aD
bc:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(k == 5) != 0 {
		goto bd
	}
be:
	kX = m.G1
	if kX == 0 {
		goto bf
	}
	cq = cp
bg:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(k == 6) != 0 {
		goto bh
	}
bi:
	k1 = m.G1
	if k1 == 0 {
		goto bj
	}
	cr = cq
	cs = aF
	ct = aG
	cu = Y
	cv = aB
	cw = aC
o:
	k4 = m.G1
	if k4 == 0 {
		goto bk
	}
	hj = cr
	D = cs
	el = ct
	em = cu
	en = cv
	eo = cw
bl:
	k5 = m.G1
	if k5 == 0 {
		goto bm
	}
	cx = hj
	dO = l
bn:
	k6 = m.G1
	if cx != 0 {
		goto bo
	}
	hk = 1
bp:
	if hk != 0 {
		goto bq
	}
	eU = dO
br:
	la = m.G1
	if la == 0 {
		goto bs
	}
	cy = i
	cz = cx
	cA = D
	cB = h
	cC = el
	cD = em
	dP = eU
	cE = en
	cF = eo
	cG = k
	cH = g
p:
	lc = m.G1
	if lc == 0 {
		goto bt
	}
	cI = cy
	hn = cz
	y = cA
	aa = cB
	ho = cC
	eq = cD
	im = dP
	er = cE
	es = cF
	et = cG
	ab = cH
bu:
	ld = m.G1
	if ld == 0 {
		goto bv
	}
	cJ = hn
	cK = ho
	dQ = im
bw:
	le = m.G1
	if cJ != 0 {
		goto bx
	}
	hq = 1
by:
	if hq != 0 {
		goto bz
	}
	bB = cK
	eW = dQ
bA:
	li = m.G1
	if li == 0 {
		goto bB
	}
	cN = cI
	cO = cJ
	cP = y
	cQ = aa
	cR = bB
	cS = eq
	dR = eW
	cT = er
	cU = es
	cV = et
	cW = ab
q:
	lp = m.G1
	if lp == 0 {
		goto bC
	}
	cX = cN
	hx = cO
	z = cP
	G = cQ
	hy = cR
	ev = cS
	ip = dR
	ew = cT
	ex = cU
	ey = cV
	H = cW
bD:
	lq = m.G1
	if lq == 0 {
		goto bE
	}
	cY = hx
	cZ = hy
	dS = ip
bF:
	lr = m.G1
	if cY != 0 {
		goto bG
	}
	hA = 1
bH:
	if hA != 0 {
		goto bI
	}
	bD = cZ
	eY = dS
bJ:
	lv = m.G1
	if lv == 0 {
		goto bK
	}
	c0 = cX
	c1 = cY
	c2 = z
	c3 = G
	c4 = bD
	c5 = ev
	dT = eY
	c6 = ew
	c7 = ex
	c8 = ey
	c9 = H
r:
	lC = m.G1
	if lC == 0 {
		goto bL
	}
	bG = c0
	hF = c1
	A = c2
	ac = c3
	hG = c4
	ez = c5
	is = dT
	eA = c6
	da = c7
	db = c8
	ad = c9
bM:
	lD = m.G1
	if lD == 0 {
		goto bN
	}
	dc = hF
	dd = hG
	dU = is
bO:
	lE = m.G1
	if dc != 0 {
		goto bP
	}
	hI = 1
bQ:
	if hI != 0 {
		goto bR
	}
	aI = dd
	e0 = dU
bS:
	lI = m.G1
	if lI == 0 {
		goto bT
	}
	bI = bG
	aJ = dc
	bJ = A
	aK = ac
	bK = aI
	bL = ez
	b0 = e0
	bM = eA
	bN = da
	bO = db
	aL = ad
c:
	lP = m.G1
	if lP == 0 {
		goto bU
	}
	dg = bI
	dh = aJ
	di = bJ
	dj = aK
	dk = bK
	dl = bL
	dV = b0
	dm = bM
	dn = bN
	do = bO
	dp = aL
s:
	lQ = m.G1
	if lQ == 0 {
		goto bV
	}
	dq = dg
	hP = dh
	B = di
	I = dj
	hQ = dk
	eE = dl
	iw = dV
	eF = dm
	eG = dn
	eH = do
	J = dp
bW:
	lR = m.G1
	if lR == 0 {
		goto bX
	}
	dr = hP
	ds = hQ
	dW = iw
bY:
	lS = m.G1
	if dr != 0 {
		goto bZ
	}
	hS = 1
b0:
	if hS != 0 {
		goto b1
	}
	bP = ds
	e2 = dW
b2:
	lW = m.G1
	if lW == 0 {
		goto b3
	}
	dt = dq
	du = dr
	dv = B
	dw = I
	dx = bP
	dy = eE
	dX = e2
	dz = eF
	dA = eG
	dB = eH
	dC = J
t:
	l7 = m.G1
	if l7 == 0 {
		goto b4
	}
	dD = dt
	hX = du
	C = dv
	K = dw
	hY = dx
	eI = dy
	iz = dX
	eJ = dz
	eK = dA
	eL = dB
	L = dC
b5:
	l8 = m.G1
	if l8 == 0 {
		goto b6
	}
	dE = hX
	dF = hY
	dY = iz
b7:
	l9 = m.G1
	if dE != 0 {
		goto b8
	}
	h0 = 1
b9:
	if h0 != 0 {
		goto ca
	}
	bS = dF
	e4 = dY
cb:
	md = m.G1
	if md == 0 {
		goto cc
	}
	eM = dD
	dG = dE
	eN = C
	dH = K
	eO = bS
	dI = eI
	e6 = e4
	eP = eJ
	eQ = eK
	eR = eL
	dJ = L
u:
	mk = m.G1
	if mk == 0 {
		goto cd
	}
	dK = dG
	dL = dH
	dM = dI
	dN = dJ
j:
	ml = m.G1
	if ml == 0 {
		goto ce
	}
	h5 = dK
	h6 = dM
cf:
	f = h5
	c = dL
	d = h6
	e = dN
a:
	mm = m.G1
	if mm|c == 0 {
		ib = d
		ic = e
		goto cg
	}
	h7 = f
	h8 = c
	h9 = d
	ia = e
ch:
	mn = m.G1
	if mn == 0 {
		goto ci
	}
cj:
	ib = h9
	ic = ia
cg:
	mo = m.G1
	if mo == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 44
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	my = *(*int64)(unsafe.Add(a, uint32(E)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fc = iK
	b1 = iS
	fd = iL
	dZ = iM
	fe = iN
	d0 = iO
	id = my
	ff = iP
	fg = iQ
	fh = iR
	goto E
b:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = w
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = v
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 44
	m.StepsLeft = b
	return 0
F:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	fi = iZ
	goto G
H:
	i1 = m.G0
	fj = i1 - 16
	m.G0 = fj
	d1 = base.B2i32(b1 == 0)
	d2 = fj
	goto I
J:
	if d1 != 0 {
		dK = b1
		dL = dZ
		dM = d0
		dN = d2
		goto j
	}
	fk = 0
	goto K
M:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(af+Q))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[9]))))
	aT = fo
	aU = fp
	ag = base.B2i32(fo != fp)
	goto N
O:
	if ag == 0 {
		goto cl
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[10]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[10]))))
	fs = base.B2i32(b2 == fr)
	if b2 == fr {
		eM = aO
		dG = af
		eN = aP
		dH = aQ
		eO = fs
		dI = Q
		e6 = bV
		eP = b2
		eQ = ag
		eR = aR
		dJ = aS
		goto u
	}
	ft = fs
	fu = 0
	fv = b2
	goto P
cl:
	fq = base.B2i32(aT == 0)
	if aT == 0 {
		dD = aO
		hX = af
		C = aP
		K = aQ
		hY = fq
		eI = Q
		iz = bV
		eJ = aU
		eK = ag
		eL = aR
		L = aS
		goto b5
	}
	eM = aO
	dG = af
	eN = aP
	dH = aQ
	eO = fq
	dI = Q
	e6 = bV
	eP = aU
	eQ = ag
	eR = aR
	dJ = aS
	goto u
R:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+R))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[11]))))
	a0 = fz
	a1 = fA
	ai = base.B2i32(fz != fA)
	goto S
T:
	if ai == 0 {
		goto cm
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[10]))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[10]))))
	fD = base.B2i32(b3 == fC)
	if b3 == fC {
		dt = aV
		du = ah
		dv = aW
		dw = aX
		dx = fD
		dy = R
		dX = bW
		dz = b3
		dA = ai
		dB = aY
		dC = aZ
		goto t
	}
	fE = fD
	fF = 0
	fG = b3
	goto U
cm:
	fB = base.B2i32(a0 == 0)
	if a0 == 0 {
		dq = aV
		hP = ah
		B = aW
		I = aX
		hQ = fB
		eE = R
		iw = bW
		eF = a1
		eG = ai
		eH = aY
		J = aZ
		goto bW
	}
	dt = aV
	du = ah
	dv = aW
	dw = aX
	dx = fB
	dy = R
	dX = bW
	dz = a1
	dA = ai
	dB = aY
	dC = aZ
	goto t
W:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aj+S))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))))
	a7 = fK
	a8 = fL
	ak = base.B2i32(fK != fL)
	goto X
Y:
	if ak == 0 {
		goto cn
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[10]))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[10]))))
	fO = base.B2i32(b4 == fN)
	if b4 == fN {
		dg = a2
		dh = aj
		di = a3
		dj = a4
		dk = fO
		dl = S
		dV = bX
		dm = b4
		dn = ak
		do = a5
		dp = a6
		goto s
	}
	fP = fO
	fQ = 0
	fR = b4
	goto Z
cn:
	fM = base.B2i32(a7 == 0)
	if a7 == 0 {
		bG = a2
		hF = aj
		A = a3
		ac = a4
		hG = fM
		ez = S
		is = bX
		eA = a8
		da = ak
		db = a5
		ad = a6
		goto bM
	}
	dg = a2
	dh = aj
	di = a3
	dj = a4
	dk = fM
	dl = S
	dV = bX
	dm = a8
	dn = ak
	do = a5
	dp = a6
	goto s
ab:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(al+T))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[13]))))
	be = fV
	bf = fW
	am = base.B2i32(fV != fW)
	goto ac
ad:
	if am == 0 {
		goto co
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[10]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[10]))))
	fZ = base.B2i32(b5 == fY)
	if b5 == fY {
		c0 = a9
		c1 = al
		c2 = ba
		c3 = bb
		c4 = fZ
		c5 = T
		dT = bY
		c6 = b5
		c7 = am
		c8 = bc
		c9 = bd
		goto r
	}
	f0 = fZ
	f1 = 0
	f2 = b5
	goto ae
co:
	fX = base.B2i32(be == 0)
	if be == 0 {
		cX = a9
		hx = al
		z = ba
		G = bb
		hy = fX
		ev = T
		ip = bY
		ew = bf
		ex = am
		ey = bc
		H = bd
		goto bD
	}
	c0 = a9
	c1 = al
	c2 = ba
	c3 = bb
	c4 = fX
	c5 = T
	dT = bY
	c6 = bf
	c7 = am
	c8 = bc
	c9 = bd
	goto r
ag:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(an+U))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))))
	bl = f6
	bm = f7
	ao = base.B2i32(f6 != f7)
	goto ah
ai:
	if ao == 0 {
		goto cp
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[10]))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[10]))))
	ga = base.B2i32(b6 == f9)
	if b6 == f9 {
		cN = bg
		cO = an
		cP = bh
		cQ = bi
		cR = ga
		cS = U
		dR = bZ
		cT = b6
		cU = ao
		cV = bj
		cW = bk
		goto q
	}
	gb = ga
	gc = 0
	gd = b6
	goto aj
cp:
	f8 = base.B2i32(bl == 0)
	if bl == 0 {
		cI = bg
		hn = an
		y = bh
		aa = bi
		ho = f8
		eq = U
		im = bZ
		er = bm
		es = ao
		et = bj
		ab = bk
		goto bu
	}
	cN = bg
	cO = an
	cP = bh
	cQ = bi
	cR = f8
	cS = U
	dR = bZ
	cT = bm
	cU = ao
	cV = bj
	cW = bk
	goto q
al:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ap+V))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[15]))))
	bo = gh
	bp = gi
	aq = base.B2i32(gh != gi)
	goto am
an:
	if aq == 0 {
		goto cq
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[10]))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[10]))))
	gl = base.B2i32(b7 == gk)
	if b7 == gk {
		cy = i
		cz = ap
		cA = bn
		cB = h
		cC = gl
		cD = V
		dP = l
		cE = b7
		cF = aq
		cG = k
		cH = g
		goto p
	}
	gm = gl
	gn = 0
	gp = b7
	goto ao
cq:
	gj = base.B2i32(bo == 0)
	if bo == 0 {
		hj = ap
		D = bn
		el = gj
		em = V
		en = bp
		eo = aq
		goto bl
	}
	cy = i
	cz = ap
	cA = bn
	cB = h
	cC = gj
	cD = V
	dP = l
	cE = bp
	cF = aq
	cG = k
	cH = g
	goto p
aq:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ar+W))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[16]))))
	br = gt
	bs = gu
	as = base.B2i32(gt != gu)
	goto ar
as:
	if as == 0 {
		goto cr
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[10]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[10]))))
	gx = base.B2i32(b8 == gw)
	if b8 == gw {
		cr = ar
		cs = bq
		ct = gx
		cu = W
		cv = b8
		cw = as
		goto o
	}
	gy = gx
	gz = 0
	gA = b8
	goto at
cr:
	gv = base.B2i32(br == 0)
	if br == 0 {
		hb = ar
		P = bq
		hc = gv
		hd = W
		aB = bs
		aC = as
		goto a0
	}
	cr = ar
	cs = bq
	ct = gv
	cu = W
	cv = bs
	cw = as
	goto o
av:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(at+X))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[17]))))
	bt = gE
	bu = gF
	au = base.B2i32(gE != gF)
	goto aw
ax:
	if au == 0 {
		goto cs
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[10]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[10]))))
	gI = base.B2i32(b9 == gH)
	if b9 == gH {
		ch = at
		ci = j
		cj = gI
		ck = X
		cl = b9
		cm = au
		goto n
	}
	gJ = gI
	gK = 0
	gL = b9
	goto ay
cs:
	gG = base.B2i32(bt == 0)
	if bt == 0 {
		g1 = at
		eb = gG
		cb = X
		az = bu
		aA = au
		goto aM
	}
	ch = at
	ci = j
	cj = gG
	ck = X
	cl = bu
	cm = au
	goto n
aA:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bv+N))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[18]))))
	av = gP
	aw = gQ
	ax = base.B2i32(gP != gQ)
	goto aB
aC:
	if ax != 0 {
		d5 = bv
		d6 = av
		goto aH
	}
	if av != 0 {
		d8 = bv
		d9 = av
		ea = aw
		goto aK
	}
	bw = 1
	goto aD
aE:
	jm = m.G1
	if jm == 2 {
		goto ct
	}
	bx = j
cu:
	jt = m.G1
	if jt == 2 {
		goto cv
	}
	gS = 0
cw:
	jA = m.G1
	if jA == 0 {
		goto cx
	}
cy:
	jC = m.G1
	gT = 0
	if base.B2i32(jC == gT)|base.B2i32(gS == gT) != 0 {
		goto cz
	}
cA:
	jE = m.G1
	if jE == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jR = m.G1
	if jR == 1 {
		n = i
		o = bw
		p = j
		q = h
		r = av
		s = N
		x = l
		t = aw
		u = ax
		v = g
		w = 0
		goto b
	}
	ca = d3
	goto aF
ct:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	bx = js
	goto cu
cC:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = gU
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	gV = 4
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + gV
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = bx
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + gV
	d3 = 0
	goto k
cv:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	gS = jz
	goto cw
cx:
	ie = int64(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	if int64(1)<<(uint(ie)%64)&1125899907104772 != 0 {
		goto cy
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ie&63))+uint32(_consts[19]))))
	d3 = jB
	goto k
cz:
	gU = 0
	m.StepsLeft = b - 1
	Fn2509(m, bx, gU)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cC
	}
	goto cA
cB:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF&63)+uint32(_consts[19]))))
	d3 = jG
	goto k
aG:
	jT = base.B2i32(ca != 1)
	if ca != 1 {
		bI = i
		aJ = bw
		bJ = j
		aK = h
		bK = jT
		bL = N
		b0 = l
		bM = aw
		bN = ax
		bO = k
		aL = g
		goto c
	}
	gW = 0
	ig = 0
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if d4&36 != 0 {
		goto cD
	}
	if d4&8 != 0 {
		goto cE
	}
	if d4&18 == 0 {
		eS = ig
		goto v
	}
	jU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jU == 0 {
		eS = ig
		goto v
	}
	m.StepsLeft = b - 1
	mA = Fn2309(m, j)
	a = m.M
	b = m.StepsLeft
	eS = mA
v:
	ay = base.I32_wrap_i64(eS)
d:
	if ay < 0 {
		f = bw
		c = h
		d = gW
		e = g
		goto a
	}
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = base.B2i32(ay != gX)
	f = gX
	c = h
	d = gW
	e = g
	goto a
cD:
	mz = *(*int64)(unsafe.Add(a, uint32(j)))
	ay = base.I32_wrap_i64(mz)
	goto d
cE:
	e7 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e7, float64(-9.223372036854775e+18)) != 0 {
		goto cF
	}
	if base.F64_gt(e7, float64(9.223372036854775e+18)) != 0 {
		goto cG
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e7))
	goto d
cF:
	ay = 0
	goto d
cG:
	ay = -1
	goto d
aI:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[10]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[10]))))
	jW = base.B2i32(d7 != gY)
	if d7 != gY {
		dK = d5
		dL = h
		dM = N
		dN = g
		goto j
	}
	gZ = jW
	g0 = d7
	goto aJ
aL:
	bv = d8
	gM = d9
	N = N + 1
	gN = ea
	gO = ax
	goto az
aN:
	by = g1
	goto aO
aP:
	j0 = m.G1
	if j0 == 2 {
		goto cH
	}
	bz = j
cI:
	j7 = m.G1
	if j7 == 2 {
		goto cJ
	}
	g2 = 0
cK:
	ke = m.G1
	if ke == 0 {
		goto cL
	}
cM:
	kg = m.G1
	g3 = 0
	if base.B2i32(kg == g3)|base.B2i32(g2 == g3) != 0 {
		goto cN
	}
cO:
	ki = m.G1
	if ki == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g6 = 1
	kv = m.G1
	if kv == g6 {
		n = i
		o = by
		p = j
		q = h
		r = eb
		s = cb
		x = l
		t = az
		u = aA
		v = g
		w = g6
		goto b
	}
	cc = ec
	goto aQ
cH:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	bz = j6
	goto cI
cQ:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = g4
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	g5 = 4
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + g5
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = bz
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + g5
	ec = 0
	goto l
cJ:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	g2 = kd
	goto cK
cL:
	ih = int64(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	if int64(1)<<(uint(ih)%64)&1125899907104772 != 0 {
		goto cM
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ih&63))+uint32(_consts[19]))))
	ec = kf
	goto l
cN:
	g4 = 0
	m.StepsLeft = b - 1
	Fn2509(m, bz, g4)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto cQ
	}
	goto cO
cP:
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj&63)+uint32(_consts[19]))))
	ec = kk
	goto l
aR:
	kx = base.B2i32(cc != 1)
	if cc != 1 {
		bI = i
		aJ = by
		bJ = j
		aK = h
		bK = kx
		bL = cb
		b0 = l
		bM = az
		bN = aA
		bO = k
		aL = g
		goto c
	}
	g7 = 0
	ii = 0
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if ed&36 != 0 {
		goto cR
	}
	if ed&8 != 0 {
		goto cS
	}
	if ed&18 == 0 {
		eT = ii
		goto w
	}
	ky = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ky == 0 {
		eT = ii
		goto w
	}
	m.StepsLeft = b - 1
	mC = Fn2309(m, j)
	a = m.M
	b = m.StepsLeft
	eT = mC
w:
	O = base.I32_wrap_i64(eT)
e:
	kz = base.B2i32(O < 0)
	if O < 0 {
		f = by
		c = h
		d = g7
		e = g
		goto a
	}
	cd = base.B2i32(O == 0)
	ee = kz
	bA = O
	ce = g7
	goto aS
cR:
	mB = *(*int64)(unsafe.Add(a, uint32(j)))
	O = base.I32_wrap_i64(mB)
	goto e
cS:
	e8 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e8, float64(-9.223372036854775e+18)) != 0 {
		goto cT
	}
	if base.F64_gt(e8, float64(9.223372036854775e+18)) != 0 {
		goto cU
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e8))
	goto e
cT:
	O = 0
	goto e
cU:
	O = -1
	goto e
aT:
	if cd != 0 {
		cg = cd
		goto h
	}
	kB = base.B2i32(h == 0)
	if h == 0 {
		cg = kB
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	kC = base.B2i32(g8 == 0)
	if g8 == 0 {
		cg = kC
		goto h
	}
	cf = 0
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3765(m, i, 25271504, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		n = i
		o = cf
		p = ee
		q = h
		r = bA
		s = ce
		x = l
		t = az
		u = aA
		v = g
		w = 2
		goto b
	}
	goto aW
aX:
	h7 = cf
	h8 = h
	h9 = 1
	ia = g
	goto ch
aY:
	g9 = 0
	ha = base.B2i32(bA != g9)
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = ha
	bI = i
	aJ = g9
	bJ = ha
	aK = h
	bK = bA
	bL = ce
	b0 = l
	bM = az
	bN = aA
	bO = k
	aL = g
	goto c
aZ:
	at = ch
	j = ci
	gB = cj
	X = ck + 1
	gC = cl
	gD = cm
	goto au
a1:
	ef = 0
	aD = ef
	cn = base.B2i32(P == ef)
	eg = ef
	goto a2
a3:
	if cn != 0 {
		co = cn
		aE = eg
		goto i
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(P)+16)))
	he = 514
	if eh&he != he {
		goto cV
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	if kK == 1 {
		kL = *(*int32)(unsafe.Add(a, uint32(P)+8))
		co = eh
		aE = kL
		goto i
	}
cV:
	hf = 0
	ei = eh & 1
	if ei != 0 {
		co = ei
		aE = hf
		goto i
	}
	ej = ei
	ek = hf
	goto a4
a5:
	hg = 1
	m.StepsLeft = b - 1
	kN = Fn2311(m, P, hg)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == hg {
		n = i
		o = aD
		p = P
		q = h
		r = ej
		s = ek
		x = l
		t = aB
		u = aC
		v = g
		w = 3
		goto b
	}
	hh = kN
	goto a6
a7:
	aF = g + 12
	aG = g + 8
	goto a8
a9:
	m.StepsLeft = b - 1
	kR = Fn3728(m, aE, aF, aG)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		n = i
		o = aD
		p = aF
		q = h
		r = aG
		s = aE
		x = l
		t = aB
		u = aC
		v = g
		w = 4
		goto b
	}
	Y = kR
	goto ba
bb:
	switch Y {
	case 0:
	case 1:
		dK = aD
		dL = h
		dM = Y
		dN = g
		goto j
	default:
		f = aD
		c = h
		d = Y
		e = g
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(i)+144))
	cp = kU
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn2304(m, cp)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		n = i
		o = cp
		p = aF
		q = h
		r = aG
		s = Y
		x = l
		t = aB
		u = aC
		v = g
		w = 5
		goto b
	}
	goto be
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(i)+148))
	cq = kY
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2304(m, cq)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		n = i
		o = cq
		p = aF
		q = h
		r = aG
		s = Y
		x = l
		t = aB
		u = aC
		v = g
		w = 6
		goto b
	}
	goto bi
bj:
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = k3
	hi = 0
	f = hi
	c = h
	d = hi
	e = g
	goto a
bk:
	ar = cr
	bq = cs
	gq = ct
	W = cu + 1
	gr = cv
	gs = cw
	goto ap
bm:
	mD = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ij = int64(1) << (uint(mD) % 64)
	cx = base.B2i32(ij&1125899907104772 == 0)
	dO = ij
	goto bn
bo:
	hk = k6
	goto bp
bq:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(k == 7) != 0 {
		goto cW
	}
cX:
	k9 = m.G1
	if k9 != 0 {
		goto cY
	}
	mE = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ik = int64(1) << (uint(mE) % 64)
cZ:
	eU = ik
	goto br
cW:
	m.StepsLeft = b - 1
	Fn2509(m, D, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		n = i
		o = cx
		p = D
		q = h
		r = el
		s = em
		x = dO
		t = en
		u = eo
		v = g
		w = 7
		goto b
	}
	goto cX
cY:
	ik = dO
	goto cZ
bs:
	if eU&1347440720 == 0 {
		goto c0
	}
	il = 0
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if ep&36 != 0 {
		goto c1
	}
	if ep&8 != 0 {
		goto c2
	}
	if ep&18 == 0 {
		eV = il
		goto x
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if lb == 0 {
		eV = il
		goto x
	}
	m.StepsLeft = b - 1
	mG = Fn2309(m, D)
	a = m.M
	b = m.StepsLeft
	eV = mG
x:
	Z = base.I32_wrap_i64(eV)
f:
	if 0 <= Z {
		goto c3
	}
	hm = 10
c4:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = hm
	f = 0
	c = h
	d = 0
	e = g
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 10
	f = 1
	c = h
	d = 0
	e = g
	goto a
c1:
	mF = *(*int64)(unsafe.Add(a, uint32(D)))
	Z = base.I32_wrap_i64(mF)
	goto f
c2:
	e9 = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(e9, float64(-9.223372036854775e+18)) != 0 {
		goto c5
	}
	if base.F64_gt(e9, float64(9.223372036854775e+18)) != 0 {
		goto c6
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e9))
	goto f
c5:
	Z = 0
	goto f
c6:
	Z = -1
	goto f
c3:
	if uint32(Z) <= 100 {
		goto c7
	}
	hl = 0
c8:
	hm = hl
	goto c4
c7:
	hl = Z
	goto c8
bt:
	i = cy
	ap = cz
	bn = cA
	h = cB
	ge = cC
	V = cD + 1
	l = dP
	gf = cE
	gg = cF
	k = cG
	g = cH
	goto ak
bv:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	in = int64(1) << (uint(base.I64_extend_i32_u(hp)) % 64)
	cJ = base.B2i32(in&1125899907104772 == 0)
	cK = hp
	dQ = in
	goto bw
bx:
	hq = le
	goto by
bz:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(et == 8) != 0 {
		goto c9
	}
da:
	lh = m.G1
	if lh != 0 {
		goto db
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	hs = hr
	io = int64(1) << (uint(base.I64_extend_i32_u(hr)) % 64)
dc:
	bB = hs
	eW = io
	goto bA
c9:
	m.StepsLeft = b - 1
	Fn2509(m, y, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		n = cI
		o = cJ
		p = y
		q = aa
		r = cK
		s = eq
		x = dQ
		t = er
		u = es
		v = ab
		w = 8
		goto b
	}
	goto da
db:
	hs = cK
	io = dQ
	goto dc
bB:
	cL = 0
	eu = 1
	if eW&1347440720 == 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if bB&36 != 0 {
		goto dd
	}
	if bB&8 != 0 {
		goto de
	}
	if bB&18 == 0 {
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if lj == 0 {
		goto g
	}
	lk = m.G0
	ht = 16
	bC = lk - ht
	m.G0 = bC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	m.StepsLeft = b - 1
	lo = Fn2511(m, ll, bC+8, lm, ln)
	a = m.M
	b = m.StepsLeft
	mI = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	m.G0 = bC + ht
	eX = mI
y:
	cM = base.I32_wrap_i64(eX)
	if cM < 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if uint32(cM) <= 1 {
		goto g
	}
	hu = 1999
	if uint32(hu) <= uint32(cM) {
		goto df
	}
	hv = cM
dg:
	hw = hv
dh:
	*(*int32)(unsafe.Add(a, uint32(cI)+132)) = hw
	f = 0
	c = aa
	d = cL
	e = ab
	goto a
g:
	hw = 16
	goto dh
dd:
	mH = *(*int64)(unsafe.Add(a, uint32(y)))
	eX = mH
	goto y
de:
	fa = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(fa, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(fa, float64(9.223372036854775e+18)) != 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	eX = base.I64_trunc_sat_f64_s(fa)
	goto y
df:
	hv = hu
	goto dg
bC:
	bg = cN
	an = cO
	bh = cP
	bi = cQ
	f3 = cR
	U = cS + 1
	bZ = dR
	f4 = cT
	f5 = cU
	bj = cV
	bk = cW
	goto af
bE:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	iq = int64(1) << (uint(base.I64_extend_i32_u(hz)) % 64)
	cY = base.B2i32(iq&1125899907104772 == 0)
	cZ = hz
	dS = iq
	goto bF
bG:
	hA = lr
	goto bH
bI:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(ey == 9) != 0 {
		goto di
	}
dj:
	lu = m.G1
	if lu != 0 {
		goto dk
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	hC = hB
	ir = int64(1) << (uint(base.I64_extend_i32_u(hB)) % 64)
dl:
	bD = hC
	eY = ir
	goto bJ
di:
	m.StepsLeft = b - 1
	Fn2509(m, z, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		n = cX
		o = cY
		p = z
		q = G
		r = cZ
		s = ev
		x = dS
		t = ew
		u = ex
		v = H
		w = 9
		goto b
	}
	goto dj
dk:
	hC = cZ
	ir = dS
	goto dl
bK:
	aH = 0
	bE = 1
	if eY&1347440720 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	if bD&36 != 0 {
		goto dm
	}
	if bD&8 != 0 {
		goto dn
	}
	if bD&18 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if lw == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lx = m.G0
	hD = 16
	bF = lx - hD
	m.G0 = bF
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	m.StepsLeft = b - 1
	lB = Fn2511(m, ly, bF+8, lz, lA)
	a = m.M
	b = m.StepsLeft
	mK = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	m.G0 = bF + hD
	eZ = mK
z:
	hE = base.I32_wrap_i64(eZ)
	if uint32(hE-17) < 4294967281 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+136)) = hE
	f = 0
	c = G
	d = aH
	e = H
	goto a
dm:
	mJ = *(*int64)(unsafe.Add(a, uint32(z)))
	eZ = mJ
	goto z
dn:
	iC = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_gt(base.F64_abs(iC), float64(9.223372036854775e+18)) != 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	eZ = base.I64_trunc_sat_f64_s(iC)
	goto z
bL:
	a9 = c0
	al = c1
	ba = c2
	bb = c3
	fS = c4
	T = c5 + 1
	bY = dT
	fT = c6
	fU = c7
	bc = c8
	bd = c9
	goto aa
bN:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	it = int64(1) << (uint(base.I64_extend_i32_u(hH)) % 64)
	dc = base.B2i32(it&1125899907104772 == 0)
	dd = hH
	dU = it
	goto bO
bP:
	hI = lE
	goto bQ
bR:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(db == 10) != 0 {
		goto do
	}
dp:
	lH = m.G1
	if lH != 0 {
		goto dq
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	hK = hJ
	iu = int64(1) << (uint(base.I64_extend_i32_u(hJ)) % 64)
dr:
	aI = hK
	e0 = iu
	goto bS
do:
	m.StepsLeft = b - 1
	Fn2509(m, A, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		n = bG
		o = dc
		p = A
		q = ac
		r = dd
		s = ez
		x = dU
		t = eA
		u = da
		v = ad
		w = 10
		goto b
	}
	goto dp
dq:
	hK = dd
	iu = dU
	goto dr
bT:
	de = 0
	eB = 1
	iv = e0 & 1347440720
	if iv == 0 {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if aI&36 != 0 {
		goto ds
	}
	if aI&8 != 0 {
		goto dt
	}
	eC = 0
	if aI&18 == eC {
		df = eC
		goto m
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lJ == 0 {
		df = eC
		goto m
	}
	lK = m.G0
	hN = 16
	bH = lK - hN
	m.G0 = bH
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 0
	lL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	m.StepsLeft = b - 1
	lO = Fn2511(m, lL, bH+8, lM, lN)
	a = m.M
	b = m.StepsLeft
	mM = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	m.G0 = bH + hN
	e1 = mM
A:
	eD = base.I32_wrap_i64(e1)
	if 64 < uint32(eD) {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if eD == 1 {
		goto du
	}
	hO = eD
dv:
	df = hO
m:
	*(*int32)(unsafe.Add(a, uint32(bG)+128)) = df
	f = 0
	c = ac
	d = de
	e = ad
	goto a
ds:
	mL = *(*int64)(unsafe.Add(a, uint32(A)))
	e1 = mL
	goto A
dt:
	hL = 0
	fb = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(fb, float64(-9.223372036854775e+18)) != 0 {
		df = hL
		goto m
	}
	hM = base.F64_gt(fb, float64(9.223372036854775e+18))
	if hM != 0 {
		bI = bG
		aJ = eB
		bJ = hM
		aK = ac
		bK = aI
		bL = de
		b0 = iv
		bM = hL
		bN = da
		bO = db
		aL = ad
		goto c
	}
	e1 = base.I64_trunc_sat_f64_s(fb)
	goto A
du:
	hO = 4
	goto dv
bU:
	f = aJ
	c = aK
	d = 0
	e = aL
	goto a
bV:
	a2 = dg
	aj = dh
	a3 = di
	a4 = dj
	fH = dk
	S = dl + 1
	bX = dV
	fI = dm
	fJ = dn
	a5 = do
	a6 = dp
	goto V
bX:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	ix = int64(1) << (uint(base.I64_extend_i32_u(hR)) % 64)
	dr = base.B2i32(ix&1125899907104772 == 0)
	ds = hR
	dW = ix
	goto bY
bZ:
	hS = lS
	goto b0
b1:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(eH == 11) != 0 {
		goto dw
	}
dx:
	lV = m.G1
	if lV != 0 {
		goto dy
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	hU = hT
	iy = int64(1) << (uint(base.I64_extend_i32_u(hT)) % 64)
dz:
	bP = hU
	e2 = iy
	goto b2
dw:
	m.StepsLeft = b - 1
	Fn2509(m, B, 0)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		n = dq
		o = dr
		p = B
		q = I
		r = ds
		s = eE
		x = dW
		t = eF
		u = eG
		v = J
		w = 11
		goto b
	}
	goto dx
dy:
	hU = ds
	iy = dW
	goto dz
b3:
	aM = 0
	bQ = 1
	if e2&1347440720 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	if bP&36 != 0 {
		goto dA
	}
	if bP&8 != 0 {
		goto dB
	}
	if bP&18 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if lX == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lY = m.G0
	hV = 16
	bR = lY - hV
	m.G0 = bR
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	m.StepsLeft = b - 1
	l6 = Fn2511(m, lZ, bR+8, l4, l5)
	a = m.M
	b = m.StepsLeft
	mO = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	m.G0 = bR + hV
	e3 = mO
B:
	hW = base.I32_wrap_i64(e3)
	if hW <= 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+140)) = hW
	f = 0
	c = I
	d = aM
	e = J
	goto a
dA:
	mN = *(*int64)(unsafe.Add(a, uint32(B)))
	e3 = mN
	goto B
dB:
	iD = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_gt(base.F64_abs(iD), float64(9.223372036854775e+18)) != 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	e3 = base.I64_trunc_sat_f64_s(iD)
	goto B
b4:
	aV = dt
	ah = du
	aW = dv
	aX = dw
	fw = dx
	R = dy + 1
	bW = dX
	fx = dz
	fy = dA
	aY = dB
	aZ = dC
	goto Q
b6:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	iA = int64(1) << (uint(base.I64_extend_i32_u(hZ)) % 64)
	dE = base.B2i32(iA&1125899907104772 == 0)
	dF = hZ
	dY = iA
	goto b7
b8:
	h0 = l9
	goto b9
ca:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(eL == 12) != 0 {
		goto dC
	}
dD:
	mc = m.G1
	if mc != 0 {
		goto dE
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	h2 = h1
	iB = int64(1) << (uint(base.I64_extend_i32_u(h1)) % 64)
dF:
	bS = h2
	e4 = iB
	goto cb
dC:
	m.StepsLeft = b - 1
	Fn2509(m, C, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		n = dD
		o = dE
		p = C
		q = K
		r = dF
		s = eI
		x = dY
		t = eJ
		u = eK
		v = L
		w = 12
		goto b
	}
	goto dD
dE:
	h2 = dF
	iB = dY
	goto dF
cc:
	aN = 0
	bT = 1
	if e4&1347440720 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	if bS&36 != 0 {
		goto dG
	}
	if bS&8 != 0 {
		goto dH
	}
	if bS&18 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if me == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	mf = m.G0
	h3 = 16
	bU = mf - h3
	m.G0 = bU
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	m.StepsLeft = b - 1
	mj = Fn2511(m, mg, bU+8, mh, mi)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	m.G0 = bU + h3
	e5 = mQ
C:
	h4 = base.I32_wrap_i64(e5)
	if uint32(h4-65537) < 4294901791 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+124)) = h4
	f = 0
	c = K
	d = aN
	e = L
	goto a
dG:
	mP = *(*int64)(unsafe.Add(a, uint32(C)))
	e5 = mP
	goto C
dH:
	iE = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_gt(base.F64_abs(iE), float64(9.223372036854775e+18)) != 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	e5 = base.I64_trunc_sat_f64_s(iE)
	goto C
cd:
	aO = eM
	af = dG
	aP = eN
	aQ = dH
	fl = eO
	Q = dI + 1
	bV = e6
	fm = eP
	fn = eQ
	aR = eR
	aS = dJ
	goto L
ce:
	h5 = 1
	h6 = 0
	goto cf
ci:
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7
	goto cj
ck:
	m.G0 = ic + 16
	m.StepsLeft = b
	return ib
}
func Fn5014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, jf, jg, jh, ji, jj, P, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, ju, B, e, u, aT, aU, aV, f8, aW, f9, aD, as, jv, jw, jx int32
	var jy, jz, jA, jB, f, jC, jD, ga, bK, c, jE, gb, gc, jF, gd, d1 int32
	var K, bL, at, d2, jG, aX, ge, d3, d4, d5, jH, gf, jI, jJ, gg, gh int32
	var jK, bM, d6, jL, gi, bN, jM, d7, aE, A, x, jN, aY, gj, d8, d9 int32
	var ea, jO, gk, jP, jQ, gl, gm, jR, jS, gn, jT, E, jU, aZ, gp, eb int32
	var ec, ed, jV, jW, jX, gq, L, jY, jZ, gr, j0, bO, G, j1, j2, gs int32
	var j3, a0, gt, ee, j4, ef, j5, j6, j7, j8, j9, bP, ka, kb, kc, kd int32
	var aF, au, gu, gv, ke, kf, kg, kh, ki, kj, kk, a1, kl, km, gw, Q int32
	var bQ, kn, gx, ko, gy, kp, kq, eg, kr, Y, ks, a2, kt, ku, kv, kw int32
	var gz, kx, eh, ky, a3, kz, bR, bS, kA, gA, kB, kC, kD, kE, bT, kF int32
	var gB, kG, kH, gC, ei, kI, bU, bV, bW, bX, kJ, kK, kL, kM, kN, kO int32
	var bY, kP, kQ, kR, gD, kS, ej, kT, ek, kU, kV, kW, el, kX, em, kY int32
	var kZ, k0, en, k1, bZ, k2, b0, k3, k4, k5, k6, k7, k8, b1, k9, la int32
	var lb, lc, b2, eo, ep, eq, ld, le, lf, lg, lh, li, lj, lk, gE, gF int32
	var ll, lm, gG, ln, lo, lp, lq, lr, ls, lt, b3, lu, lv, lw, gH, lx int32
	var gI, aG, ly, lz, lA, D, lB, b4, lC, lD, b5, lE, gJ, lF, lG, lH int32
	var lI, lJ, er, lK, lL, lM, a4, es, gK, lN, lO, lP, lQ, lR, lS, lT int32
	var gL, lU, a5, lV, gM, gN, lW, lX, b6, lY, gO, lZ, l3, b7, l4, l5 int32
	var l6, l7, l8, l9, et, ma, mb, mc, eu, md, b8, me, mf, gP, gQ, mg int32
	var mh, gR, gS, mi, mj, b9, mk, gT, ml, mm, mn, mo, mp, ev, mq, mr int32
	var ms, a6, ew, gU, mt, mu, mv, mw, mx, my, mz, gV, mA, a7, mB, gW int32
	var gX, mC, mD, ca, mE, gY, mF, mG, cb, mH, mI, mJ, mK, mL, mM, ex int32
	var mN, mO, mP, ey, mQ, cc, mR, mS, mT, ez, aH, mU, cd, mV, mW, mX int32
	var mY, mZ, m0, ce, m1, m2, m3, m4, cf, eA, eB, eC, m5, m6, m7, m8 int32
	var m9, na, nb, nc, gZ, g0, nd, ne, g1, nf, ng, nh, ni, nj, nk, nl int32
	var cg, nm, nn, no, g2, np, av, nq, eD, g3, g4, g5, aI, aJ, nr, ns int32
	var eE, nt, nu, nv, nw, nx, g6, ny, nz, ch, g7, nA, nB, nC, nD, nE int32
	var nF, nG, g8, nH, nI, eF, nJ, g9, nK, nL, ha, nM, nN, nO, nP, nQ int32
	var nR, nS, hb, nT, nU, nV, hc, nW, eG, nX, a8, a9, ba, bb, bc, bd int32
	var be, nY, nZ, n0, eH, eI, eJ, eK, eL, eM, eN, n1, n2, ci, n3, n4 int32
	var n5, hd, eO, eP, cj, eQ, eR, eS, eT, n6, n7, ck, n8, eU, n9, oa int32
	var ob, oc, od, bf, oe, of, og, oh, oi, cl, cm, eV, he, eW, oj, ok int32
	var ol, om, on, oo, op, eX, oq, or, hf, aK, os, hg, ot, ou, eY, ov int32
	var ow, hh, hi, eZ, ox, hj, oy, oz, hk, hl, hm, hn, oA, oB, oC, oD int32
	var oE, oF, bg, oG, oH, oI, oJ, oK, v, cn, F, w, d, J, t, ai int32
	var oL, co, oM, oN, ho, oO, bh, hp, e0, oP, oQ, oR, e1, oS, e2, oT int32
	var oU, oV, e3, oW, e4, oX, oY, oZ, e5, o0, cp, o1, cq, o2, o3, o4 int32
	var o5, o6, o7, cr, o8, o9, pa, pb, cs, e6, e7, e8, pc, pd, pe, pf int32
	var pg, ph, pi, pj, hq, hr, pk, pl, hs, pm, pn, po, pp, pq, pr, ps int32
	var ct, pt, pu, pv, ht, pw, hu, N, px, cu, py, pz, hv, pA, bi, hw int32
	var cv, pB, e9, pC, pD, pE, pF, pG, cw, pH, pI, pJ, pK, aL, aw, hx int32
	var hy, pL, pM, pN, pO, pP, pQ, pR, bj, pS, pT, hz, R, cx, pU, hA int32
	var pV, hB, pW, pX, fa, pY, Z, pZ, bk, p0, p1, p2, p3, hC, p4, fb int32
	var p5, bl, p6, cy, cz, p7, hD, p8, p9, qa, qb, cA, qc, hE, qd, qe int32
	var hF, fc, qf, cB, cC, cD, cE, qg, qh, qi, qj, qk, ql, cF, qm, qn int32
	var qo, hG, qp, fd, qq, cG, cH, qr, qs, qt, fe, qu, cI, cJ, qv, qw int32
	var qx, ff, qy, aM, bm, qz, cK, qA, qB, qC, qD, qE, qF, cL, qG, qH int32
	var qI, qJ, cM, fg, fh, fi, qK, qL, qM, qN, qO, qP, qQ, qR, hH, hI int32
	var qS, qT, hJ, qU, qV, qW, qX, qY, qZ, q0, cN, q1, q2, q3, hK, q4 int32
	var hL, bn, C, bo, q5, q6, hM, hN, fj, y, z, q7, cO, fk, fl, q8 int32
	var q9, ra, hO, rb, rc, fm, rd, bp, H, re, hP, rf, rg, rh, cP, ri int32
	var rj, cQ, rk, rl, hQ, rm, bq, hR, br, rn, fn, ro, rp, rq, rr, rs int32
	var cR, rt, ru, rv, rw, aN, ax, hS, hT, rx, ry, rz, rA, rB, rC, rD int32
	var bs, rE, rF, hU, S, cS, rG, hV, rH, hW, rI, rJ, fo, rK, aa, rL int32
	var bt, rM, rN, rO, rP, hX, rQ, fp, rR, bu, rS, cT, cU, rT, hY, rU int32
	var rV, rW, rX, cV, rY, hZ, rZ, r0, h0, fq, r1, cW, cX, cY, cZ, r2 int32
	var r3, r4, r5, r6, r7, c0, r8, r9, sa, h1, sb, c1, sc, bv, c2, sd int32
	var se, sf, c3, sg, bw, c4, sh, si, sj, c5, sk, c6, aO, sl, aP, sm int32
	var sn, so, sp, sq, sr, c7, ss, st, su, sv, c8, fr, fs, ft, sw, sx int32
	var sy, sz, sA, sB, sC, sD, h2, h3, sE, sF, h4, sG, sH, sI, sJ, sK int32
	var sL, sM, c9, sN, sO, sP, h5, sQ, da, sR, fu, bx, sS, h6, fv, sT int32
	var fw, sU, sV, sW, sX, sY, db, sZ, s0, s1, s2, aQ, ay, h7, h8, s3 int32
	var s4, s5, s6, s7, s8, s9, by, ta, tb, h9, T, dc, tc, ia, td, ib int32
	var te, tf, fx, tg, ab, th, bz, ti, tj, tk, tl, ic, tm, fy, tn, bA int32
	var to, dd, de, tp, id, tq, tr, ts, tt, df, tu, ie, tv, tw, ig, fz int32
	var tx, dg, dh, di, dj, ty, tz, tA, tB, tC, tD, dk, tE, tF, tG, ih int32
	var tH, ii, az, I, O, tI, ij, dl, ac, tJ, tK, ik, il, im, fA, fB int32
	var tL, tM, tN, in, dm, aA, tO, tP, tQ, fC, tR, fD, dn, ad, tS, tT int32
	var tU, tV, io, U, tW, ip, do, tX, iq, tY, tZ, t0, t1, t2, ir, t3 int32
	var t4, dp, is, t5, t6, t7, t8, t9, ua, ub, it, uc, ud, fE, ue, iu int32
	var uf, ug, iv, uh, ui, uj, uk, ul, um, un, iw, uo, up, uq, ix, ur int32
	var aj, us, ut, uu, dq, uv, fF, uw, ux, uy, uz, uA, dr, uB, uC, uD int32
	var uE, aR, aB, iy, iz, uF, uG, uH, uI, uJ, uK, uL, bB, uM, uN, iA int32
	var V, ds, uO, iB, uP, iC, uQ, uR, fG, uS, ae, uT, bC, uU, uV, uW int32
	var uX, iD, uY, fH, uZ, bD, u0, dt, du, u1, iE, u2, u3, u4, u5, dv int32
	var u6, iF, u7, u8, iG, fI, u9, dw, dx, dy, dz, va, vb, vc, vd, ve int32
	var vf, dA, vg, vh, vi, iH, vj, fJ, vk, vl, dB, iI, dC, bE, dD, vm int32
	var fK, vn, vo, vp, vq, vr, dE, vs, vt, vu, vv, aS, aC, iJ, iK, vw int32
	var vx, vy, vz, vA, vB, vC, bF, vD, vE, iL, W, dF, vF, iM, vG, iN int32
	var vH, vI, fL, vJ, af, vK, bG, vL, vM, vN, vO, iO, vP, fM, vQ, bH int32
	var vR, dG, dH, vS, iP, vT, vU, vV, vW, dI, vX, iQ, vY, vZ, iR, fN int32
	var v0, dJ, dK, dL, dM, v1, v2, v3, v4, v5, v6, dN, v7, v8, v9, iS int32
	var wa, bI, wb, wc, wd, fO, we, fP, iT, iU, iV, iW, wf, iX, ak, al int32
	var am, ah, an, ao, ap, aq, ar, wg, fQ, fR, dO, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, wh, wi, wj, bJ, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, wk, iY, wl, wm, wn, wo, wp, f1, wq, wr, ws, d0, f2 int32
	var f3, wt, wu, wv, ww, wx, wy, wz, f4, wA, iZ, wB, wC, f5, wD, i0 int32
	var wE, wF, i1, i2, wG, wH, wI, wJ, wK, wL, f6, wM, wN, wO, wP, wQ int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, wR, wS, f7, wT int32
	var wU, wV, g, h, i, j, k, l, n, o, p, q, r, s, wW, wX int32
	var wY, wZ, w0, w1, X, w2, w3, w4 int32
	ag = 0
	jf = m.G1
	if jf == 2 {
		goto ad
	}
	B = l0
	e = l1
	u = l2
	aT = ag
	aU = ag
	aV = ag
	f8 = ag
	aW = ag
	f9 = ag
	aD = ag
	as = ag
ae:
	jv = m.G1
	if jv == 2 {
		goto af
	}
	f = ag
ag:
	jC = m.G1
	if jC == 0 {
		goto ah
	}
	bK = f8
	c = f9
ai:
	jE = m.G1
	if jE == 0 {
		goto aj
	}
	K = aT
	bL = aV
	at = bK
	d2 = aW
ak:
	jG = m.G1
	if jG == 0 {
		goto al
	}
	d4 = aU
	d5 = d2
am:
	jH = m.G1
	gf = 0
	if base.B2i32(jH == gf)|base.B2i32(f == gf) != 0 {
		goto an
	}
ao:
	jJ = m.G1
	if jJ == 0 {
		goto ap
	}
	gg = d4
	gh = d5
aq:
	jK = m.G1
	if jK == 0 {
		goto ar
	}
	d7 = gg
	aE = bL
	A = gh
	x = aD
as:
	jN = m.G1
	if jN == 0 {
		goto at
	}
	d9 = d7
	ea = as
au:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(f == 1) != 0 {
		goto av
	}
aw:
	jQ = m.G1
	if jQ == 0 {
		goto ax
	}
	gl = d9
	gm = ea
ay:
	jR = m.G1
	if jR == 0 {
		goto az
	}
	E = gl
aA:
	jU = m.G1
	if jU == 0 {
		goto aB
	}
	ec = at
	ed = gm
aC:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 2) != 0 {
		goto aD
	}
aE:
	jX = m.G1
	if jX == 0 {
		goto aF
	}
	gq = ec
	L = ed
aG:
	jY = m.G1
	if jY == 0 {
		goto aH
	}
	bO = aE
	G = gq
aI:
	j1 = m.G1
	if j1 == 0 {
		goto aJ
	}
	ee = bO
aK:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(f == 3) != 0 {
		goto aL
	}
	ej = ee
aM:
	kT = m.G1
	if kT == 0 {
		aG = ej
		goto k
	}
	ek = ej
aN:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(f == 4) != 0 {
		goto aO
	}
	el = ek
aP:
	kX = m.G1
	if kX == 0 {
		aG = el
		goto k
	}
	em = el
aQ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(f == 5) != 0 {
		goto aR
	}
	en = em
aS:
	k1 = m.G1
	if k1 == 0 {
		aG = en
		goto k
	}
	bZ = en
l:
	k2 = m.G1
	if k2 != 0 {
		goto aT
	}
	b0 = c + 12
aU:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(f == 6) != 0 {
		goto aV
	}
	gI = b0
aW:
	aG = gI
k:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(f == 7) != 0 {
		goto aX
	}
	D = aG
aY:
	lB = m.G1
	if lB != 0 {
		goto aZ
	}
	b4 = base.B2i32(D&1 == 0)
a0:
	lC = m.G1
	if lC == 0 {
		goto a1
	}
	b5 = b4
a2:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(f == 8) != 0 {
		goto a3
	}
	b8 = b5
a4:
	me = m.G1
	if me == 0 {
		goto a5
	}
	gQ = b8
a6:
	mg = m.G1
	if mg == 0 {
		goto a7
	}
	b9 = gQ
a8:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 9) != 0 {
		goto a9
	}
	cc = b9
ba:
	mR = m.G1
	if mR == 0 {
		goto bb
	}
	aH = cc
c:
	mU = m.G1
	if mU == 0 {
		goto bc
	}
	cd = aH
bd:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(f == 10) != 0 {
		goto be
	}
	av = cd
bf:
	nq = m.G1
	if nq == 0 {
		goto bg
	}
	g4 = av
	g5 = L
bh:
	aI = g4
	aJ = g5
D:
	nr = m.G1
	if nr|B == 0 {
		goto bi
	}
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(f == 11) != 0 {
		goto bj
	}
	eG = E
bk:
	nX = m.G1
	if nX == 0 {
		ak = B
		al = u
		am = aI
		ah = eG
		an = D
		ao = G
		ap = A
		aq = x
		ar = aJ
		goto b
	}
	a8 = aI
	a9 = eG
	ba = D
	bb = G
	bc = A
	bd = x
	be = aJ
m:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(f == 12) != 0 {
		goto bl
	}
bm:
	n0 = m.G1
	if n0 == 0 {
		goto bn
	}
	eH = a8
	eI = a9
	eJ = ba
	eK = bb
	eL = bc
	eM = bd
	eN = be
bo:
	n1 = m.G1
	if n1 == 0 {
		goto bp
	}
	ci = B
bq:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(f == 13) != 0 {
		goto br
	}
bs:
	n5 = m.G1
	if n5 == 0 {
		goto bt
	}
	hd = ci
	eO = eH
	eP = eI
	cj = eJ
	eQ = eK
	eR = eL
	eS = eM
	eT = eN
bu:
	n6 = m.G1
	if n6 == 0 {
		goto bv
	}
	ck = hd
bw:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(f == 14) != 0 {
		goto bx
	}
by:
	oK = m.G1
	if oK == 0 {
		goto bz
	}
	v = ck
	cn = eO
	F = eP
	w = cj
	d = eQ
	J = eR
	t = eS
	ai = eT
n:
	oL = m.G1
	if oL == 0 {
		goto bA
	}
	co = cn
bB:
	oM = m.G1
	if oM == 0 {
		goto bC
	}
	e0 = co
bD:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(f == 15) != 0 {
		goto bE
	}
	e1 = e0
bF:
	oS = m.G1
	if oS == 0 {
		N = e1
		goto o
	}
	e2 = e1
bG:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(f == 16) != 0 {
		goto bH
	}
	e3 = e2
bI:
	oW = m.G1
	if oW == 0 {
		N = e3
		goto o
	}
	e4 = e3
bJ:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(f == 17) != 0 {
		goto bK
	}
	e5 = e4
bL:
	o0 = m.G1
	if o0 == 0 {
		N = e5
		goto o
	}
	cp = e5
p:
	o1 = m.G1
	if o1 != 0 {
		goto bM
	}
	cq = c + 12
bN:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(f == 18) != 0 {
		goto bO
	}
	hu = cq
bP:
	N = hu
o:
	px = m.G1
	if px == 0 {
		goto bQ
	}
	cu = ai
bR:
	py = m.G1
	if py == 0 {
		goto bS
	}
	cv = cu
bT:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(f == 19) != 0 {
		goto bU
	}
	fd = F
bV:
	qq = m.G1
	if qq == 0 {
		bn = N
		C = fd
		bo = cv
		goto q
	}
	cG = fd
	cH = cv
bW:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(f == 20) != 0 {
		goto bX
	}
	fe = cG
bY:
	qu = m.G1
	if qu == 0 {
		bn = N
		C = fe
		bo = cH
		goto q
	}
	cI = fe
	cJ = cH
bZ:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(f == 21) != 0 {
		goto b0
	}
	ff = cI
b1:
	qy = m.G1
	if qy == 0 {
		bn = N
		C = ff
		bo = cJ
		goto q
	}
	aM = ff
	bm = cJ
r:
	qz = m.G1
	if qz != 0 {
		goto b2
	}
	cK = c + 12
b3:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(f == 22) != 0 {
		goto b4
	}
	hL = aM
b5:
	bn = cK
	C = hL
	bo = bm
q:
	q5 = m.G1
	if q5 == 0 {
		goto b6
	}
	fj = u
	y = bn
	z = bo
b7:
	q7 = m.G1
	if q7 == 0 {
		goto b8
	}
	fl = fj
b9:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(f == 23) != 0 {
		goto ca
	}
cb:
	ra = m.G1
	if ra == 0 {
		goto cc
	}
	hO = fl
cd:
	rb = m.G1
	if rb == 0 {
		goto ce
	}
	bp = hO
	H = J
cf:
	re = m.G1
	if bp != 0 {
		goto cg
	}
	hP = 1
ch:
	if hP == 0 {
		fu = bp
		bx = C
		goto E
	}
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(f == 24) != 0 {
		goto ci
	}
	cP = bp
cj:
	ri = m.G1
	if ri == 0 {
		goto ck
	}
	cQ = cP
cl:
	rk = m.G1
	if rk == 0 {
		goto cm
	}
	br = cQ
cn:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(f == 25) != 0 {
		goto co
	}
	c1 = C
cp:
	sc = m.G1
	if sc == 0 {
		goto cq
	}
	bv = br
	c2 = c1
cr:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(f == 26) != 0 {
		goto cs
	}
	c3 = c2
ct:
	sg = m.G1
	if sg == 0 {
		goto cu
	}
	bw = bv
	c4 = c3
cv:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(f == 27) != 0 {
		goto cw
	}
	c5 = c4
cx:
	sk = m.G1
	if sk == 0 {
		goto cy
	}
	c6 = bw
	aO = c5
s:
	sl = m.G1
	if sl != 0 {
		goto cz
	}
	aP = c + 12
cA:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(f == 28) != 0 {
		goto cB
	}
	da = aO
cC:
	sR = m.G1
	if sR == 0 {
		goto cD
	}
	fu = aP
	bx = da
E:
	sS = m.G1
	if sS == 0 {
		goto cE
	}
	fv = fu
cF:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(f == 29) != 0 {
		goto cG
	}
	ii = w
cH:
	az = fv
	I = bx
	O = ii
d:
	tI = m.G1
	if tI == 0 {
		goto cI
	}
	dl = v
	ac = az
cJ:
	tJ = m.G1
	if tJ == 0 {
		goto cK
	}
	fB = dl
cL:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(f == 30) != 0 {
		goto cM
	}
	in = ac
cN:
	dm = fB
	aA = in
F:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(f == 31) != 0 {
		goto cO
	}
	fC = dm
cP:
	tR = m.G1
	if tR == 0 {
		goto cQ
	}
	dn = fC
	ad = H
cR:
	tS = m.G1
	if tS|dn == 0 {
		U = ad >> 1
		goto cS
	}
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(f == 32) != 0 {
		goto cT
	}
	io = aA
cU:
	U = io
cS:
	tW = m.G1
	if tW == 0 {
		goto cV
	}
	do = dn
cW:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(f == 33) != 0 {
		goto cX
	}
	aj = O
cY:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(f == 34) != 0 {
		goto cZ
	}
	dq = do
c0:
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(f == 35) != 0 {
		goto c1
	}
	fJ = ad
c2:
	vk = m.G1
	vl = m.G1
	if vl != 0 {
		goto c3
	}
	dB = base.B2i32(U == 0)
c4:
	if dB != 0 {
		goto c5
	}
	iI = 1
c6:
	if iI != 0 {
		goto c7
	}
	iU = dB
	iV = U
	iW = fJ
c8:
	wf = m.G1
	if wf != 0 {
		goto c9
	}
	iX = aj
da:
	ak = iU
	al = iV
	am = y
	ah = iX
	an = aj
	ao = d
	ap = iW
	aq = t
	ar = z
b:
	wg = m.G1
	if wg == 0 {
		goto db
	}
	fQ = ak
	fR = e
	dO = al
	fS = am
	fT = ah
	fU = an
	fV = f
	fW = ao
	fX = ap
	fY = c
	fZ = aq
	f0 = ar
dc:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(fV == 38) != 0 {
		goto dd
	}
de:
	wj = m.G1
	if wj == 0 {
		goto df
	}
	bJ = fQ
	dP = fR
	dQ = dO
	dR = fS
	dS = fT
	dT = fU
	dU = fV
	dV = fW
	dW = fX
	dX = fY
	dY = fZ
	dZ = f0
G:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(dU == 39) != 0 {
		goto dg
	}
dh:
	wQ = m.G1
	if wQ == 0 {
		goto di
	}
	i3 = bJ
	i4 = dP
	i5 = dQ
	i6 = dR
	i7 = dS
	i8 = dT
	i9 = dU
	ja = dV
	jb = dW
	jc = dX
	jd = dY
	je = dZ
dj:
	wR = m.G1
	if wR == 0 {
		goto dk
	}
	f7 = i3
dl:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(i9 == 40) != 0 {
		goto dm
	}
dn:
	wV = m.G1
	if wV == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 44
	jj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(P)))
	jl = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(P)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(P)+20))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+24))
	jq = *(*int32)(unsafe.Add(a, uint32(P)+28))
	jr = *(*int32)(unsafe.Add(a, uint32(P)+32))
	js = *(*int32)(unsafe.Add(a, uint32(P)+36))
	jt = *(*int32)(unsafe.Add(a, uint32(P)+40))
	ju = *(*int32)(unsafe.Add(a, uint32(P)+4))
	B = jk
	e = ju
	u = jl
	aT = jm
	aU = jn
	aV = jo
	f8 = jp
	aW = jq
	f9 = jr
	aD = js
	as = jt
	goto ae
a:
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = s
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 4
	w1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = r
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 + 44
	m.StepsLeft = b
	return 0
af:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	f = jB
	goto ag
ah:
	jD = m.G0
	ga = jD - 16
	m.G0 = ga
	bK = base.B2i32(u == 0)
	c = ga
	goto ai
aj:
	if bK != 0 {
		a8 = aT
		a9 = aU
		ba = aV
		bb = bK
		bc = aW
		bd = aD
		be = as
		goto m
	}
	gb = u & 3
	if gb != 0 {
		a8 = aT
		a9 = aU
		ba = aV
		bb = gb
		bc = aW
		bd = aD
		be = as
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	jF = base.B2i32(gc&31 != 12)
	if gc&31 != 12 {
		a8 = aT
		a9 = aU
		ba = aV
		bb = jF
		bc = aW
		bd = aD
		be = as
		goto m
	}
	gd = *(*int32)(unsafe.Add(a, uint32(u+16)))
	d1 = gd & -2
	K = d1
	bL = gd
	at = d1
	d2 = d1
	goto ak
al:
	aX = d2
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = base.B2i32(aX == 27759072)
	if aX == 27759072 {
		gg = ge
		gh = aX
		goto aq
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if d3 != 0 {
		aX = d3
		goto dp
	}
	d4 = ge
	d5 = d3
	goto am
an:
	m.StepsLeft = b - 1
	Fn5139(m, K, 27759072)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		g = B
		h = e
		i = u
		j = K
		k = d4
		l = bL
		n = at
		o = d5
		p = c
		q = aD
		r = as
		s = 0
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bM = u + 20
	d6 = bL & 1
	if d6 != 0 {
		goto dq
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bM)))
	gi = jL
dr:
	bN = *(*int32)(unsafe.Add(a, uint32(gi+52)))
	jM = base.B2i32(bN == 2)
	if bN == 2 {
		eH = K
		eI = jM
		eJ = d6
		eK = at
		eL = bM
		eM = bN
		eN = as
		goto bo
	}
	d7 = at
	aE = d6
	A = bM
	x = bN
	goto as
dq:
	gi = bM
	goto dr
at:
	aY = d7
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = base.B2i32(aY == 27759072)
	if aY == 27759072 {
		gl = aY
		gm = gj
		goto ay
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aY+52)))
	if d8 != 0 {
		aY = d8
		goto ds
	}
	d9 = d8
	ea = gj
	goto au
av:
	m.StepsLeft = b - 1
	Fn5139(m, K, 27759072)
	a = m.M
	b = m.StepsLeft
	gk = 1
	jP = m.G1
	if jP == gk {
		g = B
		h = e
		i = u
		j = K
		k = d9
		l = aE
		n = at
		o = A
		p = c
		q = x
		r = ea
		s = gk
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if aE != 0 {
		goto dt
	}
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	gn = jS
du:
	jT = *(*int32)(unsafe.Add(a, uint32(gn+48)))
	E = jT
	goto aA
dt:
	gn = A
	goto du
aB:
	aZ = at
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = base.B2i32(aZ == 27759072)
	if aZ == 27759072 {
		gq = aZ
		L = gp
		goto aG
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aZ+52)))
	if eb != 0 {
		aZ = eb
		goto dv
	}
	ec = eb
	ed = gp
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5139(m, K, 27759072)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = aE
		n = ec
		o = A
		p = c
		q = x
		r = ed
		s = 2
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if aE != 0 {
		goto dw
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(A)))
	gr = jZ
dx:
	j0 = *(*int32)(unsafe.Add(a, uint32(gr+56)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bO = x & 1
	G = j0
	goto aI
dw:
	gr = A
	goto dx
aJ:
	if bO != 0 {
		gt = bO
		goto dy
	}
	j2 = base.B2i32(x == 0)
	if x == 0 {
		bZ = j2
		goto l
	}
	gs = x & 2
	if gs != 0 {
		bZ = gs
		goto l
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = j3&31 - 4
	switch a0 {
	case 0:
		ek = a0
		goto aN
	default:
		bZ = a0
		goto l
	case 6:
		gt = a0
	case 11:
		em = a0
		goto aQ
	}
dy:
	ee = gt
	goto aK
aL:
	ef = 0
	j5 = m.G1
	if j5 == 2 {
		goto dz
	}
	aF = x
	au = E
	gu = ef
	gv = ef
dA:
	ke = m.G1
	if ke == 2 {
		goto dB
	}
	a1 = ef
dC:
	kl = m.G1
	if kl == 0 {
		goto dD
	}
	Q = gu
	bQ = gv
dE:
	kn = m.G1
	if bQ != 0 {
		goto dF
	}
	gx = 1
dG:
	if gx != 0 {
		goto dH
	}
	Y = aF
dI:
	ks = m.G1
	if ks != 0 {
		goto dJ
	}
	a2 = base.B2i32(Y == 0)
dK:
	kt = m.G1
	if kt == 0 {
		goto dL
	}
dM:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(a1 == 1) != 0 {
		goto dN
	}
	eh = Y
dO:
	ky = m.G1
	if ky == 0 {
		ei = eh
		goto H
	}
	a3 = eh
t:
	kz = m.G1
	if kz == 0 {
		goto dP
	}
	bR = a3
	bS = au
dQ:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(a1 == 2) != 0 {
		goto dR
	}
dS:
	kC = m.G1
	if kC == 0 {
		goto dT
	}
	bT = bR
dU:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(a1 == 3) != 0 {
		goto dV
	}
	gC = bT
dW:
	ei = gC
H:
	kI = m.G1
	if kI == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kS = m.G1
	if kS == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = ee
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 3
		goto a
	}
	ej = gD
	goto aM
dz:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 16
	j9 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = *(*int32)(unsafe.Add(a, uint32(bP)))
	kb = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aF = ka
	au = kd
	gu = kb
	gv = kc
	goto dA
e:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = bX
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bU
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bW
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 16
	gD = 0
	goto I
dB:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	a1 = kk
	goto dC
dD:
	km = m.G0
	gw = km - 16
	m.G0 = gw
	Q = gw
	bQ = base.B2i32(aF&1 == 0)
	goto dE
dF:
	gx = kn
	goto dG
dH:
	ko = m.G1
	gy = 0
	if base.B2i32(ko == gy)|base.B2i32(a1 == gy) != 0 {
		goto dY
	}
	eg = aF
dZ:
	kr = m.G1
	if kr == 0 {
		ei = eg
		goto H
	}
	Y = eg
	goto dI
dY:
	m.StepsLeft = b - 1
	kp = Fn7503(m, aF, au)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		bU = aF
		bV = au
		bW = bQ
		bX = 0
		goto e
	}
	eg = kp
	goto dZ
dJ:
	a2 = bQ
	goto dK
dL:
	if a2 != 0 {
		a3 = Y
		goto t
	}
	if Y&2 != 0 {
		a3 = Y
		goto t
	}
	ku = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ku&31 != 10 {
		a3 = Y
		goto t
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	kw = Fn4315(m, Y, au)
	a = m.M
	b = m.StepsLeft
	gz = 1
	kx = m.G1
	if kx == gz {
		bU = Y
		bV = au
		bW = a2
		bX = gz
		goto e
	}
	eh = kw
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = au
	bR = Q + 12
	bS = Q + 8
	goto dQ
dR:
	gA = 1
	m.StepsLeft = b - 1
	Fn7463(m, bR, bS, gA)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == gA {
		bU = bR
		bV = bS
		bW = a2
		bX = 2
		goto e
	}
	goto dS
dT:
	kD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bT = kE
	goto dU
dV:
	gB = 1
	m.StepsLeft = b - 1
	kG = Fn10915(m, bT, 45, gB, Q)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == gB {
		bU = bT
		bV = bS
		bW = a2
		bX = 3
		goto e
	}
	gC = kG
	goto dW
dX:
	m.G0 = Q + 16
	gD = ei
	goto I
aO:
	m.StepsLeft = b - 1
	kV = Fn7473(m, x, E)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = ek
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 4
		goto a
	}
	el = kV
	goto aP
aR:
	m.StepsLeft = b - 1
	kZ = Fn8703(m, x, E)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = em
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 5
		goto a
	}
	en = kZ
	goto aS
aT:
	b0 = bZ
	goto aU
aV:
	k4 = m.G1
	if k4 == 2 {
		goto d0
	}
	b2 = x
	eo = 45
	ep = 1
	eq = b0
d1:
	ld = m.G1
	le = m.G1
	if le == 2 {
		goto d2
	}
	gE = 0
d3:
	if base.B2i32(ld == 0)|base.B2i32(gE == 0) != 0 {
		goto d4
	}
	gG = b2
d5:
	ln = m.G1
	if ln == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lx = m.G1
	if lx == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = b0
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 6
		goto a
	}
	gI = gH
	goto aW
d0:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 16
	k8 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	la = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = k9
	eo = la
	ep = lb
	eq = lc
	goto d1
d7:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = 0
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = eq
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 16
	gH = 0
	goto J
d2:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	gE = lk
	goto d3
d4:
	gF = 1
	m.StepsLeft = b - 1
	ll = Fn10948(m, b2, eo, ep, eq, gF)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == gF {
		goto d7
	}
	gG = ll
	goto d5
d6:
	gH = gG
	goto J
aX:
	m.StepsLeft = b - 1
	lz = Fn5044(m, aG, G)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = aG
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 7
		goto a
	}
	D = lz
	goto aY
aZ:
	b4 = K
	goto a0
a1:
	if b4 != 0 {
		gQ = b4
		goto a6
	}
	lD = *(*int32)(unsafe.Add(a, _consts[3]))
	b5 = lD
	goto a2
a3:
	gJ = 0
	lF = m.G1
	if lF == 2 {
		goto d8
	}
	a4 = b5
	es = 60
	gK = gJ
d9:
	lN = m.G1
	if lN == 2 {
		goto ea
	}
	gL = gJ
eb:
	lU = m.G1
	if lU == 0 {
		goto ec
	}
	a5 = gK
ed:
	lV = m.G1
	gM = 0
	if base.B2i32(lV == gM)|base.B2i32(gL == gM) != 0 {
		goto ee
	}
	b6 = a4
ef:
	lY = m.G1
	if lY == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	md = m.G1
	if md == 1 {
		g = B
		h = e
		i = u
		j = b5
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 8
		goto a
	}
	b8 = eu
	goto a4
d8:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 12
	lJ = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(er)))
	lL = *(*int32)(unsafe.Add(a, uint32(er)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(er)+8))
	a4 = lK
	es = lL
	gK = lM
	goto d9
eh:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = gN
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(et))) = a4
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(et)+8)) = a5
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 12
	eu = 0
	goto u
ea:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	gL = lT
	goto eb
ec:
	if a4 != 0 {
		a5 = 0
		goto ed
	}
	eu = 1
	goto u
ee:
	gN = 0
	m.StepsLeft = b - 1
	lW = Fn10906(m, a4, es, gN)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		goto eh
	}
	b6 = lW
	goto ef
eg:
	if b6 == 0 {
		b7 = a5
		goto v
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	if gO == 0 {
		b7 = a5
		goto v
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if lZ&15 == 7 {
		b7 = a5
		goto v
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = int32(uint32(l3)>>20) & 1
v:
	eu = b7
	goto u
a5:
	mf = base.B2i32(b8 == 0)
	if b8 == 0 {
		aH = mf
		goto c
	}
	gP = base.B2i32(D < 0)
	if D < 0 {
		aI = gP
		aJ = L
		goto D
	}
	v = B
	cn = gP
	F = E
	w = D
	d = G
	J = A
	t = x
	ai = L
	goto n
a7:
	mh = base.B2i32(D == 0)
	if D == 0 {
		aH = mh
		goto c
	}
	gR = D & 2
	if gR != 0 {
		aH = gR
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	mi = base.B2i32(gS&31 != 10)
	if gS&31 != 10 {
		aH = mi
		goto c
	}
	mj = *(*int32)(unsafe.Add(a, _consts[3]))
	b9 = mj
	goto a8
a9:
	gT = 0
	ml = m.G1
	if ml == 2 {
		goto ei
	}
	a6 = b9
	ew = 60
	gU = gT
ej:
	mt = m.G1
	if mt == 2 {
		goto ek
	}
	gV = gT
el:
	mA = m.G1
	if mA == 0 {
		goto em
	}
	a7 = gU
en:
	mB = m.G1
	gW = 0
	if base.B2i32(mB == gW)|base.B2i32(gV == gW) != 0 {
		goto eo
	}
	ca = a6
ep:
	mE = m.G1
	if mE == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mQ = m.G1
	if mQ == 1 {
		g = B
		h = e
		i = u
		j = b9
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 9
		goto a
	}
	cc = ey
	goto ba
ei:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 12
	mp = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(ev)))
	mr = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	a6 = mq
	ew = mr
	gU = ms
	goto ej
er:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = gX
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a6
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = a7
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 12
	ey = 0
	goto w
ek:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	gV = mz
	goto el
em:
	if a6 != 0 {
		a7 = 0
		goto en
	}
	ey = 1
	goto w
eo:
	gX = 0
	m.StepsLeft = b - 1
	mC = Fn10906(m, a6, ew, gX)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		goto er
	}
	ca = mC
	goto ep
eq:
	if ca == 0 {
		cb = a7
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	if gY == 0 {
		cb = a7
		goto x
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if mF&15 == 7 {
		cb = a7
		goto x
	}
	mG = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = int32(uint32(mG)>>20) & 1
x:
	ey = cb
	goto w
bb:
	mS = base.B2i32(cc == 0)
	if cc == 0 {
		aH = mS
		goto c
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	ez = mT & 32
	if ez != 0 {
		v = B
		cn = ez
		F = E
		w = D
		d = G
		J = A
		t = x
		ai = L
		goto n
	}
	aI = ez
	aJ = L
	goto D
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	cd = c + 12
	goto bd
be:
	mW = m.G1
	if mW == 2 {
		goto es
	}
	cf = D
	eA = 60
	eB = 1
	eC = cd
et:
	m5 = m.G1
	m6 = m.G1
	if m6 == 2 {
		goto eu
	}
	gZ = 0
ev:
	if base.B2i32(m5 == 0)|base.B2i32(gZ == 0) != 0 {
		goto ew
	}
	g1 = cf
ex:
	nf = m.G1
	if nf == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	np = m.G1
	if np == 1 {
		g = B
		h = e
		i = u
		j = cd
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 10
		goto a
	}
	av = g2
	goto bf
es:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 16
	m0 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	m2 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = m1
	eA = m2
	eB = m3
	eC = m4
	goto et
ez:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = g0
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = eC
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 16
	g2 = 0
	goto K
eu:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	gZ = nc
	goto ev
ew:
	g0 = 0
	m.StepsLeft = b - 1
	nd = Fn10930(m, cf, eA, eB, eC, 10, g0)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		goto ez
	}
	g1 = nd
	goto ex
ey:
	g2 = g1
	goto K
bg:
	eD = base.B2i32(av == 10)
	if av == 10 {
		hd = B
		eO = av
		eP = E
		cj = D
		eQ = G
		eR = A
		eS = x
		eT = eD
		goto bu
	}
	g3 = base.B2i32(av&-3 == 0)
	if av&-3 == 0 {
		v = B
		cn = g3
		F = E
		w = D
		d = G
		J = A
		t = x
		ai = eD
		goto n
	}
	g4 = g3
	g5 = eD
	goto bh
bi:
	ak = B
	al = u
	am = aI
	ah = 2
	an = D
	ao = G
	ap = A
	aq = x
	ar = aJ
	goto b
bj:
	eE = 0
	nt = m.G1
	if nt == 2 {
		goto eA
	}
	ch = eE
	g7 = eE
eB:
	nA = m.G1
	if nA == 2 {
		goto eC
	}
	g8 = eE
eD:
	nH = m.G1
	if nH == 0 {
		goto eE
	}
	eF = g7
eF:
	nJ = m.G1
	g9 = 0
	if base.B2i32(nJ == g9)|base.B2i32(g8 == g9) != 0 {
		goto eG
	}
	ha = ch
eH:
	nM = m.G1
	if nM == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nW = m.G1
	if nW == 1 {
		g = B
		h = e
		i = u
		j = aI
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = aJ
		s = 11
		goto a
	}
	eG = hc
	goto bk
eA:
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw - 8
	nx = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(nx)))
	ny = *(*int32)(unsafe.Add(a, uint32(g6)))
	nz = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	ch = ny
	g7 = nz
	goto eB
eJ:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = 0
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ch
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = eF
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 8
	hc = 0
	goto L
eC:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 4
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	g8 = nG
	goto eD
eE:
	nI = *(*int32)(unsafe.Add(a, _consts[20]))
	eF = nI
	goto eF
eG:
	m.StepsLeft = b - 1
	nK = Fn4026(m, eF, ch)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		goto eJ
	}
	ha = nK
	goto eH
eI:
	hc = ha
	goto L
bl:
	m.StepsLeft = b - 1
	Fn5140(m, u, 25212954)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		g = B
		h = e
		i = u
		j = a8
		k = a9
		l = ba
		n = bb
		o = bc
		p = c
		q = bd
		r = be
		s = 12
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	n2 = *(*int32)(unsafe.Add(a, _consts[21]))
	ci = n2
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5099(m, ci, 25279894, 0)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		g = ci
		h = e
		i = u
		j = eH
		k = eI
		l = eJ
		n = eK
		o = eL
		p = c
		q = eM
		r = eN
		s = 13
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = n7
	goto bw
bx:
	eU = 0
	n9 = m.G1
	if n9 == 2 {
		goto eK
	}
	cl = cj
	cm = ck
	eV = 25226624
	he = eU
	eW = eU
eL:
	oj = m.G1
	if oj == 2 {
		goto eM
	}
	eX = eU
eN:
	oq = m.G1
	if oq == 0 {
		goto eO
	}
	aK = he
eP:
	os = m.G1
	hg = 0
	if base.B2i32(os == hg)|base.B2i32(eX == hg) != 0 {
		goto eQ
	}
	eY = cm
eR:
	ov = m.G1
	if ov == 0 {
		goto eS
	}
	hi = cl
	eZ = eW
eT:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(eX == 1) != 0 {
		goto eU
	}
eV:
	oz = m.G1
	if oz == 0 {
		goto eW
	}
eX:
	oJ = m.G1
	if oJ == 1 {
		g = ck
		h = e
		i = u
		j = eO
		k = eP
		l = cj
		n = eQ
		o = eR
		p = c
		q = eS
		r = eT
		s = 14
		goto a
	}
	goto by
eK:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 20
	od = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(bf)))
	of = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	og = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	oi = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cl = oe
	cm = oi
	eV = of
	he = og
	eW = oh
	goto eL
M:
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = hn
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 4
	oF = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = hk
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = hl
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = hm
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 20
	goto eX
eM:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	eX = op
	goto eN
eO:
	or = m.G0
	hf = or - 16
	m.G0 = hf
	aK = hf
	goto eP
eQ:
	m.StepsLeft = b - 1
	ot = Fn4517(m, cm)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		hk = cl
		hl = cm
		hm = eW
		hn = 0
		goto M
	}
	eY = ot
	goto eR
eS:
	ow = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	hh = Fn7656(m, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(aK))) = hh
	hi = hh
	eZ = ow
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn5099(m, eZ, 25208123, aK)
	a = m.M
	b = m.StepsLeft
	hj = 1
	oy = m.G1
	if oy == hj {
		hk = hi
		hl = eY
		hm = eZ
		hn = hj
		goto M
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	co = d & 1
	goto bB
bC:
	if co != 0 {
		hp = co
		goto eY
	}
	oN = base.B2i32(d == 0)
	if d == 0 {
		cp = oN
		goto p
	}
	ho = d & 2
	if ho != 0 {
		cp = ho
		goto p
	}
	oO = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = oO&31 - 4
	switch bh {
	case 0:
		e2 = bh
		goto bG
	default:
		cp = bh
		goto p
	case 6:
		hp = bh
	case 11:
		e4 = bh
		goto bJ
	}
eY:
	e0 = hp
	goto bD
bE:
	m.StepsLeft = b - 1
	oQ = Fn7496(m, d, w)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		g = v
		h = e
		i = u
		j = e0
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 15
		goto a
	}
	e1 = oQ
	goto bF
bH:
	m.StepsLeft = b - 1
	oU = Fn7474(m, d, w)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		g = v
		h = e
		i = u
		j = e2
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 16
		goto a
	}
	e3 = oU
	goto bI
bK:
	m.StepsLeft = b - 1
	oY = Fn8704(m, d, w)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		g = v
		h = e
		i = u
		j = e4
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 17
		goto a
	}
	e5 = oY
	goto bL
bM:
	cq = cp
	goto bN
bO:
	o3 = m.G1
	if o3 == 2 {
		goto eZ
	}
	cs = d
	e6 = 42
	e7 = 1
	e8 = cq
e0:
	pc = m.G1
	pd = m.G1
	if pd == 2 {
		goto e1
	}
	hq = 0
e2:
	if base.B2i32(pc == 0)|base.B2i32(hq == 0) != 0 {
		goto e3
	}
	hs = cs
e4:
	pm = m.G1
	if pm == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	pw = m.G1
	if pw == 1 {
		g = v
		h = e
		i = u
		j = cq
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 18
		goto a
	}
	hu = ht
	goto bP
eZ:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 16
	o7 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(o7)))
	o8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	o9 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	pb = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = o8
	e6 = o9
	e7 = pa
	e8 = pb
	goto e0
e6:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = e8
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 16
	ht = 0
	goto N
e1:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	hq = pj
	goto e2
e3:
	hr = 1
	m.StepsLeft = b - 1
	pk = Fn10948(m, cs, e6, e7, e8, hr)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == hr {
		goto e6
	}
	hs = pk
	goto e4
e5:
	ht = hs
	goto N
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	cu = F & 1
	goto bR
bS:
	if cu != 0 {
		hw = cu
		goto e7
	}
	pz = base.B2i32(F == 0)
	if F == 0 {
		aM = F
		bm = pz
		goto r
	}
	hv = F & 2
	if hv != 0 {
		aM = F
		bm = hv
		goto r
	}
	pA = *(*int32)(unsafe.Add(a, uint32(F)))
	bi = pA&31 - 4
	switch bi {
	case 0:
		cG = F
		cH = bi
		goto bW
	default:
		aM = F
		bm = bi
		goto r
	case 6:
		hw = bi
	case 11:
		cI = F
		cJ = bi
		goto bZ
	}
e7:
	cv = hw
	goto bT
bU:
	e9 = 0
	pC = m.G1
	if pC == 2 {
		goto e8
	}
	aL = F
	aw = N
	hx = e9
	hy = e9
e9:
	pL = m.G1
	if pL == 2 {
		goto fa
	}
	bj = e9
fb:
	pS = m.G1
	if pS == 0 {
		goto fc
	}
	R = hx
	cx = hy
fd:
	pU = m.G1
	if cx != 0 {
		goto fe
	}
	hA = 1
ff:
	if hA != 0 {
		goto fg
	}
	Z = aL
fh:
	pZ = m.G1
	if pZ != 0 {
		goto fi
	}
	bk = base.B2i32(Z == 0)
fj:
	p0 = m.G1
	if p0 == 0 {
		goto fk
	}
fl:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(bj == 1) != 0 {
		goto fm
	}
	fb = Z
fn:
	p5 = m.G1
	if p5 == 0 {
		fc = fb
		goto O
	}
	bl = fb
y:
	p6 = m.G1
	if p6 == 0 {
		goto fo
	}
	cy = bl
	cz = aw
fp:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(bj == 2) != 0 {
		goto fq
	}
fr:
	p9 = m.G1
	if p9 == 0 {
		goto fs
	}
	cA = cy
ft:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(bj == 3) != 0 {
		goto fu
	}
	hF = cA
fv:
	fc = hF
O:
	qf = m.G1
	if qf == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	qp = m.G1
	if qp == 1 {
		g = v
		h = e
		i = u
		j = N
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cv
		s = 19
		goto a
	}
	fd = hG
	goto bV
e8:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 16
	pG = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(cw)))
	pI = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	pJ = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aL = pH
	aw = pK
	hx = pI
	hy = pJ
	goto e9
f:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = cE
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cB
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = cD
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 16
	hG = 0
	goto P
fa:
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO - 4
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	bj = pR
	goto fb
fc:
	pT = m.G0
	hz = pT - 16
	m.G0 = hz
	R = hz
	cx = base.B2i32(aL&1 == 0)
	goto fd
fe:
	hA = pU
	goto ff
fg:
	pV = m.G1
	hB = 0
	if base.B2i32(pV == hB)|base.B2i32(bj == hB) != 0 {
		goto fx
	}
	fa = aL
fy:
	pY = m.G1
	if pY == 0 {
		fc = fa
		goto O
	}
	Z = fa
	goto fh
fx:
	m.StepsLeft = b - 1
	pW = Fn7502(m, aL, aw)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		cB = aL
		cC = aw
		cD = cx
		cE = 0
		goto f
	}
	fa = pW
	goto fy
fi:
	bk = cx
	goto fj
fk:
	if bk != 0 {
		bl = Z
		goto y
	}
	if Z&2 != 0 {
		bl = Z
		goto y
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if p1&31 != 10 {
		bl = Z
		goto y
	}
	goto fl
fm:
	m.StepsLeft = b - 1
	p3 = Fn4310(m, Z, aw)
	a = m.M
	b = m.StepsLeft
	hC = 1
	p4 = m.G1
	if p4 == hC {
		cB = Z
		cC = aw
		cD = bk
		cE = hC
		goto f
	}
	fb = p3
	goto fn
fo:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	cy = R + 12
	cz = R + 8
	goto fp
fq:
	hD = 1
	m.StepsLeft = b - 1
	Fn7463(m, cy, cz, hD)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == hD {
		cB = cy
		cC = cz
		cD = bk
		cE = 2
		goto f
	}
	goto fr
fs:
	qa = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cA = qb
	goto ft
fu:
	hE = 1
	m.StepsLeft = b - 1
	qd = Fn10915(m, cA, 43, hE, R)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == hE {
		cB = cA
		cC = cz
		cD = bk
		cE = 3
		goto f
	}
	hF = qd
	goto fv
fw:
	m.G0 = R + 16
	hG = fc
	goto P
bX:
	m.StepsLeft = b - 1
	qs = Fn7472(m, cG, N)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		g = v
		h = e
		i = u
		j = N
		k = cG
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cH
		s = 20
		goto a
	}
	fe = qs
	goto bY
b0:
	m.StepsLeft = b - 1
	qw = Fn8700(m, cI, N)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		g = v
		h = e
		i = u
		j = N
		k = cI
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cJ
		s = 21
		goto a
	}
	ff = qw
	goto b1
b2:
	cK = N
	goto b3
b4:
	qB = m.G1
	if qB == 2 {
		goto fz
	}
	cM = aM
	fg = 43
	fh = 1
	fi = cK
fA:
	qK = m.G1
	qL = m.G1
	if qL == 2 {
		goto fB
	}
	hH = 0
fC:
	if base.B2i32(qK == 0)|base.B2i32(hH == 0) != 0 {
		goto fD
	}
	hJ = cM
fE:
	qU = m.G1
	if qU == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	q4 = m.G1
	if q4 == 1 {
		g = v
		h = e
		i = u
		j = cK
		k = aM
		l = w
		n = d
		o = J
		p = c
		q = t
		r = bm
		s = 22
		goto a
	}
	hL = hK
	goto b5
fz:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 16
	qF = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(qF)))
	qG = *(*int32)(unsafe.Add(a, uint32(cL)))
	qH = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	qJ = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = qG
	fg = qH
	fh = qI
	fi = qJ
	goto fA
fG:
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = 0
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 4
	q0 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = fi
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 + 16
	hK = 0
	goto Q
fB:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 4
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	hH = qR
	goto fC
fD:
	hI = 1
	m.StepsLeft = b - 1
	qS = Fn10948(m, cM, fg, fh, fi, hI)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == hI {
		goto fG
	}
	hJ = qS
	goto fE
fF:
	hK = hJ
	goto Q
b6:
	q6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if q6&31 != 12 {
		fQ = v
		fR = e
		dO = u
		fS = bn
		fT = C
		fU = w
		fV = f
		fW = d
		fX = J
		fY = c
		fZ = t
		f0 = bo
		goto dc
	}
	hM = *(*int32)(unsafe.Add(a, uint32(u+16)))
	hN = hM & -2
	fj = hN
	y = hM
	z = hN
	goto b7
b8:
	cO = fj
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 27759072 {
		hO = cO
		goto cd
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cO+52)))
	if fk != 0 {
		cO = fk
		goto fH
	}
	fl = fk
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn5139(m, z, 27759072)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		g = v
		h = e
		i = fl
		j = y
		k = C
		l = w
		n = d
		o = J
		p = c
		q = t
		r = z
		s = 23
		goto a
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if y&1 == 0 {
		goto fI
	}
	fm = J
fJ:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(fm+60))))
	bp = base.B2i32(rd == 0)
	H = fm
	goto cf
fI:
	rc = *(*int32)(unsafe.Add(a, uint32(J)))
	fm = rc
	goto fJ
cg:
	hP = re
	goto ch
ci:
	m.StepsLeft = b - 1
	rg = Fn5045(m, C, t)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		g = v
		h = e
		i = bp
		j = y
		k = C
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 24
		goto a
	}
	cP = rg
	goto cj
ck:
	rj = base.B2i32(cP == 0)
	if cP == 0 {
		fu = rj
		bx = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	cQ = C & 1
	goto cl
cm:
	if cQ != 0 {
		hR = cQ
		goto fK
	}
	rl = base.B2i32(C == 0)
	if C == 0 {
		c6 = rl
		aO = C
		goto s
	}
	hQ = C & 2
	if hQ != 0 {
		c6 = hQ
		aO = C
		goto s
	}
	rm = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = rm&31 - 4
	switch bq {
	case 0:
		bv = bq
		c2 = C
		goto cr
	default:
		c6 = bq
		aO = C
		goto s
	case 6:
		hR = bq
	case 11:
		bw = bq
		c4 = C
		goto cv
	}
fK:
	br = hR
	goto cn
co:
	fn = 0
	ro = m.G1
	if ro == 2 {
		goto fL
	}
	aN = C
	ax = d
	hS = fn
	hT = fn
fM:
	rx = m.G1
	if rx == 2 {
		goto fN
	}
	bs = fn
fO:
	rE = m.G1
	if rE == 0 {
		goto fP
	}
	S = hS
	cS = hT
fQ:
	rG = m.G1
	if cS != 0 {
		goto fR
	}
	hV = 1
fS:
	if hV != 0 {
		goto fT
	}
	aa = aN
fU:
	rL = m.G1
	if rL != 0 {
		goto fV
	}
	bt = base.B2i32(aa == 0)
fW:
	rM = m.G1
	if rM == 0 {
		goto fX
	}
fY:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(bs == 1) != 0 {
		goto fZ
	}
	fp = aa
f0:
	rR = m.G1
	if rR == 0 {
		fq = fp
		goto R
	}
	bu = fp
z:
	rS = m.G1
	if rS == 0 {
		goto f1
	}
	cT = bu
	cU = ax
f2:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(bs == 2) != 0 {
		goto f3
	}
f4:
	rV = m.G1
	if rV == 0 {
		goto f5
	}
	cV = cT
f6:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(bs == 3) != 0 {
		goto f7
	}
	h0 = cV
f8:
	fq = h0
R:
	r1 = m.G1
	if r1 == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	sb = m.G1
	if sb == 1 {
		g = v
		h = e
		i = br
		j = y
		k = C
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 25
		goto a
	}
	c1 = h1
	goto cp
fL:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 16
	rs = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(rs)))
	rt = *(*int32)(unsafe.Add(a, uint32(cR)))
	ru = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	rw = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aN = rt
	ax = rw
	hS = ru
	hT = rv
	goto fM
g:
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = cZ
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 + 4
	r7 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cW
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = cY
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa + 16
	h1 = 0
	goto S
fN:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	bs = rD
	goto fO
fP:
	rF = m.G0
	hU = rF - 16
	m.G0 = hU
	S = hU
	cS = base.B2i32(aN&1 == 0)
	goto fQ
fR:
	hV = rG
	goto fS
fT:
	rH = m.G1
	hW = 0
	if base.B2i32(rH == hW)|base.B2i32(bs == hW) != 0 {
		goto ga
	}
	fo = aN
gb:
	rK = m.G1
	if rK == 0 {
		fq = fo
		goto R
	}
	aa = fo
	goto fU
ga:
	m.StepsLeft = b - 1
	rI = Fn7503(m, aN, ax)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		cW = aN
		cX = ax
		cY = cS
		cZ = 0
		goto g
	}
	fo = rI
	goto gb
fV:
	bt = cS
	goto fW
fX:
	if bt != 0 {
		bu = aa
		goto z
	}
	if aa&2 != 0 {
		bu = aa
		goto z
	}
	rN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if rN&31 != 10 {
		bu = aa
		goto z
	}
	goto fY
fZ:
	m.StepsLeft = b - 1
	rP = Fn4315(m, aa, ax)
	a = m.M
	b = m.StepsLeft
	hX = 1
	rQ = m.G1
	if rQ == hX {
		cW = aa
		cX = ax
		cY = bt
		cZ = hX
		goto g
	}
	fp = rP
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	cT = S + 12
	cU = S + 8
	goto f2
f3:
	hY = 1
	m.StepsLeft = b - 1
	Fn7463(m, cT, cU, hY)
	a = m.M
	b = m.StepsLeft
	rU = m.G1
	if rU == hY {
		cW = cT
		cX = cU
		cY = bt
		cZ = 2
		goto g
	}
	goto f4
f5:
	rW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cV = rX
	goto f6
f7:
	hZ = 1
	m.StepsLeft = b - 1
	rZ = Fn10915(m, cV, 45, hZ, S)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == hZ {
		cW = cV
		cX = cU
		cY = bt
		cZ = 3
		goto g
	}
	h0 = rZ
	goto f8
f9:
	m.G0 = S + 16
	h1 = fq
	goto S
cq:
	if v != 0 {
		az = br
		I = c1
		O = w
		goto d
	}
	ak = v
	al = br
	am = y
	ah = c1
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cs:
	m.StepsLeft = b - 1
	se = Fn7473(m, c2, d)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		g = v
		h = e
		i = bv
		j = y
		k = c2
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 26
		goto a
	}
	c3 = se
	goto ct
cu:
	if v != 0 {
		az = bv
		I = c3
		O = w
		goto d
	}
	ak = v
	al = bv
	am = y
	ah = c3
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cw:
	m.StepsLeft = b - 1
	si = Fn8703(m, c4, d)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		g = v
		h = e
		i = bw
		j = y
		k = c4
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 27
		goto a
	}
	c5 = si
	goto cx
cy:
	if v != 0 {
		az = bw
		I = c5
		O = w
		goto d
	}
	ak = v
	al = bw
	am = y
	ah = c5
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cz:
	aP = c6
	goto cA
cB:
	sn = m.G1
	if sn == 2 {
		goto gc
	}
	c8 = aO
	fr = 45
	fs = 1
	ft = aP
gd:
	sw = m.G1
	sx = m.G1
	if sx == 2 {
		goto ge
	}
	h2 = 0
gf:
	if base.B2i32(sw == 0)|base.B2i32(h2 == 0) != 0 {
		goto gg
	}
	h4 = c8
gh:
	sG = m.G1
	if sG == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	sQ = m.G1
	if sQ == 1 {
		g = v
		h = e
		i = aP
		j = y
		k = aO
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 28
		goto a
	}
	da = h5
	goto cC
gc:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 16
	sr = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(sr)))
	ss = *(*int32)(unsafe.Add(a, uint32(c7)))
	st = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	su = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = ss
	fr = st
	fs = su
	ft = sv
	goto gd
gj:
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = 0
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 4
	sM = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = ft
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 16
	h5 = 0
	goto T
ge:
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA - 4
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	h2 = sD
	goto gf
gg:
	h3 = 1
	m.StepsLeft = b - 1
	sE = Fn10948(m, c8, fr, fs, ft, h3)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == h3 {
		goto gj
	}
	h4 = sE
	goto gh
gi:
	h5 = h4
	goto T
cD:
	if v != 0 {
		az = aP
		I = da
		O = w
		goto d
	}
	ak = v
	al = aP
	am = y
	ah = da
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cE:
	h6 = base.B2i32(v == 0)
	if v == 0 {
		ak = v
		al = h6
		am = y
		ah = bx
		an = w
		ao = d
		ap = H
		aq = t
		ar = z
		goto b
	}
	fv = h6
	goto cF
cG:
	fw = 0
	sU = m.G1
	if sU == 2 {
		goto gk
	}
	aQ = w
	ay = 3
	h7 = fw
	h8 = fw
gl:
	s3 = m.G1
	if s3 == 2 {
		goto gm
	}
	by = fw
gn:
	ta = m.G1
	if ta == 0 {
		goto gp
	}
	T = h7
	dc = h8
gq:
	tc = m.G1
	if dc != 0 {
		goto gr
	}
	ia = 1
gs:
	if ia != 0 {
		goto gt
	}
	ab = aQ
gu:
	th = m.G1
	if th != 0 {
		goto gv
	}
	bz = base.B2i32(ab == 0)
gw:
	ti = m.G1
	if ti == 0 {
		goto gx
	}
gy:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(by == 1) != 0 {
		goto gz
	}
	fy = ab
gA:
	tn = m.G1
	if tn == 0 {
		fz = fy
		goto U
	}
	bA = fy
A:
	to = m.G1
	if to == 0 {
		goto gB
	}
	dd = bA
	de = ay
gC:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(by == 2) != 0 {
		goto gD
	}
gE:
	tr = m.G1
	if tr == 0 {
		goto gF
	}
	df = dd
gG:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(by == 3) != 0 {
		goto gH
	}
	ig = df
gI:
	fz = ig
U:
	tx = m.G1
	if tx == 0 {
		goto gJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	tH = m.G1
	if tH == 1 {
		g = v
		h = e
		i = fv
		j = y
		k = bx
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 29
		goto a
	}
	ii = ih
	goto cH
gk:
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX - 16
	sY = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(sY)))
	sZ = *(*int32)(unsafe.Add(a, uint32(db)))
	s0 = *(*int32)(unsafe.Add(a, uint32(db)+8))
	s1 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	aQ = sZ
	ay = s2
	h7 = s0
	h8 = s1
	goto gl
h:
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = dj
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 4
	tD = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dg
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = di
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 16
	ih = 0
	goto V
gm:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 4
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	by = s9
	goto gn
gp:
	tb = m.G0
	h9 = tb - 16
	m.G0 = h9
	T = h9
	dc = base.B2i32(aQ&1 == 0)
	goto gq
gr:
	ia = tc
	goto gs
gt:
	td = m.G1
	ib = 0
	if base.B2i32(td == ib)|base.B2i32(by == ib) != 0 {
		goto gK
	}
	fx = aQ
gL:
	tg = m.G1
	if tg == 0 {
		fz = fx
		goto U
	}
	ab = fx
	goto gu
gK:
	m.StepsLeft = b - 1
	te = Fn7502(m, aQ, ay)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		dg = aQ
		dh = ay
		di = dc
		dj = 0
		goto h
	}
	fx = te
	goto gL
gv:
	bz = dc
	goto gw
gx:
	if bz != 0 {
		bA = ab
		goto A
	}
	if ab&2 != 0 {
		bA = ab
		goto A
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if tj&31 != 10 {
		bA = ab
		goto A
	}
	goto gy
gz:
	m.StepsLeft = b - 1
	tl = Fn4310(m, ab, ay)
	a = m.M
	b = m.StepsLeft
	ic = 1
	tm = m.G1
	if tm == ic {
		dg = ab
		dh = ay
		di = bz
		dj = ic
		goto h
	}
	fy = tl
	goto gA
gB:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ay
	dd = T + 12
	de = T + 8
	goto gC
gD:
	id = 1
	m.StepsLeft = b - 1
	Fn7463(m, dd, de, id)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == id {
		dg = dd
		dh = de
		di = bz
		dj = 2
		goto h
	}
	goto gE
gF:
	ts = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ts
	tt = *(*int32)(unsafe.Add(a, uint32(T)+12))
	df = tt
	goto gG
gH:
	ie = 1
	m.StepsLeft = b - 1
	tv = Fn10915(m, df, 43, ie, T)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == ie {
		dg = df
		dh = de
		di = bz
		dj = 3
		goto h
	}
	ig = tv
	goto gI
gJ:
	m.G0 = T + 16
	ih = fz
	goto V
cI:
	if v <= 0 {
		bJ = v
		dP = e
		dQ = az
		dR = y
		dS = I
		dT = O
		dU = f
		dV = d
		dW = H
		dX = c
		dY = t
		dZ = z
		goto G
	}
	if v != 1 {
		bJ = v
		dP = e
		dQ = az
		dR = y
		dS = I
		dT = O
		dU = f
		dV = d
		dW = H
		dX = c
		dY = t
		dZ = z
		goto G
	}
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	dl = ij & 1
	ac = ij
	goto cJ
cK:
	if dl != 0 {
		dm = dl
		aA = ac
		goto F
	}
	tK = base.B2i32(ac == 0)
	if ac == 0 {
		fA = tK
		goto W
	}
	ik = ac & 2
	if ik != 0 {
		fA = ik
		goto W
	}
	il = *(*int32)(unsafe.Add(a, uint32(ac)))
	im = base.B2i32(il&31 == 10)
	if il&31 == 10 {
		dm = im
		aA = ac
		goto F
	}
	fA = im
W:
	fB = fA
	goto cL
cM:
	m.StepsLeft = b - 1
	tM = Fn7704(m, ac)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		g = fB
		h = e
		i = ac
		j = y
		k = I
		l = O
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 30
		goto a
	}
	in = tM
	goto cN
cO:
	m.StepsLeft = b - 1
	tP = Fn7540(m, aA, O)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		g = dm
		h = e
		i = aA
		j = y
		k = I
		l = O
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 31
		goto a
	}
	fC = tP
	goto cP
cQ:
	if fC&-3 != 0 {
		goto gM
	}
	fD = aA
gN:
	dn = base.B2i32(fD&1 == 0)
	ad = fD
	goto cR
gM:
	fD = O
	goto gN
cT:
	m.StepsLeft = b - 1
	tU = Fn7484(m, ad)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		g = dn
		h = e
		i = aA
		j = y
		k = I
		l = O
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 32
		goto a
	}
	io = tU
	goto cU
cV:
	ip = base.B2i32(U < 0)
	if U < 0 {
		i3 = ip
		i4 = e
		i5 = U
		i6 = y
		i7 = I
		i8 = O
		i9 = f
		ja = d
		jb = ad
		jc = c
		jd = t
		je = z
		goto dj
	}
	do = ip
	goto cW
cX:
	iq = 0
	tY = m.G1
	if tY == 2 {
		goto gO
	}
	dp = U
	is = iq
gP:
	t5 = m.G1
	if t5 == 2 {
		goto gQ
	}
	it = iq
gR:
	uc = m.G1
	if uc == 0 {
		goto gS
	}
	fE = is
gT:
	ue = m.G1
	iu = 0
	if base.B2i32(ue == iu)|base.B2i32(it == iu) != 0 {
		goto gU
	}
	iv = dp
gV:
	uh = m.G1
	if uh == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ur = m.G1
	if ur == 1 {
		g = do
		h = e
		i = U
		j = y
		k = I
		l = O
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 33
		goto a
	}
	aj = ix
	goto cY
gO:
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 - 8
	t2 = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(t2)))
	t3 = *(*int32)(unsafe.Add(a, uint32(ir)))
	t4 = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	dp = t3
	is = t4
	goto gP
gX:
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = 0
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + 4
	un = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = dp
	*(*int32)(unsafe.Add(a, uint32(iw)+4)) = fE
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 8
	ix = 0
	goto X
gQ:
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 - 4
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	it = ub
	goto gR
gS:
	ud = *(*int32)(unsafe.Add(a, _consts[20]))
	fE = ud
	goto gT
gU:
	m.StepsLeft = b - 1
	uf = Fn4026(m, fE, dp)
	a = m.M
	b = m.StepsLeft
	ug = m.G1
	if ug == 1 {
		goto gX
	}
	iv = uf
	goto gV
gW:
	ix = iv
	goto X
cZ:
	m.StepsLeft = b - 1
	ut = Fn7496(m, d, ad)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		g = do
		h = e
		i = U
		j = y
		k = I
		l = aj
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 34
		goto a
	}
	dq = ut
	goto c0
c1:
	fF = 0
	uw = m.G1
	if uw == 2 {
		goto gY
	}
	aR = I
	aB = dq
	iy = fF
	iz = fF
gZ:
	uF = m.G1
	if uF == 2 {
		goto g0
	}
	bB = fF
g1:
	uM = m.G1
	if uM == 0 {
		goto g2
	}
	V = iy
	ds = iz
g3:
	uO = m.G1
	if ds != 0 {
		goto g4
	}
	iB = 1
g5:
	if iB != 0 {
		goto g6
	}
	ae = aR
g7:
	uT = m.G1
	if uT != 0 {
		goto g8
	}
	bC = base.B2i32(ae == 0)
g9:
	uU = m.G1
	if uU == 0 {
		goto ha
	}
hb:
	uW = m.G1
	if base.B2i32(uW == 0)|base.B2i32(bB == 1) != 0 {
		goto hc
	}
	fH = ae
hd:
	uZ = m.G1
	if uZ == 0 {
		fI = fH
		goto Y
	}
	bD = fH
B:
	u0 = m.G1
	if u0 == 0 {
		goto he
	}
	dt = bD
	du = aB
hf:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(bB == 2) != 0 {
		goto hg
	}
hh:
	u3 = m.G1
	if u3 == 0 {
		goto hi
	}
	dv = dt
hj:
	u6 = m.G1
	if base.B2i32(u6 == 0)|base.B2i32(bB == 3) != 0 {
		goto hk
	}
	iG = dv
hl:
	fI = iG
Y:
	u9 = m.G1
	if u9 == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	vj = m.G1
	if vj == 1 {
		g = dq
		h = e
		i = U
		j = y
		k = I
		l = aj
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 35
		goto a
	}
	fJ = iH
	goto c2
gY:
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz - 16
	uA = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(uA)))
	uB = *(*int32)(unsafe.Add(a, uint32(dr)))
	uC = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	uD = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	uE = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	aR = uB
	aB = uE
	iy = uC
	iz = uD
	goto gZ
i:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = dz
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 4
	vf = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dw
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = dy
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 16
	iH = 0
	goto Z
g0:
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI - 4
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	bB = uL
	goto g1
g2:
	uN = m.G0
	iA = uN - 16
	m.G0 = iA
	V = iA
	ds = base.B2i32(aR&1 == 0)
	goto g3
g4:
	iB = uO
	goto g5
g6:
	uP = m.G1
	iC = 0
	if base.B2i32(uP == iC)|base.B2i32(bB == iC) != 0 {
		goto hn
	}
	fG = aR
ho:
	uS = m.G1
	if uS == 0 {
		fI = fG
		goto Y
	}
	ae = fG
	goto g7
hn:
	m.StepsLeft = b - 1
	uQ = Fn7503(m, aR, aB)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		dw = aR
		dx = aB
		dy = ds
		dz = 0
		goto i
	}
	fG = uQ
	goto ho
g8:
	bC = ds
	goto g9
ha:
	if bC != 0 {
		bD = ae
		goto B
	}
	if ae&2 != 0 {
		bD = ae
		goto B
	}
	uV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uV&31 != 10 {
		bD = ae
		goto B
	}
	goto hb
hc:
	m.StepsLeft = b - 1
	uX = Fn4315(m, ae, aB)
	a = m.M
	b = m.StepsLeft
	iD = 1
	uY = m.G1
	if uY == iD {
		dw = ae
		dx = aB
		dy = bC
		dz = iD
		goto i
	}
	fH = uX
	goto hd
he:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aB
	dt = V + 12
	du = V + 8
	goto hf
hg:
	iE = 1
	m.StepsLeft = b - 1
	Fn7463(m, dt, du, iE)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == iE {
		dw = dt
		dx = du
		dy = bC
		dz = 2
		goto i
	}
	goto hh
hi:
	u4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = u4
	u5 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dv = u5
	goto hj
hk:
	iF = 1
	m.StepsLeft = b - 1
	u7 = Fn10915(m, dv, 45, iF, V)
	a = m.M
	b = m.StepsLeft
	u8 = m.G1
	if u8 == iF {
		dw = dv
		dx = du
		dy = bC
		dz = 3
		goto i
	}
	iG = u7
	goto hl
hm:
	m.G0 = V + 16
	iH = fI
	goto Z
c3:
	dB = dq
	goto c4
c5:
	iI = vk
	goto c6
c7:
	dC = dB
	bE = U
	dD = fJ
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(f == 36) != 0 {
		goto hq
	}
	bI = dD
hr:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(f == 37) != 0 {
		goto hs
	}
	fO = dC
ht:
	we = m.G1
	if we == 0 {
		goto hu
	}
	iT = bE
hv:
	iU = fO
	iV = iT
	iW = bI
	goto c8
hq:
	fK = 0
	vn = m.G1
	if vn == 2 {
		goto hw
	}
	aS = dD
	aC = d
	iJ = fK
	iK = fK
hx:
	vw = m.G1
	if vw == 2 {
		goto hy
	}
	bF = fK
hz:
	vD = m.G1
	if vD == 0 {
		goto hA
	}
	W = iJ
	dF = iK
hB:
	vF = m.G1
	if dF != 0 {
		goto hC
	}
	iM = 1
hD:
	if iM != 0 {
		goto hE
	}
	af = aS
hF:
	vK = m.G1
	if vK != 0 {
		goto hG
	}
	bG = base.B2i32(af == 0)
hH:
	vL = m.G1
	if vL == 0 {
		goto hI
	}
hJ:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(bF == 1) != 0 {
		goto hK
	}
	fM = af
hL:
	vQ = m.G1
	if vQ == 0 {
		fN = fM
		goto aa
	}
	bH = fM
C:
	vR = m.G1
	if vR == 0 {
		goto hM
	}
	dG = bH
	dH = aC
hN:
	vS = m.G1
	if base.B2i32(vS == 0)|base.B2i32(bF == 2) != 0 {
		goto hO
	}
hP:
	vU = m.G1
	if vU == 0 {
		goto hQ
	}
	dI = dG
hR:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(bF == 3) != 0 {
		goto hS
	}
	iR = dI
hT:
	fN = iR
aa:
	v0 = m.G1
	if v0 == 0 {
		goto hU
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	wa = m.G1
	if wa == 1 {
		g = dC
		h = e
		i = bE
		j = y
		k = I
		l = aj
		n = d
		o = dD
		p = c
		q = t
		r = z
		s = 36
		goto a
	}
	bI = iS
	goto hr
hw:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 16
	vr = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(vr)))
	vs = *(*int32)(unsafe.Add(a, uint32(dE)))
	vt = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	vu = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	vv = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	aS = vs
	aC = vv
	iJ = vt
	iK = vu
	goto hx
j:
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = dM
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 4
	v6 = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dJ
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = dL
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 16
	iS = 0
	goto ab
hy:
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz - 4
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	bF = vC
	goto hz
hA:
	vE = m.G0
	iL = vE - 16
	m.G0 = iL
	W = iL
	dF = base.B2i32(aS&1 == 0)
	goto hB
hC:
	iM = vF
	goto hD
hE:
	vG = m.G1
	iN = 0
	if base.B2i32(vG == iN)|base.B2i32(bF == iN) != 0 {
		goto hV
	}
	fL = aS
hW:
	vJ = m.G1
	if vJ == 0 {
		fN = fL
		goto aa
	}
	af = fL
	goto hF
hV:
	m.StepsLeft = b - 1
	vH = Fn7502(m, aS, aC)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		dJ = aS
		dK = aC
		dL = dF
		dM = 0
		goto j
	}
	fL = vH
	goto hW
hG:
	bG = dF
	goto hH
hI:
	if bG != 0 {
		bH = af
		goto C
	}
	if af&2 != 0 {
		bH = af
		goto C
	}
	vM = *(*int32)(unsafe.Add(a, uint32(af)))
	if vM&31 != 10 {
		bH = af
		goto C
	}
	goto hJ
hK:
	m.StepsLeft = b - 1
	vO = Fn4310(m, af, aC)
	a = m.M
	b = m.StepsLeft
	iO = 1
	vP = m.G1
	if vP == iO {
		dJ = af
		dK = aC
		dL = bG
		dM = iO
		goto j
	}
	fM = vO
	goto hL
hM:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aC
	dG = W + 12
	dH = W + 8
	goto hN
hO:
	iP = 1
	m.StepsLeft = b - 1
	Fn7463(m, dG, dH, iP)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == iP {
		dJ = dG
		dK = dH
		dL = bG
		dM = 2
		goto j
	}
	goto hP
hQ:
	vV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dI = vW
	goto hR
hS:
	iQ = 1
	m.StepsLeft = b - 1
	vY = Fn10915(m, dI, 43, iQ, W)
	a = m.M
	b = m.StepsLeft
	vZ = m.G1
	if vZ == iQ {
		dJ = dI
		dK = dH
		dL = bG
		dM = 3
		goto j
	}
	iR = vY
	goto hT
hU:
	m.G0 = W + 16
	iS = fN
	goto ab
hs:
	m.StepsLeft = b - 1
	wc = Fn4046(m, aj, bI)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		g = dC
		h = e
		i = bE
		j = y
		k = I
		l = aj
		n = d
		o = bI
		p = c
		q = t
		r = z
		s = 37
		goto a
	}
	fO = wc
	goto ht
hu:
	fP = bE - 1
	if fP != 0 {
		dC = fO
		bE = fP
		dD = bI
		goto hp
	}
	iT = fP
	goto hv
c9:
	iX = I
	goto da
db:
	m.G0 = c + 16
	m.StepsLeft = b
	return ah
dd:
	m.StepsLeft = b - 1
	Fn5140(m, dO, 25212954)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		g = fQ
		h = fR
		i = dO
		j = fS
		k = fT
		l = fU
		n = fW
		o = fX
		p = fY
		q = fZ
		r = f0
		s = 38
		goto a
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	iY = 1
	wl = m.G1
	if wl == 2 {
		goto hX
	}
	d0 = bJ
	f2 = iY
	f3 = iY
hY:
	wt = m.G1
	if wt == 2 {
		goto hZ
	}
	f4 = 0
h0:
	wA = m.G1
	iZ = 0
	if base.B2i32(wA == iZ)|base.B2i32(f4 == iZ) != 0 {
		goto h1
	}
	f5 = d0
h2:
	wD = m.G1
	if base.B2i32(wD == 0)|base.B2i32(f4 == 1) != 0 {
		goto h3
	}
h4:
	wF = m.G1
	if wF == 0 {
		goto h5
	}
h6:
	wP = m.G1
	if wP == 1 {
		g = bJ
		h = dP
		i = dQ
		j = dR
		k = dS
		l = dT
		n = dV
		o = dW
		p = dX
		q = dY
		r = dZ
		s = 39
		goto a
	}
	goto dh
hX:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 12
	wp = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(f1)))
	wr = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	d0 = wq
	f2 = wr
	f3 = ws
	goto hY
ac:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = i2
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = i1
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = f3
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 12
	goto h6
hZ:
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww - 4
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	f4 = wz
	goto h0
h1:
	m.StepsLeft = b - 1
	wB = Fn10881(m, d0, f2, f3)
	a = m.M
	b = m.StepsLeft
	wC = m.G1
	if wC == 1 {
		i1 = d0
		i2 = 0
		goto ac
	}
	f5 = wB
	goto h2
h3:
	m.StepsLeft = b - 1
	Fn5273(m, f5)
	a = m.M
	b = m.StepsLeft
	i0 = 1
	wE = m.G1
	if wE == i0 {
		i1 = f5
		i2 = i0
		goto ac
	}
	goto h4
h5:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	wS = *(*int32)(unsafe.Add(a, _consts[22]))
	f7 = wS
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn5099(m, f7, 25254783, 0)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		g = f7
		h = i4
		i = i5
		j = i6
		k = i7
		l = i8
		n = ja
		o = jb
		p = jc
		q = jd
		r = je
		s = 40
		goto a
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, kw, kx, ky, kz, kA, s, kB, kC, kD, kE, kF, kG, kH, cx, a2 int32
	var n, c, ex, ey, a3, kI, kJ, kK, kL, kM, kN, kO, d, kP, ez, a4 int32
	var o, kQ, cy, eA, eB, eC, cz, a5, kR, eD, eE, kS, kT, kU, kV, kW int32
	var eF, kX, kY, a6, eG, kZ, k0, k1, k2, k3, k4, k5, eH, k6, k7, a7 int32
	var k8, eI, cA, k9, la, v, lb, eJ, lc, eK, ld, le, lf, lg, lh, li int32
	var eL, lj, lk, ll, eM, lm, cB, ln, q, l, lo, a8, lp, eN, aw, w int32
	var eO, lq, lr, eP, ls, lt, lu, lv, lw, eQ, lx, ly, a9, eR, lz, lA int32
	var lB, lC, lD, lE, lF, eS, lG, lH, ba, lI, eT, cC, lJ, lK, x, lL int32
	var eU, lM, eV, lN, lO, lP, lQ, lR, lS, eW, lT, lU, lV, eX, eY, lW int32
	var eZ, bb, lX, lY, lZ, cD, l4, bc, l5, l6, l7, bd, e0, e1, cE, p int32
	var l8, l9, e2, ma, e3, mb, e4, mc, e5, md, e6, t, e7, me, e8, mf int32
	var e9, mg, fa, mh, fb, fc, be, cF, cG, mi, fd, mj, mk, ml, mm, mn int32
	var fe, mo, mp, bf, ff, mq, mr, ms, mt, mu, mv, mw, fg, mx, my, bg int32
	var mz, fh, cH, mA, mB, y, mC, fi, mD, fj, mE, mF, mG, mH, mI, mJ int32
	var fk, mK, mL, mM, fl, mN, fm, bh, bi, bj, mO, mP, mQ, fn, mR, bk int32
	var fo, fp, fq, cI, cJ, cK, mS, mT, mU, fr, cL, fs, ft, cM, bl, cN int32
	var mV, fu, mW, mX, mY, mZ, m0, fv, m1, m2, bm, fw, m3, m4, m5, m6 int32
	var m7, m8, m9, fx, na, nb, bn, nc, fy, cO, nd, ne, z, nf, fz, ng int32
	var fA, nh, ni, nj, nk, nl, nm, fB, nn, no, np, fC, nq, cP, nr, ax int32
	var r, A, fD, ay, fE, ns, nt, nu, nv, fF, az, B, fG, nw, nx, fH int32
	var ny, nz, nA, nB, nC, fI, nD, nE, bo, fJ, nF, nG, nH, nI, nJ, nK int32
	var nL, fK, nM, nN, bp, nO, fL, cQ, nP, nQ, C, nR, fM, nS, fN, nT int32
	var nU, nV, nW, nX, nY, fO, nZ, n0, n1, fP, n2, fQ, bq, n3, n4, n5 int32
	var fR, n6, br, fS, fT, fU, fV, cR, cS, cT, cU, cV, n7, cW, fW, fX int32
	var cX, bs, n8, fY, n9, oa, ob, oc, od, fZ, oe, of, bt, f0, og, oh int32
	var oi, oj, ok, ol, om, f1, on, oo, bu, op, f2, cY, oq, or, D, os int32
	var f3, ot, f4, ou, ov, ow, ox, oy, oz, f5, oA, oB, oC, f6, oD, cZ int32
	var oE, aA, E, F, f7, aB, f8, oF, f9, aC, G, ga, oG, oH, gb, oI int32
	var oJ, oK, oL, oM, gc, oN, oO, bv, gd, oP, oQ, oR, oS, oT, oU, oV int32
	var ge, oW, oX, bw, oY, gf, c0, oZ, o0, H, o1, gg, o2, gh, o3, o4 int32
	var o5, o6, o7, o8, gi, o9, pa, pb, gj, pc, gk, bx, pd, pe, pf, gl int32
	var pg, by, gm, gn, gp, gq, c1, c2, c3, c4, c5, ph, c6, gr, gs, c7 int32
	var bz, pi, gt, pj, pk, pl, pm, pn, gu, po, pp, bA, gv, pq, pr, ps int32
	var pt, pu, pv, pw, gw, px, py, bB, pz, gx, c8, pA, pB, I, pC, gy int32
	var pD, gz, pE, pF, pG, pH, pI, pJ, gA, pK, pL, pM, gB, pN, c9, pO int32
	var aD, J, K, gC, aE, gD, pP, gE, aF, L, gF, pQ, pR, gG, pS, pT int32
	var pU, pV, pW, gH, pX, pY, bC, gI, pZ, p0, p1, p2, p3, p4, p5, gJ int32
	var p6, p7, bD, p8, gK, da, p9, qa, N, qb, gL, qc, gM, qd, qe, qf int32
	var qg, qh, qi, gN, qj, qk, ql, gO, qm, gP, bE, qn, qo, qp, gQ, qq int32
	var bF, gR, gS, gT, gU, db, dc, dd, de, df, qr, dg, gV, gW, dh, bG int32
	var qs, gX, qt, qu, qv, qw, qx, gY, qy, qz, bH, gZ, qA, qB, qC, qD int32
	var qE, qF, qG, g0, qH, qI, bI, qJ, g1, di, qK, qL, O, qM, g2, qN int32
	var g3, qO, qP, qQ, qR, qS, qT, g4, qU, qV, qW, g5, qX, dj, qY, aG int32
	var P, Q, g6, aH, R, qZ, g7, aI, g8, q0, g9, q1, ha, q2, q3, q4 int32
	var q5, q6, hb, q7, q8, bJ, hc, q9, ra, rb, rc, rd, re, rf, hd, rg int32
	var rh, bK, ri, he, dk, rj, rk, S, rl, hf, rm, hg, rn, ro, rp, rq int32
	var rr, rs, hh, rt, ru, rv, hi, rw, hj, bL, rx, ry, rz, hk, rA, bM int32
	var hl, hm, hn, dl, dm, dn, do, dp, dq, rB, rC, rD, dr, ho, hp, ds int32
	var bN, rE, hq, rF, rG, rH, rI, rJ, hr, rK, rL, bO, hs, rM, rN, rO int32
	var rP, rQ, rR, rS, ht, rT, rU, bP, rV, hu, dt, rW, rX, T, rY, hv int32
	var rZ, hw, r0, r1, r2, r3, r4, r5, hx, r6, r7, r8, hy, r9, du, sa int32
	var dv, U, V, hz, aJ, aK, sb, sc, sd, hA, aL, W, hB, se, sf, hC int32
	var sg, sh, si, sj, sk, hD, sl, sm, bQ, hE, sn, so, sp, sq, sr, ss int32
	var st, hF, su, sv, bR, sw, hG, dw, sx, sy, X, sz, hH, sA, hI, sB int32
	var sC, sD, sE, sF, sG, hJ, sH, sI, sJ, hK, sK, hL, bS, sL, sM, sN int32
	var hM, sO, bT, hN, hO, hP, hQ, dx, dy, dz, dA, dB, sP, dC, hR, hS int32
	var dD, bU, sQ, hT, sR, sS, sT, sU, sV, hU, sW, sX, bV, hV, sY, sZ int32
	var s0, s1, s2, s3, s4, hW, s5, s6, bW, s7, hX, dE, s8, s9, Y, ta int32
	var hY, tb, hZ, tc, td, te, tf, tg, th, h0, ti, tj, tk, h1, tl, dF int32
	var tm, h2, Z, aa, h3, aM, aN, tn, h4, aO, ab, h5, to, tp, h6, tq int32
	var tr, ts, tt, tu, h7, tv, tw, bX, h8, tx, ty, tz, tA, tB, tC, tD int32
	var h9, tE, tF, bY, tG, ia, dG, tH, tI, ac, tJ, ib, tK, ic, tL, tM int32
	var tN, tO, tP, tQ, id, tR, tS, tT, ie, tU, ig, bZ, tV, tW, tX, ih int32
	var tY, b0, ii, ij, ik, il, dH, dI, dJ, dK, dL, tZ, dM, im, in, dN int32
	var b1, t0, io, t1, t2, t3, t4, t5, ip, t6, t7, b2, iq, t8, t9, ua int32
	var ub, uc, ud, ue, ir, uf, ug, b3, uh, is, dO, ui, uj, ad, uk, it int32
	var ul, iu, um, un, uo, up, uq, ur, iv, us, ut, uu, iw, uv, dP, uw int32
	var ix, ae, af, iy, aP, aQ, ux, iz, aR, ag, iA, uy, uz, iB, uA, uB int32
	var uC, uD, uE, iC, uF, uG, b4, iD, uH, uI, uJ, uK, uL, uM, uN, iE int32
	var uO, uP, b5, uQ, iF, dQ, uR, uS, ah, uT, iG, uU, iH, uV, uW, uX int32
	var uY, uZ, u0, iI, u1, u2, u3, iJ, u4, iK, b6, u5, u6, u7, iL, u8 int32
	var b7, iM, iN, iO, iP, dR, dS, dT, dU, dV, u9, dW, iQ, iR, dX, b8 int32
	var va, iS, vb, vc, vd, ve, vf, iT, vg, vh, b9, iU, vi, vj, vk, vl int32
	var vm, vn, vo, iV, vp, vq, ca, vr, iW, dY, vs, vt, ai, vu, iX, vv int32
	var iY, vw, vx, vy, vz, vA, vB, iZ, vC, vD, vE, i0, vF, dZ, vG, i1 int32
	var aj, ak, i2, aS, aT, vH, i3, aU, al, i4, vI, vJ, i5, vK, vL, vM int32
	var vN, vO, i6, vP, vQ, cb, i7, vR, vS, vT, vU, vV, vW, vX, i8, vY int32
	var vZ, cc, v0, i9, d0, v1, v2, am, v3, ja, v4, jb, v5, v6, v7, v8 int32
	var v9, wa, jc, wb, wc, wd, jd, we, je, cd, wf, wg, wh, jf, wi, ce int32
	var jg, jh, ji, jj, d1, d2, d3, d4, d5, wj, d6, jk, jl, d7, cf, wk int32
	var jm, wl, wm, wn, wo, wp, jn, wq, wr, cg, jo, ws, wt, wu, wv, ww int32
	var wx, wy, jp, wz, wA, ch, wB, jq, d8, wC, wD, an, wE, jr, wF, js int32
	var wG, wH, wI, wJ, wK, wL, jt, wM, wN, wO, ju, wP, d9, wQ, jv, ao int32
	var ap, aq, aV, aW, wR, jw, aX, jx, wS, jy, wT, jz, wU, wV, wW, wX int32
	var wY, jA, wZ, w0, ci, jB, w1, w2, w3, w4, w5, w6, w7, jC, w8, w9 int32
	var cj, xa, jD, ea, xb, xc, ar, xd, jE, xe, jF, xf, xg, xh, xi, xj int32
	var xk, jG, xl, xm, xn, jH, xo, jI, ck, xp, xq, xr, jJ, xs, cl, jK int32
	var jL, jM, jN, eb, ec, ed, ee, ef, xt, eg, jO, jP, eh, cm, xu, jQ int32
	var xv, xw, xx, xy, xz, jR, xA, xB, cn, jS, xC, xD, xE, xF, xG, xH int32
	var xI, jT, xJ, xK, co, xL, jU, ei, xM, xN, as, xO, jV, xP, jW, xQ int32
	var xR, xS, xT, xU, xV, jX, xW, xX, xY, jY, xZ, ej, x0, jZ, ek, aY int32
	var cp, aZ, cq, x1, j0, cr, a0, x2, j1, j2, x3, j3, x4, x5, x6, x7 int32
	var x8, j4, x9, ya, cs, j5, yb, yc, yd, ye, yf, yg, yh, j6, yi, yj int32
	var ct, yk, j7, el, yl, ym, at, yn, j8, yo, j9, yp, yq, yr, ys, yt int32
	var yu, ka, yv, yw, yx, kb, yy, kc, em, cu, yz, yA, yB, kd, ke, kf int32
	var en, kg, kh, ki, yC, kj, eo, au, ep, eq, er, es, yD, yE, yF, yG int32
	var et, kk, kl, eu, ev, yH, km, yI, yJ, yK, yL, yM, kn, yN, yO, cv int32
	var ko, yP, yQ, yR, yS, yT, yU, yV, kp, yW, yX, cw, yY, kq, ew, yZ int32
	var y0, av, y1, kr, y2, ks, y3, y4, y5, y6, y7, y8, kt, y9, za, zb int32
	var ku, zc, kv, zd, e, f, g, h, i, j, k, ze, zf, zg, zh, zi int32
	var zj, u, zk, zl, zm int32
	a1 = 0
	kw = m.G1
	if kw == 2 {
		goto A
	}
	cx = l0
	a2 = l1
	n = l2
	c = l3
	ex = a1
	ey = a1
	a3 = a1
B:
	kI = m.G1
	if kI == 2 {
		goto C
	}
	d = a1
D:
	kP = m.G1
	if kP == 0 {
		goto E
	}
	a4 = ex
	o = ey
F:
	kQ = m.G1
	if kQ == 0 {
		goto G
	}
	cz = cx
	a5 = a2
H:
	kR = m.G1
	eD = 0
	if base.B2i32(kR == eD)|base.B2i32(d == eD) != 0 {
		goto I
	}
	cB = cz
J:
	ln = m.G1
	if ln == 0 {
		goto K
	}
	q = cB
	l = a5
L:
	lo = m.G1
	if lo != 0 {
		goto M
	}
	a8 = base.B2i32(n == 2)
N:
	lp = m.G1
	if lp == 0 {
		goto O
	}
	aw = a8
	w = a3
P:
	eO = 1
	lq = m.G1
	if lq|w == 0 {
		bb = aw<<(uint(eO)%32) | eO
		goto Q
	}
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	eZ = aw
S:
	bb = eZ
Q:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	cD = bb
U:
	l4 = m.G1
	if l4 == 0 {
		goto V
	}
	cE = cD
	p = w
W:
	l8 = m.G1
	if l8 == 0 {
		goto X
	}
	be = cE
	cF = o
	cG = p
Y:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	fm = be
aa:
	bh = cF
	bi = cG
	bj = fm
ab:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 4) != 0 {
		goto ac
	}
	fn = bj
ad:
	mR = m.G1
	if mR == 0 {
		goto ae
	}
	fp = fn
	fq = bh
af:
	cI = fp
	cJ = fq
	cK = bi
ag:
	mS = m.G1
	if mS == 0 {
		goto ah
	}
	cM = q
	bl = l
	cN = n
ai:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	cP = cM
ak:
	nr = m.G1
	if nr == 0 {
		goto al
	}
	ax = cP
	r = bl
	A = cN
	fD = cI
	ay = cJ
	fE = cK
am:
	ns = m.G1
	if ns == 0 {
		goto an
	}
	az = fD
	B = fE
ao:
	fG = 1
	nw = m.G1
	if nw|B == 0 {
		bq = az<<(uint(fG)%32) | fG
		goto ap
	}
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(d == 6) != 0 {
		goto aq
	}
	fQ = az
ar:
	bq = fQ
ap:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	fR = bq
at:
	n6 = m.G1
	if n6 == 0 {
		goto au
	}
	fT = fR
	fU = ay
av:
	fV = ax
	cR = r
	cS = A
	cT = fT
	cU = fU
	cV = B
aw:
	n7 = m.G1
	if n7 == 0 {
		goto ax
	}
	cX = fV
	bs = cR
ay:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
	cZ = cX
aA:
	oE = m.G1
	if oE == 0 {
		goto aB
	}
	aA = cZ
	E = bs
	F = cS
	f7 = cT
	aB = cU
	f8 = cV
aC:
	oF = m.G1
	if oF == 0 {
		goto aD
	}
	aC = f7
	G = f8
aE:
	ga = 1
	oG = m.G1
	if oG|G == 0 {
		bx = aC<<(uint(ga)%32) | ga
		goto aF
	}
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	gk = aC
aH:
	bx = gk
aF:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	gl = bx
aJ:
	pg = m.G1
	if pg == 0 {
		goto aK
	}
	gn = gl
	gp = aB
aL:
	gq = aA
	c1 = E
	c2 = F
	c3 = gn
	c4 = gp
	c5 = G
aM:
	ph = m.G1
	if ph == 0 {
		goto aN
	}
	c7 = gq
	bz = c1
aO:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
	c9 = c7
aQ:
	pO = m.G1
	if pO == 0 {
		goto aR
	}
	aD = c9
	J = bz
	K = c2
	gC = c3
	aE = c4
	gD = c5
aS:
	pP = m.G1
	if pP == 0 {
		goto aT
	}
	aF = gC
	L = gD
aU:
	gF = 1
	pQ = m.G1
	if pQ|L == 0 {
		bE = aF<<(uint(gF)%32) | gF
		goto aV
	}
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	gP = aF
aX:
	bE = gP
aV:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 13) != 0 {
		goto aY
	}
	gQ = bE
aZ:
	qq = m.G1
	if qq == 0 {
		goto a0
	}
	gS = gQ
	gT = aE
a1:
	gU = aD
	db = J
	dc = K
	dd = gS
	de = gT
	df = L
a2:
	qr = m.G1
	if qr == 0 {
		goto a3
	}
	dh = gU
	bG = db
a4:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(d == 14) != 0 {
		goto a5
	}
	dj = dh
a6:
	qY = m.G1
	if qY == 0 {
		goto a7
	}
	aG = dj
	P = bG
	Q = dc
	g6 = dd
	aH = de
	R = df
a8:
	qZ = m.G1
	if qZ != 0 {
		goto a9
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(P+84)))
	aI = g7
	g8 = base.B2i32(1073741823 < uint32(g7))
ba:
	q0 = m.G1
	if g8|q0 == 0 {
		goto bb
	}
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(d == 15) != 0 {
		goto bc
	}
	hj = aI
bd:
	bL = hj
be:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(d == 16) != 0 {
		goto bf
	}
	hk = bL
bg:
	rA = m.G1
	if rA == 0 {
		goto bh
	}
	hm = hk
	hn = aH
bi:
	dl = aG
	dm = P
	dn = Q
	do = hm
	dp = hn
	dq = R
bj:
	rB = m.G1
	if rB == 0 {
		goto bk
	}
	ds = dl
	bN = dm
bl:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
	du = ds
bn:
	sa = m.G1
	if sa == 0 {
		goto bo
	}
	dv = du
	U = bN
	V = dn
	hz = do
	aJ = dp
	aK = dq
bp:
	sb = m.G1
	if sb == 0 {
		goto bq
	}
	aL = dv
	W = hz
br:
	hB = 1
	se = m.G1
	if se|W == 0 {
		bS = aL<<(uint(hB)%32) | hB
		goto bs
	}
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(d == 18) != 0 {
		goto bt
	}
	hL = aL
bu:
	bS = hL
bs:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(d == 19) != 0 {
		goto bv
	}
	hM = bS
bw:
	sO = m.G1
	if sO == 0 {
		goto bx
	}
	hO = hM
	hP = aJ
by:
	hQ = hO
	dx = U
	dy = V
	dz = W
	dA = hP
	dB = aK
bz:
	sP = m.G1
	if sP == 0 {
		goto bA
	}
	dD = hQ
	bU = dx
bB:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(d == 20) != 0 {
		goto bC
	}
	dF = dD
bD:
	tm = m.G1
	if tm == 0 {
		goto bE
	}
	h2 = dF
	Z = bU
	aa = dy
	h3 = dz
	aM = dA
	aN = dB
bF:
	tn = m.G1
	if tn == 0 {
		goto bG
	}
	aO = h2
	ab = h3
bH:
	h5 = 1
	to = m.G1
	if to|ab == 0 {
		bZ = aO<<(uint(h5)%32) | h5
		goto bI
	}
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(d == 21) != 0 {
		goto bJ
	}
	ig = aO
bK:
	bZ = ig
bI:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(d == 22) != 0 {
		goto bL
	}
	ih = bZ
bM:
	tY = m.G1
	if tY == 0 {
		goto bN
	}
	ij = ih
	ik = aM
bO:
	il = ij
	dH = Z
	dI = aa
	dJ = ab
	dK = ik
	dL = aN
bP:
	tZ = m.G1
	if tZ == 0 {
		goto bQ
	}
	dN = il
	b1 = dH
bR:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(d == 23) != 0 {
		goto bS
	}
	dP = dN
bT:
	uw = m.G1
	if uw == 0 {
		goto bU
	}
	ix = dP
	ae = b1
	af = dI
	iy = dJ
	aP = dK
	aQ = dL
bV:
	ux = m.G1
	if ux == 0 {
		goto bW
	}
	aR = ix
	ag = iy
bX:
	iA = 1
	uy = m.G1
	if uy|ag == 0 {
		b6 = aR<<(uint(iA)%32) | iA
		goto bY
	}
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(d == 24) != 0 {
		goto bZ
	}
	iK = aR
b0:
	b6 = iK
bY:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(d == 25) != 0 {
		goto b1
	}
	iL = b6
b2:
	u8 = m.G1
	if u8 == 0 {
		goto b3
	}
	iN = iL
	iO = aP
b4:
	iP = iN
	dR = ae
	dS = af
	dT = ag
	dU = iO
	dV = aQ
b5:
	u9 = m.G1
	if u9 == 0 {
		goto b6
	}
	dX = iP
	b8 = dR
b7:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(d == 26) != 0 {
		goto b8
	}
	dZ = dX
b9:
	vG = m.G1
	if vG == 0 {
		goto ca
	}
	i1 = dZ
	aj = b8
	ak = dS
	i2 = dT
	aS = dU
	aT = dV
cb:
	vH = m.G1
	if vH == 0 {
		goto cc
	}
	aU = i1
	al = i2
cd:
	i4 = 1
	vI = m.G1
	if vI|al == 0 {
		cd = aU<<(uint(i4)%32) | i4
		goto ce
	}
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(d == 27) != 0 {
		goto cf
	}
	je = aU
cg:
	cd = je
ce:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(d == 28) != 0 {
		goto ch
	}
	jf = cd
ci:
	wi = m.G1
	if wi == 0 {
		goto cj
	}
	jh = jf
	ji = aS
ck:
	jj = jh
	d1 = aj
	d2 = ak
	d3 = al
	d4 = ji
	d5 = aT
cl:
	wj = m.G1
	if wj == 0 {
		goto cm
	}
	d7 = jj
	cf = d1
cn:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(d == 29) != 0 {
		goto co
	}
	d9 = d7
cp:
	wQ = m.G1
	if wQ == 0 {
		goto cq
	}
	jv = d9
	ao = cf
	ap = d2
	aq = d3
	aV = d4
	aW = d5
cr:
	wR = m.G1
	if wR != 0 {
		goto cs
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	aX = jw
	jx = base.B2i32(1073741823 < uint32(jw))
ct:
	wS = m.G1
	if jx|wS == 0 {
		goto cu
	}
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(d == 30) != 0 {
		goto cv
	}
	jI = aX
cw:
	ck = jI
cx:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(d == 31) != 0 {
		goto cy
	}
	jJ = ck
cz:
	xs = m.G1
	if xs == 0 {
		goto cA
	}
	jL = jJ
	jM = aV
cB:
	jN = jL
	eb = ao
	ec = ap
	ed = aq
	ee = jM
	ef = aW
cC:
	xt = m.G1
	if xt == 0 {
		goto cD
	}
	eh = jN
	cm = eb
cE:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(d == 32) != 0 {
		goto cF
	}
	ej = eh
cG:
	x0 = m.G1
	if x0 == 0 {
		goto cH
	}
	jZ = ej
	ek = cm
	aY = ec
	cp = ed
	aZ = ee
	cq = ef
cI:
	x1 = m.G1
	if x1 == 0 {
		goto cJ
	}
	cr = jZ
	a0 = ek
cK:
	x2 = m.G1
	if x2|cr == 0 {
		goto cL
	}
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(d == 33) != 0 {
		goto cM
	}
	kc = a0
cN:
	em = cr
	cu = kc
cO:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(d == 34) != 0 {
		goto cP
	}
	kd = em
cQ:
	ke = kd
	kf = cu
	en = aY
	kg = cp
	kh = aZ
	ki = cq
cR:
	yC = m.G1
	if yC == 0 {
		goto cS
	}
	eo = ke
	au = kf
	ep = en
	eq = kg
	er = kh
	es = ki
b:
	yD = m.G1
	if yD == 0 {
		goto cT
	}
	eu = eo
	ev = au
cU:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(d == 35) != 0 {
		goto cV
	}
	kv = eu
cW:
	zd = m.G1
	if zd == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 28
	kA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(s)))
	kC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kG = *(*int32)(unsafe.Add(a, uint32(s)+24))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cx = kB
	a2 = kH
	n = kC
	c = kD
	ex = kE
	ey = kF
	a3 = kG
	goto B
a:
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = k
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 4
	zj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm + 28
	m.StepsLeft = b
	return 0
C:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	d = kO
	goto D
E:
	ez = *(*int32)(unsafe.Add(a, _consts[23]))
	a4 = base.B2i32(ez != c)
	o = ez
	goto F
G:
	if a4 != 0 {
		q = cx
		l = a2
		goto L
	}
	cy = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
	eA = 0
	eB = base.B2i32(cy < eA)
	if eB != eA {
		cz = eB
		a5 = cy
		goto H
	}
	eC = 1
	m.StepsLeft = b
	return cy<<(uint(eC)%32) | eC
I:
	eE = 0
	kS = m.G1
	if kS == 2 {
		goto cY
	}
	a6 = a5
	eG = eE
cZ:
	kZ = m.G1
	if kZ == 2 {
		goto c0
	}
	eH = eE
c1:
	k6 = m.G1
	if k6 == 0 {
		goto c2
	}
	a7 = eG
c3:
	k8 = m.G1
	eI = 0
	if base.B2i32(k8 == eI)|base.B2i32(eH == eI) != 0 {
		goto c4
	}
	v = a7
c5:
	lb = m.G1
	if lb == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	lm = m.G1
	if lm == 1 {
		e = cz
		f = a5
		g = n
		h = a4
		i = o
		j = a3
		k = 0
		goto a
	}
	cB = eM
	goto J
cY:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(eF)))
	kY = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	a6 = kX
	eG = kY
	goto cZ
c7:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = a6
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = a7
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	eM = 0
	goto c
c0:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	eH = k5
	goto c1
c2:
	k7 = *(*int32)(unsafe.Add(a, _consts[3]))
	a7 = k7
	goto c3
c4:
	cA = 1
	m.StepsLeft = b - 1
	k9 = Fn4236(m, a7, cA, cA)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == cA {
		goto c7
	}
	v = k9
	goto c5
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if eJ&16384 != 0 {
		goto c8
	}
	lc = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = a6
	eK = 1
c9:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = eK
	eM = v
	goto c
c8:
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ&-16744449 | 32768
	eK = a6
	goto c9
K:
	m.StepsLeft = b
	return cB
M:
	a8 = a4
	goto N
O:
	if a8 != 0 {
		cE = a8
		p = a3
		goto W
	}
	eN = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	aw = eN
	w = base.B2i32(eN < 0)
	goto P
R:
	eP = 0
	ls = m.G1
	if ls == 2 {
		goto da
	}
	a9 = aw
	eR = eP
db:
	lz = m.G1
	if lz == 2 {
		goto dc
	}
	eS = eP
dd:
	lG = m.G1
	if lG == 0 {
		goto de
	}
	ba = eR
df:
	lI = m.G1
	eT = 0
	if base.B2i32(lI == eT)|base.B2i32(eS == eT) != 0 {
		goto dg
	}
	x = ba
dh:
	lL = m.G1
	if lL == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = 1
	lW = m.G1
	if lW == eY {
		e = q
		f = l
		g = n
		h = aw
		i = o
		j = w
		k = eY
		goto a
	}
	eZ = eX
	goto S
da:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 8
	lw = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ly = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	a9 = lx
	eR = ly
	goto db
dj:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a9
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = ba
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 8
	eX = 0
	goto d
dc:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eS = lF
	goto dd
de:
	lH = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = lH
	goto df
dg:
	cC = 1
	m.StepsLeft = b - 1
	lJ = Fn4236(m, ba, cC, cC)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == cC {
		goto dj
	}
	x = lJ
	goto dh
di:
	eU = *(*int32)(unsafe.Add(a, uint32(x)))
	if eU&16384 != 0 {
		goto dk
	}
	lM = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = a9
	eV = 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = eV
	eX = x
	goto d
dk:
	*(*int32)(unsafe.Add(a, uint32(x))) = eU&-16744449 | 32768
	eV = a9
	goto dl
T:
	m.StepsLeft = b - 1
	lY = Fn6067(m, n, o, bb)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		e = q
		f = l
		g = n
		h = bb
		i = o
		j = w
		k = 2
		goto a
	}
	cD = lY
	goto U
V:
	bc = *(*int32)(unsafe.Add(a, _consts[24]))
	if bc == c {
		eo = q
		au = l
		ep = n
		eq = cD
		er = bc
		es = w
		goto b
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bd = l5 - (l6 + l7)
	e0 = base.B2i32(1073741823 < uint32(bd))
	if 1073741823 < uint32(bd) {
		be = bd
		cF = bc
		cG = e0
		goto Y
	}
	e1 = 1
	bh = bc
	bi = e0
	bj = bd<<(uint(e1)%32) | e1
	goto ab
X:
	l9 = *(*int32)(unsafe.Add(a, _consts[24]))
	if l9 == c {
		eo = q
		au = l
		ep = n
		eq = cE
		er = o
		es = p
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[25]))
	ma = base.B2i32(e2 == c)
	if e2 == c {
		cI = ma
		cJ = o
		cK = p
		goto ag
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[26]))
	mb = base.B2i32(e3 == c)
	if e3 == c {
		fV = q
		cR = l
		cS = n
		cT = mb
		cU = o
		cV = p
		goto aw
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[27]))
	mc = base.B2i32(e4 == c)
	if e4 == c {
		gq = q
		c1 = l
		c2 = n
		c3 = mc
		c4 = o
		c5 = p
		goto aM
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[28]))
	md = base.B2i32(e5 == c)
	if e5 == c {
		gU = q
		db = l
		dc = n
		dd = md
		de = o
		df = p
		goto a2
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[29]))
	t = base.B2i32(e6 == c)
	if e6 == c {
		dl = q
		dm = l
		dn = n
		do = t
		dp = o
		dq = p
		goto bj
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[30]))
	me = base.B2i32(c == e7)
	if c == e7 {
		hQ = me
		dx = l
		dy = n
		dz = t
		dA = o
		dB = p
		goto bz
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[31]))
	mf = base.B2i32(c == e8)
	if c == e8 {
		il = mf
		dH = l
		dI = n
		dJ = t
		dK = o
		dL = p
		goto bP
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[32]))
	mg = base.B2i32(c == e9)
	if c == e9 {
		iP = mg
		dR = l
		dS = n
		dT = t
		dU = o
		dV = p
		goto b5
	}
	fa = *(*int32)(unsafe.Add(a, _consts[33]))
	mh = base.B2i32(c == fa)
	if c == fa {
		jj = mh
		d1 = l
		d2 = n
		d3 = t
		d4 = o
		d5 = p
		goto cl
	}
	fb = *(*int32)(unsafe.Add(a, _consts[34]))
	fc = base.B2i32(c == fb)
	if c == fb {
		jN = fc
		eb = l
		ec = n
		ed = t
		ee = o
		ef = p
		goto cC
	}
	ke = fc
	kf = l
	en = n
	kg = t
	kh = o
	ki = p
	goto cR
Z:
	fd = 0
	mj = m.G1
	if mj == 2 {
		goto dm
	}
	bf = be
	ff = fd
dn:
	mq = m.G1
	if mq == 2 {
		goto do
	}
	fg = fd
dp:
	mx = m.G1
	if mx == 0 {
		goto dq
	}
	bg = ff
dr:
	mz = m.G1
	fh = 0
	if base.B2i32(mz == fh)|base.B2i32(fg == fh) != 0 {
		goto ds
	}
	y = bg
dt:
	mC = m.G1
	if mC == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	mN = m.G1
	if mN == 1 {
		e = q
		f = l
		g = n
		h = be
		i = cF
		j = cG
		k = 3
		goto a
	}
	fm = fl
	goto aa
dm:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 8
	mn = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(fe)))
	mp = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	bf = mo
	ff = mp
	goto dn
dv:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = 0
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bf
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bg
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 8
	fl = 0
	goto e
do:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	fg = mw
	goto dp
dq:
	my = *(*int32)(unsafe.Add(a, _consts[3]))
	bg = my
	goto dr
ds:
	cH = 1
	m.StepsLeft = b - 1
	mA = Fn4236(m, bg, cH, cH)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == cH {
		goto dv
	}
	y = mA
	goto dt
du:
	fi = *(*int32)(unsafe.Add(a, uint32(y)))
	if fi&16384 != 0 {
		goto dw
	}
	mD = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = bf
	fj = 1
dx:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = fj
	fl = y
	goto e
dw:
	*(*int32)(unsafe.Add(a, uint32(y))) = fi&-16744449 | 32768
	fj = bf
	goto dx
ac:
	m.StepsLeft = b - 1
	mP = Fn6067(m, n, bh, bj)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = q
		f = l
		g = n
		h = bj
		i = bh
		j = bi
		k = 4
		goto a
	}
	fn = mP
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, _consts[25]))
	fo = base.B2i32(bk != c)
	if bk != c {
		ax = q
		r = l
		A = n
		fD = fo
		ay = bk
		fE = bi
		goto am
	}
	fp = fo
	fq = bk
	goto af
ah:
	mT = *(*int32)(unsafe.Add(a, uint32(l+84)))
	mU = *(*int32)(unsafe.Add(a, uint32(l+20)))
	fr = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cL = mT + (mU - fr)
	fs = base.B2i32(1073741823 < uint32(cL))
	if fs != 0 {
		cM = fs
		bl = cL
		cN = fr
		goto ai
	}
	ft = 1
	m.StepsLeft = b
	return cL<<(uint(ft)%32) | ft
aj:
	fu = 0
	mW = m.G1
	if mW == 2 {
		goto dy
	}
	bm = bl
	fw = fu
dz:
	m3 = m.G1
	if m3 == 2 {
		goto dA
	}
	fx = fu
dB:
	na = m.G1
	if na == 0 {
		goto dC
	}
	bn = fw
dD:
	nc = m.G1
	fy = 0
	if base.B2i32(nc == fy)|base.B2i32(fx == fy) != 0 {
		goto dE
	}
	z = bn
dF:
	nf = m.G1
	if nf == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	nq = m.G1
	if nq == 1 {
		e = cM
		f = bl
		g = cN
		h = cI
		i = cJ
		j = cK
		k = 5
		goto a
	}
	cP = fC
	goto ak
dy:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 8
	m0 = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(fv)))
	m2 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bm = m1
	fw = m2
	goto dz
dH:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = 0
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bm
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = bn
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 8
	fC = 0
	goto f
dA:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	fx = m9
	goto dB
dC:
	nb = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = nb
	goto dD
dE:
	cO = 1
	m.StepsLeft = b - 1
	nd = Fn4236(m, bn, cO, cO)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == cO {
		goto dH
	}
	z = nd
	goto dF
dG:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if fz&16384 != 0 {
		goto dI
	}
	ng = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = bm
	fA = 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = fA
	fC = z
	goto f
dI:
	*(*int32)(unsafe.Add(a, uint32(z))) = fz&-16744449 | 32768
	fA = bm
	goto dJ
al:
	m.StepsLeft = b
	return cP
an:
	nt = *(*int32)(unsafe.Add(a, uint32(r+84)))
	nu = *(*int32)(unsafe.Add(a, uint32(r+20)))
	nv = *(*int32)(unsafe.Add(a, uint32(r+16)))
	fF = nt + (nu - nv)
	az = fF
	B = base.B2i32(1073741823 < uint32(fF))
	goto ao
aq:
	fH = 0
	ny = m.G1
	if ny == 2 {
		goto dK
	}
	bo = az
	fJ = fH
dL:
	nF = m.G1
	if nF == 2 {
		goto dM
	}
	fK = fH
dN:
	nM = m.G1
	if nM == 0 {
		goto dO
	}
	bp = fJ
dP:
	nO = m.G1
	fL = 0
	if base.B2i32(nO == fL)|base.B2i32(fK == fL) != 0 {
		goto dQ
	}
	C = bp
dR:
	nR = m.G1
	if nR == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n2 = m.G1
	if n2 == 1 {
		e = ax
		f = r
		g = A
		h = az
		i = ay
		j = B
		k = 6
		goto a
	}
	fQ = fP
	goto ar
dK:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 8
	nC = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = *(*int32)(unsafe.Add(a, uint32(fI)))
	nE = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	bo = nD
	fJ = nE
	goto dL
dT:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = 0
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bo
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = bp
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	fP = 0
	goto g
dM:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	fK = nL
	goto dN
dO:
	nN = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = nN
	goto dP
dQ:
	cQ = 1
	m.StepsLeft = b - 1
	nP = Fn4236(m, bp, cQ, cQ)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == cQ {
		goto dT
	}
	C = nP
	goto dR
dS:
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	if fM&16384 != 0 {
		goto dU
	}
	nS = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = bo
	fN = 1
dV:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = fN
	fP = C
	goto g
dU:
	*(*int32)(unsafe.Add(a, uint32(C))) = fM&-16744449 | 32768
	fN = bo
	goto dV
as:
	m.StepsLeft = b - 1
	n4 = Fn6067(m, A, ay, bq)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		e = ax
		f = r
		g = A
		h = bq
		i = ay
		j = B
		k = 7
		goto a
	}
	fR = n4
	goto at
au:
	br = *(*int32)(unsafe.Add(a, _consts[26]))
	fS = base.B2i32(br != c)
	if br != c {
		aA = ax
		E = r
		F = A
		f7 = fS
		aB = br
		f8 = B
		goto aC
	}
	fT = fS
	fU = br
	goto av
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(cR+24)))
	fW = base.B2i32(1073741823 < uint32(cW))
	if fW != 0 {
		cX = fW
		bs = cW
		goto ay
	}
	fX = 1
	m.StepsLeft = b
	return cW<<(uint(fX)%32) | fX
az:
	fY = 0
	n9 = m.G1
	if n9 == 2 {
		goto dW
	}
	bt = bs
	f0 = fY
dX:
	og = m.G1
	if og == 2 {
		goto dY
	}
	f1 = fY
dZ:
	on = m.G1
	if on == 0 {
		goto d0
	}
	bu = f0
d1:
	op = m.G1
	f2 = 0
	if base.B2i32(op == f2)|base.B2i32(f1 == f2) != 0 {
		goto d2
	}
	D = bu
d3:
	os = m.G1
	if os == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	oD = m.G1
	if oD == 1 {
		e = cX
		f = bs
		g = cS
		h = cT
		i = cU
		j = cV
		k = 8
		goto a
	}
	cZ = f6
	goto aA
dW:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 8
	od = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(fZ)))
	of = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	bt = oe
	f0 = of
	goto dX
d5:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = 0
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bt
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = bu
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 8
	f6 = 0
	goto h
dY:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	f1 = om
	goto dZ
d0:
	oo = *(*int32)(unsafe.Add(a, _consts[3]))
	bu = oo
	goto d1
d2:
	cY = 1
	m.StepsLeft = b - 1
	oq = Fn4236(m, bu, cY, cY)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == cY {
		goto d5
	}
	D = oq
	goto d3
d4:
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if f3&16384 != 0 {
		goto d6
	}
	ot = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = bt
	f4 = 1
d7:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = f4
	f6 = D
	goto h
d6:
	*(*int32)(unsafe.Add(a, uint32(D))) = f3&-16744449 | 32768
	f4 = bt
	goto d7
aB:
	m.StepsLeft = b
	return cZ
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	aC = f9
	G = base.B2i32(1073741823 < uint32(f9))
	goto aE
aG:
	gb = 0
	oI = m.G1
	if oI == 2 {
		goto d8
	}
	bv = aC
	gd = gb
d9:
	oP = m.G1
	if oP == 2 {
		goto ea
	}
	ge = gb
eb:
	oW = m.G1
	if oW == 0 {
		goto ec
	}
	bw = gd
ed:
	oY = m.G1
	gf = 0
	if base.B2i32(oY == gf)|base.B2i32(ge == gf) != 0 {
		goto ee
	}
	H = bw
ef:
	o1 = m.G1
	if o1 == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	pc = m.G1
	if pc == 1 {
		e = aA
		f = E
		g = F
		h = aC
		i = aB
		j = G
		k = 9
		goto a
	}
	gk = gj
	goto aH
d8:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 8
	oM = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(gc)))
	oO = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	bv = oN
	gd = oO
	goto d9
eh:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bv
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = bw
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	gj = 0
	goto i
ea:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	ge = oV
	goto eb
ec:
	oX = *(*int32)(unsafe.Add(a, _consts[3]))
	bw = oX
	goto ed
ee:
	c0 = 1
	m.StepsLeft = b - 1
	oZ = Fn4236(m, bw, c0, c0)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == c0 {
		goto eh
	}
	H = oZ
	goto ef
eg:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	if gg&16384 != 0 {
		goto ei
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = bv
	gh = 1
ej:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = gh
	gj = H
	goto i
ei:
	*(*int32)(unsafe.Add(a, uint32(H))) = gg&-16744449 | 32768
	gh = bv
	goto ej
aI:
	m.StepsLeft = b - 1
	pe = Fn6067(m, F, aB, bx)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		e = aA
		f = E
		g = F
		h = bx
		i = aB
		j = G
		k = 10
		goto a
	}
	gl = pe
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	gm = base.B2i32(by != c)
	if by != c {
		aD = aA
		J = E
		K = F
		gC = gm
		aE = by
		gD = G
		goto aS
	}
	gn = gm
	gp = by
	goto aL
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(c1+80)))
	gr = base.B2i32(1073741823 < uint32(c6))
	if gr != 0 {
		c7 = gr
		bz = c6
		goto aO
	}
	gs = 1
	m.StepsLeft = b
	return c6<<(uint(gs)%32) | gs
aP:
	gt = 0
	pj = m.G1
	if pj == 2 {
		goto ek
	}
	bA = bz
	gv = gt
el:
	pq = m.G1
	if pq == 2 {
		goto em
	}
	gw = gt
en:
	px = m.G1
	if px == 0 {
		goto eo
	}
	bB = gv
ep:
	pz = m.G1
	gx = 0
	if base.B2i32(pz == gx)|base.B2i32(gw == gx) != 0 {
		goto eq
	}
	I = bB
er:
	pC = m.G1
	if pC == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pN = m.G1
	if pN == 1 {
		e = c7
		f = bz
		g = c2
		h = c3
		i = c4
		j = c5
		k = 11
		goto a
	}
	c9 = gB
	goto aQ
ek:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 8
	pn = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(gu)))
	pp = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	bA = po
	gv = pp
	goto el
et:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = 0
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bA
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = bB
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 8
	gB = 0
	goto j
em:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	gw = pw
	goto en
eo:
	py = *(*int32)(unsafe.Add(a, _consts[3]))
	bB = py
	goto ep
eq:
	c8 = 1
	m.StepsLeft = b - 1
	pA = Fn4236(m, bB, c8, c8)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == c8 {
		goto et
	}
	I = pA
	goto er
es:
	gy = *(*int32)(unsafe.Add(a, uint32(I)))
	if gy&16384 != 0 {
		goto eu
	}
	pD = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = bA
	gz = 1
ev:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = gz
	gB = I
	goto j
eu:
	*(*int32)(unsafe.Add(a, uint32(I))) = gy&-16744449 | 32768
	gz = bA
	goto ev
aR:
	m.StepsLeft = b
	return c9
aT:
	gE = *(*int32)(unsafe.Add(a, uint32(J+80)))
	aF = gE
	L = base.B2i32(1073741823 < uint32(gE))
	goto aU
aW:
	gG = 0
	pS = m.G1
	if pS == 2 {
		goto ew
	}
	bC = aF
	gI = gG
ex:
	pZ = m.G1
	if pZ == 2 {
		goto ey
	}
	gJ = gG
ez:
	p6 = m.G1
	if p6 == 0 {
		goto eA
	}
	bD = gI
eB:
	p8 = m.G1
	gK = 0
	if base.B2i32(p8 == gK)|base.B2i32(gJ == gK) != 0 {
		goto eC
	}
	N = bD
eD:
	qb = m.G1
	if qb == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	qm = m.G1
	if qm == 1 {
		e = aD
		f = J
		g = K
		h = aF
		i = aE
		j = L
		k = 12
		goto a
	}
	gP = gO
	goto aX
ew:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 8
	pW = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = *(*int32)(unsafe.Add(a, uint32(gH)))
	pY = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	bC = pX
	gI = pY
	goto ex
eF:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = 0
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = bC
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = bD
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 8
	gO = 0
	goto k
ey:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 4
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	gJ = p5
	goto ez
eA:
	p7 = *(*int32)(unsafe.Add(a, _consts[3]))
	bD = p7
	goto eB
eC:
	da = 1
	m.StepsLeft = b - 1
	p9 = Fn4236(m, bD, da, da)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == da {
		goto eF
	}
	N = p9
	goto eD
eE:
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if gL&16384 != 0 {
		goto eG
	}
	qc = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = bC
	gM = 1
eH:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = gM
	gO = N
	goto k
eG:
	*(*int32)(unsafe.Add(a, uint32(N))) = gL&-16744449 | 32768
	gM = bC
	goto eH
aY:
	m.StepsLeft = b - 1
	qo = Fn6067(m, K, aE, bE)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		e = aD
		f = J
		g = K
		h = bE
		i = aE
		j = L
		k = 13
		goto a
	}
	gQ = qo
	goto aZ
a0:
	bF = *(*int32)(unsafe.Add(a, _consts[28]))
	gR = base.B2i32(bF != c)
	if bF != c {
		aG = aD
		P = J
		Q = K
		g6 = gR
		aH = bF
		R = L
		goto a8
	}
	gS = gR
	gT = bF
	goto a1
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(db+84)))
	gV = base.B2i32(1073741823 < uint32(dg))
	if gV != 0 {
		dh = gV
		bG = dg
		goto a4
	}
	gW = 1
	m.StepsLeft = b
	return dg<<(uint(gW)%32) | gW
a5:
	gX = 0
	qt = m.G1
	if qt == 2 {
		goto eI
	}
	bH = bG
	gZ = gX
eJ:
	qA = m.G1
	if qA == 2 {
		goto eK
	}
	g0 = gX
eL:
	qH = m.G1
	if qH == 0 {
		goto eM
	}
	bI = gZ
eN:
	qJ = m.G1
	g1 = 0
	if base.B2i32(qJ == g1)|base.B2i32(g0 == g1) != 0 {
		goto eO
	}
	O = bI
eP:
	qM = m.G1
	if qM == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qX = m.G1
	if qX == 1 {
		e = dh
		f = bG
		g = dc
		h = dd
		i = de
		j = df
		k = 14
		goto a
	}
	dj = g5
	goto a6
eI:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 8
	qx = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(gY)))
	qz = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	bH = qy
	gZ = qz
	goto eJ
eR:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = 0
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bH
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = bI
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 8
	g5 = 0
	goto l
eK:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 4
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	g0 = qG
	goto eL
eM:
	qI = *(*int32)(unsafe.Add(a, _consts[3]))
	bI = qI
	goto eN
eO:
	di = 1
	m.StepsLeft = b - 1
	qK = Fn4236(m, bI, di, di)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == di {
		goto eR
	}
	O = qK
	goto eP
eQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if g2&16384 != 0 {
		goto eS
	}
	qN = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = bH
	g3 = 1
eT:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = g3
	g5 = O
	goto l
eS:
	*(*int32)(unsafe.Add(a, uint32(O))) = g2&-16744449 | 32768
	g3 = bH
	goto eT
a7:
	m.StepsLeft = b
	return dj
a9:
	aI = g6
	g8 = R
	goto ba
bb:
	g9 = 1
	bL = aI<<(uint(g9)%32) | g9
	goto be
bc:
	ha = 0
	q2 = m.G1
	if q2 == 2 {
		goto eU
	}
	bJ = aI
	hc = ha
eV:
	q9 = m.G1
	if q9 == 2 {
		goto eW
	}
	hd = ha
eX:
	rg = m.G1
	if rg == 0 {
		goto eY
	}
	bK = hc
eZ:
	ri = m.G1
	he = 0
	if base.B2i32(ri == he)|base.B2i32(hd == he) != 0 {
		goto e0
	}
	S = bK
e1:
	rl = m.G1
	if rl == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	rw = m.G1
	if rw == 1 {
		e = aG
		f = P
		g = Q
		h = aI
		i = aH
		j = R
		k = 15
		goto a
	}
	hj = hi
	goto bd
eU:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 8
	q6 = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(hb)))
	q8 = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	bJ = q7
	hc = q8
	goto eV
e3:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 4
	rs = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bJ
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = bK
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 8
	hi = 0
	goto m
eW:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hd = rf
	goto eX
eY:
	rh = *(*int32)(unsafe.Add(a, _consts[3]))
	bK = rh
	goto eZ
e0:
	dk = 1
	m.StepsLeft = b - 1
	rj = Fn4236(m, bK, dk, dk)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == dk {
		goto e3
	}
	S = rj
	goto e1
e2:
	hf = *(*int32)(unsafe.Add(a, uint32(S)))
	if hf&16384 != 0 {
		goto e4
	}
	rm = *(*int32)(unsafe.Add(a, uint32(S+16)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = bJ
	hg = 1
e5:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = hg
	hi = S
	goto m
e4:
	*(*int32)(unsafe.Add(a, uint32(S))) = hf&-16744449 | 32768
	hg = bJ
	goto e5
bf:
	m.StepsLeft = b - 1
	ry = Fn6067(m, Q, aH, bL)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		e = aG
		f = P
		g = Q
		h = bL
		i = aH
		j = R
		k = 16
		goto a
	}
	hk = ry
	goto bg
bh:
	bM = *(*int32)(unsafe.Add(a, _consts[29]))
	hl = base.B2i32(bM != c)
	if bM != c {
		dv = aG
		U = P
		V = Q
		hz = hl
		aJ = bM
		aK = R
		goto bp
	}
	hm = hl
	hn = bM
	goto bi
bk:
	rC = *(*int32)(unsafe.Add(a, uint32(dl+548)))
	rD = int32(*(*int16)(unsafe.Add(a, uint32(dm))))
	dr = base.I32_div_u_s(rC, rD)
	ho = base.B2i32(1073741823 < uint32(dr))
	if ho != 0 {
		ds = ho
		bN = dr
		goto bl
	}
	hp = 1
	m.StepsLeft = b
	return dr<<(uint(hp)%32) | hp
bm:
	hq = 0
	rF = m.G1
	if rF == 2 {
		goto e6
	}
	bO = bN
	hs = hq
e7:
	rM = m.G1
	if rM == 2 {
		goto e8
	}
	ht = hq
e9:
	rT = m.G1
	if rT == 0 {
		goto fa
	}
	bP = hs
fb:
	rV = m.G1
	hu = 0
	if base.B2i32(rV == hu)|base.B2i32(ht == hu) != 0 {
		goto fc
	}
	T = bP
fd:
	rY = m.G1
	if rY == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r9 = m.G1
	if r9 == 1 {
		e = ds
		f = bN
		g = dn
		h = do
		i = dp
		j = dq
		k = 17
		goto a
	}
	du = hy
	goto bn
e6:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 8
	rJ = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(hr)))
	rL = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	bO = rK
	hs = rL
	goto e7
ff:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = 0
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 4
	r5 = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bO
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = bP
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 8
	hy = 0
	goto n
e8:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	ht = rS
	goto e9
fa:
	rU = *(*int32)(unsafe.Add(a, _consts[3]))
	bP = rU
	goto fb
fc:
	dt = 1
	m.StepsLeft = b - 1
	rW = Fn4236(m, bP, dt, dt)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == dt {
		goto ff
	}
	T = rW
	goto fd
fe:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if hv&16384 != 0 {
		goto fg
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = bO
	hw = 1
fh:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = hw
	hy = T
	goto n
fg:
	*(*int32)(unsafe.Add(a, uint32(T))) = hv&-16744449 | 32768
	hw = bO
	goto fh
bo:
	m.StepsLeft = b
	return du
bq:
	sc = *(*int32)(unsafe.Add(a, uint32(dv+548)))
	sd = int32(*(*int16)(unsafe.Add(a, uint32(U))))
	hA = base.I32_div_u_s(sc, sd)
	aL = hA
	W = base.B2i32(1073741823 < uint32(hA))
	goto br
bt:
	hC = 0
	sg = m.G1
	if sg == 2 {
		goto fi
	}
	bQ = aL
	hE = hC
fj:
	sn = m.G1
	if sn == 2 {
		goto fk
	}
	hF = hC
fl:
	su = m.G1
	if su == 0 {
		goto fm
	}
	bR = hE
fn:
	sw = m.G1
	hG = 0
	if base.B2i32(sw == hG)|base.B2i32(hF == hG) != 0 {
		goto fo
	}
	X = bR
fp:
	sz = m.G1
	if sz == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	sK = m.G1
	if sK == 1 {
		e = aL
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 18
		goto a
	}
	hL = hK
	goto bu
fi:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 8
	sk = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(sk)))
	sl = *(*int32)(unsafe.Add(a, uint32(hD)))
	sm = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	bQ = sl
	hE = sm
	goto fj
fr:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = 0
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = bR
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 8
	hK = 0
	goto o
fk:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 4
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	hF = st
	goto fl
fm:
	sv = *(*int32)(unsafe.Add(a, _consts[3]))
	bR = sv
	goto fn
fo:
	dw = 1
	m.StepsLeft = b - 1
	sx = Fn4236(m, bR, dw, dw)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == dw {
		goto fr
	}
	X = sx
	goto fp
fq:
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if hH&16384 != 0 {
		goto fs
	}
	sA = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = bQ
	hI = 1
ft:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = hI
	hK = X
	goto o
fs:
	*(*int32)(unsafe.Add(a, uint32(X))) = hH&-16744449 | 32768
	hI = bQ
	goto ft
bv:
	m.StepsLeft = b - 1
	sM = Fn6067(m, V, aJ, bS)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		e = bS
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 19
		goto a
	}
	hM = sM
	goto bw
bx:
	bT = *(*int32)(unsafe.Add(a, _consts[30]))
	hN = base.B2i32(bT != c)
	if bT != c {
		h2 = hN
		Z = U
		aa = V
		h3 = W
		aM = bT
		aN = aK
		goto bF
	}
	hO = hN
	hP = bT
	goto by
bA:
	dC = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	hR = base.B2i32(1073741823 < uint32(dC))
	if hR != 0 {
		dD = hR
		bU = dC
		goto bB
	}
	hS = 1
	m.StepsLeft = b
	return dC<<(uint(hS)%32) | hS
bC:
	hT = 0
	sR = m.G1
	if sR == 2 {
		goto fu
	}
	bV = bU
	hV = hT
fv:
	sY = m.G1
	if sY == 2 {
		goto fw
	}
	hW = hT
fx:
	s5 = m.G1
	if s5 == 0 {
		goto fy
	}
	bW = hV
fz:
	s7 = m.G1
	hX = 0
	if base.B2i32(s7 == hX)|base.B2i32(hW == hX) != 0 {
		goto fA
	}
	Y = bW
fB:
	ta = m.G1
	if ta == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	tl = m.G1
	if tl == 1 {
		e = dD
		f = bU
		g = dy
		h = dz
		i = dA
		j = dB
		k = 20
		goto a
	}
	dF = h1
	goto bD
fu:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 8
	sV = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = *(*int32)(unsafe.Add(a, uint32(hU)))
	sX = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	bV = sW
	hV = sX
	goto fv
fD:
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(td))) = 0
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg + 4
	th = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = bV
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = bW
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 8
	h1 = 0
	goto p
fw:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	hW = s4
	goto fx
fy:
	s6 = *(*int32)(unsafe.Add(a, _consts[3]))
	bW = s6
	goto fz
fA:
	dE = 1
	m.StepsLeft = b - 1
	s8 = Fn4236(m, bW, dE, dE)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == dE {
		goto fD
	}
	Y = s8
	goto fB
fC:
	hY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hY&16384 != 0 {
		goto fE
	}
	tb = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = bV
	hZ = 1
fF:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = hZ
	h1 = Y
	goto p
fE:
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY&-16744449 | 32768
	hZ = bV
	goto fF
bE:
	m.StepsLeft = b
	return dF
bG:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aO = h4
	ab = base.B2i32(1073741823 < uint32(h4))
	goto bH
bJ:
	h6 = 0
	tq = m.G1
	if tq == 2 {
		goto fG
	}
	bX = aO
	h8 = h6
fH:
	tx = m.G1
	if tx == 2 {
		goto fI
	}
	h9 = h6
fJ:
	tE = m.G1
	if tE == 0 {
		goto fK
	}
	bY = h8
fL:
	tG = m.G1
	ia = 0
	if base.B2i32(tG == ia)|base.B2i32(h9 == ia) != 0 {
		goto fM
	}
	ac = bY
fN:
	tJ = m.G1
	if tJ == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	tU = m.G1
	if tU == 1 {
		e = aO
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 21
		goto a
	}
	ig = ie
	goto bK
fG:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 8
	tu = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(h7)))
	tw = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	bX = tv
	h8 = tw
	goto fH
fP:
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = 0
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + 4
	tQ = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bX
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = bY
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT + 8
	ie = 0
	goto q
fI:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 4
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	h9 = tD
	goto fJ
fK:
	tF = *(*int32)(unsafe.Add(a, _consts[3]))
	bY = tF
	goto fL
fM:
	dG = 1
	m.StepsLeft = b - 1
	tH = Fn4236(m, bY, dG, dG)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == dG {
		goto fP
	}
	ac = tH
	goto fN
fO:
	ib = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ib&16384 != 0 {
		goto fQ
	}
	tK = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = bX
	ic = 1
fR:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ic
	ie = ac
	goto q
fQ:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ib&-16744449 | 32768
	ic = bX
	goto fR
bL:
	m.StepsLeft = b - 1
	tW = Fn6067(m, aa, aM, bZ)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		e = bZ
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 22
		goto a
	}
	ih = tW
	goto bM
bN:
	b0 = *(*int32)(unsafe.Add(a, _consts[31]))
	ii = base.B2i32(b0 != c)
	if b0 != c {
		ix = ii
		ae = Z
		af = aa
		iy = ab
		aP = b0
		aQ = aN
		goto bV
	}
	ij = ii
	ik = b0
	goto bO
bQ:
	dM = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	im = base.B2i32(1073741823 < uint32(dM))
	if im != 0 {
		dN = im
		b1 = dM
		goto bR
	}
	in = 1
	m.StepsLeft = b
	return dM<<(uint(in)%32) | in
bS:
	io = 0
	t1 = m.G1
	if t1 == 2 {
		goto fS
	}
	b2 = b1
	iq = io
fT:
	t8 = m.G1
	if t8 == 2 {
		goto fU
	}
	ir = io
fV:
	uf = m.G1
	if uf == 0 {
		goto fW
	}
	b3 = iq
fX:
	uh = m.G1
	is = 0
	if base.B2i32(uh == is)|base.B2i32(ir == is) != 0 {
		goto fY
	}
	ad = b3
fZ:
	uk = m.G1
	if uk == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	uv = m.G1
	if uv == 1 {
		e = dN
		f = b1
		g = dI
		h = dJ
		i = dK
		j = dL
		k = 23
		goto a
	}
	dP = iw
	goto bT
fS:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 8
	t5 = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	t7 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	b2 = t6
	iq = t7
	goto fT
f1:
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(un))) = 0
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 4
	ur = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = b2
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = b3
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 8
	iw = 0
	goto r
fU:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 4
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	ir = ue
	goto fV
fW:
	ug = *(*int32)(unsafe.Add(a, _consts[3]))
	b3 = ug
	goto fX
fY:
	dO = 1
	m.StepsLeft = b - 1
	ui = Fn4236(m, b3, dO, dO)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == dO {
		goto f1
	}
	ad = ui
	goto fZ
f0:
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	if it&16384 != 0 {
		goto f2
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = b2
	iu = 1
f3:
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = iu
	iw = ad
	goto r
f2:
	*(*int32)(unsafe.Add(a, uint32(ad))) = it&-16744449 | 32768
	iu = b2
	goto f3
bU:
	m.StepsLeft = b
	return dP
bW:
	iz = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aR = iz
	ag = base.B2i32(1073741823 < uint32(iz))
	goto bX
bZ:
	iB = 0
	uA = m.G1
	if uA == 2 {
		goto f4
	}
	b4 = aR
	iD = iB
f5:
	uH = m.G1
	if uH == 2 {
		goto f6
	}
	iE = iB
f7:
	uO = m.G1
	if uO == 0 {
		goto f8
	}
	b5 = iD
f9:
	uQ = m.G1
	iF = 0
	if base.B2i32(uQ == iF)|base.B2i32(iE == iF) != 0 {
		goto ga
	}
	ah = b5
gb:
	uT = m.G1
	if uT == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u4 = m.G1
	if u4 == 1 {
		e = aR
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 24
		goto a
	}
	iK = iJ
	goto b0
f4:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 8
	uE = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(iC)))
	uG = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	b4 = uF
	iD = uG
	goto f5
gd:
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = 0
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 4
	u0 = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = b4
	*(*int32)(unsafe.Add(a, uint32(iI)+4)) = b5
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + 8
	iJ = 0
	goto s
f6:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 4
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	iE = uN
	goto f7
f8:
	uP = *(*int32)(unsafe.Add(a, _consts[3]))
	b5 = uP
	goto f9
ga:
	dQ = 1
	m.StepsLeft = b - 1
	uR = Fn4236(m, b5, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == dQ {
		goto gd
	}
	ah = uR
	goto gb
gc:
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if iG&16384 != 0 {
		goto ge
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = b4
	iH = 1
gf:
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = iH
	iJ = ah
	goto s
ge:
	*(*int32)(unsafe.Add(a, uint32(ah))) = iG&-16744449 | 32768
	iH = b4
	goto gf
b1:
	m.StepsLeft = b - 1
	u6 = Fn6067(m, af, aP, b6)
	a = m.M
	b = m.StepsLeft
	u7 = m.G1
	if u7 == 1 {
		e = b6
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 25
		goto a
	}
	iL = u6
	goto b2
b3:
	b7 = *(*int32)(unsafe.Add(a, _consts[32]))
	iM = base.B2i32(b7 != c)
	if b7 != c {
		i1 = iM
		aj = ae
		ak = af
		i2 = ag
		aS = b7
		aT = aQ
		goto cb
	}
	iN = iM
	iO = b7
	goto b4
b6:
	dW = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	iQ = base.B2i32(1073741823 < uint32(dW))
	if iQ != 0 {
		dX = iQ
		b8 = dW
		goto b7
	}
	iR = 1
	m.StepsLeft = b
	return dW<<(uint(iR)%32) | iR
b8:
	iS = 0
	vb = m.G1
	if vb == 2 {
		goto gg
	}
	b9 = b8
	iU = iS
gh:
	vi = m.G1
	if vi == 2 {
		goto gi
	}
	iV = iS
gj:
	vp = m.G1
	if vp == 0 {
		goto gk
	}
	ca = iU
gl:
	vr = m.G1
	iW = 0
	if base.B2i32(vr == iW)|base.B2i32(iV == iW) != 0 {
		goto gm
	}
	ai = ca
gn:
	vu = m.G1
	if vu == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vF = m.G1
	if vF == 1 {
		e = dX
		f = b8
		g = dS
		h = dT
		i = dU
		j = dV
		k = 26
		goto a
	}
	dZ = i0
	goto b9
gg:
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve - 8
	vf = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = *(*int32)(unsafe.Add(a, uint32(iT)))
	vh = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	b9 = vg
	iU = vh
	goto gh
gq:
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = 0
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA + 4
	vB = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = b9
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = ca
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 8
	i0 = 0
	goto t
gi:
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl - 4
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	iV = vo
	goto gj
gk:
	vq = *(*int32)(unsafe.Add(a, _consts[3]))
	ca = vq
	goto gl
gm:
	dY = 1
	m.StepsLeft = b - 1
	vs = Fn4236(m, ca, dY, dY)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == dY {
		goto gq
	}
	ai = vs
	goto gn
gp:
	iX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if iX&16384 != 0 {
		goto gr
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = b9
	iY = 1
gs:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = iY
	i0 = ai
	goto t
gr:
	*(*int32)(unsafe.Add(a, uint32(ai))) = iX&-16744449 | 32768
	iY = b9
	goto gs
ca:
	m.StepsLeft = b
	return dZ
cc:
	i3 = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	aU = i3
	al = base.B2i32(1073741823 < uint32(i3))
	goto cd
cf:
	i5 = 0
	vK = m.G1
	if vK == 2 {
		goto gt
	}
	cb = aU
	i7 = i5
gu:
	vR = m.G1
	if vR == 2 {
		goto gv
	}
	i8 = i5
gw:
	vY = m.G1
	if vY == 0 {
		goto gx
	}
	cc = i7
gy:
	v0 = m.G1
	i9 = 0
	if base.B2i32(v0 == i9)|base.B2i32(i8 == i9) != 0 {
		goto gz
	}
	am = cc
gA:
	v3 = m.G1
	if v3 == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	we = m.G1
	if we == 1 {
		e = aU
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 27
		goto a
	}
	je = jd
	goto cg
gt:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 8
	vO = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(vO)))
	vP = *(*int32)(unsafe.Add(a, uint32(i6)))
	vQ = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	cb = vP
	i7 = vQ
	goto gu
gC:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = cb
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = cc
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 8
	jd = 0
	goto u
gv:
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU - 4
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	i8 = vX
	goto gw
gx:
	vZ = *(*int32)(unsafe.Add(a, _consts[3]))
	cc = vZ
	goto gy
gz:
	d0 = 1
	m.StepsLeft = b - 1
	v1 = Fn4236(m, cc, d0, d0)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == d0 {
		goto gC
	}
	am = v1
	goto gA
gB:
	ja = *(*int32)(unsafe.Add(a, uint32(am)))
	if ja&16384 != 0 {
		goto gD
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = cb
	jb = 1
gE:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = jb
	jd = am
	goto u
gD:
	*(*int32)(unsafe.Add(a, uint32(am))) = ja&-16744449 | 32768
	jb = cb
	goto gE
ch:
	m.StepsLeft = b - 1
	wg = Fn6067(m, ak, aS, cd)
	a = m.M
	b = m.StepsLeft
	wh = m.G1
	if wh == 1 {
		e = cd
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 28
		goto a
	}
	jf = wg
	goto ci
cj:
	ce = *(*int32)(unsafe.Add(a, _consts[33]))
	jg = base.B2i32(ce != c)
	if ce != c {
		jv = jg
		ao = aj
		ap = ak
		aq = al
		aV = ce
		aW = aT
		goto cr
	}
	jh = jg
	ji = ce
	goto ck
cm:
	d6 = *(*int32)(unsafe.Add(a, uint32(d1+16)))
	jk = base.B2i32(1073741823 < uint32(d6))
	if jk != 0 {
		d7 = jk
		cf = d6
		goto cn
	}
	jl = 1
	m.StepsLeft = b
	return d6<<(uint(jl)%32) | jl
co:
	jm = 0
	wl = m.G1
	if wl == 2 {
		goto gF
	}
	cg = cf
	jo = jm
gG:
	ws = m.G1
	if ws == 2 {
		goto gH
	}
	jp = jm
gI:
	wz = m.G1
	if wz == 0 {
		goto gJ
	}
	ch = jo
gK:
	wB = m.G1
	jq = 0
	if base.B2i32(wB == jq)|base.B2i32(jp == jq) != 0 {
		goto gL
	}
	an = ch
gM:
	wE = m.G1
	if wE == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	wP = m.G1
	if wP == 1 {
		e = d7
		f = cf
		g = d2
		h = d3
		i = d4
		j = d5
		k = 29
		goto a
	}
	d9 = ju
	goto cp
gF:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 8
	wp = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(jn)))
	wr = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	cg = wq
	jo = wr
	goto gG
gO:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = 0
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = cg
	*(*int32)(unsafe.Add(a, uint32(jt)+4)) = ch
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 8
	ju = 0
	goto v
gH:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 4
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	jp = wy
	goto gI
gJ:
	wA = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = wA
	goto gK
gL:
	d8 = 1
	m.StepsLeft = b - 1
	wC = Fn4236(m, ch, d8, d8)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == d8 {
		goto gO
	}
	an = wC
	goto gM
gN:
	jr = *(*int32)(unsafe.Add(a, uint32(an)))
	if jr&16384 != 0 {
		goto gP
	}
	wF = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = cg
	js = 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = js
	ju = an
	goto v
gP:
	*(*int32)(unsafe.Add(a, uint32(an))) = jr&-16744449 | 32768
	js = cg
	goto gQ
cq:
	m.StepsLeft = b
	return d9
cs:
	aX = jv
	jx = aq
	goto ct
cu:
	jy = 1
	ck = aX<<(uint(jy)%32) | jy
	goto cx
cv:
	jz = 0
	wU = m.G1
	if wU == 2 {
		goto gR
	}
	ci = aX
	jB = jz
gS:
	w1 = m.G1
	if w1 == 2 {
		goto gT
	}
	jC = jz
gU:
	w8 = m.G1
	if w8 == 0 {
		goto gV
	}
	cj = jB
gW:
	xa = m.G1
	jD = 0
	if base.B2i32(xa == jD)|base.B2i32(jC == jD) != 0 {
		goto gX
	}
	ar = cj
gY:
	xd = m.G1
	if xd == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	xo = m.G1
	if xo == 1 {
		e = aX
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 30
		goto a
	}
	jI = jH
	goto cw
gR:
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX - 8
	wY = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(wY)))
	wZ = *(*int32)(unsafe.Add(a, uint32(jA)))
	w0 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	ci = wZ
	jB = w0
	goto gS
g0:
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = 0
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 4
	xk = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = ci
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = cj
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 8
	jH = 0
	goto w
gT:
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 - 4
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	jC = w7
	goto gU
gV:
	w9 = *(*int32)(unsafe.Add(a, _consts[3]))
	cj = w9
	goto gW
gX:
	ea = 1
	m.StepsLeft = b - 1
	xb = Fn4236(m, cj, ea, ea)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == ea {
		goto g0
	}
	ar = xb
	goto gY
gZ:
	jE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if jE&16384 != 0 {
		goto g1
	}
	xe = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = ci
	jF = 1
g2:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = jF
	jH = ar
	goto w
g1:
	*(*int32)(unsafe.Add(a, uint32(ar))) = jE&-16744449 | 32768
	jF = ci
	goto g2
cy:
	m.StepsLeft = b - 1
	xq = Fn6067(m, ap, aV, ck)
	a = m.M
	b = m.StepsLeft
	xr = m.G1
	if xr == 1 {
		e = ck
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 31
		goto a
	}
	jJ = xq
	goto cz
cA:
	cl = *(*int32)(unsafe.Add(a, _consts[34]))
	jK = base.B2i32(cl != c)
	if cl != c {
		jZ = jK
		ek = ao
		aY = ap
		cp = aq
		aZ = cl
		cq = aW
		goto cI
	}
	jL = jK
	jM = cl
	goto cB
cD:
	eg = *(*int32)(unsafe.Add(a, uint32(eb+20)))
	jO = base.B2i32(1073741823 < uint32(eg))
	if jO != 0 {
		eh = jO
		cm = eg
		goto cE
	}
	jP = 1
	m.StepsLeft = b
	return eg<<(uint(jP)%32) | jP
cF:
	jQ = 0
	xv = m.G1
	if xv == 2 {
		goto g3
	}
	cn = cm
	jS = jQ
g4:
	xC = m.G1
	if xC == 2 {
		goto g5
	}
	jT = jQ
g6:
	xJ = m.G1
	if xJ == 0 {
		goto g7
	}
	co = jS
g8:
	xL = m.G1
	jU = 0
	if base.B2i32(xL == jU)|base.B2i32(jT == jU) != 0 {
		goto g9
	}
	as = co
ha:
	xO = m.G1
	if xO == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	xZ = m.G1
	if xZ == 1 {
		e = eh
		f = cm
		g = ec
		h = ed
		i = ee
		j = ef
		k = 32
		goto a
	}
	ej = jY
	goto cG
g3:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 8
	xz = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(xz)))
	xA = *(*int32)(unsafe.Add(a, uint32(jR)))
	xB = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	cn = xA
	jS = xB
	goto g4
hc:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = 0
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = cn
	*(*int32)(unsafe.Add(a, uint32(jX)+4)) = co
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 8
	jY = 0
	goto x
g5:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 4
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	jT = xI
	goto g6
g7:
	xK = *(*int32)(unsafe.Add(a, _consts[3]))
	co = xK
	goto g8
g9:
	ei = 1
	m.StepsLeft = b - 1
	xM = Fn4236(m, co, ei, ei)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == ei {
		goto hc
	}
	as = xM
	goto ha
hb:
	jV = *(*int32)(unsafe.Add(a, uint32(as)))
	if jV&16384 != 0 {
		goto hd
	}
	xP = *(*int32)(unsafe.Add(a, uint32(as+16)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = cn
	jW = 1
he:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = jW
	jY = as
	goto x
hd:
	*(*int32)(unsafe.Add(a, uint32(as))) = jV&-16744449 | 32768
	jW = cn
	goto he
cH:
	m.StepsLeft = b
	return ej
cJ:
	j0 = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	cr = base.B2i32(1073741823 < uint32(j0))
	a0 = j0
	goto cK
cL:
	j1 = 1
	j2 = a0 << (uint(j1) % 32)
	em = j2
	cu = j2 | j1
	goto cO
cM:
	j3 = 0
	x4 = m.G1
	if x4 == 2 {
		goto hf
	}
	cs = a0
	j5 = j3
hg:
	yb = m.G1
	if yb == 2 {
		goto hh
	}
	j6 = j3
hi:
	yi = m.G1
	if yi == 0 {
		goto hj
	}
	ct = j5
hk:
	yk = m.G1
	j7 = 0
	if base.B2i32(yk == j7)|base.B2i32(j6 == j7) != 0 {
		goto hl
	}
	at = ct
hm:
	yn = m.G1
	if yn == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	yy = m.G1
	if yy == 1 {
		e = cr
		f = a0
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 33
		goto a
	}
	kc = kb
	goto cN
hf:
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 - 8
	x8 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(x8)))
	x9 = *(*int32)(unsafe.Add(a, uint32(j4)))
	ya = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	cs = x9
	j5 = ya
	goto hg
ho:
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = 0
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt + 4
	yu = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = cs
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = ct
	yv = m.G2
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yx + 8
	kb = 0
	goto y
hh:
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye - 4
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	j6 = yh
	goto hi
hj:
	yj = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = yj
	goto hk
hl:
	el = 1
	m.StepsLeft = b - 1
	yl = Fn4236(m, ct, el, el)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == el {
		goto ho
	}
	at = yl
	goto hm
hn:
	j8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if j8&16384 != 0 {
		goto hp
	}
	yo = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = cs
	j9 = 1
hq:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = j9
	kb = at
	goto y
hp:
	*(*int32)(unsafe.Add(a, uint32(at))) = j8&-16744449 | 32768
	j9 = cs
	goto hq
cP:
	m.StepsLeft = b - 1
	yA = Fn6067(m, aY, aZ, cu)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		e = em
		f = cu
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 34
		goto a
	}
	kd = yA
	goto cQ
cS:
	if c != 2 {
		goto hr
	}
	kj = en
hs:
	m.StepsLeft = b
	return kj
hr:
	kj = 10
	goto hs
cT:
	yE = *(*int32)(unsafe.Add(a, uint32(au+16)))
	yF = *(*int32)(unsafe.Add(a, uint32(au+24)))
	yG = *(*int32)(unsafe.Add(a, uint32(au+20)))
	et = yE - (yF + yG)
	kk = base.B2i32(1073741823 < uint32(et))
	if kk != 0 {
		eu = kk
		ev = et
		goto cU
	}
	kl = 1
	m.StepsLeft = b
	return et<<(uint(kl)%32) | kl
cV:
	km = 0
	yI = m.G1
	if yI == 2 {
		goto ht
	}
	cv = ev
	ko = km
hu:
	yP = m.G1
	if yP == 2 {
		goto hv
	}
	kp = km
hw:
	yW = m.G1
	if yW == 0 {
		goto hx
	}
	cw = ko
hy:
	yY = m.G1
	kq = 0
	if base.B2i32(yY == kq)|base.B2i32(kp == kq) != 0 {
		goto hz
	}
	av = cw
hA:
	y1 = m.G1
	if y1 == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	zc = m.G1
	if zc == 1 {
		e = eu
		f = ev
		g = ep
		h = eq
		i = er
		j = es
		k = 35
		goto a
	}
	kv = ku
	goto cW
ht:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 8
	yM = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(yM)))
	yN = *(*int32)(unsafe.Add(a, uint32(kn)))
	yO = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	cv = yN
	ko = yO
	goto hu
hC:
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y4))) = 0
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 + 4
	y8 = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = cv
	*(*int32)(unsafe.Add(a, uint32(kt)+4)) = cw
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb + 8
	ku = 0
	goto z
hv:
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS - 4
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	kp = yV
	goto hw
hx:
	yX = *(*int32)(unsafe.Add(a, _consts[3]))
	cw = yX
	goto hy
hz:
	ew = 1
	m.StepsLeft = b - 1
	yZ = Fn4236(m, cw, ew, ew)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == ew {
		goto hC
	}
	av = yZ
	goto hA
hB:
	kr = *(*int32)(unsafe.Add(a, uint32(av)))
	if kr&16384 != 0 {
		goto hD
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(av+16)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = cv
	ks = 1
hE:
	*(*int32)(unsafe.Add(a, uint32(av+12))) = ks
	ku = av
	goto z
hD:
	*(*int32)(unsafe.Add(a, uint32(av))) = kr&-16744449 | 32768
	ks = cv
	goto hE
cX:
	m.StepsLeft = b
	return kv
}
func Fn5920(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bI, bJ, bK, bL, bM, bN, bO, c, bP, bQ, bR, bS, bT, bU, bV, d int32
	var bW, bX, g, bY, aL, bZ, aM, b0, b1, ak, b2, h, b3, b4, aN, b5 int32
	var b6, i, b7, aO, b8, b9, aP, ca, al, cb, j, cc, cd, aQ, ce, cf int32
	var k, cg, aR, ch, ci, cj, am, ck, l, cl, cm, aS, cn, co, n, cp int32
	var aT, cq, cr, cs, an, ct, o, cu, cv, aU, cw, cx, p, cy, aV, cz int32
	var cA, cB, ao, cC, q, cD, cE, aW, cF, cG, r, cH, aX, cI, cJ, cK int32
	var ap, cL, s, cM, cN, aY, cO, cP, t, cQ, aZ, cR, cS, cT, aq, cU int32
	var u, cV, cW, a0, cX, cY, v, cZ, a1, c0, a2, c1, c2, ar, c3, w int32
	var c4, c5, a3, c6, c7, x, c8, a4, c9, da, db, as, dc, y, dd, de int32
	var a5, df, dg, z, dh, a6, di, dj, dk, at, dl, A, dm, dn, a7, do int32
	var dp, B, dq, a8, dr, ds, dt, au, du, C, dv, dw, a9, dx, dy, D int32
	var dz, ba, dA, dB, dC, av, dD, E, dE, dF, bb, dG, dH, F, dI, bc int32
	var dJ, dK, dL, aw, dM, G, dN, dO, bd, dP, dQ, H, dR, be, dS, dT int32
	var dU, ax, dV, I, dW, dX, bf, dY, dZ, J, d0, bg, d1, d2, d3, ay int32
	var d4, K, d5, d6, bh, d7, d8, L, d9, bi, ea, eb, ec, az, ed, N int32
	var ee, ef, bj, eg, eh, O, ei, bk, ej, ek, el, aA, em, P, en, eo int32
	var bl, ep, eq, Q, er, bm, es, et, eu, aB, ev, R, ew, ex, bn, ey int32
	var ez, S, eA, bo, eB, eC, eD, aC, eE, T, eF, eG, bp, eH, eI, U int32
	var eJ, bq, eK, eL, eM, aD, eN, V, eO, eP, br, eQ, eR, W, eS, bs int32
	var eT, eU, eV, aE, eW, X, eX, eY, bt, eZ, e0, Y, e1, bu, e2, e3 int32
	var e4, aF, e5, Z, e6, e7, bv, e8, e9, aa, fa, bw, fb, fc, fd, aG int32
	var fe, ab, ff, fg, bx, fh, fi, ac, fj, by, fk, fl, fm, aH, fn, ad int32
	var fo, fp, bz, fq, fr, ae, fs, bA, ft, fu, fv, aI, fw, af, fx, fy int32
	var bB, fz, fA, ag, fB, bC, fC, fD, fE, aJ, fF, ah, fG, fH, bD, fI int32
	var fJ, ai, fK, bE, fL, fM, fN, aK, fO, aj, fP, fQ, bF, fR, bG, e int32
	var f, fS, fT, fU, fV, fW, bH, fX, fY, fZ, f0, f1 int32
	bI = m.G1
	if bI == 2 {
		goto b
	}
	c = l0
c:
	bP = m.G1
	if bP == 2 {
		goto d
	}
	d = 0
e:
	bW = m.G1
	if bW == 0 {
		goto f
	}
	g = c
g:
	bY = m.G1
	if g != 0 {
		goto h
	}
	aL = 1
i:
	if aL != 0 {
		goto j
	}
	h = g
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	aN = h
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	i = aN
o:
	b7 = m.G1
	if i != 0 {
		goto p
	}
	aO = 1
q:
	if aO != 0 {
		goto r
	}
	j = i
s:
	cc = m.G1
	if cc == 0 {
		goto t
	}
	aQ = j
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	k = aQ
w:
	cg = m.G1
	if k != 0 {
		goto x
	}
	aR = 1
y:
	if aR != 0 {
		goto z
	}
	l = k
A:
	cl = m.G1
	if cl == 0 {
		goto B
	}
	aS = l
C:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	n = aS
E:
	cp = m.G1
	if n != 0 {
		goto F
	}
	aT = 1
G:
	if aT != 0 {
		goto H
	}
	o = n
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	aU = o
K:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	p = aU
M:
	cy = m.G1
	if p != 0 {
		goto N
	}
	aV = 1
O:
	if aV != 0 {
		goto P
	}
	q = p
Q:
	cD = m.G1
	if cD == 0 {
		goto R
	}
	aW = q
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	r = aW
U:
	cH = m.G1
	if r != 0 {
		goto V
	}
	aX = 1
W:
	if aX != 0 {
		goto X
	}
	s = r
Y:
	cM = m.G1
	if cM == 0 {
		goto Z
	}
	aY = s
aa:
	cO = m.G1
	if cO == 0 {
		goto ab
	}
	t = aY
ac:
	cQ = m.G1
	if t != 0 {
		goto ad
	}
	aZ = 1
ae:
	if aZ != 0 {
		goto af
	}
	u = t
ag:
	cV = m.G1
	if cV == 0 {
		goto ah
	}
	a0 = u
ai:
	cX = m.G1
	if cX == 0 {
		goto aj
	}
	v = a0
ak:
	cZ = m.G1
	if v != 0 {
		goto al
	}
	a1 = 1
am:
	if a1 != 0 {
		goto an
	}
	w = v
ao:
	c4 = m.G1
	if c4 == 0 {
		goto ap
	}
	a3 = w
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	x = a3
as:
	c8 = m.G1
	if x != 0 {
		goto at
	}
	a4 = 1
au:
	if a4 != 0 {
		goto av
	}
	y = x
aw:
	dd = m.G1
	if dd == 0 {
		goto ax
	}
	a5 = y
ay:
	df = m.G1
	if df == 0 {
		goto az
	}
	z = a5
aA:
	dh = m.G1
	if z != 0 {
		goto aB
	}
	a6 = 1
aC:
	if a6 != 0 {
		goto aD
	}
	A = z
aE:
	dm = m.G1
	if dm == 0 {
		goto aF
	}
	a7 = A
aG:
	do = m.G1
	if do == 0 {
		goto aH
	}
	B = a7
aI:
	dq = m.G1
	if B != 0 {
		goto aJ
	}
	a8 = 1
aK:
	if a8 != 0 {
		goto aL
	}
	C = B
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	a9 = C
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	D = a9
aQ:
	dz = m.G1
	if D != 0 {
		goto aR
	}
	ba = 1
aS:
	if ba != 0 {
		goto aT
	}
	E = D
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	bb = E
aW:
	dG = m.G1
	if dG == 0 {
		goto aX
	}
	F = bb
aY:
	dI = m.G1
	if F != 0 {
		goto aZ
	}
	bc = 1
a0:
	if bc != 0 {
		goto a1
	}
	G = F
a2:
	dN = m.G1
	if dN == 0 {
		goto a3
	}
	bd = G
a4:
	dP = m.G1
	if dP == 0 {
		goto a5
	}
	H = bd
a6:
	dR = m.G1
	if H != 0 {
		goto a7
	}
	be = 1
a8:
	if be != 0 {
		goto a9
	}
	I = H
ba:
	dW = m.G1
	if dW == 0 {
		goto bb
	}
	bf = I
bc:
	dY = m.G1
	if dY == 0 {
		goto bd
	}
	J = bf
be:
	d0 = m.G1
	if J != 0 {
		goto bf
	}
	bg = 1
bg:
	if bg != 0 {
		goto bh
	}
	K = J
bi:
	d5 = m.G1
	if d5 == 0 {
		goto bj
	}
	bh = K
bk:
	d7 = m.G1
	if d7 == 0 {
		goto bl
	}
	L = bh
bm:
	d9 = m.G1
	if L != 0 {
		goto bn
	}
	bi = 1
bo:
	if bi != 0 {
		goto bp
	}
	N = L
bq:
	ee = m.G1
	if ee == 0 {
		goto br
	}
	bj = N
bs:
	eg = m.G1
	if eg == 0 {
		goto bt
	}
	O = bj
bu:
	ei = m.G1
	if O != 0 {
		goto bv
	}
	bk = 1
bw:
	if bk != 0 {
		goto bx
	}
	P = O
by:
	en = m.G1
	if en == 0 {
		goto bz
	}
	bl = P
bA:
	ep = m.G1
	if ep == 0 {
		goto bB
	}
	Q = bl
bC:
	er = m.G1
	if Q != 0 {
		goto bD
	}
	bm = 1
bE:
	if bm != 0 {
		goto bF
	}
	R = Q
bG:
	ew = m.G1
	if ew == 0 {
		goto bH
	}
	bn = R
bI:
	ey = m.G1
	if ey == 0 {
		goto bJ
	}
	S = bn
bK:
	eA = m.G1
	if S != 0 {
		goto bL
	}
	bo = 1
bM:
	if bo != 0 {
		goto bN
	}
	T = S
bO:
	eF = m.G1
	if eF == 0 {
		goto bP
	}
	bp = T
bQ:
	eH = m.G1
	if eH == 0 {
		goto bR
	}
	U = bp
bS:
	eJ = m.G1
	if U != 0 {
		goto bT
	}
	bq = 1
bU:
	if bq != 0 {
		goto bV
	}
	V = U
bW:
	eO = m.G1
	if eO == 0 {
		goto bX
	}
	br = V
bY:
	eQ = m.G1
	if eQ == 0 {
		goto bZ
	}
	W = br
b0:
	eS = m.G1
	if W != 0 {
		goto b1
	}
	bs = 1
b2:
	if bs != 0 {
		goto b3
	}
	X = W
b4:
	eX = m.G1
	if eX == 0 {
		goto b5
	}
	bt = X
b6:
	eZ = m.G1
	if eZ == 0 {
		goto b7
	}
	Y = bt
b8:
	e1 = m.G1
	if Y != 0 {
		goto b9
	}
	bu = 1
ca:
	if bu != 0 {
		goto cb
	}
	Z = Y
cc:
	e6 = m.G1
	if e6 == 0 {
		goto cd
	}
	bv = Z
ce:
	e8 = m.G1
	if e8 == 0 {
		goto cf
	}
	aa = bv
cg:
	fa = m.G1
	if aa != 0 {
		goto ch
	}
	bw = 1
ci:
	if bw != 0 {
		goto cj
	}
	ab = aa
ck:
	ff = m.G1
	if ff == 0 {
		goto cl
	}
	bx = ab
cm:
	fh = m.G1
	if fh == 0 {
		goto cn
	}
	ac = bx
co:
	fj = m.G1
	if ac != 0 {
		goto cp
	}
	by = 1
cq:
	if by != 0 {
		goto cr
	}
	ad = ac
cs:
	fo = m.G1
	if fo == 0 {
		goto ct
	}
	bz = ad
cu:
	fq = m.G1
	if fq == 0 {
		goto cv
	}
	ae = bz
cw:
	fs = m.G1
	if ae != 0 {
		goto cx
	}
	bA = 1
cy:
	if bA != 0 {
		goto cz
	}
	af = ae
cA:
	fx = m.G1
	if fx == 0 {
		goto cB
	}
	bB = af
cC:
	fz = m.G1
	if fz == 0 {
		goto cD
	}
	ag = bB
cE:
	fB = m.G1
	if ag != 0 {
		goto cF
	}
	bC = 1
cG:
	if bC != 0 {
		goto cH
	}
	ah = ag
cI:
	fG = m.G1
	if fG == 0 {
		goto cJ
	}
	bD = ah
cK:
	fI = m.G1
	if fI == 0 {
		goto cL
	}
	ai = bD
cM:
	fK = m.G1
	if ai != 0 {
		goto cN
	}
	bE = 1
cO:
	if bE != 0 {
		goto cP
	}
	aj = ai
cQ:
	fP = m.G1
	if fP == 0 {
		goto cR
	}
	bF = aj
cS:
	fR = m.G1
	if fR == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(b, uint32(bK)))
	*(*int32)(unsafe.Add(b, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(b, uint32(bM)))
	bO = *(*int32)(unsafe.Add(b, uint32(bN)))
	c = bO
	goto c
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(b, uint32(fS)))
	*(*int32)(unsafe.Add(b, uint32(fT))) = f
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(b, uint32(fV)))
	bH = 4
	*(*int32)(unsafe.Add(b, uint32(fU))) = fW + bH
	fX = m.G2
	fY = *(*int32)(unsafe.Add(b, uint32(fX)))
	*(*int32)(unsafe.Add(b, uint32(fY))) = e
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(b, uint32(f0)))
	*(*int32)(unsafe.Add(b, uint32(fZ))) = f1 + bH
	m.StepsLeft = a
	return 0
d:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(b, uint32(bR)))
	*(*int32)(unsafe.Add(b, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(b, uint32(bT)))
	bV = *(*int32)(unsafe.Add(b, uint32(bU)))
	d = bV
	goto e
f:
	switch c {
	case 0:
	case 1:
		aN = c
		goto m
	case 2:
		aQ = c
		goto u
	case 3:
		aS = c
		goto C
	case 4:
		aU = c
		goto K
	case 5:
		aW = c
		goto S
	case 6:
		aY = c
		goto aa
	case 7:
		a0 = c
		goto ai
	case 8:
		a3 = c
		goto aq
	case 9:
		a5 = c
		goto ay
	case 10:
		a7 = c
		goto aG
	case 11:
		a9 = c
		goto aO
	case 12:
		bb = c
		goto aW
	case 13:
		bd = c
		goto a4
	case 14:
		bf = c
		goto bc
	case 15:
		bh = c
		goto bk
	default:
		bF = c
		goto cS
	case 17:
		bj = c
		goto bs
	case 18:
		bl = c
		goto bA
	case 19:
		bn = c
		goto bI
	case 20:
		bp = c
		goto bQ
	case 21:
		br = c
		goto bY
	case 22:
		bv = c
		goto ce
	case 26:
		bt = c
		goto b6
	case 27:
		bx = c
		goto cm
	case 28:
		bz = c
		goto cu
	case 29:
		bB = c
		goto cC
	case 30:
		bD = c
		goto cK
	}
	bX = *(*int32)(unsafe.Add(b, _consts[35]))
	g = bX
	goto g
h:
	aL = bY
	goto i
j:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(d == aM) != 0 {
		goto cU
	}
	ak = g
cV:
	b2 = m.G1
	if b2 == 0 {
		goto cW
	}
cX:
	h = ak
	goto k
cU:
	m.StepsLeft = a - 1
	b0 = Fn10027(m, 25320830, 6)
	b = m.M
	a = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		e = g
		f = 0
		goto a
	}
	ak = b0
	goto cV
cW:
	*(*int32)(unsafe.Add(b, _consts[35])) = ak
	goto cX
l:
	if h&1 == 0 {
		m.StepsLeft = a - 1
		b4 = Fn10035(m, h)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return b4
	}
	m.StepsLeft = a
	return h<<8 | 14
n:
	b6 = *(*int32)(unsafe.Add(b, _consts[36]))
	i = b6
	goto o
p:
	aO = b7
	goto q
r:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 1) != 0 {
		goto cY
	}
	al = i
cZ:
	cb = m.G1
	if cb == 0 {
		goto c0
	}
c1:
	j = al
	goto s
cY:
	m.StepsLeft = a - 1
	b9 = Fn10027(m, 25308272, 8)
	b = m.M
	a = m.StepsLeft
	aP = 1
	ca = m.G1
	if ca == aP {
		e = i
		f = aP
		goto a
	}
	al = b9
	goto cZ
c0:
	*(*int32)(unsafe.Add(b, _consts[36])) = al
	goto c1
t:
	if j&1 == 0 {
		m.StepsLeft = a - 1
		cd = Fn10035(m, j)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return cd
	}
	m.StepsLeft = a
	return j<<8 | 14
v:
	cf = *(*int32)(unsafe.Add(b, _consts[37]))
	k = cf
	goto w
x:
	aR = cg
	goto y
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 2) != 0 {
		goto c2
	}
	am = k
c3:
	ck = m.G1
	if ck == 0 {
		goto c4
	}
c5:
	l = am
	goto A
c2:
	m.StepsLeft = a - 1
	ci = Fn10027(m, 25309129, 7)
	b = m.M
	a = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		e = k
		f = 2
		goto a
	}
	am = ci
	goto c3
c4:
	*(*int32)(unsafe.Add(b, _consts[37])) = am
	goto c5
B:
	if l&1 == 0 {
		m.StepsLeft = a - 1
		cm = Fn10035(m, l)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return cm
	}
	m.StepsLeft = a
	return l<<8 | 14
D:
	co = *(*int32)(unsafe.Add(b, _consts[38]))
	n = co
	goto E
F:
	aT = cp
	goto G
H:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 3) != 0 {
		goto c6
	}
	an = n
c7:
	ct = m.G1
	if ct == 0 {
		goto c8
	}
c9:
	o = an
	goto I
c6:
	m.StepsLeft = a - 1
	cr = Fn10027(m, 25321307, 8)
	b = m.M
	a = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		e = n
		f = 3
		goto a
	}
	an = cr
	goto c7
c8:
	*(*int32)(unsafe.Add(b, _consts[38])) = an
	goto c9
J:
	if o&1 == 0 {
		m.StepsLeft = a - 1
		cv = Fn10035(m, o)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return cv
	}
	m.StepsLeft = a
	return o<<8 | 14
L:
	cx = *(*int32)(unsafe.Add(b, _consts[39]))
	p = cx
	goto M
N:
	aV = cy
	goto O
P:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 4) != 0 {
		goto da
	}
	ao = p
db:
	cC = m.G1
	if cC == 0 {
		goto dc
	}
dd:
	q = ao
	goto Q
da:
	m.StepsLeft = a - 1
	cA = Fn10027(m, 25308288, 7)
	b = m.M
	a = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		e = p
		f = 4
		goto a
	}
	ao = cA
	goto db
dc:
	*(*int32)(unsafe.Add(b, _consts[39])) = ao
	goto dd
R:
	if q&1 == 0 {
		m.StepsLeft = a - 1
		cE = Fn10035(m, q)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return cE
	}
	m.StepsLeft = a
	return q<<8 | 14
T:
	cG = *(*int32)(unsafe.Add(b, _consts[40]))
	r = cG
	goto U
V:
	aX = cH
	goto W
X:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 5) != 0 {
		goto de
	}
	ap = r
df:
	cL = m.G1
	if cL == 0 {
		goto dg
	}
dh:
	s = ap
	goto Y
de:
	m.StepsLeft = a - 1
	cJ = Fn10027(m, 25318679, 8)
	b = m.M
	a = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		e = r
		f = 5
		goto a
	}
	ap = cJ
	goto df
dg:
	*(*int32)(unsafe.Add(b, _consts[40])) = ap
	goto dh
Z:
	if s&1 == 0 {
		m.StepsLeft = a - 1
		cN = Fn10035(m, s)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return cN
	}
	m.StepsLeft = a
	return s<<8 | 14
ab:
	cP = *(*int32)(unsafe.Add(b, _consts[41]))
	t = cP
	goto ac
ad:
	aZ = cQ
	goto ae
af:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 6) != 0 {
		goto di
	}
	aq = t
dj:
	cU = m.G1
	if cU == 0 {
		goto dk
	}
dl:
	u = aq
	goto ag
di:
	m.StepsLeft = a - 1
	cS = Fn10027(m, 25313356, 8)
	b = m.M
	a = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		e = t
		f = 6
		goto a
	}
	aq = cS
	goto dj
dk:
	*(*int32)(unsafe.Add(b, _consts[41])) = aq
	goto dl
ah:
	if u&1 == 0 {
		m.StepsLeft = a - 1
		cW = Fn10035(m, u)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return cW
	}
	m.StepsLeft = a
	return u<<8 | 14
aj:
	cY = *(*int32)(unsafe.Add(b, _consts[42]))
	v = cY
	goto ak
al:
	a1 = cZ
	goto am
an:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 7) != 0 {
		goto dm
	}
	ar = v
dn:
	c3 = m.G1
	if c3 == 0 {
		goto do
	}
dp:
	w = ar
	goto ao
dm:
	a2 = 7
	m.StepsLeft = a - 1
	c1 = Fn10027(m, 25304882, a2)
	b = m.M
	a = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		e = v
		f = a2
		goto a
	}
	ar = c1
	goto dn
do:
	*(*int32)(unsafe.Add(b, _consts[42])) = ar
	goto dp
ap:
	if w&1 == 0 {
		m.StepsLeft = a - 1
		c5 = Fn10035(m, w)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return c5
	}
	m.StepsLeft = a
	return w<<8 | 14
ar:
	c7 = *(*int32)(unsafe.Add(b, _consts[43]))
	x = c7
	goto as
at:
	a4 = c8
	goto au
av:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 8) != 0 {
		goto dq
	}
	as = x
dr:
	dc = m.G1
	if dc == 0 {
		goto ds
	}
dt:
	y = as
	goto aw
dq:
	m.StepsLeft = a - 1
	da = Fn10027(m, 25318267, 6)
	b = m.M
	a = m.StepsLeft
	db = m.G1
	if db == 1 {
		e = x
		f = 8
		goto a
	}
	as = da
	goto dr
ds:
	*(*int32)(unsafe.Add(b, _consts[43])) = as
	goto dt
ax:
	if y&1 == 0 {
		m.StepsLeft = a - 1
		de = Fn10035(m, y)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return de
	}
	m.StepsLeft = a
	return y<<8 | 14
az:
	dg = *(*int32)(unsafe.Add(b, _consts[44]))
	z = dg
	goto aA
aB:
	a6 = dh
	goto aC
aD:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 9) != 0 {
		goto du
	}
	at = z
dv:
	dl = m.G1
	if dl == 0 {
		goto dw
	}
dx:
	A = at
	goto aE
du:
	m.StepsLeft = a - 1
	dj = Fn10027(m, 25308148, 8)
	b = m.M
	a = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		e = z
		f = 9
		goto a
	}
	at = dj
	goto dv
dw:
	*(*int32)(unsafe.Add(b, _consts[44])) = at
	goto dx
aF:
	if A&1 == 0 {
		m.StepsLeft = a - 1
		dn = Fn10035(m, A)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return dn
	}
	m.StepsLeft = a
	return A<<8 | 14
aH:
	dp = *(*int32)(unsafe.Add(b, _consts[45]))
	B = dp
	goto aI
aJ:
	a8 = dq
	goto aK
aL:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 10) != 0 {
		goto dy
	}
	au = B
dz:
	du = m.G1
	if du == 0 {
		goto dA
	}
dB:
	C = au
	goto aM
dy:
	m.StepsLeft = a - 1
	ds = Fn10027(m, 25316196, 8)
	b = m.M
	a = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		e = B
		f = 10
		goto a
	}
	au = ds
	goto dz
dA:
	*(*int32)(unsafe.Add(b, _consts[45])) = au
	goto dB
aN:
	if C&1 == 0 {
		m.StepsLeft = a - 1
		dw = Fn10035(m, C)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return dw
	}
	m.StepsLeft = a
	return C<<8 | 14
aP:
	dy = *(*int32)(unsafe.Add(b, _consts[46]))
	D = dy
	goto aQ
aR:
	ba = dz
	goto aS
aT:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(d == 11) != 0 {
		goto dC
	}
	av = D
dD:
	dD = m.G1
	if dD == 0 {
		goto dE
	}
dF:
	E = av
	goto aU
dC:
	m.StepsLeft = a - 1
	dB = Fn10027(m, 25321384, 6)
	b = m.M
	a = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		e = D
		f = 11
		goto a
	}
	av = dB
	goto dD
dE:
	*(*int32)(unsafe.Add(b, _consts[46])) = av
	goto dF
aV:
	if E&1 == 0 {
		m.StepsLeft = a - 1
		dF = Fn10035(m, E)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return dF
	}
	m.StepsLeft = a
	return E<<8 | 14
aX:
	dH = *(*int32)(unsafe.Add(b, _consts[47]))
	F = dH
	goto aY
aZ:
	bc = dI
	goto a0
a1:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 12) != 0 {
		goto dG
	}
	aw = F
dH:
	dM = m.G1
	if dM == 0 {
		goto dI
	}
dJ:
	G = aw
	goto a2
dG:
	m.StepsLeft = a - 1
	dK = Fn10027(m, 25328799, 6)
	b = m.M
	a = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		e = F
		f = 12
		goto a
	}
	aw = dK
	goto dH
dI:
	*(*int32)(unsafe.Add(b, _consts[47])) = aw
	goto dJ
a3:
	if G&1 == 0 {
		m.StepsLeft = a - 1
		dO = Fn10035(m, G)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return dO
	}
	m.StepsLeft = a
	return G<<8 | 14
a5:
	dQ = *(*int32)(unsafe.Add(b, _consts[48]))
	H = dQ
	goto a6
a7:
	be = dR
	goto a8
a9:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 13) != 0 {
		goto dK
	}
	ax = H
dL:
	dV = m.G1
	if dV == 0 {
		goto dM
	}
dN:
	I = ax
	goto ba
dK:
	m.StepsLeft = a - 1
	dT = Fn10027(m, 25318299, 7)
	b = m.M
	a = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		e = H
		f = 13
		goto a
	}
	ax = dT
	goto dL
dM:
	*(*int32)(unsafe.Add(b, _consts[48])) = ax
	goto dN
bb:
	if I&1 == 0 {
		m.StepsLeft = a - 1
		dX = Fn10035(m, I)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return dX
	}
	m.StepsLeft = a
	return I<<8 | 14
bd:
	dZ = *(*int32)(unsafe.Add(b, _consts[49]))
	J = dZ
	goto be
bf:
	bg = d0
	goto bg
bh:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 14) != 0 {
		goto dO
	}
	ay = J
dP:
	d4 = m.G1
	if d4 == 0 {
		goto dQ
	}
dR:
	K = ay
	goto bi
dO:
	m.StepsLeft = a - 1
	d2 = Fn10027(m, 25305172, 9)
	b = m.M
	a = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		e = J
		f = 14
		goto a
	}
	ay = d2
	goto dP
dQ:
	*(*int32)(unsafe.Add(b, _consts[49])) = ay
	goto dR
bj:
	if K&1 == 0 {
		m.StepsLeft = a - 1
		d6 = Fn10035(m, K)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return d6
	}
	m.StepsLeft = a
	return K<<8 | 14
bl:
	d8 = *(*int32)(unsafe.Add(b, _consts[50]))
	L = d8
	goto bm
bn:
	bi = d9
	goto bo
bp:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 15) != 0 {
		goto dS
	}
	az = L
dT:
	ed = m.G1
	if ed == 0 {
		goto dU
	}
dV:
	N = az
	goto bq
dS:
	m.StepsLeft = a - 1
	eb = Fn10027(m, 25317520, 10)
	b = m.M
	a = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		e = L
		f = 15
		goto a
	}
	az = eb
	goto dT
dU:
	*(*int32)(unsafe.Add(b, _consts[50])) = az
	goto dV
br:
	if N&1 == 0 {
		m.StepsLeft = a - 1
		ef = Fn10035(m, N)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return ef
	}
	m.StepsLeft = a
	return N<<8 | 14
bt:
	eh = *(*int32)(unsafe.Add(b, _consts[51]))
	O = eh
	goto bu
bv:
	bk = ei
	goto bw
bx:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 16) != 0 {
		goto dW
	}
	aA = O
dX:
	em = m.G1
	if em == 0 {
		goto dY
	}
dZ:
	P = aA
	goto by
dW:
	m.StepsLeft = a - 1
	ek = Fn10027(m, 25316794, 5)
	b = m.M
	a = m.StepsLeft
	el = m.G1
	if el == 1 {
		e = O
		f = 16
		goto a
	}
	aA = ek
	goto dX
dY:
	*(*int32)(unsafe.Add(b, _consts[51])) = aA
	goto dZ
bz:
	if P&1 == 0 {
		m.StepsLeft = a - 1
		eo = Fn10035(m, P)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return eo
	}
	m.StepsLeft = a
	return P<<8 | 14
bB:
	eq = *(*int32)(unsafe.Add(b, _consts[52]))
	Q = eq
	goto bC
bD:
	bm = er
	goto bE
bF:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 17) != 0 {
		goto d0
	}
	aB = Q
d1:
	ev = m.G1
	if ev == 0 {
		goto d2
	}
d3:
	R = aB
	goto bG
d0:
	m.StepsLeft = a - 1
	et = Fn10027(m, 25320065, 6)
	b = m.M
	a = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = Q
		f = 17
		goto a
	}
	aB = et
	goto d1
d2:
	*(*int32)(unsafe.Add(b, _consts[52])) = aB
	goto d3
bH:
	if R&1 == 0 {
		m.StepsLeft = a - 1
		ex = Fn10035(m, R)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return ex
	}
	m.StepsLeft = a
	return R<<8 | 14
bJ:
	ez = *(*int32)(unsafe.Add(b, _consts[53]))
	S = ez
	goto bK
bL:
	bo = eA
	goto bM
bN:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 18) != 0 {
		goto d4
	}
	aC = S
d5:
	eE = m.G1
	if eE == 0 {
		goto d6
	}
d7:
	T = aC
	goto bO
d4:
	m.StepsLeft = a - 1
	eC = Fn10027(m, 25320434, 7)
	b = m.M
	a = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		e = S
		f = 18
		goto a
	}
	aC = eC
	goto d5
d6:
	*(*int32)(unsafe.Add(b, _consts[53])) = aC
	goto d7
bP:
	if T&1 == 0 {
		m.StepsLeft = a - 1
		eG = Fn10035(m, T)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return eG
	}
	m.StepsLeft = a
	return T<<8 | 14
bR:
	eI = *(*int32)(unsafe.Add(b, _consts[54]))
	U = eI
	goto bS
bT:
	bq = eJ
	goto bU
bV:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 19) != 0 {
		goto d8
	}
	aD = U
d9:
	eN = m.G1
	if eN == 0 {
		goto ea
	}
eb:
	V = aD
	goto bW
d8:
	m.StepsLeft = a - 1
	eL = Fn10027(m, 25316417, 8)
	b = m.M
	a = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		e = U
		f = 19
		goto a
	}
	aD = eL
	goto d9
ea:
	*(*int32)(unsafe.Add(b, _consts[54])) = aD
	goto eb
bX:
	if V&1 == 0 {
		m.StepsLeft = a - 1
		eP = Fn10035(m, V)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return eP
	}
	m.StepsLeft = a
	return V<<8 | 14
bZ:
	eR = *(*int32)(unsafe.Add(b, _consts[55]))
	W = eR
	goto b0
b1:
	bs = eS
	goto b2
b3:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 20) != 0 {
		goto ec
	}
	aE = W
ed:
	eW = m.G1
	if eW == 0 {
		goto ee
	}
ef:
	X = aE
	goto b4
ec:
	m.StepsLeft = a - 1
	eU = Fn10027(m, 25316187, 8)
	b = m.M
	a = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		e = W
		f = 20
		goto a
	}
	aE = eU
	goto ed
ee:
	*(*int32)(unsafe.Add(b, _consts[55])) = aE
	goto ef
b5:
	if X&1 == 0 {
		m.StepsLeft = a - 1
		eY = Fn10035(m, X)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return eY
	}
	m.StepsLeft = a
	return X<<8 | 14
b7:
	e0 = *(*int32)(unsafe.Add(b, _consts[56]))
	Y = e0
	goto b8
b9:
	bu = e1
	goto ca
cb:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 21) != 0 {
		goto eg
	}
	aF = Y
eh:
	e5 = m.G1
	if e5 == 0 {
		goto ei
	}
ej:
	Z = aF
	goto cc
eg:
	m.StepsLeft = a - 1
	e3 = Fn10027(m, 25313673, 7)
	b = m.M
	a = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		e = Y
		f = 21
		goto a
	}
	aF = e3
	goto eh
ei:
	*(*int32)(unsafe.Add(b, _consts[56])) = aF
	goto ej
cd:
	if Z&1 == 0 {
		m.StepsLeft = a - 1
		e7 = Fn10035(m, Z)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return e7
	}
	m.StepsLeft = a
	return Z<<8 | 14
cf:
	e9 = *(*int32)(unsafe.Add(b, _consts[57]))
	aa = e9
	goto cg
ch:
	bw = fa
	goto ci
cj:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 22) != 0 {
		goto ek
	}
	aG = aa
el:
	fe = m.G1
	if fe == 0 {
		goto em
	}
en:
	ab = aG
	goto ck
ek:
	m.StepsLeft = a - 1
	fc = Fn10027(m, 25319544, 7)
	b = m.M
	a = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = aa
		f = 22
		goto a
	}
	aG = fc
	goto el
em:
	*(*int32)(unsafe.Add(b, _consts[57])) = aG
	goto en
cl:
	if ab&1 == 0 {
		m.StepsLeft = a - 1
		fg = Fn10035(m, ab)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return fg
	}
	m.StepsLeft = a
	return ab<<8 | 14
cn:
	fi = *(*int32)(unsafe.Add(b, _consts[58]))
	ac = fi
	goto co
cp:
	by = fj
	goto cq
cr:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 23) != 0 {
		goto eo
	}
	aH = ac
ep:
	fn = m.G1
	if fn == 0 {
		goto eq
	}
er:
	ad = aH
	goto cs
eo:
	m.StepsLeft = a - 1
	fl = Fn10027(m, 25322261, 6)
	b = m.M
	a = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = ac
		f = 23
		goto a
	}
	aH = fl
	goto ep
eq:
	*(*int32)(unsafe.Add(b, _consts[58])) = aH
	goto er
ct:
	if ad&1 == 0 {
		m.StepsLeft = a - 1
		fp = Fn10035(m, ad)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return fp
	}
	m.StepsLeft = a
	return ad<<8 | 14
cv:
	fr = *(*int32)(unsafe.Add(b, _consts[59]))
	ae = fr
	goto cw
cx:
	bA = fs
	goto cy
cz:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 24) != 0 {
		goto es
	}
	aI = ae
et:
	fw = m.G1
	if fw == 0 {
		goto eu
	}
ev:
	af = aI
	goto cA
es:
	m.StepsLeft = a - 1
	fu = Fn10027(m, 25309185, 8)
	b = m.M
	a = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = ae
		f = 24
		goto a
	}
	aI = fu
	goto et
eu:
	*(*int32)(unsafe.Add(b, _consts[59])) = aI
	goto ev
cB:
	if af&1 == 0 {
		m.StepsLeft = a - 1
		fy = Fn10035(m, af)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return fy
	}
	m.StepsLeft = a
	return af<<8 | 14
cD:
	fA = *(*int32)(unsafe.Add(b, _consts[60]))
	ag = fA
	goto cE
cF:
	bC = fB
	goto cG
cH:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 25) != 0 {
		goto ew
	}
	aJ = ag
ex:
	fF = m.G1
	if fF == 0 {
		goto ey
	}
ez:
	ah = aJ
	goto cI
ew:
	m.StepsLeft = a - 1
	fD = Fn10027(m, 25321676, 8)
	b = m.M
	a = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		e = ag
		f = 25
		goto a
	}
	aJ = fD
	goto ex
ey:
	*(*int32)(unsafe.Add(b, _consts[60])) = aJ
	goto ez
cJ:
	if ah&1 == 0 {
		m.StepsLeft = a - 1
		fH = Fn10035(m, ah)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return fH
	}
	m.StepsLeft = a
	return ah<<8 | 14
cL:
	fJ = *(*int32)(unsafe.Add(b, _consts[61]))
	ai = fJ
	goto cM
cN:
	bE = fK
	goto cO
cP:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 26) != 0 {
		goto eA
	}
	aK = ai
eB:
	fO = m.G1
	if fO == 0 {
		goto eC
	}
eD:
	aj = aK
	goto cQ
eA:
	m.StepsLeft = a - 1
	fM = Fn10027(m, 25327330, 7)
	b = m.M
	a = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		e = ai
		f = 26
		goto a
	}
	aK = fM
	goto eB
eC:
	*(*int32)(unsafe.Add(b, _consts[61])) = aK
	goto eD
cR:
	if aj&1 == 0 {
		m.StepsLeft = a - 1
		fQ = Fn10035(m, aj)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return fQ
	}
	m.StepsLeft = a
	return aj<<8 | 14
cT:
	bG = 1
	m.StepsLeft = a
	return bF<<(uint(bG)%32) | bG
}
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ec, ed, ee, ef, eg, A, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, f, x, y, z, F, g, cg, ch, bp, ci int32
	var cj, bq, ck, br, cl, ew, ex, ey, ez, eA, eB, eC, i, eD, eE, aw int32
	var eF, bs, G, cm, B, ax, bt, L, cn, eG, bu, ay, eH, co, az, aA int32
	var aj, bv, cp, cq, cr, eI, cs, aB, bw, bx, by, eJ, bz, aC, eK, ct int32
	var aD, bA, aE, aF, eL, aG, bB, cu, eM, cv, ab, ac, ad, ae, cw, eN int32
	var eO, bC, aH, aI, bD, bE, c, bF, N, ak, bG, eP, cx, eQ, eR, h int32
	var eS, bH, eT, cy, cz, bI, cA, eU, cB, cC, eV, eW, cD, aJ, aK, bJ int32
	var bK, eX, eY, cE, eZ, d, e0, e1, cF, cG, bL, cH, e2, e3, aL, cI int32
	var e4, e5, cJ, aM, bM, S, e6, e7, e8, e, e9, cK, fa, cL, cM, cN int32
	var fb, fc, cO, aN, aO, fd, aP, fe, cP, ff, fg, T, fh, cQ, cR, fi int32
	var cS, cT, cU, aQ, D, aR, fj, fk, cV, cW, cX, cY, fl, cZ, c0, fm int32
	var c1, aS, aT, aU, fn, al, fo, fp, fq, c2, fr, c3, U, V, W, fs int32
	var c4, ft, fu, fv, fw, fx, c5, fy, fz, c6, aV, fA, c7, fB, fC, am int32
	var fD, bN, bO, c8, c9, aW, aX, aY, fE, aZ, da, bP, db, fF, dc, dd int32
	var a0, bQ, E, a1, fG, fH, fI, a2, a3, fJ, de, fK, fL, a4, fM, bR int32
	var df, dg, dh, di, a5, P, fN, dj, dk, a6, X, O, fO, fP, fQ, a7 int32
	var a8, fR, dl, fS, fT, an, fU, bS, dm, dn, do, dp, af, a9, fV, fW int32
	var ao, ap, fX, fY, fZ, dq, f0, f1, f2, f3, f4, bT, f5, f6, f7, ba int32
	var bU, dr, f8, f9, ga, gb, gc, gd, ge, ds, gf, gg, bV, gh, dt, du int32
	var gi, gj, dv, gk, gl, gm, gn, gp, gq, gr, bW, gs, gt, gu, dw, gv int32
	var bb, gw, dx, gx, gy, aq, ar, gz, gA, gB, bc, gC, gD, gE, bd, gF int32
	var dy, gG, dz, gH, gI, dA, gJ, ag, dB, gK, dC, gL, bX, dD, dE, gM int32
	var gN, be, bf, bg, bh, bi, bY, gO, gP, gQ, Y, gR, gS, bj, gT, bZ int32
	var gU, dF, b0, b1, dG, gV, as, gW, gX, bk, gY, gZ, g0, b2, at, g1 int32
	var g2, dH, Q, Z, dI, aa, dJ, bl, dK, dL, J, dM, g3, dN, dO, dP int32
	var dQ, dR, b3, b4, b5, R, g4, g5, g6, H, g7, b6, b7, g8, dS, g9 int32
	var ha, dT, hb, dU, dV, hc, dW, b8, hd, he, b9, ah, dX, hf, dY, dZ int32
	var hg, ca, d0, hh, cb, bm, cc, hi, hj, hk, hl, hm, hn, ho, hp, bn int32
	var hq, hr, hs, ht, hu, hv, hw, hx, d1, d2, hy, hz, d3, hA, hB, hC int32
	var hD, hE, hF, d4, hG, hH, hI, hJ, hK, d5, hL, K, hM, hN, cd, ce int32
	var hO, hP, au, av, hQ, hR, hS, bo, ai, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, d6, d7, h2, h3, d8, cf, h4, h5, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, h6, h7, h8, h9, ia, ib, C, ic, id int32
	var ie int32
	var d9, ea, eb int64
	_, _ = eL, hZ
	I = 0
	ec = m.G1
	if ec == 2 {
		goto o
	}
	f = l0
	x = l1
	y = l2
	z = l3
	F = l4
	g = l5
	cg = I
	ch = I
	bp = I
	ci = I
	cj = I
	bq = I
	ck = I
	br = I
	cl = I
p:
	ew = m.G1
	if ew == 2 {
		goto q
	}
	i = I
r:
	eD = m.G1
	if eD == 0 {
		goto s
	}
	aH = cg
	aI = ch
	bD = bp
	bE = ci
	c = cj
	bF = bq
	N = ck
	ak = br
	bG = cl
t:
	eP = m.G1
	cx = 0
	if base.B2i32(eP == cx)|base.B2i32(i == cx) != 0 {
		goto u
	}
	h = bE
v:
	eS = m.G1
	if eS == 0 {
		goto w
	}
	aJ = aH
	aK = aI
	bJ = bD
	bK = bF
x:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	d = aK
z:
	e0 = m.G1
	if e0 == 0 {
		goto A
	}
	aM = aJ
	bM = bJ
	S = bK
B:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	e = ak
D:
	e9 = m.G1
	if e9 == 0 {
		goto E
	}
	aN = aM
	aO = bM
F:
	fd = m.G1
	if fd == 0 {
		goto G
	}
	aP = aO
H:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	cS = aP
	cT = S
	cU = N
L:
	aQ = cS
	D = cT
	aR = cU
f:
	fj = m.G1
	if fj == 0 {
		goto M
	}
	aS = aN
	aT = aQ
	aU = aR
N:
	fn = m.G1
	if fn == 0 {
		goto O
	}
	al = aS
P:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	fq = m.G1
	if fq == 0 {
		aW = al
		aX = aT
		aY = aU
		goto g
	}
	c2 = al
S:
	fr = m.G1
	if fr == 0 {
		goto T
	}
	U = c2
	V = aT
	W = aU
U:
	fs = m.G1
	if V != 0 {
		goto V
	}
	c4 = 1
W:
	if c4 != 0 {
		goto X
	}
Y:
	fw = m.G1
	if fw == 0 {
		goto Z
	}
	aV = U
aa:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(i == 6) != 0 {
		goto ab
	}
	am = aV
ac:
	fD = m.G1
	if fD == 0 {
		goto ad
	}
	c8 = V
	c9 = W
ae:
	aW = am
	aX = c8
	aY = c9
g:
	fE = m.G1
	if fE == 0 {
		goto af
	}
	a0 = F
	bQ = aW
	E = aX
	a1 = aY
ag:
	fG = m.G1
	if fG == 0 {
		goto ah
	}
	a2 = a0
	a3 = bQ
ai:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
	a4 = a3
ak:
	fM = m.G1
	if fM == 0 {
		goto al
	}
	dg = a2
	dh = a1
am:
	di = dg
	a5 = a4
	P = dh
an:
	fN = m.G1
	if fN == 0 {
		goto ao
	}
	a6 = z
	X = di
	O = a5
ap:
	fO = m.G1
	if fO == 0 {
		goto aq
	}
	a7 = y
	a8 = a6
ar:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 8) != 0 {
		goto as
	}
	an = D
at:
	fU = m.G1
	if fU == 0 {
		goto au
	}
	dn = a7
	do = a8
av:
	dp = dn
	af = do
	a9 = an
aw:
	fV = m.G1
	if fV == 0 {
		goto ax
	}
	ao = x
	ap = dp
ay:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(i == 9) != 0 {
		goto az
	}
aA:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(i == 10) != 0 {
		goto aB
	}
	bb = ao
aC:
	gw = m.G1
	if gw == 0 {
		goto aD
	}
	aq = ap
	ar = a9
aE:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(i == 11) != 0 {
		goto aF
	}
	bc = bb
aG:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(i == 12) != 0 {
		goto aH
	}
	bd = bc
aI:
	gF = m.G1
	if gF == 0 {
		goto aJ
	}
	be = aq
	bf = af
	bg = X
	bh = g
	bi = O
	bY = ar
aK:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(i == 13) != 0 {
		goto aL
	}
	Y = bf
aM:
	gR = m.G1
	if gR == 0 {
		goto aN
	}
	b2 = bd
	at = bi
aO:
	g1 = m.G1
	if g1 == 0 {
		goto aP
	}
	Q = b2
	Z = be
	dI = h
	aa = P
aQ:
	dJ = bg
	bl = bh
	dK = at
	dL = d
	J = dI
	dM = bY
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = m.G1
	if g3 == 0 {
		goto aS
	}
	b3 = dJ
	b4 = dK
	b5 = dL
	R = dM
aT:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(i == 14) != 0 {
		goto aU
	}
	H = b5
aV:
	g7 = m.G1
	if g7 == 0 {
		goto aW
	}
	b9 = b3
	ah = bl
	dX = b4
aX:
	hf = m.G1
	if hf == 0 {
		goto aY
	}
	bm = b9
	cc = dX
aZ:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(i == 15) != 0 {
		goto a0
	}
	K = cc
a1:
	hM = m.G1
	if hM == 0 {
		goto a2
	}
	ce = bm
a3:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(i == 16) != 0 {
		goto a4
	}
a5:
	au = ce
	av = K
c:
	hQ = m.G1
	if hQ == 0 {
		goto a6
	}
	bo = au
	ai = av
a7:
	hT = m.G1
	if hT == 0 {
		goto a8
	}
a9:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(i == 17) != 0 {
		goto ba
	}
d:
	hX = m.G1
	if hX == 0 {
		goto bb
	}
bc:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(i == 18) != 0 {
		goto bd
	}
be:
	h1 = m.G1
	if h1 == 0 {
		goto bf
	}
bg:
	h2 = m.G1
	if h2 == 0 {
		goto bh
	}
	d8 = ai
bi:
	cf = d8
j:
	h4 = m.G1
	if h4 == 0 {
		goto bj
	}
bk:
	m.StepsLeft = b
	return
o:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 60
	eg = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	ei = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(A)+16))
	el = *(*int32)(unsafe.Add(a, uint32(A)+20))
	em = *(*int32)(unsafe.Add(a, uint32(A)+24))
	en = *(*int32)(unsafe.Add(a, uint32(A)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(A)+36))
	eq = *(*int32)(unsafe.Add(a, uint32(A)+40))
	er = *(*int32)(unsafe.Add(a, uint32(A)+44))
	es = *(*int32)(unsafe.Add(a, uint32(A)+48))
	et = *(*int32)(unsafe.Add(a, uint32(A)+52))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+56))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f = eh
	x = ev
	y = ei
	z = ej
	F = ek
	g = el
	cg = em
	ch = en
	bp = eo
	ci = ep
	cj = eq
	bq = er
	ck = es
	br = et
	cl = eu
	goto p
a:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = w
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = bG
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 60
	m.StepsLeft = b
	return
q:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	i = eC
	goto r
s:
	eE = m.G0
	aw = eE - 192
	m.G0 = aw
	eF = *(*int32)(unsafe.Add(a, uint32(x+36)))
	bs = *(*int32)(unsafe.Add(a, uint32(eF+24)))
	if bs != 0 {
		goto bl
	}
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = bp
	ac = bq
	ad = br
	ae = eI
b:
	cw = 0
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if eN&16 != 0 {
		goto bm
	}
	bC = cw
bn:
	aH = bC + 44
	aI = cw
	bD = ab
	bE = bC
	c = aw
	bF = ac
	N = bs
	ak = ad
	bG = ae
	goto t
h:
	aC = aw + 24
	eK = *(*int32)(unsafe.Add(a, uint32(ax)))
	ct = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	aD = 0
	bA = eK - 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(uint32(bA-aD)>>1) + aD
	aF = *(*int32)(unsafe.Add(a, uint32(ct+aE<<2)))
	if B == aF {
		goto bp
	}
	eL = base.B2i32(uint32(aF) < uint32(B))
	if uint32(aF) < uint32(B) {
		goto bq
	}
	aG = aD
br:
	if uint32(aF) < uint32(B) {
		goto bs
	}
	bB = aE - 1
bt:
	if uint32(aG) <= uint32(bB) {
		aD = aG
		bA = bB
		goto bo
	}
	cu = aG - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cu + G
	eM = *(*int32)(unsafe.Add(a, uint32(ct+cu<<2)))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = B - eM
bu:
	cv = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	*(*int32)(unsafe.Add(a, uint32(g+112))) = cv - G
	ab = G
	ac = B
	ad = bz
	ae = cv
	goto b
bv:
	cs = L - 8
	if uint32(L) < uint32(cs) {
		goto bw
	}
	aB = cs
bx:
	bw = L
	bx = cn - 4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bw) <= uint32(aB) {
		bz = aB
		goto h
	}
	by = bw - 1
	eJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(B) < uint32(eJ) {
		bw = by
		bx = bx - 4
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g+112))) = by
	ab = G
	ac = B
	ad = aB
	ae = by + G
	goto b
bl:
	G = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	cm = 8
	B = *(*int32)(unsafe.Add(a, uint32(bs+cm)))
	ax = *(*int32)(unsafe.Add(a, uint32(g+60)))
	bt = *(*int32)(unsafe.Add(a, uint32(ax+cm)))
	L = *(*int32)(unsafe.Add(a, uint32(g+112)))
	cn = bt + L<<2
	eG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(B) < uint32(eG) {
		goto bv
	}
	bu = L + 1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(bu) < uint32(ay) {
		goto bz
	}
bA:
	ab = G
	ac = B
	ad = ay
	ae = L + G
	goto b
bB:
	co = L + 9
	if uint32(co) < uint32(ay) {
		goto bC
	}
	az = ay
bD:
	if uint32(az) <= uint32(bu) {
		bz = az
		goto h
	}
	aA = az - 1
	aj = L
	bv = L<<2 + bt + 4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(B) < uint32(cp) {
		goto bF
	}
	if cp == B {
		goto bG
	}
	cr = aj + 1
	if aA != cr {
		aj = cr
		bv = bv + 4
		goto bE
	}
	bz = aA
	goto h
bz:
	eH = *(*int32)(unsafe.Add(a, uint32(bu<<2+bt)))
	if uint32(eH) <= uint32(B) {
		goto bB
	}
	goto bA
bC:
	az = co
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = aj
	ab = G
	ac = B
	ad = aA
	ae = aj + G
	goto b
bG:
	cq = aj + 1
	*(*int32)(unsafe.Add(a, uint32(g+112))) = cq
	ab = G
	ac = B
	ad = aA
	ae = cq + G
	goto b
bw:
	aB = 0
	goto bx
bp:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = G + aE
	goto bu
bq:
	aG = aE + 1
	goto br
bs:
	bB = bA
	goto bt
bm:
	eO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bC = eO
	goto bn
u:
	m.StepsLeft = b - 1
	eQ = Fn6814(m, aH, 36)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = x
		k = y
		l = z
		n = F
		o = g
		p = aH
		q = aI
		r = bD
		s = bE
		t = bF
		u = N
		v = ak
		w = 0
		goto a
	}
	h = eQ
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	bH = f + 8
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	cy = eT + 68
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz + 1
	d9 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h+24))) = d9
	bI = 16
	*(*int64)(unsafe.Add(a, uint32(h+bI))) = d9
	*(*int32)(unsafe.Add(a, uint32(h+12))) = cz
	cA = h + 32
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	cB = eU & 192
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	eV = base.B2i32(cC&bI == 0)
	if cC&bI == 0 {
		goto bH
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bH)))
	cD = eW
bI:
	aJ = bH
	aK = cD + 44
	bJ = cB
	bK = eV
	goto x
bH:
	cD = aI
	goto bI
y:
	m.StepsLeft = b - 1
	eY = Fn6814(m, aK, 36)
	a = m.M
	b = m.StepsLeft
	cE = 1
	eZ = m.G1
	if eZ == cE {
		j = x
		k = y
		l = z
		n = F
		o = g
		p = aJ
		q = aK
		r = bJ
		s = h
		t = bK
		u = N
		v = ak
		w = cE
		goto a
	}
	d = eY
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cF = e1 + 68
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG + 1
	ea = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ea
	bL = 16
	*(*int64)(unsafe.Add(a, uint32(d+bL))) = ea
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cG
	cH = d + 32
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	e3 = e2 & 192
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(e3)
	aL = 0
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	e4 = base.B2i32(cI&bL == aL)
	if cI&bL == aL {
		goto bJ
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cJ = e5
bK:
	aM = cJ + 44
	bM = e4
	S = aL
	goto B
bJ:
	cJ = aL
	goto bK
C:
	m.StepsLeft = b - 1
	e7 = Fn6814(m, aM, 36)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		j = x
		k = y
		l = z
		n = F
		o = g
		p = aM
		q = d
		r = bM
		s = h
		t = S
		u = N
		v = ak
		w = 2
		goto a
	}
	e = e7
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cK = f + 8
	fa = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = fa + 68
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM + 1
	eb = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = eb
	*(*int64)(unsafe.Add(a, uint32(e+16))) = eb
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cM
	cN = e + 32
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	fc = fb & 192
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(fc)
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = c + 144
	aN = cK
	aO = base.B2i32(N == cO)
	goto F
G:
	if aO != 0 {
		aQ = aO
		D = S
		aR = N
		goto f
	}
	aP = c + 144
	goto H
I:
	cP = 1
	m.StepsLeft = b - 1
	Fn6858(m, f, N, aP, cP, g)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == cP {
		j = x
		k = y
		l = z
		n = F
		o = g
		p = aN
		q = d
		r = aP
		s = h
		t = S
		u = N
		v = e
		w = 3
		goto a
	}
	goto J
K:
	T = *(*int32)(unsafe.Add(a, uint32(c)+156))
	fh = base.B2i32(T == 0)
	if T == 0 {
		aQ = fh
		D = S
		aR = T
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	cR = base.B2i32(cQ != 2)
	if cQ != 2 {
		aQ = cR
		D = S
		aR = T
		goto f
	}
	fi = *(*int32)(unsafe.Add(a, uint32(T+12)))
	cS = cR
	cT = base.B2i32(fi == 10)
	cU = T
	goto L
M:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)))
	cV = z + 12
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = h
	*(*int32)(unsafe.Add(a, uint32(h+8))) = cW
	*(*int32)(unsafe.Add(a, uint32(cW+4))) = h
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = h
	cY = 36
	fl = *(*int32)(unsafe.Add(a, uint32(x+cY)))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = fl
	cZ = fk + cY
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c0
	fm = *(*int32)(unsafe.Add(a, uint32(x+28)))
	c1 = c + 180
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c1
	aS = base.B2i32(fm == cX)
	aT = c1
	aU = c0
	goto N
O:
	if aS != 0 {
		c2 = aS
		goto S
	}
	al = F | D
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6866(m, f, x, y, z, al, g)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		j = x
		k = y
		l = z
		n = F
		o = g
		p = al
		q = d
		r = aT
		s = h
		t = D
		u = aU
		v = e
		w = 4
		goto a
	}
	goto R
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(x+24)))
	U = F | D
	V = base.B2i32(c3 == 0)
	W = c3
	goto U
V:
	c4 = fs
	goto W
X:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(i == 5) != 0 {
		goto bL
	}
bM:
	fv = m.G1
	if fv == 0 {
		aW = U
		aX = V
		aY = W
		goto g
	}
	goto Y
bL:
	m.StepsLeft = b - 1
	Fn6858(m, f, W, z, U, g)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		j = x
		k = y
		l = z
		n = F
		o = g
		p = U
		q = d
		r = V
		s = h
		t = D
		u = W
		v = e
		w = 5
		goto a
	}
	goto bM
Z:
	if U != 0 {
		aW = U
		aX = V
		aY = W
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(fx - -64)))
	if c5 != 0 {
		goto bN
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+36)))
	c6 = fz
bO:
	aV = c6
	goto aa
bN:
	c6 = c5
	goto bO
ab:
	c7 = 0
	m.StepsLeft = b - 1
	fB = Fn6810(m, f, aV, -1, 14, c7, c7)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		j = x
		k = y
		l = z
		n = F
		o = g
		p = aV
		q = d
		r = V
		s = h
		t = D
		u = W
		v = e
		w = 6
		goto a
	}
	am = fB
	goto ac
ad:
	bN = z + 12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = bO
	*(*int32)(unsafe.Add(a, uint32(bN))) = am
	*(*int32)(unsafe.Add(a, uint32(bO+4))) = am
	c8 = bO
	c9 = bN
	goto ae
af:
	aZ = z + 12
	da = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(da+4))) = d
	*(*int32)(unsafe.Add(a, uint32(d+8))) = da
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d
	bP = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if bP != 0 {
		goto bP
	}
	dc = d
bQ:
	dd = 1
	a0 = base.B2i32(D&(F^dd) != dd)
	bQ = dc
	E = bP
	a1 = aZ
	goto ag
bP:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bP
	db = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = db
	fF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(fF+8))) = d
	dc = db
	goto bQ
ah:
	if a0 != 0 {
		di = a0
		a5 = bQ
		P = a1
		goto an
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = fI
	a3 = fH
	goto ai
aj:
	de = 0
	m.StepsLeft = b - 1
	fK = Fn6810(m, f, a2, a3, 14, de, de)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		j = x
		k = y
		l = z
		n = a2
		o = g
		p = a3
		q = d
		r = E
		s = h
		t = D
		u = a1
		v = e
		w = 7
		goto a
	}
	a4 = fK
	goto ak
al:
	bR = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = bR
	df = bR + 4
	*(*int32)(unsafe.Add(a, uint32(df))) = a4
	dg = df
	dh = bR
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = e
	dj = e + 8
	*(*int32)(unsafe.Add(a, uint32(dj))) = a5
	dk = z + 12
	*(*int32)(unsafe.Add(a, uint32(dk))) = e
	a6 = base.B2i32(D == 0)
	X = dj
	O = dk
	goto ap
aq:
	if a6 != 0 {
		dp = y
		af = a6
		a9 = D
		goto aw
	}
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	fQ = *(*int32)(unsafe.Add(a, uint32(y+4)))
	a7 = fQ
	a8 = fP
	goto ar
as:
	dl = 0
	m.StepsLeft = b - 1
	fS = Fn6810(m, f, a8, a7, 9, dl, dl)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		j = x
		k = a7
		l = a8
		n = X
		o = g
		p = O
		q = d
		r = E
		s = h
		t = D
		u = P
		v = e
		w = 8
		goto a
	}
	an = fS
	goto at
au:
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = bS
	*(*int32)(unsafe.Add(a, uint32(O))) = an
	dm = bS + 4
	*(*int32)(unsafe.Add(a, uint32(dm))) = an
	dn = dm
	do = bS
	goto av
ax:
	fW = *(*int32)(unsafe.Add(a, uint32(x+36)))
	ao = fW
	ap = c + 24
	goto ay
az:
	m.StepsLeft = b - 1
	Fn6855(m, ao, ap, g)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = ao
		k = ap
		l = af
		n = X
		o = g
		p = O
		q = d
		r = E
		s = h
		t = a9
		u = P
		v = e
		w = 9
		goto a
	}
	goto aA
aB:
	dq = 0
	f0 = m.G1
	if f0 == 2 {
		goto bR
	}
	ba = 25378615
	bU = 10
	dr = dq
bS:
	f8 = m.G1
	if f8 == 2 {
		goto bT
	}
	ds = dq
bU:
	gf = m.G1
	if gf == 0 {
		goto bV
	}
	bV = dr
bW:
	gh = m.G1
	dt = 0
	if base.B2i32(gh == dt)|base.B2i32(ds == dt) != 0 {
		goto bX
	}
	dv = ba
bY:
	gk = m.G1
	if gk == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gv = m.G1
	if gv == 1 {
		j = ao
		k = ap
		l = af
		n = X
		o = g
		p = O
		q = d
		r = E
		s = h
		t = a9
		u = P
		v = e
		w = 10
		goto a
	}
	bb = dw
	goto aC
bR:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 12
	f4 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ba = f5
	bU = f6
	dr = f7
	goto bS
b0:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = du
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ba
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bV
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	dw = 0
	goto k
bT:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	ds = ge
	goto bU
bV:
	gg = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = gg
	goto bW
bX:
	du = 0
	m.StepsLeft = b - 1
	gi = Fn9585(m, bV, ba, bU, du)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto b0
	}
	dv = gi
	goto bY
bZ:
	dw = dv
	goto k
aD:
	dx = f + 4
	gx = *(*int32)(unsafe.Add(a, uint32(dx)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+32)))
	aq = gy
	ar = dx
	goto aE
aF:
	m.StepsLeft = b - 1
	gA = Fn9693(m, bb, aq)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		j = bb
		k = aq
		l = af
		n = X
		o = g
		p = O
		q = d
		r = E
		s = h
		t = ar
		u = P
		v = e
		w = 11
		goto a
	}
	bc = gA
	goto aG
aH:
	m.StepsLeft = b - 1
	gD = Fn9553(m, bc)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		j = bc
		k = aq
		l = af
		n = X
		o = g
		p = O
		q = d
		r = E
		s = h
		t = ar
		u = P
		v = e
		w = 12
		goto a
	}
	bd = gD
	goto aI
aJ:
	dy = f + 8
	gG = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(gG+76)))
	gH = *(*int32)(unsafe.Add(a, uint32(ar)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+28)))
	dA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dA+84))))
	if gJ&64 != 0 {
		bX = 2
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(dA+28)))
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ag == 0 {
		goto m
	}
	if ag&3 != 0 {
		goto m
	}
	if dB&31 == 5 {
		bX = ag
		goto l
	}
m:
	if dB&8192 != 0 {
		goto b1
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ag+20)))
	dC = gK
b2:
	gL = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	bX = gL
l:
	dD = dz + 1
	if dz != 0 {
		goto b3
	}
	dE = 0
b4:
	gM = *(*int32)(unsafe.Add(a, uint32(dy)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM+100)))
	be = c + 24
	bf = gI
	bg = bX
	bh = gN
	bi = dE
	bY = dD
	goto aK
b1:
	dC = ag + 12
	goto b2
b3:
	dE = dD
	goto b4
aL:
	m.StepsLeft = b - 1
	gP = Fn7181(m, be, bd, bf, bg, bG, f, bi, 5, bh)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		j = bd
		k = be
		l = bf
		n = bg
		o = bh
		p = bi
		q = d
		r = E
		s = h
		t = bY
		u = P
		v = e
		w = 13
		goto a
	}
	Y = gP
	goto aM
aN:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if gS == 1 {
		goto b5
	}
b6:
	gZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	g0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b2 = base.B2i32(d == g0)
	at = gZ
	goto aO
b5:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	gT = m.G0
	bZ = gT - 16
	m.G0 = bZ
	if bj == 0 {
		goto i
	}
	gU = *(*int32)(unsafe.Add(a, _consts[62]))
	if gU != 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn12770(m, bj)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = bZ + 16
	goto b6
b7:
	dF = *(*int32)(unsafe.Add(a, _consts[63]))
	if dF == 0 {
		goto b8
	}
	as = dF
b9:
	if as == 0 {
		bk = as
		goto e
	}
	gW = *(*int32)(unsafe.Add(a, _consts[64]))
	if gW != 0 {
		bk = as
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(as+328)))
	m.StepsLeft = b - 1
	Fn5763(m, gX, bj)
	a = m.M
	b = m.StepsLeft
	goto i
e:
	m.StepsLeft = b - 1
	gY = Fn5645(m, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, gY, bj)
	a = m.M
	b = m.StepsLeft
	goto i
b8:
	m.StepsLeft = b - 1
	b0 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = b0
	b1 = 0
	if b0 == b1 {
		bk = b1
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if dG == 0 {
		bk = b1
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(dG+12)))
	as = gV
	goto b9
aP:
	if b2 != 0 {
		cf = at
		goto j
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(at+36)))
	dH = *(*int32)(unsafe.Add(a, uint32(g2+8)))
	if dH == 0 {
		cf = at
		goto j
	}
	Q = f + 8
	Z = e | 1
	dI = dH
	aa = c + 16
	goto aQ
aS:
	dN = J + 4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dP | dQ
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	dR = dO | dQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR
	b3 = dR
	b4 = dP
	b5 = dO
	R = dN
	goto aT
aU:
	m.StepsLeft = b - 1
	g5 = Fn4028(m, 5, c)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		j = Q
		k = Z
		l = Y
		n = b3
		o = bl
		p = b4
		q = b5
		r = E
		s = J
		t = R
		u = aa
		v = e
		w = 14
		goto a
	}
	H = g5
	goto aV
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if b6 != 0 {
		goto ca
	}
	dT = bl
cb:
	hb = *(*int32)(unsafe.Add(a, uint32(R)))
	dU = 28
	dV = hb + dU
	hc = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(dV))) = hc + dW
	b8 = e + dU
	hd = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = hd + dW
	he = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	b9 = he & 16
	ah = dT
	dX = b8
	goto aX
ca:
	b7 = b6 + 28
	g8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = g8 + 1
	dS = b6 + 32
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	ha = g9 | 8
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(ha)
	dT = b7
	goto cb
aY:
	if b9 == 0 {
		goto cc
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	hh = base.B2i32(d0 != 2)
	if d0 != 2 {
		au = hh
		av = ca
		goto c
	}
	cb = ca
cd:
	bm = cb + 4
	cc = cb
	goto aZ
cc:
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, 4))
	hg = base.B2i32(dZ == 2)
	if dZ == 2 {
		cb = dY
		goto cd
	}
	au = hg
	av = dY
	goto c
a0:
	hj = m.G1
	if hj == 2 {
		goto ce
	}
	bn = 3
cf:
	hq = m.G1
	hr = m.G1
	if hr == 2 {
		goto cg
	}
	d1 = 0
ch:
	if base.B2i32(hq == 0)|base.B2i32(d1 == 0) != 0 {
		goto ci
	}
	d3 = bn
cj:
	hA = m.G1
	if hA == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hL = m.G1
	if hL == 1 {
		j = Q
		k = Z
		l = Y
		n = bm
		o = ah
		p = cc
		q = H
		r = E
		s = J
		t = R
		u = aa
		v = e
		w = 15
		goto a
	}
	K = d5
	goto a1
ce:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bn = hp
	goto cf
cl:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = d2
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	d4 = 4
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + d4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = bn
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + d4
	d5 = 0
	goto n
cg:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	d1 = hx
	goto ch
ci:
	d2 = 0
	m.StepsLeft = b - 1
	hy = Fn4026(m, d2, bn)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto cl
	}
	d3 = hy
	goto cj
ck:
	d5 = d3
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(bm))) = K
	hN = base.B2i32(K == 0)
	if K == 0 {
		au = hN
		av = K
		goto c
	}
	cd = K & 3
	if cd != 0 {
		au = cd
		av = K
		goto c
	}
	ce = cd
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5669(m, f, K)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		j = Q
		k = Z
		l = Y
		n = ce
		o = ah
		p = K
		q = H
		r = E
		s = J
		t = R
		u = aa
		v = e
		w = 16
		goto a
	}
	goto a5
a6:
	hR = *(*int32)(unsafe.Add(a, uint32(Q)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR+4)))
	bo = base.B2i32(H == 0)
	ai = hS
	goto a7
a8:
	if bo != 0 {
		goto d
	}
	if H&3 != 0 {
		goto d
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if hU&8 != 0 {
		goto d
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn10641(m, H)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		j = Q
		k = Z
		l = Y
		n = bo
		o = ah
		p = ai
		q = H
		r = E
		s = J
		t = R
		u = aa
		v = e
		w = 17
		goto a
	}
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 0
	goto bc
bd:
	m.StepsLeft = b - 1
	hZ = Fn4046(m, ai, H)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		j = Q
		k = Z
		l = Y
		n = bo
		o = ah
		p = ai
		q = H
		r = E
		s = J
		t = R
		u = aa
		v = e
		w = 18
		goto a
	}
	goto be
bf:
	d6 = J + 8
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if d7 != 0 {
		dJ = d6
		bl = ah
		dK = ai
		dL = H
		J = d7
		dM = R
		goto aR
	}
	goto bg
bh:
	h3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	d8 = h3
	goto bi
bj:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(cf+36))) = h5
	m.G0 = c + 192
	goto bk
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, dD, dE, dF, dG, dH, i, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, d, ar, R, D, h, H, j, F int32
	var g, n, b7, b8, b9, ca, a7, cb, cc, dZ, d0, d1, d2, d3, d4, d5 int32
	var o, d6, d7, cd, as, d8, d9, ea, ce, cf, eb, cg, a8, at, au, b int32
	var a9, ba, k, av, ec, ch, ed, ee, e, ef, bb, eg, ci, cj, ck, cl int32
	var eh, cm, ei, ej, bc, aw, bd, be, ax, ek, el, cn, em, f, en, eo int32
	var co, cp, bf, ep, eq, cq, cr, bg, ay, az, er, es, et, bh, cs, ct int32
	var eu, ev, cu, cv, ew, bi, aA, ex, cw, ey, L, bj, ez, aa, eA, bk int32
	var ab, eB, eC, bl, eD, cx, eE, cy, aB, ac, S, bm, eF, eG, eH, aC int32
	var eI, bn, T, U, p, q, eJ, bo, cz, cA, aD, ad, eK, ae, eL, eM int32
	var eN, bp, eO, eP, cB, cC, eQ, cD, eR, cE, cF, bq, aE, eS, cG, eT int32
	var eU, af, eV, cH, cI, cJ, br, bs, eW, eX, aF, eY, eZ, cK, aG, aH int32
	var e0, V, e1, e2, e3, ag, cL, e4, N, cM, e5, e6, r, aI, ah, I int32
	var cN, cO, bt, bu, e7, cP, bv, bw, ai, aj, cQ, e8, cR, cS, cT, aJ int32
	var bx, by, bz, cU, bA, cV, aK, e9, cW, aL, bB, aM, aN, fa, aO, bC int32
	var cX, fb, cY, fc, O, ak, W, bD, bE, fd, cZ, aP, aQ, aR, bF, bG int32
	var fe, ff, aS, al, am, aT, K, fg, fh, fi, bH, aU, bI, fj, fk, fl int32
	var E, fm, fn, c0, c1, c2, bJ, fo, c3, bK, bL, bM, fp, c4, fq, fr int32
	var P, fs, c5, aV, ft, bN, bO, bP, fu, c6, c7, fv, fw, an, fx, bQ int32
	var c8, c9, da, bR, bS, aW, aX, aY, fy, ao, fz, bT, bU, fA, fB, db int32
	var dc, dd, de, df, aZ, a0, a1, G, X, Q, Y, fC, fD, bV, fE, bW int32
	var bX, dg, dh, a2, Z, a3, a4, fF, ap, fG, fH, fI, bY, fJ, fK, di int32
	var fL, fM, dj, a5, fN, dk, fO, fP, aq, fQ, bZ, dl, dm, dn, b0, b1 int32
	var b2, fR, fS, b3, fT, fU, do, a6, fV, fW, dp, fX, fY, dq, dr, fZ int32
	var ds, b4, b5, b6, f0, dt, f1, f2, du, dv, dw, f3, f4, f5, dx, dy int32
	var s, t, u, v, w, x, y, z, A, B, C, f6, f7, f8, f9, ga int32
	var gb, l, gc, gd, ge int32
	var dz, dA, dB, gf, gg, dC, gh, gi int64
	_ = fa
	J = 0
	dD = m.G1
	if dD == 2 {
		goto n
	}
	d = l0
	ar = l1
	R = l2
	D = l3
	h = l4
	H = l5
	j = l6
	F = l7
	g = l8
	n = l9
	b7 = J
	b8 = J
	b9 = J
	ca = J
	a7 = J
	cb = J
	cc = J
o:
	dZ = m.G1
	if dZ == 2 {
		goto p
	}
	o = J
q:
	d6 = m.G1
	if d6 == 0 {
		goto r
	}
	at = ar
	au = b7
	b = b8
	a9 = b9
	ba = ca
	k = cb
	av = cc
s:
	ec = m.G1
	ch = 0
	if base.B2i32(ec == ch)|base.B2i32(o == ch) != 0 {
		goto t
	}
	e = ba
u:
	ef = m.G1
	if ef == 0 {
		goto v
	}
	aw = at
	bd = au
	be = a9
	ax = a7
w:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	f = aw
y:
	en = m.G1
	if en == 0 {
		goto z
	}
	bg = bd
	ay = be
	az = ax
A:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	et = m.G1
	if et == 0 {
		goto D
	}
	bi = bg
	aA = ay
E:
	ex = m.G1
	if ex == 0 {
		goto F
	}
	L = aA
	bj = az
G:
	ez = m.G1
	if ez == 0 {
		goto H
	}
	aB = D
	ac = bi
	S = L
	bm = bj
I:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	aC = bm
K:
	eI = m.G1
	if eI == 0 {
		goto L
	}
	T = aB
	U = ac
	p = S
	q = aC
b:
	eJ = m.G1
	if eJ == 0 {
		goto M
	}
	aD = T
	ad = U
N:
	eK = m.G1
	if eK == 0 {
		goto O
	}
	ae = aD
P:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
R:
	eN = m.G1
	if eN == 0 {
		br = ae
		bs = ad
		goto i
	}
	bp = ae
S:
	eO = m.G1
	if eO == 0 {
		goto T
	}
	bq = bp
	aE = ad
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	af = aE
W:
	eV = m.G1
	if eV == 0 {
		goto X
	}
	cJ = bq
Y:
	br = cJ
	bs = af
i:
	eW = m.G1
	if eW == 0 {
		goto Z
	}
	aF = br
aa:
	eY = m.G1
	if eY == 0 {
		goto ab
	}
	aG = aF
	aH = bs
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	aP = aG
	aQ = h
	aR = j
	bF = aH
	bG = p
ae:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(o == 6) != 0 {
		goto af
	}
ag:
	aS = aP
	al = aQ
	am = aR
	aT = bF
	K = bG
e:
	fg = m.G1
	if fg == 0 {
		goto ah
	}
	aU = aS
	bI = aT
ai:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(o == 7) != 0 {
		goto aj
	}
	E = bI
ak:
	fm = m.G1
	if fm == 0 {
		goto al
	}
	bK = aU
	bL = al
	bM = am
am:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(o == 8) != 0 {
		goto an
	}
	P = bL
ao:
	fs = m.G1
	if fs == 0 {
		goto ap
	}
	bO = bK
	bP = bM
aq:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(o == 9) != 0 {
		goto ar
	}
	an = P
as:
	fx = m.G1
	if fx == 0 {
		goto at
	}
	c9 = bO
	da = bP
au:
	bR = c9
	bS = an
	aW = da
	aX = E
	aY = K
j:
	fy = m.G1
	if fy == 0 {
		goto av
	}
	dc = bR
	dd = bS
	de = aW
	df = k
aw:
	aZ = dc
	a0 = dd
	a1 = de
	G = aX
	X = aY
	Q = q
	Y = df
f:
	fC = m.G1
	if fC == 0 {
		goto ax
	}
	bV = aZ
ay:
	fE = m.G1
	if fE == 0 {
		goto az
	}
	a2 = f
	Z = bV
	a3 = a0
	a4 = a1
aA:
	fF = m.G1
	if fF == 0 {
		goto aB
	}
	ap = a2
aC:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(o == 10) != 0 {
		goto aD
	}
aE:
	fI = m.G1
	if fI == 0 {
		b0 = ap
		b1 = Z
		b2 = g
		goto k
	}
	bY = ap
aF:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	a5 = bY
aH:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(o == 11) != 0 {
		goto aI
	}
	aq = a5
aJ:
	fQ = m.G1
	if fQ == 0 {
		goto aK
	}
	dm = Z
	dn = g
aL:
	b0 = aq
	b1 = dm
	b2 = dn
k:
	fR = m.G1
	if fR == 0 {
		goto aM
	}
	b3 = b0
aN:
	fT = m.G1
	if fT == 0 {
		goto aO
	}
	b4 = b3
	b5 = b1
	b6 = a3
aP:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(o == 12) != 0 {
		goto aQ
	}
c:
	f2 = m.G1
	if f2 == 0 {
		goto aR
	}
g:
	f5 = m.G1
	if f5 == 0 {
		goto aS
	}
aT:
	m.StepsLeft = c
	return
n:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 68
	dH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+44))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+52))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dI
	ar = dY
	R = dJ
	D = dK
	h = dL
	H = dM
	j = dN
	F = dO
	g = dP
	n = dQ
	b7 = dR
	b8 = dS
	b9 = dT
	ca = dU
	a7 = dV
	cb = dW
	cc = dX
	goto o
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = C
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = av
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 68
	m.StepsLeft = c
	return
p:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	o = d5
	goto q
r:
	d7 = m.G0
	cd = d7 - 80
	m.G0 = cd
	as = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ce = base.B2i32(ea&16 == as)
	if ce == as {
		goto aU
	}
	cg = ce
	a8 = as
aV:
	at = a8 + 44
	au = as
	b = cd
	a9 = cg
	ba = a8
	k = d8
	av = d9
	goto s
aU:
	cf = d + 8
	eb = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = cf
	a8 = eb
	goto aV
t:
	m.StepsLeft = c - 1
	ed = Fn6814(m, at, 36)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = at
		t = D
		u = h
		v = j
		w = g
		x = au
		y = a9
		z = ba
		A = a7
		B = k
		C = 0
		goto a
	}
	e = ed
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bb = d + 8
	eg = *(*int32)(unsafe.Add(a, uint32(bb)))
	ci = eg + 68
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj + 1
	dz = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = dz
	ck = 16
	*(*int64)(unsafe.Add(a, uint32(e+ck))) = dz
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cj
	cl = e + 32
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cm = eh & 192
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(cm)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ei&ck != 0 {
		goto aW
	}
	bc = au
aX:
	aw = bc + 44
	bd = bc
	be = cm
	ax = bb
	goto w
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = ej
	goto aX
x:
	m.StepsLeft = c - 1
	el = Fn6814(m, aw, 36)
	a = m.M
	c = m.StepsLeft
	cn = 1
	em = m.G1
	if em == cn {
		s = aw
		t = D
		u = h
		v = j
		w = g
		x = bd
		y = be
		z = e
		A = ax
		B = k
		C = cn
		goto a
	}
	f = el
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	eo = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = eo + 68
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp + 1
	dA = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = dA
	*(*int64)(unsafe.Add(a, uint32(f+16))) = dA
	*(*int32)(unsafe.Add(a, uint32(f+12))) = cp
	bf = f + 32
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	eq = ep & 192
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(eq)
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cr = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	bg = bf
	ay = cr
	az = cq
	goto A
B:
	m.StepsLeft = c - 1
	Fn7098(m, d, ay, j, e, f, n)
	a = m.M
	c = m.StepsLeft
	es = m.G1
	if es == 1 {
		s = f
		t = D
		u = h
		v = j
		w = g
		x = bg
		y = ay
		z = e
		A = az
		B = k
		C = 2
		goto a
	}
	goto C
D:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh != 0 {
		goto aY
	}
	cv = bh
aZ:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	ew = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bi = cv
	aA = ew
	goto E
aY:
	cs = F + 12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = bh
	eu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cs))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cu = ev + 8
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	cv = cu
	goto aZ
F:
	if aA != 0 {
		cw = 0
		ey = *(*int32)(unsafe.Add(a, uint32(f+28)))
		L = base.B2i32(ey == cw)
		bj = cw
		goto G
	}
	aZ = D
	a0 = h
	a1 = j
	G = 0
	X = aA
	Q = az
	Y = k
	goto f
H:
	if L != 0 {
		T = D
		U = bi
		p = L
		q = bj
		goto b
	}
	aa = 0
	eA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(eA+80)))
	if bk == aa {
		T = D
		U = bk
		p = L
		q = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if ab == 0 {
		T = D
		U = ab
		p = L
		q = aa
		goto b
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if eB&32 != 0 {
		goto a0
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	bl = eC
a1:
	eD = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if eD == 0 {
		T = D
		U = bl
		p = L
		q = aa
		goto b
	}
	cx = b + 48
	m.StepsLeft = c - 1
	Fn6936(m, cx, n, D)
	a = m.M
	c = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if R == 68 {
		goto a2
	}
	cy = 25191951
a3:
	aB = cy
	ac = eE
	S = cx
	bm = aa
	goto I
a0:
	bl = ab + 12
	goto a1
a2:
	cy = 25253895
	goto a3
J:
	m.StepsLeft = c - 1
	eG = Fn7010(m, d, ac, S, aB)
	a = m.M
	c = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		s = f
		t = aB
		u = h
		v = j
		w = g
		x = ac
		y = S
		z = e
		A = bm
		B = k
		C = 3
		goto a
	}
	aC = eG
	goto K
L:
	bn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bn != 0 {
		T = bn
		U = ac
		p = S
		q = aC
		goto b
	}
	aZ = bn
	a0 = h
	a1 = j
	G = 0
	X = S
	Q = aC
	Y = k
	goto f
M:
	bo = F + 12
	cz = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = cz
	*(*int32)(unsafe.Add(a, uint32(bo))) = e
	*(*int32)(unsafe.Add(a, uint32(cz+4))) = e
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	aD = base.B2i32(h == cA)
	ad = bo
	goto N
O:
	if aD != 0 {
		bp = aD
		goto S
	}
	ae = b + 32
	goto P
Q:
	m.StepsLeft = c - 1
	Fn6858(m, d, h, ae, g, n)
	a = m.M
	c = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		s = f
		t = ae
		u = h
		v = j
		w = g
		x = ad
		y = p
		z = e
		A = q
		B = k
		C = 4
		goto a
	}
	goto R
T:
	if g != 0 {
		br = bp
		bs = ad
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cB = eP - -64
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC != 0 {
		goto a4
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cD = eQ + 36
	eR = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD
	cF = eR
a5:
	bq = cE
	aE = cF
	goto U
a4:
	cE = cB
	cF = cC
	goto a5
V:
	cG = 0
	m.StepsLeft = c - 1
	eT = Fn6810(m, d, aE, -1, 14, cG, cG)
	a = m.M
	c = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		s = f
		t = bq
		u = h
		v = j
		w = g
		x = aE
		y = p
		z = e
		A = q
		B = k
		C = 5
		goto a
	}
	af = eT
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = cH
	cI = cH + 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	cJ = cI
	goto Y
Z:
	eX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aF = eX
	goto aa
ab:
	if aF != 0 {
		eZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
		cK = *(*int32)(unsafe.Add(a, uint32(eZ+80)))
		aG = base.B2i32(cK == 0)
		aH = cK
		goto ac
	}
	bR = aF
	bS = h
	aW = j
	aX = 0
	aY = p
	goto j
ad:
	if aG != 0 {
		aS = aG
		al = h
		am = j
		aT = aH
		K = p
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	e1 = base.B2i32(V == 0)
	if V == 0 {
		aS = e1
		al = h
		am = j
		aT = V
		K = p
		goto e
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if e2&32 != 0 {
		goto a6
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(V+20)))
	ag = e3
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	e4 = base.B2i32(cL == 0)
	if cL == 0 {
		aS = e4
		al = h
		am = j
		aT = ag
		K = p
		goto e
	}
	if h != 0 {
		goto a8
	}
	if R == 68 {
		goto a9
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gg
	bD = ag
	bE = p
l:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 68 {
		goto ba
	}
	cZ = 25263062
bb:
	aP = cZ
	aQ = fd
	aR = b + 16
	bF = bD
	bG = bE
	goto ae
a6:
	ag = V + 12
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn6936(m, b+16, n, h)
	a = m.M
	c = m.StepsLeft
	bD = ag
	bE = p
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bD = O
	bE = ak
	goto l
h:
	cV = 8
	aK = b + cV
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	cW = *(*int32)(unsafe.Add(a, uint32(aI+cV)))
	aL = 0
	bB = e9 - 1
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = int32(uint32(bB-aL)>>1) + aL
	aN = *(*int32)(unsafe.Add(a, uint32(cW+aM<<2)))
	if r == aN {
		goto bd
	}
	fa = base.B2i32(uint32(aN) < uint32(r))
	if uint32(aN) < uint32(r) {
		goto be
	}
	aO = aL
bf:
	if uint32(aN) < uint32(r) {
		goto bg
	}
	bC = aM - 1
bh:
	if uint32(aO) <= uint32(bC) {
		aL = aO
		bB = bC
		goto bc
	}
	cX = aO - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cX + N
	fb = *(*int32)(unsafe.Add(a, uint32(cW+cX<<2)))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = r - fb
bi:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n+112))) = cY - N
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = cY
	ak = bA
	W = fc
	goto d
bj:
	cT = I - 8
	if uint32(I) < uint32(cT) {
		goto bk
	}
	aJ = cT
bl:
	bx = cN - 4
	by = I
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(by) <= uint32(aJ) {
		bA = aJ
		goto h
	}
	bz = by - 1
	cU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(r) < uint32(cU) {
		bx = bx - 4
		by = bz
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(n+112))) = bz
	O = N + bz
	ak = aJ
	W = r - cU
	goto d
a9:
	N = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	cM = 8
	e5 = *(*int32)(unsafe.Add(a, uint32(j+cM)))
	e6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	r = e5 + e6
	aI = *(*int32)(unsafe.Add(a, uint32(n+60)))
	ah = *(*int32)(unsafe.Add(a, uint32(aI+cM)))
	I = *(*int32)(unsafe.Add(a, uint32(n+112)))
	cN = ah + I<<2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(r) < uint32(cO) {
		goto bj
	}
	bt = I + 1
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(bt) < uint32(bu) {
		goto bn
	}
bo:
	O = N + I
	ak = ah
	W = r - cO
	goto d
bp:
	cP = I + 9
	if uint32(cP) < uint32(bu) {
		goto bq
	}
	bv = bu
br:
	if uint32(bv) <= uint32(bt) {
		bA = ah
		goto h
	}
	bw = ah + I<<2
	ai = I
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = bw + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(r) < uint32(cQ) {
		goto bt
	}
	if cQ == r {
		goto bu
	}
	cS = ai + 1
	if bv-1 != cS {
		bw = aj
		ai = cS
		goto bs
	}
	bA = aj
	goto h
bn:
	e7 = *(*int32)(unsafe.Add(a, uint32(bt<<2+ah)))
	if uint32(e7) <= uint32(r) {
		goto bp
	}
	goto bo
bq:
	bv = cP
	goto br
bt:
	*(*int32)(unsafe.Add(a, uint32(n+112))) = ai
	e8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	O = N + ai
	ak = aj
	W = r - e8
	goto d
bu:
	cR = ai + 1
	*(*int32)(unsafe.Add(a, uint32(n+112))) = cR
	O = N + cR
	ak = aj
	W = 0
	goto d
bk:
	aJ = 0
	goto bl
bd:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = N + aM
	goto bi
be:
	aO = aM + 1
	goto bf
bg:
	bC = bB
	goto bh
ba:
	cZ = 25237107
	goto bb
af:
	m.StepsLeft = c - 1
	Fn7011(m, d, F, aR, aQ, 0, aP, q)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		s = f
		t = aP
		u = aQ
		v = aR
		w = g
		x = bF
		y = bG
		z = e
		A = q
		B = k
		C = 6
		goto a
	}
	goto ag
ah:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fh&16 != 0 {
		goto bv
	}
	bH = 0
bw:
	aU = bH + 44
	bI = bH
	goto ai
bv:
	fi = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bH = fi
	goto bw
aj:
	m.StepsLeft = c - 1
	fk = Fn6814(m, aU, 36)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		s = f
		t = aU
		u = al
		v = am
		w = g
		x = bI
		y = K
		z = e
		A = q
		B = k
		C = 7
		goto a
	}
	E = fk
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(E))) = 1
	fn = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c0 = fn + 68
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2
	dC = 4294967295
	*(*int64)(unsafe.Add(a, uint32(E+24))) = dC
	*(*int64)(unsafe.Add(a, uint32(E+16))) = dC
	*(*int32)(unsafe.Add(a, uint32(E+12))) = c1
	bJ = E + 32
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	c3 = fo & 192
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bK = c3
	bL = bJ
	bM = c2
	goto am
an:
	c4 = 1
	m.StepsLeft = c - 1
	fq = Fn6813(m, d, av, k, 23, c4, b)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == c4 {
		s = f
		t = bK
		u = bL
		v = bM
		w = g
		x = E
		y = K
		z = e
		A = q
		B = k
		C = 8
		goto a
	}
	P = fq
	goto ao
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = c5
	*(*int32)(unsafe.Add(a, uint32(c5+4))) = P
	aV = E + 28
	ft = *(*int32)(unsafe.Add(a, uint32(aV)))
	bN = ft + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	if g != 0 {
		bR = bN
		bS = P
		aW = aV
		aX = E
		aY = K
		goto j
	}
	bO = bN
	bP = aV
	goto aq
ar:
	c6 = 9
	c7 = 0
	m.StepsLeft = c - 1
	fv = Fn6810(m, d, av, k, c6, c7, c7)
	a = m.M
	c = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		s = f
		t = bO
		u = P
		v = bP
		w = g
		x = E
		y = K
		z = e
		A = q
		B = k
		C = c6
		goto a
	}
	an = fv
	goto as
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = bQ
	c8 = bQ + 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	c9 = c8
	da = bQ
	goto au
av:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fz = base.B2i32(ao == 0)
	if ao == 0 {
		aZ = fz
		a0 = ao
		a1 = aW
		G = aX
		X = aY
		Q = q
		Y = k
		goto f
	}
	bT = F + 12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = ao
	fA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bT))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	db = fB + 8
	*(*int32)(unsafe.Add(a, uint32(db))) = bU
	dc = db
	dd = ao
	de = bT
	df = bU
	goto aw
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bV = base.B2i32(fD == 0)
	goto ay
az:
	if bV != 0 {
		goto g
	}
	bW = F + 12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bX
	*(*int32)(unsafe.Add(a, uint32(bW))) = f
	dg = bX + 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = f
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	a2 = base.B2i32(H == dh)
	Z = dg
	a3 = bW
	a4 = bX
	goto aA
aB:
	if a2 != 0 {
		bY = a2
		goto aF
	}
	ap = b + 32
	goto aC
aD:
	m.StepsLeft = c - 1
	Fn6858(m, d, H, ap, g, n)
	a = m.M
	c = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		s = ap
		t = Z
		u = a3
		v = a4
		w = g
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 10
		goto a
	}
	goto aE
aG:
	if g != 0 {
		b0 = bY
		b1 = Z
		b2 = g
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	di = *(*int32)(unsafe.Add(a, uint32(fK - -64)))
	if di != 0 {
		goto bx
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+36)))
	dj = fM
by:
	a5 = dj
	goto aH
bx:
	dj = di
	goto by
aI:
	dk = 0
	m.StepsLeft = c - 1
	fO = Fn6810(m, d, a5, -1, 14, dk, dk)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		s = a5
		t = Z
		u = a3
		v = a4
		w = g
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 11
		goto a
	}
	aq = fO
	goto aJ
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bZ
	dl = bZ + 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	dm = dl
	dn = bZ
	goto aL
aM:
	fS = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b3 = base.B2i32(fS == 0)
	goto aN
aO:
	if b3 != 0 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	do = *(*int32)(unsafe.Add(a, uint32(fU+80)))
	if do == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if a6 == 0 {
		goto c
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if fV&32 != 0 {
		goto bz
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	dp = fW
bA:
	fX = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	if fX == 0 {
		goto c
	}
	if H == 0 {
		goto bB
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if fY == 47 {
		goto bC
	}
	m.StepsLeft = c - 1
	Fn6936(m, b+16, n, H)
	a = m.M
	c = m.StepsLeft
m:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 68 {
		goto bD
	}
	ds = 25237107
bE:
	b4 = ds
	b5 = fZ
	b6 = b + 16
	goto aP
bz:
	dp = a6 + 12
	goto bA
bB:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gi
	goto m
bC:
	dq = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if dq != 0 {
		goto bF
	}
	dr = H
bG:
	m.StepsLeft = c - 1
	Fn6936(m, b+16, n, dr)
	a = m.M
	c = m.StepsLeft
	goto m
bF:
	dr = dq
	goto bG
bD:
	ds = 25263062
	goto bE
aQ:
	dt = 1
	m.StepsLeft = c - 1
	Fn7011(m, d, F, b6, b5, dt, b4, Q)
	a = m.M
	c = m.StepsLeft
	f1 = m.G1
	if f1 == dt {
		s = b4
		t = b5
		u = b6
		v = a4
		w = b2
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 12
		goto a
	}
	goto c
aR:
	du = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if du == 0 {
		goto g
	}
	dv = F + 12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw+4))) = du
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dv))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f4+8))) = dw
	goto g
aS:
	if G != 0 {
		goto bH
	}
bI:
	m.G0 = b + 80
	goto aT
bH:
	dx = F + 12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = dy
	*(*int32)(unsafe.Add(a, uint32(dx))) = G
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = G
	goto bI
}
func Fn7260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ml, mm, mn, mo, mp, T, mq, mr, ms, mt, mu, mv, mw, mx, my int32
	var mz, O, L, C, hw, em, en, hx, eo, aT, aU, mA, mB, mC, mD, mE int32
	var mF, mG, d, mH, mI, hy, c, bX, mJ, ep, hz, mK, hA, eq, hB, mL int32
	var hC, hD, bY, aV, er, es, mM, hE, et, mN, mO, mP, mQ, mR, hF, mS int32
	var mT, aB, hG, mU, mV, mW, mX, mY, mZ, m0, eu, m1, hH, bZ, hI, m2 int32
	var b0, m3, hJ, m4, m5, ev, m6, aW, hK, m7, m8, ew, m9, na, hL, nb int32
	var hM, nc, hN, hO, hP, nd, ne, nf, ng, nh, ni, hQ, nj, nk, nl, ex int32
	var nm, ey, nn, ez, hR, hS, b1, eA, eB, eC, eD, no, np, nq, nr, ns int32
	var nt, eE, nu, nv, nw, b2, eF, eG, nx, ny, nz, nA, nB, nC, nD, eH int32
	var nE, hT, nF, nG, eI, nH, hU, nI, nJ, hV, hW, nK, nL, nM, nN, nO int32
	var nP, eJ, nQ, nR, nS, hX, nT, nU, b3, eK, b4, Y, Z, nV, hY, b5 int32
	var nW, nX, eL, b6, b7, r, eM, e, nY, nZ, hZ, n0, h0, h1, n1, aX int32
	var aY, eN, eO, h2, h3, h4, h5, h6, h7, eP, eQ, b8, eR, eS, b9, n2 int32
	var h8, n3, n4, n5, n6, n7, eT, n8, n9, oa, ca, am, h9, ob, oc, od int32
	var oe, of, og, oh, cb, oi, oj, eU, D, ok, ia, eV, ol, ib, om, on int32
	var cc, oo, op, oq, cd, or, os, ic, ot, eW, ou, ce, eX, ov, ow, ox int32
	var id, oy, eY, eZ, e0, oz, oA, oB, oC, oD, oE, e1, oF, oG, oH, ie int32
	var oI, ig, oJ, ih, ii, U, A, ij, cf, w, V, oK, e2, aa, q, oL int32
	var oM, oN, e3, B, an, P, oO, oP, ik, oQ, oR, oS, oT, oU, e4, oV int32
	var oW, oX, cg, ao, il, oY, oZ, o0, o1, o2, o3, o4, ch, o5, o6, e5 int32
	var E, o7, im, e6, o8, in, o9, pa, ci, pb, pc, pd, cj, pe, pf, io int32
	var pg, e7, ph, ck, e8, pi, pj, pk, ip, pl, e9, fa, fb, pm, pn, po int32
	var pp, pq, pr, fc, ps, pt, pu, iq, pv, s, pw, cl, px, py, pz, cm int32
	var pA, pB, pC, pD, ir, x, pE, cn, pF, co, pG, pH, pI, pJ, pK, fd int32
	var pL, pM, pN, aZ, is, it, pO, pP, pQ, pR, pS, pT, pU, a0, pV, pW int32
	var iu, iv, ap, iw, a1, pX, pY, pZ, ix, p0, p1, fe, p2, cp, p3, a2 int32
	var p4, p5, iy, p6, cq, p7, iz, p8, cr, p9, qa, qb, ff, qc, fg, qd int32
	var qe, qf, cs, ct, cu, qg, qh, qi, qj, qk, ql, fh, qm, qn, qo, iA int32
	var qp, iB, qq, fi, qr, iC, iD, qs, fj, cv, fk, qt, fl, qu, qv, qw int32
	var qx, qy, iE, qz, qA, cw, iF, qB, qC, qD, qE, qF, qG, qH, iG, qI int32
	var iH, aq, iI, qJ, qK, qL, iJ, qM, qN, fm, qO, iK, qP, qQ, qR, qS int32
	var qT, qU, qV, iL, qW, qX, qY, iM, qZ, fn, q0, iN, iO, ar, q1, cx int32
	var q2, aC, q3, q4, q5, q6, q7, aD, q8, q9, ra, rb, rc, rd, aE, fo int32
	var iP, iQ, cy, cz, re, rf, rg, rh, ri, rj, rk, cA, rl, rm, iR, iS int32
	var cB, a3, rn, iT, ro, rp, cC, rq, a4, rr, rs, iU, rt, cD, ru, iV int32
	var fp, fq, rv, rw, rx, ry, rz, iW, iX, rA, rB, rC, fr, fs, ft, fu int32
	var fv, rD, rE, rF, rG, rH, rI, aF, rJ, rK, rL, rM, rN, rO, a5, a6 int32
	var rP, rQ, rR, rS, iY, fw, rT, rU, cE, rV, fx, rW, rX, rY, rZ, r0 int32
	var cF, r1, r2, r3, r4, cG, aG, fy, iZ, r5, r6, r7, r8, r9, sa, sb int32
	var i0, sc, fz, sd, fA, se, i1, sf, sg, i2, sh, si, sj, sk, sl, sm int32
	var sn, so, cH, sp, sq, sr, i3, ss, i4, st, fB, i5, cI, as, a7, aH int32
	var su, i6, fC, sv, sw, sx, sy, sz, sA, i7, sB, sC, fD, cJ, sD, sE int32
	var sF, sG, sH, sI, sJ, i8, sK, sL, i9, sM, ja, sN, sO, sP, sQ, sR int32
	var sS, sT, sU, jb, sV, sW, sX, sY, sZ, jc, s0, jd, fE, s1, je, jf int32
	var jg, jh, ji, s2, s3, s4, jj, s5, jk, a8, aI, ag, cK, s6, a9, s7 int32
	var s8, s9, fF, ta, cL, jl, tb, cM, tc, td, te, jm, cN, cO, tf, ba int32
	var tg, bb, cP, th, fG, ti, tj, tk, bc, aJ, tl, tm, tn, to, jn, bd int32
	var cQ, cR, be, tp, tq, tr, cS, ts, tt, tu, jo, cT, ah, ai, aj, tv int32
	var tw, jp, cU, cV, tx, ty, tz, jq, tA, tB, tC, cW, bf, bg, tD, fH int32
	var tE, tF, tG, tH, tI, fI, tJ, tK, tL, y, jr, js, tM, tN, tO, tP int32
	var tQ, tR, tS, fJ, tT, tU, tV, tW, tX, tY, tZ, jt, t0, ju, t1, jv int32
	var cX, cY, t2, t3, cZ, t4, jw, t5, jx, t6, jy, fK, fL, t7, t8, fM int32
	var t9, jz, ua, jA, jB, jC, jD, ub, uc, ud, ue, uf, ug, fN, uh, ui int32
	var uj, uk, ul, c0, jE, c1, fO, um, fP, un, uo, up, uq, ur, jF, us int32
	var ut, bh, jG, uu, uv, uw, ux, uy, uz, uA, fQ, uB, uC, jH, bi, jI int32
	var uD, uE, jJ, uF, uG, uH, uI, fR, uJ, jK, uK, uL, jL, jM, uM, uN int32
	var uO, uP, uQ, uR, jN, uS, uT, uU, uV, uW, bj, jO, c2, c3, c4, c5 int32
	var c6, uX, bk, uY, fS, uZ, u0, u1, u2, u3, fT, u4, u5, u6, z, jP int32
	var jQ, u7, u8, u9, va, vb, vc, vd, fU, ve, vf, vg, vh, vi, vj, vk int32
	var jR, vl, jS, vm, jT, c7, c8, vn, vo, c9, vp, jU, vq, jV, vr, jW int32
	var fV, fW, vs, vt, fX, vu, jX, vv, jY, jZ, j0, j1, vw, vx, vy, vz int32
	var vA, vB, fY, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, fZ int32
	var vO, vP, vQ, vR, vS, vT, vU, vV, j2, vW, vX, vY, vZ, v0, v1, v2 int32
	var j3, v3, v4, v5, v6, v7, v8, v9, f0, da, f1, f2, f3, f4, f5, wa int32
	var j4, at, db, f6, ab, F, u, aK, Q, wb, wc, j5, wd, we, wf, wg int32
	var wh, f7, wi, wj, wk, dc, au, j6, wl, wm, wn, wo, wp, wq, wr, dd int32
	var ws, wt, f8, G, wu, j7, f9, wv, j8, ww, wx, de, wy, wz, wA, df int32
	var wB, wC, j9, wD, ga, wE, dg, gb, wF, wG, wH, ka, wI, gc, gd, ge int32
	var wJ, wK, wL, wM, wN, wO, gf, wP, wQ, wR, kb, wS, t, wT, dh, wU int32
	var wV, wW, ac, wX, wY, wZ, w0, kc, v, w1, di, w2, dj, w3, w4, w5 int32
	var w6, w7, gg, w8, w9, xa, bl, kd, ke, xb, xc, xd, xe, xf, xg, xh int32
	var bm, xi, xj, kf, kg, av, kh, bn, xk, xl, xm, ki, xn, xo, gh, xp int32
	var dk, xq, bo, xr, xs, kj, xt, dl, xu, kk, xv, dm, xw, xx, xy, gi int32
	var xz, gj, xA, xB, xC, dn, do, dp, xD, xE, xF, xG, xH, xI, gk, xJ int32
	var xK, xL, kl, xM, km, xN, gl, xO, kn, ko, xP, gm, dq, gn, xQ, gp int32
	var xR, xS, xT, xU, xV, kp, xW, xX, dr, kq, xY, xZ, x0, x1, x2, x3 int32
	var x4, kr, x5, ks, aw, kt, x6, x7, x8, ku, x9, ya, gq, yb, kv, yc int32
	var yd, ye, yf, yg, yh, yi, kw, yj, yk, yl, kx, ym, ky, yn, kz, gr int32
	var H, yo, gs, yp, yq, yr, ys, yt, kA, yu, yv, gt, gu, yw, yx, yy int32
	var yz, yA, yB, yC, gv, yD, kB, yE, yF, gw, yG, yH, kC, yI, ds, yJ int32
	var kD, yK, yL, kE, kF, kG, yM, yN, yO, yP, yQ, yR, kH, yS, yT, yU int32
	var kI, yV, W, yW, gx, dt, yX, yY, ax, yZ, y0, bp, y1, y2, y3, y4 int32
	var y5, bq, y6, y7, y8, y9, za, ad, gy, gz, br, kJ, zb, zc, zd, ze int32
	var zf, zg, zh, gA, zi, aL, zj, zk, kK, kL, kM, du, dv, zl, gB, kN int32
	var zm, kO, zn, zo, zp, kP, zq, kQ, zr, zs, dw, dx, zt, kR, zu, zv int32
	var kS, kT, kU, zw, zx, zy, zz, zA, zB, bs, zC, zD, zE, kV, zF, kW int32
	var zG, zH, dy, zI, kX, zJ, dz, zK, zL, zM, zN, zO, gC, zP, zQ, zR int32
	var R, bt, kY, zS, zT, zU, zV, zW, zX, zY, dA, zZ, aM, z0, z1, kZ int32
	var k0, bu, bv, k1, z2, gD, k2, z3, k3, z4, z5, z6, k4, z7, k5, z8 int32
	var dB, z9, k6, Aa, Ab, bw, dC, dD, Ac, Ad, Ae, gE, gF, gG, gH, Af int32
	var Ag, Ah, Ai, Aj, Ak, gI, Al, Am, An, Ao, Ap, Aq, Ar, ay, ae, As int32
	var At, Au, N, Av, dE, Aw, Ax, Ay, Az, AA, dF, AB, AC, AD, AE, I int32
	var k7, aN, k8, AF, AG, AH, AI, AJ, AK, AL, gJ, AM, aO, az, AN, AO int32
	var k9, la, gK, bx, by, AP, dG, gL, gM, AQ, lb, AR, AS, lc, AT, ld int32
	var gN, AU, le, lf, gO, dH, gP, gQ, AV, bz, dI, dJ, dK, AW, lg, AX int32
	var AY, lh, li, lj, lk, ll, AZ, A0, A1, A2, A3, A4, dL, A5, A6, A7 int32
	var lm, A8, S, A9, Ba, Bb, dM, Bc, Bd, ak, Be, dN, Bf, Bg, Bh, Bi int32
	var Bj, dO, Bk, Bl, Bm, Bn, J, ln, aP, lo, Bo, Bp, Bq, Br, Bs, Bt int32
	var Bu, gR, Bv, aQ, aA, Bw, Bx, lp, lq, gS, bA, bB, By, dP, gT, gU int32
	var Bz, lr, BA, BB, ls, BC, lt, gV, BD, lu, lv, gW, dQ, gX, gY, BE int32
	var bC, dR, dS, dT, BF, lw, BG, BH, lx, ly, lz, lA, lB, BI, BJ, BK int32
	var BL, BM, BN, dU, BO, BP, BQ, lC, BR, gZ, BS, dV, BT, dW, BU, BV int32
	var lD, dX, bD, BW, BX, BY, dY, BZ, B0, B1, lE, dZ, d0, bE, B2, B3 int32
	var d1, d2, B4, g0, B5, B6, lF, B7, g1, g2, g3, g4, g5, d3, g6, g7 int32
	var B8, g8, B9, Ca, Cb, Cc, Cd, g9, Ce, Cf, Cg, al, lG, ha, Ch, Ci int32
	var Cj, Ck, Cl, Cm, Cn, bF, Co, Cp, d4, Cq, lH, Cr, Cs, K, Ct, lI int32
	var Cu, Cv, lJ, bG, Cw, Cx, lK, Cy, Cz, d5, CA, CB, CC, CD, CE, CF int32
	var CG, CH, d6, d7, d8, d9, CI, CJ, CK, CL, CM, CN, hb, CO, CP, CQ int32
	var lL, CR, hc, CS, bH, bI, bJ, bK, bL, aR, bM, bN, CT, lM, CU, CV int32
	var CW, CX, CY, hd, CZ, C0, C1, bO, he, lN, C2, C3, C4, C5, C6, C7 int32
	var C8, hf, C9, Da, ea, lO, Db, lP, lQ, Dc, Dd, De, Df, hg, Dg, lR int32
	var Dh, Di, lS, lT, Dj, Dk, Dl, Dm, Dn, Do, hh, Dp, Dq, Dr, Ds, Dt int32
	var bP, aS, bQ, bR, bS, bT, bU, bV, Du, lU, Dv, Dw, Dx, Dy, Dz, hi int32
	var DA, DB, DC, bW, hj, lV, DD, DE, DF, DG, DH, DI, DJ, hk, DK, DL int32
	var eb, lW, DM, lX, lY, DN, DO, DP, DQ, hl, DR, lZ, DS, DT, l3, l4 int32
	var DU, DV, DW, DX, DY, DZ, hm, D0, D1, D2, D3, D4, ec, ed, ee, ef int32
	var eg, eh, ei, ej, D5, D6, l5, hn, l6, D7, ek, D8, D9, Ea, Eb, Ec int32
	var Ed, Ee, Ef, ho, Eg, Eh, Ei, Ej, Ek, El, Em, En, l7, Eo, Ep, Eq int32
	var Er, Es, Et, Eu, l8, Ev, Ew, Ex, Ey, Ez, EA, EB, hp, l9, ma, mb int32
	var mc, md, me, mf, mg, EC, ED, EE, EF, EG, EH, hq, EI, EJ, EK, el int32
	var hr, hs, EL, EM, EN, EO, EP, EQ, ER, ht, ES, mh, ET, EU, hu, EV int32
	var mi, EW, EX, mj, mk, EY, EZ, E0, E1, E2, E3, hv, E4, E5, E6, E7 int32
	var E8, f, g, h, i, j, k, l, n, o, p, E9, Fa, Fb, Fc, Fd int32
	var Fe, X, Ff, Fg, Fh int32
	_, _ = zs, CF
	af = 0
	ml = m.G1
	if ml == 2 {
		goto ar
	}
	O = l0
	L = l1
	C = l2
	hw = af
	em = af
	en = af
	hx = af
	eo = af
	aT = af
	aU = af
as:
	mA = m.G1
	if mA == 2 {
		goto at
	}
	d = af
au:
	mH = m.G1
	if mH == 0 {
		goto av
	}
	c = hw
	bX = hx
aw:
	mJ = m.G1
	if mJ == 0 {
		goto ax
	}
	bY = em
	aV = en
	er = bX
	es = eo
ay:
	mM = m.G1
	hE = 0
	if base.B2i32(mM == hE)|base.B2i32(d == hE) != 0 {
		goto az
	}
	ey = es
aA:
	nn = m.G1
	if nn == 0 {
		goto aB
	}
	hR = O
	hS = er
aC:
	b1 = hR
	eA = bY
	eB = aV
	eC = hS
	eD = ey
aD:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 1) != 0 {
		goto aE
	}
aF:
	nU = m.G1
	if nU == 0 {
		goto aG
	}
	b3 = b1
	eK = eA
	b4 = eB
	Y = eC
	Z = eD
w:
	nV = m.G1
	if nV == 0 {
		goto aH
	}
	b5 = eK
aI:
	nW = m.G1
	if nW == 0 {
		goto aJ
	}
	b6 = b3
	b7 = b5
	r = b4
	eM = aT
	e = aU
aK:
	nY = m.G1
	if nY == 0 {
		goto aL
	}
	eP = b6
	eQ = L
	b8 = b7
	eR = Y
	eS = Z
	b9 = eM
aM:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(d == 2) != 0 {
		goto aN
	}
	ig = eQ
aO:
	oJ = m.G1
	if oJ == 0 {
		goto aP
	}
	ih = eP
	ii = eR
aQ:
	U = ih
	A = ig
	ij = b8
	cf = ii
	w = eS
	V = b9
aR:
	oK = m.G1
	if oK == 0 {
		goto aS
	}
	aa = ij
	q = cf
aT:
	oL = m.G1
	if oL == 0 {
		goto aU
	}
	B = U
	an = C
	P = aa
aV:
	oO = m.G1
	if oO == 0 {
		goto aW
	}
aX:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(d == 3) != 0 {
		goto aY
	}
	s = V
aZ:
	pw = m.G1
	if pw != 0 {
		goto a0
	}
	cl = c + 184
a1:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(d == 4) != 0 {
		goto a2
	}
a3:
	pz = m.G1
	if pz != 0 {
		goto a4
	}
	cm = base.B2i32(P == 0)
a5:
	pA = m.G1
	if cm|pA != 0 {
		goto a6
	}
	x = B >> 1
a7:
	pE = m.G1
	if pE != 0 {
		goto a8
	}
	cn = c + 232
a9:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(d == 6) != 0 {
		goto ba
	}
	iB = cn
bb:
	qq = m.G1
	if qq != 0 {
		goto bc
	}
	fi = base.B2i32(r == 0)
bd:
	qr = m.G1
	if qr == 0 {
		goto be
	}
	cv = fi
	fk = w
bf:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(d == 7) != 0 {
		goto bg
	}
	fn = cv
bh:
	q0 = m.G1
	if q0 != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = fn
	iN = 0
bj:
	iO = fn
	ar = iN
bk:
	q1 = m.G1
	if q1 != 0 {
		goto bl
	}
	cx = c + 24
bm:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(d == 8) != 0 {
		goto bn
	}
bo:
	rN = m.G1
	if rN == 0 {
		goto bp
	}
	a5 = cx
	a6 = P
bq:
	rP = m.G1
	if rP|a6 != 0 {
		goto br
	}
	fw = B >> 1
bs:
	rT = m.G1
	if rT == 0 {
		goto bt
	}
	cE = fw
bu:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(d == 10) != 0 {
		goto bv
	}
	i4 = cE
bw:
	st = m.G1
	if st == 0 {
		goto bx
	}
	cI = i4
	as = a5
	a7 = a6
	aH = r
by:
	su = m.G1
	if su == 0 {
		goto bz
	}
	fC = cI
bA:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(d == 11) != 0 {
		goto bB
	}
bC:
	sZ = m.G1
	if sZ == 0 {
		goto bD
	}
	jc = fC
bE:
	s0 = m.G1
	if s0 != 0 {
		goto bF
	}
	jd = 1
bG:
	fE = jd
bH:
	s1 = m.G1
	if s1 == 0 {
		goto bI
	}
	jg = a7
bJ:
	jh = fE
	ji = jg
bK:
	s2 = m.G1
	if s2 == 0 {
		goto bL
	}
	a8 = jh
	aI = ji
	ag = aH
	cK = ar
bM:
	s6 = m.G1
	if s6 == 0 {
		goto bN
	}
	a9 = cK
bO:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(d == 12) != 0 {
		goto bP
	}
	fF = a8
bQ:
	ta = m.G1
	if ta == 0 {
		cN = fF
		cO = a9
		goto bR
	}
	cL = fF
	jl = a9
bS:
	tb = m.G1
	if tb != 0 {
		goto bT
	}
	cM = c + 24
bU:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(d == 13) != 0 {
		goto bV
	}
	jm = cL
bW:
	cN = jm
	cO = cM
bR:
	tf = m.G1
	if tf == 0 {
		goto bX
	}
	ba = aI
bY:
	tg = m.G1
	if tg == 0 {
		goto bZ
	}
	bb = cN
	cP = as
b0:
	th = m.G1
	if th == 0 {
		goto b1
	}
	bd = cP
	cQ = ba
	cR = ag
	be = cO
b2:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(d == 14) != 0 {
		goto b3
	}
	cS = cQ
b4:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(d == 15) != 0 {
		goto b5
	}
	jo = bd
b6:
	cT = jo
	ah = cS
	ai = cR
	aj = be
f:
	tv = m.G1
	if tv == 0 {
		goto b7
	}
	cU = bb
	cV = cT
b8:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(d == 16) != 0 {
		goto b9
	}
	jq = cU
ca:
	tA = m.G1
	if tA == 0 {
		goto cb
	}
	cW = jq
	bf = cV
	bg = q
cc:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(d == 17) != 0 {
		goto cd
	}
ce:
	ul = m.G1
	if ul == 0 {
		goto cf
	}
	c1 = cW
	fO = x
cg:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(d == 18) != 0 {
		goto ch
	}
ci:
	uW = m.G1
	if uW == 0 {
		goto cj
	}
	bj = c1
	jO = bf
	c2 = fO
	c3 = ah
	c4 = ai
	c5 = bg
	c6 = aj
ck:
	uX = m.G1
	if uX != 0 {
		goto cl
	}
	bk = c + 24
cm:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(d == 19) != 0 {
		goto cn
	}
co:
	vG = m.G1
	if base.B2i32(vG == 0)|base.B2i32(d == 20) != 0 {
		goto cp
	}
cq:
	v9 = m.G1
	if v9 == 0 {
		goto cr
	}
	f0 = bj
	da = bk
	f1 = c2
	f2 = c3
	f3 = c4
	f4 = c5
	f5 = c6
cs:
	wa = m.G1
	if wa == 0 {
		goto ct
	}
	at = f0
	db = da
	f6 = f1
	ab = f2
	F = f3
	u = f4
	aK = f5
	Q = s
cu:
	wb = m.G1
	if wb == 0 {
		goto cv
	}
cw:
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(d == 21) != 0 {
		goto cx
	}
	t = db
cy:
	wT = m.G1
	if wT != 0 {
		goto cz
	}
	dh = c + 24
cA:
	wU = m.G1
	if base.B2i32(wU == 0)|base.B2i32(d == 22) != 0 {
		goto cB
	}
cC:
	wW = m.G1
	if wW != 0 {
		goto cD
	}
	ac = base.B2i32(ab == 0)
cE:
	wX = m.G1
	if ac|wX != 0 {
		goto cF
	}
	v = at >> 1
cG:
	w1 = m.G1
	if w1 != 0 {
		goto cH
	}
	di = c + 184
cI:
	w2 = m.G1
	if base.B2i32(w2 == 0)|base.B2i32(d == 24) != 0 {
		goto cJ
	}
	km = di
cK:
	xN = m.G1
	if xN != 0 {
		goto cL
	}
	gl = base.B2i32(F == 0)
cM:
	xO = m.G1
	if xO == 0 {
		goto cN
	}
	dq = gl
	gn = ab
cO:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(d == 25) != 0 {
		goto cP
	}
	ky = dq
cQ:
	yn = m.G1
	if yn != 0 {
		goto cR
	}
	kz = 3523
cS:
	gr = ky
	H = kz
cT:
	yo = m.G1
	if base.B2i32(yo == 0)|base.B2i32(d == 26) != 0 {
		goto cU
	}
	W = gr
cV:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(d == 27) != 0 {
		goto cW
	}
	ax = F
cX:
	yZ = m.G1
	if yZ == 0 {
		goto cY
	}
cZ:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(d == 28) != 0 {
		goto c0
	}
	kW = ac
c1:
	zG = m.G1
	if zG == 0 {
		goto c2
	}
	dy = kW
c3:
	zI = m.G1
	if dy != 0 {
		goto c4
	}
	kX = 1
c5:
	if kX != 0 {
		goto c6
	}
c7:
	Ap = m.G1
	if Ap == 0 {
		goto c8
	}
	ay = dy
	ae = Q
c9:
	As = m.G1
	if base.B2i32(As == 0)|base.B2i32(d == 30) != 0 {
		goto da
	}
	N = ax
db:
	Av = m.G1
	if base.B2i32(Av == 0)|base.B2i32(d == 31) != 0 {
		goto dc
	}
	S = W
dd:
	A9 = m.G1
	if A9 == 0 {
		goto de
	}
	dM = ay
df:
	Bc = m.G1
	if Bc == 0 {
		goto dg
	}
	ak = dM
dh:
	Be = m.G1
	if base.B2i32(Be == 0)|base.B2i32(d == 32) != 0 {
		goto di
	}
	gZ = H
dj:
	BS = m.G1
	if BS == 0 {
		goto dk
	}
	dX = gZ
	bD = ae
dl:
	BW = m.G1
	if base.B2i32(BW == 0)|base.B2i32(d == 33) != 0 {
		goto dm
	}
	dY = dX
dn:
	BZ = m.G1
	if base.B2i32(BZ == 0)|base.B2i32(d == 34) != 0 {
		goto do
	}
	lE = ak
dp:
	dZ = lE
	d0 = dY
	bE = bD
g:
	B2 = m.G1
	if B2 == 0 {
		goto dq
	}
	d1 = dZ
	d2 = d0
dr:
	B4 = m.G1
	if base.B2i32(B4 == 0)|base.B2i32(d == 35) != 0 {
		goto ds
	}
	lF = u
dt:
	B7 = m.G1
	if B7 == 0 {
		goto du
	}
dv:
	g1 = S
	g2 = t
	g3 = d1
	g4 = d2
	g5 = N
	d3 = lF
	g6 = v
	g7 = bE
dw:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(d == 36) != 0 {
		goto dx
	}
	hc = d3
dy:
	CS = m.G1
	if CS == 0 {
		goto dz
	}
	bH = g1
	bI = g2
	bJ = g3
	bK = g4
	bL = g5
	aR = hc
	bM = g6
	bN = g7
h:
	CT = m.G1
	if base.B2i32(CT == 0)|base.B2i32(d == 37) != 0 {
		goto dA
	}
dB:
	Dt = m.G1
	if Dt == 0 {
		goto dC
	}
	bP = bH
	aS = bI
	bQ = bJ
	bR = bK
	bS = bL
	bT = aR
	bU = bM
	bV = bN
i:
	Du = m.G1
	if base.B2i32(Du == 0)|base.B2i32(d == 38) != 0 {
		goto dD
	}
dE:
	D4 = m.G1
	if D4 == 0 {
		goto dF
	}
	ec = bP
	ed = aS
	ee = bQ
	ef = bR
	eg = bS
	eh = bT
	ei = bU
	ej = bV
x:
	D5 = m.G1
	if D5 == 0 {
		goto dG
	}
	ek = ec
dH:
	D8 = m.G1
	if base.B2i32(D8 == 0)|base.B2i32(d == 39) != 0 {
		goto dI
	}
dJ:
	EB = m.G1
	if EB == 0 {
		goto dK
	}
	hp = ek
	l9 = ed
	ma = ee
	mb = ef
	mc = eg
	md = eh
	me = ei
	mf = ej
	mg = e
dL:
	EC = m.G1
	if base.B2i32(EC == 0)|base.B2i32(d == 40) != 0 {
		goto dM
	}
dN:
	E8 = m.G1
	if E8 == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 40
	mp = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(T)))
	mr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(T)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(T)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(T)+20))
	mv = *(*int32)(unsafe.Add(a, uint32(T)+24))
	mw = *(*int32)(unsafe.Add(a, uint32(T)+28))
	mx = *(*int32)(unsafe.Add(a, uint32(T)+32))
	my = *(*int32)(unsafe.Add(a, uint32(T)+36))
	mz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	O = mq
	L = mz
	C = mr
	hw = ms
	em = mt
	en = mu
	hx = mv
	eo = mw
	aT = mx
	aU = my
	goto as
a:
	E9 = m.G2
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)))
	*(*int32)(unsafe.Add(a, uint32(Fa))) = p
	Fb = m.G2
	Fc = m.G2
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)))
	*(*int32)(unsafe.Add(a, uint32(Fb))) = Fd + 4
	Fe = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(Fe)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = o
	Ff = m.G2
	Fg = m.G2
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	*(*int32)(unsafe.Add(a, uint32(Ff))) = Fh + 40
	m.StepsLeft = b
	return 0
at:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	d = mG
	goto au
av:
	mI = m.G0
	hy = mI - 240
	m.G0 = hy
	c = hy
	bX = base.B2i32(O <= 0)
	goto aw
ax:
	if bX != 0 {
		b1 = O
		eA = em
		eB = en
		eC = bX
		eD = eo
		goto aD
	}
	ep = 2
	hz = *(*int32)(unsafe.Add(a, uint32(O<<(uint(ep)%32)+L-4)))
	mK = m.G0
	hA = 16
	eq = mK - hA
	m.G0 = eq
	m.StepsLeft = b - 1
	hB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = hB
	mL = *(*int32)(unsafe.Add(a, uint32(hB+8)))
	m.StepsLeft = b - 1
	hC = Fn10861(m, mL)
	a = m.M
	b = m.StepsLeft
	m.G0 = eq + hA
	hD = base.B2i32(hC == 0)
	if hC == 0 {
		b3 = O
		eK = hD
		b4 = hz
		Y = O
		Z = ep
		goto w
	}
	bY = hD
	aV = hz
	er = O
	es = ep
	goto ay
az:
	et = 0
	mN = m.G1
	if mN == 2 {
		goto dP
	}
	aB = aV
	hG = et
dQ:
	mU = m.G1
	if mU == 2 {
		goto dR
	}
	eu = et
dS:
	m1 = m.G1
	if m1 == 0 {
		goto dT
	}
	bZ = hG
	hI = et
dU:
	m2 = m.G1
	if m2 == 0 {
		goto dV
	}
	b0 = bZ
dW:
	m3 = m.G1
	hJ = 0
	if base.B2i32(m3 == hJ)|base.B2i32(eu == hJ) != 0 {
		goto dX
	}
	ev = aB
dY:
	m6 = m.G1
	if m6 == 0 {
		goto dZ
	}
	aW = ev
	hK = b0
d0:
	m7 = m.G1
	if m7 == 0 {
		goto d1
	}
	ew = hK
d2:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(eu == 1) != 0 {
		goto d3
	}
	hM = aW
d4:
	nc = m.G1
	if nc == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	nm = m.G1
	if nm == 1 {
		f = O
		g = L
		h = C
		i = bY
		j = aV
		k = er
		l = es
		n = aT
		o = aU
		p = 0
		goto a
	}
	ey = ex
	goto aA
dP:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 8
	mR = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(mR)))
	mS = *(*int32)(unsafe.Add(a, uint32(hF)))
	mT = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	aB = mS
	hG = mT
	goto dQ
y:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = hP
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hN
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = hO
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 8
	ex = 0
	goto j
dR:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	eu = m0
	goto dS
dT:
	hH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bZ = hH
	hI = hH & 32768
	goto dU
dV:
	if hI != 0 {
		aW = aB
		hK = bZ
		goto d0
	}
	b0 = int32(uint32(bZ)>>16) & 15
	goto dW
dX:
	m.StepsLeft = b - 1
	m4 = Fn6033(m, aB, b0)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		hN = aB
		hO = b0
		hP = 0
		goto y
	}
	ev = m4
	goto dY
dZ:
	ex = ev
	goto j
d1:
	m8 = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	ew = m8
	goto d2
d3:
	m.StepsLeft = b - 1
	na = Fn6033(m, aW, ew)
	a = m.M
	b = m.StepsLeft
	hL = 1
	nb = m.G1
	if nb == hL {
		hN = aW
		hO = ew
		hP = hL
		goto y
	}
	hM = na
	goto d4
d5:
	ex = hM
	goto j
aB:
	ez = O - 1
	if ez != 0 {
		b3 = O
		eK = bY
		b4 = aV
		Y = ez
		Z = ey
		goto w
	}
	hR = 0
	hS = ez
	goto aC
aE:
	np = m.G1
	if np == 2 {
		goto d6
	}
	b2 = b1
	eF = 1
	eG = -1
d7:
	nx = m.G1
	if nx == 2 {
		goto d8
	}
	eH = 0
d9:
	nE = m.G1
	hT = 0
	if base.B2i32(nE == hT)|base.B2i32(eH == hT) != 0 {
		goto ea
	}
	eI = b2
eb:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(eH == 1) != 0 {
		goto ec
	}
ed:
	nJ = m.G1
	if nJ == 0 {
		goto ee
	}
ef:
	hX = 1
	nT = m.G1
	if nT == hX {
		f = b1
		g = L
		h = C
		i = eA
		j = eB
		k = eC
		l = eD
		n = aT
		o = aU
		p = hX
		goto a
	}
	goto aF
d6:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 12
	nt = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = *(*int32)(unsafe.Add(a, uint32(eE)))
	nv = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	b2 = nu
	eF = nv
	eG = nw
	goto d7
z:
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = hW
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 4
	nP = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = hV
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eG
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 12
	goto ef
d8:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	eH = nD
	goto d9
ea:
	m.StepsLeft = b - 1
	nF = Fn10881(m, b2, eF, eG)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		hV = b2
		hW = 0
		goto z
	}
	eI = nF
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn5273(m, eI)
	a = m.M
	b = m.StepsLeft
	hU = 1
	nI = m.G1
	if nI == hU {
		hV = eI
		hW = hU
		goto z
	}
	goto ed
ee:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if Z == 2 {
		goto eg
	}
	hY = 4
eh:
	b5 = base.B2i32(uint32(hY) < uint32(Y))
	goto aI
eg:
	hY = 5
	goto eh
aJ:
	if b5 != 0 {
		hp = b3
		l9 = L
		ma = C
		mb = b5
		mc = b4
		md = Y
		me = Z
		mf = aT
		mg = aU
		goto dL
	}
	nX = *(*int32)(unsafe.Add(a, uint32(L)))
	eL = 2
	b6 = Y
	b7 = eL
	r = nX
	eM = eL
	e = Y - eL
	goto aK
aL:
	switch e {
	case 0:
		aX = b6
		aY = Y
		eN = Z
		goto A
	case 1:
		h0 = b7
		h1 = Z
		goto B
	case 2:
		hZ = Z
		goto C
	case 3:
		goto ei
	default:
		h2 = b6
		h3 = L
		h4 = b7
		h5 = Y
		h6 = Z
		h7 = eM
	}
ej:
	eP = h2
	eQ = h3
	b8 = h4
	eR = h5
	eS = h6
	b9 = h7
	goto aM
A:
	eO = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if eO != 2 {
		U = aX
		A = eO
		ij = aX
		cf = aY
		w = eN
		V = aY
		goto aR
	}
	h2 = aX
	h3 = eO
	h4 = aX
	h5 = aY
	h6 = eN
	h7 = aY
	goto ej
B:
	n1 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	aX = h0
	aY = n1
	eN = h1
	goto A
C:
	n0 = *(*int32)(unsafe.Add(a, uint32(L+12)))
	h0 = n0
	h1 = hZ
	goto B
ei:
	nZ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	hZ = nZ
	goto C
aN:
	h8 = 0
	n3 = m.G1
	if n3 == 2 {
		goto ek
	}
	ca = 25332208
	am = 10
	h9 = h8
el:
	ob = m.G1
	if ob == 2 {
		goto em
	}
	cb = h8
en:
	oi = m.G1
	if oi == 0 {
		goto eo
	}
	D = h9
ep:
	ok = m.G1
	if ok == 0 {
		goto eq
	}
	eV = ca
er:
	ol = m.G1
	ib = 0
	if base.B2i32(ol == ib)|base.B2i32(cb == ib) != 0 {
		goto es
	}
et:
	on = m.G1
	if on == 0 {
		goto eu
	}
	cc = eV
D:
	oo = m.G1
	if oo == 0 {
		goto ev
	}
	cd = cc
ew:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(cb == 1) != 0 {
		goto ex
	}
	eW = cd
ey:
	ou = m.G1
	if ou == 0 {
		goto ez
	}
	ce = eW
	eX = am
eA:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(cb == 2) != 0 {
		goto eB
	}
	id = ce
eC:
	oy = m.G1
	if oy == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	oI = m.G1
	if oI == 1 {
		f = eP
		g = eQ
		h = C
		i = b8
		j = r
		k = eR
		l = eS
		n = b9
		o = e
		p = 2
		goto a
	}
	ig = ie
	goto aO
ek:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 12
	n7 = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(n7)))
	n8 = *(*int32)(unsafe.Add(a, uint32(eT)))
	n9 = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	ca = n8
	am = oa
	h9 = n9
	goto el
k:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = e0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = eY
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = D
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 12
	ie = 0
	goto E
em:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 4
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	cb = oh
	goto en
eo:
	oj = m.G0
	eU = oj - 32
	m.G0 = eU
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = 1610612736
	D = eU
	goto ep
eq:
	if ca != 0 {
		cc = ca
		goto D
	}
	ia = 25404899
	if am == 0 {
		cc = ia
		goto D
	}
	eV = ia
	goto er
es:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		eY = eV
		eZ = am
		e0 = 0
		goto k
	}
	goto et
eu:
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = am
	op = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = op
	oq = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+30)) = uint16(oq)
	cd = D + 4
	goto ew
ex:
	m.StepsLeft = b - 1
	os = Fn9558(m, cd)
	a = m.M
	b = m.StepsLeft
	ic = 1
	ot = m.G1
	if ot == ic {
		eY = cd
		eZ = am
		e0 = ic
		goto k
	}
	eW = os
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = eW
	ce = D + 4
	eX = D + 30
	goto eA
eB:
	m.StepsLeft = b - 1
	ow = Fn9532(m, 28519984, ce, eX)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		eY = ce
		eZ = eX
		e0 = 2
		goto k
	}
	id = ow
	goto eC
eD:
	m.G0 = D + 32
	ie = id
	goto E
aP:
	ih = b8
	ii = b9
	goto aQ
aS:
	if cf == 2 {
		goto eE
	}
	e2 = cf
eF:
	aa = base.B2i32(e2 == 0)
	q = e2
	goto aT
eE:
	e2 = A
	goto eF
aU:
	if aa != 0 {
		bH = U
		bI = A
		bJ = C
		bK = aa
		bL = r
		aR = q
		bM = w
		bN = V
		goto h
	}
	if q&3 != 0 {
		bH = U
		bI = A
		bJ = C
		bK = aa
		bL = r
		aR = q
		bM = w
		bN = V
		goto h
	}
	oM = *(*int32)(unsafe.Add(a, uint32(q)))
	if oM&31 != 5 {
		bH = U
		bI = A
		bJ = C
		bK = aa
		bL = r
		aR = q
		bM = w
		bN = V
		goto h
	}
	if A == 0 {
		bP = U
		aS = A
		bQ = C
		bR = aa
		bS = r
		bT = q
		bU = w
		bV = V
		goto i
	}
	if A&3 != 0 {
		bP = U
		aS = A
		bQ = C
		bR = aa
		bS = r
		bT = q
		bU = w
		bV = V
		goto i
	}
	oN = *(*int32)(unsafe.Add(a, uint32(A)))
	if oN&31 != 5 {
		bP = U
		aS = A
		bQ = C
		bR = aa
		bS = r
		bT = q
		bU = w
		bV = V
		goto i
	}
	if U == 2 {
		goto eG
	}
	e3 = U
eH:
	B = e3
	an = base.B2i32(C == 0)
	P = e3 & 1
	goto aV
eG:
	e3 = 3
	goto eH
aW:
	if an != 0 {
		at = B
		db = A
		f6 = an
		ab = P
		F = r
		u = q
		aK = w
		Q = V
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = A
	goto aX
aY:
	ik = 0
	oQ = m.G1
	if oQ == 2 {
		goto eI
	}
	cg = 25332208
	ao = 10
	il = ik
eJ:
	oY = m.G1
	if oY == 2 {
		goto eK
	}
	ch = ik
eL:
	o5 = m.G1
	if o5 == 0 {
		goto eM
	}
	E = il
eN:
	o7 = m.G1
	if o7 == 0 {
		goto eO
	}
	e6 = cg
eP:
	o8 = m.G1
	in = 0
	if base.B2i32(o8 == in)|base.B2i32(ch == in) != 0 {
		goto eQ
	}
eR:
	pa = m.G1
	if pa == 0 {
		goto eS
	}
	ci = e6
F:
	pb = m.G1
	if pb == 0 {
		goto eT
	}
	cj = ci
eU:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(ch == 1) != 0 {
		goto eV
	}
	e7 = cj
eW:
	ph = m.G1
	if ph == 0 {
		goto eX
	}
	ck = e7
	e8 = ao
eY:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(ch == 2) != 0 {
		goto eZ
	}
	ip = ck
e0:
	pl = m.G1
	if pl == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pv = m.G1
	if pv == 1 {
		f = B
		g = A
		h = an
		i = P
		j = r
		k = q
		l = w
		n = V
		o = e
		p = 3
		goto a
	}
	s = iq
	goto aZ
eI:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 12
	oU = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(e4)))
	oW = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	cg = oV
	ao = oX
	il = oW
	goto eJ
l:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = fb
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = e9
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = E
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 12
	iq = 0
	goto G
eK:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	ch = o4
	goto eL
eM:
	o6 = m.G0
	e5 = o6 - 32
	m.G0 = e5
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = 1610612736
	E = e5
	goto eN
eO:
	if cg != 0 {
		ci = cg
		goto F
	}
	im = 25404899
	if ao == 0 {
		ci = im
		goto F
	}
	e6 = im
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		e9 = e6
		fa = ao
		fb = 0
		goto l
	}
	goto eR
eS:
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ci
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ao
	pc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = pc
	pd = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+30)) = uint16(pd)
	cj = E + 4
	goto eU
eV:
	m.StepsLeft = b - 1
	pf = Fn9558(m, cj)
	a = m.M
	b = m.StepsLeft
	io = 1
	pg = m.G1
	if pg == io {
		e9 = cj
		fa = ao
		fb = io
		goto l
	}
	e7 = pf
	goto eW
eX:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = e7
	ck = E + 4
	e8 = E + 30
	goto eY
eZ:
	m.StepsLeft = b - 1
	pj = Fn9532(m, 28519984, ck, e8)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		e9 = ck
		fa = e8
		fb = 2
		goto l
	}
	ip = pj
	goto e0
e1:
	m.G0 = E + 32
	iq = ip
	goto G
a0:
	cl = A
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn7185(m, cl, w)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		f = B
		g = cl
		h = an
		i = P
		j = r
		k = q
		l = w
		n = s
		o = e
		p = 4
		goto a
	}
	goto a3
a4:
	cm = cl
	goto a5
a6:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(d == 5) != 0 {
		goto e2
	}
	ir = an
e3:
	x = ir
	goto a7
e2:
	m.StepsLeft = b - 1
	pC = Fn7484(m, B)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		f = B
		g = cm
		h = an
		i = P
		j = r
		k = q
		l = w
		n = s
		o = e
		p = 5
		goto a
	}
	ir = pC
	goto e3
a8:
	cn = cm
	goto a9
ba:
	co = 0
	pG = m.G1
	if pG == 2 {
		goto e4
	}
	aZ = cn
	is = co
	it = co
e5:
	pO = m.G1
	if pO == 2 {
		goto e6
	}
	a0 = co
e7:
	pV = m.G1
	if pV == 0 {
		goto e8
	}
	ap = is
	iw = co
	a1 = it
e9:
	pX = m.G1
	if pX == 0 {
		goto fa
	}
fb:
	pZ = m.G1
	ix = 0
	if base.B2i32(pZ == ix)|base.B2i32(a0 == ix) != 0 {
		goto fc
	}
	fe = ap
fd:
	p2 = m.G1
	if p2 == 0 {
		goto fe
	}
ff:
	cp = fe
fg:
	p3 = m.G1
	if p3 != 0 {
		goto fh
	}
	a2 = a1 + 12
fi:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(a0 == 1) != 0 {
		goto fj
	}
	cq = cp
fk:
	p7 = m.G1
	if p7 == 0 {
		goto fl
	}
	cr = cq
fm:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(a0 == 2) != 0 {
		goto fn
	}
fo:
	qb = m.G1
	if qb == 0 {
		goto fp
	}
	ff = cr
fq:
	qc = m.G1
	if qc == 0 {
		goto fr
	}
	fg = ff
fs:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(a0 == 3) != 0 {
		goto ft
	}
fu:
	qf = m.G1
	if qf == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	qp = m.G1
	if qp == 1 {
		f = B
		g = cn
		h = x
		i = P
		j = r
		k = q
		l = w
		n = s
		o = e
		p = 6
		goto a
	}
	iB = iA
	goto bb
e4:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(fd)))
	pM = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	aZ = pL
	is = pM
	it = pN
	goto e5
b:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = cu
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cs
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = a1
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 12
	iA = 0
	goto H
e6:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	a0 = pU
	goto e7
e8:
	pW = m.G0
	iu = pW - 16
	m.G0 = iu
	iv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ap = iv
	iw = base.B2i32(iv == 0)
	a1 = iu
	goto e9
fa:
	if iw != 0 {
		goto I
	}
	if ap&3 != 0 {
		goto I
	}
	pY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if pY&31 == 5 {
		cp = ap
		goto fg
	}
I:
	goto fb
fc:
	m.StepsLeft = b - 1
	p0 = Fn7699(m, ap, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		cs = aZ
		ct = ap
		cu = 0
		goto b
	}
	fe = p0
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe
	goto ff
fh:
	a2 = aZ
	goto fi
fj:
	m.StepsLeft = b - 1
	p5 = Fn9659(m, cp, a2)
	a = m.M
	b = m.StepsLeft
	iy = 1
	p6 = m.G1
	if p6 == iy {
		cs = a2
		ct = cp
		cu = iy
		goto b
	}
	cq = p5
	goto fk
fl:
	if cq != 0 {
		ff = cq
		goto fq
	}
	iz = *(*int32)(unsafe.Add(a, _consts[22]))
	p8 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if p8 != 0 {
		fg = iz
		goto fs
	}
	cr = iz
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn5099(m, cr, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		cs = a2
		ct = cr
		cu = 2
		goto b
	}
	goto fo
fp:
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	m.G0 = a1 + 16
	iA = ff
	goto H
ft:
	m.StepsLeft = b - 1
	Fn5099(m, fg, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		cs = a2
		ct = fg
		cu = 3
		goto b
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	fi = iB
	goto bd
be:
	if fi != 0 {
		fj = w
		goto J
	}
	if r&3 != 0 {
		fj = w
		goto J
	}
	iC = 1
	iD = *(*int32)(unsafe.Add(a, uint32(r)))
	qs = base.B2i32(iD&31 == 11)
	if iD&31 == 11 {
		iO = qs
		ar = iC
		goto bk
	}
	fj = iC
J:
	cv = c + 236
	fk = fj
	goto bf
bg:
	fl = 0
	qu = m.G1
	if qu == 2 {
		goto fw
	}
	cw = cv
	iF = fl
fx:
	qB = m.G1
	if qB == 2 {
		goto fy
	}
	iG = fl
fz:
	qI = m.G1
	if qI == 0 {
		goto fA
	}
	aq = iF
	iI = fl
fB:
	qJ = m.G1
	if qJ == 0 {
		goto fC
	}
fD:
	qL = m.G1
	iJ = 0
	if base.B2i32(qL == iJ)|base.B2i32(iG == iJ) != 0 {
		goto fE
	}
	fm = aq
fF:
	qO = m.G1
	if qO == 0 {
		goto fG
	}
fH:
	iK = fm
fI:
	qP = m.G1
	if qP == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	qZ = m.G1
	if qZ == 1 {
		f = B
		g = cv
		h = x
		i = P
		j = r
		k = q
		l = fk
		n = s
		o = e
		p = 7
		goto a
	}
	fn = iM
	goto bh
fw:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 8
	qy = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(qy)))
	qz = *(*int32)(unsafe.Add(a, uint32(iE)))
	qA = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	cw = qz
	iF = qA
	goto fx
fK:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = 0
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = cw
	*(*int32)(unsafe.Add(a, uint32(iL)+4)) = aq
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 8
	iM = 0
	goto K
fy:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	iG = qH
	goto fz
fA:
	iH = *(*int32)(unsafe.Add(a, uint32(cw)))
	aq = iH
	iI = base.B2i32(iH == 0)
	goto fB
fC:
	if iI != 0 {
		goto L
	}
	if aq&3 != 0 {
		goto L
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if qK&31 == 5 {
		iK = aq
		goto fI
	}
L:
	goto fD
fE:
	m.StepsLeft = b - 1
	qM = Fn7699(m, aq, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		goto fK
	}
	fm = qM
	goto fF
fG:
	*(*int32)(unsafe.Add(a, uint32(cw))) = fm
	goto fH
fJ:
	iM = iK
	goto K
bi:
	iN = fk
	goto bj
bl:
	cx = iO
	goto bm
bn:
	aC = 0
	q3 = m.G1
	if q3 == 2 {
		goto fL
	}
	aE = cx
	fo = aC
	iP = aC
	iQ = aC
	cy = aC
	cz = aC
fM:
	re = m.G1
	if re == 2 {
		goto fN
	}
	cA = aC
fO:
	rl = m.G1
	if rl == 0 {
		goto fP
	}
	cB = iP
	a3 = iQ
fQ:
	rn = m.G1
	iT = 0
	if base.B2i32(rn == iT)|base.B2i32(cA == iT) != 0 {
		goto fR
	}
	cC = fo
fS:
	rq = m.G1
	if rq == 0 {
		goto fT
	}
	a4 = aE
fU:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(cA == 1) != 0 {
		goto fV
	}
	cD = cC
fW:
	ru = m.G1
	if ru == 0 {
		goto fX
	}
	fp = cy
	fq = cz
fY:
	rv = m.G1
	if rv == 0 {
		goto fZ
	}
f0:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(cA == 2) != 0 {
		goto f1
	}
f2:
	ry = m.G1
	if ry == 0 {
		goto f3
	}
f4:
	rz = m.G1
	if rz != 0 {
		goto f5
	}
	iW = 1
f6:
	iX = iW
f7:
	rA = m.G1
	if rA == 0 {
		goto f8
	}
M:
	rB = m.G1
	if rB == 0 {
		goto f9
	}
N:
	rM = m.G1
	if rM == 1 {
		f = B
		g = cx
		h = x
		i = P
		j = r
		k = q
		l = ar
		n = s
		o = e
		p = 8
		goto a
	}
	goto bo
fL:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 24
	q7 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(q7)))
	q8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	q9 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	rb = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	rc = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	rd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = q8
	fo = rd
	iP = q9
	iQ = ra
	cy = rb
	cz = rc
	goto fM
m:
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = fv
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 4
	rI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fr
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ft
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = fu
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 24
	goto N
fN:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	cA = rk
	goto fO
fP:
	rm = m.G0
	iR = rm - 16
	m.G0 = iR
	iS = 0
	base.MemoryFill(m, aE, iS, int32(160))
	cB = iS
	a3 = iR
	goto fQ
fR:
	m.StepsLeft = b - 1
	ro = Fn11647(m)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		fr = aE
		fs = fo
		ft = cy
		fu = cz
		fv = 0
		goto m
	}
	cC = ro
	goto fS
fT:
	*(*int32)(unsafe.Add(a, uint32(aE))) = cC
	a4 = aE + 8
	goto fU
fV:
	m.StepsLeft = b - 1
	rs = Fn11904(m)
	a = m.M
	b = m.StepsLeft
	iU = 1
	rt = m.G1
	if rt == iU {
		fr = a4
		fs = cC
		ft = cy
		fu = cz
		fv = iU
		goto m
	}
	cD = rs
	goto fW
fX:
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD
	m.StepsLeft = b - 1
	iV = Fn7164(m)
	a = m.M
	b = m.StepsLeft
	fp = iV + 1
	fq = iV
	goto fY
fZ:
	switch fp {
	case 0:
		goto M
	case 1:
		iX = cB
		goto f7
	case 2:
		goto f4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fq
	goto f0
f1:
	m.StepsLeft = b - 1
	Fn5129(m, 25295066, a3)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		fr = a4
		fs = cD
		ft = fp
		fu = fq
		fv = 2
		goto m
	}
	goto f2
f3:
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	iW = cB
	goto f6
f8:
	m.StepsLeft = b - 1
	Fn11912(m, cD, iX)
	a = m.M
	b = m.StepsLeft
	goto M
f9:
	rC = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	Fn11911(m, rC, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + 16
	goto N
bp:
	rO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a5 = rO
	a6 = base.B2i32(P == 0)
	goto bq
br:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(d == 9) != 0 {
		goto ga
	}
	iY = B
gb:
	fw = iY
	goto bs
ga:
	m.StepsLeft = b - 1
	rR = Fn7484(m, B)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		f = B
		g = a5
		h = x
		i = a6
		j = r
		k = q
		l = ar
		n = s
		o = e
		p = 9
		goto a
	}
	iY = rR
	goto gb
bt:
	*(*int32)(unsafe.Add(a, uint32(a5+16))) = fw
	rU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cE = rU
	goto bu
bv:
	fx = 0
	rW = m.G1
	if rW == 2 {
		goto gc
	}
	cG = cE
	aG = 1
	fy = fx
	iZ = fx
gd:
	r5 = m.G1
	if r5 == 2 {
		goto ge
	}
	i0 = fx
gf:
	sc = m.G1
	if sc != 0 {
		goto gg
	}
	fz = base.B2i32(357913941 < uint32(aG))
gh:
	sd = m.G1
	if sd == 0 {
		goto gi
	}
	fA = fz
gj:
	se = m.G1
	i1 = 0
	if base.B2i32(se == i1)|base.B2i32(i0 == i1) != 0 {
		goto gk
	}
	i2 = fy
gl:
	sh = m.G1
	if sh == 0 {
		goto gm
	}
O:
	si = m.G1
	if si == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ss = m.G1
	if ss == 1 {
		f = cE
		g = a5
		h = x
		i = a6
		j = r
		k = q
		l = ar
		n = s
		o = e
		p = 10
		goto a
	}
	i4 = i3
	goto bw
gc:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 16
	r0 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	r2 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	r4 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = r1
	aG = r2
	fy = r4
	iZ = r3
	goto gd
gp:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = 0
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = fy
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 16
	i3 = 0
	goto P
ge:
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 - 4
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	i0 = sb
	goto gf
gg:
	fz = iZ
	goto gh
gi:
	if fz != 0 {
		goto O
	}
	fA = cG + 36
	goto gj
gk:
	m.StepsLeft = b - 1
	sf = Fn5677(m, aG, 12)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		goto gp
	}
	i2 = sf
	goto gl
gm:
	*(*int32)(unsafe.Add(a, uint32(fA))) = i2
	*(*int32)(unsafe.Add(a, uint32(cG+32))) = aG
	goto O
gn:
	i3 = base.B2i32(uint32(aG) < 357913942)
	goto P
bx:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+184)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(uint32(fB)>>9) & 1
	i5 = base.I32_extend16_s(fB<<8) >> 14
	cI = 0
	as = fB
	a7 = i5
	aH = i5 & 65535
	goto by
bz:
	switch aH {
	case 0:
		fE = cI
		goto bH
	case 1:
		jc = cI
		goto bE
	default:
	}
	i6 = base.B2i32(aH == 65535)
	if aH == 65535 {
		jh = i6
		ji = a7
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	fC = i6
	goto bA
bB:
	sw = m.G1
	if sw == 2 {
		goto gq
	}
	fD = 25295138
	cJ = c
gr:
	sD = m.G1
	if sD == 2 {
		goto gs
	}
	i8 = 0
gt:
	sK = m.G1
	if sK == 0 {
		goto gu
	}
gv:
	sM = m.G1
	ja = 0
	if base.B2i32(sM == ja)|base.B2i32(i8 == ja) != 0 {
		goto gw
	}
gx:
	sO = m.G1
	if sO == 0 {
		goto gy
	}
gz:
	sY = m.G1
	if sY == 1 {
		f = fC
		g = as
		h = x
		i = a7
		j = aH
		k = q
		l = ar
		n = s
		o = e
		p = 11
		goto a
	}
	goto bC
gq:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 8
	sA = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(sA)))
	sB = *(*int32)(unsafe.Add(a, uint32(i7)))
	sC = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	fD = sB
	cJ = sC
	goto gr
gA:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = 0
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = fD
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = cJ
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 8
	goto gz
gs:
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG - 4
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	i8 = sJ
	goto gt
gu:
	sL = m.G0
	i9 = sL - 16
	m.G0 = i9
	*(*int32)(unsafe.Add(a, uint32(i9)+12)) = cJ
	goto gv
gw:
	m.StepsLeft = b - 1
	Fn5127(m, fD, cJ)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		goto gA
	}
	goto gx
gy:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	jd = jc
	goto bG
bI:
	je = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fE != 0 {
		goto gB
	}
	jf = -1
gC:
	*(*uint8)(unsafe.Add(a, uint32(je+45))) = uint8(jf)
	jg = je
	goto bJ
gB:
	jf = 1
	goto gC
bL:
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	jj = 0
	s5 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if s5 != 0 {
		goto gD
	}
	jk = jj
gE:
	a8 = jk
	aI = s4
	ag = s3
	cK = base.B2i32(ar == jj)
	goto bM
gD:
	jk = c + 20
	goto gE
bN:
	if cK != 0 {
		cL = a8
		jl = cK
		goto bS
	}
	a9 = c + 24
	goto bO
bP:
	m.StepsLeft = b - 1
	s8 = Fn6937(m, a9, aI, ag, a8)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		f = a8
		g = as
		h = x
		i = aI
		j = ag
		k = q
		l = a9
		n = s
		o = e
		p = 12
		goto a
	}
	fF = s8
	goto bQ
bT:
	cM = jl
	goto bU
bV:
	m.StepsLeft = b - 1
	td = Fn6932(m, cM, aI, ag, cL)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		f = cL
		g = as
		h = x
		i = aI
		j = ag
		k = q
		l = cM
		n = s
		o = e
		p = 13
		goto a
	}
	jm = td
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = c + 236
	ba = base.B2i32(cN != 2)
	goto bY
bZ:
	if ba != 0 {
		bj = cN
		jO = as
		c2 = x
		c3 = ba
		c4 = ag
		c5 = q
		c6 = cO
		goto ck
	}
	bb = c + 56
	cP = base.B2i32(as&512 == 0)
	goto b0
b1:
	if cP != 0 {
		cT = cP
		ah = ba
		ai = ag
		aj = cO
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ti = *(*int32)(unsafe.Add(a, uint32(c)+96))
	tj = *(*int32)(unsafe.Add(a, uint32(ti+380)))
	tk = *(*int32)(unsafe.Add(a, _consts[62]))
	bc = *(*int32)(unsafe.Add(a, uint32(tk+560)))
	aJ = tj - 1
	tl = base.B2i32(aJ < 0)
	if aJ < 0 {
		cT = bc
		ah = tl
		ai = aJ
		aj = fG
		goto f
	}
	tm = base.B2i32(bc&-3 == 0)
	if bc&-3 == 0 {
		cT = bc
		ah = tm
		ai = aJ
		aj = fG
		goto f
	}
	tn = *(*int32)(unsafe.Add(a, _consts[62]))
	to = *(*int32)(unsafe.Add(a, uint32(tn+572)))
	if to&8 != 0 {
		goto gF
	}
	jn = aJ
gG:
	bd = bc
	cQ = jn
	cR = aJ
	be = fG
	goto b2
gF:
	jn = 0
	goto gG
b3:
	m.StepsLeft = b - 1
	tq = Fn10368(m, cQ)
	a = m.M
	b = m.StepsLeft
	tr = m.G1
	if tr == 1 {
		f = bb
		g = bd
		h = x
		i = cQ
		j = cR
		k = q
		l = be
		n = s
		o = e
		p = 14
		goto a
	}
	cS = tq
	goto b4
b5:
	m.StepsLeft = b - 1
	tt = Fn6067(m, bd, be, cS)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		f = bb
		g = bd
		h = x
		i = cS
		j = cR
		k = q
		l = be
		n = s
		o = e
		p = 15
		goto a
	}
	jo = tt
	goto b6
b7:
	tw = *(*int32)(unsafe.Add(a, uint32(c)+232))
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = jp
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = tw
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = jp
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = c + 184
	cU = c + 192
	cV = c + 16
	goto b8
b9:
	m.StepsLeft = b - 1
	ty = Fn5315(m, 3487, cU, cV)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		f = cU
		g = cV
		h = x
		i = ah
		j = ai
		k = q
		l = aj
		n = s
		o = e
		p = 16
		goto a
	}
	jq = ty
	goto ca
cb:
	tB = *(*int32)(unsafe.Add(a, uint32(c)+192))
	tC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = c + 24
	bf = tC
	bg = tB
	goto cc
cd:
	fH = 0
	tE = m.G1
	if tE == 2 {
		goto gH
	}
	y = cW
	jr = fH
	js = fH
gI:
	tM = m.G1
	if tM == 2 {
		goto gJ
	}
	fJ = fH
gK:
	tT = m.G1
	if tT == 0 {
		goto gL
	}
	cX = jr
	cY = js
gM:
	t2 = m.G1
	if t2 == 0 {
		goto gN
	}
	cZ = cY
gO:
	t4 = m.G1
	jw = 0
	if base.B2i32(t4 == jw)|base.B2i32(fJ == jw) != 0 {
		goto gP
	}
gQ:
	jx = cZ
gR:
	t6 = m.G1
	if t6 == 0 {
		goto gS
	}
	fK = cX
	fL = jx
gT:
	t7 = m.G1
	if t7 == 0 {
		goto gU
	}
	fM = y
gV:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(fJ == 1) != 0 {
		goto gW
	}
n:
	uk = m.G1
	if uk == 1 {
		f = cW
		g = bf
		h = x
		i = ah
		j = ai
		k = bg
		l = aj
		n = s
		o = e
		p = 17
		goto a
	}
	goto ce
gH:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 12
	tI = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(tI)))
	tJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	tK = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	y = tJ
	jr = tL
	js = tK
	goto gI
Q:
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = jD
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 4
	ug = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = jA
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(fN)+8)) = jB
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 12
	goto n
gJ:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 4
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	fJ = tS
	goto gK
gL:
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(y+152))))
	if tU != 1 {
		goto R
	}
	tV = *(*int32)(unsafe.Add(a, uint32(y+116)))
	tW = *(*int32)(unsafe.Add(a, uint32(y+72)))
	m.StepsLeft = b - 1
	tX = Fn11973(m, tW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, tV, tX<<2)
	a = m.M
	b = m.StepsLeft
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(y+128))))
	if tY != 1 {
		goto R
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(y+120)))
	m.StepsLeft = b - 1
	Fn5766(m, tZ)
	a = m.M
	b = m.StepsLeft
R:
	jt = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if jt != 0 {
		goto gX
	}
gY:
	t0 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn11649(m, t0)
	a = m.M
	b = m.StepsLeft
	ju = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if ju != 0 {
		goto gZ
	}
g0:
	t1 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	m.StepsLeft = b - 1
	Fn11905(m, t1)
	a = m.M
	b = m.StepsLeft
	jv = *(*int32)(unsafe.Add(a, uint32(y+28)))
	cX = jv
	cY = base.B2i32(jv == 0)
	goto gM
gX:
	m.StepsLeft = b - 1
	Fn12015(m, jt)
	a = m.M
	b = m.StepsLeft
	goto gY
gZ:
	m.StepsLeft = b - 1
	Fn12307(m, ju)
	a = m.M
	b = m.StepsLeft
	goto g0
gN:
	if cY != 0 {
		jx = cY
		goto gR
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	cZ = t3
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn9614(m, cZ, cX)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		jA = y
		jB = cX
		jC = cZ
		jD = 0
		goto Q
	}
	goto gQ
gS:
	jy = *(*int32)(unsafe.Add(a, uint32(y+20)))
	fK = jy
	fL = base.B2i32(jy == 0)
	goto gT
gU:
	if fL != 0 {
		goto n
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	fM = t8
	goto gV
gW:
	m.StepsLeft = b - 1
	Fn9614(m, fM, fK)
	a = m.M
	b = m.StepsLeft
	jz = 1
	ua = m.G1
	if ua == jz {
		jA = fM
		jB = fK
		jC = fL
		jD = jz
		goto Q
	}
	goto n
cf:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jE = base.B2i32(c0 == 0)
	if c0 == 0 {
		f0 = c0
		da = bf
		f1 = jE
		f2 = ah
		f3 = ai
		f4 = bg
		f5 = aj
		goto cs
	}
	c1 = c0
	fO = jE
	goto cg
ch:
	fP = 0
	un = m.G1
	if un == 2 {
		goto g1
	}
	bh = c1
	jG = fP
g2:
	uu = m.G1
	if uu == 2 {
		goto g3
	}
	fQ = fP
g4:
	uB = m.G1
	if uB == 0 {
		goto g5
	}
	bi = jG
	jI = fP
g6:
	uD = m.G1
	if uD == 0 {
		goto g7
	}
g8:
	uE = m.G1
	jJ = 0
	if base.B2i32(uE == jJ)|base.B2i32(fQ == jJ) != 0 {
		goto g9
	}
ha:
	uG = m.G1
	if uG == 0 {
		goto hb
	}
hc:
	uH = m.G1
	if uH == 0 {
		goto hd
	}
	fR = bi
he:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(fQ == 1) != 0 {
		goto hf
	}
hg:
	uL = m.G1
	if uL == 0 {
		goto hh
	}
hi:
	uV = m.G1
	if uV == 1 {
		f = c1
		g = bf
		h = fO
		i = ah
		j = ai
		k = bg
		l = aj
		n = s
		o = e
		p = 18
		goto a
	}
	goto ci
g1:
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq - 8
	ur = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(ur)))
	us = *(*int32)(unsafe.Add(a, uint32(jF)))
	ut = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	bh = us
	jG = ut
	goto g2
S:
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = jM
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + 4
	uR = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = bh
	*(*int32)(unsafe.Add(a, uint32(jN)+4)) = jL
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 8
	goto hi
g3:
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux - 4
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	fQ = uA
	goto g4
g5:
	uC = m.G0
	jH = uC - 16
	m.G0 = jH
	bi = jH
	jI = base.B2i32(4294967287 < uint32(bh-9))
	goto g6
g7:
	if jI != 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	goto g8
g9:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, bi)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		jL = bi
		jM = 0
		goto S
	}
	goto ha
hb:
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	m.StepsLeft = b - 1
	uI = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	fR = uI
	goto he
hf:
	m.StepsLeft = b - 1
	Fn5308(m, fR, bh)
	a = m.M
	b = m.StepsLeft
	jK = 1
	uK = m.G1
	if uK == jK {
		jL = fR
		jM = jK
		goto S
	}
	goto hg
hh:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	bk = jO
	goto cm
cn:
	fS = 0
	uZ = m.G1
	if uZ == 2 {
		goto hj
	}
	z = bk
	jP = fS
	jQ = fS
hk:
	u7 = m.G1
	if u7 == 2 {
		goto hl
	}
	fU = fS
hm:
	ve = m.G1
	if ve == 0 {
		goto hn
	}
	c7 = jP
	c8 = jQ
ho:
	vn = m.G1
	if vn == 0 {
		goto hp
	}
	c9 = c8
hq:
	vp = m.G1
	jU = 0
	if base.B2i32(vp == jU)|base.B2i32(fU == jU) != 0 {
		goto hr
	}
hs:
	jV = c9
ht:
	vr = m.G1
	if vr == 0 {
		goto hu
	}
	fV = c7
	fW = jV
hv:
	vs = m.G1
	if vs == 0 {
		goto hw
	}
	fX = z
hx:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(fU == 1) != 0 {
		goto hy
	}
o:
	vF = m.G1
	if vF == 1 {
		f = bj
		g = bk
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = s
		o = e
		p = 19
		goto a
	}
	goto co
hj:
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 - 12
	u3 = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(u3)))
	u4 = *(*int32)(unsafe.Add(a, uint32(fT)))
	u5 = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	u6 = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	z = u4
	jP = u6
	jQ = u5
	goto hk
T:
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = j1
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA + 4
	vB = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = jY
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = j0
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = jZ
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 12
	goto o
hl:
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va - 4
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	fU = vd
	goto hm
hn:
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(z+152))))
	if vf != 1 {
		goto U
	}
	vg = *(*int32)(unsafe.Add(a, uint32(z+116)))
	vh = *(*int32)(unsafe.Add(a, uint32(z+72)))
	m.StepsLeft = b - 1
	vi = Fn11973(m, vh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, vg, vi<<2)
	a = m.M
	b = m.StepsLeft
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(z+128))))
	if vj != 1 {
		goto U
	}
	vk = *(*int32)(unsafe.Add(a, uint32(z+120)))
	m.StepsLeft = b - 1
	Fn5766(m, vk)
	a = m.M
	b = m.StepsLeft
U:
	jR = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if jR != 0 {
		goto hz
	}
hA:
	vl = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn11649(m, vl)
	a = m.M
	b = m.StepsLeft
	jS = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if jS != 0 {
		goto hB
	}
hC:
	vm = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	Fn11905(m, vm)
	a = m.M
	b = m.StepsLeft
	jT = *(*int32)(unsafe.Add(a, uint32(z+28)))
	c7 = jT
	c8 = base.B2i32(jT == 0)
	goto ho
hz:
	m.StepsLeft = b - 1
	Fn12015(m, jR)
	a = m.M
	b = m.StepsLeft
	goto hA
hB:
	m.StepsLeft = b - 1
	Fn12307(m, jS)
	a = m.M
	b = m.StepsLeft
	goto hC
hp:
	if c8 != 0 {
		jV = c8
		goto ht
	}
	vo = *(*int32)(unsafe.Add(a, uint32(z+24)))
	c9 = vo
	goto hq
hr:
	m.StepsLeft = b - 1
	Fn9614(m, c9, c7)
	a = m.M
	b = m.StepsLeft
	vq = m.G1
	if vq == 1 {
		jY = z
		jZ = c7
		j0 = c9
		j1 = 0
		goto T
	}
	goto hs
hu:
	jW = *(*int32)(unsafe.Add(a, uint32(z+20)))
	fV = jW
	fW = base.B2i32(jW == 0)
	goto hv
hw:
	if fW != 0 {
		goto o
	}
	vt = *(*int32)(unsafe.Add(a, uint32(z+16)))
	fX = vt
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn9614(m, fX, fV)
	a = m.M
	b = m.StepsLeft
	jX = 1
	vv = m.G1
	if vv == jX {
		jY = fX
		jZ = fV
		j0 = fW
		j1 = jX
		goto T
	}
	goto o
cp:
	vH = m.G1
	if vH == 2 {
		goto hD
	}
	fZ = bj
hE:
	vO = m.G1
	vP = m.G1
	if vP == 2 {
		goto hF
	}
	j2 = 0
hG:
	if base.B2i32(vO == 0)|base.B2i32(j2 == 0) != 0 {
		goto hH
	}
hI:
	vX = m.G1
	if vX == 0 {
		goto hJ
	}
hK:
	v8 = m.G1
	if v8 == 1 {
		f = bj
		g = bk
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = s
		o = e
		p = 20
		goto a
	}
	goto cq
hD:
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK - 4
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	fZ = vN
	goto hE
hL:
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = 0
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	j3 = 4
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + j3
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = fZ
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 + j3
	goto hK
hF:
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS - 4
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	j2 = vV
	goto hG
hH:
	m.StepsLeft = b - 1
	Fn5297(m, fZ, 6, 10)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		goto hL
	}
	goto hI
hJ:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if da != 0 {
		goto hM
	}
	j4 = f4
hN:
	g1 = f0
	g2 = da
	g3 = f1
	g4 = f2
	g5 = f3
	d3 = j4
	g6 = f5
	g7 = s
	goto dw
hM:
	j4 = 0
	goto hN
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = db
	goto cw
cx:
	j5 = 0
	wd = m.G1
	if wd == 2 {
		goto hO
	}
	dc = 25332208
	au = 10
	j6 = j5
hP:
	wl = m.G1
	if wl == 2 {
		goto hQ
	}
	dd = j5
hR:
	ws = m.G1
	if ws == 0 {
		goto hS
	}
	G = j6
hT:
	wu = m.G1
	if wu == 0 {
		goto hU
	}
	f9 = dc
hV:
	wv = m.G1
	j8 = 0
	if base.B2i32(wv == j8)|base.B2i32(dd == j8) != 0 {
		goto hW
	}
hX:
	wx = m.G1
	if wx == 0 {
		goto hY
	}
	de = f9
V:
	wy = m.G1
	if wy == 0 {
		goto hZ
	}
	df = de
h0:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(dd == 1) != 0 {
		goto h1
	}
	ga = df
h2:
	wE = m.G1
	if wE == 0 {
		goto h3
	}
	dg = ga
	gb = au
h4:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(dd == 2) != 0 {
		goto h5
	}
	ka = dg
h6:
	wI = m.G1
	if wI == 0 {
		goto h7
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	wS = m.G1
	if wS == 1 {
		f = at
		g = db
		h = f6
		i = ab
		j = F
		k = u
		l = aK
		n = Q
		o = e
		p = 21
		goto a
	}
	t = kb
	goto cy
hO:
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg - 12
	wh = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(wh)))
	wi = *(*int32)(unsafe.Add(a, uint32(f7)))
	wj = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	dc = wi
	au = wk
	j6 = wj
	goto hP
p:
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = ge
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 4
	wO = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gc
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(gf)+8)) = G
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR + 12
	kb = 0
	goto W
hQ:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 4
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	dd = wr
	goto hR
hS:
	wt = m.G0
	f8 = wt - 32
	m.G0 = f8
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = 1610612736
	G = f8
	goto hT
hU:
	if dc != 0 {
		de = dc
		goto V
	}
	j7 = 25404899
	if au == 0 {
		de = j7
		goto V
	}
	f9 = j7
	goto hV
hW:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	ww = m.G1
	if ww == 1 {
		gc = f9
		gd = au
		ge = 0
		goto p
	}
	goto hX
hY:
	base.Wasm_trap_unreachable()
	for {
	}
hZ:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = au
	wz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = wz
	wA = 0
	*(*uint16)(unsafe.Add(a, uint32(G)+30)) = uint16(wA)
	df = G + 4
	goto h0
h1:
	m.StepsLeft = b - 1
	wC = Fn9558(m, df)
	a = m.M
	b = m.StepsLeft
	j9 = 1
	wD = m.G1
	if wD == j9 {
		gc = df
		gd = au
		ge = j9
		goto p
	}
	ga = wC
	goto h2
h3:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = ga
	dg = G + 4
	gb = G + 30
	goto h4
h5:
	m.StepsLeft = b - 1
	wG = Fn9532(m, 28519984, dg, gb)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		gc = dg
		gd = gb
		ge = 2
		goto p
	}
	ka = wG
	goto h6
h7:
	m.G0 = G + 32
	kb = ka
	goto W
cz:
	dh = f6
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn7185(m, dh, aK)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == 1 {
		f = at
		g = t
		h = dh
		i = ab
		j = F
		k = u
		l = aK
		n = Q
		o = e
		p = 22
		goto a
	}
	goto cC
cD:
	ac = dh
	goto cE
cF:
	wY = m.G1
	if base.B2i32(wY == 0)|base.B2i32(d == 23) != 0 {
		goto h8
	}
	kc = aK
h9:
	v = kc
	goto cG
h8:
	m.StepsLeft = b - 1
	wZ = Fn7484(m, at)
	a = m.M
	b = m.StepsLeft
	w0 = m.G1
	if w0 == 1 {
		f = at
		g = t
		h = ac
		i = ab
		j = F
		k = u
		l = aK
		n = Q
		o = e
		p = 23
		goto a
	}
	kc = wZ
	goto h9
cH:
	di = at
	goto cI
cJ:
	dj = 0
	w3 = m.G1
	if w3 == 2 {
		goto ia
	}
	bl = di
	kd = dj
	ke = dj
ib:
	xb = m.G1
	if xb == 2 {
		goto ic
	}
	bm = dj
id:
	xi = m.G1
	if xi == 0 {
		goto ie
	}
	av = kd
	kh = dj
	bn = ke
ig:
	xk = m.G1
	if xk == 0 {
		goto ih
	}
ii:
	xm = m.G1
	ki = 0
	if base.B2i32(xm == ki)|base.B2i32(bm == ki) != 0 {
		goto ij
	}
	gh = av
ik:
	xp = m.G1
	if xp == 0 {
		goto il
	}
im:
	dk = gh
in:
	xq = m.G1
	if xq != 0 {
		goto io
	}
	bo = bn + 12
ip:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(bm == 1) != 0 {
		goto iq
	}
	dl = dk
ir:
	xu = m.G1
	if xu == 0 {
		goto is
	}
	dm = dl
it:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(bm == 2) != 0 {
		goto iu
	}
iv:
	xy = m.G1
	if xy == 0 {
		goto iw
	}
	gi = dm
ix:
	xz = m.G1
	if xz == 0 {
		goto iy
	}
	gj = gi
iz:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(bm == 3) != 0 {
		goto iA
	}
iB:
	xC = m.G1
	if xC == 0 {
		goto iC
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	xM = m.G1
	if xM == 1 {
		f = di
		g = t
		h = ac
		i = ab
		j = F
		k = u
		l = v
		n = Q
		o = e
		p = 24
		goto a
	}
	km = kl
	goto cK
ia:
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 - 12
	w7 = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(w7)))
	w8 = *(*int32)(unsafe.Add(a, uint32(gg)))
	w9 = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	xa = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	bl = w8
	kd = w9
	ke = xa
	goto ib
c:
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = dp
	xF = m.G2
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = xH + 4
	xI = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = dn
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(gk)+8)) = bn
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL + 12
	kl = 0
	goto X
ic:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 4
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	bm = xh
	goto id
ie:
	xj = m.G0
	kf = xj - 16
	m.G0 = kf
	kg = *(*int32)(unsafe.Add(a, uint32(bl)))
	av = kg
	kh = base.B2i32(kg == 0)
	bn = kf
	goto ig
ih:
	if kh != 0 {
		goto Y
	}
	if av&3 != 0 {
		goto Y
	}
	xl = *(*int32)(unsafe.Add(a, uint32(av)))
	if xl&31 == 5 {
		dk = av
		goto in
	}
Y:
	goto ii
ij:
	m.StepsLeft = b - 1
	xn = Fn7699(m, av, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		dn = bl
		do = av
		dp = 0
		goto c
	}
	gh = xn
	goto ik
il:
	*(*int32)(unsafe.Add(a, uint32(bl))) = gh
	goto im
io:
	bo = bl
	goto ip
iq:
	m.StepsLeft = b - 1
	xs = Fn9659(m, dk, bo)
	a = m.M
	b = m.StepsLeft
	kj = 1
	xt = m.G1
	if xt == kj {
		dn = bo
		do = dk
		dp = kj
		goto c
	}
	dl = xs
	goto ir
is:
	if dl != 0 {
		gi = dl
		goto ix
	}
	kk = *(*int32)(unsafe.Add(a, _consts[22]))
	xv = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if xv != 0 {
		gj = kk
		goto iz
	}
	dm = kk
	goto it
iu:
	m.StepsLeft = b - 1
	Fn5099(m, dm, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		dn = bo
		do = dm
		dp = 2
		goto c
	}
	goto iv
iw:
	base.Wasm_trap_unreachable()
	for {
	}
iy:
	m.G0 = bn + 16
	kl = gi
	goto X
iA:
	m.StepsLeft = b - 1
	Fn5099(m, gj, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	xB = m.G1
	if xB == 1 {
		dn = bo
		do = gj
		dp = 3
		goto c
	}
	goto iB
iC:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	gl = km
	goto cM
cN:
	if gl != 0 {
		gm = ab
		goto Z
	}
	if F&3 != 0 {
		gm = ab
		goto Z
	}
	kn = 3522
	ko = *(*int32)(unsafe.Add(a, uint32(F)))
	xP = base.B2i32(ko&31 == 11)
	if ko&31 == 11 {
		gr = xP
		H = kn
		goto cT
	}
	gm = kn
Z:
	dq = c + 192
	gn = gm
	goto cO
cP:
	gp = 0
	xR = m.G1
	if xR == 2 {
		goto iD
	}
	dr = dq
	kq = gp
iE:
	xY = m.G1
	if xY == 2 {
		goto iF
	}
	kr = gp
iG:
	x5 = m.G1
	if x5 == 0 {
		goto iH
	}
	aw = kq
	kt = gp
iI:
	x6 = m.G1
	if x6 == 0 {
		goto iJ
	}
iK:
	x8 = m.G1
	ku = 0
	if base.B2i32(x8 == ku)|base.B2i32(kr == ku) != 0 {
		goto iL
	}
	gq = aw
iM:
	yb = m.G1
	if yb == 0 {
		goto iN
	}
iO:
	kv = gq
iP:
	yc = m.G1
	if yc == 0 {
		goto iQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ym = m.G1
	if ym == 1 {
		f = dq
		g = t
		h = ac
		i = gn
		j = F
		k = u
		l = v
		n = Q
		o = e
		p = 25
		goto a
	}
	ky = kx
	goto cQ
iD:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 8
	xV = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(xV)))
	xW = *(*int32)(unsafe.Add(a, uint32(kp)))
	xX = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	dr = xW
	kq = xX
	goto iE
iR:
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = 0
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh + 4
	yi = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = dr
	*(*int32)(unsafe.Add(a, uint32(kw)+4)) = aw
	yj = m.G2
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yj))) = yl + 8
	kx = 0
	goto aa
iF:
	xZ = m.G2
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x1 - 4
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	kr = x4
	goto iG
iH:
	ks = *(*int32)(unsafe.Add(a, uint32(dr)))
	aw = ks
	kt = base.B2i32(ks == 0)
	goto iI
iJ:
	if kt != 0 {
		goto ab
	}
	if aw&3 != 0 {
		goto ab
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if x7&31 == 5 {
		kv = aw
		goto iP
	}
ab:
	goto iK
iL:
	m.StepsLeft = b - 1
	x9 = Fn7699(m, aw, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ya = m.G1
	if ya == 1 {
		goto iR
	}
	gq = x9
	goto iM
iN:
	*(*int32)(unsafe.Add(a, uint32(dr))) = gq
	goto iO
iQ:
	kx = kv
	goto aa
cR:
	kz = gn
	goto cS
cU:
	gs = 0
	yp = m.G1
	if yp == 2 {
		goto iS
	}
	gt = gs
	gu = gs
iT:
	yw = m.G1
	if yw == 2 {
		goto iU
	}
	gv = gs
iV:
	yD = m.G1
	kB = 0
	if base.B2i32(yD == kB)|base.B2i32(gv == kB) != 0 {
		goto iW
	}
	gw = gu
iX:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(gv == 1) != 0 {
		goto iY
	}
	ds = gt
iZ:
	yJ = m.G1
	if yJ == 0 {
		goto i0
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	yV = m.G1
	if yV == 1 {
		f = gr
		g = t
		h = ac
		i = H
		j = F
		k = u
		l = v
		n = Q
		o = e
		p = 26
		goto a
	}
	W = kI
	goto cV
iS:
	yq = m.G2
	yr = m.G2
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = ys - 8
	yt = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(yt)))
	yu = *(*int32)(unsafe.Add(a, uint32(kA)))
	yv = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	gt = yu
	gu = yv
	goto iT
ad:
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = kG
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ + 4
	yR = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = gt
	*(*int32)(unsafe.Add(a, uint32(kH)+4)) = kF
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU + 8
	kI = 0
	goto ac
iU:
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz - 4
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	gv = yC
	goto iV
iW:
	m.StepsLeft = b - 1
	yE = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		kF = gu
		kG = 0
		goto ad
	}
	gw = yE
	goto iX
iY:
	m.StepsLeft = b - 1
	yH = Fn5675(m, 0, 16, 27873964)
	a = m.M
	b = m.StepsLeft
	kC = 1
	yI = m.G1
	if yI == kC {
		kF = gw
		kG = kC
		goto ad
	}
	ds = yH
	goto iZ
i0:
	kD = ds + 20
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(ds+16))))
	if yK&1 != 0 {
		goto i1
	}
	yL = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = yL
i2:
	*(*int32)(unsafe.Add(a, uint32(kE))) = gw
	kI = ds
	goto ac
i1:
	kE = kD
	goto i2
cW:
	gx = 2
	dt = 0
	m.StepsLeft = b - 1
	yX = Fn7166(m, gx, t, t, gx, dt, dt, dt, dt, 28484352, gx)
	a = m.M
	b = m.StepsLeft
	yY = m.G1
	if yY == 1 {
		f = W
		g = t
		h = ac
		i = H
		j = F
		k = u
		l = v
		n = Q
		o = e
		p = 27
		goto a
	}
	ax = yX
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ax
	goto cZ
c0:
	bp = 0
	y1 = m.G1
	if y1 == 2 {
		goto i3
	}
	ad = W
	gy = ax
	gz = bp
	br = bp
	kJ = bp
i4:
	zb = m.G1
	if zb == 2 {
		goto i5
	}
	gA = bp
i6:
	zi = m.G1
	if zi != 0 {
		goto i7
	}
	aL = base.B2i32(ad == 0)
i8:
	zj = m.G1
	if zj == 0 {
		goto i9
	}
	kM = bp
	du = br
	dv = aL
ja:
	zl = m.G1
	if zl == 0 {
		goto jb
	}
jc:
	zm = m.G1
	kO = 0
	if base.B2i32(zm == kO)|base.B2i32(gA == kO) != 0 {
		goto jd
	}
je:
	zo = m.G1
	if zo == 0 {
		goto jf
	}
jg:
	zp = m.G1
	if zp == 0 {
		goto jh
	}
	dw = du
	dx = dv
q:
	zt = m.G1
	if base.B2i32(zt == 0)|base.B2i32(gA == 1) != 0 {
		goto ji
	}
jj:
	zv = m.G1
	if zv == 0 {
		goto jk
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	zF = m.G1
	if zF == 1 {
		f = W
		g = t
		h = ac
		i = H
		j = ax
		k = u
		l = v
		n = Q
		o = e
		p = 28
		goto a
	}
	kW = kV
	goto c1
i3:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 20
	y5 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	y7 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	y9 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	za = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	ad = y6
	gy = y7
	gz = y8
	br = za
	kJ = y9
	goto i4
af:
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = kU
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA + 4
	zB = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = kT
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = kS
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE + 20
	kV = 0
	goto ae
i5:
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze - 4
	zf = m.G2
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	gA = zh
	goto i6
i7:
	aL = kJ
	goto i8
i9:
	if aL != 0 {
		dw = br
		dx = aL
		goto q
	}
	if ad&3 != 0 {
		dw = br
		dx = aL
		goto q
	}
	zk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if zk&31 != 12 {
		dw = br
		dx = aL
		goto q
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	kL = kK & -2
	kM = kL
	du = kK
	dv = kL
	goto ja
jb:
	gB = kM
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gB == 27873964 {
		goto jg
	}
	kN = *(*int32)(unsafe.Add(a, uint32(gB+52)))
	if kN != 0 {
		gB = kN
		goto jl
	}
	goto jc
jd:
	m.StepsLeft = b - 1
	Fn5139(m, dv, 27873964)
	a = m.M
	b = m.StepsLeft
	zn = m.G1
	if zn == 1 {
		kS = du
		kT = dv
		kU = 0
		goto af
	}
	goto je
jf:
	base.Wasm_trap_unreachable()
	for {
	}
jh:
	kP = ad + 20
	if du&1 != 0 {
		goto jm
	}
	zq = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = zq
jn:
	zr = *(*int32)(unsafe.Add(a, uint32(kQ)))
	m.StepsLeft = b - 1
	zs = Fn8053(m, zr, gy, gz)
	a = m.M
	b = m.StepsLeft
	kV = ad
	goto ae
jm:
	kQ = kP
	goto jn
ji:
	m.StepsLeft = b - 1
	Fn5140(m, ad, 25217600)
	a = m.M
	b = m.StepsLeft
	kR = 1
	zu = m.G1
	if zu == kR {
		kS = dw
		kT = dx
		kU = kR
		goto af
	}
	goto jj
jk:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	zH = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	dy = base.B2i32(zH != 1)
	goto c3
c4:
	kX = zI
	goto c5
c6:
	zJ = m.G1
	if base.B2i32(zJ == 0)|base.B2i32(d == 29) != 0 {
		goto jo
	}
jp:
	goto c7
jo:
	dz = 0
	zK = m.G1
	if zK == 2 {
		goto jq
	}
	R = W
	bt = dz
	kY = dz
jr:
	zS = m.G1
	if zS == 2 {
		goto js
	}
	dA = dz
jt:
	zZ = m.G1
	if zZ != 0 {
		goto ju
	}
	aM = base.B2i32(R == 0)
jv:
	z0 = m.G1
	if z0 == 0 {
		goto jw
	}
	bu = bt
	bv = aM
	k1 = dz
jx:
	z2 = m.G1
	if z2 == 0 {
		goto jy
	}
jz:
	z3 = m.G1
	k3 = 0
	if base.B2i32(z3 == k3)|base.B2i32(dA == k3) != 0 {
		goto jA
	}
jB:
	z5 = m.G1
	if z5 == 0 {
		goto jC
	}
jD:
	z6 = m.G1
	if z6 == 0 {
		goto jE
	}
	dB = R
jF:
	z9 = m.G1
	if base.B2i32(z9 == 0)|base.B2i32(dA == 1) != 0 {
		goto jG
	}
jH:
	Ab = m.G1
	if Ab == 0 {
		goto ag
	}
	bw = dB
	dC = bu
	dD = bv
r:
	Ac = m.G1
	if base.B2i32(Ac == 0)|base.B2i32(dA == 2) != 0 {
		goto jI
	}
jJ:
	Ae = m.G1
	if Ae == 0 {
		goto jK
	}
ag:
	Ao = m.G1
	if Ao == 1 {
		f = W
		g = t
		h = dy
		i = H
		j = ax
		k = u
		l = v
		n = Q
		o = e
		p = 29
		goto a
	}
	goto jp
jq:
	zL = m.G2
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = zN - 12
	zO = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(zO)))
	zP = *(*int32)(unsafe.Add(a, uint32(gC)))
	zQ = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	zR = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	R = zP
	bt = zR
	kY = zQ
	goto jr
s:
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = gH
	Ah = m.G2
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = Aj + 4
	Ak = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gE
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = gG
	*(*int32)(unsafe.Add(a, uint32(gI)+8)) = gF
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An + 12
	goto ag
js:
	zT = m.G2
	zU = m.G2
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(zT))) = zV - 4
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	dA = zY
	goto jt
ju:
	aM = kY
	goto jv
jw:
	if aM != 0 {
		bw = R
		dC = bt
		dD = aM
		goto r
	}
	if R&3 != 0 {
		bw = R
		dC = bt
		dD = aM
		goto r
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if z1&31 != 12 {
		bw = R
		dC = bt
		dD = aM
		goto r
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(R+16)))
	k0 = kZ & -2
	bu = kZ
	bv = k0
	k1 = k0
	goto jx
jy:
	gD = k1
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gD == 27873964 {
		goto jD
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(gD+52)))
	if k2 != 0 {
		gD = k2
		goto jL
	}
	goto jz
jA:
	m.StepsLeft = b - 1
	Fn5139(m, bv, 27873964)
	a = m.M
	b = m.StepsLeft
	z4 = m.G1
	if z4 == 1 {
		gE = R
		gF = bu
		gG = bv
		gH = 0
		goto s
	}
	goto jB
jC:
	base.Wasm_trap_unreachable()
	for {
	}
jE:
	k4 = R + 20
	if bu&1 != 0 {
		goto jM
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = z7
jN:
	z8 = *(*int32)(unsafe.Add(a, uint32(k5)))
	dB = z8
	goto jF
jM:
	k5 = k4
	goto jN
jG:
	m.StepsLeft = b - 1
	Fn8054(m, dB)
	a = m.M
	b = m.StepsLeft
	k6 = 1
	Aa = m.G1
	if Aa == k6 {
		gE = dB
		gF = bu
		gG = bv
		gH = k6
		goto s
	}
	goto jH
jI:
	m.StepsLeft = b - 1
	Fn5140(m, bw, 25217600)
	a = m.M
	b = m.StepsLeft
	Ad = m.G1
	if Ad == 1 {
		gE = bw
		gF = dC
		gG = dD
		gH = 2
		goto s
	}
	goto jJ
jK:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = c + 236
	Aq = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ay = Ar
	ae = Aq
	goto c9
da:
	m.StepsLeft = b - 1
	At = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, W, ay, ae, v)
	a = m.M
	b = m.StepsLeft
	Au = m.G1
	if Au == 1 {
		f = W
		g = t
		h = ay
		i = H
		j = ax
		k = u
		l = v
		n = ae
		o = e
		p = 30
		goto a
	}
	N = At
	goto db
dc:
	dE = 0
	Aw = m.G1
	if Aw == 2 {
		goto jO
	}
	I = N
	k7 = dE
	aN = dE
	k8 = dE
jP:
	AF = m.G1
	if AF == 2 {
		goto jQ
	}
	gJ = dE
jR:
	AM = m.G1
	if AM == 0 {
		goto jS
	}
	aO = k7
	az = k8
jT:
	AN = m.G1
	if AN == 0 {
		goto jU
	}
	gK = aO
	bx = aN
	by = az
jV:
	AP = m.G1
	if AP == 0 {
		goto jW
	}
	gM = gK
jX:
	AQ = m.G1
	lb = 0
	if base.B2i32(AQ == lb)|base.B2i32(gJ == lb) != 0 {
		goto jY
	}
jZ:
	AS = m.G1
	if AS == 0 {
		goto j0
	}
	lc = gM
j1:
	AT = m.G1
	if AT == 0 {
		goto j2
	}
	le = I
	lf = lc
j3:
	gO = le
	dH = lf
	gP = bx
	gQ = by
ah:
	AV = m.G1
	if AV == 0 {
		goto j4
	}
	bz = gO
	dI = dH
	dJ = gP
	dK = gQ
t:
	AW = m.G1
	if base.B2i32(AW == 0)|base.B2i32(gJ == 1) != 0 {
		goto j5
	}
j6:
	AY = m.G1
	if AY == 0 {
		goto j7
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	A8 = m.G1
	if A8 == 1 {
		f = W
		g = t
		h = ay
		i = H
		j = N
		k = u
		l = v
		n = ae
		o = e
		p = 31
		goto a
	}
	S = lm
	goto dd
jO:
	Ax = m.G2
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(Ax))) = Az - 16
	AA = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(AA)))
	AB = *(*int32)(unsafe.Add(a, uint32(dF)))
	AC = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	AD = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	AE = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	I = AB
	k7 = AC
	aN = AE
	k8 = AD
	goto jP
aj:
	AZ = m.G2
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = ll
	A1 = m.G2
	A2 = m.G2
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	*(*int32)(unsafe.Add(a, uint32(A1))) = A3 + 4
	A4 = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = lh
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = li
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = lk
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = lj
	A5 = m.G2
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	*(*int32)(unsafe.Add(a, uint32(A5))) = A7 + 16
	lm = 0
	goto ai
jQ:
	AG = m.G2
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = AI - 4
	AJ = m.G2
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	gJ = AL
	goto jR
jS:
	aO = 0
	az = base.B2i32(I == 2)
	goto jT
jU:
	if az != 0 {
		gO = I
		dH = aO
		gP = aN
		gQ = az
		goto ah
	}
	if I == 0 {
		bz = I
		dI = aO
		dJ = aN
		dK = az
		goto t
	}
	if I&3 != 0 {
		bz = I
		dI = aO
		dJ = aN
		dK = az
		goto t
	}
	AO = *(*int32)(unsafe.Add(a, uint32(I)))
	if AO&31 != 12 {
		bz = I
		dI = aO
		dJ = aN
		dK = az
		goto t
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	la = k9 & -2
	gK = la
	bx = k9
	by = la
	goto jV
jW:
	dG = gK
j8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == 27874028 {
		lc = dG
		goto j1
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dG+52)))
	if gL != 0 {
		dG = gL
		goto j8
	}
	gM = gL
	goto jX
jY:
	m.StepsLeft = b - 1
	Fn5139(m, by, 27874028)
	a = m.M
	b = m.StepsLeft
	AR = m.G1
	if AR == 1 {
		lh = I
		li = gM
		lj = bx
		lk = by
		ll = 0
		goto aj
	}
	goto jZ
j0:
	base.Wasm_trap_unreachable()
	for {
	}
j2:
	ld = I + 20
	gN = bx & 1
	if gN != 0 {
		gO = gN
		dH = ld
		gP = bx
		gQ = by
		goto ah
	}
	AU = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = gN
	lf = AU
	goto j3
j4:
	lm = dH
	goto ai
j5:
	m.StepsLeft = b - 1
	Fn5140(m, bz, 25306954)
	a = m.M
	b = m.StepsLeft
	lg = 1
	AX = m.G1
	if AX == lg {
		lh = bz
		li = dI
		lj = dJ
		lk = dK
		ll = lg
		goto aj
	}
	goto j6
j7:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	if S == 0 {
		ec = S
		ed = t
		ee = ay
		ef = H
		eg = N
		eh = u
		ei = v
		ej = ae
		goto x
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if Ba == 0 {
		ec = S
		ed = t
		ee = ay
		ef = H
		eg = N
		eh = u
		ei = v
		ej = ae
		goto x
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	dM = base.B2i32(Bb&2 == 0)
	goto df
dg:
	if dM != 0 {
		dZ = dM
		d0 = H
		bE = ae
		goto g
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ak = Bd
	goto dh
di:
	dN = 0
	Bf = m.G1
	if Bf == 2 {
		goto j9
	}
	J = N
	ln = dN
	aP = dN
	lo = dN
ka:
	Bo = m.G1
	if Bo == 2 {
		goto kb
	}
	gR = dN
kc:
	Bv = m.G1
	if Bv == 0 {
		goto kd
	}
	aQ = ln
	aA = lo
ke:
	Bw = m.G1
	if Bw == 0 {
		goto kf
	}
	gS = aQ
	bA = aP
	bB = aA
kg:
	By = m.G1
	if By == 0 {
		goto kh
	}
	gU = gS
ki:
	Bz = m.G1
	lr = 0
	if base.B2i32(Bz == lr)|base.B2i32(gR == lr) != 0 {
		goto kj
	}
kk:
	BB = m.G1
	if BB == 0 {
		goto kl
	}
	ls = gU
km:
	BC = m.G1
	if BC == 0 {
		goto kn
	}
	lu = J
	lv = ls
ko:
	gW = lu
	dQ = lv
	gX = bA
	gY = bB
ak:
	BE = m.G1
	if BE == 0 {
		goto kp
	}
	bC = gW
	dR = dQ
	dS = gX
	dT = gY
u:
	BF = m.G1
	if base.B2i32(BF == 0)|base.B2i32(gR == 1) != 0 {
		goto kq
	}
kr:
	BH = m.G1
	if BH == 0 {
		goto ks
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	BR = m.G1
	if BR == 1 {
		f = S
		g = t
		h = ak
		i = H
		j = N
		k = u
		l = v
		n = ae
		o = e
		p = 32
		goto a
	}
	gZ = lC
	goto dj
j9:
	Bg = m.G2
	Bh = m.G2
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	*(*int32)(unsafe.Add(a, uint32(Bg))) = Bi - 16
	Bj = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(Bj)))
	Bk = *(*int32)(unsafe.Add(a, uint32(dO)))
	Bl = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Bm = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	Bn = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	J = Bk
	ln = Bl
	aP = Bn
	lo = Bm
	goto ka
am:
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = lB
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM + 4
	BN = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = lx
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = ly
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = lA
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = lz
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ + 16
	lC = 0
	goto al
kb:
	Bp = m.G2
	Bq = m.G2
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	*(*int32)(unsafe.Add(a, uint32(Bp))) = Br - 4
	Bs = m.G2
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)))
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	gR = Bu
	goto kc
kd:
	aQ = 0
	aA = base.B2i32(J == 2)
	goto ke
kf:
	if aA != 0 {
		gW = J
		dQ = aQ
		gX = aP
		gY = aA
		goto ak
	}
	if J == 0 {
		bC = J
		dR = aQ
		dS = aP
		dT = aA
		goto u
	}
	if J&3 != 0 {
		bC = J
		dR = aQ
		dS = aP
		dT = aA
		goto u
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if Bx&31 != 12 {
		bC = J
		dR = aQ
		dS = aP
		dT = aA
		goto u
	}
	lp = *(*int32)(unsafe.Add(a, uint32(J+16)))
	lq = lp & -2
	gS = lq
	bA = lp
	bB = lq
	goto kg
kh:
	dP = gS
kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP == 27874028 {
		ls = dP
		goto km
	}
	gT = *(*int32)(unsafe.Add(a, uint32(dP+52)))
	if gT != 0 {
		dP = gT
		goto kt
	}
	gU = gT
	goto ki
kj:
	m.StepsLeft = b - 1
	Fn5139(m, bB, 27874028)
	a = m.M
	b = m.StepsLeft
	BA = m.G1
	if BA == 1 {
		lx = J
		ly = gU
		lz = bA
		lA = bB
		lB = 0
		goto am
	}
	goto kk
kl:
	base.Wasm_trap_unreachable()
	for {
	}
kn:
	lt = J + 20
	gV = bA & 1
	if gV != 0 {
		gW = gV
		dQ = lt
		gX = bA
		gY = bB
		goto ak
	}
	BD = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = gV
	lv = BD
	goto ko
kp:
	lC = dQ
	goto al
kq:
	m.StepsLeft = b - 1
	Fn5140(m, bC, 25306954)
	a = m.M
	b = m.StepsLeft
	lw = 1
	BG = m.G1
	if BG == lw {
		lx = bC
		ly = dR
		lz = dS
		lA = dT
		lB = lw
		goto am
	}
	goto kr
ks:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	dV = *(*int32)(unsafe.Add(a, uint32(gZ+16)))
	BT = *(*int32)(unsafe.Add(a, _consts[62]))
	dW = *(*int32)(unsafe.Add(a, uint32(BT+560)))
	if dV < 0 {
		dZ = ak
		d0 = dV
		bE = dW
		goto g
	}
	if dW&-3 == 0 {
		dZ = ak
		d0 = dV
		bE = dW
		goto g
	}
	BU = *(*int32)(unsafe.Add(a, _consts[62]))
	BV = *(*int32)(unsafe.Add(a, uint32(BU+572)))
	if BV&8 != 0 {
		goto ku
	}
	lD = dV
kv:
	dX = lD
	bD = dW
	goto dl
ku:
	lD = 0
	goto kv
dm:
	m.StepsLeft = b - 1
	BX = Fn10368(m, dX)
	a = m.M
	b = m.StepsLeft
	BY = m.G1
	if BY == 1 {
		f = S
		g = t
		h = ak
		i = dX
		j = N
		k = u
		l = v
		n = bD
		o = e
		p = 33
		goto a
	}
	dY = BX
	goto dn
do:
	m.StepsLeft = b - 1
	B0 = Fn6067(m, bD, ak, dY)
	a = m.M
	b = m.StepsLeft
	B1 = m.G1
	if B1 == 1 {
		f = S
		g = t
		h = ak
		i = dY
		j = N
		k = u
		l = v
		n = bD
		o = e
		p = 34
		goto a
	}
	lE = B0
	goto dp
dq:
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	d1 = B3
	d2 = c + 24
	goto dr
ds:
	g0 = 0
	m.StepsLeft = b - 1
	B5 = Fn7166(m, N, t, d1, u, v, g0, g0, g0, d2, 2)
	a = m.M
	b = m.StepsLeft
	B6 = m.G1
	if B6 == 1 {
		f = S
		g = t
		h = d1
		i = d2
		j = N
		k = u
		l = v
		n = bE
		o = e
		p = 35
		goto a
	}
	lF = B5
	goto dt
du:
	m.StepsLeft = b - 1
	Fn7449(m, S)
	a = m.M
	b = m.StepsLeft
	goto dv
dx:
	g8 = 0
	B9 = m.G1
	if B9 == 2 {
		goto kw
	}
	al = d3
	lG = g8
	ha = g8
kx:
	Ch = m.G1
	if Ch == 2 {
		goto ky
	}
	bF = g8
kz:
	Co = m.G1
	if Co == 0 {
		goto kA
	}
	d4 = lG
kB:
	Cq = m.G1
	lH = 0
	if base.B2i32(Cq == lH)|base.B2i32(bF == lH) != 0 {
		goto kC
	}
	K = d4
kD:
	Ct = m.G1
	if Ct == 0 {
		goto kE
	}
	bG = ha
kF:
	Cw = m.G1
	if Cw == 0 {
		goto kG
	}
kH:
	Cx = m.G1
	if base.B2i32(Cx == 0)|base.B2i32(bF == 1) != 0 {
		goto kI
	}
v:
	Cz = m.G1
	if Cz != 0 {
		goto kJ
	}
	d5 = base.B2i32(K == 0)
kK:
	CA = m.G1
	if CA == 0 {
		goto kL
	}
kM:
	CC = m.G1
	if base.B2i32(CC == 0)|base.B2i32(bF == 2) != 0 {
		goto kN
	}
d:
	CE = m.G1
	if base.B2i32(CE == 0)|base.B2i32(bF == 3) != 0 {
		goto kO
	}
kP:
	CH = m.G1
	if CH == 0 {
		goto kQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	CR = m.G1
	if CR == 1 {
		f = g1
		g = g2
		h = g3
		i = g4
		j = g5
		k = d3
		l = g6
		n = g7
		o = e
		p = 36
		goto a
	}
	hc = lL
	goto dy
kw:
	Ca = m.G2
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cc - 12
	Cd = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(Cd)))
	Ce = *(*int32)(unsafe.Add(a, uint32(g9)))
	Cf = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	Cg = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	al = Ce
	lG = Cg
	ha = Cf
	goto kx
e:
	CI = m.G2
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = d9
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM + 4
	CN = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = d6
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(hb)+8)) = d8
	CO = m.G2
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = CQ + 12
	lL = 0
	goto an
ky:
	Ci = m.G2
	Cj = m.G2
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(Ci))) = Ck - 4
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	bF = Cn
	goto kz
kA:
	Cp = *(*int32)(unsafe.Add(a, _consts[66]))
	d4 = Cp
	goto kB
kC:
	m.StepsLeft = b - 1
	Cr = Fn5675(m, d4, 4, 27768804)
	a = m.M
	b = m.StepsLeft
	Cs = m.G1
	if Cs == 1 {
		d6 = al
		d7 = d4
		d8 = ha
		d9 = 0
		goto e
	}
	K = Cr
	goto kD
kE:
	lI = K + 20
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if Cu&1 != 0 {
		goto kR
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = Cv
kS:
	*(*int32)(unsafe.Add(a, uint32(lJ))) = al
	bG = base.B2i32(al == 0)
	goto kF
kR:
	lJ = lI
	goto kS
kG:
	if bG != 0 {
		goto v
	}
	if al&3 != 0 {
		goto v
	}
	goto kH
kI:
	m.StepsLeft = b - 1
	Fn5669(m, K, al)
	a = m.M
	b = m.StepsLeft
	lK = 1
	Cy = m.G1
	if Cy == lK {
		d6 = al
		d7 = K
		d8 = bG
		d9 = lK
		goto e
	}
	goto v
kJ:
	d5 = al
	goto kK
kL:
	if d5 != 0 {
		goto d
	}
	if K&3 != 0 {
		goto d
	}
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if CB&8 != 0 {
		goto d
	}
	goto kM
kN:
	m.StepsLeft = b - 1
	Fn10641(m, K)
	a = m.M
	b = m.StepsLeft
	CD = m.G1
	if CD == 1 {
		d6 = d5
		d7 = K
		d8 = bG
		d9 = 2
		goto e
	}
	goto d
kO:
	m.StepsLeft = b - 1
	CF = Fn8396(m, K)
	a = m.M
	b = m.StepsLeft
	CG = m.G1
	if CG == 1 {
		d6 = d5
		d7 = K
		d8 = bG
		d9 = 3
		goto e
	}
	goto kP
kQ:
	lL = K
	goto an
dz:
	m.G0 = c + 240
	m.StepsLeft = b
	return hc
dA:
	lM = 0
	CU = m.G1
	if CU == 2 {
		goto kT
	}
	bO = aR
	he = 5
	lN = lM
kU:
	C2 = m.G1
	if C2 == 2 {
		goto kV
	}
	hf = lM
kW:
	C9 = m.G1
	Da = m.G1
	if Da != 0 {
		goto kX
	}
	ea = base.B2i32(bO != 10)
kY:
	if ea != 0 {
		goto kZ
	}
	lO = 1
k0:
	if lO != 0 {
		goto k1
	}
k2:
	De = m.G1
	if De == 0 {
		goto k3
	}
	hg = ea
k4:
	Dg = m.G1
	if base.B2i32(Dg == 0)|base.B2i32(hf == 1) != 0 {
		goto k5
	}
k6:
	Di = m.G1
	if Di == 0 {
		goto k7
	}
k8:
	Ds = m.G1
	if Ds == 1 {
		f = bH
		g = bI
		h = bJ
		i = bK
		j = bL
		k = aR
		l = bM
		n = bN
		o = e
		p = 37
		goto a
	}
	goto dB
kT:
	CV = m.G2
	CW = m.G2
	CX = *(*int32)(unsafe.Add(a, uint32(CW)))
	*(*int32)(unsafe.Add(a, uint32(CV))) = CX - 12
	CY = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(CY)))
	CZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	C0 = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	C1 = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	bO = CZ
	he = C0
	lN = C1
	goto kU
ao:
	Dj = m.G2
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)))
	*(*int32)(unsafe.Add(a, uint32(Dk))) = lT
	Dl = m.G2
	Dm = m.G2
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	*(*int32)(unsafe.Add(a, uint32(Dl))) = Dn + 4
	Do = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(Do)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bO
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(hh)+8)) = lS
	Dp = m.G2
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dr + 12
	goto k8
kV:
	C3 = m.G2
	C4 = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	*(*int32)(unsafe.Add(a, uint32(C3))) = C5 - 4
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	hf = C8
	goto kW
kX:
	ea = lN
	goto kY
kZ:
	lO = C9
	goto k0
k1:
	Db = m.G1
	lP = 0
	if base.B2i32(Db == lP)|base.B2i32(hf == lP) != 0 {
		goto k9
	}
la:
	Dd = m.G1
	if Dd == 0 {
		goto lb
	}
	goto k2
k9:
	lQ = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, lQ)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		lS = ea
		lT = lQ
		goto ao
	}
	goto la
lb:
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	m.StepsLeft = b - 1
	Df = Fn5143(m, bO)
	a = m.M
	b = m.StepsLeft
	hg = Df
	goto k4
k5:
	m.StepsLeft = b - 1
	Fn5142(m, bO, hg, he)
	a = m.M
	b = m.StepsLeft
	lR = 1
	Dh = m.G1
	if Dh == lR {
		lS = hg
		lT = lR
		goto ao
	}
	goto k6
k7:
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	lU = 0
	Dv = m.G1
	if Dv == 2 {
		goto lc
	}
	bW = aS
	hj = 5
	lV = lU
ld:
	DD = m.G1
	if DD == 2 {
		goto le
	}
	hk = lU
lf:
	DK = m.G1
	DL = m.G1
	if DL != 0 {
		goto lg
	}
	eb = base.B2i32(bW != 10)
lh:
	if eb != 0 {
		goto li
	}
	lW = 1
lj:
	if lW != 0 {
		goto lk
	}
ll:
	DP = m.G1
	if DP == 0 {
		goto lm
	}
	hl = eb
ln:
	DR = m.G1
	if base.B2i32(DR == 0)|base.B2i32(hk == 1) != 0 {
		goto lo
	}
lp:
	DT = m.G1
	if DT == 0 {
		goto lq
	}
lr:
	D3 = m.G1
	if D3 == 1 {
		f = bP
		g = aS
		h = bQ
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = e
		p = 38
		goto a
	}
	goto dE
lc:
	Dw = m.G2
	Dx = m.G2
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dy - 12
	Dz = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(Dz)))
	DA = *(*int32)(unsafe.Add(a, uint32(hi)))
	DB = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	DC = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	bW = DA
	hj = DB
	lV = DC
	goto ld
ap:
	DU = m.G2
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = l4
	DW = m.G2
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DW))) = DY + 4
	DZ = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(DZ)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = bW
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(hm)+8)) = l3
	D0 = m.G2
	D1 = m.G2
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	*(*int32)(unsafe.Add(a, uint32(D0))) = D2 + 12
	goto lr
le:
	DE = m.G2
	DF = m.G2
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	*(*int32)(unsafe.Add(a, uint32(DE))) = DG - 4
	DH = m.G2
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	hk = DJ
	goto lf
lg:
	eb = lV
	goto lh
li:
	lW = DK
	goto lj
lk:
	DM = m.G1
	lX = 0
	if base.B2i32(DM == lX)|base.B2i32(hk == lX) != 0 {
		goto ls
	}
lt:
	DO = m.G1
	if DO == 0 {
		goto lu
	}
	goto ll
ls:
	lY = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, lY)
	a = m.M
	b = m.StepsLeft
	DN = m.G1
	if DN == 1 {
		l3 = eb
		l4 = lY
		goto ap
	}
	goto lt
lu:
	base.Wasm_trap_unreachable()
	for {
	}
lm:
	m.StepsLeft = b - 1
	DQ = Fn5143(m, bW)
	a = m.M
	b = m.StepsLeft
	hl = DQ
	goto ln
lo:
	m.StepsLeft = b - 1
	Fn5142(m, bW, hl, hj)
	a = m.M
	b = m.StepsLeft
	lZ = 1
	DS = m.G1
	if DS == lZ {
		l3 = hl
		l4 = lZ
		goto ap
	}
	goto lp
lq:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	m.StepsLeft = b - 1
	Fn7449(m, ec)
	a = m.M
	b = m.StepsLeft
	D6 = m.G0
	l5 = 16
	hn = D6 - l5
	m.G0 = hn
	m.StepsLeft = b - 1
	l6 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hn)+12)) = l6
	m.G0 = hn + l5
	D7 = *(*int32)(unsafe.Add(a, uint32(l6+76)))
	ek = D7
	goto dH
dI:
	D9 = m.G1
	if D9 == 2 {
		goto lv
	}
	ho = ek
lw:
	Eg = m.G1
	Eh = m.G1
	if Eh == 2 {
		goto lx
	}
	l7 = 0
ly:
	if base.B2i32(Eg == 0)|base.B2i32(l7 == 0) != 0 {
		goto lz
	}
lA:
	Ep = m.G1
	if Ep == 0 {
		goto lB
	}
lC:
	EA = m.G1
	if EA == 1 {
		f = ek
		g = ed
		h = ee
		i = ef
		j = eg
		k = eh
		l = ei
		n = ej
		o = e
		p = 39
		goto a
	}
	goto dJ
lv:
	Ea = m.G2
	Eb = m.G2
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)))
	*(*int32)(unsafe.Add(a, uint32(Ea))) = Ec - 4
	Ed = m.G2
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)))
	ho = Ef
	goto lw
lD:
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Er))) = 0
	Es = m.G2
	Et = m.G2
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	l8 = 4
	*(*int32)(unsafe.Add(a, uint32(Es))) = Eu + l8
	Ev = m.G2
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = ho
	Ex = m.G2
	Ey = m.G2
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	*(*int32)(unsafe.Add(a, uint32(Ex))) = Ez + l8
	goto lC
lx:
	Ei = m.G2
	Ej = m.G2
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	*(*int32)(unsafe.Add(a, uint32(Ei))) = Ek - 4
	El = m.G2
	Em = *(*int32)(unsafe.Add(a, uint32(El)))
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	l7 = En
	goto ly
lz:
	m.StepsLeft = b - 1
	Fn5297(m, ho, 6, 10)
	a = m.M
	b = m.StepsLeft
	Eo = m.G1
	if Eo == 1 {
		goto lD
	}
	goto lA
lB:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	ED = m.G1
	if ED == 2 {
		goto lE
	}
	el = hp
	hr = 1
	hs = 5
lF:
	EL = m.G1
	if EL == 2 {
		goto lG
	}
	ht = 0
lH:
	ES = m.G1
	mh = 0
	if base.B2i32(ES == mh)|base.B2i32(ht == mh) != 0 {
		goto lI
	}
	hu = el
lJ:
	EV = m.G1
	if base.B2i32(EV == 0)|base.B2i32(ht == 1) != 0 {
		goto lK
	}
lL:
	EX = m.G1
	if EX == 0 {
		goto lM
	}
lN:
	E7 = m.G1
	if E7 == 1 {
		f = hp
		g = l9
		h = ma
		i = mb
		j = mc
		k = md
		l = me
		n = mf
		o = mg
		p = 40
		goto a
	}
	goto dN
lE:
	EE = m.G2
	EF = m.G2
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EG - 12
	EH = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(EH)))
	EI = *(*int32)(unsafe.Add(a, uint32(hq)))
	EJ = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	EK = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	el = EI
	hr = EJ
	hs = EK
	goto lF
aq:
	EY = m.G2
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)))
	*(*int32)(unsafe.Add(a, uint32(EZ))) = mk
	E0 = m.G2
	E1 = m.G2
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(E0))) = E2 + 4
	E3 = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = mj
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(hv)+8)) = hs
	E4 = m.G2
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	*(*int32)(unsafe.Add(a, uint32(E4))) = E6 + 12
	goto lN
lG:
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO - 4
	EP = m.G2
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)))
	ht = ER
	goto lH
lI:
	m.StepsLeft = b - 1
	ET = Fn10881(m, el, hr, hs)
	a = m.M
	b = m.StepsLeft
	EU = m.G1
	if EU == 1 {
		mj = el
		mk = 0
		goto aq
	}
	hu = ET
	goto lJ
lK:
	m.StepsLeft = b - 1
	Fn5273(m, hu)
	a = m.M
	b = m.StepsLeft
	mi = 1
	EW = m.G1
	if EW == mi {
		mj = hu
		mk = mi
		goto aq
	}
	goto lL
lM:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8074(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, gg, gh, gi, gj, gk, j, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, b, dI, bx, dJ, by, cz, S, dK, T, D, dL int32
	var E, aA, F, gA, gB, gC, gD, gE, gF, gG, d, gH, gI, dM, cA, gJ int32
	var gK, bz, bA, e, A, gL, gM, dN, dO, dP, cB, cC, bB, gN, dQ, dR int32
	var gO, gP, cD, gQ, dS, dT, gR, dU, ai, dV, dW, gS, dX, dY, dZ, B int32
	var aj, N, aU, gT, cE, cF, d0, gU, bC, d1, gV, d2, d3, bD, gW, d4 int32
	var d5, gX, bE, gY, gZ, d6, d7, d8, cG, cH, bF, g0, cI, g1, g2, bG int32
	var g3, d9, g4, ea, eb, ec, Z, ed, g5, aV, cJ, bH, g6, ee, g7, ef int32
	var eg, eh, ei, aB, aC, aD, aE, g8, ej, ek, aF, cK, bI, g9, ha, bJ int32
	var hb, hc, el, em, en, cL, cM, bK, hd, eo, he, hf, bL, hg, ep, hh int32
	var eq, er, es, aa, et, hi, aW, cN, bM, hj, eu, hk, ev, ew, ex, ey int32
	var aX, aY, aZ, a0, hl, ez, eA, eB, eC, cO, a1, G, a2, a3, ab, aG int32
	var ac, hm, bN, bO, eD, cP, cQ, cR, eE, ak, U, a4, a5, aH, a6, aI int32
	var cS, cT, a7, hn, eF, ho, bP, cU, hp, hq, eG, hr, bQ, hs, eH, ht int32
	var hu, bR, hv, hw, eI, ad, eJ, hx, a8, eK, eL, hy, eM, eN, eO, eP int32
	var eQ, eR, a9, al, V, hz, eS, ba, cV, eT, eU, cW, hA, eV, hB, eW int32
	var eX, bS, cX, hC, hD, hE, bT, bU, cY, bV, bW, bX, cZ, bY, bZ, b0 int32
	var b1, b2, hF, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, hG int32
	var eY, eZ, e0, b3, bb, aJ, bc, aK, bd, ae, be, f, bf, g, am, hH int32
	var hI, b4, hJ, e1, e2, hK, e3, hL, e4, hM, b5, aL, aM, an, bg, ao int32
	var hN, hO, hP, b6, hQ, bh, dc, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var hR, fe, hS, hT, ff, fg, dd, hU, hV, fh, hW, bi, fi, hX, hY, fj int32
	var fk, de, hZ, h0, fl, h1, b7, bj, ap, aN, aO, aP, h2, h3, fm, h4 int32
	var h5, b8, b9, bk, h, h6, h7, h8, ca, h9, cb, ia, fn, af, O, C int32
	var H, k, df, fo, dg, bl, ib, ic, dh, id, cc, cd, ie, ig, fp, fq int32
	var fr, di, ce, ih, fs, ii, ij, dj, ik, il, ft, bm, fu, im, aQ, in int32
	var io, ip, fv, cf, fw, dk, cg, ch, iq, fx, ir, fy, is, ci, bn, aq int32
	var ar, it, iu, iv, cj, iw, bo, fz, ix, iy, fA, iz, fB, fC, fD, fE int32
	var dl, ag, fF, aR, iA, bp, iB, ck, cl, fG, fH, fI, iC, cm, fJ, iD int32
	var fK, as, cn, co, cp, aS, iE, iF, iG, iH, cq, cr, bq, iI, iJ, iK int32
	var br, iL, fL, fM, fN, dm, dn, do, fO, dp, dq, dr, ds, iM, iN, fP int32
	var dt, cs, iO, at, iP, iQ, iR, iS, iT, W, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, I, bs, du, ct, dv, fQ, fR, fS, dw, i3, i4, i5, i6 int32
	var i7, i8, i9, dx, ja, jb, fT, jc, jd, je, fU, fV, jf, jg, cu, cv int32
	var dy, dz, jh, fW, ji, jj, fX, jk, fY, jl, jm, fZ, jn, jo, jp, cw int32
	var dA, dB, dC, jq, jr, f0, js, f1, jt, f2, f3, f4, f5, f6, ju, jv int32
	var jw, jx, jy, jz, X, jA, jB, jC, jD, jE, au, J, av, aw, ax, P int32
	var Q, ay, K, az, R, Y, jF, f7, f8, f9, ga, gb, aT, bt, bu, bv int32
	var cx, bw, jG, dD, jH, cy, dE, jI, jJ, dF, dG, jK, jL, jM, jN, dH int32
	var jO, gc, jP, jQ, L, jR, jS, jT, gd, ge, gf, jU, jV, ah, jW, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, jX, jY, jZ, j0 int32
	var j1, j2, z, j3, j4, j5 int32
	var j6 int64
	i = 0
	gg = m.G1
	if gg == 2 {
		goto x
	}
	b = l0
	dI = i
	bx = i
	dJ = i
	by = i
	cz = i
	S = i
	dK = i
	T = i
	D = i
	dL = i
	E = i
	aA = i
	F = i
y:
	gA = m.G1
	if gA == 2 {
		goto z
	}
	d = i
A:
	gH = m.G1
	if gH == 0 {
		goto B
	}
	bz = dI
	bA = dJ
	e = dK
	A = dL
C:
	gL = m.G1
	if gL == 0 {
		goto D
	}
	cC = bA
	bB = cz
E:
	gN = m.G1
	dQ = 0
	if base.B2i32(gN == dQ)|base.B2i32(d == dQ) != 0 {
		goto F
	}
	cD = bz
G:
	gQ = m.G1
	if gQ == 0 {
		goto H
	}
	dU = cD
I:
	ai = dU
	dV = cC
	dW = bB
J:
	gS = m.G1
	if gS == 0 {
		goto K
	}
	B = bx
	aj = dV
	N = by
	aU = dW
L:
	gT = m.G1
	if gT == 0 {
		goto M
	}
	bD = ai
N:
	gW = m.G1
	if gW == 0 {
		goto O
	}
	bE = bD
P:
	gY = m.G1
	if gY == 0 {
		goto Q
	}
	cH = bE
	bF = aj
R:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 1) != 0 {
		goto S
	}
	bG = cH
T:
	g3 = m.G1
	if g3 == 0 {
		goto U
	}
	ea = bG
	eb = B
V:
	ec = ea
	Z = eb
	ed = bF
W:
	g5 = m.G1
	if g5 == 0 {
		goto X
	}
	eg = ec
	eh = ed
	ei = N
Y:
	aB = eg
	aC = Z
	aD = eh
	aE = ei
d:
	g8 = m.G1
	if g8 == 0 {
		goto Z
	}
	ek = aB
	aF = aC
	cK = aD
	bI = aE
aa:
	g9 = m.G1
	if g9 == 0 {
		goto ab
	}
	bJ = ek
ac:
	hb = m.G1
	if hb == 0 {
		goto ad
	}
	cM = bJ
	bK = cK
ae:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(d == 2) != 0 {
		goto af
	}
	bL = cM
ag:
	hg = m.G1
	if hg == 0 {
		goto ah
	}
	eq = bL
	er = aF
ai:
	es = eq
	aa = er
	et = bK
aj:
	hi = m.G1
	if hi == 0 {
		goto ak
	}
	ew = es
	ex = et
	ey = bI
al:
	aX = ew
	aY = aa
	aZ = ex
	a0 = ey
e:
	hl = m.G1
	if hl == 0 {
		goto am
	}
	ez = aU
	eA = T
	eB = A
	eC = aA
an:
	cO = aX
	a1 = aY
	G = aZ
	a2 = a0
	a3 = ez
	ab = eA
	aG = eB
	ac = eC
l:
	hm = m.G1
	if hm == 0 {
		goto ao
	}
	eE = cO
	ak = a2
	U = a3
	a4 = S
	a5 = ab
	aH = D
	a6 = aG
	aI = E
ap:
	cS = eE
	cT = a1
	a7 = F
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hn = m.G1
	if hn == 0 {
		goto aq
	}
	bP = cS
	cU = cT
ar:
	hp = m.G1
	if hp == 0 {
		goto as
	}
	bQ = cU
at:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 3) != 0 {
		goto au
	}
	bR = bP
av:
	hv = m.G1
	if hv == 0 {
		goto aw
	}
	eI = bR
ax:
	ad = eI
	eJ = bQ
ay:
	hx = m.G1
	if hx == 0 {
		goto az
	}
	eP = ad
	eQ = eJ
	eR = a7
aA:
	a9 = eP
	al = eQ
	V = eR
f:
	hz = m.G1
	if hz == 0 {
		goto aB
	}
	eU = a9
	cW = al
aC:
	hA = m.G1
	if hA == 0 {
		goto aD
	}
	bS = eU
	cX = G
aE:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(d == 4) != 0 {
		goto aF
	}
aG:
	hE = m.G1
	if hE == 0 {
		goto aH
	}
	bT = bS
	bU = cW
	cY = cX
	bV = ak
	bW = U
	bX = a4
	cZ = a5
	bY = aH
	bZ = a6
	b0 = aI
	b1 = ac
	b2 = V
n:
	hF = m.G1
	if hF == 0 {
		goto aI
	}
	c0 = bT
	c1 = bU
	c2 = cY
	c3 = bV
	c4 = bW
	c5 = bX
	c6 = cZ
	c7 = bY
	c8 = bZ
	c9 = b0
	da = b1
	db = b2
o:
	hG = m.G1
	if hG == 0 {
		goto aJ
	}
	eZ = c6
	e0 = da
aK:
	b3 = c0
	bb = c1
	aJ = c2
	bc = c3
	aK = c4
	bd = c5
	ae = eZ
	be = c7
	f = c8
	bf = c9
	g = e0
	am = db
h:
	hH = m.G1
	if hH == 0 {
		goto aL
	}
	b4 = b3
aM:
	hJ = m.G1
	if hJ == 0 {
		goto aN
	}
	b5 = b4
	aL = bb
	aM = bc
	an = bd
	bg = be
	ao = bf
aO:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 5) != 0 {
		goto aP
	}
	b6 = b5
aQ:
	hQ = m.G1
	if hQ == 0 {
		goto aR
	}
	e6 = b6
	e7 = bg
aS:
	e8 = e6
	e9 = aL
	fa = aM
	fb = an
	fc = e7
	fd = ao
aT:
	hR = m.G1
	if hR == 0 {
		goto aU
	}
	b7 = e8
	bj = e9
	ap = fa
	aN = fb
	aO = fc
	aP = fd
i:
	h2 = m.G1
	if h2 == 0 {
		goto aV
	}
	b8 = b7
	b9 = bj
	bk = aJ
	h = aK
aW:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(d == 6) != 0 {
		goto aX
	}
	ca = b9
aY:
	h9 = m.G1
	if h9 != 0 {
		goto aZ
	}
	cb = base.B2i32(ca <= 0)
a0:
	ia = m.G1
	if ia == 0 {
		goto a1
	}
	fn = cb
	af = bk
	O = ae
	C = aO
	H = aP
a2:
	k = fn
	df = ca
	fo = ap
	dg = aN
	bl = am
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ib = m.G1
	if ib == 0 {
		goto a4
	}
	cc = df
	cd = fo
a5:
	ie = m.G1
	if ie == 0 {
		goto a6
	}
	ce = cd
a7:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 7) != 0 {
		goto a8
	}
	dj = cc
a9:
	ik = m.G1
	if ik == 0 {
		goto ba
	}
	ft = dj
bb:
	bm = ft
	fu = ce
bc:
	im = m.G1
	if im == 0 {
		goto bd
	}
	dk = bm
	cg = fu
	ch = dg
be:
	iq = m.G1
	if iq == 0 {
		goto bf
	}
	ci = dk
	bn = cg
	aq = ch
	ar = bl
bg:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 8) != 0 {
		goto bh
	}
	cj = ci
bi:
	iw = m.G1
	if iw == 0 {
		goto bj
	}
	fB = k
	fC = cj
	fD = bn
bk:
	fE = fB
	dl = fC
	ag = fD
	fF = aq
	aR = ar
bl:
	iA = m.G1
	if iA == 0 {
		goto bm
	}
	as = fE
	cn = dl
	co = ag
	cp = fF
	aS = aR
j:
	iE = m.G1
	if iE == 0 {
		goto bn
	}
	cq = cn
	cr = co
	bq = cp
bo:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 9) != 0 {
		goto bp
	}
	br = cq
bq:
	iL = m.G1
	if iL == 0 {
		goto br
	}
	fM = cr
bs:
	fN = as
	dm = br
	dn = af
	do = fM
	fO = bq
	dp = O
	dq = C
	dr = H
	ds = aS
bt:
	iM = m.G1
	if iM == 0 {
		goto bu
	}
	dt = fN
	cs = fO
bv:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 10) != 0 {
		goto bw
	}
bx:
	jE = m.G1
	if jE == 0 {
		ah = cs
		goto b
	}
	au = dt
	J = dm
	av = dn
	aw = do
	ax = h
	P = cs
	Q = dp
	ay = dq
	K = f
	az = dr
	R = g
	Y = ds
c:
	jF = m.G1
	if jF == 0 {
		goto by
	}
	aT = au
	bt = av
	bu = aw
	bv = ax
	cx = ay
	bw = az
bz:
	jG = m.G1
	if jG == 0 {
		goto bA
	}
	cy = bu
	dE = cx
bB:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 11) != 0 {
		goto bC
	}
bD:
	dF = cy
	dG = dE
bE:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 12) != 0 {
		goto bF
	}
bG:
	jM = m.G1
	if jM == 0 {
		goto bH
	}
	dH = dF
bI:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(d == 13) != 0 {
		goto bJ
	}
	L = aT
bK:
	jR = m.G1
	if jR == 0 {
		goto bL
	}
bM:
	ah = P
b:
	jW = m.G1
	if jW == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 56
	gk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(j)))
	gm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(j)+24))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(j)+36))
	gv = *(*int32)(unsafe.Add(a, uint32(j)+40))
	gw = *(*int32)(unsafe.Add(a, uint32(j)+44))
	gx = *(*int32)(unsafe.Add(a, uint32(j)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(j)+52))
	gz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = gl
	dI = gz
	bx = gm
	dJ = gn
	by = gp
	cz = gq
	S = gr
	dK = gs
	T = gt
	D = gu
	dL = gv
	E = gw
	aA = gx
	F = gy
	goto y
a:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = y
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = x
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 56
	m.StepsLeft = c
	return 0
z:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	d = gG
	goto A
B:
	gI = m.G0
	dM = gI - 32
	m.G0 = dM
	cA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	gJ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	gK = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bz = cA
	bA = base.B2i32(uint32(gK) <= uint32(cA))
	e = dM
	A = cA - gJ
	goto C
D:
	if bA != 0 {
		cB = bA
		goto p
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	dN = gM & 64
	if dN != 0 {
		cB = dN
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	dP = base.B2i32(uint32(dO) < 2)
	if uint32(dO) < 2 {
		ai = bz
		dV = dP
		dW = cz
		goto J
	}
	cB = dP
p:
	cC = cB
	bB = 1
	goto E
F:
	dR = 1
	m.StepsLeft = c - 1
	gO = Fn8061(m, b, dR)
	a = m.M
	c = m.StepsLeft
	gP = m.G1
	if gP == dR {
		l = bz
		n = bx
		o = cC
		p = by
		q = bB
		r = S
		s = T
		t = D
		u = A
		v = E
		w = aA
		x = F
		y = 0
		goto a
	}
	cD = gO
	goto G
H:
	dS = 0
	dT = base.B2i32(cD == dS)
	if dT != dS {
		gR = *(*int32)(unsafe.Add(a, uint32(b+40)))
		dU = gR
		goto I
	}
	c0 = dT
	c1 = bx
	c2 = -1
	c3 = by
	c4 = bB
	c5 = S
	c6 = T
	c7 = D
	c8 = A
	c9 = E
	da = aA
	db = F
	goto o
K:
	dX = 1
	dY = ai + dX
	*(*int32)(unsafe.Add(a, uint32(b+40))) = dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	B = dY
	aj = dZ
	N = base.B2i32(dZ != 13)
	aU = dX
	goto L
M:
	if N != 0 {
		bD = base.B2i32(aj == 126)
		goto N
	}
	cE = 1
	cF = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	gU = base.B2i32(uint32(d0) <= uint32(B))
	if uint32(d0) <= uint32(B) {
		bT = ai
		bU = B
		cY = gU
		bV = N
		bW = cE
		bX = S
		cZ = T
		bY = D
		bZ = A
		b0 = E
		b1 = cF
		b2 = F
		goto n
	}
	bC = 10
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	gV = base.B2i32(d1 != bC)
	if d1 != bC {
		bT = ai
		bU = gV
		cY = bC
		bV = N
		bW = cE
		bX = S
		cZ = T
		bY = D
		bZ = A
		b0 = E
		b1 = cF
		b2 = F
		goto n
	}
	d2 = b + 40
	d3 = ai + 2
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	c0 = d3
	c1 = d2
	c2 = bC
	c3 = N
	c4 = cE
	c5 = S
	c6 = T
	c7 = D
	c8 = A
	c9 = E
	da = cF
	db = F
	goto o
O:
	if bD != 0 {
		ek = bD
		aF = B
		cK = aj
		bI = N
		goto aa
	}
	d4 = base.B2i32(aj == 45)
	if d4 != 0 {
		gX = *(*int32)(unsafe.Add(a, uint32(b+44)))
		bE = base.B2i32(uint32(gX) <= uint32(B))
		goto P
	}
	d5 = 0
	cO = d4
	a1 = B
	G = aj
	a2 = N
	a3 = aU
	ab = d5
	aG = A
	ac = d5
	goto l
Q:
	if bE != 0 {
		cG = bE
		goto q
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	d6 = gZ & 64
	if d6 != 0 {
		cG = d6
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	d8 = base.B2i32(uint32(d7) < 2)
	if uint32(d7) < 2 {
		ec = d8
		Z = B
		ed = aj
		goto W
	}
	cG = d8
q:
	cH = cG
	bF = -1
	goto R
S:
	cI = 1
	m.StepsLeft = c - 1
	g1 = Fn8061(m, b, cI)
	a = m.M
	c = m.StepsLeft
	g2 = m.G1
	if g2 == cI {
		l = cH
		n = B
		o = bF
		p = N
		q = aU
		r = S
		s = T
		t = D
		u = A
		v = E
		w = aA
		x = F
		y = cI
		goto a
	}
	bG = g1
	goto T
U:
	if bG != 0 {
		aB = bG
		aC = B
		aD = bF
		aE = N
		goto d
	}
	d9 = b + 40
	g4 = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = d9
	eb = g4
	goto V
X:
	aV = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aV
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bH = base.B2i32(cJ != 13)
	if cJ != 13 {
		aB = aV
		aC = Z
		aD = cJ
		aE = bH
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if uint32(g6) <= uint32(aV) {
		goto bO
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	g7 = base.B2i32(ee != 10)
	if ee != 10 {
		aB = g7
		aC = Z
		aD = 13
		aE = bH
		goto d
	}
	ef = b + 40
	*(*int32)(unsafe.Add(a, uint32(ef))) = Z + 2
	eg = ef
	eh = 10
	ei = bH
	goto Y
bO:
	aB = aV
	aC = Z
	aD = 13
	aE = bH
	goto d
Z:
	ej = 0
	cO = aB
	a1 = aC
	G = aD
	a2 = aE
	a3 = ej
	ab = 32
	aG = A + 1
	ac = ej
	goto l
ab:
	ha = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bJ = base.B2i32(uint32(ha) <= uint32(aF))
	goto ac
ad:
	if bJ != 0 {
		cL = bJ
		goto r
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	el = hc & 64
	if el != 0 {
		cL = el
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(b+32)))
	en = base.B2i32(uint32(em) < 2)
	if uint32(em) < 2 {
		es = en
		aa = aF
		et = cK
		goto aj
	}
	cL = en
r:
	cM = cL
	bK = -1
	goto ae
af:
	eo = 1
	m.StepsLeft = c - 1
	he = Fn8061(m, b, eo)
	a = m.M
	c = m.StepsLeft
	hf = m.G1
	if hf == eo {
		l = cM
		n = aF
		o = bK
		p = bI
		q = aU
		r = S
		s = T
		t = D
		u = A
		v = E
		w = aA
		x = F
		y = 2
		goto a
	}
	bL = he
	goto ag
ah:
	if bL != 0 {
		aX = bL
		aY = aF
		aZ = bK
		a0 = bI
		goto e
	}
	ep = b + 40
	hh = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = ep
	er = hh
	goto ai
ak:
	aW = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aW
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bM = base.B2i32(cN != 13)
	if cN != 13 {
		aX = aW
		aY = aa
		aZ = cN
		a0 = bM
		goto e
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if uint32(hj) <= uint32(aW) {
		goto bP
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	hk = base.B2i32(eu != 10)
	if eu != 10 {
		aX = hk
		aY = aa
		aZ = 13
		a0 = bM
		goto e
	}
	ev = b + 40
	*(*int32)(unsafe.Add(a, uint32(ev))) = aa + 2
	ew = ev
	ex = 10
	ey = bM
	goto al
bP:
	aX = aW
	aY = aa
	aZ = 13
	a0 = bM
	goto e
am:
	ez = 0
	eA = 32
	eB = A + 1
	eC = 2147483647
	goto an
ao:
	bN = 338
	bO = G - 34
	switch bO {
	case 0:
		goto bQ
	case 1, 2, 3, 4:
		b3 = bO
		bb = a1
		aJ = G
		bc = a2
		aK = a3
		bd = bN
		ae = ab
		be = D
		f = aG
		bf = E
		g = ac
		am = F
		goto h
	case 5:
		cP = bO
		cQ = bN
		cR = ab
		goto s
	default:
	}
	eD = base.B2i32(G != 96)
	if G != 96 {
		b3 = eD
		bb = a1
		aJ = G
		bc = a2
		aK = a3
		bd = bN
		ae = ab
		be = D
		f = aG
		bf = E
		g = ac
		am = F
		goto h
	}
	cP = eD
	cQ = 339
	cR = ab | 2
s:
	eE = cP
	ak = b + 44
	U = b + 40
	a4 = cQ
	a5 = cR
	aH = b + 240
	a6 = aG + 1
	aI = b + 32
	goto ap
bQ:
	cP = bO
	cQ = bN
	cR = ab | 2
	goto s
aq:
	eF = *(*int32)(unsafe.Add(a, uint32(U)))
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	bP = eF
	cU = base.B2i32(uint32(ho) <= uint32(eF))
	goto ar
as:
	if cU != 0 {
		goto t
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if hq&64 != 0 {
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	hr = base.B2i32(uint32(eG) < 2)
	if uint32(eG) < 2 {
		ad = bP
		eJ = hr
		goto ay
	}
t:
	bQ = -1
	goto at
au:
	eH = 1
	m.StepsLeft = c - 1
	ht = Fn8061(m, b, eH)
	a = m.M
	c = m.StepsLeft
	hu = m.G1
	if hu == eH {
		l = bP
		n = bQ
		o = G
		p = ak
		q = U
		r = a4
		s = a5
		t = aH
		u = a6
		v = aI
		w = ac
		x = a7
		y = 3
		goto a
	}
	bR = ht
	goto av
aw:
	if bR != 0 {
		a9 = bR
		al = bQ
		V = a7
		goto f
	}
	hw = *(*int32)(unsafe.Add(a, uint32(U)))
	eI = hw
	goto ax
az:
	a8 = ad + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if eK != 13 {
		a9 = ad
		al = eK
		V = a8
		goto f
	}
	eL = 13
	hy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(hy) <= uint32(a8) {
		a9 = ad
		al = eL
		V = a8
		goto f
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	eN = base.B2i32(eM != 10)
	if eM != 10 {
		a9 = ad
		al = eL
		V = eN
		goto f
	}
	eO = ad + 2
	*(*int32)(unsafe.Add(a, uint32(U))) = eO
	eP = eO
	eQ = 10
	eR = eN
	goto aA
aB:
	eS = base.B2i32(al != G)
	if eS == 0 {
		goto bR
	}
	ba = al + 1
	cV = base.B2i32(14 < uint32(ba))
	if 14 < uint32(ba) {
		cS = ba
		cT = cV
		a7 = V
		goto m
	}
	eT = base.B2i32(int32(1)<<(uint(ba)%32)&18433 == 0)
	if int32(1)<<(uint(ba)%32)&18433 == 0 {
		cS = eT
		cT = cV
		a7 = V
		goto m
	}
	eU = eT
	cW = cV
	goto aC
bR:
	au = eS
	J = 1
	av = G
	aw = ak
	ax = U
	P = a4
	Q = a5
	ay = aH
	K = a6
	az = aI
	R = ac
	Y = V
	goto c
aD:
	eV = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eV
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eV
	hB = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eW = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = hB - eW
	eX = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eX - eW
	bS = e + 16
	cX = eX
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn7851(m, b, bS, 25218278)
	a = m.M
	c = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		l = bS
		n = cW
		o = cX
		p = ak
		q = U
		r = a4
		s = a5
		t = aH
		u = a6
		v = aI
		w = ac
		x = V
		y = 4
		goto a
	}
	goto aG
aH:
	ah = -1
	goto b
aI:
	b3 = bT
	bb = bU
	aJ = 13
	bc = bV
	aK = bW
	bd = bX
	ae = 0
	be = bY
	f = bZ
	bf = b0
	g = b1
	am = b2
	goto h
aJ:
	eY = 0
	eZ = eY
	e0 = eY
	goto aK
aL:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	b4 = hI & 64
	goto aM
aN:
	if b4 != 0 {
		e8 = b4
		e9 = bb
		fa = bc
		fb = bd
		fc = be
		fd = bf
		goto aT
	}
	e1 = b + 156
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	hK = *(*int32)(unsafe.Add(a, uint32(e2+48)))
	e3 = b + 40
	hL = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = hL - 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	b5 = e2
	aL = e3
	aM = e1
	an = hM
	bg = e4
	ao = hK
	goto aO
aP:
	m.StepsLeft = c - 1
	hO = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, an, 13, b5)
	a = m.M
	c = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		l = b5
		n = aL
		o = aJ
		p = aM
		q = aK
		r = an
		s = ae
		t = bg
		u = f
		v = ao
		w = g
		x = am
		y = 5
		goto a
	}
	b6 = hO
	goto aQ
aR:
	if b6 != 0 {
		b7 = b6
		bj = aL
		ap = aM
		aN = an
		aO = bg
		aP = ao
		goto i
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dc = base.B2i32(bh == 95)
	if bh == 95 {
		b7 = bh
		bj = aL
		ap = aM
		aN = an
		aO = dc
		aP = ao
		goto i
	}
	e5 = base.B2i32(bh < 0)
	if bh < 0 {
		b7 = e5
		bj = aL
		ap = aM
		aN = an
		aO = dc
		aP = ao
		goto i
	}
	e6 = e5
	e7 = dc
	goto aS
aU:
	if aJ == -1 {
		goto g
	}
	fe = b + 240
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(fe))))
	hT = hS & 65471
	*(*uint16)(unsafe.Add(a, uint32(fe))) = uint16(hT)
	ff = b + 40
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	dd = fg - 1
	*(*int32)(unsafe.Add(a, uint32(ff))) = dd
	hU = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if uint32(dd) <= uint32(hU) {
		goto g
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if hV != 10 {
		goto g
	}
	fh = fg - 2
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if hW != 13 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = fh
g:
	bi = 0
	if aK != 0 {
		ah = bi
		goto b
	}
	fi = b + 240
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(fi))))
	hY = hX & 65471
	*(*uint16)(unsafe.Add(a, uint32(fi))) = uint16(hY)
	fj = b + 40
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	de = fk - 1
	*(*int32)(unsafe.Add(a, uint32(fj))) = de
	hZ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if uint32(de) <= uint32(hZ) {
		ah = bi
		goto b
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if h0 != 10 {
		ah = bi
		goto b
	}
	fl = fk - 2
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if h1 != 13 {
		ah = bi
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = fl
	ah = bi
	goto b
aV:
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	fm = b + 44
	h4 = *(*int32)(unsafe.Add(a, uint32(fm)))
	h5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b8 = h3 - 1
	b9 = h5
	bk = h4
	h = fm
	goto aW
aX:
	m.StepsLeft = c - 1
	h7 = Fn4668(m, b8, bk, b9)
	a = m.M
	c = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		l = b8
		n = b9
		o = bk
		p = ap
		q = h
		r = aN
		s = ae
		t = aO
		u = f
		v = aP
		w = g
		x = am
		y = 6
		goto a
	}
	ca = h7
	goto aY
aZ:
	cb = b8
	goto a0
a1:
	if cb != 0 {
		fN = cb
		dm = ca
		dn = bk
		do = ap
		fO = aN
		dp = ae
		dq = aO
		dr = aP
		ds = am
		goto bt
	}
	fn = b + 40
	af = b + 240
	O = ae | 2
	C = b + 156
	H = b + 32
	goto a2
a4:
	ic = *(*int32)(unsafe.Add(a, uint32(k)))
	dh = ic + df - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	id = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = dh
	cd = base.B2i32(uint32(id) <= uint32(dh))
	goto a5
a6:
	if cd != 0 {
		di = cd
		goto u
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	fp = ig & 64
	if fp != 0 {
		di = fp
		goto u
	}
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	fr = base.B2i32(uint32(fq) < 2)
	if uint32(fq) < 2 {
		bm = cc
		fu = fr
		goto bc
	}
	di = fr
u:
	ce = di
	goto a7
a8:
	fs = 1
	m.StepsLeft = c - 1
	ii = Fn8061(m, b, fs)
	a = m.M
	c = m.StepsLeft
	ij = m.G1
	if ij == fs {
		l = k
		n = cc
		o = af
		p = ce
		q = h
		r = dg
		s = O
		t = C
		u = f
		v = H
		w = g
		x = bl
		y = 7
		goto a
	}
	dj = ii
	goto a9
ba:
	if dj == 0 {
		il = *(*int32)(unsafe.Add(a, uint32(k)))
		ft = il
		goto bb
	}
	au = k
	J = 0
	av = af
	aw = ce
	ax = h
	P = 338
	Q = O
	ay = C
	K = f
	az = H
	R = g
	Y = bl
	goto c
bd:
	aQ = bm + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if in != 13 {
		cf = aQ
		goto k
	}
	io = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(io) <= uint32(aQ) {
		cf = aQ
		goto k
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ip != 10 {
		cf = aQ
		goto k
	}
	fv = bm + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = fv
	cf = fv
k:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	dk = fw
	cg = cf
	ch = fw & 64
	goto be
bf:
	if ch != 0 {
		fE = k
		dl = dk
		ag = cg
		fF = ch
		aR = bl
		goto bl
	}
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	ir = *(*int32)(unsafe.Add(a, uint32(fx+48)))
	fy = cg - 1
	is = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	ci = fx
	bn = fy
	aq = is
	ar = ir
	goto bg
bh:
	m.StepsLeft = c - 1
	iu = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, aq, 13, ci)
	a = m.M
	c = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		l = k
		n = ci
		o = af
		p = bn
		q = h
		r = aq
		s = O
		t = C
		u = f
		v = H
		w = g
		x = ar
		y = 8
		goto a
	}
	cj = iu
	goto bi
bj:
	if cj != 0 {
		as = k
		cn = cj
		co = bn
		cp = aq
		aS = ar
		goto j
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	fz = base.B2i32(bo == 95)
	if bo == 95 {
		as = k
		cn = bo
		co = fz
		cp = aq
		aS = ar
		goto j
	}
	ix = base.B2i32(bo < 0)
	if bo < 0 {
		as = k
		cn = ix
		co = fz
		cp = aq
		aS = ar
		goto j
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b+40)))
	fA = b + 240
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	fB = fA
	fC = iz
	fD = iy
	goto bk
bm:
	bp = ag - 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bp
	iB = dl & 65471
	*(*uint16)(unsafe.Add(a, uint32(b+240))) = uint16(iB)
	ck = 338
	cl = 0
	fG = *(*int32)(unsafe.Add(a, uint32(b+36)))
	fH = base.B2i32(uint32(bp) <= uint32(fG))
	if uint32(bp) <= uint32(fG) {
		au = bp
		J = cl
		av = fH
		aw = ag
		ax = h
		P = ck
		Q = O
		ay = C
		K = f
		az = H
		R = g
		Y = aR
		goto c
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	iC = base.B2i32(fI != 10)
	if fI != 10 {
		au = iC
		J = cl
		av = fH
		aw = ag
		ax = h
		P = ck
		Q = O
		ay = C
		K = f
		az = H
		R = g
		Y = aR
		goto c
	}
	cm = ag - 2
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	iD = base.B2i32(fJ != 13)
	if fJ != 13 {
		au = cm
		J = cl
		av = iD
		aw = ag
		ax = h
		P = ck
		Q = O
		ay = C
		K = f
		az = H
		R = g
		Y = aR
		goto c
	}
	fK = b + 40
	*(*int32)(unsafe.Add(a, uint32(fK))) = cm
	au = cm
	J = cl
	av = fK
	aw = ag
	ax = h
	P = ck
	Q = O
	ay = C
	K = f
	az = H
	R = g
	Y = aR
	goto c
bn:
	iF = *(*int32)(unsafe.Add(a, uint32(h)))
	iG = *(*int32)(unsafe.Add(a, uint32(C)))
	iH = *(*int32)(unsafe.Add(a, uint32(as)))
	cq = iH - 1
	cr = iF
	bq = iG
	goto bo
bp:
	m.StepsLeft = c - 1
	iJ = Fn4668(m, cq, cr, bq)
	a = m.M
	c = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		l = as
		n = cq
		o = af
		p = cr
		q = h
		r = bq
		s = O
		t = C
		u = f
		v = H
		w = g
		x = aS
		y = 9
		goto a
	}
	br = iJ
	goto bq
br:
	fL = base.B2i32(0 < br)
	if 0 < br {
		k = as
		df = br
		fo = fL
		dg = bq
		bl = aS
		goto a3
	}
	fM = fL
	goto bs
bu:
	iN = *(*int32)(unsafe.Add(a, uint32(b+156)))
	fP = *(*int32)(unsafe.Add(a, uint32(iN+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	dt = fP
	cs = 0
	goto bv
bw:
	at = 0
	iP = m.G1
	if iP == 2 {
		goto bS
	}
	I = b
	bs = at
	du = 25353559
	ct = e
	dv = at
	fQ = at
	fR = at
	fS = at
	dw = at
bT:
	i3 = m.G1
	if i3 == 2 {
		goto bU
	}
	dx = at
bV:
	ja = m.G1
	if ja == 0 {
		goto bW
	}
	cu = bs
	cv = fQ
	dy = fR
	dz = fS
bX:
	jh = m.G1
	fW = 0
	if base.B2i32(jh == fW)|base.B2i32(dx == fW) != 0 {
		goto bY
	}
	fX = cu
bZ:
	jk = m.G1
	if jk == 0 {
		goto b0
	}
	cw = I
	dA = fX
	dB = dv
	dC = dw
b1:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(dx == 1) != 0 {
		goto b2
	}
	f1 = cw
b3:
	jt = m.G1
	if jt == 0 {
		goto b4
	}
v:
	jD = m.G1
	if jD == 1 {
		l = dt
		n = dm
		o = dn
		p = do
		q = h
		r = cs
		s = dp
		t = dq
		u = f
		v = dr
		w = g
		x = ds
		y = 10
		goto a
	}
	goto bx
bS:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 36
	iT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(W)))
	iV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(W)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	iZ = *(*int32)(unsafe.Add(a, uint32(W)+24))
	i0 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	i1 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	i2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	I = iU
	bs = i2
	du = iV
	ct = iW
	dv = iX
	fQ = iY
	fR = iZ
	fS = i0
	dw = i1
	goto bT
w:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = f6
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = dy
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = dz
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = f5
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 36
	goto v
bU:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	dx = i9
	goto bV
bW:
	jb = m.G0
	fT = jb - 16
	m.G0 = fT
	if bs != 0 {
		goto b5
	}
	jd = *(*int32)(unsafe.Add(a, uint32(I+40)))
	je = *(*int32)(unsafe.Add(a, uint32(I+36)))
	fU = jd - je
	fV = I + 144
b6:
	jf = *(*int32)(unsafe.Add(a, uint32(fV)))
	jg = *(*int32)(unsafe.Add(a, uint32(I+180)))
	cu = jg
	cv = fT
	dy = fU
	dz = jf
	goto bX
b5:
	jc = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	fU = jc
	fV = bs + 8
	goto b6
bY:
	m.StepsLeft = c - 1
	ji = Fn6355(m, cu)
	a = m.M
	c = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f2 = I
		f3 = cu
		f4 = dv
		f5 = dw
		f6 = 0
		goto w
	}
	fX = ji
	goto bZ
b0:
	fY = I + 240
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	jm = jl | 4096
	*(*uint16)(unsafe.Add(a, uint32(fY))) = uint16(jm)
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = ct
	fZ = I + 260
	jn = *(*int32)(unsafe.Add(a, uint32(fZ)))
	jo = *(*int32)(unsafe.Add(a, uint32(I+152)))
	jp = *(*int32)(unsafe.Add(a, uint32(I+156)))
	cw = jp
	dA = fZ
	dB = jn
	dC = jo
	goto b1
b2:
	m.StepsLeft = c - 1
	jr = Fn5098(m, dB, dC, dz, dy, cw, du, ct)
	a = m.M
	c = m.StepsLeft
	f0 = 1
	js = m.G1
	if js == f0 {
		f2 = cw
		f3 = dA
		f4 = dB
		f5 = dC
		f6 = f0
		goto w
	}
	f1 = jr
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(dA))) = f1
	m.G0 = cv + 16
	goto v
by:
	f7 = b + 40
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = b + 36
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = f8 - (J + (K + ga))
	aT = f7
	bt = gb
	bu = ga
	bv = f9
	cx = f8
	bw = base.B2i32(gb != -1)
	goto bz
bA:
	if bw != 0 {
		dF = bu
		dG = cx
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cx - bu
	dD = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dD
	jH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = jH - bu
	cy = e + 16
	dE = dD
	goto bB
bC:
	m.StepsLeft = c - 1
	Fn7851(m, b, cy, 25218244)
	a = m.M
	c = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		l = aT
		n = J
		o = bt
		p = cy
		q = bv
		r = P
		s = Q
		t = dE
		u = K
		v = bw
		w = R
		x = Y
		y = 11
		goto a
	}
	goto bD
bF:
	m.StepsLeft = c - 1
	Fn7837(m, b, 356, 9115)
	a = m.M
	c = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		l = aT
		n = J
		o = bt
		p = dF
		q = bv
		r = P
		s = Q
		t = dG
		u = K
		v = bw
		w = R
		x = Y
		y = 12
		goto a
	}
	goto bG
bH:
	jN = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = jN
	dH = b + 8
	goto bI
bJ:
	gc = 1
	m.StepsLeft = c - 1
	jP = Fn5677(m, gc, 36)
	a = m.M
	c = m.StepsLeft
	jQ = m.G1
	if jQ == gc {
		l = aT
		n = J
		o = bt
		p = dH
		q = bv
		r = P
		s = Q
		t = dG
		u = K
		v = bw
		w = R
		x = Y
		y = 13
		goto a
	}
	L = jP
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(dH))) = L
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(jS)
	*(*uint8)(unsafe.Add(a, uint32(L)+21)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(L)+20)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bt
	jT = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = jT
	gd = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(bv)))
	gf = *(*int32)(unsafe.Add(a, uint32(gd+12)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K + ge - gf
	if gf == ge {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+116))) = R
	jV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jV
	goto bM
b7:
	jU = *(*int32)(unsafe.Add(a, uint32(b+60)))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = jU
	j6 = *(*int64)(unsafe.Add(a, uint32(b+52)))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = j6
	goto b8
bN:
	m.G0 = e + 32
	m.StepsLeft = c
	return ah
}
func Fn8088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, i4, i5, i6, i7, i8, ab, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var c, S, j, e4, e5, bH, bI, e6, bJ, ji, jj, jk, jl, jm, jn, jo int32
	var p, jp, jq, e7, e8, jr, bK, bL, q, js, jt, e9, fa, fb, dq, bM int32
	var ju, fc, fd, jv, jw, bN, jx, jy, fe, D, ff, jz, fg, fh, fi, T int32
	var K, U, e, jA, fj, jB, jC, fk, jD, jE, jF, jG, dr, jH, a2, ds int32
	var fl, fm, dt, aE, aF, jI, du, fn, bO, dv, fo, dw, dx, jJ, fp, jK int32
	var bP, jL, jM, fq, jN, dy, jO, jP, fr, fs, jQ, ft, jR, Q, jS, jT int32
	var jU, bQ, jV, jW, fu, fv, fw, dz, dA, jX, fx, jY, jZ, bR, j0, fy int32
	var j1, fz, fA, fB, B, j2, ac, am, aG, j3, fC, j4, fD, j5, fE, fF int32
	var dB, dC, ad, j6, dD, j7, j8, j9, ka, kb, bS, kc, kd, ke, kf, V int32
	var bT, fG, fH, kg, kh, ki, kj, kk, kl, km, fI, kn, fJ, ko, bU, dE int32
	var kp, kq, fK, kr, bV, ks, fL, kt, ku, fM, kv, kw, fN, bW, fO, kx int32
	var dF, fP, ky, kz, fQ, bX, kA, kB, kC, kD, kE, kF, kG, bY, kH, kI int32
	var kJ, dG, kK, an, kL, kM, bZ, kN, fR, kO, b0, aH, kP, fS, fT, b1 int32
	var kQ, dH, kR, kS, kT, kU, kV, b2, kW, kX, kY, kZ, W, b3, fU, fV int32
	var k0, k1, k2, k3, k4, k5, k6, fW, k7, fX, k8, b4, dI, k9, la, fY int32
	var lb, b5, lc, fZ, ld, le, f0, lf, lg, f1, b6, f2, lh, dJ, f3, li int32
	var lj, f4, b7, lk, ll, lm, ln, lo, lp, lq, b8, lr, ls, lt, dK, lu int32
	var dL, lv, b9, ca, lw, cb, lx, ly, lz, dM, lA, ag, aI, G, f5, lB int32
	var lC, a3, f6, lD, ao, lE, lF, lG, lH, lI, ap, lJ, lK, lL, lM, lN int32
	var lO, lP, aJ, f7, f8, f9, ga, gb, gc, lQ, lR, lS, lT, lU, lV, lW int32
	var dN, lX, lY, gd, ge, lZ, gf, l3, l4, cc, cd, a4, ce, dO, dP, l5 int32
	var gg, l6, l7, cf, l8, dQ, l9, ma, gh, dR, mb, gi, mc, md, dS, me int32
	var mf, mg, gj, gk, gl, gm, mh, mi, mj, mk, ml, mm, aq, mn, mo, mp int32
	var mq, mr, ms, gn, ar, cg, ch, mt, mu, mv, gp, dT, dU, gq, a5, a6 int32
	var ci, cj, a7, mw, dV, mx, my, mz, mA, mB, a8, mC, mD, mE, mF, mG int32
	var ck, cl, cm, a9, gr, mH, mI, mJ, mK, mL, mM, mN, dW, mO, mP, gs int32
	var mQ, mR, aK, gt, mS, mT, gu, gv, mU, mV, dX, mW, mX, mY, dY, dZ int32
	var d0, mZ, d1, m0, m1, m2, gw, gx, gy, gz, gA, m3, m4, m5, m6, m7 int32
	var m8, ba, m9, na, nb, nc, nd, cn, gB, co, cp, cq, ne, nf, gC, gD int32
	var gE, gF, gG, gH, gI, ng, C, ah, aa, gJ, cr, aL, cs, nh, ni, ct int32
	var nj, nk, gK, gL, gM, d2, d3, nl, gN, nm, nn, cu, no, gO, np, gP int32
	var gQ, gR, X, nq, ae, as, cv, gS, nr, gT, ns, gU, gV, cw, gW, d4 int32
	var cx, d5, gX, gY, bb, d6, nt, d7, gZ, g0, g, Y, H, bc, g1, cy int32
	var cz, nu, nv, cA, nw, nx, g2, g3, g4, d8, cB, ny, g5, nz, nA, cC int32
	var nB, nC, g6, ai, g7, nD, g8, d9, I, E, aM, nE, bd, cD, g9, nF int32
	var ha, nG, hb, hc, nH, cE, nI, hd, he, cF, nJ, ea, nK, nL, nM, nN int32
	var nO, cG, nP, nQ, nR, nS, Z, cH, hf, hg, nT, nU, nV, nW, nX, nY int32
	var nZ, hh, n0, hi, n1, cI, eb, n2, n3, hj, n4, cJ, n5, hk, n6, n7 int32
	var hl, n8, n9, hm, cK, hn, oa, ec, ho, ob, oc, hp, cL, od, oe, of int32
	var og, oh, oi, oj, cM, ok, ol, om, ed, on, ee, oo, cN, be, op, bf int32
	var oq, or, os, ef, ot, bg, hq, hr, bh, ou, hs, cO, cP, ov, at, ow int32
	var ox, oy, oz, oA, au, oB, oC, oD, oE, oF, oG, oH, aN, ht, hu, hv int32
	var hw, hx, hy, oI, oJ, oK, oL, oM, oN, oO, eg, oP, oQ, hz, hA, oR int32
	var hB, oS, oT, cQ, cR, bi, cS, eh, ei, oU, hC, oV, oW, cT, oX, ej int32
	var oY, oZ, hD, ek, o0, hE, o1, o2, el, o3, o4, o5, hF, hG, hH, hI int32
	var o6, o7, o8, o9, pa, pb, av, pc, pd, pe, pf, pg, bj, hJ, cU, cV int32
	var aw, cW, cX, cY, ph, pi, cZ, pj, ax, pk, pl, pm, pn, po, ay, pp int32
	var pq, pr, ps, pt, pu, pv, aO, hK, hL, hM, hN, hO, hP, pw, px, py int32
	var pz, pA, pB, pC, em, pD, pE, hQ, hR, pF, hS, pG, pH, c0, c1, bk int32
	var c2, en, eo, pI, hT, pJ, pK, c3, pL, ep, pM, pN, hU, eq, pO, hV int32
	var pP, pQ, er, pR, pS, pT, hW, hX, hY, hZ, pU, pV, pW, pX, pY, pZ int32
	var az, p0, p1, p2, p3, p4, h0, h1, h2, h3, h4, h5, h6, h7, p5, aj int32
	var ak, aP, bl, bm, bn, F, L, p6, h8, aA, N, J, R, p7, p8, p9 int32
	var O, P, qa, c4, qb, bo, qc, es, qd, qe, qf, qg, qh, bp, qi, qj int32
	var qk, ql, qm, c5, c6, c7, bq, h9, qn, qo, qp, qq, qr, qs, qt, et int32
	var qu, qv, ia, qw, qx, aQ, ib, qy, qz, ic, id, qA, qB, eu, qC, qD int32
	var qE, ev, ew, ex, qF, ey, qG, qH, qI, ie, ig, ih, ii, ij, qJ, qK int32
	var qL, qM, qN, qO, br, qP, qQ, qR, qS, qT, ik, qU, bs, qV, ez, qW int32
	var qX, qY, qZ, q0, bt, q1, q2, q3, q4, q5, c8, c9, da, bu, il, q6 int32
	var q7, q8, q9, ra, rb, rc, eA, rd, re, im, rf, rg, aR, in, rh, ri int32
	var io, ip, rj, rk, eB, rl, rm, rn, eC, eD, eE, ro, eF, rp, rq, rr int32
	var iq, ir, is, it, iu, rs, rt, ru, rv, rw, rx, bv, ry, rz, rA, rB int32
	var rC, eG, rD, db, rE, bw, rF, eH, rG, rH, rI, rJ, rK, bx, rL, rM int32
	var rN, rO, rP, dc, dd, de, by, iv, rQ, rR, rS, rT, rU, rV, rW, eI int32
	var rX, rY, iw, rZ, r0, aS, ix, r1, r2, iy, iz, r3, r4, eJ, r5, r6 int32
	var r7, eK, eL, eM, r8, eN, r9, sa, sb, iA, iB, iC, iD, iE, sc, sd int32
	var se, sf, sg, sh, bz, si, sj, sk, sl, sm, iF, sn, bA, so, eO, sp int32
	var sq, sr, ss, st, bB, su, sv, sw, sx, sy, df, dg, dh, bC, iG, sz int32
	var sA, sB, sC, sD, sE, sF, eP, sG, sH, iH, sI, sJ, aT, iI, sK, sL int32
	var iJ, iK, sM, sN, eQ, sO, sP, sQ, eR, eS, eT, sR, eU, sS, sT, sU int32
	var iL, iM, iN, iO, iP, sV, sW, sX, sY, sZ, s0, bD, s1, s2, s3, s4 int32
	var s5, eV, iQ, eW, s6, iR, iS, aU, aV, aW, aX, aY, aZ, aB, a0, s7 int32
	var d, k, f, l, n, h, o, i, s8, eX, s9, iT, di, aC, a1, aD int32
	var ta, iU, iV, iW, bE, bF, bG, dj, tb, tc, dk, td, iX, te, tf, tg int32
	var th, ti, iY, iZ, eY, eZ, tj, tk, tl, i0, i1, e0, dl, dm, dn, tm int32
	var tn, to, tp, e1, i2, e2, tq, do, e3, dp, tr, ts, tt, tu, tv, i3 int32
	var A, tw, r, s, t, u, v, w, x, y, z, tx, ty, tz, tA, tB int32
	var tC, af, tD, tE, tF int32
	_, _, _, _, _ = m0, qG, rp, r9, sS
	al = 0
	i4 = m.G1
	if i4 == 2 {
		goto Y
	}
	c = l0
	S = l1
	j = l2
	e4 = al
	e5 = al
	bH = al
	bI = al
	e6 = al
	bJ = al
Z:
	ji = m.G1
	if ji == 2 {
		goto aa
	}
	p = al
ab:
	jp = m.G1
	if jp == 0 {
		goto ac
	}
	bK = e4
	bL = e5
	q = e6
ad:
	js = m.G1
	if js == 0 {
		goto ae
	}
	bM = bL
af:
	ju = m.G1
	fc = 0
	if base.B2i32(ju == fc)|base.B2i32(p == fc) != 0 {
		goto ag
	}
	bN = bK
ah:
	jx = m.G1
	if jx == 0 {
		goto ai
	}
	fe = bN
aj:
	D = fe
	ff = bM
ak:
	jz = m.G1
	if jz == 0 {
		goto al
	}
	T = ff
	K = bH
	U = bI
	e = bJ
am:
	jA = m.G1
	if jA == 0 {
		goto an
	}
	bP = S
ao:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(p == 1) != 0 {
		goto ap
	}
	dy = bP
aq:
	jO = m.G1
	if jO == 0 {
		goto ar
	}
	fs = dy
as:
	jQ = m.G1
	if jQ == 0 {
		goto at
	}
	ft = fs
au:
	jR = m.G1
	if jR == 0 {
		goto av
	}
	Q = ft
aw:
	jS = m.G1
	if jS == 0 {
		goto ax
	}
	bQ = D
ay:
	jV = m.G1
	if jV == 0 {
		goto az
	}
	dA = bQ
aA:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(p == 2) != 0 {
		goto aB
	}
	bR = dA
aC:
	j0 = m.G1
	if j0 == 0 {
		goto aD
	}
	fz = bR
	fA = K
aE:
	fB = fz
	B = fA
aF:
	j2 = m.G1
	if j2 == 0 {
		goto aG
	}
	dB = fB
	dC = T
	ad = U
aH:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(p == 3) != 0 {
		goto aI
	}
	an = dB
aJ:
	kL = m.G1
	if kL == 0 {
		goto aK
	}
	bZ = dC
aL:
	kN = m.G1
	if kN == 0 {
		goto aM
	}
	b0 = an
	aH = bZ
aN:
	kP = m.G1
	if kP == 0 {
		goto aO
	}
	b1 = b0
aP:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(p == 4) != 0 {
		goto aQ
	}
	dL = Q
aR:
	lv = m.G1
	if lv == 0 {
		d = c
		k = dL
		f = j
		l = b1
		n = aH
		h = B
		o = ad
		i = e
		goto a
	}
	b9 = dL
	ca = b1
o:
	lw = m.G1
	if lw != 0 {
		goto aS
	}
	cb = b9 | 2
aT:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(p == 5) != 0 {
		goto aU
	}
	dM = c
aV:
	lA = m.G1
	if lA == 0 {
		goto aW
	}
	ag = dM
	aI = cb
	G = ca
	f5 = aH
aX:
	lB = m.G1
	lC = m.G1
	if lC != 0 {
		goto aY
	}
	a3 = base.B2i32(uint32(G) < 128)
aZ:
	if a3 != 0 {
		goto a0
	}
	f6 = 1
a1:
	if f6 != 0 {
		goto a2
	}
a3:
	ms = m.G1
	if ms == 0 {
		goto a4
	}
	cg = a3
	ch = ad
a5:
	mt = m.G1
	if mt == 0 {
		goto a6
	}
	a5 = ag
	a6 = aI
	ci = j
	cj = cg
	a7 = ch
a7:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(p == 7) != 0 {
		goto a8
	}
a9:
	nd = m.G1
	if nd == 0 {
		gE = a5
		gF = a6
		gG = ci
		gH = cj
		gI = a7
		goto ba
	}
	cn = a5
	gB = a6
	co = ci
	cp = cj
	cq = a7
bb:
	ne = m.G1
	if ne == 0 {
		goto bc
	}
	gD = gB
bd:
	gE = cn
	gF = gD
	gG = co
	gH = cp
	gI = cq
ba:
	ng = m.G1
	if ng == 0 {
		goto be
	}
	C = gE
	ah = gF
	aa = gG
	gJ = G
	cr = gH
	aL = B
	cs = gI
bf:
	nh = m.G1
	if nh == 0 {
		goto bg
	}
	ct = gJ
bh:
	nj = m.G1
	if nj == 0 {
		goto bi
	}
	d3 = ct
bj:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(p == 8) != 0 {
		goto bk
	}
	cu = d3
bl:
	no = m.G1
	if no == 0 {
		goto bm
	}
	gP = cu
	gQ = aL
bn:
	gR = gP
	X = gQ
bo:
	nq = m.G1
	if nq == 0 {
		goto bp
	}
	d4 = C
	cx = ah
	d5 = aa
	gX = gR
	gY = cr
	bb = X
	d6 = cs
bq:
	nt = m.G1
	if nt == 0 {
		goto br
	}
	gZ = gX
	g0 = gY
bs:
	g = d4
	Y = cx
	H = d5
	bc = gZ
	g1 = g0
	cy = bb
	cz = d6
bt:
	nu = m.G1
	if nu == 0 {
		goto bu
	}
	cA = g1
bv:
	nw = m.G1
	if nw == 0 {
		goto bw
	}
	cB = cA
bx:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(p == 9) != 0 {
		goto by
	}
	cC = bc
bz:
	nB = m.G1
	if nB == 0 {
		goto bA
	}
	g6 = cC
bB:
	ai = g6
	g7 = cB
bC:
	nD = m.G1
	if nD == 0 {
		goto bD
	}
	I = g7
	E = cy
	aM = cz
bE:
	nE = m.G1
	if nE == 0 {
		goto bF
	}
	cE = ai
bG:
	nI = m.G1
	if nI == 0 {
		goto bH
	}
	cF = cE
bI:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(p == 10) != 0 {
		goto bJ
	}
	ee = Y
bK:
	oo = m.G1
	if oo == 0 {
		d = g
		k = ee
		f = H
		l = cF
		n = I
		h = E
		o = aM
		i = e
		goto a
	}
	cN = ee
	be = cF
p:
	op = m.G1
	if op != 0 {
		goto bL
	}
	bf = cN | 1
bM:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(p == 11) != 0 {
		goto bN
	}
	ef = aM
bO:
	ot = m.G1
	if ot == 0 {
		aU = g
		aV = bf
		aW = H
		aX = be
		aY = I
		aZ = E
		aB = ef
		a0 = e
		goto d
	}
	bg = bf
	hq = be
	hr = ef
	bh = e
bP:
	ou = m.G1
	if ou == 0 {
		goto bQ
	}
	cO = hq
	cP = hr
bR:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(p == 12) != 0 {
		goto bS
	}
bT:
	pg = m.G1
	if pg == 0 {
		d = g
		k = bg
		f = H
		l = cO
		n = I
		h = E
		o = cP
		i = bh
		goto a
	}
	bj = g
	hJ = bg
	cU = H
	cV = cO
	aw = I
	cW = E
	cX = cP
	cY = bh
bU:
	ph = m.G1
	if ph == 0 {
		goto bV
	}
	cZ = hJ
bW:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(p == 13) != 0 {
		goto bX
	}
bY:
	p4 = m.G1
	if p4 == 0 {
		d = bj
		k = cZ
		f = cU
		l = cV
		n = aw
		h = cW
		o = cX
		i = cY
		goto a
	}
	h0 = bj
	h1 = cZ
	h2 = cU
	h3 = cV
	h4 = aw
	h5 = cW
	h6 = cX
	h7 = cY
bZ:
	p5 = m.G1
	if p5 == 0 {
		goto b0
	}
	aj = h0
	ak = h1
	aP = h2
	bl = h3
	bm = h4
	bn = h5
	F = h6
	L = h7
g:
	p6 = m.G1
	if p6 == 0 {
		goto b1
	}
	N = bl
	J = bm
	R = bn
b2:
	p7 = m.G1
	if p7 == 0 {
		goto b3
	}
	O = aj
	P = aP
b4:
	qa = m.G1
	if qa == 0 {
		goto b5
	}
	c4 = ak
b6:
	qb = m.G1
	if qb == 0 {
		goto b7
	}
	bo = c4
b8:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(p == 14) != 0 {
		goto b9
	}
ca:
	qT = m.G1
	if qT == 0 {
		aU = O
		aV = bo
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	ik = bo
cb:
	qU = m.G1
	if qU == 0 {
		goto cc
	}
	bs = ik
cd:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(p == 15) != 0 {
		goto ce
	}
cf:
	rC = m.G1
	if rC == 0 {
		aU = O
		aV = bs
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	eG = bs
cg:
	rD = m.G1
	if rD != 0 {
		goto ch
	}
	db = base.B2i32(eG == 0)
ci:
	rE = m.G1
	if rE == 0 {
		goto cj
	}
	bw = db
ck:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(p == 16) != 0 {
		goto cl
	}
cm:
	sm = m.G1
	if sm == 0 {
		aU = O
		aV = bw
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	iF = bw
cn:
	sn = m.G1
	if sn == 0 {
		goto co
	}
	bA = iF
cp:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(p == 17) != 0 {
		goto cq
	}
cr:
	s5 = m.G1
	if s5 == 0 {
		aU = O
		aV = bA
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	eV = O
	iQ = bA
	eW = P
cs:
	s6 = m.G1
	if s6 == 0 {
		goto ct
	}
	iS = iQ
cu:
	aU = eV
	aV = iS
	aW = eW
	aX = N
	aY = J
	aZ = R
	aB = F
	a0 = L
d:
	s7 = m.G1
	if s7 == 0 {
		goto cv
	}
	d = aU
	k = aV
	f = aW
	l = aX
	n = aY
	h = aZ
	o = aB
	i = a0
a:
	s8 = m.G1
	if s8 == 0 {
		goto cw
	}
	di = k
	aC = l
	a1 = n
	aD = o
cx:
	ta = m.G1
	if ta == 0 {
		goto cy
	}
	bE = di
	bF = f
	bG = h
	dj = i
cz:
	tb = m.G1
	if tb == 0 {
		goto cA
	}
	dk = dj
cB:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(p == 18) != 0 {
		goto cC
	}
cD:
	tf = m.G1
	if tf == 0 {
		goto cE
	}
	iZ = bE
cF:
	eY = iZ
	eZ = dk
cG:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(p == 19) != 0 {
		goto cH
	}
cI:
	tl = m.G1
	if tl == 0 {
		goto cJ
	}
	i1 = eY
cK:
	e0 = i1
	dl = bF
	dm = bG
	dn = eZ
cL:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(p == 20) != 0 {
		goto cM
	}
cN:
	to = m.G1
	if to == 0 {
		goto cO
	}
	do = e0
	e3 = aC
	dp = a1
cP:
	tr = m.G1
	if base.B2i32(tr == 0)|base.B2i32(p == 21) != 0 {
		goto cQ
	}
cR:
	tt = m.G1
	if base.B2i32(tt == 0)|base.B2i32(p == 22) != 0 {
		goto cS
	}
cT:
	tv = m.G1
	if tv != 0 {
		goto cU
	}
	i3 = 0
cV:
	A = i3
c:
	tw = m.G1
	if tw == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 36
	i8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ja = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	je = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	jf = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = i9
	S = jh
	j = ja
	e4 = jb
	e5 = jc
	bH = jd
	bI = je
	e6 = jf
	bJ = jg
	goto Z
b:
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = z
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + 4
	tC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = y
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 36
	m.StepsLeft = b
	return 0
aa:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	p = jo
	goto ab
ac:
	jq = m.G0
	e7 = jq - 96
	m.G0 = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	jr = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bK = e8
	bL = base.B2i32(uint32(jr) <= uint32(e8))
	q = e7
	goto ad
ae:
	if bL != 0 {
		dq = bL
		goto q
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	e9 = jt & 64
	if e9 != 0 {
		dq = e9
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fb = base.B2i32(uint32(fa) < 2)
	if uint32(fa) < 2 {
		D = bK
		ff = fb
		goto ak
	}
	dq = fb
q:
	bM = dq
	goto af
ag:
	fd = 1
	m.StepsLeft = b - 1
	jv = Fn8061(m, c, fd)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == fd {
		r = c
		s = S
		t = j
		u = bK
		v = bM
		w = bH
		x = bI
		y = bJ
		z = 0
		goto b
	}
	bN = jv
	goto ah
ai:
	if bN != 0 {
		d = c
		k = S
		f = j
		l = bN
		n = bM
		h = bH
		o = bI
		i = bJ
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c+40)))
	fe = jy
	goto aj
al:
	fg = c + 40
	fh = D + 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	T = fi
	K = fh
	U = fg
	e = fi - 13
	goto am
an:
	switch e {
	case 0:
		goto cX
	default:
		bj = c
		hJ = S
		cU = j
		cV = D
		aw = T
		cW = K
		cX = U
		cY = e
		goto bU
	case 35, 36, 37, 38, 39, 40, 41, 42:
		goto cY
	case 54:
		C = c
		ah = S
		aa = j
		gJ = D
		cr = T
		aL = K
		cs = U
		goto bf
	case 64:
		Q = S
		goto aw
	case 79:
		A = T
		goto c
	case 84:
		goto cZ
	case 85:
		fs = S
		goto as
	case 86:
		d4 = c
		cx = S
		d5 = j
		gX = D
		gY = T
		bb = K
		d6 = U
		goto bq
	case 88:
		goto c0
	case 89:
		goto c1
	case 97:
		goto r
	case 101:
		goto c2
	case 102:
		ft = S
		goto au
	case 103:
		h0 = c
		h1 = S
		h2 = j
		h3 = D
		h4 = T
		h5 = K
		h6 = U
		h7 = e
		goto bZ
	case 105:
		goto c3
	case 107:
	}
	bP = q + 80
	goto ao
cY:
	*(*int32)(unsafe.Add(a, uint32(U))) = D
	fk = c + 240
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	jE = jD & 65471
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(jE)
	jF = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(D) <= uint32(jF) {
		a2 = D
		goto h
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if jG != 10 {
		a2 = D
		goto h
	}
	dr = D - 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if jH != 13 {
		a2 = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = dr
	a2 = dr
h:
	ds = 8
	fl = q + 76
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	dt = 3
	aE = a2
	aF = fm
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	du = int32(*(*int8)(unsafe.Add(a, uint32(jI)+uint32(_consts[67]))))
	if du == -1 {
		goto c4
	}
	if ds <= du {
		goto c5
	}
	fn = ds * aF
	bO = fn + du
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(ds)*base.I64_extend_i32_u(aF))>>32) == 0)&base.B2i32(uint32(fn) <= uint32(bO)) == 0 {
		goto c6
	}
c7:
	dv = aE + 1
	if dt < 0 {
		aE = dv
		aF = bO
		goto s
	}
	fo = dt - 1
	if fo != 0 {
		dt = fo
		aE = dv
		aF = bO
		goto s
	}
	dw = bO
	dx = dv
t:
	*(*int32)(unsafe.Add(a, uint32(q+80))) = dx - a2
	jJ = *(*int32)(unsafe.Add(a, uint32(q)+80))
	fp = c + 40
	jK = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = jJ + jK
	A = dw
	goto c
c0:
	A = 27
	goto c
cZ:
	A = 7
	goto c
c3:
	A = 11
	goto c
c1:
	A = 12
	goto c
c2:
	A = 13
	goto c
r:
	A = 10
	goto c
cX:
	fj = 13
	jB = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(jB) <= uint32(K) {
		A = fj
		goto c
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if jC != 10 {
		A = fj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = D + 2
	goto r
c4:
	dw = aF
	dx = aE
	goto t
c5:
	dw = aF
	dx = aE
	goto t
c6:
	*(*int32)(unsafe.Add(a, uint32(fl))) = 1
	goto c7
ap:
	m.StepsLeft = b - 1
	jM = Fn8094(m, c, bP)
	a = m.M
	b = m.StepsLeft
	fq = 1
	jN = m.G1
	if jN == fq {
		r = c
		s = bP
		t = j
		u = D
		v = T
		w = K
		x = U
		y = e
		z = fq
		goto b
	}
	dy = jM
	goto aq
ar:
	jP = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if jP != 0 {
		goto c8
	}
	fr = 0
c9:
	A = fr
	goto c
c8:
	fr = dy
	goto c9
at:
	A = 8
	goto c
av:
	A = 32
	goto c
ax:
	jT = base.B2i32(1 < uint32(Q))
	if 1 < uint32(Q) {
		d = c
		k = Q
		f = j
		l = jT
		n = T
		h = K
		o = U
		i = e
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bQ = base.B2i32(uint32(jU) <= uint32(K))
	goto ay
az:
	if bQ != 0 {
		dz = bQ
		goto u
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	fu = jW & 64
	if fu != 0 {
		dz = fu
		goto u
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fw = base.B2i32(uint32(fv) < 2)
	if uint32(fv) < 2 {
		fB = fw
		B = K
		goto aF
	}
	dz = fw
u:
	dA = dz
	goto aA
aB:
	fx = 1
	m.StepsLeft = b - 1
	jY = Fn8061(m, c, fx)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == fx {
		r = c
		s = Q
		t = j
		u = dA
		v = T
		w = K
		x = U
		y = e
		z = 2
		goto b
	}
	bR = jY
	goto aC
aD:
	if bR != 0 {
		d = c
		k = Q
		f = j
		l = bR
		n = T
		h = K
		o = U
		i = e
		goto a
	}
	fy = c + 40
	j1 = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = fy
	fA = j1
	goto aE
aG:
	ac = B + 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ac
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aG = base.B2i32(am == 45)
	if aG != 0 {
		dB = am
		dC = ac
		ad = aG
		goto aH
	}
	j3 = base.B2i32(am != 13)
	if am != 13 {
		d = c
		k = j3
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c+44)))
	j4 = base.B2i32(uint32(fC) <= uint32(ac))
	if uint32(fC) <= uint32(ac) {
		d = c
		k = j4
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	j5 = base.B2i32(fD != 10)
	if fD != 10 {
		d = c
		k = j5
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fE = c + 40
	fF = B + 2
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	d = c
	k = fF
	f = j
	l = fE
	n = ac
	h = B
	o = aG
	i = e
	goto a
aI:
	dD = 0
	j7 = m.G1
	if j7 == 2 {
		goto da
	}
	V = c
	bT = 1
	fG = dD
	fH = dD
db:
	kg = m.G1
	if kg == 2 {
		goto dc
	}
	fI = dD
dd:
	kn = m.G1
	if kn == 0 {
		goto de
	}
	bU = fG
	dE = fH
df:
	kp = m.G1
	if kp == 0 {
		goto dg
	}
	bV = dE
dh:
	ks = m.G1
	fL = 0
	if base.B2i32(ks == fL)|base.B2i32(fI == fL) != 0 {
		goto di
	}
	fM = bT
dj:
	kv = m.G1
	if kv == 0 {
		goto dk
	}
	fN = bU
dl:
	bW = fN
	fO = bV
dm:
	kx = m.G1
	if kx == 0 {
		goto dn
	}
	fQ = fO
do:
	bX = fQ
i:
	kA = m.G1
	if kA == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	kK = m.G1
	if kK == 1 {
		r = c
		s = Q
		t = j
		u = dB
		v = dC
		w = B
		x = ad
		y = e
		z = 3
		goto b
	}
	an = dG
	goto aJ
da:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 16
	kb = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(bS)))
	kd = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	V = kc
	bT = kd
	fG = kf
	fH = ke
	goto db
dq:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = 0
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = V
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bU
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 16
	dG = 0
	goto j
dc:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 4
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	fI = km
	goto dd
de:
	fJ = *(*int32)(unsafe.Add(a, uint32(V+40)))
	ko = *(*int32)(unsafe.Add(a, uint32(V+44)))
	bU = fJ
	dE = base.B2i32(uint32(ko) <= uint32(fJ))
	goto df
dg:
	if dE != 0 {
		goto v
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(V+240))))
	if kq&64 != 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(V+32)))
	kr = base.B2i32(uint32(fK) < 2)
	if uint32(fK) < 2 {
		bW = bU
		fO = kr
		goto dm
	}
v:
	bV = -1
	goto dh
di:
	m.StepsLeft = b - 1
	kt = Fn8061(m, V, bT)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dq
	}
	fM = kt
	goto dj
dk:
	if fM != 0 {
		bX = bV
		goto i
	}
	kw = *(*int32)(unsafe.Add(a, uint32(V+40)))
	fN = kw
	goto dl
dn:
	dF = bW + 1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = dF
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fP != 13 {
		bX = fP
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(V+44)))
	if uint32(ky) <= uint32(dF) {
		goto dr
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if kz != 10 {
		bX = 13
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+40))) = bW + 2
	fQ = 10
	goto do
dr:
	dG = 13
	goto j
dp:
	dG = bX
	goto j
aK:
	kM = base.B2i32(an == -1)
	if an == -1 {
		d = c
		k = Q
		f = j
		l = an
		n = kM
		h = B
		o = ad
		i = e
		goto a
	}
	bZ = base.B2i32(an != 92)
	goto aL
aM:
	if bZ != 0 {
		ag = c
		aI = Q
		G = an
		f5 = bZ
		goto aX
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c+40)))
	kO = *(*int32)(unsafe.Add(a, uint32(c+44)))
	b0 = fR
	aH = base.B2i32(uint32(kO) <= uint32(fR))
	goto aN
aO:
	if aH != 0 {
		b9 = Q
		ca = b0
		goto o
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fT = base.B2i32(fS|32 != 117)
	if fS|32 != 117 {
		b9 = Q
		ca = fT
		goto o
	}
	b1 = fT
	goto aP
aQ:
	dH = 0
	kR = m.G1
	if kR == 2 {
		goto ds
	}
	W = c
	b3 = 1
	fU = dH
	fV = dH
dt:
	k0 = m.G1
	if k0 == 2 {
		goto du
	}
	fW = dH
dv:
	k7 = m.G1
	if k7 == 0 {
		goto dw
	}
	b4 = fU
	dI = fV
dx:
	k9 = m.G1
	if k9 == 0 {
		goto dy
	}
	b5 = dI
dz:
	lc = m.G1
	fZ = 0
	if base.B2i32(lc == fZ)|base.B2i32(fW == fZ) != 0 {
		goto dA
	}
	f0 = b3
dB:
	lf = m.G1
	if lf == 0 {
		goto dC
	}
	f1 = b4
dD:
	b6 = f1
	f2 = b5
dE:
	lh = m.G1
	if lh == 0 {
		goto dF
	}
	f4 = f2
dG:
	b7 = f4
k:
	lk = m.G1
	if lk == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	lu = m.G1
	if lu == 1 {
		r = c
		s = Q
		t = j
		u = b1
		v = aH
		w = B
		x = ad
		y = e
		z = 4
		goto b
	}
	dL = dK
	goto aR
ds:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 16
	kV = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(b2)))
	kX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kZ = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	W = kW
	b3 = kX
	fU = kZ
	fV = kY
	goto dt
dI:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = W
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b4
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 16
	dK = 0
	goto l
du:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	fW = k6
	goto dv
dw:
	fX = *(*int32)(unsafe.Add(a, uint32(W+40)))
	k8 = *(*int32)(unsafe.Add(a, uint32(W+44)))
	b4 = fX
	dI = base.B2i32(uint32(k8) <= uint32(fX))
	goto dx
dy:
	if dI != 0 {
		goto w
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(W+240))))
	if la&64 != 0 {
		goto w
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W+32)))
	lb = base.B2i32(uint32(fY) < 2)
	if uint32(fY) < 2 {
		b6 = b4
		f2 = lb
		goto dE
	}
w:
	b5 = -1
	goto dz
dA:
	m.StepsLeft = b - 1
	ld = Fn8061(m, W, b3)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		goto dI
	}
	f0 = ld
	goto dB
dC:
	if f0 != 0 {
		b7 = b5
		goto k
	}
	lg = *(*int32)(unsafe.Add(a, uint32(W+40)))
	f1 = lg
	goto dD
dF:
	dJ = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(W+40))) = dJ
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if f3 != 13 {
		b7 = f3
		goto k
	}
	li = *(*int32)(unsafe.Add(a, uint32(W+44)))
	if uint32(li) <= uint32(dJ) {
		goto dJ
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if lj != 10 {
		b7 = 13
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(W+40))) = b6 + 2
	f4 = 10
	goto dG
dJ:
	dK = 13
	goto l
dH:
	dK = b7
	goto l
aS:
	cb = b9
	goto aT
aU:
	m.StepsLeft = b - 1
	ly = Fn8088(m, c, cb, j)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		r = c
		s = cb
		t = j
		u = ca
		v = aH
		w = B
		x = ad
		y = e
		z = 5
		goto b
	}
	dM = ly
	goto aV
aW:
	A = dM | 128
	goto c
aY:
	a3 = f5
	goto aZ
a0:
	f6 = lB
	goto a1
a2:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(p == 6) != 0 {
		goto dK
	}
dL:
	mr = m.G1
	if mr == 0 {
		d = ag
		k = aI
		f = j
		l = G
		n = a3
		h = B
		o = ad
		i = e
		goto a
	}
	goto a3
dK:
	ao = 0
	lE = m.G1
	if lE == 2 {
		goto dM
	}
	aJ = ag
	f7 = ao
	f8 = ao
	f9 = ao
	ga = ao
	gb = ao
	gc = ao
dN:
	lQ = m.G1
	if lQ == 2 {
		goto dO
	}
	dN = ao
dP:
	lX = m.G1
	if lX == 0 {
		goto dQ
	}
	cc = f7
	cd = f8
	a4 = f9
	ce = ga
	dO = gb
	dP = gc
dR:
	l5 = m.G1
	gg = 0
	if base.B2i32(l5 == gg)|base.B2i32(dN == gg) != 0 {
		goto dS
	}
	cf = cd
dT:
	l8 = m.G1
	if l8 != 0 {
		goto dU
	}
	dQ = base.B2i32(0 < cf)
dV:
	l9 = m.G1
	if l9 == 0 {
		goto dW
	}
	dR = ce
dX:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(dN == 1) != 0 {
		goto dY
	}
dZ:
	md = m.G1
	if md == 0 {
		goto x
	}
	dS = dR
d0:
	me = m.G1
	if me == 0 {
		goto d1
	}
x:
	mg = m.G1
	if mg == 0 {
		goto d2
	}
y:
	mq = m.G1
	if mq == 1 {
		r = ag
		s = aI
		t = j
		u = G
		v = a3
		w = B
		x = ad
		y = e
		z = 6
		goto b
	}
	goto dL
dM:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 28
	lI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	lK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	lM = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	lN = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	lO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aJ = lJ
	f7 = lP
	f8 = lO
	f9 = lK
	ga = lL
	gb = lM
	gc = lN
	goto dN
z:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = gm
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = gl
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = dO
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = dP
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 28
	goto y
dO:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	dN = lW
	goto dP
dQ:
	lY = m.G0
	gd = lY - 16
	m.G0 = gd
	ge = aJ + 156
	lZ = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = aJ + 40
	l3 = *(*int32)(unsafe.Add(a, uint32(gf)))
	l4 = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	cc = l4
	cd = l3 - 1
	a4 = gd
	ce = gf
	dO = ge
	dP = lZ
	goto dR
dS:
	m.StepsLeft = b - 1
	l6 = Fn4668(m, cd, cc, dP)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		gj = cc
		gk = cd
		gl = ce
		gm = 0
		goto z
	}
	cf = l6
	goto dT
dU:
	dQ = cc
	goto dV
dW:
	if dQ != 0 {
		dS = ce
		goto d0
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dO)))
	gh = *(*int32)(unsafe.Add(a, uint32(ma+4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	dR = gh
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn7872(m, aJ, 0, 25353559, a4)
	a = m.M
	b = m.StepsLeft
	gi = 1
	mc = m.G1
	if mc == gi {
		gj = dQ
		gk = cf
		gl = dR
		gm = gi
		goto z
	}
	goto dZ
d1:
	mf = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cf + mf - 1
	goto x
d2:
	m.G0 = a4 + 16
	goto y
a4:
	switch G - 9 {
	case 0:
		goto d3
	case 1:
		goto d4
	case 2:
		goto d5
	case 3:
		goto d6
	case 4:
		goto d7
	default:
		gn = 0
	case 23:
		goto d8
	}
d9:
	ar = gn
e:
	cg = ar
	ch = base.B2i32(ar == 0)
	goto a5
d6:
	gn = 102
	goto d9
d7:
	ar = 114
	goto e
d5:
	ar = 118
	goto e
d3:
	ar = 116
	goto e
d4:
	ar = 110
	goto e
d8:
	ar = 115
	goto e
a6:
	if ch != 0 {
		cn = ag
		gB = aI
		co = j
		cp = cg
		cq = ch
		goto bb
	}
	mu = *(*int32)(unsafe.Add(a, uint32(ag+144)))
	mv = *(*int32)(unsafe.Add(a, uint32(ag+148)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	gp = 25299741
	if G == 127 {
		goto ea
	}
	dT = 25299701
eb:
	if uint32(G) < 32 {
		goto ec
	}
	dU = dT
ed:
	if aI != 0 {
		goto ee
	}
	gq = 25299741
ef:
	a5 = mv
	a6 = gq
	ci = dU
	cj = dT
	a7 = mu
	goto a7
ea:
	dT = gp
	goto eb
ec:
	dU = gp
	goto ed
ee:
	gq = dU
	goto ef
a8:
	dV = 0
	mx = m.G1
	if mx == 2 {
		goto eg
	}
	ck = a5
	cl = a7
	cm = a6
	a9 = q
	gr = dV
eh:
	mH = m.G1
	if mH == 2 {
		goto ei
	}
	dW = dV
ej:
	mO = m.G1
	if mO == 0 {
		goto ek
	}
	aK = gr
	gt = dV
el:
	mS = m.G1
	if mS == 0 {
		goto em
	}
en:
	mT = m.G1
	gu = 0
	if base.B2i32(mT == gu)|base.B2i32(dW == gu) != 0 {
		goto eo
	}
	dX = a9
ep:
	mW = m.G1
	if mW == 0 {
		goto eq
	}
	dY = ck
	dZ = cl
	d0 = cm
er:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(dW == 1) != 0 {
		goto es
	}
A:
	m2 = m.G1
	if m2 == 0 {
		goto et
	}
B:
	nc = m.G1
	if nc == 1 {
		r = a5
		s = a6
		t = ci
		u = G
		v = cj
		w = B
		x = a7
		y = e
		z = 7
		goto b
	}
	goto a9
eg:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 20
	mB = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(a8)))
	mD = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	ck = mC
	cl = mD
	cm = mE
	a9 = mF
	gr = mG
	goto eh
C:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = gA
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = gw
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = aK
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 20
	goto B
ei:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	dW = mN
	goto ej
ek:
	mP = m.G0
	gs = mP - 16
	m.G0 = gs
	m.StepsLeft = b - 1
	mQ = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	aK = gs
	gt = base.B2i32(mR == 2)
	goto el
em:
	if gt != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = a9
	goto en
eo:
	gv = 0
	m.StepsLeft = b - 1
	mU = Fn5107(m, gv, ck, cl, cm, a9)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		gw = ck
		gx = cl
		gy = cm
		gz = a9
		gA = gv
		goto C
	}
	dX = mU
	goto ep
eq:
	mX = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dX
	mY = *(*int32)(unsafe.Add(a, _consts[69]))
	dY = mY
	dZ = aK + 12
	d0 = mX
	goto er
es:
	d1 = 1
	m.StepsLeft = b - 1
	m0 = Fn11034(m, d0, dY, d1, dZ)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == d1 {
		gw = dY
		gx = dZ
		gy = d0
		gz = dX
		gA = d1
		goto C
	}
	goto A
et:
	m.G0 = aK + 16
	goto B
bc:
	nf = base.B2i32(uint32(G) < 32)
	if uint32(G) < 32 {
		d = cn
		k = nf
		f = co
		l = G
		n = cp
		h = B
		o = cq
		i = e
		goto a
	}
	gC = base.B2i32(G == 127)
	if G == 127 {
		d = cn
		k = gC
		f = co
		l = G
		n = cp
		h = B
		o = cq
		i = e
		goto a
	}
	gD = gC
	goto bd
be:
	A = G | 128
	goto c
bg:
	ni = *(*int32)(unsafe.Add(a, uint32(C+44)))
	ct = base.B2i32(uint32(ni) <= uint32(aL))
	goto bh
bi:
	if ct != 0 {
		d2 = ct
		goto D
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(C+240))))
	gK = nk & 64
	if gK != 0 {
		d2 = gK
		goto D
	}
	gL = *(*int32)(unsafe.Add(a, uint32(C+32)))
	gM = base.B2i32(uint32(gL) < 2)
	if uint32(gL) < 2 {
		gR = gM
		X = aL
		goto bo
	}
	d2 = gM
D:
	d3 = d2
	goto bj
bk:
	gN = 1
	m.StepsLeft = b - 1
	nm = Fn8061(m, C, gN)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == gN {
		r = C
		s = ah
		t = aa
		u = d3
		v = cr
		w = aL
		x = cs
		y = e
		z = 8
		goto b
	}
	cu = nm
	goto bl
bm:
	if cu != 0 {
		d = C
		k = ah
		f = aa
		l = cu
		n = cr
		h = aL
		o = cs
		i = e
		goto a
	}
	gO = C + 40
	np = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = gO
	gQ = np
	goto bn
bp:
	ae = X + 1
	*(*int32)(unsafe.Add(a, uint32(C+40))) = ae
	as = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cv = base.B2i32(as != 13)
	if cv == 0 {
		goto eu
	}
	cw = ah & 1
	if cw != 0 {
		d = C
		k = ah
		f = aa
		l = ae
		n = as
		h = X
		o = cw
		i = e
		goto a
	}
	gW = base.B2i32(as == 45)
	if as == 45 {
		g = C
		Y = ah
		H = aa
		bc = ae
		g1 = gW
		cy = X
		cz = cw
		goto bt
	}
	d = C
	k = ah
	f = aa
	l = ae
	n = gW
	h = X
	o = cw
	i = e
	goto a
eu:
	gS = *(*int32)(unsafe.Add(a, uint32(C+44)))
	nr = base.B2i32(uint32(gS) <= uint32(ae))
	if uint32(gS) <= uint32(ae) {
		d = C
		k = nr
		f = aa
		l = ae
		n = as
		h = X
		o = cv
		i = e
		goto a
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ns = base.B2i32(gT != 10)
	if gT != 10 {
		d = C
		k = ns
		f = aa
		l = ae
		n = as
		h = X
		o = cv
		i = e
		goto a
	}
	gU = C + 40
	gV = X + 2
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV
	d = C
	k = gV
	f = aa
	l = gU
	n = as
	h = X
	o = cv
	i = e
	goto a
br:
	d7 = cx & 1
	if d7 != 0 {
		d = d4
		k = cx
		f = d5
		l = bb
		n = d7
		h = bb
		o = d6
		i = e
		goto a
	}
	gZ = bb
	g0 = d7
	goto bs
bu:
	nv = *(*int32)(unsafe.Add(a, uint32(g+44)))
	cA = base.B2i32(uint32(nv) <= uint32(bc))
	goto bv
bw:
	if cA != 0 {
		d8 = cA
		goto E
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(g+240))))
	g2 = nx & 64
	if g2 != 0 {
		d8 = g2
		goto E
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	g4 = base.B2i32(uint32(g3) < 2)
	if uint32(g3) < 2 {
		ai = bc
		g7 = g4
		goto bC
	}
	d8 = g4
E:
	cB = d8
	goto bx
by:
	g5 = 1
	m.StepsLeft = b - 1
	nz = Fn8061(m, g, g5)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == g5 {
		r = g
		s = Y
		t = H
		u = bc
		v = cB
		w = cy
		x = cz
		y = e
		z = 9
		goto b
	}
	cC = nz
	goto bz
bA:
	if cC != 0 {
		d = g
		k = Y
		f = H
		l = cC
		n = cB
		h = cy
		o = cz
		i = e
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, uint32(g+40)))
	g6 = nC
	goto bB
bD:
	g8 = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g+40))) = g8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if d9 != 63 {
		I = d9
		E = g8
		aM = base.B2i32(d9 == 92)
		goto bE
	}
	A = 127
	goto c
bF:
	if aM != 0 {
		nH = *(*int32)(unsafe.Add(a, uint32(g+44)))
		cE = base.B2i32(uint32(nH) <= uint32(E))
		goto bG
	}
	bd = 13
	cD = base.B2i32(I != bd)
	if I != bd {
		bg = Y
		hq = ai
		hr = bd
		bh = cD
		goto bP
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g+44)))
	nF = base.B2i32(uint32(g9) <= uint32(E))
	if uint32(g9) <= uint32(E) {
		aj = g
		ak = Y
		aP = H
		bl = ai
		bm = nF
		bn = E
		F = bd
		L = cD
		goto g
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	nG = base.B2i32(ha != 10)
	if ha != 10 {
		aj = g
		ak = Y
		aP = H
		bl = ai
		bm = nG
		bn = E
		F = bd
		L = cD
		goto g
	}
	hb = g + 40
	hc = ai + 2
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	aj = g
	ak = Y
	aP = H
	bl = hc
	bm = hb
	bn = E
	F = 10
	L = cD
	goto g
bH:
	if cE != 0 {
		cN = Y
		be = cE
		goto p
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	he = base.B2i32(hd|32 != 117)
	if hd|32 != 117 {
		cN = Y
		be = he
		goto p
	}
	cF = he
	goto bI
bJ:
	ea = 0
	nK = m.G1
	if nK == 2 {
		goto ev
	}
	Z = g
	cH = 1
	hf = ea
	hg = ea
ew:
	nT = m.G1
	if nT == 2 {
		goto ex
	}
	hh = ea
ey:
	n0 = m.G1
	if n0 == 0 {
		goto ez
	}
	cI = hf
	eb = hg
eA:
	n2 = m.G1
	if n2 == 0 {
		goto eB
	}
	cJ = eb
eC:
	n5 = m.G1
	hk = 0
	if base.B2i32(n5 == hk)|base.B2i32(hh == hk) != 0 {
		goto eD
	}
	hl = cH
eE:
	n8 = m.G1
	if n8 == 0 {
		goto eF
	}
	hm = cI
eG:
	cK = hm
	hn = cJ
eH:
	oa = m.G1
	if oa == 0 {
		goto eI
	}
	hp = hn
eJ:
	cL = hp
m:
	od = m.G1
	if od == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	on = m.G1
	if on == 1 {
		r = g
		s = Y
		t = H
		u = cF
		v = I
		w = E
		x = aM
		y = e
		z = 10
		goto b
	}
	ee = ed
	goto bK
ev:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 16
	nO = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(cG)))
	nQ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	Z = nP
	cH = nQ
	hf = nS
	hg = nR
	goto ew
eL:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Z
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = cI
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 16
	ed = 0
	goto n
ex:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	hh = nZ
	goto ey
ez:
	hi = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	n1 = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	cI = hi
	eb = base.B2i32(uint32(n1) <= uint32(hi))
	goto eA
eB:
	if eb != 0 {
		goto F
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+240))))
	if n3&64 != 0 {
		goto F
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	n4 = base.B2i32(uint32(hj) < 2)
	if uint32(hj) < 2 {
		cK = cI
		hn = n4
		goto eH
	}
F:
	cJ = -1
	goto eC
eD:
	m.StepsLeft = b - 1
	n6 = Fn8061(m, Z, cH)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		goto eL
	}
	hl = n6
	goto eE
eF:
	if hl != 0 {
		cL = cJ
		goto m
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	hm = n9
	goto eG
eI:
	ec = cK + 1
	*(*int32)(unsafe.Add(a, uint32(Z+40))) = ec
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if ho != 13 {
		cL = ho
		goto m
	}
	ob = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	if uint32(ob) <= uint32(ec) {
		goto eM
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if oc != 10 {
		cL = 13
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Z+40))) = cK + 2
	hp = 10
	goto eJ
eM:
	ed = 13
	goto n
eK:
	ed = cL
	goto n
bL:
	bf = cN
	goto bM
bN:
	m.StepsLeft = b - 1
	or = Fn8088(m, g, bf, H)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		r = g
		s = bf
		t = H
		u = be
		v = I
		w = E
		x = aM
		y = e
		z = 11
		goto b
	}
	ef = or
	goto bO
bQ:
	hs = base.B2i32(0 <= base.I32_extend8_s(I))
	if 0 <= base.I32_extend8_s(I) {
		aj = g
		ak = bg
		aP = H
		bl = hs
		bm = I
		bn = E
		F = I
		L = bh
		goto g
	}
	cO = hs
	cP = I
	goto bR
bS:
	at = 0
	ow = m.G1
	if ow == 2 {
		goto eN
	}
	aN = g
	ht = at
	hu = at
	hv = at
	hw = at
	hx = at
	hy = at
eO:
	oI = m.G1
	if oI == 2 {
		goto eP
	}
	eg = at
eQ:
	oP = m.G1
	if oP == 0 {
		goto eR
	}
	cQ = ht
	cR = hu
	bi = hv
	cS = hw
	eh = hx
	ei = hy
eS:
	oU = m.G1
	hC = 0
	if base.B2i32(oU == hC)|base.B2i32(eg == hC) != 0 {
		goto eT
	}
	cT = cR
eU:
	oX = m.G1
	if oX != 0 {
		goto eV
	}
	ej = base.B2i32(0 < cT)
eW:
	oY = m.G1
	if oY == 0 {
		goto eX
	}
	ek = cS
eY:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(eg == 1) != 0 {
		goto eZ
	}
e0:
	o2 = m.G1
	if o2 == 0 {
		goto G
	}
	el = ek
e1:
	o3 = m.G1
	if o3 == 0 {
		goto e2
	}
G:
	o5 = m.G1
	if o5 == 0 {
		goto e3
	}
H:
	pf = m.G1
	if pf == 1 {
		r = g
		s = bg
		t = H
		u = cO
		v = I
		w = E
		x = cP
		y = bh
		z = 12
		goto b
	}
	goto bT
eN:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 28
	oA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, uint32(au)))
	oC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(au)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(au)+20))
	oF = *(*int32)(unsafe.Add(a, uint32(au)+24))
	oG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(au)+8))
	aN = oB
	ht = oH
	hu = oG
	hv = oC
	hw = oD
	hx = oE
	hy = oF
	goto eO
I:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = hI
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aN
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = hF
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = hH
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eh
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = ei
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 28
	goto H
eP:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	eg = oO
	goto eQ
eR:
	oQ = m.G0
	hz = oQ - 16
	m.G0 = hz
	hA = aN + 156
	oR = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = aN + 40
	oS = *(*int32)(unsafe.Add(a, uint32(hB)))
	oT = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	cQ = oT
	cR = oS - 1
	bi = hz
	cS = hB
	eh = hA
	ei = oR
	goto eS
eT:
	m.StepsLeft = b - 1
	oV = Fn4668(m, cR, cQ, ei)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		hF = cQ
		hG = cR
		hH = cS
		hI = 0
		goto I
	}
	cT = oV
	goto eU
eV:
	ej = cQ
	goto eW
eX:
	if ej != 0 {
		el = cS
		goto e1
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(eh)))
	hD = *(*int32)(unsafe.Add(a, uint32(oZ+4)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hD
	ek = hD
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn7872(m, aN, 0, 25353559, bi)
	a = m.M
	b = m.StepsLeft
	hE = 1
	o1 = m.G1
	if o1 == hE {
		hF = ej
		hG = cT
		hH = ek
		hI = hE
		goto I
	}
	goto e0
e2:
	o4 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = cT + o4 - 1
	goto G
e3:
	m.G0 = bi + 16
	goto H
bV:
	pi = base.B2i32(0 <= base.I32_extend8_s(aw))
	if 0 <= base.I32_extend8_s(aw) {
		A = aw
		goto c
	}
	cZ = pi
	goto bW
bX:
	ax = 0
	pk = m.G1
	if pk == 2 {
		goto e4
	}
	aO = bj
	hK = ax
	hL = ax
	hM = ax
	hN = ax
	hO = ax
	hP = ax
e5:
	pw = m.G1
	if pw == 2 {
		goto e6
	}
	em = ax
e7:
	pD = m.G1
	if pD == 0 {
		goto e8
	}
	c0 = hK
	c1 = hL
	bk = hM
	c2 = hN
	en = hO
	eo = hP
e9:
	pI = m.G1
	hT = 0
	if base.B2i32(pI == hT)|base.B2i32(em == hT) != 0 {
		goto fa
	}
	c3 = c1
fb:
	pL = m.G1
	if pL != 0 {
		goto fc
	}
	ep = base.B2i32(0 < c3)
fd:
	pM = m.G1
	if pM == 0 {
		goto fe
	}
	eq = c2
ff:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(em == 1) != 0 {
		goto fg
	}
fh:
	pQ = m.G1
	if pQ == 0 {
		goto J
	}
	er = eq
fi:
	pR = m.G1
	if pR == 0 {
		goto fj
	}
J:
	pT = m.G1
	if pT == 0 {
		goto fk
	}
K:
	p3 = m.G1
	if p3 == 1 {
		r = bj
		s = cZ
		t = cU
		u = cV
		v = aw
		w = cW
		x = cX
		y = cY
		z = 13
		goto b
	}
	goto bY
e4:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 28
	po = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(ay)))
	pq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	pr = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	pt = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	pu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aO = pp
	hK = pv
	hL = pu
	hM = pq
	hN = pr
	hO = ps
	hP = pt
	goto e5
L:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = hZ
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aO
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = hX
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = hW
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = hY
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = en
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = eo
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 28
	goto K
e6:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	em = pC
	goto e7
e8:
	pE = m.G0
	hQ = pE - 16
	m.G0 = hQ
	hR = aO + 156
	pF = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = aO + 40
	pG = *(*int32)(unsafe.Add(a, uint32(hS)))
	pH = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	c0 = pH
	c1 = pG - 1
	bk = hQ
	c2 = hS
	en = hR
	eo = pF
	goto e9
fa:
	m.StepsLeft = b - 1
	pJ = Fn4668(m, c1, c0, eo)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		hW = c0
		hX = c1
		hY = c2
		hZ = 0
		goto L
	}
	c3 = pJ
	goto fb
fc:
	ep = c0
	goto fd
fe:
	if ep != 0 {
		er = c2
		goto fi
	}
	pN = *(*int32)(unsafe.Add(a, uint32(en)))
	hU = *(*int32)(unsafe.Add(a, uint32(pN+4)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hU
	eq = hU
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn7872(m, aO, 0, 25353559, bk)
	a = m.M
	b = m.StepsLeft
	hV = 1
	pP = m.G1
	if pP == hV {
		hW = ep
		hX = c3
		hY = eq
		hZ = hV
		goto L
	}
	goto fh
fj:
	pS = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = c3 + pS - 1
	goto J
fk:
	m.G0 = bk + 16
	goto K
b0:
	A = 9
	goto c
b1:
	switch F - 9 {
	case 0:
		goto fl
	case 1:
		goto fm
	case 2:
		goto fn
	case 3:
		goto fo
	case 4:
		goto fp
	default:
		h8 = 0
	case 23:
		goto fq
	}
fr:
	aA = h8
f:
	N = base.B2i32(F != 127) & base.B2i32(31 < uint32(F))
	J = aA
	R = base.B2i32(aA == 0)
	goto b2
fo:
	h8 = 102
	goto fr
fp:
	aA = 114
	goto f
fn:
	aA = 118
	goto f
fl:
	aA = 116
	goto f
fm:
	aA = 110
	goto f
fq:
	aA = 115
	goto f
b3:
	if R != 0 {
		eV = aj
		iQ = ak
		eW = aP
		goto cs
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(aj+144)))
	p9 = *(*int32)(unsafe.Add(a, uint32(aj+148)))
	O = p9
	P = p8
	goto b4
b5:
	if N != 0 {
		eG = ak
		goto cg
	}
	c4 = base.B2i32(ak == 0)
	goto b6
b7:
	if c4 != 0 {
		ik = c4
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = J
	bo = q - -64
	goto b8
b9:
	es = 0
	qd = m.G1
	if qd == 2 {
		goto fs
	}
	c5 = O
	c6 = P
	c7 = 25299741
	bq = bo
	h9 = es
ft:
	qn = m.G1
	if qn == 2 {
		goto fu
	}
	et = es
fv:
	qu = m.G1
	if qu == 0 {
		goto fw
	}
	aQ = h9
	ib = es
fx:
	qy = m.G1
	if qy == 0 {
		goto fy
	}
fz:
	qz = m.G1
	ic = 0
	if base.B2i32(qz == ic)|base.B2i32(et == ic) != 0 {
		goto fA
	}
	eu = bq
fB:
	qC = m.G1
	if qC == 0 {
		goto fC
	}
	ev = c5
	ew = c6
	ex = c7
fD:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(et == 1) != 0 {
		goto fE
	}
M:
	qI = m.G1
	if qI == 0 {
		goto fF
	}
N:
	qS = m.G1
	if qS == 1 {
		r = O
		s = bo
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 14
		goto b
	}
	goto ca
fs:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 20
	qh = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(bp)))
	qj = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	c5 = qi
	c6 = qj
	c7 = qk
	bq = ql
	h9 = qm
	goto ft
O:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = ij
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ie
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ig
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = ih
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ii
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = aQ
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 20
	goto N
fu:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	et = qt
	goto fv
fw:
	qv = m.G0
	ia = qv - 16
	m.G0 = ia
	m.StepsLeft = b - 1
	qw = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	aQ = ia
	ib = base.B2i32(qx == 2)
	goto fx
fy:
	if ib != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bq
	goto fz
fA:
	id = 0
	m.StepsLeft = b - 1
	qA = Fn5107(m, id, c5, c6, c7, bq)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		ie = c5
		ig = c6
		ih = c7
		ii = bq
		ij = id
		goto O
	}
	eu = qA
	goto fB
fC:
	qD = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = eu
	qE = *(*int32)(unsafe.Add(a, _consts[69]))
	ev = qE
	ew = aQ + 12
	ex = qD
	goto fD
fE:
	ey = 1
	m.StepsLeft = b - 1
	qG = Fn11034(m, ex, ev, ey, ew)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == ey {
		ie = ev
		ig = ew
		ih = ex
		ii = eu
		ij = ey
		goto O
	}
	goto M
fF:
	m.G0 = aQ + 16
	goto N
cc:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = J
	bs = q + 48
	goto cd
ce:
	ez = 0
	qW = m.G1
	if qW == 2 {
		goto fG
	}
	c8 = O
	c9 = P
	da = 25299884
	bu = bs
	il = ez
fH:
	q6 = m.G1
	if q6 == 2 {
		goto fI
	}
	eA = ez
fJ:
	rd = m.G1
	if rd == 0 {
		goto fK
	}
	aR = il
	in = ez
fL:
	rh = m.G1
	if rh == 0 {
		goto fM
	}
fN:
	ri = m.G1
	io = 0
	if base.B2i32(ri == io)|base.B2i32(eA == io) != 0 {
		goto fO
	}
	eB = bu
fP:
	rl = m.G1
	if rl == 0 {
		goto fQ
	}
	eC = c8
	eD = c9
	eE = da
fR:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(eA == 1) != 0 {
		goto fS
	}
P:
	rr = m.G1
	if rr == 0 {
		goto fT
	}
Q:
	rB = m.G1
	if rB == 1 {
		r = O
		s = bs
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 15
		goto b
	}
	goto cf
fG:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 20
	q0 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(q0)))
	q1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	q2 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	q3 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	q4 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	q5 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	c8 = q1
	c9 = q2
	da = q3
	bu = q4
	il = q5
	goto fH
R:
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = iu
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + 4
	rx = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = iq
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = ir
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = is
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = it
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = aR
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA + 20
	goto Q
fI:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 4
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	eA = rc
	goto fJ
fK:
	re = m.G0
	im = re - 16
	m.G0 = im
	m.StepsLeft = b - 1
	rf = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	aR = im
	in = base.B2i32(rg == 2)
	goto fL
fM:
	if in != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bu
	goto fN
fO:
	ip = 0
	m.StepsLeft = b - 1
	rj = Fn5107(m, ip, c8, c9, da, bu)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		iq = c8
		ir = c9
		is = da
		it = bu
		iu = ip
		goto R
	}
	eB = rj
	goto fP
fQ:
	rm = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eB
	rn = *(*int32)(unsafe.Add(a, _consts[69]))
	eC = rn
	eD = aR + 12
	eE = rm
	goto fR
fS:
	eF = 1
	m.StepsLeft = b - 1
	rp = Fn11034(m, eE, eC, eF, eD)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == eF {
		iq = eC
		ir = eD
		is = eE
		it = eB
		iu = eF
		goto R
	}
	goto P
fT:
	m.G0 = aR + 16
	goto Q
ch:
	db = eG
	goto ci
cj:
	if db != 0 {
		iF = db
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = J
	bw = q + 32
	goto ck
cl:
	eH = 0
	rG = m.G1
	if rG == 2 {
		goto fU
	}
	dc = O
	dd = P
	de = 25299778
	by = bw
	iv = eH
fV:
	rQ = m.G1
	if rQ == 2 {
		goto fW
	}
	eI = eH
fX:
	rX = m.G1
	if rX == 0 {
		goto fY
	}
	aS = iv
	ix = eH
fZ:
	r1 = m.G1
	if r1 == 0 {
		goto f0
	}
f1:
	r2 = m.G1
	iy = 0
	if base.B2i32(r2 == iy)|base.B2i32(eI == iy) != 0 {
		goto f2
	}
	eJ = by
f3:
	r5 = m.G1
	if r5 == 0 {
		goto f4
	}
	eK = dc
	eL = dd
	eM = de
f5:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(eI == 1) != 0 {
		goto f6
	}
S:
	sb = m.G1
	if sb == 0 {
		goto f7
	}
T:
	sl = m.G1
	if sl == 1 {
		r = O
		s = bw
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 16
		goto b
	}
	goto cm
fU:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 20
	rK = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(rK)))
	rL = *(*int32)(unsafe.Add(a, uint32(bx)))
	rM = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	rP = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	dc = rL
	dd = rM
	de = rN
	by = rO
	iv = rP
	goto fV
U:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = iE
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = iA
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = aS
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 20
	goto T
fW:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 4
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	eI = rW
	goto fX
fY:
	rY = m.G0
	iw = rY - 16
	m.G0 = iw
	m.StepsLeft = b - 1
	rZ = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	aS = iw
	ix = base.B2i32(r0 == 2)
	goto fZ
f0:
	if ix != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = by
	goto f1
f2:
	iz = 0
	m.StepsLeft = b - 1
	r3 = Fn5107(m, iz, dc, dd, de, by)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		iA = dc
		iB = dd
		iC = de
		iD = by
		iE = iz
		goto U
	}
	eJ = r3
	goto f3
f4:
	r6 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = eJ
	r7 = *(*int32)(unsafe.Add(a, _consts[69]))
	eK = r7
	eL = aS + 12
	eM = r6
	goto f5
f6:
	eN = 1
	m.StepsLeft = b - 1
	r9 = Fn11034(m, eM, eK, eN, eL)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == eN {
		iA = eK
		iB = eL
		iC = eM
		iD = eJ
		iE = eN
		goto U
	}
	goto S
f7:
	m.G0 = aS + 16
	goto T
co:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J
	bA = q + 16
	goto cp
cq:
	eO = 0
	sp = m.G1
	if sp == 2 {
		goto f8
	}
	df = O
	dg = P
	dh = 25299818
	bC = bA
	iG = eO
f9:
	sz = m.G1
	if sz == 2 {
		goto ga
	}
	eP = eO
gb:
	sG = m.G1
	if sG == 0 {
		goto gc
	}
	aT = iG
	iI = eO
gd:
	sK = m.G1
	if sK == 0 {
		goto ge
	}
gf:
	sL = m.G1
	iJ = 0
	if base.B2i32(sL == iJ)|base.B2i32(eP == iJ) != 0 {
		goto gg
	}
	eQ = bC
gh:
	sO = m.G1
	if sO == 0 {
		goto gi
	}
	eR = df
	eS = dg
	eT = dh
gj:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(eP == 1) != 0 {
		goto gk
	}
V:
	sU = m.G1
	if sU == 0 {
		goto gl
	}
W:
	s4 = m.G1
	if s4 == 1 {
		r = O
		s = bA
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 17
		goto b
	}
	goto cr
f8:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 20
	st = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(st)))
	su = *(*int32)(unsafe.Add(a, uint32(bB)))
	sv = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	sx = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	sy = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	df = su
	dg = sv
	dh = sw
	bC = sx
	iG = sy
	goto f9
X:
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = iP
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ + 4
	s0 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = iL
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = iM
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = iO
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = aT
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 20
	goto W
ga:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 4
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	eP = sF
	goto gb
gc:
	sH = m.G0
	iH = sH - 16
	m.G0 = iH
	m.StepsLeft = b - 1
	sI = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	aT = iH
	iI = base.B2i32(sJ == 2)
	goto gd
ge:
	if iI != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bC
	goto gf
gg:
	iK = 0
	m.StepsLeft = b - 1
	sM = Fn5107(m, iK, df, dg, dh, bC)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		iL = df
		iM = dg
		iN = dh
		iO = bC
		iP = iK
		goto X
	}
	eQ = sM
	goto gh
gi:
	sP = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = eQ
	sQ = *(*int32)(unsafe.Add(a, _consts[69]))
	eR = sQ
	eS = aT + 12
	eT = sP
	goto gj
gk:
	eU = 1
	m.StepsLeft = b - 1
	sS = Fn11034(m, eT, eR, eU, eS)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == eU {
		iL = eR
		iM = eS
		iN = eT
		iO = eQ
		iP = eU
		goto X
	}
	goto V
gl:
	m.G0 = aT + 16
	goto W
ct:
	iR = base.B2i32(N == 0)
	if N == 0 {
		d = eV
		k = iR
		f = eW
		l = N
		n = J
		h = R
		o = F
		i = L
		goto a
	}
	iS = iR
	goto cu
cv:
	A = aB & 159
	goto c
cw:
	eX = d + 40
	s9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = f
	iT = *(*int32)(unsafe.Add(a, uint32(d+184)))
	di = base.B2i32(iT == 0)
	aC = eX
	a1 = s9 - f
	aD = iT
	goto cx
cy:
	if di != 0 {
		e0 = di
		dl = f
		dm = h
		dn = i
		goto cL
	}
	iU = d + 48
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = f - iV
	bE = iV
	bF = iW
	bG = iU
	dj = base.B2i32(iW <= 0)
	goto cz
cA:
	if dj != 0 {
		eY = bE
		eZ = dj
		goto cG
	}
	tc = *(*int32)(unsafe.Add(a, uint32(d+156)))
	dk = tc
	goto cB
cC:
	iX = 0
	m.StepsLeft = b - 1
	Fn8068(m, d, aD, bE, bF, dk, iX, iX)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		r = d
		s = bE
		t = bF
		u = aC
		v = a1
		w = bG
		x = aD
		y = dk
		z = 18
		goto b
	}
	goto cD
cE:
	tg = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(d+196))) = tg
	th = *(*int32)(unsafe.Add(a, uint32(d+40)))
	ti = *(*int32)(unsafe.Add(a, uint32(d+36)))
	iY = th - ti
	*(*int32)(unsafe.Add(a, uint32(d+200))) = iY
	iZ = iY
	goto cF
cH:
	m.StepsLeft = b - 1
	Fn7836(m, d, 321, 8863)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		r = d
		s = eY
		t = bF
		u = aC
		v = a1
		w = bG
		x = aD
		y = eZ
		z = 19
		goto b
	}
	goto cI
cJ:
	i0 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = i0
	i1 = i0
	goto cK
cM:
	m.StepsLeft = b - 1
	Fn7837(m, d, 321, 8866)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		r = d
		s = e0
		t = dl
		u = aC
		v = a1
		w = dm
		x = aD
		y = dn
		z = 20
		goto b
	}
	goto cN
cO:
	tp = *(*int32)(unsafe.Add(a, uint32(aC)))
	e1 = a1 + tp
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1
	i2 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = i2
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = i2
	e2 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = e1 - e2
	tq = *(*int32)(unsafe.Add(a, uint32(d+48)))
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = tq - e2
	do = q + 80
	e3 = e2
	dp = e1
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn7851(m, d, do, 25171657)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		r = d
		s = do
		t = dl
		u = e3
		v = dp
		w = dm
		x = aD
		y = dn
		z = 21
		goto b
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn7837(m, d, 321, 8457)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		r = d
		s = do
		t = dl
		u = e3
		v = dp
		w = dm
		x = aD
		y = dn
		z = 22
		goto b
	}
	goto cT
cU:
	i3 = dp
	goto cV
cW:
	m.G0 = q + 96
	m.StepsLeft = b
	return A
}
func Fn8638(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bf, bg, bh, bi, bj, aB, bk, bl, bm, aC, h, aS, bn, bo, bp int32
	var bq, br, bs, bt, c, bu, bv, aT, g, bw, aU, bx, by, ar, bz, bA int32
	var bB, aV, bC, as, bD, bE, bF, bG, aD, bH, bI, at, bJ, bK, bL, i int32
	var bM, bN, au, bO, bP, bQ, bR, bS, bT, aW, bU, bV, aE, aF, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, aX, aY, b4, b5, b6, b7, b8, b9, ca, aZ int32
	var cb, cc, cd, ce, cf, cg, ch, av, j, ci, cj, ck, cl, k, cm, cn int32
	var co, l, cp, cq, cr, cs, n, ct, cu, cv, o, cw, a0, cx, cy, cz int32
	var p, cA, cB, cC, q, cD, a1, cE, cF, cG, r, cH, cI, cJ, s, cK int32
	var a2, cL, cM, cN, t, cO, cP, cQ, u, cR, a3, cS, cT, cU, v, cV int32
	var cW, cX, w, cY, cZ, c0, c1, x, c2, c3, c4, y, c5, c6, c7, c8 int32
	var z, c9, da, db, A, dc, dd, de, df, B, dg, a4, dh, di, C, dj int32
	var a5, dk, dl, dm, D, dn, do, dp, E, dq, dr, ds, dt, F, du, dv int32
	var dw, aw, dx, dy, dz, dA, dB, ax, ay, dC, a6, dD, dE, dF, dG, dH int32
	var aG, dI, dJ, dK, aH, aI, aJ, dL, dM, dN, dO, dP, dQ, dR, dS, a7 int32
	var a8, dT, dU, dV, dW, dX, dY, dZ, aK, d0, d1, d2, d3, d4, d5, d6 int32
	var az, G, d7, d8, d9, ea, eb, ec, aL, ed, ee, ef, aM, aN, aO, eg int32
	var eh, ei, ej, ek, el, em, en, a9, ba, eo, ep, eq, er, es, et, eu int32
	var aP, ev, ew, ex, ey, ez, eA, H, eB, eC, eD, I, eE, eF, eG, eH int32
	var J, eI, eJ, eK, K, eL, eM, eN, eO, L, eP, eQ, eR, N, eS, eT int32
	var eU, eV, O, eW, eX, eY, P, eZ, e0, e1, e2, Q, e3, e4, e5, R int32
	var e6, e7, e8, e9, S, fa, fb, fc, T, fd, fe, ff, fg, U, fh, fi int32
	var fj, V, fk, fl, fm, fn, W, fo, fp, fq, X, fr, fs, ft, fu, Y int32
	var fv, fw, fx, Z, fy, fz, fA, fB, aa, fC, fD, fE, ab, fF, fG, fH int32
	var fI, ac, fJ, fK, fL, ad, fM, fN, fO, fP, ae, fQ, fR, fS, af, fT int32
	var fU, fV, fW, ag, fX, fY, fZ, ah, f0, bb, f1, f2, f3, ai, f4, f5 int32
	var f6, aj, f7, bc, f8, f9, ga, ak, gb, gc, gd, al, ge, bd, gf, gg int32
	var gh, am, gi, gj, gk, an, gl, gm, gn, gp, ao, gq, gr, gs, ap, gt int32
	var be, gu, gv, gw, aA, gx, gy, gz, aQ, gA, gB, gC, d, e, f, gD int32
	var gE, gF, gG, gH, gI, aR, gJ, gK, gL int32
	aq = 0
	bf = m.G1
	if bf == 2 {
		goto e
	}
	aC = aq
	h = aq
	aS = aq
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	c = aq
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	g = aS
j:
	bw = m.G1
	aU = 0
	if base.B2i32(bw == aU)|base.B2i32(c == aU) != 0 {
		goto k
	}
	ar = aC
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
n:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(c == 1) != 0 {
		goto o
	}
	as = ar
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(c == 2) != 0 {
		goto s
	}
	aD = as
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	at = aD
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	i = at
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	au = h
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 4) != 0 {
		goto A
	}
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	av = i
	j = au
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 5) != 0 {
		goto E
	}
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	k = av
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 6) != 0 {
		goto I
	}
	l = j
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(c == 7) != 0 {
		goto K
	}
L:
	cr = m.G1
	if cr == 0 {
		goto M
	}
	n = k
N:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 8) != 0 {
		goto O
	}
	o = l
P:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 9) != 0 {
		goto Q
	}
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	p = n
T:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(c == 10) != 0 {
		goto U
	}
	q = o
V:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 11) != 0 {
		goto W
	}
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	r = p
Z:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(c == 12) != 0 {
		goto aa
	}
	s = q
ab:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 13) != 0 {
		goto ac
	}
ad:
	cM = m.G1
	if cM == 0 {
		goto ae
	}
	t = r
af:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(c == 14) != 0 {
		goto ag
	}
	u = s
ah:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 15) != 0 {
		goto ai
	}
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	v = t
al:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(c == 16) != 0 {
		goto am
	}
	w = u
an:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 17) != 0 {
		goto ao
	}
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	x = v
ar:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(c == 18) != 0 {
		goto as
	}
	y = w
at:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 19) != 0 {
		goto au
	}
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	z = x
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(c == 20) != 0 {
		goto ay
	}
	A = y
az:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 21) != 0 {
		goto aA
	}
aB:
	de = m.G1
	if de == 0 {
		goto aC
	}
	B = z
aD:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(c == 22) != 0 {
		goto aE
	}
	C = A
aF:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 23) != 0 {
		goto aG
	}
aH:
	dl = m.G1
	if dl == 0 {
		goto aI
	}
	D = B
aJ:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(c == 24) != 0 {
		goto aK
	}
	E = C
aL:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 25) != 0 {
		goto aM
	}
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	F = D
aP:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(c == 26) != 0 {
		goto aQ
	}
	aw = E
aR:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 27) != 0 {
		goto aS
	}
aT:
	dz = m.G1
	if dz == 0 {
		goto aU
	}
	ax = F
	ay = aw
aV:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(c == 28) != 0 {
		goto aW
	}
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
	az = ax
	G = ay
aZ:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(c == 29) != 0 {
		goto a0
	}
a1:
	ez = m.G1
	if ez == 0 {
		goto a2
	}
	H = az
a3:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(c == 30) != 0 {
		goto a4
	}
	I = G
a5:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(c == 31) != 0 {
		goto a6
	}
a7:
	eG = m.G1
	if eG == 0 {
		goto a8
	}
	J = H
a9:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(c == 32) != 0 {
		goto ba
	}
	K = I
bb:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(c == 33) != 0 {
		goto bc
	}
bd:
	eN = m.G1
	if eN == 0 {
		goto be
	}
	L = J
bf:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 34) != 0 {
		goto bg
	}
	N = K
bh:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 35) != 0 {
		goto bi
	}
bj:
	eU = m.G1
	if eU == 0 {
		goto bk
	}
	O = L
bl:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(c == 36) != 0 {
		goto bm
	}
	P = N
bn:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 37) != 0 {
		goto bo
	}
bp:
	e1 = m.G1
	if e1 == 0 {
		goto bq
	}
	Q = O
br:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(c == 38) != 0 {
		goto bs
	}
	R = P
bt:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(c == 39) != 0 {
		goto bu
	}
bv:
	e8 = m.G1
	if e8 == 0 {
		goto bw
	}
	S = Q
bx:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 40) != 0 {
		goto by
	}
	T = R
bz:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 41) != 0 {
		goto bA
	}
bB:
	ff = m.G1
	if ff == 0 {
		goto bC
	}
	U = S
bD:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(c == 42) != 0 {
		goto bE
	}
	V = T
bF:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 43) != 0 {
		goto bG
	}
bH:
	fm = m.G1
	if fm == 0 {
		goto bI
	}
	W = U
bJ:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(c == 44) != 0 {
		goto bK
	}
	X = V
bL:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 45) != 0 {
		goto bM
	}
bN:
	ft = m.G1
	if ft == 0 {
		goto bO
	}
	Y = W
bP:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 46) != 0 {
		goto bQ
	}
	Z = X
bR:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 47) != 0 {
		goto bS
	}
bT:
	fA = m.G1
	if fA == 0 {
		goto bU
	}
	aa = Y
bV:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 48) != 0 {
		goto bW
	}
	ab = Z
bX:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 49) != 0 {
		goto bY
	}
bZ:
	fH = m.G1
	if fH == 0 {
		goto b0
	}
	ac = aa
b1:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(c == 50) != 0 {
		goto b2
	}
	ad = ab
b3:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 51) != 0 {
		goto b4
	}
b5:
	fO = m.G1
	if fO == 0 {
		goto b6
	}
	ae = ac
b7:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 52) != 0 {
		goto b8
	}
	af = ad
b9:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 53) != 0 {
		goto ca
	}
cb:
	fV = m.G1
	if fV == 0 {
		goto cc
	}
	ag = ae
cd:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 54) != 0 {
		goto ce
	}
	ah = af
cf:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(c == 55) != 0 {
		goto cg
	}
ch:
	f2 = m.G1
	if f2 == 0 {
		goto ci
	}
	ai = ag
cj:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 56) != 0 {
		goto ck
	}
	aj = ah
cl:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 57) != 0 {
		goto cm
	}
cn:
	f9 = m.G1
	if f9 == 0 {
		goto co
	}
	ak = ai
cp:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 58) != 0 {
		goto cq
	}
	al = aj
cr:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 59) != 0 {
		goto cs
	}
ct:
	gg = m.G1
	if gg == 0 {
		goto cu
	}
	am = ak
cv:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(c == 60) != 0 {
		goto cw
	}
	an = al
cx:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(c == 61) != 0 {
		goto cy
	}
cz:
	gn = m.G1
	if gn == 0 {
		goto cA
	}
	ao = am
cB:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 62) != 0 {
		goto cC
	}
	ap = an
cD:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 63) != 0 {
		goto cE
	}
cF:
	gv = m.G1
	if gv == 0 {
		goto cG
	}
	aA = ao
cH:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(c == 64) != 0 {
		goto cI
	}
	aQ = ap
cJ:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(c == 65) != 0 {
		goto cK
	}
cL:
	gC = m.G1
	if gC == 0 {
		goto cM
	}
cN:
	m.StepsLeft = b
	return
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(aB)))
	bl = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = bk
	h = bm
	aS = bl
	goto f
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = f
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = d
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = g
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 12
	m.StepsLeft = b
	return
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	c = bt
	goto h
i:
	bv = m.G0
	aT = bv - 16
	m.G0 = aT
	g = aT
	goto j
k:
	m.StepsLeft = b - 1
	bx = Fn10027(m, 25235042, 5)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		d = aC
		e = h
		f = 0
		goto a
	}
	ar = bx
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[70])) = ar
	goto n
o:
	m.StepsLeft = b - 1
	bB = Fn10027(m, 25283752, 3)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bC = m.G1
	if bC == aV {
		d = ar
		e = h
		f = aV
		goto a
	}
	as = bB
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[71])) = as
	goto r
s:
	m.StepsLeft = b - 1
	bF = Fn10027(m, 25240912, 4)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		d = as
		e = h
		f = 2
		goto a
	}
	aD = bF
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[72])) = aD
	*(*int32)(unsafe.Add(a, uint32(g))) = 25235042
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25283752
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[73]))
	at = bI
	goto v
w:
	m.StepsLeft = b - 1
	bK = Fn9957(m, 25275052, at, 4149, g)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		d = at
		e = h
		f = 3
		goto a
	}
	i = bK
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[74])) = i
	bN = *(*int32)(unsafe.Add(a, _consts[75]))
	au = bN
	goto z
A:
	bP = m.G1
	if bP == 2 {
		goto cO
	}
	aE = i
	aF = au
cP:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto cQ
	}
	aX = 0
cR:
	if base.B2i32(bW == 0)|base.B2i32(aX == 0) != 0 {
		goto cS
	}
b:
	ce = m.G1
	if ce == 1 {
		d = i
		e = au
		f = 4
		goto a
	}
	goto B
cO:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	bV = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aE = bU
	aF = bV
	goto cP
cT:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aY
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aE
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aF
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	goto b
cQ:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aX = b3
	goto cR
cS:
	aY = 0
	m.StepsLeft = b - 1
	Fn4461(m, aE, aF, aY)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto cT
	}
	goto b
C:
	cg = *(*int32)(unsafe.Add(a, _consts[73]))
	ch = *(*int32)(unsafe.Add(a, _consts[74]))
	av = ch
	j = cg
	goto D
E:
	m.StepsLeft = b - 1
	Fn7326(m, av, j, 4150, 4151)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		d = av
		e = j
		f = 5
		goto a
	}
	goto F
G:
	cl = *(*int32)(unsafe.Add(a, _consts[74]))
	k = cl
	goto H
I:
	m.StepsLeft = b - 1
	cn = Fn10027(m, 25255550, 10)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		d = k
		e = j
		f = 6
		goto a
	}
	l = cn
	goto J
K:
	m.StepsLeft = b - 1
	Fn4500(m, k, l, 4152, -1)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		d = k
		e = l
		f = 7
		goto a
	}
	goto L
M:
	cs = *(*int32)(unsafe.Add(a, _consts[74]))
	n = cs
	goto N
O:
	m.StepsLeft = b - 1
	cu = Fn10027(m, 25168294, 15)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		d = n
		e = l
		f = 8
		goto a
	}
	o = cu
	goto P
Q:
	a0 = 1
	m.StepsLeft = b - 1
	Fn4500(m, n, o, 4153, a0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == a0 {
		d = n
		e = o
		f = 9
		goto a
	}
	goto R
S:
	cz = *(*int32)(unsafe.Add(a, _consts[74]))
	p = cz
	goto T
U:
	m.StepsLeft = b - 1
	cB = Fn10027(m, 25333715, 2)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		d = p
		e = o
		f = 10
		goto a
	}
	q = cB
	goto V
W:
	a1 = 1
	m.StepsLeft = b - 1
	Fn4500(m, p, q, 4154, a1)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == a1 {
		d = p
		e = q
		f = 11
		goto a
	}
	goto X
Y:
	cG = *(*int32)(unsafe.Add(a, _consts[74]))
	r = cG
	goto Z
aa:
	m.StepsLeft = b - 1
	cI = Fn10027(m, 25333620, 3)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		d = r
		e = q
		f = 12
		goto a
	}
	s = cI
	goto ab
ac:
	a2 = 1
	m.StepsLeft = b - 1
	Fn4500(m, r, s, 4155, a2)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == a2 {
		d = r
		e = s
		f = 13
		goto a
	}
	goto ad
ae:
	cN = *(*int32)(unsafe.Add(a, _consts[74]))
	t = cN
	goto af
ag:
	m.StepsLeft = b - 1
	cP = Fn10027(m, 25330021, 4)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		d = t
		e = s
		f = 14
		goto a
	}
	u = cP
	goto ah
ai:
	a3 = 1
	m.StepsLeft = b - 1
	Fn4500(m, t, u, 4156, a3)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == a3 {
		d = t
		e = u
		f = 15
		goto a
	}
	goto aj
ak:
	cU = *(*int32)(unsafe.Add(a, _consts[74]))
	v = cU
	goto al
am:
	m.StepsLeft = b - 1
	cW = Fn10027(m, 25247829, 4)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		d = v
		e = u
		f = 16
		goto a
	}
	w = cW
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4500(m, v, w, 4157, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		d = v
		e = w
		f = 17
		goto a
	}
	goto ap
aq:
	c1 = *(*int32)(unsafe.Add(a, _consts[74]))
	x = c1
	goto ar
as:
	m.StepsLeft = b - 1
	c3 = Fn10027(m, 25248471, 4)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		d = x
		e = w
		f = 18
		goto a
	}
	y = c3
	goto at
au:
	m.StepsLeft = b - 1
	Fn4500(m, x, y, 4158, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = x
		e = y
		f = 19
		goto a
	}
	goto av
aw:
	c8 = *(*int32)(unsafe.Add(a, _consts[74]))
	z = c8
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn10027(m, 25223315, 4)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		d = z
		e = y
		f = 20
		goto a
	}
	A = da
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4500(m, z, A, 4159, -1)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		d = z
		e = A
		f = 21
		goto a
	}
	goto aB
aC:
	df = *(*int32)(unsafe.Add(a, _consts[74]))
	B = df
	goto aD
aE:
	a4 = 1
	m.StepsLeft = b - 1
	dh = Fn10027(m, 25371862, a4)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a4 {
		d = B
		e = A
		f = 22
		goto a
	}
	C = dh
	goto aF
aG:
	a5 = 1
	m.StepsLeft = b - 1
	Fn4500(m, B, C, 4160, a5)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == a5 {
		d = B
		e = C
		f = 23
		goto a
	}
	goto aH
aI:
	dm = *(*int32)(unsafe.Add(a, _consts[74]))
	D = dm
	goto aJ
aK:
	m.StepsLeft = b - 1
	do = Fn10027(m, 25248442, 12)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		d = D
		e = C
		f = 24
		goto a
	}
	E = do
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4500(m, D, E, 4161, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		d = D
		e = E
		f = 25
		goto a
	}
	goto aN
aO:
	dt = *(*int32)(unsafe.Add(a, _consts[74]))
	F = dt
	goto aP
aQ:
	m.StepsLeft = b - 1
	dv = Fn10027(m, 25248288, 7)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		d = F
		e = E
		f = 26
		goto a
	}
	aw = dv
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4500(m, F, aw, 4162, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = F
		e = aw
		f = 27
		goto a
	}
	goto aT
aU:
	dA = *(*int32)(unsafe.Add(a, _consts[70]))
	dB = *(*int32)(unsafe.Add(a, _consts[74]))
	ax = dB
	ay = dA
	goto aV
aW:
	a6 = 0
	dD = m.G1
	if dD == 2 {
		goto cU
	}
	aH = ax
	aI = ay
	aJ = a6
cV:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto cW
	}
	a7 = a6
cX:
	if base.B2i32(dL == 0)|base.B2i32(a7 == 0) != 0 {
		goto cY
	}
c:
	d3 = m.G1
	if d3 == 1 {
		d = ax
		e = ay
		f = 28
		goto a
	}
	goto aX
cU:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = dI
	aI = dJ
	aJ = dK
	goto cV
cZ:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 12
	goto c
cW:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a7 = dS
	goto cX
cY:
	a8 = 1
	m.StepsLeft = b - 1
	Fn11000(m, aH, aI, 3, aJ, a8)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == a8 {
		goto cZ
	}
	goto c
aY:
	d5 = *(*int32)(unsafe.Add(a, _consts[71]))
	d6 = *(*int32)(unsafe.Add(a, _consts[74]))
	az = d6
	G = d5
	goto aZ
a0:
	d8 = m.G1
	if d8 == 2 {
		goto c0
	}
	aM = az
	aN = G
	aO = 1
c1:
	eg = m.G1
	eh = m.G1
	if eh == 2 {
		goto c2
	}
	a9 = 0
c3:
	if base.B2i32(eg == 0)|base.B2i32(a9 == 0) != 0 {
		goto c4
	}
d:
	ey = m.G1
	if ey == 1 {
		d = az
		e = G
		f = 29
		goto a
	}
	goto a1
c0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	ee = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = ed
	aN = ee
	aO = ef
	goto c1
c5:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	goto d
c2:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	a9 = en
	goto c3
c4:
	ba = 1
	m.StepsLeft = b - 1
	Fn11000(m, aM, aN, 3, aO, ba)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == ba {
		goto c5
	}
	goto d
a2:
	eA = *(*int32)(unsafe.Add(a, _consts[74]))
	H = eA
	goto a3
a4:
	m.StepsLeft = b - 1
	eC = Fn10027(m, 25174922, 5)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		d = H
		e = G
		f = 30
		goto a
	}
	I = eC
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4500(m, H, I, 4163, -1)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		d = H
		e = I
		f = 31
		goto a
	}
	goto a7
a8:
	eH = *(*int32)(unsafe.Add(a, _consts[74]))
	J = eH
	goto a9
ba:
	m.StepsLeft = b - 1
	eJ = Fn10027(m, 25176218, 4)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		d = J
		e = I
		f = 32
		goto a
	}
	K = eJ
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4500(m, J, K, 4164, -1)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		d = J
		e = K
		f = 33
		goto a
	}
	goto bd
be:
	eO = *(*int32)(unsafe.Add(a, _consts[74]))
	L = eO
	goto bf
bg:
	m.StepsLeft = b - 1
	eQ = Fn10027(m, 25234845, 3)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		d = L
		e = K
		f = 34
		goto a
	}
	N = eQ
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4500(m, L, N, 4165, -1)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		d = L
		e = N
		f = 35
		goto a
	}
	goto bj
bk:
	eV = *(*int32)(unsafe.Add(a, _consts[74]))
	O = eV
	goto bl
bm:
	m.StepsLeft = b - 1
	eX = Fn10027(m, 25171755, 3)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		d = O
		e = N
		f = 36
		goto a
	}
	P = eX
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4500(m, O, P, 4166, -1)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = O
		e = P
		f = 37
		goto a
	}
	goto bp
bq:
	e2 = *(*int32)(unsafe.Add(a, _consts[74]))
	Q = e2
	goto br
bs:
	m.StepsLeft = b - 1
	e4 = Fn10027(m, 25171742, 6)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		d = Q
		e = P
		f = 38
		goto a
	}
	R = e4
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4500(m, Q, R, 4167, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		d = Q
		e = R
		f = 39
		goto a
	}
	goto bv
bw:
	e9 = *(*int32)(unsafe.Add(a, _consts[74]))
	S = e9
	goto bx
by:
	m.StepsLeft = b - 1
	fb = Fn10027(m, 25255001, 4)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		d = S
		e = R
		f = 40
		goto a
	}
	T = fb
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4500(m, S, T, 4168, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		d = S
		e = T
		f = 41
		goto a
	}
	goto bB
bC:
	fg = *(*int32)(unsafe.Add(a, _consts[74]))
	U = fg
	goto bD
bE:
	m.StepsLeft = b - 1
	fi = Fn10027(m, 25301486, 4)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		d = U
		e = T
		f = 42
		goto a
	}
	V = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4500(m, U, V, 4169, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		d = U
		e = V
		f = 43
		goto a
	}
	goto bH
bI:
	fn = *(*int32)(unsafe.Add(a, _consts[74]))
	W = fn
	goto bJ
bK:
	m.StepsLeft = b - 1
	fp = Fn10027(m, 25184734, 6)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		d = W
		e = V
		f = 44
		goto a
	}
	X = fp
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4500(m, W, X, 4170, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		d = W
		e = X
		f = 45
		goto a
	}
	goto bN
bO:
	fu = *(*int32)(unsafe.Add(a, _consts[74]))
	Y = fu
	goto bP
bQ:
	m.StepsLeft = b - 1
	fw = Fn10027(m, 25199121, 7)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		d = Y
		e = X
		f = 46
		goto a
	}
	Z = fw
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4500(m, Y, Z, 4169, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = Y
		e = Z
		f = 47
		goto a
	}
	goto bT
bU:
	fB = *(*int32)(unsafe.Add(a, _consts[74]))
	aa = fB
	goto bV
bW:
	m.StepsLeft = b - 1
	fD = Fn10027(m, 25200457, 4)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		d = aa
		e = Z
		f = 48
		goto a
	}
	ab = fD
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn4500(m, aa, ab, 4171, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		d = aa
		e = ab
		f = 49
		goto a
	}
	goto bZ
b0:
	fI = *(*int32)(unsafe.Add(a, _consts[74]))
	ac = fI
	goto b1
b2:
	m.StepsLeft = b - 1
	fK = Fn10027(m, 25186426, 7)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = ac
		e = ab
		f = 50
		goto a
	}
	ad = fK
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4500(m, ac, ad, 4172, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		d = ac
		e = ad
		f = 51
		goto a
	}
	goto b5
b6:
	fP = *(*int32)(unsafe.Add(a, _consts[74]))
	ae = fP
	goto b7
b8:
	m.StepsLeft = b - 1
	fR = Fn10027(m, 25330923, 12)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = ae
		e = ad
		f = 52
		goto a
	}
	af = fR
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4500(m, ae, af, 4173, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		d = ae
		e = af
		f = 53
		goto a
	}
	goto cb
cc:
	fW = *(*int32)(unsafe.Add(a, _consts[74]))
	ag = fW
	goto cd
ce:
	m.StepsLeft = b - 1
	fY = Fn10027(m, 25329766, 7)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		d = ag
		e = af
		f = 54
		goto a
	}
	ah = fY
	goto cf
cg:
	bb = 1
	m.StepsLeft = b - 1
	Fn4500(m, ag, ah, 4174, bb)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == bb {
		d = ag
		e = ah
		f = 55
		goto a
	}
	goto ch
ci:
	f3 = *(*int32)(unsafe.Add(a, _consts[74]))
	ai = f3
	goto cj
ck:
	m.StepsLeft = b - 1
	f5 = Fn10027(m, 25330864, 8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		d = ai
		e = ah
		f = 56
		goto a
	}
	aj = f5
	goto cl
cm:
	bc = 1
	m.StepsLeft = b - 1
	Fn4500(m, ai, aj, 4174, bc)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == bc {
		d = ai
		e = aj
		f = 57
		goto a
	}
	goto cn
co:
	ga = *(*int32)(unsafe.Add(a, _consts[74]))
	ak = ga
	goto cp
cq:
	m.StepsLeft = b - 1
	gc = Fn10027(m, 25329731, 6)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		d = ak
		e = aj
		f = 58
		goto a
	}
	al = gc
	goto cr
cs:
	bd = 1
	m.StepsLeft = b - 1
	Fn4500(m, ak, al, 4175, bd)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == bd {
		d = ak
		e = al
		f = 59
		goto a
	}
	goto ct
cu:
	gh = *(*int32)(unsafe.Add(a, _consts[74]))
	am = gh
	goto cv
cw:
	m.StepsLeft = b - 1
	gj = Fn10027(m, 25177776, 5)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		d = am
		e = al
		f = 60
		goto a
	}
	an = gj
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4500(m, am, an, 4176, -1)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		d = am
		e = an
		f = 61
		goto a
	}
	goto cz
cA:
	gp = *(*int32)(unsafe.Add(a, _consts[74]))
	ao = gp
	goto cB
cC:
	m.StepsLeft = b - 1
	gr = Fn10027(m, 25329815, 8)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		d = ao
		e = an
		f = 62
		goto a
	}
	ap = gr
	goto cD
cE:
	be = 1
	m.StepsLeft = b - 1
	Fn4500(m, ao, ap, 4177, be)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == be {
		d = ao
		e = ap
		f = 63
		goto a
	}
	goto cF
cG:
	gw = *(*int32)(unsafe.Add(a, _consts[74]))
	aA = gw
	goto cH
cI:
	m.StepsLeft = b - 1
	gy = Fn10027(m, 25223135, 5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		d = aA
		e = ap
		f = 64
		goto a
	}
	aQ = gy
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn4500(m, aA, aQ, 4178, -1)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		d = aA
		e = aQ
		f = 65
		goto a
	}
	goto cL
cM:
	m.G0 = g + 16
	goto cN
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, hp, hq, hr, hs, ht, G, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, eo, ep, cX, cY, eq, er, es, et, eu, ev, ew, ex int32
	var ey, hH, hI, hJ, hK, hL, hM, hN, g, hO, hP, ez, eA, eB, eC, r int32
	var eD, eE, eF, f, cZ, e, c0, eG, c1, eH, c2, aL, c3, w, c4, t int32
	var c5, u, c6, s, c7, I, c8, hQ, bi, J, hR, bj, hS, eI, hT, bk int32
	var bl, hU, eJ, eK, hV, hW, c9, hX, ao, bm, hY, hZ, aM, h0, eL, h1 int32
	var h2, eM, h3, da, h4, bn, h5, eN, h6, h7, eO, bo, v, h8, eP, ab int32
	var db, h9, dc, ia, ib, eQ, eR, eS, eT, dd, ic, id, ie, ah, ig, eU int32
	var aN, ih, ii, ij, ik, il, im, in, io, ai, ip, iq, ir, is, it, iu int32
	var iv, eV, iw, eW, ix, de, iy, eX, eY, iz, iA, iB, iC, iD, iE, iF int32
	var eZ, iG, iH, iI, iJ, iK, df, iL, bp, iM, e0, aO, aj, iN, bq, iO int32
	var e1, iP, iQ, dg, iR, dh, e2, di, br, F, iS, bs, iT, e3, iU, iV int32
	var c, iW, bt, dj, iX, dk, e4, e5, iY, bu, ac, iZ, ap, e6, i0, e7 int32
	var e8, e9, fa, i1, fb, fc, fd, aP, aQ, bv, dl, i2, i3, i4, dm, i5 int32
	var bw, aR, i6, bx, i7, fe, i8, i9, ff, ad, x, ja, by, jb, fg, dn int32
	var jc, jd, fh, fi, fj, bz, je, do, jf, jg, jh, ji, jj, bA, jk, jl int32
	var jm, jn, aq, ak, fk, fl, jo, jp, jq, jr, js, jt, ju, aS, jv, jw int32
	var fm, K, bB, jx, fn, jy, fo, jz, jA, dp, jB, T, jC, aT, jD, jE int32
	var jF, jG, fp, jH, dq, jI, aU, jJ, bC, bD, jK, fq, jL, jM, jN, jO int32
	var bE, jP, fr, jQ, jR, fs, dr, jS, bF, bG, bH, bI, jT, jU, jV, jW int32
	var jX, jY, bJ, jZ, j0, j1, ft, j2, ds, j3, bK, ar, j4, bL, j5, fu int32
	var j6, j7, fv, bM, C, j8, dt, bN, j9, du, fw, fx, ka, dv, X, kb int32
	var as, fy, kc, fz, fA, fB, fC, kd, fD, fE, fF, aV, aW, dw, bO, ke int32
	var kf, kg, dx, kh, bP, aX, ki, bQ, kj, fG, kk, kl, fH, y, ae, km int32
	var bR, kn, fI, dy, ko, kp, fJ, fK, fL, bS, kq, dz, kr, ks, kt, ku int32
	var kv, bT, kw, kx, ky, kz, at, al, fM, fN, kA, kB, kC, kD, kE, kF int32
	var kG, aY, kH, kI, fO, L, bU, kJ, fP, kK, fQ, kL, kM, dA, kN, U int32
	var kO, aZ, kP, kQ, kR, kS, fR, kT, dB, kU, a0, kV, bV, bW, kW, fS int32
	var kX, kY, kZ, k0, bX, k1, fT, k2, k3, fU, dC, k4, bY, bZ, b0, b1 int32
	var k5, k6, k7, k8, k9, la, b2, lb, lc, ld, fV, le, dD, lf, au, a1 int32
	var lg, b3, lh, fW, li, lj, fX, N, Y, b4, lk, fY, ll, a2, fZ, lm int32
	var dE, ln, lo, lp, lq, lr, b5, ls, lt, lu, lv, av, b6, f0, dF, lw int32
	var lx, ly, lz, lA, lB, lC, dG, lD, f1, lE, b7, f2, lF, f3, lG, lH int32
	var dH, lI, aw, lJ, ax, dI, lK, lL, lM, lN, f4, lO, f5, b8, lP, f6 int32
	var f7, f8, f9, lQ, lR, lS, lT, lU, lV, b9, lW, lX, lY, dJ, lZ, dK int32
	var l4, ca, l5, ay, l6, ga, l7, l8, a3, l9, dL, ma, mb, mc, md, me int32
	var cb, mf, mg, mh, mi, az, cc, gb, dM, mj, mk, ml, mm, mn, mo, mp int32
	var dN, mq, gc, mr, cd, gd, ms, ge, mt, mu, dO, mv, aA, mw, aB, dP int32
	var mx, my, mz, mA, gf, mB, gg, ce, mC, gh, gi, gj, gk, mD, mE, mF int32
	var mG, mH, mI, cf, mJ, mK, mL, dQ, mM, dR, mN, mO, gl, mP, mQ, gm int32
	var cg, dS, dT, a4, mR, dU, mS, mT, mU, mV, mW, ch, mX, mY, mZ, m0 int32
	var aC, ci, gn, dV, m1, m2, m3, m4, m5, m6, m7, dW, m8, gp, m9, cj int32
	var gq, na, gr, nb, nc, dX, nd, aD, ne, aE, dY, nf, ng, nh, ni, gs int32
	var nj, gt, ck, nk, gu, gv, gw, gx, nl, nm, nn, no, np, nq, cl, nr int32
	var ns, nt, dZ, nu, d0, nv, cm, cn, B, d, O, D, E, P, nw, d1 int32
	var co, nx, gy, ny, gz, nz, d2, Z, nA, aF, gA, nB, gB, gC, gD, nC int32
	var nD, gE, gF, gG, a5, a6, d3, cp, nE, nF, nG, d4, nH, cq, a7, nI int32
	var cr, nJ, gH, nK, nL, gI, z, af, nM, cs, nN, gJ, d5, nO, nP, gK int32
	var gL, gM, ct, nQ, d6, nR, nS, nT, nU, nV, cu, nW, nX, nY, nZ, aG int32
	var am, gN, gO, n0, n1, n2, n3, n4, n5, n6, a8, n7, n8, gP, Q, cv int32
	var n9, gQ, oa, gR, ob, oc, d7, od, V, oe, a9, of, og, oh, oi, gS int32
	var oj, d8, ok, ba, ol, cw, cx, om, gT, on, oo, op, oq, cy, or, gU int32
	var os, ot, gV, d9, ou, cz, cA, cB, cC, ov, ow, ox, oy, oz, oA, cD int32
	var oB, oC, oD, gW, oE, ea, oF, aH, cE, oG, cF, oH, gX, oI, oJ, gY int32
	var bb, cG, oK, eb, cH, oL, gZ, oM, g0, oN, ec, aa, oO, aI, g1, oP int32
	var g2, g3, g4, oQ, oR, g5, g6, g7, bc, bd, ed, cI, oS, oT, oU, ee int32
	var oV, cJ, be, oW, cK, oX, g8, oY, oZ, g9, A, ag, o0, ef, o1, eg int32
	var o2, o3, ha, hb, hc, eh, o4, ei, o5, o6, o7, o8, o9, cL, pa, pb int32
	var pc, pd, aJ, an, hd, he, pe, pf, pg, ph, pi, pj, pk, bf, pl, pm int32
	var hf, R, cM, pn, hg, po, hh, pp, pq, ej, pr, W, ps, bg, pt, pu int32
	var pv, pw, hi, px, ek, py, bh, pz, cN, cO, pA, hj, pB, pC, pD, pE int32
	var cP, pF, hk, pG, pH, hl, el, pI, cQ, cR, cS, cT, pJ, pK, pL, pM int32
	var pN, pO, cU, pP, pQ, pR, hm, pS, em, pT, aK, cV, pU, en, pV, hn int32
	var pW, pX, ho, cW, pY, h, i, j, k, l, n, o, p, q, pZ, p0 int32
	var p1, p2, p3, p4, H, p5, p6, p7 int32
	S = 0
	hp = m.G1
	if hp == 2 {
		goto af
	}
	eo = l0
	ep = l1
	cX = l2
	cY = l3
	eq = S
	er = S
	es = S
	et = S
	eu = S
	ev = S
	ew = S
	ex = S
	ey = S
ag:
	hH = m.G1
	if hH == 2 {
		goto ah
	}
	g = S
ai:
	hO = m.G1
	if hO == 0 {
		goto aj
	}
	eC = et
	r = eu
	eD = ev
	eE = ew
	eF = ex
ak:
	cZ = eo
	c0 = ep
	c1 = eq
	c2 = er
	c3 = es
	c4 = eC
	c5 = eD
	c6 = eE
	c7 = eF
	c8 = ey
	f = cZ
	e = c0
	eG = c1
	eH = c2
	aL = c3
	w = c4
	t = c5
	u = c6
	s = c7
	I = c8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = m.G1
	if hQ == 0 {
		goto am
	}
	bi = eG
	J = eH
an:
	hR = m.G1
	if hR == 0 {
		goto ao
	}
	bj = bi
ap:
	hS = m.G1
	if hS == 0 {
		goto aq
	}
	bl = bj
ar:
	hU = m.G1
	eJ = 0
	if base.B2i32(hU == eJ)|base.B2i32(g == eJ) != 0 {
		goto as
	}
	c9 = J
at:
	hX = m.G1
	if hX == 0 {
		bo = bl
		v = c9
		goto o
	}
	ao = bl
	bm = c9
p:
	hY = m.G1
	if hY == 0 {
		goto au
	}
	aM = bm
av:
	h0 = m.G1
	if aM != 0 {
		goto aw
	}
	eL = 1
ax:
	if eL != 0 {
		goto ay
	}
	bn = aM
az:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	eO = bn
aB:
	bo = ao
	v = eO
o:
	h8 = m.G1
	if h8 == 0 {
		goto aC
	}
	ab = bo
	db = aL
aD:
	h9 = m.G1
	if h9 == 0 {
		goto aE
	}
	dd = db
aF:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 3) != 0 {
		goto aG
	}
	ah = dd
aH:
	ig = m.G1
	if ig == 0 {
		goto aI
	}
	aN = I
aJ:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(g == 4) != 0 {
		goto aK
	}
	bp = ah
aL:
	iM = m.G1
	if iM == 0 {
		goto aM
	}
	aO = bp
	aj = aN
f:
	iN = m.G1
	if iN == 0 {
		goto aN
	}
	bq = aO
aO:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(g == 5) != 0 {
		goto aP
	}
	dg = bq
aQ:
	iR = m.G1
	if iR == 0 {
		goto aR
	}
	e2 = dg
aS:
	di = ab
	br = e2
	F = aj
T:
	iS = m.G1
	if iS == 0 {
		goto aT
	}
	bs = di
aU:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(g == 6) != 0 {
		goto aV
	}
	c = v
aW:
	iW = m.G1
	if iW == 0 {
		goto aX
	}
	bt = bs
	dj = br
aY:
	iX = m.G1
	if iX == 0 {
		goto aZ
	}
	bu = bt
	ac = dj
a0:
	iZ = m.G1
	if iZ == 0 {
		goto a1
	}
	bv = bu
	dl = ac
a2:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(g == 7) != 0 {
		goto a3
	}
	dm = dl
a4:
	i5 = m.G1
	if i5 == 0 {
		ad = bv
		x = dm
		goto b
	}
	bw = bv
	aR = dm
q:
	i6 = m.G1
	if i6 == 0 {
		goto a5
	}
	bx = bw
a6:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(g == 8) != 0 {
		goto a7
	}
	ff = aR
a8:
	ad = bx
	x = ff
b:
	ja = m.G1
	if ja != 0 {
		goto a9
	}
	by = base.B2i32(w == 1)
ba:
	jb = m.G1
	if jb == 0 {
		goto bb
	}
	dn = by
bc:
	jc = m.G1
	if jc|dn == 0 {
		goto bd
	}
	bz = dn
be:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(g == 9) != 0 {
		goto bf
	}
	ds = x
bg:
	j3 = m.G1
	if j3 == 0 {
		bM = bz
		C = ds
		goto r
	}
	bK = bz
	ar = ds
s:
	j4 = m.G1
	if j4 == 0 {
		goto bh
	}
	bL = bK
bi:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(g == 10) != 0 {
		goto bj
	}
	fv = ar
bk:
	bM = bL
	C = fv
r:
	j8 = m.G1
	if j8 == 0 {
		goto bl
	}
	dt = bM
	bN = w
bm:
	j9 = m.G1
	if j9 == 0 {
		goto bn
	}
	dv = dt
	X = bN
bo:
	kb = m.G1
	if kb == 0 {
		goto bp
	}
	dw = dv
	bO = X
bq:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(g == 11) != 0 {
		goto br
	}
	dx = dw
bs:
	kh = m.G1
	if kh == 0 {
		y = dx
		ae = bO
		goto c
	}
	bP = dx
	aX = bO
t:
	ki = m.G1
	if ki == 0 {
		goto bt
	}
	bQ = bP
bu:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(g == 12) != 0 {
		goto bv
	}
	fH = bQ
bw:
	y = fH
	ae = aX
c:
	km = m.G1
	if km != 0 {
		goto bx
	}
	bR = base.B2i32(s == 1)
by:
	kn = m.G1
	if kn == 0 {
		goto bz
	}
	dy = bR
bA:
	ko = m.G1
	if ko|dy == 0 {
		goto bB
	}
	bS = dy
bC:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(g == 13) != 0 {
		goto bD
	}
	dD = y
bE:
	lf = m.G1
	if lf == 0 {
		N = dD
		Y = bS
		b4 = s
		goto u
	}
	au = dD
	a1 = bS
v:
	lg = m.G1
	if lg == 0 {
		goto bF
	}
	b3 = s
bG:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(g == 14) != 0 {
		goto bH
	}
	fX = au
bI:
	N = fX
	Y = a1
	b4 = b3
u:
	lk = m.G1
	fY = 1
	ll = m.G1
	if ll != 0 {
		goto bJ
	}
	a2 = base.B2i32(c != fY)
bK:
	if a2 != 0 {
		goto bL
	}
	fZ = fY
bM:
	if fZ != 0 {
		goto bN
	}
	ca = F
bO:
	l5 = m.G1
	if l5 == 0 {
		goto bP
	}
	ay = a2
bQ:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(g == 16) != 0 {
		goto bR
	}
	a3 = e
bS:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(g == 17) != 0 {
		goto bT
	}
	dR = ca
bU:
	mN = m.G1
	if mN == 0 {
		goto bV
	}
bW:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(g == 18) != 0 {
		goto bX
	}
	gm = f
bY:
	cg = gm
	dS = a3
	dT = ay
	a4 = dR
bZ:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(g == 19) != 0 {
		goto b0
	}
	d0 = dS
b1:
	nv = m.G1
	if nv == 0 {
		goto b2
	}
	cm = cg
	cn = d0
	B = N
	d = c
	O = C
	D = Y
	E = dT
	P = a4
w:
	nw = m.G1
	if nw == 0 {
		goto b3
	}
	d1 = cm
	co = cn
b4:
	nx = m.G1
	if nx == 0 {
		goto b5
	}
	d2 = d1
	Z = co
b6:
	nA = m.G1
	if nA == 0 {
		goto b7
	}
	d3 = d2
	cp = Z
b8:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(g == 20) != 0 {
		goto b9
	}
	d4 = d3
ca:
	nH = m.G1
	if nH == 0 {
		z = d4
		af = cp
		goto d
	}
	cq = d4
	a7 = cp
x:
	nI = m.G1
	if nI == 0 {
		goto cb
	}
	cr = cq
cc:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(g == 21) != 0 {
		goto cd
	}
	gI = cr
ce:
	z = gI
	af = a7
d:
	nM = m.G1
	if nM != 0 {
		goto cf
	}
	cs = base.B2i32(D == 1)
cg:
	nN = m.G1
	if nN == 0 {
		goto ch
	}
	d5 = cs
ci:
	nO = m.G1
	if nO|d5 == 0 {
		goto cj
	}
	ct = d5
ck:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(g == 22) != 0 {
		goto cl
	}
	ea = z
cm:
	oF = m.G1
	if oF == 0 {
		bb = ea
		cG = ct
		goto y
	}
	aH = ea
	cE = ct
z:
	oG = m.G1
	if oG == 0 {
		goto cn
	}
	cF = cE
co:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(g == 23) != 0 {
		goto cp
	}
	gY = aH
cq:
	bb = gY
	cG = cF
y:
	oK = m.G1
	if oK == 0 {
		goto cr
	}
	eb = bb
	cH = cG
cs:
	oL = m.G1
	if oL == 0 {
		goto ct
	}
	ec = eb
	aa = cH
cu:
	oO = m.G1
	if oO == 0 {
		goto cv
	}
	ed = ec
	cI = aa
cw:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(g == 24) != 0 {
		goto cx
	}
	ee = ed
cy:
	oV = m.G1
	if oV == 0 {
		A = ee
		ag = cI
		goto e
	}
	cJ = ee
	be = cI
A:
	oW = m.G1
	if oW == 0 {
		goto cz
	}
	cK = cJ
cA:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(g == 25) != 0 {
		goto cB
	}
	g9 = cK
cC:
	A = g9
	ag = be
e:
	o0 = m.G1
	if o0 != 0 {
		goto cD
	}
	ef = base.B2i32(E == 1)
cE:
	o1 = m.G1
	if o1 == 0 {
		goto cF
	}
	eg = ef
cG:
	o2 = m.G1
	if o2|eg == 0 {
		goto cH
	}
	eh = eg
cI:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(g == 26) != 0 {
		goto cJ
	}
	em = A
cK:
	pT = m.G1
	if pT == 0 {
		cW = em
		goto B
	}
	aK = em
	cV = eh
C:
	pU = m.G1
	if pU == 0 {
		goto cL
	}
	en = cV
cM:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(g == 27) != 0 {
		goto cN
	}
	ho = aK
cO:
	cW = ho
B:
	pY = m.G1
	if pY == 0 {
		goto cP
	}
cQ:
	m.StepsLeft = b
	return
af:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 52
	ht = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(G)))
	hv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(G)+28))
	hB = *(*int32)(unsafe.Add(a, uint32(G)+32))
	hC = *(*int32)(unsafe.Add(a, uint32(G)+36))
	hD = *(*int32)(unsafe.Add(a, uint32(G)+40))
	hE = *(*int32)(unsafe.Add(a, uint32(G)+44))
	hF = *(*int32)(unsafe.Add(a, uint32(G)+48))
	hG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eo = hu
	ep = hG
	cX = hv
	cY = hw
	eq = hx
	er = hy
	es = hz
	et = hA
	eu = hB
	ev = hC
	ew = hD
	ex = hE
	ey = hF
	goto ag
a:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = q
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = p
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 52
	m.StepsLeft = b
	return
ah:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	g = hN
	goto ai
aj:
	hP = m.G0
	ez = hP - 192
	m.G0 = ez
	eA = 3
	eB = 1
	eC = eB
	r = ez
	eD = eA
	eE = eB
	eF = eA
	goto ak
am:
	bi = f & 1
	J = f
	goto an
ao:
	if bi != 0 {
		bo = bi
		v = J
		goto o
	}
	bj = base.B2i32(J == 0)
	goto ap
aq:
	if bj != 0 {
		ao = bj
		bm = J
		goto p
	}
	eI = J & 2
	if eI != 0 {
		ao = eI
		bm = J
		goto p
	}
	hT = *(*int32)(unsafe.Add(a, uint32(J)))
	bk = hT&31 - 4
	switch bk {
	case 0:
	default:
		ao = bk
		bm = J
		goto p
	case 6:
		bo = bk
		v = J
		goto o
	}
	bl = bk
	goto ar
as:
	eK = 0
	m.StepsLeft = b - 1
	hV = Fn7497(m, f, eK)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		h = f
		i = e
		j = bl
		k = J
		l = aL
		n = w
		o = s
		p = I
		q = eK
		goto a
	}
	c9 = hV
	goto at
au:
	hZ = *(*int32)(unsafe.Add(a, _consts[76]))
	aM = hZ
	goto av
aw:
	eL = h0
	goto ax
ay:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 1) != 0 {
		goto cR
	}
	da = aM
cS:
	h4 = m.G1
	if h4 == 0 {
		goto cT
	}
cU:
	bn = da
	goto az
cR:
	m.StepsLeft = b - 1
	h2 = Fn10027(m, 25240496, 4)
	a = m.M
	b = m.StepsLeft
	eM = 1
	h3 = m.G1
	if h3 == eM {
		h = f
		i = e
		j = ao
		k = aM
		l = aL
		n = w
		o = s
		p = I
		q = eM
		goto a
	}
	da = h2
	goto cS
cT:
	*(*int32)(unsafe.Add(a, _consts[76])) = da
	goto cU
aA:
	eN = 0
	m.StepsLeft = b - 1
	h6 = Fn10915(m, f, bn, eN, eN)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		h = f
		i = e
		j = ao
		k = bn
		l = aL
		n = w
		o = s
		p = I
		q = 2
		goto a
	}
	eO = h6
	goto aB
aC:
	eP = base.B2i32(v&1 == 0)
	ab = eP
	db = eP
	goto aD
aE:
	if db == 0 {
		goto cV
	}
	ib = base.B2i32(v == 0)
	if v == 0 {
		aO = ib
		aj = I
		goto f
	}
	eQ = v & 2
	if eQ != 0 {
		aO = eQ
		aj = I
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	eS = base.B2i32(eR&31 != 10)
	if eR&31 != 10 {
		aO = eS
		aj = I
		goto f
	}
	eT = eS
cW:
	dd = eT
	goto aF
cV:
	dc = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		eT = dc
		goto cW
	}
	ia = base.B2i32(e <= v)
	if e <= v {
		di = ia
		br = dc
		F = I
		goto T
	}
	cm = f
	cn = e
	B = 0
	d = v
	O = dc
	D = w
	E = s
	P = I
	goto w
aG:
	m.StepsLeft = b - 1
	id = Fn7539(m, v, e)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = dd
		n = w
		o = s
		p = I
		q = 3
		goto a
	}
	ah = id
	goto aH
aI:
	eU = base.B2i32(ah == 2)
	if ah == 2 {
		aO = ah
		aj = eU
		goto f
	}
	aN = eU
	goto aJ
aK:
	ii = m.G1
	if ii == 2 {
		goto cX
	}
	ai = ah
cY:
	ip = m.G1
	if ip == 2 {
		goto cZ
	}
	eV = 0
c0:
	iw = m.G1
	if iw == 0 {
		goto c1
	}
	de = ai
c2:
	iy = m.G1
	eX = 0
	if base.B2i32(iy == eX)|base.B2i32(eV == eX) != 0 {
		goto c3
	}
c4:
	iA = m.G1
	if iA == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iL = m.G1
	if iL == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = ah
		n = w
		o = s
		p = aN
		q = 4
		goto a
	}
	bp = df
	goto aL
cX:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ai = io
	goto cY
c6:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = eY
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	eZ = 4
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + eZ
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = de
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + eZ
	df = 0
	goto D
cZ:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	eV = iv
	goto c0
c1:
	if ai&1 != 0 {
		goto c7
	}
	if ai == 0 {
		goto E
	}
	if ai&2 != 0 {
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eW&31 != 10 {
		goto E
	}
	df = base.B2i32(eW&8192 == 0)
	goto D
c7:
	df = int32(uint32(ai) >> 31)
	goto D
E:
	ix = *(*int32)(unsafe.Add(a, _consts[77]))
	de = ix
	goto c2
c3:
	eY = 0
	m.StepsLeft = b - 1
	Fn5099(m, de, 25219037, eY)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		goto c6
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	e0 = base.B2i32(bp == 0)
	if bp == 0 {
		di = ab
		br = e0
		F = aN
		goto T
	}
	cm = f
	cn = e
	B = ab
	d = v
	O = e0
	D = w
	E = s
	P = aN
	goto w
aN:
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = e
	bq = r + 176
	goto aO
aP:
	e1 = 1
	m.StepsLeft = b - 1
	iP = Fn10915(m, v, 60, e1, bq)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == e1 {
		h = f
		i = e
		j = ab
		k = v
		l = bq
		n = w
		o = s
		p = aj
		q = 5
		goto a
	}
	dg = iP
	goto aQ
aR:
	dh = dg & -3
	if dh != 0 {
		cm = f
		cn = e
		B = ab
		d = v
		O = dh
		D = w
		E = s
		P = aj
		goto w
	}
	e2 = dh
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = 3
	bs = r + 96
	goto aU
aV:
	e3 = 1
	m.StepsLeft = b - 1
	iU = Fn10915(m, v, 45, e3, bs)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == e3 {
		h = f
		i = e
		j = bs
		k = v
		l = br
		n = w
		o = s
		p = F
		q = 6
		goto a
	}
	c = iU
	goto aW
aX:
	bt = t - 1
	dj = c
	goto aY
aZ:
	switch bt {
	case 0:
		goto c8
	default:
	case 2:
		ad = bt
		x = dj
		goto b
	}
F:
	bu = c - 1
	ac = t
	goto a0
c8:
	dk = 1
	e4 = c & dk
	if e4 != 0 {
		ad = e4
		x = dk
		goto b
	}
	if c == 0 {
		goto F
	}
	if c&2 != 0 {
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	iY = base.B2i32(e5&31 == 10)
	if e5&31 == 10 {
		ad = iY
		x = dk
		goto b
	}
	goto F
a1:
	switch bu {
	case 0:
		goto c9
	default:
	case 2:
		ad = bu
		x = ac
		goto b
	}
	fa = c & 1
	if fa != 0 {
		aP = fa
		aQ = ac
		goto g
	}
	i1 = base.B2i32(c == 0)
	if c == 0 {
		bw = i1
		aR = ac
		goto q
	}
	fb = c & 2
	if fb != 0 {
		bw = fb
		aR = ac
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	fd = base.B2i32(fc&31 != 10)
	if fc&31 != 10 {
		bw = fd
		aR = ac
		goto q
	}
	aP = fd
	aQ = ac
g:
	bv = aP
	dl = aQ
	goto a2
c9:
	ap = 1
	e6 = t & ap
	if e6 != 0 {
		ad = e6
		x = ap
		goto b
	}
	i0 = base.B2i32(t == 0)
	if t == 0 {
		aP = i0
		aQ = ap
		goto g
	}
	e7 = t & 2
	if e7 != 0 {
		aP = e7
		aQ = ap
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	e9 = base.B2i32(e8&31 != 10)
	if e8&31 != 10 {
		aP = e9
		aQ = ap
		goto g
	}
	ad = e9
	x = ap
	goto b
a3:
	m.StepsLeft = b - 1
	i3 = Fn7496(m, c, t)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		h = f
		i = e
		j = bv
		k = c
		l = dl
		n = w
		o = s
		p = F
		q = 7
		goto a
	}
	dm = i3
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = t
	bx = r + 80
	goto a6
a7:
	fe = 1
	m.StepsLeft = b - 1
	i8 = Fn10915(m, c, 42, fe, bx)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == fe {
		h = f
		i = e
		j = bx
		k = c
		l = aR
		n = w
		o = s
		p = F
		q = 8
		goto a
	}
	ff = i8
	goto a8
a9:
	by = ad
	goto ba
bb:
	if by != 0 {
		bM = by
		C = x
		goto r
	}
	fg = base.B2i32(x != 1)
	if fg != 0 {
		dn = x & 1
		goto bc
	}
	bM = fg
	C = w
	goto r
bd:
	jd = base.B2i32(x == 0)
	if x == 0 {
		bK = jd
		ar = x
		goto s
	}
	fh = x & 2
	if fh != 0 {
		bK = fh
		ar = x
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)))
	fj = base.B2i32(fi&31 != 10)
	if fi&31 != 10 {
		bK = fj
		ar = x
		goto s
	}
	bz = fj
	goto be
bf:
	do = 0
	jf = m.G1
	if jf == 2 {
		goto da
	}
	aq = x
	ak = w
	fk = do
	fl = do
db:
	jo = m.G1
	if jo == 2 {
		goto dc
	}
	aS = do
dd:
	jv = m.G1
	if jv == 0 {
		goto de
	}
	K = fk
	bB = fl
df:
	jx = m.G1
	if bB != 0 {
		goto dg
	}
	fn = 1
dh:
	if fn != 0 {
		goto di
	}
	T = aq
dj:
	jC = m.G1
	if jC != 0 {
		goto dk
	}
	aT = base.B2i32(T == 0)
dl:
	jD = m.G1
	if jD == 0 {
		goto dm
	}
dn:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(aS == 1) != 0 {
		goto do
	}
	dq = T
dp:
	jI = m.G1
	if jI == 0 {
		dr = dq
		goto U
	}
	aU = dq
G:
	jJ = m.G1
	if jJ == 0 {
		goto dq
	}
	bC = aU
	bD = ak
dr:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(aS == 2) != 0 {
		goto ds
	}
dt:
	jM = m.G1
	if jM == 0 {
		goto du
	}
	bE = bC
dv:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(aS == 3) != 0 {
		goto dw
	}
	fs = bE
dx:
	dr = fs
U:
	jS = m.G1
	if jS == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	j2 = m.G1
	if j2 == 1 {
		h = f
		i = e
		j = bz
		k = c
		l = x
		n = w
		o = s
		p = F
		q = 9
		goto a
	}
	ds = ft
	goto bg
da:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 16
	jj = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(bA)))
	jl = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aq = jk
	ak = jn
	fk = jl
	fl = jm
	goto db
h:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = bI
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bH
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 16
	ft = 0
	goto V
dc:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	aS = ju
	goto dd
de:
	jw = m.G0
	fm = jw - 16
	m.G0 = fm
	K = fm
	bB = base.B2i32(aq&1 == 0)
	goto df
dg:
	fn = jx
	goto dh
di:
	jy = m.G1
	fo = 0
	if base.B2i32(jy == fo)|base.B2i32(aS == fo) != 0 {
		goto dz
	}
	dp = aq
dA:
	jB = m.G1
	if jB == 0 {
		dr = dp
		goto U
	}
	T = dp
	goto dj
dz:
	m.StepsLeft = b - 1
	jz = Fn7502(m, aq, ak)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		bF = aq
		bG = ak
		bH = bB
		bI = 0
		goto h
	}
	dp = jz
	goto dA
dk:
	aT = bB
	goto dl
dm:
	if aT != 0 {
		aU = T
		goto G
	}
	if T&2 != 0 {
		aU = T
		goto G
	}
	jE = *(*int32)(unsafe.Add(a, uint32(T)))
	if jE&31 != 10 {
		aU = T
		goto G
	}
	goto dn
do:
	m.StepsLeft = b - 1
	jG = Fn4310(m, T, ak)
	a = m.M
	b = m.StepsLeft
	fp = 1
	jH = m.G1
	if jH == fp {
		bF = T
		bG = ak
		bH = aT
		bI = fp
		goto h
	}
	dq = jG
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ak
	bC = K + 12
	bD = K + 8
	goto dr
ds:
	fq = 1
	m.StepsLeft = b - 1
	Fn7463(m, bC, bD, fq)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == fq {
		bF = bC
		bG = bD
		bH = aT
		bI = 2
		goto h
	}
	goto dt
du:
	jN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bE = jO
	goto dv
dw:
	fr = 1
	m.StepsLeft = b - 1
	jQ = Fn10915(m, bE, 43, fr, K)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == fr {
		bF = bE
		bG = bD
		bH = aT
		bI = 3
		goto h
	}
	fs = jQ
	goto dx
dy:
	m.G0 = K + 16
	ft = dr
	goto V
bh:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = w
	bL = r - -64
	goto bi
bj:
	fu = 1
	m.StepsLeft = b - 1
	j6 = Fn10915(m, ar, 43, fu, bL)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == fu {
		h = f
		i = e
		j = bL
		k = c
		l = ar
		n = w
		o = s
		p = F
		q = 10
		goto a
	}
	fv = j6
	goto bk
bl:
	dt = c
	bN = u - 1
	goto bm
bn:
	switch bN {
	case 0:
		goto dB
	default:
	case 2:
		y = dt
		ae = bN
		goto c
	}
H:
	dv = u
	X = c - 1
	goto bo
dB:
	du = 1
	fw = c & du
	if fw != 0 {
		y = du
		ae = fw
		goto c
	}
	if c == 0 {
		goto H
	}
	if c&2 != 0 {
		goto H
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	ka = base.B2i32(fx&31 == 10)
	if fx&31 == 10 {
		y = du
		ae = ka
		goto c
	}
	goto H
bp:
	switch X {
	case 0:
		goto dC
	default:
	case 2:
		y = dv
		ae = X
		goto c
	}
	fC = c & 1
	if fC != 0 {
		aV = fC
		aW = X
		goto i
	}
	kd = base.B2i32(c == 0)
	if c == 0 {
		bP = kd
		aX = X
		goto t
	}
	fD = c & 2
	if fD != 0 {
		bP = fD
		aX = X
		goto t
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	fF = base.B2i32(fE&31 != 10)
	if fE&31 != 10 {
		bP = fF
		aX = X
		goto t
	}
	aV = fF
	aW = X
i:
	dw = aV
	bO = aW
	goto bq
dC:
	as = 1
	fy = u & as
	if fy != 0 {
		y = as
		ae = fy
		goto c
	}
	kc = base.B2i32(u == 0)
	if u == 0 {
		aV = as
		aW = kc
		goto i
	}
	fz = u & 2
	if fz != 0 {
		aV = as
		aW = fz
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	fB = base.B2i32(fA&31 != 10)
	if fA&31 != 10 {
		aV = as
		aW = fB
		goto i
	}
	y = as
	ae = fB
	goto c
br:
	m.StepsLeft = b - 1
	kf = Fn7496(m, c, u)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		h = f
		i = e
		j = dw
		k = c
		l = C
		n = bO
		o = s
		p = F
		q = 11
		goto a
	}
	dx = kf
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = u
	bQ = r + 48
	goto bu
bv:
	fG = 1
	m.StepsLeft = b - 1
	kk = Fn10915(m, c, 42, fG, bQ)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == fG {
		h = f
		i = e
		j = bQ
		k = c
		l = C
		n = aX
		o = s
		p = F
		q = 12
		goto a
	}
	fH = kk
	goto bw
bx:
	bR = ae
	goto by
bz:
	if bR != 0 {
		N = y
		Y = bR
		b4 = s
		goto u
	}
	fI = base.B2i32(y != 1)
	if fI != 0 {
		dy = y & 1
		goto bA
	}
	N = s
	Y = fI
	b4 = s
	goto u
bB:
	kp = base.B2i32(y == 0)
	if y == 0 {
		au = y
		a1 = kp
		goto v
	}
	fJ = y & 2
	if fJ != 0 {
		au = y
		a1 = fJ
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(y)))
	fL = base.B2i32(fK&31 != 10)
	if fK&31 != 10 {
		au = y
		a1 = fL
		goto v
	}
	bS = fL
	goto bC
bD:
	dz = 0
	kr = m.G1
	if kr == 2 {
		goto dD
	}
	at = y
	al = s
	fM = dz
	fN = dz
dE:
	kA = m.G1
	if kA == 2 {
		goto dF
	}
	aY = dz
dG:
	kH = m.G1
	if kH == 0 {
		goto dH
	}
	L = fM
	bU = fN
dI:
	kJ = m.G1
	if bU != 0 {
		goto dJ
	}
	fP = 1
dK:
	if fP != 0 {
		goto dL
	}
	U = at
dM:
	kO = m.G1
	if kO != 0 {
		goto dN
	}
	aZ = base.B2i32(U == 0)
dO:
	kP = m.G1
	if kP == 0 {
		goto dP
	}
dQ:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(aY == 1) != 0 {
		goto dR
	}
	dB = U
dS:
	kU = m.G1
	if kU == 0 {
		dC = dB
		goto W
	}
	a0 = dB
I:
	kV = m.G1
	if kV == 0 {
		goto dT
	}
	bV = a0
	bW = al
dU:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(aY == 2) != 0 {
		goto dV
	}
dW:
	kY = m.G1
	if kY == 0 {
		goto dX
	}
	bX = bV
dY:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(aY == 3) != 0 {
		goto dZ
	}
	fU = bX
d0:
	dC = fU
W:
	k4 = m.G1
	if k4 == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	le = m.G1
	if le == 1 {
		h = f
		i = e
		j = y
		k = c
		l = C
		n = bS
		o = s
		p = F
		q = 13
		goto a
	}
	dD = fV
	goto bE
dD:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 16
	kv = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bT)))
	kx = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	at = kw
	al = kz
	fM = kx
	fN = ky
	goto dE
j:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = b1
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = b0
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 16
	fV = 0
	goto X
dF:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	aY = kG
	goto dG
dH:
	kI = m.G0
	fO = kI - 16
	m.G0 = fO
	L = fO
	bU = base.B2i32(at&1 == 0)
	goto dI
dJ:
	fP = kJ
	goto dK
dL:
	kK = m.G1
	fQ = 0
	if base.B2i32(kK == fQ)|base.B2i32(aY == fQ) != 0 {
		goto d2
	}
	dA = at
d3:
	kN = m.G1
	if kN == 0 {
		dC = dA
		goto W
	}
	U = dA
	goto dM
d2:
	m.StepsLeft = b - 1
	kL = Fn7502(m, at, al)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		bY = at
		bZ = al
		b0 = bU
		b1 = 0
		goto j
	}
	dA = kL
	goto d3
dN:
	aZ = bU
	goto dO
dP:
	if aZ != 0 {
		a0 = U
		goto I
	}
	if U&2 != 0 {
		a0 = U
		goto I
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if kQ&31 != 10 {
		a0 = U
		goto I
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	kS = Fn4310(m, U, al)
	a = m.M
	b = m.StepsLeft
	fR = 1
	kT = m.G1
	if kT == fR {
		bY = U
		bZ = al
		b0 = aZ
		b1 = fR
		goto j
	}
	dB = kS
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = al
	bV = L + 12
	bW = L + 8
	goto dU
dV:
	fS = 1
	m.StepsLeft = b - 1
	Fn7463(m, bV, bW, fS)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == fS {
		bY = bV
		bZ = bW
		b0 = aZ
		b1 = 2
		goto j
	}
	goto dW
dX:
	kZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bX = k0
	goto dY
dZ:
	fT = 1
	m.StepsLeft = b - 1
	k2 = Fn10915(m, bX, 43, fT, L)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == fT {
		bY = bX
		bZ = bW
		b0 = aZ
		b1 = 3
		goto j
	}
	fU = k2
	goto d0
d1:
	m.G0 = L + 16
	fV = dC
	goto X
bF:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = s
	b3 = r + 32
	goto bG
bH:
	fW = 1
	m.StepsLeft = b - 1
	li = Fn10915(m, au, 43, fW, b3)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == fW {
		h = f
		i = e
		j = au
		k = c
		l = C
		n = a1
		o = b3
		p = F
		q = 14
		goto a
	}
	fX = li
	goto bI
bJ:
	a2 = b4
	goto bK
bL:
	fZ = lk
	goto bM
bN:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(g == 15) != 0 {
		goto d4
	}
	dK = F
d5:
	l4 = m.G1
	if l4 == 0 {
		cg = f
		dS = e
		dT = a2
		a4 = dK
		goto bZ
	}
	ca = dK
	goto bO
d4:
	dE = 0
	ln = m.G1
	if ln == 2 {
		goto d6
	}
	av = 3
	b6 = e
	f0 = dE
	dF = dE
d7:
	lw = m.G1
	if lw == 2 {
		goto d8
	}
	dG = dE
d9:
	lD = m.G1
	f1 = 1
	lE = m.G1
	if lE != 0 {
		goto ea
	}
	b7 = base.B2i32(av&f1 == 0)
eb:
	if b7 != 0 {
		goto ec
	}
	f2 = f1
ed:
	if f2 != 0 {
		goto ee
	}
	aw = av
ef:
	lJ = m.G1
	if lJ == 0 {
		goto eg
	}
	ax = b7
	dI = dF
eh:
	lK = m.G1
	if lK == 0 {
		goto ei
	}
ej:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(dG == 1) != 0 {
		goto ek
	}
	f5 = ax
el:
	b8 = f5
J:
	lP = m.G1
	if lP == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lZ = m.G1
	if lZ == 1 {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = a2
		p = F
		q = 15
		goto a
	}
	dK = dJ
	goto d5
d6:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 16
	lr = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(b5)))
	lt = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	av = ls
	b6 = lv
	f0 = lt
	dF = lu
	goto d7
Y:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = f9
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = f6
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = f7
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = f8
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 16
	dJ = 0
	goto K
d8:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	dG = lC
	goto d9
ea:
	b7 = f0
	goto eb
ec:
	f2 = lD
	goto ed
ee:
	lF = m.G1
	f3 = 0
	if base.B2i32(lF == f3)|base.B2i32(dG == f3) != 0 {
		goto en
	}
	dH = av
eo:
	lI = m.G1
	if lI == 0 {
		goto ep
	}
	aw = dH
	goto ef
en:
	m.StepsLeft = b - 1
	lG = Fn7495(m, av, b6, 47)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		f6 = av
		f7 = b7
		f8 = dF
		f9 = 0
		goto Y
	}
	dH = lG
	goto eo
ep:
	dJ = dH
	goto K
eg:
	ax = 2
	dI = base.B2i32(aw == 0)
	goto eh
ei:
	if dI != 0 {
		b8 = ax
		goto J
	}
	if aw&2 != 0 {
		b8 = ax
		goto J
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if lL&31 != 10 {
		b8 = ax
		goto J
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	lN = Fn4319(m, aw, b6)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	lO = m.G1
	if lO == f4 {
		f6 = aw
		f7 = ax
		f8 = dI
		f9 = f4
		goto Y
	}
	f5 = lN
	goto el
em:
	dJ = b8
	goto K
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	ay = r + 16
	goto bQ
bR:
	ga = 1
	m.StepsLeft = b - 1
	l7 = Fn10915(m, e, 45, ga, ay)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == ga {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = ca
		q = 16
		goto a
	}
	a3 = l7
	goto bS
bT:
	dL = 0
	ma = m.G1
	if ma == 2 {
		goto eq
	}
	az = 3
	cc = a3
	gb = dL
	dM = dL
er:
	mj = m.G1
	if mj == 2 {
		goto es
	}
	dN = dL
et:
	mq = m.G1
	gc = 1
	mr = m.G1
	if mr != 0 {
		goto eu
	}
	cd = base.B2i32(az&gc == 0)
ev:
	if cd != 0 {
		goto ew
	}
	gd = gc
ex:
	if gd != 0 {
		goto ey
	}
	aA = az
ez:
	mw = m.G1
	if mw == 0 {
		goto eA
	}
	aB = cd
	dP = dM
eB:
	mx = m.G1
	if mx == 0 {
		goto eC
	}
eD:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(dN == 1) != 0 {
		goto eE
	}
	gg = aB
eF:
	ce = gg
L:
	mC = m.G1
	if mC == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	mM = m.G1
	if mM == 1 {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = ca
		q = 17
		goto a
	}
	dR = dQ
	goto bU
eq:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 16
	me = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(cb)))
	mg = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	az = mf
	cc = mi
	gb = mg
	dM = mh
	goto er
Z:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = gk
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = gh
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = gj
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 16
	dQ = 0
	goto M
es:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 4
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	dN = mp
	goto et
eu:
	cd = gb
	goto ev
ew:
	gd = mq
	goto ex
ey:
	ms = m.G1
	ge = 0
	if base.B2i32(ms == ge)|base.B2i32(dN == ge) != 0 {
		goto eH
	}
	dO = az
eI:
	mv = m.G1
	if mv == 0 {
		goto eJ
	}
	aA = dO
	goto ez
eH:
	m.StepsLeft = b - 1
	mt = Fn7495(m, az, cc, 47)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		gh = az
		gi = cd
		gj = dM
		gk = 0
		goto Z
	}
	dO = mt
	goto eI
eJ:
	dQ = dO
	goto M
eA:
	aB = 2
	dP = base.B2i32(aA == 0)
	goto eB
eC:
	if dP != 0 {
		ce = aB
		goto L
	}
	if aA&2 != 0 {
		ce = aB
		goto L
	}
	my = *(*int32)(unsafe.Add(a, uint32(aA)))
	if my&31 != 10 {
		ce = aB
		goto L
	}
	goto eD
eE:
	m.StepsLeft = b - 1
	mA = Fn4319(m, aA, cc)
	a = m.M
	b = m.StepsLeft
	gf = 1
	mB = m.G1
	if mB == gf {
		gh = aA
		gi = aB
		gj = dP
		gk = gf
		goto Z
	}
	gg = mA
	goto eF
eG:
	dQ = ce
	goto M
bV:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto bW
bX:
	gl = 1
	m.StepsLeft = b - 1
	mP = Fn10915(m, f, 45, gl, r)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == gl {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = dR
		q = 18
		goto a
	}
	gm = mP
	goto bY
b0:
	dU = 0
	mS = m.G1
	if mS == 2 {
		goto eK
	}
	aC = 3
	ci = cg
	gn = dU
	dV = dU
eL:
	m1 = m.G1
	if m1 == 2 {
		goto eM
	}
	dW = dU
eN:
	m8 = m.G1
	gp = 1
	m9 = m.G1
	if m9 != 0 {
		goto eO
	}
	cj = base.B2i32(aC&gp == 0)
eP:
	if cj != 0 {
		goto eQ
	}
	gq = gp
eR:
	if gq != 0 {
		goto eS
	}
	aD = aC
eT:
	ne = m.G1
	if ne == 0 {
		goto eU
	}
	aE = cj
	dY = dV
eV:
	nf = m.G1
	if nf == 0 {
		goto eW
	}
eX:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(dW == 1) != 0 {
		goto eY
	}
	gt = aE
eZ:
	ck = gt
N:
	nk = m.G1
	if nk == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nu = m.G1
	if nu == 1 {
		h = cg
		i = dS
		j = N
		k = c
		l = C
		n = Y
		o = dT
		p = a4
		q = 19
		goto a
	}
	d0 = dZ
	goto b1
eK:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 16
	mW = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(ch)))
	mY = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aC = mX
	ci = m0
	gn = mY
	dV = mZ
	goto eL
aa:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = gx
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = gu
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = gw
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 16
	dZ = 0
	goto O
eM:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	dW = m7
	goto eN
eO:
	cj = gn
	goto eP
eQ:
	gq = m8
	goto eR
eS:
	na = m.G1
	gr = 0
	if base.B2i32(na == gr)|base.B2i32(dW == gr) != 0 {
		goto e1
	}
	dX = aC
e2:
	nd = m.G1
	if nd == 0 {
		goto e3
	}
	aD = dX
	goto eT
e1:
	m.StepsLeft = b - 1
	nb = Fn7495(m, aC, ci, 47)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		gu = aC
		gv = cj
		gw = dV
		gx = 0
		goto aa
	}
	dX = nb
	goto e2
e3:
	dZ = dX
	goto O
eU:
	aE = 2
	dY = base.B2i32(aD == 0)
	goto eV
eW:
	if dY != 0 {
		ck = aE
		goto N
	}
	if aD&2 != 0 {
		ck = aE
		goto N
	}
	ng = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ng&31 != 10 {
		ck = aE
		goto N
	}
	goto eX
eY:
	m.StepsLeft = b - 1
	ni = Fn4319(m, aD, ci)
	a = m.M
	b = m.StepsLeft
	gs = 1
	nj = m.G1
	if nj == gs {
		gu = aD
		gv = aE
		gw = dY
		gx = gs
		goto aa
	}
	gt = ni
	goto eZ
e0:
	dZ = ck
	goto O
b2:
	cZ = a4
	c0 = d0
	c1 = N
	c2 = c
	c3 = C
	c4 = t
	c5 = C
	c6 = N
	c7 = u
	c8 = a4
	f = cZ
	e = c0
	eG = c1
	eH = c2
	aL = c3
	w = c4
	t = c5
	u = c6
	s = c7
	I = c8
	goto al
b3:
	d1 = d
	co = t - 1
	goto b4
b5:
	switch co {
	case 0:
		goto e4
	default:
	case 2:
		z = d1
		af = co
		goto d
	}
P:
	d2 = t
	Z = d - 1
	goto b6
e4:
	gy = 1
	ny = base.B2i32(B == 0)
	if B == 0 {
		z = gy
		af = ny
		goto d
	}
	if d == 0 {
		goto P
	}
	if d&2 != 0 {
		goto P
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)))
	nz = base.B2i32(gz&31 == 10)
	if gz&31 == 10 {
		z = gy
		af = nz
		goto d
	}
	goto P
b7:
	switch Z {
	case 0:
		goto e5
	default:
	case 2:
		z = d2
		af = Z
		goto d
	}
	nC = base.B2i32(B == 0)
	if B == 0 {
		a5 = nC
		a6 = Z
		goto k
	}
	nD = base.B2i32(d == 0)
	if d == 0 {
		cq = nD
		a7 = Z
		goto x
	}
	gE = d & 2
	if gE != 0 {
		cq = gE
		a7 = Z
		goto x
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	gG = base.B2i32(gF&31 != 10)
	if gF&31 != 10 {
		cq = gG
		a7 = Z
		goto x
	}
	a5 = gG
	a6 = Z
k:
	d3 = a5
	cp = a6
	goto b8
e5:
	aF = 1
	gA = t & aF
	if gA != 0 {
		z = aF
		af = gA
		goto d
	}
	nB = base.B2i32(t == 0)
	if t == 0 {
		a5 = aF
		a6 = nB
		goto k
	}
	gB = t & 2
	if gB != 0 {
		a5 = aF
		a6 = gB
		goto k
	}
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	gD = base.B2i32(gC&31 != 10)
	if gC&31 != 10 {
		a5 = aF
		a6 = gD
		goto k
	}
	z = aF
	af = gD
	goto d
b9:
	m.StepsLeft = b - 1
	nF = Fn7496(m, d, t)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		h = d3
		i = cp
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 20
		goto a
	}
	d4 = nF
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = t
	cr = r + 160
	goto cc
cd:
	gH = 1
	m.StepsLeft = b - 1
	nK = Fn10915(m, d, 42, gH, cr)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == gH {
		h = cr
		i = a7
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 21
		goto a
	}
	gI = nK
	goto ce
cf:
	cs = af
	goto cg
ch:
	if cs != 0 {
		bb = z
		cG = cs
		goto y
	}
	gJ = base.B2i32(z != 1)
	if gJ != 0 {
		d5 = z & 1
		goto ci
	}
	bb = D
	cG = gJ
	goto y
cj:
	nP = base.B2i32(z == 0)
	if z == 0 {
		aH = z
		cE = nP
		goto z
	}
	gK = z & 2
	if gK != 0 {
		aH = z
		cE = gK
		goto z
	}
	gL = *(*int32)(unsafe.Add(a, uint32(z)))
	gM = base.B2i32(gL&31 != 10)
	if gL&31 != 10 {
		aH = z
		cE = gM
		goto z
	}
	ct = gM
	goto ck
cl:
	d6 = 0
	nR = m.G1
	if nR == 2 {
		goto e6
	}
	aG = z
	am = D
	gN = d6
	gO = d6
e7:
	n0 = m.G1
	if n0 == 2 {
		goto e8
	}
	a8 = d6
e9:
	n7 = m.G1
	if n7 == 0 {
		goto fa
	}
	Q = gN
	cv = gO
fb:
	n9 = m.G1
	if cv != 0 {
		goto fc
	}
	gQ = 1
fd:
	if gQ != 0 {
		goto fe
	}
	V = aG
ff:
	oe = m.G1
	if oe != 0 {
		goto fg
	}
	a9 = base.B2i32(V == 0)
fh:
	of = m.G1
	if of == 0 {
		goto fi
	}
fj:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(a8 == 1) != 0 {
		goto fk
	}
	d8 = V
fl:
	ok = m.G1
	if ok == 0 {
		d9 = d8
		goto ab
	}
	ba = d8
Q:
	ol = m.G1
	if ol == 0 {
		goto fm
	}
	cw = ba
	cx = am
fn:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(a8 == 2) != 0 {
		goto fo
	}
fp:
	oo = m.G1
	if oo == 0 {
		goto fq
	}
	cy = cw
fr:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(a8 == 3) != 0 {
		goto fs
	}
	gV = cy
ft:
	d9 = gV
ab:
	ou = m.G1
	if ou == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	oE = m.G1
	if oE == 1 {
		h = z
		i = ct
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 22
		goto a
	}
	ea = gW
	goto cm
e6:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 16
	nV = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(cu)))
	nX = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aG = nW
	am = nZ
	gN = nX
	gO = nY
	goto e7
l:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = cC
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cz
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = cB
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 16
	gW = 0
	goto ac
e8:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 4
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	a8 = n6
	goto e9
fa:
	n8 = m.G0
	gP = n8 - 16
	m.G0 = gP
	Q = gP
	cv = base.B2i32(aG&1 == 0)
	goto fb
fc:
	gQ = n9
	goto fd
fe:
	oa = m.G1
	gR = 0
	if base.B2i32(oa == gR)|base.B2i32(a8 == gR) != 0 {
		goto fv
	}
	d7 = aG
fw:
	od = m.G1
	if od == 0 {
		d9 = d7
		goto ab
	}
	V = d7
	goto ff
fv:
	m.StepsLeft = b - 1
	ob = Fn7502(m, aG, am)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		cz = aG
		cA = am
		cB = cv
		cC = 0
		goto l
	}
	d7 = ob
	goto fw
fg:
	a9 = cv
	goto fh
fi:
	if a9 != 0 {
		ba = V
		goto Q
	}
	if V&2 != 0 {
		ba = V
		goto Q
	}
	og = *(*int32)(unsafe.Add(a, uint32(V)))
	if og&31 != 10 {
		ba = V
		goto Q
	}
	goto fj
fk:
	m.StepsLeft = b - 1
	oi = Fn4310(m, V, am)
	a = m.M
	b = m.StepsLeft
	gS = 1
	oj = m.G1
	if oj == gS {
		cz = V
		cA = am
		cB = a9
		cC = gS
		goto l
	}
	d8 = oi
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = am
	cw = Q + 12
	cx = Q + 8
	goto fn
fo:
	gT = 1
	m.StepsLeft = b - 1
	Fn7463(m, cw, cx, gT)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == gT {
		cz = cw
		cA = cx
		cB = a9
		cC = 2
		goto l
	}
	goto fp
fq:
	op = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = op
	oq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cy = oq
	goto fr
fs:
	gU = 1
	m.StepsLeft = b - 1
	os = Fn10915(m, cy, 43, gU, Q)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == gU {
		cz = cy
		cA = cx
		cB = a9
		cC = 3
		goto l
	}
	gV = os
	goto ft
fu:
	m.G0 = Q + 16
	gW = d9
	goto ac
cn:
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = D
	cF = r + 144
	goto co
cp:
	gX = 1
	m.StepsLeft = b - 1
	oI = Fn10915(m, aH, 43, gX, cF)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == gX {
		h = aH
		i = cF
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 23
		goto a
	}
	gY = oI
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(cX))) = bb
	eb = d
	cH = u - 1
	goto cs
ct:
	switch cH {
	case 0:
		goto fx
	default:
	case 2:
		A = eb
		ag = cH
		goto e
	}
R:
	ec = u
	aa = d - 1
	goto cu
fx:
	gZ = 1
	oM = base.B2i32(B == 0)
	if B == 0 {
		A = gZ
		ag = oM
		goto e
	}
	if d == 0 {
		goto R
	}
	if d&2 != 0 {
		goto R
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)))
	oN = base.B2i32(g0&31 == 10)
	if g0&31 == 10 {
		A = gZ
		ag = oN
		goto e
	}
	goto R
cv:
	switch aa {
	case 0:
		goto fy
	default:
	case 2:
		A = ec
		ag = aa
		goto e
	}
	oQ = base.B2i32(B == 0)
	if B == 0 {
		bc = oQ
		bd = aa
		goto m
	}
	oR = base.B2i32(d == 0)
	if d == 0 {
		cJ = oR
		be = aa
		goto A
	}
	g5 = d & 2
	if g5 != 0 {
		cJ = g5
		be = aa
		goto A
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	g7 = base.B2i32(g6&31 != 10)
	if g6&31 != 10 {
		cJ = g7
		be = aa
		goto A
	}
	bc = g7
	bd = aa
m:
	ed = bc
	cI = bd
	goto cw
fy:
	aI = 1
	g1 = u & aI
	if g1 != 0 {
		A = aI
		ag = g1
		goto e
	}
	oP = base.B2i32(u == 0)
	if u == 0 {
		bc = aI
		bd = oP
		goto m
	}
	g2 = u & 2
	if g2 != 0 {
		bc = aI
		bd = g2
		goto m
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(u)))
	g4 = base.B2i32(g3&31 != 10)
	if g3&31 != 10 {
		bc = aI
		bd = g4
		goto m
	}
	A = aI
	ag = g4
	goto e
cx:
	m.StepsLeft = b - 1
	oT = Fn7496(m, d, u)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		h = ed
		i = cI
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 24
		goto a
	}
	ee = oT
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = u
	cK = r + 128
	goto cA
cB:
	g8 = 1
	m.StepsLeft = b - 1
	oY = Fn10915(m, d, 42, g8, cK)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == g8 {
		h = cK
		i = be
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 25
		goto a
	}
	g9 = oY
	goto cC
cD:
	ef = ag
	goto cE
cF:
	if ef != 0 {
		cW = A
		goto B
	}
	if A != 1 {
		eg = A & 1
		goto cG
	}
	cW = E
	goto B
cH:
	o3 = base.B2i32(A == 0)
	if A == 0 {
		aK = A
		cV = o3
		goto C
	}
	ha = A & 2
	if ha != 0 {
		aK = A
		cV = ha
		goto C
	}
	hb = *(*int32)(unsafe.Add(a, uint32(A)))
	hc = base.B2i32(hb&31 != 10)
	if hb&31 != 10 {
		aK = A
		cV = hc
		goto C
	}
	eh = hc
	goto cI
cJ:
	ei = 0
	o5 = m.G1
	if o5 == 2 {
		goto fz
	}
	aJ = A
	an = E
	hd = ei
	he = ei
fA:
	pe = m.G1
	if pe == 2 {
		goto fB
	}
	bf = ei
fC:
	pl = m.G1
	if pl == 0 {
		goto fD
	}
	R = hd
	cM = he
fE:
	pn = m.G1
	if cM != 0 {
		goto fF
	}
	hg = 1
fG:
	if hg != 0 {
		goto fH
	}
	W = aJ
fI:
	ps = m.G1
	if ps != 0 {
		goto fJ
	}
	bg = base.B2i32(W == 0)
fK:
	pt = m.G1
	if pt == 0 {
		goto fL
	}
fM:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(bf == 1) != 0 {
		goto fN
	}
	ek = W
fO:
	py = m.G1
	if py == 0 {
		el = ek
		goto ad
	}
	bh = ek
S:
	pz = m.G1
	if pz == 0 {
		goto fP
	}
	cN = bh
	cO = an
fQ:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(bf == 2) != 0 {
		goto fR
	}
fS:
	pC = m.G1
	if pC == 0 {
		goto fT
	}
	cP = cN
fU:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(bf == 3) != 0 {
		goto fV
	}
	hl = cP
fW:
	el = hl
ad:
	pI = m.G1
	if pI == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	pS = m.G1
	if pS == 1 {
		h = A
		i = eh
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 26
		goto a
	}
	em = hm
	goto cK
fz:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 16
	o9 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(cL)))
	pb = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aJ = pa
	an = pd
	hd = pb
	he = pc
	goto fA
n:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = cT
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = cS
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 16
	hm = 0
	goto ae
fB:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	bf = pk
	goto fC
fD:
	pm = m.G0
	hf = pm - 16
	m.G0 = hf
	R = hf
	cM = base.B2i32(aJ&1 == 0)
	goto fE
fF:
	hg = pn
	goto fG
fH:
	po = m.G1
	hh = 0
	if base.B2i32(po == hh)|base.B2i32(bf == hh) != 0 {
		goto fY
	}
	ej = aJ
fZ:
	pr = m.G1
	if pr == 0 {
		el = ej
		goto ad
	}
	W = ej
	goto fI
fY:
	m.StepsLeft = b - 1
	pp = Fn7502(m, aJ, an)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		cQ = aJ
		cR = an
		cS = cM
		cT = 0
		goto n
	}
	ej = pp
	goto fZ
fJ:
	bg = cM
	goto fK
fL:
	if bg != 0 {
		bh = W
		goto S
	}
	if W&2 != 0 {
		bh = W
		goto S
	}
	pu = *(*int32)(unsafe.Add(a, uint32(W)))
	if pu&31 != 10 {
		bh = W
		goto S
	}
	goto fM
fN:
	m.StepsLeft = b - 1
	pw = Fn4310(m, W, an)
	a = m.M
	b = m.StepsLeft
	hi = 1
	px = m.G1
	if px == hi {
		cQ = W
		cR = an
		cS = bg
		cT = hi
		goto n
	}
	ek = pw
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	cN = R + 12
	cO = R + 8
	goto fQ
fR:
	hj = 1
	m.StepsLeft = b - 1
	Fn7463(m, cN, cO, hj)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == hj {
		cQ = cN
		cR = cO
		cS = bg
		cT = 2
		goto n
	}
	goto fS
fT:
	pD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cP = pE
	goto fU
fV:
	hk = 1
	m.StepsLeft = b - 1
	pG = Fn10915(m, cP, 43, hk, R)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == hk {
		cQ = cP
		cR = cO
		cS = bg
		cT = 3
		goto n
	}
	hl = pG
	goto fW
fX:
	m.G0 = R + 16
	hm = el
	goto ae
cL:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = E
	en = r + 112
	goto cM
cN:
	hn = 1
	m.StepsLeft = b - 1
	pW = Fn10915(m, aK, 43, hn, en)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == hn {
		h = aK
		i = en
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 27
		goto a
	}
	ho = pW
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(cY))) = cW
	m.G0 = r + 192
	goto cQ
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, a7, g int32
	var a8, c, k, cz, aB, cA, a9, cB, cC, cD, cE, cF, aS, aC, cG, aD int32
	var aE, aT, cH, aF, ba, e1, e2, e3, e4, e5, e6, e7, j, e8, e9, cI int32
	var cJ, cK, aU, bL, bM, h, P, l, I, fa, fb, cL, cM, cN, cO, fc int32
	var bN, d, aG, bb, aV, fd, fe, ff, bc, fg, cP, fh, fi, cQ, fj, fk int32
	var cR, ac, aW, fl, fm, bd, fn, cS, fo, fp, cT, fq, cU, be, fr, fs int32
	var bf, aH, aX, ft, fu, fv, bO, fw, bP, bQ, bR, bg, L, bS, bT, F int32
	var fx, cV, ad, al, am, an, cW, bU, bV, aI, cX, ae, V, fy, fz, bW int32
	var Q, fA, fB, fC, bh, fD, fE, fF, cY, fG, fH, cZ, W, aY, fI, fJ int32
	var bi, fK, c0, fL, fM, fN, c1, bj, fO, bX, aJ, fP, fQ, c2, c3, fR int32
	var c4, c5, bY, bk, aK, fS, c6, fT, bl, fU, fV, fW, bm, fX, c7, c8 int32
	var c9, da, bZ, b0, b1, fY, db, dc, dd, de, df, b2, dg, dh, di, dj int32
	var dk, dl, dm, fZ, G, dn, bn, n, J, bo, ao, aL, af, K, ag, f0 int32
	var b3, f1, bp, do, b4, dp, dq, f2, bq, br, R, S, N, f3, f4, f5 int32
	var bs, f6, f7, f8, dr, f9, ga, ds, dt, aZ, ah, gb, gc, bt, gd, du int32
	var ge, gf, gg, dv, b5, gh, dw, gi, bu, aM, gj, gk, gl, b6, gm, bv int32
	var gn, gp, gq, ap, gr, dx, b7, dy, dz, gs, dA, b8, bw, ai, a0, gt int32
	var gu, gv, bx, gw, gx, gy, dB, gz, gA, dC, a1, aN, gB, gC, by, gD int32
	var dD, gE, gF, gG, dE, b9, gH, dF, gI, dG, dH, dI, dJ, dK, dL, dM int32
	var aq, ar, as, O, H, at, au, av, gJ, aw, X, ax, aO, dN, Y, dO int32
	var bz, bA, aP, Z, gK, dP, gL, ca, dQ, dR, dS, T, dT, dU, cb, cc int32
	var aj, U, gM, gN, cd, gO, gP, gQ, bB, gR, gS, gT, dV, gU, gV, dW int32
	var ak, a2, gW, gX, bC, gY, dX, gZ, g0, g1, dY, aQ, g2, g3, bD, g4 int32
	var g5, g6, ce, g7, dZ, d0, g8, cf, d1, bE, d2, d3, d4, d5, d6, d7 int32
	var d8, ay, cg, g9, d9, ea, eb, ec, ed, ha, ee, ch, ci, a3, bF, cj int32
	var ck, cl, aa, cm, az, hb, ef, cn, hc, hd, eg, bG, he, co, hf, eh int32
	var ei, hg, ej, hh, ek, el, a4, cp, hi, cq, cr, hj, hk, hl, em, hm int32
	var aA, aR, hn, a5, a6, ho, en, eo, hp, ep, bH, bI, hq, hr, hs, cs int32
	var eq, ct, er, es, et, ht, eu, cu, ev, hu, ew, hv, ex, cv, cw, hw int32
	var bJ, bK, hx, ey, cx, cy, hy, ab, hz, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, hA, hB, hC, hD, hE, hF int32
	var f, hG, hH, hI int32
	i = 0
	ez = m.G1
	if ez == 2 {
		goto m
	}
	a7 = l0
	g = l1
	a8 = l2
	c = l3
	k = l4
	cz = i
	aB = i
	cA = i
	a9 = i
	cB = i
	cC = i
	cD = i
	cE = i
	cF = i
	aS = i
	aC = i
	cG = i
	aD = i
	aE = i
	aT = i
	cH = i
	aF = i
	ba = i
n:
	e1 = m.G1
	if e1 == 2 {
		goto o
	}
	j = i
p:
	e8 = m.G1
	if e8 == 0 {
		goto q
	}
	bL = a7
	bM = cz
	h = cC
	P = cE
	l = cF
	I = cG
r:
	fa = m.G1
	if fa == 0 {
		goto s
	}
	bN = bL
	d = cA
	aG = cB
	bb = cD
	aV = cH
t:
	fd = m.G1
	if fd == 0 {
		goto u
	}
	bc = bN
v:
	fg = m.G1
	cP = 0
	if base.B2i32(fg == cP)|base.B2i32(j == cP) != 0 {
		goto w
	}
	cQ = bc
x:
	fj = m.G1
	if fj == 0 {
		goto y
	}
	cR = bb
z:
	ac = cQ
	aW = cR
A:
	fl = m.G1
	if fl == 0 {
		goto B
	}
	bd = bM
C:
	fn = m.G1
	if bd != 0 {
		goto D
	}
	cS = 1
E:
	if cS != 0 {
		goto F
	}
	be = aW
G:
	fr = m.G1
	if fr == 0 {
		goto H
	}
	bf = bd
	aH = a9
	aX = ba
I:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	bO = bf
K:
	fw = m.G1
	if fw == 0 {
		goto L
	}
	bg = bO
	L = be
	bS = aS
	bT = aT
	F = aX
M:
	fx = m.G1
	if fx == 0 {
		goto N
	}
	cV = bS
	ad = aC
	al = aD
	am = aE
	an = aF
O:
	cW = ac
	bU = bg
	bV = aB
	aI = aH
	cX = aG
	ae = cV
	V = bT
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = m.G1
	if fy == 0 {
		goto Q
	}
	bW = cW
	Q = cX
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	bh = bW
T:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 3) != 0 {
		goto U
	}
	cY = bh
V:
	fG = m.G1
	if fG != 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	cZ = fH
X:
	W = cY
	aY = cZ
Y:
	fI = m.G1
	if fI == 0 {
		goto Z
	}
	bi = bU
aa:
	fK = m.G1
	if bi != 0 {
		goto ab
	}
	c0 = 1
ac:
	if c0 != 0 {
		goto ad
	}
	bj = aY
ae:
	fO = m.G1
	if fO == 0 {
		goto af
	}
	bY = bi
	bk = bj
	aK = aI
ag:
	fS = m.G1
	if fS == 0 {
		goto ah
	}
	bl = bY
ai:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(j == 5) != 0 {
		goto aj
	}
	bm = bk
ak:
	fX = m.G1
	if fX != 0 {
		goto al
	}
	if bm != 0 {
		goto am
	}
	c7 = -215
an:
	c8 = c7
	c9 = base.B2i32(bm != 0)
ao:
	da = bl
	bZ = bm
	b0 = c8
	b1 = c9
ap:
	fY = m.G1
	if fY == 0 {
		goto aq
	}
	dc = da
ar:
	dd = W
	de = dc
	df = bZ
	b2 = aK
	dg = Q
	dh = b0
	di = ad
	dj = al
	dk = am
	dl = b1
	dm = an
as:
	fZ = m.G1
	if fZ == 0 {
		goto at
	}
au:
	G = dd
	dn = de
	bn = df
	n = b2
	J = dg
	bo = dh
	ao = di
	aL = dj
	af = dk
	K = dl
	ag = dm
av:
	f0 = m.G1
	if f0 != 0 {
		goto aw
	}
	b3 = base.B2i32(bo == 0)
ax:
	f1 = m.G1
	if f1 == 0 {
		goto ay
	}
	bq = b3
	br = bn
	R = P
	S = bo
	N = aL
az:
	f3 = m.G1
	if f3 == 0 {
		goto aA
	}
	bs = bq
aB:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(j == 6) != 0 {
		goto aC
	}
	dr = ao
aD:
	f9 = m.G1
	if f9 == 0 {
		goto aE
	}
	ds = br
aF:
	dt = bs
	aZ = ds
	ah = dr
aG:
	gb = m.G1
	if gb == 0 {
		goto aH
	}
	bt = dt
aI:
	gd = m.G1
	if bt != 0 {
		goto aJ
	}
	du = 1
aK:
	if du != 0 {
		goto aL
	}
	b5 = aZ
aM:
	gh = m.G1
	if gh == 0 {
		goto aN
	}
	bu = bt
	aM = b5
aO:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 8) != 0 {
		goto aP
	}
	b6 = bu
aQ:
	gm = m.G1
	if gm == 0 {
		goto aR
	}
	bv = b6
aS:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(j == 9) != 0 {
		goto aT
	}
	ap = aM
aU:
	gr = m.G1
	if gr == 0 {
		goto aV
	}
	b8 = G
	bw = bv
	ai = n
	a0 = ah
aW:
	gt = m.G1
	if gt == 0 {
		goto aX
	}
	bx = b8
aY:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(j == 10) != 0 {
		goto aZ
	}
	dB = ap
a0:
	gz = m.G1
	if gz == 0 {
		goto a1
	}
	dC = bx
a2:
	a1 = dC
	aN = dB
a3:
	gB = m.G1
	if gB == 0 {
		goto a4
	}
	by = bw
a5:
	gD = m.G1
	if by != 0 {
		goto a6
	}
	dD = 1
a7:
	if dD != 0 {
		goto a8
	}
	b9 = a1
a9:
	gH = m.G1
	if gH == 0 {
		goto ba
	}
	dI = b9
	dJ = by
	dK = ai
	dL = R
	dM = S
bb:
	aq = dI
	ar = dJ
	as = aN
	O = dK
	H = dL
	at = dM
	au = a0
	av = N
c:
	gJ = m.G1
	if gJ == 0 {
		goto bc
	}
	aw = au
	X = av
	ax = af
	aO = ag
bd:
	dN = aq
	Y = ar
	dO = as
	bz = J
	bA = h
	aP = L
	Z = at
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto bf
	}
	dS = dN
	T = dO
	dT = bA
bg:
	dU = dS
	cb = Y
	cc = bz
	aj = dT
	U = aP
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = m.G1
	if gM == 0 {
		goto bi
	}
	cd = dU
bj:
	gO = m.G1
	if gO == 0 {
		goto bk
	}
	bB = cd
bl:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 12) != 0 {
		goto bm
	}
	dV = bB
bn:
	gU = m.G1
	if gU != 0 {
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aw)))
	dW = gV
bp:
	ak = dV
	a2 = dW
bq:
	gW = m.G1
	if gW == 0 {
		goto br
	}
	bC = cb
bs:
	gY = m.G1
	if bC != 0 {
		goto bt
	}
	dX = 1
bu:
	if dX != 0 {
		goto bv
	}
	aQ = a2
bw:
	g2 = m.G1
	if g2 == 0 {
		goto bx
	}
	bD = bC
by:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 14) != 0 {
		goto bz
	}
	ce = bD
bA:
	g7 = m.G1
	if g7 == 0 {
		goto bB
	}
	d7 = ak
	d8 = ce
	ay = aj
	cg = U
bC:
	g9 = m.G1
	if g9 == 0 {
		goto bD
	}
	eb = d7
	ec = d8
	ed = Z
bE:
	ha = m.G1
	if ha != 0 {
		goto bF
	}
	ee = ay * F
bG:
	ch = c
	ci = ec
	a3 = T
	bF = O
	cj = aQ
	ck = ay
	cl = cg
	aa = H
	cm = ed
	az = ee
g:
	hb = m.G1
	if hb == 0 {
		goto bH
	}
	cn = ch
bI:
	hc = m.G1
	if hc == 0 {
		goto bJ
	}
	a4 = az
	cp = cn
bK:
	hi = m.G1
	if hi == 0 {
		goto bL
	}
	cq = cp
	cr = ci
bM:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(j == 15) != 0 {
		goto bN
	}
	em = a4
bO:
	hm = m.G1
	if hm == 0 {
		goto bP
	}
	a5 = em
	a6 = X
d:
	ho = m.G1
	if ho == 0 {
		goto bQ
	}
	en = a5
	eo = a6
bR:
	hp = m.G1
	if hp != 0 {
		goto bS
	}
	ep = en + 16
bT:
	bH = eo
	bI = ep
bU:
	hq = m.G1
	if hq == 0 {
		goto bV
	}
	ex = aa
bW:
	cv = g
	cw = ex
h:
	hw = m.G1
	if hw == 0 {
		goto bX
	}
	bJ = cv
	bK = cw
f:
	hx = m.G1
	if hx != 0 {
		goto bY
	}
	ey = -200
bZ:
	cx = bJ
	cy = ey
i:
	hy = m.G1
	if hy == 0 {
		goto b0
	}
b1:
	ab = cy
b:
	hz = m.G1
	if hz == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 92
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
	eR = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	eV = *(*int32)(unsafe.Add(a, uint32(e)+72))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+76))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+80))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = eE
	g = e0
	a8 = eF
	c = eG
	k = eH
	cz = eI
	aB = eK
	cA = eJ
	a9 = eL
	cB = eN
	cC = eM
	cD = eO
	cE = eP
	cF = eQ
	aS = eR
	aC = eS
	cG = eT
	aD = eU
	aE = eV
	aT = eW
	cH = eX
	aF = eY
	ba = eZ
	goto n
a:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = E
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = D
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 92
	m.StepsLeft = b
	return 0
o:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	j = e7
	goto p
q:
	e9 = m.G0
	cI = e9 - 16
	m.G0 = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	cK = a7 - 39
	switch cK {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto b5
	case 21:
		aU = 62
		goto e
	default:
	}
	if a7 == 123 {
		goto b6
	}
b5:
	aU = 0
e:
	bL = base.B2i32(uint32(c) <= uint32(cJ))
	bM = cK
	h = aU
	P = -214
	l = cI
	I = cJ
	goto r
b6:
	aU = 125
	goto e
b4:
	aU = 41
	goto e
b3:
	aU = 39
	goto e
s:
	if bL != 0 {
		cx = g
		cy = P
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cL = 1
	cM = 8
	cN = *(*int32)(unsafe.Add(a, uint32(k+cM)))
	cO = cN + cM
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	bN = base.B2i32(fc != cL)
	d = cN
	aG = cO
	bb = cL
	aV = fb
	goto t
u:
	if bN != 0 {
		ff = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bc = ff
		goto v
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ac = fe
	aW = bb
	goto A
w:
	m.StepsLeft = b - 1
	fh = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		o = bc
		p = c
		q = bM
		r = aB
		s = a9
		t = aG
		u = h
		v = bb
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = 0
		goto a
	}
	cQ = fh
	goto x
y:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)))
	cR = fk
	goto z
B:
	fm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bd = base.B2i32(aW == fm)
	goto C
D:
	cS = fn
	goto E
F:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 1) != 0 {
		goto b7
	}
	cU = aW
b8:
	be = cU
	goto G
b7:
	m.StepsLeft = b - 1
	fp = Fn8988(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fq = m.G1
	if fq == cT {
		o = ac
		p = c
		q = bd
		r = aB
		s = a9
		t = aG
		u = h
		v = aW
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = cT
		goto a
	}
	cU = fp
	goto b8
H:
	if ac == h {
		cx = g
		cy = P
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bf = fs
	aH = be + I
	aX = 1
	goto I
J:
	m.StepsLeft = b - 1
	fu = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, ac, 4, d)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = ac
		p = c
		q = bf
		r = aB
		s = aH
		t = aG
		u = h
		v = be
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = aX
		E = 2
		goto a
	}
	bO = fu
	goto K
L:
	if bO != 0 {
		goto b9
	}
	if ac != 45 {
		bP = 0
		bQ = aX
		bR = I
		goto j
	}
	bP = 2
	bQ = -1
	bR = aH
j:
	bg = base.B2i32(uint32(aH) < uint32(c))
	L = bR
	bS = 0
	bT = bP
	F = bQ
	goto M
b9:
	bP = 1
	bQ = aX
	bR = I
	goto j
N:
	if bg != 0 {
		cV = 0
		ad = d + 8
		al = d + 12
		am = d + 48
		an = d + 20
		goto O
	}
	dd = ac
	de = bg
	df = aB
	b2 = aH
	dg = c
	dh = bS
	di = aC
	dj = aD
	dk = aE
	dl = bT
	dm = aF
	goto as
Q:
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	bW = base.B2i32(fz != 1)
	Q = aI
	goto R
S:
	if bW != 0 {
		fC = *(*int32)(unsafe.Add(a, uint32(an)))
		bh = fC
		goto T
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	W = fB
	aY = 1
	goto Y
U:
	m.StepsLeft = b - 1
	fE = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = bh
		p = c
		q = bU
		r = bV
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 3
		goto a
	}
	cY = fE
	goto V
W:
	cZ = bV
	goto X
Z:
	fJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = base.B2i32(aY == fJ)
	goto aa
ab:
	c0 = fK
	goto ac
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 4) != 0 {
		goto ca
	}
	c1 = aY
cb:
	bj = c1
	goto ae
ca:
	m.StepsLeft = b - 1
	fM = Fn8988(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = W
		p = c
		q = bi
		r = aY
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 4
		goto a
	}
	c1 = fM
	goto cb
af:
	bX = bj + Q
	if W == h {
		goto cc
	}
	aJ = W - 41
	fP = base.B2i32(4 < uint32(aJ))
	if 4 < uint32(aJ) {
		c5 = fP
		goto k
	}
	fQ = base.B2i32(int32(1)<<(uint(aJ)%32)&21 == 0)
	if int32(1)<<(uint(aJ)%32)&21 == 0 {
		c5 = fQ
		goto k
	}
	c2 = W
	c3 = aJ
cd:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bX
	fR = base.B2i32(V == 2)
	if V == 2 {
		goto ce
	}
	c4 = ae
cf:
	G = c2
	dn = fR
	bn = c3
	n = bX
	J = Q
	bo = c4
	ao = ad
	aL = al
	af = am
	K = V
	ag = an
	goto av
k:
	bY = c5
	bk = aJ
	aK = bX
	goto ag
cc:
	c2 = h
	c3 = bj
	goto cd
ce:
	c4 = -215
	goto cf
ah:
	c6 = 0
	if V == c6 {
		da = bY
		bZ = bk
		b0 = ae
		b1 = c6
		goto ap
	}
	fT = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = fT
	goto ai
aj:
	m.StepsLeft = b - 1
	fV = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, W, 4, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		o = W
		p = c
		q = bl
		r = bk
		s = aK
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 5
		goto a
	}
	bm = fV
	goto ak
al:
	c8 = ae
	c9 = V
	goto ao
am:
	c7 = ae
	goto an
aq:
	db = base.B2i32(uint32(aK) < uint32(c))
	if uint32(aK) < uint32(c) {
		cW = W
		bU = db
		bV = bZ
		aI = aK
		cX = Q
		ae = b0
		V = b1
		goto P
	}
	dc = db
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b2
	goto au
aw:
	b3 = dn
	goto ax
ay:
	if b3 == 0 {
		goto cg
	}
	bp = 0
	if G == h {
		goto ch
	}
	do = -215
	b4 = G - 43
	switch b4 {
	case 0, 2:
		goto ci
	default:
		aq = G
		ar = c
		as = b4
		O = n
		H = bp
		at = do
		au = ao
		av = aL
		goto c
	}
cg:
	aq = G
	ar = J
	as = bn
	O = n
	H = 0
	at = bo
	au = ao
	av = aL
	goto c
ch:
	aq = G
	ar = J
	as = bn
	O = n
	H = bp
	at = 0
	au = ao
	av = aL
	goto c
ci:
	if !(uint32(c) <= uint32(n)) {
		dp = 1
		dq = d + 8
		f2 = *(*int32)(unsafe.Add(a, uint32(dq)))
		bq = base.B2i32(f2 != dp)
		br = dp
		R = bp
		S = do
		N = dq
		goto az
	}
	aq = G
	ar = J
	as = b4
	O = n
	H = bp
	at = -216
	au = ao
	av = aL
	goto c
aA:
	if bq != 0 {
		f5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bs = f5
		goto aB
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dt = bq
	aZ = br
	ah = f4
	goto aG
aC:
	m.StepsLeft = b - 1
	f7 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		o = G
		p = c
		q = bs
		r = br
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ao
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 6
		goto a
	}
	dr = f7
	goto aD
aE:
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	ds = ga
	goto aF
aH:
	gc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bt = base.B2i32(aZ == gc)
	goto aI
aJ:
	du = gd
	goto aK
aL:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(j == 7) != 0 {
		goto cj
	}
	dv = aZ
ck:
	b5 = dv
	goto aM
cj:
	m.StepsLeft = b - 1
	gf = Fn8988(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = G
		p = c
		q = bt
		r = aZ
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 7
		goto a
	}
	dv = gf
	goto ck
aN:
	dw = b5 + n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dw
	gi = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bu = gi
	aM = dw
	goto aO
aP:
	m.StepsLeft = b - 1
	gk = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, ah, 4, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		o = G
		p = c
		q = bu
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 8
		goto a
	}
	b6 = gk
	goto aQ
aR:
	if b6 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
		bv = l + 8
		goto aS
	}
	aq = G
	ar = c
	as = aM
	O = aM
	H = R
	at = S
	au = ah
	av = N
	goto c
aT:
	m.StepsLeft = b - 1
	gp = Fn9077(m, bv, c, d)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		o = G
		p = c
		q = bv
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 9
		goto a
	}
	ap = gp
	goto aU
aV:
	if ap < 0 {
		bJ = g
		bK = R
		goto f
	}
	if G == 45 {
		goto cl
	}
	dx = ap
cm:
	*(*int32)(unsafe.Add(a, uint32(g+36))) = dx
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dy = base.B2i32(uint32(b7) < uint32(c))
	if dy == 0 {
		goto cn
	}
	dz = d + 8
	gs = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = 1
	b8 = dA
	bw = base.B2i32(gs != dA)
	ai = b7
	a0 = dz
	goto aW
cl:
	dx = 0 - ap
	goto cm
cn:
	aq = dy
	ar = c
	as = ap
	O = b7
	H = 1
	at = S
	au = ah
	av = N
	goto c
aX:
	if bw != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bx = gv
		goto aY
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a1 = b8
	aN = gu
	goto a3
aZ:
	m.StepsLeft = b - 1
	gx = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		o = bx
		p = c
		q = bw
		r = ap
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 10
		goto a
	}
	dB = gx
	goto a0
a1:
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	dC = gA
	goto a2
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	by = base.B2i32(gC == a1)
	goto a5
a6:
	dD = gD
	goto a7
a8:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(j == 11) != 0 {
		goto co
	}
	dE = a1
cp:
	b9 = dE
	goto a9
co:
	m.StepsLeft = b - 1
	gF = Fn8988(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		o = a1
		p = c
		q = by
		r = aN
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 11
		goto a
	}
	dE = gF
	goto cp
ba:
	dF = b9 + ai
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dF
	gI = base.B2i32(aN == h)
	if aN == h {
		goto cq
	}
	dG = -215
cr:
	if aN == h {
		goto cs
	}
	dH = c
ct:
	dI = gI
	dJ = dH
	dK = dF
	dL = 1
	dM = dG
	goto bb
cq:
	dG = 0
	goto cr
cs:
	dH = J
	goto ct
bc:
	aw = d + 8
	X = d + 12
	ax = d + 48
	aO = d + 20
	goto bd
bf:
	if Z != 0 {
		goto cu
	}
	dP = 0
	if K == dP {
		ch = c
		ci = Y
		a3 = Y
		bF = O
		cj = bz
		ck = bA
		cl = aP
		aa = H
		cm = Z
		az = dP
		goto g
	}
	gL = base.B2i32(uint32(aP) < uint32(Y))
	if uint32(aP) < uint32(Y) {
		goto cv
	}
	ca = c
	dQ = -215
cw:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = ca
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	dR = 0
	ch = ca
	ci = Y
	a3 = dR
	bF = I
	cj = bz
	ck = bA
	cl = aP
	aa = dQ
	cm = Z
	az = dR
	goto g
cv:
	dS = gL
	T = Y
	dT = 0
	goto bg
cu:
	ca = Y
	dQ = Z
	goto cw
bi:
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cd = base.B2i32(gN != 1)
	goto bj
bk:
	if cd != 0 {
		gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
		bB = gQ
		goto bl
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ak = gP
	a2 = 1
	goto bq
bm:
	m.StepsLeft = b - 1
	gS = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		o = bB
		p = c
		q = cb
		r = T
		s = O
		t = cc
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 12
		goto a
	}
	dV = gS
	goto bn
bo:
	dW = cc
	goto bp
br:
	gX = *(*int32)(unsafe.Add(a, uint32(X)))
	bC = base.B2i32(a2 == gX)
	goto bs
bt:
	dX = gY
	goto bu
bv:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(j == 13) != 0 {
		goto cx
	}
	dY = a2
cy:
	aQ = dY
	goto bw
cx:
	m.StepsLeft = b - 1
	g0 = Fn8988(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		o = ak
		p = c
		q = bC
		r = T
		s = O
		t = a2
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 13
		goto a
	}
	dY = g0
	goto cy
bx:
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bD = g3
	goto by
bz:
	m.StepsLeft = b - 1
	g5 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, ak, 4, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = ak
		p = c
		q = bD
		r = T
		s = O
		t = aQ
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 14
		goto a
	}
	ce = g5
	goto bA
bB:
	dZ = 0
	d0 = base.B2i32(ce == dZ)
	if d0 == dZ {
		goto cz
	}
	d3 = ak
	d4 = d0
	d5 = aj
	d6 = U
cA:
	d7 = d3
	d8 = d4
	ay = d5
	cg = d6
	goto bC
cz:
	g8 = base.I32_div_u_s(-2147483601-ak, int32(10))
	if uint32(g8) < uint32(aj) {
		bJ = g
		bK = H
		goto f
	}
	cf = aj * 10
	d1 = cf + ak - 48
	bE = aQ + U
	d2 = base.B2i32(uint32(bE) < uint32(T))
	if uint32(bE) < uint32(T) {
		dU = d2
		cb = cf
		cc = aQ
		aj = d1
		U = bE
		goto bh
	}
	d3 = d2
	d4 = cf
	d5 = d1
	d6 = bE
	goto cA
bD:
	if ay < 0 {
		bJ = g
		bK = H
		goto f
	}
	d9 = -215
	ea = base.B2i32(ay == 0)
	if ay == 0 {
		dN = ea
		Y = c
		dO = T
		bz = aQ
		bA = ay
		aP = cg
		Z = d9
		goto be
	}
	eb = ea
	ec = c
	ed = d9
	goto bE
bF:
	ee = eb
	goto bG
bH:
	if aa == 1 {
		goto cB
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = ef
	if aa < ef {
		ab = aa
		goto b
	}
cC:
	cn = base.B2i32(az == 0)
	goto bI
cB:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 1
	goto cC
bJ:
	if cn != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(k+48)))
		ek = *(*int32)(unsafe.Add(a, uint32(hh+68)))
		el = 0
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = el
		a4 = ek
		cp = base.B2i32(ek == el)
		goto bK
	}
	if 0 <= az {
		bG = az
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k+60)))
	eg = hd + az + 1
	if 0 < eg {
		bG = eg
		goto l
	}
	ab = -208
	goto b
l:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if he&32 != 0 {
		goto cD
	}
	ej = aa
cE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bG
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	cv = g
	cw = ej
	goto h
cD:
	co = -208
	hf = *(*int32)(unsafe.Add(a, uint32(k+60)))
	if hf < bG {
		ab = co
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if eh != 0 {
		goto cF
	}
	ei = k + 72
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(bG<<2+ei)))
	if hg == 0 {
		ab = co
		goto b
	}
	ej = co
	goto cE
cF:
	ei = eh
	goto cG
bL:
	if cp != 0 {
		a5 = a4
		a6 = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	cq = l + 4
	cr = l + 8
	goto bM
bN:
	m.StepsLeft = b - 1
	hk = Fn9464(m, a4, cr, cq)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		o = a4
		p = cq
		q = cr
		r = a3
		s = bF
		t = cj
		u = ck
		v = cl
		w = aa
		x = cm
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 15
		goto a
	}
	em = hk
	goto bO
bP:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aA == 0 {
		a5 = aA
		a6 = X
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	switch aR {
	case 0:
		a5 = aA
		a6 = aR
		goto d
	case 1:
		en = aA
		eo = aR
		goto bR
	default:
	}
	if aR <= 0 {
		a5 = aA
		a6 = aR
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	bH = aR
	bI = hn
	goto bU
bQ:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = a3
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	ab = -217
	goto b
bS:
	ep = ax
	goto bT
bV:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if hr&32 != 0 {
		goto cH
	}
	cu = aa
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ev
	if bH != ev {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	ew = g + 20
	hv = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hv
	cv = ew
	cw = cu
	goto h
cH:
	hs = *(*int32)(unsafe.Add(a, uint32(k+60)))
	cs = bI
	eq = bH
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = -208
	er = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hs < er {
		ab = ct
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if es != 0 {
		goto cM
	}
	et = k + 72
cN:
	ht = *(*int32)(unsafe.Add(a, uint32(er<<2+et)))
	if ht == 0 {
		ab = ct
		goto b
	}
	eu = eq - 1
	if eu != 0 {
		cs = cs + 4
		eq = eu
		goto cL
	}
	cu = ct
	goto cI
cM:
	et = es
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bI
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bH
	ex = cu
	goto bW
cJ:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if hu&8 == 0 {
		goto cO
	}
	goto cK
bX:
	*(*int32)(unsafe.Add(a, uint32(a8))) = bF
	ab = 0
	goto b
bY:
	ey = bK
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(cx+32))) = 0
	goto b1
b2:
	m.G0 = l + 16
	m.StepsLeft = b
	return ab
}
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, j6, j7, j8, j9, ka, l, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, aR, bN, c, dI, hK, al, dJ, hL, am, an, hM, dK, kn int32
	var ko, kp, kq, kr, ks, kt, i, ku, kv, hN, hO, bO, aS, d, kw, hP int32
	var kx, bP, bQ, bR, bS, ky, hQ, kz, kA, dL, kB, e, f, dM, hR, kC int32
	var hS, bT, V, W, kD, hT, kE, hU, aT, hV, hW, aU, kF, hX, aV, hY int32
	var hZ, aW, kG, dN, aX, h0, h1, aY, kH, h2, h3, o, p, Q, kI, bU int32
	var dO, kJ, h4, h5, h6, h7, dP, dQ, bV, ao, ap, bW, h8, kK, h9, ia int32
	var bX, dR, aZ, G, bY, kL, ib, dS, dT, bZ, b0, ic, id, ie, dU, a0 int32
	var dV, kM, dW, ig, dX, b1, dY, ih, dZ, kN, b2, d0, a1, a2, ii, kO int32
	var b3, X, d1, d2, ij, kP, a3, ik, il, im, d3, d4, d5, d6, d7, d8 int32
	var kQ, b4, b5, d9, b6, ea, eb, ec, ed, kR, kS, in, kT, ee, kU, H int32
	var N, a4, h, aq, ar, as, at, kV, io, ip, ef, eg, eh, ei, kW, iq int32
	var ej, ek, b7, a5, el, em, ir, is, it, iu, en, a6, eo, kX, ep, iv int32
	var eq, b8, er, b9, es, kY, ca, iw, et, a7, a8, ix, kZ, cb, Y, eu int32
	var iy, ev, cc, k0, a9, iz, iA, iB, ew, ex, ey, ez, eA, eB, eC, k1 int32
	var cd, ce, eD, cf, eE, eF, eG, eH, eI, eJ, k2, k3, k4, eK, k5, R int32
	var Z, eL, I, cg, ch, ci, cj, ck, cl, k6, cm, k7, eM, eN, eO, eP int32
	var k8, iC, eQ, eR, cn, ba, eS, eT, iD, iE, iF, iG, eU, bb, eV, k9 int32
	var eW, iH, eX, co, eY, cp, eZ, la, cq, iI, e0, bc, bd, iJ, lb, cr int32
	var aa, e1, iK, e2, cs, lc, be, iL, iM, iN, e3, e4, e5, e6, e7, e8 int32
	var e9, ld, ct, cu, fa, cv, fb, fc, fd, fe, ff, fg, le, lf, lg, fh int32
	var lh, S, ab, fi, q, cw, fj, cx, cy, cz, fk, li, fl, lj, iO, fm int32
	var fn, cA, bf, fo, fp, iP, iQ, iR, iS, fq, bg, fr, lk, fs, iT, ft int32
	var cB, fu, cC, fv, ll, cD, iU, fw, bh, bi, iV, lm, cE, ac, fx, iW int32
	var fy, cF, ln, bj, iX, iY, iZ, fz, fA, fB, fC, fD, fE, fF, lo, cG int32
	var cH, fG, cI, fH, fI, fJ, fK, fL, fM, lp, lq, lr, fN, ls, bk, bl int32
	var cJ, J, bm, cK, bn, bo, bp, cL, lt, i0, i1, i2, i3, i4, au, bq int32
	var i5, i6, i7, ad, i8, i9, ja, fO, lu, fP, fQ, fR, fS, lv, cM, fT int32
	var fU, cN, br, jb, jc, fV, cO, fW, fX, jd, fY, bs, fZ, lw, je, bt int32
	var f0, bu, bv, lx, cP, ae, f1, jf, av, ly, cQ, jg, jh, f2, f3, f4 int32
	var f5, f6, f7, lz, cR, cS, f8, cT, f9, ga, gb, gc, lA, lB, lC, gd int32
	var lD, ge, gf, gg, gh, gi, gj, gk, gl, lE, ji, af, aw, jj, O, gm int32
	var gn, gp, gq, gr, gs, lF, cU, lG, cV, gt, gu, cW, bw, jk, jl, jm int32
	var jn, gv, cX, gw, gx, jo, gy, bx, gz, jp, gA, lH, cY, gB, by, bz int32
	var jq, cZ, ag, gC, jr, bA, c0, c1, js, jt, gD, gE, gF, gG, gH, gI int32
	var gJ, lI, c2, c3, gK, c4, gL, gM, gN, gO, gP, lJ, lK, lL, gQ, lM int32
	var c5, c6, c7, bB, c8, c9, da, db, dc, lN, ju, ah, ax, j, ay, dd int32
	var az, g, aA, aB, aC, P, r, K, lO, lP, lQ, gR, de, gS, jv, df int32
	var jw, jx, jy, gT, jz, gU, jA, gV, lR, gW, dg, jB, jC, jD, jE, gX int32
	var dh, di, gY, jF, jG, jH, jI, jJ, gZ, dj, dk, lS, lT, dl, dm, dn int32
	var lU, lV, lW, g0, lX, ai, aD, g1, lY, jK, do, g2, g3, dp, bC, jL int32
	var jM, jN, g4, dq, g5, g6, jO, g7, bD, jP, g8, lZ, jQ, dr, g9, ha int32
	var bE, bF, ds, aj, hb, jR, bG, dt, jS, jT, hc, hd, he, hf, hg, hh int32
	var l3, du, dv, hi, dw, hj, hk, hl, hm, l4, l5, l6, hn, l7, aE, ak int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, k, aO, l8, dx, l9, dy, ma int32
	var mb, mc, md, me, bH, mf, mg, mh, mi, mj, bI, aP, jU, jV, ho, mk int32
	var ml, mm, mn, mo, mp, mq, dz, mr, ms, jW, mt, mu, hp, T, mv, dA int32
	var mw, jX, mx, my, dB, mz, mA, dC, mB, mC, jY, mD, hq, mE, mF, mG int32
	var hr, hs, ht, mH, jZ, mI, mJ, mK, hu, hv, hw, hx, hy, mL, mM, mN int32
	var mO, mP, mQ, bJ, mR, mS, mT, mU, mV, mW, dD, mX, mY, mZ, m0, m1 int32
	var bK, m2, m3, m4, m5, m6, bL, aQ, j0, j1, hz, m7, m8, m9, na, nb int32
	var nc, nd, dE, ne, nf, j2, ng, nh, hA, U, ni, dF, nj, j3, nk, nl int32
	var dG, nm, nn, dH, no, np, j4, nq, hB, nr, ns, nt, hC, hD, hE, nu int32
	var j5, nv, nw, nx, hF, hG, hH, hI, hJ, ny, nz, nA, nB, nC, nD, bM int32
	var nE, nF, nG, nH, L, nI, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, nJ, nK, nL, nM, nN, nO, n, nP, nQ, nR int32
	_, _ = mI, nv
	F = 0
	j6 = m.G1
	if j6 == 2 {
		goto N
	}
	aR = l0
	bN = l1
	c = l2
	dI = F
	hK = F
	al = F
	dJ = F
	hL = F
	am = F
	an = F
	hM = F
	dK = F
O:
	kn = m.G1
	if kn == 2 {
		goto P
	}
	i = F
Q:
	ku = m.G1
	if ku == 0 {
		goto R
	}
	bO = hK
	aS = hL
	d = hM
S:
	kw = m.G1
	if kw == 0 {
		goto T
	}
	bP = aR
	bQ = bN
	bR = dI
	bS = bO
U:
	ky = m.G1
	hQ = 0
	if base.B2i32(ky == hQ)|base.B2i32(i == hQ) != 0 {
		goto V
	}
	dL = bP
W:
	kB = m.G1
	if kB == 0 {
		goto X
	}
	e = dL
	f = bQ
	dM = bR
	hR = bS
Y:
	kC = m.G1
	if kC == 0 {
		goto Z
	}
	bT = hR
	V = dJ
	W = dK
aa:
	kD = m.G1
	if kD == 0 {
		goto ab
	}
	aZ = dM
	G = bT
	bY = aS
ac:
	kL = m.G1
	if kL == 0 {
		goto ad
	}
	b4 = e
	b5 = f
	d9 = aZ
	b6 = G
	ea = al
	eb = bY
	ec = am
	ed = an
ae:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(i == 1) != 0 {
		goto af
	}
	ee = b4
ag:
	kU = m.G1
	if kU == 0 {
		goto ah
	}
	H = ee
	N = b5
	a4 = d9
	h = b6
	aq = ea
	ar = eb
	as = ec
	at = ed
f:
	kV = m.G1
	if kV == 0 {
		goto ai
	}
	ip = a4
	ef = aq
	eg = ar
	eh = as
	ei = at
aj:
	kW = m.G1
	if kW == 0 {
		goto ak
	}
	cd = H
	ce = N
	eD = ip
	cf = h
	eE = ef
	eF = V
	eG = eg
	eH = eh
	eI = ei
	eJ = W
al:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(i == 2) != 0 {
		goto am
	}
	eK = cd
an:
	k5 = m.G1
	if k5 == 0 {
		goto ao
	}
	R = eK
	Z = ce
	eL = eD
	I = cf
	cg = eE
	ch = eF
	ci = eG
	cj = eH
	ck = eI
	cl = eJ
n:
	k6 = m.G1
	if k6 != 0 {
		goto ap
	}
	cm = base.B2i32(6 < I)
aq:
	k7 = m.G1
	if k7 == 0 {
		goto ar
	}
	eM = cg
	eN = ci
	eO = cj
	eP = ck
as:
	k8 = m.G1
	if k8 == 0 {
		goto at
	}
	ct = R
	cu = Z
	fa = cm
	cv = I
	fb = eM
	fc = ch
	fd = eN
	fe = eO
	ff = eP
	fg = cl
au:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
	fh = ct
aw:
	lh = m.G1
	if lh == 0 {
		goto ax
	}
	S = fh
	ab = cu
	fi = fa
	q = cv
	cw = fb
	fj = fc
	cx = fd
	cy = fe
	cz = ff
	fk = fg
o:
	li = m.G1
	if li == 0 {
		goto ay
	}
	cG = S
	cH = ab
	fG = fi
	cI = q
	fH = cw
	fI = fj
	fJ = cx
	fK = cy
	fL = cz
	fM = fk
az:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(i == 4) != 0 {
		goto aA
	}
	fN = cG
aB:
	ls = m.G1
	if ls == 0 {
		goto aC
	}
	bk = fN
	bl = cH
	cJ = fG
	J = cI
	bm = fH
	cK = fI
	bn = fJ
	bo = fK
	bp = fL
	cL = fM
g:
	lt = m.G1
	if lt == 0 {
		goto aD
	}
	i2 = cJ
	i3 = cK
	i4 = cL
aE:
	au = bk
	bq = bl
	i5 = i2
	i6 = J
	i7 = bm
	ad = i3
	i8 = bn
	i9 = bo
	ja = bp
	fO = i4
aF:
	lu = m.G1
	if lu == 0 {
		goto aG
	}
	fP = i7
	fQ = i8
	fR = i9
	fS = ja
aH:
	lv = m.G1
	if lv == 0 {
		goto aI
	}
	cR = au
	cS = bq
	f8 = i5
	cT = i6
	f9 = fP
	ga = fQ
	gb = fR
	gc = fS
aJ:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(i == 5) != 0 {
		goto aK
	}
	gd = cR
aL:
	lD = m.G1
	if lD == 0 {
		goto aM
	}
	ge = gd
	gf = cS
	gg = f8
	gh = cT
	gi = f9
	gj = ga
	gk = gb
	gl = gc
p:
	lE = m.G1
	if lE != 0 {
		goto aN
	}
	ji = ad
aO:
	af = ge
	aw = gf
	jj = gg
	O = ji
	gm = gi
	gn = ad
	gp = gj
	gq = gk
	gr = gl
	gs = fO
aP:
	lF = m.G1
	if lF != 0 {
		goto aQ
	}
	cU = base.B2i32(7 < O)
aR:
	lG = m.G1
	if lG == 0 {
		goto aS
	}
	c2 = af
	c3 = aw
	gK = cU
	c4 = O
	gL = gm
	gM = gn
	gN = gp
	gO = gq
	gP = gr
aT:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(i == 6) != 0 {
		goto aU
	}
	gQ = c2
aV:
	lM = m.G1
	if lM == 0 {
		goto aW
	}
	c5 = gQ
	c6 = c3
	c7 = gK
	bB = c4
	c8 = gL
	c9 = gM
	da = gN
	db = gO
	dc = gP
h:
	lN = m.G1
	if lN != 0 {
		goto aX
	}
	ju = bB
aY:
	ah = c5
	ax = c6
	j = c
	ay = c7
	dd = bB
	az = c8
	g = ju
	aA = da
	aB = db
	aC = dc
	P = i
	r = d
	K = gs
i:
	lO = m.G1
	if lO == 0 {
		goto aZ
	}
	dk = dd
a0:
	lS = m.G1
	if lS == 0 {
		goto a1
	}
	dl = ah
	dm = ax
	dn = dk
a2:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(P == 7) != 0 {
		goto a3
	}
	g0 = dl
a4:
	lX = m.G1
	if lX == 0 {
		goto a5
	}
	ai = g0
	aD = dm
	g1 = dn
a6:
	lY = m.G1
	if lY == 0 {
		goto a7
	}
	du = ai
	dv = aD
	hi = ay
	dw = g1
	hj = az
	hk = aA
	hl = aB
	hm = aC
a8:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(P == 8) != 0 {
		goto a9
	}
	hn = du
ba:
	l7 = m.G1
	if l7 == 0 {
		goto bb
	}
	aE = hn
	ak = dv
	aF = j
	aG = hi
	aH = dw
	aI = hj
	aJ = g
	aK = hk
	aL = hl
	aM = hm
	aN = P
	k = r
	aO = K
e:
	l8 = m.G1
	if l8 == 0 {
		goto bc
	}
	dx = aE
bd:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(aN == 9) != 0 {
		goto be
	}
bf:
	mV = m.G1
	if mV == 0 {
		goto bg
	}
bh:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(aN == 10) != 0 {
		goto bi
	}
bj:
	L = k
b:
	nI = m.G1
	if nI == 0 {
		goto bk
	}
bl:
	m.StepsLeft = b
	return
N:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 48
	ka = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(l)))
	kc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	kh = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(l)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(l)+36))
	kk = *(*int32)(unsafe.Add(a, uint32(l)+40))
	kl = *(*int32)(unsafe.Add(a, uint32(l)+44))
	km = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = kb
	bN = km
	c = kc
	dI = kd
	hK = ke
	al = kg
	dJ = kf
	hL = kh
	am = ki
	an = kj
	hM = kk
	dK = kl
	goto O
a:
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = E
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 4
	nO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = D
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 48
	m.StepsLeft = b
	return
P:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	i = kt
	goto Q
R:
	kv = m.G0
	hN = kv - 32
	m.G0 = hN
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bO = hO - 43
	aS = hO
	d = hN
	goto S
T:
	switch bO {
	case 0, 2:
	default:
		e = aR
		f = bN
		dM = dI
		hR = bO
		goto Y
	}
	hP = 1
	kx = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = aR + hP
	bQ = bN - hP
	bR = base.B2i32(aS == 43)
	bS = kx
	goto U
V:
	m.StepsLeft = b - 1
	kz = Fn9160(m, bP, bQ, bS, bR)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		s = bP
		t = bQ
		u = c
		v = bR
		w = bS
		x = al
		y = dJ
		z = aS
		A = am
		B = an
		C = d
		D = dK
		E = 0
		goto a
	}
	dL = kz
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	L = d
	goto b
Z:
	hS = 0
	bT = base.B2i32(f <= hS)
	V = hS
	W = 1
	goto aa
ab:
	if bT != 0 {
		ah = e
		ax = f
		j = c
		ay = dM
		dd = bT
		az = al
		g = V
		aA = aS
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	hT = 0
	if e&3 == hT {
		goto q
	}
	if f == 0 {
		goto q
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if kE == 43 {
		goto bm
	}
	hU = 1
	aT = f - hU
	hV = 0
	hW = base.B2i32(aT != hV)
	aU = e + hU
	if aU&3 == hV {
		o = aU
		p = aT
		Q = hW
		goto c
	}
	if aT == 0 {
		o = aU
		p = aT
		Q = hW
		goto c
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kF == 43 {
		ao = aU
		ap = aT
		goto d
	}
	hX = 2
	aV = f - hX
	hY = 0
	hZ = base.B2i32(aV != hY)
	aW = e + hX
	if aW&3 == hY {
		o = aW
		p = aV
		Q = hZ
		goto c
	}
	if aV == 0 {
		o = aW
		p = aV
		Q = hZ
		goto c
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if kG == 43 {
		ao = aW
		ap = aV
		goto d
	}
	dN = 3
	aX = f - dN
	h0 = 0
	h1 = base.B2i32(aX != h0)
	aY = e + dN
	if aY&dN == h0 {
		o = aY
		p = aX
		Q = h1
		goto c
	}
	if aX == 0 {
		o = aY
		p = aX
		Q = h1
		goto c
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if kH == 43 {
		ao = aY
		ap = aX
		goto d
	}
	h2 = 4
	h3 = f - h2
	o = e + h2
	p = h3
	Q = base.B2i32(h3 != 0)
c:
	if Q == 0 {
		goto r
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if kI == 43 {
		dQ = o
		bV = p
		goto s
	}
	if uint32(p) < 4 {
		dQ = o
		bV = p
		goto s
	}
	bU = o
	dO = p
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	h4 = kJ ^ 724249387
	h5 = -2139062144
	if (16843008-h4|h4)&h5 != h5 {
		ao = bU
		ap = dO
		goto d
	}
	h6 = 4
	h7 = bU + h6
	dP = dO - h6
	if 3 < uint32(dP) {
		bU = h7
		dO = dP
		goto bn
	}
	dQ = h7
	bV = dP
s:
	if bV == 0 {
		goto r
	}
	ao = dQ
	ap = bV
d:
	bW = ao
	h8 = ap
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if 43 == kK {
		goto bp
	}
	h9 = 1
	ia = h8 - h9
	if ia != 0 {
		bW = bW + h9
		h8 = ia
		goto bo
	}
r:
	bX = 0
bq:
	if bX != 0 {
		goto br
	}
	dR = f
bs:
	aZ = base.B2i32(8 < dR)
	G = dR
	bY = bX
	goto ac
q:
	o = e
	p = f
	Q = base.B2i32(f != hT)
	goto c
bm:
	ao = e
	ap = f
	goto d
bp:
	bX = bW
	goto bq
br:
	dR = bX - e
	goto bs
ad:
	if aZ != 0 {
		H = e
		N = f
		a4 = aZ
		h = G
		aq = al
		ar = bY
		as = am
		at = an
		goto f
	}
	if G == 0 {
		ah = e
		ax = f
		j = c
		ay = aZ
		dd = G
		az = al
		g = V
		aA = bY
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	ib = 118
	dS = 25349558
	dT = G
	bZ = e
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	if uint32(b0-91) < 4294967270 {
		goto bu
	}
	ic = b0 | 32
bv:
	id = base.B2i32(base.I32_extend8_s(ib) != ic)
	if id == 0 {
		goto bw
	}
	b2 = b0
	d0 = dS
	a1 = dT
	a2 = bZ
bx:
	ii = base.B2i32(b2 == 95)
	if ii == 0 {
		goto by
	}
bz:
	b3 = d0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = b3 + 1
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	if 4294967269 < uint32(d1&-33-91) {
		b3 = X
		goto t
	}
	if 4294967285 < uint32(d1-58) {
		b3 = X
		goto t
	}
	d2 = d1 & 255
	ij = base.B2i32(d2 == 95)
	if ij == 0 {
		goto bA
	}
bB:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ik = base.B2i32(a3 == 0)
	if a3 == 0 {
		d4 = ik
		d5 = a3
		d6 = X
		d7 = a1
		d8 = a2
		goto u
	}
	il = 1
	im = a2 + il
	d3 = a1 - il
	if d3 != 0 {
		ib = a3
		dS = X
		dT = d3
		bZ = im
		goto bt
	}
	d4 = ik
	d5 = a3
	d6 = X
	d7 = d3
	d8 = im
u:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = e + G
	b5 = f - G
	d9 = d4
	b6 = kQ | 16
	ea = d5
	eb = d6
	ec = d7
	ed = d8
	goto ae
bu:
	ic = b0
	goto bv
bw:
	ie = id
	dU = dS
	a0 = dT
	dV = bZ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = base.B2i32(a0 == 1)
	if a0 == 1 {
		d4 = kM
		d5 = ie
		d6 = dU
		d7 = a0
		d8 = dV
		goto u
	}
	dW = 1
	ig = a0 - dW
	dX = dV + dW
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	dY = dU + dW
	ih = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	if uint32(b1-91) < 4294967270 {
		goto bD
	}
	dZ = b1 | 32
bE:
	kN = base.B2i32(ih == dZ)
	if ih == dZ {
		ie = kN
		dU = dY
		a0 = ig
		dV = dX
		goto bC
	}
	b2 = b1
	d0 = dY
	a1 = ig
	a2 = dX
	goto bx
bD:
	dZ = b1
	goto bE
by:
	kO = base.B2i32(b2&255 != 45)
	if b2&255 != 45 {
		H = e
		N = f
		a4 = kO
		h = G
		aq = ii
		ar = d0
		as = a1
		at = a2
		goto f
	}
	goto bz
bA:
	kP = base.B2i32(d2 != 45)
	if d2 != 45 {
		H = e
		N = f
		a4 = kP
		h = G
		aq = ij
		ar = X
		as = a1
		at = a2
		goto f
	}
	goto bB
af:
	m.StepsLeft = b - 1
	kS = Fn9161(m, b4, b5, b6)
	a = m.M
	b = m.StepsLeft
	in = 1
	kT = m.G1
	if kT == in {
		s = b4
		t = b5
		u = c
		v = d9
		w = b6
		x = ea
		y = V
		z = eb
		A = ec
		B = ed
		C = d
		D = W
		E = in
		goto a
	}
	ee = kS
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	L = d
	goto b
ai:
	if 10 < h {
		aE = H
		ak = N
		aF = c
		aG = a4
		aH = h
		aI = aq
		aJ = V
		aK = ar
		aL = as
		aM = at
		aN = i
		k = d
		aO = W
		goto e
	}
	io = base.B2i32(h == 0)
	if h == 0 {
		ah = H
		ax = N
		j = c
		ay = io
		dd = h
		az = aq
		g = V
		aA = ar
		aB = as
		aC = at
		P = i
		r = d
		K = W
		goto i
	}
	ip = io
	ef = 99
	eg = 25349534
	eh = h
	ei = H
	goto aj
ak:
	iq = ef
	ej = eg
	ek = eh
	b7 = ei
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	el = base.I32_extend8_s(iq)
	em = base.B2i32(uint32(a5-91) < 4294967270)
	if uint32(a5-91) < 4294967270 {
		goto bG
	}
	ir = a5 | 32
bH:
	is = base.B2i32(el != ir)
	if is == 0 {
		goto bI
	}
	ca = a5
	iw = el
	et = ej
	a7 = ek
	a8 = b7
bJ:
	ix = base.B2i32(ca == 95)
	if ix == 0 {
		goto bK
	}
bL:
	cb = et
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = cb + 1
	eu = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	iy = eu - 58
	if 4294967269 < uint32(eu&-33-91) {
		cb = Y
		goto v
	}
	if 4294967285 < uint32(iy) {
		cb = Y
		goto v
	}
	ev = eu & 255
	cc = base.B2i32(ev == 95)
	if cc == 0 {
		goto bM
	}
bN:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	iz = base.B2i32(a9 == 0)
	if a9 == 0 {
		ex = iz
		ey = a9
		ez = cc
		eA = Y
		eB = a7
		eC = a8
		goto w
	}
	iA = 1
	iB = a8 + iA
	ew = a7 - iA
	if ew != 0 {
		iq = a9
		ej = Y
		ek = ew
		b7 = iB
		goto bF
	}
	ex = iz
	ey = a9
	ez = cc
	eA = Y
	eB = ew
	eC = iB
w:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = H + h
	ce = N - h
	eD = ex
	cf = k1 | 32
	eE = ey
	eF = ez
	eG = eA
	eH = eB
	eI = eC
	eJ = em
	goto al
bG:
	ir = a5
	goto bH
bI:
	it = el
	iu = is
	en = ej
	a6 = ek
	eo = b7
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = base.B2i32(a6 == 1)
	if a6 == 1 {
		ex = kX
		ey = it
		ez = iu
		eA = en
		eB = a6
		eC = eo
		goto w
	}
	ep = 1
	iv = a6 - ep
	eq = eo + ep
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	er = en + ep
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	if uint32(b8-91) < 4294967270 {
		goto bP
	}
	es = b8 | 32
bQ:
	kY = base.B2i32(b9 == es)
	if b9 == es {
		it = b9
		iu = kY
		en = er
		a6 = iv
		eo = eq
		goto bO
	}
	ca = b8
	iw = b9
	et = er
	a7 = iv
	a8 = eq
	goto bJ
bP:
	es = b8
	goto bQ
bK:
	kZ = base.B2i32(ca&255 != 45)
	if ca&255 != 45 {
		R = H
		Z = N
		eL = kZ
		I = h
		cg = iw
		ch = ix
		ci = et
		cj = a7
		ck = a8
		cl = em
		goto n
	}
	goto bL
bM:
	k0 = base.B2i32(ev != 45)
	if ev != 45 {
		R = H
		Z = N
		eL = k0
		I = h
		cg = iy
		ch = cc
		ci = Y
		cj = a7
		ck = a8
		cl = em
		goto n
	}
	goto bN
am:
	m.StepsLeft = b - 1
	k3 = Fn9161(m, cd, ce, cf)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		s = cd
		t = ce
		u = c
		v = eD
		w = cf
		x = eE
		y = eF
		z = eG
		A = eH
		B = eI
		C = d
		D = eJ
		E = 2
		goto a
	}
	eK = k3
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	L = d
	goto b
ap:
	cm = eL
	goto aq
ar:
	if cm != 0 {
		bk = R
		bl = Z
		cJ = cm
		J = I
		bm = cg
		cK = ch
		bn = ci
		bo = cj
		bp = ck
		cL = cl
		goto g
	}
	eM = 117
	eN = 25349576
	eO = I
	eP = R
	goto as
at:
	iC = eM
	eQ = eN
	eR = eO
	cn = eP
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	eS = base.I32_extend8_s(iC)
	eT = base.B2i32(uint32(ba-91) < 4294967270)
	if uint32(ba-91) < 4294967270 {
		goto bS
	}
	iD = ba | 32
bT:
	iE = base.B2i32(eS != iD)
	if iE == 0 {
		goto bU
	}
	cq = ba
	iI = eS
	e0 = eQ
	bc = eR
	bd = cn
bV:
	iJ = base.B2i32(cq == 95)
	if iJ == 0 {
		goto bW
	}
bX:
	cr = e0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = cr + 1
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	iK = e1 - 58
	if 4294967269 < uint32(e1&-33-91) {
		cr = aa
		goto x
	}
	if 4294967285 < uint32(iK) {
		cr = aa
		goto x
	}
	e2 = e1 & 255
	cs = base.B2i32(e2 == 95)
	if cs == 0 {
		goto bY
	}
bZ:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	iL = base.B2i32(be == 0)
	if be == 0 {
		e4 = iL
		e5 = be
		e6 = cs
		e7 = aa
		e8 = bc
		e9 = bd
		goto y
	}
	iM = 1
	iN = bd + iM
	e3 = bc - iM
	if e3 != 0 {
		iC = be
		eQ = aa
		eR = e3
		cn = iN
		goto bR
	}
	e4 = iL
	e5 = be
	e6 = cs
	e7 = aa
	e8 = e3
	e9 = iN
y:
	ld = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = R + I
	cu = Z - I
	fa = e4
	cv = ld | 64
	fb = e5
	fc = e6
	fd = e7
	fe = e8
	ff = e9
	fg = eT
	goto au
bS:
	iD = ba
	goto bT
bU:
	iF = eS
	iG = iE
	eU = eQ
	bb = eR
	eV = cn
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = base.B2i32(bb == 1)
	if bb == 1 {
		e4 = k9
		e5 = iF
		e6 = iG
		e7 = eU
		e8 = bb
		e9 = eV
		goto y
	}
	eW = 1
	iH = bb - eW
	eX = eV + eW
	co = int32(*(*int8)(unsafe.Add(a, uint32(eX))))
	eY = eU + eW
	cp = int32(*(*int8)(unsafe.Add(a, uint32(eY))))
	if uint32(co-91) < 4294967270 {
		goto b1
	}
	eZ = co | 32
b2:
	la = base.B2i32(cp == eZ)
	if cp == eZ {
		iF = cp
		iG = la
		eU = eY
		bb = iH
		eV = eX
		goto b0
	}
	cq = co
	iI = cp
	e0 = eY
	bc = iH
	bd = eX
	goto bV
b1:
	eZ = co
	goto b2
bW:
	lb = base.B2i32(cq&255 != 45)
	if cq&255 != 45 {
		S = R
		ab = Z
		fi = lb
		q = I
		cw = iI
		fj = iJ
		cx = e0
		cy = bc
		cz = bd
		fk = eT
		goto o
	}
	goto bX
bY:
	lc = base.B2i32(e2 != 45)
	if e2 != 45 {
		S = R
		ab = Z
		fi = lc
		q = I
		cw = iK
		fj = cs
		cx = aa
		cy = bc
		cz = bd
		fk = eT
		goto o
	}
	goto bZ
av:
	m.StepsLeft = b - 1
	lf = Fn9161(m, ct, cu, cv)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		s = ct
		t = cu
		u = c
		v = fa
		w = cv
		x = fb
		y = fc
		z = fd
		A = fe
		B = ff
		C = d
		D = fg
		E = 3
		goto a
	}
	fh = lf
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	L = d
	goto b
ay:
	fl = 6
	lj = base.B2i32(q == fl)
	if q == fl {
		au = S
		bq = ab
		i5 = lj
		i6 = q
		i7 = cw
		ad = fl
		i8 = cx
		i9 = cy
		ja = cz
		fO = 1
		goto aF
	}
	iO = 104
	fm = 25349552
	fn = q
	cA = S
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	fo = base.I32_extend8_s(iO)
	fp = base.B2i32(uint32(bf-91) < 4294967270)
	if uint32(bf-91) < 4294967270 {
		goto b4
	}
	iP = bf | 32
b5:
	iQ = base.B2i32(fo != iP)
	if iQ == 0 {
		goto b6
	}
	cD = bf
	iU = fo
	fw = fm
	bh = fn
	bi = cA
b7:
	iV = base.B2i32(cD == 95)
	if iV == 0 {
		goto b8
	}
b9:
	cE = fw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = cE + 1
	fx = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	iW = fx - 58
	if 4294967269 < uint32(fx&-33-91) {
		cE = ac
		goto z
	}
	if 4294967285 < uint32(iW) {
		cE = ac
		goto z
	}
	fy = fx & 255
	cF = base.B2i32(fy == 95)
	if cF == 0 {
		goto ca
	}
cb:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	iX = base.B2i32(bj == 0)
	if bj == 0 {
		fA = iX
		fB = bj
		fC = cF
		fD = ac
		fE = bh
		fF = bi
		goto A
	}
	iY = 1
	iZ = bi + iY
	fz = bh - iY
	if fz != 0 {
		iO = bj
		fm = ac
		fn = fz
		cA = iZ
		goto b3
	}
	fA = iX
	fB = bj
	fC = cF
	fD = ac
	fE = fz
	fF = iZ
A:
	lo = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = S + q
	cH = ab - q
	fG = fA
	cI = lo | 128
	fH = fB
	fI = fC
	fJ = fD
	fK = fE
	fL = fF
	fM = fp
	goto az
b4:
	iP = bf
	goto b5
b6:
	iR = fo
	iS = iQ
	fq = fm
	bg = fn
	fr = cA
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = base.B2i32(bg == 1)
	if bg == 1 {
		fA = lk
		fB = iR
		fC = iS
		fD = fq
		fE = bg
		fF = fr
		goto A
	}
	fs = 1
	iT = bg - fs
	ft = fr + fs
	cB = int32(*(*int8)(unsafe.Add(a, uint32(ft))))
	fu = fq + fs
	cC = int32(*(*int8)(unsafe.Add(a, uint32(fu))))
	if uint32(cB-91) < 4294967270 {
		goto cd
	}
	fv = cB | 32
ce:
	ll = base.B2i32(cC == fv)
	if cC == fv {
		iR = cC
		iS = ll
		fq = fu
		bg = iT
		fr = ft
		goto cc
	}
	cD = cB
	iU = cC
	fw = fu
	bh = iT
	bi = ft
	goto b7
cd:
	fv = cB
	goto ce
b8:
	lm = base.B2i32(cD&255 != 45)
	if cD&255 != 45 {
		bk = S
		bl = ab
		cJ = lm
		J = q
		bm = iU
		cK = iV
		bn = fw
		bo = bh
		bp = bi
		cL = fp
		goto g
	}
	goto b9
ca:
	ln = base.B2i32(fy != 45)
	if fy != 45 {
		bk = S
		bl = ab
		cJ = ln
		J = q
		bm = iW
		cK = cF
		bn = ac
		bo = bh
		bp = bi
		cL = fp
		goto g
	}
	goto cb
aA:
	m.StepsLeft = b - 1
	lq = Fn9161(m, cG, cH, cI)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		s = cG
		t = cH
		u = c
		v = fG
		w = cI
		x = fH
		y = fI
		z = fJ
		A = fK
		B = fL
		C = d
		D = fM
		E = 4
		goto a
	}
	fN = lq
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	L = d
	goto b
aD:
	i0 = base.B2i32(J < 7)
	i1 = base.B2i32(8 < J)
	if 8 < J {
		af = bk
		aw = bl
		jj = i1
		O = J
		gm = bm
		gn = J
		gp = bn
		gq = bo
		gr = bp
		gs = i0
		goto aP
	}
	i2 = i1
	i3 = J
	i4 = i0
	goto aE
aG:
	fP = 121
	fQ = 25349567
	fR = ad
	fS = au
	goto aH
aI:
	cM = fP
	fT = fQ
	fU = fR
	cN = fS
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	if uint32(br-91) < 4294967270 {
		goto cg
	}
	jb = br | 32
ch:
	if base.I32_extend8_s(cM) == jb {
		goto ci
	}
	bt = br
	f0 = fT
	bu = fU
	bv = cN
cj:
	if bt != 95 {
		goto ck
	}
cl:
	cP = f0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cP + 1
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	jf = f1 - 58
	if 4294967269 < uint32(f1&-33-91) {
		cP = ae
		goto B
	}
	if 4294967285 < uint32(jf) {
		cP = ae
		goto B
	}
	av = f1 & 255
	if av != 95 {
		goto cm
	}
cn:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cQ == 0 {
		f3 = av
		f4 = cQ
		f5 = ae
		f6 = bu
		f7 = bv
		goto C
	}
	jg = 1
	jh = bv + jg
	f2 = bu - jg
	if f2 != 0 {
		cM = cQ
		fT = ae
		fU = f2
		cN = jh
		goto cf
	}
	f3 = av
	f4 = cQ
	f5 = ae
	f6 = f2
	f7 = jh
C:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = au + ad
	cS = bq - ad
	f8 = f3
	cT = lz | 256
	f9 = f4
	ga = f5
	gb = f6
	gc = f7
	goto aJ
cg:
	jb = br
	goto ch
ci:
	jc = br
	fV = fT
	cO = fU
	fW = cN
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 1 {
		f3 = jc
		f4 = cM
		f5 = fV
		f6 = cO
		f7 = fW
		goto C
	}
	fX = 1
	jd = cO - fX
	fY = fW + fX
	bs = int32(*(*int8)(unsafe.Add(a, uint32(fY))))
	fZ = fV + fX
	lw = int32(*(*int8)(unsafe.Add(a, uint32(fZ))))
	if uint32(bs-91) < 4294967270 {
		goto cp
	}
	je = bs | 32
cq:
	if lw == je {
		jc = bs
		fV = fZ
		cO = jd
		fW = fY
		goto co
	}
	bt = bs
	f0 = fZ
	bu = jd
	bv = fY
	goto cj
cp:
	je = bs
	goto cq
ck:
	lx = base.B2i32(bt&255 != 45)
	if bt&255 != 45 {
		ge = au
		gf = bq
		gg = bt
		gh = lx
		gi = cM
		gj = f0
		gk = bu
		gl = bv
		goto p
	}
	goto cl
cm:
	ly = base.B2i32(av != 45)
	if av != 45 {
		ge = au
		gf = bq
		gg = av
		gh = ly
		gi = jf
		gj = ae
		gk = bu
		gl = bv
		goto p
	}
	goto cn
aK:
	m.StepsLeft = b - 1
	lB = Fn9161(m, cR, cS, cT)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		s = cR
		t = cS
		u = c
		v = f8
		w = cT
		x = f9
		y = ad
		z = ga
		A = gb
		B = gc
		C = d
		D = fO
		E = 5
		goto a
	}
	gd = lB
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	L = d
	goto b
aN:
	ji = gh
	goto aO
aQ:
	cU = jj
	goto aR
aS:
	if cU != 0 {
		c5 = af
		c6 = aw
		c7 = cU
		bB = O
		c8 = gm
		c9 = gn
		da = gp
		db = gq
		dc = gr
		goto h
	}
	cV = 115
	gt = 25349526
	gu = O
	cW = af
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	if uint32(bw-91) < 4294967270 {
		goto cs
	}
	jk = bw | 32
ct:
	jl = base.B2i32(base.I32_extend8_s(cV) != jk)
	if jl == 0 {
		goto cu
	}
	cY = bw
	gB = gt
	by = gu
	bz = cW
cv:
	jq = base.B2i32(cY == 95)
	if base.B2i32(jq == 0)&base.B2i32(cY&255 != 45) != 0 {
		c5 = af
		c6 = aw
		c7 = cY
		bB = O
		c8 = cV
		c9 = jq
		da = gB
		db = by
		dc = bz
		goto h
	}
	cZ = gB
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cZ + 1
	gC = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	jr = gC - 58
	if 4294967269 < uint32(gC&-33-91) {
		cZ = ag
		goto D
	}
	if 4294967285 < uint32(jr) {
		cZ = ag
		goto D
	}
	bA = gC & 255
	c0 = base.B2i32(bA == 95)
	if base.B2i32(c0 == 0)&base.B2i32(bA != 45) != 0 {
		c5 = af
		c6 = aw
		c7 = bA
		bB = O
		c8 = jr
		c9 = c0
		da = ag
		db = by
		dc = bz
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c1 == 0 {
		gE = bA
		gF = c1
		gG = c0
		gH = ag
		gI = by
		gJ = bz
		goto E
	}
	js = 1
	jt = bz + js
	gD = by - js
	if gD != 0 {
		cV = c1
		gt = ag
		gu = gD
		cW = jt
		goto cr
	}
	gE = bA
	gF = c1
	gG = c0
	gH = ag
	gI = gD
	gJ = jt
E:
	lI = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = af + O
	c3 = aw - O
	gK = gE
	c4 = lI | 512
	gL = gF
	gM = gG
	gN = gH
	gO = gI
	gP = gJ
	goto aT
cs:
	jk = bw
	goto ct
cu:
	jm = bw
	jn = jl
	gv = gt
	cX = gu
	gw = cW
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX == 1 {
		gE = jm
		gF = cV
		gG = jn
		gH = gv
		gI = cX
		gJ = gw
		goto E
	}
	gx = 1
	jo = cX - gx
	gy = gw + gx
	bx = int32(*(*int8)(unsafe.Add(a, uint32(gy))))
	gz = gv + gx
	jp = int32(*(*int8)(unsafe.Add(a, uint32(gz))))
	if uint32(bx-91) < 4294967270 {
		goto cx
	}
	gA = bx | 32
cy:
	lH = base.B2i32(jp == gA)
	if jp == gA {
		jm = bx
		jn = lH
		gv = gz
		cX = jo
		gw = gy
		goto cw
	}
	cY = bx
	gB = gz
	by = jo
	bz = gy
	goto cv
cx:
	gA = bx
	goto cy
aU:
	m.StepsLeft = b - 1
	lK = Fn9161(m, c2, c3, c4)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		s = c2
		t = c3
		u = c
		v = gK
		w = c4
		x = gL
		y = gM
		z = gN
		A = gO
		B = gP
		C = d
		D = gs
		E = 6
		goto a
	}
	gQ = lK
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ
	L = d
	goto b
aX:
	ju = c9
	goto aY
aZ:
	lP = 25349583
	if g == 0 {
		goto cz
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	gR = lP
	de = ah
	gS = g
	jv = lQ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	if uint32(df-91) < 4294967270 {
		goto cB
	}
	jw = df | 32
cC:
	if base.I32_extend8_s(jv) == jw {
		goto cD
	}
	jC = gR
	jD = de
	jE = gS
	gX = df
cE:
	if gX == 95 {
		goto F
	}
	if gX&255 == 45 {
		goto F
	}
	dj = 0
j:
	dk = base.B2i32(dj == 0)
	goto a0
cz:
	dj = 0
	goto j
cF:
	dj = gZ
	goto j
k:
	goto cF
cB:
	jw = df
	goto cC
cD:
	jx = gR
	jy = de
	gT = gS
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = 1
	if gT == jz {
		gZ = jz
		goto k
	}
	gU = 1
	jA = gT - gU
	gV = jx + gU
	lR = int32(*(*int8)(unsafe.Add(a, uint32(gV))))
	gW = jy + gU
	dg = int32(*(*int8)(unsafe.Add(a, uint32(gW))))
	if uint32(dg-91) < 4294967270 {
		goto cH
	}
	jB = dg | 32
cI:
	if lR == jB {
		jx = gV
		jy = gW
		gT = jA
		goto cG
	}
	jC = gV
	jD = gW
	jE = jA
	gX = dg
	goto cE
cH:
	jB = dg
	goto cI
F:
	dh = jC
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = dh + 1
	gY = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	if 4294967269 < uint32(gY&-33-91) {
		dh = di
		goto G
	}
	if 4294967285 < uint32(gY-58) {
		dh = di
		goto G
	}
	jF = gY & 255
	if jF == 95 {
		goto cJ
	}
	if jF != 45 {
		dj = 0
		goto j
	}
cJ:
	jG = 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if jH == 0 {
		gZ = jG
		goto k
	}
	jI = 1
	jJ = jE - jI
	if jJ != 0 {
		gR = di
		de = jD + jI
		gS = jJ
		jv = jH
		goto cA
	}
	gZ = jG
	goto k
a1:
	if dk != 0 {
		ai = ah
		aD = ax
		g1 = dk
		goto a6
	}
	lT = *(*int32)(unsafe.Add(a, uint32(j)))
	dl = ah + g
	dm = ax - g
	dn = lT | 1024
	goto a2
a3:
	m.StepsLeft = b - 1
	lV = Fn9161(m, dl, dm, dn)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		s = dl
		t = dm
		u = j
		v = ay
		w = dn
		x = az
		y = g
		z = aA
		A = aB
		B = aC
		C = r
		D = K
		E = 7
		goto a
	}
	g0 = lV
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	L = r
	goto b
a7:
	jK = 0
	if base.B2i32(g == jK)|base.B2i32(K == jK) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = ay
		aH = g1
		aI = az
		aJ = g
		aK = aA
		aL = aB
		aM = aC
		aN = P
		k = r
		aO = K
		goto e
	}
	do = 105
	g2 = 25349545
	g3 = g
	dp = ai
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	jL = bC | 32
	if uint32(bC-91) < 4294967270 {
		goto cL
	}
	jM = jL
cM:
	if base.I32_extend8_s(do) == jM {
		goto cN
	}
	dr = bC
	g9 = jL
	ha = g2
	bE = g3
	bF = dp
cO:
	if base.B2i32(dr != 95)&base.B2i32(dr&255 != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = dr
		aH = g9
		aI = do
		aJ = g
		aK = ha
		aL = bE
		aM = bF
		aN = P
		k = r
		aO = K
		goto e
	}
	ds = ha
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = ds + 1
	hb = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	jR = hb - 58
	if 4294967269 < uint32(hb&-33-91) {
		ds = aj
		goto H
	}
	if 4294967285 < uint32(jR) {
		ds = aj
		goto H
	}
	bG = hb & 255
	if base.B2i32(bG != 95)&base.B2i32(bG != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = bG
		aH = g9
		aI = jR
		aJ = g
		aK = aj
		aL = bE
		aM = bF
		aN = P
		k = r
		aO = K
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dt == 0 {
		hd = bG
		he = dt
		hf = aj
		hg = bE
		hh = bF
		goto I
	}
	jS = 1
	jT = bF + jS
	hc = bE - jS
	if hc != 0 {
		do = dt
		g2 = aj
		g3 = hc
		dp = jT
		goto cK
	}
	hd = bG
	he = dt
	hf = aj
	hg = hc
	hh = jT
I:
	l3 = *(*int32)(unsafe.Add(a, uint32(j)))
	du = ai + g
	dv = aD - g
	hi = hd
	dw = l3 | 2048
	hj = he
	hk = hf
	hl = hg
	hm = hh
	goto a8
cL:
	jM = bC
	goto cM
cN:
	jN = bC
	g4 = g2
	dq = g3
	g5 = dp
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 1 {
		hd = jN
		he = do
		hf = g4
		hg = dq
		hh = g5
		goto I
	}
	g6 = 1
	jO = dq - g6
	g7 = g5 + g6
	bD = int32(*(*int8)(unsafe.Add(a, uint32(g7))))
	jP = bD | 32
	g8 = g4 + g6
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(g8))))
	if uint32(bD-91) < 4294967270 {
		goto cQ
	}
	jQ = jP
cR:
	if lZ == jQ {
		jN = bD
		g4 = g8
		dq = jO
		g5 = g7
		goto cP
	}
	dr = bD
	g9 = jP
	ha = g8
	bE = jO
	bF = g7
	goto cO
cQ:
	jQ = bD
	goto cR
a9:
	m.StepsLeft = b - 1
	l5 = Fn9161(m, du, dv, dw)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		s = du
		t = dv
		u = j
		v = hi
		w = dw
		x = hj
		y = g
		z = hk
		A = hl
		B = hm
		C = r
		D = K
		E = 8
		goto a
	}
	hn = l5
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(j))) = hn
	L = r
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ak
	dx = k + 16
	goto bd
be:
	dy = 0
	ma = m.G1
	if ma == 2 {
		goto cS
	}
	bI = 25349641
	aP = dx
	jU = dy
	jV = dy
	ho = dy
cT:
	mk = m.G1
	if mk == 2 {
		goto cU
	}
	dz = dy
cV:
	mr = m.G1
	if mr == 0 {
		goto cW
	}
	hp = jU
	T = jV
cX:
	mv = m.G1
	if mv == 0 {
		goto cY
	}
	dA = hp
cZ:
	mw = m.G1
	jX = 0
	if base.B2i32(mw == jX)|base.B2i32(dz == jX) != 0 {
		goto c0
	}
	dB = dA
c1:
	mz = m.G1
	if mz == 0 {
		goto c2
	}
	dC = ho
c3:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(dz == 1) != 0 {
		goto c4
	}
	hq = aP
c5:
	mE = m.G1
	if mE == 0 {
		goto c6
	}
	hr = bI
	hs = hq
	ht = dB
c7:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(dz == 2) != 0 {
		goto c8
	}
J:
	mK = m.G1
	if mK == 0 {
		goto c9
	}
K:
	mU = m.G1
	if mU == 1 {
		s = dx
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 9
		goto a
	}
	goto bf
cS:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 20
	me = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(bH)))
	mg = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	mj = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bI = mf
	aP = mj
	jU = mg
	jV = mh
	ho = mi
	goto cT
l:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = hy
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hu
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = hx
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 20
	goto K
cU:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	dz = mq
	goto cV
cW:
	ms = m.G0
	jW = ms - 16
	m.G0 = jW
	m.StepsLeft = b - 1
	mt = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	hp = base.B2i32(mu == 2)
	T = jW
	goto cX
cY:
	if hp != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aP
	dA = T + 8
	goto cZ
c0:
	m.StepsLeft = b - 1
	mx = Fn11179(m, dA)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		hu = bI
		hv = aP
		hw = dA
		hx = ho
		hy = 0
		goto l
	}
	dB = mx
	goto c1
c2:
	mA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = mA
	goto c3
c4:
	m.StepsLeft = b - 1
	mC = Fn5107(m, 0, dB, dC, bI, aP)
	a = m.M
	b = m.StepsLeft
	jY = 1
	mD = m.G1
	if mD == jY {
		hu = bI
		hv = aP
		hw = dB
		hx = dC
		hy = jY
		goto l
	}
	hq = mC
	goto c5
c6:
	mF = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hq
	mG = *(*int32)(unsafe.Add(a, _consts[69]))
	hr = mF
	hs = mG
	ht = T + 12
	goto c7
c8:
	jZ = 1
	m.StepsLeft = b - 1
	mI = Fn11034(m, hr, hs, jZ, ht)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == jZ {
		hu = hr
		hv = hs
		hw = ht
		hx = dC
		hy = 2
		goto l
	}
	goto J
c9:
	m.G0 = T + 16
	goto K
bg:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 27873568
	*(*int32)(unsafe.Add(a, uint32(k))) = 66
	goto bh
bi:
	dD = 0
	mX = m.G1
	if mX == 2 {
		goto da
	}
	bL = 25348266
	aQ = k
	j0 = dD
	j1 = dD
	hz = dD
db:
	m7 = m.G1
	if m7 == 2 {
		goto dc
	}
	dE = dD
dd:
	ne = m.G1
	if ne == 0 {
		goto de
	}
	hA = j0
	U = j1
df:
	ni = m.G1
	if ni == 0 {
		goto dg
	}
	dF = hA
dh:
	nj = m.G1
	j3 = 0
	if base.B2i32(nj == j3)|base.B2i32(dE == j3) != 0 {
		goto di
	}
	dG = dF
dj:
	nm = m.G1
	if nm == 0 {
		goto dk
	}
	dH = hz
dl:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(dE == 1) != 0 {
		goto dm
	}
	hB = aQ
dn:
	nr = m.G1
	if nr == 0 {
		goto do
	}
	hC = bL
	hD = hB
	hE = dG
dp:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(dE == 2) != 0 {
		goto dq
	}
L:
	nx = m.G1
	if nx == 0 {
		goto dr
	}
M:
	nH = m.G1
	if nH == 1 {
		s = dx
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 10
		goto a
	}
	goto bj
da:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 20
	m1 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = m2
	aQ = m6
	j0 = m3
	j1 = m4
	hz = m5
	goto db
m:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = hJ
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = hF
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = hH
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = hI
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 20
	goto M
dc:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	dE = nd
	goto dd
de:
	nf = m.G0
	j2 = nf - 16
	m.G0 = j2
	m.StepsLeft = b - 1
	ng = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	hA = base.B2i32(nh == 2)
	U = j2
	goto df
dg:
	if hA != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aQ
	dF = U + 8
	goto dh
di:
	m.StepsLeft = b - 1
	nk = Fn11179(m, dF)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		hF = bL
		hG = aQ
		hH = dF
		hI = hz
		hJ = 0
		goto m
	}
	dG = nk
	goto dj
dk:
	nn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dH = nn
	goto dl
dm:
	m.StepsLeft = b - 1
	np = Fn5107(m, 0, dG, dH, bL, aQ)
	a = m.M
	b = m.StepsLeft
	j4 = 1
	nq = m.G1
	if nq == j4 {
		hF = bL
		hG = aQ
		hH = dG
		hI = dH
		hJ = j4
		goto m
	}
	hB = np
	goto dn
do:
	ns = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = hB
	nt = *(*int32)(unsafe.Add(a, _consts[69]))
	hC = ns
	hD = nt
	hE = U + 12
	goto dp
dq:
	j5 = 1
	m.StepsLeft = b - 1
	nv = Fn11034(m, hC, hD, j5, hE)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == j5 {
		hF = hC
		hG = hD
		hH = hE
		hI = dH
		hJ = 2
		goto m
	}
	goto L
dr:
	m.G0 = U + 16
	goto M
bk:
	m.G0 = L + 32
	goto bl
}
func Fn9345(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, jA, jB, jC, jD, jE, e, jF, jG, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, I, b1, fE int32
	var aB, fF, an, ao, ap, br, fG, di, aC, aq, ar, as, at, au, av, aw int32
	var ax, fH, ay, j1, j2, j3, j4, j5, j6, j7, ae, j8, fI, dj, fJ, bs int32
	var b2, j9, fK, dk, ka, fL, fM, b3, aI, f, af, kb, fN, kc, kd, J int32
	var ke, aZ, kf, kg, kh, ki, kj, a0, kk, kl, km, kn, ko, kp, ac, fO int32
	var fP, b4, dl, b5, kq, kr, ks, kt, ku, kv, kw, dm, kx, dn, ky, fQ int32
	var fR, b6, do, kz, dp, dq, dr, fS, kA, bt, b7, b8, b9, ca, kB, fT int32
	var kC, kD, ds, kE, dt, du, dv, dw, dx, kF, kG, fU, kH, fV, cb, kI int32
	var fW, fX, fY, fZ, f0, f1, kJ, kK, kL, kM, kN, kO, a1, kP, kQ, kR int32
	var f2, f3, kS, f4, kT, f5, aJ, dy, kU, bu, cc, aD, kV, cd, a2, kW int32
	var bv, kX, kY, kZ, k0, k1, aK, k2, k3, k4, k5, k6, k7, k8, dz, bw int32
	var dA, f6, f7, ce, cf, k9, la, lb, lc, ld, le, lf, cg, lg, lh, f8 int32
	var ch, ci, li, lj, cj, lk, f9, ga, ll, lm, bx, ln, gb, ck, lo, gc int32
	var lp, gd, lq, aL, lr, ge, ls, gf, dB, dC, lt, lu, lv, dD, lw, dE int32
	var dF, dG, dH, dI, lx, ly, lz, lA, lB, lC, aM, lD, lE, lF, gg, lG int32
	var cl, lH, by, lI, bz, lJ, lK, lL, lM, lN, aN, lO, lP, lQ, lR, lS int32
	var lT, lU, dJ, bA, dK, gh, gi, cm, cn, lV, lW, lX, lY, lZ, l1, l2 int32
	var co, l3, l4, gj, cp, cq, l5, l6, cr, l7, gk, gl, l8, l9, bB, ma int32
	var gm, cs, mb, gn, mc, gp, md, aO, me, gq, mf, gr, dL, dM, mg, mh int32
	var mi, dN, mj, dO, dP, dQ, dR, dS, mk, ml, mm, mn, mo, mp, aP, mq int32
	var mr, ms, gs, mt, dT, mu, dU, dV, dW, mv, gt, mw, mx, my, mz, mA int32
	var gu, mB, mC, dX, gv, mD, mE, mF, mG, mH, mI, mJ, gw, mK, mL, ct int32
	var mM, dY, dZ, mN, gx, mO, mP, mQ, mR, mS, mT, mU, mV, gy, mW, mX int32
	var mY, mZ, m0, aE, cu, d0, d1, m1, bC, gz, cv, d2, gA, gB, gC, gD int32
	var gE, gF, gG, c, ad, ag, m2, d3, gH, cw, al, am, gI, gJ, d4, cx int32
	var gK, d5, gL, gM, gN, d6, d7, gO, gP, d8, d9, ea, eb, ec, gQ, ed int32
	var gR, gS, gT, gU, gV, gW, aQ, aR, gX, aS, gY, gZ, ee, ef, eg, eh int32
	var ei, ej, ek, g0, cy, el, m3, g1, m4, m5, g2, cz, cA, ah, aT, m6 int32
	var em, g3, m7, g4, g5, g6, a3, bD, g7, g8, a4, a5, a6, aU, g9, az int32
	var m8, m9, na, ha, hb, hc, cB, a7, aF, nb, nc, nd, en, ne, a8, nf int32
	var ng, nh, ni, cC, nj, nk, eo, ep, eq, hd, er, es, et, ai, eu, a9 int32
	var ev, he, ew, ex, hf, ba, hg, nl, cD, hh, nm, nn, no, cE, ey, ez int32
	var hi, np, hj, hk, aG, cF, cG, eA, hl, eB, eC, eD, eE, eF, aj, eG int32
	var aV, eH, hm, hn, cH, eI, ho, hp, hq, bb, hr, nq, cI, hs, nr, ns int32
	var nt, cJ, eJ, eK, ht, nu, hu, eL, aW, bE, bF, bG, bH, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, bI, cK, bJ, bK, bL, bM, bN, nv, cL, hE int32
	var hF, hG, cM, hH, cN, cO, cP, cQ, cR, cS, cT, cU, nw, hI, hJ, nx int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, ny, h7, i, eM, bc, bd, g, be, bf int32
	var bg, U, O, K, L, N, bh, bi, cV, bO, bj, bk, V, bl, Q, W int32
	var nz, nA, bm, nB, h8, nC, nD, X, nE, h9, nF, nG, nH, nI, nJ, nK int32
	var nL, ia, nM, nN, nO, nP, nQ, nR, nS, ib, nT, nU, cW, nV, ic, nW int32
	var nX, eN, nY, nZ, n0, n1, n2, n3, id, n4, n5, n6, n7, n8, ie, n9 int32
	var ab, oa, cX, ob, eO, ig, ih, ii, ij, ik, Y, R, Z, il, im, eP int32
	var in, eQ, eR, H, io, oc, od, oe, ip, iq, of, ir, eS, eT, is, eU int32
	var eV, eW, ak, eX, bn, eY, it, eZ, cY, iu, iv, e0, iw, bo, ix, og int32
	var cZ, iy, oh, oi, oj, e1, iz, iA, e2, iB, ok, iC, e3, bP, c0, c1 int32
	var c2, iD, e4, S, c3, P, aA, bp, T, iE, ol, om, e5, on, oo, op int32
	var oq, or, e6, os, ot, ou, bQ, iF, iG, ov, ow, ox, oy, oz, oA, oB int32
	var iH, oC, iI, oD, c4, c5, oE, iJ, e7, oF, oG, aX, oH, e8, iK, oI int32
	var iL, iM, oJ, oK, oL, oM, oN, oO, e9, oP, oQ, oR, iN, oS, iO, c6 int32
	var oT, oU, oV, bR, oW, oX, bS, iP, oY, fa, oZ, o0, o1, o2, o3, bT int32
	var o4, o5, o6, o7, o8, fb, fc, c7, iQ, iR, o9, pa, pb, pc, pd, pe int32
	var pf, iS, pg, ph, fd, iT, pi, pj, pk, fe, ff, pl, iU, pm, pn, iV int32
	var po, pp, pq, pr, ps, pt, pu, bU, pv, pw, px, iW, py, aa, pz, iX int32
	var pA, iY, pB, iZ, c8, bV, pC, pD, pE, c9, pF, pG, i0, i1, fg, aH int32
	var da, pH, db, fh, fi, pI, pJ, pK, i2, pL, i3, pM, i4, pN, bW, bq int32
	var pO, i5, pP, pQ, pR, i6, bX, pS, pT, fj, pU, pV, pW, pX, pY, fk int32
	var pZ, p0, p1, bY, i7, i8, p2, p3, p4, p5, p6, p7, p8, i9, p9, ja int32
	var qa, dc, dd, qb, jb, fl, qc, qd, aY, qe, fm, jc, qf, jd, je, qg int32
	var qh, qi, qj, qk, ql, fn, qm, qn, qo, jf, qp, jg, jh, bZ, qq, qr int32
	var qs, qt, qu, qv, b0, fo, de, df, dg, qw, qx, qy, qz, dh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, qA, fp, qB, fq int32
	var jw, qC, jx, qD, fr, qE, fs, jy, qF, jz, qG, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, qH, qI, qJ, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var qK, qL, qM, qN, qO, qP, h, qQ, qR, qS int32
	_, _, _ = qr, qu, qx
	d = 0
	jA = m.G1
	if jA == 2 {
		goto y
	}
	I = l0
	b1 = d
	fE = d
	aB = d
	fF = d
	an = d
	ao = d
	ap = d
	br = d
	fG = d
	di = d
	aC = d
	aq = d
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
	ax = d
	fH = d
	ay = d
z:
	j1 = m.G1
	if j1 == 2 {
		goto A
	}
	ae = d
B:
	j8 = m.G1
	if j8 == 0 {
		goto C
	}
	b3 = fE
	aI = fF
	f = fG
	af = fH
D:
	kb = m.G1
	fN = 0
	if base.B2i32(kb == fN)|base.B2i32(ae == fN) != 0 {
		goto E
	}
	J = di
F:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(ae == 1) != 0 {
		goto G
	}
	f4 = b3
H:
	kT = m.G1
	if kT == 0 {
		goto I
	}
	aJ = b1
	dy = f4
J:
	kU = m.G1
	if kU == 0 {
		goto K
	}
	cc = dy
	aD = br
L:
	kV = m.G1
	if kV == 0 {
		goto M
	}
	cd = cc
	a2 = aI
N:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(ae == 2) != 0 {
		goto O
	}
	cl = aC
P:
	lH = m.G1
	if lH != 0 {
		goto Q
	}
	by = f + 24
R:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(ae == 3) != 0 {
		goto S
	}
	dT = a2
T:
	mu = m.G1
	if mu == 0 {
		gF = aJ
		gG = by
		c = dT
		ad = aD
		ag = cl
		goto U
	}
	dU = by
	dV = dT
	dW = cl
V:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(ae == 4) != 0 {
		goto W
	}
X:
	m0 = m.G1
	if m0 == 0 {
		goto Y
	}
	aE = dU
	cu = dV
	d0 = aD
	d1 = dW
j:
	m1 = m.G1
	if m1 == 0 {
		goto Z
	}
	gB = aJ
	gC = cu
	gD = d0
	gE = d1
aa:
	gF = gB
	gG = aE
	c = gC
	ad = gD
	ag = gE
U:
	m2 = m.G1
	if m2 == 0 {
		goto ab
	}
	gR = gF
	gS = gG
	gT = aB
	gU = an
	gV = ao
	gW = ap
	aQ = as
	aR = av
	gX = aw
	aS = ay
ac:
	gY = gR
	gZ = gS
	ee = gT
	ef = gU
	eg = gV
	eh = gW
	ei = aq
	ej = ar
	ek = at
	g0 = au
	cy = gX
	el = ax
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = m.G1
	if m3 == 0 {
		goto ae
	}
	cz = gY
	cA = gZ
	ah = g0
	aT = cy
af:
	m6 = m.G1
	if m6 == 0 {
		goto ag
	}
	g4 = cz
	g5 = cA
	g6 = ej
	a3 = ek
	bD = el
ah:
	g7 = g4
	g8 = g5
	a4 = ee
	a5 = ef
	a6 = eg
	aU = eh
	g9 = ei
	az = g6
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = m.G1
	if m8 == 0 {
		goto aj
	}
	cB = g7
	a7 = g8
	aF = g9
ak:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(ae == 5) != 0 {
		goto al
	}
	en = cB
am:
	ne = m.G1
	if ne != 0 {
		goto an
	}
	a8 = base.B2i32(en&-3 == 0)
ao:
	nf = m.G1
	if nf == 0 {
		goto ap
	}
aq:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(ae == 6) != 0 {
		goto ar
	}
	cC = a7
as:
	nj = m.G1
	if nj == 0 {
		goto at
	}
	hx = a8
	hy = cC
	hz = a4
	hA = a5
	hB = a6
	hC = aU
	hD = aF
au:
	bI = hx
	cK = hy
	bJ = hz
	bK = hA
	bL = hB
	bM = hC
	bN = hD
c:
	nv = m.G1
	if nv == 0 {
		goto av
	}
	hF = cK
	hG = az
aw:
	cM = bI
	hH = hF
	cN = bJ
	cO = bK
	cP = bL
	cQ = bM
	cR = bN
	cS = hG
	cT = a3
	cU = bD
ax:
	nw = m.G1
	if nw == 0 {
		goto ay
	}
	hJ = hH
az:
	nx = m.G1
	if nx == 0 {
		goto aA
	}
	hK = I
	hL = cM
	hM = hJ
	hN = cN
	hO = c
	hP = cO
	hQ = cP
	hR = cQ
	hS = ae
	hT = ad
	hU = f
	hV = J
	hW = ag
	hX = cR
	hY = cS
	hZ = aQ
	h0 = cT
	h1 = ah
	h2 = aR
	h3 = aT
	h4 = cU
	h5 = af
	h6 = aS
aB:
	ny = m.G1
	if ny != 0 {
		goto aC
	}
	h7 = 0
aD:
	i = hK
	eM = hL
	bc = h7
	bd = hN
	g = hO
	be = hP
	bf = hQ
	bg = hR
	U = hS
	O = hT
	K = hU
	L = hV
	N = hW
	bh = hX
	bi = hY
	cV = hZ
	bO = h0
	bj = h1
	bk = h2
	V = h3
	bl = h4
	Q = h5
	W = h6
k:
	nz = m.G1
	if nz == 0 {
		goto aE
	}
	bm = eM
aF:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(U == 7) != 0 {
		goto aG
	}
	X = cV
aH:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(U == 8) != 0 {
		goto aI
	}
	ab = bO
aJ:
	oa = m.G1
	if oa != 0 {
		goto aK
	}
	cX = base.B2i32(bc == 0)
aL:
	ob = m.G1
	if ob == 0 {
		goto aM
	}
	ii = bm
	ij = cX
	ik = bh
	Y = bj
	R = bk
	Z = bl
aN:
	il = ii
	im = ij
	eP = bd
	in = be
	eQ = bf
	eR = bg
	H = ik
	io = bi
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = m.G1
	if oc == 0 {
		goto aP
	}
	e4 = il
	S = im
	c3 = eP
	P = in
	aA = eQ
	bp = eR
	T = io
aQ:
	iE = 1
	ol = m.G1
	if ol|P == 0 {
		c6 = S<<(uint(iE)%32) | iE
		goto aR
	}
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(U == 9) != 0 {
		goto aS
	}
	iO = e4
aT:
	c6 = iO
aR:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(U == 10) != 0 {
		goto aU
	}
	bR = c6
aV:
	oW = m.G1
	oX = m.G1
	if oX != 0 {
		goto aW
	}
	bS = base.B2i32(bR != 2)
aX:
	if bS != 0 {
		goto aY
	}
	iP = 1
aZ:
	if iP != 0 {
		goto a0
	}
	b0 = bR
	fo = S
	de = bS
	df = aA
	dg = bp
a1:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(U == 18) != 0 {
		goto a2
	}
a3:
	qz = m.G1
	if qz == 0 {
		goto a4
	}
	jj = fo
	jk = H
a5:
	jl = b0
	jm = jj
	jn = de
	jo = P
	jp = df
	jq = dg
	jr = jk
	js = T
	jt = Y
	ju = R
	jv = Z
a6:
	qA = m.G1
	if qA == 0 {
		goto a7
	}
	ft = jl
	fu = jm
	fv = jn
	fw = jo
	fx = jp
	fy = jq
	fz = jr
	fA = js
	fB = jt
	fC = ju
	fD = jv
l:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(U == 19) != 0 {
		goto a8
	}
a9:
	qJ = m.G1
	if qJ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 88
	jE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(e)))
	jG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	jN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	jO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	jP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	jR = *(*int32)(unsafe.Add(a, uint32(e)+56))
	jS = *(*int32)(unsafe.Add(a, uint32(e)+60))
	jT = *(*int32)(unsafe.Add(a, uint32(e)+64))
	jU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	jV = *(*int32)(unsafe.Add(a, uint32(e)+72))
	jW = *(*int32)(unsafe.Add(a, uint32(e)+76))
	jX = *(*int32)(unsafe.Add(a, uint32(e)+80))
	jY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = jF
	b1 = j0
	fE = jZ
	aB = jG
	fF = jH
	an = jI
	ao = jJ
	ap = jK
	br = jL
	fG = jM
	di = jN
	aC = jO
	aq = jP
	ar = jQ
	as = jS
	at = jU
	au = jT
	av = jR
	aw = jV
	ax = jW
	fH = jX
	ay = jY
	goto z
a:
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = G
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 4
	qP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = F
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 88
	m.StepsLeft = b
	return 0
A:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	ae = j7
	goto B
C:
	fI = m.G0
	dj = fI - 32
	m.G0 = dj
	if I == 0 {
		goto m
	}
	if I&3 != 0 {
		goto m
	}
	bs = I + 4
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if b2 == 0 {
		goto bb
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if j9&8220 != 0 {
		goto bc
	}
	fL = b2
bd:
	fM = fL
be:
	b3 = fI
	aI = dj
	f = dj
	af = fM
	goto D
m:
	switch I {
	case 0:
		bs = 28518452
		goto b
	default:
	case 2:
		goto bf
	case 6:
		goto bg
	}
	if I&1 != 0 {
		goto bh
	}
	fJ = 28520028
bi:
	bs = fJ
	goto b
bg:
	bs = 28518448
	goto b
bf:
	bs = 28518444
	goto b
bh:
	fJ = 28518380
	goto bi
bb:
	fM = 0
	goto be
bc:
	fK = b2
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(fK+20)))
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	if ka&8220 != 0 {
		fK = dk
		goto bj
	}
	fL = dk
	goto bd
E:
	m.StepsLeft = b - 1
	kc = Fn9268(m, I)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		j = I
		k = b1
		l = b3
		n = aB
		o = aI
		p = an
		q = ao
		r = ap
		s = br
		t = f
		u = di
		v = aC
		w = aq
		x = ar
		y = as
		z = at
		A = au
		B = av
		C = aw
		D = ax
		E = af
		F = ay
		G = 0
		goto a
	}
	J = kc
	goto F
G:
	aZ = 0
	kf = m.G1
	if kf == 2 {
		goto bk
	}
	ac = J
	fO = aZ
	fP = aZ
	b4 = aZ
	dl = aZ
	b5 = aZ
bl:
	kq = m.G1
	if kq == 2 {
		goto bm
	}
	dm = aZ
bn:
	kx = m.G1
	if kx != 0 {
		goto bo
	}
	dn = base.B2i32(ac == 0)
bp:
	ky = m.G1
	if ky == 0 {
		goto bq
	}
	b6 = dn
	do = fP
br:
	kz = m.G1
	if kz == 0 {
		goto bs
	}
	bt = b6
	b7 = do
	b8 = b4
	b9 = dl
	ca = b5
bt:
	kB = m.G1
	fT = 0
	if base.B2i32(kB == fT)|base.B2i32(dm == fT) != 0 {
		goto bu
	}
	ds = b7
bv:
	kE = m.G1
	if kE == 0 {
		goto bw
	}
bx:
	dt = bt
	du = ds
	dv = b8
	dw = b9
	dx = ca
n:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(dm == 1) != 0 {
		goto by
	}
	fV = ac
bz:
	cb = fV
d:
	kI = m.G1
	if kI == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f3 = 1
	kS = m.G1
	if kS == f3 {
		j = I
		k = b1
		l = b3
		n = aB
		o = aI
		p = an
		q = ao
		r = ap
		s = br
		t = f
		u = J
		v = aC
		w = aq
		x = ar
		y = as
		z = at
		A = au
		B = av
		C = aw
		D = ax
		E = af
		F = ay
		G = f3
		goto a
	}
	f4 = f2
	goto H
bk:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 24
	kj = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(a0)))
	kl = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	km = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	kn = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	ko = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ac = kk
	fO = kp
	fP = ko
	b4 = kl
	dl = km
	b5 = kn
	goto bl
p:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = f1
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ac
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = f0
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 24
	f2 = 0
	goto o
bm:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	dm = kw
	goto bn
bo:
	dn = fO
	goto bp
bq:
	if dn != 0 {
		cb = ac
		goto d
	}
	if ac&3 != 0 {
		cb = ac
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	fR = fQ & 2048
	if fR != 0 {
		cb = ac
		goto d
	}
	b6 = fQ & 16789504
	do = fR
	goto br
bs:
	if b6 != 0 {
		dt = b6
		du = do
		dv = b4
		dw = dl
		dx = b5
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	dq = ac + 16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr <= dp {
		dt = dp
		du = dr
		dv = b4
		dw = dq
		dx = b5
		goto n
	}
	fS = ac + 20
	kA = *(*int32)(unsafe.Add(a, uint32(fS)))
	bt = dp
	b7 = dr
	b8 = kA
	b9 = dq
	ca = fS
	goto bt
bu:
	m.StepsLeft = b - 1
	kC = Fn5861(m, b8, bt, 4, b7)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		fW = bt
		fX = b7
		fY = b8
		fZ = b9
		f0 = ca
		f1 = 0
		goto p
	}
	ds = kC
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b9))) = bt
	*(*int32)(unsafe.Add(a, uint32(ca))) = ds
	goto bx
by:
	m.StepsLeft = b - 1
	kG = Fn7679(m, ac)
	a = m.M
	b = m.StepsLeft
	fU = 1
	kH = m.G1
	if kH == fU {
		fW = dt
		fX = du
		fY = dv
		fZ = dw
		f0 = dx
		f1 = fU
		goto p
	}
	fV = kG
	goto bz
bA:
	f2 = cb
	goto o
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	aJ = base.B2i32(f5&8192 == 0)
	dy = f5
	goto J
K:
	if aJ == 0 {
		goto bB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if uint32(bu) < 256 {
		goto bC
	}
	cc = base.B2i32(1073741824 <= uint32(bu))
	aD = bu
	goto L
bB:
	aE = int32(uint32(dy)>>15) & 127
	cu = aI
	d0 = br
	d1 = aC
	goto j
bC:
	aE = bu
	cu = aI
	d0 = bu
	d1 = aC
	goto j
M:
	if cc != 0 {
		dU = cc
		dV = aI
		dW = aC
		goto V
	}
	cd = f + 28
	a2 = aD << 2
	goto N
O:
	bv = 0
	kX = m.G1
	if kX == 2 {
		goto bD
	}
	dz = cd
	bw = a2
	dA = 1
	f6 = bv
	f7 = bv
	ce = bv
	cf = bv
bE:
	k9 = m.G1
	if k9 == 2 {
		goto bF
	}
	cg = bv
bG:
	lg = m.G1
	if lg == 0 {
		goto bH
	}
	ch = f6
	ci = f7
bI:
	li = m.G1
	if li == 0 {
		goto bJ
	}
	cj = dz
bK:
	lk = m.G1
	f9 = 0
	if base.B2i32(lk == f9)|base.B2i32(cg == f9) != 0 {
		goto bL
	}
bM:
	lm = m.G1
	if lm == 0 {
		goto bN
	}
	bx = cj
bO:
	ln = m.G1
	if ln == 0 {
		goto bP
	}
	ck = ch
bQ:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(cg == 1) != 0 {
		goto bR
	}
	aL = ck
bS:
	lr = m.G1
	if lr == 0 {
		goto bT
	}
	dB = ce
	dC = cf
bU:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(cg == 2) != 0 {
		goto bV
	}
	dD = bx
bW:
	lw = m.G1
	if lw == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lG = m.G1
	if lG == 1 {
		j = I
		k = aJ
		l = cd
		n = aB
		o = a2
		p = an
		q = ao
		r = ap
		s = aD
		t = f
		u = J
		v = aC
		w = aq
		x = ar
		y = as
		z = at
		A = au
		B = av
		C = aw
		D = ax
		E = af
		F = ay
		G = 2
		goto a
	}
	cl = gg
	goto P
bD:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 28
	k1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	k3 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	k7 = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	k8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dz = k2
	bw = k8
	dA = k3
	f6 = k4
	f7 = k5
	ce = k6
	cf = k7
	goto bE
e:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = dI
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = dE
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = dG
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = dH
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 28
	gg = 0
	goto q
bF:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	cg = lf
	goto bG
bH:
	lh = m.G0
	f8 = lh - 16
	m.G0 = f8
	ch = base.B2i32(0 <= bw)
	ci = f8
	goto bI
bJ:
	if ch != 0 {
		bx = dz
		goto bO
	}
	lj = *(*int32)(unsafe.Add(a, _consts[22]))
	cj = lj
	goto bK
bL:
	ga = 0
	m.StepsLeft = b - 1
	Fn5099(m, cj, 25357498, ga)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		dE = cj
		dF = ch
		dG = ce
		dH = cf
		dI = ga
		goto e
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	gb = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = gb
	ck = gb
	goto bQ
bR:
	gc = 0
	m.StepsLeft = b - 1
	lp = Fn5661(m, ck, gc, 32794, 1610612736, gc, 16)
	a = m.M
	b = m.StepsLeft
	gd = 1
	lq = m.G1
	if lq == gd {
		dE = bx
		dF = ck
		dG = ce
		dH = cf
		dI = gd
		goto e
	}
	aL = lp
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5671(m, aL)
	a = m.M
	b = m.StepsLeft
	ge = aL + 12
	ls = 0
	*(*uint8)(unsafe.Add(a, uint32(ge))) = uint8(ls)
	gf = aL + 4
	*(*int64)(unsafe.Add(a, uint32(gf))) = 0
	*(*int32)(unsafe.Add(a, uint32(bx))) = aL
	dB = ge
	dC = gf
	goto bU
bV:
	m.StepsLeft = b - 1
	lu = Fn5838(m, bw)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		dE = bx
		dF = aL
		dG = dB
		dH = dC
		dI = 2
		goto e
	}
	dD = lu
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = bw
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(dA)
	m.G0 = ci + 16
	gg = dD
	goto q
Q:
	by = cd
	goto R
S:
	bz = 0
	lJ = m.G1
	if lJ == 2 {
		goto bY
	}
	dJ = by
	bA = a2
	dK = 1
	gh = bz
	gi = bz
	cm = bz
	cn = bz
bZ:
	lV = m.G1
	if lV == 2 {
		goto b0
	}
	co = bz
b1:
	l3 = m.G1
	if l3 == 0 {
		goto b2
	}
	cp = gh
	cq = gi
b3:
	l5 = m.G1
	if l5 == 0 {
		goto b4
	}
	cr = dJ
b5:
	l7 = m.G1
	gk = 0
	if base.B2i32(l7 == gk)|base.B2i32(co == gk) != 0 {
		goto b6
	}
b7:
	l9 = m.G1
	if l9 == 0 {
		goto b8
	}
	bB = cr
b9:
	ma = m.G1
	if ma == 0 {
		goto ca
	}
	cs = cp
cb:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(co == 1) != 0 {
		goto cc
	}
	aO = cs
cd:
	me = m.G1
	if me == 0 {
		goto ce
	}
	dL = cm
	dM = cn
cf:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(co == 2) != 0 {
		goto cg
	}
	dN = bB
ch:
	mj = m.G1
	if mj == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mt = m.G1
	if mt == 1 {
		j = I
		k = aJ
		l = by
		n = aB
		o = a2
		p = an
		q = ao
		r = ap
		s = aD
		t = f
		u = J
		v = cl
		w = aq
		x = ar
		y = as
		z = at
		A = au
		B = av
		C = aw
		D = ax
		E = af
		F = ay
		G = 3
		goto a
	}
	dT = gs
	goto T
bY:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 28
	lN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(aN)))
	lP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	lU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dJ = lO
	bA = lU
	dK = lP
	gh = lQ
	gi = lR
	cm = lS
	cn = lT
	goto bZ
f:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = dS
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = dQ
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = dR
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 28
	gs = 0
	goto r
b0:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = l2
	goto b1
b2:
	l4 = m.G0
	gj = l4 - 16
	m.G0 = gj
	cp = base.B2i32(0 <= bA)
	cq = gj
	goto b3
b4:
	if cp != 0 {
		bB = dJ
		goto b9
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[22]))
	cr = l6
	goto b5
b6:
	gl = 0
	m.StepsLeft = b - 1
	Fn5099(m, cr, 25357498, gl)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		dO = cr
		dP = cp
		dQ = cm
		dR = cn
		dS = gl
		goto f
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	gm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = gm
	cs = gm
	goto cb
cc:
	gn = 0
	m.StepsLeft = b - 1
	mc = Fn5661(m, cs, gn, 32794, 1610612736, gn, 16)
	a = m.M
	b = m.StepsLeft
	gp = 1
	md = m.G1
	if md == gp {
		dO = bB
		dP = cs
		dQ = cm
		dR = cn
		dS = gp
		goto f
	}
	aO = mc
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn5671(m, aO)
	a = m.M
	b = m.StepsLeft
	gq = aO + 12
	mf = 0
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(mf)
	gr = aO + 4
	*(*int64)(unsafe.Add(a, uint32(gr))) = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = aO
	dL = gq
	dM = gr
	goto cf
cg:
	m.StepsLeft = b - 1
	mh = Fn5838(m, bA)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		dO = bB
		dP = aO
		dQ = dL
		dR = dM
		dS = 2
		goto f
	}
	dN = mh
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = bA
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(dK)
	m.G0 = cq + 16
	gs = dN
	goto r
W:
	gt = 0
	mw = m.G1
	if mw == 2 {
		goto cj
	}
	dX = aD
	gv = gt
ck:
	mD = m.G1
	if mD == 2 {
		goto cl
	}
	gw = gt
cm:
	mK = m.G1
	if mK == 0 {
		goto cn
	}
	dY = dX
	dZ = gv
co:
	mN = m.G1
	gx = 0
	if base.B2i32(mN == gx)|base.B2i32(gw == gx) != 0 {
		goto cp
	}
cq:
	mP = m.G1
	if mP == 0 {
		goto cr
	}
cs:
	mZ = m.G1
	if mZ == 1 {
		j = I
		k = aJ
		l = dU
		n = aB
		o = dV
		p = an
		q = ao
		r = ap
		s = aD
		t = f
		u = J
		v = dW
		w = aq
		x = ar
		y = as
		z = at
		A = au
		B = av
		C = aw
		D = ax
		E = af
		F = ay
		G = 4
		goto a
	}
	goto X
cj:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 8
	mA = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(gu)))
	mC = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	dX = mB
	gv = mC
	goto ck
ct:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = 0
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 4
	mV = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = dY
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = dZ
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 8
	goto cs
cl:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	gw = mJ
	goto cm
cn:
	mL = m.G0
	ct = mL - 16
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct))) = dX
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = 4
	mM = *(*int32)(unsafe.Add(a, _consts[22]))
	dY = mM
	dZ = ct
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5099(m, dY, 25350671, dZ)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		goto ct
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bC
	gz = (aE<<2 + 15) & -16
	cv = cu - gz
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bC
	d2 = cv - gz
	m.G0 = d2
	gA = base.B2i32(aE == bC)
	if aE == bC {
		hK = I
		hL = gA
		hM = aE
		hN = aB
		hO = d2
		hP = an
		hQ = ao
		hR = ap
		hS = ae
		hT = bC
		hU = f
		hV = J
		hW = cv
		hX = aq
		hY = ar
		hZ = as
		h0 = at
		h1 = au
		h2 = av
		h3 = aw
		h4 = ax
		h5 = af
		h6 = ay
		goto aB
	}
	gB = gA
	gC = d2
	gD = aE
	gE = cv
	goto aa
ab:
	d3 = ad & 7
	gH = 0
	if 8 <= uint32(ad) {
		goto cu
	}
	d5 = gH
	gL = an
	gM = ao
	gN = ap
cv:
	d6 = c + d5<<2
	d7 = d5
	gO = d3
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	gP = 1
	d8 = gO - gP
	if d8 != 0 {
		d6 = d6 + 4
		d7 = d7 + gP
		gO = d8
		goto cw
	}
	d9 = d8
	ea = gL
	eb = gM
	ec = gN
cx:
	gQ = 1
	ed = base.B2i32(2 <= uint32(ad))
	if ed == 0 {
		goto cy
	}
	gR = ed
	gS = gQ
	gT = d9
	gU = ea
	gV = eb
	gW = ec
	aQ = J + 20
	aR = J + 12
	gX = 0
	aS = ad - 2
	goto ac
cu:
	cw = ad & -8
	al = c
	am = gH
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	*(*int32)(unsafe.Add(a, uint32(al+28))) = am + 7
	*(*int32)(unsafe.Add(a, uint32(al+24))) = am + 6
	*(*int32)(unsafe.Add(a, uint32(al+20))) = am + 5
	gI = 4
	*(*int32)(unsafe.Add(a, uint32(al+16))) = am + gI
	*(*int32)(unsafe.Add(a, uint32(al+12))) = am + 3
	gJ = 8
	*(*int32)(unsafe.Add(a, uint32(al+gJ))) = am + 2
	d4 = am + 1
	*(*int32)(unsafe.Add(a, uint32(al+gI))) = d4
	cx = am + gJ
	gK = base.B2i32(cw != cx)
	if cw != cx {
		al = al + 32
		am = cx
		goto cz
	}
	if d3 == 0 {
		d9 = d3
		ea = cw
		eb = d4
		ec = gK
		goto cx
	}
	d5 = cx
	gL = cw
	gM = d4
	gN = gK
	goto cv
cy:
	i = I
	eM = ed
	bc = gQ
	bd = d9
	g = c
	be = ea
	bf = eb
	bg = ec
	U = ae
	O = 1
	K = f
	L = J
	N = ag
	bh = aq
	bi = ar
	cV = as
	bO = at
	bj = au
	bk = av
	V = aw
	bl = ax
	Q = af
	W = ay
	goto k
ae:
	g1 = cy + 1
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if m4&32 != 0 {
		goto cA
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g2 = m5
cB:
	cz = base.B2i32(ad <= g1)
	cA = g2
	ah = cy
	aT = g1
	goto af
cA:
	g2 = aR
	goto cB
ag:
	if cz != 0 {
		cM = cz
		hH = cA
		cN = ee
		cO = ef
		cP = eg
		cQ = eh
		cR = ei
		cS = ej
		cT = ek
		cU = el
		goto ax
	}
	em = ah << 2
	g3 = cA + em
	m7 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = em
	g5 = g3
	g6 = aT
	a3 = m7
	bD = em + c
	goto ah
aj:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if m9&32 != 0 {
		goto cC
	}
	na = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ha = na
cD:
	hb = az << 2
	hc = *(*int32)(unsafe.Add(a, uint32(ha+hb)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = hc
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a3
	cB = f + 16
	a7 = hc
	aF = hb
	goto ak
cC:
	ha = aR
	goto cD
al:
	m.StepsLeft = b - 1
	nc = Fn11116(m, 2, cB)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		j = I
		k = cB
		l = a7
		n = a4
		o = c
		p = a5
		q = a6
		r = aU
		s = ad
		t = f
		u = J
		v = ag
		w = aF
		x = az
		y = aQ
		z = a3
		A = ah
		B = aR
		C = aT
		D = bD
		E = af
		F = aS
		G = 5
		goto a
	}
	en = nc
	goto am
an:
	a8 = en
	goto ao
ap:
	if a8 != 0 {
		bI = a8
		cK = a7
		bJ = a4
		bK = a5
		bL = a6
		bM = aU
		bN = aF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	goto aq
ar:
	m.StepsLeft = b - 1
	nh = Fn11116(m, 2, f)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		j = I
		k = a8
		l = a7
		n = a4
		o = c
		p = a5
		q = a6
		r = aU
		s = ad
		t = f
		u = J
		v = ag
		w = aF
		x = az
		y = aQ
		z = a3
		A = ah
		B = aR
		C = aT
		D = bD
		E = af
		F = aS
		G = 6
		goto a
	}
	cC = nh
	goto as
at:
	nk = base.B2i32(cC&-3 == 0)
	if cC&-3 == 0 {
		bI = a8
		cK = nk
		bJ = a4
		bK = a5
		bL = a6
		bM = aU
		bN = aF
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ah == eo {
		aG = ah
		cF = eo
		cG = aU
		goto g
	}
	eq = ag
	er = ah
	et = -1
	eu = eo
	ev = 1
	ep = eq
	hd = er
	es = et
	ai = eu
	a9 = ev
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = hd
	he = 1
	ew = es + he
	ex = *(*int32)(unsafe.Add(a, uint32(c+ai<<2)))
	if ai != ex {
		eq = ep + 4
		er = ai
		et = ew
		eu = ex
		ev = a9 + he
		ep = eq
		hd = er
		es = et
		ai = eu
		a9 = ev
		goto cE
	}
	if 2147483646 < uint32(ew) {
		aG = ai
		cF = ex
		cG = a9
		goto g
	}
	hf = 0
	if 3 <= uint32(ew) {
		goto cF
	}
	ey = hf
cG:
	ez = ag + ey<<2
	hi = a9 & 3
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(ez)))
	hj = c + np<<2
	*(*int32)(unsafe.Add(a, uint32(hj))) = ai
	hk = hi - 1
	if hk != 0 {
		ez = ez + 4
		hi = hk
		goto cH
	}
	aG = ai
	cF = ey
	cG = hj
g:
	eA = *(*int32)(unsafe.Add(a, uint32(c+aF)))
	if az == eA {
		aW = az
		bE = cF
		bF = eA
		bG = cG
		bH = aF
		goto h
	}
	eB = az
	eD = ag
	eF = -1
	eG = eA
	eH = 1
	hl = eB
	eC = eD
	eE = eF
	aj = eG
	aV = eH
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = hl
	hm = 1
	hn = aV + hm
	cH = eE + hm
	eI = *(*int32)(unsafe.Add(a, uint32(c+aj<<2)))
	if aj != eI {
		eB = aj
		eD = eC + 4
		eF = cH
		eG = eI
		eH = hn
		hl = eB
		eC = eD
		eE = eF
		aj = eG
		aV = eH
		goto cI
	}
	if 2147483646 < uint32(cH) {
		aW = aj
		bE = cH
		bF = eI
		bG = hn
		bH = aV
		goto h
	}
	ho = 0
	if 3 <= uint32(cH) {
		goto cJ
	}
	eJ = ho
cK:
	eK = ag + eJ<<2
	ht = aV & 3
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = *(*int32)(unsafe.Add(a, uint32(eK)))
	hu = c + nu<<2
	*(*int32)(unsafe.Add(a, uint32(hu))) = aj
	eL = ht - 1
	if eL != 0 {
		eK = eK + 4
		ht = eL
		goto cL
	}
	aW = aj
	bE = eL
	bF = eJ
	bG = hu
	bH = aV
h:
	hv = base.B2i32(aW == aG)
	if aW == aG {
		bI = aW
		cK = aG
		bJ = hv
		bK = bE
		bL = bF
		bM = bG
		bN = bH
		goto c
	}
	hw = c + aW<<2
	*(*int32)(unsafe.Add(a, uint32(hw))) = aG
	hx = hw
	hy = aG
	hz = hv
	hA = bE
	hB = bF
	hC = bG
	hD = bH
	goto au
cF:
	ba = ag
	hg = hf
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = *(*int32)(unsafe.Add(a, uint32(ba)))
	cD = 2
	*(*int32)(unsafe.Add(a, uint32(c+nl<<(uint(cD)%32)))) = ai
	hh = 4
	nm = *(*int32)(unsafe.Add(a, uint32(ba+hh)))
	*(*int32)(unsafe.Add(a, uint32(c+nm<<(uint(cD)%32)))) = ai
	nn = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	*(*int32)(unsafe.Add(a, uint32(c+nn<<(uint(cD)%32)))) = ai
	no = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	*(*int32)(unsafe.Add(a, uint32(c+no<<(uint(cD)%32)))) = ai
	cE = hg + hh
	if cE != a9&-4 {
		ba = ba + 16
		hg = cE
		goto cM
	}
	if (es+2)&3 == 0 {
		aG = ai
		cF = cE
		cG = a9
		goto g
	}
	ey = cE
	goto cG
cJ:
	hp = (eE + 2) & 3
	hq = aV & -4
	bb = ag
	hr = ho
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bb)))
	cI = 2
	*(*int32)(unsafe.Add(a, uint32(c+nq<<(uint(cI)%32)))) = aj
	hs = 4
	nr = *(*int32)(unsafe.Add(a, uint32(bb+hs)))
	*(*int32)(unsafe.Add(a, uint32(c+nr<<(uint(cI)%32)))) = aj
	ns = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	*(*int32)(unsafe.Add(a, uint32(c+ns<<(uint(cI)%32)))) = aj
	nt = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	*(*int32)(unsafe.Add(a, uint32(c+nt<<(uint(cI)%32)))) = aj
	cJ = hr + hs
	if cJ != hq {
		bb = bb + 16
		hr = cJ
		goto cN
	}
	if hp == 0 {
		aW = aj
		bE = hq
		bF = cJ
		bG = hp
		bH = aV
		goto h
	}
	eJ = cJ
	goto cK
av:
	cL = az + 1
	hE = base.B2i32(cL != ad)
	if cL != ad {
		g7 = bI
		g8 = hE
		a4 = bJ
		a5 = bK
		a6 = bL
		aU = bM
		g9 = bN
		az = cL
		goto ai
	}
	hF = hE
	hG = cL
	goto aw
ay:
	hI = base.B2i32(ah != aS)
	if ah != aS {
		gY = cM
		gZ = hI
		ee = cN
		ef = cO
		eg = cP
		eh = cQ
		ei = cR
		ej = cS
		ek = cT
		g0 = ah
		cy = aT
		el = cU
		goto ad
	}
	hJ = hI
	goto az
aA:
	i = I
	eM = cM
	bc = 1
	bd = cN
	g = c
	be = cO
	bf = cP
	bg = cQ
	U = ae
	O = ad
	K = f
	L = J
	N = ag
	bh = cR
	bi = cS
	cV = aQ
	bO = cT
	bj = ah
	bk = aR
	V = aT
	bl = cU
	Q = af
	W = aS
	goto k
aC:
	h7 = hM
	goto aD
aE:
	nA = *(*int32)(unsafe.Add(a, _consts[79]))
	bm = nA
	goto aF
aG:
	h8 = 0
	m.StepsLeft = b - 1
	nC = Fn9288(m, h8, h8, bm)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		j = i
		k = bm
		l = bc
		n = bd
		o = g
		p = be
		q = bf
		r = bg
		s = O
		t = K
		u = L
		v = N
		w = bh
		x = bi
		y = cV
		z = bO
		A = bj
		B = bk
		C = V
		D = bl
		E = Q
		F = W
		G = 7
		goto a
	}
	X = nC
	goto aH
aI:
	h9 = 0
	nF = m.G1
	if nF == 2 {
		goto cO
	}
	ia = h9
cP:
	nM = m.G1
	if nM == 2 {
		goto cQ
	}
	ib = h9
cR:
	nT = m.G1
	if nT == 0 {
		goto cS
	}
	cW = ia
cT:
	nV = m.G1
	ic = 0
	if base.B2i32(nV == ic)|base.B2i32(ib == ic) != 0 {
		goto cU
	}
	eN = cW
cV:
	nY = m.G1
	if nY == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n9 = m.G1
	if n9 == 1 {
		j = i
		k = bm
		l = bc
		n = bd
		o = g
		p = be
		q = bf
		r = bg
		s = O
		t = K
		u = L
		v = N
		w = bh
		x = bi
		y = X
		z = bO
		A = bj
		B = bk
		C = V
		D = bl
		E = Q
		F = W
		G = 8
		goto a
	}
	ab = ie
	goto aJ
cO:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	ia = nL
	goto cP
cX:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = 0
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	id = 4
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + id
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = cW
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + id
	ie = 0
	goto s
cQ:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	ib = nS
	goto cR
cS:
	nU = *(*int32)(unsafe.Add(a, _consts[80]))
	cW = nU
	goto cT
cU:
	m.StepsLeft = b - 1
	nW = Fn5665(m, cW, 8, 40)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		goto cX
	}
	eN = nW
	goto cV
cW:
	*(*int64)(unsafe.Add(a, uint32(eN+12))) = 2
	ie = eN
	goto s
aK:
	cX = bc
	goto aL
aM:
	if cX != 0 {
		jl = bm
		jm = cX
		jn = bd
		jo = be
		jp = bf
		jq = bg
		jr = bh
		js = bi
		jt = bj
		ju = bk
		jv = bl
		goto a6
	}
	eO = 0
	ig = base.B2i32(i&3 != eO)
	ih = base.B2i32(i == eO)
	ii = ig
	ij = ih
	ik = eO
	Y = L + 12
	R = i + 20
	Z = ig | ih
	goto aN
aP:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if od&32 != 0 {
		goto cY
	}
	oe = *(*int32)(unsafe.Add(a, uint32(L+20)))
	ip = oe
cZ:
	iq = H << 2
	of = *(*int32)(unsafe.Add(a, uint32(ip+iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+g)))
	if H == ir {
		bP = H
		c0 = eP
		c1 = eQ
		c2 = eR
		goto i
	}
	eT = N
	eU = H
	eW = -1
	eX = ir
	eY = 1
	eS = eT
	is = eU
	eV = eW
	ak = eX
	bn = eY
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = is
	it = 1
	eZ = bn + it
	cY = eV + it
	iu = *(*int32)(unsafe.Add(a, uint32(g+ak<<2)))
	if ak != iu {
		eT = eS + 4
		eU = ak
		eW = cY
		eX = iu
		eY = eZ
		eS = eT
		is = eU
		eV = eW
		ak = eX
		bn = eY
		goto c0
	}
	if 2147483646 < uint32(cY) {
		bP = ak
		c0 = cY
		c1 = eZ
		c2 = bn
		goto i
	}
	iv = 0
	if 3 <= uint32(cY) {
		goto c1
	}
	iz = iv
	iA = eZ
c2:
	e2 = N + iz<<2
	iB = bn & 3
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = *(*int32)(unsafe.Add(a, uint32(e2)))
	iC = g + ok<<2
	*(*int32)(unsafe.Add(a, uint32(iC))) = ak
	e3 = iB - 1
	if e3 != 0 {
		e2 = e2 + 4
		iB = e3
		goto c3
	}
	bP = ak
	c0 = e3
	c1 = iA
	c2 = iC
i:
	iD = bP + 1073741824
	e4 = iD
	S = bP
	c3 = c0
	P = base.B2i32(iD < 0)
	aA = c1
	bp = c2
	T = of
	goto aQ
cY:
	ip = Y
	goto cZ
c1:
	e0 = (eV + 2) & 3
	iw = bn & -4
	bo = N
	ix = iv
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = *(*int32)(unsafe.Add(a, uint32(bo)))
	cZ = 2
	*(*int32)(unsafe.Add(a, uint32(g+og<<(uint(cZ)%32)))) = ak
	iy = 4
	oh = *(*int32)(unsafe.Add(a, uint32(bo+iy)))
	*(*int32)(unsafe.Add(a, uint32(g+oh<<(uint(cZ)%32)))) = ak
	oi = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	*(*int32)(unsafe.Add(a, uint32(g+oi<<(uint(cZ)%32)))) = ak
	oj = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	*(*int32)(unsafe.Add(a, uint32(g+oj<<(uint(cZ)%32)))) = ak
	e1 = ix + iy
	if e1 != iw {
		bo = bo + 16
		ix = e1
		goto c4
	}
	if e0 == 0 {
		bP = ak
		c0 = iw
		c1 = e0
		c2 = bn
		goto i
	}
	iz = e1
	iA = e0
	goto c2
aS:
	e5 = 0
	on = m.G1
	if on == 2 {
		goto c5
	}
	bQ = S
	iF = e5
	iG = e5
c6:
	ov = m.G1
	if ov == 2 {
		goto c7
	}
	iH = e5
c8:
	oC = m.G1
	if oC == 0 {
		goto c9
	}
	c4 = iF
	c5 = iG
da:
	oE = m.G1
	iJ = 0
	if base.B2i32(oE == iJ)|base.B2i32(iH == iJ) != 0 {
		goto db
	}
	aX = c4
dc:
	oH = m.G1
	if oH == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oS = m.G1
	if oS == 1 {
		j = i
		k = e4
		l = S
		n = c3
		o = g
		p = P
		q = aA
		r = bp
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 9
		goto a
	}
	iO = iN
	goto aT
c5:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 12
	or = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(or)))
	os = *(*int32)(unsafe.Add(a, uint32(e6)))
	ot = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	bQ = os
	iF = ot
	iG = ou
	goto c6
de:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = 0
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bQ
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = c5
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 12
	iN = 0
	goto t
c7:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 4
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	iH = oB
	goto c8
c9:
	iI = bQ >> 31
	oD = *(*int32)(unsafe.Add(a, _consts[3]))
	c4 = oD
	c5 = iI ^ bQ - iI
	goto da
db:
	e7 = 1
	m.StepsLeft = b - 1
	oF = Fn4236(m, c4, e7, e7)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == e7 {
		goto de
	}
	aX = oF
	goto dc
dd:
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if e8&16384 != 0 {
		goto df
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = c5
	iL = e8
	iM = 1
dg:
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = iM
	if bQ < 0 {
		goto dh
	}
di:
	iN = aX
	goto t
df:
	iK = e8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aX))) = iK
	iL = iK
	iM = c5
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(aX))) = iL & -8193
	goto di
aU:
	m.StepsLeft = b - 1
	oU = Fn6051(m, ab, c6)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		j = i
		k = c6
		l = S
		n = c3
		o = g
		p = P
		q = aA
		r = bp
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 10
		goto a
	}
	bR = oU
	goto aV
aW:
	bS = c3
	goto aX
aY:
	iP = oW
	goto aZ
a0:
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(U == 11) != 0 {
		goto dj
	}
	aa = bR
dk:
	pz = m.G1
	if pz == 0 {
		goto dl
	}
	c8 = bS
	bV = bp
dm:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(U == 12) != 0 {
		goto dn
	}
	c9 = c8
do:
	pF = m.G1
	if pF == 0 {
		goto dp
	}
	fg = c9
	aH = aA
	da = bV
dq:
	pH = m.G1
	if pH == 0 {
		goto dr
	}
	fi = fg
ds:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(U == 13) != 0 {
		goto dt
	}
du:
	pK = m.G1
	if pK == 0 {
		goto dv
	}
	i2 = fi
dw:
	pL = m.G1
	if pL == 0 {
		goto dx
	}
	bW = i2
	bq = da
dy:
	pO = m.G1
	if bW != 0 {
		goto dz
	}
	i5 = 1
dA:
	if i5 != 0 {
		goto dB
	}
	bX = bW
dC:
	pS = m.G1
	if pS|P != 0 {
		goto dD
	}
	jh = 1
	bZ = S<<(uint(jh)%32) | jh
dE:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(U == 16) != 0 {
		goto dF
	}
dG:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(U == 17) != 0 {
		goto dH
	}
dI:
	b0 = aa
	fo = bZ
	de = bX
	df = aH
	dg = bq
	goto a1
dj:
	fa = 0
	oZ = m.G1
	if oZ == 2 {
		goto dJ
	}
	fb = Q
	fc = 24
	c7 = 27874220
	iQ = fa
	iR = fa
dK:
	o9 = m.G1
	if o9 == 2 {
		goto dL
	}
	iS = fa
dM:
	pg = m.G1
	if pg == 0 {
		goto dN
	}
	fe = iQ
	ff = iR
dO:
	pl = m.G1
	iU = 0
	if base.B2i32(pl == iU)|base.B2i32(iS == iU) != 0 {
		goto dP
	}
	iV = c7
dQ:
	po = m.G1
	if po == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	py = m.G1
	if py == 1 {
		j = i
		k = bR
		l = S
		n = bS
		o = g
		p = P
		q = aA
		r = bp
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 11
		goto a
	}
	aa = iW
	goto dk
dJ:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 20
	o3 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(o3)))
	o4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	o5 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	o7 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	fb = o4
	fc = o5
	c7 = o6
	iQ = o8
	iR = o7
	goto dK
dS:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = 0
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fb
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = fe
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 20
	iW = 0
	goto u
dL:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 4
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	iS = pf
	goto dM
dN:
	ph = m.G0
	fd = ph - 16
	m.G0 = fd
	m.StepsLeft = b - 1
	iT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = iT
	pi = *(*int32)(unsafe.Add(a, uint32(iT+28)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi+12)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj+328)))
	fe = pk
	ff = fd
	goto dO
dP:
	m.StepsLeft = b - 1
	pm = Fn5676(m, fe, fb, fc, c7)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == 1 {
		goto dS
	}
	iV = pm
	goto dQ
dR:
	m.G0 = ff + 16
	iW = iV
	goto u
dl:
	iX = aa + 20
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	iY = pA & 1
	if iY != 0 {
		goto dT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = pB
dU:
	c8 = iZ
	bV = iY
	goto dm
dT:
	iZ = iX
	goto dU
dn:
	m.StepsLeft = b - 1
	pD = Fn9503(m, c8, 27874292, 0)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		j = i
		k = aa
		l = S
		n = c8
		o = g
		p = P
		q = aA
		r = bV
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 12
		goto a
	}
	c9 = pD
	goto do
dp:
	if Z != 0 {
		ft = aa
		fu = S
		fv = c9
		fw = P
		fx = aA
		fy = bV
		fz = H
		fA = T
		fB = Y
		fC = R
		fD = Z
		goto l
	}
	pG = *(*int32)(unsafe.Add(a, uint32(i)))
	if pG&31 != 12 {
		ft = aa
		fu = S
		fv = c9
		fw = P
		fx = aA
		fy = bV
		fz = H
		fA = T
		fB = Y
		fC = R
		fD = Z
		goto l
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	i1 = i0 & -2
	fg = i1
	aH = i0
	da = i1
	goto dq
dr:
	db = fg
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db == 27874220 {
		i2 = db
		goto dw
	}
	fh = *(*int32)(unsafe.Add(a, uint32(db+52)))
	if fh != 0 {
		db = fh
		goto dV
	}
	fi = fh
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn5139(m, da, 27874220)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		j = i
		k = aa
		l = S
		n = fi
		o = g
		p = P
		q = aH
		r = da
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 13
		goto a
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	i3 = aH & 1
	if i3 != 0 {
		goto dW
	}
	pM = *(*int32)(unsafe.Add(a, uint32(R)))
	i4 = pM
dX:
	pN = *(*int32)(unsafe.Add(a, uint32(i4+8)))
	bW = base.B2i32(pN != 27874284)
	bq = i3
	goto dy
dW:
	i4 = R
	goto dX
dz:
	i5 = pO
	goto dA
dB:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(U == 14) != 0 {
		goto dY
	}
	i6 = bW
dZ:
	bX = i6
	goto dC
dY:
	m.StepsLeft = b - 1
	pQ = Fn9300(m, aa)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		j = i
		k = aa
		l = S
		n = bW
		o = g
		p = P
		q = aH
		r = bq
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 14
		goto a
	}
	i6 = pQ
	goto dZ
dD:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(U == 15) != 0 {
		goto d0
	}
	jg = S
d1:
	bZ = jg
	goto dE
d0:
	fj = 0
	pU = m.G1
	if pU == 2 {
		goto d2
	}
	bY = S
	i7 = fj
	i8 = fj
d3:
	p2 = m.G1
	if p2 == 2 {
		goto d4
	}
	i9 = fj
d5:
	p9 = m.G1
	if p9 == 0 {
		goto d6
	}
	dc = i7
	dd = i8
d7:
	qb = m.G1
	jb = 0
	if base.B2i32(qb == jb)|base.B2i32(i9 == jb) != 0 {
		goto d8
	}
	aY = dc
d9:
	qe = m.G1
	if qe == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	qp = m.G1
	if qp == 1 {
		j = i
		k = aa
		l = S
		n = bX
		o = g
		p = P
		q = aH
		r = bq
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 15
		goto a
	}
	jg = jf
	goto d1
d2:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 12
	pY = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(pY)))
	pZ = *(*int32)(unsafe.Add(a, uint32(fk)))
	p0 = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	bY = pZ
	i7 = p0
	i8 = p1
	goto d3
eb:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = 0
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bY
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = dd
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 12
	jf = 0
	goto v
d4:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	i9 = p8
	goto d5
d6:
	ja = bY >> 31
	qa = *(*int32)(unsafe.Add(a, _consts[3]))
	dc = qa
	dd = ja ^ bY - ja
	goto d7
d8:
	fl = 1
	m.StepsLeft = b - 1
	qc = Fn4236(m, dc, fl, fl)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == fl {
		goto eb
	}
	aY = qc
	goto d9
ea:
	fm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fm&16384 != 0 {
		goto ec
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = dd
	jd = fm
	je = 1
ed:
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = je
	if bY < 0 {
		goto ee
	}
ef:
	jf = aY
	goto v
ec:
	jc = fm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aY))) = jc
	jd = jc
	je = dd
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(aY))) = jd & -8193
	goto ef
dF:
	m.StepsLeft = b - 1
	qr = Fn6067(m, ab, bZ, aa)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		j = i
		k = aa
		l = bZ
		n = bX
		o = g
		p = P
		q = aH
		r = bq
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 16
		goto a
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	qu = Fn9297(m, X, aa)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		j = i
		k = aa
		l = bZ
		n = bX
		o = g
		p = P
		q = aH
		r = bq
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 17
		goto a
	}
	goto dI
a2:
	m.StepsLeft = b - 1
	qx = Fn9297(m, b0, T)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		j = i
		k = b0
		l = fo
		n = de
		o = g
		p = P
		q = df
		r = dg
		s = O
		t = K
		u = L
		v = N
		w = H
		x = T
		y = X
		z = ab
		A = Y
		B = R
		C = V
		D = Z
		E = Q
		F = W
		G = 18
		goto a
	}
	goto a3
a4:
	dh = H + 1
	ji = base.B2i32(dh != O)
	if dh != O {
		il = b0
		im = ji
		eP = de
		in = P
		eQ = df
		eR = dg
		H = dh
		io = T
		goto aO
	}
	jj = ji
	jk = dh
	goto a5
a7:
	fp = K + 28
	qB = *(*int32)(unsafe.Add(a, uint32(fp)))
	if qB == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(fp))) = jw
	if fq == jw {
		goto w
	}
	qC = *(*int32)(unsafe.Add(a, uint32(fq+8)))
	jx = fq + 4
	qD = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int64)(unsafe.Add(a, uint32(jx))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, qD, qC)
	a = m.M
	b = m.StepsLeft
w:
	fr = K + 24
	qE = *(*int32)(unsafe.Add(a, uint32(fr)))
	if qE == 0 {
		goto x
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(fr))) = jy
	if fs == jy {
		goto x
	}
	qF = *(*int32)(unsafe.Add(a, uint32(fs+8)))
	jz = fs + 4
	qG = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int64)(unsafe.Add(a, uint32(jz))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, qG, qF)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = K + 32
	m.StepsLeft = b
	return X
a8:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25185429)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		j = i
		k = ft
		l = fu
		n = fv
		o = g
		p = fw
		q = fx
		r = fy
		s = O
		t = K
		u = L
		v = N
		w = fz
		x = fA
		y = X
		z = ab
		A = fB
		B = fC
		C = V
		D = fD
		E = Q
		F = W
		G = 19
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, hw, hx, hy, hz, hA, Z, hB, hC, hD, hE, hF, hG, hH, hI, f int32
	var e, d8, d9, ea, eb, ec, ed, hJ, hK, hL, hM, hN, hO, hP, h, hQ int32
	var hR, T, ee, hS, hT, cI, br, bs, d, a4, g, u, hU, ef, hV, hW int32
	var hX, a5, bt, hY, hZ, eg, h0, cJ, h1, h2, bu, bv, h3, h4, h5, h6 int32
	var h7, h8, bw, h9, ia, ib, ic, bx, cK, cL, cM, id, ie, ig, ih, ii int32
	var ij, ik, il, eh, ei, im, in, ej, io, ip, iq, ir, is, it, iu, by int32
	var iv, iw, ix, ek, iy, E, iz, a6, iA, bz, iB, el, iC, em, a7, N int32
	var iD, en, bA, iE, eo, iF, iG, iH, iI, iJ, cN, iK, iL, iM, aB, cO int32
	var ep, iN, iO, iP, iQ, iR, iS, iT, cP, iU, iV, bB, bC, bD, iW, eq int32
	var er, iX, iY, bE, iZ, i0, i1, es, i2, i3, cQ, i4, et, i5, i6, eu int32
	var ev, i7, i8, i9, ja, jb, jc, cR, jd, je, jf, ew, jg, bF, jh, ji int32
	var jj, jk, jl, jm, jn, jo, bG, jp, jq, jr, js, jt, ju, jv, jw, ex int32
	var ey, ez, jx, jy, eA, jz, jA, jB, jC, jD, jE, eB, jF, jG, jH, jI int32
	var jJ, eC, jK, F, jL, jM, eD, eE, jN, eF, eG, eH, bH, jO, cS, bI int32
	var cT, eI, eJ, aJ, aK, aa, jP, cU, jQ, jR, jS, jT, jU, bJ, jV, jW int32
	var jX, jY, bK, cV, cW, cX, jZ, j0, j1, j2, j3, j4, j5, j6, eK, eL int32
	var j7, j8, eM, j9, ka, kb, kc, kd, ke, kf, bL, kg, kh, ki, eN, kj int32
	var bM, kk, kl, km, kn, ko, kp, kq, kr, bN, ks, kt, ku, kv, kw, kx int32
	var ky, kz, eO, eP, eQ, kA, kB, eR, kC, kD, kE, kF, kG, kH, eS, kI int32
	var kJ, kK, kL, kM, eT, kN, O, kO, kP, eU, kQ, kR, ao, eV, eW, a8 int32
	var cY, kS, eX, eY, kT, eZ, a9, ba, kU, kV, kW, e0, kX, bO, kY, e1 int32
	var e2, cZ, kZ, e3, k0, k1, k2, k3, k4, c0, k5, e4, k6, k7, k8, k9 int32
	var la, lb, lc, e5, ld, e6, le, bP, lf, e7, e8, lg, lh, ab, li, e9 int32
	var fa, fb, lj, fc, lk, ll, lm, ln, lo, lp, lq, c1, lr, ls, lt, c2 int32
	var lu, c3, lv, fd, lw, fe, aC, lx, bQ, ly, c4, ff, bR, bS, fg, fh int32
	var fi, fj, fk, c5, c6, c7, lz, c8, lA, lB, lC, lD, lE, bT, lF, lG int32
	var lH, lI, P, ap, fl, fm, lJ, lK, lL, lM, lN, lO, lP, bb, lQ, lR int32
	var c9, bU, bV, lS, fn, fo, fp, da, lT, fq, lU, lV, db, lW, U, bW int32
	var lX, bc, lY, lZ, bX, l2, dc, l3, l4, dd, l5, aD, l6, l7, l8, de int32
	var l9, ma, mb, fr, df, mc, bY, bZ, b0, b1, md, me, mf, mg, mh, mi int32
	var b2, mj, mk, ml, fs, mm, ft, fu, V, bd, Q, mn, dg, mo, mp, fv int32
	var mq, mr, C, fw, fx, ms, fy, fz, fA, dh, G, mt, di, mu, mv, mw int32
	var mx, my, dj, mz, mA, mB, b3, aL, fB, mC, mD, mE, mF, mG, mH, mI int32
	var fC, mJ, mK, fD, aM, mL, fE, mM, mN, aq, mO, fF, fG, mP, mQ, dk int32
	var fH, b4, dl, be, dm, fI, fJ, mR, dn, mS, fK, do, mT, mU, mV, mW int32
	var mX, mY, dp, mZ, m0, m1, fL, m2, b5, m3, m4, b6, m5, fM, m6, m7 int32
	var aN, m8, aE, fN, m9, fO, ac, W, ad, na, aO, bf, aP, nb, fP, nc int32
	var fQ, dq, fR, fS, nd, ne, fT, b7, y, R, S, nf, fU, fV, b8, ng int32
	var fW, fX, fY, dr, nh, ds, ni, nj, nk, nl, nm, dt, nn, no, np, b9 int32
	var aQ, fZ, nq, nr, ns, nt, nu, nv, nw, f0, nx, ny, f1, aR, nz, f2 int32
	var nA, nB, ar, nC, f3, f4, nD, nE, du, f5, ca, dv, bg, dw, f6, f7 int32
	var nF, dx, nG, f8, dy, nH, nI, nJ, nK, nL, nM, dz, nN, nO, nP, f9 int32
	var nQ, cb, nR, nS, cc, nT, ga, nU, nV, aS, nW, aF, gb, nX, gc, ae int32
	var af, nY, gd, w, as, D, nZ, n0, ge, gf, gg, dA, n1, dB, n2, n3 int32
	var n4, n5, n6, dC, n7, n8, n9, cd, aT, gh, oa, ob, oc, od, oe, of int32
	var og, gi, oh, oi, gj, aU, oj, gk, ok, ol, at, om, gl, gm, on, oo int32
	var dD, gn, ce, dE, bh, dF, gp, gq, op, dG, oq, gr, dH, or, os, ot int32
	var ou, ov, ow, dI, ox, oy, oz, gs, oA, cf, oB, oC, cg, oD, gt, oE int32
	var oF, aV, oG, aG, gu, oH, gv, ag, X, ah, ai, oI, v, x, K, L int32
	var c, H, t, z, oJ, ch, ci, oK, oL, oM, cj, ck, aj, oN, oO, oP int32
	var gw, cl, I, oQ, dJ, oR, oS, oT, gx, oU, au, gy, gz, cm, J, oV int32
	var gA, gB, gC, dK, oW, dL, oX, oY, oZ, o0, o1, dM, o2, o3, o4, cn int32
	var aW, gD, o5, o6, o7, o8, o9, pa, pb, gE, pc, pd, gF, aX, pe, gG int32
	var pf, pg, av, ph, gH, gI, pi, pj, dN, gJ, co, dO, bi, dP, gK, gL int32
	var pk, dQ, pl, gM, dR, pm, pn, po, pp, pq, pr, dS, ps, pt, pu, gN int32
	var pv, cp, pw, px, cq, py, gO, pz, pA, aY, pB, gP, pC, gQ, dT, gR int32
	var bj, pD, aZ, a0, pE, cr, cs, pF, pG, pH, gS, gT, pI, gU, ct, aw int32
	var pJ, pK, dU, dV, pL, pM, bk, pN, pO, pP, bl, pQ, gV, pR, pS, pT int32
	var dW, pU, cu, pV, dX, dY, cv, pW, pX, pY, pZ, p0, p1, cw, p2, p3 int32
	var p4, p5, cx, dZ, d0, d1, p6, p7, p8, p9, qa, qb, qc, qd, gW, gX int32
	var qe, qf, gY, qg, qh, qi, qj, qk, ql, qm, cy, qn, qo, qp, gZ, qq int32
	var d2, qr, qs, g0, g1, qt, g2, g3, qu, i, j, k, l, n, o, p int32
	var q, r, qv, qw, qx, qy, qz, qA, ak, qB, qC, qD int32
	var qE, g4, g5, g6, B, g7, cz, cA, bm, qF, qG, aH, g8, g9, ax, d3 int64
	var Y, bn, cB, ha, cC, hb, al, hc, a1, hd, am, bo, cD, he, cE, hf int64
	var ay, aI, bp, cF, hg, cG, hh, an, hi, A, qH, hj, hk, az, hl, hm int64
	var cH, d4, hn, ho, d5, hp, hq, d6, bq, hr, hs, a2, qI, ht, d7, hu int64
	var hv, a3, s int64
	aA = 0
	hw = m.G1
	if hw == 2 {
		goto N
	}
	f = l0
	e = l1
	d8 = aA
	d9 = aA
	ea = aA
	g4 = 0
	eb = aA
	ec = aA
	ed = aA
O:
	hJ = m.G1
	if hJ == 2 {
		goto P
	}
	h = aA
Q:
	hQ = m.G1
	if hQ == 0 {
		goto R
	}
	br = d8
	bs = d9
	d = ea
	B = g4
	a4 = eb
	g = ec
	u = ed
S:
	hU = m.G1
	ef = 0
	if base.B2i32(hU == ef)|base.B2i32(h == ef) != 0 {
		goto T
	}
U:
	hW = m.G1
	if hW == 0 {
		goto V
	}
	a5 = br
	bt = bs
W:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	cJ = bt
Y:
	h1 = m.G1
	if h1 == 0 {
		goto Z
	}
	bu = cJ
	bv = a4
aa:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(h == 2) != 0 {
		goto ab
	}
	E = bu
ac:
	iz = m.G1
	if iz != 0 {
		goto ad
	}
	a6 = base.B2i32(E == 10)
ae:
	iA = m.G1
	if iA == 0 {
		goto af
	}
	bz = a5
ag:
	iB = m.G1
	if iB == 0 {
		goto ah
	}
	a7 = bz
	N = a6
ai:
	iD = m.G1
	if iD == 0 {
		goto aj
	}
	bA = a7
ak:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(h == 3) != 0 {
		goto al
	}
	bF = E
am:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(h == 4) != 0 {
		goto an
	}
	F = bF
ao:
	jL = m.G1
	if jL == 0 {
		goto ap
	}
	eH = bA
	bH = F
aq:
	jO = m.G1
	if jO == 0 {
		goto ar
	}
	eI = eH
	eJ = N
as:
	aJ = eI
	aK = bH
	aa = eJ
j:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(h == 5) != 0 {
		goto at
	}
	bM = aK
au:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(h == 6) != 0 {
		goto av
	}
	O = bM
aw:
	kO = m.G1
	if kO == 0 {
		goto ax
	}
	eW = aJ
	a8 = O
	cY = aa
ay:
	kS = m.G1
	if kS == 0 {
		goto az
	}
	a9 = eW
	ba = cY
aA:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	e0 = a8
aC:
	kX = m.G1
	if kX == 0 {
		goto aD
	}
	bO = e0
	cz = B
aE:
	kY = m.G1
	if kY == 0 {
		goto aF
	}
	cZ = bO
	bm = cz
aG:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(h == 8) != 0 {
		goto aH
	}
	c3 = cZ
aI:
	lv = m.G1
	if lv == 0 {
		aC = c3
		Y = bm
		goto t
	}
	fd = c3
	d3 = bm
aJ:
	lw = m.G1
	if lw != 0 {
		goto aK
	}
	fe = base.I32_wrap_i64(d3)
aL:
	aC = fe
	Y = d3
t:
	lx = m.G1
	if lx != 0 {
		goto aM
	}
	bQ = base.B2i32(aC&1 == 0)
aN:
	ly = m.G1
	if ly == 0 {
		goto aO
	}
	c5 = bQ
	c6 = ba
	c7 = u
aP:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(h == 9) != 0 {
		goto aQ
	}
	ft = aC
aR:
	fu = c5
	V = c6
	bd = c7
	Q = ft
aS:
	mn = m.G1
	if mn != 0 {
		goto aT
	}
	dg = base.B2i32(Q == 0)
aU:
	mo = m.G1
	if mo == 0 {
		goto aV
	}
	dh = dg
	G = Q
aW:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(h == 10) != 0 {
		goto aX
	}
	b5 = dh
aY:
	m3 = m.G1
	if m3 == 0 {
		goto aZ
	}
	b6 = b5
	bn = Y
a0:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(h == 11) != 0 {
		goto a1
	}
	aN = b6
a2:
	m8 = m.G1
	if m8 == 0 {
		goto a3
	}
	ac = aN
	W = G
	al = bn
	ad = V
c:
	na = m.G1
	if na != 0 {
		goto a4
	}
	hc = base.I64_extend_i32_u(W)
a5:
	aO = ac
	bf = W
	a1 = hc
	aP = ad
g:
	nb = m.G1
	if nb == 0 {
		goto a6
	}
	fQ = aO
	dq = bf
	hd = a1
	fR = aP
	fS = bd
a7:
	nd = m.G1
	if nd == 0 {
		goto a8
	}
	fT = dq
a9:
	b7 = fQ
	y = fT
	am = hd
	R = fR
	S = fS
k:
	nf = m.G1
	if nf == 0 {
		goto ba
	}
	b8 = b7
bb:
	ng = m.G1
	if ng == 0 {
		goto bc
	}
	dr = b8
bd:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(h == 12) != 0 {
		goto be
	}
	cb = dr
bf:
	nR = m.G1
	if nR == 0 {
		goto bg
	}
	cc = cb
	bo = am
bh:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(h == 13) != 0 {
		goto bi
	}
	aS = cc
bj:
	nW = m.G1
	if nW == 0 {
		goto bk
	}
	ae = aS
	ay = bo
	af = R
e:
	nY = m.G1
	if nY == 0 {
		goto bl
	}
	gd = ae
	w = y
	aI = ay
	as = af
	D = S
bm:
	nZ = m.G1
	if nZ == 0 {
		goto bn
	}
	dA = gd
bo:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(h == 14) != 0 {
		goto bp
	}
	cf = dA
bq:
	oB = m.G1
	if oB == 0 {
		goto br
	}
	cg = cf
	bp = aI
bs:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 15) != 0 {
		goto bt
	}
	aV = cg
bu:
	oG = m.G1
	if oG == 0 {
		goto bv
	}
	ag = aV
	X = w
	an = bp
	ah = as
	ai = D
d:
	oI = m.G1
	if oI != 0 {
		goto bw
	}
	hi = base.I64_extend_i32_u(X)
bx:
	v = f
	x = e
	K = ag
	L = X
	c = d
	A = hi
	H = ah
	t = g
	z = ai
b:
	oJ = m.G1
	if oJ == 0 {
		goto by
	}
	ch = K
	ci = L
bz:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(h == 16) != 0 {
		goto bA
	}
bB:
	oM = m.G1
	if oM == 0 {
		goto bC
	}
	cj = ch
	ck = ci
	aj = H
bD:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(h == 17) != 0 {
		goto bE
	}
bF:
	oP = m.G1
	if oP == 0 {
		goto bG
	}
	cl = cj
	I = ck
	az = A
bH:
	oQ = m.G1
	if oQ == 0 {
		goto bI
	}
	dJ = cl
bJ:
	oR = m.G1
	if oR == 0 {
		goto bK
	}
	cm = dJ
	J = I
bL:
	oV = m.G1
	if oV == 0 {
		goto bM
	}
	dK = cm
bN:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(h == 18) != 0 {
		goto bO
	}
	cp = dK
bP:
	pw = m.G1
	if pw == 0 {
		goto bQ
	}
	cq = cp
	cH = az
bR:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(h == 19) != 0 {
		goto bS
	}
	aY = cq
bT:
	pB = m.G1
	if pB == 0 {
		goto bU
	}
	bj = aY
	bq = cH
h:
	pD = m.G1
	if pD == 0 {
		goto bV
	}
	hs = bq
bW:
	aZ = bj
	a0 = J
	a2 = hs
f:
	pE = m.G1
	if pE == 0 {
		goto bX
	}
	cr = aZ
	cs = a0
	d7 = a2
bY:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(h == 20) != 0 {
		goto bZ
	}
b0:
	pH = m.G1
	if pH == 0 {
		goto b1
	}
	hv = d7
b2:
	gS = cr
	gT = cs
	a3 = hv
b3:
	pI = m.G1
	if pI == 0 {
		goto b4
	}
	ct = gS
	aw = gT
b5:
	pJ = m.G1
	if pJ == 0 {
		goto b6
	}
	dV = ct
b7:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(h == 21) != 0 {
		goto b8
	}
b9:
	bk = dV
l:
	pN = m.G1
	if pN == 0 {
		goto ca
	}
	bl = x
cb:
	pQ = m.G1
	if bl != 0 {
		goto cc
	}
	gV = 1
cd:
	if gV != 0 {
		goto ce
	}
	cu = bl
cf:
	pV = m.G1
	if pV == 0 {
		goto cg
	}
	dX = bk
	dY = aw
	cv = t
ch:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(h == 23) != 0 {
		goto ci
	}
	d2 = cu
cj:
	qr = m.G1
	if qr == 0 {
		goto ck
	}
cl:
	g2 = dX
	g3 = c
cm:
	qu = m.G1
	if qu == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 40
	hA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	hC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	qE = *(*int64)(unsafe.Add(a, uint32(Z)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	hH = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	hI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = hB
	e = hI
	d8 = hC
	d9 = hD
	ea = hE
	g4 = qE
	eb = hF
	ec = hG
	ed = hH
	goto O
a:
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = r
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 4
	qA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(ak)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = q
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 40
	m.StepsLeft = b
	return 0
P:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	h = hP
	goto Q
R:
	hR = m.G0
	T = hR - 128
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = e
	ee = e + 20
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if hS&1 == 0 {
		goto co
	}
	cI = ee
cp:
	g5 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(T)+80)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(T)+56)) = g6
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = g5
	br = T + 48
	bs = T + 56
	d = T
	B = g6
	a4 = T + 96
	g = cI
	u = T + 88
	goto S
co:
	hT = *(*int32)(unsafe.Add(a, uint32(ee)))
	cI = hT
	goto cp
T:
	m.StepsLeft = b - 1
	Fn10411(m, bs, br, a4, u)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		i = f
		j = e
		k = br
		l = bs
		n = d
		s = B
		o = a4
		p = g
		q = u
		r = 0
		goto a
	}
	goto U
V:
	hX = *(*int32)(unsafe.Add(a, _consts[81]))
	a5 = 0
	bt = hX
	goto W
X:
	m.StepsLeft = b - 1
	hZ = Fn10412(m, bt, e)
	a = m.M
	b = m.StepsLeft
	eg = 1
	h0 = m.G1
	if h0 == eg {
		i = f
		j = e
		k = a5
		l = bt
		n = d
		s = B
		o = a4
		p = g
		q = u
		r = eg
		goto a
	}
	cJ = hZ
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = cJ
	h2 = *(*int32)(unsafe.Add(a, _consts[82]))
	bu = h2
	bv = d + 104
	goto aa
ab:
	h4 = m.G1
	if h4 == 2 {
		goto cq
	}
	bx = f
	cK = bu
	cL = 1
	cM = bv
cr:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto cs
	}
	eh = 0
ct:
	if base.B2i32(id == 0)|base.B2i32(eh == 0) != 0 {
		goto cu
	}
	ej = bx
cv:
	io = m.G1
	if io == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iy = m.G1
	if iy == 1 {
		i = f
		j = e
		k = a5
		l = bu
		n = d
		s = B
		o = bv
		p = g
		q = u
		r = 2
		goto a
	}
	E = ek
	goto ac
cq:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	ia = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = h9
	cK = ia
	cL = ib
	cM = ic
	goto cr
cx:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ei
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cM
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 16
	ek = 0
	goto u
cs:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	eh = il
	goto ct
cu:
	ei = 0
	m.StepsLeft = b - 1
	im = Fn10930(m, bx, cK, cL, cM, 10, ei)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto cx
	}
	ej = im
	goto cv
cw:
	ek = ej
	goto u
ad:
	a6 = bv
	goto ae
af:
	if a6 != 0 {
		g2 = a5
		g3 = d
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = E
	bz = base.B2i32(E == 0)
	goto ag
ah:
	if bz != 0 {
		aJ = bz
		aK = E
		aa = a6
		goto j
	}
	el = E & 3
	if el != 0 {
		aJ = el
		aK = E
		aa = a6
		goto j
	}
	iC = *(*int32)(unsafe.Add(a, uint32(E)))
	em = iC & 31
	a7 = em
	N = base.B2i32(em == 12)
	goto ai
aj:
	if N != 0 {
		eH = a7
		bH = E
		goto aq
	}
	en = base.B2i32(a7 != 9)
	if a7 != 9 {
		aJ = en
		aK = E
		aa = N
		goto j
	}
	bA = en
	goto ak
al:
	eo = 0
	iF = m.G1
	if iF == 2 {
		goto cy
	}
	aB = E
	cO = 893198
	ep = eo
cz:
	iN = m.G1
	if iN == 2 {
		goto cA
	}
	cP = eo
cB:
	iU = m.G1
	if iU == 0 {
		goto cC
	}
	bC = cO
	bD = ep
cD:
	iW = m.G1
	eq = 0
	if base.B2i32(iW == eq)|base.B2i32(cP == eq) != 0 {
		goto cE
	}
	bE = bC
cF:
	iZ = m.G1
	if iZ == 0 {
		goto cG
	}
	cQ = bE
cH:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(cP == 1) != 0 {
		goto cI
	}
cJ:
	i6 = m.G1
	if i6 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jg = m.G1
	if jg == 1 {
		i = f
		j = e
		k = bA
		l = E
		n = d
		s = B
		o = N
		p = g
		q = u
		r = 3
		goto a
	}
	bF = ew
	goto am
cy:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 12
	iJ = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(cN)))
	iL = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aB = iK
	cO = iM
	ep = iL
	goto cz
w:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ev
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aB
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = bD
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	ew = 0
	goto v
cA:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	cP = iT
	goto cB
cC:
	iV = m.G0
	bB = iV - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = cO
	bC = bB + 12
	bD = bB
	goto cD
cE:
	er = 0
	m.StepsLeft = b - 1
	iX = Fn9970(m, aB, bC, er)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		eu = bC
		ev = er
		goto w
	}
	bE = iX
	goto cF
cG:
	if !(0 <= bE) {
		i3 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
		cQ = i3
		goto cH
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+1)))
	if i0&4064 != 0 {
		goto cL
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	es = i1
cM:
	i2 = *(*int32)(unsafe.Add(a, uint32(es+bE<<2)))
	m.G0 = bD + 16
	ew = i2
	goto v
cL:
	es = aB + 16
	goto cM
cI:
	m.StepsLeft = b - 1
	Fn9971(m, aB, cQ)
	a = m.M
	b = m.StepsLeft
	et = 1
	i5 = m.G1
	if i5 == et {
		eu = cQ
		ev = et
		goto w
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ji = m.G1
	if ji == 2 {
		goto cN
	}
	bG = bF
cO:
	jp = m.G1
	jq = m.G1
	if jq == 2 {
		goto cP
	}
	ex = 0
cQ:
	if base.B2i32(jp == 0)|base.B2i32(ex == 0) != 0 {
		goto cR
	}
	eA = bG
cS:
	jz = m.G1
	if jz == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jK = m.G1
	if jK == 1 {
		i = f
		j = e
		k = bA
		l = bF
		n = d
		s = B
		o = N
		p = g
		q = u
		r = 4
		goto a
	}
	F = eC
	goto ao
cN:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	bG = jo
	goto cO
cU:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ey
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	eB = 4
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + eB
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = bG
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + eB
	eC = 0
	goto x
cP:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	ex = jw
	goto cQ
cR:
	ey = 0
	ez = 1
	m.StepsLeft = b - 1
	jx = Fn7707(m, bG, ey, ez)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == ez {
		goto cU
	}
	eA = jx
	goto cS
cT:
	eC = eA
	goto x
ap:
	jM = base.B2i32(F == 0)
	if F == 0 {
		b7 = jM
		y = F
		am = B
		R = N
		S = u
		goto k
	}
	eD = F & 3
	if eD != 0 {
		b7 = eD
		y = F
		am = B
		R = N
		S = u
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	jN = base.B2i32(eE&31 != 15)
	if eE&31 != 15 {
		b7 = jN
		y = F
		am = B
		R = N
		S = u
		goto k
	}
	eF = *(*int32)(unsafe.Add(a, uint32(F+16)))
	eG = base.B2i32(eF == 3)
	if eF == 3 {
		fQ = eG
		dq = F
		hd = B
		fR = N
		fS = u
		goto a7
	}
	v = f
	x = e
	K = eG
	L = F
	c = d
	A = base.I64_extend_i32_u(F)
	H = N
	t = g
	z = u
	goto b
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(bH+16)))
	bI = cS & -2
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 27878816 {
		eW = bI
		a8 = bH
		cY = cS
		goto ay
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bI+52)))
	if cT != 0 {
		bI = cT
		goto cV
	}
	eI = cT
	eJ = cS
	goto as
at:
	cU = 0
	jQ = m.G1
	if jQ == 2 {
		goto cW
	}
	bK = aK
	cV = 3489
	cW = cU
	cX = cU
cX:
	jZ = m.G1
	j0 = m.G1
	if j0 == 2 {
		goto cY
	}
	eK = cU
cZ:
	if base.B2i32(jZ == 0)|base.B2i32(eK == 0) != 0 {
		goto c0
	}
	eM = bK
c1:
	j9 = m.G1
	if j9 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kj = m.G1
	if kj == 1 {
		i = f
		j = e
		k = aJ
		l = aK
		n = d
		s = B
		o = aa
		p = g
		q = u
		r = 5
		goto a
	}
	bM = eN
	goto au
cW:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 16
	jU = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	jW = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = jV
	cV = jW
	cW = jX
	cX = jY
	goto cX
c3:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = cX
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	eN = 0
	goto y
cY:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	eK = j6
	goto cZ
c0:
	eL = 1
	m.StepsLeft = b - 1
	j7 = Fn10948(m, bK, cV, cW, cX, eL)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == eL {
		goto c3
	}
	eM = j7
	goto c1
c2:
	eN = eM
	goto y
av:
	kl = m.G1
	if kl == 2 {
		goto c4
	}
	bN = bM
c5:
	ks = m.G1
	kt = m.G1
	if kt == 2 {
		goto c6
	}
	eO = 0
c7:
	if base.B2i32(ks == 0)|base.B2i32(eO == 0) != 0 {
		goto c8
	}
	eR = bN
c9:
	kC = m.G1
	if kC == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kN = m.G1
	if kN == 1 {
		i = f
		j = e
		k = aJ
		l = bM
		n = d
		s = B
		o = aa
		p = g
		q = u
		r = 6
		goto a
	}
	O = eT
	goto aw
c4:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bN = kr
	goto c5
db:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = eP
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	eS = 4
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + eS
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = bN
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + eS
	eT = 0
	goto z
c6:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	eO = kz
	goto c7
c8:
	eP = 0
	eQ = 1
	m.StepsLeft = b - 1
	kA = Fn7707(m, bN, eP, eQ)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == eQ {
		goto db
	}
	eR = kA
	goto c9
da:
	eT = eR
	goto z
ax:
	if O == 0 {
		ao = O
		goto m
	}
	if O&3 != 0 {
		ao = O
		goto m
	}
	kP = *(*int32)(unsafe.Add(a, uint32(O)))
	if kP&31 != 15 {
		ao = O
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(O+16)))
	kQ = base.B2i32(eU != 3)
	if eU != 3 {
		ag = kQ
		X = O
		an = B
		ah = aa
		ai = u
		goto d
	}
	kR = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ao = kR
m:
	eV = base.B2i32(ao&1 == 0)
	if ao&1 == 0 {
		gd = eV
		w = ao
		aI = B
		as = aa
		D = u
		goto bm
	}
	v = f
	x = e
	K = eV
	L = ao
	c = d
	A = base.I64_extend_i32_s(ao)
	H = aa
	t = g
	z = u
	goto b
az:
	eX = a8 + 20
	eY = cY & 1
	if eY != 0 {
		goto dc
	}
	kT = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = kT
dd:
	a9 = eZ
	ba = eY
	goto aA
dc:
	eZ = eX
	goto dd
aB:
	m.StepsLeft = b - 1
	kV = Fn10403(m, a8)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		i = f
		j = e
		k = a9
		l = a8
		n = d
		s = B
		o = ba
		p = g
		q = u
		r = 7
		goto a
	}
	e0 = kV
	goto aC
aD:
	g7 = *(*int64)(unsafe.Add(a, uint32(a9)))
	bO = base.B2i32(g7&1 == 0)
	cz = g7
	goto aE
aF:
	if bO != 0 {
		fd = bO
		d3 = cz
		goto aJ
	}
	cA = cz >> 1
	e1 = base.B2i32(2147483647 < uint64(cA+1073741824))
	if e1 != 0 {
		cZ = e1
		bm = cA
		goto aG
	}
	e2 = 1
	aC = base.I32_wrap_i64(cA)<<(uint(e2)%32) | e2
	Y = cA
	goto t
aH:
	e3 = 0
	k0 = m.G1
	if k0 == 2 {
		goto de
	}
	aH = bm
	e4 = e3
	g8 = 0
df:
	k6 = m.G1
	if k6 == 2 {
		goto dg
	}
	e5 = e3
dh:
	ld = m.G1
	if ld == 0 {
		goto di
	}
	bP = e4
	ax = g8
dj:
	lf = m.G1
	e7 = 0
	if base.B2i32(lf == e7)|base.B2i32(e5 == e7) != 0 {
		goto dk
	}
	ab = bP
dl:
	li = m.G1
	if li == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	lu = m.G1
	if lu == 1 {
		i = f
		j = e
		k = a9
		l = cZ
		n = d
		s = bm
		o = ba
		p = g
		q = u
		r = 8
		goto a
	}
	c3 = c2
	goto aI
de:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 20
	k4 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(k4)))
	qF = *(*int64)(unsafe.Add(a, uint32(c0)))
	qG = *(*int64)(unsafe.Add(a, uint32(c0)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	aH = qF
	e4 = k5
	g8 = qG
	goto df
dn:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = aH
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(c1)+12)) = ax
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 20
	c2 = 0
	goto n
dg:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	e5 = lc
	goto dh
di:
	if !(uint64(aH+1073741824) <= 2147483647) {
		g9 = aH >> 63
		le = *(*int32)(unsafe.Add(a, _consts[3]))
		bP = le
		ax = g9 ^ aH - g9
		goto dj
	}
	e6 = 1
	c2 = base.I32_wrap_i64(aH)<<(uint(e6)%32) | e6
	goto n
dk:
	e8 = 1
	m.StepsLeft = b - 1
	lg = Fn4236(m, bP, 2, e8)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == e8 {
		goto dn
	}
	ab = lg
	goto dl
dm:
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e9&16384 != 0 {
		goto do
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	*(*int64)(unsafe.Add(a, uint32(lj))) = ax
	if 4294967296 <= uint64(ax) {
		goto dp
	}
	fc = base.B2i32(base.I32_wrap_i64(ax) != 0)
dq:
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = fc
dr:
	if aH < 0 {
		goto ds
	}
dt:
	c2 = ab
	goto n
do:
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = ax
	if base.I32_wrap_i64(ax) != 0 {
		goto du
	}
	fa = 0
dv:
	if 4294967296 <= uint64(ax) {
		goto dw
	}
	fb = fa
dx:
	*(*int32)(unsafe.Add(a, uint32(ab))) = e9&-16744449 | fb
	goto dr
du:
	fa = 32768
	goto dv
dw:
	fb = 65536
	goto dx
dp:
	fc = 2
	goto dq
ds:
	lk = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = lk & -8193
	goto dt
aK:
	fe = fd
	goto aL
aM:
	bQ = a9
	goto aN
aO:
	if bQ != 0 {
		fi = bQ
		fj = ba
		fk = u
		goto A
	}
	c4 = aC >> 1
	ff = 1000000000
	bR = base.I32_div_s(c4, ff)
	bS = bR * ff
	fg = base.B2i32(c4 != bS)
	if c4 != bS {
		fi = fg
		fj = bR
		fk = bS
		goto A
	}
	fh = 1
	fu = fg
	V = bR
	bd = bS
	Q = bR<<(uint(fh)%32) | fh
	goto aS
A:
	c5 = fi
	c6 = fj
	c7 = fk
	goto aP
aQ:
	c8 = 0
	lA = m.G1
	if lA == 2 {
		goto dy
	}
	P = aC
	ap = 2000000001
	fl = c8
	fm = c8
dz:
	lJ = m.G1
	if lJ == 2 {
		goto dA
	}
	bb = c8
dB:
	lQ = m.G1
	if lQ == 0 {
		goto dC
	}
	bU = fl
	bV = fm
dD:
	lS = m.G1
	if lS == 0 {
		goto dE
	}
	da = bU
dF:
	lT = m.G1
	fq = 0
	if base.B2i32(lT == fq)|base.B2i32(bb == fq) != 0 {
		goto dG
	}
	db = ap
dH:
	lW = m.G1
	if lW == 0 {
		df = db
		goto B
	}
	U = db
	bW = da
o:
	lX = m.G1
	if lX != 0 {
		goto dI
	}
	bc = base.B2i32(U == 0)
dJ:
	lY = m.G1
	if lY == 0 {
		goto dK
	}
	bX = U
dL:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(bb == 1) != 0 {
		goto dM
	}
	dd = bX
dN:
	l5 = m.G1
	if l5 == 0 {
		df = dd
		goto B
	}
	aD = dd
p:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(bb == 2) != 0 {
		goto dO
	}
	de = P
dP:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(bb == 3) != 0 {
		goto dQ
	}
	fr = aD
dR:
	df = fr
B:
	mc = m.G1
	if mc == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mm = m.G1
	if mm == 1 {
		i = f
		j = e
		k = c5
		l = aC
		n = d
		s = Y
		o = c6
		p = g
		q = c7
		r = 9
		goto a
	}
	ft = fs
	goto aR
dy:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 16
	lE = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lE)))
	lF = *(*int32)(unsafe.Add(a, uint32(bT)))
	lG = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	P = lF
	ap = lI
	fl = lG
	fm = lH
	goto dz
i:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = b1
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = bV
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 16
	fs = 0
	goto C
dA:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	bb = lP
	goto dB
dC:
	lR = m.G0
	c9 = lR - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = ap
	bU = base.B2i32(P == 0)
	bV = c9
	goto dD
dE:
	if bU != 0 {
		U = ap
		bW = bU
		goto o
	}
	fn = P & 3
	if fn != 0 {
		U = ap
		bW = fn
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(P)))
	fp = base.B2i32(fo&31 != 14)
	if fo&31 != 14 {
		U = ap
		bW = fp
		goto o
	}
	da = fp
	goto dF
dG:
	m.StepsLeft = b - 1
	lU = Fn4546(m, P, ap)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		bY = P
		bZ = ap
		b0 = da
		b1 = 0
		goto i
	}
	db = lU
	goto dH
dI:
	bc = bW
	goto dJ
dK:
	if bc != 0 {
		aD = U
		goto p
	}
	if U&3 != 0 {
		aD = U
		goto p
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if lZ&31 != 4 {
		aD = U
		goto p
	}
	bX = bV + 12
	goto dL
dM:
	dc = 1
	m.StepsLeft = b - 1
	l3 = Fn11034(m, P, 3729, dc, bX)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == dc {
		bY = P
		bZ = bX
		b0 = bc
		b1 = dc
		goto i
	}
	dd = l3
	goto dN
dO:
	m.StepsLeft = b - 1
	l7 = Fn7697(m, P, 15, 25242123, 25221437)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		bY = P
		bZ = aD
		b0 = bc
		b1 = 2
		goto i
	}
	de = l7
	goto dP
dQ:
	m.StepsLeft = b - 1
	ma = Fn8708(m, de, aD)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		bY = de
		bZ = aD
		b0 = bc
		b1 = 3
		goto i
	}
	fr = ma
	goto dR
dS:
	m.G0 = bV + 16
	fs = df
	goto C
aT:
	dg = fu
	goto aU
aV:
	if dg != 0 {
		C = Q
		goto q
	}
	if Q&3 != 0 {
		C = Q
		goto q
	}
	mp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if mp&31 != 15 {
		C = Q
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	mq = base.B2i32(fv != 3)
	if fv != 3 {
		ac = mq
		W = Q
		al = Y
		ad = V
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	C = mr
q:
	fw = 0
	fx = base.B2i32(C&1 == fw)
	if fx == fw {
		goto dT
	}
	ms = base.B2i32(C == 0)
	if C == 0 {
		ac = ms
		W = C
		al = Y
		ad = V
		goto c
	}
	fy = C & 2
	if fy != 0 {
		ac = fy
		W = C
		al = Y
		ad = V
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(C)))
	fA = base.B2i32(fz&31 != 10)
	if fz&31 != 10 {
		ac = fA
		W = C
		al = Y
		ad = V
		goto c
	}
	dh = fA
	G = C
	goto aW
dT:
	aO = fx
	bf = C
	a1 = base.I64_extend_i32_s(C)
	aP = V
	goto g
aX:
	di = 0
	mu = m.G1
	if mu == 2 {
		goto dU
	}
	b3 = G
	aL = di
	fB = di
dV:
	mC = m.G1
	if mC == 2 {
		goto dW
	}
	fC = di
dX:
	mJ = m.G1
	if mJ == 0 {
		goto dY
	}
	aM = fB
dZ:
	mL = m.G1
	fE = 0
	if base.B2i32(mL == fE)|base.B2i32(fC == fE) != 0 {
		goto d0
	}
	aq = b3
d1:
	mO = m.G1
	if mO == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m2 = m.G1
	if m2 == 1 {
		i = f
		j = e
		k = dh
		l = G
		n = d
		s = Y
		o = V
		p = g
		q = bd
		r = 10
		goto a
	}
	b5 = fL
	goto aY
dU:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 12
	my = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(dj)))
	mA = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	b3 = mz
	aL = mB
	fB = mA
	goto dV
d3:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = b3
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = aM
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	fL = 0
	goto D
dW:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	fC = mI
	goto dX
dY:
	mK = m.G0
	fD = mK - 16
	m.G0 = fD
	aM = fD
	goto dZ
d0:
	m.StepsLeft = b - 1
	mM = Fn7704(m, b3)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto d3
	}
	aq = mM
	goto d1
d2:
	if aq&1 != 0 {
		goto d4
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fG&16384 == 0 {
		goto d5
	}
	dk = aq + 12
	fH = int32(uint32(fG)>>15) & 511
d6:
	b4 = dk
	dl = fH<<2 + dk
d7:
	be = dl
	dm = b4 - dl
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) <= uint32(b4) {
		goto d9
	}
	fI = 4
	fJ = be - fI
	mR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if mR == 0 {
		be = fJ
		dm = dm + fI
		goto d8
	}
d9:
	if be == b4 {
		goto ea
	}
	mS = *(*int32)(unsafe.Add(a, uint32(be-4)))
	fK = base.I32_clz(mS)
	if aL != 0 {
		goto eb
	}
ec:
	do = 0 - (dm + int32(uint32(fK)>>3))
E:
	m.G0 = aM + 16
	fL = do
	goto D
d4:
	fF = aq >> 31
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aq>>1 ^ fF - fF
	b4 = aM + 12
	dl = aM + 16
	goto d7
d5:
	mP = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	mQ = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	dk = mP
	fH = mQ
	goto d6
ea:
	dn = 0
	if aL == dn {
		do = dn
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	do = dn
	goto E
eb:
	*(*int32)(unsafe.Add(a, uint32(aL))) = fK & 7
	goto ec
aZ:
	m4 = base.B2i32(8 < uint32(b5))
	if 8 < uint32(b5) {
		ac = m4
		W = G
		al = Y
		ad = V
		goto c
	}
	b6 = d + 120
	bn = 1
	goto a0
a1:
	fM = 1
	m.StepsLeft = b - 1
	m6 = Fn4261(m, G, b6, fM, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == fM {
		i = f
		j = e
		k = b6
		l = G
		n = d
		s = bn
		o = V
		p = g
		q = bd
		r = 11
		goto a
	}
	aN = m6
	goto a2
a3:
	aE = aN + 1
	switch aE {
	case 0:
		goto ed
	case 1:
		aO = aN
		bf = G
		a1 = bn
		aP = aE
		goto g
	default:
	}
	m9 = base.B2i32(aN != 1)
	if aN != 1 {
		ac = m9
		W = G
		al = bn
		ad = aE
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(d)+120))
	fO = base.B2i32(4611686018427387903 < uint64(cC))
	if 4611686018427387903 < uint64(cC) {
		ac = fO
		W = G
		al = cC
		ad = aE
		goto c
	}
	hb = 1
	aO = fO
	bf = G
	a1 = cC<<(uint(hb)%64) | hb
	aP = aE
	goto g
ed:
	cB = *(*int64)(unsafe.Add(a, uint32(d)+120))
	fN = base.B2i32(4611686018427387904 < uint64(cB))
	if 4611686018427387904 < uint64(cB) {
		ac = fN
		W = G
		al = cB
		ad = aE
		goto c
	}
	ha = 1
	aO = fN
	bf = G
	a1 = ha - cB<<(uint(ha)%64)
	aP = aE
	goto g
a4:
	hc = al
	goto a5
a6:
	fP = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = fP
	nc = *(*int32)(unsafe.Add(a, uint32(fP)))
	v = f
	x = e
	K = aO
	L = nc
	c = d
	A = a1
	H = aP
	t = g
	z = bd
	goto b
a8:
	ne = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	fT = ne
	goto a9
ba:
	fU = 0
	fV = base.B2i32(y&1 == fU)
	if fV != fU {
		b8 = base.B2i32(y == 0)
		goto bb
	}
	v = f
	x = e
	K = fV
	L = y
	c = d
	A = base.I64_extend_i32_s(y)
	H = R
	t = g
	z = S
	goto b
bc:
	if b8 != 0 {
		ae = b8
		ay = am
		af = R
		goto e
	}
	fW = y & 2
	if fW != 0 {
		ae = fW
		ay = am
		af = R
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = base.B2i32(fX&31 != 10)
	if fX&31 != 10 {
		ae = fY
		ay = am
		af = R
		goto e
	}
	dr = fY
	goto bd
be:
	ds = 0
	ni = m.G1
	if ni == 2 {
		goto ee
	}
	b9 = y
	aQ = ds
	fZ = ds
ef:
	nq = m.G1
	if nq == 2 {
		goto eg
	}
	f0 = ds
eh:
	nx = m.G1
	if nx == 0 {
		goto ei
	}
	aR = fZ
ej:
	nz = m.G1
	f2 = 0
	if base.B2i32(nz == f2)|base.B2i32(f0 == f2) != 0 {
		goto ek
	}
	ar = b9
el:
	nC = m.G1
	if nC == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	nQ = m.G1
	if nQ == 1 {
		i = f
		j = e
		k = dr
		l = y
		n = d
		s = am
		o = R
		p = g
		q = S
		r = 12
		goto a
	}
	cb = f9
	goto bf
ee:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 12
	nm = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nm)))
	nn = *(*int32)(unsafe.Add(a, uint32(dt)))
	no = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	np = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	b9 = nn
	aQ = np
	fZ = no
	goto ef
en:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = 0
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = b9
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = aR
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 12
	f9 = 0
	goto F
eg:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	f0 = nw
	goto eh
ei:
	ny = m.G0
	f1 = ny - 16
	m.G0 = f1
	aR = f1
	goto ej
ek:
	m.StepsLeft = b - 1
	nA = Fn7704(m, b9)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		goto en
	}
	ar = nA
	goto el
em:
	if ar&1 != 0 {
		goto eo
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if f4&16384 == 0 {
		goto ep
	}
	du = ar + 12
	f5 = int32(uint32(f4)>>15) & 511
eq:
	ca = du
	dv = f5<<2 + du
er:
	bg = dv
	dw = ca - dv
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bg) <= uint32(ca) {
		goto et
	}
	f6 = 4
	f7 = bg - f6
	nF = *(*int32)(unsafe.Add(a, uint32(f7)))
	if nF == 0 {
		bg = f7
		dw = dw + f6
		goto es
	}
et:
	if bg == ca {
		goto eu
	}
	nG = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	f8 = base.I32_clz(nG)
	if aQ != 0 {
		goto ev
	}
ew:
	dy = 0 - (dw + int32(uint32(f8)>>3))
G:
	m.G0 = aR + 16
	f9 = dy
	goto F
eo:
	f3 = ar >> 31
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ar>>1 ^ f3 - f3
	ca = aR + 12
	dv = aR + 16
	goto er
ep:
	nD = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	nE = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	du = nD
	f5 = nE
	goto eq
eu:
	dx = 0
	if aQ == dx {
		dy = dx
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	dy = dx
	goto G
ev:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f8 & 7
	goto ew
bg:
	nS = base.B2i32(8 < uint32(cb))
	if 8 < uint32(cb) {
		ae = nS
		ay = am
		af = R
		goto e
	}
	cc = d + 120
	bo = 1
	goto bh
bi:
	ga = 1
	m.StepsLeft = b - 1
	nU = Fn4261(m, y, cc, ga, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == ga {
		i = f
		j = e
		k = cc
		l = y
		n = d
		s = bo
		o = R
		p = g
		q = S
		r = 13
		goto a
	}
	aS = nU
	goto bj
bk:
	aF = aS + 1
	switch aF {
	case 0:
		goto ex
	case 1:
		v = f
		x = e
		K = aS
		L = y
		c = d
		A = bo
		H = aF
		t = g
		z = S
		goto b
	default:
	}
	nX = base.B2i32(aS != 1)
	if aS != 1 {
		ae = nX
		ay = bo
		af = aF
		goto e
	}
	cE = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gc = base.B2i32(4611686018427387903 < uint64(cE))
	if 4611686018427387903 < uint64(cE) {
		ae = gc
		ay = cE
		af = aF
		goto e
	}
	hf = 1
	v = f
	x = e
	K = gc
	L = y
	c = d
	A = cE<<(uint(hf)%64) | hf
	H = aF
	t = g
	z = S
	goto b
ex:
	cD = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gb = base.B2i32(4611686018427387904 < uint64(cD))
	if 4611686018427387904 < uint64(cD) {
		ae = gb
		ay = cD
		af = aF
		goto e
	}
	he = 1
	v = f
	x = e
	K = gb
	L = y
	c = d
	A = he - cD<<(uint(he)%64)
	H = aF
	t = g
	z = S
	goto b
bl:
	v = f
	x = e
	K = ae
	L = y
	c = d
	A = base.I64_extend_i32_u(y)
	H = af
	t = g
	z = S
	goto b
bn:
	n0 = base.B2i32(w == 0)
	if w == 0 {
		ag = n0
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	ge = w & 2
	if ge != 0 {
		ag = ge
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(w)))
	gg = base.B2i32(gf&31 != 10)
	if gf&31 != 10 {
		ag = gg
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	dA = gg
	goto bo
bp:
	dB = 0
	n2 = m.G1
	if n2 == 2 {
		goto ey
	}
	cd = w
	aT = dB
	gh = dB
ez:
	oa = m.G1
	if oa == 2 {
		goto eA
	}
	gi = dB
eB:
	oh = m.G1
	if oh == 0 {
		goto eC
	}
	aU = gh
eD:
	oj = m.G1
	gk = 0
	if base.B2i32(oj == gk)|base.B2i32(gi == gk) != 0 {
		goto eE
	}
	at = cd
eF:
	om = m.G1
	if om == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oA = m.G1
	if oA == 1 {
		i = f
		j = e
		k = dA
		l = w
		n = d
		s = aI
		o = as
		p = g
		q = D
		r = 14
		goto a
	}
	cf = gs
	goto bq
ey:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 12
	n6 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	n8 = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	n9 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	cd = n7
	aT = n9
	gh = n8
	goto ez
eH:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = 0
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = cd
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = aU
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 12
	gs = 0
	goto H
eA:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	gi = og
	goto eB
eC:
	oi = m.G0
	gj = oi - 16
	m.G0 = gj
	aU = gj
	goto eD
eE:
	m.StepsLeft = b - 1
	ok = Fn7704(m, cd)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		goto eH
	}
	at = ok
	goto eF
eG:
	if at&1 != 0 {
		goto eI
	}
	gm = *(*int32)(unsafe.Add(a, uint32(at)))
	if gm&16384 == 0 {
		goto eJ
	}
	dD = at + 12
	gn = int32(uint32(gm)>>15) & 511
eK:
	ce = dD
	dE = gn<<2 + dD
eL:
	bh = dE
	dF = ce - dE
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bh) <= uint32(ce) {
		goto eN
	}
	gp = 4
	gq = bh - gp
	op = *(*int32)(unsafe.Add(a, uint32(gq)))
	if op == 0 {
		bh = gq
		dF = dF + gp
		goto eM
	}
eN:
	if bh == ce {
		goto eO
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	gr = base.I32_clz(oq)
	if aT != 0 {
		goto eP
	}
eQ:
	dH = 0 - (dF + int32(uint32(gr)>>3))
I:
	m.G0 = aU + 16
	gs = dH
	goto H
eI:
	gl = at >> 31
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = at>>1 ^ gl - gl
	ce = aU + 12
	dE = aU + 16
	goto eL
eJ:
	on = *(*int32)(unsafe.Add(a, uint32(at+16)))
	oo = *(*int32)(unsafe.Add(a, uint32(at+12)))
	dD = on
	gn = oo
	goto eK
eO:
	dG = 0
	if aT == dG {
		dH = dG
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	dH = dG
	goto I
eP:
	*(*int32)(unsafe.Add(a, uint32(aT))) = gr & 7
	goto eQ
br:
	oC = base.B2i32(8 < uint32(cf))
	if 8 < uint32(cf) {
		ag = oC
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	cg = d + 120
	bp = 1
	goto bs
bt:
	gt = 1
	m.StepsLeft = b - 1
	oE = Fn4261(m, w, cg, gt, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == gt {
		i = f
		j = e
		k = cg
		l = w
		n = d
		s = bp
		o = as
		p = g
		q = D
		r = 15
		goto a
	}
	aV = oE
	goto bu
bv:
	aG = aV + 1
	switch aG {
	case 0:
		goto eR
	case 1:
		v = f
		x = e
		K = aV
		L = w
		c = d
		A = bp
		H = aG
		t = g
		z = D
		goto b
	default:
	}
	oH = base.B2i32(aV != 1)
	if aV != 1 {
		ag = oH
		X = w
		an = bp
		ah = aG
		ai = D
		goto d
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gv = base.B2i32(4611686018427387903 < uint64(cG))
	if 4611686018427387903 < uint64(cG) {
		ag = gv
		X = w
		an = cG
		ah = aG
		ai = D
		goto d
	}
	hh = 1
	v = f
	x = e
	K = gv
	L = w
	c = d
	A = cG<<(uint(hh)%64) | hh
	H = aG
	t = g
	z = D
	goto b
eR:
	cF = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gu = base.B2i32(4611686018427387904 < uint64(cF))
	if 4611686018427387904 < uint64(cF) {
		ag = gu
		X = w
		an = cF
		ah = aG
		ai = D
		goto d
	}
	hg = 1
	v = f
	x = e
	K = gu
	L = w
	c = d
	A = hg - cF<<(uint(hg)%64)
	H = aG
	t = g
	z = D
	goto b
bw:
	hi = an
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	qH = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = qH
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	ch = c + 32
	ci = c + 40
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn10413(m, v, t, ci, ch, x)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		i = v
		j = x
		k = ch
		l = ci
		n = c
		s = A
		o = H
		p = t
		q = z
		r = 16
		goto a
	}
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	hj = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hj
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = hj
	cj = c + 24
	ck = c + 72
	aj = c + 16
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn10399(m, ck, cj, aj)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		i = v
		j = x
		k = cj
		l = ck
		n = c
		s = A
		o = aj
		p = t
		q = z
		r = 17
		goto a
	}
	goto bF
bG:
	hk = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = hk
	gw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	cl = base.B2i32(gw == 1)
	I = gw
	az = hk
	goto bH
bI:
	if cl != 0 {
		gS = cl
		gT = I
		a3 = az
		goto b3
	}
	dJ = base.B2i32(I == 0)
	goto bJ
bK:
	if dJ != 0 {
		au = I
		goto r
	}
	if I&3 != 0 {
		au = I
		goto r
	}
	oS = *(*int32)(unsafe.Add(a, uint32(I)))
	if oS&31 != 15 {
		au = I
		goto r
	}
	oT = *(*int32)(unsafe.Add(a, uint32(I+16)))
	gx = base.B2i32(oT == 3)
	if gx == 0 {
		goto eS
	}
	oU = *(*int32)(unsafe.Add(a, uint32(I+12)))
	au = oU
r:
	gy = 0
	gz = base.B2i32(au&1 == gy)
	if gz == gy {
		goto eT
	}
	cm = base.B2i32(au == 0)
	J = au
	goto bL
eS:
	hl = base.I64_extend_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hl
	aZ = gx
	a0 = I
	a2 = hl
	goto f
eT:
	hm = base.I64_extend_i32_s(au)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hm
	aZ = gz
	a0 = au
	a2 = hm
	goto f
bM:
	if cm != 0 {
		bj = cm
		bq = az
		goto h
	}
	gA = J & 2
	if gA != 0 {
		bj = gA
		bq = az
		goto h
	}
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	gC = base.B2i32(gB&31 != 10)
	if gB&31 != 10 {
		bj = gC
		bq = az
		goto h
	}
	dK = gC
	goto bN
bO:
	dL = 0
	oX = m.G1
	if oX == 2 {
		goto eU
	}
	cn = J
	aW = dL
	gD = dL
eV:
	o5 = m.G1
	if o5 == 2 {
		goto eW
	}
	gE = dL
eX:
	pc = m.G1
	if pc == 0 {
		goto eY
	}
	aX = gD
eZ:
	pe = m.G1
	gG = 0
	if base.B2i32(pe == gG)|base.B2i32(gE == gG) != 0 {
		goto e0
	}
	av = cn
e1:
	ph = m.G1
	if ph == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	pv = m.G1
	if pv == 1 {
		i = v
		j = x
		k = dK
		l = J
		n = c
		s = az
		o = aj
		p = t
		q = z
		r = 18
		goto a
	}
	cp = gN
	goto bP
eU:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 12
	o1 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(dM)))
	o3 = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	cn = o2
	aW = o4
	gD = o3
	goto eV
e3:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = 0
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cn
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = aX
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 12
	gN = 0
	goto J
eW:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	gE = pb
	goto eX
eY:
	pd = m.G0
	gF = pd - 16
	m.G0 = gF
	aX = gF
	goto eZ
e0:
	m.StepsLeft = b - 1
	pf = Fn7704(m, cn)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		goto e3
	}
	av = pf
	goto e1
e2:
	if av&1 != 0 {
		goto e4
	}
	gI = *(*int32)(unsafe.Add(a, uint32(av)))
	if gI&16384 == 0 {
		goto e5
	}
	dN = av + 12
	gJ = int32(uint32(gI)>>15) & 511
e6:
	co = dN
	dO = gJ<<2 + dN
e7:
	bi = dO
	dP = co - dO
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) <= uint32(co) {
		goto e9
	}
	gK = 4
	gL = bi - gK
	pk = *(*int32)(unsafe.Add(a, uint32(gL)))
	if pk == 0 {
		bi = gL
		dP = dP + gK
		goto e8
	}
e9:
	if bi == co {
		goto fa
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bi-4)))
	gM = base.I32_clz(pl)
	if aW != 0 {
		goto fb
	}
fc:
	dR = 0 - (dP + int32(uint32(gM)>>3))
K:
	m.G0 = aX + 16
	gN = dR
	goto J
e4:
	gH = av >> 31
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = av>>1 ^ gH - gH
	co = aX + 12
	dO = aX + 16
	goto e7
e5:
	pi = *(*int32)(unsafe.Add(a, uint32(av+16)))
	pj = *(*int32)(unsafe.Add(a, uint32(av+12)))
	dN = pi
	gJ = pj
	goto e6
fa:
	dQ = 0
	if aW == dQ {
		dR = dQ
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	dR = dQ
	goto K
fb:
	*(*int32)(unsafe.Add(a, uint32(aW))) = gM & 7
	goto fc
bQ:
	px = base.B2i32(8 < uint32(cp))
	if 8 < uint32(cp) {
		bj = px
		bq = az
		goto h
	}
	cq = c + 120
	cH = 1
	goto bR
bS:
	gO = 1
	m.StepsLeft = b - 1
	pz = Fn4261(m, J, cq, gO, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == gO {
		i = v
		j = x
		k = cq
		l = J
		n = c
		s = cH
		o = aj
		p = t
		q = z
		r = 19
		goto a
	}
	aY = pz
	goto bT
bU:
	switch aY + 1 {
	case 0:
		goto fd
	case 1:
		gR = aY
		d6 = cH
		goto L
	default:
	}
	pC = base.B2i32(aY != 1)
	if aY != 1 {
		dT = pC
		goto s
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	gQ = base.B2i32(4611686018427387903 < uint64(d5))
	if 4611686018427387903 < uint64(d5) {
		dT = gQ
		goto s
	}
	hp = 1
	hq = d5<<(uint(hp)%64) | hp
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hq
	aZ = gQ
	a0 = J
	a2 = hq
	goto f
L:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d6
	aZ = gR
	a0 = J
	a2 = d6
	goto f
s:
	gR = dT
	d6 = base.I64_extend_i32_u(J)
	goto L
fd:
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	gP = base.B2i32(4611686018427387904 < uint64(d4))
	if 4611686018427387904 < uint64(d4) {
		dT = gP
		goto s
	}
	hn = 1
	ho = hn - d4<<(uint(hn)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ho
	aZ = gP
	a0 = J
	a2 = ho
	goto f
bV:
	hr = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hr
	hs = hr
	goto bW
bX:
	qI = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = qI
	ht = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = ht
	cr = c + 8
	cs = c + 120
	d7 = ht
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn10400(m, cs, cr, c)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		i = v
		j = x
		k = cr
		l = cs
		n = c
		s = d7
		o = aj
		p = t
		q = z
		r = 20
		goto a
	}
	goto b0
b1:
	hu = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = hu
	hv = hu
	goto b2
b4:
	*(*int64)(unsafe.Add(a, uint32(t))) = a3
	gU = base.I32_wrap_i64(a3)
	ct = gU & 1
	aw = gU
	goto b5
b6:
	if ct != 0 {
		bk = ct
		goto l
	}
	pK = base.B2i32(aw == 0)
	if aw == 0 {
		bk = pK
		goto l
	}
	dU = aw & 2
	if dU != 0 {
		bk = dU
		goto l
	}
	dV = dU
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5669(m, x, aw)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		i = v
		j = x
		k = dV
		l = aw
		n = c
		s = a3
		o = aj
		p = t
		q = z
		r = 21
		goto a
	}
	goto b9
ca:
	pO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = pO
	pP = *(*int32)(unsafe.Add(a, _consts[83]))
	bl = pP
	goto cb
cc:
	gV = pQ
	goto cd
ce:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(h == 22) != 0 {
		goto fe
	}
	dW = bl
ff:
	pU = m.G1
	if pU == 0 {
		goto fg
	}
fh:
	cu = dW
	goto cf
fe:
	m.StepsLeft = b - 1
	pS = Fn10027(m, 25329253, 4)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		i = v
		j = bl
		k = bk
		l = aw
		n = c
		s = a3
		o = aj
		p = t
		q = z
		r = 22
		goto a
	}
	dW = pS
	goto ff
fg:
	*(*int32)(unsafe.Add(a, _consts[83])) = dW
	goto fh
cg:
	dX = 1
	dY = c + 120
	cv = t + 28
	goto ch
ci:
	pX = m.G1
	if pX == 2 {
		goto fi
	}
	cx = v
	dZ = cu
	d0 = 1
	d1 = dY
fj:
	p6 = m.G1
	p7 = m.G1
	if p7 == 2 {
		goto fk
	}
	gW = 0
fl:
	if base.B2i32(p6 == 0)|base.B2i32(gW == 0) != 0 {
		goto fm
	}
	gY = cx
fn:
	qg = m.G1
	if qg == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qq = m.G1
	if qq == 1 {
		i = v
		j = cu
		k = dX
		l = dY
		n = c
		s = a3
		o = aj
		p = cv
		q = z
		r = 23
		goto a
	}
	d2 = gZ
	goto cj
fi:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 16
	p1 = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(p1)))
	p2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	p3 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = p2
	dZ = p3
	d0 = p4
	d1 = p5
	goto fj
fp:
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = gX
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 4
	qm = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = d1
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 16
	gZ = 0
	goto M
fk:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	gW = qd
	goto fl
fm:
	gX = 0
	m.StepsLeft = b - 1
	qe = Fn10930(m, cx, dZ, d0, d1, 10, gX)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		goto fp
	}
	gY = qe
	goto fn
fo:
	gZ = gY
	goto M
ck:
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if d2&-3 != 0 {
		goto fq
	}
	g0 = 0
fr:
	if d2 != 10 {
		goto fs
	}
	g1 = 0
ft:
	qt = qs&63999 | g1
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(qt)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 108
	goto cl
fq:
	g0 = 512
	goto fr
fs:
	g1 = g0
	goto ft
cn:
	m.G0 = g3 + 128
	m.StepsLeft = b
	return g2
}
func Fn11190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, k1, k2, k3, k4, k5, K, k6, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li, w, S, e, d, gt, gu, gv, gw, dF, C, D, E int32
	var F, lj, lk, ll, lm, ln, lo, lp, f, lq, lr, gx, dG, c, ls, gy int32
	var b1, az, gz, lt, b2, lu, gA, lv, b3, G, b4, H, lw, b5, lx, ly int32
	var dH, dI, lz, gB, lA, b6, lB, dJ, lC, aY, ah, lD, lE, lF, ai, dK int32
	var lG, gC, lH, gD, b7, T, aj, lI, dL, lJ, lK, lL, lM, lN, aZ, lO int32
	var lP, lQ, lR, lS, a0, ak, b8, gE, dM, lT, lU, lV, lW, lX, lY, lZ int32
	var dN, l4, l5, gF, L, l6, gG, l7, gH, dO, l8, l9, dP, gI, ma, b9 int32
	var mb, dQ, gJ, mc, md, dR, me, mf, gK, mg, dS, mh, gL, gM, gN, gO int32
	var mi, gP, gQ, gR, mj, mk, ml, mm, mn, mo, a1, mp, mq, mr, gS, gT int32
	var ms, ca, mt, cb, mu, mv, dT, dU, mw, mx, my, mz, mA, mB, gU, mC int32
	var mD, cc, dV, mE, mF, mG, mH, mI, mJ, mK, mL, gV, mM, mN, gW, mO int32
	var mP, mQ, mR, mS, mT, mU, gX, mV, mW, mX, gY, mY, dW, mZ, cd, m0 int32
	var m1, dX, m2, m3, a2, ce, m4, cf, m5, m6, m7, m8, m9, a3, na, nb int32
	var nc, nd, ne, dY, cg, gZ, dZ, g0, nf, ng, nh, ni, nj, nk, nl, d0 int32
	var nm, g1, d1, d2, d3, nn, g2, no, np, aA, nq, g3, nr, ns, g4, d4 int32
	var nt, g5, nu, nv, g6, g7, g8, nw, nx, ny, nz, nA, nB, a4, nC, nD int32
	var nE, g9, nF, ch, nG, ha, nH, nI, nJ, nK, nL, d5, nM, nN, nO, d6 int32
	var d7, hb, nP, nQ, nR, nS, nT, nU, nV, d8, nW, nX, a5, nY, ci, cj int32
	var nZ, hc, n0, n1, hd, n2, ck, n3, d9, n4, n5, he, n6, hf, hg, n7 int32
	var n8, n9, oa, ob, oc, ea, od, oe, of, hh, og, eb, oh, hi, hj, hk int32
	var hl, oi, oj, x, a6, aB, ar, ok, cl, ol, hm, om, on, oo, op, oq int32
	var ec, or, os, ot, cm, cn, ed, ou, ov, ow, ox, oy, oz, oA, ee, oB int32
	var hn, ho, oC, oD, ef, oE, oF, oG, oH, hp, hq, oI, hr, oJ, hs, ht int32
	var oK, oL, oM, oN, oO, oP, eg, oQ, oR, oS, oT, oU, eh, oV, hu, hv int32
	var co, aC, a7, oW, oX, oY, oZ, hw, o0, cp, o1, cq, o2, o3, o4, o5 int32
	var o6, a8, o7, o8, o9, pa, pb, ei, cr, hx, ej, hy, pc, pd, pe, pf int32
	var pg, ph, pi, ek, pj, hz, el, em, en, pk, hA, pl, pm, aD, pn, hB int32
	var po, pp, hC, eo, pq, hD, pr, ps, hE, hF, hG, pt, pu, pv, pw, px int32
	var py, a9, pz, pA, pB, hH, pC, I, pD, ep, hI, U, hJ, Y, Z, hK int32
	var aa, hL, V, N, pE, hM, eq, aE, pF, pG, pH, hN, hO, pI, ba, as int32
	var pJ, hP, pK, hQ, pL, pM, hR, hS, pN, pO, hT, cs, pP, hU, pQ, pR int32
	var pS, pT, pU, er, pV, pW, pX, es, bb, et, pY, pZ, p0, p1, p2, p3 int32
	var p4, eu, p5, p6, ct, p7, hV, hW, p8, p9, cu, qa, qb, ev, qc, qd int32
	var hX, qe, hY, qf, hZ, h0, h1, qg, qh, qi, qj, qk, ql, ew, qm, qn int32
	var qo, h2, qp, h3, qq, qr, qs, bc, qt, h4, qu, qv, qw, qx, qy, ex int32
	var qz, qA, qB, ey, ez, h5, qC, qD, qE, qF, qG, qH, qI, eA, qJ, qK int32
	var bd, qL, cv, cw, qM, h6, qN, qO, h7, qP, cx, qQ, eB, qR, qS, h8 int32
	var qT, h9, ia, qU, qV, qW, qX, qY, qZ, eC, q0, q1, q2, ib, q3, eD int32
	var q4, cy, at, eE, q5, ic, be, cz, q6, q7, q8, q9, ra, rb, rc, rd int32
	var re, cA, rf, rg, rh, ri, rj, rk, rl, rm, id, ie, rn, ro, ig, rp int32
	var rq, rr, rs, rt, ru, ih, rv, rw, rx, ry, rz, ii, rA, ij, bf, rB int32
	var cB, rC, eF, bg, rD, eG, ik, rE, rF, eH, il, rG, rH, eI, im, rI int32
	var rJ, in, cC, rK, eJ, eK, aF, bh, rL, io, rM, ip, rN, rO, rP, rQ int32
	var rR, eL, rS, rT, rU, eM, bi, eN, rV, rW, rX, rY, rZ, r0, r1, eO int32
	var r2, r3, cD, r4, iq, ir, r5, r6, cE, r7, r8, eP, r9, sa, is, sb int32
	var it, sc, iu, iv, iw, sd, se, sf, sg, sh, si, eQ, sj, sk, sl, ix int32
	var sm, eR, sn, eS, so, sp, sq, sr, ss, eT, st, su, sv, eU, ac, iy int32
	var sw, sx, sy, sz, sA, sB, sC, eV, sD, sE, eW, iz, cF, sF, sG, sH int32
	var iA, sI, sJ, eX, sK, cG, sL, sM, iB, sN, iC, sO, iD, iE, sP, sQ int32
	var sR, sS, sT, sU, eY, sV, sW, sX, iF, sY, iG, sZ, iH, eZ, e0, e1 int32
	var s0, iI, e2, e3, e4, e5, e6, e7, e8, e9, fa, s1, s2, cH, s3, s4 int32
	var s5, O, fb, fc, bj, au, y, W, z, A, B, s6, iJ, s7, bk, v int32
	var s8, iK, s9, ta, bl, iL, X, fd, tb, cI, tc, td, te, tf, tg, fe int32
	var th, ti, tj, al, bm, iM, tk, tl, tm, tn, to, tp, tq, ff, tr, aG int32
	var ts, tt, iN, iO, iP, cJ, cK, tu, fg, iQ, tv, iR, tw, tx, ty, iS int32
	var tz, iT, tA, cL, cM, tB, iU, tC, tD, iV, iW, iX, tE, tF, tG, tH int32
	var tI, tJ, fh, tK, tL, tM, iY, tN, P, tO, iZ, cN, tP, i0, tQ, i1 int32
	var cO, tR, fi, tS, tT, tU, tV, tW, bn, tX, tY, tZ, t0, t1, bo, am int32
	var cP, i2, fj, t2, t3, t4, t5, t6, t7, t8, fk, t9, ua, i3, Q, ub int32
	var i4, uc, i5, fl, ud, ue, fm, i6, uf, cQ, ug, fn, i7, uh, ui, fo int32
	var uj, uk, i8, ul, fp, um, i9, ja, jb, jc, un, jd, je, jf, uo, up int32
	var uq, ur, us, ut, bp, uu, uv, uw, jg, ux, an, uy, cR, uz, uA, fq int32
	var fr, uB, uC, uD, uE, uF, uG, jh, uH, uI, cS, fs, uJ, uK, uL, uM int32
	var uN, uO, uP, uQ, ji, uR, uS, jj, uT, uU, uV, uW, uX, uY, uZ, jk int32
	var u0, u1, u2, jl, u3, ft, u4, cT, u5, u6, fu, u7, u8, bq, cU, u9 int32
	var cV, va, vb, vc, vd, ve, br, vf, vg, vh, vi, vj, fv, cW, jm, fw int32
	var jn, vk, vl, vm, vn, vo, vp, vq, fx, vr, jo, fy, fz, fA, vs, jp int32
	var vt, vu, aH, vv, jq, vw, vx, jr, fB, vy, js, vz, vA, jt, ju, jv int32
	var vB, vC, vD, vE, vF, vG, bs, vH, vI, vJ, jw, vK, cX, vL, jx, vM int32
	var vN, vO, vP, vQ, fC, vR, vS, vT, fD, fE, jy, vU, vV, vW, vX, vY int32
	var vZ, v0, fF, v1, v2, bt, v3, cY, cZ, v4, jz, v5, v6, jA, v7, c0 int32
	var v8, fG, v9, wa, jB, wb, jC, jD, wc, wd, we, wf, wg, wh, fH, wi int32
	var wj, wk, jE, wl, fI, wm, J, av, bu, wn, jF, wo, bv, ad, wp, wq int32
	var wr, ao, ws, c1, wt, fJ, fK, wu, wv, fL, ww, jG, fM, c2, fN, aI int32
	var wx, fO, fP, wy, wz, fQ, wA, jH, wB, bw, aJ, wC, wD, wE, aw, wF int32
	var jI, c3, wG, wH, wI, wJ, jJ, c4, fR, bx, by, bz, bA, wK, wL, wM int32
	var bB, fS, bC, wN, c5, wO, wP, wQ, wR, wS, bD, wT, wU, wV, wW, wX int32
	var fT, c6, jK, fU, jL, wY, wZ, w0, w1, w2, w3, w4, fV, w5, jM, fW int32
	var fX, fY, w6, jN, w7, w8, aK, w9, jO, xa, xb, jP, fZ, xc, jQ, xd int32
	var xe, jR, jS, jT, xf, xg, xh, xi, xj, xk, bE, xl, xm, xn, jU, xo int32
	var c7, xp, jV, xq, xr, xs, xt, xu, f0, xv, xw, xx, f1, f2, jW, xy int32
	var xz, xA, xB, xC, xD, xE, f3, xF, xG, bF, xH, c8, c9, xI, jX, xJ int32
	var xK, jY, xL, da, xM, f4, xN, xO, jZ, xP, j0, j1, xQ, xR, xS, xT int32
	var xU, xV, f5, xW, xX, xY, j2, xZ, f6, x0, aL, j3, aM, db, aN, aO int32
	var aP, aQ, aR, aS, aT, x1, j4, x2, x3, x4, bG, dc, x5, dd, x6, x7 int32
	var x8, x9, ya, bH, yb, yc, yd, ye, yf, f7, de, j5, f8, j6, yg, yh int32
	var yi, yj, yk, yl, ym, f9, yn, j7, ga, gb, gc, yo, j8, yp, yq, aU int32
	var yr, j9, ys, yt, ka, gd, yu, kb, yv, yw, kc, kd, ke, yx, yy, yz int32
	var yA, yB, yC, bI, yD, yE, yF, kf, yG, df, yH, kg, yI, yJ, yK, yL int32
	var yM, ge, yN, yO, yP, gf, gg, kh, yQ, yR, yS, yT, yU, yV, yW, gh int32
	var yX, yY, bJ, yZ, dg, dh, y0, ki, y1, y2, kj, y3, di, y4, gi, y5 int32
	var y6, kk, y7, kl, km, y8, y9, za, zb, zc, zd, gj, ze, zf, zg, kn int32
	var zh, ko, kp, kq, kr, gk, ks, kt, ku, kv, kw, kx, ky, zi, bK, gl int32
	var ae, bL, aV, af, bM, bN, bO, bP, bQ, bR, bS, bT, zj, zk, dj, zl int32
	var zm, zn, zo, zp, zq, kz, zr, zs, dk, gm, zt, zu, zv, zw, zx, zy int32
	var zz, zA, kA, zB, zC, kB, zD, zE, zF, zG, zH, zI, zJ, kC, zK, zL int32
	var zM, kD, zN, gn, zO, dl, zP, zQ, zR, kE, kF, kG, kH, kI, gp, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, zS, zT, kR, aW, kS, bU, bV, bW, dm int32
	var ax, kT, dn, do, dp, dq, dr, ds, zU, kU, zV, dt, bX, zW, zX, zY int32
	var ay, zZ, kV, gq, z0, z1, z2, z3, kW, kX, ag, gr, du, dv, bY, aX int32
	var dw, dx, dy, dz, dA, dB, dC, dD, z4, dE, z5, z6, z7, z8, z9, Aa int32
	var Ab, Ac, Ad, Ae, Af, Ag, gs, Ah, Ai, Aj, Ak, Al, Am, An, Ao, kY int32
	var Ap, Aq, Ar, As, At, Au, Av, kZ, Aw, Ax, Ay, Az, AA, AB, AC, ap int32
	var aq, AD, k0, bZ, b0, AE, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, AF, AG, AH, AI, AJ, AK, R, AL, AM, AN int32
	var AO, AP int64
	ab = 0
	k1 = m.G1
	if k1 == 2 {
		goto al
	}
	w = l0
	S = l1
	e = l2
	d = l3
	gt = ab
	gu = ab
	gv = ab
	gw = ab
	dF = ab
	C = ab
	D = ab
	E = ab
	F = ab
am:
	lj = m.G1
	if lj == 2 {
		goto an
	}
	f = ab
ao:
	lq = m.G1
	if lq == 0 {
		goto ap
	}
	dG = gt
	c = gu
aq:
	ls = m.G1
	if ls == 0 {
		goto ar
	}
	b3 = dG
	G = gv
	b4 = gw
	H = dF
as:
	lw = m.G1
	if lw == 0 {
		goto at
	}
	b5 = b3
au:
	lx = m.G1
	if lx == 0 {
		goto av
	}
	dI = b5
aw:
	lz = m.G1
	gB = 0
	if base.B2i32(lz == gB)|base.B2i32(f == gB) != 0 {
		goto ax
	}
ay:
	b6 = dI
g:
	lB = m.G1
	if lB != 0 {
		goto az
	}
	dJ = G
aA:
	lC = m.G1
	if lC == 0 {
		goto aB
	}
	b7 = S
	T = dJ
	aj = b4
aC:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(f == 1) != 0 {
		goto aD
	}
	ca = b7
aE:
	mt = m.G1
	if mt == 0 {
		goto aF
	}
	cb = ca
aG:
	mu = m.G1
	if mu == 0 {
		goto aH
	}
	dU = cb
aI:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(f == 2) != 0 {
		goto aJ
	}
	dW = dU
aK:
	mZ = m.G1
	if mZ == 0 {
		goto aL
	}
	cd = dW
aM:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(f == 3) != 0 {
		goto aN
	}
aO:
	dX = cd
i:
	m2 = m.G1
	if m2 == 0 {
		goto aP
	}
	a2 = w
	ce = dX
aQ:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(f == 4) != 0 {
		goto aR
	}
	ch = ce
aS:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(f == 5) != 0 {
		goto aT
	}
	eb = a2
aU:
	oh = m.G1
	if oh == 0 {
		goto aV
	}
	hi = eb
	hj = ch
	hk = T
	hl = aj
aW:
	oi = m.G1
	if oi == 0 {
		goto aX
	}
aY:
	x = hi
	a6 = hj
	aB = hk
	ar = hl
c:
	ok = m.G1
	if ok != 0 {
		goto aZ
	}
	cl = c + 124
a0:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(f == 6) != 0 {
		goto a1
	}
a2:
	oU = m.G1
	if oU == 0 {
		goto a3
	}
	co = cl
	aC = aB
	a7 = ar
a4:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(f == 7) != 0 {
		goto a5
	}
a6:
	oY = m.G1
	if oY == 0 {
		goto a7
	}
	cp = co
a8:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(f == 8) != 0 {
		goto a9
	}
	I = H
ba:
	pD = m.G1
	if pD == 0 {
		goto bb
	}
	hI = aC
	U = C
	hJ = D
	Y = E
	Z = F
bc:
	hK = cp
	aa = hI
	hL = G
	V = a7
	N = hJ
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = m.G1
	if pE == 0 {
		goto be
	}
	eq = hK
	aE = hL
bf:
	pF = m.G1
	if pF == 0 {
		goto bg
	}
	ba = eq
	as = aE
bh:
	pJ = m.G1
	if ba != 0 {
		goto bi
	}
	hP = 1
bj:
	if hP != 0 {
		goto bk
	}
	hS = ba
bl:
	pN = m.G1
	if pN == 0 {
		goto bm
	}
	cs = hS
bn:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(f == 10) != 0 {
		goto bo
	}
	h3 = cs
bp:
	qq = m.G1
	if qq == 0 {
		goto bq
	}
	bc = h3
br:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(f == 11) != 0 {
		goto bs
	}
	eD = aa
bt:
	q4 = m.G1
	if q4 == 0 {
		kp = x
		kq = bc
		kr = e
		gk = eD
		ks = as
		kt = V
		ku = I
		kv = U
		kw = N
		kx = Y
		ky = Z
		goto bu
	}
	cy = bc
	at = eD
	eE = as
j:
	q5 = m.G1
	if q5 == 0 {
		goto bv
	}
	be = cy
	cz = eE
bw:
	q6 = m.G1
	if q6|cz == 0 {
		bf = be >> 1
		goto bx
	}
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(f == 12) != 0 {
		goto by
	}
	ij = be
bz:
	bf = ij
bx:
	rB = m.G1
	if rB == 0 {
		goto bA
	}
	aF = bf
	bh = cz
bB:
	rL = m.G1
	if bh != 0 {
		goto bC
	}
	io = 1
bD:
	if io != 0 {
		goto bE
	}
	eZ = aF
	e0 = bh
	e1 = N
bF:
	s0 = m.G1
	if s0 == 0 {
		goto bG
	}
	iI = x
	e2 = eZ
	e3 = at
	e4 = e0
	e5 = V
	e6 = I
	e7 = U
	e8 = e1
	e9 = Y
	fa = Z
bH:
	s1 = m.G1
	if s1 == 0 {
		goto bI
	}
	cH = iI
bJ:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(f == 15) != 0 {
		goto bK
	}
bL:
	s5 = m.G1
	if s5 == 0 {
		goto bM
	}
	O = cH
	fb = e2
	fc = e3
	bj = e4
	au = e5
	y = e6
	W = e7
	z = e8
	A = e9
	B = fa
k:
	s6 = m.G1
	if s6 == 0 {
		goto bN
	}
	bk = fb
	v = fc
bO:
	s8 = m.G1
	if s8 == 0 {
		goto bP
	}
	X = bk
	fd = bj
bQ:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(f == 16) != 0 {
		goto bR
	}
	P = au
bS:
	tO = m.G1
	if tO == 0 {
		goto bT
	}
	cN = fd
bU:
	tP = m.G1
	if tP == 0 {
		goto bV
	}
	cO = cN
bW:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(f == 17) != 0 {
		goto bX
	}
	an = cO
bY:
	uy = m.G1
	if uy == 0 {
		goto bZ
	}
	cR = O
b0:
	uz = m.G1
	if uz == 0 {
		goto b1
	}
	fr = cR
b2:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(f == 18) != 0 {
		goto b3
	}
	ft = fr
b4:
	u4 = m.G1
	if u4 == 0 {
		goto b5
	}
	cT = ft
b6:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(f == 19) != 0 {
		goto b7
	}
b8:
	fu = cT
l:
	u7 = m.G1
	if u7 == 0 {
		goto b9
	}
	bq = fu
	cU = X
ca:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(f == 20) != 0 {
		goto cb
	}
	cX = cU
cc:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(f == 21) != 0 {
		goto cd
	}
	fI = bq
ce:
	wm = m.G1
	if wm == 0 {
		goto cf
	}
	J = fI
	av = cX
	bu = an
d:
	wn = m.G1
	if wn == 0 {
		goto cg
	}
	bv = bu
	ad = W
ch:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(f == 22) != 0 {
		goto ci
	}
	ao = P
cj:
	ws = m.G1
	if ws == 0 {
		goto ck
	}
	c1 = av
cl:
	wt = m.G1
	if wt == 0 {
		goto cm
	}
	fK = c1
cn:
	wu = m.G1
	if base.B2i32(wu == 0)|base.B2i32(f == 23) != 0 {
		goto co
	}
cp:
	fL = fK
m:
	ww = m.G1
	if ww == 0 {
		goto cq
	}
	c2 = fL
	fN = bv
	aI = ao
cr:
	wx = m.G1
	if wx == 0 {
		goto cs
	}
	fP = c2
ct:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(f == 24) != 0 {
		goto cu
	}
cv:
	fQ = fP
n:
	wA = m.G1
	if wA == 0 {
		goto cw
	}
	bw = fQ
	aJ = fN
cx:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(f == 25) != 0 {
		goto cy
	}
	aw = aI
cz:
	wF = m.G1
	if wF == 0 {
		goto cA
	}
	c3 = e
cB:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(f == 26) != 0 {
		goto cC
	}
cD:
	wI = m.G1
	if wI == 0 {
		goto cE
	}
	c4 = J
	fR = bw
	bx = c3
	by = aJ
	bz = aw
	bA = ad
o:
	wK = m.G1
	if wK == 0 {
		goto cF
	}
	bB = c4
	fS = fR
	bC = v
cG:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(f == 27) != 0 {
		goto cH
	}
	c7 = fS
cI:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(f == 28) != 0 {
		goto cJ
	}
	f6 = bB
cK:
	x0 = m.G1
	if x0 == 0 {
		goto cL
	}
	aL = f6
	j3 = c7
	aM = bx
	db = bC
	aN = by
	aO = bz
	aP = y
	aQ = bA
	aR = z
	aS = A
	aT = B
cM:
	x1 = m.G1
	if x1 == 0 {
		goto cN
	}
	bG = j3
	dc = db
cO:
	x5 = m.G1
	if base.B2i32(x5 == 0)|base.B2i32(f == 29) != 0 {
		goto cP
	}
	df = dc
cQ:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(f == 30) != 0 {
		goto cR
	}
	ko = df
cS:
	kp = aL
	kq = bG
	kr = aM
	gk = ko
	ks = aN
	kt = aO
	ku = aP
	kv = aQ
	kw = aR
	kx = aS
	ky = aT
bu:
	zi = m.G1
	if zi == 0 {
		goto cT
	}
cU:
	bK = kp
	gl = kq
	ae = kr
	bL = d
	aV = gk
	af = c
	bM = f
	bN = ks
	bO = kt
	bP = ku
	bQ = kv
	bR = kw
	bS = kx
	bT = ky
p:
	zj = m.G1
	if zj == 0 {
		goto cV
	}
	dj = gl
cW:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(bM == 31) != 0 {
		goto cX
	}
	gn = bK
cY:
	zO = m.G1
	if zO == 0 {
		goto cZ
	}
	dl = gn
c0:
	zP = m.G1
	if base.B2i32(zP == 0)|base.B2i32(bM == 32) != 0 {
		goto c1
	}
c2:
	zR = m.G1
	if zR == 0 {
		goto c3
	}
	kE = dl
	kF = dj
	kG = ae
	kH = bL
	kI = aV
	gp = af
	kJ = bM
	kK = bN
	kL = bO
	kM = bP
	kN = bQ
	kO = bR
	kP = bS
	kQ = bT
c4:
	zS = m.G1
	if zS != 0 {
		goto c5
	}
	zT = *(*int32)(unsafe.Add(a, uint32(gp)+148))
	kR = zT
c6:
	aW = kE
	kS = kF
	bU = kG
	bV = kH
	bW = gp
	dm = kJ
	ax = kK
	kT = kL
	dn = kM
	do = kN
	dp = kO
	dq = kP
	dr = kQ
	ds = kR
c7:
	zU = m.G1
	if zU == 0 {
		goto c8
	}
	dt = kS
	bX = kT
c9:
	zW = m.G1
	if base.B2i32(zW == 0)|base.B2i32(dm == 33) != 0 {
		goto da
	}
	ay = ds
db:
	zZ = m.G1
	if zZ == 0 {
		goto dc
	}
	gq = dt
dd:
	z0 = m.G1
	if base.B2i32(z0 == 0)|base.B2i32(dm == 34) != 0 {
		goto de
	}
df:
	z2 = m.G1
	if z2 == 0 {
		goto dg
	}
	kX = gq
dh:
	ag = aW
	gr = kX
	du = bU
	dv = bV
	bY = ay
	aX = bW
	dw = dm
	dx = ax
	dy = bX
	dz = dn
	dA = do
	dB = dp
	dC = dq
	dD = dr
q:
	z4 = m.G1
	if z4 != 0 {
		goto di
	}
	dE = base.B2i32(ag == 0)
dj:
	z5 = m.G1
	if z5 == 0 {
		goto dk
	}
dl:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(dw == 35) != 0 {
		goto dm
	}
e:
	z9 = m.G1
	if base.B2i32(z9 == 0)|base.B2i32(dw == 36) != 0 {
		goto dn
	}
do:
	AC = m.G1
	if AC == 0 {
		goto dp
	}
	ap = bY
	aq = aX
b:
	AD = m.G1
	if AD != 0 {
		goto dq
	}
	k0 = 0
dr:
	bZ = k0
	b0 = aq
f:
	AE = m.G1
	if AE == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 52
	k5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(K)))
	k7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	la = *(*int32)(unsafe.Add(a, uint32(K)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(K)+24))
	lc = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ld = *(*int32)(unsafe.Add(a, uint32(K)+32))
	le = *(*int32)(unsafe.Add(a, uint32(K)+36))
	lf = *(*int32)(unsafe.Add(a, uint32(K)+40))
	lg = *(*int32)(unsafe.Add(a, uint32(K)+44))
	lh = *(*int32)(unsafe.Add(a, uint32(K)+48))
	li = *(*int32)(unsafe.Add(a, uint32(K)+4))
	w = k6
	S = li
	e = k7
	d = k8
	gt = k9
	gu = la
	gv = lb
	gw = lc
	dF = ld
	C = le
	D = lf
	E = lg
	F = lh
	goto am
a:
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = u
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 4
	AK = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = t
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN + 52
	m.StepsLeft = b
	return 0
an:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	f = lp
	goto ao
ap:
	lr = m.G0
	gx = lr - 160
	m.G0 = gx
	dG = w
	c = gx
	goto aq
ar:
	gy = dG
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(gy+20)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	gz = base.B2i32(az == 3)
	if az == 3 {
		goto du
	}
	switch az - 1 {
	case 0, 1:
		O = w
		fb = S
		fc = b1
		bj = gz
		au = az
		y = dF
		W = C
		z = D
		A = E
		B = F
		goto k
	default:
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	lu = base.B2i32(b2 == 0)
	if b2 == 0 {
		O = w
		fb = S
		fc = lu
		bj = gz
		au = az
		y = b2
		W = C
		z = D
		A = E
		B = F
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w+20)))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	b3 = lv
	G = gA
	b4 = az
	H = b2
	goto as
du:
	lt = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	gy = lt
	goto dt
at:
	if b3 != 0 {
		iI = w
		e2 = S
		e3 = b3
		e4 = G
		e5 = b4
		e6 = H
		e7 = C
		e8 = D
		e9 = E
		fa = F
		goto bH
	}
	b5 = base.B2i32(S == 10)
	goto au
av:
	if b5 != 0 {
		b6 = b5
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = S
	ly = base.B2i32(S == 0)
	if S == 0 {
		b6 = ly
		goto g
	}
	dH = S & 3
	if dH != 0 {
		b6 = dH
		goto g
	}
	dI = dH
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5669(m, w, S)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = w
		h = S
		i = e
		j = d
		k = dI
		l = c
		n = G
		o = b4
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 0
		goto a
	}
	goto ay
az:
	dJ = b6
	goto aA
aB:
	aY = dJ
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	lD = base.B2i32(ah == 3)
	if ah == 3 {
		goto dw
	}
	if ah == 2 {
		hi = w
		hj = lD
		hk = aY
		hl = ah
		goto aW
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(dK)
	lG = base.B2i32(ai == dK)
	if ai == dK {
		x = w
		a6 = lG
		aB = ai
		ar = ah
		goto c
	}
	gC = ai & 3
	if gC != 0 {
		x = w
		a6 = gC
		aB = ai
		ar = ah
		goto c
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	gD = lH & 1
	if gD != 0 {
		x = w
		a6 = gD
		aB = ai
		ar = ah
		goto c
	}
	b7 = c + 143
	T = ai
	aj = ah
	goto aC
dw:
	lE = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE+20)))
	aY = lF
	goto dv
aD:
	dL = 0
	lJ = m.G1
	if lJ == 2 {
		goto dx
	}
	a0 = T
	ak = e
	b8 = b7
	gE = dL
	dM = dL
dy:
	lT = m.G1
	if lT == 2 {
		goto dz
	}
	dN = dL
dA:
	l4 = m.G1
	if l4 == 0 {
		goto dB
	}
	L = gE
dC:
	l6 = m.G1
	if ak != 0 {
		goto dD
	}
	gG = 1
dE:
	if gG != 0 {
		goto dF
	}
	b9 = a0
dG:
	mb = m.G1
	if mb == 0 {
		goto dH
	}
	dR = dM
dI:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(dN == 1) != 0 {
		goto dJ
	}
	dS = b9
dK:
	mh = m.G1
	if mh != 0 {
		goto dL
	}
	if dS == 0 {
		goto r
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+28)))
	if gL != 0 {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if gM == 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gM
	AO = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(ak+4))) = AO
s:
	if b8 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(gL)
r:
	gN = base.B2i32(dS == 0)
dM:
	gO = gN
dN:
	mi = m.G1
	if mi == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gT = 1
	ms = m.G1
	if ms == gT {
		g = w
		h = b7
		i = e
		j = d
		k = T
		l = c
		n = G
		o = aj
		p = H
		q = C
		r = D
		s = E
		t = F
		u = gT
		goto a
	}
	ca = gS
	goto aE
dx:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 20
	lN = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	lP = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = lO
	ak = lS
	b8 = lP
	gE = lQ
	dM = lR
	goto dy
u:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = gR
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = gP
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = gQ
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 20
	gS = 0
	goto t
dz:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	dN = lZ
	goto dA
dB:
	l5 = m.G0
	gF = l5 - 32
	m.G0 = gF
	L = gF
	goto dC
dD:
	gG = l6
	goto dE
dF:
	l7 = m.G1
	gH = 0
	if base.B2i32(l7 == gH)|base.B2i32(dN == gH) != 0 {
		goto dP
	}
	dP = a0
dQ:
	gI = 0
	ma = m.G1
	if ma == gI {
		gO = base.B2i32(dP == gI)
		goto dN
	}
	b9 = dP
	goto dG
dP:
	dO = 0
	m.StepsLeft = b - 1
	l8 = Fn8442(m, a0, 4040, dO, dO)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		gP = a0
		gQ = dM
		gR = dO
		goto u
	}
	dP = l8
	goto dQ
dH:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = dQ
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(dQ)
	*(*uint16)(unsafe.Add(a, uint32(L)+30)) = uint16(dQ)
	gJ = 12
	mc = *(*int32)(unsafe.Add(a, uint32(ak+gJ)))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = mc
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ak+17))))
	*(*uint8)(unsafe.Add(a, uint32(L)+29)) = uint8(md)
	dR = L + gJ
	goto dI
dJ:
	m.StepsLeft = b - 1
	mf = Fn8442(m, b9, 4040, dR, 0)
	a = m.M
	b = m.StepsLeft
	gK = 1
	mg = m.G1
	if mg == gK {
		gP = b9
		gQ = dR
		gR = gK
		goto u
	}
	dS = mf
	goto dK
dL:
	gN = ak
	goto dM
dO:
	m.G0 = L + 32
	gS = gO
	goto t
aF:
	if ca != 0 {
		x = w
		a6 = ca
		aB = T
		ar = aj
		goto c
	}
	cb = base.B2i32(e == 0)
	goto aG
aH:
	if cb != 0 {
		dX = cb
		goto i
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	dT = mv & 1
	if dT != 0 {
		dX = dT
		goto i
	}
	dU = dT
	goto aI
aJ:
	mx = m.G1
	if mx == 2 {
		goto dR
	}
	cc = T
	dV = e
dS:
	mE = m.G1
	mF = m.G1
	if mF == 2 {
		goto dT
	}
	gV = 0
dU:
	if base.B2i32(mE == 0)|base.B2i32(gV == 0) != 0 {
		goto dV
	}
	gW = cc
dW:
	mO = m.G1
	if mO == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mY = m.G1
	if mY == 1 {
		g = w
		h = dU
		i = e
		j = d
		k = T
		l = c
		n = G
		o = aj
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 2
		goto a
	}
	dW = gY
	goto aK
dR:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 8
	mB = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(gU)))
	mD = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	cc = mC
	dV = mD
	goto dS
dY:
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = 0
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 4
	mU = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = cc
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = dV
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 8
	gY = 0
	goto v
dT:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	gV = mL
	goto dU
dV:
	m.StepsLeft = b - 1
	mM = Fn8437(m, cc, dV)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto dY
	}
	gW = mM
	goto dW
dX:
	gY = gW
	goto v
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dW
	cd = c + 112
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn8439(m, e, 25367587, cd)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		g = w
		h = cd
		i = e
		j = d
		k = T
		l = c
		n = G
		o = aj
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 3
		goto a
	}
	goto aO
aP:
	if d == 0 {
		ap = T
		aq = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = w
	m3 = *(*int32)(unsafe.Add(a, _consts[84]))
	a2 = m3
	ce = c + 96
	goto aQ
aR:
	cf = 0
	m5 = m.G1
	if m5 == 2 {
		goto dZ
	}
	dY = 25388204
	cg = ce
	gZ = cf
	dZ = cf
	g0 = cf
d0:
	nf = m.G1
	if nf == 2 {
		goto d1
	}
	d0 = cf
d2:
	nm = m.G1
	if nm == 0 {
		goto d3
	}
	d2 = gZ
	d3 = g0
d4:
	nn = m.G1
	g2 = 0
	if base.B2i32(nn == g2)|base.B2i32(d0 == g2) != 0 {
		goto d5
	}
	aA = d2
d6:
	nq = m.G1
	if nq == 0 {
		goto d7
	}
	d4 = dZ
d8:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(d0 == 1) != 0 {
		goto d9
	}
ea:
	nv = m.G1
	if nv == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nF = m.G1
	if nF == 1 {
		g = a2
		h = ce
		i = e
		j = d
		k = T
		l = c
		n = G
		o = aj
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 4
		goto a
	}
	ch = g9
	goto aS
dZ:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 20
	m9 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(a3)))
	nb = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	ne = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dY = na
	cg = ne
	gZ = nb
	dZ = nc
	g0 = nd
	goto d0
x:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = g8
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dY
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = g6
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = g7
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = d3
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 20
	g9 = 0
	goto w
d1:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	d0 = nl
	goto d2
d3:
	g1 = m.G0
	d1 = g1 - 16
	m.G0 = d1
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = cg
	d2 = g1
	d3 = d1
	goto d4
d5:
	m.StepsLeft = b - 1
	no = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		g6 = d2
		g7 = dZ
		g8 = 0
		goto x
	}
	aA = no
	goto d6
d7:
	g3 = aA + 16
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if nr&32 != 0 {
		goto ec
	}
	g4 = g3
ed:
	d4 = g4
	goto d8
ec:
	ns = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = ns
	goto ed
d9:
	m.StepsLeft = b - 1
	Fn9443(m, aA, d4, dY, cg)
	a = m.M
	b = m.StepsLeft
	g5 = 1
	nu = m.G1
	if nu == g5 {
		g6 = aA
		g7 = d4
		g8 = g5
		goto x
	}
	goto ea
eb:
	m.G0 = d3 + 16
	g9 = aA
	goto w
aT:
	ha = 0
	nH = m.G1
	if nH == 2 {
		goto ee
	}
	d6 = a2
	d7 = ch
	hb = ha
ef:
	nP = m.G1
	if nP == 2 {
		goto eg
	}
	d8 = ha
eh:
	nW = m.G1
	if nW == 0 {
		goto ei
	}
	ci = d7
	cj = hb
ej:
	nZ = m.G1
	hc = 0
	if base.B2i32(nZ == hc)|base.B2i32(d8 == hc) != 0 {
		goto ek
	}
	hd = ci
el:
	n2 = m.G1
	if n2 != 0 {
		goto em
	}
	ck = cj + 8
en:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d8 == 1) != 0 {
		goto eo
	}
	he = ck
ep:
	n6 = m.G1
	if n6 == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	og = m.G1
	if og == 1 {
		g = a2
		h = ch
		i = e
		j = d
		k = T
		l = c
		n = G
		o = aj
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 5
		goto a
	}
	eb = hh
	goto aU
ee:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 12
	nL = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(nL)))
	nM = *(*int32)(unsafe.Add(a, uint32(d5)))
	nN = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = nM
	d7 = nO
	hb = nN
	goto ef
z:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = hg
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = d6
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = cj
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 12
	hh = 0
	goto y
eg:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	d8 = nV
	goto eh
ei:
	nX = m.G0
	a5 = nX - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = d7
	m.StepsLeft = b - 1
	nY = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = nY
	ci = a5 + 8
	cj = a5
	goto ej
ek:
	m.StepsLeft = b - 1
	n0 = Fn9649(m, ci)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		hf = ci
		hg = 0
		goto z
	}
	hd = n0
	goto el
em:
	ck = hd
	goto en
eo:
	d9 = 1
	m.StepsLeft = b - 1
	n4 = Fn7690(m, d9, ck, d6)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == d9 {
		hf = ck
		hg = d9
		goto z
	}
	he = n4
	goto ep
eq:
	m.G0 = cj + 16
	hh = he
	goto y
aV:
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	ap = T
	aq = c
	goto b
aX:
	oj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(oj)
	goto aY
aZ:
	cl = a6
	goto a0
a1:
	hm = 0
	om = m.G1
	if om == 2 {
		goto er
	}
	cm = cl
	cn = H
	ed = hm
es:
	ou = m.G1
	if ou == 2 {
		goto et
	}
	ee = hm
eu:
	oB = m.G1
	hn = 0
	if base.B2i32(oB == hn)|base.B2i32(ee == hn) != 0 {
		goto ev
	}
	ef = ed
ew:
	oE = m.G1
	oF = m.G1
	if oF != 0 {
		goto ex
	}
	oG = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(oG+86))))
	hp = base.B2i32(oH&1 == 0)
ey:
	if hp != 0 {
		goto ez
	}
	hq = 1
eA:
	if hq != 0 {
		goto eB
	}
A:
	oT = m.G1
	if oT == 1 {
		g = x
		h = cl
		i = e
		j = d
		k = aB
		l = c
		n = G
		o = ar
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 6
		goto a
	}
	goto a2
er:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 12
	oq = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(oq)))
	or = *(*int32)(unsafe.Add(a, uint32(ec)))
	os = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	cm = or
	cn = ot
	ed = os
	goto es
B:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = ht
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = cm
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = hs
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 12
	goto A
et:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	ee = oA
	goto eu
ev:
	ho = 0
	m.StepsLeft = b - 1
	oC = Fn10063(m, cm, ho)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		hs = ed
		ht = ho
		goto B
	}
	ef = oC
	goto ew
ex:
	hp = ef
	goto ey
ez:
	hq = oE
	goto eA
eB:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(ee == 1) != 0 {
		goto eC
	}
eD:
	goto A
eC:
	m.StepsLeft = b - 1
	Fn7214(m, cn, 0, cm)
	a = m.M
	b = m.StepsLeft
	hr = 1
	oJ = m.G1
	if oJ == hr {
		hs = ef
		ht = hr
		goto B
	}
	goto eD
a3:
	eh = 0
	oV = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hu = base.B2i32(eh < oV)
	if hu == eh {
		aW = x
		kS = hu
		bU = e
		bV = d
		bW = c
		dm = f
		ax = G
		kT = ar
		dn = H
		do = C
		dp = D
		dq = E
		dr = F
		ds = eh
		goto c7
	}
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = hv
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	co = c + 124
	aC = c + 144
	a7 = hv
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn10073(m, co, 5091, aC)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		g = x
		h = co
		i = e
		j = d
		k = aC
		l = c
		n = G
		o = a7
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 7
		goto a
	}
	goto a6
a7:
	oZ = *(*int32)(unsafe.Add(a, uint32(c+136)))
	m.StepsLeft = b - 1
	Fn5766(m, oZ)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	o0 = base.B2i32(hw == 0)
	if hw == 0 {
		aL = x
		j3 = o0
		aM = e
		db = aC
		aN = G
		aO = a7
		aP = H
		aQ = C
		aR = D
		aS = E
		aT = F
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25273295
	cp = c + 80
	goto a8
a9:
	cq = 0
	o2 = m.G1
	if o2 == 2 {
		goto eE
	}
	ei = 25198878
	cr = cp
	hx = cq
	ej = cq
	hy = cq
eF:
	pc = m.G1
	if pc == 2 {
		goto eG
	}
	ek = cq
eH:
	pj = m.G1
	if pj == 0 {
		goto eI
	}
	em = hx
	en = hy
eJ:
	pk = m.G1
	hA = 0
	if base.B2i32(pk == hA)|base.B2i32(ek == hA) != 0 {
		goto eK
	}
	aD = em
eL:
	pn = m.G1
	if pn == 0 {
		goto eM
	}
	eo = ej
eN:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(ek == 1) != 0 {
		goto eO
	}
eP:
	ps = m.G1
	if ps == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	pC = m.G1
	if pC == 1 {
		g = x
		h = cp
		i = e
		j = d
		k = aC
		l = c
		n = G
		o = a7
		p = H
		q = C
		r = D
		s = E
		t = F
		u = 8
		goto a
	}
	I = hH
	goto ba
eE:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 20
	o6 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	o8 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	pb = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ei = o7
	cr = pb
	hx = o8
	ej = o9
	hy = pa
	goto eF
D:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = hG
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ei
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = hF
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = en
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 20
	hH = 0
	goto C
eG:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 4
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	ek = pi
	goto eH
eI:
	hz = m.G0
	el = hz - 16
	m.G0 = el
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = cr
	em = hz
	en = el
	goto eJ
eK:
	m.StepsLeft = b - 1
	pl = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		hE = em
		hF = ej
		hG = 0
		goto D
	}
	aD = pl
	goto eL
eM:
	hB = aD + 16
	po = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if po&32 != 0 {
		goto eR
	}
	hC = hB
eS:
	eo = hC
	goto eN
eR:
	pp = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = pp
	goto eS
eO:
	m.StepsLeft = b - 1
	Fn9443(m, aD, eo, ei, cr)
	a = m.M
	b = m.StepsLeft
	hD = 1
	pr = m.G1
	if pr == hD {
		hE = aD
		hF = eo
		hG = hD
		goto D
	}
	goto eP
eQ:
	m.G0 = en + 16
	hH = aD
	goto C
bb:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+144))
	hI = 0
	U = ep + 12
	hJ = 25367888
	Y = ep
	Z = ep + 20
	goto bc
be:
	hM = *(*int32)(unsafe.Add(a, uint32(Y)))
	eq = hM & 8192
	aE = hM
	goto bf
bg:
	if eq == 0 {
		goto eT
	}
	hN = base.B2i32(uint32(aa) < uint32(int32(uint32(aE)>>15)&127))
	if uint32(aa) < uint32(int32(uint32(aE)>>15)&127) {
		cy = U
		at = aa
		eE = hN
		goto j
	}
	hO = hN
eU:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ba = base.B2i32(pI != 44)
	as = hO
	goto bh
eT:
	pG = *(*int32)(unsafe.Add(a, uint32(U)))
	if pG <= aa {
		hO = aE
		goto eU
	}
	pH = *(*int32)(unsafe.Add(a, uint32(Z)))
	cy = pH
	at = aa
	eE = aE
	goto j
bi:
	hP = pJ
	goto bj
bk:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(f == 9) != 0 {
		goto eV
	}
	hR = ba
eW:
	hS = hR
	goto bl
eV:
	hQ = 1
	m.StepsLeft = b - 1
	pL = Fn9599(m, I, 25367803, hQ)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == hQ {
		g = x
		h = ba
		i = e
		j = d
		k = aa
		l = c
		n = as
		o = V
		p = I
		q = U
		r = N
		s = Y
		t = Z
		u = 9
		goto a
	}
	hR = pL
	goto eW
bm:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if pO&1 != 0 {
		goto eX
	}
	hT = 25349524
eY:
	cs = hT
	goto bn
eX:
	hT = 25349468
	goto eY
bo:
	hU = 0
	pQ = m.G1
	if pQ == 2 {
		goto eZ
	}
	es = I
	bb = cs
	et = hU
e0:
	pY = m.G1
	if pY == 2 {
		goto e1
	}
	eu = hU
e2:
	p5 = m.G1
	if p5 == 0 {
		goto e3
	}
	ct = es
e4:
	p7 = m.G1
	hV = 0
	if base.B2i32(p7 == hV)|base.B2i32(eu == hV) != 0 {
		goto e5
	}
e6:
	p9 = m.G1
	if p9 == 0 {
		goto e7
	}
	cu = ct
e8:
	qa = m.G1
	if qa == 0 {
		goto e9
	}
	ev = et
fa:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(eu == 1) != 0 {
		goto fb
	}
	hY = cu
fc:
	qf = m.G1
	if qf == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	qp = m.G1
	if qp == 1 {
		g = x
		h = cs
		i = e
		j = d
		k = aa
		l = c
		n = as
		o = V
		p = I
		q = U
		r = N
		s = Y
		t = Z
		u = 10
		goto a
	}
	h3 = h2
	goto bp
eZ:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 12
	pU = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(pU)))
	pV = *(*int32)(unsafe.Add(a, uint32(er)))
	pW = *(*int32)(unsafe.Add(a, uint32(er)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = pV
	bb = pW
	et = pX
	goto e0
F:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = h1
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hZ
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = h0
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 12
	h2 = 0
	goto E
e1:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	eu = p4
	goto e2
e3:
	if bb != 0 {
		cu = es
		goto e8
	}
	p6 = *(*int32)(unsafe.Add(a, _consts[22]))
	ct = p6
	goto e4
e5:
	hW = 0
	m.StepsLeft = b - 1
	Fn5099(m, ct, 25235615, hW)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		hZ = ct
		h0 = et
		h1 = hW
		goto F
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	m.StepsLeft = b - 1
	qb = Fn12754(m, bb)
	a = m.M
	b = m.StepsLeft
	ev = qb
	goto fa
fb:
	m.StepsLeft = b - 1
	qd = Fn9599(m, cu, bb, ev)
	a = m.M
	b = m.StepsLeft
	hX = 1
	qe = m.G1
	if qe == hX {
		hZ = cu
		h0 = ev
		h1 = hX
		goto F
	}
	hY = qd
	goto fc
fd:
	h2 = hY
	goto E
bq:
	qr = base.B2i32(d == 0)
	if d == 0 {
		bK = x
		gl = qr
		ae = e
		bL = d
		aV = aa
		af = c
		bM = f
		bN = as
		bO = V
		bP = I
		bQ = U
		bR = N
		bS = Y
		bT = Z
		goto p
	}
	qs = *(*int32)(unsafe.Add(a, _consts[84]))
	bc = qs
	goto br
bs:
	h4 = 0
	qu = m.G1
	if qu == 2 {
		goto fe
	}
	ey = bc
	ez = I
	h5 = h4
ff:
	qC = m.G1
	if qC == 2 {
		goto fg
	}
	eA = h4
fh:
	qJ = m.G1
	if qJ == 0 {
		goto fi
	}
	cv = ez
	cw = h5
fj:
	qM = m.G1
	h6 = 0
	if base.B2i32(qM == h6)|base.B2i32(eA == h6) != 0 {
		goto fk
	}
	h7 = cv
fl:
	qP = m.G1
	if qP != 0 {
		goto fm
	}
	cx = cw + 8
fn:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(eA == 1) != 0 {
		goto fo
	}
	h8 = cx
fp:
	qT = m.G1
	if qT == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	q3 = m.G1
	if q3 == 1 {
		g = x
		h = bc
		i = e
		j = d
		k = aa
		l = c
		n = as
		o = V
		p = I
		q = U
		r = N
		s = Y
		t = Z
		u = 11
		goto a
	}
	eD = ib
	goto bt
fe:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 12
	qy = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(qy)))
	qz = *(*int32)(unsafe.Add(a, uint32(ex)))
	qA = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	qB = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ey = qz
	ez = qB
	h5 = qA
	goto ff
H:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = ia
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = ey
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = cw
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 12
	ib = 0
	goto G
fg:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 4
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	eA = qI
	goto fh
fi:
	qK = m.G0
	bd = qK - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ez
	m.StepsLeft = b - 1
	qL = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = qL
	cv = bd + 8
	cw = bd
	goto fj
fk:
	m.StepsLeft = b - 1
	qN = Fn9649(m, cv)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		h9 = cv
		ia = 0
		goto H
	}
	h7 = qN
	goto fl
fm:
	cx = h7
	goto fn
fo:
	eB = 1
	m.StepsLeft = b - 1
	qR = Fn7690(m, eB, cx, ey)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == eB {
		h9 = cx
		ia = eB
		goto H
	}
	h8 = qR
	goto fp
fq:
	m.G0 = cw + 16
	ib = h8
	goto G
bv:
	ic = *(*int32)(unsafe.Add(a, uint32(cy+V)))
	be = ic
	cz = base.B2i32(ic&1 == 0)
	goto bw
by:
	q8 = m.G1
	if q8 == 2 {
		goto fr
	}
	cA = be
fs:
	rf = m.G1
	rg = m.G1
	if rg == 2 {
		goto ft
	}
	id = 0
fu:
	if base.B2i32(rf == 0)|base.B2i32(id == 0) != 0 {
		goto fv
	}
	ig = cA
fw:
	rp = m.G1
	if rp == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	rA = m.G1
	if rA == 1 {
		g = x
		h = be
		i = e
		j = d
		k = at
		l = c
		n = cz
		o = V
		p = I
		q = U
		r = N
		s = Y
		t = Z
		u = 12
		goto a
	}
	ij = ii
	goto bz
fr:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	cA = re
	goto fs
fy:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = ie
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	ih = 4
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + ih
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = cA
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + ih
	ii = 0
	goto I
ft:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 4
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	id = rm
	goto fu
fv:
	ie = 0
	m.StepsLeft = b - 1
	rn = Fn7510(m, cA, ie)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		goto fy
	}
	ig = rn
	goto fw
fx:
	ii = ig
	goto I
bA:
	cB = 0
	rC = m.G0
	eF = rC - 16
	if 174 < uint32(bf) {
		goto fz
	}
	bg = bf
fA:
	if bg == 0 {
		eJ = cB
		goto J
	}
	rD = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(rD) <= uint32(bg) {
		eJ = cB
		goto J
	}
	eG = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = eG
	ik = eG + 20
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(eG+16))))
	if rE&1 == 0 {
		goto fB
	}
	eH = ik
fC:
	il = int32(uint32(bg) >> 9)
	rG = *(*int32)(unsafe.Add(a, uint32(eH)))
	if uint32(rG) <= uint32(il) {
		cC = cB
		goto K
	}
	rH = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	eI = *(*int32)(unsafe.Add(a, uint32(rH+il<<2)))
	if eI == 0 {
		cC = cB
		goto K
	}
	im = eI + 20
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(eI+16))))
	if rI&1 == 0 {
		goto fD
	}
	in = im
fE:
	cC = in + bg&511<<3 + 8
K:
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = eF + 12
	if cC == 0 {
		goto fF
	}
	rK = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	eJ = rK
J:
	eK = eJ
fG:
	aF = eK
	bh = base.B2i32(eK == 0)
	goto bB
fz:
	bg = int32(uint32(bf) >> 4)
	goto fA
fB:
	rF = *(*int32)(unsafe.Add(a, uint32(ik)))
	eH = rF
	goto fC
fD:
	rJ = *(*int32)(unsafe.Add(a, uint32(im)))
	in = rJ
	goto fE
fF:
	eK = 0
	goto fG
bC:
	io = rL
	goto bD
bE:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(f == 13) != 0 {
		goto fH
	}
	eR = bh
fI:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(f == 14) != 0 {
		goto fJ
	}
	iG = aF
fK:
	sZ = m.G1
	if sZ != 0 {
		goto fL
	}
	iH = 25385165
fM:
	eZ = iG
	e0 = eR
	e1 = iH
	goto bF
fH:
	ip = 0
	rN = m.G1
	if rN == 2 {
		goto fN
	}
	eM = I
	bi = N
	eN = ip
fO:
	rV = m.G1
	if rV == 2 {
		goto fP
	}
	eO = ip
fQ:
	r2 = m.G1
	if r2 == 0 {
		goto fR
	}
	cD = eM
fS:
	r4 = m.G1
	iq = 0
	if base.B2i32(r4 == iq)|base.B2i32(eO == iq) != 0 {
		goto fT
	}
fU:
	r6 = m.G1
	if r6 == 0 {
		goto fV
	}
	cE = cD
fW:
	r7 = m.G1
	if r7 == 0 {
		goto fX
	}
	eP = eN
fY:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(eO == 1) != 0 {
		goto fZ
	}
	it = cE
f0:
	sc = m.G1
	if sc == 0 {
		goto f1
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	sm = m.G1
	if sm == 1 {
		g = x
		h = aF
		i = e
		j = d
		k = at
		l = c
		n = bh
		o = V
		p = I
		q = U
		r = N
		s = Y
		t = Z
		u = 13
		goto a
	}
	eR = ix
	goto fI
fN:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 12
	rR = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(rR)))
	rS = *(*int32)(unsafe.Add(a, uint32(eL)))
	rT = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	eM = rS
	bi = rT
	eN = rU
	goto fO
M:
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(se))) = iw
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 4
	si = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = iu
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = iv
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 12
	ix = 0
	goto L
fP:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 4
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	eO = r1
	goto fQ
fR:
	if bi != 0 {
		cE = eM
		goto fW
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[22]))
	cD = r3
	goto fS
fT:
	ir = 0
	m.StepsLeft = b - 1
	Fn5099(m, cD, 25235615, ir)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		iu = cD
		iv = eN
		iw = ir
		goto M
	}
	goto fU
fV:
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	m.StepsLeft = b - 1
	r8 = Fn12754(m, bi)
	a = m.M
	b = m.StepsLeft
	eP = r8
	goto fY
fZ:
	m.StepsLeft = b - 1
	sa = Fn9599(m, cE, bi, eP)
	a = m.M
	b = m.StepsLeft
	is = 1
	sb = m.G1
	if sb == is {
		iu = cE
		iv = eP
		iw = is
		goto M
	}
	it = sa
	goto f0
f1:
	ix = it
	goto L
fJ:
	eS = 0
	so = m.G1
	if so == 2 {
		goto f2
	}
	eU = I
	ac = aF
	iy = eS
f3:
	sw = m.G1
	if sw == 2 {
		goto f4
	}
	eV = eS
f5:
	sD = m.G1
	if sD == 0 {
		goto f6
	}
	iz = eS
	cF = iy
f7:
	sF = m.G1
	if sF == 0 {
		goto f8
	}
f9:
	sH = m.G1
	iA = 0
	if base.B2i32(sH == iA)|base.B2i32(eV == iA) != 0 {
		goto ga
	}
	eX = ac
gb:
	sK = m.G1
	if sK == 0 {
		goto gc
	}
gd:
	cG = eX
ge:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(eV == 1) != 0 {
		goto gf
	}
	iC = cG
gg:
	sO = m.G1
	if sO == 0 {
		goto gh
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sY = m.G1
	if sY == 1 {
		g = x
		h = aF
		i = e
		j = d
		k = at
		l = c
		n = eR
		o = V
		p = I
		q = U
		r = N
		s = Y
		t = Z
		u = 14
		goto a
	}
	iG = iF
	goto fK
f2:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 12
	ss = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(eT)))
	su = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	eU = st
	ac = su
	iy = sv
	goto f3
O:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = iE
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eU
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = iD
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = cF
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 12
	iF = 0
	goto N
f4:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	eV = sC
	goto f5
f6:
	sE = m.G0
	eW = sE - 16
	m.G0 = eW
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = ac
	iz = base.B2i32(ac == 0)
	cF = eW
	goto f7
f8:
	if iz != 0 {
		goto P
	}
	if ac&3 != 0 {
		goto P
	}
	sG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if sG&31 == 5 {
		cG = ac
		goto ge
	}
P:
	goto f9
ga:
	m.StepsLeft = b - 1
	sI = Fn7699(m, ac, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		iD = ac
		iE = 0
		goto O
	}
	eX = sI
	goto gb
gc:
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = eX
	goto gd
gf:
	m.StepsLeft = b - 1
	sM = Fn9688(m, eU, cG)
	a = m.M
	b = m.StepsLeft
	iB = 1
	sN = m.G1
	if sN == iB {
		iD = cG
		iE = iB
		goto O
	}
	iC = sM
	goto gg
gh:
	m.G0 = cF + 16
	iF = iC
	goto N
fL:
	iH = N
	goto fM
bG:
	hK = eZ
	aa = at + 1
	hL = e0
	V = V + 4
	N = e1
	goto bd
bI:
	s2 = *(*int32)(unsafe.Add(a, _consts[87]))
	cH = s2
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5099(m, cH, 25184143, 0)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		g = cH
		h = e2
		i = e
		j = d
		k = e3
		l = c
		n = e4
		o = e5
		p = e6
		q = e7
		r = e8
		s = e9
		t = fa
		u = 15
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	iJ = *(*int32)(unsafe.Add(a, uint32(O+20)))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	bk = s7 - 1
	v = iJ
	goto bO
bP:
	switch bk {
	case 0:
	case 1:
		ag = O
		gr = bk
		du = e
		dv = d
		bY = v
		aX = c
		dw = f
		dx = bj
		dy = au
		dz = y
		dA = W
		dB = z
		dC = A
		dD = B
		goto q
	default:
		c4 = O
		fR = bk
		bx = e
		by = bj
		bz = au
		bA = W
		goto o
	}
	iK = *(*int32)(unsafe.Add(a, uint32(v+12)))
	s9 = *(*int32)(unsafe.Add(a, uint32(iK+8)))
	if s9 == 3868 {
		goto gi
	}
	bl = 0
gj:
	iL = base.B2i32(bl&-3 == 0)
	if bl&-3 == 0 {
		c4 = O
		fR = bl
		bx = e
		by = iL
		bz = au
		bA = W
		goto o
	}
	X = bl
	fd = iL
	goto bQ
gi:
	ta = *(*int32)(unsafe.Add(a, uint32(iK+12)))
	bl = ta
	goto gj
bR:
	cI = 0
	tc = m.G1
	if tc == 2 {
		goto gk
	}
	al = X
	bm = cI
	iM = cI
gl:
	tk = m.G1
	if tk == 2 {
		goto gm
	}
	ff = cI
gn:
	tr = m.G1
	if tr != 0 {
		goto gp
	}
	aG = base.B2i32(al == 0)
gq:
	ts = m.G1
	if ts == 0 {
		goto gr
	}
	iP = cI
	cJ = bm
	cK = aG
gs:
	tu = m.G1
	if tu == 0 {
		goto gt
	}
gu:
	tv = m.G1
	iR = 0
	if base.B2i32(tv == iR)|base.B2i32(ff == iR) != 0 {
		goto gv
	}
gw:
	tx = m.G1
	if tx == 0 {
		goto gx
	}
gy:
	ty = m.G1
	if ty == 0 {
		goto gz
	}
	cL = cJ
	cM = cK
h:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(ff == 1) != 0 {
		goto gA
	}
gB:
	tD = m.G1
	if tD == 0 {
		goto gC
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	tN = m.G1
	if tN == 1 {
		g = O
		h = X
		i = e
		j = d
		k = v
		l = c
		n = fd
		o = au
		p = y
		q = W
		r = z
		s = A
		t = B
		u = 16
		goto a
	}
	P = iY
	goto bS
gk:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 12
	tg = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(tg)))
	th = *(*int32)(unsafe.Add(a, uint32(fe)))
	ti = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	tj = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	al = th
	bm = tj
	iM = ti
	goto gl
R:
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = iX
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI + 4
	tJ = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = al
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = iV
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 12
	iY = 0
	goto Q
gm:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 4
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	ff = tq
	goto gn
gp:
	aG = iM
	goto gq
gr:
	if aG != 0 {
		cL = bm
		cM = aG
		goto h
	}
	if al&3 != 0 {
		cL = bm
		cM = aG
		goto h
	}
	tt = *(*int32)(unsafe.Add(a, uint32(al)))
	if tt&31 != 12 {
		cL = bm
		cM = aG
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(al+16)))
	iO = iN & -2
	iP = iO
	cJ = iN
	cK = iO
	goto gs
gt:
	fg = iP
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fg == 27867664 {
		goto gy
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(fg+52)))
	if iQ != 0 {
		fg = iQ
		goto gD
	}
	goto gu
gv:
	m.StepsLeft = b - 1
	Fn5139(m, cK, 27867664)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == 1 {
		iV = cJ
		iW = cK
		iX = 0
		goto R
	}
	goto gw
gx:
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	iS = al + 20
	if cJ&1 != 0 {
		goto gE
	}
	tz = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = tz
gF:
	tA = *(*int32)(unsafe.Add(a, uint32(iT)))
	iY = tA
	goto Q
gE:
	iT = iS
	goto gF
gA:
	m.StepsLeft = b - 1
	Fn5140(m, al, 25282722)
	a = m.M
	b = m.StepsLeft
	iU = 1
	tC = m.G1
	if tC == iU {
		iV = cL
		iW = cM
		iX = iU
		goto R
	}
	goto gB
gC:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(iZ)
	cN = base.B2i32(P == iZ)
	goto bU
bV:
	if cN != 0 {
		J = O
		av = X
		bu = cN
		goto d
	}
	i0 = P & 3
	if i0 != 0 {
		J = O
		av = X
		bu = i0
		goto d
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	i1 = tQ & 1
	if i1 != 0 {
		J = O
		av = X
		bu = i1
		goto d
	}
	cO = c + 124
	goto bW
bX:
	fi = 0
	tS = m.G1
	if tS == 2 {
		goto gG
	}
	bo = P
	am = e
	cP = cO
	i2 = fi
	fj = fi
gH:
	t2 = m.G1
	if t2 == 2 {
		goto gI
	}
	fk = fi
gJ:
	t9 = m.G1
	if t9 == 0 {
		goto gK
	}
	Q = i2
gL:
	ub = m.G1
	if am != 0 {
		goto gM
	}
	i4 = 1
gN:
	if i4 != 0 {
		goto gO
	}
	cQ = bo
gP:
	ug = m.G1
	if ug == 0 {
		goto gQ
	}
	fo = fj
gR:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(fk == 1) != 0 {
		goto gS
	}
	fp = cQ
gT:
	um = m.G1
	if um != 0 {
		goto gU
	}
	if fp == 0 {
		goto S
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+28)))
	if i9 != 0 {
		goto T
	}
	ja = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ja == 2 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ja
	AP = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(am+4))) = AP
T:
	if cP == 0 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(i9)
S:
	jb = base.B2i32(fp == 0)
gV:
	jc = jb
gW:
	un = m.G1
	if un == 0 {
		goto gX
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ux = m.G1
	if ux == 1 {
		g = O
		h = X
		i = e
		j = d
		k = v
		l = c
		n = cO
		o = P
		p = y
		q = W
		r = z
		s = A
		t = B
		u = 17
		goto a
	}
	an = jg
	goto bY
gG:
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV - 20
	tW = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(tW)))
	tX = *(*int32)(unsafe.Add(a, uint32(bn)))
	tY = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	t0 = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	t1 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = tX
	am = t1
	cP = tY
	i2 = tZ
	fj = t0
	goto gH
V:
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(up))) = jf
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us + 4
	ut = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = jd
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = je
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 20
	jg = 0
	goto U
gI:
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 - 4
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	fk = t8
	goto gJ
gK:
	ua = m.G0
	i3 = ua - 32
	m.G0 = i3
	Q = i3
	goto gL
gM:
	i4 = ub
	goto gN
gO:
	uc = m.G1
	i5 = 0
	if base.B2i32(uc == i5)|base.B2i32(fk == i5) != 0 {
		goto gY
	}
	fm = bo
gZ:
	i6 = 0
	uf = m.G1
	if uf == i6 {
		jc = base.B2i32(fm == i6)
		goto gW
	}
	cQ = fm
	goto gP
gY:
	fl = 0
	m.StepsLeft = b - 1
	ud = Fn8442(m, bo, 4040, fl, fl)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		jd = bo
		je = fj
		jf = fl
		goto V
	}
	fm = ud
	goto gZ
gQ:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = fn
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 2
	*(*uint8)(unsafe.Add(a, uint32(Q)+28)) = uint8(fn)
	*(*uint16)(unsafe.Add(a, uint32(Q)+30)) = uint16(fn)
	i7 = 12
	uh = *(*int32)(unsafe.Add(a, uint32(am+i7)))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = uh
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(am+17))))
	*(*uint8)(unsafe.Add(a, uint32(Q)+29)) = uint8(ui)
	fo = Q + i7
	goto gR
gS:
	m.StepsLeft = b - 1
	uk = Fn8442(m, cQ, 4040, fo, 0)
	a = m.M
	b = m.StepsLeft
	i8 = 1
	ul = m.G1
	if ul == i8 {
		jd = cQ
		je = fo
		jf = i8
		goto V
	}
	fp = uk
	goto gT
gU:
	jb = am
	goto gV
gX:
	m.G0 = Q + 32
	jg = jc
	goto U
bZ:
	if an != 0 {
		J = O
		av = X
		bu = an
		goto d
	}
	cR = base.B2i32(e == 0)
	goto b0
b1:
	if cR != 0 {
		fu = cR
		goto l
	}
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	fq = uA & 1
	if fq != 0 {
		fu = fq
		goto l
	}
	fr = fq
	goto b2
b3:
	uC = m.G1
	if uC == 2 {
		goto g0
	}
	cS = P
	fs = e
g1:
	uJ = m.G1
	uK = m.G1
	if uK == 2 {
		goto g2
	}
	ji = 0
g3:
	if base.B2i32(uJ == 0)|base.B2i32(ji == 0) != 0 {
		goto g4
	}
	jj = cS
g5:
	uT = m.G1
	if uT == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	u3 = m.G1
	if u3 == 1 {
		g = fr
		h = X
		i = e
		j = d
		k = v
		l = c
		n = an
		o = P
		p = y
		q = W
		r = z
		s = A
		t = B
		u = 18
		goto a
	}
	ft = jl
	goto b4
g0:
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF - 8
	uG = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(uG)))
	uH = *(*int32)(unsafe.Add(a, uint32(jh)))
	uI = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	cS = uH
	fs = uI
	goto g1
g7:
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = 0
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY + 4
	uZ = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = cS
	*(*int32)(unsafe.Add(a, uint32(jk)+4)) = fs
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 + 8
	jl = 0
	goto W
g2:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 4
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	ji = uQ
	goto g3
g4:
	m.StepsLeft = b - 1
	uR = Fn8437(m, cS, fs)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == 1 {
		goto g7
	}
	jj = uR
	goto g5
g6:
	jl = jj
	goto W
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ft
	cT = c + 32
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn8439(m, e, 25367541, cT)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		g = cT
		h = X
		i = e
		j = d
		k = v
		l = c
		n = an
		o = P
		p = y
		q = W
		r = z
		s = A
		t = B
		u = 19
		goto a
	}
	goto b8
b9:
	if d == 0 {
		ap = v
		aq = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	u8 = *(*int32)(unsafe.Add(a, _consts[84]))
	bq = u8
	cU = c + 16
	goto ca
cb:
	cV = 0
	va = m.G1
	if va == 2 {
		goto g8
	}
	fv = 25273218
	cW = cU
	jm = cV
	fw = cV
	jn = cV
g9:
	vk = m.G1
	if vk == 2 {
		goto ha
	}
	fx = cV
hb:
	vr = m.G1
	if vr == 0 {
		goto hc
	}
	fz = jm
	fA = jn
hd:
	vs = m.G1
	jp = 0
	if base.B2i32(vs == jp)|base.B2i32(fx == jp) != 0 {
		goto he
	}
	aH = fz
hf:
	vv = m.G1
	if vv == 0 {
		goto hg
	}
	fB = fw
hh:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(fx == 1) != 0 {
		goto hi
	}
hj:
	vA = m.G1
	if vA == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	vK = m.G1
	if vK == 1 {
		g = bq
		h = cU
		i = e
		j = d
		k = v
		l = c
		n = an
		o = P
		p = y
		q = W
		r = z
		s = A
		t = B
		u = 20
		goto a
	}
	cX = jw
	goto cc
g8:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 20
	ve = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ve)))
	vf = *(*int32)(unsafe.Add(a, uint32(br)))
	vg = *(*int32)(unsafe.Add(a, uint32(br)+8))
	vh = *(*int32)(unsafe.Add(a, uint32(br)+12))
	vi = *(*int32)(unsafe.Add(a, uint32(br)+16))
	vj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fv = vf
	cW = vj
	jm = vg
	fw = vh
	jn = vi
	goto g9
Y:
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = jv
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 4
	vG = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = jt
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ju
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = fA
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 20
	jw = 0
	goto X
ha:
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn - 4
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	fx = vq
	goto hb
hc:
	jo = m.G0
	fy = jo - 16
	m.G0 = fy
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = cW
	fz = jo
	fA = fy
	goto hd
he:
	m.StepsLeft = b - 1
	vt = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	vu = m.G1
	if vu == 1 {
		jt = fz
		ju = fw
		jv = 0
		goto Y
	}
	aH = vt
	goto hf
hg:
	jq = aH + 16
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if vw&32 != 0 {
		goto hl
	}
	jr = jq
hm:
	fB = jr
	goto hh
hl:
	vx = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = vx
	goto hm
hi:
	m.StepsLeft = b - 1
	Fn9443(m, aH, fB, fv, cW)
	a = m.M
	b = m.StepsLeft
	js = 1
	vz = m.G1
	if vz == js {
		jt = aH
		ju = fB
		jv = js
		goto Y
	}
	goto hj
hk:
	m.G0 = fA + 16
	jw = aH
	goto X
cd:
	jx = 0
	vM = m.G1
	if vM == 2 {
		goto hn
	}
	fD = bq
	fE = cX
	jy = jx
ho:
	vU = m.G1
	if vU == 2 {
		goto hp
	}
	fF = jx
hq:
	v1 = m.G1
	if v1 == 0 {
		goto hr
	}
	cY = fE
	cZ = jy
hs:
	v4 = m.G1
	jz = 0
	if base.B2i32(v4 == jz)|base.B2i32(fF == jz) != 0 {
		goto ht
	}
	jA = cY
hu:
	v7 = m.G1
	if v7 != 0 {
		goto hv
	}
	c0 = cZ + 8
hw:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(fF == 1) != 0 {
		goto hx
	}
	jB = c0
hy:
	wb = m.G1
	if wb == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	wl = m.G1
	if wl == 1 {
		g = bq
		h = cX
		i = e
		j = d
		k = v
		l = c
		n = an
		o = P
		p = y
		q = W
		r = z
		s = A
		t = B
		u = 21
		goto a
	}
	fI = jE
	goto ce
hn:
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP - 12
	vQ = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(vQ)))
	vR = *(*int32)(unsafe.Add(a, uint32(fC)))
	vS = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fD = vR
	fE = vT
	jy = vS
	goto ho
aa:
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = jD
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg + 4
	wh = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fD
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(fH)+8)) = cZ
	wi = m.G2
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wi))) = wk + 12
	jE = 0
	goto Z
hp:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 4
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	fF = v0
	goto hq
hr:
	v2 = m.G0
	bt = v2 - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = fE
	m.StepsLeft = b - 1
	v3 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = v3
	cY = bt + 8
	cZ = bt
	goto hs
ht:
	m.StepsLeft = b - 1
	v5 = Fn9649(m, cY)
	a = m.M
	b = m.StepsLeft
	v6 = m.G1
	if v6 == 1 {
		jC = cY
		jD = 0
		goto aa
	}
	jA = v5
	goto hu
hv:
	c0 = jA
	goto hw
hx:
	fG = 1
	m.StepsLeft = b - 1
	v9 = Fn7690(m, fG, c0, fD)
	a = m.M
	b = m.StepsLeft
	wa = m.G1
	if wa == fG {
		jC = c0
		jD = fG
		goto aa
	}
	jB = v9
	goto hy
hz:
	m.G0 = cZ + 16
	jE = jB
	goto Z
cf:
	*(*int32)(unsafe.Add(a, uint32(d))) = fI
	bZ = 0
	b0 = c
	goto f
cg:
	jF = v + 12
	wo = *(*int32)(unsafe.Add(a, uint32(jF)))
	bv = jF
	ad = wo
	goto ch
ci:
	m.StepsLeft = b - 1
	wq = Fn8180(m, av, ad)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		g = J
		h = av
		i = e
		j = d
		k = v
		l = c
		n = bv
		o = P
		p = y
		q = ad
		r = z
		s = A
		t = B
		u = 22
		goto a
	}
	ao = wq
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(bv))) = ao
	c1 = base.B2i32(ao == 0)
	goto cl
cm:
	if c1 != 0 {
		fL = c1
		goto m
	}
	fJ = ao & 3
	if fJ != 0 {
		fL = fJ
		goto m
	}
	fK = fJ
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5669(m, J, ao)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		g = J
		h = fK
		i = e
		j = d
		k = v
		l = c
		n = bv
		o = ao
		p = y
		q = ad
		r = z
		s = A
		t = B
		u = 23
		goto a
	}
	goto cp
cq:
	jG = ao + 12
	fM = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(v+4))) = fM
	c2 = base.B2i32(fM == 0)
	fN = jG
	aI = fM
	goto cr
cs:
	if c2 != 0 {
		fQ = c2
		goto n
	}
	fO = aI & 3
	if fO != 0 {
		fQ = fO
		goto n
	}
	fP = fO
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn5669(m, J, aI)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		g = J
		h = fP
		i = e
		j = d
		k = v
		l = c
		n = fN
		o = aI
		p = y
		q = ad
		r = z
		s = A
		t = B
		u = 24
		goto a
	}
	goto cv
cw:
	jH = v + 8
	wB = *(*int32)(unsafe.Add(a, uint32(jH)))
	bw = jH
	aJ = wB
	goto cx
cy:
	m.StepsLeft = b - 1
	wD = Fn11192(m, J, aJ, 0, e, d)
	a = m.M
	b = m.StepsLeft
	wE = m.G1
	if wE == 1 {
		g = J
		h = bw
		i = e
		j = d
		k = v
		l = c
		n = aJ
		o = aI
		p = y
		q = ad
		r = z
		s = A
		t = B
		u = 25
		goto a
	}
	aw = wD
	goto cz
cA:
	if aw == 0 {
		ap = v
		aq = c
		goto b
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = jI
	c3 = jI
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5669(m, J, aw)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		g = J
		h = bw
		i = c3
		j = d
		k = v
		l = c
		n = aJ
		o = aw
		p = y
		q = ad
		r = z
		s = A
		t = B
		u = 26
		goto a
	}
	goto cD
cE:
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	jJ = wJ | 1024
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(jJ)
	ag = J
	gr = jJ
	du = c3
	dv = d
	bY = v
	aX = c
	dw = f
	dx = aJ
	dy = aw
	dz = y
	dA = ad
	dB = z
	dC = A
	dD = B
	goto q
cF:
	wL = base.B2i32(d == 0)
	if d == 0 {
		ap = v
		aq = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	wM = *(*int32)(unsafe.Add(a, _consts[84]))
	bB = wM
	fS = wL
	bC = 0
	goto cG
cH:
	c5 = 0
	wO = m.G1
	if wO == 2 {
		goto hA
	}
	fT = 25385437
	c6 = c
	jK = c5
	fU = c5
	jL = c5
hB:
	wY = m.G1
	if wY == 2 {
		goto hC
	}
	fV = c5
hD:
	w5 = m.G1
	if w5 == 0 {
		goto hE
	}
	fX = jK
	fY = jL
hF:
	w6 = m.G1
	jN = 0
	if base.B2i32(w6 == jN)|base.B2i32(fV == jN) != 0 {
		goto hG
	}
	aK = fX
hH:
	w9 = m.G1
	if w9 == 0 {
		goto hI
	}
	fZ = fU
hJ:
	xc = m.G1
	if base.B2i32(xc == 0)|base.B2i32(fV == 1) != 0 {
		goto hK
	}
hL:
	xe = m.G1
	if xe == 0 {
		goto hM
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	xo = m.G1
	if xo == 1 {
		g = bB
		h = fS
		i = bx
		j = d
		k = bC
		l = c
		n = by
		o = bz
		p = y
		q = bA
		r = z
		s = A
		t = B
		u = 27
		goto a
	}
	c7 = jU
	goto cI
hA:
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR - 20
	wS = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(wS)))
	wT = *(*int32)(unsafe.Add(a, uint32(bD)))
	wU = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	wV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	wW = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	wX = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	fT = wT
	c6 = wX
	jK = wU
	fU = wV
	jL = wW
	goto hB
ac:
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = jT
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 4
	xk = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = fT
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = jS
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = fY
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 20
	jU = 0
	goto ab
hC:
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 - 4
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	fV = w4
	goto hD
hE:
	jM = m.G0
	fW = jM - 16
	m.G0 = fW
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = c6
	fX = jM
	fY = fW
	goto hF
hG:
	m.StepsLeft = b - 1
	w7 = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	w8 = m.G1
	if w8 == 1 {
		jR = fX
		jS = fU
		jT = 0
		goto ac
	}
	aK = w7
	goto hH
hI:
	jO = aK + 16
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if xa&32 != 0 {
		goto hN
	}
	jP = jO
hO:
	fZ = jP
	goto hJ
hN:
	xb = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = xb
	goto hO
hK:
	m.StepsLeft = b - 1
	Fn9443(m, aK, fZ, fT, c6)
	a = m.M
	b = m.StepsLeft
	jQ = 1
	xd = m.G1
	if xd == jQ {
		jR = aK
		jS = fZ
		jT = jQ
		goto ac
	}
	goto hL
hM:
	m.G0 = fY + 16
	jU = aK
	goto ab
cJ:
	jV = 0
	xq = m.G1
	if xq == 2 {
		goto hP
	}
	f1 = bB
	f2 = c7
	jW = jV
hQ:
	xy = m.G1
	if xy == 2 {
		goto hR
	}
	f3 = jV
hS:
	xF = m.G1
	if xF == 0 {
		goto hT
	}
	c8 = f2
	c9 = jW
hU:
	xI = m.G1
	jX = 0
	if base.B2i32(xI == jX)|base.B2i32(f3 == jX) != 0 {
		goto hV
	}
	jY = c8
hW:
	xL = m.G1
	if xL != 0 {
		goto hX
	}
	da = c9 + 8
hY:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(f3 == 1) != 0 {
		goto hZ
	}
	jZ = da
h0:
	xP = m.G1
	if xP == 0 {
		goto h1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	xZ = m.G1
	if xZ == 1 {
		g = bB
		h = c7
		i = bx
		j = d
		k = bC
		l = c
		n = by
		o = bz
		p = y
		q = bA
		r = z
		s = A
		t = B
		u = 28
		goto a
	}
	f6 = j2
	goto cK
hP:
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt - 12
	xu = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(xu)))
	xv = *(*int32)(unsafe.Add(a, uint32(f0)))
	xw = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	xx = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	f1 = xv
	f2 = xx
	jW = xw
	goto hQ
ae:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = j1
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f1
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = j0
	*(*int32)(unsafe.Add(a, uint32(f5)+8)) = c9
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 12
	j2 = 0
	goto ad
hR:
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB - 4
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	f3 = xE
	goto hS
hT:
	xG = m.G0
	bF = xG - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = f2
	m.StepsLeft = b - 1
	xH = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = xH
	c8 = bF + 8
	c9 = bF
	goto hU
hV:
	m.StepsLeft = b - 1
	xJ = Fn9649(m, c8)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		j0 = c8
		j1 = 0
		goto ae
	}
	jY = xJ
	goto hW
hX:
	da = jY
	goto hY
hZ:
	f4 = 1
	m.StepsLeft = b - 1
	xN = Fn7690(m, f4, da, f1)
	a = m.M
	b = m.StepsLeft
	xO = m.G1
	if xO == f4 {
		j0 = da
		j1 = f4
		goto ae
	}
	jZ = xN
	goto h0
h1:
	m.G0 = c9 + 16
	j2 = jZ
	goto ad
cL:
	*(*int32)(unsafe.Add(a, uint32(d))) = f6
	bZ = bC
	b0 = c
	goto f
cN:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	x2 = base.B2i32(j4&1 == 0)
	if j4&1 == 0 {
		kE = aL
		kF = x2
		kG = aM
		kH = d
		kI = db
		gp = c
		kJ = f
		kK = aN
		kL = aO
		kM = aP
		kN = aQ
		kO = aR
		kP = aS
		kQ = aT
		goto c4
	}
	x3 = base.B2i32(d == 0)
	if d == 0 {
		bK = aL
		gl = x3
		ae = aM
		bL = d
		aV = db
		af = c
		bM = f
		bN = aN
		bO = aO
		bP = aP
		bQ = aQ
		bR = aR
		bS = aS
		bT = aT
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25273295
	x4 = *(*int32)(unsafe.Add(a, _consts[84]))
	bG = x4
	dc = c - -64
	goto cO
cP:
	dd = 0
	x6 = m.G1
	if x6 == 2 {
		goto h2
	}
	f7 = 25349432
	de = dc
	j5 = dd
	f8 = dd
	j6 = dd
h3:
	yg = m.G1
	if yg == 2 {
		goto h4
	}
	f9 = dd
h5:
	yn = m.G1
	if yn == 0 {
		goto h6
	}
	gb = j5
	gc = j6
h7:
	yo = m.G1
	j8 = 0
	if base.B2i32(yo == j8)|base.B2i32(f9 == j8) != 0 {
		goto h8
	}
	aU = gb
h9:
	yr = m.G1
	if yr == 0 {
		goto ia
	}
	gd = f8
ib:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(f9 == 1) != 0 {
		goto ic
	}
id:
	yw = m.G1
	if yw == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	yG = m.G1
	if yG == 1 {
		g = aL
		h = bG
		i = aM
		j = d
		k = dc
		l = c
		n = aN
		o = aO
		p = aP
		q = aQ
		r = aR
		s = aS
		t = aT
		u = 29
		goto a
	}
	df = kf
	goto cQ
h2:
	x7 = m.G2
	x8 = m.G2
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(x7))) = x9 - 20
	ya = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ya)))
	yb = *(*int32)(unsafe.Add(a, uint32(bH)))
	yc = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	yd = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ye = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	yf = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	f7 = yb
	de = yf
	j5 = yc
	f8 = yd
	j6 = ye
	goto h3
ag:
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = ke
	yz = m.G2
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(yz))) = yB + 4
	yC = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = f7
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = kc
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = kd
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = gc
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF + 20
	kf = 0
	goto af
h4:
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj - 4
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	f9 = ym
	goto h5
h6:
	j7 = m.G0
	ga = j7 - 16
	m.G0 = ga
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = de
	gb = j7
	gc = ga
	goto h7
h8:
	m.StepsLeft = b - 1
	yp = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	yq = m.G1
	if yq == 1 {
		kc = gb
		kd = f8
		ke = 0
		goto ag
	}
	aU = yp
	goto h9
ia:
	j9 = aU + 16
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if ys&32 != 0 {
		goto ig
	}
	ka = j9
ih:
	gd = ka
	goto ib
ig:
	yt = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = yt
	goto ih
ic:
	m.StepsLeft = b - 1
	Fn9443(m, aU, gd, f7, de)
	a = m.M
	b = m.StepsLeft
	kb = 1
	yv = m.G1
	if yv == kb {
		kc = aU
		kd = gd
		ke = kb
		goto ag
	}
	goto id
ie:
	m.G0 = gc + 16
	kf = aU
	goto af
cR:
	kg = 0
	yI = m.G1
	if yI == 2 {
		goto ii
	}
	gf = bG
	gg = df
	kh = kg
ij:
	yQ = m.G1
	if yQ == 2 {
		goto ik
	}
	gh = kg
il:
	yX = m.G1
	if yX == 0 {
		goto im
	}
	dg = gg
	dh = kh
in:
	y0 = m.G1
	ki = 0
	if base.B2i32(y0 == ki)|base.B2i32(gh == ki) != 0 {
		goto io
	}
	kj = dg
ip:
	y3 = m.G1
	if y3 != 0 {
		goto iq
	}
	di = dh + 8
ir:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(gh == 1) != 0 {
		goto is
	}
	kk = di
it:
	y7 = m.G1
	if y7 == 0 {
		goto iu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	zh = m.G1
	if zh == 1 {
		g = aL
		h = bG
		i = aM
		j = d
		k = df
		l = c
		n = aN
		o = aO
		p = aP
		q = aQ
		r = aR
		s = aS
		t = aT
		u = 30
		goto a
	}
	ko = kn
	goto cS
ii:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 12
	yM = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(yM)))
	yN = *(*int32)(unsafe.Add(a, uint32(ge)))
	yO = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	yP = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	gf = yN
	gg = yP
	kh = yO
	goto ij
ai:
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = km
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc + 4
	zd = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gf
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = kl
	*(*int32)(unsafe.Add(a, uint32(gj)+8)) = dh
	ze = m.G2
	zf = m.G2
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = zg + 12
	kn = 0
	goto ah
ik:
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT - 4
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	gh = yW
	goto il
im:
	yY = m.G0
	bJ = yY - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = gg
	m.StepsLeft = b - 1
	yZ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = yZ
	dg = bJ + 8
	dh = bJ
	goto in
io:
	m.StepsLeft = b - 1
	y1 = Fn9649(m, dg)
	a = m.M
	b = m.StepsLeft
	y2 = m.G1
	if y2 == 1 {
		kl = dg
		km = 0
		goto ai
	}
	kj = y1
	goto ip
iq:
	di = kj
	goto ir
is:
	gi = 1
	m.StepsLeft = b - 1
	y5 = Fn7690(m, gi, di, gf)
	a = m.M
	b = m.StepsLeft
	y6 = m.G1
	if y6 == gi {
		kl = di
		km = gi
		goto ai
	}
	kk = y5
	goto it
iu:
	m.G0 = dh + 16
	kn = kk
	goto ah
cT:
	*(*int32)(unsafe.Add(a, uint32(d))) = gk
	goto cU
cV:
	zk = base.B2i32(ae == 0)
	if ae == 0 {
		ap = aV
		aq = af
		goto b
	}
	dj = zk
	goto cW
cX:
	zm = m.G1
	if zm == 2 {
		goto iv
	}
	dk = bK
	gm = ae
iw:
	zt = m.G1
	zu = m.G1
	if zu == 2 {
		goto ix
	}
	kA = 0
iy:
	if base.B2i32(zt == 0)|base.B2i32(kA == 0) != 0 {
		goto iz
	}
	kB = dk
iA:
	zD = m.G1
	if zD == 0 {
		goto iB
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	zN = m.G1
	if zN == 1 {
		g = bK
		h = dj
		i = ae
		j = bL
		k = aV
		l = af
		n = bN
		o = bO
		p = bP
		q = bQ
		r = bR
		s = bS
		t = bT
		u = 31
		goto a
	}
	gn = kD
	goto cY
iv:
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp - 8
	zq = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(zq)))
	zr = *(*int32)(unsafe.Add(a, uint32(kz)))
	zs = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	dk = zr
	gm = zs
	goto iw
iC:
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = 0
	zG = m.G2
	zH = m.G2
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	*(*int32)(unsafe.Add(a, uint32(zG))) = zI + 4
	zJ = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = dk
	*(*int32)(unsafe.Add(a, uint32(kC)+4)) = gm
	zK = m.G2
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = zM + 8
	kD = 0
	goto aj
ix:
	zv = m.G2
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zv))) = zx - 4
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	kA = zA
	goto iy
iz:
	m.StepsLeft = b - 1
	zB = Fn8435(m, dk, gm)
	a = m.M
	b = m.StepsLeft
	zC = m.G1
	if zC == 1 {
		goto iC
	}
	kB = zB
	goto iA
iB:
	kD = kB
	goto aj
cZ:
	*(*int32)(unsafe.Add(a, uint32(af)+48)) = gn
	dl = af + 48
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn8439(m, ae, 25386882, dl)
	a = m.M
	b = m.StepsLeft
	zQ = m.G1
	if zQ == 1 {
		g = dl
		h = dj
		i = ae
		j = bL
		k = aV
		l = af
		n = bN
		o = bO
		p = bP
		q = bQ
		r = bR
		s = bS
		t = bT
		u = 32
		goto a
	}
	goto c2
c3:
	bZ = 0
	b0 = af
	goto f
c5:
	kR = kI
	goto c6
c8:
	kU = ax + 8
	zV = *(*int32)(unsafe.Add(a, uint32(kU)))
	dt = zV
	bX = kU
	goto c9
da:
	m.StepsLeft = b - 1
	zX = Fn11192(m, aW, dt, ds, bU, bV)
	a = m.M
	b = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		g = aW
		h = dt
		i = bU
		j = bV
		k = ds
		l = bW
		n = ax
		o = bX
		p = dn
		q = do
		r = dp
		s = dq
		t = dr
		u = 33
		goto a
	}
	ay = zX
	goto db
dc:
	if ay == 0 {
		ap = ay
		aq = bW
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = kV
	gq = kV
	goto dd
de:
	m.StepsLeft = b - 1
	Fn5669(m, aW, ay)
	a = m.M
	b = m.StepsLeft
	z1 = m.G1
	if z1 == 1 {
		g = aW
		h = gq
		i = bU
		j = bV
		k = ay
		l = bW
		n = ax
		o = bX
		p = dn
		q = do
		r = dp
		s = dq
		t = dr
		u = 34
		goto a
	}
	goto df
dg:
	z3 = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	kW = z3 | 1024
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(kW)
	kX = kW
	goto dh
di:
	dE = gr
	goto dj
dk:
	if dE != 0 {
		goto e
	}
	if ag&3 != 0 {
		goto e
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if z6&8 != 0 {
		goto e
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn10641(m, ag)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		g = ag
		h = dE
		i = du
		j = dv
		k = bY
		l = aX
		n = dx
		o = dy
		p = dz
		q = dA
		r = dB
		s = dC
		t = dD
		u = 35
		goto a
	}
	goto e
dn:
	Aa = m.G1
	if Aa == 2 {
		goto iD
	}
	gs = ag
iE:
	Ah = m.G1
	Ai = m.G1
	if Ai == 2 {
		goto iF
	}
	kY = 0
iG:
	if base.B2i32(Ah == 0)|base.B2i32(kY == 0) != 0 {
		goto iH
	}
iI:
	Aq = m.G1
	if Aq == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	AB = m.G1
	if AB == 1 {
		g = ag
		h = dE
		i = du
		j = dv
		k = bY
		l = aX
		n = dx
		o = dy
		p = dz
		q = dA
		r = dB
		s = dC
		t = dD
		u = 36
		goto a
	}
	goto do
iD:
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad - 4
	Ae = m.G2
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	gs = Ag
	goto iE
iJ:
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(As))) = 0
	At = m.G2
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	kZ = 4
	*(*int32)(unsafe.Add(a, uint32(At))) = Av + kZ
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Ax))) = gs
	Ay = m.G2
	Az = m.G2
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = AA + kZ
	goto ak
iF:
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al - 4
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	kY = Ao
	goto iG
iH:
	m.StepsLeft = b - 1
	Fn8395(m, gs)
	a = m.M
	b = m.StepsLeft
	Ap = m.G1
	if Ap == 1 {
		goto iJ
	}
	goto iI
dp:
	bZ = 1
	b0 = aX
	goto f
dq:
	k0 = ap
	goto dr
ds:
	m.G0 = b0 + 160
	m.StepsLeft = b
	return bZ
}
func Fn11293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, dE, dF, dG, dH, dI, w, dJ, dK, dL, dM, dN, dO, dP, dQ, d int32
	var c, e, r, bN, bO, P, Q, dR, dS, dT, dU, dV, dW, dX, f, dY int32
	var B, dZ, R, aH, d0, bP, bQ, d1, af, ag, x, d2, bR, bS, d3, bT int32
	var d4, d5, S, E, T, d6, bU, bV, d7, d8, d9, ea, eb, aI, ec, ed int32
	var ee, aJ, s, bW, ef, eg, eh, ei, ej, ek, el, aK, em, aL, en, bX int32
	var ah, eo, ai, aj, ep, bY, eq, er, aM, es, U, F, ak, et, eu, bZ int32
	var ev, b0, b1, aN, aO, b2, ew, ex, b3, ey, b4, aP, ez, b5, b6, b7 int32
	var b8, eA, eB, eC, eD, eE, eF, aQ, eG, eH, eI, aR, eJ, g, eK, eL int32
	var b9, eM, aS, eN, al, eO, ca, cb, eP, aT, eQ, cc, am, an, eR, cd int32
	var eS, eT, eU, ce, eV, eW, eX, aU, eY, cf, cg, ch, ci, eZ, aV, aW int32
	var aX, e0, e1, G, C, cj, u, aY, e2, ck, aZ, e3, cl, e4, V, y int32
	var z, e5, e6, e7, ao, e8, H, cm, e9, cn, co, fa, ap, fb, a0, a1 int32
	var aq, v, fc, a2, fd, fe, ff, fg, fh, a3, fi, fj, fk, W, a4, D int32
	var fl, fm, fn, fo, fp, fq, fr, cp, fs, cq, cr, cs, ft, ct, cu, fu int32
	var fv, cv, cw, fw, fx, cx, fy, fz, fA, fB, fC, fD, fE, a5, fF, fG int32
	var fH, X, fI, h, fJ, cy, fK, a6, fL, fM, fN, cz, fO, cA, cB, fP int32
	var a7, fQ, a8, ar, fR, a9, fS, fT, fU, fV, fW, cC, fX, fY, I, cD int32
	var fZ, f0, f1, f2, f3, f4, f5, ba, f6, cE, as, cF, f7, at, f8, cG int32
	var f9, ga, bb, gb, Y, cH, gc, gd, bc, ge, gf, cI, gg, cJ, gh, cK int32
	var cL, cM, gi, gj, gk, gl, gm, gn, cN, gp, gq, gr, bd, gs, au, gt int32
	var gu, gv, cO, gw, gx, J, Z, be, bf, gy, gz, cP, bg, cQ, gA, bh int32
	var aa, av, gB, cR, aw, ax, bi, bj, gC, bk, gD, gE, gF, gG, gH, cS int32
	var gI, gJ, K, cT, gK, gL, gM, gN, gO, gP, gQ, bl, gR, cU, ay, cV int32
	var gS, az, gT, cW, gU, gV, bm, gW, ab, cX, gX, gY, bn, gZ, g0, cY int32
	var g1, cZ, g2, c0, c1, c2, g3, g4, g5, g6, g7, g8, c3, g9, ha, hb int32
	var bo, hc, bp, hd, he, bq, ac, c4, br, bs, bt, bu, hf, c5, c6, bv int32
	var aA, c7, c8, bw, bx, by, hg, c9, da, hh, db, hi, aB, aC, ad, hj int32
	var dc, hk, hl, hm, hn, ho, bz, hp, hq, hr, bA, t, dd, hs, ht, hu int32
	var hv, hw, hx, hy, bB, hz, bC, hA, de, aD, hB, aE, aF, hC, df, hD int32
	var hE, bD, hF, ae, L, aG, hG, hH, dg, hI, dh, di, bE, bF, dj, hJ int32
	var hK, dk, hL, dl, bG, hM, dm, dn, do, dp, hN, hO, hP, hQ, hR, hS int32
	var bH, hT, hU, hV, bI, hW, N, hX, dq, hY, dr, hZ, ds, h0, dt, bJ int32
	var du, dv, dw, dx, dy, h1, dz, bK, bL, dA, bM, dB, dC, dD, h2, h3 int32
	var h4, i, j, k, l, n, o, p, q, h5, h6, h7, h8, h9, ia, A int32
	var ib, ic, id int32
	O = 0
	dE = m.G1
	if dE == 2 {
		goto r
	}
	d = l0
	c = l1
	e = l2
	r = l3
	bN = O
	bO = O
	P = O
	Q = O
s:
	dR = m.G1
	if dR == 2 {
		goto t
	}
	f = O
u:
	dY = m.G1
	if dY != 0 {
		goto v
	}
	B = e & 1
w:
	dZ = m.G1
	if dZ == 0 {
		goto x
	}
	af = bN
	ag = P
	x = Q
y:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	S = af
	E = B
	T = ag
A:
	d6 = m.G1
	bU = 0
	if base.B2i32(d6 == bU)|base.B2i32(f == bU) != 0 {
		goto B
	}
	g = e
C:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	aS = S
E:
	eN = m.G1
	if eN == 0 {
		goto F
	}
	al = aS
G:
	eO = m.G1
	if eO == 0 {
		goto H
	}
	am = al
	an = E
I:
	eR = m.G1
	if an != 0 {
		goto J
	}
	cd = 1
K:
	if cd != 0 {
		goto L
	}
	aU = d
M:
	eY = m.G1
	if eY == 0 {
		goto N
	}
	aV = aU
	aW = am
	aX = an
h:
	e0 = m.G1
	if e0 == 0 {
		goto O
	}
	G = aV
	C = g
	cj = aW
	u = aX
	aY = T
P:
	e2 = m.G1
	if e2 == 0 {
		goto Q
	}
	V = cj
	y = aY
	z = x
R:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
	ao = r
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
	a0 = G
	a1 = C
	aq = ao
	v = V
V:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	h = a1
X:
	fJ = m.G1
	if fJ == 0 {
		goto Y
	}
	a6 = a0
Z:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	cz = a6
ab:
	fO = m.G1
	if fO == 0 {
		goto ac
	}
	a8 = cz
	ar = aq
ad:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	au = a8
af:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	cO = au
ah:
	gw = m.G1
	if gw == 0 {
		goto ai
	}
	J = cO
	Z = h
	be = ar
	bf = v
i:
	gy = m.G1
	if gy == 0 {
		goto aj
	}
	aw = Z
	ax = be
	bi = bf
	bj = u
ak:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	bp = aw
am:
	hd = m.G1
	if hd == 0 {
		goto an
	}
	bq = J
	ac = bp
	c4 = ax
	br = bi
	bs = bj
	bt = y
	bu = z
ao:
	hf = m.G1
	if hf == 0 {
		goto ap
	}
	c6 = c4
aq:
	bv = bq
	aA = ac
	c7 = c6
	c8 = br
	bw = bs
	bx = bt
	by = bu
ar:
	hg = m.G1
	if hg == 0 {
		goto as
	}
	aB = bv
	aC = c7
	ad = c8
at:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
	N = aA
av:
	hX = m.G1
	if hX == 0 {
		goto aw
	}
	dt = aB
	bJ = N
	du = aC
	dv = ad
	dw = bw
	dx = bx
	dy = by
ax:
	h1 = m.G1
	if h1 != 0 {
		goto ay
	}
	dz = int32(uint32(bJ) >> 4)
az:
	bK = dt
	bL = bJ
	dA = du
	bM = dz
	dB = dw
	dC = dx
	dD = dy
aA:
	h2 = m.G1
	if h2|bM&32 == 0 {
		goto a
	}
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(f == 10) != 0 {
		goto aB
	}
a:
	m.StepsLeft = b
	return
r:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 32
	dI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	dK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = dJ
	c = dQ
	e = dK
	r = dL
	bN = dM
	bO = dN
	P = dO
	Q = dP
	goto s
b:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = q
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 32
	m.StepsLeft = b
	return
t:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	f = dX
	goto u
v:
	B = bO
	goto w
x:
	if B == 0 {
		goto aC
	}
	d0 = base.B2i32(e&16 == 0)
	if e&16 == 0 {
		bq = d
		ac = e
		c4 = r
		br = d0
		bs = B
		bt = P
		bu = Q
		goto ao
	}
	bP = int32(uint32(e) >> 4)
aD:
	bQ = d + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	af = base.B2i32(bP&64 == 0)
	ag = bQ
	x = d1
	goto y
aC:
	R = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if R&1 != 0 {
		bP = R
		goto aD
	}
	aH = R & 64
	if aH != 0 {
		bv = d
		aA = e
		c7 = aH
		c8 = R
		bw = B
		bx = P
		by = Q
		goto ar
	}
	bK = d
	bL = e
	dA = aH
	bM = R
	dB = B
	dC = P
	dD = Q
	goto aA
z:
	if af != 0 {
		G = d
		C = e
		cj = af
		u = B
		aY = ag
		goto P
	}
	bR = x - 8
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR
	bS = c + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = d3 - 2
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	d4 = *(*int32)(unsafe.Add(a, uint32(x-4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	S = d5
	E = d4
	T = bT
	goto A
B:
	bV = 0
	d7 = m.G1
	if d7 == 2 {
		goto aE
	}
	aJ = e
	s = E
	bW = bV
aF:
	ef = m.G1
	if ef == 2 {
		goto aG
	}
	aK = bV
aH:
	em = m.G1
	if em != 0 {
		goto aI
	}
	aL = base.B2i32(s == 0)
aJ:
	en = m.G1
	if en == 0 {
		goto aK
	}
	ai = aJ
	aj = aL
aL:
	ep = m.G1
	bY = 0
	if base.B2i32(ep == bY)|base.B2i32(aK == bY) != 0 {
		goto aM
	}
	aM = s
aN:
	es = m.G1
	if es == 0 {
		aN = ai
		aO = aM
		b2 = aj
		goto aO
	}
	U = ai
	F = aM
	ak = aj
aP:
	et = m.G1
	if et == 0 {
		goto aQ
	}
	b1 = U
aR:
	aN = b1
	aO = F
	b2 = ak
aO:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aK == 1) != 0 {
		goto aS
	}
	b4 = aN
aT:
	aP = b4
j:
	ez = m.G1
	if ez == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eJ = m.G1
	if eJ == 1 {
		i = d
		j = e
		k = r
		l = S
		n = E
		o = T
		p = x
		q = 0
		goto b
	}
	g = aR
	goto C
aE:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	ed = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = ec
	s = ee
	bW = ed
	goto aF
k:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = b8
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = b7
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	aR = 0
	goto d
aG:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aK = el
	goto aH
aI:
	aL = bW
	goto aJ
aK:
	if aL != 0 {
		goto l
	}
	if s&3 != 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if bX&31 == 8 {
		U = aJ
		F = s
		ak = bX
		goto aP
	}
l:
	ah = 2
	eo = base.B2i32(s == ah)
	if s == ah {
		aP = ah
		goto j
	}
	ai = ah
	aj = eo
	goto aL
aM:
	m.StepsLeft = b - 1
	eq = Fn6040(m, s)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		b5 = ai
		b6 = s
		b7 = aj
		b8 = 0
		goto k
	}
	aM = eq
	goto aN
aQ:
	if U&1 != 0 {
		goto aV
	}
	eu = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bZ = eu
aW:
	if bZ&2048 != 0 {
		goto aX
	}
	if ak&32768 != 0 {
		goto aY
	}
	b0 = int32(uint32(ak)>>16) & 15
aZ:
	if b0 == 0 {
		aP = F
		goto j
	}
	b1 = F
	goto aR
aV:
	bZ = int32(uint32(U) >> 4)
	goto aW
aX:
	aR = F
	goto d
aY:
	ev = *(*int32)(unsafe.Add(a, uint32(F+28)))
	b0 = ev
	goto aZ
aS:
	m.StepsLeft = b - 1
	ex = Fn6032(m, aO)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	ey = m.G1
	if ey == b3 {
		b5 = aN
		b6 = aO
		b7 = b2
		b8 = b3
		goto k
	}
	b4 = ex
	goto aT
aU:
	aR = aP
	goto d
D:
	m.StepsLeft = b - 1
	eL = Fn11311(m, d, c, S, r)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eM = m.G1
	if eM == b9 {
		i = d
		j = g
		k = r
		l = S
		n = E
		o = T
		p = x
		q = b9
		goto b
	}
	aS = eL
	goto E
F:
	if aS != 0 {
		goto a
	}
	al = base.B2i32(g == 2)
	goto G
H:
	if al != 0 {
		aV = d
		aW = al
		aX = E
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = ca & 32768
	if cb == 0 {
		goto a0
	}
	eP = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aT = eP
a1:
	eQ = base.B2i32(aT == 0)
	if aT == 0 {
		aV = d
		aW = eQ
		aX = cb
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+24)))
	am = cc
	an = base.B2i32(cc == 0)
	goto I
a0:
	aT = int32(uint32(ca)>>16) & 15
	goto a1
J:
	cd = eR
	goto K
L:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 2) != 0 {
		goto a2
	}
	ce = d
a3:
	eV = m.G1
	if eV == 0 {
		goto a4
	}
	aU = ce
	goto M
a2:
	m.StepsLeft = b - 1
	eT = Fn4046(m, am, g)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = d
		j = g
		k = r
		l = am
		n = an
		o = T
		p = x
		q = 2
		goto b
	}
	ce = eT
	goto a3
a4:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eW | 8192
	if r == -3 {
		goto a
	}
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(eX)
	m.StepsLeft = b
	return
N:
	cf = 4
	cg = aU + cf
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = g
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch + cf
	ci = c + 16
	eZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = eZ + 1
	m.StepsLeft = b
	return
O:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(e1)
	m.StepsLeft = b
	return
Q:
	ck = x - 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = ck
	aZ = c + 16
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cl = e3 - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cl
	e4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	V = e4
	y = cl
	z = aZ
	goto R
S:
	m.StepsLeft = b - 1
	e6 = Fn11311(m, G, c, V, r)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		i = G
		j = C
		k = r
		l = V
		n = u
		o = y
		p = z
		q = 3
		goto b
	}
	ao = e6
	goto T
U:
	if ao != 0 {
		J = G
		Z = C
		be = ao
		bf = V
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+24)))
	cm = base.B2i32(H == 0)
	if H == 0 {
		J = G
		Z = C
		be = cm
		bf = H
		goto i
	}
	if u != 0 {
		goto a5
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cn = e9
a6:
	if cn&32 != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if co&8192 != 0 {
		goto a7
	}
	fa = *(*int32)(unsafe.Add(a, uint32(H+12)))
	ap = fa
a8:
	fb = base.B2i32(ap <= 0)
	if ap <= 0 {
		goto a
	}
	a0 = fb
	a1 = ap
	aq = cm
	v = H
	goto V
a5:
	cn = int32(uint32(C) >> 4)
	goto a6
a7:
	ap = int32(uint32(co)>>15) & 127
	goto a8
W:
	a2 = 0
	fd = m.G1
	if fd == 2 {
		goto a9
	}
	W = a2
	a4 = a2
	D = v
ba:
	fl = m.G1
	if fl == 2 {
		goto bb
	}
	cp = a2
bc:
	fs = m.G1
	if fs|W == 0 {
		goto bd
	}
	fv = m.G1
	cv = 0
	if base.B2i32(fv == cv)|base.B2i32(cp == cv) != 0 {
		goto be
	}
	cx = W
bf:
	fy = m.G1
	if fy == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fI = m.G1
	if fI == 1 {
		i = a0
		j = a1
		k = aq
		l = v
		n = u
		o = y
		p = z
		q = 4
		goto b
	}
	h = X
	goto X
a9:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(a3)))
	fj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	W = fi
	a4 = fj
	D = fk
	goto ba
bh:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = D
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	X = 0
	goto c
bb:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cp = fr
	goto bc
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if cq&8192 == 0 {
		goto bi
	}
	cs = int32(uint32(cq)>>15) & 127
	if cs == 0 {
		goto bj
	}
	ct = cs
	cu = D + 12
bk:
	fu = *(*int32)(unsafe.Add(a, uint32(cu+ct<<2-4)))
	X = fu
	goto c
bl:
	ft = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ct = cr
	cu = ft
	goto bk
bi:
	cr = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if cr != 0 {
		goto bl
	}
	X = 2
	goto c
bj:
	X = 2
	goto c
be:
	cw = 1
	m.StepsLeft = b - 1
	fw = Fn4063(m, W, a4, D, cw)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == cw {
		goto bh
	}
	cx = fw
	goto bf
bg:
	X = cx
	goto c
Y:
	if h == 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	fK = base.B2i32(cy&8223 != 8200)
	if cy&8223 != 8200 {
		goto a
	}
	a6 = fK
	goto Z
aa:
	m.StepsLeft = b - 1
	fM = Fn4049(m, v)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = a6
		j = h
		k = aq
		l = v
		n = u
		o = y
		p = z
		q = 5
		goto b
	}
	cz = fM
	goto ab
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	cB = cA & 32768
	if cB == 0 {
		goto bm
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h+28)))
	a7 = fP
bn:
	fQ = base.B2i32(a7 == 0)
	if a7 == 0 {
		goto a
	}
	a8 = fQ
	ar = cB
	goto ad
bm:
	a7 = int32(uint32(cA)>>16) & 15
	goto bn
ae:
	a9 = 0
	fS = m.G1
	if fS == 2 {
		goto bo
	}
	I = h
	cD = a9
bp:
	fZ = m.G1
	if fZ == 2 {
		goto bq
	}
	ba = a9
br:
	f6 = m.G1
	if f6 == 0 {
		goto bs
	}
	as = cD
	cF = a9
bt:
	f7 = m.G1
	if f7 == 0 {
		goto bu
	}
	at = as
bv:
	f8 = m.G1
	cG = 0
	if base.B2i32(f8 == cG)|base.B2i32(ba == cG) != 0 {
		goto bw
	}
	bb = I
bx:
	gb = m.G1
	if gb == 0 {
		goto by
	}
	Y = bb
	cH = at
bz:
	gc = m.G1
	if gc == 0 {
		goto bA
	}
	bc = cH
bB:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(ba == 1) != 0 {
		goto bC
	}
	cJ = Y
bD:
	gh = m.G1
	if gh == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gs = m.G1
	if gs == 1 {
		i = a8
		j = h
		k = ar
		l = v
		n = u
		o = y
		p = z
		q = 6
		goto b
	}
	au = bd
	goto af
bo:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 8
	fW = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)))
	fY = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	I = fX
	cD = fY
	goto bp
m:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = cM
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cK
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cL
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 8
	bd = 0
	goto e
bq:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	ba = f5
	goto br
bs:
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	as = cE
	cF = cE & 32768
	goto bt
bu:
	if cF != 0 {
		Y = I
		cH = as
		goto bz
	}
	at = int32(uint32(as)>>16) & 15
	goto bv
bw:
	m.StepsLeft = b - 1
	f9 = Fn6033(m, I, at)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		cK = I
		cL = at
		cM = 0
		goto m
	}
	bb = f9
	goto bx
by:
	bd = bb
	goto e
bA:
	gd = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	bc = gd
	goto bB
bC:
	m.StepsLeft = b - 1
	gf = Fn6033(m, Y, bc)
	a = m.M
	b = m.StepsLeft
	cI = 1
	gg = m.G1
	if gg == cI {
		cK = Y
		cL = bc
		cM = cI
		goto m
	}
	cJ = gf
	goto bD
bE:
	bd = cJ
	goto e
ag:
	m.StepsLeft = b - 1
	gu = Fn4046(m, v, au)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		i = au
		j = h
		k = ar
		l = v
		n = u
		o = y
		p = z
		q = 7
		goto b
	}
	cO = gu
	goto ah
ai:
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(gx)
	m.StepsLeft = b
	return
aj:
	if u != 0 {
		goto bF
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	cP = gz
bG:
	if cP&32 != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bg <= 0 {
		goto a
	}
	cQ = 4
	gA = *(*int32)(unsafe.Add(a, uint32(J+cQ)))
	bh = gA - cQ
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	if aa == 0 {
		goto a
	}
	if aa&3 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if av&8223 != 8200 {
		goto a
	}
	if av&32768 != 0 {
		goto bH
	}
	cR = int32(uint32(av)>>16) & 15
bI:
	if cR == 0 {
		goto bJ
	}
	aw = aa
	ax = bh
	bi = bg
	bj = av
	goto ak
bF:
	cP = int32(uint32(Z) >> 4)
	goto bG
bH:
	gB = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	cR = gB
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(J+4))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bg - 1
	m.StepsLeft = b
	return
al:
	bk = 0
	gD = m.G1
	if gD == 2 {
		goto bK
	}
	K = aw
	cT = bk
bL:
	gK = m.G1
	if gK == 2 {
		goto bM
	}
	bl = bk
bN:
	gR = m.G1
	if gR == 0 {
		goto bO
	}
	ay = cT
	cV = bk
bP:
	gS = m.G1
	if gS == 0 {
		goto bQ
	}
	az = ay
bR:
	gT = m.G1
	cW = 0
	if base.B2i32(gT == cW)|base.B2i32(bl == cW) != 0 {
		goto bS
	}
	bm = K
bT:
	gW = m.G1
	if gW == 0 {
		goto bU
	}
	ab = bm
	cX = az
bV:
	gX = m.G1
	if gX == 0 {
		goto bW
	}
	bn = cX
bX:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bl == 1) != 0 {
		goto bY
	}
	cZ = ab
bZ:
	g2 = m.G1
	if g2 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hc = m.G1
	if hc == 1 {
		i = J
		j = aw
		k = ax
		l = bi
		n = bj
		o = y
		p = z
		q = 8
		goto b
	}
	bp = bo
	goto am
bK:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 8
	gH = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(cS)))
	gJ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	K = gI
	cT = gJ
	goto bL
n:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = c2
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c0
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = c1
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 8
	bo = 0
	goto f
bM:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	bl = gQ
	goto bN
bO:
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = cU
	cV = cU & 32768
	goto bP
bQ:
	if cV != 0 {
		ab = K
		cX = ay
		goto bV
	}
	az = int32(uint32(ay)>>16) & 15
	goto bR
bS:
	m.StepsLeft = b - 1
	gU = Fn6033(m, K, az)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		c0 = K
		c1 = az
		c2 = 0
		goto n
	}
	bm = gU
	goto bT
bU:
	bo = bm
	goto f
bW:
	gY = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bn = gY
	goto bX
bY:
	m.StepsLeft = b - 1
	g0 = Fn6033(m, ab, bn)
	a = m.M
	b = m.StepsLeft
	cY = 1
	g1 = m.G1
	if g1 == cY {
		c0 = ab
		c1 = bn
		c2 = cY
		goto n
	}
	cZ = g0
	goto bZ
b0:
	bo = cZ
	goto f
an:
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(he)
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp
	m.StepsLeft = b
	return
ap:
	c5 = base.B2i32(ac&1024 == 0)
	if ac&1024 == 0 {
		dt = bq
		bJ = ac
		du = c5
		dv = br
		dw = bs
		dx = bt
		dy = bu
		goto ax
	}
	c6 = c5
	goto aq
as:
	c9 = 4
	da = bv + c9
	hh = *(*int32)(unsafe.Add(a, uint32(da)))
	db = hh - c9
	hi = *(*int32)(unsafe.Add(a, uint32(db)))
	aB = da
	aC = hi
	ad = db
	goto at
au:
	dc = 0
	hk = m.G1
	if hk == 2 {
		goto b1
	}
	bA = aA
	t = aC
	dd = dc
b2:
	hs = m.G1
	if hs == 2 {
		goto b3
	}
	bB = dc
b4:
	hz = m.G1
	if hz != 0 {
		goto b5
	}
	bC = base.B2i32(t == 0)
b6:
	hA = m.G1
	if hA == 0 {
		goto b7
	}
	aE = bA
	aF = bC
b8:
	hC = m.G1
	df = 0
	if base.B2i32(hC == df)|base.B2i32(bB == df) != 0 {
		goto b9
	}
	bD = t
ca:
	hF = m.G1
	if hF == 0 {
		bE = aE
		bF = bD
		dj = aF
		goto cb
	}
	ae = aE
	L = bD
	aG = aF
cc:
	hG = m.G1
	if hG == 0 {
		goto cd
	}
	di = ae
ce:
	bE = di
	bF = L
	dj = aG
cb:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bB == 1) != 0 {
		goto cf
	}
	dl = bE
cg:
	bG = dl
o:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hW = m.G1
	if hW == 1 {
		i = aB
		j = aA
		k = aC
		l = ad
		n = bw
		o = bx
		p = by
		q = 9
		goto b
	}
	N = bI
	goto av
b1:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bz)))
	hq = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = hp
	t = hr
	dd = hq
	goto b2
p:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dp
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dm
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = do
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	bI = 0
	goto g
b3:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bB = hy
	goto b4
b5:
	bC = dd
	goto b6
b7:
	if bC != 0 {
		goto q
	}
	if t&3 != 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	if de&31 == 8 {
		ae = bA
		L = t
		aG = de
		goto cc
	}
q:
	aD = 2
	hB = base.B2i32(t == aD)
	if t == aD {
		bG = aD
		goto o
	}
	aE = aD
	aF = hB
	goto b8
b9:
	m.StepsLeft = b - 1
	hD = Fn6040(m, t)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		dm = aE
		dn = t
		do = aF
		dp = 0
		goto p
	}
	bD = hD
	goto ca
cd:
	if ae&1 != 0 {
		goto ci
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	dg = hH
cj:
	if dg&2048 != 0 {
		goto ck
	}
	if aG&32768 != 0 {
		goto cl
	}
	dh = int32(uint32(aG)>>16) & 15
cm:
	if dh == 0 {
		bG = L
		goto o
	}
	di = L
	goto ce
ci:
	dg = int32(uint32(ae) >> 4)
	goto cj
ck:
	bI = L
	goto g
cl:
	hI = *(*int32)(unsafe.Add(a, uint32(L+28)))
	dh = hI
	goto cm
cf:
	m.StepsLeft = b - 1
	hK = Fn6032(m, bF)
	a = m.M
	b = m.StepsLeft
	dk = 1
	hL = m.G1
	if hL == dk {
		dm = bE
		dn = bF
		do = dj
		dp = dk
		goto p
	}
	dl = hK
	goto cg
ch:
	bI = bG
	goto g
aw:
	if N != 2 {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(aB))) = ad
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(hZ)
	ds = c + 16
	h0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = h0 - 1
	m.StepsLeft = b
	return
cp:
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	m.StepsLeft = b
	return
cn:
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if dq&32768 == 0 {
		goto cq
	}
	hY = *(*int32)(unsafe.Add(a, uint32(N+28)))
	dr = hY
cr:
	if dr != 0 {
		goto cp
	}
	goto co
cq:
	dr = int32(uint32(dq)>>16) & 15
	goto cr
ay:
	dz = dv
	goto az
aB:
	m.StepsLeft = b - 1
	Fn11312(m, bK, c, bL)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		i = bK
		j = bL
		k = dA
		l = bM
		n = dB
		o = dC
		p = dD
		q = 10
		goto b
	}
	goto a
	goto a
}
