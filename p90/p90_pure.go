package p90

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p80"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, eJ, eK, eL, eM, eN, y, eO, eP, eQ, eR, eS, bi, bj, X, cX int32
	var j, eT, eU, eV, eW, eX, eY, eZ, c, e0, e1, t, z, Y, u, e2 int32
	var cY, e3, e4, Z, e5, e6, cZ, e7, bk, e8, e9, fa, aa, q, ab, fb int32
	var fc, fd, v, fe, c0, bl, bm, ff, s, fg, bn, fh, fi, fj, fk, fl int32
	var bo, fm, fn, fo, ac, c1, c2, fp, fq, fr, fs, ft, fu, fv, c3, fw int32
	var fx, bp, c4, bq, br, fy, c5, fz, fA, c6, fB, fC, fD, fE, fF, fG int32
	var fH, bs, fI, fJ, fK, c7, fL, w, fM, c8, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, A, fV, fW, fX, B, fY, fZ, f0, d, f1, f2, f3, C, f4 int32
	var f5, ad, f6, f7, f8, f9, ga, gb, bt, gc, gd, ge, bu, bv, ae, gf int32
	var gg, gh, gi, gj, gk, gl, bw, gm, c9, gn, gp, af, gq, da, gr, gs int32
	var db, dc, gt, gu, gv, gw, gx, gy, bx, gz, gA, gB, dd, gC, l, gD int32
	var de, df, gE, gF, gG, gH, gI, dg, gJ, gK, o, ag, gL, gM, gN, gO int32
	var gP, gQ, gR, ah, gS, dh, gT, di, dj, gU, D, dk, ai, dl, gV, dm int32
	var gW, gX, gY, dn, gZ, g0, g1, g2, by, g3, g4, g5, bz, bA, g6, g7 int32
	var g8, g9, ha, hb, do, hc, hd, he, hf, hg, k, hh, hi, hj, hk, hl int32
	var hm, aj, hn, ho, hp, hq, bB, ak, bC, bD, hr, hs, ht, hu, hv, hw int32
	var hx, bE, hy, dp, hz, hA, bF, hB, dq, hC, dr, ds, hD, hE, hF, hG int32
	var hH, hI, al, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, am, hT, hU int32
	var hV, hW, bG, an, bH, bI, hX, hY, hZ, h0, h1, h2, h3, bJ, h4, dt int32
	var h5, h6, bK, h7, du, h8, dv, dw, h9, ia, ib, ic, id, ie, ao, ig int32
	var ih, ii, ij, ik, dx, il, im, in, io, ip, ap, iq, ir, is, it, bL int32
	var aq, bM, bN, iu, iv, iw, ix, iy, iz, iA, bO, iB, dy, iC, iD, bP int32
	var iE, dz, iF, dA, dB, iG, iH, iI, iJ, iK, iL, ar, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, as, iW, iX, iY, iZ, bQ, at, bR, bS, i0 int32
	var i1, i2, i3, i4, i5, i6, bT, i7, dC, i8, i9, bU, ja, dD, jb, dE int32
	var dF, jc, jd, je, jf, jg, jh, au, ji, jj, jk, jl, jm, dG, jn, jo int32
	var jp, jq, jr, av, js, jt, ju, jv, aw, E, bV, bW, jw, jx, jy, jz int32
	var jA, jB, jC, ax, jD, dH, dI, jE, jF, ay, jG, jH, dJ, jI, bX, jJ int32
	var dK, jK, bY, bZ, b0, jL, jM, jN, jO, jP, jQ, az, jR, jS, jT, jU int32
	var jV, F, jW, jX, jY, jZ, j0, G, j1, j2, j3, j4, j5, b1, b2, b3 int32
	var b4, dL, j6, j7, j8, j9, ka, kb, kc, b5, kd, ke, aA, kf, dM, kg int32
	var kh, x, ki, dN, kj, kk, H, dO, kl, km, dP, kn, ko, dQ, dR, dS int32
	var kp, kq, kr, ks, kt, ku, I, kv, kw, kx, dT, ky, b6, kz, kA, dU int32
	var J, kB, dV, kC, kD, kE, kF, kG, aB, kH, kI, kJ, kK, aC, K, b7 int32
	var b8, kL, kM, kN, kO, kP, kQ, kR, aD, kS, dW, dX, kT, kU, aE, kV int32
	var kW, dY, kX, b9, kY, dZ, kZ, ca, cb, cc, k0, k1, k2, k3, k4, k5 int32
	var aF, k6, k7, k8, k9, la, lb, lc, ld, le, lf, aG, lg, lh, li, lj int32
	var aH, L, cd, ce, lk, ll, lm, ln, lo, lp, lq, aI, lr, d0, d1, ls int32
	var lt, aJ, lu, lv, d2, lw, cf, lx, d3, ly, cg, ch, ci, lz, lA, lB int32
	var lC, lD, lE, aK, lF, lG, lH, lI, lJ, lK, lL, aL, lM, lN, n, lO int32
	var lP, lQ, lR, lS, lT, cj, lU, lV, lW, ck, cl, aM, lX, lY, lZ, l2 int32
	var l3, l4, l5, cm, l6, d4, l7, l8, aN, l9, d5, ma, mb, d6, d7, mc int32
	var md, me, mf, mg, mh, cn, mi, mj, mk, d8, ml, aO, mm, mn, mo, mp int32
	var mq, r, mr, d9, ms, mt, mu, mv, mw, mx, my, p, mz, mA, mB, mC int32
	var mD, mE, mF, co, mG, ea, mH, mI, mJ, N, eb, aP, ec, mK, ed, mL int32
	var mM, mN, ee, mO, mP, ef, mQ, mR, mS, mT, mU, eg, mV, mW, mX, mY int32
	var mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, aQ, m9, na, nb, nc, aR int32
	var O, cp, cq, nd, ne, nf, ng, nh, ni, nj, aS, nk, eh, ei, nl, nm int32
	var aT, nn, no, ej, np, cr, nq, ek, nr, cs, ct, cu, ns, nt, nu, nv int32
	var nw, nx, aU, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, aV, nI, nJ int32
	var nK, nL, aW, P, cv, cw, nM, nN, nO, nP, nQ, nR, nS, aX, nT, el int32
	var em, nU, nV, aY, nW, nX, en, nY, cx, nZ, eo, n0, cy, cz, cA, n1 int32
	var n2, n3, n4, n5, n6, aZ, n7, n8, n9, oa, ob, oc, od, oe, of, og int32
	var a0, oh, oi, oj, ok, a1, Q, cB, cC, ol, om, on, oo, op, oq, or int32
	var a2, os, ep, eq, ot, ou, a3, ov, ow, er, ox, cD, oy, es, oz, cE int32
	var cF, cG, oA, oB, oC, oD, oE, oF, a4, oG, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, oP, a5, oQ, oR, oS, oT, a6, R, cH, cI, oU, oV, oW, oX int32
	var oY, oZ, o0, a7, o1, et, eu, o2, o3, a8, o4, o5, ev, o6, cJ, o7 int32
	var ew, o8, cK, cL, cM, o9, pa, pb, pc, pd, pe, a9, pf, pg, ph, pi int32
	var pj, ex, pk, pl, pm, pn, po, ba, pp, pq, pr, ps, bb, S, cN, cO int32
	var pt, pu, pv, pw, px, py, pz, bc, pA, ey, ez, pB, pC, bd, pD, pE int32
	var eA, pF, cP, pG, eB, pH, cQ, cR, cS, pI, pJ, pK, pL, pM, pN, be int32
	var pO, pP, pQ, pR, pS, pT, pU, T, U, pV, eC, pW, pX, pY, cT, pZ int32
	var bf, p0, p1, p2, p3, p4, p5, eD, p6, p7, bg, cU, p8, p9, qa, qb int32
	var qc, qd, qe, qf, eE, cV, eF, qg, qh, eG, qi, qj, qk, ql, qm, qn int32
	var qo, eH, qp, qq, qr, eI, qs, cW, qt, qu, qv, bh, qw, e, f, g int32
	var h, i, qx, qy, qz, qA, qB, qC, V, qD, qE, qF int32
	_ = km
	W = 0
	eJ = m.G1
	if eJ == 2 {
		goto P
	}
	bi = l0
	bj = l1
	X = W
	cX = W
	j = W
Q:
	eT = m.G1
	if eT == 2 {
		goto R
	}
	c = W
S:
	e0 = m.G1
	if e0 == 0 {
		goto T
	}
	z = bi
	Y = bj
	u = cX
U:
	e2 = m.G1
	cY = 0
	if base.B2i32(e2 == cY)|base.B2i32(c == cY) != 0 {
		goto V
	}
W:
	e4 = m.G1
	if e4 != 0 {
		goto X
	}
	Z = 0
Y:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(c == 1) != 0 {
		goto Z
	}
	bk = z
aa:
	e8 = m.G1
	if e8 == 0 {
		goto ab
	}
	aa = bk
	q = Z
	ab = X
ac:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(c == 2) != 0 {
		goto ad
	}
	v = aa
ae:
	fe = m.G1
	if fe == 0 {
		goto af
	}
	s = ab
ag:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(c == 3) != 0 {
		goto ah
	}
	w = v
ai:
	fM = m.G1
	if w != 0 {
		goto aj
	}
	c8 = 1
ak:
	if c8 == 0 {
		bh = q
		goto b
	}
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(c == 4) != 0 {
		goto al
	}
am:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(c == 5) != 0 {
		goto an
	}
ao:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(c == 6) != 0 {
		goto ap
	}
aq:
	fT = m.G1
	if fT == 0 {
		goto ar
	}
	A = w
as:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(c == 7) != 0 {
		goto at
	}
	B = q
au:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(c == 8) != 0 {
		goto av
	}
	d = A
aw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(c == 9) != 0 {
		goto ax
	}
	C = B
ay:
	f4 = m.G1
	if f4 == 0 {
		goto az
	}
	ad = s
aA:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(c == 10) != 0 {
		goto aB
	}
	l = ad
aC:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 11) != 0 {
		goto aD
	}
aE:
	hg = m.G1
	if hg != 0 {
		goto aF
	}
	k = 1
aG:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 12) != 0 {
		goto aH
	}
aI:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 13) != 0 {
		goto aJ
	}
aK:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(c == 14) != 0 {
		goto aL
	}
aM:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 15) != 0 {
		goto aN
	}
aO:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(c == 16) != 0 {
		goto aP
	}
aQ:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(c == 17) != 0 {
		goto aR
	}
	b6 = l
aS:
	kz = m.G1
	if kz == 0 {
		goto aT
	}
	J = b6
aU:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(c == 18) != 0 {
		goto aV
	}
aW:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(c == 19) != 0 {
		goto aX
	}
aY:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(c == 20) != 0 {
		goto aZ
	}
	aL = J
a0:
	lM = m.G1
	if lM == 0 {
		goto a1
	}
	n = j
a2:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(c == 21) != 0 {
		goto a3
	}
	aO = aL
a4:
	mm = m.G1
	if mm == 0 {
		goto a5
	}
a6:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(c == 22) != 0 {
		goto a7
	}
a8:
	mp = m.G1
	if mp == 0 {
		goto a9
	}
	r = aO
ba:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(c == 23) != 0 {
		goto bb
	}
bc:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(c == 24) != 0 {
		goto bd
	}
be:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(c == 25) != 0 {
		goto bf
	}
bg:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(c == 26) != 0 {
		goto bh
	}
bi:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(c == 27) != 0 {
		goto bj
	}
bk:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(c == 28) != 0 {
		goto bl
	}
bm:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(c == 29) != 0 {
		goto bn
	}
bo:
	pS = m.G1
	if pS == 0 {
		goto bp
	}
	T = d
	U = r
bq:
	pV = m.G1
	if T != 0 {
		goto br
	}
	eC = 1
bs:
	if eC != 0 {
		goto bt
	}
	bf = T
bu:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(c == 31) != 0 {
		goto bv
	}
	cW = bf
bw:
	qt = m.G1
	if qt == 0 {
		goto bx
	}
by:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(c == 32) != 0 {
		goto bz
	}
bA:
	bh = k
b:
	qw = m.G1
	if qw == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 20
	eN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	eP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bi = eO
	bj = eS
	X = eP
	cX = eQ
	j = eR
	goto Q
a:
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = i
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 4
	qC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = h
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 20
	m.StepsLeft = b
	return 0
R:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	c = eZ
	goto S
T:
	e1 = m.G0
	t = e1 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bi
	*(*int32)(unsafe.Add(a, _consts[0])) = t + 4
	z = t + 12
	Y = t + 8
	u = t
	goto U
V:
	m.StepsLeft = b - 1
	Fn9133(m, z, Y)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		e = z
		f = Y
		g = X
		h = j
		i = 0
		goto a
	}
	goto W
X:
	Z = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	e6 = Fn5265(m)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	e7 = m.G1
	if e7 == cZ {
		e = z
		f = Z
		g = X
		h = j
		i = cZ
		goto a
	}
	bk = e6
	goto aa
ab:
	if bk != 0 {
		bh = Z
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aa = fa
	q = 0
	ab = e9
	goto ac
ad:
	m.StepsLeft = b - 1
	fc = Fn5268(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = aa
		f = q
		g = ab
		h = j
		i = 2
		goto a
	}
	v = fc
	goto ae
af:
	switch v {
	case 0:
		goto bC
	default:
	case 6:
		bl = 0
		goto n
	}
	c0 = 1
	if v&c0 == 0 {
		bm = c0
		goto bD
	}
	bl = v >> 1
n:
	if u != 0 {
		goto bE
	}
bF:
	bm = 0
bD:
	ff = base.B2i32(bm == 0)
	if bm == 0 {
		bh = q
		goto b
	}
	s = ff
	goto ag
bC:
	bl = 1
	goto n
bE:
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	goto bF
ah:
	bn = 0
	fh = m.G1
	if fh == 2 {
		goto bG
	}
	ac = v
	c1 = bn
	c2 = bn
bH:
	fp = m.G1
	if fp == 2 {
		goto bI
	}
	c3 = bn
bJ:
	fw = m.G1
	if fw == 0 {
		goto bK
	}
	bq = c1
	br = c2
bL:
	fy = m.G1
	c5 = 0
	if base.B2i32(fy == c5)|base.B2i32(c3 == c5) != 0 {
		goto bM
	}
	c6 = ac
bN:
	fB = m.G1
	if fB == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fL = m.G1
	if fL == 1 {
		e = v
		f = q
		g = s
		h = j
		i = 3
		goto a
	}
	w = c7
	goto ai
bG:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(bo)))
	fn = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ac = fm
	c1 = fo
	c2 = fn
	goto bH
bP:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ac
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	c7 = 0
	goto o
bI:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	c3 = fv
	goto bJ
bK:
	fx = m.G0
	bp = fx - 16
	m.G0 = bp
	m.StepsLeft = b - 1
	c4 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = c4
	bq = c4
	br = bp
	goto bL
bM:
	m.StepsLeft = b - 1
	fz = Fn5276(m, bq, ac)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bP
	}
	c6 = fz
	goto bN
bO:
	m.G0 = br + 16
	c7 = c6
	goto o
aj:
	c8 = fM
	goto ak
al:
	m.StepsLeft = b - 1
	Fn835(m)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = w
		f = q
		g = s
		h = j
		i = 4
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn1672(m)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		e = w
		f = q
		g = s
		h = j
		i = 5
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn81(m)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		e = w
		f = q
		g = s
		h = j
		i = 6
		goto a
	}
	goto aq
ar:
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	A = fU
	goto as
at:
	m.StepsLeft = b - 1
	fW = Fn10011(m, 25234144, 14)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = A
		f = q
		g = s
		h = j
		i = 7
		goto a
	}
	B = fW
	goto au
av:
	m.StepsLeft = b - 1
	fZ = Fn4443(m, A, B)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		e = A
		f = B
		g = s
		h = j
		i = 8
		goto a
	}
	d = fZ
	goto aw
ax:
	m.StepsLeft = b - 1
	f2 = Fn10011(m, 25281968, 6)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		e = d
		f = B
		g = s
		h = j
		i = 9
		goto a
	}
	C = f2
	goto ay
az:
	f5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = f5
	goto aA
aB:
	f7 = m.G1
	if f7 == 2 {
		goto bQ
	}
	bu = d
	bv = C
	ae = ad
bR:
	gf = m.G1
	if gf == 2 {
		goto bS
	}
	bw = 0
bT:
	gm = m.G1
	c9 = 0
	if base.B2i32(gm == c9)|base.B2i32(bw == c9) != 0 {
		goto bU
	}
	af = ae
bV:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bw == 1) != 0 {
		goto bW
	}
bX:
	gs = m.G1
	if gs == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gC = m.G1
	if gC == 1 {
		e = d
		f = C
		g = ad
		h = j
		i = 10
		goto a
	}
	l = dd
	goto aC
bQ:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bt)))
	gd = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = gc
	bv = gd
	ae = ge
	goto bR
q:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = dc
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = db
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	dd = 0
	goto p
bS:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bw = gl
	goto bT
bU:
	m.StepsLeft = b - 1
	gn = Fn4438(m, bu, bv, ae)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		db = ae
		dc = 0
		goto q
	}
	af = gn
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn11136(m, af)
	a = m.M
	b = m.StepsLeft
	da = 1
	gr = m.G1
	if gr == da {
		db = af
		dc = da
		goto q
	}
	goto bX
bY:
	dd = af
	goto p
aD:
	de = 2
	df = 0
	gE = m.G1
	if gE == de {
		goto bZ
	}
	o = l
	ag = de
b0:
	gL = m.G1
	if gL == 2 {
		goto b1
	}
	ah = df
b2:
	gS = m.G1
	if gS != 0 {
		goto b3
	}
	dh = base.B2i32(o == 0)
b4:
	gT = m.G1
	if gT == 0 {
		goto b5
	}
b6:
	gV = m.G1
	dm = 0
	if base.B2i32(gV == dm)|base.B2i32(ah == dm) != 0 {
		goto b7
	}
b8:
	gX = m.G1
	if gX == 0 {
		goto r
	}
c:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(ah == 1) != 0 {
		goto b9
	}
ca:
	g0 = m.G1
	if g0 == 0 {
		goto cb
	}
cc:
	g1 = m.G1
	if g1 == 0 {
		goto cd
	}
	by = o
ce:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ah == 2) != 0 {
		goto cf
	}
cg:
	g5 = m.G1
	if g5 == 0 {
		goto ch
	}
r:
	hf = m.G1
	if hf == 1 {
		e = d
		f = C
		g = l
		h = j
		i = 11
		goto a
	}
	goto aE
bZ:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 8
	gI = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(dg)))
	gK = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	o = gJ
	ag = gK
	goto b0
d:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bA
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bz
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = ag
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	goto r
b1:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	ah = gR
	goto b2
b3:
	dh = df
	goto b4
b5:
	if dh != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if di&31 != 2 {
		goto c
	}
	dj = 8194
	if di&dj == dj {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(o+68))) = ag
	gU = *(*int32)(unsafe.Add(a, uint32(o)))
	D = gU
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = D | 131072
	if D != dk {
		goto cj
	}
ck:
	goto b6
cj:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == ai {
		goto cl
	}
	dl = ai
cm:
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if ai != D {
		D = ai
		goto ci
	}
	goto ck
cl:
	dl = dk
	goto cm
b7:
	m.StepsLeft = b - 1
	Fn4407(m, o, 5045, ag)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bz = o
		bA = 0
		goto d
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5086(m, o, 2)
	a = m.M
	b = m.StepsLeft
	dn = 1
	gZ = m.G1
	if gZ == dn {
		bz = o
		bA = dn
		goto d
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	g2 = *(*int32)(unsafe.Add(a, _consts[2]))
	by = g2
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5083(m, by, 25193022, 0)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		bz = by
		bA = 2
		goto d
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	k = C
	goto aG
aH:
	hi = m.G1
	if hi == 2 {
		goto cn
	}
	bB = l
	ak = 25183207
	bC = 3
	bD = 1
co:
	hr = m.G1
	if hr == 2 {
		goto cp
	}
	bE = 0
cq:
	hy = m.G1
	dp = 0
	if base.B2i32(hy == dp)|base.B2i32(bE == dp) != 0 {
		goto cr
	}
	bF = ak
cs:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(bE == 1) != 0 {
		goto ct
	}
s:
	hM = m.G1
	if hM == 1 {
		e = d
		f = k
		g = l
		h = j
		i = 12
		goto a
	}
	goto aI
cn:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(aj)))
	ho = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bB = hn
	ak = ho
	bC = hp
	bD = hq
	goto co
t:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = ds
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bB
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bD
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 16
	goto s
cp:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bE = hx
	goto cq
cr:
	m.StepsLeft = b - 1
	hz = Fn10012(m, ak)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		dr = ak
		ds = 0
		goto t
	}
	bF = hz
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn10979(m, bB, bF, bC, bD, 2)
	a = m.M
	b = m.StepsLeft
	dq = 1
	hC = m.G1
	if hC == dq {
		dr = bF
		ds = dq
		goto t
	}
	goto s
aJ:
	hO = m.G1
	if hO == 2 {
		goto cu
	}
	bG = l
	an = 25284276
	bH = 4
	bI = 1
cv:
	hX = m.G1
	if hX == 2 {
		goto cw
	}
	bJ = 0
cx:
	h4 = m.G1
	dt = 0
	if base.B2i32(h4 == dt)|base.B2i32(bJ == dt) != 0 {
		goto cy
	}
	bK = an
cz:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(bJ == 1) != 0 {
		goto cA
	}
u:
	ij = m.G1
	if ij == 1 {
		e = d
		f = k
		g = l
		h = j
		i = 13
		goto a
	}
	goto aK
cu:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 16
	hS = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(am)))
	hU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bG = hT
	an = hU
	bH = hV
	bI = hW
	goto cv
v:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = dw
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bI
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 16
	goto u
cw:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bJ = h3
	goto cx
cy:
	m.StepsLeft = b - 1
	h5 = Fn10012(m, an)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		dv = an
		dw = 0
		goto v
	}
	bK = h5
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn10979(m, bG, bK, bH, bI, 2)
	a = m.M
	b = m.StepsLeft
	du = 1
	h8 = m.G1
	if h8 == du {
		dv = bK
		dw = du
		goto v
	}
	goto u
aL:
	dx = 0
	il = m.G1
	if il == 2 {
		goto cB
	}
	bL = l
	aq = 25200151
	bM = 5
	bN = dx
cC:
	iu = m.G1
	if iu == 2 {
		goto cD
	}
	bO = dx
cE:
	iB = m.G1
	dy = 0
	if base.B2i32(iB == dy)|base.B2i32(bO == dy) != 0 {
		goto cF
	}
	bP = aq
cG:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(bO == 1) != 0 {
		goto cH
	}
w:
	iP = m.G1
	if iP == 1 {
		e = d
		f = k
		g = l
		h = j
		i = 14
		goto a
	}
	goto aM
cB:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	is = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	it = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bL = iq
	aq = ir
	bM = is
	bN = it
	goto cC
x:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dB
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bL
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bN
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 16
	goto w
cD:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	bO = iA
	goto cE
cF:
	m.StepsLeft = b - 1
	iC = Fn10012(m, aq)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		dA = aq
		dB = 0
		goto x
	}
	bP = iC
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn10979(m, bL, bP, bM, bN, 2)
	a = m.M
	b = m.StepsLeft
	dz = 1
	iF = m.G1
	if iF == dz {
		dA = bP
		dB = dz
		goto x
	}
	goto w
aN:
	iR = m.G1
	if iR == 2 {
		goto cI
	}
	bQ = l
	at = 25168277
	bR = 6
	bS = 1
cJ:
	i0 = m.G1
	if i0 == 2 {
		goto cK
	}
	bT = 0
cL:
	i7 = m.G1
	dC = 0
	if base.B2i32(i7 == dC)|base.B2i32(bT == dC) != 0 {
		goto cM
	}
	bU = at
cN:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(bT == 1) != 0 {
		goto cO
	}
y:
	jl = m.G1
	if jl == 1 {
		e = d
		f = k
		g = l
		h = j
		i = 15
		goto a
	}
	goto aO
cI:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 16
	iV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(as)))
	iX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(as)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bQ = iW
	at = iX
	bR = iY
	bS = iZ
	goto cJ
z:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = dF
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bQ
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bS
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 16
	goto y
cK:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	bT = i6
	goto cL
cM:
	m.StepsLeft = b - 1
	i8 = Fn10012(m, at)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		dE = at
		dF = 0
		goto z
	}
	bU = i8
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn10979(m, bQ, bU, bR, bS, 2)
	a = m.M
	b = m.StepsLeft
	dD = 1
	jb = m.G1
	if jb == dD {
		dE = bU
		dF = dD
		goto z
	}
	goto y
aP:
	dG = 2
	jn = m.G1
	if jn == dG {
		goto cP
	}
	aw = d
	E = 25189056
	bV = 7
	bW = dG
cQ:
	jw = m.G1
	if jw == 2 {
		goto cR
	}
	ax = 0
cS:
	jD = m.G1
	dH = 0
	if base.B2i32(jD == dH)|base.B2i32(ax == dH) != 0 {
		goto cT
	}
	ay = aw
cU:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(ax == 1) != 0 {
		goto cV
	}
	bX = E
cW:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(ax == 2) != 0 {
		goto cX
	}
A:
	jU = m.G1
	if jU == 1 {
		e = d
		f = k
		g = l
		h = j
		i = 16
		goto a
	}
	goto aQ
cP:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 16
	jr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(av)))
	jt = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(av)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = js
	E = jt
	bV = ju
	bW = jv
	goto cQ
e:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = b0
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bW
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 16
	goto A
cR:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	ax = jC
	goto cS
cT:
	dI = 0
	m.StepsLeft = b - 1
	jE = Fn4449(m, aw, dI, 10)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		bY = aw
		bZ = E
		b0 = dI
		goto e
	}
	ay = jE
	goto cU
cV:
	m.StepsLeft = b - 1
	jH = Fn10012(m, E)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	jI = m.G1
	if jI == dJ {
		bY = ay
		bZ = E
		b0 = dJ
		goto e
	}
	bX = jH
	goto cW
cX:
	dK = 1
	m.StepsLeft = b - 1
	Fn10979(m, ay, bX, bV, bW, dK)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == dK {
		bY = ay
		bZ = bX
		b0 = 2
		goto e
	}
	goto A
aR:
	F = 0
	jW = m.G1
	if jW == 2 {
		goto cY
	}
	b1 = 1
	b2 = F
	b3 = F
	b4 = F
	dL = F
cZ:
	j6 = m.G1
	if j6 == 2 {
		goto c0
	}
	b5 = F
c1:
	kd = m.G1
	if kd == 0 {
		goto c2
	}
	aA = dL
c3:
	kf = m.G1
	dM = 0
	if base.B2i32(kf == dM)|base.B2i32(b5 == dM) != 0 {
		goto c4
	}
	x = b4
c5:
	ki = m.G1
	if ki == 0 {
		goto c6
	}
	dO = aA
c7:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(b5 == 1) != 0 {
		goto c8
	}
c9:
	ko = m.G1
	if ko == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ky = m.G1
	if ky == 1 {
		e = d
		f = k
		g = l
		h = j
		i = 17
		goto a
	}
	b6 = dT
	goto aS
cY:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 20
	j0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(G)))
	j2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	b1 = j1
	b2 = j2
	b3 = j3
	b4 = j5
	dL = j4
	goto cZ
C:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = dS
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = dQ
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 20
	dT = 0
	goto B
c0:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	b5 = kc
	goto c1
c2:
	ke = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = ke
	goto c3
c4:
	m.StepsLeft = b - 1
	kg = Fn5659(m, aA, 12, 27860332)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		dQ = b4
		dR = aA
		dS = 0
		goto C
	}
	x = kg
	goto c5
c6:
	dN = x + 20
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if kj&1 == 0 {
		goto db
	}
	H = dN
dc:
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(H+4))) = b2
	dO = H
	goto c7
db:
	kk = *(*int32)(unsafe.Add(a, uint32(dN)))
	H = kk
	goto dc
c8:
	m.StepsLeft = b - 1
	km = Fn7663(m, x)
	a = m.M
	b = m.StepsLeft
	dP = 1
	kn = m.G1
	if kn == dP {
		dQ = x
		dR = dO
		dS = dP
		goto C
	}
	goto c9
da:
	dT = x
	goto B
aT:
	kA = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	dU = kA & -2
	*(*int32)(unsafe.Add(a, _consts[4])) = dU
	J = dU
	goto aU
aV:
	dV = 2
	kC = m.G1
	if kC == dV {
		goto dd
	}
	aC = d
	K = 25188992
	b7 = 8
	b8 = dV
de:
	kL = m.G1
	if kL == 2 {
		goto df
	}
	aD = 0
dg:
	kS = m.G1
	dW = 0
	if base.B2i32(kS == dW)|base.B2i32(aD == dW) != 0 {
		goto dh
	}
	aE = aC
di:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(aD == 1) != 0 {
		goto dj
	}
	b9 = K
dk:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(aD == 2) != 0 {
		goto dl
	}
D:
	k9 = m.G1
	if k9 == 1 {
		e = d
		f = k
		g = J
		h = j
		i = 18
		goto a
	}
	goto aW
dd:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(aB)))
	kI = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = kH
	K = kI
	b7 = kJ
	b8 = kK
	goto de
f:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = cc
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ca
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = b8
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 16
	goto D
df:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	aD = kR
	goto dg
dh:
	dX = 0
	m.StepsLeft = b - 1
	kT = Fn4449(m, aC, dX, 10)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		ca = aC
		cb = K
		cc = dX
		goto f
	}
	aE = kT
	goto di
dj:
	m.StepsLeft = b - 1
	kW = Fn10012(m, K)
	a = m.M
	b = m.StepsLeft
	dY = 1
	kX = m.G1
	if kX == dY {
		ca = aE
		cb = K
		cc = dY
		goto f
	}
	b9 = kW
	goto dk
dl:
	dZ = 1
	m.StepsLeft = b - 1
	Fn10979(m, aE, b9, b7, b8, dZ)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == dZ {
		ca = aE
		cb = b9
		cc = 2
		goto f
	}
	goto D
aX:
	lb = m.G1
	if lb == 2 {
		goto dm
	}
	aH = d
	L = 25189038
	cd = 9
	ce = 1
dn:
	lk = m.G1
	if lk == 2 {
		goto do
	}
	aI = 0
dp:
	lr = m.G1
	d0 = 0
	if base.B2i32(lr == d0)|base.B2i32(aI == d0) != 0 {
		goto dq
	}
	aJ = aH
dr:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(aI == 1) != 0 {
		goto ds
	}
	cf = L
dt:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(aI == 2) != 0 {
		goto du
	}
E:
	lI = m.G1
	if lI == 1 {
		e = d
		f = k
		g = J
		h = j
		i = 19
		goto a
	}
	goto aY
dm:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 16
	lf = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(aG)))
	lh = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	li = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = lg
	L = lh
	cd = li
	ce = lj
	goto dn
g:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = ci
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ce
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 16
	goto E
do:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	aI = lq
	goto dp
dq:
	d1 = 0
	m.StepsLeft = b - 1
	ls = Fn4449(m, aH, d1, 10)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		cg = aH
		ch = L
		ci = d1
		goto g
	}
	aJ = ls
	goto dr
ds:
	m.StepsLeft = b - 1
	lv = Fn10012(m, L)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	lw = m.G1
	if lw == d2 {
		cg = aJ
		ch = L
		ci = d2
		goto g
	}
	cf = lv
	goto dt
du:
	d3 = 1
	m.StepsLeft = b - 1
	Fn10979(m, aJ, cf, cd, ce, d3)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == d3 {
		cg = aJ
		ch = cf
		ci = 2
		goto g
	}
	goto E
aZ:
	m.StepsLeft = b - 1
	lK = Fn10011(m, 25300769, 4)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		e = d
		f = k
		g = J
		h = j
		i = 20
		goto a
	}
	aL = lK
	goto a0
a1:
	lN = *(*int32)(unsafe.Add(a, _consts[1]))
	n = lN
	goto a2
a3:
	lP = m.G1
	if lP == 2 {
		goto dv
	}
	ck = d
	cl = aL
	aM = n
dw:
	lX = m.G1
	if lX == 2 {
		goto dx
	}
	cm = 0
dy:
	l6 = m.G1
	d4 = 0
	if base.B2i32(l6 == d4)|base.B2i32(cm == d4) != 0 {
		goto dz
	}
	aN = aM
dA:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(cm == 1) != 0 {
		goto dB
	}
dC:
	mb = m.G1
	if mb == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ml = m.G1
	if ml == 1 {
		e = d
		f = k
		g = aL
		h = n
		i = 21
		goto a
	}
	aO = d8
	goto a4
dv:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 12
	lT = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(cj)))
	lV = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ck = lU
	cl = lV
	aM = lW
	goto dw
G:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = d7
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ck
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = d6
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 12
	d8 = 0
	goto F
dx:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cm = l5
	goto dy
dz:
	m.StepsLeft = b - 1
	l7 = Fn4438(m, ck, cl, aM)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		d6 = aM
		d7 = 0
		goto G
	}
	aN = l7
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn11136(m, aN)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	ma = m.G1
	if ma == d5 {
		d6 = aN
		d7 = d5
		goto G
	}
	goto dC
dD:
	d8 = aN
	goto F
a5:
	*(*int32)(unsafe.Add(a, _consts[5])) = aO
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5771(m, 28480036)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		e = d
		f = k
		g = aO
		h = n
		i = 22
		goto a
	}
	goto a8
a9:
	mq = *(*int32)(unsafe.Add(a, _consts[5]))
	r = mq
	goto ba
bb:
	d9 = 0
	ms = m.G1
	if ms == 2 {
		goto dE
	}
	p = r
dF:
	mz = m.G1
	if mz == 2 {
		goto dG
	}
	co = d9
dH:
	mG = m.G1
	if mG != 0 {
		goto dI
	}
	ea = base.B2i32(p == 0)
dJ:
	mH = m.G1
	if mH == 0 {
		goto dK
	}
dL:
	mK = m.G1
	ed = 0
	if base.B2i32(mK == ed)|base.B2i32(co == ed) != 0 {
		goto dM
	}
dN:
	mM = m.G1
	if mM == 0 {
		goto H
	}
h:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(co == 1) != 0 {
		goto dO
	}
dP:
	mP = m.G1
	if mP == 0 {
		goto dQ
	}
H:
	m0 = m.G1
	if m0 == 1 {
		e = d
		f = k
		g = r
		h = n
		i = 23
		goto a
	}
	goto bc
dE:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	p = my
	goto dF
I:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = ef
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	eg = 4
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + eg
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = p
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + eg
	goto H
dG:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	co = mF
	goto dH
dI:
	ea = d9
	goto dJ
dK:
	if ea != 0 {
		goto h
	}
	if p&3 != 0 {
		goto h
	}
	mI = *(*int32)(unsafe.Add(a, uint32(p)))
	if mI&31 != 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p+68))) = -1
	mJ = *(*int32)(unsafe.Add(a, uint32(p)))
	N = mJ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = N | 131072
	if N != eb {
		goto dS
	}
dT:
	goto dL
dS:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if N == aP {
		goto dU
	}
	ec = aP
dV:
	*(*int32)(unsafe.Add(a, uint32(p))) = ec
	if N != aP {
		N = aP
		goto dR
	}
	goto dT
dU:
	ec = eb
	goto dV
dM:
	m.StepsLeft = b - 1
	Fn4407(m, p, 5045, -1)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		ef = 0
		goto I
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5086(m, p, 2)
	a = m.M
	b = m.StepsLeft
	ee = 1
	mO = m.G1
	if mO == ee {
		ef = ee
		goto I
	}
	goto dP
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	Fn5771(m, 28469496)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		e = d
		f = k
		g = r
		h = n
		i = 24
		goto a
	}
	goto be
bf:
	m4 = m.G1
	if m4 == 2 {
		goto dW
	}
	aR = d
	O = 25221082
	cp = 10
	cq = -1
dX:
	nd = m.G1
	if nd == 2 {
		goto dY
	}
	aS = 0
dZ:
	nk = m.G1
	eh = 0
	if base.B2i32(nk == eh)|base.B2i32(aS == eh) != 0 {
		goto d0
	}
	aT = aR
d1:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(aS == 1) != 0 {
		goto d2
	}
	cr = O
d3:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(aS == 2) != 0 {
		goto d4
	}
J:
	nB = m.G1
	if nB == 1 {
		e = d
		f = k
		g = r
		h = n
		i = 25
		goto a
	}
	goto bg
dW:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 16
	m8 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	na = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = m9
	O = na
	cp = nb
	cq = nc
	goto dX
i:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = cu
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cq
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 16
	goto J
dY:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	aS = nj
	goto dZ
d0:
	ei = 0
	m.StepsLeft = b - 1
	nl = Fn4449(m, aR, ei, 10)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		cs = aR
		ct = O
		cu = ei
		goto i
	}
	aT = nl
	goto d1
d2:
	m.StepsLeft = b - 1
	no = Fn10012(m, O)
	a = m.M
	b = m.StepsLeft
	ej = 1
	np = m.G1
	if np == ej {
		cs = aT
		ct = O
		cu = ej
		goto i
	}
	cr = no
	goto d3
d4:
	ek = 1
	m.StepsLeft = b - 1
	Fn10979(m, aT, cr, cp, cq, ek)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == ek {
		cs = aT
		ct = cr
		cu = 2
		goto i
	}
	goto J
bh:
	nD = m.G1
	if nD == 2 {
		goto d5
	}
	aW = d
	P = 25239744
	cv = 11
	cw = 4
d6:
	nM = m.G1
	if nM == 2 {
		goto d7
	}
	aX = 0
d8:
	nT = m.G1
	el = 0
	if base.B2i32(nT == el)|base.B2i32(aX == el) != 0 {
		goto d9
	}
	aY = aW
ea:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(aX == 1) != 0 {
		goto eb
	}
	cx = P
ec:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(aX == 2) != 0 {
		goto ed
	}
K:
	oa = m.G1
	if oa == 1 {
		e = d
		f = k
		g = r
		h = n
		i = 26
		goto a
	}
	goto bi
d5:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 16
	nH = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(aV)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = nI
	P = nJ
	cv = nK
	cw = nL
	goto d6
j:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = cA
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cy
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = cw
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 16
	goto K
d7:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	aX = nS
	goto d8
d9:
	em = 0
	m.StepsLeft = b - 1
	nU = Fn4449(m, aW, em, 10)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		cy = aW
		cz = P
		cA = em
		goto j
	}
	aY = nU
	goto ea
eb:
	m.StepsLeft = b - 1
	nX = Fn10012(m, P)
	a = m.M
	b = m.StepsLeft
	en = 1
	nY = m.G1
	if nY == en {
		cy = aY
		cz = P
		cA = en
		goto j
	}
	cx = nX
	goto ec
ed:
	eo = 1
	m.StepsLeft = b - 1
	Fn10979(m, aY, cx, cv, cw, eo)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == eo {
		cy = aY
		cz = cx
		cA = 2
		goto j
	}
	goto K
bj:
	oc = m.G1
	if oc == 2 {
		goto ee
	}
	a1 = d
	Q = 25223643
	cB = 12
	cC = 3
ef:
	ol = m.G1
	if ol == 2 {
		goto eg
	}
	a2 = 0
eh:
	os = m.G1
	ep = 0
	if base.B2i32(os == ep)|base.B2i32(a2 == ep) != 0 {
		goto ei
	}
	a3 = a1
ej:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(a2 == 1) != 0 {
		goto ek
	}
	cD = Q
el:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(a2 == 2) != 0 {
		goto em
	}
L:
	oJ = m.G1
	if oJ == 1 {
		e = d
		f = k
		g = r
		h = n
		i = 27
		goto a
	}
	goto bk
ee:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 16
	og = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(og)))
	oh = *(*int32)(unsafe.Add(a, uint32(a0)))
	oi = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = oh
	Q = oi
	cB = oj
	cC = ok
	goto ef
k:
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = cG
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 4
	oF = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cE
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cC
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 16
	goto L
eg:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	a2 = or
	goto eh
ei:
	eq = 0
	m.StepsLeft = b - 1
	ot = Fn4449(m, a1, eq, 10)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		cE = a1
		cF = Q
		cG = eq
		goto k
	}
	a3 = ot
	goto ej
ek:
	m.StepsLeft = b - 1
	ow = Fn10012(m, Q)
	a = m.M
	b = m.StepsLeft
	er = 1
	ox = m.G1
	if ox == er {
		cE = a3
		cF = Q
		cG = er
		goto k
	}
	cD = ow
	goto el
em:
	es = 1
	m.StepsLeft = b - 1
	Fn10979(m, a3, cD, cB, cC, es)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == es {
		cE = a3
		cF = cD
		cG = 2
		goto k
	}
	goto L
bl:
	oL = m.G1
	if oL == 2 {
		goto en
	}
	a6 = d
	R = 25253293
	cH = 13
	cI = 1
eo:
	oU = m.G1
	if oU == 2 {
		goto ep
	}
	a7 = 0
eq:
	o1 = m.G1
	et = 0
	if base.B2i32(o1 == et)|base.B2i32(a7 == et) != 0 {
		goto er
	}
	a8 = a6
es:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(a7 == 1) != 0 {
		goto et
	}
	cJ = R
eu:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(a7 == 2) != 0 {
		goto ev
	}
M:
	pi = m.G1
	if pi == 1 {
		e = d
		f = k
		g = r
		h = n
		i = 28
		goto a
	}
	goto bm
en:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 16
	oP = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	oR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = oQ
	R = oR
	cH = oS
	cI = oT
	goto eo
l:
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = cM
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 4
	pe = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cK
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cI
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 16
	goto M
ep:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	a7 = o0
	goto eq
er:
	eu = 0
	m.StepsLeft = b - 1
	o2 = Fn4449(m, a6, eu, 10)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == 1 {
		cK = a6
		cL = R
		cM = eu
		goto l
	}
	a8 = o2
	goto es
et:
	m.StepsLeft = b - 1
	o5 = Fn10012(m, R)
	a = m.M
	b = m.StepsLeft
	ev = 1
	o6 = m.G1
	if o6 == ev {
		cK = a8
		cL = R
		cM = ev
		goto l
	}
	cJ = o5
	goto eu
ev:
	ew = 1
	m.StepsLeft = b - 1
	Fn10979(m, a8, cJ, cH, cI, ew)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == ew {
		cK = a8
		cL = cJ
		cM = 2
		goto l
	}
	goto M
bn:
	ex = 2
	pk = m.G1
	if pk == ex {
		goto ew
	}
	bb = d
	S = 25281444
	cN = 14
	cO = ex
ex:
	pt = m.G1
	if pt == 2 {
		goto ey
	}
	bc = 0
ez:
	pA = m.G1
	ey = 0
	if base.B2i32(pA == ey)|base.B2i32(bc == ey) != 0 {
		goto eA
	}
	bd = bb
eB:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(bc == 1) != 0 {
		goto eC
	}
	cP = S
eD:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(bc == 2) != 0 {
		goto eE
	}
N:
	pR = m.G1
	if pR == 1 {
		e = d
		f = k
		g = r
		h = n
		i = 29
		goto a
	}
	goto bo
ew:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 16
	po = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(ba)))
	pq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = pp
	S = pq
	cN = pr
	cO = ps
	goto ex
m:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = cS
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 4
	pN = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cQ
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cO
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 16
	goto N
ey:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	bc = pz
	goto ez
eA:
	ez = 0
	m.StepsLeft = b - 1
	pB = Fn4449(m, bb, ez, 10)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		cQ = bb
		cR = S
		cS = ez
		goto m
	}
	bd = pB
	goto eB
eC:
	m.StepsLeft = b - 1
	pE = Fn10012(m, S)
	a = m.M
	b = m.StepsLeft
	eA = 1
	pF = m.G1
	if pF == eA {
		cQ = bd
		cR = S
		cS = eA
		goto m
	}
	cP = pE
	goto eD
eE:
	eB = 1
	m.StepsLeft = b - 1
	Fn10979(m, bd, cP, cN, cO, eB)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == eB {
		cQ = bd
		cR = cP
		cS = 2
		goto m
	}
	goto N
bp:
	pT = *(*int32)(unsafe.Add(a, _consts[1]))
	pU = *(*int32)(unsafe.Add(a, _consts[6]))
	T = pU
	U = pT
	goto bq
br:
	eC = pV
	goto bs
bt:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(c == 30) != 0 {
		goto eF
	}
	cT = T
eG:
	pZ = m.G1
	if pZ == 0 {
		goto eH
	}
eI:
	bf = cT
	goto bu
eF:
	m.StepsLeft = b - 1
	pX = Fn10011(m, 25318801, 16)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		e = T
		f = k
		g = U
		h = n
		i = 30
		goto a
	}
	cT = pX
	goto eG
eH:
	*(*int32)(unsafe.Add(a, _consts[6])) = cT
	goto eI
bv:
	p1 = m.G1
	if p1 == 2 {
		goto eJ
	}
	bg = U
	cU = bf
eK:
	p8 = m.G1
	p9 = m.G1
	if p9 == 2 {
		goto eL
	}
	eE = 0
eM:
	if base.B2i32(p8 == 0)|base.B2i32(eE == 0) != 0 {
		goto eN
	}
	eG = bg
eO:
	qi = m.G1
	if qi == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	qs = m.G1
	if qs == 1 {
		e = bf
		f = k
		g = U
		h = n
		i = 31
		goto a
	}
	cW = eI
	goto bw
eJ:
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 - 8
	p5 = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(p5)))
	p6 = *(*int32)(unsafe.Add(a, uint32(eD)))
	p7 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	bg = p6
	cU = p7
	goto eK
eQ:
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = cV
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 4
	qo = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bg
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = cU
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 8
	eI = 0
	goto O
eL:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 4
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	eE = qf
	goto eM
eN:
	cV = 0
	eF = 1
	m.StepsLeft = b - 1
	qg = Fn10776(m, bg, cU, cV, eF, cV)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == eF {
		goto eQ
	}
	eG = qg
	goto eO
eP:
	eI = eG
	goto O
bx:
	*(*int32)(unsafe.Add(a, _consts[7])) = cW
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5771(m, 28480044)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		e = cW
		f = k
		g = U
		h = n
		i = 32
		goto a
	}
	goto bA
bB:
	m.G0 = u + 16
	m.StepsLeft = b
	return bh
}
func Fn1471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ci = Fn1148(m, b, aY)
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
	cs = Fn1148(m, b, ap)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25221128
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25288492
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
	cL = Fn1148(m, b, bo)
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
	cT = Fn12755(m, aw)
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
	cS = Fn12761(m, av, aw)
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
func Fn1797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, K, bH, C, bI, aa, bJ, bK, bL, bM, bN, bO, ab, ac, D, bP int32
	var ad, L, bQ, ae, N, bR, af, ag, ah, E, ai, aj, l, ak, bS, bT int32
	var bU, bV, F, n, al, s, t, G, am, bW, bX, bY, bZ, b0, b1, y int32
	var o, an, ao, b2, p, b3, ap, aq, b4, b5, ar, as, b6, b7, at, au int32
	var b8, b9, av, aw, ca, cb, ax, ay, cc, cd, az, aA, ce, cf, aB, aC int32
	var cg, ch, q, aD, z, ci, cj, r, u, v, aE, aF, H, O, ck, P int32
	var aG, A, cl, cm, cn, Q, aH, co, cp, aI, cq, aJ, cr, aK, cs, ct int32
	var R, aL, cu, aM, cv, cw, cx, B, aN, aO, aP, cy, aQ, cz, cA, cB int32
	var cC, cD, cE, cF, cG, w, S, aR, I, cH, T, aS, cI, U, aT, cJ int32
	var cK, aU, aV, x, cL, aW, aX, cM, aY, cN, aZ, cO, cP, cQ, cR, a0 int32
	var cS, cT, cU, V, cV, a1, a2, cW, cX, cY, W, a3, X, cZ, a4, c0 int32
	var i, c, a5, a6, a7, c1, c2, a8, c3, c4, a9, ba, c5, c6, c7, c8 int32
	var bb, bc, bd, f, c9, da, db, dc, dd, de, be, df, dg, dh, bf, J int32
	var bg, bh, Y, di, bi, dj, j, d, bj, bk, bl, dk, dl, bm, dm, dn int32
	var bn, bo, do, dp, dq, dr, bp, bq, br, g, ds, dt, du, dv, dw, dx int32
	var bs, dy, dz, dA, bt, dB, bu, Z, dC, bv, dD, k, e, bw, bx, by int32
	var dE, dF, bz, dG, dH, bA, bB, dI, dJ, dK, dL, bC, bD, bE, h, dM int32
	var dN, dO, dP, dQ, dR, bF, dS, dT, dU int32
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bG) <= 261 {
		goto l
	}
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C+2))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = bK & int32(int64(bM)^int64(bN<<(uint(bO)%32)))
	ac = bJ + ab<<(uint(aa)%32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(bH+C&bI<<(uint(aa)%32)))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ab
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(C)
	if D == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bP-262) < uint32(C-D) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(L) < uint32(bQ) {
		goto n
	}
	ae = int32(uint32(ad) >> 2)
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = N - bR + 262
	if uint32(af) <= uint32(N) {
		goto p
	}
	ag = 0
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ah) < uint32(E) {
		goto r
	}
	ai = E
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = aj + N
	ak = L + l
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = D
	n = L
	al = ae
	s = bS
	t = bT
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + aj
	am = G + n
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bW != s {
		r = n
		u = s
		v = t
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(am-1))))
	if bX != t {
		r = n
		u = s
		v = t
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bY != bZ {
		r = n
		u = s
		v = t
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if b0 != b1 {
		r = n
		u = s
		v = t
		goto b
	}
	y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l + y
	an = 3
	ao = o + an
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	p = y + G
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+an))))
	if b2 != b3 {
		q = ao
		goto a
	}
	ap = 4
	aq = o + ap
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ap))))
	if b4 != b5 {
		q = aq
		goto a
	}
	ar = 5
	as = o + ar
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ar))))
	if b6 != b7 {
		q = as
		goto a
	}
	at = 6
	au = o + at
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+at))))
	if b8 != b9 {
		q = au
		goto a
	}
	av = 7
	aw = o + av
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+av))))
	if ca != cb {
		q = aw
		goto a
	}
	ax = 8
	ay = o + ax
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p+ax))))
	if cc != cd {
		q = ay
		goto a
	}
	az = 9
	aA = o + az
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+az))))
	if ce != cf {
		q = aA
		goto a
	}
	aB = y + 8
	aC = 10
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o+aC))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p+aC))))
	if cg == ch {
		goto v
	}
w:
	q = aB + l + 2
a:
	aD = q - (l + 258)
	z = aD + 258
	if z <= n {
		r = n
		u = s
		v = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	if ai <= z {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aD+l+257))))
	r = z
	u = ci
	v = cj
b:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bV+F&bU<<1))))
	if uint32(aE) <= uint32(ag) {
		H = r
		goto e
	}
	aF = al - 1
	if aF != 0 {
		F = aE
		n = r
		al = aF
		s = u
		t = v
		goto t
	}
	H = r
e:
	if uint32(H) < uint32(E) {
		goto y
	}
	O = E
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	P = O
A:
	if 3 <= uint32(P) {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cK))))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = aV + x
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+cL))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = aX + x
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(aX+cM))) = uint8(aW)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = aY + x
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(aY+cN))) = uint8(aU)
	aZ = l0 + 148 + aU<<2
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cP = cO + x
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cQ - x
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a0 = cR + x
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a0
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if cS != cT {
		goto c
	}
	W = a0
f:
	a3 = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a3 <= X {
		goto C
	}
	a4 = a3
D:
	m.StepsLeft = b - 1
	Fn1817(m, l0, a4, W-X, 0)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if a5 == 16 {
		goto E
	}
	if a5 < 8 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(ba+c5))) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	bb = c8 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = bb
F:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bc) < uint32(bd) {
		goto H
	}
	f = bd
I:
	if f == 0 {
		goto g
	}
	if f != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = db + f
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dc + f
	dd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dd + f
	de = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = de - f
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be - f
	if be != f {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
g:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if dh != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
L:
	bf = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bf) <= uint32(J) {
		goto M
	}
	bg = J
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = bg
	if l1 == 4 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if dB == 0 {
		goto h
	}
	bu = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bu <= Z {
		goto P
	}
	bv = bu
Q:
	m.StepsLeft = b - 1
	Fn1817(m, l0, bv, J-Z, 0)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dD
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if bw == 16 {
		goto R
	}
	if bw < 8 {
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bB + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(bB+dI))) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	bC = dL - 8
T:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = bC
S:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bD) < uint32(bE) {
		goto U
	}
	h = bE
V:
	if h == 0 {
		goto i
	}
	if h != 0 {
		goto W
	}
X:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dO + h
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dP + h
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dQ + h
	dR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dR - h
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bF - h
	if bF != h {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dS
i:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if dU != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
d:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	P = ck
	goto A
l:
	m.StepsLeft = b - 1
	Fn1788(m, l0)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto Y
	}
	if !(262 <= uint32(K)) {
		m.StepsLeft = b
		return 0
	}
Y:
	if K == 0 {
		goto L
	}
	if uint32(K) < 3 {
		goto d
	}
	goto m
n:
	ae = ad
	goto o
p:
	ag = af
	goto q
r:
	ai = ah
	goto s
v:
	if uint32(y+2) < 250 {
		y = aB
		goto u
	}
	goto w
x:
	H = z
	goto e
y:
	O = H
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = cU + B
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = cV + V
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a2
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cW & int32(int64(cX)^int64(a2<<(uint(cY)%32)))
	if aO != aP {
		goto c
	}
	W = V
	goto f
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = aG + A
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = cm - cn
	*(*uint8)(unsafe.Add(a, uint32(aG+cl))) = uint8(Q)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = aH + A
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cp = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aH+co))) = uint8(cp)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = aI + A
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	aJ = P - 3
	*(*uint8)(unsafe.Add(a, uint32(aI+cq))) = uint8(aJ)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&255)+uint32(_consts[15]))))
	aK = l0 + 1176 + cr<<2
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	ct = cs + A
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(ct)
	R = (Q - A) & 65535
	if uint32(R) < 256 {
		goto Z
	}
	aL = int32(uint32(R)>>7) + 27707488
aa:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = l0 + 2440 + cu<<2
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	cw = cv + 1
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aN = cx - B
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(cy) < uint32(B) {
		goto j
	}
	if uint32(aN) < 3 {
		goto j
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B - aQ
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = cz + aQ
	S = B - 2
	aR = cA
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	I = 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w+cF+2))))
	T = int32(int64(cH)^int64(aR<<(uint(cG)%32))) & cE
	aS = cD + T<<(uint(I)%32)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(cC+w&cB<<(uint(I)%32)))) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(w)
	U = w + I
	aT = S - I
	if aT != -1 {
		w = U
		S = aT
		aR = T
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	if aO != aP {
		goto c
	}
	W = U
	goto f
Z:
	aL = R + 27707232
	goto aa
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = cZ + X
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6 + a7
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(a6+c1))) = uint8(c2)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 + a7
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+c3))) = uint8(c4)
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint16(a9)
	bb = a9
	goto G
H:
	f = bc
	goto I
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, c9, da, f)
	goto K
M:
	bg = bf
	goto N
O:
	bh = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bh <= Y {
		goto ac
	}
	bi = bh
ad:
	m.StepsLeft = b - 1
	Fn1817(m, l0, bi, J-Y, 1)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dj
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if bj == 16 {
		goto ae
	}
	if bj < 8 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bo + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(bo+do))) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	bp = dr - 8
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))) = bp
af:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bq) < uint32(br) {
		goto ah
	}
	g = br
ai:
	if g == 0 {
		goto k
	}
	if g != 0 {
		goto aj
	}
ak:
	du = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = du + g
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv + g
	dw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dw + g
	dx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dx - g
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs - g
	if bs != g {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
k:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	if dA != 0 {
		goto al
	}
	bt = 2
am:
	m.StepsLeft = b
	return bt
ac:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = di + Y
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bk + bl
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(bk+dk))) = uint8(dl)
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bm + bl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(bm+dm))) = uint8(dn)
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = uint16(bn)
	bp = bn
	goto ag
ah:
	g = bq
	goto ai
aj:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ds, dt, g)
	goto ak
al:
	bt = 3
	goto am
h:
	m.StepsLeft = b
	return 1
P:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = dC + Z
	goto Q
R:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx + by
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(bx+dE))) = uint8(dF)
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz + by
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+dG))) = uint8(dH)
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = uint16(bA)
	bC = bA
	goto T
U:
	h = bD
	goto V
W:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, dM, dN, h)
	goto X
}
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	eO = *(*int32)(unsafe.Add(a, _consts[16]))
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
	e5 = Fn10707(m, aV, bq, 2)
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
	ac = 27710292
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
	ac = 27710228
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
	Fn5123(m, f, ad)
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
	fJ = Fn7686(m, F, 5, 25251004, 3377)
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
	f1 = Fn2023(m, E, ag)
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
	gr = Fn5802(m, by)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, _consts[17]))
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
	db = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = db
	a1 = db
	goto bY
bZ:
	m.StepsLeft = b - 1
	gv = Fn5648(m, a1, a0, 5, aj)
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
	df = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = df
	a2 = df
	goto b4
b5:
	m.StepsLeft = b - 1
	gA = Fn5648(m, a2, a0, 8197, 24)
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
	gE = Fn5850(m, a3, R, a3, a3)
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
	gV = Fn9541(m, an, 0)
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
	g6 = Fn1996(m, v)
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
	Fn1983(m, a5)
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
	h4 = Fn5802(m, bP)
	a = m.M
	b = m.StepsLeft
	h5 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	dF = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = dF
	bd = dF
	goto cK
cL:
	m.StepsLeft = b - 1
	h8 = Fn5648(m, bd, bc, 5, as)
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
	dJ = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dJ
	be = dJ
	goto cQ
cR:
	m.StepsLeft = b - 1
	id = Fn5648(m, be, bc, 8197, 24)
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
	ii = Fn5850(m, bf, U, bf, bf)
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
	iz = Fn9541(m, bg, 0)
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
	iE = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bY = 1274
	bZ = bi
	b0 = 1275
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
	i1 = Fn5297(m, bY, bZ, b0, b1, ay)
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
	jk = Fn1989(m, G, 0, c)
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
	Fn1983(m, b6)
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
	jW = Fn1988(m, bm, y, c)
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
	j1 = *(*int32)(unsafe.Add(a, _consts[19]))
	bn = j1
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5083(m, bn, 25362799, u)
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
	Fn5124(m, aa, bo)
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
	kb = *(*int32)(unsafe.Add(a, _consts[19]))
	bp = kb
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5083(m, bp, 25186883, 0)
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
	kg = *(*int32)(unsafe.Add(a, _consts[2]))
	cs = kg
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5083(m, cs, 25293496, 0)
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
func Fn2033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fB, fC, fD, fE, fF, y, fG, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var c, e, cS, at, cT, cU, F, cV, G, fP, fQ, fR, fS, fT, fU, fV int32
	var f, fW, fX, bE, cW, T, d, au, u, fY, cX, U, fZ, q, f0, cY int32
	var bF, f1, f2, f3, f4, f5, av, f6, f7, f8, f9, bG, aw, cZ, c0, ga int32
	var gb, gc, gd, ge, gf, gg, c1, gh, gi, bH, bI, ax, gj, c2, gk, gl int32
	var c3, gm, gn, c4, gp, gq, gr, gs, gt, gu, ay, gv, gw, gx, c5, gy int32
	var az, gz, aA, gA, aB, c6, aC, bJ, gB, bK, gC, gD, gE, gF, gG, aD int32
	var gH, gI, gJ, gK, bL, aE, c7, c8, gL, gM, gN, gO, gP, gQ, gR, c9 int32
	var gS, gT, bM, bN, aF, gU, da, gV, gW, db, gX, gY, dc, gZ, g0, g1 int32
	var g2, g3, g4, aG, g5, g6, g7, dd, de, g8, V, g9, df, dg, W, dh int32
	var ha, di, bO, dj, aH, dk, dl, dm, dn, do, bP, bQ, X, D, hb, dp int32
	var Y, aI, hc, dq, bR, hd, dr, bS, z, aJ, he, hf, aK, hg, bT, hh int32
	var hi, hj, hk, hl, aL, hm, hn, ho, hp, bU, aM, ds, dt, hq, hr, hs int32
	var ht, hu, hv, hw, du, hx, hy, bV, bW, aN, hz, dv, hA, hB, dw, hC int32
	var hD, dx, hE, hF, hG, hH, hI, hJ, aO, hK, hL, hM, dy, hN, aP, hO int32
	var aQ, hP, aR, dz, Z, bX, hQ, bY, hR, hS, hT, hU, hV, aS, hW, hX int32
	var hY, hZ, bZ, aT, dA, dB, h0, h1, h2, h3, h4, h5, h6, dC, h7, h8 int32
	var b0, b1, aU, h9, dD, ia, ib, dE, ic, id, dF, ie, ig, ih, ii, ij int32
	var ik, aV, il, im, in, dG, io, aa, ip, dH, dI, dJ, dK, K, iq, dL int32
	var dM, dN, b2, dO, dP, dQ, aW, aX, A, E, ir, is, aY, ab, it, iu int32
	var iv, b3, iw, aZ, a0, ix, b4, iy, iz, iA, iB, iC, a1, iD, iE, iF int32
	var iG, b5, a2, dR, dS, iH, iI, iJ, iK, iL, iM, iN, dT, iO, iP, b6 int32
	var b7, a3, iQ, dU, iR, iS, dV, iT, iU, dW, iV, iW, iX, iY, iZ, i0 int32
	var a4, i1, i2, i3, dX, i4, H, i5, i6, a5, i7, i8, i9, dY, ja, b8 int32
	var dZ, b9, d0, a6, d1, d2, d3, d4, d5, d6, L, a7, ca, t, cb, r int32
	var jb, d7, ac, s, v, jc, d8, jd, a8, je, jf, jg, jh, ji, a9, jj int32
	var jk, jl, jm, N, d9, cc, ea, jn, jo, jp, jq, jr, js, jt, cd, ju int32
	var ce, ba, eb, cf, jv, ec, bb, jw, ed, ee, ef, jx, eg, eh, bc, cg int32
	var bd, jy, ei, jz, jA, O, jB, ch, be, ci, ej, cj, ck, bf, ek, cl int32
	var el, jC, bg, em, jD, jE, en, jF, eo, jG, ep, eq, er, es, jH, jI int32
	var jJ, jK, jL, jM, bh, jN, jO, jP, cm, jQ, w, jR, jS, bi, x, jT int32
	var jU, jV, et, jW, cn, co, jX, jY, jZ, cp, j0, bj, j1, cq, j2, j3 int32
	var j4, j5, j6, eu, j7, j8, bk, ev, j9, ka, kb, kc, kd, ke, kf, ew int32
	var kg, ex, I, ey, kh, ki, kj, ez, kk, kl, cr, km, eA, kn, ko, kp int32
	var kq, kr, ks, kt, eB, ku, kv, kw, eC, kx, cs, ky, bl, kz, kA, kB int32
	var kC, kD, bm, kE, kF, kG, kH, ad, eD, eE, eF, kI, kJ, kK, kL, kM int32
	var kN, kO, ct, kP, eG, eH, cu, bn, bo, kQ, eI, bp, eJ, kR, kS, P int32
	var ae, kT, eK, kU, kV, eL, eM, cv, eN, kW, eO, kX, kY, eP, cw, eQ int32
	var eR, eS, eT, kZ, k0, k1, k2, k3, k4, bq, k5, k6, k7, k8, k9, la int32
	var af, lb, lc, ld, eU, le, eV, Q, ag, lf, br, lg, eW, lh, li, lj int32
	var lk, ll, bs, lm, ln, lo, lp, bt, cx, cy, cz, lq, lr, ls, lt, lu int32
	var lv, lw, lx, eX, eY, ly, lz, eZ, lA, lB, lC, lD, lE, lF, lG, bu int32
	var lH, lI, lJ, e0, lK, cA, lL, bv, lM, cB, lN, lO, lP, lQ, lR, e1 int32
	var lS, lT, bw, e2, lU, lV, lW, lX, lY, lZ, l2, e3, l3, e4, J, e5 int32
	var l4, l5, l6, e6, l7, l8, cC, l9, e7, ma, mb, mc, md, me, mf, mg int32
	var e8, mh, mi, mj, e9, mk, fa, ml, mm, bx, mn, mo, ah, ai, aj, ak int32
	var al, am, R, an, mp, ao, cD, cE, cF, cG, cH, cI, cJ, mq, by, mr int32
	var ms, mt, mu, mv, bz, mw, mx, my, mz, ap, fb, fc, fd, mA, mB, mC int32
	var mD, mE, mF, mG, cK, mH, fe, ff, cL, bA, bB, mI, fg, bC, fh, mJ int32
	var mK, S, aq, mL, fi, mM, mN, fj, fk, cM, fl, mO, fm, mP, mQ, fn int32
	var cN, fo, fp, fq, fr, mR, mS, mT, mU, mV, mW, bD, mX, mY, mZ, m0 int32
	var m1, m2, cO, m3, cP, m4, m5, m6, m7, m8, fs, m9, na, ar, ft, nb int32
	var nc, nd, ne, nf, ng, nh, cQ, ni, nj, fu, as, fv, nk, nl, fw, nm int32
	var nn, no, np, cR, nq, fx, nr, ns, fy, fz, nt, nu, nv, nw, nx, ny int32
	var fA, nz, nA, nB, nC, nD, g, h, i, j, k, l, n, o, p, nE int32
	var nF, nG, nH, nI, nJ, B, nK, nL, nM int32
	C = 0
	fB = m.G1
	if fB == 2 {
		goto A
	}
	c = l0
	e = l1
	cS = C
	at = C
	cT = C
	cU = C
	F = C
	cV = C
	G = C
B:
	fP = m.G1
	if fP == 2 {
		goto C
	}
	f = C
D:
	fW = m.G1
	if fW == 0 {
		goto E
	}
	T = cS
	d = cT
	au = cU
	u = cV
F:
	fY = m.G1
	if fY == 0 {
		goto G
	}
	q = au
H:
	f0 = m.G1
	cY = 0
	if base.B2i32(f0 == cY)|base.B2i32(f == cY) != 0 {
		goto I
	}
	az = T
J:
	gz = m.G1
	if gz != 0 {
		goto K
	}
	aA = base.B2i32(az != 2)
L:
	gA = m.G1
	if gA == 0 {
		goto M
	}
	aC = az
	bJ = aA
N:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	V = aC
P:
	g9 = m.G1
	if g9 == 0 {
		goto Q
	}
	dg = bJ
R:
	W = V
	dh = dg
S:
	ha = m.G1
	if ha == 0 {
		goto T
	}
	dl = W
	dm = dh
	dn = F
	do = G
U:
	bP = dl
	bQ = dm
	X = dn
	D = do
g:
	hb = m.G1
	if hb == 0 {
		goto V
	}
	z = bP
	aJ = bQ
W:
	he = m.G1
	if he == 0 {
		goto X
	}
	aK = aJ
Y:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
	aP = X
aa:
	hO = m.G1
	if hO != 0 {
		goto ab
	}
	aQ = base.B2i32(aP != 2)
ac:
	hP = m.G1
	if hP == 0 {
		goto ad
	}
	Z = aQ
	bX = aP
ae:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
	aa = bX
ag:
	ip = m.G1
	if ip == 0 {
		goto ah
	}
	dI = z
ai:
	dJ = dI
	dK = Z
	K = aa
aj:
	iq = m.G1
	if iq == 0 {
		goto ak
	}
	dO = dJ
	dP = dK
	dQ = D
al:
	aW = dO
	aX = dP
	A = K
	E = dQ
e:
	ir = m.G1
	if ir == 0 {
		goto am
	}
	aY = aW
	ab = aX
an:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(f == 4) != 0 {
		goto ao
	}
ap:
	iv = m.G1
	if iv == 0 {
		goto aq
	}
	aZ = aY
	a0 = ab
ar:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(f == 5) != 0 {
		goto as
	}
	H = aZ
at:
	i5 = m.G1
	if i5 == 0 {
		goto au
	}
	a5 = a0
av:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 6) != 0 {
		goto aw
	}
	dY = q
ax:
	ja = m.G1
	if ja == 0 {
		goto ay
	}
	d2 = H
	d3 = a5
	d4 = dY
	d5 = u
	d6 = E
az:
	L = d2
	a7 = d3
	ca = d4
	t = A
	cb = d5
	r = d6
h:
	jb = m.G1
	if jb == 0 {
		goto aA
	}
	ac = a7
	s = ca
	v = cb
aB:
	jc = m.G1
	if ac != 0 {
		goto aC
	}
	d8 = 1
aD:
	if d8 != 0 {
		goto aE
	}
	eV = e
	Q = L
	ag = ac
aF:
	lf = m.G1
	if lf != 0 {
		goto aG
	}
	br = d + 108
aH:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(f == 13) != 0 {
		goto aI
	}
	cA = br
aJ:
	lL = m.G1
	if lL == 0 {
		goto aK
	}
	bv = cA
aL:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 14) != 0 {
		goto aM
	}
	fa = bv
aN:
	ml = m.G1
	if ml == 0 {
		goto aO
	}
	bx = fa
aP:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(f == 15) != 0 {
		goto aQ
	}
aR:
	ah = c
	ai = bx
	aj = Q
	ak = ag
	al = s
	am = t
	R = v
	an = r
b:
	mp = m.G1
	if mp == 0 {
		goto aS
	}
	ao = ah
	cD = ai
	cE = aj
	cF = ak
	cG = al
	cH = am
	cI = R
	cJ = an
aT:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
aV:
	m1 = m.G1
	if m1 == 0 {
		goto aW
	}
	cO = ao
aX:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(f == 17) != 0 {
		goto aY
	}
aZ:
	nD = m.G1
	if nD == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 36
	fF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fG
	e = fO
	cS = fH
	at = fI
	cT = fJ
	cU = fK
	F = fL
	cV = fM
	G = fN
	goto B
a:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = p
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 36
	m.StepsLeft = b
	return 0
C:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	f = fV
	goto D
E:
	fX = m.G0
	bE = fX - 112
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+108)) = e
	cW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	T = cW
	d = bE
	au = base.B2i32(cW == 2)
	u = 0
	goto F
G:
	if au != 0 {
		ah = c
		ai = e
		aj = T
		ak = at
		al = au
		am = F
		R = u
		an = G
		goto b
	}
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	U = e + 4
c:
	fZ = *(*int32)(unsafe.Add(a, uint32(U)))
	q = fZ
	goto H
i:
	switch e {
	case 0:
		U = 28510868
		goto c
	default:
	case 2:
		goto a1
	case 6:
		goto a2
	}
	if e&1 != 0 {
		goto a3
	}
	cX = 28512348
a4:
	U = cX
	goto c
a2:
	U = 28510864
	goto c
a1:
	U = 28510860
	goto c
a3:
	cX = 28510796
	goto a4
I:
	bF = 0
	f1 = m.G1
	if f1 == 2 {
		goto a5
	}
	bG = T
	aw = q
	cZ = bF
	c0 = bF
a6:
	ga = m.G1
	if ga == 2 {
		goto a7
	}
	c1 = bF
a8:
	gh = m.G1
	if gh == 0 {
		goto a9
	}
	bI = cZ
	ax = c0
ba:
	gj = m.G1
	c2 = 0
	if base.B2i32(gj == c2)|base.B2i32(c1 == c2) != 0 {
		goto bb
	}
	c3 = aw
bc:
	gm = m.G1
	if gm == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gy = m.G1
	if gy == 1 {
		g = c
		h = e
		i = T
		j = at
		k = q
		l = F
		n = u
		o = G
		p = 0
		goto a
	}
	az = c5
	goto J
a5:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 16
	f5 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(av)))
	f7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bG = f6
	aw = f7
	cZ = f9
	c0 = f8
	goto a6
be:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bI
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	c5 = 0
	goto j
a7:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	c1 = gg
	goto a8
a9:
	gi = m.G0
	bH = gi - 16
	m.G0 = bH
	bI = bH + 12
	ax = bH
	goto ba
bb:
	m.StepsLeft = b - 1
	gk = Fn6034(m, bG, aw, bI)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto be
	}
	c3 = gk
	goto bc
bd:
	gn = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.G0 = ax + 16
	if c3 != 0 {
		goto bf
	}
	c4 = 2
bg:
	c5 = c4
	goto j
bf:
	c4 = gn
	goto bg
K:
	aA = at
	goto L
M:
	if aA != 0 {
		W = az
		dh = aA
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c6 = base.B2i32(aB&-3 == 0)
	if aB&-3 == 0 {
		bP = aB
		bQ = c6
		X = F
		D = G
		goto g
	}
	aC = aB
	bJ = c6
	goto N
O:
	bK = 0
	gC = m.G1
	if gC == 2 {
		goto bh
	}
	bL = aC
	aE = q
	c7 = bK
	c8 = bK
bi:
	gL = m.G1
	if gL == 2 {
		goto bj
	}
	c9 = bK
bk:
	gS = m.G1
	if gS == 0 {
		goto bl
	}
	bN = c7
	aF = c8
bm:
	gU = m.G1
	da = 0
	if base.B2i32(gU == da)|base.B2i32(c9 == da) != 0 {
		goto bn
	}
	db = aE
bo:
	gX = m.G1
	if gX == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	de = 1
	g8 = m.G1
	if g8 == de {
		g = c
		h = e
		i = aC
		j = bJ
		k = q
		l = F
		n = u
		o = G
		p = de
		goto a
	}
	V = dd
	goto P
bh:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aD)))
	gI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bL = gH
	aE = gI
	c7 = gK
	c8 = gJ
	goto bi
bq:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bN
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	dd = 0
	goto k
bj:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	c9 = gR
	goto bk
bl:
	gT = m.G0
	bM = gT - 16
	m.G0 = bM
	bN = bM + 12
	aF = bM
	goto bm
bn:
	m.StepsLeft = b - 1
	gV = Fn6034(m, bL, aE, bN)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		goto bq
	}
	db = gV
	goto bo
bp:
	gY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.G0 = aF + 16
	if db != 0 {
		goto br
	}
	dc = 2
bs:
	dd = dc
	goto k
br:
	dc = gY
	goto bs
Q:
	df = base.B2i32(V == 2)
	if V == 2 {
		bP = V
		bQ = df
		X = F
		D = G
		goto g
	}
	dg = df
	goto R
T:
	m.StepsLeft = b - 1
	di = Fn4041(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bO = 2
	m.StepsLeft = b - 1
	dj = Fn4041(m, W, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn4041(m, W, 1)
	a = m.M
	b = m.StepsLeft
	dk = base.B2i32(aH != bO)
	if aH != bO {
		L = aH
		a7 = di
		ca = q
		t = dk
		cb = u
		r = dj
		goto h
	}
	dl = aH
	dm = di
	dn = dk
	do = dj
	goto U
V:
	if e == 0 {
		goto l
	}
	if e&3 != 0 {
		goto l
	}
	Y = e + 4
d:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aI == 0 {
		goto bt
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if hc&8220 != 0 {
		goto bu
	}
	dr = aI
bv:
	bS = dr
bw:
	z = bS
	aJ = base.B2i32(q == bS)
	goto W
l:
	switch e {
	case 0:
		Y = 28510868
		goto d
	default:
	case 2:
		goto bx
	case 6:
		goto by
	}
	if e&1 != 0 {
		goto bz
	}
	dp = 28512348
bA:
	Y = dp
	goto d
by:
	Y = 28510864
	goto d
bx:
	Y = 28510860
	goto d
bz:
	dp = 28510796
	goto bA
bt:
	bS = 0
	goto bw
bu:
	dq = aI
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dq+20)))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if hd&8220 != 0 {
		dq = bR
		goto bB
	}
	dr = bR
	goto bv
X:
	if aJ != 0 {
		aW = z
		aX = aJ
		A = X
		E = D
		goto e
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aK = hf
	goto Y
Z:
	bT = 0
	hh = m.G1
	if hh == 2 {
		goto bC
	}
	bU = aK
	aM = z
	ds = bT
	dt = bT
bD:
	hq = m.G1
	if hq == 2 {
		goto bE
	}
	du = bT
bF:
	hx = m.G1
	if hx == 0 {
		goto bG
	}
	bW = ds
	aN = dt
bH:
	hz = m.G1
	dv = 0
	if base.B2i32(hz == dv)|base.B2i32(du == dv) != 0 {
		goto bI
	}
	dw = aM
bJ:
	hC = m.G1
	if hC == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hN = m.G1
	if hN == 1 {
		g = c
		h = e
		i = z
		j = aK
		k = q
		l = X
		n = u
		o = D
		p = 2
		goto a
	}
	aP = dy
	goto aa
bC:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 16
	hl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aL)))
	hn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bU = hm
	aM = hn
	ds = hp
	dt = ho
	goto bD
bL:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bU
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bW
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 16
	dy = 0
	goto m
bE:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	du = hw
	goto bF
bG:
	hy = m.G0
	bV = hy - 16
	m.G0 = bV
	bW = bV + 12
	aN = bV
	goto bH
bI:
	m.StepsLeft = b - 1
	hA = Fn6034(m, bU, aM, bW)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		goto bL
	}
	dw = hA
	goto bJ
bK:
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.G0 = aN + 16
	if dw != 0 {
		goto bM
	}
	dx = 2
bN:
	dy = dx
	goto m
bM:
	dx = hD
	goto bN
ab:
	aQ = aK
	goto ac
ad:
	if aQ != 0 {
		dJ = z
		dK = aQ
		K = aP
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dz = base.B2i32(aR&-3 == 0)
	if aR&-3 == 0 {
		aW = z
		aX = aR
		A = dz
		E = D
		goto e
	}
	Z = aR
	bX = dz
	goto ae
af:
	bY = 0
	hR = m.G1
	if hR == 2 {
		goto bO
	}
	bZ = Z
	aT = z
	dA = bY
	dB = bY
bP:
	h0 = m.G1
	if h0 == 2 {
		goto bQ
	}
	dC = bY
bR:
	h7 = m.G1
	if h7 == 0 {
		goto bS
	}
	b1 = dA
	aU = dB
bT:
	h9 = m.G1
	dD = 0
	if base.B2i32(h9 == dD)|base.B2i32(dC == dD) != 0 {
		goto bU
	}
	dE = aT
bV:
	ic = m.G1
	if ic == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	io = m.G1
	if io == 1 {
		g = c
		h = e
		i = z
		j = Z
		k = q
		l = bX
		n = u
		o = D
		p = 3
		goto a
	}
	aa = dG
	goto ag
bO:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 16
	hV = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(aS)))
	hX = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	bZ = hW
	aT = hX
	dA = hZ
	dB = hY
	goto bP
bX:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = 0
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = b1
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 16
	dG = 0
	goto n
bQ:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	dC = h6
	goto bR
bS:
	h8 = m.G0
	b0 = h8 - 16
	m.G0 = b0
	b1 = b0 + 12
	aU = b0
	goto bT
bU:
	m.StepsLeft = b - 1
	ia = Fn6034(m, bZ, aT, b1)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto bX
	}
	dE = ia
	goto bV
bW:
	id = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.G0 = aU + 16
	if dE != 0 {
		goto bY
	}
	dF = 2
bZ:
	dG = dF
	goto n
bY:
	dF = id
	goto bZ
ah:
	dH = base.B2i32(aa == 2)
	if aa == 2 {
		aW = dH
		aX = Z
		A = aa
		E = D
		goto e
	}
	dI = dH
	goto ai
ak:
	m.StepsLeft = b - 1
	dL = Fn4041(m, K, 0)
	a = m.M
	b = m.StepsLeft
	dM = 2
	m.StepsLeft = b - 1
	dN = Fn4041(m, K, dM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b2 = Fn4041(m, K, 1)
	a = m.M
	b = m.StepsLeft
	if b2 != dM {
		L = b2
		a7 = dL
		ca = q
		t = K
		cb = u
		r = dN
		goto h
	}
	dO = b2
	dP = dL
	dQ = dN
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	is = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aY = is
	ab = d + 24
	goto an
ao:
	m.StepsLeft = b - 1
	Fn6005(m, aY, 1281, ab)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		g = c
		h = e
		i = aY
		j = ab
		k = q
		l = A
		n = u
		o = E
		p = 4
		goto a
	}
	goto ap
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b3 == 2 {
		ah = c
		ai = e
		aj = b3
		ak = ab
		al = q
		am = A
		R = u
		an = E
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aZ = b3
	a0 = iw
	goto ar
as:
	b4 = 0
	iy = m.G1
	if iy == 2 {
		goto b0
	}
	b5 = a0
	a2 = aZ
	dR = b4
	dS = b4
b1:
	iH = m.G1
	if iH == 2 {
		goto b2
	}
	dT = b4
b3:
	iO = m.G1
	if iO == 0 {
		goto b4
	}
	b7 = dR
	a3 = dS
b5:
	iQ = m.G1
	dU = 0
	if base.B2i32(iQ == dU)|base.B2i32(dT == dU) != 0 {
		goto b6
	}
	dV = a2
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i4 = m.G1
	if i4 == 1 {
		g = c
		h = e
		i = aZ
		j = a0
		k = q
		l = A
		n = u
		o = E
		p = 5
		goto a
	}
	H = dX
	goto at
b0:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 16
	iC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(a1)))
	iE = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	b5 = iD
	a2 = iE
	dR = iG
	dS = iF
	goto b1
b9:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b5
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b7
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 16
	dX = 0
	goto o
b2:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dT = iN
	goto b3
b4:
	iP = m.G0
	b6 = iP - 16
	m.G0 = b6
	b7 = b6 + 12
	a3 = b6
	goto b5
b6:
	m.StepsLeft = b - 1
	iR = Fn6034(m, b5, a2, b7)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto b9
	}
	dV = iR
	goto b7
b8:
	iU = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.G0 = a3 + 16
	if dV != 0 {
		goto ca
	}
	dW = 2
cb:
	dX = dW
	goto o
ca:
	dW = iU
	goto cb
au:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	a5 = i6
	goto av
aw:
	m.StepsLeft = b - 1
	i8 = Fn6051(m, a5, q, H)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = c
		h = e
		i = H
		j = a5
		k = q
		l = A
		n = u
		o = E
		p = 6
		goto a
	}
	dY = i8
	goto ax
ay:
	b8 = 0
	m.StepsLeft = b - 1
	dZ = Fn4041(m, H, b8)
	a = m.M
	b = m.StepsLeft
	b9 = 2
	m.StepsLeft = b - 1
	d0 = Fn4041(m, H, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn4041(m, H, 1)
	a = m.M
	b = m.StepsLeft
	d1 = base.B2i32(a6 == b9)
	if a6 == b9 {
		ah = c
		ai = e
		aj = a6
		ak = dZ
		al = d1
		am = A
		R = b8
		an = d0
		goto b
	}
	d2 = a6
	d3 = dZ
	d4 = d1
	d5 = b8
	d6 = d0
	goto az
aA:
	d7 = 1
	ac = base.B2i32(r&2 == 0)
	s = a7 >> (uint(d7) % 32)
	v = d7
	goto aB
aC:
	d8 = jc
	goto aD
aE:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(f == 7) != 0 {
		goto cc
	}
	w = ac
cd:
	jR = m.G1
	if jR == 0 {
		goto ce
	}
	bi = e
	x = L
cf:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(f == 8) != 0 {
		goto cg
	}
	et = bi
ch:
	jW = m.G1
	if jW == 0 {
		goto ci
	}
	co = et
cj:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(f == 9) != 0 {
		goto ck
	}
	cp = co
cl:
	j0 = m.G1
	if j0 == 0 {
		goto cm
	}
	bj = cp
cn:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(f == 10) != 0 {
		goto co
	}
	cs = bj
cp:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(f == 11) != 0 {
		goto cq
	}
cr:
	k9 = m.G1
	if k9 == 0 {
		goto cs
	}
	af = cs
ct:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f == 12) != 0 {
		goto cu
	}
cv:
	ld = m.G1
	if ld == 0 {
		goto cw
	}
	eV = af
	Q = x
	ag = w
	goto aF
cc:
	a8 = 0
	je = m.G1
	if je == 2 {
		goto cx
	}
	N = c
	d9 = a8
	cc = a8
	ea = a8
cy:
	jn = m.G1
	if jn == 2 {
		goto cz
	}
	cd = a8
cA:
	ju = m.G1
	if ju == 0 {
		goto cB
	}
	bc = d9
	cg = cc
	bd = ea
cC:
	jy = m.G1
	ei = 0
	if base.B2i32(jy == ei)|base.B2i32(cd == ei) != 0 {
		goto cD
	}
	O = cg
cE:
	jB = m.G1
	if jB == 0 {
		goto cF
	}
	bg = N
	em = bc
cG:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(cd == 1) != 0 {
		goto cH
	}
	eo = bg
cI:
	jG = m.G1
	if jG == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jQ = m.G1
	if jQ == 1 {
		g = c
		h = e
		i = L
		j = ac
		k = s
		l = t
		n = v
		o = r
		p = 7
		goto a
	}
	w = cm
	goto cd
cx:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 16
	ji = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(a9)))
	jk = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	N = jj
	d9 = jm
	cc = jl
	ea = jk
	goto cy
p:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = es
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ep
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bd
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 16
	cm = 0
	goto f
cz:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	cd = jt
	goto cA
cB:
	ce = *(*int32)(unsafe.Add(a, uint32(N)+32))
	ba = N + 8
	if ce == ba {
		goto cK
	}
	eb = 0
	cf = ce
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	ec = base.B2i32(jv != 0) + eb
	bb = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	jw = base.B2i32(ba != bb)
	if ba != bb {
		eb = ec
		cf = bb
		goto cL
	}
	ed = ec
	ee = bb
	ef = jw
cM:
	jx = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	eg = 0
	eh = ed + base.B2i32(jx != eg)
	if eh == eg {
		goto cN
	}
	bc = eh<<2 + 4
	cg = ef
	bd = ba
	goto cC
cK:
	ed = 0
	ee = ce
	ef = cc
	goto cM
cN:
	cm = 2
	goto f
cD:
	m.StepsLeft = b - 1
	jz = Fn5822(m, bc)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		ep = N
		eq = bc
		er = cg
		es = 0
		goto p
	}
	O = jz
	goto cE
cF:
	ch = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if ch == bd {
		goto cO
	}
	be = 0
	ci = ch
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if ej != 0 {
		goto cQ
	}
	cj = be
cR:
	ck = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if bd != ck {
		be = cj
		ci = ck
		goto cP
	}
	bf = cj
	ek = ck
cS:
	cl = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	if cl != 0 {
		goto cT
	}
	el = bf
cU:
	*(*int32)(unsafe.Add(a, uint32(O))) = el
	jC = *(*int32)(unsafe.Add(a, _consts[20]))
	bg = jC
	em = cl
	goto cG
cO:
	bf = 0
	ek = ch
	goto cS
cQ:
	*(*int32)(unsafe.Add(a, uint32(O+4+be<<2))) = ej
	cj = be + 1
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(O+bf<<2)+4)) = cl
	el = bf + 1
	goto cU
cH:
	m.StepsLeft = b - 1
	jE = Fn5656(m, bg, O, 27710164)
	a = m.M
	b = m.StepsLeft
	en = 1
	jF = m.G1
	if jF == en {
		ep = bg
		eq = em
		er = O
		es = en
		goto p
	}
	eo = jE
	goto cI
cJ:
	cm = eo
	goto f
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = w
	base.MemoryCopy(m, d+24, c, int32(80))
	base.MemoryFill(m, c, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	jS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jS
	bi = d + 8
	x = d + 20
	goto cf
cg:
	m.StepsLeft = b - 1
	jU = Fn5299(m, 1282, bi, x)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		g = c
		h = bi
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 8
		goto a
	}
	et = jU
	goto ch
ci:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cn != 0 {
		ao = c
		cD = cn
		cE = x
		cF = w
		cG = s
		cH = t
		cI = v
		cJ = r
		goto aT
	}
	co = cn
	goto cj
ck:
	m.StepsLeft = b - 1
	jY = Fn1996(m, c)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		g = c
		h = co
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 9
		goto a
	}
	cp = jY
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cp
	bj = d + 4
	goto cn
co:
	cq = 0
	j2 = m.G1
	if j2 == 2 {
		goto cV
	}
	bk = bj
	ev = cq
cW:
	j9 = m.G1
	if j9 == 2 {
		goto cX
	}
	ew = cq
cY:
	kg = m.G1
	if kg == 0 {
		goto cZ
	}
	I = ev
	ey = cq
c0:
	kh = m.G1
	if kh == 0 {
		goto c1
	}
c2:
	kj = m.G1
	ez = 0
	if base.B2i32(kj == ez)|base.B2i32(ew == ez) != 0 {
		goto c3
	}
	cr = I
c4:
	km = m.G1
	if km == 0 {
		goto c5
	}
c6:
	eA = cr
c7:
	kn = m.G1
	if kn == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kx = m.G1
	if kx == 1 {
		g = c
		h = bj
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 10
		goto a
	}
	cs = eC
	goto cp
cV:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 8
	j6 = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eu)))
	j8 = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bk = j7
	ev = j8
	goto cW
c9:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = 0
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bk
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = I
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 8
	eC = 0
	goto q
cX:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	ew = kf
	goto cY
cZ:
	ex = *(*int32)(unsafe.Add(a, uint32(bk)))
	I = ex
	ey = base.B2i32(ex == 0)
	goto c0
c1:
	if ey != 0 {
		goto r
	}
	if I&3 != 0 {
		goto r
	}
	ki = *(*int32)(unsafe.Add(a, uint32(I)))
	if ki&31 == 5 {
		eA = I
		goto c7
	}
r:
	goto c2
c3:
	m.StepsLeft = b - 1
	kk = Fn7683(m, I, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto c9
	}
	cr = kk
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cr
	goto c6
c8:
	eC = eA
	goto q
cq:
	bl = 0
	kz = m.G1
	if kz == 2 {
		goto da
	}
	ad = c
	eD = bl
	eE = bl
	eF = bl
db:
	kI = m.G1
	if kI == 2 {
		goto dc
	}
	ct = bl
dd:
	kP = m.G1
	if kP == 0 {
		goto de
	}
	cu = eD
	bn = eE
	bo = eF
df:
	kQ = m.G1
	if bn != 0 {
		goto dg
	}
	eI = 1
dh:
	if eI != 0 {
		goto di
	}
	cv = cu
	eN = bn
dj:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(ct == 1) != 0 {
		goto dk
	}
dl:
	kY = m.G1
	if kY == 0 {
		goto dm
	}
s:
	k8 = m.G1
	if k8 == 1 {
		g = c
		h = cs
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 11
		goto a
	}
	goto cr
da:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 16
	kD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(bm)))
	kF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = kE
	eD = kF
	eE = kG
	eF = kH
	goto db
t:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = eT
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bo
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 16
	goto s
dc:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	ct = kO
	goto dd
de:
	eG = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	eH = ad + 8
	cu = eG
	bn = base.B2i32(eG == eH)
	bo = eH
	goto df
dg:
	eI = kQ
	goto dh
di:
	bp = cu
	eJ = bn
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = m.G1
	if kR == 0 {
		goto do
	}
	P = bp
	ae = eJ
dp:
	kT = m.G1
	eK = 0
	if base.B2i32(kT == eK)|base.B2i32(ct == eK) != 0 {
		goto dq
	}
dr:
	kV = m.G1
	if kV == 0 {
		goto ds
	}
	eM = ae
dt:
	cv = P
	eN = eM
	goto dj
do:
	kS = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	P = kS
	ae = bp
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1983(m, ae)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		eR = P
		eS = ae
		eT = 0
		goto t
	}
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn5750(m, ae)
	a = m.M
	b = m.StepsLeft
	eL = base.B2i32(P != bo)
	if P != bo {
		bp = P
		eJ = eL
		goto dn
	}
	eM = eL
	goto dt
dk:
	m.StepsLeft = b - 1
	Fn1983(m, cv)
	a = m.M
	b = m.StepsLeft
	eO = 1
	kX = m.G1
	if kX == eO {
		eR = cv
		eS = eN
		eT = eO
		goto t
	}
	goto dl
dm:
	eP = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	if eP != 0 {
		goto du
	}
dv:
	goto s
du:
	cw = eP
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	m.StepsLeft = b - 1
	Fn5750(m, cw)
	a = m.M
	b = m.StepsLeft
	if eQ != 0 {
		cw = eQ
		goto dw
	}
	goto dv
cs:
	base.MemoryCopy(m, c, d+24, int32(80))
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = la
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn2039(m, c, s, af)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		g = c
		h = af
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 12
		goto a
	}
	goto cv
cw:
	eU = d + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eU
	le = *(*int32)(unsafe.Add(a, uint32(eU)))
	ah = le
	ai = af
	aj = x
	ak = w
	al = s
	am = t
	R = 1
	an = r
	goto b
aG:
	br = eV
	goto aH
aI:
	eW = 2
	lh = m.G1
	if lh == eW {
		goto dx
	}
	bt = Q
	cx = 1
	cy = br
	cz = eW
dy:
	lq = m.G1
	lr = m.G1
	if lr == 2 {
		goto dz
	}
	eX = 0
dA:
	if base.B2i32(lq == 0)|base.B2i32(eX == 0) != 0 {
		goto dB
	}
	eZ = bt
dC:
	lA = m.G1
	if lA == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lK = m.G1
	if lK == 1 {
		g = c
		h = br
		i = Q
		j = ag
		k = s
		l = t
		n = v
		o = r
		p = 13
		goto a
	}
	cA = e0
	goto aJ
dx:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 16
	ll = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(bs)))
	ln = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = lm
	cx = ln
	cy = lo
	cz = lp
	goto dy
dE:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = eY
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cz
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 16
	e0 = 0
	goto u
dz:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	eX = lx
	goto dA
dB:
	eY = 0
	m.StepsLeft = b - 1
	ly = Fn8119(m, bt, cx, cy, cz, eY)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		goto dE
	}
	eZ = ly
	goto dC
dD:
	e0 = eZ
	goto u
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cA
	bv = d + 24
	goto aL
aM:
	cB = 0
	lN = m.G1
	if lN == 2 {
		goto dF
	}
	bw = bv
	e2 = cB
dG:
	lU = m.G1
	if lU == 2 {
		goto dH
	}
	e3 = cB
dI:
	l3 = m.G1
	if l3 == 0 {
		goto dJ
	}
	J = e2
	e5 = cB
dK:
	l4 = m.G1
	if l4 == 0 {
		goto dL
	}
dM:
	l6 = m.G1
	e6 = 0
	if base.B2i32(l6 == e6)|base.B2i32(e3 == e6) != 0 {
		goto dN
	}
	cC = J
dO:
	l9 = m.G1
	if l9 == 0 {
		goto dP
	}
dQ:
	e7 = cC
dR:
	ma = m.G1
	if ma == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mk = m.G1
	if mk == 1 {
		g = c
		h = bv
		i = Q
		j = ag
		k = s
		l = t
		n = v
		o = r
		p = 14
		goto a
	}
	fa = e9
	goto aN
dF:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 8
	lR = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(e1)))
	lT = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	bw = lS
	e2 = lT
	goto dG
dT:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = 0
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bw
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = J
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 8
	e9 = 0
	goto v
dH:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	e3 = l2
	goto dI
dJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	J = e4
	e5 = base.B2i32(e4 == 0)
	goto dK
dL:
	if e5 != 0 {
		goto w
	}
	if J&3 != 0 {
		goto w
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if l5&31 == 5 {
		e7 = J
		goto dR
	}
w:
	goto dM
dN:
	m.StepsLeft = b - 1
	l7 = Fn7683(m, J, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		goto dT
	}
	cC = l7
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cC
	goto dQ
dS:
	e9 = e7
	goto v
aO:
	mm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bx = mm
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2039(m, c, s, bx)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		g = c
		h = bx
		i = Q
		j = ag
		k = s
		l = t
		n = v
		o = r
		p = 15
		goto a
	}
	goto aR
aS:
	m.G0 = d + 112
	m.StepsLeft = b
	return R
aU:
	by = 0
	mr = m.G1
	if mr == 2 {
		goto dU
	}
	ap = ao
	fb = by
	fc = by
	fd = by
dV:
	mA = m.G1
	if mA == 2 {
		goto dW
	}
	cK = by
dX:
	mH = m.G1
	if mH == 0 {
		goto dY
	}
	cL = fb
	bA = fc
	bB = fd
dZ:
	mI = m.G1
	if bA != 0 {
		goto d0
	}
	fg = 1
d1:
	if fg != 0 {
		goto d2
	}
	cM = cL
	fl = bA
d3:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(cK == 1) != 0 {
		goto d4
	}
d5:
	mQ = m.G1
	if mQ == 0 {
		goto d6
	}
x:
	m0 = m.G1
	if m0 == 1 {
		g = ao
		h = cD
		i = cE
		j = cF
		k = cG
		l = cH
		n = cI
		o = cJ
		p = 16
		goto a
	}
	goto aV
dU:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 16
	mv = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(bz)))
	mx = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	my = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ap = mw
	fb = mx
	fc = my
	fd = mz
	goto dV
y:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = fr
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bB
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 16
	goto x
dW:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	cK = mG
	goto dX
dY:
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	ff = ap + 8
	cL = fe
	bA = base.B2i32(fe == ff)
	bB = ff
	goto dZ
d0:
	fg = mI
	goto d1
d2:
	bC = cL
	fh = bA
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = m.G1
	if mJ == 0 {
		goto d8
	}
	S = bC
	aq = fh
d9:
	mL = m.G1
	fi = 0
	if base.B2i32(mL == fi)|base.B2i32(cK == fi) != 0 {
		goto ea
	}
eb:
	mN = m.G1
	if mN == 0 {
		goto ec
	}
	fk = aq
ed:
	cM = S
	fl = fk
	goto d3
d8:
	mK = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	S = mK
	aq = bC
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn1983(m, aq)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		fp = S
		fq = aq
		fr = 0
		goto y
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn5750(m, aq)
	a = m.M
	b = m.StepsLeft
	fj = base.B2i32(S != bB)
	if S != bB {
		bC = S
		fh = fj
		goto d7
	}
	fk = fj
	goto ed
d4:
	m.StepsLeft = b - 1
	Fn1983(m, cM)
	a = m.M
	b = m.StepsLeft
	fm = 1
	mP = m.G1
	if mP == fm {
		fp = cM
		fq = fl
		fr = fm
		goto y
	}
	goto d5
d6:
	fn = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	if fn != 0 {
		goto ee
	}
ef:
	goto x
ee:
	cN = fn
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	m.StepsLeft = b - 1
	Fn5750(m, cN)
	a = m.M
	b = m.StepsLeft
	if fo != 0 {
		cN = fo
		goto eg
	}
	goto ef
aW:
	base.MemoryCopy(m, ao, d+24, int32(80))
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cO = m2
	goto aX
aY:
	cP = 0
	m4 = m.G1
	if m4 == 2 {
		goto eh
	}
	ar = cO
	ft = cP
ei:
	nb = m.G1
	if nb == 2 {
		goto ej
	}
	cQ = cP
ek:
	ni = m.G1
	if ni == 0 {
		goto el
	}
	as = ft
	fv = cP
em:
	nk = m.G1
	if nk == 0 {
		goto en
	}
eo:
	nl = m.G1
	fw = 0
	if base.B2i32(nl == fw)|base.B2i32(cQ == fw) != 0 {
		goto ep
	}
eq:
	nn = m.G1
	if nn == 0 {
		goto er
	}
es:
	no = m.G1
	if no == 0 {
		goto et
	}
	cR = as
eu:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(cQ == 1) != 0 {
		goto ev
	}
ew:
	ns = m.G1
	if ns == 0 {
		goto ex
	}
ey:
	nC = m.G1
	if nC == 1 {
		g = cO
		h = cD
		i = cE
		j = cF
		k = cG
		l = cH
		n = cI
		o = cJ
		p = 17
		goto a
	}
	goto aZ
eh:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(fs)))
	na = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	ar = m9
	ft = na
	goto ei
z:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = fz
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = ar
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = fy
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 8
	goto ey
ej:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	cQ = nh
	goto ek
el:
	nj = m.G0
	fu = nj - 16
	m.G0 = fu
	as = fu
	fv = base.B2i32(4294967287 < uint32(ar-9))
	goto em
en:
	if fv != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn5113(m, 25296007, as)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		fy = as
		fz = 0
		goto z
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	m.StepsLeft = b - 1
	np = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	cR = np
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn5292(m, cR, ar)
	a = m.M
	b = m.StepsLeft
	fx = 1
	nr = m.G1
	if nr == fx {
		fy = cR
		fz = fx
		goto z
	}
	goto ew
ex:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2378(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 27714424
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
	t = *(*int32)(unsafe.Add(a, _consts[21]))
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
	cZ = Fn2610(m, ab, X)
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
func Fn2589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, c, g, k, aj, ak, al, am, aR, K, aS, L, aT int32
	var aU, b6, b7, b8, b9, ca, cb, cc, j, cd, ce, aV, aW, aX, cf, an int32
	var N, ao, l, n, cg, O, ch, aY, ci, cj, ap, ck, aq, cl, aZ, a0 int32
	var ar, a1, a2, a3, as, a4, cm, cn, a5, a6, at, a7, au, av, a8, B int32
	var co, cp, aw, ax, ay, a9, cq, cr, ba, az, P, aA, F, G, cs, bb int32
	var ct, Q, R, S, o, cu, bc, cv, cw, aB, T, U, i, aC, cx, V int32
	var cy, bd, cz, cA, be, cB, aD, aE, cC, aF, bf, H, cD, bg, bh, aG int32
	var bi, bj, bk, aH, bl, cE, cF, bm, bn, aI, bo, bp, bq, br, C, cG int32
	var cH, aJ, aK, aL, bs, cI, cJ, bt, bu, aM, aN, bv, cK, d, W, aO int32
	var I, cL, bw, X, Y, cM, cN, Z, cO, cP, cQ, cR, bx, by, bz, cS int32
	var bA, bB, D, cT, bC, cU, aa, aP, cV, bD, ab, ac, cW, cX, ad, cY int32
	var cZ, c0, c1, bE, bF, bG, c2, bH, ae, E, c3, bI, c4, bJ, af, ag int32
	var c5, c6, ah, c7, c8, bK, c9, p, q, r, s, t, da, bL, db, dc int32
	var u, dd, de, aQ, df, dg, ai, bM, bN, dh, di, dj, dk, J, dl, v int32
	var w, x, y, z, A, dm, dn, do, dp, dq, dr, f, ds, dt, du int32
	h = 0
	bO = m.G1
	if bO == 2 {
		goto h
	}
	c = l0
	g = l1
	k = l2
	aj = l3
	ak = l4
	al = l5
	am = h
	aR = h
	K = h
	aS = h
	L = h
	aT = h
	aU = h
i:
	b6 = m.G1
	if b6 == 2 {
		goto j
	}
	j = h
k:
	cd = m.G1
	if cd == 0 {
		goto l
	}
	N = aR
	ao = aS
	l = aT
	n = aU
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	O = am
o:
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(j == aY) != 0 {
		goto p
	}
q:
	cj = m.G1
	if cj == 0 {
		J = O
		goto c
	}
	ap = O
r:
	ck = m.G1
	if ck != 0 {
		goto s
	}
	aq = base.B2i32(g == 0)
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	aB = ap
	T = aq
	U = K
	i = ao
	aC = L
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	V = aB
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		J = V
		goto c
	}
	be = V
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	d = be
	W = T
	aO = U
	I = aC
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	X = W
	Y = aO
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	Z = Y
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	bx = I
K:
	by = Z
	bz = bx
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
N:
	bA = X
	bB = by
	D = bz
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	aa = bA
	aP = bB
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	ab = aa
	ac = aP
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
	ad = ac
U:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
W:
	c0 = m.G1
	if c0 == 0 {
		goto X
	}
	bE = D
Y:
	bF = ad
	bG = bE
Z:
	c2 = m.G1
	if c2 == 0 {
		goto aa
	}
ab:
	bH = ab
	ae = bF
	E = bG
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
	af = bH
	ag = i
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	ah = ag
ag:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 4) != 0 {
		goto ah
	}
ai:
	bK = ah
aj:
	c9 = m.G1
	if c9 == 0 {
		goto ak
	}
al:
	p = d
	q = af
	r = ae
	s = bK
	t = E
b:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 5) != 0 {
		goto am
	}
	u = q
an:
	dd = m.G1
	de = m.G1
	if de != 0 {
		goto ao
	}
	if u == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ak
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	df = n | k&8
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ai = aQ
	bM = base.B2i32(dg == aQ)
aq:
	if bM != 0 {
		goto ar
	}
	bN = 1
as:
	if bN != 0 {
		goto at
	}
au:
	dk = m.G1
	if dk == 0 {
		goto av
	}
aw:
	J = ai
c:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	c = bT
	g = b5
	k = bU
	aj = bV
	ak = bW
	al = bX
	am = bY
	aR = bZ
	K = b0
	aS = b1
	L = b2
	aT = b3
	aU = b4
	goto i
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = A
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = n
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 52
	m.StepsLeft = b
	return 0
j:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto k
l:
	ce = m.G0
	aV = ce - 16
	m.G0 = aV
	aW = 2
	if k == 8 {
		goto ay
	}
	aX = k
az:
	cf = base.B2i32(k == 4)
	if k == 4 {
		goto aA
	}
	an = aX
aB:
	N = base.B2i32(4294967292 < uint32(an-4))
	ao = cf
	l = aV
	n = an
	goto m
ay:
	aX = aW
	goto az
aA:
	an = aW
	goto aB
n:
	if N != 0 {
		ap = am
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25338160
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 195544
	*(*int32)(unsafe.Add(a, uint32(l))) = 25261865
	O = 21
	goto o
p:
	m.StepsLeft = b - 1
	Fn2269(m, 21, 25303698, l)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		v = O
		w = N
		x = K
		y = ao
		z = L
		A = 0
		goto a
	}
	goto q
s:
	aq = N
	goto t
u:
	if aq == 0 {
		goto aC
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = ap
	R = K
	S = L
	o = ct
aD:
	cu = base.B2i32(o == 0)
	if o == 0 {
		p = Q
		q = cu
		r = R
		s = o
		t = S
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = base.B2i32(bc == 0)
	if bc == 0 {
		p = Q
		q = cv
		r = R
		s = o
		t = S
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+208))
	aB = Q
	T = base.B2i32(cw == 0)
	U = R
	i = o
	aC = S
	goto v
aC:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aZ == 0 {
		goto aE
	}
	a0 = aZ
	ar = g + 1
	a1 = h
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = (a1 + a0&223) * -1640531535
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a3 != 0 {
		a0 = a3
		ar = ar + 1
		a1 = a2
		goto aF
	}
	as = a2
aG:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if a4 != 0 {
		goto aH
	}
	a6 = c + 460
	at = c + 464
aI:
	a7 = 28485380
	au = *(*int32)(unsafe.Add(a, uint32(a6)))
	if au == 0 {
		P = au
		aA = at
		F = a7
		goto d
	}
	av = au
	a8 = at
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(a8)))
	co = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if as != co {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aw = cp
	ax = g
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == a9 {
		goto aL
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[22]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[22]))))
	if cq != cr {
		goto f
	}
aM:
	ba = 1
	aw = aw + ba
	ax = ax + ba
	goto aK
aE:
	as = h
	goto aG
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cn = base.I32_rem_u_s(as, cm)
	a5 = a4 + cn<<3
	a6 = a5
	at = a5 + 4
	goto aI
d:
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cs = base.B2i32(G == 0)
	if G == 0 {
		p = G
		q = cs
		r = P
		s = aA
		t = F
		goto b
	}
	bb = 20
	Q = G
	R = P
	S = F
	o = G + n*bb - bb
	goto aD
aN:
	P = az
	aA = B
	F = a7
	goto d
f:
	az = av - 1
	if az != 0 {
		av = az
		a8 = B
		goto aJ
	}
	goto aN
aL:
	if ay != 0 {
		goto aM
	}
	P = av
	aA = B
	F = B
	goto d
w:
	if T != 0 {
		be = aB
		goto A
	}
	V = 5
	goto x
y:
	m.StepsLeft = b - 1
	Fn2362(m, c, 5, 25190331, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cz = m.G1
	if cz == bd {
		v = V
		w = T
		x = U
		y = i
		z = aC
		A = bd
		goto a
	}
	goto z
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		goto aO
	}
	bf = aD
aP:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	cD = base.B2i32(n != H&247)
	if n != H&247 {
		p = bf
		q = cD
		r = U
		s = i
		t = H
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bg == 0 {
		goto aQ
	}
	bh = bg
	aG = g + 1
	bi = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = (bi + bh&223) * -1640531535
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bk != 0 {
		bh = bk
		aG = aG + 1
		bi = bj
		goto aR
	}
	aH = bj
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if bl != 0 {
		goto aT
	}
	bn = c + 460
	aI = c + 464
aU:
	bo = 28485380
	bp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bp == 0 {
		aM = bo
		aN = aI
		goto e
	}
	bq = aI
	br = bp
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aH != cG {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aJ = cH
	aK = g
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL == bs {
		goto aX
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[22]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[22]))))
	if cI != cJ {
		goto g
	}
aY:
	bt = 1
	aJ = aJ + bt
	aK = aK + bt
	goto aW
aO:
	aE = aD
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+152)) = uint8(cC)
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF != 0 {
		aE = aF
		goto aZ
	}
	bf = aF
	goto aP
aQ:
	aH = 0
	goto aS
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cF = base.I32_rem_u_s(aH, cE)
	bm = bl + cF<<3
	bn = bm
	aI = bm + 4
	goto aU
e:
	bv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	d = bv
	W = base.B2i32(H != cK)
	aO = aN
	I = H
	goto C
a0:
	aM = bo
	aN = C
	goto e
g:
	bu = br - 1
	if bu != 0 {
		bq = C
		br = bu
		goto aV
	}
	goto a0
aX:
	if aL != 0 {
		goto aY
	}
	aM = C
	aN = C
	goto e
D:
	if W != 0 {
		bA = W
		bB = aO
		D = I
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = bw
	Y = base.B2i32(bw == 0)
	goto E
F:
	if Y != 0 {
		by = Y
		bz = I
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = cN
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		v = d
		w = X
		x = Z
		y = i
		z = I
		A = 2
		goto a
	}
	goto I
J:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bx = cR
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto N
P:
	bC = D & 255
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aa = base.B2i32(bC != cU)
	aP = bC
	goto Q
R:
	if aa != 0 {
		bH = aa
		ae = aP
		E = D
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = bD
	ac = base.B2i32(bD == 0)
	goto S
T:
	if ac != 0 {
		bF = ac
		bG = D
		goto Z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = cX
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = d
		w = ab
		x = ad
		y = i
		z = D
		A = 3
		goto a
	}
	goto W
X:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bE = c1
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto ab
ad:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	c4 = base.B2i32(bI != E&255)
	if bI != E&255 {
		p = d
		q = c4
		r = ae
		s = i
		t = E
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	af = bJ
	ag = base.B2i32(bJ == 0)
	goto ae
af:
	if ag != 0 {
		bK = ag
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ah = c6
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		v = d
		w = af
		x = ae
		y = ah
		z = E
		A = 4
		goto a
	}
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto al
am:
	bL = 1
	m.StepsLeft = b - 1
	db = Fn2600(m, c, n, g, bL)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bL {
		v = p
		w = q
		x = r
		y = s
		z = t
		A = 5
		goto a
	}
	u = db
	goto an
ao:
	ai = p
	bM = g
	goto aq
ap:
	J = 7
	goto c
ar:
	bN = dd
	goto as
at:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 6) != 0 {
		goto a1
	}
a2:
	dj = m.G1
	if dj == 0 {
		J = ai
		goto c
	}
	goto au
a1:
	m.StepsLeft = b - 1
	Fn2355(m, c, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		v = ai
		w = u
		x = r
		y = s
		z = t
		A = 6
		goto a
	}
	goto a2
av:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	goto aw
ax:
	m.G0 = l + 16
	m.StepsLeft = b
	return J
}
func Fn2631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cN, cO, cP, cQ, cR, e, cS, cT, cU, cV, cW, cX, cY, cZ, c int32
	var aH, h, bi, G, bj, j, k, c0, c1, c2, c3, c4, c5, c6, l, c7 int32
	var c8, bk, i, f, n, c9, da, db, ak, al, am, dc, bl, dd, de, bm int32
	var df, bn, aI, bo, dg, dh, bp, aJ, bq, di, dj, br, aK, bs, dk, dl int32
	var bt, aL, bu, dm, dn, do, dp, an, ao, U, ap, dq, dr, bv, ds, aM int32
	var dt, du, bw, bx, by, bz, bA, dv, dw, dx, bB, O, aN, V, W, dy int32
	var aq, dz, dA, dB, dC, dD, X, dE, dF, dG, dH, aO, aP, bC, bD, dI int32
	var dJ, dK, dL, dM, dN, dO, bE, dP, dQ, aQ, ar, aR, as, dR, bF, dS int32
	var dT, at, dU, bG, dV, dW, dX, dY, dZ, d0, Y, d1, d2, d3, d4, d5 int32
	var d6, d7, au, d8, bH, d9, ea, o, eb, av, bI, bJ, bK, bL, Z, aa int32
	var ec, bM, ed, bN, ee, bO, bP, bQ, ef, eg, bR, bS, aS, bT, bU, eh int32
	var bV, bW, bX, bY, ei, bZ, aw, b0, b1, ej, b2, ek, b3, el, em, b4 int32
	var ax, b5, b6, en, b7, eo, b8, ep, eq, aT, ay, aU, aV, er, es, b9 int32
	var aW, et, eu, ev, aX, ew, P, ca, Q, cb, az, ex, ey, ez, ab, H int32
	var eA, cc, eB, eC, eD, aY, eE, cd, aZ, eF, eG, eH, J, eI, eJ, eK int32
	var eL, aA, a0, eM, eN, eO, ce, eP, ac, cf, aB, cg, ch, eQ, a1, eR int32
	var a2, aC, a3, eS, eT, eU, aD, aE, a4, a5, eV, eW, eX, ci, eY, eZ int32
	var cj, a6, e0, ck, cl, e1, cm, cn, d, e2, p, q, r, s, t, u int32
	var v, w, e3, e4, e5, e6, e7, e8, g, e9, fa, fb int32
	var ad, fc, fd, fe, ff, fg, I, x, y, z, A, fh, aF, co, cp, fi int64
	var cq, a7, aG, fj, a8, cr, a9, cs, ae, K, R, af, ct, cu, S, ba int64
	var fk, bb, fl, cv, cw, L, bc, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, bd, be, bf, bg, bh, cH, ag, ah, ai, aj, fm, T, cI, cJ, cK int64
	var cL, cM, fn, fo, B, C, D, E, F int64
	N = 0
	ad = 0
	cN = m.G1
	if cN == 2 {
		goto e
	}
	c = l0
	aH = l1
	h = l2
	bi = N
	I = ad
	G = N
	bj = N
	x = ad
	y = ad
	z = ad
	A = ad
	j = N
	k = N
f:
	c0 = m.G1
	if c0 == 2 {
		goto g
	}
	l = N
h:
	c7 = m.G1
	if c7 == 0 {
		goto i
	}
	i = aH
	f = bi
	n = bj
j:
	c9 = m.G1
	if c9 == 0 {
		goto k
	}
	ak = i
	al = h
	am = f
l:
	dc = m.G1
	bl = 0
	if base.B2i32(dc == bl)|base.B2i32(l == bl) != 0 {
		goto m
	}
	bm = ak
n:
	df = m.G1
	if df == 0 {
		goto o
	}
	bn = bm
	aI = al
	bo = am
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	bp = bn
	aJ = aI
	bq = bo
r:
	di = m.G1
	if di == 0 {
		goto s
	}
	br = bp
	aK = aJ
	bs = bq
t:
	dk = m.G1
	if dk == 0 {
		goto u
	}
	bt = br
	aL = aK
	bu = bs
v:
	dm = m.G1
	if dm == 0 {
		goto w
	}
	an = bt
	ao = aL
	U = bu
	aF = I
	ap = G
x:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	aM = an
z:
	dt = m.G1
	if dt == 0 {
		goto A
	}
	bw = aM
	cs = aF
	ae = x
	K = y
	R = A
B:
	bx = bw
	by = ao
	bz = U
	af = cs
	bA = ap
	ct = z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto D
	}
	bB = bx
	O = bz
	S = af
E:
	aN = bB
	V = by
	W = bA
	ba = ct
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	L = ba
H:
	d5 = m.G1
	if d5 == 0 {
		goto I
	}
	au = aN
J:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	o = au
L:
	eb = m.G1
	if eb == 0 {
		goto M
	}
	Z = V
	aa = W
N:
	ec = m.G1
	if ec == 0 {
		goto O
	}
	bO = o
	bP = Z
	bQ = aa
P:
	ef = m.G1
	if ef == 0 {
		goto Q
	}
	bR = bP
R:
	bS = bO
	aS = bR
	bT = O
	bU = bQ
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
U:
	bV = bS
	bW = aS
	bX = bT
	bY = bU
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
	bZ = bV
	aw = bW
	b0 = bX
	cx = S
	b1 = bY
	cy = ae
	cz = K
	cA = L
	cB = R
X:
	ej = m.G1
	if ej == 0 {
		goto Y
	}
	b4 = bZ
	ax = aw
	b5 = b0
	cC = cx
	b6 = b1
	cD = cy
	cE = cz
	cF = cA
	cG = cB
Z:
	en = m.G1
	if en == 0 {
		goto aa
	}
	aT = b4
	ay = ax
	aU = b5
	bd = cC
	aV = b6
	be = cD
	bf = cE
	bg = cF
	bh = cG
ab:
	er = m.G1
	if er == 0 {
		goto ac
	}
	aW = c
ad:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
	aX = aW
af:
	ew = m.G1
	if ew == 0 {
		goto ag
	}
	P = aX
	ca = aT
	Q = ay
	cb = aU
	cH = bd
	az = aV
	ag = be
	ah = bf
	ai = bg
	aj = bh
ah:
	ex = m.G1
	if ex == 0 {
		goto ai
	}
	ab = ca
	H = cb
	T = cH
aj:
	eA = m.G1
	if ab != 0 {
		goto ak
	}
	cc = 1
al:
	if cc != 0 {
		goto am
	}
	aZ = ab
an:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
	J = aZ
ap:
	eI = m.G1
	if eI == 0 {
		goto aq
	}
	aA = P
	a0 = az
ar:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 7) != 0 {
		goto as
	}
	ce = aA
at:
	eP = m.G1
	if eP == 0 {
		goto au
	}
	ac = ce
	cf = J
	aB = Q
	cg = H
	cI = T
	ch = a0
	cJ = ag
	cK = ah
	cL = ai
	cM = aj
av:
	eQ = m.G1
	if eQ == 0 {
		goto aw
	}
	a2 = cf
	aC = cg
	a3 = ch
ax:
	eS = m.G1
	if eS == 0 {
		goto ay
	}
	aD = a2
	aE = a3
	a4 = j
	a5 = k
az:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(l == 8) != 0 {
		goto aA
	}
	ci = aE
aB:
	eY = m.G1
	if eY == 0 {
		goto aC
	}
	cj = aD
aD:
	a6 = cj
c:
	e0 = m.G1
	if e0 == 0 {
		goto aE
	}
	ck = aB
	cl = aC
aF:
	e1 = m.G1
	if e1 == 0 {
		goto aG
	}
	cn = cl
aH:
	d = cn
a:
	e2 = m.G1
	if e2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 72
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fd = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fe = *(*int64)(unsafe.Add(a, uint32(e)+40))
	ff = *(*int64)(unsafe.Add(a, uint32(e)+48))
	fg = *(*int64)(unsafe.Add(a, uint32(e)+56))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cS
	aH = cZ
	h = cT
	bi = cU
	I = fc
	G = cV
	bj = cW
	x = fd
	y = fe
	z = fg
	A = ff
	j = cX
	k = cY
	goto f
b:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = w
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = v
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 72
	m.StepsLeft = b
	return 0
g:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	l = c6
	goto h
i:
	c8 = m.G0
	bk = c8 - 160
	m.G0 = bk
	i = aH - 1
	f = 12
	n = bk
	goto j
k:
	switch i {
	case 0:
		bn = i
		aI = h
		bo = f
		goto p
	default:
		d = f
		goto a
	case 3:
		bp = i
		aJ = h
		bq = f
		goto r
	case 4:
		bt = i
		aL = h
		bu = f
		goto v
	case 5:
		br = i
		aK = h
		bs = f
		goto t
	case 9:
		bZ = i
		aw = h
		b0 = f
		cx = I
		b1 = G
		cy = x
		cz = y
		cA = z
		cB = A
		goto X
	case 11:
		aT = i
		ay = h
		aU = f
		bd = I
		aV = G
		be = x
		bf = y
		bg = z
		bh = A
		goto ab
	case 12:
		b4 = i
		ax = h
		b5 = f
		cC = I
		b6 = G
		cD = x
		cE = y
		cF = z
		cG = A
		goto Z
	case 15:
		P = c
		ca = i
		Q = h
		cb = f
		cH = I
		az = G
		ag = x
		ah = y
		ai = z
		aj = A
		goto ah
	case 19:
		ac = c
		cf = i
		aB = h
		cg = f
		cI = I
		ch = G
		cJ = x
		cK = y
		cL = z
		cM = A
		goto av
	case 39:
		ck = h
		cl = f
		goto aF
	case 42:
	}
	da = *(*int32)(unsafe.Add(a, _consts[23]))
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = db
	al = da
	am = 0
	goto l
m:
	m.StepsLeft = b - 1
	dd = m.T0[al].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		p = c
		q = ak
		r = al
		s = am
		B = I
		t = G
		C = x
		D = y
		E = z
		F = A
		u = j
		v = k
		w = 0
		goto b
	}
	bm = dd
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	d = am
	goto a
q:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dh
	d = 0
	goto a
s:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj
	d = 0
	goto a
u:
	dl = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dl
	d = 0
	goto a
w:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if !(dn <= 0) {
		fh = *(*int64)(unsafe.Add(a, uint32(aL)))
		do = *(*int32)(unsafe.Add(a, _consts[24]))
		dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
		an = dp
		ao = n + 16
		U = 0
		aF = fh
		ap = do
		goto x
	}
	d = 0
	goto a
y:
	m.StepsLeft = b - 1
	dr = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, ao)
	a = m.M
	b = m.StepsLeft
	bv = 1
	ds = m.G1
	if ds == bv {
		p = c
		q = an
		r = ao
		s = U
		B = aF
		t = ap
		C = x
		D = y
		E = z
		F = A
		u = j
		v = k
		w = bv
		goto b
	}
	aM = dr
	goto z
A:
	if aM != 0 {
		goto aJ
	}
	co = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	cp = co + aF - 1
	fi = base.I64_rem_s(cp, co)
	cq = cp - fi
	a7 = *(*int64)(unsafe.Add(a, uint32(n)+64))
	if cq <= a7 {
		d = U
		goto a
	}
	aG = int64(*(*int32)(unsafe.Add(a, uint32(n)+72)))
	fj = base.I64_rem_s(a7, aG)
	a8 = fj ^ -1 + a7 + aG
	cr = cq - 1
	a9 = cr + aG
	du = base.B2i32(a9 <= a8)
	if a9 <= a8 {
		d = U
		goto a
	}
	bw = du
	cs = a8
	ae = aG
	K = cr
	R = a9
	goto B
aJ:
	d = 1802
	goto a
D:
	dw = base.B2i32(af < K)
	if af < K {
		goto aK
	}
	cu = K
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = dw
	O = dx
	S = cu
	goto E
aK:
	cu = af
	goto aL
G:
	aq = 0
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	aO = O
	bb = S
	aP = aq
	bC = aq
	bD = aq
aN:
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	bE = aq
aP:
	dP = m.G1
	if dP == 0 {
		goto aQ
	}
	ar = aP
	aR = bC
	as = bD
aR:
	dR = m.G1
	bF = 0
	if base.B2i32(dR == bF)|base.B2i32(bE == bF) != 0 {
		goto aS
	}
	at = ar
aT:
	dU = m.G1
	if dU == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d4 = m.G1
	if d4 == 1 {
		p = c
		q = aN
		r = V
		s = O
		B = S
		t = W
		C = ae
		D = K
		E = ba
		F = R
		u = j
		v = k
		w = 2
		goto b
	}
	L = cw
	goto H
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 24
	dD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(X)))
	fk = *(*int64)(unsafe.Add(a, uint32(X)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(X)+20))
	aO = dE
	bb = fk
	aP = dF
	bC = dH
	bD = dG
	goto aN
aV:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = aR
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 24
	cw = 0
	goto d
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bE = dO
	goto aP
aQ:
	dQ = m.G0
	aQ = dQ - 16
	m.G0 = aQ
	ar = aP & 255
	aR = aQ + 8
	as = aQ
	goto aR
aS:
	m.StepsLeft = b - 1
	dS = Fn12529(m, aO, bb, ar, aR)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aV
	}
	at = dS
	goto aT
aU:
	if at != 0 {
		goto aW
	}
	fl = *(*int64)(unsafe.Add(a, uint32(as)+8))
	cv = fl
aX:
	m.G0 = as + 16
	cw = cv
	goto d
aW:
	if at == 76 {
		goto aY
	}
	bG = at
aZ:
	*(*int32)(unsafe.Add(a, _consts[25])) = bG
	cv = -1
	goto aX
aY:
	bG = 70
	goto aZ
I:
	d6 = base.B2i32(L < 0)
	if L < 0 {
		bO = d6
		bP = V
		bQ = W
		goto P
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[26]))
	au = d7
	goto J
K:
	bH = 1
	m.StepsLeft = b - 1
	d9 = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, O, 25404829, bH)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == bH {
		p = c
		q = au
		r = V
		s = O
		B = S
		t = W
		C = ae
		D = K
		E = L
		F = R
		u = j
		v = k
		w = 3
		goto b
	}
	o = d9
	goto L
M:
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	bI = 0
	bJ = base.B2i32(bI <= o)
	if bJ == bI {
		goto a0
	}
	bL = bJ
a1:
	Z = av
	aa = bL
	goto N
a0:
	bK = base.B2i32(av == 27)
	if av == 27 {
		aN = o
		V = av
		W = bK
		ba = L
		goto F
	}
	bL = bK
	goto a1
O:
	bM = base.B2i32(o < 0)
	if o < 0 {
		bS = o
		aS = Z
		bT = bM
		bU = aa
		goto S
	}
	ed = base.B2i32(o != 1)
	if o != 1 {
		bV = ed
		bW = Z
		bX = bM
		bY = aa
		goto V
	}
	bN = 0
	bc = S + ae
	ee = base.B2i32(R <= bc)
	if R <= bc {
		d = bN
		goto a
	}
	bx = ee
	by = Z
	bz = bN
	af = bc
	bA = aa
	ct = L
	goto C
Q:
	eg = *(*int32)(unsafe.Add(a, _consts[25]))
	bR = eg
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	goto U
W:
	d = 778
	goto a
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b2 < 0 {
		goto a2
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if b2 == 0 {
		goto a3
	}
	em = b3 | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(em)
	d = 0
	goto a
a2:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = int32(uint32(ek)>>2) & 1
	d = 0
	goto a
a3:
	el = b3 & 65531
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(el)
	d = 0
	goto a
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b7 < 0 {
		goto a4
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if b7 == 0 {
		goto a5
	}
	eq = b8 | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(eq)
	d = 0
	goto a
a4:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = int32(uint32(eo)>>4) & 1
	d = 0
	goto a
a5:
	ep = b8 & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ep)
	d = 0
	goto a
ac:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	aW = b9
	goto ad
ae:
	m.StepsLeft = b - 1
	eu = Fn2308(m, 25208998, n)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		p = aW
		q = aT
		r = ay
		s = aU
		B = bd
		t = aV
		C = be
		D = bf
		E = bg
		F = bh
		u = j
		v = k
		w = 4
		goto b
	}
	aX = eu
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX
	d = 0
	goto a
ai:
	ey = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fm = int64(*(*int32)(unsafe.Add(a, uint32(ey)+8)))
	ez = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = ez
	H = 0
	T = fm
	goto aj
ak:
	cc = eA
	goto al
am:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 5) != 0 {
		goto a6
	}
	aY = ab
a7:
	eE = m.G1
	if aY != 0 {
		goto a8
	}
	cd = 1
a9:
	if cd == 0 {
		d = H
		goto a
	}
	aZ = aY
	goto an
a6:
	m.StepsLeft = b - 1
	eC = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		p = P
		q = ab
		r = Q
		s = H
		B = T
		t = az
		C = ag
		D = ah
		E = ai
		F = aj
		u = j
		v = k
		w = 5
		goto b
	}
	aY = eC
	goto a7
a8:
	cd = eE
	goto a9
ao:
	m.StepsLeft = b - 1
	eG = Fn2287(m, T)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		p = P
		q = aZ
		r = Q
		s = H
		B = T
		t = az
		C = ag
		D = ah
		E = ai
		F = aj
		u = j
		v = k
		w = 6
		goto b
	}
	J = eG
	goto ap
aq:
	eJ = base.B2i32(J == 0)
	if J == 0 {
		d = H
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	aA = eL
	a0 = eJ
	goto ar
as:
	m.StepsLeft = b - 1
	eN = Fn2314(m, aA, J)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		p = aA
		q = J
		r = Q
		s = H
		B = T
		t = a0
		C = ag
		D = ah
		E = ai
		F = aj
		u = j
		v = k
		w = 7
		goto b
	}
	ce = eN
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(Q))) = J
	d = H
	goto a
aw:
	a1 = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a2 = a1
	aC = a1
	a3 = base.B2i32(eR == a1)
	goto ax
ay:
	if a3 != 0 {
		a6 = a2
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	eU = *(*int32)(unsafe.Add(a, _consts[28]))
	aD = 1
	aE = eT
	a4 = n + 16
	a5 = eU
	goto az
aA:
	m.StepsLeft = b - 1
	eW = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, aE, a4)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		p = ac
		q = aD
		r = aB
		s = aC
		B = cI
		t = aE
		C = cJ
		D = cK
		E = cL
		F = cM
		u = a4
		v = a5
		w = 8
		goto b
	}
	ci = eW
	goto aB
aC:
	if ci != 0 {
		a6 = aD
		goto c
	}
	fn = *(*int64)(unsafe.Add(a, uint32(n)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fo = *(*int64)(unsafe.Add(a, uint32(eZ)+8))
	cj = base.B2i32(fn != fo)
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6
	d = aC
	goto a
aG:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm
	cn = cm
	goto aH
aI:
	m.G0 = n + 160
	m.StepsLeft = b
	return d
}
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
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
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))))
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
	cy = Fn2303(m, J, 32)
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
	Fn2456(m, K)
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
		dj = *(*int32)(unsafe.Add(a, _consts[31]))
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
	dl = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dq = 28484984
	bu = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bu - aM
	dr = 28485020
	ds = *(*int32)(unsafe.Add(a, _consts[34]))
	bv = ds - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = bv
	bw = bv
	bx = bu
	goto Q
S:
	du = *(*int32)(unsafe.Add(a, _consts[35]))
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
	dy = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dB = Fn2281(m)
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
	dG = Fn2287(m, af)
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
	dN = Fn2529(m, as, ac, A, Q, 0)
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
	Fn2456(m, R)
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
	er = Fn2351(m, b, G, U, ay, 1445)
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
	ex = Fn2351(m, b, G, U, 0, 1445)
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
	eD = Fn2457(m, aZ, a0, A, b)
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
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(j&a1<<(uint(a1)%32))+uint32(_consts[30]))))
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
func Fn2851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	cI = Fn2378(m, r)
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
	cP = Fn2379(m, r)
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
	cT = Fn2380(m, r)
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
	da = Fn2847(m, b, d, aj)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25338160
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 76026
	*(*int32)(unsafe.Add(a, uint32(f))) = 25228359
	ak = 11
	aS = bM
	goto P
Q:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303698, f)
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
	dn = Fn2848(m, b, an)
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
	Fn2734(m, b, b, J, au)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25338160
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25228359
	bi = f + 16
	bj = 11
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303698, bi)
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
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	b6 = Fn2518(m, p, 136, e, f, aX)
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
	ch = Fn2518(m, r, 180, e, t, f)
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
	Fn2347(m, n, 25372605, N)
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
	Fn3299(m, n, ak, j, f)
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
	cP = Fn2518(m, c, 95, T, K, f)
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
	Fn3329(m, c, h, W)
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
	c5 = Fn2518(m, c, 88, f, bB, bB)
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
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bS = base.B2i32(w != 27733097)
	if bS == 0 {
		B = bS
		h = A
		g = 27733168
		goto b
	}
	bT = base.B2i32(w != 27735624)
	if bT == 0 {
		B = bT
		h = A
		g = 27733184
		goto b
	}
	bU = base.B2i32(w != 27733108)
	if bU == 0 {
		B = bU
		h = A
		g = 27733200
		goto b
	}
	bV = base.B2i32(w != 27733121)
	if bV == 0 {
		B = bV
		h = A
		g = 27733216
		goto b
	}
	bW = base.B2i32(w != 27733131)
	if bW == 0 {
		B = bW
		h = A
		g = 27733232
		goto b
	}
	bX = base.B2i32(w != 27733137)
	if bX == 0 {
		B = bX
		h = A
		g = 27733248
		goto b
	}
	dq = base.B2i32(w != 27733142)
	if w != 27733142 {
		goto c
	}
	bY = dq
	bZ = 27733264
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
	cF = Fn3132(m, ab, ac, bo)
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
	cL = Fn3132(m, ad, ae, 0)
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
	cR = Fn3106(m, ag, F, bs, bs)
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
	cX = Fn3106(m, aj, ah, bv, bv)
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[22]))))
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
	Fn2347(m, d, 25204540, S)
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
	Fn3076(m, d, c, V)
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
	Fn2347(m, d, 25233652, 0)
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
	bQ = base.B2i32(a2 != 27733086)
	if a2 != 27733086 {
		bR = bQ
		w = a2
		A = bP
		goto M
	}
	B = bQ
	h = bP
	g = 27733152
	goto b
K:
	m.StepsLeft = b - 1
	Fn2347(m, d, 25195120, 0)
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
	Fn2276(m, h, aw)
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
	Fn2276(m, h, ax)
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
	dE = Fn2303(m, h, 52)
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
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	dJ = Fn2296(m, V, bT)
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
	d6 = Fn2296(m, aw, ax)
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
	r = 27735076
	O = 1
	P = 27735072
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
	eq = Fn2296(m, J, cb)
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
	ex = Fn2351(m, K, 25253073, -1, cl, 0)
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
	eB = Fn2287(m, T)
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
	Fn2352(m, al)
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
	Fn2347(m, bq, 25167801, 0)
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
	fA = *(*int32)(unsafe.Add(a, _consts[31]))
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
	fC = *(*int32)(unsafe.Add(a, _consts[32]))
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
	fH = 28484984
	fI = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = fI - bJ
	fJ = 28485020
	fK = *(*int32)(unsafe.Add(a, _consts[34]))
	c9 = fK - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = c9
	da = c9
	goto ah
aj:
	fM = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn2436(m, aq, as, ar, dc, -1)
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
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var T, bz, bA, bB, bC, bD, h, bE, bF, bG, bH, bI, o, aA, i, aB int32
	var aC, bJ, bK, bL, bM, bN, bO, bP, z, bQ, bR, aD, aE, bS, c, A int32
	var B, bT, aF, bU, aG, U, bV, bW, bX, bY, bZ, C, b0, b1, b2, b3 int32
	var D, j, aH, aI, b4, b5, b6, b7, b8, b9, ca, V, cb, cc, E, f int32
	var cd, ce, F, cf, aJ, cg, aK, ch, ci, cj, ck, cl, aL, W, cm, cn int32
	var q, co, aM, cp, cq, aN, cr, aO, cs, ct, aP, cu, aQ, aR, X, cv int32
	var cw, cx, cy, aS, aT, aU, cz, cA, cB, cC, cD, cE, G, cF, cG, cH int32
	var H, cI, Y, cJ, aV, cK, cL, aW, b, cM, aX, r, I, cN, aY, cO int32
	var aZ, cP, cQ, cR, Z, cS, cT, k, aa, cU, cV, a0, s, cW, cX, cY int32
	var cZ, c0, g, t, c1, c2, a1, u, c3, c4, c5, c6, c7, d, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var c8, c9, J, v, ab, da, db, dc, dd, bk, bl, bm, de, ac, ad, ae int32
	var af, ag, df, dg, dh, di, dj, dk, l, dl, dm, dn int32
	var ah, do, ai, dp, bn, K, dq, bo, L, dr, n, ds, dt, p, w, N int64
	var O, P, bp, du, bq, dv, Q, x, R, br, bs, dw, bt, dx, aj int64
	var dy, y, ak, al, bu, am, an, ao, dz, dA, dB, dC, dD, ap, aq, dE float64
	var dF, dG, dH, dI, ar, as, dJ, dK, dL, dM, dN, at, bv, dO, dP, dQ float64
	var dR, dS, au, bw, dT, dU, dV, dW, dX, av, bx, dY, dZ, d0, d1, d2 float64
	var d3, d4, aw, d5, d6, by, S, ax, ay, d7, d8, d9, ea, eb, az float64
	_, _ = cZ, c6
	T = 0
	ah = 0
	bz = m.G1
	if bz == 2 {
		goto o
	}
	o = l0
	aA = l1
	i = l2
	aB = T
	y = float64(0)
	ai = ah
	aC = T
p:
	bJ = m.G1
	if bJ == 2 {
		goto q
	}
	z = T
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	c = aA
	A = aB
	B = aC
t:
	bT = m.G1
	if B != 0 {
		goto u
	}
	aF = 1
v:
	if aF != 0 {
		goto w
	}
	aV = o
x:
	cK = m.G1
	if cK == 0 {
		goto y
	}
	aW = aV
z:
	b = aW
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	r = A
	K = ai
	I = B
C:
	cN = m.G1
	if I != 0 {
		goto D
	}
	aY = 1
E:
	if aY != 0 {
		goto F
	}
	L = K
G:
	cR = m.G1
	if cR != 0 {
		goto H
	}
	Z = base.B2i32(b == 0)
I:
	cS = m.G1
	if cS == 0 {
		goto J
	}
	J = i
	v = Z
	aw = y
	ab = I
K:
	da = m.G1
	if da == 0 {
		goto L
	}
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	by = aw
O:
	S = by
d:
	dd = m.G1
	if dd == 0 {
		goto P
	}
a:
	de = m.G1
	if de == 0 {
		goto Q
	}
R:
	m.StepsLeft = e
	return
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 36
	bD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dy = *(*float64)(unsafe.Add(a, uint32(h)+16))
	do = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = bE
	aA = bI
	i = bF
	aB = bG
	y = dy
	ai = do
	aC = bH
	goto p
e:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ag
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = af
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 36
	m.StepsLeft = e
	return
q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	z = bP
	goto r
s:
	bR = m.G0
	aD = bR - 32
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(aE)+16)))
	c = aD
	A = aE
	B = base.B2i32(bS < 0)
	goto t
u:
	aF = bT
	goto v
w:
	bU = m.G1
	aG = 0
	if base.B2i32(bU == aG)|base.B2i32(z == aG) != 0 {
		goto S
	}
	Y = o
T:
	cJ = m.G1
	if cJ == 0 {
		b = Y
		goto A
	}
	aV = Y
	goto x
S:
	U = 0
	bV = m.G1
	if bV == 2 {
		goto U
	}
	D = o
	j = 40
	aH = U
	aI = U
V:
	b4 = m.G1
	if b4 == 2 {
		goto W
	}
	V = U
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	E = aH
	f = aI
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	F = D
ab:
	cf = m.G1
	if F != 0 {
		goto ac
	}
	aJ = 1
ad:
	if aJ != 0 {
		goto ae
	}
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
h:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	W = F
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	q = E
ak:
	co = m.G1
	if q != 0 {
		goto al
	}
	aM = 1
am:
	if aM != 0 {
		goto an
	}
	aP = q
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	aR = aP
aq:
	X = aR
ar:
	cv = m.G1
	if cv == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cI = m.G1
	if cI == 1 {
		ac = o
		ad = i
		ae = A
		az = y
		aj = ai
		af = B
		ag = 0
		goto e
	}
	Y = H
	goto T
U:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = b0
	j = b1
	aH = b3
	aI = b2
	goto V
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aU
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aT
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	H = 0
	goto b
W:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	V = ca
	goto X
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(0 < j)
	f = cc
	goto Z
aa:
	if E != 0 {
		W = D
		goto ai
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	F = base.B2i32(ce&144 == 0)
	goto ab
ac:
	aJ = cf
	goto ad
ae:
	cg = m.G1
	aK = 0
	if base.B2i32(cg == aK)|base.B2i32(V == aK) != 0 {
		goto at
	}
au:
	ci = m.G1
	if ci == 0 {
		goto h
	}
	goto af
at:
	m.StepsLeft = e - 1
	Fn2352(m, f)
	a = m.M
	e = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aS = F
		aT = E
		aU = 0
		goto i
	}
	goto au
ag:
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ck)
	goto h
ah:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	H = aL
	goto b
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	q = base.B2i32(j <= cn)
	goto ak
al:
	aM = co
	goto am
an:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(V == 1) != 0 {
		goto av
	}
	aO = q
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	aP = aO
	goto ao
av:
	m.StepsLeft = e - 1
	cq = Fn2348(m, f, j, 0)
	a = m.M
	e = m.StepsLeft
	aN = 1
	cr = m.G1
	if cr == aN {
		aS = W
		aT = q
		aU = aN
		goto i
	}
	aO = cq
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = ct
	goto ar
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = aQ
	goto aq
as:
	cw = 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if X == 0 {
		goto ay
	}
	if j != 0 {
		goto az
	}
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = cy
	goto b
ay:
	H = 0
	goto b
az:
	base.MemoryFill(m, X, int32(0), j)
	goto aA
y:
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aW = cL
	goto z
B:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	dp = int64(*(*uint16)(unsafe.Add(a, uint32(aX)+16)))
	bn = int64(1) << (uint(dp) % 64)
	r = aX
	K = bn
	I = base.B2i32(bn&1125899907104772 == 0)
	goto C
D:
	aY = cN
	goto E
F:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(z == 1) != 0 {
		goto aB
	}
aC:
	cQ = m.G1
	if cQ != 0 {
		goto aD
	}
	dq = int64(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	bo = int64(1) << (uint(dq) % 64)
aE:
	L = bo
	goto G
aB:
	m.StepsLeft = e - 1
	Fn2494(m, r, 0)
	a = m.M
	e = m.StepsLeft
	aZ = 1
	cP = m.G1
	if cP == aZ {
		ac = b
		ad = i
		ae = r
		az = y
		aj = K
		af = I
		ag = aZ
		goto e
	}
	goto aC
aD:
	bo = K
	goto aE
H:
	Z = r
	goto I
J:
	if Z != 0 {
		goto a
	}
	if L&6148914691236517205 == 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr - 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cT == 0 {
		goto aF
	}
	bu = y
aG:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if L&1347440720 != 0 {
		goto aH
	}
	J = t
	v = g
	aw = bu
	ab = base.B2i32(t&8 == 0)
	goto K
aF:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if aa&36 != 0 {
		goto aI
	}
	if aa&8 != 0 {
		goto aJ
	}
	if aa&18 == 0 {
		w = ah
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cU == 0 {
		w = ah
		goto f
	}
	cV = m.G0
	a0 = 16
	s = cV - a0
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = e - 1
	cZ = Fn2496(m, cW, s+8, cX, cY)
	a = m.M
	e = m.StepsLeft
	dt = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + a0
	p = dt
j:
	if p != int64(-9223372036854775807-1) {
		goto aK
	}
aL:
	if !(0 <= n) {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = n & 9223372036854775807
		goto a
	}
k:
	c0 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(c0)
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(P-4503599627370496) <= 18437736874454810624 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(P)
	al = float64(0)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = al
	bu = al
	goto aG
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n - O
	goto a
l:
	if 0 <= n {
		O = N
		goto c
	}
	if 1-N < -9223372036854775807-n {
		goto k
	}
	O = N
	goto c
f:
	if n <= 0 {
		O = w
		goto c
	}
	if uint64(0-w) <= uint64(n^9223372036854775807) {
		O = w
		goto c
	}
	goto k
aK:
	if 0 < p {
		N = p
		goto l
	}
	w = p
	goto f
aI:
	ds = *(*int64)(unsafe.Add(a, uint32(k)))
	p = ds
	goto j
aJ:
	ak = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(ak, float64(-9.223372036854775e+18)) != 0 {
		goto aL
	}
	if base.F64_gt(ak, float64(9.223372036854775e+18)) != 0 {
		N = 9223372036854775807
		goto l
	}
	p = base.I64_trunc_sat_f64_s(ak)
	goto j
aM:
	bp = base.I64_rem_s(P, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(P - bp)
	al = base.F64_convert_i64_s(bp)
	goto aN
aH:
	if t&36 != 0 {
		goto aO
	}
	if t&8 != 0 {
		goto aP
	}
	bq = 0
	if t&18 == 0 {
		x = bq
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c1 == 0 {
		x = bq
		goto g
	}
	c2 = m.G0
	a1 = 16
	u = c2 - a1
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	m.StepsLeft = e - 1
	c6 = Fn2496(m, c3, u+8, c4, c5)
	a = m.M
	e = m.StepsLeft
	dv = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + a1
	Q = dv
m:
	if Q == int64(-9223372036854775807-1) {
		goto n
	}
	x = Q
g:
	R = 0 - x
	c7 = m.G0
	d = c7 - 32
	if uint64(R-4503599627370496) <= 18437736874454810624 {
		goto aQ
	}
	ar = base.F64_convert_i64_s(R)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ar
	as = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = as
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(as, ar)
	a8 = base.F64_gt(base.F64_abs(as), base.F64_abs(ar))
	if a8 != 0 {
		goto aR
	}
	a9 = d + 24
aS:
	dJ = *(*float64)(unsafe.Add(a, uint32(a9)))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a8 != 0 {
		goto aT
	}
	ba = d + 16
aU:
	dL = *(*float64)(unsafe.Add(a, uint32(ba)))
	dM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dK, base.F64_add(dL, base.F64_sub(dJ, dM)))
	dN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dN
aV:
	bs = x
aW:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if c8 == 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bt = dw - bs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	d3 = *(*float64)(unsafe.Add(a, uint32(b)))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(base.F64_add(d3, d4), base.F64_convert_i64_s(bt)), float64(5.421010862427522e-20))), float64(0.5)) == 0 {
		goto a
	}
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(c9)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4890909195324358640
	at = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = at
	bv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(at, bv)
	bb = base.F64_gt(base.F64_abs(at), base.F64_abs(bv))
	if bb != 0 {
		goto aX
	}
	bc = c + 24
aY:
	dO = *(*float64)(unsafe.Add(a, uint32(bc)))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bb != 0 {
		goto aZ
	}
	bd = c + 16
a0:
	dQ = *(*float64)(unsafe.Add(a, uint32(bd)))
	dR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dP, base.F64_add(dQ, base.F64_sub(dO, dR)))
	dS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4670232263827390464
	au = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = au
	bw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(au, bw)
	be = base.F64_gt(base.F64_abs(au), base.F64_abs(bw))
	if be != 0 {
		goto a1
	}
	bf = c + 24
a2:
	dT = *(*float64)(unsafe.Add(a, uint32(bf)))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if be != 0 {
		goto a3
	}
	bg = c + 16
a4:
	dV = *(*float64)(unsafe.Add(a, uint32(bg)))
	dW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dU, base.F64_add(dV, base.F64_sub(dT, dW)))
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dX
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	av = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = av
	bx = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(av, bx)
	bh = base.F64_gt(base.F64_abs(av), base.F64_abs(bx))
	if bh != 0 {
		goto a5
	}
	bi = c + 24
a6:
	dY = *(*float64)(unsafe.Add(a, uint32(bi)))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bh != 0 {
		goto a7
	}
	bj = c + 16
a8:
	d0 = *(*float64)(unsafe.Add(a, uint32(bj)))
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dZ, base.F64_add(d0, base.F64_sub(dY, d1)))
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = d2
	bs = int64(-9223372036854775807 - 1)
	goto aW
aO:
	du = *(*int64)(unsafe.Add(a, uint32(g)))
	Q = du
	goto m
aP:
	am = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(am, float64(-9.223372036854775e+18)) != 0 {
		goto n
	}
	if base.F64_gt(am, float64(9.223372036854775e+18)) != 0 {
		x = 9223372036854775807
		goto g
	}
	Q = base.I64_trunc_sat_f64_s(am)
	goto m
aQ:
	br = base.I64_rem_s(R, int64(16384))
	an = base.F64_convert_i64_s(R - br)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ao, an)
	a2 = base.F64_gt(base.F64_abs(ao), base.F64_abs(an))
	if a2 != 0 {
		goto a9
	}
	a3 = d + 24
ba:
	dz = *(*float64)(unsafe.Add(a, uint32(a3)))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a2 != 0 {
		goto bb
	}
	a4 = d + 16
bc:
	dB = *(*float64)(unsafe.Add(a, uint32(a4)))
	dC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dA, base.F64_add(dB, base.F64_sub(dz, dC)))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dD
	ap = base.F64_convert_i64_s(br)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	aq = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(aq, ap)
	a5 = base.F64_gt(base.F64_abs(aq), base.F64_abs(ap))
	if a5 != 0 {
		goto bd
	}
	a6 = d + 24
be:
	dE = *(*float64)(unsafe.Add(a, uint32(a6)))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a5 != 0 {
		goto bf
	}
	a7 = d + 16
bg:
	dG = *(*float64)(unsafe.Add(a, uint32(a7)))
	dH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dF, base.F64_add(dG, base.F64_sub(dE, dH)))
	dI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dI
	goto aV
a9:
	a3 = d + 16
	goto ba
bb:
	a4 = d + 24
	goto bc
bd:
	a6 = d + 16
	goto be
bf:
	a7 = d + 24
	goto bg
aR:
	a9 = d + 16
	goto aS
aT:
	ba = d + 24
	goto aU
aX:
	bc = c + 16
	goto aY
aZ:
	bd = c + 24
	goto a0
a1:
	bf = c + 16
	goto a2
a3:
	bg = c + 24
	goto a4
a5:
	bi = c + 16
	goto a6
a7:
	bj = c + 24
	goto a8
L:
	if ab == 0 {
		goto bh
	}
	if J&36 != 0 {
		goto bi
	}
	if J&18 == 0 {
		S = float64(0)
		goto d
	}
	goto M
bh:
	d5 = *(*float64)(unsafe.Add(a, uint32(v)))
	S = d5
	goto d
bi:
	dx = *(*int64)(unsafe.Add(a, uint32(v)))
	S = base.F64_convert_i64_s(dx)
	goto d
N:
	m.StepsLeft = e - 1
	d6 = Fn2295(m, v)
	a = m.M
	e = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		ac = b
		ad = J
		ae = v
		az = aw
		aj = L
		af = ab
		ag = 2
		goto e
	}
	by = d6
	goto O
P:
	ax = base.F64_neg(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ay
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(ay, ax)
	bk = base.F64_gt(base.F64_abs(ay), base.F64_abs(ax))
	if bk != 0 {
		goto bj
	}
	bl = c + 24
bk:
	d7 = *(*float64)(unsafe.Add(a, uint32(bl)))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bk != 0 {
		goto bl
	}
	bm = c + 16
bm:
	d9 = *(*float64)(unsafe.Add(a, uint32(bm)))
	ea = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d8, base.F64_add(d9, base.F64_sub(d7, ea)))
	eb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eb
	goto a
bj:
	bl = c + 16
	goto bk
bl:
	bm = c + 24
	goto bm
Q:
	m.G0 = c + 32
	goto R
}
func Fn3564(m *base.Module, l0 int32, l1 int32) {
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
	dx = Fn2502(m, d, av)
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
	dE = Fn2913(m, d, ax)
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
	dJ = Fn2502(m, d, ak)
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
	dQ = Fn2502(m, d, al)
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
	d2 = Fn2502(m, d, am)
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
	ec = Fn2502(m, d, an)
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
	ek = Fn2502(m, d, ao)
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
	ep = Fn2502(m, d, ap)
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
	ez = Fn2913(m, d, aS)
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
	eJ = Fn2502(m, d, at)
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
	eT = Fn2502(m, d, a0)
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
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	c6 = Fn2351(m, ar, 25365193, -1, bR, -1)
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
	eY = Fn2294(m, d)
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
	e0 = Fn2294(m, d)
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
	e2 = Fn2294(m, d)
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
	e4 = Fn2294(m, d)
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
	dl = Fn2296(m, D, bc)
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
	ds = Fn2296(m, K, b0)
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
	Fn2436(m, H, 25404829, -1, b3, 0)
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
	dJ = Fn3920(m, g, e, i, aB)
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
	dX = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, aG, aH, aI, aJ, aK, 1571)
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
	ea = Fn2308(m, 25200532, aO)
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
	em = Fn2308(m, 25200532, c)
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
	Fn2436(m, H, aX, cy, cz, cy)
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
	ev = *(*int32)(unsafe.Add(a, _consts[31]))
	aZ = base.B2i32(ev == 0)
	W = bx
	goto aP
aQ:
	if aZ != 0 {
		cD = aZ
		bz = U
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, _consts[32]))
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
	eC = 28484984
	eD = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = eD - by
	eE = 28485020
	eF = *(*int32)(unsafe.Add(a, _consts[34]))
	cB = eF - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = cB
	cC = cB
	goto aV
aX:
	eH = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn3922(m, H, ap)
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
func Fn3834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, el, em, en, eo, ep, k, eq, er, es, et, eu, ev, ew, ex, ey int32
	var e, b, f, b4, b5, b6, Q, R, b7, ez, eA, eB, eC, eD, eE, eF int32
	var y, eG, eH, b8, eI, eJ, ao, S, V, n, eK, eL, eM, aZ, a0, eN int32
	var b9, eO, eP, eQ, a1, ca, cb, cc, a2, cd, ce, ap, eR, a3, cf, aq int32
	var cg, a4, ar, as, eS, ch, eT, eU, eV, a5, a6, ci, cj, W, h, z int32
	var D, eW, eX, eY, eZ, o, p, a7, ck, cl, cm, a8, cn, X, co, at int32
	var cp, a9, cq, cr, ba, au, cs, ct, cu, cv, cw, cx, e0, cy, q, e1 int32
	var av, e2, r, e3, e4, e5, cz, cA, cB, bb, cC, e6, cD, bc, e7, e8 int32
	var e9, aw, cE, bd, cF, cG, cH, fa, fb, be, bf, bg, cI, cJ, fc, Y int32
	var fd, Z, fe, cK, ff, cL, bh, fg, g, cM, bi, cN, cO, cP, cQ, s int32
	var bj, cR, cS, cT, bk, cU, aa, cV, ax, cW, bl, cX, cY, bm, ay, cZ int32
	var c0, c1, c2, c3, fh, c4, fi, az, aA, c5, c6, i, bn, bo, fj, c7 int32
	var aB, c8, c9, t, bp, da, db, dc, bq, dd, ab, de, aC, df, br, dg int32
	var dh, bs, aD, di, dj, dk, dl, dm, dn, fk, do, u, fl, ac, aE, aF int32
	var dp, bt, dq, dr, ds, bu, bv, aG, bw, bx, fm, fn, fo, dt, du, by int32
	var bz, bA, fp, aH, fq, d, ad, ae, E, fr, fs, dv, dw, ft, fu, fv int32
	var af, A, dx, bB, dy, fw, fx, dz, fy, dA, fz, fA, dB, ag, dC, dD int32
	var bC, dE, dF, bD, fB, bE, dG, bF, aI, B, F, ah, fC, fD, dH, fE int32
	var fF, ai, aj, fG, dI, fH, fI, fJ, bG, fK, dJ, bH, fL, fM, fN, aJ int32
	var fO, fP, dK, bI, bJ, fQ, fR, aK, bK, aL, ak, aM, fS, dL, aN, al int32
	var fT, fU, aO, fV, fW, aP, fX, fY, fZ, bL, f0, f1, dM, f2, f3, dN int32
	var dO, dP, dQ, bM, f4, f5, aQ, f6, f7, dR, dS, f8, aR, bN, bO, f9 int32
	var bP, bQ, j, ga, v, bR, dT, dU, dV, bS, dW, am, dX, aS, dY, bT int32
	var dZ, d0, bU, aT, d1, d2, d3, d4, d5, d6, gb, d7, w, bV, bW, gc int32
	var gd, aU, ge, x, gf, gg, gh, d8, d9, ea, bX, eb, gi, ec, bY, gj int32
	var gk, gl, aV, ed, bZ, ee, ef, eg, gm, gn, b0, b1, b2, eh, ei, gp int32
	var an, gq, G, H, I, J, K, L, N, O, gr, gs, gt, gu, gv, gw int32
	var l, gx, gy, gz int32
	var gA, T, gB, gC, ej, b3, aW, aX, U, ek, aY, P int64
	_, _, _ = fx, f1, f2
	C = 0
	el = m.G1
	if el == 2 {
		goto t
	}
	e = l0
	b = l1
	f = l2
	b4 = C
	b5 = C
	b6 = C
	Q = C
	R = C
	b7 = C
	T = 0
u:
	ez = m.G1
	if ez == 2 {
		goto v
	}
	y = C
w:
	eG = m.G1
	if eG == 0 {
		goto x
	}
	ao = b4
	S = b5
	V = b6
	n = b7
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	a0 = ao
A:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(y == b9) != 0 {
		goto B
	}
C:
	eP = m.G1
	if eP == 0 {
		goto D
	}
	cb = a0
	cc = S
E:
	a2 = cb
	cd = cc
	ce = V
	ap = Q
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = m.G1
	if eR == 0 {
		goto G
	}
	a4 = a2
	ar = cd
	as = ce
H:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(y == 1) != 0 {
		goto I
	}
J:
	eU = m.G1
	if eU == 0 {
		goto K
	}
	ci = a4
	cj = ap
L:
	W = ci
	h = ar
	z = as
	D = cj
g:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	Z = W
N:
	fe = m.G1
	if Z != 0 {
		goto O
	}
	cK = 1
P:
	if cK == 0 {
		aK = Z
		bK = h
		aL = z
		ak = D
		aM = R
		aY = T
		goto m
	}
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	bu = Z
	bv = h
	aG = z
	bw = D
	bx = R
	b3 = T
R:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(y == 2) != 0 {
		goto S
	}
T:
	fo = m.G1
	if fo == 0 {
		bV = e
		bW = f
		goto U
	}
	dt = bu
	du = bv
	by = aG
	bz = bw
	bA = bx
	aW = b3
V:
	fp = m.G1
	if fp == 0 {
		goto W
	}
	bF = dt
	aI = du
	B = by
	F = bz
	ah = bA
X:
	fC = m.G1
	if fC == 0 {
		goto Y
	}
	ai = bF
	aj = aI
	U = aW
Z:
	fG = m.G1
	if ai != 0 {
		goto aa
	}
	dI = 1
ab:
	if dI != 0 {
		goto ac
	}
	bH = ai
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(y == 4) != 0 {
		goto ae
	}
	aJ = aj
af:
	fO = m.G1
	if fO != 0 {
		goto ag
	}
	if aJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(U)
	fP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dK = fP
ah:
	bI = aJ
	ek = U
	bJ = dK
ai:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	aK = bJ
	bK = bI
	aL = B
	ak = F
	aM = ah
	aY = ek
m:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	aN = e
	al = bK
al:
	fT = m.G1
	if fT == 0 {
		goto am
	}
	aO = aN
an:
	fV = m.G1
	if fV == 0 {
		goto ao
	}
	aP = aO
ap:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(y == 5) != 0 {
		goto aq
	}
	bL = aP
ar:
	f0 = m.G1
	if f0 == 0 {
		goto as
	}
	dO = bL
	dP = f
at:
	dQ = dO
	bM = dP
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	aQ = dQ
aw:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(y == 6) != 0 {
		goto ax
	}
ay:
	dR = aQ
	dS = bM
az:
	f8 = m.G1
	if f8 == 0 {
		goto aA
	}
	aR = dR
	bN = dS
	bO = ak
n:
	f9 = m.G1
	if f9 == 0 {
		goto aB
	}
aC:
	bP = aR
	bQ = bN
	j = bO
o:
	ga = m.G1
	if ga == 0 {
		goto aD
	}
aE:
	bV = bP
	bW = bQ
U:
	gc = m.G1
	if gc == 0 {
		goto aF
	}
e:
	gq = m.G1
	if gq == 0 {
		goto aG
	}
aH:
	m.StepsLeft = c
	return
t:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 44
	ep = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	er = *(*int32)(unsafe.Add(a, uint32(k)+8))
	es = *(*int32)(unsafe.Add(a, uint32(k)+12))
	et = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(k)+32))
	gA = *(*int64)(unsafe.Add(a, uint32(k)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = eq
	b = ey
	f = er
	b4 = es
	b5 = et
	b6 = eu
	Q = ev
	R = ew
	b7 = ex
	T = gA
	goto u
f:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = O
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = P
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 44
	m.StepsLeft = c
	return
v:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	y = eF
	goto w
x:
	eH = m.G0
	b8 = eH - 16
	m.G0 = b8
	eI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = base.B2i32(eJ == 0)
	S = eI
	V = 1
	n = b8
	goto y
z:
	if ao != 0 {
		W = ao
		h = S
		z = V
		D = Q
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	aZ = base.B2i32(eM <= S)
	if aZ != 0 {
		a0 = aZ
		goto A
	}
	W = aZ
	h = S
	z = 0
	D = Q
	goto g
B:
	m.StepsLeft = c - 1
	Fn3813(m, e, b)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		G = e
		H = f
		I = a0
		J = S
		K = V
		L = Q
		N = R
		P = T
		O = 0
		goto f
	}
	goto C
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eQ != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca != 0 {
		cb = a1
		cc = ca
		goto E
	}
	W = a1
	h = 4
	z = V
	D = Q
	goto g
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	cf = base.B2i32(a3 < 5)
	aq = 4
	cg = base.B2i32(aq < a3)
	if aq < a3 {
		W = cg
		h = aq
		z = cf
		D = ap
		goto g
	}
	a4 = cg
	ar = aq
	as = cf
	goto H
I:
	m.StepsLeft = c - 1
	Fn3813(m, e, b)
	a = m.M
	c = m.StepsLeft
	ch = 1
	eT = m.G1
	if eT == ch {
		G = e
		H = f
		I = a4
		J = ar
		K = as
		L = ap
		N = R
		P = T
		O = ch
		goto f
	}
	goto J
K:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eV != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a5 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 != 0 {
		a2 = a5
		cd = ar
		ce = as
		ap = a6
		goto F
	}
	ci = a5
	cj = a6
	goto L
M:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if !(h < eX) {
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		Z = fd & 1
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	o = h + eZ
	p = n + 8
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= a7 {
		goto aI
	}
	ck = 255
	cl = a7 & ck
	cm = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	a8 = cm & ck
	if 0 <= cm {
		goto aJ
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	X = (cn&127 | cl<<14) & 2080895
	if 0 <= cn {
		goto aK
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	at = (a8<<14 | co&127) & 2080895
	if 0 <= co {
		goto aL
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	a9 = cp | X<<14
	cq = base.I32_extend8_s(cp)
	if 0 <= cq {
		goto aM
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	ba = cr&255 | at<<14
	au = at | X<<7
	if 0 <= cr {
		goto aN
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	ct = cs&255 | a9<<14
	if 0 <= cs {
		goto aO
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cw = cv&255 | ba<<14
	cx = ct & 2080895
	if 0 <= cv {
		goto aP
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	cy = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw<<8&532709120|(e0|cx<<(uint(cy)%32))) | base.I64_extend_i32_u(int32(uint32(cq)>>3)&cy|au<<4)<<32
	q = 9
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(q + h)
	gB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	gC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gB + gC
	e1 = m.G0
	av = e1 - 16
	m.G0 = av
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if e2 == 0 {
		goto aQ
	}
aR:
	m.G0 = av + 16
	goto e
aI:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a7) & 255
	q = 1
	goto a
aJ:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cl<<7&16256 | a8)
	q = 2
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(X | a8<<7&16256)
	q = 3
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(at | X<<7)
	q = 4
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a9|at<<7) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	q = 5
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ba|a9<<7&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>18))<<32
	q = 6
	goto a
aO:
	cu = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ct&-266354561|ba<<(uint(cu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>11))<<32
	q = cu
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw&-266354561|cx<<7) | base.I64_extend_i32_u(int32(uint32(au)>>4))<<32
	q = 8
	goto a
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+68))
	if e4 == 1 {
		goto aS
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	aw = e9 + r
	cE = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bd = cE & 255
	if 0 <= cE {
		goto aT
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	cG = cF & 255
	if 0 <= cF {
		goto aU
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	if 0 <= cH {
		goto aV
	}
	m.StepsLeft = c - 1
	fa = Fn3814(m, aw, av+8)
	a = m.M
	c = m.StepsLeft
	fb = *(*int32)(unsafe.Add(a, uint32(av)+8))
	be = fa
	bf = fb & 2147483647
p:
	bg = bf
	cI = be + r
aW:
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(bg) >> (uint(cJ) % 32))
	fc = bg & cJ
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(fc)
	Y = cI
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(Y)
	goto aR
aS:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if cz < cB {
		goto aX
	}
	bb = cB
aY:
	if bb <= r {
		goto aZ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cA)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+r))))
	if e6 != 0 {
		goto a0
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(cD)
	bc = r + cD
	if bb <= bc {
		goto q
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+cC))))
	if e7 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	Y = r + 2
	goto h
aX:
	bb = cz
	goto aY
aZ:
	Y = r
	goto h
a0:
	Y = r
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Y = bc
	goto h
aT:
	bg = bd
	cI = r + 1
	goto aW
aU:
	be = 2
	bf = bd<<7&16256 | cG
	goto p
aV:
	be = 3
	bf = cG<<7&16256 | bd<<14&2080768 | cH
	goto p
O:
	cK = fe
	goto P
Q:
	if z != 0 {
		dt = Z
		du = h
		by = z
		bz = D
		bA = R
		aW = T
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cL)))
	fg = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	g = bh + fg
	cM = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bi = cM & 255
	if 0 <= cM {
		az = bi
		aA = g
		goto k
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	cO = cN & 255
	if 0 <= cN {
		goto a1
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= cP {
		goto a2
	}
	s = n + 8
	bj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= bj {
		goto a3
	}
	cR = 255
	cS = bj & cR
	cT = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	bk = cT & cR
	if 0 <= cT {
		goto a4
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aa = (cU&127 | cS<<14) & 2080895
	if 0 <= cU {
		goto a5
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ax = (bk<<14 | cV&127) & 2080895
	if 0 <= cV {
		goto a6
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bl = cW | aa<<14
	cX = base.I32_extend8_s(cW)
	if 0 <= cX {
		goto a7
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bm = cY&255 | ax<<14
	ay = ax | aa<<7
	if 0 <= cY {
		goto a8
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	c0 = cZ&255 | bl<<14
	if 0 <= cZ {
		goto a9
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	c2 = c1&255 | bm<<14
	c3 = c0 & 2080895
	if 0 <= c1 {
		goto ba
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	c4 = 15
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2<<8&532709120|(fh|c3<<(uint(c4)%32))) | base.I64_extend_i32_u(int32(uint32(cX)>>3)&c4|ay<<4)<<32
b:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = fi & 2147483647
	aA = g
k:
	c5 = 0
	c6 = base.B2i32(az == h)
	if c6 == c5 {
		goto bb
	}
	dp = c6
	bt = h
	dq = c5
	dr = aA
	ds = bh
bc:
	ej = base.I64_extend_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	bu = dp
	bv = bt
	aG = dq
	bw = dr
	bx = ds
	b3 = ej
	goto R
a1:
	az = cO | bi<<7&16256
	aA = g
	goto k
a2:
	cQ = cO << 7 & 16256
	az = cP | (cQ | bi<<14&2080768)
	aA = cQ
	goto k
a3:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bj) & 255
	goto b
a4:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cS<<7&16256 | bk)
	goto b
a5:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aa | bk<<7&16256)
	goto b
a6:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(ax | aa<<7)
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bl|ax<<7) | base.I64_extend_i32_u(int32(uint32(aa)>>18))<<32
	goto b
a8:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bm|bl<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	goto b
a9:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c0&-266354561|bm<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>11))<<32
	goto b
ba:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2&-266354561|c3<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>4))<<32
	goto b
bb:
	i = h + bh
	bn = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bo = bn & 255
	fj = base.B2i32(0 <= bn)
	if 0 <= bn {
		ac = 1
		aE = bo
		aF = fj
		goto l
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	aB = c7 & 255
	if 0 <= c7 {
		goto bd
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= c8 {
		goto be
	}
	t = n + 8
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= bp {
		goto bf
	}
	da = 255
	db = bp & da
	dc = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bq = dc & da
	if 0 <= dc {
		goto bg
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	ab = (dd&127 | db<<14) & 2080895
	if 0 <= dd {
		goto bh
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aC = (bq<<14 | de&127) & 2080895
	if 0 <= de {
		goto bi
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	br = df | ab<<14
	dg = base.I32_extend8_s(df)
	if 0 <= dg {
		goto bj
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	bs = dh&255 | aC<<14
	aD = aC | ab<<7
	if 0 <= dh {
		goto bk
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	dj = di&255 | br<<14
	if 0 <= di {
		goto bl
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	dm = dl&255 | bs<<14
	dn = dj & 2080895
	if 0 <= dl {
		goto bm
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	do = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm<<8&532709120|(fk|dn<<(uint(do)%32))) | base.I64_extend_i32_u(int32(uint32(dg)>>3)&do|aD<<4)<<32
	u = 9
c:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = u
	aE = fl & 2147483647
	aF = aB
l:
	dp = ac
	bt = ac + h
	dq = aE
	dr = aF
	ds = i
	goto bc
bd:
	ac = 2
	aE = aB | bo<<7&16256
	aF = aB
	goto l
be:
	c9 = aB << 7 & 16256
	ac = 3
	aE = c9 | bo<<14&2080768 | c8
	aF = c9
	goto l
bf:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bp) & 255
	u = 1
	goto c
bg:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(db<<7&16256 | bq)
	u = 2
	goto c
bh:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ab | bq<<7&16256)
	u = 3
	goto c
bi:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aC | ab<<7)
	u = 4
	goto c
bj:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(br|aC<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	u = 5
	goto c
bk:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bs|br<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
	u = 6
	goto c
bl:
	dk = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dj&-266354561|bs<<(uint(dk)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>11))<<32
	u = dk
	goto c
bm:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm&-266354561|dn<<7) | base.I64_extend_i32_u(int32(uint32(aD)>>4))<<32
	u = 8
	goto c
S:
	m.StepsLeft = c - 1
	Fn3836(m, e, b, aG)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		G = e
		H = f
		I = bu
		J = bv
		K = aG
		L = bw
		N = bx
		P = b3
		O = 2
		goto f
	}
	goto T
W:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	d = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = d
	if d == 0 {
		aK = aH
		bK = d
		aL = by
		ak = bz
		aM = bA
		aY = aW
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae == 0 {
		goto bn
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fr == 1 {
		goto bo
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	af = E + (ae ^ -1)
	A = fv + af<<1
	if A <= 127 {
		goto bp
	}
	if 16384 <= uint32(A) {
		goto bq
	}
	if af != 0 {
		goto br
	}
bs:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dA = d + fy
	fz = A & 127
	*(*uint8)(unsafe.Add(a, uint32(dA)+1)) = uint8(fz)
	fA = int32(uint32(A)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(fA)
	dB = 2
bt:
	ag = E + dB - 1
i:
	dC = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
bn:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dE = 40
	dF = d + dE
	bD = dF + ad
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	fB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = fB - ad - dE
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	if ad == dD {
		bP = e
		bQ = f
		j = bD
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = base.B2i32(uint32(dG) < uint32(ad))
	aI = dG
	B = ad
	F = bD
	ah = dF
	goto X
bo:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if fs == 0 {
		ag = E
		goto i
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(E+d))) = uint8(dv)
	dw = E + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ft != dv {
		fu = 0
		*(*uint8)(unsafe.Add(a, uint32(dw+d))) = uint8(fu)
		ag = E + 2
		goto i
	}
	ag = dw
	goto i
bp:
	*(*uint8)(unsafe.Add(a, uint32(ae+d))) = uint8(A)
	ag = E
	goto i
bq:
	if uint32(A) < 268435456 {
		goto bu
	}
	dx = 5
bv:
	if uint32(A) < 2097152 {
		goto bw
	}
	bB = dx
bx:
	if af != 0 {
		goto by
	}
bz:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	fx = Fn3781(m, d+fw, base.I64_extend_i32_u(A))
	a = m.M
	c = m.StepsLeft
	dB = bB
	goto bt
bu:
	dx = 4
	goto bv
bw:
	bB = 3
	goto bx
by:
	dy = ae + d
	base.MemoryCopy(m, dy+bB, dy+1, af)
	goto bz
br:
	dz = ae + d
	base.MemoryCopy(m, dz+2, dz+1, af)
	goto bs
Y:
	if bF == 0 {
		goto bA
	}
	if aI != 0 {
		goto bB
	}
	dH = 64
bC:
	aX = base.I64_extend_i32_s(dH)
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aX) < uint64(base.I64_extend_i32_u(B)) {
		aX = aX << 1
		goto bD
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fF = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = fF
	aj = fE
	U = aX
	goto Z
bA:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bI = fD
	ek = aW
	bJ = 0
	goto ai
bB:
	dH = aI
	goto bC
aa:
	dI = fG
	goto ab
ac:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(y == 3) != 0 {
		goto bE
	}
	bG = ai
bF:
	fK = m.G1
	if bG != 0 {
		goto bG
	}
	dJ = 1
bH:
	if dJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	bH = bG
	goto ad
bE:
	m.StepsLeft = c - 1
	fI = Fn2281(m)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		G = e
		H = f
		I = ai
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 3
		goto f
	}
	bG = fI
	goto bF
bG:
	dJ = fK
	goto bH
ae:
	m.StepsLeft = c - 1
	fM = Fn2290(m, aj, U)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		G = e
		H = f
		I = bH
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 4
		goto f
	}
	aJ = fM
	goto af
ag:
	dK = bH
	goto ah
aj:
	if B != 0 {
		goto bI
	}
bJ:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + fR
	bP = e
	bQ = f
	j = F
	goto o
bI:
	base.MemoryCopy(m, bJ+bI, ah, B)
	goto bJ
ak:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = base.B2i32(dL == 0)
	al = dL
	goto al
am:
	if aN != 0 {
		dR = aN
		dS = f
		goto az
	}
	fU = *(*int32)(unsafe.Add(a, _consts[31]))
	aO = base.B2i32(fU == 0)
	goto an
ao:
	if aO != 0 {
		dQ = aO
		bM = f
		goto au
	}
	fW = *(*int32)(unsafe.Add(a, _consts[32]))
	aP = fW
	goto ap
aq:
	m.StepsLeft = c - 1
	fY = m.T0[aP].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		G = aP
		H = f
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 5
		goto f
	}
	bL = fY
	goto ar
as:
	f1 = 28484984
	dM = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = dM - bL
	f2 = 28485020
	f3 = *(*int32)(unsafe.Add(a, _consts[34]))
	dN = f3 - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = dN
	dO = dN
	dP = dM
	goto at
av:
	f5 = *(*int32)(unsafe.Add(a, _consts[35]))
	aQ = f5
	goto aw
ax:
	m.StepsLeft = c - 1
	m.T0[aQ].(func(*base.Module, int32))(m, al)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		G = aQ
		H = bM
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 6
		goto f
	}
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(aR)+44)) = 7
	goto aC
aD:
	v = b + 88
	bR = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bR {
		goto bK
	}
	dT = 255
	dU = bR & dT
	dV = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bS = dV & dT
	if 0 <= dV {
		goto bL
	}
	dW = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	am = (dW&127 | dU<<14) & 2080895
	if 0 <= dW {
		goto bM
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	aS = (bS<<14 | dX&127) & 2080895
	if 0 <= dX {
		goto bN
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bT = dY | am<<14
	dZ = base.I32_extend8_s(dY)
	if 0 <= dZ {
		goto bO
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	bU = d0&255 | aS<<14
	aT = aS | am<<7
	if 0 <= d0 {
		goto bP
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	d2 = d1&255 | bT<<14
	if 0 <= d1 {
		goto bQ
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	d5 = d4&255 | bU<<14
	d6 = d2 & 2080895
	if 0 <= d4 {
		goto bR
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d7 = 15
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5<<8&532709120|(gb|d6<<(uint(d7)%32))) | base.I64_extend_i32_u(int32(uint32(dZ)>>3)&d7|aT<<4)<<32
	w = 9
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(w)
	goto aE
bK:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bR) & 255
	w = 1
	goto d
bL:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(dU<<7&16256 | bS)
	w = 2
	goto d
bM:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(am | bS<<7&16256)
	w = 3
	goto d
bN:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(aS | am<<7)
	w = 4
	goto d
bO:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bT|aS<<7) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	w = 5
	goto d
bP:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bU|bT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>18))<<32
	w = 6
	goto d
bQ:
	d3 = 7
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d2&-266354561|bU<<(uint(d3)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>11))<<32
	w = d3
	goto d
bR:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5&-266354561|d6<<7) | base.I64_extend_i32_u(int32(uint32(aT)>>4))<<32
	w = 8
	goto d
aF:
	if bW != 0 {
		goto bS
	}
bT:
	gd = m.G0
	aU = gd - 16
	m.G0 = aU
	ge = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	if ge == 0 {
		goto bU
	}
bV:
	m.G0 = aU + 16
	goto e
bS:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1
	goto bT
bU:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(bV)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+68))
	if gg == 1 {
		goto bW
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aV = gl + x
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bZ = ed & 255
	if 0 <= ed {
		goto bX
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(aV)+1)))
	ef = ee & 255
	if 0 <= ee {
		goto bY
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aV)+2)))
	if 0 <= eg {
		goto bZ
	}
	m.StepsLeft = c - 1
	gm = Fn3814(m, aV, aU+8)
	a = m.M
	c = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	b0 = gm
	b1 = gn & 2147483647
r:
	b2 = b1
	eh = b0 + x
b0:
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(b2) >> (uint(ei) % 32))
	gp = b2 & ei
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gp)
	an = eh
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(an)
	goto bV
bW:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if d8 < ea {
		goto b1
	}
	bX = ea
b2:
	if bX <= x {
		goto b3
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d9)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(eb+x))))
	if gi != 0 {
		goto b4
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ec)
	bY = x + ec
	if bX <= bY {
		goto s
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bY+eb))))
	if gj != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	an = x + 2
	goto j
b1:
	bX = d8
	goto b2
b3:
	an = x
	goto j
b4:
	an = x
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	an = bY
	goto j
bX:
	b2 = bZ
	eh = x + 1
	goto b0
bY:
	b0 = 2
	b1 = bZ<<7&16256 | ef
	goto r
bZ:
	b0 = 3
	b1 = ef<<7&16256 | bZ<<14&2080768 | eg
	goto r
aG:
	m.G0 = n + 16
	goto aH
}
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
	I = b8
	c = aR
	goto n
o:
	aS = b9
	goto p
q:
	m.StepsLeft = b - 1
	cb = Fn2281(m)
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
	cg = *(*int32)(unsafe.Add(a, _consts[31]))
	P = base.B2i32(cg == 0)
	goto u
v:
	if P != 0 {
		aX = P
		T = H
		ak = C
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, _consts[36]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(cn) <= 127 {
		goto ae
	}
af:
	bI = *(*int64)(unsafe.Add(a, _consts[38]))
	if bI <= 0 {
		goto d
	}
	bJ = base.I64_extend_i32_s(D)
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[33])))
	if bI-bJ <= bK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
d:
	co = *(*int32)(unsafe.Add(a, _consts[40]))
	R = co
	goto A
ae:
	*(*int32)(unsafe.Add(a, _consts[37])) = 128
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
	bL = *(*int64)(unsafe.Add(a, _consts[41]))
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
		ct = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cy = 28484984
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	aj = ai + ah
	*(*int32)(unsafe.Add(a, _consts[33])) = aj
	cz = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(cz) < uint32(aj) {
		goto ah
	}
ai:
	cA = 28485020
	cB = *(*int32)(unsafe.Add(a, _consts[34]))
	E = cB + 1
	*(*int32)(unsafe.Add(a, _consts[34])) = E
	aV = *(*int32)(unsafe.Add(a, _consts[43]))
	aW = base.B2i32(uint32(E) <= uint32(aV))
	if uint32(E) <= uint32(aV) {
		V = aW
		W = E
		X = ai
		f = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = E
	V = aW
	W = E
	X = ai
	f = r
	goto c
ah:
	*(*int32)(unsafe.Add(a, _consts[42])) = aj
	goto ai
J:
	cD = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cW = *(*int32)(unsafe.Add(a, _consts[31]))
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
	cY = *(*int32)(unsafe.Add(a, _consts[32]))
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
	c3 = 28484984
	c4 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = c4 - aN
	c5 = 28485020
	c6 = *(*int32)(unsafe.Add(a, _consts[34]))
	bE = c6 - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = bE
	bF = bE
	goto V
X:
	c8 = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int64) {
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
	Fn3779(m, h, aa, ap, aP)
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
		e1 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	e4 = Fn2281(m)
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
	e9 = Fn2290(m, ah, aG)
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
	fn = *(*int32)(unsafe.Add(a, _consts[27]))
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
	fr = Fn2281(m)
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
	fv = Fn2290(m, aj, ab)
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
	Fn3723(m, g, ad, aI)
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
	Fn3723(m, g, ad, af)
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
	Fn3723(m, am, an, aM)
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
	Fn3723(m, am, an, aL)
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
	Fn3723(m, aF, br, bG)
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
func Fn3987(m *base.Module) {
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
	a9 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a9
	cJ = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	*(*uint8)(unsafe.Add(a, uint32(cJ+260))) = uint8(cH)
	m.G0 = an + a8
	goto A
B:
	m.StepsLeft = b - 1
	cL = Fn10011(m, 25299076, 4)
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
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c5 = Fn10797(m, A, ao, ap, bd, ap)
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
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dB = Fn10776(m, B, ar, as, bl, as)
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
	dP = Fn10011(m, 25217610, 6)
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
	d7 = Fn10776(m, D, at, br, au, au)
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
	em = Fn10011(m, 25299076, 4)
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
	ep = Fn4443(m, k, q)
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
	es = Fn10011(m, 25217610, 6)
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
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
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
	eN = Fn4438(m, ay, az, H)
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
	Fn11136(m, I)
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
	K = 25299156
	aD = 1938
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
	fk = Fn10012(m, K)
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
	Fn10979(m, aC, aG, aD, aE, 2)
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
	O = 25299140
	aI = 1939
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
	fQ = Fn10012(m, O)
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
	Fn10979(m, aH, aL, aI, aJ, 2)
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
	Q = 25340776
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
	gl = *(*int32)(unsafe.Add(a, _consts[17]))
	aO = gl
	goto ci
cj:
	bO = 0
	m.StepsLeft = b - 1
	gn = Fn9569(m, aO, Q, aN, bO)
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
	Fn10801(m, j, 25327690, t)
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
	R = 25371856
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
	gU = *(*int32)(unsafe.Add(a, _consts[17]))
	aS = gU
	goto cs
ct:
	bV = 0
	m.StepsLeft = b - 1
	gW = Fn9569(m, aS, R, aR, bV)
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
	Fn10801(m, j, 25327718, u)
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
	hc = Fn10011(m, 25196409, 12)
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
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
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
	hx = Fn4438(m, aV, aW, T)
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
	Fn11136(m, U)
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
	*(*int32)(unsafe.Add(a, _consts[44])) = v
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
	Fn4407(m, l, 5045, -1)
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
	Fn5086(m, l, 2)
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
	ip = *(*int32)(unsafe.Add(a, _consts[44]))
	W = ip
	goto av
aw:
	ir = m.G1
	if ir == 2 {
		goto cY
	}
	a0 = W
	X = 25255533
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
	iG = Fn10012(m, X)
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
	Fn10980(m, a0, a2, 7, cd, cd)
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
	iV = *(*int32)(unsafe.Add(a, _consts[44]))
	Y = iV
	goto az
aA:
	iX = m.G1
	if iX == 2 {
		goto c5
	}
	a3 = Y
	Z = 25168277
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
	jc = Fn10012(m, Z)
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
	Fn10980(m, a3, a5, 7, ck, ck)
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
	cp = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[46])) = cp
	a6 = cp
	goto aD
aE:
	m.StepsLeft = b - 1
	js = Fn10011(m, 25248598, 8)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = aa
	goto aH
aI:
	m.StepsLeft = b - 1
	jw = Fn10011(m, 25236774, 10)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = ab
	goto aL
aM:
	m.StepsLeft = b - 1
	jA = Fn10011(m, 25213325, 8)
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
	*(*int32)(unsafe.Add(a, _consts[49])) = ac
	goto aP
aQ:
	m.StepsLeft = b - 1
	jE = Fn10011(m, 25266546, 12)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = ad
	goto aT
aU:
	m.StepsLeft = b - 1
	jI = Fn10011(m, 25189019, 18)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = ae
	goto aX
aY:
	m.StepsLeft = b - 1
	jM = Fn10011(m, 25184009, 10)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = af
	goto a1
a2:
	m.StepsLeft = b - 1
	jQ = Fn10011(m, 25279142, 11)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = ag
	goto a5
a6:
	m.StepsLeft = b - 1
	jU = Fn10011(m, 25177223, 11)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = ah
	goto a9
ba:
	m.StepsLeft = b - 1
	jY = Fn10011(m, 25236785, 15)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = ai
	goto bd
be:
	m.StepsLeft = b - 1
	j2 = Fn10011(m, 25259013, 15)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = aj
	goto bh
bi:
	m.StepsLeft = b - 1
	j6 = Fn10011(m, 25222436, 10)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = cq
	goto bl
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, s, av int32
	var aw, ax, ay, az, aA, cd, ce, cf, cg, ch, ci, cj, aB, ck, N, O int32
	var P, w, Q, aC, cl, x, R, S, cm, aD, aE, aF, aG, l, y, t int32
	var z, T, A, aH, cn, U, V, B, co, aI, aJ, aK, n, o, p, aL int32
	var W, X, aM, aN, Y, aO, aP, aQ, C, i, d, c, e, aR, Z, D int32
	var cp, aS, aT, k, aU, aV, aW, aX, q, r, aY, aa, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, ab, ac, a7, a8, a9, ba, bb, bc, bd, be, cq, ad int32
	var bf, bg, bh, ae, bi, E, u, bj, bk, bl, bm, af, ag, cr, bn, bo int32
	var cs, ct, cu, cv, cw, bp, cx, cy, ah, bq, cz, cA, cB, cC, cD, cE int32
	var cF, br, cG, cH, F, cI, ai, aj, cJ, bs, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, bt, cS, cT, cU, cV, cW, bu, ak, bv, cX, bw, bx, cY, al int32
	var am, by, an, cZ, G, H, ao, bz, f, c0, c1, c2, c3, c4, c5, c6 int32
	var j, c7, c8, c9 int32
	var I, da, db, ap, aq, v, bA, dc, bB, dd, de, bC, J, df, dg, bD int64
	var dh, di, bE, dj, ar, bF, bG, dk, bH, dl, bI, bJ, K, bK, bL, bM int64
	var dm, bN, dn, bO, bP, do, bQ, dp, bR, as, at, bS, au, bT, dq, bU int64
	var bV, dr, bW, bX, L, bY, ds, bZ, b0 int64
	g = 0
	I = 0
	b1 = m.G1
	if b1 == 2 {
		goto h
	}
	s = l4
	av = g
	aw = g
	ax = g
	ap = I
	ay = g
	az = g
	aA = g
	aq = I
i:
	cd = m.G1
	if cd == 2 {
		goto j
	}
	aB = g
k:
	ck = m.G1
	if ck == 0 {
		goto l
	}
	C = av
	i = aw
	d = ax
	c = ay
	e = az
	aR = g
	Z = aA
	D = g
m:
	cp = m.G1
	if cp == 0 {
		goto n
	}
	ag = C
o:
	cr = m.G1
	bn = 0
	if base.B2i32(cr == bn)|base.B2i32(aB == bn) != 0 {
		goto p
	}
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	bu = s
	ak = ag
	at = ap
	bv = Z
	bS = aq
s:
	cX = m.G1
	if cX|bu == 0 {
		an = ak
		L = at
		goto c
	}
	bw = ak
	au = at
	bx = bv
	bT = bS
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	by = bw
	bX = au
v:
	an = by
	L = bX
c:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	bz = an
x:
	f = bz
a:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 44
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	da = *(*int64)(unsafe.Add(a, uint32(h)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	db = *(*int64)(unsafe.Add(a, uint32(h)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = b6
	av = cc
	aw = b7
	ax = b8
	ap = da
	ay = b9
	az = ca
	aA = cb
	aq = db
	goto i
z:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 44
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
	aB = cj
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P != 0 {
		goto A
	}
B:
	aG = 0
	l = aG
	y = O
	t = aG
d:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		n = l
		o = g
		p = z
		goto b
	}
	T = z + N<<2
	A = 0 - N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = T - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cn != 0 {
		goto D
	}
	aK = A + 1
	if aK != 0 {
		T = aH
		A = aK
		goto C
	}
	n = l
	o = 0
	p = z
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto E
	}
	aM = W
	aN = aL
F:
	if uint32(t) <= uint32(o) {
		goto G
	}
	Y = o
	aO = y
	aP = t
	aQ = p
H:
	C = Y
	i = aO
	d = aM
	c = aP
	e = aN
	aR = base.B2i32(1 < uint32(Y))
	Z = p
	D = aQ
	goto m
A:
	w = P
	Q = O + P<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = Q - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cl != 0 {
		goto J
	}
	aF = w - 1
	if aF != 0 {
		w = aF
		Q = aC
		goto I
	}
	goto B
J:
	x = O
	R = w
	S = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if cm != 0 {
		goto L
	}
	aD = 1
	aE = R - aD
	if aE != 0 {
		x = x + 4
		R = aE
		S = S + aD
		goto K
	}
	l = w
	y = Q
	t = 0
	goto d
L:
	l = S
	y = x
	t = R
	goto d
D:
	U = l
	V = 0 - A
	B = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if co != 0 {
		n = U
		o = V
		p = B
		goto b
	}
	aI = 1
	aJ = V - aI
	if aJ != 0 {
		U = U + aI
		V = aJ
		B = B + 4
		goto M
	}
	n = l - A
	o = 0
	p = T
	goto b
E:
	X = n << 2
	if X != 0 {
		goto N
	}
O:
	aM = W + X
	aN = aL - n
	goto F
N:
	base.MemoryFill(m, W, int32(0), X)
	goto O
G:
	Y = t
	aO = p
	aP = o
	aQ = y
	goto H
n:
	if aR == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	f = 0
	goto a
Q:
	ag = k
	goto o
P:
	if C == 0 {
		goto R
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	if k == 1 {
		goto S
	}
	if k&(k-1) == 0 {
		goto T
	}
	if c != 1 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ad = 1
	if e == ad {
		f = ad
		goto a
	}
	bf = e<<2 - 4
	if bf == 0 {
		f = ad
		goto a
	}
	base.MemoryFill(m, d+4, int32(0), bf)
	m.StepsLeft = b
	return 1
R:
	aS = 1
	if e == 0 {
		f = aS
		goto a
	}
	aT = e << 2
	if aT == 0 {
		f = aS
		goto a
	}
	base.MemoryFill(m, d, int32(0), aT)
	m.StepsLeft = b
	return 1
S:
	if 1073741824 <= uint32(c) {
		goto Q
	}
	if c == 0 {
		goto f
	}
	aU = c << 2
	if aU == 0 {
		goto f
	}
	base.MemoryCopy(m, d, i, aU)
f:
	aV = 1
	if c == e {
		f = aV
		goto a
	}
	aW = (e - c) << 2
	if aW == 0 {
		f = aV
		goto a
	}
	base.MemoryFill(m, d+c<<2, int32(0), aW)
	m.StepsLeft = b
	return 1
T:
	if c != 0 {
		goto U
	}
	ba = 0
V:
	bb = d + c<<2
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	bc = 1
	bd = e + (c ^ -1)
	if bd == 0 {
		f = bc
		goto a
	}
	be = bd << 2
	if be == 0 {
		f = bc
		goto a
	}
	base.MemoryFill(m, bb+4, int32(0), be)
	m.StepsLeft = b
	return 1
U:
	aX = c & 3
	v = base.I64_extend_i32_u(31 - base.I32_clz(k))
	if uint32(c) < 4 {
		goto W
	}
	q = d
	r = i
	aY = c & -4
	bA = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bB = dc << (uint(v) % 64)
	dd = bB | bA
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(dd)
	aa = 4
	de = int64(*(*uint32)(unsafe.Add(a, uint32(r+aa))))
	bC = de << (uint(v) % 64)
	J = 32
	df = bC | int64(uint64(bB)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aa))) = uint32(df)
	aZ = 8
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(r+aZ))))
	bD = dg << (uint(v) % 64)
	dh = bD | int64(uint64(bC)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aZ))) = uint32(dh)
	a0 = 12
	di = int64(*(*uint32)(unsafe.Add(a, uint32(r+a0))))
	bE = di << (uint(v) % 64)
	dj = bE | int64(uint64(bD)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+a0))) = uint32(dj)
	a1 = 16
	a2 = q + a1
	a3 = r + a1
	ar = int64(uint64(bE) >> (uint(J) % 64))
	a4 = aY - aa
	if a4 != 0 {
		q = a2
		r = a3
		aY = a4
		bA = ar
		goto X
	}
	if aX == 0 {
		bJ = ar
		goto Y
	}
	a5 = a2
	a6 = a3
	bF = ar
Z:
	ab = a5
	ac = a6
	a7 = aX
	bG = bF
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	bH = dk << (uint(v) % 64)
	dl = bH | bG
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(dl)
	a8 = 4
	bI = int64(uint64(bH) >> 32)
	a9 = a7 - 1
	if a9 != 0 {
		ab = ab + a8
		ac = ac + a8
		a7 = a9
		bG = bI
		goto aa
	}
	bJ = bI
Y:
	ba = base.I32_wrap_i64(bJ)
	goto V
W:
	a5 = d
	a6 = i
	bF = I
	goto Z
e:
	if e == 0 {
		ae = k
		goto g
	}
	bg = e << 2
	if bg != 0 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if bh != 0 {
		ae = bh
		goto g
	}
	m.StepsLeft = b
	return 1
g:
	if c == 0 {
		goto ad
	}
	K = base.I64_extend_i32_u(ae)
	bK = 0
	bi = 0
	if c == 1 {
		bw = ae
		au = bK
		bx = bi
		bT = K
		goto t
	}
	E = i
	bL = bK
	u = d
	bj = bi
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 0
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bN = bL + K*dm
	if bN != bM {
		goto af
	}
	bP = bM
ag:
	do = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	bQ = bP + K*do
	if bQ == 0 {
		goto ah
	}
	bk = u + 4
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(bk))))
	bR = bQ + dp
	*(*uint32)(unsafe.Add(a, uint32(bk))) = uint32(bR)
	as = int64(uint64(bR) >> 32)
ai:
	bl = 8
	bm = E + bl
	af = bj + 2
	if c&-2 != af {
		E = bm
		bL = as
		u = u + bl
		bj = af
		goto ae
	}
	bu = c & 1
	ak = bm
	at = as
	bv = af
	bS = K
	goto s
ab:
	base.MemoryFill(m, d, int32(0), bg)
	goto ac
ad:
	m.StepsLeft = b
	return 1
af:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	bO = bN + dn
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(bO)
	bP = int64(uint64(bO) >> 32)
	goto ag
ah:
	as = 0
	goto ai
p:
	bo = 0
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	ah = 4
	bq = bo
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	br = bo
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	ai = ah
	aj = bq
ao:
	cJ = m.G1
	bs = 0
	if base.B2i32(cJ == bs)|base.B2i32(br == bs) != 0 {
		goto ap
	}
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
as:
	cV = m.G1
	if cV == 1 {
		goto z
	}
	goto q
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(bp)))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ah = cx
	bq = cy
	goto ak
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aj
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto as
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	br = cF
	goto am
an:
	cH = m.G0
	F = cH - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = cI
	aj = F
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5083(m, ai, 25350601, aj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = bx << 2
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(i+al))))
	bU = au + bT*dq
	bV = 0
	if bU == bV {
		an = al
		L = bV
		goto c
	}
	am = al + d
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	bW = bU + dr
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(bW)
	by = am
	bX = int64(uint64(bW) >> 32)
	goto v
w:
	G = 1
	if uint32(e) <= uint32(c) {
		f = G
		goto a
	}
	if L == 0 {
		f = G
		goto a
	}
	H = d + c<<2
	bY = L
	ao = c + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	bZ = bY + ds
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(bZ)
	if uint32(e) <= uint32(ao) {
		f = G
		goto a
	}
	b0 = int64(uint64(bZ) >> 32)
	if b0 != 0 {
		H = H + 4
		bY = b0
		ao = ao + 1
		goto au
	}
	bz = G
	goto x
y:
	m.StepsLeft = b
	return f
}
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c0 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c0 != 0 {
		bC = c0
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	fz = Fn7468(m, o)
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
	fU = Fn11452(m, aJ, bD, bE, bH, bF, bH)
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
	fX = Fn11456(m, aK)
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
	aN = Fn4041(m, af, 0)
	a = m.M
	b = m.StepsLeft
	df = base.B2i32(aN == 2)
	if aN == 2 {
		ah = df
		aQ = aN
		ai = ae
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, _consts[60]))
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
	gf = Fn10011(m, 25247112, 4)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = bI
	goto bB
ac:
	dh = 0
	m.StepsLeft = b - 1
	gj = Fn10899(m, N, aP, dh, dh)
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
	aR = 25384674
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
	gE = *(*int32)(unsafe.Add(a, _consts[17]))
	bL = gE
	goto bH
bI:
	do = 0
	m.StepsLeft = b - 1
	gG = Fn9569(m, bL, aR, bK, do)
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
	hm = Fn4608(m, B)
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
	hp = Fn4615(m, bT)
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
	hu = Fn4653(m, bV, bW, bX, al)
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
	hZ = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	b1 = hZ
	goto ce
cf:
	b2 = 0
	m.StepsLeft = b - 1
	h1 = Fn9538(m, b2, b2, aV, b1)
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
	iA = Fn7683(m, E, 5, 25251004, 3377)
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
	iR = *(*int32)(unsafe.Add(a, _consts[61]))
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
	iU = Fn10011(m, 25226895, 6)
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
	*(*int32)(unsafe.Add(a, _consts[61])) = cb
	goto cD
aE:
	ef = 0
	m.StepsLeft = b - 1
	iY = Fn10899(m, V, a0, ef, ef)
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
	i3 = Fn7468(m, X)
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
	cc = 25384666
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
	jq = Fn9576(m, 120)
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
	Fn9427(m, Y, ci, cc, a4)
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
	cl = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn5653(m, n, v)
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
	jN = Fn6395(m, c, aE, n)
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
	F = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn5653(m, n, a5)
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
	kb = Fn7683(m, a9, 20, 25239404, 3393)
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
	kK = Fn10034(m, bd)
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
	kN = *(*int32)(unsafe.Add(a, _consts[63]))
	as = kN
	at = w + 8
	goto dg
dh:
	m.StepsLeft = b - 1
	kP = Fn9448(m, as, ab, at)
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
	Fn5086(m, ac, 20)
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
	kZ = *(*int32)(unsafe.Add(a, _consts[19]))
	cs = kZ
	goto do
dp:
	m.StepsLeft = b - 1
	Fn5083(m, cs, 25387283, w)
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
	le = *(*int32)(unsafe.Add(a, _consts[64]))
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
	lz = Fn4608(m, bl)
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
		lF = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bo = Fn4615(m, ax)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if lD != 1 {
		bq = bo
		goto B
	}
	m.StepsLeft = b - 1
	lE = Fn4605(m, bo)
	a = m.M
	b = m.StepsLeft
	if lE != 0 {
		bq = bo
		goto B
	}
	goto dT
dK:
	m.StepsLeft = b - 1
	Fn5083(m, bp, 25187113, 0)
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
	lL = *(*int32)(unsafe.Add(a, _consts[65]))
	cw = lL
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn5083(m, cw, 25206272, aw)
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
	mp = Fn8411(m)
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
	eS = *(*int32)(unsafe.Add(a, _consts[66]))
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
	my = *(*int32)(unsafe.Add(a, _consts[67]))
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
	mA = Fn12700(m, bv, cG, aA, bu)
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
	mE = *(*int32)(unsafe.Add(a, _consts[68]))
	cK = mE
	cL = J + 12
	goto eb
ec:
	eX = 1
	m.StepsLeft = b - 1
	mG = Fn11018(m, cJ, cK, eX, cL)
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
	Fn5096(m, l, H)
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
	mY = *(*int32)(unsafe.Add(a, _consts[19]))
	cS = mY
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5083(m, cS, 25359460, p)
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
func Fn5575(m *base.Module, l0 int32) int32 {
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
	c7 = base.B2i32(X == 27753448)
	if X == 27753448 {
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
	Fn5123(m, aE, 27753448)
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
	ge = Fn7639(m, gd)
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
		Z = 28510868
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
	dg = 28512348
bJ:
	Z = dg
	goto c
bH:
	Z = 28510864
	goto c
bG:
	Z = 28510860
	goto c
bI:
	dg = 28510796
	goto bJ
bC:
	m.StepsLeft = b - 1
	gg = Fn10624(m, aH, bG, 4968)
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
	bK = 25332111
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
	gR = Fn9576(m, 120)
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
	Fn9427(m, P, bQ, bK, aL)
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
	hu = Fn5802(m, bS)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, _consts[17]))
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
	dE = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dE
	aQ = dE
	goto b6
b7:
	m.StepsLeft = b - 1
	hy = Fn5648(m, aQ, aP, 5, ag)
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
	dI = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dI
	aR = dI
	goto cc
cd:
	m.StepsLeft = b - 1
	hD = Fn5648(m, aR, aP, 8197, 24)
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
	hH = Fn5850(m, aS, Q, aS, aS)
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
	hX = Fn9583(m, ak, 25333726, 2)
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
	ik = Fn7639(m, ij)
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
		al = 28510868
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
	dQ = 28512348
cC:
	al = dQ
	goto d
cA:
	al = 28510864
	goto d
cz:
	al = 28510860
	goto d
cB:
	dQ = 28510796
	goto cC
cv:
	m.StepsLeft = b - 1
	im = Fn10624(m, aV, b1, 4968)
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
	iS = *(*int32)(unsafe.Add(a, _consts[19]))
	aZ = iS
	goto cI
cJ:
	dW = 0
	m.StepsLeft = b - 1
	Fn5083(m, aZ, 25235598, dW)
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
	iX = Fn12742(m, am)
	a = m.M
	b = m.StepsLeft
	b8 = iX
	goto cO
cP:
	m.StepsLeft = b - 1
	iZ = Fn9583(m, a0, am, b8)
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
	jd = Fn9583(m, c, 25385138, d3)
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
	an = 25172720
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
	jw = *(*int32)(unsafe.Add(a, _consts[19]))
	a1 = jw
	goto cX
cY:
	d6 = 0
	m.StepsLeft = b - 1
	Fn5083(m, a1, 25235598, d6)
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
	jB = Fn12742(m, an)
	a = m.M
	b = m.StepsLeft
	cg = jB
	goto c3
c4:
	m.StepsLeft = b - 1
	jD = Fn9583(m, a2, an, cg)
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
	jR = Fn9583(m, c, 25333718, ed)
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
	jU = Fn5558(m, e)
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
	oX = Fn7497(m, I)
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
	cl = 25170521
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
	kl = Fn9422(m, ck, cl, ao)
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
	eo = 27753532
	goto aA
aC:
	m.StepsLeft = b - 1
	kA = Fn9583(m, c, 25385095, 2)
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
	kV = *(*int32)(unsafe.Add(a, _consts[19]))
	a8 = kV
	goto dm
dn:
	es = 0
	m.StepsLeft = b - 1
	Fn5083(m, a8, 25235598, es)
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
	k0 = Fn12742(m, ap)
	a = m.M
	b = m.StepsLeft
	ct = k0
	goto ds
dt:
	m.StepsLeft = b - 1
	k2 = Fn9583(m, a9, ap, ct)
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
	lg = Fn9583(m, c, 25333718, ez)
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
	lG = Fn7494(m, bb, eC)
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
	cx = 25226961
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
	mg = Fn9422(m, cw, cx, at)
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
	oY = Fn7497(m, B)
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
	cC = 25170521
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
	mT = Fn9422(m, cB, cC, au)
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
	no = Fn11018(m, bi, 2865, cJ, cJ)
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
	nr = Fn9611(m, bk)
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
	nu = Fn4670(m)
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
	nx = Fn4666(m)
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
	e0 = Fn4605(m, T)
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
	nD = Fn9559(m, v)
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
	nH = Fn4610(m, v)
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
	nM = Fn9559(m, v)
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
	nQ = Fn9705(m, v)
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
	oo = Fn7683(m, y, 5, 25251004, 3377)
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
	os = Fn9672(m, cR, cV)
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
	oH = Fn9583(m, c, 25332859, ff)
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
	Fn5124(m, aB, 25187760)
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
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ai = 25235634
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
	Fn5111(m, ai, L)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5114(m)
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
	aR = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cs = *(*int32)(unsafe.Add(a, _consts[74]))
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
	co = *(*int32)(unsafe.Add(a, _consts[70]))
	A = co
	goto b
aS:
	cp = *(*int32)(unsafe.Add(a, _consts[71]))
	A = cp
	goto b
aT:
	cq = *(*int32)(unsafe.Add(a, _consts[72]))
	A = cq
	goto b
aU:
	cr = *(*int32)(unsafe.Add(a, _consts[73]))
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
	cw = Fn6051(m, f, B, y)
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
	cz = *(*int32)(unsafe.Add(a, _consts[82]))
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
	cE = *(*int32)(unsafe.Add(a, _consts[74]))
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
	cA = *(*int32)(unsafe.Add(a, _consts[70]))
	E = cA
	goto c
a0:
	cB = *(*int32)(unsafe.Add(a, _consts[71]))
	E = cB
	goto c
a1:
	cC = *(*int32)(unsafe.Add(a, _consts[72]))
	E = cC
	goto c
a2:
	cD = *(*int32)(unsafe.Add(a, _consts[73]))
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
	cH = Fn6051(m, f, v, F)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	cQ = *(*int32)(unsafe.Add(a, _consts[80]))
	if c&4096 != 0 {
		goto a9
	}
	a1 = 2
ba:
	m.StepsLeft = b
	return a1
a5:
	cM = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b
	return cM
a6:
	cN = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b
	return cN
a7:
	cO = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b
	return cO
a8:
	cP = *(*int32)(unsafe.Add(a, _consts[79]))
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
	cW = *(*int32)(unsafe.Add(a, _consts[80]))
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
	cS = *(*int32)(unsafe.Add(a, _consts[76]))
	H = cS
	goto d
bc:
	cT = *(*int32)(unsafe.Add(a, _consts[77]))
	H = cT
	goto d
bd:
	cU = *(*int32)(unsafe.Add(a, _consts[78]))
	H = cU
	goto d
be:
	cV = *(*int32)(unsafe.Add(a, _consts[79]))
	H = cV
	goto d
bf:
	a2 = cW
	goto bg
S:
	m.StepsLeft = b - 1
	cY = Fn6051(m, f, G, P)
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
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	c1 = base.B2i32(d != an)
	if d != an {
		R = an
		a7 = c1
		goto X
	}
	ay = c
	goto j
W:
	c3 = *(*int32)(unsafe.Add(a, _consts[81]))
	if d == c3 {
		ay = c
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[83]))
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
	c6 = Fn6051(m, f, R, I)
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
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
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
	dc = Fn6051(m, f, S, T)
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
	V = *(*int32)(unsafe.Add(a, _consts[84]))
	if V == d {
		goto bh
	}
	if f != 2 {
		goto bi
	}
	dk = *(*int32)(unsafe.Add(a, _consts[85]))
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
	be = 28506768
bl:
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = b
	return dh
bj:
	dg = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b
	return dg
bk:
	be = 28506764
	goto bl
l:
	J = bh
	W = V
	goto an
bm:
	if bf == 1 {
		goto bn
	}
	bg = 28506768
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
	dj = *(*int32)(unsafe.Add(a, _consts[86]))
	bh = dj
	goto l
bn:
	bg = 28506764
	goto bo
ao:
	m.StepsLeft = b - 1
	dn = Fn6051(m, f, W, J)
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
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	if d != as {
		bl = J
		Y = as
		goto au
	}
	aa = e
	ab = as
	goto f
as:
	X = *(*int32)(unsafe.Add(a, _consts[85]))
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
	du = Fn6051(m, f, Y, Z)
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
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dC, dD, dE, dF, dG, t, dH, dI, dJ, dK, dL, dM, dN, dO, L int32
	var A, bI, bJ, bK, r, u, B, dP, dQ, dR, dS, dT, dU, dV, c, dW int32
	var dX, aK, bL, d, C, ai, dY, v, dZ, bM, bN, d0, bO, bP, bQ, D int32
	var N, O, aL, d1, bR, d2, d3, aM, d4, bS, aj, bT, bU, aN, P, d5 int32
	var d6, Q, d7, bV, d8, d9, bW, ea, aO, eb, F, ec, ed, ee, bX, ef int32
	var R, aP, S, eg, bY, eh, ei, ej, aQ, ek, T, el, em, aR, aS, bZ int32
	var ak, en, aT, b0, eo, al, aU, b1, ep, U, aV, eq, er, b2, es, et int32
	var eu, ev, b3, ew, b4, am, aW, aX, aY, aZ, ex, b5, ey, ez, eA, eB int32
	var eC, a0, eD, eE, eF, an, a1, a2, eG, eH, eI, eJ, eK, eL, eM, a3 int32
	var eN, b6, eO, eP, a4, eQ, b7, eR, eS, b8, b9, eT, eU, eV, eW, eX int32
	var eY, a5, eZ, e0, e1, e2, e3, ao, V, W, X, Y, e4, e5, ap, e6 int32
	var e7, e8, a6, ca, cb, cc, cd, ce, e9, fa, cf, cg, a7, Z, p, q int32
	var a8, fb, a9, ch, ci, cj, ck, cl, cm, cn, ba, bb, bc, bd, be, co int32
	var fc, bf, cp, bg, cq, bh, cr, cs, fd, bi, ct, bj, fe, bk, bl, cu int32
	var bm, bn, cv, cw, cx, cy, cz, cA, aa, aq, w, x, ff, cB, fg, ar int32
	var fh, fi, fj, fk, fl, as, fm, fn, fo, fp, n, cC, bo, ab, fq, fr int32
	var fs, ft, fu, fv, fw, at, fx, au, fy, fz, cD, av, aw, fA, cE, fB int32
	var fC, s, fD, ax, fE, fF, cF, ay, az, fG, fH, cG, fI, cH, fJ, fK int32
	var cI, cJ, cK, cL, cM, fL, cN, cO, cP, cQ, fM, fN, bp, fO, fP, fQ int32
	var bq, br, bs, bt, bu, fR, fS, fT, fU, fV, fW, aA, fX, fY, fZ, cR int32
	var f0, bv, f1, y, f2, cS, bw, f3, bx, cT, by, bz, f4, f5, f6, cU int32
	var bA, bB, o, f7, cV, ac, ad, cW, f8, f9, cX, ga, gb, gc, gd, ge int32
	var cY, gf, gg, aB, cZ, gh, gi, gj, gk, gl, gm, gn, c0, gp, gq, aC int32
	var gr, c1, bC, gs, gt, G, gu, c2, gv, c3, gw, gx, gy, gz, gA, gB int32
	var c4, gC, gD, gE, c5, gF, c6, aD, gG, gH, gI, c7, gJ, c8, ae, af int32
	var c9, gK, gL, da, gM, gN, gO, gP, gQ, db, gR, gS, aE, dc, gT, gU int32
	var gV, gW, gX, gY, gZ, dd, g0, g1, aF, g2, de, bD, g3, g4, H, g5 int32
	var df, g6, dg, g7, g8, g9, ha, hb, hc, dh, hd, he, hf, di, hg, dj int32
	var aG, hh, hi, hj, dk, hk, dl, I, dm, dn, bE, hl, do, J, aH, hm int32
	var hn, ag, ah, ho, hp, dp, hq, hr, hs, ht, hu, dq, hv, hw, aI, dr int32
	var hx, hy, hz, hA, hB, hC, hD, ds, hE, hF, aJ, hG, dt, bF, hH, hI int32
	var K, hJ, du, hK, dv, hL, hM, hN, hO, hP, hQ, dw, hR, hS, hT, dx int32
	var hU, dy, dz, bG, hV, hW, hX, dA, dB, hY, bH, hZ, h0, e, f, g int32
	var h, i, j, k, l, h1, h2, h3, h4, h5, h6, z, h7, h8, h9 int32
	_ = hW
	E = 0
	dC = m.G1
	if dC == 2 {
		goto l
	}
	L = l0
	A = l1
	bI = l2
	bJ = E
	bK = E
	r = E
	u = E
	B = E
m:
	dP = m.G1
	if dP == 2 {
		goto n
	}
	c = E
o:
	dW = m.G1
	if dW == 0 {
		goto p
	}
	d = bI
	C = bJ
	ai = bK
q:
	dY = m.G1
	if dY == 0 {
		goto r
	}
	bP = L
	bQ = A
	D = ai
s:
	N = bP
	O = bQ
	aL = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	bR = 0
	if base.B2i32(d1 == bR)|base.B2i32(c == bR) != 0 {
		goto u
	}
	aM = aL
v:
	d4 = m.G1
	if d4 == 0 {
		goto w
	}
	bU = N
	aN = O
	P = aM
x:
	d5 = m.G1
	if d5 == 0 {
		goto y
	}
	Q = bU
z:
	d7 = m.G1
	if Q != 0 {
		goto A
	}
	bV = 1
B:
	if bV != 0 {
		goto C
	}
	F = Q
D:
	ec = m.G1
	if ec == 0 {
		goto E
	}
	R = F
	aP = aN
	S = u
F:
	eg = m.G1
	if R != 0 {
		goto G
	}
	bY = 1
H:
	if bY != 0 {
		goto I
	}
	T = R
J:
	el = m.G1
	if el == 0 {
		goto K
	}
	am = T
	aW = aP
	aX = P
	aY = D
	aZ = S
L:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(c == 3) != 0 {
		goto M
	}
N:
	e3 = m.G1
	if e3 == 0 {
		goto O
	}
	ao = am
	V = aW
	W = aX
	X = aY
	Y = aZ
b:
	e4 = m.G1
	if e4 == 0 {
		goto P
	}
	ap = ao
Q:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(c == 4) != 0 {
		goto R
	}
S:
	e8 = m.G1
	if e8 == 0 {
		goto T
	}
	a6 = ap
	ca = V
	cb = W
	cc = X
	cd = Y
	ce = B
U:
	e9 = m.G1
	if e9 != 0 {
		goto V
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	cf = fa
W:
	cg = ca
	a7 = cb
	Z = cc
	p = cd
	q = ce
	a8 = cf
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	aa = a8
	aq = cg
	w = a7
	x = r
Z:
	ff = m.G1
	if aa != 0 {
		goto aa
	}
	cB = 1
ab:
	if cB != 0 {
		goto ac
	}
	y = Z
ad:
	f2 = m.G1
	if f2 == 0 {
		goto ae
	}
	by = aa
	bz = aq
af:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 6) != 0 {
		goto ag
	}
	cU = by
ah:
	bA = cU
	bB = bz
	o = y
d:
	f7 = m.G1
	if f7 == 0 {
		goto ai
	}
	ac = bA
	ad = bB
aj:
	cW = 1
	f8 = m.G1
	if f8|ad == 0 {
		aD = ac<<(uint(cW)%32) | cW
		goto ak
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(c == 7) != 0 {
		goto al
	}
	c6 = ac
am:
	aD = c6
ak:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(c == 8) != 0 {
		goto an
	}
	c7 = aD
ao:
	gJ = m.G1
	if gJ == 0 {
		goto ap
	}
	ae = c7
	af = ad
aq:
	c9 = 1
	gK = m.G1
	if gK|af == 0 {
		aG = ae<<(uint(c9)%32) | c9
		goto ar
	}
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 9) != 0 {
		goto as
	}
	dj = ae
at:
	aG = dj
ar:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 10) != 0 {
		goto au
	}
	dk = aG
av:
	hk = m.G1
	if hk != 0 {
		goto aw
	}
	dl = 0
ax:
	I = dl
	dm = af
	dn = w
	bE = x
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = m.G1
	if hl == 0 {
		goto az
	}
	J = dm
	aH = dn
aA:
	hm = m.G1
	if hm == 0 {
		goto aB
	}
	ag = aH
	ah = bE
aC:
	ho = m.G1
	if ho|ah != 0 {
		goto aD
	}
	dz = 1
	bG = J<<(uint(dz)%32) | dz
aE:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(c == 12) != 0 {
		goto aF
	}
aG:
	dA = ag
	dB = ah
aH:
	hY = m.G1
	if hY == 0 {
		goto aI
	}
aJ:
	h0 = m.G1
	if h0 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 32
	dG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = dH
	A = dO
	bI = dI
	bJ = dJ
	bK = dK
	r = dL
	u = dM
	B = dN
	goto m
a:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = l
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = k
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 32
	m.StepsLeft = b
	return 0
n:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	c = dV
	goto o
p:
	dX = m.G0
	aK = dX - 272
	m.G0 = aK
	base.MemoryFill(m, aK+132, int32(0), int32(136))
	bL = 2
	d = aK
	C = base.B2i32(uint32(bL) <= uint32(L))
	ai = bL
	goto q
r:
	if C != 0 {
		am = L
		aW = A
		aX = C
		aY = ai
		aZ = u
		goto L
	}
	if L == 1 {
		goto aL
	}
	bO = ai
aM:
	bP = 0
	bQ = d
	D = bO
	goto s
aL:
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	dZ = base.B2i32(v == 0)
	if v == 0 {
		ao = dZ
		V = A
		W = C
		X = v
		Y = u
		goto b
	}
	bM = v & 3
	if bM != 0 {
		ao = bM
		V = A
		W = C
		X = v
		Y = u
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	d0 = base.B2i32(bN&31 != 8)
	if bN&31 != 8 {
		ao = d0
		V = A
		W = C
		X = v
		Y = u
		goto b
	}
	bO = v
	goto aM
u:
	m.StepsLeft = b - 1
	d2 = Fn5904(m, N)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		e = N
		f = O
		g = aL
		h = D
		i = r
		j = u
		k = B
		l = 0
		goto a
	}
	aM = d2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(O))) = aM
	bS = O + 4
	aj = N + 1
	bT = base.B2i32(aj != 32)
	if aj != 32 {
		N = aj
		O = bS
		aL = bT
		goto t
	}
	bU = aj
	aN = bS
	P = bT
	goto x
y:
	d6 = *(*int32)(unsafe.Add(a, _consts[87]))
	Q = d6
	goto z
A:
	bV = d7
	goto B
C:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(c == 1) != 0 {
		goto aN
	}
	aO = Q
aO:
	eb = m.G1
	if eb == 0 {
		goto aP
	}
aQ:
	F = aO
	goto D
aN:
	m.StepsLeft = b - 1
	d9 = Fn10011(m, 25317355, 5)
	a = m.M
	b = m.StepsLeft
	bW = 1
	ea = m.G1
	if ea == bW {
		e = Q
		f = aN
		g = P
		h = D
		i = r
		j = u
		k = B
		l = bW
		goto a
	}
	aO = d9
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[87])) = aO
	goto aQ
E:
	ed = base.B2i32(F&1 == 0)
	if F&1 == 0 {
		goto aR
	}
	bX = F<<8 | 14
aS:
	ef = *(*int32)(unsafe.Add(a, _consts[88]))
	R = ef
	aP = ed
	S = bX
	goto F
aR:
	m.StepsLeft = b - 1
	ee = Fn10019(m, F)
	a = m.M
	b = m.StepsLeft
	bX = ee
	goto aS
G:
	bY = eg
	goto H
I:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(c == 2) != 0 {
		goto aT
	}
	aQ = R
aU:
	ek = m.G1
	if ek == 0 {
		goto aV
	}
aW:
	T = aQ
	goto J
aT:
	m.StepsLeft = b - 1
	ei = Fn10011(m, 25321775, 4)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		e = R
		f = aP
		g = P
		h = D
		i = r
		j = S
		k = B
		l = 2
		goto a
	}
	aQ = ei
	goto aU
aV:
	*(*int32)(unsafe.Add(a, _consts[88])) = aQ
	goto aW
K:
	if T&1 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	em = Fn10019(m, T)
	a = m.M
	b = m.StepsLeft
	aR = em
aY:
	aS = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[58]))
	if bZ == aS {
		goto aZ
	}
	al = bZ
	aU = P
a0:
	if al != 0 {
		goto a1
	}
a2:
	U = al
	aV = aU
e:
	eq = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if eq == 1 {
		goto a3
	}
a4:
	if U == 0 {
		goto a5
	}
	b3 = U + 328
a6:
	ew = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = ew
a7:
	cg = U
	a7 = aV
	Z = D
	p = S
	q = aR
	a8 = b4
	goto X
aX:
	aR = T<<8 | 14
	goto aY
aZ:
	ak = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = ak
	en = base.B2i32(ak == 0)
	if ak == 0 {
		U = aS
		aV = en
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	b0 = base.B2i32(aT == 0)
	if aT == 0 {
		U = aS
		aV = b0
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	al = eo
	aU = b0
	goto a0
a1:
	b1 = *(*int32)(unsafe.Add(a, _consts[90]))
	ep = base.B2i32(b1 == 0)
	if b1 == 0 {
		a6 = al
		ca = ep
		cb = aU
		cc = D
		cd = S
		ce = aR
		goto U
	}
	goto a2
a3:
	er = *(*int32)(unsafe.Add(a, _consts[91]))
	b2 = er + 616
	es = *(*int32)(unsafe.Add(a, uint32(b2)))
	if es != 0 {
		b3 = b2
		goto a6
	}
	goto a4
a5:
	et = *(*int32)(unsafe.Add(a, _consts[91]))
	eu = *(*int32)(unsafe.Add(a, uint32(et+32)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+328)))
	b4 = ev
	goto a7
M:
	b5 = 0
	ey = m.G1
	if ey == 2 {
		goto a8
	}
	an = am
	a1 = b5
	a2 = 1
a9:
	eG = m.G1
	if eG == 2 {
		goto ba
	}
	a3 = b5
bb:
	eN = m.G1
	b6 = 0
	if base.B2i32(eN == b6)|base.B2i32(a3 == b6) != 0 {
		goto bc
	}
	a4 = an
bd:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(a3 == 1) != 0 {
		goto be
	}
bf:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
bh:
	e2 = m.G1
	if e2 == 1 {
		e = am
		f = aW
		g = aX
		h = aY
		i = r
		j = aZ
		k = B
		l = 3
		goto a
	}
	goto N
a8:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(a0)))
	eE = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	an = eD
	a1 = eE
	a2 = eF
	goto a9
f:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = b9
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b8
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	goto bh
ba:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a3 = eM
	goto bb
bc:
	m.StepsLeft = b - 1
	eO = Fn10865(m, an, a1, a2)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		b8 = an
		b9 = 0
		goto f
	}
	a4 = eO
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5257(m, a4)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eR = m.G1
	if eR == b7 {
		b8 = a4
		b9 = b7
		goto f
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	e5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = e5
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5083(m, ap, 25235748, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		e = ap
		f = V
		g = W
		h = X
		i = r
		j = Y
		k = B
		l = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cf = a6
	goto W
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+524)))
	ch = 0
	ci = base.B2i32(a9 == ch)
	if ci == ch {
		goto bi
	}
	cy = ci
	cz = a7
	cA = r
bj:
	aa = base.B2i32(Z != 2)
	aq = cy
	w = cz
	x = cA
	goto Z
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+260))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+264))
	cl = *(*int32)(unsafe.Add(a, uint32(a9)))
	cm = 0
	cn = base.B2i32(cl == cm)
	if cn == cm {
		goto bk
	}
	bn = ck
	cv = cj
	cw = cn
	cx = r
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = bn
	cy = bn
	cz = cw
	cA = cx
	goto bj
bk:
	ba = ck
	bb = cj
	bc = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(a9+8+bc<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	co = int32(*(*int16)(unsafe.Add(a, uint32(bd+16))))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(bd+18))))
	bf = co*fc + be
	cp = base.B2i32(uint32(bf) <= uint32(be))
	if cp == 0 {
		goto bn
	}
	bk = ba
	bl = bb
	cu = cp
bo:
	bm = bc + 1
	if cl != bm {
		ba = bk
		bb = bl
		bc = bm
		goto bm
	}
	bn = bk
	cv = bl
	cw = cu
	cx = bm
	goto bl
bn:
	bg = be
	cq = ba
	bh = bb
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cr != 0 {
		goto bq
	}
	bi = bh + 1
br:
	ct = cq + 1
	bj = bg + co
	fe = base.B2i32(uint32(bj) < uint32(bf))
	if uint32(bj) < uint32(bf) {
		bg = bj
		cq = ct
		bh = bi
		goto bp
	}
	bk = ct
	bl = bi
	cu = fe
	goto bo
bq:
	cs = d + 132 + cr&31<<2
	fd = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fd + 1
	bi = bh
	goto br
aa:
	cB = ff
	goto ab
ac:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(c == 5) != 0 {
		goto bs
	}
	bv = Z
bt:
	f1 = m.G1
	if f1 == 0 {
		bA = aa
		bB = aq
		o = bv
		goto d
	}
	y = bv
	goto ad
bs:
	ar = 0
	fh = m.G1
	if fh == 2 {
		goto bu
	}
	n = 33
	cC = ar
	bo = ar
	ab = ar
bv:
	fq = m.G1
	if fq == 2 {
		goto bw
	}
	at = ar
bx:
	fx = m.G1
	if fx != 0 {
		goto by
	}
	au = base.B2i32(n < 0)
bz:
	fy = m.G1
	if fy == 0 {
		goto bA
	}
	av = au
	aw = bo
bB:
	fA = m.G1
	cE = 0
	if base.B2i32(fA == cE)|base.B2i32(at == cE) != 0 {
		goto bC
	}
	s = av
bD:
	fD = m.G1
	if fD == 0 {
		goto bE
	}
	ax = aw
bF:
	fE = m.G1
	if fE == 0 {
		goto bG
	}
	ay = ax
	az = ab
bH:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(at == 1) != 0 {
		goto bI
	}
	cH = n
bJ:
	fJ = m.G1
	if fJ == 0 {
		goto bK
	}
	cJ = cH
bL:
	cK = cJ
	cL = ay
	cM = az
bM:
	fL = m.G1
	if fL == 0 {
		goto bN
	}
	cN = cK
	cO = s
	cP = cL
	cQ = cM
bO:
	fM = m.G1
	if fM == 0 {
		goto bP
	}
	bp = cN
bQ:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(at == 2) != 0 {
		goto bR
	}
bS:
	fQ = m.G1
	if fQ == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f0 = m.G1
	if f0 == 1 {
		e = aa
		f = aq
		g = w
		h = Z
		i = x
		j = p
		k = q
		l = 5
		goto a
	}
	bv = cR
	goto bt
bu:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	fn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(as)+4))
	n = fm
	cC = fp
	bo = fn
	ab = fo
	goto bv
c:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = bu
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bt
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	cR = 0
	goto g
bw:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	at = fw
	goto bx
by:
	au = cC
	goto bz
bA:
	if au != 0 {
		cN = n
		cO = au
		cP = bo
		cQ = ab
		goto bO
	}
	fz = *(*int32)(unsafe.Add(a, _consts[92]))
	if 4 < uint32(n) {
		goto h
	}
	if uint32(n) <= 2 {
		goto h
	}
	cD = n<<3 + 20
bU:
	av = fz
	aw = cD
	goto bB
h:
	cD = 40
	goto bU
bC:
	m.StepsLeft = b - 1
	fB = Fn5649(m, av, 8, aw)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		bq = n
		br = av
		bs = aw
		bt = ab
		bu = 0
		goto c
	}
	s = fB
	goto bD
bE:
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 2
	ax = base.B2i32(uint32(n) < 5)
	goto bF
bG:
	if ax != 0 {
		cK = n
		cL = ax
		cM = ab
		goto bM
	}
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if fF&16777216 != 0 {
		goto bV
	}
	cF = 27754208
bW:
	ay = s + 16
	az = cF
	goto bH
bV:
	cF = 27754096
	goto bW
bI:
	m.StepsLeft = b - 1
	fH = Fn9432(m, ay, az, n)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fI = m.G1
	if fI == cG {
		bq = n
		br = s
		bs = ay
		bt = az
		bu = cG
		goto c
	}
	cH = fH
	goto bJ
bK:
	fK = *(*int32)(unsafe.Add(a, uint32(s)))
	cI = fK | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	cJ = cI
	goto bL
bN:
	cR = s
	goto g
bP:
	fN = *(*int32)(unsafe.Add(a, _consts[19]))
	bp = fN
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5083(m, bp, 25357467, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		bq = bp
		br = cO
		bs = cP
		bt = cQ
		bu = 2
		goto c
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = cS & 32768
	if bw == 0 {
		goto bX
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bx = f3
bY:
	cT = base.B2i32(bx == 0)
	if bx == 0 {
		bA = cT
		bB = bw
		o = y
		goto d
	}
	by = cT
	bz = bw
	goto af
bX:
	bx = int32(uint32(cS)>>16) & 15
	goto bY
ag:
	m.StepsLeft = b - 1
	f5 = Fn6003(m, y, 2895, y)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		e = by
		f = bz
		g = w
		h = y
		i = x
		j = p
		k = q
		l = 6
		goto a
	}
	cU = f5
	goto ah
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+264))
	ac = cV
	ad = base.B2i32(1073741823 < uint32(cV))
	goto aj
al:
	cX = 0
	ga = m.G1
	if ga == 2 {
		goto bZ
	}
	aB = ac
	cZ = cX
b0:
	gh = m.G1
	if gh == 2 {
		goto b1
	}
	c0 = cX
b2:
	gp = m.G1
	if gp == 0 {
		goto b3
	}
	aC = cZ
b4:
	gr = m.G1
	c1 = 0
	if base.B2i32(gr == c1)|base.B2i32(c0 == c1) != 0 {
		goto b5
	}
	G = aC
b6:
	gu = m.G1
	if gu == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gF = m.G1
	if gF == 1 {
		e = ac
		f = ad
		g = w
		h = o
		i = x
		j = p
		k = q
		l = 7
		goto a
	}
	c6 = c5
	goto am
bZ:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 8
	ge = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(cY)))
	gg = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aB = gf
	cZ = gg
	goto b0
b8:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aB
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = aC
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	c5 = 0
	goto i
b1:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	c0 = gn
	goto b2
b3:
	gq = *(*int32)(unsafe.Add(a, _consts[93]))
	aC = gq
	goto b4
b5:
	bC = 1
	m.StepsLeft = b - 1
	gs = Fn4221(m, aC, bC, bC)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == bC {
		goto b8
	}
	G = gs
	goto b6
b7:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c2&16384 != 0 {
		goto b9
	}
	gv = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = aB
	c3 = 1
ca:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = c3
	c5 = G
	goto i
b9:
	*(*int32)(unsafe.Add(a, uint32(G))) = c2&-16744449 | 32768
	c3 = aB
	goto ca
an:
	m.StepsLeft = b - 1
	gH = Fn6051(m, o, p, aD)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		e = aD
		f = ad
		g = w
		h = o
		i = x
		j = p
		k = q
		l = 8
		goto a
	}
	c7 = gH
	goto ao
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+260))
	ae = c8
	af = base.B2i32(1073741823 < uint32(c8))
	goto aq
as:
	da = 0
	gM = m.G1
	if gM == 2 {
		goto cb
	}
	aE = ae
	dc = da
cc:
	gT = m.G1
	if gT == 2 {
		goto cd
	}
	dd = da
ce:
	g0 = m.G1
	if g0 == 0 {
		goto cf
	}
	aF = dc
cg:
	g2 = m.G1
	de = 0
	if base.B2i32(g2 == de)|base.B2i32(dd == de) != 0 {
		goto ch
	}
	H = aF
ci:
	g5 = m.G1
	if g5 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hg = m.G1
	if hg == 1 {
		e = ae
		f = af
		g = w
		h = o
		i = x
		j = p
		k = q
		l = 9
		goto a
	}
	dj = di
	goto at
cb:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 8
	gQ = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(db)))
	gS = *(*int32)(unsafe.Add(a, uint32(db)+4))
	aE = gR
	dc = gS
	goto cc
ck:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = aE
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = aF
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 8
	di = 0
	goto j
cd:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dd = gZ
	goto ce
cf:
	g1 = *(*int32)(unsafe.Add(a, _consts[93]))
	aF = g1
	goto cg
ch:
	bD = 1
	m.StepsLeft = b - 1
	g3 = Fn4221(m, aF, bD, bD)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == bD {
		goto ck
	}
	H = g3
	goto ci
cj:
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if df&16384 != 0 {
		goto cl
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aE
	dg = 1
cm:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = dg
	di = H
	goto j
cl:
	*(*int32)(unsafe.Add(a, uint32(H))) = df&-16744449 | 32768
	dg = aE
	goto cm
au:
	m.StepsLeft = b - 1
	hi = Fn6051(m, o, q, aG)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		e = aG
		f = af
		g = w
		h = o
		i = x
		j = p
		k = q
		l = 10
		goto a
	}
	dk = hi
	goto av
aw:
	dl = dk
	goto ax
az:
	do = *(*int32)(unsafe.Add(a, uint32(d+132+I)))
	J = do
	aH = base.B2i32(do == 0)
	goto aA
aB:
	if aH != 0 {
		dA = aH
		dB = bE
		goto aH
	}
	hn = *(*int32)(unsafe.Add(a, uint32(I+d)))
	ag = hn
	ah = base.B2i32(1073741823 < uint32(J))
	goto aC
aD:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(c == 11) != 0 {
		goto cn
	}
	dy = J
co:
	bG = dy
	goto aE
cn:
	dp = 0
	hq = m.G1
	if hq == 2 {
		goto cp
	}
	aI = J
	dr = dp
cq:
	hx = m.G1
	if hx == 2 {
		goto cr
	}
	ds = dp
cs:
	hE = m.G1
	if hE == 0 {
		goto ct
	}
	aJ = dr
cu:
	hG = m.G1
	dt = 0
	if base.B2i32(hG == dt)|base.B2i32(ds == dt) != 0 {
		goto cv
	}
	K = aJ
cw:
	hJ = m.G1
	if hJ == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hU = m.G1
	if hU == 1 {
		e = I
		f = J
		g = ag
		h = o
		i = ah
		j = p
		k = q
		l = 11
		goto a
	}
	dy = dx
	goto co
cp:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(dq)))
	hw = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	aI = hv
	dr = hw
	goto cq
cy:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = aJ
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 8
	dx = 0
	goto k
cr:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	ds = hD
	goto cs
ct:
	hF = *(*int32)(unsafe.Add(a, _consts[93]))
	aJ = hF
	goto cu
cv:
	bF = 1
	m.StepsLeft = b - 1
	hH = Fn4221(m, aJ, bF, bF)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == bF {
		goto cy
	}
	K = hH
	goto cw
cx:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if du&16384 != 0 {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = aI
	dv = 1
cA:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = dv
	dx = K
	goto k
cz:
	*(*int32)(unsafe.Add(a, uint32(K))) = du&-16744449 | 32768
	dv = aI
	goto cA
aF:
	m.StepsLeft = b - 1
	hW = Fn6051(m, o, ag, bG)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		e = I
		f = bG
		g = ag
		h = o
		i = ah
		j = p
		k = q
		l = 12
		goto a
	}
	goto aG
aI:
	bH = I + 4
	hZ = base.B2i32(bH != 128)
	if bH != 128 {
		I = bH
		dm = hZ
		dn = dA
		bE = dB
		goto ay
	}
	goto aJ
aK:
	m.G0 = d + 272
	m.StepsLeft = b
	return o
}
func Fn6616(m *base.Module, l0 int32, l1 int32) int32 {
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
	e8 = Fn6323(m, Z)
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
	bM = *(*int32)(unsafe.Add(a, _consts[25]))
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
	fu = *(*int32)(unsafe.Add(a, _consts[93]))
	aS = fu
	aT = c4 ^ as - c4
	goto a0
a1:
	bQ = 1
	m.StepsLeft = b - 1
	fw = Fn4221(m, aS, bQ, bQ)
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
	fP = Fn10524(m, aX, bV, bV, aW, aV, bV)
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
	gd = Fn10536(m, a0)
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
	gx = Fn10524(m, a2, b2, b2, a3, D, b2)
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
	gC = Fn6585(m, G, C, O)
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
		gG = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn10211(m)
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
	g7 = Fn6329(m, a9, a8, b7)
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
	dJ = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 6
	dK = dJ
	goto by
bA:
	ch = cc
	goto d
bC:
	hc = *(*int32)(unsafe.Add(a, _consts[94]))
	ba = hc
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5083(m, ba, 25238680, 0)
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
	Fn10211(m)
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
	hj = *(*int32)(unsafe.Add(a, _consts[94]))
	cg = hj
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5083(m, cg, 27754832, 0)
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
	hz = *(*int32)(unsafe.Add(a, _consts[95]))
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
	Fn5083(m, bc, 25377160, 0)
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
	hE = Fn7468(m, H)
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
		hI = *(*int32)(unsafe.Add(a, _consts[94]))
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
	bh = 27754832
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
	h1 = *(*int32)(unsafe.Add(a, _consts[19]))
	bi = h1
	goto bV
bW:
	dV = 0
	m.StepsLeft = b - 1
	Fn5083(m, bi, 25235598, dV)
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
	h6 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	h7 = Fn12742(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h8 = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	cp = h7
	cq = h8
	cr = h6
	goto b1
b2:
	m.StepsLeft = b - 1
	ia = Fn9538(m, cr, aF, cp, cq)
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
	iG = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = iG
	bl = aG + 8
	bm = aG
	goto ca
cb:
	m.StepsLeft = b - 1
	iI = Fn9633(m, bl)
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
	iM = Fn7674(m, cw, bn, ct)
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
	cA = *(*int32)(unsafe.Add(a, _consts[25]))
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
	ji = *(*int32)(unsafe.Add(a, _consts[93]))
	bs = ji
	bt = ei ^ aI - ei
	goto cp
cq:
	cE = 1
	m.StepsLeft = b - 1
	jk = Fn4221(m, bs, cE, cE)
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
	jU = Fn10536(m, by)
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
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9582(m, c)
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
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = dc
	goto bm
bn:
	bD = 0
	m.StepsLeft = b - 1
	Fn5083(m, aq, 25219020, bD)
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
	dt = *(*int32)(unsafe.Add(a, _consts[96]))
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
	dK = Fn7494(m, W, bJ)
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
	eh = *(*int32)(unsafe.Add(a, _consts[2]))
	au = eh
	goto bF
bG:
	bT = 0
	m.StepsLeft = b - 1
	Fn5083(m, au, 25219020, bT)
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
	eO = Fn7494(m, Z, bW)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[97]))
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
	if ad == 27755056 {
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
	Fn5123(m, E, 27755056)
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
	Fn12758(m, cb-24)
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
	Fn12759(m, aD)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ca = ff
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	goto g
ah:
	m.StepsLeft = b - 1
	Fn6650(m, c, ae, 0, o, z, 2)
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
	Fn5227(m, c)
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
	fF = Fn10865(m, ag, aL, aM)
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
	Fn5257(m, aO)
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
	fW = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = fW
	goto at
au:
	m.StepsLeft = b - 1
	Fn5083(m, ah, 25376895, 0)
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
	f1 = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = f1
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5083(m, ai, 25376819, 0)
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
	f6 = *(*int32)(unsafe.Add(a, _consts[19]))
	aj = f6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5083(m, aj, 25377752, 0)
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
	gb = *(*int32)(unsafe.Add(a, _consts[19]))
	ak = gb
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5083(m, ak, 25375295, 0)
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
	gg = *(*int32)(unsafe.Add(a, _consts[19]))
	al = gg
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5083(m, al, 25377681, 0)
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
	gl = *(*int32)(unsafe.Add(a, _consts[19]))
	am = gl
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5083(m, am, 25377612, 0)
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
	Fn5124(m, an, 25219213)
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
	gu = *(*int32)(unsafe.Add(a, _consts[98]))
	ao = gu
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5083(m, ao, 25376275, 0)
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
	gz = *(*int32)(unsafe.Add(a, _consts[99]))
	bw = gz
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5083(m, bw, 25376046, 0)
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
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ct, cu, cv, cw, cx, d, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, x, z, e, ba, bb, bc, ai, O, L, A, F int32
	var B, C, D, cM, cN, cO, cP, cQ, cR, cS, h, cT, cU, G, bd, cV int32
	var cW, b, aj, y, cX, be, cY, cZ, bf, c0, ak, c1, c2, al, H, c3 int32
	var c4, bg, c5, aP, c6, bh, c7, c8, am, c9, da, db, bi, an, aQ, dc int32
	var dd, de, bj, aR, P, df, dg, dh, di, bk, bl, dj, T, ao, Q, dk int32
	var dl, dm, dn, do, dp, dq, dr, ap, ds, dt, du, dv, dw, dx, dy, dz int32
	var bm, bn, dA, dB, bo, dC, dD, dE, dF, dG, dH, bp, dI, dJ, dK, dL int32
	var dM, bq, dN, i, dO, U, dP, br, dQ, dR, dS, dT, dU, aq, dV, dW int32
	var dX, dY, aS, aT, ar, bs, dZ, d0, d1, d2, d3, d4, d5, bt, d6, d7 int32
	var V, aU, aV, d8, bu, aW, d9, ea, bv, eb, ec, ed, ee, ef, eg, eh int32
	var as, ei, ej, ek, bw, el, bx, em, by, en, eo, bz, aX, at, I, ep int32
	var bA, bB, W, X, Y, bC, bD, bE, au, R, Z, eq, er, es, bF, bG int32
	var aa, av, aw, et, eu, ev, ew, ex, ey, ez, eA, eB, ax, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, bH, bI, eK, eL, bJ, eM, eN, eO, eP, eQ, eR int32
	var bK, eS, eT, eU, eV, eW, bL, eX, bM, ab, eY, E, bN, bO, bP, ac int32
	var J, aY, eZ, e0, e1, ay, ad, ae, e2, e3, e4, aZ, e5, bQ, a0, bR int32
	var bS, e6, e7, bT, a1, az, bU, aA, aB, aC, aD, aE, aF, e8, bV, e9 int32
	var aG, aH, fa, aI, fb, a2, fc, fd, fe, ff, fg, a3, fh, fi, fj, aJ int32
	var bW, bX, fk, fl, fm, fn, fo, fp, fq, bY, fr, bZ, aK, N, fs, b0 int32
	var a4, a5, a6, ft, b1, fu, fv, aL, fw, fx, b2, b3, b4, fy, b5, fz int32
	var b6, fA, fB, fC, fD, fE, fF, a7, fG, fH, fI, b7, fJ, aM, fK, fL int32
	var b8, b9, ca, fM, fN, af, aN, ag, fO, fP, fQ, cb, fR, cc, fS, cd int32
	var ce, cf, cg, fT, ch, ci, ah, cj, fU, ck, fV, fW, fX, cl, K, a8 int32
	var fY, cm, fZ, cn, f0, f1, f2, f3, f4, co, f5, f6, a9, aO, f7, f8 int32
	var f9, ga, gb, gc, gd, cp, ge, gf, cq, gg, cr, gh, gi, gj, gk, gl int32
	var gm, gn, gp, cs, gq, gr, gs, gt, gu, gv, gw, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, gx, gy, gz, gA, gB, gC, f, gD int32
	var gE, gF int32
	var S, gG, gH, gI, gJ, gK, gL, gM, gN int64
	g = 0
	ct = m.G1
	if ct == 2 {
		goto i
	}
	x = l0
	z = l1
	e = l2
	ba = g
	bb = g
	bc = g
	ai = g
	O = g
	L = g
	A = g
	F = g
	B = g
	C = g
	D = g
j:
	cM = m.G1
	if cM == 2 {
		goto k
	}
	h = g
l:
	cT = m.G1
	if cT == 0 {
		goto m
	}
	b = ba
	aj = bb
	y = bc
n:
	cX = m.G1
	be = 0
	if base.B2i32(cX == be)|base.B2i32(h == be) != 0 {
		goto o
	}
	bf = aj
p:
	c0 = m.G1
	if c0 != 0 {
		goto q
	}
	ak = base.B2i32(z == 0)
r:
	c1 = m.G1
	if c1 == 0 {
		goto s
	}
	al = ak
	H = ai
t:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	aP = al
v:
	c6 = m.G1
	if c6 == 0 {
		goto w
	}
	am = aP
x:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	bi = am
z:
	an = bi
	aQ = H
c:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	aR = z
	P = aQ
B:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	T = aR
	ao = an
	Q = O
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
	i = L
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	U = ao
J:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	bx = T
L:
	em = m.G1
	if em == 0 {
		goto M
	}
	aX = bx
	at = y
	I = F
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	bA = Q
	bB = A
	W = B
	X = C
	Y = D
P:
	bC = aX
	bD = U
	bE = at
	au = P
	R = bA
	Z = bB
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eq = m.G1
	if eq == 0 {
		goto R
	}
	aa = bC
	av = bD
	aw = bE
S:
	et = m.G1
	if et|av == 0 {
		ab = aa >> 1
		goto T
	}
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
	bM = au
V:
	ab = bM
T:
	eY = m.G1
	if eY == 0 {
		goto W
	}
	ay = aa
	ad = av
	ae = aw
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 7) != 0 {
		goto Y
	}
	aZ = ay
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	bR = R
	bS = Z
ab:
	e6 = m.G1
	if e6 == 0 {
		goto ac
	}
	bT = aZ
ad:
	a1 = bT
	az = ad
	bU = ae
	aA = ab
	aB = bR
	aC = bS
	aD = W
	aE = X
	aF = Y
ae:
	e8 = m.G1
	if e8 == 0 {
		goto af
	}
	aG = a1
	aH = bU
ag:
	fa = m.G1
	if fa == 0 {
		goto ah
	}
	aI = aG
ai:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
	aM = aI
ak:
	fK = m.G1
	if fK == 0 {
		goto al
	}
	af = e
	aN = aH
	ag = aA
am:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 9) != 0 {
		goto an
	}
	cb = aM
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	cd = cb
	ce = af
	cf = aN
	cg = ag
aq:
	fT = m.G1
	if fT == 0 {
		goto ar
	}
as:
	ch = cd
	ci = ce
	ah = cf
	cj = cg
at:
	fU = m.G1
	if fU == 0 {
		goto au
	}
	K = ch
	a8 = ci
av:
	fY = m.G1
	if a8 != 0 {
		goto aw
	}
	cm = 1
ax:
	if cm != 0 {
		goto ay
	}
az:
	gv = m.G1
	if gv == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 56
	cx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = cy
	z = cL
	e = cz
	ba = cA
	bb = cB
	bc = cC
	ai = cD
	O = cE
	L = cF
	A = cG
	F = cH
	B = cI
	C = cJ
	D = cK
	goto j
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = w
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = v
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 56
	m.StepsLeft = c
	return 0
k:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	h = cS
	goto l
m:
	cU = m.G0
	G = cU + -64
	m.G0 = G
	S = 0
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(G))) = S
	bd = x + 12
	cV = *(*int32)(unsafe.Add(a, uint32(bd)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	b = G
	aj = cW
	y = bd
	goto n
o:
	m.StepsLeft = c - 1
	cY = Fn9583(m, aj, b, 48)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		j = z
		k = e
		l = aj
		n = y
		o = ai
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 0
		goto a
	}
	bf = cY
	goto p
q:
	ak = bf
	goto r
s:
	if ak != 0 {
		an = ak
		aQ = ai
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	al = b + 48
	H = c2
	goto t
u:
	m.StepsLeft = c - 1
	c4 = Fn9448(m, H, z, al)
	a = m.M
	c = m.StepsLeft
	bg = 1
	c5 = m.G1
	if c5 == bg {
		j = z
		k = e
		l = al
		n = y
		o = H
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = bg
		goto a
	}
	aP = c4
	goto v
w:
	if aP != 0 {
		goto aB
	}
aC:
	c8 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	am = c8
	goto x
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c7 = base.B2i32(0 <= bh)
	if 0 <= bh {
		an = c7
		aQ = H
		goto c
	}
	goto aC
y:
	m.StepsLeft = c - 1
	da = Fn9451(m, H, z, am)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = z
		k = e
		l = am
		n = y
		o = H
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 2
		goto a
	}
	bi = da
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1112686937
	dd = 1132
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(dd)
	gG = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = gG
	de = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bj = de + 96
	gH = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = base.I64_rotr(gH, int64(32))
	aR = bj
	P = 0
	goto B
C:
	m.StepsLeft = c - 1
	Fn6821(m, x, b)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		j = aR
		k = e
		l = an
		n = y
		o = P
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 3
		goto a
	}
	goto D
E:
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(di+4)))
	bl = bk + 12
	dj = *(*int32)(unsafe.Add(a, uint32(bl)))
	T = bk
	ao = dj
	Q = bl
	goto F
G:
	dl = m.G1
	if dl == 2 {
		goto aD
	}
	ap = ao
aE:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aF
	}
	bm = 0
aG:
	if base.B2i32(ds == 0)|base.B2i32(bm == 0) != 0 {
		goto aH
	}
	bo = ap
aI:
	dC = m.G1
	if dC == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		j = T
		k = e
		l = ao
		n = y
		o = P
		p = Q
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 4
		goto a
	}
	i = bq
	goto H
aD:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ap = dr
	goto aE
aK:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bn
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bp
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ap
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bp
	bq = 0
	goto d
aF:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bm = dz
	goto aG
aH:
	bn = 0
	m.StepsLeft = c - 1
	dA = Fn4011(m, bn, ap)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aK
	}
	bo = dA
	goto aI
aJ:
	bq = bo
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	U = b + 48
	goto J
K:
	br = 0
	dQ = m.G1
	if dQ == 2 {
		goto aL
	}
	aS = T
	aT = 3437
	ar = U
	bs = br
aM:
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	bt = br
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	aU = aT
	aV = bs
aQ:
	d8 = m.G1
	bu = 0
	if base.B2i32(d8 == bu)|base.B2i32(bt == bu) != 0 {
		goto aR
	}
	bv = ar
aS:
	eb = m.G1
	if eb == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	el = m.G1
	if el == 1 {
		j = T
		k = e
		l = U
		n = y
		o = P
		p = Q
		q = i
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 5
		goto a
	}
	bx = bw
	goto L
aL:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aS = dV
	aT = dW
	ar = dX
	bs = dY
	goto aM
aU:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = aW
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aS
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aV
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bw = 0
	goto e
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bt = d5
	goto aO
aP:
	d7 = m.G0
	V = d7 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aT
	aU = V + 8
	aV = V
	goto aQ
aR:
	aW = 0
	m.StepsLeft = c - 1
	d9 = Fn9468(m, aS, 4478, aW, aU, aW)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto aU
	}
	bv = d9
	goto aS
aT:
	m.G0 = aV + 16
	bw = bv
	goto e
M:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	en = *(*int32)(unsafe.Add(a, uint32(by)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	aX = by
	at = base.B2i32(bz == 0)
	I = bz
	goto N
O:
	if at != 0 {
		a1 = aX
		az = U
		bU = at
		aA = P
		aB = Q
		aC = A
		aD = B
		aE = C
		aF = D
		goto ae
	}
	bA = 0
	bB = I
	W = i + 12
	X = b - -64
	Y = i + 20
	goto P
R:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if er&32 != 0 {
		goto aV
	}
	es = *(*int32)(unsafe.Add(a, uint32(Y)))
	bF = es
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(bF+R)))
	aa = bG
	av = base.B2i32(bG&1 == 0)
	aw = au
	goto S
aV:
	bF = W
	goto aW
U:
	ev = m.G1
	if ev == 2 {
		goto aX
	}
	ax = aa
aY:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto aZ
	}
	bH = 0
a0:
	if base.B2i32(eC == 0)|base.B2i32(bH == 0) != 0 {
		goto a1
	}
	bJ = ax
a2:
	eM = m.G1
	if eM == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eX = m.G1
	if eX == 1 {
		j = aa
		k = e
		l = av
		n = aw
		o = au
		p = R
		q = i
		r = Z
		s = I
		t = W
		u = X
		v = Y
		w = 6
		goto a
	}
	bM = bL
	goto V
aX:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	ax = eB
	goto aY
a4:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bI
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bK
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ax
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bK
	bL = 0
	goto f
aZ:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bH = eJ
	goto a0
a1:
	bI = 0
	m.StepsLeft = c - 1
	eK = Fn7494(m, ax, bI)
	a = m.M
	c = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto a4
	}
	bJ = eK
	goto a2
a3:
	bL = bJ
	goto f
W:
	E = ab - aw
	if uint32(E) < 128 {
		ac = E
		J = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(E)
	bN = int32(uint32(E) >> 8)
	if uint32(E) < 16384 {
		goto a5
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bN)
	bO = int32(uint32(E) >> 16)
	if uint32(E) < 2097152 {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(bO)
	bP = int32(uint32(E) >> 24)
	if uint32(E) < 268435456 {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bP)
	ac = 0
	J = 4
b:
	aY = 1
	eZ = (ac<<(uint(aY)%32) | aY) << (uint(J) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-J+63))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ay = J + aY
	ad = X + (J ^ -1)
	ae = e1
	goto X
a5:
	ac = bN
	J = 1
	goto b
a6:
	ac = bO
	J = 2
	goto b
a7:
	ac = bP
	J = 3
	goto b
Y:
	m.StepsLeft = c - 1
	e3 = Fn9583(m, ae, ad, ay)
	a = m.M
	c = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = ay
		k = e
		l = ad
		n = ae
		o = ab
		p = R
		q = i
		r = Z
		s = I
		t = W
		u = X
		v = Y
		w = 7
		goto a
	}
	aZ = e3
	goto Z
aa:
	bQ = R + 4
	a0 = Z - 1
	if a0 != 0 {
		bC = aZ
		bD = ad
		bE = ae
		au = ab
		R = bQ
		Z = a0
		goto Q
	}
	bR = bQ
	bS = a0
	goto ab
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	bT = e7
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e9
	aG = base.B2i32(e&-3 == 0)
	aH = bV
	goto ag
ah:
	if aG != 0 {
		cd = aG
		ce = e
		cf = aH
		cg = aA
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	aI = b + 48
	goto ai
aj:
	a2 = 0
	fc = m.G1
	if fc == 2 {
		goto a8
	}
	aJ = aI
	bW = a2
	bX = a2
a9:
	fk = m.G1
	if fk == 2 {
		goto ba
	}
	bY = a2
bb:
	fr = m.G1
	if fr == 0 {
		goto bc
	}
	aK = bW
	N = bX
bd:
	fs = m.G1
	if fs == 0 {
		goto be
	}
	a6 = aK
bf:
	ft = m.G1
	b1 = 0
	if base.B2i32(ft == b1)|base.B2i32(bY == b1) != 0 {
		goto bg
	}
	aL = N
bh:
	fw = m.G1
	if fw == 0 {
		goto bi
	}
	b2 = a6
bj:
	b3 = b2
	b4 = aL
bk:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fJ = m.G1
	if fJ == 1 {
		j = aI
		k = e
		l = az
		n = aH
		o = aA
		p = aB
		q = i
		r = aC
		s = I
		t = aD
		u = aE
		v = aF
		w = 8
		goto a
	}
	aM = b7
	goto ak
a8:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	fi = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	aJ = fh
	bW = fj
	bX = fi
	goto a9
bm:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aJ
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a6
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	b7 = 0
	goto g
ba:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bY = fq
	goto bb
bc:
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = base.B2i32(bZ == 0)
	N = bZ
	goto bd
be:
	if aK != 0 {
		a5 = aK
		goto h
	}
	b0 = N & 3
	if b0 != 0 {
		a5 = b0
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a4&31 == 5 {
		b3 = a4
		b4 = N
		goto bk
	}
	a5 = a4
h:
	a6 = a5
	goto bf
bg:
	m.StepsLeft = c - 1
	fu = Fn7683(m, N, 5, 25251004, 3377)
	a = m.M
	c = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bm
	}
	aL = fu
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	fx = *(*int32)(unsafe.Add(a, uint32(aL)))
	b2 = fx
	goto bj
bl:
	b5 = b4 + 16
	if b3&8192 != 0 {
		goto bn
	}
	b6 = b5
bo:
	b7 = b6
	goto g
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = fz
	goto bo
al:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b8 = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(fL+b8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = x + b8
	fM = *(*int32)(unsafe.Add(a, uint32(ca)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	af = fN
	aN = b9
	ag = ca
	goto am
an:
	m.StepsLeft = c - 1
	fP = Fn9583(m, af, aM, aN)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = aM
		k = af
		l = az
		n = aN
		o = ag
		p = aB
		q = i
		r = aC
		s = I
		t = aD
		u = aE
		v = aF
		w = 9
		goto a
	}
	cb = fP
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	fS = *(*int32)(unsafe.Add(a, uint32(cc)))
	ch = cc
	ci = af
	ah = fS
	cj = ag
	goto at
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto as
au:
	ck = ah + 16
	fV = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if fW&32 != 0 {
		goto bp
	}
	cl = ck
bq:
	K = cl
	a8 = base.B2i32(47 < uint32(fV))
	goto av
bp:
	fX = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fX
	goto bq
aw:
	cm = fY
	goto ax
ay:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 10) != 0 {
		goto br
	}
bs:
	gu = m.G1
	if gu == 0 {
		goto bt
	}
	goto az
br:
	cn = 0
	f0 = m.G1
	if f0 == 2 {
		goto bu
	}
	a9 = 25172169
	aO = cn
bv:
	f7 = m.G1
	if f7 == 2 {
		goto bw
	}
	cp = cn
bx:
	ge = m.G1
	if ge == 0 {
		goto by
	}
bz:
	gg = m.G1
	cr = 0
	if base.B2i32(gg == cr)|base.B2i32(cp == cr) != 0 {
		goto bA
	}
bB:
	gi = m.G1
	if gi == 0 {
		goto bC
	}
bD:
	gt = m.G1
	if gt == 1 {
		j = K
		k = a8
		l = az
		n = ah
		o = cj
		p = aB
		q = i
		r = aC
		s = I
		t = aD
		u = aE
		v = aF
		w = 10
		goto a
	}
	goto bs
bu:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(co)))
	f6 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	a9 = f5
	aO = f6
	goto bv
bE:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = a9
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aO
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	goto bD
bw:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cp = gd
	goto bx
by:
	gf = m.G0
	cq = gf - 16
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = aO
	goto bz
bA:
	m.StepsLeft = c - 1
	Fn5111(m, a9, aO)
	a = m.M
	c = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bE
	}
	goto bB
bC:
	m.StepsLeft = c - 1
	Fn5114(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(K))) = gN
	gw = *(*int32)(unsafe.Add(a, uint32(x+4)))
	m.G0 = b - -64
	m.StepsLeft = c
	return gw
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aQ = 25284173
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
	dq = Fn7170(m, K)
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
	ds = Fn5082(m, aV, aW, an, -1, bH, aQ, L)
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
	Fn5653(m, K, B)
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
	Fn5315(m, B)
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
	dU = Fn7004(m, d, as, N, O, P)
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
	d8 = Fn10970(m, 0, R, H, S)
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
	Fn5653(m, d, C)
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
	eg = Fn6797(m, d, T, I, 80, b0, f)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[91]))
	eo = *(*int32)(unsafe.Add(a, _consts[101]))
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
	eJ = Fn9516(m, 28477208, aB, b8)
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
	Fn5113(m, 25237291, 0)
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
	Fn5113(m, 25237291, 0)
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
	eW = Fn10001(m, ab)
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
	fa = Fn9497(m, W, aF)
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
	fh = Fn6794(m, d, aJ, aI, 9, cd, cd)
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
	fp = *(*int32)(unsafe.Add(a, _consts[102]))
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
	fs = Fn10011(m, 25284181, 5)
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
	*(*int32)(unsafe.Add(a, _consts[102])) = bq
	goto bz
av:
	m.StepsLeft = b - 1
	Fn6810(m, d, aL, br)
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
func Fn7234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h6 = *(*int32)(unsafe.Add(a, _consts[103]))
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
	h9 = Fn7233(m, al, x, c)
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
	ew = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = ew
	ig = *(*int32)(unsafe.Add(a, uint32(ew+8)))
	m.StepsLeft = b - 1
	ex = Fn10845(m, ig)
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
	iz = Fn6017(m, U, aW)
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
	iF = Fn6017(m, ar, ck)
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
	ja = Fn10865(m, aY, ct, cu)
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
	Fn5257(m, cw)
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
	jO = *(*int32)(unsafe.Add(a, _consts[104]))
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
	jR = Fn10011(m, 25246870, 7)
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
	*(*int32)(unsafe.Add(a, _consts[104])) = cJ
	goto cC
cn:
	eZ = 0
	m.StepsLeft = b - 1
	jV = Fn11080(m, C, av, eZ, eZ, C)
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
	jZ = Fn9633(m, a0)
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
	j4 = Fn5444(m, a1)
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
	kk = Fn9537(m, a5)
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
	Fn7169(m, a6, s)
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
	cQ = 25221441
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
	kL = Fn5447(m, ax)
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
	kO = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	e9 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = e9
	ba = kO
	bb = e9
	goto cM
cN:
	m.StepsLeft = b - 1
	kQ = Fn5645(m, bb, ba, 11, 1610612736, 0, 16)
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
	kV = Fn6383(m, ay, cU, cQ)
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
	fd = *(*int32)(unsafe.Add(a, _consts[59]))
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
	lu = Fn7143(m, bf)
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
	Fn10862(m)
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
	l7 = Fn8036(m)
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
	ma = Fn5659(m, 0, 16, 27866428)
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
	if de == 27866428 {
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
	Fn5123(m, bl, 27866428)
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
	mR = Fn8037(m, mQ, db, dc)
	a = m.M
	b = m.StepsLeft
	fQ = D
	goto y
dE:
	fL = fK
	goto dF
dA:
	m.StepsLeft = b - 1
	Fn5124(m, D, 25217583)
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
	nr = Fn9108(m, aE)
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
	nu = Fn12402(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nv = Fn12401(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nw = Fn12405(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nx = Fn12404(m)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(p)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 30
	fW = -1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = fW
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = fW
	ny = *(*int32)(unsafe.Add(a, _consts[91]))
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
	nB = Fn5301(m, 4323, dk, 4324, br)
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
	if bv == 27866492 {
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
	Fn5123(m, aH, 27866492)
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
	Fn5124(m, aI, 25306937)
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
	ox = *(*int32)(unsafe.Add(a, _consts[91]))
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
	oy = *(*int32)(unsafe.Add(a, _consts[91]))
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
	oB = Fn10352(m, bD)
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
	oE = Fn6051(m, aJ, G, bE)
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
	if bH == 27866492 {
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
	Fn5123(m, aO, 27866492)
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
	Fn5124(m, aP, 25306937)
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
	gI = *(*int32)(unsafe.Add(a, _consts[59]))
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
	pG = Fn6369(m, bP)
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
	Fn8251(m)
	a = m.M
	b = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = dG
	dI = pL
	dJ = bQ + 12
	goto eS
eT:
	m.StepsLeft = b - 1
	pN = Fn8254(m, dI, dJ, 0)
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
	bT = 25331965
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
	gY = 25404829
	if R == 0 {
		bV = gY
		goto K
	}
	dN = gY
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn5119(m, 25299541, 755, 25209676, 25343012)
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
	qp = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = qp
	qq = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(qq)
	bW = v + 4
	goto e9
fa:
	m.StepsLeft = b - 1
	qs = Fn9542(m, bW)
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
	qw = Fn9516(m, 28512304, bX, dP)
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
	q3 = Fn4610(m, b0)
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
	q7 = Fn5472(m, bZ, b0, dW, dX)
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
	rm = Fn7150(m, r, S, H, ai, hd, dY, dY, dY, aj, 2)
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
	rF = *(*int32)(unsafe.Add(a, _consts[106]))
	b4 = rF
	goto fz
fA:
	m.StepsLeft = b - 1
	rH = Fn5659(m, b4, 4, 27761268)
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
	Fn5653(m, w, I)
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
	Fn10625(m, w)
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
	rV = Fn8380(m, w)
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
	Fn7433(m, z)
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
	sw = Fn10095(m, d7, hq)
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
	s2 = Fn10865(m, cc, eh, ei)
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
	Fn5257(m, ek)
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
	Fn7433(m, em)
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
	Fn5281(m, eo, 6, 10)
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
func Fn7995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, fx, fy, fz, fA, fB, Y, fC, fD, fE, fF, fG, fH, fI, bI, aK int32
	var dj, bJ, bK, dk, bL, fJ, fK, fL, fM, fN, fO, fP, bM, fQ, fR, dl int32
	var aL, bN, fS, dm, d, j, dn, do, f, e, c, dp, fT, fU, dq, k int32
	var F, g, fV, dr, aM, ds, aN, aj, aO, fW, dt, fX, fY, aP, fZ, f0 int32
	var p, du, dv, f1, dw, ar, as, f2, dx, f3, f4, dy, f5, aQ, f6, dz int32
	var dA, f7, aR, dB, f8, dC, dD, bO, dE, f9, dF, dG, bP, aS, bQ, ga int32
	var dH, aT, dI, Z, aU, gb, gc, aV, gd, aW, ge, L, gf, gg, gh, gi int32
	var gj, G, gk, gl, gm, gn, gp, gq, gr, gs, gt, l, at, bR, aX, bS int32
	var dJ, dK, dL, bT, gu, gv, gw, gx, gy, gz, gA, bU, gB, gC, dM, gD int32
	var gE, gF, dN, dO, gG, gH, aY, aZ, bV, bW, gI, dP, gJ, gK, dQ, gL int32
	var dR, gM, gN, dS, gO, gP, gQ, a0, bX, bY, bZ, gR, gS, dT, gT, dU int32
	var gU, dV, dW, dX, dY, dZ, gV, gW, gX, gY, gZ, g0, H, g1, g2, g3 int32
	var g4, g5, ak, g6, g7, a1, g8, g9, ha, aa, hb, b0, b1, b2, d0, d1 int32
	var d2, d3, b3, au, b4, hc, d4, b5, d5, b6, b7, ab, hd, a2, d6, d7 int32
	var d8, N, d9, a3, ac, he, ea, hf, hg, a4, hh, hi, hj, O, hk, b8 int32
	var b9, ca, cb, cc, cd, hl, av, eb, ec, a5, ad, hm, ed, a6, a7, hn int32
	var ee, ef, eg, a8, ce, ho, P, hp, hq, hr, hs, ht, I, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, n, aw, cf, a9, cg, eh, ei, ej, ch, hD int32
	var hE, hF, hG, hH, hI, hJ, ci, hK, hL, ek, hM, hN, hO, el, em, hP int32
	var hQ, ba, bb, cj, ck, hR, en, hS, hT, eo, hU, ep, hV, hW, eq, hX int32
	var hY, hZ, bc, cl, cm, cn, h0, h1, er, h2, es, h3, et, eu, ev, ew int32
	var ex, h4, h5, h6, h7, h8, h9, J, ia, ib, ic, id, ie, ax, ey, ig int32
	var ez, ih, eA, eB, al, eC, bd, ae, ii, ij, be, ik, il, im, am, in int32
	var an, co, cp, eD, eE, cq, cr, cs, ct, io, bf, eF, eG, bg, bh, ip int32
	var eH, iq, bi, cu, ir, eI, cv, cw, bj, is, it, bk, iu, iv, iw, bl int32
	var ix, cx, cy, cz, eJ, eK, eL, cA, cB, cC, iy, iz, cD, cE, cF, cG int32
	var cH, iA, iB, ay, eM, cI, Q, af, iC, bm, cJ, eN, eO, az, bn, cK int32
	var iD, iE, iF, ag, iG, eP, eQ, iH, bo, eR, cL, eS, eT, iI, ao, cM int32
	var eU, cN, cO, eV, eW, eX, cP, bp, cQ, bq, eY, iJ, cR, iK, iL, aA int32
	var br, aB, eZ, iM, cS, e0, iN, e1, e2, e3, iO, bs, e4, iP, e5, cT int32
	var iQ, aC, bt, ap, cU, cV, cW, iR, iS, aD, bu, aE, e6, iT, cX, e7 int32
	var iU, e8, e9, iV, bv, fa, iW, fb, cY, cZ, iX, c0, iY, fc, fd, iZ int32
	var i0, c1, i1, aF, c2, c3, i2, c4, c5, bw, c6, c7, c8, c9, da, i3 int32
	var fe, R, K, S, T, U, V, W, X, i4, ff, q, r, s, t, u int32
	var v, o, w, i5, bx, fg, fh, fi, db, fj, by, fk, i6, i7, i8, dc int32
	var bz, bA, i9, bB, ja, jb, jc, jd, je, aG, jf, jg, jh, ji, jj, bC int32
	var bD, bE, aH, fl, jk, jl, jm, jn, jo, jp, jq, dd, jr, js, fm, jt int32
	var ju, aq, fn, jv, jw, fo, fp, jx, jy, de, jz, jA, jB, df, dg, dh int32
	var jC, di, jD, jE, jF, fq, fr, fs, ft, fu, jG, jH, jI, jJ, jK, jL int32
	var aI, jM, jN, jO, jP, jQ, bF, bG, aJ, bH, fv, jR, fw, h, i, jS int32
	var x, y, z, A, B, C, D, E, jT, jU, jV, jW, jX, jY, ah, jZ int32
	var j0, j1 int32
	_ = jD
	ai = 0
	fx = m.G1
	if fx == 2 {
		goto x
	}
	bI = l0
	aK = l1
	dj = ai
	bJ = ai
	bK = ai
	dk = ai
	bL = ai
y:
	fJ = m.G1
	if fJ == 2 {
		goto z
	}
	bM = ai
A:
	fQ = m.G1
	if fQ == 0 {
		goto B
	}
	aL = dj
	bN = dk
C:
	fS = m.G1
	if fS == 0 {
		goto D
	}
	dm = bK
E:
	d = bI
	j = aK
	dn = aL
	do = bJ
	f = dm
	e = bM
	c = bN
	dp = bL
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = m.G1
	if fT == 0 {
		goto G
	}
	k = dn
	F = do
	g = dp
H:
	fV = m.G1
	if fV == 0 {
		goto I
	}
	aN = j
	aj = k
	aO = F
J:
	fW = m.G1
	dt = 0
	if base.B2i32(fW == dt)|base.B2i32(e == dt) != 0 {
		goto K
	}
	aP = aN
L:
	fZ = m.G1
	if fZ == 0 {
		goto M
	}
	p = aP
	du = aj
	dv = aO
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	ar = du
	as = dv
P:
	f2 = m.G1
	if as != 0 {
		goto Q
	}
	dx = 1
R:
	if dx != 0 {
		goto S
	}
	dA = ar
T:
	f7 = m.G1
	if f7 == 0 {
		goto U
	}
	dC = dA
	dD = as
V:
	bO = dC
	dE = dD
W:
	f9 = m.G1
	if f9 == 0 {
		goto X
	}
	bP = bO
	aS = dE
	bQ = f
Y:
	ga = m.G1
	if aS != 0 {
		goto Z
	}
	dH = 1
aa:
	if dH != 0 {
		goto ab
	}
	d3 = bP
	b3 = aS
	au = bQ
	b4 = g
ac:
	hc = m.G1
	if hc == 0 {
		goto ad
	}
	b5 = p
	d5 = d3
	b6 = b3
	b7 = au
	ab = b4
ae:
	hd = m.G1
	if hd == 0 {
		goto af
	}
	d7 = b5
	d8 = d5
ag:
	N = d7
	d9 = d8
	a3 = b6
	ac = b7
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = m.G1
	if he == 0 {
		goto ai
	}
	a4 = d9
aj:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 4) != 0 {
		goto ak
	}
	O = a4
al:
	hk = m.G1
	if hk == 0 {
		goto am
	}
	cb = N
	cc = a3
	cd = ac
an:
	hl = m.G1
	if hl == 0 {
		q = d
		r = cb
		s = O
		t = cc
		u = cd
		v = e
		o = c
		w = ab
		goto c
	}
	av = cb
	eb = O
	ec = cc
	a5 = cd
	ad = ab
ao:
	hm = m.G1
	if hm == 0 {
		goto ap
	}
	a6 = eb
	a7 = ec
aq:
	hn = m.G1
	if hn == 0 {
		goto ar
	}
	a8 = a6
	ce = a7
as:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
au:
	ie = m.G1
	if ie == 0 {
		h = a8
		i = c
		goto a
	}
	ax = a8
	ey = ce
av:
	ig = m.G1
	if ig == 0 {
		goto aw
	}
	eA = av
	eB = ey
ax:
	al = eA
	eC = ax
	bd = eB
	ae = a5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = m.G1
	if ii == 0 {
		goto az
	}
	be = eC
aA:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 6) != 0 {
		goto aB
	}
	am = be
aC:
	in = m.G1
	if in == 0 {
		goto aD
	}
	cq = al
	cr = am
	cs = bd
	ct = ae
aE:
	io = m.G1
	if io == 0 {
		R = d
		K = cq
		S = cr
		T = cs
		U = ct
		V = e
		W = c
		X = ad
		goto d
	}
	bf = cq
	eF = cr
	eG = cs
	bg = ct
	bh = ad
aF:
	ip = m.G1
	if ip == 0 {
		goto aG
	}
	bi = eF
	cu = eG
aH:
	ir = m.G1
	if bi != 0 {
		goto aI
	}
	eI = 1
aJ:
	if eI != 0 {
		goto aK
	}
	cA = bf
	cB = bi
	cC = cu
aL:
	iy = m.G1
	if iy == 0 {
		goto aM
	}
	cD = cA
	cE = cB
	cF = cC
	cG = bg
	cH = bh
aN:
	iA = m.G1
	if iA == 0 {
		goto aO
	}
	ay = cD
	eM = cE
	cI = cF
	Q = cG
	af = cH
aP:
	iC = m.G1
	if iC == 0 {
		goto aQ
	}
	az = ay
	bn = eM
	cK = cI
aR:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 8) != 0 {
		goto aS
	}
	ag = bn
aT:
	iG = m.G1
	if iG == 0 {
		goto aU
	}
	bo = az
	eR = ag
	cL = cK
	eS = Q
	eT = af
aV:
	iI = m.G1
	if iI == 0 {
		goto aW
	}
	c4 = d
	c5 = bo
	bw = eR
	c6 = cL
	c7 = eS
	c8 = e
	c9 = c
	da = eT
j:
	i3 = m.G1
	if i3 != 0 {
		goto aX
	}
	fe = bw
aY:
	R = c4
	K = fe
	S = bw
	T = c6
	U = c7
	V = c8
	W = c9
	X = da
d:
	i4 = m.G1
	if K != 0 {
		goto aZ
	}
	ff = 1
a0:
	if ff == 0 {
		d = R
		j = K
		dn = S
		do = T
		f = U
		e = V
		c = W
		dp = X
		goto F
	}
	q = R
	r = K
	s = S
	t = T
	u = U
	v = V
	o = W
	w = X
c:
	i5 = m.G1
	if i5 == 0 {
		goto a1
	}
	bx = q
	fg = r
	fh = s
	fi = t
	db = u
	fj = v
	by = o
	fk = w
a2:
	i6 = m.G1
	if i6 == 0 {
		goto a3
	}
	dc = bx
	bz = fg
	bA = fh
a4:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(fj == 9) != 0 {
		goto a5
	}
a6:
	jQ = m.G1
	if jQ == 0 {
		h = bA
		i = by
		goto a
	}
	bF = bz
	bG = bA
	aJ = db
	bH = by
g:
	if aJ != 0 {
		goto a7
	}
	fv = bF
a8:
	jR = m.G1
	if jR != 0 {
		goto a9
	}
	fw = fv
ba:
	h = fw
	i = bH
a:
	jS = m.G1
	if jS == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 28
	fB = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(Y)))
	fD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bI = fC
	aK = fI
	dj = fD
	bJ = fE
	bK = fF
	dk = fG
	bL = fH
	goto y
b:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = E
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = D
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 28
	m.StepsLeft = b
	return 0
z:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bM = fP
	goto A
B:
	fR = m.G0
	dl = fR - 16
	m.G0 = dl
	aL = base.B2i32(aK == 0)
	bN = dl
	goto C
D:
	if aL != 0 {
		bx = bI
		fg = aK
		fh = aL
		fi = bJ
		db = bK
		fj = bM
		by = bN
		fk = bL
		goto a2
	}
	dm = 0
	goto E
G:
	fU = *(*int32)(unsafe.Add(a, uint32(j)))
	dq = int32(uint32(fU)>>8) & 127
	k = 0
	F = dq
	g = dq - 1
	goto H
I:
	switch g {
	case 0:
		bf = j
		eF = k
		eG = F
		bg = f
		bh = g
		goto aF
	case 1, 2:
		ay = j
		eM = k
		cI = F
		Q = f
		af = g
		goto aP
	case 3, 4:
		b5 = j
		d5 = k
		b6 = F
		b7 = f
		ab = g
		goto ae
	case 5:
		av = j
		eb = k
		ec = F
		a5 = f
		ad = g
		goto ao
	default:
		h = k
		i = c
		goto a
	case 13, 14, 15, 16, 45:
		bF = j
		bG = k
		aJ = f
		bH = c
		goto g
	case 17:
		cD = j
		cE = k
		cF = F
		cG = f
		cH = g
		goto aN
	case 18:
		p = j
		du = k
		dv = F
		goto N
	case 20:
	case 23, 24, 25:
		bo = j
		eR = k
		cL = F
		eS = f
		eT = g
		goto aV
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ds = base.B2i32(aM == 0)
	if aM == 0 {
		c4 = d
		c5 = aM
		bw = dr
		c6 = ds
		c7 = f
		c8 = e
		c9 = c
		da = g
		goto j
	}
	aN = aM
	aj = dr
	aO = ds
	goto J
K:
	m.StepsLeft = b - 1
	fX = Fn7995(m, d, aN)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		x = d
		y = aN
		z = aj
		A = aO
		B = f
		C = c
		D = g
		E = 0
		goto b
	}
	aP = fX
	goto L
M:
	f0 = base.B2i32(aP == 0)
	if aP == 0 {
		c4 = d
		c5 = f0
		bw = aj
		c6 = aO
		c7 = f
		c8 = e
		c9 = c
		da = g
		goto j
	}
	bF = aj
	bG = aj
	aJ = f
	bH = c
	goto g
O:
	dw = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ar = dw
	as = base.B2i32(dw == 0)
	goto P
Q:
	dx = f2
	goto R
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 1) != 0 {
		goto bc
	}
	aQ = ar
bd:
	f6 = m.G1
	if aQ != 0 {
		goto be
	}
	dz = 1
bf:
	if dz == 0 {
		bO = aQ
		dE = as
		goto W
	}
	dA = aQ
	goto T
bc:
	m.StepsLeft = b - 1
	f4 = Fn7995(m, d, ar)
	a = m.M
	b = m.StepsLeft
	dy = 1
	f5 = m.G1
	if f5 == dy {
		x = d
		y = p
		z = ar
		A = as
		B = f
		C = c
		D = g
		E = dy
		goto b
	}
	aQ = f4
	goto bd
be:
	dz = f6
	goto bf
U:
	aR = 0
	dB = *(*int32)(unsafe.Add(a, uint32(p+32)))
	f8 = base.B2i32(dB == aR)
	if dB == aR {
		h = aR
		i = c
		goto a
	}
	dC = aR
	dD = f8
	goto V
X:
	if f != 0 {
		goto bg
	}
	dF = bO
bh:
	dG = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bP = dG
	aS = base.B2i32(dG == 0)
	bQ = dF
	goto Y
bg:
	dF = f
	goto bh
Z:
	dH = ga
	goto aa
ab:
	aT = bP
	dI = aS
	Z = bQ
	aU = g
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = m.G1
	if gb == 0 {
		goto bj
	}
	aV = dI
bk:
	gd = m.G1
	if gd == 0 {
		goto bl
	}
	aW = aT
bm:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 2) != 0 {
		goto bn
	}
bo:
	g5 = m.G1
	if g5 == 0 {
		h = aW
		i = c
		goto a
	}
	ak = aW
bp:
	g6 = m.G1
	if g6 == 0 {
		goto bq
	}
	a1 = aV
br:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(e == 3) != 0 {
		goto bs
	}
	aa = a1
bt:
	hb = m.G1
	if hb == 0 {
		goto bu
	}
	d0 = ak
	d1 = Z
	d2 = aU
bv:
	d3 = d0
	b3 = aa
	au = d1
	b4 = d2
	goto ac
bj:
	gc = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = base.B2i32(gc&32512 == 5120)
	goto bk
bl:
	if aV != 0 {
		ak = aT
		goto bp
	}
	aW = 0
	goto bm
bn:
	L = 0
	gf = m.G1
	if gf == 2 {
		goto bw
	}
	l = d
	at = L
	bR = 25275853
	aX = L
	bS = L
	dJ = L
	dK = L
	dL = L
	bT = L
bx:
	gu = m.G1
	if gu == 2 {
		goto by
	}
	bU = L
bz:
	gB = m.G1
	if gB == 0 {
		goto bA
	}
	aY = at
	aZ = dJ
	bV = dK
	bW = dL
bB:
	gI = m.G1
	dP = 0
	if base.B2i32(gI == dP)|base.B2i32(bU == dP) != 0 {
		goto bC
	}
	dQ = aY
bD:
	gL = m.G1
	if gL == 0 {
		goto bE
	}
	a0 = l
	bX = dQ
	bY = bS
	bZ = bT
bF:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(bU == 1) != 0 {
		goto bG
	}
	dU = a0
bH:
	gU = m.G1
	if gU == 0 {
		goto bI
	}
k:
	g4 = m.G1
	if g4 == 1 {
		x = d
		y = p
		z = aW
		A = aV
		B = Z
		C = c
		D = aU
		E = 2
		goto b
	}
	goto bo
bw:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 36
	gj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(G)))
	gl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gr = *(*int32)(unsafe.Add(a, uint32(G)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(G)+32))
	gt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = gk
	at = gt
	bR = gl
	aX = gm
	bS = gn
	dJ = gp
	dK = gq
	dL = gr
	bT = gs
	goto bx
l:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = dZ
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dY
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 36
	goto k
by:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	bU = gA
	goto bz
bA:
	gC = m.G0
	dM = gC - 16
	m.G0 = dM
	if at != 0 {
		goto bJ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l+40)))
	gF = *(*int32)(unsafe.Add(a, uint32(l+36)))
	dN = gE - gF
	dO = l + 144
bK:
	gG = *(*int32)(unsafe.Add(a, uint32(dO)))
	gH = *(*int32)(unsafe.Add(a, uint32(l+180)))
	aY = gH
	aZ = dM
	bV = dN
	bW = gG
	goto bB
bJ:
	gD = *(*int32)(unsafe.Add(a, uint32(at+12)))
	dN = gD
	dO = at + 8
	goto bK
bC:
	m.StepsLeft = b - 1
	gJ = Fn6339(m, aY)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		dV = l
		dW = aY
		dX = bS
		dY = bT
		dZ = 0
		goto l
	}
	dQ = gJ
	goto bD
bE:
	dR = l + 240
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	gN = gM | 4096
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(gN)
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	dS = l + 260
	gO = *(*int32)(unsafe.Add(a, uint32(dS)))
	gP = *(*int32)(unsafe.Add(a, uint32(l+152)))
	gQ = *(*int32)(unsafe.Add(a, uint32(l+156)))
	a0 = gQ
	bX = dS
	bY = gO
	bZ = gP
	goto bF
bG:
	m.StepsLeft = b - 1
	gS = Fn5082(m, bY, bZ, bW, bV, a0, bR, aX)
	a = m.M
	b = m.StepsLeft
	dT = 1
	gT = m.G1
	if gT == dT {
		dV = a0
		dW = bX
		dX = bY
		dY = bZ
		dZ = dT
		goto l
	}
	dU = gS
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(bX))) = dU
	m.G0 = aZ + 16
	goto k
bq:
	g7 = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	a1 = g7
	goto br
bs:
	m.StepsLeft = b - 1
	g9 = Fn7995(m, d, a1)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		x = d
		y = p
		z = ak
		A = a1
		B = Z
		C = c
		D = aU
		E = 3
		goto b
	}
	aa = g9
	goto bt
bu:
	b0 = base.B2i32(aa == 0)
	if aa == 0 {
		q = d
		r = p
		s = ak
		t = aa
		u = Z
		v = e
		o = c
		w = b0
		goto c
	}
	if Z != 0 {
		goto bL
	}
	b1 = aa
bM:
	b2 = *(*int32)(unsafe.Add(a, uint32(ak+36)))
	if b2 != 0 {
		aT = b2
		dI = aa
		Z = b1
		aU = b0
		goto bi
	}
	d0 = b2
	d1 = b1
	d2 = b0
	goto bv
bL:
	b1 = Z
	goto bM
ad:
	d4 = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if d4 != 0 {
		R = d
		K = d4
		S = au
		T = b3
		U = au
		V = e
		W = c
		X = b4
		goto d
	}
	h = au
	i = c
	goto a
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	d6 = base.B2i32(a2 == 0)
	if a2 == 0 {
		q = d
		r = a2
		s = d6
		t = b6
		u = b7
		v = e
		o = c
		w = ab
		goto c
	}
	d7 = a2
	d8 = d6
	goto ag
ai:
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	hf = base.B2i32(ea&32512 != 1792)
	if ea&32512 != 1792 {
		R = d
		K = N
		S = hf
		T = a3
		U = ac
		V = e
		W = c
		X = ab
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a4 = hg
	goto aj
ak:
	m.StepsLeft = b - 1
	hi = Fn7995(m, d, a4)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		x = d
		y = N
		z = a4
		A = a3
		B = ac
		C = c
		D = ab
		E = 4
		goto b
	}
	O = hi
	goto al
am:
	b8 = base.B2i32(O == 0)
	if O == 0 {
		q = d
		r = N
		s = O
		t = b8
		u = ac
		v = e
		o = c
		w = ab
		goto c
	}
	if ac != 0 {
		goto bN
	}
	b9 = O
bO:
	ca = *(*int32)(unsafe.Add(a, uint32(N+32)))
	if ca != 0 {
		N = ca
		d9 = O
		a3 = b8
		ac = b9
		goto ah
	}
	cb = ca
	cc = b8
	cd = b9
	goto an
bN:
	b9 = ac
	goto bO
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(av+28)))
	a6 = ed
	a7 = base.B2i32(ed == 0)
	goto aq
ar:
	if a7 == 0 {
		goto bP
	}
	eg = a7
bQ:
	a8 = 0
	ce = eg
	goto as
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(a6)))
	ef = base.B2i32(ee&32512 == 2048)
	if ee&32512 == 2048 {
		ax = a6
		ey = ef
		goto av
	}
	eg = ef
	goto bQ
at:
	P = 0
	hp = m.G1
	if hp == 2 {
		goto bR
	}
	n = d
	aw = P
	cf = 25275853
	a9 = P
	cg = P
	eh = P
	ei = P
	ej = P
	ch = P
bS:
	hD = m.G1
	if hD == 2 {
		goto bT
	}
	ci = P
bU:
	hK = m.G1
	if hK == 0 {
		goto bV
	}
	ba = aw
	bb = eh
	cj = ei
	ck = ej
bW:
	hR = m.G1
	en = 0
	if base.B2i32(hR == en)|base.B2i32(ci == en) != 0 {
		goto bX
	}
	eo = ba
bY:
	hU = m.G1
	if hU == 0 {
		goto bZ
	}
	bc = n
	cl = eo
	cm = cg
	cn = ch
b0:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(ci == 1) != 0 {
		goto b1
	}
	es = bc
b2:
	h3 = m.G1
	if h3 == 0 {
		goto b3
	}
m:
	id = m.G1
	if id == 1 {
		x = d
		y = av
		z = a8
		A = ce
		B = a5
		C = c
		D = ad
		E = 5
		goto b
	}
	goto au
bR:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 36
	ht = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	hv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(I)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(I)+28))
	hB = *(*int32)(unsafe.Add(a, uint32(I)+32))
	hC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = hu
	aw = hC
	cf = hv
	a9 = hw
	cg = hx
	eh = hy
	ei = hz
	ej = hA
	ch = hB
	goto bS
n:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = ex
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ev
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = cj
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = ck
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = ew
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 36
	goto m
bT:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	ci = hJ
	goto bU
bV:
	hL = m.G0
	ek = hL - 16
	m.G0 = ek
	if aw != 0 {
		goto b4
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n+40)))
	hO = *(*int32)(unsafe.Add(a, uint32(n+36)))
	el = hN - hO
	em = n + 144
b5:
	hP = *(*int32)(unsafe.Add(a, uint32(em)))
	hQ = *(*int32)(unsafe.Add(a, uint32(n+180)))
	ba = hQ
	bb = ek
	cj = el
	ck = hP
	goto bW
b4:
	hM = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	el = hM
	em = aw + 8
	goto b5
bX:
	m.StepsLeft = b - 1
	hS = Fn6339(m, ba)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		et = n
		eu = ba
		ev = cg
		ew = ch
		ex = 0
		goto n
	}
	eo = hS
	goto bY
bZ:
	ep = n + 240
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	hW = hV | 4096
	*(*uint16)(unsafe.Add(a, uint32(ep))) = uint16(hW)
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	eq = n + 260
	hX = *(*int32)(unsafe.Add(a, uint32(eq)))
	hY = *(*int32)(unsafe.Add(a, uint32(n+152)))
	hZ = *(*int32)(unsafe.Add(a, uint32(n+156)))
	bc = hZ
	cl = eq
	cm = hX
	cn = hY
	goto b0
b1:
	m.StepsLeft = b - 1
	h1 = Fn5082(m, cm, cn, ck, cj, bc, cf, a9)
	a = m.M
	b = m.StepsLeft
	er = 1
	h2 = m.G1
	if h2 == er {
		et = bc
		eu = cl
		ev = cm
		ew = cn
		ex = er
		goto n
	}
	es = h1
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(cl))) = es
	m.G0 = bb + 16
	goto m
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	ih = base.B2i32(ez == 0)
	if ez == 0 {
		bF = av
		bG = ax
		aJ = a5
		bH = c
		goto g
	}
	eA = ax
	eB = ih
	goto ax
az:
	ij = *(*int32)(unsafe.Add(a, uint32(al+28)))
	be = ij
	goto aA
aB:
	m.StepsLeft = b - 1
	il = Fn7995(m, d, be)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		x = d
		y = al
		z = be
		A = bd
		B = ae
		C = c
		D = ad
		E = 6
		goto b
	}
	am = il
	goto aC
aD:
	if am == 0 {
		q = d
		r = al
		s = am
		t = bd
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(al+32)))
	co = base.B2i32(an == 0)
	if an == 0 {
		q = d
		r = an
		s = am
		t = co
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	if ae != 0 {
		goto b6
	}
	cp = am
b7:
	eD = *(*int32)(unsafe.Add(a, uint32(an)))
	eE = base.B2i32(eD&32512 == 2048)
	if eD&32512 == 2048 {
		al = an
		eC = eE
		bd = co
		ae = cp
		goto ay
	}
	cq = an
	cr = eE
	cs = co
	ct = cp
	goto aE
b6:
	cp = ae
	goto b7
aG:
	eH = bf + 32
	iq = *(*int32)(unsafe.Add(a, uint32(eH)))
	bi = base.B2i32(iq == 0)
	cu = eH
	goto aH
aI:
	eI = ir
	goto aJ
aK:
	cv = bf
	cw = bi
	bj = cu
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if is == 0 {
		goto b9
	}
	bk = cv
ca:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 7) != 0 {
		goto cb
	}
	bl = cw
cc:
	ix = m.G1
	if ix == 0 {
		goto cd
	}
	eJ = bk
	eK = bl
	eL = bj
ce:
	cA = eJ
	cB = eK
	cC = eL
	goto aL
b9:
	it = *(*int32)(unsafe.Add(a, uint32(cv+24)))
	bk = it
	goto ca
cb:
	m.StepsLeft = b - 1
	iv = Fn7995(m, d, bk)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		x = d
		y = bk
		z = cw
		A = bj
		B = bg
		C = c
		D = bh
		E = 7
		goto b
	}
	bl = iv
	goto cc
cd:
	if bl != 0 {
		h = bl
		i = c
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bj)))
	cy = cx + 32
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz != 0 {
		cv = cx
		cw = cz
		bj = cy
		goto b8
	}
	eJ = cx
	eK = cz
	eL = cy
	goto ce
aM:
	iz = *(*int32)(unsafe.Add(a, uint32(cA+24)))
	R = d
	K = iz
	S = cB
	T = cC
	U = bg
	V = e
	W = c
	X = bh
	goto d
aO:
	iB = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	R = d
	K = iB
	S = cE
	T = cF
	U = cG
	V = e
	W = c
	X = cH
	goto d
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bm == 0 {
		q = d
		r = ay
		s = bm
		t = cI
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	cJ = ay + 32
	eN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	eO = base.B2i32(eN == 0)
	if eN == 0 {
		q = d
		r = cJ
		s = bm
		t = eO
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	az = cJ
	bn = bm
	cK = eO
	goto aR
aS:
	m.StepsLeft = b - 1
	iE = Fn7995(m, d, bn)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		x = d
		y = az
		z = bn
		A = cK
		B = Q
		C = c
		D = af
		E = 8
		goto b
	}
	ag = iE
	goto aT
aU:
	eP = base.B2i32(ag == 0)
	if ag == 0 {
		q = d
		r = az
		s = ag
		t = eP
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	if Q != 0 {
		goto cf
	}
	eQ = ag
cg:
	iH = *(*int32)(unsafe.Add(a, uint32(az)))
	R = d
	K = iH
	S = ag
	T = eP
	U = eQ
	V = e
	W = c
	X = af
	goto d
cf:
	eQ = Q
	goto cg
aW:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	switch cL - 25 {
	case 0:
		goto ch
	case 1:
		goto ci
	default:
		h = ao
		i = c
		goto a
	}
o:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c3 == 0 {
		h = ao
		i = c
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = i2 | -2147483648
	h = ao
	i = c
	goto a
ci:
	ap = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	cU = c + 12
	cV = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	if 2 <= uint32(cW) {
		goto cj
	}
	fc = cW
ck:
	fd = 0
	if fc != 1 {
		aF = fd
		goto e
	}
	if uint32(ap) < 3904 {
		goto p
	}
	if ap&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(ap)>>4)-253) {
		aF = fd
		goto e
	}
p:
	iZ = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	i0 = Fn6817(m, ap, iZ)
	a = m.M
	b = m.StepsLeft
	c2 = i0
q:
	if c2 == 0 {
		h = ao
		i = c
		goto a
	}
	goto o
ch:
	cM = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	eU = c + 12
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(d+128)))
	eV = *(*int32)(unsafe.Add(a, uint32(cO)))
	eW = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	eX = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	if eX == cN {
		goto cl
	}
	cP = eV
	bp = eW
	cQ = eX
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if 2 <= uint32(bq) {
		goto cn
	}
	if bq != 1 {
		aA = cP
		br = bp
		aB = cQ
		goto h
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	iL = Fn6818(m, cM, iK)
	a = m.M
	b = m.StepsLeft
	bt = iL
i:
	if bt != 0 {
		goto o
	}
	h = ao
	i = c
	goto a
h:
	if uint32(aA) < 2 {
		goto r
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if eZ <= 0 {
		goto r
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aA)))
	cS = iM
	e0 = eZ
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cM == iN {
		goto cp
	}
	e1 = e0 - 1
	if e1 != 0 {
		cS = cS + 4
		e0 = e1
		goto co
	}
r:
	e2 = 0
	if uint32(aB) < 2 {
		aC = e2
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if e3 <= 0 {
		aC = e2
		goto f
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	bs = 0
	e4 = e3
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bs+iO)))
	if iP == cM {
		goto cr
	}
	e5 = e4 - 1
	if e5 != 0 {
		bs = bs + 4
		e4 = e5
		goto cq
	}
	bt = 0
	goto i
cl:
	aA = eV
	br = eW
	aB = cN
	goto h
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	if bp != 0 {
		goto cs
	}
	cR = 0
ct:
	if bq != 0 {
		cP = eY
		bp = cR
		cQ = bq
		goto cm
	}
	aA = eY
	br = cR
	aB = cN
	goto h
cs:
	iJ = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	cR = iJ
	goto ct
cp:
	bt = 1
	goto i
f:
	bt = aC
	goto i
cr:
	cT = 1
	if eU == 0 {
		aC = cT
		goto f
	}
	if br == 0 {
		aC = cT
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = iQ + bs
	aC = cT
	goto f
e:
	c2 = aF
	goto q
cu:
	c1 = 1
	if cU == 0 {
		aF = c1
		goto e
	}
	if aD == 0 {
		aF = c1
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = i1 + bv
	aF = c1
	goto e
cj:
	iR = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	iS = *(*int32)(unsafe.Add(a, uint32(cV)))
	aD = iR
	bu = cW
	aE = iS
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) < 2 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if e6 <= 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aE)))
	cX = iT
	e7 = e6
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ap == iU {
		goto cx
	}
	e8 = e7 - 1
	if e8 != 0 {
		cX = cX + 4
		e7 = e8
		goto cw
	}
s:
	e9 = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if 0 < e9 {
		goto cy
	}
cz:
	cY = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	cZ = 0
	if cU == cZ {
		c0 = cZ
		goto t
	}
	if aD == 0 {
		c0 = cZ
		goto t
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	c0 = iX
t:
	iY = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if 1 < uint32(cY) {
		aD = c0
		bu = cY
		aE = iY
		goto cv
	}
	fc = cY
	goto ck
cx:
	c2 = 1
	goto q
cy:
	iV = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = 0
	fa = e9
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bv+iV)))
	if iW == ap {
		goto cu
	}
	fb = fa - 1
	if fb != 0 {
		bv = bv + 4
		fa = fb
		goto cA
	}
	goto cz
aX:
	fe = c5
	goto aY
aZ:
	ff = i4
	goto a0
a1:
	h = 0
	i = o
	goto a
a3:
	i7 = *(*int32)(unsafe.Add(a, uint32(bx+148)))
	i8 = *(*int32)(unsafe.Add(a, uint32(bx+144)))
	dc = i8
	bz = i7
	bA = 0
	goto a4
a5:
	bB = 0
	ja = m.G1
	if ja == 2 {
		goto cB
	}
	bC = bz
	bD = dc
	bE = 25232956
	aH = bB
	fl = bB
cC:
	jk = m.G1
	if jk == 2 {
		goto cD
	}
	dd = bB
cE:
	jr = m.G1
	if jr == 0 {
		goto cF
	}
	aq = fl
	fn = bB
cG:
	jv = m.G1
	if jv == 0 {
		goto cH
	}
cI:
	jw = m.G1
	fo = 0
	if base.B2i32(jw == fo)|base.B2i32(dd == fo) != 0 {
		goto cJ
	}
	de = aH
cK:
	jz = m.G1
	if jz == 0 {
		goto cL
	}
	df = bC
	dg = bD
	dh = bE
cM:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(dd == 1) != 0 {
		goto cN
	}
u:
	jF = m.G1
	if jF == 0 {
		goto cO
	}
v:
	jP = m.G1
	if jP == 1 {
		x = dc
		y = bz
		z = bA
		A = fi
		B = db
		C = by
		D = fk
		E = 9
		goto b
	}
	goto a6
cB:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 20
	je = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(aG)))
	jg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	bC = jf
	bD = jg
	bE = jh
	aH = ji
	fl = jj
	goto cC
w:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = fu
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fq
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = aq
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 20
	goto v
cD:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	dd = jq
	goto cE
cF:
	js = m.G0
	fm = js - 16
	m.G0 = fm
	m.StepsLeft = b - 1
	jt = Fn11041(m)
	a = m.M
	b = m.StepsLeft
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	aq = fm
	fn = base.B2i32(ju&-3 == 0)
	goto cG
cH:
	if fn != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aH
	goto cI
cJ:
	fp = 0
	m.StepsLeft = b - 1
	jx = Fn5091(m, fp, bC, bD, bE, aH)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		fq = bC
		fr = bD
		fs = bE
		ft = aH
		fu = fp
		goto w
	}
	de = jx
	goto cK
cL:
	jA = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = de
	jB = *(*int32)(unsafe.Add(a, _consts[107]))
	df = jB
	dg = aq + 12
	dh = jA
	goto cM
cN:
	di = 1
	m.StepsLeft = b - 1
	jD = Fn11018(m, dh, df, di, dg)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == di {
		fq = df
		fr = dg
		fs = dh
		ft = de
		fu = di
		goto w
	}
	goto u
cO:
	m.G0 = aq + 16
	goto v
a7:
	fv = aJ
	goto a8
a9:
	fw = bG
	goto ba
bb:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
}
func Fn8153(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, p, q, r, g, s, t, b, f, u, v, w, x, y, z int32
	var A, h, B, i, d, C, e, D, j, E, F, k, G, H, I, J int32
	var K, L, N, l, O, P, Q int32
	n = m.G1
	if n == 2 {
		goto c
	}
	b = l0
	f = l1
d:
	u = m.G1
	if u == 2 {
		goto e
	}
	h = 0
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	e = b
h:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(h == j) != 0 {
		goto i
	}
	k = e
j:
	G = m.G1
	if G == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = s
	f = t
	goto d
l:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 8
	m.StepsLeft = c
	return 0
e:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto f
g:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	d = b + 4
a:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = C
	goto h
b:
	switch b {
	case 0:
		d = 28510868
		goto a
	default:
	case 2:
		goto m
	case 6:
		goto n
	}
	if b&1 != 0 {
		goto o
	}
	i = 28512348
p:
	d = i
	goto a
n:
	d = 28510864
	goto a
m:
	d = 28510860
	goto a
o:
	i = 28510796
	goto p
i:
	m.StepsLeft = c - 1
	E = Fn8152(m, e, f)
	a = m.M
	c = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto l
	}
	k = E
	goto j
k:
	m.StepsLeft = c
	return k
}
func Fn8892(m *base.Module, l0 int32, l1 int32) int32 {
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
	gb = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = gb
	goto G
H:
	dH = 0
	m.StepsLeft = b - 1
	Fn5083(m, bG, 25300714, dH)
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
	gC = *(*int32)(unsafe.Add(a, _consts[92]))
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
	gE = Fn5649(m, bM, 8, bN)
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
	dN = 27754208
a9:
	bP = af + 16
	bQ = dN
	goto aU
a8:
	dN = 27754096
	goto a9
aV:
	m.StepsLeft = b - 1
	gK = Fn9432(m, bP, bQ, E)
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
	gQ = *(*int32)(unsafe.Add(a, _consts[19]))
	cG = gQ
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5083(m, cG, 25357467, 0)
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
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 4312
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aV
	hq = *(*int32)(unsafe.Add(a, uint32(aV+60)))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = hq
	cP = ag + 12
	goto bh
bi:
	m.StepsLeft = b - 1
	hs = Fn9469(m, cO, 4317, cP)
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
	h5 = *(*int32)(unsafe.Add(a, _consts[92]))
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
	h7 = Fn5649(m, b1, 8, b2)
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
	eh = 27754208
bV:
	b4 = ah + 16
	b5 = eh
	goto bG
bU:
	eh = 27754096
	goto bV
bH:
	m.StepsLeft = b - 1
	id = Fn9432(m, b4, b5, F)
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
	ik = *(*int32)(unsafe.Add(a, _consts[19]))
	cU = ik
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5083(m, cU, 25357467, 0)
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
	iG = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(iG) <= uint32(b8) {
		c5 = aZ
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[109]))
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
	je = Fn9448(m, a2, dc, dd)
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
	j0 = Fn9656(m, cj, dm, ck)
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
	Fn9636(m, cl, cj)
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
	kg = Fn6051(m, o, J, aF)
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
	kz = *(*int32)(unsafe.Add(a, _consts[92]))
	cC = kz
	goto cK
cL:
	m.StepsLeft = b - 1
	kB = Fn5649(m, cC, 8, 40)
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
	Fn5113(m, 25281253, fb)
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
	lc = Fn5127(m, bo)
	a = m.M
	b = m.StepsLeft
	du = lc
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5126(m, bo, du, ds)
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
	Fn5113(m, 25281253, fj)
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
	lN = Fn5127(m, bE)
	a = m.M
	b = m.StepsLeft
	dz = lN
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5126(m, bE, dz, dx)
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
	l5 = *(*int32)(unsafe.Add(a, _consts[2]))
	dB = l5
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5083(m, dB, 25300714, 0)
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
func Fn9094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b3, b4, b5, b6, b7, c, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, g, o, h, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, cn, co, cp, cq, cr, cs, ct, x, cu, cv, i int32
	var a5, a6, a7, cw, a8, a9, ap, cx, aq, G, H, I, cy, J, cz, cA int32
	var cB, cC, cD, cE, cF, ba, y, bb, K, L, N, cG, O, cH, cI, cJ int32
	var cK, cL, cM, cN, bc, ar, cO, cP, P, Q, bd, be, cQ, z, cR, cS int32
	var bf, cT, bg, cU, cV, bh, cW, bi, cX, cY, bj, cZ, as, c0, c1, bk int32
	var R, A, B, c2, c3, c4, bl, c5, bm, bn, bo, bp, at, S, bq, c6 int32
	var T, c7, br, c8, c9, au, da, db, bs, dc, dd, av, bt, bu, de, aw int32
	var p, C, q, f, r, s, U, t, D, E, F, V, df, W, dg, dh int32
	var X, di, bv, ax, dj, dk, ay, dl, az, Y, dm, Z, dn, do, bw, dp int32
	var j, dq, bx, by, aa, k, dr, aA, aB, bz, ds, bA, bB, bC, bD, bE int32
	var ab, u, v, bF, bG, bH, dt, du, bI, dv, l, ac, w, dw, ad, dx int32
	var bJ, dy, dz, ae, dA, bK, bL, bM, dB, aC, bN, bO, bP, aD, aE, aF int32
	var aG, aH, dC, aI, aJ, aK, aL, aM, aN, dD, bQ, dE, bR, bS, bT, bU int32
	var af, bV, bW, bX, bY, dF, aO, dG, bZ, dH, dI, b0, aP, dJ, dK, dL int32
	var n, dM, aQ, aR, b1, aS, dN, b2, ag, dO, ah, ai, aj, ak, al, am int32
	var an, ao, dP, dQ, dR, dS, dT, dU, d, dV, dW, dX int32
	e = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	g = l0
	o = l1
	h = l2
	aT = e
	aU = e
	aV = e
	aW = e
	aX = e
	aY = e
	aZ = e
	a0 = e
	a1 = e
	a2 = e
	a3 = e
	a4 = e
h:
	cn = m.G1
	if cn == 2 {
		goto i
	}
	x = e
j:
	cu = m.G1
	if cu == 0 {
		goto k
	}
	aw = o
	p = aT
	C = aU
	q = aV
	f = aW
	r = aX
	s = aY
	U = aZ
	t = a0
	D = a1
	E = a2
	F = a3
	V = a4
l:
	df = m.G1
	if df == 0 {
		goto m
	}
	W = aw
n:
	dg = m.G1
	if dg == 0 {
		goto o
	}
	X = W
p:
	di = m.G1
	bv = 0
	if base.B2i32(di == bv)|base.B2i32(x == bv) != 0 {
		goto q
	}
	ay = p
r:
	dl = m.G1
	if dl == 0 {
		n = ay
		goto b
	}
	az = X
	Y = ay
d:
	dm = m.G1
	if dm != 0 {
		goto s
	}
	Z = f + 92
t:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(x == 1) != 0 {
		goto u
	}
	j = Y
v:
	dq = m.G1
	if dq == 0 {
		goto w
	}
	aa = Z
	k = U
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	bB = aa
	bC = j
	bD = C
	bE = r
z:
	ab = bB
	u = bC
	v = bD
	bF = q
	bG = bE
	bH = s
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if dt == 0 {
		goto B
	}
	l = bF
	ac = bG
	w = bH
C:
	dw = m.G1
	if dw == 0 {
		goto D
	}
	ad = ac
E:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(x == 2) != 0 {
		goto F
	}
	ae = u
G:
	dA = m.G1
	if ae != 0 {
		goto H
	}
	bK = 1
I:
	if bK == 0 {
		aP = ae
		goto e
	}
	bL = ae
	bM = ad
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	aE = ab
	aF = bL
	aG = v
	aH = bM
L:
	dC = m.G1
	if dC == 0 {
		bU = aE
		af = aF
		bV = aG
		bW = l
		bX = aH
		bY = w
		goto M
	}
	aI = aE
	aJ = aF
	aK = aG
	aL = l
	aM = aH
	aN = w
f:
	dD = m.G1
	if dD == 0 {
		goto N
	}
	bS = aI
	bT = aJ
O:
	bU = bS
	af = bT
	bV = aK
	bW = aL
	bX = aM
	bY = aN
M:
	dF = m.G1
	if dF != 0 {
		goto P
	}
	aO = f + 12
Q:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(x == 3) != 0 {
		goto R
	}
	b0 = af
S:
	aP = b0
e:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
U:
	n = aP
b:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	b2 = n
W:
	ag = b2
c:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 60
	b7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = b8
	o = cm
	h = b9
	aT = ca
	aU = cb
	aV = cc
	aW = cd
	aX = ce
	aY = cf
	aZ = cg
	a0 = ch
	a1 = ci
	a2 = cj
	a3 = ck
	a4 = cl
	goto h
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ao
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = V
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 60
	m.StepsLeft = b
	return 0
i:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	x = ct
	goto j
k:
	cv = m.G0
	i = cv - 96
	m.G0 = i
	a5 = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(h+a5)))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = 0
	a7 = 4
	cw = *(*int32)(unsafe.Add(a, uint32(o+a7)))
	a8 = 1
	a9 = cw & a8
	ap = g + a5
	cx = *(*int32)(unsafe.Add(a, uint32(g+a7)))
	aq = cx & a8
	if aq != 0 {
		goto Y
	}
	y = ap
Z:
	bb = 40
	if a9 != 0 {
		goto aa
	}
	ar = o + 8
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(o+bb)))
	cP = *(*int32)(unsafe.Add(a, uint32(g+bb)))
	P = -32
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + y
	bd = 32
	be = Q + bd
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	z = P + ar
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(z+bd))))
	cS = cQ & cR
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cS)
	bf = 33
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(z+bf))))
	bg = Q + bf
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cV = cT & cU
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(cV)
	bh = 34
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(z+bh))))
	bi = Q + bh
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cY = cW & cX
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(cY)
	bj = 35
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(z+bj))))
	as = Q + bj
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	c1 = cZ & c0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(c1)
	bk = P + 4
	if bk != 0 {
		P = bk
		goto ac
	}
	if ap != y {
		goto ad
	}
	bn = as
	bo = z
	bp = ap
ae:
	if aq != 0 {
		goto af
	}
	bt = bn
	bu = bo
ag:
	de = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	aw = base.B2i32(de == 1)
	p = 0
	C = bt
	q = bu
	f = i
	r = bp
	s = y
	U = ar
	t = cP
	D = a6
	E = aq
	F = a9
	V = cO
	goto l
Y:
	G = -32
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = i + 48 + G
	I = g + G
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(I+40))))
	J = -1
	cz = cy ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+32))) = uint8(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(I+41))))
	cB = cA ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+33))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(I+42))))
	cD = cC ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+34))) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(I+43))))
	cF = cE ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+35))) = uint8(cF)
	ba = G + 4
	if ba != 0 {
		G = ba
		goto ah
	}
	y = i + 48
	goto Z
aa:
	K = -32
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = i + 16 + K
	N = o + K
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(N+40))))
	O = -1
	cH = cG ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+32))) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(N+41))))
	cJ = cI ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+33))) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(N+42))))
	cL = cK ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+34))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(N+43))))
	cN = cM ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+35))) = uint8(cN)
	bc = K + 4
	if bc != 0 {
		K = bc
		goto ai
	}
	ar = i + 16
	goto ab
ad:
	R = -32
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = g + R
	B = R + y
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(B+32))))
	*(*uint8)(unsafe.Add(a, uint32(A+40))) = uint8(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(B+33))))
	*(*uint8)(unsafe.Add(a, uint32(A+41))) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(B+34))))
	*(*uint8)(unsafe.Add(a, uint32(A+42))) = uint8(c4)
	bl = A + 43
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+35))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c5)
	bm = R + 4
	if bm != 0 {
		R = bm
		goto aj
	}
	bn = A
	bo = B
	bp = bl
	goto ae
af:
	at = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = g + at
	bq = S + 8
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	T = -1
	c7 = c6 ^ T
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(c7)
	br = S + 9
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	c9 = c8 ^ T
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(c9)
	au = S + 10
	da = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	db = da ^ T
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(db)
	bs = S + 11
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dd = dc ^ T
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(dd)
	av = at + 4
	if av != 32 {
		at = av
		goto ak
	}
	bt = av
	bu = au
	goto ag
m:
	if aw != 0 {
		ag = p
		goto c
	}
	W = base.B2i32(E == 0)
	goto n
o:
	if W != 0 {
		az = W
		Y = p
		goto d
	}
	dh = base.B2i32(F == 0)
	if F == 0 {
		az = dh
		Y = p
		goto d
	}
	X = f + 92
	goto p
q:
	ax = 0
	m.StepsLeft = b - 1
	dj = Fn9102(m, D, t, ax, V, ax, X, h)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		ah = X
		ai = p
		aj = C
		ak = q
		al = r
		am = s
		an = U
		ao = ax
		goto a
	}
	ay = dj
	goto r
s:
	Z = az
	goto t
u:
	m.StepsLeft = b - 1
	do = Fn9103(m, t, E, V, F, Z, h)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dp = m.G1
	if dp == bw {
		ah = Z
		ai = Y
		aj = C
		ak = q
		al = r
		am = s
		an = U
		ao = bw
		goto a
	}
	j = do
	goto v
w:
	if E == 0 {
		n = j
		goto b
	}
	if j != 0 {
		n = j
		goto b
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+92))
	aa = base.B2i32(by == bx)
	k = by
	goto x
y:
	if aa != 0 {
		aI = aa
		aJ = j
		aK = C
		aL = q
		aM = r
		aN = s
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB <= 0 {
		aI = aB
		aJ = j
		aK = aA
		aL = q
		aM = r
		aN = s
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ds = base.B2i32(1 < bz)
	if 1 < bz {
		goto al
	}
	bA = 128
am:
	bB = aB
	bC = bA
	bD = aA + 8
	bE = ds
	goto z
al:
	bA = 0
	goto am
B:
	du = *(*int32)(unsafe.Add(a, uint32(v-4)))
	bI = du - 1
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	l = dv
	ac = base.B2i32(uint32(bI) < uint32(u))
	w = bI
	goto C
D:
	if ac != 0 {
		bL = u
		bM = ac
		goto J
	}
	ad = f + 12
	goto E
F:
	bJ = 1
	m.StepsLeft = b - 1
	dy = Fn9087(m, ad, h, u, w, bJ)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bJ {
		ah = ab
		ai = u
		aj = v
		ak = l
		al = ad
		am = w
		an = k
		ao = 2
		goto a
	}
	ae = dy
	goto G
H:
	bK = dA
	goto I
K:
	aC = base.B2i32(l != -1)
	if aC == 0 {
		goto an
	}
	bN = v + 8
	bO = 1
	bP = l + bO
	aD = ab - bO
	if aD != 0 {
		ab = aD
		u = bP
		v = bN
		bF = l
		bG = aC
		bH = w
		goto A
	}
	aE = aD
	aF = bP
	aG = bN
	aH = aC
	goto L
an:
	aP = 0
	goto e
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(D+12)))
	dE = base.B2i32(1 < bQ)
	if 1 < bQ {
		goto ao
	}
	bR = 128
ap:
	bS = dE
	bT = bR
	goto O
ao:
	bR = 0
	goto ap
P:
	aO = bU
	goto Q
R:
	bZ = 1
	m.StepsLeft = b - 1
	dH = Fn9087(m, aO, h, af, -1, bZ)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bZ {
		ah = aO
		ai = af
		aj = bV
		ak = bW
		al = bX
		am = bY
		an = k
		ao = 3
		goto a
	}
	b0 = dH
	goto S
T:
	if k != 0 {
		goto aq
	}
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = dL
	goto U
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn12759(m, dK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12759(m, k)
	a = m.M
	b = m.StepsLeft
	goto ar
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if n != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g+40))) = aQ
	aR = 0
	if t == aR {
		ag = aR
		goto c
	}
	b1 = aR
	aS = t
at:
	dN = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	Fn12759(m, dN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12759(m, aS)
	a = m.M
	b = m.StepsLeft
	b2 = b1
	goto W
as:
	if aQ != 0 {
		b1 = n
		aS = aQ
		goto at
	}
	ag = n
	goto c
X:
	m.G0 = f + 96
	m.StepsLeft = b
	return ag
}
func Fn9382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bf = Fn9382(m, aj, l1, l2)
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
	br = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(br-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bs = 28511872
	a2 = *(*int32)(unsafe.Add(a, _consts[110]))
	a3 = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = a2 + a3
	W = 4
	q = b + a2<<(uint(W)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q+W))) = I
	a4 = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(bb-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bc = 28511872
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = Y + 1
	bd = *(*int32)(unsafe.Add(a, _consts[111]))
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
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac != 0 {
		goto s
	}
	ad = 0
t:
	m.StepsLeft = f - 1
	be = Fn9382(m, ad, l1, l2)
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
	bt = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(bt-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bu = 28511872
	a6 = *(*int32)(unsafe.Add(a, _consts[110]))
	a7 = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = a6 + a7
	X = 4
	r = b + a6<<(uint(X)%32)
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r+X))) = i
	a8 = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(bk-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	bm = 28511872
	aS = *(*int32)(unsafe.Add(a, _consts[110]))
	aT = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = aS + aT
	R = 4
	o = b + aS<<(uint(R)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o+R))) = D
	S = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(bn-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bo = 28511872
	aW = *(*int32)(unsafe.Add(a, _consts[110]))
	aX = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = aW + aX
	T = 4
	p = S + aW<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p+T))) = y
	U = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(bp-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bq = 28511872
	a0 = *(*int32)(unsafe.Add(a, _consts[110]))
	V = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = a0 + V
	E = 4
	F = U + a0<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	*(*int32)(unsafe.Add(a, uint32(F+E))) = C
	a1 = *(*int32)(unsafe.Add(a, _consts[111]))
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
func Fn9695(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5229(m, b)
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
	db = *(*int32)(unsafe.Add(a, _consts[45]))
	aF = db
	goto a6
a7:
	bg = 0
	m.StepsLeft = c - 1
	Fn5083(m, aF, 25292010, bg)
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
	Fn9582(m, D)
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
	Fn5227(m, D)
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
	ea = Fn4608(m, b)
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
	ed = *(*int32)(unsafe.Add(a, _consts[112]))
	if ed <= bD {
		aP = 0
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[113])))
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
	em = Fn4608(m, b)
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
	ep = *(*int32)(unsafe.Add(a, _consts[112]))
	if ep <= bO {
		aR = 0
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[113])))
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
	Fn5847(m, A, U+H)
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
		V = 28510868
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
	bT = 28512348
bP:
	V = bT
	goto f
bN:
	V = 28510864
	goto f
bM:
	V = 28510860
	goto f
bO:
	bT = 28510796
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
	eC = Fn4608(m, b)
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
	eF = *(*int32)(unsafe.Add(a, _consts[112]))
	if eF <= b3 {
		aW = 0
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[113])))
	aW = eG
r:
	eH = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	b4 = eH
	goto ay
aA:
	m.StepsLeft = c - 1
	eJ = Fn9595(m, W, b, aw)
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
	eP = Fn4608(m, b)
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
	Fn9582(m, B)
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
	fc = Fn4632(m, az)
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
	Fn4639(m, B, az)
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
	Fn5227(m, B)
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
	Fn10625(m, f)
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
	fF = Fn4608(m, b)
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
	fI = *(*int32)(unsafe.Add(a, _consts[112]))
	if fI <= cr {
		a6 = 0
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cr<<4)+uint32(_consts[113])))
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
func Fn9712(m *base.Module, l0 int32, l1 int32) int32 {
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
		cE = *(*int32)(unsafe.Add(a, _consts[114]))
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
	cH = Fn9713(m, f, d, g)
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
	c1 = Fn4608(m, an)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[112]))
	if c4 <= bs {
		aO = 0
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bs<<4)+uint32(_consts[113])))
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
	dG = Fn4608(m, as)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[112]))
	if dJ <= bD {
		aU = 0
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[113])))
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
	d1 = Fn9713(m, f, d, g)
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
	eb = Fn9713(m, f, d, g)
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
	ef = Fn4645(m, f, c)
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
	el = Fn4608(m, c)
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
	eo = *(*int32)(unsafe.Add(a, _consts[112]))
	if eo <= bP {
		aZ = 0
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[113])))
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
	eu = Fn9557(m, aC, aB, aA)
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
	eD = Fn8981(m, Q, g, ab, d)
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
	eK = Fn8981(m, D, g, aG, I)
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
	eU = Fn8981(m, D, g, aI, F)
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
	eX = Fn4653(m, ai, F, 0, D)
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
func Fn10432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	fA = Fn7468(m, ah)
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
	fT = Fn7476(m, aO, bC)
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
	gn = *(*int32)(unsafe.Add(a, _consts[115]))
	bF = gn
	goto bB
bC:
	m.StepsLeft = b - 1
	gq = Fn8682(m, bF, aQ, bE)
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
	if aS == 27871280 {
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
	Fn5123(m, aq, 27871280)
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
	Fn5124(m, x, 25267657)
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
	ha = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	hb = Fn7640(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao))) = hb
	bK = ha
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5083(m, bK, 25387084, ao)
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
		hG = *(*int32)(unsafe.Add(a, _consts[93]))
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
	hI = Fn4221(m, aV, 2, du)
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
	in = Fn4531(m, p, E)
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
	iu = Fn11018(m, p, 3729, b2, a1)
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
	iy = Fn7681(m, p, 15, 25242106, 25221420)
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
	iB = Fn8692(m, b4, O)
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
	jd = Fn7688(m, a7)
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
	jx = Fn4246(m, n, ba, d5, 8, 0, 64)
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
		jT = *(*int32)(unsafe.Add(a, _consts[93]))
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
	jV = Fn4221(m, bc, 2, ef)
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
	kz = Fn4308(m, o, aa)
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
	kE = Fn10899(m, o, 37, cp, aA)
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
	Fn7440(m)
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
	la = Fn7634(m, bk, ct)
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
	lG = *(*int32)(unsafe.Add(a, _consts[93]))
	bp = lG
	bq = eH ^ aF - eH
	goto d1
d2:
	cy = 1
	m.StepsLeft = b - 1
	lI = Fn4221(m, bp, cy, cy)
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
	l3 = Fn4300(m, c, Q)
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
	l8 = Fn10899(m, c, 45, eR, D)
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
	mb = *(*int32)(unsafe.Add(a, _consts[116]))
	bt = mb
	goto ba
bb:
	eT = 1
	m.StepsLeft = b - 1
	md = Fn10472(m, bt, k, R, eT)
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
	mx = Fn10865(m, bv, cI, cJ)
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
	Fn5257(m, cL)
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
	mO = *(*int32)(unsafe.Add(a, _consts[19]))
	cN = mO
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5083(m, cN, 25235510, 0)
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
func Fn10525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	aF = 25182763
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
	Fn5111(m, aF, aj)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5114(m)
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
	ek = Fn10525(m, g, cb, cb, S, T, al, D)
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
	eD = Fn10529(m, O, o, A, w, B, as)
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
func Fn11123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bp = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn8102(m, P, az)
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
	fo = *(*int32)(unsafe.Add(a, _consts[117]))
	bC = fo
	goto aV
aW:
	m.StepsLeft = b - 1
	fq = Fn10710(m, P, bC)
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
	fM = Fn10001(m, c)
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
	f9 = *(*int32)(unsafe.Add(a, _consts[19]))
	a7 = f9
	goto bf
bg:
	de = 0
	m.StepsLeft = b - 1
	Fn5083(m, a7, 25235580, de)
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
	gg = Fn11094(m, bN, a8, bL, bM, bJ, bI)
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
	gR = Fn10848(m, ak, b9, 0, am, b9, bn)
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
	hd = Fn6017(m, an, bi)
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
	hj = Fn6017(m, aL, ce)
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
	Fn5653(m, f, W)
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
	hG = Fn11097(m, K, bl, aO, aP, aQ, d4, f, h, d4)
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
	bm = 25235675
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
	h0 = Fn11197(m, bm, cn, co)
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
	Fn5257(m, cq)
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
func Fn12488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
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
	Fn12782(m, i+16, -1, 9223372036854775807, by, v)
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
	Fn12780(m, i, by, v, A, v)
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
	cx = Fn12487(m, af, ar, as)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	bw = -1
	goto x
z:
	m.G0 = c + 4128
	m.StepsLeft = b
	return bx
}
